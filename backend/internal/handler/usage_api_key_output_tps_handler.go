package handler

import (
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"

	"github.com/gin-gonic/gin"
)

// batchAPIKeysOutputTPSTimeRanges 限制列表场景可查询的窗口。
// 列表只用于「最近速度」概览，不开放长窗口，避免大范围聚合拖慢密钥页。
var batchAPIKeysOutputTPSTimeRanges = map[string]time.Duration{
	"5m":  5 * time.Minute,
	"30m": 30 * time.Minute,
	"1h":  time.Hour,
	"6h":  6 * time.Hour,
	"24h": 24 * time.Hour,
}

// BatchAPIKeysOutputTPSRequest 是批量密钥输出 TPS 查询的请求体。
type BatchAPIKeysOutputTPSRequest struct {
	APIKeyIDs []int64 `json:"api_key_ids" binding:"required"`
	// TimeRange 可选，默认 1h，允许 5m/30m/1h/6h/24h。
	TimeRange string `json:"time_range"`
}

// DashboardAPIKeysOutputTPS 返回当前用户若干密钥在时间窗口内的输出 TPS。
//
// POST /api/v1/usage/dashboard/api-keys-output-tps
//
// 与 /usage/dashboard/api-keys-usage 保持同样的鉴权与数量约束：
// 只统计通过 VerifyOwnership 校验的密钥，避免越权读取他人用量。
func (h *UsageHandler) DashboardAPIKeysOutputTPS(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	var req BatchAPIKeysOutputTPSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if len(req.APIKeyIDs) == 0 {
		response.Success(c, gin.H{"stats": map[string]any{}})
		return
	}
	// 与批量用量接口一致：限制数量，避免 SQL 参数膨胀。
	if len(req.APIKeyIDs) > 100 {
		response.BadRequest(c, "Too many API key IDs (maximum 100 allowed)")
		return
	}

	window := time.Hour
	if raw := strings.TrimSpace(req.TimeRange); raw != "" {
		duration, ok := batchAPIKeysOutputTPSTimeRanges[raw]
		if !ok {
			response.BadRequest(c, "Invalid time_range, allowed values are 5m/30m/1h/6h/24h")
			return
		}
		window = duration
	}

	validAPIKeyIDs, err := h.apiKeyService.VerifyOwnership(c.Request.Context(), subject.UserID, req.APIKeyIDs)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if len(validAPIKeyIDs) == 0 {
		response.Success(c, gin.H{"stats": map[string]any{}})
		return
	}

	endTime := time.Now()
	stats, err := h.usageService.GetBatchAPIKeyOutputTPS(
		c.Request.Context(),
		validAPIKeyIDs,
		endTime.Add(-window),
		endTime,
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"stats": stats})
}
