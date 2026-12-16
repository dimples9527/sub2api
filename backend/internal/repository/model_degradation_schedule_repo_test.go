package repository

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestListModelDegradationScheduleGroupsExcludesSoftDeletedGroups(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`(?s)FROM groups g\s+WHERE g\.status = 'active'\s+AND g\.deleted_at IS NULL\s+ORDER BY g\.sort_order ASC, g\.id ASC`).
		WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "platform", "status", "key_ready"}).
			AddRow(int64(12), "主力组", "anthropic", "active", true))

	repo := &modelDegradationRepository{db: db}
	groups, err := repo.ListModelDegradationScheduleGroups(context.Background(), 7)
	require.NoError(t, err)
	require.Len(t, groups, 1)
	require.Equal(t, int64(12), groups[0].GroupID)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetModelDegradationScheduleGroupExcludesSoftDeletedGroup(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT g.id, g.name, g.platform, g.status\nFROM groups g WHERE g.id = $1 AND g.deleted_at IS NULL")).
		WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "platform", "status"}))

	repo := &modelDegradationRepository{db: db}
	group, err := repo.GetModelDegradationScheduleGroup(context.Background(), 12)
	require.NoError(t, err)
	require.Nil(t, group)
	require.NoError(t, mock.ExpectationsWereMet())
}
