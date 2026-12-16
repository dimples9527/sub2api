import { apiClient } from './client'

export interface CheckInMilestone {
  day: number
  reward: number
  label_zh: string
  label_en: string
}

export interface CheckInStatus {
  today: string
  checked_today: boolean
  streak: number
  total_days: number
  month_days: number
  earned: number
  records: string[]
  milestones: CheckInMilestone[]
  next_milestone: CheckInMilestone | null
  days_to_next: number
}

export interface CheckInRankEntry {
  rank: number
  user_id: number
  name: string
  total: number
  month: number
  streak: number
  is_me: boolean
}

export interface CheckInLeaderboard {
  period: 'total' | 'month'
  entries: CheckInRankEntry[]
  my_rank: number
}

/** 获取签到状态 */
export async function getCheckInStatus(): Promise<CheckInStatus> {
  const { data } = await apiClient.get<CheckInStatus>('/check-in/status')
  return data
}

/** 执行今日签到 */
export async function checkInNow(): Promise<CheckInStatus> {
  const { data } = await apiClient.post<CheckInStatus>('/check-in')
  return data
}

/** 获取签到榜单 */
export async function getCheckInLeaderboard(period: 'total' | 'month'): Promise<CheckInLeaderboard> {
  const { data } = await apiClient.get<CheckInLeaderboard>('/check-in/leaderboard', {
    params: { period }
  })
  return data
}

/** 管理端：读取签到档位与文案配置 */
export async function getCheckInConfig(): Promise<{ daily_reward: number; tiers: CheckInMilestone[] }> {
  const { data } = await apiClient.get<{ daily_reward: number; tiers: CheckInMilestone[] }>(
    '/admin/settings/check-in'
  )
  return data
}

/** 管理端：保存签到档位与文案配置 */
export async function updateCheckInConfig(
  payload: { daily_reward: number; tiers: CheckInMilestone[] }
): Promise<{ daily_reward: number; tiers: CheckInMilestone[] }> {
  const { data } = await apiClient.put<{ daily_reward: number; tiers: CheckInMilestone[] }>(
    '/admin/settings/check-in',
    payload
  )
  return data
}

export interface SuspiciousCheckInUser {
  user_id: number
  email: string
  username: string
  total_recharged: number
  balance: number
  checkins: number
  last_checkin: string
  last_recharge: string
  streak: number
  recharge_state: 'never' | 'exhausted' | 'inactive'
}

export interface SuspiciousCheckInResult {
  items: SuspiciousCheckInUser[]
  total: number
  page: number
  page_size: number
}

export interface SuspiciousCheckInQuery {
  window_days?: number
  min_checkins?: number
  recharge_state?: 'all' | 'never' | 'exhausted'
  page?: number
  page_size?: number
}

/** 管理端：未充值但高频签到的用户名单 */
export async function getSuspiciousCheckInUsers(
  query: SuspiciousCheckInQuery
): Promise<SuspiciousCheckInResult> {
  const { data } = await apiClient.get<SuspiciousCheckInResult>(
    '/admin/settings/check-in/suspicious',
    { params: query }
  )
  return data
}

/** 管理端：导出可疑用户 CSV */
export async function exportSuspiciousCheckInUsers(
  query: SuspiciousCheckInQuery
): Promise<Blob> {
  const response = await apiClient.get('/admin/settings/check-in/suspicious/export', {
    params: query,
    responseType: 'blob'
  })
  return response.data
}

export const checkInAPI = {
  getCheckInStatus,
  checkInNow,
  getCheckInLeaderboard,
  getCheckInConfig,
  updateCheckInConfig,
  getSuspiciousCheckInUsers,
  exportSuspiciousCheckInUsers
}

export default checkInAPI
