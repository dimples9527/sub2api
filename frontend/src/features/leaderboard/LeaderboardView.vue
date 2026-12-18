<template>
  <AppLayout>
    <div class="leaderboard-page mx-auto max-w-[1440px]">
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
              <span class="hero-stat-label">{{ t('leaderboard.myCheckInRank') }}</span>
              <span class="hero-stat-value">{{ rankText(mySignInRank) }}</span>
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

      <!-- 榜单卡片 -->
      <div class="mt-4 grid gap-4 xl:grid-cols-2">
        <!-- 签到榜单 -->
        <section class="lb-panel flex flex-col p-4 sm:p-5">
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div>
              <h2 class="flex items-center gap-2 text-sm font-semibold">
                <Icon name="trophy" size="sm" class="tone-accent" />
                {{ t('checkin.leaderboard.title') }}
              </h2>
              <p class="mt-1 text-[11px] opacity-55">
                {{ t('checkin.leaderboard.updateHint') }} · {{ t('checkin.leaderboard.limitHint', { count: leaderboardLimit }) }}
              </p>
            </div>
            <div class="tab-switch flex shrink-0 p-0.5">
              <button
                v-for="tab in (['total', 'month'] as const)"
                :key="tab"
                type="button"
                class="tab-button"
                :class="{ 'is-active': rankTab === tab }"
                @click="rankTab = tab"
              >
                {{ t(`checkin.leaderboard.${tab}Tab`) }}
              </button>
            </div>
          </div>

          <div v-if="signInEntries.length" class="podium-stage mt-4">
            <template v-for="slot in signInPodiumSlots" :key="slot.rank">
              <div
                v-if="slot.entry"
                class="podium-col"
                :class="[`podium-place-${slot.rank}`, { 'is-me': slot.entry.isMe }]"
                :aria-label="t('checkin.leaderboard.topThree', { rank: slot.rank })"
              >
                <div class="podium-winner">
                  <span v-if="slot.rank === 1" class="podium-crown">👑</span>
                  <span v-else class="podium-crown-space"></span>
                  <span class="podium-medal" :class="`podium-medal-${slot.rank}`">{{ slot.rank }}</span>
                  <p class="podium-name-row">
                    <span class="podium-name" :title="slot.entry.name">{{ slot.entry.name }}</span>
                    <span v-if="slot.entry.isMe" class="me-badge">{{ t('checkin.leaderboard.me') }}</span>
                  </p>
                  <p class="podium-points tabular-nums">{{ slot.entry.points.toLocaleString() }}</p>
                  <p class="podium-label">
                    {{ rankTab === 'total' ? t('checkin.leaderboard.totalPoints') : t('checkin.leaderboard.monthPoints') }}
                  </p>
                </div>
                <div class="podium-block" :class="`podium-block-${slot.rank}`">
                  <span class="podium-block-top"></span>
                  <span class="podium-block-side"></span>
                  <span class="podium-block-num">{{ slot.rank }}</span>
                </div>
              </div>
              <div v-else class="podium-col podium-empty" aria-hidden="true"></div>
            </template>
          </div>

          <div
            v-if="signInRestEntries.length"
            class="mt-4 grid grid-cols-[30px_minmax(0,1fr)_44px_46px_60px] gap-1 border-b pb-2 text-[10px] opacity-55 cell-divider"
          >
            <span>{{ t('checkin.leaderboard.rank') }}</span>
            <span>{{ t('checkin.leaderboard.user') }}</span>
            <span class="text-right">{{ t('checkin.leaderboard.streak') }}</span>
            <span class="text-right">{{ t('checkin.leaderboard.total') }}</span>
            <span class="text-right">
              {{ rankTab === 'total' ? t('checkin.leaderboard.totalPoints') : t('checkin.leaderboard.monthPoints') }}
            </span>
          </div>

          <div class="mt-1 flex-1">
            <div
              v-for="entry in signInRestEntries"
              :key="entry.rank"
              class="rank-row grid grid-cols-[30px_minmax(0,1fr)_44px_46px_60px] items-center gap-1 py-2 text-xs"
              :class="{ 'is-me': entry.isMe }"
            >
              <span class="rank-badge rank-plain">{{ entry.rank }}</span>
              <span class="flex min-w-0 items-center gap-1" :title="entry.name">
                <span class="min-w-0 truncate">{{ entry.name }}</span>
                <span v-if="entry.isMe" class="me-badge">{{ t('checkin.leaderboard.me') }}</span>
              </span>
              <span class="text-right tabular-nums">{{ entry.streak }}{{ t('checkin.unit.day') }}</span>
              <span class="text-right font-semibold tabular-nums">{{ entry.total }}{{ t('checkin.unit.day') }}</span>
              <span class="text-right font-semibold tabular-nums tone-accent">{{ entry.points }}</span>
            </div>
            <p v-if="!signInEntries.length" class="py-8 text-center text-xs opacity-50">
              {{ loading ? t('leaderboard.loading') : t('checkin.leaderboard.empty') }}
            </p>
          </div>

          <div
            v-if="!loading && !signInEntries.some((entry) => entry.isMe) && (mySignInRank > 0 || totalDays > 0)"
            class="my-rank mt-2 grid grid-cols-[30px_minmax(0,1fr)_44px_46px_60px] items-center gap-1 rounded-xl px-2 py-2 text-xs"
          >
            <span class="rank-badge rank-plain">{{ rankText(mySignInRank) }}</span>
            <span class="min-w-0 truncate font-semibold">{{ t('checkin.leaderboard.me') }}</span>
            <span class="text-right tabular-nums">{{ streak }}{{ t('checkin.unit.day') }}</span>
            <span class="text-right font-semibold tabular-nums">{{ totalDays }}{{ t('checkin.unit.day') }}</span>
            <span class="text-right font-semibold tabular-nums tone-accent">
              {{ rankTab === 'total' ? pointsEarned : monthPoints }}
            </span>
          </div>
        </section>

        <!-- 充值总榜 -->
        <section class="lb-panel flex flex-col p-4 sm:p-5">
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div>
              <h2 class="flex items-center gap-2 text-sm font-semibold">
                <Icon name="trophy" size="sm" class="tone-amber" />
                {{ t('leaderboard.recharge.title') }}
              </h2>
              <p class="mt-1 text-[11px] opacity-55">
                {{ t('leaderboard.recharge.subtitle') }} · {{ t('leaderboard.recharge.limitHint', { count: leaderboardLimit }) }}
              </p>
            </div>
          </div>

          <div v-if="rechargeEntries.length" class="podium-stage mt-4">
            <template v-for="slot in rechargePodiumSlots" :key="slot.rank">
              <div
                v-if="slot.entry"
                class="podium-col"
                :class="[`podium-place-${slot.rank}`, { 'is-me': slot.entry.isMe }]"
                :aria-label="t('checkin.leaderboard.topThree', { rank: slot.rank })"
              >
                <div class="podium-winner">
                  <span v-if="slot.rank === 1" class="podium-crown">👑</span>
                  <span v-else class="podium-crown-space"></span>
                  <span class="podium-medal" :class="`podium-medal-${slot.rank}`">{{ slot.rank }}</span>
                  <p class="podium-name-row">
                    <span class="podium-name" :title="slot.entry.name">{{ slot.entry.name }}</span>
                    <span v-if="slot.entry.isMe" class="me-badge">{{ t('leaderboard.recharge.me') }}</span>
                  </p>
                  <p class="podium-points is-amount tabular-nums">{{ rechargeMoney(slot.entry.totalRecharged) }}</p>
                  <p class="podium-label">{{ t('leaderboard.recharge.total') }}</p>
                </div>
                <div class="podium-block" :class="`podium-block-${slot.rank}`">
                  <span class="podium-block-top"></span>
                  <span class="podium-block-side"></span>
                  <span class="podium-block-num">{{ slot.rank }}</span>
                </div>
              </div>
              <div v-else class="podium-col podium-empty" aria-hidden="true"></div>
            </template>
          </div>

          <div
            v-if="rechargeRestEntries.length"
            class="mt-4 grid grid-cols-[30px_minmax(0,1fr)_104px] gap-1 border-b pb-2 text-[10px] opacity-55 cell-divider"
          >
            <span>{{ t('checkin.leaderboard.rank') }}</span>
            <span>{{ t('checkin.leaderboard.user') }}</span>
            <span class="text-right">{{ t('leaderboard.recharge.total') }}</span>
          </div>

          <div class="mt-1 flex-1">
            <div
              v-for="entry in rechargeRestEntries"
              :key="entry.rank"
              class="rank-row grid grid-cols-[30px_minmax(0,1fr)_104px] items-center gap-1 py-2 text-xs"
              :class="{ 'is-me': entry.isMe }"
            >
              <span class="rank-badge rank-plain">{{ entry.rank }}</span>
              <span class="flex min-w-0 items-center gap-1" :title="entry.name">
                <span class="min-w-0 truncate">{{ entry.name }}</span>
                <span v-if="entry.isMe" class="me-badge">{{ t('leaderboard.recharge.me') }}</span>
              </span>
              <span class="text-right font-semibold tabular-nums tone-amber">{{ rechargeMoney(entry.totalRecharged) }}</span>
            </div>
            <p v-if="!rechargeEntries.length" class="py-8 text-center text-xs opacity-50">
              {{ loading ? t('leaderboard.loading') : t('leaderboard.recharge.empty') }}
            </p>
          </div>

          <div
            v-if="!loading && !rechargeEntries.some((entry) => entry.isMe) && (myRechargeRank > 0 || myTotalRecharged > 0)"
            class="my-rank mt-2 grid grid-cols-[30px_minmax(0,1fr)_104px] items-center gap-1 rounded-xl px-2 py-2 text-xs"
          >
            <span class="rank-badge rank-plain">{{ rankText(myRechargeRank) }}</span>
            <span class="min-w-0 truncate font-semibold">{{ t('leaderboard.recharge.me') }}</span>
            <span class="text-right font-semibold tabular-nums tone-amber">{{ rechargeMoney(myTotalRecharged) }}</span>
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
import { LEADERBOARD_LIMIT, useLeaderboards } from './useLeaderboards'

const { t } = useI18n()
const {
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
} = useLeaderboards()

const leaderboardLimit = LEADERBOARD_LIMIT

const signInPodiumSlots = computed(() => [
  { rank: 2, entry: signInEntries.value.find((entry) => entry.rank === 2) ?? null },
  { rank: 1, entry: signInEntries.value.find((entry) => entry.rank === 1) ?? null },
  { rank: 3, entry: signInEntries.value.find((entry) => entry.rank === 3) ?? null }
])

const signInRestEntries = computed(() => signInEntries.value.filter((entry) => entry.rank > 3))

const rechargePodiumSlots = computed(() => [
  { rank: 2, entry: rechargeEntries.value.find((entry) => entry.rank === 2) ?? null },
  { rank: 1, entry: rechargeEntries.value.find((entry) => entry.rank === 1) ?? null },
  { rank: 3, entry: rechargeEntries.value.find((entry) => entry.rank === 3) ?? null }
])

const rechargeRestEntries = computed(() => rechargeEntries.value.filter((entry) => entry.rank > 3))

const rechargeMoney = (value: number) =>
  `$${Number(value || 0).toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`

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

:global(.dark) .leaderboard-page {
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
  background: var(--lb-panel);
  border: 1px solid var(--lb-panel-border);
  border-radius: 20px;
  backdrop-filter: blur(14px);
  box-shadow: 0 14px 34px -28px rgba(83, 52, 146, 0.55);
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

:global(.dark) .hero-stat {
  background: rgba(255, 255, 255, 0.05);
}

.hero-stat-accent {
  border-color: var(--lb-accent-border);
  background: rgba(226, 247, 241, 0.72);
}

:global(.dark) .hero-stat-accent {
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

:global(.dark) .lb-refresh {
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

.tone-accent {
  color: var(--lb-accent);
}

.tone-amber {
  color: var(--lb-amber);
}

.tab-switch {
  border-radius: 999px;
  background: var(--lb-accent-tint);
}

.tab-button {
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  opacity: 0.6;
  transition: all 0.25s ease;
}

.tab-button.is-active {
  color: #fff;
  opacity: 1;
  background: var(--lb-accent);
  box-shadow: 0 6px 14px -8px rgba(124, 77, 219, 0.9);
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

/* 领奖台（与签到中心榜单保持一致的立体台阶样式） */
.podium-stage {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  align-items: end;
  gap: 8px;
  padding: 4px 4px 0;
}

.podium-col {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  min-width: 0;
}

.podium-winner {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 100%;
  min-width: 0;
  margin-bottom: 8px;
}

.podium-crown,
.podium-crown-space {
  height: 26px;
  font-size: 22px;
  line-height: 26px;
}

.podium-medal {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 15px;
  font-weight: 700;
  border: 2px solid rgba(255, 255, 255, 0.8);
  box-shadow: 0 4px 10px rgba(0, 0, 0, 0.14);
}

.podium-medal-1 { background: linear-gradient(145deg, #ffd977, #e8932a); width: 40px; height: 40px; font-size: 17px; }
.podium-medal-2 { background: linear-gradient(145deg, #dfe4ee, #909aae); }
.podium-medal-3 { background: linear-gradient(145deg, #e8b98f, #b5764a); }

.podium-name-row {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 3px;
  margin-top: 6px;
  max-width: 100%;
}

.podium-name {
  min-width: 0;
  max-width: 100%;
  font-size: 11px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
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

.podium-points {
  margin-top: 1px;
  font-size: 15px;
  font-weight: 700;
  color: var(--lb-accent);
}

.podium-points.is-amount {
  max-width: 100%;
  font-size: 13px;
  color: var(--lb-amber);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.podium-label {
  font-size: 10px;
  opacity: 0.55;
  line-height: 1.2;
}

.podium-block {
  position: relative;
  width: calc(100% - 14px);
  border-radius: 4px 4px 0 0;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding-top: 8px;
  color: rgba(255, 255, 255, 0.92);
  font-size: 22px;
  font-weight: 700;
  text-shadow: 0 1px 3px rgba(0, 0, 0, 0.25);
}

.podium-block-top {
  position: absolute;
  left: 0;
  top: 0;
  width: 100%;
  height: 16px;
  transform: skewX(-42deg);
  transform-origin: left bottom;
  border-radius: 4px 4px 0 0;
}

.podium-block-side {
  position: absolute;
  right: -14px;
  top: -8px;
  width: 14px;
  transform: skewY(-42deg);
  transform-origin: left top;
  border-radius: 0 4px 0 0;
}

.podium-block-num { position: relative; z-index: 1; }

.podium-place-1 .podium-block { height: 96px; }
.podium-place-1 .podium-block .podium-block-side { height: 96px; }
.podium-place-2 .podium-block { height: 72px; }
.podium-place-2 .podium-block .podium-block-side { height: 72px; }
.podium-place-3 .podium-block { height: 56px; }
.podium-place-3 .podium-block .podium-block-side { height: 56px; }

.podium-block-1 { background: linear-gradient(180deg, #ffd977, #e8932a 60%, #c9761c); }
.podium-block-1 .podium-block-top { background: linear-gradient(180deg, #ffe9a8, #ffd977); }
.podium-block-1 .podium-block-side { background: linear-gradient(180deg, #d98f2e, #a85f12); }
.podium-block-2 { background: linear-gradient(180deg, #e6eaf2, #a6b0c2 60%, #8792a6); }
.podium-block-2 .podium-block-top { background: linear-gradient(180deg, #fbfcff, #e6eaf2); }
.podium-block-2 .podium-block-side { background: linear-gradient(180deg, #9aa5b8, #6f7a8f); }
.podium-block-3 { background: linear-gradient(180deg, #eec29c, #c18155 60%, #a2663f); }
.podium-block-3 .podium-block-top { background: linear-gradient(180deg, #f7dcc2, #eec29c); }
.podium-block-3 .podium-block-side { background: linear-gradient(180deg, #b5764a, #8a5230); }

.podium-col.is-me .podium-name {
  color: var(--lb-accent);
  text-decoration: underline;
}

.podium-empty {
  min-height: 1px;
}

.my-rank {
  border: 1px dashed var(--lb-accent-border);
  background: var(--lb-accent-soft);
}
</style>
