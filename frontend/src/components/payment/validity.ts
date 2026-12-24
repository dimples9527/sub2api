import type { SubscriptionPlan } from '@/types/payment'

type TranslateFn = (key: string) => string

/**
 * 用户侧套餐有效期后缀（"$9.9 / 月"、"$9.9 / 30天"）。
 *
 * 管理端表单保存的单位是复数（days/weeks/months），而数据库默认值与部分
 * 历史数据是单数（day）。后端计费 psComputeValidityDays 对 week/weeks、
 * month/months 分别按 ×7、×30 天换算，其余一律按天。此前用户侧只匹配
 * 单数 'month'，管理端存的 'months' 永远落进默认分支，「1 个月」的套餐
 * 被显示成「1天」（#4607）；'weeks' 则会显示成周数的「N天」。
 *
 * 这里把单位归一化后与计费语义一一对应，保证用户看到的周期与实际
 * 生效周期一致。
 */
/**
 * 套餐折算成天数（week=7 天、month=30 天，其余按天），与后端 psComputeValidityDays 保持一致。
 * 供「折算日价」与「最划算套餐」判定共用，避免两处各写一份换算。
 */
export function planValidityDays(
  plan: Pick<SubscriptionPlan, 'validity_days' | 'validity_unit'>,
): number {
  const unit = String(plan.validity_unit || 'day').trim().toLowerCase()
  const base = unit.endsWith('s') ? unit.slice(0, -1) : unit
  const days = plan.validity_days
  if (base === 'week') return days * 7
  if (base === 'month') return days * 30
  return days
}

/** 有效期内最大可用总额度（USD）：日/周/月限额分别按有效期折算后取最小值，任一周期限额都会成为实际瓶颈。无限制或无法换算时返回 null。 */
export function planTotalQuotaUSD(
  plan: Pick<SubscriptionPlan, 'validity_days' | 'validity_unit' | 'daily_limit_usd' | 'weekly_limit_usd' | 'monthly_limit_usd'>,
): number | null {
  const days = planValidityDays(plan)
  if (!days || days <= 0) return null
  const caps: number[] = []
  const usable = (value: number | null | undefined): value is number =>
    typeof value === 'number' && Number.isFinite(value) && value >= 0
  if (usable(plan.daily_limit_usd)) caps.push(plan.daily_limit_usd * days)
  if (usable(plan.weekly_limit_usd)) caps.push(plan.weekly_limit_usd * (days / 7))
  if (usable(plan.monthly_limit_usd)) caps.push(plan.monthly_limit_usd * (days / 30))
  if (caps.length === 0) return null
  return Math.round(Math.min(...caps) * 100) / 100
}

/** 限额/总额度的 USD 展示：整数不带小数，其余保留两位。 */
export function formatQuotaUSD(value: number): string {
  const rounded = Math.round(value * 100) / 100
  return `$${Number.isInteger(rounded) ? rounded : rounded.toFixed(2)}`
}

export function planValiditySuffix(
  plan: Pick<SubscriptionPlan, 'validity_days' | 'validity_unit'>,
  t: TranslateFn,
): string {
  const unit = String(plan.validity_unit || 'day').trim().toLowerCase()
  const base = unit.endsWith('s') ? unit.slice(0, -1) : unit
  const days = plan.validity_days
  if (base === 'month') {
    return days === 1 ? t('payment.perMonth') : `${days}${t('payment.months')}`
  }
  if (base === 'week') {
    return `${days}${t('payment.weeks')}`
  }
  // 其余单位（含数据库默认的 day 与未知值）后端一律按天计费，展示保持一致。
  return `${days}${t('payment.days')}`
}
