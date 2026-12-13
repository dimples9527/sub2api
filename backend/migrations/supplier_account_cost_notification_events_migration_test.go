package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSupplierAccountCostNotificationEventsMigration 钉住 263 对事件类型白名单的放宽。
//
// 订阅和投递两张表的 CHECK 原本只枚举供应商级事件，新增账号级事件类型后
// 写入订阅会被约束拒绝，表现为接口 500。两张表必须同时放宽，否则订阅成功、
// 投递仍失败。
func TestSupplierAccountCostNotificationEventsMigration(t *testing.T) {
	content, err := FS.ReadFile("263_supplier_account_cost_notification_events.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "DROP CONSTRAINT IF EXISTS supplier_notification_subscriptions_type_ck")
	require.Contains(t, sql, "DROP CONSTRAINT IF EXISTS supplier_notification_deliveries_type_ck")
	require.Contains(t, sql, "ADD CONSTRAINT supplier_notification_subscriptions_type_ck CHECK (event_type IN (")
	require.Contains(t, sql, "ADD CONSTRAINT supplier_notification_deliveries_type_ck CHECK (event_type IN (")

	// 新类型必须在两张表里都出现，且原有的供应商级类型不能漏掉。
	for _, eventType := range []string{"account_cost_overrun", "account_cost_recovered"} {
		require.Equal(t, 2, strings.Count(sql, eventType), "event type %s should appear in both tables", eventType)
	}
	for _, eventType := range []string{"balance_low", "cost_overrun", "group_changed"} {
		require.Contains(t, sql, eventType)
	}
}
