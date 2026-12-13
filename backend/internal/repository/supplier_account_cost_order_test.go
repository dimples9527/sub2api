package repository

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSupplierAccountCostOrderByWhitelist 钉住排序键只走白名单。
//
// ORDER BY 是拼接进 SQL 的字符串，外部传入的 sort_by 一旦被直接拼进去就是注入面。
// 这里同时验证命中与未命中两种分支：未命中必须回落默认排序，而不是原样返回。
func TestSupplierAccountCostOrderByWhitelist(t *testing.T) {
	require.Equal(t, "profit ASC NULLS LAST", supplierAccountCostOrderBy("profit", "asc"))
	require.Equal(t, "c.upstream_cost DESC", supplierAccountCostOrderBy("upstream_cost", ""))
	require.Equal(t, "LOWER(a.name) ASC", supplierAccountCostOrderBy("account_name", "ASC"))

	const fallback = "c.stat_date DESC, profit ASC NULLS LAST, c.account_id ASC"
	require.Equal(t, fallback, supplierAccountCostOrderBy("", ""))
	// 任何非白名单值（含明显的注入片段）都必须回落，不能出现在结果里。
	require.Equal(t, fallback, supplierAccountCostOrderBy("c.id; DROP TABLE accounts", "desc"))
	require.Equal(t, fallback, supplierAccountCostOrderBy("stat_date--", "desc"))
	// delta 是改名前的旧键，现在必须回落而不是继续生效。
	require.Equal(t, fallback, supplierAccountCostOrderBy("delta", "asc"))
}

func TestSupplierAccountCostAlertOrderByWhitelist(t *testing.T) {
	require.Equal(t, "overrun_amount ASC", supplierAccountCostAlertOrderBy("overrun_amount", "asc"))
	require.Equal(t, "observed_at DESC", supplierAccountCostAlertOrderBy("observed_at", "desc"))

	const fallback = "observed_at DESC"
	require.Equal(t, fallback, supplierAccountCostAlertOrderBy("provider_name", "desc"))
	require.Equal(t, fallback, supplierAccountCostAlertOrderBy("(SELECT 1)", "desc"))
}
