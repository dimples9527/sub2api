<template>
  <AppLayout>
    <div class="mx-auto max-w-[1000px] space-y-6">
      <div class="card p-6">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
              {{ t('admin.checkInEngagement.title') }}
            </h2>
            <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
              {{ t('admin.checkInEngagement.description') }}
            </p>
          </div>

          <button class="btn btn-primary" :disabled="saving || loading" @click="saveConfig">
            {{ saving ? t('admin.checkInEngagement.saving') : t('admin.checkInEngagement.save') }}
          </button>
        </div>

        <div v-if="loading" class="py-12 text-center text-sm text-gray-500 dark:text-dark-400">
          {{ t('common.loading') }}
        </div>

        <template v-else>
          <!-- 幸运转盘 -->
          <section class="mt-6 rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-900">
            <div class="flex items-start justify-between gap-4">
              <div>
                <p class="text-sm font-medium text-gray-700 dark:text-gray-300">
                  {{ t('admin.checkInEngagement.luckyTitle') }}
                </p>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                  {{ t('admin.checkInEngagement.luckyEnabledHint') }}
                </p>
              </div>
              <input v-model="config.lucky_draw_enabled" type="checkbox" class="mt-1 h-4 w-4" />
            </div>

            <div class="mt-4">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <p class="text-xs font-semibold text-gray-700 dark:text-gray-300">
                  {{ t('admin.checkInEngagement.luckyOptionsTitle') }}
                </p>
                <button
                  type="button"
                  class="btn btn-secondary px-2 py-1 text-xs"
                  :disabled="config.lucky_draw_options.length >= 10"
                  @click="addOption"
                >
                  {{ t('admin.checkInEngagement.addOption') }}
                </button>
              </div>
              <p class="mt-1 text-[11px] leading-relaxed text-gray-500 dark:text-dark-400">
                {{ t('admin.checkInEngagement.luckyOptionsHint') }}
              </p>

              <div class="mt-3 hidden gap-2 px-2 text-[11px] font-semibold text-gray-500 dark:text-dark-400 lg:grid lg:grid-cols-[100px_100px_70px_1fr_1fr_64px_56px]">
                <span>{{ t('admin.checkInEngagement.colRewardType') }}</span>
                <span>{{ t('admin.checkInEngagement.colValue') }}</span>
                <span>{{ t('admin.checkInEngagement.colWeight') }}</span>
                <span>{{ t('admin.checkInEngagement.colLabelZh') }}</span>
                <span>{{ t('admin.checkInEngagement.colLabelEn') }}</span>
                <span>{{ t('admin.checkInEngagement.colProbability') }}</span>
                <span>{{ t('admin.checkInEngagement.colActions') }}</span>
              </div>

              <div class="mt-2 space-y-2">
                <div
                  v-for="(option, index) in config.lucky_draw_options"
                  :key="index"
                  class="grid gap-2 rounded-lg border border-gray-200 p-2 dark:border-dark-700 sm:grid-cols-[100px_100px_1fr_1fr_70px_60px] lg:grid-cols-[100px_100px_70px_1fr_1fr_64px_56px]"
                >
                  <select
                    v-model="option.reward_type"
                    class="input w-full"
                    :aria-label="t('admin.checkInEngagement.colRewardType')"
                    @change="onRewardTypeChange(option)"
                  >
                    <option value="multiplier">{{ t('admin.checkInEngagement.typeMultiplier') }}</option>
                    <option value="fixed">{{ t('admin.checkInEngagement.typeFixed') }}</option>
                  </select>
                  <input
                    v-if="option.reward_type === 'fixed'"
                    v-model.number="option.fixed_points"
                    type="number"
                    min="1"
                    max="1000000"
                    step="1"
                    class="input w-full"
                    :aria-label="t('admin.checkInEngagement.colFixedPoints')"
                  />
                  <input
                    v-else
                    v-model.number="option.multiplier"
                    type="number"
                    min="1"
                    max="100"
                    step="0.5"
                    class="input w-full"
                    :aria-label="t('admin.checkInEngagement.colMultiplier')"
                  />
                  <input
                    v-model.number="option.weight"
                    type="number"
                    min="1"
                    max="10000"
                    step="1"
                    class="input w-full"
                    :aria-label="t('admin.checkInEngagement.colWeight')"
                  />
                  <input
                    v-model="option.label_zh"
                    type="text"
                    class="input w-full"
                    :aria-label="t('admin.checkInEngagement.colLabelZh')"
                  />
                  <input
                    v-model="option.label_en"
                    type="text"
                    class="input w-full"
                    :aria-label="t('admin.checkInEngagement.colLabelEn')"
                  />
                  <span class="py-1.5 text-xs tabular-nums">{{ probability(option.weight) }}</span>
                  <button
                    type="button"
                    class="text-xs font-semibold text-red-500 hover:underline disabled:opacity-40"
                    :disabled="config.lucky_draw_options.length <= 1"
                    :aria-label="t('admin.checkInEngagement.remove')"
                    @click="removeOption(index)"
                  >
                    {{ t('admin.checkInEngagement.remove') }}
                  </button>
                </div>
                <p v-if="!config.lucky_draw_options.length" class="text-xs text-red-500">
                  {{ t('admin.checkInEngagement.noOptions') }}
                </p>
              </div>
              <p class="mt-2 text-[11px] opacity-60">
                {{ t('admin.checkInEngagement.totalWeight', { total: totalWeight }) }}
              </p>
            </div>
          </section>

          <!-- 补签规则 -->
          <section class="mt-4 rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-900">
            <div class="flex items-start justify-between gap-4">
              <p class="text-sm font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.checkInEngagement.makeupTitle') }}
              </p>
              <input v-model="config.makeup_enabled" type="checkbox" class="mt-1 h-4 w-4" />
            </div>
            <div class="mt-3 grid gap-3 sm:grid-cols-2">
              <label class="block">
                <span class="text-xs text-gray-500 dark:text-dark-400">
                  {{ t('admin.checkInEngagement.makeupCost') }}
                </span>
                <input v-model.number="config.makeup_points_cost" type="number" min="0" max="1000000" class="input mt-1 w-full" />
              </label>
              <label class="block">
                <span class="text-xs text-gray-500 dark:text-dark-400">
                  {{ t('admin.checkInEngagement.makeupPerMonth') }}
                </span>
                <input v-model.number="config.makeup_per_month" type="number" min="0" max="31" class="input mt-1 w-full" />
              </label>
              <label class="block">
                <span class="text-xs text-gray-500 dark:text-dark-400">
                  {{ t('admin.checkInEngagement.makeupMaxDays') }}
                </span>
                <input v-model.number="config.makeup_max_days" type="number" min="1" max="30" class="input mt-1 w-full" />
              </label>
              <label class="flex items-center gap-2 self-end pb-2 text-xs text-gray-600 dark:text-dark-300">
                <input v-model="config.makeup_tier_days_block" type="checkbox" class="h-4 w-4" />
                {{ t('admin.checkInEngagement.makeupBlockTier') }}
              </label>
            </div>
          </section>

          <!-- 月度满勤 -->
          <section class="mt-4 rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-900">
            <div class="flex items-start justify-between gap-4">
              <p class="text-sm font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.checkInEngagement.fullMonthTitle') }}
              </p>
              <input v-model="config.full_month_enabled" type="checkbox" class="mt-1 h-4 w-4" />
            </div>
            <label class="mt-3 block">
              <span class="text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.checkInEngagement.fullMonthPoints') }}
              </span>
              <input v-model.number="config.full_month_points" type="number" min="0" max="10000000" class="input mt-1 w-full sm:w-60" />
            </label>
          </section>

          <p class="mt-4 text-xs leading-relaxed text-gray-400 dark:text-dark-500">
            {{ t('admin.checkInEngagement.achievementsHint', { count: config.achievements.length }) }}
          </p>
        </template>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  getCheckInEngagementConfig,
  updateCheckInEngagementConfig,
  type CheckInEngagementConfig,
  type LuckyDrawOption
} from '@/api/checkin'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(true)
const saving = ref(false)
const config = reactive<CheckInEngagementConfig>({
  makeup_enabled: true,
  makeup_points_cost: 200,
  makeup_per_month: 2,
  makeup_max_days: 3,
  makeup_tier_days_block: true,
  lucky_draw_enabled: true,
  lucky_draw_options: [
    { reward_type: 'multiplier', multiplier: 1, fixed_points: 0, weight: 32, label_zh: '1 倍', label_en: '1x' },
    { reward_type: 'multiplier', multiplier: 1.5, fixed_points: 0, weight: 23, label_zh: '1.5 倍', label_en: '1.5x' },
    { reward_type: 'multiplier', multiplier: 2, fixed_points: 0, weight: 4, label_zh: '2 倍', label_en: '2x' },
    { reward_type: 'multiplier', multiplier: 3, fixed_points: 0, weight: 1, label_zh: '3 倍', label_en: '3x' },
    { reward_type: 'fixed', multiplier: 0, fixed_points: 10, weight: 20, label_zh: '10 积分', label_en: '10 pts' },
    { reward_type: 'fixed', multiplier: 0, fixed_points: 20, weight: 12, label_zh: '20 积分', label_en: '20 pts' },
    { reward_type: 'fixed', multiplier: 0, fixed_points: 30, weight: 6, label_zh: '30 积分', label_en: '30 pts' },
    { reward_type: 'fixed', multiplier: 0, fixed_points: 40, weight: 2, label_zh: '40 积分', label_en: '40 pts' }
  ],
  full_month_enabled: true,
  full_month_points: 1000,
  achievements: []
})

const totalWeight = computed(() =>
  config.lucky_draw_options.reduce((sum, option) => sum + (Number(option.weight) || 0), 0)
)

function probability(weight: number): string {
  if (totalWeight.value <= 0 || !weight) return '0%'
  return `${Math.round((weight / totalWeight.value) * 1000) / 10}%`
}

function addOption(): void {
  if (config.lucky_draw_options.length >= 10) return
  config.lucky_draw_options.push({
    reward_type: 'multiplier',
    multiplier: 2,
    fixed_points: 0,
    weight: 10,
    label_zh: '2 倍',
    label_en: '2x'
  })
}

function removeOption(index: number): void {
  if (config.lucky_draw_options.length <= 1) return
  config.lucky_draw_options.splice(index, 1)
}

// 切换奖励类型时补齐对应字段并给出默认标签，避免出现空值。
function onRewardTypeChange(option: LuckyDrawOption): void {
  if (option.reward_type === 'fixed') {
    option.multiplier = 0
    if (!option.fixed_points || option.fixed_points < 1) option.fixed_points = 10
    option.label_zh = `${option.fixed_points} 积分`
    option.label_en = `${option.fixed_points} pts`
  } else {
    option.fixed_points = 0
    if (!option.multiplier || option.multiplier < 1) option.multiplier = 2
    option.label_zh = `${option.multiplier} 倍`
    option.label_en = `${option.multiplier}x`
  }
}

function applyConfig(data: CheckInEngagementConfig): void {
  Object.assign(config, data)
  // 兼容旧配置：后端 normalize 会补类型，这里再做一次前端兜底。
  config.lucky_draw_options = data.lucky_draw_options.map((option) => ({
    ...option,
    reward_type: option.reward_type === 'fixed' ? 'fixed' : 'multiplier',
    fixed_points: option.fixed_points || 0,
    multiplier: option.multiplier || 0
  }))
  config.achievements = [...(data.achievements ?? [])]
}

async function loadConfig(): Promise<void> {
  loading.value = true
  try {
    applyConfig(await getCheckInEngagementConfig())
  } catch {
    appStore.showError(t('admin.checkInEngagement.loadFailed'))
  } finally {
    loading.value = false
  }
}

function validOptions(options: LuckyDrawOption[]): boolean {
  return (
    options.length >= 1 &&
    options.length <= 10 &&
    options.every(
      (option) => {
        const rewardOk = option.reward_type === 'fixed'
          ? Number(option.fixed_points) >= 1 && Number(option.fixed_points) <= 1000000
          : Number(option.multiplier) >= 1 && Number(option.multiplier) <= 100
        return (
          rewardOk &&
          Number(option.weight) >= 1 &&
          Number(option.weight) <= 10000 &&
          option.label_zh.trim() !== '' &&
          option.label_en.trim() !== ''
        )
      }
    )
  )
}

async function saveConfig(): Promise<void> {
  if (!validOptions(config.lucky_draw_options)) {
    appStore.showError(t('admin.checkInEngagement.saveFailed'))
    return
  }
  saving.value = true
  try {
    const payload: CheckInEngagementConfig = {
      ...config,
      lucky_draw_options: config.lucky_draw_options.map((option) => ({ ...option })),
      achievements: config.achievements.map((item) => ({ ...item }))
    }
    applyConfig(await updateCheckInEngagementConfig(payload))
    appStore.showSuccess(t('admin.checkInEngagement.saved'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.checkInEngagement.saveFailed')))
  } finally {
    saving.value = false
  }
}

onMounted(loadConfig)
</script>
