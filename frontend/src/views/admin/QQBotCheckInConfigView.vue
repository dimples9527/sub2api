<template>
  <AppLayout>
    <div class="mx-auto max-w-[900px] space-y-6">
      <div class="card p-6">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
              {{ t('admin.checkInConfig.qqTitle') }}
            </h2>
            <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
              {{ t('admin.checkInConfig.qqDescription') }}
            </p>
          </div>
          <button class="btn btn-primary" :disabled="qqSaving || qqLoading" @click="saveQQConfig">
            {{ qqSaving ? t('admin.checkInConfig.saving') : t('admin.checkInConfig.qqSave') }}
          </button>
        </div>

        <div v-if="qqLoading" class="py-12 text-center text-sm text-gray-500 dark:text-dark-400">
          {{ t('common.loading') }}
        </div>

        <template v-else>
          <div class="mt-6 flex items-start justify-between gap-4 rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-900">
            <div>
              <p class="text-sm font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.checkInConfig.qqEnabled') }}
              </p>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.checkInConfig.qqEnabledHint') }}
              </p>
            </div>
            <input v-model="qqConfig.enabled" type="checkbox" class="mt-1 h-4 w-4" />
          </div>

          <div class="mt-4 grid gap-4 sm:grid-cols-2">
            <label class="block sm:col-span-2">
              <span class="text-xs text-gray-500 dark:text-dark-400">
                {{ qqConfig.bot_token_set ? t('admin.checkInConfig.qqTokenSet') : t('admin.checkInConfig.qqToken') }}
              </span>
              <input
                v-model="qqConfig.bot_token"
                type="password"
                autocomplete="new-password"
                class="input mt-1 w-full"
                :placeholder="t('admin.checkInConfig.qqTokenPlaceholder')"
              />
            </label>
            <label class="block sm:col-span-2">
              <span class="text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.checkInConfig.qqGroupWhitelist') }}
              </span>
              <textarea
                v-model="qqConfig.group_whitelist_text"
                rows="3"
                class="input mt-1 w-full"
                :placeholder="t('admin.checkInConfig.qqGroupWhitelistPlaceholder')"
              ></textarea>
            </label>
            <div class="rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-900 sm:col-span-2">
              <p class="text-sm font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.checkInConfig.qqTriggersTitle') }}
              </p>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.checkInConfig.qqTriggersHint') }}
              </p>
              <div class="mt-3 grid gap-3 sm:grid-cols-2">
                <label class="block">
                  <span class="text-xs text-gray-500 dark:text-dark-400">
                    {{ t('admin.checkInConfig.qqCheckinTriggers') }}
                  </span>
                  <input
                    v-model="qqConfig.checkin_triggers_text"
                    type="text"
                    class="input mt-1 w-full"
                    :placeholder="t('admin.checkInConfig.qqCheckinTriggersPlaceholder')"
                  />
                </label>
                <label class="block">
                  <span class="text-xs text-gray-500 dark:text-dark-400">
                    {{ t('admin.checkInConfig.qqStatusTriggers') }}
                  </span>
                  <input
                    v-model="qqConfig.status_triggers_text"
                    type="text"
                    class="input mt-1 w-full"
                    :placeholder="t('admin.checkInConfig.qqStatusTriggersPlaceholder')"
                  />
                </label>
                <label class="block">
                  <span class="text-xs text-gray-500 dark:text-dark-400">
                    {{ t('admin.checkInConfig.qqBalanceTriggers') }}
                  </span>
                  <input
                    v-model="qqConfig.balance_triggers_text"
                    type="text"
                    class="input mt-1 w-full"
                    :placeholder="t('admin.checkInConfig.qqBalanceTriggersPlaceholder')"
                  />
                </label>
                <label class="block">
                  <span class="text-xs text-gray-500 dark:text-dark-400">
                    {{ t('admin.checkInConfig.qqUnbindTriggers') }}
                  </span>
                  <input
                    v-model="qqConfig.unbind_triggers_text"
                    type="text"
                    class="input mt-1 w-full"
                    :placeholder="t('admin.checkInConfig.qqUnbindTriggersPlaceholder')"
                  />
                </label>
                <label class="block">
                  <span class="text-xs text-gray-500 dark:text-dark-400">
                    {{ t('admin.checkInConfig.qqBindGuideTriggers') }}
                  </span>
                  <input
                    v-model="qqConfig.bind_guide_triggers_text"
                    type="text"
                    class="input mt-1 w-full"
                    :placeholder="t('admin.checkInConfig.qqBindGuideTriggersPlaceholder')"
                  />
                </label>
                <label class="block">
                  <span class="text-xs text-gray-500 dark:text-dark-400">
                    {{ t('admin.checkInConfig.qqBindPrefix') }}
                  </span>
                  <input
                    v-model="qqConfig.bind_prefix"
                    type="text"
                    class="input mt-1 w-full"
                    :placeholder="t('admin.checkInConfig.qqBindPrefixPlaceholder')"
                  />
                </label>
              </div>
            </div>
            <label class="block">
              <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInConfig.qqCooldown') }}</span>
              <input v-model.number="qqConfig.cooldown_seconds" type="number" min="0" max="60" class="input mt-1 w-full" />
            </label>
            <label class="block">
              <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInConfig.qqRpm') }}</span>
              <input v-model.number="qqConfig.max_requests_per_minute" type="number" min="1" max="120" class="input mt-1 w-full" />
            </label>
            <label class="block">
              <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.checkInConfig.qqBindTtl') }}</span>
              <input v-model.number="qqConfig.bind_code_ttl_minutes" type="number" min="1" max="60" class="input mt-1 w-full" />
            </label>
          </div>

          <p class="mt-6 text-xs leading-relaxed text-gray-400 dark:text-dark-500">
            {{ t('admin.checkInConfig.qqHint') }}
          </p>
        </template>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  getQQBotCheckInConfig,
  updateQQBotCheckInConfig,
  type QQBotCheckInConfig,
  type QQBotTriggerWords
} from '@/api/checkin'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const appStore = useAppStore()

const qqLoading = ref(true)
const qqSaving = ref(false)
const qqConfig = reactive({
  enabled: false,
  bot_token: '',
  bot_token_set: false,
  group_whitelist_text: '',
  cooldown_seconds: 3,
  max_requests_per_minute: 20,
  bind_code_ttl_minutes: 10,
  checkin_triggers_text: '',
  status_triggers_text: '',
  balance_triggers_text: '',
  unbind_triggers_text: '',
  bind_guide_triggers_text: '',
  bind_prefix: '绑定'
})

const DEFAULT_TRIGGERS: QQBotTriggerWords = {
  checkin: ['签到'],
  status: ['查询', '我的签到'],
  balance: ['余额', '查询余额'],
  unbind: ['解绑'],
  bind_guide: ['绑定', '怎么绑定', '绑定教程'],
  bind_prefix: '绑定'
}

const splitTriggerWords = (value: string): string[] =>
  value
    .split(/[,，\n]+/)
    .map((item) => item.trim())
    .filter(Boolean)

function applyQQConfig(data: QQBotCheckInConfig): void {
  const triggers = data.triggers ?? DEFAULT_TRIGGERS
  qqConfig.enabled = data.enabled
  qqConfig.bot_token = ''
  qqConfig.bot_token_set = data.bot_token_set ?? false
  qqConfig.group_whitelist_text = (data.group_whitelist ?? []).join('\n')
  qqConfig.cooldown_seconds = data.cooldown_seconds
  qqConfig.max_requests_per_minute = data.max_requests_per_minute
  qqConfig.bind_code_ttl_minutes = data.bind_code_ttl_minutes
  qqConfig.checkin_triggers_text = (triggers.checkin ?? []).join('，')
  qqConfig.status_triggers_text = (triggers.status ?? []).join('，')
  qqConfig.balance_triggers_text = (triggers.balance ?? []).join('，')
  qqConfig.unbind_triggers_text = (triggers.unbind ?? []).join('，')
  qqConfig.bind_guide_triggers_text = (triggers.bind_guide ?? []).join('，')
  qqConfig.bind_prefix = triggers.bind_prefix ?? '绑定'
}

async function loadQQConfig(): Promise<void> {
  qqLoading.value = true
  try {
    applyQQConfig(await getQQBotCheckInConfig())
  } catch {
    appStore.showError(t('admin.checkInConfig.qqLoadFailed'))
  } finally {
    qqLoading.value = false
  }
}

async function saveQQConfig(): Promise<void> {
  qqSaving.value = true
  try {
    const whitelist = qqConfig.group_whitelist_text
      .split(/\r?\n/)
      .map((item) => item.trim())
      .filter(Boolean)
    const data = await updateQQBotCheckInConfig({
      enabled: qqConfig.enabled,
      bot_token: qqConfig.bot_token.trim(),
      group_whitelist: whitelist,
      cooldown_seconds: qqConfig.cooldown_seconds,
      max_requests_per_minute: qqConfig.max_requests_per_minute,
      bind_code_ttl_minutes: qqConfig.bind_code_ttl_minutes,
      triggers: {
        checkin: splitTriggerWords(qqConfig.checkin_triggers_text),
        status: splitTriggerWords(qqConfig.status_triggers_text),
        balance: splitTriggerWords(qqConfig.balance_triggers_text),
        unbind: splitTriggerWords(qqConfig.unbind_triggers_text),
        bind_guide: splitTriggerWords(qqConfig.bind_guide_triggers_text),
        bind_prefix: qqConfig.bind_prefix.trim()
      }
    })
    applyQQConfig(data)
    appStore.showSuccess(t('admin.checkInConfig.qqSaved'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.checkInConfig.qqSaveFailed')))
  } finally {
    qqSaving.value = false
  }
}

onMounted(loadQQConfig)
</script>
