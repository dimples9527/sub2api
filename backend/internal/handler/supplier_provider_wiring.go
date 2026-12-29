package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/wire"
)

func ProvideSupplierProviderSyncHandler(
	syncService *service.SupplierProviderSyncService,
	dataRepo service.SupplierProviderDataRepository,
	groupMatcher *service.SupplierProviderGroupMatcher,
	groupGuard *service.SupplierGroupGuardReconciler,
	customPlatformService service.CustomPlatformService,
	monitorGroupPlatformOverrideService service.MonitorGroupPlatformOverrideService,
	sessionLimitCache service.SessionLimitCache,
	accountRepo service.AccountRepository,
	accountMaintenance *service.SupplierAccountMaintenanceService,
) *admin.SupplierProviderSyncHandler {
	h := admin.NewSupplierProviderSyncHandler(syncService, dataRepo)
	h.SetGroupMatcher(groupMatcher)
	h.SetGroupGuard(groupGuard)
	h.SetCustomPlatformResolver(customPlatformService)
	h.SetGroupPlatformOverrideService(monitorGroupPlatformOverrideService)
	h.SetSessionEnrichment(sessionLimitCache, accountRepo)
	h.SetAccountMaintenance(accountMaintenance)
	return h
}

func ProvideSupplierProviderRechargeHandler(
	rechargeService *service.SupplierProviderRechargeService,
) *admin.SupplierProviderRechargeHandler {
	return admin.NewSupplierProviderRechargeHandler(rechargeService)
}

func ProvideSupplierProviderCostReviewHandler(svc *service.SupplierProviderCostReviewService) *admin.SupplierProviderCostReviewHandler {
	return admin.NewSupplierProviderCostReviewHandler(svc)
}

var SupplierProviderWiringSet = wire.NewSet(
	ProvideSupplierProviderSyncHandler,
	ProvideSupplierProviderRechargeHandler,
	ProvideSupplierProviderCostReviewHandler,
	admin.NewSupplierProviderAuthHandler,
)
