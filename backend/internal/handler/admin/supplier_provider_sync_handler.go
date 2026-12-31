package admin

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/geminicli"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/xai"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type SupplierProviderSyncServicePort interface {
	SyncAccounts(ctx context.Context, providerID int64, trigger string) (service.SupplierProviderSyncResult, error)
	SyncGroups(ctx context.Context, providerID int64, trigger string) (service.SupplierProviderSyncResult, error)
	SyncBalance(ctx context.Context, providerID int64, trigger string) (service.SupplierProviderSyncResult, error)
	SyncCost(ctx context.Context, providerID int64, day time.Time, trigger string) (service.SupplierProviderSyncResult, error)
	SyncGroupCost(ctx context.Context, providerID int64, day time.Time, trigger string) (service.SupplierProviderSyncResult, error)
	// ListAccountCosts / ListAccountCostAlertEvents 供账号成本明细页查询历史与超额事件。
	ListAccountCosts(ctx context.Context, params service.SupplierAccountCostListParams) (service.SupplierAccountCostListResult, error)
	ListAccountCostAlertEvents(ctx context.Context, params service.SupplierAccountCostAlertListParams) (service.SupplierAccountCostAlertListResult, error)
	// ListAccountCostAttribution 供「上游花费诊断」页面查询单日花费去向。
	ListAccountCostAttribution(ctx context.Context, params service.SupplierAccountCostAttributionParams) (service.SupplierAccountCostAttributionResult, error)
	BackfillCosts(ctx context.Context, startDate, endDate string, providerID int64, trigger string) (service.SupplierProviderCostBackfillResult, error)
	SyncAll(ctx context.Context, providerID int64, trigger string) (service.SupplierProviderSyncResult, error)
	TestEndpoint(ctx context.Context, providerID int64, scope string) (service.SupplierProviderEndpointTestResult, error)
	RefreshToken(ctx context.Context, providerID int64) (service.SupplierProviderAuthToken, error)
	Reauthenticate(ctx context.Context, providerID int64) (service.SupplierProviderAuthToken, error)
	ListSyncRuns(ctx context.Context, providerID int64, page, pageSize int) (service.SupplierProviderSyncRunListResult, error)
	GetUpstreamSessions(ctx context.Context, providerID int64) (service.SupplierProviderUpstreamSessionsResult, error)
	GetUpstreamSessionDetails(ctx context.Context, providerID int64, allowLogin bool) (service.SupplierProviderUpstreamSessionDetailResult, error)
	RevokeUpstreamSessions(ctx context.Context, providerID int64) (service.SupplierProviderUpstreamSessionRevokeResult, error)
	AutoMatchMonitorTargets(ctx context.Context, providerID int64) (service.SupplierProviderMonitorAutoMatchResult, error)
}

type SupplierProviderDataRepositoryPort interface {
	ListAccounts(ctx context.Context, params service.SupplierProviderDataListParams) (service.SupplierProviderAccountListResult, error)
	IsUniqueMatchedLocalAccount(ctx context.Context, localAccountID int64) (bool, error)
	GetLocalAccountEffectivePlatform(ctx context.Context, localAccountID int64) (string, error)
	SetLocalAccountPlatformOverride(ctx context.Context, localAccountID int64, platform string) error
	ClearLocalAccountPlatformOverride(ctx context.Context, localAccountID int64) error
	ListGroups(ctx context.Context, params service.SupplierProviderDataListParams) (service.SupplierProviderGroupListResult, error)
	ListGroupHealthTrends(ctx context.Context, params service.SupplierProviderGroupHealthTrendParams) ([]service.SupplierProviderGroupHealthTrend, error)
	ListLocalGroupHealthTrends(ctx context.Context, params service.SupplierProviderGroupHealthTrendParams) ([]service.SupplierProviderGroupHealthTrend, error)
	ListMonitorTargets(ctx context.Context, params service.SupplierProviderMonitorTargetListParams) (service.SupplierProviderMonitorTargetListResult, error)
	ListBindableLocalAccounts(ctx context.Context, params service.SupplierBindableLocalAccountListParams) (service.SupplierBindableLocalAccountListResult, error)
	BindMonitorTarget(ctx context.Context, monitorTargetID, localAccountID int64) error
	UnbindMonitorTarget(ctx context.Context, monitorTargetID int64) error
	ListMappingsByLocalGroup(ctx context.Context, localGroupIDs []int64) ([]service.SupplierProviderGroup, error)
	ListGroupCosts(ctx context.Context, params service.SupplierProviderGroupCostListParams) (service.SupplierProviderGroupCostListResult, error)
	UpdateGroupMapping(ctx context.Context, groupID int64, localGroupID *int64) error
	DeleteGroup(ctx context.Context, groupID int64) error
	DeleteAccount(ctx context.Context, accountID int64) error
	UpdateAccountRemark(ctx context.Context, accountID int64, remark string) error
	SetAccountLocalMapping(ctx context.Context, accountID int64, localAccountID *int64) error
}

type SupplierProviderGroupMatcherPort interface {
	AutoMatch(ctx context.Context, providerID int64) (service.SupplierGroupAutoMatchResult, error)
	UpdateMapping(ctx context.Context, groupID int64, localGroupID *int64) error
	SetIgnored(ctx context.Context, groupID int64, ignored bool) (service.SupplierGroupAutoMatchResult, error)
	ResolveNameChange(ctx context.Context, groupID int64, action string) error
}

type SupplierGroupGuardPort interface {
	SetManualGuard(ctx context.Context, groupID int64, selected bool) error
	SetRateGuardEnabled(ctx context.Context, groupID int64, enabled bool) error
}

// SupplierCustomPlatformResolver 仅负责校验启用的自定义平台，保持处理器对完整服务接口的最小依赖。
type SupplierCustomPlatformResolver interface {
	ResolveEnabled(ctx context.Context, code string) (*service.CustomPlatform, error)
}

// SupplierLocalAccountReaderPort 仅暴露按 ID 批量读取本地账号的能力，
// 用于会话数告警时读取匹配账号的 max_sessions / 空闲超时等配置。
type SupplierLocalAccountReaderPort interface {
	GetByIDs(ctx context.Context, ids []int64) ([]*service.Account, error)
}

// SupplierAccountMaintenancePort 仅暴露供应商账号页的行级与批量维护动作。
type SupplierAccountMaintenancePort interface {
	SyncAccountRemark(ctx context.Context, accountID int64) (service.SupplierAccountRemarkSyncResult, error)
	BatchSyncAccountRemark(ctx context.Context, accountIDs []int64) (service.SupplierAccountRemarkBatchSyncResult, error)
	CreateLocalAccount(ctx context.Context, accountID int64, preferredPlatform ...string) (service.SupplierLocalAccountCreateResult, error)
}

type SupplierProviderSyncHandler struct {
	syncService            SupplierProviderSyncServicePort
	dataRepo               SupplierProviderDataRepositoryPort
	groupMatcher           SupplierProviderGroupMatcherPort
	groupGuard             SupplierGroupGuardPort
	customPlatformResolver SupplierCustomPlatformResolver
	groupPlatformOverride  service.MonitorGroupPlatformOverrideService
	sessionLimitCache      service.SessionLimitCache
	localAccountReader     SupplierLocalAccountReaderPort
	accountMaintenance     SupplierAccountMaintenancePort
}

func (h *SupplierProviderSyncHandler) SetGroupGuard(guard SupplierGroupGuardPort) {
	if h != nil {
		h.groupGuard = guard
	}
}

func (h *SupplierProviderSyncHandler) SetGroupMatcher(matcher SupplierProviderGroupMatcherPort) {
	if h != nil {
		h.groupMatcher = matcher
	}
}

func (h *SupplierProviderSyncHandler) SetCustomPlatformResolver(resolver SupplierCustomPlatformResolver) {
	if h != nil {
		h.customPlatformResolver = resolver
	}
}

func (h *SupplierProviderSyncHandler) SetGroupPlatformOverrideService(overrideService service.MonitorGroupPlatformOverrideService) {
	if h != nil {
		h.groupPlatformOverride = overrideService
	}
}

// SetSessionEnrichment 注入会话数告警所需的本地账号读取器与会话缓存；
// 二者缺一时列表接口不补充会话字段，保持其它调用方零依赖。
func (h *SupplierProviderSyncHandler) SetSessionEnrichment(cache service.SessionLimitCache, reader SupplierLocalAccountReaderPort) {
	if h != nil {
		h.sessionLimitCache = cache
		h.localAccountReader = reader
	}
}

func (h *SupplierProviderSyncHandler) SetAccountMaintenance(maintenance SupplierAccountMaintenancePort) {
	if h != nil {
		h.accountMaintenance = maintenance
	}
}

func NewSupplierProviderSyncHandler(syncService SupplierProviderSyncServicePort, dataRepo SupplierProviderDataRepositoryPort) *SupplierProviderSyncHandler {
	return &SupplierProviderSyncHandler{syncService: syncService, dataRepo: dataRepo}
}

func (h *SupplierProviderSyncHandler) SyncAccounts(c *gin.Context) {
	h.sync(c, func(ctx context.Context, id int64) (service.SupplierProviderSyncResult, error) {
		return h.syncService.SyncAccounts(ctx, id, service.SupplierSyncTriggerManual)
	})
}

func (h *SupplierProviderSyncHandler) SyncGroups(c *gin.Context) {
	h.sync(c, func(ctx context.Context, id int64) (service.SupplierProviderSyncResult, error) {
		return h.syncService.SyncGroups(ctx, id, service.SupplierSyncTriggerManual)
	})
}

func (h *SupplierProviderSyncHandler) SyncBalance(c *gin.Context) {
	h.sync(c, func(ctx context.Context, id int64) (service.SupplierProviderSyncResult, error) {
		return h.syncService.SyncBalance(ctx, id, service.SupplierSyncTriggerManual)
	})
}

func (h *SupplierProviderSyncHandler) SyncCost(c *gin.Context) {
	day, ok := supplierSyncCostDay(c.Query("date"))
	if !ok {
		response.ErrorFrom(c, badRequest("成本日期无效，需为 YYYY-MM-DD"))
		return
	}
	h.sync(c, func(ctx context.Context, id int64) (service.SupplierProviderSyncResult, error) {
		return h.syncService.SyncCost(ctx, id, day, service.SupplierSyncTriggerManual)
	})
}

// SyncGroupCost 手动拉取指定供应商指定统计日的分组花费明细。
func (h *SupplierProviderSyncHandler) SyncGroupCost(c *gin.Context) {
	day, ok := supplierSyncCostDay(c.Query("date"))
	if !ok {
		response.ErrorFrom(c, badRequest("分组花费日期无效，需为 YYYY-MM-DD"))
		return
	}
	h.sync(c, func(ctx context.Context, id int64) (service.SupplierProviderSyncResult, error) {
		return h.syncService.SyncGroupCost(ctx, id, day, service.SupplierSyncTriggerManual)
	})
}

// ListGroupCosts 返回指定供应商某统计日的分组花费明细与本地花费对比。
//
// only_unmatched=true 只返回「上游有花费但本地未映射」的分组，
// 是排查「本地该分组没有消费、上游却在扣费」最快的入口。
func (h *SupplierProviderSyncHandler) ListGroupCosts(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.ErrorFrom(c, infraerrors.BadRequest("INVALID_PROVIDER_ID", "供应商 ID 无效"))
		return
	}
	params := service.SupplierProviderGroupCostListParams{
		ProviderID:    id,
		OnlyUnmatched: strings.EqualFold(strings.TrimSpace(c.Query("only_unmatched")), "true"),
	}
	if raw := strings.TrimSpace(c.Query("date")); raw != "" {
		day, ok := supplierSyncCostDay(raw)
		if !ok {
			response.ErrorFrom(c, badRequest("分组花费日期无效，需为 YYYY-MM-DD"))
			return
		}
		params.StatDate = day
	}
	result, err := h.dataRepo.ListGroupCosts(c.Request.Context(), params)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *SupplierProviderSyncHandler) BackfillCosts(c *gin.Context) {
	var body struct {
		StartDate  string `json:"start_date"`
		EndDate    string `json:"end_date"`
		ProviderID int64  `json:"provider_id"`
	}
	// 同时支持 JSON body 与 query，便于前端简单调用。
	_ = c.ShouldBindJSON(&body)
	if strings.TrimSpace(body.StartDate) == "" {
		body.StartDate = strings.TrimSpace(c.Query("start_date"))
	}
	if strings.TrimSpace(body.EndDate) == "" {
		body.EndDate = strings.TrimSpace(c.Query("end_date"))
	}
	if body.ProviderID == 0 {
		if raw := strings.TrimSpace(c.Query("provider_id")); raw != "" {
			parsed, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || parsed < 0 {
				response.ErrorFrom(c, infraerrors.BadRequest("INVALID_COST_BACKFILL_PROVIDER", "provider_id must be a non-negative integer"))
				return
			}
			body.ProviderID = parsed
		}
	}
	if strings.TrimSpace(body.StartDate) == "" || strings.TrimSpace(body.EndDate) == "" {
		response.ErrorFrom(c, infraerrors.BadRequest("INVALID_COST_BACKFILL_RANGE", "start_date and end_date are both required"))
		return
	}

	result, err := h.syncService.BackfillCosts(c.Request.Context(), body.StartDate, body.EndDate, body.ProviderID, service.SupplierSyncTriggerManual)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *SupplierProviderSyncHandler) SyncAll(c *gin.Context) {
	h.sync(c, func(ctx context.Context, id int64) (service.SupplierProviderSyncResult, error) {
		return h.syncService.SyncAll(ctx, id, service.SupplierSyncTriggerManual)
	})
}

func (h *SupplierProviderSyncHandler) SyncAccountsStream(c *gin.Context) {
	h.syncStream(c, func(ctx context.Context, id int64) (service.SupplierProviderSyncResult, error) {
		return h.syncService.SyncAccounts(ctx, id, service.SupplierSyncTriggerManual)
	})
}

func (h *SupplierProviderSyncHandler) SyncGroupsStream(c *gin.Context) {
	h.syncStream(c, func(ctx context.Context, id int64) (service.SupplierProviderSyncResult, error) {
		return h.syncService.SyncGroups(ctx, id, service.SupplierSyncTriggerManual)
	})
}

func (h *SupplierProviderSyncHandler) SyncBalanceStream(c *gin.Context) {
	h.syncStream(c, func(ctx context.Context, id int64) (service.SupplierProviderSyncResult, error) {
		return h.syncService.SyncBalance(ctx, id, service.SupplierSyncTriggerManual)
	})
}

func (h *SupplierProviderSyncHandler) SyncCostStream(c *gin.Context) {
	day, ok := supplierSyncCostDay(c.Query("date"))
	if !ok {
		response.ErrorFrom(c, badRequest("成本日期无效，需为 YYYY-MM-DD"))
		return
	}
	h.syncStream(c, func(ctx context.Context, id int64) (service.SupplierProviderSyncResult, error) {
		return h.syncService.SyncCost(ctx, id, day, service.SupplierSyncTriggerManual)
	})
}

func (h *SupplierProviderSyncHandler) SyncAllStream(c *gin.Context) {
	h.syncStream(c, func(ctx context.Context, id int64) (service.SupplierProviderSyncResult, error) {
		return h.syncService.SyncAll(ctx, id, service.SupplierSyncTriggerManual)
	})
}

func (h *SupplierProviderSyncHandler) TestEndpoint(c *gin.Context) {
	id, ok := parseSupplierProviderID(c)
	if !ok {
		return
	}
	scope := strings.TrimSpace(c.Param("scope"))
	if !supplierProviderTestScopeAllowed(scope) {
		response.ErrorFrom(c, badRequest("不支持的测试接口"))
		return
	}
	result, err := h.syncService.TestEndpoint(c.Request.Context(), id, scope)
	if err != nil {
		if message := strings.TrimSpace(result.Error); message != "" {
			err = infraerrors.InternalServer("SUPPLIER_PROVIDER_ENDPOINT_TEST_FAILED", message)
		}
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *SupplierProviderSyncHandler) sync(c *gin.Context, fn func(context.Context, int64) (service.SupplierProviderSyncResult, error)) {
	id, ok := parseSupplierProviderID(c)
	if !ok {
		return
	}
	result, err := fn(c.Request.Context(), id)
	if err != nil {
		if message := strings.TrimSpace(result.Message); message != "" {
			err = infraerrors.InternalServer("SUPPLIER_PROVIDER_SYNC_FAILED", message)
		}
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *SupplierProviderSyncHandler) syncStream(c *gin.Context, fn func(context.Context, int64) (service.SupplierProviderSyncResult, error)) {
	id, ok := parseSupplierProviderID(c)
	if !ok {
		return
	}
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		response.ErrorFrom(c, badRequest("当前响应不支持同步进度流"))
		return
	}

	c.Header("Content-Type", "text/event-stream; charset=utf-8")
	c.Header("Cache-Control", "no-cache, no-transform")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	streamCtx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()
	stream := newSupplierSyncProgressStream(c.Writer, flusher, streamCtx.Done(), cancel)
	ctx := service.WithSupplierSyncProgressObserver(streamCtx, stream.write)
	result, err := fn(ctx, id)
	if err != nil {
		terminalErr := err
		if message := strings.TrimSpace(result.Message); message != "" {
			terminalErr = errors.New(message)
		} else if errors.Is(err, service.ErrSupplierProviderDisabled) {
			terminalErr = errors.New("供应商已停用，请先启用后再同步")
		}
		service.SupplierSyncProgressFail(ctx, service.SupplierSyncProgressStageError, terminalErr)
		return
	}
	if result.Status == service.SupplierSyncStatusSuccess {
		service.SupplierSyncProgressOK(ctx, service.SupplierSyncProgressStageDone, result.Message)
		return
	}
	service.SupplierSyncProgressFail(ctx, service.SupplierSyncProgressStageDone, errors.New(result.Message))
}

type supplierSyncProgressStream struct {
	writer      io.Writer
	flusher     http.Flusher
	requestDone <-chan struct{}
	cancel      context.CancelFunc
	mu          sync.Mutex
	closed      bool
}

func newSupplierSyncProgressStream(writer io.Writer, flusher http.Flusher, requestDone <-chan struct{}, cancel context.CancelFunc) *supplierSyncProgressStream {
	return &supplierSyncProgressStream{
		writer:      writer,
		flusher:     flusher,
		requestDone: requestDone,
		cancel:      cancel,
	}
}

func (s *supplierSyncProgressStream) closeLocked() {
	if s.closed {
		return
	}
	s.closed = true
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *supplierSyncProgressStream) write(event service.SupplierSyncProgressEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	if s.requestDone != nil {
		select {
		case <-s.requestDone:
			s.closeLocked()
			return
		default:
		}
	}
	payload, err := json.Marshal(event)
	if err != nil {
		s.closeLocked()
		return
	}
	if _, err := io.WriteString(s.writer, "data: "); err != nil {
		s.closeLocked()
		return
	}
	if _, err := s.writer.Write(payload); err != nil {
		s.closeLocked()
		return
	}
	if _, err := io.WriteString(s.writer, "\n\n"); err != nil {
		s.closeLocked()
		return
	}
	s.flusher.Flush()
}

func (h *SupplierProviderSyncHandler) ListAccounts(c *gin.Context) {
	page, pageSize := response.ParsePagination(c)
	if pageSize > supplierProviderMaxPageSize {
		pageSize = supplierProviderMaxPageSize
	}
	result, err := h.dataRepo.ListAccounts(c.Request.Context(), service.SupplierProviderDataListParams{
		ProviderID: parseOptionalInt64(c.Query("provider_id")),
		GroupID:    parseOptionalInt64(c.Query("group_id")),
		Active:     parseSupplierProviderEnabled(c.Query("active")),
		Status:     strings.TrimSpace(c.Query("status")),
		Search:     strings.TrimSpace(c.Query("search")),
		Platform:   strings.TrimSpace(c.Query("platform")),
		Models:     parseSupplierProviderModelFilters(c),
		SortBy:     strings.TrimSpace(c.Query("sort_by")),
		SortOrder:  strings.TrimSpace(c.Query("sort_order")),
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	h.enrichSessionUsage(c.Request.Context(), &result)
	response.Success(c, result)
}

// enrichSessionUsage 为已匹配唯一本地账号的行补充「会话数上限 / 当前活跃会话数」，
// 仅覆盖 Anthropic OAuth/SetupToken 且配置了 max_sessions 的账号，供前端做会话数告警。
func (h *SupplierProviderSyncHandler) enrichSessionUsage(ctx context.Context, result *service.SupplierProviderAccountListResult) {
	if h == nil || h.sessionLimitCache == nil || h.localAccountReader == nil || result == nil || len(result.Items) == 0 {
		return
	}

	idSet := make(map[int64]struct{})
	for i := range result.Items {
		if id := result.Items[i].LocalAccountID; id != nil && *id > 0 {
			idSet[*id] = struct{}{}
		}
	}
	if len(idSet) == 0 {
		return
	}
	ids := make([]int64, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}

	accounts, err := h.localAccountReader.GetByIDs(ctx, ids)
	if err != nil {
		return
	}

	maxSessions := make(map[int64]int, len(accounts))
	idleTimeouts := make(map[int64]time.Duration, len(accounts))
	sessionIDs := make([]int64, 0, len(accounts))
	for _, account := range accounts {
		if account == nil || !account.IsAnthropicOAuthOrSetupToken() {
			continue
		}
		limit := account.GetMaxSessions()
		if limit <= 0 {
			continue
		}
		maxSessions[account.ID] = limit
		idleTimeouts[account.ID] = time.Duration(account.GetSessionIdleTimeoutMinutes()) * time.Minute
		sessionIDs = append(sessionIDs, account.ID)
	}
	if len(sessionIDs) == 0 {
		return
	}

	activeSessions, err := h.sessionLimitCache.GetActiveSessionCountBatch(ctx, sessionIDs, idleTimeouts)
	if err != nil {
		return
	}

	for i := range result.Items {
		id := result.Items[i].LocalAccountID
		if id == nil {
			continue
		}
		limit, ok := maxSessions[*id]
		if !ok {
			continue
		}
		result.Items[i].LocalAccountMaxSessions = limit
		if count, ok := activeSessions[*id]; ok {
			value := count
			result.Items[i].LocalAccountActiveSessions = &value
		}
	}
}

func (h *SupplierProviderSyncHandler) ListMonitorTargets(c *gin.Context) {
	page, pageSize := response.ParsePagination(c)
	if pageSize > supplierProviderMaxPageSize {
		pageSize = supplierProviderMaxPageSize
	}
	result, err := h.dataRepo.ListMonitorTargets(c.Request.Context(), service.SupplierProviderMonitorTargetListParams{
		ProviderID: parseOptionalInt64(c.Query("provider_id")),
		Active:     parseSupplierProviderEnabled(c.Query("active")),
		Search:     strings.TrimSpace(c.Query("search")),
		Sort:       strings.TrimSpace(c.Query("sort")),
		Order:      strings.TrimSpace(c.Query("order")),
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *SupplierProviderSyncHandler) ListBindableLocalAccounts(c *gin.Context) {
	page, pageSize := response.ParsePagination(c)
	if pageSize > supplierProviderMaxPageSize {
		pageSize = supplierProviderMaxPageSize
	}
	result, err := h.dataRepo.ListBindableLocalAccounts(c.Request.Context(), service.SupplierBindableLocalAccountListParams{
		ProviderID: parseOptionalInt64(c.Query("provider_id")),
		Platform:   strings.TrimSpace(c.Query("platform")),
		Search:     strings.TrimSpace(c.Query("search")),
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *SupplierProviderSyncHandler) BindMonitorTarget(c *gin.Context) {
	monitorTargetID, ok := parseSupplierMonitorTargetID(c)
	if !ok {
		return
	}
	var input struct {
		LocalAccountID int64 `json:"local_account_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.LocalAccountID <= 0 {
		response.ErrorFrom(c, badRequest("本地账号 ID 无效"))
		return
	}
	if err := h.dataRepo.BindMonitorTarget(c.Request.Context(), monitorTargetID, input.LocalAccountID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"monitor_target_id": monitorTargetID, "local_account_id": input.LocalAccountID})
}

func (h *SupplierProviderSyncHandler) AutoMatchMonitorTargets(c *gin.Context) {
	result, err := h.syncService.AutoMatchMonitorTargets(c.Request.Context(), parseOptionalInt64(c.Query("provider_id")))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *SupplierProviderSyncHandler) UnbindMonitorTarget(c *gin.Context) {
	monitorTargetID, ok := parseSupplierMonitorTargetID(c)
	if !ok {
		return
	}
	if err := h.dataRepo.UnbindMonitorTarget(c.Request.Context(), monitorTargetID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"monitor_target_id": monitorTargetID})
}

type supplierLocalAccountPlatformOverrideRequest struct {
	Platform string `json:"platform"`
}

type supplierLocalGroupPlatformOverrideRequest struct {
	Platform string `json:"platform"`
}

type supplierLocalAccountHealthGuardModel struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
}

func (h *SupplierProviderSyncHandler) ListLocalAccountHealthGuardModels(c *gin.Context) {
	localAccountID, ok := parseSupplierLocalAccountID(c)
	if !ok {
		return
	}
	matched, err := h.dataRepo.IsUniqueMatchedLocalAccount(c.Request.Context(), localAccountID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if !matched {
		response.ErrorFrom(c, badRequest("本地账号不属于供应商模块的唯一匹配账号"))
		return
	}
	platform, err := h.dataRepo.GetLocalAccountEffectivePlatform(c.Request.Context(), localAccountID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	models, supported := supplierLocalAccountHealthGuardModels(platform)
	if !supported && h.customPlatformResolver != nil {
		_, resolveErr := h.customPlatformResolver.ResolveEnabled(c.Request.Context(), strings.ToLower(strings.TrimSpace(platform)))
		supported = resolveErr == nil
	}
	if !supported {
		response.ErrorFrom(c, badRequest("业务平台无效"))
		return
	}
	if models == nil {
		models = make([]supplierLocalAccountHealthGuardModel, 0)
	}
	response.Success(c, models)
}

func supplierLocalAccountHealthGuardModels(platform string) ([]supplierLocalAccountHealthGuardModel, bool) {
	models := make([]supplierLocalAccountHealthGuardModel, 0)
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case service.PlatformOpenAI:
		for _, model := range openai.DefaultModels {
			models = append(models, supplierLocalAccountHealthGuardModel{ID: model.ID, DisplayName: model.DisplayName})
		}
	case service.PlatformAnthropic:
		for _, model := range claude.DefaultModels {
			models = append(models, supplierLocalAccountHealthGuardModel{ID: model.ID, DisplayName: model.DisplayName})
		}
	case service.PlatformGemini:
		for _, model := range geminicli.DefaultModels {
			models = append(models, supplierLocalAccountHealthGuardModel{ID: model.ID, DisplayName: model.DisplayName})
		}
	case service.PlatformAntigravity:
		for _, model := range antigravity.DefaultModels() {
			models = append(models, supplierLocalAccountHealthGuardModel{ID: model.ID, DisplayName: model.DisplayName})
		}
	case service.PlatformGrok:
		for _, model := range xai.DefaultModels() {
			models = append(models, supplierLocalAccountHealthGuardModel{ID: model.ID, DisplayName: model.DisplayName})
		}
	default:
		return nil, false
	}
	return models, true
}

func (h *SupplierProviderSyncHandler) SetLocalAccountPlatformOverride(c *gin.Context) {
	localAccountID, ok := parseSupplierLocalAccountID(c)
	if !ok {
		return
	}
	var req supplierLocalAccountPlatformOverrideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorFrom(c, badRequest("业务平台参数无效"))
		return
	}
	platform := strings.ToLower(strings.TrimSpace(req.Platform))
	if !h.isAllowedBusinessPlatform(c.Request.Context(), platform) {
		response.ErrorFrom(c, badRequest("业务平台无效"))
		return
	}
	matched, err := h.dataRepo.IsUniqueMatchedLocalAccount(c.Request.Context(), localAccountID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if !matched {
		response.ErrorFrom(c, badRequest("本地账号不属于供应商模块的唯一匹配账号"))
		return
	}
	if err := h.dataRepo.SetLocalAccountPlatformOverride(c.Request.Context(), localAccountID, platform); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"local_account_id": localAccountID, "platform_override": platform})
}

func (h *SupplierProviderSyncHandler) isAllowedBusinessPlatform(ctx context.Context, platform string) bool {
	if service.IsAllowedQuotaPlatform(platform) {
		return true
	}
	if h == nil || h.customPlatformResolver == nil {
		return false
	}
	_, err := h.customPlatformResolver.ResolveEnabled(ctx, platform)
	return err == nil
}

func (h *SupplierProviderSyncHandler) ClearLocalAccountPlatformOverride(c *gin.Context) {
	localAccountID, ok := parseSupplierLocalAccountID(c)
	if !ok {
		return
	}
	matched, err := h.dataRepo.IsUniqueMatchedLocalAccount(c.Request.Context(), localAccountID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if !matched {
		response.ErrorFrom(c, badRequest("本地账号不属于供应商模块的唯一匹配账号"))
		return
	}
	if err := h.dataRepo.ClearLocalAccountPlatformOverride(c.Request.Context(), localAccountID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"local_account_id": localAccountID, "platform_override": ""})
}

func parseSupplierLocalAccountID(c *gin.Context) (int64, bool) {
	rawID := strings.TrimSpace(c.Param("local_account_id"))
	if rawID == "" {
		rawID = strings.TrimSpace(c.Param("id"))
	}
	localAccountID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || localAccountID <= 0 {
		response.ErrorFrom(c, badRequest("本地账号 ID 无效"))
		return 0, false
	}
	return localAccountID, true
}

func (h *SupplierProviderSyncHandler) SetLocalGroupPlatformOverride(c *gin.Context) {
	localGroupID, ok := parseSupplierLocalGroupID(c)
	if !ok {
		return
	}
	var req supplierLocalGroupPlatformOverrideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorFrom(c, badRequest("业务平台参数无效"))
		return
	}
	platform := strings.ToLower(strings.TrimSpace(req.Platform))
	if !h.isAllowedBusinessPlatform(c.Request.Context(), platform) {
		response.ErrorFrom(c, badRequest("业务平台无效"))
		return
	}
	if !h.ensureSupplierLocalGroupMapped(c, localGroupID) {
		return
	}
	if h.groupPlatformOverride == nil {
		response.ErrorFrom(c, infraerrors.InternalServer("SUPPLIER_GROUP_PLATFORM_OVERRIDE_UNAVAILABLE", "supplier group platform override service unavailable"))
		return
	}
	if err := h.groupPlatformOverride.Set(c.Request.Context(), localGroupID, platform); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"local_group_id": localGroupID, "platform_override": platform})
}

func (h *SupplierProviderSyncHandler) ClearLocalGroupPlatformOverride(c *gin.Context) {
	localGroupID, ok := parseSupplierLocalGroupID(c)
	if !ok {
		return
	}
	if !h.ensureSupplierLocalGroupMapped(c, localGroupID) {
		return
	}
	if h.groupPlatformOverride == nil {
		response.ErrorFrom(c, infraerrors.InternalServer("SUPPLIER_GROUP_PLATFORM_OVERRIDE_UNAVAILABLE", "supplier group platform override service unavailable"))
		return
	}
	if err := h.groupPlatformOverride.Clear(c.Request.Context(), localGroupID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"local_group_id": localGroupID, "platform_override": ""})
}

func (h *SupplierProviderSyncHandler) ensureSupplierLocalGroupMapped(c *gin.Context, localGroupID int64) bool {
	mappings, err := h.dataRepo.ListMappingsByLocalGroup(c.Request.Context(), []int64{localGroupID})
	if err != nil {
		response.ErrorFrom(c, err)
		return false
	}
	if len(mappings) == 0 {
		response.ErrorFrom(c, badRequest("本地分组不属于供应商管理模块的匹配分组"))
		return false
	}
	return true
}

func parseSupplierLocalGroupID(c *gin.Context) (int64, bool) {
	rawID := strings.TrimSpace(c.Param("local_group_id"))
	if rawID == "" {
		rawID = strings.TrimSpace(c.Param("id"))
	}
	localGroupID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || localGroupID <= 0 {
		response.ErrorFrom(c, badRequest("本地分组 ID 无效"))
		return 0, false
	}
	return localGroupID, true
}

func (h *SupplierProviderSyncHandler) ListGroups(c *gin.Context) {
	page, pageSize := response.ParsePagination(c)
	if pageSize > supplierProviderMaxPageSize {
		pageSize = supplierProviderMaxPageSize
	}
	result, err := h.dataRepo.ListGroups(c.Request.Context(), service.SupplierProviderDataListParams{
		ProviderID:      parseOptionalInt64(c.Query("provider_id")),
		Active:          parseSupplierProviderEnabled(c.Query("active")),
		ProviderEnabled: parseSupplierProviderEnabled(c.Query("provider_enabled")),
		KeyStatus:       strings.TrimSpace(c.Query("key_status")),
		Search:          strings.TrimSpace(c.Query("search")),
		Platform:        strings.TrimSpace(c.Query("platform")),
		MatchStatus:     strings.TrimSpace(c.Query("match_status")),
		RateStatus:      strings.TrimSpace(c.Query("rate_status")),
		SortBy:          strings.TrimSpace(c.Query("sort_by")),
		SortOrder:       strings.TrimSpace(c.Query("sort_order")),
		Page:            page,
		PageSize:        pageSize,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *SupplierProviderSyncHandler) ListGroupHealthTrends(c *gin.Context) {
	groupIDs, ok := parseSupplierProviderGroupHealthTrendIDs(c.Query("group_ids"))
	if !ok {
		response.ErrorFrom(c, badRequest("分组 ID 参数无效"))
		return
	}
	period := strings.TrimSpace(c.Query("period"))
	if period != "" && period != "90m" {
		response.ErrorFrom(c, badRequest("趋势时间范围无效"))
		return
	}

	result, err := h.dataRepo.ListGroupHealthTrends(c.Request.Context(), service.SupplierProviderGroupHealthTrendParams{
		GroupIDs:    groupIDs,
		Period:      90 * time.Minute,
		BucketCount: 18,
		Now:         time.Now().UTC(),
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// ListLocalGroupHealthTrends 返回按本地分组归属的账号健康守护趋势。
func (h *SupplierProviderSyncHandler) ListLocalGroupHealthTrends(ctx context.Context, params service.SupplierProviderGroupHealthTrendParams) ([]service.SupplierProviderGroupHealthTrend, error) {
	return h.dataRepo.ListLocalGroupHealthTrends(ctx, params)
}

// ListMappingsByLocalGroup 返回本地分组关联的供应商分组映射。
func (h *SupplierProviderSyncHandler) ListMappingsByLocalGroup(ctx context.Context, localGroupIDs []int64) ([]service.SupplierProviderGroup, error) {
	return h.dataRepo.ListMappingsByLocalGroup(ctx, localGroupIDs)
}

func parseSupplierProviderGroupHealthTrendIDs(raw string) ([]int64, bool) {
	seen := make(map[int64]struct{})
	parts := strings.Split(raw, ",")
	groupIDs := make([]int64, 0, len(parts))
	for _, part := range parts {
		value, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || value <= 0 {
			return nil, false
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		groupIDs = append(groupIDs, value)
		if len(groupIDs) > 200 {
			return nil, false
		}
	}
	return groupIDs, len(groupIDs) > 0
}
func (h *SupplierProviderSyncHandler) UpdateGroupMapping(c *gin.Context) {
	groupID, ok := parseSupplierGroupID(c)
	if !ok {
		return
	}

	var payload map[string]json.RawMessage
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.ErrorFrom(c, badRequest("映射参数格式无效"))
		return
	}
	rawLocalGroupID, ok := payload["local_group_id"]
	if !ok {
		response.ErrorFrom(c, badRequest("缺少本地分组 ID"))
		return
	}

	var localGroupID *int64
	if string(rawLocalGroupID) != "null" {
		var value int64
		if err := json.Unmarshal(rawLocalGroupID, &value); err != nil || value <= 0 {
			response.ErrorFrom(c, badRequest("本地分组 ID 无效"))
			return
		}
		localGroupID = &value
	}

	var err error
	if h.groupMatcher != nil {
		err = h.groupMatcher.UpdateMapping(c.Request.Context(), groupID, localGroupID)
	} else {
		err = h.dataRepo.UpdateGroupMapping(c.Request.Context(), groupID, localGroupID)
	}
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"group_id": groupID, "local_group_id": localGroupID})
}

func (h *SupplierProviderSyncHandler) DeleteGroup(c *gin.Context) {
	groupID, ok := parseSupplierGroupID(c)
	if !ok {
		return
	}
	if err := h.dataRepo.DeleteGroup(c.Request.Context(), groupID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"group_id": groupID})
}

func (h *SupplierProviderSyncHandler) DeleteAccount(c *gin.Context) {
	accountID, ok := parseSupplierAccountID(c)
	if !ok {
		return
	}
	if err := h.dataRepo.DeleteAccount(c.Request.Context(), accountID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"account_id": accountID})
}

// UpdateAccountRemark 覆写某个上游账号行的备注（供应商账号管理页的「备注维护」）。
// 备注描述的是这一行本身，与是否匹配到本地账号无关，所以不要求本地账号存在。
func (h *SupplierProviderSyncHandler) UpdateAccountRemark(c *gin.Context) {
	accountID, ok := parseSupplierAccountID(c)
	if !ok {
		return
	}

	var payload struct {
		Remark *string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil || payload.Remark == nil {
		response.ErrorFrom(c, badRequest("备注参数格式无效"))
		return
	}

	remark := strings.TrimSpace(*payload.Remark)
	if err := h.dataRepo.UpdateAccountRemark(c.Request.Context(), accountID, remark); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"account_id": accountID, "remark": remark})
}

// SyncAccountRemark 把上游分组描述同步到已匹配本地账号的备注（只动备注字段）。
func (h *SupplierProviderSyncHandler) SyncAccountRemark(c *gin.Context) {
	accountID, ok := parseSupplierAccountID(c)
	if !ok {
		return
	}
	if h.accountMaintenance == nil {
		response.ErrorFrom(c, infraerrors.InternalServer("SUPPLIER_ACCOUNT_MAINTENANCE_UNAVAILABLE", "备注同步服务不可用"))
		return
	}
	result, err := h.accountMaintenance.SyncAccountRemark(c.Request.Context(), accountID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// BatchSyncAccountRemark 对勾选的上游账号逐条同步备注，返回汇总与逐条明细（单条失败不中断整批）。
func (h *SupplierProviderSyncHandler) BatchSyncAccountRemark(c *gin.Context) {
	if h.accountMaintenance == nil {
		response.ErrorFrom(c, infraerrors.InternalServer("SUPPLIER_ACCOUNT_MAINTENANCE_UNAVAILABLE", "备注同步服务不可用"))
		return
	}
	var payload struct {
		AccountIDs []int64 `json:"account_ids"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.ErrorFrom(c, badRequest("批量同步备注参数格式无效"))
		return
	}
	result, err := h.accountMaintenance.BatchSyncAccountRemark(c.Request.Context(), payload.AccountIDs)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// CreateLocalAccount 按上游账号行实时取密钥，一键创建对应的本地 API Key 账号并回写绑定。
func (h *SupplierProviderSyncHandler) CreateLocalAccount(c *gin.Context) {
	accountID, ok := parseSupplierAccountID(c)
	if !ok {
		return
	}
	if h.accountMaintenance == nil {
		response.ErrorFrom(c, infraerrors.InternalServer("SUPPLIER_ACCOUNT_MAINTENANCE_UNAVAILABLE", "一键创建服务不可用"))
		return
	}
	var payload struct {
		Platform string `json:"platform"`
	}
	if c.Request.Body != nil && c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&payload); err != nil {
			response.ErrorFrom(c, badRequest("创建参数格式无效"))
			return
		}
	}
	result, err := h.accountMaintenance.CreateLocalAccount(c.Request.Context(), accountID, payload.Platform)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// UpdateAccountLocalMapping 手动指定/清除某个上游账号绑定的本地账号（传 local_account_id: null 即解绑）。
// 与 UpdateGroupMapping 同构：这是持久化绑定的兜底入口 —— 自动绑定猜错时可以手动改回来。
func (h *SupplierProviderSyncHandler) UpdateAccountLocalMapping(c *gin.Context) {
	accountID, ok := parseSupplierAccountID(c)
	if !ok {
		return
	}

	var payload map[string]json.RawMessage
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.ErrorFrom(c, badRequest("映射参数格式无效"))
		return
	}
	rawLocalAccountID, ok := payload["local_account_id"]
	if !ok {
		response.ErrorFrom(c, badRequest("缺少本地账号 ID"))
		return
	}

	var localAccountID *int64
	if string(rawLocalAccountID) != "null" {
		var value int64
		if err := json.Unmarshal(rawLocalAccountID, &value); err != nil || value <= 0 {
			response.ErrorFrom(c, badRequest("本地账号 ID 无效"))
			return
		}
		localAccountID = &value
	}

	if err := h.dataRepo.SetAccountLocalMapping(c.Request.Context(), accountID, localAccountID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"account_id": accountID, "local_account_id": localAccountID})
}

func (h *SupplierProviderSyncHandler) AutoMatchGroups(c *gin.Context) {
	if h.groupMatcher == nil {
		response.ErrorFrom(c, infraerrors.InternalServer("SUPPLIER_GROUP_MATCHER_UNAVAILABLE", "supplier group matcher unavailable"))
		return
	}
	result, err := h.groupMatcher.AutoMatch(c.Request.Context(), parseOptionalInt64(c.Query("provider_id")))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *SupplierProviderSyncHandler) UpdateAutoMatchPolicy(c *gin.Context) {
	groupID, ok := parseSupplierGroupID(c)
	if !ok {
		return
	}
	var input struct {
		Ignored *bool `json:"ignored"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.Ignored == nil {
		response.ErrorFrom(c, badRequest("忽略自动匹配参数无效"))
		return
	}
	result, err := h.groupMatcher.SetIgnored(c.Request.Context(), groupID, *input.Ignored)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *SupplierProviderSyncHandler) ResolveGroupNameChange(c *gin.Context) {
	groupID, ok := parseSupplierGroupID(c)
	if !ok {
		return
	}
	var input struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.ErrorFrom(c, badRequest("名称变化处理参数无效"))
		return
	}
	input.Action = strings.TrimSpace(input.Action)
	if input.Action != service.NameChangeActionKeepLocal && input.Action != service.NameChangeActionSyncLocal {
		response.ErrorFrom(c, badRequest("不支持的名称变化处理方式"))
		return
	}
	if err := h.groupMatcher.ResolveNameChange(c.Request.Context(), groupID, input.Action); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"group_id": groupID, "action": input.Action})
}

func (h *SupplierProviderSyncHandler) UpdateGroupRateGuard(c *gin.Context) {
	groupID, ok := parseSupplierGroupID(c)
	if !ok {
		return
	}
	var input struct {
		Selected *bool `json:"selected"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.Selected == nil {
		response.ErrorFrom(c, badRequest("倍率守护参数无效"))
		return
	}
	if h.groupGuard == nil {
		response.ErrorFrom(c, infraerrors.InternalServer("SUPPLIER_GROUP_GUARD_UNAVAILABLE", "supplier group guard unavailable"))
		return
	}
	if err := h.groupGuard.SetManualGuard(c.Request.Context(), groupID, *input.Selected); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"group_id": groupID, "selected": *input.Selected})
}

func parseSupplierGroupID(c *gin.Context) (int64, bool) {
	groupID, err := strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || groupID <= 0 {
		response.ErrorFrom(c, badRequest("供应商分组 ID 无效"))
		return 0, false
	}
	return groupID, true
}

func parseSupplierAccountID(c *gin.Context) (int64, bool) {
	accountID, err := strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || accountID <= 0 {
		response.ErrorFrom(c, badRequest("供应商账号 ID 无效"))
		return 0, false
	}
	return accountID, true
}

func parseSupplierMonitorTargetID(c *gin.Context) (int64, bool) {
	monitorTargetID, err := strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || monitorTargetID <= 0 {
		response.ErrorFrom(c, badRequest("监控项 ID 无效"))
		return 0, false
	}
	return monitorTargetID, true
}

func parseOptionalInt64(raw string) int64 {
	value, _ := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if value < 0 {
		return 0
	}
	return value
}

// parseOptionalInt64List 解析逗号分隔的 ID 列表（如 run_ids=5001,5002），空串返回 nil。
// 非法 / 非正的项直接丢弃，与 parseOptionalInt64 的宽松口径一致：这是只读筛选，
// 宁可少筛一个批次，也别因为一个脏值让整个页面打不开。
// 去重与封顶不在这里做 —— 那是数据访问层的最后一道（见 normalize...Params），
// 内部调用方也绕不过去。
func parseOptionalInt64List(raw string) []int64 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	values := make([]int64, 0, len(parts))
	for _, part := range parts {
		value, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || value <= 0 {
			continue
		}
		values = append(values, value)
	}
	if len(values) == 0 {
		return nil
	}
	return values
}

// parseSupplierProviderModelFilters 解析「模型白名单」筛选参数。
// 同时接受重复键（?models=a&models=b）与逗号分隔（?models=a,b）两种写法，也可以混用。
// 空项直接丢弃 —— 与 parseOptionalInt64List 口径一致：这是只读筛选，宁可少筛一个模型，
// 也别因为一个脏值让整个页面打不开。去重留在数据访问层（见 normalizeSupplierProviderDataListParams）。
func parseSupplierProviderModelFilters(c *gin.Context) []string {
	values := c.QueryArray("models")
	if len(values) == 0 {
		if single := strings.TrimSpace(c.Query("models")); single != "" {
			values = []string{single}
		}
	}
	models := make([]string, 0, len(values))
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			if model := strings.TrimSpace(part); model != "" {
				models = append(models, model)
			}
		}
	}
	if len(models) == 0 {
		return nil
	}
	return models
}

// supplierSyncCostDay 解析成本同步的归属日期；空值返回今天。
func supplierSyncCostDay(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Now(), true
	}
	// 兼容 time.Time 序列化出的 RFC3339（如 2026-12-13T00:00:00Z）：
	// 前端把核对行的 stat_date 原样回传时就是这种格式，只取日期部分即可。
	if len(raw) > 10 {
		raw = raw[:10]
	}
	day, err := time.ParseInLocation("2006-01-02", raw, time.Local)
	if err != nil {
		return time.Time{}, false
	}
	return day, true
}

// ListAccountCosts 查询 key 级成本历史（账号成本明细页）。
// GET /supplier-management/account-costs
func (h *SupplierProviderSyncHandler) ListAccountCosts(c *gin.Context) {
	page, pageSize := response.ParsePagination(c)
	if pageSize > supplierProviderMaxPageSize {
		pageSize = supplierProviderMaxPageSize
	}
	startDate, ok := optionalSupplierSyncDay(c.Query("start_date"))
	if !ok {
		response.ErrorFrom(c, badRequest("开始日期无效，需为 YYYY-MM-DD"))
		return
	}
	endDate, ok := optionalSupplierSyncDay(c.Query("end_date"))
	if !ok {
		response.ErrorFrom(c, badRequest("结束日期无效，需为 YYYY-MM-DD"))
		return
	}
	result, err := h.syncService.ListAccountCosts(c.Request.Context(), service.SupplierAccountCostListParams{
		ProviderID:  parseOptionalInt64(c.Query("provider_id")),
		AccountID:   parseOptionalInt64(c.Query("account_id")),
		Search:      strings.TrimSpace(c.Query("search")),
		StartDate:   startDate,
		EndDate:     endDate,
		OnlyOverrun: strings.EqualFold(strings.TrimSpace(c.Query("only_overrun")), "true"),
		SortBy:      strings.TrimSpace(c.Query("sort_by")),
		SortOrder:   strings.TrimSpace(c.Query("sort_order")),
		Page:        page,
		PageSize:    pageSize,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// ListAccountCostAlertEvents 查询账号级超额事件历史。
// GET /supplier-management/account-cost-events
func (h *SupplierProviderSyncHandler) ListAccountCostAlertEvents(c *gin.Context) {
	page, pageSize := response.ParsePagination(c)
	if pageSize > supplierProviderMaxPageSize {
		pageSize = supplierProviderMaxPageSize
	}
	startDate, ok := optionalSupplierSyncDay(c.Query("start_date"))
	if !ok {
		response.ErrorFrom(c, badRequest("开始日期无效，需为 YYYY-MM-DD"))
		return
	}
	endDate, ok := optionalSupplierSyncDay(c.Query("end_date"))
	if !ok {
		response.ErrorFrom(c, badRequest("结束日期无效，需为 YYYY-MM-DD"))
		return
	}
	result, err := h.syncService.ListAccountCostAlertEvents(c.Request.Context(), service.SupplierAccountCostAlertListParams{
		ProviderID: parseOptionalInt64(c.Query("provider_id")),
		AccountID:  parseOptionalInt64(c.Query("account_id")),
		Status:     strings.TrimSpace(c.Query("status")),
		StartDate:  startDate,
		EndDate:    endDate,
		SortBy:     strings.TrimSpace(c.Query("sort_by")),
		SortOrder:  strings.TrimSpace(c.Query("sort_order")),
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// ListAccountCostAttribution 查询单日上游花费去向（上游花费诊断页）。
// GET /supplier-management/account-cost-attribution
func (h *SupplierProviderSyncHandler) ListAccountCostAttribution(c *gin.Context) {
	var day time.Time
	if raw := strings.TrimSpace(c.Query("date")); raw != "" {
		parsed, ok := optionalSupplierSyncDay(raw)
		if !ok {
			response.ErrorFrom(c, badRequest("日期无效，需为 YYYY-MM-DD"))
			return
		}
		day = parsed
	} else {
		day = time.Now()
	}
	result, err := h.syncService.ListAccountCostAttribution(c.Request.Context(), service.SupplierAccountCostAttributionParams{
		Date:         day,
		ProviderID:   parseOptionalInt64(c.Query("provider_id")),
		Search:       strings.TrimSpace(c.Query("search")),
		OnlyAbnormal: strings.EqualFold(strings.TrimSpace(c.Query("only_abnormal")), "true"),
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// optionalSupplierSyncDay 解析可选日期：空值表示「不限」，非法值返回 false 由调用方报错。
func optionalSupplierSyncDay(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, true
	}
	day, err := time.ParseInLocation("2006-01-02", raw, time.Local)
	if err != nil {
		return time.Time{}, false
	}
	return day, true
}

func badRequest(message string) error {
	return infraerrors.BadRequest("VALIDATION_ERROR", message)
}

func supplierProviderTestScopeAllowed(scope string) bool {
	switch scope {
	case service.SupplierSyncScopeAccounts, service.SupplierSyncScopeGroups, service.SupplierSyncScopeBalance, service.SupplierSyncScopeCost, service.SupplierSyncScopeMonitor:
		return true
	default:
		return false
	}
}

func (h *SupplierProviderSyncHandler) UpdateGroupRateGuardEnabled(c *gin.Context) {
	groupID, ok := parseSupplierGroupID(c)
	if !ok {
		return
	}
	var input struct {
		Enabled *bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.Enabled == nil {
		response.ErrorFrom(c, badRequest("倍率守护参与参数无效"))
		return
	}
	if h.groupGuard == nil {
		response.ErrorFrom(c, infraerrors.InternalServer("SUPPLIER_GROUP_GUARD_UNAVAILABLE", "supplier group guard unavailable"))
		return
	}
	if err := h.groupGuard.SetRateGuardEnabled(c.Request.Context(), groupID, *input.Enabled); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"group_id": groupID, "enabled": *input.Enabled})
}

func (h *SupplierProviderSyncHandler) RefreshToken(c *gin.Context) {
	id, ok := parseSupplierProviderID(c)
	if !ok {
		return
	}
	token, err := h.syncService.RefreshToken(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	message := "Token 刷新成功"
	if token.AccessToken == "" && token.CookieHeader != "" {
		message = "登录会话已更新"
	}
	response.Success(c, gin.H{
		"provider_id": id,
		"expires_at":  token.ExpiresAt,
		"message":     message,
	})
}

func (h *SupplierProviderSyncHandler) Reauthenticate(c *gin.Context) {
	id, ok := parseSupplierProviderID(c)
	if !ok {
		return
	}
	token, err := h.syncService.Reauthenticate(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{
		"provider_id": id,
		"expires_at":  token.ExpiresAt,
		"message":     "重新登录成功",
	})
}

// RefreshTokenStream 使用 SSE 推送刷新 Token 的各阶段进度。
func (h *SupplierProviderSyncHandler) RefreshTokenStream(c *gin.Context) {
	h.authStream(c, h.syncService.RefreshToken, func(token service.SupplierProviderAuthToken) string {
		if token.AccessToken == "" && token.CookieHeader != "" {
			return "登录会话已更新"
		}
		return "Token 刷新成功"
	})
}

// ReauthenticateStream 使用 SSE 推送强制重新登录的各阶段进度。
func (h *SupplierProviderSyncHandler) ReauthenticateStream(c *gin.Context) {
	h.authStream(c, h.syncService.Reauthenticate, func(service.SupplierProviderAuthToken) string {
		return "重新登录成功"
	})
}

func (h *SupplierProviderSyncHandler) authStream(
	c *gin.Context,
	fn func(context.Context, int64) (service.SupplierProviderAuthToken, error),
	successMessage func(service.SupplierProviderAuthToken) string,
) {
	id, ok := parseSupplierProviderID(c)
	if !ok {
		return
	}
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		response.ErrorFrom(c, badRequest("当前响应不支持登录进度流"))
		return
	}

	c.Header("Content-Type", "text/event-stream; charset=utf-8")
	c.Header("Cache-Control", "no-cache, no-transform")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	streamCtx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()
	stream := newSupplierSyncProgressStream(c.Writer, flusher, streamCtx.Done(), cancel)
	ctx := service.WithSupplierSyncProgressObserver(streamCtx, stream.write)

	token, err := fn(ctx, id)
	if err != nil {
		terminalErr := err
		if errors.Is(err, service.ErrSupplierProviderDisabled) {
			terminalErr = errors.New("供应商已停用，请先启用后再操作")
		}
		service.SupplierSyncProgressFail(ctx, service.SupplierSyncProgressStageError, terminalErr)
		return
	}
	service.SupplierSyncProgressOK(ctx, service.SupplierSyncProgressStageDone, successMessage(token))
}

// ListSyncRuns 返回单个供应商的分页同步运行记录，包含每个阶段的错误详情。
func (h *SupplierProviderSyncHandler) ListSyncRuns(c *gin.Context) {
	id, ok := parseSupplierProviderID(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	result, err := h.syncService.ListSyncRuns(c.Request.Context(), id, page, pageSize)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// GetUpstreamSessions 返回上游当前持有的登录会话数量，用于发现未被吊销的残留会话。
func (h *SupplierProviderSyncHandler) GetUpstreamSessions(c *gin.Context) {
	id, ok := parseSupplierProviderID(c)
	if !ok {
		return
	}
	result, err := h.syncService.GetUpstreamSessions(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// GetUpstreamSessionDetails 返回上游登录会话明细，用于逐条排查残留会话。
// 默认只读：本地没有缓存凭据时如实返回 credential_available=false，而不是谎报 0 条。
// 仅当调用方显式传 ?login=true 时，才允许在本地无凭据的情况下登录一次再查询
// （该动作会在上游新增一条会话，必须由用户主动触发）。
func (h *SupplierProviderSyncHandler) GetUpstreamSessionDetails(c *gin.Context) {
	id, ok := parseSupplierProviderID(c)
	if !ok {
		return
	}
	allowLogin := strings.EqualFold(strings.TrimSpace(c.Query("login")), "true")
	result, err := h.syncService.GetUpstreamSessionDetails(c.Request.Context(), id, allowLogin)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// RevokeUpstreamSessions 清理上游除当前会话以外的登录会话。
func (h *SupplierProviderSyncHandler) RevokeUpstreamSessions(c *gin.Context) {
	id, ok := parseSupplierProviderID(c)
	if !ok {
		return
	}
	result, err := h.syncService.RevokeUpstreamSessions(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}
