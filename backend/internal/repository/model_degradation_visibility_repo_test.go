package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestListHistoryGroupStatsMergesNameSnapshotsByGroup(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	firstSeen := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	lastSeen := time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`(?s)FROM model_audit_runs r\s+LEFT JOIN groups g ON g\.id = r\.group_id\s+WHERE r\.review_status = 'approved' AND r\.group_id IS NOT NULL AND r\.group_name <> ''\s+GROUP BY r\.group_id, r\.group_name`).
		WillReturnRows(sqlmock.NewRows([]string{"group_id", "group_name", "run_count", "first_seen_at", "last_seen_at", "platform", "rate_multiplier"}).
			AddRow(int64(180), "旧名", int64(2), firstSeen, lastSeen, "anthropic", 1.5).
			AddRow(int64(180), "新名", int64(3), lastSeen, lastSeen, "anthropic", 1.5).
			AddRow(int64(181), "另一个组", int64(1), firstSeen, firstSeen, "openai", 2.0))

	repo := &modelDegradationRepository{db: db}
	stats, err := repo.ListHistoryGroupStats(context.Background())
	require.NoError(t, err)
	require.Len(t, stats, 2)

	require.Equal(t, int64(180), stats[0].GroupID)
	require.Equal(t, int64(5), stats[0].RunCount)
	require.Equal(t, "anthropic", stats[0].Platform)
	require.Equal(t, 1.5, stats[0].RateMultiplier)
	require.Len(t, stats[0].Names, 2)
	require.Equal(t, "旧名", stats[0].Names[0].Name)
	require.Equal(t, int64(2), stats[0].Names[0].RunCount)
	require.Equal(t, firstSeen, stats[0].Names[0].FirstSeenAt)
	require.Equal(t, lastSeen, stats[0].Names[0].LastSeenAt)
	require.Equal(t, "新名", stats[0].Names[1].Name)

	require.Equal(t, int64(181), stats[1].GroupID)
	require.Equal(t, int64(1), stats[1].RunCount)
	require.Len(t, stats[1].Names, 1)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestListRunsNormalUserRestrictsUngroupedRunsToSelf(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`(?s)COALESCE\(NULLIF\(r\.group_name, ''\), ''\) <> ''\s+OR r\.user_id = \$2`).
		WithArgs(20, int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	repo := &modelDegradationRepository{db: db}
	runs, err := repo.ListRuns(context.Background(), 20, false, 7)
	require.NoError(t, err)
	require.Empty(t, runs)
	require.NoError(t, mock.ExpectationsWereMet())
}
