package repository

import (
	"context"
	"database/sql"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// checkInReportRepository 用原生 SQL 聚合用户充值与签到数据，避免改动共享 ent schema。
type checkInReportRepository struct {
	db *sql.DB
}

func NewCheckInReportRepository(db *sql.DB) service.CheckInReportRepository {
	return &checkInReportRepository{db: db}
}

// 签到日期按东八区存储，所有"今天"的判断都统一到东八区，避免与数据库时区跨日错位。
// $1 = 行为窗口天数（window_days），$2 = 最少签到天数（min_checkins）。
const suspiciousCheckInCTE = `
	WITH last_pay AS (
		SELECT user_id, MAX(paid_at) AS last_paid_at
		FROM payment_orders
		WHERE status IN ('PAID', 'RECHARGING', 'COMPLETED') AND paid_at IS NOT NULL
		GROUP BY user_id
	),
	checkin_stats AS (
		SELECT user_id,
		       COUNT(*) FILTER (
		           WHERE checkin_date >= ((CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Shanghai')::date - (($1::int) - 1))
		       ) AS checkins,
		       MAX(checkin_date) AS last_checkin
		FROM checkin_records
		GROUP BY user_id
	)
`

// suspiciousCheckInWhere 只做"长期未充值"与充值状态的粗筛。
// 高频签到的最终判定（含连续天数）在 service 层完成，保证列表、总数、导出口径一致。
func suspiciousCheckInWhere(filter service.SuspiciousCheckInFilter) string {
	where := `u.deleted_at IS NULL AND (
		COALESCE(u.total_recharged, 0) = 0
		OR lp.last_paid_at IS NULL
		OR lp.last_paid_at < NOW() - ($1::int * INTERVAL '1 day')
	) AND (
		COALESCE(cs.checkins, 0) >= $2::int
		OR cs.last_checkin >= (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Shanghai')::date - 6
	)`
	switch filter.RechargeState {
	case "never":
		where += ` AND COALESCE(u.total_recharged, 0) = 0`
	case "exhausted":
		where += ` AND COALESCE(u.total_recharged, 0) > 0 AND COALESCE(u.balance, 0) <= 0`
	}
	return where
}

// ListSuspiciousCandidates 返回所有通过粗筛的候选用户及其窗口内签到统计，不分页。
// 连续签到的精筛与分页统一由 service 层负责，避免 SQL 候选集与最终集不一致导致总数虚高、导出漏数据。
func (r *checkInReportRepository) ListSuspiciousCandidates(ctx context.Context, filter service.SuspiciousCheckInFilter) ([]service.SuspiciousCheckInUser, error) {
	query := suspiciousCheckInCTE + `
		SELECT u.id, u.email, u.username, u.total_recharged, u.balance,
		       COALESCE(cs.checkins, 0)::int,
		       COALESCE(to_char(cs.last_checkin, 'YYYY-MM-DD'), ''),
		       COALESCE(to_char(lp.last_paid_at AT TIME ZONE 'Asia/Shanghai', 'YYYY-MM-DD'), '')
		FROM users u
		LEFT JOIN last_pay lp ON lp.user_id = u.id
		LEFT JOIN checkin_stats cs ON cs.user_id = u.id
		WHERE ` + suspiciousCheckInWhere(filter) + `
		ORDER BY cs.checkins DESC NULLS LAST, u.id ASC
	`
	args := []any{filter.WindowDays, filter.MinCheckins}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]service.SuspiciousCheckInUser, 0)
	for rows.Next() {
		var item service.SuspiciousCheckInUser
		if err := rows.Scan(
			&item.UserID,
			&item.Email,
			&item.Username,
			&item.TotalRecharged,
			&item.Balance,
			&item.Checkins,
			&item.LastCheckin,
			&item.LastRecharge,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
