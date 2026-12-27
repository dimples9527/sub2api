import { apiClient } from '../client'
import type { BasePaginationResponse } from '@/types'

export type SupplierBalanceAlertEventType = 'balance_low' | 'balance_recovered' | 'balance_depletion_expected'
export type SupplierBalanceAlertEventStatus = 'active' | 'resolved'
export type SupplierBalanceAlertScanStatus = 'never' | 'ok' | 'skipped' | 'error'

export interface SupplierBalanceDepletionGlobalSettings {
  enabled: boolean
  window_seconds: number
  depletion_minutes: number
  min_drop: string
  updated_at: string
}

export interface SupplierBalanceDepletionGlobalSettingsInput {
  enabled: boolean
  window_seconds: number
  depletion_minutes: number
  min_drop: string
}

export interface SupplierBalanceAlertConfig {
  id: number
  provider_id: number
  provider_code: string
  provider_name: string
  provider_type: string
  provider_enabled: boolean
  enabled: boolean
  threshold: string
  cooldown_seconds: number
  depletion_enabled: boolean
  depletion_window_seconds: number
  depletion_minutes: number
  depletion_min_drop: string
  depletion_enabled_override?: boolean | null
  depletion_window_seconds_override?: number | null
  depletion_minutes_override?: number | null
  depletion_min_drop_override?: string | null
  last_scan_at?: string
  last_balance?: string
  last_scan_status: SupplierBalanceAlertScanStatus | string
  last_scan_error?: string
  created_at: string
  updated_at: string
}

export interface SupplierBalanceAlertConfigInput {
  enabled: boolean
  threshold: string
  cooldown_seconds: number
  depletion_enabled_override?: boolean | null
  depletion_window_seconds_override?: number | null
  depletion_minutes_override?: number | null
  depletion_min_drop_override?: string | null
}

export interface SupplierBalanceAlertEvent {
  id: number
  provider_id: number
  provider_code: string
  provider_name: string
  provider_type: string
  event_type: SupplierBalanceAlertEventType | string
  status: SupplierBalanceAlertEventStatus | string
  balance: string
  threshold: string
  depletion_eta_minutes?: string
  burn_rate_per_hour?: string
  window_seconds?: number
  observed_at: string
  resolved_at?: string
  last_seen_at: string
  created_at: string
  updated_at: string
}

export interface SupplierBalanceAlertEventListParams {
  provider_id?: number
  event_type?: SupplierBalanceAlertEventType | ''
  status?: SupplierBalanceAlertEventStatus | ''
  page?: number
  page_size?: number
}

export interface SupplierBalanceAlertScanProviderResult {
  provider_id: number
  provider_name: string
  status: string
  balance?: string
  event_type?: string
  message?: string
}

export interface SupplierBalanceAlertScanResult {
  started_at: string
  finished_at: string
  checked: number
  skipped: number
  triggered: number
  recovered: number
  depletion_triggered: number
  failed: number
  providers: SupplierBalanceAlertScanProviderResult[]
}

function compactParams(params: object): Record<string, unknown> | undefined {
  const entries = Object.entries(params).filter(([, value]) => value !== undefined && value !== '')
  return entries.length > 0 ? Object.fromEntries(entries) : undefined
}

export async function getSupplierBalanceDepletionGlobalSettings(): Promise<SupplierBalanceDepletionGlobalSettings> {
  const { data } = await apiClient.get<SupplierBalanceDepletionGlobalSettings>(
    '/admin/supplier-management/balance-alert/depletion-settings'
  )
  return data
}

export async function updateSupplierBalanceDepletionGlobalSettings(
  input: SupplierBalanceDepletionGlobalSettingsInput
): Promise<SupplierBalanceDepletionGlobalSettings> {
  const { data } = await apiClient.put<SupplierBalanceDepletionGlobalSettings>(
    '/admin/supplier-management/balance-alert/depletion-settings',
    input
  )
  return data
}

export async function listSupplierBalanceAlertConfigs(providerId?: number): Promise<{ items: SupplierBalanceAlertConfig[] }> {
  const { data } = await apiClient.get<{ items: SupplierBalanceAlertConfig[] }>(
    '/admin/supplier-management/balance-alert/configs',
    { params: providerId ? { provider_id: providerId } : undefined }
  )
  return data
}

export async function updateSupplierBalanceAlertConfig(
  providerId: number,
  input: SupplierBalanceAlertConfigInput
): Promise<SupplierBalanceAlertConfig> {
  const { data } = await apiClient.put<SupplierBalanceAlertConfig>(
    `/admin/supplier-management/balance-alert/configs/${providerId}`,
    input
  )
  return data
}

export async function scanSupplierBalanceAlerts(): Promise<SupplierBalanceAlertScanResult> {
  const { data } = await apiClient.post<SupplierBalanceAlertScanResult>(
    '/admin/supplier-management/balance-alert/scan'
  )
  return data
}

export async function listSupplierBalanceAlertEvents(
  params: SupplierBalanceAlertEventListParams = {}
): Promise<BasePaginationResponse<SupplierBalanceAlertEvent>> {
  const { data } = await apiClient.get<BasePaginationResponse<SupplierBalanceAlertEvent>>(
    '/admin/supplier-management/balance-alert/events',
    { params: compactParams(params) }
  )
  return data
}

export async function deleteSupplierBalanceAlertEvent(id: number): Promise<{ event_id: number }> {
  const { data } = await apiClient.delete<{ event_id: number }>(
    `/admin/supplier-management/balance-alert/events/${id}`
  )
  return data
}

export const supplierBalanceAlertAPI = {
  getSupplierBalanceDepletionGlobalSettings,
  updateSupplierBalanceDepletionGlobalSettings,
  listSupplierBalanceAlertConfigs,
  updateSupplierBalanceAlertConfig,
  scanSupplierBalanceAlerts,
  listSupplierBalanceAlertEvents,
  deleteSupplierBalanceAlertEvent,
}

export default supplierBalanceAlertAPI
