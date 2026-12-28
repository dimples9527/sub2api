//go:build unit

package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type scheduleRepoStub struct {
	ModelDegradationRepository

	groups map[int64]*ModelDegradationScheduleGroup
	keys   map[string]*ModelDegradationScheduleKey

	schedules []ModelDegradationSchedule
	due       []ModelDegradationSchedule

	createRunID int64
	createdRuns []*ModelDegradationRun
	finished    []*ModelDegradationRun

	claimResult   bool
	claimCalls    int
	claimNextRun  time.Time
	runtimeStatus string
	runtimeMsg    string

	hasActiveScheduled bool
	activeCalls        int

	listResults     []ModelDegradationRun
	reviewCounts    map[string]int
	reviewResults   map[int64]bool
	reviewStatuses  map[int64]string
	reviewNotes     map[int64]string
	reviewerIDs     map[int64]int64
	reviewCallCount int

	rounds       []ModelDegradationRound
	roundSeq     int64
	notified     map[int64]time.Time
	recentAlert  bool
	roundFilters map[int64]ModelDegradationRoundFilter
}

func newScheduleRepoStub() *scheduleRepoStub {
	return &scheduleRepoStub{
		groups:         map[int64]*ModelDegradationScheduleGroup{},
		keys:           map[string]*ModelDegradationScheduleKey{},
		reviewResults:  map[int64]bool{},
		reviewStatuses: map[int64]string{},
		reviewNotes:    map[int64]string{},
		reviewerIDs:    map[int64]int64{},
		notified:       map[int64]time.Time{},
	}
}

func scheduleKeyLookupKey(userID, groupID int64, name string) string {
	return strings.Join([]string{strconv.FormatInt(userID, 10), strconv.FormatInt(groupID, 10), name}, "|")
}

func (r *scheduleRepoStub) ListModelDegradationTaskPresets(context.Context) ([]ModelDegradationTaskPreset, error) {
	// 空列表让服务层回退内置默认题库。
	return nil, nil
}

func (r *scheduleRepoStub) ListModelDegradationSchedules(context.Context) ([]ModelDegradationSchedule, error) {
	return append([]ModelDegradationSchedule(nil), r.schedules...), nil
}

func (r *scheduleRepoStub) GetModelDegradationSchedule(_ context.Context, id int64) (*ModelDegradationSchedule, error) {
	for i := range r.schedules {
		if r.schedules[i].ID == id {
			copy := r.schedules[i]
			return &copy, nil
		}
	}
	return nil, nil
}

func (r *scheduleRepoStub) GetModelDegradationScheduleByGroup(_ context.Context, groupID int64) (*ModelDegradationSchedule, error) {
	for i := range r.schedules {
		if r.schedules[i].GroupID == groupID {
			copy := r.schedules[i]
			return &copy, nil
		}
	}
	return nil, nil
}

func (r *scheduleRepoStub) CreateModelDegradationSchedule(_ context.Context, schedule *ModelDegradationSchedule) error {
	schedule.ID = int64(len(r.schedules) + 1)
	schedule.CreatedAt = time.Unix(0, 0)
	schedule.UpdatedAt = time.Unix(0, 0)
	r.schedules = append(r.schedules, *schedule)
	return nil
}

func (r *scheduleRepoStub) UpdateModelDegradationSchedule(_ context.Context, schedule *ModelDegradationSchedule) error {
	for i := range r.schedules {
		if r.schedules[i].ID == schedule.ID {
			r.schedules[i] = *schedule
			return nil
		}
	}
	return ErrModelDegradationScheduleNotFound
}

func (r *scheduleRepoStub) DeleteModelDegradationSchedule(_ context.Context, id int64) error {
	for i := range r.schedules {
		if r.schedules[i].ID == id {
			r.schedules = append(r.schedules[:i], r.schedules[i+1:]...)
			return nil
		}
	}
	return nil
}

func (r *scheduleRepoStub) ListDueModelDegradationSchedules(context.Context, time.Time) ([]ModelDegradationSchedule, error) {
	return append([]ModelDegradationSchedule(nil), r.due...), nil
}

func (r *scheduleRepoStub) ClaimModelDegradationScheduleRun(_ context.Context, _ int64, _ time.Time, nextRunAt time.Time) (bool, error) {
	r.claimCalls++
	r.claimNextRun = nextRunAt
	return r.claimResult, nil
}

func (r *scheduleRepoStub) UpdateModelDegradationScheduleRuntime(_ context.Context, _ int64, status, message string, _ *time.Time) error {
	r.runtimeStatus = status
	r.runtimeMsg = message
	return nil
}

func (r *scheduleRepoStub) ResyncModelDegradationScheduleNextRun(context.Context, int64, time.Time) error {
	return nil
}

func (r *scheduleRepoStub) ListModelDegradationScheduleGroups(context.Context, int64) ([]ModelDegradationScheduleGroup, error) {
	out := make([]ModelDegradationScheduleGroup, 0, len(r.groups))
	for _, group := range r.groups {
		out = append(out, *group)
	}
	return out, nil
}

func (r *scheduleRepoStub) GetModelDegradationScheduleGroup(_ context.Context, groupID int64) (*ModelDegradationScheduleGroup, error) {
	group, ok := r.groups[groupID]
	if !ok {
		return nil, nil
	}
	copy := *group
	return &copy, nil
}

func (r *scheduleRepoStub) FindModelDegradationScheduleKey(_ context.Context, userID, groupID int64, name string) (*ModelDegradationScheduleKey, error) {
	key, ok := r.keys[scheduleKeyLookupKey(userID, groupID, name)]
	if !ok {
		return nil, nil
	}
	copy := *key
	return &copy, nil
}

func (r *scheduleRepoStub) CreateModelDegradationScheduleKey(_ context.Context, userID, groupID int64, name, key string) (*ModelDegradationScheduleKey, error) {
	created := &ModelDegradationScheduleKey{ID: int64(len(r.keys) + 1), Name: name, GroupID: groupID, Key: key}
	r.keys[scheduleKeyLookupKey(userID, groupID, name)] = created
	copy := *created
	return &copy, nil
}

func (r *scheduleRepoStub) MarkStaleRunsFailed(context.Context, int) error {
	return nil
}

func (r *scheduleRepoStub) HasActiveScheduledRun(context.Context, int64, int) (bool, error) {
	r.activeCalls++
	return r.hasActiveScheduled, nil
}

func (r *scheduleRepoStub) ListScheduledModelDegradationRuns(context.Context, ModelDegradationScheduledResultFilter) ([]ModelDegradationRun, error) {
	return append([]ModelDegradationRun(nil), r.listResults...), nil
}

func (r *scheduleRepoStub) CountScheduledModelDegradationRuns(context.Context) (map[string]int, error) {
	if r.reviewCounts == nil {
		return map[string]int{}, nil
	}
	copy := make(map[string]int, len(r.reviewCounts))
	for k, v := range r.reviewCounts {
		copy[k] = v
	}
	return copy, nil
}

func (r *scheduleRepoStub) ReviewScheduledModelDegradationRun(_ context.Context, runID int64, reviewStatus string, reviewerID int64, note string) (bool, error) {
	r.reviewCallCount++
	r.reviewStatuses[runID] = reviewStatus
	r.reviewNotes[runID] = note
	r.reviewerIDs[runID] = reviewerID
	return r.reviewResults[runID], nil
}

// CreateRun / FinishRun 被降智检测服务写入定时轮次时调用（嵌入接口不会自动转发，
// 因此显式实现需要的写入方法）。
func (r *scheduleRepoStub) CreateRun(_ context.Context, run *ModelDegradationRun) error {
	r.createRunID++
	run.ID = r.createRunID
	run.CreatedAt = time.Unix(1000+run.ID, 0)
	copy := *run
	r.createdRuns = append(r.createdRuns, &copy)
	return nil
}

func (r *scheduleRepoStub) FinishRun(ctx context.Context, run *ModelDegradationRun) error {
	r.finished = append(r.finished, run)
	if run.CompletedAt == nil {
		now := time.Unix(2000, 0)
		run.CompletedAt = &now
	}
	for i := range r.createdRuns {
		if r.createdRuns[i].ID == run.ID {
			copy := *run
			r.createdRuns[i] = &copy
			break
		}
	}
	if run.RoundID != nil {
		_ = r.RecomputeModelDegradationRound(ctx, *run.RoundID)
	}
	return nil
}

// ---------- 定时批次桩实现 ----------

func (r *scheduleRepoStub) CreateModelDegradationRound(_ context.Context, round *ModelDegradationRound) error {
	r.roundSeq++
	round.ID = r.roundSeq
	round.CreatedAt = time.Unix(3000+r.roundSeq, 0)
	if round.LastAttemptAt.IsZero() {
		round.LastAttemptAt = round.CreatedAt
	}
	if round.RepeatCount <= 0 {
		round.RepeatCount = 1
	}
	copy := *round
	r.rounds = append(r.rounds, copy)
	return nil
}

func (r *scheduleRepoStub) RecordModelDegradationConfigFailureRound(_ context.Context, round *ModelDegradationRound) error {
	var latestIdx = -1
	for i := range r.rounds {
		if r.rounds[i].ScheduleID != round.ScheduleID {
			continue
		}
		if latestIdx == -1 || r.rounds[i].CreatedAt.After(r.rounds[latestIdx].CreatedAt) ||
			(r.rounds[i].CreatedAt.Equal(r.rounds[latestIdx].CreatedAt) && r.rounds[i].ID > r.rounds[latestIdx].ID) {
			latestIdx = i
		}
	}
	if latestIdx >= 0 && r.rounds[latestIdx].Status == ModelDegradationRoundStatusFailed &&
		strings.HasPrefix(r.rounds[latestIdx].ErrorCategory, "config_") {
		latest := &r.rounds[latestIdx]
		latest.Status = ModelDegradationRoundStatusFailed
		latest.TotalModels = round.TotalModels
		latest.SuccessModels = 0
		latest.FailedModels = round.TotalModels
		latest.ErrorCategory = round.ErrorCategory
		latest.ErrorMessage = round.ErrorMessage
		latest.RepeatCount++
		latest.LastAttemptAt = time.Now()
		latest.CreatedAt = latest.LastAttemptAt
		*round = *latest
		return nil
	}
	r.roundSeq++
	round.ID = r.roundSeq
	round.Status = ModelDegradationRoundStatusFailed
	round.TotalModels = round.TotalModels
	round.SuccessModels = 0
	round.FailedModels = round.TotalModels
	round.RepeatCount = 1
	round.CreatedAt = time.Unix(3000+r.roundSeq, 0)
	if round.LastAttemptAt.IsZero() {
		round.LastAttemptAt = round.CreatedAt
	}
	copy := *round
	r.rounds = append(r.rounds, copy)
	return nil
}

func (r *scheduleRepoStub) GetModelDegradationRound(_ context.Context, id int64) (*ModelDegradationRound, error) {
	for i := range r.rounds {
		if r.rounds[i].ID == id {
			copy := r.rounds[i]
			runs, _ := r.ListModelDegradationRoundRuns(context.Background(), id, "", "")
			copy.Runs = runs
			return &copy, nil
		}
	}
	return nil, nil
}

func (r *scheduleRepoStub) GetLatestModelDegradationRound(_ context.Context, scheduleID int64) (*ModelDegradationRound, error) {
	var latest *ModelDegradationRound
	for i := range r.rounds {
		if r.rounds[i].ScheduleID != scheduleID {
			continue
		}
		if latest == nil || r.rounds[i].CreatedAt.After(latest.CreatedAt) ||
			(r.rounds[i].CreatedAt.Equal(latest.CreatedAt) && r.rounds[i].ID > latest.ID) {
			copy := r.rounds[i]
			latest = &copy
		}
	}
	return latest, nil
}

func (r *scheduleRepoStub) RecomputeModelDegradationRound(_ context.Context, roundID int64) error {
	var success, failed, running int
	for _, run := range r.createdRuns {
		if run.RoundID == nil || *run.RoundID != roundID {
			continue
		}
		switch {
		case run.Status == ModelDegradationStatusRunning:
			running++
		case run.Status == ModelDegradationStatusCompleted && run.RenderVerdict != "" && run.RenderVerdict != "unknown":
			success++
		default:
			failed++
		}
	}
	if success+failed+running == 0 {
		return nil
	}
	for i := range r.rounds {
		if r.rounds[i].ID != roundID {
			continue
		}
		round := &r.rounds[i]
		round.SuccessModels = success
		round.FailedModels = failed
		if round.TotalModels < success+failed+running {
			round.TotalModels = success + failed + running
		}
		switch {
		case running > 0:
			round.Status = ModelDegradationRoundStatusRunning
		case failed == 0 && success > 0:
			round.Status = ModelDegradationRoundStatusSuccess
		case success == 0:
			round.Status = ModelDegradationRoundStatusFailed
		default:
			round.Status = ModelDegradationRoundStatusPartialFailed
		}
		if running == 0 && round.CompletedAt == nil {
			now := time.Unix(4000, 0)
			round.CompletedAt = &now
		}
	}
	return nil
}

func (r *scheduleRepoStub) ListScheduledModelDegradationRounds(_ context.Context, filter ModelDegradationRoundFilter) ([]ModelDegradationRound, error) {
	out := make([]ModelDegradationRound, 0, len(r.rounds))
	for i := len(r.rounds) - 1; i >= 0; i-- {
		round := r.rounds[i]
		if filter.GroupID != nil && round.GroupID != *filter.GroupID {
			continue
		}
		if filter.Status != "" && round.Status != filter.Status {
			continue
		}
		runs, _ := r.ListModelDegradationRoundRuns(context.Background(), round.ID, filter.ReviewStatus, filter.ModelID)
		if filter.ReviewStatus != "" && len(runs) == 0 &&
			!(filter.ReviewStatus == ModelDegradationReviewPending && strings.HasPrefix(round.ErrorCategory, "config_")) {
			continue
		}
		if filter.ModelID != "" && len(runs) == 0 {
			continue
		}
		round.Runs = runs
		out = append(out, round)
	}
	return out, nil
}

func (r *scheduleRepoStub) ListModelDegradationRoundRuns(_ context.Context, roundID int64, reviewStatus, modelID string) ([]ModelDegradationRun, error) {
	runs := make([]ModelDegradationRun, 0, 8)
	for _, run := range r.createdRuns {
		if run.RoundID == nil || *run.RoundID != roundID {
			continue
		}
		if reviewStatus != "" && run.ReviewStatus != reviewStatus {
			continue
		}
		if modelID != "" && run.ModelID != modelID {
			continue
		}
		runs = append(runs, *run)
	}
	return runs, nil
}

func (r *scheduleRepoStub) ListUnnotifiedModelDegradationRounds(_ context.Context, limit int) ([]ModelDegradationRound, error) {
	out := make([]ModelDegradationRound, 0, len(r.rounds))
	for i := range r.rounds {
		round := r.rounds[i]
		if round.NotifiedAt != nil {
			continue
		}
		if round.Status != ModelDegradationRoundStatusFailed && round.Status != ModelDegradationRoundStatusPartialFailed {
			continue
		}
		out = append(out, round)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (r *scheduleRepoStub) MarkModelDegradationRoundNotified(_ context.Context, roundID int64, notifiedAt time.Time, alertSent bool) error {
	if r.notified == nil {
		r.notified = map[int64]time.Time{}
	}
	for i := range r.rounds {
		if r.rounds[i].ID == roundID {
			t := notifiedAt
			r.rounds[i].NotifiedAt = &t
			if alertSent {
				r.notified[roundID] = t
				r.rounds[i].AlertedAt = &t
			}
		}
	}
	return nil
}

func (r *scheduleRepoStub) HasRecentModelDegradationRoundAlert(_ context.Context, scheduleID int64, since time.Time) (bool, error) {
	if r.recentAlert {
		return true, nil
	}
	for i := range r.rounds {
		if r.rounds[i].ScheduleID == scheduleID && r.rounds[i].AlertedAt != nil && r.rounds[i].AlertedAt.After(since) {
			return true, nil
		}
	}
	return false, nil
}

func (r *scheduleRepoStub) PreviousRoundHadFailures(_ context.Context, round *ModelDegradationRound) (bool, error) {
	var latest *ModelDegradationRound
	for i := range r.rounds {
		candidate := &r.rounds[i]
		if candidate.ScheduleID != round.ScheduleID || candidate.ID == round.ID || candidate.Status == ModelDegradationRoundStatusRunning {
			continue
		}
		if candidate.CreatedAt.After(round.CreatedAt) || (candidate.CreatedAt.Equal(round.CreatedAt) && candidate.ID >= round.ID) {
			continue
		}
		if latest == nil || candidate.CreatedAt.After(latest.CreatedAt) ||
			(candidate.CreatedAt.Equal(latest.CreatedAt) && candidate.ID > latest.ID) {
			latest = candidate
		}
	}
	return latest != nil && latest.FailedModels > 0, nil
}

func (r *scheduleRepoStub) DeleteRoundsOlderThan(context.Context, time.Time) error {
	return nil
}

type scheduleSettingRepoStub struct {
	SettingRepository
	values map[string]string
}

func (r *scheduleSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	value, ok := r.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return value, nil
}

type keyServiceStub struct {
	generated []string
	invalid   []string
	nextKey   string
}

func (s *keyServiceStub) GenerateKey() (string, error) {
	if s.nextKey != "" {
		return s.nextKey, nil
	}
	key := "sk-generated-key"
	s.generated = append(s.generated, key)
	return key, nil
}

func (s *keyServiceStub) InvalidateAuthCacheByKey(_ context.Context, key string) {
	s.invalid = append(s.invalid, key)
}

func TestModelDegradationScheduleCronUsesShanghaiTimezone(t *testing.T) {
	schedule, expr, err := parseModelDegradationScheduleCron("0 7 * * *")
	require.NoError(t, err)
	require.Equal(t, "0 7 * * *", expr)

	// 2026-12-14 22:30 UTC = 2026-12-15 06:30 Asia/Shanghai
	now := time.Date(2026, 12, 14, 22, 30, 0, 0, time.UTC)
	next := nextModelDegradationScheduleRun(schedule, now).In(modelDegradationScheduleLocation)
	require.Equal(t, 2026, next.Year())
	require.Equal(t, time.December, next.Month())
	require.Equal(t, 15, next.Day())
	require.Equal(t, 7, next.Hour())
	require.Equal(t, 0, next.Minute())

	_, _, err = parseModelDegradationScheduleCron("")
	require.Error(t, err)
	_, _, err = parseModelDegradationScheduleCron("not a cron")
	require.Error(t, err)
}

func TestModelDegradationScheduleCreateValidatesKeyAndComputesNextRun(t *testing.T) {
	repo := newScheduleRepoStub()
	repo.groups[7] = &ModelDegradationScheduleGroup{
		GroupID: 7, GroupName: "主力组", Platform: "openai", Status: "active", KeyReady: true,
	}
	repo.keys[scheduleKeyLookupKey(1, 7, "主力组")] = &ModelDegradationScheduleKey{
		ID: 3, Name: "主力组", GroupID: 7, Key: "sk-group",
	}
	audit := NewModelDegradationService(repo)
	t.Setenv("TZ", "UTC")
	svc := NewModelDegradationScheduleService(repo, audit, &keyServiceStub{}, &scheduleSettingRepoStub{}, nil)
	fixedNow := time.Date(2026, 12, 15, 6, 30, 0, 0, modelDegradationScheduleLocation)
	svc.now = func() time.Time { return fixedNow }

	created, err := svc.CreateSchedule(context.Background(), 1, ModelDegradationScheduleInput{
		GroupID:  7,
		Enabled:  true,
		CronExpr: "0 7 * * *",
		ModelIDs: []string{" gpt-5 ", "gpt-5", "gpt-5-mini"},
		Protocol: "",
		Scene:    "海边木栈道",
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), created.ID)
	require.Equal(t, "主力组", created.GroupName)
	require.True(t, created.KeyReady)
	require.Equal(t, []string{"gpt-5", "gpt-5-mini"}, created.ModelIDs)
	require.Equal(t, ModelDegradationProtocolChatCompletions, created.Protocol)
	require.Equal(t, int(modelDegradationRenderTaskTimeout/time.Second), created.RenderTimeoutSeconds)
	require.Equal(t, "海边木栈道", created.Scene)
	require.NotNil(t, created.NextRunAt)
	nextLocal := created.NextRunAt.In(modelDegradationScheduleLocation)
	require.Equal(t, 7, nextLocal.Hour())
	require.Equal(t, 0, nextLocal.Minute())

	// 同一分组不允许重复配置。
	_, err = svc.CreateSchedule(context.Background(), 1, ModelDegradationScheduleInput{
		GroupID: 7, Enabled: true, CronExpr: "0 7 * * *", ModelIDs: []string{"gpt-5"},
	})
	require.ErrorIs(t, err, ErrModelDegradationScheduleGroupExists)

	// 没有同名可用密钥时分组建配置被拒绝。
	repo.keys = map[string]*ModelDegradationScheduleKey{}
	repo.schedules = nil
	_, err = svc.CreateSchedule(context.Background(), 1, ModelDegradationScheduleInput{
		GroupID: 7, Enabled: true, CronExpr: "0 7 * * *", ModelIDs: []string{"gpt-5"},
	})
	require.ErrorIs(t, err, ErrModelDegradationScheduleKeyMissing)

	// 空模型、非法 cron 都会被拒绝。
	repo.keys[scheduleKeyLookupKey(1, 7, "主力组")] = &ModelDegradationScheduleKey{ID: 3, Key: "sk-group"}
	_, err = svc.CreateSchedule(context.Background(), 1, ModelDegradationScheduleInput{
		GroupID: 7, Enabled: true, CronExpr: "0 7 * * *", ModelIDs: []string{" "},
	})
	require.Error(t, err)
	_, err = svc.CreateSchedule(context.Background(), 1, ModelDegradationScheduleInput{
		GroupID: 7, Enabled: true, CronExpr: "bad cron", ModelIDs: []string{"gpt-5"},
	})
	require.Error(t, err)
}

func TestModelDegradationScheduleCreateGroupKeyReusesExisting(t *testing.T) {
	repo := newScheduleRepoStub()
	repo.groups[9] = &ModelDegradationScheduleGroup{
		GroupID: 9, GroupName: "试验组", Platform: "anthropic", Status: "active",
	}
	keyGen := &keyServiceStub{}
	svc := NewModelDegradationScheduleService(repo, NewModelDegradationService(repo), keyGen, &scheduleSettingRepoStub{}, nil)

	created, isNew, err := svc.CreateGroupScheduleKey(context.Background(), 2, 9)
	require.NoError(t, err)
	require.True(t, isNew)
	require.Equal(t, "试验组", created.Name)
	require.Equal(t, int64(9), created.GroupID)
	require.Equal(t, "sk-generated-key", created.Key)
	require.Len(t, keyGen.invalid, 1)

	again, isNew, err := svc.CreateGroupScheduleKey(context.Background(), 2, 9)
	require.NoError(t, err)
	require.False(t, isNew)
	require.Equal(t, created.ID, again.ID)
	require.Len(t, keyGen.invalid, 1, "已有同名密钥时不应再次生成")

	_, _, err = svc.CreateGroupScheduleKey(context.Background(), 2, 999)
	require.ErrorIs(t, err, ErrModelDegradationScheduleGroupNotFound)
}

func TestModelDegradationScheduledBaseURLAllowsPlatformPrivateAddress(t *testing.T) {
	validated, err := validateModelDegradationScheduledBaseURL(" http://127.0.0.1:8080/v1/ ")
	require.NoError(t, err)
	require.Equal(t, "http://127.0.0.1:8080/v1", validated)

	validated, err = validateModelDegradationScheduledBaseURL("https://gateway.internal.local")
	require.NoError(t, err)
	require.Equal(t, "https://gateway.internal.local", validated)

	_, err = validateModelDegradationScheduledBaseURL("   ")
	require.Error(t, err)
	_, err = validateModelDegradationScheduledBaseURL("ftp://gateway.internal.local")
	require.Error(t, err)
}

func TestModelDegradationScheduleRunDueDispatchesOneRunPerModel(t *testing.T) {
	repo := newScheduleRepoStub()
	now := time.Date(2026, 12, 15, 7, 0, 0, 0, modelDegradationScheduleLocation)
	repo.due = []ModelDegradationSchedule{{
		ID: 11, GroupID: 7, GroupName: "主力组", Enabled: true, CronExpr: "0 7 * * *",
		ModelIDs: []string{"m1", "m2"}, Protocol: "responses", ReasoningEffort: "medium",
		RenderTimeoutSeconds: 900, MaxOutputTokens: 0, Scene: "海边木栈道",
		CreatedBy: 5, NextRunAt: &now,
	}}
	repo.keys[scheduleKeyLookupKey(5, 7, "主力组")] = &ModelDegradationScheduleKey{
		ID: 1, Name: "主力组", GroupID: 7, Key: "sk-live",
	}
	repo.claimResult = true
	settings := &scheduleSettingRepoStub{values: map[string]string{SettingKeyAPIBaseURL: "http://127.0.0.1:8080/v1"}}
	audit := NewModelDegradationService(repo)
	type launched struct {
		run   *ModelDegradationRun
		input ModelDegradationInput
	}
	var launches []launched
	audit.startAsync = func(run *ModelDegradationRun, input ModelDegradationInput) {
		launches = append(launches, launched{run: run, input: input})
	}
	svc := NewModelDegradationScheduleService(repo, audit, &keyServiceStub{}, settings, nil)
	svc.now = func() time.Time { return now }

	require.NoError(t, svc.RunDue(context.Background(), now))

	require.Equal(t, 1, repo.claimCalls)
	nextLocal := repo.claimNextRun.In(modelDegradationScheduleLocation)
	require.Equal(t, 16, nextLocal.Day())
	require.Equal(t, 7, nextLocal.Hour())

	require.Len(t, launches, 2)
	require.Len(t, repo.createdRuns, 2)
	for i, launch := range launches {
		require.Equal(t, ModelDegradationTriggerScheduled, launch.run.TriggerSource)
		require.Equal(t, ModelDegradationReviewPending, launch.run.ReviewStatus)
		require.NotNil(t, launch.run.GroupID)
		require.Equal(t, int64(7), *launch.run.GroupID)
		require.Equal(t, "主力组", launch.run.GroupName)
		require.NotNil(t, launch.run.ScheduleID)
		require.Equal(t, int64(11), *launch.run.ScheduleID)
		require.NotNil(t, launch.run.RoundID)
		require.Equal(t, int64(1), *launch.run.RoundID)
		require.Equal(t, int64(5), launch.run.UserID)
		require.Equal(t, "sk-live", launch.input.APIKey)
		require.Equal(t, "http://127.0.0.1:8080/v1", launch.input.BaseURL)
		require.Equal(t, "海边木栈道", launch.input.Questions[0].Scene)
		require.Len(t, launch.input.Questions, 1, "定时任务只跑鹈鹕生成题")
		require.Equal(t, ModelDegradationTaskRender, launch.input.Questions[0].TaskType)
		require.Equal(t, modelDegradationRenderKey, launch.input.Questions[0].Key)
		require.Contains(t, launch.input.Questions[0].Prompt, "本次场景：海边木栈道")
		require.Equal(t, []string{"m1", "m2"}[i], launch.run.ModelID)
	}
	require.Equal(t, ModelDegradationScheduleStatusTriggered, repo.runtimeStatus)
	require.Contains(t, repo.runtimeMsg, "已触发 2 个模型的鹈鹕测试")
}

func TestModelDegradationScheduleRunDueSkipsWhenPreviousRoundRunning(t *testing.T) {
	repo := newScheduleRepoStub()
	now := time.Date(2026, 12, 15, 7, 0, 0, 0, modelDegradationScheduleLocation)
	repo.due = []ModelDegradationSchedule{{
		ID: 11, GroupID: 7, GroupName: "主力组", Enabled: true, CronExpr: "0 7 * * *",
		ModelIDs: []string{"m1"}, CreatedBy: 5, NextRunAt: &now,
	}}
	repo.hasActiveScheduled = true
	repo.claimResult = true
	audit := NewModelDegradationService(repo)
	calls := 0
	audit.startAsync = func(*ModelDegradationRun, ModelDegradationInput) { calls++ }
	svc := NewModelDegradationScheduleService(repo, audit, &keyServiceStub{}, &scheduleSettingRepoStub{}, nil)
	svc.now = func() time.Time { return now }

	require.NoError(t, svc.RunDue(context.Background(), now))
	require.Equal(t, 0, calls)
	require.Empty(t, repo.createdRuns)
	require.Equal(t, ModelDegradationScheduleStatusSkipped, repo.runtimeStatus)
	require.Contains(t, repo.runtimeMsg, "上一轮检测仍在执行")
}

func TestModelDegradationScheduleRunDueRecordsFailureWhenKeyMissing(t *testing.T) {
	repo := newScheduleRepoStub()
	now := time.Date(2026, 12, 15, 7, 0, 0, 0, modelDegradationScheduleLocation)
	repo.due = []ModelDegradationSchedule{{
		ID: 11, GroupID: 7, GroupName: "主力组", Enabled: true, CronExpr: "0 7 * * *",
		ModelIDs: []string{"m1", "m2"}, Protocol: "responses", RenderTimeoutSeconds: 900,
		CreatedBy: 5, NextRunAt: &now,
	}}
	repo.claimResult = true
	settings := &scheduleSettingRepoStub{values: map[string]string{SettingKeyAPIBaseURL: "http://127.0.0.1:8080/v1"}}
	audit := NewModelDegradationService(repo)
	calls := 0
	audit.startAsync = func(*ModelDegradationRun, ModelDegradationInput) { calls++ }
	svc := NewModelDegradationScheduleService(repo, audit, &keyServiceStub{}, settings, nil)
	svc.now = func() time.Time { return now }

	require.NoError(t, svc.RunDue(context.Background(), now))
	require.Equal(t, 0, calls)
	// 配置未就绪不再逐模型写失败结果，只记录一条失败批次。
	require.Empty(t, repo.createdRuns)
	require.Len(t, repo.rounds, 1)
	round := repo.rounds[0]
	require.Equal(t, ModelDegradationRoundStatusFailed, round.Status)
	require.Equal(t, ModelDegradationFailureConfigKey, round.ErrorCategory)
	require.Equal(t, 2, round.TotalModels)
	require.Equal(t, 2, round.FailedModels)
	require.Contains(t, round.ErrorMessage, "同名可用密钥")
	require.Equal(t, ModelDegradationScheduleStatusFailed, repo.runtimeStatus)
	require.Contains(t, repo.runtimeMsg, "配置未就绪")

	// 同一配置问题再次触发时复用同一批次，不堆积新记录。
	require.NoError(t, svc.RunDue(context.Background(), now))
	require.Len(t, repo.rounds, 1)
	require.Equal(t, 2, repo.rounds[0].RepeatCount)
	require.Contains(t, repo.runtimeMsg, "已连续 2 次")
}

func TestModelDegradationScheduleRunDueRecordsFailureWhenGatewayMissing(t *testing.T) {
	repo := newScheduleRepoStub()
	now := time.Date(2026, 12, 15, 7, 0, 0, 0, modelDegradationScheduleLocation)
	repo.due = []ModelDegradationSchedule{{
		ID: 11, GroupID: 7, GroupName: "主力组", Enabled: true, CronExpr: "0 7 * * *",
		ModelIDs: []string{"m1"}, Protocol: "responses", RenderTimeoutSeconds: 900,
		CreatedBy: 5, NextRunAt: &now,
	}}
	repo.keys[scheduleKeyLookupKey(5, 7, "主力组")] = &ModelDegradationScheduleKey{
		ID: 1, Name: "主力组", GroupID: 7, Key: "sk-live",
	}
	repo.claimResult = true
	audit := NewModelDegradationService(repo)
	calls := 0
	audit.startAsync = func(*ModelDegradationRun, ModelDegradationInput) { calls++ }
	svc := NewModelDegradationScheduleService(repo, audit, &keyServiceStub{}, &scheduleSettingRepoStub{}, nil)
	svc.now = func() time.Time { return now }

	require.NoError(t, svc.RunDue(context.Background(), now))
	require.Equal(t, 0, calls)
	require.Empty(t, repo.createdRuns)
	require.Len(t, repo.rounds, 1)
	require.Equal(t, ModelDegradationFailureConfigGateway, repo.rounds[0].ErrorCategory)
	require.Contains(t, repo.rounds[0].ErrorMessage, "API Base URL")
	require.Equal(t, ModelDegradationScheduleStatusFailed, repo.runtimeStatus)
}

func TestModelDegradationScheduleRunNowRejectsWhenRoundRunning(t *testing.T) {
	repo := newScheduleRepoStub()
	now := time.Date(2026, 12, 15, 7, 0, 0, 0, modelDegradationScheduleLocation)
	repo.schedules = []ModelDegradationSchedule{{
		ID: 11, GroupID: 7, GroupName: "主力组", Enabled: true, CronExpr: "0 7 * * *",
		ModelIDs: []string{"m1"}, CreatedBy: 5,
	}}
	repo.hasActiveScheduled = true
	svc := NewModelDegradationScheduleService(repo, NewModelDegradationService(repo), &keyServiceStub{}, &scheduleSettingRepoStub{}, nil)
	svc.now = func() time.Time { return now }

	_, err := svc.RunNow(context.Background(), 11)
	require.ErrorIs(t, err, ErrModelDegradationScheduledRunInProgress)
	require.Equal(t, "", repo.runtimeStatus)
}

func TestModelDegradationScheduleReviewResults(t *testing.T) {
	repo := newScheduleRepoStub()
	svc := NewModelDegradationScheduleService(repo, NewModelDegradationService(repo), &keyServiceStub{}, &scheduleSettingRepoStub{}, nil)

	_, err := svc.ReviewScheduledResults(context.Background(), 1, []int64{1}, "bad", "")
	require.ErrorIs(t, err, ErrModelDegradationReviewInvalidAction)
	_, err = svc.ReviewScheduledResults(context.Background(), 1, nil, "approve", "")
	require.Error(t, err)

	repo.reviewResults[1] = true
	repo.reviewResults[2] = true
	updated, err := svc.ReviewScheduledResults(context.Background(), 9, []int64{1, 2}, "approve", " 通过 ")
	require.NoError(t, err)
	require.Equal(t, 2, updated)
	require.Equal(t, ModelDegradationReviewApproved, repo.reviewStatuses[1])
	require.Equal(t, "通过", repo.reviewNotes[1])
	require.Equal(t, int64(9), repo.reviewerIDs[1])

	repo.reviewResults[3] = false
	_, err = svc.ReviewScheduledResults(context.Background(), 9, []int64{3}, "reject", " 失败不可通过 ")
	require.ErrorIs(t, err, ErrModelDegradationReviewNoRunnable)
	require.Equal(t, ModelDegradationReviewRejected, repo.reviewStatuses[3])
	require.Equal(t, "失败不可通过", repo.reviewNotes[3])
}

func TestModelDegradationScheduledResultsCountsIncludeTotal(t *testing.T) {
	repo := newScheduleRepoStub()
	repo.listResults = []ModelDegradationRun{{ID: 1}, {ID: 2}}
	repo.reviewCounts = map[string]int{
		ModelDegradationReviewPending:  2,
		ModelDegradationReviewApproved: 1,
		ModelDegradationReviewRejected: 1,
	}
	svc := NewModelDegradationScheduleService(repo, NewModelDegradationService(repo), &keyServiceStub{}, &scheduleSettingRepoStub{}, nil)
	runs, counts, err := svc.ListScheduledResults(context.Background(), ModelDegradationScheduledResultFilter{ReviewStatus: "pending"})
	require.NoError(t, err)
	require.Len(t, runs, 2)
	require.Equal(t, 4, counts["total"])
	require.Equal(t, 2, counts[ModelDegradationReviewPending])
}

func TestModelDegradationScheduleUpdatePreservesCreatorKeyOwner(t *testing.T) {
	repo := newScheduleRepoStub()
	repo.groups[7] = &ModelDegradationScheduleGroup{GroupID: 7, GroupName: "主力组", Status: "active"}
	// 配置创建人是 5 号管理员，由 5 号名下的同名密钥通过校验；换成别的管理员编辑也应沿用创建人。
	repo.keys[scheduleKeyLookupKey(5, 7, "主力组")] = &ModelDegradationScheduleKey{ID: 1, Key: "sk-owner"}
	repo.schedules = []ModelDegradationSchedule{{
		ID: 11, GroupID: 7, GroupName: "主力组", Enabled: true, CronExpr: "0 7 * * *",
		ModelIDs: []string{"m1"}, Protocol: "responses", RenderTimeoutSeconds: 900, CreatedBy: 5,
	}}
	svc := NewModelDegradationScheduleService(repo, NewModelDegradationService(repo), &keyServiceStub{}, &scheduleSettingRepoStub{}, nil)
	fixedNow := time.Date(2026, 12, 15, 8, 0, 0, 0, modelDegradationScheduleLocation)
	svc.now = func() time.Time { return fixedNow }

	updated, err := svc.UpdateSchedule(context.Background(), 11, ModelDegradationScheduleInput{
		GroupID: 7, Enabled: false, CronExpr: "30 6 * * *", ModelIDs: []string{"m1", "m2"}, Protocol: "responses",
	})
	require.NoError(t, err)
	require.False(t, updated.Enabled)
	require.Nil(t, updated.NextRunAt)
	require.Equal(t, []string{"m1", "m2"}, updated.ModelIDs)
	require.Equal(t, int64(5), updated.CreatedBy)
	require.True(t, updated.KeyReady)

	_, err = svc.UpdateSchedule(context.Background(), 999, ModelDegradationScheduleInput{
		CronExpr: "0 7 * * *", ModelIDs: []string{"m1"},
	})
	require.True(t, errors.Is(err, ErrModelDegradationScheduleNotFound))
}

func TestModelDegradationScheduleTaskSelectionValidatesAgainstPresets(t *testing.T) {
	repo := newScheduleRepoStub()
	repo.groups[7] = &ModelDegradationScheduleGroup{GroupID: 7, GroupName: "主力组", Status: "active"}
	repo.keys[scheduleKeyLookupKey(1, 7, "主力组")] = &ModelDegradationScheduleKey{ID: 1, Key: "sk-owner"}
	svc := NewModelDegradationScheduleService(repo, NewModelDegradationService(repo), &keyServiceStub{}, &scheduleSettingRepoStub{}, nil)
	base := func() ModelDegradationScheduleInput {
		return ModelDegradationScheduleInput{
			GroupID: 7, Enabled: true, CronExpr: "0 7 * * *",
			ModelIDs: []string{"m1"}, Protocol: "responses",
		}
	}

	// 选中逻辑题：场景自动清空，逻辑题期望答案来自题库。
	logicInput := base()
	logicInput.TaskType = ModelDegradationTaskLogic
	logicInput.TaskKey = "candy-shape-flavor"
	logicInput.Scene = "海边木栈道"
	created, err := svc.CreateSchedule(context.Background(), 1, logicInput)
	require.NoError(t, err)
	require.Equal(t, ModelDegradationTaskLogic, created.TaskType)
	require.Equal(t, "candy-shape-flavor", created.TaskKey)
	require.Empty(t, created.Scene)

	// 改为生成题并带合法场景。
	renderInput := base()
	renderInput.TaskType = ModelDegradationTaskRender
	renderInput.TaskKey = modelDegradationRenderKey
	renderInput.Scene = "秋日林道"
	updated, err := svc.UpdateSchedule(context.Background(), created.ID, renderInput)
	require.NoError(t, err)
	require.Equal(t, ModelDegradationTaskRender, updated.TaskType)
	require.Equal(t, modelDegradationRenderKey, updated.TaskKey)
	require.Equal(t, "秋日林道", updated.Scene)

	invalid := []struct {
		name     string
		taskType string
		taskKey  string
		scene    string
	}{
		{"仅填题型", ModelDegradationTaskRender, "", ""},
		{"仅填题目", "", modelDegradationRenderKey, ""},
		{"非法题型", "custom", "anything", ""},
		{"不存在的生成题", ModelDegradationTaskRender, "missing", ""},
		{"不存在的逻辑题", ModelDegradationTaskLogic, "missing", ""},
		{"场景不在所选生成题场景池", ModelDegradationTaskRender, modelDegradationRenderKey, "不存在的场景"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			input := base()
			input.TaskType = tc.taskType
			input.TaskKey = tc.taskKey
			input.Scene = tc.scene
			_, err := svc.UpdateSchedule(context.Background(), created.ID, input)
			require.Error(t, err)
		})
	}
}

func TestModelDegradationScheduleRunDueUsesSelectedPreset(t *testing.T) {
	cases := []struct {
		name        string
		taskType    string
		taskKey     string
		scene       string
		wantType    string
		wantKey     string
		wantPrompt  string
		wantExpect  string
	}{
		{
			name: "逻辑题", taskType: ModelDegradationTaskLogic, taskKey: "candy-shape-flavor",
			wantType: ModelDegradationTaskLogic, wantKey: "candy-shape-flavor",
			wantPrompt: "黑色的袋子", wantExpect: "21",
		},
		{
			name: "生成题带场景", taskType: ModelDegradationTaskRender, taskKey: modelDegradationRenderKey, scene: "秋日林道",
			wantType: ModelDegradationTaskRender, wantKey: modelDegradationRenderKey,
			wantPrompt: "本次场景：秋日林道",
		},
		{
			name: "存量空题目兼容", scene: "海边木栈道",
			wantType: ModelDegradationTaskRender, wantKey: modelDegradationRenderKey,
			wantPrompt: "本次场景：海边木栈道",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newScheduleRepoStub()
			now := time.Date(2026, 12, 15, 7, 0, 0, 0, modelDegradationScheduleLocation)
			repo.due = []ModelDegradationSchedule{{
				ID: 11, GroupID: 7, GroupName: "主力组", Enabled: true, CronExpr: "0 7 * * *",
				ModelIDs: []string{"m1"}, Protocol: "responses", ReasoningEffort: "medium",
				RenderTimeoutSeconds: 900, TaskType: tc.taskType, TaskKey: tc.taskKey,
				Scene: tc.scene, CreatedBy: 5, NextRunAt: &now,
			}}
			repo.keys[scheduleKeyLookupKey(5, 7, "主力组")] = &ModelDegradationScheduleKey{
				ID: 1, Name: "主力组", GroupID: 7, Key: "sk-live",
			}
			repo.claimResult = true
			settings := &scheduleSettingRepoStub{values: map[string]string{SettingKeyAPIBaseURL: "http://127.0.0.1:8080/v1"}}
			audit := NewModelDegradationService(repo)
			var launches []ModelDegradationInput
			audit.startAsync = func(_ *ModelDegradationRun, input ModelDegradationInput) {
				launches = append(launches, input)
			}
			svc := NewModelDegradationScheduleService(repo, audit, &keyServiceStub{}, settings, nil)
			svc.now = func() time.Time { return now }

			require.NoError(t, svc.RunDue(context.Background(), now))
			require.Len(t, launches, 1)
			require.Len(t, launches[0].Questions, 1)
			q := launches[0].Questions[0]
			require.Equal(t, tc.wantType, q.TaskType)
			require.Equal(t, tc.wantKey, q.Key)
			require.Contains(t, q.Prompt, tc.wantPrompt)
			require.Equal(t, tc.wantExpect, q.Expected)
		})
	}
}
