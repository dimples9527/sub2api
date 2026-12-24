<template>
  <div
    :class="[
      'group relative flex flex-col overflow-hidden transition-[transform,box-shadow] duration-300 ease-out',
      density === 'mini' ? 'rounded-[16px]' : 'rounded-[20px]',
      'bg-[#ffffff] ring-1 ring-[#374151]/10',
      'dark:bg-gradient-to-br dark:from-[#1c2428] dark:via-[#161c20] dark:to-[#12181c] dark:ring-white/10',
      featured ? 'ring-[#059669]/45 dark:ring-[#34d399]/45' : '',
      'shadow-[0_1px_2px_rgba(20,23,31,0.06),0_18px_40px_-26px_rgba(20,23,31,0.35)]',
      'hover:-translate-y-1 hover:ring-[#059669]/40 dark:hover:ring-white/20',
      'hover:shadow-[0_2px_6px_rgba(20,23,31,0.1),0_26px_52px_-28px_rgba(20,23,31,0.42)]',
      'motion-reduce:transition-none motion-reduce:hover:translate-y-0',
    ]"
  >
    <!-- 顶部翡翠渐变细线：只给「最划算」那张卡，其余卡保持干净 -->
    <div
      v-if="featured"
      class="absolute inset-x-0 top-0 h-[2px] opacity-90 transition-opacity duration-300 group-hover:opacity-100 motion-reduce:transition-none"
      :style="{ backgroundImage: palette.hairline }"
      aria-hidden="true"
    />

    <!-- 迷你密度：单行横向排布，套餐很多时靠压缩高度避免整页滚动 -->
    <div v-if="density === 'mini'" class="relative flex flex-col gap-2.5 p-4">
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0 flex-1">
          <div class="flex items-center gap-1.5">
            <span class="inline-flex shrink-0 items-center rounded-full bg-[#34d399]/15 px-1.5 py-[2px] text-[10px] font-semibold text-[#047857] dark:text-[#a7f3d0]">
              {{ pLabel }}
            </span>
            <span v-if="featured" class="inline-flex shrink-0 items-center rounded-full bg-[#10b981]/20 px-1.5 py-[2px] text-[10px] font-semibold text-[#047857] dark:text-[#6ee7b7]">
              {{ t('payment.planCard.bestValue') }}
            </span>
          </div>
          <h3
            :title="plan.name"
            class="mt-1 min-w-0 break-words text-sm font-bold leading-5 text-[#14171f] line-clamp-2 [overflow-wrap:anywhere] dark:text-[#f3f6f4]"
          >
            {{ plan.name }}
          </h3>
        </div>
        <div class="shrink-0 text-right">
          <div class="flex items-start justify-end gap-0.5">
            <span class="mt-[5px] text-[10px] font-semibold text-[#6b7280] dark:text-[#9ca3af]">{{ planCurrencySymbol }}</span>
            <span class="text-xl font-bold leading-none tracking-tight tabular-nums text-[#14171f] dark:text-[#ffffff]">{{ plan.price }}</span>
          </div>
          <div class="mt-1 text-[10px] text-[#6b7280] tabular-nums dark:text-[#8b939f]">
            / {{ validitySuffix }}<template v-if="perDayPrice"> · ≈{{ perDayPrice }}{{ t('payment.planCard.perDaySuffix') }}</template>
          </div>
        </div>
      </div>

      <p v-if="metaSummary" class="text-[11px] leading-4 text-[#6b7280] line-clamp-1 dark:text-[#9ca3af]">
        {{ metaSummary }}
      </p>

      <button
        type="button"
        :class="ctaClass"
        :style="featured ? buttonStyle : undefined"
        @click="emit('select', plan)"
      >
        <span class="relative flex items-center justify-center gap-1.5">
          {{ isRenewal ? t('payment.renewNow') : t('payment.subscribeNow') }}
          <svg class="h-3 w-3 opacity-70 transition-transform duration-300 group-hover:translate-x-0.5 motion-reduce:transition-none" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M13.5 4.5L21 12l-7.5 7.5M21 12H3" />
          </svg>
        </span>
      </button>
    </div>

    <!-- 紧凑密度：双列小卡片，套餐较多时使用 -->
    <div v-else-if="density === 'compact'" class="relative flex flex-1 flex-col p-4">
      <div class="flex items-start justify-between gap-2">
        <div class="flex min-w-0 flex-wrap items-center gap-1.5">
          <span class="inline-flex shrink-0 items-center rounded-full bg-[#34d399]/15 px-1.5 py-[2px] text-[10px] font-semibold text-[#047857] dark:text-[#a7f3d0]">
            {{ pLabel }}
          </span>
          <span v-if="featured" class="inline-flex shrink-0 items-center rounded-full bg-[#10b981]/20 px-1.5 py-[2px] text-[10px] font-semibold text-[#047857] dark:text-[#6ee7b7]">
            {{ t('payment.planCard.bestValue') }}
          </span>
        </div>
        <span v-if="discountText" class="shrink-0 rounded-md bg-gradient-to-br from-[#34d399] to-[#059669] px-1.5 py-[2px] text-[10px] font-extrabold tabular-nums text-[#ffffff]">{{ discountText }}</span>
      </div>

      <h3
        :title="plan.name"
        class="mt-2 min-w-0 break-words text-sm font-bold leading-5 tracking-tight text-[#14171f] line-clamp-2 [overflow-wrap:anywhere] dark:text-[#f3f6f4]"
      >
        {{ plan.name }}
      </h3>

      <div class="mt-1.5 flex flex-wrap items-baseline gap-x-2 gap-y-1">
        <span class="flex items-start gap-0.5">
          <span class="mt-[6px] text-[10px] font-semibold text-[#6b7280] dark:text-[#9ca3af]">{{ planCurrencySymbol }}</span>
          <span class="text-[26px] font-bold leading-none tracking-tight tabular-nums text-[#14171f] dark:text-[#ffffff]">{{ plan.price }}</span>
        </span>
        <span class="text-[10px] text-[#8b939f] dark:text-[#9ca3af]">/ {{ validitySuffix }}<template v-if="perDayPrice"> · ≈{{ perDayPrice }}{{ t('payment.planCard.perDaySuffix') }}</template></span>
      </div>
      <div v-if="plan.original_price" class="mt-1 text-[10px] text-[#8b939f] line-through tabular-nums dark:text-[#9ca3af]">
        {{ planCurrencySymbol }}{{ plan.original_price }}<template v-if="plan.currency"> {{ plan.currency }}</template>
      </div>

      <div v-if="totalQuotaText" data-testid="plan-total-quota" class="mt-2 flex items-baseline justify-between rounded-[9px] bg-[#059669]/10 px-2.5 py-1.5 dark:bg-[#34d399]/10">
        <span class="text-[10px] font-medium text-[#047857] dark:text-[#a7f3d0]">{{ t('payment.planCard.totalQuota') }}</span>
        <span class="text-[14px] font-bold leading-none tabular-nums text-[#14171f] dark:text-[#ffffff]">{{ totalQuotaText }}</span>
      </div>

      <div class="mt-2 flex flex-wrap gap-1.5">
        <span
          v-for="chip in limitChips"
          :key="chip.label"
          data-testid="plan-limit-chip"
          class="inline-flex items-baseline gap-1 rounded-[7px] border border-[#e5e7eb] bg-[#f3f6f4] px-1.5 py-[3px] dark:border-white/[0.08] dark:bg-white/[0.04]"
        >
          <span class="text-[9px] text-[#6b7280] dark:text-[#9ca3af]">{{ chip.label }}</span>
          <span class="text-[10.5px] font-semibold tabular-nums text-[#374151] dark:text-[#d1fae5]">{{ chip.value }}</span>
        </span>
        <span v-if="hasPeakRate" class="inline-flex items-baseline gap-1 rounded-[7px] bg-[#10b981]/15 px-1.5 py-[3px] text-[10px] font-semibold text-[#047857] dark:text-[#6ee7b7]">
          {{ t('payment.planCard.peakRate') }} {{ peakRateDisplay }}
        </span>
        <span
          v-for="scope in modelScopeLabels"
          :key="scope"
          class="inline-flex items-center rounded-[7px] bg-[#34d399]/15 px-1.5 py-[3px] text-[10px] font-semibold text-[#047857] dark:text-[#a7f3d0]"
        >
          {{ scope }}
        </span>
      </div>

      <div class="flex-1" />

      <button
        type="button"
        :class="[ctaClass, 'mt-3']"
        :style="featured ? buttonStyle : undefined"
        @click="emit('select', plan)"
      >
        <span class="relative flex items-center justify-center gap-1.5">
          {{ isRenewal ? t('payment.renewNow') : t('payment.subscribeNow') }}
          <svg class="h-3 w-3 opacity-70 transition-transform duration-300 group-hover:translate-x-0.5 motion-reduce:transition-none" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M13.5 4.5L21 12l-7.5 7.5M21 12H3" />
          </svg>
        </span>
      </button>
    </div>

    <div v-else class="relative flex flex-1 flex-col p-5 sm:p-6">
      <!-- Header: name + badge + price -->
      <div class="mb-4 flex items-start justify-between gap-3">
        <div class="min-w-0 flex-1">
          <h3
            :title="plan.name"
            class="h-12 min-w-0 break-words text-base font-bold leading-6 tracking-tight text-[#14171f] line-clamp-2 [overflow-wrap:anywhere] dark:text-[#f3f6f4]"
          >
            {{ plan.name }}
          </h3>
          <p
            v-if="plan.description"
            class="mt-1 text-xs leading-relaxed text-[#6b7280] line-clamp-2 dark:text-[#9ca3af]"
          >
            {{ plan.description }}
          </p>
          <span
            v-if="featured"
            class="mt-1.5 inline-flex items-center rounded-full bg-[#10b981]/20 px-2 py-[2px] text-[11px] font-semibold text-[#047857] dark:text-[#6ee7b7]"
          >
            {{ t('payment.planCard.bestValue') }}
          </span>
        </div>
        <div class="shrink-0 text-right">
          <div class="flex items-start justify-end gap-0.5">
            <span class="mt-[7px] text-[11px] font-semibold text-[#6b7280] dark:text-[#9ca3af]">{{ planCurrencySymbol }}</span>
            <span class="text-[31px] font-bold leading-none tracking-tight tabular-nums text-[#14171f] dark:text-[#ffffff]">{{ plan.price }}</span>
            <span v-if="plan.currency" class="mt-[7px] text-[10px] font-semibold uppercase tracking-wide text-[#6b7280] dark:text-[#9ca3af]">{{ plan.currency }}</span>
          </div>
          <div class="mt-2 flex items-center justify-end gap-1.5">
            <span class="inline-flex shrink-0 items-center rounded-full bg-[#34d399]/15 px-2 py-[3px] text-[11px] font-semibold text-[#047857] dark:text-[#a7f3d0]">
              {{ pLabel }}
            </span>
            <span class="text-[11px] text-[#6b7280] dark:text-[#9ca3af]">/ {{ validitySuffix }}</span>
          </div>
          <div v-if="perDayPrice" class="mt-1 text-[11px] text-[#8b939f] tabular-nums">
            ≈ {{ perDayPrice }}{{ t('payment.planCard.perDaySuffix') }}
          </div>
          <div v-if="plan.original_price" class="mt-1.5 flex items-center justify-end gap-1.5">
            <span class="text-[11px] text-[#8b939f] line-through tabular-nums">{{ planCurrencySymbol }}{{ plan.original_price }}<template v-if="plan.currency"> {{ plan.currency }}</template></span>
            <span v-if="discountText" class="rounded-md bg-gradient-to-br from-[#34d399] to-[#059669] px-1.5 py-[2px] text-[10px] font-extrabold tabular-nums text-[#ffffff]">{{ discountText }}</span>
          </div>
        </div>
      </div>

      <!-- 权益参数：细线分隔 -->
      <dl
        v-if="metaRows.length > 0 || modelScopeLabels.length > 0"
        class="mb-4 divide-y divide-[#374151]/10 border-y border-[#374151]/10 dark:divide-white/[0.08] dark:border-white/[0.08]"
      >
        <div
          v-for="row in metaRows"
          :key="row.label"
          class="flex items-center justify-between gap-3 py-2.5"
        >
          <dt class="shrink-0 text-[13px] text-[#6b7280] dark:text-[#9ca3af]">{{ row.label }}</dt>
          <dd
            :class="[
              'text-right tabular-nums',
              row.tone === 'total'
                ? 'text-[15px] font-bold text-[#047857] dark:text-[#a7f3d0]'
                : row.tone === 'peak'
                  ? 'text-[13px] font-semibold text-[#065f46] dark:text-[#a7f3d0]'
                  : 'text-[13px] font-semibold text-[#14171f] dark:text-[#e5e7eb]',
            ]"
          >
            {{ row.value }}
          </dd>
        </div>
        <div v-if="modelScopeLabels.length > 0" class="flex items-center justify-between gap-3 py-2">
          <dt class="shrink-0 text-[13px] text-[#6b7280] dark:text-[#9ca3af]">{{ t('payment.planCard.models') }}</dt>
          <dd class="flex flex-wrap justify-end gap-1">
            <span
              v-for="scope in modelScopeLabels"
              :key="scope"
              class="rounded-md bg-[#34d399]/15 px-1.5 py-[2px] text-[11px] font-semibold text-[#047857] dark:text-[#a7f3d0]"
            >
              {{ scope }}
            </span>
          </dd>
        </div>
      </dl>

      <!-- Features list -->
      <div v-if="visibleFeatures.length > 0" class="mb-5 space-y-2">
        <div v-for="feature in visibleFeatures" :key="feature" class="flex items-start gap-2">
          <span
            class="mt-[1px] flex h-4 w-4 shrink-0 items-center justify-center rounded-[5px]"
            :style="{ backgroundColor: `color-mix(in srgb, ${palette.accent} 16%, transparent)` }"
          >
            <svg class="h-2.5 w-2.5" :style="{ color: palette.accent }" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="3.5" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M4.5 12.75l6 6 9-13.5" />
            </svg>
          </span>
          <span class="text-xs leading-5 text-[#374151] dark:text-[#d1d5db]">{{ feature }}</span>
        </div>
      </div>

      <div class="flex-1" />

      <!-- Subscribe Button -->
      <button
        type="button"
        :class="ctaClass"
        :style="featured ? buttonStyle : undefined"
        @click="emit('select', plan)"
      >
        <span class="relative flex items-center justify-center gap-1.5">
          {{ isRenewal ? t('payment.renewNow') : t('payment.subscribeNow') }}
          <svg class="h-3.5 w-3.5 opacity-70 transition-transform duration-300 group-hover:translate-x-0.5 motion-reduce:transition-none" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M13.5 4.5L21 12l-7.5 7.5M21 12H3" />
          </svg>
        </span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SubscriptionPlan } from '@/types/payment'
import type { UserSubscription } from '@/types'
import { useAppStore } from '@/stores/app'
import { hasPeakRate as groupHasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { planValidityDays, planValiditySuffix, planTotalQuotaUSD, formatQuotaUSD } from './validity'
import { currencySymbol } from '@/components/payment/currency'
import { platformLabel } from '@/utils/platformColors'

/**
 * density：卡片信息密度，由列表页按套餐数量传入。
 * - comfortable（默认）：完整信息，用于套餐很少（≤2）时的大卡；
 * - compact：双列小卡片，名称 / 价格 / 限额胶囊 / 开通按钮，用于 3 个及以上套餐；
 * - mini：单行横向排布，用于套餐很多（≥5）时，靠压缩高度避免整页出现滚动条。
 * featured：标记「最划算」的那张卡 —— 唯一使用翡翠实心 CTA 与顶部高光线的卡，
 * 其余卡用浅翡翠次级按钮，避免满屏强调色导致强调失效。
 */
const props = withDefaults(defineProps<{
  plan: SubscriptionPlan
  activeSubscriptions?: UserSubscription[]
  density?: 'comfortable' | 'compact' | 'mini'
  featured?: boolean
}>(), {
  density: 'comfortable',
  featured: false,
})
const emit = defineEmits<{ select: [plan: SubscriptionPlan] }>()
const { t } = useI18n()

const platform = computed(() => props.plan.group_platform || '')
const isRenewal = computed(() =>
  props.activeSubscriptions?.some(s => s.group_id === props.plan.group_id && s.status === 'active') ?? false
)

/** 卡片配色：纸白卡面 + 翡翠绿强调（Paper × Emerald）。换配色只改这几个值。 */
const palette = {
  ctaFrom: '#34d399',
  ctaTo: '#047857',
  /** 翡翠强调色：勾选图标、折扣角标底色 mix 源 */
  accent: '#10b981',
  /** 顶部细线：浅翡翠→翡翠双段渐变 */
  hairline: 'linear-gradient(90deg, transparent 0%, #34d399 30%, #10b981 72%, transparent 100%)',
}

const pLabel = computed(() => platformLabel(platform.value))
const planCurrencySymbol = computed(() => currencySymbol(props.plan.currency || 'USD'))

const buttonStyle = computed(() => ({
  backgroundImage: `linear-gradient(135deg, ${palette.ctaFrom} 0%, ${palette.ctaTo} 100%)`,
  boxShadow: `0 10px 24px -12px ${palette.ctaTo}88, inset 0 1px 0 rgba(255,255,255,0.35)`,
}))

/**
 * CTA 样式：仅 featured 走翡翠实心按钮，其余用浅翡翠次级按钮。
 * 深翡翠只留给「最划算」，这样整页的强调色始终只指向一个动作。
 */
const ctaClass = computed(() => {
  const size = props.density === 'mini'
    ? 'px-3 py-2 text-xs'
    : props.density === 'compact'
      ? 'px-4 py-2.5 text-xs'
      : 'px-4 py-3 text-sm'
  const base = `relative w-full overflow-hidden rounded-[13px] ${size} font-bold tracking-wide transition-[filter,transform,background-color] duration-200 active:scale-[0.99] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#34d399]/80 focus-visible:ring-offset-2 motion-reduce:transition-none motion-reduce:active:scale-100`
  if (props.featured) {
    return `${base} text-[#ffffff] hover:brightness-[1.04] focus-visible:ring-offset-[#ffffff] dark:focus-visible:ring-offset-[#12181c]`
  }
  return `${base} bg-[#059669]/10 text-[#047857] ring-1 ring-inset ring-[#059669]/30 hover:bg-[#059669]/20 dark:bg-[#34d399]/10 dark:text-[#a7f3d0] dark:ring-[#34d399]/35 dark:hover:bg-[#34d399]/20 focus-visible:ring-offset-[#ffffff] dark:focus-visible:ring-offset-[#12181c]`
})

const discountText = computed(() => {
  if (!props.plan.original_price || props.plan.original_price <= 0) return ''
  const pct = Math.round((1 - props.plan.price / props.plan.original_price) * 100)
  return pct > 0 ? `-${pct}%` : ''
})

const rateDisplay = computed(() => {
  const rate = props.plan.rate_multiplier ?? 1
  return `×${Number(rate.toPrecision(10))}`
})

/** 折算日价（总价 ÷ 有效天数），便于横向比较不同周期的套餐；无法换算时不展示。 */
const perDayPrice = computed(() => {
  const days = planValidityDays(props.plan)
  if (!days || days <= 0) return ''
  const price = props.plan.price / days
  if (!Number.isFinite(price) || price <= 0) return ''
  return `${planCurrencySymbol.value}${price.toFixed(2)}`
})

/** 套餐卡片是否展示「倍率」行。当前按需求隐藏，改回 true 即可恢复。 */
const SHOW_RATE_MULTIPLIER: boolean = false

const appStore = useAppStore()

const hasPeakRate = computed(() => groupHasPeakRate(props.plan))

const peakRateDisplay = computed(() => {
  return formatPeakRateWindow(props.plan, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
})

interface MetaRow {
  label: string
  value: string
  tone?: 'default' | 'peak' | 'total'
}

/** 有效期内可用总额度文案；全部周期限额为空（无限制）时不展示。 */
const totalQuotaText = computed(() => {
  const total = planTotalQuotaUSD(props.plan)
  return total == null ? '' : formatQuotaUSD(total)
})

const metaRows = computed<MetaRow[]>(() => {
  const rows: MetaRow[] = []
  if (totalQuotaText.value) {
    rows.push({ label: t('payment.planCard.totalQuota'), value: totalQuotaText.value, tone: 'total' })
  }
  // 倍率行按需求隐藏；如需恢复，把下面的开关改为 true 即可。
  if (SHOW_RATE_MULTIPLIER) {
    rows.push({ label: t('payment.planCard.rate'), value: rateDisplay.value })
  }
  if (hasPeakRate.value) {
    rows.push({ label: t('payment.planCard.peakRate'), value: peakRateDisplay.value, tone: 'peak' })
  }
  const { daily_limit_usd, weekly_limit_usd, monthly_limit_usd } = props.plan
  if (daily_limit_usd != null) {
    rows.push({ label: t('payment.planCard.dailyLimit'), value: `$${daily_limit_usd}` })
  }
  if (weekly_limit_usd != null) {
    rows.push({ label: t('payment.planCard.weeklyLimit'), value: `$${weekly_limit_usd}` })
  }
  if (monthly_limit_usd != null) {
    rows.push({ label: t('payment.planCard.monthlyLimit'), value: `$${monthly_limit_usd}` })
  }
  if (daily_limit_usd == null && weekly_limit_usd == null && monthly_limit_usd == null) {
    rows.push({ label: t('payment.planCard.quota'), value: t('payment.planCard.unlimited') })
  }
  return rows
})

/** 紧凑卡片底部的限额胶囊：只展示已配置的周期，全部为空时显示「无限制」。 */
const limitChips = computed(() => {
  const rows: { label: string; value: string }[] = []
  const { daily_limit_usd, weekly_limit_usd, monthly_limit_usd } = props.plan
  if (daily_limit_usd != null) rows.push({ label: t('payment.planCard.dailyLimit'), value: `$${daily_limit_usd}` })
  if (weekly_limit_usd != null) rows.push({ label: t('payment.planCard.weeklyLimit'), value: `$${weekly_limit_usd}` })
  if (monthly_limit_usd != null) rows.push({ label: t('payment.planCard.monthlyLimit'), value: `$${monthly_limit_usd}` })
  if (rows.length === 0) rows.push({ label: t('payment.planCard.quota'), value: t('payment.planCard.unlimited') })
  return rows
})

/** 迷你密度下把权益行压成一行摘要，避免卡片被撑高。 */
const metaSummary = computed(() => metaRows.value.map(row => `${row.label} ${row.value}`).join(' · '))

/** 完整密度展示全部特性；紧凑/迷你密度不展示特性列表。 */
const visibleFeatures = computed(() => props.plan.features)

const MODEL_SCOPE_LABELS: Record<string, string> = {
  claude: 'Claude',
  gemini_text: 'Gemini',
  gemini_image: 'Imagen',
}

const modelScopeLabels = computed(() => {
  if (platform.value !== 'antigravity') return []
  const scopes = props.plan.supported_model_scopes
  if (!scopes?.length) return []
  return scopes.map(s => MODEL_SCOPE_LABELS[s] || s)
})

const validitySuffix = computed(() => planValiditySuffix(props.plan, t))
</script>
