package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestModelAuditMaxOutputTokensMigration 钉住 256 给检测记录加的输出上限列。
//
// 用 ADD COLUMN IF NOT EXISTS + NOT NULL DEFAULT 0 而不是新建表：迁移要求幂等，
// 且 249~255 已经落库，只能增量改。默认 0 表示「本列落地之前的历史行」——
// 新记录一律写解析后的确定值，所以 0 只出现在老数据上，展示层按「未记录」处理。
func TestModelAuditMaxOutputTokensMigration(t *testing.T) {
	content, err := FS.ReadFile("256_model_audit_max_output_tokens.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "ALTER TABLE model_audit_runs")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS max_output_tokens")
	require.Contains(t, sql, "NOT NULL DEFAULT 0")

	// 该列仍然不得成为存放凭据的地方（沿用 249 的安全口径）。
	require.NotContains(t, sql, "api_key")
}
