package handler

import (
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// LeaderboardHandler 提供排行榜用户接口与管理端可见性配置接口。
type LeaderboardHandler struct {
	service *service.LeaderboardService
}

// NewLeaderboardHandler 创建排行榜处理器。
func NewLeaderboardHandler(service *service.LeaderboardService) *LeaderboardHandler {
	return &LeaderboardHandler{service: service}
}

func (h *LeaderboardHandler) currentIdentity(c *gin.Context) (userID int64, isAdmin bool, ok bool) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return 0, false, false
	}
	role, _ := middleware2.GetUserRoleFromContext(c)
	return subject.UserID, role == service.RoleAdmin, true
}

// GetAccess 返回当前用户能否访问排行榜页面。
func (h *LeaderboardHandler) GetAccess(c *gin.Context) {
	userID, isAdmin, ok := h.currentIdentity(c)
	if !ok {
		return
	}
	allowed, err := h.service.CanAccess(c.Request.Context(), userID, isAdmin)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, service.LeaderboardAccessStatus{Allowed: allowed})
}

// GetRechargeLeaderboard 返回充值总榜（含管理员手动调增额度）。
func (h *LeaderboardHandler) GetRechargeLeaderboard(c *gin.Context) {
	userID, isAdmin, ok := h.currentIdentity(c)
	if !ok {
		return
	}
	board, err := h.service.GetRechargeLeaderboard(c.Request.Context(), userID, isAdmin)
	if err != nil {
		writeLeaderboardError(c, err)
		return
	}
	response.Success(c, board)
}

// GetSignInLeaderboard 返回周榜或月榜。
func (h *LeaderboardHandler) GetSignInLeaderboard(c *gin.Context) {
	userID, isAdmin, ok := h.currentIdentity(c)
	if !ok {
		return
	}
	board, err := h.service.GetSignInLeaderboard(c.Request.Context(), userID, isAdmin, c.Query("period"))
	if err != nil {
		writeLeaderboardError(c, err)
		return
	}
	response.Success(c, board)
}

// GetPointsLeaderboard 返回积分榜。
func (h *LeaderboardHandler) GetPointsLeaderboard(c *gin.Context) {
	userID, isAdmin, ok := h.currentIdentity(c)
	if !ok {
		return
	}
	board, err := h.service.GetPointsLeaderboard(c.Request.Context(), userID, isAdmin)
	if err != nil {
		writeLeaderboardError(c, err)
		return
	}
	response.Success(c, board)
}

func writeLeaderboardError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrLeaderboardAccessDenied) {
		response.Forbidden(c, "排行榜页面暂未开放访问")
		return
	}
	response.ErrorFrom(c, err)
}

// AdminGetAccessSettings 读取排行榜可见性配置。
func (h *LeaderboardHandler) AdminGetAccessSettings(c *gin.Context) {
	settings, err := h.service.GetAccessSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, settings)
}

// AdminUpdateAccessSettings 保存排行榜可见性配置。
func (h *LeaderboardHandler) AdminUpdateAccessSettings(c *gin.Context) {
	userID, _, ok := h.currentIdentity(c)
	if !ok {
		return
	}
	var req struct {
		DefaultAllowed bool    `json:"default_allowed"`
		AllowUserIDs   []int64 `json:"allow_user_ids"`
		DenyUserIDs    []int64 `json:"deny_user_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "排行榜可见性配置格式无效")
		return
	}
	settings, err := h.service.UpdateAccessSettings(
		c.Request.Context(),
		req.DefaultAllowed,
		req.AllowUserIDs,
		req.DenyUserIDs,
		userID,
	)
	if err != nil {
		if errors.Is(err, service.ErrLeaderboardInvalidAccessUserID) ||
			errors.Is(err, service.ErrLeaderboardTooManyAccessUsers) {
			response.BadRequest(c, err.Error())
			return
		}
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, settings)
}

// AdminGetRuleSettings 读取排行榜脱敏规则配置。
func (h *LeaderboardHandler) AdminGetRuleSettings(c *gin.Context) {
	settings, err := h.service.GetRuleSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, settings)
}

// AdminUpdateRuleSettings 保存排行榜脱敏规则配置。
func (h *LeaderboardHandler) AdminUpdateRuleSettings(c *gin.Context) {
	userID, _, ok := h.currentIdentity(c)
	if !ok {
		return
	}
	var req struct {
		MaskPrefixLength int `json:"mask_prefix_length"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "排行榜脱敏规则配置格式无效")
		return
	}
	settings, err := h.service.UpdateRuleSettings(c.Request.Context(), req.MaskPrefixLength, userID)
	if err != nil {
		if errors.Is(err, service.ErrLeaderboardInvalidMaskPrefix) {
			response.BadRequest(c, err.Error())
			return
		}
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, settings)
}
