package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"

	"github.com/gin-gonic/gin"
)

// registerQQBotCheckInRoutes 注册 QQ 官方机器人专用的最小权限接口（由签到模块路由统一调用）。
// 不依赖 JWT，使用 X-Bot-Token 共享令牌 + 群白名单 + IP 限流 + 服务内按人限流；
// 每个动作独立端点，只开放绑定/签到/状态/余额/解绑所需的最小能力。
func registerQQBotCheckInRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	bot := v1.Group("/bot/qq-checkin")
	bot.Use(panelRateLimiter.PublicIP())
	{
		bot.GET("/commands", h.QQBotCheckIn.BotCommands)
		bot.POST("/bind", h.QQBotCheckIn.BotBind)
		bot.POST("/checkin", h.QQBotCheckIn.BotCheckIn)
		bot.POST("/status", h.QQBotCheckIn.BotStatus)
		bot.POST("/balance", h.QQBotCheckIn.BotBalance)
		bot.POST("/unbind", h.QQBotCheckIn.BotUnbind)
	}
}
