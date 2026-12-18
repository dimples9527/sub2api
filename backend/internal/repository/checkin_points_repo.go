package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// ListPointsLedger 分页返回用户的积分流水（时间倒序、同时间按 id 倒序），以及满足条件的总条数。
func (r *checkInRepository) ListPointsLedger(ctx context.Context, userID int64, offset, limit int) ([]service.CheckInPointsLedgerEntry, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM checkin_point_ledger WHERE user_id = $1
	`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, delta, balance_after, kind, ref, COALESCE(amount, 0),
		       COALESCE(balance_before_amount, 0), COALESCE(balance_after_amount, 0), created_at
		FROM checkin_point_ledger
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]service.CheckInPointsLedgerEntry, 0, limit)
	for rows.Next() {
		var item service.CheckInPointsLedgerEntry
		var createdAt time.Time
		if err := rows.Scan(&item.ID, &item.Delta, &item.BalanceAfter, &item.Kind, &item.Ref, &item.Amount,
			&item.BalanceBeforeAmount, &item.BalanceAfterAmount, &createdAt); err != nil {
			return nil, 0, err
		}
		item.CreatedAt = createdAt.In(time.FixedZone("Asia/Shanghai", 8*3600)).Format("2006-01-02 15:04:05")
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// PointsLedgerSummary 返回积分账户余额、累计获得与累计兑换积分。
// 累计获得统计全部正向入账（签到、转盘翻倍、满勤奖励等），累计兑换仅统计兑换余额消耗；
// 账户不存在时返回全 0。
func (r *checkInRepository) PointsLedgerSummary(ctx context.Context, userID int64) (balance, earned, redeemed int64, err error) {
	var accountBalance int64
	if err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(points), 0) FROM checkin_point_accounts WHERE user_id = $1
	`, userID).Scan(&accountBalance); err != nil {
		return 0, 0, 0, err
	}

	var earnedPoints, redeemedPoints int64
	if err := r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(delta) FILTER (WHERE delta > 0), 0),
			COALESCE(SUM(-delta) FILTER (WHERE kind = 'redeem'), 0)
		FROM checkin_point_ledger
		WHERE user_id = $1
	`, userID).Scan(&earnedPoints, &redeemedPoints); err != nil {
		return 0, 0, 0, err
	}
	return accountBalance, earnedPoints, redeemedPoints, nil
}

// CheckInWithPoints 在同一事务内写入签到记录（reward=0, points_awarded=points）、
// 增加积分账户并写签到积分流水。唯一索引保证同一用户同一天只成功一次。
func (r *checkInRepository) CheckInWithPoints(ctx context.Context, userID int64, date string, points int64) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var id int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO checkin_records (user_id, checkin_date, reward, points_awarded)
		VALUES ($1, $2, 0, $3)
		ON CONFLICT (user_id, checkin_date) DO NOTHING
		RETURNING id
	`, userID, date, points).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	var balanceAfter int64
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO checkin_point_accounts (user_id, points, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (user_id) DO UPDATE
		SET points = checkin_point_accounts.points + EXCLUDED.points, updated_at = NOW()
		RETURNING points
	`, userID, points).Scan(&balanceAfter); err != nil {
		return false, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO checkin_point_ledger (user_id, delta, balance_after, kind, ref)
		VALUES ($1, $2, $3, 'checkin', $4)
	`, userID, points, balanceAfter, date); err != nil {
		return false, err
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// GetPointsBalance 返回积分账户余额；账户尚未创建时返回 0。
func (r *checkInRepository) GetPointsBalance(ctx context.Context, userID int64) (int64, error) {
	var points int64
	err := r.db.QueryRowContext(ctx, `
		SELECT points FROM checkin_point_accounts WHERE user_id = $1
	`, userID).Scan(&points)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return points, nil
}

// RedeemPoints 在同一事务内：锁定积分账户、扣减积分、按比例把余额加到 users.balance、写兑换流水。
// 金额计算全部在 SQL NUMERIC 内完成，避免浮点误差；并发由积分账户行锁串行化。
func (r *checkInRepository) RedeemPoints(
	ctx context.Context,
	userID int64,
	points int64,
	pointsPerUnit int64,
	ref string,
) (pointsBalance int64, amountAdded float64, balance float64, err error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, 0, err
	}
	defer tx.Rollback()

	var current int64
	err = tx.QueryRowContext(ctx, `
		SELECT points FROM checkin_point_accounts WHERE user_id = $1 FOR UPDATE
	`, userID).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, 0, service.ErrCheckInPointsInsufficient
	}
	if err != nil {
		return 0, 0, 0, err
	}
	if current < points {
		return 0, 0, 0, service.ErrCheckInPointsInsufficient
	}

	var after int64
	if err := tx.QueryRowContext(ctx, `
		UPDATE checkin_point_accounts
		SET points = points - $1, updated_at = NOW()
		WHERE user_id = $2
		RETURNING points
	`, points, userID).Scan(&after); err != nil {
		return 0, 0, 0, err
	}

	// 同一条 UPDATE 的 RETURNING 里算到账后余额、到账额与到账前余额，保证三者一致。
	var balanceBefore float64
	err = tx.QueryRowContext(ctx, `
		UPDATE users
		SET balance = balance + ($1::numeric / $2::numeric), updated_at = NOW()
		WHERE id = $3 AND deleted_at IS NULL
		RETURNING balance,
		          ($1::numeric / $2::numeric),
		          balance - ($1::numeric / $2::numeric)
	`, points, pointsPerUnit, userID).Scan(&balance, &amountAdded, &balanceBefore)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, 0, errors.New("用户不存在或已删除")
	}
	if err != nil {
		return 0, 0, 0, err
	}

	// lib/pq 以未知类型发送参数；直接写 -$2 会因负号操作符重载歧义触发
	// "operator is not unique: - unknown"，必须显式 cast 为 bigint。
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO checkin_point_ledger
			(user_id, delta, balance_after, kind, ref, amount, balance_before_amount, balance_after_amount)
		VALUES ($1, -($2::bigint), $3, 'redeem', $4, ($2::numeric / $5::numeric), $6, $7)
	`, userID, points, after, ref, pointsPerUnit, balanceBefore, balance); err != nil {
		return 0, 0, 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, 0, err
	}
	return after, amountAdded, balance, nil
}
