import { computed, onMounted, ref, watch } from 'vue'
import { getCheckInLeaderboard, getCheckInStatus, type CheckInStatus } from '@/api/checkin'
import { getRechargeLeaderboard } from './api'

export const LEADERBOARD_LIMIT = 20

export type LeaderboardPeriod = 'total' | 'month'

export interface SignInLeaderboardEntry {
  rank: number
  name: string
  total: number
  month: number
  points: number
  streak: number
  isMe: boolean
}

export interface RechargeLeaderboardEntry {
  rank: number
  name: string
  totalRecharged: number
  isMe: boolean
}

export function useLeaderboards() {
  const rankTab = ref<LeaderboardPeriod>('total')
  const loading = ref(true)
  const refreshing = ref(false)
  const signInEntries = ref<SignInLeaderboardEntry[]>([])
  const mySignInRank = ref(0)
  const rechargeEntries = ref<RechargeLeaderboardEntry[]>([])
  const myRechargeRank = ref(0)
  const myTotalRecharged = ref(0)
  const status = ref<CheckInStatus | null>(null)

  const streak = computed(() => status.value?.streak ?? 0)
  const totalDays = computed(() => status.value?.total_days ?? 0)
  const pointsEarned = computed(() => status.value?.points_earned ?? 0)
  const monthPoints = computed(() => status.value?.month_points ?? 0)

  async function loadSignIn(): Promise<void> {
    try {
      const data = await getCheckInLeaderboard(rankTab.value)
      signInEntries.value = (data.entries ?? []).map((entry) => ({
        rank: entry.rank,
        name: entry.name,
        total: entry.total,
        month: entry.month,
        points: entry.points ?? 0,
        streak: entry.streak,
        isMe: entry.is_me
      }))
      mySignInRank.value = data.my_rank ?? 0
    } catch {
      signInEntries.value = []
      mySignInRank.value = 0
    }
  }

  async function loadRecharge(): Promise<void> {
    try {
      const data = await getRechargeLeaderboard()
      rechargeEntries.value = (data.entries ?? []).map((entry) => ({
        rank: entry.rank,
        name: entry.name,
        totalRecharged: entry.total_recharged ?? 0,
        isMe: entry.is_me
      }))
      myRechargeRank.value = data.my_rank ?? 0
      myTotalRecharged.value = data.my_total_recharged ?? 0
    } catch {
      rechargeEntries.value = []
      myRechargeRank.value = 0
      myTotalRecharged.value = 0
    }
  }

  async function loadStatus(): Promise<void> {
    try {
      status.value = await getCheckInStatus()
    } catch {
      // 个人摘要数据失败不影响榜单展示
    }
  }

  async function refresh(): Promise<void> {
    if (refreshing.value) return
    refreshing.value = true
    try {
      await Promise.all([loadSignIn(), loadRecharge(), loadStatus()])
    } finally {
      refreshing.value = false
      loading.value = false
    }
  }

  onMounted(() => {
    void refresh()
  })

  watch(rankTab, () => {
    void loadSignIn()
  })

  return {
    rankTab,
    loading,
    refreshing,
    signInEntries,
    mySignInRank,
    rechargeEntries,
    myRechargeRank,
    myTotalRecharged,
    streak,
    totalDays,
    pointsEarned,
    monthPoints,
    refresh
  }
}
