//go:build unit

package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// presetRepoStub 只实现预制题库相关的仓储方法，其余方法由内嵌接口兜底。
type presetRepoStub struct {
	ModelDegradationRepository
	presets []ModelDegradationTaskPreset
	nextID  int64
}

func (r *presetRepoStub) ListModelDegradationTaskPresets(context.Context) ([]ModelDegradationTaskPreset, error) {
	return append([]ModelDegradationTaskPreset(nil), r.presets...), nil
}

func (r *presetRepoStub) GetModelDegradationTaskPreset(_ context.Context, id int64) (*ModelDegradationTaskPreset, error) {
	for i := range r.presets {
		if r.presets[i].ID == id {
			copied := r.presets[i]
			return &copied, nil
		}
	}
	return nil, nil
}

func (r *presetRepoStub) CreateModelDegradationTaskPreset(_ context.Context, preset *ModelDegradationTaskPreset) error {
	r.nextID++
	preset.ID = r.nextID
	preset.CreatedAt = time.Unix(0, 0)
	preset.UpdatedAt = time.Unix(0, 0)
	r.presets = append(r.presets, *preset)
	return nil
}

func (r *presetRepoStub) UpdateModelDegradationTaskPreset(_ context.Context, preset *ModelDegradationTaskPreset) error {
	for i := range r.presets {
		if r.presets[i].ID == preset.ID {
			preset.CreatedAt = r.presets[i].CreatedAt
			preset.UpdatedAt = time.Unix(1, 0)
			r.presets[i] = *preset
			return nil
		}
	}
	return ErrModelDegradationTaskPresetNotFound
}

func (r *presetRepoStub) DeleteModelDegradationTaskPreset(_ context.Context, id int64) error {
	for i := range r.presets {
		if r.presets[i].ID == id {
			r.presets = append(r.presets[:i], r.presets[i+1:]...)
			return nil
		}
	}
	return nil
}

func TestResolveModelDegradationQuestions_UsesPresetConfig(t *testing.T) {
	presets := []ModelDegradationTaskPreset{
		{
			ID: 1, TaskType: ModelDegradationTaskLogic, Key: "q1", Title: "新逻辑题",
			Prompt: "1 + 1 = ?", Expected: "2",
		},
		{
			ID: 2, TaskType: ModelDegradationTaskRender, Key: "draw-cat", Title: "画猫",
			Prompt: "画一只猫。{sceneClause}校验码：{nonce}。",
			Scenes: []string{"沙滩", "雪地"},
		},
	}

	// tasks 为空、questions 为空：取每类排序第一道预制题，内容来自配置。
	questions, err := resolveModelDegradationQuestionsWithPresets(presets, []string{ModelDegradationTaskLogic}, nil)
	require.NoError(t, err)
	require.Len(t, questions, 1)
	require.Equal(t, "q1", questions[0].Key)
	require.Equal(t, "2", questions[0].Expected)

	// 按 key 取自定义配置的生成题，场景与占位符按配置拼装。
	questions, err = resolveModelDegradationQuestionsWithPresets(presets, nil, []ModelDegradationQuestion{{
		TaskType: ModelDegradationTaskRender, Key: "draw-cat", Scene: "雪地",
	}})
	require.NoError(t, err)
	require.Len(t, questions, 1)
	require.Equal(t, "draw-cat", questions[0].Key)
	require.Contains(t, questions[0].Prompt, "本次场景：雪地。")
	require.NotContains(t, questions[0].Prompt, "{sceneClause}")
	require.NotContains(t, questions[0].Prompt, "{nonce}")

	// 池外场景要拒绝。
	_, err = resolveModelDegradationQuestionsWithPresets(presets, nil, []ModelDegradationQuestion{{
		TaskType: ModelDegradationTaskRender, Key: "draw-cat", Scene: "火星",
	}})
	require.Error(t, err)

	// 未配置的 key 要拒绝，不能回落到内置题库。
	_, err = resolveModelDegradationQuestionsWithPresets(presets, nil, []ModelDegradationQuestion{{
		TaskType: ModelDegradationTaskLogic, Key: "candy-shape-flavor",
	}})
	require.Error(t, err)
}

func TestNormalizeModelDegradationTaskPresetInput(t *testing.T) {
	logic, err := normalizeModelDegradationTaskPresetInput(ModelDegradationTaskPresetInput{
		TaskType: ModelDegradationTaskLogic,
		Key:      "sum-question",
		Title:    "加法",
		Prompt:   "1+1=?",
		Expected: "2.0",
	})
	require.NoError(t, err)
	require.Equal(t, "2.0", logic.Expected)
	require.Empty(t, logic.Scenes)

	render, err := normalizeModelDegradationTaskPresetInput(ModelDegradationTaskPresetInput{
		TaskType: ModelDegradationTaskRender,
		Key:      "draw-bird",
		Title:    "画鸟",
		Prompt:   "画一只鸟。{sceneClause}校验码：{nonce}。",
		Scenes:   []string{" 海边 ", "", "海边", "草地"},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"海边", "草地"}, render.Scenes)

	cases := []struct {
		name  string
		input ModelDegradationTaskPresetInput
	}{
		{name: "类型无效", input: ModelDegradationTaskPresetInput{TaskType: "video", Key: "a", Title: "t", Prompt: "p"}},
		{name: "key 为空", input: ModelDegradationTaskPresetInput{TaskType: ModelDegradationTaskLogic, Title: "t", Prompt: "p", Expected: "1"}},
		{name: "key 为保留值", input: ModelDegradationTaskPresetInput{TaskType: ModelDegradationTaskLogic, Key: modelDegradationCustomKey, Title: "t", Prompt: "p", Expected: "1"}},
		{name: "key 含大写", input: ModelDegradationTaskPresetInput{TaskType: ModelDegradationTaskLogic, Key: "BadKey", Title: "t", Prompt: "p", Expected: "1"}},
		{name: "缺少标题", input: ModelDegradationTaskPresetInput{TaskType: ModelDegradationTaskLogic, Key: "a", Prompt: "p", Expected: "1"}},
		{name: "缺少题目", input: ModelDegradationTaskPresetInput{TaskType: ModelDegradationTaskLogic, Key: "a", Title: "t", Expected: "1"}},
		{name: "逻辑题缺少期望答案", input: ModelDegradationTaskPresetInput{TaskType: ModelDegradationTaskLogic, Key: "a", Title: "t", Prompt: "p"}},
		{name: "期望答案非数字", input: ModelDegradationTaskPresetInput{TaskType: ModelDegradationTaskLogic, Key: "a", Title: "t", Prompt: "p", Expected: "二"}},
		{name: "生成题缺少校验码占位符", input: ModelDegradationTaskPresetInput{TaskType: ModelDegradationTaskRender, Key: "a", Title: "t", Prompt: "画一只鸟"}},
		{name: "生成题有场景池却缺场景占位符", input: ModelDegradationTaskPresetInput{TaskType: ModelDegradationTaskRender, Key: "a", Title: "t", Prompt: "画一只鸟。{nonce}", Scenes: []string{"海边"}}},
		{name: "场景过长", input: ModelDegradationTaskPresetInput{TaskType: ModelDegradationTaskRender, Key: "a", Title: "t", Prompt: "画一只鸟。{sceneClause}{nonce}", Scenes: []string{strings.Repeat("长", modelDegradationMaxPresetSceneRunes+1)}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := normalizeModelDegradationTaskPresetInput(tc.input)
			require.Error(t, err)
		})
	}
}

func TestModelDegradationTaskPresetCRUD(t *testing.T) {
	repo := &presetRepoStub{}
	svc := NewModelDegradationService(repo)

	// 空库首次读取：把内置默认题库落库并带出真实 ID。
	presets, err := svc.ListTaskPresets(context.Background())
	require.NoError(t, err)
	require.Len(t, presets, 2)
	for _, preset := range presets {
		require.NotZero(t, preset.ID)
	}

	// 同类型同 key 不允许重复。
	_, err = svc.CreateTaskPreset(context.Background(), ModelDegradationTaskPresetInput{
		TaskType: ModelDegradationTaskLogic, Key: "candy-shape-flavor",
		Title: "重复", Prompt: "1+1=?", Expected: "2",
	})
	require.ErrorIs(t, err, ErrModelDegradationTaskPresetKeyExists)

	// 新建第二道逻辑题成功后，可以删掉原来的那道。
	created, err := svc.CreateTaskPreset(context.Background(), ModelDegradationTaskPresetInput{
		TaskType: ModelDegradationTaskLogic, Key: "new-logic",
		Title: "新题", Prompt: "2+2=?", Expected: "4", SortOrder: 5,
	})
	require.NoError(t, err)
	require.NotZero(t, created.ID)

	// 类型不可修改。
	_, err = svc.UpdateTaskPreset(context.Background(), created.ID, ModelDegradationTaskPresetInput{
		TaskType: ModelDegradationTaskRender, Key: "new-logic",
		Title: "新题", Prompt: "画。{nonce}",
	})
	require.Error(t, err)

	// 更新期望答案。
	updated, err := svc.UpdateTaskPreset(context.Background(), created.ID, ModelDegradationTaskPresetInput{
		TaskType: ModelDegradationTaskLogic, Key: "new-logic",
		Title: "新题", Prompt: "2+3=?", Expected: "5", SortOrder: 5,
	})
	require.NoError(t, err)
	require.Equal(t, "5", updated.Expected)

	// 只删剩一道逻辑题后，再删最后一道要被拒绝。
	require.NoError(t, svc.DeleteTaskPreset(context.Background(), presets[0].ID))
	require.ErrorIs(t, svc.DeleteTaskPreset(context.Background(), created.ID), ErrModelDegradationTaskPresetLastOfType)

	// 不存在的 ID。
	require.ErrorIs(t, svc.DeleteTaskPreset(context.Background(), 999), ErrModelDegradationTaskPresetNotFound)
}
