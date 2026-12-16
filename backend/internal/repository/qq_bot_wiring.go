package repository

import "github.com/google/wire"

// QQBotCheckInRepositoryProviderSet 是 QQ 群签到业务模块的仓储 Provider 集合。
var QQBotCheckInRepositoryProviderSet = wire.NewSet(
	NewQQBotCheckInRepository,
)
