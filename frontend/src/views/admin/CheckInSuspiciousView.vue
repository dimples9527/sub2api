<template>
  <AppLayout>
    <div class="mx-auto max-w-[1300px] space-y-6">
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
            {{ t('admin.checkInSuspicious.title') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
            {{ t('admin.checkInSuspicious.description') }}
          </p>
        </div>
        <button type="button" class="btn btn-secondary inline-flex items-center gap-2" :disabled="exporting" @click="exportCSV">
          <Icon name="download" size="sm" />
          {{ exporting ? t('admin.checkInSuspicious.exporting') : t('admin.checkInSuspicious.export') }}
        </button>
      </div>

      <div class="card p-4">
        <div class="flex flex-wrap items-end gap-3">
          <label class="w-full sm:w-40">
            <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInSuspicious.window') }}</span>
            <Select
              v-model="filters.window_days"
              :options="windowOptions"
              class="mt-1 w-full"
            />
          </label>
          <label class="w-full sm:w-36">
            <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInSuspicious.minCheckins') }}</span>
            <input v-model.number="filters.min_checkins" type="number" min="1" max="365" class="input mt-1 w-full" />
          </label>
          <label class="w-full sm:w-44">
            <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInSuspicious.rechargeState') }}</span>
            <Select v-model="filters.recharge_state" :options="stateOptions" class="mt-1 w-full" />
          </label>
          <button type="button" class="btn btn-primary" :disabled="loading" @click="load(1)">
            {{ t('common.search') }}
          </button>
        </div>
      </div>

      <div class="card overflow-hidden">
        <div class="overflow-x-auto">
          <table class="w-full min-w-[900px] text-left text-sm">
            <thead class="border-b border-gray-100 bg-gray-50 text-xs text-gray-500 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-400">
              <tr>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInSuspicious.columns.user') }}</th>
                <th class="px-4 py-3 font-medium text-right">{{ t('admin.checkInSuspicious.columns.recharged') }}</th>
                <th class="px-4 py-3 font-medium text-right">{{ t('admin.checkInSuspicious.columns.balance') }}</th>
                <th class="px-4 py-3 font-medium text-right">{{ t('admin.checkInSuspicious.columns.checkins') }}</th>
                <th class="px-4 py-3 font-medium text-right">{{ t('admin.checkInSuspicious.columns.streak') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInSuspicious.columns.lastCheckin') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInSuspicious.columns.lastRecharge') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('admin.checkInSuspicious.columns.state') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.checkInSuspicious.columns.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="item in items"
                :key="item.user_id"
                class="border-b border-gray-100 last:border-b-0 dark:border-dark-800"
              >
                <td class="px-4 py-3">
                  <p class="font-medium text-gray-900 dark:text-white">{{ item.email || item.username || `#${item.user_id}` }}</p>
                  <p v-if="item.email && item.username" class="text-xs text-gray-400">{{ item.username }}</p>
                </td>
                <td class="px-4 py-3 text-right tabular-nums">{{ money(item.total_recharged) }}</td>
                <td class="px-4 py-3 text-right tabular-nums">{{ money(item.balance) }}</td>
                <td class="px-4 py-3 text-right font-semibold tabular-nums text-primary-600 dark:text-primary-400">{{ item.checkins }}</td>
                <td class="px-4 py-3 text-right tabular-nums">{{ item.streak }}</td>
                <td class="px-4 py-3 tabular-nums text-gray-500 dark:text-dark-400">{{ item.last_checkin || '-' }}</td>
                <td class="px-4 py-3 tabular-nums text-gray-500 dark:text-dark-400">{{ item.last_recharge || '-' }}</td>
                <td class="px-4 py-3">
                  <span class="rounded-full px-2 py-0.5 text-xs font-medium" :class="stateClass(item.recharge_state)">
                    {{ stateLabel(item.recharge_state) }}
                  </span>
                </td>
                <td class="px-4 py-3 text-right">
                  <button
                    type="button"
                    class="btn btn-ghost btn-sm whitespace-nowrap"
                    @click="viewUserRecords(item)"
                  >
                    {{ t('admin.checkInSuspicious.viewRecords') }}
                  </button>
                </td>
              </tr>
              <tr v-if="!loading && items.length === 0">
                <td colspan="9" class="px-4 py-12 text-center text-sm text-gray-400">
                  {{ t('admin.checkInSuspicious.empty') }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="border-t border-gray-100 px-4 py-3 dark:border-dark-700">
          <Pagination
            :page="pagination.page"
            :total="pagination.total"
            :page-size="pagination.page_size"
            @update:page="load"
          />
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  exportSuspiciousCheckInUsers,
  getSuspiciousCheckInUsers,
  type SuspiciousCheckInQuery,
  type SuspiciousCheckInUser
} from '@/api/checkin'
import Select from '@/components/common/Select.vue'
import Pagination from '@/components/common/Pagination.vue'
import { Icon } from '@/components/icons'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()

const loading = ref(false)
const exporting = ref(false)
const items = ref<SuspiciousCheckInUser[]>([])
const pagination = reactive({ page: 1, page_size: 20, total: 0 })
const filters = reactive({
  window_days: 30,
  min_checkins: 25,
  recharge_state: 'all' as 'all' | 'never' | 'exhausted'
})

const windowOptions = [
  { value: 30, label: '30 ' + t('admin.checkInSuspicious.days') },
  { value: 60, label: '60 ' + t('admin.checkInSuspicious.days') },
  { value: 90, label: '90 ' + t('admin.checkInSuspicious.days') },
  { value: 180, label: '180 ' + t('admin.checkInSuspicious.days') }
]
const stateOptions = [
  { value: 'all', label: t('admin.checkInSuspicious.stateAll') },
  { value: 'never', label: t('admin.checkInSuspicious.stateNever') },
  { value: 'exhausted', label: t('admin.checkInSuspicious.stateExhausted') }
]

const money = (value: number) => `$${value.toFixed(2)}`

function query(page?: number): SuspiciousCheckInQuery {
  return {
    window_days: filters.window_days,
    min_checkins: filters.min_checkins,
    recharge_state: filters.recharge_state,
    page: page ?? pagination.page,
    page_size: pagination.page_size
  }
}

async function load(page?: number): Promise<void> {
  loading.value = true
  try {
    const data = await getSuspiciousCheckInUsers(query(page))
    items.value = data.items
    pagination.page = data.page
    pagination.page_size = data.page_size
    pagination.total = data.total
  } catch {
    appStore.showError(t('admin.checkInSuspicious.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function exportCSV(): Promise<void> {
  exporting.value = true
  try {
    const blob = await exportSuspiciousCheckInUsers({ ...query(), page: 1 })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `checkin-suspicious-${filters.window_days}d.csv`
    link.click()
    URL.revokeObjectURL(url)
    appStore.showSuccess(t('admin.checkInSuspicious.exportSuccess'))
  } catch {
    appStore.showError(t('admin.checkInSuspicious.exportFailed'))
  } finally {
    exporting.value = false
  }
}

function stateLabel(state: string): string {
  if (state === 'never') return t('admin.checkInSuspicious.stateNever')
  if (state === 'exhausted') return t('admin.checkInSuspicious.stateExhausted')
  return t('admin.checkInSuspicious.stateInactive')
}

function stateClass(state: string): string {
  if (state === 'never') return 'bg-rose-50 text-rose-600 dark:bg-rose-900/20 dark:text-rose-300'
  if (state === 'exhausted') return 'bg-amber-50 text-amber-600 dark:bg-amber-900/20 dark:text-amber-300'
  return 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-dark-300'
}

function viewUserRecords(item: SuspiciousCheckInUser): void {
  void router.push({
    path: '/admin/check-in-records',
    query: { user_id: String(item.user_id) }
  })
}

onMounted(() => load(1))
</script>
