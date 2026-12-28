package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/gin-gonic/gin"
)

// registerModelDegradationAdminRoutes 降智检测（模型审计）的管理端路由。
//
// 模块自有的接入点：handler 复用用户侧 ModelDegradationHandler 上的 Admin* 方法，
// 不接入全局 Setting 体系。「可见性」配置只约束普通用户读取检测历史；
// 定时鹈鹕测试的配置与结果审核均为管理端能力（按分组、按模型、定时触发）。
func registerModelDegradationAdminRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	visibility := admin.Group("/model-degradation/history-visibility")
	{
		visibility.GET("", h.ModelDegradation.AdminGetHistoryVisibility)
		visibility.PUT("/groups/:group_id", h.ModelDegradation.AdminSetHistoryGroupVisibility)
		visibility.PUT("/hosts", h.ModelDegradation.AdminSetHistoryHostVisibility)
	}

	// 单条检测结果的软删除 / 恢复：管理员可见全量并标注已删除，普通用户查询不到。
	runs := admin.Group("/model-degradation/runs")
	{
		runs.DELETE("/:id", h.ModelDegradation.AdminDeleteRun)
		runs.POST("/:id/restore", h.ModelDegradation.AdminRestoreRun)
	}

	presets := admin.Group("/model-degradation/task-presets")
	{
		presets.GET("", h.ModelDegradation.AdminListTaskPresets)
		presets.POST("", h.ModelDegradation.AdminCreateTaskPreset)
		presets.PUT("/:id", h.ModelDegradation.AdminUpdateTaskPreset)
		presets.DELETE("/:id", h.ModelDegradation.AdminDeleteTaskPreset)
	}

	schedules := admin.Group("/model-degradation/schedules")
	{
		schedules.GET("", h.ModelDegradation.AdminListSchedules)
		schedules.GET("/groups", h.ModelDegradation.AdminListScheduleGroups)
		schedules.POST("/groups/:group_id/key", h.ModelDegradation.AdminCreateScheduleGroupKey)
		schedules.POST("", h.ModelDegradation.AdminCreateSchedule)
		schedules.PUT("/:id", h.ModelDegradation.AdminUpdateSchedule)
		schedules.DELETE("/:id", h.ModelDegradation.AdminDeleteSchedule)
		schedules.POST("/:id/run", h.ModelDegradation.AdminRunScheduleNow)
	}

	scheduledResults := admin.Group("/model-degradation/scheduled-results")
	{
		scheduledResults.GET("", h.ModelDegradation.AdminListScheduledResults)
		scheduledResults.GET("/rounds", h.ModelDegradation.AdminListScheduledRounds)
		scheduledResults.POST("/review", h.ModelDegradation.AdminReviewScheduledResults)
		scheduledResults.POST("/rounds/:round_id/retry", h.ModelDegradation.AdminRetryScheduledRound)
	}
}
