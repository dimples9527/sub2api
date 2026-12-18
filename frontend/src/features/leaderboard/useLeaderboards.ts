import { onMounted, ref } from 'vue'
import {
  getPointsLeaderboard,
  getRechargeLeaderboard,
  getSignInLeaderboard,
  type LeaderboardScoreEntry
} from './api'

export const LEADERBOARD_LIMIT = 20

export interface LeaderboardEntry {
  rank: number
  name: string
  points: number
  days: number
  isMe: boolean
}

function mapScoreEntries(entries: LeaderboardScoreEntry[] | undefined): LeaderboardEntry[] {
  return (entries ?? []).map((entry) => ({
    rank: entry.rank,
    name: entry.name,
    points: entry.points ?? 0,
    days: entry.days ?? 0,
    isMe: entry.is_me
  }))
}

export function useLeaderboards() {
  const loading = ref(true)
  const refreshing = ref(false)

  const weekEntries = ref<LeaderboardEntry[]>([])
  const weekMyRank = ref(0)
  const weekMyPoints = ref(0)
  const weekMyDays = ref(0)

  const monthEntries = ref<LeaderboardEntry[]>([])
  const monthMyRank = ref(0)
  const monthMyPoints = ref(0)
  const monthMyDays = ref(0)

  const pointsEntries = ref<LeaderboardEntry[]>([])
  const pointsMyRank = ref(0)
  const pointsMyPoints = ref(0)

  const rechargeEntries = ref<LeaderboardEntry[]>([])
  const myRechargeRank = ref(0)
  const myTotalRecharged = ref(0)

  async function loadSignIn(period: 'week' | 'month'): Promise<void> {
    try {
      const data = await getSignInLeaderboard(period)
      if (period === 'week') {
        weekEntries.value = mapScoreEntries(data.entries)
        weekMyRank.value = data.my_rank ?? 0
        weekMyPoints.value = data.my_points ?? 0
        weekMyDays.value = data.my_days ?? 0
      } else {
        monthEntries.value = mapScoreEntries(data.entries)
        monthMyRank.value = data.my_rank ?? 0
        monthMyPoints.value = data.my_points ?? 0
        monthMyDays.value = data.my_days ?? 0
      }
    } catch {
      if (period === 'week') {
        weekEntries.value = []
        weekMyRank.value = 0
        weekMyPoints.value = 0
        weekMyDays.value = 0
      } else {
        monthEntries.value = []
        monthMyRank.value = 0
        monthMyPoints.value = 0
        monthMyDays.value = 0
      }
    }
  }

  async function loadPoints(): Promise<void> {
    try {
      const data = await getPointsLeaderboard()
      pointsEntries.value = mapScoreEntries(data.entries)
      pointsMyRank.value = data.my_rank ?? 0
      pointsMyPoints.value = data.my_points ?? 0
    } catch {
      pointsEntries.value = []
      pointsMyRank.value = 0
      pointsMyPoints.value = 0
    }
  }

  async function loadRecharge(): Promise<void> {
    try {
      const data = await getRechargeLeaderboard()
      rechargeEntries.value = (data.entries ?? []).map((entry) => ({
        rank: entry.rank,
        name: entry.name,
        points: entry.total_recharged ?? 0,
        days: 0,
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

  async function refresh(): Promise<void> {
    if (refreshing.value) return
    refreshing.value = true
    try {
      await Promise.all([loadSignIn('week'), loadSignIn('month'), loadPoints(), loadRecharge()])
    } finally {
      refreshing.value = false
      loading.value = false
    }
  }

  onMounted(() => {
    void refresh()
  })

  return {
    loading,
    refreshing,
    weekEntries,
    weekMyRank,
    weekMyPoints,
    weekMyDays,
    monthEntries,
    monthMyRank,
    monthMyPoints,
    monthMyDays,
    pointsEntries,
    pointsMyRank,
    pointsMyPoints,
    rechargeEntries,
    myRechargeRank,
    myTotalRecharged,
    refresh
  }
}
