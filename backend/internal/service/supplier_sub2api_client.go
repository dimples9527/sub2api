package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/google/uuid"
)

const (
	defaultSupplierSub2APILoginPath    = "/api/v1/auth/login"
	defaultSupplierSub2APIRefreshPath  = "/api/v1/auth/refresh"
	DefaultSupplierSub2APIMonitorPath  = "/api/v1/channel-monitors?timezone=Asia%2FShanghai"
	defaultSupplierSub2APIRechargePath = "/api/v1/redeem/history?timezone=Asia%2FShanghai"
	legacySupplierSub2APIRechargePath  = "/v1/redeem/history?timezone=Asia%2FShanghai"
	// supplierSub2APIDefaultGroupCostURL 是分组花费的默认地址模板。
	//
	// 日期必须写成占位符：写死具体日期的话，第二天起就永远拉不到数据。
	// include_trend 与 include_model_stats 关掉，只取分组拆分，
	// 避免为了拿明细去跑一次不需要的重聚合查询。
	supplierSub2APIDefaultGroupCostURL = "/api/v1/usage/dashboard/snapshot-v2?start_date={start_date}&end_date={end_date}&granularity=day&include_trend=false&include_model_stats=false&include_group_stats=true&timezone=Asia%2FShanghai"
	// supplierSub2APIAccountCostPath 是 key 级当日用量接口，入参 {"api_key_ids":[...]}。
	supplierSub2APIAccountCostPath    = "/api/v1/usage/dashboard/api-keys-usage"
	defaultSupplierSub2APIHTTPTimeout = 30 * time.Second
	// supplierSub2APICostRequestTimeout 限制成本接口单次请求耗时。
	// 上游成本接口在部分时段会长时间挂起或返回 500，
	// 用独立较短时间内让同步流程尽快回落到本地余额差保底估算，避免整个请求被拖满 30s。
	supplierSub2APICostRequestTimeout             = 15 * time.Second
	supplierSub2APIMaxResponseBytes         int64 = 4 << 20
	supplierSub2APILoginLockTTL                   = 120 * time.Second
	supplierSub2APILoginLockWait                  = 130 * time.Second
	supplierSub2APILoginLockPoll                  = 100 * time.Millisecond
	supplierSub2APISessionRefreshThreshold        = 5 * time.Minute
	supplierSub2APILogResponseSummaryLimit        = 512
	supplierSub2APITestResponseSummaryLimit       = 8192
	supplierSub2APILogStringValueLimit            = 160
)

type SupplierProviderRemoteAccount struct {
	Key            string
	Name           string
	Status         string
	GroupKey       string
	GroupName      string
	RateMultiplier float64
	RawStatus      string
}

type SupplierProviderRemoteGroup struct {
	Key            string
	Name           string
	RateMultiplier float64
	RawStatus      string
	Platform       string
	Description    string
}

type SupplierProviderMonitorPoint struct {
	Status        string
	LatencyMS     int64
	PingLatencyMS int64
	CheckedAt     time.Time
}

type SupplierProviderMonitorItem struct {
	Key                  string
	Name                 string
	Provider             string
	GroupName            string
	PrimaryModel         string
	PrimaryStatus        string
	PrimaryLatencyMS     int64
	PrimaryPingLatencyMS int64
	// Availability7D 为 nil 表示上游没上报可用率，与真实 0% 区分。
	Availability7D *float64
	Timeline       []SupplierProviderMonitorPoint
}

type SupplierProviderRemoteClient interface {
	FetchAccounts(ctx context.Context, provider *SupplierProvider, password string) ([]SupplierProviderRemoteAccount, error)
	FetchGroups(ctx context.Context, provider *SupplierProvider, password string) ([]SupplierProviderRemoteGroup, error)
	FetchBalance(ctx context.Context, provider *SupplierProvider, password string) (float64, error)
	FetchCost(ctx context.Context, provider *SupplierProvider, password string, day time.Time) (float64, error)
}

// SupplierProviderRemoteAccountSecretClient 仅在「一键创建本地账号」时按需调用，
// 向上游账号列表实时读取 API Key 明文，返回 key（与 SupplierProviderAccount.UpstreamKey 同源）→ 密钥明文。
// 常规账号同步绝不使用该接口，密钥也不落 supplier_provider_accounts 中间表。
type SupplierProviderRemoteAccountSecretClient interface {
	FetchAccountSecrets(ctx context.Context, provider *SupplierProvider, password string) (map[string]string, error)
}

// SupplierProviderRemoteRechargeClient 提供指定统计日的上游充值金额。
type SupplierProviderRemoteRechargeClient interface {
	FetchRechargeAmount(ctx context.Context, provider *SupplierProvider, password string, day time.Time) (float64, error)
}

type SupplierProviderRemoteMonitorClient interface {
	FetchMonitorItems(ctx context.Context, provider *SupplierProvider, password string) ([]SupplierProviderMonitorItem, error)
}

type SupplierProviderRemoteTester interface {
	TestEndpoint(ctx context.Context, provider *SupplierProvider, password string, scope string) (SupplierProviderEndpointTestResult, error)
}

type SupplierProviderRemoteReauthenticator interface {
	Reauthenticate(ctx context.Context, provider *SupplierProvider, password string) (SupplierProviderAuthToken, error)
}

type SupplierProviderRemoteDiagnostics interface {
	LastEndpointResult(providerID int64, scope string) *SupplierProviderEndpointResult
}

type SupplierSub2APIClient struct {
	httpClient       *http.Client
	tokenCache       SupplierProviderTokenCache
	authAuditor      SupplierProviderAuthAuditor
	turnstileSolver  SupplierTurnstileSolver
	endpointResultMu sync.Mutex
	endpointResults  map[string]SupplierProviderEndpointResult
}

func (c *SupplierSub2APIClient) SetAuthAuditor(auditor SupplierProviderAuthAuditor) {
	c.authAuditor = auditor
}

type supplierSub2APILoginResult struct {
	token SupplierProviderAuthToken
	ttl   time.Duration
}

func NewSupplierSub2APIClient(httpClient *http.Client, tokenCache SupplierProviderTokenCache, turnstileSolver SupplierTurnstileSolver) *SupplierSub2APIClient {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultSupplierSub2APIHTTPTimeout}
	}
	if turnstileSolver == nil {
		turnstileSolver = noopSupplierTurnstileSolver{}
	}
	return &SupplierSub2APIClient{
		httpClient:      httpClient,
		tokenCache:      tokenCache,
		turnstileSolver: turnstileSolver,
		endpointResults: make(map[string]SupplierProviderEndpointResult),
	}
}

func (c *SupplierSub2APIClient) FetchAccounts(ctx context.Context, provider *SupplierProvider, password string) ([]SupplierProviderRemoteAccount, error) {
	var lastErr error
	for _, endpoint := range supplierSub2APIAccountEndpoints(provider.APIKeysURL) {
		raw, err := c.authenticatedGet(ctx, provider, password, endpoint, "accounts")
		if err == nil {
			accounts, parseErr := parseSupplierSub2APIAccounts(raw)
			c.annotateEndpointParse(provider.ID, "accounts", "accounts", raw, parseErr)
			return accounts, parseErr
		}
		lastErr = err
		if !supplierSub2APIStatusIs(err, http.StatusNotFound) {
			return nil, err
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("supplier sub2api accounts endpoint is not configured")
}

// FetchAccountSecrets 读取上游账号列表中返回的 API Key 明文，按上游账号标识建索引。
// 仅用于一键创建本地账号；绝不写入中间表、日志或同步结果响应。
func (c *SupplierSub2APIClient) FetchAccountSecrets(ctx context.Context, provider *SupplierProvider, password string) (map[string]string, error) {
	var lastErr error
	for _, endpoint := range supplierSub2APIAccountEndpoints(provider.APIKeysURL) {
		raw, err := c.authenticatedGet(ctx, provider, password, endpoint, "accounts")
		if err == nil {
			items, parseErr := supplierSub2APIItems(raw)
			if parseErr != nil {
				return nil, parseErr
			}
			secrets := make(map[string]string, len(items))
			for _, item := range items {
				key, secret := supplierSub2APIAccountSecretPair(item)
				if key != "" && secret != "" {
					secrets[key] = secret
				}
			}
			return secrets, nil
		}
		lastErr = err
		if !supplierSub2APIStatusIs(err, http.StatusNotFound) {
			return nil, err
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("supplier sub2api accounts endpoint is not configured")
}

func supplierSub2APIAccountSecretPair(item map[string]any) (string, string) {
	key := firstSupplierSub2APIString(jsonString(item["id"]), jsonString(item["key"]), jsonString(item["account_key"]), jsonString(item["api_key_id"]))
	name := strings.TrimSpace(jsonString(item["name"]))
	if key == "" && name != "" {
		key = normalizeSupplierSub2APIKeyFromName(name)
	}
	// 显式的密钥字段优先；sub2api 2.0 的 /api/v1/keys 列表把完整 API Key 放在 key 字段，
	// 只有它看起来确实是密钥明文（长度与字符集合理、非脱敏占位）时才采用，
	// 避免把部分上游用 key 字段承载的账号标识误当成密钥写进本地账号。
	secret := firstSupplierSub2APIString(
		jsonString(item["api_key"]),
		jsonString(item["api_key_value"]),
		jsonString(item["key_value"]),
		jsonString(item["secret_key"]),
		supplierSub2APIPlaintextKey(jsonString(item["key"]), key),
	)
	return strings.TrimSpace(key), strings.TrimSpace(secret)
}

// supplierSub2APIPlaintextKey 判断 item["key"] 是否为可用的 API Key 明文。
// 接受字母数字及 _ - 组成且长度不少于 16 位的值：既覆盖 sk- 前缀的默认 Key，
// 也覆盖自定义 Key；脱敏占位（含 *、… 等字符）与短标识（如 key-1）会被拒绝。
func supplierSub2APIPlaintextKey(raw string, accountKey string) string {
	value := strings.TrimSpace(raw)
	if len(value) < 16 {
		return ""
	}
	if accountKey != "" && strings.EqualFold(value, strings.TrimSpace(accountKey)) {
		return ""
	}
	for _, ch := range value {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_' || ch == '-' {
			continue
		}
		return ""
	}
	return value
}

func (c *SupplierSub2APIClient) FetchGroups(ctx context.Context, provider *SupplierProvider, password string) ([]SupplierProviderRemoteGroup, error) {
	groupsPath := strings.TrimSpace(provider.GroupsURL)
	if groupsPath == "" {
		groupsPath = strings.TrimSpace(provider.AvailableGroupsURL)
	}
	raw, err := c.authenticatedGet(ctx, provider, password, groupsPath, "groups")
	if err != nil {
		return nil, err
	}
	groups, parseErr := parseSupplierSub2APIGroups(raw)
	c.annotateEndpointParse(provider.ID, "groups", "groups", raw, parseErr)
	return groups, parseErr
}

func (c *SupplierSub2APIClient) FetchBalance(ctx context.Context, provider *SupplierProvider, password string) (float64, error) {
	raw, err := c.authenticatedGet(ctx, provider, password, provider.BalanceURL, "balance")
	if err != nil {
		return 0, err
	}
	balance, parseErr := parseSupplierSub2APINumberField(raw, "balance")
	c.annotateEndpointParse(provider.ID, "balance", "balance", raw, parseErr)
	return balance, parseErr
}

func (c *SupplierSub2APIClient) FetchCost(ctx context.Context, provider *SupplierProvider, password string, _ time.Time) (float64, error) {
	// 上游成本接口不稳定时不应长时间挂起：使用独立较短超时，超时后由服务层走余额差保底估算。
	requestCtx, cancel := context.WithTimeout(ctx, supplierSub2APICostRequestTimeout)
	defer cancel()
	raw, err := c.authenticatedGet(requestCtx, provider, password, provider.UsageCostURL, "cost")
	if err != nil {
		return 0, err
	}
	cost, parseErr := parseSupplierSub2APINumberField(raw, "today_actual_cost")
	c.annotateEndpointParse(provider.ID, "cost", "cost", raw, parseErr)
	return cost, parseErr
}

func (c *SupplierSub2APIClient) FetchGroupCosts(ctx context.Context, provider *SupplierProvider, password string, day time.Time) ([]SupplierProviderGroupCost, error) {
	// 与汇总成本接口共用同一套短超时：分组接口同样是重查询，
	// 挂起时由服务层保留历史值，不阻塞整个同步链路。
	requestCtx, cancel := context.WithTimeout(ctx, supplierSub2APICostRequestTimeout)
	defer cancel()
	path := supplierSub2APIGroupCostURL(provider.GroupCostURL, day)
	raw, err := c.authenticatedGet(requestCtx, provider, password, path, "group_cost")
	if err != nil {
		return nil, err
	}
	groups, parseErr := parseSupplierSub2APIGroupCosts(provider, raw)
	c.annotateEndpointParse(provider.ID, "group_cost", "groups", raw, parseErr)
	return groups, parseErr
}

// supplierSub2APIGroupCostURL 把统计日注入分组花费地址。
//
// 两种写法都支持：占位符替换（默认模板用），以及地址缺少日期参数时补齐
// （用户在供应商配置里只填了路径、没写日期的情况）。日期统一按 Asia/Shanghai
// 归一化，与供应商统计日和页面展示口径保持一致，避免跨零点错一天。
func supplierSub2APIGroupCostURL(path string, day time.Time) string {
	out := strings.TrimSpace(path)
	if out == "" {
		out = supplierSub2APIDefaultGroupCostURL
	}
	dateText := supplierGroupCostDateText(day)
	out = strings.ReplaceAll(out, "{start_date}", dateText)
	out = strings.ReplaceAll(out, "{end_date}", dateText)
	parsed, err := url.Parse(out)
	if err != nil {
		return out
	}
	query := parsed.Query()
	if query.Get("start_date") == "" {
		query.Set("start_date", dateText)
	}
	if query.Get("end_date") == "" {
		query.Set("end_date", dateText)
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func supplierGroupCostDateText(day time.Time) string {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("Asia/Shanghai", 8*60*60)
	}
	return day.In(loc).Format("2006-01-02")
}

// parseSupplierSub2APIGroupCosts 解析 snapshot-v2 的 data.groups。
//
// 分组为空必须返回 SupplierProviderGroupCostEmptyError 而不是空切片 + nil：
// 空结果既可能是「今天确实没有用量」，也可能是「账号可见范围变了」或
// 「上游改了返回结构」。调用方无法自行区分，只能保留历史值并标记 stale。
func parseSupplierSub2APIGroupCosts(provider *SupplierProvider, raw []byte) ([]SupplierProviderGroupCost, error) {
	var resp struct {
		Code    any    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Groups []struct {
				GroupID     any     `json:"group_id"`
				GroupName   string  `json:"group_name"`
				Requests    int64   `json:"requests"`
				TotalTokens int64   `json:"total_tokens"`
				Cost        float64 `json:"cost"`
				ActualCost  float64 `json:"actual_cost"`
			} `json:"groups"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode supplier sub2api group cost response: %w", err)
	}
	if !supplierSub2APICodeOK(resp.Code) {
		return nil, fmt.Errorf("supplier sub2api group cost failed: %s", firstSupplierSub2APIString(resp.Message, "unknown error"))
	}
	slug := ""
	if provider != nil {
		slug = provider.Code
	}
	if len(resp.Data.Groups) == 0 {
		return nil, SupplierProviderGroupCostEmptyError{ProviderSlug: slug}
	}
	out := make([]SupplierProviderGroupCost, 0, len(resp.Data.Groups))
	for _, item := range resp.Data.Groups {
		key := supplierSub2APIGroupKeyText(item.GroupID)
		if key == "" {
			continue
		}
		out = append(out, SupplierProviderGroupCost{
			ProviderSlug: slug,
			GroupKey:     key,
			GroupName:    strings.TrimSpace(item.GroupName),
			Cost:         item.Cost,
			ActualCost:   item.ActualCost,
			Requests:     item.Requests,
			TotalTokens:  item.TotalTokens,
		})
	}
	if len(out) == 0 {
		return nil, SupplierProviderGroupCostEmptyError{ProviderSlug: slug}
	}
	return out, nil
}

// supplierSub2APIGroupKeyText 把上游分组 ID 归一化成字符串键。
//
// 分组 ID 在不同版本的 sub2api 里可能是数字也可能是字符串：数字用 json 解出来是
// float64，直接 fmt.Sprint 会把大 ID 变成科学计数法，导致与本地 group_key 匹配不上。
func supplierSub2APIGroupKeyText(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(typed)
	case float64:
		if typed == float64(int64(typed)) {
			return strconv.FormatInt(int64(typed), 10)
		}
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case json.Number:
		return strings.TrimSpace(typed.String())
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}

// FetchAccountCosts 按上游 API Key ID 批量取当日实际扣费。
//
// 只用来给「供应商上游账号」页补 key 级成本。拿不到就返回错误，由调用方把成本留空：
// 绝不回落到「该 key 所属分组的花费」，一个分组挂多个 key 时那会把整组花费算到每个 key 头上。
func (c *SupplierSub2APIClient) FetchAccountCosts(ctx context.Context, provider *SupplierProvider, password string, apiKeyIDs []int64) (map[int64]float64, error) {
	if len(apiKeyIDs) == 0 {
		return map[int64]float64{}, nil
	}
	payload, err := json.Marshal(map[string]any{"api_key_ids": apiKeyIDs})
	if err != nil {
		return nil, fmt.Errorf("encode supplier sub2api account cost request: %w", err)
	}
	requestCtx, cancel := context.WithTimeout(ctx, supplierSub2APICostRequestTimeout)
	defer cancel()
	raw, err := c.postAccountCosts(requestCtx, provider, password, payload)
	if err != nil {
		return nil, err
	}
	costs, parseErr := parseSupplierSub2APIAccountCosts(raw)
	c.annotateEndpointParse(provider.ID, "account_cost", "stats", raw, parseErr)
	return costs, parseErr
}

// postAccountCosts 手写重试而不是复用 authenticatedRequest：
// authenticatedRequest 的两次尝试会复用同一个 io.Reader，第二次请求体已经读完变成空 body。
func (c *SupplierSub2APIClient) postAccountCosts(ctx context.Context, provider *SupplierProvider, password string, payload []byte) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		token, err := c.ensureToken(ctx, provider, password)
		if err != nil {
			return nil, err
		}
		raw, status, err := c.doJSON(ctx, http.MethodPost, provider, supplierSub2APIAccountCostPath, "account_cost", token, bytes.NewReader(payload))
		if err != nil {
			lastErr = fmt.Errorf("supplier sub2api account_cost request failed: %w", err)
		} else if status >= 200 && status < 300 {
			if envelopeErr := supplierSub2APIEnvelopeOK(raw); envelopeErr == nil {
				return raw, nil
			} else {
				lastErr = envelopeErr
			}
		} else {
			lastErr = supplierSub2APIHTTPError("account_cost", status, raw)
		}
		if attempt == 0 && supplierSub2APIAuthFailure(status, raw, lastErr) {
			if _, recoverErr := c.recoverTokenAfterAuthFailure(ctx, provider, password, token); recoverErr != nil {
				return nil, recoverErr
			}
			continue
		}
		if supplierSub2APIAuthFailure(status, raw, lastErr) {
			return nil, wrapSupplierProviderReauthRequired(fmt.Errorf("supplier sub2api account_cost failed after auth retry: %w", lastErr))
		}
		break
	}
	return nil, lastErr
}

// parseSupplierSub2APIAccountCosts 解析 api-keys-usage 的 data.stats。
//
// stats 是以 key ID 字符串为键的对象，值里同时带 api_key_id；
// 优先用值里的 id，缺失时回落键名，两者都按整数解析，避免字符串键对不上。
func parseSupplierSub2APIAccountCosts(raw []byte) (map[int64]float64, error) {
	var resp struct {
		Code    any    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Stats map[string]struct {
				APIKeyID        int64   `json:"api_key_id"`
				TodayActualCost float64 `json:"today_actual_cost"`
			} `json:"stats"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode supplier sub2api account cost response: %w", err)
	}
	if !supplierSub2APICodeOK(resp.Code) {
		return nil, fmt.Errorf("supplier sub2api account cost failed: %s", firstSupplierSub2APIString(resp.Message, "unknown error"))
	}
	out := make(map[int64]float64, len(resp.Data.Stats))
	for key, item := range resp.Data.Stats {
		id := item.APIKeyID
		if id <= 0 {
			parsed, err := strconv.ParseInt(strings.TrimSpace(key), 10, 64)
			if err != nil {
				continue
			}
			id = parsed
		}
		if id <= 0 {
			continue
		}
		out[id] = item.TodayActualCost
	}
	return out, nil
}

func (c *SupplierSub2APIClient) FetchRechargeAmount(ctx context.Context, provider *SupplierProvider, password string, day time.Time) (float64, error) {
	var lastErr error
	for _, path := range supplierSub2APIRechargeEndpoints(provider.RechargeURL) {
		raw, err := c.authenticatedGet(ctx, provider, password, path, "recharge")
		if err == nil {
			return parseSupplierSub2APIRechargeAmount(raw, day)
		}
		lastErr = err
		if !supplierSub2APIStatusIs(err, http.StatusNotFound) {
			return 0, err
		}
	}
	return 0, lastErr
}

func (c *SupplierSub2APIClient) FetchRechargeRecords(ctx context.Context, provider *SupplierProvider, password string, start, end time.Time) ([]SupplierProviderRechargeRecord, error) {
	var lastErr error
	for _, path := range supplierSub2APIRechargeEndpoints(provider.RechargeURL) {
		raw, err := c.authenticatedGet(ctx, provider, password, path, "recharge")
		if err == nil {
			return parseSupplierSub2APIRechargeRecordsInRange(raw, start, end)
		}
		lastErr = err
		if !supplierSub2APIStatusIs(err, http.StatusNotFound) {
			return nil, err
		}
	}
	return nil, lastErr
}

func (c *SupplierSub2APIClient) FetchMonitorItems(ctx context.Context, provider *SupplierProvider, password string) ([]SupplierProviderMonitorItem, error) {
	monitorPath := strings.TrimSpace(provider.MonitorURL)
	if monitorPath == "" {
		monitorPath = DefaultSupplierSub2APIMonitorPath
	}
	raw, err := c.authenticatedGet(ctx, provider, password, monitorPath, SupplierSyncScopeMonitor)
	if err != nil {
		return nil, err
	}
	items, parseErr := parseSupplierSub2APIMonitorItems(raw)
	c.annotateEndpointParse(provider.ID, SupplierSyncScopeMonitor, SupplierSyncScopeMonitor, raw, parseErr)
	return items, parseErr
}

func (c *SupplierSub2APIClient) TestEndpoint(ctx context.Context, provider *SupplierProvider, password string, scope string) (SupplierProviderEndpointTestResult, error) {
	scope = strings.TrimSpace(scope)
	result := SupplierProviderEndpointTestResult{
		ProviderID: provider.ID,
		Scope:      scope,
		Attempts:   []SupplierProviderEndpointTestAttempt{},
	}
	var endpoints []string
	switch scope {
	case SupplierSyncScopeAccounts:
		endpoints = supplierSub2APIAccountEndpoints(provider.APIKeysURL)
	case SupplierSyncScopeGroups:
		groupsPath := strings.TrimSpace(provider.GroupsURL)
		if groupsPath == "" {
			groupsPath = strings.TrimSpace(provider.AvailableGroupsURL)
		}
		endpoints = []string{groupsPath}
	case SupplierSyncScopeBalance:
		endpoints = []string{provider.BalanceURL}
	case SupplierSyncScopeCost:
		endpoints = []string{provider.UsageCostURL}
	case SupplierSyncScopeMonitor:
		monitorPath := strings.TrimSpace(provider.MonitorURL)
		if monitorPath == "" {
			monitorPath = DefaultSupplierSub2APIMonitorPath
		}
		endpoints = []string{monitorPath}
	default:
		return SupplierProviderEndpointTestResult{}, fmt.Errorf("unsupported supplier endpoint test scope: %s", scope)
	}
	for _, endpoint := range endpoints {
		startedAt := time.Now()
		raw, status, requestErr := c.authenticatedRequest(ctx, provider, password, http.MethodGet, endpoint, scope, nil)
		if requestErr != nil && IsSupplierProviderSessionFailure(requestErr) {
			return SupplierProviderEndpointTestResult{}, requestErr
		}
		attempt := SupplierProviderEndpointTestAttempt{
			Endpoint:        endpoint,
			HTTPStatus:      status,
			DurationMS:      time.Since(startedAt).Milliseconds(),
			ResponseBytes:   len(raw),
			ResponseSummary: supplierSub2APISafeResponseText(raw, supplierSub2APITestResponseSummaryLimit),
			Error:           supplierSub2APIErrorText(requestErr),
		}
		if requestErr == nil {
			attempt.ParsedData, attempt.ParseError = supplierSub2APIParsedDiagnostic(scope, raw)
		}
		result.Attempts = append(result.Attempts, attempt)
		result.Endpoint = attempt.Endpoint
		result.HTTPStatus = attempt.HTTPStatus
		result.DurationMS = attempt.DurationMS
		result.ResponseBytes = attempt.ResponseBytes
		result.ResponseSummary = attempt.ResponseSummary
		result.ParsedData = attempt.ParsedData
		result.ParseError = attempt.ParseError
		result.Error = attempt.Error
		if requestErr != nil || status < 200 || status >= 300 {
			if scope == SupplierSyncScopeAccounts && supplierSub2APIStatusCodeIs(status, http.StatusNotFound) {
				continue
			}
			break
		}
		break
	}
	return result, nil
}

func (c *SupplierSub2APIClient) authenticatedGet(ctx context.Context, provider *SupplierProvider, password, path, label string) ([]byte, error) {
	startedAt := time.Now()
	raw, status, err := c.authenticatedRequest(ctx, provider, password, http.MethodGet, path, label, nil)
	c.recordEndpointResult(provider.ID, label, SupplierProviderEndpointResult{
		Endpoint:        path,
		HTTPStatus:      status,
		DurationMS:      time.Since(startedAt).Milliseconds(),
		ResponseBytes:   len(raw),
		ResponseSummary: supplierSub2APISafeResponseText(raw, supplierSub2APITestResponseSummaryLimit),
		Error:           supplierSub2APIErrorText(err),
	})
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func (c *SupplierSub2APIClient) authenticatedRequest(ctx context.Context, provider *SupplierProvider, password, method, path, label string, body io.Reader) ([]byte, int, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		token, err := c.ensureToken(ctx, provider, password)
		if err != nil {
			return nil, 0, err
		}
		raw, status, err := c.doJSON(ctx, method, provider, path, label, token, body)
		if err != nil {
			c.logRequestDiagnosis(provider, label, attempt+1, status, raw, err, false)
			return raw, status, fmt.Errorf("supplier sub2api %s request failed: %w", label, err)
		}
		if status >= 200 && status < 300 && !supplierSub2APIBusinessAuthFailure(raw) {
			if envelopeErr := supplierSub2APIEnvelopeOK(raw); envelopeErr == nil {
				return raw, status, nil
			} else if attempt == 0 && supplierSub2APIAuthFailure(status, raw, envelopeErr) {
				c.logRequestDiagnosis(provider, label, attempt+1, status, raw, envelopeErr, true)
				lastErr = envelopeErr
				if _, recoverErr := c.recoverTokenAfterAuthFailure(ctx, provider, password, token); recoverErr != nil {
					return raw, status, recoverErr
				}
				continue
			} else {
				c.logRequestDiagnosis(provider, label, attempt+1, status, raw, envelopeErr, false)
				return raw, status, envelopeErr
			}
		}
		requestErr := supplierSub2APIHTTPError(label, status, raw)
		if attempt == 0 && supplierSub2APIAuthFailure(status, raw, requestErr) {
			c.logRequestDiagnosis(provider, label, attempt+1, status, raw, requestErr, true)
			lastErr = requestErr
			if _, recoverErr := c.recoverTokenAfterAuthFailure(ctx, provider, password, token); recoverErr != nil {
				return raw, status, recoverErr
			}
			continue
		}
		if supplierSub2APIAuthFailure(status, raw, requestErr) {
			c.logRequestDiagnosis(provider, label, attempt+1, status, raw, requestErr, true)
			return raw, status, wrapSupplierProviderReauthRequired(fmt.Errorf("supplier sub2api %s failed after auth retry: %w", label, requestErr))
		}
		c.logRequestDiagnosis(provider, label, attempt+1, status, raw, requestErr, false)
		return raw, status, requestErr
	}
	if supplierSub2APIAuthFailure(0, nil, lastErr) {
		return nil, 0, wrapSupplierProviderReauthRequired(fmt.Errorf("supplier sub2api %s failed after auth retry: %w", label, lastErr))
	}
	return nil, 0, fmt.Errorf("supplier sub2api %s failed after auth retry: %w", label, lastErr)
}

func (c *SupplierSub2APIClient) logRequestDiagnosis(provider *SupplierProvider, label string, attempt int, status int, raw []byte, err error, authFailure bool) {
	if provider == nil {
		return
	}
	logger.LegacyPrintf(
		"supplier_sub2api_client",
		"supplier request diagnosis provider_id=%d provider_code=%s label=%s attempt=%d http_status=%d auth_failure=%t response=%s err=%v",
		provider.ID,
		provider.Code,
		label,
		attempt,
		status,
		authFailure,
		supplierSub2APISafeResponseSummary(raw),
		err,
	)
}

func (c *SupplierSub2APIClient) LastEndpointResult(providerID int64, scope string) *SupplierProviderEndpointResult {
	c.endpointResultMu.Lock()
	defer c.endpointResultMu.Unlock()
	if c.endpointResults == nil {
		return nil
	}
	result, ok := c.endpointResults[supplierSub2APIEndpointResultKey(providerID, scope)]
	if !ok {
		return nil
	}
	return &result
}

func (c *SupplierSub2APIClient) recordEndpointResult(providerID int64, scope string, result SupplierProviderEndpointResult) {
	c.endpointResultMu.Lock()
	defer c.endpointResultMu.Unlock()
	if c.endpointResults == nil {
		c.endpointResults = make(map[string]SupplierProviderEndpointResult)
	}
	c.endpointResults[supplierSub2APIEndpointResultKey(providerID, scope)] = result
}

func (c *SupplierSub2APIClient) updateEndpointError(providerID int64, scope string, err error) {
	c.endpointResultMu.Lock()
	defer c.endpointResultMu.Unlock()
	key := supplierSub2APIEndpointResultKey(providerID, scope)
	result := c.endpointResults[key]
	result.Error = supplierSub2APIErrorText(err)
	c.endpointResults[key] = result
}

func (c *SupplierSub2APIClient) annotateEndpointParse(providerID int64, scope, parseScope string, raw []byte, parseErr error) {
	c.endpointResultMu.Lock()
	defer c.endpointResultMu.Unlock()
	key := supplierSub2APIEndpointResultKey(providerID, scope)
	result := c.endpointResults[key]
	result.ParsedSummary, result.ParseError = supplierSub2APIParsedSummary(parseScope, raw, parseErr)
	c.endpointResults[key] = result
}

func supplierSub2APIEndpointResultKey(providerID int64, scope string) string {
	return fmt.Sprintf("%d:%s", providerID, strings.TrimSpace(scope))
}

func (c *SupplierSub2APIClient) ensureToken(ctx context.Context, provider *SupplierProvider, password string) (result SupplierProviderAuthToken, err error) {
	SupplierSyncProgress(ctx, SupplierSyncProgressStageSession, "正在检查上游登录会话", nil)
	defer func() {
		if err != nil {
			err = wrapSupplierProviderSessionFailure(err)
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStageSession, err)
			return
		}
		SupplierSyncProgressOK(ctx, SupplierSyncProgressStageSession, "上游登录会话已准备")
	}()
	if c.tokenCache == nil {
		c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{
			EventType: SupplierProviderAuthEventCacheError,
			Error:     errors.New("supplier provider token cache is unavailable"),
		})
		return SupplierProviderAuthToken{}, wrapSupplierProviderReauthRequired(errors.New("本地登录会话缓存不可用，请检查缓存配置后手动重新登录"))
	}
	if token, found, getErr := c.tokenCache.Get(ctx, provider.ID); getErr != nil {
		return SupplierProviderAuthToken{}, c.cacheFailure(ctx, provider, "get", getErr)
	} else if found && supplierSub2APITokenUsable(token) {
		token = normalizeSupplierSub2APIToken(token)
		c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{EventType: SupplierProviderAuthEventCacheHit, Token: &token})
		if !supplierSub2APITokenNeedsRefresh(token, time.Now()) {
			return token, nil
		}
		return c.acquireTokenLockMode(ctx, provider, password, false, token)
	}
	c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{EventType: SupplierProviderAuthEventCacheMiss})
	// 缓存中没有会话时不再自动用密码登录，避免消耗上游登录会话签发额度。
	return SupplierProviderAuthToken{}, wrapSupplierProviderReauthRequired(errors.New("本地没有可用的登录会话，请点击「重新登录」"))
}

// refreshTokenForSync 仅使用已缓存的 Refresh Token 续期，不会回退到密码登录。
func (c *SupplierSub2APIClient) refreshTokenForSync(ctx context.Context, provider *SupplierProvider, previous SupplierProviderAuthToken) (supplierSub2APILoginResult, error) {
	result, err := c.refreshWithAudit(ctx, provider, previous)
	if err != nil {
		return supplierSub2APILoginResult{}, supplierProviderRefreshFailure(err)
	}
	return result, nil
}

func (c *SupplierSub2APIClient) recoverTokenAfterAuthFailure(ctx context.Context, provider *SupplierProvider, password string, failedToken SupplierProviderAuthToken) (SupplierProviderAuthToken, error) {
	if c.tokenCache == nil {
		refreshed, err := c.refreshTokenForSync(ctx, provider, failedToken)
		if err != nil {
			return SupplierProviderAuthToken{}, err
		}
		return refreshed.token, nil
	}
	return c.acquireTokenLockMode(ctx, provider, password, true, failedToken)
}

func (c *SupplierSub2APIClient) acquireTokenLockMode(ctx context.Context, provider *SupplierProvider, password string, forceRefresh bool, fallbackToken SupplierProviderAuthToken) (SupplierProviderAuthToken, error) {
	owner := uuid.NewString()
	acquired, err := c.tokenCache.TryAcquireLoginLock(ctx, provider.ID, owner, supplierSub2APILoginLockTTL)
	if err != nil {
		return SupplierProviderAuthToken{}, c.cacheFailure(ctx, provider, "acquire login lock", err)
	}
	if acquired {
		return c.refreshAndCacheToken(ctx, provider, owner, forceRefresh, fallbackToken)
	}

	waitCtx, cancel := context.WithTimeout(ctx, supplierSub2APILoginLockWait)
	defer cancel()
	ticker := time.NewTicker(supplierSub2APILoginLockPoll)
	defer ticker.Stop()
	for {
		select {
		case <-waitCtx.Done():
			return SupplierProviderAuthToken{}, waitCtx.Err()
		case <-ticker.C:
			if token, found, getErr := c.tokenCache.Get(waitCtx, provider.ID); getErr != nil {
				return SupplierProviderAuthToken{}, c.cacheFailure(ctx, provider, "poll token", getErr)
			} else if found && supplierSub2APITokenUsable(token) {
				token = normalizeSupplierSub2APIToken(token)
				canReuse := !supplierSub2APITokenNeedsRefresh(token, time.Now())
				if forceRefresh {
					canReuse = !supplierSub2APITokenAuthEqual(token, fallbackToken) && canReuse
				}
				if canReuse {
					c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{EventType: SupplierProviderAuthEventCacheHit, Token: &token})
					return token, nil
				}
			}
			acquired, err := c.tokenCache.TryAcquireLoginLock(waitCtx, provider.ID, owner, supplierSub2APILoginLockTTL)
			if err != nil {
				return SupplierProviderAuthToken{}, c.cacheFailure(ctx, provider, "retry login lock", err)
			}
			if acquired {
				return c.refreshAndCacheToken(ctx, provider, owner, forceRefresh, fallbackToken)
			}
		}
	}
}

// refreshAndCacheToken 只使用 Refresh Token 续期并写回缓存，不再回退到密码登录；
// 续期失败时保留缓存中的凭据，仅在明确凭据失效时标记需要人工重新登录。
func (c *SupplierSub2APIClient) refreshAndCacheToken(ctx context.Context, provider *SupplierProvider, owner string, forceRefresh bool, fallbackToken SupplierProviderAuthToken) (SupplierProviderAuthToken, error) {
	defer func() {
		if err := c.tokenCache.ReleaseLoginLock(context.Background(), provider.ID, owner); err != nil {
			c.logCacheError(provider, "release login lock", err)
		}
	}()

	var candidate SupplierProviderAuthToken
	foundCandidate := false
	if token, found, getErr := c.tokenCache.Get(ctx, provider.ID); getErr != nil {
		return SupplierProviderAuthToken{}, c.cacheFailure(ctx, provider, "recheck token", getErr)
	} else if found && supplierSub2APITokenUsable(token) {
		token = normalizeSupplierSub2APIToken(token)
		candidate = token
		foundCandidate = true
		canReuse := !supplierSub2APITokenNeedsRefresh(token, time.Now())
		if forceRefresh {
			canReuse = !supplierSub2APITokenAuthEqual(token, fallbackToken) && canReuse
		}
		if canReuse {
			c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{EventType: SupplierProviderAuthEventCacheHit, Token: &token})
			return token, nil
		}
	}
	if !foundCandidate && forceRefresh && supplierSub2APITokenUsable(fallbackToken) {
		candidate = normalizeSupplierSub2APIToken(fallbackToken)
		foundCandidate = true
	}
	if foundCandidate {
		shouldRefresh := supplierSub2APITokenNeedsRefresh(candidate, time.Now())
		if forceRefresh && supplierSub2APITokenAuthEqual(candidate, fallbackToken) {
			shouldRefresh = true
		}
		if strings.TrimSpace(candidate.RefreshToken) == "" {
			return SupplierProviderAuthToken{}, wrapSupplierProviderReauthRequired(errors.New("上游登录会话已失效，且没有可用的 Refresh Token"))
		}
		if shouldRefresh {
			refreshed, refreshErr := c.refreshTokenForSync(ctx, provider, candidate)
			if refreshErr != nil {
				logger.LegacyPrintf("supplier_sub2api_client", "supplier sub2api refresh failed provider_id=%d provider_code=%s err=%v", provider.ID, provider.Code, refreshErr)
				return SupplierProviderAuthToken{}, refreshErr
			}
			if err := c.tokenCache.Set(ctx, provider.ID, refreshed.token, refreshed.ttl); err != nil {
				return SupplierProviderAuthToken{}, c.cacheFailure(ctx, provider, "set refreshed token", err)
			}
			return refreshed.token, nil
		}
		return candidate, nil
	}
	return SupplierProviderAuthToken{}, wrapSupplierProviderReauthRequired(errors.New("本地没有可用的登录会话，请点击「重新登录」"))
}

// RefreshToken 手动刷新上游 Token：只使用缓存里的 Refresh Token 续期，不触发密码登录。
func (c *SupplierSub2APIClient) RefreshToken(ctx context.Context, provider *SupplierProvider) (SupplierProviderAuthToken, error) {
	if c == nil || c.tokenCache == nil {
		return SupplierProviderAuthToken{}, errors.New("supplier provider token cache is unavailable")
	}
	if provider == nil || provider.ID <= 0 {
		return SupplierProviderAuthToken{}, ErrSupplierProviderInvalid
	}
	token, found, err := c.tokenCache.Get(ctx, provider.ID)
	if err != nil {
		return SupplierProviderAuthToken{}, fmt.Errorf("get supplier provider token: %w", err)
	}
	if !found || !supplierSub2APITokenUsable(token) {
		return SupplierProviderAuthToken{}, wrapSupplierProviderReauthRequired(errors.New("本地没有可用的登录会话，请点击「重新登录」"))
	}
	token = normalizeSupplierSub2APIToken(token)
	if strings.TrimSpace(token.RefreshToken) == "" {
		return SupplierProviderAuthToken{}, wrapSupplierProviderReauthRequired(errors.New("本地没有可用的 Refresh Token，请点击「重新登录」"))
	}
	owner := uuid.NewString()
	acquired, err := c.tokenCache.TryAcquireLoginLock(ctx, provider.ID, owner, supplierSub2APILoginLockTTL)
	if err != nil {
		return SupplierProviderAuthToken{}, fmt.Errorf("acquire supplier provider login lock: %w", err)
	}
	if !acquired {
		return SupplierProviderAuthToken{}, errors.New("supplier provider token refresh is already running")
	}
	defer func() {
		if releaseErr := c.tokenCache.ReleaseLoginLock(context.Background(), provider.ID, owner); releaseErr != nil {
			logger.LegacyPrintf("supplier_sub2api_client", "release manual refresh lock failed provider_id=%d err=%v", provider.ID, releaseErr)
		}
	}()
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceManual)
	SupplierSyncProgress(ctx, SupplierSyncProgressStagePrepare, "正在读取缓存凭据并获取操作锁", nil)
	SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePrepare, "缓存凭据校验通过，已获取操作锁")
	SupplierSyncProgress(ctx, SupplierSyncProgressStageSession, "正在用 Refresh Token 续期上游会话", nil)
	refreshed, err := c.refreshTokenForSync(ctx, provider, token)
	if err != nil {
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStageSession, err)
		return SupplierProviderAuthToken{}, err
	}
	SupplierSyncProgressOK(ctx, SupplierSyncProgressStageSession, "上游 Token 续期成功")
	SupplierSyncProgress(ctx, SupplierSyncProgressStagePersist, "正在写入新的 Token 缓存", nil)
	if err := c.tokenCache.Set(ctx, provider.ID, refreshed.token, refreshed.ttl); err != nil {
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
		return SupplierProviderAuthToken{}, fmt.Errorf("store supplier provider token: %w", err)
	}
	SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePersist, "新的 Token 已写入缓存")
	return refreshed.token, nil
}

// Reauthenticate 手动强制重新登录：用已保存密码获取新凭据并覆盖缓存，失败时保留原有缓存的凭据。
func (c *SupplierSub2APIClient) Reauthenticate(ctx context.Context, provider *SupplierProvider, password string) (SupplierProviderAuthToken, error) {
	if c == nil || c.tokenCache == nil {
		return SupplierProviderAuthToken{}, errors.New("supplier provider token cache is unavailable")
	}
	if provider == nil || provider.ID <= 0 {
		return SupplierProviderAuthToken{}, ErrSupplierProviderInvalid
	}
	owner := uuid.NewString()
	acquired, err := c.tokenCache.TryAcquireLoginLock(ctx, provider.ID, owner, supplierSub2APILoginLockTTL)
	if err != nil {
		return SupplierProviderAuthToken{}, fmt.Errorf("acquire supplier provider login lock: %w", err)
	}
	if !acquired {
		return SupplierProviderAuthToken{}, errors.New("supplier provider login is already running")
	}
	defer func() {
		if releaseErr := c.tokenCache.ReleaseLoginLock(context.Background(), provider.ID, owner); releaseErr != nil {
			logger.LegacyPrintf("supplier_sub2api_client", "release manual login lock failed provider_id=%d err=%v", provider.ID, releaseErr)
		}
	}()
	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceManual)
	SupplierSyncProgress(ctx, SupplierSyncProgressStagePrepare, "正在校验供应商并获取登录锁", nil)
	SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePrepare, "供应商校验通过，已获取登录锁")
	SupplierSyncProgress(ctx, SupplierSyncProgressStageSession, "正在使用账号密码重新登录上游", nil)
	loginResult, err := c.loginWithAudit(ctx, provider, password)
	if err != nil {
		return SupplierProviderAuthToken{}, err
	}
	SupplierSyncProgress(ctx, SupplierSyncProgressStagePersist, "正在写入新的登录凭据", nil)
	if err := c.tokenCache.Set(ctx, provider.ID, loginResult.token, loginResult.ttl); err != nil {
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
		return SupplierProviderAuthToken{}, fmt.Errorf("store supplier provider token: %w", err)
	}
	SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePersist, "新的登录凭据已写入缓存")
	return loginResult.token, nil
}

func (c *SupplierSub2APIClient) loginWithAudit(ctx context.Context, provider *SupplierProvider, password string) (supplierSub2APILoginResult, error) {
	SupplierSyncProgress(ctx, SupplierSyncProgressStageLogin, "正在登录上游", nil)
	startedAt := time.Now()
	result, err := c.login(ctx, provider, password)
	if err != nil {
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStageLogin, err)
	} else {
		SupplierSyncProgressOK(ctx, SupplierSyncProgressStageLogin, "上游登录成功")
	}
	event := SupplierProviderAuthEventInput{
		EventType:  SupplierProviderAuthEventLoginSuccess,
		StartedAt:  startedAt,
		FinishedAt: time.Now(),
		HTTPStatus: supplierProviderAuthHTTPStatus(err),
		Error:      err,
	}
	if err != nil {
		event.EventType = SupplierProviderAuthEventLoginFailed
	} else {
		event.Token = &result.token
	}
	c.recordAuthEvent(ctx, provider, event)
	return result, err
}

func (c *SupplierSub2APIClient) cacheFailure(ctx context.Context, provider *SupplierProvider, action string, err error) error {
	c.logCacheError(provider, action, err)
	wrapped := fmt.Errorf("supplier provider token cache %s failed: %w", action, err)
	c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{EventType: SupplierProviderAuthEventCacheError, Error: wrapped})
	return wrapped
}

func (c *SupplierSub2APIClient) recordAuthEvent(ctx context.Context, provider *SupplierProvider, event SupplierProviderAuthEventInput) {
	if c == nil || c.authAuditor == nil || provider == nil {
		return
	}
	if event.Token != nil {
		token := supplierProviderAuthAuditToken(*event.Token)
		event.Token = &token
	}
	if event.Error != nil {
		event.Error = supplierProviderAuthAuditError(event.Error)
	}
	event.ProviderID = provider.ID
	if event.Source == "" {
		event.Source = supplierProviderAuthSourceFromContext(ctx)
	}
	// 使用独立超时上下文，避免父请求取消后审计写入被静默丢弃。
	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if err := c.authAuditor.Record(auditCtx, event); err != nil {
		logger.LegacyPrintf("supplier_sub2api_client", "record supplier provider auth event failed provider_id=%d provider_code=%s err=%v", provider.ID, provider.Code, err)
	}
}

func (c *SupplierSub2APIClient) login(ctx context.Context, provider *SupplierProvider, password string) (supplierSub2APILoginResult, error) {
	loginPath := strings.TrimSpace(provider.LoginURL)
	if loginPath == "" {
		loginPath = defaultSupplierSub2APILoginPath
	}
	payload := map[string]string{
		"email":    strings.TrimSpace(provider.Email),
		"password": password,
	}
	if c.turnstileSolver != nil {
		token, err := c.turnstileSolver.PrepareToken(ctx, provider, strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/"), func(fetchCtx context.Context) (string, error) {
			return fetchSupplierSub2APITurnstileSiteKey(fetchCtx, c.httpClient, provider)
		})
		if err != nil {
			return supplierSub2APILoginResult{}, wrapSupplierProviderAuthFailure(err)
		}
		if token != "" {
			payload["turnstile_token"] = token
		}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return supplierSub2APILoginResult{}, fmt.Errorf("marshal supplier sub2api login: %w", err)
	}
	raw, status, err := c.doJSON(ctx, http.MethodPost, provider, loginPath, "login", SupplierProviderAuthToken{}, bytes.NewReader(body))
	if err != nil {
		return supplierSub2APILoginResult{}, fmt.Errorf("supplier sub2api login request failed: %w", err)
	}
	if status < 200 || status >= 300 {
		loginErr := supplierSub2APIHTTPError("login", status, raw)
		if supplierSub2APILoginAuthFailure(status, raw, loginErr) {
			return supplierSub2APILoginResult{}, wrapSupplierProviderAuthFailure(loginErr)
		}
		return supplierSub2APILoginResult{}, loginErr
	}
	token, expiresIn, err := parseSupplierSub2APILogin(raw)
	if err != nil {
		if supplierSub2APILoginAuthFailure(status, raw, err) {
			return supplierSub2APILoginResult{}, wrapSupplierProviderAuthFailure(err)
		}
		return supplierSub2APILoginResult{}, err
	}
	if expiresIn > 0 {
		token.ExpiresAt = time.Now().Add(expiresIn)
	}
	return supplierSub2APILoginResult{token: normalizeSupplierSub2APIToken(token), ttl: 0}, nil
}

func (c *SupplierSub2APIClient) refreshWithAudit(ctx context.Context, provider *SupplierProvider, previous SupplierProviderAuthToken) (supplierSub2APILoginResult, error) {
	startedAt := time.Now()
	result, status, err := c.refresh(ctx, provider, previous)
	var httpStatus *int
	if status > 0 {
		statusForAudit := status
		httpStatus = &statusForAudit
	}
	event := SupplierProviderAuthEventInput{
		EventType:  SupplierProviderAuthEventRefreshSuccess,
		StartedAt:  startedAt,
		FinishedAt: time.Now(),
		HTTPStatus: httpStatus,
		Error:      err,
	}
	if err != nil {
		event.EventType = SupplierProviderAuthEventRefreshFailed
		if supplierSub2APITokenUsable(previous) {
			token := previous
			event.Token = &token
		}
	} else {
		token := result.token
		event.Token = &token
	}
	c.recordAuthEvent(ctx, provider, event)
	return result, err
}

func (c *SupplierSub2APIClient) refresh(ctx context.Context, provider *SupplierProvider, previous SupplierProviderAuthToken) (supplierSub2APILoginResult, int, error) {
	refreshToken := strings.TrimSpace(previous.RefreshToken)
	if refreshToken == "" {
		return supplierSub2APILoginResult{}, 0, fmt.Errorf("supplier sub2api refresh failed: missing refresh token")
	}
	body, err := json.Marshal(map[string]string{"refresh_token": refreshToken})
	if err != nil {
		return supplierSub2APILoginResult{}, 0, fmt.Errorf("marshal supplier sub2api refresh: %w", err)
	}
	raw, status, err := c.doJSON(ctx, http.MethodPost, provider, defaultSupplierSub2APIRefreshPath, "refresh", SupplierProviderAuthToken{}, bytes.NewReader(body))
	if err != nil {
		return supplierSub2APILoginResult{}, status, fmt.Errorf("supplier sub2api refresh request failed: %w", err)
	}
	if status < 200 || status >= 300 {
		return supplierSub2APILoginResult{}, status, supplierSub2APIHTTPError("refresh", status, raw)
	}
	token, expiresIn, err := parseSupplierSub2APILogin(raw)
	if err != nil {
		summary := supplierSub2APISafeResponseSummary(raw)
		if summary == "" {
			return supplierSub2APILoginResult{}, status, errors.New("supplier sub2api refresh response is invalid")
		}
		return supplierSub2APILoginResult{}, status, fmt.Errorf("supplier sub2api refresh response is invalid: %s", summary)
	}
	token.RefreshToken = firstSupplierSub2APIString(token.RefreshToken, refreshToken)
	if expiresIn > 0 {
		token.ExpiresAt = time.Now().Add(expiresIn)
	}
	return supplierSub2APILoginResult{token: normalizeSupplierSub2APIToken(token), ttl: 0}, status, nil
}

func (c *SupplierSub2APIClient) doJSON(ctx context.Context, method string, provider *SupplierProvider, path string, label string, token SupplierProviderAuthToken, body io.Reader) ([]byte, int, error) {
	target, err := supplierSub2APIURL(provider.BaseURL, path)
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	token = normalizeSupplierSub2APIToken(token)
	if token.AccessToken != "" {
		req.Header.Set("Authorization", token.TokenType+" "+token.AccessToken)
	}

	httpClient := *c.httpClient
	originHost := target.Host
	httpClient.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) > 0 && !strings.EqualFold(next.URL.Host, originHost) {
			return fmt.Errorf("supplier sub2api redirect to different host rejected")
		}
		return nil
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	raw, err := readSupplierSub2APIResponse(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	_ = label
	return raw, resp.StatusCode, nil
}

func readSupplierSub2APIResponse(reader io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(reader, supplierSub2APIMaxResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > supplierSub2APIMaxResponseBytes {
		return nil, fmt.Errorf("supplier sub2api response exceeds 4 MiB")
	}
	return raw, nil
}

func supplierSub2APIURL(baseURL, endpoint string) (*url.URL, error) {
	base, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return nil, fmt.Errorf("parse supplier sub2api base url: %w", err)
	}
	if base.Scheme != "http" && base.Scheme != "https" {
		return nil, fmt.Errorf("supplier sub2api URL scheme must be http or https")
	}
	if base.Host == "" {
		return nil, fmt.Errorf("supplier sub2api base url missing host")
	}
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		endpoint = "/"
	}
	rel, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("parse supplier sub2api endpoint: %w", err)
	}
	if rel.IsAbs() {
		if rel.Scheme != "http" && rel.Scheme != "https" {
			return nil, fmt.Errorf("supplier sub2api URL scheme must be http or https")
		}
		return rel, nil
	}
	if strings.HasPrefix(endpoint, "/") {
		return base.ResolveReference(rel), nil
	}
	basePath := base.EscapedPath()
	if basePath == "" || !strings.HasSuffix(basePath, "/") {
		base.Path = strings.TrimSuffix(base.Path, "/") + "/"
	}
	return base.ResolveReference(rel), nil
}

func parseSupplierSub2APILogin(raw []byte) (SupplierProviderAuthToken, time.Duration, error) {
	var resp struct {
		Code         any    `json:"code"`
		Message      string `json:"message"`
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		Token        string `json:"token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    any    `json:"expires_in"`
		Data         struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
			Token        string `json:"token"`
			TokenType    string `json:"token_type"`
			ExpiresIn    any    `json:"expires_in"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return SupplierProviderAuthToken{}, 0, fmt.Errorf("decode supplier sub2api login response: %w", err)
	}
	if !supplierSub2APICodeOK(resp.Code) {
		return SupplierProviderAuthToken{}, 0, fmt.Errorf("supplier sub2api login failed: %s", firstSupplierSub2APIString(resp.Message, "unknown error"))
	}
	token := firstSupplierSub2APIString(resp.Data.AccessToken, resp.Data.Token, resp.AccessToken, resp.Token)
	if token == "" {
		return SupplierProviderAuthToken{}, 0, fmt.Errorf("supplier sub2api login failed: missing token")
	}
	expiresIn := supplierSub2APIDurationSeconds(resp.Data.ExpiresIn)
	if expiresIn <= 0 {
		expiresIn = supplierSub2APIDurationSeconds(resp.ExpiresIn)
	}
	return SupplierProviderAuthToken{
		AccessToken:  token,
		RefreshToken: firstSupplierSub2APIString(resp.Data.RefreshToken, resp.RefreshToken),
		TokenType:    firstSupplierSub2APIString(resp.Data.TokenType, resp.TokenType, "Bearer"),
	}, expiresIn, nil
}

func parseSupplierSub2APIAccounts(raw []byte) ([]SupplierProviderRemoteAccount, error) {
	items, err := supplierSub2APIItems(raw)
	if err != nil {
		return nil, err
	}
	out := make([]SupplierProviderRemoteAccount, 0, len(items))
	for _, item := range items {
		key := firstSupplierSub2APIString(jsonString(item["id"]), jsonString(item["key"]), jsonString(item["account_key"]), jsonString(item["api_key_id"]))
		name := strings.TrimSpace(jsonString(item["name"]))
		if key == "" && name != "" {
			key = normalizeSupplierSub2APIKeyFromName(name)
		}
		if key == "" && name == "" {
			continue
		}
		groupKey := firstSupplierSub2APIString(jsonString(item["group_key"]), jsonString(item["group_id"]))
		groupName := jsonString(item["group_name"])
		rate := jsonFloat(item["rate_multiplier"])
		if group, ok := item["group"].(map[string]any); ok {
			groupKey = firstSupplierSub2APIString(groupKey, jsonString(group["id"]), jsonString(group["key"]))
			groupName = firstSupplierSub2APIString(groupName, jsonString(group["name"]))
			if groupRate := jsonFloat(group["rate_multiplier"]); groupRate != 0 {
				rate = groupRate
			}
		}
		rawStatus := strings.TrimSpace(jsonString(item["status"]))
		status := normalizeSupplierSub2APIKeyStatus(rawStatus)
		out = append(out, SupplierProviderRemoteAccount{
			Key:            strings.TrimSpace(key),
			Name:           name,
			Status:         status,
			GroupKey:       strings.TrimSpace(groupKey),
			GroupName:      strings.TrimSpace(groupName),
			RateMultiplier: rate,
			RawStatus:      rawStatus,
		})
	}
	return out, nil
}

func parseSupplierSub2APIGroups(raw []byte) ([]SupplierProviderRemoteGroup, error) {
	items, err := supplierSub2APIItems(raw)
	if err != nil {
		return nil, err
	}
	out := make([]SupplierProviderRemoteGroup, 0, len(items))
	for _, item := range items {
		key := firstSupplierSub2APIString(jsonString(item["id"]), jsonString(item["key"]), jsonString(item["group_key"]))
		name := strings.TrimSpace(jsonString(item["name"]))
		if key == "" && name == "" {
			continue
		}
		status := jsonString(item["status"])
		if !supplierProviderGroupIsActive(status) {
			continue
		}
		out = append(out, SupplierProviderRemoteGroup{
			Key:            strings.TrimSpace(key),
			Name:           name,
			RateMultiplier: jsonFloat(item["rate_multiplier"]),
			RawStatus:      strings.TrimSpace(status),
			Platform:       strings.TrimSpace(jsonString(item["platform"])),
		})
	}
	return out, nil
}

func parseSupplierSub2APIMonitorItems(raw []byte) ([]SupplierProviderMonitorItem, error) {
	items, err := supplierSub2APIItems(raw)
	if err != nil {
		return nil, err
	}
	out := make([]SupplierProviderMonitorItem, 0, len(items))
	for _, item := range items {
		key := firstSupplierSub2APIString(jsonString(item["id"]), jsonString(item["key"]))
		name := strings.TrimSpace(jsonString(item["name"]))
		if key == "" && name != "" {
			key = normalizeSupplierSub2APIKeyFromName(name)
		}
		if key == "" && name == "" {
			continue
		}
		monitor := SupplierProviderMonitorItem{
			Key:                  strings.TrimSpace(key),
			Name:                 name,
			Provider:             strings.TrimSpace(jsonString(item["provider"])),
			GroupName:            strings.TrimSpace(jsonString(item["group_name"])),
			PrimaryModel:         strings.TrimSpace(jsonString(item["primary_model"])),
			PrimaryStatus:        strings.TrimSpace(jsonString(item["primary_status"])),
			PrimaryLatencyMS:     jsonInt64(item["primary_latency_ms"]),
			PrimaryPingLatencyMS: jsonInt64(item["primary_ping_latency_ms"]),
			Availability7D:       jsonFloatPtr(item["availability_7d"]),
		}
		if timeline, ok := item["timeline"].([]any); ok {
			monitor.Timeline = make([]SupplierProviderMonitorPoint, 0, len(timeline))
			for _, rawPoint := range timeline {
				pointMap, ok := rawPoint.(map[string]any)
				if !ok {
					continue
				}
				checkedAt, _ := time.Parse(time.RFC3339, strings.TrimSpace(jsonString(pointMap["checked_at"])))
				monitor.Timeline = append(monitor.Timeline, SupplierProviderMonitorPoint{
					Status:        strings.TrimSpace(jsonString(pointMap["status"])),
					LatencyMS:     jsonInt64(pointMap["latency_ms"]),
					PingLatencyMS: jsonInt64(pointMap["ping_latency_ms"]),
					CheckedAt:     checkedAt,
				})
			}
		}
		out = append(out, monitor)
	}
	return out, nil
}

func parseSupplierSub2APINumberField(raw []byte, field string) (float64, error) {
	var resp struct {
		Code    any            `json:"code"`
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return 0, fmt.Errorf("decode supplier sub2api %s response: %w", field, err)
	}
	if !supplierSub2APICodeOK(resp.Code) {
		return 0, fmt.Errorf("supplier sub2api request failed: %s", firstSupplierSub2APIString(resp.Message, "unknown error"))
	}
	if resp.Data == nil {
		return 0, fmt.Errorf("supplier sub2api response missing data.%s", field)
	}
	return jsonFloat(resp.Data[field]), nil
}

func parseSupplierSub2APIRechargeAmount(raw []byte, day time.Time) (float64, error) {
	items, err := supplierSub2APIItems(raw)
	if err != nil {
		return 0, fmt.Errorf("decode supplier sub2api recharge response: %w", err)
	}
	var amount float64
	for _, item := range items {
		if !strings.EqualFold(strings.TrimSpace(jsonString(item["status"])), "used") {
			continue
		}
		rechargeType := strings.ToLower(strings.TrimSpace(jsonString(item["type"])))
		if rechargeType != "balance" && rechargeType != "admin_balance" {
			continue
		}
		usedAt, parseErr := time.Parse(time.RFC3339Nano, strings.TrimSpace(jsonString(item["used_at"])))
		if parseErr != nil || !sameSupplierCostStatDay(usedAt, day) {
			continue
		}
		value := jsonFloat(item["value"])
		if value > 0 {
			amount += value
		}
	}
	return amount, nil
}

func parseSupplierSub2APIRechargeRecords(raw []byte, day time.Time) ([]SupplierProviderRechargeRecord, error) {
	loc := day.Location()
	if loc == nil {
		loc = time.UTC
	}
	localDay := day.In(loc)
	start := time.Date(localDay.Year(), localDay.Month(), localDay.Day(), 0, 0, 0, 0, loc)
	end := start.Add(24 * time.Hour)
	return parseSupplierSub2APIRechargeRecordsInRange(raw, start, end)
}

func parseSupplierSub2APIRechargeRecordsInRange(raw []byte, start, end time.Time) ([]SupplierProviderRechargeRecord, error) {
	var envelope struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    []struct {
			ID        json.RawMessage `json:"id"`
			Code      string          `json:"code"`
			Type      string          `json:"type"`
			Value     float64         `json:"value"`
			Status    string          `json:"status"`
			UsedAt    string          `json:"used_at"`
			CreatedAt string          `json:"created_at"`
			Raw       json.RawMessage `json:"-"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, fmt.Errorf("decode supplier sub2api recharge response: %w", err)
	}
	if envelope.Code != 0 {
		return nil, fmt.Errorf("supplier sub2api recharge failed: %s", firstSupplierSub2APIString(envelope.Message, "unknown error"))
	}
	if end.IsZero() {
		end = time.Now()
	}
	if start.IsZero() {
		start = time.Unix(0, 0)
	}
	items := make([]map[string]any, 0, len(envelope.Data))
	var generic struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(raw, &generic); err == nil {
		items = generic.Data
	}
	records := make([]SupplierProviderRechargeRecord, 0, len(envelope.Data))
	for idx, item := range envelope.Data {
		if item.Status != "used" || (item.Type != "balance" && item.Type != "admin_balance") || item.Value <= 0 {
			continue
		}
		occurredAt, err := time.Parse(time.RFC3339Nano, firstSupplierSub2APIString(item.UsedAt, item.CreatedAt))
		if err != nil || occurredAt.Before(start) || !occurredAt.Before(end) {
			continue
		}
		externalID := supplierProviderJSONScalarText(item.ID)
		var payload json.RawMessage
		if idx < len(items) {
			payload, _ = json.Marshal(items[idx])
		}
		records = append(records, SupplierProviderRechargeRecord{
			ExternalID: externalID, ExternalCode: strings.TrimSpace(item.Code), RechargeType: strings.TrimSpace(item.Type),
			Amount: item.Value, Status: strings.TrimSpace(item.Status), OccurredAt: occurredAt, RawPayload: payload,
		})
	}
	return records, nil
}

func supplierSub2APIItems(raw []byte) ([]map[string]any, error) {
	var resp struct {
		Code    any             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode supplier sub2api response: %w", err)
	}
	if !supplierSub2APICodeOK(resp.Code) {
		return nil, fmt.Errorf("supplier sub2api request failed: %s", firstSupplierSub2APIString(resp.Message, "unknown error"))
	}
	var direct []map[string]any
	if err := json.Unmarshal(resp.Data, &direct); err == nil {
		return direct, nil
	}
	var wrapped struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(resp.Data, &wrapped); err == nil && wrapped.Items != nil {
		return wrapped.Items, nil
	}
	return nil, fmt.Errorf("supplier sub2api response must contain data array or data.items")
}

func supplierSub2APIEnvelopeOK(raw []byte) error {
	var resp struct {
		Code    any    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return err
	}
	if supplierSub2APICodeOK(resp.Code) {
		return nil
	}
	return fmt.Errorf("supplier sub2api request failed: %s", firstSupplierSub2APIString(resp.Message, fmt.Sprint(resp.Code)))
}

func supplierSub2APICodeOK(code any) bool {
	switch value := code.(type) {
	case nil:
		return true
	case float64:
		return value == 0
	case string:
		value = strings.TrimSpace(value)
		return value == "" || value == "0" || strings.EqualFold(value, "success") || strings.EqualFold(value, "ok")
	default:
		return fmt.Sprint(value) == "0"
	}
}

func supplierSub2APIAuthFailure(status int, raw []byte, err error) bool {
	if supplierSub2APIProbeBlocked(raw) || supplierProviderAuthRateLimited(status, raw) {
		return false
	}
	if status == http.StatusUnauthorized {
		return true
	}
	if status == http.StatusForbidden {
		return supplierSub2APIBusinessAuthFailure(raw) || supplierSub2APIErrorLooksAuth(err)
	}
	return supplierSub2APIBusinessAuthFailure(raw) || supplierSub2APIErrorLooksAuth(err)
}

func supplierSub2APILoginAuthFailure(status int, raw []byte, err error) bool {
	if supplierSub2APIProbeBlocked(raw) || supplierProviderAuthRateLimited(status, raw) {
		return false
	}
	if status == http.StatusUnauthorized {
		return true
	}
	if status == http.StatusForbidden {
		return supplierSub2APIBusinessAuthFailure(raw) || supplierSub2APIErrorLooksAuth(err)
	}
	if supplierSub2APIBusinessAuthFailure(raw) || supplierSub2APIErrorLooksAuth(err) {
		return true
	}
	return false
}

func supplierSub2APIProbeBlocked(raw []byte) bool {
	if len(raw) == 0 {
		return false
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return false
	}
	return supplierSub2APIProbeBlockedValue(decoded)
}

func supplierSub2APIProbeBlockedValue(value any) bool {
	switch typed := value.(type) {
	case map[string]any:
		for key, item := range typed {
			if strings.EqualFold(strings.TrimSpace(key), "type") || strings.EqualFold(strings.TrimSpace(key), "code") {
				if supplierSub2APIProbeBlockedText(fmt.Sprint(item)) {
					return true
				}
			}
			if supplierSub2APIProbeBlockedValue(item) {
				return true
			}
		}
	case []any:
		for _, item := range typed {
			if supplierSub2APIProbeBlockedValue(item) {
				return true
			}
		}
	case string:
		return supplierSub2APIProbeBlockedText(typed)
	}
	return false
}

func supplierSub2APIProbeBlockedText(text string) bool {
	normalized := strings.ToLower(strings.TrimSpace(text))
	return normalized == "probe_blocked" || strings.Contains(normalized, "probe, monitoring, and test traffic are disabled")
}

func supplierSub2APIBusinessAuthFailure(raw []byte) bool {
	if len(raw) == 0 {
		return false
	}
	var resp struct {
		Code    any    `json:"code"`
		Message string `json:"message"`
		Error   string `json:"error"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return false
	}
	text := strings.ToLower(strings.Join([]string{fmt.Sprint(resp.Code), resp.Message, resp.Error}, " "))
	return supplierSub2APIAuthPhrase(text)
}

func supplierSub2APIErrorLooksAuth(err error) bool {
	if err == nil {
		return false
	}
	return supplierSub2APIAuthPhrase(strings.ToLower(stripSupplierProviderErrorPrefixes(err.Error())))
}

func supplierSub2APIAuthPhrase(text string) bool {
	for _, phrase := range []string{
		"unauthorized",
		"forbidden",
		"token expired",
		"invalid token",
		"session expired",
		"auth failed",
		"authentication failed",
		"authentication error",
		"invalid credential",
		"invalid username",
		"invalid password",
		"username or password",
		"account or password",
		"incorrect password",
		"wrong password",
		"bad credential",
		"login failed",
		"failed to login",
		"login required",
		"not logged in",
		"未登录",
		"认证失败",
		"身份验证失败",
		"登录失败",
		"用户名或密码",
		"账号或密码",
		"密码错误",
		"账号错误",
		"凭证无效",
		"token无效",
		"会话过期",
	} {
		if strings.Contains(text, phrase) {
			return true
		}
	}
	return false
}

func supplierSub2APIHTTPError(label string, status int, raw []byte) error {
	if status == 0 {
		return errors.New("supplier sub2api request failed")
	}
	return supplierSub2APIHTTPStatusError{
		label:   label,
		status:  status,
		message: supplierSub2APISafeResponseText(raw, 256),
		code:    supplierSub2APIResponseCode(raw),
	}
}

// supplierSub2APIResponseCode 提取上游响应里的业务错误码，如 New API 的 AUTH_SESSION_ISSUANCE_LIMIT。
func supplierSub2APIResponseCode(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	var resp struct {
		Code any `json:"code"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil || resp.Code == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(resp.Code))
}

type supplierSub2APIHTTPStatusError struct {
	label   string
	status  int
	message string
	code    string
}

func (e supplierSub2APIHTTPStatusError) Error() string {
	if e.status == http.StatusTooManyRequests {
		if strings.EqualFold(e.code, supplierProviderAuthSessionIssuanceLimitCode) {
			return supplierProviderAuthRateLimitMessage()
		}
		return fmt.Sprintf("上游接口请求限流（HTTP 429）：%s", e.message)
	}
	return fmt.Sprintf("supplier sub2api %s failed with HTTP %d: %s", e.label, e.status, e.message)
}

func supplierSub2APIStatusIs(err error, status int) bool {
	var statusErr supplierSub2APIHTTPStatusError
	return errors.As(err, &statusErr) && statusErr.status == status
}

func supplierSub2APIStatusCodeIs(actual int, expected int) bool {
	return actual == expected
}

func supplierSub2APIAccountEndpoints(configured string) []string {
	candidates := []string{
		strings.TrimSpace(configured),
		"/api/v1/user/keys",
		"/api/v1/keys",
		"/api/admin/keys",
	}
	out := make([]string, 0, len(candidates))
	seen := map[string]bool{}
	for _, candidate := range candidates {
		if candidate == "" || seen[candidate] {
			continue
		}
		seen[candidate] = true
		out = append(out, candidate)
	}
	return out
}

func supplierSub2APIRechargeEndpoints(configured string) []string {
	candidates := []string{
		strings.TrimSpace(configured),
		defaultSupplierSub2APIRechargePath,
		legacySupplierSub2APIRechargePath,
	}
	out := make([]string, 0, len(candidates))
	seen := map[string]bool{}
	for _, candidate := range candidates {
		if candidate == "" || seen[candidate] {
			continue
		}
		seen[candidate] = true
		out = append(out, candidate)
	}
	return out
}

func normalizeSupplierSub2APIToken(token SupplierProviderAuthToken) SupplierProviderAuthToken {
	token.AccessToken = strings.TrimSpace(token.AccessToken)
	token.RefreshToken = strings.TrimSpace(token.RefreshToken)
	token.TokenType = strings.TrimSpace(token.TokenType)
	if token.TokenType == "" {
		token.TokenType = "Bearer"
	}
	return token
}

func supplierSub2APITokenUsable(token SupplierProviderAuthToken) bool {
	return strings.TrimSpace(token.AccessToken) != ""
}

func supplierSub2APITokenNeedsRefresh(token SupplierProviderAuthToken, now time.Time) bool {
	return !token.ExpiresAt.IsZero() && !token.ExpiresAt.After(now.Add(supplierSub2APISessionRefreshThreshold))
}

func supplierSub2APITokenAuthEqual(left, right SupplierProviderAuthToken) bool {
	return strings.TrimSpace(left.AccessToken) == strings.TrimSpace(right.AccessToken)
}

func normalizeSupplierSub2APIKeyFromName(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(name)), " "))
}

func firstSupplierSub2APIString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func jsonString(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(v)
	case float64:
		if v == float64(int64(v)) {
			return strconv.FormatInt(int64(v), 10)
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	case json.Number:
		return strings.TrimSpace(v.String())
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func jsonFloat(value any) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case json.Number:
		parsed, _ := strconv.ParseFloat(v.String(), 64)
		return parsed
	case string:
		parsed, _ := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return parsed
	default:
		return 0
	}
}

// jsonFloatPtr 与 jsonFloat 的区别是把「字段缺失或无法解析」映射成 nil 而不是 0，
// 供可用率这类 0 本身有意义的字段使用。
func jsonFloatPtr(value any) *float64 {
	switch v := value.(type) {
	case float64:
		return &v
	case json.Number:
		parsed, err := strconv.ParseFloat(v.String(), 64)
		if err != nil {
			return nil
		}
		return &parsed
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return nil
		}
		parsed, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return nil
		}
		return &parsed
	default:
		return nil
	}
}

func jsonInt64(value any) int64 {
	switch v := value.(type) {
	case float64:
		return int64(v)
	case json.Number:
		parsed, _ := strconv.ParseInt(v.String(), 10, 64)
		if parsed != 0 {
			return parsed
		}
		floatValue, _ := strconv.ParseFloat(v.String(), 64)
		return int64(floatValue)
	case string:
		parsed, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return parsed
	case int:
		return int64(v)
	case int64:
		return v
	default:
		return 0
	}
}

func supplierSub2APIDurationSeconds(value any) time.Duration {
	seconds := jsonFloat(value)
	if seconds <= 0 {
		return 0
	}
	return time.Duration(seconds) * time.Second
}

func (c *SupplierSub2APIClient) logCacheError(provider *SupplierProvider, action string, err error) {
	if err == nil || provider == nil {
		return
	}
	logger.LegacyPrintf("supplier_sub2api_client", "supplier provider cache %s failed provider_id=%d provider_code=%s err=%v", action, provider.ID, provider.Code, err)
}

func supplierSub2APIErrorText(err error) string {
	if err == nil {
		return ""
	}
	return strings.TrimSpace(err.Error())
}

func supplierSub2APISafeResponseSummary(raw []byte) string {
	return supplierSub2APISafeResponseText(raw, supplierSub2APILogResponseSummaryLimit)
}

func supplierSub2APISafeResponseText(raw []byte, limit int) string {
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return ""
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err == nil {
		redacted := supplierSub2APIRedactSensitiveJSON(decoded)
		if encoded, err := json.Marshal(redacted); err == nil {
			text = string(encoded)
		}
	} else {
		text = supplierSub2APIRedactInlineSensitiveText(text)
	}
	return supplierSub2APITruncateLogText(text, limit)
}

func supplierSub2APIRedactInlineSensitiveText(text string) string {
	return supplierProviderAuthSecretPattern.ReplaceAllString(text, "$1[REDACTED]")
}

func supplierSub2APIParsedDiagnostic(scope string, raw []byte) (any, string) {
	switch scope {
	case SupplierSyncScopeAccounts:
		items, err := parseSupplierSub2APIAccounts(raw)
		if err != nil {
			return nil, err.Error()
		}
		return map[string]any{"count": len(items), "items": items}, ""
	case SupplierSyncScopeGroups:
		items, err := parseSupplierSub2APIGroups(raw)
		if err != nil {
			return nil, err.Error()
		}
		return map[string]any{"count": len(items), "items": items}, ""
	case SupplierSyncScopeBalance:
		value, err := parseSupplierSub2APINumberField(raw, "balance")
		if err != nil {
			return nil, err.Error()
		}
		return map[string]any{"balance": value}, ""
	case SupplierSyncScopeCost:
		value, err := parseSupplierSub2APINumberField(raw, "today_actual_cost")
		if err != nil {
			return nil, err.Error()
		}
		return map[string]any{"today_actual_cost": value}, ""
	case SupplierSyncScopeMonitor:
		items, err := parseSupplierSub2APIMonitorItems(raw)
		if err != nil {
			return nil, err.Error()
		}
		return map[string]any{"count": len(items), "items": items}, ""
	default:
		return nil, "unsupported scope"
	}
}

func supplierSub2APIParsedSummary(scope string, raw []byte, parseErr error) (string, string) {
	if parseErr != nil {
		return "", parseErr.Error()
	}
	switch scope {
	case SupplierSyncScopeAccounts:
		items, err := parseSupplierSub2APIAccounts(raw)
		if err != nil {
			return "", err.Error()
		}
		return fmt.Sprintf("账号 %d 个", len(items)), ""
	case SupplierSyncScopeGroups:
		items, err := parseSupplierSub2APIGroups(raw)
		if err != nil {
			return "", err.Error()
		}
		return fmt.Sprintf("分组 %d 个", len(items)), ""
	case SupplierSyncScopeBalance:
		value, err := parseSupplierSub2APINumberField(raw, "balance")
		if err != nil {
			return "", err.Error()
		}
		return fmt.Sprintf("余额 %.6f", value), ""
	case SupplierSyncScopeCost:
		value, err := parseSupplierSub2APINumberField(raw, "today_actual_cost")
		if err != nil {
			return "", err.Error()
		}
		return fmt.Sprintf("今日成本 %.6f", value), ""
	case SupplierSyncScopeMonitor:
		items, err := parseSupplierSub2APIMonitorItems(raw)
		if err != nil {
			return "", err.Error()
		}
		return fmt.Sprintf("监控 %d 个", len(items)), ""
	default:
		return "", "unsupported scope"
	}
}

func supplierSub2APIRedactSensitiveJSON(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			if supplierSub2APISensitiveLogKey(key) {
				out[key] = "[redacted]"
				continue
			}
			out[key] = supplierSub2APIRedactSensitiveJSON(item)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for idx, item := range typed {
			out[idx] = supplierSub2APIRedactSensitiveJSON(item)
		}
		return out
	case string:
		return supplierSub2APITruncateLogText(supplierSub2APIRedactInlineSensitiveText(typed), supplierSub2APILogStringValueLimit)
	default:
		return value
	}
}

func supplierSub2APISensitiveLogKey(key string) bool {
	normalized := strings.ToLower(strings.TrimSpace(key))
	if strings.ReplaceAll(strings.ReplaceAll(normalized, "_", ""), "-", "") == "newapirefresh" {
		return true
	}
	for _, marker := range []string{"token", "password", "secret", "authorization", "cookie"} {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}

func supplierSub2APITruncateLogText(text string, limit int) string {
	if limit <= 0 || len(text) <= limit {
		return text
	}
	return text[:limit] + "..."
}

type SupplierProviderRemoteTokenRefresher interface {
	RefreshToken(ctx context.Context, provider *SupplierProvider) (SupplierProviderAuthToken, error)
}
