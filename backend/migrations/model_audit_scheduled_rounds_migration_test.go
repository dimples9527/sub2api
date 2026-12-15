package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestModelAuditScheduledRoundsMigration 钉住 267 的批次表与失败分类字段。
//
// 迁移必须幂等；旧检测记录 round_id / failure_category 保持空值或默认值，
// 不影响既有定时配置与历史墙。
func TestModelAuditScheduledRoundsMigration(t *testing.T) {
	content, err := FS.ReadFile("267_model_audit_scheduled_rounds.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS model_audit_rounds")
	require.Contains(t, sql, "schedule_id BIGINT NOT NULL")
	require.Contains(t, sql, "trigger_type TEXT NOT NULL DEFAULT 'cron'")
	require.Contains(t, sql, "status TEXT NOT NULL DEFAULT 'running'")
	require.Contains(t, sql, "success_models INTEGER NOT NULL DEFAULT 0")
	require.Contains(t, sql, "failed_models INTEGER NOT NULL DEFAULT 0")
	require.Contains(t, sql, "error_category TEXT NOT NULL DEFAULT ''")
	require.Contains(t, sql, "repeat_count INTEGER NOT NULL DEFAULT 1")
	require.Contains(t, sql, "notified_at TIMESTAMPTZ")
	require.Contains(t, sql, "alerted_at TIMESTAMPTZ")
	require.Contains(t, sql, "ALTER TABLE model_audit_runs")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS round_id BIGINT")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS failure_category TEXT NOT NULL DEFAULT ''")
	require.Contains(t, sql, "CREATE INDEX IF NOT EXISTS idx_model_audit_runs_round_created")

	// 与 249 / 266 一致：批次与记录表不得存放密钥明文。
	require.NotContains(t, sql, "api_key")
}
