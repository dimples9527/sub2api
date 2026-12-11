<template>
  <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-7">
    <!-- Today Revenue -->
    <div class="card p-3">
      <div class="flex items-center gap-2.5">
        <div class="shrink-0 rounded-lg bg-green-100 p-1.5 dark:bg-green-900/30">
          <Icon name="dollar" size="md" class="text-green-600 dark:text-green-400" :stroke-width="2" />
        </div>
        <div class="min-w-0">
          <p class="truncate text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.todayRevenue') }}</p>
          <p class="whitespace-nowrap text-lg font-bold text-gray-900 dark:text-white">{{ formatCNY(sumAmounts(stats.today_amount)) }}</p>
          <p class="truncate text-xs text-gray-500 dark:text-gray-400">{{ stats.today_count }} {{ t('payment.admin.orders') }}</p>
        </div>
      </div>
    </div>

    <!-- Revenue in Range -->
    <div class="card p-3">
      <div class="flex items-center gap-2.5">
        <div class="shrink-0 rounded-lg bg-blue-100 p-1.5 dark:bg-blue-900/30">
          <Icon name="creditCard" size="md" class="text-blue-600 dark:text-blue-400" :stroke-width="2" />
        </div>
        <div class="min-w-0">
          <p class="truncate text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.revenueRange', { days }) }}</p>
          <p class="whitespace-nowrap text-lg font-bold text-gray-900 dark:text-white">{{ formatCNY(sumAmounts(stats.total_amount)) }}</p>
          <p class="truncate text-xs text-gray-500 dark:text-gray-400">{{ stats.total_count }} {{ t('payment.admin.orders') }}</p>
        </div>
      </div>
    </div>

    <!-- Today Orders -->
    <div class="card p-3">
      <div class="flex items-center gap-2.5">
        <div class="shrink-0 rounded-lg bg-purple-100 p-1.5 dark:bg-purple-900/30">
          <Icon name="chart" size="md" class="text-purple-600 dark:text-purple-400" :stroke-width="2" />
        </div>
        <div class="min-w-0">
          <p class="truncate text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.todayOrders') }}</p>
          <p class="text-lg font-bold text-gray-900 dark:text-white">{{ stats.today_count }}</p>
          <p class="truncate text-xs text-gray-500 dark:text-gray-400">{{ t('payment.admin.orders') }}</p>
        </div>
      </div>
    </div>

    <!-- Average Amount -->
    <div class="card p-3">
      <div class="flex items-center gap-2.5">
        <div class="shrink-0 rounded-lg bg-amber-100 p-1.5 dark:bg-amber-900/30">
          <Icon name="chart" size="md" class="text-amber-600 dark:text-amber-400" :stroke-width="2" />
        </div>
        <div class="min-w-0">
          <p class="truncate text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.avgAmount') }}</p>
          <p class="whitespace-nowrap text-lg font-bold text-gray-900 dark:text-white">{{ formatCNY(avgAmount) }}</p>
          <p class="truncate text-xs text-gray-500 dark:text-gray-400">{{ t('payment.admin.rangeScope', { days }) }}</p>
        </div>
      </div>
    </div>

    <!-- All-Time Revenue -->
    <div class="card p-3">
      <div class="flex items-center gap-2.5">
        <div class="shrink-0 rounded-lg bg-cyan-100 p-1.5 dark:bg-cyan-900/30">
          <Icon name="chartBar" size="md" class="text-cyan-600 dark:text-cyan-400" :stroke-width="2" />
        </div>
        <div class="min-w-0">
          <p class="truncate text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.allTimeRevenue') }}</p>
          <p class="whitespace-nowrap text-lg font-bold text-gray-900 dark:text-white">{{ formatCNY(sumAmounts(stats.all_time_amount)) }}</p>
          <p class="truncate text-xs text-gray-500 dark:text-gray-400">{{ t('payment.admin.allTimeScope') }}</p>
        </div>
      </div>
    </div>

    <!-- Total Recharge Bonus -->
    <div class="card p-3">
      <div class="flex items-center gap-2.5">
        <div class="shrink-0 rounded-lg bg-pink-100 p-1.5 dark:bg-pink-900/30">
          <Icon name="gift" size="md" class="text-pink-600 dark:text-pink-400" :stroke-width="2" />
        </div>
        <div class="min-w-0">
          <p class="truncate text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.bonusAmountTotal') }}</p>
          <p class="whitespace-nowrap text-lg font-bold text-gray-900 dark:text-white">{{ formatCNY(stats.bonus_amount_total || 0) }}</p>
          <p class="truncate text-xs text-gray-500 dark:text-gray-400">{{ t('payment.admin.allTimeScope') }}</p>
        </div>
      </div>
    </div>

    <!-- Total Referral Rebate -->
    <div class="card p-3">
      <div class="flex items-center gap-2.5">
        <div class="shrink-0 rounded-lg bg-indigo-100 p-1.5 dark:bg-indigo-900/30">
          <Icon name="users" size="md" class="text-indigo-600 dark:text-indigo-400" :stroke-width="2" />
        </div>
        <div class="min-w-0">
          <p class="truncate text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.affiliateRebateTotal') }}</p>
          <p class="whitespace-nowrap text-lg font-bold text-gray-900 dark:text-white">{{ formatCNY(stats.affiliate_rebate_total || 0) }}</p>
          <p class="truncate text-xs text-gray-500 dark:text-gray-400">{{ t('payment.admin.allTimeScope') }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { CurrencyAmounts, DashboardStats } from '@/types/payment'

const { t } = useI18n()

const props = defineProps<{
  stats: DashboardStats
  days: number
}>()

// 站点按 1:1 口径把各币种金额合并展示，统一以人民币呈现。
const avgAmount = computed(() => {
  if (props.stats.total_count <= 0) return 0
  return sumAmounts(props.stats.total_amount) / props.stats.total_count
})

function sumAmounts(amounts: CurrencyAmounts | undefined | null): number {
  return Object.values(amounts ?? {}).reduce((sum, amount) => sum + amount, 0)
}

function formatCNY(amount: number): string {
  return new Intl.NumberFormat(undefined, { style: 'currency', currency: 'CNY' }).format(amount)
}
</script>
