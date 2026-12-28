package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

// 历史墙要按分组倍率排序 / 在分组上显示倍率，倍率必须由列表 SQL 实时 JOIN groups 带出。
// 这里锁住列顺序与 JOIN，避免有人改 modelDegradationRunColumns 时漏改 scan 造成整页 500。
func TestGetRunJoinsGroupRateMultiplier(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	createdAt := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{
		"id", "user_id", "base_url", "model_id", "protocol", "reasoning_effort",
		"render_timeout_seconds", "max_output_tokens", "status", "verdict",
		"logic_passed", "logic_total", "render_verdict", "error_message",
		"duration_ms", "created_at", "completed_at", "group_id", "group_name",
		"trigger_source", "schedule_id", "review_status", "review_note", "reviewed_by",
		"reviewed_at", "round_id", "failure_category", "deleted_at", "deleted_by",
		"owner_email", "group_rate_multiplier", "group_platform",
	}).AddRow(
		int64(1), int64(2), "https://api.example.com/v1", "gpt-5", "chat_completions", "",
		15, 4096, "completed", "normal", 3, 3, "generated", "",
		1000, createdAt, nil, int64(180), "GPT 月卡",
		"manual", nil, "approved", "", nil, nil, nil, "", nil, nil, "u***@e***", 0.35, "openai",
	)

	mock.ExpectQuery(`(?s)LEFT JOIN groups g ON g\.id = r\.group_id\s+WHERE r\.id = \$1`).
		WithArgs(int64(1)).
		WillReturnRows(rows)
	// GetRun 随后还会拉逐题明细，这里没有题目，返回空集即可。
	mock.ExpectQuery(`(?s)FROM model_audit_items WHERE run_id = \$1 ORDER BY id`).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	repo := &modelDegradationRepository{db: db}
	run, err := repo.GetRun(context.Background(), 1)
	require.NoError(t, err)
	require.NotNil(t, run)
	require.Equal(t, 0.35, run.GroupRateMultiplier)
	require.Equal(t, "openai", run.GroupPlatform)
	require.Equal(t, "GPT 月卡", run.GroupName)
	require.Nil(t, run.DeletedAt)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSoftDeleteRunAndRestoreRun(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectExec(`(?s)UPDATE model_audit_runs\s+SET deleted_at = NOW\(\), deleted_by = \$2\s+WHERE id = \$1 AND deleted_at IS NULL`).
		WithArgs(int64(42), int64(7)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`(?s)UPDATE model_audit_runs\s+SET deleted_at = NULL, deleted_by = NULL\s+WHERE id = \$1 AND deleted_at IS NOT NULL`).
		WithArgs(int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	repo := &modelDegradationRepository{db: db}
	deleted, err := repo.SoftDeleteRun(context.Background(), 42, 7)
	require.NoError(t, err)
	require.True(t, deleted)
	restored, err := repo.RestoreRun(context.Background(), 42)
	require.NoError(t, err)
	require.True(t, restored)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestListRunsUserViewExcludesSoftDeleted(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`(?s)WITH ranked AS .*r\.deleted_at IS NULL.*`).
		WithArgs(20, int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	repo := &modelDegradationRepository{db: db}
	runs, err := repo.ListRuns(context.Background(), 0, false, 7)
	require.NoError(t, err)
	require.Empty(t, runs)
	require.NoError(t, mock.ExpectationsWereMet())
}
