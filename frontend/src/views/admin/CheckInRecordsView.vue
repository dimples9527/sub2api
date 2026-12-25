<template>
  <AppLayout>
    <div class="w-full space-y-5">
      <!-- 页头与视图切换 -->
      <div class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
            {{ t('admin.checkInRecords.title') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
            {{ t('admin.checkInRecords.description') }}
          </p>
        </div>
        <div class="inline-flex shrink-0 rounded-xl border border-gray-200 bg-gray-50 p-1 dark:border-dark-700 dark:bg-dark-900">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            type="button"
            class="rounded-lg px-4 py-2 text-sm font-medium transition-colors"
            :class="
              activeTab === tab.key
                ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                : 'text-gray-500 hover:text-gray-700 dark:text-dark-400 dark:hover:text-gray-200'
            "
            @click="switchTab(tab.key)"
          >
            {{ tab.label }}
          </button>
        </div>
      </div>

      <!-- 指定用户筛选提示（从可疑签到名单跳转时展示） -->
      <div
        v-if="filters.user_id > 0"
        class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-primary-200 bg-primary-50/70 px-4 py-3 text-sm text-primary-700 dark:border-primary-900/50 dark:bg-primary-900/20 dark:text-primary-300"
      >
        <span class="flex items-center gap-2">
          <Icon name="user" size="sm" />
          {{ t('admin.checkInRecords.userFilter', { user: activeUserLabel }) }}
        </span>
        <button type="button" class="btn btn-ghost btn-sm" @click="clearUserFilter">
          {{ t('admin.checkInRecords.clearUserFilter') }}
        </button>
      </div>

      <!-- 筛选区 -->
      <div class="card p-4">
        <div class="flex flex-wrap items-end gap-3">
          <label class="w-full sm:w-72">
            <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInRecords.keyword') }}</span>
            <div class="mt-1">
              <Input
                v-model="filters.keyword"
                :placeholder="t('admin.checkInRecords.keywordPlaceholder')"
                @enter="applyFilters"
              >
                <template #prefix>
                  <Icon name="search" size="sm" />
                </template>
              </Input>
            </div>
          </label>
          <label class="w-full sm:w-40">
            <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInRecords.dateFrom') }}</span>
            <input v-model="filters.date_from" type="date" class="input mt-1 w-full" />
          </label>
          <label class="w-full sm:w-40">
            <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInRecords.dateTo') }}</span>
            <input v-model="filters.date_to" type="date" class="input mt-1 w-full" />
          </label>
          <label v-if="activeTab === 'records'" class="w-full sm:w-40">
            <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInRecords.makeupFilter') }}</span>
            <Select v-model="filters.is_makeup" :options="makeupOptions" class="mt-1 w-full" />
          </label>
          <label v-else-if="activeTab === 'ledger'" class="w-full sm:w-40">
            <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInRecords.kindFilter') }}</span>
            <Select v-model="filters.kind" :options="kindOptions" class="mt-1 w-full" />
          </label>
          <button type="button" class="btn btn-primary" :disabled="loading" @click="applyFilters">
            {{ t('admin.checkInRecords.search') }}
          </button>
          <button type="button" class="btn btn-secondary" :disabled="loading" @click="resetFilters">
            {{ t('admin.checkInRecords.reset') }}
          </button>
        </div>
      </div>

      <!-- 列表卡片 -->
      <div class="card overflow-hidden">
        <div
          class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-100 px-4 py-3 text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400"
        >
          <span>{{ activeHint }}</span>
          <span class="tabular-nums">{{ t('admin.checkInRecords.totalCount', { total: pagination.total }) }}</span>
        </div>

        <div class="overflow-x-auto">
          <!-- 签到记录 -->
          <table v-if="activeTab === 'records'" class="w-full min-w-[1400px] text-left text-sm">
            <thead
              class="border-b border-gray-100 bg-gray-50 text-xs text-gray-500 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-400"
            >
              <tr>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInRecords.columns.user') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInRecords.columns.checkinDate') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.basePoints') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.drawReward') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.dayTotalPoints') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.pointsBefore') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.pointsAfter') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.reward') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInRecords.columns.makeup') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.multiplier') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInRecords.columns.createdAt') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="loading">
                <td colspan="11" class="px-4 py-12 text-center text-sm text-gray-400">
                  {{ t('common.loading') }}
                </td>
              </tr>
              <template v-else-if="records.length > 0">
                <tr
                  v-for="row in records"
                  :key="row.id"
                  class="border-b border-gray-100 last:border-b-0 dark:border-dark-800"
                >
                  <td class="px-4 py-3">
                    <p class="font-medium text-gray-900 dark:text-white">
                      {{ row.email || row.username || `#${row.user_id}` }}
                    </p>
                    <p class="mt-0.5 flex items-center gap-1.5 text-xs text-gray-400 dark:text-dark-500">
                      <span class="font-mono">#{{ row.user_id }}</span>
                      <span v-if="row.email && row.username">· {{ row.username }}</span>
                    </p>
                  </td>
                  <td class="whitespace-nowrap px-4 py-3 tabular-nums text-gray-700 dark:text-gray-300">
                    {{ row.checkin_date || noValue }}
                  </td>
                  <td class="px-4 py-3 text-right tabular-nums text-primary-600 dark:text-primary-400">
                    {{ row.points_awarded > 0 ? `+${row.points_awarded}` : '0' }}
                  </td>
                  <td class="px-4 py-3 text-right tabular-nums">
                    <span v-if="row.lucky_points > 0" class="font-medium text-amber-600 dark:text-amber-400">
                      +{{ row.lucky_points }}
                    </span>
                    <span v-else class="text-gray-400 dark:text-dark-500">{{ noValue }}</span>
                  </td>
                  <td class="px-4 py-3 text-right font-semibold tabular-nums text-primary-600 dark:text-primary-400">
                    {{ row.total_points > 0 ? `+${row.total_points}` : '0' }}
                  </td>
                  <td class="px-4 py-3 text-right tabular-nums text-gray-700 dark:text-gray-300">
                    {{ row.points_before ?? noValue }}
                  </td>
                  <td class="px-4 py-3 text-right tabular-nums text-gray-700 dark:text-gray-300">
                    {{ row.points_after ?? noValue }}
                  </td>
                  <td class="px-4 py-3 text-right tabular-nums text-gray-600 dark:text-gray-300">
                    {{ row.reward > 0 ? money(row.reward) : noValue }}
                  </td>
                  <td class="px-4 py-3">
                    <span
                      class="rounded-full px-2 py-0.5 text-xs font-medium"
                      :class="
                        row.is_makeup
                          ? 'bg-amber-50 text-amber-600 dark:bg-amber-900/20 dark:text-amber-300'
                          : 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-dark-300'
                      "
                    >
                      {{ row.is_makeup ? t('admin.checkInRecords.makeupBadge') : t('admin.checkInRecords.normalBadge') }}
                    </span>
                  </td>
                  <td class="px-4 py-3 text-right tabular-nums">
                    <span
                      v-if="row.bonus_multiplier && row.bonus_multiplier > 1"
                      class="rounded-full bg-amber-50 px-2 py-0.5 text-xs font-semibold text-amber-600 dark:bg-amber-900/20 dark:text-amber-300"
                    >
                      ×{{ row.bonus_multiplier.toFixed(2) }}
                    </span>
                    <span v-else class="text-gray-400 dark:text-dark-500">{{ noValue }}</span>
                  </td>
                  <td class="whitespace-nowrap px-4 py-3 tabular-nums text-gray-500 dark:text-dark-400">
                    {{ row.created_at || noValue }}
                  </td>
                </tr>
              </template>
              <tr v-else>
                <td colspan="11" class="px-4 py-12 text-center text-sm text-gray-400">
                  {{ t('admin.checkInRecords.empty') }}
                </td>
              </tr>
            </tbody>
          </table>

          <!-- 积分流水 -->
          <table v-else-if="activeTab === 'ledger'" class="w-full min-w-[1040px] text-left text-sm">
            <thead
              class="border-b border-gray-100 bg-gray-50 text-xs text-gray-500 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-400"
            >
              <tr>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInRecords.columns.user') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInRecords.columns.kind') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.delta') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.balanceAfter') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInRecords.columns.ref') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.amount') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInRecords.columns.createdAt') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="loading">
                <td colspan="7" class="px-4 py-12 text-center text-sm text-gray-400">
                  {{ t('common.loading') }}
                </td>
              </tr>
              <template v-else-if="ledger.length > 0">
                <tr
                  v-for="row in ledger"
                  :key="row.id"
                  class="border-b border-gray-100 last:border-b-0 dark:border-dark-800"
                >
                  <td class="px-4 py-3">
                    <p class="font-medium text-gray-900 dark:text-white">
                      {{ row.email || row.username || `#${row.user_id}` }}
                    </p>
                    <p class="mt-0.5 flex items-center gap-1.5 text-xs text-gray-400 dark:text-dark-500">
                      <span class="font-mono">#{{ row.user_id }}</span>
                      <span v-if="row.email && row.username">· {{ row.username }}</span>
                    </p>
                  </td>
                  <td class="px-4 py-3">
                    <span class="rounded-full px-2 py-0.5 text-xs font-medium" :class="kindClass(row.kind)">
                      {{ kindLabel(row.kind) }}
                    </span>
                  </td>
                  <td
                    class="px-4 py-3 text-right font-semibold tabular-nums"
                    :class="deltaClass(row.delta)"
                  >
                    {{ formatDelta(row.delta) }}
                  </td>
                  <td class="px-4 py-3 text-right tabular-nums text-gray-700 dark:text-gray-300">
                    {{ row.balance_after }}
                  </td>
                  <td class="px-4 py-3">
                    <span
                      v-if="row.ref"
                      class="inline-block max-w-56 truncate rounded-md bg-gray-100 px-2 py-0.5 font-mono text-xs text-gray-600 dark:bg-dark-800 dark:text-dark-300"
                      :title="row.ref"
                    >
                      {{ row.ref }}
                    </span>
                    <span v-else class="text-gray-400 dark:text-dark-500">{{ noValue }}</span>
                  </td>
                  <td class="px-4 py-3 text-right tabular-nums text-gray-700 dark:text-gray-300">
                    {{ row.amount > 0 ? money(row.amount) : noValue }}
                  </td>
                  <td class="whitespace-nowrap px-4 py-3 tabular-nums text-gray-500 dark:text-dark-400">
                    {{ row.created_at || noValue }}
                  </td>
                </tr>
              </template>
              <tr v-else>
                <td colspan="7" class="px-4 py-12 text-center text-sm text-gray-400">
                  {{ t('admin.checkInRecords.empty') }}
                </td>
              </tr>
            </tbody>
          </table>

          <!-- 积分组成 -->
          <table v-else class="w-full min-w-[1120px] text-left text-sm">
            <thead
              class="border-b border-gray-100 bg-gray-50 text-xs text-gray-500 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-400"
            >
              <tr>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInRecords.columns.user') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInRecords.columns.date') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.checkinPoints') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.luckyPoints') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.fullMonthPoints') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.makeupPoints') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.redeemPoints') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInRecords.columns.netPoints') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="loading">
                <td colspan="8" class="px-4 py-12 text-center text-sm text-gray-400">
                  {{ t('common.loading') }}
                </td>
              </tr>
              <template v-else-if="composition.length > 0">
                <tr
                  v-for="row in composition"
                  :key="`${row.user_id}-${row.date}`"
                  class="border-b border-gray-100 last:border-b-0 dark:border-dark-800"
                >
                  <td class="px-4 py-3">
                    <p class="font-medium text-gray-900 dark:text-white">
                      {{ row.email || row.username || `#${row.user_id}` }}
                    </p>
                    <p class="mt-0.5 flex items-center gap-1.5 text-xs text-gray-400 dark:text-dark-500">
                      <span class="font-mono">#{{ row.user_id }}</span>
                      <span v-if="row.email && row.username">· {{ row.username }}</span>
                    </p>
                  </td>
                  <td class="whitespace-nowrap px-4 py-3 tabular-nums text-gray-700 dark:text-gray-300">
                    {{ row.date || noValue }}
                  </td>
                  <td class="px-4 py-3 text-right tabular-nums" :class="deltaClass(row.checkin_points)">
                    {{ compositionCell(row.checkin_points) }}
                  </td>
                  <td class="px-4 py-3 text-right tabular-nums" :class="deltaClass(row.lucky_points)">
                    {{ compositionCell(row.lucky_points) }}
                  </td>
                  <td class="px-4 py-3 text-right tabular-nums" :class="deltaClass(row.full_month_points)">
                    {{ compositionCell(row.full_month_points) }}
                  </td>
                  <td class="px-4 py-3 text-right tabular-nums" :class="deltaClass(row.makeup_points)">
                    {{ compositionCell(row.makeup_points) }}
                  </td>
                  <td class="px-4 py-3 text-right tabular-nums" :class="deltaClass(row.redeem_points)">
                    {{ compositionCell(row.redeem_points) }}
                  </td>
                  <td
                    class="px-4 py-3 text-right font-semibold tabular-nums"
                    :class="deltaClass(row.net_points)"
                  >
                    {{ compositionCell(row.net_points) }}
                  </td>
                </tr>
              </template>
              <tr v-else>
                <td colspan="8" class="px-4 py-12 text-center text-sm text-gray-400">
                  {{ t('admin.checkInRecords.empty') }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-if="pagination.total > 0" class="border-t border-gray-100 dark:border-dark-700">
          <Pagination
            :page="pagination.page"
            :total="pagination.total"
            :page-size="pagination.page_size"
            @update:page="handlePageChange"
            @update:pageSize="handlePageSizeChange"
          />
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import {
  getAdminCheckInPointsComposition,
  getAdminCheckInPointsLedger,
  getAdminCheckInRecords,
  type AdminCheckInCompositionItem,
  type AdminCheckInLedgerEntry,
  type AdminCheckInLedgerQuery,
  type AdminCheckInRecord,
  type AdminCheckInRecordQuery
} from '@/api/checkin'
import AppLayout from '@/components/layout/AppLayout.vue'
import Input from '@/components/common/Input.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import { Icon } from '@/components/icons'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

type TabKey = 'records' | 'ledger' | 'composition'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()

const activeTab = ref<TabKey>('records')
const loading = ref(false)
const records = ref<AdminCheckInRecord[]>([])
const ledger = ref<AdminCheckInLedgerEntry[]>([])
const composition = ref<AdminCheckInCompositionItem[]>([])
const pagination = reactive({ page: 1, page_size: 20, total: 0 })
const filters = reactive({
  keyword: '',
  user_id: 0,
  date_from: '',
  date_to: '',
  is_makeup: 'all' as 'all' | 'yes' | 'no',
  kind: 'all' as 'all' | 'checkin' | 'lucky' | 'full_month' | 'makeup' | 'redeem'
})

const tabs = computed(() => [
  { key: 'records' as const, label: t('admin.checkInRecords.tabs.records') },
  { key: 'ledger' as const, label: t('admin.checkInRecords.tabs.ledger') },
  { key: 'composition' as const, label: t('admin.checkInRecords.tabs.composition') }
])

const makeupOptions = computed(() => [
  { value: 'all', label: t('admin.checkInRecords.all') },
  { value: 'no', label: t('admin.checkInRecords.normalOnly') },
  { value: 'yes', label: t('admin.checkInRecords.makeupOnly') }
])

const kindOptions = computed(() => [
  { value: 'all', label: t('admin.checkInRecords.all') },
  { value: 'checkin', label: t('admin.checkInRecords.kindCheckin') },
  { value: 'lucky', label: t('admin.checkInRecords.kindLucky') },
  { value: 'full_month', label: t('admin.checkInRecords.kindFullMonth') },
  { value: 'makeup', label: t('admin.checkInRecords.kindMakeup') },
  { value: 'redeem', label: t('admin.checkInRecords.kindRedeem') }
])

const noValue = computed(() => t('admin.checkInRecords.noValue'))

const activeHint = computed(() => {
  if (activeTab.value === 'records') return t('admin.checkInRecords.recordsHint')
  if (activeTab.value === 'ledger') return t('admin.checkInRecords.ledgerHint')
  return t('admin.checkInRecords.compositionHint')
})

const activeUserLabel = computed(() => {
  let first: { email: string; username: string } | undefined
  if (activeTab.value === 'records') first = records.value[0]
  else if (activeTab.value === 'ledger') first = ledger.value[0]
  else first = composition.value[0]
  const name = first ? first.email || first.username : ''
  return name ? `#${filters.user_id} · ${name}` : `#${filters.user_id}`
})

function initFromRoute(): void {
  const rawUserId = Array.isArray(route.query.user_id) ? route.query.user_id[0] : route.query.user_id
  const parsedId = Number(rawUserId)
  if (Number.isInteger(parsedId) && parsedId > 0) {
    filters.user_id = parsedId
  }
  const rawKeyword = Array.isArray(route.query.keyword) ? route.query.keyword[0] : route.query.keyword
  if (typeof rawKeyword === 'string') {
    filters.keyword = rawKeyword
  }
  const rawTab = Array.isArray(route.query.tab) ? route.query.tab[0] : route.query.tab
  if (rawTab === 'ledger' || rawTab === 'composition') {
    activeTab.value = rawTab
  }
}

function buildQuery(): AdminCheckInRecordQuery & AdminCheckInLedgerQuery {
  const query: AdminCheckInRecordQuery & AdminCheckInLedgerQuery = {
    page: pagination.page,
    page_size: pagination.page_size,
    keyword: filters.keyword.trim() || undefined,
    user_id: filters.user_id > 0 ? filters.user_id : undefined,
    date_from: filters.date_from || undefined,
    date_to: filters.date_to || undefined
  }
  if (activeTab.value === 'records') {
    query.is_makeup = filters.is_makeup
  } else if (activeTab.value === 'ledger') {
    query.kind = filters.kind
  }
  return query
}

async function load(page?: number): Promise<void> {
  if (typeof page === 'number') {
    pagination.page = page
  }
  loading.value = true
  try {
    if (activeTab.value === 'records') {
      const data = await getAdminCheckInRecords(buildQuery())
      records.value = data.items || []
      pagination.page = data.page
      pagination.page_size = data.page_size
      pagination.total = data.total
    } else if (activeTab.value === 'ledger') {
      const data = await getAdminCheckInPointsLedger(buildQuery())
      ledger.value = data.items || []
      pagination.page = data.page
      pagination.page_size = data.page_size
      pagination.total = data.total
    } else {
      const data = await getAdminCheckInPointsComposition(buildQuery())
      composition.value = data.items || []
      pagination.page = data.page
      pagination.page_size = data.page_size
      pagination.total = data.total
    }
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.checkInRecords.loadFailed')))
  } finally {
    loading.value = false
  }
}

function applyFilters(): void {
  void load(1)
}

function resetFilters(): void {
  filters.keyword = ''
  filters.user_id = 0
  filters.date_from = ''
  filters.date_to = ''
  filters.is_makeup = 'all'
  filters.kind = 'all'
  if (Object.keys(route.query).length > 0) {
    void router.replace({ path: route.path, query: {} })
  }
  void load(1)
}

function clearUserFilter(): void {
  filters.user_id = 0
  if (Object.keys(route.query).length > 0) {
    void router.replace({ path: route.path, query: {} })
  }
  void load(1)
}

function switchTab(tab: TabKey): void {
  if (activeTab.value === tab) return
  activeTab.value = tab
  pagination.page = 1
  pagination.total = 0
  void load(1)
}

function handlePageChange(page: number): void {
  void load(page)
}

function handlePageSizeChange(size: number): void {
  pagination.page_size = size
  void load(1)
}

function money(value: number): string {
  return `$${value.toFixed(2)}`
}

function formatDelta(delta: number): string {
  return delta > 0 ? `+${delta}` : String(delta)
}

function compositionCell(value: number): string {
  return value === 0 ? noValue.value : formatDelta(value)
}

function deltaClass(value: number): string {
  if (value > 0) return 'text-emerald-600 dark:text-emerald-400'
  if (value < 0) return 'text-rose-600 dark:text-rose-400'
  return 'text-gray-500 dark:text-dark-400'
}

const kindLabelKey: Record<string, string> = {
  checkin: 'checkinBadge',
  lucky: 'luckyBadge',
  full_month: 'fullMonthBadge',
  makeup: 'makeupCostBadge',
  redeem: 'redeemBadge'
}

function kindLabel(kind: string): string {
  const key = kindLabelKey[kind]
  return key ? t(`admin.checkInRecords.${key}`) : kind || noValue.value
}

const kindClassKey: Record<string, string> = {
  checkin: 'bg-emerald-50 text-emerald-600 dark:bg-emerald-900/20 dark:text-emerald-300',
  lucky: 'bg-violet-50 text-violet-600 dark:bg-violet-900/20 dark:text-violet-300',
  full_month: 'bg-amber-50 text-amber-600 dark:bg-amber-900/20 dark:text-amber-300',
  makeup: 'bg-orange-50 text-orange-600 dark:bg-orange-900/20 dark:text-orange-300',
  redeem: 'bg-sky-50 text-sky-600 dark:bg-sky-900/20 dark:text-sky-300'
}

function kindClass(kind: string): string {
  return kindClassKey[kind] || 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-dark-300'
}

onMounted(() => {
  initFromRoute()
  void load(1)
})
</script>
