<template>
  <nav
    class="admin-section-tabs mb-4 flex flex-wrap items-center gap-1 rounded-xl border border-gray-200 bg-white p-1 dark:border-dark-700 dark:bg-dark-900"
    :aria-label="ariaLabel || '页面切换'"
  >
    <router-link
      v-for="tab in tabs"
      :key="tab.to"
      :to="tab.to"
      class="rounded-lg px-3 py-1.5 text-sm font-medium transition-colors"
      :class="
        tab.to === active
          ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
          : 'text-gray-600 hover:bg-gray-100 hover:text-gray-900 dark:text-dark-300 dark:hover:bg-dark-800 dark:hover:text-white'
      "
      :aria-current="tab.to === active ? 'page' : undefined"
    >
      {{ tab.label }}
    </router-link>
  </nav>
</template>

<script setup lang="ts">
import type { AdminSectionTab } from './adminSectionTabs'

defineProps<{
  tabs: AdminSectionTab[]
  active: string
  ariaLabel?: string
}>()
</script>
