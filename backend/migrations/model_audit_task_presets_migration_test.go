package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestModelAuditTaskPresetsMigration 钉住 278 的可维护题库表与默认数据。
//
// 迁移必须幂等；两个内置默认题按 (task_type, task_key) 唯一，重复执行不报错。
func TestModelAuditTaskPresetsMigration(t *testing.T) {
	content, err := FS.ReadFile("278_model_audit_task_presets.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS model_audit_task_presets")
	require.Contains(t, sql, "CONSTRAINT uq_model_audit_task_presets_type_key UNIQUE (task_type, task_key)")
	require.Contains(t, sql, "ON CONFLICT (task_type, task_key) DO NOTHING")
	require.Contains(t, sql, "'logic', 'candy-shape-flavor'")
	require.Contains(t, sql, "'render', 'pelican-bicycle'")
	require.Contains(t, sql, "{sceneClause}")
	require.Contains(t, sql, "{nonce}")
	require.Contains(t, sql, "热带海岛")
	require.NotContains(t, sql, "api_key")
}
