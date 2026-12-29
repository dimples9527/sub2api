<template>
  <BaseDialog :show="show" title="上游账号与分组" width="extra-wide" @close="emit('close')">
    <div class="spa-dialog supplier-management-page">
      <div class="spa-toolbar">
        <div class="spa-filter" role="group" aria-labelledby="spa-provider-label">
          <span id="spa-provider-label" class="sr-only">供应商筛选</span>
          <span class="spa-filter-label">供应商</span>
          <Select
            v-model="selectedProviderId"
            class="w-56"
            :options="providerSelectOptions"
            :searchable="false"
          />
        </div>
        <button
          class="sp-button small"
          type="button"
          data-test="supplier-accounts-dialog-sync"
          :disabled="syncing || !selectedProviderId"
          @click="handleSyncKeys"
        >
          {{ syncing ? '同步中…' : '同步密钥' }}
        </button>
      </div>

      <div v-if="loading" class="spa-empty">加载上游账号中…</div>
      <div v-else-if="sections.length === 0" class="spa-empty">
        当前供应商下没有活跃上游账号；可在上游创建同名密钥后点击「同步密钥」复核
      </div>
      <div v-else class="spa-sections">
        <section
          v-for="section in sections"
          :key="section.providerId"
          class="spa-section"
          :data-test="`supplier-accounts-section-${section.providerId}`"
        >
          <header class="spa-section-head">
            <button
              class="spa-section-toggle"
              type="button"
              :aria-expanded="!collapsed[section.providerId]"
              @click="toggleSection(section.providerId)"
            >
              <span aria-hidden="true">{{ collapsed[section.providerId] ? '▸' : '▾' }}</span>
              <span :class="['mk-provider-cell', supplierTone(section.providerId).chip]">
                <span :class="['sp-provider-dot', supplierTone(section.providerId).dot]" aria-hidden="true"></span>
                <span class="sp-entity">{{ section.providerName || '—' }}</span>
              </span>
            </button>
            <div class="spa-section-meta">
              <span :class="['sp-status', sectionEnabled(section.providerId) ? 'good' : 'info']">
                <i></i>{{ sectionEnabled(section.providerId) ? '已启用' : '已停用' }}
              </span>
              <span class="sp-sub">活跃密钥 {{ section.items.length }} 个</span>
            </div>
          </header>

          <div v-if="!collapsed[section.providerId]" class="spa-table">
            <div class="spa-row spa-row-head">
              <span>上游密钥名</span>
              <span>所属分组</span>
              <span>状态 / 倍率</span>
              <span>本地账号</span>
              <span>最近同步</span>
            </div>
            <div v-for="account in section.items" :key="account.id" class="spa-row">
              <div class="spa-key-cell">
                <span class="sp-account-key" :title="account.name || account.upstream_account_key">
                  {{ account.name || account.upstream_account_key || '—' }}
                </span>
                <span v-if="account.upstream_account_key" class="sp-sub" :title="account.upstream_account_key">
                  {{ account.upstream_account_key }}
                </span>
              </div>
              <div class="spa-group-cell">
                <span>{{ account.group_name || '—' }}</span>
                <span
                  v-if="effectiveAccountPlatform(account)"
                  :class="['sp-platform-badge', platformBadgeClass(effectiveAccountPlatform(account))]"
                >
                  {{ platformLabel(effectiveAccountPlatform(account)) }}
                </span>
              </div>
              <div class="spa-status-cell">
                <span class="sp-local-status good">活跃</span>
                <span class="sp-account-rate">{{ formatRate(account.rate_multiplier) }}</span>
              </div>
              <div class="spa-local-cell" :title="localAccountName(account)">
                {{ localAccountName(account) || '未匹配本地账号' }}
              </div>
              <div class="sp-sub">{{ formatTime(account.last_seen_at) }}</div>
            </div>
          </div>
        </section>
      </div>
    </div>

    <template #footer>
      <div class="spa-footer">
        <span>共 {{ sections.length }} 个供应商 · {{ items.length }} 个活跃上游密钥</span>
        <button class="sp-button small" type="button" data-test="supplier-accounts-dialog-close" @click="emit('close')">
          关闭
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import { listSupplierAccounts, syncProvider, type SupplierProviderAccount } from '@/api/admin/supplierProviderData'
import type { CustomPlatform } from '@/api/admin/customPlatforms'
import type { SupplierProvider } from '@/api/admin/supplierProviders'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { ensureCustomPlatformLabels, resolvePlatformDisplayLabel as platformLabel } from '@/utils/customPlatformLabels'
import { platformBadgeClass } from '@/utils/platformColors'

interface Props {
  show: boolean
  providerId: number
  providers: SupplierProvider[]
  customPlatforms: CustomPlatform[]
}

const props = defineProps<Props>()
const emit = defineEmits<{ (e: 'close'): void }>()

const SUPPLIER_TONES = [
  { chip: 'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-300', dot: 'bg-sky-500' },
  { chip: 'border-orange-500/30 bg-orange-500/10 text-orange-700 dark:text-orange-300', dot: 'bg-orange-500' },
  { chip: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300', dot: 'bg-emerald-500' },
  { chip: 'border-violet-500/30 bg-violet-500/10 text-violet-700 dark:text-violet-300', dot: 'bg-violet-500' },
  { chip: 'border-rose-500/30 bg-rose-500/10 text-rose-700 dark:text-rose-300', dot: 'bg-rose-500' },
  { chip: 'border-cyan-500/30 bg-cyan-500/10 text-cyan-700 dark:text-cyan-300', dot: 'bg-cyan-500' },
  { chip: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300', dot: 'bg-amber-500' },
  { chip: 'border-indigo-500/30 bg-indigo-500/10 text-indigo-700 dark:text-indigo-300', dot: 'bg-indigo-500' },
] as const

const appStore = useAppStore()
const selectedProviderId = ref<number>(0)
const items = ref<SupplierProviderAccount[]>([])
const loading = ref(false)
const syncing = ref(false)
const collapsed = ref<Record<number, boolean>>({})
let requestToken = 0
let skipProviderWatch = false

const providerSelectOptions = computed<SelectOption[]>(() => [
  { value: 0, label: '全部供应商' },
  ...props.providers.map(provider => ({ value: provider.id, label: provider.name })),
])

const sections = computed(() => {
  const grouped = new Map<number, SupplierProviderAccount[]>()
  for (const account of items.value) {
    const list = grouped.get(account.provider_id) || []
    list.push(account)
    grouped.set(account.provider_id, list)
  }
  return Array.from(grouped.entries())
    .sort((a, b) => a[0] - b[0])
    .map(([providerId, accountItems]) => ({
      providerId,
      providerName: accountItems[0]?.provider_name || props.providers.find(p => p.id === providerId)?.name || '',
      items: accountItems,
    }))
})

function supplierTone(providerId: number) {
  return SUPPLIER_TONES[Math.abs(providerId) % SUPPLIER_TONES.length]
}

function sectionEnabled(providerId: number): boolean {
  const provider = props.providers.find(item => item.id === providerId)
  return provider ? provider.enabled !== false : true
}

function effectiveAccountPlatform(account: SupplierProviderAccount): string {
  return account.effective_platform || account.platform || ''
}

function localAccountName(account: SupplierProviderAccount): string {
  if (account.local_account_name) return account.local_account_name
  const name = (account.name || account.upstream_account_key || '').trim()
  if (!name) return ''
  const provider = props.providers.find(item => item.id === account.provider_id)
  const prefix = provider?.account_name_prefix?.trim()
  if (prefix) return prefix.endsWith('-') ? `${prefix}${name}` : `${prefix}-${name}`
  const providerName = (provider?.name || account.provider_name || '').trim()
  return providerName ? `${providerName}-${name}` : name
}

function formatRate(value?: number | null): string {
  if (value == null) return '—'
  return `${Number(value).toFixed(2)}x`
}

function formatTime(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return date.toLocaleString('zh-CN')
}

function toggleSection(providerId: number) {
  collapsed.value = { ...collapsed.value, [providerId]: !collapsed.value[providerId] }
}

async function loadAccounts() {
  const token = ++requestToken
  loading.value = true
  try {
    const collected: SupplierProviderAccount[] = []
    const pageSize = 200
    for (let page = 1; page <= 10; page++) {
      const result = await listSupplierAccounts({
        provider_id: selectedProviderId.value || undefined,
        active: true,
        page,
        page_size: pageSize,
      })
      if (token !== requestToken) return
      collected.push(...(result.items || []))
      if (collected.length >= (result.total || 0) || (result.items || []).length < pageSize) break
    }
    items.value = collected
  } catch (err) {
    if (token !== requestToken) return
    items.value = []
    appStore.showError(extractApiErrorMessage(err, '加载上游账号失败'))
  } finally {
    if (token === requestToken) loading.value = false
  }
}

async function handleSyncKeys() {
  if (syncing.value || !selectedProviderId.value) return
  syncing.value = true
  try {
    const result = await syncProvider(selectedProviderId.value, 'accounts')
    appStore.showSuccess(`上游密钥同步${result.status === 'failed' ? '失败，请查看同步日志' : '完成'}`)
    await loadAccounts()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '同步上游密钥失败'))
  } finally {
    syncing.value = false
  }
}

watch(
  () => props.show,
  show => {
    if (show) {
      skipProviderWatch = true
      selectedProviderId.value = props.providerId || 0
      collapsed.value = {}
      void ensureCustomPlatformLabels()
      void loadAccounts()
      void nextTick(() => { skipProviderWatch = false })
    }
  },
)

watch(selectedProviderId, () => {
  if (props.show && !skipProviderWatch) void loadAccounts()
})
</script>

<style scoped>
.spa-dialog.supplier-management-page {
  --sp-panel: #ffffff;
  --sp-panel-2: #f9fafb;
  --sp-line: #e5e7eb;
  --sp-soft: #f1f5f9;
  --sp-text: #111827;
  --sp-muted: #64748b;
  --sp-green: #16a34a;
  --sp-blue: #2563eb;
  --sp-cyan: #0891b2;
  min-height: 0;
  padding: 0;
  background: transparent;
}
:global(.dark) .spa-dialog.supplier-management-page {
  --sp-panel: #1f2937;
  --sp-panel-2: #111827;
  --sp-line: #374151;
  --sp-soft: #374151;
  --sp-text: #f9fafb;
  --sp-muted: #9ca3af;
  --sp-green: #4ade80;
  --sp-blue: #60a5fa;
  --sp-cyan: #22d3ee;
}

.spa-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.75rem 1rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.75rem;
  background: var(--sp-panel);
  margin-bottom: 0.75rem;
}

.spa-filter {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.spa-filter-label {
  color: var(--sp-muted);
  font-size: 0.8125rem;
}

.spa-sections {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.spa-section {
  border: 1px solid var(--sp-line);
  border-radius: 0.75rem;
  background: var(--sp-panel);
  overflow: hidden;
}

.spa-section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.625rem 0.875rem;
  background: var(--sp-soft);
}

.spa-section-toggle {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: var(--sp-muted);
  cursor: pointer;
}

.mk-provider-cell {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  border-width: 1px;
  border-radius: 0.55rem;
  padding: 0.2rem 0.5rem;
}

.spa-section-meta {
  display: flex;
  align-items: center;
  gap: 0.625rem;
}

.spa-status.good {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  border-radius: 0.35rem;
  padding: 0.1rem 0.45rem;
  background: color-mix(in srgb, var(--sp-green) 10%, var(--sp-panel));
  color: var(--sp-green);
  font-size: 0.75rem;
}
.spa-status.good i {
  width: 0.35rem;
  height: 0.35rem;
  border-radius: 9999px;
  background: currentColor;
}

.spa-table {
  overflow-x: auto;
}

.spa-row {
  display: grid;
  grid-template-columns: 1.15fr 1.1fr 0.8fr 1.4fr 0.9fr;
  gap: 0.5rem;
  align-items: center;
  padding: 0.55rem 0.875rem;
  border-top: 1px solid var(--sp-line);
  min-width: 620px;
}

.spa-row-head {
  border-top: 0;
  background: var(--sp-panel-2);
  color: var(--sp-muted);
  font-size: 0.75rem;
}

.spa-key-cell,
.spa-group-cell,
.spa-status-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.15rem;
  min-width: 0;
}

.spa-status-cell {
  flex-direction: row;
  align-items: center;
  gap: 0.4rem;
}

.spa-local-cell {
  overflow: hidden;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.8125rem;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.spa-empty {
  padding: 2.5rem 1rem;
  border: 1px dashed var(--sp-line);
  border-radius: 0.75rem;
  color: var(--sp-muted);
  text-align: center;
  font-size: 0.875rem;
}

.spa-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  color: var(--sp-muted);
  font-size: 0.8125rem;
}

.sp-entity {
  color: var(--sp-text);
  font-weight: 600;
}

.sp-sub {
  color: var(--sp-muted);
  font-size: 0.75rem;
}

.sp-provider-dot {
  width: 0.5rem;
  height: 0.5rem;
  flex: 0 0 auto;
  border-radius: 9999px;
}

.sp-account-key {
  overflow: hidden;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.8125rem;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-platform-badge {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  border-width: 1px;
  border-radius: 0.3rem;
  padding: 0.05rem 0.35rem;
  font-size: 0.6875rem;
  font-weight: 700;
  line-height: 1rem;
}

.sp-local-status {
  display: inline-flex;
  align-items: center;
  border: 1px solid var(--sp-line);
  border-radius: 0.4rem;
  padding: 0.12rem 0.45rem;
  background: var(--sp-panel-2);
  font-size: 0.75rem;
  white-space: nowrap;
}

.sp-local-status.good {
  border-color: color-mix(in srgb, var(--sp-green) 28%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 8%, var(--sp-panel));
  color: var(--sp-green);
}

.sp-account-rate {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.8125rem;
  font-weight: 600;
}
</style>
