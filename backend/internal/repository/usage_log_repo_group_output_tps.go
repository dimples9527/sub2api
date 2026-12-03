package repository

import (
	"context"
	"time"

	"github.com/lib/pq"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// 最大 TPS 的固定样本门槛。列表接口无法交互调参，
// 若不过滤，几十毫秒的短请求会把最大值放大到几百 tok/s，失去参考价值。
const (
	minTPSOutputTokens = 50
	minTPSDurationMs   = 500
)

// GetBatchGroupOutputTPS 批量统计多个分组在时间窗口内的输出 TPS。
//
// 统计范围是分组下所有用户的全部请求，不按 api_key_id 或 user_id 过滤：
// 分组是共享资源，同一分组内的密钥走同一批上游通道，速度应当一致。
// 平均值使用全部有效样本（与使用记录页、运维看板同口径），
// 最大值额外套用固定门槛，避免短请求造成的假峰值。
func (r *usageLogRepository) GetBatchGroupOutputTPS(
	ctx context.Context,
	groupIDs []int64,
	startTime, endTime time.Time,
) (map[int64]*usagestats.BatchGroupOutputTPS, error) {
	result := make(map[int64]*usagestats.BatchGroupOutputTPS)
	normalizedIDs := normalizePositiveInt64IDs(groupIDs)
	if len(normalizedIDs) == 0 {
		return result, nil
	}

	if endTime.IsZero() {
		endTime = time.Now()
	}
	if startTime.IsZero() {
		startTime = endTime.Add(-time.Hour)
	}

	// 先为每个请求的分组填零值，保证调用方拿到的 map 覆盖全部入参，
	// 窗口内没有请求的分组也能直接展示「—」而不是缺键。
	for _, id := range normalizedIDs {
		result[id] = &usagestats.BatchGroupOutputTPS{GroupID: id}
	}

	// usage_logs 上有 (group_id, created_at) 索引，按分组取最近窗口是索引扫描。
	query := `
		WITH rates AS (
			SELECT
				ul.group_id,
				ul.output_tokens,
				ul.duration_ms,
				ul.output_tokens * 1000.0 / ul.duration_ms AS tps
			FROM usage_logs ul
			WHERE ul.group_id = ANY($1)
			  AND ul.created_at >= $2
			  AND ul.created_at <  $3
			  AND ul.output_tokens > 0
			  AND ul.duration_ms > 0
			  AND ul.image_count = 0
			  AND ul.image_output_tokens = 0
			  AND COALESCE(ul.billing_mode, '') <> 'image'
			  AND ul.request_type IN ($4, $5, $6, $7)
		)
		SELECT
			group_id,
			COUNT(*)::bigint,
			COALESCE(AVG(tps), 0)::float8,
			COUNT(*) FILTER (WHERE output_tokens >= $8 AND duration_ms >= $9)::bigint,
			COALESCE(MAX(tps) FILTER (WHERE output_tokens >= $8 AND duration_ms >= $9), 0)::float8
		FROM rates
		GROUP BY group_id
	`

	rows, err := r.sql.QueryContext(
		ctx,
		query,
		pq.Array(normalizedIDs),
		startTime.UTC(),
		endTime.UTC(),
		int16(service.RequestTypeSync),
		int16(service.RequestTypeStream),
		int16(service.RequestTypeWSV2),
		int16(service.RequestTypeCyberBlocked),
		minTPSOutputTokens,
		minTPSDurationMs,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			groupID      int64
			sampleCount  int64
			avgTPS       float64
			maxQualified int64
			maxTPS       float64
		)
		if err := rows.Scan(&groupID, &sampleCount, &avgTPS, &maxQualified, &maxTPS); err != nil {
			return nil, err
		}
		entry, ok := result[groupID]
		if !ok {
			entry = &usagestats.BatchGroupOutputTPS{GroupID: groupID}
			result[groupID] = entry
		}
		entry.SampleCount = sampleCount
		entry.AvgTPS = avgTPS
		entry.MaxTPSSampleCount = maxQualified
		entry.MaxTPS = maxTPS
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
