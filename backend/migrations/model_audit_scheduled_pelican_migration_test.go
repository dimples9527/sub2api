package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestModelAuditScheduledPelicanMigration 钉住 266 的定时鹈鹕测试配置表与审核字段。
//
// 迁移必须幂等：建表用 IF NOT EXISTS，加列用 ADD COLUMN IF NOT EXISTS；
// 存量记录靠默认值落为 manual + approved，保证现有历史墙不受影响。
func TestModelAuditScheduledPelicanMigration(t *testing.T) {
	content, err := FS.ReadFile("266_model_audit_scheduled_pelican.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS model_audit_schedules")
	require.Contains(t, sql, "CONSTRAINT uq_model_audit_schedules_group UNIQUE (group_id)")
	require.Contains(t, sql, "ALTER TABLE model_audit_runs")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS trigger_source TEXT NOT NULL DEFAULT 'manual'")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS schedule_id BIGINT")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS review_status TEXT NOT NULL DEFAULT 'approved'")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS reviewed_by BIGINT")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS reviewed_at TIMESTAMPTZ")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS review_note TEXT NOT NULL DEFAULT ''")
	require.Contains(t, sql, "CREATE INDEX IF NOT EXISTS idx_model_audit_runs_scheduled_review")

	// 沿用 249 的安全口径：配置表与记录表都不得存放密钥明文列。
	require.NotContains(t, sql, "api_key")
}
