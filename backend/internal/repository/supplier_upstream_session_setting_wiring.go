package repository

import "github.com/google/wire"

// SupplierUpstreamSessionSettingWiringSet 注册上游登录会话提醒阈值仓储。
var SupplierUpstreamSessionSettingWiringSet = wire.NewSet(NewSupplierUpstreamSessionSettingRepository)
