package service

import (
	"context"
	"fmt"
)

// 上游登录会话总数超过该阈值时提示需清理。
const DefaultSupplierUpstreamSessionAlertThreshold = 5

const (
	MinSupplierUpstreamSessionAlertThreshold = 1
	MaxSupplierUpstreamSessionAlertThreshold = 1000
)

// SupplierUpstreamSessionSettings 上游登录会话提醒阈值全局配置。
type SupplierUpstreamSessionSettings struct {
	Threshold int `json:"threshold"`
}

// SupplierUpstreamSessionSettingRepository 供应商模块自己的上游会话阈值配置仓储。
type SupplierUpstreamSessionSettingRepository interface {
	GetAlertThreshold(ctx context.Context) (int, error)
	SetAlertThreshold(ctx context.Context, threshold int) error
}

// SupplierUpstreamSessionSettingsService 管理上游登录会话提醒阈值配置。
type SupplierUpstreamSessionSettingsService struct {
	repo SupplierUpstreamSessionSettingRepository
}

func NewSupplierUpstreamSessionSettingsService(repo SupplierUpstreamSessionSettingRepository) *SupplierUpstreamSessionSettingsService {
	return &SupplierUpstreamSessionSettingsService{repo: repo}
}

func validateSupplierUpstreamSessionAlertThreshold(threshold int) error {
	if threshold < MinSupplierUpstreamSessionAlertThreshold || threshold > MaxSupplierUpstreamSessionAlertThreshold {
		return fmt.Errorf("会话提醒阈值需在 %d 到 %d 之间", MinSupplierUpstreamSessionAlertThreshold, MaxSupplierUpstreamSessionAlertThreshold)
	}
	return nil
}

// SupplierUpstreamSessionAlertThreshold 返回当前阈值；未配置或读取失败时回退默认值。
func (s *SupplierUpstreamSessionSettingsService) SupplierUpstreamSessionAlertThreshold(ctx context.Context) int {
	if s == nil || s.repo == nil {
		return DefaultSupplierUpstreamSessionAlertThreshold
	}
	threshold, err := s.repo.GetAlertThreshold(ctx)
	if err != nil || validateSupplierUpstreamSessionAlertThreshold(threshold) != nil {
		return DefaultSupplierUpstreamSessionAlertThreshold
	}
	return threshold
}

func (s *SupplierUpstreamSessionSettingsService) GetSettings(ctx context.Context) (*SupplierUpstreamSessionSettings, error) {
	if s == nil || s.repo == nil {
		return nil, fmt.Errorf("supplier upstream session settings service is not configured")
	}
	return &SupplierUpstreamSessionSettings{Threshold: s.SupplierUpstreamSessionAlertThreshold(ctx)}, nil
}

func (s *SupplierUpstreamSessionSettingsService) UpdateSettings(ctx context.Context, threshold int) (*SupplierUpstreamSessionSettings, error) {
	if s == nil || s.repo == nil {
		return nil, fmt.Errorf("supplier upstream session settings service is not configured")
	}
	if err := validateSupplierUpstreamSessionAlertThreshold(threshold); err != nil {
		return nil, err
	}
	if err := s.repo.SetAlertThreshold(ctx, threshold); err != nil {
		return nil, fmt.Errorf("update supplier upstream session settings: %w", err)
	}
	return &SupplierUpstreamSessionSettings{Threshold: threshold}, nil
}
