package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNormalizeSupplierAccountHealthGuardConfigUsesDefaultsAndCleansValues(t *testing.T) {
	config := normalizeSupplierAccountHealthGuardConfig(SupplierAccountHealthGuardConfig{
		AccountIDs: []int64{3, 0, -1, 3, 2},
		AccountModels: map[int64]string{
			0: "invalid",
			2: "  gpt-account  ",
			3: " ",
		},
		PlatformModels: map[string]string{
			" OpenAI ": "  gpt-platform ",
			"":         "invalid",
		},
		PlatformLatencyMs: map[string]int64{
			" OpenAI ": 1200,
			"claude":   0,
		},
	})

	require.Equal(t, 200, config.MaxAccountsPerRun)
	require.Equal(t, 3, config.Concurrency)
	require.Equal(t, 30, config.TimeoutPerAccountSeconds)
	require.Equal(t, 3, config.FailureThreshold)
	require.Equal(t, 3, config.SlowThreshold)
	require.Equal(t, 2, config.RecoveryThreshold)
	require.Equal(t, int64(15000), config.HealthyLatencyMs)
	require.Equal(t, []int64{2, 3}, config.AccountIDs)
	require.Equal(t, map[int64]string{2: "gpt-account"}, config.AccountModels)
	require.Equal(t, map[string]string{"openai": "gpt-platform"}, config.PlatformModels)
	require.Equal(t, map[string]int64{"openai": 1200}, config.PlatformLatencyMs)
}

func TestSupplierAccountHealthGuardEvaluateResult(t *testing.T) {
	tests := []struct {
		name       string
		contextErr error
		runErr     error
		result     *ScheduledTestResult
		latencyMs  int64
		limitMs    int64
		wantStatus string
	}{
		{name: "健康", result: &ScheduledTestResult{Status: "success"}, latencyMs: 100, limitMs: 1000, wantStatus: SupplierAccountHealthGuardStatusHealthy},
		{name: "慢响应", result: &ScheduledTestResult{Status: "success"}, latencyMs: 1501, limitMs: 1500, wantStatus: SupplierAccountHealthGuardStatusSlow},
		{name: "测试失败", result: &ScheduledTestResult{Status: "failed", ErrorMessage: "上游错误"}, wantStatus: SupplierAccountHealthGuardStatusFailed},
		{name: "运行错误", runErr: errors.New("连接失败"), wantStatus: SupplierAccountHealthGuardStatusFailed},
		{name: "账号超时", contextErr: context.DeadlineExceeded, wantStatus: SupplierAccountHealthGuardStatusFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, _ := supplierAccountHealthGuardEvaluateResult(tt.contextErr, tt.runErr, tt.result, tt.latencyMs, tt.limitMs)
			require.Equal(t, tt.wantStatus, status)
		})
	}
}

func TestSupplierAccountHealthGuardNextSchedulingState(t *testing.T) {
	config := SupplierAccountHealthGuardConfig{FailureThreshold: 3, SlowThreshold: 2, RecoveryThreshold: 2}
	tests := []struct {
		name            string
		item            SupplierAccountHealthGuardRunItem
		wantSchedulable bool
		wantAction      string
	}{
		{name: "连续失败后暂停", item: SupplierAccountHealthGuardRunItem{Status: SupplierAccountHealthGuardStatusFailed, SchedulableBefore: true, ConsecutiveFailed: 3}, wantSchedulable: false, wantAction: SupplierAccountHealthGuardActionDisabled},
		{name: "连续慢响应后暂停", item: SupplierAccountHealthGuardRunItem{Status: SupplierAccountHealthGuardStatusSlow, SchedulableBefore: true, ConsecutiveSlow: 2}, wantSchedulable: false, wantAction: SupplierAccountHealthGuardActionDisabled},
		{name: "连续健康后恢复", item: SupplierAccountHealthGuardRunItem{Status: SupplierAccountHealthGuardStatusHealthy, SchedulableBefore: false, ConsecutiveHealthy: 2}, wantSchedulable: true, wantAction: SupplierAccountHealthGuardActionRecovered},
		{name: "未达到阈值保持状态", item: SupplierAccountHealthGuardRunItem{Status: SupplierAccountHealthGuardStatusFailed, SchedulableBefore: true, ConsecutiveFailed: 2}, wantSchedulable: true, wantAction: SupplierAccountHealthGuardActionNone},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schedulable, action, _ := supplierAccountHealthGuardNextSchedulingState(config, tt.item)
			require.Equal(t, tt.wantSchedulable, schedulable)
			require.Equal(t, tt.wantAction, action)
		})
	}
}

// 以下桩对象只暴露健康守护运行所需的最小依赖。
type supplierAccountHealthGuardRepoStub struct {
	candidates []SupplierAccountHealthGuardCandidate
	err        error
	// causes 让用例直接指定「为什么在候选里查不到」；nil 表示诊断没给出结论（沿用笼统文案）。
	causes    map[int64]SupplierAccountHealthGuardUnavailableCause
	causesErr error
	// causeQueryIDs 记录诊断查询收到的账号 ID：只有候选为空的账号才该被查，
	// 这条是「别为了填文案给每个账号都多查一次库」的守卫。
	causeQueryIDs [][]int64
	// snapshotCalls 记录分组监控快照的写入来源，用于确认守护跑完后确实记了一次。
	snapshotCalls []string
	snapshotErr   error
}

func (s *supplierAccountHealthGuardRepoStub) ListAccountHealthGuardCandidates(context.Context) ([]SupplierAccountHealthGuardCandidate, error) {
	return append([]SupplierAccountHealthGuardCandidate(nil), s.candidates...), s.err
}

func (s *supplierAccountHealthGuardRepoStub) ListAccountHealthGuardUnavailableReasons(_ context.Context, accountIDs []int64) (map[int64]SupplierAccountHealthGuardUnavailableCause, error) {
	s.causeQueryIDs = append(s.causeQueryIDs, append([]int64(nil), accountIDs...))
	if s.causesErr != nil {
		return nil, s.causesErr
	}
	return s.causes, nil
}

func (s *supplierAccountHealthGuardRepoStub) RecordGroupMonitorSnapshots(_ context.Context, source string) error {
	s.snapshotCalls = append(s.snapshotCalls, source)
	return s.snapshotErr
}

type supplierAccountHealthGuardAccountStoreStub struct {
	mu           sync.Mutex
	setCalls     []supplierAccountHealthGuardSetCall
	extraUpdates map[int64]map[string]any
	setErr       error
	updateErr    error
}

type supplierAccountHealthGuardSetCall struct {
	accountID   int64
	schedulable bool
}

func (s *supplierAccountHealthGuardAccountStoreStub) UpdateExtra(_ context.Context, accountID int64, updates map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.updateErr != nil {
		return s.updateErr
	}
	if s.extraUpdates == nil {
		s.extraUpdates = map[int64]map[string]any{}
	}
	copied := make(map[string]any, len(updates))
	for key, value := range updates {
		copied[key] = value
	}
	s.extraUpdates[accountID] = copied
	return nil
}

func (s *supplierAccountHealthGuardAccountStoreStub) SetSchedulable(_ context.Context, accountID int64, schedulable bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.setCalls = append(s.setCalls, supplierAccountHealthGuardSetCall{accountID: accountID, schedulable: schedulable})
	return s.setErr
}

type supplierAccountHealthGuardTesterStub struct {
	mu      sync.Mutex
	results map[int64]*ScheduledTestResult
	errs    map[int64]error
	calls   []supplierAccountHealthGuardTestCall
	fn      func(context.Context, int64, string) (*ScheduledTestResult, error)
}

type supplierAccountHealthGuardTestCall struct {
	accountID int64
	modelID   string
}

func (s *supplierAccountHealthGuardTesterStub) runTestBackground(ctx context.Context, accountID int64, modelID string) (*ScheduledTestResult, error) {
	s.mu.Lock()
	s.calls = append(s.calls, supplierAccountHealthGuardTestCall{accountID: accountID, modelID: modelID})
	s.mu.Unlock()
	if s.fn != nil {
		return s.fn(ctx, accountID, modelID)
	}
	return s.results[accountID], s.errs[accountID]
}

func TestSupplierAccountHealthGuardRunRejectsEmptyAccountWhitelist(t *testing.T) {
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{}, errs: map[int64]error{}}
	guard := NewSupplierAccountHealthGuardService(
		&supplierAccountHealthGuardRepoStub{},
		&supplierAccountHealthGuardAccountStoreStub{},
		tester,
	)

	_, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{}, time.Now())

	require.EqualError(t, err, "请至少选择一个需要检查的账号")
	require.Empty(t, tester.calls)
}

func TestSupplierAccountHealthGuardRunOnlyChecksSelectedAccounts(t *testing.T) {
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{
		{Source: SupplierAccountHealthGuardSource{ProviderAccountID: 1, UpstreamAccountName: "未匹配"}, MatchStatus: SupplierAccountHealthGuardMatchUnmatched},
		{Source: SupplierAccountHealthGuardSource{ProviderAccountID: 2, UpstreamAccountName: "冲突"}, MatchStatus: SupplierAccountHealthGuardMatchConflict, MatchCount: 2},
		newSupplierAccountHealthGuardCandidate(40, "未选择账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 4}),
		newSupplierAccountHealthGuardCandidate(50, "已选择账号", "claude", true, SupplierAccountHealthGuardSource{ProviderAccountID: 5}),
	}}
	tester := &supplierAccountHealthGuardTesterStub{
		results: map[int64]*ScheduledTestResult{50: {Status: "success", LatencyMs: 20}},
		errs:    map[int64]error{},
	}
	guard := NewSupplierAccountHealthGuardService(repo, &supplierAccountHealthGuardAccountStoreStub{}, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:     []int64{50},
		PlatformModels: map[string]string{"claude": "claude-sonnet"},
	}, time.Date(2026, 7, 24, 10, 0, 0, 0, time.UTC))

	require.NoError(t, err)
	require.Equal(t, []supplierAccountHealthGuardTestCall{{accountID: 50, modelID: "claude-sonnet"}}, tester.calls)
	require.Equal(t, 1, result.TotalAccounts)
	require.Equal(t, 1, result.SelectedCount)
	require.Equal(t, 1, result.CheckedCount)
	require.Zero(t, result.SkippedCount)
	require.Len(t, result.Items, 1)
}

func TestSupplierAccountHealthGuardRunRejectsMissingModelsBeforeTesting(t *testing.T) {
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{
		newSupplierAccountHealthGuardCandidate(51, "账号甲", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 51}),
		newSupplierAccountHealthGuardCandidate(52, "账号乙", "claude", true, SupplierAccountHealthGuardSource{ProviderAccountID: 52}),
	}}
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{}, errs: map[int64]error{}}
	guard := NewSupplierAccountHealthGuardService(repo, &supplierAccountHealthGuardAccountStoreStub{}, tester)

	_, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:     []int64{51, 52},
		PlatformModels: map[string]string{"openai": "gpt-4o-mini"},
	}, time.Now())

	require.EqualError(t, err, "以下账号尚未配置测试模型：账号乙")
	require.Empty(t, tester.calls)
}

func TestSupplierAccountHealthGuardRunRecordsUnavailableSelectedAccountsAndContinues(t *testing.T) {
	disabled := newSupplierAccountHealthGuardCandidate(61, "已停用账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 61, RateMultiplier: 0.5})
	disabled.LocalAccount.Status = StatusDisabled
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{
		disabled,
		newSupplierAccountHealthGuardCandidate(62, "可用账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 62}),
	}}
	tester := &supplierAccountHealthGuardTesterStub{
		results: map[int64]*ScheduledTestResult{62: {Status: "success", LatencyMs: 20}},
		errs:    map[int64]error{},
	}
	guard := NewSupplierAccountHealthGuardService(repo, &supplierAccountHealthGuardAccountStoreStub{}, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:     []int64{61, 62, 63},
		PlatformModels: map[string]string{"openai": "gpt-4o-mini"},
	}, time.Now())

	require.NoError(t, err)
	require.Equal(t, []supplierAccountHealthGuardTestCall{{accountID: 62, modelID: "gpt-4o-mini"}}, tester.calls)
	require.Equal(t, 3, result.TotalAccounts)
	require.Equal(t, 1, result.CheckedCount)
	require.Equal(t, 2, result.UnavailableCount)
	require.Len(t, result.Items, 3)
	require.Equal(t, SupplierAccountHealthGuardStatusUnavailable, result.Items[0].Status)
	require.Equal(t, SupplierAccountHealthGuardStatusHealthy, result.Items[1].Status)
	require.Equal(t, SupplierAccountHealthGuardStatusUnavailable, result.Items[2].Status)
	// 不可用 / 未匹配的账号根本不参与本轮检查，给它们显示一个用不上的间隔会误导 ⇒ 两个字段都留空。
	// 注意与「每轮都测」区分：那是 0，不是 nil。
	require.Nil(t, result.Items[0].IntervalSeconds)
	require.Nil(t, result.Items[0].NextCheckAt)
	require.Nil(t, result.Items[2].IntervalSeconds)
	require.Nil(t, result.Items[2].NextCheckAt)
	// 倍率取供应商来源的 rate_multiplier：61 只是停用、供应商来源还在 ⇒ 倍率有值（0.5）；
	// 63 连候选都没有、没有任何来源 ⇒ 倍率为 nil，排序时排到最后而不是当成 0。
	require.NotNil(t, result.Items[0].BillingRateMultiplier)
	require.Equal(t, 0.5, *result.Items[0].BillingRateMultiplier)
	require.Nil(t, result.Items[2].BillingRateMultiplier)
}

func TestSupplierAccountHealthGuardRunExplainsWhySelectedAccountIsUnavailable(t *testing.T) {
	// 白名单账号在候选里查不到时，明细行必须说清是**哪一种**查不到。
	// 候选查询的 WHERE 是 a.active = TRUE AND p.enabled = TRUE，于是「供应商被停用」
	// 「上游账号下线」「压根没匹配上」三种情况全塌成「候选为空」一条 ——
	// 以前统一显示「账号当前不可用」，排查时只能翻库逐条比对。
	tests := []struct {
		name     string
		cause    SupplierAccountHealthGuardUnavailableCause
		wantText string
	}{
		{name: "所属供应商被停用", cause: SupplierAccountHealthGuardCauseProviderDisabled, wantText: "所属供应商已停用"},
		{name: "供应商侧账号已下线", cause: SupplierAccountHealthGuardCauseProviderAccountInactive, wantText: "供应商侧账号已下线"},
		{name: "没有匹配的供应商账号", cause: SupplierAccountHealthGuardCauseNoProviderAccount, wantText: "没有匹配的供应商账号"},
		{name: "本地账号已不存在", cause: SupplierAccountHealthGuardCauseLocalMissing, wantText: "本地账号已不存在"},
		{name: "多个本地账号同名", cause: SupplierAccountHealthGuardCauseMatchConflict, wantText: "多个本地账号同名，匹配冲突"},
		{name: "诊断没给出结论时沿用原文案", cause: SupplierAccountHealthGuardCauseUnknown, wantText: "账号当前不可用"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &supplierAccountHealthGuardRepoStub{
				candidates: []SupplierAccountHealthGuardCandidate{},
				causes:     map[int64]SupplierAccountHealthGuardUnavailableCause{71: tt.cause},
			}
			guard := NewSupplierAccountHealthGuardService(repo, &supplierAccountHealthGuardAccountStoreStub{}, &supplierAccountHealthGuardTesterStub{
				results: map[int64]*ScheduledTestResult{},
				errs:    map[int64]error{},
			})

			result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{AccountIDs: []int64{71}}, time.Now())

			require.NoError(t, err)
			require.Len(t, result.Items, 1)
			require.Equal(t, tt.wantText, result.Items[0].Reason)
			require.Equal(t, 1, result.UnavailableCount)
			require.Equal(t, [][]int64{{71}}, repo.causeQueryIDs, "候选为空的账号才需要查原因")
		})
	}
}

func TestSupplierAccountHealthGuardRunSkipsCauseLookupWhenCandidatesExist(t *testing.T) {
	// 候选非空时成因已经能从候选举里看出来（本地账号被停用），再查一次库是白跑。
	disabled := newSupplierAccountHealthGuardCandidate(81, "已停用账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 81})
	disabled.LocalAccount.Status = StatusDisabled
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{disabled}}
	guard := NewSupplierAccountHealthGuardService(repo, &supplierAccountHealthGuardAccountStoreStub{}, &supplierAccountHealthGuardTesterStub{
		results: map[int64]*ScheduledTestResult{},
		errs:    map[int64]error{},
	})

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:     []int64{81},
		PlatformModels: map[string]string{"openai": "gpt-4o-mini"},
	}, time.Now())

	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	require.Equal(t, "账号已停用", result.Items[0].Reason)
	require.Empty(t, repo.causeQueryIDs, "候选非空时不该为填文案多查一次库")
}

func TestSupplierAccountHealthGuardRunFallsBackToGenericReasonWhenCauseLookupFails(t *testing.T) {
	// 诊断只是为了让文案更好读，查失败不能把整轮守护拖成失败 —— 退化成原来的笼统文案即可。
	repo := &supplierAccountHealthGuardRepoStub{
		candidates: []SupplierAccountHealthGuardCandidate{},
		causesErr:  errors.New("诊断查询失败"),
	}
	guard := NewSupplierAccountHealthGuardService(repo, &supplierAccountHealthGuardAccountStoreStub{}, &supplierAccountHealthGuardTesterStub{
		results: map[int64]*ScheduledTestResult{},
		errs:    map[int64]error{},
	})

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{AccountIDs: []int64{91}}, time.Now())

	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	require.Equal(t, "账号当前不可用", result.Items[0].Reason)
}

func TestSupplierAccountHealthGuardRunDeduplicatesLocalAccountSourcesAndRotatesCursor(t *testing.T) {
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{
		newSupplierAccountHealthGuardCandidate(10, "账号十", "openai", true, SupplierAccountHealthGuardSource{ProviderID: 1, ProviderName: "供应商甲", ProviderAccountID: 11}),
		newSupplierAccountHealthGuardCandidate(10, "账号十", "openai", true, SupplierAccountHealthGuardSource{ProviderID: 2, ProviderName: "供应商乙", ProviderAccountID: 12}),
		newSupplierAccountHealthGuardCandidate(20, "账号二十", "openai", true, SupplierAccountHealthGuardSource{ProviderID: 3, ProviderName: "供应商丙", ProviderAccountID: 13}),
		newSupplierAccountHealthGuardCandidate(30, "账号三十", "openai", true, SupplierAccountHealthGuardSource{ProviderID: 4, ProviderName: "供应商丁", ProviderAccountID: 14}),
	}}
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{
		10: {Status: "success", LatencyMs: 10},
		20: {Status: "success", LatencyMs: 20},
		30: {Status: "success", LatencyMs: 30},
	}, errs: map[int64]error{}}
	guard := NewSupplierAccountHealthGuardService(repo, &supplierAccountHealthGuardAccountStoreStub{}, tester)
	config := SupplierAccountHealthGuardConfig{AccountIDs: []int64{10, 20, 30}, MaxAccountsPerRun: 2, Concurrency: 1, PlatformModels: map[string]string{"openai": "gpt-4o-mini"}}

	first, err := guard.Run(context.Background(), config, time.Now())
	require.NoError(t, err)
	require.Equal(t, []supplierAccountHealthGuardTestCall{{accountID: 10, modelID: "gpt-4o-mini"}, {accountID: 20, modelID: "gpt-4o-mini"}}, tester.calls)
	require.Len(t, first.Items[0].Sources, 2)
	require.Equal(t, int64(20), first.CursorAccountID)
	require.Equal(t, 1, first.PendingCount)

	tester.calls = nil
	config.CursorAccountID = first.CursorAccountID
	second, err := guard.Run(context.Background(), config, time.Now())
	require.NoError(t, err)
	require.Equal(t, []supplierAccountHealthGuardTestCall{{accountID: 30, modelID: "gpt-4o-mini"}, {accountID: 10, modelID: "gpt-4o-mini"}}, tester.calls)
	require.Equal(t, int64(10), second.CursorAccountID)
}

func TestSupplierAccountHealthGuardRunSkipsUnstartedTargetsWhenTaskCancelled(t *testing.T) {
	candidates := []SupplierAccountHealthGuardCandidate{
		newSupplierAccountHealthGuardCandidate(41, "慢响应账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 41}),
		newSupplierAccountHealthGuardCandidate(42, "未开始账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 42}),
	}
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{}, errs: map[int64]error{}}
	tester.fn = func(ctx context.Context, accountID int64, modelID string) (*ScheduledTestResult, error) {
		if accountID == 41 {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		return &ScheduledTestResult{Status: "success", LatencyMs: 10}, nil
	}
	store := &supplierAccountHealthGuardAccountStoreStub{}
	guard := NewSupplierAccountHealthGuardService(&supplierAccountHealthGuardRepoStub{candidates: candidates}, store, tester)

	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	result, err := guard.Run(ctx, SupplierAccountHealthGuardConfig{
		AccountIDs:               []int64{41, 42},
		Concurrency:              1,
		TimeoutPerAccountSeconds: 30,
		PlatformModels:           map[string]string{"openai": "gpt-4o-mini"},
	}, time.Now())

	require.NoError(t, err)
	require.Equal(t, 1, result.CheckedCount)
	require.Equal(t, 1, result.FailedCount)
	require.Equal(t, 1, result.SkippedCount)
	require.Empty(t, store.extraUpdates[42])
	skipped := result.Items[1]
	require.Equal(t, int64(42), skipped.LocalAccountID)
	require.Equal(t, SupplierAccountHealthGuardStatusSkipped, skipped.Status)
	require.Equal(t, "任务时间不足，本次跳过", skipped.Reason)
	// 被取消而跳过的行同样带间隔（0 = 每轮都测）：它是真实 target，只是没轮到测，
	// 与「不可用/未匹配」那类不适用（nil）不同。
	require.NotNil(t, skipped.IntervalSeconds)
	require.Zero(t, *skipped.IntervalSeconds)
	require.Nil(t, skipped.NextCheckAt)
	require.Equal(t, 1, len(result.SkipReasons))
	require.Equal(t, "任务时间不足", result.SkipReasons[0].Reason)
	require.Equal(t, 1, result.SkipReasons[0].Count)
}

func TestSupplierAccountHealthGuardRunDisablesAfterFailureThresholdAndWritesSupplierKeys(t *testing.T) {
	candidate := newSupplierAccountHealthGuardCandidate(21, "故障账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 11})
	candidate.LocalAccount.Extra = map[string]any{"supplier_health_guard_failure_count": 2, "upstream_health_guard_failure_count": 99}
	store := &supplierAccountHealthGuardAccountStoreStub{}
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{21: {Status: "failed", ErrorMessage: "401"}}, errs: map[int64]error{}}
	guard := NewSupplierAccountHealthGuardService(&supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{candidate}}, store, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:       []int64{21},
		FailureThreshold: 3, SlowThreshold: 3, RecoveryThreshold: 2,
		PlatformModels: map[string]string{"openai": "gpt-4o-mini"},
	}, time.Now())

	require.NoError(t, err)
	require.Equal(t, 1, result.FailedCount)
	require.Equal(t, 1, result.DisabledCount)
	require.Equal(t, []supplierAccountHealthGuardSetCall{{accountID: 21, schedulable: false}}, store.setCalls)
	require.Equal(t, 3, result.Items[0].ConsecutiveFailed)
	for key := range store.extraUpdates[21] {
		require.Contains(t, key, "supplier_health_guard_")
		require.NotContains(t, key, "upstream_health_guard_")
	}
}

func TestSupplierAccountHealthGuardRunRecoversAndUsesOverrides(t *testing.T) {
	candidate := newSupplierAccountHealthGuardCandidate(22, "恢复账号", "openai", false, SupplierAccountHealthGuardSource{ProviderAccountID: 12})
	candidate.LocalAccount.Extra = map[string]any{"supplier_health_guard_healthy_count": 1}
	store := &supplierAccountHealthGuardAccountStoreStub{}
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{22: {Status: "success", LatencyMs: 900}}, errs: map[int64]error{}}
	guard := NewSupplierAccountHealthGuardService(&supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{candidate}}, store, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:        []int64{22},
		RecoveryThreshold: 2,
		HealthyLatencyMs:  500,
		AccountModels:     map[int64]string{22: "account-model"},
		PlatformModels:    map[string]string{"openai": "platform-model"},
		PlatformLatencyMs: map[string]int64{"openai": 1000},
	}, time.Now())

	require.NoError(t, err)
	require.Equal(t, 1, result.HealthyCount)
	require.Equal(t, 1, result.RecoveredCount)
	require.Equal(t, "account-model", tester.calls[0].modelID)
	require.Equal(t, int64(1000), result.Items[0].LatencyLimitMs)
	require.Equal(t, []supplierAccountHealthGuardSetCall{{accountID: 22, schedulable: true}}, store.setCalls)
}

func TestSupplierAccountHealthGuardRunMarksSchedulableWriteFailureAsFailed(t *testing.T) {
	candidate := newSupplierAccountHealthGuardCandidate(41, "schedulable-write-failure", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 41})
	candidate.LocalAccount.Extra = map[string]any{supplierHealthGuardSlowCountExtraKey: 1}
	store := &supplierAccountHealthGuardAccountStoreStub{setErr: errors.New("schedulable write failed")}
	tester := &supplierAccountHealthGuardTesterStub{
		results: map[int64]*ScheduledTestResult{41: {Status: "success", LatencyMs: 1501}},
		errs:    map[int64]error{},
	}
	guard := NewSupplierAccountHealthGuardService(&supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{candidate}}, store, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:       []int64{41},
		SlowThreshold:    2,
		HealthyLatencyMs: 1500,
		PlatformModels:   map[string]string{"openai": "gpt-4o-mini"},
	}, time.Now())

	require.NoError(t, err)
	require.Equal(t, 1, result.FailedCount)
	require.Zero(t, result.SlowCount)
	require.Equal(t, SupplierAccountHealthGuardStatusFailed, result.Items[0].Status)
	require.Equal(t, SupplierAccountHealthGuardActionNone, result.Items[0].Action)
	require.True(t, result.Items[0].SchedulableAfter)
	require.Contains(t, result.Items[0].ErrorMessage, "schedulable write failed")
}

func TestSupplierAccountHealthGuardRunMarksExtraWriteFailureAsFailed(t *testing.T) {
	candidate := newSupplierAccountHealthGuardCandidate(42, "extra-write-failure", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 42})
	store := &supplierAccountHealthGuardAccountStoreStub{updateErr: errors.New("extra write failed")}
	tester := &supplierAccountHealthGuardTesterStub{
		results: map[int64]*ScheduledTestResult{42: {Status: "success", LatencyMs: 20}},
		errs:    map[int64]error{},
	}
	guard := NewSupplierAccountHealthGuardService(&supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{candidate}}, store, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:     []int64{42},
		PlatformModels: map[string]string{"openai": "gpt-4o-mini"},
	}, time.Now())

	require.NoError(t, err)
	require.Equal(t, 1, result.FailedCount)
	require.Zero(t, result.HealthyCount)
	require.Equal(t, SupplierAccountHealthGuardStatusFailed, result.Items[0].Status)
	require.Contains(t, result.Items[0].ErrorMessage, "extra write failed")
}

type supplierAccountHealthGuardConcurrencyTester struct {
	active    atomic.Int32
	maxActive atomic.Int32
	started   chan int64
	release   <-chan struct{}
}

func (s *supplierAccountHealthGuardConcurrencyTester) runTestBackground(ctx context.Context, accountID int64, _ string) (*ScheduledTestResult, error) {
	active := s.active.Add(1)
	defer s.active.Add(-1)
	for {
		currentMax := s.maxActive.Load()
		if active <= currentMax || s.maxActive.CompareAndSwap(currentMax, active) {
			break
		}
	}
	s.started <- accountID
	select {
	case <-s.release:
		return &ScheduledTestResult{Status: "success", LatencyMs: 10}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestSupplierAccountHealthGuardRunRespectsConcurrencyLimit(t *testing.T) {
	candidates := make([]SupplierAccountHealthGuardCandidate, 0, 4)
	for accountID := int64(1); accountID <= 4; accountID++ {
		candidates = append(candidates, newSupplierAccountHealthGuardCandidate(
			accountID,
			fmt.Sprintf("account-%d", accountID),
			"openai",
			true,
			SupplierAccountHealthGuardSource{ProviderAccountID: accountID},
		))
	}
	release := make(chan struct{})
	tester := &supplierAccountHealthGuardConcurrencyTester{
		started: make(chan int64, len(candidates)),
		release: release,
	}
	guard := NewSupplierAccountHealthGuardService(
		&supplierAccountHealthGuardRepoStub{candidates: candidates},
		&supplierAccountHealthGuardAccountStoreStub{},
		tester,
	)
	type runOutcome struct {
		result SupplierAccountHealthGuardResult
		err    error
	}
	outcome := make(chan runOutcome, 1)
	go func() {
		result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
			AccountIDs:     []int64{1, 2, 3, 4},
			Concurrency:    2,
			PlatformModels: map[string]string{"openai": "gpt-4o-mini"},
		}, time.Now())
		outcome <- runOutcome{result: result, err: err}
	}()

	for index := 0; index < 2; index++ {
		select {
		case <-tester.started:
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for concurrent checks to start")
		}
	}
	select {
	case accountID := <-tester.started:
		t.Fatalf("concurrency limit 2 exceeded by account %d", accountID)
	case <-time.After(100 * time.Millisecond):
	}
	close(release)

	select {
	case finished := <-outcome:
		require.NoError(t, finished.err)
		require.Equal(t, 4, finished.result.CheckedCount)
		require.Equal(t, int32(2), tester.maxActive.Load())
	case <-time.After(time.Second):
		t.Fatal("health guard concurrency test did not finish")
	}
}

func TestSupplierAccountHealthGuardRunContinuesAfterSingleAccountTimeout(t *testing.T) {
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{
		newSupplierAccountHealthGuardCandidate(1, "timeout-account", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 1}),
		newSupplierAccountHealthGuardCandidate(2, "healthy-account", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 2}),
	}}
	tester := &supplierAccountHealthGuardTesterStub{fn: func(ctx context.Context, accountID int64, _ string) (*ScheduledTestResult, error) {
		if accountID == 1 {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		return &ScheduledTestResult{Status: "success", LatencyMs: 20}, nil
	}}
	guard := NewSupplierAccountHealthGuardService(repo, &supplierAccountHealthGuardAccountStoreStub{}, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:               []int64{1, 2},
		Concurrency:              1,
		TimeoutPerAccountSeconds: 1,
		PlatformModels:           map[string]string{"openai": "gpt-4o-mini"},
	}, time.Now())

	require.NoError(t, err)
	require.Equal(t, 2, result.CheckedCount)
	require.Equal(t, 1, result.FailedCount)
	require.Equal(t, 1, result.HealthyCount)
	require.Equal(t, SupplierAccountHealthGuardStatusFailed, result.Items[0].Status)
	require.Equal(t, "\u6d4b\u8bd5\u8d85\u65f6", result.Items[0].Reason)
	require.Equal(t, SupplierAccountHealthGuardStatusHealthy, result.Items[1].Status)
}

func TestSupplierAccountHealthGuardRunDisablesAfterSlowThreshold(t *testing.T) {
	candidate := newSupplierAccountHealthGuardCandidate(31, "slow-account", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 31})
	candidate.LocalAccount.Extra = map[string]any{supplierHealthGuardSlowCountExtraKey: 1}
	store := &supplierAccountHealthGuardAccountStoreStub{}
	tester := &supplierAccountHealthGuardTesterStub{
		results: map[int64]*ScheduledTestResult{31: {Status: "success", LatencyMs: 1501}},
		errs:    map[int64]error{},
	}
	guard := NewSupplierAccountHealthGuardService(&supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{candidate}}, store, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:       []int64{31},
		SlowThreshold:    2,
		HealthyLatencyMs: 1500,
		PlatformModels:   map[string]string{"openai": "gpt-4o-mini"},
	}, time.Now())

	require.NoError(t, err)
	require.Equal(t, 1, result.SlowCount)
	require.Equal(t, 1, result.DisabledCount)
	require.Equal(t, 2, result.Items[0].ConsecutiveSlow)
	require.Equal(t, []supplierAccountHealthGuardSetCall{{accountID: 31, schedulable: false}}, store.setCalls)
}

func TestSupplierAccountHealthGuardRunKeepsSchedulingBeforeThreshold(t *testing.T) {
	candidate := newSupplierAccountHealthGuardCandidate(32, "before-threshold-account", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 32})
	store := &supplierAccountHealthGuardAccountStoreStub{}
	tester := &supplierAccountHealthGuardTesterStub{
		results: map[int64]*ScheduledTestResult{32: {Status: "failed", ErrorMessage: "temporary error"}},
		errs:    map[int64]error{},
	}
	guard := NewSupplierAccountHealthGuardService(&supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{candidate}}, store, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:       []int64{32},
		FailureThreshold: 2,
		PlatformModels:   map[string]string{"openai": "gpt-4o-mini"},
	}, time.Now())

	require.NoError(t, err)
	require.Equal(t, 1, result.FailedCount)
	require.Zero(t, result.DisabledCount)
	require.True(t, result.Items[0].SchedulableAfter)
	require.Equal(t, SupplierAccountHealthGuardActionNone, result.Items[0].Action)
	require.Empty(t, store.setCalls)
}

func TestSupplierAccountHealthGuardRunSkipsSchedulingUpdateWhenDisabled(t *testing.T) {
	candidate := newSupplierAccountHealthGuardCandidate(33, "只检测账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 33})
	store := &supplierAccountHealthGuardAccountStoreStub{}
	tester := &supplierAccountHealthGuardTesterStub{
		results: map[int64]*ScheduledTestResult{33: {Status: "failed", ErrorMessage: "temporary error"}},
		errs:    map[int64]error{},
	}
	guard := NewSupplierAccountHealthGuardService(&supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{candidate}}, store, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:              []int64{33},
		FailureThreshold:        2,
		PlatformModels:          map[string]string{"openai": "gpt-4o-mini"},
		AccountSchedulingChange: map[int64]bool{33: false},
	}, time.Now())

	require.NoError(t, err)
	require.Equal(t, 1, result.FailedCount)
	require.Zero(t, result.DisabledCount)
	require.True(t, result.Items[0].SchedulableAfter)
	require.Equal(t, SupplierAccountHealthGuardActionNone, result.Items[0].Action)
	require.Empty(t, store.setCalls)
	require.Equal(t, 1, result.Items[0].ConsecutiveFailed)
	require.Equal(t, SupplierAccountHealthGuardStatusFailed, store.extraUpdates[33][supplierHealthGuardLastStatusExtraKey])
}

// 全局「修改调度」开关：账号级映射里存在该账号的键就以它为准，不存在则跟随全局；全局缺省视为开启。
func TestSupplierAccountHealthGuardRunAppliesGlobalSchedulingChangeSwitch(t *testing.T) {
	enabled, disabled := true, false
	tests := []struct {
		name        string
		global      *bool
		override    map[int64]bool
		wantDisable bool
	}{
		{name: "全局缺省时照常修改调度", global: nil, wantDisable: true},
		{name: "全局关闭时只检测不改调度", global: &disabled, wantDisable: false},
		{name: "全局关闭但账号单独开启", global: &disabled, override: map[int64]bool{34: true}, wantDisable: true},
		{name: "全局开启但账号单独关闭", global: &enabled, override: map[int64]bool{34: false}, wantDisable: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candidate := newSupplierAccountHealthGuardCandidate(34, "global-switch-account", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 34})
			store := &supplierAccountHealthGuardAccountStoreStub{}
			tester := &supplierAccountHealthGuardTesterStub{
				results: map[int64]*ScheduledTestResult{34: {Status: "failed", ErrorMessage: "upstream error"}},
				errs:    map[int64]error{},
			}
			guard := NewSupplierAccountHealthGuardService(&supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{candidate}}, store, tester)

			result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
				AccountIDs:              []int64{34},
				FailureThreshold:        1,
				PlatformModels:          map[string]string{"openai": "gpt-4o-mini"},
				SchedulingChangeEnabled: tt.global,
				AccountSchedulingChange: tt.override,
			}, time.Now())

			require.NoError(t, err)
			require.Equal(t, 1, result.FailedCount)
			if tt.wantDisable {
				require.Equal(t, 1, result.DisabledCount)
				require.False(t, result.Items[0].SchedulableAfter)
				require.Equal(t, []supplierAccountHealthGuardSetCall{{accountID: 34, schedulable: false}}, store.setCalls)
				return
			}
			require.Zero(t, result.DisabledCount)
			require.True(t, result.Items[0].SchedulableAfter)
			require.Equal(t, SupplierAccountHealthGuardActionNone, result.Items[0].Action)
			require.Equal(t, "已关闭修改调度", result.Items[0].Reason)
			require.Empty(t, store.setCalls)
		})
	}
}

func TestSupplierAccountHealthGuardRunUsesEffectivePlatformForDefaults(t *testing.T) {
	candidate := newSupplierAccountHealthGuardCandidate(23, "覆盖平台账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 13})
	candidate.PlatformOverride = "grok"
	candidate.EffectivePlatform = "grok"
	store := &supplierAccountHealthGuardAccountStoreStub{}
	tester := &supplierAccountHealthGuardTesterStub{
		results: map[int64]*ScheduledTestResult{23: {Status: "success", LatencyMs: 800}},
		errs:    map[int64]error{},
	}
	guard := NewSupplierAccountHealthGuardService(&supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{candidate}}, store, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:        []int64{23},
		HealthyLatencyMs:  5000,
		PlatformModels:    map[string]string{"openai": "gpt-platform", "grok": "grok-platform"},
		PlatformLatencyMs: map[string]int64{"openai": 2000, "grok": 1200},
	}, time.Now())

	require.NoError(t, err)
	require.Equal(t, 1, result.HealthyCount)
	require.Equal(t, "grok-platform", tester.calls[0].modelID)
	require.Equal(t, "grok", result.Items[0].Platform)
	require.Equal(t, int64(1200), result.Items[0].LatencyLimitMs)
}

func newSupplierAccountHealthGuardCandidate(accountID int64, name, platform string, schedulable bool, source SupplierAccountHealthGuardSource) SupplierAccountHealthGuardCandidate {
	return SupplierAccountHealthGuardCandidate{
		Source: source, MatchStatus: SupplierAccountHealthGuardMatchMatched, MatchCount: 1, LocalAccountID: accountID,
		EffectivePlatform: platform,
		LocalAccount:      &Account{ID: accountID, Name: name, Platform: platform, Status: StatusActive, Schedulable: schedulable, Extra: map[string]any{}},
	}
}

func supplierAccountHealthGuardReasonNames(reasons []SupplierAccountHealthGuardSkipReason) []string {
	out := make([]string, 0, len(reasons))
	for _, reason := range reasons {
		out = append(out, reason.Reason)
	}
	return out
}

func TestNormalizeSupplierAccountHealthGuardConfigAccountThresholds(t *testing.T) {
	config := normalizeSupplierAccountHealthGuardConfig(SupplierAccountHealthGuardConfig{
		AccountFailureThresholds:  map[int64]int{1: 5, 2: 0, 3: -1, 0: 4},
		AccountSlowThresholds:     map[int64]int{1: 6, 2: 0},
		AccountRecoveryThresholds: map[int64]int{1: 7, 2: -3},
	})
	require.Equal(t, map[int64]int{1: 5}, config.AccountFailureThresholds)
	require.Equal(t, map[int64]int{1: 6}, config.AccountSlowThresholds)
	require.Equal(t, map[int64]int{1: 7}, config.AccountRecoveryThresholds)
}

// 账号级阈值必须逐项独立覆盖：只填其中一项时，另外两项仍走全局，不能被隐式冻结为 0。
func TestSupplierAccountHealthGuardThresholdsForAccountFallsBackPerField(t *testing.T) {
	config := normalizeSupplierAccountHealthGuardConfig(SupplierAccountHealthGuardConfig{
		FailureThreshold:          3,
		SlowThreshold:             4,
		RecoveryThreshold:         2,
		AccountFailureThresholds:  map[int64]int{11: 10},
		AccountRecoveryThresholds: map[int64]int{11: 1, 12: 5},
	})

	recovery, slow, failure := supplierAccountHealthGuardThresholdsForAccount(config, 11)
	require.Equal(t, 1, recovery)
	require.Equal(t, 4, slow)
	require.Equal(t, 10, failure)

	recovery, slow, failure = supplierAccountHealthGuardThresholdsForAccount(config, 12)
	require.Equal(t, 5, recovery)
	require.Equal(t, 4, slow)
	require.Equal(t, 3, failure)

	recovery, slow, failure = supplierAccountHealthGuardThresholdsForAccount(config, 99)
	require.Equal(t, 2, recovery)
	require.Equal(t, 4, slow)
	require.Equal(t, 3, failure)
}

// 账号级阈值收紧后，同一份运行结果应当由该账号自己的阈值决定是否暂停。
func TestSupplierAccountHealthGuardRunUsesPerAccountThresholds(t *testing.T) {
	strict := newSupplierAccountHealthGuardCandidate(81, "严格账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 81})
	strict.LocalAccount.Extra[supplierHealthGuardFailureCountExtraKey] = 1
	lax := newSupplierAccountHealthGuardCandidate(82, "宽松账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 82})
	lax.LocalAccount.Extra[supplierHealthGuardFailureCountExtraKey] = 1

	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{strict, lax}}
	tester := &supplierAccountHealthGuardTesterStub{
		results: map[int64]*ScheduledTestResult{
			81: {Status: "failed", ErrorMessage: "上游 500"},
			82: {Status: "failed", ErrorMessage: "上游 500"},
		},
		errs: map[int64]error{},
	}
	store := &supplierAccountHealthGuardAccountStoreStub{}
	guard := NewSupplierAccountHealthGuardService(repo, store, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:               []int64{81, 82},
		FailureThreshold:         3,
		PlatformModels:           map[string]string{"openai": "gpt-4o-mini"},
		AccountFailureThresholds: map[int64]int{81: 2},
	}, time.Now())

	require.NoError(t, err)
	items := map[int64]SupplierAccountHealthGuardRunItem{}
	for _, item := range result.Items {
		items[item.LocalAccountID] = item
	}
	require.Equal(t, SupplierAccountHealthGuardActionDisabled, items[81].Action)
	require.False(t, items[81].SchedulableAfter)
	require.Equal(t, SupplierAccountHealthGuardActionNone, items[82].Action)
	require.True(t, items[82].SchedulableAfter)
	require.Equal(t, 2, items[81].ConsecutiveFailed)
	require.Equal(t, 2, items[82].ConsecutiveFailed)
}

func TestNormalizeSupplierAccountHealthGuardConfigAccountIntervals(t *testing.T) {
	config := normalizeSupplierAccountHealthGuardConfig(SupplierAccountHealthGuardConfig{
		AccountIntervals: map[int64]int{
			1: 60,
			2: 300,
			3: 59,
			4: 0,
			5: -1,
			0: 120,
		},
	})
	require.Equal(t, map[int64]int{1: 60, 2: 300}, config.AccountIntervals)
}

func TestSupplierAccountHealthGuardRunSkipsAccountNotDueByAccountInterval(t *testing.T) {
	// 倍率刻意用供应商来源的 0：它是合法值（计费为 0），不能用 omitempty 省掉，否则排序时会被当成「未知」排到最后。
	notDue := newSupplierAccountHealthGuardCandidate(71, "间隔未到账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 71, RateMultiplier: 0})
	notDue.LocalAccount.Extra[supplierHealthGuardLastCheckedAtExtraKey] = time.Date(2026, 8, 17, 9, 59, 30, 0, time.UTC).Format(time.RFC3339)
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{notDue}}
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{}, errs: map[int64]error{}}
	store := &supplierAccountHealthGuardAccountStoreStub{}
	guard := NewSupplierAccountHealthGuardService(repo, store, tester)

	now := time.Date(2026, 8, 17, 10, 0, 0, 0, time.UTC)
	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:       []int64{71},
		AccountIntervals: map[int64]int{71: 300},
		PlatformModels:   map[string]string{"openai": "gpt-4o-mini"},
	}, now)

	require.NoError(t, err)
	require.Empty(t, tester.calls)
	require.Empty(t, store.extraUpdates)
	require.Equal(t, 1, result.TotalAccounts)
	require.Zero(t, result.CheckedCount)
	require.Equal(t, 1, result.SkippedCount)
	require.Len(t, result.Items, 1)
	require.Equal(t, SupplierAccountHealthGuardStatusSkipped, result.Items[0].Status)
	require.Contains(t, result.Items[0].Reason, "距上次检查不足")
	// 明细列表靠这两个字段解释「多久测一次」和「还要等多久」，跳过行也必须带上：
	// 这行恰恰是最需要它们的地方 —— 用户看到「跳过」才会去问为什么。
	require.NotNil(t, result.Items[0].IntervalSeconds)
	require.Equal(t, 300, *result.Items[0].IntervalSeconds)
	require.NotNil(t, result.Items[0].NextCheckAt)
	require.True(t, time.Date(2026, 8, 17, 10, 4, 30, 0, time.UTC).Equal(*result.Items[0].NextCheckAt),
		"下次检查时间应为上次检查时间 09:59:30 + 300s")
	// 倍率是明细列表排序用的键，跳过行也必须带上，否则「按倍率升序」在跳过的账号上排不出位置。
	require.NotNil(t, result.Items[0].BillingRateMultiplier)
	require.Zero(t, *result.Items[0].BillingRateMultiplier)
	require.Equal(t, []string{"未到检查间隔"}, supplierAccountHealthGuardReasonNames(result.SkipReasons))
}

func TestSupplierAccountHealthGuardRunChecksAccountDueByAccountInterval(t *testing.T) {
	due := newSupplierAccountHealthGuardCandidate(72, "间隔到期账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 72, RateMultiplier: 0.35})
	due.LocalAccount.Extra[supplierHealthGuardLastCheckedAtExtraKey] = time.Date(2026, 8, 17, 9, 0, 0, 0, time.UTC).Format(time.RFC3339)
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{due}}
	tester := &supplierAccountHealthGuardTesterStub{
		results: map[int64]*ScheduledTestResult{72: {Status: "success", LatencyMs: 20}},
		errs:    map[int64]error{},
	}
	store := &supplierAccountHealthGuardAccountStoreStub{}
	guard := NewSupplierAccountHealthGuardService(repo, store, tester)

	now := time.Date(2026, 8, 17, 10, 0, 0, 0, time.UTC)
	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:       []int64{72},
		AccountIntervals: map[int64]int{72: 300},
		PlatformModels:   map[string]string{"openai": "gpt-4o-mini"},
	}, now)

	require.NoError(t, err)
	require.Equal(t, []supplierAccountHealthGuardTestCall{{accountID: 72, modelID: "gpt-4o-mini"}}, tester.calls)
	require.Equal(t, 1, result.CheckedCount)
	require.Zero(t, result.SkippedCount)
	require.Len(t, result.Items, 1)
	require.Equal(t, SupplierAccountHealthGuardStatusHealthy, result.Items[0].Status)
	require.NotEmpty(t, store.extraUpdates[72][supplierHealthGuardLastCheckedAtExtraKey])
	// 实际测过的行同样带间隔；下次检查时间取自**本轮之前**的快照（09:00:00 + 300s），
	// 不能拿本轮刚写回的时间去算，否则每次看都会显示「刚检查完，还要等满一个间隔」。
	require.NotNil(t, result.Items[0].IntervalSeconds)
	require.Equal(t, 300, *result.Items[0].IntervalSeconds)
	require.NotNil(t, result.Items[0].NextCheckAt)
	require.True(t, time.Date(2026, 8, 17, 9, 5, 0, 0, time.UTC).Equal(*result.Items[0].NextCheckAt))
	require.NotNil(t, result.Items[0].BillingRateMultiplier)
	require.Equal(t, 0.35, *result.Items[0].BillingRateMultiplier)
}

func TestSupplierAccountHealthGuardRunWithoutAccountIntervalKeepsGlobalFrequency(t *testing.T) {
	recent := newSupplierAccountHealthGuardCandidate(73, "无单独间隔账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 73, RateMultiplier: 1.0})
	recent.LocalAccount.Extra[supplierHealthGuardLastCheckedAtExtraKey] = time.Date(2026, 8, 17, 9, 59, 50, 0, time.UTC).Format(time.RFC3339)
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{recent}}
	tester := &supplierAccountHealthGuardTesterStub{
		results: map[int64]*ScheduledTestResult{73: {Status: "success", LatencyMs: 20}},
		errs:    map[int64]error{},
	}
	guard := NewSupplierAccountHealthGuardService(repo, &supplierAccountHealthGuardAccountStoreStub{}, tester)

	now := time.Date(2026, 8, 17, 10, 0, 0, 0, time.UTC)
	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:     []int64{73},
		PlatformModels: map[string]string{"openai": "gpt-4o-mini"},
	}, now)

	require.NoError(t, err)
	require.Equal(t, []supplierAccountHealthGuardTestCall{{accountID: 73, modelID: "gpt-4o-mini"}}, tester.calls)
	require.Equal(t, 1, result.CheckedCount)
	require.Zero(t, result.SkippedCount)
	// 没有账号级间隔 = 每轮都测：字段是 0（而不是 nil，nil 表示「不适用」），且没有「下次检查时间」。
	require.NotNil(t, result.Items[0].IntervalSeconds)
	require.Zero(t, *result.Items[0].IntervalSeconds)
	require.Nil(t, result.Items[0].NextCheckAt)
	// 供应商来源倍率为 1.0（供应商数据同步写入的库内默认值），不是 nil：
	// 账号还在、供应商来源就有倍率，只是取默认值。
	require.NotNil(t, result.Items[0].BillingRateMultiplier)
	require.Equal(t, 1.0, *result.Items[0].BillingRateMultiplier)
}

func TestSupplierAccountHealthGuardRunRecordsGroupMonitorSnapshot(t *testing.T) {
	candidate := newSupplierAccountHealthGuardCandidate(23, "健康账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 13})
	store := &supplierAccountHealthGuardAccountStoreStub{}
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{23: {Status: "success", LatencyMs: 120}}, errs: map[int64]error{}}
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{candidate}}
	guard := NewSupplierAccountHealthGuardService(repo, store, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:     []int64{23},
		PlatformModels: map[string]string{"openai": "gpt-4o-mini"},
	}, time.Now())

	require.NoError(t, err)
	require.Equal(t, 1, result.CheckedCount)
	// 守护跑完后要记一次快照，否则模型监控的「最新一刻」永远拿不到调度账号的数据。
	require.Equal(t, []string{SupplierGroupMonitorSnapshotSourceHealthGuard}, repo.snapshotCalls)
	require.Empty(t, result.SnapshotErrorMessage)
}

func TestSupplierAccountHealthGuardRunKeepsSnapshotWriteFailureVisible(t *testing.T) {
	candidate := newSupplierAccountHealthGuardCandidate(24, "健康账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 14})
	store := &supplierAccountHealthGuardAccountStoreStub{}
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{24: {Status: "success", LatencyMs: 120}}, errs: map[int64]error{}}
	repo := &supplierAccountHealthGuardRepoStub{
		candidates:  []SupplierAccountHealthGuardCandidate{candidate},
		snapshotErr: errors.New("快照表写不进去"),
	}
	guard := NewSupplierAccountHealthGuardService(repo, store, tester)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:     []int64{24},
		PlatformModels: map[string]string{"openai": "gpt-4o-mini"},
	}, time.Now())

	// 快照只服务模型监控的「最新一刻」，写失败不该让整轮守护判失败，但要留下痕迹。
	require.NoError(t, err)
	require.Equal(t, 1, result.CheckedCount)
	require.Contains(t, result.SnapshotErrorMessage, "快照表写不进去")
}

func TestNormalizeSupplierAccountHealthGuardPlatformMultiplierIntervals(t *testing.T) {
	config := normalizeSupplierAccountHealthGuardConfig(SupplierAccountHealthGuardConfig{
		PlatformMultiplierIntervals: map[string][]SupplierAccountHealthGuardMultiplierInterval{
			" OpenAI ": {
				{MinMultiplier: 2, MaxMultiplier: 5, IntervalSeconds: 600},
				{MinMultiplier: 0, MaxMultiplier: 2, IntervalSeconds: 300},
				{MinMultiplier: 5, MaxMultiplier: 0, IntervalSeconds: 1800}, // 无上界
				{MinMultiplier: 0, MaxMultiplier: 1, IntervalSeconds: 59},   // 间隔不足丢弃
				{MinMultiplier: -1, MaxMultiplier: 3, IntervalSeconds: 300}, // 负下界丢弃
				{MinMultiplier: 5, MaxMultiplier: 5, IntervalSeconds: 300},  // 空区间丢弃
			},
			"":       {{MinMultiplier: 0, MaxMultiplier: 1, IntervalSeconds: 300}}, // 空平台丢弃
			"claude": {{MinMultiplier: 0, MaxMultiplier: 1, IntervalSeconds: 40}},  // 全部非法 → 平台整体丢弃
		},
	})

	require.Equal(t, map[string][]SupplierAccountHealthGuardMultiplierInterval{
		"openai": {
			{MinMultiplier: 0, MaxMultiplier: 2, IntervalSeconds: 300},
			{MinMultiplier: 2, MaxMultiplier: 5, IntervalSeconds: 600},
			{MinMultiplier: 5, MaxMultiplier: 0, IntervalSeconds: 1800},
		},
	}, config.PlatformMultiplierIntervals)
}

func TestSupplierAccountHealthGuardResolveInterval(t *testing.T) {
	multiplier := func(v float64) *float64 { return &v }
	config := SupplierAccountHealthGuardConfig{
		PlatformMultiplierIntervalsEnabled: true,
		AccountIntervals:                   map[int64]int{1: 120, 5: 900, 6: 600},
		PlatformMultiplierIntervals: map[string][]SupplierAccountHealthGuardMultiplierInterval{
			"openai": {
				{MinMultiplier: 0, MaxMultiplier: 2, IntervalSeconds: 300},
				{MinMultiplier: 2, MaxMultiplier: 5, IntervalSeconds: 600},
				{MinMultiplier: 5, MaxMultiplier: 0, IntervalSeconds: 1800},
			},
			"claude": {
				{MinMultiplier: 5, MaxMultiplier: 0, IntervalSeconds: 1800},
			},
		},
	}

	// 倍率现在取自供应商来源（Source.RateMultiplier），不再是本地账号的 RateMultiplier；
	// mult 为 nil 表示该账号没有任何供应商来源，落桶时按 1.0 兜底。
	target := func(id int64, platform string, schedulable bool, mult *float64) supplierAccountHealthGuardTarget {
		tgt := supplierAccountHealthGuardTarget{
			account:  Account{ID: id, Platform: platform, Schedulable: schedulable},
			platform: platform,
		}
		if mult != nil {
			tgt.sources = []SupplierAccountHealthGuardSource{{ProviderAccountID: id, RateMultiplier: *mult}}
		}
		return tgt
	}

	tests := []struct {
		name   string
		target supplierAccountHealthGuardTarget
		want   int
	}{
		{name: "未调度命中低倍率区间", target: target(1, "openai", false, multiplier(1)), want: 300},
		{name: "未调度命中中倍率区间(下界含)", target: target(2, "openai", false, multiplier(2)), want: 600},
		{name: "未调度命中无上界区间", target: target(3, "openai", false, multiplier(9)), want: 1800},
		{name: "未调度无倍率按1.0落低区间", target: target(4, "openai", false, nil), want: 300},
		{name: "未调度平台有规则但倍率未命中回退账号级", target: target(5, "claude", false, multiplier(1)), want: 900},
		{name: "未调度平台无规则且账号级已配置回退账号级", target: target(6, "gemini", false, multiplier(1)), want: 600},
		{name: "未调度平台无规则且无账号级配置跟随每轮", target: target(7, "gemini", false, multiplier(1)), want: 0},
		{name: "已调度不受平台规则影响仍用账号级", target: target(1, "openai", true, multiplier(1)), want: 120},
		{name: "已调度且无账号级配置", target: target(3, "openai", true, multiplier(1)), want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, supplierAccountHealthGuardResolveInterval(config, tt.target))
		})
	}
}

func TestSupplierAccountHealthGuardResolveIntervalDisabledFallsBackToAccountIntervals(t *testing.T) {
	config := SupplierAccountHealthGuardConfig{
		PlatformMultiplierIntervalsEnabled: false,
		AccountIntervals:                   map[int64]int{7: 300},
		PlatformMultiplierIntervals: map[string][]SupplierAccountHealthGuardMultiplierInterval{
			"openai": {{MinMultiplier: 0, MaxMultiplier: 0, IntervalSeconds: 900}},
		},
	}
	tgt := supplierAccountHealthGuardTarget{
		account:  Account{ID: 7, Platform: "openai", Schedulable: false},
		platform: "openai",
	}
	// 总开关关闭时未调度账号也走账号级配置，平台规则不介入。
	require.Equal(t, 300, supplierAccountHealthGuardResolveInterval(config, tgt))
}

func TestSupplierAccountHealthGuardRunSkipsUnschedulableByPlatformMultiplier(t *testing.T) {
	notDue := newSupplierAccountHealthGuardCandidate(91, "低倍率未调度账号", "openai", false, SupplierAccountHealthGuardSource{ProviderAccountID: 91})
	notDue.LocalAccount.Extra[supplierHealthGuardLastCheckedAtExtraKey] = time.Date(2026, 8, 17, 9, 58, 0, 0, time.UTC).Format(time.RFC3339)
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{notDue}}
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{}, errs: map[int64]error{}}
	store := &supplierAccountHealthGuardAccountStoreStub{}
	guard := NewSupplierAccountHealthGuardService(repo, store, tester)

	now := time.Date(2026, 8, 17, 10, 0, 0, 0, time.UTC)
	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:                         []int64{91},
		PlatformModels:                     map[string]string{"openai": "gpt-4o-mini"},
		PlatformMultiplierIntervalsEnabled: true,
		PlatformMultiplierIntervals: map[string][]SupplierAccountHealthGuardMultiplierInterval{
			"openai": {{MinMultiplier: 0, MaxMultiplier: 2, IntervalSeconds: 300}},
		},
	}, now)

	require.NoError(t, err)
	require.Empty(t, tester.calls)
	require.Equal(t, 1, result.SkippedCount)
	require.Zero(t, result.CheckedCount)
	require.Equal(t, []string{"未到检查间隔"}, supplierAccountHealthGuardReasonNames(result.SkipReasons))
}

func TestSupplierAccountHealthGuardRunChecksSchedulableIgnoringPlatformMultiplier(t *testing.T) {
	// 已开调度账号即便距上次检查很近，也不受平台倍率规则约束，照常测试。
	due := newSupplierAccountHealthGuardCandidate(92, "已调度账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: 92})
	due.LocalAccount.Extra[supplierHealthGuardLastCheckedAtExtraKey] = time.Date(2026, 8, 17, 9, 59, 0, 0, time.UTC).Format(time.RFC3339)
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{due}}
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{92: {Status: "success", LatencyMs: 100}}, errs: map[int64]error{}}
	store := &supplierAccountHealthGuardAccountStoreStub{}
	guard := NewSupplierAccountHealthGuardService(repo, store, tester)

	now := time.Date(2026, 8, 17, 10, 0, 0, 0, time.UTC)
	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:                         []int64{92},
		PlatformModels:                     map[string]string{"openai": "gpt-4o-mini"},
		PlatformMultiplierIntervalsEnabled: true,
		PlatformMultiplierIntervals: map[string][]SupplierAccountHealthGuardMultiplierInterval{
			"openai": {{MinMultiplier: 0, MaxMultiplier: 0, IntervalSeconds: 3600}},
		},
	}, now)

	require.NoError(t, err)
	require.Equal(t, 1, result.CheckedCount)
	require.Zero(t, result.SkippedCount)
}
