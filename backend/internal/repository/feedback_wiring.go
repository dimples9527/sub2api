package repository

import "github.com/google/wire"

// FeedbackWiringSet 注册意见反馈仓储。
var FeedbackWiringSet = wire.NewSet(
	NewFeedbackRepository,
)
