package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSupplierBalanceDepletionClearLegacyOverridesMigration 钉住 283：
// 清理 279 遗留的三项默认覆盖值，让存量供应商真正继承全局默认参数。
func TestSupplierBalanceDepletionClearLegacyOverridesMigration(t *testing.T) {
	content, err := FS.ReadFile("283_supplier_balance_depletion_clear_legacy_overrides.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "UPDATE supplier_balance_alert_configs")
	require.Contains(t, sql, "depletion_window_seconds = NULL")
	require.Contains(t, sql, "depletion_minutes = NULL")
	require.Contains(t, sql, "depletion_min_drop = NULL")
	require.Contains(t, sql, "depletion_window_seconds = 1800")
	require.Contains(t, sql, "depletion_minutes = 60")
	require.Contains(t, sql, "depletion_min_drop = 1")
}
