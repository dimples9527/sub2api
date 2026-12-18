package service

import (
	"context"
	"crypto/rand"
	"math"
	"math/big"
	"time"
)

// MakeupCheckIn 补签指定日期：校验范围/档位日/次数，事务内扣积分并恢复签到记录。
func (s *CheckInService) MakeupCheckIn(ctx context.Context, userID int64, date string) (*MakeupResult, error) {
	cfg, err := s.GetCheckInEngagementConfig(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.MakeupEnabled {
		return nil, &CheckInValidationError{Message: "补签功能未启用"}
	}
	now := time.Now().In(checkInLocation)
	target, err := time.ParseInLocation("2006-01-02", date, checkInLocation)
	if err != nil || date != target.Format("2006-01-02") {
		return nil, &CheckInValidationError{Message: "补签日期格式不合法"}
	}
	today := checkInDateKey(now)
	if date >= today {
		return nil, ErrMakeupOutOfRange
	}
	// 只可补最近 N 天内（不含今天）
	earliest := now.AddDate(0, 0, -cfg.MakeupMaxDays).Format("2006-01-02")
	if date < earliest {
		return nil, ErrMakeupOutOfRange
	}

	// 档位日不可补
	pointsCfg, err := s.GetCheckInConfig(ctx)
	if err != nil {
		return nil, err
	}
	tierDays := make(map[string]bool)
	if cfg.MakeupTierDaysBlock {
		// 档位是按"连续第 N 天"判定的，无法映射到具体日历日；
		// 这里用签到记录推算目标日为第几天，命中档位则拦截。
		dates, err := s.repo.ListCheckInDates(ctx, userID)
		if err != nil {
			return nil, err
		}
		streakAt := makeupStreakOnDate(dates, date)
		for _, tier := range pointsCfg.Tiers {
			if tier.Day == streakAt {
				tierDays[date] = true
			}
		}
	}

	result, err := s.repo.MakeupCheckIn(ctx, userID, date, cfg.MakeupPointsCost, cfg.MakeupPerMonth, tierDays)
	if err != nil {
		return nil, err
	}
	s.recordMakeupAudit(userID, date, cfg.MakeupPointsCost)
	return &result, nil
}

// makeupStreakOnDate 计算在指定日期（含当天，若当天已签）之前的连续签到天数。
func makeupStreakOnDate(dates []string, date string) int {
	set := make(map[string]bool, len(dates))
	for _, d := range dates {
		set[d] = true
	}
	target, err := time.ParseInLocation("2006-01-02", date, checkInLocation)
	if err != nil {
		return 0
	}
	cursor := target
	count := 0
	for set[cursor.Format("2006-01-02")] {
		count++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return count
}

// LuckyDrawResult 是转盘抽奖结果。
// RewardType 为 multiplier 时按当日签到积分翻倍，为 fixed 时 ExtraPoints 直接等于固定积分。
type LuckyDrawResult struct {
	RewardType  string  `json:"reward_type"`
	Multiplier  float64 `json:"multiplier"`
	FixedPoints int64   `json:"fixed_points"`
	LabelZh     string  `json:"label_zh"`
	LabelEn     string  `json:"label_en"`
	BasePoints  int64   `json:"base_points"`
	ExtraPoints int64   `json:"extra_points"`
	AlreadyDraw bool    `json:"already_draw"`
}

// luckyOptionExtra 计算某档位的额外积分：固定档直接发放固定积分，倍数档按当日签到基数翻倍。
func luckyOptionExtra(opt LuckyDrawOption, basePoints int64) int64 {
	if opt.RewardType == luckyRewardTypeFixed {
		return opt.FixedPoints
	}
	return int64(math.Round(float64(basePoints) * (opt.Multiplier - 1)))
}

// LuckyDraw 为当日签到积分抽奖并翻倍。当天未签到或已抽过时不发奖。
func (s *CheckInService) LuckyDraw(ctx context.Context, userID int64) (*LuckyDrawResult, error) {
	cfg, err := s.GetCheckInEngagementConfig(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.LuckyDrawEnabled {
		return nil, &CheckInValidationError{Message: "幸运转盘未启用"}
	}
	date := checkInDateKey(time.Now())
	drawn, err := s.repo.HasLuckyDraw(ctx, userID, date)
	if err != nil {
		return nil, err
	}
	if drawn {
		return &LuckyDrawResult{AlreadyDraw: true, Multiplier: 1}, nil
	}

	// 当日签到获得的积分作为基数
	dates, err := s.repo.ListCheckInDates(ctx, userID)
	if err != nil {
		return nil, err
	}
	hasToday := false
	for _, d := range dates {
		if d == date {
			hasToday = true
			break
		}
	}
	if !hasToday {
		return nil, &CheckInValidationError{Message: "今日尚未签到，无法抽奖"}
	}
	var basePoints int64
	if err := s.dbPointsAwardedOn(ctx, userID, date, &basePoints); err != nil {
		return nil, err
	}

	option := pickLuckyOption(cfg.LuckyDrawOptions)
	extra := luckyOptionExtra(option, basePoints)
	stored, err := s.repo.ApplyLuckyDraw(ctx, userID, date, extra, option.Multiplier)
	if err != nil {
		return nil, err
	}
	return &LuckyDrawResult{
		RewardType:  option.RewardType,
		Multiplier:  option.Multiplier,
		FixedPoints: option.FixedPoints,
		LabelZh:     option.LabelZh,
		LabelEn:     option.LabelEn,
		BasePoints:  basePoints,
		ExtraPoints: stored,
	}, nil
}

// dbPointsAwardedOn 读取某日签到发放的基础积分（不含后续翻倍）。
func (s *CheckInService) dbPointsAwardedOn(ctx context.Context, userID int64, date string, out *int64) error {
	// 通过 repo 暴露的 ListPointsLedger 查找当日 checkin 流水的 delta 更稳妥，但为减少接口改动，
	// 这里记录的基础积分取签到记录中的 points_awarded（由 GetStatus 的同源查询提供）。
	records, err := s.repo.ListRecords(ctx, userID)
	if err != nil {
		return err
	}
	for _, r := range records {
		if r.Date == date {
			*out = r.PointsAwarded
			return nil
		}
	}
	*out = 0
	return nil
}

func pickLuckyOption(options []LuckyDrawOption) LuckyDrawOption {
	total := 0
	for _, o := range options {
		total += o.Weight
	}
	if total <= 0 {
		return options[0]
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(total)))
	if err != nil {
		return options[0]
	}
	cursor := int(n.Int64())
	for _, o := range options {
		cursor -= o.Weight
		if cursor < 0 {
			return o
		}
	}
	return options[len(options)-1]
}

// FullMonthStatus 是满勤进度。
type FullMonthStatus struct {
	Days      int   `json:"days"`
	TotalDays int   `json:"total_days"`
	Reward    int64 `json:"reward"`
	Claimed   bool  `json:"claimed"`
	AllSigned bool  `json:"all_signed"`
}

// GetFullMonthStatus 返回当月满勤进度，达成但未领取时自动发放一次。
func (s *CheckInService) GetFullMonthStatus(ctx context.Context, userID int64) (*FullMonthStatus, error) {
	cfg, err := s.GetCheckInEngagementConfig(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now().In(checkInLocation)
	month := now.Format("2006-01")
	totalDays := time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, checkInLocation).Day()

	dates, err := s.repo.ListCheckInDates(ctx, userID)
	if err != nil {
		return nil, err
	}
	signed := 0
	for _, d := range dates {
		if len(d) >= 7 && d[:7] == month {
			signed++
		}
	}
	status := &FullMonthStatus{
		Days:      signed,
		TotalDays: totalDays,
		Reward:    cfg.FullMonthPoints,
	}

	// 判断是否已领取（查 ledger）
	entries, _, err := s.repo.ListPointsLedger(ctx, userID, 0, 100)
	if err != nil {
		return nil, err
	}
	ref := "full-month-" + month
	for _, e := range entries {
		if e.Kind == "full_month" && e.Ref == ref {
			status.Claimed = true
			break
		}
	}
	if cfg.FullMonthEnabled && signed >= totalDays && !status.Claimed {
		granted, err := s.repo.GrantFullMonthReward(ctx, userID, month, cfg.FullMonthPoints)
		if err != nil {
			return nil, err
		}
		status.Claimed = granted
	}
	status.AllSigned = signed >= totalDays
	return status, nil
}

// Achievement 是徽章解锁状态。
type Achievement struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Days     int    `json:"days"`
	Icon     string `json:"icon"`
	LabelZh  string `json:"label_zh"`
	LabelEn  string `json:"label_en"`
	Unlocked bool   `json:"unlocked"`
	Progress int    `json:"progress"`
}

// LuckyDrawOptionView 是转盘扇区展示所需的档位信息（概率由权重换算，积分按当日签到基数预估）。
type LuckyDrawOptionView struct {
	RewardType  string  `json:"reward_type"`
	Multiplier  float64 `json:"multiplier"`
	FixedPoints int64   `json:"fixed_points"`
	Weight      int     `json:"weight"`
	Probability float64 `json:"probability"` // 百分比，保留 1 位小数
	LabelZh     string  `json:"label_zh"`
	LabelEn     string  `json:"label_en"`
	ExtraPoints int64   `json:"extra_points"` // 倍数档按当日签到基数预估，固定档为固定积分值
}

// LuckyDrawStatus 是签到页常驻转盘区域所需的今日状态。
// CanDraw 仅在功能开启、今日已签到且尚未抽奖时为 true。
type LuckyDrawStatus struct {
	Enabled      bool                  `json:"enabled"`
	CheckedToday bool                  `json:"checked_today"`
	CanDraw      bool                  `json:"can_draw"`
	DrawnToday   bool                  `json:"drawn_today"`
	RewardType   string                `json:"reward_type"` // 已抽档位类型：multiplier / fixed
	Multiplier   float64               `json:"multiplier"`
	FixedPoints  int64                 `json:"fixed_points"`
	BasePoints   int64                 `json:"base_points"`
	ExtraPoints  int64                 `json:"extra_points"`
	Options      []LuckyDrawOptionView `json:"options"`
}

// EngagementData 是互动功能页面所需的聚合数据（成就 + 年度热力图 + 转盘今日状态）。
type EngagementData struct {
	Achievements []Achievement    `json:"achievements"`
	Heatmap      map[string]int   `json:"heatmap"`
	FullMonth    *FullMonthStatus `json:"full_month"`
	LuckyDraw    *LuckyDrawStatus `json:"lucky_draw"`
}

// getLuckyDrawStatus 依据签到日期与积分流水还原今日转盘状态，不消耗抽奖机会。
func (s *CheckInService) getLuckyDrawStatus(ctx context.Context, userID int64, cfg *CheckInEngagementConfig, dates []string, date string) (*LuckyDrawStatus, error) {
	status := &LuckyDrawStatus{Enabled: cfg.LuckyDrawEnabled}
	for _, d := range dates {
		if d == date {
			status.CheckedToday = true
			break
		}
	}

	// 抽奖差额写入 kind=lucky、ref=lucky-YYYY-MM-DD 的流水；一页足够覆盖单日流水量。
	entries, _, err := s.repo.ListPointsLedger(ctx, userID, 0, 1000)
	if err != nil {
		return nil, err
	}
	ref := "lucky-" + date
	for _, entry := range entries {
		if entry.Kind == "lucky" && entry.Ref == ref {
			status.DrawnToday = true
			status.ExtraPoints = entry.Delta
			break
		}
	}
	// 当日签到基数：用于预估各档额外积分，未签到时为 0。
	var base int64
	if err := s.dbPointsAwardedOn(ctx, userID, date, &base); err != nil {
		return nil, err
	}
	status.BasePoints = base
	if status.DrawnToday {
		// 反推抽中的档位：固定档按固定积分匹配，倍数档按当日基数换算匹配；
		// 这样无需在流水里额外存类型，兼容历史 lucky-YYYY-MM-DD 流水。
		matched := false
		for _, opt := range cfg.LuckyDrawOptions {
			if luckyOptionExtra(opt, base) == status.ExtraPoints {
				status.RewardType = opt.RewardType
				status.Multiplier = opt.Multiplier
				status.FixedPoints = opt.FixedPoints
				matched = true
				break
			}
		}
		if !matched {
			// 旧配置或档位被改过：回退为按倍数展示。
			status.RewardType = luckyRewardTypeMultiplier
			if base > 0 {
				status.Multiplier = math.Round((1+float64(status.ExtraPoints)/float64(base))*100) / 100
			}
		}
	}

	// 扇区档位：概率按权重换算，额外积分按当日基数预估。
	totalWeight := 0
	for _, opt := range cfg.LuckyDrawOptions {
		totalWeight += opt.Weight
	}
	options := make([]LuckyDrawOptionView, 0, len(cfg.LuckyDrawOptions))
	for _, opt := range cfg.LuckyDrawOptions {
		probability := 0.0
		if totalWeight > 0 {
			probability = math.Round(float64(opt.Weight)/float64(totalWeight)*1000) / 10
		}
		options = append(options, LuckyDrawOptionView{
			RewardType:  opt.RewardType,
			Multiplier:  opt.Multiplier,
			FixedPoints: opt.FixedPoints,
			Weight:      opt.Weight,
			Probability: probability,
			LabelZh:     opt.LabelZh,
			LabelEn:     opt.LabelEn,
			ExtraPoints: luckyOptionExtra(opt, base),
		})
	}
	status.Options = options

	status.CanDraw = status.Enabled && status.CheckedToday && !status.DrawnToday
	return status, nil
}

// GetEngagementData 返回成就徽章、年度热力图与满勤进度。
func (s *CheckInService) GetEngagementData(ctx context.Context, userID int64) (*EngagementData, error) {
	cfg, err := s.GetCheckInEngagementConfig(ctx)
	if err != nil {
		return nil, err
	}
	dates, err := s.repo.ListCheckInDates(ctx, userID)
	if err != nil {
		return nil, err
	}
	now := time.Now().In(checkInLocation)

	// 热力图：只统计当年，key=YYYY-MM-DD，value=当日积分（补签为 0，记 1 表示已签）
	heatmap := make(map[string]int)
	yearPrefix := now.Format("2006")
	for _, d := range dates {
		if len(d) >= 4 && d[:4] == yearPrefix {
			heatmap[d] = 1
		}
	}

	// 当前连续与累计
	totalDays := len(dates)
	streak := streakFromDates(dates, now)

	achievements := make([]Achievement, 0, len(cfg.Achievements))
	for _, def := range cfg.Achievements {
		progress := totalDays
		if def.Type == "streak" {
			progress = streak
		}
		achievements = append(achievements, Achievement{
			ID: def.ID, Type: def.Type, Days: def.Days, Icon: def.Icon,
			LabelZh: def.LabelZh, LabelEn: def.LabelEn,
			Unlocked: progress >= def.Days, Progress: progress,
		})
	}

	fullMonth, err := s.GetFullMonthStatus(ctx, userID)
	if err != nil {
		return nil, err
	}
	luckyDraw, err := s.getLuckyDrawStatus(ctx, userID, cfg, dates, checkInDateKey(now))
	if err != nil {
		return nil, err
	}
	return &EngagementData{
		Achievements: achievements,
		Heatmap:      heatmap,
		FullMonth:    fullMonth,
		LuckyDraw:    luckyDraw,
	}, nil
}

func (s *CheckInService) recordMakeupAudit(userID int64, date string, cost int64) {
	if s.audit == nil {
		return
	}
	actorID := userID
	s.audit.Record(&AuditLog{
		ActorUserID: &actorID,
		ActorEmail:  formatCheckInUserName(userID),
		ActorRole:   "user",
		AuthMethod:  AuditAuthMethodJWT,
		Action:      "user.checkin_makeup",
		Method:      "POST",
		Path:        "/api/v1/check-in/makeup",
		StatusCode:  200,
		Extra: map[string]any{
			"date": date,
			"cost": cost,
		},
	})
}
