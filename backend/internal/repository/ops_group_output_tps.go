package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// groupOutputTPSSQL 一次查询同时产出平均值、中位数与最大值。
//
// 样本过滤与 ops 看板 queryOutputTPS 保持一致（排除图片、非 token 计费与非对话类请求类型），
// 保证同一分组在使用记录页、运维看板与本接口上看到的是同一批样本。
//
// qualified 只服务于最大 TPS：duration_ms 是毫秒整数，短请求会把 TPS 放大到无意义的量级，
// 因此最大值允许单独设置样本门槛，而平均值仍使用全部有效样本。
const groupOutputTPSSQL = `
WITH rates AS (
  SELECT
    ul.request_id,
    ul.model,
    ul.output_tokens,
    ul.duration_ms,
    ul.output_tokens * 1000.0 / ul.duration_ms AS tps
  FROM usage_logs ul
  WHERE ul.created_at >= $1
    AND ul.created_at <  $2
    AND ul.group_id = $3
    AND ul.output_tokens > 0
    AND ul.duration_ms > 0
    AND ul.image_count = 0
    AND ul.image_output_tokens = 0
    AND COALESCE(ul.billing_mode, '') <> 'image'
    AND ul.request_type IN (%s)
),
qualified AS (
  SELECT *
  FROM rates
  WHERE output_tokens >= $4
    AND duration_ms >= $5
)
SELECT
  (SELECT COUNT(*) FROM rates)::bigint,
  COALESCE((SELECT AVG(tps) FROM rates), 0)::float8,
  COALESCE((SELECT SUM(output_tokens) * 1000.0 / NULLIF(SUM(duration_ms), 0) FROM rates), 0)::float8,
  COALESCE((SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY tps) FROM rates), 0)::float8,
  COALESCE((SELECT SUM(output_tokens) FROM rates), 0)::bigint,
  COALESCE((SELECT SUM(duration_ms) FROM rates), 0)::bigint,
  (SELECT COUNT(*) FROM qualified)::bigint,
  COALESCE((SELECT MAX(tps) FROM qualified), 0)::float8,
  (SELECT request_id FROM qualified ORDER BY tps DESC LIMIT 1),
  (SELECT model FROM qualified ORDER BY tps DESC LIMIT 1),
  (SELECT output_tokens FROM qualified ORDER BY tps DESC LIMIT 1),
  (SELECT duration_ms FROM qualified ORDER BY tps DESC LIMIT 1)
`

// QueryGroupOutputTPS 统计指定分组在时间窗口内的输出 TPS。
func (r *opsRepository) QueryGroupOutputTPS(ctx context.Context, filter *service.OpsGroupOutputTPSFilter) (*service.OpsGroupOutputTPS, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("nil ops repository")
	}
	if filter == nil {
		return nil, fmt.Errorf("nil filter")
	}

	query := fmt.Sprintf(
		groupOutputTPSSQL,
		fmt.Sprintf("%d, %d, %d, %d",
			service.RequestTypeSync,
			service.RequestTypeStream,
			service.RequestTypeWSV2,
			service.RequestTypeCyberBlocked,
		),
	)

	var (
		out             service.OpsGroupOutputTPS
		maxRequestID    sql.NullString
		maxModel        sql.NullString
		maxOutputTokens sql.NullInt64
		maxDurationMs   sql.NullInt64
	)
	err := r.db.QueryRowContext(
		ctx,
		query,
		filter.StartTime.UTC(),
		filter.EndTime.UTC(),
		filter.GroupID,
		filter.MinOutputTokens,
		filter.MinDurationMs,
	).Scan(
		&out.SampleCount,
		&out.AvgTPSPerRequest,
		&out.AvgTPSWeighted,
		&out.P50TPS,
		&out.TotalOutputTokens,
		&out.TotalDurationMs,
		&out.MaxTPSSampleCount,
		&out.MaxTPS,
		&maxRequestID,
		&maxModel,
		&maxOutputTokens,
		&maxDurationMs,
	)
	if err != nil {
		return nil, err
	}

	out.GroupID = filter.GroupID
	out.StartTime = filter.StartTime.UTC()
	out.EndTime = filter.EndTime.UTC()
	if maxRequestID.Valid {
		value := maxRequestID.String
		out.MaxTPSRequestID = &value
	}
	if maxModel.Valid {
		value := maxModel.String
		out.MaxTPSModel = &value
	}
	if maxOutputTokens.Valid {
		value := int(maxOutputTokens.Int64)
		out.MaxTPSOutputTokens = &value
	}
	if maxDurationMs.Valid {
		value := int(maxDurationMs.Int64)
		out.MaxTPSDurationMs = &value
	}
	return &out, nil
}
