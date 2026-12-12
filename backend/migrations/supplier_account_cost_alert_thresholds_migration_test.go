package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSupplierAccountCostAlertThresholdsMigration 钉住 262 的账号级阈值表。
//
// 三条约束是这个设计的核心：
//   - 全局设置必须单行（id=1），避免出现多行「默认值」互相覆盖；
//   - 默认值是 1 元且由迁移插入，新部署不应处于「未配置」状态；
//   - 覆盖按 account_id 唯一，账号删除时级联清理，不留孤立配置。
func TestSupplierAccountCostAlertThresholdsMigration(t *testing.T) {
	content, err := FS.ReadFile("262_supplier_account_cost_alert_thresholds.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS supplier_account_cost_alert_settings")
	require.Contains(t, sql, "CONSTRAINT supplier_account_cost_alert_settings_single_row CHECK (id = 1)")
	require.Contains(t, sql, "amount NUMERIC(20, 6) NOT NULL DEFAULT 1")
	require.Contains(t, sql, "INSERT INTO supplier_account_cost_alert_settings (id, amount) VALUES (1, 1)")
	// 重复执行迁移不能把用户改过的阈值重置回 1。
	require.Contains(t, sql, "ON CONFLICT (id) DO NOTHING")

	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS supplier_account_cost_alert_overrides")
	require.Contains(t, sql, "REFERENCES supplier_provider_accounts(id) ON DELETE CASCADE")
	require.Contains(t, sql, "CONSTRAINT uq_supplier_account_cost_alert_overrides UNIQUE (account_id)")
}
