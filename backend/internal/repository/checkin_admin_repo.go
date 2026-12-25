package repository

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// 管理端签到流水的只读查询：与可疑签到报表共用 checkInReportRepository，
// 通过 users 左连接补齐邮箱/用户名，不改动 ent 共享 schema。

func appendAdminCheckInKeywordClause(
	clauses []string,
	args []any,
	userCol, emailCol, usernameCol, keyword string,
) ([]string, []any) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return clauses, args
	}
	if id, err := strconv.ParseInt(keyword, 10, 64); err == nil && id > 0 {
		args = append(args, id)
		idParam := "$" + strconv.Itoa(len(args))
		args = append(args, "%"+escapeLikePattern(keyword)+"%")
		likeParam := "$" + strconv.Itoa(len(args))
		clauses = append(clauses, fmt.Sprintf(
			"(%s = %s OR %s ILIKE %s OR %s ILIKE %s)",
			userCol, idParam, emailCol, likeParam, usernameCol, likeParam,
		))
		return clauses, args
	}
	args = append(args, "%"+escapeLikePattern(keyword)+"%")
	likeParam := "$" + strconv.Itoa(len(args))
	clauses = append(clauses, fmt.Sprintf(
		"(%s ILIKE %s OR %s ILIKE %s)",
		emailCol, likeParam, usernameCol, likeParam,
	))
	return clauses, args
}

func buildAdminCheckInRecordWhere(filter service.CheckInAdminRecordFilter) (string, []any) {
	clauses := []string{"1=1"}
	args := make([]any, 0, 6)
	if filter.UserID > 0 {
		args = append(args, filter.UserID)
		clauses = append(clauses, "r.user_id = $"+strconv.Itoa(len(args)))
	}
	clauses, args = appendAdminCheckInKeywordClause(clauses, args, "r.user_id", "u.email", "u.username", filter.Keyword)
	if filter.DateFrom != "" {
		args = append(args, filter.DateFrom)
		clauses = append(clauses, "r.checkin_date >= $"+strconv.Itoa(len(args))+"::date")
	}
	if filter.DateTo != "" {
		args = append(args, filter.DateTo)
		clauses = append(clauses, "r.checkin_date <= $"+strconv.Itoa(len(args))+"::date")
	}
	switch filter.IsMakeup {
	case "yes":
		clauses = append(clauses, "r.is_makeup = TRUE")
	case "no":
		clauses = append(clauses, "r.is_makeup = FALSE")
	}
	return strings.Join(clauses, " AND "), args
}

func buildAdminCheckInLedgerWhere(filter service.CheckInAdminLedgerFilter) (string, []any) {
	clauses := []string{"1=1"}
	args := make([]any, 0, 6)
	if filter.UserID > 0 {
		args = append(args, filter.UserID)
		clauses = append(clauses, "l.user_id = $"+strconv.Itoa(len(args)))
	}
	clauses, args = appendAdminCheckInKeywordClause(clauses, args, "l.user_id", "u.email", "u.username", filter.Keyword)
	switch filter.Kind {
	case "checkin", "lucky", "full_month", "makeup", "redeem":
		args = append(args, filter.Kind)
		clauses = append(clauses, "l.kind = $"+strconv.Itoa(len(args)))
	}
	if filter.DateFrom != "" {
		args = append(args, filter.DateFrom)
		clauses = append(clauses, "l.created_at >= ($"+strconv.Itoa(len(args))+"::date)::timestamp AT TIME ZONE 'Asia/Shanghai'")
	}
	if filter.DateTo != "" {
		args = append(args, filter.DateTo)
		clauses = append(clauses, "l.created_at < (($"+strconv.Itoa(len(args))+"::date + 1)::timestamp AT TIME ZONE 'Asia/Shanghai')")
	}
	return strings.Join(clauses, " AND "), args
}

func normalizeAdminListPagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return page, pageSize
}

// ListAllCheckInRecords 分页返回全平台签到记录（含用户邮箱/用户名），按签到日期倒序。
func (r *checkInReportRepository) ListAllCheckInRecords(
	ctx context.Context,
	filter service.CheckInAdminRecordFilter,
) ([]service.CheckInAdminRecordItem, int64, error) {
	where, args := buildAdminCheckInRecordWhere(filter)
	fromWhere := ` FROM checkin_records r LEFT JOIN users u ON u.id = r.user_id WHERE ` + where

	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*)`+fromWhere, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	page, pageSize := normalizeAdminListPagination(filter.Page, filter.PageSize)
	listArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	query := `SELECT r.id, r.user_id, COALESCE(u.email, ''), COALESCE(u.username, ''),
	       to_char(r.checkin_date, 'YYYY-MM-DD'), r.reward, r.points_awarded,
	       COALESCE((
	           SELECT l.delta FROM checkin_point_ledger l
	           WHERE l.user_id = r.user_id AND l.kind = 'lucky'
	             AND l.ref = 'lucky-' || to_char(r.checkin_date, 'YYYY-MM-DD')
	           LIMIT 1
	       ), 0),
	       (
	           SELECT l.balance_after - l.delta FROM checkin_point_ledger l
	           WHERE l.user_id = r.user_id AND l.kind = 'checkin'
	             AND l.ref = to_char(r.checkin_date, 'YYYY-MM-DD')
	           LIMIT 1
	       ),
	       r.is_makeup,
	       COALESCE(r.bonus_multiplier, 1),
	       to_char(r.created_at AT TIME ZONE 'Asia/Shanghai', 'YYYY-MM-DD HH24:MI:SS')` +
		fromWhere +
		` ORDER BY r.checkin_date DESC, r.id DESC LIMIT $` + strconv.Itoa(len(args)+1) +
		` OFFSET $` + strconv.Itoa(len(args)+2)

	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]service.CheckInAdminRecordItem, 0)
	for rows.Next() {
		var item service.CheckInAdminRecordItem
		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.Email,
			&item.Username,
			&item.CheckinDate,
			&item.Reward,
			&item.PointsAwarded,
			&item.LuckyPoints,
			&item.PointsBefore,
			&item.IsMakeup,
			&item.BonusMultiplier,
			&item.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		item.TotalPoints = item.PointsAwarded + item.LuckyPoints
		if item.PointsBefore != nil {
			after := *item.PointsBefore + item.TotalPoints
			item.PointsAfter = &after
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// ListAllPointsLedger 分页返回全平台积分流水（含用户邮箱/用户名），按发生时间倒序。
func (r *checkInReportRepository) ListAllPointsLedger(
	ctx context.Context,
	filter service.CheckInAdminLedgerFilter,
) ([]service.CheckInAdminLedgerItem, int64, error) {
	where, args := buildAdminCheckInLedgerWhere(filter)
	fromWhere := ` FROM checkin_point_ledger l LEFT JOIN users u ON u.id = l.user_id WHERE ` + where

	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*)`+fromWhere, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	page, pageSize := normalizeAdminListPagination(filter.Page, filter.PageSize)
	listArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	query := `SELECT l.id, l.user_id, COALESCE(u.email, ''), COALESCE(u.username, ''),
	       l.delta, l.balance_after, l.kind, l.ref, COALESCE(l.amount, 0),
	       to_char(l.created_at AT TIME ZONE 'Asia/Shanghai', 'YYYY-MM-DD HH24:MI:SS')` +
		fromWhere +
		` ORDER BY l.created_at DESC, l.id DESC LIMIT $` + strconv.Itoa(len(args)+1) +
		` OFFSET $` + strconv.Itoa(len(args)+2)

	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]service.CheckInAdminLedgerItem, 0)
	for rows.Next() {
		var item service.CheckInAdminLedgerItem
		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.Email,
			&item.Username,
			&item.Delta,
			&item.BalanceAfter,
			&item.Kind,
			&item.Ref,
			&item.Amount,
			&item.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// ListAllPointsComposition 按用户和东八区自然日聚合积分流水，
// 分别汇总签到、转盘翻倍、满勤、补签、兑换与净变动，按日期倒序。
func (r *checkInReportRepository) ListAllPointsComposition(
	ctx context.Context,
	filter service.CheckInAdminLedgerFilter,
) ([]service.CheckInAdminCompositionItem, int64, error) {
	where, args := buildAdminCheckInLedgerWhere(filter)
	fromWhere := ` FROM checkin_point_ledger l LEFT JOIN users u ON u.id = l.user_id WHERE ` + where
	dayExpr := `(l.created_at AT TIME ZONE 'Asia/Shanghai')::date`

	var total int64
	countQuery := `SELECT COUNT(*) FROM (SELECT 1` + fromWhere + ` GROUP BY l.user_id, ` + dayExpr + `) grouped`
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	page, pageSize := normalizeAdminListPagination(filter.Page, filter.PageSize)
	listArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	query := `SELECT l.user_id, COALESCE(u.email, ''), COALESCE(u.username, ''),
	       to_char(` + dayExpr + `, 'YYYY-MM-DD') AS day,
	       COALESCE(SUM(l.delta) FILTER (WHERE l.kind = 'checkin'), 0)::bigint,
	       COALESCE(SUM(l.delta) FILTER (WHERE l.kind = 'lucky'), 0)::bigint,
	       COALESCE(SUM(l.delta) FILTER (WHERE l.kind = 'full_month'), 0)::bigint,
	       COALESCE(SUM(l.delta) FILTER (WHERE l.kind = 'makeup'), 0)::bigint,
	       COALESCE(SUM(l.delta) FILTER (WHERE l.kind = 'redeem'), 0)::bigint,
	       COALESCE(SUM(l.delta), 0)::bigint` +
		fromWhere +
		` GROUP BY l.user_id, u.email, u.username, ` + dayExpr +
		` ORDER BY day DESC, l.user_id ASC LIMIT $` + strconv.Itoa(len(args)+1) +
		` OFFSET $` + strconv.Itoa(len(args)+2)

	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]service.CheckInAdminCompositionItem, 0)
	for rows.Next() {
		var item service.CheckInAdminCompositionItem
		if err := rows.Scan(
			&item.UserID,
			&item.Email,
			&item.Username,
			&item.Date,
			&item.CheckinPoints,
			&item.LuckyPoints,
			&item.FullMonthPoints,
			&item.MakeupPoints,
			&item.RedeemPoints,
			&item.NetPoints,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}
