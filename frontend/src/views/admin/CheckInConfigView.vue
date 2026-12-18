<template>
  <AppLayout>
    <div class="mx-auto max-w-[1300px] space-y-6">
      <div class="card p-6">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
              {{ t('admin.checkInConfig.title') }}
            </h2>
            <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
              {{ t('admin.checkInConfig.description') }}
            </p>
          </div>
          <button class="btn btn-primary" :disabled="saving" @click="saveConfig">
            {{ saving ? t('admin.checkInConfig.saving') : t('admin.checkInConfig.save') }}
          </button>
        </div>

        <div v-if="loading" class="py-12 text-center text-sm text-gray-500 dark:text-dark-400">
          {{ t('common.loading') }}
        </div>

        <template v-else>
          <div class="mt-6 rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-900">
            <p class="text-sm font-medium text-gray-700 dark:text-gray-300">
              {{ t('admin.checkInConfig.dailyPointsRange') }}
            </p>
            <div class="mt-2 flex flex-wrap items-end gap-3">
              <label class="block">
                <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInConfig.dailyPointsMin') }}</span>
                <input v-model.number="config.daily_points_min" type="number" min="0" max="100000" step="1" class="input mt-1 w-32" />
              </label>
              <span class="pb-2 text-sm text-gray-500">—</span>
              <label class="block">
                <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInConfig.dailyPointsMax') }}</span>
                <input v-model.number="config.daily_points_max" type="number" min="0" max="100000" step="1" class="input mt-1 w-32" />
              </label>
              <span class="pb-2 text-sm text-gray-500">{{ t('checkin.unit.points') }}</span>
            </div>
          </div>

          <div class="mt-6 space-y-3">
            <div
              v-for="(tier, index) in config.tiers"
              :key="index"
              class="rounded-xl border border-gray-200 p-4 dark:border-dark-700"
            >
              <div class="mb-3 flex items-center justify-between">
                <span class="text-sm font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.checkInConfig.tier') }} {{ index + 1 }}
                </span>
                <button type="button" class="text-sm text-red-500 hover:text-red-600" @click="removeTier(index)">
                  {{ t('admin.checkInConfig.remove') }}
                </button>
              </div>
              <div class="grid gap-3 sm:grid-cols-2">
                <label class="block">
                  <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInConfig.day') }}</span>
                  <input v-model.number="tier.day" type="number" min="1" max="3650" class="input mt-1 w-full" />
                </label>
                <label class="block">
                  <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInConfig.points') }}</span>
                  <input v-model.number="tier.points" type="number" min="0" max="10000000" step="1" class="input mt-1 w-full" />
                </label>
                <label class="block">
                  <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInConfig.labelZh') }}</span>
                  <input v-model="tier.label_zh" type="text" class="input mt-1 w-full" />
                </label>
                <label class="block">
                  <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInConfig.labelEn') }}</span>
                  <input v-model="tier.label_en" type="text" class="input mt-1 w-full" />
                </label>
              </div>
            </div>
          </div>

          <button type="button" class="btn btn-secondary mt-4" :disabled="config.tiers.length >= 10" @click="addTier">
            {{ t('admin.checkInConfig.addTier') }}
          </button>

          <div class="mt-6 rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-900">
            <p class="text-sm font-medium text-gray-700 dark:text-gray-300">
              {{ t('admin.checkInConfig.exchangeTitle') }}
            </p>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              {{ t('admin.checkInConfig.exchangeHint') }}
            </p>
            <div class="mt-3 grid gap-3 sm:grid-cols-3">
              <label class="block">
                <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInConfig.pointsPerUnit') }}</span>
                <input v-model.number="config.exchange.points_per_unit" type="number" min="1" max="1000000" step="1" class="input mt-1 w-full" />
              </label>
              <label class="block">
                <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInConfig.minRedeem') }}</span>
                <input v-model.number="config.exchange.min_redeem_points" type="number" min="1" max="10000000" step="1" class="input mt-1 w-full" />
              </label>
              <label class="block">
                <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInConfig.stepPoints') }}</span>
                <input v-model.number="config.exchange.step_points" type="number" min="1" max="100000" step="1" class="input mt-1 w-full" />
              </label>
            </div>
          </div>

          <p class="mt-6 text-xs leading-relaxed text-gray-400 dark:text-dark-500">
            {{ t('admin.checkInConfig.hint') }}
          </p>
        </template>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getCheckInConfig, updateCheckInConfig, type CheckInConfig } from '@/api/checkin'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(true)
const saving = ref(false)
const config = reactive<CheckInConfig>({
  daily_points_min: 50,
  daily_points_max: 100,
  tiers: [],
  exchange: {
    points_per_unit: 1000,
    min_redeem_points: 100,
    step_points: 100
  }
})

function addTier(): void {
  const maxDay = config.tiers.reduce((max, tier) => Math.max(max, tier.day), 0)
  config.tiers.push({ day: maxDay + 1, points: 100, label_zh: '', label_en: '' })
}

function removeTier(index: number): void {
  config.tiers.splice(index, 1)
}

function applyConfig(data: CheckInConfig): void {
  config.daily_points_min = data.daily_points_min
  config.daily_points_max = data.daily_points_max
  config.tiers = (data.tiers ?? []).map((tier) => ({ ...tier }))
  config.exchange = { ...config.exchange, ...(data.exchange ?? {}) }
}

async function loadConfig(): Promise<void> {
  loading.value = true
  try {
    applyConfig(await getCheckInConfig())
  } catch {
    appStore.showError(t('admin.checkInConfig.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function saveConfig(): Promise<void> {
  saving.value = true
  try {
    const data = await updateCheckInConfig({
      daily_points_min: Number(config.daily_points_min),
      daily_points_max: Number(config.daily_points_max),
      tiers: config.tiers.map((tier) => ({
        day: Number(tier.day),
        points: Number(tier.points),
        label_zh: tier.label_zh,
        label_en: tier.label_en
      })),
      exchange: {
        points_per_unit: Number(config.exchange.points_per_unit),
        min_redeem_points: Number(config.exchange.min_redeem_points),
        step_points: Number(config.exchange.step_points)
      }
    })
    applyConfig(data)
    appStore.showSuccess(t('admin.checkInConfig.saved'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.checkInConfig.saveFailed')))
  } finally {
    saving.value = false
  }
}

onMounted(loadConfig)
</script>
