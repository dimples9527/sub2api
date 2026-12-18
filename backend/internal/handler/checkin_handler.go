package handler

import (
	"errors"
	"strconv"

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

// RedeemPoints 将签到积分兑换为账户余额。
func (h *CheckInHandler) RedeemPoints(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	var req struct {
		Points int64 `json:"points"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid redeem request")
		return
	}
	result, err := h.service.RedeemPoints(c.Request.Context(), userID, req.Points)
	if err != nil {
		var validationErr *service.CheckInValidationError
		if errors.As(err, &validationErr) {
			response.BadRequest(c, validationErr.Message)
			return
		}
		if errors.Is(err, service.ErrCheckInPointsInsufficient) {
			response.BadRequest(c, err.Error())
			return
		}
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// GetPointsLedger 返回当前用户的积分流水明细与汇总。
func (h *CheckInHandler) GetPointsLedger(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	parsePage := func(key string, fallback int) int {
		raw := c.Query(key)
		if raw == "" {
			return fallback
		}
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			return fallback
		}
		return value
	}
	page := parsePage("page", 1)
	pageSize := parsePage("page_size", 20)
	result, err := h.service.GetPointsLedger(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// MakeupCheckIn 补签指定日期（消耗积分）。
func (h *CheckInHandler) MakeupCheckIn(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	var req struct {
		Date string `json:"date"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid makeup request")
		return
	}
	result, err := h.service.MakeupCheckIn(c.Request.Context(), userID, req.Date)
	if err != nil {
		var validationErr *service.CheckInValidationError
		if errors.As(err, &validationErr) {
			response.BadRequest(c, validationErr.Message)
			return
		}
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, result)
}

// LuckyDraw 签到后抽幸运转盘。
func (h *CheckInHandler) LuckyDraw(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	result, err := h.service.LuckyDraw(c.Request.Context(), userID)
	if err != nil {
		var validationErr *service.CheckInValidationError
		if errors.As(err, &validationErr) {
			response.BadRequest(c, validationErr.Message)
			return
		}
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// GetEngagementData 返回成就徽章、年度热力图与满勤进度。
func (h *CheckInHandler) GetEngagementData(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	data, err := h.service.GetEngagementData(c.Request.Context(), userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, data)
}

// GetFullMonthStatus 返回当月满勤进度。
func (h *CheckInHandler) GetFullMonthStatus(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	data, err := h.service.GetFullMonthStatus(c.Request.Context(), userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, data)
}

// GetEngagementConfig 返回互动功能配置（管理端）。
func (h *CheckInHandler) GetEngagementConfig(c *gin.Context) {
	cfg, err := h.service.GetCheckInEngagementConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

// UpdateEngagementConfig 保存互动功能配置（管理端）。
func (h *CheckInHandler) UpdateEngagementConfig(c *gin.Context) {
	var cfg service.CheckInEngagementConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		response.BadRequest(c, "invalid check-in engagement config")
		return
	}
	updated, err := h.service.UpdateCheckInEngagementConfig(c.Request.Context(), &cfg)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, updated)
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

func suspiciousFilterFromQuery(c *gin.Context) service.SuspiciousCheckInFilter {
	parse := func(key string, fallback int) int {
		raw := c.Query(key)
		if raw == "" {
			return fallback
		}
		value, err := strconv.Atoi(raw)
		if err != nil {
			return fallback
		}
		return value
	}
	return service.SuspiciousCheckInFilter{
		WindowDays:    parse("window_days", 30),
		MinCheckins:   parse("min_checkins", 25),
		RechargeState: c.Query("recharge_state"),
		Page:          parse("page", 1),
		PageSize:      parse("page_size", 20),
	}
}

// GetSuspiciousUsers 返回未充值但高频签到的用户名单（管理端）。
func (h *CheckInHandler) GetSuspiciousUsers(c *gin.Context) {
	result, err := h.service.GetSuspiciousCheckInUsers(c.Request.Context(), suspiciousFilterFromQuery(c))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// ExportSuspiciousUsers 导出未充值但高频签到的用户名单（管理端）。
func (h *CheckInHandler) ExportSuspiciousUsers(c *gin.Context) {
	data, err := h.service.ExportSuspiciousCheckInUsers(c.Request.Context(), suspiciousFilterFromQuery(c))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	filename := "checkin-suspicious-" + c.Query("window_days") + ".csv"
	if filename == "checkin-suspicious-.csv" {
		filename = "checkin-suspicious-30d.csv"
	}
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Data(200, "text/csv; charset=utf-8", data)
}

func parseAdminCheckInQueryInt(c *gin.Context, key string, fallback int) int {
	raw := c.Query(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return fallback
	}
	return value
}

func parseAdminCheckInQueryInt64(c *gin.Context, key string) int64 {
	raw := c.Query(key)
	if raw == "" {
		return 0
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 1 {
		return 0
	}
	return value
}

func adminCheckInRecordFilterFromQuery(c *gin.Context) service.CheckInAdminRecordFilter {
	return service.CheckInAdminRecordFilter{
		Keyword:  c.Query("keyword"),
		UserID:   parseAdminCheckInQueryInt64(c, "user_id"),
		DateFrom: c.Query("date_from"),
		DateTo:   c.Query("date_to"),
		IsMakeup: c.Query("is_makeup"),
		Page:     parseAdminCheckInQueryInt(c, "page", 1),
		PageSize: parseAdminCheckInQueryInt(c, "page_size", 20),
	}
}

func adminCheckInLedgerFilterFromQuery(c *gin.Context) service.CheckInAdminLedgerFilter {
	return service.CheckInAdminLedgerFilter{
		Keyword:  c.Query("keyword"),
		UserID:   parseAdminCheckInQueryInt64(c, "user_id"),
		Kind:     c.Query("kind"),
		DateFrom: c.Query("date_from"),
		DateTo:   c.Query("date_to"),
		Page:     parseAdminCheckInQueryInt(c, "page", 1),
		PageSize: parseAdminCheckInQueryInt(c, "page_size", 20),
	}
}

// ListAdminRecords 分页返回全平台签到记录（管理端）。
func (h *CheckInHandler) ListAdminRecords(c *gin.Context) {
	result, err := h.service.ListAdminCheckInRecords(c.Request.Context(), adminCheckInRecordFilterFromQuery(c))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// ListAdminPointsLedger 分页返回全平台积分流水（管理端）。
func (h *CheckInHandler) ListAdminPointsLedger(c *gin.Context) {
	result, err := h.service.ListAdminCheckInPointsLedger(c.Request.Context(), adminCheckInLedgerFilterFromQuery(c))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// ListAdminPointsComposition 按用户和日期聚合返回积分组成（管理端）。
func (h *CheckInHandler) ListAdminPointsComposition(c *gin.Context) {
	result, err := h.service.ListAdminCheckInPointsComposition(c.Request.Context(), adminCheckInLedgerFilterFromQuery(c))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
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
