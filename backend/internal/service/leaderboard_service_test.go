package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

type stubLeaderboardRepo struct {
	rankRows          []LeaderboardRechargeRankRow
	myRank            int
	myTotal           float64
	signInRows        []LeaderboardScoreRankRow
	mySignInRank      int
	mySignInPoints    int64
	mySignInDays      int
	pointsRows        []LeaderboardScoreRankRow
	myPointsRank      int
	myPoints          int64
	identities        map[int64]LeaderboardUserIdentity
	accessSettings    LeaderboardAccessSettings
	savedDefaultAllow bool
	savedAllowUserIDs []int64
	savedDenyUserIDs  []int64
	savedBy           int64
	saveCalls         int
	ruleSettings      LeaderboardRuleSettings
	savedMaskPrefix   int
	ruleUpdatedBy     int64
	ruleSaveCalls     int
}

func newStubLeaderboardRepo() *stubLeaderboardRepo {
	return &stubLeaderboardRepo{
		identities: make(map[int64]LeaderboardUserIdentity),
		accessSettings: LeaderboardAccessSettings{
			DefaultAllowed: false,
			AllowUserIDs:   []int64{},
			DenyUserIDs:    []int64{},
		},
		ruleSettings: LeaderboardRuleSettings{
			MaskPrefixLength: leaderboardDefaultMaskPrefix,
		},
	}
}

func (r *stubLeaderboardRepo) RechargeRank(_ context.Context, limit int) ([]LeaderboardRechargeRankRow, error) {
	rows := append([]LeaderboardRechargeRankRow(nil), r.rankRows...)
	if limit > 0 && len(rows) > limit {
		rows = rows[:limit]
	}
	return rows, nil
}

func (r *stubLeaderboardRepo) RechargeRankAndTotal(_ context.Context, _ int64) (int, float64, error) {
	return r.myRank, r.myTotal, nil
}

func (r *stubLeaderboardRepo) SignInRank(_ context.Context, _ string, limit int) ([]LeaderboardScoreRankRow, error) {
	rows := append([]LeaderboardScoreRankRow(nil), r.signInRows...)
	if limit > 0 && len(rows) > limit {
		rows = rows[:limit]
	}
	return rows, nil
}

func (r *stubLeaderboardRepo) SignInRankOfUser(_ context.Context, _ int64, _ string) (int, int64, int, error) {
	return r.mySignInRank, r.mySignInPoints, r.mySignInDays, nil
}

func (r *stubLeaderboardRepo) PointsRank(_ context.Context, limit int) ([]LeaderboardScoreRankRow, error) {
	rows := append([]LeaderboardScoreRankRow(nil), r.pointsRows...)
	if limit > 0 && len(rows) > limit {
		rows = rows[:limit]
	}
	return rows, nil
}

func (r *stubLeaderboardRepo) PointsRankOfUser(_ context.Context, _ int64) (int, int64, error) {
	return r.myPointsRank, r.myPoints, nil
}

func (r *stubLeaderboardRepo) ListUserIdentities(_ context.Context, _ []int64) (map[int64]LeaderboardUserIdentity, error) {
	return r.identities, nil
}

func (r *stubLeaderboardRepo) GetAccessSettings(_ context.Context) (LeaderboardAccessSettings, error) {
	return r.accessSettings, nil
}

func (r *stubLeaderboardRepo) GetRuleSettings(_ context.Context) (LeaderboardRuleSettings, error) {
	return r.ruleSettings, nil
}

func (r *stubLeaderboardRepo) SaveRuleSettings(_ context.Context, maskPrefixLength int, updatedBy int64) error {
	r.ruleSaveCalls++
	r.savedMaskPrefix = maskPrefixLength
	r.ruleUpdatedBy = updatedBy
	r.ruleSettings = LeaderboardRuleSettings{
		MaskPrefixLength: maskPrefixLength,
		UpdatedAt:        time.Now().UTC(),
		UpdatedBy:        &updatedBy,
	}
	return nil
}

func (r *stubLeaderboardRepo) SaveAccessSettings(_ context.Context, defaultAllowed bool, allowUserIDs, denyUserIDs []int64, updatedBy int64) error {
	r.saveCalls++
	r.savedDefaultAllow = defaultAllowed
	r.savedAllowUserIDs = append([]int64(nil), allowUserIDs...)
	r.savedDenyUserIDs = append([]int64(nil), denyUserIDs...)
	r.savedBy = updatedBy
	r.accessSettings = LeaderboardAccessSettings{
		DefaultAllowed: defaultAllowed,
		AllowUserIDs:   append([]int64(nil), allowUserIDs...),
		DenyUserIDs:    append([]int64(nil), denyUserIDs...),
		UpdatedAt:      time.Now().UTC(),
		UpdatedBy:      &updatedBy,
	}
	return nil
}

func TestLeaderboardSignInAndPointsBoards(t *testing.T) {
	repo := newStubLeaderboardRepo()
	repo.accessSettings.DefaultAllowed = true
	repo.identities = map[int64]LeaderboardUserIdentity{
		1: {Email: "31851233208@qq.com"},
		2: {Username: "zhongyijun"},
	}
	repo.signInRows = []LeaderboardScoreRankRow{
		{UserID: 1, Points: 320, Days: 6},
		{UserID: 2, Points: 180, Days: 4},
	}
	repo.mySignInRank = 9
	repo.mySignInPoints = 45
	repo.mySignInDays = 2
	repo.pointsRows = []LeaderboardScoreRankRow{
		{UserID: 2, Points: 980, Days: 20},
		{UserID: 1, Points: 760, Days: 18},
	}
	repo.myPointsRank = 6
	repo.myPoints = 300
	svc := NewLeaderboardService(repo)
	ctx := context.Background()

	weekBoard, err := svc.GetSignInLeaderboard(ctx, 1, false, "week")
	if err != nil {
		t.Fatalf("GetSignInLeaderboard week: %v", err)
	}
	if weekBoard.Period != "week" || len(weekBoard.Entries) != 2 {
		t.Fatalf("unexpected week board: %+v", weekBoard)
	}
	if weekBoard.Entries[0].Name != "318***@qq.***" || weekBoard.Entries[0].Points != 320 ||
		weekBoard.Entries[0].Days != 6 || !weekBoard.Entries[0].IsMe {
		t.Fatalf("unexpected week entry: %+v", weekBoard.Entries[0])
	}
	if weekBoard.MyRank != 9 || weekBoard.MyPoints != 45 || weekBoard.MyDays != 2 {
		t.Fatalf("unexpected week my stats: %+v", weekBoard)
	}

	monthBoard, err := svc.GetSignInLeaderboard(ctx, 1, false, "month")
	if err != nil {
		t.Fatalf("GetSignInLeaderboard month: %v", err)
	}
	if monthBoard.Period != "month" {
		t.Fatalf("month period = %q", monthBoard.Period)
	}

	defaultBoard, err := svc.GetSignInLeaderboard(ctx, 1, false, "unknown")
	if err != nil {
		t.Fatalf("GetSignInLeaderboard default: %v", err)
	}
	if defaultBoard.Period != "week" {
		t.Fatalf("unknown period should default to week, got %q", defaultBoard.Period)
	}

	pointsBoard, err := svc.GetPointsLeaderboard(ctx, 1, false)
	if err != nil {
		t.Fatalf("GetPointsLeaderboard: %v", err)
	}
	if len(pointsBoard.Entries) != 2 || pointsBoard.Entries[0].Name != "zho***" ||
		pointsBoard.Entries[0].Points != 980 || pointsBoard.Entries[0].Days != 20 {
		t.Fatalf("unexpected points entries: %+v", pointsBoard.Entries)
	}
	if pointsBoard.Entries[1].Name != "318***@qq.***" || !pointsBoard.Entries[1].IsMe {
		t.Fatalf("unexpected points second entry: %+v", pointsBoard.Entries[1])
	}
	if pointsBoard.MyRank != 6 || pointsBoard.MyPoints != 300 {
		t.Fatalf("unexpected points my stats: %+v", pointsBoard)
	}
}

func TestLeaderboardScoreBoardsRequireAccess(t *testing.T) {
	repo := newStubLeaderboardRepo()
	svc := NewLeaderboardService(repo)
	ctx := context.Background()

	if _, err := svc.GetSignInLeaderboard(ctx, 10, false, "week"); !errors.Is(err, ErrLeaderboardAccessDenied) {
		t.Fatalf("sign-in err = %v, want ErrLeaderboardAccessDenied", err)
	}
	if _, err := svc.GetPointsLeaderboard(ctx, 10, false); !errors.Is(err, ErrLeaderboardAccessDenied) {
		t.Fatalf("points err = %v, want ErrLeaderboardAccessDenied", err)
	}
	if _, err := svc.GetPointsLeaderboard(ctx, 10, true); err != nil {
		t.Fatalf("admin should access points board: %v", err)
	}
}

func TestLeaderboardRuleSettings(t *testing.T) {
	repo := newStubLeaderboardRepo()
	repo.accessSettings.DefaultAllowed = true
	repo.identities = map[int64]LeaderboardUserIdentity{
		1: {Email: "31851233208@qq.com"},
		2: {Username: "zhongyijun"},
	}
	repo.rankRows = []LeaderboardRechargeRankRow{
		{UserID: 1, TotalRecharged: 100},
		{UserID: 2, TotalRecharged: 50},
	}
	svc := NewLeaderboardService(repo)
	ctx := context.Background()

	initial, err := svc.GetRuleSettings(ctx)
	if err != nil {
		t.Fatalf("GetRuleSettings: %v", err)
	}
	if initial.MaskPrefixLength != 3 {
		t.Fatalf("default mask prefix = %d, want 3", initial.MaskPrefixLength)
	}
	if _, err := svc.UpdateRuleSettings(ctx, 0, 9); !errors.Is(err, ErrLeaderboardInvalidMaskPrefix) {
		t.Fatalf("update prefix 0 err = %v, want ErrLeaderboardInvalidMaskPrefix", err)
	}
	if _, err := svc.UpdateRuleSettings(ctx, 11, 9); !errors.Is(err, ErrLeaderboardInvalidMaskPrefix) {
		t.Fatalf("update prefix 11 err = %v, want ErrLeaderboardInvalidMaskPrefix", err)
	}

	updated, err := svc.UpdateRuleSettings(ctx, 2, 9)
	if err != nil {
		t.Fatalf("UpdateRuleSettings: %v", err)
	}
	if updated.MaskPrefixLength != 2 || repo.savedMaskPrefix != 2 || repo.ruleUpdatedBy != 9 || repo.ruleSaveCalls != 1 {
		t.Fatalf("unexpected updated rule settings: view=%+v saved=%d updatedBy=%d calls=%d",
			updated, repo.savedMaskPrefix, repo.ruleUpdatedBy, repo.ruleSaveCalls)
	}

	board, err := svc.GetRechargeLeaderboard(ctx, 1, false)
	if err != nil {
		t.Fatalf("GetRechargeLeaderboard: %v", err)
	}
	if board.Entries[0].Name != "31***@qq***" || board.Entries[1].Name != "zh***" {
		t.Fatalf("unexpected prefix-2 masked names: %+v", board.Entries)
	}
}

func TestLeaderboardRechargeMasksUserAndShowsTotal(t *testing.T) {
	repo := newStubLeaderboardRepo()
	repo.accessSettings.DefaultAllowed = true
	repo.identities = map[int64]LeaderboardUserIdentity{
		1: {Email: "31851233208@qq.com"},
		2: {Username: "zhongyijun"},
		3: {},
	}
	repo.rankRows = []LeaderboardRechargeRankRow{
		{UserID: 1, TotalRecharged: 1288.5},
		{UserID: 2, TotalRecharged: 666},
		{UserID: 3, TotalRecharged: 100},
	}
	repo.myRank = 5
	repo.myTotal = 88.8
	svc := NewLeaderboardService(repo)

	board, err := svc.GetRechargeLeaderboard(context.Background(), 1, false)
	if err != nil {
		t.Fatalf("GetRechargeLeaderboard: %v", err)
	}
	if len(board.Entries) != 3 {
		t.Fatalf("entries = %d, want 3", len(board.Entries))
	}
	if board.Entries[0].Rank != 1 || board.Entries[0].Name != "318***@qq.***" ||
		board.Entries[0].TotalRecharged != 1288.5 || !board.Entries[0].IsMe {
		t.Fatalf("unexpected first entry: %+v", board.Entries[0])
	}
	if board.Entries[1].Name != "zho***" || board.Entries[1].TotalRecharged != 666 {
		t.Fatalf("unexpected username masked entry: %+v", board.Entries[1])
	}
	if board.Entries[2].Name != "用户***" || board.Entries[2].TotalRecharged != 100 || board.Entries[2].Rank != 3 {
		t.Fatalf("unexpected fallback entry: %+v", board.Entries[2])
	}
	if board.MyRank != 5 || board.MyTotalRecharged != 88.8 {
		t.Fatalf("unexpected my rank/total: rank=%d total=%v", board.MyRank, board.MyTotalRecharged)
	}
}

func TestLeaderboardRechargeHonorsStackedVisibilityRules(t *testing.T) {
	repo := newStubLeaderboardRepo()
	svc := NewLeaderboardService(repo)
	ctx := context.Background()

	// 默认关闭且无名单：普通用户不可见。
	if allowed, err := svc.CanAccess(ctx, 10, false); err != nil || allowed {
		t.Fatalf("default deny should deny normal user: allowed=%v err=%v", allowed, err)
	}

	// 全局默认开关开启：普通用户可见。
	repo.accessSettings = LeaderboardAccessSettings{DefaultAllowed: true}
	if allowed, err := svc.CanAccess(ctx, 11, false); err != nil || !allowed {
		t.Fatalf("default allow should allow normal user: allowed=%v err=%v", allowed, err)
	}

	// 默认关闭 + 允许名单：名单内可见，名单外不可见。
	repo.accessSettings = LeaderboardAccessSettings{
		DefaultAllowed: false,
		AllowUserIDs:   []int64{10},
	}
	if allowed, err := svc.CanAccess(ctx, 10, false); err != nil || !allowed {
		t.Fatalf("allowlist should allow listed user: allowed=%v err=%v", allowed, err)
	}
	if allowed, err := svc.CanAccess(ctx, 11, false); err != nil || allowed {
		t.Fatalf("allowlist should deny unlisted user: allowed=%v err=%v", allowed, err)
	}

	// 默认开启 + 禁止名单：名单内不可见，名单外可见。
	repo.accessSettings = LeaderboardAccessSettings{
		DefaultAllowed: true,
		DenyUserIDs:    []int64{10},
	}
	if allowed, err := svc.CanAccess(ctx, 10, false); err != nil || allowed {
		t.Fatalf("denylist should deny blocked user: allowed=%v err=%v", allowed, err)
	}
	if allowed, err := svc.CanAccess(ctx, 11, false); err != nil || !allowed {
		t.Fatalf("denylist should allow others: allowed=%v err=%v", allowed, err)
	}

	// 双方名单同时存在：禁止优先于允许，管理员始终可见。
	repo.accessSettings = LeaderboardAccessSettings{
		DefaultAllowed: true,
		AllowUserIDs:   []int64{10, 12},
		DenyUserIDs:    []int64{10, 11},
	}
	if allowed, err := svc.CanAccess(ctx, 10, false); err != nil || allowed {
		t.Fatalf("denylist should override allowlist: allowed=%v err=%v", allowed, err)
	}
	if allowed, err := svc.CanAccess(ctx, 12, false); err != nil || !allowed {
		t.Fatalf("allowlist should allow user outside denylist: allowed=%v err=%v", allowed, err)
	}
	if allowed, err := svc.CanAccess(ctx, 10, true); err != nil || !allowed {
		t.Fatalf("admin should always be allowed: allowed=%v err=%v", allowed, err)
	}
}

func TestLeaderboardRechargeDeniedWhenNotAllowed(t *testing.T) {
	repo := newStubLeaderboardRepo()
	svc := NewLeaderboardService(repo)

	_, err := svc.GetRechargeLeaderboard(context.Background(), 10, false)
	if !errors.Is(err, ErrLeaderboardAccessDenied) {
		t.Fatalf("err = %v, want ErrLeaderboardAccessDenied", err)
	}
}

func TestLeaderboardUpdateAccessSettingsNormalizesAndValidates(t *testing.T) {
	repo := newStubLeaderboardRepo()
	svc := NewLeaderboardService(repo)
	ctx := context.Background()

	view, err := svc.UpdateAccessSettings(ctx, true, []int64{3, 1, 3, 2}, []int64{5, 5, 6}, 99)
	if err != nil {
		t.Fatalf("UpdateAccessSettings: %v", err)
	}
	if !view.DefaultAllowed {
		t.Fatalf("defaultAllowed = %v, want true", view.DefaultAllowed)
	}
	if len(view.AllowUserIDs) != 3 || view.AllowUserIDs[0] != 3 || view.AllowUserIDs[1] != 1 || view.AllowUserIDs[2] != 2 {
		t.Fatalf("allow user ids not deduped/preserved: %+v", view.AllowUserIDs)
	}
	if len(view.DenyUserIDs) != 2 || view.DenyUserIDs[0] != 5 || view.DenyUserIDs[1] != 6 {
		t.Fatalf("deny user ids not deduped/preserved: %+v", view.DenyUserIDs)
	}
	if repo.savedBy != 99 {
		t.Fatalf("updatedBy = %d, want 99", repo.savedBy)
	}

	view, err = svc.UpdateAccessSettings(ctx, false, nil, nil, 99)
	if err != nil {
		t.Fatalf("UpdateAccessSettings empty: %v", err)
	}
	if view.DefaultAllowed || len(view.AllowUserIDs) != 0 || len(view.DenyUserIDs) != 0 {
		t.Fatalf("empty update should reset config: %+v", view)
	}

	if _, err := svc.UpdateAccessSettings(ctx, true, []int64{0}, nil, 99); !errors.Is(err, ErrLeaderboardInvalidAccessUserID) {
		t.Fatalf("err = %v, want ErrLeaderboardInvalidAccessUserID", err)
	}
	if _, err := svc.UpdateAccessSettings(ctx, true, nil, []int64{-1}, 99); !errors.Is(err, ErrLeaderboardInvalidAccessUserID) {
		t.Fatalf("err = %v, want ErrLeaderboardInvalidAccessUserID", err)
	}
	if repo.saveCalls != 2 {
		t.Fatalf("saveCalls = %d, want 2", repo.saveCalls)
	}
}
