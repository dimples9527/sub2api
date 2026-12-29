package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func supplierProviderJSONScalarText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return strings.Trim(strings.TrimSpace(string(raw)), `"`)
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case float64:
		return strconv.FormatInt(int64(typed), 10)
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}

const (
	SupplierProviderTypeSub2API = "sub2api"
	SupplierProviderTypeNewAPI  = "newapi"
)

type SupplierProviderRemoteRegistry struct {
	sub2api *SupplierSub2APIClient
	newapi  *SupplierNewAPIClient
}

// SupplierProviderRechargeRecord 是上游充值记录在供应商模块内的统一表示。
type SupplierProviderRechargeRecord struct {
	ExternalID   string
	ExternalCode string
	RechargeType string
	Amount       float64
	Status       string
	OccurredAt   time.Time
	Description  string
	RawPayload   json.RawMessage
}

// SupplierProviderRemoteRechargeHistoryClient 提供上游充值历史拉取能力。
type SupplierProviderRemoteRechargeHistoryClient interface {
	FetchRechargeRecords(ctx context.Context, provider *SupplierProvider, password string, start, end time.Time) ([]SupplierProviderRechargeRecord, error)
}

// SupplierProviderGroupCost 是上游某个分组在统计日内的花费。
//
// Cost 是上游标价，ActualCost 是乘过分组倍率后的实际扣费；与本地
// usage_logs.actual_cost（用户实际扣费）比对时必须用 ActualCost，否则量纲不一致。
type SupplierProviderGroupCost struct {
	ProviderSlug string
	GroupKey     string
	GroupName    string
	Cost         float64
	ActualCost   float64
	Requests     int64
	TotalTokens  int64
}

// SupplierProviderGroupCostEmptyError 表示上游请求成功、但分组花费为空。
//
// 必须与「分组花费确实为 0」区分开：调用方据此保留历史值并标记 stale，
// 绝不能把空结果当成 0 覆盖已有成本。
type SupplierProviderGroupCostEmptyError struct {
	ProviderSlug string
}

func (e SupplierProviderGroupCostEmptyError) Error() string {
	return fmt.Sprintf("supplier %s group cost response contains no groups", e.ProviderSlug)
}

// IsSupplierProviderGroupCostEmpty 判断错误是否属于「拉取成功但分组为空」。
func IsSupplierProviderGroupCostEmpty(err error) bool {
	var target SupplierProviderGroupCostEmptyError
	return errors.As(err, &target)
}

// ErrSupplierProviderGroupCostUnsupported 表示该供应商类型未实现分组花费拉取。
var ErrSupplierProviderGroupCostUnsupported = errors.New("supplier provider type does not support group cost")

// SupplierProviderRemoteGroupCostClient 提供上游按分组的花费明细。
//
// 用能力接口而不是并进主接口：newapi 本期不实现分组拉取，留空即跳过，
// 不应被迫写一个永远返回错误的空实现。
type SupplierProviderRemoteGroupCostClient interface {
	FetchGroupCosts(ctx context.Context, provider *SupplierProvider, password string, day time.Time) ([]SupplierProviderGroupCost, error)
}

// ErrSupplierProviderAccountCostUnsupported 表示该供应商类型未实现 key 级成本查询。
var ErrSupplierProviderAccountCostUnsupported = errors.New("supplier provider type does not support account cost")

// SupplierProviderRemoteAccountCostClient 提供上游 API Key 维度的当日用量。
type SupplierProviderRemoteAccountCostClient interface {
	FetchAccountCosts(ctx context.Context, provider *SupplierProvider, password string, apiKeyIDs []int64) (map[int64]float64, error)
}

// SupplierProviderRemoteAccountCostByGroupClient 提供「分组即账号」型供应商的当日用量。
//
// newapi 没有按 key 查用量的接口，但一个分组恰好对应一个上游账号（账号表的 group_key
// 与分组花费的 group_key 一一对应），因此按分组名取花费即可当作该账号的成本。
// 与 key 维度接口并存、优先使用：sub2api 仍走 key 维度，不能按分组取（一个组可能挂多个 key）。
type SupplierProviderRemoteAccountCostByGroupClient interface {
	FetchAccountCostsByGroup(ctx context.Context, provider *SupplierProvider, password string, day time.Time, groupKeys []string) (map[string]float64, error)
}

// SupplierProviderRemoteAccountCostByGroupCapability 按供应商声明是否支持按分组取账号成本。
//
// 注册表本身统一实现 FetchAccountCostsByGroup（内部按供应商类型分派），因此不能只靠
// 接口断言决定走不走向分组路径，否则只支持 key 维度的 sub2api 也会被误判；需要由
// 注册表按底层客户端能力回答。
type SupplierProviderRemoteAccountCostByGroupCapability interface {
	SupportsAccountCostByGroup(provider *SupplierProvider) bool
}

// SupplierProviderUpstreamSession 描述上游一条登录会话的可展示信息。
// 上游不返回 is_current，Current 由本地已缓存会话的 sid 精确比对得出。
type SupplierProviderUpstreamSession struct {
	SID string `json:"sid"`
	// Current 表示这条会话正是当前同步正在使用的那条，清理时必须保留它。
	Current      bool      `json:"current"`
	Status       string    `json:"status"`
	LoginMethod  string    `json:"login_method"`
	IP           string    `json:"ip"`
	UserAgent    string    `json:"user_agent"`
	CreatedAt    time.Time `json:"created_at"`
	LastActiveAt time.Time `json:"last_active_at"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// SupplierProviderUpstreamSessionSummary 描述上游当前持有的登录会话。
// 上游的会话列表包含当前正在使用的会话，因此 Count 至少为 1；大于 1 即说明存在未被吊销的残留会话。
type SupplierProviderUpstreamSessionSummary struct {
	// Supported 表示上游是否提供会话管理接口，老版本 New API 没有该接口。
	Supported bool
	// CredentialAvailable 表示本地是否缓存了可用于查询的登录凭据。
	// 为 false 时 Count 一定是 0，但这个 0 表示「查不了」而不是「没有会话」，
	// 调用方必须据此显示明确的说明，绝不能把 0 当成「上游没有残留会话」。
	CredentialAvailable bool
	Count               int
	// Sessions 为会话明细，概览接口只取 Count，明细接口才把它透出给前端。
	Sessions []SupplierProviderUpstreamSession
}

// SupplierProviderRemoteSessionManager 提供上游登录会话的查询与清理能力。
// ListUpstreamSessions / RevokeOtherUpstreamSessions 复用当前已缓存的会话凭据，
// 不会触发新的登录，避免查询行为本身制造新会话；代价是本地没有凭据时查不了，
// 此时由 CredentialAvailable=false 如实反馈。
// ListUpstreamSessionsWithLogin 是唯一会在查询前主动登录的入口，供用户显式发起的操作使用。
type SupplierProviderRemoteSessionManager interface {
	ListUpstreamSessions(ctx context.Context, provider *SupplierProvider) (SupplierProviderUpstreamSessionSummary, error)
	// ListUpstreamSessionsWithLogin 在本地没有可用凭据时用给定密码登录一次再查询。
	// 登录会在上游新增一条会话，因此只应由用户显式确认的操作触发，不能用在自动巡检路径上。
	ListUpstreamSessionsWithLogin(ctx context.Context, provider *SupplierProvider, password string) (SupplierProviderUpstreamSessionSummary, error)
	RevokeOtherUpstreamSessions(ctx context.Context, provider *SupplierProvider) (int, error)
}

func NewSupplierProviderRemoteRegistry(httpClient *http.Client, tokenCache SupplierProviderTokenCache, turnstileSolver SupplierTurnstileSolver) *SupplierProviderRemoteRegistry {
	return &SupplierProviderRemoteRegistry{
		sub2api: NewSupplierSub2APIClient(httpClient, tokenCache, turnstileSolver),
		newapi:  NewSupplierNewAPIClient(httpClient, tokenCache, turnstileSolver),
	}
}

func (r *SupplierProviderRemoteRegistry) SetAuthAuditor(auditor SupplierProviderAuthAuditor) {
	if r == nil {
		return
	}
	r.sub2api.SetAuthAuditor(auditor)
	r.newapi.SetAuthAuditor(auditor)
}

func (r *SupplierProviderRemoteRegistry) FetchAccounts(ctx context.Context, provider *SupplierProvider, password string) ([]SupplierProviderRemoteAccount, error) {
	client, err := r.client(provider)
	if err != nil {
		return nil, err
	}
	return client.FetchAccounts(ctx, provider, password)
}

func (r *SupplierProviderRemoteRegistry) FetchGroups(ctx context.Context, provider *SupplierProvider, password string) ([]SupplierProviderRemoteGroup, error) {
	client, err := r.client(provider)
	if err != nil {
		return nil, err
	}
	return client.FetchGroups(ctx, provider, password)
}

func (r *SupplierProviderRemoteRegistry) FetchBalance(ctx context.Context, provider *SupplierProvider, password string) (float64, error) {
	client, err := r.client(provider)
	if err != nil {
		return 0, err
	}
	return client.FetchBalance(ctx, provider, password)
}

func (r *SupplierProviderRemoteRegistry) FetchCost(ctx context.Context, provider *SupplierProvider, password string, day time.Time) (float64, error) {
	client, err := r.client(provider)
	if err != nil {
		return 0, err
	}
	return client.FetchCost(ctx, provider, password, day)
}

// FetchGroupCosts 拉取上游分组花费明细；供应商类型未实现该能力时返回
// ErrSupplierProviderGroupCostUnsupported，由服务层跳过该供应商而不是判为失败。
func (r *SupplierProviderRemoteRegistry) FetchGroupCosts(ctx context.Context, provider *SupplierProvider, password string, day time.Time) ([]SupplierProviderGroupCost, error) {
	client, err := r.client(provider)
	if err != nil {
		return nil, err
	}
	groupCostClient, ok := client.(SupplierProviderRemoteGroupCostClient)
	if !ok {
		return nil, ErrSupplierProviderGroupCostUnsupported
	}
	return groupCostClient.FetchGroupCosts(ctx, provider, password, day)
}

// FetchAccountCosts 拉取上游 key 级当日花费；类型未实现时返回
// ErrSupplierProviderAccountCostUnsupported，由调用方留空处理。
func (r *SupplierProviderRemoteRegistry) FetchAccountCosts(ctx context.Context, provider *SupplierProvider, password string, apiKeyIDs []int64) (map[int64]float64, error) {
	client, err := r.client(provider)
	if err != nil {
		return nil, err
	}
	accountCostClient, ok := client.(SupplierProviderRemoteAccountCostClient)
	if !ok {
		return nil, ErrSupplierProviderAccountCostUnsupported
	}
	return accountCostClient.FetchAccountCosts(ctx, provider, password, apiKeyIDs)
}

// FetchAccountCostsByGroup 拉取「分组即账号」型供应商的分组当日花费；类型未实现时返回
// ErrSupplierProviderAccountCostUnsupported，由调用方按能力选择其它路径或跳过。
func (r *SupplierProviderRemoteRegistry) FetchAccountCostsByGroup(ctx context.Context, provider *SupplierProvider, password string, day time.Time, groupKeys []string) (map[string]float64, error) {
	client, err := r.client(provider)
	if err != nil {
		return nil, err
	}
	groupClient, ok := client.(SupplierProviderRemoteAccountCostByGroupClient)
	if !ok {
		return nil, ErrSupplierProviderAccountCostUnsupported
	}
	return groupClient.FetchAccountCostsByGroup(ctx, provider, password, day, groupKeys)
}

// SupportsAccountCostByGroup 按供应商底层客户端能力判断是否走分组成本路径。
func (r *SupplierProviderRemoteRegistry) SupportsAccountCostByGroup(provider *SupplierProvider) bool {
	client, err := r.client(provider)
	if err != nil {
		return false
	}
	_, ok := client.(SupplierProviderRemoteAccountCostByGroupClient)
	return ok
}

func (r *SupplierProviderRemoteRegistry) FetchRechargeAmount(ctx context.Context, provider *SupplierProvider, password string, day time.Time) (float64, error) {
	client, err := r.client(provider)
	if err != nil {
		return 0, err
	}
	rechargeClient, ok := client.(SupplierProviderRemoteRechargeClient)
	if !ok {
		return 0, fmt.Errorf("supplier provider remote client does not support recharge history")
	}
	return rechargeClient.FetchRechargeAmount(ctx, provider, password, day)
}

func (r *SupplierProviderRemoteRegistry) FetchRechargeRecords(ctx context.Context, provider *SupplierProvider, password string, start, end time.Time) ([]SupplierProviderRechargeRecord, error) {
	client, err := r.client(provider)
	if err != nil {
		return nil, err
	}
	rechargeClient, ok := client.(SupplierProviderRemoteRechargeHistoryClient)
	if !ok {
		return nil, fmt.Errorf("supplier provider remote client does not support recharge history")
	}
	return rechargeClient.FetchRechargeRecords(ctx, provider, password, start, end)
}

func (r *SupplierProviderRemoteRegistry) FetchMonitorItems(ctx context.Context, provider *SupplierProvider, password string) ([]SupplierProviderMonitorItem, error) {
	client, err := r.client(provider)
	if err != nil {
		return nil, err
	}
	monitorClient, ok := client.(SupplierProviderRemoteMonitorClient)
	if !ok {
		return nil, ErrSupplierProviderInvalid
	}
	return monitorClient.FetchMonitorItems(ctx, provider, password)
}

func (r *SupplierProviderRemoteRegistry) TestEndpoint(ctx context.Context, provider *SupplierProvider, password string, scope string) (SupplierProviderEndpointTestResult, error) {
	client, err := r.client(provider)
	if err != nil {
		return SupplierProviderEndpointTestResult{}, err
	}
	tester, ok := client.(SupplierProviderRemoteTester)
	if !ok {
		return SupplierProviderEndpointTestResult{}, fmt.Errorf("supplier provider remote client does not support endpoint test")
	}
	return tester.TestEndpoint(ctx, provider, password, scope)
}

func (r *SupplierProviderRemoteRegistry) ListUpstreamSessions(ctx context.Context, provider *SupplierProvider) (SupplierProviderUpstreamSessionSummary, error) {
	client, err := r.client(provider)
	if err != nil {
		return SupplierProviderUpstreamSessionSummary{}, err
	}
	manager, ok := client.(SupplierProviderRemoteSessionManager)
	if !ok {
		// 会话管理是 New API 特有的能力，其它供应商类型不实现该接口。
		return SupplierProviderUpstreamSessionSummary{}, ErrSupplierProviderUpstreamSessionUnsupported
	}
	return manager.ListUpstreamSessions(ctx, provider)
}

func (r *SupplierProviderRemoteRegistry) ListUpstreamSessionsWithLogin(ctx context.Context, provider *SupplierProvider, password string) (SupplierProviderUpstreamSessionSummary, error) {
	client, err := r.client(provider)
	if err != nil {
		return SupplierProviderUpstreamSessionSummary{}, err
	}
	manager, ok := client.(SupplierProviderRemoteSessionManager)
	if !ok {
		return SupplierProviderUpstreamSessionSummary{}, ErrSupplierProviderUpstreamSessionUnsupported
	}
	return manager.ListUpstreamSessionsWithLogin(ctx, provider, password)
}

func (r *SupplierProviderRemoteRegistry) RevokeOtherUpstreamSessions(ctx context.Context, provider *SupplierProvider) (int, error) {
	client, err := r.client(provider)
	if err != nil {
		return 0, err
	}
	manager, ok := client.(SupplierProviderRemoteSessionManager)
	if !ok {
		return 0, ErrSupplierProviderUpstreamSessionUnsupported
	}
	return manager.RevokeOtherUpstreamSessions(ctx, provider)
}

// FetchAccountSecrets 按需从上游读取账号密钥明文，仅 sub2api 类上游支持。
func (r *SupplierProviderRemoteRegistry) FetchAccountSecrets(ctx context.Context, provider *SupplierProvider, password string) (map[string]string, error) {
	client, err := r.client(provider)
	if err != nil {
		return nil, err
	}
	secretClient, ok := client.(SupplierProviderRemoteAccountSecretClient)
	if !ok {
		return nil, ErrSupplierProviderAccountSecretsUnsupported
	}
	return secretClient.FetchAccountSecrets(ctx, provider, password)
}

func (r *SupplierProviderRemoteRegistry) LastEndpointResult(providerID int64, scope string) *SupplierProviderEndpointResult {
	if r == nil {
		return nil
	}
	if result := r.sub2api.LastEndpointResult(providerID, scope); result != nil {
		return result
	}
	return r.newapi.LastEndpointResult(providerID, scope)
}

func (r *SupplierProviderRemoteRegistry) client(provider *SupplierProvider) (SupplierProviderRemoteClient, error) {
	if r == nil || provider == nil {
		return nil, ErrSupplierProviderInvalid
	}
	switch normalizeSupplierProviderType(provider.ProviderType) {
	case SupplierProviderTypeNewAPI:
		return r.newapi, nil
	case SupplierProviderTypeSub2API:
		return r.sub2api, nil
	default:
		return nil, ErrSupplierProviderInvalid
	}
}

func normalizeSupplierProviderType(providerType string) string {
	switch strings.ToLower(strings.TrimSpace(providerType)) {
	case SupplierProviderTypeNewAPI:
		return SupplierProviderTypeNewAPI
	case SupplierProviderTypeSub2API:
		return SupplierProviderTypeSub2API
	default:
		return strings.ToLower(strings.TrimSpace(providerType))
	}
}

func supplierProviderGroupIsActive(rawStatus string) bool {
	switch strings.ToLower(strings.TrimSpace(rawStatus)) {
	case "", "active", "enabled", "enable", "valid", "available", "ok", "success", "true":
		return true
	case "inactive", "disabled", "disable", "invalid", "false", "deleted", "archived", "removed":
		return false
	default:
		return true
	}
}

// normalizeSupplierNewAPIKeyStatus 将 NewAPI 上游 token 的 int/string status 归一到本系统统一状态。
// 映射：1→active, 2→disabled, 3→expired, 4→quota_exhausted，其他→unknown。
func normalizeSupplierNewAPIKeyStatus(status any) string {
	if status == nil {
		return "unknown"
	}
	switch v := status.(type) {
	case float64:
		// JSON 数字默认解码为 float64
		return normalizeSupplierNewAPIKeyStatusInt(int(v))
	case int:
		return normalizeSupplierNewAPIKeyStatusInt(v)
	case int64:
		return normalizeSupplierNewAPIKeyStatusInt(int(v))
	case string:
		s := strings.ToLower(strings.TrimSpace(v))
		switch s {
		case "active", "1":
			return "active"
		case "disabled", "2":
			return "disabled"
		case "expired", "3":
			return "expired"
		case "quota_exhausted", "4":
			return "quota_exhausted"
		default:
			return "unknown"
		}
	default:
		return "unknown"
	}
}

func normalizeSupplierNewAPIKeyStatusInt(status int) string {
	switch status {
	case 1:
		return "active"
	case 2:
		return "disabled"
	case 3:
		return "expired"
	case 4:
		return "quota_exhausted"
	default:
		return "unknown"
	}
}

// normalizeSupplierSub2APIKeyStatus 将 Sub2API 上游 key 的字符串 status 归一到本系统统一状态。
// 重点：上游停用叫 inactive，本系统统一成 disabled。
func normalizeSupplierSub2APIKeyStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "inactive":
		return "disabled"
	case "active", "disabled", "expired", "quota_exhausted":
		return strings.ToLower(strings.TrimSpace(status))
	default:
		return "unknown"
	}
}

func (r *SupplierProviderRemoteRegistry) RefreshToken(ctx context.Context, provider *SupplierProvider) (SupplierProviderAuthToken, error) {
	client, err := r.client(provider)
	if err != nil {
		return SupplierProviderAuthToken{}, err
	}
	refresher, ok := client.(SupplierProviderRemoteTokenRefresher)
	if !ok {
		return SupplierProviderAuthToken{}, fmt.Errorf("supplier provider type %s does not support manual token refresh", provider.ProviderType)
	}
	return refresher.RefreshToken(ctx, provider)
}

func (r *SupplierProviderRemoteRegistry) Reauthenticate(ctx context.Context, provider *SupplierProvider, password string) (SupplierProviderAuthToken, error) {
	client, err := r.client(provider)
	if err != nil {
		return SupplierProviderAuthToken{}, err
	}
	reauthenticator, ok := client.(SupplierProviderRemoteReauthenticator)
	if !ok {
		return SupplierProviderAuthToken{}, fmt.Errorf("supplier provider type %s does not support manual reauthentication", provider.ProviderType)
	}
	return reauthenticator.Reauthenticate(ctx, provider, password)
}
