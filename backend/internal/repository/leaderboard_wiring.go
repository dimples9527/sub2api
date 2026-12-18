package repository

import "github.com/google/wire"

// LeaderboardWiringSet 注册排行榜仓储。
var LeaderboardWiringSet = wire.NewSet(
	NewLeaderboardRepository,
)
