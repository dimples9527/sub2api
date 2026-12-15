package service

import (
	"context"
	"errors"
	"fmt"

	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/shopspring/decimal"
)

// SupplierCostAlertService 负责成本超额预警的阈值选择、事件生命周期与通知派发。
type SupplierCostAlertService struct {
	repo       SupplierCostAlertRepository
	dispatcher SupplierBalanceAlertDispatcher
}

func NewSupplierCostAlertService(repo SupplierCostAlertRepository, dispatcher SupplierBalanceAlertDispatcher) *SupplierCostAlertService {
	return &SupplierCostAlertService{repo: repo, dispatcher: dispatcher}
}

// DefaultSupplierCostAlertSettings 返回未配置时的全局默认配置。
func DefaultSupplierCostAlertSettings() *SupplierCostAlertSettings {
	return &SupplierCostAlertSettings{Amount: decimal.Zero}
}

// EffectiveSupplierCostAlertAmount 根据全局配置和供应商覆盖配置选择实际生效阈值。
// 覆盖配置被禁用或阈值为 0 时回退到全局阈值。
func EffectiveSupplierCostAlertAmount(settings *SupplierCostAlertSettings, override *SupplierCostAlertOverride) decimal.Decimal {
	if override != nil && override.Enabled && override.Amount.IsPositive() {
		return override.Amount
	}
	if settings == nil || !settings.Amount.IsPositive() {
		return decimal.Zero
	}
	return settings.Amount
}

func (s *SupplierCostAlertService) GetSettings(ctx context.Context) (*SupplierCostAlertSettings, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSupplierCostAlertInvalid
	}
	settings, err := s.repo.GetSettings(ctx)
	if err != nil && !errors.Is(err, ErrSupplierCostAlertConfigNotFound) {
		return nil, err
	}
	if settings == nil {
		return DefaultSupplierCostAlertSettings(), nil
	}
	return settings, nil
}

func (s *SupplierCostAlertService) UpdateSettings(ctx context.Context, amount decimal.Decimal) (*SupplierCostAlertSettings, error) {
	if s == nil || s.repo == nil || amount.IsNegative() {
		return nil, ErrSupplierCostAlertInvalid
	}
	if err := validateSupplierCostAlertAmount(amount); err != nil {
		return nil, ErrSupplierCostAlertInvalid
	}
	settings, err := s.repo.UpdateSettings(ctx, amount)
	if err != nil {
		return nil, fmt.Errorf("更新供应商成本超额预警全局配置失败: %w", err)
	}
	return settings, nil
}

func (s *SupplierCostAlertService) ListOverrides(ctx context.Context) ([]SupplierCostAlertOverride, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSupplierCostAlertInvalid
	}
	return s.repo.ListOverrides(ctx)
}

func (s *SupplierCostAlertService) UpsertOverride(ctx context.Context, input SupplierCostAlertOverrideInput) (*SupplierCostAlertOverride, error) {
	if s == nil || s.repo == nil || input.ProviderID <= 0 {
		return nil, ErrSupplierCostAlertInvalid
	}
	amount, err := decimal.NewFromString(input.Amount)
	if err != nil || amount.IsNegative() {
		return nil, ErrSupplierCostAlertInvalid
	}
	if err := validateSupplierCostAlertAmount(amount); err != nil {
		return nil, ErrSupplierCostAlertInvalid
	}
	override := &SupplierCostAlertOverride{
		ProviderID: input.ProviderID,
		Enabled:    input.Enabled,
		Amount:     amount,
	}
	created, err := s.repo.UpsertOverride(ctx, override)
	if err != nil {
		return nil, fmt.Errorf("保存供应商成本超额预警覆盖配置失败: %w", err)
	}
	return created, nil
}

func (s *SupplierCostAlertService) DeleteOverride(ctx context.Context, id int64) error {
	if s == nil || s.repo == nil || id <= 0 {
		return ErrSupplierCostAlertInvalid
	}
	return s.repo.DeleteOverride(ctx, id)
}

func (s *SupplierCostAlertService) ListEvents(ctx context.Context, params SupplierCostAlertEventListParams) (SupplierCostAlertEventListResult, error) {
	if s == nil || s.repo == nil {
		return SupplierCostAlertEventListResult{}, ErrSupplierCostAlertInvalid
	}
	return s.repo.ListEvents(ctx, params)
}

// Evaluate 在成本同步成功落库后执行一次预警检查；返回的错误不应导致同步主流程失败，
// 因为预警属于旁路能力。调用方按自身需要记录错误即可。
func (s *SupplierCostAlertService) Evaluate(ctx context.Context, evaluation SupplierCostAlertEvaluation) error {
	if s == nil || s.repo == nil {
		return ErrSupplierCostAlertInvalid
	}
	if evaluation.ProviderID <= 0 || evaluation.StatDate.IsZero() || evaluation.LocalCost < 0 {
		return ErrSupplierCostAlertInvalid
	}
	if evaluation.ObservedAt.IsZero() {
		evaluation.ObservedAt = time.Now()
	}
	upstream := decimal.NewFromFloat(evaluation.UpstreamCost)
	local := decimal.NewFromFloat(evaluation.LocalCost)
	overrun := upstream.Sub(local)
	if overrun.LessThanOrEqual(decimal.Zero) {
		return nil
	}
	threshold, err := s.effectiveThreshold(ctx, evaluation.ProviderID)
	if err != nil {
		return err
	}
	if !threshold.IsPositive() {
		return nil
	}
	if overrun.GreaterThan(threshold) {
		return s.recordOverrun(ctx, evaluation, overrun, threshold)
	}
	return s.recordRecovered(ctx, evaluation, overrun, threshold)
}

func (s *SupplierCostAlertService) effectiveThreshold(ctx context.Context, providerID int64) (decimal.Decimal, error) {
	settings, err := s.GetSettings(ctx)
	if err != nil {
		return decimal.Zero, err
	}
	override, err := s.repo.GetOverrideByProvider(ctx, providerID)
	if err != nil && !errors.Is(err, ErrSupplierCostAlertConfigNotFound) {
		return decimal.Zero, err
	}
	return EffectiveSupplierCostAlertAmount(settings, override), nil
}

func (s *SupplierCostAlertService) recordOverrun(ctx context.Context, evaluation SupplierCostAlertEvaluation, overrun, threshold decimal.Decimal) error {
	active, err := s.repo.GetActiveOverrunEvent(ctx, evaluation.ProviderID)
	if err != nil && !errors.Is(err, ErrSupplierCostAlertEventNotFound) {
		return err
	}
	now := evaluation.ObservedAt
	event := SupplierCostAlertEvent{
		ProviderID:    evaluation.ProviderID,
		ProviderCode:  evaluation.ProviderCode,
		ProviderName:  evaluation.ProviderName,
		EventType:     SupplierCostAlertEventOverrun,
		Status:        SupplierCostAlertEventActive,
		StatDate:      evaluation.StatDate,
		UpstreamCost:  decimal.NewFromFloat(evaluation.UpstreamCost),
		LocalCost:     decimal.NewFromFloat(evaluation.LocalCost),
		OverrunAmount: overrun,
		Threshold:     threshold,
		ObservedAt:    now,
		LastSeenAt:    now,
	}
	if active != nil {
		return s.repo.TouchActiveOverrunEvent(ctx, active.ID, event)
	}
	if err := s.repo.CreateEvent(ctx, &event); err != nil {
		return fmt.Errorf("创建供应商成本超额预警事件失败: %w", err)
	}
	s.dispatch(ctx, event)
	return nil
}

func (s *SupplierCostAlertService) recordRecovered(ctx context.Context, evaluation SupplierCostAlertEvaluation, overrun, threshold decimal.Decimal) error {
	active, err := s.repo.GetActiveOverrunEvent(ctx, evaluation.ProviderID)
	if err != nil {
		if errors.Is(err, ErrSupplierCostAlertEventNotFound) {
			return nil
		}
		return err
	}
	if active == nil || active.ID <= 0 {
		return nil
	}
	now := evaluation.ObservedAt
	if err := s.repo.ResolveActiveOverrunEvent(ctx, active.ID, now); err != nil {
		return fmt.Errorf("恢复供应商成本超额预警事件失败: %w", err)
	}
	recovered := SupplierCostAlertEvent{
		ProviderID:    evaluation.ProviderID,
		ProviderCode:  evaluation.ProviderCode,
		ProviderName:  evaluation.ProviderName,
		EventType:     SupplierCostAlertEventRecovered,
		Status:        SupplierCostAlertEventResolved,
		StatDate:      evaluation.StatDate,
		UpstreamCost:  decimal.NewFromFloat(evaluation.UpstreamCost),
		LocalCost:     decimal.NewFromFloat(evaluation.LocalCost),
		OverrunAmount: overrun,
		Threshold:     threshold,
		ObservedAt:    now,
		ResolvedAt:    &now,
		LastSeenAt:    now,
	}
	if err := s.repo.CreateEvent(ctx, &recovered); err != nil {
		return fmt.Errorf("创建供应商成本恢复事件失败: %w", err)
	}
	s.dispatch(ctx, recovered)
	return nil
}

// AccountCostAlertThreshold 返回账号级判定线：账号覆盖优先，其次全局默认；0 表示未启用。
//
// 与供应商级阈值彻底分离：账号级默认 1 元，供应商级通常是几十上百，
// 混用会让单个 key 的差额永远够不到阈值。
func (s *SupplierCostAlertService) AccountCostAlertThreshold(ctx context.Context, accountID int64) (decimal.Decimal, error) {
	if s == nil || s.repo == nil {
		return decimal.Zero, ErrSupplierCostAlertInvalid
	}
	if accountID > 0 {
		override, err := s.repo.GetAccountCostAlertOverride(ctx, accountID)
		if err == nil && override != nil {
			return override.Amount, nil
		}
		if err != nil && !errors.Is(err, ErrSupplierCostAlertConfigNotFound) {
			return decimal.Zero, err
		}
	}
	settings, err := s.repo.GetAccountCostAlertSettings(ctx)
	if err != nil {
		return decimal.Zero, err
	}
	if settings == nil {
		return decimal.Zero, nil
	}
	return settings.Amount, nil
}

func (s *SupplierCostAlertService) GetAccountSettings(ctx context.Context) (*SupplierAccountCostAlertSettings, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSupplierCostAlertInvalid
	}
	return s.repo.GetAccountCostAlertSettings(ctx)
}

func (s *SupplierCostAlertService) UpdateAccountSettings(ctx context.Context, amount decimal.Decimal) (*SupplierAccountCostAlertSettings, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSupplierCostAlertInvalid
	}
	if err := validateSupplierCostAlertAmount(amount); err != nil {
		return nil, err
	}
	return s.repo.UpdateAccountCostAlertSettings(ctx, amount)
}

func (s *SupplierCostAlertService) ListAccountOverrides(ctx context.Context) ([]SupplierAccountCostAlertOverride, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSupplierCostAlertInvalid
	}
	return s.repo.ListAccountCostAlertOverrides(ctx)
}

func (s *SupplierCostAlertService) UpsertAccountOverride(ctx context.Context, accountID int64, amount decimal.Decimal) (*SupplierAccountCostAlertOverride, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSupplierCostAlertInvalid
	}
	if accountID <= 0 {
		return nil, ErrSupplierCostAlertInvalid
	}
	if err := validateSupplierCostAlertAmount(amount); err != nil {
		return nil, err
	}
	return s.repo.UpsertAccountCostAlertOverride(ctx, accountID, amount)
}

func (s *SupplierCostAlertService) DeleteAccountOverride(ctx context.Context, accountID int64) error {
	if s == nil || s.repo == nil {
		return ErrSupplierCostAlertInvalid
	}
	if accountID <= 0 {
		return ErrSupplierCostAlertInvalid
	}
	return s.repo.DeleteAccountCostAlertOverride(ctx, accountID)
}

// EvaluateAccount 评估单个上游账号的成本超额，判定线来自账号级阈值体系。
func (s *SupplierCostAlertService) EvaluateAccount(ctx context.Context, evaluation SupplierAccountCostAlertEvaluationService) error {
	if s == nil || s.repo == nil {
		return ErrSupplierCostAlertInvalid
	}
	if evaluation.ProviderID <= 0 || evaluation.AccountID <= 0 || evaluation.StatDate.IsZero() {
		return ErrSupplierCostAlertInvalid
	}
	if evaluation.ObservedAt.IsZero() {
		evaluation.ObservedAt = time.Now()
	}
	upstream := decimal.NewFromFloat(evaluation.UpstreamCost)
	local := decimal.NewFromFloat(evaluation.LocalCost)
	overrun := upstream.Sub(local)

	threshold, err := s.AccountCostAlertThreshold(ctx, evaluation.AccountID)
	if err != nil {
		return err
	}
	if !threshold.IsPositive() {
		// 阈值为 0 代表未启用：不报警也不主动恢复，避免关掉开关后批量刷出恢复事件。
		return nil
	}
	if overrun.GreaterThan(threshold) {
		return s.recordAccountOverrun(ctx, evaluation, overrun, threshold)
	}
	return s.resolveAccountOverrun(ctx, evaluation, overrun, threshold)
}

func (s *SupplierCostAlertService) recordAccountOverrun(ctx context.Context, evaluation SupplierAccountCostAlertEvaluationService, overrun, threshold decimal.Decimal) error {
	active, err := s.repo.GetActiveAccountOverrunEvent(ctx, evaluation.AccountID)
	if err != nil && !errors.Is(err, ErrSupplierCostAlertEventNotFound) {
		return err
	}
	now := evaluation.ObservedAt
	event := SupplierAccountCostAlertEvent{
		ProviderID:    evaluation.ProviderID,
		ProviderName:  evaluation.ProviderName,
		AccountID:     evaluation.AccountID,
		AccountName:   evaluation.AccountName,
		UpstreamKey:   evaluation.UpstreamKey,
		EventType:     SupplierAccountCostAlertEventOverrun,
		Status:        SupplierAccountCostAlertStatusActive,
		StatDate:      evaluation.StatDate,
		UpstreamCost:  evaluation.UpstreamCost,
		LocalCost:     evaluation.LocalCost,
		OverrunAmount: overrun.InexactFloat64(),
		Threshold:     threshold.InexactFloat64(),
		ObservedAt:    now,
		LastSeenAt:    now,
	}
	if active != nil {
		// 已经在报警中：只刷新观测值，不重复推送通知。
		return s.repo.TouchActiveAccountOverrunEvent(ctx, active.ID, event)
	}
	if err := s.repo.CreateAccountEvent(ctx, &event); err != nil {
		return fmt.Errorf("创建账号成本超额预警事件失败: %w", err)
	}
	s.dispatchAccount(ctx, event)
	return nil
}

func (s *SupplierCostAlertService) resolveAccountOverrun(ctx context.Context, evaluation SupplierAccountCostAlertEvaluationService, overrun, threshold decimal.Decimal) error {
	active, err := s.repo.GetActiveAccountOverrunEvent(ctx, evaluation.AccountID)
	if err != nil {
		if errors.Is(err, ErrSupplierCostAlertEventNotFound) {
			return nil
		}
		return err
	}
	if active == nil || active.ID <= 0 {
		return nil
	}
	now := evaluation.ObservedAt
	if err := s.repo.ResolveActiveAccountOverrunEvent(ctx, active.ID, now); err != nil {
		return fmt.Errorf("恢复账号成本超额预警事件失败: %w", err)
	}
	recovered := SupplierAccountCostAlertEvent{
		ProviderID:    evaluation.ProviderID,
		ProviderName:  evaluation.ProviderName,
		AccountID:     evaluation.AccountID,
		AccountName:   evaluation.AccountName,
		UpstreamKey:   evaluation.UpstreamKey,
		EventType:     SupplierAccountCostAlertEventRecovered,
		Status:        SupplierAccountCostAlertStatusResolved,
		StatDate:      evaluation.StatDate,
		UpstreamCost:  evaluation.UpstreamCost,
		LocalCost:     evaluation.LocalCost,
		OverrunAmount: overrun.InexactFloat64(),
		Threshold:     threshold.InexactFloat64(),
		ObservedAt:    now,
		ResolvedAt:    &now,
		LastSeenAt:    now,
	}
	if err := s.repo.CreateAccountEvent(ctx, &recovered); err != nil {
		return fmt.Errorf("创建账号成本恢复事件失败: %w", err)
	}
	s.dispatchAccount(ctx, recovered)
	return nil
}

func (s *SupplierCostAlertService) dispatchAccount(ctx context.Context, event SupplierAccountCostAlertEvent) {
	if s.dispatcher == nil {
		return
	}
	if err := s.dispatcher.Dispatch(ctx, SupplierBalanceAlertEvent{
		ProviderID:   event.ProviderID,
		ProviderName: event.ProviderName,
		EventType:    event.EventType,
		Status:       event.Status,
		Balance:      decimal.NewFromFloat(event.OverrunAmount),
		Threshold:    decimal.NewFromFloat(event.Threshold),
		ObservedAt:   event.ObservedAt,
		ResolvedAt:   event.ResolvedAt,
		LastSeenAt:   event.LastSeenAt,
		AccountID:    event.AccountID,
		AccountName:  event.AccountName,
		UpstreamKey:  event.UpstreamKey,
	}); err != nil {
		logger.LegacyPrintf("supplier_cost_alert", "dispatch account cost alert failed provider_id=%d account_id=%d event_type=%s err=%v",
			event.ProviderID, event.AccountID, event.EventType, err)
	}
}

func (s *SupplierCostAlertService) dispatch(ctx context.Context, event SupplierCostAlertEvent) {
	if s.dispatcher == nil {
		return
	}
	if err := s.dispatcher.Dispatch(ctx, SupplierBalanceAlertEvent{
		ProviderID:   event.ProviderID,
		ProviderCode: event.ProviderCode,
		ProviderName: event.ProviderName,
		EventType:    event.EventType,
		Status:       event.Status,
		Balance:      event.OverrunAmount,
		Threshold:    event.Threshold,
		ObservedAt:   event.ObservedAt,
		ResolvedAt:   event.ResolvedAt,
		LastSeenAt:   event.LastSeenAt,
	}); err != nil {
		logger.LegacyPrintf("supplier_cost_alert", "dispatch supplier cost alert failed provider_id=%d event_type=%s err=%v",
			event.ProviderID, event.EventType, err)
	}
}

func validateSupplierCostAlertAmount(value decimal.Decimal) error {
	if value.IsNegative() {
		return ErrSupplierCostAlertInvalid
	}
	return nil
}
