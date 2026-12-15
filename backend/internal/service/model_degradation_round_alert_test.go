//go:build unit

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestModelDegradationRenderArtworkValidation(t *testing.T) {
	nonce := "A1B2C3D4"
	prompt := "在画面右下角用可见的 SVG text 元素显示本次校验码：" + nonce + "。只返回一个完整的 SVG"
	require.Equal(t, nonce, modelDegradationRenderPromptNonce(prompt))
	require.Equal(t, "", modelDegradationRenderPromptNonce("没有校验码的题面"))

	ok, found := validateModelDegradationRenderArtwork(`<svg viewBox="0 0 10 10"><text>`+nonce+`</text></svg>`, nonce)
	require.True(t, ok)
	require.True(t, found)

	ok, found = validateModelDegradationRenderArtwork(`<svg viewBox="0 0 10 10"><text>NO</text></svg>`, nonce)
	require.True(t, ok)
	require.False(t, found, "有完整 SVG 但缺少校验码应返回软警告")

	ok, _ = validateModelDegradationRenderArtwork("抱歉，我无法绘制图片", nonce)
	require.False(t, ok, "非 SVG 文本不得算作产出作品")

	ok, _ = validateModelDegradationRenderArtwork("<svg><text>半截内容", nonce)
	require.False(t, ok, "缺少闭合标签不算完整 SVG")

	ok, _ = validateModelDegradationRenderArtwork("   ", nonce)
	require.False(t, ok)
}

func TestClassifyModelDegradationRunError(t *testing.T) {
	require.Equal(t, ModelDegradationFailureOutputLimit, classifyModelDegradationRunError(
		&modelDegradationUpstreamError{Message: "输出被截断", Partial: "<svg>"},
	))
	require.Equal(t, ModelDegradationFailureAuth, classifyModelDegradationRunError(
		&modelDegradationUpstreamError{Message: "上游鉴权失败", Status: 401},
	))
	require.Equal(t, ModelDegradationFailureModel, classifyModelDegradationRunError(
		&modelDegradationUpstreamError{Message: "模型不存在", Status: 404},
	))
	require.Equal(t, ModelDegradationFailureTimeout, classifyModelDegradationRunError(
		&modelDegradationUpstreamError{Message: "上游网关等待模型响应超时", Status: 504},
	))
	require.Equal(t, ModelDegradationFailureTimeout, classifyModelDegradationRunError(context.DeadlineExceeded))
	require.Equal(t, ModelDegradationFailureUpstream, classifyModelDegradationRunError(errors.New("connection reset")))

	require.Equal(t, ModelDegradationFailureConfigKey, classifyModelDegradationScheduledFailureMessage("未找到同名可用密钥"))
	require.Equal(t, ModelDegradationFailureConfigGateway, classifyModelDegradationScheduledFailureMessage("系统设置未配置 API Base URL"))
	require.Equal(t, ModelDegradationFailureConfigOther, classifyModelDegradationScheduledFailureMessage("协议无效"))
}

func TestModelDegradationScheduleRetryRoundOnlyFailedModels(t *testing.T) {
	repo := newScheduleRepoStub()
	now := time.Date(2026, 12, 15, 8, 0, 0, 0, modelDegradationScheduleLocation)
	scheduleID := int64(11)
	roundID := int64(1)
	repo.schedules = []ModelDegradationSchedule{{
		ID: 11, GroupID: 7, GroupName: "主力组", Enabled: true, CronExpr: "0 7 * * *",
		ModelIDs: []string{"m1", "m2"}, Protocol: "responses", RenderTimeoutSeconds: 900,
		CreatedBy: 5,
	}}
	repo.rounds = []ModelDegradationRound{{
		ID: 1, ScheduleID: 11, GroupID: 7, GroupName: "主力组", TriggerType: ModelDegradationRoundTriggerCron,
		Status: ModelDegradationRoundStatusPartialFailed, TotalModels: 2, SuccessModels: 1, FailedModels: 1,
		CreatedAt: time.Unix(100, 0),
	}}
	repo.roundSeq = 1
	repo.createdRuns = []*ModelDegradationRun{
		{
			ID: 100, UserID: 5, ModelID: "m1", Status: ModelDegradationStatusCompleted, RenderVerdict: ModelDegradationItemGenerated,
			TriggerSource: ModelDegradationTriggerScheduled, ScheduleID: &scheduleID, RoundID: &roundID,
			ReviewStatus: ModelDegradationReviewPending, CreatedAt: time.Unix(100, 0),
		},
		{
			ID: 101, UserID: 5, ModelID: "m2", Status: ModelDegradationStatusCompleted, RenderVerdict: ModelDegradationVerdictUnknown,
			TriggerSource: ModelDegradationTriggerScheduled, ScheduleID: &scheduleID, RoundID: &roundID,
			ReviewStatus: ModelDegradationReviewPending, CreatedAt: time.Unix(100, 1),
		},
	}
	repo.keys[scheduleKeyLookupKey(5, 7, "主力组")] = &ModelDegradationScheduleKey{ID: 1, Name: "主力组", GroupID: 7, Key: "sk-live"}
	settings := &scheduleSettingRepoStub{values: map[string]string{SettingKeyAPIBaseURL: "http://127.0.0.1:8080/v1"}}
	audit := NewModelDegradationService(repo)
	var launches []*ModelDegradationRun
	audit.startAsync = func(run *ModelDegradationRun, _ ModelDegradationInput) {
		launches = append(launches, run)
	}
	svc := NewModelDegradationScheduleService(repo, audit, &keyServiceStub{}, settings, nil)
	svc.now = func() time.Time { return now }

	updated, err := svc.RetryRound(context.Background(), 1)
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Len(t, launches, 1, "只重跑失败模型 m2")
	require.Equal(t, "m2", launches[0].ModelID)
	require.NotNil(t, launches[0].RoundID)
	require.Equal(t, int64(2), *launches[0].RoundID)

	require.Len(t, repo.rounds, 2)
	require.Equal(t, ModelDegradationRoundTriggerRetry, repo.rounds[1].TriggerType)
	require.Equal(t, 1, repo.rounds[1].TotalModels)
	require.Equal(t, ModelDegradationRoundStatusRunning, repo.rounds[1].Status)
	require.Equal(t, ModelDegradationRoundStatusPartialFailed, repo.rounds[0].Status, "原批次状态不应被重跑改写")
	require.Equal(t, ModelDegradationScheduleStatusTriggered, repo.runtimeStatus)
}

func TestModelDegradationScheduleRetryConfigFailureReusesRoundWithAllModels(t *testing.T) {
	repo := newScheduleRepoStub()
	now := time.Date(2026, 12, 15, 8, 30, 0, 0, modelDegradationScheduleLocation)
	repo.schedules = []ModelDegradationSchedule{{
		ID: 11, GroupID: 7, GroupName: "主力组", Enabled: true, CronExpr: "0 7 * * *",
		ModelIDs: []string{"m1", "m2"}, CreatedBy: 5,
	}}
	repo.rounds = []ModelDegradationRound{{
		ID: 1, ScheduleID: 11, GroupID: 7, GroupName: "主力组", TriggerType: ModelDegradationRoundTriggerCron,
		Status: ModelDegradationRoundStatusFailed, TotalModels: 2, FailedModels: 2,
		ErrorCategory: ModelDegradationFailureConfigKey, ErrorMessage: "未找到同名可用密钥",
		RepeatCount: 1, CreatedAt: time.Unix(100, 0),
	}}
	repo.roundSeq = 1
	settings := &scheduleSettingRepoStub{values: map[string]string{SettingKeyAPIBaseURL: "http://127.0.0.1:8080/v1"}}
	audit := NewModelDegradationService(repo)
	calls := 0
	audit.startAsync = func(*ModelDegradationRun, ModelDegradationInput) { calls++ }
	svc := NewModelDegradationScheduleService(repo, audit, &keyServiceStub{}, settings, nil)
	svc.now = func() time.Time { return now }

	updated, err := svc.RetryRound(context.Background(), 1)
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Equal(t, 0, calls)
	require.Empty(t, repo.createdRuns)
	require.Len(t, repo.rounds, 1, "配置仍不可用时应复用原配置失败批次")
	require.Equal(t, 2, repo.rounds[0].RepeatCount)
	require.Equal(t, 2, repo.rounds[0].TotalModels)
	require.Equal(t, ModelDegradationFailureConfigKey, repo.rounds[0].ErrorCategory)
	require.Contains(t, repo.runtimeMsg, "已连续 2 次")

	require.ErrorIs(t, func() error {
		_, retryErr := svc.RetryRound(context.Background(), 999)
		return retryErr
	}(), ErrModelDegradationRoundNotFound)
}

type alertNotifierStub struct {
	alerts []ModelDegradationAlert
}

func (s *alertNotifierStub) Notify(_ context.Context, alert ModelDegradationAlert) error {
	s.alerts = append(s.alerts, alert)
	return nil
}

func TestModelDegradationScheduleNotifyFinishedRounds(t *testing.T) {
	repo := newScheduleRepoStub()
	notifier := &alertNotifierStub{}
	svc := NewModelDegradationScheduleService(repo, NewModelDegradationService(repo), &keyServiceStub{}, &scheduleSettingRepoStub{}, notifier)
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, modelDegradationScheduleLocation)
	svc.now = func() time.Time { return now }

	// 1) 配置未就绪批次必报；处理后被标记，不重复告警。
	repo.rounds = append(repo.rounds, ModelDegradationRound{
		ID: 1, ScheduleID: 11, GroupID: 7, GroupName: "主力组", TriggerType: ModelDegradationRoundTriggerCron,
		Status: ModelDegradationRoundStatusFailed, TotalModels: 2, FailedModels: 2,
		ErrorCategory: ModelDegradationFailureConfigKey, ErrorMessage: "未找到同名可用密钥",
		LastAttemptAt: now.Add(-time.Minute), CreatedAt: now.Add(-time.Minute),
	})
	require.NoError(t, svc.NotifyFinishedRounds(context.Background()))
	require.Len(t, notifier.alerts, 1)
	require.Equal(t, ModelDegradationFailureConfigKey, notifier.alerts[0].ErrorCategory)
	require.Equal(t, 2, notifier.alerts[0].FailedModels)
	require.NoError(t, svc.NotifyFinishedRounds(context.Background()))
	require.Len(t, notifier.alerts, 1, "同一批次只处理一次通知")

	// 2) 整轮全部失败必报（即使无配置错误）。
	repo.rounds = append(repo.rounds, ModelDegradationRound{
		ID: 2, ScheduleID: 12, GroupID: 8, GroupName: "备用组", TriggerType: ModelDegradationRoundTriggerCron,
		Status: ModelDegradationRoundStatusFailed, TotalModels: 1, FailedModels: 1,
		ErrorMessage: "上游失败", LastAttemptAt: now.Add(-time.Minute), CreatedAt: now.Add(-time.Minute),
	})
	require.NoError(t, svc.NotifyFinishedRounds(context.Background()))
	require.Len(t, notifier.alerts, 2)
	require.Equal(t, ModelDegradationRoundStatusFailed, notifier.alerts[1].Status)

	// 3) 单轮部分失败不告警；连续两轮部分失败才告警（带冷却）。
	prior := ModelDegradationRound{
		ID: 3, ScheduleID: 13, GroupID: 9, GroupName: "连续组", TriggerType: ModelDegradationRoundTriggerCron,
		Status: ModelDegradationRoundStatusPartialFailed, TotalModels: 2, SuccessModels: 1, FailedModels: 1,
		LastAttemptAt: now.Add(-2 * time.Hour), CreatedAt: now.Add(-2 * time.Hour),
	}
	repo.rounds = append(repo.rounds, prior)
	require.NoError(t, svc.NotifyFinishedRounds(context.Background()))
	require.Len(t, notifier.alerts, 2, "孤立的一轮部分失败不告警")

	// 紧随其后的部分失败：上一轮也存在失败模型，作为「连续失败」告警；
	// 上一轮只是被扫描未实际告警，不受冷却误伤。
	recentPartial := ModelDegradationRound{
		ID: 4, ScheduleID: 13, GroupID: 9, GroupName: "连续组", TriggerType: ModelDegradationRoundTriggerCron,
		Status: ModelDegradationRoundStatusPartialFailed, TotalModels: 2, SuccessModels: 1, FailedModels: 1,
		LastAttemptAt: now.Add(-20 * time.Minute), CreatedAt: now.Add(-20 * time.Minute),
	}
	repo.rounds = append(repo.rounds, recentPartial)
	require.NoError(t, svc.NotifyFinishedRounds(context.Background()))
	require.Len(t, notifier.alerts, 3)
	require.Equal(t, ModelDegradationRoundStatusPartialFailed, notifier.alerts[2].Status)
	require.Equal(t, int64(4), notifier.alerts[2].RoundID)

	// 下一轮仍部分失败：上一轮有失败，但 12 小时冷却期内已告警，不再发送。
	thirdPartial := ModelDegradationRound{
		ID: 5, ScheduleID: 13, GroupID: 9, GroupName: "连续组", TriggerType: ModelDegradationRoundTriggerCron,
		Status: ModelDegradationRoundStatusPartialFailed, TotalModels: 2, SuccessModels: 1, FailedModels: 1,
		LastAttemptAt: now.Add(-10 * time.Minute), CreatedAt: now.Add(-10 * time.Minute),
	}
	repo.rounds = append(repo.rounds, thirdPartial)
	require.NoError(t, svc.NotifyFinishedRounds(context.Background()))
	require.Len(t, notifier.alerts, 3, "冷却期内不重复告警")
}

func TestModelDegradationScheduleListRoundsIncludesConfigFailurePending(t *testing.T) {
	repo := newScheduleRepoStub()
	repo.rounds = []ModelDegradationRound{
		{
			ID: 1, ScheduleID: 11, GroupID: 7, GroupName: "主力组", Status: ModelDegradationRoundStatusFailed,
			TotalModels: 2, FailedModels: 2, ErrorCategory: ModelDegradationFailureConfigKey,
		},
		{
			ID: 2, ScheduleID: 12, GroupID: 8, GroupName: "备用组", Status: ModelDegradationRoundStatusSuccess,
			TotalModels: 1, SuccessModels: 1,
		},
	}
	repo.reviewCounts = map[string]int{ModelDegradationReviewPending: 1, ModelDegradationReviewApproved: 3}
	svc := NewModelDegradationScheduleService(repo, NewModelDegradationService(repo), &keyServiceStub{}, &scheduleSettingRepoStub{}, nil)
	rounds, counts, err := svc.ListScheduledRounds(context.Background(), ModelDegradationRoundFilter{ReviewStatus: ModelDegradationReviewPending})
	require.NoError(t, err)
	require.Len(t, rounds, 1)
	require.Equal(t, int64(1), rounds[0].ID)
	require.Equal(t, 4, counts["total"])
}

type supplierAlertNotifierStub struct {
	events []SupplierModelDegradationAlertEvent
	err    error
}

func (s *supplierAlertNotifierStub) DispatchModelDegradationAlert(_ context.Context, event SupplierModelDegradationAlertEvent) error {
	s.events = append(s.events, event)
	return s.err
}

func TestSupplierChannelAlertNotifierMapsEvent(t *testing.T) {
	dispatcher := &supplierAlertNotifierStub{}
	notifier := newSupplierChannelAlertNotifier(dispatcher)
	require.NotNil(t, notifier)

	occurred := time.Date(2026, 12, 15, 7, 0, 0, 0, time.UTC)
	err := notifier.Notify(context.Background(), ModelDegradationAlert{
		RoundID: 7, ScheduleID: 11, GroupID: 12, GroupName: "主力组",
		TriggerType: ModelDegradationRoundTriggerCron, Status: ModelDegradationRoundStatusPartialFailed,
		TotalModels: 2, SuccessModels: 1, FailedModels: 1, FailedModelIDs: []string{"gpt-5.2"},
		ErrorCategory: ModelDegradationFailureTimeout, ErrorMessage: "上游超时", OccurredAt: occurred,
	})
	require.NoError(t, err)
	require.Len(t, dispatcher.events, 1)
	event := dispatcher.events[0]
	require.Equal(t, int64(7), event.RoundID)
	require.Equal(t, int64(11), event.ScheduleID)
	require.Equal(t, int64(12), event.GroupID)
	require.Equal(t, "主力组", event.GroupName)
	require.Equal(t, ModelDegradationRoundStatusPartialFailed, event.RoundStatus)
	require.Equal(t, []string{"gpt-5.2"}, event.FailedModelIDs)
	require.Equal(t, ModelDegradationFailureTimeout, event.FailureCategory)
	require.Equal(t, "上游超时", event.FailureMessage)
	require.Equal(t, occurred, event.ObservedAt)
	require.Nil(t, newSupplierChannelAlertNotifier(nil))
}
