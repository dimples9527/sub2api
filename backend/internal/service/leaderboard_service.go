package service

import (
	"context"
	"errors"
	"strings"
	"time"
)

const (
	maxLeaderboardAccessUsers    = 1000
	leaderboardTopLimit          = 20
	maskLeaderboardFallback      = "用户***"
	leaderboardDefaultMaskPrefix = 3
	leaderboardMinMaskPrefix     = 1
	leaderboardMaxMaskPrefix     = 10
)

var (
	// ErrLeaderboardAccessDenied 当前用户无权访问排行榜。
	ErrLeaderboardAccessDenied = errors.New("leaderboard access denied")
	// ErrLeaderboardInvalidAccessUserID 排行榜可见性名单包含无效用户 ID。
	ErrLeaderboardInvalidAccessUserID = errors.New("排行榜可见性名单包含无效用户 ID")
	// ErrLeaderboardTooManyAccessUsers 排行榜可见性名单超出上限。
	ErrLeaderboardTooManyAccessUsers = errors.New("排行榜可见性名单最多允许 1000 个用户")
	// ErrLeaderboardInvalidMaskPrefix 排行榜脱敏保留字符数超出允许范围。
	ErrLeaderboardInvalidMaskPrefix = errors.New("排行榜脱敏保留字符数需在 1 到 10 之间")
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

// LeaderboardScoreRankRow 是签到周期榜/积分榜聚合结果。
type LeaderboardScoreRankRow struct {
	UserID int64
	Points int64
	Days   int
}

// LeaderboardScoreEntry 是签到周期榜/积分榜中的一行。
type LeaderboardScoreEntry struct {
	Rank   int    `json:"rank"`
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Points int64  `json:"points"`
	Days   int    `json:"days"`
	IsMe   bool   `json:"is_me"`
}

// LeaderboardSignInBoard 是周榜/月榜响应（按周期内签到积分排序）。
type LeaderboardSignInBoard struct {
	Period   string                  `json:"period"`
	Entries  []LeaderboardScoreEntry `json:"entries"`
	MyRank   int                     `json:"my_rank"`
	MyPoints int64                   `json:"my_points"`
	MyDays   int                     `json:"my_days"`
}

// LeaderboardPointsBoard 是积分榜响应（按累计获得积分排序）。
type LeaderboardPointsBoard struct {
	Entries  []LeaderboardScoreEntry `json:"entries"`
	MyRank   int                     `json:"my_rank"`
	MyPoints int64                   `json:"my_points"`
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

// LeaderboardRuleSettings 是排行榜展示规则的持久化模型。
type LeaderboardRuleSettings struct {
	MaskPrefixLength int
	UpdatedAt        time.Time
	UpdatedBy        *int64
}

// LeaderboardRuleSettingsView 是管理端读取/保存展示规则配置的响应体。
type LeaderboardRuleSettingsView struct {
	MaskPrefixLength int    `json:"mask_prefix_length"`
	UpdatedAt        string `json:"updated_at,omitempty"`
	UpdatedBy        *int64 `json:"updated_by,omitempty"`
}

// LeaderboardRepository 抽象排行榜查询与排行榜可见性配置持久化。
type LeaderboardRepository interface {
	RechargeRank(ctx context.Context, limit int) ([]LeaderboardRechargeRankRow, error)
	RechargeRankAndTotal(ctx context.Context, userID int64) (rank int, total float64, err error)
	SignInRank(ctx context.Context, period string, limit int) ([]LeaderboardScoreRankRow, error)
	SignInRankOfUser(ctx context.Context, userID int64, period string) (rank int, points int64, days int, err error)
	PointsRank(ctx context.Context, limit int) ([]LeaderboardScoreRankRow, error)
	PointsRankOfUser(ctx context.Context, userID int64) (rank int, points int64, err error)
	ListUserIdentities(ctx context.Context, userIDs []int64) (map[int64]LeaderboardUserIdentity, error)
	GetAccessSettings(ctx context.Context) (LeaderboardAccessSettings, error)
	SaveAccessSettings(ctx context.Context, defaultAllowed bool, allowUserIDs, denyUserIDs []int64, updatedBy int64) error
	GetRuleSettings(ctx context.Context) (LeaderboardRuleSettings, error)
	SaveRuleSettings(ctx context.Context, maskPrefixLength int, updatedBy int64) error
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
	if err := s.requireAccess(ctx, userID, isAdmin); err != nil {
		return nil, err
	}
	prefixLength, err := s.maskPrefixLength(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := s.repo.RechargeRank(ctx, leaderboardTopLimit)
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
			Name:           maskLeaderboardUserName(identities[row.UserID], prefixLength),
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

// GetSignInLeaderboard 返回周榜或月榜（按周期内签到积分排序）。
func (s *LeaderboardService) GetSignInLeaderboard(ctx context.Context, userID int64, isAdmin bool, period string) (*LeaderboardSignInBoard, error) {
	if period != "month" {
		period = "week"
	}
	if err := s.requireAccess(ctx, userID, isAdmin); err != nil {
		return nil, err
	}
	prefixLength, err := s.maskPrefixLength(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := s.repo.SignInRank(ctx, period, leaderboardTopLimit)
	if err != nil {
		return nil, err
	}
	entries, err := s.buildScoreEntries(ctx, rows, userID, prefixLength)
	if err != nil {
		return nil, err
	}

	myRank, myPoints, myDays, err := s.repo.SignInRankOfUser(ctx, userID, period)
	if err != nil {
		return nil, err
	}

	return &LeaderboardSignInBoard{
		Period:   period,
		Entries:  entries,
		MyRank:   myRank,
		MyPoints: myPoints,
		MyDays:   myDays,
	}, nil
}

// GetPointsLeaderboard 返回积分榜（按积分流水累计获得积分排序）。
func (s *LeaderboardService) GetPointsLeaderboard(ctx context.Context, userID int64, isAdmin bool) (*LeaderboardPointsBoard, error) {
	if err := s.requireAccess(ctx, userID, isAdmin); err != nil {
		return nil, err
	}
	prefixLength, err := s.maskPrefixLength(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := s.repo.PointsRank(ctx, leaderboardTopLimit)
	if err != nil {
		return nil, err
	}
	entries, err := s.buildScoreEntries(ctx, rows, userID, prefixLength)
	if err != nil {
		return nil, err
	}

	myRank, myPoints, err := s.repo.PointsRankOfUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &LeaderboardPointsBoard{
		Entries:  entries,
		MyRank:   myRank,
		MyPoints: myPoints,
	}, nil
}

func (s *LeaderboardService) requireAccess(ctx context.Context, userID int64, isAdmin bool) error {
	allowed, err := s.CanAccess(ctx, userID, isAdmin)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrLeaderboardAccessDenied
	}
	return nil
}

func (s *LeaderboardService) buildScoreEntries(ctx context.Context, rows []LeaderboardScoreRankRow, userID int64, prefixLength int) ([]LeaderboardScoreEntry, error) {
	userIDs := make([]int64, 0, len(rows)+1)
	for _, row := range rows {
		userIDs = append(userIDs, row.UserID)
	}
	userIDs = append(userIDs, userID)

	identities, err := s.repo.ListUserIdentities(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	entries := make([]LeaderboardScoreEntry, 0, len(rows))
	for index, row := range rows {
		entries = append(entries, LeaderboardScoreEntry{
			Rank:   index + 1,
			UserID: row.UserID,
			Name:   maskLeaderboardUserName(identities[row.UserID], prefixLength),
			Points: row.Points,
			Days:   row.Days,
			IsMe:   row.UserID == userID,
		})
	}
	return entries, nil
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

func (s *LeaderboardService) maskPrefixLength(ctx context.Context) (int, error) {
	settings, err := s.repo.GetRuleSettings(ctx)
	if err != nil {
		return 0, err
	}
	return normalizeLeaderboardMaskPrefix(settings.MaskPrefixLength), nil
}

// GetRuleSettings 读取排行榜脱敏规则配置（管理端）。
func (s *LeaderboardService) GetRuleSettings(ctx context.Context) (*LeaderboardRuleSettingsView, error) {
	settings, err := s.repo.GetRuleSettings(ctx)
	if err != nil {
		return nil, err
	}
	return leaderboardRuleSettingsView(settings), nil
}

// UpdateRuleSettings 保存排行榜脱敏规则配置（管理端）。
func (s *LeaderboardService) UpdateRuleSettings(ctx context.Context, maskPrefixLength int, updatedBy int64) (*LeaderboardRuleSettingsView, error) {
	if maskPrefixLength < leaderboardMinMaskPrefix || maskPrefixLength > leaderboardMaxMaskPrefix {
		return nil, ErrLeaderboardInvalidMaskPrefix
	}
	if err := s.repo.SaveRuleSettings(ctx, maskPrefixLength, updatedBy); err != nil {
		return nil, err
	}
	settings, err := s.repo.GetRuleSettings(ctx)
	if err != nil {
		return nil, err
	}
	return leaderboardRuleSettingsView(settings), nil
}

func normalizeLeaderboardMaskPrefix(value int) int {
	if value < leaderboardMinMaskPrefix || value > leaderboardMaxMaskPrefix {
		return leaderboardDefaultMaskPrefix
	}
	return value
}

func leaderboardRuleSettingsView(settings LeaderboardRuleSettings) *LeaderboardRuleSettingsView {
	view := &LeaderboardRuleSettingsView{
		MaskPrefixLength: normalizeLeaderboardMaskPrefix(settings.MaskPrefixLength),
		UpdatedBy:        settings.UpdatedBy,
	}
	if !settings.UpdatedAt.IsZero() {
		view.UpdatedAt = settings.UpdatedAt.UTC().Format(time.RFC3339)
	}
	return view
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
func maskLeaderboardUserName(identity LeaderboardUserIdentity, prefixLength int) string {
	prefixLength = normalizeLeaderboardMaskPrefix(prefixLength)
	if masked := maskLeaderboardEmail(identity.Email, prefixLength); masked != "" {
		return masked
	}
	if masked := maskLeaderboardIdentifier(identity.Username, prefixLength); masked != "" {
		return masked
	}
	return maskLeaderboardFallback
}

func maskLeaderboardSegment(raw string, prefixLength int) string {
	runes := []rune(strings.TrimSpace(raw))
	if len(runes) == 0 {
		return ""
	}
	if len(runes) == 1 {
		return "*"
	}
	keep := normalizeLeaderboardMaskPrefix(prefixLength)
	if keep >= len(runes) {
		keep = len(runes) - 1
	}
	return string(runes[:keep]) + "***"
}

func maskLeaderboardEmail(raw string, prefixLength int) string {
	email := strings.TrimSpace(raw)
	if email == "" {
		return ""
	}
	at := strings.IndexByte(email, '@')
	if at <= 0 {
		return maskLeaderboardIdentifier(email, prefixLength)
	}
	local := maskLeaderboardSegment(email[:at], prefixLength)
	domain := maskLeaderboardSegment(email[at+1:], prefixLength)
	if domain == "" {
		return local
	}
	return local + "@" + domain
}

func maskLeaderboardIdentifier(raw string, prefixLength int) string {
	name := strings.TrimSpace(raw)
	if name == "" {
		return ""
	}
	return maskLeaderboardSegment(name, prefixLength)
}
