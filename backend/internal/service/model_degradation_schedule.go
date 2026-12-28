package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

const (
	modelDegradationScheduleTimezone  = "Asia/Shanghai"
	modelDegradationScheduleMaxModels = 50
)

var modelDegradationScheduleCronParser = cron.NewParser(
	cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow,
)

var modelDegradationScheduleLocation = func() *time.Location {
	if loc, err := time.LoadLocation(modelDegradationScheduleTimezone); err == nil && loc != nil {
		return loc
	}
	return time.FixedZone(modelDegradationScheduleTimezone, 8*60*60)
}()

// parseModelDegradationScheduleCron 解析 5 段 cron 表达式并固定按 Asia/Shanghai 计算。
func parseModelDegradationScheduleCron(expr string) (cron.Schedule, string, error) {
	trimmed := strings.TrimSpace(expr)
	if trimmed == "" {
		return nil, "", fmt.Errorf("请填写 cron 表达式")
	}
	schedule, err := modelDegradationScheduleCronParser.Parse(trimmed)
	if err != nil {
		return nil, "", fmt.Errorf("cron 表达式无效：%v", err)
	}
	if spec, ok := schedule.(*cron.SpecSchedule); ok {
		spec.Location = modelDegradationScheduleLocation
	}
	return schedule, trimmed, nil
}

// nextModelDegradationScheduleRun 计算 after 之后的下一次触发时间。
func nextModelDegradationScheduleRun(schedule cron.Schedule, after time.Time) time.Time {
	next := schedule.Next(after.In(modelDegradationScheduleLocation))
	if next.IsZero() {
		next = after.Add(24 * time.Hour)
	}
	return next
}

// ModelDegradationScheduleService 管理「分组定时鹈鹕测试」的配置、触发与结果审核。
type ModelDegradationScheduleService struct {
	repo       ModelDegradationRepository
	audit      *ModelDegradationService
	keyService ModelDegradationScheduleKeyService
	settings   SettingRepository
	notifier   ModelDegradationAlertNotifier
	now        func() time.Time
}

// NewModelDegradationScheduleService 创建定时鹈鹕测试服务。
func NewModelDegradationScheduleService(
	repo ModelDegradationRepository,
	audit *ModelDegradationService,
	keyService ModelDegradationScheduleKeyService,
	settings SettingRepository,
	notifier ModelDegradationAlertNotifier,
) *ModelDegradationScheduleService {
	return &ModelDegradationScheduleService{
		repo:       repo,
		audit:      audit,
		keyService: keyService,
		settings:   settings,
		notifier:   notifier,
		now:        time.Now,
	}
}

// ListSchedules 列出全部定时配置，并补充当前密钥是否仍就绪。
func (s *ModelDegradationScheduleService) ListSchedules(ctx context.Context) ([]ModelDegradationSchedule, error) {
	schedules, err := s.repo.ListModelDegradationSchedules(ctx)
	if err != nil {
		return nil, err
	}
	for i := range schedules {
		key, findErr := s.repo.FindModelDegradationScheduleKey(ctx, schedules[i].CreatedBy, schedules[i].GroupID, schedules[i].GroupName)
		if findErr != nil {
			logger.FromContext(ctx).Warn("model_degradation.schedule_key_lookup",
				zap.Error(findErr), zap.Int64("schedule_id", schedules[i].ID))
		}
		schedules[i].KeyReady = findErr == nil && key != nil
		latest, roundErr := s.repo.GetLatestModelDegradationRound(ctx, schedules[i].ID)
		if roundErr != nil {
			logger.FromContext(ctx).Warn("model_degradation.schedule_latest_round_lookup",
				zap.Error(roundErr), zap.Int64("schedule_id", schedules[i].ID))
		}
		schedules[i].LatestRound = latest
	}
	return schedules, nil
}

// GetSchedule 读取单条定时配置并补齐密钥就绪状态。
func (s *ModelDegradationScheduleService) GetSchedule(ctx context.Context, id int64) (*ModelDegradationSchedule, error) {
	schedule, err := s.repo.GetModelDegradationSchedule(ctx, id)
	if err != nil || schedule == nil {
		return schedule, err
	}
	key, findErr := s.repo.FindModelDegradationScheduleKey(ctx, schedule.CreatedBy, schedule.GroupID, schedule.GroupName)
	schedule.KeyReady = findErr == nil && key != nil
	latest, roundErr := s.repo.GetLatestModelDegradationRound(ctx, schedule.ID)
	if roundErr != nil {
		logger.FromContext(ctx).Warn("model_degradation.schedule_latest_round_lookup",
			zap.Error(roundErr), zap.Int64("schedule_id", schedule.ID))
	}
	schedule.LatestRound = latest
	return schedule, nil
}

// ListScheduleGroups 列出可作为定时测试目标的分组及其密钥就绪状态。
func (s *ModelDegradationScheduleService) ListScheduleGroups(ctx context.Context, adminID int64) ([]ModelDegradationScheduleGroup, error) {
	return s.repo.ListModelDegradationScheduleGroups(ctx, adminID)
}

// CreateGroupScheduleKey 为分组在当前管理员名下创建一条同名、绑定该分组的平台 API Key。
// 已存在同名可用密钥时直接返回已有密钥（created=false），不重复创建。
func (s *ModelDegradationScheduleService) CreateGroupScheduleKey(ctx context.Context, adminID, groupID int64) (*ModelDegradationScheduleKey, bool, error) {
	if groupID <= 0 {
		return nil, false, ErrModelDegradationScheduleGroupNotFound
	}
	group, err := s.repo.GetModelDegradationScheduleGroup(ctx, groupID)
	if err != nil {
		return nil, false, err
	}
	if group == nil {
		return nil, false, ErrModelDegradationScheduleGroupNotFound
	}
	if group.Status != "active" {
		return nil, false, fmt.Errorf("分组已停用，无法创建同名密钥")
	}
	existing, err := s.repo.FindModelDegradationScheduleKey(ctx, adminID, groupID, group.GroupName)
	if err != nil {
		return nil, false, err
	}
	if existing != nil {
		return existing, false, nil
	}
	if s.keyService == nil {
		return nil, false, fmt.Errorf("平台 API Key 服务未初始化")
	}
	keyValue, err := s.keyService.GenerateKey()
	if err != nil {
		return nil, false, fmt.Errorf("生成密钥失败：%w", err)
	}
	created, err := s.repo.CreateModelDegradationScheduleKey(ctx, adminID, groupID, group.GroupName, keyValue)
	if err != nil {
		return nil, false, err
	}
	s.keyService.InvalidateAuthCacheByKey(ctx, keyValue)
	return created, true, nil
}

// CreateSchedule 新建定时配置。
func (s *ModelDegradationScheduleService) CreateSchedule(ctx context.Context, adminID int64, input ModelDegradationScheduleInput) (*ModelDegradationSchedule, error) {
	if input.GroupID <= 0 {
		return nil, ErrModelDegradationScheduleGroupNotFound
	}
	group, err := s.repo.GetModelDegradationScheduleGroup(ctx, input.GroupID)
	if err != nil {
		return nil, err
	}
	if group == nil {
		return nil, ErrModelDegradationScheduleGroupNotFound
	}
	if group.Status != "active" {
		return nil, fmt.Errorf("分组已停用，无法创建定时配置")
	}
	existing, err := s.repo.GetModelDegradationScheduleByGroup(ctx, input.GroupID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrModelDegradationScheduleGroupExists
	}

	schedule := &ModelDegradationSchedule{
		GroupID:   group.GroupID,
		GroupName: group.GroupName,
		CreatedBy: adminID,
	}
	if err := s.applyScheduleInput(ctx, adminID, schedule, input); err != nil {
		return nil, err
	}
	if err := s.repo.CreateModelDegradationSchedule(ctx, schedule); err != nil {
		return nil, err
	}
	schedule.KeyReady = true
	return schedule, nil
}

// UpdateSchedule 更新定时配置（分组不可变，密钥归属沿用创建人）。
func (s *ModelDegradationScheduleService) UpdateSchedule(ctx context.Context, id int64, input ModelDegradationScheduleInput) (*ModelDegradationSchedule, error) {
	existing, err := s.repo.GetModelDegradationSchedule(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrModelDegradationScheduleNotFound
	}
	group, err := s.repo.GetModelDegradationScheduleGroup(ctx, existing.GroupID)
	if err != nil {
		return nil, err
	}
	if group == nil {
		return nil, ErrModelDegradationScheduleGroupNotFound
	}
	existing.GroupName = group.GroupName
	if err := s.applyScheduleInput(ctx, existing.CreatedBy, existing, input); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateModelDegradationSchedule(ctx, existing); err != nil {
		return nil, err
	}
	existing.KeyReady = true
	return s.GetSchedule(ctx, id)
}

// applyScheduleInput 校验并写入配置字段（含 cron 下次触发时间与同名密钥校验）。
func (s *ModelDegradationScheduleService) applyScheduleInput(ctx context.Context, keyOwnerID int64, schedule *ModelDegradationSchedule, input ModelDegradationScheduleInput) error {
	key, err := s.repo.FindModelDegradationScheduleKey(ctx, keyOwnerID, schedule.GroupID, schedule.GroupName)
	if err != nil {
		return err
	}
	if key == nil {
		return ErrModelDegradationScheduleKeyMissing
	}

	cronSchedule, cronExpr, err := parseModelDegradationScheduleCron(input.CronExpr)
	if err != nil {
		return err
	}
	modelIDs, err := normalizeModelDegradationScheduleModelIDs(input.ModelIDs)
	if err != nil {
		return err
	}
	protocol, err := normalizeModelDegradationProtocol(input.Protocol)
	if err != nil {
		return err
	}
	effort, err := normalizeModelDegradationReasoningEffort(input.ReasoningEffort)
	if err != nil {
		return err
	}
	timeout, err := normalizeModelDegradationRenderTimeout(input.RenderTimeoutSeconds)
	if err != nil {
		return err
	}
	maxTokens, err := normalizeModelDegradationMaxOutputTokens(input.MaxOutputTokens)
	if err != nil {
		return err
	}
	taskType := strings.TrimSpace(input.TaskType)
	taskKey := strings.TrimSpace(input.TaskKey)
	if (taskType == "") != (taskKey == "") {
		return fmt.Errorf("题目类型与题目标识需同时填写")
	}
	if taskType != "" && taskType != ModelDegradationTaskLogic && taskType != ModelDegradationTaskRender {
		return fmt.Errorf("题目类型无效：%s", taskType)
	}

	presets, err := s.audit.loadTaskPresets(ctx)
	if err != nil {
		return err
	}
	scene := ""
	switch taskType {
	case ModelDegradationTaskLogic:
		if _, ok := findModelDegradationTaskPreset(presets, taskType, taskKey); !ok {
			return fmt.Errorf("题库里找不到所选逻辑题：%s", taskKey)
		}
		// 逻辑题没有场景占位符，清空场景避免切换题型后残留。
	case ModelDegradationTaskRender:
		renderPreset, ok := findModelDegradationTaskPreset(presets, taskType, taskKey)
		if !ok {
			return fmt.Errorf("题库里找不到所选生成题：%s", taskKey)
		}
		scene, err = normalizeModelDegradationRenderSceneForPool(renderPreset.Scenes, input.Scene)
		if err != nil {
			return err
		}
	default:
		// 空值兼容存量配置：沿用题库里排序最靠前的预制生成题。
		renderPreset, ok := firstModelDegradationTaskPreset(presets, ModelDegradationTaskRender)
		if !ok {
			return fmt.Errorf("题库里没有可用的生成题")
		}
		scene, err = normalizeModelDegradationRenderSceneForPool(renderPreset.Scenes, input.Scene)
		if err != nil {
			return err
		}
	}

	schedule.Enabled = input.Enabled
	schedule.CronExpr = cronExpr
	schedule.ModelIDs = modelIDs
	schedule.Protocol = protocol
	schedule.ReasoningEffort = effort
	schedule.RenderTimeoutSeconds = timeout
	schedule.MaxOutputTokens = maxTokens
	schedule.TaskType = taskType
	schedule.TaskKey = taskKey
	schedule.Scene = scene
	now := s.now()
	if input.Enabled {
		next := nextModelDegradationScheduleRun(cronSchedule, now)
		schedule.NextRunAt = &next
	} else {
		schedule.NextRunAt = nil
	}
	return nil
}

// normalizeModelDegradationScheduleModelIDs 归一化并去重模型列表（至少一个、最多 50 个）。
func normalizeModelDegradationScheduleModelIDs(raw []string) ([]string, error) {
	seen := make(map[string]struct{}, len(raw))
	models := make([]string, 0, len(raw))
	for _, item := range raw {
		model := strings.TrimSpace(item)
		if model == "" {
			continue
		}
		if _, exists := seen[model]; exists {
			continue
		}
		seen[model] = struct{}{}
		models = append(models, model)
	}
	if len(models) == 0 {
		return nil, fmt.Errorf("请至少选择一个测试模型")
	}
	if len(models) > modelDegradationScheduleMaxModels {
		return nil, fmt.Errorf("测试模型最多 %d 个", modelDegradationScheduleMaxModels)
	}
	return models, nil
}

// DeleteSchedule 删除定时配置；历史结果保留。
func (s *ModelDegradationScheduleService) DeleteSchedule(ctx context.Context, id int64) error {
	existing, err := s.repo.GetModelDegradationSchedule(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrModelDegradationScheduleNotFound
	}
	return s.repo.DeleteModelDegradationSchedule(ctx, id)
}

// ResyncSchedules 修复启用配置缺失的 next_run_at（进程重启或数据异常兜底）。
func (s *ModelDegradationScheduleService) ResyncSchedules(ctx context.Context) error {
	schedules, err := s.repo.ListModelDegradationSchedules(ctx)
	if err != nil {
		return err
	}
	now := s.now()
	for i := range schedules {
		schedule := &schedules[i]
		if !schedule.Enabled || schedule.NextRunAt != nil {
			continue
		}
		cronSchedule, _, parseErr := parseModelDegradationScheduleCron(schedule.CronExpr)
		if parseErr != nil {
			continue
		}
		next := nextModelDegradationScheduleRun(cronSchedule, now)
		if err := s.repo.ResyncModelDegradationScheduleNextRun(ctx, schedule.ID, next); err != nil {
			logger.FromContext(ctx).Warn("model_degradation.schedule_resync_failed",
				zap.Error(err), zap.Int64("schedule_id", schedule.ID))
		}
	}
	return nil
}

// RunDue 处理所有到点的定时配置：每个配置先原子抢占本轮执行权，再触发一轮检测。
func (s *ModelDegradationScheduleService) RunDue(ctx context.Context, now time.Time) error {
	// 每分钟顺手修复残留 running 记录对应的批次状态，避免结果页一直显示执行中。
	if repairErr := s.repo.MarkStaleRunsFailed(ctx, modelDegradationStaleBaseSeconds); repairErr != nil {
		logger.FromContext(ctx).Warn("model_degradation.schedule_stale_repair_failed", zap.Error(repairErr))
	}
	schedules, err := s.repo.ListDueModelDegradationSchedules(ctx, now)
	if err != nil {
		return err
	}
	for i := range schedules {
		schedule := schedules[i]
		cronSchedule, _, parseErr := parseModelDegradationScheduleCron(schedule.CronExpr)
		if parseErr != nil {
			message := fmt.Sprintf("cron 表达式无效：%v", parseErr)
			if updateErr := s.repo.UpdateModelDegradationScheduleRuntime(ctx, schedule.ID, ModelDegradationScheduleStatusFailed, message, &now); updateErr != nil {
				logger.FromContext(ctx).Warn("model_degradation.schedule_update_failed",
					zap.Error(updateErr), zap.Int64("schedule_id", schedule.ID))
			}
			continue
		}
		nextRun := nextModelDegradationScheduleRun(cronSchedule, now)
		claimed, claimErr := s.repo.ClaimModelDegradationScheduleRun(ctx, schedule.ID, now, nextRun)
		if claimErr != nil {
			logger.FromContext(ctx).Warn("model_degradation.schedule_claim_failed",
				zap.Error(claimErr), zap.Int64("schedule_id", schedule.ID))
			continue
		}
		if !claimed {
			continue
		}
		status, message := s.triggerScheduleRound(ctx, &schedule, now, ModelDegradationRoundTriggerCron, nil)
		if err := s.repo.UpdateModelDegradationScheduleRuntime(ctx, schedule.ID, status, message, &now); err != nil {
			logger.FromContext(ctx).Warn("model_degradation.schedule_update_failed",
				zap.Error(err), zap.Int64("schedule_id", schedule.ID))
		}
	}
	// 完成/失败的批次统一在本轮扫描末尾处理告警，避免同步触发阶段发送造成阻塞。
	if notifyErr := s.NotifyFinishedRounds(ctx); notifyErr != nil {
		logger.FromContext(ctx).Warn("model_degradation.schedule_notify_failed", zap.Error(notifyErr))
	}
	return nil
}

// RunNow 立即执行一轮定时配置（不改变下次计划触发时间）。
func (s *ModelDegradationScheduleService) RunNow(ctx context.Context, id int64) (*ModelDegradationSchedule, error) {
	schedule, err := s.repo.GetModelDegradationSchedule(ctx, id)
	if err != nil {
		return nil, err
	}
	if schedule == nil {
		return nil, ErrModelDegradationScheduleNotFound
	}
	now := s.now()
	status, message := s.triggerScheduleRound(ctx, schedule, now, ModelDegradationRoundTriggerManual, nil)
	if status == ModelDegradationScheduleStatusSkipped {
		return nil, ErrModelDegradationScheduledRunInProgress
	}
	if err := s.repo.UpdateModelDegradationScheduleRuntime(ctx, schedule.ID, status, message, &now); err != nil {
		return nil, err
	}
	return s.GetSchedule(ctx, id)
}

// RetryRound 重跑某一轮中的失败模型；配置未就绪的批次则按当前配置重跑整轮模型。
// 重跑会新建一轮批次（配置类失败仍走复用降噪），不改变原批次与已有审核结果。
func (s *ModelDegradationScheduleService) RetryRound(ctx context.Context, roundID int64) (*ModelDegradationSchedule, error) {
	if roundID <= 0 {
		return nil, ErrModelDegradationRoundNotFound
	}
	round, err := s.repo.GetModelDegradationRound(ctx, roundID)
	if err != nil {
		return nil, err
	}
	if round == nil {
		return nil, ErrModelDegradationRoundNotFound
	}
	schedule, err := s.repo.GetModelDegradationSchedule(ctx, round.ScheduleID)
	if err != nil {
		return nil, err
	}
	if schedule == nil {
		return nil, ErrModelDegradationRoundScheduleMissing
	}
	runs, err := s.repo.ListModelDegradationRoundRuns(ctx, round.ID, "", "")
	if err != nil {
		return nil, err
	}
	models := make([]string, 0, len(runs))
	for i := range runs {
		if !isModelDegradationFailedRun(&runs[i]) {
			continue
		}
		modelID := strings.TrimSpace(runs[i].ModelID)
		if modelID != "" && !containsString(models, modelID) {
			models = append(models, modelID)
		}
	}
	if len(models) == 0 {
		// 配置未就绪批次没有逐模型记录，按配置里的全部模型重跑。
		if len(runs) == 0 && strings.HasPrefix(round.ErrorCategory, "config_") {
			models = append(models, schedule.ModelIDs...)
		} else {
			return nil, ErrModelDegradationRoundNoFailedModels
		}
	}
	if len(models) == 0 {
		return nil, ErrModelDegradationRoundNoFailedModels
	}

	now := s.now()
	status, message := s.triggerScheduleRound(ctx, schedule, now, ModelDegradationRoundTriggerRetry, models)
	if status == ModelDegradationScheduleStatusSkipped {
		return nil, ErrModelDegradationScheduledRunInProgress
	}
	if err := s.repo.UpdateModelDegradationScheduleRuntime(ctx, schedule.ID, status, message, &now); err != nil {
		return nil, err
	}
	return s.GetSchedule(ctx, schedule.ID)
}

// triggerScheduleRound 执行一轮定时检测：每个模型各建一条定时检测记录，并归属同一批次。
// triggerType 取值见 ModelDegradationRoundTrigger*；modelsOverride 非空时只跑这些模型（重跑失败模型）。
// 返回本轮触发状态（triggered / failed / skipped）与文案。
func (s *ModelDegradationScheduleService) triggerScheduleRound(
	ctx context.Context,
	schedule *ModelDegradationSchedule,
	now time.Time,
	triggerType string,
	modelsOverride []string,
) (string, string) {
	if triggerType == "" {
		triggerType = ModelDegradationRoundTriggerCron
	}
	active, err := s.repo.HasActiveScheduledRun(ctx, schedule.ID, modelDegradationStaleBaseSeconds)
	if err != nil {
		logger.FromContext(ctx).Warn("model_degradation.schedule_active_check_failed",
			zap.Error(err), zap.Int64("schedule_id", schedule.ID))
		return ModelDegradationScheduleStatusFailed, "检查上一轮执行状态失败：" + err.Error()
	}
	if active {
		return ModelDegradationScheduleStatusSkipped, "上一轮检测仍在执行，本轮已跳过"
	}

	models := schedule.ModelIDs
	if len(modelsOverride) > 0 {
		models = modelsOverride
	}
	if len(models) == 0 {
		return s.recordConfigFailureRound(ctx, schedule, triggerType, nil,
			ModelDegradationFailureConfigOther, "未配置测试模型", now)
	}

	// 配置预检：网关与同名密钥问题属于配置未就绪，只在批次上记一条并降噪，
	// 不再为每个模型写失败检测记录，避免待审核页被同一原因刷满。
	baseURL := s.resolveGatewayBaseURL(ctx)
	validatedBaseURL, baseURLErr := validateModelDegradationScheduledBaseURL(baseURL)
	if baseURLErr != nil {
		return s.recordConfigFailureRound(ctx, schedule, triggerType, models,
			ModelDegradationFailureConfigGateway, baseURLErr.Error(), now)
	}
	key, keyErr := s.repo.FindModelDegradationScheduleKey(ctx, schedule.CreatedBy, schedule.GroupID, schedule.GroupName)
	if keyErr != nil {
		logger.FromContext(ctx).Warn("model_degradation.schedule_key_lookup_failed",
			zap.Error(keyErr), zap.Int64("schedule_id", schedule.ID))
		return s.recordConfigFailureRound(ctx, schedule, triggerType, models,
			ModelDegradationFailureConfigKey, "查询同名密钥失败："+keyErr.Error(), now)
	}
	if key == nil || strings.TrimSpace(key.Key) == "" {
		return s.recordConfigFailureRound(ctx, schedule, triggerType, models,
			ModelDegradationFailureConfigKey, "未找到同名可用密钥，请先在配置页创建同名密钥", now)
	}

	round := &ModelDegradationRound{
		ScheduleID:    schedule.ID,
		GroupID:       schedule.GroupID,
		GroupName:     schedule.GroupName,
		TriggerType:   triggerType,
		Status:        ModelDegradationRoundStatusRunning,
		TotalModels:   len(models),
		LastAttemptAt: now,
	}
	if err := s.repo.CreateModelDegradationRound(ctx, round); err != nil {
		logger.FromContext(ctx).Warn("model_degradation.schedule_create_round_failed",
			zap.Error(err), zap.Int64("schedule_id", schedule.ID))
		return ModelDegradationScheduleStatusFailed, "创建执行批次失败：" + err.Error()
	}

	successCount := 0
	firstFailure := ""
	failureCount := 0
	for _, modelID := range models {
		input := ModelDegradationScheduledInput{
			UserID:               schedule.CreatedBy,
			ScheduleID:           schedule.ID,
			RoundID:              &round.ID,
			GroupID:              schedule.GroupID,
			GroupName:            schedule.GroupName,
			BaseURL:              validatedBaseURL,
			APIKey:               key.Key,
			ModelID:              modelID,
			Protocol:             schedule.Protocol,
			ReasoningEffort:      schedule.ReasoningEffort,
			RenderTimeoutSeconds: schedule.RenderTimeoutSeconds,
			MaxOutputTokens:      schedule.MaxOutputTokens,
			TaskType:             schedule.TaskType,
			TaskKey:              schedule.TaskKey,
			Scene:                schedule.Scene,
		}
		if _, startErr := s.audit.StartScheduled(ctx, input); startErr != nil {
			failureCount++
			if firstFailure == "" {
				firstFailure = startErr.Error()
			}
			input.FailureCategory = classifyModelDegradationScheduledFailureMessage(startErr.Error())
			if _, failErr := s.audit.RecordScheduledFailure(ctx, input, startErr.Error()); failErr != nil {
				logger.FromContext(ctx).Warn("model_degradation.schedule_record_failure_failed",
					zap.Error(failErr), zap.Int64("schedule_id", schedule.ID), zap.String("model_id", modelID))
			}
			continue
		}
		successCount++
	}

	if failureCount == 0 {
		return ModelDegradationScheduleStatusTriggered, fmt.Sprintf("已触发 %d 个模型的鹈鹕测试", successCount)
	}
	if successCount == 0 {
		return ModelDegradationScheduleStatusFailed, fmt.Sprintf("本轮 %d 个模型均未能启动：%s", failureCount, firstFailure)
	}
	return ModelDegradationScheduleStatusFailed,
		fmt.Sprintf("已触发 %d 个模型，%d 个模型启动失败：%s", successCount, failureCount, firstFailure)
}

// recordConfigFailureRound 记录配置未就绪批次（复用最近一条配置失败批次降噪）。
func (s *ModelDegradationScheduleService) recordConfigFailureRound(
	ctx context.Context,
	schedule *ModelDegradationSchedule,
	triggerType string,
	models []string,
	category, message string,
	now time.Time,
) (string, string) {
	round := &ModelDegradationRound{
		ScheduleID:    schedule.ID,
		GroupID:       schedule.GroupID,
		GroupName:     schedule.GroupName,
		TriggerType:   triggerType,
		Status:        ModelDegradationRoundStatusFailed,
		TotalModels:   len(models),
		ErrorCategory: category,
		ErrorMessage:  message,
		LastAttemptAt: now,
	}
	if err := s.repo.RecordModelDegradationConfigFailureRound(ctx, round); err != nil {
		logger.FromContext(ctx).Warn("model_degradation.schedule_record_config_failure_failed",
			zap.Error(err), zap.Int64("schedule_id", schedule.ID))
		return ModelDegradationScheduleStatusFailed, message
	}
	if round.RepeatCount > 1 {
		return ModelDegradationScheduleStatusFailed,
			fmt.Sprintf("配置未就绪（已连续 %d 次）：%s", round.RepeatCount, message)
	}
	return ModelDegradationScheduleStatusFailed, "配置未就绪：" + message
}

// isModelDegradationFailedRun 判断一条检测记录是否属于「需要重跑」的失败/未产出。
func isModelDegradationFailedRun(run *ModelDegradationRun) bool {
	if run == nil {
		return false
	}
	if run.Status == ModelDegradationStatusFailed || run.Status == ModelDegradationStatusCancelled {
		return true
	}
	return run.Status == ModelDegradationStatusCompleted &&
		(run.RenderVerdict == "" || run.RenderVerdict == ModelDegradationVerdictUnknown)
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

// resolveGatewayBaseURL 读取系统设置中的平台网关 API Base URL（未配置时返回空串，由后续校验记录失败）。
func (s *ModelDegradationScheduleService) resolveGatewayBaseURL(ctx context.Context) string {
	if s.settings == nil {
		return ""
	}
	value, err := s.settings.GetValue(ctx, SettingKeyAPIBaseURL)
	if err != nil {
		if !errors.Is(err, ErrSettingNotFound) {
			logger.FromContext(ctx).Warn("model_degradation.schedule_setting_read_failed", zap.Error(err))
		}
		return ""
	}
	return strings.TrimSpace(value)
}

// ListScheduledResults 读取定时结果页列表与审核状态计数。
func (s *ModelDegradationScheduleService) ListScheduledResults(ctx context.Context, filter ModelDegradationScheduledResultFilter) ([]ModelDegradationRun, map[string]int, error) {
	if repairErr := s.repo.MarkStaleRunsFailed(ctx, modelDegradationStaleBaseSeconds); repairErr != nil {
		logger.FromContext(ctx).Warn("model_degradation.scheduled_stale_repair_failed", zap.Error(repairErr))
	}
	runs, err := s.repo.ListScheduledModelDegradationRuns(ctx, filter)
	if err != nil {
		return nil, nil, err
	}
	counts, err := s.repo.CountScheduledModelDegradationRuns(ctx)
	if err != nil {
		return nil, nil, err
	}
	if counts == nil {
		counts = map[string]int{}
	}
	total := 0
	for _, value := range counts {
		total += value
	}
	counts["total"] = total
	return runs, counts, nil
}

// ListScheduledRounds 读取定时结果页的批次视图与审核状态计数。
func (s *ModelDegradationScheduleService) ListScheduledRounds(ctx context.Context, filter ModelDegradationRoundFilter) ([]ModelDegradationRound, map[string]int, error) {
	if repairErr := s.repo.MarkStaleRunsFailed(ctx, modelDegradationStaleBaseSeconds); repairErr != nil {
		logger.FromContext(ctx).Warn("model_degradation.scheduled_stale_repair_failed", zap.Error(repairErr))
	}
	rounds, err := s.repo.ListScheduledModelDegradationRounds(ctx, filter)
	if err != nil {
		return nil, nil, err
	}
	counts, err := s.repo.CountScheduledModelDegradationRuns(ctx)
	if err != nil {
		return nil, nil, err
	}
	if counts == nil {
		counts = map[string]int{}
	}
	total := 0
	for _, value := range counts {
		total += value
	}
	counts["total"] = total
	if rounds == nil {
		rounds = []ModelDegradationRound{}
	}
	return rounds, counts, nil
}

// ReviewScheduledResults 逐条审核定时结果（通过 / 驳回）。
// action 取值 approve / reject；只有 pending 的定时结果会流转，通过还要求检测已完成。
func (s *ModelDegradationScheduleService) ReviewScheduledResults(ctx context.Context, reviewerID int64, runIDs []int64, action, note string) (int, error) {
	var reviewStatus string
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "approve", "approved":
		reviewStatus = ModelDegradationReviewApproved
	case "reject", "rejected":
		reviewStatus = ModelDegradationReviewRejected
	default:
		return 0, ErrModelDegradationReviewInvalidAction
	}
	if len(runIDs) == 0 {
		return 0, fmt.Errorf("请选择需要审核的结果")
	}
	trimmedNote := strings.TrimSpace(note)
	updated := 0
	for _, runID := range runIDs {
		if runID <= 0 {
			continue
		}
		ok, err := s.repo.ReviewScheduledModelDegradationRun(ctx, runID, reviewStatus, reviewerID, trimmedNote)
		if err != nil {
			return updated, err
		}
		if ok {
			updated++
		}
	}
	if updated == 0 {
		return 0, ErrModelDegradationReviewNoRunnable
	}
	return updated, nil
}
