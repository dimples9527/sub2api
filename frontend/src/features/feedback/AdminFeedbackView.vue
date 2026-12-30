<template>
  <AppLayout>
    <div class="mx-auto max-w-5xl space-y-6">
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
            <h1 class="text-xl font-bold tracking-tight sm:text-2xl">{{ text.adminTitle }}</h1>
            <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">{{ text.adminSubtitle }}</p>
          </div>
        </div>
      </section>

      <!-- 筛选栏 -->
      <section class="card p-5">
        <form class="grid gap-3 sm:grid-cols-2 lg:grid-cols-[auto_auto_minmax(0,1fr)_auto_auto]" @submit.prevent="loadList(1)">
          <select v-model="filters.status" class="input" :aria-label="text.statusLabel" @change="loadList(1)">
            <option value="">{{ text.allStatus }}</option>
            <option v-for="status in statuses" :key="status" :value="status">
              {{ text.status[status] }}
            </option>
          </select>

          <select v-model="filters.category" class="input" :aria-label="text.categoryLabel" @change="loadList(1)">
            <option value="">{{ text.allCategories }}</option>
            <option v-for="category in categories" :key="category" :value="category">
              {{ text.categories[category] }}
            </option>
          </select>

          <input
            v-model="filters.keyword"
            type="search"
            :placeholder="text.keywordPlaceholder"
            :aria-label="text.keywordPlaceholder"
            class="input w-full"
          />

          <button type="submit" class="btn btn-primary">{{ text.search }}</button>
          <button type="button" class="btn btn-secondary" @click="resetFilters">{{ text.searchReset }}</button>
        </form>
      </section>

      <!-- 反馈列表 -->
      <section class="card p-6">
        <div class="flex items-center justify-between">
          <h2 class="text-base font-semibold">{{ text.title }}</h2>
          <span class="text-xs tabular-nums text-gray-400 dark:text-dark-500">
            {{ text.totalCount.replace('{count}', String(total)) }}
          </span>
        </div>

        <p v-if="loading" class="mt-4 text-sm text-gray-400 dark:text-dark-500">...</p>
        <p v-else-if="!items.length" class="mt-4 text-sm text-gray-500 dark:text-dark-400">
          {{ text.adminEmpty }}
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
              <span class="text-xs text-gray-500 dark:text-dark-400">
                {{ text.userLabel }}: {{ item.username || `#${item.user_id}` }}
              </span>
              <span class="ml-auto text-xs tabular-nums text-gray-400 dark:text-dark-500">
                {{ formatTime(item.created_at) }}
              </span>
            </div>

            <p class="mt-2 whitespace-pre-wrap break-words text-sm text-gray-800 dark:text-dark-100">
              {{ item.content }}
            </p>

            <div class="mt-3 flex flex-wrap items-center gap-3">
              <p v-if="item.contact" class="text-xs text-gray-500 dark:text-dark-400">
                {{ item.contact }}
              </p>
              <p v-if="item.updated_at" class="text-xs text-gray-400 dark:text-dark-500">
                {{ text.updatedAt }}: {{ formatTime(item.updated_at) }}
              </p>
              <label class="ml-auto flex items-center gap-2 text-xs text-gray-500 dark:text-dark-400">
                {{ text.statusLabel }}
                <select
                  class="input w-28 py-1 text-xs"
                  :value="item.status"
                  :disabled="updatingId === item.id"
                  @change="handleStatusChange(item, $event)"
                >
                  <option v-for="status in statuses" :key="status" :value="status">
                    {{ text.status[status] }}
                  </option>
                </select>
              </label>
            </div>
          </li>
        </ul>

        <div v-if="pages > 1" class="mt-5 flex items-center justify-between border-t border-gray-100 pt-4 dark:border-dark-700">
          <button type="button" class="btn btn-secondary" :disabled="page <= 1 || loading" @click="loadList(page - 1)">
            {{ text.prevPage }}
          </button>
          <span class="text-xs tabular-nums text-gray-400 dark:text-dark-500">
            {{ text.pageInfo.replace('{page}', String(page)).replace('{pages}', String(pages)) }}
          </span>
          <button type="button" class="btn btn-secondary" :disabled="page >= pages || loading" @click="loadList(page + 1)">
            {{ text.nextPage }}
          </button>
        </div>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores'
import { extractApiErrorMessage } from '@/utils/apiError'
import { type FeedbackCategory, type FeedbackItem } from './api'
import { listAdminFeedback, updateFeedbackStatus, type FeedbackAdminListParams, type FeedbackStatus } from './adminApi'
import { useFeedbackI18n } from './i18n'

const categories: FeedbackCategory[] = ['suggestion', 'bug', 'experience', 'other']
const statuses: FeedbackStatus[] = ['pending', 'processing', 'resolved', 'closed']
const { t: text } = useFeedbackI18n()
const appStore = useAppStore()

const filters = reactive<{ status: FeedbackStatus | ''; category: FeedbackCategory | ''; keyword: string }>({
  status: '',
  category: '',
  keyword: ''
})
const items = ref<FeedbackItem[]>([])
const total = ref(0)
const page = ref(1)
const pages = ref(1)
const loading = ref(false)
const updatingId = ref<number | null>(null)

function formatTime(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString()
}

function resetFilters() {
  filters.status = ''
  filters.category = ''
  filters.keyword = ''
  loadList(1)
}

async function loadList(targetPage = 1) {
  loading.value = true
  try {
    const params: FeedbackAdminListParams = {
      status: filters.status,
      category: filters.category,
      keyword: filters.keyword.trim(),
      page: targetPage,
      page_size: 20
    }
    const result = await listAdminFeedback(params)
    items.value = result.items
    total.value = result.total
    page.value = result.page
    pages.value = Math.max(1, result.pages)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, text.value.adminTitle))
  } finally {
    loading.value = false
  }
}

async function handleStatusChange(item: FeedbackItem, event: Event) {
  const select = event.target as HTMLSelectElement
  const status = select.value as FeedbackStatus
  const previous = item.status
  if (status === previous) return

  updatingId.value = item.id
  try {
    await updateFeedbackStatus(item.id, status)
    item.status = status
    appStore.showSuccess(text.value.statusUpdated)
  } catch (err) {
    select.value = previous
    appStore.showError(extractApiErrorMessage(err, text.value.statusUpdated))
  } finally {
    updatingId.value = null
  }
}

onMounted(() => loadList(1))
</script>
