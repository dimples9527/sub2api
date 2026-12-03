package handler

import (
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

// llmMonitorGroupTPSMaxGroups 限制单次可查询的分组数，避免 URL 与 SQL 参数膨胀。
const llmMonitorGroupTPSMaxGroups = 200

// LLMMonitorGroupsOutputTPS 返回若干分组最近 1 小时的输出 TPS（平均 + 最大）。
//
// GET /api/llm-monitor/groups/output-tps?group_ids=1,2,3
//
// 与模型监控页面其他接口一致走公开路由：监控页本身对外可见，返回的只是
// 分组级聚合值（样本数、平均、最大），不含任何用户或密钥明细。
// 统计口径与 API 密钥页、运维看板一致：output_tokens*1000/duration_ms，
// 分母含首字等待；最大值由仓储层套用固定样本门槛。
func (h *UsageHandler) LLMMonitorGroupsOutputTPS(c *gin.Context) {
	ids := parseLLMMonitorGroupIDs(c.Query("group_ids"))
	if len(ids) == 0 {
		response.Success(c, gin.H{"stats": map[string]any{}})
		return
	}

	endTime := time.Now()
	stats, err := h.usageService.GetBatchGroupOutputTPS(
		c.Request.Context(),
		ids,
		endTime.Add(-time.Hour),
		endTime,
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"stats": stats})
}

// parseLLMMonitorGroupIDs 解析逗号分隔的分组 ID，忽略非法值与超限部分。
func parseLLMMonitorGroupIDs(raw string) []int64 {
	parts := strings.Split(raw, ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		ids = append(ids, id)
		if len(ids) >= llmMonitorGroupTPSMaxGroups {
			break
		}
	}
	return ids
}
