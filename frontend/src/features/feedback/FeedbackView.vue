<template>
  <AppLayout>
    <div class="mx-auto max-w-4xl space-y-6">
      <!-- 页面头部 -->
      <section class="card p-6">
        <div class="flex items-start gap-4">
          <div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-primary-50 text-primary-600 dark:bg-primary-500/10 dark:text-primary-400">
            <svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5" class="h-6 w-6">
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M8.625 12a.375.375 0 11-.75 0 .375.375 0 01.75 0zm0 0H8.25m4.125 0a.375.375 0 11-.75 0 .375.375 0 01.75 0zm0 0H12m4.125 0a.375.375 0 11-.75 0 .375.375 0 01.75 0zm0 0h-.375M21 12c0 4.556-4.03 8.25-9 8.25a9.764 9.764 0 01-2.555-.337A5.972 5.972 0 015.41 20.97a5.969 5.969 0 01-.474-.065 4.48 4.48 0 00.978-2.025c.09-.457-.133-.901-.467-1.226C3.93 16.178 3 14.189 3 12c0-4.556 4.03-8.25 9-8.25s9 3.694 9 8.25z"
              />
            </svg>
          </div>
          <div class="min-w-0">
            <h1 class="text-xl font-bold tracking-tight sm:text-2xl">{{ text.title }}</h1>
            <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">{{ text.subtitle }}</p>
          </div>
        </div>
      </section>

      <!-- 反馈表单 -->
      <section class="card p-6">
        <h2 class="text-base font-semibold">{{ text.formTitle }}</h2>
        <form class="mt-5 space-y-5" @submit.prevent="handleSubmit">
          <div>
            <span class="input-label">{{ text.categoryLabel }}</span>
            <div class="mt-2 flex flex-wrap gap-2">
              <button
                v-for="option in categories"
                :key="option"
                type="button"
                class="rounded-lg border px-3.5 py-1.5 text-sm font-medium transition-colors"
                :class="
                  category === option
                    ? 'border-primary-500 bg-primary-50 text-primary-600 dark:border-primary-400 dark:bg-primary-500/10 dark:text-primary-300'
                    : 'border-gray-200 text-gray-600 hover:border-gray-300 dark:border-dark-600 dark:text-dark-300 dark:hover:border-dark-500'
                "
                :aria-pressed="category === option"
                @click="category = option"
              >
                {{ text.categories[option] }}
              </button>
            </div>
          </div>

          <div>
            <label for="feedback-content" class="input-label">{{ text.contentLabel }}</label>
            <textarea
              id="feedback-content"
              v-model="content"
              rows="5"
              maxlength="2000"
              required
              :disabled="submitting"
              :placeholder="text.contentPlaceholder"
              class="input mt-1 w-full resize-y"
            ></textarea>
            <div class="flex items-center justify-between">
              <p class="input-hint">{{ text.hint }}</p>
              <span class="text-xs tabular-nums text-gray-400 dark:text-dark-500">
                {{ text.charCount.replace('{count}', String(content.length)) }}
              </span>
            </div>
          </div>

          <div>
            <label for="feedback-contact" class="input-label">{{ text.contactLabel }}</label>
            <input
              id="feedback-contact"
              v-model="contact"
              type="text"
              maxlength="128"
              :disabled="submitting"
              :placeholder="text.contactPlaceholder"
              class="input mt-1 w-full"
            />
          </div>

          <div class="flex items-center justify-end gap-2">
            <button type="button" class="btn btn-secondary" :disabled="submitting" @click="resetForm">
              {{ text.reset }}
            </button>
            <button type="submit" class="btn btn-primary" :disabled="submitting || !canSubmit">
              {{ submitting ? text.submitting : text.submit }}
            </button>
          </div>
        </form>
      </section>

      <!-- 反馈列表：可切换全部用户公开反馈与我的反馈 -->
      <section class="card p-6">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-2">
            <h2 class="text-base font-semibold">{{ scope === 'all' ? text.allTitle : text.mineTitle }}</h2>
            <span v-if="items.length" class="text-xs tabular-nums text-gray-400 dark:text-dark-500">
              {{ items.length }}
            </span>
          </div>
          <div class="flex rounded-lg border border-gray-200 p-0.5 dark:border-dark-600" role="tablist">
            <button
              v-for="option in scopes"
              :key="option"
              type="button"
              role="tab"
              :aria-selected="scope === option"
              class="rounded-md px-3 py-1 text-xs font-medium transition-colors"
              :class="
                scope === option
                  ? 'bg-primary-50 text-primary-600 dark:bg-primary-500/10 dark:text-primary-300'
                  : 'text-gray-500 hover:text-gray-700 dark:text-dark-400 dark:hover:text-dark-200'
              "
              @click="switchScope(option)"
            >
              {{ option === 'all' ? text.tabAll : text.tabMine }}
            </button>
          </div>
        </div>

        <p v-if="loading" class="mt-4 text-sm text-gray-400 dark:text-dark-500">...</p>
        <p v-else-if="!items.length" class="mt-4 text-sm text-gray-500 dark:text-dark-400">
          {{ scope === 'all' ? text.allEmpty : text.mineEmpty }}
        </p>
        <ul v-else class="mt-4 divide-y divide-gray-100 dark:divide-dark-700">
          <li v-for="item in items" :key="item.id" class="py-4 first:pt-0 last:pb-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="rounded-md bg-gray-100 px-2 py-0.5 text-xs font-medium text-gray-600 dark:bg-dark-700 dark:text-dark-300">
                {{ text.categories[item.category] || item.category }}
              </span>
              <span class="rounded-md bg-primary-50 px-2 py-0.5 text-xs font-medium text-primary-600 dark:bg-primary-500/10 dark:text-primary-300">
                {{ text.status[item.status] || item.status }}
              </span>
              <span v-if="scope === 'all'" class="text-xs text-gray-500 dark:text-dark-400">
                {{ item.username || text.anonymous }}
              </span>
              <span class="ml-auto text-xs tabular-nums text-gray-400 dark:text-dark-500">
                {{ formatTime(item.created_at) }}
              </span>
            </div>
            <p class="mt-2 whitespace-pre-wrap break-words text-sm text-gray-800 dark:text-dark-100">
              {{ item.content }}
            </p>
            <p v-if="item.contact" class="mt-1 text-xs text-gray-400 dark:text-dark-500">
              {{ item.contact }}
            </p>
          </li>
        </ul>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores'
import { extractApiErrorMessage } from '@/utils/apiError'
import { listFeedback, submitFeedback, type FeedbackCategory, type FeedbackItem, type FeedbackScope } from './api'
import { useFeedbackI18n } from './i18n'

const categories: FeedbackCategory[] = ['suggestion', 'bug', 'experience', 'other']
const scopes: FeedbackScope[] = ['all', 'mine']
const { t: text } = useFeedbackI18n()
const appStore = useAppStore()

const category = ref<FeedbackCategory>('suggestion')
const content = ref('')
const contact = ref('')
const submitting = ref(false)
const loading = ref(false)
const scope = ref<FeedbackScope>('all')
const items = ref<FeedbackItem[]>([])

const canSubmit = computed(() => Array.from(content.value.trim()).length >= 5)

function resetForm() {
  category.value = 'suggestion'
  content.value = ''
  contact.value = ''
}

function formatTime(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString()
}

async function loadItems() {
  loading.value = true
  try {
    items.value = await listFeedback(scope.value)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, text.value.allTitle))
  } finally {
    loading.value = false
  }
}

function switchScope(next: FeedbackScope) {
  if (scope.value === next) return
  scope.value = next
  void loadItems()
}

async function handleSubmit() {
  if (!canSubmit.value) {
    appStore.showError(text.value.contentTooShort)
    return
  }
  submitting.value = true
  try {
    await submitFeedback({
      category: category.value,
      content: content.value.trim(),
      contact: contact.value.trim()
    })
    appStore.showSuccess(text.value.success)
    resetForm()
    await loadItems()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, text.value.contentTooShort))
  } finally {
    submitting.value = false
  }
}

onMounted(loadItems)
</script>
