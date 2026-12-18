<template>
  <section class="lb-dash-card">
    <div class="lb-dash-head">
      <div class="flex min-w-0 items-center gap-3">
        <span class="lb-dash-mark">
          <Icon name="trophy" size="sm" />
        </span>
        <div class="min-w-0">
          <h2 class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('leaderboard.dashboard.title') }}
          </h2>
          <p class="mt-0.5 truncate text-xs text-gray-500 dark:text-dark-400">
            {{ t('leaderboard.dashboard.subtitle') }}
          </p>
        </div>
      </div>

      <div class="lb-dash-actions">
        <button
          type="button"
          class="lb-checkin-btn"
          :class="{ 'is-done': checkedToday }"
          :disabled="checkinBusy || checkedToday"
          @click="emit('check-in')"
        >
          <Icon :name="checkedToday ? 'checkCircle' : 'calendar'" size="xs" />
          {{
            checkinBusy
              ? t('checkin.mine.checking')
              : checkedToday
                ? t('checkin.mine.checkedButton')
                : t('checkin.mine.checkIn')
          }}
        </button>
        <router-link
          to="/check-in"
          class="lb-center-link"
        >
          <Icon name="calendar" size="xs" />
          {{ t('dashboard.checkInCenter') }}
          <Icon name="arrowRight" size="xs" />
        </router-link>
        <router-link
          to="/leaderboards"
          class="lb-view-all"
        >
          {{ t('leaderboard.dashboard.viewAll') }}
          <Icon name="arrowRight" size="xs" />
        </router-link>
      </div>
    </div>

    <div v-if="loading" class="lb-dash-loading">
      {{ t('leaderboard.loading') }}
    </div>

    <div v-else class="lb-board-grid">
      <article
        v-for="board in boards"
        :key="board.key"
        class="lb-board-tile"
        :class="`tone-${board.key}`"
      >
        <div class="lb-board-head">
          <span class="lb-board-mark">
            <Icon name="trophy" size="xs" />
          </span>
          <div class="min-w-0">
            <h3 class="lb-board-title truncate text-xs font-semibold">
              {{ board.title }}
            </h3>
            <p class="truncate text-[10px] text-gray-500 dark:text-dark-400" :title="board.subtitle">
              {{ board.subtitle }}
            </p>
          </div>
        </div>

        <div class="lb-board-body">
          <LeaderboardPodium
            v-if="board.entries.length"
            :entries="board.entries"
            :value-label="board.valueLabel"
            :is-amount="board.isAmount"
            :format-value="board.formatValue"
          />
          <p v-else class="lb-board-empty">{{ board.emptyText }}</p>
        </div>
      </article>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Icon } from '@/components/icons'
import LeaderboardPodium from './LeaderboardPodium.vue'
import { useLeaderboards, type LeaderboardEntry } from './useLeaderboards'

type BoardKey = 'week' | 'month' | 'recharge' | 'points'

interface DashboardBoard {
  key: BoardKey
  entries: LeaderboardEntry[]
  title: string
  subtitle: string
  valueLabel: string
  isAmount: boolean
  emptyText: string
  formatValue: (value: number) => string
}

interface Props {
  checkedToday?: boolean
  checkinBusy?: boolean
}

withDefaults(defineProps<Props>(), {
  checkedToday: false,
  checkinBusy: false
})

const emit = defineEmits<{
  (e: 'check-in'): void
}>()

const { t } = useI18n()
const { loading, weekEntries, monthEntries, rechargeEntries, pointsEntries } = useLeaderboards()

const rechargeMoney = (value: number) =>
  `$${Number(value || 0).toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`

const formatPoints = (value: number) => Number(value || 0).toLocaleString()

const boards = computed<DashboardBoard[]>(() => [
  {
    key: 'week',
    entries: weekEntries.value,
    title: t('leaderboard.week.title'),
    subtitle: t('leaderboard.week.subtitle'),
    valueLabel: t('leaderboard.week.valueLabel'),
    isAmount: true,
    emptyText: t('leaderboard.week.empty'),
    formatValue: rechargeMoney
  },
  {
    key: 'month',
    entries: monthEntries.value,
    title: t('leaderboard.month.title'),
    subtitle: t('leaderboard.month.subtitle'),
    valueLabel: t('leaderboard.month.valueLabel'),
    isAmount: true,
    emptyText: t('leaderboard.month.empty'),
    formatValue: rechargeMoney
  },
  {
    key: 'recharge',
    entries: rechargeEntries.value,
    title: t('leaderboard.recharge.title'),
    subtitle: t('leaderboard.recharge.subtitle'),
    valueLabel: t('leaderboard.recharge.total'),
    isAmount: true,
    emptyText: t('leaderboard.recharge.empty'),
    formatValue: rechargeMoney
  },
  {
    key: 'points',
    entries: pointsEntries.value,
    title: t('leaderboard.points.title'),
    subtitle: t('leaderboard.points.subtitle'),
    valueLabel: t('leaderboard.points.valueLabel'),
    isAmount: false,
    emptyText: t('leaderboard.points.empty'),
    formatValue: formatPoints
  }
])
</script>

<style scoped>
.lb-dash-card {
  --lb-accent: rgb(var(--color-primary-600));
  --lb-amber: #c9761c;
  position: relative;
  overflow: hidden;
  padding: 18px;
  border-radius: 22px;
  border: 1px solid rgb(var(--color-primary-500) / 0.14);
  background:
    radial-gradient(circle at 6% 0%, rgb(var(--color-primary-400) / 0.16), transparent 34%),
    radial-gradient(circle at 94% 4%, rgba(241, 182, 61, 0.14), transparent 30%),
    linear-gradient(180deg, rgba(255, 255, 255, 0.94), rgba(255, 255, 255, 0.78));
  box-shadow: 0 18px 40px -32px rgba(92, 58, 158, 0.6);
}

.dark .lb-dash-card {
  --lb-accent: rgb(var(--color-primary-400));
  --lb-amber: #ffd977;
  border-color: rgb(var(--color-primary-400) / 0.18);
  background:
    radial-gradient(circle at 6% 0%, rgb(var(--color-primary-500) / 0.2), transparent 34%),
    radial-gradient(circle at 94% 4%, rgba(241, 182, 61, 0.1), transparent 30%),
    linear-gradient(180deg, rgba(39, 35, 58, 0.88), rgba(31, 28, 46, 0.78));
  box-shadow: 0 18px 40px -32px rgba(0, 0, 0, 0.72);
}

.lb-dash-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.lb-dash-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  border-radius: 13px;
  color: #fff;
  background: linear-gradient(135deg, rgb(var(--color-primary-500)), rgb(var(--color-primary-600)));
  box-shadow: 0 10px 22px -12px rgb(var(--color-primary-500) / 0.85);
}

.lb-dash-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.lb-checkin-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 8px 14px;
  border-radius: 12px;
  border: 1px solid rgba(201, 118, 28, 0.32);
  background: linear-gradient(135deg, #ffe08a, #f0b13f);
  color: #5c3a06;
  font-size: 12px;
  font-weight: 700;
  line-height: 1.2;
  box-shadow:
    0 10px 20px -12px rgba(201, 118, 28, 0.75),
    inset 0 1px 0 rgba(255, 255, 255, 0.55);
  transition: transform 0.18s ease, box-shadow 0.18s ease, opacity 0.18s ease;
}

.lb-checkin-btn:hover:not(:disabled) {
  transform: translateY(-1px);
  box-shadow:
    0 14px 24px -12px rgba(201, 118, 28, 0.8),
    inset 0 1px 0 rgba(255, 255, 255, 0.6);
}

.lb-checkin-btn:active:not(:disabled) {
  transform: translateY(0);
}

.lb-checkin-btn:disabled {
  cursor: default;
}

.lb-checkin-btn.is-done {
  border-color: rgba(16, 185, 129, 0.26);
  background: rgba(16, 185, 129, 0.12);
  color: #047857;
  box-shadow: none;
}

.dark .lb-checkin-btn.is-done {
  border-color: rgba(52, 211, 153, 0.24);
  background: rgba(16, 185, 129, 0.14);
  color: #6ee7b7;
}

.lb-center-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 8px 12px;
  border-radius: 12px;
  border: 1px solid rgb(var(--color-primary-500) / 0.28);
  background: rgb(var(--color-primary-500) / 0.08);
  color: var(--lb-accent);
  font-size: 12px;
  font-weight: 600;
  line-height: 1.2;
  transition: border-color 0.18s ease, background 0.18s ease, transform 0.18s ease;
}

.lb-center-link:hover {
  border-color: rgb(var(--color-primary-500) / 0.45);
  background: rgb(var(--color-primary-500) / 0.15);
  transform: translateY(-1px);
}

.dark .lb-center-link {
  border-color: rgb(var(--color-primary-400) / 0.34);
  background: rgb(var(--color-primary-400) / 0.12);
  color: rgb(var(--color-primary-300));
}

.dark .lb-center-link:hover {
  background: rgb(var(--color-primary-400) / 0.2);
}

.lb-view-all {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 8px 12px;
  border-radius: 12px;
  border: 1px solid rgba(148, 163, 184, 0.24);
  background: rgba(255, 255, 255, 0.66);
  color: #64748b;
  font-size: 12px;
  font-weight: 600;
  line-height: 1.2;
  transition: border-color 0.18s ease, color 0.18s ease, background 0.18s ease;
}

.lb-view-all:hover {
  border-color: rgb(var(--color-primary-400) / 0.42);
  background: rgb(var(--color-primary-500) / 0.08);
  color: var(--lb-accent);
}

.dark .lb-view-all {
  border-color: rgba(255, 255, 255, 0.08);
  background: rgba(255, 255, 255, 0.05);
  color: #cbd5e1;
}

.lb-dash-loading {
  display: flex;
  min-height: 300px;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  color: #94a3b8;
}

.dark .lb-dash-loading {
  color: #8b93aa;
}

.lb-board-grid {
  display: grid;
  grid-template-columns: repeat(1, minmax(0, 1fr));
  gap: 12px;
  margin-top: 16px;
}

@media (min-width: 640px) {
  .lb-board-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (min-width: 1280px) {
  .lb-board-grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

.lb-board-tile {
  --tile-rgb: 124 58 237;
  --board-accent: #6d28d9;
  --board-amount: #6d28d9;
  position: relative;
  display: flex;
  min-width: 0;
  flex-direction: column;
  overflow: hidden;
  padding: 12px 8px 14px;
  border-radius: 18px;
  border: 1px solid rgb(var(--tile-rgb) / 0.22);
  background:
    radial-gradient(circle at 100% 0%, rgb(var(--tile-rgb) / 0.14), transparent 42%),
    radial-gradient(circle at 50% 100%, rgb(var(--tile-rgb) / 0.12), transparent 58%),
    rgba(255, 255, 255, 0.62);
  box-shadow: 0 12px 26px -24px rgb(var(--tile-rgb) / 0.55);
}

.lb-board-tile.tone-week {
  --tile-rgb: 217 119 6;
  --board-accent: #b45309;
  --board-amount: #b45309;
}

.lb-board-tile.tone-month {
  --tile-rgb: 37 99 235;
  --board-accent: #1d4ed8;
  --board-amount: #1d4ed8;
}

.lb-board-tile.tone-recharge {
  --tile-rgb: 5 150 105;
  --board-accent: #047857;
  --board-amount: #047857;
}

.lb-board-tile.tone-points {
  --tile-rgb: 124 58 237;
  --board-accent: #6d28d9;
  --board-amount: #6d28d9;
}

.dark .lb-board-tile {
  border-color: rgb(var(--tile-rgb) / 0.28);
  background:
    radial-gradient(circle at 100% 0%, rgb(var(--tile-rgb) / 0.17), transparent 42%),
    radial-gradient(circle at 50% 100%, rgb(var(--tile-rgb) / 0.14), transparent 58%),
    rgba(255, 255, 255, 0.035);
}

.dark .lb-board-tile.tone-week {
  --tile-rgb: 251 191 36;
  --board-accent: #fcd34d;
  --board-amount: #fcd34d;
}

.dark .lb-board-tile.tone-month {
  --tile-rgb: 96 165 250;
  --board-accent: #93c5fd;
  --board-amount: #93c5fd;
}

.dark .lb-board-tile.tone-recharge {
  --tile-rgb: 52 211 153;
  --board-accent: #6ee7b7;
  --board-amount: #6ee7b7;
}

.dark .lb-board-tile.tone-points {
  --tile-rgb: 167 139 250;
  --board-accent: #c4b5fd;
  --board-amount: #c4b5fd;
}

.lb-board-head {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  padding: 0 4px;
}

.lb-board-title {
  color: var(--board-accent);
}

.lb-board-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  flex-shrink: 0;
  border-radius: 8px;
  background: rgb(var(--tile-rgb) / 0.14);
  color: var(--board-accent);
}

.lb-board-body {
  display: flex;
  flex: 1;
  min-height: 228px;
  align-items: flex-start;
  justify-content: center;
  padding-top: 4px;
}

.lb-board-empty {
  display: flex;
  min-height: 228px;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  color: #94a3b8;
}

.dark .lb-board-empty {
  color: #8b93aa;
}
</style>
