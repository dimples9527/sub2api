package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestModelAuditScheduleTaskMigration 钉住 281：定时配置增加题库题目字段，
// 默认留空以保持存量配置沿用题库首道生成题的旧行为。
func TestModelAuditScheduleTaskMigration(t *testing.T) {
	content, err := FS.ReadFile("281_model_audit_schedule_task.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "ALTER TABLE model_audit_schedules")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS task_type TEXT NOT NULL DEFAULT ''")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS task_key TEXT NOT NULL DEFAULT ''")
}
