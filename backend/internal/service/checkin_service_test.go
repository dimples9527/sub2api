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
	ledger     []CheckInPointsLedgerEntry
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

func (r *stubCheckInRepo) MakeupCheckIn(_ context.Context, userID int64, date string, cost int64, _ int, _ map[string]bool) (MakeupResult, error) {
	for _, rec := range r.records[userID] {
		if rec.Date == date {
			return MakeupResult{}, ErrMakeupAlreadyChecked
		}
	}
	if r.points[userID] < cost {
		return MakeupResult{}, ErrCheckInPointsInsufficient
	}
	r.points[userID] -= cost
	r.records[userID] = append(r.records[userID], CheckInRecord{UserID: userID, Date: date, IsMakeup: true})
	return MakeupResult{Date: date, PointsCost: cost, PointsBalance: r.points[userID], MakeupsUsed: 1}, nil
}
func (r *stubCheckInRepo) CountMakeupsInMonth(_ context.Context, _ int64, _ string) (int, error) {
	return 0, nil
}
func (r *stubCheckInRepo) ApplyLuckyDraw(_ context.Context, userID int64, _ string, extra int64, _ float64) (int64, error) {
	r.points[userID] += extra
	return extra, nil
}
func (r *stubCheckInRepo) HasLuckyDraw(_ context.Context, _ int64, _ string) (bool, error) {
	return false, nil
}
func (r *stubCheckInRepo) GrantFullMonthReward(_ context.Context, userID int64, _ string, points int64) (bool, error) {
	r.points[userID] += points
	return true, nil
}
func (r *stubCheckInRepo) ListCheckInDates(_ context.Context, userID int64) ([]string, error) {
	dates := make([]string, 0, len(r.records[userID]))
	for _, rec := range r.records[userID] {
		dates = append(dates, rec.Date)
	}
	return dates, nil
}
func (r *stubCheckInRepo) ListPointsLedger(_ context.Context, _ int64, offset, limit int) ([]CheckInPointsLedgerEntry, int64, error) {
	if offset >= len(r.ledger) {
		return []CheckInPointsLedgerEntry{}, int64(len(r.ledger)), nil
	}
	end := offset + limit
	if end > len(r.ledger) {
		end = len(r.ledger)
	}
	return append([]CheckInPointsLedgerEntry(nil), r.ledger[offset:end]...), int64(len(r.ledger)), nil
}
func (r *stubCheckInRepo) PointsLedgerSummary(_ context.Context, userID int64) (int64, int64, int64, error) {
	return r.points[userID], 0, 0, nil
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
	if board.Entries[0].Name != "3***@q***" || board.Entries[0].Points != 980 || !board.Entries[0].IsMe {
		t.Fatalf("unexpected first entry: %+v", board.Entries[0])
	}
	if board.Entries[1].Name != "z***" || board.Entries[1].Points != 600 {
		t.Fatalf("unexpected username masked entry: %+v", board.Entries[1])
	}
	if board.Entries[2].Name != "用户***" || board.Entries[2].Points != 140 {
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
	if got := maskCheckInEmail("31851233208@qq.com"); got != "3***@q***" {
		t.Fatalf("mask email = %q", got)
	}
	if got := maskCheckInEmail("ab@example.com"); got != "a***@e***" {
		t.Fatalf("mask short email = %q", got)
	}
	if got := maskCheckInEmail("not-an-email"); got != "n***" {
		t.Fatalf("invalid email should be masked: %q", got)
	}
	if got := maskCheckInEmail(""); got != "" {
		t.Fatalf("empty email = %q", got)
	}
	if got := maskCheckInIdentifier("zhongyijun"); got != "z***" {
		t.Fatalf("mask username = %q", got)
	}
	if got := maskCheckInIdentifier("bob"); got != "b***" {
		t.Fatalf("mask short username = %q", got)
	}
	if got := maskCheckInIdentifier("x"); got != "*" {
		t.Fatalf("mask single username = %q", got)
	}
}

func TestCheckInEngagementConfigDefaults(t *testing.T) {
	cfg := DefaultCheckInEngagementConfig()
	if cfg.MakeupPointsCost != 200 || cfg.MakeupPerMonth != 2 || cfg.MakeupMaxDays != 3 {
		t.Fatalf("unexpected makeup defaults: %+v", cfg)
	}
	if cfg.FullMonthPoints != 1000 {
		t.Fatalf("full month points = %d, want 1000", cfg.FullMonthPoints)
	}
	if len(cfg.LuckyDrawOptions) != 8 {
		t.Fatalf("lucky options = %d, want 8", len(cfg.LuckyDrawOptions))
	}
	multipliers, fixed := 0, 0
	for _, opt := range cfg.LuckyDrawOptions {
		switch opt.RewardType {
		case luckyRewardTypeMultiplier:
			multipliers++
		case luckyRewardTypeFixed:
			fixed++
			if opt.FixedPoints < 1 {
				t.Fatalf("fixed option has no points: %+v", opt)
			}
		default:
			t.Fatalf("unexpected reward type: %s", opt.RewardType)
		}
	}
	if multipliers != 4 || fixed != 4 {
		t.Fatalf("want 4 multiplier + 4 fixed options, got %d + %d", multipliers, fixed)
	}
	if _, err := normalizeCheckInEngagementConfig(cfg); err != nil {
		t.Fatalf("default config invalid: %v", err)
	}
	bad := DefaultCheckInEngagementConfig()
	bad.LuckyDrawOptions[0].Weight = -1
	if _, err := normalizeCheckInEngagementConfig(bad); err == nil {
		t.Fatal("expected error for invalid lucky weight")
	}
	badFixed := DefaultCheckInEngagementConfig()
	badFixed.LuckyDrawOptions[4].FixedPoints = 0
	if _, err := normalizeCheckInEngagementConfig(badFixed); err == nil {
		t.Fatal("expected error for zero fixed points")
	}
}

func TestPickLuckyOption(t *testing.T) {
	opts := DefaultCheckInEngagementConfig().LuckyDrawOptions
	// 按档位在配置中的下标统计，避免固定档 multiplier=0 汇总冲突。
	counts := make([]int, len(opts))
	for i := 0; i < 20000; i++ {
		picked := pickLuckyOption(opts)
		for idx := range opts {
			if opts[idx] == picked {
				counts[idx]++
				break
			}
		}
	}
	for i, c := range counts {
		if c == 0 {
			t.Fatalf("option %d never picked: %+v", i, counts)
		}
	}
	// 倍数档概率：1x > 1.5x > 2x > 3x；固定档概率：10 > 20 > 30 > 40。
	if !(counts[0] > counts[1] && counts[1] > counts[2] && counts[2] > counts[3]) {
		t.Fatalf("multiplier probability order wrong: %+v", counts)
	}
	if !(counts[4] > counts[5] && counts[5] > counts[6] && counts[6] > counts[7]) {
		t.Fatalf("fixed probability order wrong: %+v", counts)
	}
}

func TestLuckyOptionExtraByType(t *testing.T) {
	// 固定档积分与签到基数无关；倍数档按基数换算。
	fixed := LuckyDrawOption{RewardType: luckyRewardTypeFixed, FixedPoints: 20, Multiplier: 0}
	if got := luckyOptionExtra(fixed, 100); got != 20 {
		t.Fatalf("fixed extra = %d, want 20", got)
	}
	if got := luckyOptionExtra(fixed, 0); got != 20 {
		t.Fatalf("fixed extra with zero base = %d, want 20", got)
	}
	mult := LuckyDrawOption{RewardType: luckyRewardTypeMultiplier, Multiplier: 1.5}
	if got := luckyOptionExtra(mult, 100); got != 50 {
		t.Fatalf("multiplier extra = %d, want 50", got)
	}
}

func TestMakeupStreakOnDate(t *testing.T) {
	dates := []string{"2026-12-10", "2026-12-11", "2026-12-12", "2026-12-14"}
	if got := makeupStreakOnDate(dates, "2026-12-12"); got != 3 {
		t.Fatalf("streak on 12-12 = %d, want 3", got)
	}
	if got := makeupStreakOnDate(dates, "2026-12-13"); got != 0 {
		t.Fatalf("streak on 12-13 = %d, want 0 (not signed)", got)
	}
	if got := makeupStreakOnDate(dates, "2026-12-14"); got != 1 {
		t.Fatalf("streak on 12-14 = %d, want 1", got)
	}
}

func TestMakeupCheckInValidation(t *testing.T) {
	repo := newStubCheckInRepo()
	repo.points[1] = 1000
	svc := NewCheckInService(repo, nil, newStubSettingRepo(), nil)
	ctx := context.Background()
	today := time.Now().In(checkInLocation)

	// 今天不可补
	if _, err := svc.MakeupCheckIn(ctx, 1, checkInDateKey(today)); err != ErrMakeupOutOfRange {
		t.Fatalf("today makeup err = %v, want out of range", err)
	}
	// 太旧不可补
	old := today.AddDate(0, 0, -10).Format("2006-01-02")
	if _, err := svc.MakeupCheckIn(ctx, 1, old); err != ErrMakeupOutOfRange {
		t.Fatalf("old makeup err = %v, want out of range", err)
	}
	// 合法补签
	valid := today.AddDate(0, 0, -1).Format("2006-01-02")
	repo.records[1] = append(repo.records[1], CheckInRecord{UserID: 1, Date: valid})
	if _, err := svc.MakeupCheckIn(ctx, 1, valid); err != ErrMakeupAlreadyChecked {
		t.Fatalf("duplicate makeup err = %v, want already", err)
	}
	// 积分不足
	repo2 := newStubCheckInRepo()
	repo2.points[1] = 10
	svc2 := NewCheckInService(repo2, nil, newStubSettingRepo(), nil)
	if _, err := svc2.MakeupCheckIn(ctx, 1, valid); err != ErrCheckInPointsInsufficient {
		t.Fatalf("insufficient makeup err = %v", err)
	}
}

func TestGetEngagementDataLuckyDrawStatus(t *testing.T) {
	ctx := context.Background()
	repo := newStubCheckInRepo()
	svc := NewCheckInService(repo, nil, newStubSettingRepo(), nil)
	date := checkInDateKey(time.Now())

	// 未签到：不可抽，也不展示已抽结果。
	data, err := svc.GetEngagementData(ctx, 7)
	if err != nil {
		t.Fatalf("GetEngagementData: %v", err)
	}
	if data.LuckyDraw == nil || !data.LuckyDraw.Enabled || data.LuckyDraw.CheckedToday ||
		data.LuckyDraw.CanDraw || data.LuckyDraw.DrawnToday {
		t.Fatalf("unexpected lucky status before check-in: %+v", data.LuckyDraw)
	}

	// 今日已签到、未抽：常驻区域可点击。
	repo.records[7] = []CheckInRecord{{UserID: 7, Date: date, PointsAwarded: 100}}
	data, err = svc.GetEngagementData(ctx, 7)
	if err != nil {
		t.Fatalf("GetEngagementData after check-in: %v", err)
	}
	if !data.LuckyDraw.CheckedToday || !data.LuckyDraw.CanDraw || data.LuckyDraw.DrawnToday {
		t.Fatalf("unexpected lucky status after check-in: %+v", data.LuckyDraw)
	}

	// 已抽：从流水还原倍数与额外积分，不再可抽。
	repo.ledger = []CheckInPointsLedgerEntry{{Kind: "lucky", Ref: "lucky-" + date, Delta: 50}}
	data, err = svc.GetEngagementData(ctx, 7)
	if err != nil {
		t.Fatalf("GetEngagementData after draw: %v", err)
	}
	if !data.LuckyDraw.DrawnToday || data.LuckyDraw.CanDraw ||
		data.LuckyDraw.Multiplier != 1.5 || data.LuckyDraw.ExtraPoints != 50 || data.LuckyDraw.BasePoints != 100 {
		t.Fatalf("unexpected lucky status after draw: %+v", data.LuckyDraw)
	}
}
