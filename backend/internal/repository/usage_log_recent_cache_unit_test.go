//go:build unit

package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func recentCacheTargetRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "api_key_id", "session_id", "group_id", "created_at"})
}

func recentCacheSampleRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"created_at", "input_tokens", "cache_read_tokens", "cache_creation_tokens"})
}

// 用户口径：同 api_key_id + 同 session_id、端点取记录自身时间的近 30 分钟窗口。
// 窗口边界（正好落在起点的那条）必须计入；并按 user_id 过滤防止越权探测。
func TestRecentCacheHitRatesUserScopeUsesSessionWindow(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := &usageLogRepository{sql: db}

	at10 := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	at0940 := time.Date(2026, 12, 8, 9, 40, 0, 0, time.UTC)
	at0935 := time.Date(2026, 12, 8, 9, 35, 0, 0, time.UTC)
	at09 := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)

	mock.ExpectQuery(regexp.QuoteMeta("WHERE id = ANY($1) AND user_id = $2")).
		WithArgs(sqlmock.AnyArg(), int64(7)).
		WillReturnRows(recentCacheTargetRows().
			AddRow(int64(11), int64(7), "sess-1", nil, at10).
			AddRow(int64(12), int64(7), "sess-1", nil, at0940))

	mock.ExpectQuery(regexp.QuoteMeta("session_id IS NOT DISTINCT FROM $2")).
		WithArgs(int64(7), "sess-1", at0940.Add(-time.Duration(service.RecentCacheWindowSeconds)*time.Second), at10).
		WillReturnRows(recentCacheSampleRows().
			AddRow(at09, int64(1000), int64(0), int64(0)).
			AddRow(at0935, int64(500), int64(500), int64(0)).
			AddRow(at10, int64(400), int64(200), int64(0)))

	result, err := repo.RecentCacheHitRates(
		context.Background(), []int64{11, 12}, 7, service.RecentCacheScopeAPIKeySession,
	)
	require.NoError(t, err)

	// 10:00 的窗口：[09:30, 10:00]，两条样本按「各请求命中率」平均
	// (500/1000 + 200/600) / 2
	require.NotNil(t, result[11].Rate)
	require.InDelta(t, (0.5+200.0/600.0)/2, *result[11].Rate, 1e-9)
	require.Equal(t, 2, result[11].Requests)

	// 09:40 的窗口：[09:10, 09:40]，只剩 09:35 一条样本
	require.NotNil(t, result[12].Rate)
	require.InDelta(t, 0.5, *result[12].Rate, 1e-9)
	require.Equal(t, 1, result[12].Requests)
	require.NoError(t, mock.ExpectationsWereMet())
}

// 管理员口径：同 group_id 聚合，不按用户过滤；无分组的记录不展示。
func TestRecentCacheHitRatesGroupScopeAggregatesGroup(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := &usageLogRepository{sql: db}

	at10 := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	groupID := int64(42)

	mock.ExpectQuery(regexp.QuoteMeta("WHERE id = ANY($1)")).
		WithArgs(sqlmock.AnyArg()).
		WillReturnRows(recentCacheTargetRows().
			AddRow(int64(21), int64(7), nil, nil, at10).
			AddRow(int64(22), int64(7), nil, groupID, at10))

	mock.ExpectQuery(regexp.QuoteMeta("WHERE group_id = $1")).
		WithArgs(groupID, at10.Add(-time.Duration(service.RecentCacheWindowSeconds)*time.Second), at10).
		WillReturnRows(recentCacheSampleRows().
			AddRow(at10, int64(1000), int64(500), int64(500)))

	result, err := repo.RecentCacheHitRates(
		context.Background(), []int64{21, 22}, 0, service.RecentCacheScopeGroup,
	)
	require.NoError(t, err)

	_, hasNilGroup := result[21]
	require.False(t, hasNilGroup, "无分组记录不应出现在分组口径结果里")
	require.NotNil(t, result[22].Rate)
	// 缓存写入计入输入侧，但不算命中
	require.InDelta(t, 0.25, *result[22].Rate, 1e-9)
	require.Equal(t, 1, result[22].Requests)
	require.NoError(t, mock.ExpectationsWereMet())
}

// 窗口内没有任何 token 输入（例如全是按次计费）时只返回样本数，不输出命中率。
func TestRecentCacheHitRatesKeepsRateNilWithoutTokenInput(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := &usageLogRepository{sql: db}

	at10 := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)

	mock.ExpectQuery(regexp.QuoteMeta("WHERE id = ANY($1)")).
		WithArgs(sqlmock.AnyArg()).
		WillReturnRows(recentCacheTargetRows().AddRow(int64(31), int64(9), nil, nil, at10))

	mock.ExpectQuery(regexp.QuoteMeta("WHERE api_key_id = $1")).
		WithArgs(int64(9), nil, at10.Add(-time.Duration(service.RecentCacheWindowSeconds)*time.Second), at10).
		WillReturnRows(recentCacheSampleRows().AddRow(at10, int64(0), int64(0), int64(0)))

	result, err := repo.RecentCacheHitRates(
		context.Background(), []int64{31}, 0, service.RecentCacheScopeAPIKeySession,
	)
	require.NoError(t, err)

	require.Nil(t, result[31].Rate)
	require.Equal(t, 1, result[31].Requests)
	require.NoError(t, mock.ExpectationsWereMet())
}

// 同一分组内跨度超过一个窗口时按片查询，避免按其它字段翻页时拉出整段历史。
func TestRecentCacheHitRatesSplitsChunksBeyondOneWindow(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := &usageLogRepository{sql: db}

	window := time.Duration(service.RecentCacheWindowSeconds) * time.Second
	at10 := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	at08 := at10.Add(-2 * window)

	mock.ExpectQuery(regexp.QuoteMeta("WHERE id = ANY($1)")).
		WithArgs(sqlmock.AnyArg()).
		WillReturnRows(recentCacheTargetRows().
			AddRow(int64(41), int64(5), nil, nil, at10).
			AddRow(int64(42), int64(5), nil, nil, at08))

	mock.ExpectQuery(regexp.QuoteMeta("WHERE api_key_id = $1")).
		WithArgs(int64(5), nil, at08.Add(-window), at08).
		WillReturnRows(recentCacheSampleRows().AddRow(at08, int64(1000), int64(0), int64(0)))

	mock.ExpectQuery(regexp.QuoteMeta("WHERE api_key_id = $1")).
		WithArgs(int64(5), nil, at10.Add(-window), at10).
		WillReturnRows(recentCacheSampleRows().AddRow(at10, int64(500), int64(500), int64(0)))

	result, err := repo.RecentCacheHitRates(
		context.Background(), []int64{41, 42}, 0, service.RecentCacheScopeAPIKeySession,
	)
	require.NoError(t, err)

	require.NotNil(t, result[41].Rate)
	require.InDelta(t, 0.5, *result[41].Rate, 1e-9)
	require.NotNil(t, result[42].Rate)
	require.InDelta(t, 0.0, *result[42].Rate, 1e-9)
	require.NoError(t, mock.ExpectationsWereMet())
}

// 空 id 列表不发查询，避免无意义的往返。
func TestRecentCacheHitRatesNoopOnEmptyInput(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := &usageLogRepository{sql: db}

	result, err := repo.RecentCacheHitRates(context.Background(), nil, 0, service.RecentCacheScopeGroup)
	require.NoError(t, err)
	require.Empty(t, result)
	require.NoError(t, mock.ExpectationsWereMet())
}

// 一条超大新输入不应该把窗口均值打到接近 0：按请求平均时它只占一票。
// 对应线上现象：窗口内 39 万 token 的新输入 + 两条 2.7K 缓存读取的小请求，
// token 加权只有 1.4%，而各请求平均是 51.8%。
func TestRecentCacheHitRatesAveragesPerRequestNotPerToken(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := &usageLogRepository{sql: db}

	window := time.Duration(service.RecentCacheWindowSeconds) * time.Second
	at10 := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	big := at10.Add(-5 * time.Minute)
	small := at10.Add(-2 * time.Minute)

	mock.ExpectQuery(regexp.QuoteMeta("WHERE id = ANY($1)")).
		WithArgs(sqlmock.AnyArg()).
		WillReturnRows(recentCacheTargetRows().AddRow(int64(51), int64(3), nil, nil, at10))

	mock.ExpectQuery(regexp.QuoteMeta("WHERE api_key_id = $1")).
		WithArgs(int64(3), nil, at10.Add(-window), at10).
		WillReturnRows(recentCacheSampleRows().
			AddRow(big, int64(392139), int64(0), int64(0)).
			AddRow(small, int64(775), int64(2700), int64(0)).
			AddRow(at10, int64(775), int64(2700), int64(0)))

	result, err := repo.RecentCacheHitRates(
		context.Background(), []int64{51}, 0, service.RecentCacheScopeAPIKeySession,
	)
	require.NoError(t, err)

	require.NotNil(t, result[51].Rate)
	expected := (0.0 + 2700.0/3475.0 + 2700.0/3475.0) / 3
	require.InDelta(t, expected, *result[51].Rate, 1e-9)
	require.InDelta(t, 0.5179, *result[51].Rate, 1e-4)
	// 同一窗口按 token 加权只有 1.37%，正是"突然腰斩"的来源
	require.Less(t, 5400.0/393614.0, 0.02)
	require.Equal(t, 3, result[51].Requests)
	require.NoError(t, mock.ExpectationsWereMet())
}
