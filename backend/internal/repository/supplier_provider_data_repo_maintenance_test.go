package repository

import (
	"context"
	"database/sql"
	"regexp"
	"testing"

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
