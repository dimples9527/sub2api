package handler

import "github.com/google/wire"

// LeaderboardHandlerProviderSet 注册排行榜处理器。
var LeaderboardHandlerProviderSet = wire.NewSet(
	NewLeaderboardHandler,
)
