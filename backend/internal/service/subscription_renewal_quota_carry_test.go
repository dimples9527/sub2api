package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func newQuotaCarryTestService(t *testing.T, group *Group, sub *UserSubscription, now time.Time) (*SubscriptionService, *subscriptionUserSubRepoStub) {
	t.Helper()
	groupRepo := &subscriptionGroupRepoStub{group: group}
	subRepo := newSubscriptionUserSubRepoStub()
	if sub != nil {
		subRepo.seed(sub)
	}
	svc := NewSubscriptionService(groupRepo, subRepo, nil, nil, nil)
	svc.now = func() time.Time { return now }
	return svc, subRepo
}

func TestRenewActiveDailyCardExhaustedImmediatelyUsable(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	start := now.Add(-2 * time.Hour)
	oldExpiry := start.AddDate(0, 0, 1)
	windowStart := start
	limit := 10.0
	group := &Group{ID: 1, SubscriptionType: SubscriptionTypeSubscription, DailyLimitUSD: &limit}
	svc, _ := newQuotaCarryTestService(t, group, &UserSubscription{
		ID: 100, UserID: 200, GroupID: 1,
		StartsAt: start, ExpiresAt: oldExpiry, Status: SubscriptionStatusActive,
		DailyWindowStart: &windowStart, DailyUsageUSD: 10,
	}, now)

	sub, reused, err := svc.AssignOrExtendSubscription(context.Background(), &AssignSubscriptionInput{
		UserID: 200, GroupID: 1, ValidityDays: 1,
	})

	require.NoError(t, err)
	require.True(t, reused)
	require.Equal(t, oldExpiry.AddDate(0, 0, 1), sub.ExpiresAt)
	require.Equal(t, 0.0, sub.DailyUsageUSD)
	require.Equal(t, 0.0, sub.DailyCarryUSD)
	require.True(t, sub.CheckDailyLimit(group, 0), "renewed exhausted day card must be usable immediately")
	require.NotNil(t, sub.DailyWindowStart)
	require.Equal(t, sub.ExpiresAt, *sub.DailyWindowStart, "daily pool anchor stops calendar-day refresh until expiry")
	require.False(t, sub.NeedsDailyResetAt(now.Add(12*time.Hour)), "renewed day card must not reset at next midnight")
	require.Equal(t, sub.ExpiresAt, *sub.DailyResetTime())
}

func TestRenewActiveDailyCardCarriesRemainingQuota(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	start := now.Add(-2 * time.Hour)
	oldExpiry := start.AddDate(0, 0, 1)
	windowStart := start
	limit := 10.0
	group := &Group{ID: 1, SubscriptionType: SubscriptionTypeSubscription, DailyLimitUSD: &limit}
	svc, _ := newQuotaCarryTestService(t, group, &UserSubscription{
		ID: 101, UserID: 201, GroupID: 1,
		StartsAt: start, ExpiresAt: oldExpiry, Status: SubscriptionStatusActive,
		DailyWindowStart: &windowStart, DailyUsageUSD: 2,
	}, now)

	sub, _, err := svc.AssignOrExtendSubscription(context.Background(), &AssignSubscriptionInput{
		UserID: 201, GroupID: 1, ValidityDays: 1,
	})

	require.NoError(t, err)
	require.Equal(t, 8.0, sub.DailyCarryUSD)
	require.Equal(t, 0.0, sub.DailyUsageUSD)
	require.Equal(t, oldExpiry.AddDate(0, 0, 1), sub.ExpiresAt)
	require.True(t, sub.CheckDailyLimit(group, 18), "remaining 8 + new 10 must be usable")
	require.False(t, sub.CheckDailyLimit(group, 18.01))
}

func TestRenewActiveMonthlyPlanCarriesRemainingAndSuppressesPeriodicReset(t *testing.T) {
	now := time.Date(2026, 1, 11, 0, 0, 0, 0, time.UTC)
	start := now.AddDate(0, 0, -10)
	oldExpiry := start.AddDate(0, 0, 30)
	monthStart := start
	limit := 100.0
	group := &Group{ID: 2, SubscriptionType: SubscriptionTypeSubscription, MonthlyLimitUSD: &limit}
	svc, _ := newQuotaCarryTestService(t, group, &UserSubscription{
		ID: 102, UserID: 202, GroupID: 2,
		StartsAt: start, ExpiresAt: oldExpiry, Status: SubscriptionStatusActive,
		MonthlyWindowStart: &monthStart, MonthlyUsageUSD: 30,
	}, now)

	sub, _, err := svc.AssignOrExtendSubscription(context.Background(), &AssignSubscriptionInput{
		UserID: 202, GroupID: 2, ValidityDays: 30,
	})

	require.NoError(t, err)
	require.Equal(t, oldExpiry.AddDate(0, 0, 30), sub.ExpiresAt)
	require.Equal(t, 70.0, sub.MonthlyCarryUSD)
	require.Equal(t, 0.0, sub.MonthlyUsageUSD)
	require.True(t, sub.CheckMonthlyLimit(group, 170))
	require.False(t, sub.CheckMonthlyLimit(group, 170.01))
	require.Equal(t, sub.ExpiresAt, *sub.MonthlyResetTime(), "monthly pool must not reset before expiry")
	require.False(t, sub.NeedsMonthlyResetAt(now.AddDate(0, 0, 31)))
	// 窗口起点挪到“新到期时间 - 30 天”，即旧到期时间
	require.NotNil(t, sub.MonthlyWindowStart)
	require.Equal(t, oldExpiry, *sub.MonthlyWindowStart)
}

func TestRenewActiveMixedWindowsMonthlyPoolAndDailyThrottle(t *testing.T) {
	now := time.Date(2026, 1, 11, 0, 0, 0, 0, time.UTC)
	start := now.AddDate(0, 0, -10)
	oldExpiry := start.AddDate(0, 0, 30)
	oldDayStart := time.Date(2026, 1, 11, 0, 0, 0, 0, time.UTC)
	oldMonthStart := start
	daily, monthly := 10.0, 100.0
	group := &Group{
		ID: 3, SubscriptionType: SubscriptionTypeSubscription,
		DailyLimitUSD: &daily, MonthlyLimitUSD: &monthly,
	}
	svc, _ := newQuotaCarryTestService(t, group, &UserSubscription{
		ID: 103, UserID: 203, GroupID: 3,
		StartsAt: start, ExpiresAt: oldExpiry, Status: SubscriptionStatusActive,
		DailyWindowStart: &oldDayStart, DailyUsageUSD: 4,
		MonthlyWindowStart: &oldMonthStart, MonthlyUsageUSD: 30,
	}, now)

	sub, _, err := svc.AssignOrExtendSubscription(context.Background(), &AssignSubscriptionInput{
		UserID: 203, GroupID: 3, ValidityDays: 30,
	})

	require.NoError(t, err)
	// 月窗口是最长窗口 → 余额池，不随周期重置
	require.Equal(t, 70.0, sub.MonthlyCarryUSD)
	require.Equal(t, 0.0, sub.MonthlyUsageUSD)
	require.Equal(t, oldExpiry, *sub.MonthlyWindowStart)
	// 日窗口是节流窗口 → 保留原刷新节奏，仅把当前剩余结转叠加
	require.Equal(t, 6.0, sub.DailyCarryUSD)
	require.Equal(t, 0.0, sub.DailyUsageUSD)
	require.Equal(t, oldDayStart, *sub.DailyWindowStart)
	require.True(t, sub.CheckDailyLimit(group, 16))
	require.False(t, sub.CheckDailyLimit(group, 16.01))
	require.True(t, sub.CheckMonthlyLimit(group, 170))
}

func TestRenewActiveTwiceAccumulatesCarryWithoutDoubleCounting(t *testing.T) {
	now := time.Date(2026, 1, 11, 0, 0, 0, 0, time.UTC)
	start := now.AddDate(0, 0, -10)
	oldExpiry := start.AddDate(0, 0, 30)
	monthStart := start
	limit := 100.0
	group := &Group{ID: 4, SubscriptionType: SubscriptionTypeSubscription, MonthlyLimitUSD: &limit}
	svc, _ := newQuotaCarryTestService(t, group, &UserSubscription{
		ID: 104, UserID: 204, GroupID: 4,
		StartsAt: start, ExpiresAt: oldExpiry, Status: SubscriptionStatusActive,
		MonthlyWindowStart: &monthStart, MonthlyUsageUSD: 30,
	}, now)

	first, _, err := svc.AssignOrExtendSubscription(context.Background(), &AssignSubscriptionInput{
		UserID: 204, GroupID: 4, ValidityDays: 30,
	})
	require.NoError(t, err)
	require.Equal(t, 70.0, first.MonthlyCarryUSD)

	// 模拟第一次续购后消费了 50
	first.MonthlyUsageUSD = 50
	require.NoError(t, svc.userSubRepo.Update(context.Background(), first))

	second, _, err := svc.AssignOrExtendSubscription(context.Background(), &AssignSubscriptionInput{
		UserID: 204, GroupID: 4, ValidityDays: 30,
	})
	require.NoError(t, err)
	require.Equal(t, 120.0, second.MonthlyCarryUSD, "remaining 100+70-50=120")
	require.Equal(t, 0.0, second.MonthlyUsageUSD)
	require.Equal(t, oldExpiry.AddDate(0, 0, 60), second.ExpiresAt)
	require.True(t, second.CheckMonthlyLimit(group, 220))
	require.False(t, second.CheckMonthlyLimit(group, 220.01))
}

func TestRenewExpiredSubscriptionClearsCarry(t *testing.T) {
	now := time.Date(2026, 2, 11, 0, 0, 0, 0, time.UTC)
	start := now.AddDate(0, 0, -40)
	expiry := now.AddDate(0, 0, -5)
	limit := 100.0
	group := &Group{ID: 5, SubscriptionType: SubscriptionTypeSubscription, MonthlyLimitUSD: &limit}
	svc, _ := newQuotaCarryTestService(t, group, &UserSubscription{
		ID: 105, UserID: 205, GroupID: 5,
		StartsAt: start, ExpiresAt: expiry, Status: SubscriptionStatusExpired,
		MonthlyUsageUSD: 80, MonthlyCarryUSD: 70,
	}, now)

	sub, _, err := svc.AssignOrExtendSubscription(context.Background(), &AssignSubscriptionInput{
		UserID: 205, GroupID: 5, ValidityDays: 30,
	})

	require.NoError(t, err)
	require.Equal(t, 0.0, sub.MonthlyCarryUSD)
	require.Equal(t, 0.0, sub.MonthlyUsageUSD)
	require.Equal(t, now.AddDate(0, 0, 30), sub.ExpiresAt)
	require.True(t, sub.CheckMonthlyLimit(group, 100))
	require.False(t, sub.CheckMonthlyLimit(group, 100.01))
}

func TestProgressUsesEffectiveLimitIncludingCarry(t *testing.T) {
	limit := 100.0
	group := &Group{ID: 6, Name: "monthly", MonthlyLimitUSD: &limit}
	windowStart := time.Now().AddDate(0, 0, -5)
	sub := &UserSubscription{
		MonthlyWindowStart: &windowStart,
		MonthlyUsageUSD:    50,
		MonthlyCarryUSD:    70,
		ExpiresAt:          time.Now().AddDate(0, 0, 25),
	}
	svc := &SubscriptionService{}
	progress := svc.calculateProgress(sub, group)
	require.NotNil(t, progress.Monthly)
	require.Equal(t, 170.0, progress.Monthly.LimitUSD)
	require.Equal(t, 120.0, progress.Monthly.RemainingUSD)
}
