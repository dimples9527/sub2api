package service

import "github.com/google/wire"

func ProvideSupplierAccountHealthGuardAccountStore(repo AccountRepository) supplierAccountHealthGuardAccountStore {
	return repo
}

func ProvideSupplierAccountHealthGuardTester(tester *AccountTestService) supplierAccountHealthGuardTester {
	return tester
}

func ProvideSupplierGroupSchedulingElectionAccountStore(repo AccountRepository) supplierGroupSchedulingElectionAccountStore {
	return repo
}

func ProvideSupplierGroupSchedulingElectionService(
	repository SupplierGroupSchedulingElectionRepository,
	accountStore supplierGroupSchedulingElectionAccountStore,
	abnormalNotifier SupplierGroupAccountAbnormalNotifier,
) *SupplierGroupSchedulingElectionService {
	svc := NewSupplierGroupSchedulingElectionService(repository, accountStore)
	svc.SetGroupAccountAbnormalNotifier(abnormalNotifier)
	return svc
}

func ProvideSupplierAccountHealthGuardService(
	repository SupplierAccountHealthGuardRepository,
	accountStore supplierAccountHealthGuardAccountStore,
	tester supplierAccountHealthGuardTester,
	recorder SupplierAccountHealthHistoryRecorder,
	rateLimitSvc *RateLimitService,
) *SupplierAccountHealthGuardService {
	svc := NewSupplierAccountHealthGuardService(repository, accountStore, tester)
	svc.SetHistoryRecorder(recorder)
	svc.SetErrorRecoverer(rateLimitSvc)
	return svc
}

func ProvideSupplierAccountHealthTrendService(
	repository SupplierAccountHealthHistoryRepository,
) *SupplierAccountHealthTrendService {
	return NewSupplierAccountHealthTrendService(repository, repository)
}

func ProvideSupplierAutomationService(
	repo SupplierAutomationRepository,
	lock SupplierAutomationLock,
	syncer *SupplierProviderSyncService,
	dataRepo SupplierProviderDataRepository,
	rechargeSync *SupplierProviderRechargeService,
	rateGuard *SupplierRateGuardService,
	accountRateGuard *SupplierAccountRateGuardService,
	accountHealthGuard *SupplierAccountHealthGuardService,
	accountRateGuardRepo SupplierAccountRateGuardRepository,
	groupElection *SupplierGroupSchedulingElectionService,
) *SupplierAutomationService {
	svc := NewSupplierAutomationService(repo, lock, syncer, dataRepo)
	svc.SetMonitorSyncService(syncer)
	svc.SetRechargeSyncService(rechargeSync)
	svc.SetRateGuardService(rateGuard)
	svc.SetAccountRateGuardService(accountRateGuard)
	svc.SetAccountHealthGuardService(accountHealthGuard)
	svc.SetAccountRateGuardRepository(accountRateGuardRepo)
	svc.SetGroupSchedulingElectionService(groupElection)
	return svc
}

var SupplierAccountHealthGuardWiringSet = wire.NewSet(
	ProvideSupplierAccountHealthGuardAccountStore,
	ProvideSupplierAccountHealthGuardTester,
	ProvideSupplierAccountHealthGuardService,
	ProvideSupplierAccountHealthTrendService,
	ProvideSupplierGroupSchedulingElectionAccountStore,
	ProvideSupplierGroupSchedulingElectionService,
	ProvideSupplierAutomationService,
)
