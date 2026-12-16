package service

import (
	"context"
	"strings"
	"testing"
)

type stubSettingRepo struct {
	values map[string]string
}

func newStubSettingRepo() *stubSettingRepo {
	return &stubSettingRepo{values: make(map[string]string)}
}

func (r *stubSettingRepo) Get(_ context.Context, key string) (*Setting, error) {
	value, ok := r.values[key]
	if !ok {
		return nil, ErrSettingNotFound
	}
	return &Setting{Key: key, Value: value}, nil
}

func (r *stubSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	value, ok := r.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return value, nil
}

func (r *stubSettingRepo) Set(_ context.Context, key, value string) error {
	r.values[key] = value
	return nil
}

func (r *stubSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	result := make(map[string]string)
	for _, key := range keys {
		if value, ok := r.values[key]; ok {
			result[key] = value
		}
	}
	return result, nil
}

func (r *stubSettingRepo) SetMultiple(_ context.Context, settings map[string]string) error {
	for key, value := range settings {
		r.values[key] = value
	}
	return nil
}

func (r *stubSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	return r.values, nil
}

func (r *stubSettingRepo) Delete(_ context.Context, key string) error {
	delete(r.values, key)
	return nil
}

func TestCheckInDefaultPointsConfig(t *testing.T) {
	svc := NewCheckInService(newStubCheckInRepo(), nil, newStubSettingRepo(), nil)
	cfg, err := svc.GetCheckInConfig(context.Background())
	if err != nil {
		t.Fatalf("GetCheckInConfig: %v", err)
	}
	if cfg.DailyPointsMin != 50 || cfg.DailyPointsMax != 100 {
		t.Fatalf("unexpected daily range: %+v", cfg)
	}
	if len(cfg.Tiers) != 2 || cfg.Tiers[0].Day != 7 || cfg.Tiers[0].Points != 600 ||
		cfg.Tiers[1].Day != 30 || cfg.Tiers[1].Points != 6000 {
		t.Fatalf("unexpected default tiers: %+v", cfg.Tiers)
	}
	if cfg.Exchange.PointsPerUnit != 1000 || cfg.Exchange.MinRedeemPoints != 100 || cfg.Exchange.StepPoints != 100 {
		t.Fatalf("unexpected exchange config: %+v", cfg.Exchange)
	}
}

func TestCheckInCustomPointsConfig(t *testing.T) {
	ctx := context.Background()
	repo := newStubCheckInRepo()
	settings := newStubSettingRepo()
	svc := NewCheckInService(repo, nil, settings, nil)

	updated, err := svc.UpdateCheckInConfig(ctx, &CheckInConfig{
		DailyPointsMin: 60,
		DailyPointsMax: 80,
		Tiers: []CheckInTierConfig{
			{Day: 30, Points: 9000, LabelZh: "三十天", LabelEn: "30 days"},
			{Day: 7, Points: 500, LabelZh: "七天", LabelEn: "7 days"},
		},
		Exchange: CheckInExchangeConfig{PointsPerUnit: 2000, MinRedeemPoints: 200, StepPoints: 200},
	})
	if err != nil {
		t.Fatalf("UpdateCheckInConfig: %v", err)
	}
	if updated.Tiers[0].Day != 7 || updated.Tiers[1].Day != 30 {
		t.Fatalf("tiers not sorted: %+v", updated.Tiers)
	}
	if !strings.Contains(settings.values[SettingKeyCheckInPointsConfig], `"daily_points_min":60`) {
		t.Fatalf("config not persisted: %s", settings.values[SettingKeyCheckInPointsConfig])
	}

	reloaded, err := svc.GetCheckInConfig(ctx)
	if err != nil {
		t.Fatalf("GetCheckInConfig reload: %v", err)
	}
	if reloaded.DailyPointsMin != 60 || reloaded.DailyPointsMax != 80 || reloaded.Tiers[0].Points != 500 ||
		reloaded.Exchange.PointsPerUnit != 2000 || reloaded.Exchange.MinRedeemPoints != 200 {
		t.Fatalf("reloaded config mismatch: %+v", reloaded)
	}

	// 随机与兑换校验使用新配置。
	svc.rng = func(int64) (int64, error) { return 0, nil }
	status, err := svc.CheckIn(ctx, 7)
	if err != nil {
		t.Fatalf("CheckIn: %v", err)
	}
	if status.PointsAwarded != 60 || len(status.Milestones) != 2 || status.Milestones[0].Points != 500 {
		t.Fatalf("unexpected status with custom config: %+v", status)
	}
	repo.points[7] = 400
	result, err := svc.RedeemPoints(ctx, 7, 200)
	if err != nil {
		t.Fatalf("RedeemPoints: %v", err)
	}
	if result.AmountAdded != 0.1 || result.PointsBalance != 200 {
		t.Fatalf("unexpected redeem with custom rate: %+v", result)
	}
	if _, err := svc.RedeemPoints(ctx, 7, 100); err == nil {
		t.Fatalf("100 should be below custom min 200")
	}

	// 旧 key（checkin_config，余额口径）不再被读取，仍使用新的积分默认值。
	settings.values["checkin_config"] = `{"daily_reward":0.9,"tiers":[{"day":1,"reward":0.9,"label_zh":"旧","label_en":"old"}]}`
	legacySvc := NewCheckInService(repo, nil, settings, nil)
	legacyCfg, err := legacySvc.GetCheckInConfig(ctx)
	if err != nil {
		t.Fatalf("GetCheckInConfig legacy: %v", err)
	}
	// 此时 settings 里已有 checkin_points_config（上面 Update 写入），仍是新配置
	if legacyCfg.DailyPointsMin != 60 {
		t.Fatalf("old checkin_config key should not be read: %+v", legacyCfg)
	}
}

func TestCheckInPointsConfigValidation(t *testing.T) {
	svc := NewCheckInService(newStubCheckInRepo(), nil, newStubSettingRepo(), nil)
	base := func() *CheckInConfig {
		cfg := DefaultCheckInConfig()
		return cfg
	}
	cases := []struct {
		name   string
		mutate func(cfg *CheckInConfig)
	}{
		{"min>max", func(cfg *CheckInConfig) { cfg.DailyPointsMin = 200; cfg.DailyPointsMax = 100 }},
		{"max too large", func(cfg *CheckInConfig) { cfg.DailyPointsMax = 100001 }},
		{"no tiers", func(cfg *CheckInConfig) { cfg.Tiers = nil }},
		{"duplicate day", func(cfg *CheckInConfig) { cfg.Tiers = append(cfg.Tiers, cfg.Tiers[0]) }},
		{"empty label", func(cfg *CheckInConfig) { cfg.Tiers[0].LabelZh = " " }},
		{"tier points negative", func(cfg *CheckInConfig) { cfg.Tiers[0].Points = -1 }},
		{"ratio not divisible by step", func(cfg *CheckInConfig) { cfg.Exchange.PointsPerUnit = 1050; cfg.Exchange.StepPoints = 100 }},
		{"min below step", func(cfg *CheckInConfig) { cfg.Exchange.MinRedeemPoints = 50 }},
		{"min not multiple of step", func(cfg *CheckInConfig) { cfg.Exchange.MinRedeemPoints = 150 }},
		{"step zero", func(cfg *CheckInConfig) { cfg.Exchange.StepPoints = 0 }},
	}
	for _, tc := range cases {
		cfg := base()
		tc.mutate(cfg)
		if _, err := svc.UpdateCheckInConfig(context.Background(), cfg); err == nil {
			t.Fatalf("case %s: expected validation error", tc.name)
		}
	}
	if _, err := svc.UpdateCheckInConfig(context.Background(), nil); err == nil {
		t.Fatalf("nil config should fail")
	}
}
