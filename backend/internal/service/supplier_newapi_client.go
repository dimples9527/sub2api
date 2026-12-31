package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/google/uuid"
)

const (
	defaultSupplierNewAPILoginPath      = "/api/user/login"
	defaultSupplierNewAPIRefreshPath    = "/api/user/auth/refresh"
	defaultSupplierNewAPIKeysPath       = "/api/token/"
	defaultSupplierNewAPIGroupsPath     = "/api/group/"
	defaultSupplierNewAPISelfGroupsPath = "/api/user/self/groups"
	defaultSupplierNewAPIBalancePath    = "/api/user/self"
	defaultSupplierNewAPIUsageCostURL   = "/api/log/self/stat?type=0&token_name=&model_name=&start_timestamp={start_timestamp}&end_timestamp={end_timestamp}&group="
	defaultSupplierNewAPIRechargeURL    = "/api/log/self?p=1&page_size=100&type=1&start_timestamp={start_timestamp}&end_timestamp={end_timestamp}"
	supplierNewAPIQuotaUnit             = 500000

	// 上游登录会话管理接口，仅较新的 New API 提供；老版本会返回 404。
	defaultSupplierNewAPISessionsPath             = "/api/user/sessions"
	defaultSupplierNewAPISessionsRevokeOthersPath = "/api/user/sessions/revoke-others"

	supplierNewAPISessionRefreshThreshold = 5 * time.Minute
	supplierNewAPIDefaultAccessTokenTTL   = 14 * time.Minute
	supplierNewAPIRefreshCookieName       = "new_api_refresh"
)

var supplierNewAPIRechargeAmountPattern = regexp.MustCompile(`充值金额\s*[:：]\s*[¥￥]?\s*([0-9]+(?:\.[0-9]+)?)\s*额度`)

type SupplierNewAPIClient struct {
	httpClient      *http.Client
	tokenCache      SupplierProviderTokenCache
	authAuditor     SupplierProviderAuthAuditor
	turnstileSolver SupplierTurnstileSolver

	sessionMu sync.Mutex
	sessions  map[string]supplierNewAPISession

	endpointResultMu sync.Mutex
	endpointResults  map[string]SupplierProviderEndpointResult
}

func (c *SupplierNewAPIClient) SetAuthAuditor(auditor SupplierProviderAuthAuditor) {
	c.authAuditor = auditor
}
func (c *SupplierNewAPIClient) RefreshToken(ctx context.Context, provider *SupplierProvider) (SupplierProviderAuthToken, error) {
	if c == nil || c.tokenCache == nil {
		return SupplierProviderAuthToken{}, errors.New("supplier provider token cache is unavailable")
	}
	if provider == nil || provider.ID <= 0 {
		return SupplierProviderAuthToken{}, ErrSupplierProviderInvalid
	}
	logger.LegacyPrintf("supplier_newapi_client", "manual refresh token start provider_id=%d provider_code=%s auth_mode=%s cookie_session=%t", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPIUsesCookieSession(provider))
	SupplierSyncProgress(ctx, SupplierSyncProgressStagePrepare, "正在读取缓存凭据并获取操作锁", nil)

	token, found, err := c.tokenCache.Get(ctx, provider.ID)
	if err != nil {
		return SupplierProviderAuthToken{}, fmt.Errorf("get supplier provider token: %w", err)
	}
	if !found {
		return SupplierProviderAuthToken{}, wrapSupplierProviderReauthRequired(errors.New("本地没有可用的登录会话，请重新登录"))
	}
	session, ok := supplierNewAPISessionFromToken(token)
	if !ok || strings.TrimSpace(session.RefreshToken) == "" {
		return SupplierProviderAuthToken{}, wrapSupplierProviderReauthRequired(errors.New("本地没有可用的 Refresh Token，请重新登录"))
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
			logger.LegacyPrintf("supplier_newapi_client", "release manual refresh lock failed provider_id=%d err=%v", provider.ID, releaseErr)
		}
	}()

	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceManual)
	SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePrepare, "缓存凭据校验通过，已获取操作锁")
	SupplierSyncProgress(ctx, SupplierSyncProgressStageSession, "正在用 Refresh Token 续期上游会话", nil)
	refreshed, err := c.refreshSessionForSync(ctx, provider, session)
	if err != nil {
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStageSession, err)
		return SupplierProviderAuthToken{}, err
	}
	SupplierSyncProgressOK(ctx, SupplierSyncProgressStageSession, "上游 Token 续期成功")
	SupplierSyncProgress(ctx, SupplierSyncProgressStagePersist, "正在写入新的 Token 缓存", nil)
	refreshedToken := supplierNewAPISessionToken(refreshed)
	if err := c.tokenCache.Set(ctx, provider.ID, refreshedToken, supplierNewAPISessionTTL(refreshed)); err != nil {
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
		return SupplierProviderAuthToken{}, fmt.Errorf("store supplier provider token: %w", err)
	}
	c.storeSession(provider, refreshed)
	SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePersist, "新的 Token 已写入缓存")
	return refreshedToken, nil
}

func (c *SupplierNewAPIClient) Reauthenticate(ctx context.Context, provider *SupplierProvider, password string) (SupplierProviderAuthToken, error) {
	if c == nil || c.tokenCache == nil {
		return SupplierProviderAuthToken{}, errors.New("supplier provider token cache is unavailable")
	}
	if provider == nil || provider.ID <= 0 {
		return SupplierProviderAuthToken{}, ErrSupplierProviderInvalid
	}
	logger.LegacyPrintf("supplier_newapi_client", "manual reauthenticate start provider_id=%d provider_code=%s auth_mode=%s", provider.ID, provider.Code, supplierNewAPIAuthMode(provider))
	SupplierSyncProgress(ctx, SupplierSyncProgressStagePrepare, "正在校验供应商并获取登录锁", nil)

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
			logger.LegacyPrintf("supplier_newapi_client", "release manual login lock failed provider_id=%d err=%v", provider.ID, releaseErr)
		}
	}()

	ctx = WithSupplierProviderAuthSource(ctx, SupplierProviderAuthSourceManual)
	SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePrepare, "供应商校验通过，已获取登录锁")
	// 重新登录失败时保留原有缓存凭据，只在登录成功后覆盖并尝试吊销旧会话。
	previousSession, hasPreviousSession := c.resolveStoredSession(ctx, provider)
	SupplierSyncProgress(ctx, SupplierSyncProgressStageSession, "正在使用账号密码重新登录上游", nil)
	session, err := c.loginWithAudit(ctx, provider, password)
	if err != nil {
		logger.LegacyPrintf("supplier_newapi_client", "manual reauthenticate login failed provider_id=%d provider_code=%s auth_mode=%s err=%v", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), err)
		return SupplierProviderAuthToken{}, err
	}
	SupplierSyncProgress(ctx, SupplierSyncProgressStagePersist, "正在规范化并写入新的登录凭据", nil)
	session, err = c.refreshLoginSessionIfNeeded(ctx, provider, session)
	if err != nil {
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
		logger.LegacyPrintf("supplier_newapi_client", "manual reauthenticate session normalization failed provider_id=%d provider_code=%s auth_mode=%s session=%s err=%v", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPISessionDebugSummary(session), err)
		return SupplierProviderAuthToken{}, err
	}
	token := supplierNewAPISessionToken(session)
	if err := c.tokenCache.Set(ctx, provider.ID, token, supplierNewAPISessionTTL(session)); err != nil {
		SupplierSyncProgressFail(ctx, SupplierSyncProgressStagePersist, err)
		return SupplierProviderAuthToken{}, fmt.Errorf("store supplier provider token: %w", err)
	}
	c.storeSession(provider, session)
	if hasPreviousSession && !supplierNewAPISessionAuthEqual(previousSession, session) {
		// 新会话已写入缓存后再吊销旧会话，避免中途失败导致本地无凭据可用。
		c.revokeUpstreamSession(ctx, provider, previousSession)
	}
	SupplierSyncProgressOK(ctx, SupplierSyncProgressStagePersist, "新的登录凭据已写入缓存")
	logger.LegacyPrintf("supplier_newapi_client", "manual reauthenticate success provider_id=%d provider_code=%s auth_mode=%s session=%s", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPISessionDebugSummary(session))
	return token, nil
}

type supplierNewAPISession struct {
	UserID       int64
	AccessToken  string
	RefreshToken string
	CookieHeader string
	SessionID    string
	ExpiresAt    time.Time
}

type supplierNewAPIAuthResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		ID              int64  `json:"id"`
		AccessToken     string `json:"access_token"`
		AccessExpiresAt any    `json:"access_expires_at"`
		User            struct {
			ID int64 `json:"id"`
		} `json:"user"`
	} `json:"data"`
}

type supplierNewAPIGroupRatio struct {
	value float64
	valid bool
}

type supplierNewAPIGroupInfo struct {
	Key            string
	Name           string
	RateMultiplier float64
	RawStatus      string
	Description    string
}

func NewSupplierNewAPIClient(httpClient *http.Client, tokenCache SupplierProviderTokenCache, turnstileSolver SupplierTurnstileSolver) *SupplierNewAPIClient {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultSupplierSub2APIHTTPTimeout}
	}
	if turnstileSolver == nil {
		turnstileSolver = noopSupplierTurnstileSolver{}
	}
	return &SupplierNewAPIClient{
		httpClient:      httpClient,
		tokenCache:      tokenCache,
		turnstileSolver: turnstileSolver,
		sessions:        make(map[string]supplierNewAPISession),
		endpointResults: make(map[string]SupplierProviderEndpointResult),
	}
}

func (r *supplierNewAPIGroupRatio) UnmarshalJSON(raw []byte) error {
	value := strings.TrimSpace(string(raw))
	if value == "" || value == "null" {
		return nil
	}
	if strings.HasPrefix(value, `"`) {
		var text string
		if err := json.Unmarshal(raw, &text); err != nil {
			return err
		}
		value = strings.TrimSpace(text)
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return nil
	}
	r.value = parsed
	r.valid = true
	return nil
}

func (c *SupplierNewAPIClient) FetchAccounts(ctx context.Context, provider *SupplierProvider, password string) ([]SupplierProviderRemoteAccount, error) {
	keysPath := supplierNewAPIAccountsPath(provider)
	groupsPath := supplierNewAPIGroupsPath(provider)
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		session, err := c.ensureSession(ctx, provider, password)
		if err != nil {
			return nil, err
		}
		keysRaw, status, err := c.authenticatedGet(ctx, provider, session, keysPath, "accounts")
		if err != nil {
			if attempt == 0 && supplierNewAPIAuthFailure(status, keysRaw, err) {
				if retryErr := c.recoverSessionAfterAuthFailure(ctx, provider, password, session); retryErr != nil {
					return nil, retryErr
				}
				lastErr = err
				continue
			}
			if supplierNewAPIAuthFailure(status, keysRaw, err) {
				return nil, wrapSupplierProviderReauthRequired(fmt.Errorf("supplier newapi accounts failed after auth retry: %w", err))
			}
			return nil, err
		}
		groupsRaw, groupStatus, err := c.authenticatedGet(ctx, provider, session, groupsPath, "groups")
		if err != nil {
			if attempt == 0 && supplierNewAPIAuthFailure(groupStatus, groupsRaw, err) {
				if retryErr := c.recoverSessionAfterAuthFailure(ctx, provider, password, session); retryErr != nil {
					return nil, retryErr
				}
				lastErr = err
				continue
			}
			if supplierNewAPIAuthFailure(groupStatus, groupsRaw, err) {
				return nil, wrapSupplierProviderReauthRequired(fmt.Errorf("supplier newapi accounts failed after auth retry: %w", err))
			}
			return nil, err
		}
		accounts, parseErr := parseSupplierNewAPIAccounts(keysRaw, groupsRaw)
		c.annotateEndpointParse(provider.ID, "accounts", map[string]any{"count": len(accounts)}, parseErr)
		return accounts, parseErr
	}
	if supplierNewAPIAuthFailure(0, nil, lastErr) {
		return nil, wrapSupplierProviderReauthRequired(fmt.Errorf("supplier newapi accounts failed after auth retry: %w", lastErr))
	}
	return nil, fmt.Errorf("supplier newapi accounts failed after auth retry: %w", lastErr)
}

func (c *SupplierNewAPIClient) FetchGroups(ctx context.Context, provider *SupplierProvider, password string) ([]SupplierProviderRemoteGroup, error) {
	groupsPath := supplierNewAPIGroupsPath(provider)
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		session, err := c.ensureSession(ctx, provider, password)
		if err != nil {
			return nil, err
		}
		raw, status, err := c.authenticatedGet(ctx, provider, session, groupsPath, "groups")
		if err != nil {
			if attempt == 0 && supplierNewAPIAuthFailure(status, raw, err) {
				if retryErr := c.recoverSessionAfterAuthFailure(ctx, provider, password, session); retryErr != nil {
					return nil, retryErr
				}
				lastErr = err
				continue
			}
			if supplierNewAPIAuthFailure(status, raw, err) {
				return nil, wrapSupplierProviderReauthRequired(fmt.Errorf("supplier newapi groups failed after auth retry: %w", err))
			}
			return nil, err
		}
		groups, parseErr := parseSupplierNewAPIGroups(raw)
		c.annotateEndpointParse(provider.ID, "groups", map[string]any{"count": len(groups)}, parseErr)
		if parseErr == nil {
			// 管理员渠道接口能反推「分组→平台」，但普通用户账号或老版本可能无权限；
			// 失败只降级为空平台，不影响分组同步与 desc 解析。
			if platforms, channelErr := c.FetchChannelGroupPlatforms(ctx, provider, password); channelErr == nil {
				for i := range groups {
					if platform := platforms[groups[i].Name]; platform != "" {
						groups[i].Platform = platform
					}
				}
			} else {
				logger.LegacyPrintf("supplier_newapi_client", "channel platform inference skipped provider_id=%d reason=%s", provider.ID, supplierSub2APIErrorText(channelErr))
			}
		}
		return groups, parseErr
	}
	if supplierNewAPIAuthFailure(0, nil, lastErr) {
		return nil, wrapSupplierProviderReauthRequired(fmt.Errorf("supplier newapi groups failed after auth retry: %w", lastErr))
	}
	return nil, fmt.Errorf("supplier newapi groups failed after auth retry: %w", lastErr)
}

func (c *SupplierNewAPIClient) FetchBalance(ctx context.Context, provider *SupplierProvider, password string) (float64, error) {
	path := strings.TrimSpace(provider.BalanceURL)
	if path == "" {
		path = defaultSupplierNewAPIBalancePath
	}
	raw, err := c.fetchJSONWithRetry(ctx, provider, password, path, "balance")
	if err != nil {
		return 0, err
	}
	balance, parseErr := parseSupplierNewAPINumber(raw, "balance")
	c.annotateEndpointParse(provider.ID, "balance", map[string]any{"balance": balance}, parseErr)
	return balance, parseErr
}

func (c *SupplierNewAPIClient) FetchCost(ctx context.Context, provider *SupplierProvider, password string, day time.Time) (float64, error) {
	path := strings.TrimSpace(provider.UsageCostURL)
	if path == "" {
		path = defaultSupplierNewAPIUsageCostURL
	}
	path = supplierNewAPIUsageCostURL(path, day)
	raw, err := c.fetchJSONWithRetry(ctx, provider, password, path, "cost")
	if err != nil {
		return 0, err
	}
	cost, parseErr := parseSupplierNewAPINumber(raw, "cost")
	c.annotateEndpointParse(provider.ID, "cost", map[string]any{"today_actual_cost": cost}, parseErr)
	return cost, parseErr
}

// FetchGroupCosts 按分组拉取上游当日消费。
//
// new-api 没有「一次返回全部分组花费」的接口，但 /api/log/self/stat 支持 group
// 精确过滤，且 SumUsedQuota 内部固定 type=consume（充值、管理日志不会混入），
// 因此先取分组列表，再逐组查询 quota 换算成金额：一个分组一次请求。
//
// 分组为空时返回 SupplierProviderGroupCostEmptyError，让调用方保留历史并标记 stale，
// 而不是把「看不到分组」当成「今天没花费」写成 0。
func (c *SupplierNewAPIClient) FetchGroupCosts(ctx context.Context, provider *SupplierProvider, password string, day time.Time) ([]SupplierProviderGroupCost, error) {
	groups, err := c.FetchGroups(ctx, provider, password)
	if err != nil {
		return nil, err
	}
	basePath := strings.TrimSpace(provider.UsageCostURL)
	if basePath == "" {
		basePath = defaultSupplierNewAPIUsageCostURL
	}
	items := make([]SupplierProviderGroupCost, 0, len(groups))
	seen := make(map[string]struct{}, len(groups))
	for _, group := range groups {
		// 日志表里的 group 是原始分组名（大小写敏感），不能拿规范化后的 Key 去查：
		// Key 可能是上游 id，也可能被 normalize 成小写，两种都匹配不到日志行。
		name := strings.TrimSpace(group.Name)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		cost, costErr := c.fetchGroupUsageCost(ctx, provider, password, basePath, day, name)
		if costErr != nil {
			// 任一分组失败即整体失败：漏掉一组会把该组花费按「0」算进差异，
			// 调用方保留历史值 + stale 比一个静默偏低的合计更有价值。
			return nil, costErr
		}
		items = append(items, SupplierProviderGroupCost{
			// GroupKey 与供应商分组表保持一致，方便页面把明细关联到分组行。
			GroupKey:   firstSupplierSub2APIString(strings.TrimSpace(group.Key), name),
			GroupName:  name,
			Cost:       cost,
			ActualCost: cost,
		})
	}
	if len(items) == 0 {
		return nil, SupplierProviderGroupCostEmptyError{ProviderSlug: provider.Code}
	}
	return items, nil
}

// FetchAccountCostsByGroup 实现「分组即账号」型供应商的账号成本取数。
//
// newapi 没有按 key 查用量的接口，但上游一个分组恰好对应一个账号（账号表 group_key 与
// 分组花费 group_key 一一对应，生产已核实）。因此复用 FetchGroupCosts 按分组名取花费，
// 再把分组名归一化后映射到调用方传入的账号 group_key。
//
// 用 GroupName 而非 GroupKey 建索引：GroupKey 优先取上游分组的数字 ID，和账号的
// 规范化组名对不上；GroupName 才是日志接口用的原始名，归一化后与账号 group_key 同源。
func (c *SupplierNewAPIClient) FetchAccountCostsByGroup(ctx context.Context, provider *SupplierProvider, password string, day time.Time, groupKeys []string) (map[string]float64, error) {
	if len(groupKeys) == 0 {
		return map[string]float64{}, nil
	}
	groups, err := c.FetchGroupCosts(ctx, provider, password, day)
	if err != nil {
		return nil, fmt.Errorf("supplier newapi account cost by group: %w", err)
	}
	// normalize(分组名) → cost。同名的分组取一次即可（FetchGroupCosts 已按名去重）。
	costByName := make(map[string]float64, len(groups))
	for _, item := range groups {
		costByName[normalizeSupplierNewAPIGroupName(item.GroupName)] = item.ActualCost
	}
	result := make(map[string]float64, len(groupKeys))
	for _, key := range groupKeys {
		normalized := normalizeSupplierNewAPIGroupName(key)
		if cost, ok := costByName[normalized]; ok {
			result[key] = cost
		}
	}
	return result, nil
}

// fetchGroupUsageCost 查询单个分组的当日消费并换算成金额。
func (c *SupplierNewAPIClient) fetchGroupUsageCost(ctx context.Context, provider *SupplierProvider, password, basePath string, day time.Time, group string) (float64, error) {
	path := supplierNewAPIUsageCostURL(basePath, day)
	if parsed, parseErr := url.Parse(path); parseErr == nil {
		query := parsed.Query()
		query.Set("group", group)
		parsed.RawQuery = query.Encode()
		path = parsed.String()
	}
	raw, err := c.fetchJSONWithRetry(ctx, provider, password, path, "group_cost")
	if err != nil {
		return 0, fmt.Errorf("supplier newapi group cost %q: %w", group, err)
	}
	return parseSupplierNewAPINumber(raw, "group_cost")
}

func (c *SupplierNewAPIClient) FetchRechargeAmount(ctx context.Context, provider *SupplierProvider, password string, day time.Time) (float64, error) {
	const pageSize = 100
	var totalAmount float64
	for page := 1; ; page++ {
		path := supplierNewAPIRechargeURL(day, page, pageSize)
		raw, err := c.fetchJSONWithRetry(ctx, provider, password, path, "recharge")
		if err != nil {
			return 0, err
		}
		amount, total, itemCount, parseErr := parseSupplierNewAPIRechargePage(raw)
		if parseErr != nil {
			return 0, parseErr
		}
		totalAmount += amount
		if itemCount == 0 || page*pageSize >= total {
			return totalAmount, nil
		}
	}
}

func (c *SupplierNewAPIClient) FetchRechargeRecords(ctx context.Context, provider *SupplierProvider, password string, start, end time.Time) ([]SupplierProviderRechargeRecord, error) {
	const pageSize = 100
	pathTemplate := strings.TrimSpace(provider.RechargeURL)
	if pathTemplate == "" {
		pathTemplate = defaultSupplierNewAPIRechargeURL
	}
	var records []SupplierProviderRechargeRecord
	for page := 1; ; page++ {
		path := supplierNewAPIRechargeRangeURL(pathTemplate, start, end, page, pageSize)
		raw, err := c.fetchJSONWithRetry(ctx, provider, password, path, "recharge")
		if err != nil {
			return nil, err
		}
		pageRecords, total, itemCount, parseErr := parseSupplierNewAPIRechargeRecords(raw, start, end)
		if parseErr != nil {
			return nil, parseErr
		}
		records = append(records, pageRecords...)
		if itemCount == 0 || page*pageSize >= total {
			return records, nil
		}
	}
}

func (c *SupplierNewAPIClient) TestEndpoint(ctx context.Context, provider *SupplierProvider, password string, scope string) (SupplierProviderEndpointTestResult, error) {
	scope = strings.TrimSpace(scope)
	result := SupplierProviderEndpointTestResult{ProviderID: provider.ID, Scope: scope, Attempts: []SupplierProviderEndpointTestAttempt{}}
	endpoints := []string{}
	switch scope {
	case SupplierSyncScopeAccounts:
		endpoints = []string{supplierNewAPIAccountsPath(provider)}
	case SupplierSyncScopeGroups:
		endpoints = []string{supplierNewAPIGroupsPath(provider)}
	case SupplierSyncScopeBalance:
		endpoints = []string{firstSupplierSub2APIString(provider.BalanceURL, defaultSupplierNewAPIBalancePath)}
	case SupplierSyncScopeCost:
		endpoints = []string{supplierNewAPIUsageCostURL(firstSupplierSub2APIString(provider.UsageCostURL, defaultSupplierNewAPIUsageCostURL), time.Now())}
	default:
		return SupplierProviderEndpointTestResult{}, fmt.Errorf("unsupported supplier endpoint test scope: %s", scope)
	}
	for _, endpoint := range endpoints {
		startedAt := time.Now()
		var raw []byte
		var status int
		var requestErr error
		for requestAttempt := 0; requestAttempt < 2; requestAttempt++ {
			session, err := c.ensureSession(ctx, provider, password)
			if err != nil {
				return result, err
			}
			raw, status, requestErr = c.authenticatedGet(ctx, provider, session, endpoint, scope)
			if requestErr == nil {
				break
			}
			if requestAttempt == 0 && supplierNewAPIAuthFailure(status, raw, requestErr) {
				if recoverErr := c.recoverSessionAfterAuthFailure(ctx, provider, password, session); recoverErr != nil {
					return result, recoverErr
				}
				continue
			}
			if supplierNewAPIAuthFailure(status, raw, requestErr) {
				requestErr = wrapSupplierProviderReauthRequired(fmt.Errorf("supplier newapi %s failed after auth retry: %w", scope, requestErr))
			}
			break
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
			attempt.ParsedData, attempt.ParseError = supplierNewAPIParsedDiagnostic(scope, raw, provider)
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
		break
	}
	return result, nil
}
func (c *SupplierNewAPIClient) LastEndpointResult(providerID int64, scope string) *SupplierProviderEndpointResult {
	c.endpointResultMu.Lock()
	defer c.endpointResultMu.Unlock()
	result, ok := c.endpointResults[supplierSub2APIEndpointResultKey(providerID, scope)]
	if !ok {
		return nil
	}
	return &result
}

func (c *SupplierNewAPIClient) fetchJSONWithRetry(ctx context.Context, provider *SupplierProvider, password, path, label string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		session, err := c.ensureSession(ctx, provider, password)
		if err != nil {
			return nil, err
		}
		raw, status, err := c.authenticatedGet(ctx, provider, session, path, label)
		if err == nil {
			return raw, nil
		}
		if attempt == 0 && supplierNewAPIAuthFailure(status, raw, err) {
			if retryErr := c.recoverSessionAfterAuthFailure(ctx, provider, password, session); retryErr != nil {
				return nil, retryErr
			}
			lastErr = err
			continue
		}
		if supplierNewAPIAuthFailure(status, raw, err) {
			return nil, wrapSupplierProviderReauthRequired(fmt.Errorf("supplier newapi %s failed after auth retry: %w", label, err))
		}
		return nil, err
	}
	if supplierNewAPIAuthFailure(0, nil, lastErr) {
		return nil, wrapSupplierProviderReauthRequired(fmt.Errorf("supplier newapi %s failed after auth retry: %w", label, lastErr))
	}
	return nil, fmt.Errorf("supplier newapi %s failed after auth retry: %w", label, lastErr)
}

func (c *SupplierNewAPIClient) authenticatedGet(ctx context.Context, provider *SupplierProvider, session supplierNewAPISession, path, label string) ([]byte, int, error) {
	startedAt := time.Now()
	raw, status, err := c.doJSON(ctx, http.MethodGet, provider, path, session, nil)
	c.recordEndpointResult(provider.ID, label, SupplierProviderEndpointResult{
		Endpoint:        path,
		HTTPStatus:      status,
		DurationMS:      time.Since(startedAt).Milliseconds(),
		ResponseBytes:   len(raw),
		ResponseSummary: supplierSub2APISafeResponseText(raw, supplierSub2APITestResponseSummaryLimit),
		Error:           supplierSub2APIErrorText(err),
	})
	if err != nil {
		return raw, status, fmt.Errorf("supplier newapi %s request failed: %w", label, err)
	}
	if status < 200 || status >= 300 {
		err := supplierSub2APIHTTPError("newapi "+label, status, raw)
		c.updateEndpointError(provider.ID, label, err)
		return raw, status, err
	}
	if err := supplierNewAPIEnvelopeOK(raw); err != nil {
		c.updateEndpointError(provider.ID, label, err)
		return raw, status, err
	}
	return raw, status, nil
}

func (c *SupplierNewAPIClient) ensureSession(ctx context.Context, provider *SupplierProvider, password string) (result supplierNewAPISession, err error) {
	SupplierSyncProgress(ctx, SupplierSyncProgressStageSession, "正在检查上游登录会话", nil)
	logger.LegacyPrintf("supplier_newapi_client", "ensure session start provider_id=%d provider_code=%s auth_mode=%s cookie_session=%t", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPIUsesCookieSession(provider))
	defer func() {
		if err != nil {
			err = wrapSupplierProviderSessionFailure(err)
			SupplierSyncProgressFail(ctx, SupplierSyncProgressStageSession, err)
			return
		}
		logger.LegacyPrintf("supplier_newapi_client", "ensure session ready provider_id=%d provider_code=%s auth_mode=%s session=%s", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPISessionDebugSummary(result))
		SupplierSyncProgressOK(ctx, SupplierSyncProgressStageSession, "上游登录会话已准备")
	}()
	if session, ok := c.cachedSession(provider); ok && !supplierNewAPISessionNeedsRefresh(provider, session, time.Now()) {
		logger.LegacyPrintf("supplier_newapi_client", "ensure session memory cache hit provider_id=%d provider_code=%s auth_mode=%s session=%s", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPISessionDebugSummary(session))
		token := supplierNewAPISessionToken(session)
		c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{EventType: SupplierProviderAuthEventCacheHit, Token: &token})
		return session, nil
	}
	if c.tokenCache == nil {
		c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{
			EventType: SupplierProviderAuthEventCacheError,
			Error:     errors.New("supplier provider token cache is unavailable"),
		})
		return c.ensureSessionWithoutCache(ctx, provider, password)
	}
	return c.ensureSessionFromCache(ctx, provider, password)
}

// ensureSessionWithoutCache 在 Redis 不可用时只复用进程内会话并尝试 Refresh Token 续期，
// 不会用密码自动登录；没有可用会话时返回需人工恢复的错误。
func (c *SupplierNewAPIClient) ensureSessionWithoutCache(ctx context.Context, provider *SupplierProvider, password string) (supplierNewAPISession, error) {
	if session, ok := c.cachedSession(provider); ok {
		token := supplierNewAPISessionToken(session)
		c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{EventType: SupplierProviderAuthEventCacheHit, Token: &token})
		if !supplierNewAPISessionNeedsRefresh(provider, session, time.Now()) {
			return session, nil
		}
		if !supplierNewAPIUsesCookieSession(provider) && strings.TrimSpace(session.RefreshToken) != "" {
			refreshed, err := c.refreshSessionForSync(ctx, provider, session)
			if err == nil {
				c.storeSession(provider, refreshed)
				return refreshed, nil
			}
			logger.LegacyPrintf("supplier_newapi_client", "supplier newapi refresh failed provider_id=%d provider_code=%s err=%v", provider.ID, provider.Code, err)
			return supplierNewAPISession{}, err
		}
	}
	return supplierNewAPISession{}, wrapSupplierProviderReauthRequired(errors.New("本地没有可用的登录会话，请手动刷新 Token 或重新登录"))
}

func (c *SupplierNewAPIClient) ensureSessionFromCache(ctx context.Context, provider *SupplierProvider, password string) (supplierNewAPISession, error) {
	if token, found, err := c.tokenCache.Get(ctx, provider.ID); err != nil {
		return supplierNewAPISession{}, c.cacheFailure(ctx, provider, "get", err)
	} else if found {
		if session, ok := supplierNewAPISessionFromToken(token); ok {
			logger.LegacyPrintf("supplier_newapi_client", "ensure session redis cache hit provider_id=%d provider_code=%s auth_mode=%s session=%s needs_refresh=%t", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPISessionDebugSummary(session), supplierNewAPISessionNeedsRefresh(provider, session, time.Now()))
			c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{EventType: SupplierProviderAuthEventCacheHit, Token: &token})
			c.storeSession(provider, session)
			if !supplierNewAPISessionNeedsRefresh(provider, session, time.Now()) {
				return session, nil
			}
			return c.acquireSessionLock(ctx, provider, password)
		}
	}
	c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{EventType: SupplierProviderAuthEventCacheMiss})
	// 缓存中没有会话时不再自动用密码登录，避免消耗上游登录会话签发额度。
	return supplierNewAPISession{}, wrapSupplierProviderReauthRequired(errors.New("本地没有可用的登录会话，请手动刷新 Token 或重新登录"))
}

// refreshSessionForSync 仅使用已缓存的 Refresh Token 续期，不会回退到密码登录。
// 凭据失效时返回需重新登录错误；网络、限流或上游临时故障原样返回并保留缓存凭据。
func (c *SupplierNewAPIClient) refreshSessionForSync(ctx context.Context, provider *SupplierProvider, session supplierNewAPISession) (supplierNewAPISession, error) {
	refreshed, err := c.refreshSessionWithAudit(ctx, provider, session)
	if err != nil {
		return supplierNewAPISession{}, supplierProviderRefreshFailure(err)
	}
	return refreshed, nil
}

func (c *SupplierNewAPIClient) acquireSessionLock(ctx context.Context, provider *SupplierProvider, password string) (supplierNewAPISession, error) {
	return c.acquireSessionLockMode(ctx, provider, password, false, supplierNewAPISession{})
}

func (c *SupplierNewAPIClient) recoverSessionAfterAuthFailure(ctx context.Context, provider *SupplierProvider, password string, failedSession supplierNewAPISession) error {
	logger.LegacyPrintf("supplier_newapi_client", "recover session after auth failure provider_id=%d provider_code=%s auth_mode=%s failed_session=%s", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPISessionDebugSummary(failedSession))
	if supplierNewAPIUsesCookieSession(provider) || strings.TrimSpace(failedSession.RefreshToken) == "" {
		return wrapSupplierProviderReauthRequired(errors.New("上游登录会话已失效，且没有可用的 Refresh Token"))
	}
	if c.tokenCache == nil {
		refreshed, err := c.refreshSessionForSync(ctx, provider, failedSession)
		if err != nil {
			return err
		}
		c.storeSession(provider, refreshed)
		return nil
	}
	_, err := c.acquireSessionLockMode(ctx, provider, password, true, failedSession)
	return err
}

func (c *SupplierNewAPIClient) acquireSessionLockMode(ctx context.Context, provider *SupplierProvider, password string, forceRefresh bool, fallbackSession supplierNewAPISession) (supplierNewAPISession, error) {
	owner := uuid.NewString()
	acquired, err := c.tokenCache.TryAcquireLoginLock(ctx, provider.ID, owner, supplierSub2APILoginLockTTL)
	if err != nil {
		return supplierNewAPISession{}, c.cacheFailure(ctx, provider, "acquire login lock", err)
	}
	if acquired {
		return c.refreshAndCache(ctx, provider, owner, forceRefresh, fallbackSession)
	}

	waitCtx, cancel := context.WithTimeout(ctx, supplierSub2APILoginLockWait)
	defer cancel()
	ticker := time.NewTicker(supplierSub2APILoginLockPoll)
	defer ticker.Stop()
	for {
		select {
		case <-waitCtx.Done():
			return supplierNewAPISession{}, waitCtx.Err()
		case <-ticker.C:
			if token, found, err := c.tokenCache.Get(waitCtx, provider.ID); err != nil {
				return supplierNewAPISession{}, c.cacheFailure(ctx, provider, "poll token", err)
			} else if found {
				if session, ok := supplierNewAPISessionFromToken(token); ok {
					canReuse := !supplierNewAPISessionNeedsRefresh(provider, session, time.Now())
					if forceRefresh {
						canReuse = !supplierNewAPISessionAuthEqual(session, fallbackSession) && canReuse
					}
					if canReuse {
						c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{EventType: SupplierProviderAuthEventCacheHit, Token: &token})
						c.storeSession(provider, session)
						return session, nil
					}
				}
			}
			acquired, err := c.tokenCache.TryAcquireLoginLock(waitCtx, provider.ID, owner, supplierSub2APILoginLockTTL)
			if err != nil {
				return supplierNewAPISession{}, c.cacheFailure(ctx, provider, "retry login lock", err)
			}
			if acquired {
				return c.refreshAndCache(ctx, provider, owner, forceRefresh, fallbackSession)
			}
		}
	}
}
func (c *SupplierNewAPIClient) cachedSession(provider *SupplierProvider) (supplierNewAPISession, bool) {
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()
	session, ok := c.sessions[supplierNewAPISessionKey(provider)]
	if !ok || !supplierNewAPISessionUsable(session) {
		return supplierNewAPISession{}, false
	}
	return session, true
}

func (c *SupplierNewAPIClient) storeSession(provider *SupplierProvider, session supplierNewAPISession) {
	if !supplierNewAPISessionUsable(session) {
		return
	}
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()
	c.sessions[supplierNewAPISessionKey(provider)] = session
}

func (c *SupplierNewAPIClient) clearSession(ctx context.Context, provider *SupplierProvider) {
	if provider == nil {
		return
	}
	c.sessionMu.Lock()
	abandoned, hasAbandoned := c.sessions[supplierNewAPISessionKey(provider)]
	delete(c.sessions, supplierNewAPISessionKey(provider))
	c.sessionMu.Unlock()
	if c.tokenCache == nil {
		c.revokeUpstreamSession(ctx, provider, abandoned)
		return
	}
	if !hasAbandoned {
		// 进程内没有记录时（例如刚重启后手动重新登录），回读缓存才能拿到要吊销的会话。
		if token, found, err := c.tokenCache.Get(ctx, provider.ID); err == nil && found {
			abandoned, _ = supplierNewAPISessionFromToken(token)
		}
	}
	c.revokeUpstreamSession(ctx, provider, abandoned)
	if err := c.tokenCache.Delete(ctx, provider.ID); err != nil {
		_ = c.cacheFailure(ctx, provider, "delete", err)
		return
	}
	c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{EventType: SupplierProviderAuthEventCacheInvalidated})
}

// revokeUpstreamSession 主动吊销即将被丢弃的上游会话。New API 没有 logout 接口，
// 不吊销的话每条被丢弃的会话都会在上游残留到自然过期（30 天），登录会话因此不断堆积。
func (c *SupplierNewAPIClient) revokeUpstreamSession(ctx context.Context, provider *SupplierProvider, session supplierNewAPISession) {
	sessionID := strings.TrimSpace(session.SessionID)
	if sessionID == "" {
		// 会话整体为空属于正常情况（例如首次登录前没有旧会话可吊销），静默跳过；
		// 但若会话确实持有凭据却拿不到 SessionID，说明上游没有回传可吊销的会话标识，
		// 这条会话会一直残留到自然过期，必须留下可观测的痕迹，否则问题会无声堆积。
		if supplierNewAPIHasSessionAuth(session) {
			logger.LegacyPrintf("supplier_newapi_client", "revoke upstream session skipped: session id unavailable provider_id=%d provider_code=%s auth_mode=%s session=%s", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPISessionDebugSummary(session))
		}
		return
	}
	// cookie 会话模式下登录后会清掉 access token，只剩 Cookie；doJSON 会回落到 Cookie 认证，同样能吊销。
	if strings.TrimSpace(session.AccessToken) == "" && strings.TrimSpace(session.CookieHeader) == "" {
		return
	}
	revokeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	path := defaultSupplierNewAPISessionsPath + "/" + url.PathEscape(sessionID)
	raw, status, err := c.doJSON(revokeCtx, http.MethodDelete, provider, path, session, nil)
	if err != nil || status < 200 || status >= 300 {
		logger.LegacyPrintf("supplier_newapi_client", "revoke upstream session failed provider_id=%d provider_code=%s http_status=%d err=%v body=%s", provider.ID, provider.Code, status, err, supplierSub2APISafeResponseText(raw, 200))
		return
	}
	logger.LegacyPrintf("supplier_newapi_client", "revoke upstream session ok provider_id=%d provider_code=%s user_id=%d", provider.ID, provider.Code, session.UserID)
}

// resolveStoredSession 读取当前已缓存的登录会话，不触发登录。
// 查询与清理上游会话属于只读或补偿性操作，若为此触发登录反而会新增一条会话，与目的相悖。
func (c *SupplierNewAPIClient) resolveStoredSession(ctx context.Context, provider *SupplierProvider) (supplierNewAPISession, bool) {
	if session, ok := c.cachedSession(provider); ok {
		return session, true
	}
	if c.tokenCache == nil {
		return supplierNewAPISession{}, false
	}
	token, found, err := c.tokenCache.Get(ctx, provider.ID)
	if err != nil || !found {
		return supplierNewAPISession{}, false
	}
	return supplierNewAPISessionFromToken(token)
}

// supplierNewAPIRawSession 对应上游 /api/user/sessions 返回的单条会话对象。
// 上游已隐藏 refresh 摘要等敏感字段，这里只取可安全展示的信息。
type supplierNewAPIRawSession struct {
	SID          string `json:"sid"`
	Status       string `json:"status"`
	LoginMethod  string `json:"login_method"`
	IP           string `json:"ip"`
	UserAgent    string `json:"user_agent"`
	CreatedAt    int64  `json:"created_at"`
	LastActiveAt int64  `json:"last_active_at"`
	ExpiresAt    int64  `json:"expires_at"`
}

// supplierNewAPIUnixTime 把上游的 unix 秒时间戳转成 UTC 时间；0 表示上游未提供该时间。
func supplierNewAPIUnixTime(seconds int64) time.Time {
	if seconds <= 0 {
		return time.Time{}
	}
	return time.Unix(seconds, 0).UTC()
}

// supplierNewAPIUpstreamSessionFromRaw 把上游原始会话转成对外展示结构。
// 上游不返回 is_current，因此用本地已缓存会话的 sid 精确比对来标记当前会话；
// 上游虽然会把当前会话排在列表首位，但依赖顺序过于脆弱，不作为判定依据。
func supplierNewAPIUpstreamSessionFromRaw(raw supplierNewAPIRawSession, currentSID string) SupplierProviderUpstreamSession {
	sid := strings.TrimSpace(raw.SID)
	return SupplierProviderUpstreamSession{
		SID:          sid,
		Current:      currentSID != "" && sid == currentSID,
		Status:       raw.Status,
		LoginMethod:  raw.LoginMethod,
		IP:           raw.IP,
		UserAgent:    raw.UserAgent,
		CreatedAt:    supplierNewAPIUnixTime(raw.CreatedAt),
		LastActiveAt: supplierNewAPIUnixTime(raw.LastActiveAt),
		ExpiresAt:    supplierNewAPIUnixTime(raw.ExpiresAt),
	}
}

// fetchUpstreamSessions 是读取上游登录会话的唯一解析入口，概览与明细共用。
// supported 为 false 表示上游版本过老、没有会话管理接口，属于可预期情况而非错误。
func (c *SupplierNewAPIClient) fetchUpstreamSessions(ctx context.Context, provider *SupplierProvider, session supplierNewAPISession) ([]SupplierProviderUpstreamSession, bool, error) {
	raw, status, err := c.doJSON(ctx, http.MethodGet, provider, defaultSupplierNewAPISessionsPath, session, nil)
	if err != nil {
		return nil, false, fmt.Errorf("list supplier upstream sessions: %w", err)
	}
	if status == http.StatusNotFound || status == http.StatusMethodNotAllowed {
		// 老版本 New API 没有会话管理接口，降级为“不支持”而不是抛出错误。
		logger.LegacyPrintf("supplier_newapi_client", "upstream session management unsupported provider_id=%d provider_code=%s http_status=%d", provider.ID, provider.Code, status)
		return nil, false, nil
	}
	if status < 200 || status >= 300 {
		return nil, false, supplierSub2APIHTTPError("newapi sessions", status, raw)
	}
	if err := supplierNewAPIEnvelopeOK(raw); err != nil {
		return nil, false, err
	}
	var resp struct {
		Data []supplierNewAPIRawSession `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, false, fmt.Errorf("decode supplier newapi sessions response: %w", err)
	}
	sessions := make([]SupplierProviderUpstreamSession, 0, len(resp.Data))
	for _, item := range resp.Data {
		sessions = append(sessions, supplierNewAPIUpstreamSessionFromRaw(item, session.SessionID))
	}
	return sessions, true, nil
}

// listUpstreamSessions 读取上游登录会话列表。
// 没有本地已缓存会话时直接返回空列表且不发起任何请求：查询会话是只读动作，
// 若为此触发登录，反而会新增一条会话，与「减少残留会话」的目的相悖。
// 此时 credentialAvailable 为 false，调用方必须据此显示「查不了」而不是「没有会话」——
// 否则本地凭据丢失时界面会谎报 0 条，把「读不到」伪装成「上游很干净」。
func (c *SupplierNewAPIClient) listUpstreamSessions(ctx context.Context, provider *SupplierProvider) (sessions []SupplierProviderUpstreamSession, supported bool, credentialAvailable bool, err error) {
	if provider == nil || provider.ID <= 0 {
		return nil, false, false, ErrSupplierProviderInvalid
	}
	session, ok := c.resolveStoredSession(ctx, provider)
	if !ok {
		// 尚未建立过会话（或凭据已丢失），无法代表上游发起查询。
		return nil, true, false, nil
	}
	sessions, supported, err = c.fetchUpstreamSessions(ctx, provider, session)
	return sessions, supported, true, err
}

// ListUpstreamSessions 读取上游当前持有的登录会话概览。
// 上游返回的列表包含当前会话，因此数量大于 1 表示存在未被吊销的残留会话。
func (c *SupplierNewAPIClient) ListUpstreamSessions(ctx context.Context, provider *SupplierProvider) (SupplierProviderUpstreamSessionSummary, error) {
	sessions, supported, credentialAvailable, err := c.listUpstreamSessions(ctx, provider)
	if err != nil {
		return SupplierProviderUpstreamSessionSummary{}, err
	}
	return SupplierProviderUpstreamSessionSummary{Supported: supported, CredentialAvailable: credentialAvailable, Count: len(sessions), Sessions: sessions}, nil
}

// ListUpstreamSessionsWithLogin 在本地没有可用凭据时先登录一次再查询上游会话。
// 这是唯一会「为查询而登录」的路径：登录本身会在上游新增一条会话，属于副作用，
// 因此只用于用户显式点按的「登录并读取」，不接入自动巡检。
// 本地已有可用凭据时直接复用，不会重复登录。
func (c *SupplierNewAPIClient) ListUpstreamSessionsWithLogin(ctx context.Context, provider *SupplierProvider, password string) (SupplierProviderUpstreamSessionSummary, error) {
	if provider == nil || provider.ID <= 0 {
		return SupplierProviderUpstreamSessionSummary{}, ErrSupplierProviderInvalid
	}
	if session, ok := c.resolveStoredSession(ctx, provider); ok {
		sessions, supported, err := c.fetchUpstreamSessions(ctx, provider, session)
		if err != nil {
			return SupplierProviderUpstreamSessionSummary{}, err
		}
		return SupplierProviderUpstreamSessionSummary{Supported: supported, CredentialAvailable: true, Count: len(sessions), Sessions: sessions}, nil
	}
	if strings.TrimSpace(password) == "" {
		// 没有可用密码就无法登录，退回只读语义，由调用方解释「查不了」的原因。
		return SupplierProviderUpstreamSessionSummary{Supported: true, CredentialAvailable: false}, nil
	}
	session, err := c.loginAndStore(ctx, provider, password)
	if err != nil {
		return SupplierProviderUpstreamSessionSummary{}, err
	}
	sessions, supported, err := c.fetchUpstreamSessions(ctx, provider, session)
	if err != nil {
		return SupplierProviderUpstreamSessionSummary{}, err
	}
	logger.LegacyPrintf("supplier_newapi_client", "list upstream sessions after explicit login provider_id=%d provider_code=%s session_count=%d", provider.ID, provider.Code, len(sessions))
	return SupplierProviderUpstreamSessionSummary{Supported: supported, CredentialAvailable: true, Count: len(sessions), Sessions: sessions}, nil
}

// RevokeOtherUpstreamSessions 清理上游除当前会话以外的登录会话，返回被吊销的数量。
// 上游没有 logout 接口，这里复用其会话管理能力，并保留当前会话，避免打断正在进行的同步。
func (c *SupplierNewAPIClient) RevokeOtherUpstreamSessions(ctx context.Context, provider *SupplierProvider) (int, error) {
	if provider == nil || provider.ID <= 0 {
		return 0, ErrSupplierProviderInvalid
	}
	session, ok := c.resolveStoredSession(ctx, provider)
	if !ok {
		// 清理需要以当前会话为锚点并保留它，没有会话时无法安全清理。
		return 0, ErrSupplierProviderUpstreamSessionUnavailable
	}
	raw, status, err := c.doJSON(ctx, http.MethodPost, provider, defaultSupplierNewAPISessionsRevokeOthersPath, session, nil)
	if err != nil {
		return 0, fmt.Errorf("revoke supplier upstream sessions: %w", err)
	}
	if status == http.StatusNotFound || status == http.StatusMethodNotAllowed {
		return 0, ErrSupplierProviderUpstreamSessionUnsupported
	}
	if status < 200 || status >= 300 {
		return 0, supplierSub2APIHTTPError("newapi sessions revoke", status, raw)
	}
	if err := supplierNewAPIEnvelopeOK(raw); err != nil {
		return 0, err
	}
	var resp struct {
		Data struct {
			RevokedCount int `json:"revoked_count"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return 0, fmt.Errorf("decode supplier newapi session revoke response: %w", err)
	}
	logger.LegacyPrintf("supplier_newapi_client", "revoke other upstream sessions ok provider_id=%d provider_code=%s revoked_count=%d", provider.ID, provider.Code, resp.Data.RevokedCount)
	return resp.Data.RevokedCount, nil
}

func (c *SupplierNewAPIClient) loginAndStore(ctx context.Context, provider *SupplierProvider, password string) (supplierNewAPISession, error) {
	session, err := c.loginWithAudit(ctx, provider, password)
	if err != nil {
		return supplierNewAPISession{}, err
	}
	session, err = c.refreshLoginSessionIfNeeded(ctx, provider, session)
	if err != nil {
		return supplierNewAPISession{}, err
	}
	c.storeSession(provider, session)
	return session, nil
}

// refreshAndCache 只使用 Refresh Token 续期并写回缓存，不再回退到密码登录。
func (c *SupplierNewAPIClient) refreshAndCache(ctx context.Context, provider *SupplierProvider, owner string, forceRefresh bool, fallbackSession supplierNewAPISession) (supplierNewAPISession, error) {
	defer func() {
		if err := c.tokenCache.ReleaseLoginLock(context.Background(), provider.ID, owner); err != nil {
			c.logCacheError(provider, "release login lock", err)
		}
	}()

	var candidate supplierNewAPISession
	foundCandidate := false
	if token, found, err := c.tokenCache.Get(ctx, provider.ID); err != nil {
		return supplierNewAPISession{}, c.cacheFailure(ctx, provider, "recheck token", err)
	} else if found {
		if session, ok := supplierNewAPISessionFromToken(token); ok {
			candidate = session
			foundCandidate = true
			canReuse := !supplierNewAPISessionNeedsRefresh(provider, session, time.Now())
			if forceRefresh {
				canReuse = !supplierNewAPISessionAuthEqual(session, fallbackSession) && canReuse
			}
			if canReuse {
				c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{EventType: SupplierProviderAuthEventCacheHit, Token: &token})
				c.storeSession(provider, session)
				return session, nil
			}
		}
	}
	if !foundCandidate && forceRefresh && supplierNewAPISessionUsable(fallbackSession) {
		candidate = fallbackSession
		foundCandidate = true
	}
	if foundCandidate {
		shouldRefresh := supplierNewAPISessionNeedsRefresh(provider, candidate, time.Now())
		if forceRefresh && supplierNewAPISessionAuthEqual(candidate, fallbackSession) {
			shouldRefresh = true
		}
		if strings.TrimSpace(candidate.RefreshToken) == "" || supplierNewAPIUsesCookieSession(provider) {
			return supplierNewAPISession{}, wrapSupplierProviderReauthRequired(errors.New("上游登录会话已失效，且没有可用的 Refresh Token"))
		}
		if shouldRefresh {
			refreshed, refreshErr := c.refreshSessionForSync(ctx, provider, candidate)
			if refreshErr != nil {
				// 保留缓存里的 Refresh Token，不清理会话；下次同步或手动刷新仍可继续尝试。
				logger.LegacyPrintf("supplier_newapi_client", "supplier newapi refresh failed provider_id=%d provider_code=%s err=%v", provider.ID, provider.Code, refreshErr)
				return supplierNewAPISession{}, refreshErr
			}
			if err := c.tokenCache.Set(ctx, provider.ID, supplierNewAPISessionToken(refreshed), supplierNewAPISessionTTL(refreshed)); err != nil {
				return supplierNewAPISession{}, c.cacheFailure(ctx, provider, "set refreshed token", err)
			}
			c.storeSession(provider, refreshed)
			return refreshed, nil
		}
		c.storeSession(provider, candidate)
		return candidate, nil
	}
	return supplierNewAPISession{}, wrapSupplierProviderReauthRequired(errors.New("本地没有可用的登录会话，请手动刷新 Token 或重新登录"))
}

func (c *SupplierNewAPIClient) refreshLoginSessionIfNeeded(ctx context.Context, provider *SupplierProvider, session supplierNewAPISession) (supplierNewAPISession, error) {
	logger.LegacyPrintf("supplier_newapi_client", "normalize login session provider_id=%d provider_code=%s auth_mode=%s before=%s", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPISessionDebugSummary(session))
	if supplierNewAPIUsesCookieSession(provider) {
		if strings.TrimSpace(session.CookieHeader) == "" {
			return supplierNewAPISession{}, errors.New("supplier newapi cookie session login failed: missing cookie")
		}
		session.AccessToken = ""
		session.RefreshToken = ""
		session.ExpiresAt = time.Time{}
		logger.LegacyPrintf("supplier_newapi_client", "normalize login session cookie mode provider_id=%d provider_code=%s auth_mode=%s after=%s", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPISessionDebugSummary(session))
		return session, nil
	}
	if strings.TrimSpace(session.AccessToken) != "" || strings.TrimSpace(session.RefreshToken) == "" {
		return session, nil
	}
	refreshed, err := c.refreshSessionWithAudit(ctx, provider, session)
	if err == nil {
		return refreshed, nil
	}
	if strings.TrimSpace(session.CookieHeader) != "" {
		logger.LegacyPrintf("supplier_newapi_client", "supplier newapi refresh after login failed provider_id=%d provider_code=%s, fallback to cookie session: %v", provider.ID, provider.Code, err)
		return session, nil
	}
	return supplierNewAPISession{}, err
}
func (c *SupplierNewAPIClient) loginWithAudit(ctx context.Context, provider *SupplierProvider, password string) (supplierNewAPISession, error) {
	SupplierSyncProgress(ctx, SupplierSyncProgressStageLogin, "正在登录上游", nil)
	startedAt := time.Now()
	session, err := c.login(ctx, provider, password)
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
		token := supplierNewAPISessionToken(session)
		event.Token = &token
	}
	c.recordAuthEvent(ctx, provider, event)
	return session, err
}

func (c *SupplierNewAPIClient) cacheFailure(ctx context.Context, provider *SupplierProvider, action string, err error) error {
	c.logCacheError(provider, action, err)
	wrapped := fmt.Errorf("supplier provider token cache %s failed: %w", action, err)
	c.recordAuthEvent(ctx, provider, SupplierProviderAuthEventInput{EventType: SupplierProviderAuthEventCacheError, Error: wrapped})
	return wrapped
}

func (c *SupplierNewAPIClient) logCacheError(provider *SupplierProvider, action string, err error) {
	if err == nil || provider == nil {
		return
	}
	logger.LegacyPrintf("supplier_newapi_client", "supplier provider cache %s failed provider_id=%d provider_code=%s err=%v", action, provider.ID, provider.Code, err)
}
func (c *SupplierNewAPIClient) recordAuthEvent(ctx context.Context, provider *SupplierProvider, event SupplierProviderAuthEventInput) {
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
		logger.LegacyPrintf("supplier_newapi_client", "record supplier provider auth event failed provider_id=%d provider_code=%s err=%v", provider.ID, provider.Code, err)
	}
}

func supplierNewAPISessionFromToken(token SupplierProviderAuthToken) (supplierNewAPISession, bool) {
	cookieHeader := strings.TrimSpace(token.CookieHeader)
	refreshToken := strings.TrimSpace(token.RefreshToken)
	if refreshToken == "" {
		refreshToken = supplierNewAPICookieValue(cookieHeader, supplierNewAPIRefreshCookieName)
	}
	cookieHeader = supplierNewAPICookieHeaderWithout(cookieHeader, supplierNewAPIRefreshCookieName)
	session := supplierNewAPISession{
		UserID:       token.UserID,
		AccessToken:  strings.TrimSpace(token.AccessToken),
		RefreshToken: refreshToken,
		CookieHeader: cookieHeader,
		SessionID:    strings.TrimSpace(token.SessionID),
		ExpiresAt:    token.ExpiresAt,
	}
	if !supplierNewAPISessionUsable(session) {
		return supplierNewAPISession{}, false
	}
	return session, true
}

func supplierNewAPISessionToken(session supplierNewAPISession) SupplierProviderAuthToken {
	return SupplierProviderAuthToken{
		AccessToken:  strings.TrimSpace(session.AccessToken),
		RefreshToken: strings.TrimSpace(session.RefreshToken),
		TokenType:    "Bearer",
		ExpiresAt:    session.ExpiresAt,
		UserID:       session.UserID,
		CookieHeader: supplierNewAPICookieHeaderWithout(strings.TrimSpace(session.CookieHeader), supplierNewAPIRefreshCookieName),
		SessionID:    strings.TrimSpace(session.SessionID),
	}
}

func supplierNewAPISessionTTL(session supplierNewAPISession) time.Duration {
	// Redis 会话不按 Access Token 的短期过期时间设置 TTL，续期由客户端主动完成。
	_ = session
	return 0
}

func supplierNewAPISessionUsable(session supplierNewAPISession) bool {
	return session.UserID > 0 && supplierNewAPIHasSessionAuth(session)
}

func supplierNewAPISessionAuthEqual(left, right supplierNewAPISession) bool {
	if left.UserID != right.UserID {
		return false
	}
	leftAccessToken := strings.TrimSpace(left.AccessToken)
	rightAccessToken := strings.TrimSpace(right.AccessToken)
	if leftAccessToken != "" || rightAccessToken != "" {
		return leftAccessToken == rightAccessToken
	}
	leftRefreshToken := strings.TrimSpace(left.RefreshToken)
	rightRefreshToken := strings.TrimSpace(right.RefreshToken)
	if leftRefreshToken != "" || rightRefreshToken != "" {
		return leftRefreshToken == rightRefreshToken
	}
	return strings.TrimSpace(left.CookieHeader) == strings.TrimSpace(right.CookieHeader)
}

func supplierNewAPISessionNeedsRefresh(provider *SupplierProvider, session supplierNewAPISession, now time.Time) bool {
	if supplierNewAPIUsesCookieSession(provider) {
		return false
	}
	if strings.TrimSpace(session.RefreshToken) == "" {
		return false
	}
	if strings.TrimSpace(session.AccessToken) == "" {
		return true
	}
	if session.ExpiresAt.IsZero() {
		// 兼容旧缓存：旧版本没有保存过期时间，但如果已经有 refresh token，首次使用时主动刷新一次。
		return true
	}
	return !session.ExpiresAt.After(now.Add(supplierNewAPISessionRefreshThreshold))
}

func supplierNewAPIUsesCookieSession(provider *SupplierProvider) bool {
	return provider != nil && strings.EqualFold(strings.TrimSpace(provider.NewAPIAuthMode), SupplierNewAPIAuthModeCookieSession)
}

func supplierNewAPIAuthMode(provider *SupplierProvider) string {
	if provider == nil {
		return ""
	}
	return strings.TrimSpace(provider.NewAPIAuthMode)
}

func supplierNewAPISessionDebugSummary(session supplierNewAPISession) string {
	return fmt.Sprintf("user_id=%d has_cookie=%t has_access_token=%t has_refresh_token=%t has_session_id=%t expires_at_set=%t", session.UserID, strings.TrimSpace(session.CookieHeader) != "", strings.TrimSpace(session.AccessToken) != "", strings.TrimSpace(session.RefreshToken) != "", strings.TrimSpace(session.SessionID) != "", !session.ExpiresAt.IsZero())
}

// New API 的 access token 是 JWT，sid 声明即上游会话标识；刷新只续期不换会话，因此 sid 在整条会话生命周期内稳定。
func supplierNewAPISessionIDFromAccessToken(accessToken string) string {
	parts := strings.Split(strings.TrimSpace(accessToken), ".")
	if len(parts) != 3 {
		return ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims struct {
		SID string `json:"sid"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return ""
	}
	return strings.TrimSpace(claims.SID)
}
func supplierNewAPIAccessTokenExpiresAt(raw any, hasRefreshToken bool) time.Time {
	if expiresAt, ok := supplierNewAPITimestamp(raw); ok {
		return expiresAt
	}
	if hasRefreshToken {
		return time.Now().Add(supplierNewAPIDefaultAccessTokenTTL)
	}
	return time.Time{}
}

func supplierNewAPITimestamp(raw any) (time.Time, bool) {
	var value float64
	switch v := raw.(type) {
	case json.Number:
		parsed, err := strconv.ParseFloat(string(v), 64)
		if err != nil {
			return time.Time{}, false
		}
		value = parsed
	case float64:
		value = v
	case float32:
		value = float64(v)
	case int:
		value = float64(v)
	case int8:
		value = float64(v)
	case int16:
		value = float64(v)
	case int32:
		value = float64(v)
	case int64:
		value = float64(v)
	case uint:
		value = float64(v)
	case uint8:
		value = float64(v)
	case uint16:
		value = float64(v)
	case uint32:
		value = float64(v)
	case uint64:
		value = float64(v)
	case string:
		text := strings.TrimSpace(v)
		if text == "" {
			return time.Time{}, false
		}
		if parsed, err := time.Parse(time.RFC3339, text); err == nil {
			return parsed, true
		}
		parsed, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return time.Time{}, false
		}
		value = parsed
	case time.Time:
		if v.IsZero() {
			return time.Time{}, false
		}
		return v, true
	default:
		return time.Time{}, false
	}
	if math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
		return time.Time{}, false
	}
	if value >= 1e12 {
		value /= 1000
	}
	seconds := math.Floor(value)
	nanoseconds := math.Round((value - seconds) * float64(time.Second))
	if nanoseconds >= float64(time.Second) {
		seconds++
		nanoseconds -= float64(time.Second)
	}
	return time.Unix(int64(seconds), int64(nanoseconds)), true
}
func (c *SupplierNewAPIClient) login(ctx context.Context, provider *SupplierProvider, password string) (supplierNewAPISession, error) {
	loginPath := strings.TrimSpace(provider.LoginURL)
	if loginPath == "" {
		loginPath = defaultSupplierNewAPILoginPath
	}
	username := strings.TrimSpace(provider.Username)
	if username == "" {
		username = strings.TrimSpace(provider.Email)
	}
	if c.turnstileSolver != nil {
		token, err := c.turnstileSolver.PrepareToken(ctx, provider, strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/"), func(fetchCtx context.Context) (string, error) {
			return fetchSupplierNewAPITurnstileSiteKey(fetchCtx, c.httpClient, provider)
		})
		if err != nil {
			return supplierNewAPISession{}, wrapSupplierProviderAuthFailure(err)
		}
		if token != "" {
			loginPath = supplierNewAPIAppendQuery(loginPath, "turnstile", token)
		}
	}
	body, err := json.Marshal(map[string]string{"username": username, "password": password})
	if err != nil {
		return supplierNewAPISession{}, fmt.Errorf("marshal supplier newapi login: %w", err)
	}
	raw, status, cookies, err := c.doLogin(ctx, provider, loginPath, bytes.NewReader(body))
	if err != nil {
		logger.LegacyPrintf("supplier_newapi_client", "login request failed provider_id=%d provider_code=%s auth_mode=%s path=%s err=%v", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPISafeLogPath(loginPath), err)
		return supplierNewAPISession{}, err
	}
	logger.LegacyPrintf("supplier_newapi_client", "login response provider_id=%d provider_code=%s auth_mode=%s path=%s http_status=%d set_cookie_count=%d set_cookie_names=%s", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPISafeLogPath(loginPath), status, len(cookies), strings.Join(supplierNewAPICookieNames(cookies), ","))
	if status < 200 || status >= 300 {
		loginErr := supplierSub2APIHTTPError("newapi login", status, raw)
		if supplierNewAPILoginAuthFailure(status, raw, loginErr) {
			return supplierNewAPISession{}, wrapSupplierProviderAuthFailure(loginErr)
		}
		return supplierNewAPISession{}, loginErr
	}
	var resp supplierNewAPIAuthResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return supplierNewAPISession{}, fmt.Errorf("decode supplier newapi login response: %w", err)
	}
	if !resp.Success {
		loginErr := fmt.Errorf("supplier newapi login failed: %s", firstSupplierSub2APIString(resp.Message, "unknown error"))
		if supplierNewAPILoginAuthFailure(status, raw, loginErr) {
			return supplierNewAPISession{}, wrapSupplierProviderAuthFailure(loginErr)
		}
		return supplierNewAPISession{}, loginErr
	}
	refreshToken := supplierNewAPICookieValueFromCookies(cookies, supplierNewAPIRefreshCookieName)
	cookieHeader := supplierNewAPICookiesHeaderExcept(cookies, supplierNewAPIRefreshCookieName)
	if accessToken := strings.TrimSpace(resp.Data.AccessToken); accessToken != "" {
		userID := resp.Data.User.ID
		if userID <= 0 {
			userID = resp.Data.ID
		}
		if userID <= 0 {
			return supplierNewAPISession{}, fmt.Errorf("supplier newapi login failed: missing user id")
		}
		session := supplierNewAPISession{
			UserID:       userID,
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			CookieHeader: cookieHeader,
			SessionID:    supplierNewAPISessionIDFromAccessToken(accessToken),
			ExpiresAt:    supplierNewAPIAccessTokenExpiresAt(resp.Data.AccessExpiresAt, refreshToken != ""),
		}
		logger.LegacyPrintf("supplier_newapi_client", "login parsed session provider_id=%d provider_code=%s auth_mode=%s session=%s", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPISessionDebugSummary(session))
		return session, nil
	}
	userID := resp.Data.User.ID
	if userID <= 0 {
		userID = resp.Data.ID
	}
	if userID <= 0 {
		return supplierNewAPISession{}, fmt.Errorf("supplier newapi login failed: missing user id")
	}
	if cookieHeader == "" && refreshToken == "" {
		return supplierNewAPISession{}, fmt.Errorf("supplier newapi login failed: missing cookie")
	}
	session := supplierNewAPISession{UserID: userID, RefreshToken: refreshToken, CookieHeader: cookieHeader}
	logger.LegacyPrintf("supplier_newapi_client", "login parsed session provider_id=%d provider_code=%s auth_mode=%s session=%s", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), supplierNewAPISessionDebugSummary(session))
	return session, nil
}

func (c *SupplierNewAPIClient) refreshSessionWithAudit(ctx context.Context, provider *SupplierProvider, session supplierNewAPISession) (supplierNewAPISession, error) {
	startedAt := time.Now()
	refreshed, err := c.refreshSession(ctx, provider, session)
	event := SupplierProviderAuthEventInput{
		EventType:  SupplierProviderAuthEventRefreshSuccess,
		StartedAt:  startedAt,
		FinishedAt: time.Now(),
		HTTPStatus: supplierProviderAuthHTTPStatus(err),
		Error:      err,
	}
	if err != nil {
		event.EventType = SupplierProviderAuthEventRefreshFailed
		token := supplierNewAPISessionToken(session)
		event.Token = &token
	} else {
		token := supplierNewAPISessionToken(refreshed)
		event.Token = &token
	}
	c.recordAuthEvent(ctx, provider, event)
	return refreshed, err
}

func (c *SupplierNewAPIClient) refreshSession(ctx context.Context, provider *SupplierProvider, session supplierNewAPISession) (supplierNewAPISession, error) {
	refreshToken := strings.TrimSpace(session.RefreshToken)
	if refreshToken == "" {
		return supplierNewAPISession{}, fmt.Errorf("supplier newapi refresh failed: missing refresh token")
	}
	raw, status, cookies, err := c.doRefresh(ctx, provider, session.UserID, refreshToken)
	if err != nil {
		return supplierNewAPISession{}, err
	}
	if status < 200 || status >= 300 {
		return supplierNewAPISession{}, supplierSub2APIHTTPError("newapi refresh", status, raw)
	}
	var resp supplierNewAPIAuthResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return supplierNewAPISession{}, fmt.Errorf("decode supplier newapi refresh response: %w", err)
	}
	if !resp.Success {
		refreshErr := fmt.Errorf("supplier newapi refresh failed: %s", firstSupplierSub2APIString(resp.Message, "unknown error"))
		return supplierNewAPISession{}, supplierProviderAuthAuditError(refreshErr)
	}
	accessToken := strings.TrimSpace(resp.Data.AccessToken)
	if accessToken == "" {
		return supplierNewAPISession{}, fmt.Errorf("supplier newapi refresh failed: missing access token")
	}
	userID := resp.Data.User.ID
	if userID <= 0 {
		userID = resp.Data.ID
	}
	if userID <= 0 {
		userID = session.UserID
	}
	if userID <= 0 {
		return supplierNewAPISession{}, fmt.Errorf("supplier newapi refresh failed: missing user id")
	}
	if rotated := supplierNewAPICookieValueFromCookies(cookies, supplierNewAPIRefreshCookieName); rotated != "" {
		refreshToken = rotated
	}
	sessionID := strings.TrimSpace(session.SessionID)
	if refreshedID := supplierNewAPISessionIDFromAccessToken(accessToken); refreshedID != "" {
		sessionID = refreshedID
	}
	return supplierNewAPISession{
		UserID:       userID,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		CookieHeader: supplierNewAPICookieHeaderWithout(strings.TrimSpace(session.CookieHeader), supplierNewAPIRefreshCookieName),
		SessionID:    sessionID,
		ExpiresAt:    supplierNewAPIAccessTokenExpiresAt(resp.Data.AccessExpiresAt, true),
	}, nil
}

func (c *SupplierNewAPIClient) doRefresh(ctx context.Context, provider *SupplierProvider, userID int64, refreshToken string) ([]byte, int, []*http.Cookie, error) {
	target, err := supplierSub2APIURL(provider.BaseURL, defaultSupplierNewAPIRefreshPath)
	if err != nil {
		return nil, 0, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), nil)
	if err != nil {
		return nil, 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", target.Scheme+"://"+target.Host)
	req.Header.Set("Cookie", supplierNewAPIRefreshCookieName+"="+strings.TrimSpace(refreshToken))
	if userID > 0 {
		req.Header.Set("New-Api-User", strconv.FormatInt(userID, 10))
	}
	httpClient := *c.httpClient
	originHost := target.Host
	httpClient.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) > 0 && !strings.EqualFold(next.URL.Host, originHost) {
			return fmt.Errorf("supplier newapi redirect to different host rejected")
		}
		return nil
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("supplier newapi refresh request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := readSupplierSub2APIResponse(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, resp.Cookies(), err
	}
	return raw, resp.StatusCode, resp.Cookies(), nil
}
func (c *SupplierNewAPIClient) doLogin(ctx context.Context, provider *SupplierProvider, path string, body io.Reader) ([]byte, int, []*http.Cookie, error) {
	target, err := supplierSub2APIURL(provider.BaseURL, path)
	if err != nil {
		return nil, 0, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), body)
	if err != nil {
		return nil, 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("supplier newapi login request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := readSupplierSub2APIResponse(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, resp.Cookies(), err
	}
	return raw, resp.StatusCode, resp.Cookies(), nil
}

func (c *SupplierNewAPIClient) doJSON(ctx context.Context, method string, provider *SupplierProvider, path string, session supplierNewAPISession, body io.Reader) ([]byte, int, error) {
	target, err := supplierSub2APIURL(provider.BaseURL, path)
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("New-Api-User", strconv.FormatInt(session.UserID, 10))
	authHeaderKind := "none"
	newAPIUserHeaderSet := session.UserID > 0
	if accessToken := strings.TrimSpace(session.AccessToken); accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
		authHeaderKind = "access_token"
	} else if cookieHeader := strings.TrimSpace(session.CookieHeader); cookieHeader != "" {
		req.Header.Set("Cookie", cookieHeader)
		authHeaderKind = "cookie"
	}
	httpClient := *c.httpClient
	originHost := target.Host
	httpClient.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) > 0 && !strings.EqualFold(next.URL.Host, originHost) {
			return fmt.Errorf("supplier newapi redirect to different host rejected")
		}
		return nil
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		logger.LegacyPrintf("supplier_newapi_client", "api request failed provider_id=%d provider_code=%s auth_mode=%s method=%s path=%s auth_header_kind=%s newapi_user_header_set=%t session=%s err=%v", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), method, supplierNewAPISafeLogPath(path), authHeaderKind, newAPIUserHeaderSet, supplierNewAPISessionDebugSummary(session), err)
		return nil, 0, err
	}
	defer resp.Body.Close()
	logger.LegacyPrintf("supplier_newapi_client", "api response provider_id=%d provider_code=%s auth_mode=%s method=%s path=%s auth_header_kind=%s newapi_user_header_set=%t http_status=%d session=%s", provider.ID, provider.Code, supplierNewAPIAuthMode(provider), method, supplierNewAPISafeLogPath(path), authHeaderKind, newAPIUserHeaderSet, resp.StatusCode, supplierNewAPISessionDebugSummary(session))
	raw, err := readSupplierSub2APIResponse(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return raw, resp.StatusCode, nil
}

func parseSupplierNewAPIAccounts(keysPayload, groupsPayload []byte) ([]SupplierProviderRemoteAccount, error) {
	var keysResp struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			Items []struct {
				ID     any    `json:"id"`
				Name   string `json:"name"`
				Group  string `json:"group"`
				Status any    `json:"status"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(keysPayload, &keysResp); err != nil {
		return nil, fmt.Errorf("decode supplier newapi accounts response: %w", err)
	}
	if !keysResp.Success {
		return nil, fmt.Errorf("supplier newapi accounts failed: %s", firstSupplierSub2APIString(keysResp.Message, "unknown error"))
	}
	_, byName, err := supplierNewAPIGroupIndexes(groupsPayload)
	if err != nil {
		return nil, err
	}
	out := make([]SupplierProviderRemoteAccount, 0, len(keysResp.Data.Items))
	unmatchedGroupCount := 0
	unmatchedGroupSamples := make([]string, 0, 5)
	for _, item := range keysResp.Data.Items {
		name := strings.TrimSpace(item.Name)
		groupName := strings.TrimSpace(item.Group)
		if name == "" {
			continue
		}
		group, ok := byName[groupName]
		if !ok {
			group, ok = byName[normalizeSupplierNewAPIGroupName(groupName)]
		}
		if !ok {
			// 密钥所属分组不在可用分组索引里（分组被停用、倍率异常或上游未返回该分组）时不能直接丢弃，
			// 否则 ReplaceAccounts 会把这条密钥当成「上游已删除」标为 inactive，密钥永远同步不进来。
			// 用归一化组名兜底分组键（与分组缺少上游 id 时的键口径一致），倍率未知按 0 记录。
			group.Key = normalizeSupplierNewAPIGroupName(groupName)
			unmatchedGroupCount++
			if len(unmatchedGroupSamples) < 5 {
				unmatchedGroupSamples = append(unmatchedGroupSamples, groupName)
			}
		}
		rawStatus := jsonString(item.Status)
		status := normalizeSupplierNewAPIKeyStatus(item.Status)
		// 身份键优先用上游 token id：New API 的 token 名可以随时改，id 不会变。
		// 过去这里直接拿 name 当 key，上游一改名行就被判成「已删除 + 新增」，
		// 绑定的本地账号随即断链（存量行由 ReplaceAccounts 的 key 迁移换成 id）。
		key := firstSupplierSub2APIString(jsonString(item.ID), name)
		out = append(out, SupplierProviderRemoteAccount{
			Key:            key,
			Name:           name,
			Status:         status,
			GroupKey:       group.Key,
			GroupName:      groupName,
			RateMultiplier: group.RateMultiplier,
			RawStatus:      rawStatus,
		})
	}
	if unmatchedGroupCount > 0 {
		logger.LegacyPrintf("supplier_newapi_client", "accounts kept with unmatched group count=%d samples=%v", unmatchedGroupCount, unmatchedGroupSamples)
	}
	return out, nil
}

func parseSupplierNewAPIGroups(payload []byte) ([]SupplierProviderRemoteGroup, error) {
	groups, _, err := supplierNewAPIGroupIndexes(payload)
	if err != nil {
		return nil, err
	}
	out := make([]SupplierProviderRemoteGroup, 0, len(groups))
	for _, group := range groups {
		out = append(out, SupplierProviderRemoteGroup{
			Key:            group.Key,
			Name:           group.Name,
			RateMultiplier: group.RateMultiplier,
			RawStatus:      group.RawStatus,
			Description:    group.Description,
		})
	}
	return out, nil
}

func supplierNewAPIGroupIndexes(payload []byte) ([]supplierNewAPIGroupInfo, map[string]supplierNewAPIGroupInfo, error) {
	var groupsResp struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    map[string]struct {
			Ratio  supplierNewAPIGroupRatio `json:"ratio"`
			ID     any                      `json:"id"`
			Status any                      `json:"status"`
			Desc   any                      `json:"desc"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &groupsResp); err != nil {
		return nil, nil, fmt.Errorf("decode supplier newapi groups response: %w", err)
	}
	if !groupsResp.Success {
		return nil, nil, fmt.Errorf("supplier newapi groups failed: %s", firstSupplierSub2APIString(groupsResp.Message, "unknown error"))
	}
	names := make([]string, 0, len(groupsResp.Data))
	for name := range groupsResp.Data {
		names = append(names, name)
	}
	sort.Strings(names)
	groups := make([]supplierNewAPIGroupInfo, 0, len(names))
	byName := make(map[string]supplierNewAPIGroupInfo, len(names)*2)
	for _, name := range names {
		item := groupsResp.Data[name]
		if strings.TrimSpace(name) == "" || !item.Ratio.valid || item.Ratio.value < 0 {
			continue
		}
		rawStatus := jsonString(item.Status)
		if !supplierProviderGroupIsActive(rawStatus) {
			continue
		}
		key := jsonString(item.ID)
		if key == "" {
			key = normalizeSupplierNewAPIGroupName(name)
		}
		group := supplierNewAPIGroupInfo{
			Key:            key,
			Name:           strings.TrimSpace(name),
			RateMultiplier: item.Ratio.value,
			RawStatus:      rawStatus,
			Description:    jsonString(item.Desc),
		}
		groups = append(groups, group)
		byName[group.Name] = group
		byName[normalizeSupplierNewAPIGroupName(group.Name)] = group
	}
	return groups, byName, nil
}

func parseSupplierNewAPINumber(payload []byte, label string) (float64, error) {
	var resp struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			Quota float64 `json:"quota"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &resp); err != nil {
		return 0, fmt.Errorf("decode supplier newapi %s response: %w", label, err)
	}
	if !resp.Success {
		return 0, fmt.Errorf("supplier newapi %s failed: %s", label, firstSupplierSub2APIString(resp.Message, "unknown error"))
	}
	return resp.Data.Quota / supplierNewAPIQuotaUnit, nil
}

func parseSupplierNewAPIRechargePage(payload []byte) (amount float64, total int, itemCount int, err error) {
	var resp struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			Total int `json:"total"`
			Items []struct {
				Type    int    `json:"type"`
				Content string `json:"content"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &resp); err != nil {
		return 0, 0, 0, fmt.Errorf("decode supplier newapi recharge response: %w", err)
	}
	if !resp.Success {
		return 0, 0, 0, fmt.Errorf("supplier newapi recharge failed: %s", firstSupplierSub2APIString(resp.Message, "unknown error"))
	}
	for _, item := range resp.Data.Items {
		if item.Type != 1 {
			continue
		}
		match := supplierNewAPIRechargeAmountPattern.FindStringSubmatch(item.Content)
		if len(match) != 2 {
			continue
		}
		value, parseErr := strconv.ParseFloat(match[1], 64)
		if parseErr != nil {
			return 0, 0, 0, fmt.Errorf("parse supplier newapi recharge amount: %w", parseErr)
		}
		if value > 0 {
			amount += value
		}
	}
	return amount, resp.Data.Total, len(resp.Data.Items), nil
}

func parseSupplierNewAPIRechargeRecords(payload []byte, start, end time.Time) ([]SupplierProviderRechargeRecord, int, int, error) {
	var resp struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			Total int `json:"total"`
			Items []struct {
				ID        json.RawMessage `json:"id"`
				CreatedAt int64           `json:"created_at"`
				Type      int             `json:"type"`
				Content   string          `json:"content"`
				RequestID string          `json:"request_id"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &resp); err != nil {
		return nil, 0, 0, fmt.Errorf("decode supplier newapi recharge response: %w", err)
	}
	if !resp.Success {
		return nil, 0, 0, fmt.Errorf("supplier newapi recharge failed: %s", firstSupplierSub2APIString(resp.Message, "unknown error"))
	}
	if start.IsZero() {
		start = time.Unix(0, 0)
	}
	if end.IsZero() {
		end = time.Now()
	}
	records := make([]SupplierProviderRechargeRecord, 0, len(resp.Data.Items))
	for _, item := range resp.Data.Items {
		if item.Type != 1 {
			continue
		}
		match := supplierNewAPIRechargeAmountPattern.FindStringSubmatch(item.Content)
		if len(match) != 2 {
			continue
		}
		amount, err := strconv.ParseFloat(match[1], 64)
		if err != nil || amount <= 0 {
			continue
		}
		occurredAt := time.Unix(item.CreatedAt, 0)
		if occurredAt.Before(start) || !occurredAt.Before(end) {
			continue
		}
		var rawID json.RawMessage = item.ID
		records = append(records, SupplierProviderRechargeRecord{
			ExternalID: supplierProviderJSONScalarText(rawID), ExternalCode: strings.TrimSpace(item.RequestID),
			RechargeType: "online", Amount: amount, Status: "success", OccurredAt: occurredAt,
			Description: strings.TrimSpace(item.Content),
			RawPayload:  mustMarshalSupplierNewAPIRechargeItem(item),
		})
	}
	return records, resp.Data.Total, len(resp.Data.Items), nil
}

func mustMarshalSupplierNewAPIRechargeItem(item any) json.RawMessage {
	raw, _ := json.Marshal(item)
	return raw
}

func supplierNewAPIEnvelopeOK(raw []byte) error {
	var resp struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return err
	}
	if resp.Success {
		return nil
	}
	return fmt.Errorf("supplier newapi request failed: %s", firstSupplierSub2APIString(resp.Message, "unknown error"))
}

func supplierNewAPIAuthFailure(status int, raw []byte, err error) bool {
	if supplierNewAPIInsufficientPrivilege(raw) || supplierProviderAuthRateLimited(status, raw) {
		return false
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return true
	}
	if supplierNewAPIBusinessAuthFailure(raw) {
		return true
	}
	if err != nil {
		return supplierNewAPIAuthPhrase(strings.ToLower(stripSupplierProviderErrorPrefixes(err.Error())))
	}
	return false
}

func supplierNewAPILoginAuthFailure(status int, raw []byte, err error) bool {
	if supplierNewAPIInsufficientPrivilege(raw) || supplierProviderAuthRateLimited(status, raw) {
		return false
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return true
	}
	return supplierNewAPIBusinessAuthFailure(raw) || supplierNewAPIAuthPhraseFromError(err)
}

// New API 用 403 + AUTH_INSUFFICIENT_PRIVILEGE 表示"该账号无权访问此接口"，message 里同样带 Unauthorized 字样。
// 这是权限问题而非会话失效，重新登录只会在上游白建一条 30 天有效期的会话。
func supplierNewAPIInsufficientPrivilege(raw []byte) bool {
	if len(raw) == 0 {
		return false
	}
	var resp struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(resp.Code), "AUTH_INSUFFICIENT_PRIVILEGE")
}

func supplierNewAPIAuthPhraseFromError(err error) bool {
	if err == nil {
		return false
	}
	return supplierNewAPIAuthPhrase(strings.ToLower(stripSupplierProviderErrorPrefixes(err.Error())))
}

func supplierNewAPIBusinessAuthFailure(raw []byte) bool {
	if len(raw) == 0 {
		return false
	}
	var resp struct {
		Message string `json:"message"`
		Error   string `json:"error"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return false
	}
	return supplierNewAPIAuthPhrase(strings.ToLower(resp.Message + " " + resp.Error))
}

func supplierNewAPIAuthPhrase(text string) bool {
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

func supplierNewAPIUsageCostURL(path string, day time.Time) string {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("Asia/Shanghai", 8*60*60)
	}
	localDay := day.In(loc)
	start := time.Date(localDay.Year(), localDay.Month(), localDay.Day(), 0, 0, 0, 0, loc)
	end := start.Add(24 * time.Hour).Add(-time.Second)
	startText := strconv.FormatInt(start.Unix(), 10)
	endText := strconv.FormatInt(end.Unix(), 10)
	out := strings.TrimSpace(path)
	out = strings.ReplaceAll(out, "{start_timestamp}", startText)
	out = strings.ReplaceAll(out, "{end_timestamp}", endText)
	parsed, err := url.Parse(out)
	if err != nil {
		return out
	}
	query := parsed.Query()
	if query.Get("start_timestamp") == "" {
		query.Set("start_timestamp", startText)
	}
	if query.Get("end_timestamp") == "" {
		query.Set("end_timestamp", endText)
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func supplierNewAPIRechargeURL(day time.Time, page, pageSize int) string {
	out := supplierNewAPIUsageCostURL(defaultSupplierNewAPIRechargeURL, day)
	parsed, err := url.Parse(out)
	if err != nil {
		return out
	}
	query := parsed.Query()
	query.Set("p", strconv.Itoa(page))
	query.Set("page_size", strconv.Itoa(pageSize))
	query.Set("type", "1")
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func supplierNewAPIRechargeRangeURL(path string, start, end time.Time, page, pageSize int) string {
	out := strings.TrimSpace(path)
	out = strings.ReplaceAll(out, "{page}", strconv.Itoa(page))
	out = strings.ReplaceAll(out, "{page_size}", strconv.Itoa(pageSize))
	out = supplierNewAPIUsageCostRangeURL(out, start, end)
	parsed, err := url.Parse(out)
	if err != nil {
		return out
	}
	query := parsed.Query()
	query.Set("p", strconv.Itoa(page))
	query.Set("page_size", strconv.Itoa(pageSize))
	query.Set("type", "1")
	if query.Get("start_timestamp") == "" {
		query.Set("start_timestamp", strconv.FormatInt(start.Unix(), 10))
	}
	if query.Get("end_timestamp") == "" {
		query.Set("end_timestamp", strconv.FormatInt(end.Unix(), 10))
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func supplierNewAPIUsageCostRangeURL(path string, start, end time.Time) string {
	out := strings.TrimSpace(path)
	out = strings.ReplaceAll(out, "{start_timestamp}", strconv.FormatInt(start.Unix(), 10))
	out = strings.ReplaceAll(out, "{end_timestamp}", strconv.FormatInt(end.Unix(), 10))
	return out
}

func supplierNewAPIGroupsPath(provider *SupplierProvider) string {
	return firstSupplierSub2APIString(provider.AvailableGroupsURL, provider.GroupsURL, defaultSupplierNewAPIGroupsPath)
}

func supplierNewAPIAccountsPath(provider *SupplierProvider) string {
	path := defaultSupplierNewAPIKeysPath
	if provider != nil {
		path = firstSupplierSub2APIString(provider.APIKeysURL, defaultSupplierNewAPIKeysPath)
	}
	// 默认分页：上游 /api/token/ 是分页接口，缺省 size 时各实现的默认值不一 —— 实测北鲲按 10 截断，
	// 第 11 个之后的密钥永远同步不到，而 FetchAccounts 只 GET 一次、不会翻页；
	// 更糟的是被挤出窗口的老密钥会被 ReplaceAccounts 当成「上游已删除」标成 inactive。
	// 取 100 与项目内 /api/v1/keys?page=1&page_size=100 的既有口径对齐。
	// ⚠️ 这只是单次请求的上限：上游密钥超过 100 个时仍需把 FetchAccounts 改成分页循环。
	return supplierNewAPIPathWithDefaultQuery(path,
		supplierNewAPIQueryDefault{key: "p", value: "1"},
		supplierNewAPIQueryDefault{key: "size", value: "100"},
	)
}

type supplierNewAPIQueryDefault struct {
	key   string
	value string
}

func supplierNewAPIPathWithDefaultQuery(path string, defaults ...supplierNewAPIQueryDefault) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return path
	}
	parsed, err := url.Parse(path)
	if err != nil {
		return path
	}
	query := parsed.Query()
	changed := false
	for _, item := range defaults {
		key := strings.TrimSpace(item.key)
		if key == "" || query.Get(key) != "" {
			continue
		}
		query.Set(key, item.value)
		changed = true
	}
	if !changed {
		return path
	}
	parsed.RawQuery = query.Encode()
	parsed.ForceQuery = false
	return parsed.String()
}

func normalizeSupplierNewAPIGroupName(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(name)), " "))
}

func supplierNewAPISessionKey(provider *SupplierProvider) string {
	if provider == nil {
		return ""
	}
	if provider.ID > 0 {
		return strconv.FormatInt(provider.ID, 10)
	}
	return strings.TrimSpace(provider.Code)
}

func supplierNewAPICookieValue(cookieHeader, name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	for _, part := range strings.Split(cookieHeader, ";") {
		parts := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[0]) != name {
			continue
		}
		if value := strings.TrimSpace(parts[1]); value != "" {
			return value
		}
	}
	return ""
}

func supplierNewAPICookieValueFromCookies(cookies []*http.Cookie, name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	value := ""
	for _, cookie := range cookies {
		if cookie == nil || strings.TrimSpace(cookie.Name) != name {
			continue
		}
		if supplierNewAPICookieDeleted(cookie) {
			value = ""
			continue
		}
		if candidate := strings.TrimSpace(cookie.Value); candidate != "" {
			value = candidate
		}
	}
	return value
}

func supplierNewAPICookieHeaderWithout(cookieHeader, excludedName string) string {
	excludedName = strings.TrimSpace(excludedName)
	parts := make([]string, 0)
	for _, rawPart := range strings.Split(cookieHeader, ";") {
		part := strings.TrimSpace(rawPart)
		if part == "" {
			continue
		}
		nameParts := strings.SplitN(part, "=", 2)
		if excludedName != "" && len(nameParts) == 2 && strings.TrimSpace(nameParts[0]) == excludedName {
			continue
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, "; ")
}

func supplierNewAPICookiesHeaderExcept(cookies []*http.Cookie, excludedName string) string {
	excludedName = strings.TrimSpace(excludedName)
	type cookiePart struct {
		name  string
		value string
	}
	parts := make([]cookiePart, 0, len(cookies))
	positions := make(map[string]int, len(cookies))
	for _, cookie := range cookies {
		if cookie == nil {
			continue
		}
		name := strings.TrimSpace(cookie.Name)
		if name == "" || name == excludedName {
			continue
		}
		if idx, ok := positions[name]; ok && supplierNewAPICookieDeleted(cookie) {
			parts[idx] = cookiePart{}
			delete(positions, name)
			continue
		} else if supplierNewAPICookieDeleted(cookie) {
			continue
		} else if ok {
			parts[idx] = cookiePart{name: name, value: cookie.Value}
			continue
		}
		positions[name] = len(parts)
		parts = append(parts, cookiePart{name: name, value: cookie.Value})
	}
	texts := make([]string, 0, len(parts))
	for _, part := range parts {
		if part.name == "" {
			continue
		}
		texts = append(texts, part.name+"="+part.value)
	}
	return strings.Join(texts, "; ")
}

func supplierNewAPICookieDeleted(cookie *http.Cookie) bool {
	if cookie == nil {
		return false
	}
	if cookie.MaxAge < 0 {
		return true
	}
	return !cookie.Expires.IsZero() && cookie.Expires.Before(time.Now())
}

func supplierNewAPICookieNames(cookies []*http.Cookie) []string {
	names := make([]string, 0, len(cookies))
	for _, cookie := range cookies {
		if cookie == nil || strings.TrimSpace(cookie.Name) == "" {
			continue
		}
		name := strings.TrimSpace(cookie.Name)
		if supplierNewAPICookieDeleted(cookie) {
			name += ":deleted"
		}
		names = append(names, name)
	}
	return names
}

func supplierNewAPISafeLogPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	parsed, err := url.Parse(path)
	if err != nil {
		if idx := strings.Index(path, "?"); idx >= 0 {
			return path[:idx] + "?[redacted]"
		}
		return path
	}
	if parsed.RawQuery == "" && !parsed.ForceQuery {
		return path
	}
	query := parsed.Query()
	safeParts := make([]string, 0, 2)
	for _, key := range []string{"p", "size"} {
		if value := strings.TrimSpace(query.Get(key)); value != "" {
			safeParts = append(safeParts, url.QueryEscape(key)+"="+url.QueryEscape(value))
		}
	}
	redacted := false
	for key := range query {
		if key != "p" && key != "size" {
			redacted = true
			break
		}
	}
	parsed.RawQuery = ""
	parsed.ForceQuery = false
	base := parsed.String()
	if len(safeParts) == 0 {
		return base + "?[redacted]"
	}
	if redacted {
		return base + "?" + strings.Join(safeParts, "&") + "&[redacted]"
	}
	return base + "?" + strings.Join(safeParts, "&")
}
func supplierNewAPICookiesHeader(cookies []*http.Cookie) string {
	return supplierNewAPICookiesHeaderExcept(cookies, "")
}

func supplierNewAPIHasSessionAuth(session supplierNewAPISession) bool {
	return strings.TrimSpace(session.AccessToken) != "" || strings.TrimSpace(session.CookieHeader) != "" || strings.TrimSpace(session.RefreshToken) != ""
}

func (c *SupplierNewAPIClient) recordEndpointResult(providerID int64, scope string, result SupplierProviderEndpointResult) {
	c.endpointResultMu.Lock()
	defer c.endpointResultMu.Unlock()
	c.endpointResults[supplierSub2APIEndpointResultKey(providerID, scope)] = result
}

func (c *SupplierNewAPIClient) updateEndpointError(providerID int64, scope string, err error) {
	c.endpointResultMu.Lock()
	defer c.endpointResultMu.Unlock()
	key := supplierSub2APIEndpointResultKey(providerID, scope)
	result := c.endpointResults[key]
	result.Error = supplierSub2APIErrorText(err)
	c.endpointResults[key] = result
}

func (c *SupplierNewAPIClient) annotateEndpointParse(providerID int64, scope string, parsed any, parseErr error) {
	c.endpointResultMu.Lock()
	defer c.endpointResultMu.Unlock()
	key := supplierSub2APIEndpointResultKey(providerID, scope)
	result := c.endpointResults[key]
	if parseErr != nil {
		result.ParseError = parseErr.Error()
	} else if parsed != nil {
		raw, _ := json.Marshal(parsed)
		result.ParsedSummary = string(raw)
	}
	c.endpointResults[key] = result
}

func supplierNewAPIParsedDiagnostic(scope string, raw []byte, provider *SupplierProvider) (any, string) {
	switch scope {
	case SupplierSyncScopeAccounts:
		items, err := parseSupplierNewAPIAccountDiagnostic(raw)
		if err != nil {
			return nil, err.Error()
		}
		return map[string]any{"count": len(items), "items": items}, ""
	case SupplierSyncScopeGroups:
		items, err := parseSupplierNewAPIGroups(raw)
		if err != nil {
			return nil, err.Error()
		}
		return map[string]any{"count": len(items), "items": items}, ""
	case SupplierSyncScopeBalance:
		value, err := parseSupplierNewAPINumber(raw, "balance")
		if err != nil {
			return nil, err.Error()
		}
		return map[string]any{"balance": value}, ""
	case SupplierSyncScopeCost:
		value, err := parseSupplierNewAPINumber(raw, "cost")
		if err != nil {
			return nil, err.Error()
		}
		return map[string]any{"today_actual_cost": value}, ""
	default:
		return nil, "unsupported scope"
	}
}

func parseSupplierNewAPIAccountDiagnostic(payload []byte) ([]map[string]string, error) {
	var resp struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			Items []struct {
				Name  string `json:"name"`
				Group string `json:"group"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &resp); err != nil {
		return nil, fmt.Errorf("decode supplier newapi accounts response: %w", err)
	}
	if !resp.Success {
		return nil, fmt.Errorf("supplier newapi accounts failed: %s", firstSupplierSub2APIString(resp.Message, "unknown error"))
	}
	items := make([]map[string]string, 0, len(resp.Data.Items))
	for _, item := range resp.Data.Items {
		name := strings.TrimSpace(item.Name)
		group := strings.TrimSpace(item.Group)
		if name == "" && group == "" {
			continue
		}
		items = append(items, map[string]string{"name": name, "group": group})
	}
	return items, nil
}

func supplierNewAPIAppendQuery(path, key, value string) string {
	path = strings.TrimSpace(path)
	if path == "" || strings.TrimSpace(key) == "" {
		return path
	}
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + url.QueryEscape(key) + "=" + url.QueryEscape(value)
}
