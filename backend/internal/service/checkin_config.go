package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// CheckInTierConfig 是后台可配置的单个签到档位。
type CheckInTierConfig struct {
	Day     int     `json:"day"`
	Reward  float64 `json:"reward"`
	LabelZh string  `json:"label_zh"`
	LabelEn string  `json:"label_en"`
}

// CheckInConfig 是签到中心的奖励配置。
type CheckInConfig struct {
	DailyReward float64             `json:"daily_reward"`
	Tiers       []CheckInTierConfig `json:"tiers"`
}

// DefaultCheckInConfig 返回与页面参考实现一致的默认档位。
func DefaultCheckInConfig() *CheckInConfig {
	return &CheckInConfig{
		DailyReward: 0.02,
		Tiers: []CheckInTierConfig{
			{Day: 1, Reward: 0.02, LabelZh: "首次签到", LabelEn: "First check-in"},
			{Day: 7, Reward: 0.62, LabelZh: "连续 7 天", LabelEn: "7-day streak"},
			{Day: 30, Reward: 6, LabelZh: "连续 30 天", LabelEn: "30-day streak"},
		},
	}
}

func normalizeCheckInConfig(cfg *CheckInConfig) (*CheckInConfig, error) {
	if cfg == nil {
		return nil, errors.New("check-in config is empty")
	}
	if cfg.DailyReward < 0 || cfg.DailyReward > 10000 {
		return nil, errors.New("daily reward out of range")
	}
	if len(cfg.Tiers) == 0 || len(cfg.Tiers) > 10 {
		return nil, errors.New("check-in tiers must contain 1 to 10 entries")
	}
	seen := make(map[int]struct{}, len(cfg.Tiers))
	for i := range cfg.Tiers {
		tier := &cfg.Tiers[i]
		if tier.Day < 1 || tier.Day > 3650 {
			return nil, errors.New("check-in tier day out of range")
		}
		if tier.Reward < 0 || tier.Reward > 100000 {
			return nil, errors.New("check-in tier reward out of range")
		}
		if _, exists := seen[tier.Day]; exists {
			return nil, fmt.Errorf("duplicate check-in tier day: %d", tier.Day)
		}
		seen[tier.Day] = struct{}{}
		if tier.LabelZh == "" || tier.LabelEn == "" {
			return nil, errors.New("check-in tier labels are required")
		}
	}
	sort.Slice(cfg.Tiers, func(i, j int) bool { return cfg.Tiers[i].Day < cfg.Tiers[j].Day })
	return cfg, nil
}

// GetCheckInConfig 读取后台配置；未配置或解析失败时返回默认值。
func (s *CheckInService) GetCheckInConfig(ctx context.Context) (*CheckInConfig, error) {
	if s.settings == nil {
		return DefaultCheckInConfig(), nil
	}
	raw, err := s.settings.GetValue(ctx, SettingKeyCheckInConfig)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return DefaultCheckInConfig(), nil
		}
		return nil, err
	}
	var cfg CheckInConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return DefaultCheckInConfig(), nil
	}
	normalized, err := normalizeCheckInConfig(&cfg)
	if err != nil {
		return DefaultCheckInConfig(), nil
	}
	return normalized, nil
}

// UpdateCheckInConfig 校验并持久化签到配置。
func (s *CheckInService) UpdateCheckInConfig(ctx context.Context, cfg *CheckInConfig) (*CheckInConfig, error) {
	normalized, err := normalizeCheckInConfig(cfg)
	if err != nil {
		return nil, err
	}
	if s.settings != nil {
		raw, err := json.Marshal(normalized)
		if err != nil {
			return nil, err
		}
		if err := s.settings.Set(ctx, SettingKeyCheckInConfig, string(raw)); err != nil {
			return nil, err
		}
	}
	return normalized, nil
}

func milestoneFromTier(tier CheckInTierConfig) CheckInMilestone {
	return CheckInMilestone{
		Day:     tier.Day,
		Reward:  tier.Reward,
		LabelZh: tier.LabelZh,
		LabelEn: tier.LabelEn,
	}
}

func checkInRewardForDay(day int, cfg *CheckInConfig) float64 {
	reward := cfg.DailyReward
	for _, tier := range cfg.Tiers {
		if day == tier.Day {
			reward = tier.Reward
		}
	}
	return reward
}
