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
      <router-link
        to="/leaderboards"
        class="inline-flex shrink-0 items-center gap-1 rounded-lg border border-gray-200 bg-white/70 px-2.5 py-1.5 text-xs font-medium text-gray-600 transition-colors hover:border-primary-300 hover:text-primary-600 dark:border-dark-700 dark:bg-dark-800/60 dark:text-dark-300 dark:hover:border-primary-500/40 dark:hover:text-primary-300"
      >
        {{ t('leaderboard.dashboard.viewAll') }}
        <Icon name="arrowRight" size="xs" />
      </router-link>
    </div>

    <div class="lb-dash-tabs" role="tablist" :aria-label="t('leaderboard.dashboard.title')">
      <button
        v-for="board in tabs"
        :key="board.key"
        type="button"
        role="tab"
        class="lb-dash-tab"
        :class="{ 'is-active': activeKey === board.key }"
        :aria-selected="activeKey === board.key"
        @click="activeKey = board.key"
      >
        {{ board.label }}
      </button>
    </div>

    <div class="mt-4 min-h-[236px]">
      <div v-if="loading" class="flex h-[236px] items-center justify-center text-xs text-gray-500 dark:text-dark-400">
        {{ t('leaderboard.loading') }}
      </div>
      <LeaderboardPodium
        v-else-if="activeBoard.entries.length"
        :key="activeBoard.key"
        :entries="activeBoard.entries"
        :value-label="activeBoard.valueLabel"
        :is-amount="activeBoard.isAmount"
        :format-value="formatValue"
      />
      <p v-else class="flex h-[236px] items-center justify-center text-xs text-gray-500 dark:text-dark-400">
        {{ activeBoard.emptyText }}
      </p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Icon } from '@/components/icons'
import LeaderboardPodium from './LeaderboardPodium.vue'
import { useLeaderboards, type LeaderboardEntry } from './useLeaderboards'

type BoardKey = 'week' | 'month' | 'recharge' | 'points'

interface DashboardBoard {
  key: BoardKey
  entries: LeaderboardEntry[]
  valueLabel: string
  isAmount: boolean
  emptyText: string
}

const { t } = useI18n()
const { loading, weekEntries, monthEntries, rechargeEntries, pointsEntries } = useLeaderboards()

const activeKey = ref<BoardKey>('week')

const tabs = computed<{ key: BoardKey; label: string }[]>(() => [
  { key: 'week', label: t('leaderboard.week.title') },
  { key: 'month', label: t('leaderboard.month.title') },
  { key: 'recharge', label: t('leaderboard.recharge.title') },
  { key: 'points', label: t('leaderboard.points.title') }
])

const boards = computed<Record<BoardKey, DashboardBoard>>(() => ({
  week: {
    key: 'week',
    entries: weekEntries.value,
    valueLabel: t('leaderboard.week.valueLabel'),
    isAmount: false,
    emptyText: t('leaderboard.week.empty')
  },
  month: {
    key: 'month',
    entries: monthEntries.value,
    valueLabel: t('leaderboard.month.valueLabel'),
    isAmount: false,
    emptyText: t('leaderboard.month.empty')
  },
  recharge: {
    key: 'recharge',
    entries: rechargeEntries.value,
    valueLabel: t('leaderboard.recharge.total'),
    isAmount: true,
    emptyText: t('leaderboard.recharge.empty')
  },
  points: {
    key: 'points',
    entries: pointsEntries.value,
    valueLabel: t('leaderboard.points.valueLabel'),
    isAmount: false,
    emptyText: t('leaderboard.points.empty')
  }
}))

const activeBoard = computed(() => boards.value[activeKey.value])

function formatValue(value: number): string {
  if (activeKey.value === 'recharge') {
    return `$${Number(value || 0).toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
  }
  return Number(value || 0).toLocaleString()
}
</script>

<style scoped>
.lb-dash-card {
  --lb-accent: rgb(var(--color-primary-600));
  position: relative;
  overflow: hidden;
  padding: 18px;
  border-radius: 20px;
  border: 1px solid rgb(var(--color-primary-500) / 0.14);
  background:
    radial-gradient(circle at 92% 0%, rgb(var(--color-primary-400) / 0.12), transparent 38%),
    linear-gradient(180deg, rgba(255, 255, 255, 0.92), rgba(255, 255, 255, 0.78));
  box-shadow: 0 16px 36px -30px rgba(92, 58, 158, 0.55);
}

:global(.dark) .lb-dash-card {
  --lb-accent: rgb(var(--color-primary-400));
  border-color: rgb(var(--color-primary-400) / 0.18);
  background:
    radial-gradient(circle at 92% 0%, rgb(var(--color-primary-500) / 0.16), transparent 38%),
    linear-gradient(180deg, rgba(39, 35, 58, 0.86), rgba(31, 28, 46, 0.78));
  box-shadow: 0 16px 36px -30px rgba(0, 0, 0, 0.7);
}

.lb-dash-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.lb-dash-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  flex-shrink: 0;
  border-radius: 12px;
  color: #fff;
  background: linear-gradient(135deg, rgb(var(--color-primary-500)), rgb(var(--color-primary-600)));
  box-shadow: 0 10px 22px -12px rgb(var(--color-primary-500) / 0.85);
}

.lb-dash-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 14px;
  padding: 3px;
  width: fit-content;
  border-radius: 12px;
  border: 1px solid rgb(var(--color-primary-500) / 0.12);
  background: rgb(var(--color-primary-500) / 0.06);
}

:global(.dark) .lb-dash-tabs {
  border-color: rgb(var(--color-primary-400) / 0.16);
  background: rgb(var(--color-primary-400) / 0.08);
}

.lb-dash-tab {
  padding: 5px 11px;
  border-radius: 9px;
  font-size: 12px;
  font-weight: 600;
  line-height: 1.3;
  color: inherit;
  opacity: 0.62;
  transition: background 0.2s ease, opacity 0.2s ease, box-shadow 0.2s ease;
}

.lb-dash-tab:hover {
  opacity: 0.9;
}

.lb-dash-tab.is-active {
  opacity: 1;
  color: var(--lb-accent);
  background: rgba(255, 255, 255, 0.92);
  box-shadow: 0 4px 12px -8px rgba(92, 58, 158, 0.5);
}

:global(.dark) .lb-dash-tab.is-active {
  background: rgba(255, 255, 255, 0.1);
}
</style>
