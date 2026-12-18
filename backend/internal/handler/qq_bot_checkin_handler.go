package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	qqBotRequestBodyLimit = 4 * 1024
	qqBotReplyRuneLimit   = 500
	qqBotActionTimeout    = 5 * time.Second
)

// QQBotCheckInHandler 提供 QQ 官方机器人签到相关的三组接口：
// 用户端绑定（JWT）、机器人按动作拆分的最小权限接口（X-Bot-Token）、管理端配置（adminAuth）。
type QQBotCheckInHandler struct {
	service *service.QQBotCheckInService
}

// NewQQBotCheckInHandler 创建 QQ 群签到处理器。
func NewQQBotCheckInHandler(svc *service.QQBotCheckInService) *QQBotCheckInHandler {
	return &QQBotCheckInHandler{service: svc}
}

func (h *QQBotCheckInHandler) currentUserID(c *gin.Context) (int64, bool) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return 0, false
	}
	return subject.UserID, true
}

// CreateBindCode 生成 6 位一次性绑定码（登录用户）。
func (h *QQBotCheckInHandler) CreateBindCode(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	code, err := h.service.CreateBindCode(c.Request.Context(), userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{
		"code":       code.Code,
		"expires_at": code.ExpiresAt,
	})
}

// GetBinding 查询当前用户的 QQ 绑定状态。
func (h *QQBotCheckInHandler) GetBinding(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	binding, err := h.service.GetBinding(c.Request.Context(), userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if binding == nil {
		response.Success(c, gin.H{"bound": false})
		return
	}
	response.Success(c, gin.H{
		"bound":         true,
		"platform":      binding.Platform,
		"openid_masked": maskQQBotOpenID(binding.OpenID),
		"bound_at":      binding.CreatedAt,
	})
}

// Unbind 解除当前用户的 QQ 绑定（幂等）。
func (h *QQBotCheckInHandler) Unbind(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	if _, err := h.service.UnbindByUser(c.Request.Context(), userID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"bound": false})
}

// GetAdminConfig 返回脱敏后的 QQ 机器人配置。
func (h *QQBotCheckInHandler) GetAdminConfig(c *gin.Context) {
	cfg, err := h.service.GetConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, service.BuildQQBotCheckInConfigView(cfg))
}

type qqBotConfigUpdateRequest struct {
	Enabled              bool                        `json:"enabled"`
	BotToken             string                      `json:"bot_token"`
	GroupWhitelist       []string                    `json:"group_whitelist"`
	CooldownSeconds      int                         `json:"cooldown_seconds"`
	MaxRequestsPerMinute int                         `json:"max_requests_per_minute"`
	BindCodeTTLMinutes   int                         `json:"bind_code_ttl_minutes"`
	Triggers             service.QQBotTriggerWords   `json:"triggers"`
	Replies              service.QQBotReplyTemplates `json:"replies"`
}

// UpdateAdminConfig 校验并保存 QQ 机器人配置；bot_token 留空表示保持原值。
func (h *QQBotCheckInHandler) UpdateAdminConfig(c *gin.Context) {
	var req qqBotConfigUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid qq bot config")
		return
	}
	existing, err := h.service.GetConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	token := strings.TrimSpace(req.BotToken)
	if token == "" {
		token = existing.BotToken
	}
	updated, err := h.service.UpdateConfig(c.Request.Context(), &service.QQBotCheckInConfig{
		Enabled:              req.Enabled,
		BotToken:             token,
		GroupWhitelist:       req.GroupWhitelist,
		CooldownSeconds:      req.CooldownSeconds,
		MaxRequestsPerMinute: req.MaxRequestsPerMinute,
		BindCodeTTLMinutes:   req.BindCodeTTLMinutes,
		Triggers:             req.Triggers,
		Replies:              req.Replies,
	})
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, service.BuildQQBotCheckInConfigView(updated))
}

// ---- 机器人回调：按动作拆分的最小权限接口 ----

type qqBotEventRequest struct {
	EventID     string `json:"event_id"`
	OpenID      string `json:"openid"`
	GroupOpenID string `json:"group_openid"`
}

type qqBotBindRequest struct {
	EventID     string `json:"event_id"`
	OpenID      string `json:"openid"`
	GroupOpenID string `json:"group_openid"`
	Code        string `json:"code"`
}

// BotBind 处理群内「绑定 <绑定码>」。
func (h *QQBotCheckInHandler) BotBind(c *gin.Context) {
	payload, ok := decodeQQBotJSON[qqBotBindRequest](c)
	if !ok {
		return
	}
	if !validateQQBotEventFields(c, payload.OpenID) {
		return
	}
	if !h.authorizeBot(c, payload.GroupOpenID) {
		return
	}
	event := service.QQBotEvent{EventID: payload.EventID, OpenID: payload.OpenID, GroupOpenID: payload.GroupOpenID}
	h.runBotAction(c, func(ctx context.Context) (string, error) {
		return h.service.HandleBind(ctx, event, payload.Code)
	})
}

// BotCommands 供网关拉取触发词配置（仅校验 X-Bot-Token，只返回触发词，不含任何账号或密钥）。
func (h *QQBotCheckInHandler) BotCommands(c *gin.Context) {
	token := strings.TrimSpace(c.GetHeader("X-Bot-Token"))
	triggers, err := h.service.GetBotCommands(c.Request.Context(), token)
	if err != nil {
		if errors.Is(err, service.ErrQQBotInvalidToken) {
			response.Unauthorized(c, "invalid bot token")
			return
		}
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"triggers": triggers})
}

// BotCheckIn 处理群内「签到」。
func (h *QQBotCheckInHandler) BotCheckIn(c *gin.Context) {
	event, ok := h.readBotEvent(c)
	if !ok {
		return
	}
	h.runBotAction(c, func(ctx context.Context) (string, error) {
		return h.service.HandleCheckIn(ctx, event)
	})
}

// BotStatus 处理群内「查询 / 我的签到」（只返回汇总文案）。
func (h *QQBotCheckInHandler) BotStatus(c *gin.Context) {
	event, ok := h.readBotEvent(c)
	if !ok {
		return
	}
	h.runBotAction(c, func(ctx context.Context) (string, error) {
		return h.service.HandleStatus(ctx, event)
	})
}

// BotBalance 处理群内「余额 / 查询余额」（只读，仅返回余额文案）。
func (h *QQBotCheckInHandler) BotBalance(c *gin.Context) {
	event, ok := h.readBotEvent(c)
	if !ok {
		return
	}
	h.runBotAction(c, func(ctx context.Context) (string, error) {
		return h.service.HandleBalance(ctx, event)
	})
}

// BotUnbind 处理群内「解绑」。
func (h *QQBotCheckInHandler) BotUnbind(c *gin.Context) {
	event, ok := h.readBotEvent(c)
	if !ok {
		return
	}
	h.runBotAction(c, func(ctx context.Context) (string, error) {
		return h.service.HandleUnbind(ctx, event)
	})
}

func (h *QQBotCheckInHandler) readBotEvent(c *gin.Context) (service.QQBotEvent, bool) {
	payload, ok := decodeQQBotJSON[qqBotEventRequest](c)
	if !ok {
		return service.QQBotEvent{}, false
	}
	if !validateQQBotEventFields(c, payload.OpenID) {
		return service.QQBotEvent{}, false
	}
	if !h.authorizeBot(c, payload.GroupOpenID) {
		return service.QQBotEvent{}, false
	}
	return service.QQBotEvent{EventID: payload.EventID, OpenID: payload.OpenID, GroupOpenID: payload.GroupOpenID}, true
}

func validateQQBotEventFields(c *gin.Context, openID string) bool {
	if strings.TrimSpace(openID) == "" {
		response.BadRequest(c, "openid is required")
		return false
	}
	return true
}

func decodeQQBotJSON[T any](c *gin.Context) (T, bool) {
	var payload T
	if c.Request.Body == nil {
		response.BadRequest(c, "request body is required")
		return payload, false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, qqBotRequestBodyLimit)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			response.Error(c, http.StatusRequestEntityTooLarge, "request body too large")
		} else {
			response.BadRequest(c, "invalid request body")
		}
		return payload, false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		response.BadRequest(c, "invalid request body")
		return payload, false
	}
	return payload, true
}

func (h *QQBotCheckInHandler) authorizeBot(c *gin.Context, groupOpenID string) bool {
	token := strings.TrimSpace(c.GetHeader("X-Bot-Token"))
	err := h.service.Authorize(c.Request.Context(), token, groupOpenID)
	if err == nil {
		return true
	}
	switch {
	case errors.Is(err, service.ErrQQBotInvalidToken):
		response.Unauthorized(c, "invalid bot token")
	case errors.Is(err, service.ErrQQBotDisabled), errors.Is(err, service.ErrQQBotGroupNotAllowed):
		response.Forbidden(c, "qq bot check-in not available")
	default:
		response.ErrorFrom(c, err)
	}
	return false
}

func (h *QQBotCheckInHandler) runBotAction(c *gin.Context, action func(context.Context) (string, error)) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), qqBotActionTimeout)
	defer cancel()
	reply, err := action(ctx)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"reply": truncateQQBotReply(reply)})
}

func truncateQQBotReply(reply string) string {
	runes := []rune(reply)
	if len(runes) <= qqBotReplyRuneLimit {
		return reply
	}
	return string(runes[:qqBotReplyRuneLimit])
}

func maskQQBotOpenID(openID string) string {
	if len(openID) <= 4 {
		return "***"
	}
	if len(openID) <= 10 {
		return openID[:2] + "***" + openID[len(openID)-2:]
	}
	return openID[:4] + "***" + openID[len(openID)-4:]
}
