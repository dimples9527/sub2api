package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// modelDegradationScheduleColumns 定时配置表的固定列序，Scan 按此顺序读取。
const modelDegradationScheduleColumns = `id, group_id, group_name, enabled, cron_expr, model_ids,
       protocol, reasoning_effort, render_timeout_seconds, max_output_tokens, task_type, task_key, scene,
       last_status, last_message, last_run_at, next_run_at, created_by, created_at, updated_at`

// scanModelDegradationSchedule 扫描一行定时配置；model_ids JSONB 解析失败直接报错。
func scanModelDegradationSchedule(scanner interface {
	Scan(dest ...any) error
}) (*service.ModelDegradationSchedule, error) {
	var schedule service.ModelDegradationSchedule
	var rawModelIDs []byte
	var lastRunAt, nextRunAt sql.NullTime
	if err := scanner.Scan(
		&schedule.ID,
		&schedule.GroupID,
		&schedule.GroupName,
		&schedule.Enabled,
		&schedule.CronExpr,
		&rawModelIDs,
		&schedule.Protocol,
		&schedule.ReasoningEffort,
		&schedule.RenderTimeoutSeconds,
		&schedule.MaxOutputTokens,
		&schedule.TaskType,
		&schedule.TaskKey,
		&schedule.Scene,
		&schedule.LastStatus,
		&schedule.LastMessage,
		&lastRunAt,
		&nextRunAt,
		&schedule.CreatedBy,
		&schedule.CreatedAt,
		&schedule.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if len(rawModelIDs) > 0 {
		if err := json.Unmarshal(rawModelIDs, &schedule.ModelIDs); err != nil {
			return nil, fmt.Errorf("decode model ids: %w", err)
		}
	}
	if schedule.ModelIDs == nil {
		schedule.ModelIDs = []string{}
	}
	if lastRunAt.Valid {
		schedule.LastRunAt = &lastRunAt.Time
	}
	if nextRunAt.Valid {
		schedule.NextRunAt = &nextRunAt.Time
	}
	return &schedule, nil
}

// ListModelDegradationSchedules 列出全部定时配置（按分组、ID 排序）。
func (r *modelDegradationRepository) ListModelDegradationSchedules(ctx context.Context) ([]service.ModelDegradationSchedule, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+modelDegradationScheduleColumns+`
FROM model_audit_schedules
ORDER BY id ASC`)
	if err != nil {
		return nil, fmt.Errorf("list model audit schedules: %w", err)
	}
	defer func() { _ = rows.Close() }()

	schedules := make([]service.ModelDegradationSchedule, 0, 16)
	for rows.Next() {
		schedule, err := scanModelDegradationSchedule(rows)
		if err != nil {
			return nil, fmt.Errorf("scan model audit schedule: %w", err)
		}
		schedules = append(schedules, *schedule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate model audit schedules: %w", err)
	}
	return schedules, nil
}

// GetModelDegradationSchedule 读取单个定时配置；不存在返回 (nil, nil)。
func (r *modelDegradationRepository) GetModelDegradationSchedule(ctx context.Context, id int64) (*service.ModelDegradationSchedule, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	schedule, err := scanModelDegradationSchedule(r.db.QueryRowContext(ctx,
		`SELECT `+modelDegradationScheduleColumns+` FROM model_audit_schedules WHERE id = $1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get model audit schedule %d: %w", id, err)
	}
	return schedule, nil
}

// GetModelDegradationScheduleByGroup 按分组读取定时配置；不存在返回 (nil, nil)。
func (r *modelDegradationRepository) GetModelDegradationScheduleByGroup(ctx context.Context, groupID int64) (*service.ModelDegradationSchedule, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	schedule, err := scanModelDegradationSchedule(r.db.QueryRowContext(ctx,
		`SELECT `+modelDegradationScheduleColumns+` FROM model_audit_schedules WHERE group_id = $1`, groupID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get model audit schedule by group %d: %w", groupID, err)
	}
	return schedule, nil
}

// CreateModelDegradationSchedule 新增定时配置并回填 ID 与时间戳。
func (r *modelDegradationRepository) CreateModelDegradationSchedule(ctx context.Context, schedule *service.ModelDegradationSchedule) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	modelIDs, err := json.Marshal(schedule.ModelIDs)
	if err != nil {
		return fmt.Errorf("encode model ids: %w", err)
	}
	err = r.db.QueryRowContext(ctx, `
INSERT INTO model_audit_schedules
    (group_id, group_name, enabled, cron_expr, model_ids, protocol, reasoning_effort,
     render_timeout_seconds, max_output_tokens, task_type, task_key, scene,
     last_status, last_message, last_run_at, next_run_at, created_by)
VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
RETURNING id, created_at, updated_at`,
		schedule.GroupID,
		schedule.GroupName,
		schedule.Enabled,
		schedule.CronExpr,
		modelIDs,
		schedule.Protocol,
		schedule.ReasoningEffort,
		schedule.RenderTimeoutSeconds,
		schedule.MaxOutputTokens,
		schedule.TaskType,
		schedule.TaskKey,
		schedule.Scene,
		schedule.LastStatus,
		schedule.LastMessage,
		schedule.LastRunAt,
		schedule.NextRunAt,
		schedule.CreatedBy,
	).Scan(&schedule.ID, &schedule.CreatedAt, &schedule.UpdatedAt)
	if err != nil {
		// 唯一约束冲突（并发创建同一分组）映射成业务错误，交给 handler 返回 409。
		if strings.Contains(err.Error(), "uq_model_audit_schedules_group") {
			return fmt.Errorf("%w: %v", service.ErrModelDegradationScheduleGroupExists, err)
		}
		return fmt.Errorf("create model audit schedule: %w", err)
	}
	return nil
}

// UpdateModelDegradationSchedule 更新定时配置（分组不变，由 service 保证）。
func (r *modelDegradationRepository) UpdateModelDegradationSchedule(ctx context.Context, schedule *service.ModelDegradationSchedule) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	modelIDs, err := json.Marshal(schedule.ModelIDs)
	if err != nil {
		return fmt.Errorf("encode model ids: %w", err)
	}
	res, err := r.db.ExecContext(ctx, `
UPDATE model_audit_schedules
SET group_name = $2,
    enabled = $3,
    cron_expr = $4,
    model_ids = $5::jsonb,
    protocol = $6,
    reasoning_effort = $7,
    render_timeout_seconds = $8,
    max_output_tokens = $9,
    task_type = $10,
    task_key = $11,
    scene = $12,
    next_run_at = $13,
    updated_at = NOW()
WHERE id = $1`,
		schedule.ID,
		schedule.GroupName,
		schedule.Enabled,
		schedule.CronExpr,
		modelIDs,
		schedule.Protocol,
		schedule.ReasoningEffort,
		schedule.RenderTimeoutSeconds,
		schedule.MaxOutputTokens,
		schedule.TaskType,
		schedule.TaskKey,
		schedule.Scene,
		schedule.NextRunAt,
	)
	if err != nil {
		return fmt.Errorf("update model audit schedule %d: %w", schedule.ID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update model audit schedule %d: %w", schedule.ID, err)
	}
	if affected == 0 {
		return service.ErrModelDegradationScheduleNotFound
	}
	return nil
}

// DeleteModelDegradationSchedule 删除定时配置；历史检测记录保留（schedule_id 无外键）。
func (r *modelDegradationRepository) DeleteModelDegradationSchedule(ctx context.Context, id int64) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	if _, err := r.db.ExecContext(ctx, `DELETE FROM model_audit_schedules WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete model audit schedule %d: %w", id, err)
	}
	return nil
}

// ListDueModelDegradationSchedules 读取启用且到点的定时配置。
func (r *modelDegradationRepository) ListDueModelDegradationSchedules(ctx context.Context, now time.Time) ([]service.ModelDegradationSchedule, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+modelDegradationScheduleColumns+`
FROM model_audit_schedules
WHERE enabled = TRUE AND next_run_at IS NOT NULL AND next_run_at <= $1
ORDER BY next_run_at ASC, id ASC
LIMIT 500`, now)
	if err != nil {
		return nil, fmt.Errorf("list due model audit schedules: %w", err)
	}
	defer func() { _ = rows.Close() }()

	schedules := make([]service.ModelDegradationSchedule, 0, 8)
	for rows.Next() {
		schedule, err := scanModelDegradationSchedule(rows)
		if err != nil {
			return nil, fmt.Errorf("scan due model audit schedule: %w", err)
		}
		schedules = append(schedules, *schedule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due model audit schedules: %w", err)
	}
	return schedules, nil
}

// ClaimModelDegradationScheduleRun 原子抢占本轮执行权：只有条件更新命中的实例能执行，
// 同时把 next_run_at 推进到下一次触发时间。
func (r *modelDegradationRepository) ClaimModelDegradationScheduleRun(ctx context.Context, id int64, now, nextRunAt time.Time) (bool, error) {
	if r == nil || r.db == nil {
		return false, fmt.Errorf("model audit repository database is not initialized")
	}
	res, err := r.db.ExecContext(ctx, `
UPDATE model_audit_schedules
SET next_run_at = $2,
    last_run_at = $3,
    last_status = $4,
    last_message = '',
    updated_at = NOW()
WHERE id = $1 AND enabled = TRUE AND next_run_at IS NOT NULL AND next_run_at <= $3`,
		id,
		nextRunAt,
		now,
		service.ModelDegradationScheduleStatusRunning,
	)
	if err != nil {
		return false, fmt.Errorf("claim model audit schedule %d: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("claim model audit schedule %d: %w", id, err)
	}
	return affected > 0, nil
}

// UpdateModelDegradationScheduleRuntime 记录最近一次触发状态与文案。
func (r *modelDegradationRepository) UpdateModelDegradationScheduleRuntime(ctx context.Context, id int64, status, message string, lastRunAt *time.Time) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	_, err := r.db.ExecContext(ctx, `
UPDATE model_audit_schedules
SET last_status = $2,
    last_message = $3,
    last_run_at = COALESCE($4, last_run_at),
    updated_at = NOW()
WHERE id = $1`,
		id,
		status,
		message,
		lastRunAt,
	)
	if err != nil {
		return fmt.Errorf("update model audit schedule runtime %d: %w", id, err)
	}
	return nil
}

// ResyncModelDegradationScheduleNextRun 修复启用配置缺失的 next_run_at（进程重启后兜底）。
func (r *modelDegradationRepository) ResyncModelDegradationScheduleNextRun(ctx context.Context, id int64, nextRunAt time.Time) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	_, err := r.db.ExecContext(ctx, `
UPDATE model_audit_schedules
SET next_run_at = $2, updated_at = NOW()
WHERE id = $1 AND enabled = TRUE AND next_run_at IS NULL`, id, nextRunAt)
	if err != nil {
		return fmt.Errorf("resync model audit schedule next run %d: %w", id, err)
	}
	return nil
}

// ListModelDegradationScheduleGroups 列出可作为定时目标的分组（启用中的分组），
// 并标出当前用户名下是否存在同名、绑定该分组的 active 密钥。
func (r *modelDegradationRepository) ListModelDegradationScheduleGroups(ctx context.Context, userID int64) ([]service.ModelDegradationScheduleGroup, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT g.id, g.name, g.platform, g.status,
       EXISTS (
           SELECT 1 FROM api_keys k
           WHERE k.user_id = $1
             AND k.group_id = g.id
             AND k.name = g.name
             AND k.status = 'active'
             AND k.deleted_at IS NULL
       ) AS key_ready
FROM groups g
WHERE g.status = 'active'
  AND g.deleted_at IS NULL
ORDER BY g.sort_order ASC, g.id ASC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list model audit schedule groups: %w", err)
	}
	defer func() { _ = rows.Close() }()

	groups := make([]service.ModelDegradationScheduleGroup, 0, 32)
	for rows.Next() {
		var group service.ModelDegradationScheduleGroup
		if err := rows.Scan(&group.GroupID, &group.GroupName, &group.Platform, &group.Status, &group.KeyReady); err != nil {
			return nil, fmt.Errorf("scan model audit schedule group: %w", err)
		}
		groups = append(groups, group)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate model audit schedule groups: %w", err)
	}
	return groups, nil
}

// GetModelDegradationScheduleGroup 读取单个分组基础信息；不存在返回 (nil, nil)。
func (r *modelDegradationRepository) GetModelDegradationScheduleGroup(ctx context.Context, groupID int64) (*service.ModelDegradationScheduleGroup, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	var group service.ModelDegradationScheduleGroup
	err := r.db.QueryRowContext(ctx, `
SELECT g.id, g.name, g.platform, g.status
FROM groups g WHERE g.id = $1 AND g.deleted_at IS NULL`, groupID).Scan(
		&group.GroupID, &group.GroupName, &group.Platform, &group.Status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get model audit schedule group %d: %w", groupID, err)
	}
	return &group, nil
}

// FindModelDegradationScheduleKey 查找定时测试用的同名密钥（最新一条 active、未删除）。
// 未找到返回 (nil, nil)。
func (r *modelDegradationRepository) FindModelDegradationScheduleKey(ctx context.Context, userID, groupID int64, keyName string) (*service.ModelDegradationScheduleKey, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	var key service.ModelDegradationScheduleKey
	err := r.db.QueryRowContext(ctx, `
SELECT id, name, group_id, key
FROM api_keys
WHERE user_id = $1
  AND group_id = $2
  AND name = $3
  AND status = 'active'
  AND deleted_at IS NULL
ORDER BY id DESC
LIMIT 1`, userID, groupID, keyName).Scan(&key.ID, &key.Name, &key.GroupID, &key.Key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find model audit schedule key: %w", err)
	}
	return &key, nil
}

// CreateModelDegradationScheduleKey 创建一条同名、绑定分组的平台 API Key。
// 直接写 api_keys 表：管理端定时测试的创建流程不受普通用户分组绑定权限限制。
func (r *modelDegradationRepository) CreateModelDegradationScheduleKey(ctx context.Context, userID, groupID int64, name, key string) (*service.ModelDegradationScheduleKey, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	var created service.ModelDegradationScheduleKey
	err := r.db.QueryRowContext(ctx, `
INSERT INTO api_keys (user_id, key, name, group_id, status, created_at, updated_at)
VALUES ($1, $2, $3, $4, 'active', NOW(), NOW())
RETURNING id, name, group_id, key`, userID, key, name, groupID).Scan(
		&created.ID, &created.Name, &created.GroupID, &created.Key,
	)
	if err != nil {
		return nil, fmt.Errorf("create model audit schedule key: %w", err)
	}
	return &created, nil
}

// HasActiveScheduledRun 判断该定时配置是否还有仍在有效期内的执行中轮次。
// 有效期逐行按 render_timeout_seconds + baseSeconds 计算，口径与手动检测一致。
func (r *modelDegradationRepository) HasActiveScheduledRun(ctx context.Context, scheduleID int64, baseSeconds int) (bool, error) {
	if r == nil || r.db == nil {
		return false, fmt.Errorf("model audit repository database is not initialized")
	}
	var exists bool
	if err := r.db.QueryRowContext(ctx, `
SELECT EXISTS (
    SELECT 1 FROM model_audit_runs
    WHERE schedule_id = $1
      AND trigger_source = $4
      AND status = $2
      AND created_at > NOW() - make_interval(secs => render_timeout_seconds + $3)
)`,
		scheduleID,
		service.ModelDegradationStatusRunning,
		baseSeconds,
		service.ModelDegradationTriggerScheduled,
	).Scan(&exists); err != nil {
		return false, fmt.Errorf("check active scheduled model audit run: %w", err)
	}
	return exists, nil
}

// ListScheduledModelDegradationRuns 定时结果页列表：包含 pending / approved / rejected 全部状态，
// 支持按审核状态、分组、模型、运行状态筛选。
func (r *modelDegradationRepository) ListScheduledModelDegradationRuns(ctx context.Context, filter service.ModelDegradationScheduledResultFilter) ([]service.ModelDegradationRun, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 200 {
		limit = 200
	}
	var groupID sql.NullInt64
	if filter.GroupID != nil && *filter.GroupID > 0 {
		groupID = sql.NullInt64{Int64: *filter.GroupID, Valid: true}
	}
	rows, err := r.db.QueryContext(ctx,
		modelDegradationRunSelect+`
WHERE r.trigger_source = $1
  AND ($2 = '' OR r.review_status = $2)
  AND ($3::bigint IS NULL OR r.group_id = $3)
  AND ($4 = '' OR r.model_id = $4)
  AND ($5 = '' OR r.status = $5)
ORDER BY r.created_at DESC, r.id DESC
LIMIT $6`,
		service.ModelDegradationTriggerScheduled,
		strings.TrimSpace(filter.ReviewStatus),
		groupID,
		strings.TrimSpace(filter.ModelID),
		strings.TrimSpace(filter.Status),
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list scheduled model audit runs: %w", err)
	}
	defer func() { _ = rows.Close() }()

	runs := make([]service.ModelDegradationRun, 0, limit)
	for rows.Next() {
		run, err := scanModelDegradationRun(rows)
		if err != nil {
			return nil, fmt.Errorf("scan scheduled model audit run: %w", err)
		}
		runs = append(runs, *run)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate scheduled model audit runs: %w", err)
	}
	return runs, nil
}

// CountScheduledModelDegradationRuns 按审核状态统计定时结果条数。
func (r *modelDegradationRepository) CountScheduledModelDegradationRuns(ctx context.Context) (map[string]int, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT review_status, COUNT(*)
FROM model_audit_runs
WHERE trigger_source = $1
GROUP BY review_status`, service.ModelDegradationTriggerScheduled)
	if err != nil {
		return nil, fmt.Errorf("count scheduled model audit runs: %w", err)
	}
	defer func() { _ = rows.Close() }()

	counts := map[string]int{
		service.ModelDegradationReviewPending:  0,
		service.ModelDegradationReviewApproved: 0,
		service.ModelDegradationReviewRejected: 0,
	}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, fmt.Errorf("scan scheduled model audit run count: %w", err)
		}
		counts[status] = count
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate scheduled model audit run counts: %w", err)
	}
	return counts, nil
}

// ReviewScheduledModelDegradationRun 审核单条定时结果。
// 仅定时轮次且 review_status = pending 的记录可流转；通过还要求检测成功产出结果
// （status = completed 且至少有一道明细 verdict 不是空/unknown，覆盖生成题与逻辑题），
// 未产出、失败、中止、运行中的记录只允许驳回。
func (r *modelDegradationRepository) ReviewScheduledModelDegradationRun(ctx context.Context, runID int64, reviewStatus string, reviewerID int64, note string) (bool, error) {
	if r == nil || r.db == nil {
		return false, fmt.Errorf("model audit repository database is not initialized")
	}
	res, err := r.db.ExecContext(ctx, `
UPDATE model_audit_runs
SET review_status = $2,
    reviewed_by = $3,
    reviewed_at = NOW(),
    review_note = $4
WHERE id = $1
  AND trigger_source = $5
  AND review_status = $6
  AND ($2 <> $7 OR (status = $8 AND EXISTS (
      SELECT 1 FROM model_audit_items i
      WHERE i.run_id = model_audit_runs.id AND i.verdict <> '' AND i.verdict <> 'unknown'
  )))`,
		runID,
		reviewStatus,
		reviewerID,
		note,
		service.ModelDegradationTriggerScheduled,
		service.ModelDegradationReviewPending,
		service.ModelDegradationReviewApproved,
		service.ModelDegradationStatusCompleted,
	)
	if err != nil {
		return false, fmt.Errorf("review scheduled model audit run %d: %w", runID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("review scheduled model audit run %d: %w", runID, err)
	}
	return affected > 0, nil
}

// ---------- 定时批次（每轮触发）与失败分类 ----------

const modelDegradationRoundColumns = `rd.id, rd.schedule_id, rd.group_id, rd.group_name, rd.trigger_type,
       rd.status, rd.total_models, rd.success_models, rd.failed_models,
       rd.error_category, rd.error_message, rd.repeat_count,
       rd.last_attempt_at, rd.notified_at, rd.alerted_at, rd.created_at, rd.completed_at`

func scanModelDegradationRound(scanner interface {
	Scan(dest ...any) error
}) (*service.ModelDegradationRound, error) {
	var round service.ModelDegradationRound
	var notifiedAt, alertedAt, completedAt sql.NullTime
	if err := scanner.Scan(
		&round.ID,
		&round.ScheduleID,
		&round.GroupID,
		&round.GroupName,
		&round.TriggerType,
		&round.Status,
		&round.TotalModels,
		&round.SuccessModels,
		&round.FailedModels,
		&round.ErrorCategory,
		&round.ErrorMessage,
		&round.RepeatCount,
		&round.LastAttemptAt,
		&notifiedAt,
		&alertedAt,
		&round.CreatedAt,
		&completedAt,
	); err != nil {
		return nil, err
	}
	if notifiedAt.Valid {
		round.NotifiedAt = &notifiedAt.Time
	}
	if alertedAt.Valid {
		round.AlertedAt = &alertedAt.Time
	}
	if completedAt.Valid {
		round.CompletedAt = &completedAt.Time
	}
	return &round, nil
}

// CreateModelDegradationRound 新增一轮 running 批次并回填 ID 与时间戳。
func (r *modelDegradationRepository) CreateModelDegradationRound(ctx context.Context, round *service.ModelDegradationRound) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	if round == nil {
		return fmt.Errorf("model audit round is nil")
	}
	if round.TriggerType == "" {
		round.TriggerType = service.ModelDegradationRoundTriggerCron
	}
	if round.Status == "" {
		round.Status = service.ModelDegradationRoundStatusRunning
	}
	if round.RepeatCount <= 0 {
		round.RepeatCount = 1
	}
	if round.LastAttemptAt.IsZero() {
		round.LastAttemptAt = time.Now()
	}
	err := r.db.QueryRowContext(ctx, `
INSERT INTO model_audit_rounds
    (schedule_id, group_id, group_name, trigger_type, status, total_models,
     success_models, failed_models, error_category, error_message, repeat_count,
     last_attempt_at, completed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING id, created_at`,
		round.ScheduleID,
		round.GroupID,
		round.GroupName,
		round.TriggerType,
		round.Status,
		round.TotalModels,
		round.SuccessModels,
		round.FailedModels,
		round.ErrorCategory,
		round.ErrorMessage,
		round.RepeatCount,
		round.LastAttemptAt,
		round.CompletedAt,
	).Scan(&round.ID, &round.CreatedAt)
	if err != nil {
		return fmt.Errorf("create model audit round: %w", err)
	}
	return nil
}

// RecordModelDegradationConfigFailureRound 记录配置未就绪的失败批次。
// 若该配置最近一轮仍是配置失败批次，则复用该行、累加 repeat_count 并刷新时间与原因，
// 不再每次触发都新增一批记录。round 会被回填实际行 ID 与时间。
func (r *modelDegradationRepository) RecordModelDegradationConfigFailureRound(ctx context.Context, round *service.ModelDegradationRound) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	if round == nil {
		return fmt.Errorf("model audit round is nil")
	}
	if round.TriggerType == "" {
		round.TriggerType = service.ModelDegradationRoundTriggerCron
	}
	if round.TotalModels < 0 {
		round.TotalModels = 0
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin config failure round transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var latestID int64
	var latestRepeat int
	err = tx.QueryRowContext(ctx, `
SELECT id, repeat_count
FROM model_audit_rounds
WHERE schedule_id = $1
ORDER BY created_at DESC, id DESC
LIMIT 1
FOR UPDATE`, round.ScheduleID).Scan(&latestID, &latestRepeat)

	reused := err == nil
	if err == nil {
		// 仅当最近一轮本身也是配置失败批次时才复用；中间出现过正常批次就开新一轮。
		var latestStatus, latestCategory string
		if scanErr := tx.QueryRowContext(ctx, `
SELECT status, error_category FROM model_audit_rounds WHERE id = $1`, latestID).Scan(&latestStatus, &latestCategory); scanErr != nil {
			return fmt.Errorf("read latest model audit round %d: %w", latestID, scanErr)
		}
		reused = latestStatus == service.ModelDegradationRoundStatusFailed &&
			strings.HasPrefix(latestCategory, "config_")
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("read latest model audit round: %w", err)
	}

	if reused {
		now := time.Now()
		if err := tx.QueryRowContext(ctx, `
UPDATE model_audit_rounds
SET status = $2,
    total_models = $3,
    success_models = 0,
    failed_models = $3,
    error_category = $4,
    error_message = $5,
    repeat_count = repeat_count + 1,
    last_attempt_at = $6,
    created_at = $6,
    completed_at = COALESCE(completed_at, $6)
WHERE id = $1
RETURNING id, repeat_count, created_at, last_attempt_at, completed_at`,
			latestID,
			service.ModelDegradationRoundStatusFailed,
			round.TotalModels,
			round.ErrorCategory,
			round.ErrorMessage,
			now,
		).Scan(&round.ID, &round.RepeatCount, &round.CreatedAt, &round.LastAttemptAt, &round.CompletedAt); err != nil {
			return fmt.Errorf("reuse config failure model audit round %d: %w", latestID, err)
		}
		round.Status = service.ModelDegradationRoundStatusFailed
		round.SuccessModels = 0
		round.FailedModels = round.TotalModels
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit config failure round reuse: %w", err)
		}
		return nil
	}

	now := time.Now()
	round.Status = service.ModelDegradationRoundStatusFailed
	round.SuccessModels = 0
	round.FailedModels = round.TotalModels
	round.RepeatCount = 1
	round.LastAttemptAt = now
	round.NotifiedAt = nil
	var completedAt sql.NullTime
	if err := tx.QueryRowContext(ctx, `
INSERT INTO model_audit_rounds
    (schedule_id, group_id, group_name, trigger_type, status, total_models,
     success_models, failed_models, error_category, error_message, repeat_count,
     last_attempt_at, created_at, completed_at)
VALUES ($1, $2, $3, $4, $5, $6, 0, $7, $8, $9, 1, $10, $10, $10)
RETURNING id, created_at, completed_at`,
		round.ScheduleID,
		round.GroupID,
		round.GroupName,
		round.TriggerType,
		service.ModelDegradationRoundStatusFailed,
		round.TotalModels,
		round.FailedModels,
		round.ErrorCategory,
		round.ErrorMessage,
		now,
	).Scan(&round.ID, &round.CreatedAt, &completedAt); err != nil {
		return fmt.Errorf("create config failure model audit round: %w", err)
	}
	if completedAt.Valid {
		round.CompletedAt = &completedAt.Time
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit config failure round: %w", err)
	}
	return nil
}

// GetModelDegradationRound 读取单个批次；不存在返回 (nil, nil)。
func (r *modelDegradationRepository) GetModelDegradationRound(ctx context.Context, id int64) (*service.ModelDegradationRound, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	round, err := scanModelDegradationRound(r.db.QueryRowContext(ctx,
		`SELECT `+modelDegradationRoundColumns+` FROM model_audit_rounds rd WHERE rd.id = $1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get model audit round %d: %w", id, err)
	}
	return round, nil
}

// GetLatestModelDegradationRound 读取某定时配置的最近一轮批次；没有返回 (nil, nil)。
func (r *modelDegradationRepository) GetLatestModelDegradationRound(ctx context.Context, scheduleID int64) (*service.ModelDegradationRound, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	round, err := scanModelDegradationRound(r.db.QueryRowContext(ctx,
		`SELECT `+modelDegradationRoundColumns+`
FROM model_audit_rounds rd
WHERE rd.schedule_id = $1
ORDER BY rd.created_at DESC, rd.id DESC
LIMIT 1`, scheduleID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get latest model audit round for schedule %d: %w", scheduleID, err)
	}
	return round, nil
}

// recomputeModelDegradationRound 按批次内检测记录汇总成功 / 失败数与批次状态。
// 批次内没有任何记录（如配置失败批次）时不做修改，避免覆盖其失败语义。
func (r *modelDegradationRepository) recomputeModelDegradationRound(ctx context.Context, roundID int64) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	_, err := r.db.ExecContext(ctx, `
WITH agg AS (
    SELECT COUNT(*) FILTER (WHERE status = $2) AS running_models,
           COUNT(*) FILTER (
               WHERE status = $3 AND EXISTS (
                   SELECT 1 FROM model_audit_items i
                   WHERE i.run_id = model_audit_runs.id AND i.verdict <> '' AND i.verdict <> 'unknown'
               )
           ) AS success_models,
           COUNT(*) FILTER (
               WHERE status IN ($4, $5) OR (
                   status = $3 AND NOT EXISTS (
                       SELECT 1 FROM model_audit_items i
                       WHERE i.run_id = model_audit_runs.id AND i.verdict <> '' AND i.verdict <> 'unknown'
                   )
               )
           ) AS failed_models
    FROM model_audit_runs
    WHERE round_id = $1 AND trigger_source = $6
)
UPDATE model_audit_rounds rd
SET success_models = agg.success_models,
    failed_models = agg.failed_models,
    total_models = GREATEST(rd.total_models, agg.success_models + agg.failed_models + agg.running_models),
    status = CASE
        WHEN agg.running_models > 0 THEN $7
        WHEN agg.failed_models = 0 AND agg.success_models > 0 THEN $8
        WHEN agg.success_models = 0 THEN $9
        ELSE $10
    END,
    completed_at = CASE
        WHEN agg.running_models = 0 THEN COALESCE(rd.completed_at, NOW())
        ELSE NULL
    END
FROM agg
WHERE rd.id = $1
  AND (agg.success_models + agg.failed_models + agg.running_models) > 0`,
		roundID,
		service.ModelDegradationStatusRunning,
		service.ModelDegradationStatusCompleted,
		service.ModelDegradationStatusFailed,
		service.ModelDegradationStatusCancelled,
		service.ModelDegradationTriggerScheduled,
		service.ModelDegradationRoundStatusRunning,
		service.ModelDegradationRoundStatusSuccess,
		service.ModelDegradationRoundStatusFailed,
		service.ModelDegradationRoundStatusPartialFailed,
	)
	if err != nil {
		return fmt.Errorf("recompute model audit round %d: %w", roundID, err)
	}
	return nil
}

// RecomputeModelDegradationRound 对外暴露单批次重算。
func (r *modelDegradationRepository) RecomputeModelDegradationRound(ctx context.Context, roundID int64) error {
	return r.recomputeModelDegradationRound(ctx, roundID)
}

// recomputeRunningModelDegradationRounds 重算所有 running 批次，用于残留 running 记录修复后同步状态。
func (r *modelDegradationRepository) recomputeRunningModelDegradationRounds(ctx context.Context) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	_, err := r.db.ExecContext(ctx, `
WITH agg AS (
    SELECT round_id,
           COUNT(*) FILTER (WHERE status = $1) AS running_models,
           COUNT(*) FILTER (
               WHERE status = $2 AND EXISTS (
                   SELECT 1 FROM model_audit_items i
                   WHERE i.run_id = model_audit_runs.id AND i.verdict <> '' AND i.verdict <> 'unknown'
               )
           ) AS success_models,
           COUNT(*) FILTER (
               WHERE status IN ($3, $4) OR (
                   status = $2 AND NOT EXISTS (
                       SELECT 1 FROM model_audit_items i
                       WHERE i.run_id = model_audit_runs.id AND i.verdict <> '' AND i.verdict <> 'unknown'
                   )
               )
           ) AS failed_models
    FROM model_audit_runs
    WHERE round_id IS NOT NULL AND trigger_source = $5
    GROUP BY round_id
)
UPDATE model_audit_rounds rd
SET success_models = agg.success_models,
    failed_models = agg.failed_models,
    total_models = GREATEST(rd.total_models, agg.success_models + agg.failed_models + agg.running_models),
    status = CASE
        WHEN agg.running_models > 0 THEN $6
        WHEN agg.failed_models = 0 AND agg.success_models > 0 THEN $7
        WHEN agg.success_models = 0 THEN $8
        ELSE $9
    END,
    completed_at = CASE
        WHEN agg.running_models = 0 THEN COALESCE(rd.completed_at, NOW())
        ELSE NULL
    END
FROM agg
WHERE rd.id = agg.round_id
  AND rd.status = $6`,
		service.ModelDegradationStatusRunning,
		service.ModelDegradationStatusCompleted,
		service.ModelDegradationStatusFailed,
		service.ModelDegradationStatusCancelled,
		service.ModelDegradationTriggerScheduled,
		service.ModelDegradationRoundStatusRunning,
		service.ModelDegradationRoundStatusSuccess,
		service.ModelDegradationRoundStatusFailed,
		service.ModelDegradationRoundStatusPartialFailed,
	)
	if err != nil {
		return fmt.Errorf("recompute running model audit rounds: %w", err)
	}
	return nil
}

// ListModelDegradationRoundRuns 读取批次内检测记录（可按审核状态 / 模型过滤）。
func (r *modelDegradationRepository) ListModelDegradationRoundRuns(ctx context.Context, roundID int64, reviewStatus, modelID string) ([]service.ModelDegradationRun, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	rows, err := r.db.QueryContext(ctx,
		modelDegradationRunSelect+`
WHERE r.round_id = $1
  AND r.trigger_source = $2
  AND ($3 = '' OR r.review_status = $3)
  AND ($4 = '' OR r.model_id = $4)
ORDER BY r.created_at DESC, r.id DESC`,
		roundID,
		service.ModelDegradationTriggerScheduled,
		strings.TrimSpace(reviewStatus),
		strings.TrimSpace(modelID),
	)
	if err != nil {
		return nil, fmt.Errorf("list model audit runs of round %d: %w", roundID, err)
	}
	defer func() { _ = rows.Close() }()

	runs := make([]service.ModelDegradationRun, 0, 8)
	for rows.Next() {
		run, scanErr := scanModelDegradationRun(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan model audit round run: %w", scanErr)
		}
		runs = append(runs, *run)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate model audit round runs: %w", err)
	}
	return runs, nil
}

// ListScheduledModelDegradationRounds 定时批次列表（按时间倒序），并填充筛选后的 Runs。
func (r *modelDegradationRepository) ListScheduledModelDegradationRounds(ctx context.Context, filter service.ModelDegradationRoundFilter) ([]service.ModelDegradationRound, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	var groupID sql.NullInt64
	if filter.GroupID != nil && *filter.GroupID > 0 {
		groupID = sql.NullInt64{Int64: *filter.GroupID, Valid: true}
	}
	reviewStatus := strings.TrimSpace(filter.ReviewStatus)
	modelID := strings.TrimSpace(filter.ModelID)
	rows, err := r.db.QueryContext(ctx, `
SELECT `+modelDegradationRoundColumns+`
FROM model_audit_rounds rd
WHERE ($1::bigint IS NULL OR rd.group_id = $1)
  AND ($2 = '' OR rd.status = $2)
  AND ($3 = '' OR EXISTS (
      SELECT 1 FROM model_audit_runs x
      WHERE x.round_id = rd.id AND x.trigger_source = $6 AND x.model_id = $3
  ))
  AND ($4 = '' OR EXISTS (
      SELECT 1 FROM model_audit_runs x
      WHERE x.round_id = rd.id AND x.trigger_source = $6 AND x.review_status = $4
  ) OR ($4 = $7 AND rd.error_category LIKE 'config_%'))
ORDER BY rd.created_at DESC, rd.id DESC
LIMIT $5`,
		groupID,
		strings.TrimSpace(filter.Status),
		modelID,
		reviewStatus,
		limit,
		service.ModelDegradationTriggerScheduled,
		service.ModelDegradationReviewPending,
	)
	if err != nil {
		return nil, fmt.Errorf("list model audit rounds: %w", err)
	}
	defer func() { _ = rows.Close() }()

	rounds := make([]service.ModelDegradationRound, 0, limit)
	for rows.Next() {
		round, scanErr := scanModelDegradationRound(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan model audit round: %w", scanErr)
		}
		rounds = append(rounds, *round)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate model audit rounds: %w", err)
	}
	_ = rows.Close()

	for i := range rounds {
		runs, listErr := r.ListModelDegradationRoundRuns(ctx, rounds[i].ID, reviewStatus, modelID)
		if listErr != nil {
			return nil, listErr
		}
		rounds[i].Runs = runs
	}
	return rounds, nil
}

// ListUnnotifiedModelDegradationRounds 读取尚未处理告警的失败 / 部分失败批次。
func (r *modelDegradationRepository) ListUnnotifiedModelDegradationRounds(ctx context.Context, limit int) ([]service.ModelDegradationRound, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("model audit repository database is not initialized")
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT `+modelDegradationRoundColumns+`
FROM model_audit_rounds rd
WHERE rd.status IN ($1, $2)
  AND rd.notified_at IS NULL
ORDER BY rd.created_at ASC, rd.id ASC
LIMIT $3`,
		service.ModelDegradationRoundStatusFailed,
		service.ModelDegradationRoundStatusPartialFailed,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list unnotified model audit rounds: %w", err)
	}
	defer func() { _ = rows.Close() }()

	rounds := make([]service.ModelDegradationRound, 0, limit)
	for rows.Next() {
		round, scanErr := scanModelDegradationRound(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan unnotified model audit round: %w", scanErr)
		}
		rounds = append(rounds, *round)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate unnotified model audit rounds: %w", err)
	}
	return rounds, nil
}

// MarkModelDegradationRoundNotified 标记批次已处理通知；实际发送时同步记录 alerted_at，
// 供「连续失败」冷却判断，避免把仅扫描过但未发送的批次当成已告警。
func (r *modelDegradationRepository) MarkModelDegradationRoundNotified(ctx context.Context, roundID int64, notifiedAt time.Time, alertSent bool) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	if _, err := r.db.ExecContext(ctx, `
UPDATE model_audit_rounds
SET notified_at = $2,
    alerted_at = CASE WHEN $3 THEN COALESCE(alerted_at, $2) ELSE alerted_at END
WHERE id = $1`, roundID, notifiedAt, alertSent); err != nil {
		return fmt.Errorf("mark model audit round %d notified: %w", roundID, err)
	}
	return nil
}

// HasRecentModelDegradationRoundAlert 判断该配置在 since 之后是否已发过失败告警。
func (r *modelDegradationRepository) HasRecentModelDegradationRoundAlert(ctx context.Context, scheduleID int64, since time.Time) (bool, error) {
	if r == nil || r.db == nil {
		return false, fmt.Errorf("model audit repository database is not initialized")
	}
	var exists bool
	if err := r.db.QueryRowContext(ctx, `
SELECT EXISTS (
    SELECT 1 FROM model_audit_rounds
    WHERE schedule_id = $1 AND alerted_at IS NOT NULL AND alerted_at > $2
)`, scheduleID, since).Scan(&exists); err != nil {
		return false, fmt.Errorf("check recent model audit round alert: %w", err)
	}
	return exists, nil
}

// PreviousRoundHadFailures 判断该批次之前最近一轮已完成批次是否存在失败模型。
func (r *modelDegradationRepository) PreviousRoundHadFailures(ctx context.Context, round *service.ModelDegradationRound) (bool, error) {
	if r == nil || r.db == nil {
		return false, fmt.Errorf("model audit repository database is not initialized")
	}
	if round == nil {
		return false, nil
	}
	var hadFailures bool
	if err := r.db.QueryRowContext(ctx, `
SELECT COALESCE((
    SELECT failed_models > 0
    FROM model_audit_rounds
    WHERE schedule_id = $1
      AND status <> $4
      AND (created_at < $2 OR (created_at = $2 AND id < $3))
    ORDER BY created_at DESC, id DESC
    LIMIT 1
), FALSE)`, round.ScheduleID, round.CreatedAt, round.ID, service.ModelDegradationRoundStatusRunning).Scan(&hadFailures); err != nil {
		return false, fmt.Errorf("check previous model audit round failures: %w", err)
	}
	return hadFailures, nil
}

// DeleteRoundsOlderThan 物理删除早于 cutoff 的已完结批次。
func (r *modelDegradationRepository) DeleteRoundsOlderThan(ctx context.Context, cutoff time.Time) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("model audit repository database is not initialized")
	}
	if _, err := r.db.ExecContext(ctx, `
DELETE FROM model_audit_rounds
WHERE status <> $1 AND created_at < $2`, service.ModelDegradationRoundStatusRunning, cutoff); err != nil {
		return fmt.Errorf("delete model audit rounds older than %s: %w", cutoff.Format(time.RFC3339), err)
	}
	return nil
}
