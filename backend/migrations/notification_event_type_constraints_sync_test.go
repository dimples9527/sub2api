package migrations

import (
	"io/fs"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestNotificationEventTypeConstraintsStayInSync 防止供应商通知相关表的事件白名单再次漂移。
//
// 通知事件类型在订阅表、投递表、冷却表各有一份 CHECK 约束，派发链路会依次写入这三张表。
// 历史问题是 263 只放宽了订阅表和投递表，漏掉冷却表，导致账号级成本预警事件能落库、
// 通知却永远发不出去。以后新增通知事件类型时，这个用例会强制三张表的最终白名单保持一致，
// 少改任何一张表都会直接失败。
func TestNotificationEventTypeConstraintsStayInSync(t *testing.T) {
	files := migrationFilesInOrder(t)

	constraintRe := regexp.MustCompile(`ADD CONSTRAINT (supplier_notification_(?:subscriptions|deliveries|cooldowns)_type_ck)\s+CHECK\s*\(\s*event_type\s+IN\s*\(([^)]*)\)\s*\)`)
	valueRe := regexp.MustCompile(`'([a-z_]+)'`)

	allowedByConstraint := map[string]map[string]struct{}{}
	for _, name := range files {
		content, err := FS.ReadFile(name)
		require.NoError(t, err)
		normalized := strings.Join(strings.Fields(string(content)), " ")
		for _, match := range constraintRe.FindAllStringSubmatch(normalized, -1) {
			values := map[string]struct{}{}
			for _, value := range valueRe.FindAllStringSubmatch(match[2], -1) {
				values[value[1]] = struct{}{}
			}
			allowedByConstraint[match[1]] = values
		}
	}

	expected := map[string]struct{}{
		"balance_low":                {},
		"balance_recovered":          {},
		"balance_depletion_expected": {},
		"cost_overrun":               {},
		"cost_recovered":             {},
		"account_cost_overrun":       {},
		"account_cost_recovered":     {},
		"group_changed":              {},
		"group_account_abnormal":     {},
		"model_degradation_alert":    {},
	}

	for _, constraint := range []string{
		"supplier_notification_subscriptions_type_ck",
		"supplier_notification_deliveries_type_ck",
		"supplier_notification_cooldowns_type_ck",
	} {
		actual, ok := allowedByConstraint[constraint]
		require.True(t, ok, "迁移中缺少 %s 的最终定义", constraint)
		require.Equal(t, expected, actual, "%s 的事件类型白名单需与其它通知表保持一致", constraint)
	}
}

// migrationFilesInOrder 按数字前缀读取全部 SQL 迁移文件，保证应用约束的顺序与实际执行一致。
func migrationFilesInOrder(t *testing.T) []string {
	t.Helper()
	entries, err := fs.ReadDir(FS, ".")
	require.NoError(t, err)

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		files = append(files, entry.Name())
	}
	// 文件名以零填充数字前缀开头，字典序与实际迁移顺序一致（004b 等字母后缀也自然排在 005 之前）。
	sort.Strings(files)
	return files
}
