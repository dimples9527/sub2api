package service

import (
	"context"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// SuspiciousCheckInFilter 是「未充值但高频签到」名单的筛选条件。
type SuspiciousCheckInFilter struct {
	WindowDays    int
	MinCheckins   int
	RechargeState string // all | never | exhausted
	Page          int
	PageSize      int
}

// SuspiciousCheckInUser 是一名可疑用户的汇总信息。
type SuspiciousCheckInUser struct {
	UserID         int64   `json:"user_id"`
	Email          string  `json:"email"`
	Username       string  `json:"username"`
	TotalRecharged float64 `json:"total_recharged"`
	Balance        float64 `json:"balance"`
	Checkins       int     `json:"checkins"`
	LastCheckin    string  `json:"last_checkin"`
	LastRecharge   string  `json:"last_recharge"`
	Streak         int     `json:"streak"`
	RechargeState  string  `json:"recharge_state"` // never | exhausted | inactive
}

// SuspiciousCheckInResult 是分页结果。
type SuspiciousCheckInResult struct {
	Items    []SuspiciousCheckInUser `json:"items"`
	Total    int                     `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
}

// CheckInReportRepository 提供可疑用户的只读候选集查询，
// 以及管理端全平台签到记录、积分流水的分页查询。
type CheckInReportRepository interface {
	ListSuspiciousCandidates(ctx context.Context, filter SuspiciousCheckInFilter) ([]SuspiciousCheckInUser, error)
	// ListAllCheckInRecords 分页返回全平台签到记录及满足条件的总数。
	ListAllCheckInRecords(ctx context.Context, filter CheckInAdminRecordFilter) ([]CheckInAdminRecordItem, int64, error)
	// ListAllPointsLedger 分页返回全平台积分流水及满足条件的总数。
	ListAllPointsLedger(ctx context.Context, filter CheckInAdminLedgerFilter) ([]CheckInAdminLedgerItem, int64, error)
	// ListAllPointsComposition 按用户+日期聚合返回积分组成及分组总数。
	ListAllPointsComposition(ctx context.Context, filter CheckInAdminLedgerFilter) ([]CheckInAdminCompositionItem, int64, error)
}

func normalizeSuspiciousFilter(filter SuspiciousCheckInFilter) SuspiciousCheckInFilter {
	if filter.WindowDays < 1 || filter.WindowDays > 3650 {
		filter.WindowDays = 30
	}
	if filter.MinCheckins < 1 || filter.MinCheckins > filter.WindowDays {
		filter.MinCheckins = 25
	}
	if filter.RechargeState != "never" && filter.RechargeState != "exhausted" {
		filter.RechargeState = "all"
	}
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 200 {
		filter.PageSize = 20
	}
	return filter
}

// collectSuspiciousUsers 做精筛并返回全部命中用户（已计算连续天数与充值状态，已按签到数降序）。
// 分页与导出共用同一结果，保证 total、列表、CSV 三者口径完全一致。
func (s *CheckInService) collectSuspiciousUsers(ctx context.Context, filter SuspiciousCheckInFilter) ([]SuspiciousCheckInUser, error) {
	candidates, err := s.reportRepo.ListSuspiciousCandidates(ctx, filter)
	if err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		return []SuspiciousCheckInUser{}, nil
	}

	now := time.Now()
	// 连续天数只需判断能否达到 7 天，取最近 30 天记录足够覆盖。
	fromDate := checkInDateKey(now.AddDate(0, 0, -30))
	userIDs := make([]int64, 0, len(candidates))
	for _, row := range candidates {
		userIDs = append(userIDs, row.UserID)
	}
	recent, err := s.repo.ListRecentDatesByUsers(ctx, userIDs, fromDate)
	if err != nil {
		return nil, err
	}

	matched := make([]SuspiciousCheckInUser, 0, len(candidates))
	for _, row := range candidates {
		row.Streak = streakFromDates(recent[row.UserID], now)
		// 近窗口签到次数达标，或当前连续签到达到 7 天，视为高频签到。
		if row.Checkins < filter.MinCheckins && row.Streak < 7 {
			continue
		}
		row.RechargeState = classifyCheckInRechargeState(row.TotalRecharged, row.Balance, row.LastRecharge)
		matched = append(matched, row)
	}
	return matched, nil
}

// GetSuspiciousCheckInUsers 返回长时间未充值但高频签到的用户名单（分页）。
func (s *CheckInService) GetSuspiciousCheckInUsers(ctx context.Context, filter SuspiciousCheckInFilter) (*SuspiciousCheckInResult, error) {
	filter = normalizeSuspiciousFilter(filter)
	matched, err := s.collectSuspiciousUsers(ctx, filter)
	if err != nil {
		return nil, err
	}

	total := len(matched)
	start := (filter.Page - 1) * filter.PageSize
	if start > total {
		start = total
	}
	end := start + filter.PageSize
	if end > total {
		end = total
	}

	return &SuspiciousCheckInResult{
		Items:    matched[start:end],
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

func classifyCheckInRechargeState(total, balance float64, lastRecharge string) string {
	if total <= 0 {
		return "never"
	}
	if balance <= 0 {
		return "exhausted"
	}
	return "inactive"
}

// ExportSuspiciousCheckInUsers 导出全部命中用户（不受分页限制）。
func (s *CheckInService) ExportSuspiciousCheckInUsers(ctx context.Context, filter SuspiciousCheckInFilter) ([]byte, error) {
	filter = normalizeSuspiciousFilter(filter)
	items, err := s.collectSuspiciousUsers(ctx, filter)
	if err != nil {
		return nil, err
	}

	var buf strings.Builder
	writer := csv.NewWriter(&buf)
	checkinHeader := fmt.Sprintf("近%d天签到", filter.WindowDays)
	_ = writer.Write([]string{"用户ID", "邮箱", "用户名", "累计充值", "当前余额", checkinHeader, "连续签到", "最后签到", "最后充值", "充值状态"})
	for _, item := range items {
		_ = writer.Write([]string{
			strconv.FormatInt(item.UserID, 10),
			item.Email,
			item.Username,
			fmt.Sprintf("%.2f", item.TotalRecharged),
			fmt.Sprintf("%.2f", item.Balance),
			strconv.Itoa(item.Checkins),
			strconv.Itoa(item.Streak),
			item.LastCheckin,
			item.LastRecharge,
			item.RechargeState,
		})
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	// CSV 加 BOM 以便 Excel 直接正确识别中文。
	return append([]byte{0xEF, 0xBB, 0xBF}, []byte(buf.String())...), nil
}
