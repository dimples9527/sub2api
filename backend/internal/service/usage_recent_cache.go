package service

import "context"

// RecentCacheScope 指定「近期缓存命中率」的聚合维度。
//
// 普通用户只关心自己的调用是否吃上了上游缓存，所以按 API Key + 会话聚合；
// 管理员看的是整条供给链路的缓存表现，所以按分组聚合。
type RecentCacheScope string

const (
	// RecentCacheScopeAPIKeySession 普通用户口径：同 API Key 且同会话。
	RecentCacheScopeAPIKeySession RecentCacheScope = "api_key_session"
	// RecentCacheScopeGroup 管理员口径：同分组下所有用户的请求。
	RecentCacheScopeGroup RecentCacheScope = "group"
)

// RecentCacheWindowSeconds 是「近期」窗口长度。
//
// 取 30 分钟：能覆盖默认 5m TTL 的多次复用，也比 5 分钟稳定，不会被单次灌入
// 大段新输入的请求带偏；同时把单次查询的取数范围控制在一小时内，
// 避免列表页因为窗口过长而变慢。
const RecentCacheWindowSeconds = 1800

// RecentCacheHitRate 是一条使用记录所在「近期窗口」的聚合结果。
type RecentCacheHitRate struct {
	// Rate 是窗口内各次请求命中率的简单平均（0~1）；窗口内没有 token 输入时为 nil。
	Rate *float64
	// Requests 是窗口内参与聚合的成功请求数（供诊断，前端不展示）。
	Requests int
}

// RecentCacheHitRatesForLogs 计算指定使用记录各自所在窗口的平均缓存命中率。
//
// 这是使用记录页的派生指标，独立于列表接口：前端拿到当前页记录后按 id 单独取，
// 因此不需要改动列表 DTO，也不会拖慢导出等批量路径。
// userID > 0 时只允许计算该用户名下的记录，避免普通用户拿别人的 id 探测数据。
func (s *UsageService) RecentCacheHitRatesForLogs(
	ctx context.Context,
	logIDs []int64,
	userID int64,
	scope RecentCacheScope,
) (map[int64]RecentCacheHitRate, error) {
	if s == nil || s.usageRepo == nil || len(logIDs) == 0 {
		return map[int64]RecentCacheHitRate{}, nil
	}
	return s.usageRepo.RecentCacheHitRates(ctx, logIDs, userID, scope)
}
