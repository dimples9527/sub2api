import { apiClient } from '../client'

/** 某个上游账号在某一天的成本对比行。 */
export interface SupplierAccountCostItem {
  stat_date: string
  provider_id: number
  provider_name: string
  account_id: number
  account_name: string
  upstream_account_key: string
  upstream_cost?: number
  local_cost?: number
  /** 收益 = 本地成本 - 上游成本；正数为收益，负数为亏损。本地取不到时为 null。 */
  profit?: number | null
  /** 该账号当天是否存在 active 超额事件。 */
  has_active_alert: boolean
  /** 前端表格行键：账号 + 日期，由页面拼出，后端不返回。 */
  row_key?: string
}

export interface SupplierAccountCostSummary {
  upstream_cost: number
  local_cost: number
  /** 收益合计（本地 - 上游），正数为整体有收益。 */
  profit: number
  /** 亏损且亏损额超过账号阈值的行数，即真正会触发预警的天数。 */
  loss_alert_days: number
  account_count: number
}

export interface SupplierAccountCostListResult {
  items: SupplierAccountCostItem[]
  total: number
  page: number
  page_size: number
  summary: SupplierAccountCostSummary
}

export type SupplierAccountCostSortKey =
  | 'stat_date'
  | 'account_name'
  | 'provider_name'
  | 'upstream_cost'
  | 'local_cost'
  | 'profit'

export interface SupplierAccountCostListParams {
  provider_id?: number
  account_id?: number
  search?: string
  start_date?: string
  end_date?: string
  only_overrun?: boolean
  sort_by?: SupplierAccountCostSortKey
  sort_order?: 'asc' | 'desc'
  page?: number
  page_size?: number
}

export type SupplierAccountCostAlertEventType = 'account_cost_overrun' | 'account_cost_recovered'
export type SupplierAccountCostAlertStatus = 'active' | 'resolved'

export interface SupplierAccountCostAlertEvent {
  id: number
  provider_id: number
  provider_name: string
  account_id: number
  account_name: string
  upstream_key: string
  event_type: SupplierAccountCostAlertEventType
  status: SupplierAccountCostAlertStatus
  stat_date: string
  upstream_cost: number
  local_cost: number
  overrun_amount: number
  threshold: number
  observed_at: string
  resolved_at?: string | null
  last_seen_at: string
}

export interface SupplierAccountCostAlertListResult {
  items: SupplierAccountCostAlertEvent[]
  total: number
  page: number
  page_size: number
}

export type SupplierAccountCostAlertSortKey = 'observed_at' | 'account_name' | 'overrun_amount' | 'threshold' | 'stat_date'

export interface SupplierAccountCostAlertListParams {
  provider_id?: number
  account_id?: number
  status?: SupplierAccountCostAlertStatus
  start_date?: string
  end_date?: string
  sort_by?: SupplierAccountCostAlertSortKey
  sort_order?: 'asc' | 'desc'
  page?: number
  page_size?: number
}

export async function listAccountCosts(
  params: SupplierAccountCostListParams = {}
): Promise<SupplierAccountCostListResult> {
  const { data } = await apiClient.get<SupplierAccountCostListResult>(
    '/admin/supplier-management/account-costs',
    { params: { ...params, only_overrun: params.only_overrun ? 'true' : undefined } }
  )
  return data
}

export async function listAccountCostAlerts(
  params: SupplierAccountCostAlertListParams = {}
): Promise<SupplierAccountCostAlertListResult> {
  const { data } = await apiClient.get<SupplierAccountCostAlertListResult>(
    '/admin/supplier-management/account-cost-events',
    { params }
  )
  return data
}

/** 账号级超额的全局默认阈值。 */
export interface SupplierAccountCostAlertSettings {
  amount: number
  updated_at?: string
}

/** 单个上游账号的阈值覆盖，优先于全局默认。 */
export interface SupplierAccountCostAlertOverride {
  account_id: number
  account_name: string
  upstream_account_key: string
  provider_id: number
  provider_name: string
  amount: number
  updated_at?: string
}

export async function getAccountCostAlertSettings(): Promise<SupplierAccountCostAlertSettings> {
  const { data } = await apiClient.get<SupplierAccountCostAlertSettings>(
    '/admin/supplier-management/cost-alert/account-settings'
  )
  return data
}

export async function updateAccountCostAlertSettings(amount: number): Promise<SupplierAccountCostAlertSettings> {
  const { data } = await apiClient.put<SupplierAccountCostAlertSettings>(
    '/admin/supplier-management/cost-alert/account-settings',
    { amount: String(amount) }
  )
  return data
}

export async function listAccountCostAlertOverrides(): Promise<SupplierAccountCostAlertOverride[]> {
  const { data } = await apiClient.get<SupplierAccountCostAlertOverride[]>(
    '/admin/supplier-management/cost-alert/account-overrides'
  )
  return data ?? []
}

export async function upsertAccountCostAlertOverride(
  accountID: number,
  amount: number
): Promise<SupplierAccountCostAlertOverride> {
  const { data } = await apiClient.put<SupplierAccountCostAlertOverride>(
    '/admin/supplier-management/cost-alert/account-overrides',
    { account_id: accountID, amount: String(amount) }
  )
  return data
}

export async function deleteAccountCostAlertOverride(accountID: number): Promise<void> {
  await apiClient.delete(`/admin/supplier-management/cost-alert/account-overrides/${accountID}`)
}

/** 上游花费去向分析：某个上游账号在某一天的额外上游花费。 */
export interface SupplierAccountCostAttributionRow {
  stat_date: string
  provider_id: number
  provider_name: string
  account_id: number
  account_name: string
  upstream_account_key: string
  local_account_id: number
  local_account_name: string
  local_account_schedulable: boolean
  upstream_cost: number
  upstream_rate: number
  usage_cost: number
  expected_cost: number
  extra_cost: number
  standard_cost: number
  revenue: number
  requests: number
  health_test_count: number
  health_failed_count: number
  health_models: string
  last_health_checked_at?: string | null
  reason_code: string
}

export interface SupplierAccountCostAttributionSummary {
  upstream_cost: number
  expected_cost: number
  usage_cost: number
  extra_cost: number
  total_accounts: number
  abnormal_account_count: number
  idle_account_count: number
  health_test_count: number
}

export interface SupplierAccountCostAttributionResult {
  date: string
  items: SupplierAccountCostAttributionRow[]
  summary: SupplierAccountCostAttributionSummary
}

export interface SupplierAccountCostAttributionParams {
  date?: string
  provider_id?: number
  search?: string
  only_abnormal?: boolean
}

export async function listAccountCostAttribution(
  params: SupplierAccountCostAttributionParams = {}
): Promise<SupplierAccountCostAttributionResult> {
  const { data } = await apiClient.get<SupplierAccountCostAttributionResult>(
    '/admin/supplier-management/account-cost-attribution',
    { params: { ...params, only_abnormal: params.only_abnormal ? 'true' : undefined } }
  )
  return data
}
