import { apiClient } from '@/api/client'

export interface RechargeLeaderboardEntry {
  rank: number
  user_id: number
  name: string
  total_recharged: number
  is_me: boolean
}

export interface RechargeLeaderboard {
  entries: RechargeLeaderboardEntry[]
  my_rank: number
  my_total_recharged: number
}

export interface LeaderboardAccessSettings {
  default_allowed: boolean
  allow_user_ids: number[]
  deny_user_ids: number[]
  updated_at?: string
  updated_by?: number
}

export interface LeaderboardAccessStatus {
  allowed: boolean
}

/** 获取充值总榜（含手动调整额度） */
export async function getRechargeLeaderboard(): Promise<RechargeLeaderboard> {
  const { data } = await apiClient.get<RechargeLeaderboard>('/leaderboards/recharge')
  return data
}

/** 当前用户是否有权访问排行榜页面 */
export async function getLeaderboardAccess(): Promise<LeaderboardAccessStatus> {
  const { data } = await apiClient.get<LeaderboardAccessStatus>('/leaderboards/access')
  return data
}

/** 管理端：读取排行榜可见性配置 */
export async function getLeaderboardAccessSettings(): Promise<LeaderboardAccessSettings> {
  const { data } = await apiClient.get<LeaderboardAccessSettings>('/admin/leaderboards/access')
  return data
}

/** 管理端：保存排行榜可见性配置 */
export async function updateLeaderboardAccessSettings(
  payload: Pick<LeaderboardAccessSettings, 'default_allowed' | 'allow_user_ids' | 'deny_user_ids'>
): Promise<LeaderboardAccessSettings> {
  const { data } = await apiClient.put<LeaderboardAccessSettings>('/admin/leaderboards/access', payload)
  return data
}
