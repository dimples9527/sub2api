package repository

import (
	"context"
	"database/sql"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestSupplierProviderDataRepositoryGetSupplierProviderAccount(t *testing.T) {
	repo, mock := newSupplierProviderDataRepoMock(t)
	mock.ExpectQuery(regexp.QuoteMeta("FROM supplier_provider_accounts a")).
		WithArgs(int64(10)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "provider_id", "name", "upstream_account_key", "name", "status",
			"group_key", "group_name", "effective_platform", "id", "remark",
		}).AddRow(10, 2, "供应商A", "123", "上游账号A", "active", "g1", "VIP", "anthropic", 88, "行备注"))

	row, err := repo.GetSupplierProviderAccount(context.Background(), 10)
	require.NoError(t, err)
	require.Equal(t, int64(10), row.ID)
	require.Equal(t, int64(2), row.ProviderID)
	require.Equal(t, "123", row.UpstreamKey)
	require.Equal(t, "上游账号A", row.Name)
	require.Equal(t, "anthropic", row.EffectivePlatform)
	require.Equal(t, "行备注", row.Remark)
	require.NotNil(t, row.LocalAccountID)
	require.Equal(t, int64(88), *row.LocalAccountID)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSupplierProviderDataRepositoryGetSupplierProviderAccountUnmatched(t *testing.T) {
	repo, mock := newSupplierProviderDataRepoMock(t)
	mock.ExpectQuery(regexp.QuoteMeta("FROM supplier_provider_accounts a")).
		WithArgs(int64(11)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "provider_id", "name", "upstream_account_key", "name", "status",
			"group_key", "group_name", "effective_platform", "id", "remark",
		}).AddRow(11, 2, "供应商A", "124", "上游账号B", "active", "g1", "VIP", "anthropic", nil, ""))

	row, err := repo.GetSupplierProviderAccount(context.Background(), 11)
	require.NoError(t, err)
	require.Nil(t, row.LocalAccountID)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSupplierProviderDataRepositoryGetGroupMappingByUpstreamKey(t *testing.T) {
	repo, mock := newSupplierProviderDataRepoMock(t)
	mock.ExpectQuery(regexp.QuoteMeta("FROM supplier_provider_groups g")).
		WithArgs(int64(2), "g1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "provider_id", "name", "upstream_group_key", "name",
			"rate_multiplier", "raw_status", "active", "local_group_id",
			"local_group_name", "local_group_platform", "upstream_platform", "effective_platform",
		}).AddRow(7, 2, "供应商A", "g1", "VIP", 1.0, "active", true, 77, "本地VIP", "anthropic", "openai", "openai"))

	mapping, err := repo.GetGroupMappingByUpstreamKey(context.Background(), 2, "g1")
	require.NoError(t, err)
	require.NotNil(t, mapping)
	require.NotNil(t, mapping.LocalGroupID)
	require.Equal(t, int64(77), *mapping.LocalGroupID)
	require.Equal(t, "openai", mapping.UpstreamPlatform)
	require.Equal(t, "openai", mapping.EffectivePlatform)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSupplierProviderDataRepositoryGetProviderCommonEffectivePlatform(t *testing.T) {
	repo, mock := newSupplierProviderDataRepoMock(t)
	mock.ExpectQuery(regexp.QuoteMeta("FROM supplier_provider_accounts a")).
		WithArgs(int64(2)).
		WillReturnRows(sqlmock.NewRows([]string{"platform"}).
			AddRow("openai").
			AddRow("anthropic").
			AddRow("anthropic").
			AddRow(""))

	platform, err := repo.GetProviderCommonEffectivePlatform(context.Background(), 2)
	require.NoError(t, err)
	require.Equal(t, service.PlatformAnthropic, platform)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSupplierProviderDataRepositoryGetSupplierProviderAccountNotFound(t *testing.T) {
	repo, mock := newSupplierProviderDataRepoMock(t)
	mock.ExpectQuery(regexp.QuoteMeta("FROM supplier_provider_accounts a")).
		WithArgs(int64(999)).
		WillReturnError(sql.ErrNoRows)

	_, err := repo.GetSupplierProviderAccount(context.Background(), 999)
	require.ErrorIs(t, err, service.ErrSupplierProviderAccountNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSupplierProviderDataRepositorySetUpstreamGroupPlatform(t *testing.T) {
	repo, mock := newSupplierProviderDataRepoMock(t)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE supplier_provider_groups")).
		WithArgs(int64(2), "VIP", "anthropic").
		WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.SetUpstreamGroupPlatform(context.Background(), 2, "VIP", "Anthropic"))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSupplierProviderDataRepositoryListAccountsExposesLocalAccountNotes(t *testing.T) {
	repo, mock := newSupplierProviderDataRepoMock(t)
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM supplier_provider_accounts a")).
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))
	// 列表查询必须选出本地账号 notes（与行级 remark 分开），供悬浮标签展示。
	mock.ExpectQuery(`(?s)a\.remark,\s*COALESCE\(matched_account\.notes, ''\) AS local_account_notes`).
		WithArgs(int64(42), sqlmock.AnyArg(), sqlmock.AnyArg(), 50, 0).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "provider_id", "provider_name", "upstream_account_key", "name", "status",
			"group_key", "group_name", "platform", "group_status", "rate_multiplier", "raw_status", "active",
			"last_seen_at", "inactive_at",
			"local_account_match_status", "local_account_match_count",
			"auto_match_status", "matched_upstream_name", "name_change_pending",
			"suspected_local_account_id", "suspected_local_account_name",
			"local_account_id", "local_account_name", "local_account_platform", "local_account_type", "platform_override", "effective_platform", "local_account_priority",
			"local_account_status", "local_account_schedulable",
			"local_account_last_test_status", "local_account_last_tested_at", "local_account_last_test_error", "local_account_last_test_latency_ms", "local_account_health_guard_last_checked_at",
			"local_account_health_guard_failure_count", "local_account_health_guard_healthy_count",
			"local_account_recent_health_sample_count", "local_account_recent_health_success_count", "local_account_recent_health_avg_latency_ms",
			"binding_groups",
			"supplier_current_balance", "supplier_today_cost", "supplier_estimated_days", "group_record_id", "group_record_delete_eligible",
			"remark", "local_account_notes", "local_cost_today", "upstream_cost_today",
		}).AddRow(
			int64(7), int64(42), "供应商A", "upstream-key", "上游账号", "active",
			"group-1", "VIP", "openai", "active", 1.5, "active", true, now, nil,
			"matched", 1, "manual", "上游账号", false, nil, "",
			int64(101), "本地账号", "openai", "apikey", "", "openai", 10,
			"active", true, "success", "", "", int64(0), "", 0, 0, 0, 0, int64(0), `[]`,
			0.0, 0.0, nil, nil, false,
			"行级备注", "本地账号备注内容", nil, nil,
		))

	result, err := repo.ListAccounts(context.Background(), service.SupplierProviderDataListParams{
		ProviderID: 42,
		Page:       1,
		PageSize:   50,
	})
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	require.Equal(t, "行级备注", result.Items[0].Remark)
	require.Equal(t, "本地账号备注内容", result.Items[0].LocalAccountNotes)
	require.NoError(t, mock.ExpectationsWereMet())
}
