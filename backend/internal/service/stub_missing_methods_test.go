package service

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

// 本文件集中补齐测试桩缺失的接口方法。
//
// 合并 main 后若干仓储接口新增了方法（ClearModelRateLimit、GetBatchGroupOutputTPS、
// QueryGroupOutputTPS），账号成本能力又给 SupplierProviderDataRepository 加了
// ListAccountCostAlertEvents / CreateAccountEvent，分布在多个测试文件里的桩没有同步，
// 导致整个 service 包测试无法编译。桩按零值实现即可：这些方法不参与断言。
// 集中放在一处，避免下次接口再变时到处改。

func (s *batchAccountTestRepo) ClearModelRateLimit(context.Context, int64, string) error {
	return nil
}

func (s *usageBatchLogRepoStub) GetBatchGroupOutputTPS(context.Context, []int64, time.Time, time.Time) (map[int64]*usagestats.BatchGroupOutputTPS, error) {
	return nil, nil
}

func (s *opsRepoMock) QueryGroupOutputTPS(context.Context, *OpsGroupOutputTPSFilter) (*OpsGroupOutputTPS, error) {
	return nil, nil
}

func (s *usageBatchLogRepoStub) RecentCacheHitRates(context.Context, []int64, int64, RecentCacheScope) (map[int64]RecentCacheHitRate, error) {
	return nil, nil
}

// 账号成本能力给 SupplierProviderDataRepository 新增了事件查询；
// 这些桩只服务其他用例，返回空结果即可。

func (s *supplierProviderDataRepoStub) ListAccountCostAlertEvents(context.Context, SupplierAccountCostAlertListParams) (SupplierAccountCostAlertListResult, error) {
	return SupplierAccountCostAlertListResult{}, nil
}

func (s *supplierProviderMonitorAutoMatchDataStub) ListAccountCostAlertEvents(context.Context, SupplierAccountCostAlertListParams) (SupplierAccountCostAlertListResult, error) {
	return SupplierAccountCostAlertListResult{}, nil
}

func (s *supplierProviderRateDataRepoStub) ListAccountCostAlertEvents(context.Context, SupplierAccountCostAlertListParams) (SupplierAccountCostAlertListResult, error) {
	return SupplierAccountCostAlertListResult{}, nil
}

func (s *supplierRateGuardChangeLogDataRepoStub) ListAccountCostAlertEvents(context.Context, SupplierAccountCostAlertListParams) (SupplierAccountCostAlertListResult, error) {
	return SupplierAccountCostAlertListResult{}, nil
}

// 账号级超额事件写入，桩不参与断言，返回 nil 即可。
func (s *supplierCostAlertRepoStub) CreateAccountEvent(context.Context, *SupplierAccountCostAlertEvent) error {
	return nil
}

// 账号成本明细读模型：桩不参与断言，返回空结果。

func (s *supplierProviderDataRepoStub) ListAccountCosts(context.Context, SupplierAccountCostListParams) (SupplierAccountCostListResult, error) {
	return SupplierAccountCostListResult{}, nil
}

func (s *supplierProviderMonitorAutoMatchDataStub) ListAccountCosts(context.Context, SupplierAccountCostListParams) (SupplierAccountCostListResult, error) {
	return SupplierAccountCostListResult{}, nil
}

func (s *supplierProviderRateDataRepoStub) ListAccountCosts(context.Context, SupplierAccountCostListParams) (SupplierAccountCostListResult, error) {
	return SupplierAccountCostListResult{}, nil
}

func (s *supplierRateGuardChangeLogDataRepoStub) ListAccountCosts(context.Context, SupplierAccountCostListParams) (SupplierAccountCostListResult, error) {
	return SupplierAccountCostListResult{}, nil
}

// 上游花费诊断查询：桩不参与断言，返回空结果即可。

func (s *supplierProviderDataRepoStub) ListAccountCostAttribution(context.Context, SupplierAccountCostAttributionParams) (SupplierAccountCostAttributionResult, error) {
	return SupplierAccountCostAttributionResult{}, nil
}

func (s *supplierProviderMonitorAutoMatchDataStub) ListAccountCostAttribution(context.Context, SupplierAccountCostAttributionParams) (SupplierAccountCostAttributionResult, error) {
	return SupplierAccountCostAttributionResult{}, nil
}

func (s *supplierProviderRateDataRepoStub) ListAccountCostAttribution(context.Context, SupplierAccountCostAttributionParams) (SupplierAccountCostAttributionResult, error) {
	return SupplierAccountCostAttributionResult{}, nil
}

func (s *supplierRateGuardChangeLogDataRepoStub) ListAccountCostAttribution(context.Context, SupplierAccountCostAttributionParams) (SupplierAccountCostAttributionResult, error) {
	return SupplierAccountCostAttributionResult{}, nil
}

// 账号级阈值配置的读写：测试桩返回零值。
func (s *supplierCostAlertRepoStub) GetAccountCostAlertSettings(context.Context) (*SupplierAccountCostAlertSettings, error) {
	return nil, nil
}

func (s *supplierCostAlertRepoStub) UpdateAccountCostAlertSettings(context.Context, decimal.Decimal) (*SupplierAccountCostAlertSettings, error) {
	return nil, nil
}

func (s *supplierCostAlertRepoStub) ListAccountCostAlertOverrides(context.Context) ([]SupplierAccountCostAlertOverride, error) {
	return nil, nil
}

func (s *supplierCostAlertRepoStub) GetAccountCostAlertOverride(context.Context, int64) (*SupplierAccountCostAlertOverride, error) {
	return nil, nil
}

func (s *supplierCostAlertRepoStub) UpsertAccountCostAlertOverride(context.Context, int64, decimal.Decimal) (*SupplierAccountCostAlertOverride, error) {
	return nil, nil
}

func (s *supplierCostAlertRepoStub) DeleteAccountCostAlertOverride(context.Context, int64) error {
	return nil
}

// systemOnePolicyAccountRepo 嵌入了 AccountRepository 接口但未实现 UpdateExtra，
// 测试落库账号测试状态时会命中 nil 接口直接 panic。这里补零值实现。
func (r *systemOnePolicyAccountRepo) UpdateExtra(context.Context, int64, map[string]any) error {
	return nil
}
