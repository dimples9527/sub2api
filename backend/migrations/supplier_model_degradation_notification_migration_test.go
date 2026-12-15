package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSupplierModelDegradationNotificationMigration 钉住 268 的告警事件白名单。
//
// 订阅、投递、冷却与分组冷却四张表都必须包含 model_degradation_alert，
// 否则告警订阅保存或投递落库会被 CHECK 约束拒绝。
func TestSupplierModelDegradationNotificationMigration(t *testing.T) {
	content, err := FS.ReadFile("268_supplier_model_degradation_notification.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "supplier_notification_subscriptions_type_ck")
	require.Contains(t, sql, "supplier_notification_deliveries_type_ck")
	require.Contains(t, sql, "supplier_notification_cooldowns_type_ck")
	require.Contains(t, sql, "supplier_group_notification_cooldowns_type_ck")
	require.Equal(t, 4, strings.Count(sql, "'model_degradation_alert'"))
	require.Contains(t, sql, "'group_account_abnormal', 'model_degradation_alert'")
}
