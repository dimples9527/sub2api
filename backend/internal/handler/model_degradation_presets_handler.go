package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// modelDegradationTaskPresetResponse 管理端题库条目（原始模板，不替换占位符）。
type modelDegradationTaskPresetResponse struct {
	ID        int64     `json:"id"`
	TaskType  string    `json:"task_type"`
	Key       string    `json:"key"`
	Title     string    `json:"title"`
	Prompt    string    `json:"prompt"`
	Expected  string    `json:"expected"`
	Scenes    []string  `json:"scenes"`
	SortOrder int       `json:"sort_order"`
	UpdatedAt time.Time `json:"updated_at"`
}

func modelDegradationTaskPresetToResponse(preset *service.ModelDegradationTaskPreset) modelDegradationTaskPresetResponse {
	scenes := preset.Scenes
	if scenes == nil {
		scenes = []string{}
	}
	return modelDegradationTaskPresetResponse{
		ID:        preset.ID,
		TaskType:  preset.TaskType,
		Key:       preset.Key,
		Title:     preset.Title,
		Prompt:    preset.Prompt,
		Expected:  preset.Expected,
		Scenes:    scenes,
		SortOrder: preset.SortOrder,
		UpdatedAt: preset.UpdatedAt,
	}
}

func respondModelDegradationTaskPresetError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrModelDegradationTaskPresetNotFound):
		response.NotFound(c, err.Error())
	case errors.Is(err, service.ErrModelDegradationTaskPresetKeyExists),
		errors.Is(err, service.ErrModelDegradationTaskPresetLastOfType):
		response.Error(c, http.StatusConflict, err.Error())
	default:
		response.BadRequest(c, err.Error())
	}
}

// AdminListTaskPresets 列出全部预制题（含内置默认落库后的记录）。
// GET /api/v1/admin/model-degradation/task-presets
func (h *ModelDegradationHandler) AdminListTaskPresets(c *gin.Context) {
	presets, err := h.auditService.ListTaskPresets(c.Request.Context())
	if err != nil {
		response.InternalError(c, "读取降智检测题库失败")
		return
	}
	items := make([]modelDegradationTaskPresetResponse, 0, len(presets))
	for i := range presets {
		items = append(items, modelDegradationTaskPresetToResponse(&presets[i]))
	}
	response.Success(c, gin.H{"items": items})
}

// AdminCreateTaskPreset 新建一道预制题。
// POST /api/v1/admin/model-degradation/task-presets
func (h *ModelDegradationHandler) AdminCreateTaskPreset(c *gin.Context) {
	var req service.ModelDegradationTaskPresetInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效："+err.Error())
		return
	}
	preset, err := h.auditService.CreateTaskPreset(c.Request.Context(), req)
	if err != nil {
		respondModelDegradationTaskPresetError(c, err)
		return
	}
	response.Success(c, modelDegradationTaskPresetToResponse(preset))
}

// AdminUpdateTaskPreset 更新一道预制题。
// PUT /api/v1/admin/model-degradation/task-presets/:id
func (h *ModelDegradationHandler) AdminUpdateTaskPreset(c *gin.Context) {
	presetID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || presetID <= 0 {
		response.BadRequest(c, "预制题 ID 无效")
		return
	}
	var req service.ModelDegradationTaskPresetInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效："+err.Error())
		return
	}
	preset, err := h.auditService.UpdateTaskPreset(c.Request.Context(), presetID, req)
	if err != nil {
		respondModelDegradationTaskPresetError(c, err)
		return
	}
	response.Success(c, modelDegradationTaskPresetToResponse(preset))
}

// AdminDeleteTaskPreset 删除一道预制题（每种类型至少保留一道）。
// DELETE /api/v1/admin/model-degradation/task-presets/:id
func (h *ModelDegradationHandler) AdminDeleteTaskPreset(c *gin.Context) {
	presetID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || presetID <= 0 {
		response.BadRequest(c, "预制题 ID 无效")
		return
	}
	if err := h.auditService.DeleteTaskPreset(c.Request.Context(), presetID); err != nil {
		respondModelDegradationTaskPresetError(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}
