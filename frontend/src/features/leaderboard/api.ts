import { apiClient } from '@/api/client'

export interface RechargeLeaderboardEntry {
  rank: number
  user_id: number
  name: string
  total_recharged: number
  is_me: boolean
}

export interface RechargeLeaderboard {
  period?: 'week' | 'month'
  entries: RechargeLeaderboardEntry[]
  my_rank: number
  my_total_recharged: number
}

export interface LeaderboardScoreEntry {
  rank: number
  user_id: number
  name: string
  points: number
  days: number
  is_me: boolean
}

export interface PointsLeaderboard {
  entries: LeaderboardScoreEntry[]
  my_rank: number
  my_points: number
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

export interface LeaderboardRuleSettings {
  mask_prefix_length: number
  updated_at?: string
  updated_by?: number
}

/** 获取积分榜（按积分流水累计获得积分排序） */
export async function getPointsLeaderboard(): Promise<PointsLeaderboard> {
  const { data } = await apiClient.get<PointsLeaderboard>('/leaderboards/points')
  return data
}

/** 获取充值总榜；传入周期时获取对应周期的充值榜（含手动调整额度） */
export async function getRechargeLeaderboard(period?: 'week' | 'month'): Promise<RechargeLeaderboard> {
  const { data } = await apiClient.get<RechargeLeaderboard>('/leaderboards/recharge', {
    params: period ? { period } : undefined
  })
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

/** 管理端：读取排行榜脱敏规则配置 */
export async function getLeaderboardRuleSettings(): Promise<LeaderboardRuleSettings> {
  const { data } = await apiClient.get<LeaderboardRuleSettings>('/admin/leaderboards/rules')
  return data
}

/** 管理端：保存排行榜脱敏规则配置 */
export async function updateLeaderboardRuleSettings(
  payload: Pick<LeaderboardRuleSettings, 'mask_prefix_length'>
): Promise<LeaderboardRuleSettings> {
  const { data } = await apiClient.put<LeaderboardRuleSettings>('/admin/leaderboards/rules', payload)
  return data
}
