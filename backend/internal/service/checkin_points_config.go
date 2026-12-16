package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// SettingKeyCheckInPointsConfig 是签到积分与兑换配置在 settings 表中的键（旧 checkin_config 不再读取）。
const SettingKeyCheckInPointsConfig = "checkin_points_config"

const (
	defaultCheckInDailyPointsMin = 50
	defaultCheckInDailyPointsMax = 100
	defaultCheckInPointsPerUnit  = 1000
	defaultCheckInMinRedeem      = 100
	defaultCheckInRedeemStep     = 100
)

// CheckInTierConfig 是后台可配置的连续签到档位（固定积分，不参与每日随机）。
type CheckInTierConfig struct {
	Day     int    `json:"day"`
	Points  int64  `json:"points"`
	LabelZh string `json:"label_zh"`
	LabelEn string `json:"label_en"`
}

// CheckInExchangeConfig 是积分兑换余额配置：PointsPerUnit 积分 = 1 单位余额。
type CheckInExchangeConfig struct {
	PointsPerUnit   int64 `json:"points_per_unit"`
	MinRedeemPoints int64 `json:"min_redeem_points"`
	StepPoints      int64 `json:"step_points"`
}

// CheckInConfig 是签到中心积分与兑换配置（默认：每日 50–100 随机、7 天 600、30 天 6000、1000 积分 = 余额 1.00）。
type CheckInConfig struct {
	DailyPointsMin int64                 `json:"daily_points_min"`
	DailyPointsMax int64                 `json:"daily_points_max"`
	Tiers          []CheckInTierConfig   `json:"tiers"`
	Exchange       CheckInExchangeConfig `json:"exchange"`
}

// DefaultCheckInConfig 返回默认积分配置（方案 A）。
func DefaultCheckInConfig() *CheckInConfig {
	return &CheckInConfig{
		DailyPointsMin: defaultCheckInDailyPointsMin,
		DailyPointsMax: defaultCheckInDailyPointsMax,
		Tiers: []CheckInTierConfig{
			{Day: 7, Points: 600, LabelZh: "连续 7 天", LabelEn: "7-day streak"},
			{Day: 30, Points: 6000, LabelZh: "连续 30 天", LabelEn: "30-day streak"},
		},
		Exchange: CheckInExchangeConfig{
			PointsPerUnit:   defaultCheckInPointsPerUnit,
			MinRedeemPoints: defaultCheckInMinRedeem,
			StepPoints:      defaultCheckInRedeemStep,
		},
	}
}

func normalizeCheckInConfig(cfg *CheckInConfig) (*CheckInConfig, error) {
	if cfg == nil {
		return nil, errors.New("签到配置不能为空")
	}
	if cfg.DailyPointsMin < 0 || cfg.DailyPointsMin > 100000 {
		return nil, errors.New("每日积分下限需在 0–100000 之间")
	}
	if cfg.DailyPointsMax < 0 || cfg.DailyPointsMax > 100000 {
		return nil, errors.New("每日积分上限需在 0–100000 之间")
	}
	if cfg.DailyPointsMin > cfg.DailyPointsMax {
		return nil, errors.New("每日积分下限不能大于上限")
	}
	if len(cfg.Tiers) == 0 || len(cfg.Tiers) > 10 {
		return nil, errors.New("签到档位需为 1–10 个")
	}

	seen := make(map[int]struct{}, len(cfg.Tiers))
	tiers := make([]CheckInTierConfig, 0, len(cfg.Tiers))
	for _, raw := range cfg.Tiers {
		tier := CheckInTierConfig{
			Day:     raw.Day,
			Points:  raw.Points,
			LabelZh: strings.TrimSpace(raw.LabelZh),
			LabelEn: strings.TrimSpace(raw.LabelEn),
		}
		if tier.Day < 1 || tier.Day > 3650 {
			return nil, fmt.Errorf("签到档位天数需在 1–3650 之间（当前 %d）", tier.Day)
		}
		if tier.Points < 0 || tier.Points > 10000000 {
			return nil, fmt.Errorf("档位积分需在 0–10000000 之间（第 %d 天）", tier.Day)
		}
		if tier.LabelZh == "" || tier.LabelEn == "" {
			return nil, errors.New("签到档位的中英文标签不能为空")
		}
		if _, exists := seen[tier.Day]; exists {
			return nil, fmt.Errorf("存在重复的签到档位天数: %d", tier.Day)
		}
		seen[tier.Day] = struct{}{}
		tiers = append(tiers, tier)
	}
	sort.Slice(tiers, func(i, j int) bool { return tiers[i].Day < tiers[j].Day })

	ex := cfg.Exchange
	if ex.StepPoints < 1 || ex.StepPoints > 100000 {
		return nil, errors.New("兑换步长需在 1–100000 积分之间")
	}
	if ex.PointsPerUnit < 1 || ex.PointsPerUnit > 1000000 {
		return nil, errors.New("兑换比例（多少积分兑换 1 余额）需在 1–1000000 之间")
	}
	if ex.PointsPerUnit%ex.StepPoints != 0 {
		return nil, errors.New("兑换比例必须能被兑换步长整除")
	}
	if ex.MinRedeemPoints < ex.StepPoints || ex.MinRedeemPoints > 10000000 {
		return nil, errors.New("最低兑换积分需不小于兑换步长且不超过 10000000")
	}
	if ex.MinRedeemPoints%ex.StepPoints != 0 {
		return nil, errors.New("最低兑换积分必须为兑换步长的整数倍")
	}

	return &CheckInConfig{
		DailyPointsMin: cfg.DailyPointsMin,
		DailyPointsMax: cfg.DailyPointsMax,
		Tiers:          tiers,
		Exchange:       ex,
	}, nil
}

// GetCheckInConfig 读取签到积分配置；未配置、旧配置或数据非法时回落默认值。
func (s *CheckInService) GetCheckInConfig(ctx context.Context) (*CheckInConfig, error) {
	if s.settings == nil {
		return DefaultCheckInConfig(), nil
	}
	raw, err := s.settings.GetValue(ctx, SettingKeyCheckInPointsConfig)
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

// UpdateCheckInConfig 校验并持久化签到积分配置。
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
		if err := s.settings.Set(ctx, SettingKeyCheckInPointsConfig, string(raw)); err != nil {
			return nil, err
		}
	}
	return normalized, nil
}

func milestoneFromTier(tier CheckInTierConfig) CheckInMilestone {
	return CheckInMilestone{
		Day:     tier.Day,
		Points:  tier.Points,
		LabelZh: tier.LabelZh,
		LabelEn: tier.LabelEn,
	}
}
