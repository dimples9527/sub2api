package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/google/uuid"
)

var ErrSupplierProviderSyncConflict = infraerrors.Conflict("SUPPLIER_PROVIDER_SYNC_CONFLICT", "supplier provider sync already running")
var ErrSupplierProviderGroupNotFound = infraerrors.NotFound("SUPPLIER_PROVIDER_GROUP_NOT_FOUND", "supplier provider group not found")
var ErrSupplierLocalGroupNotFound = infraerrors.NotFound("SUPPLIER_LOCAL_GROUP_NOT_FOUND", "active local group not found")
var ErrSupplierProviderMonitorTargetNotFound = infraerrors.NotFound("SUPPLIER_PROVIDER_MONITOR_TARGET_NOT_FOUND", "supplier provider monitor target not found")
var ErrSupplierProviderMonitorBindingInvalid = infraerrors.BadRequest("SUPPLIER_PROVIDER_MONITOR_BINDING_INVALID", "supplier provider monitor binding is invalid")
var ErrSupplierProviderGroupDeleteConflict = infraerrors.Conflict("SUPPLIER_PROVIDER_GROUP_DELETE_CONFLICT", "供应商上游分组记录不存在或已删除")
var ErrSupplierProviderAccountDeleteConflict = infraerrors.Conflict("SUPPLIER_PROVIDER_ACCOUNT_DELETE_CONFLICT", "供应商上游账号记录不存在或已删除")
var ErrSupplierProviderAccountNotFound = infraerrors.NotFound("SUPPLIER_PROVIDER_ACCOUNT_NOT_FOUND", "supplier provider account not found")
var ErrSupplierLocalAccountNotFound = infraerrors.NotFound("SUPPLIER_LOCAL_ACCOUNT_NOT_FOUND", "active local account not found")

type SupplierProviderAccountBindingGroup struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	Platform         string  `json:"platform"`
	RateMultiplier   float64 `json:"rate_multiplier"`
	SubscriptionType string  `json:"subscription_type"`
}

// SupplierProviderAccount 是供应商上游账号在列表页的一行。
// SuspectedLocalAccountID / SuspectedLocalAccountName：上游改了密钥名后，本地旧名会对不上
// （匹配候选全部由上游「当前名」派生），行会变成未匹配、本地账号列空白。这两个字段给出
// 「疑似就是它」的本地账号，让页面仍能显示本地账号名、并允许快捷改名把它对齐。
// 只在未匹配、且能唯一确定（该供应商未匹配上游账号与孤儿本地账号都恰好 1 个、名字互为前缀）时有值。
type SupplierProviderAccount struct {
	ID                                   int64      `json:"id"`
	ProviderID                           int64      `json:"provider_id"`
	ProviderName                         string     `json:"provider_name"`
	UpstreamKey                          string     `json:"upstream_account_key"`
	Name                                 string     `json:"name"`
	Status                               string     `json:"status"`
	GroupKey                             string     `json:"group_key"`
	GroupName                            string     `json:"group_name"`
	Platform                             string     `json:"platform,omitempty"`
	RateMultiplier                       float64    `json:"rate_multiplier"`
	RawStatus                            string     `json:"raw_status"`
	Active                               bool       `json:"active"`
	LastSeenAt                           time.Time  `json:"last_seen_at"`
	InactiveAt                           *time.Time `json:"inactive_at,omitempty"`
	LocalAccountMatchStatus              string     `json:"local_account_match_status"`
	LocalAccountMatchCount               int        `json:"local_account_match_count"`
	AutoMatchStatus                      string     `json:"auto_match_status,omitempty"`
	MatchedUpstreamName                  string     `json:"matched_upstream_name,omitempty"`
	NameChangePending                    bool       `json:"name_change_pending"`
	SuspectedLocalAccountID              *int64     `json:"suspected_local_account_id,omitempty"`
	SuspectedLocalAccountName            string     `json:"suspected_local_account_name,omitempty"`
	LocalAccountID                       *int64     `json:"local_account_id,omitempty"`
	LocalAccountName                     string     `json:"local_account_name,omitempty"`
	LocalAccountPlatform                 string     `json:"local_account_platform,omitempty"`
	LocalAccountType                     string     `json:"local_account_type,omitempty"`
	PlatformOverride                     string     `json:"platform_override,omitempty"`
	EffectivePlatform                    string     `json:"effective_platform,omitempty"`
	LocalAccountPriority                 *int       `json:"local_account_priority,omitempty"`
	LocalAccountStatus                   string     `json:"local_account_status,omitempty"`
	LocalAccountNotes                    string     `json:"local_account_notes,omitempty"`
	LocalAccountSchedulable              *bool      `json:"local_account_schedulable,omitempty"`
	LocalAccountLastTestStatus           string     `json:"local_account_last_test_status,omitempty"`
	LocalAccountLastTestedAt             string     `json:"local_account_last_tested_at,omitempty"`
	LocalAccountLastTestError            string     `json:"local_account_last_test_error,omitempty"`
	LocalAccountLastTestLatencyMs        int64      `json:"local_account_last_test_latency_ms,omitempty"`
	LocalAccountHealthGuardLastCheckedAt string     `json:"local_account_health_guard_last_checked_at,omitempty"`
	LocalAccountHealthGuardFailureCount  int        `json:"local_account_health_guard_failure_count,omitempty"`
	LocalAccountHealthGuardHealthyCount  int        `json:"local_account_health_guard_healthy_count,omitempty"`
	LocalAccountRecentHealthSampleCount  int        `json:"local_account_recent_health_sample_count,omitempty"`
	LocalAccountRecentHealthSuccessCount int        `json:"local_account_recent_health_success_count,omitempty"`
	LocalAccountRecentHealthAvgLatencyMs int64      `json:"local_account_recent_health_avg_latency_ms,omitempty"`
	LocalAccountMaxSessions              int        `json:"local_account_max_sessions,omitempty"`
	LocalAccountActiveSessions           *int       `json:"local_account_active_sessions,omitempty"`
	// UpstreamCost / LocalCost 是「统计日」口径的成本：
	// 上游取 key 级用量接口的 today_actual_cost，本地取 usage_logs 本地成本合计
	// （订阅套餐按「实付金额 / 套餐额度」折算真实金额，避免额度放大倍率虚增本地成本）。
	// 为 nil 表示取不到（上游 key 标识不是数字 ID、接口未开放等），不要用 0 冒充 ——
	// 0 会被读成「上游确实没花钱」，把对不上的问题掩盖掉。
	UpstreamCost *float64 `json:"upstream_cost,omitempty"`
	LocalCost    *float64 `json:"local_cost,omitempty"`
	// SubscriptionRealCost 是当日该账号订阅套餐按「实付金额 / 套餐额度」折算后的真实成本，
	// 仅统计 billing_type=1 的订阅扣费行；未匹配本地账号时为 nil。
	SubscriptionRealCost        *float64                              `json:"subscription_real_cost,omitempty"`
	GroupStatus                 string                                `json:"group_status,omitempty"`
	BindingGroups               []SupplierProviderAccountBindingGroup `json:"binding_groups"`
	SupplierCurrentBalance      float64                               `json:"supplier_current_balance"`
	SupplierTodayCost           float64                               `json:"supplier_today_cost"`
	SupplierEstimatedDays       *float64                              `json:"supplier_estimated_days,omitempty"`
	GroupRecordID               *int64                                `json:"group_record_id,omitempty"`
	GroupRecordDeleteEligible   bool                                  `json:"group_record_delete_eligible"`
	AccountRecordDeleteEligible bool                                  `json:"account_record_delete_eligible"`
	Remark                      string                                `json:"remark,omitempty"`
}

// SupplierAccountAutoMatchResult 是一次「上游账号 → 本地账号」绑定扫描的结果。
// AutoMatched：本次按名字唯一命中并首次落库的绑定数；Unbound：因本地账号已删除而清掉的失效绑定数。
type SupplierAccountAutoMatchResult struct {
	ProviderID  int64 `json:"provider_id"`
	AutoMatched int   `json:"auto_matched"`
	Unbound     int   `json:"unbound"`
}

type SupplierProviderGroup struct {
	ID                              int64      `json:"id"`
	ProviderID                      int64      `json:"provider_id"`
	ProviderName                    string     `json:"provider_name"`
	UpstreamKey                     string     `json:"upstream_group_key"`
	Name                            string     `json:"name"`
	RateMultiplier                  float64    `json:"rate_multiplier"`
	RawStatus                       string     `json:"raw_status"`
	UpstreamPlatform                string     `json:"upstream_platform,omitempty"`
	Active                          bool       `json:"active"`
	LocalGroupID                    *int64     `json:"local_group_id,omitempty"`
	LocalGroupName                  string     `json:"local_group_name,omitempty"`
	LocalGroupPlatform              string     `json:"local_group_platform,omitempty"`
	PlatformOverride                string     `json:"platform_override,omitempty"`
	EffectivePlatform               string     `json:"effective_platform,omitempty"`
	LocalRateMultiplier             *float64   `json:"local_rate_multiplier,omitempty"`
	LocalGroupStatus                string     `json:"local_group_status,omitempty"`
	AutoMatchIgnored                bool       `json:"auto_match_ignored"`
	AutoMatchStatus                 string     `json:"auto_match_status"`
	MatchedUpstreamName             string     `json:"matched_upstream_name,omitempty"`
	NameChangePending               bool       `json:"name_change_pending"`
	RateGuardSelected               bool       `json:"rate_guard_selected"`
	RateGuardEnabled                bool       `json:"rate_guard_enabled"`
	RateGuardSelectionMode          string     `json:"rate_guard_selection_mode"`
	RateGuardLastSnapshotAt         *time.Time `json:"rate_guard_last_snapshot_at,omitempty"`
	RateGuardLastCheckedAt          *time.Time `json:"rate_guard_last_checked_at,omitempty"`
	LocalGroupActiveMappingCount    int        `json:"local_group_active_mapping_count"`
	LocalGroupRateGuardGroupID      *int64     `json:"local_group_rate_guard_group_id,omitempty"`
	LocalGroupRateGuardGroupName    string     `json:"local_group_rate_guard_group_name,omitempty"`
	LocalGroupRateGuardProviderName string     `json:"local_group_rate_guard_provider_name,omitempty"`
	GroupSyncStatus                 string     `json:"group_sync_status"`
	LastGroupSyncAt                 *time.Time `json:"last_group_sync_at,omitempty"`
	AccountCount                    int        `json:"account_count"`
	KeySyncStatus                   string     `json:"key_sync_status"`
	KeyStatus                       string     `json:"key_status"`
	// 本地账号匹配：按供应商账号同一套命名规则，用分组名 / 上游分组 key 去匹配本地 accounts。
	// matched（唯一命中）/ conflict（命中多个）/ unmatched（未命中）。
	LocalAccountMatchStatus string     `json:"local_account_match_status"`
	LocalAccountMatchCount  int        `json:"local_account_match_count"`
	LocalAccountID          *int64     `json:"local_account_id,omitempty"`
	LocalAccountName        string     `json:"local_account_name,omitempty"`
	LocalAccountStatus      string     `json:"local_account_status,omitempty"`
	LastSeenAt              time.Time  `json:"last_seen_at"`
	InactiveAt              *time.Time `json:"inactive_at,omitempty"`
}

// SupplierProviderDataListParams 供应商上游数据列表查询参数。
// Status 为上游密钥业务状态：active/disabled/expired/quota_exhausted/unknown。
//
// Models 是「模型白名单」筛选条件：要求该行匹配到的唯一本地账号**同时**支持列表里的每一个模型
// （AND 语义）。判定口径对齐 service.Account.IsModelSupported：白名单为空视为放行所有模型；
// 键精确匹配，或以 `*` 结尾时按前缀匹配。
// ⚠️ 未复刻两处平台特例：OpenAI OAuth / DeepSeek 在空映射下仍有各自的内置模型白名单。
type SupplierProviderDataListParams struct {
	ProviderID      int64
	GroupID         int64
	Active          *bool
	ProviderEnabled *bool
	Status          string
	KeyStatus       string
	Search          string
	Platform        string
	Models          []string
	MatchStatus     string
	RateStatus      string
	SortBy          string
	SortOrder       string
	Page            int
	PageSize        int
}

type SupplierProviderAccountListResult struct {
	Items    []SupplierProviderAccount `json:"items"`
	Total    int64                     `json:"total"`
	Page     int                       `json:"page"`
	PageSize int                       `json:"page_size"`
}

type SupplierProviderGroupSummary struct {
	GroupCount           int64 `json:"group_count"`
	AccountCount         int64 `json:"account_count"`
	LinkedGroupCount     int64 `json:"linked_group_count"`
	UnlinkedGroupCount   int64 `json:"unlinked_group_count"`
	RateRiskCount        int64 `json:"rate_risk_count"`
	ActiveGroupCount     int64 `json:"active_group_count"`
	RemovedGroupCount    int64 `json:"removed_group_count"`
	CreatedKeyGroupCount int64 `json:"created_key_group_count"`
	AttentionGroupCount  int64 `json:"attention_group_count"`
}

type SupplierProviderGroupListResult struct {
	Items    []SupplierProviderGroup      `json:"items"`
	Total    int64                        `json:"total"`
	Page     int                          `json:"page"`
	PageSize int                          `json:"page_size"`
	Summary  SupplierProviderGroupSummary `json:"summary"`
}

type SupplierSyncCounts struct {
	CheckedCount int `json:"checked_count"`
	CreatedCount int `json:"created_count"`
	UpdatedCount int `json:"updated_count"`
	SkippedCount int `json:"skipped_count"`
}

type SupplierProviderSyncRun struct {
	ID            int64
	ProviderID    int64
	SyncScope     string
	TriggerSource string
	Status        string
	Counts        SupplierSyncCounts
	ErrorMessage  string
	StartedAt     time.Time
	FinishedAt    *time.Time
}

// SupplierProviderSyncRunItem 是管理端同步历史列表的展示结构。
type SupplierProviderSyncRunItem struct {
	ID            int64              `json:"id"`
	SyncScope     string             `json:"sync_scope"`
	TriggerSource string             `json:"trigger_source"`
	Status        string             `json:"status"`
	Counts        SupplierSyncCounts `json:"counts"`
	ErrorMessage  string             `json:"error_message"`
	StartedAt     time.Time          `json:"started_at"`
	FinishedAt    *time.Time         `json:"finished_at,omitempty"`
}

type SupplierProviderSyncRunListResult struct {
	Items []SupplierProviderSyncRunItem `json:"items"`
	Total int64                         `json:"total"`
}

type SupplierCleanupPolicy struct {
	AutomationRunRetentionDays        int
	SyncRunRetentionDays              int
	MetricRetentionDays               int
	DailyStatRetentionDays            int
	InactiveAccountDays               int
	InactiveGroupDays                 int
	AccountHealthHistoryRetentionDays int
	AuthEventRetentionDays            int
	MonitorSampleRetentionDays        int
}

type SupplierCleanupCounts struct {
	AutomationRuns       int
	SyncRuns             int
	MetricSnapshots      int
	DailyStats           int
	Accounts             int
	Groups               int
	AccountHealthHistory int
	AuthEvents           int
	MonitorSamples       int
	// AccountCosts 是 key 级成本日表清理掉的行数；它按天累积，必须纳入清理否则会无限增长。
	AccountCosts int
}

type SupplierProviderDataRepository interface {
	ListAccounts(ctx context.Context, params SupplierProviderDataListParams) (SupplierProviderAccountListResult, error)
	// GetSupplierProviderAccount 按上游账号行 ID 读取单条记录（含本地映射与推导平台）。
	GetSupplierProviderAccount(ctx context.Context, accountID int64) (SupplierProviderAccount, error)
	// GetGroupMappingByUpstreamKey 读取指定供应商某个上游分组对应的本地分组映射。
	GetGroupMappingByUpstreamKey(ctx context.Context, providerID int64, upstreamGroupKey string) (*SupplierProviderGroup, error)
	// SetUpstreamGroupPlatform 记录上游分组的业务平台（渠道反推或人工确认），供一键创建复用。
	SetUpstreamGroupPlatform(ctx context.Context, providerID int64, upstreamGroupKey, platform string) error
	// GetProviderCommonEffectivePlatform 返回该供应商已匹配本地账号最常用的有效业务平台。
	GetProviderCommonEffectivePlatform(ctx context.Context, providerID int64) (string, error)
	IsUniqueMatchedLocalAccount(ctx context.Context, localAccountID int64) (bool, error)
	GetLocalAccountEffectivePlatform(ctx context.Context, localAccountID int64) (string, error)
	GetLocalAccountPlatformOverride(ctx context.Context, localAccountID int64) (string, error)
	SetLocalAccountPlatformOverride(ctx context.Context, localAccountID int64, platform string) error
	ClearLocalAccountPlatformOverride(ctx context.Context, localAccountID int64) error
	ListGroups(ctx context.Context, params SupplierProviderDataListParams) (SupplierProviderGroupListResult, error)
	ListGroupHealthTrends(ctx context.Context, params SupplierProviderGroupHealthTrendParams) ([]SupplierProviderGroupHealthTrend, error)
	ListLocalGroupHealthTrends(ctx context.Context, params SupplierProviderGroupHealthTrendParams) ([]SupplierProviderGroupHealthTrend, error)
	// RecordGroupMonitorSnapshots 记录「某时刻该分组正在调度的账号」的监控结果。
	// 给本接口加方法不会改变 ProvideSupplierProviderSyncService 的参数列表，Wire 生成代码无需重新生成。
	RecordGroupMonitorSnapshots(ctx context.Context, source string) error
	ListMonitorTargets(ctx context.Context, params SupplierProviderMonitorTargetListParams) (SupplierProviderMonitorTargetListResult, error)
	ListBindableLocalAccounts(ctx context.Context, params SupplierBindableLocalAccountListParams) (SupplierBindableLocalAccountListResult, error)
	BindMonitorTarget(ctx context.Context, monitorTargetID, localAccountID int64) error
	UnbindMonitorTarget(ctx context.Context, monitorTargetID int64) error
	ApplyMonitorAutoMatch(ctx context.Context, monitorTargetID, localAccountID int64) error
	ListGroupsForAutoMatch(ctx context.Context, providerID int64) ([]SupplierProviderGroup, error)
	GetGroupForAutoMatch(ctx context.Context, groupID int64) (SupplierProviderGroup, error)
	UpdateGroupMapping(ctx context.Context, groupID int64, localGroupID *int64) error
	DeleteGroup(ctx context.Context, groupID int64) error
	DeleteAccount(ctx context.Context, accountID int64) error
	UpdateAccountRemark(ctx context.Context, accountID int64, remark string) error
	// ReconcileAccountLocalMappings 在同步写入上游账号后，把「上游账号 → 本地账号」的绑定落库；
	// 已绑定的行不会被重置，所以上游改密钥名不会断链。
	ReconcileAccountLocalMappings(ctx context.Context, providerID int64) (SupplierAccountAutoMatchResult, error)
	// SetAccountLocalMapping 手动指定/清除某个上游账号绑定的本地账号。
	SetAccountLocalMapping(ctx context.Context, accountID int64, localAccountID *int64) error
	ApplyAutoMatch(ctx context.Context, groupID, localGroupID int64, matchedUpstreamName string) (bool, error)
	UpdateAutoMatchState(ctx context.Context, groupID int64, status string, nameChangePending bool) error
	UpdateAutoMatchIgnored(ctx context.Context, groupID int64, ignored bool) error
	AcknowledgeNameChange(ctx context.Context, groupID int64, matchedUpstreamName string) error
	ListMappingsByLocalGroup(ctx context.Context, localGroupIDs []int64) ([]SupplierProviderGroup, error)
	GetGroupForRateGuard(ctx context.Context, groupID int64) (SupplierProviderGroup, error)
	SelectRateGuard(ctx context.Context, groupID int64, mode string) error
	ClearRateGuard(ctx context.Context, groupID int64, mode string) error
	SetRateGuardEnabled(ctx context.Context, groupID int64, enabled bool) error
	ListRateGuardCandidates(ctx context.Context) ([]SupplierRateGuardCandidate, error)
	ApplyRateGuard(ctx context.Context, input SupplierRateGuardApplyInput) (SupplierRateGuardApplyResult, error)
	MarkRateGuardChecked(ctx context.Context, mappingID int64, checkedAt time.Time) error
	ReplaceAccounts(ctx context.Context, providerID int64, items []SupplierProviderRemoteAccount, seenAt time.Time) (SupplierSyncCounts, error)
	ReplaceGroups(ctx context.Context, providerID int64, items []SupplierProviderRemoteGroup, seenAt time.Time) (SupplierProviderGroupReplaceResult, error)
	UpdateBalance(ctx context.Context, providerID int64, balance float64, seenAt time.Time) error
	UpdateCost(ctx context.Context, providerID int64, cost float64, seenAt time.Time) error
	// UpdateCostDetailed 写入成本生效值与上游原始值、偏差覆盖提示。
	UpdateCostDetailed(ctx context.Context, providerID int64, cost float64, rawUpstream *float64, warning *string, statDay time.Time) error
	// UpdateCostDetailedWithReview 在同一事务中写入每日成本和成本核对记录，
	// 返回实际写入的生效成本：已审批的日期保留人工结论，不会被同步/回填覆盖。
	UpdateCostDetailedWithReview(ctx context.Context, providerID int64, rawUpstream *float64, warning *string, statDay time.Time, review SupplierProviderCostReviewSyncInput) (float64, error)
	// GetLocalCostForDay 获取指定供应商指定统计日的本地成本；ok=false 表示无本地口径可校验。
	GetLocalCostForDay(ctx context.Context, providerID int64, day time.Time) (float64, bool, error)
	// UpsertGroupCosts 写入「按分组」的上游花费明细，并在同一事务内补齐本地分组映射、
	// 本地花费与匹配状态。已存在的同日同分组行原地更新，返回写入行数。
	UpsertGroupCosts(ctx context.Context, providerID int64, statDay time.Time, items []SupplierProviderGroupCost, syncedAt time.Time) (int, error)
	// MarkGroupCostsStale 把指定供应商指定统计日已有明细标记为 stale。
	// 拉取失败时用它保住历史值：宁可显示旧数据并标记，也绝不写 0 覆盖真实成本。
	MarkGroupCostsStale(ctx context.Context, providerID int64, statDay time.Time) (int, error)
	// ListGroupCosts 查询分组花费明细与本地花费对比，供核对页分组视图使用。
	ListGroupCosts(ctx context.Context, params SupplierProviderGroupCostListParams) (SupplierProviderGroupCostListResult, error)
	// UpsertAccountCosts 写入上游账号当日成本快照；account_id 是 supplier_provider_accounts.id。
	UpsertAccountCosts(ctx context.Context, providerID int64, statDay time.Time, rows []SupplierProviderAccountCostRow, syncedAt time.Time) error
	// ListAccountCosts 按天查询 key 级成本快照，供账号成本明细页使用。
	ListAccountCosts(ctx context.Context, params SupplierAccountCostListParams) (SupplierAccountCostListResult, error)
	// ListAccountCostAttribution 查询单日上游花费去向，供「上游花费诊断」页面展示。
	ListAccountCostAttribution(ctx context.Context, params SupplierAccountCostAttributionParams) (SupplierAccountCostAttributionResult, error)
	// ListAccountCostAlertEvents 查询账号级超额事件历史。
	ListAccountCostAlertEvents(ctx context.Context, params SupplierAccountCostAlertListParams) (SupplierAccountCostAlertListResult, error)
	// GetBalanceDeltaForDay 获取指定供应商指定统计日的余额消耗量（当天开始余额 - 当天结束余额），
	// 可能为负（充值多于消耗）；ok=false 表示缺少可用余额快照，无法计算差值。
	GetBalanceDeltaForDay(ctx context.Context, providerID int64, day time.Time) (float64, bool, error)
	CreateSyncRun(ctx context.Context, run *SupplierProviderSyncRun) error
	FinishSyncRun(ctx context.Context, run *SupplierProviderSyncRun) error
	ListSyncRuns(ctx context.Context, providerID int64, page, pageSize int) ([]SupplierProviderSyncRunItem, int64, error)
	UpdateSyncStatus(ctx context.Context, providerID int64, status, message string, syncedAt time.Time) error
	UpdateGroupSyncStatus(ctx context.Context, providerID int64, status, message string, syncedAt time.Time) error
	Cleanup(ctx context.Context, policy SupplierCleanupPolicy, now time.Time, batchSize int) (SupplierCleanupCounts, error)
}

// SupplierProviderRateSnapshotRepository 只负责更新上游账号倍率快照，避免守护任务覆盖完整同步字段。
type SupplierProviderRateSnapshotRepository interface {
	UpdateAccountRateSnapshot(ctx context.Context, providerID int64, upstreamKey string, rate float64, syncedAt time.Time) (bool, error)
}

type SupplierProviderRateSyncResult struct {
	ProviderID   int64     `json:"provider_id"`
	ProviderName string    `json:"provider_name"`
	CheckedCount int       `json:"checked_count"`
	UpdatedCount int       `json:"updated_count"`
	SkippedCount int       `json:"skipped_count"`
	Status       string    `json:"status"`
	Message      string    `json:"message"`
	UpdatedKeys  []string  `json:"updated_keys,omitempty"`
	SyncedAt     time.Time `json:"synced_at"`
}

type SupplierProviderGroupAutoMatcher interface {
	AutoMatch(ctx context.Context, providerID int64) (SupplierGroupAutoMatchResult, error)
}

type SupplierProviderSyncResult struct {
	ProviderID   int64                       `json:"provider_id"`
	ProviderName string                      `json:"provider_name"`
	Scope        string                      `json:"scope"`
	Status       string                      `json:"status"`
	Message      string                      `json:"message"`
	Counts       SupplierSyncCounts          `json:"counts"`
	Stages       []SupplierProviderSyncStage `json:"stages,omitempty"`
	StartedAt    time.Time                   `json:"started_at"`
	FinishedAt   time.Time                   `json:"finished_at"`
}

type SupplierProviderSyncStage struct {
	Scope          string                          `json:"scope"`
	Status         string                          `json:"status"`
	Message        string                          `json:"message"`
	Counts         SupplierSyncCounts              `json:"counts"`
	EndpointResult *SupplierProviderEndpointResult `json:"endpoint_result,omitempty"`
}

// SupplierProviderAccountCostRow 是「上游账号在某统计日」的成本快照。
//
// 两个金额都用指针：nil 表示这一侧取不到（上游 key 查不到 / 本地未匹配），
// 与「确实为 0」严格区分 —— 预警判定不能把「取不到」当成「没花钱」。
type SupplierProviderAccountCostRow struct {
	AccountID    int64
	AccountName  string
	UpstreamKey  string
	UpstreamCost *float64
	LocalCost    *float64
}

// SupplierProviderGroupCostDaily 是分组花费日明细的读模型。
//
// Delta 是「上游实际扣费 - 本地花费」的有符号差额，正数表示上游扣得比本地多，
// 是排查「本地没消费但上游有消费」的主要信号，由查询层计算而不是落库，
// 避免本地花费回补后留下过期的差额。
type SupplierProviderGroupCostDaily struct {
	ProviderID         int64     `json:"provider_id"`
	ProviderName       string    `json:"provider_name"`
	StatDate           string    `json:"stat_date"`
	GroupKey           string    `json:"group_key"`
	GroupName          string    `json:"group_name"`
	UpstreamCost       float64   `json:"upstream_cost"`
	UpstreamActualCost float64   `json:"upstream_actual_cost"`
	LocalGroupID       *int64    `json:"local_group_id,omitempty"`
	LocalGroupName     string    `json:"local_group_name"`
	LocalCost          float64   `json:"local_cost"`
	LocalRequests      int64     `json:"local_requests"`
	Requests           int64     `json:"requests"`
	TotalTokens        int64     `json:"total_tokens"`
	MatchStatus        string    `json:"match_status"`
	Source             string    `json:"source"`
	Delta              float64   `json:"delta"`
	SyncedAt           time.Time `json:"synced_at"`
}

// SupplierProviderGroupCostListParams 描述分组明细查询条件。
type SupplierProviderGroupCostListParams struct {
	ProviderID int64
	// StatDate 是统计日；为零值时按服务端当天处理。
	StatDate      time.Time
	OnlyUnmatched bool
}

// SupplierProviderGroupCostListResult 汇总一日的分组明细与两类合计。
//
// UpstreamGroupTotal 是各组 upstream_actual_cost 之和，替换后的上游主口径；
// UpstreamSummaryCost 是接口直接返回的汇总值，用于校验两者是否一致（可能为空）。
type SupplierProviderGroupCostListResult struct {
	ProviderID          int64                            `json:"provider_id"`
	ProviderName        string                           `json:"provider_name"`
	StatDate            string                           `json:"stat_date"`
	Items               []SupplierProviderGroupCostDaily `json:"items"`
	UpstreamGroupTotal  float64                          `json:"upstream_group_total"`
	UpstreamSummaryCost *float64                         `json:"upstream_summary_cost,omitempty"`
	LocalTotal          float64                          `json:"local_total"`
	UnmatchedCount      int                              `json:"unmatched_count"`
	StaleCount          int                              `json:"stale_count"`
}

type supplierSyncStageExecution struct {
	Counts       SupplierSyncCounts
	GroupChanges SupplierProviderGroupChangeSummary
}

type SupplierProviderEndpointResult struct {
	Endpoint        string `json:"endpoint"`
	HTTPStatus      int    `json:"http_status"`
	DurationMS      int64  `json:"duration_ms"`
	ResponseBytes   int    `json:"response_bytes"`
	ResponseSummary string `json:"response_summary"`
	ParsedSummary   string `json:"parsed_summary,omitempty"`
	ParseError      string `json:"parse_error,omitempty"`
	Error           string `json:"error,omitempty"`
}

type SupplierProviderBatchSyncResult struct {
	ProcessedCount int                          `json:"processed_count"`
	SuccessCount   int                          `json:"success_count"`
	FailedCount    int                          `json:"failed_count"`
	SkippedCount   int                          `json:"skipped_count"`
	Results        []SupplierProviderSyncResult `json:"results"`
}

type SupplierProviderEndpointTestAttempt struct {
	Endpoint        string `json:"endpoint"`
	HTTPStatus      int    `json:"http_status"`
	DurationMS      int64  `json:"duration_ms"`
	ResponseBytes   int    `json:"response_bytes"`
	ResponseSummary string `json:"response_summary"`
	ParsedData      any    `json:"parsed_data,omitempty"`
	ParseError      string `json:"parse_error,omitempty"`
	Error           string `json:"error,omitempty"`
}

type SupplierProviderEndpointTestResult struct {
	ProviderID        int64                                 `json:"provider_id"`
	Scope             string                                `json:"scope"`
	Endpoint          string                                `json:"endpoint"`
	HTTPStatus        int                                   `json:"http_status"`
	DurationMS        int64                                 `json:"duration_ms"`
	ResponseBytes     int                                   `json:"response_bytes"`
	ResponseSummary   string                                `json:"response_summary"`
	ParsedData        any                                   `json:"parsed_data,omitempty"`
	ParseError        string                                `json:"parse_error,omitempty"`
	Error             string                                `json:"error,omitempty"`
	Attempts          []SupplierProviderEndpointTestAttempt `json:"attempts"`
	SensitiveRedacted bool                                  `json:"sensitive_redacted"`
}

const (
	SupplierSyncTriggerManual    = "manual"
	SupplierSyncTriggerScheduled = "scheduled"
	SupplierSyncStatusRunning    = "running"
	SupplierSyncStatusSuccess    = "success"
	SupplierSyncStatusPartial    = "partial"
	SupplierSyncStatusFailed     = "failed"
	SupplierSyncStatusSkipped    = "skipped"

	SupplierSyncScopeAccounts = "accounts"
	SupplierSyncScopeGroups   = "groups"
	SupplierSyncScopeBalance  = "balance"
	SupplierSyncScopeCost     = "cost"
	// SupplierSyncScopeGroupCost 拉取「按分组」的上游花费明细，用于核对页分组比对。
	// 与 cost 分开：cost 写供应商维度汇总并参与审批，本范围只写明细表，不碰审批结论。
	SupplierSyncScopeGroupCost = "group_cost"
	// SupplierSyncScopeAccountCost 拉取「按上游账号」的当日成本，驱动账号成本列与账号级超额预警。
	SupplierSyncScopeAccountCost = "account_cost"
	SupplierSyncScopeMonitor     = "monitor"
	SupplierSyncScopeAll         = "all"
)

type SupplierProviderSyncService struct {
	providerRepo        SupplierProviderRepository
	dataRepo            SupplierProviderDataRepository
	rechargeRepo        SupplierProviderRechargeRepository
	remote              SupplierProviderRemoteClient
	encryptor           SecretEncryptor
	syncLock            SupplierProviderSyncLock
	groupMatcher        SupplierProviderGroupAutoMatcher
	thresholdProvider   SupplierCostDeviationThresholdProvider
	costSourceResolver  SupplierCostSourceResolver
	costReviewService   *SupplierProviderCostReviewService
	costAlertHandler    SupplierCostAlertHandler
	groupChangeNotifier SupplierGroupChangeNotifier
	balanceAlertTrigger SupplierBalanceAlertTrigger
}

// SupplierBalanceAlertTrigger 在余额快照写入后立刻检查单个供应商的余额预警。
// 由 SupplierBalanceAlertService 实现，避免轮询等待 15 分钟固定扫描间隔。
type SupplierBalanceAlertTrigger interface {
	RunForProvider(ctx context.Context, providerID int64) (SupplierBalanceAlertScanProviderResult, error)
}

// SetBalanceAlertTrigger 注入余额同步后的即时预警触发器；预警属于旁路能力，不会阻断同步。
func (s *SupplierProviderSyncService) SetBalanceAlertTrigger(trigger SupplierBalanceAlertTrigger) {
	if s != nil {
		s.balanceAlertTrigger = trigger
	}
}

func (s *SupplierProviderSyncService) triggerBalanceAlert(ctx context.Context, providerID int64) {
	if s == nil || s.balanceAlertTrigger == nil {
		return
	}
	if _, err := s.balanceAlertTrigger.RunForProvider(ctx, providerID); err != nil {
		logger.LegacyPrintf("supplier_balance_alert", "provider_id=%d trigger failed: %v", providerID, err)
	}
}

func (s *SupplierProviderSyncService) SetGroupMatcher(matcher SupplierProviderGroupAutoMatcher) {
	if s != nil {
		s.groupMatcher = matcher
	}
}

// SetGroupChangeNotifier 注入供应商分组变化通知器；通知属于同步成功后的旁路能力。
func (s *SupplierProviderSyncService) SetGroupChangeNotifier(notifier SupplierGroupChangeNotifier) {
	if s != nil {
		s.groupChangeNotifier = notifier
	}
}

// SetCostDeviationThresholdProvider 注入成本偏差覆盖阈值提供方，未注入时使用默认阈值。
func (s *SupplierProviderSyncService) SetCostDeviationThresholdProvider(provider SupplierCostDeviationThresholdProvider) {
	if s != nil {
		s.thresholdProvider = provider
	}
}

func (s *SupplierProviderSyncService) SetCostReviewService(service *SupplierProviderCostReviewService) {
	if s != nil {
		s.costReviewService = service
	}
}

// SetCostSourceResolver 注入成本来源解析器；未注入时所有供应商按默认智能模式处理。
func (s *SupplierProviderSyncService) SetCostSourceResolver(resolver SupplierCostSourceResolver) {
	if s != nil {
		s.costSourceResolver = resolver
	}
}

// resolveCostSource 解析供应商成本来源；未注入解析器或解析失败时回退智能模式，
// 阈值沿用已注入的偏差阈值提供方，不阻断同步主链路。
func (s *SupplierProviderSyncService) resolveCostSource(ctx context.Context, providerID int64) SupplierCostSourceResolution {
	if s != nil && s.costSourceResolver != nil {
		if resolution, err := s.costSourceResolver.ResolveCostSource(ctx, providerID); err == nil {
			return resolution
		}
	}
	return SupplierCostSourceResolution{Source: SupplierCostSourceAuto, Threshold: s.costDeviationThreshold(ctx)}
}

// SetCostAlertHandler 注入成本超额预警处理器；预警属于旁路能力，不会阻断成本同步。
func (s *SupplierProviderSyncService) SetCostAlertHandler(handler SupplierCostAlertHandler) {
	if s != nil {
		s.costAlertHandler = handler
	}
}

// evaluateCostAlert 在成本成功写入后触发预警检查，并保证预警异常不影响同步结果。
func (s *SupplierProviderSyncService) evaluateCostAlert(ctx context.Context, provider *SupplierProvider, statDay time.Time, upstreamCost float64) {
	if s == nil || s.costAlertHandler == nil {
		return
	}
	local, ok, err := s.dataRepo.GetLocalCostForDay(ctx, provider.ID, statDay)
	if err != nil || !ok {
		return
	}
	evaluation := SupplierCostAlertEvaluation{
		ProviderID:   provider.ID,
		ProviderCode: provider.Code,
		ProviderName: provider.Name,
		StatDate:     statDay,
		UpstreamCost: upstreamCost,
		LocalCost:    local,
		ObservedAt:   time.Now(),
	}
	if alertErr := s.costAlertHandler.Evaluate(ctx, evaluation); alertErr != nil {
		logger.LegacyPrintf("supplier_cost_alert", "provider_id=%d provider_code=%s evaluate failed: %v", provider.ID, provider.Code, alertErr)
	}
}

// SetRechargeRepository 注入已落库的供应商充值记录仓储。
func (s *SupplierProviderSyncService) SetRechargeRepository(repo SupplierProviderRechargeRepository) {
	if s != nil {
		s.rechargeRepo = repo
	}
}

func (s *SupplierProviderSyncService) costDeviationThreshold(ctx context.Context) float64 {
	if s != nil && s.thresholdProvider != nil {
		return s.thresholdProvider.SupplierCostDeviationThreshold(ctx)
	}
	return DefaultSupplierCostDeviationThreshold
}

func NewSupplierProviderSyncService(providerRepo SupplierProviderRepository, dataRepo SupplierProviderDataRepository, remote SupplierProviderRemoteClient, encryptor SecretEncryptor, syncLock SupplierProviderSyncLock, rechargeRepo ...SupplierProviderRechargeRepository) *SupplierProviderSyncService {
	service := &SupplierProviderSyncService{
		providerRepo: providerRepo,
		dataRepo:     dataRepo,
		remote:       remote,
		encryptor:    encryptor,
		syncLock:     syncLock,
	}
	if len(rechargeRepo) > 0 {
		service.rechargeRepo = rechargeRepo[0]
	}
	return service
}

func (s *SupplierProviderSyncService) providerPassword(provider *SupplierProvider) string {
	stored := strings.TrimSpace(provider.PasswordEncrypted)
	if stored == "" || s.encryptor == nil {
		return stored
	}
	password, err := s.encryptor.Decrypt(stored)
	if err != nil {
		return stored
	}
	return password
}

// handleSyncAuthError 把同步阶段的认证/会话失效错误记录为“需重新登录”状态，
// 不再自动停用供应商，也不在这里触发自动登录。
func (s *SupplierProviderSyncService) handleSyncAuthError(ctx context.Context, providerID int64, err error, at time.Time) (string, error) {
	if !IsSupplierProviderReauthRequired(err) && !IsSupplierProviderAuthFailure(err) {
		return "", err
	}
	reason := supplierProviderReauthRequiredReason(err)
	if markErr := s.providerRepo.MarkReauthRequired(ctx, providerID, reason, at); markErr != nil {
		return reason, fmt.Errorf("%w；记录需重新登录状态失败: %v", err, markErr)
	}
	return reason, err
}

func (s *SupplierProviderSyncService) markProviderReauthRequired(ctx context.Context, providerID int64, err error, at time.Time) error {
	_, markedErr := s.handleSyncAuthError(ctx, providerID, err, at)
	return markedErr
}

// clearProviderReauthRequired 手动刷新 Token 或重新登录成功后清除需重新登录状态。
func (s *SupplierProviderSyncService) clearProviderReauthRequired(ctx context.Context, providerID int64) {
	if err := s.providerRepo.ClearReauthRequired(ctx, providerID); err != nil {
		logger.LegacyPrintf("supplier_provider_sync_service", "clear supplier provider reauth required failed provider_id=%d err=%v", providerID, err)
	}
}

func (s *SupplierProviderSyncService) SyncAccounts(ctx context.Context, providerID int64, trigger string) (SupplierProviderSyncResult, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceSync)
	return s.syncWithLock(ctx, providerID, func(provider *SupplierProvider) (SupplierProviderSyncResult, error) {
		password := s.providerPassword(provider)
		return s.syncStage(ctx, provider, password, SupplierSyncScopeAccounts, trigger, true)
	})
}

// SyncAccountRates 仅刷新已存在上游账号的倍率快照，不修改名称、状态、分组或 active 状态。
func (s *SupplierProviderSyncService) SyncAccountRates(ctx context.Context, providerID int64, trigger string) (SupplierProviderRateSyncResult, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceSync)
	_ = trigger
	provider, err := s.validSyncProvider(ctx, providerID)
	if err != nil {
		return SupplierProviderRateSyncResult{ProviderID: providerID, Status: SupplierSyncStatusFailed, Message: err.Error()}, err
	}
	rateRepo, ok := s.dataRepo.(SupplierProviderRateSnapshotRepository)
	if !ok {
		err := fmt.Errorf("supplier provider rate snapshot repository is required")
		return SupplierProviderRateSyncResult{ProviderID: provider.ID, ProviderName: provider.Name, Status: SupplierSyncStatusFailed, Message: err.Error()}, err
	}

	owner := uuid.NewString()
	if s.syncLock != nil {
		acquired, lockErr := s.syncLock.TryAcquireSyncLock(ctx, providerID, owner, 15*time.Minute)
		if lockErr != nil {
			err = fmt.Errorf("acquire supplier sync lock: %w", lockErr)
			return SupplierProviderRateSyncResult{ProviderID: provider.ID, ProviderName: provider.Name, Status: SupplierSyncStatusFailed, Message: err.Error()}, err
		}
		if !acquired {
			return SupplierProviderRateSyncResult{ProviderID: provider.ID, ProviderName: provider.Name, Status: SupplierSyncStatusFailed, Message: ErrSupplierProviderSyncConflict.Error()}, ErrSupplierProviderSyncConflict
		}
		defer func() { _ = s.syncLock.ReleaseSyncLock(context.Background(), providerID, owner) }()
	}

	syncedAt := time.Now()
	result := SupplierProviderRateSyncResult{
		ProviderID: provider.ID, ProviderName: provider.Name, Status: SupplierSyncStatusSuccess, SyncedAt: syncedAt,
		UpdatedKeys: make([]string, 0),
	}
	items, err := s.remote.FetchAccounts(ctx, provider, s.providerPassword(provider))
	if err != nil {
		result.Status = SupplierSyncStatusFailed
		result.Message = err.Error()
		if reason, handledErr := s.handleSyncAuthError(ctx, provider.ID, err, syncedAt); reason != "" {
			result.Message = reason
			err = handledErr
		}
		return result, err
	}
	result.CheckedCount = len(items)
	for _, item := range items {
		key := supplierProviderRemoteAccountKey(item)
		if key == "" || math.IsNaN(item.RateMultiplier) || math.IsInf(item.RateMultiplier, 0) || item.RateMultiplier < 0 {
			result.SkippedCount++
			continue
		}
		updated, updateErr := rateRepo.UpdateAccountRateSnapshot(ctx, provider.ID, key, item.RateMultiplier, syncedAt)
		if updateErr != nil {
			result.Status = SupplierSyncStatusFailed
			result.Message = updateErr.Error()
			return result, updateErr
		}
		if !updated {
			result.SkippedCount++
			continue
		}
		result.UpdatedCount++
		result.UpdatedKeys = append(result.UpdatedKeys, key)
	}
	if result.SkippedCount > 0 {
		result.Status = SupplierSyncStatusPartial
		result.Message = fmt.Sprintf("倍率刷新完成，更新 %d 个，跳过 %d 个", result.UpdatedCount, result.SkippedCount)
	} else {
		result.Message = fmt.Sprintf("倍率刷新完成，更新 %d 个", result.UpdatedCount)
	}
	return result, nil
}

func supplierProviderRemoteAccountKey(item SupplierProviderRemoteAccount) string {
	key := strings.TrimSpace(item.Key)
	if key == "" {
		key = strings.ToLower(strings.Join(strings.Fields(item.Name), " "))
	}
	return key
}

func (s *SupplierProviderSyncService) SyncGroups(ctx context.Context, providerID int64, trigger string) (SupplierProviderSyncResult, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceSync)
	return s.syncWithLock(ctx, providerID, func(provider *SupplierProvider) (SupplierProviderSyncResult, error) {
		password := s.providerPassword(provider)
		return s.syncStage(ctx, provider, password, SupplierSyncScopeGroups, trigger, true)
	})
}

func (s *SupplierProviderSyncService) SyncBalance(ctx context.Context, providerID int64, trigger string) (SupplierProviderSyncResult, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceSync)
	return s.syncWithLock(ctx, providerID, func(provider *SupplierProvider) (SupplierProviderSyncResult, error) {
		password := s.providerPassword(provider)
		return s.syncStage(ctx, provider, password, SupplierSyncScopeBalance, trigger, true)
	})
}

// SupplierProviderCostBackfillItem 表示单日回补结果。
type SupplierProviderCostBackfillItem struct {
	ProviderID   int64   `json:"provider_id"`
	ProviderName string  `json:"provider_name"`
	ProviderType string  `json:"provider_type"`
	Date         string  `json:"date"`
	Status       string  `json:"status"`
	Cost         float64 `json:"cost,omitempty"`
	Message      string  `json:"message,omitempty"`
}

// SupplierProviderCostBackfillResult 是按时间范围回补上游成本的汇总。
type SupplierProviderCostBackfillResult struct {
	StartDate     string                             `json:"start_date"`
	EndDate       string                             `json:"end_date"`
	ProviderID    int64                              `json:"provider_id,omitempty"`
	ProviderCount int                                `json:"provider_count"`
	DayCount      int                                `json:"day_count"`
	SuccessCount  int                                `json:"success_count"`
	FailedCount   int                                `json:"failed_count"`
	SkippedCount  int                                `json:"skipped_count"`
	Items         []SupplierProviderCostBackfillItem `json:"items"`
	StartedAt     time.Time                          `json:"started_at"`
	FinishedAt    time.Time                          `json:"finished_at"`
}

// BackfillCosts 按闭区间日期从上游拉取成本并写入本地 daily_stats。
// NewAPI 支持按天查询历史成本；Sub2API 的历史日期使用余额差加当日充值回补。
func (s *SupplierProviderSyncService) BackfillCosts(ctx context.Context, startDate, endDate string, providerID int64, trigger string) (SupplierProviderCostBackfillResult, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceSync)
	startedAt := time.Now()
	result := SupplierProviderCostBackfillResult{
		StartDate:  strings.TrimSpace(startDate),
		EndDate:    strings.TrimSpace(endDate),
		ProviderID: providerID,
		Items:      make([]SupplierProviderCostBackfillItem, 0),
		StartedAt:  startedAt,
	}

	start, end, err := parseSupplierCostBackfillRange(startDate, endDate)
	if err != nil {
		return result, err
	}
	result.StartDate = start.Format("2006-01-02")
	result.EndDate = end.Format("2006-01-02")
	result.DayCount = int(end.Sub(start).Hours()/24) + 1

	providers, err := s.resolveCostBackfillProviders(ctx, providerID)
	if err != nil {
		return result, err
	}
	result.ProviderCount = len(providers)
	trigger = normalizeSupplierSyncTrigger(trigger)

	for _, provider := range providers {
		itemResult, syncErr := s.backfillProviderCosts(ctx, provider, start, end, trigger)
		result.SuccessCount += itemResult.SuccessCount
		result.FailedCount += itemResult.FailedCount
		result.SkippedCount += itemResult.SkippedCount
		result.Items = append(result.Items, itemResult.Items...)
		if syncErr != nil && errors.Is(syncErr, ErrSupplierProviderSyncConflict) {
			// 整段被锁占用时，按天记为跳过，便于前端提示。
			for cursor := start; !cursor.After(end); cursor = cursor.AddDate(0, 0, 1) {
				result.SkippedCount++
				result.Items = append(result.Items, SupplierProviderCostBackfillItem{
					ProviderID:   provider.ID,
					ProviderName: provider.Name,
					ProviderType: provider.ProviderType,
					Date:         cursor.Format("2006-01-02"),
					Status:       SupplierSyncStatusSkipped,
					Message:      syncErr.Error(),
				})
			}
			continue
		}
		if syncErr != nil {
			return result, syncErr
		}
	}

	// 成本数据已写入，清空趋势缓存，避免「重新获取」后读到旧数据。
	invalidateSupplierCostTrendCache()
	result.FinishedAt = time.Now()
	return result, nil
}

type supplierCostBackfillPartial struct {
	SuccessCount int
	FailedCount  int
	SkippedCount int
	Items        []SupplierProviderCostBackfillItem
}

// writeBackfillCost 写入回填得到的成本。配置了成本核对服务时连带写入核对记录，
// 让回填的历史日期同样有计算成本可对账；返回真正入账的生效成本——已人工审批的
// 日期保留人工结论，不会被回填覆盖。
func (s *SupplierProviderSyncService) writeBackfillCost(ctx context.Context, providerID int64, statDay time.Time, resolution SupplierCostSourceResolution, syncRunID *int64, upstream, calculated *float64, effective float64, warning *string) (float64, error) {
	if s.costReviewService == nil {
		return effective, s.dataRepo.UpdateCostDetailed(ctx, providerID, effective, upstream, warning, statDay)
	}
	return s.dataRepo.UpdateCostDetailedWithReview(ctx, providerID, upstream, warning, statDay, SupplierProviderCostReviewSyncInput{
		ProviderID:      providerID,
		CostSource:      resolution.Source,
		StatDate:        statDay,
		UpstreamCost:    upstream,
		CalculatedCost:  calculated,
		LocalCost:       s.localCostForDay(ctx, providerID, statDay),
		AutoAdoptedCost: calculated,
		EffectiveCost:   effective,
		SyncRunID:       syncRunID,
		SyncedAt:        time.Now().UTC(),
	})
}

func (s *SupplierProviderSyncService) backfillProviderCosts(ctx context.Context, provider *SupplierProvider, start, end time.Time, trigger string) (supplierCostBackfillPartial, error) {
	partial := supplierCostBackfillPartial{Items: make([]SupplierProviderCostBackfillItem, 0)}
	_, err := s.syncWithLock(ctx, provider.ID, func(locked *SupplierProvider) (SupplierProviderSyncResult, error) {
		password := s.providerPassword(locked)
		runStarted := time.Now()
		run := &SupplierProviderSyncRun{
			ProviderID:    locked.ID,
			SyncScope:     SupplierSyncScopeCost,
			TriggerSource: trigger,
			Status:        SupplierSyncStatusRunning,
			StartedAt:     runStarted,
		}
		if err := s.dataRepo.CreateSyncRun(ctx, run); err != nil {
			return SupplierProviderSyncResult{}, fmt.Errorf("create supplier cost backfill run: %w", err)
		}
		var syncRunID *int64
		if run.ID > 0 {
			syncRunID = &run.ID
		}

		supportsHistory := supplierProviderSupportsHistoricalCost(locked)
		today := supplierCostBackfillToday()
		resolution := s.resolveCostSource(ctx, locked.ID)
		var firstErr error
		authFailure := false
		sessionFailure := false
		for cursor := start; !cursor.After(end); cursor = cursor.AddDate(0, 0, 1) {
			dateText := cursor.Format("2006-01-02")
			item := SupplierProviderCostBackfillItem{
				ProviderID:   locked.ID,
				ProviderName: locked.Name,
				ProviderType: locked.ProviderType,
				Date:         dateText,
			}

			historicalBalanceOnly := !supportsHistory && !sameSupplierCostStatDay(cursor, today)

			// 先计算余额差值加当日充值修正值，避免充值导致成本少算。
			balanceDelta, balanceOk, balanceErr := s.dataRepo.GetBalanceDeltaForDay(ctx, locked.ID, cursor)
			balanceCost := 0.0
			rechargeAmount := 0.0
			balanceUsable := false
			var rechargeErr error
			if balanceErr == nil && balanceOk {
				balanceCost, rechargeAmount, balanceUsable, rechargeErr = s.rechargeAdjustedBalanceEstimate(ctx, locked, password, cursor, balanceDelta)
			}
			if historicalBalanceOnly {
				if balanceUsable {
					message := fmt.Sprintf("历史日期不请求 Sub2API 当天成本接口，使用充值修正余额成本回补：余额差 %.2f + 充值 %.2f = %.2f", balanceDelta, rechargeAmount, balanceCost)
					written, updateErr := s.writeBackfillCost(ctx, locked.ID, cursor, resolution, syncRunID, nil, &balanceCost, balanceCost, &message)
					if updateErr != nil {
						item.Status = SupplierSyncStatusFailed
						item.Message = updateErr.Error()
						partial.FailedCount++
						partial.Items = append(partial.Items, item)
						run.Counts.CheckedCount++
						if firstErr == nil {
							firstErr = updateErr
						}
						continue
					}
					item.Status = SupplierSyncStatusSuccess
					item.Cost = written
					item.Message = message
					partial.SuccessCount++
					partial.Items = append(partial.Items, item)
					run.Counts.CheckedCount++
					run.Counts.UpdatedCount++
					continue
				}

				if rechargeErr != nil {
					item.Status = SupplierSyncStatusFailed
					item.Message = fmt.Sprintf("当前供应商类型不支持查询历史上游成本，且充值记录查询失败，无法安全使用余额差回补：%v", rechargeErr)
					partial.FailedCount++
					partial.Items = append(partial.Items, item)
					run.Counts.CheckedCount++
					if firstErr == nil {
						firstErr = rechargeErr
					}
					continue
				}

				item.Status = SupplierSyncStatusSkipped
				item.Message = "当前供应商类型不支持查询历史上游成本，且没有可用的充值修正余额成本"
				if balanceErr != nil {
					item.Message = fmt.Sprintf("%s：%v", item.Message, balanceErr)
				}
				partial.SkippedCount++
				partial.Items = append(partial.Items, item)
				run.Counts.SkippedCount++
				continue
			}

			cost, fetchErr := s.remote.FetchCost(ctx, locked, password, cursor)
			if fetchErr != nil {
				// 上游接口失败，但充值修正后的余额成本可用时，用它兜底并视为成功。
				if balanceUsable {
					message := fmt.Sprintf("上游接口失败，已使用充值修正余额成本 %.2f 兜底（余额差 %.2f + 充值 %.2f）", balanceCost, balanceDelta, rechargeAmount)
					written, updateErr := s.writeBackfillCost(ctx, locked.ID, cursor, resolution, syncRunID, nil, &balanceCost, balanceCost, &message)
					if updateErr != nil {
						item.Status = SupplierSyncStatusFailed
						item.Message = updateErr.Error()
						partial.FailedCount++
						partial.Items = append(partial.Items, item)
						run.Counts.CheckedCount++
						if firstErr == nil {
							firstErr = updateErr
						}
						continue
					}
					item.Status = SupplierSyncStatusSuccess
					item.Cost = written
					item.Message = message
					partial.SuccessCount++
					partial.Items = append(partial.Items, item)
					run.Counts.CheckedCount++
					run.Counts.UpdatedCount++
					continue
				}
				// 没有余额差值兜底，按原逻辑处理失败
				item.Status = SupplierSyncStatusFailed
				item.Message = fetchErr.Error()
				if rechargeErr != nil {
					item.Message = fmt.Sprintf("%s；充值记录查询失败，未使用余额差兜底：%v", item.Message, rechargeErr)
				}
				stopAfterFetchFailure := false
				if IsSupplierProviderReauthRequired(fetchErr) || IsSupplierProviderAuthFailure(fetchErr) {
					authFailure = true
					stopAfterFetchFailure = true
					reason, handledErr := s.handleSyncAuthError(ctx, locked.ID, fetchErr, time.Now())
					item.Message = reason
					fetchErr = handledErr
				} else if IsSupplierProviderSessionFailure(fetchErr) {
					sessionFailure = true
					stopAfterFetchFailure = true
				}
				partial.FailedCount++
				partial.Items = append(partial.Items, item)
				run.Counts.CheckedCount++
				if firstErr == nil {
					firstErr = fetchErr
				}
				if stopAfterFetchFailure {
					for next := cursor.AddDate(0, 0, 1); !next.After(end); next = next.AddDate(0, 0, 1) {
						partial.SkippedCount++
						partial.Items = append(partial.Items, SupplierProviderCostBackfillItem{
							ProviderID:   locked.ID,
							ProviderName: locked.Name,
							ProviderType: locked.ProviderType,
							Date:         next.Format("2006-01-02"),
							Status:       SupplierSyncStatusSkipped,
							Message:      item.Message,
						})
						run.Counts.SkippedCount++
					}
					break
				}
				continue
			}

			// 上游接口返回了数据，按供应商成本来源模式决定回补生效成本。
			effective := cost
			rawUpstream := &cost
			var warning *string
			switch resolution.Source {
			case SupplierCostSourceUpstream:
				// 上游成本优先：回补数据始终以上游接口成本为准。
			case SupplierCostSourceCalculated:
				// 计算成本优先：回补数据以充值修正余额成本为准，缺失时保留上游值。
				if balanceUsable {
					effective = balanceCost
					msg := fmt.Sprintf("成本来源配置为计算成本，采用充值修正余额成本 %.2f（余额差 %.2f + 充值 %.2f）", balanceCost, balanceDelta, rechargeAmount)
					warning = &msg
				}
			default:
				if balanceUsable {
					deviation := supplierCostDeviation(cost, balanceCost)
					if deviation > resolution.Threshold {
						// 偏差超过阈值，保留充值修正后的余额成本，记录警告。
						effective = balanceCost
						msg := fmt.Sprintf("上游成本 %.2f 与充值修正余额成本 %.2f 偏差 %.1f%% 超过阈值，保留余额成本（余额差 %.2f + 充值 %.2f）", cost, balanceCost, deviation*100, balanceDelta, rechargeAmount)
						warning = &msg
					} else {
						// 偏差在阈值内，用上游成本覆盖
						effective = cost
						warning = nil
					}
				}
			}
			var calculatedCost *float64
			if balanceUsable {
				calculatedCost = &balanceCost
			}
			written, updateErr := s.writeBackfillCost(ctx, locked.ID, cursor, resolution, syncRunID, rawUpstream, calculatedCost, effective, warning)
			if updateErr != nil {
				item.Status = SupplierSyncStatusFailed
				item.Message = updateErr.Error()
				partial.FailedCount++
				partial.Items = append(partial.Items, item)
				run.Counts.CheckedCount++
				if firstErr == nil {
					firstErr = updateErr
				}
				continue
			}

			item.Status = SupplierSyncStatusSuccess
			item.Cost = written
			partial.SuccessCount++
			partial.Items = append(partial.Items, item)
			run.Counts.CheckedCount++
			run.Counts.UpdatedCount++
		}

		finishedAt := time.Now()
		run.FinishedAt = &finishedAt
		switch {
		case authFailure || sessionFailure:
			run.Status = SupplierSyncStatusFailed
		case partial.FailedCount == 0 && partial.SuccessCount > 0:
			run.Status = SupplierSyncStatusSuccess
		case partial.SuccessCount > 0 && partial.FailedCount > 0:
			run.Status = SupplierSyncStatusPartial
		case partial.SuccessCount == 0 && partial.FailedCount > 0:
			run.Status = SupplierSyncStatusFailed
		default:
			run.Status = SupplierSyncStatusSuccess
		}
		if authFailure {
			run.ErrorMessage = supplierProviderReauthRequiredReason(firstErr)
		} else if firstErr != nil {
			run.ErrorMessage = firstErr.Error()
		} else {
			run.ErrorMessage = supplierSyncMessage(run.Status)
		}
		var callbackErr error
		if finishErr := s.dataRepo.FinishSyncRun(ctx, run); finishErr != nil {
			if firstErr != nil && (IsSupplierProviderReauthRequired(firstErr) || IsSupplierProviderAuthFailure(firstErr)) {
				callbackErr = fmt.Errorf("%w；完成供应商成本回补运行记录失败: %v", firstErr, finishErr)
			} else if firstErr != nil && IsSupplierProviderSessionFailure(firstErr) {
				callbackErr = supplierProviderSessionFailureWithFinishError(firstErr, finishErr)
			} else {
				callbackErr = fmt.Errorf("finish supplier cost backfill run: %w", finishErr)
			}
		}
		_ = s.dataRepo.UpdateSyncStatus(ctx, locked.ID, run.Status, run.ErrorMessage, finishedAt)
		result := SupplierProviderSyncResult{
			ProviderID:   locked.ID,
			ProviderName: locked.Name,
			Scope:        SupplierSyncScopeCost,
			Status:       run.Status,
			Message:      run.ErrorMessage,
			Counts:       run.Counts,
			StartedAt:    runStarted,
			FinishedAt:   finishedAt,
		}
		if callbackErr != nil {
			return result, callbackErr
		}
		if authFailure || sessionFailure {
			return result, firstErr
		}
		return result, nil
	})
	if err != nil {
		return partial, err
	}
	return partial, nil
}

func (s *SupplierProviderSyncService) resolveCostBackfillProviders(ctx context.Context, providerID int64) ([]*SupplierProvider, error) {
	if providerID > 0 {
		provider, err := s.validSyncProvider(ctx, providerID)
		if err != nil {
			return nil, err
		}
		return []*SupplierProvider{provider}, nil
	}
	enabled := true
	providers, _, err := s.providerRepo.List(ctx, SupplierProviderListParams{Enabled: &enabled, Page: 1, PageSize: 1000})
	if err != nil {
		return nil, fmt.Errorf("list enabled supplier providers: %w", err)
	}
	return providers, nil
}

func parseSupplierCostBackfillRange(startDate, endDate string) (time.Time, time.Time, error) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("Asia/Shanghai", 8*60*60)
	}
	start, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(startDate), loc)
	if err != nil {
		return time.Time{}, time.Time{}, infraerrors.BadRequest("INVALID_COST_BACKFILL_START_DATE", "start_date must be YYYY-MM-DD")
	}
	end, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(endDate), loc)
	if err != nil {
		return time.Time{}, time.Time{}, infraerrors.BadRequest("INVALID_COST_BACKFILL_END_DATE", "end_date must be YYYY-MM-DD")
	}
	if end.Before(start) {
		return time.Time{}, time.Time{}, infraerrors.BadRequest("INVALID_COST_BACKFILL_RANGE", "end_date must be on or after start_date")
	}
	today := supplierCostBackfillToday()
	if end.After(today) {
		end = today
	}
	if start.After(end) {
		start = end
	}
	if int(end.Sub(start).Hours()/24) > 89 {
		start = end.AddDate(0, 0, -89)
	}
	return start, end, nil
}

func supplierCostBackfillToday() time.Time {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("Asia/Shanghai", 8*60*60)
	}
	now := time.Now().In(loc)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
}

func sameSupplierCostStatDay(a, b time.Time) bool {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("Asia/Shanghai", 8*60*60)
	}
	aa := a.In(loc)
	bb := b.In(loc)
	return aa.Year() == bb.Year() && aa.Month() == bb.Month() && aa.Day() == bb.Day()
}

func supplierProviderSupportsHistoricalCost(provider *SupplierProvider) bool {
	if provider == nil {
		return false
	}
	// NewAPI 成本 URL 支持按 start/end timestamp 查历史；Sub2API 目前仅 today_actual_cost。
	return normalizeSupplierProviderType(provider.ProviderType) == SupplierProviderTypeNewAPI
}

func (s *SupplierProviderSyncService) SyncCost(ctx context.Context, providerID int64, day time.Time, trigger string) (SupplierProviderSyncResult, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceSync)
	return s.syncWithLock(ctx, providerID, func(provider *SupplierProvider) (SupplierProviderSyncResult, error) {
		password := s.providerPassword(provider)
		return s.syncCostStage(ctx, provider, password, day, trigger, true)
	})
}

// SyncGroupCost 手动拉取指定供应商指定统计日的分组花费明细。
func (s *SupplierProviderSyncService) SyncGroupCost(ctx context.Context, providerID int64, day time.Time, trigger string) (SupplierProviderSyncResult, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceSync)
	return s.syncWithLock(ctx, providerID, func(provider *SupplierProvider) (SupplierProviderSyncResult, error) {
		password := s.providerPassword(provider)
		return s.syncGroupCostStage(ctx, provider, password, day, trigger, true)
	})
}

// ListGroupCosts 查询分组花费明细与本地花费对比，供成本核对页分组视图使用。
func (s *SupplierProviderSyncService) ListGroupCosts(ctx context.Context, params SupplierProviderGroupCostListParams) (SupplierProviderGroupCostListResult, error) {
	if params.ProviderID <= 0 {
		return SupplierProviderGroupCostListResult{}, ErrSupplierProviderInvalid
	}
	return s.dataRepo.ListGroupCosts(ctx, params)
}

// SyncAllEnabledGroupCosts 依次拉取所有启用供应商的分组花费明细。
//
// 逐个串行执行而不是并发：上游 usage/dashboard 属于重查询接口且有限流，
// 并发只会在分组多的时候把请求打成 429。单个供应商失败不影响其余供应商。
func (s *SupplierProviderSyncService) SyncAllEnabledGroupCosts(ctx context.Context, trigger string) (SupplierProviderSyncResult, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceSync)
	startedAt := time.Now()
	enabled := true
	providers, _, err := s.providerRepo.List(ctx, SupplierProviderListParams{Enabled: &enabled, Page: 1, PageSize: 1000})
	if err != nil {
		return SupplierProviderSyncResult{}, fmt.Errorf("list enabled suppliers for group cost: %w", err)
	}
	result := SupplierProviderSyncResult{Scope: SupplierSyncScopeGroupCost, Status: SupplierSyncStatusSuccess, StartedAt: startedAt}
	var firstErr error
	failedCount := 0
	for _, provider := range providers {
		synced, syncErr := s.SyncGroupCost(ctx, provider.ID, time.Now(), trigger)
		result.Counts.CheckedCount++
		if syncErr != nil || synced.Status == SupplierSyncStatusFailed {
			failedCount++
			if firstErr == nil {
				if syncErr != nil {
					firstErr = syncErr
				} else {
					firstErr = fmt.Errorf("supplier %s group cost sync failed: %s", provider.Name, synced.Message)
				}
			}
			continue
		}
		if synced.Status == SupplierSyncStatusSkipped {
			result.Counts.SkippedCount++
			continue
		}
		result.Counts.UpdatedCount++
	}
	result.FinishedAt = time.Now()
	if firstErr != nil {
		result.Status = SupplierSyncStatusFailed
		result.Message = fmt.Sprintf("%d 个供应商分组花费同步失败：%v", failedCount, firstErr)
	}
	return result, firstErr
}

func (s *SupplierProviderSyncService) TestEndpoint(ctx context.Context, providerID int64, scope string) (SupplierProviderEndpointTestResult, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceEndpointTest)
	provider, err := s.validSyncProvider(ctx, providerID)
	if err != nil {
		return SupplierProviderEndpointTestResult{}, err
	}
	password := s.providerPassword(provider)
	tester, ok := s.remote.(SupplierProviderRemoteTester)
	if !ok {
		return SupplierProviderEndpointTestResult{}, fmt.Errorf("supplier provider remote client does not support endpoint test")
	}
	result, err := tester.TestEndpoint(ctx, provider, password, scope)
	if err == nil && supplierProviderEndpointAuthFailure(result) {
		err = wrapSupplierProviderReauthRequired(fmt.Errorf("supplier provider endpoint test returned HTTP %d: %s", result.HTTPStatus, result.Error))
	}
	if err != nil {
		if reason, handledErr := s.handleSyncAuthError(ctx, provider.ID, err, time.Now()); reason != "" {
			result.Error = reason
			err = handledErr
		}
		return result, err
	}
	result.ProviderID = provider.ID
	result.Scope = scope
	result.SensitiveRedacted = true
	return result, nil
}

func supplierProviderEndpointAuthFailure(result SupplierProviderEndpointTestResult) bool {
	text := strings.ToLower(strings.TrimSpace(result.Error + " " + result.ResponseSummary))
	if supplierSub2APIProbeBlockedText(text) {
		return false
	}
	if result.HTTPStatus == 401 {
		return true
	}
	return supplierSub2APIAuthPhrase(text) || supplierNewAPIAuthPhrase(text)
}

func (s *SupplierProviderSyncService) SyncAll(ctx context.Context, providerID int64, trigger string) (SupplierProviderSyncResult, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceSync)
	return s.syncWithLock(ctx, providerID, func(provider *SupplierProvider) (SupplierProviderSyncResult, error) {
		password := s.providerPassword(provider)
		startedAt := time.Now()
		run := &SupplierProviderSyncRun{ProviderID: provider.ID, SyncScope: SupplierSyncScopeAll, TriggerSource: normalizeSupplierSyncTrigger(trigger), Status: SupplierSyncStatusRunning, StartedAt: startedAt}
		if err := s.dataRepo.CreateSyncRun(ctx, run); err != nil {
			err = fmt.Errorf("create supplier sync run: %w", err)
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
			return SupplierProviderSyncResult{}, err
		}
		result := SupplierProviderSyncResult{ProviderID: provider.ID, ProviderName: provider.Name, Scope: SupplierSyncScopeAll, Status: SupplierSyncStatusSuccess, StartedAt: startedAt}
		authFailure := false
		var authErr error
		sessionFailure := false
		for _, stageFn := range []func() (SupplierProviderSyncStage, error){
			func() (SupplierProviderSyncStage, error) {
				return s.syncStageAsSummary(ctx, provider, password, SupplierSyncScopeAccounts)
			},
			func() (SupplierProviderSyncStage, error) {
				return s.syncStageAsSummary(ctx, provider, password, SupplierSyncScopeGroups)
			},
			func() (SupplierProviderSyncStage, error) {
				return s.syncStageAsSummary(ctx, provider, password, SupplierSyncScopeBalance)
			},
			func() (SupplierProviderSyncStage, error) {
				return s.syncCostStageAsSummary(ctx, provider, password, time.Now())
			},
		} {
			stage, stageErr := stageFn()
			result.Stages = append(result.Stages, stage)
			result.Counts.CheckedCount += stage.Counts.CheckedCount
			result.Counts.CreatedCount += stage.Counts.CreatedCount
			result.Counts.UpdatedCount += stage.Counts.UpdatedCount
			result.Counts.SkippedCount += stage.Counts.SkippedCount
			if IsSupplierProviderReauthRequired(stageErr) || IsSupplierProviderAuthFailure(stageErr) {
				authFailure = true
				authErr = stageErr
				result.Status = SupplierSyncStatusFailed
				break
			}
			if IsSupplierProviderSessionFailure(stageErr) {
				sessionFailure = true
				result.Status = SupplierSyncStatusFailed
				result.Message = stage.Message
				break
			}
			if stage.Status == SupplierSyncStatusFailed {
				result.Status = SupplierSyncStatusPartial
			}
		}
		if !authFailure && !sessionFailure && allStagesFailed(result.Stages) {
			result.Status = SupplierSyncStatusFailed
		}
		result.FinishedAt = time.Now()
		if authFailure {
			if len(result.Stages) > 0 {
				result.Message = result.Stages[len(result.Stages)-1].Message
			} else {
				result.Message = supplierProviderReauthRequiredReason(authErr)
			}
		} else if !sessionFailure {
			result.Message = supplierSyncMessage(result.Status)
		}
		finishedAt := result.FinishedAt
		run.Status = result.Status
		run.Counts = result.Counts
		run.ErrorMessage = result.Message
		run.FinishedAt = &finishedAt
		if finishErr := s.dataRepo.FinishSyncRun(ctx, run); finishErr != nil {
			err := fmt.Errorf("finish supplier sync run: %w", finishErr)
			result.Status = SupplierSyncStatusFailed
			result.Message = err.Error()
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
			return result, err
		}
		if statusErr := s.dataRepo.UpdateSyncStatus(ctx, provider.ID, result.Status, result.Message, finishedAt); statusErr != nil {
			err := fmt.Errorf("update supplier sync status: %w", statusErr)
			result.Status = SupplierSyncStatusFailed
			result.Message = err.Error()
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
			return result, err
		}
		return result, nil
	})
}

func (s *SupplierProviderSyncService) SyncAllEnabled(ctx context.Context, trigger string) (SupplierProviderBatchSyncResult, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceSync)
	enabled := true
	providers, _, err := s.providerRepo.List(ctx, SupplierProviderListParams{Enabled: &enabled, Page: 1, PageSize: 1000})
	if err != nil {
		return SupplierProviderBatchSyncResult{}, fmt.Errorf("list enabled supplier providers: %w", err)
	}
	result := SupplierProviderBatchSyncResult{ProcessedCount: len(providers), Results: make([]SupplierProviderSyncResult, 0, len(providers))}
	for _, provider := range providers {
		item, err := s.SyncAll(ctx, provider.ID, trigger)
		if err != nil {
			now := time.Now()
			if errors.Is(err, ErrSupplierProviderSyncConflict) {
				item = SupplierProviderSyncResult{
					ProviderID:   provider.ID,
					ProviderName: provider.Name,
					Scope:        SupplierSyncScopeAll,
					Status:       SupplierSyncStatusSkipped,
					Message:      "供应商同步正在执行，已跳过，将在下次自动任务重试",
					StartedAt:    now,
					FinishedAt:   now,
				}
			} else {
				item = SupplierProviderSyncResult{ProviderID: provider.ID, ProviderName: provider.Name, Scope: SupplierSyncScopeAll, Status: SupplierSyncStatusFailed, Message: err.Error(), StartedAt: now, FinishedAt: now}
			}
		}
		switch item.Status {
		case SupplierSyncStatusSuccess:
			result.SuccessCount++
		case SupplierSyncStatusSkipped:
			result.SkippedCount++
		default:
			result.FailedCount++
		}
		result.Results = append(result.Results, item)
	}
	return result, nil
}

func (s *SupplierProviderSyncService) syncWithLock(ctx context.Context, providerID int64, fn func(*SupplierProvider) (SupplierProviderSyncResult, error)) (SupplierProviderSyncResult, error) {
	SupplierSyncProgress(ctx, SupplierSyncProgressStagePrepare, "正在校验供应商配置并准备同步", nil)
	provider, err := s.validSyncProvider(ctx, providerID)
	if err != nil {
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePrepare, err)
		return SupplierProviderSyncResult{}, err
	}
	owner := uuid.NewString()
	if s.syncLock != nil {
		acquired, err := s.syncLock.TryAcquireSyncLock(ctx, providerID, owner, 15*time.Minute)
		if err != nil {
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePrepare, err)
			return SupplierProviderSyncResult{}, fmt.Errorf("acquire supplier sync lock: %w", err)
		}
		if !acquired {
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePrepare, ErrSupplierProviderSyncConflict)
			return SupplierProviderSyncResult{}, ErrSupplierProviderSyncConflict
		}
		defer func() { _ = s.syncLock.ReleaseSyncLock(context.Background(), providerID, owner) }()
	}
	if provider.ReauthRequired {
		reason := strings.TrimSpace(provider.ReauthReason)
		if reason == "" {
			reason = "上游登录会话已失效；请手动刷新 Token 或重新登录"
		}
		err := wrapSupplierProviderReauthRequired(errors.New(reason))
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePrepare, err)
		return SupplierProviderSyncResult{ProviderID: provider.ID, ProviderName: provider.Name, Status: SupplierSyncStatusFailed, Message: reason}, err
	}
	SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePrepare, "供应商配置校验通过，已开始同步")
	return fn(provider)
}

func (s *SupplierProviderSyncService) validSyncProvider(ctx context.Context, providerID int64) (*SupplierProvider, error) {
	provider, err := s.providerRepo.GetByID(ctx, providerID)
	if err != nil {
		return nil, err
	}
	switch normalizeSupplierProviderType(provider.ProviderType) {
	case SupplierProviderTypeSub2API, SupplierProviderTypeNewAPI:
	default:
		return nil, ErrSupplierProviderInvalid
	}
	if !provider.Enabled {
		return nil, ErrSupplierProviderDisabled
	}
	return provider, nil
}

func (s *SupplierProviderSyncService) syncStage(ctx context.Context, provider *SupplierProvider, password, scope, trigger string, createRun bool) (SupplierProviderSyncResult, error) {
	if scope == SupplierSyncScopeCost {
		return s.syncCostStage(ctx, provider, password, time.Now(), trigger, createRun)
	}
	if scope == SupplierSyncScopeGroupCost {
		return s.syncGroupCostStage(ctx, provider, password, time.Now(), trigger, createRun)
	}
	progressStage := supplierSyncProgressStageForScope(scope)
	startedAt := time.Now()
	result := SupplierProviderSyncResult{ProviderID: provider.ID, ProviderName: provider.Name, Scope: scope, Status: SupplierSyncStatusRunning, StartedAt: startedAt}
	run := &SupplierProviderSyncRun{ProviderID: provider.ID, SyncScope: scope, TriggerSource: normalizeSupplierSyncTrigger(trigger), Status: SupplierSyncStatusRunning, StartedAt: startedAt}
	if createRun {
		if err := s.dataRepo.CreateSyncRun(ctx, run); err != nil {
			err = fmt.Errorf("create supplier sync run: %w", err)
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
			return result, err
		}
	}
	var stageExecution supplierSyncStageExecution
	var err error
	SupplierSyncProgress(ctx, SupplierSyncProgressStageSession, "正在获取或复用上游登录会话", nil)
	if scope == SupplierSyncScopeGroups {
		err = s.dataRepo.UpdateGroupSyncStatus(ctx, provider.ID, SupplierSyncStatusRunning, "", startedAt)
		if err != nil {
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
		}
	}
	if err == nil {
		stageExecution, err = s.executeStage(ctx, provider, password, scope, startedAt)
	}
	counts := stageExecution.Counts
	result.Counts = counts
	result.FinishedAt = time.Now()
	if err != nil {
		result.Status = SupplierSyncStatusFailed
		result.Message = err.Error()
		if reason, handledErr := s.handleSyncAuthError(ctx, provider.ID, err, result.FinishedAt); reason != "" {
			result.Message = reason
			err = handledErr
		}
	} else {
		result.Status = SupplierSyncStatusSuccess
		result.Message = supplierSyncMessage(result.Status)
		SupplierSyncProgressOK(ctx, progressStage, fmt.Sprintf("%s同步完成", supplierSyncProgressScopeLabel(scope)))
		if scope == SupplierSyncScopeGroups && !stageExecution.GroupChanges.Empty() && s.groupChangeNotifier != nil {
			event := SupplierGroupChangeEvent{
				ProviderID:   provider.ID,
				ProviderCode: provider.Code,
				ProviderName: provider.Name,
				EventType:    SupplierGroupChangeEventType,
				Changes:      stageExecution.GroupChanges,
				ChangeCount:  stageExecution.GroupChanges.Count(),
				ObservedAt:   result.FinishedAt,
				CreatedAt:    result.FinishedAt,
			}
			if run.ID > 0 {
				syncRunID := run.ID
				event.SyncRunID = &syncRunID
			}
			if notifyErr := s.groupChangeNotifier.DispatchGroupChanged(ctx, event); notifyErr != nil {
				result.Message = fmt.Sprintf("%s；分组变化通知失败: %v", result.Message, notifyErr)
				logger.LegacyPrintf("supplier_group_change_notification", "provider_id=%d provider_code=%s dispatch failed: %v", provider.ID, provider.Code, notifyErr)
			}
		}
	}
	if scope == SupplierSyncScopeGroups {
		if statusErr := s.dataRepo.UpdateGroupSyncStatus(ctx, provider.ID, result.Status, result.Message, result.FinishedAt); statusErr != nil && err == nil {
			err = fmt.Errorf("update supplier group sync status: %w", statusErr)
			result.Status = SupplierSyncStatusFailed
			result.Message = err.Error()
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
		}
	}
	if createRun {
		finishedAt := result.FinishedAt
		run.Status = result.Status
		run.Counts = result.Counts
		run.ErrorMessage = result.Message
		run.FinishedAt = &finishedAt
		if finishErr := s.dataRepo.FinishSyncRun(ctx, run); finishErr != nil && err == nil {
			err = fmt.Errorf("finish supplier sync run: %w", finishErr)
			result.Status = SupplierSyncStatusFailed
			result.Message = err.Error()
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
		}
		if statusErr := s.dataRepo.UpdateSyncStatus(ctx, provider.ID, result.Status, result.Message, finishedAt); statusErr != nil {
			statusErr = fmt.Errorf("update supplier sync status: %w", statusErr)
			if err == nil {
				err = statusErr
				result.Status = SupplierSyncStatusFailed
				result.Message = statusErr.Error()
			}
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, statusErr)
		}
	}
	return result, err
}

func (s *SupplierProviderSyncService) syncCostStage(ctx context.Context, provider *SupplierProvider, password string, day time.Time, trigger string, createRun bool) (SupplierProviderSyncResult, error) {
	progressStage := SupplierSyncProgressStageCost
	startedAt := time.Now()
	result := SupplierProviderSyncResult{ProviderID: provider.ID, ProviderName: provider.Name, Scope: SupplierSyncScopeCost, Status: SupplierSyncStatusRunning, StartedAt: startedAt}
	run := &SupplierProviderSyncRun{ProviderID: provider.ID, SyncScope: SupplierSyncScopeCost, TriggerSource: normalizeSupplierSyncTrigger(trigger), Status: SupplierSyncStatusRunning, StartedAt: startedAt}
	if createRun {
		if err := s.dataRepo.CreateSyncRun(ctx, run); err != nil {
			err = fmt.Errorf("create supplier sync run: %w", err)
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
			return result, err
		}
	}
	var syncRunID *int64
	if run.ID > 0 {
		syncRunID = &run.ID
	}
	syncAt := time.Now().UTC()
	SupplierSyncProgress(ctx, SupplierSyncProgressStageSession, "正在获取或复用上游登录会话", nil)
	SupplierSyncProgress(ctx, progressStage, "正在请求上游成本接口", nil)
	statDay := day
	if statDay.IsZero() {
		statDay = startedAt
	}
	cost, requestErr := s.remote.FetchCost(ctx, provider, password, statDay)
	var err error
	if requestErr == nil {
		SupplierSyncProgress(ctx, progressStage, "成本接口请求成功，正在写入本地数据", nil)
		SupplierSyncProgress(ctx, SupplierSyncProgressStagePersist, "正在写入成本数据", nil)
		// 按成本归属日写入 daily_stats，避免历史回补落到当天；
		// 计算成本（余额消耗 + 当天充值）与上游成本同口径，偏差过大时改写为计算成本。
		resolution := s.resolveCostSource(ctx, provider.ID)
		calculated, _ := s.calculatedCostForDay(ctx, provider, password, statDay)
		effective, rawUpstream, warning := s.resolveCostDeviation(cost, calculated, resolution)
		upstream := cost
		calculatedCost := calculated.costPtr()
		reviewInput := SupplierProviderCostReviewSyncInput{ProviderID: provider.ID, StatDate: statDay, CostSource: resolution.Source, UpstreamCost: &upstream, CalculatedCost: calculatedCost, LocalCost: s.localCostForDay(ctx, provider.ID, statDay), AutoAdoptedCost: calculatedCost, EffectiveCost: effective, SyncRunID: syncRunID, SyncedAt: syncAt}
		if s.costReviewService != nil {
			_, err = s.dataRepo.UpdateCostDetailedWithReview(ctx, provider.ID, rawUpstream, warning, statDay, reviewInput)
		} else {
			err = s.dataRepo.UpdateCostDetailed(ctx, provider.ID, effective, rawUpstream, warning, statDay)
		}
		if err == nil {
			// 定时同步写入成功后同样失效成本趋势缓存。
			invalidateSupplierCostTrendCache()
			s.evaluateCostAlert(ctx, provider, statDay, cost)
		}
	} else {
		// 成本接口取不到数据时用计算成本兜底；
		// 认证失败、会话失败属于需要停用供应商或无法继续同步的情况，不走兜底。
		if !IsSupplierProviderAuthFailure(requestErr) && !IsSupplierProviderReauthRequired(requestErr) && !IsSupplierProviderSessionFailure(requestErr) {
			calculated, calcErr := s.calculatedCostForDay(ctx, provider, password, statDay)
			switch {
			case calcErr != nil:
				err = fmt.Errorf("成本接口失败且充值记录查询失败，无法安全使用余额差兜底: %w", calcErr)
			case calculated != nil:
				SupplierSyncProgress(ctx, progressStage, "成本接口请求失败，正在用计算成本兜底", nil)
				SupplierSyncProgress(ctx, SupplierSyncProgressStagePersist, "正在写入兜底的计算成本", nil)
				cost = calculated.Cost
				warning := fmt.Sprintf("上游成本接口失败，使用计算成本兜底：余额差 %.2f + 充值 %.2f = %.2f", calculated.BalanceDelta, calculated.RechargeAmount, calculated.Cost)
				reviewInput := SupplierProviderCostReviewSyncInput{ProviderID: provider.ID, StatDate: statDay, CalculatedCost: &calculated.Cost, LocalCost: s.localCostForDay(ctx, provider.ID, statDay), AutoAdoptedCost: &calculated.Cost, EffectiveCost: cost, SyncRunID: syncRunID, SyncedAt: syncAt}
				if s.costReviewService != nil {
					_, err = s.dataRepo.UpdateCostDetailedWithReview(ctx, provider.ID, nil, &warning, statDay, reviewInput)
				} else {
					err = s.dataRepo.UpdateCostDetailed(ctx, provider.ID, cost, nil, &warning, statDay)
				}
				if err == nil {
					// 兜底写入成功后同样失效成本趋势缓存。
					invalidateSupplierCostTrendCache()
				}
			default:
				err = requestErr
			}
		} else {
			err = requestErr
		}
	}
	result.Counts = SupplierSyncCounts{CheckedCount: 1, UpdatedCount: boolToInt(err == nil)}
	result.FinishedAt = time.Now()
	if err != nil {
		result.Status = SupplierSyncStatusFailed
		result.Message = err.Error()
		if reason, handledErr := s.handleSyncAuthError(ctx, provider.ID, err, result.FinishedAt); reason != "" {
			result.Message = reason
			err = handledErr
		}
		if requestErr == nil {
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
		} else {
			SupplierSyncProgressFail(ctx, progressStage, err)
		}
	} else {
		result.Status = SupplierSyncStatusSuccess
		result.Message = supplierSyncMessage(result.Status)
		SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePersist, "成本数据写入完成")
		SupplierSyncProgressOK(ctx, progressStage, "成本同步完成")
	}
	if createRun {
		finishedAt := result.FinishedAt
		run.Status = result.Status
		run.Counts = result.Counts
		run.ErrorMessage = result.Message
		run.FinishedAt = &finishedAt
		if finishErr := s.dataRepo.FinishSyncRun(ctx, run); finishErr != nil && err == nil {
			err = fmt.Errorf("finish supplier sync run: %w", finishErr)
			result.Status = SupplierSyncStatusFailed
			result.Message = err.Error()
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
		}
		if statusErr := s.dataRepo.UpdateSyncStatus(ctx, provider.ID, result.Status, result.Message, finishedAt); statusErr != nil {
			statusErr = fmt.Errorf("update supplier sync status: %w", statusErr)
			if err == nil {
				err = statusErr
				result.Status = SupplierSyncStatusFailed
				result.Message = statusErr.Error()
			}
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, statusErr)
		}
	}
	return result, err
}

// syncGroupCostStage 拉取「按分组」的上游花费明细并落库。
//
// 与 syncCostStage 的关键差异：
//   - 只写分组明细表，不改供应商维度的汇总成本，也不产生成本核对/审批记录，
//     因此分组拉取结果不会污染已有的成本核对结论；
//   - 拉取失败或上游返回空分组时，保留已有明细并标记 stale，绝不用 0 覆盖真实花费。
func (s *SupplierProviderSyncService) syncGroupCostStage(ctx context.Context, provider *SupplierProvider, password string, day time.Time, trigger string, createRun bool) (SupplierProviderSyncResult, error) {
	startedAt := time.Now()
	result := SupplierProviderSyncResult{ProviderID: provider.ID, ProviderName: provider.Name, Scope: SupplierSyncScopeGroupCost, Status: SupplierSyncStatusRunning, StartedAt: startedAt}
	run := &SupplierProviderSyncRun{ProviderID: provider.ID, SyncScope: SupplierSyncScopeGroupCost, TriggerSource: normalizeSupplierSyncTrigger(trigger), Status: SupplierSyncStatusRunning, StartedAt: startedAt}
	if createRun {
		if err := s.dataRepo.CreateSyncRun(ctx, run); err != nil {
			err = fmt.Errorf("create supplier group cost sync run: %w", err)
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
				stageErr = fmt.Errorf("finish supplier group cost sync run: %w", finishErr)
				result.Status = SupplierSyncStatusFailed
				result.Message = stageErr.Error()
			}
		}
		return result, stageErr
	}

	SupplierSyncProgress(ctx, SupplierSyncProgressStageSession, "正在获取或复用上游登录会话", nil)
	groupCostClient, ok := s.remote.(SupplierProviderRemoteGroupCostClient)
	if !ok {
		return finish(SupplierSyncStatusSkipped, "当前供应商类型未实现分组花费拉取", SupplierSyncCounts{}, nil)
	}
	SupplierSyncProgress(ctx, SupplierSyncProgressStageCost, "正在请求上游分组花费接口", nil)
	groups, fetchErr := groupCostClient.FetchGroupCosts(ctx, provider, password, statDay)
	if errors.Is(fetchErr, ErrSupplierProviderGroupCostUnsupported) {
		// newapi 等未配置分组地址的类型：跳过而不是判失败，避免任务面板长期飘红。
		return finish(SupplierSyncStatusSkipped, "当前供应商类型未实现分组花费拉取", SupplierSyncCounts{}, nil)
	}
	if fetchErr != nil {
		staleCount := 0
		if marked, markErr := s.dataRepo.MarkGroupCostsStale(ctx, provider.ID, statDay); markErr == nil {
			staleCount = marked
		}
		message := fmt.Sprintf("分组花费拉取失败，已保留历史明细（%d 条标记为过期）：%v", staleCount, fetchErr)
		if reason, handledErr := s.handleSyncAuthError(ctx, provider.ID, fetchErr, time.Now()); reason != "" {
			message = fmt.Sprintf("分组花费拉取失败，已保留历史明细（%d 条标记为过期）：%s", staleCount, reason)
			fetchErr = handledErr
		}
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStageCost, fetchErr)
		return finish(SupplierSyncStatusFailed, message, SupplierSyncCounts{CheckedCount: 1}, fetchErr)
	}

	SupplierSyncProgress(ctx, SupplierSyncProgressStagePersist, fmt.Sprintf("正在写入 %d 条分组花费明细", len(groups)), nil)
	written, writeErr := s.dataRepo.UpsertGroupCosts(ctx, provider.ID, statDay, groups, time.Now().UTC())
	if writeErr != nil {
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, writeErr)
		return finish(SupplierSyncStatusFailed, writeErr.Error(), SupplierSyncCounts{CheckedCount: len(groups)}, writeErr)
	}
	SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePersist, "分组花费明细写入完成")
	return finish(SupplierSyncStatusSuccess,
		fmt.Sprintf("已同步 %d 个分组的花费明细", written),
		SupplierSyncCounts{CheckedCount: len(groups), UpdatedCount: written}, nil)
}

func (s *SupplierProviderSyncService) executeStage(ctx context.Context, provider *SupplierProvider, password, scope string, seenAt time.Time) (supplierSyncStageExecution, error) {
	progressStage := supplierSyncProgressStageForScope(scope)
	switch scope {
	case SupplierSyncScopeAccounts:
		SupplierSyncProgress(ctx, progressStage, "正在请求上游 API Key 接口", nil)
		items, err := s.remote.FetchAccounts(ctx, provider, password)
		if err != nil {
			SupplierSyncProgressFail(ctx, progressStage, err)
			return supplierSyncStageExecution{}, err
		}
		SupplierSyncProgress(ctx, progressStage, fmt.Sprintf("API Key 接口请求成功，获取 %d 条记录", len(items)), nil)
		SupplierSyncProgress(ctx, SupplierSyncProgressStagePersist, "正在写入 API Key 数据", nil)
		counts, err := s.dataRepo.ReplaceAccounts(ctx, provider.ID, items, seenAt)
		if err != nil {
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
			return supplierSyncStageExecution{Counts: counts}, err
		}
		// 落「上游账号 → 本地账号」的绑定：只补未绑定的行、已绑定的行不动，
		// 所以上游改密钥名不会再把已匹配的行打散（见 ReconcileAccountLocalMappings）。
		SupplierSyncProgress(ctx, SupplierSyncProgressStagePersist, "正在更新账号本地绑定关系", nil)
		if _, err := s.dataRepo.ReconcileAccountLocalMappings(ctx, provider.ID); err != nil {
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
			return supplierSyncStageExecution{Counts: counts}, fmt.Errorf("reconcile supplier account local mappings: %w", err)
		}
		SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePersist, "API Key 数据写入完成")
		return supplierSyncStageExecution{Counts: counts}, nil
	case SupplierSyncScopeGroups:
		SupplierSyncProgress(ctx, progressStage, "正在请求上游分组接口", nil)
		items, err := s.remote.FetchGroups(ctx, provider, password)
		if err != nil {
			SupplierSyncProgressFail(ctx, progressStage, err)
			return supplierSyncStageExecution{}, err
		}
		SupplierSyncProgress(ctx, progressStage, fmt.Sprintf("分组接口请求成功，获取 %d 条记录", len(items)), nil)
		SupplierSyncProgress(ctx, SupplierSyncProgressStagePersist, "正在写入分组数据", nil)
		replaceResult, err := s.dataRepo.ReplaceGroups(ctx, provider.ID, items, seenAt)
		if err != nil {
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
			return supplierSyncStageExecution{Counts: replaceResult.Counts}, err
		}
		if s.groupMatcher != nil {
			SupplierSyncProgress(ctx, SupplierSyncProgressStagePersist, "正在更新分组自动匹配关系", nil)
			if _, err := s.groupMatcher.AutoMatch(ctx, provider.ID); err != nil {
				SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
				return supplierSyncStageExecution{Counts: replaceResult.Counts, GroupChanges: replaceResult.Changes}, fmt.Errorf("auto match supplier groups: %w", err)
			}
		}
		SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePersist, "分组数据写入完成")
		return supplierSyncStageExecution{Counts: replaceResult.Counts, GroupChanges: replaceResult.Changes}, nil
	case SupplierSyncScopeBalance:
		SupplierSyncProgress(ctx, progressStage, "正在请求上游余额接口", nil)
		balance, err := s.remote.FetchBalance(ctx, provider, password)
		if err != nil {
			SupplierSyncProgressFail(ctx, progressStage, err)
			return supplierSyncStageExecution{}, err
		}
		SupplierSyncProgress(ctx, progressStage, "余额接口请求成功，正在写入本地数据", nil)
		SupplierSyncProgress(ctx, SupplierSyncProgressStagePersist, "正在写入余额数据", nil)
		if err := s.dataRepo.UpdateBalance(ctx, provider.ID, balance, seenAt); err != nil {
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
			return supplierSyncStageExecution{}, err
		}
		SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePersist, "余额数据写入完成")
		s.triggerBalanceAlert(ctx, provider.ID)
		return supplierSyncStageExecution{Counts: SupplierSyncCounts{CheckedCount: 1, UpdatedCount: 1}}, nil
	default:
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStageError, ErrSupplierProviderInvalid)
		return supplierSyncStageExecution{}, ErrSupplierProviderInvalid
	}
}

func (s *SupplierProviderSyncService) syncStageAsSummary(ctx context.Context, provider *SupplierProvider, password, scope string) (SupplierProviderSyncStage, error) {
	result, err := s.syncStage(ctx, provider, password, scope, SupplierSyncTriggerScheduled, false)
	if err != nil {
		result.Status = SupplierSyncStatusFailed
		if IsSupplierProviderReauthRequired(err) || IsSupplierProviderAuthFailure(err) {
			result.Message = supplierProviderReauthRequiredReason(err)
		} else {
			result.Message = err.Error()
		}
	}
	return SupplierProviderSyncStage{Scope: scope, Status: result.Status, Message: result.Message, Counts: result.Counts, EndpointResult: s.lastEndpointResult(provider.ID, scope)}, err
}

func (s *SupplierProviderSyncService) syncCostStageAsSummary(ctx context.Context, provider *SupplierProvider, password string, day time.Time) (SupplierProviderSyncStage, error) {
	result, err := s.syncCostStage(ctx, provider, password, day, SupplierSyncTriggerScheduled, false)
	if err != nil {
		result.Status = SupplierSyncStatusFailed
		if IsSupplierProviderReauthRequired(err) || IsSupplierProviderAuthFailure(err) {
			result.Message = supplierProviderReauthRequiredReason(err)
		} else {
			result.Message = err.Error()
		}
	}
	return SupplierProviderSyncStage{Scope: SupplierSyncScopeCost, Status: result.Status, Message: result.Message, Counts: result.Counts, EndpointResult: s.lastEndpointResult(provider.ID, SupplierSyncScopeCost)}, err
}

func (s *SupplierProviderSyncService) lastEndpointResult(providerID int64, scope string) *SupplierProviderEndpointResult {
	diagnostics, ok := s.remote.(SupplierProviderRemoteDiagnostics)
	if !ok {
		return nil
	}
	return diagnostics.LastEndpointResult(providerID, scope)
}

func allStagesFailed(stages []SupplierProviderSyncStage) bool {
	if len(stages) == 0 {
		return false
	}
	for _, stage := range stages {
		if stage.Status != SupplierSyncStatusFailed {
			return false
		}
	}
	return true
}

func normalizeSupplierSyncTrigger(trigger string) string {
	trigger = strings.TrimSpace(trigger)
	if trigger == SupplierSyncTriggerScheduled {
		return trigger
	}
	return SupplierSyncTriggerManual
}

func supplierSyncMessage(status string) string {
	switch status {
	case SupplierSyncStatusSuccess:
		return "同步成功"
	case SupplierSyncStatusPartial:
		return "部分同步失败"
	case SupplierSyncStatusFailed:
		return "同步失败"
	default:
		return ""
	}
}

// supplierCalculatedCost 是计算成本及其构成：当天余额消耗 + 当天充值额。
type supplierCalculatedCost struct {
	Cost           float64
	BalanceDelta   float64
	RechargeAmount float64
}

func (c *supplierCalculatedCost) costPtr() *float64 {
	if c == nil {
		return nil
	}
	return &c.Cost
}

// calculatedCostForDay 计算指定统计日的计算成本：当天余额消耗（开始余额 - 结束余额）+ 当天充值额，
// 这是与上游成本同口径、可直接对账的基准值。
// 返回 nil 表示余额快照缺失或叠加充值后不为正，不能当作成本；
// error 仅在充值记录查询失败时返回——此时只用余额差会漏掉充值，宁可不给值。
func (s *SupplierProviderSyncService) calculatedCostForDay(ctx context.Context, provider *SupplierProvider, password string, statDay time.Time) (*supplierCalculatedCost, error) {
	balanceDelta, ok, err := s.dataRepo.GetBalanceDeltaForDay(ctx, provider.ID, statDay)
	if err != nil || !ok {
		return nil, nil
	}
	cost, rechargeAmount, usable, rechargeErr := s.rechargeAdjustedBalanceEstimate(ctx, provider, password, statDay, balanceDelta)
	if rechargeErr != nil {
		return nil, rechargeErr
	}
	if !usable {
		return nil, nil
	}
	return &supplierCalculatedCost{Cost: cost, BalanceDelta: balanceDelta, RechargeAmount: rechargeAmount}, nil
}

// localCostForDay 返回本地用量口径的成本，仅作为核对页的第三个参考值；
// 查询失败或没有唯一匹配的本地账号时返回 nil。
func (s *SupplierProviderSyncService) localCostForDay(ctx context.Context, providerID int64, statDay time.Time) *float64 {
	local, ok, err := s.dataRepo.GetLocalCostForDay(ctx, providerID, statDay)
	if err != nil || !ok || local < 0 {
		return nil
	}
	return &local
}

// rechargeAdjustedBalanceEstimate 使用余额差值和指定统计日充值金额估算实际消耗。
func (s *SupplierProviderSyncService) rechargeAdjustedBalanceEstimate(ctx context.Context, provider *SupplierProvider, password string, statDay time.Time, balanceDelta float64) (estimated float64, rechargeAmount float64, usable bool, err error) {
	if s.rechargeRepo != nil {
		location := statDay.Location()
		if location == nil {
			location = time.UTC
		}
		start := time.Date(statDay.Year(), statDay.Month(), statDay.Day(), 0, 0, 0, 0, location)
		end := start.AddDate(0, 0, 1)
		localRecords, listErr := s.rechargeRepo.List(ctx, SupplierProviderRechargeListParams{
			ProviderID: provider.ID,
			Start:      start,
			End:        end,
			Page:       1,
			PageSize:   1,
		})
		if listErr == nil && localRecords.Total > 0 {
			rechargeAmount = localRecords.TotalAmount
			estimated = balanceDelta + rechargeAmount
			if estimated <= 0 {
				return 0, rechargeAmount, false, nil
			}
			return estimated, rechargeAmount, true, nil
		}
	}
	rechargeClient, ok := s.remote.(SupplierProviderRemoteRechargeClient)
	if !ok {
		return 0, 0, false, fmt.Errorf("supplier provider remote client does not support recharge history")
	}
	rechargeAmount, err = rechargeClient.FetchRechargeAmount(ctx, provider, password, statDay)
	if err != nil {
		return 0, 0, false, err
	}
	if rechargeAmount < 0 {
		return 0, 0, false, fmt.Errorf("supplier provider recharge amount must not be negative")
	}
	estimated = balanceDelta + rechargeAmount
	if estimated <= 0 {
		return 0, rechargeAmount, false, nil
	}
	return estimated, rechargeAmount, true, nil
}

// resolveCostDeviation 计算写入成本时的生效成本：
//   - upstream 模式：始终返回上游接口成本，不做偏差改写；
//   - calculated 模式：始终返回计算成本，计算成本缺失时回退上游成本；
//   - auto 模式（默认）：上游成本与计算成本偏差超过阈值时改用计算成本并记录提示。
//
// rawUpstream 始终为接口原始上游值。
func (s *SupplierProviderSyncService) resolveCostDeviation(upstream float64, calculated *supplierCalculatedCost, resolution SupplierCostSourceResolution) (effective float64, rawUpstream *float64, warning *string) {
	raw := upstream
	rawUpstream = &raw
	switch resolution.Source {
	case SupplierCostSourceUpstream:
		return upstream, rawUpstream, nil
	case SupplierCostSourceCalculated:
		if calculated == nil {
			return upstream, rawUpstream, nil
		}
		msg := fmt.Sprintf("成本来源配置为计算成本，生效成本已取计算成本 %.2f（余额差 %.2f + 充值 %.2f）", calculated.Cost, calculated.BalanceDelta, calculated.RechargeAmount)
		return calculated.Cost, rawUpstream, &msg
	}
	if calculated != nil && supplierCostDeviation(upstream, calculated.Cost) > resolution.Threshold {
		msg := supplierCalculatedCostDeviationWarning(upstream, *calculated)
		return calculated.Cost, rawUpstream, &msg
	}
	return upstream, rawUpstream, nil
}

// supplierCalculatedCostDeviationWarning 生成上游成本与计算成本偏差过大时的中文提示。
func supplierCalculatedCostDeviationWarning(upstream float64, calculated supplierCalculatedCost) string {
	pct := int(math.Round(supplierCostDeviation(upstream, calculated.Cost) * 100))
	return fmt.Sprintf("上游成本 %.2f 与计算成本 %.2f 偏差 %d%%，生效成本已取计算成本（余额差 %.2f + 充值 %.2f）", upstream, calculated.Cost, pct, calculated.BalanceDelta, calculated.RechargeAmount)
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func (s *SupplierProviderSyncService) RefreshToken(ctx context.Context, providerID int64) (SupplierProviderAuthToken, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceManual)
	provider, err := s.validSyncProvider(ctx, providerID)
	if err != nil {
		return SupplierProviderAuthToken{}, err
	}
	logger.LegacyPrintf("supplier_provider_sync_service", "manual auth action provider_id=%d provider_code=%s provider_type=%s newapi_auth_mode=%s cookie_session=%t", provider.ID, provider.Code, provider.ProviderType, provider.NewAPIAuthMode, normalizeSupplierProviderType(provider.ProviderType) == SupplierProviderTypeNewAPI && supplierNewAPIUsesCookieSession(provider))
	if normalizeSupplierProviderType(provider.ProviderType) == SupplierProviderTypeNewAPI && supplierNewAPIUsesCookieSession(provider) {
		reauthenticator, ok := s.remote.(SupplierProviderRemoteReauthenticator)
		if !ok {
			return SupplierProviderAuthToken{}, infraerrors.BadRequest("SUPPLIER_PROVIDER_REAUTH_UNSUPPORTED", "current supplier type does not support manual reauthentication")
		}
		token, authErr := reauthenticator.Reauthenticate(ctx, provider, s.providerPassword(provider))
		return s.finishManualAuthResult(ctx, provider.ID, token, authErr)
	}
	refresher, ok := s.remote.(SupplierProviderRemoteTokenRefresher)
	if !ok {
		return SupplierProviderAuthToken{}, infraerrors.BadRequest("SUPPLIER_PROVIDER_TOKEN_REFRESH_UNSUPPORTED", "current supplier type does not support manual token refresh")
	}
	token, authErr := refresher.RefreshToken(ctx, provider)
	return s.finishManualAuthResult(ctx, provider.ID, token, authErr)
}

// finishManualAuthResult 根据手动刷新/重新登录结果维护“需重新登录”状态：
// 成功清除标记；明确凭据失效时记录标记；其余错误保持原状态。
func (s *SupplierProviderSyncService) finishManualAuthResult(ctx context.Context, providerID int64, token SupplierProviderAuthToken, err error) (SupplierProviderAuthToken, error) {
	if err != nil {
		if IsSupplierProviderReauthRequired(err) {
			reason := supplierProviderReauthRequiredReason(err)
			if markErr := s.providerRepo.MarkReauthRequired(ctx, providerID, reason, time.Now()); markErr != nil {
				logger.LegacyPrintf("supplier_provider_sync_service", "mark supplier provider reauth required failed provider_id=%d err=%v", providerID, markErr)
			}
			return SupplierProviderAuthToken{}, wrapSupplierProviderReauthRequired(errors.New(reason))
		}
		return SupplierProviderAuthToken{}, err
	}
	s.clearProviderReauthRequired(ctx, providerID)
	return token, nil
}

// Reauthenticate 手动强制重新登录：用已保存密码重新获取登录凭据并覆盖本地缓存，
// 不触发任何同步阶段，也不会写入同步运行记录。
func (s *SupplierProviderSyncService) Reauthenticate(ctx context.Context, providerID int64) (SupplierProviderAuthToken, error) {
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceManual)
	provider, err := s.validSyncProvider(ctx, providerID)
	if err != nil {
		return SupplierProviderAuthToken{}, err
	}
	switch normalizeSupplierProviderType(provider.ProviderType) {
	case SupplierProviderTypeNewAPI, SupplierProviderTypeSub2API:
	default:
		return SupplierProviderAuthToken{}, infraerrors.BadRequest("SUPPLIER_PROVIDER_REAUTH_UNSUPPORTED", "current supplier type does not support manual reauthentication")
	}
	reauthenticator, ok := s.remote.(SupplierProviderRemoteReauthenticator)
	if !ok {
		return SupplierProviderAuthToken{}, infraerrors.BadRequest("SUPPLIER_PROVIDER_REAUTH_UNSUPPORTED", "current supplier type does not support manual reauthentication")
	}
	logger.LegacyPrintf("supplier_provider_sync_service", "manual reauthenticate provider_id=%d provider_code=%s provider_type=%s newapi_auth_mode=%s", provider.ID, provider.Code, provider.ProviderType, provider.NewAPIAuthMode)
	token, authErr := reauthenticator.Reauthenticate(ctx, provider, s.providerPassword(provider))
	return s.finishManualAuthResult(ctx, provider.ID, token, authErr)
}

// ListSyncRuns 返回单个供应商最近的同步运行记录，供管理端查看各阶段失败原因。
func (s *SupplierProviderSyncService) ListSyncRuns(ctx context.Context, providerID int64, page, pageSize int) (SupplierProviderSyncRunListResult, error) {
	if providerID <= 0 {
		return SupplierProviderSyncRunListResult{}, infraerrors.BadRequest("SUPPLIER_PROVIDER_INVALID", "provider id must be positive")
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	items, total, err := s.dataRepo.ListSyncRuns(ctx, providerID, page, pageSize)
	if err != nil {
		return SupplierProviderSyncRunListResult{}, fmt.Errorf("list supplier provider sync runs: %w", err)
	}
	return SupplierProviderSyncRunListResult{Items: items, Total: total}, nil
}

// SupplierProviderUpstreamSessionsResult 是上游登录会话快照。
// 上游的会话列表包含当前会话，因此 Count 大于 1 即表示存在未被吊销的残留会话。
type SupplierProviderUpstreamSessionsResult struct {
	ProviderID int64 `json:"provider_id"`
	Supported  bool  `json:"supported"`
	// CredentialAvailable 为 false 表示本地没有该供应商的可用登录凭据，本次没能真正查询上游。
	// 此时 Count 固定为 0，但它代表「查不了」而非「没有会话」，前端必须区分展示。
	CredentialAvailable bool      `json:"credential_available"`
	Count               int       `json:"count"`
	Message             string    `json:"message,omitempty"`
	CheckedAt           time.Time `json:"checked_at"`
}

// SupplierProviderUpstreamSessionRevokeResult 是一次上游会话清理的结果。
type SupplierProviderUpstreamSessionRevokeResult struct {
	ProviderID   int64     `json:"provider_id"`
	RevokedCount int       `json:"revoked_count"`
	Message      string    `json:"message,omitempty"`
	RevokedAt    time.Time `json:"revoked_at"`
}

// upstreamSessionProvider 取用于会话管理的供应商。
// 与同步流程不同，这里不要求供应商处于启用状态：已停用的供应商同样可能残留未吊销的登录会话。
func (s *SupplierProviderSyncService) upstreamSessionProvider(ctx context.Context, providerID int64) (*SupplierProvider, error) {
	provider, err := s.providerRepo.GetByID(ctx, providerID)
	if err != nil {
		return nil, err
	}
	if normalizeSupplierProviderType(provider.ProviderType) != SupplierProviderTypeNewAPI {
		// 会话管理接口是 New API 特有的能力。
		return nil, ErrSupplierProviderUpstreamSessionUnsupported
	}
	return provider, nil
}

// upstreamSessionCredentialMissingMessage 是本地无凭据时的统一说明。
// 这段文案存在的意义是避免把「读不到」显示成「没有会话」——用户会因此误判上游状态。
const upstreamSessionCredentialMissingMessage = "本地未缓存该供应商的登录凭据，本次没有真正查询上游；请先在该供应商上完成一次登录或同步，再重新检查。"

// listUpstreamSessionsForReport 读取上游会话概览。
// allowLogin 为 true（用户显式要求）且本地无凭据时，用已保存的密码登录一次再查询；
// 其余情况保持只读语义，绝不因为一次查询而新增上游会话。
func (s *SupplierProviderSyncService) listUpstreamSessionsForReport(ctx context.Context, manager SupplierProviderRemoteSessionManager, provider *SupplierProvider, allowLogin bool) (SupplierProviderUpstreamSessionSummary, error) {
	if !allowLogin {
		return manager.ListUpstreamSessions(ctx, provider)
	}
	password := s.providerPassword(provider)
	if strings.TrimSpace(password) == "" {
		// 没有密码就不存在登录的可能，直接退回只读查询，省掉一次注定失败的往返。
		return manager.ListUpstreamSessions(ctx, provider)
	}
	return manager.ListUpstreamSessionsWithLogin(ctx, provider, password)
}

// upstreamSessionUnavailableMessage 在只读查询发现本地无凭据时给出可操作的说明。
func upstreamSessionUnavailableMessage(allowLogin bool, password string) string {
	if !allowLogin {
		return upstreamSessionCredentialMissingMessage
	}
	if strings.TrimSpace(password) == "" {
		return "本地未缓存该供应商的登录凭据，且未配置登录密码，无法自动登录查询；请先在供应商配置中补全密码。"
	}
	return upstreamSessionCredentialMissingMessage
}

// GetUpstreamSessions 查询上游当前持有的登录会话数量。
func (s *SupplierProviderSyncService) GetUpstreamSessions(ctx context.Context, providerID int64) (SupplierProviderUpstreamSessionsResult, error) {
	result := SupplierProviderUpstreamSessionsResult{ProviderID: providerID, CheckedAt: time.Now()}
	provider, err := s.upstreamSessionProvider(ctx, providerID)
	if err != nil {
		return result, err
	}
	manager, ok := s.remote.(SupplierProviderRemoteSessionManager)
	if !ok {
		return result, ErrSupplierProviderUpstreamSessionUnsupported
	}
	// 概览是自动巡检路径，固定只读，不触发登录。
	summary, err := manager.ListUpstreamSessions(ctx, provider)
	if err != nil {
		return result, err
	}
	result.Supported = summary.Supported
	result.CredentialAvailable = summary.CredentialAvailable
	result.Count = summary.Count
	switch {
	case !summary.Supported:
		result.Message = "上游未提供会话管理接口，无法统计登录会话"
	case !summary.CredentialAvailable:
		result.Message = upstreamSessionCredentialMissingMessage
	}
	return result, nil
}

// SupplierProviderUpstreamSessionDetailResult 是上游登录会话明细快照。
// Current 为 true 的那条是当前同步正在使用的会话，清理时会保留它。
type SupplierProviderUpstreamSessionDetailResult struct {
	ProviderID int64 `json:"provider_id"`
	Supported  bool  `json:"supported"`
	// CredentialAvailable 为 false 表示本地没有可用凭据，Sessions 为空并不代表上游没有会话。
	CredentialAvailable bool                              `json:"credential_available"`
	Sessions            []SupplierProviderUpstreamSession `json:"sessions"`
	Message             string                            `json:"message,omitempty"`
	CheckedAt           time.Time                         `json:"checked_at"`
}

// GetUpstreamSessionDetails 查询上游登录会话明细，供管理端逐条排查残留会话。
// allowLogin 为 true 时允许在本地无凭据的情况下登录一次再查询；该路径会产生新的上游会话，
// 只能由用户显式点按「登录并读取」触发。
func (s *SupplierProviderSyncService) GetUpstreamSessionDetails(ctx context.Context, providerID int64, allowLogin bool) (SupplierProviderUpstreamSessionDetailResult, error) {
	result := SupplierProviderUpstreamSessionDetailResult{ProviderID: providerID, CheckedAt: time.Now()}
	provider, err := s.upstreamSessionProvider(ctx, providerID)
	if err != nil {
		return result, err
	}
	manager, ok := s.remote.(SupplierProviderRemoteSessionManager)
	if !ok {
		return result, ErrSupplierProviderUpstreamSessionUnsupported
	}
	summary, err := s.listUpstreamSessionsForReport(ctx, manager, provider, allowLogin)
	if err != nil {
		return result, err
	}
	result.Supported = summary.Supported
	result.CredentialAvailable = summary.CredentialAvailable
	result.Sessions = summary.Sessions
	if result.Sessions == nil {
		// 空结果统一序列化成 []，前端不必再区分 null 与空数组。
		result.Sessions = []SupplierProviderUpstreamSession{}
	}
	switch {
	case !summary.Supported:
		result.Message = "上游未提供会话管理接口，无法读取登录会话明细"
	case !summary.CredentialAvailable:
		result.Message = upstreamSessionUnavailableMessage(allowLogin, s.providerPassword(provider))
	}
	return result, nil
}

// RevokeUpstreamSessions 清理上游除当前会话以外的登录会话，保留当前会话以不打断正在进行的同步。
func (s *SupplierProviderSyncService) RevokeUpstreamSessions(ctx context.Context, providerID int64) (SupplierProviderUpstreamSessionRevokeResult, error) {
	result := SupplierProviderUpstreamSessionRevokeResult{ProviderID: providerID, RevokedAt: time.Now()}
	provider, err := s.upstreamSessionProvider(ctx, providerID)
	if err != nil {
		return result, err
	}
	manager, ok := s.remote.(SupplierProviderRemoteSessionManager)
	if !ok {
		return result, ErrSupplierProviderUpstreamSessionUnsupported
	}
	count, err := manager.RevokeOtherUpstreamSessions(ctx, provider)
	if err != nil {
		return result, err
	}
	result.RevokedCount = count
	logger.LegacyPrintf("supplier_provider_sync_service", "revoke upstream sessions provider_id=%d provider_code=%s revoked_count=%d", provider.ID, provider.Code, count)
	return result, nil
}
