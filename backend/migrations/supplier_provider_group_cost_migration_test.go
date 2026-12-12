package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSupplierProviderGroupCostURLMigration 钉住 257 加的分组花费地址字段。
//
// 这个字段与 usage_cost_url 是两条独立的取数入口：后者是供应商维度汇总值，
// 拿不到分组拆分。两列都必须存在且默认空串 —— 空串代表「按供应商类型走内置默认」，
// 所以不能用 NULL，否则前端表单与类型模板继承都要额外判空。
func TestSupplierProviderGroupCostURLMigration(t *testing.T) {
	content, err := FS.ReadFile("257_supplier_provider_group_cost_url.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "ALTER TABLE supplier_providers ADD COLUMN IF NOT EXISTS group_cost_url TEXT NOT NULL DEFAULT ''")
	// 类型模板同步加列，新建供应商才能从模板继承默认地址。
	require.Contains(t, sql, "ALTER TABLE supplier_provider_types ADD COLUMN IF NOT EXISTS group_cost_url TEXT NOT NULL DEFAULT ''")
	// 不得把凭据或密钥塞进这个迁移。
	require.NotContains(t, sql, "api_key")
	require.NotContains(t, sql, "password")
}

// TestSupplierProviderGroupCostDailyMigration 钉住 258 建的分组花费日明细表。
//
// 这张表只承载「上游分组花费 + 本地分组花费」的比对明细，不参与成本审批：
//   - 唯一键必须是 (provider_id, stat_date, group_key)，同一天同一分组只留一行，写入可幂等 upsert；
//   - 必须区分 match_status，上游有花费但本地无映射是要人工处理的场景，不能混在正常行里；
//   - 必须区分 source，拉取失败时保留旧值并标 stale，绝不能用 0 覆盖真实成本；
//   - 上游口径以 actual_cost 为准，标价 cost 只作参考，两列都要落库。
func TestSupplierProviderGroupCostDailyMigration(t *testing.T) {
	content, err := FS.ReadFile("258_supplier_provider_group_cost_daily.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS supplier_provider_group_cost_daily")
	require.Contains(t, sql, "CONSTRAINT uq_supplier_provider_group_cost_daily UNIQUE (provider_id, stat_date, group_key)")
	require.Contains(t, sql, "upstream_actual_cost NUMERIC(20, 6) NOT NULL DEFAULT 0")
	require.Contains(t, sql, "upstream_cost NUMERIC(20, 6) NOT NULL DEFAULT 0")
	require.Contains(t, sql, "CHECK (match_status IN ('matched', 'unmatched'))")
	require.Contains(t, sql, "CHECK (source IN ('upstream', 'stale'))")
	require.Contains(t, sql, "idx_supplier_provider_group_cost_daily_unmatched")

	// 分组求和替换主口径后，原始汇总值必须另存，否则无法验证分组之和是否等于汇总。
	require.Contains(t, sql, "ALTER TABLE supplier_provider_cost_reviews ADD COLUMN IF NOT EXISTS upstream_summary_cost NUMERIC(20, 6) NULL")
	require.Contains(t, sql, "ALTER TABLE supplier_provider_cost_review_histories ADD COLUMN IF NOT EXISTS upstream_summary_cost NUMERIC(20, 6) NULL")
}
