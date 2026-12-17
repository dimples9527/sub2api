package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// SettingKeyCheckInEngagementConfig 是签到互动功能（补签/转盘/满勤/成就）配置的设置键。
const SettingKeyCheckInEngagementConfig = "checkin_engagement_config"

// 默认值（用户已确认：补签/转盘/满勤全部按推荐默认）。
const (
	defaultMakeupPointsCost = 200
	defaultMakeupPerMonth   = 2
	defaultMakeupMaxDays    = 3
	defaultFullMonthPoints  = 1000
)

// LuckyDrawOption 是转盘的一个结果档位：倍数 + 权重（概率 = 权重 / 总权重）。
type LuckyDrawOption struct {
	Multiplier float64 `json:"multiplier"`
	Weight     int     `json:"weight"`
	LabelZh    string  `json:"label_zh"`
	LabelEn    string  `json:"label_en"`
}

// AchievementDef 是一个成就徽章定义。
type AchievementDef struct {
	ID      string `json:"id"`
	Type    string `json:"type"` // streak / total
	Days    int    `json:"days"`
	Icon    string `json:"icon"`
	LabelZh string `json:"label_zh"`
	LabelEn string `json:"label_en"`
}

// CheckInEngagementConfig 是签到互动功能的后台配置。
type CheckInEngagementConfig struct {
	MakeupEnabled       bool  `json:"makeup_enabled"`
	MakeupPointsCost    int64 `json:"makeup_points_cost"`
	MakeupPerMonth      int   `json:"makeup_per_month"`
	MakeupMaxDays       int   `json:"makeup_max_days"`
	MakeupTierDaysBlock bool  `json:"makeup_tier_days_block"`

	LuckyDrawEnabled bool              `json:"lucky_draw_enabled"`
	LuckyDrawOptions []LuckyDrawOption `json:"lucky_draw_options"`

	FullMonthEnabled bool  `json:"full_month_enabled"`
	FullMonthPoints  int64 `json:"full_month_points"`

	Achievements []AchievementDef `json:"achievements"`
}

// DefaultCheckInEngagementConfig 返回默认互动配置。
func DefaultCheckInEngagementConfig() *CheckInEngagementConfig {
	return &CheckInEngagementConfig{
		MakeupEnabled:       true,
		MakeupPointsCost:    defaultMakeupPointsCost,
		MakeupPerMonth:      defaultMakeupPerMonth,
		MakeupMaxDays:       defaultMakeupMaxDays,
		MakeupTierDaysBlock: true,
		LuckyDrawEnabled:    true,
		LuckyDrawOptions: []LuckyDrawOption{
			{Multiplier: 1, Weight: 50, LabelZh: "1 倍", LabelEn: "1x"},
			{Multiplier: 1.5, Weight: 30, LabelZh: "1.5 倍", LabelEn: "1.5x"},
			{Multiplier: 2, Weight: 15, LabelZh: "2 倍", LabelEn: "2x"},
			{Multiplier: 3, Weight: 5, LabelZh: "3 倍", LabelEn: "3x"},
		},
		FullMonthEnabled: true,
		FullMonthPoints:  defaultFullMonthPoints,
		Achievements: []AchievementDef{
			{ID: "streak-7", Type: "streak", Days: 7, Icon: "🔥", LabelZh: "连续 7 天", LabelEn: "7-day streak"},
			{ID: "streak-30", Type: "streak", Days: 30, Icon: "💎", LabelZh: "连续 30 天", LabelEn: "30-day streak"},
			{ID: "streak-100", Type: "streak", Days: 100, Icon: "🏅", LabelZh: "连续 100 天", LabelEn: "100-day streak"},
			{ID: "streak-365", Type: "streak", Days: 365, Icon: "👑", LabelZh: "连续 365 天", LabelEn: "365-day streak"},
			{ID: "total-30", Type: "total", Days: 30, Icon: "🌱", LabelZh: "累计 30 天", LabelEn: "30 total days"},
			{ID: "total-100", Type: "total", Days: 100, Icon: "🏆", LabelZh: "累计 100 天", LabelEn: "100 total days"},
			{ID: "total-365", Type: "total", Days: 365, Icon: "⭐", LabelZh: "累计 365 天", LabelEn: "365 total days"},
			{ID: "total-1000", Type: "total", Days: 1000, Icon: "💫", LabelZh: "累计 1000 天", LabelEn: "1000 total days"},
		},
	}
}

func normalizeCheckInEngagementConfig(cfg *CheckInEngagementConfig) (*CheckInEngagementConfig, error) {
	if cfg == nil {
		return nil, errors.New("签到互动配置不能为空")
	}
	if cfg.MakeupPointsCost < 0 || cfg.MakeupPointsCost > 1000000 {
		return nil, errors.New("补签消耗积分需在 0–1000000 之间")
	}
	if cfg.MakeupPerMonth < 0 || cfg.MakeupPerMonth > 31 {
		return nil, errors.New("每月补签次数需在 0–31 之间")
	}
	if cfg.MakeupMaxDays < 1 || cfg.MakeupMaxDays > 30 {
		return nil, errors.New("可补签天数需在 1–30 之间")
	}
	if cfg.FullMonthPoints < 0 || cfg.FullMonthPoints > 10000000 {
		return nil, errors.New("满勤奖励积分需在 0–10000000 之间")
	}
	if len(cfg.LuckyDrawOptions) == 0 || len(cfg.LuckyDrawOptions) > 10 {
		return nil, errors.New("转盘档位需为 1–10 个")
	}
	totalWeight := 0
	for _, opt := range cfg.LuckyDrawOptions {
		if opt.Multiplier < 1 || opt.Multiplier > 100 {
			return nil, fmt.Errorf("转盘倍数需在 1–100 之间（当前 %v）", opt.Multiplier)
		}
		if opt.Weight < 1 || opt.Weight > 10000 {
			return nil, errors.New("转盘权重需在 1–10000 之间")
		}
		if strings.TrimSpace(opt.LabelZh) == "" || strings.TrimSpace(opt.LabelEn) == "" {
			return nil, errors.New("转盘档位的中英文标签不能为空")
		}
		totalWeight += opt.Weight
	}
	if totalWeight <= 0 {
		return nil, errors.New("转盘权重总和必须大于 0")
	}
	if len(cfg.Achievements) > 50 {
		return nil, errors.New("成就徽章最多 50 个")
	}
	seen := make(map[string]struct{}, len(cfg.Achievements))
	for _, a := range cfg.Achievements {
		if strings.TrimSpace(a.ID) == "" {
			return nil, errors.New("成就 ID 不能为空")
		}
		if a.Type != "streak" && a.Type != "total" {
			return nil, fmt.Errorf("成就类型必须为 streak 或 total（当前 %s）", a.Type)
		}
		if a.Days < 1 || a.Days > 100000 {
			return nil, errors.New("成就天数需在 1–100000 之间")
		}
		if _, exists := seen[a.ID]; exists {
			return nil, fmt.Errorf("存在重复的成就 ID: %s", a.ID)
		}
		seen[a.ID] = struct{}{}
	}
	sort.Slice(cfg.Achievements, func(i, j int) bool {
		if cfg.Achievements[i].Type != cfg.Achievements[j].Type {
			return cfg.Achievements[i].Type < cfg.Achievements[j].Type
		}
		return cfg.Achievements[i].Days < cfg.Achievements[j].Days
	})
	return cfg, nil
}

// GetCheckInEngagementConfig 读取互动配置，缺省时返回默认值。
func (s *CheckInService) GetCheckInEngagementConfig(ctx context.Context) (*CheckInEngagementConfig, error) {
	if s.settings == nil {
		return DefaultCheckInEngagementConfig(), nil
	}
	raw, err := s.settings.GetValue(ctx, SettingKeyCheckInEngagementConfig)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return DefaultCheckInEngagementConfig(), nil
		}
		return nil, err
	}
	var cfg CheckInEngagementConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return DefaultCheckInEngagementConfig(), nil
	}
	normalized, err := normalizeCheckInEngagementConfig(&cfg)
	if err != nil {
		return DefaultCheckInEngagementConfig(), nil
	}
	return normalized, nil
}

// UpdateCheckInEngagementConfig 校验并保存互动配置。
func (s *CheckInService) UpdateCheckInEngagementConfig(ctx context.Context, cfg *CheckInEngagementConfig) (*CheckInEngagementConfig, error) {
	normalized, err := normalizeCheckInEngagementConfig(cfg)
	if err != nil {
		return nil, err
	}
	if s.settings != nil {
		raw, err := json.Marshal(normalized)
		if err != nil {
			return nil, err
		}
		if err := s.settings.Set(ctx, SettingKeyCheckInEngagementConfig, string(raw)); err != nil {
			return nil, err
		}
	}
	return normalized, nil
}
