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
		checkIn.POST("/points/redeem", h.CheckIn.RedeemPoints)
		checkIn.GET("/points/ledger", h.CheckIn.GetPointsLedger)
		checkIn.POST("/makeup", h.CheckIn.MakeupCheckIn)
		checkIn.POST("/lucky-draw", h.CheckIn.LuckyDraw)
		checkIn.GET("/engagement", h.CheckIn.GetEngagementData)
		checkIn.GET("/full-month", h.CheckIn.GetFullMonthStatus)
		// QQ 群签到：绑定码生成、绑定状态、解绑（登录用户本人操作）。
		checkIn.POST("/qq/bind-code", h.QQBotCheckIn.CreateBindCode)
		checkIn.GET("/qq/binding", h.QQBotCheckIn.GetBinding)
		checkIn.DELETE("/qq/binding", h.QQBotCheckIn.Unbind)
	}

	// QQ 官方机器人最小权限接口（无 JWT，X-Bot-Token + IP/服务内限流）。
	registerQQBotCheckInRoutes(v1, h, panelRateLimiter)
}
