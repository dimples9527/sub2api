package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSupplierAccountCostNotificationCooldownsMigration 钉住 264 对冷却表事件类型白名单的补齐。
//
// 263 漏掉了 supplier_notification_cooldowns，导致账号级成本超额事件落库后
// 派发通知占用冷却席位时被 CHECK 拒绝，投递记录永远不生成。
func TestSupplierAccountCostNotificationCooldownsMigration(t *testing.T) {
	content, err := FS.ReadFile("264_supplier_account_cost_notification_cooldowns.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "DROP CONSTRAINT IF EXISTS supplier_notification_cooldowns_type_ck")
	require.Contains(t, sql, "ADD CONSTRAINT supplier_notification_cooldowns_type_ck CHECK (")
	require.Contains(t, sql, "event_type IN (")

	for _, eventType := range []string{
		"balance_low",
		"balance_recovered",
		"cost_overrun",
		"cost_recovered",
		"account_cost_overrun",
		"account_cost_recovered",
		"group_changed",
		"group_account_abnormal",
	} {
		require.Contains(t, sql, "'"+eventType+"'")
	}
}
