package handler

import "github.com/google/wire"

// QQBotCheckInHandlerProviderSet 是 QQ 群签到业务模块的处理器 Provider 集合。
var QQBotCheckInHandlerProviderSet = wire.NewSet(
	NewQQBotCheckInHandler,
)
