package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

type stubCheckInRepo struct {
	records    map[int64][]CheckInRecord
	points     map[int64]int64
	balances   map[int64]float64
	identities map[int64]CheckInUserIdentity
	rankRows   []CheckInRankRow
}

func newStubCheckInRepo() *stubCheckInRepo {
	return &stubCheckInRepo{
		records:    make(map[int64][]CheckInRecord),
		points:     make(map[int64]int64),
		balances:   make(map[int64]float64),
		identities: make(map[int64]CheckInUserIdentity),
	}
}

func (r *stubCheckInRepo) ListRecords(_ context.Context, userID int64) ([]CheckInRecord, error) {
	return append([]CheckInRecord(nil), r.records[userID]...), nil
}

func (r *stubCheckInRepo) ListRecentDatesByUsers(_ context.Context, userIDs []int64, _ string) (map[int64][]string, error) {
	result := make(map[int64][]string)
	for _, userID := range userIDs {
		for _, record := range r.records[userID] {
			result[userID] = append(result[userID], record.Date)
		}
	}
	return result, nil
}

func (r *stubCheckInRepo) CheckInWithPoints(_ context.Context, userID int64, date string, points int64) (bool, error) {
	for _, record := range r.records[userID] {
		if record.Date == date {
			return false, nil
		}
	}
	r.records[userID] = append(r.records[userID], CheckInRecord{UserID: userID, Date: date, PointsAwarded: points})
	r.points[userID] += points
	return true, nil
}

func (r *stubCheckInRepo) GetPointsBalance(_ context.Context, userID int64) (int64, error) {
	return r.points[userID], nil
}

func (r *stubCheckInRepo) RedeemPoints(_ context.Context, userID int64, points int64, pointsPerUnit int64, _ string) (int64, float64, float64, error) {
	if r.points[userID] < points {
		return 0, 0, 0, ErrCheckInPointsInsufficient
	}
	r.points[userID] -= points
	amount := float64(points) / float64(pointsPerUnit)
	r.balances[userID] += amount
	return r.points[userID], amount, r.balances[userID], nil
}

func (r *stubCheckInRepo) ListUserIdentities(_ context.Context, userIDs []int64) (map[int64]CheckInUserIdentity, error) {
	result := make(map[int64]CheckInUserIdentity, len(userIDs))
	for _, id := range userIDs {
		if identity, ok := r.identities[id]; ok {
			result[id] = identity
		}
	}
	return result, nil
}

func (r *stubCheckInRepo) Rank(_ context.Context, period string, _ int) ([]CheckInRankRow, error) {
	if period == "month" || period == "total" {
		return append([]CheckInRankRow(nil), r.rankRows...), nil
	}
	return append([]CheckInRankRow(nil), r.rankRows...), nil
}

func (r *stubCheckInRepo) RankOfUser(_ context.Context, _ int64, _ string) (int, error) {
	return 0, nil
}

func checkInDateOffset(days int) string {
	return checkInDateKey(time.Now().AddDate(0, 0, days))
}

func TestCheckInServiceStatusAndCheckIn(t *testing.T) {
	repo := newStubCheckInRepo()
	svc := NewCheckInService(repo, nil, nil, nil)
	// 固定随机偏移为 0 → 每日抽到区间下限 50 积分。
	svc.rng = func(int64) (int64, error) { return 0, nil }
	ctx := context.Background()

	status, err := svc.GetStatus(ctx, 1)
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if status.Streak != 0 || status.TotalDays != 0 || status.CheckedToday {
		t.Fatalf("unexpected initial status: %+v", status)
	}
	if status.DailyPointsMin != 50 || status.DailyPointsMax != 100 ||
		status.ExchangePointsPerUnit != 1000 || status.MinRedeemPoints != 100 || status.RedeemStepPoints != 100 {
		t.Fatalf("unexpected default points config in status: %+v", status)
	}
	if status.NextMilestone == nil || status.NextMilestone.Day != 7 || status.NextMilestone.Points != 600 {
		t.Fatalf("unexpected next milestone: %+v", status.NextMilestone)
	}
	if len(status.Milestones) != 2 || status.Milestones[0].Points != 600 || status.Milestones[1].Points != 6000 {
		t.Fatalf("unexpected milestones: %+v", status.Milestones)
	}

	status, err = svc.CheckIn(ctx, 1)
	if err != nil {
		t.Fatalf("CheckIn: %v", err)
	}
	if !status.CheckedToday || status.Streak != 1 || status.TotalDays != 1 {
		t.Fatalf("unexpected status after check-in: %+v", status)
	}
	if status.PointsAwarded != 50 || status.PointsBalance != 50 || status.PointsEarned != 50 || status.MonthPoints != 50 {
		t.Fatalf("unexpected points after check-in: %+v", status)
	}
	if repo.records[1][0].PointsAwarded != 50 || repo.records[1][0].Reward != 0 {
		t.Fatalf("record = %+v, want points_awarded=50 reward=0", repo.records[1][0])
	}
	if got := status.PointsByDate[status.Today]; got != 50 {
		t.Fatalf("points_by_date[today] = %d, want 50", got)
	}

	// 重复签到不重新随机、不重复加分。
	svc.rng = func(int64) (int64, error) { return 50, nil }
	if _, err := svc.CheckIn(ctx, 1); !errors.Is(err, ErrAlreadyCheckedIn) {
		t.Fatalf("second check-in error = %v, want ErrAlreadyCheckedIn", err)
	}
	if repo.points[1] != 50 {
		t.Fatalf("points after duplicate = %d, want 50", repo.points[1])
	}

	// 新用户抽到区间上限 100。
	svc.rng = func(int64) (int64, error) { return 50, nil } // 51-1=50 → 50+50=100
	upperStatus, err := svc.CheckIn(ctx, 2)
	if err != nil {
		t.Fatalf("CheckIn user2: %v", err)
	}
	if upperStatus.PointsAwarded != 100 {
		t.Fatalf("upper bound points = %d, want 100", upperStatus.PointsAwarded)
	}
}

func TestCheckInPointsForDayBounds(t *testing.T) {
	cfg := DefaultCheckInConfig()
	var gotN int64
	rngMin := func(n int64) (int64, error) { gotN = n; return 0, nil }
	points, err := checkInPointsForDay(1, cfg, rngMin)
	if err != nil || points != 50 || gotN != 51 {
		t.Fatalf("min draw: points=%d n=%d err=%v", points, gotN, err)
	}
	rngMax := func(n int64) (int64, error) { return n - 1, nil }
	points, err = checkInPointsForDay(3, cfg, rngMax)
	if err != nil || points != 100 {
		t.Fatalf("max draw: points=%d err=%v", points, err)
	}
	// 档位日固定积分，不消耗随机数。
	called := false
	fixed, err := checkInPointsForDay(7, cfg, func(int64) (int64, error) { called = true; return 0, nil })
	if err != nil || fixed != 600 || called {
		t.Fatalf("tier day: points=%d called=%v err=%v", fixed, called, err)
	}
	fixed, err = checkInPointsForDay(30, cfg, rngMin)
	if err != nil || fixed != 6000 {
		t.Fatalf("day 30 points=%d err=%v", fixed, err)
	}
	// 上下限相等时等价固定值。
	flat := *cfg
	flat.DailyPointsMin, flat.DailyPointsMax = 66, 66
	points, err = checkInPointsForDay(2, &flat, func(int64) (int64, error) { called = true; return 0, nil })
	if err != nil || points != 66 || called {
		t.Fatalf("flat range: points=%d called=%v err=%v", points, called, err)
	}
}

func TestCheckInServiceStreakBreaksOnMissingDay(t *testing.T) {
	repo := newStubCheckInRepo()
	repo.records[1] = []CheckInRecord{
		{Date: checkInDateOffset(-3), PointsAwarded: 50},
		{Date: checkInDateOffset(-1), PointsAwarded: 50},
	}
	svc := NewCheckInService(repo, nil, nil, nil)

	status, err := svc.GetStatus(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if status.Streak != 1 {
		t.Fatalf("streak = %d, want 1", status.Streak)
	}
	if status.PointsEarned != 100 || status.PointsBalance != 0 {
		t.Fatalf("unexpected points: earned=%d balance=%d", status.PointsEarned, status.PointsBalance)
	}
}

func TestCheckInServiceMilestoneReward(t *testing.T) {
	repo := newStubCheckInRepo()
	repo.points[1] = 300 // 前 6 天每日 50 积分已入账
	for day := 1; day < 7; day++ {
		repo.records[1] = append(repo.records[1], CheckInRecord{
			Date: checkInDateOffset(-day), PointsAwarded: 50,
		})
	}
	svc := NewCheckInService(repo, nil, nil, nil)
	svc.rng = func(int64) (int64, error) { return 0, nil }

	status, err := svc.CheckIn(context.Background(), 1)
	if err != nil {
		t.Fatalf("CheckIn: %v", err)
	}
	if status.Streak != 7 {
		t.Fatalf("streak = %d, want 7", status.Streak)
	}
	if status.PointsAwarded != 600 || repo.records[1][6].PointsAwarded != 600 {
		t.Fatalf("day-7 points_awarded = %d, want 600", repo.records[1][6].PointsAwarded)
	}
	if status.PointsBalance != 900 || status.PointsEarned != 900 {
		t.Fatalf("balance=%d earned=%d, want 900/900", status.PointsBalance, status.PointsEarned)
	}
}

func TestCheckInServiceRedeemPoints(t *testing.T) {
	repo := newStubCheckInRepo()
	repo.points[1] = 250
	svc := NewCheckInService(repo, nil, nil, nil)
	ctx := context.Background()

	result, err := svc.RedeemPoints(ctx, 1, 100)
	if err != nil {
		t.Fatalf("RedeemPoints: %v", err)
	}
	if result.PointsDeducted != 100 || result.PointsBalance != 150 || result.AmountAdded != 0.1 || result.Balance != 0.1 {
		t.Fatalf("unexpected redeem result: %+v", result)
	}
	if repo.points[1] != 150 {
		t.Fatalf("remaining points = %d, want 150", repo.points[1])
	}

	// 低于最低兑换（<100）
	if _, err := svc.RedeemPoints(ctx, 1, 50); err == nil {
		t.Fatalf("expected validation error for points below min")
	}
	// 非步长整数倍
	if _, err := svc.RedeemPoints(ctx, 1, 150); err == nil {
		t.Fatalf("expected validation error for non-step points")
	}
	// 0
	if _, err := svc.RedeemPoints(ctx, 1, 0); err == nil {
		t.Fatalf("expected validation error for zero points")
	}
	// 积分不足
	if _, err := svc.RedeemPoints(ctx, 1, 500); !errors.Is(err, ErrCheckInPointsInsufficient) {
		t.Fatalf("expected insufficient points error, got %v", err)
	}
	// 未开积分账户（无账户）也按积分不足处理
	if _, err := svc.RedeemPoints(ctx, 99, 100); !errors.Is(err, ErrCheckInPointsInsufficient) {
		t.Fatalf("expected insufficient points for new account, got %v", err)
	}
}

func TestCheckInLeaderboardMasksUserAndShowsPoints(t *testing.T) {
	repo := newStubCheckInRepo()
	repo.identities = map[int64]CheckInUserIdentity{
		1: {Email: "31851233208@qq.com"},
		2: {Username: "zhongyijun"},
		3: {},
	}
	repo.rankRows = []CheckInRankRow{
		{UserID: 1, Total: 12, Month: 12, TotalPoints: 980, MonthPoints: 980},
		{UserID: 2, Total: 8, Month: 5, TotalPoints: 600, MonthPoints: 350},
		{UserID: 3, Total: 2, Month: 0, TotalPoints: 140, MonthPoints: 0},
	}
	svc := NewCheckInService(repo, nil, nil, nil)
	ctx := context.Background()

	board, err := svc.GetLeaderboard(ctx, 1, "total")
	if err != nil {
		t.Fatalf("GetLeaderboard total: %v", err)
	}
	if len(board.Entries) != 3 {
		t.Fatalf("entries = %d, want 3", len(board.Entries))
	}
	if board.Entries[0].Name != "3185****208@qq.com" || board.Entries[0].Points != 980 || !board.Entries[0].IsMe {
		t.Fatalf("unexpected first entry: %+v", board.Entries[0])
	}
	if board.Entries[1].Name != "zh****un" || board.Entries[1].Points != 600 {
		t.Fatalf("unexpected username masked entry: %+v", board.Entries[1])
	}
	if board.Entries[2].Name != "用户 3" || board.Entries[2].Points != 140 {
		t.Fatalf("unexpected fallback entry: %+v", board.Entries[2])
	}

	monthBoard, err := svc.GetLeaderboard(ctx, 1, "month")
	if err != nil {
		t.Fatalf("GetLeaderboard month: %v", err)
	}
	if monthBoard.Period != "month" || monthBoard.Entries[0].Points != 980 || monthBoard.Entries[1].Points != 350 {
		t.Fatalf("month points not period-scoped: %+v", monthBoard.Entries)
	}
}

func TestMaskCheckInEmailAndIdentifier(t *testing.T) {
	if got := maskCheckInEmail("31851233208@qq.com"); got != "3185****208@qq.com" {
		t.Fatalf("mask email = %q", got)
	}
	if got := maskCheckInEmail("ab@example.com"); got != "a****b@example.com" {
		t.Fatalf("mask short email = %q", got)
	}
	if got := maskCheckInEmail("not-an-email"); got != "" && got == "not-an-email" {
		t.Fatalf("invalid email should be masked: %q", got)
	}
	if got := maskCheckInEmail(""); got != "" {
		t.Fatalf("empty email = %q", got)
	}
	if got := maskCheckInIdentifier("zhongyijun"); got != "zh****un" {
		t.Fatalf("mask username = %q", got)
	}
	if got := maskCheckInIdentifier("bob"); got != "b****b" {
		t.Fatalf("mask short username = %q", got)
	}
	if got := maskCheckInIdentifier("x"); got != "x****" {
		t.Fatalf("mask single username = %q", got)
	}
}
