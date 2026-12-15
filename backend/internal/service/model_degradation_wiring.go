package service

import "github.com/google/wire"

// ModelDegradationWiringSet 注册降智检测与定时鹈鹕测试服务。
var ModelDegradationWiringSet = wire.NewSet(
	NewModelDegradationService,
	ProvideModelDegradationScheduleService,
	ProvideModelDegradationScheduler,
)

// ProvideModelDegradationScheduleService 创建定时鹈鹕测试配置与执行服务。
// 定时测试需要平台 API Key 生成能力与系统设置读取能力（读取 api_base_url）。
func ProvideModelDegradationScheduleService(
	repo ModelDegradationRepository,
	audit *ModelDegradationService,
	apiKeys *APIKeyService,
	settings SettingRepository,
	alertDispatcher SupplierModelDegradationAlertNotifier,
) *ModelDegradationScheduleService {
	notifier := newSupplierChannelAlertNotifier(alertDispatcher)
	return NewModelDegradationScheduleService(repo, audit, apiKeys, settings, notifier)
}

// ProvideModelDegradationScheduler 创建并启动定时鹈鹕测试调度器。
func ProvideModelDegradationScheduler(svc *ModelDegradationScheduleService) *ModelDegradationScheduler {
	scheduler := NewModelDegradationScheduler(svc)
	scheduler.Start()
	return scheduler
}
