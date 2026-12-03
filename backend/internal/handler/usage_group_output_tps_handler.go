package handler

import (
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

// batchGroupsOutputTPSTimeRanges 限制列表场景可查询的窗口。
// 列表只用于「最近速度」概览，不开放长窗口，避免大范围聚合拖慢密钥页。
var batchGroupsOutputTPSTimeRanges = map[string]time.Duration{
	"5m":  5 * time.Minute,
	"30m": 30 * time.Minute,
	"1h":  time.Hour,
	"6h":  6 * time.Hour,
	"24h": 24 * time.Hour,
}

// BatchGroupsOutputTPSRequest 是批量分组输出 TPS 查询的请求体。
type BatchGroupsOutputTPSRequest struct {
	GroupIDs []int64 `json:"group_ids" binding:"required"`
	// TimeRange 可选，默认 1h，允许 5m/30m/1h/6h/24h。
	TimeRange string `json:"time_range"`
}

// DashboardGroupsOutputTPS 返回若干分组在时间窗口内的输出 TPS。
//
// POST /api/v1/usage/dashboard/groups-output-tps
//
// 统计范围是分组下所有用户的全部请求，不做归属过滤：分组是共享资源，
// 同一分组内所有密钥走同一批上游通道，速度本身就不是某个用户私有的数据。
// 只返回聚合值（样本数、平均、最大），不含任何用户或密钥维度的明细。
func (h *UsageHandler) DashboardGroupsOutputTPS(c *gin.Context) {
	var req BatchGroupsOutputTPSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if len(req.GroupIDs) == 0 {
		response.Success(c, gin.H{"stats": map[string]any{}})
		return
	}
	// 与批量用量接口一致：限制数量，避免 SQL 参数膨胀。
	if len(req.GroupIDs) > 100 {
		response.BadRequest(c, "Too many group IDs (maximum 100 allowed)")
		return
	}

	window := time.Hour
	if raw := strings.TrimSpace(req.TimeRange); raw != "" {
		duration, ok := batchGroupsOutputTPSTimeRanges[raw]
		if !ok {
			response.BadRequest(c, "Invalid time_range, allowed values are 5m/30m/1h/6h/24h")
			return
		}
		window = duration
	}

	endTime := time.Now()
	stats, err := h.usageService.GetBatchGroupOutputTPS(
		c.Request.Context(),
		req.GroupIDs,
		endTime.Add(-window),
		endTime,
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"stats": stats})
}
