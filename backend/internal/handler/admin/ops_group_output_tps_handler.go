package admin

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// GetGroupOutputTPS 返回指定分组在时间窗口内的输出 TPS 统计。
//
// GET /api/v1/admin/ops/groups/output-tps?group_id=1&time_range=1h
//
// 可选参数 min_output_tokens / min_duration_ms 只影响最大 TPS 的样本门槛，
// 用于剔除几十毫秒的短请求（这类样本会把 TPS 放大到没有参考价值的量级）。
func (h *OpsHandler) GetGroupOutputTPS(c *gin.Context) {
	if h.opsService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Ops service not available")
		return
	}
	if err := h.opsService.RequireMonitoringEnabled(c.Request.Context()); err != nil {
		response.ErrorFrom(c, err)
		return
	}

	groupID, err := parseGroupOutputTPSInt64(c, "group_id")
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	startTime, endTime, err := parseOpsTimeRange(c, "1h")
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	minOutputTokens, err := parseGroupOutputTPSOptionalInt(c, "min_output_tokens", 1_000_000)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	minDurationMs, err := parseGroupOutputTPSOptionalInt(c, "min_duration_ms", 3_600_000)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	data, err := h.opsService.GetGroupOutputTPS(c.Request.Context(), &service.OpsGroupOutputTPSFilter{
		GroupID:         groupID,
		StartTime:       startTime,
		EndTime:         endTime,
		MinOutputTokens: minOutputTokens,
		MinDurationMs:   minDurationMs,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, data)
}

// parseGroupOutputTPSInt64 解析必填的正整数查询参数。
func parseGroupOutputTPSInt64(c *gin.Context, key string) (int64, error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return 0, fmt.Errorf("%s is required", key)
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("invalid %s", key)
	}
	return value, nil
}

// parseGroupOutputTPSOptionalInt 解析可选的非负整数查询参数，缺省返回 0。
func parseGroupOutputTPSOptionalInt(c *gin.Context, key string, maxValue int) (int, error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return 0, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return 0, fmt.Errorf("invalid %s", key)
	}
	if value > maxValue {
		return 0, fmt.Errorf("%s must be <= %d", key, maxValue)
	}
	return value, nil
}
