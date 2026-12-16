package service

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrAlreadyCheckedIn 表示用户今天已经签到，唯一索引会在并发下兜底。
var ErrAlreadyCheckedIn = errors.New("already checked in today")

// CheckInMilestone 是签到进度条上的一个档位，文案由后台配置。
type CheckInMilestone struct {
	Day     int     `json:"day"`
	Reward  float64 `json:"reward"`
	LabelZh string  `json:"label_zh"`
	LabelEn string  `json:"label_en"`
}

// CheckInRecord 是用户的一条签到记录。
type CheckInRecord struct {
	UserID int64
	Date   string
	Reward float64
}

// CheckInRepository 抽象签到数据的持久化操作。
type CheckInRepository interface {
	ListRecords(ctx context.Context, userID int64) ([]CheckInRecord, error)
	ListRecentDatesByUsers(ctx context.Context, userIDs []int64, fromDate string) (map[int64][]string, error)
	InsertWithReward(ctx context.Context, userID int64, date string, reward float64) (bool, error)
	Rank(ctx context.Context, period string, limit int) ([]CheckInRankRow, error)
	RankOfUser(ctx context.Context, userID int64, period string) (int, error)
}

// CheckInRankRow 是榜单聚合结果。
type CheckInRankRow struct {
	UserID int64
	Total  int
	Month  int
}

// CheckInStatus 是签到页面的当前状态。
type CheckInStatus struct {
	Today         string             `json:"today"`
	CheckedToday  bool               `json:"checked_today"`
	Streak        int                `json:"streak"`
	TotalDays     int                `json:"total_days"`
	MonthDays     int                `json:"month_days"`
	Earned        float64            `json:"earned"`
	Records       []string           `json:"records"`
	Milestones    []CheckInMilestone `json:"milestones"`
	NextMilestone *CheckInMilestone  `json:"next_milestone"`
	DaysToNext    int                `json:"days_to_next"`
}

// CheckInRankEntry 是榜单中的一行。
type CheckInRankEntry struct {
	Rank   int    `json:"rank"`
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Total  int    `json:"total"`
	Month  int    `json:"month"`
	Streak int    `json:"streak"`
	IsMe   bool   `json:"is_me"`
}

// CheckInLeaderboard 是榜单响应。
type CheckInLeaderboard struct {
	Period  string             `json:"period"`
	Entries []CheckInRankEntry `json:"entries"`
	MyRank  int                `json:"my_rank"`
}

// CheckInService 处理签到状态、发奖和榜单逻辑。
type CheckInService struct {
	repo       CheckInRepository
	reportRepo CheckInReportRepository
	settings   SettingRepository
	audit      *AuditLogService
}

func NewCheckInService(
	repo CheckInRepository,
	reportRepo CheckInReportRepository,
	settings SettingRepository,
	audit *AuditLogService,
) *CheckInService {
	return &CheckInService{repo: repo, reportRepo: reportRepo, settings: settings, audit: audit}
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

// GetStatus 返回当前用户的签到状态。
func (s *CheckInService) GetStatus(ctx context.Context, userID int64) (*CheckInStatus, error) {
	records, err := s.repo.ListRecords(ctx, userID)
	if err != nil {
		return nil, err
	}

	cfg, err := s.GetCheckInConfig(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	keys := make([]string, 0, len(records))
	earned := 0.0
	monthPrefix := now.In(checkInLocation).Format("2006-01")
	today := checkInDateKey(now)
	checkedToday := false
	monthDays := 0
	for _, record := range records {
		keys = append(keys, record.Date)
		earned += record.Reward
		if record.Date == today {
			checkedToday = true
		}
		if len(record.Date) >= 7 && record.Date[:7] == monthPrefix {
			monthDays++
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
		Today:         today,
		CheckedToday:  checkedToday,
		Streak:        streak,
		TotalDays:     len(records),
		MonthDays:     monthDays,
		Earned:        earned,
		Records:       keys,
		Milestones:    milestones,
		NextMilestone: next,
		DaysToNext:    daysToNext,
	}, nil
}

// CheckIn 执行今日签到并在同一事务内发放奖励。
func (s *CheckInService) CheckIn(ctx context.Context, userID int64) (*CheckInStatus, error) {
	records, err := s.repo.ListRecords(ctx, userID)
	if err != nil {
		return nil, err
	}
	cfg, err := s.GetCheckInConfig(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	keys := make([]string, 0, len(records))
	for _, record := range records {
		keys = append(keys, record.Date)
	}
	day := streakFromDates(keys, now) + 1
	date := checkInDateKey(now)
	reward := checkInRewardForDay(day, cfg)
	inserted, err := s.repo.InsertWithReward(ctx, userID, date, reward)
	if err != nil {
		return nil, err
	}
	if !inserted {
		return nil, ErrAlreadyCheckedIn
	}

	s.recordCheckInAudit(userID, date, day, reward)
	return s.GetStatus(ctx, userID)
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

	entries := make([]CheckInRankEntry, 0, len(rows))
	for index, row := range rows {
		entries = append(entries, CheckInRankEntry{
			Rank:   index + 1,
			UserID: row.UserID,
			Name:   formatCheckInUserName(row.UserID),
			Total:  row.Total,
			Month:  row.Month,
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

// recordCheckInAudit 记录签到发奖审计；审计服务不可用时静默跳过。
func (s *CheckInService) recordCheckInAudit(userID int64, date string, streak int, reward float64) {
	if s.audit == nil {
		return
	}
	actorID := userID
	s.audit.Record(&AuditLog{
		ActorUserID: &actorID,
		ActorEmail:  formatCheckInUserName(userID),
		ActorRole:   "user",
		AuthMethod:  AuditAuthMethodJWT,
		Action:      "user.checkin",
		Method:      "POST",
		Path:        "/api/v1/check-in",
		StatusCode:  200,
		Extra: map[string]any{
			"checkin_date": date,
			"streak":       streak,
			"reward":       reward,
		},
	})
}
