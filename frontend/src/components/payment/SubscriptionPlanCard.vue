<template>
  <div
    :class="[
      'group relative flex flex-col overflow-hidden rounded-[20px]',
      'bg-gradient-to-br from-[#241c33] via-[#1c1629] to-[#191426] ring-1 ring-white/10',
      'dark:from-[#272039] dark:via-[#1f1830] dark:to-[#1b1528] dark:ring-white/10',
      'shadow-[0_2px_6px_rgba(24,16,38,0.22),0_30px_60px_-28px_rgba(24,16,38,0.68)]',
      'transition-[transform,box-shadow] duration-300 ease-out',
      'hover:-translate-y-1 hover:ring-white/20',
      'hover:shadow-[0_4px_12px_rgba(24,16,38,0.28),0_40px_80px_-30px_rgba(24,16,38,0.72)]',
      'motion-reduce:transition-none motion-reduce:hover:translate-y-0',
    ]"
  >
    <!-- 顶部暮紫→暖杏细线 -->
    <div
      class="absolute inset-x-0 top-0 h-[2px] opacity-90 transition-opacity duration-300 group-hover:opacity-100 motion-reduce:transition-none"
      :style="{ backgroundImage: palette.hairline }"
      aria-hidden="true"
    />

    <div class="relative flex flex-1 flex-col p-5 sm:p-6">
      <!-- Header: name + badge + price -->
      <div class="mb-4 flex items-start justify-between gap-3">
        <div class="min-w-0 flex-1">
          <h3
            :title="plan.name"
            class="h-12 min-w-0 break-words [overflow-wrap:anywhere] text-base font-bold leading-6 tracking-tight text-[#f6f2fa] line-clamp-2"
          >
            {{ plan.name }}
          </h3>
          <p v-if="plan.description" class="mt-1 text-xs leading-relaxed text-[#a298b6] line-clamp-2">
            {{ plan.description }}
          </p>
        </div>
        <div class="shrink-0 text-right">
          <div class="flex items-start justify-end gap-0.5">
            <span class="mt-[7px] text-[11px] font-semibold text-[#a298b6]">{{ planCurrencySymbol }}</span>
            <span class="text-[31px] font-bold leading-none tracking-tight tabular-nums text-[#fbf8fe]">{{ plan.price }}</span>
            <span v-if="plan.currency" class="mt-[7px] text-[10px] font-semibold uppercase tracking-wide text-[#a298b6]">{{ plan.currency }}</span>
          </div>
          <div class="mt-2 flex items-center justify-end gap-1.5">
            <span class="inline-flex shrink-0 items-center rounded-full bg-[#b9a7f2]/15 px-2 py-[3px] text-[11px] font-semibold text-[#cbbdf6]">
              {{ pLabel }}
            </span>
            <span class="text-[11px] text-[#a298b6]">/ {{ validitySuffix }}</span>
          </div>
          <div v-if="perDayPrice" class="mt-1 text-[11px] text-[#8d829f] tabular-nums">
            ≈ {{ perDayPrice }}{{ t('payment.planCard.perDaySuffix') }}
          </div>
          <div v-if="plan.original_price" class="mt-1.5 flex items-center justify-end gap-1.5">
            <span class="text-[11px] text-[#8d829f] line-through tabular-nums">{{ planCurrencySymbol }}{{ plan.original_price }}<template v-if="plan.currency"> {{ plan.currency }}</template></span>
            <span v-if="discountText" class="rounded-md bg-gradient-to-br from-[#ffc79a] to-[#ff9d63] px-1.5 py-[2px] text-[10px] font-extrabold tabular-nums text-[#2b1404]">{{ discountText }}</span>
          </div>
        </div>
      </div>

      <!-- 权益参数：细线分隔 -->
      <dl
        v-if="metaRows.length > 0 || modelScopeLabels.length > 0"
        class="mb-4 divide-y divide-white/[0.08] border-y border-white/[0.08]"
      >
        <div v-for="row in metaRows" :key="row.label" class="flex items-center justify-between gap-3 py-2.5">
          <dt class="shrink-0 text-[13px] text-[#a298b6]">{{ row.label }}</dt>
          <dd
            :class="[
              'text-right text-[13px] font-semibold tabular-nums',
              row.tone === 'peak' ? 'text-[#e9c7a5]' : 'text-[#eee9f6]',
            ]"
          >
            {{ row.value }}
          </dd>
        </div>
        <div v-if="modelScopeLabels.length > 0" class="flex items-center justify-between gap-3 py-2">
          <dt class="shrink-0 text-[13px] text-[#a298b6]">{{ t('payment.planCard.models') }}</dt>
          <dd class="flex flex-wrap justify-end gap-1">
            <span
              v-for="scope in modelScopeLabels"
              :key="scope"
              class="rounded-md bg-[#b9a7f2]/15 px-1.5 py-[2px] text-[11px] font-semibold text-[#cbbdf6]"
            >
              {{ scope }}
            </span>
          </dd>
        </div>
      </dl>

      <!-- Features list -->
      <div v-if="plan.features.length > 0" class="mb-5 space-y-2">
        <div v-for="feature in plan.features" :key="feature" class="flex items-start gap-2">
          <span
            class="mt-[1px] flex h-4 w-4 shrink-0 items-center justify-center rounded-[5px]"
            :style="{ backgroundColor: `color-mix(in srgb, ${palette.accent} 16%, transparent)` }"
          >
            <svg class="h-2.5 w-2.5" :style="{ color: palette.accent }" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="3.5" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M4.5 12.75l6 6 9-13.5" />
            </svg>
          </span>
          <span class="text-xs leading-5 text-[#c6bdd6]">{{ feature }}</span>
        </div>
      </div>

      <div class="flex-1" />

      <!-- Subscribe Button -->
      <button
        type="button"
        class="relative w-full overflow-hidden rounded-[13px] px-4 py-3 text-sm font-bold tracking-wide text-[#2b1404] transition-[filter,transform] duration-200 hover:brightness-[1.04] active:scale-[0.99] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#ffc79a]/80 focus-visible:ring-offset-2 focus-visible:ring-offset-[#1c1629] motion-reduce:transition-none motion-reduce:active:scale-100"
        :style="buttonStyle"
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
import { planValiditySuffix } from './validity'
import { currencySymbol } from '@/components/payment/currency'
import { platformLabel } from '@/utils/platformColors'

const props = defineProps<{ plan: SubscriptionPlan; activeSubscriptions?: UserSubscription[] }>()
const emit = defineEmits<{ select: [plan: SubscriptionPlan] }>()
const { t } = useI18n()

const platform = computed(() => props.plan.group_platform || '')
const isRenewal = computed(() =>
  props.activeSubscriptions?.some(s => s.group_id === props.plan.group_id && s.status === 'active') ?? false
)

/** 卡片配色：暮紫卡面 + 暖杏 CTA（Dusk Plum × Apricot）。换配色只改这几个值。 */
const palette = {
  ctaFrom: '#ffc79a',
  ctaTo: '#f2824f',
  /** 暖杏强调色：勾选图标、折扣角标底色 mix 源 */
  accent: '#ffb27a',
  /** 顶部细线：暮紫→暖杏双段渐变 */
  hairline: 'linear-gradient(90deg, transparent 0%, #b9a7f2 30%, #ffb27a 72%, transparent 100%)',
}

const pLabel = computed(() => platformLabel(platform.value))
const planCurrencySymbol = computed(() => currencySymbol(props.plan.currency || 'USD'))

const buttonStyle = computed(() => ({
  backgroundImage: `linear-gradient(135deg, ${palette.ctaFrom} 0%, ${palette.ctaTo} 100%)`,
  boxShadow: `0 10px 24px -12px ${palette.ctaTo}88, inset 0 1px 0 rgba(255,255,255,0.35)`,
}))

const discountText = computed(() => {
  if (!props.plan.original_price || props.plan.original_price <= 0) return ''
  const pct = Math.round((1 - props.plan.price / props.plan.original_price) * 100)
  return pct > 0 ? `-${pct}%` : ''
})

const rateDisplay = computed(() => {
  const rate = props.plan.rate_multiplier ?? 1
  return `×${Number(rate.toPrecision(10))}`
})

/** 有效天数：与后端 psComputeValidityDays 的换算保持一致（week=7 天，month=30 天，其余按天）。 */
const validityDays = computed(() => {
  const unit = String(props.plan.validity_unit || 'day').trim().toLowerCase()
  const base = unit.endsWith('s') ? unit.slice(0, -1) : unit
  const days = props.plan.validity_days
  if (base === 'week') return days * 7
  if (base === 'month') return days * 30
  return days
})

/** 折算日价（总价 ÷ 有效天数），便于横向比较不同周期的套餐；无法换算时不展示。 */
const perDayPrice = computed(() => {
  const days = validityDays.value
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
  tone?: 'default' | 'peak'
}

const metaRows = computed<MetaRow[]>(() => {
  const rows: MetaRow[] = []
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

const MODEL_SCOPE_LABELS: Record<string, string> = {
  claude: 'Claude',
  gemini_text: 'Gemini',
  gemini_image: 'Imagen',
}

const modelScopeLabels = computed(() => {
  if (platform.value !== 'antigravity') return []
  const scopes = props.plan.supported_model_scopes
  if (!scopes || scopes.length === 0) return []
  return scopes.map(s => MODEL_SCOPE_LABELS[s] || s)
})

const validitySuffix = computed(() => planValiditySuffix(props.plan, t))
</script>
