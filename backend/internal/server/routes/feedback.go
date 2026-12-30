package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// RegisterFeedbackRoutes 注册意见反馈接口（用户需登录，管理端需管理员权限）。
func RegisterFeedbackRoutes(
	v1 *gin.RouterGroup,
	h *handler.FeedbackHandler,
	jwtAuth middleware.JWTAuthMiddleware,
	adminAuth middleware.AdminAuthMiddleware,
	settingService *service.SettingService,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	if h == nil {
		return
	}
	authenticated := v1.Group("")
	authenticated.Use(gin.HandlerFunc(jwtAuth))
	authenticated.Use(middleware.BackendModeUserGuard(settingService))
	authenticated.Use(panelRateLimiter.Global())

	feedback := authenticated.Group("/feedback")
	{
		feedback.GET("", h.List)
		feedback.POST("", h.Submit)
	}

	// 管理端查看与处理入口单独走管理员鉴权，不复用普通用户 JWT 组。
	admin := v1.Group("/admin/feedback")
	admin.Use(gin.HandlerFunc(adminAuth))
	admin.Use(panelRateLimiter.Global())
	{
		admin.GET("", h.AdminList)
		admin.PATCH("/:id/status", h.AdminUpdateStatus)
	}
}
