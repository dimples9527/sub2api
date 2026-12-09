package admin

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// maxRecentCacheLogIDs 限制单次查询的记录数，与列表页默认页大小对齐。
const maxRecentCacheLogIDs = 100

// adminRecentCacheHitRateItem 是单条使用记录的近期窗口命中率。
type adminRecentCacheHitRateItem struct {
	ID int64 `json:"id"`
	// Rate 为窗口内各次请求命中率的简单平均（0~1）；窗口内没有 token 输入时为 null。
	Rate *float64 `json:"rate"`
	// Requests 为窗口内参与聚合的成功请求数（供诊断，页面不展示）。
	Requests int `json:"requests"`
}

// RecentCacheHitRates 返回指定使用记录所在窗口的平均缓存命中率（分组口径）。
//
// 聚合口径：同 group_id 下所有用户的请求、窗口端点取记录自身时间、长度见
// service.RecentCacheWindowSeconds。受限管理员不开放该接口：分组聚合会暴露
// 其它用户的用量信息，与受限密钥的裁剪策略冲突。
//
// GET /api/v1/admin/usage/recent-cache?ids=1,2,3
func (h *UsageHandler) RecentCacheHitRates(c *gin.Context) {
	if adminaccess.RestrictedFromContext(c.Request.Context()) != nil {
		response.Forbidden(c, "Restricted admin keys cannot read group cache statistics")
		return
	}
	ids, ok := parseAdminRecentCacheLogIDs(c)
	if !ok {
		return
	}
	if h.usageService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Usage service not available")
		return
	}

	stats, err := h.usageService.RecentCacheHitRatesForLogs(
		c.Request.Context(), ids, 0, service.RecentCacheScopeGroup,
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	items := make([]adminRecentCacheHitRateItem, 0, len(stats))
	for id, stat := range stats {
		items = append(items, adminRecentCacheHitRateItem{ID: id, Rate: stat.Rate, Requests: stat.Requests})
	}
	response.Success(c, gin.H{"items": items})
}

// parseAdminRecentCacheLogIDs 解析逗号分隔的记录 id 列表。
func parseAdminRecentCacheLogIDs(c *gin.Context) ([]int64, bool) {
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
