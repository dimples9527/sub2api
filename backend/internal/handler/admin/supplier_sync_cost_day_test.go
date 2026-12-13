package admin

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestSupplierSyncCostDayAcceptFormats 钉住日期解析的兼容范围。
//
// 核对行的 stat_date 是 time.Time，序列化后是 RFC3339，前端原样回传时
// 曾被按 YYYY-MM-DD 严格解析而报「日期无效」，所以这里同时接受两种写法。
func TestSupplierSyncCostDayAcceptFormats(t *testing.T) {
	cases := map[string]string{
		"2026-12-13":                "2026-12-13",
		"2026-12-13T00:00:00Z":      "2026-12-13",
		"2026-12-13T23:59:59+08:00": "2026-12-13",
		"  2026-12-13  ":            "2026-12-13",
	}
	for input, want := range cases {
		day, ok := supplierSyncCostDay(input)
		require.True(t, ok, "input=%q", input)
		require.Equal(t, want, day.Format("2006-01-02"), "input=%q", input)
	}

	// 空值表示「今天」，非法值必须明确失败，不能悄悄回落成今天。
	day, ok := supplierSyncCostDay("")
	require.True(t, ok)
	require.Equal(t, time.Now().Format("2006-01-02"), day.Format("2006-01-02"))

	_, ok = supplierSyncCostDay("not-a-date")
	require.False(t, ok)
	_, ok = supplierSyncCostDay("2026/12/13")
	require.False(t, ok)
}
