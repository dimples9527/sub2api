<template>
  <AppLayout>
    <div class="mx-auto max-w-[960px] space-y-6">
      <div class="card p-6">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="max-w-2xl">
            <div class="flex items-start gap-3">
              <span
                class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-primary-50 text-primary-600 dark:bg-primary-500/15 dark:text-primary-300"
              >
                <Icon name="cog" size="md" />
              </span>
              <div>
                <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
                  {{ t('leaderboard.rules.title') }}
                </h2>
                <p class="mt-1 text-sm leading-relaxed text-gray-500 dark:text-dark-400">
                  {{ t('leaderboard.rules.description') }}
                </p>
              </div>
            </div>
          </div>

          <button
            type="button"
            class="btn btn-primary"
            :disabled="loading || saving"
            @click="handleSave"
          >
            {{ saving ? t('leaderboard.rules.saving') : t('leaderboard.rules.save') }}
          </button>
        </div>

        <div v-if="loading" class="py-12 text-center text-sm text-gray-500 dark:text-dark-400">
          {{ t('common.loading') }}
        </div>

        <template v-else>
          <section
            class="mt-6 rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-900"
          >
            <div class="max-w-sm">
              <Input
                v-model="maskPrefixInput"
                type="number"
                :label="t('leaderboard.rules.maskPrefixLabel')"
                :placeholder="t('leaderboard.rules.maskPrefixPlaceholder')"
                :hint="t('leaderboard.rules.maskPrefixHint')"
                :error="maskPrefixError"
                :input-attrs="{ min: '1', max: '10', step: '1' }"
                :disabled="saving"
              />
            </div>

            <div class="mt-4 border-t border-gray-200 pt-4 dark:border-dark-700">
              <p class="text-sm font-medium text-gray-700 dark:text-gray-300">
                {{ t('leaderboard.rules.previewTitle') }}
              </p>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                {{ t('leaderboard.rules.currentRule', { count: previewPrefix }) }}
              </p>
              <div class="mt-3 grid gap-2 sm:grid-cols-2">
                <div
                  class="flex items-center justify-between gap-3 rounded-lg border border-gray-200 bg-white px-3 py-2.5 text-xs dark:border-dark-700 dark:bg-dark-800"
                >
                  <span class="text-gray-500 dark:text-dark-400">
                    {{ t('leaderboard.rules.previewUsernameLabel') }}
                  </span>
                  <span class="flex min-w-0 items-center gap-2 font-medium text-gray-700 dark:text-gray-200">
                    <span class="truncate">{{ sampleUsername }}</span>
                    <Icon name="arrowRight" size="xs" class="shrink-0 text-gray-400" />
                    <span class="shrink-0 font-semibold text-primary-600 dark:text-primary-300">
                      {{ maskSample(sampleUsername, previewPrefix) }}
                    </span>
                  </span>
                </div>
                <div
                  class="flex items-center justify-between gap-3 rounded-lg border border-gray-200 bg-white px-3 py-2.5 text-xs dark:border-dark-700 dark:bg-dark-800"
                >
                  <span class="text-gray-500 dark:text-dark-400">
                    {{ t('leaderboard.rules.previewEmailLabel') }}
                  </span>
                  <span class="flex min-w-0 items-center gap-2 font-medium text-gray-700 dark:text-gray-200">
                    <span class="truncate">{{ sampleEmail }}</span>
                    <Icon name="arrowRight" size="xs" class="shrink-0 text-gray-400" />
                    <span class="shrink-0 font-semibold text-primary-600 dark:text-primary-300">
                      {{ maskSample(sampleEmail, previewPrefix) }}
                    </span>
                  </span>
                </div>
              </div>
            </div>
          </section>

          <div
            class="mt-4 flex items-start gap-2.5 rounded-xl border border-primary-200/70 bg-primary-50/70 px-4 py-3 text-xs leading-relaxed text-primary-700 dark:border-primary-500/20 dark:bg-primary-500/10 dark:text-primary-200"
          >
            <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0" />
            <p>{{ t('leaderboard.rules.maskPrefixHint') }}</p>
          </div>
        </template>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Icon } from '@/components/icons'
import AppLayout from '@/components/layout/AppLayout.vue'
import Input from '@/components/common/Input.vue'
import { useAppStore } from '@/stores'
import { extractApiErrorMessage } from '@/utils/apiError'
import { getLeaderboardRuleSettings, updateLeaderboardRuleSettings } from '../api'

const MIN_PREFIX = 1
const MAX_PREFIX = 10
const DEFAULT_PREFIX = 3
const sampleUsername = 'zhongyijun'
const sampleEmail = '31851233208@qq.com'

const { t } = useI18n()
const appStore = useAppStore()

const maskPrefixInput = ref(String(DEFAULT_PREFIX))
const savedPrefix = ref(DEFAULT_PREFIX)
const loading = ref(true)
const saving = ref(false)
const showValidation = ref(false)

const parsedPrefix = computed<number | null>(() => {
  const raw = String(maskPrefixInput.value ?? '').trim()
  if (!/^\d+$/.test(raw)) return null
  const value = Number(raw)
  if (value < MIN_PREFIX || value > MAX_PREFIX) return null
  return value
})

const maskPrefixError = computed(() => {
  if (!showValidation.value && parsedPrefix.value !== null) return ''
  return parsedPrefix.value === null ? t('leaderboard.rules.maskPrefixInvalid') : ''
})

const previewPrefix = computed(() => parsedPrefix.value ?? savedPrefix.value)

function maskSegment(raw: string, prefixLength: number): string {
  const chars = Array.from(raw.trim())
  if (chars.length === 0) return ''
  if (chars.length === 1) return '*'
  const keep = Math.min(prefixLength, chars.length - 1)
  return `${chars.slice(0, keep).join('')}***`
}

function maskSample(raw: string, prefixLength: number): string {
  const at = raw.indexOf('@')
  if (at <= 0) return maskSegment(raw, prefixLength)
  const local = maskSegment(raw.slice(0, at), prefixLength)
  const domain = maskSegment(raw.slice(at + 1), prefixLength)
  return domain ? `${local}@${domain}` : local
}

async function loadSettings(): Promise<void> {
  loading.value = true
  try {
    const settings = await getLeaderboardRuleSettings()
    const length = Number(settings.mask_prefix_length)
    const normalized = Number.isInteger(length) && length >= MIN_PREFIX && length <= MAX_PREFIX
      ? length
      : DEFAULT_PREFIX
    savedPrefix.value = normalized
    maskPrefixInput.value = String(normalized)
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('leaderboard.rules.loadFailed')))
  } finally {
    loading.value = false
  }
}

async function handleSave(): Promise<void> {
  if (loading.value || saving.value) return
  showValidation.value = true
  const value = parsedPrefix.value
  if (value === null) {
    appStore.showError(t('leaderboard.rules.maskPrefixInvalid'))
    return
  }
  saving.value = true
  try {
    const saved = await updateLeaderboardRuleSettings({ mask_prefix_length: value })
    const length = Number(saved.mask_prefix_length)
    const normalized = Number.isInteger(length) && length >= MIN_PREFIX && length <= MAX_PREFIX
      ? length
      : value
    savedPrefix.value = normalized
    maskPrefixInput.value = String(normalized)
    showValidation.value = false
    appStore.showSuccess(t('leaderboard.rules.saved'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('leaderboard.rules.saveFailed')))
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  void loadSettings()
})
</script>
