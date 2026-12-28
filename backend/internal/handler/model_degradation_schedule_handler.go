package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// modelDegradationScheduleResponse 定时配置响应。
type modelDegradationScheduleResponse struct {
	ID                   int64      `json:"id"`
	GroupID              int64      `json:"group_id"`
	GroupName            string     `json:"group_name"`
	Enabled              bool       `json:"enabled"`
	CronExpr             string     `json:"cron_expr"`
	ModelIDs             []string   `json:"model_ids"`
	Protocol             string     `json:"protocol"`
	ReasoningEffort      string     `json:"reasoning_effort"`
	RenderTimeoutSeconds int        `json:"render_timeout_seconds"`
	MaxOutputTokens      int        `json:"max_output_tokens"`
	TaskType             string     `json:"task_type"`
	TaskKey              string     `json:"task_key"`
	Scene                string     `json:"scene"`
	LastStatus           string     `json:"last_status"`
	LastMessage          string     `json:"last_message"`
	LastRunAt            *time.Time `json:"last_run_at,omitempty"`
	NextRunAt            *time.Time `json:"next_run_at,omitempty"`
	KeyReady             bool       `json:"key_ready"`
	CreatedBy            int64      `json:"created_by"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
	// LatestRound 最近一次定时批次汇总（含配置失败与成功 / 失败数）。
	LatestRound *modelDegradationRoundResponse `json:"latest_round,omitempty"`
}

// modelDegradationRoundResponse 定时批次响应。
type modelDegradationRoundResponse struct {
	ID            int64                         `json:"id"`
	ScheduleID    int64                         `json:"schedule_id"`
	GroupID       int64                         `json:"group_id"`
	GroupName     string                        `json:"group_name"`
	TriggerType   string                        `json:"trigger_type"`
	Status        string                        `json:"status"`
	TotalModels   int                           `json:"total_models"`
	SuccessModels int                           `json:"success_models"`
	FailedModels  int                           `json:"failed_models"`
	ErrorCategory string                        `json:"error_category"`
	ErrorMessage  string                        `json:"error_message"`
	RepeatCount   int                           `json:"repeat_count"`
	NotifiedAt    *time.Time                    `json:"notified_at,omitempty"`
	LastAttemptAt time.Time                     `json:"last_attempt_at"`
	CreatedAt     time.Time                     `json:"created_at"`
	CompletedAt   *time.Time                    `json:"completed_at,omitempty"`
	Runs          []modelDegradationRunResponse `json:"runs,omitempty"`
}

func modelDegradationRoundToResponse(round *service.ModelDegradationRound, viewerID int64) modelDegradationRoundResponse {
	runs := make([]modelDegradationRunResponse, 0, len(round.Runs))
	for i := range round.Runs {
		runs = append(runs, modelDegradationRunToResponse(&round.Runs[i], viewerID, false))
	}
	return modelDegradationRoundResponse{
		ID:            round.ID,
		ScheduleID:    round.ScheduleID,
		GroupID:       round.GroupID,
		GroupName:     round.GroupName,
		TriggerType:   round.TriggerType,
		Status:        round.Status,
		TotalModels:   round.TotalModels,
		SuccessModels: round.SuccessModels,
		FailedModels:  round.FailedModels,
		ErrorCategory: round.ErrorCategory,
		ErrorMessage:  round.ErrorMessage,
		RepeatCount:   round.RepeatCount,
		NotifiedAt:    round.NotifiedAt,
		LastAttemptAt: round.LastAttemptAt,
		CreatedAt:     round.CreatedAt,
		CompletedAt:   round.CompletedAt,
		Runs:          runs,
	}
}

func modelDegradationScheduleToResponse(schedule *service.ModelDegradationSchedule) modelDegradationScheduleResponse {
	modelIDs := schedule.ModelIDs
	if modelIDs == nil {
		modelIDs = []string{}
	}
	resp := modelDegradationScheduleResponse{
		ID:                   schedule.ID,
		GroupID:              schedule.GroupID,
		GroupName:            schedule.GroupName,
		Enabled:              schedule.Enabled,
		CronExpr:             schedule.CronExpr,
		ModelIDs:             modelIDs,
		Protocol:             schedule.Protocol,
		ReasoningEffort:      schedule.ReasoningEffort,
		RenderTimeoutSeconds: schedule.RenderTimeoutSeconds,
		MaxOutputTokens:      schedule.MaxOutputTokens,
		TaskType:             schedule.TaskType,
		TaskKey:              schedule.TaskKey,
		Scene:                schedule.Scene,
		LastStatus:           schedule.LastStatus,
		LastMessage:          schedule.LastMessage,
		LastRunAt:            schedule.LastRunAt,
		NextRunAt:            schedule.NextRunAt,
		KeyReady:             schedule.KeyReady,
		CreatedBy:            schedule.CreatedBy,
		CreatedAt:            schedule.CreatedAt,
		UpdatedAt:            schedule.UpdatedAt,
		LatestRound:          nil,
	}
	if schedule.LatestRound != nil {
		latest := modelDegradationRoundToResponse(schedule.LatestRound, 0)
		resp.LatestRound = &latest
	}
	return resp
}

type modelDegradationScheduleGroupResponse struct {
	GroupID   int64  `json:"group_id"`
	GroupName string `json:"group_name"`
	Platform  string `json:"platform"`
	Status    string `json:"status"`
	KeyReady  bool   `json:"key_ready"`
}

func respondModelDegradationScheduleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrModelDegradationScheduleNotFound),
		errors.Is(err, service.ErrModelDegradationRoundNotFound):
		response.NotFound(c, err.Error())
	case errors.Is(err, service.ErrModelDegradationScheduleGroupExists),
		errors.Is(err, service.ErrModelDegradationScheduledRunInProgress),
		errors.Is(err, service.ErrModelDegradationReviewNoRunnable),
		errors.Is(err, service.ErrModelDegradationRoundNoFailedModels),
		errors.Is(err, service.ErrModelDegradationRoundScheduleMissing):
		response.Error(c, http.StatusConflict, err.Error())
	default:
		response.BadRequest(c, err.Error())
	}
}

// AdminListSchedules 列出全部定时鹈鹕测试配置。
// GET /api/v1/admin/model-degradation/schedules
func (h *ModelDegradationHandler) AdminListSchedules(c *gin.Context) {
	schedules, err := h.scheduleService.ListSchedules(c.Request.Context())
	if err != nil {
		response.InternalError(c, "读取定时配置失败")
		return
	}
	items := make([]modelDegradationScheduleResponse, 0, len(schedules))
	for i := range schedules {
		items = append(items, modelDegradationScheduleToResponse(&schedules[i]))
	}
	response.Success(c, gin.H{"items": items})
}

// AdminListScheduleGroups 列出可作为定时测试目标的分组及密钥就绪状态。
// GET /api/v1/admin/model-degradation/schedules/groups
func (h *ModelDegradationHandler) AdminListScheduleGroups(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "请先登录")
		return
	}
	groups, err := h.scheduleService.ListScheduleGroups(c.Request.Context(), subject.UserID)
	if err != nil {
		response.InternalError(c, "读取分组列表失败")
		return
	}
	items := make([]modelDegradationScheduleGroupResponse, 0, len(groups))
	for i := range groups {
		items = append(items, modelDegradationScheduleGroupResponse{
			GroupID:   groups[i].GroupID,
			GroupName: groups[i].GroupName,
			Platform:  groups[i].Platform,
			Status:    groups[i].Status,
			KeyReady:  groups[i].KeyReady,
		})
	}
	response.Success(c, gin.H{"items": items})
}

// AdminCreateScheduleGroupKey 为分组创建同名、绑定该分组的平台 API Key。
// POST /api/v1/admin/model-degradation/schedules/groups/:group_id/key
func (h *ModelDegradationHandler) AdminCreateScheduleGroupKey(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "请先登录")
		return
	}
	groupID, err := strconv.ParseInt(c.Param("group_id"), 10, 64)
	if err != nil || groupID <= 0 {
		response.BadRequest(c, "分组 ID 无效")
		return
	}
	key, created, err := h.scheduleService.CreateGroupScheduleKey(c.Request.Context(), subject.UserID, groupID)
	if err != nil {
		respondModelDegradationScheduleError(c, err)
		return
	}
	response.Success(c, gin.H{
		"group_id":  key.GroupID,
		"key_id":    key.ID,
		"key_name":  key.Name,
		"key_ready": true,
		"created":   created,
	})
}

// AdminCreateSchedule 新建定时配置。
// POST /api/v1/admin/model-degradation/schedules
func (h *ModelDegradationHandler) AdminCreateSchedule(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "请先登录")
		return
	}
	var req service.ModelDegradationScheduleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效："+err.Error())
		return
	}
	schedule, err := h.scheduleService.CreateSchedule(c.Request.Context(), subject.UserID, req)
	if err != nil {
		respondModelDegradationScheduleError(c, err)
		return
	}
	response.Success(c, modelDegradationScheduleToResponse(schedule))
}

// AdminUpdateSchedule 更新定时配置。
// PUT /api/v1/admin/model-degradation/schedules/:id
func (h *ModelDegradationHandler) AdminUpdateSchedule(c *gin.Context) {
	scheduleID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || scheduleID <= 0 {
		response.BadRequest(c, "定时配置 ID 无效")
		return
	}
	var req service.ModelDegradationScheduleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效："+err.Error())
		return
	}
	schedule, err := h.scheduleService.UpdateSchedule(c.Request.Context(), scheduleID, req)
	if err != nil {
		respondModelDegradationScheduleError(c, err)
		return
	}
	response.Success(c, modelDegradationScheduleToResponse(schedule))
}

// AdminDeleteSchedule 删除定时配置（历史结果保留）。
// DELETE /api/v1/admin/model-degradation/schedules/:id
func (h *ModelDegradationHandler) AdminDeleteSchedule(c *gin.Context) {
	scheduleID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || scheduleID <= 0 {
		response.BadRequest(c, "定时配置 ID 无效")
		return
	}
	if err := h.scheduleService.DeleteSchedule(c.Request.Context(), scheduleID); err != nil {
		respondModelDegradationScheduleError(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// AdminRunScheduleNow 立即执行一轮定时配置。
// POST /api/v1/admin/model-degradation/schedules/:id/run
func (h *ModelDegradationHandler) AdminRunScheduleNow(c *gin.Context) {
	scheduleID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || scheduleID <= 0 {
		response.BadRequest(c, "定时配置 ID 无效")
		return
	}
	schedule, err := h.scheduleService.RunNow(c.Request.Context(), scheduleID)
	if err != nil {
		respondModelDegradationScheduleError(c, err)
		return
	}
	response.Success(c, modelDegradationScheduleToResponse(schedule))
}

// AdminListScheduledResults 读取定时结果页列表与审核状态计数。
// GET /api/v1/admin/model-degradation/scheduled-results
func (h *ModelDegradationHandler) AdminListScheduledResults(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "请先登录")
		return
	}
	filter := service.ModelDegradationScheduledResultFilter{
		ReviewStatus: strings.TrimSpace(c.Query("review_status")),
		ModelID:      strings.TrimSpace(c.Query("model_id")),
		Status:       strings.TrimSpace(c.Query("status")),
	}
	if rawGroupID := strings.TrimSpace(c.Query("group_id")); rawGroupID != "" {
		groupID, err := strconv.ParseInt(rawGroupID, 10, 64)
		if err != nil || groupID <= 0 {
			response.BadRequest(c, "分组 ID 无效")
			return
		}
		filter.GroupID = &groupID
	}
	if rawLimit := strings.TrimSpace(c.Query("limit")); rawLimit != "" {
		if limit, err := strconv.Atoi(rawLimit); err == nil {
			filter.Limit = limit
		}
	}
	runs, counts, err := h.scheduleService.ListScheduledResults(c.Request.Context(), filter)
	if err != nil {
		response.InternalError(c, "读取定时结果失败")
		return
	}
	items := make([]modelDegradationRunResponse, 0, len(runs))
	for i := range runs {
		items = append(items, modelDegradationRunToResponse(&runs[i], subject.UserID, false))
	}
	response.Success(c, gin.H{"items": items, "counts": counts})
}

type modelDegradationReviewRequest struct {
	RunIDs []int64 `json:"run_ids"`
	Action string  `json:"action"`
	Note   string  `json:"note"`
}

// AdminReviewScheduledResults 批量审核定时结果（通过 / 驳回）。
// POST /api/v1/admin/model-degradation/scheduled-results/review
func (h *ModelDegradationHandler) AdminReviewScheduledResults(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "请先登录")
		return
	}
	var req modelDegradationReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效："+err.Error())
		return
	}
	updated, err := h.scheduleService.ReviewScheduledResults(
		c.Request.Context(), subject.UserID, req.RunIDs, req.Action, req.Note,
	)
	if err != nil {
		respondModelDegradationScheduleError(c, err)
		return
	}
	response.Success(c, gin.H{"updated": updated})
}

// AdminListScheduledRounds 读取定时批次列表与审核状态计数（按轮次视图）。
// GET /api/v1/admin/model-degradation/scheduled-results/rounds
func (h *ModelDegradationHandler) AdminListScheduledRounds(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "请先登录")
		return
	}
	filter := service.ModelDegradationRoundFilter{
		ReviewStatus: strings.TrimSpace(c.Query("review_status")),
		ModelID:      strings.TrimSpace(c.Query("model_id")),
		Status:       strings.TrimSpace(c.Query("status")),
	}
	if rawGroupID := strings.TrimSpace(c.Query("group_id")); rawGroupID != "" {
		groupID, err := strconv.ParseInt(rawGroupID, 10, 64)
		if err != nil || groupID <= 0 {
			response.BadRequest(c, "分组 ID 无效")
			return
		}
		filter.GroupID = &groupID
	}
	if rawLimit := strings.TrimSpace(c.Query("limit")); rawLimit != "" {
		if limit, err := strconv.Atoi(rawLimit); err == nil {
			filter.Limit = limit
		}
	}
	rounds, counts, err := h.scheduleService.ListScheduledRounds(c.Request.Context(), filter)
	if err != nil {
		response.InternalError(c, "读取定时批次失败")
		return
	}
	items := make([]modelDegradationRoundResponse, 0, len(rounds))
	for i := range rounds {
		items = append(items, modelDegradationRoundToResponse(&rounds[i], subject.UserID))
	}
	response.Success(c, gin.H{"items": items, "counts": counts})
}

// AdminRetryScheduledRound 重跑批次中的失败模型；配置失败批次则重跑整轮模型。
// POST /api/v1/admin/model-degradation/scheduled-results/rounds/:round_id/retry
func (h *ModelDegradationHandler) AdminRetryScheduledRound(c *gin.Context) {
	roundID, err := strconv.ParseInt(c.Param("round_id"), 10, 64)
	if err != nil || roundID <= 0 {
		response.BadRequest(c, "批次 ID 无效")
		return
	}
	schedule, err := h.scheduleService.RetryRound(c.Request.Context(), roundID)
	if err != nil {
		respondModelDegradationScheduleError(c, err)
		return
	}
	response.Success(c, modelDegradationScheduleToResponse(schedule))
}
