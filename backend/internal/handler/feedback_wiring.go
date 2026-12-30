package handler

import "github.com/google/wire"

// FeedbackWiringSet 注册意见反馈处理器。
var FeedbackWiringSet = wire.NewSet(
	NewFeedbackHandler,
)
