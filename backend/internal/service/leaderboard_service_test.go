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
	identities        map[int64]LeaderboardUserIdentity
	accessSettings    LeaderboardAccessSettings
	savedDefaultAllow bool
	savedAllowUserIDs []int64
	savedDenyUserIDs  []int64
	savedBy           int64
	saveCalls         int
}

func newStubLeaderboardRepo() *stubLeaderboardRepo {
	return &stubLeaderboardRepo{
		identities: make(map[int64]LeaderboardUserIdentity),
		accessSettings: LeaderboardAccessSettings{
			DefaultAllowed: false,
			AllowUserIDs:   []int64{},
			DenyUserIDs:    []int64{},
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

func (r *stubLeaderboardRepo) ListUserIdentities(_ context.Context, _ []int64) (map[int64]LeaderboardUserIdentity, error) {
	return r.identities, nil
}

func (r *stubLeaderboardRepo) GetAccessSettings(_ context.Context) (LeaderboardAccessSettings, error) {
	return r.accessSettings, nil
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
	if board.Entries[0].Rank != 1 || board.Entries[0].Name != "3***@q***" ||
		board.Entries[0].TotalRecharged != 1288.5 || !board.Entries[0].IsMe {
		t.Fatalf("unexpected first entry: %+v", board.Entries[0])
	}
	if board.Entries[1].Name != "z***" || board.Entries[1].TotalRecharged != 666 {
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
