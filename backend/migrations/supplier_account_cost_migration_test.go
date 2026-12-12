package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSupplierProviderAccountCostDailyMigration 钉住 260 建的 key 级成本日表与账号级预警事件表。
//
// 这张表是「账号成本列」和「账号级超额预警」共用的唯一数据源，几条约束不能松：
//   - 唯一键 (account_id, stat_date)：同一天同一账号只有一行，重复同步原地更新；
//   - local_cost 必须允许 NULL：未匹配本地账号是「取不到」，写成 0 会把整笔上游成本判成超额；
//   - 事件表必须独立于 supplier_cost_alert_events：后者有「同供应商仅一条 active」的唯一索引，
//     混放会撞索引，并让既有查询需要额外补 account_id IS NULL 条件。
func TestSupplierProviderAccountCostDailyMigration(t *testing.T) {
	content, err := FS.ReadFile("260_supplier_account_cost.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS supplier_provider_account_cost_daily")
	require.Contains(t, sql, "uq_supplier_provider_account_cost_daily ON supplier_provider_account_cost_daily(account_id, stat_date)")
	require.Contains(t, sql, "upstream_cost NUMERIC(20, 6) NOT NULL DEFAULT 0")
	require.Contains(t, sql, "local_cost NUMERIC(20, 6) NULL")

	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS supplier_account_cost_alert_events")
	require.Contains(t, sql, "CHECK (event_type IN ('account_cost_overrun', 'account_cost_recovered'))")
	require.Contains(t, sql, "CHECK (status IN ('active', 'resolved'))")
	require.Contains(t, sql, "uq_supplier_account_cost_alert_events_active_overrun")

	// 事件表刻意不带外键：账号删除后历史事件仍要可查，账号名已冗余存放。
	require.NotContains(t, sql, "supplier_account_cost_alert_events ( id BIGSERIAL PRIMARY KEY, provider_id BIGINT NOT NULL REFERENCES")
}

// TestSupplierAccountCostSyncTaskMigration 钉住 261 注册的账号成本同步任务。
func TestSupplierAccountCostSyncTaskMigration(t *testing.T) {
	content, err := FS.ReadFile("261_supplier_account_cost_sync_task.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "'supplier_account_cost_sync'")
	require.Contains(t, sql, "'供应商账号成本同步'")
	require.Contains(t, sql, "'@every 1h'")
	// 重复执行迁移不能把用户手动关掉的任务重新打开。
	require.Contains(t, sql, "enabled = supplier_automation_tasks.enabled")
}
