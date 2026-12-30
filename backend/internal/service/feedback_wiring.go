package service

import "github.com/google/wire"

// FeedbackWiringSet 注册意见反馈业务服务。
var FeedbackWiringSet = wire.NewSet(
	NewFeedbackService,
)
