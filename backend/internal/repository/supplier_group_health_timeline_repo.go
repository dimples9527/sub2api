package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// 分组健康时刻表的桶宽与保留期。
//
// 桶宽固定 5 分钟：与本地分组监控页 90 分钟窗口切 18 格的口径一致，写入时就对齐，
// 读取侧不再按 now 均分窗口，柱子不会因为刷新时间不同而漂到相邻桶。
const (
	supplierGroupHealthTimelineBucket         = 5 * time.Minute
	supplierGroupHealthTimelineRetention      = 90 * 24 * time.Hour
	supplierGroupHealthTimelinePruneBatchSize = 5000
	// 每次守护任务结束后回看多少分钟的历史来补写时间线。
	// 守护任务按账号各自的检查间隔触发（常见 600~1800 秒），回看 60 分钟足以覆盖本轮结论，
	// 也能兜住上一轮若被跳过/失败的缺口；写入是幂等的（同一桶同一账号 upsert），
	// 重叠部分只是把同样的值再覆盖一次。
	supplierGroupHealthTimelineCaptureLookback = 60 * time.Minute

	// 首次上线时时刻表还是空的：先用健康历史补 7 天，避免页面在头 90 分钟里全是灰格子。
	// 7 天足够覆盖 90 分钟 / 24 小时 / 7 天三个窗口，更长的历史需要运维手动回填。
	supplierGroupHealthTimelineSeedHistory = 7 * 24 * time.Hour
)

// supplierGroupHealthTimelineCaptureSQL 把健康历史里「当时开启调度」的账号结论落到分组时刻表。
//
// 三条口径都刻意在写入时定死，读取侧不再回查当前状态：
//   - 分组归属取写入这一刻的 account_groups（此刻的归属就是「当时」的归属）；
//   - 是否参与调度取 history.schedulable_before（检测发生那一刻它是否在接客），
//     而不是当前 accounts.schedulable —— 后者会让换号改写历史；
//   - bucket_at 当场对齐到 5 分钟，历史桶此后不再移动。
//
// 回看窗口内同一账号通常有多次检测、同一账号也可能同时属于多个分组，源行必然是重复的；
// Postgres 不允许同一条 INSERT 命中两遍冲突键（cannot affect row a second time），
// 所以先用 DISTINCT ON 按 (group_id, bucket_at) 只留最近一条，再 upsert。
const supplierGroupHealthTimelineCaptureSQL = `
INSERT INTO supplier_group_health_timeline AS timeline
    (group_id, bucket_at, account_id, account_name, status, latency_ms, source, updated_at)
SELECT DISTINCT ON (source_row.group_id, source_row.bucket_at)
       source_row.group_id,
       source_row.bucket_at,
       source_row.account_id,
       source_row.account_name,
       source_row.status,
       source_row.latency_ms,
       'health_guard',
       NOW()
FROM (
    SELECT account_group.group_id AS group_id,
           to_timestamp(floor(extract(epoch FROM history.checked_at) / 300) * 300) AS bucket_at,
           history.local_account_id AS account_id,
           COALESCE(history.local_account_name, '') AS account_name,
           history.status AS status,
           COALESCE(history.latency_ms, 0) AS latency_ms,
           history.checked_at AS checked_at,
           history.id AS history_id
    FROM supplier_account_health_history history
    JOIN account_groups account_group
      ON account_group.account_id = history.local_account_id
    JOIN groups local_group
      ON local_group.id = account_group.group_id
     AND local_group.deleted_at IS NULL
     AND local_group.status = $1
    WHERE history.checked_at >= $2
      AND history.checked_at <= $3
      AND history.status IN ('healthy', 'slow', 'failed', 'unavailable')
      AND history.schedulable_before = TRUE
) source_row
ORDER BY source_row.group_id, source_row.bucket_at, source_row.checked_at DESC, source_row.history_id DESC
ON CONFLICT (group_id, bucket_at, account_id) DO UPDATE
SET status = EXCLUDED.status,
    latency_ms = EXCLUDED.latency_ms,
    account_name = EXCLUDED.account_name,
    updated_at = NOW()`

// recordGroupHealthTimelineBetween 在给定时间范围内把健康历史补写进分组时刻表。
func recordGroupHealthTimelineBetween(ctx context.Context, db *sql.DB, since, until time.Time) (int64, error) {
	if db == nil {
		return 0, fmt.Errorf("分组健康时刻表仓储未初始化")
	}
	if until.IsZero() {
		until = time.Now().UTC()
	}
	if !since.Before(until) {
		return 0, nil
	}
	res, err := db.ExecContext(ctx, supplierGroupHealthTimelineCaptureSQL, service.StatusActive, since.UTC(), until.UTC())
	if err != nil {
		return 0, fmt.Errorf("写入分组健康时刻表失败: %w", err)
	}
	affected, _ := res.RowsAffected()
	return affected, nil
}

// RecordGroupHealthTimeline 由守护任务出口调用：把本轮刚产生的健康结论定格到分组时刻表。
func (r *supplierAccountHealthGuardRepository) RecordGroupHealthTimeline(ctx context.Context, until time.Time) error {
	if until.IsZero() {
		until = time.Now().UTC()
	}
	// 表还空着说明是首次上线：先补一段历史，再走增量，页面不会在开头几十分钟里没有曲线。
	if _, err := seedGroupHealthTimelineIfEmpty(ctx, r.db, until); err != nil {
		return err
	}
	if _, err := recordGroupHealthTimelineBetween(ctx, r.db, until.Add(-supplierGroupHealthTimelineCaptureLookback), until); err != nil {
		return err
	}
	// 保留期清理挂在写入出口上：一天跑不到几次，靠 bucket_at 索引按范围删，代价可忽略，
	// 也不需要再单独引一条定时任务。清理失败不影响本轮回写结果，由调用方按告警处理。
	_, err := pruneGroupHealthTimeline(ctx, r.db, until.Add(-supplierGroupHealthTimelineRetention))
	return err
}

// seedGroupHealthTimelineIfEmpty 仅在表为空时用健康历史补一段，返回补写行数。
//
// 判定与写入不在同一个事务里：并发守护任务可能同时判定为空并各自补一遍，
// 由于写入口是 upsert，重复补写只会得到同样的行，不需要加锁。
func seedGroupHealthTimelineIfEmpty(ctx context.Context, db *sql.DB, until time.Time) (int64, error) {
	var exists bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM supplier_group_health_timeline)`).Scan(&exists); err != nil {
		return 0, fmt.Errorf("检查分组健康时刻表是否为空失败: %w", err)
	}
	if exists {
		return 0, nil
	}
	return recordGroupHealthTimelineBetween(ctx, db, until.Add(-supplierGroupHealthTimelineSeedHistory), until)
}

// BackfillGroupHealthTimeline 按给定起点回填历史结论，用于上线初期的曲线补齐。
func (r *supplierAccountHealthGuardRepository) BackfillGroupHealthTimeline(ctx context.Context, since time.Time) (int64, error) {
	return recordGroupHealthTimelineBetween(ctx, r.db, since, time.Now().UTC())
}

// pruneGroupHealthTimeline 分批物理删除保留期之外的行，返回删除总量。
//
// 用 ctid 批删而不是按 (group_id, bucket_at) 反查：bucket_at 上已有索引，子查询可以直接
// 取到一批待删行，不必再拼复合条件。
func pruneGroupHealthTimeline(ctx context.Context, db *sql.DB, cutoff time.Time) (int64, error) {
	var total int64
	for {
		res, err := db.ExecContext(ctx, `
DELETE FROM supplier_group_health_timeline
WHERE ctid IN (
    SELECT ctid FROM supplier_group_health_timeline
    WHERE bucket_at < $1
    LIMIT $2
)`, cutoff.UTC(), supplierGroupHealthTimelinePruneBatchSize)
		if err != nil {
			return total, fmt.Errorf("清理分组健康时刻表失败: %w", err)
		}
		deleted, _ := res.RowsAffected()
		total += deleted
		if deleted < supplierGroupHealthTimelinePruneBatchSize {
			return total, nil
		}
		select {
		case <-ctx.Done():
			return total, ctx.Err()
		default:
		}
	}
}

// supplierGroupHealthTimelineAggregateSQL 按「绝对对齐」的输出桶聚合。
//
// 桶边界由 windowStart（= 现在所在桶的结束时刻 - 窗口长度）决定，而 windowStart 本身
// 落在桶宽整数倍上，所以两次刷新之间只要没有跨过桶边界，切出来的桶就完全一致。
const supplierGroupHealthTimelineAggregateSQL = `
WITH agg AS (
    SELECT group_id,
           floor(extract(epoch FROM (bucket_at - $2)) / $3)::int AS bucket_index,
           COUNT(*) AS total,
           COUNT(*) FILTER (WHERE status IN ('healthy', 'slow')) AS available,
           AVG(NULLIF(latency_ms, 0)) AS avg_latency
    FROM supplier_group_health_timeline
    WHERE group_id = ANY($1)
      AND bucket_at >= $2
      AND bucket_at < $4
    GROUP BY 1, 2
)
SELECT group_id, bucket_index, total, available, COALESCE(avg_latency, 0)
FROM agg
WHERE bucket_index >= 0 AND bucket_index < $5
ORDER BY group_id, bucket_index`

// ListLocalGroupHealthTimelineTrends 读分组健康时刻表并聚合成趋势，替代原先「读守护任务 JSONB
// 明细 + 按当前调度状态过滤」的现算路径。历史桶因此不再随换号或分组关系变化而改写。
func ListLocalGroupHealthTimelineTrends(ctx context.Context, db *sql.DB, params service.SupplierProviderGroupHealthTrendParams) ([]service.SupplierProviderGroupHealthTrend, error) {
	if db == nil {
		return nil, fmt.Errorf("分组健康时刻表仓储未初始化")
	}
	groupIDs := make([]int64, 0, len(params.GroupIDs))
	seen := make(map[int64]struct{}, len(params.GroupIDs))
	for _, groupID := range params.GroupIDs {
		if groupID <= 0 {
			continue
		}
		if _, exists := seen[groupID]; exists {
			continue
		}
		seen[groupID] = struct{}{}
		groupIDs = append(groupIDs, groupID)
	}
	if len(groupIDs) == 0 {
		return []service.SupplierProviderGroupHealthTrend{}, nil
	}

	period := params.Period
	if period <= 0 {
		period = 90 * time.Minute
	}
	bucketCount := params.BucketCount
	if bucketCount <= 0 {
		bucketCount = 18
	}
	now := params.Now
	if now.IsZero() {
		now = time.Now()
	}
	now = now.UTC()
	bucketDuration := period / time.Duration(bucketCount)
	if bucketDuration <= 0 {
		bucketDuration = time.Minute
	}
	// 桶边界按桶宽对齐到绝对时间（epoch 的整数倍），而不是「now 减窗口」：
	// 同一格内的多次刷新切出来的桶完全相同，历史柱子不会因为刷新时间不同而平移。
	// 右端取当前格的**结束时刻**，让最新一格也包含刚写入的数据；它最多比 now 晚一格，
	// 对 90 分钟视图是 5 分钟、对 30 天视图是一格内的零头。
	// 这里必须用 epoch 取整而不是 time.Truncate：后者以公元 1 年为基准，桶宽不能整除一天时
	// （如 30 天 / 18 = 40 小时）会把窗口右端推到几十小时之前，丢掉最近的数据。
	bucketSeconds := int64(bucketDuration / time.Second)
	if bucketSeconds <= 0 {
		bucketSeconds = 60
	}
	windowEnd := time.Unix((now.Unix()/bucketSeconds+1)*bucketSeconds, 0).UTC()
	windowStart := windowEnd.Add(-period)

	if params.AllHistory {
		var earliest sql.NullTime
		if err := db.QueryRowContext(ctx, `
SELECT MIN(bucket_at) FROM supplier_group_health_timeline WHERE group_id = ANY($1)`,
			pq.Array(groupIDs)).Scan(&earliest); err != nil {
			return nil, fmt.Errorf("读取分组健康时刻表起始时间失败: %w", err)
		}
		if earliest.Valid && earliest.Time.Before(windowStart) {
			windowStart = earliest.Time.UTC()
			span := windowEnd.Sub(windowStart)
			if span > 0 {
				bucketDuration = span / time.Duration(bucketCount)
				if bucketDuration <= 0 {
					bucketDuration = time.Minute
				}
			}
		}
	}

	rows, err := db.QueryContext(ctx, supplierGroupHealthTimelineAggregateSQL,
		pq.Array(groupIDs), windowStart, bucketDuration.Seconds(), windowEnd, bucketCount)
	if err != nil {
		return nil, fmt.Errorf("查询分组健康时刻表失败: %w", err)
	}
	defer func() { _ = rows.Close() }()

	type bucketAgg struct {
		total     int
		available int
		latency   float64
	}
	byGroup := make(map[int64]map[int]bucketAgg, len(groupIDs))
	for rows.Next() {
		var groupID int64
		var bucketIndex, total, available int
		var avgLatency float64
		if err := rows.Scan(&groupID, &bucketIndex, &total, &available, &avgLatency); err != nil {
			return nil, fmt.Errorf("扫描分组健康时刻表聚合结果失败: %w", err)
		}
		if byGroup[groupID] == nil {
			byGroup[groupID] = make(map[int]bucketAgg, bucketCount)
		}
		byGroup[groupID][bucketIndex] = bucketAgg{total: total, available: available, latency: avgLatency}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历分组健康时刻表聚合结果失败: %w", err)
	}

	trends := make([]service.SupplierProviderGroupHealthTrend, 0, len(byGroup))
	for _, groupID := range groupIDs {
		buckets, ok := byGroup[groupID]
		if !ok {
			continue
		}
		trend := service.SupplierProviderGroupHealthTrend{
			GroupID: groupID,
			Source:  service.SupplierProviderGroupHealthTrendSource,
			Trend:   make([]service.SupplierProviderGroupHealthTrendPoint, 0, bucketCount),
		}
		var latestPoint *service.SupplierProviderGroupHealthTrendPoint
		for bucketIndex := 0; bucketIndex < bucketCount; bucketIndex++ {
			pointTime := windowStart.Add(time.Duration(bucketIndex+1) * bucketDuration)
			agg, exists := buckets[bucketIndex]
			point := service.SupplierProviderGroupHealthTrendPoint{
				Time: pointTime.UTC(),
				Tone: "gray",
			}
			if exists && agg.total > 0 {
				point.Availability = service.SupplierProviderGroupHealthTrendAvailability(agg.available, agg.total)
				point.Latency = int64(agg.latency)
				point.TestedAccountCount = agg.total
				point.Tone = service.SupplierProviderGroupHealthTrendTone(point.Availability)
			}
			trend.Trend = append(trend.Trend, point)
			if point.TestedAccountCount > 0 {
				pointCopy := point
				latestPoint = &pointCopy
			}
		}
		if latestPoint == nil {
			continue
		}
		trend.Availability = latestPoint.Availability
		trend.Latency = latestPoint.Latency
		trend.Time = latestPoint.Time
		trends = append(trends, trend)
	}
	return trends, nil
}
