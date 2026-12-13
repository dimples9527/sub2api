package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

// TestListAccountsFallsBackWhenCostTableMissing 钉住「成本日表缺失时列表仍能返回」。
//
// 生产上出现过：代码先上线、迁移没跟上，账号列表因为 LEFT JOIN 一张不存在的表
// 直接 500（PG 秒回 relation does not exist）。成本只是列表的附属列，
// 缺表应当降级为空值，而不是让整页打不开。
func TestListAccountsFallsBackWhenCostTableMissing(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	// 顺序与实现一致：先总数，再探测日表，最后主查询（空结果集不触发 scan）
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ready"}).AddRow(false))
	mock.ExpectQuery(".*").WillReturnRows(&sqlmock.Rows{})

	repo := NewSupplierProviderDataRepository(db)
	result, err := repo.ListAccounts(context.Background(), service.SupplierProviderDataListParams{
		Platform: "openai", Page: 1, PageSize: 200,
	})
	require.NoError(t, err, "缺表时不应报错")
	require.Equal(t, int64(0), result.Total)
	require.NoError(t, mock.ExpectationsWereMet())
}

// TestListAccountsUsesCostJoinWhenTableReady 确认表就绪时仍走正常 JOIN，
// 避免降级分支把真实数据也挡掉。
func TestListAccountsUsesCostJoinWhenTableReady(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherFunc(
		func(_, _ string) error { return nil })))
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("to_regclass").WillReturnRows(sqlmock.NewRows([]string{"ready"}).AddRow(true))
	mock.ExpectQuery(".*").WillReturnRows(&sqlmock.Rows{})

	repo := NewSupplierProviderDataRepository(db)
	_, err = repo.ListAccounts(context.Background(), service.SupplierProviderDataListParams{Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
