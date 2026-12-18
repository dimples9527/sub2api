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

      <!-- 进度：签到进度 + 月度满勤合并紧凑面板 -->
      <section class="ci-panel mt-4 px-5 py-3">
        <div class="compact-progress">
          <div class="cp-col">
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
            <div class="progress-wrap cp-track">
              <div class="progress-rail">
                <div class="progress-fill" :style="{ width: `${progress}%` }"></div>
              </div>
              <div class="progress-nodes cp-nodes">
                <div
                  v-for="item in milestones"
                  :key="item.day"
                  class="progress-node cp-node"
                  :class="{ 'is-active': streak >= item.day }"
                >
                  <span class="progress-dot">
                    <Icon v-if="streak >= item.day" name="check" size="xs" />
                  </span>
                  <span class="cp-node-label"><b>{{ item.day }}{{ t('checkin.unit.day') }}</b> · {{ pointsText(item.points) }}</span>
                </div>
              </div>
            </div>
          </div>

          <template v-if="fullMonth">
            <div class="cp-divider" aria-hidden="true"></div>
            <div class="cp-col cp-col-month">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <h2 class="text-sm font-semibold">📅 {{ t('checkin.engagement.fullMonthTitle') }}</h2>
                <span class="text-xs tabular-nums opacity-70">{{ fullMonth.days }} / {{ fullMonth.total_days }} {{ t('checkin.unit.day') }}</span>
              </div>
              <div class="full-track mt-2"><div class="full-fill" :style="{ width: `${Math.min(100, Math.round(fullMonth.days / fullMonth.total_days * 100))}%` }"></div></div>
              <div class="mt-2 flex items-center justify-between text-[11px]">
                <span>{{ t('checkin.engagement.fullMonthReward', { points: fullMonth.reward }) }}</span>
                <span :class="fullMonth.claimed ? 'tone-teal' : 'opacity-60'">
                  {{ fullMonth.claimed ? t('checkin.engagement.claimed') : t('checkin.engagement.remaining', { days: Math.max(0, fullMonth.total_days - fullMonth.days) }) }}
                </span>
              </div>
            </div>
          </template>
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

          <div class="redeem-card relative mt-4 rounded-xl p-3">
            <div class="flex items-center justify-between gap-2">
              <p class="flex items-center gap-1.5 text-xs font-semibold">
                <Icon name="gift" size="xs" class="tone-teal" />
                {{ t('checkin.redeem.title') }}
              </p>
              <button
                v-if="!isLocalMode"
                type="button"
                class="redeem-detail-link text-[11px] font-semibold"
                @click="openLedger"
              >
                {{ t('checkin.redeem.ledgerLink') }} ›
              </button>
            </div>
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
            <div class="mt-2 flex flex-wrap items-center gap-1.5">
              <span class="text-[10px] opacity-55">{{ t('checkin.redeem.quickLabel') }}</span>
              <button
                v-for="preset in redeemPresets"
                :key="preset"
                type="button"
                class="redeem-preset rounded-md px-2 py-1 text-[11px] font-semibold tabular-nums"
                :class="{ 'is-active': redeemPointsInput === preset }"
                :disabled="isLocalMode || redeeming"
                @click="redeemPointsInput = preset"
              >
                {{ preset }}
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

          <!-- 前三名领奖台（立体台阶，透明背景） -->
          <div v-if="leaderboard.length" class="podium-stage mt-4">
            <template v-for="slot in podiumSlots" :key="slot.rank">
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
              <span class="flex min-w-0 items-center gap-1" :title="entry.name">
                <span class="min-w-0 truncate">{{ entry.name }}</span>
                <span v-if="entry.isMe" class="me-badge">{{ t('checkin.leaderboard.me') }}</span>
              </span>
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

        <!-- 中间栏：日历 + 常驻幸运转盘 -->
        <div class="flex flex-col gap-4 xl:order-2">
        <!-- 本月打卡日历 -->
        <section class="ci-panel p-4">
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
            <button
              v-for="cell in calendarCells"
              :key="cell.key"
              type="button"
              class="cal-cell flex min-h-[50px] flex-col items-center justify-center text-xs sm:min-h-[62px] sm:text-sm"
              :class="{
                'is-checked': cell.checked,
                'is-today': cell.isToday,
                'is-outside': !cell.inMonth,
                'is-future': cell.isFuture,
                'is-makeupable': isMakeupable(cell.key)
              }"
              :disabled="!isMakeupable(cell.key)"
              :title="cell.checked
                ? (cell.points > 0 ? `${t('checkin.calendar.checked')} +${pointsText(cell.points)}` : t('checkin.calendar.checked'))
                : isMakeupable(cell.key) ? t('checkin.engagement.makeupHint')
                : cell.isToday ? t('checkin.calendar.todayBadge') : t('checkin.calendar.missed')"
              @click="isMakeupable(cell.key) && handleMakeup(cell.key)"
            >
              <Icon v-if="cell.checked" name="check" size="xs" class="mb-0.5" />
              <span class="tabular-nums">{{ cell.day }}</span>
              <span v-if="cell.checked && cell.points > 0" class="cal-points mt-0.5 text-[9px] font-semibold tabular-nums sm:text-[10px]">
                +{{ cell.points }}
              </span>
              <span v-else-if="isMakeupable(cell.key)" class="makeup-mark mt-0.5 text-[9px] font-semibold">
                {{ t('checkin.engagement.makeupShort') }}
              </span>
              <span v-else-if="cell.isToday && !cell.checked" class="mt-0.5 h-1 w-1 rounded-full today-dot" aria-hidden="true"></span>
            </button>
          </div>

          <div class="mt-4 flex flex-wrap items-center gap-4 text-[11px] opacity-65">
            <span class="flex items-center gap-1.5"><i class="legend-dot legend-checked"></i>{{ t('checkin.calendar.checked') }}</span>
            <span class="flex items-center gap-1.5"><i class="legend-dot legend-today"></i>{{ t('checkin.calendar.todayBadge') }}</span>
            <span class="flex items-center gap-1.5"><i class="legend-dot legend-pending"></i>{{ t('checkin.calendar.missed') }}</span>
            <span class="ml-auto opacity-55">{{ t('checkin.calendar.pointsHint') }}</span>
          </div>
        </section>

        <!-- 常驻幸运转盘：独立卡片，QQ 群签到用户也能在网页端抽奖 -->
        <section class="ci-panel p-4 lucky-card">
          <div class="lucky-card-head flex flex-wrap items-center justify-between gap-2">
            <h2 class="flex items-center gap-2 text-sm font-semibold">
              <span class="lucky-gift"><Icon name="gift" size="sm" /></span>
              {{ t('checkin.engagement.drawTitle') }}
            </h2>
            <span class="text-[11px] opacity-55">{{ t('checkin.engagement.drawEntryHint') }}</span>
          </div>
          <div class="lucky-stage mt-3">
            <button
              type="button"
              class="stage-wheel-wrap shrink-0"
              :class="{ 'is-ready': luckyCanDraw }"
              :disabled="!luckyCanDraw || drawBusy"
              :aria-label="t('checkin.engagement.drawTitle')"
              @click="handleLuckyDraw"
            >
              <span class="lucky-wheel">
                <span class="lucky-bulbs">
                  <i
                    v-for="(bulb, i) in wheelBulbs"
                    :key="i"
                    class="lucky-bulb"
                    :style="{ left: bulb.left, top: bulb.top, animationDelay: bulb.animationDelay }"
                  ></i>
                </span>
                <span class="lucky-rim">
                  <span class="lucky-face-wrap">
                    <span class="lucky-face" :style="{ backgroundColor: '#e6bd5e', backgroundImage: wheelGradient }">
                      <span
                        v-for="(opt, i) in wheelOptions"
                        :key="i"
                        class="lucky-label"
                        :style="wheelLabelStyle(i)"
                      >{{ wheelLabel(opt) }}</span>
                    </span>
                  </span>
                </span>
                <span class="lucky-pointer"></span>
                <span class="lucky-hub"><span class="lucky-hub-inner"><span>{{ t('checkin.engagement.drawHub') }}</span></span></span>
              </span>
            </button>
            <div class="lucky-info min-w-0 flex-1">
              <p class="lucky-status">{{ luckyStatusText }}</p>
              <div class="wheel-odds mt-2">
                <div
                  v-for="(opt, i) in wheelOptions"
                  :key="i"
                  class="wheel-odds-row"
                >
                  <i class="wheel-odds-dot" :style="{ background: wheelColors[i % wheelColors.length] }"></i>
                  <span class="wheel-odds-mult">{{ wheelOddsName(opt) }}</span>
                  <span class="wheel-odds-points">{{ opt.extra_points > 0 ? `+${opt.extra_points}` : t('checkin.engagement.drawNoBonus') }}</span>
                  <i class="wheel-odds-divider" aria-hidden="true"></i>
                  <span class="wheel-odds-prob">{{ opt.probability }}%</span>
                </div>
              </div>
              <button
                type="button"
                class="stage-draw-btn"
                :disabled="!luckyCanDraw || drawBusy"
                @click="handleLuckyDraw"
              >
                {{ luckyButtonText }}
              </button>
              <p class="lucky-note">{{ t('checkin.engagement.drawOddsHint') }}</p>
            </div>
          </div>
        </section>
        </div>


      </div>

      <!-- 奖励 + 成就徽章 + 年度热力图（合并面板） -->
      <section class="ci-panel mt-4 p-4">
        <div class="bottom-duo">
          <div class="bd-col">
            <div class="flex flex-wrap items-center gap-2">
              <Icon name="gift" size="sm" class="tone-violet" />
              <h2 class="text-sm font-semibold">{{ t('checkin.rewards.title') }}</h2>
              <span class="text-[11px] opacity-55">{{ t('checkin.rewards.subtitle') }}</span>
            </div>
            <div class="reward-grid mt-3">
              <div class="reward-card reward-tier-1 rounded-2xl px-3 py-3">
                <div class="flex items-center justify-between gap-2">
                  <p class="text-[11px] font-medium opacity-70">{{ t('checkin.rewards.daily') }}</p>
                  <span class="reward-badge rounded-full px-2 py-0.5 text-[10px] font-semibold">
                    {{ t('checkin.rewards.random') }}
                  </span>
                </div>
                <p class="mt-1 text-xl font-bold tabular-nums">{{ dailyRangeText }}</p>
                <div class="mt-2 flex items-center gap-1.5 text-[10px] opacity-70">
                  <Icon name="calendar" size="xs" />
                  {{ t('checkin.rewards.dailyCondition', { range: dailyRangeText }) }}
                </div>
              </div>
              <div
                v-for="(item, index) in milestones"
                :key="item.day"
                class="reward-card rounded-2xl px-3 py-3"
                :class="`reward-tier-${index + 2}`"
              >
                <div class="flex items-center justify-between gap-2">
                  <p class="text-[11px] font-medium opacity-70">{{ rewardLabel(item) }}</p>
                  <span class="reward-badge rounded-full px-2 py-0.5 text-[10px] font-semibold">
                    {{ streak >= item.day ? t('checkin.rewards.unlocked') : t('checkin.rewards.pending') }}
                  </span>
                </div>
                <p class="mt-1 text-xl font-bold tabular-nums">{{ pointsText(item.points) }}</p>
                <div class="mt-2 flex items-center gap-1.5 text-[10px] opacity-70">
                  <Icon name="calendar" size="xs" />
                  {{ t('checkin.rewards.condition') }}：{{ item.day }}{{ t('checkin.unit.day') }}
                </div>
              </div>
            </div>
          </div>

          <template v-if="achievements.length">
            <div class="bd-col bd-col-achieve">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <h2 class="flex items-center gap-2 text-sm font-semibold">
                  <Icon name="trophy" size="sm" class="tone-violet" />
                  {{ t('checkin.engagement.achievementsTitle') }}
                </h2>
                <button type="button" class="poster-entry text-[11px] font-semibold" @click="openPoster">
                  {{ t('checkin.poster.generate') }} ›
                </button>
              </div>

              <div class="badge-grid mt-3">
                <div
                  v-for="a in achievements"
                  :key="a.id"
                  class="achievement-badge"
                  :class="{ 'is-unlocked': a.unlocked }"
                  :title="locale.startsWith('zh') ? a.label_zh : a.label_en"
                >
                  <span class="achievement-icon">{{ a.icon }}</span>
                  <span class="achievement-name">{{ locale.startsWith('zh') ? a.label_zh : a.label_en }}</span>
                  <span class="achievement-prog tabular-nums">{{ Math.min(a.progress, a.days) }}/{{ a.days }}</span>
                </div>
              </div>

              <div class="mt-4">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <p class="text-[11px] font-semibold opacity-70">{{ t('checkin.engagement.heatmapTitle') }}</p>
                  <div class="flex items-center gap-1 text-[10px] opacity-55">
                    <span>{{ t('checkin.engagement.less') }}</span>
                    <i class="heatmap-cell heat-0"></i><i class="heatmap-cell heat-1"></i>
                    <i class="heatmap-cell heat-2"></i><i class="heatmap-cell heat-3"></i><i class="heatmap-cell heat-4"></i>
                    <span>{{ t('checkin.engagement.more') }}</span>
                  </div>
                </div>
                <div class="heatmap-grid mt-2">
                  <span
                    v-for="(level, key) in heatmapCells"
                    :key="key"
                    class="heatmap-cell"
                    :class="`heat-${level}`"
                    :title="`${key} · ${level > 0 ? t('checkin.engagement.signed') : t('checkin.engagement.unsigned')}`"
                  ></span>
                </div>
              </div>
            </div>
          </template>
        </div>
      </section>
    </div>

    <!-- 积分流水明细弹窗（Teleport 到 body，独立声明 --ci-* 变量避免主题失效） -->
    <Teleport to="body">
      <div v-if="ledgerOpen" class="ledger-overlay" @click.self="closeLedger">
        <div class="ledger-popup" role="dialog" aria-modal="true" :aria-label="t('checkin.ledger.title')">
          <div class="ledger-popup-head">
            <div>
              <h3>{{ t('checkin.ledger.title') }}</h3>
              <p>{{ t('checkin.ledger.subtitle') }}</p>
            </div>
            <button type="button" class="ledger-close" :aria-label="t('checkin.ledger.close')" @click="closeLedger">✕</button>
          </div>

          <div class="ledger-summary">
            <div class="ledger-sum-box is-balance">
              <span>{{ t('checkin.ledger.balance') }}</span>
              <strong class="tabular-nums">{{ ledgerSummary.points_balance.toLocaleString() }}</strong>
            </div>
            <div class="ledger-sum-box is-earned">
              <span>{{ t('checkin.ledger.earned') }}</span>
              <strong class="tabular-nums">{{ ledgerSummary.points_earned.toLocaleString() }}</strong>
            </div>
            <div class="ledger-sum-box is-redeemed">
              <span>{{ t('checkin.ledger.redeemed') }}</span>
              <strong class="tabular-nums">{{ ledgerSummary.points_redeemed.toLocaleString() }}</strong>
            </div>
          </div>

          <div class="ledger-filters">
            <button
              v-for="tab in ledgerFilterTabs"
              :key="tab.value"
              type="button"
              :class="{ 'is-active': ledgerFilter === tab.value }"
              @click="ledgerFilter = tab.value"
            >
              {{ t(tab.labelKey) }}
            </button>
          </div>

          <div class="ledger-list">
            <template v-if="groupedLedgerItems.length">
              <div v-for="group in groupedLedgerItems" :key="group.day" class="ledger-group">
                <p class="ledger-group-day">{{ group.dayLabel }}</p>
                <div
                  v-for="entry in group.items"
                  :key="entry.id"
                  class="ledger-item"
                >
                  <span class="ledger-item-icon" :class="ledgerEntryIsOut(entry) ? 'is-out' : 'is-in'">
                    {{ ledgerEntryIcon(entry) }}
                  </span>
                  <span class="ledger-item-main">
                    <span class="ledger-item-title">{{ ledgerEntryTitle(entry) }}</span>
                    <span class="ledger-item-meta">{{ ledgerEntryMeta(entry) }}</span>
                  </span>
                  <span class="ledger-item-right">
                    <span class="ledger-item-delta tabular-nums" :class="entry.delta < 0 ? 'is-out' : 'is-in'">
                      {{ entry.delta > 0 ? '+' : '' }}{{ entry.delta.toLocaleString() }}
                    </span>
                    <span class="ledger-item-balance tabular-nums">{{ t('checkin.ledger.balanceAfter') }} {{ entry.balance_after.toLocaleString() }}</span>
                  </span>
                </div>
              </div>
            </template>
            <p v-else class="ledger-empty">{{ t('checkin.ledger.empty') }}</p>
            <p v-if="ledgerLoading" class="ledger-loading">{{ t('checkin.ledger.loading') }}</p>
          </div>

          <div class="ledger-foot">
            <span class="tabular-nums">{{ t('checkin.ledger.pageInfo', { page: ledgerPage, total: ledgerTotalPages, count: ledgerTotal }) }}</span>
            <span class="ledger-foot-actions">
              <button type="button" :disabled="ledgerPage <= 1 || ledgerLoading" @click="changeLedgerPage(-1)">{{ t('checkin.ledger.prev') }}</button>
              <button type="button" :disabled="ledgerPage >= ledgerTotalPages || ledgerLoading" @click="changeLedgerPage(1)">{{ t('checkin.ledger.next') }}</button>
            </span>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 幸运转盘弹窗 -->
    <Teleport to="body">
      <div v-if="drawOpen" class="draw-overlay" @click.self="closeDraw">
        <div class="draw-popup" role="dialog" aria-modal="true" :aria-label="t('checkin.engagement.drawTitle')">
          <div class="draw-head">
            <h3>{{ t('checkin.engagement.drawTitle') }}</h3>
            <button type="button" class="draw-close" @click="closeDraw">✕</button>
          </div>
          <p class="draw-sub">{{ t('checkin.engagement.drawSub') }}</p>
          <div class="wheel-wrap">
            <div class="lucky-wheel">
              <div class="lucky-bulbs">
                <i
                  v-for="(bulb, i) in wheelBulbs"
                  :key="i"
                  class="lucky-bulb"
                  :style="{ left: bulb.left, top: bulb.top, animationDelay: bulb.animationDelay }"
                ></i>
              </div>
              <div class="lucky-rim">
                <div
                  class="lucky-face-wrap"
                  :class="{ 'is-spinning': wheelReady }"
                  :style="{ transform: `rotate(${wheelAngle}deg)` }"
                >
                  <div class="lucky-face" :style="{ backgroundColor: '#e6bd5e', backgroundImage: wheelGradient }">
                    <span
                      v-for="(opt, i) in wheelOptions"
                      :key="i"
                      class="lucky-label"
                      :style="wheelLabelStyle(i)"
                    >{{ wheelLabel(opt) }}</span>
                  </div>
                </div>
              </div>
              <div class="lucky-pointer"></div>
              <div class="lucky-hub"><div class="lucky-hub-inner"><span>{{ t('checkin.engagement.drawHub') }}</span></div></div>
            </div>
          </div>
          <div v-if="drawResult && !drawSpinning" class="draw-result">
            {{ drawResult.reward_type === 'fixed'
              ? t('checkin.engagement.drawResultFixed', { points: drawResult.fixed_points })
              : t('checkin.engagement.drawResult', { label: locale.startsWith('zh') ? drawResult.label_zh : drawResult.label_en, extra: drawResult.extra_points }) }}
          </div>
          <button type="button" class="draw-action" :disabled="drawSpinning" @click="closeDraw">
            {{ drawSpinning ? t('checkin.engagement.drawing') : t('checkin.engagement.drawDone') }}
          </button>
        </div>
      </div>
      <canvas ref="fireworksCanvas" class="fireworks-canvas" aria-hidden="true"></canvas>
    </Teleport>

    <!-- 签到海报弹窗 -->
    <Teleport to="body">
      <div v-if="posterOpen" class="poster-overlay" @click.self="posterOpen = false">
        <div class="poster-popup" role="dialog" aria-modal="true" :aria-label="t('checkin.poster.title')">
          <div class="draw-head">
            <h3>{{ t('checkin.poster.title') }}</h3>
            <button type="button" class="draw-close" @click="posterOpen = false">✕</button>
          </div>
          <img v-if="posterDataUrl" :src="posterDataUrl" class="poster-image" :alt="t('checkin.poster.title')" />
          <div v-else class="poster-loading">{{ t('checkin.poster.generating') }}</div>
          <button type="button" class="draw-action" :disabled="!posterDataUrl || posterBusy" @click="downloadPoster">
            {{ t('checkin.poster.download') }}
          </button>
        </div>
      </div>
    </Teleport>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  createQQBotBindCode,
  getQQBotBinding,
  unbindQQBot,
  type CheckInLedgerEntry,
  type LuckyDrawResult,
  type QQBotBinding
} from '@/api/checkin'
import QRCode from 'qrcode'
import { Icon } from '@/components/icons'
import AppLayout from '@/components/layout/AppLayout.vue'
import { LEDGER_PAGE_SIZE, LEADERBOARD_LIMIT, useCheckIn } from '@/composables/useCheckIn'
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
  todayKey,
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
  ledgerOpen,
  ledgerLoading,
  ledgerItems,
  ledgerTotal,
  ledgerPage,
  ledgerSummary,
  openLedger,
  closeLedger,
  loadLedger,
  makeupBusy,
  drawBusy,
  achievements,
  heatmap,
  fullMonth,
  luckyDrawStatus,
  doMakeup,
  doLuckyDraw,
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

// 常驻转盘区域：状态来自 engagement.lucky_draw，点击仍沿用全屏转盘动画。
const luckyCanDraw = computed(() => luckyDrawStatus.value?.can_draw ?? false)
const luckyStatusText = computed(() => {
  const status = luckyDrawStatus.value
  if (isLocalMode.value || !status || !status.enabled) return t('checkin.engagement.drawDisabled')
  if (!status.checked_today) return t('checkin.engagement.drawNeedCheckIn')
  if (status.drawn_today) {
    const reward = status.reward_type === 'fixed'
      ? `${status.fixed_points}`
      : `${status.multiplier}x`
    return t('checkin.engagement.drawDoneStatus', {
      multiplier: reward,
      extra: status.extra_points
    })
  }
  return t('checkin.engagement.drawReady')
})
const luckyButtonText = computed(() => {
  const status = luckyDrawStatus.value
  if (status?.drawn_today) return t('checkin.engagement.drawDrawnButton')
  if (isLocalMode.value || !status || !status.enabled) return t('checkin.engagement.drawDisabledButton')
  if (!status.checked_today) return t('checkin.engagement.drawNeedCheckInButton')
  return t('checkin.engagement.drawNow')
})

// 领奖台按「第 2 名 · 第 1 名 · 第 3 名」排列，第 1 名居中置顶；不足三人时空位留白。
const podiumSlots = computed(() => [
  { rank: 2, entry: leaderboard.value.find((entry) => entry.rank === 2) ?? null },
  { rank: 1, entry: leaderboard.value.find((entry) => entry.rank === 1) ?? null },
  { rank: 3, entry: leaderboard.value.find((entry) => entry.rank === 3) ?? null }
])

const restEntries = computed(() => leaderboard.value.filter((entry) => entry.rank > 3))

const accountBalance = computed(() => Number(authStore.user?.balance ?? 0))

// 兑换快捷档位（与兑换比例、最低起兑与步长对齐，仅保留 <= 当前积分的档位置灰由按钮 disabled 控制）
const redeemPresets = computed(() => {
  const unit = exchangePointsPerUnit.value > 0 ? exchangePointsPerUnit.value : 1000
  const min = minRedeemPoints.value > 0 ? minRedeemPoints.value : 100
  const step = redeemStepPoints.value > 0 ? redeemStepPoints.value : 100
  const align = (value: number) => Math.max(min, Math.round(value / step) * step)
  // 100 / 1 单位 / 5 单位 / 10 单位，按步长对齐后去重
  return [...new Set([align(100), align(unit), align(unit * 5), align(unit * 10)])]
})

// 榜单提示：后端固定返回 Top N
const leaderboardLimit = LEADERBOARD_LIMIT

// 积分流水：前端按变动方向过滤当前页（获得含签到/转盘/满勤，消耗含补签/兑换）
const ledgerFilterTabs = [
  { value: 'all', labelKey: 'checkin.ledger.filterAll' },
  { value: 'earned', labelKey: 'checkin.ledger.filterEarned' },
  { value: 'spent', labelKey: 'checkin.ledger.filterRedeemed' }
] as const
type LedgerFilter = (typeof ledgerFilterTabs)[number]['value']
const ledgerFilter = ref<LedgerFilter>('all')

const filteredLedgerItems = computed<CheckInLedgerEntry[]>(() => {
  if (ledgerFilter.value === 'all') return ledgerItems.value
  if (ledgerFilter.value === 'earned') return ledgerItems.value.filter((entry) => entry.delta > 0)
  return ledgerItems.value.filter((entry) => entry.delta < 0)
})

const groupedLedgerItems = computed(() => {
  const groups: Array<{ day: string; dayLabel: string; items: CheckInLedgerEntry[] }> = []
  for (const entry of filteredLedgerItems.value) {
    const day = (entry.created_at || '').slice(0, 10)
    const last = groups[groups.length - 1]
    if (last && last.day === day) {
      last.items.push(entry)
    } else {
      groups.push({
        day,
        dayLabel: ledgerDayLabel(day),
        items: [entry]
      })
    }
  }
  return groups
})

const ledgerTotalPages = computed(() => Math.max(1, Math.ceil(ledgerTotal.value / LEDGER_PAGE_SIZE)))

function ledgerDayLabel(day: string): string {
  if (!day) return ''
  const today = new Date()
  const todayKey = `${today.getFullYear()}-${String(today.getMonth() + 1).padStart(2, '0')}-${String(today.getDate()).padStart(2, '0')}`
  if (day === todayKey) return t('checkin.ledger.today')
  const yesterday = new Date(today.getFullYear(), today.getMonth(), today.getDate() - 1)
  const yKey = `${yesterday.getFullYear()}-${String(yesterday.getMonth() + 1).padStart(2, '0')}-${String(yesterday.getDate()).padStart(2, '0')}`
  if (day === yKey) return t('checkin.ledger.yesterday')
  return day
}

// 消耗型流水：补签与兑换；其余（签到/转盘/满勤）为获得
function ledgerEntryIsOut(entry: CheckInLedgerEntry): boolean {
  return entry.kind === 'redeem' || entry.kind === 'makeup' || entry.delta < 0
}

function ledgerEntryIcon(entry: CheckInLedgerEntry): string {
  switch (entry.kind) {
    case 'lucky':
      return '🎡'
    case 'full_month':
      return '🏆'
    case 'makeup':
      return '🔧'
    case 'redeem':
      return '💵'
    default:
      return '📅'
  }
}

function ledgerEntryTitle(entry: CheckInLedgerEntry): string {
  switch (entry.kind) {
    case 'lucky':
      return t('checkin.ledger.luckyTitle')
    case 'full_month':
      return t('checkin.ledger.fullMonthTitle')
    case 'makeup':
      return t('checkin.ledger.makeupTitle')
    case 'redeem':
      return t('checkin.ledger.redeemTitle')
    default:
      return t('checkin.ledger.checkinTitle')
  }
}

function ledgerEntryMeta(entry: CheckInLedgerEntry): string {
  const time = (entry.created_at || '').slice(11, 16)
  if (entry.kind === 'redeem') {
    const arrived = t('checkin.ledger.amountArrived', { amount: money(entry.amount) })
    // 到账后余额 > 0 才说明该笔流水记录了余额快照；历史数据保持只显示到账金额。
    if (entry.balance_after_amount > 0) {
      const change = t('checkin.ledger.balanceChange', {
        before: money(entry.balance_before_amount),
        after: money(entry.balance_after_amount)
      })
      return `${time} · ${arrived} · ${change}`
    }
    return `${time} · ${arrived}`
  }
  if (entry.kind === 'lucky') return `${time} · ${t('checkin.ledger.luckyReward')}`
  if (entry.kind === 'full_month') return `${time} · ${t('checkin.ledger.fullMonthReward')}`
  if (entry.kind === 'makeup') return `${time} · ${t('checkin.ledger.makeupCost')}`
  return `${time} · ${t('checkin.ledger.randomReward')}`
}

function changeLedgerPage(delta: number): void {
  const next = ledgerPage.value + delta
  if (next < 1 || next > ledgerTotalPages.value || ledgerLoading.value) return
  void loadLedger(next)
}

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

// 积分明细弹窗打开时锁定页面滚动，避免滚轮穿透到弹窗底层页面。
// null 表示未锁定；记录打开前的原值，关闭时原样恢复。
let ledgerBodyOverflow: string | null = null
watch(ledgerOpen, (open) => {
  if (open && ledgerBodyOverflow === null) {
    ledgerBodyOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
  } else if (!open && ledgerBodyOverflow !== null) {
    document.body.style.overflow = ledgerBodyOverflow
    ledgerBodyOverflow = null
  }
})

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
  // 签到成功后弹出幸运转盘
  setTimeout(() => void handleLuckyDraw(), 400)
}

// ===== 幸运转盘 =====
const drawOpen = ref(false)
const drawResult = ref<LuckyDrawResult | null>(null)
const drawSpinning = ref(false)
// 转盘旋转角度（度）：抽奖时转盘从当前位置顺时针转若干圈后停在结果扇区正对指针。
const wheelAngle = ref(0)
// 是否启用转盘过渡：弹窗刚创建时禁用，避免首次渲染无过渡；结果就绪后启用以触发旋转。
const wheelReady = ref(false)

// 用抽奖结果匹配到转盘档位下标（倍数档按倍数、固定档按积分数）。
function findWheelIndex(result: LuckyDrawResult): number {
  const opts = wheelOptions.value
  const idx = result.reward_type === 'fixed'
    ? opts.findIndex((o) => o.reward_type === 'fixed' && o.fixed_points === result.fixed_points)
    : opts.findIndex((o) => o.reward_type !== 'fixed' && o.multiplier === result.multiplier)
  return idx >= 0 ? idx : 0
}
// 转盘档位来自后端配置：奖励类型 / 概率 / 预估积分；未加载时用混合 8 档兜底。
const DEFAULT_WHEEL_OPTIONS = [
  { reward_type: 'multiplier' as const, multiplier: 1, fixed_points: 0, probability: 32, extra_points: 0 },
  { reward_type: 'multiplier' as const, multiplier: 1.5, fixed_points: 0, probability: 23, extra_points: 0 },
  { reward_type: 'multiplier' as const, multiplier: 2, fixed_points: 0, probability: 4, extra_points: 0 },
  { reward_type: 'multiplier' as const, multiplier: 3, fixed_points: 0, probability: 1, extra_points: 0 },
  { reward_type: 'fixed' as const, multiplier: 0, fixed_points: 10, probability: 20, extra_points: 10 },
  { reward_type: 'fixed' as const, multiplier: 0, fixed_points: 20, probability: 12, extra_points: 20 },
  { reward_type: 'fixed' as const, multiplier: 0, fixed_points: 30, probability: 6, extra_points: 30 },
  { reward_type: 'fixed' as const, multiplier: 0, fixed_points: 40, probability: 2, extra_points: 40 }
]
const wheelOptions = computed(() => luckyDrawStatus.value?.options ?? DEFAULT_WHEEL_OPTIONS)
// 明细圆点用的高饱和强调色；扇区用浅粉/米白交替，配金色分隔线。
const wheelColors = ['#ef2b2d', '#ff8a00', '#f1483f', '#f5a623', '#35c26a', '#2f8cff', '#a34bf5', '#ff5fb2']
const wheelSectorColors = ['#fce6dc', '#fffaf6']
const wheelStep = computed(() => 360 / Math.max(1, wheelOptions.value.length))
// 扇区：从 -半步长起，让首个扇区中心正对 12 点；透明缝露出底色 Gold，形成金色分隔线。
const wheelGradient = computed(() => {
  const step = wheelStep.value
  const gap = 0.45
  return `conic-gradient(from ${-step / 2}deg, ${wheelOptions.value
    .map((_, i) => {
      const a = i * step
      const b = a + step
      return `${wheelSectorColors[i % wheelSectorColors.length]} ${a + gap}deg ${b - gap}deg, transparent ${b - gap}deg ${b + gap}deg`
    })
    .join(', ')})`
})
// 外圈灯泡：24 颗均匀嵌在金边上，依次闪烁形成跑马灯。
const wheelBulbs = Array.from({ length: 24 }, (_, i) => {
  const angle = ((i * 360) / 24) * (Math.PI / 180)
  return {
    left: `${50 + 46 * Math.sin(angle)}%`,
    top: `${50 - 46 * Math.cos(angle)}%`,
    animationDelay: `${(i % 6) * 0.25}s`
  }
})
function wheelLabelStyle(index: number) {
  const step = wheelStep.value
  const angle = ((index * step) * Math.PI) / 180
  const radius = 37
  return {
    left: `${50 + radius * Math.sin(angle)}%`,
    top: `${50 - radius * Math.cos(angle)}%`
  }
}
// 扇区标签只显示档位（概率在右侧明细展示）：倍数档「1.5x」，固定档「10」。
function wheelLabel(opt: { reward_type?: string; multiplier: number; fixed_points?: number }): string {
  return wheelOddsName(opt)
}

// 明细行档位名：倍数档「1.5x」，固定档直接显示积分数值。
function wheelOddsName(opt: { reward_type?: string; multiplier: number; fixed_points?: number }): string {
  if (opt.reward_type === 'fixed') {
    return `${opt.fixed_points ?? 0}`
  }
  return `${opt.multiplier}x`
}

async function handleLuckyDraw(): Promise<void> {
  if (drawBusy.value || !luckyCanDraw.value) return
  drawResult.value = null
  drawSpinning.value = true
  wheelReady.value = false
  drawOpen.value = true
  await nextTick()

  const result = await doLuckyDraw()
  if (!result.ok) {
    drawSpinning.value = false
    drawOpen.value = false
    if (result.error === 'busy') return
    appStore.showError(result.error || t('checkin.engagement.drawFailed'))
    return
  }
  const won = result.result ?? null
  if (won?.already_draw) {
    drawSpinning.value = false
    drawOpen.value = false
    return
  }
  drawResult.value = won

  // 转盘转 5 整圈后让结果扇区中心正对顶部指针（扇区 i 的中心角为 i * step，0° 在正上方）。
  // 逆时针补偿扇区角度，同时在现有角度基础上叠加整圈，保证每次都顺时针向前转。
  if (won) {
    const count = Math.max(1, wheelOptions.value.length)
    const step = 360 / count
    const center = findWheelIndex(won) * step
    const fullTurns = Math.floor(wheelAngle.value / 360) + 1 + 5
    wheelReady.value = true
    wheelAngle.value = fullTurns * 360 - center
  }
  // 等转盘 transition 转完再显示结果并放烟花（与 CSS 动画时长一致）。
  if (drawSpinTimer) window.clearTimeout(drawSpinTimer)
  drawSpinTimer = window.setTimeout(() => {
    drawSpinTimer = 0
    drawSpinning.value = false
    if (drawOpen.value && drawResult.value) startFireworks()
  }, 2600)
}

let drawSpinTimer = 0

function closeDraw(): void {
  if (drawSpinTimer) {
    window.clearTimeout(drawSpinTimer)
    drawSpinTimer = 0
  }
  drawSpinning.value = false
  drawOpen.value = false
  stopFireworks()
}

// ===== 抽奖烟花 =====
const fireworksCanvas = ref<HTMLCanvasElement | null>(null)
let fireworksRaf = 0

function stopFireworks(): void {
  if (fireworksRaf) {
    cancelAnimationFrame(fireworksRaf)
    fireworksRaf = 0
  }
  const canvas = fireworksCanvas.value
  const ctx = canvas?.getContext('2d')
  if (canvas && ctx) ctx.clearRect(0, 0, canvas.width, canvas.height)
}

function startFireworks(): void {
  const canvas = fireworksCanvas.value
  if (!canvas || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  stopFireworks()

  const dpr = Math.min(window.devicePixelRatio || 1, 2)
  const width = window.innerWidth
  const height = window.innerHeight
  canvas.width = width * dpr
  canvas.height = height * dpr
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)

  const colors = ['#ffd35c', '#ff6b4a', '#ff8fb8', '#a97bff', '#5ad1ff', '#7cf29b', '#fff3b0']
  type Particle = { x: number; y: number; vx: number; vy: number; life: number; maxLife: number; size: number; color: string }
  const bursts = [
    { x: width * 0.5, y: height * 0.34, delay: 0, count: 80 },
    { x: width * 0.32, y: height * 0.28, delay: 260, count: 56 },
    { x: width * 0.68, y: height * 0.3, delay: 460, count: 56 },
    { x: width * 0.42, y: height * 0.52, delay: 700, count: 46 },
    { x: width * 0.6, y: height * 0.5, delay: 900, count: 46 }
  ]
  const particles: Particle[] = []
  const fired = new Set<number>()
  const start = performance.now()
  const spawn = (x: number, y: number, count: number) => {
    for (let i = 0; i < count; i++) {
      const angle = Math.random() * Math.PI * 2
      const speed = 1.6 + Math.random() * 4.2
      const life = 800 + Math.random() * 800
      particles.push({
        x,
        y,
        vx: Math.cos(angle) * speed,
        vy: Math.sin(angle) * speed,
        life,
        maxLife: life,
        size: 1.4 + Math.random() * 1.8,
        color: colors[Math.floor(Math.random() * colors.length)]
      })
    }
  }
  const step = (now: number) => {
    const elapsed = now - start
    bursts.forEach((b, idx) => {
      if (!fired.has(idx) && elapsed >= b.delay) {
        fired.add(idx)
        spawn(b.x, b.y, b.count)
      }
    })
    ctx.clearRect(0, 0, width, height)
    ctx.globalCompositeOperation = 'lighter'
    for (let i = particles.length - 1; i >= 0; i--) {
      const p = particles[i]
      p.life -= 16
      if (p.life <= 0) {
        particles.splice(i, 1)
        continue
      }
      p.vy += 0.035
      p.vx *= 0.992
      p.vy *= 0.992
      p.x += p.vx
      p.y += p.vy
      ctx.globalAlpha = Math.max(0, p.life / p.maxLife)
      ctx.fillStyle = p.color
      ctx.beginPath()
      ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2)
      ctx.fill()
    }
    ctx.globalAlpha = 1
    ctx.globalCompositeOperation = 'source-over'
    if (elapsed < 2600 || particles.length) {
      fireworksRaf = requestAnimationFrame(step)
    } else {
      ctx.clearRect(0, 0, width, height)
      fireworksRaf = 0
    }
  }
  fireworksRaf = requestAnimationFrame(step)
}

// ===== 补签 =====
async function handleMakeup(date: string): Promise<void> {
  if (makeupBusy.value) return
  const result = await doMakeup(date)
  if (!result.ok) {
    appStore.showError(result.error || t('checkin.engagement.makeupFailed'))
    return
  }
  appStore.showSuccess(t('checkin.engagement.makeupSuccess', { cost: result.result?.points_cost ?? 0 }))
}

// 可补签的日期：最近 3 天（档位日由后端拦截）
const makeupDateKeys = computed(() => {
  const keys: string[] = []
  const base = new Date(`${todayKey.value}T00:00:00`)
  for (let i = 1; i <= 3; i++) {
    const d = new Date(base.getFullYear(), base.getMonth(), base.getDate() - i)
    keys.push(`${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`)
  }
  return keys
})
function isMakeupable(key: string): boolean {
  return makeupDateKeys.value.includes(key) && !isLocalMode.value
}

// 年度热力图：从当年 1 月 1 日到今天，每天一个格子
const heatmapCells = computed<Record<string, number>>(() => {
  const now = new Date()
  const year = now.getFullYear()
  const result: Record<string, number> = {}
  const cursor = new Date(year, 0, 1)
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  while (cursor <= today) {
    const key = `${cursor.getFullYear()}-${String(cursor.getMonth() + 1).padStart(2, '0')}-${String(cursor.getDate()).padStart(2, '0')}`
    result[key] = heatmap.value[key] ? 4 : 0
    cursor.setDate(cursor.getDate() + 1)
  }
  return result
})

// ===== 海报 =====
const posterOpen = ref(false)
const posterDataUrl = ref('')
const posterBusy = ref(false)

async function openPoster(): Promise<void> {
  posterOpen.value = true
  posterBusy.value = true
  try {
    const url = `${window.location.origin}/check-in`
    const qr = await QRCode.toDataURL(url, { width: 160, margin: 1 })
    posterDataUrl.value = renderPoster(qr)
  } catch {
    posterDataUrl.value = renderPoster('')
  } finally {
    posterBusy.value = false
  }
}

function renderPoster(qr: string): string {
  const canvas = document.createElement('canvas')
  canvas.width = 600
  canvas.height = 860
  const ctx = canvas.getContext('2d')
  if (!ctx) return ''
  const grad = ctx.createLinearGradient(0, 0, 600, 860)
  grad.addColorStop(0, '#3a2b5e')
  grad.addColorStop(1, '#241a3d')
  ctx.fillStyle = grad
  ctx.fillRect(0, 0, 600, 860)
  ctx.fillStyle = '#d9c2ff'
  ctx.font = '24px sans-serif'
  ctx.fillText(t('checkin.poster.title'), 48, 90)
  ctx.fillStyle = '#ffffff'
  ctx.font = 'bold 120px sans-serif'
  ctx.fillText(String(streak.value), 48, 240)
  ctx.font = '28px sans-serif'
  ctx.fillText(t('checkin.poster.streakUnit'), 48 + String(streak.value).length * 68, 240)
  ctx.font = '24px sans-serif'
  ctx.fillStyle = '#d9c2ff'
  ctx.fillText(`${t('checkin.poster.total')}: ${totalDays.value}  ${t('checkin.poster.points')}: ${pointsEarned.value.toLocaleString()}`, 48, 320)
  ctx.strokeStyle = 'rgba(255,255,255,.2)'
  ctx.beginPath()
  ctx.moveTo(48, 370)
  ctx.lineTo(552, 370)
  ctx.stroke()
  ctx.fillStyle = '#ffffff'
  ctx.font = '22px sans-serif'
  ctx.fillText(t('checkin.poster.slogan'), 48, 430)
  if (qr) {
    const img = new window.Image()
    img.src = qr
    img.onload = () => {
      ctx.drawImage(img, 48, 620, 160, 160)
      ctx.fillStyle = '#d9c2ff'
      ctx.font = '20px sans-serif'
      ctx.fillText(t('checkin.poster.scanHint'), 48, 815)
      posterDataUrl.value = canvas.toDataURL('image/png')
    }
  }
  return canvas.toDataURL('image/png')
}

function downloadPoster(): void {
  if (!posterDataUrl.value) return
  const a = document.createElement('a')
  a.href = posterDataUrl.value
  a.download = 'checkin-poster.png'
  a.click()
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
onUnmounted(() => {
  stopQQTimer()
  stopFireworks()
  if (ledgerBodyOverflow !== null) {
    document.body.style.overflow = ledgerBodyOverflow
    ledgerBodyOverflow = null
  }
})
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

/* 进度 + 月度满勤 合并紧凑面板 */
.compact-progress {
  display: flex;
  align-items: center;
  gap: 22px;
}

.cp-col {
  flex: 1;
  min-width: 0;
}

.cp-col-month {
  flex: 0 0 32%;
  max-width: 420px;
}

.cp-divider {
  width: 1px;
  align-self: stretch;
  background: var(--ci-line);
}

.cp-track {
  margin-top: 10px;
}

.cp-nodes {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.cp-node {
  flex-direction: row;
  align-items: center;
  gap: 6px;
  text-align: left;
}

.cp-node-label {
  font-size: 11px;
  opacity: 0.65;
  white-space: nowrap;
}

.cp-node-label b {
  font-weight: 600;
  opacity: 1;
}

@media (max-width: 900px) {
  .compact-progress {
    flex-direction: column;
    align-items: stretch;
    gap: 12px;
  }

  .cp-col-month {
    flex: 1 1 auto;
    max-width: none;
  }

  .cp-divider {
    width: auto;
    height: 1px;
  }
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

.rank-plain { color: var(--ci-accent); background: var(--ci-accent-soft); }

/* 立体领奖台（透明背景，融入页面；只用 CSS，无图片） */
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

/* 「我」徽标：实心强调色胶囊，脱敏后名字都是 z*** 时也能一眼认出本人。 */
.me-badge {
  display: inline-flex;
  align-items: center;
  flex-shrink: 0;
  padding: 1px 5px;
  border-radius: 999px;
  background: var(--ci-accent);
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
  color: var(--ci-accent);
}
.podium-label {
  font-size: 10px;
  opacity: 0.55;
  line-height: 1.2;
}

/* 立体台阶：正面 + skewX 顶面 + skewY 侧面 */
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
  color: var(--ci-accent);
  text-decoration: underline;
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

/* 幸运转盘：标题 + 立体金边转盘 + 右侧概率明细 */
.lucky-card-head h2 {
  font-size: 15px;
  font-weight: 800;
}
.lucky-gift {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: #e2572f;
  filter: drop-shadow(0 3px 4px rgba(200, 90, 20, 0.25));
}
.lucky-gift :deep(svg) {
  width: 22px;
  height: 22px;
}
.lucky-stage {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
  --w: 220px;
}
@media (min-width: 640px) {
  .lucky-stage {
    flex-direction: row;
    justify-content: center;
    gap: 24px;
  }
}
@media (min-width: 1280px) {
  .lucky-stage {
    --w: 188px;
    gap: 16px;
  }
}
@media (max-width: 400px) {
  .lucky-stage {
    --w: 200px;
  }
}
.stage-wheel-wrap {
  position: relative;
  width: var(--w);
  height: var(--w);
  padding: 0;
  border: 0;
  background: transparent;
  flex-shrink: 0;
}
.stage-wheel-wrap.is-ready {
  cursor: pointer;
}
.stage-wheel-wrap:disabled {
  cursor: default;
}

/* 通用轮盘结构：常驻卡片与弹窗共用，尺寸由 --w 驱动 */
.lucky-wheel {
  position: relative;
  display: block;
  width: var(--w);
  height: var(--w);
  border-radius: 50%;
  padding: calc(var(--w) * 0.009);
  background: linear-gradient(160deg, #ea6a4e 0%, #d8462f 55%, #c13724 100%);
  box-shadow:
    0 22px 44px -10px rgba(140, 65, 40, 0.42),
    0 6px 14px rgba(90, 30, 15, 0.18);
  transition: box-shadow 0.2s ease;
}
.stage-wheel-wrap.is-ready:hover .lucky-wheel,
.stage-wheel-wrap.is-ready:focus-visible .lucky-wheel {
  box-shadow:
    0 0 0 3px rgba(216, 52, 31, 0.55),
    0 24px 48px -8px rgba(200, 60, 30, 0.45),
    0 6px 14px rgba(90, 30, 15, 0.18);
}
.lucky-rim {
  display: block;
  width: 100%;
  height: 100%;
  border-radius: 50%;
  padding: calc(var(--w) * 0.062);
  background: linear-gradient(140deg, #fff0b8 0%, #f6d170 24%, #e7b246 50%, #f8da88 74%, #dca433 100%);
  box-shadow:
    inset 0 4px 8px rgba(255, 255, 255, 0.72),
    inset 0 -6px 12px rgba(150, 88, 12, 0.38);
}
.lucky-face-wrap {
  display: block;
  width: 100%;
  height: 100%;
  border-radius: 50%;
  padding: calc(var(--w) * 0.007);
  background: linear-gradient(140deg, #fff7dc, #e9c477 50%, #fff2c6);
  transform-origin: 50% 50%;
}
.lucky-face-wrap.is-spinning {
  transition: transform 2.6s cubic-bezier(0.12, 0.72, 0.12, 1);
}
.lucky-face {
  position: relative;
  display: block;
  width: 100%;
  height: 100%;
  border-radius: 50%;
  overflow: hidden;
}
.lucky-face::after {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: 50%;
  background: radial-gradient(circle, transparent 76%, rgba(196, 138, 66, 0.1) 91%, rgba(160, 100, 40, 0.26) 100%);
  pointer-events: none;
}
.lucky-bulbs {
  position: absolute;
  inset: 0;
  border-radius: 50%;
}
.lucky-bulb {
  position: absolute;
  width: calc(var(--w) * 0.033);
  height: calc(var(--w) * 0.033);
  border-radius: 50%;
  transform: translate(-50%, -50%);
  background: radial-gradient(circle at 35% 30%, #fffef4 0%, #ffedb0 52%, #e8b94f 100%);
  box-shadow:
    0 0 8px 2px rgba(255, 240, 180, 0.9),
    0 1px 2px rgba(120, 60, 10, 0.35);
  animation: wheel-bulb-blink 2.2s ease-in-out infinite;
}
@keyframes wheel-bulb-blink {
  0%, 100% { opacity: 0.82; }
  50% { opacity: 1; }
}
.lucky-label {
  position: absolute;
  transform: translate(-50%, -50%);
  padding: 0.16em 0.62em;
  border-radius: 999px;
  background: #fffdfb;
  border: 1px solid #f3c9ba;
  box-shadow: 0 2px 4px rgba(160, 60, 30, 0.14);
  color: #c1271b;
  font-size: clamp(9px, calc(var(--w) * 0.052), 15px);
  font-weight: 700;
  white-space: nowrap;
  line-height: 1.25;
  z-index: 2;
}
.lucky-pointer {
  position: absolute;
  left: 50%;
  top: calc(50% - var(--w) * 0.26);
  width: calc(var(--w) * 0.16);
  height: calc(var(--w) * 0.26);
  transform: translateX(-50%);
  background: linear-gradient(90deg, #d39628 0%, #ffe9a2 40%, #f6cf6c 56%, #c98e22 100%);
  clip-path: polygon(50% 0%, 100% 100%, 50% 86%, 0% 100%);
  filter: drop-shadow(0 3px 4px rgba(120, 60, 10, 0.35));
  z-index: 4;
  pointer-events: none;
}
.lucky-hub {
  position: absolute;
  left: 50%;
  top: 50%;
  transform: translate(-50%, -50%);
  display: block;
  width: calc(var(--w) * 0.25);
  height: calc(var(--w) * 0.25);
  border-radius: 50%;
  padding: calc(var(--w) * 0.016);
  background: linear-gradient(145deg, #ffe9a6 0%, #e6b349 45%, #f9dd8c 72%, #d39c33 100%);
  box-shadow:
    0 8px 18px rgba(140, 40, 10, 0.42),
    0 2px 4px rgba(0, 0, 0, 0.16),
    inset 0 2px 3px rgba(255, 255, 255, 0.7);
  z-index: 5;
  pointer-events: none;
}
.lucky-hub-inner {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  border-radius: 50%;
  background: radial-gradient(circle at 38% 28%, #ff6a52 0%, #e12c1c 46%, #b9160b 100%);
  box-shadow:
    inset 0 -6px 12px rgba(120, 10, 0, 0.45),
    inset 0 4px 8px rgba(255, 150, 120, 0.35);
  color: #fff;
  font-size: clamp(11px, calc(var(--w) * 0.06), 15px);
  font-weight: 800;
  letter-spacing: 0.04em;
  text-shadow: 0 2px 4px rgba(100, 10, 0, 0.5);
  overflow: hidden;
}
.lucky-hub-inner::before {
  content: '';
  position: absolute;
  left: 16%;
  top: 8%;
  width: 62%;
  height: 34%;
  border-radius: 50%;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.42), rgba(255, 255, 255, 0));
  pointer-events: none;
}
.lucky-hub-inner span {
  position: relative;
}

/* 右侧：状态 + 概率明细 + 抽奖按钮 */
.lucky-info {
  text-align: center;
}
@media (min-width: 640px) {
  .lucky-info {
    text-align: left;
  }
}
.lucky-status {
  margin: 0;
  font-size: 14px;
  font-weight: 800;
  color: var(--ci-ink);
}
.wheel-odds {
  display: flex;
  flex-direction: column;
  width: 100%;
  text-align: left;
}
.wheel-odds-row {
  display: grid;
  grid-template-columns: 8px minmax(32px, 1fr) auto 1px 36px;
  align-items: center;
  column-gap: 7px;
  padding: 6px 0;
  border-bottom: 1px solid var(--ci-line);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.wheel-odds-row:last-child {
  border-bottom: 0;
}
.wheel-odds-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}
.wheel-odds-mult {
  font-weight: 700;
  min-width: 0;
  white-space: nowrap;
}
.wheel-odds-points {
  color: var(--ci-muted);
  font-weight: 500;
  white-space: nowrap;
}
.wheel-odds-divider {
  width: 1px;
  height: 14px;
  background: var(--ci-line);
}
.wheel-odds-prob {
  opacity: 0.6;
  text-align: right;
}
.stage-draw-btn {
  margin-top: 12px;
  width: 100%;
  border: 0;
  border-radius: 10px;
  padding: 10px 16px;
  color: #fff;
  font-size: 13px;
  font-weight: 800;
  letter-spacing: 0.04em;
  background: linear-gradient(135deg, #a97bff 0%, #8a56f2 45%, #7b45e6 100%);
  box-shadow: 0 12px 22px -8px rgba(120, 70, 220, 0.55), inset 0 2px 0 rgba(255, 255, 255, 0.25);
  cursor: pointer;
  transition: filter 0.2s ease, transform 0.2s ease;
}
.stage-draw-btn:hover:not(:disabled) {
  filter: brightness(1.05);
  transform: translateY(-1px);
}
.stage-draw-btn:disabled {
  opacity: 0.55;
  cursor: default;
  box-shadow: none;
}
.lucky-note {
  margin: 8px 0 0;
  font-size: 10px;
  opacity: 0.45;
}

.redeem-detail-link {
  color: var(--ci-accent);
  white-space: nowrap;
}
.redeem-detail-link:hover {
  text-decoration: underline;
}

.redeem-preset {
  color: var(--ci-accent);
  border: 1px solid var(--ci-accent-border);
  background: rgba(255, 255, 255, 0.55);
  transition: all 0.18s ease;
}
.redeem-preset:hover:not(:disabled) {
  background: var(--ci-accent-tint);
}
.redeem-preset.is-active {
  color: #fff;
  border-color: var(--ci-accent);
  background: var(--ci-accent);
}
.redeem-preset:disabled {
  opacity: 0.5;
  cursor: default;
}
:global(.dark) .redeem-preset {
  background: rgba(255, 255, 255, 0.06);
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

/* ===== 积分流水弹窗（Teleport 至 body，根节点自带 --ci-* 兜底变量） ===== */
.ledger-overlay {
  position: fixed;
  inset: 0;
  z-index: 2000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  background: rgba(24, 18, 42, 0.55);
  backdrop-filter: blur(4px);
  /* 阻止弹窗内滚动链穿透到底层页面 */
  overscroll-behavior: contain;
}
.ledger-popup {
  /* 兜底变量：Teleport 后脱离 checkin-page，需自带主题 */
  --ci-panel: rgba(255, 255, 255, 0.96);
  --ci-panel-border: rgb(124 77 219 / 0.16);
  --ci-ink: #302c42;
  --ci-muted: #8c86a4;
  --ci-line: rgb(124 77 219 / 0.13);
  --ci-accent: rgb(109 62 205);
  --ci-accent-soft: rgb(224 214 250 / 0.82);
  --ci-accent-tint: rgb(124 77 219 / 0.12);
  --ci-accent-border: rgb(124 77 219 / 0.3);
  --ci-accent-soft-solid: #e6d9fb;

  width: min(560px, 100%);
  max-height: 86vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  color: var(--ci-ink);
  border: 1px solid var(--ci-panel-border);
  border-radius: 22px;
  background: linear-gradient(160deg, #ffffff, #faf7ff);
  box-shadow: 0 30px 80px -30px rgba(60, 30, 120, 0.6);
}
:global(.dark) .ledger-popup {
  --ci-panel: rgba(39, 35, 58, 0.96);
  --ci-ink: #eeebf7;
  --ci-muted: #a8a2bd;
  --ci-line: rgb(139 107 246 / 0.16);
  --ci-accent: rgb(167 139 250);
  --ci-accent-soft: rgb(124 77 219 / 0.28);
  --ci-accent-soft-solid: #3b2c5e;
  background: linear-gradient(160deg, #262138, #1f1b2e);
}
.ledger-popup-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 18px 20px 14px;
  border-bottom: 1px solid var(--ci-line);
}
.ledger-popup-head h3 {
  font-size: 17px;
  font-weight: 700;
  letter-spacing: -0.01em;
}
.ledger-popup-head p {
  margin-top: 3px;
  font-size: 11px;
  opacity: 0.6;
}
.ledger-close {
  flex-shrink: 0;
  width: 30px;
  height: 30px;
  border-radius: 9px;
  border: 1px solid var(--ci-line);
  background: rgba(255, 255, 255, 0.6);
  color: var(--ci-muted);
  font-size: 14px;
  cursor: pointer;
}
:global(.dark) .ledger-close {
  background: rgba(255, 255, 255, 0.06);
}
.ledger-summary {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
  padding: 14px 20px;
}
.ledger-sum-box {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 12px;
  border: 1px solid var(--ci-line);
  border-radius: 12px;
  background: rgba(124, 77, 219, 0.04);
}
.ledger-sum-box span {
  font-size: 10px;
  opacity: 0.6;
}
.ledger-sum-box strong {
  font-size: 19px;
  font-weight: 700;
}
.ledger-sum-box.is-balance strong { color: var(--ci-accent); }
.ledger-sum-box.is-earned strong { color: #1a9c6b; }
.ledger-sum-box.is-redeemed strong { color: #e0567a; }
.ledger-filters {
  display: flex;
  gap: 8px;
  padding: 0 20px 12px;
}
.ledger-filters button {
  border: 1px solid var(--ci-line);
  background: rgba(255, 255, 255, 0.6);
  color: var(--ci-muted);
  border-radius: 999px;
  padding: 5px 13px;
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
}
.ledger-filters button.is-active {
  background: var(--ci-accent);
  border-color: var(--ci-accent);
  color: #fff;
}
:global(.dark) .ledger-filters button {
  background: rgba(255, 255, 255, 0.06);
}
.ledger-list {
  flex: 1;
  min-height: 120px;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 0 20px 6px;
}
.ledger-group-day {
  margin: 10px 0 2px;
  font-size: 10px;
  font-weight: 600;
  opacity: 0.5;
}
.ledger-item {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 10px 2px;
  border-bottom: 1px solid var(--ci-line);
}
.ledger-item-icon {
  flex-shrink: 0;
  width: 34px;
  height: 34px;
  border-radius: 11px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 15px;
}
.ledger-item-icon.is-in { background: rgba(26, 156, 107, 0.12); }
.ledger-item-icon.is-out { background: rgba(224, 86, 122, 0.12); }
.ledger-item-main {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
  flex: 1;
}
.ledger-item-title {
  font-size: 12px;
  font-weight: 600;
}
.ledger-item-meta {
  font-size: 10px;
  opacity: 0.55;
}
.ledger-item-right {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 3px;
}
.ledger-item-delta {
  font-size: 14px;
  font-weight: 700;
  white-space: nowrap;
}
.ledger-item-delta.is-in { color: #1a9c6b; }
.ledger-item-delta.is-out { color: #e0567a; }
.ledger-item-balance {
  font-size: 10px;
  opacity: 0.55;
  white-space: nowrap;
}
.ledger-empty,
.ledger-loading {
  padding: 28px 0;
  text-align: center;
  font-size: 12px;
  opacity: 0.5;
}
.ledger-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 20px 16px;
  border-top: 1px solid var(--ci-line);
  font-size: 10px;
  opacity: 0.7;
}
.ledger-foot-actions {
  display: flex;
  gap: 6px;
}
.ledger-foot-actions button {
  border: 1px solid var(--ci-line);
  background: rgba(255, 255, 255, 0.6);
  color: var(--ci-ink);
  border-radius: 8px;
  padding: 4px 10px;
  font-size: 11px;
  cursor: pointer;
}
.ledger-foot-actions button:disabled {
  opacity: 0.4;
  cursor: default;
}

/* ===== 月度满勤 ===== */
.full-track {
  height: 8px;
  border-radius: 999px;
  background: var(--ci-accent-soft);
  overflow: hidden;
}
.full-fill {
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, rgb(109 62 205), #ffb347);
  transition: width 0.4s ease;
}

/* ===== 补签日历格 ===== */
.is-makeupable {
  cursor: pointer;
  border-style: dashed;
  border-color: rgba(26, 156, 107, 0.5) !important;
}
.is-makeupable:hover {
  background: rgba(26, 156, 107, 0.12);
}
.cal-cell:disabled {
  cursor: default;
}
.makeup-mark {
  color: var(--ci-teal, #1a9c6b);
}

/* ===== 成就徽章 ===== */
/* 奖励 + 成就热力图 合并面板 */
.bottom-duo {
  display: grid;
  grid-template-columns: minmax(0, 0.98fr) minmax(0, 1.02fr);
  gap: 24px;
  align-items: start;
}

.bd-col {
  min-width: 0;
}

.bd-col + .bd-col {
  border-left: 1px solid var(--ci-line);
  padding-left: 24px;
}

.reward-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}

@media (max-width: 1180px) {
  .bottom-duo {
    grid-template-columns: 1fr;
  }

  .bd-col + .bd-col {
    border-left: none;
    padding-left: 0;
    border-top: 1px solid var(--ci-line);
    padding-top: 16px;
  }
}

.poster-entry {
  color: var(--ci-accent);
}
.poster-entry:hover {
  text-decoration: underline;
}
.badge-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
}
@media (min-width: 1024px) {
  .badge-grid {
    grid-template-columns: repeat(8, minmax(0, 1fr));
  }
}
.achievement-badge {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 10px 4px;
  border: 1px solid var(--ci-line);
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.5);
  text-align: center;
}
.achievement-badge.is-unlocked {
  border-color: rgb(245 183 61 / 0.6);
  background: linear-gradient(160deg, #fff6dd, rgba(255, 255, 255, 0.4));
}
.achievement-icon {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 15px;
  filter: grayscale(1);
  opacity: 0.4;
}
.achievement-badge.is-unlocked .achievement-icon {
  filter: none;
  opacity: 1;
  background: linear-gradient(145deg, #ffd977, #e8932a);
}
.achievement-name {
  margin-top: 5px;
  font-size: 10px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 100%;
}
.achievement-prog {
  margin-top: 2px;
  font-size: 9px;
  opacity: 0.55;
}

/* ===== 年度热力图 ===== */
.heatmap-grid {
  display: grid;
  grid-auto-flow: column;
  grid-template-rows: repeat(7, 10px);
  grid-auto-columns: 10px;
  justify-content: flex-start;
  gap: 3px;
}
.heatmap-cell {
  aspect-ratio: 1;
  border-radius: 2px;
  background: #eee9f6;
  display: inline-block;
  width: 10px;
  height: 10px;
}
.heatmap-cell.heat-1 { background: #d9c8f5; }
.heatmap-cell.heat-2 { background: #b79bec; }
.heatmap-cell.heat-3 { background: #8f68df; }
.heatmap-cell.heat-4 { background: #6a3fc4; }
:global(.dark) .heatmap-cell { background: rgba(255, 255, 255, 0.08); }
:global(.dark) .heatmap-cell.heat-4 { background: #8f68df; }

/* ===== 转盘弹窗 ===== */
.draw-overlay,
.poster-overlay {
  position: fixed;
  inset: 0;
  z-index: 2100;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  background: rgba(24, 18, 42, 0.55);
  backdrop-filter: blur(4px);
}
.draw-popup,
.poster-popup {
  width: min(420px, 100%);
  border-radius: 20px;
  padding: 18px 20px 20px;
  color: #302c42;
  background: linear-gradient(160deg, #ffffff, #faf7ff);
  border: 1px solid var(--ci-accent-border);
  box-shadow: 0 30px 80px -30px rgba(60, 30, 120, 0.6);
  text-align: center;
}
:global(.dark) .draw-popup,
:global(.dark) .poster-popup {
  color: #eeebf7;
  background: linear-gradient(160deg, #2b2540, #201b32);
}
.draw-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  text-align: left;
}
.draw-head h3 {
  font-size: 16px;
  font-weight: 700;
}
.draw-close {
  width: 28px;
  height: 28px;
  border-radius: 8px;
  border: 1px solid var(--ci-line);
  background: rgba(255, 255, 255, 0.6);
  color: var(--ci-muted);
  cursor: pointer;
}
.draw-sub {
  margin-top: 4px;
  font-size: 11px;
  opacity: 0.6;
  text-align: left;
}
.wheel-wrap {
  --w: 244px;
  position: relative;
  width: var(--w);
  height: var(--w);
  margin: 16px auto 8px;
}
.fireworks-canvas {
  position: fixed;
  inset: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
  z-index: 2200;
}
.draw-result {
  margin-top: 10px;
  font-size: 13px;
  font-weight: 600;
  color: #1a9c6b;
}
.draw-action {
  margin-top: 14px;
  width: 100%;
  border: none;
  border-radius: 10px;
  padding: 10px;
  color: #fff;
  font-size: 13px;
  font-weight: 600;
  background: linear-gradient(100deg, rgb(109 62 205), rgb(124 77 219));
  cursor: pointer;
}
.draw-action:disabled {
  opacity: 0.55;
  cursor: default;
}

/* ===== 海报弹窗 ===== */
.poster-image {
  margin-top: 12px;
  width: 100%;
  max-width: 300px;
  border-radius: 12px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.2);
}
.poster-loading {
  padding: 60px 0;
  font-size: 12px;
  opacity: 0.6;
}

@media (max-width: 640px) {
  .badge-grid { grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 5px; }
  .achievement-name { font-size: 9px; }
  .heatmap-grid { grid-template-columns: repeat(20, 1fr); }
}
</style>
