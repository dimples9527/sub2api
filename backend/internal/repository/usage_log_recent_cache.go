package repository

import (
	"context"
	"database/sql"
	"sort"
	"time"

	"github.com/lib/pq"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// recentCacheTarget 是一条待计算的使用记录。
type recentCacheTarget struct {
	id        int64
	keyID     int64
	sessionID string
	groupID   *int64
	at        time.Time
}

// recentCacheSeriesKey 是「近期缓存命中率」的聚合分组标识。
// 普通用户按 API Key + 会话分组；管理员按分组分组（sessionID 恒为空）。
type recentCacheSeriesKey struct {
	keyID     int64
	sessionID string
}

// recentCacheSample 是窗口内的一条成功请求样本。
type recentCacheSample struct {
	at        time.Time
	input     int64
	cacheRead int64
	creation  int64
}

// RecentCacheHitRates 计算指定使用记录各自所在「近期窗口」的平均缓存命中率。
//
// 口径（与 service.RecentCacheScope 对应）：
//   - 普通用户：同一 api_key_id + 同一 session_id 的请求；未传会话标识的记录归入
//     「该 Key 未带会话」一组，避免跨会话混算。
//   - 管理员：同一 group_id 下所有用户的请求。
//
// 窗口见 service.RecentCacheWindowSeconds，端点取记录自身的时间戳（含边界）。
//
// 取数策略：先按主键取出目标记录的归属信息，再把同一分组的多条记录合并成一次
// 范围查询（api_key_id / group_id + created_at 区间），最后在 Go 侧用前缀和 +
// 二分求各自窗口内的合计。一页记录通常只需 1~2 次索引扫描，且同组跨度超过一个
// 窗口时自动切片，保证单次查询的取数范围有上界。
//
// userID > 0 时只接受该用户名下的记录，防止普通用户用他人的日志 id 探测数据。
func (r *usageLogRepository) RecentCacheHitRates(
	ctx context.Context,
	logIDs []int64,
	userID int64,
	scope service.RecentCacheScope,
) (map[int64]service.RecentCacheHitRate, error) {
	result := make(map[int64]service.RecentCacheHitRate, len(logIDs))
	if len(logIDs) == 0 {
		return result, nil
	}

	targets, err := r.recentCacheTargets(ctx, logIDs, userID)
	if err != nil {
		return nil, err
	}
	window := time.Duration(service.RecentCacheWindowSeconds) * time.Second

	series := make(map[recentCacheSeriesKey][]recentCacheTarget, len(targets))
	for _, target := range targets {
		var key recentCacheSeriesKey
		if scope == service.RecentCacheScopeGroup {
			if target.groupID == nil || *target.groupID <= 0 {
				// 无分组的记录没有「同分组」可言，保持不展示。
				continue
			}
			key.keyID = *target.groupID
		} else {
			key.keyID = target.keyID
			key.sessionID = target.sessionID
		}
		series[key] = append(series[key], target)
	}

	for key, items := range series {
		sort.Slice(items, func(a, b int) bool { return items[a].at.Before(items[b].at) })
		// 按时间切片：每段跨度不超过一个窗口，保证单次查询的取数范围有上界。
		// 即使当页记录跨越很久（按其它字段排序后再翻页），也不会拉出整段历史。
		for start := 0; start < len(items); {
			end := start + 1
			for end < len(items) && items[end].at.Sub(items[start].at) <= window {
				end++
			}
			chunk := items[start:end]
			samples, err := r.recentCacheSamples(ctx, scope, key, chunk, window)
			if err != nil {
				return nil, err
			}
			applyRecentCacheWindow(result, chunk, samples, window)
			start = end
		}
	}
	return result, nil
}

// recentCacheTargets 按主键取出目标记录的归属信息（Key / 会话 / 分组 / 时间）。
func (r *usageLogRepository) recentCacheTargets(ctx context.Context, logIDs []int64, userID int64) ([]recentCacheTarget, error) {
	query := `
		SELECT id, api_key_id, session_id, group_id, created_at
		FROM usage_logs
		WHERE id = ANY($1)`
	args := []any{pq.Array(normalizePositiveInt64IDs(logIDs))}
	if userID > 0 {
		query += " AND user_id = $2"
		args = append(args, userID)
	}

	rows, err := r.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	targets := make([]recentCacheTarget, 0, len(logIDs))
	for rows.Next() {
		var (
			target    recentCacheTarget
			sessionID sql.NullString
			groupID   sql.NullInt64
		)
		if err := rows.Scan(&target.id, &target.keyID, &sessionID, &groupID, &target.at); err != nil {
			return nil, err
		}
		target.sessionID = sessionID.String
		if groupID.Valid {
			value := groupID.Int64
			target.groupID = &value
		}
		targets = append(targets, target)
	}
	return targets, rows.Err()
}

// recentCacheSamples 拉取一段目标记录所需时间范围内的成功请求样本，按时间升序返回。
func (r *usageLogRepository) recentCacheSamples(
	ctx context.Context,
	scope service.RecentCacheScope,
	key recentCacheSeriesKey,
	chunk []recentCacheTarget,
	window time.Duration,
) ([]recentCacheSample, error) {
	from := chunk[0].at.Add(-window).UTC()
	to := chunk[len(chunk)-1].at.UTC()

	var (
		rows *sql.Rows
		err  error
	)
	if scope == service.RecentCacheScopeGroup {
		rows, err = r.sql.QueryContext(ctx, `
			SELECT created_at, input_tokens, cache_read_tokens, cache_creation_tokens
			FROM usage_logs
			WHERE group_id = $1
			  AND created_at >= $2
			  AND created_at <= $3
			  AND actual_cost > 0
			ORDER BY created_at`, key.keyID, from, to)
	} else {
		// session 为空时传 NULL，配合 IS NOT DISTINCT FROM 匹配未带会话标识的记录。
		var session any
		if key.sessionID != "" {
			session = key.sessionID
		}
		rows, err = r.sql.QueryContext(ctx, `
			SELECT created_at, input_tokens, cache_read_tokens, cache_creation_tokens
			FROM usage_logs
			WHERE api_key_id = $1
			  AND session_id IS NOT DISTINCT FROM $2
			  AND created_at >= $3
			  AND created_at <= $4
			  AND actual_cost > 0
			ORDER BY created_at`, key.keyID, session, from, to)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	samples := make([]recentCacheSample, 0, 64)
	for rows.Next() {
		var sample recentCacheSample
		if err := rows.Scan(&sample.at, &sample.input, &sample.cacheRead, &sample.creation); err != nil {
			return nil, err
		}
		samples = append(samples, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return samples, nil
}

// applyRecentCacheWindow 用前缀和 + 二分，为每条目标记录取它自己窗口内的平均命中率。
//
// 口径是「窗口内各次请求命中率的简单平均」，不是 token 加权：
// 加权口径下一条 39 万 token 的新输入就能把 77% 的均值压到 0.7%，一条 39 万 token
// 的缓存读取又能把它抬回 33%，相邻记录看起来像"腰斩"，失去参考价值。
// 简单平均下超大请求和普通请求各算一票，读数稳定得多；没有 token 输入的请求
// （失败占位、按次计费）不参与平均。
func applyRecentCacheWindow(
	result map[int64]service.RecentCacheHitRate,
	chunk []recentCacheTarget,
	samples []recentCacheSample,
	window time.Duration,
) {
	if len(samples) == 0 {
		return
	}
	times := make([]time.Time, len(samples))
	// 前缀：各请求命中率之和，以及参与平均的请求数（有 token 输入的请求）
	prefixRateSum := make([]float64, len(samples)+1)
	prefixRatedCount := make([]int, len(samples)+1)
	for i := range samples {
		times[i] = samples[i].at
		prefixRateSum[i+1] = prefixRateSum[i]
		prefixRatedCount[i+1] = prefixRatedCount[i]
		// 与列表/卡片同一口径：缓存写入计入输入侧但不算命中。
		totalInput := samples[i].input + samples[i].cacheRead + samples[i].creation
		if totalInput <= 0 {
			continue
		}
		rate := float64(samples[i].cacheRead) / float64(totalInput)
		if rate > 1 {
			rate = 1
		}
		prefixRateSum[i+1] += rate
		prefixRatedCount[i+1]++
	}

	for _, target := range chunk {
		end := target.at
		start := end.Add(-window)

		// [lo, hi) 为落在 [start, end] 内的样本下标区间。
		lo := sort.Search(len(times), func(i int) bool { return !times[i].Before(start) })
		hi := sort.Search(len(times), func(i int) bool { return times[i].After(end) })
		if hi <= lo {
			continue
		}

		hit := service.RecentCacheHitRate{Requests: hi - lo}
		ratedCount := prefixRatedCount[hi] - prefixRatedCount[lo]
		if ratedCount > 0 {
			rate := (prefixRateSum[hi] - prefixRateSum[lo]) / float64(ratedCount)
			hit.Rate = &rate
		}
		result[target.id] = hit
	}
}
