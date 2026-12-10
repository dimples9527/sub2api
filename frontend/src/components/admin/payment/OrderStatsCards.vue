<template>
  <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
    <!-- Today Revenue -->
    <div class="card p-4">
      <div class="flex items-center gap-3">
        <div class="rounded-lg bg-green-100 p-2 dark:bg-green-900/30">
          <Icon name="dollar" size="md" class="text-green-600 dark:text-green-400" :stroke-width="2" />
        </div>
        <div>
          <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.todayRevenue') }}</p>
          <p v-for="[currency, amount] in sortedAmounts(stats.today_amount)" :key="currency" class="text-xl font-bold text-gray-900 dark:text-white">
            {{ formatMoney(currency, amount) }}
          </p>
          <p class="text-xs text-gray-500 dark:text-gray-400">
            {{ stats.today_count }} {{ t('payment.admin.orders') }}
          </p>
        </div>
      </div>
    </div>

    <!-- Total Revenue -->
    <div class="card p-4">
      <div class="flex items-center gap-3">
        <div class="rounded-lg bg-blue-100 p-2 dark:bg-blue-900/30">
          <Icon name="creditCard" size="md" class="text-blue-600 dark:text-blue-400" :stroke-width="2" />
        </div>
        <div>
          <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.revenueRange', { days }) }}</p>
          <p v-for="[currency, amount] in sortedAmounts(stats.total_amount)" :key="currency" class="text-xl font-bold text-gray-900 dark:text-white">
            {{ formatMoney(currency, amount) }}
          </p>
          <p class="text-xs text-gray-500 dark:text-gray-400">
            {{ stats.total_count }} {{ t('payment.admin.orders') }}
          </p>
        </div>
      </div>
    </div>

    <!-- Today Orders -->
    <div class="card p-4">
      <div class="flex items-center gap-3">
        <div class="rounded-lg bg-purple-100 p-2 dark:bg-purple-900/30">
          <Icon name="chart" size="md" class="text-purple-600 dark:text-purple-400" :stroke-width="2" />
        </div>
        <div>
          <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.todayOrders') }}</p>
          <p class="text-xl font-bold text-gray-900 dark:text-white">{{ stats.today_count }}</p>
        </div>
      </div>
    </div>

    <!-- Average Amount -->
    <div class="card p-4">
      <div class="flex items-center gap-3">
        <div class="rounded-lg bg-amber-100 p-2 dark:bg-amber-900/30">
          <Icon name="chart" size="md" class="text-amber-600 dark:text-amber-400" :stroke-width="2" />
        </div>
        <div>
          <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.avgAmount') }}</p>
          <p v-for="[currency, amount] in sortedAmounts(stats.avg_amount)" :key="currency" class="text-xl font-bold text-gray-900 dark:text-white">
            {{ formatMoney(currency, amount) }}
          </p>
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('payment.admin.rangeScope', { days }) }}</p>
        </div>
      </div>
    </div>

    <!-- All-Time Revenue -->
    <div class="card p-4">
      <div class="flex items-center gap-3">
        <div class="rounded-lg bg-cyan-100 p-2 dark:bg-cyan-900/30">
          <Icon name="chartBar" size="md" class="text-cyan-600 dark:text-cyan-400" :stroke-width="2" />
        </div>
        <div>
          <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.allTimeRevenue') }}</p>
          <p v-if="!allTimeAmounts.length" class="text-xl font-bold text-gray-900 dark:text-white">
            {{ formatMoney('USD', 0) }}
          </p>
          <p v-for="[currency, amount] in allTimeAmounts" :key="currency" class="text-xl font-bold text-gray-900 dark:text-white">
            {{ formatMoney(currency, amount) }}
          </p>
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('payment.admin.allTimeScope') }}</p>
        </div>
      </div>
    </div>

    <!-- Total Recharge Bonus -->
    <div class="card p-4">
      <div class="flex items-center gap-3">
        <div class="rounded-lg bg-pink-100 p-2 dark:bg-pink-900/30">
          <Icon name="gift" size="md" class="text-pink-600 dark:text-pink-400" :stroke-width="2" />
        </div>
        <div>
          <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.bonusAmountTotal') }}</p>
          <p class="text-xl font-bold text-gray-900 dark:text-white">{{ formatMoney('USD', stats.bonus_amount_total || 0) }}</p>
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('payment.admin.allTimeScope') }}</p>
        </div>
      </div>
    </div>

    <!-- Total Referral Rebate -->
    <div class="card p-4">
      <div class="flex items-center gap-3">
        <div class="rounded-lg bg-indigo-100 p-2 dark:bg-indigo-900/30">
          <Icon name="users" size="md" class="text-indigo-600 dark:text-indigo-400" :stroke-width="2" />
        </div>
        <div>
          <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('payment.admin.affiliateRebateTotal') }}</p>
          <p class="text-xl font-bold text-gray-900 dark:text-white">{{ formatMoney('USD', stats.affiliate_rebate_total || 0) }}</p>
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('payment.admin.allTimeScope') }}</p>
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

// 全量收入可能为空（无历史订单）或后端未返回该字段，统一兜底为空对象。
const allTimeAmounts = computed<[string, number][]>(() => sortedAmounts(props.stats.all_time_amount))

function sortedAmounts(amounts: CurrencyAmounts | undefined | null): [string, number][] {
  return Object.entries(amounts ?? {}).sort(([left], [right]) => left.localeCompare(right))
}

function formatMoney(currency: string, amount: number): string {
  return new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(amount)
}
</script>
