package admin

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// SupplierUpstreamSessionSettingsHandler 管理上游登录会话提醒阈值配置。
type SupplierUpstreamSessionSettingsHandler struct {
	service *service.SupplierUpstreamSessionSettingsService
}

func NewSupplierUpstreamSessionSettingsHandler(svc *service.SupplierUpstreamSessionSettingsService) *SupplierUpstreamSessionSettingsHandler {
	return &SupplierUpstreamSessionSettingsHandler{service: svc}
}

// GetSettings 获取上游登录会话提醒阈值配置。
// GET /api/v1/admin/supplier-management/upstream-session-settings
func (h *SupplierUpstreamSessionSettingsHandler) GetSettings(c *gin.Context) {
	settings, err := h.service.GetSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, settings)
}

type updateSupplierUpstreamSessionSettingsRequest struct {
	Threshold int `json:"threshold"`
}

// UpdateSettings 更新上游登录会话提醒阈值配置。
// PUT /api/v1/admin/supplier-management/upstream-session-settings
func (h *SupplierUpstreamSessionSettingsHandler) UpdateSettings(c *gin.Context) {
	var req updateSupplierUpstreamSessionSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	updated, err := h.service.UpdateSettings(c.Request.Context(), req.Threshold)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, updated)
}
