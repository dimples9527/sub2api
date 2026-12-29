package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type supplierHealthGuardErrorRecovererStub struct {
	calls  []int64
	opts   []AccountRecoveryOptions
	result *SuccessfulTestRecoveryResult
	err    error
}

func (s *supplierHealthGuardErrorRecovererStub) RecoverAccountState(_ context.Context, accountID int64, options AccountRecoveryOptions) (*SuccessfulTestRecoveryResult, error) {
	s.calls = append(s.calls, accountID)
	s.opts = append(s.opts, options)
	return s.result, s.err
}

func supplierHealthGuardErrorCandidate(accountID int64, status string, healthyCount int) SupplierAccountHealthGuardCandidate {
	candidate := newSupplierAccountHealthGuardCandidate(accountID, "异常账号", "openai", true, SupplierAccountHealthGuardSource{ProviderAccountID: accountID})
	candidate.LocalAccount.Status = status
	if healthyCount > 0 {
		candidate.LocalAccount.Extra[supplierHealthGuardHealthyCountExtraKey] = healthyCount
	}
	return candidate
}

func TestSupplierAccountHealthGuardAutoRecoversErrorStatusAfterSuccessfulTest(t *testing.T) {
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{
		supplierHealthGuardErrorCandidate(21, StatusError, 3),
	}}
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{
		21: {Status: "success", LatencyMs: 120},
	}}
	store := &supplierAccountHealthGuardAccountStoreStub{}
	recoverer := &supplierHealthGuardErrorRecovererStub{result: &SuccessfulTestRecoveryResult{ClearedError: true}}
	guard := NewSupplierAccountHealthGuardService(repo, store, tester)
	guard.SetErrorRecoverer(recoverer)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:    []int64{21},
		AccountModels: map[int64]string{21: "gpt-test"},
	}, time.Now())
	require.NoError(t, err)
	require.Len(t, tester.calls, 1)
	require.Equal(t, []int64{21}, recoverer.calls)
	require.True(t, recoverer.opts[0].InvalidateToken)
	require.Empty(t, store.setCalls, "恢复异常状态不应顺带改动调度开关")
	require.Equal(t, 1, result.RecoveredCount)
	require.Equal(t, 1, result.RecoveredErrorCount)

	item := result.Items[0]
	require.Equal(t, SupplierAccountHealthGuardActionRecovered, item.Action)
	require.Equal(t, supplierAccountHealthGuardRecoveredErrorReason, item.Reason)
	require.Equal(t, 1, item.ConsecutiveHealthy, "健康计数应从 1 重新起算，避免沿用异常前的旧计数")
	require.Equal(t, item.SchedulableBefore, item.SchedulableAfter)
}

func TestSupplierAccountHealthGuardDoesNotRecoverErrorStatusAfterFailedTest(t *testing.T) {
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{
		supplierHealthGuardErrorCandidate(22, StatusError, 0),
	}}
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{
		22: {Status: "failed", ErrorMessage: "上游 403"},
	}}
	recoverer := &supplierHealthGuardErrorRecovererStub{result: &SuccessfulTestRecoveryResult{ClearedError: true}}
	guard := NewSupplierAccountHealthGuardService(repo, &supplierAccountHealthGuardAccountStoreStub{}, tester)
	guard.SetErrorRecoverer(recoverer)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:    []int64{22},
		AccountModels: map[int64]string{22: "gpt-test"},
	}, time.Now())
	require.NoError(t, err)
	require.Empty(t, recoverer.calls, "测试失败时绝不能清除异常状态")
	require.Zero(t, result.RecoveredCount)
	require.Zero(t, result.RecoveredErrorCount)
	require.Equal(t, SupplierAccountHealthGuardActionNone, result.Items[0].Action)
	require.Contains(t, result.Items[0].Reason, "异常状态未恢复")
}

func TestSupplierAccountHealthGuardSkipsDisabledStatusAndHonorsAutoRecoverSwitch(t *testing.T) {
	cases := []struct {
		name            string
		status          string
		autoRecover     *bool
		wantUnavailable int
	}{
		{name: "人工停用账号不自动恢复", status: StatusDisabled, wantUnavailable: 1},
		{name: "显式关闭自动恢复开关", status: StatusError, autoRecover: boolPtr(false), wantUnavailable: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{
				supplierHealthGuardErrorCandidate(23, tc.status, 0),
			}}
			tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{}}
			recoverer := &supplierHealthGuardErrorRecovererStub{result: &SuccessfulTestRecoveryResult{ClearedError: true}}
			guard := NewSupplierAccountHealthGuardService(repo, &supplierAccountHealthGuardAccountStoreStub{}, tester)
			guard.SetErrorRecoverer(recoverer)

			result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
				AccountIDs:       []int64{23},
				AccountModels:    map[int64]string{23: "gpt-test"},
				AutoRecoverError: tc.autoRecover,
			}, time.Now())
			require.NoError(t, err)
			require.Empty(t, tester.calls)
			require.Empty(t, recoverer.calls)
			require.Equal(t, tc.wantUnavailable, result.UnavailableCount)
		})
	}
}

func TestSupplierAccountHealthGuardAutoRecoverFailureDoesNotMarkRecovered(t *testing.T) {
	repo := &supplierAccountHealthGuardRepoStub{candidates: []SupplierAccountHealthGuardCandidate{
		supplierHealthGuardErrorCandidate(24, StatusError, 0),
	}}
	tester := &supplierAccountHealthGuardTesterStub{results: map[int64]*ScheduledTestResult{
		24: {Status: "success", LatencyMs: 100},
	}}
	recoverer := &supplierHealthGuardErrorRecovererStub{err: errors.New("数据库写入失败")}
	guard := NewSupplierAccountHealthGuardService(repo, &supplierAccountHealthGuardAccountStoreStub{}, tester)
	guard.SetErrorRecoverer(recoverer)

	result, err := guard.Run(context.Background(), SupplierAccountHealthGuardConfig{
		AccountIDs:    []int64{24},
		AccountModels: map[int64]string{24: "gpt-test"},
	}, time.Now())
	require.NoError(t, err)
	require.Equal(t, SupplierAccountHealthGuardActionNone, result.Items[0].Action)
	require.Zero(t, result.RecoveredErrorCount)
	require.Contains(t, result.Items[0].ErrorMessage, "自动恢复异常状态失败")
}
