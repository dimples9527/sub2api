package repository

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestSupplierLocalCostSQLConvertsSubscriptionQuotaToRechargeAmount(t *testing.T) {
	require.Equal(
		t,
		"CASE WHEN ul.billing_type = 1 THEN ul.actual_cost * COALESCE(scf.cost_factor, 1) ELSE ul.actual_cost END",
		supplierLocalCostSQL("ul"),
	)
	require.Equal(
		t,
		"CASE WHEN billing_type = 1 THEN actual_cost * COALESCE(scf.cost_factor, 1) ELSE actual_cost END",
		supplierLocalCostSQL(""),
	)
	require.Equal(
		t,
		"CASE WHEN usage_logs.billing_type = 1 THEN usage_logs.actual_cost * COALESCE(scf.cost_factor, 1) ELSE usage_logs.actual_cost END",
		supplierLocalCostUsageLogsSQL,
	)
	require.Equal(t, supplierLocalCostUsageLogsSQL, supplierLocalCostSQL("usage_logs"))
}

func TestSupplierSubscriptionCostFactorsCTEConvertsByPlanPriceAndQuota(t *testing.T) {
	require.Contains(t, supplierSubscriptionCostFactorsCTE, "BALANCE_RECHARGE_MULTIPLIER")
	require.Contains(t, supplierSubscriptionCostFactorsCTE, "plan.quota_limit")
	require.Contains(t, supplierSubscriptionCostFactorsCTE, "g.monthly_limit_usd * p.validity_days")
	require.Contains(t, supplierSubscriptionCostFactorsCTE, "g.weekly_limit_usd * p.validity_days")
	require.Contains(t, supplierSubscriptionCostFactorsCTE, "plan.for_sale DESC")
}

func TestSupplierProviderDataRepositoryListAccountsLocalCostNormalizesSubscriptionRows(t *testing.T) {
	repo, mock := newSupplierProviderDataRepoMock(t)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM supplier_provider_accounts a")).
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(0)))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT to_regclass('supplier_provider_account_cost_daily') IS NOT NULL")).
		WillReturnRows(sqlmock.NewRows([]string{"ready"}).AddRow(false))
	mock.ExpectQuery(regexp.QuoteMeta("SUM(CASE WHEN ul.billing_type = 1 THEN ul.actual_cost * COALESCE(scf.cost_factor, 1) ELSE ul.actual_cost END) AS local_cost")).
		WithArgs(int64(42), sqlmock.AnyArg(), sqlmock.AnyArg(), 20, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	result, err := repo.ListAccounts(context.Background(), service.SupplierProviderDataListParams{
		ProviderID: 42,
		Page:       1,
		PageSize:   20,
	})
	require.NoError(t, err)
	require.Zero(t, result.Total)
	require.NoError(t, mock.ExpectationsWereMet())
}
