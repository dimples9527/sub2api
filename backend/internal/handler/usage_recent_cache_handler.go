package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// maxRecentCacheLogIDs 限制单次查询的记录数，与列表页默认页大小对齐。
const maxRecentCacheLogIDs = 100

// recentCacheHitRateItem 是单条使用记录的近期窗口命中率。
type recentCacheHitRateItem struct {
	ID int64 `json:"id"`
	// Rate 为窗口内各次请求命中率的简单平均（0~1）；窗口内没有 token 输入时为 null。
	Rate *float64 `json:"rate"`
	// Requests 为窗口内参与聚合的成功请求数（供诊断，页面不展示）。
	Requests int `json:"requests"`
}

// RecentCacheHitRates 返回当前用户指定使用记录所在窗口的平均缓存命中率。
//
// 聚合口径：同 API Key + 同会话、窗口端点取记录自身时间、长度见
// service.RecentCacheWindowSeconds。只允许查询本人记录。
//
// GET /api/v1/usage/recent-cache?ids=1,2,3
func (h *UsageHandler) RecentCacheHitRates(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	ids, ok := parseRecentCacheLogIDs(c)
	if !ok {
		return
	}
	if h.usageService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Usage service not available")
		return
	}

	stats, err := h.usageService.RecentCacheHitRatesForLogs(
		c.Request.Context(), ids, subject.UserID, service.RecentCacheScopeAPIKeySession,
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	items := make([]recentCacheHitRateItem, 0, len(stats))
	for id, stat := range stats {
		items = append(items, recentCacheHitRateItem{ID: id, Rate: stat.Rate, Requests: stat.Requests})
	}
	response.Success(c, gin.H{"items": items})
}

// parseRecentCacheLogIDs 解析逗号分隔的记录 id 列表。
func parseRecentCacheLogIDs(c *gin.Context) ([]int64, bool) {
	raw := strings.TrimSpace(c.Query("ids"))
	if raw == "" {
		response.BadRequest(c, "ids is required")
		return nil, false
	}
	parts := strings.Split(raw, ",")
	if len(parts) > maxRecentCacheLogIDs {
		response.BadRequest(c, "too many ids")
		return nil, false
	}
	ids := make([]int64, 0, len(parts))
	seen := make(map[int64]struct{}, len(parts))
	for _, part := range parts {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 {
			response.BadRequest(c, "Invalid id in ids")
			return nil, false
		}
		if _, duplicate := seen[id]; duplicate {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, true
}
