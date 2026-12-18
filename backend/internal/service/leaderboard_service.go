package service

import (
	"context"
	"errors"
	"strings"
	"time"
)

const (
	maxLeaderboardAccessUsers = 1000
	leaderboardRechargeLimit  = 20
	maskLeaderboardFallback   = "用户***"
)

var (
	// ErrLeaderboardAccessDenied 当前用户无权访问排行榜。
	ErrLeaderboardAccessDenied = errors.New("leaderboard access denied")
	// ErrLeaderboardInvalidAccessUserID 排行榜可见性名单包含无效用户 ID。
	ErrLeaderboardInvalidAccessUserID = errors.New("排行榜可见性名单包含无效用户 ID")
	// ErrLeaderboardTooManyAccessUsers 排行榜可见性名单超出上限。
	ErrLeaderboardTooManyAccessUsers = errors.New("排行榜可见性名单最多允许 1000 个用户")
)

// LeaderboardUserIdentity 是充值总榜展示用的脱敏来源。
type LeaderboardUserIdentity struct {
	Email    string
	Username string
}

// LeaderboardRechargeRankRow 是充值总榜聚合结果。
type LeaderboardRechargeRankRow struct {
	UserID         int64
	TotalRecharged float64
}

// LeaderboardRechargeRankEntry 是充值总榜中的一行。
type LeaderboardRechargeRankEntry struct {
	Rank           int     `json:"rank"`
	UserID         int64   `json:"user_id"`
	Name           string  `json:"name"`
	TotalRecharged float64 `json:"total_recharged"`
	IsMe           bool    `json:"is_me"`
}

// LeaderboardRechargeLeaderboard 是充值总榜响应。
type LeaderboardRechargeLeaderboard struct {
	Entries          []LeaderboardRechargeRankEntry `json:"entries"`
	MyRank           int                            `json:"my_rank"`
	MyTotalRecharged float64                        `json:"my_total_recharged"`
}

// LeaderboardAccessSettings 是排行榜可见性配置的持久化模型。
// 访问规则按管理员 > 禁止名单 > 允许名单 > 全局默认开关的优先级叠加。
type LeaderboardAccessSettings struct {
	DefaultAllowed bool
	AllowUserIDs   []int64
	DenyUserIDs    []int64
	UpdatedAt      time.Time
	UpdatedBy      *int64
}

// LeaderboardAccessSettingsView 是管理端读取/保存配置的响应体。
type LeaderboardAccessSettingsView struct {
	DefaultAllowed bool    `json:"default_allowed"`
	AllowUserIDs   []int64 `json:"allow_user_ids"`
	DenyUserIDs    []int64 `json:"deny_user_ids"`
	UpdatedAt      string  `json:"updated_at,omitempty"`
	UpdatedBy      *int64  `json:"updated_by,omitempty"`
}

// LeaderboardAccessStatus 是当前用户访问检查响应。
type LeaderboardAccessStatus struct {
	Allowed bool `json:"allowed"`
}

// LeaderboardRepository 抽象充值总榜查询与排行榜可见性配置持久化。
type LeaderboardRepository interface {
	RechargeRank(ctx context.Context, limit int) ([]LeaderboardRechargeRankRow, error)
	RechargeRankAndTotal(ctx context.Context, userID int64) (rank int, total float64, err error)
	ListUserIdentities(ctx context.Context, userIDs []int64) (map[int64]LeaderboardUserIdentity, error)
	GetAccessSettings(ctx context.Context) (LeaderboardAccessSettings, error)
	SaveAccessSettings(ctx context.Context, defaultAllowed bool, allowUserIDs, denyUserIDs []int64, updatedBy int64) error
}

// LeaderboardService 处理充值总榜与排行榜页面可见性逻辑。
type LeaderboardService struct {
	repo LeaderboardRepository
}

// NewLeaderboardService 创建排行榜服务。
func NewLeaderboardService(repo LeaderboardRepository) *LeaderboardService {
	return &LeaderboardService{repo: repo}
}

// CanAccess 判断指定用户能否访问排行榜页面。管理员始终可见。
func (s *LeaderboardService) CanAccess(ctx context.Context, userID int64, isAdmin bool) (bool, error) {
	if isAdmin {
		return true, nil
	}
	settings, err := s.repo.GetAccessSettings(ctx)
	if err != nil {
		return false, err
	}
	return leaderboardSettingsAllows(settings, userID), nil
}

// GetRechargeLeaderboard 返回充值总榜（含管理员手动调增额度）和当前用户排名。
func (s *LeaderboardService) GetRechargeLeaderboard(ctx context.Context, userID int64, isAdmin bool) (*LeaderboardRechargeLeaderboard, error) {
	allowed, err := s.CanAccess(ctx, userID, isAdmin)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrLeaderboardAccessDenied
	}

	rows, err := s.repo.RechargeRank(ctx, leaderboardRechargeLimit)
	if err != nil {
		return nil, err
	}
	userIDs := make([]int64, 0, len(rows)+1)
	for _, row := range rows {
		userIDs = append(userIDs, row.UserID)
	}
	userIDs = append(userIDs, userID)

	identities, err := s.repo.ListUserIdentities(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	entries := make([]LeaderboardRechargeRankEntry, 0, len(rows))
	for index, row := range rows {
		entries = append(entries, LeaderboardRechargeRankEntry{
			Rank:           index + 1,
			UserID:         row.UserID,
			Name:           maskLeaderboardUserName(identities[row.UserID]),
			TotalRecharged: row.TotalRecharged,
			IsMe:           row.UserID == userID,
		})
	}

	myRank, myTotal, err := s.repo.RechargeRankAndTotal(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &LeaderboardRechargeLeaderboard{
		Entries:          entries,
		MyRank:           myRank,
		MyTotalRecharged: myTotal,
	}, nil
}

// GetAccessSettings 读取排行榜可见性配置（管理端）。
func (s *LeaderboardService) GetAccessSettings(ctx context.Context) (*LeaderboardAccessSettingsView, error) {
	settings, err := s.repo.GetAccessSettings(ctx)
	if err != nil {
		return nil, err
	}
	return leaderboardAccessSettingsView(settings), nil
}

// UpdateAccessSettings 保存排行榜可见性配置（管理端）。
func (s *LeaderboardService) UpdateAccessSettings(ctx context.Context, defaultAllowed bool, allowUserIDs, denyUserIDs []int64, updatedBy int64) (*LeaderboardAccessSettingsView, error) {
	normalizedAllowIDs, err := normalizeLeaderboardAccessUserIDs(allowUserIDs)
	if err != nil {
		return nil, err
	}
	normalizedDenyIDs, err := normalizeLeaderboardAccessUserIDs(denyUserIDs)
	if err != nil {
		return nil, err
	}

	if err := s.repo.SaveAccessSettings(ctx, defaultAllowed, normalizedAllowIDs, normalizedDenyIDs, updatedBy); err != nil {
		return nil, err
	}
	settings, err := s.repo.GetAccessSettings(ctx)
	if err != nil {
		return nil, err
	}
	return leaderboardAccessSettingsView(settings), nil
}

func normalizeLeaderboardAccessUserIDs(userIDs []int64) ([]int64, error) {
	normalized := make([]int64, 0, len(userIDs))
	seen := make(map[int64]struct{}, len(userIDs))
	for _, id := range userIDs {
		if id <= 0 {
			return nil, ErrLeaderboardInvalidAccessUserID
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		normalized = append(normalized, id)
		if len(normalized) > maxLeaderboardAccessUsers {
			return nil, ErrLeaderboardTooManyAccessUsers
		}
	}
	return normalized, nil
}

func leaderboardAccessSettingsView(settings LeaderboardAccessSettings) *LeaderboardAccessSettingsView {
	allowUserIDs := settings.AllowUserIDs
	if allowUserIDs == nil {
		allowUserIDs = []int64{}
	}
	denyUserIDs := settings.DenyUserIDs
	if denyUserIDs == nil {
		denyUserIDs = []int64{}
	}
	view := &LeaderboardAccessSettingsView{
		DefaultAllowed: settings.DefaultAllowed,
		AllowUserIDs:   allowUserIDs,
		DenyUserIDs:    denyUserIDs,
		UpdatedBy:      settings.UpdatedBy,
	}
	if !settings.UpdatedAt.IsZero() {
		view.UpdatedAt = settings.UpdatedAt.UTC().Format(time.RFC3339)
	}
	return view
}

func leaderboardSettingsAllows(settings LeaderboardAccessSettings, userID int64) bool {
	if containsLeaderboardUser(settings.DenyUserIDs, userID) {
		return false
	}
	if containsLeaderboardUser(settings.AllowUserIDs, userID) {
		return true
	}
	return settings.DefaultAllowed
}

func containsLeaderboardUser(userIDs []int64, userID int64) bool {
	for _, id := range userIDs {
		if id == userID {
			return true
		}
	}
	return false
}

// maskLeaderboardUserName 生成榜单展示名：优先脱敏邮箱，其次脱敏用户名。
func maskLeaderboardUserName(identity LeaderboardUserIdentity) string {
	if masked := maskLeaderboardEmail(identity.Email); masked != "" {
		return masked
	}
	if masked := maskLeaderboardIdentifier(identity.Username); masked != "" {
		return masked
	}
	return maskLeaderboardFallback
}

func maskLeaderboardSegment(raw string) string {
	runes := []rune(strings.TrimSpace(raw))
	if len(runes) == 0 {
		return ""
	}
	if len(runes) == 1 {
		return "*"
	}
	return string(runes[:1]) + "***"
}

func maskLeaderboardEmail(raw string) string {
	email := strings.TrimSpace(raw)
	if email == "" {
		return ""
	}
	at := strings.IndexByte(email, '@')
	if at <= 0 {
		return maskLeaderboardIdentifier(email)
	}
	local := maskLeaderboardSegment(email[:at])
	domain := maskLeaderboardSegment(email[at+1:])
	if domain == "" {
		return local
	}
	return local + "@" + domain
}

func maskLeaderboardIdentifier(raw string) string {
	name := strings.TrimSpace(raw)
	if name == "" {
		return ""
	}
	return maskLeaderboardSegment(name)
}
