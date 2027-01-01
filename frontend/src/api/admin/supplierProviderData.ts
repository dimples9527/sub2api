import { apiClient, buildGatewayUrl } from '../client'
import { ADMIN_UI_REQUEST_HEADER } from '../adminUIRequest'
import { buildApiUrl } from '../url'
import type { BatchAccountTestJob, GroupPlatform, SubscriptionType } from '@/types'
import type { UpstreamModelSyncWarning } from './accounts'

export type SupplierSyncScope = 'accounts' | 'groups' | 'balance' | 'cost' | 'monitor' | 'all'
export type SupplierSyncStatus = 'success' | 'partial' | 'failed'

export type SupplierSyncProgressStage =
  | 'prepare'
  | 'captcha'
  | 'session'
  | 'login'
  | 'accounts'
  | 'groups'
  | 'balance'
  | 'cost'
  | 'persist'
  | 'done'
  | 'error'

export interface SupplierSyncProgressEvent {
  stage: SupplierSyncProgressStage
  message: string
  ok?: boolean
  time: string
}

export interface SupplierSyncProgressStreamOptions {
  onEvent: (event: SupplierSyncProgressEvent) => void
  signal?: AbortSignal
  /** 附加到请求地址的查询参数（例如获取指定日期成本时的 date）。 */
  params?: Record<string, string>
}

export interface SupplierSyncCounts {
  checked_count: number
  created_count: number
  updated_count: number
  skipped_count: number
}

export interface SupplierProviderSyncStage {
  scope: SupplierSyncScope
  status: SupplierSyncStatus
  message: string
  counts: SupplierSyncCounts
}

export interface SupplierProviderSyncResult {
  provider_id: number
  scope: SupplierSyncScope
  status: SupplierSyncStatus
  message: string
  counts: SupplierSyncCounts
  stages?: SupplierProviderSyncStage[]
  started_at: string
  finished_at: string
}

export interface SupplierProviderEndpointTestAttempt {
  endpoint: string
  http_status: number
  duration_ms: number
  response_bytes: number
  response_summary: string
  parsed_data?: unknown
  parse_error?: string
  error?: string
}

export interface SupplierProviderEndpointTestResult extends SupplierProviderEndpointTestAttempt {
  provider_id: number
  scope: Exclude<SupplierSyncScope, 'all'>
  attempts: SupplierProviderEndpointTestAttempt[]
  sensitive_redacted: boolean
}

export interface SupplierProviderAccountBindingGroup {
  id: number
  name: string
  platform: GroupPlatform
  rate_multiplier: number
  subscription_type: SubscriptionType
}

export interface SupplierProviderAccount {
  id: number
  provider_id: number
  provider_name: string
  upstream_account_key: string
  name: string
  status: string
  group_key: string
  group_name: string
  platform?: string
  group_status?: 'active' | 'inactive' | 'missing' | ''
  group_record_id?: number
  group_record_delete_eligible: boolean
  account_record_delete_eligible: boolean
  // 行级备注：人工维护，上游重新同步不会覆盖它，与本地账号匹配状态无关。
  remark?: string
  rate_multiplier: number
  binding_groups: SupplierProviderAccountBindingGroup[]
  raw_status: string
  active: boolean
  last_seen_at: string
  inactive_at?: string
  local_account_match_status: 'unmatched' | 'matched' | 'conflict'
  local_account_match_count: number
  // 上游账号 → 本地账号的持久化绑定状态：auto_matched（同步后按名字自动绑定）/ manual（人工指定）/ unmatched。
  auto_match_status?: string
  // 建立绑定时记录的上游密钥名。上游改名后它保持不变，是「历史匹配」的依据。
  matched_upstream_name?: string
  // 绑定还在，但绑定的本地账号名已不满足当前匹配判据 —— 即上游改过密钥名、本地名还没对齐。
  // 点「快捷改名」把本地名对齐后会自动变回 false。
  name_change_pending?: boolean
  // 上游改了密钥名后本地旧名对不上，行会变成未匹配。后端在能唯一确定时给出「疑似就是它」的本地账号，
  // 让页面仍能显示本地账号名、并允许「快捷改名」把它对齐。只在未匹配时有值。
  suspected_local_account_id?: number
  suspected_local_account_name?: string
  local_account_id?: number
  local_account_name?: string
  local_account_platform?: string
  local_account_type?: string
  platform_override?: string
  effective_platform?: string
  local_account_priority?: number
  local_account_status?: string
  /** 匹配到的本地账号备注（accounts.notes），与上游账号行的行级 remark 不同。 */
  local_account_notes?: string
  local_account_schedulable?: boolean
  local_account_last_test_status?: string
  local_account_last_tested_at?: string
  local_account_last_test_error?: string
  local_account_last_test_latency_ms?: number
  local_account_health_guard_last_checked_at?: string
  local_account_health_guard_failure_count?: number
  local_account_health_guard_healthy_count?: number
  local_account_recent_health_sample_count?: number
  local_account_recent_health_success_count?: number
  local_account_recent_health_avg_latency_ms?: number
  local_account_max_sessions?: number
  local_account_active_sessions?: number | null
  supplier_current_balance: number
  supplier_today_cost: number
  supplier_estimated_days?: number | null
  /** 上游该 key 当日实际扣费；取不到时省略（不是 0）。 */
  upstream_cost?: number
  /** 本地该账号当日成本（订阅套餐按实付金额 / 套餐额度折算）；未匹配本地账号时省略。 */
  local_cost?: number
  /** 当日订阅套餐折算后的真实成本；仅统计订阅扣费，未匹配本地账号时省略。 */
  subscription_real_cost?: number
}

export interface SupplierProviderGroup {
  id: number
  provider_id: number
  provider_name: string
  upstream_group_key: string
  name: string
  rate_multiplier: number
  raw_status: string
  upstream_platform?: string
  active: boolean
  local_group_id?: number
  local_group_name?: string
  local_group_platform?: string
  platform_override?: string
  effective_platform?: string
  local_rate_multiplier?: number
  local_group_status?: string
  auto_match_ignored: boolean
  auto_match_status: 'unmatched' | 'auto_matched' | 'manual' | 'ambiguous'
  matched_upstream_name?: string
  name_change_pending: boolean
	 rate_guard_selected: boolean
	 rate_guard_enabled: boolean
	 rate_guard_selection_mode: '' | 'auto' | 'manual'
	 rate_guard_last_snapshot_at?: string
	 rate_guard_last_checked_at?: string
	 local_group_active_mapping_count: number
	 local_group_rate_guard_group_id?: number
	 local_group_rate_guard_group_name?: string
	 local_group_rate_guard_provider_name?: string
	 group_sync_status: 'never' | 'running' | 'success' | 'failed'
	 last_group_sync_at?: string
  account_count: number
  key_sync_status: 'never' | 'running' | 'success' | 'partial' | 'failed' | 'skipped'
  key_status: 'created' | 'not_created' | 'unknown'
  /** 本地账号匹配：按供应商命名规则用分组名 / 上游分组 key 匹配本地 accounts。 */
  local_account_match_status: 'unmatched' | 'matched' | 'conflict'
  local_account_match_count: number
  local_account_id?: number
  local_account_name?: string
  local_account_status?: string
  last_seen_at: string
  inactive_at?: string
}

export interface SupplierGroupAutoMatchResult {
  provider_id: number
  scanned: number
  auto_matched: number
  ambiguous: number
  ignored: number
  no_candidate: number
  already_mapped: number
}

export interface SupplierProviderDataListParams {
  provider_id?: number
  group_id?: number
  active?: boolean
  /** 仅按供应商启用状态过滤（supplier_providers.enabled） */
  provider_enabled?: boolean
  /** 上游密钥业务状态：active/disabled/expired/quota_exhausted/unknown */
  status?: string
  /** 分组密钥状态：created/not_created/unknown */
  key_status?: 'created' | 'not_created' | 'unknown' | string
  search?: string
  platform?: string
  /** 模型白名单筛选：要求该行匹配到的唯一本地账号**同时**支持列表里的每一个模型（AND 语义） */
  models?: string[]
  match_status?: string
  rate_status?: string
  sort_by?: string
  sort_order?: 'asc' | 'desc'
  page?: number
  page_size?: number
}

export interface SupplierProviderAccountListResult {
  items: SupplierProviderAccount[]
  total: number
  page: number
  page_size: number
}

export interface SupplierAccountBatchTestRequest {
  account_ids: number[]
  model_ids_by_platform?: Record<string, string>
  model_ids_by_account?: Record<number, string>
  concurrency?: number
  timeout_per_account_seconds?: number
  timeout_seconds?: number
}

export interface SupplierProviderGroupSummary {
  group_count: number
  account_count: number
  linked_group_count: number
  unlinked_group_count: number
  rate_risk_count: number
  active_group_count: number
  removed_group_count: number
  created_key_group_count: number
  attention_group_count: number
}

export interface SupplierProviderGroupListResult {
  items: SupplierProviderGroup[]
  total: number
  page: number
  page_size: number
  summary: SupplierProviderGroupSummary
}

export interface SupplierProviderMonitorTarget {
  id: number
  provider_id: number
  provider_name: string
  /** false 表示供应商已停用或已删除，监控同步不会再遍历它，last_seen_at 会整批冻结 */
  provider_enabled: boolean
  monitor_key: string
  monitor_name: string
  monitor_provider: string
  primary_model: string
  /** null 表示上游没上报可用率，与真实 0% 区分 */
  availability_7d: number | null
  active: boolean
  last_seen_at: string
  /** 上游快照里不再出现该监控项的时刻，active 为 true 时是 null */
  inactive_at: string | null
  local_account_id?: number
  local_account_name?: string
  binding_groups: SupplierProviderAccountBindingGroup[]
}

export interface SupplierProviderMonitorTargetListResult {
  items: SupplierProviderMonitorTarget[]
  total: number
  page: number
  page_size: number
}

export type SupplierProviderMonitorTargetSort =
  | 'provider'
  | 'monitor_name'
  | 'binding'
  | 'availability'
  | 'last_seen'

export interface SupplierProviderMonitorTargetListParams {
  provider_id?: number
  active?: boolean
  search?: string
  /** 省略时后端按「供应商 → 未绑定优先 → 监控项名」排序 */
  sort?: SupplierProviderMonitorTargetSort
  order?: 'asc' | 'desc'
  page?: number
  page_size?: number
}

export interface SupplierBindableLocalAccount {
  id: number
  name: string
  platform: string
  provider_name: string
  groups: SupplierProviderAccountBindingGroup[]
}

export interface SupplierBindableLocalAccountListResult {
  items: SupplierBindableLocalAccount[]
  total: number
  page: number
  page_size: number
}

export interface SupplierBindableLocalAccountListParams {
  provider_id?: number
  platform?: string
  search?: string
  page?: number
  page_size?: number
}

export async function syncProvider(id: number, scope: SupplierSyncScope): Promise<SupplierProviderSyncResult> {
  const { data } = await apiClient.post<SupplierProviderSyncResult>(
    `/admin/supplier-management/providers/${id}/sync/${scope}`
  )
  return data
}

/** 使用 SSE 读取供应商同步过程，便于在页面展示打码、登录和数据写入等阶段。 */
export async function streamSupplierProviderSync(
  id: number,
  scope: SupplierSyncScope,
  options: SupplierSyncProgressStreamOptions,
): Promise<void> {
  let path = `/admin/supplier-management/providers/${id}/sync/${scope}/stream`
  if (options.params) {
    const search = new URLSearchParams(options.params).toString()
    if (search) path += `?${search}`
  }
  await readSupplierSyncProgressStream(path, options, '同步进度')
}

export type SupplierAuthStreamAction = 'relogin' | 'refresh-token'

/** 使用 SSE 读取手动重新登录或刷新 Token 过程，展示凭据校验、会话处理和写入阶段。 */
export async function streamSupplierProviderAuth(
  id: number,
  action: SupplierAuthStreamAction,
  options: SupplierSyncProgressStreamOptions,
): Promise<void> {
  await readSupplierSyncProgressStream(
    `/admin/supplier-management/providers/${id}/${action}/stream`,
    options,
    '登录进度',
  )
}

async function readSupplierSyncProgressStream(
  path: string,
  options: SupplierSyncProgressStreamOptions,
  failureLabel: string,
): Promise<void> {
  const token = localStorage.getItem('auth_token')
  const headers: HeadersInit = {
    Accept: 'text/event-stream',
    [ADMIN_UI_REQUEST_HEADER]: '1',
  }
  if (token) headers.Authorization = `Bearer ${token}`

  const requestInit: RequestInit = {
    method: 'POST',
    headers,
  }
  if (options.signal) requestInit.signal = options.signal

  const response = await fetch(buildApiUrl(path), requestInit)
  if (!response.ok) {
    const body = await response.text().catch(() => '')
    const detail = readableSupplierSyncError(body) || response.statusText || '未知错误'
    throw new Error(`${failureLabel}请求失败（${response.status}）：${detail}`)
  }
  if (!response.body) {
    throw new Error(`浏览器不支持读取${failureLabel}流`)
  }

  const reader = response.body.getReader()
  const decoder = new TextDecoder('utf-8')
  let buffer = ''

  try {
    while (true) {
      const { value, done } = await reader.read()
      if (done) {
        buffer += decoder.decode()
        if (buffer.trim()) emitSupplierSyncProgressBlock(buffer, options.onEvent)
        return
      }

      buffer += decoder.decode(value, { stream: true })
      buffer = buffer.replace(/\r\n/g, '\n')
      let separatorIndex = buffer.indexOf('\n\n')
      while (separatorIndex >= 0) {
        const block = buffer.slice(0, separatorIndex)
        buffer = buffer.slice(separatorIndex + 2)
        emitSupplierSyncProgressBlock(block, options.onEvent)
        separatorIndex = buffer.indexOf('\n\n')
      }
    }
  } finally {
    reader.releaseLock()
  }
}

function emitSupplierSyncProgressBlock(
  block: string,
  onEvent: (event: SupplierSyncProgressEvent) => void,
): void {
  const dataLines = block
    .split('\n')
    .map(line => line.endsWith('\r') ? line.slice(0, -1) : line)
    .filter(line => line.startsWith('data:'))
    .map(line => line.slice(5).trimStart())
  if (dataLines.length === 0) return

  let parsed: unknown
  try {
    parsed = JSON.parse(dataLines.join('\n'))
  } catch {
    throw new Error('同步进度事件格式无效')
  }
  if (!isSupplierSyncProgressEvent(parsed)) {
    throw new Error('同步进度事件内容无效')
  }
  onEvent(parsed)
}

function isSupplierSyncProgressEvent(value: unknown): value is SupplierSyncProgressEvent {
  if (!value || typeof value !== 'object') return false
  const event = value as Record<string, unknown>
  const stages: SupplierSyncProgressStage[] = [
    'prepare', 'captcha', 'session', 'login', 'accounts', 'groups',
    'balance', 'cost', 'persist', 'done', 'error',
  ]
  if (!stages.includes(event.stage as SupplierSyncProgressStage)) return false
  if (typeof event.message !== 'string' || typeof event.time !== 'string') return false
  return event.ok === undefined || typeof event.ok === 'boolean'
}

function readableSupplierSyncError(body: string): string {
  const raw = body.trim()
  if (!raw) return ''
  try {
    const parsed = JSON.parse(raw) as Record<string, unknown>
    const data = parsed.data && typeof parsed.data === 'object'
      ? parsed.data as Record<string, unknown>
      : undefined
    const message = parsed.message || parsed.error || data?.message
    if (typeof message === 'string' && message.trim()) return message.trim()
  } catch {
    // 非 JSON 响应直接使用截断后的文本，避免把整段代理页面塞进提示。
  }
  return raw.slice(0, 500)
}

export async function testProviderEndpoint(id: number, scope: Exclude<SupplierSyncScope, 'all'>): Promise<SupplierProviderEndpointTestResult> {
  const { data } = await apiClient.post<SupplierProviderEndpointTestResult>(
    `/admin/supplier-management/providers/${id}/test/${scope}`
  )
  return data
}

export async function listSupplierAccounts(params: SupplierProviderDataListParams = {}): Promise<SupplierProviderAccountListResult> {
  const { models, ...rest } = params
  const { data } = await apiClient.get<SupplierProviderAccountListResult>(
    '/admin/supplier-management/accounts',
    {
      params: {
        ...rest,
        // models 走「逗号分隔的单个参数」：axios 默认把数组序列化成 models[]=a&models[]=b，
        // 键名带方括号，后端的 c.QueryArray("models") 读不到。模型名不含逗号，拼接是安全的。
        models: models && models.length > 0 ? models.join(',') : undefined,
      },
    }
  )
  return data
}

export async function listSupplierMonitorTargets(
  params: SupplierProviderMonitorTargetListParams = {}
): Promise<SupplierProviderMonitorTargetListResult> {
  const { data } = await apiClient.get<SupplierProviderMonitorTargetListResult>(
    '/admin/supplier-management/monitor-targets',
    { params }
  )
  return data
}

export async function listSupplierBindableLocalAccounts(
  params: SupplierBindableLocalAccountListParams = {}
): Promise<SupplierBindableLocalAccountListResult> {
  const { data } = await apiClient.get<SupplierBindableLocalAccountListResult>(
    '/admin/supplier-management/monitor-targets/local-accounts',
    { params }
  )
  return data
}

export async function bindSupplierMonitorTarget(
  monitorTargetID: number,
  localAccountID: number
): Promise<{ monitor_target_id: number; local_account_id: number }> {
  const { data } = await apiClient.put<{ monitor_target_id: number; local_account_id: number }>(
    `/admin/supplier-management/monitor-targets/${monitorTargetID}/binding`,
    { local_account_id: localAccountID }
  )
  return data
}

export async function unbindSupplierMonitorTarget(
  monitorTargetID: number
): Promise<{ monitor_target_id: number }> {
  const { data } = await apiClient.delete<{ monitor_target_id: number }>(
    `/admin/supplier-management/monitor-targets/${monitorTargetID}/binding`
  )
  return data
}


export interface SupplierProviderMonitorAutoMatchResult {
  provider_id: number
  matched: number
  ambiguous: number
  skipped: number
  total: number
}

export async function autoMatchSupplierMonitorTargets(
  providerId?: number
): Promise<SupplierProviderMonitorAutoMatchResult> {
  const { data } = await apiClient.post<SupplierProviderMonitorAutoMatchResult>(
    '/admin/supplier-management/monitor-targets/auto-match',
    undefined,
    { params: providerId ? { provider_id: providerId } : undefined }
  )
  return data
}

export async function deleteSupplierAccount(id: number): Promise<{ account_id: number }> {
  const { data } = await apiClient.delete<{ account_id: number }>(
    `/admin/supplier-management/accounts/${id}`
  )
  return data
}

// 覆写某个上游账号行的备注（供应商账号管理页的「备注维护」）。
export async function updateSupplierAccountRemark(
  accountID: number,
  remark: string
): Promise<{ account_id: number; remark: string }> {
  const { data } = await apiClient.put<{ account_id: number; remark: string }>(
    `/admin/supplier-management/account-remarks/${accountID}`,
    { remark }
  )
  return data
}

// 行级「同步备注」：仅把上游 group_description 同步到已匹配本地账号的 notes。
export async function syncSupplierAccountRemark(
  accountID: number
): Promise<{ account_id: number; local_account_id?: number; remark?: string; status: string; message: string }> {
  const { data } = await apiClient.post<{
    account_id: number
    local_account_id?: number
    remark?: string
    status: string
    message: string
  }>(`/admin/supplier-management/account-remark-sync/${accountID}`)
  return data
}

export interface SupplierAccountRemarkBatchSyncItem {
  account_id: number
  local_account_id?: number
  remark?: string
  status: string
  message: string
}

export interface SupplierAccountRemarkBatchSyncResult {
  total: number
  synced: number
  skipped: number
  failed: number
  items: SupplierAccountRemarkBatchSyncItem[]
}

// 批量同步备注：逐条复用行级同步，单条失败不中断整批。
export async function syncSupplierAccountRemarkBatch(
  accountIDs: number[]
): Promise<SupplierAccountRemarkBatchSyncResult> {
  const { data } = await apiClient.post<SupplierAccountRemarkBatchSyncResult>(
    '/admin/supplier-management/account-remark-sync-batch',
    { account_ids: accountIDs }
  )
  return data
}

// 行级「一键创建本地账号」：实时按上游账号取密钥创建本地 API Key 账号并回写绑定。
export async function createSupplierAccountLocalAccount(
  accountID: number,
  platform?: string
): Promise<{
  account_id: number
  local_account_id: number
  local_account_name: string
  platform: string
  group_bound: boolean
  message: string
}> {
  const { data } = await apiClient.post<{
    account_id: number
    local_account_id: number
    local_account_name: string
    platform: string
    group_bound: boolean
    message: string
  }>(`/admin/supplier-management/account-local-create/${accountID}`, platform ? { platform } : {})
  return data
}

// 手动指定/清除某个上游账号绑定的本地账号（localAccountID 传 null 即解绑）。
// 自动绑定猜错时的兜底入口；绑定本身持久化在 supplier_provider_accounts.local_account_id。
export async function updateSupplierAccountLocalMapping(
  accountID: number,
  localAccountID: number | null
): Promise<{ account_id: number; local_account_id: number | null }> {
  const { data } = await apiClient.put<{ account_id: number; local_account_id: number | null }>(
    `/admin/supplier-management/account-local-mappings/${accountID}`,
    { local_account_id: localAccountID }
  )
  return data
}

export async function setSupplierLocalAccountPlatformOverride(
  localAccountID: number,
  platform: string
): Promise<{ local_account_id: number; platform_override: string }> {
  const { data } = await apiClient.put<{ local_account_id: number; platform_override: string }>(
    `/admin/supplier-management/accounts/${localAccountID}/platform-override`,
    { platform }
  )
  return data
}

export async function clearSupplierLocalAccountPlatformOverride(
  localAccountID: number
): Promise<{ local_account_id: number; platform_override: string }> {
  const { data } = await apiClient.delete<{ local_account_id: number; platform_override: string }>(
    `/admin/supplier-management/accounts/${localAccountID}/platform-override`
  )
  return data
}

export async function startSupplierAccountBatchTest(
  payload: SupplierAccountBatchTestRequest
): Promise<BatchAccountTestJob> {
  const { data } = await apiClient.post<BatchAccountTestJob>(
    '/admin/supplier-management/accounts/batch-test',
    payload,
    { timeout: 30 * 1000 }
  )
  return data
}

export async function getSupplierAccountBatchTestJob(jobID: string): Promise<BatchAccountTestJob> {
  const { data } = await apiClient.get<BatchAccountTestJob>(
    `/admin/supplier-management/accounts/batch-test/${jobID}`
  )
  return data
}

export async function cancelSupplierAccountBatchTestJob(jobID: string): Promise<BatchAccountTestJob> {
  const { data } = await apiClient.post<BatchAccountTestJob>(
    `/admin/supplier-management/accounts/batch-test/${jobID}/cancel`
  )
  return data
}

export type UpstreamModelBatchSyncMode = 'merge' | 'replace'

export interface UpstreamModelBatchSyncItem {
  account_id: number
  account_name?: string
  platform?: string
  status: string
  /** 进度条阶段：queued / fetching / enriching / applying / done；终态恒为 done */
  phase?: string
  /** 进度条百分比（0-100）；终态恒为 100 */
  progress?: number
  error_message?: string
  upstream_total: number
  added: number
  removed: number
  final_count: number
  current_count: number
  /** 同步后原样保留的手写别名映射条数（两种模式都不动它们） */
  custom_mapping_kept: number
  warnings?: UpstreamModelSyncWarning[]
}

export interface UpstreamModelBatchSyncResult {
  total: number
  success: number
  failed: number
  mode: UpstreamModelBatchSyncMode
  applied: boolean
  results: UpstreamModelBatchSyncItem[]
}

/**
 * 批量同步所选账号的上游支持模型（入口在供应商账号页）
 * @param payload.account_ids - 本地账号 ID
 * @param payload.mode - 'merge' 保留现有白名单并追加，'replace' 换成上游列表
 * @param payload.apply - false 只返回预览，不写白名单
 */
export async function syncUpstreamModelsBatch(payload: {
  account_ids: number[]
  mode: UpstreamModelBatchSyncMode
  apply: boolean
}): Promise<UpstreamModelBatchSyncResult> {
  const { data } = await apiClient.post<UpstreamModelBatchSyncResult>(
    '/admin/supplier-management/accounts/models/sync-upstream/batch',
    payload
  )
  return data
}

export type UpstreamModelBatchSyncJobStatus =
  | 'queued'
  | 'running'
  | 'cancelling'
  | 'completed'
  | 'cancelled'
  | 'failed'

/** 批量同步任务快照：弹窗的逐账号进度条靠轮询它拿到中间态。 */
export interface UpstreamModelBatchSyncJob {
  job_id: string
  status: UpstreamModelBatchSyncJobStatus
  total: number
  completed: number
  success: number
  failed: number
  mode: UpstreamModelBatchSyncMode
  applied: boolean
  results: UpstreamModelBatchSyncItem[]
  error_message?: string
  created_at?: string
  started_at?: string
  finished_at?: string
}

export type UpstreamModelBatchSyncJobPayload = {
  account_ids: number[]
  mode: UpstreamModelBatchSyncMode
  apply: boolean
}

/**
 * 启动批量同步任务并立即返回任务快照（入口在供应商账号页）
 *
 * 参数与 syncUpstreamModelsBatch 一致，区别是不阻塞等结果：同步弹窗要逐账号显示进度条，
 * 而「正在拉上游 / 正在写白名单」这类中间态只有轮询本任务才拿得到。
 */
export async function startSyncUpstreamModelsBatchJob(
  payload: UpstreamModelBatchSyncJobPayload
): Promise<UpstreamModelBatchSyncJob> {
  const { data } = await apiClient.post<UpstreamModelBatchSyncJob>(
    '/admin/supplier-management/accounts/models/sync-upstream/batch/jobs',
    payload
  )
  return data
}

export async function getSyncUpstreamModelsBatchJob(
  jobID: string
): Promise<UpstreamModelBatchSyncJob> {
  const { data } = await apiClient.get<UpstreamModelBatchSyncJob>(
    `/admin/supplier-management/accounts/models/sync-upstream/batch/jobs/${jobID}`
  )
  return data
}

export async function cancelSyncUpstreamModelsBatchJob(
  jobID: string
): Promise<UpstreamModelBatchSyncJob> {
  const { data } = await apiClient.post<UpstreamModelBatchSyncJob>(
    `/admin/supplier-management/accounts/models/sync-upstream/batch/jobs/${jobID}/cancel`
  )
  return data
}

export interface SupplierAccountGroupBindRequest {
  account_ids: number[]
  group_ids: number[]
  /** 用户已确认混合渠道风险时才置位；默认由后端拦截并返回原因。 */
  skip_mixed_channel_check?: boolean
}

/** bound = 已追加绑定；unchanged = 本来就在这些分组里；failed = 该账号被守卫拦下。 */
export type SupplierAccountGroupBindStatus = 'bound' | 'unchanged' | 'failed'

export interface SupplierAccountGroupBindItemResult {
  account_id: number
  status: SupplierAccountGroupBindStatus
  /** 写入后该账号的完整分组集合（并集结果）。 */
  group_ids: number[]
  /** 本次新追加的分组。 */
  added: number[]
  error?: string
}

export interface SupplierAccountGroupBindResult {
  bound: number
  unchanged: number
  failed: number
  results: SupplierAccountGroupBindItemResult[]
}

/**
 * 把所选分组「追加」绑定到所选本地账号上。
 *
 * 后端语义是并集：账号原有分组保留，只补齐缺少的那些。与单账号「编辑绑定」的整体替换不同，
 * 批量入口的意图是「让这批账号也加入这个分组」，替换会把它们从其它分组里摘掉。
 */
export async function batchBindSupplierAccountGroups(
  payload: SupplierAccountGroupBindRequest
): Promise<SupplierAccountGroupBindResult> {
  const { data } = await apiClient.post<SupplierAccountGroupBindResult>(
    '/admin/supplier-management/accounts/batch-bind-groups',
    payload,
    { timeout: 60 * 1000 }
  )
  return data
}

export interface SupplierProviderGroupHealthTrendPoint {
  time: string
  availability: number
  latency: number
  tested_account_count: number
  tone: 'green' | 'yellow' | 'red' | 'gray'
}

export interface SupplierProviderGroupHealthTrend {
  group_id: number
  source: 'supplier_account_health_guard' | string
  availability: number
  latency: number
  time: string
  trend: SupplierProviderGroupHealthTrendPoint[]
}

export async function listSupplierGroupHealthTrends(
  groupIds: number[],
  period = '90m'
): Promise<SupplierProviderGroupHealthTrend[]> {
  const { data } = await apiClient.get<SupplierProviderGroupHealthTrend[]>(
    '/admin/supplier-management/groups/health-trends',
    { params: { group_ids: groupIds.join(','), period } }
  )
  return data
}
export async function getLocalMonitorStatus(params?: {
  period?: string
  board?: string
}): Promise<unknown> {
  const { data } = await apiClient.get<unknown>(buildGatewayUrl('/api/llm-monitor/local-status'), {
    params: {
      period: params?.period || '90m',
      board: params?.board || 'hot'
    }
  })
  return data
}
export async function listSupplierGroups(params: SupplierProviderDataListParams = {}): Promise<SupplierProviderGroupListResult> {
  const { data } = await apiClient.get<SupplierProviderGroupListResult>(
    '/admin/supplier-management/groups',
    { params }
  )
  return data
}

export async function updateSupplierGroupMapping(
  id: number,
  localGroupId: number | null
): Promise<{ group_id: number; local_group_id: number | null }> {
  const { data } = await apiClient.put<{ group_id: number; local_group_id: number | null }>(
    `/admin/supplier-management/groups/${id}/mapping`,
    { local_group_id: localGroupId }
  )
  return data
}

export async function setSupplierLocalGroupPlatformOverride(
  localGroupID: number,
  platform: string
): Promise<{ local_group_id: number; platform_override: string }> {
  const { data } = await apiClient.put<{ local_group_id: number; platform_override: string }>(
    `/admin/supplier-management/local-groups/${localGroupID}/platform-override`,
    { platform }
  )
  return data
}

export async function clearSupplierLocalGroupPlatformOverride(
  localGroupID: number
): Promise<{ local_group_id: number; platform_override: string }> {
  const { data } = await apiClient.delete<{ local_group_id: number; platform_override: string }>(
    `/admin/supplier-management/local-groups/${localGroupID}/platform-override`
  )
  return data
}

export async function deleteSupplierGroup(id: number): Promise<{ group_id: number }> {
  const { data } = await apiClient.delete<{ group_id: number }>(
    `/admin/supplier-management/groups/${id}`
  )
  return data
}

export async function autoMatchSupplierGroups(providerId?: number): Promise<SupplierGroupAutoMatchResult> {
  const { data } = await apiClient.post<SupplierGroupAutoMatchResult>(
    '/admin/supplier-management/groups/auto-match',
    undefined,
    { params: providerId ? { provider_id: providerId } : undefined }
  )
  return data
}

export async function updateSupplierGroupAutoMatchPolicy(
  id: number,
  ignored: boolean
): Promise<SupplierGroupAutoMatchResult> {
  const { data } = await apiClient.put<SupplierGroupAutoMatchResult>(
    `/admin/supplier-management/groups/${id}/auto-match-policy`,
    { ignored }
  )
  return data
}

export async function updateSupplierGroupRateGuard(
	id: number,
	selected: boolean
): Promise<{ group_id: number; selected: boolean }> {
	const { data } = await apiClient.put<{ group_id: number; selected: boolean }>(
		`/admin/supplier-management/groups/${id}/rate-guard`,
		{ selected }
	)
	return data
}

export async function updateSupplierGroupRateGuardEnabled(
	id: number,
	enabled: boolean
): Promise<{ group_id: number; enabled: boolean }> {
	const { data } = await apiClient.put<{ group_id: number; enabled: boolean }>(
		`/admin/supplier-management/groups/${id}/rate-guard-enabled`,
		{ enabled }
	)
	return data
}

export async function resolveSupplierGroupNameChange(
  id: number,
  action: 'keep_local' | 'sync_local_name'
): Promise<{ group_id: number; action: string }> {
  const { data } = await apiClient.post<{ group_id: number; action: string }>(
    `/admin/supplier-management/groups/${id}/name-change/resolve`,
    { action }
  )
  return data
}

export const supplierProviderDataAPI = {
  syncProvider,
  testProviderEndpoint,
  listSupplierAccounts,
  listSupplierMonitorTargets,
  listSupplierBindableLocalAccounts,
  bindSupplierMonitorTarget,
  unbindSupplierMonitorTarget,
  autoMatchSupplierMonitorTargets,
  deleteSupplierAccount,
  updateSupplierAccountRemark,
  syncSupplierAccountRemark,
  syncSupplierAccountRemarkBatch,
  createSupplierAccountLocalAccount,
  setSupplierLocalAccountPlatformOverride,
  clearSupplierLocalAccountPlatformOverride,
  startSupplierAccountBatchTest,
  getSupplierAccountBatchTestJob,
  cancelSupplierAccountBatchTestJob,
  batchBindSupplierAccountGroups,
  listSupplierGroups,
  updateSupplierGroupMapping,
  setSupplierLocalGroupPlatformOverride,
  clearSupplierLocalGroupPlatformOverride,
  deleteSupplierGroup,
  autoMatchSupplierGroups,
  updateSupplierGroupAutoMatchPolicy,
	updateSupplierGroupRateGuard,
	updateSupplierGroupRateGuardEnabled,
  resolveSupplierGroupNameChange,
}

export default supplierProviderDataAPI
