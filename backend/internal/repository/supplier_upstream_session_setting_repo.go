package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type supplierUpstreamSessionSettingRepository struct {
	db *sql.DB
}

func NewSupplierUpstreamSessionSettingRepository(db *sql.DB) service.SupplierUpstreamSessionSettingRepository {
	return &supplierUpstreamSessionSettingRepository{db: db}
}

func (r *supplierUpstreamSessionSettingRepository) GetAlertThreshold(ctx context.Context) (int, error) {
	var threshold int
	err := r.db.QueryRowContext(ctx, `SELECT alert_threshold FROM supplier_upstream_session_settings WHERE id = 1`).Scan(&threshold)
	if errors.Is(err, sql.ErrNoRows) {
		return service.DefaultSupplierUpstreamSessionAlertThreshold, nil
	}
	if err != nil {
		return 0, fmt.Errorf("查询上游登录会话提醒阈值失败: %w", err)
	}
	return threshold, nil
}

func (r *supplierUpstreamSessionSettingRepository) SetAlertThreshold(ctx context.Context, threshold int) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO supplier_upstream_session_settings (id, alert_threshold)
VALUES (1, $1)
ON CONFLICT (id) DO UPDATE SET
  alert_threshold = EXCLUDED.alert_threshold,
  updated_at = NOW()`, threshold)
	if err != nil {
		return fmt.Errorf("保存上游登录会话提醒阈值失败: %w", err)
	}
	return nil
}
