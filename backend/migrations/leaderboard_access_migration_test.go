package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestLeaderboardAccessSettingsMigration 校验排行榜可见性配置使用独立表并带默认配置。
func TestLeaderboardAccessSettingsMigration(t *testing.T) {
	content, err := FS.ReadFile("274_create_leaderboard_access_settings.sql")
	require.NoError(t, err)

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
	require.Len(t, stmts, 2, "迁移应包含建表与默认配置写入两条语句")

	createSQL := stmts[0]
	require.Contains(t, createSQL, "CREATE TABLE IF NOT EXISTS leaderboard_access_settings")
	require.Contains(t, createSQL, "mode VARCHAR(32) NOT NULL DEFAULT 'all'")
	require.Contains(t, createSQL, "CHECK (mode IN ('all', 'allowlist', 'blocklist', 'admin_only'))")
	require.Contains(t, createSQL, "user_ids JSONB NOT NULL DEFAULT '[]'::jsonb")
	require.NotContains(t, createSQL, "INTO settings", "排行榜配置不得复用系统 settings 表")
	require.NotContains(t, createSQL, "FROM settings", "排行榜配置不得复用系统 settings 表")

	insertSQL := stmts[1]
	require.Contains(t, insertSQL, "INSERT INTO leaderboard_access_settings")
	require.Contains(t, insertSQL, "VALUES (1, 'all', '[]'::jsonb)")
	require.Contains(t, insertSQL, "ON CONFLICT (id) DO NOTHING")
}

// TestDefaultLeaderboardAccessAdminOnlyMigration 校验默认可见性迁移改为仅管理员可见且不覆盖已保存配置。
func TestDefaultLeaderboardAccessAdminOnlyMigration(t *testing.T) {
	content, err := FS.ReadFile("275_default_leaderboard_access_admin_only.sql")
	require.NoError(t, err)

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
	require.Len(t, stmts, 2, "迁移应包含默认值调整与初始行更新两条语句")

	alterSQL := stmts[0]
	require.Contains(t, alterSQL, "ALTER TABLE leaderboard_access_settings")
	require.Contains(t, alterSQL, "ALTER COLUMN mode SET DEFAULT 'admin_only'")

	updateSQL := stmts[1]
	require.Contains(t, updateSQL, "UPDATE leaderboard_access_settings")
	require.Contains(t, updateSQL, "SET mode = 'admin_only'")
	require.Contains(t, updateSQL, "WHERE id = 1")
	require.Contains(t, updateSQL, "mode = 'all'")
	require.Contains(t, updateSQL, "user_ids = '[]'::jsonb")
	require.Contains(t, updateSQL, "updated_by IS NULL", "不得覆盖管理员已保存的配置")
}

// TestLeaderboardAccessStackedRulesMigration 校验可见性配置迁移为默认开关加允许/禁止名单的叠加结构。
func TestLeaderboardAccessStackedRulesMigration(t *testing.T) {
	content, err := FS.ReadFile("276_leaderboard_access_stacked_rules.sql")
	require.NoError(t, err)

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
	require.Len(t, stmts, 3, "迁移应包含字段新增、旧配置转换、旧字段清理三条语句")

	addSQL := stmts[0]
	require.Contains(t, addSQL, "ALTER TABLE leaderboard_access_settings")
	require.Contains(t, addSQL, "ADD COLUMN IF NOT EXISTS default_allowed BOOLEAN NOT NULL DEFAULT FALSE")
	require.Contains(t, addSQL, "ADD COLUMN IF NOT EXISTS allow_user_ids JSONB NOT NULL DEFAULT '[]'::jsonb")
	require.Contains(t, addSQL, "ADD COLUMN IF NOT EXISTS deny_user_ids JSONB NOT NULL DEFAULT '[]'::jsonb")

	convertSQL := stmts[1]
	require.Contains(t, convertSQL, "UPDATE leaderboard_access_settings")
	require.Contains(t, convertSQL, "mode IN ('all', 'blocklist') THEN TRUE ELSE FALSE")
	require.Contains(t, convertSQL, "mode = 'allowlist' THEN user_ids")
	require.Contains(t, convertSQL, "mode = 'blocklist' THEN user_ids")
	require.Contains(t, convertSQL, "WHERE id = 1")

	dropSQL := stmts[2]
	require.Contains(t, dropSQL, "DROP COLUMN IF EXISTS mode")
	require.Contains(t, dropSQL, "DROP COLUMN IF EXISTS user_ids")
}

// TestLeaderboardRuleSettingsMigration 校验排行榜脱敏规则使用独立配置表并默认保留前 3 个字符。
func TestLeaderboardRuleSettingsMigration(t *testing.T) {
	content, err := FS.ReadFile("277_create_leaderboard_rule_settings.sql")
	require.NoError(t, err)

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
	require.Len(t, stmts, 2, "迁移应包含建表与默认配置写入两条语句")

	createSQL := stmts[0]
	require.Contains(t, createSQL, "CREATE TABLE IF NOT EXISTS leaderboard_rule_settings")
	require.Contains(t, createSQL, "mask_prefix_length SMALLINT NOT NULL DEFAULT 3")
	require.Contains(t, createSQL, "CHECK (mask_prefix_length BETWEEN 1 AND 10)")
	require.NotContains(t, createSQL, "INTO settings", "排行榜配置不得复用系统 settings 表")
	require.NotContains(t, createSQL, "FROM settings", "排行榜配置不得复用系统 settings 表")

	insertSQL := stmts[1]
	require.Contains(t, insertSQL, "INSERT INTO leaderboard_rule_settings")
	require.Contains(t, insertSQL, "VALUES (1, 3)")
	require.Contains(t, insertSQL, "ON CONFLICT (id) DO NOTHING")
}
