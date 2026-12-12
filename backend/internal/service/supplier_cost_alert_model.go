package service

import (
	"context"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

var (
	ErrSupplierCostAlertConfigNotFound = infraerrors.NotFound("SUPPLIER_COST_ALERT_CONFIG_NOT_FOUND", "供应商成本超额预警配置不存在")
	ErrSupplierCostAlertEventNotFound  = infraerrors.NotFound("SUPPLIER_COST_ALERT_EVENT_NOT_FOUND", "供应商成本超额预警事件不存在")
	ErrSupplierCostAlertInvalid        = infraerrors.BadRequest("SUPPLIER_COST_ALERT_INVALID", "供应商成本超额预警参数无效")
)

const (
	SupplierCostAlertEventOverrun   = "cost_overrun"
	SupplierCostAlertEventRecovered = "cost_recovered"
	SupplierCostAlertEventActive    = "active"
	SupplierCostAlertEventResolved  = "resolved"
)

// SupplierCostAlertSettings 是成本超额预警的全局默认配置。
type SupplierCostAlertSettings struct {
	Amount decimal.Decimal `json:"amount"`
}

// SupplierCostAlertOverride 是单个供应商的成本超额预警覆盖配置。
type SupplierCostAlertOverride struct {
	ID         int64           `json:"id"`
	ProviderID int64           `json:"provider_id"`
	Enabled    bool            `json:"enabled"`
	Amount     decimal.Decimal `json:"amount"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

type SupplierCostAlertOverrideInput struct {
	ProviderID int64  `json:"provider_id"`
	Enabled    bool   `json:"enabled"`
	Amount     string `json:"amount"`
}

// SupplierCostAlertEvent 记录一次上游成本高于本地成本的预警状态。
type SupplierCostAlertEvent struct {
	ID            int64           `json:"id"`
	ProviderID    int64           `json:"provider_id"`
	ProviderCode  string          `json:"provider_code"`
	ProviderName  string          `json:"provider_name"`
	EventType     string          `json:"event_type"`
	Status        string          `json:"status"`
	StatDate      time.Time       `json:"stat_date"`
	UpstreamCost  decimal.Decimal `json:"upstream_cost"`
	LocalCost     decimal.Decimal `json:"local_cost"`
	OverrunAmount decimal.Decimal `json:"overrun_amount"`
	Threshold     decimal.Decimal `json:"threshold"`
	ObservedAt    time.Time       `json:"observed_at"`
	ResolvedAt    *time.Time      `json:"resolved_at,omitempty"`
	LastSeenAt    time.Time       `json:"last_seen_at"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type SupplierCostAlertEventListParams struct {
	ProviderID int64
	EventType  string
	Status     string
	Page       int
	PageSize   int
}

type SupplierCostAlertEventListResult struct {
	Items    []SupplierCostAlertEvent `json:"items"`
	Total    int64                    `json:"total"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"page_size"`
}

// SupplierCostAlertEvaluation 是同步服务传给预警处理器的一次有效观测。
type SupplierCostAlertEvaluation struct {
	ProviderID   int64
	ProviderCode string
	ProviderName string
	StatDate     time.Time
	UpstreamCost float64
	LocalCost    float64
	ObservedAt   time.Time
}

// 账号级成本超额事件类型与状态。与供应商级事件分开命名、分开建表，
// 避免两类事件在同一个 active 唯一索引上互相顶掉。
const (
	SupplierAccountCostAlertEventOverrun   = "account_cost_overrun"
	SupplierAccountCostAlertEventRecovered = "account_cost_recovered"

	SupplierAccountCostAlertStatusActive   = "active"
	SupplierAccountCostAlertStatusResolved = "resolved"
)

// SupplierAccountCostAlertEvent 是某个上游账号当日的一次成本超额观测。
type SupplierAccountCostAlertEvent struct {
	ID            int64      `json:"id"`
	ProviderID    int64      `json:"provider_id"`
	ProviderName  string     `json:"provider_name"`
	AccountID     int64      `json:"account_id"`
	AccountName   string     `json:"account_name"`
	UpstreamKey   string     `json:"upstream_key"`
	EventType     string     `json:"event_type"`
	Status        string     `json:"status"`
	StatDate      time.Time  `json:"stat_date"`
	UpstreamCost  float64    `json:"upstream_cost"`
	LocalCost     float64    `json:"local_cost"`
	OverrunAmount float64    `json:"overrun_amount"`
	Threshold     float64    `json:"threshold"`
	ObservedAt    time.Time  `json:"observed_at"`
	ResolvedAt    *time.Time `json:"resolved_at,omitempty"`
	LastSeenAt    time.Time  `json:"last_seen_at"`
}

// SupplierAccountCostAlertEvaluationService 是账号级预警处理器收到的观测。
//
// 阈值不单独配置，直接沿用该供应商的生效阈值（全局 + 供应商覆盖）：
// 账号级另设一套阈值，会出现「供应商级没报警、账号级却报警」的自相矛盾。
type SupplierAccountCostAlertEvaluationService struct {
	ProviderID   int64
	ProviderName string
	AccountID    int64
	AccountName  string
	UpstreamKey  string
	StatDate     time.Time
	UpstreamCost float64
	LocalCost    float64
	ObservedAt   time.Time
}

// SupplierAccountCostAlertSettings 是账号级超额的全局默认阈值。
type SupplierAccountCostAlertSettings struct {
	Amount    decimal.Decimal `json:"amount"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// SupplierAccountCostAlertOverride 是单个上游账号的阈值覆盖，优先于全局默认。
type SupplierAccountCostAlertOverride struct {
	AccountID   int64           `json:"account_id"`
	AccountName string          `json:"account_name"`
	UpstreamKey string          `json:"upstream_account_key"`
	ProviderID  int64           `json:"provider_id"`
	ProviderName string         `json:"provider_name"`
	Amount      decimal.Decimal `json:"amount"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// SupplierAccountCostAlertThresholdProvider 提供账号级判定线：账号覆盖优先，其次全局默认。
type SupplierAccountCostAlertThresholdProvider interface {
	AccountCostAlertThreshold(ctx context.Context, accountID int64) (decimal.Decimal, error)
}

// SupplierCostAlertHandler 由供应商成本预警模块实现，供成本同步成功落库后调用。
type SupplierCostAlertHandler interface {
	Evaluate(ctx context.Context, evaluation SupplierCostAlertEvaluation) error
	// EvaluateAccount 评估单个上游账号的成本超额，与供应商级共用阈值。
	EvaluateAccount(ctx context.Context, evaluation SupplierAccountCostAlertEvaluationService) error
}

type SupplierCostAlertRepository interface {
	GetSettings(ctx context.Context) (*SupplierCostAlertSettings, error)
	UpdateSettings(ctx context.Context, amount decimal.Decimal) (*SupplierCostAlertSettings, error)
	GetOverrideByProvider(ctx context.Context, providerID int64) (*SupplierCostAlertOverride, error)
	ListOverrides(ctx context.Context) ([]SupplierCostAlertOverride, error)
	UpsertOverride(ctx context.Context, override *SupplierCostAlertOverride) (*SupplierCostAlertOverride, error)
	DeleteOverride(ctx context.Context, id int64) error
	GetActiveOverrunEvent(ctx context.Context, providerID int64) (*SupplierCostAlertEvent, error)
	CreateEvent(ctx context.Context, event *SupplierCostAlertEvent) error
	TouchActiveOverrunEvent(ctx context.Context, eventID int64, event SupplierCostAlertEvent) error
	ResolveActiveOverrunEvent(ctx context.Context, eventID int64, now time.Time) error
	ListEvents(ctx context.Context, params SupplierCostAlertEventListParams) (SupplierCostAlertEventListResult, error)
	// 账号级事件：与供应商级事件分表存放，方法一一对应。
	GetActiveAccountOverrunEvent(ctx context.Context, accountID int64) (*SupplierAccountCostAlertEvent, error)
	CreateAccountEvent(ctx context.Context, event *SupplierAccountCostAlertEvent) error
	TouchActiveAccountOverrunEvent(ctx context.Context, eventID int64, event SupplierAccountCostAlertEvent) error
	ResolveActiveAccountOverrunEvent(ctx context.Context, eventID int64, now time.Time) error
	// 账号级阈值：全局默认一行 + 按账号覆盖。
	GetAccountCostAlertSettings(ctx context.Context) (*SupplierAccountCostAlertSettings, error)
	UpdateAccountCostAlertSettings(ctx context.Context, amount decimal.Decimal) (*SupplierAccountCostAlertSettings, error)
	ListAccountCostAlertOverrides(ctx context.Context) ([]SupplierAccountCostAlertOverride, error)
	GetAccountCostAlertOverride(ctx context.Context, accountID int64) (*SupplierAccountCostAlertOverride, error)
	UpsertAccountCostAlertOverride(ctx context.Context, accountID int64, amount decimal.Decimal) (*SupplierAccountCostAlertOverride, error)
	DeleteAccountCostAlertOverride(ctx context.Context, accountID int64) error
}
