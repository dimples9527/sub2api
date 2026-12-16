package qqbotgateway

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

const (
	// DefaultQQAPIBase 是 QQ 官方机器人 OpenAPI 基础地址。
	DefaultQQAPIBase = "https://api.sgroup.qq.com"
	// DefaultQQTokenURL 是获取 AppAccessToken 的地址。
	DefaultQQTokenURL = "https://bots.qq.com/app/getAppAccessToken"
	defaultHTTPTimeout = 10 * time.Second
)

// Config 是机器人网关的运行时配置（由环境变量加载）。
type Config struct {
	AppID           string
	AppSecret       string
	APIBaseURL      string // sub2api 基地址，如 http://127.0.0.1:8080
	BotToken        string // 与 sub2api 管理端「机器人调用令牌」一致
	AllowedGroupIDs map[string]struct{}
	LogLevel        string
	QQAPIBase       string
	QQTokenURL      string
	HTTPTimeout     time.Duration
}

// LoadConfigFromEnv 读取并校验环境变量配置。
func LoadConfigFromEnv() (Config, error) {
	cfg := Config{
		AppID:       strings.TrimSpace(os.Getenv("QQBOT_APP_ID")),
		AppSecret:   strings.TrimSpace(os.Getenv("QQBOT_APP_SECRET")),
		APIBaseURL:  strings.TrimSpace(os.Getenv("QQBOT_API_BASE_URL")),
		BotToken:    strings.TrimSpace(os.Getenv("QQBOT_BOT_TOKEN")),
		LogLevel:    strings.TrimSpace(os.Getenv("QQBOT_LOG_LEVEL")),
		QQAPIBase:   strings.TrimSpace(os.Getenv("QQBOT_QQ_API_BASE")),
		QQTokenURL:  strings.TrimSpace(os.Getenv("QQBOT_QQ_TOKEN_URL")),
		HTTPTimeout: defaultHTTPTimeout,
	}
	if raw := strings.TrimSpace(os.Getenv("QQBOT_ALLOWED_GROUP_IDS")); raw != "" {
		cfg.AllowedGroupIDs = make(map[string]struct{})
		for _, part := range strings.Split(raw, ",") {
			group := strings.TrimSpace(part)
			if group != "" {
				cfg.AllowedGroupIDs[group] = struct{}{}
			}
		}
	}
	return cfg, cfg.Validate()
}

// Validate 校验必填配置并规范化默认值。
func (c *Config) Validate() error {
	c.AppID = strings.TrimSpace(c.AppID)
	c.AppSecret = strings.TrimSpace(c.AppSecret)
	c.APIBaseURL = strings.TrimRight(strings.TrimSpace(c.APIBaseURL), "/")
	c.BotToken = strings.TrimSpace(c.BotToken)
	c.QQAPIBase = strings.TrimRight(strings.TrimSpace(c.QQAPIBase), "/")
	c.QQTokenURL = strings.TrimSpace(c.QQTokenURL)

	var missing []string
	if c.AppID == "" {
		missing = append(missing, "QQBOT_APP_ID")
	}
	if c.AppSecret == "" {
		missing = append(missing, "QQBOT_APP_SECRET")
	}
	if c.APIBaseURL == "" {
		missing = append(missing, "QQBOT_API_BASE_URL")
	}
	if c.BotToken == "" {
		missing = append(missing, "QQBOT_BOT_TOKEN")
	}
	if len(missing) > 0 {
		return fmt.Errorf("缺少必填环境变量: %s", strings.Join(missing, ", "))
	}
	if !strings.HasPrefix(c.APIBaseURL, "http://") && !strings.HasPrefix(c.APIBaseURL, "https://") {
		return errors.New("QQBOT_API_BASE_URL 需以 http:// 或 https:// 开头")
	}
	if c.QQAPIBase == "" {
		c.QQAPIBase = DefaultQQAPIBase
	}
	if c.QQTokenURL == "" {
		c.QQTokenURL = DefaultQQTokenURL
	}
	if c.HTTPTimeout <= 0 {
		c.HTTPTimeout = defaultHTTPTimeout
	}
	if c.LogLevel == "" {
		c.LogLevel = "info"
	}
	return nil
}

// IsGroupAllowed 网关侧可选的群预过滤；未配置白名单时全部交给 sub2api 判定。
func (c Config) IsGroupAllowed(groupOpenID string) bool {
	if len(c.AllowedGroupIDs) == 0 {
		return true
	}
	_, ok := c.AllowedGroupIDs[strings.TrimSpace(groupOpenID)]
	return ok
}

// NewLogger 按配置的日志级别创建 slog Logger。
func NewLogger(level string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn", "warning":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
}
