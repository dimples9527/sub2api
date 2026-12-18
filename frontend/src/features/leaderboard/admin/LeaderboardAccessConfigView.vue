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
                <Icon name="trophy" size="md" />
              </span>
              <div>
                <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
                  {{ t('leaderboard.access.title') }}
                </h2>
                <p class="mt-1 text-sm leading-relaxed text-gray-500 dark:text-dark-400">
                  {{ t('leaderboard.access.description') }}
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
            {{ saving ? t('leaderboard.access.saving') : t('leaderboard.access.save') }}
          </button>
        </div>

        <div v-if="loading" class="py-12 text-center text-sm text-gray-500 dark:text-dark-400">
          {{ t('common.loading') }}
        </div>

        <template v-else>
          <section
            class="mt-6 rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-900"
          >
            <div class="flex items-start justify-between gap-4">
              <div class="min-w-0">
                <p class="text-sm font-medium text-gray-700 dark:text-gray-300">
                  {{ t('leaderboard.access.defaultLabel') }}
                </p>
                <p class="mt-1 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
                  {{ defaultAllowed ? t('leaderboard.access.defaultOnHint') : t('leaderboard.access.defaultOffHint') }}
                </p>
              </div>
              <Toggle
                v-model="defaultAllowed"
                :disabled="saving"
                :aria-label="t('leaderboard.access.defaultLabel')"
              />
            </div>

            <div class="mt-4 border-t border-gray-200 pt-4 dark:border-dark-700">
              <p class="mb-2 text-sm font-medium text-gray-700 dark:text-gray-300">
                {{ t('leaderboard.access.allowListLabel') }}
              </p>
              <OpenAIFastPolicyUserSelector v-model="allowUserIds" />
              <p class="mt-2 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
                {{ t('leaderboard.access.allowListHint') }}
              </p>
            </div>

            <div class="mt-4 border-t border-gray-200 pt-4 dark:border-dark-700">
              <p class="mb-2 text-sm font-medium text-gray-700 dark:text-gray-300">
                {{ t('leaderboard.access.denyListLabel') }}
              </p>
              <OpenAIFastPolicyUserSelector v-model="denyUserIds" />
              <p class="mt-2 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
                {{ t('leaderboard.access.denyListHint') }}
              </p>
            </div>
          </section>

          <div
            class="mt-4 flex items-start gap-2.5 rounded-xl border border-primary-200/70 bg-primary-50/70 px-4 py-3 text-xs leading-relaxed text-primary-700 dark:border-primary-500/20 dark:bg-primary-500/10 dark:text-primary-200"
          >
            <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0" />
            <div class="space-y-1">
              <p>{{ t('leaderboard.access.priorityHint') }}</p>
              <p>{{ t('leaderboard.access.adminHint') }}</p>
            </div>
          </div>
        </template>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Icon } from '@/components/icons'
import AppLayout from '@/components/layout/AppLayout.vue'
import Toggle from '@/components/common/Toggle.vue'
import OpenAIFastPolicyUserSelector from '@/views/admin/settings/OpenAIFastPolicyUserSelector.vue'
import { useAppStore } from '@/stores'
import { extractApiErrorMessage } from '@/utils/apiError'
import {
  getLeaderboardAccessSettings,
  updateLeaderboardAccessSettings
} from '../api'

const { t } = useI18n()
const appStore = useAppStore()

const defaultAllowed = ref(false)
const allowUserIds = ref<number[]>([])
const denyUserIds = ref<number[]>([])
const loading = ref(true)
const saving = ref(false)

async function loadSettings(): Promise<void> {
  loading.value = true
  try {
    const settings = await getLeaderboardAccessSettings()
    defaultAllowed.value = Boolean(settings.default_allowed)
    allowUserIds.value = Array.isArray(settings.allow_user_ids) ? settings.allow_user_ids : []
    denyUserIds.value = Array.isArray(settings.deny_user_ids) ? settings.deny_user_ids : []
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('leaderboard.access.loadFailed')))
  } finally {
    loading.value = false
  }
}

async function handleSave(): Promise<void> {
  if (loading.value || saving.value) return
  saving.value = true
  try {
    const saved = await updateLeaderboardAccessSettings({
      default_allowed: defaultAllowed.value,
      allow_user_ids: allowUserIds.value,
      deny_user_ids: denyUserIds.value
    })
    defaultAllowed.value = Boolean(saved.default_allowed)
    allowUserIds.value = Array.isArray(saved.allow_user_ids) ? saved.allow_user_ids : []
    denyUserIds.value = Array.isArray(saved.deny_user_ids) ? saved.deny_user_ids : []
    appStore.showSuccess(t('leaderboard.access.saved'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('leaderboard.access.saveFailed')))
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  void loadSettings()
})
</script>
