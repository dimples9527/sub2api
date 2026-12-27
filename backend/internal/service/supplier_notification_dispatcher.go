package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	supplierNotificationDispatcherInterval = 30 * time.Second
	supplierNotificationDispatcherBatch    = 50
	supplierNotificationMaxAttempts        = 4
)

// SupplierGroupAccountAbnormalCooldown 是「分组账号异常」的冷却时长。
//
// 刻意比余额预警默认的 1 小时长：账号样本不足是一个**持续状态**而不是一次事件
// （渠道出不了某个模型时会一直不满足样本要求），而择优任务每 180s 就会判定一次。
// 沿用 1 小时等于每天给同一个卡住的账号推 24 条重复消息。
const SupplierGroupAccountAbnormalCooldown = 6 * time.Hour

type SupplierNotificationDispatcher struct {
	repo        SupplierNotificationRepository
	sender      SupplierNotificationSender
	interval    time.Duration
	batchSize   int
	retryDelays []time.Duration
	runGuard    chan struct{}
	lifeMu      sync.Mutex
	stopCh      chan struct{}
	doneCh      chan struct{}
}

func NewSupplierNotificationDispatcher(repo SupplierNotificationRepository, sender SupplierNotificationSender) *SupplierNotificationDispatcher {
	return &SupplierNotificationDispatcher{
		repo:        repo,
		sender:      sender,
		interval:    supplierNotificationDispatcherInterval,
		batchSize:   supplierNotificationDispatcherBatch,
		retryDelays: []time.Duration{time.Second, 5 * time.Second, 30 * time.Second},
		runGuard:    make(chan struct{}, 1),
	}
}

func (d *SupplierNotificationDispatcher) SetInterval(interval time.Duration) {
	if d == nil || interval <= 0 {
		return
	}
	d.interval = interval
}

func (d *SupplierNotificationDispatcher) Dispatch(ctx context.Context, event SupplierBalanceAlertEvent) error {
	if d == nil || d.repo == nil {
		return ErrSupplierNotificationInvalid
	}
	if !isValidSupplierNotificationEventType(event.EventType) || event.ProviderID <= 0 {
		return ErrSupplierNotificationInvalid
	}
	channels, err := d.repo.ListChannels(ctx)
	if err != nil {
		return fmt.Errorf("查询启用供应商通知渠道失败: %w", err)
	}
	payload := supplierNotificationPayloadFromEvent(event)
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("编码供应商通知载荷失败: %w", err)
	}
	now := time.Now()
	cooldown := event.Cooldown
	if cooldown <= 0 {
		cooldown = SupplierBalanceAlertDefaultCooldown
	}
	var dispatchErr error
	for _, channel := range channels {
		if !channel.Enabled || channel.ID <= 0 {
			continue
		}
		subscriptions, listErr := d.repo.ListMatchingSubscriptions(ctx, channel.ID, event.ProviderID, event.EventType)
		if listErr != nil {
			dispatchErr = errors.Join(dispatchErr, fmt.Errorf("查询渠道 %d 的通知订阅失败: %w", channel.ID, listErr))
			continue
		}
		if len(subscriptions) == 0 {
			continue
		}
		claimed, claimErr := d.repo.ClaimCooldown(ctx, channel.ID, event.ProviderID, event.EventType, now, now.Add(cooldown))
		if claimErr != nil {
			dispatchErr = errors.Join(dispatchErr, fmt.Errorf("占用渠道 %d 的通知冷却失败: %w", channel.ID, claimErr))
			continue
		}
		if !claimed {
			continue
		}
		eventID := event.ID
		var eventIDPtr *int64
		if eventID > 0 {
			eventIDPtr = &eventID
		}
		delivery := &SupplierNotificationDeliveryRecord{
			ChannelID:     channel.ID,
			ChannelName:   channel.Name,
			EventID:       eventIDPtr,
			ProviderID:    event.ProviderID,
			ProviderName:  event.ProviderName,
			EventType:     event.EventType,
			Status:        SupplierNotificationDeliveryPending,
			PayloadJSON:   payloadJSON,
			NextAttemptAt: now,
		}
		if createErr := d.repo.CreateDelivery(ctx, delivery); createErr != nil {
			dispatchErr = errors.Join(dispatchErr, fmt.Errorf("创建渠道 %d 的通知投递失败: %w", channel.ID, createErr))
		}
	}
	return dispatchErr
}

// DispatchGroupChanged 保存一次分组变化事件，并按订阅和冷却策略创建投递记录。
func (d *SupplierNotificationDispatcher) DispatchGroupChanged(ctx context.Context, event SupplierGroupChangeEvent) error {
	if d == nil || d.repo == nil {
		return ErrSupplierNotificationInvalid
	}
	if event.ProviderID <= 0 || event.Changes.Empty() {
		return ErrSupplierNotificationInvalid
	}
	if event.EventType == "" {
		event.EventType = SupplierGroupChangeEventType
	}
	if event.EventType != SupplierGroupChangeEventType || !isValidSupplierNotificationEventType(event.EventType) {
		return ErrSupplierNotificationInvalid
	}
	if event.ChangeCount <= 0 {
		event.ChangeCount = event.Changes.Count()
	}
	if event.ObservedAt.IsZero() {
		event.ObservedAt = time.Now()
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = event.ObservedAt
	}
	if err := d.repo.CreateGroupChangeEvent(ctx, &event); err != nil {
		return fmt.Errorf("保存供应商分组变化事件失败: %w", err)
	}

	channels, err := d.repo.ListChannels(ctx)
	if err != nil {
		return fmt.Errorf("查询启用供应商通知渠道失败: %w", err)
	}
	groupEventID := event.ID
	changes := event.Changes
	payloadJSON, err := json.Marshal(SupplierNotificationEventPayload{
		GroupChangeEventID: &groupEventID,
		ProviderID:         event.ProviderID,
		ProviderCode:       event.ProviderCode,
		ProviderName:       event.ProviderName,
		EventType:          event.EventType,
		ObservedAt:         event.ObservedAt,
		GroupChanges:       &changes,
	})
	if err != nil {
		return fmt.Errorf("编码供应商分组变化通知载荷失败: %w", err)
	}

	now := time.Now()
	var dispatchErr error
	for _, channel := range channels {
		if !channel.Enabled || channel.ID <= 0 {
			continue
		}
		subscriptions, listErr := d.repo.ListMatchingSubscriptions(ctx, channel.ID, event.ProviderID, event.EventType)
		if listErr != nil {
			dispatchErr = errors.Join(dispatchErr, fmt.Errorf("查询渠道 %d 的通知订阅失败: %w", channel.ID, listErr))
			continue
		}
		if len(subscriptions) == 0 {
			continue
		}
		claimed, claimErr := d.repo.ClaimCooldown(ctx, channel.ID, event.ProviderID, event.EventType, now, now.Add(SupplierBalanceAlertDefaultCooldown))
		if claimErr != nil {
			dispatchErr = errors.Join(dispatchErr, fmt.Errorf("占用渠道 %d 的通知冷却失败: %w", channel.ID, claimErr))
			continue
		}
		if !claimed {
			continue
		}
		delivery := &SupplierNotificationDeliveryRecord{
			ChannelID:          channel.ID,
			ChannelName:        channel.Name,
			GroupChangeEventID: &groupEventID,
			ProviderID:         event.ProviderID,
			ProviderName:       event.ProviderName,
			EventType:          event.EventType,
			Status:             SupplierNotificationDeliveryPending,
			PayloadJSON:        payloadJSON,
			NextAttemptAt:      now,
		}
		if createErr := d.repo.CreateDelivery(ctx, delivery); createErr != nil {
			dispatchErr = errors.Join(dispatchErr, fmt.Errorf("创建渠道 %d 的通知投递失败: %w", channel.ID, createErr))
		}
	}
	return dispatchErr
}

// DispatchGroupAccountAbnormal 派发一次「分组账号异常」通知。
//
// 与供应商维度事件的差别：这里没有 provider，订阅匹配走 group_id、冷却落在独立表
// supplier_group_notification_cooldowns（见迁移 246）。只推异常、不推恢复。
func (d *SupplierNotificationDispatcher) DispatchGroupAccountAbnormal(ctx context.Context, event SupplierGroupAccountAbnormalEvent) error {
	if d == nil || d.repo == nil {
		return ErrSupplierNotificationInvalid
	}
	if event.GroupID <= 0 || len(event.Accounts) == 0 {
		return ErrSupplierNotificationInvalid
	}
	if event.ObservedAt.IsZero() {
		event.ObservedAt = time.Now()
	}
	eventType := SupplierGroupAccountAbnormalEventType
	payloadJSON, err := json.Marshal(SupplierNotificationEventPayload{
		GroupID:          event.GroupID,
		GroupName:        event.GroupName,
		EventType:        eventType,
		ObservedAt:       event.ObservedAt,
		AbnormalAccounts: event.Accounts,
	})
	if err != nil {
		return fmt.Errorf("编码分组账号异常通知载荷失败: %w", err)
	}

	channels, err := d.repo.ListChannels(ctx)
	if err != nil {
		return fmt.Errorf("查询启用供应商通知渠道失败: %w", err)
	}
	now := time.Now()
	groupID := event.GroupID
	var dispatchErr error
	for _, channel := range channels {
		if !channel.Enabled || channel.ID <= 0 {
			continue
		}
		subscriptions, listErr := d.repo.ListMatchingGroupSubscriptions(ctx, channel.ID, event.GroupID, eventType)
		if listErr != nil {
			dispatchErr = errors.Join(dispatchErr, fmt.Errorf("查询渠道 %d 的分组通知订阅失败: %w", channel.ID, listErr))
			continue
		}
		if len(subscriptions) == 0 {
			continue
		}
		claimed, claimErr := d.repo.ClaimGroupCooldown(ctx, channel.ID, event.GroupID, eventType, now, now.Add(SupplierGroupAccountAbnormalCooldown))
		if claimErr != nil {
			dispatchErr = errors.Join(dispatchErr, fmt.Errorf("占用渠道 %d 的分组通知冷却失败: %w", channel.ID, claimErr))
			continue
		}
		if !claimed {
			continue
		}
		// ProviderID 留 0：仓储层会把它写成 NULL，分组事件没有供应商。
		delivery := &SupplierNotificationDeliveryRecord{
			ChannelID:     channel.ID,
			ChannelName:   channel.Name,
			GroupID:       &groupID,
			EventType:     eventType,
			Status:        SupplierNotificationDeliveryPending,
			PayloadJSON:   payloadJSON,
			NextAttemptAt: now,
		}
		if createErr := d.repo.CreateDelivery(ctx, delivery); createErr != nil {
			dispatchErr = errors.Join(dispatchErr, fmt.Errorf("创建渠道 %d 的通知投递失败: %w", channel.ID, createErr))
		}
	}
	return dispatchErr
}

// SupplierModelDegradationAlertDispatchCooldown 是定时鹈鹕告警在渠道维度的去重窗口。
//
// 告警本身已有批次级的通知去重与连续失败 12 小时冷却；这里只需要挡住多实例并发扫描
// 同时派发同一轮告警造成的重复投递，因此窗口取得很短。
const SupplierModelDegradationAlertDispatchCooldown = time.Minute

// DispatchModelDegradationAlert 派发一次「定时鹈鹕测试告警」。
//
// 该事件属于分组维度：按 group 订阅匹配，无供应商；冷却落在
// supplier_group_notification_cooldowns（与分组账号异常同表、不同 event_type 隔离）。
func (d *SupplierNotificationDispatcher) DispatchModelDegradationAlert(ctx context.Context, event SupplierModelDegradationAlertEvent) error {
	if d == nil || d.repo == nil {
		return ErrSupplierNotificationInvalid
	}
	if event.GroupID <= 0 || event.ScheduleID <= 0 || event.RoundID <= 0 {
		return ErrSupplierNotificationInvalid
	}
	if event.ObservedAt.IsZero() {
		event.ObservedAt = time.Now()
	}
	eventType := SupplierModelDegradationAlertEventType
	failedModels := event.FailedModelIDs
	if failedModels == nil {
		failedModels = []string{}
	}
	payloadJSON, err := json.Marshal(SupplierNotificationEventPayload{
		GroupID:         event.GroupID,
		GroupName:       event.GroupName,
		EventType:       eventType,
		ObservedAt:      event.ObservedAt,
		ScheduleID:      event.ScheduleID,
		RoundID:         event.RoundID,
		TriggerType:     event.TriggerType,
		RoundStatus:     event.RoundStatus,
		TotalModels:     event.TotalModels,
		SuccessModels:   event.SuccessModels,
		FailedModels:    event.FailedModels,
		FailedModelIDs:  failedModels,
		FailureCategory: event.FailureCategory,
		FailureMessage:  event.FailureMessage,
	})
	if err != nil {
		return fmt.Errorf("编码定时鹈鹕测试告警通知载荷失败: %w", err)
	}

	channels, err := d.repo.ListChannels(ctx)
	if err != nil {
		return fmt.Errorf("查询启用供应商通知渠道失败: %w", err)
	}
	now := time.Now()
	groupID := event.GroupID
	var dispatchErr error
	for _, channel := range channels {
		if !channel.Enabled || channel.ID <= 0 {
			continue
		}
		subscriptions, listErr := d.repo.ListMatchingGroupSubscriptions(ctx, channel.ID, event.GroupID, eventType)
		if listErr != nil {
			dispatchErr = errors.Join(dispatchErr, fmt.Errorf("查询渠道 %d 的分组通知订阅失败: %w", channel.ID, listErr))
			continue
		}
		if len(subscriptions) == 0 {
			continue
		}
		claimed, claimErr := d.repo.ClaimGroupCooldown(ctx, channel.ID, event.GroupID, eventType, now, now.Add(SupplierModelDegradationAlertDispatchCooldown))
		if claimErr != nil {
			dispatchErr = errors.Join(dispatchErr, fmt.Errorf("占用渠道 %d 的告警通知冷却失败: %w", channel.ID, claimErr))
			continue
		}
		if !claimed {
			continue
		}
		// ProviderID 留 0：仓储层写成 NULL，分组维度告警没有供应商。
		delivery := &SupplierNotificationDeliveryRecord{
			ChannelID:     channel.ID,
			ChannelName:   channel.Name,
			GroupID:       &groupID,
			EventType:     eventType,
			Status:        SupplierNotificationDeliveryPending,
			PayloadJSON:   payloadJSON,
			NextAttemptAt: now,
		}
		if createErr := d.repo.CreateDelivery(ctx, delivery); createErr != nil {
			dispatchErr = errors.Join(dispatchErr, fmt.Errorf("创建渠道 %d 的告警通知投递失败: %w", channel.ID, createErr))
		}
	}
	return dispatchErr
}

// supportedSupplierNotificationEventTypes 是当前供应商通知模块支持的事件类型单一来源。
// 新增类型时必须同步更新迁移中订阅、投递、冷却三张表的 event_type 约束。
var supportedSupplierNotificationEventTypes = []string{
	SupplierBalanceAlertEventLow, SupplierBalanceAlertEventRecovered,
	SupplierBalanceAlertEventDepletionExpected,
	SupplierCostAlertEventOverrun, SupplierCostAlertEventRecovered,
	SupplierAccountCostAlertEventOverrun, SupplierAccountCostAlertEventRecovered,
	SupplierGroupChangeEventType, SupplierGroupAccountAbnormalEventType,
	SupplierModelDegradationAlertEventType,
}

// isValidSupplierNotificationEventType 判断当前供应商通知模块支持的事件类型。
func isValidSupplierNotificationEventType(eventType string) bool {
	for _, supported := range supportedSupplierNotificationEventTypes {
		if eventType == supported {
			return true
		}
	}
	return false
}

func supplierNotificationPayloadFromEvent(event SupplierBalanceAlertEvent) SupplierNotificationEventPayload {
	observedAt := event.ObservedAt
	if observedAt.IsZero() {
		observedAt = time.Now()
	}
	var eventID *int64
	if event.ID > 0 {
		id := event.ID
		eventID = &id
	}
	return SupplierNotificationEventPayload{
		EventID:      eventID,
		ProviderID:   event.ProviderID,
		ProviderCode: event.ProviderCode,
		ProviderName: event.ProviderName,
		EventType:    event.EventType,
		Status:       event.Status,
		Balance:      event.Balance,
		Threshold:    event.Threshold,
		ObservedAt:   observedAt,
		ResolvedAt:   event.ResolvedAt,
		AccountID:           event.AccountID,
		AccountName:         event.AccountName,
		UpstreamKey:         event.UpstreamKey,
		DepletionETAMinutes: event.DepletionETAMinutes,
		BurnRatePerHour:     event.BurnRatePerHour,
		WindowSeconds:       event.WindowSeconds,
	}
}

func (d *SupplierNotificationDispatcher) RunDue(ctx context.Context) error {
	if d == nil || d.repo == nil || d.sender == nil {
		return ErrSupplierNotificationInvalid
	}
	select {
	case d.runGuard <- struct{}{}:
		defer func() { <-d.runGuard }()
	default:
		return nil
	}
	items, err := d.repo.ListDueDeliveries(ctx, time.Now(), d.batchSize)
	if err != nil {
		return fmt.Errorf("查询待处理供应商通知失败: %w", err)
	}
	var runErr error
	for i := range items {
		if err := d.processDelivery(ctx, items[i].ID); err != nil {
			runErr = errors.Join(runErr, err)
		}
	}
	return runErr
}

func (d *SupplierNotificationDispatcher) processDelivery(ctx context.Context, deliveryID int64) error {
	claimed, err := d.repo.ClaimDelivery(ctx, deliveryID)
	if err != nil {
		return err
	}
	if !claimed {
		return nil
	}
	delivery, err := d.repo.GetDelivery(ctx, deliveryID)
	if err != nil {
		return err
	}
	if delivery == nil {
		return ErrSupplierNotificationDeliveryNotFound
	}
	attempt := &SupplierNotificationDeliveryAttempt{
		DeliveryID:    delivery.ID,
		AttemptNumber: delivery.AttemptCount,
		Status:        "sending",
		AttemptedAt:   time.Now(),
	}
	if attempt.AttemptNumber <= 0 {
		attempt.AttemptNumber = 1
	}
	if err := d.repo.CreateAttempt(ctx, attempt); err != nil {
		return err
	}
	channel, err := d.repo.GetChannel(ctx, delivery.ChannelID)
	if err != nil {
		return d.finishDeliveryFailure(ctx, delivery, attempt, 0, "查询通知渠道失败", "")
	}
	var payload SupplierNotificationEventPayload
	if err := json.Unmarshal(delivery.PayloadJSON, &payload); err != nil {
		return d.finishDeliveryFailure(ctx, delivery, attempt, 0, "解析通知载荷失败", "")
	}
	result, sendErr := d.sender.Send(ctx, *channel, payload)
	if sendErr != nil {
		return d.finishDeliveryFailure(ctx, delivery, attempt, result.HTTPStatus, sendErr.Error(), result.ResponseBody)
	}
	finishedAt := time.Now()
	attempt.Status = "succeeded"
	attempt.HTTPStatus = result.HTTPStatus
	attempt.ResponseBody = sanitizeSupplierNotificationText(result.ResponseBody)
	attempt.FinishedAt = &finishedAt
	if err := d.repo.UpdateAttempt(ctx, attempt); err != nil {
		return err
	}
	delivery.Status = SupplierNotificationDeliveryDelivered
	delivery.LastError = ""
	delivery.SentAt = &finishedAt
	delivery.NextAttemptAt = finishedAt
	if err := d.repo.UpdateDelivery(ctx, delivery); err != nil {
		return err
	}
	return nil
}

func (d *SupplierNotificationDispatcher) finishDeliveryFailure(ctx context.Context, delivery *SupplierNotificationDeliveryRecord, attempt *SupplierNotificationDeliveryAttempt, httpStatus int, message, responseBody string) error {
	finishedAt := time.Now()
	attempt.Status = "failed"
	attempt.HTTPStatus = httpStatus
	attempt.ErrorMessage = truncateSupplierNotificationText(message, 2000)
	attempt.ResponseBody = sanitizeSupplierNotificationText(responseBody)
	attempt.FinishedAt = &finishedAt
	if err := d.repo.UpdateAttempt(ctx, attempt); err != nil {
		return err
	}
	delivery.LastError = truncateSupplierNotificationText(message, 2000)
	if delivery.AttemptCount < supplierNotificationMaxAttempts {
		delivery.Status = SupplierNotificationDeliveryPending
		delivery.NextAttemptAt = finishedAt.Add(d.retryDelay(delivery.AttemptCount))
	} else {
		delivery.Status = SupplierNotificationDeliveryFailed
		delivery.NextAttemptAt = finishedAt
	}
	return d.repo.UpdateDelivery(ctx, delivery)
}

func (d *SupplierNotificationDispatcher) retryDelay(attemptCount int) time.Duration {
	index := attemptCount - 1
	if index < 0 || index >= len(d.retryDelays) {
		return 0
	}
	return d.retryDelays[index]
}

func (d *SupplierNotificationDispatcher) Start() {
	if d == nil || d.repo == nil || d.sender == nil || d.interval <= 0 {
		return
	}
	d.lifeMu.Lock()
	if d.stopCh != nil {
		d.lifeMu.Unlock()
		return
	}
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	d.stopCh = stopCh
	d.doneCh = doneCh
	interval := d.interval
	d.lifeMu.Unlock()
	go func() {
		defer close(doneCh)
		_ = d.RunDue(context.Background())
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				_ = d.RunDue(context.Background())
			case <-stopCh:
				return
			}
		}
	}()
}

func (d *SupplierNotificationDispatcher) Stop() {
	if d == nil {
		return
	}
	d.lifeMu.Lock()
	stopCh := d.stopCh
	doneCh := d.doneCh
	d.stopCh = nil
	d.doneCh = nil
	d.lifeMu.Unlock()
	if stopCh != nil {
		close(stopCh)
	}
	if doneCh != nil {
		<-doneCh
	}
}
