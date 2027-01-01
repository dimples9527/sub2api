import { apiClient } from '../client'

export type SupplierNewAPIAuthMode =
  | 'auto'
  | 'cookie_session'
  | 'access_token_refresh'

export interface SupplierProvider {
  id: number
  code: string
  name: string
  provider_type: string
  newapi_auth_mode: SupplierNewAPIAuthMode
  base_url: string
  login_url: string
  api_keys_url: string
  groups_url: string
  available_groups_url: string
  balance_url: string
  usage_cost_url: string
  group_cost_url: string
  monitor_url: string
  account_name_prefix: string
  temp_disable_minutes: number
  account_rate_multiplier_scale: number
  sort_order: number
  enabled: boolean
  disabled_reason: string
  disabled_at?: string
  reauth_required: boolean
  reauth_reason: string
  reauth_required_at?: string
  turnstile_enabled: boolean
  is_default: boolean
  email: string
  username: string
  credential_configured: boolean
  status: string
  risk_level: string
  valid_account_count: number
  schedulable_account_count: number
  request_count: number
  success_rate: number
  period_cost: number
  current_balance: number
  today_cost: number
  estimated_days?: number
  rate_risk_count: number
  sync_status: string
  sync_message: string
  last_sync_at?: string
  auth_summary: SupplierProviderAuthSummary
  created_at: string
  updated_at: string
}

export interface SupplierProviderAuthSummary {
  login_count: number
  login_success_count: number
  login_failure_count: number
  refresh_count: number
  refresh_success_count: number
  refresh_failure_count: number
  cache_hit_count: number
  cache_miss_count: number
  last_login_at?: string
  last_login_status: string
  last_login_error: string
  last_cache_hit_at?: string
  last_cache_error: string
  last_token_expires_at?: string
  last_token_fingerprint: string
}

export interface SupplierProviderAuthTokenSnapshot {
  status: 'cached' | 'missing' | 'expired' | 'error'
  cached: boolean
  token_type?: string
  token_summary?: string
  token_length?: number
  token_fingerprint?: string
  token_expires_at?: string
  remaining_seconds: number
  ttl_seconds: number
  cookie_present: boolean
  error?: string
}

export interface SupplierProviderAuthLockSnapshot {
  held: boolean
  status: string
  remaining_seconds: number
  error?: string
}

export interface SupplierProviderTokenRefreshResult {
  provider_id: number
  expires_at?: string
  message: string
}

export interface SupplierProviderSyncRunItem {
  id: number
  sync_scope: string
  trigger_source: string
  status: string
  counts: {
    checked_count: number
    created_count: number
    updated_count: number
    skipped_count: number
  }
  error_message: string
  started_at: string
  finished_at?: string
}

export interface SupplierProviderSyncRunListResult {
  items: SupplierProviderSyncRunItem[]
  total: number
}

/** 上游登录会话快照。上游列表包含当前会话，因此 count 大于 1 即表示存在残留会话。 */
export interface SupplierProviderUpstreamSessionsResult {
  provider_id: number
  /** 上游是否提供会话管理接口，老版本 New API 为 false。 */
  supported: boolean
  /**
   * 本地是否缓存了可用的登录凭据。
   * 为 false 时 count 一定是 0，但这个 0 表示「查不了」而不是「上游没有会话」，
   * 界面必须显示明确说明，绝不能把 0 当成「上游很干净」。
   */
  credential_available: boolean
  count: number
  message?: string
  checked_at: string
}

/** 上游一条登录会话的可展示信息。 */
export interface SupplierProviderUpstreamSession {
  sid: string
  /** 当前同步正在使用的那条会话，清理时会被保留。 */
  current: boolean
  status: string
  login_method: string
  ip: string
  user_agent: string
  created_at: string
  last_active_at: string
  expires_at: string
}

/** 上游登录会话明细快照。 */
export interface SupplierProviderUpstreamSessionDetailResult {
  provider_id: number
  /** 上游是否提供会话管理接口，老版本 New API 为 false。 */
  supported: boolean
  /** 本地是否缓存了可用的登录凭据；为 false 时 sessions 为空只代表「查不了」。 */
  credential_available: boolean
  sessions: SupplierProviderUpstreamSession[]
  message?: string
  checked_at: string
}

/** 一次上游会话清理的结果。 */
export interface SupplierProviderUpstreamSessionRevokeResult {
  provider_id: number
  revoked_count: number
  message?: string
  revoked_at: string
}

export interface SupplierProviderAuthStatusResult {
  provider_id: number
  summary: SupplierProviderAuthSummary
  cache: SupplierProviderAuthTokenSnapshot
  login_lock: SupplierProviderAuthLockSnapshot
  checked_at: string
}

export type SupplierProviderAuthEventType = 'cache_hit' | 'cache_miss' | 'login_success' | 'login_failed' | 'refresh_success' | 'refresh_failed' | 'cache_invalidated' | 'cache_error'

export interface SupplierProviderAuthHistoryItem {
  id: number
  provider_id: number
  event_type: SupplierProviderAuthEventType
  source: 'sync' | 'endpoint_test' | 'manual' | 'unknown'
  status: string
  started_at: string
  finished_at: string
  duration_ms: number
  http_status?: number
  error_message?: string
  token_fingerprint?: string
  token_expires_at?: string
  token_length?: number
  cookie_present: boolean
  created_at: string
}

export interface SupplierProviderAuthHistoryResult {
  items: SupplierProviderAuthHistoryItem[]
  total: number
  page: number
  page_size: number
}

export interface SupplierProviderAuthHistoryParams {
  page?: number
  page_size?: number
  event_type?: SupplierProviderAuthEventType | ''
}

export interface SupplierProviderSummary {
  total_count: number
  enabled_count: number
  high_risk_count: number
  low_balance_count: number
  sync_failure_count: number
  reauth_count: number
  rate_risk_count: number
}

export interface SupplierProviderListResult {
  items: SupplierProvider[]
  summary: SupplierProviderSummary
  total: number
  page: number
  page_size: number
}

export interface SupplierProviderUpsertPayload {
  code: string
  name: string
  provider_type: string
  newapi_auth_mode: SupplierNewAPIAuthMode
  base_url: string
  login_url?: string
  api_keys_url?: string
  groups_url?: string
  available_groups_url?: string
  balance_url?: string
  usage_cost_url?: string
  group_cost_url?: string
  monitor_url?: string
  email?: string
  username?: string
  password?: string
  account_name_prefix?: string
  temp_disable_minutes?: number
  account_rate_multiplier_scale: number
  sort_order?: number
  enabled: boolean
  turnstile_enabled: boolean
  is_default?: boolean
}


export interface SupplierProviderCostTrendPoint {
  date: string
  upstream_cost: number
  calculated_cost: number  // 余额差 + 充值推算，来自成本核对记录
  local_cost: number
  effective_cost: number  // 实际记账采用的成本
  warning?: string        // 上游与计算成本偏差过大提示
  deviation?: number   // upstream - calculated
  deviationPercent?: number
}

export interface SupplierProviderCostBreakdown {
  provider_id: number
  provider_name: string
  provider_type: string
  upstream_cost: number
  calculated_cost: number  // 余额差 + 充值推算，来自成本核对记录
  local_cost: number
  effective_cost: number  // 实际记账采用的成本
  cost_warning?: string   // 上游与计算成本偏差过大提示
}

export interface SupplierProviderCostDeviationSettings {
  threshold: number
}

export interface SupplierProviderSyncResult {
  provider_id: number
  provider_name: string
  scope: string
  status: string
  message: string
  started_at: string
  finished_at: string
}

export interface SupplierProviderCostTrendResult {
  days: number
  start_date?: string
  end_date?: string
  provider_id?: number
  points: SupplierProviderCostTrendPoint[]
  breakdown: SupplierProviderCostBreakdown[]
}

export interface SupplierProviderBalanceSummaryDay {
  date: string
  balance: number
  /** 本地成本合计：本地扣费口径，其中订阅套餐按「实付金额 / 套餐额度」折算，与成本分析弹窗本地成本同口径。 */
  local_cost: number
  /** 订阅真实成本：仅订阅扣费行按「实付金额 / 套餐额度」折算后的金额，不含余额扣费。 */
  subscription_real_cost: number
  /** 上游原始上报成本合计，缺失时回退生效成本；口径与成本分析弹窗上游成本一致。 */
  upstream_cost: number
}

export interface SupplierProviderBalanceHistory {
  first_date: string
  days: number
  total_balance: number
  total_cost: number
}

export interface SupplierProviderBalanceSummary {
  latest_date: string
  today: SupplierProviderBalanceSummaryDay
  previous: SupplierProviderBalanceSummaryDay
  history: SupplierProviderBalanceHistory
}

export interface SupplierProviderCostTrendParams {
  days?: number
  start_date?: string
  end_date?: string
  provider_id?: number
}

export interface SupplierProviderCostBackfillParams {
  start_date: string
  end_date: string
  provider_id?: number
}

export interface SupplierProviderCostBackfillItem {
  provider_id: number
  provider_name: string
  provider_type: string
  date: string
  status: string
  cost?: number
  message?: string
}

export interface SupplierProviderCostBackfillResult {
  start_date: string
  end_date: string
  provider_id?: number
  provider_count: number
  day_count: number
  success_count: number
  failed_count: number
  skipped_count: number
  items: SupplierProviderCostBackfillItem[]
  started_at: string
  finished_at?: string
}

export interface SupplierProviderListParams {
  search?: string
  enabled?: boolean
  page?: number
  page_size?: number
}

export async function list(params: SupplierProviderListParams = {}): Promise<SupplierProviderListResult> {
  const { data } = await apiClient.get<SupplierProviderListResult>(
    '/admin/supplier-management/providers',
    { params }
  )
  return data
}

export async function get(id: number): Promise<SupplierProvider> {
  const { data } = await apiClient.get<SupplierProvider>(
    `/admin/supplier-management/providers/${id}`
  )
  return data
}

export async function create(payload: SupplierProviderUpsertPayload): Promise<SupplierProvider> {
  const { data } = await apiClient.post<SupplierProvider>(
    '/admin/supplier-management/providers',
    payload
  )
  return data
}

export async function update(
  id: number,
  payload: SupplierProviderUpsertPayload
): Promise<SupplierProvider> {
  const { data } = await apiClient.put<SupplierProvider>(
    `/admin/supplier-management/providers/${id}`,
    payload
  )
  return data
}

export async function deleteProvider(id: number): Promise<{ message: string }> {
  const { data } = await apiClient.delete<{ message: string }>(
    `/admin/supplier-management/providers/${id}`
  )
  return data
}


export async function listCostTrends(
  params: number | SupplierProviderCostTrendParams = 14
): Promise<SupplierProviderCostTrendResult> {
  let query: Record<string, string | number>
  if (typeof params === 'number') {
    query = { days: params }
  } else if (params.start_date && params.end_date) {
    query = {
      start_date: params.start_date,
      end_date: params.end_date,
      ...(params.provider_id && params.provider_id > 0 ? { provider_id: params.provider_id } : {}),
    }
  } else {
    query = {
      days: params.days ?? 14,
      ...(params.provider_id && params.provider_id > 0 ? { provider_id: params.provider_id } : {}),
    }
  }
  const { data } = await apiClient.get<SupplierProviderCostTrendResult>(
    '/admin/supplier-management/providers/cost-trends',
    { params: query }
  )
  return data
}

/** 回填供应商消耗趋势 daily_stats 数据。 */
export async function backfillCostTrends(
  params: SupplierProviderCostBackfillParams
): Promise<SupplierProviderCostBackfillResult> {
  const body: Record<string, string | number> = {
    start_date: params.start_date,
    end_date: params.end_date,
  }
  if (params.provider_id && params.provider_id > 0) {
    body.provider_id = params.provider_id
  }
  const { data } = await apiClient.post<SupplierProviderCostBackfillResult>(
    '/admin/supplier-management/providers/cost-trends/backfill',
    body
  )
  return data
}

export async function getBalanceSummary(): Promise<SupplierProviderBalanceSummary> {
  const { data } = await apiClient.get<SupplierProviderBalanceSummary>(
    '/admin/supplier-management/providers/balance-summary'
  )
  return data
}

/** 单个上游分组在某统计日的花费，与本地同分组花费的对比行。 */
export interface SupplierProviderGroupCostItem {
  provider_id: number
  provider_name: string
  stat_date: string
  group_key: string
  group_name: string
  upstream_cost: number
  upstream_actual_cost: number
  local_group_id?: number
  local_group_name: string
  local_cost: number
  local_requests: number
  requests: number
  total_tokens: number
  /** matched = 已映射到本地分组；unmatched = 上游有花费但本地没有对应映射 */
  match_status: 'matched' | 'unmatched'
  /** upstream = 本次成功拉取；stale = 拉取失败保留的旧值 */
  source: 'upstream' | 'stale'
  /** 上游实际扣费减本地花费，正数表示上游扣得比本地多 */
  delta: number
  synced_at: string
}

export interface SupplierProviderGroupCostListResult {
  provider_id: number
  provider_name: string
  stat_date: string
  items: SupplierProviderGroupCostItem[]
  /** 各分组上游实际扣费之和，即替换后的上游主口径 */
  upstream_group_total: number
  /** 接口直接返回的汇总值，用于校验分组求和是否一致；为空表示尚未同步过 */
  upstream_summary_cost?: number
  local_total: number
  unmatched_count: number
  stale_count: number
}

/** 查询某供应商某统计日的分组花费明细与本地花费对比。 */
export async function listGroupCosts(
  providerId: number,
  date?: string,
  onlyUnmatched = false
): Promise<SupplierProviderGroupCostListResult> {
  const { data } = await apiClient.get<SupplierProviderGroupCostListResult>(
    `/admin/supplier-management/providers/${providerId}/group-costs`,
    { params: { date, only_unmatched: onlyUnmatched ? 'true' : undefined } }
  )
  return data
}

/** 手动触发某供应商的分组花费拉取。 */
export async function syncGroupCost(
  providerId: number,
  date?: string
): Promise<{ status: string; message: string }> {
  const { data } = await apiClient.post<{ status: string; message: string }>(
    `/admin/supplier-management/providers/${providerId}/sync/group-cost`,
    undefined,
    { params: { date } }
  )
  return data
}

export async function setDefault(id: number): Promise<SupplierProvider> {
  const { data } = await apiClient.put<SupplierProvider>(
    `/admin/supplier-management/providers/${id}/default`
  )
  return data
}

export async function refreshToken(id: number): Promise<SupplierProviderTokenRefreshResult> {
  const { data } = await apiClient.post<SupplierProviderTokenRefreshResult>(
    `/admin/supplier-management/providers/${id}/refresh-token`
  )
  return data
}

/** 强制重新登录 New API 供应商，只刷新登录凭据，不触发数据同步。 */
export async function relogin(id: number): Promise<SupplierProviderTokenRefreshResult> {
  const { data } = await apiClient.post<SupplierProviderTokenRefreshResult>(
    `/admin/supplier-management/providers/${id}/relogin`
  )
  return data
}

/** 查询单个供应商的同步运行历史与各阶段错误原因。 */
export async function listSyncRuns(
  id: number,
  params: { page?: number; page_size?: number } = {}
): Promise<SupplierProviderSyncRunListResult> {
  const { data } = await apiClient.get<SupplierProviderSyncRunListResult>(
    `/admin/supplier-management/providers/${id}/sync-runs`,
    { params }
  )
  return data
}

/** 查询上游当前持有的登录会话数量。 */
export async function getUpstreamSessions(id: number): Promise<SupplierProviderUpstreamSessionsResult> {
  const { data } = await apiClient.get<SupplierProviderUpstreamSessionsResult>(
    `/admin/supplier-management/providers/${id}/upstream-sessions`
  )
  return data
}

/**
 * 查询上游登录会话明细，用于逐条排查残留会话。
 * allowLogin 为 true 时允许后端在本地无凭据的情况下先登录一次再查询——
 * 该动作会在上游新增一条会话，只能由用户显式点按触发，默认必须是只读。
 */
export async function getUpstreamSessionDetails(
  id: number,
  options: { allowLogin?: boolean } = {}
): Promise<SupplierProviderUpstreamSessionDetailResult> {
  const { data } = await apiClient.get<SupplierProviderUpstreamSessionDetailResult>(
    `/admin/supplier-management/providers/${id}/upstream-sessions/detail`,
    { params: options.allowLogin ? { login: 'true' } : undefined }
  )
  return data
}

/** 清理上游除当前会话以外的登录会话。 */
export async function revokeUpstreamSessions(id: number): Promise<SupplierProviderUpstreamSessionRevokeResult> {
  const { data } = await apiClient.post<SupplierProviderUpstreamSessionRevokeResult>(
    `/admin/supplier-management/providers/${id}/upstream-sessions/revoke`
  )
  return data
}

export async function getAuthStatus(id: number): Promise<SupplierProviderAuthStatusResult> {
  const { data } = await apiClient.get<SupplierProviderAuthStatusResult>(
    `/admin/supplier-management/providers/${id}/auth-status`
  )
  return data
}

export async function listAuthHistory(id: number, params: SupplierProviderAuthHistoryParams = {}): Promise<SupplierProviderAuthHistoryResult> {
  const { data } = await apiClient.get<SupplierProviderAuthHistoryResult>(
    `/admin/supplier-management/providers/${id}/auth-history`,
    { params }
  )
  return data
}

export interface SupplierUpstreamSessionSettings {
  threshold: number
}

export async function getUpstreamSessionSettings(): Promise<SupplierUpstreamSessionSettings> {
  const { data } = await apiClient.get<SupplierUpstreamSessionSettings>(
    '/admin/supplier-management/upstream-session-settings'
  )
  return data
}

export async function updateUpstreamSessionSettings(threshold: number): Promise<SupplierUpstreamSessionSettings> {
  const { data } = await apiClient.put<SupplierUpstreamSessionSettings>(
    '/admin/supplier-management/upstream-session-settings',
    { threshold }
  )
  return data
}

export async function getCostDeviationSettings(): Promise<SupplierProviderCostDeviationSettings> {
  const { data } = await apiClient.get<SupplierProviderCostDeviationSettings>(
    '/admin/supplier-management/cost-deviation-settings'
  )
  return data
}

export async function updateCostDeviationSettings(threshold: number): Promise<SupplierProviderCostDeviationSettings> {
  const { data } = await apiClient.put<SupplierProviderCostDeviationSettings>(
    '/admin/supplier-management/cost-deviation-settings',
    { threshold }
  )
  return data
}

/** 获取指定供应商指定日期的成本（date 格式 YYYY-MM-DD，空则取今天）。 */
export async function syncProviderCostOnDate(id: number, date?: string): Promise<SupplierProviderSyncResult> {
  const { data } = await apiClient.post<SupplierProviderSyncResult>(
    `/admin/supplier-management/providers/${id}/sync/cost`,
    undefined,
    { params: date ? { date } : {} }
  )
  return data
}

export const supplierProvidersAPI = {
  list,
  listCostTrends,
  backfillCostTrends,
  getBalanceSummary,
  get,
  create,
  update,
  delete: deleteProvider,
  setDefault,
  refreshToken,
  relogin,
  listSyncRuns,
  getUpstreamSessions,
  getUpstreamSessionDetails,
  revokeUpstreamSessions,
  getUpstreamSessionSettings,
  updateUpstreamSessionSettings,
  getAuthStatus,
  listAuthHistory,
  getCostDeviationSettings,
  updateCostDeviationSettings,
  syncProviderCostOnDate
}

export default supplierProvidersAPI
