package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// SupplierBalanceAlertService 负责供应商余额阈值配置、扫描和事件状态变更。
// 它只依赖供应商管理暴露的余额数据源，不依赖 Ops 告警模块。
type SupplierBalanceAlertService struct {
	repo       SupplierBalanceAlertRepository
	source     SupplierBalanceSource
	dispatcher SupplierBalanceAlertDispatcher
	interval   time.Duration

	scanGuard chan struct{}
	lifeMu    sync.Mutex
	stopCh    chan struct{}
	doneCh    chan struct{}
}

func NewSupplierBalanceAlertService(repo SupplierBalanceAlertRepository, source SupplierBalanceSource, dispatcher SupplierBalanceAlertDispatcher) *SupplierBalanceAlertService {
	return &SupplierBalanceAlertService{
		repo:       repo,
		source:     source,
		dispatcher: dispatcher,
		interval:   SupplierBalanceAlertDefaultInterval,
		scanGuard:  make(chan struct{}, 1),
	}
}

func (s *SupplierBalanceAlertService) SetInterval(interval time.Duration) {
	if s == nil || interval <= 0 {
		return
	}
	s.interval = interval
}

func (s *SupplierBalanceAlertService) ListConfigs(ctx context.Context, providerID int64) ([]SupplierBalanceAlertConfig, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSupplierBalanceAlertInvalid
	}
	return s.repo.ListConfigs(ctx, providerID)
}

func (s *SupplierBalanceAlertService) GetConfig(ctx context.Context, providerID int64) (*SupplierBalanceAlertConfig, error) {
	if s == nil || s.repo == nil || providerID <= 0 {
		return nil, ErrSupplierBalanceAlertInvalid
	}
	return s.repo.GetConfig(ctx, providerID)
}

func (s *SupplierBalanceAlertService) GetDepletionGlobalSettings(ctx context.Context) (*SupplierBalanceDepletionGlobalSettings, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSupplierBalanceAlertInvalid
	}
	return s.repo.GetDepletionGlobalSettings(ctx)
}

func (s *SupplierBalanceAlertService) UpdateDepletionGlobalSettings(ctx context.Context, input SupplierBalanceDepletionGlobalSettingsInput) (*SupplierBalanceDepletionGlobalSettings, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSupplierBalanceAlertInvalid
	}
	if input.WindowSeconds < int(SupplierBalanceAlertMinDepletionWindow/time.Second) ||
		input.WindowSeconds > int(SupplierBalanceAlertMaxDepletionWindow/time.Second) ||
		input.DepletionMinutes < SupplierBalanceAlertMinDepletionMinutes ||
		input.DepletionMinutes > SupplierBalanceAlertMaxDepletionMinutes {
		return nil, ErrSupplierBalanceAlertInvalid
	}
	minDropRaw := strings.TrimSpace(input.MinDrop)
	if minDropRaw == "" {
		minDropRaw = SupplierBalanceAlertDefaultDepletionMinDrop
	}
	minDrop, err := decimal.NewFromString(minDropRaw)
	if err != nil || minDrop.IsNegative() {
		return nil, ErrSupplierBalanceAlertInvalid
	}
	input.MinDrop = minDrop.String()
	return s.repo.UpsertDepletionGlobalSettings(ctx, input)
}

func (s *SupplierBalanceAlertService) UpdateConfig(ctx context.Context, providerID int64, input SupplierBalanceAlertConfigInput) (*SupplierBalanceAlertConfig, error) {
	if s == nil || s.repo == nil || providerID <= 0 {
		return nil, ErrSupplierBalanceAlertInvalid
	}
	threshold, err := decimal.NewFromString(strings.TrimSpace(input.Threshold))
	if err != nil || threshold.IsNegative() {
		return nil, ErrSupplierBalanceAlertInvalid
	}
	cooldown := input.CooldownSeconds
	if cooldown <= 0 {
		cooldown = int(SupplierBalanceAlertDefaultCooldown / time.Second)
	}
	if cooldown > 7*24*60*60 {
		return nil, ErrSupplierBalanceAlertInvalid
	}
	if input.DepletionWindowSecondsOverride != nil {
		window := *input.DepletionWindowSecondsOverride
		if window < int(SupplierBalanceAlertMinDepletionWindow/time.Second) ||
			window > int(SupplierBalanceAlertMaxDepletionWindow/time.Second) {
			return nil, ErrSupplierBalanceAlertInvalid
		}
	}
	if input.DepletionMinutesOverride != nil {
		minutes := *input.DepletionMinutesOverride
		if minutes < SupplierBalanceAlertMinDepletionMinutes ||
			minutes > SupplierBalanceAlertMaxDepletionMinutes {
			return nil, ErrSupplierBalanceAlertInvalid
		}
	}
	if stringOverride := strings.TrimSpace(input.DepletionMinDropOverride); stringOverride != "" {
		minDrop, parseErr := decimal.NewFromString(stringOverride)
		if parseErr != nil || minDrop.IsNegative() {
			return nil, ErrSupplierBalanceAlertInvalid
		}
	}
	return s.repo.UpsertConfig(ctx, providerID, input)
}

func (s *SupplierBalanceAlertService) ListEvents(ctx context.Context, params SupplierBalanceAlertEventListParams) (SupplierBalanceAlertEventListResult, error) {
	if s == nil || s.repo == nil {
		return SupplierBalanceAlertEventListResult{}, ErrSupplierBalanceAlertInvalid
	}
	return s.repo.ListEvents(ctx, params)
}

func (s *SupplierBalanceAlertService) DeleteEvent(ctx context.Context, eventID int64) error {
	if s == nil || s.repo == nil || eventID <= 0 {
		return ErrSupplierBalanceAlertInvalid
	}
	return s.repo.DeleteEvent(ctx, eventID)
}

// RunNow 执行一轮完整扫描。同一实例同时只允许一个扫描任务运行。
func (s *SupplierBalanceAlertService) RunNow(ctx context.Context) (SupplierBalanceAlertScanResult, error) {
	result := SupplierBalanceAlertScanResult{StartedAt: time.Now(), Providers: make([]SupplierBalanceAlertScanProviderResult, 0)}
	if s == nil || s.repo == nil || s.source == nil {
		return result, ErrSupplierBalanceAlertInvalid
	}
	select {
	case s.scanGuard <- struct{}{}:
		defer func() { <-s.scanGuard }()
	default:
		return result, ErrSupplierBalanceAlertScanBusy
	}

	providers, err := s.source.ListEnabledProviders(ctx)
	if err != nil {
		result.FinishedAt = time.Now()
		return result, fmt.Errorf("查询启用供应商失败: %w", err)
	}
	s.scanProviders(ctx, providers, &result)
	result.FinishedAt = time.Now()
	return result, nil
}

// RunForProvider 在指定供应商余额同步写库后立即检查该供应商，避免等待 15 分钟定时扫描。
// 同步失败或预警异常都不影响同步主链路，调用方只记录日志。
func (s *SupplierBalanceAlertService) RunForProvider(ctx context.Context, providerID int64) (SupplierBalanceAlertScanProviderResult, error) {
	if s == nil || s.repo == nil || s.source == nil || providerID <= 0 {
		return SupplierBalanceAlertScanProviderResult{ProviderID: providerID, Status: SupplierBalanceAlertScanStatusSkip, Message: "余额预警服务未就绪"}, ErrSupplierBalanceAlertInvalid
	}
	providers, err := s.source.ListEnabledProviders(ctx)
	if err != nil {
		return SupplierBalanceAlertScanProviderResult{ProviderID: providerID, Status: SupplierBalanceAlertScanStatusError, Message: err.Error()}, err
	}
	for _, provider := range providers {
		if provider.ID == providerID {
			return s.scanProvider(ctx, provider)
		}
	}
	return SupplierBalanceAlertScanProviderResult{ProviderID: providerID, Status: SupplierBalanceAlertScanStatusSkip, Message: "供应商未启用或不存在"}, nil
}

func (s *SupplierBalanceAlertService) scanProviders(ctx context.Context, providers []SupplierBalanceProvider, result *SupplierBalanceAlertScanResult) {
	for _, provider := range providers {
		item, _ := s.scanProvider(ctx, provider)
		result.Providers = append(result.Providers, item)
		result.Checked++
		switch item.Status {
		case SupplierBalanceAlertScanStatusSkip:
			result.Skipped++
		case SupplierBalanceAlertScanStatusError:
			result.Failed++
		}
		switch item.EventType {
		case SupplierBalanceAlertEventLow:
			result.Triggered++
		case SupplierBalanceAlertEventRecovered:
			result.Recovered++
		}
		if item.DepletionTriggered {
			result.DepletionTriggered++
		}
	}
}

func (s *SupplierBalanceAlertService) scanProvider(ctx context.Context, provider SupplierBalanceProvider) (SupplierBalanceAlertScanProviderResult, error) {
	result := SupplierBalanceAlertScanProviderResult{ProviderID: provider.ID, ProviderName: provider.Name}
	config, err := s.repo.GetConfig(ctx, provider.ID)
	if err != nil {
		if errors.Is(err, ErrSupplierBalanceAlertConfigNotFound) {
			result.Status = SupplierBalanceAlertScanStatusSkip
			result.Message = "未配置余额预警"
			return result, nil
		}
		result.Status = SupplierBalanceAlertScanStatusError
		result.Message = err.Error()
		return result, err
	}
	if config == nil || !config.Enabled || (config.Threshold.LessThanOrEqual(decimal.Zero) && !config.DepletionEnabled) {
		result.Status = SupplierBalanceAlertScanStatusSkip
		result.Message = "余额预警未启用或阈值为 0"
		if config != nil {
			if stateErr := s.repo.UpdateScanState(ctx, provider.ID, time.Now(), nil, SupplierBalanceAlertScanStatusSkip, result.Message); stateErr != nil {
				result.Message = stateErr.Error()
			}
		}
		return result, nil
	}
	if provider.LastSyncAt == nil {
		result.Status = SupplierBalanceAlertScanStatusSkip
		result.Message = "暂无本地余额数据"
		if stateErr := s.repo.UpdateScanState(ctx, provider.ID, time.Now(), nil, SupplierBalanceAlertScanStatusSkip, result.Message); stateErr != nil {
			result.Message = stateErr.Error()
		}
		return result, nil
	}

	balance, err := s.source.FetchBalance(ctx, provider)
	if err != nil {
		result.Status = SupplierBalanceAlertScanStatusError
		result.Message = err.Error()
		_ = s.repo.UpdateScanState(ctx, provider.ID, time.Now(), nil, SupplierBalanceAlertScanStatusError, result.Message)
		return result, err
	}
	result.Balance = &balance
	now := time.Now()
	if err := s.repo.UpdateScanState(ctx, provider.ID, now, &balance, SupplierBalanceAlertScanStatusOK, ""); err != nil {
		result.Status = SupplierBalanceAlertScanStatusError
		result.Message = err.Error()
		return result, err
	}

	active, err := s.repo.GetActiveLowEvent(ctx, provider.ID)
	if err != nil {
		result.Status = SupplierBalanceAlertScanStatusError
		result.Message = err.Error()
		return result, err
	}
	isLow := config.Threshold.GreaterThan(decimal.Zero) && balance.LessThan(config.Threshold)
	if isLow {
		result.Status = SupplierBalanceAlertScanStatusOK
		result.EventType = SupplierBalanceAlertEventLow
		event := SupplierBalanceAlertEvent{
			ProviderID:   provider.ID,
			ProviderCode: firstNonEmptySupplierText(provider.Code, config.ProviderCode),
			ProviderName: firstNonEmptySupplierText(provider.Name, config.ProviderName),
			EventType:    SupplierBalanceAlertEventLow,
			Status:       SupplierBalanceAlertEventActive,
			Balance:      balance,
			Threshold:    config.Threshold,
			Cooldown:     supplierBalanceAlertCooldown(config),
			ObservedAt:   now,
			LastSeenAt:   now,
		}
		if active != nil {
			if err := s.repo.TouchActiveLowEvent(ctx, active.ID, balance, now); err != nil {
				result.Status = SupplierBalanceAlertScanStatusError
				result.Message = err.Error()
				return result, err
			}
			event.ID = active.ID
		} else {
			if err := s.repo.CreateEvent(ctx, &event); err != nil {
				result.Status = SupplierBalanceAlertScanStatusError
				result.Message = err.Error()
				return result, err
			}
		}
		if s.dispatcher != nil {
			if dispatchErr := s.dispatcher.Dispatch(ctx, event); dispatchErr != nil {
				result.Message = dispatchErr.Error()
			}
		}
		return s.finishWithDepletion(ctx, provider, config, balance, now, &result)
	}

	if active == nil {
		result.Status = SupplierBalanceAlertScanStatusOK
		return s.finishWithDepletion(ctx, provider, config, balance, now, &result)
	}
	if err := s.repo.ResolveActiveLowEvent(ctx, active.ID, now, balance); err != nil {
		result.Status = SupplierBalanceAlertScanStatusError
		result.Message = err.Error()
		return result, err
	}
	recovered := SupplierBalanceAlertEvent{
		ProviderID:   provider.ID,
		ProviderCode: firstNonEmptySupplierText(provider.Code, config.ProviderCode),
		ProviderName: firstNonEmptySupplierText(provider.Name, config.ProviderName),
		EventType:    SupplierBalanceAlertEventRecovered,
		Status:       SupplierBalanceAlertEventResolved,
		Balance:      balance,
		Threshold:    config.Threshold,
		Cooldown:     supplierBalanceAlertCooldown(config),
		ObservedAt:   now,
		ResolvedAt:   &now,
		LastSeenAt:   now,
	}
	if err := s.repo.CreateEvent(ctx, &recovered); err != nil {
		result.Status = SupplierBalanceAlertScanStatusError
		result.Message = err.Error()
		return result, err
	}
	result.Status = SupplierBalanceAlertScanStatusOK
	result.EventType = SupplierBalanceAlertEventRecovered
	if s.dispatcher != nil {
		if dispatchErr := s.dispatcher.Dispatch(ctx, recovered); dispatchErr != nil {
			result.Message = dispatchErr.Error()
		}
	}
	return s.finishWithDepletion(ctx, provider, config, balance, now, &result)
}

func (s *SupplierBalanceAlertService) finishWithDepletion(ctx context.Context, provider SupplierBalanceProvider, config *SupplierBalanceAlertConfig, balance decimal.Decimal, now time.Time, result *SupplierBalanceAlertScanProviderResult) (SupplierBalanceAlertScanProviderResult, error) {
	if err := s.scanDepletion(ctx, provider, config, balance, now, result); err != nil && result.Message == "" {
		result.Message = err.Error()
	}
	return *result, nil
}

// scanDepletion 基于观测窗口内最早的有效余额快照计算消耗速率与预计耗尽时间。
// 只有「余额下降 >= 最小下降金额」且「按当前速率预计在配置分钟内耗尽」时才生成一次性事件；
// 该事件与 balance_low 独立，各自走订阅与冷却策略。
func (s *SupplierBalanceAlertService) scanDepletion(ctx context.Context, provider SupplierBalanceProvider, config *SupplierBalanceAlertConfig, balance decimal.Decimal, now time.Time, result *SupplierBalanceAlertScanProviderResult) error {
	if s == nil || s.repo == nil || config == nil || !config.DepletionEnabled {
		return nil
	}
	window := time.Duration(config.DepletionWindowSeconds) * time.Second
	if window < SupplierBalanceAlertMinDepletionWindow {
		window = SupplierBalanceAlertDefaultDepletionWindow
	}
	baseline, err := s.repo.GetBalanceBaseline(ctx, provider.ID, window, now)
	if err != nil {
		return err
	}
	if baseline == nil || baseline.Balance.LessThanOrEqual(decimal.Zero) {
		return nil
	}
	elapsed := now.Sub(baseline.CapturedAt)
	if elapsed < SupplierBalanceAlertMinDepletionWindow {
		return nil
	}
	drop := baseline.Balance.Sub(balance)
	minDrop := config.DepletionMinDrop
	if minDrop.IsNegative() {
		minDrop, _ = decimal.NewFromString(SupplierBalanceAlertDefaultDepletionMinDrop)
	}
	if drop.LessThanOrEqual(decimal.Zero) || drop.LessThan(minDrop) {
		return nil
	}
	elapsedMinutes := decimal.NewFromFloat(elapsed.Minutes())
	burnRatePerMinute := drop.Div(elapsedMinutes)
	eta := decimal.Zero
	if balance.GreaterThan(decimal.Zero) {
		eta = balance.Div(burnRatePerMinute)
		if eta.GreaterThan(decimal.NewFromInt(int64(config.DepletionMinutes))) {
			return nil
		}
	}

	etaRounded := eta.Round(2)
	burnRatePerHour := burnRatePerMinute.Mul(decimal.NewFromInt(60)).Round(4)
	windowSeconds := int(window / time.Second)
	event := SupplierBalanceAlertEvent{
		ProviderID:          provider.ID,
		ProviderCode:        firstNonEmptySupplierText(provider.Code, config.ProviderCode),
		ProviderName:        firstNonEmptySupplierText(provider.Name, config.ProviderName),
		EventType:           SupplierBalanceAlertEventDepletionExpected,
		Status:              SupplierBalanceAlertEventResolved,
		Balance:             balance,
		Threshold:           decimal.NewFromInt(int64(config.DepletionMinutes)),
		Cooldown:            supplierBalanceAlertCooldown(config),
		ObservedAt:          now,
		ResolvedAt:          &now,
		LastSeenAt:          now,
		DepletionETAMinutes: &etaRounded,
		BurnRatePerHour:     &burnRatePerHour,
		WindowSeconds:       &windowSeconds,
	}
	if err := s.repo.CreateEvent(ctx, &event); err != nil {
		return err
	}
	result.DepletionTriggered = true
	if result.EventType == "" {
		result.EventType = SupplierBalanceAlertEventDepletionExpected
	}
	if s.dispatcher != nil {
		if dispatchErr := s.dispatcher.Dispatch(ctx, event); dispatchErr != nil {
			if result.Message != "" {
				result.Message += "; "
			}
			result.Message += dispatchErr.Error()
		}
	}
	return nil
}

func supplierBalanceAlertCooldown(config *SupplierBalanceAlertConfig) time.Duration {
	if config == nil || config.CooldownSeconds <= 0 {
		return SupplierBalanceAlertDefaultCooldown
	}
	return time.Duration(config.CooldownSeconds) * time.Second
}

func firstNonEmptySupplierText(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return "供应商"
}

func (s *SupplierBalanceAlertService) Start() {
	if s == nil || s.interval <= 0 {
		return
	}
	s.lifeMu.Lock()
	if s.stopCh != nil {
		s.lifeMu.Unlock()
		return
	}
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	s.stopCh = stopCh
	s.doneCh = doneCh
	interval := s.interval
	s.lifeMu.Unlock()

	go func() {
		defer close(doneCh)
		_, _ = s.RunNow(context.Background())
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				_, _ = s.RunNow(context.Background())
			case <-stopCh:
				return
			}
		}
	}()
}

func (s *SupplierBalanceAlertService) Stop() {
	if s == nil {
		return
	}
	s.lifeMu.Lock()
	stopCh := s.stopCh
	doneCh := s.doneCh
	s.stopCh = nil
	s.doneCh = nil
	s.lifeMu.Unlock()
	if stopCh != nil {
		close(stopCh)
	}
	if doneCh != nil {
		<-doneCh
	}
}

// NewSupplierBalanceAlertSource 将供应商管理仓储中的本地余额数据适配为预警模块自己的数据源。
func NewSupplierBalanceAlertSource(providerRepo SupplierProviderRepository) SupplierBalanceSource {
	return &supplierBalanceAlertSource{providerRepo: providerRepo}
}

type supplierBalanceAlertSource struct {
	providerRepo SupplierProviderRepository
}

func (s *supplierBalanceAlertSource) ListEnabledProviders(ctx context.Context) ([]SupplierBalanceProvider, error) {
	if s == nil || s.providerRepo == nil {
		return nil, ErrSupplierBalanceAlertInvalid
	}
	enabled := true
	params := SupplierProviderListParams{Enabled: &enabled, Page: 1, PageSize: 200}
	result := make([]SupplierBalanceProvider, 0)
	for {
		providers, total, err := s.providerRepo.List(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("查询启用供应商失败: %w", err)
		}
		for _, provider := range providers {
			if provider == nil {
				continue
			}
			result = append(result, supplierBalanceProviderFromModel(provider))
		}
		if len(result) >= int(total) || len(providers) == 0 {
			break
		}
		params.Page++
	}
	return result, nil
}

func (s *supplierBalanceAlertSource) FetchBalance(_ context.Context, provider SupplierBalanceProvider) (decimal.Decimal, error) {
	if s == nil {
		return decimal.Zero, ErrSupplierBalanceAlertInvalid
	}
	if provider.LastSyncAt == nil {
		return decimal.Zero, fmt.Errorf("暂无本地余额数据")
	}
	value := provider.CurrentBalance
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return decimal.Zero, fmt.Errorf("供应商余额不是有效数字")
	}
	return decimal.NewFromFloat(value), nil
}

func supplierBalanceProviderFromModel(provider *SupplierProvider) SupplierBalanceProvider {
	return SupplierBalanceProvider{
		ID: provider.ID, Code: provider.Code, Name: provider.Name, ProviderType: provider.ProviderType,
		BaseURL: provider.BaseURL, LoginURL: provider.LoginURL, APIKeysURL: provider.APIKeysURL,
		GroupsURL: provider.GroupsURL, AvailableGroupsURL: provider.AvailableGroupsURL,
		BalanceURL: provider.BalanceURL, UsageCostURL: provider.UsageCostURL,
		Username: provider.Username, Email: provider.Email, Enabled: provider.Enabled,
		TurnstileEnabled: provider.TurnstileEnabled, CurrentBalance: provider.CurrentBalance,
		LastSyncAt: provider.LastSyncAt,
	}
}
