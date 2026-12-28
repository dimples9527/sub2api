package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestModelAuditRunSoftDeleteMigration 钉住 282：检测记录增加软删除字段，
// 默认为空以保持存量结果对普通用户可见。
func TestModelAuditRunSoftDeleteMigration(t *testing.T) {
	content, err := FS.ReadFile("282_model_audit_run_soft_delete.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "ALTER TABLE model_audit_runs")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS deleted_by BIGINT")
	require.Contains(t, sql, "CREATE INDEX IF NOT EXISTS idx_model_audit_runs_deleted_at")
}
