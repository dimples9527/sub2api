package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const (
	// supplierAccountCostBatchSize 与上游 api-keys-usage 的单次上限一致（最多 100 个 key）。
	supplierAccountCostBatchSize = 100
	// 单次同步扫描的账号量上限：数据异常时不至于把任务拖到超时。
	supplierAccountCostPageSize = 500
	supplierAccountCostMaxPages = 20
)

// 账号成本明细与事件查询的读模型。
type SupplierAccountCostListParams struct {
	ProviderID  int64
	AccountID   int64
	Search      string
	StartDate   time.Time
	EndDate     time.Time
	OnlyOverrun bool
	// SortBy / SortOrder 走白名单，未命中时回落默认排序（日期倒序），不接受任意列名。
	SortBy    string
	SortOrder string
	Page      int
	PageSize  int
}

// SupplierAccountCostItem 是「某个上游账号在某一天」的成本对比行。
type SupplierAccountCostItem struct {
	StatDate       string   `json:"stat_date"`
	ProviderID     int64    `json:"provider_id"`
	ProviderName   string   `json:"provider_name"`
	AccountID      int64    `json:"account_id"`
	AccountName    string   `json:"account_name"`
	UpstreamKey    string   `json:"upstream_account_key"`
	UpstreamCost   *float64 `json:"upstream_cost"`
	LocalCost      *float64 `json:"local_cost"`
	// Profit = 本地成本 - 上游成本。正数代表收益（本地收得比上游多），
	// 负数代表亏损；本地成本取不到时为 null，不能按 0 参与计算。
	Profit         *float64 `json:"profit"`
	HasActiveAlert bool     `json:"has_active_alert"`
}

// SupplierAccountCostSummary 是当前筛选范围内的合计，随列表一起返回，
// 让页面不必自己累加分页数据（那样只能得到当前页的合计）。
type SupplierAccountCostSummary struct {
	UpstreamCost float64 `json:"upstream_cost"`
	LocalCost    float64 `json:"local_cost"`
	// Profit 为正表示整体有收益。
	Profit float64 `json:"profit"`
	// LossAlertDays 是「亏损且亏损额超过账号阈值」的行数，也就是真正会触发预警的天数。
	LossAlertDays int64 `json:"loss_alert_days"`
	AccountCount  int64 `json:"account_count"`
}

type SupplierAccountCostListResult struct {
	Items    []SupplierAccountCostItem  `json:"items"`
	Total    int64                      `json:"total"`
	Page     int                        `json:"page"`
	PageSize int                        `json:"page_size"`
	Summary  SupplierAccountCostSummary `json:"summary"`
}

type SupplierAccountCostAlertListParams struct {
	ProviderID int64
	AccountID  int64
	Status     string
	StartDate  time.Time
	EndDate    time.Time
	SortBy     string
	SortOrder  string
	Page       int
	PageSize   int
}

type SupplierAccountCostAlertListResult struct {
	Items    []SupplierAccountCostAlertEvent `json:"items"`
	Total    int64                           `json:"total"`
	Page     int                             `json:"page"`
	PageSize int                             `json:"page_size"`
}

// ListAccountCosts 查询 key 级成本历史，供账号成本明细页使用。
func (s *SupplierProviderSyncService) ListAccountCosts(ctx context.Context, params SupplierAccountCostListParams) (SupplierAccountCostListResult, error) {
	return s.dataRepo.ListAccountCosts(ctx, params)
}

// ListAccountCostAlertEvents 查询账号级超额事件历史。
func (s *SupplierProviderSyncService) ListAccountCostAlertEvents(ctx context.Context, params SupplierAccountCostAlertListParams) (SupplierAccountCostAlertListResult, error) {
	return s.dataRepo.ListAccountCostAlertEvents(ctx, params)
}

// SyncAccountCost 同步单个供应商的 key 级成本并落库，成功后在账号维度评估超额。
func (s *SupplierProviderSyncService) SyncAccountCost(ctx context.Context, providerID int64, day time.Time, trigger string) (SupplierProviderSyncResult, error) {
	return s.syncWithLock(ctx, providerID, func(provider *SupplierProvider) (SupplierProviderSyncResult, error) {
		return s.syncAccountCostStage(ctx, provider, s.providerPassword(provider), day, trigger, true)
	})
}

// SyncAllEnabledAccountCosts 依次同步所有启用供应商的 key 级成本。
//
// 串行而不是并发：每次同步都要登录上游拿会话，并发只会把登录接口打成风控。
// 单个供应商失败不影响其余供应商。
func (s *SupplierProviderSyncService) SyncAllEnabledAccountCosts(ctx context.Context, trigger string) (SupplierProviderSyncResult, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceSync)
	startedAt := time.Now()
	enabled := true
	providers, _, err := s.providerRepo.List(ctx, SupplierProviderListParams{Enabled: &enabled, Page: 1, PageSize: 1000})
	if err != nil {
		return SupplierProviderSyncResult{}, fmt.Errorf("list enabled suppliers for account cost: %w", err)
	}
	result := SupplierProviderSyncResult{Scope: SupplierSyncScopeAccountCost, Status: SupplierSyncStatusSuccess, StartedAt: startedAt}
	var firstErr error
	for _, provider := range providers {
		synced, syncErr := s.SyncAccountCost(ctx, provider.ID, time.Now(), trigger)
		result.Counts.CheckedCount++
		switch {
		case syncErr != nil || synced.Status == SupplierSyncStatusFailed:
			if firstErr == nil {
				if syncErr != nil {
					firstErr = syncErr
				} else {
					firstErr = fmt.Errorf("supplier %s account cost sync failed: %s", provider.Name, synced.Message)
				}
			}
		case synced.Status == SupplierSyncStatusSkipped:
			result.Counts.SkippedCount++
		default:
			result.Counts.UpdatedCount++
		}
	}
	result.FinishedAt = time.Now()
	if firstErr != nil {
		result.Status = SupplierSyncStatusFailed
		result.Message = firstErr.Error()
	}
	return result, firstErr
}

func (s *SupplierProviderSyncService) syncAccountCostStage(ctx context.Context, provider *SupplierProvider, password string, day time.Time, trigger string, createRun bool) (SupplierProviderSyncResult, error) {
	startedAt := time.Now()
	result := SupplierProviderSyncResult{ProviderID: provider.ID, ProviderName: provider.Name, Scope: SupplierSyncScopeAccountCost, Status: SupplierSyncStatusRunning, StartedAt: startedAt}
	run := &SupplierProviderSyncRun{ProviderID: provider.ID, SyncScope: SupplierSyncScopeAccountCost, TriggerSource: normalizeSupplierSyncTrigger(trigger), Status: SupplierSyncStatusRunning, StartedAt: startedAt}
	if createRun {
		if err := s.dataRepo.CreateSyncRun(ctx, run); err != nil {
			err = fmt.Errorf("create supplier account cost sync run: %w", err)
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
			return result, err
		}
	}
	statDay := day
	if statDay.IsZero() {
		statDay = startedAt
	}

	finish := func(status, message string, counts SupplierSyncCounts, stageErr error) (SupplierProviderSyncResult, error) {
		result.Status = status
		result.Message = message
		result.Counts = counts
		result.FinishedAt = time.Now()
		if createRun {
			finishedAt := result.FinishedAt
			run.Status = status
			run.Counts = counts
			run.ErrorMessage = message
			run.FinishedAt = &finishedAt
			if finishErr := s.dataRepo.FinishSyncRun(ctx, run); finishErr != nil && stageErr == nil {
				stageErr = fmt.Errorf("finish supplier account cost sync run: %w", finishErr)
				result.Status = SupplierSyncStatusFailed
				result.Message = stageErr.Error()
			}
		}
		return result, stageErr
	}

	// 两条取数路径：
	//   1. byGroup —— 「分组即账号」型供应商（newapi）：按账号的 group_key 取分组花费。
	//   2. byKey   —— 常规供应商（sub2api）：按数字 key ID 取 key 级用量。
	// 优先按供应商能力选择 byGroup：注册表统一实现了两条路径的调用方法，不能只看
	// 接口断言（否则 sub2api 也会被当成 byGroup），要结合 SupportsAccountCostByGroup 判断。
	// 两者都不支持才跳过。
	groupClient, hasGroupClient := s.remote.(SupplierProviderRemoteAccountCostByGroupClient)
	keyClient, byKey := s.remote.(SupplierProviderRemoteAccountCostClient)
	byGroup := hasGroupClient
	if capability, ok := s.remote.(SupplierProviderRemoteAccountCostByGroupCapability); ok {
		byGroup = hasGroupClient && capability.SupportsAccountCostByGroup(provider)
	}
	if !byGroup && !byKey {
		return finish(SupplierSyncStatusSkipped, "当前供应商类型未实现账号成本拉取", SupplierSyncCounts{}, nil)
	}

	SupplierSyncProgress(ctx, SupplierSyncProgressStageSession, "正在获取或复用上游登录会话", nil)
	accounts, listErr := s.listAccountsForAccountCost(ctx, provider.ID)
	if listErr != nil {
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, listErr)
		return finish(SupplierSyncStatusFailed, listErr.Error(), SupplierSyncCounts{}, listErr)
	}
	if len(accounts) == 0 {
		return finish(SupplierSyncStatusSkipped, "该供应商没有启用的上游账号", SupplierSyncCounts{}, nil)
	}

	rows := make([]SupplierProviderAccountCostRow, len(accounts))
	for index, account := range accounts {
		rows[index] = SupplierProviderAccountCostRow{
			AccountID:   account.ID,
			AccountName: account.Name,
			UpstreamKey: account.UpstreamKey,
			LocalCost:   account.LocalCost,
		}
	}

	// costByRowIndex 是两条路径的统一产出：行下标 → 上游当日成本。
	costByRowIndex := make(map[int]float64, len(accounts))
	checkedCount := 0
	if byGroup {
		// 按 group_key 取数：账号没配分组时跳过，不能拿空 key 去查全部。
		groupKeys := make([]string, 0, len(accounts))
		groupIndexes := make([]int, 0, len(accounts))
		for index, account := range accounts {
			key := strings.TrimSpace(account.GroupKey)
			if key == "" {
				continue
			}
			groupKeys = append(groupKeys, key)
			groupIndexes = append(groupIndexes, index)
		}
		checkedCount = len(groupKeys)
		if checkedCount > 0 {
			SupplierSyncProgress(ctx, SupplierSyncProgressStageCost, fmt.Sprintf("正在请求 %d 个分组的当日用量", checkedCount), nil)
			batch, batchErr := groupClient.FetchAccountCostsByGroup(ctx, provider, password, statDay, groupKeys)
			if batchErr != nil {
				SupplierSyncProgressFail(ctx, SupplierSyncProgressStageCost, batchErr)
				return finish(SupplierSyncStatusFailed, batchErr.Error(), SupplierSyncCounts{CheckedCount: checkedCount}, batchErr)
			}
			for position, index := range groupIndexes {
				cost, exists := batch[groupKeys[position]]
				if exists {
					costByRowIndex[index] = cost
				}
			}
		}
	} else {
		keyIndexes := make([]int, 0, len(accounts))
		keyIDs := make([]int64, 0, len(accounts))
		for index, account := range accounts {
			keyID, parseErr := strconv.ParseInt(strings.TrimSpace(account.UpstreamKey), 10, 64)
			if parseErr != nil || keyID <= 0 {
				// 上游账号标识不是数字 ID 时查不到成本，保持 nil 让页面显示「—」。
				continue
			}
			keyIndexes = append(keyIndexes, index)
			keyIDs = append(keyIDs, keyID)
		}
		checkedCount = len(keyIDs)
		if checkedCount == 0 {
			return finish(SupplierSyncStatusSkipped, "上游账号标识不是数字 ID，无法查询 key 级成本", SupplierSyncCounts{}, nil)
		}
		SupplierSyncProgress(ctx, SupplierSyncProgressStageCost, fmt.Sprintf("正在请求 %d 个上游 key 的当日用量", checkedCount), nil)
		costs := make(map[int64]float64, checkedCount)
		for start := 0; start < checkedCount; start += supplierAccountCostBatchSize {
			end := start + supplierAccountCostBatchSize
			if end > checkedCount {
				end = checkedCount
			}
			batch, batchErr := keyClient.FetchAccountCosts(ctx, provider, password, keyIDs[start:end])
			if errors.Is(batchErr, ErrSupplierProviderAccountCostUnsupported) {
				return finish(SupplierSyncStatusSkipped, "当前供应商类型未实现账号成本拉取", SupplierSyncCounts{}, nil)
			}
			if batchErr != nil {
				SupplierSyncProgressFail(ctx, SupplierSyncProgressStageCost, batchErr)
				return finish(SupplierSyncStatusFailed, batchErr.Error(), SupplierSyncCounts{CheckedCount: checkedCount}, batchErr)
			}
			for keyID, cost := range batch {
				costs[keyID] = cost
			}
		}
		for position, index := range keyIndexes {
			cost, exists := costs[keyIDs[position]]
			if exists {
				costByRowIndex[index] = cost
			}
		}
	}

	// 只写拿到上游成本的行：写 0 会被预警判成「上游没花钱」，把真实超额掩盖掉。
	persistRows := make([]SupplierProviderAccountCostRow, 0, len(costByRowIndex))
	for index, cost := range costByRowIndex {
		value := cost
		rows[index].UpstreamCost = &value
		persistRows = append(persistRows, rows[index])
	}
	if len(persistRows) == 0 {
		return finish(SupplierSyncStatusSkipped, "上游未返回任何账号的当日用量", SupplierSyncCounts{CheckedCount: checkedCount}, nil)
	}

	SupplierSyncProgress(ctx, SupplierSyncProgressStagePersist, fmt.Sprintf("正在写入 %d 个账号的成本快照", len(persistRows)), nil)
	if writeErr := s.dataRepo.UpsertAccountCosts(ctx, provider.ID, statDay, persistRows, time.Now().UTC()); writeErr != nil {
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, writeErr)
		return finish(SupplierSyncStatusFailed, writeErr.Error(), SupplierSyncCounts{CheckedCount: checkedCount}, writeErr)
	}

	// 预警是旁路能力：评估失败只记日志，不能把已经落库的成功同步翻成失败。
	s.evaluateAccountCostAlerts(ctx, provider, statDay, rows)

	SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePersist, "账号成本同步完成")
	return finish(SupplierSyncStatusSuccess,
		fmt.Sprintf("已同步 %d 个账号的当日成本", len(persistRows)),
		SupplierSyncCounts{CheckedCount: checkedCount, UpdatedCount: len(persistRows)}, nil)
}

// listAccountsForAccountCost 分页取回该供应商所有启用账号，供成本同步使用。
func (s *SupplierProviderSyncService) listAccountsForAccountCost(ctx context.Context, providerID int64) ([]SupplierProviderAccount, error) {
	active := true
	accounts := make([]SupplierProviderAccount, 0, supplierAccountCostPageSize)
	for page := 1; page <= supplierAccountCostMaxPages; page++ {
		result, err := s.dataRepo.ListAccounts(ctx, SupplierProviderDataListParams{
			ProviderID: providerID,
			Active:     &active,
			Page:       page,
			PageSize:   supplierAccountCostPageSize,
		})
		if err != nil {
			return nil, fmt.Errorf("list supplier accounts for account cost: %w", err)
		}
		accounts = append(accounts, result.Items...)
		if len(result.Items) < supplierAccountCostPageSize || int64(len(accounts)) >= result.Total {
			break
		}
	}
	return accounts, nil
}

// evaluateAccountCostAlerts 逐账号评估成本超额。
//
// 只评估上游与本地都拿到数值的账号：本地未匹配时无法判断「本地到底有没有消费」，
// 拿 0 去减会把每个未匹配账号都报成超额。
func (s *SupplierProviderSyncService) evaluateAccountCostAlerts(ctx context.Context, provider *SupplierProvider, statDay time.Time, rows []SupplierProviderAccountCostRow) {
	if s.costAlertHandler == nil || provider == nil {
		return
	}
	for _, row := range rows {
		if row.UpstreamCost == nil || row.LocalCost == nil {
			continue
		}
		evaluation := SupplierAccountCostAlertEvaluationService{
			ProviderID:   provider.ID,
			ProviderName: provider.Name,
			AccountID:    row.AccountID,
			AccountName:  row.AccountName,
			UpstreamKey:  row.UpstreamKey,
			StatDate:     statDay,
			UpstreamCost: *row.UpstreamCost,
			LocalCost:    *row.LocalCost,
		}
		if err := s.costAlertHandler.EvaluateAccount(ctx, evaluation); err != nil {
			logger.LegacyPrintf("supplier_account_cost", "provider_id=%d account_id=%d evaluate failed: %v", provider.ID, row.AccountID, err)
		}
	}
}
