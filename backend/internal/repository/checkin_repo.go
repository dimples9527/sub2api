package repository

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// checkInRepository 使用原生 SQL 访问签到记录表，避免为单一业务表改动共享 ent schema。
type checkInRepository struct {
	db *sql.DB
}

func NewCheckInRepository(db *sql.DB) service.CheckInRepository {
	return &checkInRepository{db: db}
}

func (r *checkInRepository) ListRecords(ctx context.Context, userID int64) ([]service.CheckInRecord, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT user_id, to_char(checkin_date, 'YYYY-MM-DD'), reward
		FROM checkin_records
		WHERE user_id = $1
		ORDER BY checkin_date ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := make([]service.CheckInRecord, 0)
	for rows.Next() {
		var record service.CheckInRecord
		if err := rows.Scan(&record.UserID, &record.Date, &record.Reward); err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

func (r *checkInRepository) ListRecentDatesByUsers(ctx context.Context, userIDs []int64, fromDate string) (map[int64][]string, error) {
	result := make(map[int64][]string, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}

	placeholders := make([]string, len(userIDs))
	args := make([]any, 0, len(userIDs)+1)
	for i, userID := range userIDs {
		placeholders[i] = "$" + strconv.Itoa(i+1)
		args = append(args, userID)
	}
	args = append(args, fromDate)
	dateParam := "$" + strconv.Itoa(len(userIDs)+1)

	rows, err := r.db.QueryContext(ctx, `
		SELECT user_id, to_char(checkin_date, 'YYYY-MM-DD')
		FROM checkin_records
		WHERE user_id IN (`+strings.Join(placeholders, ",")+`) AND checkin_date >= `+dateParam+`
		ORDER BY user_id, checkin_date DESC
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var userID int64
		var date string
		if err := rows.Scan(&userID, &date); err != nil {
			return nil, err
		}
		result[userID] = append(result[userID], date)
	}
	return result, rows.Err()
}

// InsertWithReward 在单个事务内写入签到记录并发放奖励。
// 唯一索引保证同一用户同一天只能成功一次，重复签到返回 (false, nil)。
func (r *checkInRepository) InsertWithReward(ctx context.Context, userID int64, date string, reward float64) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var id int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO checkin_records (user_id, checkin_date, reward)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, checkin_date) DO NOTHING
		RETURNING id
	`, userID, date, reward).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE users
		SET balance = balance + $1, updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
	`, reward, userID); err != nil {
		return false, err
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (r *checkInRepository) Rank(ctx context.Context, period string, limit int) ([]service.CheckInRankRow, error) {
	orderColumn := "total"
	if period == "month" {
		orderColumn = "month"
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT user_id, total, month
		FROM (
			SELECT user_id,
			       COUNT(*)::int AS total,
			       COUNT(*) FILTER (WHERE checkin_date >= date_trunc('month', (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Shanghai'))::date)::int AS month
			FROM checkin_records
			GROUP BY user_id
		) aggregated
		ORDER BY `+orderColumn+` DESC, total DESC, user_id ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]service.CheckInRankRow, 0)
	for rows.Next() {
		var row service.CheckInRankRow
		if err := rows.Scan(&row.UserID, &row.Total, &row.Month); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (r *checkInRepository) RankOfUser(ctx context.Context, userID int64, period string) (int, error) {
	orderColumn := "total"
	if period == "month" {
		orderColumn = "month"
	}
	var rank int
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(rank), 0) FROM (
			SELECT user_id, ROW_NUMBER() OVER (ORDER BY `+orderColumn+` DESC, total DESC, user_id ASC) AS rank
			FROM (
				SELECT user_id,
				       COUNT(*)::int AS total,
				       COUNT(*) FILTER (WHERE checkin_date >= date_trunc('month', (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Shanghai'))::date)::int AS month
				FROM checkin_records
				GROUP BY user_id
			) aggregated
		) ranked
		WHERE user_id = $1
	`, userID).Scan(&rank)
	if err != nil {
		return 0, err
	}
	return rank, nil
}
