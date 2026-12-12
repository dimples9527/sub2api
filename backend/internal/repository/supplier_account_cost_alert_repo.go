package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/shopspring/decimal"
)

// 账号级成本超额事件列清单：与供应商级事件分开一张表，字段多了账号标识。
const supplierAccountCostAlertEventColumns = `id, provider_id, provider_name, account_id, account_name,
  upstream_key, event_type, status, stat_date, upstream_cost, local_cost, overrun_amount,
  threshold_amount, observed_at, resolved_at, last_seen_at`

type supplierAccountCostAlertScanner func(dest ...any) error

func scanSupplierAccountCostAlertEvent(scanner supplierAccountCostAlertScanner) (*service.SupplierAccountCostAlertEvent, error) {
	var item service.SupplierAccountCostAlertEvent
	var resolvedAt sql.NullTime
	err := scanner(&item.ID, &item.ProviderID, &item.ProviderName, &item.AccountID, &item.AccountName,
		&item.UpstreamKey, &item.EventType, &item.Status, &item.StatDate, &item.UpstreamCost, &item.LocalCost,
		&item.OverrunAmount, &item.Threshold, &item.ObservedAt, &resolvedAt, &item.LastSeenAt)
	if err != nil {
		return nil, err
	}
	if resolvedAt.Valid {
		value := resolvedAt.Time
		item.ResolvedAt = &value
	}
	return &item, nil
}

func (r *supplierCostAlertRepository) GetActiveAccountOverrunEvent(ctx context.Context, accountID int64) (*service.SupplierAccountCostAlertEvent, error) {
	item, err := scanSupplierAccountCostAlertEvent(r.db.QueryRowContext(ctx,
		"SELECT "+supplierAccountCostAlertEventColumns+" FROM supplier_account_cost_alert_events WHERE account_id = $1 AND event_type = $2 AND status = $3",
		accountID, service.SupplierAccountCostAlertEventOverrun, service.SupplierAccountCostAlertStatusActive).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrSupplierCostAlertEventNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("查询活动账号成本超额事件失败: %w", err)
	}
	return item, nil
}

func (r *supplierCostAlertRepository) CreateAccountEvent(ctx context.Context, event *service.SupplierAccountCostAlertEvent) error {
	now := time.Now()
	if event.LastSeenAt.IsZero() {
		event.LastSeenAt = now
	}
	err := r.db.QueryRowContext(ctx, `
INSERT INTO supplier_account_cost_alert_events (
  provider_id, provider_name, account_id, account_name, upstream_key, event_type, status, stat_date,
  upstream_cost, local_cost, overrun_amount, threshold_amount, observed_at, resolved_at, last_seen_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
RETURNING id`,
		event.ProviderID, event.ProviderName, event.AccountID, event.AccountName, event.UpstreamKey,
		event.EventType, event.Status, event.StatDate, event.UpstreamCost, event.LocalCost,
		event.OverrunAmount, event.Threshold, event.ObservedAt, event.ResolvedAt, event.LastSeenAt,
	).Scan(&event.ID)
	if err != nil {
		return fmt.Errorf("创建账号成本超额预警事件失败: %w", err)
	}
	return nil
}

func (r *supplierCostAlertRepository) TouchActiveAccountOverrunEvent(ctx context.Context, eventID int64, event service.SupplierAccountCostAlertEvent) error {
	if _, err := r.db.ExecContext(ctx, `
UPDATE supplier_account_cost_alert_events
SET provider_name = $2, account_name = $3, upstream_key = $4, stat_date = $5,
    upstream_cost = $6, local_cost = $7, overrun_amount = $8, threshold_amount = $9,
    observed_at = $10, last_seen_at = $11, updated_at = NOW()
WHERE id = $1`, eventID, event.ProviderName, event.AccountName, event.UpstreamKey, event.StatDate,
		event.UpstreamCost, event.LocalCost, event.OverrunAmount, event.Threshold,
		event.ObservedAt, event.LastSeenAt); err != nil {
		return fmt.Errorf("更新账号成本超额预警事件失败: %w", err)
	}
	return nil
}

func (r *supplierCostAlertRepository) ResolveActiveAccountOverrunEvent(ctx context.Context, eventID int64, now time.Time) error {
	if _, err := r.db.ExecContext(ctx, `
UPDATE supplier_account_cost_alert_events
SET status = $2, resolved_at = $3, last_seen_at = $3, updated_at = NOW()
WHERE id = $1 AND status = $4`,
		eventID, service.SupplierAccountCostAlertStatusResolved, now, service.SupplierAccountCostAlertStatusActive); err != nil {
		return fmt.Errorf("恢复账号成本超额预警事件失败: %w", err)
	}
	return nil
}

func (r *supplierCostAlertRepository) GetAccountCostAlertSettings(ctx context.Context) (*service.SupplierAccountCostAlertSettings, error) {
	var settings service.SupplierAccountCostAlertSettings
	err := r.db.QueryRowContext(ctx,
		"SELECT amount, updated_at FROM supplier_account_cost_alert_settings WHERE id = 1").
		Scan(&settings.Amount, &settings.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		// 迁移里已插入默认行；真读不到时按 0 返回，等价于「未启用」，不要猜一个默认值。
		return &service.SupplierAccountCostAlertSettings{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询账号成本预警设置失败: %w", err)
	}
	return &settings, nil
}

func (r *supplierCostAlertRepository) UpdateAccountCostAlertSettings(ctx context.Context, amount decimal.Decimal) (*service.SupplierAccountCostAlertSettings, error) {
	var settings service.SupplierAccountCostAlertSettings
	err := r.db.QueryRowContext(ctx, `
INSERT INTO supplier_account_cost_alert_settings (id, amount, updated_at)
VALUES (1, $1, NOW())
ON CONFLICT (id) DO UPDATE SET amount = EXCLUDED.amount, updated_at = NOW()
RETURNING amount, updated_at`, amount).Scan(&settings.Amount, &settings.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("更新账号成本预警设置失败: %w", err)
	}
	return &settings, nil
}

const supplierAccountCostAlertOverrideSelect = `
SELECT o.account_id, COALESCE(a.name, ''), COALESCE(a.upstream_account_key, ''),
       COALESCE(a.provider_id, 0), COALESCE(p.name, ''), o.amount, o.updated_at
FROM supplier_account_cost_alert_overrides o
LEFT JOIN supplier_provider_accounts a ON a.id = o.account_id
LEFT JOIN supplier_providers p ON p.id = a.provider_id`

func scanSupplierAccountCostAlertOverride(scanner supplierAccountCostAlertScanner) (*service.SupplierAccountCostAlertOverride, error) {
	var item service.SupplierAccountCostAlertOverride
	if err := scanner(&item.AccountID, &item.AccountName, &item.UpstreamKey,
		&item.ProviderID, &item.ProviderName, &item.Amount, &item.UpdatedAt); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *supplierCostAlertRepository) ListAccountCostAlertOverrides(ctx context.Context) ([]service.SupplierAccountCostAlertOverride, error) {
	rows, err := r.db.QueryContext(ctx, supplierAccountCostAlertOverrideSelect+" ORDER BY o.account_id ASC")
	if err != nil {
		return nil, fmt.Errorf("查询账号成本预警覆盖失败: %w", err)
	}
	defer rows.Close()

	items := make([]service.SupplierAccountCostAlertOverride, 0)
	for rows.Next() {
		item, scanErr := scanSupplierAccountCostAlertOverride(rows.Scan)
		if scanErr != nil {
			return nil, fmt.Errorf("扫描账号成本预警覆盖失败: %w", scanErr)
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历账号成本预警覆盖失败: %w", err)
	}
	return items, nil
}

func (r *supplierCostAlertRepository) GetAccountCostAlertOverride(ctx context.Context, accountID int64) (*service.SupplierAccountCostAlertOverride, error) {
	item, err := scanSupplierAccountCostAlertOverride(r.db.QueryRowContext(ctx,
		supplierAccountCostAlertOverrideSelect+" WHERE o.account_id = $1", accountID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrSupplierCostAlertConfigNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("查询账号成本预警覆盖失败: %w", err)
	}
	return item, nil
}

func (r *supplierCostAlertRepository) UpsertAccountCostAlertOverride(ctx context.Context, accountID int64, amount decimal.Decimal) (*service.SupplierAccountCostAlertOverride, error) {
	if _, err := r.db.ExecContext(ctx, `
INSERT INTO supplier_account_cost_alert_overrides (account_id, amount, updated_at)
VALUES ($1, $2, NOW())
ON CONFLICT (account_id) DO UPDATE SET amount = EXCLUDED.amount, updated_at = NOW()`, accountID, amount); err != nil {
		return nil, fmt.Errorf("保存账号成本预警覆盖失败: %w", err)
	}
	return r.GetAccountCostAlertOverride(ctx, accountID)
}

func (r *supplierCostAlertRepository) DeleteAccountCostAlertOverride(ctx context.Context, accountID int64) error {
	if _, err := r.db.ExecContext(ctx,
		"DELETE FROM supplier_account_cost_alert_overrides WHERE account_id = $1", accountID); err != nil {
		return fmt.Errorf("删除账号成本预警覆盖失败: %w", err)
	}
	return nil
}
