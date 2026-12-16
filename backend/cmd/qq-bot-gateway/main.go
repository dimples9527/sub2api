package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Wei-Shaw/sub2api/internal/qqbotgateway"
)

func main() {
	logger := qqbotgateway.NewLogger(os.Getenv("QQBOT_LOG_LEVEL"))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := qqbotgateway.LoadConfigFromEnv()
	if err != nil {
		// 未配置时进入待命而不是崩溃重启：不影响 Docker Compose 默认启动其它服务；
		// 在 .env / 环境文件中补齐 QQBOT_* 并重启网关容器后即接入 QQ。
		logger.Warn("QQ 机器人网关未配置，进入待命状态；设置 QQBOT_* 环境变量后重启即可启用", "error", err)
		<-ctx.Done()
		logger.Info("QQ 机器人网关已停止")
		return
	}
	logger = qqbotgateway.NewLogger(cfg.LogLevel)
	slog.SetDefault(logger)
	logger.Info("QQ 机器人网关启动",
		"api_base_url", cfg.APIBaseURL,
		"allowed_group_count", len(cfg.AllowedGroupIDs),
		"log_level", cfg.LogLevel,
	)

	gateway := qqbotgateway.NewGateway(cfg, logger)
	if err := gateway.Run(ctx); err != nil {
		logger.Error("QQ 机器人网关异常退出", "error", err)
		os.Exit(1)
	}
	logger.Info("QQ 机器人网关已停止")
}
