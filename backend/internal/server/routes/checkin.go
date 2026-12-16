package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// RegisterCheckInRoutes 注册签到中心接口（需要登录）。
func RegisterCheckInRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	jwtAuth middleware.JWTAuthMiddleware,
	settingService *service.SettingService,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	authenticated := v1.Group("")
	authenticated.Use(gin.HandlerFunc(jwtAuth))
	authenticated.Use(middleware.BackendModeUserGuard(settingService))
	authenticated.Use(panelRateLimiter.Global())

	checkIn := authenticated.Group("/check-in")
	{
		checkIn.GET("/status", h.CheckIn.GetStatus)
		checkIn.GET("/leaderboard", h.CheckIn.GetLeaderboard)
		checkIn.POST("", h.CheckIn.CheckIn)
	}
}
