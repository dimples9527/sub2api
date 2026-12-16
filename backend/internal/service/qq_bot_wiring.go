package service

import "github.com/google/wire"

// QQBotCheckInServiceProviderSet 是 QQ 群签到业务模块的服务 Provider 集合。
var QQBotCheckInServiceProviderSet = wire.NewSet(
	NewQQBotCheckInService,
)
