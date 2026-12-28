package repository

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

// 分组健康时刻表的读取与写入都以「写入当时的事实」为准：读取侧只做桶聚合，
// 不再回查当前调度状态或当前分组关系。这里的用例钉住三件事：
//   - 桶按写入时对齐的 5 分钟切，读取时窗口右端取当前格的起点（只统计已封口的桶）；
//   - 空格子保留 gray / 0 个受测账号，而不是被前向填充成上一格的颜色；
//   - 写入 SQL 必须带 schedulable_before 过滤与 5 分钟对齐，两者缺一都会让历史重新"会动"。
func newGroupHealthTimelineMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

func TestListLocalGroupHealthTimelineTrendsAggregatesFrozenBuckets(t *testing.T) {
	db, mock := newGroupHealthTimelineMock(t)
	// 12:00 落在 5 分钟格内：右端取该格结束时刻 12:05，左端为 10:35。
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	windowEnd := now.Add(5 * time.Minute)
	windowStart := windowEnd.Add(-90 * time.Minute)

	mock.ExpectQuery(`(?s)SELECT group_id, bucket_index, total, available, COALESCE\(avg_latency, 0\).*FROM agg`).
		WithArgs("{101}", windowStart, float64(300), windowEnd, 18).
		WillReturnRows(sqlmock.NewRows([]string{"group_id", "bucket_index", "total", "available", "avg_latency"}).
			AddRow(int64(101), 16, 3, 0, 150.0).
			AddRow(int64(101), 17, 3, 3, 1200.0))

	trends, err := ListLocalGroupHealthTimelineTrends(context.Background(), db, service.SupplierProviderGroupHealthTrendParams{
		GroupIDs:    []int64{101},
		Period:      90 * time.Minute,
		BucketCount: 18,
		Now:         now,
	})
	require.NoError(t, err)
	require.Len(t, trends, 1)

	trend := trends[0]
	require.Equal(t, int64(101), trend.GroupID)
	require.Len(t, trend.Trend, 18)

	// 第 17 格：3 个受测账号全可用。
	require.Equal(t, 100.0, trend.Trend[17].Availability)
	require.Equal(t, 3, trend.Trend[17].TestedAccountCount)
	require.Equal(t, int64(1200), trend.Trend[17].Latency)
	require.Equal(t, service.SupplierProviderGroupHealthTrendTone(100), trend.Trend[17].Tone)

	// 第 16 格：3 个账号全部失败，可用率 0，但受测账号数不为 0（不能当成空格子）。
	require.Equal(t, 0.0, trend.Trend[16].Availability)
	require.Equal(t, 3, trend.Trend[16].TestedAccountCount)
	require.Equal(t, service.SupplierProviderGroupHealthTrendTone(0), trend.Trend[16].Tone)

	// 没有数据的格子保持 gray，且不参与汇总。
	require.Equal(t, 0, trend.Trend[0].TestedAccountCount)
	require.Equal(t, "gray", trend.Trend[0].Tone)

	// 汇总字段取最后一个有数据的格子。
	require.Equal(t, 100.0, trend.Availability)
	require.Equal(t, int64(1200), trend.Latency)
	require.Equal(t, windowEnd, trend.Time.UTC())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestListLocalGroupHealthTimelineTrendsSkipsGroupsWithoutSamples(t *testing.T) {
	db, mock := newGroupHealthTimelineMock(t)
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`(?s)SELECT group_id, bucket_index, total, available, COALESCE\(avg_latency, 0\).*FROM agg`).
		WithArgs("{101,202}", now.Add(5*time.Minute).Add(-90*time.Minute), float64(300), now.Add(5*time.Minute), 18).
		WillReturnRows(sqlmock.NewRows([]string{"group_id", "bucket_index", "total", "available", "avg_latency"}).
			AddRow(int64(202), 17, 2, 1, 800.0))

	trends, err := ListLocalGroupHealthTimelineTrends(context.Background(), db, service.SupplierProviderGroupHealthTrendParams{
		GroupIDs:    []int64{101, 202},
		Period:      90 * time.Minute,
		BucketCount: 18,
		Now:         now,
	})
	require.NoError(t, err)
	require.Len(t, trends, 1, "没有样本的分组不返回，避免页面凭空多出一行全灰")
	require.Equal(t, int64(202), trends[0].GroupID)
	require.Equal(t, 50.0, trends[0].Availability)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestListLocalGroupHealthTimelineTrendsAllHistoryWidensToEarliestBucket(t *testing.T) {
	db, mock := newGroupHealthTimelineMock(t)
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	// 30 天 / 18 的桶宽是 40 小时，窗口右端按这个宽度对齐到绝对时间，最多比 now 晚一格。
	grid := int64((30 * 24 * time.Hour) / 18 / time.Second)
	windowEnd := time.Unix((now.Unix()/grid+1)*grid, 0).UTC()
	earliest := now.Add(-60 * 24 * time.Hour)
	bucketDuration := windowEnd.Sub(earliest) / 18

	mock.ExpectQuery(`(?s)SELECT MIN\(bucket_at\) FROM supplier_group_health_timeline`).
		WithArgs("{101}").
		WillReturnRows(sqlmock.NewRows([]string{"min"}).AddRow(earliest))

	// 窗口被拉宽到最早一格，桶宽按 (窗口右端 - 最早一格) / 18 重算。
	mock.ExpectQuery(`(?s)SELECT group_id, bucket_index, total, available, COALESCE\(avg_latency, 0\).*FROM agg`).
		WithArgs("{101}", earliest, bucketDuration.Seconds(), windowEnd, 18).
		WillReturnRows(sqlmock.NewRows([]string{"group_id", "bucket_index", "total", "available", "avg_latency"}).
			AddRow(int64(101), 0, 1, 1, 100.0))

	trends, err := ListLocalGroupHealthTimelineTrends(context.Background(), db, service.SupplierProviderGroupHealthTrendParams{
		GroupIDs:    []int64{101},
		Period:      30 * 24 * time.Hour,
		BucketCount: 18,
		Now:         now,
		AllHistory:  true,
	})
	require.NoError(t, err)
	require.Len(t, trends, 1)
	require.Len(t, trends[0].Trend, 18)
	require.Equal(t, 100.0, trends[0].Availability)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSupplierProviderDataRepositoryListLocalGroupHealthTrendsUsesFrozenTimelineAndSnapshot(t *testing.T) {
	repo, mock := newSupplierProviderDataRepoMock(t)
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`(?s)SELECT group_id, bucket_index, total, available, COALESCE\(avg_latency, 0\).*FROM agg`).
		WithArgs("{101}", now.Add(5*time.Minute).Add(-90*time.Minute), float64(300), now.Add(5*time.Minute), 18).
		WillReturnRows(sqlmock.NewRows([]string{"group_id", "bucket_index", "total", "available", "avg_latency"}).
			AddRow(int64(101), 17, 3, 3, 1200.0))

	// 最新一刻仍由分组健康守护快照提供：调度账号刚失败时，不必等下一个 5 分钟格封口。
	mock.ExpectQuery(`(?s)SELECT DISTINCT ON \(snapshot\.group_id\).*FROM supplier_group_monitor_snapshots.*AND snapshot\.source = \$3.*AND snapshot\.checked_at >= \$4.*`).
		WithArgs("{101}", service.StatusActive, service.SupplierGroupMonitorSnapshotSourceHealthGuard, sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"group_id", "local_account_id", "source", "status", "latency_ms", "availability", "checked_at"}).
			AddRow(int64(101), int64(98), service.SupplierGroupMonitorSnapshotSourceHealthGuard,
				service.SupplierAccountHealthGuardStatusFailed, int64(240), 0.0, now.Add(-30*time.Second)))

	trends, err := repo.ListLocalGroupHealthTrends(context.Background(), service.SupplierProviderGroupHealthTrendParams{
		GroupIDs:    []int64{101},
		Period:      90 * time.Minute,
		BucketCount: 18,
		Now:         now,
	})
	require.NoError(t, err)
	require.Len(t, trends, 1)
	// 历史格子不受快照影响，只有汇总字段被最新一刻覆盖。
	require.Equal(t, 100.0, trends[0].Trend[17].Availability)
	require.Equal(t, 0.0, trends[0].Availability)
	require.Equal(t, int64(240), trends[0].Latency)
	require.Equal(t, "red", trends[0].LatestTone)
	require.NoError(t, mock.ExpectationsWereMet())
}

// 写入口径三件套：只统计当时开启调度的账号、按 5 分钟对齐、幂等 upsert。
// 少了 schedulable_before 会重新引入「换号改写历史」，少了桶对齐则柱子会随刷新平移。
func TestSupplierGroupHealthTimelineCaptureSQLPinsFrozenFacts(t *testing.T) {
	sql := strings.Join(strings.Fields(supplierGroupHealthTimelineCaptureSQL), " ")

	require.Contains(t, sql, "FROM supplier_account_health_history history")
	require.Contains(t, sql, "AND history.schedulable_before = TRUE")
	require.Contains(t, sql, "to_timestamp(floor(extract(epoch FROM history.checked_at) / 300) * 300)")
	require.Contains(t, sql, "ON CONFLICT (group_id, bucket_at, account_id) DO UPDATE")
	// 只收有结论的状态，skipped 表示"间隔未到"，不能记成不可用。
	require.Contains(t, sql, "history.status IN ('healthy', 'slow', 'failed', 'unavailable')")
}

func TestPruneGroupHealthTimelineDeletesInBatches(t *testing.T) {
	db, mock := newGroupHealthTimelineMock(t)
	cutoff := time.Date(2026, 9, 6, 12, 0, 0, 0, time.UTC)

	mock.ExpectExec(`(?s)DELETE FROM supplier_group_health_timeline WHERE ctid IN \( SELECT ctid FROM supplier_group_health_timeline WHERE bucket_at < \$1 LIMIT \$2 \)`).
		WithArgs(cutoff, supplierGroupHealthTimelinePruneBatchSize).
		WillReturnResult(sqlmock.NewResult(0, 5000))
	mock.ExpectExec(`(?s)DELETE FROM supplier_group_health_timeline WHERE ctid IN \( SELECT ctid FROM supplier_group_health_timeline WHERE bucket_at < \$1 LIMIT \$2 \)`).
		WithArgs(cutoff, supplierGroupHealthTimelinePruneBatchSize).
		WillReturnResult(sqlmock.NewResult(0, 12))

	deleted, err := pruneGroupHealthTimeline(context.Background(), db, cutoff)
	require.NoError(t, err)
	require.Equal(t, int64(5012), deleted)
	require.NoError(t, mock.ExpectationsWereMet())
}

// 守护任务出口的写入口径：表空时先补历史，再写增量，最后按保留期清理。
// 顺序不能反：先增量会让"是否为空"的判断失真，先清理则会把刚补进来的旧数据立刻删掉。
func TestRecordGroupHealthTimelineSeedsThenWritesThenPrunes(t *testing.T) {
	db, mock := newGroupHealthTimelineMock(t)
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`(?s)SELECT EXISTS \(SELECT 1 FROM supplier_group_health_timeline\)`).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	mock.ExpectExec(`(?s)INSERT INTO supplier_group_health_timeline AS timeline`).
		WithArgs(service.StatusActive, now.Add(-supplierGroupHealthTimelineCaptureLookback), now).
		WillReturnResult(sqlmock.NewResult(0, 4))

	mock.ExpectExec(`(?s)DELETE FROM supplier_group_health_timeline WHERE ctid IN`).
		WithArgs(now.Add(-supplierGroupHealthTimelineRetention), supplierGroupHealthTimelinePruneBatchSize).
		WillReturnResult(sqlmock.NewResult(0, 0))

	repo := &supplierAccountHealthGuardRepository{db: db}
	require.NoError(t, repo.RecordGroupHealthTimeline(context.Background(), now))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRecordGroupHealthTimelineSeedsWhenTableIsEmpty(t *testing.T) {
	db, mock := newGroupHealthTimelineMock(t)
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`(?s)SELECT EXISTS \(SELECT 1 FROM supplier_group_health_timeline\)`).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	// 补历史：7 天前到现在。
	mock.ExpectExec(`(?s)INSERT INTO supplier_group_health_timeline AS timeline`).
		WithArgs(service.StatusActive, now.Add(-supplierGroupHealthTimelineSeedHistory), now).
		WillReturnResult(sqlmock.NewResult(0, 1200))
	// 增量：最近一小时。
	mock.ExpectExec(`(?s)INSERT INTO supplier_group_health_timeline AS timeline`).
		WithArgs(service.StatusActive, now.Add(-supplierGroupHealthTimelineCaptureLookback), now).
		WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectExec(`(?s)DELETE FROM supplier_group_health_timeline WHERE ctid IN`).
		WithArgs(now.Add(-supplierGroupHealthTimelineRetention), supplierGroupHealthTimelinePruneBatchSize).
		WillReturnResult(sqlmock.NewResult(0, 0))

	repo := &supplierAccountHealthGuardRepository{db: db}
	require.NoError(t, repo.RecordGroupHealthTimeline(context.Background(), now))
	require.NoError(t, mock.ExpectationsWereMet())
}
