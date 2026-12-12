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
  /** 上游减本地；本地取不到时为 null，不能按 0 参与比较。 */
  delta?: number | null
  /** 该账号当天是否存在 active 超额事件。 */
  has_active_alert: boolean
  /** 前端表格行键：账号 + 日期，由页面拼出，后端不返回。 */
  row_key?: string
}

export interface SupplierAccountCostSummary {
  upstream_cost: number
  local_cost: number
  delta: number
  overrun_days: number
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
  | 'delta'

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
