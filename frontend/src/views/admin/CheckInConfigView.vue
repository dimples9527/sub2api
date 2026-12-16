<template>
  <AppLayout>
    <div class="mx-auto max-w-[900px] space-y-6">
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
            <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
              {{ t('admin.checkInConfig.dailyReward') }}
            </label>
            <div class="mt-2 flex items-center gap-2">
              <span class="text-sm text-gray-500">$</span>
              <input v-model.number="config.daily_reward" type="number" min="0" step="0.01" class="input w-32" />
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
                  <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInConfig.reward') }}</span>
                  <input v-model.number="tier.reward" type="number" min="0" step="0.01" class="input mt-1 w-full" />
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
import { getCheckInConfig, updateCheckInConfig, type CheckInMilestone } from '@/api/checkin'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(true)
const saving = ref(false)
const config = reactive<{ daily_reward: number; tiers: CheckInMilestone[] }>({
  daily_reward: 0.02,
  tiers: []
})

function addTier(): void {
  const maxDay = config.tiers.reduce((max, tier) => Math.max(max, tier.day), 0)
  config.tiers.push({ day: maxDay + 1, reward: 0.02, label_zh: '', label_en: '' })
}

function removeTier(index: number): void {
  config.tiers.splice(index, 1)
}

async function loadConfig(): Promise<void> {
  loading.value = true
  try {
    const data = await getCheckInConfig()
    config.daily_reward = data.daily_reward
    config.tiers = data.tiers.map((tier) => ({ ...tier }))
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
      daily_reward: config.daily_reward,
      tiers: config.tiers.map((tier) => ({ ...tier }))
    })
    config.tiers = data.tiers.map((tier) => ({ ...tier }))
    appStore.showSuccess(t('admin.checkInConfig.saved'))
  } catch {
    appStore.showError(t('admin.checkInConfig.saveFailed'))
  } finally {
    saving.value = false
  }
}

onMounted(loadConfig)
</script>
