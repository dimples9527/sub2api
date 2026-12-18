package service

import "github.com/google/wire"

// LeaderboardWiringSet 注册排行榜业务服务。
var LeaderboardWiringSet = wire.NewSet(
	NewLeaderboardService,
)
