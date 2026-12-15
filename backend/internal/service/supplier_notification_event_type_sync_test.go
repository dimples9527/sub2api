package service

import (
	"io/fs"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

// TestNotificationEventTypesMatchDatabaseConstraints 校验应用层白名单与数据库最终约束一致。
//
// 通知事件类型同时存在于 dispatcher 的 isValidSupplierNotificationEventType 和三张通知表的
// event_type CHECK 约束里。历史问题是数据库少了一种类型，应用层放行后落库失败且被静默吞掉。
// 以后新增通知事件类型时，这个用例要求应用白名单与三张表的最终迁移约束同步演进。
func TestNotificationEventTypesMatchDatabaseConstraints(t *testing.T) {
	constraintRe := regexp.MustCompile(`ADD CONSTRAINT (supplier_notification_(?:subscriptions|deliveries|cooldowns)_type_ck)\s+CHECK\s*\(\s*event_type\s+IN\s*\(([^)]*)\)\s*\)`)
	valueRe := regexp.MustCompile(`'([a-z_]+)'`)

	entries, err := fs.ReadDir(migrations.FS, ".")
	require.NoError(t, err)
	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)

	allowedByConstraint := map[string]map[string]struct{}{}
	allEventTypes := map[string]struct{}{}
	for _, name := range files {
		content, readErr := migrations.FS.ReadFile(name)
		require.NoError(t, readErr)
		normalized := strings.Join(strings.Fields(string(content)), " ")
		for _, match := range constraintRe.FindAllStringSubmatch(normalized, -1) {
			values := map[string]struct{}{}
			for _, value := range valueRe.FindAllStringSubmatch(match[2], -1) {
				values[value[1]] = struct{}{}
				allEventTypes[value[1]] = struct{}{}
			}
			allowedByConstraint[match[1]] = values
		}
	}

	appAllowed := map[string]struct{}{}
	for _, eventType := range supportedSupplierNotificationEventTypes {
		require.True(t, isValidSupplierNotificationEventType(eventType))
		appAllowed[eventType] = struct{}{}
	}
	require.Equal(t, len(supportedSupplierNotificationEventTypes), len(appAllowed), "dispatcher 白名单存在重复类型")
	require.Equal(t, allEventTypes, appAllowed, "dispatcher 白名单需与迁移中的通知事件类型一致")

	for _, constraint := range []string{
		"supplier_notification_subscriptions_type_ck",
		"supplier_notification_deliveries_type_ck",
		"supplier_notification_cooldowns_type_ck",
	} {
		require.Equal(t, allEventTypes, allowedByConstraint[constraint], "%s 需包含全部通知事件类型", constraint)
	}
}
