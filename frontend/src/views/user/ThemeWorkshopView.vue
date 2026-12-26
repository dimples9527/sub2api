<template>
  <AppLayout>
    <div class="mx-auto max-w-[1100px] space-y-6">
      <!-- 页面头部 -->
      <div class="page-header flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 class="page-title">{{ t('theme.title') }}</h1>
          <p class="page-description">{{ t('theme.subtitle') }}</p>
        </div>
        <button type="button" class="btn btn-secondary" @click="confirmReset">
          <Icon name="refresh" size="sm" />
          {{ t('theme.actions.reset') }}
        </button>
      </div>

      <!-- 标签切换 -->
      <div class="tabs w-fit">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          type="button"
          class="tab"
          :class="{ 'tab-active': activeTab === tab.key }"
          @click="activeTab = tab.key"
        >
          {{ t(tab.labelKey) }}
        </button>
      </div>

      <!-- 主题配置 -->
      <div v-if="activeTab === 'appearance'" class="space-y-6">
        <!-- 预设主题 -->
        <section class="card p-5 sm:p-6">
          <div class="mb-4">
            <h2 class="text-base font-semibold text-gray-900 dark:text-white">
              {{ t('theme.presets.title') }}
            </h2>
            <p class="input-hint mt-1">{{ t('theme.presets.hint') }}</p>
          </div>

          <div v-for="group in presetGroups" :key="group.key" class="mb-5 last:mb-0">
            <div class="mb-2 flex items-center gap-2">
              <span class="inline-block h-3.5 w-1 rounded-full bg-primary-500" />
              <h3 class="text-xs font-semibold uppercase tracking-wide text-gray-500 dark:text-dark-400">
                {{ t(group.labelKey) }}
              </h3>
            </div>
            <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
              <button
                v-for="preset in group.presets"
                :key="preset.id"
                type="button"
                class="group relative overflow-hidden rounded-xl border-2 text-left transition-all duration-200 hover:-translate-y-0.5 focus:outline-none focus:ring-2 focus:ring-primary-500/50"
                :class="
                  themeStore.presetId === preset.id
                    ? 'border-primary-500 shadow-lg shadow-primary-500/20'
                    : 'border-transparent hover:border-gray-200 dark:hover:border-dark-600'
                "
                @click="themeStore.setPreset(preset.id)"
              >
                <!-- 渐变预览 -->
                <div class="h-20 w-full" :style="presetGradient(preset)" />
                <!-- 渐变主题角标 -->
                <span
                  v-if="preset.rainbow || preset.to"
                  class="absolute left-1.5 top-1.5 rounded bg-black/35 px-1.5 py-0.5 text-[10px] font-medium text-white backdrop-blur-sm"
                >
                  {{ preset.rainbow ? t('theme.presets.rainbowBadge') : t('theme.presets.groups.bold') }}
                </span>
                <!-- 选中角标 -->
                <span
                  v-if="themeStore.presetId === preset.id"
                  class="absolute right-2 top-2 flex h-5 w-5 items-center justify-center rounded-full bg-white/90 text-primary-600 shadow"
                >
                  <Icon name="check" size="xs" :stroke-width="2.5" />
                </span>
                <!-- 名称 -->
                <div class="flex items-center justify-between gap-1 bg-gray-50 px-2.5 py-2 dark:bg-dark-800/60">
                  <span class="truncate text-xs font-medium text-gray-700 dark:text-gray-200">
                    {{ t(`theme.presets.${preset.nameKey}`) }}
                  </span>
                </div>
              </button>
            </div>
          </div>
        </section>

        <!-- 自定义主色 + 外观模式 -->
        <div class="grid gap-6 lg:grid-cols-2">
          <section class="card p-5 sm:p-6">
            <h2 class="text-base font-semibold text-gray-900 dark:text-white">
              {{ t('theme.custom.title') }}
            </h2>
            <p class="input-hint mt-1">{{ t('theme.custom.hint') }}</p>

            <div class="mt-4 flex flex-wrap items-center gap-4">
              <label class="relative flex h-12 w-12 cursor-pointer items-center justify-center overflow-hidden rounded-xl border border-gray-200 shadow-sm dark:border-dark-600">
                <span class="h-full w-full" :style="{ background: currentAccentColor }" />
                <input
                  type="color"
                  class="absolute inset-0 h-full w-full cursor-pointer opacity-0"
                  :value="currentAccentColor"
                  :aria-label="t('theme.custom.picker')"
                  @input="onColorInput"
                />
              </label>
              <div class="flex flex-col">
                <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('theme.custom.current') }}</span>
                <span class="font-mono text-sm font-medium text-gray-800 dark:text-gray-200">
                  {{ currentAccentColor.toUpperCase() }}
                </span>
              </div>
            </div>

            <p class="mt-5 mb-2 text-xs font-medium text-gray-500 dark:text-dark-400">
              {{ t('theme.custom.quickColors') }}
            </p>
            <div class="grid grid-cols-4 gap-2 sm:grid-cols-8">
              <button
                v-for="color in quickColors"
                :key="color.hex"
                type="button"
                class="group flex flex-col items-center gap-1.5 rounded-lg p-1 transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500/50"
                :aria-label="`${color.name} ${color.hex}`"
                :aria-pressed="isQuickActive(color.hex)"
                :title="color.hex"
                @click="themeStore.setCustomColor(color.hex)"
              >
                <span
                  class="h-8 w-8 rounded-lg border-2 transition-transform group-hover:scale-110"
                  :class="isQuickActive(color.hex) ? 'border-primary-500' : 'border-white dark:border-dark-700 shadow'"
                  :style="{ background: color.hex }"
                />
                <span
                  class="text-[11px] leading-none"
                  :class="
                    isQuickActive(color.hex)
                      ? 'font-medium text-primary-600 dark:text-primary-400'
                      : 'text-gray-600 dark:text-gray-300'
                  "
                >
                  {{ color.name }}
                </span>
              </button>
            </div>
            <p v-if="themeStore.presetId === 'custom'" class="mt-3 text-xs font-medium text-primary-600 dark:text-primary-400">
              {{ t('theme.custom.customActive') }}
            </p>
          </section>

          <section class="card p-5 sm:p-6">
            <h2 class="text-base font-semibold text-gray-900 dark:text-white">
              {{ t('theme.appearance.darkModeTitle') }}
            </h2>
            <p class="input-hint mt-1">{{ t('theme.appearance.darkModeHint') }}</p>
            <div class="tabs mt-4">
              <button
                v-for="m in modes"
                :key="m.value"
                type="button"
                class="tab flex-1"
                :class="{ 'tab-active': themeStore.mode === m.value }"
                @click="themeStore.setMode(m.value)"
              >
                {{ t(m.labelKey) }}
              </button>
            </div>

            <div class="mt-5 border-t border-gray-100 pt-5 dark:border-dark-700/50">
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ t('theme.appearance.intensityTitle') }}
              </h3>
              <p class="input-hint mt-1">{{ t('theme.appearance.intensityHint') }}</p>
              <div class="tabs mt-3">
                <button
                  v-for="item in intensities"
                  :key="item.value"
                  type="button"
                  class="tab flex-1"
                  :class="{ 'tab-active': themeStore.intensity === item.value }"
                  @click="themeStore.setIntensity(item.value)"
                >
                  {{ t(item.labelKey) }}
                </button>
              </div>
            </div>
          </section>
        </div>
      </div>

      <!-- 文字效果 -->
      <div v-else class="space-y-6">
        <section class="card p-5 sm:p-6">
          <h2 class="text-base font-semibold text-gray-900 dark:text-white">
            {{ t('theme.typography.title') }}
          </h2>
          <p class="input-hint mt-1">{{ t('theme.typography.hint') }}</p>
          <div class="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-4">
            <button
              v-for="(level, index) in themeStore.fontSizes"
              :key="level"
              type="button"
              class="rounded-xl border-2 px-3 py-3 text-center transition-all focus:outline-none focus:ring-2 focus:ring-primary-500/50"
              :class="
                themeStore.fontSizeLevel === index
                  ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                  : 'border-gray-200 hover:border-gray-300 dark:border-dark-600 dark:hover:border-dark-500'
              "
              @click="themeStore.setFontSize(index as 0 | 1 | 2 | 3)"
            >
              <span class="block font-semibold text-gray-800 dark:text-gray-100" :style="{ fontSize: `${level + 2}px` }">
                {{ t(`theme.typography.levels.${fontSizeLevelKeys[index]}`) }}
              </span>
              <span class="mt-1 block text-xs text-gray-400">{{ level }}px</span>
            </button>
          </div>
        </section>

        <section class="card p-5 sm:p-6">
          <h3 class="mb-3 text-sm font-medium text-gray-500 dark:text-dark-400">
            {{ t('theme.typography.previewTitle') }}
          </h3>
          <div class="rounded-xl border border-gray-100 bg-gray-50/60 p-5 dark:border-dark-700 dark:bg-dark-900/40">
            <p class="font-semibold text-gray-900 dark:text-white">{{ t('theme.title') }}</p>
            <p class="mt-2 leading-relaxed text-gray-600 dark:text-gray-300">
              {{ t('theme.typography.previewText') }}
            </p>
            <button type="button" class="btn btn-primary mt-4">{{ t('theme.tabs.appearance') }}</button>
          </div>
        </section>
      </div>

      <!-- 底部提示 -->
      <p class="text-xs leading-relaxed text-gray-400 dark:text-dark-500">
        {{ t('theme.footer') }}
      </p>
    </div>

    <ConfirmDialog
      :show="showResetConfirm"
      :title="t('theme.actions.reset')"
      :message="t('theme.actions.resetConfirm')"
      @confirm="doReset"
      @cancel="showResetConfirm = false"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import {
  useThemeStore,
  resolvePalette,
  RAINBOW_CARD_GRADIENT,
  type ThemeMode,
  type ThemeIntensity,
  type ThemePreset
} from '@/stores/theme'

const { t } = useI18n()
const appStore = useAppStore()
const themeStore = useThemeStore()

type TabKey = 'appearance' | 'typography'
const activeTab = ref<TabKey>('appearance')
const tabs = [
  { key: 'appearance' as TabKey, labelKey: 'theme.tabs.appearance' },
  { key: 'typography' as TabKey, labelKey: 'theme.tabs.typography' }
]

const presetGroups = [
  {
    key: 'classic',
    labelKey: 'theme.presets.groups.classic',
    presets: themeStore.presets.filter((p) => p.group !== 'bold')
  },
  {
    key: 'bold',
    labelKey: 'theme.presets.groups.bold',
    presets: themeStore.presets.filter((p) => p.group === 'bold')
  }
]

const modes: { value: ThemeMode; labelKey: string }[] = [
  { value: 'system', labelKey: 'theme.appearance.system' },
  { value: 'light', labelKey: 'theme.appearance.light' },
  { value: 'dark', labelKey: 'theme.appearance.dark' }
]

const intensities: { value: ThemeIntensity; labelKey: string }[] = [
  { value: 'standard', labelKey: 'theme.appearance.standard' },
  { value: 'tint', labelKey: 'theme.appearance.tint' },
  { value: 'vivid', labelKey: 'theme.appearance.vivid' }
]

const quickColors = [
  { name: '星灰绿', hex: '#003D37' },
  { name: '洒蓝', hex: '#182876' },
  { name: '晶石紫', hex: '#690DAD' },
  { name: '霓虹粉', hex: '#EA6097' },
  { name: '胭脂红', hex: '#9D1F2F' },
  { name: '火星橙', hex: '#EB6127' },
  { name: '枫叶橙', hex: '#F6AB00' },
  { name: '春叶绿', hex: '#6FBA2C' }
]

const fontSizeLevelKeys = ['standard', 'large', 'larger', 'largest'] as const

const currentAccentColor = computed(() => {
  if (themeStore.presetId === 'custom') return themeStore.customColor || '#14b8a6'
  return themeStore.currentPreset.base
})

function rgbTripletToHex(triplet: string): string {
  const [r, g, b] = triplet.split(' ').map(Number)
  return `#${[r, g, b].map((n) => n.toString(16).padStart(2, '0')).join('')}`
}

function presetGradient(preset: ThemePreset): Record<string, string> {
  // 七彩流光直接铺开赤橙黄绿青蓝紫；双色主题两端保留纯色块；纯色主题保持同色系深浅渐变
  if (preset.rainbow) return { background: RAINBOW_CARD_GRADIENT }
  if (preset.to) {
    return {
      background: `linear-gradient(115deg, ${preset.base} 0%, ${preset.base} 30%, ${preset.to} 70%, ${preset.to} 100%)`
    }
  }
  const palette = resolvePalette(preset)
  const from = rgbTripletToHex(palette[300])
  const via = rgbTripletToHex(palette[400])
  const to = rgbTripletToHex(palette[700])
  return { background: `linear-gradient(120deg, ${from} 0%, ${via} 50%, ${to} 100%)` }
}

function isQuickActive(color: string): boolean {
  return currentAccentColor.value.toLowerCase() === color.toLowerCase()
}

function onColorInput(event: Event): void {
  const value = (event.target as HTMLInputElement).value
  if (value) themeStore.setCustomColor(value)
}

const showResetConfirm = ref(false)
function confirmReset(): void {
  showResetConfirm.value = true
}
function doReset(): void {
  themeStore.reset()
  showResetConfirm.value = false
  appStore.showSuccess(t('theme.actions.resetDone'))
}
</script>
