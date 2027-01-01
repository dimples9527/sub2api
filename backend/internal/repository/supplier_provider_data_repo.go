package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type supplierProviderDataRepository struct {
	db *sql.DB
}

// supplierProviderGroupEffectivePlatformExpr 是上游分组展示平台的统一口径：
// 人工业务平台覆盖 > 上游返回的平台 > 本地映射分组的平台。
const supplierProviderGroupEffectivePlatformExpr = "COALESCE(NULLIF(group_platform_override.actual_platform, ''), NULLIF(g.platform, ''), NULLIF(lg.platform, ''), '')"

func NewSupplierProviderDataRepository(db *sql.DB) service.SupplierProviderDataRepository {
	return &supplierProviderDataRepository{db: db}
}

func (r *supplierProviderDataRepository) UpdateAccountRateSnapshot(ctx context.Context, providerID int64, upstreamKey string, rate float64, syncedAt time.Time) (bool, error) {
	var accountID int64
	err := r.db.QueryRowContext(ctx, `
UPDATE supplier_provider_accounts
SET rate_multiplier=$3, rate_sync_status='success', rate_sync_message='',
    last_rate_sync_at=$4, updated_at=$4
WHERE provider_id=$1 AND upstream_account_key=$2
RETURNING id`, providerID, strings.TrimSpace(upstreamKey), rate, syncedAt).Scan(&accountID)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("update supplier account rate snapshot: %w", err)
	}
	return true, nil
}

func (r *supplierProviderDataRepository) SaveMonitorSnapshot(ctx context.Context, providerID int64, monitors []service.SupplierProviderMonitorItem, seenAt time.Time) ([]service.SupplierProviderMonitorBinding, error) {
	if providerID <= 0 {
		return []service.SupplierProviderMonitorBinding{}, nil
	}
	if seenAt.IsZero() {
		seenAt = time.Now().UTC()
	} else {
		seenAt = seenAt.UTC()
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin supplier provider monitor snapshot: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	targetKeys := make([]string, 0, len(monitors))
	seenTargetKeys := make(map[string]struct{}, len(monitors))
	for _, monitor := range monitors {
		targetKey := strings.TrimSpace(monitor.Key)
		if targetKey == "" {
			targetKey = strings.TrimSpace(monitor.Name)
		}
		if targetKey == "" {
			continue
		}
		if _, exists := seenTargetKeys[targetKey]; !exists {
			seenTargetKeys[targetKey] = struct{}{}
			targetKeys = append(targetKeys, targetKey)
		}

		var targetID int64
		if err := tx.QueryRowContext(ctx, `
INSERT INTO supplier_provider_monitor_targets (
  provider_id, monitor_key, monitor_name, monitor_provider, primary_model,
  availability_7d, active, first_seen_at, last_seen_at, inactive_at, created_at, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, TRUE, $7, $7, NULL, NOW(), NOW())
ON CONFLICT (provider_id, monitor_key) DO UPDATE SET
  monitor_name = EXCLUDED.monitor_name,
  monitor_provider = EXCLUDED.monitor_provider,
  primary_model = EXCLUDED.primary_model,
  availability_7d = EXCLUDED.availability_7d,
  active = TRUE,
  last_seen_at = EXCLUDED.last_seen_at,
  inactive_at = NULL,
  updated_at = NOW()
RETURNING id`, providerID, targetKey, strings.TrimSpace(monitor.Name), strings.TrimSpace(monitor.Provider), strings.TrimSpace(monitor.PrimaryModel), monitor.Availability7D, seenAt).Scan(&targetID); err != nil {
			return nil, fmt.Errorf("upsert supplier provider monitor target: %w", err)
		}

		points := monitor.Timeline
		if len(points) == 0 {
			points = []service.SupplierProviderMonitorPoint{{Status: monitor.PrimaryStatus, LatencyMS: monitor.PrimaryLatencyMS, PingLatencyMS: monitor.PrimaryPingLatencyMS, CheckedAt: seenAt}}
		}
		for _, point := range points {
			checkedAt := point.CheckedAt
			if checkedAt.IsZero() {
				checkedAt = seenAt
			}
			checkedAt = checkedAt.UTC()
			if _, err := tx.ExecContext(ctx, `
INSERT INTO supplier_provider_monitor_samples (
  monitor_target_id, checked_at, status, raw_status, latency_ms, ping_latency_ms, availability_7d, created_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
ON CONFLICT (monitor_target_id, checked_at) DO UPDATE SET
  status = EXCLUDED.status,
  raw_status = EXCLUDED.raw_status,
  latency_ms = EXCLUDED.latency_ms,
  ping_latency_ms = EXCLUDED.ping_latency_ms,
  availability_7d = EXCLUDED.availability_7d`, targetID, checkedAt, normalizeSupplierProviderMonitorStatus(point.Status), strings.TrimSpace(point.Status), point.LatencyMS, point.PingLatencyMS, monitor.Availability7D); err != nil {
				return nil, fmt.Errorf("upsert supplier provider monitor sample: %w", err)
			}
		}
	}

	// 上游这一次返回的集合就是权威集合：没出现的监控项按下线处理，否则它会一直留在
	// active = TRUE，last_seen_at 冻结在最后一次出现的时刻，页面上和上游对不上。
	// 上游之后又出现时，前面的 upsert 会把 active 改回 TRUE 并清空 inactive_at。
	if _, err := tx.ExecContext(ctx, `
UPDATE supplier_provider_monitor_targets
SET active = FALSE, inactive_at = $3, updated_at = $3
WHERE provider_id = $1 AND active = TRUE AND NOT (monitor_key = ANY($2))`, providerID, pq.Array(targetKeys), seenAt); err != nil {
		return nil, fmt.Errorf("deactivate missing supplier provider monitor targets: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit supplier provider monitor snapshot: %w", err)
	}
	if len(targetKeys) == 0 {
		return []service.SupplierProviderMonitorBinding{}, nil
	}

	rows, err := r.db.QueryContext(ctx, `
SELECT t.id, t.provider_id, t.monitor_key, t.monitor_name,
       CASE WHEN local_account.id IS NULL THEN 0 ELSE b.local_account_id END AS local_account_id,
       COALESCE(local_account.name, '') AS local_account_name,
       COALESCE((
         SELECT jsonb_agg(
           jsonb_build_object(
             'id', local_group.id,
             'name', local_group.name,
             'platform', COALESCE(local_group.platform, ''),
             'rate_multiplier', COALESCE(local_group.rate_multiplier, 0),
             'subscription_type', COALESCE(local_group.subscription_type, '')
           )
           ORDER BY local_group.id
         )
         FROM account_groups account_group
         JOIN groups local_group ON local_group.id = account_group.group_id AND local_group.deleted_at IS NULL
         WHERE account_group.account_id = local_account.id
       ), '[]'::jsonb) AS binding_groups
FROM supplier_provider_monitor_targets t
LEFT JOIN supplier_provider_monitor_bindings b
  ON b.provider_id = t.provider_id
 AND b.monitor_target_id = t.id
 AND b.match_status = 'active'
LEFT JOIN accounts local_account
  ON local_account.id = b.local_account_id
 AND local_account.deleted_at IS NULL
WHERE t.provider_id = $1
  AND t.monitor_key = ANY($2)
ORDER BY t.id`, providerID, pq.Array(targetKeys))
	if err != nil {
		return nil, fmt.Errorf("query supplier provider monitor bindings: %w", err)
	}
	defer rows.Close()

	bindings := make([]service.SupplierProviderMonitorBinding, 0)
	for rows.Next() {
		var binding service.SupplierProviderMonitorBinding
		var localAccountID int64
		var bindingGroupsJSON []byte
		if err := rows.Scan(&binding.MonitorTargetID, &binding.ProviderID, &binding.MonitorKey, &binding.MonitorName, &localAccountID, &binding.LocalAccountName, &bindingGroupsJSON); err != nil {
			return nil, fmt.Errorf("scan supplier provider monitor binding: %w", err)
		}
		binding.LocalAccountID = localAccountID
		if err := json.Unmarshal(bindingGroupsJSON, &binding.BindingGroups); err != nil {
			return nil, fmt.Errorf("decode supplier provider monitor binding groups: %w", err)
		}
		bindings = append(bindings, binding)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate supplier provider monitor bindings: %w", err)
	}
	return bindings, nil
}

func (r *supplierProviderDataRepository) ListMonitorTargets(ctx context.Context, params service.SupplierProviderMonitorTargetListParams) (service.SupplierProviderMonitorTargetListResult, error) {
	params = normalizeSupplierProviderMonitorTargetListParams(params)
	where := []string{"TRUE"}
	args := make([]any, 0, 3)
	if params.ProviderID > 0 {
		args = append(args, params.ProviderID)
		where = append(where, fmt.Sprintf("t.provider_id = $%d", len(args)))
	}
	if params.Active != nil {
		args = append(args, *params.Active)
		where = append(where, fmt.Sprintf("t.active = $%d", len(args)))
	}
	if search := strings.TrimSpace(params.Search); search != "" {
		args = append(args, "%"+search+"%")
		where = append(where, fmt.Sprintf("(t.monitor_key ILIKE $%d OR t.monitor_name ILIKE $%d OR t.primary_model ILIKE $%d)", len(args), len(args), len(args)))
	}
	whereSQL := strings.Join(where, " AND ")

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM supplier_provider_monitor_targets t WHERE "+whereSQL, args...).Scan(&total); err != nil {
		return service.SupplierProviderMonitorTargetListResult{}, fmt.Errorf("count supplier provider monitor targets: %w", err)
	}

	queryArgs := append(append([]any{}, args...), params.PageSize, (params.Page-1)*params.PageSize)
	rows, err := r.db.QueryContext(ctx, `
SELECT t.id, t.provider_id, p.name, (p.enabled AND p.deleted_at IS NULL) AS provider_enabled,
       t.monitor_key, t.monitor_name, t.monitor_provider,
       t.primary_model, t.availability_7d, t.active, t.last_seen_at, t.inactive_at,
       CASE WHEN local_account.id IS NULL THEN 0 ELSE b.local_account_id END AS local_account_id,
       COALESCE(local_account.name, '') AS local_account_name,
       COALESCE((
         SELECT jsonb_agg(
           jsonb_build_object(
             'id', local_group.id,
             'name', local_group.name,
             'platform', COALESCE(local_group.platform, ''),
             'rate_multiplier', COALESCE(local_group.rate_multiplier, 0),
             'subscription_type', COALESCE(local_group.subscription_type, '')
           )
           ORDER BY local_group.id
         )
         FROM account_groups account_group
         JOIN groups local_group ON local_group.id = account_group.group_id AND local_group.deleted_at IS NULL
         WHERE account_group.account_id = local_account.id
       ), '[]'::jsonb) AS binding_groups
FROM supplier_provider_monitor_targets t
JOIN supplier_providers p ON p.id = t.provider_id
LEFT JOIN supplier_provider_monitor_bindings b
  ON b.provider_id = t.provider_id
 AND b.monitor_target_id = t.id
 AND b.match_status = 'active'
LEFT JOIN accounts local_account
  ON local_account.id = b.local_account_id
 AND local_account.deleted_at IS NULL
WHERE `+whereSQL+`
ORDER BY `+supplierProviderMonitorTargetOrderBy(params)+`
LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2), queryArgs...)
	if err != nil {
		return service.SupplierProviderMonitorTargetListResult{}, fmt.Errorf("query supplier provider monitor targets: %w", err)
	}
	defer rows.Close()

	items := make([]service.SupplierProviderMonitorTarget, 0)
	for rows.Next() {
		item, err := scanSupplierProviderMonitorTarget(rows)
		if err != nil {
			return service.SupplierProviderMonitorTargetListResult{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return service.SupplierProviderMonitorTargetListResult{}, fmt.Errorf("iterate supplier provider monitor targets: %w", err)
	}
	return service.SupplierProviderMonitorTargetListResult{Items: items, Total: total, Page: params.Page, PageSize: params.PageSize}, nil
}

// ListBindableLocalAccounts 为监控绑定弹窗提供候选本地账号。供应商维度靠账号名归一化匹配推导，
// 且刻意不限制上游账号/供应商是否启用，避免手动绑定时候选账号被隐藏。
func (r *supplierProviderDataRepository) ListBindableLocalAccounts(ctx context.Context, params service.SupplierBindableLocalAccountListParams) (service.SupplierBindableLocalAccountListResult, error) {
	params = normalizeSupplierBindableLocalAccountListParams(params)
	where := []string{"local_account.deleted_at IS NULL", "local_account.status = 'active'"}
	args := make([]any, 0, 3)
	if params.ProviderID > 0 {
		args = append(args, params.ProviderID)
		where = append(where, fmt.Sprintf("src.provider_ids @> ARRAY[$%d]::BIGINT[]", len(args)))
	}
	if params.Platform != "" {
		args = append(args, params.Platform)
		where = append(where, fmt.Sprintf("COALESCE(NULLIF(platform_override.platform, ''), NULLIF(local_account.platform, ''), '') = $%d", len(args)))
	}
	if params.Search != "" {
		args = append(args, "%"+params.Search+"%")
		where = append(where, fmt.Sprintf("(local_account.name ILIKE $%d OR local_account.id::text ILIKE $%d)", len(args), len(args)))
	}

	queryArgs := append(append([]any{}, args...), params.PageSize, (params.Page-1)*params.PageSize)
	query := fmt.Sprintf(`
WITH account_sources AS (
  SELECT local_account.id AS local_account_id,
         ARRAY_AGG(DISTINCT a.provider_id) AS provider_ids,
         STRING_AGG(DISTINCT p.name, ', ' ORDER BY p.name) AS provider_name
  FROM accounts local_account
  JOIN supplier_provider_accounts a ON TRUE
  JOIN supplier_providers p ON p.id = a.provider_id
  WHERE local_account.deleted_at IS NULL
    AND %s
  GROUP BY local_account.id
)
SELECT local_account.id,
       local_account.name,
       COALESCE(NULLIF(platform_override.platform, ''), NULLIF(local_account.platform, ''), '') AS platform,
       COALESCE(src.provider_name, '') AS provider_name,
       COALESCE((
         SELECT jsonb_agg(
           jsonb_build_object(
             'id', local_group.id,
             'name', local_group.name,
             'platform', COALESCE(local_group.platform, ''),
             'rate_multiplier', COALESCE(local_group.rate_multiplier, 0),
             'subscription_type', COALESCE(local_group.subscription_type, '')
           )
           ORDER BY local_group.id
         )
         FROM account_groups account_group
         JOIN groups local_group ON local_group.id = account_group.group_id AND local_group.deleted_at IS NULL
         WHERE account_group.account_id = local_account.id
       ), '[]'::jsonb) AS groups,
       COUNT(*) OVER() AS total_count
FROM accounts local_account
LEFT JOIN supplier_local_account_platform_overrides platform_override
  ON platform_override.local_account_id = local_account.id
LEFT JOIN account_sources src ON src.local_account_id = local_account.id
WHERE %s
ORDER BY LOWER(local_account.name) ASC, local_account.id ASC
LIMIT $%d OFFSET $%d`,
		supplierProviderLocalAccountMatchCondition("local_account.name", "a.name"),
		strings.Join(where, " AND "), len(args)+1, len(args)+2)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return service.SupplierBindableLocalAccountListResult{}, fmt.Errorf("query supplier bindable local accounts: %w", err)
	}
	defer rows.Close()

	items := make([]service.SupplierBindableLocalAccount, 0)
	var total int64
	for rows.Next() {
		var item service.SupplierBindableLocalAccount
		var groupsJSON []byte
		var rowTotal int64
		if err := rows.Scan(&item.ID, &item.Name, &item.Platform, &item.ProviderName, &groupsJSON, &rowTotal); err != nil {
			return service.SupplierBindableLocalAccountListResult{}, fmt.Errorf("scan supplier bindable local account: %w", err)
		}
		if err := json.Unmarshal(groupsJSON, &item.Groups); err != nil {
			return service.SupplierBindableLocalAccountListResult{}, fmt.Errorf("decode supplier bindable local account groups: %w", err)
		}
		total = rowTotal
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return service.SupplierBindableLocalAccountListResult{}, fmt.Errorf("iterate supplier bindable local accounts: %w", err)
	}
	return service.SupplierBindableLocalAccountListResult{Items: items, Total: total, Page: params.Page, PageSize: params.PageSize}, nil
}

func (r *supplierProviderDataRepository) BindMonitorTarget(ctx context.Context, monitorTargetID, localAccountID int64) error {
	if monitorTargetID <= 0 || localAccountID <= 0 {
		return service.ErrSupplierProviderMonitorBindingInvalid
	}
	result, err := r.db.ExecContext(ctx, `
WITH valid_binding AS (
  SELECT target.provider_id, target.id AS monitor_target_id, local_account.id AS local_account_id
  FROM supplier_provider_monitor_targets target
  JOIN accounts local_account ON local_account.id = $2 AND local_account.deleted_at IS NULL
  WHERE target.id = $1
)
INSERT INTO supplier_provider_monitor_bindings (
  provider_id, monitor_target_id, local_account_id, match_source, match_status, created_at, updated_at
)
SELECT provider_id, monitor_target_id, local_account_id, 'manual', 'active', NOW(), NOW()
FROM valid_binding
ON CONFLICT (provider_id, monitor_target_id) DO UPDATE SET
  local_account_id = EXCLUDED.local_account_id,
  match_source = 'manual',
  match_status = 'active',
  updated_at = NOW()`, monitorTargetID, localAccountID)
	if err != nil {
		return fmt.Errorf("bind supplier provider monitor target: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read supplier provider monitor binding result: %w", err)
	}
	if affected == 0 {
		return service.ErrSupplierProviderMonitorTargetNotFound
	}
	return nil
}

func (r *supplierProviderDataRepository) ApplyMonitorAutoMatch(ctx context.Context, monitorTargetID, localAccountID int64) error {
	if monitorTargetID <= 0 || localAccountID <= 0 {
		return service.ErrSupplierProviderMonitorBindingInvalid
	}
	result, err := r.db.ExecContext(ctx, `
WITH valid_binding AS (
  SELECT target.provider_id, target.id AS monitor_target_id, local_account.id AS local_account_id
  FROM supplier_provider_monitor_targets target
  JOIN accounts local_account ON local_account.id = $2 AND local_account.deleted_at IS NULL
  WHERE target.id = $1
)
INSERT INTO supplier_provider_monitor_bindings (
  provider_id, monitor_target_id, local_account_id, match_source, match_status, created_at, updated_at
)
SELECT provider_id, monitor_target_id, local_account_id, 'auto', 'active', NOW(), NOW()
FROM valid_binding
ON CONFLICT (provider_id, monitor_target_id) DO UPDATE SET
  local_account_id = EXCLUDED.local_account_id,
  match_source = 'auto',
  match_status = 'active',
  updated_at = NOW()`, monitorTargetID, localAccountID)
	if err != nil {
		return fmt.Errorf("apply supplier provider monitor auto match: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read supplier provider monitor auto match result: %w", err)
	}
	if affected == 0 {
		return service.ErrSupplierProviderMonitorTargetNotFound
	}
	return nil
}

func (r *supplierProviderDataRepository) UnbindMonitorTarget(ctx context.Context, monitorTargetID int64) error {
	if monitorTargetID <= 0 {
		return service.ErrSupplierProviderMonitorBindingInvalid
	}
	if _, err := r.db.ExecContext(ctx, `
UPDATE supplier_provider_monitor_bindings
SET match_status = 'inactive', updated_at = NOW()
WHERE monitor_target_id = $1
  AND match_status = 'active'`, monitorTargetID); err != nil {
		return fmt.Errorf("unbind supplier provider monitor target: %w", err)
	}
	return nil
}

// supplierAccountCostTableReady 判断 key 级成本日表是否已建。
//
// 迁移随二进制嵌入，部署没跟上时这张表可能不存在；此时账号列表要能降级返回，
// 不能因为一条附属列让整个页面 500。查询失败按「不存在」处理，同样是降级语义。
func (r *supplierProviderDataRepository) supplierAccountCostTableReady(ctx context.Context) bool {
	var ready bool
	if err := r.db.QueryRowContext(ctx,
		"SELECT to_regclass('supplier_provider_account_cost_daily') IS NOT NULL").Scan(&ready); err != nil {
		return false
	}
	return ready
}

func (r *supplierProviderDataRepository) ListAccounts(ctx context.Context, params service.SupplierProviderDataListParams) (service.SupplierProviderAccountListResult, error) {
	params = normalizeSupplierProviderDataListParams(params)
	where, args := supplierProviderAccountWhere(params)

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM supplier_provider_accounts a JOIN supplier_providers p ON p.id = a.provider_id WHERE "+where, args...).Scan(&total); err != nil {
		return service.SupplierProviderAccountListResult{}, fmt.Errorf("count supplier provider accounts: %w", err)
	}

	// 本地花费按「当天」口径统计，与上游 today_actual_cost 对齐；
	// 时间参数排在筛选条件之后、分页之前，占位符索引由 len(args) 推出。
	dayStart := supplierStatDate(time.Now())
	dayEnd := dayStart.AddDate(0, 0, 1)
	costStartArg := len(args) + 1
	costEndArg := len(args) + 2
	limitArg := len(args) + 3
	offsetArg := len(args) + 4
	queryArgs := append(append([]any{}, args...), dayStart, dayEnd, params.PageSize, (params.Page-1)*params.PageSize)

	// 日表可能还不存在（迁移未随二进制部署）：此时把成本列降级为空值，
	// 而不是让整个账号列表 500 —— 页面缺一列数据总好过整页打不开。
	// to_regclass 走 pg_class 索引，开销可以忽略。
	upstreamCostColumn := "NULL::NUMERIC AS upstream_cost_today"
	// 本地成本列必须排在 SELECT 末尾（紧接 remark 之后）：
	// Scan 的目标顺序是 …remark、local_cost、upstream_cost、subscription_real_cost，
	// 插在中间会导致列与目标错位（曾把 numeric 扫进 time.Time 直接 500）。
	localCostColumn := "CASE WHEN matched_account.id IS NULL THEN NULL ELSE COALESCE(local_cost_agg.local_cost, 0) END AS local_cost_today"
	subscriptionRealCostColumn := "CASE WHEN matched_account.id IS NULL THEN NULL ELSE COALESCE(local_cost_agg.subscription_real_cost, 0) END AS subscription_real_cost_today"
	accountCostJoin := ""
	if r.supplierAccountCostTableReady(ctx) {
		upstreamCostColumn = "acc_cost.upstream_cost AS upstream_cost_today"
		accountCostJoin = `LEFT JOIN supplier_provider_account_cost_daily acc_cost
  ON acc_cost.account_id = a.id
 AND acc_cost.stat_date = $` + fmt.Sprintf("%d", costStartArg) + `::date`
	}

	rows, err := r.db.QueryContext(ctx, `
WITH `+supplierSubscriptionCostFactorsCTE+`
SELECT a.id, a.provider_id, p.name AS provider_name, a.upstream_account_key, a.name, a.status,
       a.group_key, a.group_name,
       COALESCE((
         SELECT local_group.platform
         FROM supplier_provider_groups mapped_group
         JOIN groups local_group ON local_group.id = mapped_group.local_group_id AND local_group.deleted_at IS NULL
         WHERE mapped_group.provider_id = a.provider_id
           AND mapped_group.upstream_group_key = a.group_key
         LIMIT 1
       ), '') AS platform,
       CASE
         WHEN NULLIF(TRIM(a.group_key), '') IS NULL THEN ''
         WHEN a.active = FALSE AND LOWER(a.status) = 'deleted' THEN ''
         WHEN EXISTS (
           SELECT 1 FROM supplier_provider_groups g
           WHERE g.provider_id = a.provider_id
             AND g.upstream_group_key = a.group_key
             AND g.active = TRUE
         ) THEN 'active'
         WHEN EXISTS (
           SELECT 1 FROM supplier_provider_groups g
           WHERE g.provider_id = a.provider_id
             AND g.upstream_group_key = a.group_key
         ) THEN 'inactive'
         ELSE 'missing'
       END AS group_status,
       a.rate_multiplier, a.raw_status, a.active,
       a.last_seen_at, a.inactive_at,
       CASE
         WHEN bound_account.id IS NOT NULL THEN 'matched'
         WHEN local_match.match_count = 0 THEN 'unmatched'
         WHEN local_match.match_count = 1 THEN 'matched'
         ELSE 'conflict'
       END AS local_account_match_status,
       CASE WHEN bound_account.id IS NOT NULL THEN 1 ELSE local_match.match_count END AS local_account_match_count,
       COALESCE(a.auto_match_status, '') AS auto_match_status,
       COALESCE(a.matched_upstream_name, '') AS matched_upstream_name,
       `+supplierProviderAccountNameChangePendingSQL()+` AS name_change_pending,
       CASE
         WHEN suspected_match.orphan_count = 1 AND suspected_match.orphan_claim_count = 1
         THEN suspected_account.id
       END AS suspected_local_account_id,
       CASE
         WHEN suspected_match.orphan_count = 1 AND suspected_match.orphan_claim_count = 1
         THEN COALESCE(suspected_account.name, '')
         ELSE ''
       END AS suspected_local_account_name,
       matched_account.id AS local_account_id,
       COALESCE(matched_account.name, '') AS local_account_name,
       COALESCE(matched_account.platform, '') AS local_account_platform,
       COALESCE(matched_account.type, '') AS local_account_type,
       COALESCE(platform_override.platform, '') AS platform_override,
       COALESCE(NULLIF(platform_override.platform, ''), NULLIF(matched_account.platform, ''), COALESCE((
         SELECT local_group.platform
         FROM supplier_provider_groups mapped_group
         JOIN groups local_group ON local_group.id = mapped_group.local_group_id AND local_group.deleted_at IS NULL
         WHERE mapped_group.provider_id = a.provider_id
           AND mapped_group.upstream_group_key = a.group_key
         LIMIT 1
       ), '')) AS effective_platform,
       matched_account.priority AS local_account_priority,
       COALESCE(matched_account.status, '') AS local_account_status,
       matched_account.schedulable AS local_account_schedulable,
       COALESCE(matched_account.extra->>'last_test_status', '') AS local_account_last_test_status,
       COALESCE(matched_account.extra->>'last_tested_at', '') AS local_account_last_tested_at,
       COALESCE(matched_account.extra->>'last_test_error', '') AS local_account_last_test_error,
       CASE WHEN jsonb_typeof(matched_account.extra->'last_test_latency_ms') = 'number'
            THEN (matched_account.extra->>'last_test_latency_ms')::NUMERIC::BIGINT
            ELSE 0 END AS local_account_last_test_latency_ms,
       COALESCE(matched_account.extra->>'supplier_health_guard_last_checked_at', '') AS local_account_health_guard_last_checked_at,
       CASE WHEN jsonb_typeof(matched_account.extra->'supplier_health_guard_failure_count') = 'number'
            THEN (matched_account.extra->>'supplier_health_guard_failure_count')::NUMERIC::INT
            ELSE 0 END AS local_account_health_guard_failure_count,
       CASE WHEN jsonb_typeof(matched_account.extra->'supplier_health_guard_healthy_count') = 'number'
            THEN (matched_account.extra->>'supplier_health_guard_healthy_count')::NUMERIC::INT
            ELSE 0 END AS local_account_health_guard_healthy_count,
       COALESCE(recent_health.sample_count, 0) AS local_account_recent_health_sample_count,
       COALESCE(recent_health.success_count, 0) AS local_account_recent_health_success_count,
       COALESCE(recent_health.avg_latency_ms, 0) AS local_account_recent_health_avg_latency_ms,
       COALESCE((
         SELECT jsonb_agg(
           jsonb_build_object(
             'id', local_group.id,
             'name', local_group.name,
             'platform', local_group.platform,
             'rate_multiplier', local_group.rate_multiplier,
             'subscription_type', local_group.subscription_type
           )
           ORDER BY LOWER(local_group.name), local_group.id
         )
         FROM account_groups account_group
         JOIN groups local_group
           ON local_group.id = account_group.group_id
          AND local_group.deleted_at IS NULL
         WHERE account_group.account_id = matched_account.id
       ), '[]'::jsonb) AS binding_groups,
       COALESCE(runtime.current_balance, 0) AS supplier_current_balance,
       COALESCE(runtime.today_cost, 0) AS supplier_today_cost,
       runtime.estimated_days AS supplier_estimated_days,
       inactive_group_record.id AS group_record_id,
       COALESCE(
         inactive_group_record.id IS NOT NULL
         AND inactive_group_record.rate_guard_selected = FALSE,
         FALSE
       ) AS group_record_delete_eligible,
       a.remark,
       COALESCE(matched_account.notes, '') AS local_account_notes,
       `+localCostColumn+`,
       `+upstreamCostColumn+`,
       `+subscriptionRealCostColumn+`
FROM supplier_provider_accounts a
JOIN supplier_providers p ON p.id = a.provider_id
LEFT JOIN supplier_provider_runtime_stats runtime ON runtime.provider_id = p.id
LEFT JOIN LATERAL (
  SELECT g.id, g.provider_id, g.upstream_group_key, g.local_group_id, g.rate_guard_selected
  FROM supplier_provider_groups g
  WHERE g.provider_id = a.provider_id
    AND g.upstream_group_key = a.group_key
    AND g.active = FALSE
  ORDER BY g.id DESC
  LIMIT 1
) inactive_group_record ON TRUE
LEFT JOIN LATERAL (
  SELECT COUNT(*) AS match_count,
         MIN(local_account.id) AS local_account_id
  FROM accounts local_account
  WHERE local_account.deleted_at IS NULL
    AND `+supplierProviderLocalAccountMatchCondition("local_account.name", "a.name")+`
) local_match ON TRUE
`+supplierProviderAccountBoundAccountJoinSQL()+`
`+supplierProviderSuspectedLocalAccountMatchSQL()+`
LEFT JOIN accounts matched_account
  ON matched_account.id = COALESCE(bound_account.id, CASE WHEN local_match.match_count = 1 THEN local_match.local_account_id END)
-- 本地花费按「当天」一次性聚合再 JOIN，不能写成 correlated 子查询：
-- usage_logs 是按 created_at 分区的表，逐行子查询会让每行都扫一遍所有分区，
-- page_size=200 时等于上千次分区扫描，列表直接超时。
-- 这里把时间条件下推到子查询里，分区裁剪照样生效，整体只扫一次。
LEFT JOIN (
  SELECT ul.account_id,
         SUM(`+supplierLocalCostSQL("ul")+`) AS local_cost,
         SUM(`+supplierSubscriptionRealCostSQL("ul")+`) AS subscription_real_cost
  FROM usage_logs ul
  LEFT JOIN supplier_subscription_cost_factors scf ON scf.subscription_id = ul.subscription_id
  WHERE ul.created_at >= $`+fmt.Sprintf("%d", costStartArg)+` AND ul.created_at < $`+fmt.Sprintf("%d", costEndArg)+`
  GROUP BY ul.account_id
) local_cost_agg ON local_cost_agg.account_id = matched_account.id
-- 上游成本读日表而不是实时请求上游：与预警判定共用同一份快照，
-- 否则页面显示「没超」而预警已经报出去，两边对不上。stat_date 复用当天起点参数。
`+accountCostJoin+`
LEFT JOIN supplier_local_account_platform_overrides platform_override
  ON platform_override.local_account_id = matched_account.id
LEFT JOIN LATERAL (
  SELECT COUNT(*) AS sample_count,
         COUNT(*) FILTER (WHERE h.status <> 'failed') AS success_count,
         COALESCE(ROUND(AVG(h.latency_ms) FILTER (WHERE h.status <> 'failed' AND h.latency_ms > 0)), 0)::BIGINT AS avg_latency_ms
  FROM supplier_account_health_history h
  WHERE h.local_account_id = matched_account.id
    AND h.checked_at >= NOW() - INTERVAL '1 hour'
) recent_health ON matched_account.id IS NOT NULL
WHERE `+where+fmt.Sprintf(" ORDER BY %s LIMIT $%d OFFSET $%d", supplierProviderAccountOrderBy(params), limitArg, offsetArg), queryArgs...)
	if err != nil {
		return service.SupplierProviderAccountListResult{}, fmt.Errorf("query supplier provider accounts: %w", err)
	}
	defer rows.Close()

	items := make([]service.SupplierProviderAccount, 0)
	for rows.Next() {
		item, err := scanSupplierProviderAccount(rows)
		if err != nil {
			return service.SupplierProviderAccountListResult{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return service.SupplierProviderAccountListResult{}, fmt.Errorf("iterate supplier provider accounts: %w", err)
	}
	return service.SupplierProviderAccountListResult{Items: items, Total: total, Page: params.Page, PageSize: params.PageSize}, nil
}

func (r *supplierProviderDataRepository) ListGroups(ctx context.Context, params service.SupplierProviderDataListParams) (service.SupplierProviderGroupListResult, error) {
	params = normalizeSupplierProviderDataListParams(params)
	summaryParams := params
	summaryParams.Active = nil
	summaryWhere, summaryArgs := supplierProviderGroupBaseWhere(summaryParams)
	where, args := supplierProviderGroupListWhere(params)

	summaryScope := "TRUE"
	if params.Active != nil {
		if *params.Active {
			summaryScope = "active = TRUE"
		} else {
			summaryScope = "active = FALSE"
		}
	}

	var summary service.SupplierProviderGroupSummary
	if err := r.db.QueryRowContext(ctx, `
SELECT COUNT(*) FILTER (WHERE `+summaryScope+`) AS group_count,
       COALESCE(SUM(account_count) FILTER (WHERE `+summaryScope+`), 0) AS account_count,
       COUNT(*) FILTER (WHERE `+summaryScope+` AND local_group_id IS NOT NULL) AS linked_group_count,
       COUNT(*) FILTER (WHERE `+summaryScope+` AND local_group_id IS NULL) AS unlinked_group_count,
       COUNT(*) FILTER (
         WHERE `+summaryScope+`
           AND local_group_id IS NOT NULL
           AND local_group_status = 'active'
           AND local_rate_multiplier < upstream_rate_multiplier
       ) AS rate_risk_count,
       COUNT(*) FILTER (WHERE active = TRUE) AS active_group_count,
       COUNT(*) FILTER (WHERE active = FALSE) AS removed_group_count,
       COUNT(*) FILTER (WHERE active = TRUE AND account_count > 0) AS created_key_group_count,
       COUNT(*) FILTER (WHERE active = TRUE AND attention_required) AS attention_group_count
FROM (
  SELECT g.id, g.active, g.local_group_id,
         g.rate_multiplier AS upstream_rate_multiplier,
         lg.rate_multiplier AS local_rate_multiplier,
         COALESCE(lg.status, '') AS local_group_status,
         COUNT(a.id) FILTER (WHERE a.active = TRUE) AS account_count,
         (
           g.name_change_pending
           OR g.auto_match_status = 'ambiguous'
           OR (
             g.local_group_id IS NOT NULL
             AND COALESCE(lg.status, '') <> 'inactive'
             AND g.rate_multiplier > 0
             AND lg.rate_multiplier > 0
             AND lg.rate_multiplier < g.rate_multiplier - 0.000000001
           )
         ) AS attention_required
  FROM supplier_provider_groups g
  JOIN supplier_providers p ON p.id = g.provider_id
  LEFT JOIN groups lg ON lg.id = g.local_group_id
  LEFT JOIN monitor_group_platform_overrides group_platform_override ON group_platform_override.group_id = lg.id
  LEFT JOIN LATERAL (
    SELECT r.status
    FROM supplier_provider_sync_runs r
    WHERE r.provider_id = g.provider_id
      AND r.sync_scope IN ('accounts', 'all')
    ORDER BY r.started_at DESC, r.id DESC
    LIMIT 1
  ) account_sync ON TRUE
  LEFT JOIN supplier_provider_accounts a ON a.provider_id = g.provider_id AND a.group_key = g.upstream_group_key
  WHERE `+summaryWhere+`
  GROUP BY g.id, lg.id, group_platform_override.actual_platform, account_sync.status
) matched_groups`, summaryArgs...).Scan(
		&summary.GroupCount,
		&summary.AccountCount,
		&summary.LinkedGroupCount,
		&summary.UnlinkedGroupCount,
		&summary.RateRiskCount,
		&summary.ActiveGroupCount,
		&summary.RemovedGroupCount,
		&summary.CreatedKeyGroupCount,
		&summary.AttentionGroupCount,
	); err != nil {
		return service.SupplierProviderGroupListResult{}, fmt.Errorf("summarize supplier provider groups: %w", err)
	}

	total := summary.GroupCount
	if supplierProviderGroupHasListFilters(params) {
		if err := r.db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM supplier_provider_groups g
JOIN supplier_providers p ON p.id = g.provider_id
LEFT JOIN groups lg ON lg.id = g.local_group_id
LEFT JOIN monitor_group_platform_overrides group_platform_override ON group_platform_override.group_id = lg.id
WHERE `+where, args...).Scan(&total); err != nil {
			return service.SupplierProviderGroupListResult{}, fmt.Errorf("count filtered supplier provider groups: %w", err)
		}
	}

	queryArgs := append(append([]any{}, args...), params.PageSize, (params.Page-1)*params.PageSize)
	rows, err := r.db.QueryContext(ctx, `
SELECT g.id, g.provider_id, p.name AS provider_name, g.upstream_group_key, g.name,
       COALESCE(g.platform, '') AS upstream_platform,
       g.rate_multiplier, g.raw_status, g.active,
       lg.id AS local_group_id, COALESCE(lg.name, '') AS local_group_name,
       COALESCE(lg.platform, '') AS local_group_platform,
       COALESCE(group_platform_override.actual_platform, '') AS platform_override,
       `+supplierProviderGroupEffectivePlatformExpr+` AS effective_platform,
       lg.rate_multiplier AS local_rate_multiplier,
       COALESCE(lg.status, '') AS local_group_status,
       g.auto_match_ignored, g.auto_match_status,
       COALESCE(g.matched_upstream_name, '') AS matched_upstream_name,
       g.name_change_pending,
	   g.rate_guard_selected, g.rate_guard_enabled, g.rate_guard_selection_mode,
	   g.rate_guard_last_snapshot_at, g.rate_guard_last_checked_at,
	   COALESCE(s.group_sync_status, 'never') AS group_sync_status,
	   s.last_group_sync_at,
	   COALESCE(guard_state.active_mapping_count, 0) AS local_group_active_mapping_count,
	   guard_state.rate_guard_group_id AS local_group_rate_guard_group_id,
	   COALESCE(guardian_group.name, '') AS local_group_rate_guard_group_name,
	   COALESCE(guardian_provider.name, '') AS local_group_rate_guard_provider_name,
       COALESCE(COUNT(a.id) FILTER (WHERE a.active = TRUE), 0) AS account_count,
       g.last_seen_at, g.inactive_at,
       COALESCE(account_sync.status, 'never') AS key_sync_status,
       CASE
         WHEN local_account_match.match_count = 0 THEN 'unmatched'
         WHEN local_account_match.match_count = 1 THEN 'matched'
         ELSE 'conflict'
       END AS local_account_match_status,
       local_account_match.match_count AS local_account_match_count,
       group_local_account.id AS local_account_id,
       COALESCE(group_local_account.name, '') AS local_account_name,
       COALESCE(group_local_account.status, '') AS local_account_status
FROM supplier_provider_groups g
JOIN supplier_providers p ON p.id = g.provider_id
LEFT JOIN groups lg ON lg.id = g.local_group_id
LEFT JOIN monitor_group_platform_overrides group_platform_override ON group_platform_override.group_id = lg.id
LEFT JOIN supplier_provider_runtime_stats s ON s.provider_id = g.provider_id
LEFT JOIN LATERAL (
  SELECT r.status
  FROM supplier_provider_sync_runs r
  WHERE r.provider_id = g.provider_id
    AND r.sync_scope IN ('accounts', 'all')
  ORDER BY r.started_at DESC, r.id DESC
  LIMIT 1
) account_sync ON TRUE
LEFT JOIN LATERAL (
  SELECT COUNT(*) AS match_count,
         MIN(local_account.id) AS local_account_id
  FROM accounts local_account
  WHERE local_account.deleted_at IS NULL
    AND `+supplierProviderGroupLocalAccountMatchCondition("local_account.name")+`
) local_account_match ON TRUE
LEFT JOIN accounts group_local_account
  ON group_local_account.id = CASE WHEN local_account_match.match_count = 1 THEN local_account_match.local_account_id END
LEFT JOIN (
  SELECT local_group_id,
         COUNT(*) FILTER (WHERE active = TRUE) AS active_mapping_count,
         MAX(id) FILTER (WHERE rate_guard_selected = TRUE) AS rate_guard_group_id
  FROM supplier_provider_groups
  WHERE local_group_id IS NOT NULL
  GROUP BY local_group_id
) guard_state ON guard_state.local_group_id = g.local_group_id
LEFT JOIN supplier_provider_groups guardian_group ON guardian_group.id = guard_state.rate_guard_group_id
LEFT JOIN supplier_providers guardian_provider ON guardian_provider.id = guardian_group.provider_id
LEFT JOIN supplier_provider_accounts a ON a.provider_id = g.provider_id AND a.group_key = g.upstream_group_key
WHERE `+where+fmt.Sprintf(" GROUP BY g.id, p.name, lg.id, group_platform_override.actual_platform, s.group_sync_status, s.last_group_sync_at, account_sync.status, local_account_match.match_count, group_local_account.id, guard_state.active_mapping_count, guard_state.rate_guard_group_id, guardian_group.id, guardian_provider.id ORDER BY %s LIMIT $%d OFFSET $%d", supplierProviderGroupOrderBy(params), len(args)+1, len(args)+2), queryArgs...)
	if err != nil {
		return service.SupplierProviderGroupListResult{}, fmt.Errorf("query supplier provider groups: %w", err)
	}
	defer rows.Close()

	items := make([]service.SupplierProviderGroup, 0)
	for rows.Next() {
		item, err := scanSupplierProviderGroup(rows)
		if err != nil {
			return service.SupplierProviderGroupListResult{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return service.SupplierProviderGroupListResult{}, fmt.Errorf("iterate supplier provider groups: %w", err)
	}
	return service.SupplierProviderGroupListResult{
		Items:    items,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
		Summary:  summary,
	}, nil
}

func (r *supplierProviderDataRepository) ListGroupHealthTrends(ctx context.Context, params service.SupplierProviderGroupHealthTrendParams) ([]service.SupplierProviderGroupHealthTrend, error) {
	return r.listHealthTrends(ctx, params)
}

func (r *supplierProviderDataRepository) ListLocalGroupHealthTrends(ctx context.Context, params service.SupplierProviderGroupHealthTrendParams) ([]service.SupplierProviderGroupHealthTrend, error) {
	// 历史口径已定死：直接读「分组健康时刻表」里写入当时定格的结论，不再按当前调度状态
	// 或当前分组关系回算（详见 255 迁移与 supplier_group_health_timeline_repo.go）。
	trends, err := ListLocalGroupHealthTimelineTrends(ctx, r.db, params)
	if err != nil {
		return nil, err
	}
	snapshots, err := listLatestGroupMonitorSnapshots(ctx, r.db, params.GroupIDs)
	if err != nil {
		return nil, err
	}
	return service.ApplyLatestGroupMonitorSnapshots(trends, snapshots), nil
}

func (r *supplierProviderDataRepository) listHealthTrends(ctx context.Context, params service.SupplierProviderGroupHealthTrendParams) ([]service.SupplierProviderGroupHealthTrend, error) {
	if params.Period <= 0 {
		params.Period = 90 * time.Minute
	}
	if params.BucketCount <= 0 {
		params.BucketCount = 18
	}
	if params.Now.IsZero() {
		params.Now = time.Now().UTC()
	} else {
		params.Now = params.Now.UTC()
	}

	groupIDs := make([]int64, 0, len(params.GroupIDs))
	seen := make(map[int64]struct{}, len(params.GroupIDs))
	for _, groupID := range params.GroupIDs {
		if groupID <= 0 {
			continue
		}
		if _, exists := seen[groupID]; exists {
			continue
		}
		seen[groupID] = struct{}{}
		groupIDs = append(groupIDs, groupID)
	}
	if len(groupIDs) == 0 {
		return []service.SupplierProviderGroupHealthTrend{}, nil
	}

	groupColumn := "g.id"
	accountIDColumn := "(source->>'supplier_provider_account_id')::bigint"
	groupJoinSQL := `
JOIN supplier_provider_groups g
  ON g.provider_id = account.provider_id
 AND g.upstream_group_key = account.group_key
`
	whereSQL := fmt.Sprintf(`
WHERE run.task_code = $1
  AND run.finished_at IS NOT NULL
  AND run.finished_at <= $2
  AND %s IS NOT NULL
  AND %s = ANY($3)
`, groupColumn, groupColumn)
	args := []any{
		service.SupplierAutomationTaskAccountHealthGuard,
		params.Now,
		pq.Array(groupIDs),
	}
	if !params.AllHistory {
		whereSQL = fmt.Sprintf(`
WHERE run.task_code = $1
  AND run.finished_at IS NOT NULL
  AND run.finished_at >= $2
  AND run.finished_at <= $3
  AND %s IS NOT NULL
  AND %s = ANY($4)
`, groupColumn, groupColumn)
		args = []any{
			service.SupplierAutomationTaskAccountHealthGuard,
			params.Now.Add(-params.Period),
			params.Now,
			pq.Array(groupIDs),
		}
	}
	query := fmt.Sprintf(`
SELECT %s AS group_id,
       %s AS account_id,
       COALESCE(item->>'status', '') AS status,
       COALESCE((item->>'latency_ms')::bigint, 0) AS latency_ms,
       run.finished_at,
       'supplier_account_health_guard' AS source
FROM supplier_automation_runs run
CROSS JOIN LATERAL jsonb_array_elements(
  CASE
    WHEN jsonb_typeof(run.result_detail->'account_health_guard'->'items') = 'array'
    THEN run.result_detail->'account_health_guard'->'items'
    ELSE '[]'::jsonb
  END
) AS item
CROSS JOIN LATERAL jsonb_array_elements(
  CASE
    WHEN jsonb_typeof(item->'sources') = 'array'
    THEN item->'sources'
    ELSE '[]'::jsonb
  END
) AS source
JOIN supplier_provider_accounts account
  ON account.id = (source->>'supplier_provider_account_id')::bigint
 AND account.active = TRUE
%s

%s`, groupColumn, accountIDColumn, groupJoinSQL, whereSQL)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query supplier provider group health trends: %w", err)
	}
	defer rows.Close()

	samples := make([]service.SupplierProviderGroupHealthSample, 0)
	for rows.Next() {
		var sample service.SupplierProviderGroupHealthSample
		if err := rows.Scan(&sample.GroupID, &sample.AccountID, &sample.Status, &sample.Latency, &sample.FinishedAt, &sample.Source); err != nil {
			return nil, fmt.Errorf("scan supplier provider group health trend: %w", err)
		}
		samples = append(samples, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate supplier provider group health trends: %w", err)
	}

	trendIndex := service.BuildSupplierProviderGroupHealthTrends(samples, params)
	trends := make([]service.SupplierProviderGroupHealthTrend, 0, len(trendIndex))
	for _, groupID := range groupIDs {
		if trend, ok := trendIndex[groupID]; ok {
			trends = append(trends, trend)
		}
	}
	return trends, nil
}
func (r *supplierProviderDataRepository) UpdateGroupMapping(ctx context.Context, groupID int64, localGroupID *int64) error {
	if localGroupID != nil {
		var exists bool
		if err := r.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM groups WHERE id = $1 AND status = 'active')", *localGroupID).Scan(&exists); err != nil {
			return fmt.Errorf("check supplier local group: %w", err)
		}
		if !exists {
			return service.ErrSupplierLocalGroupNotFound
		}
	}

	result, err := r.db.ExecContext(ctx, "UPDATE supplier_provider_groups SET local_group_id = $2::bigint, auto_match_status = CASE WHEN $2::bigint IS NULL THEN 'unmatched' ELSE 'manual' END, auto_match_ignored = CASE WHEN $2::bigint IS NULL THEN TRUE ELSE auto_match_ignored END, matched_upstream_name = CASE WHEN $2::bigint IS NULL THEN NULL ELSE name END, name_change_pending = FALSE, rate_guard_selected = CASE WHEN local_group_id IS DISTINCT FROM $2::bigint THEN FALSE ELSE rate_guard_selected END, rate_guard_selection_mode = CASE WHEN local_group_id IS DISTINCT FROM $2::bigint THEN '' ELSE rate_guard_selection_mode END, updated_at = NOW() WHERE id = $1", groupID, localGroupID)
	if err != nil {
		return fmt.Errorf("update supplier provider group mapping: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read supplier provider group mapping result: %w", err)
	}
	if affected == 0 {
		return service.ErrSupplierProviderGroupNotFound
	}
	return nil
}

func (r *supplierProviderDataRepository) DeleteGroup(ctx context.Context, groupID int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin supplier provider group delete: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var providerID int64
	var upstreamGroupKey string
	err = tx.QueryRowContext(ctx, `
DELETE FROM supplier_provider_groups g
WHERE g.id = $1
RETURNING g.provider_id, g.upstream_group_key`, groupID).Scan(&providerID, &upstreamGroupKey)
	if err == sql.ErrNoRows {
		return service.ErrSupplierProviderGroupDeleteConflict
	}
	if err != nil {
		return fmt.Errorf("delete supplier provider group record: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
UPDATE supplier_provider_accounts AS a
SET group_key = '', group_name = '', updated_at = NOW()
WHERE a.provider_id = $1
  AND a.group_key = $2`, providerID, upstreamGroupKey); err != nil {
		return fmt.Errorf("clear supplier account group reference: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit supplier provider group delete: %w", err)
	}
	return nil
}

func (r *supplierProviderDataRepository) DeleteAccount(ctx context.Context, accountID int64) error {
	result, err := r.db.ExecContext(ctx, `
DELETE FROM supplier_provider_accounts a
WHERE a.id = $1`, accountID)
	if err != nil {
		return fmt.Errorf("delete supplier provider account record: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read supplier provider account delete result: %w", err)
	}
	if affected == 0 {
		return service.ErrSupplierProviderAccountDeleteConflict
	}
	return nil
}

// UpdateAccountRemark 覆写某个上游账号行的备注（人工维护，不参与上游同步覆盖）。
func (r *supplierProviderDataRepository) UpdateAccountRemark(ctx context.Context, accountID int64, remark string) error {
	result, err := r.db.ExecContext(ctx, `
UPDATE supplier_provider_accounts
SET remark = $2
WHERE id = $1`, accountID, remark)
	if err != nil {
		return fmt.Errorf("update supplier provider account remark: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read supplier provider account remark update result: %w", err)
	}
	if affected == 0 {
		return service.ErrSupplierProviderAccountNotFound
	}
	return nil
}

// GetSupplierProviderAccount 按上游账号行 ID 读取单条记录，供备注同步与一键创建本地账号使用。
func (r *supplierProviderDataRepository) GetSupplierProviderAccount(ctx context.Context, accountID int64) (service.SupplierProviderAccount, error) {
	var item service.SupplierProviderAccount
	var localAccountID sql.NullInt64
	err := r.db.QueryRowContext(ctx, `
SELECT a.id, a.provider_id, p.name, a.upstream_account_key, a.name, a.status,
       a.group_key, a.group_name,
       COALESCE(NULLIF(platform_override.platform, ''), NULLIF(matched_account.platform, ''), COALESCE((
         SELECT local_group.platform
         FROM supplier_provider_groups mapped_group
         JOIN groups local_group ON local_group.id = mapped_group.local_group_id AND local_group.deleted_at IS NULL
         WHERE mapped_group.provider_id = a.provider_id
           AND mapped_group.upstream_group_key = a.group_key
         LIMIT 1
       ), '')) AS effective_platform,
       matched_account.id,
       COALESCE(a.remark, '')
FROM supplier_provider_accounts a
JOIN supplier_providers p ON p.id = a.provider_id
LEFT JOIN accounts matched_account
  ON matched_account.id = a.local_account_id AND matched_account.deleted_at IS NULL
LEFT JOIN supplier_local_account_platform_overrides platform_override
  ON platform_override.local_account_id = matched_account.id
WHERE a.id = $1`, accountID).Scan(
		&item.ID, &item.ProviderID, &item.ProviderName, &item.UpstreamKey, &item.Name, &item.Status,
		&item.GroupKey, &item.GroupName, &item.EffectivePlatform, &localAccountID, &item.Remark,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return service.SupplierProviderAccount{}, service.ErrSupplierProviderAccountNotFound
	}
	if err != nil {
		return service.SupplierProviderAccount{}, fmt.Errorf("get supplier provider account: %w", err)
	}
	item.LocalAccountName = ""
	if localAccountID.Valid {
		value := localAccountID.Int64
		item.LocalAccountID = &value
	}
	return item, nil
}

// GetGroupMappingByUpstreamKey 读取某个上游分组在当前供应商下映射到的本地分组。
func (r *supplierProviderDataRepository) GetGroupMappingByUpstreamKey(ctx context.Context, providerID int64, upstreamGroupKey string) (*service.SupplierProviderGroup, error) {
	var item service.SupplierProviderGroup
	var localGroupID sql.NullInt64
	err := r.db.QueryRowContext(ctx, `
SELECT g.id, g.provider_id, p.name, g.upstream_group_key, g.name,
       g.rate_multiplier, g.raw_status, g.active, g.local_group_id,
       COALESCE(local_group.name, ''), COALESCE(local_group.platform, ''),
       COALESCE(g.platform, ''),
       COALESCE(NULLIF(group_platform_override.actual_platform, ''), NULLIF(g.platform, ''), NULLIF(local_group.platform, ''))
FROM supplier_provider_groups g
JOIN supplier_providers p ON p.id = g.provider_id
LEFT JOIN groups local_group ON local_group.id = g.local_group_id AND local_group.deleted_at IS NULL
LEFT JOIN monitor_group_platform_overrides group_platform_override ON group_platform_override.group_id = local_group.id
WHERE g.provider_id = $1 AND g.upstream_group_key = $2
ORDER BY g.active DESC, g.id ASC
LIMIT 1`, providerID, upstreamGroupKey).Scan(
		&item.ID, &item.ProviderID, &item.ProviderName, &item.UpstreamKey, &item.Name,
		&item.RateMultiplier, &item.RawStatus, &item.Active, &localGroupID,
		&item.LocalGroupName, &item.LocalGroupPlatform, &item.UpstreamPlatform,
		&item.EffectivePlatform,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get supplier group mapping by upstream key: %w", err)
	}
	if localGroupID.Valid {
		value := localGroupID.Int64
		item.LocalGroupID = &value
	}
	return &item, nil
}

// GetProviderCommonEffectivePlatform 统计该供应商已匹配本地账号的有效业务平台，
// 取出现次数最多的平台，用作一键创建本地账号时的平台推导兜底。
func (r *supplierProviderDataRepository) GetProviderCommonEffectivePlatform(ctx context.Context, providerID int64) (string, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT COALESCE(NULLIF(platform_override.platform, ''), NULLIF(local_account.platform, ''), '')
FROM supplier_provider_accounts a
JOIN accounts local_account
  ON local_account.id = a.local_account_id AND local_account.deleted_at IS NULL
LEFT JOIN supplier_local_account_platform_overrides platform_override
  ON platform_override.local_account_id = local_account.id
WHERE a.provider_id = $1`, providerID)
	if err != nil {
		return "", fmt.Errorf("query supplier provider effective platforms: %w", err)
	}
	defer rows.Close()

	counts := make(map[string]int)
	order := make([]string, 0, 4)
	for rows.Next() {
		var platform string
		if err := rows.Scan(&platform); err != nil {
			return "", fmt.Errorf("scan supplier provider effective platform: %w", err)
		}
		platform = strings.ToLower(strings.TrimSpace(platform))
		if platform == "" {
			continue
		}
		if _, seen := counts[platform]; !seen {
			order = append(order, platform)
		}
		counts[platform]++
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("iterate supplier provider effective platforms: %w", err)
	}
	best, bestCount := "", 0
	for _, platform := range order {
		if counts[platform] > bestCount {
			best, bestCount = platform, counts[platform]
		}
	}
	return best, nil
}

// ReconcileAccountLocalMappings 在同步写入上游账号之后，把「上游账号 → 本地账号」的绑定落到
// supplier_provider_accounts.local_account_id 上。
//
// 为什么必须持久化：supplierProviderLocalAccountMatchCondition 的 6 个候选全部由上游「当前名」派生，
// 上游一改密钥名，本地旧名就对不上 —— 列表变成未匹配、本地账号列空白，而且没有任何入口能改回去
// （快捷改名挂在 canManageLocalAccount 下）。上游账号的 upstream_account_key（上游密钥 id）改名不变，
// 所以把「首次匹配到的本地账号」记下来，之后改名就不再断链。分组侧早已这么做
// （supplier_provider_groups.local_group_id，见 migrations/182、183），这里补齐账号侧。
//
// 两步都在同一个 provider 范围内做：
//  1. 解绑：绑定的本地账号已被软删时清空绑定，让它重新参与匹配；
//  2. 绑定：尚未绑定的活跃上游账号，按名字**唯一**命中本地账号时写入绑定，并记下当时的上游名
//     （matched_upstream_name，即「历史匹配」的依据）。
//
// ⚠️ 只写 local_account_id IS NULL 的行，已绑定的行一律不动 —— 否则每次同步都会把绑定重置成
// 「按当前名重算」，改名照样断链。名字匹配只在首次绑定时用一次。
func (r *supplierProviderDataRepository) ReconcileAccountLocalMappings(ctx context.Context, providerID int64) (service.SupplierAccountAutoMatchResult, error) {
	result := service.SupplierAccountAutoMatchResult{ProviderID: providerID}
	if providerID <= 0 {
		return result, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return result, fmt.Errorf("begin supplier account mapping reconcile: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	unbound, err := tx.ExecContext(ctx, `
UPDATE supplier_provider_accounts a
SET local_account_id = NULL,
    auto_match_status = 'unmatched',
    matched_upstream_name = NULL,
    updated_at = NOW()
WHERE a.provider_id = $1
  AND a.local_account_id IS NOT NULL
  AND NOT EXISTS (
    SELECT 1 FROM accounts local_account
    WHERE local_account.id = a.local_account_id
      AND local_account.deleted_at IS NULL
  )`, providerID)
	if err != nil {
		return result, fmt.Errorf("unbind stale supplier account mappings: %w", err)
	}
	if affected, err := unbound.RowsAffected(); err == nil {
		result.Unbound = int(affected)
	}

	bound, err := tx.ExecContext(ctx, `
UPDATE supplier_provider_accounts a
SET local_account_id = candidate.local_account_id,
    auto_match_status = 'auto_matched',
    matched_upstream_name = a.name,
    updated_at = NOW()
FROM (
  SELECT a2.id AS account_id, matched.local_account_id
  FROM supplier_provider_accounts a2
  JOIN supplier_providers p ON p.id = a2.provider_id
  LEFT JOIN LATERAL (
    SELECT COUNT(*) AS match_count,
           MIN(local_account.id) AS local_account_id
    FROM accounts local_account
    WHERE local_account.deleted_at IS NULL
      AND `+supplierProviderLocalAccountMatchCondition("local_account.name", "a2.name")+`
  ) matched ON TRUE
  WHERE a2.provider_id = $1
    AND a2.active = TRUE
    AND a2.local_account_id IS NULL
    AND matched.match_count = 1
) candidate
WHERE a.id = candidate.account_id`, providerID)
	if err != nil {
		return result, fmt.Errorf("bind supplier account mappings: %w", err)
	}
	if affected, err := bound.RowsAffected(); err == nil {
		result.AutoMatched = int(affected)
	}

	if err := tx.Commit(); err != nil {
		return result, fmt.Errorf("commit supplier account mapping reconcile: %w", err)
	}
	return result, nil
}

// SetAccountLocalMapping 手动指定/清除某个上游账号绑定的本地账号（列表页的「手动关联」）。
// 与 UpdateGroupMapping 同构：传 NULL 时退回未匹配并清掉历史名，传具体账号时标记为人工指定。
func (r *supplierProviderDataRepository) SetAccountLocalMapping(ctx context.Context, accountID int64, localAccountID *int64) error {
	if localAccountID != nil {
		var exists bool
		if err := r.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM accounts WHERE id = $1 AND deleted_at IS NULL)", *localAccountID).Scan(&exists); err != nil {
			return fmt.Errorf("check supplier local account: %w", err)
		}
		if !exists {
			return service.ErrSupplierLocalAccountNotFound
		}
	}

	result, err := r.db.ExecContext(ctx, `
UPDATE supplier_provider_accounts
SET local_account_id = $2::bigint,
    auto_match_status = CASE WHEN $2::bigint IS NULL THEN 'unmatched' ELSE 'manual' END,
    matched_upstream_name = CASE WHEN $2::bigint IS NULL THEN NULL ELSE name END,
    updated_at = NOW()
WHERE id = $1`, accountID, localAccountID)
	if err != nil {
		return fmt.Errorf("update supplier account local mapping: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read supplier account local mapping result: %w", err)
	}
	if affected == 0 {
		return service.ErrSupplierProviderAccountNotFound
	}
	return nil
}

func (r *supplierProviderDataRepository) ListGroupsForAutoMatch(ctx context.Context, providerID int64) ([]service.SupplierProviderGroup, error) {
	query := `
SELECT g.id, g.provider_id, p.name AS provider_name, g.upstream_group_key, g.name,
       g.rate_multiplier, g.raw_status, g.active, g.local_group_id,
       g.auto_match_ignored, g.auto_match_status,
       COALESCE(g.matched_upstream_name, '') AS matched_upstream_name,
       g.name_change_pending, g.last_seen_at, g.inactive_at
FROM supplier_provider_groups g
JOIN supplier_providers p ON p.id = g.provider_id
WHERE (g.active = TRUE OR g.rate_guard_selected = TRUE)`
	args := make([]any, 0, 1)
	if providerID > 0 {
		query += " AND g.provider_id = $1"
		args = append(args, providerID)
	}
	query += " ORDER BY g.provider_id ASC, g.id ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query supplier groups for auto match: %w", err)
	}
	defer rows.Close()

	groups := make([]service.SupplierProviderGroup, 0)
	for rows.Next() {
		group, err := scanSupplierProviderGroupAutoMatch(rows)
		if err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate supplier groups for auto match: %w", err)
	}
	return groups, nil
}

func (r *supplierProviderDataRepository) GetGroupForAutoMatch(ctx context.Context, groupID int64) (service.SupplierProviderGroup, error) {
	row := r.db.QueryRowContext(ctx, `
SELECT g.id, g.provider_id, p.name AS provider_name, g.upstream_group_key, g.name,
       g.rate_multiplier, g.raw_status, g.active, g.local_group_id,
       g.auto_match_ignored, g.auto_match_status,
       COALESCE(g.matched_upstream_name, '') AS matched_upstream_name,
       g.name_change_pending, g.last_seen_at, g.inactive_at
FROM supplier_provider_groups g
JOIN supplier_providers p ON p.id = g.provider_id
WHERE g.id = $1`, groupID)
	group, err := scanSupplierProviderGroupAutoMatch(row)
	if err == sql.ErrNoRows {
		return service.SupplierProviderGroup{}, service.ErrSupplierProviderGroupNotFound
	}
	if err != nil {
		return service.SupplierProviderGroup{}, err
	}
	return group, nil
}

func (r *supplierProviderDataRepository) ApplyAutoMatch(ctx context.Context, groupID, localGroupID int64, matchedUpstreamName string) (bool, error) {
	result, err := r.db.ExecContext(ctx, "UPDATE supplier_provider_groups SET local_group_id = $2, auto_match_status = 'auto_matched', matched_upstream_name = $3, name_change_pending = FALSE, updated_at = NOW() WHERE id = $1 AND active = TRUE AND local_group_id IS NULL AND auto_match_ignored = FALSE", groupID, localGroupID, matchedUpstreamName)
	if err != nil {
		return false, fmt.Errorf("apply supplier group auto match: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("read supplier group auto match result: %w", err)
	}
	return affected > 0, nil
}

func (r *supplierProviderDataRepository) UpdateAutoMatchState(ctx context.Context, groupID int64, status string, nameChangePending bool) error {
	result, err := r.db.ExecContext(ctx, "UPDATE supplier_provider_groups SET auto_match_status = $2, name_change_pending = $3, updated_at = NOW() WHERE id = $1", groupID, status, nameChangePending)
	if err != nil {
		return fmt.Errorf("update supplier group auto match state: %w", err)
	}
	return supplierGroupUpdateFound(result)
}

func (r *supplierProviderDataRepository) UpdateAutoMatchIgnored(ctx context.Context, groupID int64, ignored bool) error {
	result, err := r.db.ExecContext(ctx, "UPDATE supplier_provider_groups SET auto_match_ignored = $2, updated_at = NOW() WHERE id = $1", groupID, ignored)
	if err != nil {
		return fmt.Errorf("update supplier group auto match policy: %w", err)
	}
	return supplierGroupUpdateFound(result)
}

func (r *supplierProviderDataRepository) AcknowledgeNameChange(ctx context.Context, groupID int64, matchedUpstreamName string) error {
	result, err := r.db.ExecContext(ctx, "UPDATE supplier_provider_groups SET matched_upstream_name = $2, name_change_pending = FALSE, updated_at = NOW() WHERE id = $1 AND local_group_id IS NOT NULL", groupID, matchedUpstreamName)
	if err != nil {
		return fmt.Errorf("acknowledge supplier group name change: %w", err)
	}
	return supplierGroupUpdateFound(result)
}

func (r *supplierProviderDataRepository) ListMappingsByLocalGroup(ctx context.Context, localGroupIDs []int64) ([]service.SupplierProviderGroup, error) {
	if len(localGroupIDs) == 0 {
		return []service.SupplierProviderGroup{}, nil
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT g.id, g.provider_id, p.name AS provider_name, g.upstream_group_key, g.name,
       g.rate_multiplier, g.raw_status, g.active, g.local_group_id,
       g.auto_match_ignored, g.auto_match_status,
       COALESCE(g.matched_upstream_name, ''), g.name_change_pending,
       g.rate_guard_selected, g.rate_guard_enabled, g.rate_guard_selection_mode,
       g.last_seen_at, g.inactive_at
FROM supplier_provider_groups g
JOIN supplier_providers p ON p.id = g.provider_id
WHERE g.local_group_id = ANY($1)
  AND (g.active = TRUE OR g.rate_guard_selected = TRUE)
ORDER BY g.local_group_id, g.id`, pq.Array(localGroupIDs))
	if err != nil {
		return nil, fmt.Errorf("query supplier group guard mappings: %w", err)
	}
	defer rows.Close()

	result := make([]service.SupplierProviderGroup, 0)
	for rows.Next() {
		group, err := scanSupplierProviderGroupGuard(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, group)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate supplier group guard mappings: %w", err)
	}
	return result, nil
}

func (r *supplierProviderDataRepository) GetGroupForRateGuard(ctx context.Context, groupID int64) (service.SupplierProviderGroup, error) {
	row := r.db.QueryRowContext(ctx, `
SELECT g.id, g.provider_id, p.name AS provider_name, g.upstream_group_key, g.name,
       g.rate_multiplier, g.raw_status, g.active, g.local_group_id,
       g.auto_match_ignored, g.auto_match_status,
       COALESCE(g.matched_upstream_name, ''), g.name_change_pending,
       g.rate_guard_selected, g.rate_guard_enabled, g.rate_guard_selection_mode,
       g.last_seen_at, g.inactive_at
FROM supplier_provider_groups g
JOIN supplier_providers p ON p.id = g.provider_id
WHERE g.id = $1`, groupID)
	group, err := scanSupplierProviderGroupGuard(row)
	if err == sql.ErrNoRows {
		return service.SupplierProviderGroup{}, service.ErrSupplierProviderGroupNotFound
	}
	if err != nil {
		return service.SupplierProviderGroup{}, fmt.Errorf("get supplier group for rate guard: %w", err)
	}
	return group, nil
}

func (r *supplierProviderDataRepository) SelectRateGuard(ctx context.Context, groupID int64, mode string) error {
	if mode != service.RateGuardSelectionModeAuto && mode != service.RateGuardSelectionModeManual {
		return service.ErrSupplierRateGuardSelectionInvalid
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin supplier rate guard selection: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var localGroupID sql.NullInt64
	var active bool
	if err := tx.QueryRowContext(ctx, "SELECT local_group_id, active FROM supplier_provider_groups WHERE id=$1 FOR UPDATE", groupID).Scan(&localGroupID, &active); err != nil {
		if err == sql.ErrNoRows {
			return service.ErrSupplierProviderGroupNotFound
		}
		return fmt.Errorf("lock supplier rate guard mapping: %w", err)
	}
	if !localGroupID.Valid || !active {
		return service.ErrSupplierRateGuardSelectionInvalid
	}
	var lockValue any
	if err := tx.QueryRowContext(ctx, "SELECT pg_advisory_xact_lock($1)", localGroupID.Int64).Scan(&lockValue); err != nil {
		return fmt.Errorf("lock supplier rate guard local group: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE supplier_provider_groups SET rate_guard_selected=FALSE, rate_guard_selection_mode='', updated_at=NOW() WHERE local_group_id=$1 AND rate_guard_selected=TRUE", localGroupID.Int64); err != nil {
		return fmt.Errorf("clear existing supplier rate guard: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE supplier_provider_groups SET rate_guard_selected=TRUE, rate_guard_selection_mode=$2, updated_at=NOW() WHERE id=$1", groupID, mode); err != nil {
		return fmt.Errorf("select supplier rate guard: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit supplier rate guard selection: %w", err)
	}
	return nil
}

func (r *supplierProviderDataRepository) ClearRateGuard(ctx context.Context, groupID int64, mode string) error {
	query := "UPDATE supplier_provider_groups SET rate_guard_selected=FALSE, rate_guard_selection_mode='', updated_at=NOW() WHERE id=$1"
	args := []any{groupID}
	if mode != "" {
		query += " AND rate_guard_selection_mode=$2"
		args = append(args, mode)
	}
	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("clear supplier rate guard: %w", err)
	}
	return nil
}

func (r *supplierProviderDataRepository) SetRateGuardEnabled(ctx context.Context, groupID int64, enabled bool) error {
	result, err := r.db.ExecContext(ctx, "UPDATE supplier_provider_groups SET rate_guard_enabled=$2, updated_at=NOW() WHERE id=$1", groupID, enabled)
	if err != nil {
		return fmt.Errorf("update supplier rate guard enabled policy: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read supplier rate guard enabled policy result: %w", err)
	}
	if affected == 0 {
		return service.ErrSupplierProviderGroupNotFound
	}
	return nil
}

func (r *supplierProviderDataRepository) ListRateGuardCandidates(ctx context.Context) ([]service.SupplierRateGuardCandidate, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT g.id AS mapping_id, g.provider_id, p.name AS provider_name, p.enabled AS provider_enabled,
       g.upstream_group_key, g.name AS upstream_group_name, g.rate_multiplier AS upstream_rate_multiplier,
       g.active AS guardian_active,
       COALESCE(lg.id, 0) AS local_group_id, COALESCE(lg.name, '') AS local_group_name,
       COALESCE(lg.status, '') AS local_group_status, COALESCE(lg.rate_multiplier, 0) AS local_rate_multiplier,
       g.last_seen_at AS snapshot_at, g.rate_guard_last_snapshot_at AS last_snapshot_at,
       COALESCE(s.group_sync_status, 'never') AS group_sync_status, s.last_group_sync_at
FROM supplier_provider_groups g
JOIN supplier_providers p ON p.id = g.provider_id
LEFT JOIN groups lg ON lg.id = g.local_group_id AND lg.deleted_at IS NULL
LEFT JOIN supplier_provider_runtime_stats s ON s.provider_id = g.provider_id
WHERE g.rate_guard_selected = TRUE
  AND g.rate_guard_enabled = TRUE
ORDER BY g.provider_id, g.id`)
	if err != nil {
		return nil, fmt.Errorf("query supplier rate guard candidates: %w", err)
	}
	defer rows.Close()

	result := make([]service.SupplierRateGuardCandidate, 0)
	for rows.Next() {
		var candidate service.SupplierRateGuardCandidate
		var lastSnapshotAt, lastGroupSyncAt sql.NullTime
		if err := rows.Scan(
			&candidate.MappingID, &candidate.ProviderID, &candidate.ProviderName, &candidate.ProviderEnabled,
			&candidate.UpstreamGroupKey, &candidate.UpstreamGroupName, &candidate.UpstreamRateMultiplier,
			&candidate.GuardianActive, &candidate.LocalGroupID, &candidate.LocalGroupName,
			&candidate.LocalGroupStatus, &candidate.LocalRateMultiplier, &candidate.SnapshotAt,
			&lastSnapshotAt, &candidate.GroupSyncStatus, &lastGroupSyncAt,
		); err != nil {
			return nil, fmt.Errorf("scan supplier rate guard candidate: %w", err)
		}
		if lastSnapshotAt.Valid {
			candidate.LastSnapshotAt = &lastSnapshotAt.Time
		}
		if lastGroupSyncAt.Valid {
			candidate.LastGroupSyncAt = &lastGroupSyncAt.Time
		}
		result = append(result, candidate)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate supplier rate guard candidates: %w", err)
	}
	return result, nil
}

func (r *supplierProviderDataRepository) ApplyRateGuard(ctx context.Context, input service.SupplierRateGuardApplyInput) (service.SupplierRateGuardApplyResult, error) {
	result := service.SupplierRateGuardApplyResult{TargetRate: input.TargetRate}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return result, fmt.Errorf("begin supplier rate guard update: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var selected, guardianActive, providerEnabled bool
	var snapshotAt time.Time
	var lastSnapshotAt, lastGroupSyncAt sql.NullTime
	var localGroupID int64
	var localRate float64
	var localStatus, groupSyncStatus string
	err = tx.QueryRowContext(ctx, `
SELECT g.rate_guard_selected, g.active AS guardian_active, g.last_seen_at AS snapshot_at,
       g.rate_guard_last_snapshot_at AS last_snapshot_at, p.enabled AS provider_enabled,
       lg.id AS local_group_id, lg.rate_multiplier AS local_rate_multiplier, lg.status AS local_group_status,
       COALESCE(s.group_sync_status, 'never') AS group_sync_status, s.last_group_sync_at
FROM supplier_provider_groups g
JOIN supplier_providers p ON p.id = g.provider_id
JOIN groups lg ON lg.id = g.local_group_id AND lg.deleted_at IS NULL
LEFT JOIN supplier_provider_runtime_stats s ON s.provider_id = g.provider_id
WHERE g.id = $1
FOR UPDATE OF g, lg`, input.MappingID).Scan(
		&selected, &guardianActive, &snapshotAt, &lastSnapshotAt, &providerEnabled,
		&localGroupID, &localRate, &localStatus, &groupSyncStatus, &lastGroupSyncAt,
	)
	if err == sql.ErrNoRows {
		return service.SupplierRateGuardApplyResult{TargetRate: input.TargetRate, Action: service.SupplierRateGuardActionInvalid, Reason: service.SupplierRateGuardReasonSelectionChanged}, nil
	}
	if err != nil {
		return result, fmt.Errorf("lock supplier rate guard candidate: %w", err)
	}
	result.OldRate = localRate

	switch {
	case !selected:
		result.Action, result.Reason = service.SupplierRateGuardActionInvalid, service.SupplierRateGuardReasonSelectionChanged
	case !snapshotAt.Equal(input.ExpectedSnapshotAt):
		result.Action, result.Reason = service.SupplierRateGuardActionInvalid, service.SupplierRateGuardReasonSnapshotChanged
	case !providerEnabled:
		result.Action, result.Reason = service.SupplierRateGuardActionInvalid, service.SupplierRateGuardReasonProviderInactive
	case !guardianActive:
		result.Action, result.Reason = service.SupplierRateGuardActionInvalid, service.SupplierRateGuardReasonGuardianInactive
	case localStatus != service.StatusActive:
		result.Action, result.Reason = service.SupplierRateGuardActionInvalid, service.SupplierRateGuardReasonLocalGroupInactive
	case groupSyncStatus != service.SupplierSyncStatusSuccess:
		result.Action, result.Reason = service.SupplierRateGuardActionInvalid, service.SupplierRateGuardReasonGroupSyncFailed
	case snapshotAt.IsZero() || input.CheckedAt.Sub(snapshotAt) > input.MaxSnapshotAge:
		result.Action, result.Reason = service.SupplierRateGuardActionStale, service.SupplierRateGuardReasonSnapshotStale
	case lastSnapshotAt.Valid && !snapshotAt.After(lastSnapshotAt.Time):
		result.Action, result.Reason = service.SupplierRateGuardActionDuplicate, service.SupplierRateGuardReasonSnapshotDuplicate
	case localRate <= 0 || input.TargetRate <= 0:
		result.Action, result.Reason = service.SupplierRateGuardActionInvalid, service.SupplierRateGuardReasonRateInvalid
	case localRate >= input.TargetRate:
		result.Action = service.SupplierRateGuardActionUnchanged
	default:
		updateResult, err := tx.ExecContext(ctx, "UPDATE groups SET rate_multiplier=$2, updated_at=NOW() WHERE id=$1 AND rate_multiplier < $2", localGroupID, input.TargetRate)
		if err != nil {
			return result, fmt.Errorf("raise local group rate: %w", err)
		}
		affected, err := updateResult.RowsAffected()
		if err != nil {
			return result, fmt.Errorf("read local group rate update result: %w", err)
		}
		if affected > 0 {
			result.Action = service.SupplierRateGuardActionRaised
			if err := enqueueSchedulerOutbox(ctx, tx, service.SchedulerOutboxEventGroupChanged, nil, &localGroupID, nil); err != nil {
				return result, fmt.Errorf("enqueue guarded group rate change: %w", err)
			}
			if _, err := tx.ExecContext(ctx, `
INSERT INTO supplier_rate_guard_change_logs (
    mapping_id, local_group_id, local_group_name, upstream_group_key, upstream_group_name,
    old_rate, new_rate, status, changed_at
)
SELECT g.id, lg.id, lg.name, g.upstream_group_key, g.name, $2, $3, $4, $5
FROM supplier_provider_groups g
JOIN groups lg ON lg.id = g.local_group_id AND lg.deleted_at IS NULL
WHERE g.id = $1`, input.MappingID, localRate, input.TargetRate, service.SupplierRateGuardChangeLogStatusPending, input.CheckedAt); err != nil {
				return result, fmt.Errorf("create supplier rate guard change log: %w", err)
			}
		} else {
			result.Action = service.SupplierRateGuardActionUnchanged
		}
	}

	if result.Action == service.SupplierRateGuardActionRaised || result.Action == service.SupplierRateGuardActionUnchanged {
		if _, err := tx.ExecContext(ctx, "UPDATE supplier_provider_groups SET rate_guard_last_snapshot_at=$2, rate_guard_last_checked_at=$3, updated_at=NOW() WHERE id=$1", input.MappingID, snapshotAt, input.CheckedAt); err != nil {
			return result, fmt.Errorf("mark supplier rate guard snapshot: %w", err)
		}
	} else if _, err := tx.ExecContext(ctx, "UPDATE supplier_provider_groups SET rate_guard_last_checked_at=$2, updated_at=NOW() WHERE id=$1", input.MappingID, input.CheckedAt); err != nil {
		return result, fmt.Errorf("mark supplier rate guard checked: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return result, fmt.Errorf("commit supplier rate guard update: %w", err)
	}
	return result, nil
}

func (r *supplierProviderDataRepository) ListRateGuardChangeLogs(ctx context.Context, params service.SupplierRateGuardChangeLogListParams) (service.SupplierRateGuardChangeLogListResult, error) {
	params = normalizeSupplierRateGuardChangeLogListParams(params)
	var total, pendingCount int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM supplier_rate_guard_change_logs").Scan(&total); err != nil {
		return service.SupplierRateGuardChangeLogListResult{}, fmt.Errorf("count supplier rate guard change logs: %w", err)
	}
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM supplier_rate_guard_change_logs WHERE status = $1", service.SupplierRateGuardChangeLogStatusPending).Scan(&pendingCount); err != nil {
		return service.SupplierRateGuardChangeLogListResult{}, fmt.Errorf("count pending supplier rate guard change logs: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT id, mapping_id, local_group_id, local_group_name, upstream_group_key, upstream_group_name,
       old_rate, new_rate, status, changed_at, handled_at, created_at
FROM supplier_rate_guard_change_logs
ORDER BY changed_at DESC, id DESC
LIMIT $1 OFFSET $2`, params.PageSize, (params.Page-1)*params.PageSize)
	if err != nil {
		return service.SupplierRateGuardChangeLogListResult{}, fmt.Errorf("query supplier rate guard change logs: %w", err)
	}
	defer rows.Close()
	items := make([]service.SupplierRateGuardChangeLog, 0)
	for rows.Next() {
		item, err := scanSupplierRateGuardChangeLog(rows)
		if err != nil {
			return service.SupplierRateGuardChangeLogListResult{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return service.SupplierRateGuardChangeLogListResult{}, err
	}
	return service.SupplierRateGuardChangeLogListResult{
		Items: items, Total: total, PendingCount: pendingCount, Page: params.Page, PageSize: params.PageSize,
	}, nil
}

func (r *supplierProviderDataRepository) MarkRateGuardChangeLogHandled(ctx context.Context, id int64) (service.SupplierRateGuardChangeLog, error) {
	item, err := scanSupplierRateGuardChangeLog(r.db.QueryRowContext(ctx, `
UPDATE supplier_rate_guard_change_logs
SET status = $2, handled_at = COALESCE(handled_at, NOW())
WHERE id = $1
RETURNING id, mapping_id, local_group_id, local_group_name, upstream_group_key, upstream_group_name,
          old_rate, new_rate, status, changed_at, handled_at, created_at`, id, service.SupplierRateGuardChangeLogStatusHandled))
	if err == sql.ErrNoRows {
		return service.SupplierRateGuardChangeLog{}, service.ErrSupplierProviderInvalid
	}
	if err != nil {
		return service.SupplierRateGuardChangeLog{}, fmt.Errorf("mark supplier rate guard change log handled: %w", err)
	}
	return item, nil
}

func normalizeSupplierRateGuardChangeLogListParams(params service.SupplierRateGuardChangeLogListParams) service.SupplierRateGuardChangeLogListParams {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 200 {
		params.PageSize = 20
	}
	return params
}

type supplierRateGuardChangeLogScanner interface{ Scan(dest ...any) error }

func scanSupplierRateGuardChangeLog(scanner supplierRateGuardChangeLogScanner) (service.SupplierRateGuardChangeLog, error) {
	var item service.SupplierRateGuardChangeLog
	var handledAt sql.NullTime
	if err := scanner.Scan(
		&item.ID, &item.MappingID, &item.LocalGroupID, &item.LocalGroupName, &item.UpstreamGroupKey, &item.UpstreamGroupName,
		&item.OldRate, &item.NewRate, &item.Status, &item.ChangedAt, &handledAt, &item.CreatedAt,
	); err != nil {
		return service.SupplierRateGuardChangeLog{}, err
	}
	if handledAt.Valid {
		item.HandledAt = &handledAt.Time
	}
	return item, nil
}

func (r *supplierProviderDataRepository) MarkRateGuardChecked(ctx context.Context, mappingID int64, checkedAt time.Time) error {
	if _, err := r.db.ExecContext(ctx, "UPDATE supplier_provider_groups SET rate_guard_last_checked_at=$2, updated_at=NOW() WHERE id=$1 AND rate_guard_selected=TRUE", mappingID, checkedAt); err != nil {
		return fmt.Errorf("mark supplier rate guard checked: %w", err)
	}
	return nil
}

func supplierGroupUpdateFound(result sql.Result) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read supplier group update result: %w", err)
	}
	if affected == 0 {
		return service.ErrSupplierProviderGroupNotFound
	}
	return nil
}

func (r *supplierProviderDataRepository) ReplaceAccounts(ctx context.Context, providerID int64, items []service.SupplierProviderRemoteAccount, seenAt time.Time) (service.SupplierSyncCounts, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return service.SupplierSyncCounts{}, fmt.Errorf("begin supplier account replace: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	counts := service.SupplierSyncCounts{CheckedCount: len(items)}
	// 同步前的快照必须在 upsert 之前读：改名识别要对比「本轮消失了谁、新增了谁」，
	// upsert 之后新 key 已经落库，就分不出来了。
	previous, err := loadSupplierPreviousAccounts(ctx, tx, providerID)
	if err != nil {
		return service.SupplierSyncCounts{}, err
	}
	existingKeys := make(map[string]struct{}, len(previous))
	for _, row := range previous {
		existingKeys[row.key] = struct{}{}
	}
	// 存量行过去用账号名当 key，这里先换成上游稳定 id，后面 upsert 才会命中同一行。
	if err := migrateSupplierAccountKeys(ctx, tx, providerID, previous, existingKeys, items); err != nil {
		return service.SupplierSyncCounts{}, err
	}

	keys := make([]string, 0, len(items))
	validCount := 0
	schedulableCount := 0
	for _, item := range items {
		key := supplierRemoteAccountKey(item)
		name := strings.TrimSpace(item.Name)
		if key == "" {
			counts.SkippedCount++
			continue
		}
		keys = append(keys, key)
		if strings.EqualFold(strings.TrimSpace(item.Status), "active") {
			validCount++
			schedulableCount++
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO supplier_provider_accounts (
  provider_id, upstream_account_key, name, status, group_key, group_name,
  rate_multiplier, raw_status, active, first_seen_at, last_seen_at, inactive_at, updated_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,TRUE,$9,$9,NULL,$9)
ON CONFLICT (provider_id, upstream_account_key) DO UPDATE SET
  name=EXCLUDED.name, status=EXCLUDED.status, group_key=EXCLUDED.group_key,
  group_name=EXCLUDED.group_name, rate_multiplier=EXCLUDED.rate_multiplier,
  raw_status=EXCLUDED.raw_status, active=TRUE, last_seen_at=EXCLUDED.last_seen_at,
  inactive_at=NULL, updated_at=EXCLUDED.updated_at`, providerID, key, name, strings.TrimSpace(item.Status),
			strings.TrimSpace(item.GroupKey), strings.TrimSpace(item.GroupName), item.RateMultiplier,
			strings.TrimSpace(item.RawStatus), seenAt); err != nil {
			return service.SupplierSyncCounts{}, fmt.Errorf("upsert supplier account: %w", err)
		}
		counts.UpdatedCount++
	}

	// 改名接管必须在「标记缺失」之前：配对成功的旧行 key 会被改成新 key，之后那条
	// NOT (upstream_account_key = ANY($2)) 就不会再把它判成上游已删除。
	for _, rename := range planSupplierAccountRenames(previous, items, existingKeys) {
		newKey := supplierRemoteAccountKey(rename.item)
		// 先删掉本轮 upsert 插入的同名新行，否则改 key 会撞 (provider_id, upstream_account_key) 唯一约束。
		if _, err := tx.ExecContext(ctx, `
DELETE FROM supplier_provider_accounts
WHERE provider_id = $1 AND upstream_account_key = $2`, providerID, newKey); err != nil {
			return service.SupplierSyncCounts{}, fmt.Errorf("drop renamed supplier account duplicate: %w", err)
		}
		// 只换身份，不动 local_account_id / matched_upstream_name：
		// 绑定必须跟着账号走，历史匹配名也要留着，列表才能算出「上游已改名」并开出口快捷改名。
		if _, err := tx.ExecContext(ctx, `
UPDATE supplier_provider_accounts
SET upstream_account_key = $2, name = $3, status = $4, group_key = $5, group_name = $6,
    rate_multiplier = $7, raw_status = $8, active = TRUE, last_seen_at = $9,
    inactive_at = NULL, updated_at = $9
WHERE id = $1`, rename.previousID, newKey, strings.TrimSpace(rename.item.Name), strings.TrimSpace(rename.item.Status),
			strings.TrimSpace(rename.item.GroupKey), strings.TrimSpace(rename.item.GroupName),
			rename.item.RateMultiplier, strings.TrimSpace(rename.item.RawStatus), seenAt); err != nil {
			return service.SupplierSyncCounts{}, fmt.Errorf("rename supplier account in place: %w", err)
		}
	}

	result, err := tx.ExecContext(ctx, `
UPDATE supplier_provider_accounts
SET active = FALSE, status = 'deleted', raw_status = 'deleted', inactive_at = $3, updated_at = $3
WHERE provider_id = $1 AND active = TRUE AND NOT (upstream_account_key = ANY($2))`, providerID, pq.Array(keys), seenAt)
	if err != nil {
		return service.SupplierSyncCounts{}, fmt.Errorf("deactivate missing supplier accounts: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected > 0 {
		counts.SkippedCount += int(affected)
	}

	if _, err := tx.ExecContext(ctx, `
UPDATE supplier_provider_runtime_stats
SET valid_account_count=$2, schedulable_account_count=$3, updated_at=NOW()
WHERE provider_id=$1`, providerID, validCount, schedulableCount); err != nil {
		return service.SupplierSyncCounts{}, fmt.Errorf("update supplier account runtime stats: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return service.SupplierSyncCounts{}, fmt.Errorf("commit supplier account replace: %w", err)
	}
	return counts, nil
}

func (r *supplierProviderDataRepository) ReplaceGroups(ctx context.Context, providerID int64, items []service.SupplierProviderRemoteGroup, seenAt time.Time) (service.SupplierProviderGroupReplaceResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return service.SupplierProviderGroupReplaceResult{}, fmt.Errorf("begin supplier group replace: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	counts := service.SupplierSyncCounts{CheckedCount: len(items)}
	previousRows, err := tx.QueryContext(ctx, `
SELECT upstream_group_key, name, rate_multiplier, active
FROM supplier_provider_groups
WHERE provider_id = $1
FOR UPDATE`, providerID)
	if err != nil {
		return service.SupplierProviderGroupReplaceResult{}, fmt.Errorf("query previous supplier groups: %w", err)
	}
	previous := make([]service.SupplierProviderGroupSnapshot, 0)
	for previousRows.Next() {
		var snapshot service.SupplierProviderGroupSnapshot
		if err := previousRows.Scan(&snapshot.UpstreamKey, &snapshot.Name, &snapshot.RateMultiplier, &snapshot.Active); err != nil {
			_ = previousRows.Close()
			return service.SupplierProviderGroupReplaceResult{}, fmt.Errorf("scan previous supplier group: %w", err)
		}
		previous = append(previous, snapshot)
	}
	if err := previousRows.Err(); err != nil {
		_ = previousRows.Close()
		return service.SupplierProviderGroupReplaceResult{}, fmt.Errorf("iterate previous supplier groups: %w", err)
	}
	if err := previousRows.Close(); err != nil {
		return service.SupplierProviderGroupReplaceResult{}, fmt.Errorf("close previous supplier groups: %w", err)
	}

	current := make([]service.SupplierProviderGroupSnapshot, 0, len(items))
	keys := make([]string, 0, len(items))
	for _, item := range items {
		key := strings.TrimSpace(item.Key)
		name := strings.TrimSpace(item.Name)
		if key == "" && name != "" {
			key = strings.ToLower(strings.Join(strings.Fields(name), " "))
		}
		if key == "" && name == "" {
			counts.SkippedCount++
			continue
		}
		keys = append(keys, key)
		current = append(current, service.SupplierProviderGroupSnapshot{
			UpstreamKey:    key,
			Name:           name,
			RateMultiplier: item.RateMultiplier,
			Active:         true,
		})
		if _, err := tx.ExecContext(ctx, `
INSERT INTO supplier_provider_groups (
  provider_id, upstream_group_key, name, rate_multiplier, raw_status, platform,
  active, first_seen_at, last_seen_at, inactive_at, updated_at
) VALUES ($1,$2,$3,$4,$5,$6,TRUE,$7,$7,NULL,$7)
ON CONFLICT (provider_id, upstream_group_key) DO UPDATE SET
  name=EXCLUDED.name, rate_multiplier=EXCLUDED.rate_multiplier, raw_status=EXCLUDED.raw_status,
  platform=CASE WHEN EXCLUDED.platform <> '' THEN EXCLUDED.platform ELSE supplier_provider_groups.platform END,
  active=TRUE, last_seen_at=EXCLUDED.last_seen_at, inactive_at=NULL, updated_at=EXCLUDED.updated_at`, providerID, key, name, item.RateMultiplier, strings.TrimSpace(item.RawStatus), strings.TrimSpace(item.Platform), seenAt); err != nil {
			return service.SupplierProviderGroupReplaceResult{}, fmt.Errorf("upsert supplier group: %w", err)
		}
		counts.UpdatedCount++
	}
	result, err := tx.ExecContext(ctx, `
UPDATE supplier_provider_groups SET active = FALSE, inactive_at = $3, updated_at = $3
WHERE provider_id = $1 AND active = TRUE AND NOT (upstream_group_key = ANY($2))`, providerID, pq.Array(keys), seenAt)
	if err != nil {
		return service.SupplierProviderGroupReplaceResult{}, fmt.Errorf("deactivate missing supplier groups: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected > 0 {
		counts.SkippedCount += int(affected)
	}
	if err := tx.Commit(); err != nil {
		return service.SupplierProviderGroupReplaceResult{}, fmt.Errorf("commit supplier group replace: %w", err)
	}
	return service.SupplierProviderGroupReplaceResult{
		Counts:  counts,
		Changes: service.BuildSupplierProviderGroupChangeSummary(previous, current),
	}, nil
}

func (r *supplierProviderDataRepository) UpdateBalance(ctx context.Context, providerID int64, balance float64, seenAt time.Time) error {
	return r.updateMetric(ctx, providerID, &balance, nil, nil, nil, seenAt)
}

func (r *supplierProviderDataRepository) UpdateCost(ctx context.Context, providerID int64, cost float64, seenAt time.Time) error {
	return r.updateMetric(ctx, providerID, nil, &cost, nil, nil, seenAt)
}

// UpdateCostDetailed 写入成本生效值（today_cost），同时记录上游原始值 rawUpstream 与
// 偏差覆盖提示 costWarning；rawUpstream/warning 为 nil 时表示不记录。
func (r *supplierProviderDataRepository) UpdateCostDetailed(ctx context.Context, providerID int64, cost float64, rawUpstream *float64, warning *string, statDay time.Time) error {
	return r.updateMetric(ctx, providerID, nil, &cost, rawUpstream, warning, statDay)
}

// UpdateCostDetailedWithReview 在同一事务里更新成本核对记录与日统计成本，
// 返回真正写入 today_cost 的生效成本：已审批记录保留人工结论，待审批记录取最新计算成本。
func (r *supplierProviderDataRepository) UpdateCostDetailedWithReview(ctx context.Context, providerID int64, rawUpstream *float64, warning *string, statDay time.Time, reviewInput service.SupplierProviderCostReviewSyncInput) (float64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("开始写入供应商成本核对事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	review, err := syncCostReviewTx(ctx, tx, reviewInput, false)
	if err != nil {
		return 0, err
	}
	if err := r.updateMetricTx(ctx, tx, providerID, nil, &review.EffectiveCost, rawUpstream, warning, statDay); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("提交供应商成本核对事务失败: %w", err)
	}
	return review.EffectiveCost, nil
}

// GetBalanceDeltaForDay 返回指定供应商在指定统计日的余额消耗量（当天开始余额 - 当天结束余额）。
// 开始余额优先取前一统计日的最后一条余额快照，缺失时退化为当天第一条快照。
// 只认 current_balance > 0 的快照：仅写成本的快照会插入 0 余额，参与计算会污染差值。
// 返回值可能为负（当天充值多于消耗），由调用方叠加充值额后再判断可用性；
// ok=false 表示缺少可用余额快照。
func (r *supplierProviderDataRepository) GetBalanceDeltaForDay(ctx context.Context, providerID int64, day time.Time) (float64, bool, error) {
	start := supplierStatDate(day)
	end := start.AddDate(0, 0, 1)
	prevStart := start.AddDate(0, 0, -1)
	var startBalance, endBalance sql.NullFloat64
	err := r.db.QueryRowContext(ctx, `
SELECT
  COALESCE(
    (SELECT current_balance FROM supplier_provider_metric_snapshots
     WHERE provider_id = $1 AND captured_at >= $4 AND captured_at < $2 AND current_balance > 0
     ORDER BY captured_at DESC LIMIT 1),
    (SELECT current_balance FROM supplier_provider_metric_snapshots
     WHERE provider_id = $1 AND captured_at >= $2 AND captured_at < $3 AND current_balance > 0
     ORDER BY captured_at ASC LIMIT 1)
  ) AS start_balance,
  (SELECT current_balance FROM supplier_provider_metric_snapshots
   WHERE provider_id = $1 AND captured_at >= $2 AND captured_at < $3 AND current_balance > 0
   ORDER BY captured_at DESC LIMIT 1) AS end_balance
`, providerID, start, end, prevStart).Scan(&startBalance, &endBalance)
	if err != nil {
		return 0, false, fmt.Errorf("query supplier balance delta for day: %w", err)
	}
	if !startBalance.Valid || !endBalance.Valid {
		return 0, false, nil
	}
	return startBalance.Float64 - endBalance.Float64, true, nil
}

// GetLocalCostForDay 返回指定供应商在指定统计日的本地成本
// （唯一匹配本地账号的用户扣费之和）。订阅套餐按「实付金额 / 套餐额度」折算真实金额（见 supplierLocalCostSQL），
// 避免套餐倍率放大本地成本；余额扣费保留请求时的分组倍率快照。
// ok=false 表示当天没有唯一匹配且产生用量的本地账号。
func (r *supplierProviderDataRepository) GetLocalCostForDay(ctx context.Context, providerID int64, day time.Time) (float64, bool, error) {
	start := supplierStatDate(day)
	end := start.AddDate(0, 0, 1)
	var localCost float64
	var matchedCount int
	err := r.db.QueryRowContext(ctx, `
WITH provider_account_matches AS (
  SELECT p.id AS provider_id, local_account.id AS local_account_id
  FROM supplier_providers p
  JOIN supplier_provider_accounts spa
    ON spa.provider_id = p.id
   AND spa.active = TRUE
  JOIN accounts local_account
    ON local_account.deleted_at IS NULL
   AND regexp_replace(lower(local_account.name), '[^[:alnum:]]', '', 'g')
     = regexp_replace(lower(p.account_name_prefix || spa.name), '[^[:alnum:]]', '', 'g')
  WHERE p.id = $1
  GROUP BY p.id, local_account.id
),
unique_account_matches AS (
  SELECT MIN(provider_id) AS provider_id, local_account_id
  FROM provider_account_matches
  GROUP BY local_account_id
  HAVING COUNT(*) = 1
),
`+supplierSubscriptionCostFactorsCTE+`
SELECT COALESCE(SUM(`+supplierLocalCostSQL("ul")+`), 0) AS local_cost,
       COUNT(DISTINCT u.local_account_id) AS matched_count
FROM usage_logs ul
LEFT JOIN supplier_subscription_cost_factors scf ON scf.subscription_id = ul.subscription_id
JOIN unique_account_matches u ON u.local_account_id = ul.account_id
WHERE ul.created_at >= $2
  AND ul.created_at < $3`, providerID, start, end).Scan(&localCost, &matchedCount)
	if err != nil {
		return 0, false, fmt.Errorf("query supplier local cost for day: %w", err)
	}
	return localCost, matchedCount > 0, nil
}

// supplierGroupCostLocalAgg 是某本地分组当日由该供应商账号产生的花费聚合。
type supplierGroupCostLocalAgg struct {
	cost     float64
	requests int64
}

// supplierGroupCostLocalMappings 返回该供应商「上游分组键 → 本地分组 ID」的当前映射。
// 映射存在但 local_group_id 为空时 map 里是 nil，与「完全没有映射」同义，都算 unmatched。
func supplierGroupCostLocalMappings(ctx context.Context, tx *sql.Tx, providerID int64) (map[string]*int64, error) {
	rows, err := tx.QueryContext(ctx, `
SELECT upstream_group_key, local_group_id
FROM supplier_provider_groups
WHERE provider_id=$1 AND active = TRUE`, providerID)
	if err != nil {
		return nil, fmt.Errorf("query supplier group cost mappings: %w", err)
	}
	defer rows.Close()
	out := make(map[string]*int64)
	for rows.Next() {
		var groupKey string
		var localGroupID sql.NullInt64
		if err := rows.Scan(&groupKey, &localGroupID); err != nil {
			return nil, fmt.Errorf("scan supplier group cost mapping: %w", err)
		}
		if localGroupID.Valid {
			value := localGroupID.Int64
			out[strings.TrimSpace(groupKey)] = &value
		} else {
			out[strings.TrimSpace(groupKey)] = nil
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate supplier group cost mappings: %w", err)
	}
	return out, nil
}

// supplierGroupCostLocalByGroup 按本地分组聚合该供应商账号的当日花费。
//
// 账号匹配严格复用 GetLocalCostForDay 的 CTE：账号名归一化后唯一匹配。
// 两处口径必须保持一致，否则分组明细之和与供应商级本地成本对不上。
func supplierGroupCostLocalByGroup(ctx context.Context, tx *sql.Tx, providerID int64, start, end time.Time) (map[int64]supplierGroupCostLocalAgg, error) {
	rows, err := tx.QueryContext(ctx, `
WITH provider_account_matches AS (
  SELECT p.id AS provider_id, local_account.id AS local_account_id
  FROM supplier_providers p
  JOIN supplier_provider_accounts spa
    ON spa.provider_id = p.id
   AND spa.active = TRUE
  JOIN accounts local_account
    ON local_account.deleted_at IS NULL
   AND regexp_replace(lower(local_account.name), '[^[:alnum:]]', '', 'g')
     = regexp_replace(lower(p.account_name_prefix || spa.name), '[^[:alnum:]]', '', 'g')
  WHERE p.id = $1
  GROUP BY p.id, local_account.id
),
unique_account_matches AS (
  SELECT MIN(provider_id) AS provider_id, local_account_id
  FROM provider_account_matches
  GROUP BY local_account_id
  HAVING COUNT(*) = 1
),
`+supplierSubscriptionCostFactorsCTE+`
SELECT ul.group_id, COALESCE(SUM(`+supplierLocalCostSQL("ul")+`), 0) AS local_cost, COUNT(*) AS local_requests
FROM usage_logs ul
LEFT JOIN supplier_subscription_cost_factors scf ON scf.subscription_id = ul.subscription_id
JOIN unique_account_matches u ON u.local_account_id = ul.account_id
WHERE ul.created_at >= $2
  AND ul.created_at < $3
  AND ul.group_id IS NOT NULL
GROUP BY ul.group_id`, providerID, start, end)
	if err != nil {
		return nil, fmt.Errorf("query supplier group cost local usage: %w", err)
	}
	defer rows.Close()
	out := make(map[int64]supplierGroupCostLocalAgg)
	for rows.Next() {
		var groupID int64
		var agg supplierGroupCostLocalAgg
		if err := rows.Scan(&groupID, &agg.cost, &agg.requests); err != nil {
			return nil, fmt.Errorf("scan supplier group cost local usage: %w", err)
		}
		out[groupID] = agg
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate supplier group cost local usage: %w", err)
	}
	return out, nil
}

func (r *supplierProviderDataRepository) UpsertGroupCosts(ctx context.Context, providerID int64, statDay time.Time, items []service.SupplierProviderGroupCost, syncedAt time.Time) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin supplier group cost upsert: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	day := supplierStatDate(statDay)
	mappings, err := supplierGroupCostLocalMappings(ctx, tx, providerID)
	if err != nil {
		return 0, err
	}
	localByGroup, err := supplierGroupCostLocalByGroup(ctx, tx, providerID, day, day.AddDate(0, 0, 1))
	if err != nil {
		return 0, err
	}

	written := 0
	seenKeys := make([]string, 0, len(items))
	for _, item := range items {
		key := strings.TrimSpace(item.GroupKey)
		if key == "" {
			continue
		}
		seenKeys = append(seenKeys, key)
		localGroupID := mappings[key]
		matchStatus := "unmatched"
		localCost := 0.0
		localRequests := int64(0)
		if localGroupID != nil {
			matchStatus = "matched"
			if agg, ok := localByGroup[*localGroupID]; ok {
				localCost = agg.cost
				localRequests = agg.requests
			}
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO supplier_provider_group_cost_daily (
  provider_id, stat_date, group_key, group_name,
  upstream_cost, upstream_actual_cost,
  local_group_id, local_cost, local_requests,
  requests, total_tokens, match_status, source, synced_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,'upstream',$13)
ON CONFLICT (provider_id, stat_date, group_key) DO UPDATE SET
  group_name=EXCLUDED.group_name,
  upstream_cost=EXCLUDED.upstream_cost,
  upstream_actual_cost=EXCLUDED.upstream_actual_cost,
  local_group_id=EXCLUDED.local_group_id,
  local_cost=EXCLUDED.local_cost,
  local_requests=EXCLUDED.local_requests,
  requests=EXCLUDED.requests,
  total_tokens=EXCLUDED.total_tokens,
  match_status=EXCLUDED.match_status,
  source='upstream',
  synced_at=EXCLUDED.synced_at,
  updated_at=NOW()`, providerID, day, key, strings.TrimSpace(item.GroupName),
			item.Cost, item.ActualCost, localGroupID, localCost, localRequests,
			item.Requests, item.TotalTokens, matchStatus, syncedAt); err != nil {
			return 0, fmt.Errorf("upsert supplier group cost %s: %w", key, err)
		}
		written++
	}

	// 上游每次返回当日全量分组：本次没出现的分组说明上游当日已无花费，
	// 留在表里会让分组求和虚高，因此按本次结果清理。
	if len(seenKeys) > 0 {
		if _, err := tx.ExecContext(ctx, `
DELETE FROM supplier_provider_group_cost_daily
WHERE provider_id=$1 AND stat_date=$2 AND group_key <> ALL($3)`,
			providerID, day, pq.Array(seenKeys)); err != nil {
			return 0, fmt.Errorf("prune supplier group cost: %w", err)
		}
	}

	// 把当时的接口汇总值留档一次（COALESCE 保证只快照首次，之后不覆盖）：
	// 这样即使后续用分组求和替换 upstream_cost，也还能拿原始汇总做一致性校验。
	if _, err := tx.ExecContext(ctx, `
UPDATE supplier_provider_cost_reviews
SET upstream_summary_cost = COALESCE(upstream_summary_cost, upstream_cost), updated_at=NOW()
WHERE provider_id=$1 AND stat_date=$2 AND upstream_cost IS NOT NULL`,
		providerID, day); err != nil {
		return 0, fmt.Errorf("snapshot supplier group cost summary: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit supplier group cost upsert: %w", err)
	}
	return written, nil
}

func (r *supplierProviderDataRepository) MarkGroupCostsStale(ctx context.Context, providerID int64, statDay time.Time) (int, error) {
	result, err := r.db.ExecContext(ctx, `
UPDATE supplier_provider_group_cost_daily
SET source='stale', updated_at=NOW()
WHERE provider_id=$1 AND stat_date=$2 AND source='upstream'`, providerID, supplierStatDate(statDay))
	if err != nil {
		return 0, fmt.Errorf("mark supplier group cost stale: %w", err)
	}
	affected, _ := result.RowsAffected()
	return int(affected), nil
}

func (r *supplierProviderDataRepository) ListGroupCosts(ctx context.Context, params service.SupplierProviderGroupCostListParams) (service.SupplierProviderGroupCostListResult, error) {
	statDay := params.StatDate
	if statDay.IsZero() {
		statDay = time.Now()
	}
	day := supplierStatDate(statDay)
	providerName := ""
	if err := r.db.QueryRowContext(ctx, `SELECT COALESCE(name, '') FROM supplier_providers WHERE id=$1`, params.ProviderID).Scan(&providerName); err != nil && err != sql.ErrNoRows {
		return service.SupplierProviderGroupCostListResult{}, fmt.Errorf("query supplier group cost provider: %w", err)
	}
	result := service.SupplierProviderGroupCostListResult{
		ProviderID:   params.ProviderID,
		ProviderName: providerName,
		StatDate:     day.Format("2006-01-02"),
		Items:        make([]service.SupplierProviderGroupCostDaily, 0),
	}

	where := "gc.provider_id=$1 AND gc.stat_date=$2"
	if params.OnlyUnmatched {
		where += " AND gc.match_status='unmatched'"
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT gc.group_key, gc.group_name,
       gc.upstream_cost, gc.upstream_actual_cost,
       gc.local_group_id, COALESCE(g.name, ''),
       gc.local_cost, gc.local_requests, gc.requests, gc.total_tokens,
       gc.match_status, gc.source, gc.synced_at
FROM supplier_provider_group_cost_daily gc
LEFT JOIN groups g ON g.id = gc.local_group_id
WHERE `+where+`
ORDER BY gc.upstream_actual_cost DESC, gc.group_key ASC`, params.ProviderID, day)
	if err != nil {
		return service.SupplierProviderGroupCostListResult{}, fmt.Errorf("query supplier group costs: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		item := service.SupplierProviderGroupCostDaily{
			ProviderID:   params.ProviderID,
			ProviderName: providerName,
			StatDate:     result.StatDate,
		}
		var localGroupID sql.NullInt64
		if err := rows.Scan(&item.GroupKey, &item.GroupName,
			&item.UpstreamCost, &item.UpstreamActualCost,
			&localGroupID, &item.LocalGroupName,
			&item.LocalCost, &item.LocalRequests, &item.Requests, &item.TotalTokens,
			&item.MatchStatus, &item.Source, &item.SyncedAt); err != nil {
			return service.SupplierProviderGroupCostListResult{}, fmt.Errorf("scan supplier group cost: %w", err)
		}
		if localGroupID.Valid {
			value := localGroupID.Int64
			item.LocalGroupID = &value
		}
		item.Delta = item.UpstreamActualCost - item.LocalCost
		result.UpstreamGroupTotal += item.UpstreamActualCost
		result.LocalTotal += item.LocalCost
		if item.MatchStatus == "unmatched" {
			result.UnmatchedCount++
		}
		if item.Source == "stale" {
			result.StaleCount++
		}
		result.Items = append(result.Items, item)
	}
	if err := rows.Err(); err != nil {
		return service.SupplierProviderGroupCostListResult{}, fmt.Errorf("iterate supplier group costs: %w", err)
	}

	// 接口汇总口径只用于校验分组求和：为空表示该供应商尚未走过汇总成本同步。
	var summaryCost sql.NullFloat64
	if err := r.db.QueryRowContext(ctx, `
SELECT upstream_summary_cost FROM supplier_provider_cost_reviews
WHERE provider_id=$1 AND stat_date=$2`, params.ProviderID, day).Scan(&summaryCost); err != nil && err != sql.ErrNoRows {
		return service.SupplierProviderGroupCostListResult{}, fmt.Errorf("query supplier group cost summary: %w", err)
	}
	if summaryCost.Valid {
		value := summaryCost.Float64
		result.UpstreamSummaryCost = &value
	}
	return result, nil
}

func (r *supplierProviderDataRepository) updateMetric(ctx context.Context, providerID int64, balance *float64, cost *float64, rawUpstream *float64, warning *string, seenAt time.Time) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin supplier metric update: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := r.updateMetricTx(ctx, tx, providerID, balance, cost, rawUpstream, warning, seenAt); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit supplier metric update: %w", err)
	}
	return nil
}

func (r *supplierProviderDataRepository) updateMetricTx(ctx context.Context, tx *sql.Tx, providerID int64, balance *float64, cost *float64, rawUpstream *float64, warning *string, seenAt time.Time) error {
	if balance != nil {
		if _, err := tx.ExecContext(ctx, "UPDATE supplier_provider_runtime_stats SET current_balance=$2, updated_at=$3 WHERE provider_id=$1", providerID, *balance, seenAt); err != nil {
			return fmt.Errorf("update supplier balance: %w", err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO supplier_provider_metric_snapshots (provider_id, current_balance, today_cost, captured_at) VALUES ($1,$2,$3,$4)", providerID, *balance, 0.0, seenAt); err != nil {
			return fmt.Errorf("insert supplier balance snapshot: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO supplier_provider_daily_stats (provider_id, stat_date, current_balance)
VALUES ($1,$2,$3)
ON CONFLICT (provider_id, stat_date) DO UPDATE SET current_balance=EXCLUDED.current_balance, updated_at=NOW()`, providerID, supplierStatDate(seenAt), *balance); err != nil {
			return fmt.Errorf("upsert supplier daily balance: %w", err)
		}
	}
	if cost != nil {
		// seenAt 表示成本归属统计日；runtime.today_cost 仅在统计日为今天时更新。
		statDay := supplierStatDate(seenAt)
		capturedAt := time.Now()
		if supplierStatDate(capturedAt).Equal(statDay) {
			if _, err := tx.ExecContext(ctx, "UPDATE supplier_provider_runtime_stats SET today_cost=$2, updated_at=$3 WHERE provider_id=$1", providerID, *cost, capturedAt); err != nil {
				return fmt.Errorf("update supplier cost: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO supplier_provider_metric_snapshots (provider_id, current_balance, today_cost, captured_at) VALUES ($1,$2,$3,$4)", providerID, 0.0, *cost, capturedAt); err != nil {
			return fmt.Errorf("insert supplier cost snapshot: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO supplier_provider_daily_stats (provider_id, stat_date, today_cost, raw_upstream_cost, cost_warning)
VALUES ($1,$2,$3,$4,$5)
ON CONFLICT (provider_id, stat_date) DO UPDATE SET
  today_cost=EXCLUDED.today_cost,
  raw_upstream_cost=EXCLUDED.raw_upstream_cost,
  cost_warning=EXCLUDED.cost_warning,
  updated_at=NOW()`, providerID, statDay, *cost, rawUpstream, warning); err != nil {
			return fmt.Errorf("upsert supplier daily cost: %w", err)
		}
	}
	return nil
}

func (r *supplierProviderDataRepository) CreateSyncRun(ctx context.Context, run *service.SupplierProviderSyncRun) error {
	return r.db.QueryRowContext(ctx, `
INSERT INTO supplier_provider_sync_runs (
  provider_id, sync_scope, trigger_source, status, checked_count,
  created_count, updated_count, skipped_count, error_message, started_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
RETURNING id`, run.ProviderID, run.SyncScope, run.TriggerSource, run.Status, run.Counts.CheckedCount,
		run.Counts.CreatedCount, run.Counts.UpdatedCount, run.Counts.SkippedCount, run.ErrorMessage, run.StartedAt).Scan(&run.ID)
}

func (r *supplierProviderDataRepository) FinishSyncRun(ctx context.Context, run *service.SupplierProviderSyncRun) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE supplier_provider_sync_runs
SET status=$2, checked_count=$3, created_count=$4, updated_count=$5,
    skipped_count=$6, error_message=$7, finished_at=$8
WHERE id=$1`, run.ID, run.Status, run.Counts.CheckedCount, run.Counts.CreatedCount,
		run.Counts.UpdatedCount, run.Counts.SkippedCount, run.ErrorMessage, run.FinishedAt)
	return err
}

func (r *supplierProviderDataRepository) ListSyncRuns(ctx context.Context, providerID int64, page, pageSize int) ([]service.SupplierProviderSyncRunItem, int64, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM supplier_provider_sync_runs WHERE provider_id=$1`, providerID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count supplier provider sync runs: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT id, COALESCE(sync_scope, ''), COALESCE(trigger_source, ''), status,
       checked_count, created_count, updated_count, skipped_count,
       COALESCE(error_message, ''), started_at, finished_at
FROM supplier_provider_sync_runs
WHERE provider_id=$1
ORDER BY started_at DESC, id DESC
LIMIT $2 OFFSET $3`, providerID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("query supplier provider sync runs: %w", err)
	}
	defer rows.Close()
	items := make([]service.SupplierProviderSyncRunItem, 0)
	for rows.Next() {
		var item service.SupplierProviderSyncRunItem
		var finishedAt sql.NullTime
		if err := rows.Scan(&item.ID, &item.SyncScope, &item.TriggerSource, &item.Status,
			&item.Counts.CheckedCount, &item.Counts.CreatedCount, &item.Counts.UpdatedCount,
			&item.Counts.SkippedCount, &item.ErrorMessage, &item.StartedAt, &finishedAt); err != nil {
			return nil, 0, fmt.Errorf("scan supplier provider sync run: %w", err)
		}
		if finishedAt.Valid {
			item.FinishedAt = &finishedAt.Time
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate supplier provider sync runs: %w", err)
	}
	return items, total, nil
}

func (r *supplierProviderDataRepository) UpdateSyncStatus(ctx context.Context, providerID int64, status, message string, syncedAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE supplier_provider_runtime_stats
SET sync_status=$2, sync_message=$3, last_sync_at=$4, updated_at=NOW()
WHERE provider_id=$1`, providerID, status, message, syncedAt)
	return err
}

func (r *supplierProviderDataRepository) UpdateGroupSyncStatus(ctx context.Context, providerID int64, status, message string, syncedAt time.Time) error {
	_, err := r.db.ExecContext(ctx, "UPDATE supplier_provider_runtime_stats SET group_sync_status=$2, group_sync_message=$3, last_group_sync_at=$4, updated_at=$4 WHERE provider_id=$1", providerID, status, message, syncedAt)
	if err != nil {
		return fmt.Errorf("update supplier provider group sync status: %w", err)
	}
	return nil
}

func (r *supplierProviderDataRepository) Cleanup(ctx context.Context, policy service.SupplierCleanupPolicy, now time.Time, batchSize int) (service.SupplierCleanupCounts, error) {
	if batchSize <= 0 {
		batchSize = 1000
	}
	var counts service.SupplierCleanupCounts
	cleanupSpecs := []struct {
		table     string
		where     string
		cutoff    time.Time
		recipient *int
	}{
		{"supplier_automation_runs", "created_at < $1", now.AddDate(0, 0, -policy.AutomationRunRetentionDays), &counts.AutomationRuns},
		{"supplier_provider_sync_runs", "started_at < $1", now.AddDate(0, 0, -policy.SyncRunRetentionDays), &counts.SyncRuns},
		{"supplier_provider_metric_snapshots", "captured_at < $1", now.AddDate(0, 0, -policy.MetricRetentionDays), &counts.MetricSnapshots},
		{"supplier_provider_daily_stats", "stat_date < $1", now.AddDate(0, 0, -policy.DailyStatRetentionDays), &counts.DailyStats},
		{"supplier_provider_accounts", "active = FALSE AND inactive_at < $1", now.AddDate(0, 0, -policy.InactiveAccountDays), &counts.Accounts},
		{"supplier_provider_groups", "active = FALSE AND inactive_at < $1", now.AddDate(0, 0, -policy.InactiveGroupDays), &counts.Groups},
		{"supplier_account_health_history", "checked_at < $1", now.AddDate(0, 0, -policy.AccountHealthHistoryRetentionDays), &counts.AccountHealthHistory},
		// 认证审计与监控样本是排障用的明细流水：同步任务每次调用上游都会各写一条，
		// 单机实测分别约 5.6 万行/天、2.1 万行/天，不设保留期会无限增长。
		// 两者都只被页面当历史明细读，保留期与分组监控快照的 30 天对齐即可。
		{"supplier_provider_auth_events", "created_at < $1", now.AddDate(0, 0, -policy.AuthEventRetentionDays), &counts.AuthEvents},
		{"supplier_provider_monitor_samples", "checked_at < $1", now.AddDate(0, 0, -policy.MonitorSampleRetentionDays), &counts.MonitorSamples},
		// key 级成本日表按「账号 × 天」累积，与 supplier_provider_daily_stats 同为日统计口径，
		// 共用 daily_stat_retention_days（默认 365 天）。漏掉这张表会随账号数线性增长下去。
		{"supplier_provider_account_cost_daily", "stat_date < $1", now.AddDate(0, 0, -policy.DailyStatRetentionDays), &counts.AccountCosts},
	}
	for _, spec := range cleanupSpecs {
		for {
			if err := ctx.Err(); err != nil {
				return counts, err
			}
			query := fmt.Sprintf(`
WITH target AS (
  SELECT id FROM %s WHERE %s ORDER BY id ASC LIMIT $2
)
DELETE FROM %s WHERE id IN (SELECT id FROM target)`, spec.table, spec.where, spec.table)
			result, err := r.db.ExecContext(ctx, query, spec.cutoff, batchSize)
			if err != nil {
				return counts, fmt.Errorf("cleanup %s: %w", spec.table, err)
			}
			affected, _ := result.RowsAffected()
			*spec.recipient += int(affected)
			if affected < int64(batchSize) {
				break
			}
		}
	}
	return counts, nil
}

func supplierProviderDataWhere(alias string, params service.SupplierProviderDataListParams) (string, []any) {
	conditions := []string{"p.deleted_at IS NULL"}
	args := make([]any, 0, 3)
	if params.ProviderID > 0 {
		args = append(args, params.ProviderID)
		conditions = append(conditions, fmt.Sprintf("%s.provider_id = $%d", alias, len(args)))
	}
	if params.Active != nil {
		args = append(args, *params.Active)
		conditions = append(conditions, fmt.Sprintf("%s.active = $%d", alias, len(args)))
	}
	if params.ProviderEnabled != nil {
		args = append(args, *params.ProviderEnabled)
		conditions = append(conditions, fmt.Sprintf("p.enabled = $%d", len(args)))
	}
	if search := strings.TrimSpace(params.Search); search != "" {
		args = append(args, "%"+search+"%")
		conditions = append(conditions, supplierProviderNameOrKeySearchCondition(alias, len(args)))
	}
	return strings.Join(conditions, " AND "), args
}

// supplierProviderNameOrKeySearchCondition 生成「上游名称 或 上游 Key」的模糊匹配条件。
// 单独抽出来是因为账号列表要把它和「本地账号」的搜索条件合并成一条 OR（见 supplierProviderAccountWhere）。
func supplierProviderNameOrKeySearchCondition(alias string, placeholder int) string {
	return fmt.Sprintf("(%s.name ILIKE $%d OR %s.upstream_%s_key ILIKE $%d)",
		alias, placeholder, alias, supplierProviderDataKeyName(alias), placeholder)
}

// supplierProviderAccountLocalNameSearchCondition 让搜索框也能按列表里那一列「本地账号」过滤
// （用户输入的是自己在页面上看得见的本地账号名，例如「皓悦-福利-Codex高并发」里的「皓悦」）。
//
// 判据与列表那一列同源：优先用持久化绑定 a.local_account_id，绑定账号被软删时才退回
// 「按上游当前名唯一匹配」。只按名字匹配的话，上游改名、本地名还没对齐的那段时间里，
// 这一行会从所有按名字的搜索里消失 —— 而列表上它明明显示「已匹配」。
//
// 不再额外要求「恰好匹配到一个本地账号」：这条约束已经内建在判据里（绑定只指向一个账号，
// 退回名字匹配时也要求 COUNT(*) = 1），外层再判一次会让「绑定存在但名字同时命中多个」的行搜不到。
func supplierProviderAccountLocalNameSearchCondition(placeholder int) string {
	return fmt.Sprintf(`EXISTS (
  SELECT 1
  FROM accounts local_account
  WHERE local_account.deleted_at IS NULL
    AND %s
    AND local_account.name ILIKE $%d
)`,
		supplierProviderAccountBoundLocalAccountCondition("local_account", "a"),
		placeholder)
}

// normalizeSupplierAccountStatusFilter 仅允许统一后的上游密钥状态，非法值视为不筛选。
func normalizeSupplierAccountStatusFilter(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "active", "disabled", "expired", "quota_exhausted", "unknown":
		return strings.ToLower(strings.TrimSpace(status))
	default:
		return ""
	}
}

func supplierProviderAccountWhere(params service.SupplierProviderDataListParams) (string, []any) {
	// 账号列表的搜索要多覆盖一列「本地账号」（页面就在那一列上展示匹配结果），
	// 所以基类那条上游名/Key 的条件不在这里生成，改由下面合成一条 OR。
	// 若两处各生成一条 AND 起来，语义会变成「上游名命中 且 本地账号名命中」，等于什么都搜不到。
	baseParams := params
	baseParams.Search = ""
	where, args := supplierProviderDataWhere("a", baseParams)
	conditions := []string{where}
	if search := strings.TrimSpace(params.Search); search != "" {
		args = append(args, "%"+search+"%")
		conditions = append(conditions, fmt.Sprintf("(%s OR %s)",
			supplierProviderNameOrKeySearchCondition("a", len(args)),
			supplierProviderAccountLocalNameSearchCondition(len(args))))
	}
	if status := normalizeSupplierAccountStatusFilter(params.Status); status != "" {
		args = append(args, status)
		conditions = append(conditions, fmt.Sprintf("LOWER(a.status) = $%d", len(args)))
	}
	if params.GroupID > 0 {
		args = append(args, params.GroupID)
		// 分组筛选必须和列表「本地账号」列同源：优先用持久化绑定 a.local_account_id。
		// 名字匹配判据全部由上游当前名派生，上游一改名（如 JUHE365 把「Kiro 90缓」改成
		// 「Kiro 有缓」）整行就会从按名字的筛选里消失，而列表上它仍显示「已匹配」。
		conditions = append(conditions, fmt.Sprintf(`EXISTS (
SELECT 1
FROM accounts local_account
JOIN account_groups account_group
  ON account_group.account_id = local_account.id
 AND account_group.group_id = $%d
JOIN groups local_group
  ON local_group.id = account_group.group_id
 AND local_group.deleted_at IS NULL
WHERE local_account.deleted_at IS NULL
  AND %s
)`, len(args), supplierProviderAccountBoundLocalAccountCondition("local_account", "a")))
	}
	if platform := strings.TrimSpace(params.Platform); platform != "" {
		args = append(args, platform)
		// 平台同样优先取持久化绑定的本地账号：上游改名后名字判据失效，
		// 只按名字匹配会让这一行的平台退化成「分组映射」（往往为空），
		// 于是列表上明明显示 anthropic、按平台却筛不到。
		conditions = append(conditions, fmt.Sprintf(`COALESCE(
(
  SELECT CASE
    WHEN COUNT(*) = 1 THEN MAX(COALESCE(NULLIF(platform_override.platform, ''), local_account.platform))
  END
  FROM accounts local_account
  LEFT JOIN supplier_local_account_platform_overrides platform_override
    ON platform_override.local_account_id = local_account.id
  WHERE local_account.deleted_at IS NULL
    AND %s
), (
  SELECT local_group.platform
  FROM supplier_provider_groups mapped_group
  JOIN groups local_group ON local_group.id = mapped_group.local_group_id AND local_group.deleted_at IS NULL
  WHERE mapped_group.provider_id = a.provider_id
    AND mapped_group.upstream_group_key = a.group_key
  LIMIT 1
), '') = $%d`, supplierProviderAccountBoundLocalAccountCondition("local_account", "a"), len(args)))
	}
	if len(params.Models) > 0 {
		args = append(args, pq.Array(params.Models))
		// 与 GroupID 同一个口径：只认「恰好匹配到一个本地账号」的行。模型白名单挂在本地账号上，
		// 匹配冲突（match_count > 1）时无法确定用哪份白名单，因此一并排除，而不是取其中一个。
		conditions = append(conditions, fmt.Sprintf(`EXISTS (
SELECT 1
FROM accounts local_account
WHERE local_account.deleted_at IS NULL
  AND %s
  AND (
    SELECT COUNT(*)
    FROM accounts candidate
    WHERE candidate.deleted_at IS NULL
      AND %s
  ) = 1
  AND %s
)`,
			supplierProviderLocalAccountMatchCondition("local_account.name", "a.name"),
			supplierProviderLocalAccountMatchCondition("candidate.name", "a.name"),
			supplierProviderAccountModelSupportCondition("local_account.credentials", len(args))))
	}
	return strings.Join(conditions, " AND "), args
}

// supplierProviderAccountModelSupportCondition 生成「账号的模型白名单同时支持全部待筛模型」的 SQL 条件。
//
// 口径对齐 service.Account.IsModelSupported：
//   - 白名单缺失、为空、或根本不是对象（脏数据）⇒ 视为未配置 ⇒ 放行所有模型；
//   - 键精确匹配，或以 `*` 结尾时按前缀匹配（同 matchAntigravityWildcard，只支持末尾一个 *）。
//
// ⚠️ 有两处平台特例没有复刻：OpenAI OAuth 与 DeepSeek 在「空映射」下仍会拒绝不属于本厂的模型名。
// 要复刻就得把平台内置白名单也搬进 SQL，代价大于收益 —— 本条件是筛选器，不是调度判据。
//
// credentialsSQL 是取 credentials 的表达式（如 local_account.credentials）；
// argIndex 是模型名数组参数在这条查询里的占位符序号。
func supplierProviderAccountModelSupportCondition(credentialsSQL string, argIndex int) string {
	mapping := credentialsSQL + "->'model_mapping'"
	return fmt.Sprintf(`(
  COALESCE(jsonb_typeof(%s), '') <> 'object'
  OR %s = '{}'::jsonb
  OR NOT EXISTS (
    SELECT 1
    FROM unnest($%d::text[]) AS requested_model(model_id)
    WHERE NOT EXISTS (
      SELECT 1
      FROM jsonb_object_keys(%s) AS mapping_key(pattern)
      WHERE mapping_key.pattern = requested_model.model_id
         OR (
           right(mapping_key.pattern, 1) = '*'
           AND left(requested_model.model_id, char_length(mapping_key.pattern) - 1)
             = left(mapping_key.pattern, char_length(mapping_key.pattern) - 1)
         )
    )
  )
)`, mapping, mapping, argIndex, mapping)
}

func supplierProviderGroupBaseWhere(params service.SupplierProviderDataListParams) (string, []any) {
	where, args := supplierProviderDataWhere("g", params)
	conditions := []string{where}
	if platform := strings.TrimSpace(params.Platform); platform != "" {
		args = append(args, platform)
		conditions = append(conditions, fmt.Sprintf("%s = $%d", supplierProviderGroupEffectivePlatformExpr, len(args)))
	}
	return strings.Join(conditions, " AND "), args
}

func supplierProviderGroupListWhere(params service.SupplierProviderDataListParams) (string, []any) {
	where, args := supplierProviderGroupBaseWhere(params)
	conditions := []string{where}

	switch strings.TrimSpace(params.MatchStatus) {
	case "linked":
		conditions = append(conditions, "g.local_group_id IS NOT NULL")
	case "unlinked":
		conditions = append(conditions, "g.local_group_id IS NULL")
	case service.AutoMatchStatusAutoMatched:
		conditions = append(conditions, "g.local_group_id IS NOT NULL AND g.auto_match_status = 'auto_matched'")
	case service.AutoMatchStatusManual:
		conditions = append(conditions, "g.local_group_id IS NOT NULL AND g.auto_match_status = 'manual'")
	case service.AutoMatchStatusAmbiguous:
		conditions = append(conditions, "g.local_group_id IS NULL AND g.auto_match_status = 'ambiguous'")
	case "ignored":
		conditions = append(conditions, "g.auto_match_ignored = TRUE")
	case "name_changed":
		conditions = append(conditions, "g.name_change_pending = TRUE")
	}

	if keyStatusCondition := supplierProviderGroupKeyStatusCondition(params.KeyStatus); keyStatusCondition != "" {
		conditions = append(conditions, keyStatusCondition)
	}

	validRateCondition := "g.local_group_id IS NOT NULL AND COALESCE(lg.status, '') <> 'inactive' AND g.rate_multiplier > 0 AND lg.rate_multiplier > 0"
	switch strings.TrimSpace(params.RateStatus) {
	case "normal":
		conditions = append(conditions, validRateCondition+" AND lg.rate_multiplier >= g.rate_multiplier * 1.1")
	case "low":
		conditions = append(conditions, validRateCondition+" AND lg.rate_multiplier > g.rate_multiplier + 0.000000001 AND lg.rate_multiplier < g.rate_multiplier * 1.1")
	case "equal":
		conditions = append(conditions, validRateCondition+" AND ABS(lg.rate_multiplier - g.rate_multiplier) <= 0.000000001")
	case "inverted":
		conditions = append(conditions, validRateCondition+" AND lg.rate_multiplier < g.rate_multiplier - 0.000000001")
	case "inactive":
		conditions = append(conditions, "g.local_group_id IS NOT NULL AND COALESCE(lg.status, '') = 'inactive'")
	case "invalid":
		conditions = append(conditions, "g.local_group_id IS NOT NULL AND COALESCE(lg.status, '') <> 'inactive' AND (g.rate_multiplier <= 0 OR lg.rate_multiplier IS NULL OR lg.rate_multiplier <= 0)")
	}

	return strings.Join(conditions, " AND "), args
}

func supplierProviderGroupKeyStatusCondition(status string) string {
	activeKeyExists := `EXISTS (
  SELECT 1
  FROM supplier_provider_accounts key_account
  WHERE key_account.provider_id = g.provider_id
    AND key_account.group_key = g.upstream_group_key
    AND key_account.active = TRUE
)`
	// 账号同步状态可能来自单阶段 accounts 同步，也可能来自全量 all 同步（其首个阶段即账号同步）。
	// 两者都纳入，避免只跑全量同步的环境里 key_status=not_created 恒为空。
	lastAccountSyncStatus := `COALESCE((
  SELECT account_sync.status
  FROM supplier_provider_sync_runs account_sync
  WHERE account_sync.provider_id = g.provider_id
    AND account_sync.sync_scope IN ('accounts', 'all')
  ORDER BY account_sync.started_at DESC, account_sync.id DESC
  LIMIT 1
), 'never')`

	switch strings.ToLower(strings.TrimSpace(status)) {
	case "created":
		return activeKeyExists
	case "not_created":
		return "NOT " + activeKeyExists + " AND " + lastAccountSyncStatus + " IN ('success', 'partial')"
	case "unknown":
		return "NOT " + activeKeyExists + " AND " + lastAccountSyncStatus + " NOT IN ('success', 'partial')"
	default:
		return ""
	}
}

func supplierProviderGroupHasListFilters(params service.SupplierProviderDataListParams) bool {
	return strings.TrimSpace(params.MatchStatus) != "" || strings.TrimSpace(params.RateStatus) != "" || supplierProviderGroupKeyStatusCondition(params.KeyStatus) != ""
}

func supplierProviderAccountOrderBy(params service.SupplierProviderDataListParams) string {
	sortBy := strings.TrimSpace(params.SortBy)
	direction := "ASC"
	if strings.EqualFold(strings.TrimSpace(params.SortOrder), "desc") {
		direction = "DESC"
	}

	var expression string
	var nullsLast bool
	switch sortBy {
	case "provider_name":
		expression = "LOWER(p.name)"
	case "upstream_account_key":
		return fmt.Sprintf("LOWER(a.name) %s, LOWER(a.upstream_account_key) %s, a.id ASC", direction, direction)
	case "upstream_account_status":
		expression = "LOWER(a.status)"
	case "local_account_name":
		expression = "LOWER(matched_account.name)"
		nullsLast = true
	case "local_account_priority":
		expression = "matched_account.priority"
		nullsLast = true
	case "rate_multiplier":
		expression = "a.rate_multiplier"
	case "local_account_status":
		expression = "LOWER(matched_account.status)"
		nullsLast = true
	case "local_account_schedulable":
		expression = "matched_account.schedulable"
		nullsLast = true
	case "local_account_last_test_status":
		expression = "LOWER(NULLIF(matched_account.extra->>'last_test_status', ''))"
		nullsLast = true
	case "local_account_last_tested_at":
		expression = "NULLIF(matched_account.extra->>'last_tested_at', '')"
		nullsLast = true
	case "supplier_current_balance":
		expression = "COALESCE(runtime.current_balance, 0)"
	case "supplier_today_cost":
		expression = "COALESCE(runtime.today_cost, 0)"
	default:
		return "a.active DESC, a.last_seen_at DESC, a.id ASC"
	}

	nulls := ""
	if nullsLast {
		nulls = " NULLS LAST"
	}
	return fmt.Sprintf("%s %s%s, a.id ASC", expression, direction, nulls)
}

func supplierProviderGroupOrderBy(params service.SupplierProviderDataListParams) string {
	sortBy := strings.TrimSpace(params.SortBy)
	direction := "ASC"
	if strings.EqualFold(strings.TrimSpace(params.SortOrder), "desc") {
		direction = "DESC"
	}

	var expression string
	switch sortBy {
	case "provider_name":
		expression = "LOWER(p.name)"
	case "name":
		expression = "LOWER(g.name)"
	case "rate_multiplier":
		expression = "g.rate_multiplier"
	case "local_group_name":
		expression = "LOWER(lg.name)"
	case "local_rate_multiplier":
		expression = "lg.rate_multiplier"
	case "account_count":
		expression = "COALESCE(COUNT(a.id) FILTER (WHERE a.active = TRUE), 0)"
	default:
		return "g.active DESC, g.last_seen_at DESC, g.id ASC"
	}

	if sortBy == "local_group_name" || sortBy == "local_rate_multiplier" {
		return fmt.Sprintf("%s %s NULLS LAST, g.id ASC", expression, direction)
	}
	return fmt.Sprintf("%s %s, g.id ASC", expression, direction)
}

func supplierProviderDataKeyName(alias string) string {
	if alias == "g" {
		return "group"
	}
	return "account"
}

func normalizeSupplierProviderDataListParams(params service.SupplierProviderDataListParams) service.SupplierProviderDataListParams {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 200 {
		params.PageSize = 50
	}
	params.Models = normalizeSupplierProviderModelFilters(params.Models)
	return params
}

// normalizeSupplierProviderModelFilters 去空白、去空项、保序去重。
// 模型名按原样比较（不折叠大小写）—— IsModelSupported 的键匹配是大小写敏感的，
// 折叠会把两个不同的白名单键误并成一个。
func normalizeSupplierProviderModelFilters(models []string) []string {
	if len(models) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(models))
	out := make([]string, 0, len(models))
	for _, model := range models {
		model = strings.TrimSpace(model)
		if model == "" {
			continue
		}
		if _, ok := seen[model]; ok {
			continue
		}
		seen[model] = struct{}{}
		out = append(out, model)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func normalizeSupplierProviderMonitorTargetListParams(params service.SupplierProviderMonitorTargetListParams) service.SupplierProviderMonitorTargetListParams {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 200 {
		params.PageSize = 50
	}
	params.Search = strings.TrimSpace(params.Search)
	params.Sort = strings.ToLower(strings.TrimSpace(params.Sort))
	if _, ok := supplierProviderMonitorTargetSortColumns[params.Sort]; !ok {
		params.Sort = ""
	}
	if strings.ToLower(strings.TrimSpace(params.Order)) == "desc" {
		params.Order = "DESC"
	} else {
		params.Order = "ASC"
	}
	return params
}

// supplierProviderMonitorTargetBindingRank 让未绑定的监控项排在前面，它们才是待处理的。
const supplierProviderMonitorTargetBindingRank = "CASE WHEN local_account.id IS NULL THEN 0 ELSE 1 END"

var supplierProviderMonitorTargetSortColumns = map[string]string{
	service.SupplierProviderMonitorTargetSortProvider:     "p.name",
	service.SupplierProviderMonitorTargetSortMonitorName:  "t.monitor_name",
	service.SupplierProviderMonitorTargetSortBinding:      supplierProviderMonitorTargetBindingRank,
	service.SupplierProviderMonitorTargetSortAvailability: "t.availability_7d",
	service.SupplierProviderMonitorTargetSortLastSeen:     "t.last_seen_at",
}

// supplierProviderMonitorTargetOrderBy 默认把同一供应商的监控项聚在一起、未绑定的排在前面，
// 这样相邻行才有关联；显式排序时仍拼上默认序做稳定分页的 tiebreaker。
// params 必须已经过 normalize，Sort 只可能是白名单内的键。
func supplierProviderMonitorTargetOrderBy(params service.SupplierProviderMonitorTargetListParams) string {
	groupedOrder := "p.name ASC, " + supplierProviderMonitorTargetBindingRank + " ASC, t.monitor_name ASC, t.id ASC"
	column, ok := supplierProviderMonitorTargetSortColumns[params.Sort]
	if !ok {
		return groupedOrder
	}
	// NULLS LAST 让「上游没上报可用率」的行始终沉底，而不是在 DESC 时冒到最前面。
	return column + " " + params.Order + " NULLS LAST, " + groupedOrder
}

func normalizeSupplierBindableLocalAccountListParams(params service.SupplierBindableLocalAccountListParams) service.SupplierBindableLocalAccountListParams {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 200 {
		params.PageSize = 50
	}
	params.Platform = strings.ToLower(strings.TrimSpace(params.Platform))
	params.Search = strings.TrimSpace(params.Search)
	return params
}

func supplierStatDate(seenAt time.Time) time.Time {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("Asia/Shanghai", 8*60*60)
	}
	local := seenAt.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
}

func normalizeSupplierProviderMonitorStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "operational", service.SupplierAccountHealthGuardStatusHealthy:
		return service.SupplierAccountHealthGuardStatusHealthy
	case "degraded", service.SupplierAccountHealthGuardStatusSlow:
		return service.SupplierAccountHealthGuardStatusSlow
	case "error", service.SupplierAccountHealthGuardStatusFailed:
		return service.SupplierAccountHealthGuardStatusFailed
	default:
		return service.SupplierAccountHealthGuardStatusUnavailable
	}
}

type supplierProviderAccountScanner interface{ Scan(dest ...any) error }

type supplierProviderMonitorTargetScanner interface{ Scan(dest ...any) error }

func scanSupplierProviderMonitorTarget(scanner supplierProviderMonitorTargetScanner) (service.SupplierProviderMonitorTarget, error) {
	var item service.SupplierProviderMonitorTarget
	var bindingGroupsJSON []byte
	var availability sql.NullFloat64
	var inactiveAt sql.NullTime
	if err := scanner.Scan(&item.ID, &item.ProviderID, &item.ProviderName, &item.ProviderEnabled,
		&item.MonitorKey, &item.MonitorName, &item.MonitorProvider,
		&item.PrimaryModel, &availability, &item.Active, &item.LastSeenAt, &inactiveAt,
		&item.LocalAccountID, &item.LocalAccountName, &bindingGroupsJSON); err != nil {
		return service.SupplierProviderMonitorTarget{}, err
	}
	if availability.Valid {
		value := availability.Float64
		item.Availability7D = &value
	}
	if inactiveAt.Valid {
		value := inactiveAt.Time
		item.InactiveAt = &value
	}
	if err := json.Unmarshal(bindingGroupsJSON, &item.BindingGroups); err != nil {
		return service.SupplierProviderMonitorTarget{}, fmt.Errorf("decode supplier provider monitor target binding groups: %w", err)
	}
	return item, nil
}

func scanSupplierProviderAccount(scanner supplierProviderAccountScanner) (service.SupplierProviderAccount, error) {
	var item service.SupplierProviderAccount
	var inactiveAt sql.NullTime
	var localAccountID sql.NullInt64
	var suspectedLocalAccountID sql.NullInt64
	var localAccountPriority sql.NullInt64
	var localAccountSchedulable sql.NullBool
	var bindingGroupsJSON []byte
	var groupRecordID sql.NullInt64
	var supplierEstimatedDays sql.NullFloat64
	// 只有当行匹配到本地账号时才统计本地花费：未匹配的行没有归属账号，
	// 返回 NULL 让前端显示「—」，而不是 0 让人误读成「这个账号今天没花钱」。
	var localCostToday sql.NullFloat64
	var upstreamCostToday sql.NullFloat64
	var subscriptionRealCostToday sql.NullFloat64
	err := scanner.Scan(&item.ID, &item.ProviderID, &item.ProviderName, &item.UpstreamKey,
		&item.Name, &item.Status, &item.GroupKey, &item.GroupName, &item.Platform, &item.GroupStatus, &item.RateMultiplier,
		&item.RawStatus, &item.Active, &item.LastSeenAt, &inactiveAt,
		&item.LocalAccountMatchStatus, &item.LocalAccountMatchCount,
		&item.AutoMatchStatus, &item.MatchedUpstreamName, &item.NameChangePending,
		&suspectedLocalAccountID, &item.SuspectedLocalAccountName,
		&localAccountID, &item.LocalAccountName, &item.LocalAccountPlatform, &item.LocalAccountType, &item.PlatformOverride, &item.EffectivePlatform, &localAccountPriority,
		&item.LocalAccountStatus, &localAccountSchedulable,
		&item.LocalAccountLastTestStatus,
		&item.LocalAccountLastTestedAt,
		&item.LocalAccountLastTestError,
		&item.LocalAccountLastTestLatencyMs,
		&item.LocalAccountHealthGuardLastCheckedAt,
		&item.LocalAccountHealthGuardFailureCount,
		&item.LocalAccountHealthGuardHealthyCount,
		&item.LocalAccountRecentHealthSampleCount,
		&item.LocalAccountRecentHealthSuccessCount,
		&item.LocalAccountRecentHealthAvgLatencyMs,
		&bindingGroupsJSON,
		&item.SupplierCurrentBalance, &item.SupplierTodayCost,
		&supplierEstimatedDays,
		&groupRecordID, &item.GroupRecordDeleteEligible,
		&item.Remark,
		&item.LocalAccountNotes,
		&localCostToday,
		&upstreamCostToday,
		&subscriptionRealCostToday)
	if err != nil {
		return service.SupplierProviderAccount{}, err
	}
	if localCostToday.Valid {
		value := localCostToday.Float64
		item.LocalCost = &value
	}
	if upstreamCostToday.Valid {
		value := upstreamCostToday.Float64
		item.UpstreamCost = &value
	}
	if subscriptionRealCostToday.Valid {
		value := subscriptionRealCostToday.Float64
		item.SubscriptionRealCost = &value
	}
	if supplierEstimatedDays.Valid {
		value := supplierEstimatedDays.Float64
		item.SupplierEstimatedDays = &value
	}
	if inactiveAt.Valid {
		item.InactiveAt = &inactiveAt.Time
	}
	if localAccountID.Valid {
		value := localAccountID.Int64
		item.LocalAccountID = &value
	}
	if suspectedLocalAccountID.Valid {
		value := suspectedLocalAccountID.Int64
		item.SuspectedLocalAccountID = &value
	}
	if localAccountPriority.Valid {
		value := int(localAccountPriority.Int64)
		item.LocalAccountPriority = &value
	}
	if localAccountSchedulable.Valid {
		value := localAccountSchedulable.Bool
		item.LocalAccountSchedulable = &value
	}
	if groupRecordID.Valid {
		value := groupRecordID.Int64
		item.GroupRecordID = &value
	}
	if err := json.Unmarshal(bindingGroupsJSON, &item.BindingGroups); err != nil {
		return service.SupplierProviderAccount{}, fmt.Errorf("decode supplier provider account binding groups: %w", err)
	}
	item.AccountRecordDeleteEligible = true
	return item, nil
}

type supplierProviderGroupScanner interface{ Scan(dest ...any) error }

func supplierProviderGroupKeyStatus(keySyncStatus string, activeKeyCount int) string {
	if activeKeyCount > 0 {
		return "created"
	}
	switch strings.ToLower(strings.TrimSpace(keySyncStatus)) {
	case service.SupplierSyncStatusSuccess, service.SupplierSyncStatusPartial:
		return "not_created"
	default:
		return "unknown"
	}
}

func scanSupplierProviderGroup(scanner supplierProviderGroupScanner) (service.SupplierProviderGroup, error) {
	var item service.SupplierProviderGroup
	var localGroupRateGuardGroupID sql.NullInt64
	var localAccountID sql.NullInt64
	var rateGuardLastSnapshotAt, rateGuardLastCheckedAt, lastGroupSyncAt, inactiveAt sql.NullTime
	err := scanner.Scan(&item.ID, &item.ProviderID, &item.ProviderName, &item.UpstreamKey,
		&item.Name, &item.UpstreamPlatform, &item.RateMultiplier, &item.RawStatus, &item.Active,
		&item.LocalGroupID, &item.LocalGroupName, &item.LocalGroupPlatform,
		&item.PlatformOverride, &item.EffectivePlatform,
		&item.LocalRateMultiplier, &item.LocalGroupStatus,
		&item.AutoMatchIgnored, &item.AutoMatchStatus, &item.MatchedUpstreamName,
		&item.NameChangePending,
		&item.RateGuardSelected, &item.RateGuardEnabled, &item.RateGuardSelectionMode,
		&rateGuardLastSnapshotAt, &rateGuardLastCheckedAt,
		&item.GroupSyncStatus, &lastGroupSyncAt,
		&item.LocalGroupActiveMappingCount, &localGroupRateGuardGroupID,
		&item.LocalGroupRateGuardGroupName, &item.LocalGroupRateGuardProviderName,
		&item.AccountCount, &item.LastSeenAt, &inactiveAt,
		&item.KeySyncStatus,
		&item.LocalAccountMatchStatus, &item.LocalAccountMatchCount,
		&localAccountID, &item.LocalAccountName, &item.LocalAccountStatus)
	if err != nil {
		return service.SupplierProviderGroup{}, err
	}
	if localAccountID.Valid {
		item.LocalAccountID = &localAccountID.Int64
	}
	if inactiveAt.Valid {
		item.InactiveAt = &inactiveAt.Time
	}
	if rateGuardLastSnapshotAt.Valid {
		item.RateGuardLastSnapshotAt = &rateGuardLastSnapshotAt.Time
	}
	if rateGuardLastCheckedAt.Valid {
		item.RateGuardLastCheckedAt = &rateGuardLastCheckedAt.Time
	}
	if lastGroupSyncAt.Valid {
		item.LastGroupSyncAt = &lastGroupSyncAt.Time
	}
	if localGroupRateGuardGroupID.Valid {
		item.LocalGroupRateGuardGroupID = &localGroupRateGuardGroupID.Int64
	}
	item.KeyStatus = supplierProviderGroupKeyStatus(item.KeySyncStatus, item.AccountCount)
	return item, nil
}

func scanSupplierProviderGroupAutoMatch(scanner supplierProviderGroupScanner) (service.SupplierProviderGroup, error) {
	var item service.SupplierProviderGroup
	var inactiveAt sql.NullTime
	err := scanner.Scan(
		&item.ID, &item.ProviderID, &item.ProviderName, &item.UpstreamKey, &item.Name,
		&item.RateMultiplier, &item.RawStatus, &item.Active, &item.LocalGroupID,
		&item.AutoMatchIgnored, &item.AutoMatchStatus, &item.MatchedUpstreamName,
		&item.NameChangePending, &item.LastSeenAt, &inactiveAt,
	)
	if err != nil {
		return service.SupplierProviderGroup{}, err
	}
	if inactiveAt.Valid {
		item.InactiveAt = &inactiveAt.Time
	}
	return item, nil
}

func scanSupplierProviderGroupGuard(scanner supplierProviderGroupScanner) (service.SupplierProviderGroup, error) {
	var item service.SupplierProviderGroup
	var inactiveAt sql.NullTime
	err := scanner.Scan(
		&item.ID, &item.ProviderID, &item.ProviderName, &item.UpstreamKey, &item.Name,
		&item.RateMultiplier, &item.RawStatus, &item.Active, &item.LocalGroupID,
		&item.AutoMatchIgnored, &item.AutoMatchStatus, &item.MatchedUpstreamName,
		&item.NameChangePending, &item.RateGuardSelected, &item.RateGuardEnabled, &item.RateGuardSelectionMode,
		&item.LastSeenAt, &inactiveAt,
	)
	if err != nil {
		return service.SupplierProviderGroup{}, err
	}
	if inactiveAt.Valid {
		item.InactiveAt = &inactiveAt.Time
	}
	return item, nil
}

func (r *supplierProviderDataRepository) IsUniqueMatchedLocalAccount(ctx context.Context, localAccountID int64) (bool, error) {
	if localAccountID <= 0 {
		return false, fmt.Errorf("local account id must be positive")
	}
	var matched bool
	query := `
SELECT EXISTS (
  SELECT 1
  FROM supplier_provider_accounts a
  JOIN supplier_providers p ON p.id = a.provider_id
  WHERE p.deleted_at IS NULL
    AND (
      SELECT COUNT(*)
      FROM accounts local_account
      WHERE local_account.deleted_at IS NULL
        AND %s
    ) = 1
    AND (
      SELECT MIN(local_account.id)
      FROM accounts local_account
      WHERE local_account.deleted_at IS NULL
        AND %s
    ) = $1
)`
	query = fmt.Sprintf(query, supplierProviderLocalAccountMatchCondition("local_account.name", "a.name"), supplierProviderLocalAccountMatchCondition("local_account.name", "a.name"))
	err := r.db.QueryRowContext(ctx, query, localAccountID).Scan(&matched)
	if err != nil {
		return false, fmt.Errorf("check supplier local account match: %w", err)
	}
	return matched, nil
}

// supplierProviderAccountBoundLocalAccountCondition 生成「这一行对应哪个本地账号」的判据，
// 与列表里 matched_account 的取值完全同源：优先用持久化绑定 a.local_account_id
// （由同步后的 ReconcileAccountLocalMappings 写入，上游改名不会失效），只有绑定的本地账号
// 已被软删时才退回「按上游当前名唯一匹配」。
//
// 存在的意义：分组这类筛选原先只按名字匹配，而名字判据全部由上游「当前名」派生 ——
// 上游一改名，整行就会从筛选结果里消失，页面上却仍显示「已匹配某个本地账号」。
//
// localAccountAlias 是调用方子查询里本地账号的别名，upstreamAlias 是 supplier_provider_accounts 的别名。
func supplierProviderAccountBoundLocalAccountCondition(localAccountAlias, upstreamAlias string) string {
	return fmt.Sprintf(`(%s.id = %s.local_account_id OR (
  NOT EXISTS (
    SELECT 1 FROM accounts bound_probe
    WHERE bound_probe.id = %s.local_account_id
      AND bound_probe.deleted_at IS NULL
  )
  AND %s
  AND (
    SELECT COUNT(*)
    FROM accounts candidate
    WHERE candidate.deleted_at IS NULL
      AND %s
  ) = 1
))`,
		localAccountAlias, upstreamAlias, upstreamAlias,
		supplierProviderLocalAccountMatchCondition(localAccountAlias+".name", upstreamAlias+".name"),
		supplierProviderLocalAccountMatchCondition("candidate.name", upstreamAlias+".name"))
}

func supplierProviderLocalAccountMatchCondition(localAccountNameSQL, upstreamAccountNameSQL string) string {
	normalize := supplierProviderLocalAccountNormalizeSQL
	reorderedUpstreamName := supplierProviderReorderedAccountNameAliasSQL(upstreamAccountNameSQL)
	prefix := normalize("COALESCE(p.account_name_prefix, '')")
	providerName := normalize("COALESCE(p.name, '')")
	return fmt.Sprintf(`%s IN (
  %s,
  %s || %s,
  %s,
  %s,
  %s,
  %s || %s
)`, normalize(localAccountNameSQL),
		normalize("COALESCE(p.account_name_prefix, '') || "+upstreamAccountNameSQL),
		prefix, reorderedUpstreamName,
		normalize(upstreamAccountNameSQL),
		reorderedUpstreamName,
		normalize("COALESCE(p.name, '') || '-' || "+upstreamAccountNameSQL),
		providerName, reorderedUpstreamName)
}

// supplierProviderGroupLocalAccountMatchCondition 判断本地账号名是否符合某个上游分组的命名规则。
// 规则与「上游账号 → 本地账号」匹配完全同源（supplierProviderLocalAccountMatchCondition）：
// 同一供应商前缀、供应商名、去符号归一化、前后缀调序都算命中。
// 上游分组通常以分组名当密钥名，但也可能按上游分组 key 命名本地账号，两个候选名都覆盖。
func supplierProviderGroupLocalAccountMatchCondition(localAccountNameSQL string) string {
	groupName := "COALESCE(NULLIF(BTRIM(g.name), ''), COALESCE(BTRIM(g.upstream_group_key), ''))"
	groupKey := "COALESCE(BTRIM(g.upstream_group_key), '')"
	return fmt.Sprintf(`(
  (BTRIM(COALESCE(g.name, '')) <> '' AND %s)
  OR (BTRIM(COALESCE(g.upstream_group_key, '')) <> '' AND %s)
)`,
		supplierProviderLocalAccountMatchCondition(localAccountNameSQL, groupName),
		supplierProviderLocalAccountMatchCondition(localAccountNameSQL, groupKey))
}

func supplierProviderLocalAccountNormalizeSQL(value string) string {
	return fmt.Sprintf("regexp_replace(lower(%s), '[^[:alnum:]]', '', 'g')", value)
}

func supplierProviderReorderedAccountNameAliasSQL(value string) string {
	normalized := supplierProviderLocalAccountNormalizeSQL(value)
	return fmt.Sprintf(`CASE
  WHEN %s ~ '^[^a-z0-9]+[a-z]+[0-9]*$'
    THEN regexp_replace(%s, '^([^a-z0-9]+)([a-z]+)([0-9]*)$', '\2\1\3')
  WHEN %s ~ '^[a-z]+[^a-z0-9]+[0-9]*$'
    THEN regexp_replace(%s, '^([a-z]+)([^a-z0-9]+)([0-9]*)$', '\2\1\3')
  ELSE %s
END`, normalized, normalized, normalized, normalized, normalized)
}

// supplierProviderSuspectedLocalAccountSuffixSQL 取本地账号名归一化后去掉供应商名前缀的剩余部分。
// 例如供应商「2Chat」下的本地账号「2Chat-GPT Plus - 混池」→「gptplus混池」。
// 用 left/substring 而不是正则，是因为归一化只保证去掉非字母数字，中文会被保留，前缀里可能有正则元字符。
func supplierProviderSuspectedLocalAccountSuffixSQL(localAccountNameSQL string) string {
	normalize := supplierProviderLocalAccountNormalizeSQL
	normalizedLocal := normalize(localAccountNameSQL)
	normalizedProvider := normalize("COALESCE(p.name, '')")
	return fmt.Sprintf(
		"CASE WHEN left(%s, length(%s)) = %s THEN substring(%s from length(%s) + 1) ELSE %s END",
		normalizedLocal, normalizedProvider, normalizedProvider, normalizedLocal, normalizedProvider, normalizedLocal)
}

// supplierProviderAccountBoundAccountJoinSQL 把「上游账号 → 本地账号」的持久化绑定接进列表查询。
//
// local_account_id 由同步后的 ReconcileAccountLocalMappings 写入，记的是「首次名字匹配到谁」。
// 它不随上游改名失效（上游的 upstream_account_key 改名不变），所以列表优先用它；绑定的本地账号
// 已被删除时（软删）这里 JOIN 不上，自动退回按名字匹配。
func supplierProviderAccountBoundAccountJoinSQL() string {
	return `LEFT JOIN accounts bound_account
  ON bound_account.id = a.local_account_id
 AND bound_account.deleted_at IS NULL`
}

// supplierProviderAccountNameChangePendingSQL 判断「上游改过密钥名、本地账号名还没对齐」：
// 绑定还在（bound_account 来自 a.local_account_id），但绑定的那个本地账号名已经不满足当前的匹配
// 判据 —— 即上游名变了、本地名没跟上。用户点「快捷改名」把本地名对齐后这个条件自然为假，
// 所以不需要额外的「确认」入口，也不会出现状态漂移。
func supplierProviderAccountNameChangePendingSQL() string {
	return fmt.Sprintf("(bound_account.id IS NOT NULL AND NOT (%s))",
		supplierProviderLocalAccountMatchCondition("bound_account.name", "a.name"))
}

// supplierProviderSuspectedLocalAccountSimilaritySQL 判断「本地账号名去掉供应商前缀后的后缀」与
// 「上游账号名」（两者都已归一化）是否指向同一个账号。
//
// 上游改名的常见形态有两种：① 在原名首尾追加词（Kiro-特价 → Kiro-特价-新版），两边仍互为前缀；
// ② 在原名中间插入或替换词（Kiro-特价 → Kiro Claude-特价），两边都不再互为前缀，但首尾两端都还在。
// 因此除互为前缀外，再补一条「首 2 字符与末 2 字符都相同」。
func supplierProviderSuspectedLocalAccountSimilaritySQL(suffixSQL, normalizedUpstreamSQL string) string {
	return fmt.Sprintf(
		"(%s LIKE %s || '%%' OR %s LIKE %s || '%%' OR (left(%s, 2) = left(%s, 2) AND right(%s, 2) = right(%s, 2)))",
		normalizedUpstreamSQL, suffixSQL,
		suffixSQL, normalizedUpstreamSQL,
		normalizedUpstreamSQL, suffixSQL,
		normalizedUpstreamSQL, suffixSQL)
}

// supplierProviderSuspectedLocalAccountMatchSQL 推导「疑似就是它」的本地账号，供列表页在断链时
// 仍能显示本地账号名、并把「快捷改名」开出来。
//
// 上游账号一改密钥名，supplierProviderLocalAccountMatchCondition 的 6 个候选（全部由上游「当前名」
// 派生）就整体失效，本地旧名必然断链 —— 行变成未匹配、本地账号列空白，而「快捷改名」又挂在
// canManageLocalAccount 下，于是没有任何入口能把本地名对齐回去，形成死锁。
//
// 这里只开一条很窄的通道：该供应商名下「没有被任何上游账号匹配到」的本地账号（下称孤儿）里，
// 名字去掉供应商名前缀后与上游当前名相似（见 supplierProviderSuspectedLocalAccountSimilaritySQL）
// 的那一个。为了不改错账号，同时要求该孤儿「只被当前这一个未匹配的上游账号认领」——
// 若多个未匹配上游都指向同一个孤儿，说明无法确定对应关系，宁可不给。
//
// ⚠️ 判据必须是「孤儿侧唯一」，不能是「该供应商未匹配上游恰好 1 个」：后者会被历史遗留的
// 永久未匹配（本地账号早已删除、根本不存在孤儿，如「GPT-PRO」）整体拖死 —— 只要供应商名下
// 存在 1 个这种残留，再有任何 1 次上游改名，兜底入口就会全部关闭。
func supplierProviderSuspectedLocalAccountMatchSQL() string {
	normalize := supplierProviderLocalAccountNormalizeSQL
	normalizedOrphan := normalize("orphan.name")
	normalizedProvider := normalize("COALESCE(p.name, '')")
	normalizedPrefix := normalize("COALESCE(p.account_name_prefix, '')")
	normalizedUpstream := normalize("a.name")
	suffix := supplierProviderSuspectedLocalAccountSuffixSQL("orphan.name")
	orphanMatch := supplierProviderLocalAccountMatchCondition("orphan.name", "sibling.name")
	claimantMatch := supplierProviderLocalAccountMatchCondition("claimant_match.name", "claimant.name")
	return fmt.Sprintf(`LEFT JOIN LATERAL (
  SELECT COUNT(*) AS orphan_count,
         MIN(orphan.id) AS orphan_id,
         MIN((
           SELECT COUNT(*)
           FROM supplier_provider_accounts claimant
           WHERE claimant.provider_id = a.provider_id
             AND NOT EXISTS (
               SELECT 1 FROM accounts claimant_match
               WHERE claimant_match.deleted_at IS NULL
                 AND %s
             )
             AND %s
         )) AS orphan_claim_count
  FROM accounts orphan
  WHERE local_match.match_count = 0
    AND orphan.deleted_at IS NULL
    AND (%s LIKE %s || '%%' OR (%s <> '' AND %s LIKE %s || '%%'))
    AND NOT EXISTS (
      SELECT 1 FROM supplier_provider_accounts sibling
      WHERE sibling.provider_id = a.provider_id
        AND %s
    )
    AND length(%s) >= 2
    AND %s
) suspected_match ON TRUE
LEFT JOIN accounts suspected_account
  ON suspected_account.id = suspected_match.orphan_id
 AND suspected_match.orphan_count = 1`,
		claimantMatch,
		supplierProviderSuspectedLocalAccountSimilaritySQL(suffix, normalize("claimant.name")),
		normalizedOrphan, normalizedProvider, normalizedPrefix, normalizedOrphan, normalizedPrefix,
		orphanMatch,
		suffix,
		supplierProviderSuspectedLocalAccountSimilaritySQL(suffix, normalizedUpstream))
}

func (r *supplierProviderDataRepository) GetLocalAccountEffectivePlatform(ctx context.Context, localAccountID int64) (string, error) {
	if localAccountID <= 0 {
		return "", fmt.Errorf("local account id must be positive")
	}
	var platform string
	err := r.db.QueryRowContext(ctx, `
SELECT COALESCE(
  NULLIF(platform_override.platform, ''),
  NULLIF(local_account.platform, ''),
  ''
)
FROM accounts local_account
LEFT JOIN supplier_local_account_platform_overrides platform_override
  ON platform_override.local_account_id = local_account.id
WHERE local_account.id = $1
  AND local_account.deleted_at IS NULL`, localAccountID).Scan(&platform)
	if err != nil {
		return "", fmt.Errorf("get supplier local account effective platform: %w", err)
	}
	return strings.ToLower(strings.TrimSpace(platform)), nil
}

func (r *supplierProviderDataRepository) GetLocalAccountPlatformOverride(ctx context.Context, localAccountID int64) (string, error) {
	if localAccountID <= 0 {
		return "", fmt.Errorf("local account id must be positive")
	}
	var platform string
	err := r.db.QueryRowContext(ctx, `SELECT platform FROM supplier_local_account_platform_overrides WHERE local_account_id = $1`, localAccountID).Scan(&platform)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get supplier local account platform override: %w", err)
	}
	return strings.ToLower(strings.TrimSpace(platform)), nil
}

func (r *supplierProviderDataRepository) SetLocalAccountPlatformOverride(ctx context.Context, localAccountID int64, platform string) error {
	if localAccountID <= 0 {
		return fmt.Errorf("local account id must be positive")
	}
	platform = strings.ToLower(strings.TrimSpace(platform))
	if platform == "" {
		return fmt.Errorf("platform must not be empty")
	}
	_, err := r.db.ExecContext(ctx, `
INSERT INTO supplier_local_account_platform_overrides (local_account_id, platform)
VALUES ($1, $2)
ON CONFLICT (local_account_id) DO UPDATE
SET platform = EXCLUDED.platform, updated_at = NOW()`, localAccountID, platform)
	if err != nil {
		return fmt.Errorf("set supplier local account platform override: %w", err)
	}
	return nil
}

// SetUpstreamGroupPlatform 把人工确认或渠道反推得到的业务平台记到上游分组上。
// 分组同步在 EXCLUDED.platform 为空时会保留该值（见 ReplaceGroups），因此下次一键创建
// 可直接从 supplier_provider_groups.platform 推导平台，无需重复选择。
func (r *supplierProviderDataRepository) SetUpstreamGroupPlatform(ctx context.Context, providerID int64, upstreamGroupKey, platform string) error {
	upstreamGroupKey = strings.TrimSpace(upstreamGroupKey)
	platform = strings.ToLower(strings.TrimSpace(platform))
	if providerID <= 0 || upstreamGroupKey == "" || platform == "" {
		return fmt.Errorf("provider id, upstream group key and platform are required")
	}
	result, err := r.db.ExecContext(ctx, `
UPDATE supplier_provider_groups
SET platform = $3, updated_at = NOW()
WHERE provider_id = $1 AND upstream_group_key = $2`, providerID, upstreamGroupKey, platform)
	if err != nil {
		return fmt.Errorf("set supplier upstream group platform: %w", err)
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("supplier upstream group not found: provider_id=%d key=%s", providerID, upstreamGroupKey)
	}
	return nil
}

func (r *supplierProviderDataRepository) ClearLocalAccountPlatformOverride(ctx context.Context, localAccountID int64) error {
	if localAccountID <= 0 {
		return fmt.Errorf("local account id must be positive")
	}
	_, err := r.db.ExecContext(ctx, `DELETE FROM supplier_local_account_platform_overrides WHERE local_account_id = $1`, localAccountID)
	if err != nil {
		return fmt.Errorf("clear supplier local account platform override: %w", err)
	}
	return nil
}

// supplierGroupSchedulingElectionRecentRunLimit 是页面顶部快捷批次标签的个数。
const supplierGroupSchedulingElectionRecentRunLimit = 5

// supplierGroupSchedulingElectionRunIDFilterLimit 是「批次多选」一次最多能筛多少个批次。
// 页面只会用到「最近 5 个标签 + 行内批次按钮」，给足余量的同时挡住手写 URL
// 拼出上千个占位符把这条查询拖死 —— 同模块的 account-health 批量接口也是这么封顶的。
const supplierGroupSchedulingElectionRunIDFilterLimit = 50

// supplierGroupSchedulingElectionChangeInnerSQL 把「一次任务执行」展开成「一个账号一条」的中间结果。
// 只读不改：数据仍在 supplier_automation_runs.result_detail 的 JSONB 里，
// 没有为它单独建表 —— 建表要新迁移，而这份日志的生命周期本来就该跟运行记录一致（同被 30 天清理）。
// 结果里 task_code 固定为择优调度，其余运行级条件（时间范围）在 runWhere 里叠加。
func supplierGroupSchedulingElectionChangeInnerSQL(runWhere string) string {
	return `
SELECT c.run_id,
       c.run_status,
       c.changed_at,
       COALESCE(NULLIF(c.item ->> 'account_id', '')::BIGINT, 0)      AS account_id,
       COALESCE(c.item ->> 'account_name', '')                       AS account_name,
       COALESCE(c.item ->> 'platform', '')                           AS platform,
       COALESCE(c.item ->> 'test_status', '')                        AS test_status,
       COALESCE(NULLIF(c.item ->> 'healthy_count', '')::INT, 0)      AS healthy_count,
       COALESCE(NULLIF(c.item ->> 'latency_ms', '')::BIGINT, 0)      AS latency_ms,
       COALESCE((c.item ->> 'schedulable_before')::BOOLEAN, FALSE)   AS schedulable_before,
       COALESCE((c.item ->> 'schedulable_after')::BOOLEAN, FALSE)    AS schedulable_after,
       COALESCE(c.item ->> 'action', '')                             AS action,
       COALESCE(c.item ->> 'reason', '')                             AS reason,
       COALESCE(c.item ->> 'error_message', '')                      AS error_message,
       -- suggested：演练模式下这条只是「建议切换」，并没有真的改 accounts.schedulable。
       COALESCE((c.item ->> 'suggested')::BOOLEAN, FALSE)            AS suggested,
       -- group_ids 保持 jsonb（不加 ::text）才能用 @> 做「包含某分组」筛选；
       -- 扫描到 Go 的 string 时驱动会给回 JSON 文本，与 ::text 等价。
       COALESCE(c.item -> 'group_ids', '[]'::jsonb)                  AS group_ids,
       COALESCE((
         SELECT jsonb_agg(g.name ORDER BY g.name)
         FROM jsonb_array_elements_text(COALESCE(c.item -> 'group_ids', '[]'::jsonb)) AS gid(value)
         JOIN groups g ON g.id = NULLIF(gid.value, '')::BIGINT AND g.deleted_at IS NULL
       ), '[]'::jsonb)::text                                         AS group_names,
       -- group_decisions 整体透传：前端按分组名挑出当前分节那一条，不依赖数组顺序。
       -- 显式 ::text 是为了不依赖驱动对 jsonb 的类型映射（group_ids 不加是因为要用 @> 筛选）。
       COALESCE(c.item -> 'group_decisions', '[]'::jsonb)::text      AS group_decisions
FROM (
  SELECT r.id AS run_id,
         r.status AS run_status,
         r.started_at AS changed_at,
         item.value AS item
  FROM supplier_automation_runs r
  CROSS JOIN LATERAL jsonb_array_elements(
    CASE WHEN jsonb_typeof(r.result_detail -> 'group_election' -> 'items') = 'array'
         THEN r.result_detail -> 'group_election' -> 'items'
         ELSE '[]'::jsonb END
  ) AS item(value)
  WHERE ` + runWhere + `
) c`
}

// supplierGroupSchedulingElectionChangeBaseCondition 是这份日志的定义本身：默认只看开关真被拨动的条目。
// includeSkipped 为 true 时放开这一条（恒真），让「本该动却没动」的记录也进入结果 ——
// 那些条目在 result_detail 里已按原因（锁定 / 无备选 / 待观察 / 写库失败）落库，只是 before==after 被默认条件挡住。
func supplierGroupSchedulingElectionChangeBaseCondition(includeSkipped bool) string {
	if includeSkipped {
		return "TRUE"
	}
	return "e.schedulable_before <> e.schedulable_after"
}

// supplierGroupSchedulingElectionChangeWhere 构造「已展开」之后的筛选条件。
// 第一条是这份日志的定义本身：**只看开关真的被拨动的条目**。
// 页面上的「跳过/未测/写库失败」都在运行明细里，进不到这里。
//
// startIndex 是运行级条件已经占用的占位符个数。运行级条件在 SQL 文本里位于**内层**，
// 但编号必须接着它们往后排：两边都从 $1 起的话，`e.run_id IN ($1)` 会绑到 `r.task_code`
// 上（$1 是 'group_election'），Postgres 报类型不匹配 —— 表现为点某条记录的批次号就 500。
// 无条目级筛选时该函数不产出占位符，所以「全批次列表」一直是好的，只有带筛选才炸。
func supplierGroupSchedulingElectionChangeWhere(params service.SupplierGroupSchedulingElectionChangeLogListParams, startIndex int) (string, []any) {
	// 默认只看开关真被拨动的条目；IncludeSkipped 放开这一条，把「本该动却没动」的记录
	// （在任者健康锁定 / 无备选保留 / 失败待观察 / 写库失败，均已按原因落在运行明细里）纳进来。
	conditions := []string{supplierGroupSchedulingElectionChangeBaseCondition(params.IncludeSkipped)}
	args := make([]any, 0, 6)
	// 占位符编号 = startIndex + 本函数已产出的参数个数，保证与调用方拼接的参数切片顺序一致。
	placeholder := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", startIndex+len(args))
	}
	if params.GroupID > 0 {
		conditions = append(conditions, "e.group_ids @> to_jsonb("+placeholder(params.GroupID)+"::BIGINT)")
	}
	if params.AccountID > 0 {
		conditions = append(conditions, "e.account_id = "+placeholder(params.AccountID))
	}
	// 批次多选：每个批次各占一个占位符，用 IN 而不是 = ANY(ARRAY[...]) ——
	// 后者要把整个 Go 切片当一个参数绑定，依赖驱动的数组支持；
	// 本仓既有的 ARRAY[$N]::BIGINT[] 写法是给 @> 用的单元素数组，这里没必要绕。
	if len(params.RunIDs) > 0 {
		placeholders := make([]string, 0, len(params.RunIDs))
		for _, runID := range params.RunIDs {
			placeholders = append(placeholders, placeholder(runID))
		}
		conditions = append(conditions, "e.run_id IN ("+strings.Join(placeholders, ", ")+")")
	}
	if params.Platform != "" {
		conditions = append(conditions, "e.platform = "+placeholder(params.Platform))
	}
	if params.Search != "" {
		ph := placeholder("%" + params.Search + "%")
		conditions = append(conditions, "(e.account_name ILIKE "+ph+" OR e.platform ILIKE "+ph+")")
	}
	switch params.Direction {
	case service.SupplierGroupSchedulingElectionChangeDirectionEnabled:
		conditions = append(conditions, "e.schedulable_before = FALSE AND e.schedulable_after = TRUE")
	case service.SupplierGroupSchedulingElectionChangeDirectionDisabled:
		conditions = append(conditions, "e.schedulable_before = TRUE AND e.schedulable_after = FALSE")
	}
	return strings.Join(conditions, " AND "), args
}

func normalizeSupplierGroupSchedulingElectionChangeLogListParams(params service.SupplierGroupSchedulingElectionChangeLogListParams) service.SupplierGroupSchedulingElectionChangeLogListParams {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 200 {
		params.PageSize = 20
	}
	params.Search = strings.TrimSpace(params.Search)
	// 平台同样只 trim、不校验白名单：平台集合可配置（还能加自定义平台），
	// 在这里写死名单迟早会把新平台筛没。筛不到就是空列表，不报错。
	params.Platform = strings.TrimSpace(params.Platform)
	// 批次多选：丢掉非正值与重复项，并封顶。放在这里而不是 handler，
	// 是因为这是数据访问层的最后一道，将来的内部调用方也绕不过去。
	if len(params.RunIDs) > 0 {
		runIDs := make([]int64, 0, len(params.RunIDs))
		seen := make(map[int64]struct{}, len(params.RunIDs))
		for _, runID := range params.RunIDs {
			if runID <= 0 {
				continue
			}
			if _, exists := seen[runID]; exists {
				continue
			}
			seen[runID] = struct{}{}
			runIDs = append(runIDs, runID)
			if len(runIDs) >= supplierGroupSchedulingElectionRunIDFilterLimit {
				break
			}
		}
		params.RunIDs = runIDs
	}
	// 方向非法值当作「不筛」而不是报错：这是个只读列表，宁可多显示也别让页面打不开。
	switch params.Direction {
	case service.SupplierGroupSchedulingElectionChangeDirectionEnabled, service.SupplierGroupSchedulingElectionChangeDirectionDisabled:
	default:
		params.Direction = ""
	}
	return params
}

// ListGroupSchedulingElectionDiagnosticsRows 返回「账号 → 所属分组」的展开行，供诊断快照聚合。
//
// 刻意不带任何筛选、也不分页：快照要回答的第一个问题就是「有没有哪个分组开着不止 TopN 个账号」，
// 而这个问题只有在全量视图下才看得出来 —— 跨组共享成员正是主因，分页会恰好漏掉要找的那几行。
//
// 两个 JOIN 都用内连接：不属于任何分组的账号根本不参与择优，放进快照只会干扰阅读。
func (r *supplierProviderDataRepository) ListGroupSchedulingElectionDiagnosticsRows(ctx context.Context) ([]service.SupplierGroupSchedulingElectionDiagnosticsRow, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT a.id, a.name, a.platform, a.schedulable, g.id, g.name
FROM account_groups ag
JOIN accounts a ON a.id = ag.account_id AND a.deleted_at IS NULL
JOIN groups g ON g.id = ag.group_id AND g.deleted_at IS NULL
ORDER BY a.id, g.id`)
	if err != nil {
		return nil, fmt.Errorf("查询分组择优诊断快照失败: %w", err)
	}
	defer func() { _ = rows.Close() }()

	result := make([]service.SupplierGroupSchedulingElectionDiagnosticsRow, 0)
	for rows.Next() {
		var row service.SupplierGroupSchedulingElectionDiagnosticsRow
		if err := rows.Scan(&row.AccountID, &row.AccountName, &row.Platform, &row.Schedulable, &row.GroupID, &row.GroupName); err != nil {
			return nil, fmt.Errorf("扫描分组择优诊断快照失败: %w", err)
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历分组择优诊断快照失败: %w", err)
	}
	return result, nil
}

func (r *supplierProviderDataRepository) ListGroupSchedulingElectionChangeLogs(ctx context.Context, params service.SupplierGroupSchedulingElectionChangeLogListParams) (service.SupplierGroupSchedulingElectionChangeLogListResult, error) {
	params = normalizeSupplierGroupSchedulingElectionChangeLogListParams(params)

	// 运行级条件先占位（$1 起），展开后的筛选接着用后面的占位符 —— SQL 文本里内层在前，顺序必须一致。
	args := []any{service.SupplierAutomationTaskGroupElection}
	runConditions := []string{"r.task_code = $1"}
	if params.StartedFrom != nil {
		args = append(args, params.StartedFrom.UTC())
		runConditions = append(runConditions, fmt.Sprintf("r.started_at >= $%d", len(args)))
	}
	if params.StartedTo != nil {
		args = append(args, params.StartedTo.UTC())
		runConditions = append(runConditions, fmt.Sprintf("r.started_at <= $%d", len(args)))
	}
	innerSQL := supplierGroupSchedulingElectionChangeInnerSQL(strings.Join(runConditions, " AND "))

	itemWhere, itemArgs := supplierGroupSchedulingElectionChangeWhere(params, len(args))
	countArgs := append(append([]any{}, args...), itemArgs...)
	var total int64
	if err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM ("+innerSQL+") e WHERE "+itemWhere, countArgs...).Scan(&total); err != nil {
		return service.SupplierGroupSchedulingElectionChangeLogListResult{}, fmt.Errorf("统计分组调度切换日志失败: %w", err)
	}

	queryArgs := append(append([]any{}, args...), itemArgs...)
	queryArgs = append(queryArgs, params.PageSize, (params.Page-1)*params.PageSize)
	rows, err := r.db.QueryContext(ctx, `
SELECT run_id, run_status, changed_at, account_id, account_name, platform, test_status,
       healthy_count, latency_ms, schedulable_before, schedulable_after,
       action, reason, error_message, suggested, group_ids, group_names, group_decisions
FROM (`+innerSQL+`) e
WHERE `+itemWhere+fmt.Sprintf(" ORDER BY e.changed_at DESC, e.run_id DESC, e.account_id DESC LIMIT $%d OFFSET $%d", len(queryArgs)-1, len(queryArgs)), queryArgs...)
	if err != nil {
		return service.SupplierGroupSchedulingElectionChangeLogListResult{}, fmt.Errorf("查询分组调度切换日志失败: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.SupplierGroupSchedulingElectionChangeLog, 0)
	for rows.Next() {
		var item service.SupplierGroupSchedulingElectionChangeLog
		var groupIDsRaw, groupNamesRaw, groupDecisionsRaw string
		if err := rows.Scan(
			&item.RunID, &item.RunStatus, &item.ChangedAt, &item.AccountID, &item.AccountName,
			&item.Platform, &item.TestStatus, &item.HealthyCount, &item.LatencyMs,
			&item.SchedulableBefore, &item.SchedulableAfter, &item.Action, &item.Reason,
			&item.ErrorMessage, &item.Suggested, &groupIDsRaw, &groupNamesRaw, &groupDecisionsRaw,
		); err != nil {
			return service.SupplierGroupSchedulingElectionChangeLogListResult{}, fmt.Errorf("扫描分组调度切换日志失败: %w", err)
		}
		// 方向由前后状态推出，不落库 —— 存两份会在某天对不上。
		if item.SchedulableAfter {
			item.Direction = service.SupplierGroupSchedulingElectionChangeDirectionEnabled
		} else {
			item.Direction = service.SupplierGroupSchedulingElectionChangeDirectionDisabled
		}
		if groupIDsRaw != "" && groupIDsRaw != "null" {
			_ = json.Unmarshal([]byte(groupIDsRaw), &item.GroupIDs)
		}
		if groupNamesRaw != "" && groupNamesRaw != "null" {
			_ = json.Unmarshal([]byte(groupNamesRaw), &item.GroupNames)
		}
		// 旧运行记录里没有这个字段，投影会兜成 '[]' —— 解析后保持 nil，前端据此降级。
		if groupDecisionsRaw != "" && groupDecisionsRaw != "null" && groupDecisionsRaw != "[]" {
			_ = json.Unmarshal([]byte(groupDecisionsRaw), &item.GroupDecisions)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return service.SupplierGroupSchedulingElectionChangeLogListResult{}, fmt.Errorf("遍历分组调度切换日志失败: %w", err)
	}

	// 顶部快捷批次标签。刻意只带「任务类型」这一个条件、不带页面筛选 ——
	// 它是来回切换的入口，跟着筛选一起收窄的话，点一下标签其余标签就没了。
	//
	// 排序按批次内的最早变更时间，**不用 run_id**：runs.id 是自增主键，多 worker 并发时
	// 会交错（实测 id 与时间不同序），按 id 排出来的「最近」在时间上不成立，
	// 而标签上显示的正是时间流水号，顺序不对会一眼看出来。
	recentSQL := fmt.Sprintf(`
SELECT e.run_id, MIN(e.changed_at) AS changed_at
FROM (%s) e
WHERE %s
GROUP BY e.run_id
ORDER BY MIN(e.changed_at) DESC, e.run_id DESC
LIMIT %d`, supplierGroupSchedulingElectionChangeInnerSQL("r.task_code = $1"), supplierGroupSchedulingElectionChangeBaseCondition(params.IncludeSkipped), supplierGroupSchedulingElectionRecentRunLimit)
	recentRows, err := r.db.QueryContext(ctx, recentSQL, args[0])
	if err != nil {
		return service.SupplierGroupSchedulingElectionChangeLogListResult{}, fmt.Errorf("查询分组调度切换日志的最近批次失败: %w", err)
	}
	defer func() { _ = recentRows.Close() }()
	recentRuns := make([]service.SupplierGroupSchedulingElectionRecentRun, 0, supplierGroupSchedulingElectionRecentRunLimit)
	for recentRows.Next() {
		var recent service.SupplierGroupSchedulingElectionRecentRun
		if err := recentRows.Scan(&recent.RunID, &recent.ChangedAt); err != nil {
			return service.SupplierGroupSchedulingElectionChangeLogListResult{}, fmt.Errorf("扫描分组调度切换日志的最近批次失败: %w", err)
		}
		recentRuns = append(recentRuns, recent)
	}
	if err := recentRows.Err(); err != nil {
		return service.SupplierGroupSchedulingElectionChangeLogListResult{}, fmt.Errorf("遍历分组调度切换日志的最近批次失败: %w", err)
	}

	return service.SupplierGroupSchedulingElectionChangeLogListResult{
		Items: items, Total: total, Page: params.Page, PageSize: params.PageSize,
		RecentRuns: recentRuns,
	}, nil
}
