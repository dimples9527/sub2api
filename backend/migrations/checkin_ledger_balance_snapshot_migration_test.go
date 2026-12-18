package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCheckInLedgerBalanceSnapshotMigration 校验 273 号迁移为积分流水补充到账前后余额快照列。
func TestCheckInLedgerBalanceSnapshotMigration(t *testing.T) {
	content, err := FS.ReadFile("273_add_checkin_ledger_balance_snapshot.sql")
	require.NoError(t, err)

	// 去掉注释行后按分号拆分语句。
	var body strings.Builder
	for _, line := range strings.Split(string(content), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			continue
		}
		body.WriteString(trimmed)
		body.WriteString(" ")
	}
	var stmts []string
	for _, stmt := range strings.Split(strings.TrimSpace(body.String()), ";") {
		if trimmed := strings.TrimSpace(stmt); trimmed != "" {
			stmts = append(stmts, trimmed)
		}
	}
	require.Len(t, stmts, 1, "迁移应只有一条 ALTER TABLE 语句")

	sql := stmts[0]
	require.Contains(t, sql, "ALTER TABLE checkin_point_ledger")
	require.Contains(t, sql, "balance_before_amount NUMERIC(18, 6) NOT NULL DEFAULT 0")
	require.Contains(t, sql, "balance_after_amount NUMERIC(18, 6) NOT NULL DEFAULT 0")
}
