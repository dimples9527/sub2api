package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// leaderboardRepository 使用原生 SQL 访问充值总榜与排行榜可见性配置表，
// 不引入共享 ent schema，也不复用系统 settings 表。
type leaderboardRepository struct {
	db *sql.DB
}

// NewLeaderboardRepository 创建排行榜仓储。
func NewLeaderboardRepository(db *sql.DB) service.LeaderboardRepository {
	return &leaderboardRepository{db: db}
}

// rechargeTotalsCTE 汇总用户累计充值：与后台余额历史口径一致，
// 取已使用的正向余额类记录（balance 为充值/兑换码，admin_balance 为管理员手动调账）。
const rechargeTotalsCTE = `
	SELECT rc.used_by AS user_id, SUM(rc.value) AS total
	FROM redeem_codes rc
	JOIN users u ON u.id = rc.used_by AND u.deleted_at IS NULL
	WHERE rc.used_by IS NOT NULL
	  AND rc.status = 'used'
	  AND rc.value > 0
	  AND rc.type IN ('balance', 'admin_balance')
	GROUP BY rc.used_by
`

func (r *leaderboardRepository) RechargeRank(ctx context.Context, limit int) ([]service.LeaderboardRechargeRankRow, error) {
	rows, err := r.db.QueryContext(ctx, `
		WITH totals AS (`+rechargeTotalsCTE+`)
		SELECT user_id, total::double precision
		FROM totals
		ORDER BY total DESC, user_id ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]service.LeaderboardRechargeRankRow, 0)
	for rows.Next() {
		var row service.LeaderboardRechargeRankRow
		if err := rows.Scan(&row.UserID, &row.TotalRecharged); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (r *leaderboardRepository) RechargeRankAndTotal(ctx context.Context, userID int64) (int, float64, error) {
	var rank int
	var total float64
	err := r.db.QueryRowContext(ctx, `
		WITH totals AS (`+rechargeTotalsCTE+`),
		ranked AS (
			SELECT user_id, total, ROW_NUMBER() OVER (ORDER BY total DESC, user_id ASC) AS rank
			FROM totals
		)
		SELECT COALESCE(MAX(rank), 0), COALESCE(MAX(total), 0)::double precision
		FROM ranked
		WHERE user_id = $1
	`, userID).Scan(&rank, &total)
	if err != nil {
		return 0, 0, err
	}
	return rank, total, nil
}

func leaderboardPeriodStartSQL(period string) string {
	if period == "month" {
		return "date_trunc('month', (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Shanghai'))::date"
	}
	return "date_trunc('week', (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Shanghai'))::date"
}

func (r *leaderboardRepository) SignInRank(ctx context.Context, period string, limit int) ([]service.LeaderboardScoreRankRow, error) {
	start := leaderboardPeriodStartSQL(period)
	rows, err := r.db.QueryContext(ctx, `
		SELECT user_id, points, days
		FROM (
			SELECT user_id,
			       COALESCE(SUM(points_awarded) FILTER (WHERE checkin_date >= `+start+`), 0)::bigint AS points,
			       COUNT(*) FILTER (WHERE checkin_date >= `+start+`)::int AS days
			FROM checkin_records
			GROUP BY user_id
		) aggregated
		WHERE points > 0
		ORDER BY points DESC, days DESC, user_id ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]service.LeaderboardScoreRankRow, 0)
	for rows.Next() {
		var row service.LeaderboardScoreRankRow
		if err := rows.Scan(&row.UserID, &row.Points, &row.Days); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (r *leaderboardRepository) SignInRankOfUser(ctx context.Context, userID int64, period string) (int, int64, int, error) {
	start := leaderboardPeriodStartSQL(period)
	var rank int
	var points int64
	var days int
	err := r.db.QueryRowContext(ctx, `
		WITH aggregated AS (
			SELECT user_id,
			       COALESCE(SUM(points_awarded) FILTER (WHERE checkin_date >= `+start+`), 0)::bigint AS points,
			       COUNT(*) FILTER (WHERE checkin_date >= `+start+`)::int AS days
			FROM checkin_records
			GROUP BY user_id
		),
		ranked AS (
			SELECT user_id, points, days,
			       ROW_NUMBER() OVER (ORDER BY points DESC, days DESC, user_id ASC) AS rank
			FROM aggregated
			WHERE points > 0
		)
		SELECT COALESCE(MAX(rank), 0), COALESCE(MAX(points), 0), COALESCE(MAX(days), 0)
		FROM ranked
		WHERE user_id = $1
	`, userID).Scan(&rank, &points, &days)
	if err != nil {
		return 0, 0, 0, err
	}
	return rank, points, days, nil
}

func (r *leaderboardRepository) PointsRank(ctx context.Context, limit int) ([]service.LeaderboardScoreRankRow, error) {
	rows, err := r.db.QueryContext(ctx, `
		WITH point_totals AS (
			SELECT user_id,
			       COALESCE(SUM(delta) FILTER (WHERE delta > 0), 0)::bigint AS points
			FROM checkin_point_ledger
			GROUP BY user_id
			HAVING COALESCE(SUM(delta) FILTER (WHERE delta > 0), 0) > 0
		),
		checkin_days AS (
			SELECT user_id, COUNT(*)::int AS days
			FROM checkin_records
			GROUP BY user_id
		)
		SELECT p.user_id, p.points, COALESCE(d.days, 0)
		FROM point_totals p
		LEFT JOIN checkin_days d ON d.user_id = p.user_id
		ORDER BY p.points DESC, COALESCE(d.days, 0) DESC, p.user_id ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]service.LeaderboardScoreRankRow, 0)
	for rows.Next() {
		var row service.LeaderboardScoreRankRow
		if err := rows.Scan(&row.UserID, &row.Points, &row.Days); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (r *leaderboardRepository) PointsRankOfUser(ctx context.Context, userID int64) (int, int64, error) {
	var rank int
	var points int64
	err := r.db.QueryRowContext(ctx, `
		WITH point_totals AS (
			SELECT user_id,
			       COALESCE(SUM(delta) FILTER (WHERE delta > 0), 0)::bigint AS points
			FROM checkin_point_ledger
			GROUP BY user_id
			HAVING COALESCE(SUM(delta) FILTER (WHERE delta > 0), 0) > 0
		),
		checkin_days AS (
			SELECT user_id, COUNT(*)::int AS days
			FROM checkin_records
			GROUP BY user_id
		),
		ranked AS (
			SELECT p.user_id, p.points,
			       ROW_NUMBER() OVER (ORDER BY p.points DESC, COALESCE(d.days, 0) DESC, p.user_id ASC) AS rank
			FROM point_totals p
			LEFT JOIN checkin_days d ON d.user_id = p.user_id
		)
		SELECT COALESCE(MAX(rank), 0), COALESCE(MAX(points), 0)
		FROM ranked
		WHERE user_id = $1
	`, userID).Scan(&rank, &points)
	if err != nil {
		return 0, 0, err
	}
	return rank, points, nil
}

// ListUserIdentities 批量查询用户邮箱/用户名，供充值总榜脱敏展示。
func (r *leaderboardRepository) ListUserIdentities(ctx context.Context, userIDs []int64) (map[int64]service.LeaderboardUserIdentity, error) {
	result := make(map[int64]service.LeaderboardUserIdentity, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	placeholders := make([]string, len(userIDs))
	args := make([]any, len(userIDs))
	for i, id := range userIDs {
		placeholders[i] = "$" + strconv.Itoa(i+1)
		args[i] = id
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, COALESCE(email, ''), COALESCE(username, '')
		FROM users
		WHERE id IN (`+strings.Join(placeholders, ",")+`)
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var email, username string
		if err := rows.Scan(&id, &email, &username); err != nil {
			return nil, err
		}
		result[id] = service.LeaderboardUserIdentity{Email: email, Username: username}
	}
	return result, rows.Err()
}

func (r *leaderboardRepository) GetAccessSettings(ctx context.Context) (service.LeaderboardAccessSettings, error) {
	settings := service.LeaderboardAccessSettings{
		DefaultAllowed: false,
		AllowUserIDs:   []int64{},
		DenyUserIDs:    []int64{},
	}
	var rawAllowUserIDs, rawDenyUserIDs []byte
	var updatedBy sql.NullInt64
	err := r.db.QueryRowContext(ctx, `
		SELECT default_allowed, allow_user_ids, deny_user_ids, updated_at, updated_by
		FROM leaderboard_access_settings
		WHERE id = 1
	`).Scan(&settings.DefaultAllowed, &rawAllowUserIDs, &rawDenyUserIDs, &settings.UpdatedAt, &updatedBy)
	if err != nil {
		if err == sql.ErrNoRows {
			return settings, nil
		}
		return service.LeaderboardAccessSettings{}, err
	}
	if len(rawAllowUserIDs) > 0 {
		var userIDs []int64
		if err := json.Unmarshal(rawAllowUserIDs, &userIDs); err != nil {
			return service.LeaderboardAccessSettings{}, err
		}
		settings.AllowUserIDs = userIDs
	}
	if len(rawDenyUserIDs) > 0 {
		var userIDs []int64
		if err := json.Unmarshal(rawDenyUserIDs, &userIDs); err != nil {
			return service.LeaderboardAccessSettings{}, err
		}
		settings.DenyUserIDs = userIDs
	}
	if settings.AllowUserIDs == nil {
		settings.AllowUserIDs = []int64{}
	}
	if settings.DenyUserIDs == nil {
		settings.DenyUserIDs = []int64{}
	}
	if updatedBy.Valid {
		value := updatedBy.Int64
		settings.UpdatedBy = &value
	}
	return settings, nil
}

func (r *leaderboardRepository) SaveAccessSettings(ctx context.Context, defaultAllowed bool, allowUserIDs, denyUserIDs []int64, updatedBy int64) error {
	if allowUserIDs == nil {
		allowUserIDs = []int64{}
	}
	if denyUserIDs == nil {
		denyUserIDs = []int64{}
	}
	rawAllowUserIDs, err := json.Marshal(allowUserIDs)
	if err != nil {
		return err
	}
	rawDenyUserIDs, err := json.Marshal(denyUserIDs)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO leaderboard_access_settings (id, default_allowed, allow_user_ids, deny_user_ids, updated_at, updated_by)
		VALUES (1, $1, $2::jsonb, $3::jsonb, $4, $5)
		ON CONFLICT (id) DO UPDATE
		SET default_allowed = EXCLUDED.default_allowed,
		    allow_user_ids = EXCLUDED.allow_user_ids,
		    deny_user_ids = EXCLUDED.deny_user_ids,
		    updated_at = EXCLUDED.updated_at,
		    updated_by = EXCLUDED.updated_by
	`, defaultAllowed, string(rawAllowUserIDs), string(rawDenyUserIDs), time.Now().UTC(), updatedBy)
	return err
}

func (r *leaderboardRepository) GetRuleSettings(ctx context.Context) (service.LeaderboardRuleSettings, error) {
	settings := service.LeaderboardRuleSettings{MaskPrefixLength: 3}
	var updatedBy sql.NullInt64
	err := r.db.QueryRowContext(ctx, `
		SELECT mask_prefix_length, updated_at, updated_by
		FROM leaderboard_rule_settings
		WHERE id = 1
	`).Scan(&settings.MaskPrefixLength, &settings.UpdatedAt, &updatedBy)
	if err != nil {
		if err == sql.ErrNoRows {
			return settings, nil
		}
		return service.LeaderboardRuleSettings{}, err
	}
	if updatedBy.Valid {
		value := updatedBy.Int64
		settings.UpdatedBy = &value
	}
	return settings, nil
}

func (r *leaderboardRepository) SaveRuleSettings(ctx context.Context, maskPrefixLength int, updatedBy int64) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO leaderboard_rule_settings (id, mask_prefix_length, updated_at, updated_by)
		VALUES (1, $1, $2, $3)
		ON CONFLICT (id) DO UPDATE
		SET mask_prefix_length = EXCLUDED.mask_prefix_length,
		    updated_at = EXCLUDED.updated_at,
		    updated_by = EXCLUDED.updated_by
	`, maskPrefixLength, time.Now().UTC(), updatedBy)
	return err
}
