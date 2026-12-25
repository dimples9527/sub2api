package service

import (
	"context"
	"strings"
	"time"
)

// CheckInAdminRecordFilter 描述管理端全平台签到记录的查询条件。
type CheckInAdminRecordFilter struct {
	Keyword  string
	UserID   int64
	DateFrom string
	DateTo   string
	IsMakeup string // all | yes | no
	Page     int
	PageSize int
}

// CheckInAdminRecordItem 是管理端签到记录列表中的一行。
type CheckInAdminRecordItem struct {
	ID              int64   `json:"id"`
	UserID          int64   `json:"user_id"`
	Email           string  `json:"email"`
	Username        string  `json:"username"`
	CheckinDate     string  `json:"checkin_date"`
	Reward          float64 `json:"reward"`
	PointsAwarded   int64   `json:"points_awarded"`
	LuckyPoints     int64   `json:"lucky_points"`
	TotalPoints     int64   `json:"total_points"`
	PointsBefore    *int64  `json:"points_before"`
	PointsAfter     *int64  `json:"points_after"`
	IsMakeup        bool    `json:"is_makeup"`
	BonusMultiplier float64 `json:"bonus_multiplier"`
	CreatedAt       string  `json:"created_at"`
}

// CheckInAdminRecordResult 是管理端签到记录的分页结果。
type CheckInAdminRecordResult struct {
	Items    []CheckInAdminRecordItem `json:"items"`
	Total    int64                    `json:"total"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"page_size"`
}

// CheckInAdminLedgerFilter 描述管理端全平台积分流水的查询条件。
type CheckInAdminLedgerFilter struct {
	Keyword  string
	UserID   int64
	Kind     string // all | checkin | lucky | full_month | makeup | redeem
	DateFrom string
	DateTo   string
	Page     int
	PageSize int
}

// CheckInAdminLedgerItem 是管理端积分流水列表中的一行。
type CheckInAdminLedgerItem struct {
	ID           int64   `json:"id"`
	UserID       int64   `json:"user_id"`
	Email        string  `json:"email"`
	Username     string  `json:"username"`
	Delta        int64   `json:"delta"`
	BalanceAfter int64   `json:"balance_after"`
	Kind         string  `json:"kind"`
	Ref          string  `json:"ref"`
	Amount       float64 `json:"amount"`
	CreatedAt    string  `json:"created_at"`
}

// CheckInAdminLedgerResult 是管理端积分流水的分页结果。
type CheckInAdminLedgerResult struct {
	Items    []CheckInAdminLedgerItem `json:"items"`
	Total    int64                    `json:"total"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"page_size"`
}

// CheckInAdminCompositionItem 是按用户+日期聚合后的积分组成：
// 分别给出签到、转盘翻倍、满勤、补签、兑换五类变动额（扣减为负数）与当日净变动。
type CheckInAdminCompositionItem struct {
	UserID          int64  `json:"user_id"`
	Email           string `json:"email"`
	Username        string `json:"username"`
	Date            string `json:"date"`
	CheckinPoints   int64  `json:"checkin_points"`
	LuckyPoints     int64  `json:"lucky_points"`
	FullMonthPoints int64  `json:"full_month_points"`
	MakeupPoints    int64  `json:"makeup_points"`
	RedeemPoints    int64  `json:"redeem_points"`
	NetPoints       int64  `json:"net_points"`
}

// CheckInAdminCompositionResult 是管理端积分组成的分页结果。
type CheckInAdminCompositionResult struct {
	Items    []CheckInAdminCompositionItem `json:"items"`
	Total    int64                         `json:"total"`
	Page     int                           `json:"page"`
	PageSize int                           `json:"page_size"`
}

const maxAdminCheckInKeywordRunes = 128

func normalizeAdminCheckInKeyword(raw string) string {
	keyword := strings.TrimSpace(raw)
	keyword = strings.TrimPrefix(keyword, "#")
	if runes := []rune(keyword); len(runes) > maxAdminCheckInKeywordRunes {
		keyword = string(runes[:maxAdminCheckInKeywordRunes])
	}
	return keyword
}

func normalizeAdminCheckInDate(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ""
	}
	if _, err := time.Parse("2006-01-02", value); err != nil {
		return ""
	}
	return value
}

func normalizeAdminCheckInPage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return page, pageSize
}

func normalizeAdminCheckInRecordFilter(filter CheckInAdminRecordFilter) CheckInAdminRecordFilter {
	filter.Keyword = normalizeAdminCheckInKeyword(filter.Keyword)
	if filter.UserID < 0 {
		filter.UserID = 0
	}
	filter.DateFrom = normalizeAdminCheckInDate(filter.DateFrom)
	filter.DateTo = normalizeAdminCheckInDate(filter.DateTo)
	switch filter.IsMakeup {
	case "yes", "no":
	default:
		filter.IsMakeup = "all"
	}
	filter.Page, filter.PageSize = normalizeAdminCheckInPage(filter.Page, filter.PageSize)
	return filter
}

func normalizeAdminCheckInLedgerFilter(filter CheckInAdminLedgerFilter) CheckInAdminLedgerFilter {
	filter.Keyword = normalizeAdminCheckInKeyword(filter.Keyword)
	if filter.UserID < 0 {
		filter.UserID = 0
	}
	filter.DateFrom = normalizeAdminCheckInDate(filter.DateFrom)
	filter.DateTo = normalizeAdminCheckInDate(filter.DateTo)
	switch filter.Kind {
	case "checkin", "lucky", "full_month", "makeup", "redeem":
	default:
		filter.Kind = "all"
	}
	filter.Page, filter.PageSize = normalizeAdminCheckInPage(filter.Page, filter.PageSize)
	return filter
}

// ListAdminCheckInRecords 分页返回全平台签到记录（管理端）。
func (s *CheckInService) ListAdminCheckInRecords(ctx context.Context, filter CheckInAdminRecordFilter) (*CheckInAdminRecordResult, error) {
	filter = normalizeAdminCheckInRecordFilter(filter)
	items, total, err := s.reportRepo.ListAllCheckInRecords(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []CheckInAdminRecordItem{}
	}
	return &CheckInAdminRecordResult{
		Items:    items,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

// ListAdminCheckInPointsLedger 分页返回全平台积分流水（管理端）。
func (s *CheckInService) ListAdminCheckInPointsLedger(ctx context.Context, filter CheckInAdminLedgerFilter) (*CheckInAdminLedgerResult, error) {
	filter = normalizeAdminCheckInLedgerFilter(filter)
	items, total, err := s.reportRepo.ListAllPointsLedger(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []CheckInAdminLedgerItem{}
	}
	return &CheckInAdminLedgerResult{
		Items:    items,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

// ListAdminCheckInPointsComposition 按用户和日期聚合返回积分组成（管理端）。
func (s *CheckInService) ListAdminCheckInPointsComposition(ctx context.Context, filter CheckInAdminLedgerFilter) (*CheckInAdminCompositionResult, error) {
	filter = normalizeAdminCheckInLedgerFilter(filter)
	// 积分组成固定覆盖全部流水类型，不受单类型筛选影响。
	filter.Kind = "all"
	items, total, err := s.reportRepo.ListAllPointsComposition(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []CheckInAdminCompositionItem{}
	}
	return &CheckInAdminCompositionResult{
		Items:    items,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}
