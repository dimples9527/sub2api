package service

import (
	"context"
	"time"
)

// SupplierAccountCostAttributionParams 是上游花费去向分析的查询条件。
// 单日维度：上游成本日表与健康守护记录都按自然日聚合，默认查当天。
type SupplierAccountCostAttributionParams struct {
	Date         time.Time
	ProviderID   int64
	Search       string
	OnlyAbnormal bool
}

// SupplierAccountCostAttributionRow 是某个上游账号在统计日的上游花费去向明细。
//
// 上游成本来自供应商账号成本日表；ExpectedCost 是按「本地用户真实用量 × 该上游账号倍率」
// 折算出的应付成本。两者差额 ExtraCost 为正，说明这笔钱不是本地用户请求按倍率产生的，
// 常见来源是健康守护测试请求、未绑定本地账号的消耗或上游计费偏差。
type SupplierAccountCostAttributionRow struct {
	StatDate       string `json:"stat_date"`
	ProviderID     int64  `json:"provider_id"`
	ProviderName   string `json:"provider_name"`
	AccountID      int64  `json:"account_id"`
	AccountName    string `json:"account_name"`
	UpstreamKey    string `json:"upstream_account_key"`
	LocalAccountID int64  `json:"local_account_id"`
	LocalAccount   string `json:"local_account_name"`
	// LocalAccountSchedulable 仅用于提示该账号是否参与调度；不可调度账号仍可能被健康守护高频检测。
	LocalAccountSchedulable bool    `json:"local_account_schedulable"`
	UpstreamCost            float64 `json:"upstream_cost"`
	UpstreamRate            float64 `json:"upstream_rate"`
	// UsageCost 是 usage_logs 里该本地账号的账号口径费用（total_cost × account_rate_multiplier）。
	UsageCost float64 `json:"usage_cost"`
	// ExpectedCost = UsageCost × UpstreamRate。
	ExpectedCost float64 `json:"expected_cost"`
	// ExtraCost = UpstreamCost - ExpectedCost；正数表示用量之外多出来的上游花费。
	ExtraCost float64 `json:"extra_cost"`
	// StandardCost / Revenue 分别对应用户标准价与用户实际扣费，供核对毛利。
	StandardCost float64 `json:"standard_cost"`
	Revenue      float64 `json:"revenue"`
	Requests     int64   `json:"requests"`
	// 健康守护测试统计（来自 supplier_account_health_history）。
	HealthTestCount     int64      `json:"health_test_count"`
	HealthFailedCount   int64      `json:"health_failed_count"`
	HealthModels        string     `json:"health_models"`
	LastHealthCheckedAt *time.Time `json:"last_health_checked_at,omitempty"`
	// ReasonCode 由服务层根据用量、绑定、测试次数与差额分类，前端据此展示原因。
	ReasonCode string `json:"reason_code"`
}

const (
	SupplierCostAttributionReasonUnbound      = "unbound_local_account"
	SupplierCostAttributionReasonIdleHealth   = "idle_health_tests"
	SupplierCostAttributionReasonIdleNoHealth = "idle_no_usage"
	SupplierCostAttributionReasonExtraHealth  = "usage_extra_with_health_tests"
	SupplierCostAttributionReasonExtra        = "usage_extra"
	SupplierCostAttributionReasonNormalHealth = "normal_with_health_tests"
	SupplierCostAttributionReasonNormal       = "normal"
)

// SupplierAccountCostAttributionSummary 是当前统计日与筛选范围内的汇总。
type SupplierAccountCostAttributionSummary struct {
	UpstreamCost         float64 `json:"upstream_cost"`
	ExpectedCost         float64 `json:"expected_cost"`
	UsageCost            float64 `json:"usage_cost"`
	ExtraCost            float64 `json:"extra_cost"`
	TotalAccounts        int64   `json:"total_accounts"`
	AbnormalAccountCount int64   `json:"abnormal_account_count"`
	IdleAccountCount     int64   `json:"idle_account_count"`
	HealthTestCount      int64   `json:"health_test_count"`
}

type SupplierAccountCostAttributionResult struct {
	Date    string                                `json:"date"`
	Items   []SupplierAccountCostAttributionRow   `json:"items"`
	Summary SupplierAccountCostAttributionSummary `json:"summary"`
}

// ListAccountCostAttribution 查询单日上游花费去向，供「上游花费诊断」页面展示。
func (s *SupplierProviderSyncService) ListAccountCostAttribution(ctx context.Context, params SupplierAccountCostAttributionParams) (SupplierAccountCostAttributionResult, error) {
	return s.dataRepo.ListAccountCostAttribution(ctx, params)
}
