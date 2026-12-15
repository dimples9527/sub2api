package admin

import "github.com/google/wire"

// SupplierUpstreamSessionSettingsWiringSet 注册上游登录会话提醒阈值配置 Handler。
var SupplierUpstreamSessionSettingsWiringSet = wire.NewSet(NewSupplierUpstreamSessionSettingsHandler)
