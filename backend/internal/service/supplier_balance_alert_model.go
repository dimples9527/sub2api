package service

import (
	"context"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

var (
	ErrSupplierBalanceAlertConfigNotFound = infraerrors.NotFound("SUPPLIER_BALANCE_ALERT_CONFIG_NOT_FOUND", "供应商余额预警配置不存在")
	ErrSupplierBalanceAlertEventNotFound  = infraerrors.NotFound("SUPPLIER_BALANCE_ALERT_EVENT_NOT_FOUND", "供应商余额预警事件不存在")
	ErrSupplierBalanceAlertEventActive    = infraerrors.Conflict("SUPPLIER_BALANCE_ALERT_EVENT_ACTIVE", "活动中的余额预警事件不能删除，请等待余额恢复后再删除")
	ErrSupplierBalanceAlertInvalid        = infraerrors.BadRequest("SUPPLIER_BALANCE_ALERT_INVALID", "供应商余额预警参数无效")
	ErrSupplierBalanceAlertScanBusy       = infraerrors.Conflict("SUPPLIER_BALANCE_ALERT_SCAN_BUSY", "供应商余额预警扫描正在执行")
)

const (
	SupplierBalanceAlertEventLow               = "balance_low"
	SupplierBalanceAlertEventRecovered         = "balance_recovered"
	SupplierBalanceAlertEventDepletionExpected = "balance_depletion_expected"
	SupplierBalanceAlertEventActive            = "active"
	SupplierBalanceAlertEventResolved          = "resolved"
	SupplierBalanceAlertScanStatusNever        = "never"
	SupplierBalanceAlertScanStatusOK           = "ok"
	SupplierBalanceAlertScanStatusSkip         = "skipped"
	SupplierBalanceAlertScanStatusError        = "error"
)

const (
	SupplierBalanceAlertDefaultInterval         = 15 * time.Minute
	SupplierBalanceAlertDefaultCooldown         = time.Hour
	SupplierBalanceAlertDefaultDepletionWindow  = 30 * time.Minute
	SupplierBalanceAlertDefaultDepletionMinutes = 60
	SupplierBalanceAlertDefaultDepletionMinDrop = "1"
	SupplierBalanceAlertMinDepletionWindow      = time.Minute
	SupplierBalanceAlertMaxDepletionWindow      = 24 * time.Hour
	SupplierBalanceAlertMinDepletionMinutes     = 1
	SupplierBalanceAlertMaxDepletionMinutes     = 7 * 24 * 60
)

type SupplierBalanceProvider struct {
	ID                 int64
	Code               string
	Name               string
	ProviderType       string
	BaseURL            string
	LoginURL           string
	APIKeysURL         string
	GroupsURL          string
	AvailableGroupsURL string
	BalanceURL         string
	UsageCostURL       string
	Username           string
	Email              string
	Enabled            bool
	TurnstileEnabled   bool
	CurrentBalance     float64
	LastSyncAt         *time.Time
}

type SupplierBalanceSource interface {
	ListEnabledProviders(ctx context.Context) ([]SupplierBalanceProvider, error)
	FetchBalance(ctx context.Context, provider SupplierBalanceProvider) (decimal.Decimal, error)
}

// SupplierBalanceDepletionGlobalSettings 是预计耗尽预警的全局总开关与默认参数。
// 总开关关闭时所有供应商均不触发；开启后供应商级可按需覆盖开关与三项参数。
type SupplierBalanceDepletionGlobalSettings struct {
	Enabled          bool            `json:"enabled"`
	WindowSeconds    int             `json:"window_seconds"`
	DepletionMinutes int             `json:"depletion_minutes"`
	MinDrop          decimal.Decimal `json:"min_drop"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type SupplierBalanceDepletionGlobalSettingsInput struct {
	Enabled          bool   `json:"enabled"`
	WindowSeconds    int    `json:"window_seconds"`
	DepletionMinutes int    `json:"depletion_minutes"`
	MinDrop          string `json:"min_drop"`
}

type SupplierBalanceAlertConfig struct {
	ID              int64           `json:"id"`
	ProviderID      int64           `json:"provider_id"`
	ProviderCode    string          `json:"provider_code"`
	ProviderName    string          `json:"provider_name"`
	ProviderType    string          `json:"provider_type"`
	ProviderEnabled bool            `json:"provider_enabled"`
	Enabled         bool            `json:"enabled"`
	Threshold       decimal.Decimal `json:"threshold"`
	Cooldown        time.Duration   `json:"-"`
	CooldownSeconds int             `json:"cooldown_seconds"`
	// 以下四项为合并全局设置后的生效值，供扫描逻辑直接使用。
	DepletionEnabled               bool             `json:"depletion_enabled"`
	DepletionWindowSeconds         int              `json:"depletion_window_seconds"`
	DepletionMinutes               int              `json:"depletion_minutes"`
	DepletionMinDrop               decimal.Decimal  `json:"depletion_min_drop"`
	DepletionEnabledOverride       *bool            `json:"depletion_enabled_override,omitempty"`
	DepletionWindowSecondsOverride *int             `json:"depletion_window_seconds_override,omitempty"`
	DepletionMinutesOverride       *int             `json:"depletion_minutes_override,omitempty"`
	DepletionMinDropOverride       *decimal.Decimal `json:"depletion_min_drop_override,omitempty"`
	LastScanAt                     *time.Time       `json:"last_scan_at,omitempty"`
	LastBalance                    *decimal.Decimal `json:"last_balance,omitempty"`
	LastScanStatus                 string           `json:"last_scan_status"`
	LastScanError                  string           `json:"last_scan_error,omitempty"`
	CreatedAt                      time.Time        `json:"created_at"`
	UpdatedAt                      time.Time        `json:"updated_at"`
}

type SupplierBalanceAlertConfigInput struct {
	Enabled                        bool   `json:"enabled"`
	Threshold                      string `json:"threshold"`
	CooldownSeconds                int    `json:"cooldown_seconds"`
	DepletionEnabledOverride       *bool  `json:"depletion_enabled_override,omitempty"`
	DepletionWindowSecondsOverride *int   `json:"depletion_window_seconds_override,omitempty"`
	DepletionMinutesOverride       *int   `json:"depletion_minutes_override,omitempty"`
	DepletionMinDropOverride       string `json:"depletion_min_drop_override,omitempty"`
}

// SupplierBalanceSnapshot 是供应商余额历史中的一条有效快照。
// 余额与成本快照共用 supplier_provider_metric_snapshots，只认 current_balance > 0 的记录。
type SupplierBalanceSnapshot struct {
	Balance    decimal.Decimal
	CapturedAt time.Time
}

type SupplierBalanceAlertEvent struct {
	ID           int64           `json:"id"`
	ProviderID   int64           `json:"provider_id"`
	ProviderCode string          `json:"provider_code"`
	ProviderName string          `json:"provider_name"`
	ProviderType string          `json:"provider_type"`
	EventType    string          `json:"event_type"`
	Status       string          `json:"status"`
	Balance      decimal.Decimal `json:"balance"`
	Threshold    decimal.Decimal `json:"threshold"`
	Cooldown     time.Duration   `json:"-"`
	ObservedAt   time.Time       `json:"observed_at"`
	ResolvedAt   *time.Time      `json:"resolved_at,omitempty"`
	LastSeenAt   time.Time       `json:"last_seen_at"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	// 只有账号级成本事件会填这三项，供应商级事件保持零值：
	// 通知需要直接说明「哪个上游账号」，否则运维还得自己按供应商去翻。
	AccountID   int64  `json:"account_id,omitempty"`
	AccountName string `json:"account_name,omitempty"`
	UpstreamKey string `json:"upstream_key,omitempty"`
	// 只有「预计耗尽」事件会填这三项，用于说明速率与预计耗尽时间：
	DepletionETAMinutes *decimal.Decimal `json:"depletion_eta_minutes,omitempty"`
	BurnRatePerHour     *decimal.Decimal `json:"burn_rate_per_hour,omitempty"`
	WindowSeconds       *int             `json:"window_seconds,omitempty"`
}

type SupplierBalanceAlertEventListParams struct {
	ProviderID int64
	EventType  string
	Status     string
	Page       int
	PageSize   int
}

type SupplierBalanceAlertEventListResult struct {
	Items    []SupplierBalanceAlertEvent `json:"items"`
	Total    int64                       `json:"total"`
	Page     int                         `json:"page"`
	PageSize int                         `json:"page_size"`
}

type SupplierBalanceAlertScanProviderResult struct {
	ProviderID         int64            `json:"provider_id"`
	ProviderName       string           `json:"provider_name"`
	Status             string           `json:"status"`
	Balance            *decimal.Decimal `json:"balance,omitempty"`
	EventType          string           `json:"event_type,omitempty"`
	DepletionTriggered bool             `json:"depletion_triggered,omitempty"`
	Message            string           `json:"message,omitempty"`
}

type SupplierBalanceAlertScanResult struct {
	StartedAt          time.Time                                `json:"started_at"`
	FinishedAt         time.Time                                `json:"finished_at"`
	Checked            int                                      `json:"checked"`
	Skipped            int                                      `json:"skipped"`
	Triggered          int                                      `json:"triggered"`
	Recovered          int                                      `json:"recovered"`
	DepletionTriggered int                                      `json:"depletion_triggered"`
	Failed             int                                      `json:"failed"`
	Providers          []SupplierBalanceAlertScanProviderResult `json:"providers"`
}

type SupplierBalanceAlertRepository interface {
	GetDepletionGlobalSettings(ctx context.Context) (*SupplierBalanceDepletionGlobalSettings, error)
	UpsertDepletionGlobalSettings(ctx context.Context, input SupplierBalanceDepletionGlobalSettingsInput) (*SupplierBalanceDepletionGlobalSettings, error)
	ListConfigs(ctx context.Context, providerID int64) ([]SupplierBalanceAlertConfig, error)
	GetConfig(ctx context.Context, providerID int64) (*SupplierBalanceAlertConfig, error)
	UpsertConfig(ctx context.Context, providerID int64, input SupplierBalanceAlertConfigInput) (*SupplierBalanceAlertConfig, error)
	UpdateScanState(ctx context.Context, providerID int64, now time.Time, balance *decimal.Decimal, status, message string) error
	// GetBalanceBaseline 返回观测窗口内最早的一条有效余额快照；不足时返回 nil。
	GetBalanceBaseline(ctx context.Context, providerID int64, window time.Duration, now time.Time) (*SupplierBalanceSnapshot, error)
	GetActiveLowEvent(ctx context.Context, providerID int64) (*SupplierBalanceAlertEvent, error)
	CreateEvent(ctx context.Context, event *SupplierBalanceAlertEvent) error
	TouchActiveLowEvent(ctx context.Context, eventID int64, balance decimal.Decimal, now time.Time) error
	ResolveActiveLowEvent(ctx context.Context, eventID int64, now time.Time, balance decimal.Decimal) error
	ListEvents(ctx context.Context, params SupplierBalanceAlertEventListParams) (SupplierBalanceAlertEventListResult, error)
	DeleteEvent(ctx context.Context, eventID int64) error
}

type SupplierBalanceAlertDispatcher interface {
	Dispatch(ctx context.Context, event SupplierBalanceAlertEvent) error
}
