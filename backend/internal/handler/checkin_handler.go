package handler

import (
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// CheckInHandler 提供签到中心的用户接口。
type CheckInHandler struct {
	service *service.CheckInService
}

func NewCheckInHandler(service *service.CheckInService) *CheckInHandler {
	return &CheckInHandler{service: service}
}

func (h *CheckInHandler) currentUserID(c *gin.Context) (int64, bool) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return 0, false
	}
	return subject.UserID, true
}

// GetStatus 返回今日签到状态、连续天数、奖励档位和签到日期列表。
func (h *CheckInHandler) GetStatus(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	status, err := h.service.GetStatus(c.Request.Context(), userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, status)
}

// CheckIn 执行今日签到并发放奖励。
func (h *CheckInHandler) CheckIn(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	status, err := h.service.CheckIn(c.Request.Context(), userID)
	if errors.Is(err, service.ErrAlreadyCheckedIn) {
		response.BadRequest(c, "already checked in today")
		return
	}
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, status)
}

// GetConfig 返回后台可配置的签到档位与文案（管理端）。
func (h *CheckInHandler) GetConfig(c *gin.Context) {
	cfg, err := h.service.GetCheckInConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

// UpdateConfig 更新签到档位与文案（管理端）。
func (h *CheckInHandler) UpdateConfig(c *gin.Context) {
	var cfg service.CheckInConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		response.BadRequest(c, "invalid check-in config")
		return
	}
	updated, err := h.service.UpdateCheckInConfig(c.Request.Context(), &cfg)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, updated)
}

// GetLeaderboard 返回签到榜单，period 支持 total / month。
func (h *CheckInHandler) GetLeaderboard(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	period := c.Query("period")
	board, err := h.service.GetLeaderboard(c.Request.Context(), userID, period)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, board)
}
