<template>
  <AppLayout>
    <div class="leaderboard-page w-full">
      <!-- 顶部概览 -->
      <section class="lb-hero relative overflow-hidden px-5 py-5 sm:px-7">
        <div class="relative z-10 flex flex-col gap-5 lg:flex-row lg:items-center lg:justify-between">
          <div class="flex items-center gap-3.5">
            <div class="hero-mark flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl">
              <Icon name="trophy" size="lg" />
            </div>
            <div>
              <h1 class="text-xl font-bold tracking-tight sm:text-2xl">{{ t('leaderboard.title') }}</h1>
              <p class="mt-1 text-xs opacity-70 sm:text-sm">{{ t('leaderboard.subtitle') }}</p>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2.5">
            <div class="hero-stat">
              <span class="hero-stat-label">{{ t('leaderboard.myWeekRank') }}</span>
              <span class="hero-stat-value">{{ rankText(weekMyRank) }}</span>
            </div>
            <div class="hero-stat">
              <span class="hero-stat-label">{{ t('leaderboard.myMonthRank') }}</span>
              <span class="hero-stat-value">{{ rankText(monthMyRank) }}</span>
            </div>
            <div class="hero-stat">
              <span class="hero-stat-label">{{ t('leaderboard.myPointsRank') }}</span>
              <span class="hero-stat-value">{{ rankText(pointsMyRank) }}</span>
            </div>
            <div class="hero-stat">
              <span class="hero-stat-label">{{ t('leaderboard.myRechargeRank') }}</span>
              <span class="hero-stat-value">{{ rankText(myRechargeRank) }}</span>
            </div>
            <div class="hero-stat hero-stat-accent">
              <span class="hero-stat-label">{{ t('leaderboard.myTotalRecharged') }}</span>
              <span class="hero-stat-value hero-stat-value-amount">{{ rechargeMoney(myTotalRecharged) }}</span>
            </div>
            <button
              type="button"
              class="lb-refresh"
              :disabled="refreshing"
              :aria-label="t('leaderboard.refresh')"
              @click="refresh()"
            >
              <Icon name="refresh" size="xs" :class="{ 'is-spinning': refreshing }" />
              {{ t('leaderboard.refresh') }}
            </button>
          </div>
        </div>
        <span class="hero-orb hero-orb-a" aria-hidden="true"></span>
        <span class="hero-orb hero-orb-b" aria-hidden="true"></span>
      </section>

      <!-- 四列榜单 -->
      <div class="mt-4 grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4">
        <section
          v-for="board in boards"
          :key="board.key"
          class="lb-panel flex min-w-0 flex-col p-4"
          :class="`tone-${board.key}`"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="min-w-0">
              <h2 class="tone-board flex items-center gap-2 text-sm font-semibold">
                <Icon name="trophy" size="sm" :class="board.iconClass" />
                {{ board.title }}
              </h2>
              <p class="mt-1 truncate text-[11px] opacity-55" :title="board.subtitle">
                {{ board.subtitle }} · {{ t('leaderboard.recharge.limitHint', { count: leaderboardLimit }) }}
              </p>
            </div>
          </div>

          <LeaderboardPodium
            v-if="board.entries.length"
            class="mt-4"
            :entries="board.entries"
            :value-label="board.valueLabel"
            :is-amount="board.isAmount"
            :format-value="formatValueFor(board)"
          />

          <div
            v-if="board.restEntries.length"
            class="mt-4 grid grid-cols-[28px_minmax(0,1fr)_auto] gap-2 border-b pb-2 text-[10px] opacity-55 cell-divider"
          >
            <span>{{ t('leaderboard.columns.rank') }}</span>
            <span>{{ t('leaderboard.columns.user') }}</span>
            <span class="text-right">{{ board.valueLabel }}</span>
          </div>

          <div class="mt-1 flex-1">
            <div
              v-for="entry in board.restEntries"
              :key="entry.rank"
              class="rank-row grid grid-cols-[28px_minmax(0,1fr)_auto] items-center gap-2 py-2 text-xs"
              :class="{ 'is-me': entry.isMe }"
            >
              <span class="rank-badge rank-plain">{{ entry.rank }}</span>
              <span class="min-w-0">
                <span class="flex min-w-0 items-center gap-1" :title="entry.name">
                  <span class="min-w-0 truncate">{{ entry.name }}</span>
                  <span v-if="entry.isMe" class="me-badge">{{ t('leaderboard.me') }}</span>
                </span>
                <span v-if="board.showDays" class="mt-0.5 block truncate text-[10px] opacity-55">
                  {{ boardDaysLabel(board, entry.days) }}
                </span>
              </span>
              <span
                class="whitespace-nowrap text-right font-semibold tabular-nums"
                :class="board.valueClass"
              >
                {{ formatBoardValue(board, entry.points) }}
              </span>
            </div>
            <p v-if="!board.entries.length" class="py-12 text-center text-xs opacity-50">
              {{ loading ? t('leaderboard.loading') : board.emptyText }}
            </p>
          </div>

          <div
            v-if="!loading && !board.hasMe && (board.myRank > 0 || board.myPoints > 0)"
            class="my-rank mt-2 grid grid-cols-[28px_minmax(0,1fr)_auto] items-center gap-2 rounded-xl px-2 py-2 text-xs"
          >
            <span class="rank-badge rank-plain">{{ rankText(board.myRank) }}</span>
            <span class="min-w-0">
              <span class="block truncate font-semibold">{{ t('leaderboard.me') }}</span>
              <span v-if="board.showDays && board.myDays > 0" class="mt-0.5 block truncate text-[10px] opacity-55">
                {{ boardDaysLabel(board, board.myDays) }}
              </span>
            </span>
            <span
              class="whitespace-nowrap text-right font-semibold tabular-nums"
              :class="board.valueClass"
            >
              {{ formatBoardValue(board, board.myPoints) }}
            </span>
          </div>
        </section>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Icon } from '@/components/icons'
import AppLayout from '@/components/layout/AppLayout.vue'
import { LEADERBOARD_LIMIT, useLeaderboards, type LeaderboardEntry } from './useLeaderboards'
import LeaderboardPodium from './LeaderboardPodium.vue'

type BoardKey = 'week' | 'month' | 'recharge' | 'points'

interface LeaderboardBoard {
  key: BoardKey
  entries: LeaderboardEntry[]
  restEntries: LeaderboardEntry[]
  hasMe: boolean
  myRank: number
  myPoints: number
  myDays: number
  showDays: boolean
  isAmount: boolean
  iconClass: string
  valueClass: string
  title: string
  subtitle: string
  valueLabel: string
  emptyText: string
}

const { t } = useI18n()
const {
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
} = useLeaderboards()

const leaderboardLimit = LEADERBOARD_LIMIT

function createBoard(options: Omit<LeaderboardBoard, 'restEntries' | 'hasMe'>): LeaderboardBoard {
  const entries = options.entries
  return {
    ...options,
    restEntries: entries.filter((entry) => entry.rank > 3),
    hasMe: entries.some((entry) => entry.isMe)
  }
}

const boards = computed<LeaderboardBoard[]>(() => [
  createBoard({
    key: 'week',
    entries: weekEntries.value,
    myRank: weekMyRank.value,
    myPoints: weekMyRecharged.value,
    myDays: 0,
    showDays: false,
    isAmount: true,
    iconClass: 'tone-board',
    valueClass: 'tone-board',
    title: t('leaderboard.week.title'),
    subtitle: t('leaderboard.week.subtitle'),
    valueLabel: t('leaderboard.week.valueLabel'),
    emptyText: t('leaderboard.week.empty')
  }),
  createBoard({
    key: 'month',
    entries: monthEntries.value,
    myRank: monthMyRank.value,
    myPoints: monthMyRecharged.value,
    myDays: 0,
    showDays: false,
    isAmount: true,
    iconClass: 'tone-board',
    valueClass: 'tone-board',
    title: t('leaderboard.month.title'),
    subtitle: t('leaderboard.month.subtitle'),
    valueLabel: t('leaderboard.month.valueLabel'),
    emptyText: t('leaderboard.month.empty')
  }),
  createBoard({
    key: 'recharge',
    entries: rechargeEntries.value,
    myRank: myRechargeRank.value,
    myPoints: myTotalRecharged.value,
    myDays: 0,
    showDays: false,
    isAmount: true,
    iconClass: 'tone-board',
    valueClass: 'tone-board',
    title: t('leaderboard.recharge.title'),
    subtitle: t('leaderboard.recharge.subtitle'),
    valueLabel: t('leaderboard.recharge.total'),
    emptyText: t('leaderboard.recharge.empty')
  }),
  createBoard({
    key: 'points',
    entries: pointsEntries.value,
    myRank: pointsMyRank.value,
    myPoints: pointsMyPoints.value,
    myDays: 0,
    showDays: true,
    isAmount: false,
    iconClass: 'tone-board',
    valueClass: 'tone-board',
    title: t('leaderboard.points.title'),
    subtitle: t('leaderboard.points.subtitle'),
    valueLabel: t('leaderboard.points.valueLabel'),
    emptyText: t('leaderboard.points.empty')
  })
])

const rechargeMoney = (value: number) =>
  `$${Number(value || 0).toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`

const formatBoardValue = (board: LeaderboardBoard, value: number) => {
  if (board.isAmount) {
    return rechargeMoney(value)
  }
  return Number(value || 0).toLocaleString()
}

const formatValueFor = (board: LeaderboardBoard) => (value: number) => formatBoardValue(board, value)

const boardDaysLabel = (_board: LeaderboardBoard, days: number) => t('leaderboard.points.daysLabel', { days })

const rankText = (rank: number) => (rank > 0 ? `#${rank}` : '—')
</script>

<style scoped>
.leaderboard-page {
  --lb-panel: rgba(255, 255, 255, 0.86);
  --lb-panel-border: rgb(var(--color-primary-500) / 0.16);
  --lb-ink: #302c42;
  --lb-muted: #8c86a4;
  --lb-line: rgb(var(--color-primary-500) / 0.13);
  --lb-accent: rgb(var(--color-primary-600));
  --lb-accent-soft: rgb(var(--color-primary-100) / 0.82);
  --lb-accent-tint: rgb(var(--color-primary-500) / 0.12);
  --lb-accent-tint-soft: rgb(var(--color-primary-500) / 0.05);
  --lb-accent-tint-strong: rgb(var(--color-primary-500) / 0.2);
  --lb-accent-border: rgb(var(--color-primary-500) / 0.3);
  --lb-accent-ring: rgb(var(--color-primary-500) / 0.12);
  --lb-accent-shadow: rgb(var(--color-primary-500) / 0.85);
  --lb-amber: #c9761c;
  padding: 18px;
  border-radius: 26px;
  color: var(--lb-ink);
  background:
    radial-gradient(circle at 8% 4%, rgb(var(--color-primary-300) / 0.24), transparent 34%),
    radial-gradient(circle at 92% 2%, rgb(var(--color-primary-400) / 0.18), transparent 32%),
    linear-gradient(128deg, #f7f3ff 0%, #fdf3f8 52%, #f4f7ff 100%);
  box-shadow: 0 22px 60px -42px rgba(92, 58, 158, 0.6);
}

.dark .leaderboard-page {
  --lb-panel: rgba(39, 35, 58, 0.86);
  --lb-panel-border: rgb(var(--color-primary-400) / 0.2);
  --lb-ink: #eeebf7;
  --lb-muted: #a8a2bd;
  --lb-line: rgb(var(--color-primary-400) / 0.16);
  --lb-accent: rgb(var(--color-primary-400));
  --lb-accent-soft: rgb(var(--color-primary-800) / 0.45);
  --lb-accent-tint: rgb(var(--color-primary-400) / 0.14);
  --lb-accent-tint-soft: rgb(var(--color-primary-400) / 0.06);
  --lb-accent-tint-strong: rgb(var(--color-primary-400) / 0.24);
  --lb-accent-border: rgb(var(--color-primary-400) / 0.38);
  --lb-accent-ring: rgb(var(--color-primary-300) / 0.16);
  --lb-accent-shadow: rgb(var(--color-primary-400) / 0.7);
  --lb-amber: #ffd977;
  background:
    radial-gradient(circle at 8% 4%, rgb(var(--color-primary-500) / 0.22), transparent 34%),
    radial-gradient(circle at 92% 2%, rgb(var(--color-primary-400) / 0.16), transparent 32%),
    linear-gradient(128deg, #1b1730 0%, #241b2e 52%, #171c31 100%);
}

.lb-panel {
  --tile-rgb: 124 58 237;
  --board-accent: #6d28d9;
  --board-amount: #6d28d9;
  --lb-accent: #6d28d9;
  --lb-amber: #6d28d9;
  --lb-line: rgb(var(--tile-rgb) / 0.16);
  --lb-accent-soft: rgb(var(--tile-rgb) / 0.14);
  --lb-accent-tint-soft: rgb(var(--tile-rgb) / 0.06);
  --lb-accent-border: rgb(var(--tile-rgb) / 0.34);
  background:
    radial-gradient(circle at 92% 0%, rgb(var(--tile-rgb) / 0.14), transparent 44%),
    var(--lb-panel);
  border: 1px solid rgb(var(--tile-rgb) / 0.24);
  border-radius: 20px;
  backdrop-filter: blur(14px);
  box-shadow: 0 14px 34px -28px rgb(var(--tile-rgb) / 0.55);
}

.lb-panel.tone-week {
  --tile-rgb: 217 119 6;
  --board-accent: #b45309;
  --board-amount: #b45309;
  --lb-accent: #b45309;
  --lb-amber: #b45309;
}

.lb-panel.tone-month {
  --tile-rgb: 37 99 235;
  --board-accent: #1d4ed8;
  --board-amount: #1d4ed8;
  --lb-accent: #1d4ed8;
  --lb-amber: #1d4ed8;
}

.lb-panel.tone-recharge {
  --tile-rgb: 5 150 105;
  --board-accent: #047857;
  --board-amount: #047857;
  --lb-accent: #047857;
  --lb-amber: #047857;
}

.lb-panel.tone-points {
  --tile-rgb: 124 58 237;
  --board-accent: #6d28d9;
  --board-amount: #6d28d9;
  --lb-accent: #6d28d9;
  --lb-amber: #6d28d9;
}

.dark .lb-panel {
  --lb-line: rgb(var(--tile-rgb) / 0.2);
  --lb-accent-soft: rgb(var(--tile-rgb) / 0.18);
  background:
    radial-gradient(circle at 92% 0%, rgb(var(--tile-rgb) / 0.18), transparent 44%),
    var(--lb-panel);
  border-color: rgb(var(--tile-rgb) / 0.28);
}

.dark .lb-panel.tone-week {
  --tile-rgb: 251 191 36;
  --board-accent: #fcd34d;
  --board-amount: #fcd34d;
  --lb-accent: #fcd34d;
  --lb-amber: #fcd34d;
}

.dark .lb-panel.tone-month {
  --tile-rgb: 96 165 250;
  --board-accent: #93c5fd;
  --board-amount: #93c5fd;
  --lb-accent: #93c5fd;
  --lb-amber: #93c5fd;
}

.dark .lb-panel.tone-recharge {
  --tile-rgb: 52 211 153;
  --board-accent: #6ee7b7;
  --board-amount: #6ee7b7;
  --lb-accent: #6ee7b7;
  --lb-amber: #6ee7b7;
}

.dark .lb-panel.tone-points {
  --tile-rgb: 167 139 250;
  --board-accent: #c4b5fd;
  --board-amount: #c4b5fd;
  --lb-accent: #c4b5fd;
  --lb-amber: #c4b5fd;
}

.lb-hero {
  border: 1px solid var(--lb-panel-border);
  border-radius: 22px;
  background: linear-gradient(108deg, var(--lb-accent-tint), var(--lb-accent-tint-soft) 58%, var(--lb-accent-tint-soft));
  backdrop-filter: blur(14px);
}

.hero-mark {
  color: #fff;
  background: linear-gradient(135deg, rgb(var(--color-primary-500)), rgb(var(--color-primary-600)));
  box-shadow: 0 12px 26px -12px var(--lb-accent-shadow);
}

.hero-stat {
  border: 1px solid var(--lb-panel-border);
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.6);
  padding: 8px 12px;
  min-width: 112px;
}

.dark .hero-stat {
  background: rgba(255, 255, 255, 0.05);
}

.hero-stat-accent {
  border-color: var(--lb-accent-border);
  background: rgba(226, 247, 241, 0.72);
}

.dark .hero-stat-accent {
  background: var(--lb-accent-tint);
}

.hero-stat-label {
  display: block;
  font-size: 11px;
  opacity: 0.62;
}

.hero-stat-value {
  display: block;
  margin-top: 2px;
  font-size: 18px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.hero-stat-value-amount {
  font-size: 16px;
  color: var(--lb-amber);
}

.lb-refresh {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 8px 12px;
  border-radius: 12px;
  border: 1px solid var(--lb-panel-border);
  background: rgba(255, 255, 255, 0.6);
  font-size: 11px;
  font-weight: 600;
  color: inherit;
  transition: background 0.2s ease, transform 0.2s ease;
}

.dark .lb-refresh {
  background: rgba(255, 255, 255, 0.06);
}

.lb-refresh:hover:not(:disabled) {
  background: var(--lb-accent-tint);
}

.lb-refresh:disabled {
  opacity: 0.6;
  cursor: default;
}

.lb-refresh .is-spinning {
  animation: lb-spin 0.8s linear infinite;
}

@keyframes lb-spin {
  to {
    transform: rotate(360deg);
  }
}

.hero-orb {
  position: absolute;
  border-radius: 999px;
  filter: blur(2px);
  pointer-events: none;
}

.hero-orb-a {
  width: 180px;
  height: 180px;
  right: 16%;
  top: -110px;
  background: radial-gradient(circle, var(--lb-accent-tint-strong), transparent 70%);
}

.hero-orb-b {
  width: 150px;
  height: 150px;
  right: -40px;
  bottom: -100px;
  background: radial-gradient(circle, var(--lb-accent-tint), transparent 70%);
}

.tone-board {
  color: var(--lb-accent);
}

.cell-divider {
  border-color: var(--lb-line);
}

.rank-row {
  border-radius: 10px;
  transition: background 0.2s ease;
}

.rank-row:hover {
  background: var(--lb-accent-tint-soft);
}

.rank-row.is-me {
  color: var(--lb-accent);
}

.rank-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 8px;
  font-size: 10px;
  font-weight: 700;
  background: var(--lb-line);
}

.rank-plain {
  color: var(--lb-accent);
  background: var(--lb-accent-soft);
}

.me-badge {
  display: inline-flex;
  align-items: center;
  flex-shrink: 0;
  padding: 1px 5px;
  border-radius: 999px;
  background: var(--lb-accent);
  color: #fff;
  font-size: 10px;
  font-weight: 700;
  line-height: 1.3;
  white-space: nowrap;
}

.my-rank {
  border: 1px dashed var(--lb-accent-border);
  background: var(--lb-accent-soft);
}
</style>
