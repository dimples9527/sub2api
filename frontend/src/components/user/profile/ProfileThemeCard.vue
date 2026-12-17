<template>
  <div class="card p-5">
    <div class="flex items-center justify-between gap-4">
      <div class="flex min-w-0 items-center gap-4">
        <div class="flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-xl bg-primary-100 text-primary-600 dark:bg-primary-900/30 dark:text-primary-400">
          <Icon name="sparkles" size="md" />
        </div>
        <div class="min-w-0">
          <h3 class="font-semibold text-gray-900 dark:text-white">
            {{ t('theme.profileCard.title') }}
          </h3>
          <p class="truncate text-sm text-gray-500 dark:text-dark-400">
            {{ t('theme.profileCard.hint') }}
          </p>
        </div>
      </div>
      <router-link to="/theme" class="btn btn-secondary flex-shrink-0">
        {{ t('theme.profileCard.enter') }}
        <Icon name="arrowRight" size="sm" />
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
</script>
