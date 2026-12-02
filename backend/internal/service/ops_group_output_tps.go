package service

import (
	"context"
	"fmt"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	// ErrOpsGroupIDRequired 表示查询未提供有效的分组 ID。
	ErrOpsGroupIDRequired = infraerrors.BadRequest("OPS_GROUP_ID_REQUIRED", "group_id is required")
	// ErrOpsInvalidTimeRange 表示统计窗口非法（结束时间不晚于开始时间）。
	ErrOpsInvalidTimeRange = infraerrors.BadRequest("OPS_INVALID_TIME_RANGE", "invalid time range: end_time must be after start_time")
)

// OpsGroupOutputTPSFilter 描述单个分组输出 TPS 统计的查询条件。
type OpsGroupOutputTPSFilter struct {
	// GroupID 目标分组，必填且必须大于 0。
	GroupID int64
	// StartTime / EndTime 统计窗口，左闭右开。
	StartTime time.Time
	EndTime   time.Time
	// MinOutputTokens / MinDurationMs 只作用于最大 TPS 的样本门槛。
	// 单条请求的 duration_ms 是毫秒整数，几十毫秒的短请求会把 TPS 放大到无意义的量级，
	// 因此最大值的可信度需要用门槛单独约束；平均值仍使用全部有效样本。
	MinOutputTokens int
	MinDurationMs   int
}

// OpsGroupOutputTPS 是单个分组在统计窗口内的输出 TPS 汇总。
//
// 口径与使用记录页一致：output_tokens * 1000 / duration_ms，
// 分母为整次请求耗时（含首字等待），不扣减 first_token_ms。
type OpsGroupOutputTPS struct {
	GroupID   int64     `json:"group_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`

	// SampleCount 参与统计的请求数，已按图片、计费模式与请求类型过滤。
	SampleCount int64 `json:"sample_count"`

	// AvgTPSPerRequest 逐条等权平均，与运维看板「单次输出 TPS」同口径，
	// 反映典型单次请求速度，但对极短请求敏感。
	AvgTPSPerRequest float64 `json:"avg_tps_per_request"`
	// AvgTPSWeighted 总输出 token ÷ 总耗时，反映分组整体吞吐，
	// 长耗时大输出的请求权重更高。
	AvgTPSWeighted float64 `json:"avg_tps_weighted"`
	// P50TPS 中位数，比平均值更抗极端样本，适合作为「代表性速度」。
	P50TPS float64 `json:"p50_tps"`

	// MaxTPS 满足样本门槛的单条最大 TPS；没有满足门槛的样本时为 0。
	MaxTPS float64 `json:"max_tps"`
	// MaxTPSSampleCount 满足样本门槛的请求数，用于判断 MaxTPS 是否可信。
	MaxTPSSampleCount int64 `json:"max_tps_sample_count"`

	// MaxTPS 对应的具体请求，便于溯源异常快或异常慢的记录。
	MaxTPSRequestID    *string `json:"max_tps_request_id,omitempty"`
	MaxTPSModel        *string `json:"max_tps_model,omitempty"`
	MaxTPSOutputTokens *int    `json:"max_tps_output_tokens,omitempty"`
	MaxTPSDurationMs   *int    `json:"max_tps_duration_ms,omitempty"`

	TotalOutputTokens int64 `json:"total_output_tokens"`
	TotalDurationMs   int64 `json:"total_duration_ms"`
}

// GetGroupOutputTPS 返回指定分组在时间窗口内的输出 TPS 统计。
//
// 与运维看板共用同一套样本过滤规则，但平均值同时给出逐条等权和按耗时加权两种口径，
// 供调用方按用途选择，避免单一平均值被样本结构误导。
func (s *OpsService) GetGroupOutputTPS(ctx context.Context, filter *OpsGroupOutputTPSFilter) (*OpsGroupOutputTPS, error) {
	if s == nil || s.opsRepo == nil {
		return nil, fmt.Errorf("ops: repository not available")
	}
	if err := s.RequireMonitoringEnabled(ctx); err != nil {
		return nil, err
	}
	if filter == nil || filter.GroupID <= 0 {
		return nil, ErrOpsGroupIDRequired
	}
	if !filter.EndTime.After(filter.StartTime) {
		return nil, ErrOpsInvalidTimeRange
	}

	normalized := *filter
	if normalized.MinOutputTokens < 0 {
		normalized.MinOutputTokens = 0
	}
	if normalized.MinDurationMs < 0 {
		normalized.MinDurationMs = 0
	}
	return s.opsRepo.QueryGroupOutputTPS(ctx, &normalized)
}
