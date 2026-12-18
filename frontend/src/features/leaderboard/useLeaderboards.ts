import { onMounted, ref } from 'vue'
import {
  getPointsLeaderboard,
  getRechargeLeaderboard,
  type LeaderboardScoreEntry,
  type RechargeLeaderboardEntry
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

function mapRechargeEntries(entries: RechargeLeaderboardEntry[] | undefined): LeaderboardEntry[] {
  return (entries ?? []).map((entry) => ({
    rank: entry.rank,
    name: entry.name,
    points: entry.total_recharged ?? 0,
    days: 0,
    isMe: entry.is_me
  }))
}

export function useLeaderboards() {
  const loading = ref(true)
  const refreshing = ref(false)

  const weekEntries = ref<LeaderboardEntry[]>([])
  const weekMyRank = ref(0)
  const weekMyRecharged = ref(0)

  const monthEntries = ref<LeaderboardEntry[]>([])
  const monthMyRank = ref(0)
  const monthMyRecharged = ref(0)

  const pointsEntries = ref<LeaderboardEntry[]>([])
  const pointsMyRank = ref(0)
  const pointsMyPoints = ref(0)

  const rechargeEntries = ref<LeaderboardEntry[]>([])
  const myRechargeRank = ref(0)
  const myTotalRecharged = ref(0)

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

  async function loadRecharge(period?: 'week' | 'month'): Promise<void> {
    try {
      const data = await getRechargeLeaderboard(period)
      const entries = mapRechargeEntries(data.entries)
      if (period === 'week') {
        weekEntries.value = entries
        weekMyRank.value = data.my_rank ?? 0
        weekMyRecharged.value = data.my_total_recharged ?? 0
      } else if (period === 'month') {
        monthEntries.value = entries
        monthMyRank.value = data.my_rank ?? 0
        monthMyRecharged.value = data.my_total_recharged ?? 0
      } else {
        rechargeEntries.value = entries
        myRechargeRank.value = data.my_rank ?? 0
        myTotalRecharged.value = data.my_total_recharged ?? 0
      }
    } catch {
      if (period === 'week') {
        weekEntries.value = []
        weekMyRank.value = 0
        weekMyRecharged.value = 0
      } else if (period === 'month') {
        monthEntries.value = []
        monthMyRank.value = 0
        monthMyRecharged.value = 0
      } else {
        rechargeEntries.value = []
        myRechargeRank.value = 0
        myTotalRecharged.value = 0
      }
    }
  }

  async function refresh(): Promise<void> {
    if (refreshing.value) return
    refreshing.value = true
    try {
      await Promise.all([loadRecharge('week'), loadRecharge('month'), loadPoints(), loadRecharge()])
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
    weekMyRecharged,
    monthEntries,
    monthMyRank,
    monthMyRecharged,
    pointsEntries,
    pointsMyRank,
    pointsMyPoints,
    rechargeEntries,
    myRechargeRank,
    myTotalRecharged,
    refresh
  }
}
