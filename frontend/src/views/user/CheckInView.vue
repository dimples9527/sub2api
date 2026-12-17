<template>
  <AppLayout>
    <div class="checkin-page mx-auto max-w-[1680px]">
      <!-- 顶部概览 -->
      <section class="ci-hero relative overflow-hidden px-5 py-5 sm:px-7">
        <div class="relative z-10 flex flex-col gap-5 lg:flex-row lg:items-center lg:justify-between">
          <div class="flex items-center gap-3.5">
            <div class="hero-mark flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl">
              <Icon name="calendar" size="lg" />
            </div>
            <div>
              <h1 class="text-xl font-bold tracking-tight sm:text-2xl">{{ t('checkin.title') }}</h1>
              <p class="mt-1 text-xs opacity-70 sm:text-sm">{{ t('checkin.subtitle') }}</p>
            </div>
          </div>

          <div class="grid grid-cols-2 gap-2.5 sm:grid-cols-4">
            <div class="hero-stat">
              <span class="hero-stat-label">{{ t('checkin.stats.streak') }}</span>
              <span class="hero-stat-value">{{ streak }}<small>{{ t('checkin.unit.day') }}</small></span>
            </div>
            <div class="hero-stat">
              <span class="hero-stat-label">{{ t('checkin.stats.total') }}</span>
              <span class="hero-stat-value">{{ totalDays }}<small>{{ t('checkin.unit.day') }}</small></span>
            </div>
            <div class="hero-stat">
              <span class="hero-stat-label">{{ t('checkin.stats.earned') }}</span>
              <span class="hero-stat-value">{{ pointsText(pointsEarned) }}</span>
            </div>
            <div class="hero-stat hero-stat-accent">
              <span class="hero-stat-label">{{ t(checkedToday ? 'checkin.stats.todayEarned' : 'checkin.stats.todayReward') }}</span>
              <span class="hero-stat-value">{{ todayStatusText }}</span>
            </div>
          </div>
        </div>
        <span class="hero-orb hero-orb-a" aria-hidden="true"></span>
        <span class="hero-orb hero-orb-b" aria-hidden="true"></span>
      </section>

      <!-- 里程碑进度 -->
      <section class="ci-panel mt-4 px-5 py-4">
        <div class="flex flex-wrap items-center gap-2">
          <span class="kicker-icon"><Icon name="sparkles" size="sm" /></span>
          <h2 class="text-sm font-semibold">{{ t('checkin.progress.title') }}</h2>
          <span class="text-xs opacity-60">
            {{ nextMilestone
              ? t('checkin.progress.next', { days: daysToNext, reward: pointsText(nextMilestone.points) })
              : t('checkin.progress.done') }}
          </span>
          <span class="ml-auto rounded-full px-2.5 py-1 text-[11px] font-medium progress-badge">
            {{ milestones.filter((item) => streak >= item.day).length }} / {{ milestones.length }}
          </span>
        </div>

        <div class="progress-wrap mt-4">
          <div class="progress-rail">
            <div class="progress-fill" :style="{ width: `${progress}%` }"></div>
          </div>
          <div class="progress-nodes" :style="{ gridTemplateColumns: `repeat(${Math.max(milestones.length, 1)}, minmax(0, 1fr))` }">
            <div
              v-for="item in milestones"
              :key="item.day"
              class="progress-node"
              :class="{ 'is-active': streak >= item.day }"
            >
              <span class="progress-dot">
                <Icon v-if="streak >= item.day" name="check" size="xs" />
              </span>
              <span class="mt-2 text-xs font-semibold">{{ item.day }}{{ t('checkin.unit.day') }}</span>
              <span class="text-[11px] opacity-60">{{ pointsText(item.points) }}</span>
            </div>
          </div>
        </div>
      </section>

      <!-- 三栏主体 -->
      <div class="mt-4 grid gap-4 xl:grid-cols-[minmax(330px,1fr)_minmax(440px,1.45fr)_minmax(300px,1fr)]">
        <!-- 我的签到 -->
        <aside class="ci-panel flex flex-col p-4 xl:order-3">
          <h2 class="flex items-center gap-2 text-sm font-semibold">
            <Icon name="badge" size="sm" class="tone-teal" />
            {{ t('checkin.mine.title') }}
          </h2>

          <div class="status-card mt-4 flex items-center gap-3 rounded-xl px-3 py-3">
            <div class="status-icon flex h-9 w-9 shrink-0 items-center justify-center rounded-full">
              <Icon :name="checkedToday ? 'check' : 'clock'" size="sm" />
            </div>
            <div class="min-w-0">
              <p class="text-[11px] opacity-60">{{ t('checkin.mine.todayStatus') }}</p>
              <p class="text-sm font-semibold">
                {{ t(checkedToday ? 'checkin.mine.checked' : 'checkin.mine.unchecked') }}
              </p>
            </div>
            <span class="ml-auto text-base font-bold tabular-nums tone-teal">{{ todayStatusText }}</span>
          </div>

          <div class="mt-3 grid grid-cols-2 gap-2">
            <div class="mini-stat rounded-xl px-3 py-2">
              <p class="text-[11px] opacity-60">{{ t('checkin.mine.current') }}</p>
              <p class="mt-0.5 text-lg font-bold tabular-nums">{{ streak }}<small class="ml-0.5 text-xs font-medium">{{ t('checkin.unit.day') }}</small></p>
            </div>
            <div class="mini-stat rounded-xl px-3 py-2">
              <p class="text-[11px] opacity-60">{{ t('checkin.stats.total') }}</p>
              <p class="mt-0.5 text-lg font-bold tabular-nums">{{ totalDays }}<small class="ml-0.5 text-xs font-medium">{{ t('checkin.unit.day') }}</small></p>
            </div>
          </div>

          <div class="mini-stat mt-2 flex items-center justify-between rounded-xl px-3 py-2">
            <span class="text-[11px] opacity-60">{{ t('checkin.mine.pointsBalance') }}</span>
            <span class="text-sm font-bold tabular-nums tone-teal">{{ pointsText(pointsBalance) }}</span>
          </div>

          <div class="mini-stat mt-2 flex items-center justify-between rounded-xl px-3 py-2">
            <span class="text-[11px] opacity-60">{{ t('checkin.stats.earned') }}</span>
            <span class="text-sm font-bold tabular-nums tone-teal">{{ pointsText(pointsEarned) }}</span>
          </div>

          <div class="mt-4">
            <div class="flex items-center justify-between">
              <p class="text-xs font-semibold">{{ t('checkin.mine.dayStrip') }}</p>
              <p class="text-[11px] opacity-60">
                {{ nextMilestone ? pointsText(nextMilestone.points) : t('checkin.progress.unlocked') }}
              </p>
            </div>
            <div class="mt-2 grid grid-cols-7 gap-1">
              <div
                v-for="day in 7"
                :key="day"
                class="day-chip rounded-lg py-1.5 text-center text-[10px] tabular-nums"
                :class="{ 'is-done': streak >= day }"
              >
                {{ day }}{{ t('checkin.unit.day') }}
              </div>
            </div>
          </div>

          <div class="mt-4">
            <p class="text-[11px] opacity-60">{{ t('checkin.mine.nextTitle') }}</p>
            <p class="mt-1 text-sm font-semibold tone-violet">
              {{ nextMilestone ? `${nextMilestone.day}${t('checkin.unit.day')} · ${pointsText(nextMilestone.points)}` : t('checkin.progress.done') }}
            </p>
          </div>

          <button
            type="button"
            class="checkin-button mt-5 w-full rounded-xl py-2.5 text-sm font-semibold"
            :disabled="checkedToday || loading"
            @click="handleCheckIn"
          >
            <Icon :name="checkedToday ? 'check' : 'gift'" size="sm" class="mr-1.5 inline-block align-[-2px]" />
            {{ t(loading ? 'checkin.mine.checking' : checkedToday ? 'checkin.mine.checkedButton' : 'checkin.mine.checkIn') }}
          </button>

          <p v-if="isLocalMode" class="mt-3 text-[10px] leading-relaxed opacity-50">{{ t('checkin.localOnlyHint') }}</p>

          <div class="redeem-card mt-4 rounded-xl p-3">
            <p class="flex items-center gap-1.5 text-xs font-semibold">
              <Icon name="gift" size="xs" class="tone-teal" />
              {{ t('checkin.redeem.title') }}
            </p>
            <p class="mt-1.5 text-[10px] leading-relaxed opacity-60">
              {{ t('checkin.redeem.rateHint', { points: minRedeemPoints, amount: money(minRedeemPoints / exchangePointsPerUnit), step: redeemStepPoints }) }}
            </p>
            <div class="mt-2 flex items-center gap-2">
              <input
                v-model.number="redeemPointsInput"
                type="number"
                :min="minRedeemPoints"
                :step="redeemStepPoints"
                :disabled="isLocalMode || redeeming"
                class="redeem-input min-w-0 flex-1 rounded-lg px-2 py-1.5 text-sm tabular-nums"
              />
              <button
                type="button"
                class="qq-action rounded-lg px-2 py-1.5 text-xs font-semibold"
                :disabled="isLocalMode || redeemMaxPoints < minRedeemPoints"
                @click="fillMaxRedeem"
              >
                {{ t('checkin.redeem.all') }}
              </button>
            </div>
            <p class="mt-1.5 text-[11px] opacity-70">{{ t('checkin.redeem.estimate', { amount: money(redeemAmount) }) }}</p>
            <p class="mt-1 text-[10px] opacity-60">{{ t('checkin.redeem.currentBalance', { balance: money(accountBalance) }) }}</p>
            <button
              type="button"
              class="redeem-button mt-2 w-full rounded-lg py-1.5 text-xs font-semibold"
              :disabled="!canRedeem"
              @click="handleRedeemPoints"
            >
              {{ redeeming ? t('checkin.redeem.redeeming') : t('checkin.redeem.action') }}
            </button>
            <p v-if="isLocalMode" class="mt-1.5 text-[10px] opacity-60">{{ t('checkin.redeem.localOnly') }}</p>
          </div>

          <div class="qq-bind-card mt-4 rounded-xl p-3">
            <div class="flex items-center justify-between gap-2">
              <p class="flex items-center gap-1.5 text-xs font-semibold">
                <Icon name="chatBubble" size="xs" class="tone-teal" />
                {{ t('checkin.qqBind.title') }}
              </p>
              <span class="text-[10px] opacity-60">
                {{ qqBinding?.bound ? t('checkin.qqBind.statusBound') : t('checkin.qqBind.statusUnbound') }}
              </span>
            </div>

            <template v-if="qqBinding?.bound">
              <p class="mt-2 text-[11px] leading-relaxed opacity-70">
                {{ t('checkin.qqBind.boundHint', { openid: qqBinding.openid_masked || '***' }) }}
              </p>
              <button
                type="button"
                class="qq-action mt-2 w-full rounded-lg py-1.5 text-xs font-semibold"
                :disabled="qqBusy"
                @click="handleQQUnbind"
              >
                {{ qqBusy ? t('checkin.qqBind.processing') : t('checkin.qqBind.unbind') }}
              </button>
            </template>

            <template v-else-if="qqBindCode">
              <p class="mt-2 text-[11px] opacity-70">{{ t('checkin.qqBind.codeHint') }}</p>
              <div class="mt-2 flex items-center gap-2">
                <code class="qq-code flex-1 rounded-lg py-1.5 text-center text-lg font-bold tracking-[0.3em]">{{ qqBindCode }}</code>
                <button
                  type="button"
                  class="qq-action rounded-lg px-2.5 py-1.5 text-xs font-semibold"
                  :aria-label="t('checkin.qqBind.copyAria')"
                  @click="copyQQBindCode"
                >
                  <Icon name="copy" size="xs" />
                </button>
              </div>
              <p class="mt-1.5 text-[11px] font-semibold opacity-80">{{ t('checkin.qqBind.codeSend', { code: qqBindCode }) }}</p>
              <p class="mt-1 text-[10px] opacity-60">{{ t('checkin.qqBind.expiresIn', { time: qqCountdownText }) }}</p>
              <button
                type="button"
                class="qq-action mt-2 w-full rounded-lg py-1.5 text-xs font-semibold"
                :disabled="qqBusy"
                @click="handleCreateQQCode"
              >
                {{ qqBusy ? t('checkin.qqBind.processing') : t('checkin.qqBind.regenerate') }}
              </button>
            </template>

            <template v-else>
              <p class="mt-2 text-[11px] leading-relaxed opacity-70">{{ t('checkin.qqBind.desc') }}</p>
              <button
                type="button"
                class="qq-action mt-2 w-full rounded-lg py-1.5 text-xs font-semibold"
                :disabled="qqBusy || qqLoading"
                @click="handleCreateQQCode"
              >
                {{ qqBusy ? t('checkin.qqBind.processing') : t('checkin.qqBind.generate') }}
              </button>
            </template>
          </div>
        </aside>

        <!-- 签到榜单 -->
        <section class="ci-panel flex flex-col p-4 xl:order-1">
          <div class="flex items-start justify-between gap-2">
            <div>
              <h2 class="flex items-center gap-2 text-sm font-semibold">
                <Icon name="trophy" size="sm" class="tone-violet" />
                {{ t('checkin.leaderboard.title') }}
              </h2>
              <p class="mt-1 text-[11px] opacity-55">{{ t('checkin.leaderboard.updateHint') }}</p>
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

          <!-- 前三名领奖台（单独置顶展示） -->
          <div v-if="leaderboard.length" class="podium mt-4 grid grid-cols-3 items-end gap-2">
            <template v-for="slot in podiumSlots" :key="slot.rank">
              <div
                v-if="slot.entry"
                class="podium-card relative rounded-2xl px-2 pb-3 pt-2.5 text-center"
                :class="[`podium-${slot.rank}`, { 'is-me': slot.entry.isMe }]"
                :aria-label="t('checkin.leaderboard.topThree', { rank: slot.rank })"
              >
                <span
                  class="podium-medal mx-auto flex items-center justify-center rounded-full font-bold"
                  :class="`rank-${slot.rank}`"
                >
                  {{ slot.rank }}
                </span>
                <p class="mt-1.5 min-w-0 truncate text-[11px] font-semibold" :title="slot.entry.name">
                  {{ slot.entry.name }}
                </p>
                <p class="mt-1 text-base font-bold tabular-nums tone-violet">{{ slot.entry.points }}</p>
                <p class="text-[10px] opacity-60">
                  {{ rankTab === 'total' ? t('checkin.leaderboard.totalPoints') : t('checkin.leaderboard.monthPoints') }}
                </p>
              </div>
              <div v-else class="podium-empty" aria-hidden="true"></div>
            </template>
          </div>

          <div
            v-if="restEntries.length"
            class="mt-4 grid grid-cols-[30px_minmax(0,1fr)_42px_42px_58px] gap-1 border-b pb-2 text-[10px] opacity-55 cell-divider"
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
              v-for="entry in restEntries"
              :key="entry.rank"
              class="rank-row grid grid-cols-[30px_minmax(0,1fr)_42px_42px_58px] items-center gap-1 py-2 text-xs"
              :class="{ 'is-me': entry.isMe }"
            >
              <span class="rank-badge rank-plain">{{ entry.rank }}</span>
              <span class="min-w-0 truncate" :title="entry.name">{{ entry.name }}</span>
              <span class="text-right tabular-nums">{{ entry.streak }}{{ t('checkin.unit.day') }}</span>
              <span class="text-right font-semibold tabular-nums">{{ entry.total }}{{ t('checkin.unit.day') }}</span>
              <span class="text-right font-semibold tabular-nums tone-violet">{{ entry.points }}</span>
            </div>
            <p v-if="!leaderboard.length" class="py-8 text-center text-xs opacity-50">
              {{ t('checkin.leaderboard.empty') }}
            </p>
          </div>

          <div v-if="!leaderboard.some((entry) => entry.isMe)" class="my-rank mt-2 grid grid-cols-[30px_minmax(0,1fr)_42px_42px_58px] items-center gap-1 rounded-xl px-2 py-2 text-xs">
            <span class="rank-badge rank-plain">{{ myRank }}</span>
            <span class="min-w-0 truncate font-semibold">{{ t('checkin.leaderboard.me') }}</span>
            <span class="text-right tabular-nums">{{ streak }}{{ t('checkin.unit.day') }}</span>
            <span class="text-right font-semibold tabular-nums">{{ totalDays }}{{ t('checkin.unit.day') }}</span>
            <span class="text-right font-semibold tabular-nums tone-violet">{{ rankTab === 'total' ? pointsEarned : monthPoints }}</span>
          </div>
        </section>

        <!-- 本月打卡日历 -->
        <section class="ci-panel p-4 xl:order-2">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="flex items-center gap-2">
              <button type="button" class="month-arrow" :aria-label="t('checkin.calendar.prevMonth')" @click="shiftMonth(-1)">
                ‹
              </button>
              <h2 class="min-w-[92px] text-center text-sm font-semibold tabular-nums">{{ monthLabel }}</h2>
              <button type="button" class="month-arrow" :aria-label="t('checkin.calendar.nextMonth')" @click="shiftMonth(1)">
                ›
              </button>
            </div>
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-semibold">{{ t('checkin.calendar.title') }}</h2>
              <button
                type="button"
                class="today-button refresh-button flex items-center gap-1 text-[11px]"
                :disabled="refreshing"
                :aria-label="t('checkin.calendar.refresh')"
                @click="handleRefresh"
              >
                <Icon name="refresh" size="xs" :class="{ 'is-spinning': refreshing }" />
                {{ t('checkin.calendar.refresh') }}
              </button>
              <button type="button" class="today-button text-[11px]" @click="goToday">
                {{ t('checkin.calendar.today') }}
              </button>
            </div>
          </div>

          <div class="mt-4 grid grid-cols-7 gap-1.5 sm:gap-2">
            <div v-for="i in 7" :key="i" class="pb-1 text-center text-[11px] font-medium opacity-55">
              {{ t(`checkin.calendar.weekday${i}`) }}
            </div>
            <div
              v-for="cell in calendarCells"
              :key="cell.key"
              class="cal-cell flex min-h-[50px] flex-col items-center justify-center text-xs sm:min-h-[62px] sm:text-sm"
              :class="{
                'is-checked': cell.checked,
                'is-today': cell.isToday,
                'is-outside': !cell.inMonth,
                'is-future': cell.isFuture
              }"
              :title="cell.checked
                ? (cell.points > 0 ? `${t('checkin.calendar.checked')} +${pointsText(cell.points)}` : t('checkin.calendar.checked'))
                : cell.isToday ? t('checkin.calendar.todayBadge') : t('checkin.calendar.missed')"
            >
              <Icon v-if="cell.checked" name="check" size="xs" class="mb-0.5" />
              <span class="tabular-nums">{{ cell.day }}</span>
              <span v-if="cell.checked && cell.points > 0" class="cal-points mt-0.5 text-[9px] font-semibold tabular-nums sm:text-[10px]">
                +{{ cell.points }}
              </span>
              <span v-else-if="cell.isToday && !cell.checked" class="mt-0.5 h-1 w-1 rounded-full today-dot" aria-hidden="true"></span>
            </div>
          </div>

          <div class="mt-4 flex flex-wrap items-center gap-4 text-[11px] opacity-65">
            <span class="flex items-center gap-1.5"><i class="legend-dot legend-checked"></i>{{ t('checkin.calendar.checked') }}</span>
            <span class="flex items-center gap-1.5"><i class="legend-dot legend-today"></i>{{ t('checkin.calendar.todayBadge') }}</span>
            <span class="flex items-center gap-1.5"><i class="legend-dot legend-pending"></i>{{ t('checkin.calendar.missed') }}</span>
            <span class="ml-auto opacity-55">{{ t('checkin.calendar.pointsHint') }}</span>
          </div>
        </section>


      </div>

      <!-- 奖励档位 -->
      <section class="ci-panel mt-4 p-4">
        <div class="flex flex-wrap items-center gap-2">
          <Icon name="gift" size="sm" class="tone-violet" />
          <h2 class="text-sm font-semibold">{{ t('checkin.rewards.title') }}</h2>
          <span class="text-[11px] opacity-55">{{ t('checkin.rewards.subtitle') }}</span>
        </div>
        <div class="mt-4 grid gap-3 md:grid-cols-3">
          <div class="reward-card reward-tier-1 rounded-2xl px-4 py-4">
            <div class="flex items-start justify-between gap-2">
              <div>
                <p class="text-[11px] font-medium opacity-70">{{ t('checkin.rewards.daily') }}</p>
                <p class="mt-1 text-2xl font-bold tabular-nums">{{ dailyRangeText }}</p>
              </div>
              <span class="reward-badge rounded-full px-2 py-0.5 text-[10px] font-semibold">
                {{ t('checkin.rewards.random') }}
              </span>
            </div>
            <div class="mt-3 flex items-center gap-1.5 text-[11px] opacity-70">
              <Icon name="calendar" size="xs" />
              {{ t('checkin.rewards.dailyCondition', { range: dailyRangeText }) }}
            </div>
          </div>
          <div
            v-for="(item, index) in milestones"
            :key="item.day"
            class="reward-card rounded-2xl px-4 py-4"
            :class="`reward-tier-${index + 2}`"
          >
            <div class="flex items-start justify-between gap-2">
              <div>
                <p class="text-[11px] font-medium opacity-70">{{ rewardLabel(item) }}</p>
                <p class="mt-1 text-2xl font-bold tabular-nums">{{ pointsText(item.points) }}</p>
              </div>
              <span class="reward-badge rounded-full px-2 py-0.5 text-[10px] font-semibold">
                {{ streak >= item.day ? t('checkin.rewards.unlocked') : t('checkin.rewards.pending') }}
              </span>
            </div>
            <div class="mt-3 flex items-center gap-1.5 text-[11px] opacity-70">
              <Icon name="calendar" size="xs" />
              {{ t('checkin.rewards.condition') }}：{{ item.day }}{{ t('checkin.unit.day') }}
            </div>
          </div>
        </div>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { createQQBotBindCode, getQQBotBinding, unbindQQBot, type QQBotBinding } from '@/api/checkin'
import { Icon } from '@/components/icons'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useCheckIn } from '@/composables/useCheckIn'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const { t, locale } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const {
  isLocalMode,
  loading,
  redeeming,
  refreshing,
  checkedToday,
  streak,
  milestones,
  totalDays,
  pointsBalance,
  pointsEarned,
  monthPoints,
  todayPoints,
  dailyPointsMin,
  dailyPointsMax,
  exchangePointsPerUnit,
  minRedeemPoints,
  redeemStepPoints,
  nextMilestone,
  daysToNext,
  progress,
  monthLabel,
  calendarCells,
  rankTab,
  leaderboard,
  myRank,
  checkIn,
  redeemPoints,
  refresh,
  goToday,
  shiftMonth
} = useCheckIn()

const money = (value: number) => `$${value.toFixed(2)}`
const pointsText = (value: number) => `${value} ${t('checkin.unit.points')}`

const dailyRangeText = computed(() =>
  dailyPointsMin.value === dailyPointsMax.value
    ? pointsText(dailyPointsMin.value)
    : `${dailyPointsMin.value}-${dailyPointsMax.value} ${t('checkin.unit.points')}`
)

const todayStatusText = computed(() => {
  if (!checkedToday.value) return dailyRangeText.value
  return todayPoints.value > 0 ? `+${pointsText(todayPoints.value)}` : pointsText(0)
})

// 领奖台按「第 2 名 · 第 1 名 · 第 3 名」排列，第 1 名居中置顶；不足三人时空位留白。
const podiumSlots = computed(() => [
  { rank: 2, entry: leaderboard.value.find((entry) => entry.rank === 2) ?? null },
  { rank: 1, entry: leaderboard.value.find((entry) => entry.rank === 1) ?? null },
  { rank: 3, entry: leaderboard.value.find((entry) => entry.rank === 3) ?? null }
])

const restEntries = computed(() => leaderboard.value.filter((entry) => entry.rank > 3))

const accountBalance = computed(() => Number(authStore.user?.balance ?? 0))

const redeemPointsInput = ref(100)
watch(
  [minRedeemPoints, redeemStepPoints],
  ([minPoints, stepPoints]) => {
    const step = stepPoints > 0 ? stepPoints : 1
    if (redeemPointsInput.value < minPoints || redeemPointsInput.value % step !== 0) {
      redeemPointsInput.value = minPoints
    }
  },
  { immediate: true }
)

const redeemAmount = computed(() => {
  const points = Number(redeemPointsInput.value) || 0
  return points > 0 && exchangePointsPerUnit.value > 0 ? points / exchangePointsPerUnit.value : 0
})

const redeemMaxPoints = computed(() => {
  const step = redeemStepPoints.value
  if (step <= 0) return 0
  return Math.floor(pointsBalance.value / step) * step
})

const canRedeem = computed(() => {
  const points = Number(redeemPointsInput.value) || 0
  return (
    !isLocalMode.value &&
    !redeeming.value &&
    points >= minRedeemPoints.value &&
    redeemStepPoints.value > 0 &&
    points % redeemStepPoints.value === 0 &&
    points <= pointsBalance.value
  )
})

function fillMaxRedeem(): void {
  redeemPointsInput.value = redeemMaxPoints.value || minRedeemPoints.value
}

async function handleRedeemPoints(): Promise<void> {
  if (!canRedeem.value) return
  const result = await redeemPoints(Number(redeemPointsInput.value))
  if (!result.ok || !result.result) {
    if (result.error === 'busy') return
    appStore.showError(
      result.error === 'local'
        ? t('checkin.redeem.localOnly')
        : (result.error || t('checkin.redeem.failed'))
    )
    return
  }
  appStore.showSuccess(
    t('checkin.redeem.success', {
      points: pointsText(result.result.points_deducted),
      amount: money(result.result.amount_added)
    })
  )
  redeemPointsInput.value = minRedeemPoints.value
  void authStore.refreshUser()
}

const rewardLabel = (item: { day: number; label_zh?: string; label_en?: string }) => {
  const custom = locale.value.startsWith('zh') ? item.label_zh : item.label_en
  if (custom) return custom
  if (item.day === 7) return t('checkin.rewards.day7')
  if (item.day === 30) return t('checkin.rewards.day30')
  return `${item.day}${t('checkin.unit.day')}`
}

async function handleRefresh(): Promise<void> {
  if (refreshing.value) return
  await refresh()
  await loadQQBinding()
  void authStore.refreshUser()
}

async function handleCheckIn(): Promise<void> {
  const result = await checkIn()
  if (!result.ok) {
    if (result.error === 'busy') return
    appStore.showError(result.error === 'already' ? t('checkin.mine.alreadyDone') : (result.error || t('checkin.mine.checkInFailed')))
    return
  }
  appStore.showSuccess(t('checkin.mine.success', { points: pointsText(result.points) }))
}

const qqBinding = ref<QQBotBinding | null>(null)
const qqBindCode = ref('')
const qqCodeExpiresAt = ref(0)
const qqNow = ref(Date.now())
const qqBusy = ref(false)
const qqLoading = ref(false)
let qqTimer: ReturnType<typeof setInterval> | null = null

const qqCountdownText = computed(() => {
  const total = Math.max(0, Math.floor((qqCodeExpiresAt.value - qqNow.value) / 1000))
  const minutes = Math.floor(total / 60)
  const seconds = total % 60
  return `${minutes}:${String(seconds).padStart(2, '0')}`
})

function stopQQTimer(): void {
  if (qqTimer) {
    clearInterval(qqTimer)
    qqTimer = null
  }
}

function startQQTimer(): void {
  stopQQTimer()
  qqNow.value = Date.now()
  qqTimer = setInterval(() => {
    qqNow.value = Date.now()
    if (qqCodeExpiresAt.value <= qqNow.value) {
      qqBindCode.value = ''
      stopQQTimer()
      appStore.showError(t('checkin.qqBind.codeExpired'))
    }
  }, 1000)
}

async function loadQQBinding(): Promise<void> {
  qqLoading.value = true
  try {
    qqBinding.value = await getQQBotBinding()
  } catch {
    // 读取失败不阻塞签到页其它功能，保持未绑定展示
  } finally {
    qqLoading.value = false
  }
}

async function handleCreateQQCode(): Promise<void> {
  if (qqBusy.value) return
  qqBusy.value = true
  try {
    const result = await createQQBotBindCode()
    qqBindCode.value = result.code
    qqCodeExpiresAt.value = new Date(result.expires_at).getTime()
    startQQTimer()
  } catch {
    appStore.showError(t('checkin.qqBind.codeFailed'))
  } finally {
    qqBusy.value = false
  }
}

async function copyQQBindCode(): Promise<void> {
  try {
    await navigator.clipboard.writeText(qqBindCode.value)
    appStore.showSuccess(t('checkin.qqBind.copied'))
  } catch {
    appStore.showError(t('checkin.qqBind.copyFailed'))
  }
}

async function handleQQUnbind(): Promise<void> {
  if (qqBusy.value) return
  qqBusy.value = true
  try {
    await unbindQQBot()
    qqBinding.value = { bound: false }
    qqBindCode.value = ''
    stopQQTimer()
    appStore.showSuccess(t('checkin.qqBind.unboundSuccess'))
  } catch {
    appStore.showError(t('checkin.qqBind.unbindFailed'))
  } finally {
    qqBusy.value = false
  }
}

onMounted(loadQQBinding)
onUnmounted(stopQQTimer)
</script>

<style scoped>
.checkin-page {
  --ci-panel: rgba(255, 255, 255, 0.86);
  --ci-panel-border: rgb(var(--color-primary-500) / 0.16);
  --ci-ink: #302c42;
  --ci-muted: #8c86a4;
  --ci-line: rgb(var(--color-primary-500) / 0.13);
  --ci-accent: rgb(var(--color-primary-600));
  --ci-accent-soft: rgb(var(--color-primary-100) / 0.82);
  --ci-accent-tint: rgb(var(--color-primary-500) / 0.12);
  --ci-accent-tint-soft: rgb(var(--color-primary-500) / 0.05);
  --ci-accent-tint-strong: rgb(var(--color-primary-500) / 0.2);
  --ci-accent-border: rgb(var(--color-primary-500) / 0.3);
  --ci-accent-ring: rgb(var(--color-primary-500) / 0.12);
  --ci-accent-shadow: rgb(var(--color-primary-500) / 0.85);
  padding: 18px;
  border-radius: 26px;
  color: var(--ci-ink);
  background:
    radial-gradient(circle at 8% 4%, rgb(var(--color-primary-300) / 0.24), transparent 34%),
    radial-gradient(circle at 92% 2%, rgb(var(--color-primary-400) / 0.18), transparent 32%),
    linear-gradient(128deg, #f7f3ff 0%, #fdf3f8 52%, #f4f7ff 100%);
  box-shadow: 0 22px 60px -42px rgba(92, 58, 158, 0.6);
}

:global(.dark) .checkin-page {
  --ci-panel: rgba(39, 35, 58, 0.86);
  --ci-panel-border: rgb(var(--color-primary-400) / 0.2);
  --ci-ink: #eeebf7;
  --ci-muted: #a8a2bd;
  --ci-line: rgb(var(--color-primary-400) / 0.16);
  --ci-accent: rgb(var(--color-primary-400));
  --ci-accent-soft: rgb(var(--color-primary-800) / 0.45);
  --ci-accent-tint: rgb(var(--color-primary-400) / 0.14);
  --ci-accent-tint-soft: rgb(var(--color-primary-400) / 0.06);
  --ci-accent-tint-strong: rgb(var(--color-primary-400) / 0.24);
  --ci-accent-border: rgb(var(--color-primary-400) / 0.38);
  --ci-accent-ring: rgb(var(--color-primary-400) / 0.16);
  --ci-accent-shadow: rgb(var(--color-primary-400) / 0.7);
  background:
    radial-gradient(circle at 8% 4%, rgb(var(--color-primary-500) / 0.22), transparent 34%),
    radial-gradient(circle at 92% 2%, rgb(var(--color-primary-400) / 0.16), transparent 32%),
    linear-gradient(128deg, #1b1730 0%, #241b2e 52%, #171c31 100%);
}

.ci-panel {
  background: var(--ci-panel);
  border: 1px solid var(--ci-panel-border);
  border-radius: 20px;
  backdrop-filter: blur(14px);
  box-shadow: 0 14px 34px -28px rgba(83, 52, 146, 0.55);
}

.ci-hero {
  border: 1px solid var(--ci-panel-border);
  border-radius: 22px;
  background: linear-gradient(108deg, var(--ci-accent-tint), var(--ci-accent-tint-soft) 58%, var(--ci-accent-tint-soft));
  backdrop-filter: blur(14px);
}

.hero-mark {
  color: #fff;
  background: linear-gradient(135deg, rgb(var(--color-primary-500)), rgb(var(--color-primary-600)));
  box-shadow: 0 12px 26px -12px var(--ci-accent-shadow);
}

.hero-stat,
.mini-stat {
  border: 1px solid var(--ci-panel-border);
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.6);
  padding: 8px 12px;
  min-width: 96px;
}

:global(.dark) .hero-stat,
:global(.dark) .mini-stat {
  background: rgba(255, 255, 255, 0.05);
}

.hero-stat-accent {
  border-color: var(--ci-accent-border);
  background: rgba(226, 247, 241, 0.72);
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

.hero-stat-value small {
  margin-left: 2px;
  font-size: 11px;
  font-weight: 500;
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
  background: radial-gradient(circle, var(--ci-accent-tint-strong), transparent 70%);
}

.hero-orb-b {
  width: 150px;
  height: 150px;
  right: -40px;
  bottom: -100px;
  background: radial-gradient(circle, var(--ci-accent-tint), transparent 70%);
}

.kicker-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: 9px;
  color: var(--ci-accent);
  background: var(--ci-accent-tint);
}

.progress-badge {
  color: var(--ci-accent);
  background: var(--ci-accent-tint);
}

.progress-wrap {
  position: relative;
  padding: 0 6px;
}

.progress-rail,
.progress-fill {
  position: absolute;
  top: 9px;
  left: 6px;
  right: 6px;
  height: 4px;
  border-radius: 999px;
}

.progress-rail {
  background: var(--ci-line);
}

.progress-fill {
  right: auto;
  background: linear-gradient(90deg, rgb(var(--color-primary-400)), rgb(var(--color-primary-600)));
  transition: width 0.65s cubic-bezier(0.22, 1, 0.36, 1);
}

.progress-nodes {
  position: relative;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
}

.progress-node {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.progress-dot {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 999px;
  border: 2px solid var(--ci-line);
  background: var(--ci-panel);
  color: transparent;
  transition: all 0.35s cubic-bezier(0.22, 1, 0.36, 1);
}

.progress-node.is-active .progress-dot {
  border-color: var(--ci-accent);
  background: var(--ci-accent);
  color: #fff;
  box-shadow: 0 0 0 4px var(--ci-accent-ring);
}

.tab-switch {
  border-radius: 999px;
  background: var(--ci-accent-tint);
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
  background: var(--ci-accent);
  box-shadow: 0 6px 14px -8px rgba(124, 77, 219, 0.9);
}

.cell-divider {
  border-color: var(--ci-line);
}

.rank-row {
  border-radius: 10px;
  transition: background 0.2s ease;
}

.rank-row:hover {
  background: var(--ci-accent-tint-soft);
}

.rank-row.is-me {
  color: var(--ci-accent);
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
  background: var(--ci-line);
}

.rank-1 { color: #fff; background: linear-gradient(135deg, #f5b73d, #ef8f35); }
.rank-2 { color: #fff; background: linear-gradient(135deg, #b8bed0, #8e98ae); }
.rank-3 { color: #fff; background: linear-gradient(135deg, #d9a37a, #bb7f57); }
.rank-plain { color: var(--ci-accent); background: var(--ci-accent-soft); }

.podium-card {
  border: 1px solid var(--ci-line);
  background: rgba(255, 255, 255, 0.55);
  transition: transform 0.24s cubic-bezier(0.22, 1, 0.36, 1), border-color 0.24s ease;
}

:global(.dark) .podium-card {
  background: rgba(255, 255, 255, 0.05);
}

.podium-card:hover {
  transform: translateY(-2px);
}

.podium-card.is-me {
  border-color: var(--ci-accent);
  box-shadow: 0 0 0 3px var(--ci-accent-ring);
}

.podium-1 {
  padding-top: 0.85rem;
  padding-bottom: 0.95rem;
  border-color: var(--ci-accent-border);
  background: linear-gradient(180deg, var(--ci-accent-soft), rgba(255, 255, 255, 0.22));
}

:global(.dark) .podium-1 {
  background: linear-gradient(180deg, var(--ci-accent-tint-strong), rgba(255, 255, 255, 0.04));
}

.podium-medal {
  width: 22px;
  height: 22px;
  font-size: 10px;
  box-shadow: 0 4px 10px rgba(0, 0, 0, 0.08);
}

.podium-1 .podium-medal {
  width: 28px;
  height: 28px;
  font-size: 12px;
}

.podium-empty {
  min-height: 1px;
}

.my-rank {
  border: 1px dashed var(--ci-accent-border);
  background: var(--ci-accent-soft);
}

.month-arrow {
  width: 24px;
  height: 24px;
  border-radius: 8px;
  font-size: 17px;
  line-height: 1;
  background: var(--ci-accent-tint);
  transition: background 0.2s ease;
}

.month-arrow:hover {
  background: var(--ci-accent-tint-strong);
}

.today-button {
  padding: 4px 9px;
  border-radius: 8px;
  border: 1px solid var(--ci-panel-border);
  background: rgba(255, 255, 255, 0.55);
}

:global(.dark) .today-button {
  background: rgba(255, 255, 255, 0.06);
}

.cal-cell {
  position: relative;
  border: 1px solid var(--ci-line);
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.5);
  color: var(--ci-ink);
  transition: transform 0.24s cubic-bezier(0.22, 1, 0.36, 1), background 0.24s ease, border-color 0.24s ease;
}

:global(.dark) .cal-cell {
  background: rgba(255, 255, 255, 0.04);
}

.cal-cell.is-checked {
  color: var(--ci-accent);
  background: var(--ci-accent-soft);
  border-color: var(--ci-accent-border);
}

.cal-cell.is-today {
  font-weight: 700;
  border: 2px solid var(--ci-accent);
  box-shadow: 0 0 0 4px var(--ci-accent-ring);
}

.cal-cell.is-outside {
  opacity: 0.35;
  border-style: dashed;
}

.cal-cell.is-future:not(.is-today) {
  opacity: 0.7;
}

.cal-points {
  color: var(--ci-accent);
  line-height: 1;
}

.cal-cell.is-outside .cal-points {
  opacity: 0.7;
}

.refresh-button .is-spinning {
  animation: ci-spin 0.9s linear infinite;
}

.refresh-button:disabled {
  opacity: 0.55;
  cursor: default;
}

@keyframes ci-spin {
  to {
    transform: rotate(360deg);
  }
}

.today-dot {
  background: var(--ci-accent);
}

.legend-dot {
  width: 8px;
  height: 8px;
  border-radius: 3px;
  display: inline-block;
}

.legend-checked { background: var(--ci-accent); }
.legend-today { border: 2px solid var(--ci-accent); background: transparent; }
.legend-pending { background: var(--ci-line); }

.status-card {
  border: 1px solid var(--ci-accent-border);
  background: linear-gradient(100deg, var(--ci-accent-soft), rgba(255, 255, 255, 0.14));
}

.status-icon {
  color: var(--ci-accent);
  background: rgba(255, 255, 255, 0.65);
}

:global(.dark) .status-icon {
  background: var(--ci-accent-tint-strong);
}

.mini-stat {
  min-width: 0;
}

.day-chip {
  border: 1px solid var(--ci-line);
  background: rgba(255, 255, 255, 0.45);
  transition: all 0.25s ease;
}

:global(.dark) .day-chip {
  background: rgba(255, 255, 255, 0.04);
}

.day-chip.is-done {
  color: var(--ci-accent);
  border-color: var(--ci-accent-border);
  background: var(--ci-accent-soft);
  font-weight: 700;
}

.checkin-button {
  color: #fff;
  background: linear-gradient(100deg, rgb(var(--color-primary-600)), rgb(var(--color-primary-500)));
  box-shadow: 0 10px 22px -12px var(--ci-accent-shadow);
  transition: transform 0.24s cubic-bezier(0.22, 1, 0.36, 1), filter 0.24s ease;
}

.checkin-button:hover:not(:disabled) {
  transform: translateY(-1px);
  filter: brightness(1.06);
}

.checkin-button:disabled {
  cursor: default;
  opacity: 0.55;
  box-shadow: none;
}

.redeem-card {
  border: 1px solid var(--ci-accent-border);
  background: linear-gradient(100deg, var(--ci-accent-soft), rgba(255, 255, 255, 0.14));
}

.redeem-input {
  color: var(--ci-ink);
  border: 1px solid var(--ci-line);
  background: rgba(255, 255, 255, 0.65);
}

:global(.dark) .redeem-input {
  background: rgba(255, 255, 255, 0.06);
}

.redeem-input:focus {
  outline: none;
  border-color: var(--ci-accent-border);
  box-shadow: 0 0 0 3px var(--ci-accent-ring);
}

.redeem-button {
  color: #fff;
  background: linear-gradient(100deg, rgb(var(--color-primary-600)), rgb(var(--color-primary-500)));
  box-shadow: 0 10px 22px -12px var(--ci-accent-shadow);
  transition: transform 0.24s cubic-bezier(0.22, 1, 0.36, 1), filter 0.24s ease;
}

.redeem-button:hover:not(:disabled) {
  transform: translateY(-1px);
  filter: brightness(1.06);
}

.redeem-button:disabled {
  cursor: default;
  opacity: 0.55;
  box-shadow: none;
}

.qq-bind-card {
  border: 1px dashed var(--ci-line);
  background: var(--ci-accent-tint-soft);
}

.qq-code {
  color: var(--ci-accent);
  border: 1px solid var(--ci-accent-border);
  background: rgba(255, 255, 255, 0.65);
}

:global(.dark) .qq-code {
  background: rgba(255, 255, 255, 0.06);
}

.qq-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--ci-accent);
  border: 1px solid var(--ci-accent-border);
  background: rgba(255, 255, 255, 0.55);
  transition: background 0.2s ease;
}

:global(.dark) .qq-action {
  background: rgba(255, 255, 255, 0.05);
}

.qq-action:hover:not(:disabled) {
  background: var(--ci-accent-tint);
}

.qq-action:disabled {
  cursor: default;
  opacity: 0.55;
}

.tone-violet { color: var(--ci-accent); }
.tone-teal { color: var(--ci-accent); }

.reward-card {
  border: 1px solid var(--ci-panel-border);
  position: relative;
  overflow: hidden;
}

.reward-card::after {
  content: '';
  position: absolute;
  width: 96px;
  height: 96px;
  right: -32px;
  top: -44px;
  border-radius: 999px;
  background: radial-gradient(circle, rgba(255, 255, 255, 0.5), transparent 70%);
  pointer-events: none;
}

.reward-tier-1 {
  background: linear-gradient(120deg, var(--ci-accent-tint), var(--ci-accent-tint-soft));
}

.reward-tier-2 {
  background: linear-gradient(120deg, var(--ci-accent-tint-strong), var(--ci-accent-tint-soft));
}

.reward-tier-3 {
  background: linear-gradient(120deg, var(--ci-accent-ring), var(--ci-accent-tint-soft));
}

.reward-badge {
  color: var(--ci-accent);
  background: rgba(255, 255, 255, 0.7);
}

:global(.dark) .reward-badge {
  background: rgba(255, 255, 255, 0.1);
}

@media (max-width: 640px) {
  .checkin-page {
    padding: 10px;
    border-radius: 18px;
  }

  .hero-stat {
    min-width: 0;
  }
}
</style>
