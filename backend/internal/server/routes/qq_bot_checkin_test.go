package routes

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// QQ 机器人专用接口必须挂在 /api/v1/bot/qq-checkin 下且每个动作独立端点；
// 这些路由不挂 JWT，只依赖共享令牌与限流（在 handler/service 层校验）。
func TestQQBotCheckInRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handlers := &handler.Handlers{QQBotCheckIn: &handler.QQBotCheckInHandler{}}
	limiter := servermiddleware.NewPanelRateLimiter(nil, nil)

	registerQQBotCheckInRoutes(router.Group("/api/v1"), handlers, limiter)

	got := make(map[string]string)
	for _, route := range router.Routes() {
		got[route.Method+" "+route.Path] = route.Method
	}
	for _, path := range []string{
		"/api/v1/bot/qq-checkin/bind",
		"/api/v1/bot/qq-checkin/checkin",
		"/api/v1/bot/qq-checkin/status",
		"/api/v1/bot/qq-checkin/balance",
		"/api/v1/bot/qq-checkin/unbind",
	} {
		require.Contains(t, got, "POST "+path)
	}
	require.Contains(t, got, "GET /api/v1/bot/qq-checkin/commands")
	require.Len(t, got, 6)
}
