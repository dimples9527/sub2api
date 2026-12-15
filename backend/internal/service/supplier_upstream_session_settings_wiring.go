package service

import "github.com/google/wire"

// SupplierUpstreamSessionSettingsWiringSet 注册上游登录会话提醒阈值配置服务。
var SupplierUpstreamSessionSettingsWiringSet = wire.NewSet(NewSupplierUpstreamSessionSettingsService)
