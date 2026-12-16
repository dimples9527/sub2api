package service

import (
	"context"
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

func TestCheckInConfigDefaultAndCustomReward(t *testing.T) {
	ctx := context.Background()
	repo := newStubCheckInRepo()
	settings := newStubSettingRepo()
	svc := NewCheckInService(repo, nil, settings, nil)

	cfg, err := svc.GetCheckInConfig(ctx)
	if err != nil {
		t.Fatalf("GetCheckInConfig: %v", err)
	}
	if len(cfg.Tiers) != 3 || cfg.Tiers[0].LabelZh != "首次签到" {
		t.Fatalf("unexpected default config: %+v", cfg)
	}

	_, err = svc.UpdateCheckInConfig(ctx, &CheckInConfig{
		DailyReward: 0.5,
		Tiers: []CheckInTierConfig{
			{Day: 1, Reward: 0.5, LabelZh: "签到有礼", LabelEn: "Gift"},
		},
	})
	if err != nil {
		t.Fatalf("UpdateCheckInConfig: %v", err)
	}

	status, err := svc.CheckIn(ctx, 7)
	if err != nil {
		t.Fatalf("CheckIn: %v", err)
	}
	if len(status.Milestones) != 1 || status.Milestones[0].LabelEn != "Gift" {
		t.Fatalf("config not reflected in status: %+v", status.Milestones)
	}
	if repo.records[7][0].Reward != 0.5 {
		t.Fatalf("reward = %v, want configured 0.5", repo.records[7][0].Reward)
	}
}

func TestCheckInConfigRejectsDuplicateDays(t *testing.T) {
	svc := NewCheckInService(newStubCheckInRepo(), nil, newStubSettingRepo(), nil)
	_, err := svc.UpdateCheckInConfig(context.Background(), &CheckInConfig{
		Tiers: []CheckInTierConfig{
			{Day: 1, Reward: 0.02, LabelZh: "一", LabelEn: "one"},
			{Day: 1, Reward: 0.62, LabelZh: "二", LabelEn: "two"},
		},
	})
	if err == nil {
		t.Fatalf("expected validation error, got %v", err)
	}
}
