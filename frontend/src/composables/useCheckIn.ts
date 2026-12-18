import { computed, onMounted, ref, watch } from 'vue'
import {
  checkInNow,
  getCheckInEngagement,
  getCheckInLeaderboard,
  getCheckInPointsLedger,
  getCheckInStatus,
  luckyDraw,
  makeupCheckIn,
  redeemCheckInPoints,
  type Achievement,
  type CheckInLeaderboard,
  type CheckInLedgerEntry,
  type CheckInMilestone,
  type CheckInPointsLedger,
  type CheckInRedeemResult,
  type CheckInStatus,
  type EngagementData,
  type FullMonthStatus,
  type LuckyDrawResult,
  type LuckyDrawStatus,
  type MakeupResult
} from '@/api/checkin'
import { useAuthStore } from '@/stores/auth'
import { extractApiErrorMessage } from '@/utils/apiError'

export type { CheckInMilestone }

/** 默认档位（仅服务端不可用时的本地兜底展示；正常以后端返回为准） */
export const CHECKIN_MILESTONES: CheckInMilestone[] = [
  { day: 7, points: 600, label_zh: '连续 7 天', label_en: '7-day streak' },
  { day: 30, points: 6000, label_zh: '连续 30 天', label_en: '30-day streak' }
]

export const DEFAULT_DAILY_POINTS_MIN = 50
export const DEFAULT_DAILY_POINTS_MAX = 100
export const DEFAULT_EXCHANGE_POINTS_PER_UNIT = 1000
export const DEFAULT_MIN_REDEEM_POINTS = 100
export const DEFAULT_REDEEM_STEP_POINTS = 100
/** 榜单最多展示条数（与后端 Top N 保持一致，用于文案提示） */
export const LEADERBOARD_LIMIT = 20
/** 积分流水弹窗每页条数 */
export const LEDGER_PAGE_SIZE = 20

export interface CalendarCell {
  key: string
  day: number
  inMonth: boolean
  checked: boolean
  /** 当天签到获得的积分（仅已签到且新积分体系记录有值时为 >0） */
  points: number
  isToday: boolean
  isFuture: boolean
}

export interface LeaderboardEntry {
  rank: number
  name: string
  total: number
  month: number
  points: number
  streak: number
  isMe: boolean
}

export interface CheckInActionResult {
  ok: boolean
  points: number
  error?: string
}

export interface CheckInRedeemActionResult {
  ok: boolean
  result?: CheckInRedeemResult
  error?: string
}

const DATE_KEY_RE = /^\d{4}-\d{2}-\d{2}$/

/** 本地日期转 YYYY-MM-DD（不使用 toISOString，避免时区偏移） */
export function toDateKey(date: Date): string {
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

/** 从连续签到记录中计算当前连续天数；今天未签到时从昨天开始回算 */
export function calculateStreak(records: string[], now = new Date()): number {
  const set = new Set(records)
  const cursor = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  if (!set.has(toDateKey(cursor))) {
    cursor.setDate(cursor.getDate() - 1)
  }
  let streak = 0
  while (set.has(toDateKey(cursor))) {
    streak += 1
    cursor.setDate(cursor.getDate() - 1)
  }
  return streak
}

/**
 * 第 n 个连续签到日可获得的积分：
 * 命中档位日返回固定积分；普通日在 [dailyMin, dailyMax] 闭区间随机取整数。
 */
export function pointsForStreakDay(
  day: number,
  milestones: CheckInMilestone[] = CHECKIN_MILESTONES,
  dailyMin = DEFAULT_DAILY_POINTS_MIN,
  dailyMax = DEFAULT_DAILY_POINTS_MAX,
  random: () => number = Math.random
): number {
  const milestone = milestones.find((item) => item.day === day)
  if (milestone) return milestone.points
  const min = Math.max(0, Math.floor(dailyMin))
  const max = Math.max(min, Math.floor(dailyMax))
  if (max === min) return min
  const sample = Math.min(Math.max(random(), 0), 0.999999999)
  return min + Math.floor(sample * (max - min + 1))
}

function storageKeyFor(userId: number): string {
  return `sub2api-checkin-v1-${userId}`
}

function defaultRecords(): string[] {
  // 默认预置昨天，服务端不可用时的本地兜底仍可体验「今日签到」
  const yesterday = new Date()
  yesterday.setDate(yesterday.getDate() - 1)
  return [toDateKey(yesterday)]
}

function loadRecords(userId: number): string[] {
  if (typeof localStorage === 'undefined') return defaultRecords()
  try {
    const raw = localStorage.getItem(storageKeyFor(userId))
    if (!raw) return defaultRecords()
    const parsed: unknown = JSON.parse(raw)
    if (Array.isArray(parsed)) {
      return parsed.filter((item): item is string => typeof item === 'string' && DATE_KEY_RE.test(item))
    }
  } catch {
    // 本地数据损坏时使用默认值，不影响页面展示
  }
  return defaultRecords()
}

// 服务端不可用时使用的脱敏示例榜单（与服务端一致：最多只保留首字符）
const SAMPLE_LEADERS: Array<Omit<LeaderboardEntry, 'rank' | 'isMe'>> = [
  { name: '3***@q***', total: 47, month: 18, points: 4820, streak: 3 },
  { name: '1***@q***', total: 45, month: 17, points: 4510, streak: 3 },
  { name: '1***@q***', total: 44, month: 16, points: 4320, streak: 3 },
  { name: '1***@q***', total: 41, month: 15, points: 3980, streak: 3 },
  { name: '3***@q***', total: 38, month: 14, points: 3610, streak: 3 },
  { name: 'j***', total: 35, month: 13, points: 3250, streak: 3 },
  { name: 'm***', total: 33, month: 12, points: 3050, streak: 2 },
  { name: '1***@q***', total: 31, month: 11, points: 2840, streak: 2 },
  { name: 'j***@g***', total: 28, month: 10, points: 2520, streak: 2 },
  { name: '1***', total: 25, month: 9, points: 2200, streak: 1 },
  { name: '1***', total: 22, month: 8, points: 1870, streak: 1 },
  { name: '1***', total: 19, month: 7, points: 1540, streak: 1 }
]

export function useCheckIn() {
  const authStore = useAuthStore()
  const userId = computed(() => authStore.user?.id ?? 0)
  const userLabel = computed(() => authStore.user?.email || authStore.user?.username || 'me')

  const records = ref<string[]>(loadRecords(userId.value))
  watch(userId, (id) => {
    records.value = loadRecords(id)
  })
  watch(records, (value) => {
    if (typeof localStorage === 'undefined') return
    try {
      localStorage.setItem(storageKeyFor(userId.value), JSON.stringify(value))
    } catch {
      // 隐私模式下写入失败时仅保留本次会话状态
    }
  }, { deep: true })

  const serverStatus = ref<CheckInStatus | null>(null)
  const serverBoard = ref<CheckInLeaderboard | null>(null)
  const isLocalMode = ref(false)
  const loading = ref(false)
  const redeeming = ref(false)
  const refreshing = ref(false)

  // 积分流水明细
  const ledgerOpen = ref(false)
  const ledgerLoading = ref(false)
  const ledgerItems = ref<CheckInLedgerEntry[]>([])
  const ledgerTotal = ref(0)
  const ledgerPage = ref(1)
  const ledgerSummary = ref<Pick<CheckInPointsLedger, 'points_balance' | 'points_earned' | 'points_redeemed'>>({
    points_balance: 0,
    points_earned: 0,
    points_redeemed: 0
  })

  // 互动功能：补签 / 转盘 / 成就 / 热力图 / 满勤
  const engagement = ref<EngagementData | null>(null)
  const makeupBusy = ref(false)
  const drawBusy = ref(false)
  const achievements = computed<Achievement[]>(() => engagement.value?.achievements ?? [])
  const heatmap = computed<Record<string, number>>(() => engagement.value?.heatmap ?? {})
  const fullMonth = computed<FullMonthStatus | null>(() => engagement.value?.full_month ?? null)
  const luckyDrawStatus = computed<LuckyDrawStatus | null>(() => engagement.value?.lucky_draw ?? null)

  const todayKey = computed(() => serverStatus.value?.today || toDateKey(new Date()))
  const localStreak = computed(() => calculateStreak(records.value))
  const localMonthDays = computed(() => records.value.filter((key) => key.startsWith(todayKey.value.slice(0, 7))).length)
  const localEarned = computed(() =>
    [...records.value]
      .sort()
      .reduce((sum, _key, index) => sum + pointsForStreakDay(index + 1, CHECKIN_MILESTONES, DEFAULT_DAILY_POINTS_MIN, DEFAULT_DAILY_POINTS_MAX, () => 0), 0)
  )

  const checkedToday = computed(() => serverStatus.value?.checked_today ?? records.value.includes(todayKey.value))
  const streak = computed(() => serverStatus.value?.streak ?? localStreak.value)
  const totalDays = computed(() => serverStatus.value?.total_days ?? records.value.length)
  const monthDays = computed(() => serverStatus.value?.month_days ?? localMonthDays.value)
  const pointsBalance = computed(() => serverStatus.value?.points_balance ?? 0)
  const pointsEarned = computed(() => serverStatus.value?.points_earned ?? localEarned.value)
  const monthPoints = computed(() => serverStatus.value?.month_points ?? 0)
  const pointsByDate = computed<Record<string, number>>(() => serverStatus.value?.points_by_date ?? {})
  const todayPoints = computed(() => pointsByDate.value[todayKey.value] ?? 0)
  const dailyPointsMin = computed(() => serverStatus.value?.daily_points_min ?? DEFAULT_DAILY_POINTS_MIN)
  const dailyPointsMax = computed(() => serverStatus.value?.daily_points_max ?? DEFAULT_DAILY_POINTS_MAX)
  const exchangePointsPerUnit = computed(() => serverStatus.value?.exchange_points_per_unit ?? DEFAULT_EXCHANGE_POINTS_PER_UNIT)
  const minRedeemPoints = computed(() => serverStatus.value?.min_redeem_points ?? DEFAULT_MIN_REDEEM_POINTS)
  const redeemStepPoints = computed(() => serverStatus.value?.redeem_step_points ?? DEFAULT_REDEEM_STEP_POINTS)
  const milestones = computed<CheckInMilestone[]>(() => serverStatus.value?.milestones ?? CHECKIN_MILESTONES)
  const activeRecords = computed(() => serverStatus.value?.records ?? records.value)

  const nextMilestone = computed<CheckInMilestone | null>(() =>
    serverStatus.value ? serverStatus.value.next_milestone : (milestones.value.find((item) => item.day > streak.value) ?? null)
  )
  const daysToNext = computed(() =>
    serverStatus.value ? serverStatus.value.days_to_next : (nextMilestone.value ? nextMilestone.value.day - streak.value : 0)
  )
  const progress = computed(() => {
    const list = milestones.value
    const previous = [...list].reverse().find((item) => item.day <= streak.value)
    const start = previous?.day ?? 0
    const end = nextMilestone.value?.day ?? (previous?.day ?? 1)
    if (end <= start) return 100
    return Math.min(100, Math.round(((streak.value - start) / (end - start)) * 100))
  })

  const displayMonth = ref(new Date())
  const monthLabel = computed(() => {
    const date = displayMonth.value
    return `${date.getFullYear()} / ${String(date.getMonth() + 1).padStart(2, '0')}`
  })
  const calendarCells = computed<CalendarCell[]>(() => {
    const year = displayMonth.value.getFullYear()
    const month = displayMonth.value.getMonth()
    const firstWeekday = (new Date(year, month, 1).getDay() + 6) % 7
    const daysInMonth = new Date(year, month + 1, 0).getDate()
    const cellCount = Math.ceil((firstWeekday + daysInMonth) / 7) * 7
    const checkedSet = new Set(activeRecords.value)

    return Array.from({ length: cellCount }, (_, index) => {
      const date = new Date(year, month, index - firstWeekday + 1)
      const key = toDateKey(date)
      return {
        key,
        day: date.getDate(),
        inMonth: date.getMonth() === month,
        checked: checkedSet.has(key),
        points: checkedSet.has(key) ? (pointsByDate.value[key] ?? 0) : 0,
        isToday: key === todayKey.value,
        isFuture: key > todayKey.value
      }
    })
  })

  const rankTab = ref<'total' | 'month'>('total')
  const localAllRanks = computed<LeaderboardEntry[]>(() => {
    const me: LeaderboardEntry = {
      rank: 0,
      name: userLabel.value,
      total: totalDays.value,
      month: monthDays.value,
      points: rankTab.value === 'total' ? pointsEarned.value : monthPoints.value,
      streak: streak.value,
      isMe: true
    }
    const entries: LeaderboardEntry[] = [
      ...SAMPLE_LEADERS.map((entry) => ({ ...entry, isMe: false, rank: 0 })),
      me
    ]
    return entries
      .sort((a, b) => {
        const primary = rankTab.value === 'total' ? b.total - a.total : b.month - a.month
        return primary || b.streak - a.streak
      })
      .map((entry, index) => ({ ...entry, rank: index + 1 }))
  })
  const leaderboard = computed<LeaderboardEntry[]>(() => {
    if (serverBoard.value) {
      return serverBoard.value.entries.map((entry) => ({
        rank: entry.rank,
        name: entry.name,
        total: entry.total,
        month: entry.month,
        points: entry.points ?? 0,
        streak: entry.streak,
        isMe: entry.is_me
      }))
    }
    return localAllRanks.value.slice(0, 10)
  })
  const myRank = computed(() => serverBoard.value?.my_rank ?? localAllRanks.value.find((entry) => entry.isMe)?.rank ?? 0)

  async function loadStatus(): Promise<void> {
    try {
      serverStatus.value = await getCheckInStatus()
      isLocalMode.value = false
    } catch {
      isLocalMode.value = true
    }
  }

  async function loadLeaderboard(): Promise<void> {
    try {
      serverBoard.value = await getCheckInLeaderboard(rankTab.value)
    } catch {
      serverBoard.value = null
    }
  }

  async function loadLedger(page = 1): Promise<void> {
    if (isLocalMode.value) return
    ledgerLoading.value = true
    try {
      const data = await getCheckInPointsLedger(page, LEDGER_PAGE_SIZE)
      ledgerItems.value = data.items ?? []
      ledgerTotal.value = data.total ?? 0
      ledgerPage.value = data.page ?? page
      ledgerSummary.value = {
        points_balance: data.points_balance ?? 0,
        points_earned: data.points_earned ?? 0,
        points_redeemed: data.points_redeemed ?? 0
      }
    } catch {
      // 流水加载失败时保留已有数据，不打断页面
    } finally {
      ledgerLoading.value = false
    }
  }

  async function loadEngagement(): Promise<void> {
    if (isLocalMode.value) return
    try {
      engagement.value = await getCheckInEngagement()
    } catch {
      // 互动数据加载失败不阻塞签到页
    }
  }

  function openLedger(): void {
    ledgerOpen.value = true
    void loadLedger(1)
  }

  function closeLedger(): void {
    ledgerOpen.value = false
  }

  async function refresh(): Promise<void> {
    if (refreshing.value) return
    refreshing.value = true
    try {
      await Promise.all([loadStatus(), loadLeaderboard(), loadEngagement()])
    } finally {
      refreshing.value = false
    }
  }

  onMounted(() => {
    void loadStatus()
    void loadLeaderboard()
    void loadEngagement()
  })

  watch(rankTab, () => {
    void loadLeaderboard()
  })

  async function checkIn(): Promise<CheckInActionResult> {
    if (loading.value) return { ok: false, points: 0, error: 'busy' }
    loading.value = true
    try {
      if (!isLocalMode.value) {
        const status = await checkInNow()
        const awarded = status.points_awarded ?? 0
        serverStatus.value = status
        void loadLeaderboard()
        await loadEngagement()
        return { ok: true, points: awarded }
      }
      if (checkedToday.value) return { ok: false, points: 0, error: 'already' }
      const day = localStreak.value + 1
      const awarded = pointsForStreakDay(day)
      records.value = [...records.value, todayKey.value]
      return { ok: true, points: awarded }
    } catch (error) {
      const message = extractApiErrorMessage(error, 'request failed')
      return {
        ok: false,
        points: 0,
        error: message.toLowerCase().includes('already') ? 'already' : message
      }
    } finally {
      loading.value = false
    }
  }

  async function redeemPoints(points: number): Promise<CheckInRedeemActionResult> {
    if (redeeming.value) return { ok: false, error: 'busy' }
    if (isLocalMode.value) return { ok: false, error: 'local' }
    redeeming.value = true
    try {
      const result = await redeemCheckInPoints(points)
      if (serverStatus.value) {
        serverStatus.value = { ...serverStatus.value, points_balance: result.points_balance }
      }
      // 兑换会新增一条流水，弹窗打开时同步刷新
      if (ledgerOpen.value) void loadLedger(ledgerPage.value)
      return { ok: true, result }
    } catch (error) {
      return { ok: false, error: extractApiErrorMessage(error, 'request failed') }
    } finally {
      redeeming.value = false
    }
  }

  async function doMakeup(date: string): Promise<{ ok: boolean; result?: MakeupResult; error?: string }> {
    if (makeupBusy.value) return { ok: false, error: 'busy' }
    if (isLocalMode.value) return { ok: false, error: 'local' }
    makeupBusy.value = true
    try {
      const result = await makeupCheckIn(date)
      await loadStatus()
      void loadEngagement()
      if (ledgerOpen.value) void loadLedger(ledgerPage.value)
      return { ok: true, result }
    } catch (error) {
      return { ok: false, error: extractApiErrorMessage(error, 'request failed') }
    } finally {
      makeupBusy.value = false
    }
  }

  async function doLuckyDraw(): Promise<{ ok: boolean; result?: LuckyDrawResult; error?: string }> {
    if (drawBusy.value) return { ok: false, error: 'busy' }
    if (isLocalMode.value) return { ok: false, error: 'local' }
    drawBusy.value = true
    try {
      const result = await luckyDraw()
      void loadStatus()
      void loadEngagement()
      if (ledgerOpen.value) void loadLedger(ledgerPage.value)
      return { ok: true, result }
    } catch (error) {
      return { ok: false, error: extractApiErrorMessage(error, 'request failed') }
    } finally {
      drawBusy.value = false
    }
  }

  function goToday(): void {
    displayMonth.value = new Date()
  }

  function shiftMonth(offset: number): void {
    displayMonth.value = new Date(displayMonth.value.getFullYear(), displayMonth.value.getMonth() + offset, 1)
  }

  return {
    records,
    isLocalMode,
    loading,
    redeeming,
    refreshing,
    todayKey,
    checkedToday,
    streak,
    totalDays,
    monthDays,
    pointsBalance,
    pointsEarned,
    monthPoints,
    pointsByDate,
    todayPoints,
    dailyPointsMin,
    dailyPointsMax,
    exchangePointsPerUnit,
    minRedeemPoints,
    redeemStepPoints,
    milestones,
    nextMilestone,
    daysToNext,
    progress,
    displayMonth,
    monthLabel,
    calendarCells,
    rankTab,
    leaderboard,
    myRank,
    ledgerOpen,
    ledgerLoading,
    ledgerItems,
    ledgerTotal,
    ledgerPage,
    ledgerSummary,
    openLedger,
    closeLedger,
    loadLedger,
    engagement,
    makeupBusy,
    drawBusy,
    achievements,
    heatmap,
    fullMonth,
    luckyDrawStatus,
    loadEngagement,
    doMakeup,
    doLuckyDraw,
    checkIn,
    redeemPoints,
    refresh,
    goToday,
    shiftMonth
  }
}
