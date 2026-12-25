package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// modelDegradationTaskPresetColumns 预制题库表的固定列序，Scan 按此顺序读取。
const modelDegradationTaskPresetColumns = `id, task_type, task_key, title, prompt, expected, scenes, sort_order, created_at, updated_at`

func scanModelDegradationTaskPreset(scanner interface {
	Scan(dest ...any) error
}) (*service.ModelDegradationTaskPreset, error) {
	var preset service.ModelDegradationTaskPreset
	var rawScenes []byte
	if err := scanner.Scan(
		&preset.ID,
		&preset.TaskType,
		&preset.Key,
		&preset.Title,
		&preset.Prompt,
		&preset.Expected,
		&rawScenes,
		&preset.SortOrder,
		&preset.CreatedAt,
		&preset.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if len(rawScenes) > 0 {
		if err := json.Unmarshal(rawScenes, &preset.Scenes); err != nil {
			return nil, fmt.Errorf("decode task preset scenes: %w", err)
		}
	}
	if preset.Scenes == nil {
		preset.Scenes = []string{}
	}
	return &preset, nil
}

func mapModelDegradationTaskPresetError(err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" {
		return service.ErrModelDegradationTaskPresetKeyExists
	}
	return err
}

// ListModelDegradationTaskPresets 按排序权重、ID 升序列出全部预制题。
func (r *modelDegradationRepository) ListModelDegradationTaskPresets(ctx context.Context) ([]service.ModelDegradationTaskPreset, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	rows, err := r.db.QueryContext(ctx, `SELECT `+modelDegradationTaskPresetColumns+`
FROM model_audit_task_presets
ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, fmt.Errorf("list model audit task presets: %w", err)
	}
	defer func() { _ = rows.Close() }()

	presets := make([]service.ModelDegradationTaskPreset, 0, 8)
	for rows.Next() {
		preset, err := scanModelDegradationTaskPreset(rows)
		if err != nil {
			return nil, fmt.Errorf("scan model audit task preset: %w", err)
		}
		presets = append(presets, *preset)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate model audit task presets: %w", err)
	}
	return presets, nil
}

// GetModelDegradationTaskPreset 读取单个预制题；不存在返回 (nil, nil)。
func (r *modelDegradationRepository) GetModelDegradationTaskPreset(ctx context.Context, id int64) (*service.ModelDegradationTaskPreset, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	preset, err := scanModelDegradationTaskPreset(r.db.QueryRowContext(ctx,
		`SELECT `+modelDegradationTaskPresetColumns+` FROM model_audit_task_presets WHERE id = $1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get model audit task preset %d: %w", id, err)
	}
	return preset, nil
}

// CreateModelDegradationTaskPreset 新建预制题并回填 ID 与时间戳。
func (r *modelDegradationRepository) CreateModelDegradationTaskPreset(ctx context.Context, preset *service.ModelDegradationTaskPreset) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	scenes, err := json.Marshal(preset.Scenes)
	if err != nil {
		return fmt.Errorf("encode task preset scenes: %w", err)
	}
	if preset.Scenes == nil {
		scenes = []byte("[]")
	}
	err = r.db.QueryRowContext(ctx, `
INSERT INTO model_audit_task_presets
    (task_type, task_key, title, prompt, expected, scenes, sort_order)
VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7)
RETURNING id, created_at, updated_at`,
		preset.TaskType,
		preset.Key,
		preset.Title,
		preset.Prompt,
		preset.Expected,
		scenes,
		preset.SortOrder,
	).Scan(&preset.ID, &preset.CreatedAt, &preset.UpdatedAt)
	if err != nil {
		return mapModelDegradationTaskPresetError(fmt.Errorf("create model audit task preset: %w", err))
	}
	return nil
}

// UpdateModelDegradationTaskPreset 更新预制题字段并刷新 updated_at。
func (r *modelDegradationRepository) UpdateModelDegradationTaskPreset(ctx context.Context, preset *service.ModelDegradationTaskPreset) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	scenes, err := json.Marshal(preset.Scenes)
	if err != nil {
		return fmt.Errorf("encode task preset scenes: %w", err)
	}
	if preset.Scenes == nil {
		scenes = []byte("[]")
	}
	err = r.db.QueryRowContext(ctx, `
UPDATE model_audit_task_presets
SET task_key = $2,
    title = $3,
    prompt = $4,
    expected = $5,
    scenes = $6::jsonb,
    sort_order = $7,
    updated_at = NOW()
WHERE id = $1
RETURNING updated_at`,
		preset.ID,
		preset.Key,
		preset.Title,
		preset.Prompt,
		preset.Expected,
		scenes,
		preset.SortOrder,
	).Scan(&preset.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrModelDegradationTaskPresetNotFound
	}
	if err != nil {
		return mapModelDegradationTaskPresetError(fmt.Errorf("update model audit task preset %d: %w", preset.ID, err))
	}
	return nil
}

// DeleteModelDegradationTaskPreset 删除单个预制题。
func (r *modelDegradationRepository) DeleteModelDegradationTaskPreset(ctx context.Context, id int64) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	if _, err := r.db.ExecContext(ctx, `DELETE FROM model_audit_task_presets WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete model audit task preset %d: %w", id, err)
	}
	return nil
}
