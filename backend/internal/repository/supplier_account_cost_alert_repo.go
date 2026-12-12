package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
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
