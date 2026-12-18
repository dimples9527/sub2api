package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// RegisterLeaderboardRoutes 注册排行榜页面的用户接口（需要登录）。
func RegisterLeaderboardRoutes(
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

	leaderboard := authenticated.Group("/leaderboards")
	{
		leaderboard.GET("/access", h.Leaderboard.GetAccess)
		leaderboard.GET("/recharge", h.Leaderboard.GetRechargeLeaderboard)
	}
}

// registerLeaderboardAdminRoutes 注册排行榜可见性配置的管理端路由。
func registerLeaderboardAdminRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	leaderboard := admin.Group("/leaderboards/access")
	{
		leaderboard.GET("", h.Leaderboard.AdminGetAccessSettings)
		leaderboard.PUT("", h.Leaderboard.AdminUpdateAccessSettings)
	}
}
