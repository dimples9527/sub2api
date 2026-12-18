package repository

import (
	"context"
	"database/sql"
	"errors"
	"math"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// MakeupCheckIn 在单事务内完成补签：扣积分账户、写签到记录（is_makeup=true）、写补签记录与积分流水。
// 已签到由 checkin_records 唯一约束兜底；本月次数由调用方在事务外先校验（低并发场景可接受）。
func (r *checkInRepository) MakeupCheckIn(
	ctx context.Context, userID int64, date string, cost int64, perMonth int, tierDays map[string]bool,
) (service.MakeupResult, error) {
	result := service.MakeupResult{Date: date, PointsCost: cost}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()

	if tierDays[date] {
		return result, service.ErrMakeupTierDay
	}

	// 已签到？
	var exists int
	if err := tx.QueryRowContext(ctx, `
		SELECT 1 FROM checkin_records WHERE user_id = $1 AND checkin_date = $2
	`, userID, date).Scan(&exists); err == nil {
		return result, service.ErrMakeupAlreadyChecked
	} else if !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}

	// 本月补签次数
	month := date[:7]
	var used int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*)::int FROM checkin_makeups
		WHERE user_id = $1 AND to_char(checkin_date, 'YYYY-MM') = $2
	`, userID, month).Scan(&used); err != nil {
		return result, err
	}
	if used >= perMonth {
		return result, service.ErrMakeupLimitReached
	}

	// 积分账户扣减（行锁）
	var balanceAfter int64
	if err := tx.QueryRowContext(ctx, `
		UPDATE checkin_point_accounts
		SET points = points - $1, updated_at = NOW()
		WHERE user_id = $2 AND points >= $1
		RETURNING points
	`, cost, userID).Scan(&balanceAfter); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return result, service.ErrCheckInPointsInsufficient
		}
		return result, err
	}

	// 写签到记录（补签日积分记为 0，因为补签是恢复连续而非再发奖）
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO checkin_records (user_id, checkin_date, reward, points_awarded, is_makeup)
		VALUES ($1, $2, 0, 0, true)
	`, userID, date); err != nil {
		return result, err
	}

	// 写补签记录
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO checkin_makeups (user_id, checkin_date, points_cost)
		VALUES ($1, $2, $3)
	`, userID, date, cost); err != nil {
		return result, err
	}

	// 写积分流水（补签扣减）
	// lib/pq 参数需显式类型，裸 -$2 会报 "operator is not unique: - unknown"。
	ref := "makeup-" + date
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO checkin_point_ledger (user_id, delta, balance_after, kind, ref)
		VALUES ($1, -($2::bigint), $3, 'makeup', $4)
	`, userID, cost, balanceAfter, ref); err != nil {
		return result, err
	}

	if err := tx.Commit(); err != nil {
		return result, err
	}
	result.PointsBalance = balanceAfter
	result.MakeupsUsed = used + 1
	return result, nil
}

func (r *checkInRepository) CountMakeupsInMonth(ctx context.Context, userID int64, month string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)::int FROM checkin_makeups
		WHERE user_id = $1 AND to_char(checkin_date, 'YYYY-MM') = $2
	`, userID, month).Scan(&count)
	return count, err
}

// ApplyLuckyDraw 把当日签到积分按倍数补足差额：basePoints*(multiplier-1) 入账并写流水。
// 用 ledger 唯一 ref (lucky-YYYY-MM-DD) 防重复抽奖。
func (r *checkInRepository) ApplyLuckyDraw(
	ctx context.Context, userID int64, date string, basePoints int64, multiplier float64,
) (int64, error) {
	extra := int64(math.Round(float64(basePoints) * (multiplier - 1)))
	if extra <= 0 {
		return 0, nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	ref := "lucky-" + date
	var dup int
	if err := tx.QueryRowContext(ctx, `
		SELECT 1 FROM checkin_point_ledger
		WHERE user_id = $1 AND ref = $2 AND kind = 'lucky'
	`, userID, ref).Scan(&dup); err == nil {
		return 0, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}

	var balanceAfter int64
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO checkin_point_accounts (user_id, points, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (user_id) DO UPDATE
		SET points = checkin_point_accounts.points + EXCLUDED.points, updated_at = NOW()
		RETURNING points
	`, userID, extra).Scan(&balanceAfter); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO checkin_point_ledger (user_id, delta, balance_after, kind, ref)
		VALUES ($1, $2, $3, 'lucky', $4)
	`, userID, extra, balanceAfter, ref); err != nil {
		return 0, err
	}
	// 同步记录当日签到的翻倍倍数，便于管理端签到记录直接查看。
	if _, err := tx.ExecContext(ctx, `
		UPDATE checkin_records
		SET bonus_multiplier = $1
		WHERE user_id = $2 AND checkin_date = $3::date
	`, multiplier, userID, date); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return extra, nil
}

func (r *checkInRepository) HasLuckyDraw(ctx context.Context, userID int64, date string) (bool, error) {
	ref := "lucky-" + date
	var exists int
	err := r.db.QueryRowContext(ctx, `
		SELECT 1 FROM checkin_point_ledger
		WHERE user_id = $1 AND ref = $2 AND kind = 'lucky'
	`, userID, ref).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// GrantFullMonthReward 发放满勤奖励，ref 带月份唯一，重复调用返回 (false, nil)。
func (r *checkInRepository) GrantFullMonthReward(ctx context.Context, userID int64, month string, points int64) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	ref := "full-month-" + month
	var dup int
	if err := tx.QueryRowContext(ctx, `
		SELECT 1 FROM checkin_point_ledger
		WHERE user_id = $1 AND ref = $2 AND kind = 'full_month'
	`, userID, ref).Scan(&dup); err == nil {
		return false, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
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
		VALUES ($1, $2, $3, 'full_month', $4)
	`, userID, points, balanceAfter, ref); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (r *checkInRepository) ListCheckInDates(ctx context.Context, userID int64) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT to_char(checkin_date, 'YYYY-MM-DD')
		FROM checkin_records WHERE user_id = $1 ORDER BY checkin_date ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	dates := make([]string, 0)
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		dates = append(dates, d)
	}
	return dates, rows.Err()
}
