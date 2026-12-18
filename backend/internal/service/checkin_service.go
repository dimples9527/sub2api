package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrAlreadyCheckedIn 表示用户今天已经签到，唯一索引会在并发下兜底。
var ErrAlreadyCheckedIn = errors.New("already checked in today")

// 补签相关错误。
var (
	ErrMakeupAlreadyChecked = errors.New("该日期已签到，无需补签")
	ErrMakeupLimitReached   = errors.New("本月补签次数已用完")
	ErrMakeupOutOfRange     = errors.New("只能补签最近几天内的日期")
	ErrMakeupTierDay        = errors.New("该日期为签到档位日，不可补签")
)

// MakeupResult 是补签成功后的结果。
type MakeupResult struct {
	Date          string
	PointsCost    int64
	PointsBalance int64
	MakeupsUsed   int
}

// CheckInMilestone 是签到进度条上的一个档位（固定积分），文案由后台配置。
type CheckInMilestone struct {
	Day     int    `json:"day"`
	Points  int64  `json:"points"`
	LabelZh string `json:"label_zh"`
	LabelEn string `json:"label_en"`
}

// CheckInRecord 是用户的一条签到记录。Reward 为旧余额奖励（历史记录），PointsAwarded 为新积分奖励。
type CheckInRecord struct {
	UserID        int64
	Date          string
	Reward        float64
	PointsAwarded int64
	IsMakeup      bool
}

// CheckInUserIdentity 是榜单展示用的用户脱敏来源（邮箱 / 用户名，均可能为空）。
type CheckInUserIdentity struct {
	Email    string
	Username string
}

// CheckInRepository 抽象签到数据与积分发放/兑换的持久化操作。
type CheckInRepository interface {
	ListRecords(ctx context.Context, userID int64) ([]CheckInRecord, error)
	ListRecentDatesByUsers(ctx context.Context, userIDs []int64, fromDate string) (map[int64][]string, error)
	// CheckInWithPoints 在同一事务内写入签到记录、增加积分账户并写积分流水；重复签到返回 (false, nil)。
	CheckInWithPoints(ctx context.Context, userID int64, date string, points int64) (bool, error)
	// GetPointsBalance 返回积分账户余额；不存在账户返回 0。
	GetPointsBalance(ctx context.Context, userID int64) (int64, error)
	// RedeemPoints 在同一事务内扣减积分、把兑换金额加到 users.balance 并写兑换流水。
	RedeemPoints(ctx context.Context, userID int64, points int64, pointsPerUnit int64, ref string) (pointsBalance int64, amountAdded float64, balance float64, err error)
	// MakeupCheckIn 在事务内补签：扣积分、写签到记录（is_makeup）、写补签记录与流水。
	// 已签到/本月次数用尽/积分不足时返回对应错误；成功返回补签后状态所需数据。
	MakeupCheckIn(ctx context.Context, userID int64, date string, cost int64, perMonth int, tierDays map[string]bool) (MakeupResult, error)
	// CountMakeupsInMonth 返回用户某自然月（YYYY-MM）的补签次数。
	CountMakeupsInMonth(ctx context.Context, userID int64, month string) (int, error)
	// ApplyLuckyDraw 发放抽奖额外积分并写流水（ref 含日期防重）。extra 由服务层按档位类型算好，
	// bonusMultiplier 仅供管理端展示（固定积分档为 0）。
	ApplyLuckyDraw(ctx context.Context, userID int64, date string, extra int64, bonusMultiplier float64) (extraPoints int64, err error)
	// HasLuckyDraw 判断用户当日是否已抽过奖。
	HasLuckyDraw(ctx context.Context, userID int64, date string) (bool, error)
	// GrantFullMonthReward 在事务内发放满勤奖励（积分入账 + 流水），已发则返回 (false, nil)。
	GrantFullMonthReward(ctx context.Context, userID int64, month string, points int64) (bool, error)
	// ListCheckInDates 返回用户全部签到日期（YYYY-MM-DD），用于成就与热力图。
	ListCheckInDates(ctx context.Context, userID int64) ([]string, error)
	// ListPointsLedger 分页返回用户积分流水（按时间倒序），以及总数。
	ListPointsLedger(ctx context.Context, userID int64, offset, limit int) ([]CheckInPointsLedgerEntry, int64, error)
	// PointsLedgerSummary 返回积分账户的当前余额、累计获得与累计兑换积分。
	PointsLedgerSummary(ctx context.Context, userID int64) (balance, earned, redeemed int64, err error)
	ListUserIdentities(ctx context.Context, userIDs []int64) (map[int64]CheckInUserIdentity, error)
	Rank(ctx context.Context, period string, limit int) ([]CheckInRankRow, error)
	RankOfUser(ctx context.Context, userID int64, period string) (int, error)
}

// CheckInPointsLedgerEntry 是积分流水明细中的一条。
// Kind 为 checkin / lucky / full_month / makeup / redeem；Amount 为兑换到账金额（非兑换为 0）。
// BalanceBeforeAmount / BalanceAfterAmount 仅兑换流水有值，历史数据为 0（表示未记录快照）。
type CheckInPointsLedgerEntry struct {
	ID                  int64   `json:"id"`
	Delta               int64   `json:"delta"`
	BalanceAfter        int64   `json:"balance_after"`
	Kind                string  `json:"kind"`
	Ref                 string  `json:"ref"`
	Amount              float64 `json:"amount"`
	BalanceBeforeAmount float64 `json:"balance_before_amount"`
	BalanceAfterAmount  float64 `json:"balance_after_amount"`
	CreatedAt           string  `json:"created_at"`
}

// CheckInPointsLedger 是积分流水明细接口的返回体。
type CheckInPointsLedger struct {
	Items          []CheckInPointsLedgerEntry `json:"items"`
	Total          int64                      `json:"total"`
	Page           int                        `json:"page"`
	PageSize       int                        `json:"page_size"`
	PointsBalance  int64                      `json:"points_balance"`
	PointsEarned   int64                      `json:"points_earned"`
	PointsRedeemed int64                      `json:"points_redeemed"`
}

// CheckInRankRow 是榜单聚合结果。
type CheckInRankRow struct {
	UserID      int64
	Total       int
	Month       int
	TotalPoints int64
	MonthPoints int64
}

// CheckInStatus 是签到页面的当前状态（积分口径）。
type CheckInStatus struct {
	Today                 string             `json:"today"`
	CheckedToday          bool               `json:"checked_today"`
	Streak                int                `json:"streak"`
	TotalDays             int                `json:"total_days"`
	MonthDays             int                `json:"month_days"`
	PointsBalance         int64              `json:"points_balance"`
	PointsEarned          int64              `json:"points_earned"`
	MonthPoints           int64              `json:"month_points"`
	PointsAwarded         int64              `json:"points_awarded"`
	PointsByDate          map[string]int64   `json:"points_by_date"`
	DailyPointsMin        int64              `json:"daily_points_min"`
	DailyPointsMax        int64              `json:"daily_points_max"`
	ExchangePointsPerUnit int64              `json:"exchange_points_per_unit"`
	MinRedeemPoints       int64              `json:"min_redeem_points"`
	RedeemStepPoints      int64              `json:"redeem_step_points"`
	Records               []string           `json:"records"`
	Milestones            []CheckInMilestone `json:"milestones"`
	NextMilestone         *CheckInMilestone  `json:"next_milestone"`
	DaysToNext            int                `json:"days_to_next"`
}

// CheckInRankEntry 是榜单中的一行。
type CheckInRankEntry struct {
	Rank   int    `json:"rank"`
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Total  int    `json:"total"`
	Month  int    `json:"month"`
	Points int64  `json:"points"`
	Streak int    `json:"streak"`
	IsMe   bool   `json:"is_me"`
}

// CheckInLeaderboard 是榜单响应。
type CheckInLeaderboard struct {
	Period  string             `json:"period"`
	Entries []CheckInRankEntry `json:"entries"`
	MyRank  int                `json:"my_rank"`
}

// CheckInService 处理签到状态、积分发放、兑换与榜单逻辑。
type CheckInService struct {
	repo       CheckInRepository
	reportRepo CheckInReportRepository
	settings   SettingRepository
	audit      *AuditLogService
	rng        func(maxExclusive int64) (int64, error)
}

func NewCheckInService(
	repo CheckInRepository,
	reportRepo CheckInReportRepository,
	settings SettingRepository,
	audit *AuditLogService,
) *CheckInService {
	return &CheckInService{
		repo:       repo,
		reportRepo: reportRepo,
		settings:   settings,
		audit:      audit,
		rng:        secureRandomInt63n,
	}
}

var checkInLocation = time.FixedZone("Asia/Shanghai", 8*3600)

func checkInDateKey(t time.Time) string {
	return t.In(checkInLocation).Format("2006-01-02")
}

func streakFromDates(keys []string, now time.Time) int {
	set := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		set[key] = struct{}{}
	}
	local := now.In(checkInLocation)
	cursor := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, checkInLocation)
	if _, ok := set[checkInDateKey(cursor)]; !ok {
		cursor = cursor.AddDate(0, 0, -1)
	}
	streak := 0
	for {
		if _, ok := set[checkInDateKey(cursor)]; !ok {
			break
		}
		streak++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return streak
}

func nextCheckInMilestone(streak int, cfg *CheckInConfig) *CheckInMilestone {
	for _, tier := range cfg.Tiers {
		if tier.Day > streak {
			milestone := milestoneFromTier(tier)
			return &milestone
		}
	}
	return nil
}

// GetStatus 返回当前用户的签到状态（积分口径）。
func (s *CheckInService) GetStatus(ctx context.Context, userID int64) (*CheckInStatus, error) {
	records, err := s.repo.ListRecords(ctx, userID)
	if err != nil {
		return nil, err
	}

	cfg, err := s.GetCheckInConfig(ctx)
	if err != nil {
		return nil, err
	}
	pointsBalance, err := s.repo.GetPointsBalance(ctx, userID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	keys := make([]string, 0, len(records))
	pointsEarned := int64(0)
	monthPoints := int64(0)
	pointsByDate := make(map[string]int64, len(records))
	monthPrefix := now.In(checkInLocation).Format("2006-01")
	today := checkInDateKey(now)
	checkedToday := false
	monthDays := 0
	for _, record := range records {
		keys = append(keys, record.Date)
		pointsEarned += record.PointsAwarded
		if record.PointsAwarded > 0 {
			pointsByDate[record.Date] = record.PointsAwarded
		}
		if len(record.Date) >= 7 && record.Date[:7] == monthPrefix {
			monthDays++
			monthPoints += record.PointsAwarded
		}
		if record.Date == today {
			checkedToday = true
		}
	}

	streak := streakFromDates(keys, now)
	next := nextCheckInMilestone(streak, cfg)
	daysToNext := 0
	if next != nil {
		daysToNext = next.Day - streak
	}

	milestones := make([]CheckInMilestone, 0, len(cfg.Tiers))
	for _, tier := range cfg.Tiers {
		milestones = append(milestones, milestoneFromTier(tier))
	}

	return &CheckInStatus{
		Today:                 today,
		CheckedToday:          checkedToday,
		Streak:                streak,
		TotalDays:             len(records),
		MonthDays:             monthDays,
		PointsBalance:         pointsBalance,
		PointsEarned:          pointsEarned,
		MonthPoints:           monthPoints,
		PointsByDate:          pointsByDate,
		DailyPointsMin:        cfg.DailyPointsMin,
		DailyPointsMax:        cfg.DailyPointsMax,
		ExchangePointsPerUnit: cfg.Exchange.PointsPerUnit,
		MinRedeemPoints:       cfg.Exchange.MinRedeemPoints,
		RedeemStepPoints:      cfg.Exchange.StepPoints,
		Records:               keys,
		Milestones:            milestones,
		NextMilestone:         next,
		DaysToNext:            daysToNext,
	}, nil
}

// checkInAuditContext 描述一次签到的审计来源（网页 JWT 或 QQ 机器人）。
type checkInAuditContext struct {
	authMethod string
	path       string
	extra      map[string]any
}

// CheckIn 执行今日签到并发放积分奖励（网页端 JWT 来源）。
func (s *CheckInService) CheckIn(ctx context.Context, userID int64) (*CheckInStatus, error) {
	status, _, err := s.checkIn(ctx, userID, checkInAuditContext{
		authMethod: AuditAuthMethodJWT,
		path:       "/api/v1/check-in",
	})
	return status, err
}

// CheckInByBot 供 QQ 机器人触发的签到：复用同一事务/发积分/防重逻辑，
// 仅审计来源标记为 qq_bot，并附带 openid / group_openid。
func (s *CheckInService) CheckInByBot(ctx context.Context, userID int64, openID, groupOpenID string) (*CheckInStatus, int64, error) {
	return s.checkIn(ctx, userID, checkInAuditContext{
		authMethod: AuditAuthMethodQQBot,
		path:       "/api/v1/bot/qq-checkin",
		extra: map[string]any{
			"via":          "qq_bot",
			"openid":       openID,
			"group_openid": groupOpenID,
		},
	})
}

func (s *CheckInService) checkIn(ctx context.Context, userID int64, auditCtx checkInAuditContext) (*CheckInStatus, int64, error) {
	records, err := s.repo.ListRecords(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	cfg, err := s.GetCheckInConfig(ctx)
	if err != nil {
		return nil, 0, err
	}

	now := time.Now()
	keys := make([]string, 0, len(records))
	for _, record := range records {
		keys = append(keys, record.Date)
	}
	day := streakFromDates(keys, now) + 1
	date := checkInDateKey(now)
	points, err := checkInPointsForDay(day, cfg, s.rng)
	if err != nil {
		return nil, 0, err
	}
	inserted, err := s.repo.CheckInWithPoints(ctx, userID, date, points)
	if err != nil {
		return nil, 0, err
	}
	if !inserted {
		return nil, 0, ErrAlreadyCheckedIn
	}

	s.recordCheckInAudit(userID, date, day, points, auditCtx)
	status, err := s.GetStatus(ctx, userID)
	if err != nil {
		return nil, points, err
	}
	status.PointsAwarded = points
	return status, points, nil
}

// GetLeaderboard 返回签到榜单和当前用户排名。
func (s *CheckInService) GetLeaderboard(ctx context.Context, userID int64, period string) (*CheckInLeaderboard, error) {
	if period != "month" {
		period = "total"
	}
	rows, err := s.repo.Rank(ctx, period, 20)
	if err != nil {
		return nil, err
	}
	userIDs := make([]int64, 0, len(rows)+1)
	for _, row := range rows {
		userIDs = append(userIDs, row.UserID)
	}
	userIDs = append(userIDs, userID)

	now := time.Now()
	fromDate := checkInDateKey(now.AddDate(0, 0, -30))
	recent, err := s.repo.ListRecentDatesByUsers(ctx, userIDs, fromDate)
	if err != nil {
		return nil, err
	}
	identities, err := s.repo.ListUserIdentities(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	entries := make([]CheckInRankEntry, 0, len(rows))
	for index, row := range rows {
		points := row.TotalPoints
		if period == "month" {
			points = row.MonthPoints
		}
		entries = append(entries, CheckInRankEntry{
			Rank:   index + 1,
			UserID: row.UserID,
			Name:   maskCheckInUserName(identities[row.UserID], row.UserID),
			Total:  row.Total,
			Month:  row.Month,
			Points: points,
			Streak: streakFromDates(recent[row.UserID], now),
			IsMe:   row.UserID == userID,
		})
	}

	myRank, err := s.repo.RankOfUser(ctx, userID, period)
	if err != nil {
		return nil, err
	}

	return &CheckInLeaderboard{Period: period, Entries: entries, MyRank: myRank}, nil
}

func formatCheckInUserName(userID int64) string {
	return fmt.Sprintf("用户 %d", userID)
}

// maskCheckInUserName 生成榜单展示名：优先脱敏邮箱，其次脱敏用户名。
// 榜单为公开可见区域，账号信息一律只保留首字符；无可用身份时回退固定占位，不回显用户 ID。
func maskCheckInUserName(identity CheckInUserIdentity, _ int64) string {
	if masked := maskCheckInEmail(identity.Email); masked != "" {
		return masked
	}
	if masked := maskCheckInIdentifier(identity.Username); masked != "" {
		return masked
	}
	return maskCheckInFallbackName
}

// maskCheckInFallbackName 是公开榜单/群回复在无邮箱与用户名时的占位名称。
// 不得包含用户 ID 等可定位到具体账号的信息。
const maskCheckInFallbackName = "用户***"

// maskCheckInSegment 对账号信息片段做严格脱敏：最多只保留首字符，其余全部以 *** 替代。
func maskCheckInSegment(raw string) string {
	runes := []rune(strings.TrimSpace(raw))
	if len(runes) == 0 {
		return ""
	}
	if len(runes) == 1 {
		return "*"
	}
	return string(runes[:1]) + "***"
}

// maskCheckInEmail 对邮箱做严格脱敏：本地部分与域名都只保留首字符，例如 3185****208@qq.com -> 3***@q***。
func maskCheckInEmail(raw string) string {
	email := strings.TrimSpace(raw)
	if email == "" {
		return ""
	}
	at := strings.IndexByte(email, '@')
	if at <= 0 {
		return maskCheckInIdentifier(email)
	}
	local := maskCheckInSegment(email[:at])
	domain := maskCheckInSegment(email[at+1:])
	if domain == "" {
		return local
	}
	return local + "@" + domain
}

// maskCheckInIdentifier 对用户名/标识做严格脱敏：最多只保留首字符，例如 zhongyijun -> z***。
func maskCheckInIdentifier(raw string) string {
	name := strings.TrimSpace(raw)
	if name == "" {
		return ""
	}
	return maskCheckInSegment(name)
}

// recordCheckInAudit 记录签到发积分审计；审计服务不可用时静默跳过。
func (s *CheckInService) recordCheckInAudit(userID int64, date string, streak int, pointsAwarded int64, auditCtx checkInAuditContext) {
	if s.audit == nil {
		return
	}
	authMethod := auditCtx.authMethod
	if authMethod == "" {
		authMethod = AuditAuthMethodJWT
	}
	path := auditCtx.path
	if path == "" {
		path = "/api/v1/check-in"
	}
	extra := map[string]any{
		"checkin_date":   date,
		"streak":         streak,
		"points_awarded": pointsAwarded,
	}
	for key, value := range auditCtx.extra {
		extra[key] = value
	}
	actorID := userID
	s.audit.Record(&AuditLog{
		ActorUserID: &actorID,
		ActorEmail:  formatCheckInUserName(userID),
		ActorRole:   "user",
		AuthMethod:  authMethod,
		Action:      "user.checkin",
		Method:      "POST",
		Path:        path,
		StatusCode:  200,
		Extra:       extra,
	})
}
