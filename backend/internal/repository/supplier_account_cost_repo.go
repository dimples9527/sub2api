package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/shopspring/decimal"
)

// UpsertAccountCosts 写入上游账号当日成本快照。
//
// 同一账号同一天只有一行，重复同步是原地更新。只写拿到上游成本的行：
// 「查不到」不落库，页面自然显示「—」，也不会被预警当成 0 去算超额。
func (r *supplierProviderDataRepository) UpsertAccountCosts(ctx context.Context, providerID int64, statDay time.Time, rows []service.SupplierProviderAccountCostRow, syncedAt time.Time) error {
	if len(rows) == 0 {
		return nil
	}
	day := supplierStatDate(statDay)
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin supplier account cost upsert: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, row := range rows {
		if row.AccountID <= 0 || row.UpstreamCost == nil {
			continue
		}
		var localCost any
		if row.LocalCost != nil {
			localCost = *row.LocalCost
		}
		if _, execErr := tx.ExecContext(ctx, `
INSERT INTO supplier_provider_account_cost_daily (
  provider_id, account_id, stat_date, upstream_cost, local_cost, synced_at
) VALUES ($1,$2,$3,$4,$5,$6)
ON CONFLICT (account_id, stat_date) DO UPDATE SET
  upstream_cost=EXCLUDED.upstream_cost,
  local_cost=EXCLUDED.local_cost,
  synced_at=EXCLUDED.synced_at,
  updated_at=NOW()`, providerID, row.AccountID, day, *row.UpstreamCost, localCost, syncedAt); execErr != nil {
			return fmt.Errorf("upsert supplier account cost account_id=%d: %w", row.AccountID, execErr)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit supplier account cost upsert: %w", err)
	}
	return nil
}

// supplierAccountCostWhere 组装成本明细与汇总共用的筛选条件，保证两者口径完全一致。
func supplierAccountCostWhere(params service.SupplierAccountCostListParams) (string, []any) {
	where := []string{"1 = 1"}
	args := []any{}
	if params.ProviderID > 0 {
		args = append(args, params.ProviderID)
		where = append(where, fmt.Sprintf("c.provider_id = $%d", len(args)))
	}
	if params.AccountID > 0 {
		args = append(args, params.AccountID)
		where = append(where, fmt.Sprintf("c.account_id = $%d", len(args)))
	}
	if search := strings.TrimSpace(params.Search); search != "" {
		args = append(args, "%"+search+"%")
		where = append(where, fmt.Sprintf("(a.name ILIKE $%d OR a.upstream_account_key ILIKE $%d)", len(args), len(args)))
	}
	if !params.StartDate.IsZero() {
		args = append(args, supplierStatDate(params.StartDate))
		where = append(where, fmt.Sprintf("c.stat_date >= $%d", len(args)))
	}
	if !params.EndDate.IsZero() {
		args = append(args, supplierStatDate(params.EndDate))
		where = append(where, fmt.Sprintf("c.stat_date <= $%d", len(args)))
	}
	if params.OnlyOverrun {
		// 本地成本缺失的行是「未匹配」，既不能算收益也不算亏损，直接排除；
		// 剩余条件要求收益为负（本地收得比上游少）且亏损额超过该账号的生效阈值。
		where = append(where, `c.local_cost IS NOT NULL AND c.local_cost < c.upstream_cost AND (c.upstream_cost - c.local_cost) > `+supplierAccountCostThresholdExpr)
	}
	return strings.Join(where, " AND "), args
}

// supplierAccountCostThresholdExpr 是「该账号生效阈值」的 SQL 表达式：账号覆盖优先，其次全局默认。
// 与预警判定（AccountCostAlertThreshold）保持同一口径，否则会出现「页面标了亏损预警、实际没报警」。
const supplierAccountCostThresholdExpr = `COALESCE(
  (SELECT o.amount FROM supplier_account_cost_alert_overrides o WHERE o.account_id = c.account_id),
  (SELECT s.amount FROM supplier_account_cost_alert_settings s WHERE s.id = 1),
  0
)`

// supplierAccountCostOrderBy 把外部传入的排序键映射成固定列，未命中一律回落默认排序。
// 直接拼接列名会被拼 SQL，所以只允许白名单里的键。
func supplierAccountCostOrderBy(sortBy, sortOrder string) string {
	direction := "DESC"
	if strings.EqualFold(strings.TrimSpace(sortOrder), "asc") {
		direction = "ASC"
	}
	switch strings.TrimSpace(sortBy) {
	case "upstream_cost":
		return "c.upstream_cost " + direction
	case "local_cost":
		return "c.local_cost " + direction + " NULLS LAST"
	case "profit":
		// profit 是 SELECT 里的别名（本地 - 上游），PostgreSQL 允许在 ORDER BY 引用。
		return "profit " + direction + " NULLS LAST"
	case "account_name":
		return "LOWER(a.name) " + direction
	case "provider_name":
		return "LOWER(p.name) " + direction
	case "stat_date":
		return "c.stat_date " + direction + ", c.account_id ASC"
	default:
		// 默认按日期倒序、同日按收益从低到高：亏损最严重的排在最前，符合排查习惯。
		return "c.stat_date DESC, profit ASC NULLS LAST, c.account_id ASC"
	}
}

// supplierAccountCostAlertOrderBy 是事件列表的排序白名单。
func supplierAccountCostAlertOrderBy(sortBy, sortOrder string) string {
	direction := "DESC"
	if strings.EqualFold(strings.TrimSpace(sortOrder), "asc") {
		direction = "ASC"
	}
	switch strings.TrimSpace(sortBy) {
	case "overrun_amount":
		return "overrun_amount " + direction
	case "threshold":
		return "threshold_amount " + direction
	case "stat_date":
		return "stat_date " + direction + ", observed_at DESC"
	case "account_name":
		return "LOWER(account_name) " + direction
	default:
		return "observed_at DESC"
	}
}

func (r *supplierProviderDataRepository) ListAccountCosts(ctx context.Context, params service.SupplierAccountCostListParams) (service.SupplierAccountCostListResult, error) {
	page := params.Page
	if page <= 0 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	where, args := supplierAccountCostWhere(params)

	const fromClause = `
FROM supplier_provider_account_cost_daily c
JOIN supplier_providers p ON p.id = c.provider_id
JOIN supplier_provider_accounts a ON a.id = c.account_id`

	// 汇总用同一套 where，但不带分页：页面要的是「当前筛选范围」的合计，不是当前页的合计。
	var summary service.SupplierAccountCostSummary
	if err := r.db.QueryRowContext(ctx, `
SELECT COALESCE(SUM(c.upstream_cost), 0),
       COALESCE(SUM(c.local_cost), 0),
       COALESCE(SUM(CASE WHEN c.local_cost IS NULL THEN 0 ELSE c.local_cost - c.upstream_cost END), 0),
       COUNT(*) FILTER (WHERE c.local_cost IS NOT NULL AND c.local_cost < c.upstream_cost AND (c.upstream_cost - c.local_cost) > `+supplierAccountCostThresholdExpr+`),
       COUNT(DISTINCT c.account_id)`+fromClause+`
WHERE `+where, args...).Scan(&summary.UpstreamCost, &summary.LocalCost, &summary.Profit, &summary.LossAlertDays, &summary.AccountCount); err != nil {
		return service.SupplierAccountCostListResult{}, fmt.Errorf("summarize supplier account cost: %w", err)
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*)"+fromClause+" WHERE "+where, args...).Scan(&total); err != nil {
		return service.SupplierAccountCostListResult{}, fmt.Errorf("count supplier account cost: %w", err)
	}

	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	rows, err := r.db.QueryContext(ctx, `
SELECT c.stat_date, c.provider_id, p.name, c.account_id, a.name, a.upstream_account_key,
       c.upstream_cost, c.local_cost,
       CASE WHEN c.local_cost IS NULL THEN NULL ELSE c.local_cost - c.upstream_cost END AS profit,
       EXISTS (
         SELECT 1 FROM supplier_account_cost_alert_events ev
         WHERE ev.account_id = c.account_id AND ev.stat_date = c.stat_date
           AND ev.event_type = 'account_cost_overrun' AND ev.status = 'active'
       ) AS has_active_alert`+fromClause+`
WHERE `+where+fmt.Sprintf(" ORDER BY %s LIMIT $%d OFFSET $%d", supplierAccountCostOrderBy(params.SortBy, params.SortOrder), len(args)+1, len(args)+2), queryArgs...)
	if err != nil {
		return service.SupplierAccountCostListResult{}, fmt.Errorf("query supplier account cost: %w", err)
	}
	defer rows.Close()

	items := make([]service.SupplierAccountCostItem, 0, pageSize)
	for rows.Next() {
		var item service.SupplierAccountCostItem
		var statDate time.Time
		var upstream decimal.NullDecimal
		var local decimal.NullDecimal
		var profit decimal.NullDecimal
		if err := rows.Scan(&statDate, &item.ProviderID, &item.ProviderName, &item.AccountID, &item.AccountName,
			&item.UpstreamKey, &upstream, &local, &profit, &item.HasActiveAlert); err != nil {
			return service.SupplierAccountCostListResult{}, fmt.Errorf("scan supplier account cost: %w", err)
		}
		item.StatDate = statDate.Format("2006-01-02")
		if upstream.Valid {
			value := upstream.Decimal.InexactFloat64()
			item.UpstreamCost = &value
		}
		if local.Valid {
			value := local.Decimal.InexactFloat64()
			item.LocalCost = &value
		}
		if profit.Valid {
			value := profit.Decimal.InexactFloat64()
			item.Profit = &value
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return service.SupplierAccountCostListResult{}, fmt.Errorf("iterate supplier account cost: %w", err)
	}
	return service.SupplierAccountCostListResult{Items: items, Total: total, Page: page, PageSize: pageSize, Summary: summary}, nil
}

func (r *supplierProviderDataRepository) ListAccountCostAlertEvents(ctx context.Context, params service.SupplierAccountCostAlertListParams) (service.SupplierAccountCostAlertListResult, error) {
	page := params.Page
	if page <= 0 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	where := []string{"1 = 1"}
	args := []any{}
	if params.ProviderID > 0 {
		args = append(args, params.ProviderID)
		where = append(where, fmt.Sprintf("provider_id = $%d", len(args)))
	}
	if params.AccountID > 0 {
		args = append(args, params.AccountID)
		where = append(where, fmt.Sprintf("account_id = $%d", len(args)))
	}
	if status := strings.TrimSpace(params.Status); status != "" {
		args = append(args, status)
		where = append(where, fmt.Sprintf("status = $%d", len(args)))
	}
	if !params.StartDate.IsZero() {
		args = append(args, supplierStatDate(params.StartDate))
		where = append(where, fmt.Sprintf("stat_date >= $%d", len(args)))
	}
	if !params.EndDate.IsZero() {
		args = append(args, supplierStatDate(params.EndDate))
		where = append(where, fmt.Sprintf("stat_date <= $%d", len(args)))
	}
	whereSQL := strings.Join(where, " AND ")

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM supplier_account_cost_alert_events WHERE "+whereSQL, args...).Scan(&total); err != nil {
		return service.SupplierAccountCostAlertListResult{}, fmt.Errorf("count supplier account cost alert events: %w", err)
	}
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	rows, err := r.db.QueryContext(ctx,
		"SELECT "+supplierAccountCostAlertEventColumns+" FROM supplier_account_cost_alert_events WHERE "+whereSQL+
			fmt.Sprintf(" ORDER BY %s LIMIT $%d OFFSET $%d", supplierAccountCostAlertOrderBy(params.SortBy, params.SortOrder), len(args)+1, len(args)+2), queryArgs...)
	if err != nil {
		return service.SupplierAccountCostAlertListResult{}, fmt.Errorf("query supplier account cost alert events: %w", err)
	}
	defer rows.Close()

	items := make([]service.SupplierAccountCostAlertEvent, 0, pageSize)
	for rows.Next() {
		item, scanErr := scanSupplierAccountCostAlertEvent(rows.Scan)
		if scanErr != nil {
			return service.SupplierAccountCostAlertListResult{}, fmt.Errorf("scan supplier account cost alert event: %w", scanErr)
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return service.SupplierAccountCostAlertListResult{}, fmt.Errorf("iterate supplier account cost alert events: %w", err)
	}
	return service.SupplierAccountCostAlertListResult{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// ListAccountCostAttribution 汇总单日上游花费去向：按上游账号对比「上游实际成本」与
// 「本地用户用量按上游账号倍率折算的成本」，并附带当天健康守护测试次数与最近检查时间。
//
// 只返回当天上游成本 > 0 的账号：没有上游扣费的账号不会产生「花费去向」问题。
// 查询按应用时区划分自然日，与账号成本日表、usage_logs 的日期口径保持一致。
func (r *supplierProviderDataRepository) ListAccountCostAttribution(ctx context.Context, params service.SupplierAccountCostAttributionParams) (service.SupplierAccountCostAttributionResult, error) {
	day := params.Date
	if day.IsZero() {
		day = time.Now()
	}
	statDate := supplierStatDate(day)
	result := service.SupplierAccountCostAttributionResult{
		Date:  statDate.Format("2006-01-02"),
		Items: make([]service.SupplierAccountCostAttributionRow, 0),
	}
	if !r.supplierAccountCostTableReady(ctx) {
		return result, nil
	}
	dayStart := timezone.StartOfDay(day)
	dayEnd := dayStart.AddDate(0, 0, 1)

	where := []string{"p.deleted_at IS NULL", "c.stat_date = $1", "c.upstream_cost > 0"}
	args := []any{statDate}
	if params.ProviderID > 0 {
		args = append(args, params.ProviderID)
		where = append(where, fmt.Sprintf("c.provider_id = $%d", len(args)))
	}
	if search := strings.TrimSpace(params.Search); search != "" {
		args = append(args, "%"+search+"%")
		n := len(args)
		where = append(where, fmt.Sprintf("(spa.name ILIKE $%d OR spa.upstream_account_key ILIKE $%d OR COALESCE(la.name, '') ILIKE $%d OR p.name ILIKE $%d)", n, n, n, n))
	}
	args = append(args, dayStart, dayEnd)
	startArg := len(args) - 1
	endArg := len(args)

	rows, err := r.db.QueryContext(ctx, `
WITH usage_agg AS (
  SELECT ul.account_id,
         COUNT(*) AS requests,
         COALESCE(SUM(ul.actual_cost), 0) AS revenue,
         COALESCE(SUM(COALESCE(ul.account_stats_cost, ul.total_cost * ul.account_rate_multiplier)), 0) AS usage_cost,
         COALESCE(SUM(ul.total_cost), 0) AS standard_cost
  FROM usage_logs ul
  WHERE ul.created_at >= $`+fmt.Sprintf("%d", startArg)+` AND ul.created_at < $`+fmt.Sprintf("%d", endArg)+`
  GROUP BY ul.account_id
), health_agg AS (
  SELECT h.local_account_id,
         COUNT(*) AS test_count,
         COUNT(*) FILTER (WHERE h.status = 'failed') AS failed_count,
         COALESCE(string_agg(DISTINCT NULLIF(h.model_id, ''), ','), '') AS test_models,
         MAX(h.checked_at) AS last_checked_at
  FROM supplier_account_health_history h
  WHERE h.checked_at >= $`+fmt.Sprintf("%d", startArg)+` AND h.checked_at < $`+fmt.Sprintf("%d", endArg)+`
  GROUP BY h.local_account_id
)
SELECT c.stat_date,
       p.id, p.name,
       spa.id, spa.name, spa.upstream_account_key,
       COALESCE(spa.local_account_id, 0),
       COALESCE(la.name, ''),
       COALESCE(la.schedulable, FALSE),
       c.upstream_cost,
       COALESCE(spa.rate_multiplier, 0),
       COALESCE(u.requests, 0),
       COALESCE(u.revenue, 0),
       COALESCE(u.usage_cost, 0),
       COALESCE(u.standard_cost, 0),
       COALESCE(h.test_count, 0),
       COALESCE(h.failed_count, 0),
       COALESCE(h.test_models, ''),
       h.last_checked_at
FROM supplier_provider_account_cost_daily c
JOIN supplier_provider_accounts spa ON spa.id = c.account_id
JOIN supplier_providers p ON p.id = spa.provider_id AND p.deleted_at IS NULL
LEFT JOIN accounts la ON la.id = spa.local_account_id AND la.deleted_at IS NULL
LEFT JOIN usage_agg u ON u.account_id = spa.local_account_id
LEFT JOIN health_agg h ON h.local_account_id = spa.local_account_id
WHERE `+strings.Join(where, " AND ")+`
ORDER BY (c.upstream_cost - COALESCE(u.usage_cost, 0) * COALESCE(spa.rate_multiplier, 0)) DESC,
         c.upstream_cost DESC, spa.id ASC`, args...)
	if err != nil {
		return service.SupplierAccountCostAttributionResult{}, fmt.Errorf("query supplier account cost attribution: %w", err)
	}
	defer rows.Close()

	allRows := make([]service.SupplierAccountCostAttributionRow, 0)
	for rows.Next() {
		var item service.SupplierAccountCostAttributionRow
		var statDay time.Time
		var upstreamCost, upstreamRate, revenue, usageCost, standardCost float64
		var lastChecked sql.NullTime
		if scanErr := rows.Scan(
			&statDay,
			&item.ProviderID, &item.ProviderName,
			&item.AccountID, &item.AccountName, &item.UpstreamKey,
			&item.LocalAccountID,
			&item.LocalAccount,
			&item.LocalAccountSchedulable,
			&upstreamCost,
			&upstreamRate,
			&item.Requests,
			&revenue,
			&usageCost,
			&standardCost,
			&item.HealthTestCount,
			&item.HealthFailedCount,
			&item.HealthModels,
			&lastChecked,
		); scanErr != nil {
			return service.SupplierAccountCostAttributionResult{}, fmt.Errorf("scan supplier account cost attribution: %w", scanErr)
		}
		item.StatDate = statDay.Format("2006-01-02")
		item.UpstreamCost = upstreamCost
		item.UpstreamRate = upstreamRate
		item.UsageCost = usageCost
		item.ExpectedCost = usageCost * upstreamRate
		item.ExtraCost = upstreamCost - item.ExpectedCost
		item.StandardCost = standardCost
		item.Revenue = revenue
		if lastChecked.Valid {
			value := lastChecked.Time
			item.LastHealthCheckedAt = &value
		}
		item.ReasonCode = supplierAccountCostAttributionReason(item)
		allRows = append(allRows, item)
	}
	if err := rows.Err(); err != nil {
		return service.SupplierAccountCostAttributionResult{}, fmt.Errorf("iterate supplier account cost attribution: %w", err)
	}

	summary := service.SupplierAccountCostAttributionSummary{}
	for _, item := range allRows {
		summary.UpstreamCost += item.UpstreamCost
		summary.ExpectedCost += item.ExpectedCost
		summary.UsageCost += item.UsageCost
		summary.HealthTestCount += item.HealthTestCount
		if item.Requests == 0 {
			summary.IdleAccountCount++
		}
		if item.ExtraCost > 0 {
			summary.AbnormalAccountCount++
			summary.ExtraCost += item.ExtraCost
		}
	}
	summary.TotalAccounts = int64(len(allRows))

	items := allRows
	if params.OnlyAbnormal {
		items = make([]service.SupplierAccountCostAttributionRow, 0, len(allRows))
		for _, item := range allRows {
			if item.ExtraCost > 1e-9 {
				items = append(items, item)
			}
		}
	}
	result.Items = items
	result.Summary = summary
	return result, nil
}

func supplierAccountCostAttributionReason(item service.SupplierAccountCostAttributionRow) string {
	hasExtra := item.ExtraCost > 1e-9
	switch {
	case item.LocalAccountID <= 0:
		return service.SupplierCostAttributionReasonUnbound
	case item.Requests == 0 && item.HealthTestCount > 0:
		return service.SupplierCostAttributionReasonIdleHealth
	case item.Requests == 0:
		return service.SupplierCostAttributionReasonIdleNoHealth
	case hasExtra && item.HealthTestCount > 0:
		return service.SupplierCostAttributionReasonExtraHealth
	case hasExtra:
		return service.SupplierCostAttributionReasonExtra
	case item.HealthTestCount > 0:
		return service.SupplierCostAttributionReasonNormalHealth
	default:
		return service.SupplierCostAttributionReasonNormal
	}
}
