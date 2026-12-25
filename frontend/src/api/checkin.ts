import { apiClient } from './client'

export interface CheckInMilestone {
  day: number
  points: number
  label_zh?: string
  label_en?: string
}

export interface CheckInStatus {
  today: string
  checked_today: boolean
  streak: number
  total_days: number
  month_days: number
  points_balance: number
  points_earned: number
  month_points: number
  points_awarded: number
  points_by_date: Record<string, number>
  daily_points_min: number
  daily_points_max: number
  exchange_points_per_unit: number
  min_redeem_points: number
  redeem_step_points: number
  records: string[]
  milestones: CheckInMilestone[]
  next_milestone: CheckInMilestone | null
  days_to_next: number
}

export interface CheckInTierConfig {
  day: number
  points: number
  label_zh: string
  label_en: string
}

export interface CheckInExchangeConfig {
  points_per_unit: number
  min_redeem_points: number
  step_points: number
}

export interface CheckInConfig {
  daily_points_min: number
  daily_points_max: number
  tiers: CheckInTierConfig[]
  exchange: CheckInExchangeConfig
}

export interface CheckInRedeemResult {
  points_deducted: number
  amount_added: number
  points_balance: number
  balance: number
}

/** 积分流水明细中的一条（kind: checkin=签到 / lucky=转盘翻倍 / full_month=满勤 / makeup=补签消耗 / redeem=兑换消耗） */
export interface CheckInLedgerEntry {
  id: number
  delta: number
  balance_after: number
  kind: 'checkin' | 'redeem' | string
  ref: string
  amount: number
  // 兑换到账前后的余额快照；历史数据为 0（未记录）
  balance_before_amount: number
  balance_after_amount: number
  created_at: string
}

export interface CheckInPointsLedger {
  items: CheckInLedgerEntry[]
  total: number
  page: number
  page_size: number
  points_balance: number
  points_earned: number
  points_redeemed: number
}

export interface CheckInRankEntry {
  rank: number
  user_id: number
  name: string
  total: number
  month: number
  points: number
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

/** 执行今日签到（返回实际获得的随机/档位积分） */
export async function checkInNow(): Promise<CheckInStatus> {
  const { data } = await apiClient.post<CheckInStatus>('/check-in')
  return data
}

/** 积分兑换余额（网页端登录用户操作） */
export async function redeemCheckInPoints(points: number): Promise<CheckInRedeemResult> {
  const { data } = await apiClient.post<CheckInRedeemResult>('/check-in/points/redeem', { points })
  return data
}

/** 积分流水明细（分页） */
export async function getCheckInPointsLedger(
  page = 1,
  pageSize = 20
): Promise<CheckInPointsLedger> {
  const { data } = await apiClient.get<CheckInPointsLedger>('/check-in/points/ledger', {
    params: { page, page_size: pageSize }
  })
  return data
}

// ===== 签到互动功能 =====

export interface MakeupResult {
  date: string
  points_cost: number
  points_balance: number
  makeups_used: number
}

export interface LuckyDrawResult {
  reward_type: 'multiplier' | 'fixed'
  multiplier: number
  fixed_points: number
  label_zh: string
  label_en: string
  base_points: number
  extra_points: number
  already_draw: boolean
}

export interface FullMonthStatus {
  days: number
  total_days: number
  reward: number
  claimed: boolean
  all_signed: boolean
}

export interface Achievement {
  id: string
  type: 'streak' | 'total'
  days: number
  icon: string
  label_zh: string
  label_en: string
  unlocked: boolean
  progress: number
}

export interface LuckyDrawOptionView {
  reward_type: 'multiplier' | 'fixed'
  multiplier: number
  fixed_points: number
  weight: number
  probability: number
  label_zh: string
  label_en: string
  extra_points: number
}

export interface LuckyDrawStatus {
  enabled: boolean
  checked_today: boolean
  can_draw: boolean
  drawn_today: boolean
  reward_type: 'multiplier' | 'fixed'
  multiplier: number
  fixed_points: number
  base_points: number
  extra_points: number
  options: LuckyDrawOptionView[]
}

export interface LuckyDrawOption {
  reward_type: 'multiplier' | 'fixed'
  multiplier: number
  fixed_points: number
  weight: number
  label_zh: string
  label_en: string
}

export interface CheckInAchievementDef {
  id: string
  type: 'streak' | 'total' | string
  days: number
  icon: string
  label_zh: string
  label_en: string
}

/** 管理端：签到互动功能配置（转盘 / 补签 / 满勤 / 成就） */
export interface CheckInEngagementConfig {
  makeup_enabled: boolean
  makeup_points_cost: number
  makeup_per_month: number
  makeup_max_days: number
  makeup_tier_days_block: boolean
  lucky_draw_enabled: boolean
  lucky_draw_options: LuckyDrawOption[]
  full_month_enabled: boolean
  full_month_points: number
  achievements: CheckInAchievementDef[]
}

export interface EngagementData {
  achievements: Achievement[]
  heatmap: Record<string, number>
  full_month: FullMonthStatus
  lucky_draw?: LuckyDrawStatus
}

/** 补签指定日期 */
export async function makeupCheckIn(date: string): Promise<MakeupResult> {
  const { data } = await apiClient.post<MakeupResult>('/check-in/makeup', { date })
  return data
}

/** 幸运转盘抽奖 */
export async function luckyDraw(): Promise<LuckyDrawResult> {
  const { data } = await apiClient.post<LuckyDrawResult>('/check-in/lucky-draw')
  return data
}

/** 管理端：读取签到互动功能配置 */
export async function getCheckInEngagementConfig(): Promise<CheckInEngagementConfig> {
  const { data } = await apiClient.get<CheckInEngagementConfig>('/admin/settings/check-in/engagement')
  return data
}

/** 管理端：保存签到互动功能配置 */
export async function updateCheckInEngagementConfig(
  payload: CheckInEngagementConfig
): Promise<CheckInEngagementConfig> {
  const { data } = await apiClient.put<CheckInEngagementConfig>('/admin/settings/check-in/engagement', payload)
  return data
}

/** 互动聚合数据：成就 / 热力图 / 满勤 */
export async function getCheckInEngagement(): Promise<EngagementData> {
  const { data } = await apiClient.get<EngagementData>('/check-in/engagement')
  return data
}

/** 获取签到榜单 */
export async function getCheckInLeaderboard(period: 'total' | 'month'): Promise<CheckInLeaderboard> {
  const { data } = await apiClient.get<CheckInLeaderboard>('/check-in/leaderboard', {
    params: { period }
  })
  return data
}

/** 管理端：读取签到积分配置 */
export async function getCheckInConfig(): Promise<CheckInConfig> {
  const { data } = await apiClient.get<CheckInConfig>('/admin/settings/check-in')
  return data
}

/** 管理端：保存签到积分配置 */
export async function updateCheckInConfig(payload: CheckInConfig): Promise<CheckInConfig> {
  const { data } = await apiClient.put<CheckInConfig>('/admin/settings/check-in', payload)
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

export interface AdminCheckInRecord {
  id: number
  user_id: number
  email: string
  username: string
  checkin_date: string
  reward: number
  points_awarded: number
  lucky_points: number
  total_points: number
  points_before: number | null
  points_after: number | null
  is_makeup: boolean
  bonus_multiplier: number
  created_at: string
}

export interface AdminCheckInRecordResult {
  items: AdminCheckInRecord[]
  total: number
  page: number
  page_size: number
}

export interface AdminCheckInRecordQuery {
  keyword?: string
  user_id?: number
  date_from?: string
  date_to?: string
  is_makeup?: 'all' | 'yes' | 'no'
  page?: number
  page_size?: number
}

export interface AdminCheckInLedgerEntry {
  id: number
  user_id: number
  email: string
  username: string
  delta: number
  balance_after: number
  kind: 'checkin' | 'redeem' | string
  ref: string
  amount: number
  created_at: string
}

export interface AdminCheckInLedgerResult {
  items: AdminCheckInLedgerEntry[]
  total: number
  page: number
  page_size: number
}

export interface AdminCheckInLedgerQuery {
  keyword?: string
  user_id?: number
  kind?: 'all' | 'checkin' | 'lucky' | 'full_month' | 'makeup' | 'redeem'
  date_from?: string
  date_to?: string
  page?: number
  page_size?: number
}

export interface AdminCheckInCompositionItem {
  user_id: number
  email: string
  username: string
  date: string
  checkin_points: number
  lucky_points: number
  full_month_points: number
  makeup_points: number
  redeem_points: number
  net_points: number
}

export interface AdminCheckInCompositionResult {
  items: AdminCheckInCompositionItem[]
  total: number
  page: number
  page_size: number
}

export interface AdminCheckInCompositionQuery {
  keyword?: string
  user_id?: number
  date_from?: string
  date_to?: string
  page?: number
  page_size?: number
}

/** 管理端：分页查询全平台签到记录 */
export async function getAdminCheckInRecords(
  query: AdminCheckInRecordQuery
): Promise<AdminCheckInRecordResult> {
  const { data } = await apiClient.get<AdminCheckInRecordResult>(
    '/admin/settings/check-in/records',
    { params: query }
  )
  return data
}

/** 管理端：分页查询全平台积分流水 */
export async function getAdminCheckInPointsLedger(
  query: AdminCheckInLedgerQuery
): Promise<AdminCheckInLedgerResult> {
  const { data } = await apiClient.get<AdminCheckInLedgerResult>(
    '/admin/settings/check-in/points/ledger',
    { params: query }
  )
  return data
}

/** 管理端：按用户和日期查看积分组成 */
export async function getAdminCheckInPointsComposition(
  query: AdminCheckInCompositionQuery
): Promise<AdminCheckInCompositionResult> {
  const { data } = await apiClient.get<AdminCheckInCompositionResult>(
    '/admin/settings/check-in/points/composition',
    { params: query }
  )
  return data
}

export interface QQBotBinding {
  bound: boolean
  platform?: string
  openid_masked?: string
  bound_at?: string
}

export interface QQBotBindCode {
  code: string
  expires_at: string
}

export interface QQBotTriggerWords {
  checkin: string[]
  status: string[]
  balance: string[]
  unbind: string[]
  bind_guide: string[]
  bind_prefix: string
}

export interface QQBotReplyTemplates {
  bind_guide: string
  bind_usage: string
  bind_invalid: string
  bind_success: string
  bind_conflict: string
  checkin_success: string
  checkin_already: string
  status: string
  balance: string
  unbind_success: string
  unbind_not_found: string
  next_milestone_hint: string
  all_unlocked_hint: string
}

export interface QQBotCheckInConfig {
  enabled: boolean
  bot_token_set?: boolean
  bot_token?: string
  group_whitelist: string[]
  cooldown_seconds: number
  max_requests_per_minute: number
  bind_code_ttl_minutes: number
  triggers: QQBotTriggerWords
  replies: QQBotReplyTemplates
}

/** 用户端：读取当前账号的 QQ 机器人绑定状态 */
export async function getQQBotBinding(): Promise<QQBotBinding> {
  const { data } = await apiClient.get<QQBotBinding>('/check-in/qq/binding')
  return data
}

/** 用户端：生成 6 位一次性 QQ 绑定码 */
export async function createQQBotBindCode(): Promise<QQBotBindCode> {
  const { data } = await apiClient.post<QQBotBindCode>('/check-in/qq/bind-code')
  return data
}

/** 用户端：解除当前账号的 QQ 机器人绑定 */
export async function unbindQQBot(): Promise<{ bound: boolean }> {
  const { data } = await apiClient.delete<{ bound: boolean }>('/check-in/qq/binding')
  return data
}

/** 管理端：读取 QQ 机器人签到配置（令牌脱敏为 bot_token_set） */
export async function getQQBotCheckInConfig(): Promise<QQBotCheckInConfig> {
  const { data } = await apiClient.get<QQBotCheckInConfig>('/admin/settings/check-in/qq-bot')
  return data
}

/** 管理端：保存 QQ 机器人签到配置（bot_token 留空表示保持原值） */
export async function updateQQBotCheckInConfig(
  payload: Omit<QQBotCheckInConfig, 'bot_token_set'>
): Promise<QQBotCheckInConfig> {
  const { data } = await apiClient.put<QQBotCheckInConfig>('/admin/settings/check-in/qq-bot', payload)
  return data
}

export const checkInAPI = {
  getCheckInStatus,
  checkInNow,
  redeemCheckInPoints,
  getCheckInPointsLedger,
  makeupCheckIn,
  luckyDraw,
  getCheckInEngagement,
  getCheckInEngagementConfig,
  updateCheckInEngagementConfig,
  getCheckInLeaderboard,
  getCheckInConfig,
  updateCheckInConfig,
  getSuspiciousCheckInUsers,
  exportSuspiciousCheckInUsers,
  getAdminCheckInRecords,
  getAdminCheckInPointsLedger,
  getAdminCheckInPointsComposition,
  getQQBotBinding,
  createQQBotBindCode,
  unbindQQBot,
  getQQBotCheckInConfig,
  updateQQBotCheckInConfig
}

export default checkInAPI
