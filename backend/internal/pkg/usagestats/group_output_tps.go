package usagestats

// BatchGroupOutputTPS 是单个分组在统计窗口内的输出 TPS 汇总。
//
// 口径与使用记录页一致：output_tokens * 1000 / duration_ms，分母为整次请求耗时
// （含首字等待），不扣减首字延迟。
//
// 统计范围是该分组下所有用户的全部请求。分组是用户共享的资源，同一个分组里
// 不同密钥打到的是同一批上游通道，单个密钥的 TPS 无法代表分组实际速度，
// 因此这里不做用户维度过滤。
type BatchGroupOutputTPS struct {
	GroupID int64 `json:"group_id"`

	// SampleCount 参与平均值计算的请求数，已按图片、计费模式与请求类型过滤。
	SampleCount int64 `json:"sample_count"`
	// AvgTPS 逐条等权平均（tok/s）。没有有效样本时为 0。
	AvgTPS float64 `json:"avg_tps"`

	// MaxTPS 满足最小样本门槛的单条最大 TPS。
	// 门槛由仓储层固定（输出 token 与耗时下限），用于剔除几十毫秒的短请求，
	// 这类样本会把 TPS 放大到没有参考价值的量级。
	MaxTPS float64 `json:"max_tps"`
	// MaxTPSSampleCount 满足门槛的请求数。为 0 时 MaxTPS 没有意义，调用方应展示占位符。
	MaxTPSSampleCount int64 `json:"max_tps_sample_count"`
}
