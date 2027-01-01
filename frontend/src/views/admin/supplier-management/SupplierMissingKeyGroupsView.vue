<template>
  <SupplierModuleLayout>
    <AdminSectionTabs
      :tabs="supplierAccountTabs"
      active="/admin/supplier-management/missing-key-groups"
      aria-label="账号视图切换"
    />

    <section class="mk-scope-toolbar" aria-label="供应商范围与查看模式">
      <div class="mk-scope-group" role="group" aria-label="供应商范围">
        <span class="mk-scope-label">供应商范围</span>
        <button
          v-for="option in providerScopeOptions"
          :key="option.value"
          class="mk-scope-tab"
          :class="{ active: providerScope === option.value }"
          type="button"
          :data-test="`missing-key-provider-scope-${option.value}`"
          @click="setProviderScope(option.value)"
        >
          {{ option.label }}
        </button>
      </div>
      <div class="mk-scope-group" role="group" aria-label="查看模式">
        <span class="mk-scope-label">查看模式</span>
        <button
          v-for="option in viewModeOptions"
          :key="option.value"
          class="mk-scope-tab"
          :class="{ active: viewMode === option.value }"
          type="button"
          :data-test="`missing-key-view-mode-${option.value}`"
          @click="setViewMode(option.value)"
        >
          {{ option.label }}
        </button>
      </div>
    </section>

    <section class="mk-filter-toolbar" aria-label="上游分组筛选">
      <div class="mk-provider-tags" role="group" aria-label="按供应商筛选">
        <span class="mk-scope-label">供应商</span>
        <button
          v-for="option in providerOptions"
          :key="option.value"
          class="mk-provider-tag"
          :class="{ active: providerID === option.value }"
          type="button"
          :data-test="`missing-key-provider-filter-${option.value}`"
          @click="providerID = option.value"
        >
          {{ option.label }}
        </button>
      </div>
      <div class="mk-filter-fields">
        <div class="mk-filter-control" role="group" aria-labelledby="mk-search-label">
          <span id="mk-search-label" class="sr-only">搜索上游分组</span>
          <Input
            v-model="search"
            class="w-full"
            placeholder="搜索上游分组名称或 Key"
          />
        </div>
        <div class="mk-filter-control" role="group" aria-labelledby="mk-platform-label">
          <span id="mk-platform-label" class="sr-only">平台</span>
          <Select
            v-model="platformFilter"
            class="w-full"
            :options="platformFilterOptions"
            :searchable="false"
          />
        </div>
        <div class="mk-filter-control" role="group" aria-labelledby="mk-scope-label">
          <span id="mk-scope-label" class="sr-only">分组范围</span>
          <Select
            v-model="groupScope"
            class="w-full"
            :options="groupScopeOptions"
            :searchable="false"
          />
        </div>
        <div class="mk-filter-control" role="group" aria-labelledby="mk-key-status-label">
          <span id="mk-key-status-label" class="sr-only">密钥状态</span>
          <Select
            v-model="keyStatusFilter"
            class="w-full"
            :options="keyStatusFilterOptions"
            :searchable="false"
          />
        </div>
      </div>
      <div class="mk-filter-actions">
        <button
          class="sp-button small"
          type="button"
          data-test="missing-key-groups-reset"
          :disabled="loading || !hasActiveFilters"
          @click="resetFilters"
        >
          重置筛选
        </button>
        <button
          class="sp-button small"
          type="button"
          data-test="missing-key-groups-refresh"
          :disabled="loading"
          @click="reload"
        >
          {{ loading ? '刷新中…' : '刷新' }}
        </button>
      </div>
    </section>

    <section class="sp-panel mk-panel">
      <header class="sp-panel-head">
        <div class="sp-panel-title">
          <span class="sp-section-index">01</span>
          <div>
            <h2>{{ viewMode === 'missing' ? '未在上游创建对应密钥的分组' : '供应商所有上游分组' }}</h2>
            <span>
              {{ scopeLabel }} · {{ viewModeLabel }} · 共 {{ total }} 个分组 / {{ providerSections.length }} 个供应商
            </span>
          </div>
        </div>
        <span class="sp-status info">第 {{ sectionPage }} / {{ sectionPageCount }} 页</span>
      </header>

      <div v-if="loading && items.length === 0" class="sp-panel-body sp-empty-state">加载上游分组中…</div>
      <div v-else-if="visibleSections.length === 0" class="sp-panel-body sp-empty-state">
        当前筛选下没有匹配的上游分组；可切换顶部标签或「分组范围」查看其它记录
      </div>
      <div v-else class="mk-sections" data-test="missing-key-group-sections">
        <section
          v-for="section in visibleSections"
          :key="section.providerId"
          class="mk-section"
          :data-test="`missing-key-section-${section.providerId}`"
        >
          <header class="mk-section-head">
            <div class="mk-section-identity">
              <button
                class="mk-section-toggle"
                type="button"
                :aria-expanded="!collapsed[section.providerId]"
                :data-test="`missing-key-toggle-${section.providerId}`"
                @click="toggleSection(section.providerId)"
              >
                <span class="mk-section-caret" aria-hidden="true">{{ collapsed[section.providerId] ? '▸' : '▾' }}</span>
              </button>
              <button
                type="button"
                :class="['mk-provider-cell', supplierTone(section.providerId).chip]"
                :data-test="`missing-key-provider-open-${section.providerId}`"
                :title="`在新窗口打开供应商「${section.providerName || '—'}」配置`"
                @click="openProviderInNewTab(section.providerId)"
              >
                <span :class="['sp-provider-dot', supplierTone(section.providerId).dot]" aria-hidden="true"></span>
                <span class="sp-entity">{{ section.providerName || '—' }}</span>
              </button>
            </div>
            <div class="mk-section-meta">
              <span :class="['sp-status', section.enabled ? 'good' : 'info']">
                <i></i>{{ section.enabled ? '已启用' : '已停用' }}
              </span>
              <span class="sp-sub">分组 {{ section.groupCount }} · 未创建密钥 {{ section.missingKeyCount }}</span>
            </div>
          </header>

          <div v-if="!collapsed[section.providerId]" class="mk-table">
            <div class="mk-row mk-row-head">
              <span>上游分组</span>
              <span>推荐上游密钥 / 本地账号匹配</span>
              <span>上游状态 / 倍率</span>
              <span>上游密钥状态</span>
              <span>同步信息</span>
              <span>操作</span>
            </div>
            <div v-for="group in section.items" :key="group.id" class="mk-row" :data-test="`missing-key-row-${group.id}`">
              <div class="mk-group-identity">
                <span class="sp-account-avatar" aria-hidden="true">{{ groupInitial(group) }}</span>
                <div class="sp-account-copy">
                  <div
                    class="sp-entity mk-platform-text"
                    :style="platformNameStyle(group)"
                    :title="group.name || group.upstream_group_key"
                  >
                    {{ group.name || '未命名分组' }}
                  </div>
                  <div class="sp-account-meta">
                    <span
                      v-if="effectivePlatform(group)"
                      :class="['sp-platform-badge', platformBadgeClass(effectivePlatform(group))]"
                    >
                      {{ platformLabel(effectivePlatform(group)) }}
                    </span>
                    <span v-else class="sp-account-muted">平台未识别</span>
                    <span class="sp-account-key" :title="group.upstream_group_key">
                      {{ group.upstream_group_key || '—' }}
                    </span>
                  </div>
                </div>
              </div>

              <div class="mk-key-name-cell">
                <span
                  class="sp-account-key mk-key-name mk-platform-text"
                  :style="platformNameStyle(group)"
                  :title="`推荐上游密钥：${expectedKeyName(group) || '—'}`"
                >
                  推荐密钥：{{ expectedKeyName(group) || '—' }}
                </span>
                <div class="mk-local-match">
                  <span :class="['sp-match-badge', localAccountMatchTone(group)]">
                    {{ localAccountMatchBadge(group) }}
                  </span>
                  <span
                    class="sp-sub mk-platform-text mk-local-account-name"
                    :style="platformNameStyle(group)"
                    :title="localAccountMatchTitle(group)"
                  >
                    {{ localAccountMatchText(group) }}
                  </span>
                </div>
              </div>

              <div class="mk-status-rate-cell">
                <span class="sp-local-status" :class="statusTone(group.statusLabel)">{{ group.statusLabel }}</span>
                <span :class="['sp-account-rate', platformTextClass(effectivePlatform(group))]">
                  {{ formatRate(group.rate_multiplier) }}
                </span>
              </div>

              <div class="mk-key-status-cell">
                <span class="sp-status" :class="keyStatusTone(group)">
                  <i></i>{{ keyStatusLabel(group) }}
                </span>
                <small class="sp-sub">上游活跃密钥 {{ group.account_count || 0 }} 个</small>
                <small class="sp-sub">{{ keyStatusDetail(group) }}</small>
              </div>

              <div class="mk-sync-cell">
                <span class="sp-sub">分组同步：{{ groupSyncLabel(group.group_sync_status) }}</span>
                <span class="sp-sub">密钥同步：{{ accountSyncLabel(group.key_sync_status) }}</span>
                <span class="sp-sub">最近出现：{{ formatTime(group.last_seen_at) }}</span>
                <span v-if="!group.active && group.inactive_at" class="sp-sub">
                  移除时间：{{ formatTime(group.inactive_at) }}
                </span>
              </div>

              <div class="mk-actions">
                <button
                  class="sp-button small"
                  type="button"
                  :disabled="syncingProviderId === group.provider_id"
                  :title="`重新同步供应商「${group.provider_name || '—'}」的上游密钥`"
                  @click.stop="syncKeys(group.provider_id)"
                >
                  {{ syncingProviderId === group.provider_id ? '同步中…' : '同步密钥' }}
                </button>
                <button
                  class="sp-button small"
                  type="button"
                  data-test="missing-key-open-accounts-dialog"
                  title="查看该供应商的上游账号列表"
                  @click.stop="openAccountsDialog(group.provider_id)"
                >
                  上游账号
                </button>
              </div>
            </div>
          </div>
        </section>
      </div>

      <div class="mk-pagination-row">
        <span class="sp-sub">
          按供应商分组展示 · 每页 {{ sectionPageSize }} 个供应商
        </span>
        <div class="mk-page-controls">
          <button
            class="sp-button small"
            type="button"
            :disabled="sectionPage <= 1"
            @click="sectionPage -= 1"
          >
            上一页
          </button>
          <span class="sp-sub">{{ sectionPage }} / {{ sectionPageCount }}</span>
          <button
            class="sp-button small"
            type="button"
            :disabled="sectionPage >= sectionPageCount"
            @click="sectionPage += 1"
          >
            下一页
          </button>
        </div>
      </div>
    </section>

    <SupplierProviderAccountsDialog
      :show="accountsDialogOpen"
      :provider-id="accountsDialogProviderId"
      :providers="providers"
      :custom-platforms="customPlatforms"
      @close="accountsDialogOpen = false"
    />
  </SupplierModuleLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  listSupplierGroups,
  syncProvider,
  type SupplierProviderGroup,
} from '@/api/admin/supplierProviderData'
import { customPlatformsAPI, type CustomPlatform } from '@/api/admin/customPlatforms'
import supplierProvidersAPI, { type SupplierProvider } from '@/api/admin/supplierProviders'
import AdminSectionTabs from '@/components/admin/AdminSectionTabs.vue'
import { supplierAccountTabs } from '@/components/admin/supplier-management/supplierSectionTabs'
import { SupplierModuleLayout } from '@/components/admin/supplier-management'
import SupplierProviderAccountsDialog from '@/components/admin/supplier-management/SupplierProviderAccountsDialog.vue'
import Input from '@/components/common/Input.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { resolvePlatformColor, updateCustomPlatformColors } from '@/utils/customPlatformColors'
import { ensureCustomPlatformLabels, resolvePlatformDisplayLabel as platformLabel } from '@/utils/customPlatformLabels'
import { platformBadgeClass, platformTextClass } from '@/utils/platformColors'
import { buildPlatformOptions } from '@/utils/platformOptions'

type GroupScope = 'active' | 'removed' | 'all'
type KeyStatusFilter = '' | 'not_created' | 'unknown'
type ProviderScope = 'enabled' | 'all'
type ViewMode = 'missing' | 'all_groups'

interface ProviderSection {
  providerId: number
  providerName: string
  enabled: boolean
  groupCount: number
  missingKeyCount: number
  items: DisplayGroup[]
}

interface DisplayGroup extends SupplierProviderGroup {
  statusLabel: string
}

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

const SECTION_PAGE_SIZE = 3

const appStore = useAppStore()
const router = useRouter()
const providers = ref<SupplierProvider[]>([])
const customPlatforms = ref<CustomPlatform[]>([])
const items = ref<DisplayGroup[]>([])
const total = ref(0)
const loading = ref(false)
const syncingProviderId = ref<number | null>(null)
const providerScope = ref<ProviderScope>('enabled')
const viewMode = ref<ViewMode>('missing')
const sectionPage = ref(1)
const sectionPageSize = SECTION_PAGE_SIZE
const collapsed = ref<Record<number, boolean>>({})
const accountsDialogOpen = ref(false)
const accountsDialogProviderId = ref(0)
const search = ref('')
const providerID = ref(0)
const platformFilter = ref('')
const groupScope = ref<GroupScope>('active')
const keyStatusFilter = ref<KeyStatusFilter>('not_created')
let searchTimer: number | undefined
let requestToken = 0

const providerScopeOptions: Array<{ value: ProviderScope; label: string }> = [
  { value: 'enabled', label: '已启用供应商' },
  { value: 'all', label: '全部供应商' },
]

const viewModeOptions: Array<{ value: ViewMode; label: string }> = [
  { value: 'missing', label: '未创建密钥上游分组' },
  { value: 'all_groups', label: '供应商所有分组' },
]

const groupScopeOptions: SelectOption[] = [
  { value: 'active', label: '当前可用分组' },
  { value: 'removed', label: '已移除分组' },
  { value: 'all', label: '全部分组' },
]

const keyStatusFilterOptions: SelectOption[] = [
  { value: 'not_created', label: '未创建密钥' },
  { value: 'unknown', label: '无法确认密钥' },
  { value: '', label: '全部密钥状态' },
]

const providerOptions = computed<Array<{ value: number; label: string }>>(() => [
  { value: 0, label: '全部供应商' },
  ...providers.value.map(provider => ({ value: provider.id, label: provider.name })),
])

const platformFilterOptions = computed<SelectOption[]>(() => [
  { value: '', label: '全部平台' },
  ...buildPlatformOptions(customPlatforms.value),
])

const scopeLabel = computed(() => providerScope.value === 'enabled' ? '已启用供应商' : '全部供应商')
const viewModeLabel = computed(() => viewMode.value === 'missing' ? '未创建密钥上游分组' : '供应商所有分组')

const hasActiveFilters = computed(() =>
  Boolean(search.value.trim() || providerID.value || platformFilter.value)
  || providerScope.value !== 'enabled'
  || viewMode.value !== 'missing'
  || groupScope.value !== 'active'
  || keyStatusFilter.value !== 'not_created',
)

const providerSections = computed<ProviderSection[]>(() => {
  const grouped = new Map<number, DisplayGroup[]>()
  for (const group of items.value) {
    const list = grouped.get(group.provider_id) || []
    list.push(group)
    grouped.set(group.provider_id, list)
  }
  return Array.from(grouped.entries())
    .sort((a, b) => a[0] - b[0])
    .map(([providerId, groupItems]) => {
      const provider = providers.value.find(item => item.id === providerId)
      return {
        providerId,
        providerName: groupItems[0]?.provider_name || provider?.name || '',
        enabled: provider ? provider.enabled !== false : true,
        groupCount: groupItems.length,
        missingKeyCount: groupItems.filter(group => group.key_status === 'not_created').length,
        items: groupItems,
      }
    })
})

const sectionPageCount = computed(() => Math.max(1, Math.ceil(providerSections.value.length / sectionPageSize)))

const visibleSections = computed(() =>
  providerSections.value.slice((sectionPage.value - 1) * sectionPageSize, sectionPage.value * sectionPageSize),
)

function supplierTone(providerId: number) {
  return SUPPLIER_TONES[Math.abs(providerId) % SUPPLIER_TONES.length]
}

/** 在新窗口打开供应商配置页并定位到该供应商（复用供应商管理页既有的 provider_id 参数）。 */
function openProviderInNewTab(providerId: number) {
  const id = Number(providerId)
  if (!Number.isInteger(id) || id <= 0) return
  const href = router.resolve({ name: 'AdminSupplierProviders', query: { provider_id: String(id) } }).href
  window.open(href, '_blank', 'noopener,noreferrer')
}

function groupInitial(group: SupplierProviderGroup): string {
  const label = (group.name || group.upstream_group_key || '?').trim()
  return label.slice(0, 1).toUpperCase()
}

function effectivePlatform(group: SupplierProviderGroup): string {
  return group.effective_platform || group.local_group_platform || group.upstream_platform || ''
}

/** 分组名、推荐密钥名与推荐本地账号名跟随有效平台色；平台未识别时保持默认文字色。 */
function platformNameStyle(group: SupplierProviderGroup): Record<string, string> {
  const platform = effectivePlatform(group)
  return platform ? { '--mk-platform-color': resolvePlatformColor(platform) } : {}
}

function expectedKeyName(group: SupplierProviderGroup): string {
  return (group.name || group.upstream_group_key || '').trim()
}

function expectedLocalAccountName(group: SupplierProviderGroup): string {
  const key = expectedKeyName(group)
  if (!key) return ''
  const provider = providers.value.find(item => item.id === group.provider_id)
  const prefix = provider?.account_name_prefix?.trim()
  if (prefix) return prefix.endsWith('-') ? `${prefix}${key}` : `${prefix}-${key}`
  const providerName = (provider?.name || group.provider_name || '').trim()
  return providerName ? `${providerName}-${key}` : key
}

/** 本地账号匹配徽标：优先展示后端按同一套命名规则匹配的结果，未匹配才展示推荐名称。 */
function localAccountMatchTone(group: SupplierProviderGroup): string {
  if (group.local_account_match_status === 'matched') return 'matched'
  if (group.local_account_match_status === 'conflict') return 'conflict'
  return 'unmatched'
}

function localAccountMatchBadge(group: SupplierProviderGroup): string {
  if (group.local_account_match_status === 'matched') return '本地账号已存在'
  if (group.local_account_match_status === 'conflict') {
    return `匹配冲突（${group.local_account_match_count || 0}）`
  }
  return '本地未找到'
}

function localAccountMatchText(group: SupplierProviderGroup): string {
  if (group.local_account_match_status === 'matched') {
    const name = group.local_account_name || expectedLocalAccountName(group) || '—'
    const status = localAccountStatusLabel(group.local_account_status)
    return status && status !== '启用' ? `本地账号：${name}（${status}）` : `本地账号：${name}`
  }
  if (group.local_account_match_status === 'conflict') {
    return `命中 ${group.local_account_match_count || 0} 个本地账号`
  }
  return `推荐：${expectedLocalAccountName(group) || '—'}`
}

function localAccountStatusLabel(status?: string): string {
  const value = (status || '').trim().toLowerCase()
  if (!value || value === 'active') return value ? '启用' : ''
  if (value === 'disabled' || value === 'inactive') return '停用'
  if (value === 'error') return '异常'
  return (status || '').trim()
}

function localAccountMatchTitle(group: SupplierProviderGroup): string {
  if (group.local_account_match_status === 'matched') {
    return `按供应商命名规则匹配到本地账号「${group.local_account_name || expectedLocalAccountName(group) || '—'}」`
  }
  if (group.local_account_match_status === 'conflict') {
    return `按供应商命名规则匹配到 ${group.local_account_match_count || 0} 个本地账号，无法唯一确认`
  }
  return `按供应商命名规则未找到本地账号，推荐名称：${expectedLocalAccountName(group) || '—'}`
}

function upstreamStatusLabel(group: SupplierProviderGroup): string {
  if (!group.active) return '上游已移除'
  const rawStatus = group.raw_status?.trim().toLowerCase()
  if (!rawStatus || ['active', 'enabled', 'normal', 'success', '有效'].includes(rawStatus)) return '当前可用'
  if (['disabled', 'inactive'].includes(rawStatus)) return '上游停用'
  return group.raw_status.trim()
}

function statusTone(label: string): string {
  if (label === '当前可用') return 'good'
  if (['上游已移除', '上游停用'].includes(label)) return 'bad'
  return 'info'
}

function keyStatusLabel(group: SupplierProviderGroup): string {
  if (group.key_status === 'created') return '已创建密钥'
  if (group.key_status === 'not_created') return '未创建密钥'
  return '无法确认'
}

function keyStatusTone(group: SupplierProviderGroup): string {
  if (group.key_status === 'created') return 'good'
  if (group.key_status === 'not_created') return 'warn'
  return 'info'
}

function keyStatusDetail(group: SupplierProviderGroup): string {
  if (group.key_status === 'created') return '上游已有同名活跃密钥'
  if (group.key_status === 'not_created') return '尚无同名活跃密钥'
  if (group.key_sync_status === 'running') return '密钥同步中'
  if (group.key_sync_status === 'failed') return '最近同步失败'
  if (group.key_sync_status === 'partial') return '最近同步部分成功'
  if (group.key_sync_status === 'skipped') return '最近同步已跳过'
  return '尚未同步'
}

function groupSyncLabel(status: SupplierProviderGroup['group_sync_status']): string {
  if (status === 'success') return '成功'
  if (status === 'running') return '同步中'
  if (status === 'failed') return '失败'
  return '从未同步'
}

function accountSyncLabel(status: SupplierProviderGroup['key_sync_status']): string {
  if (status === 'success') return '成功'
  if (status === 'partial') return '部分成功'
  if (status === 'running') return '同步中'
  if (status === 'failed') return '失败'
  if (status === 'skipped') return '已跳过'
  return '从未同步'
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

function withDisplayFields(rows: SupplierProviderGroup[]): DisplayGroup[] {
  return rows.map(group => ({ ...group, statusLabel: upstreamStatusLabel(group) }))
}

function toggleSection(providerId: number) {
  collapsed.value = { ...collapsed.value, [providerId]: !collapsed.value[providerId] }
}

function setProviderScope(scope: ProviderScope) {
  if (providerScope.value === scope) return
  providerScope.value = scope
  sectionPage.value = 1
}

function setViewMode(mode: ViewMode) {
  viewMode.value = mode
  keyStatusFilter.value = mode === 'missing' ? 'not_created' : ''
  sectionPage.value = 1
}

function openAccountsDialog(providerId: number) {
  accountsDialogProviderId.value = providerId
  accountsDialogOpen.value = true
}

async function loadGroups() {
  const token = ++requestToken
  loading.value = true
  try {
    const params = {
      key_status: keyStatusFilter.value || undefined,
      provider_id: providerID.value || undefined,
      provider_enabled: providerScope.value === 'enabled' ? true : undefined,
      platform: platformFilter.value || undefined,
      active: groupScope.value === 'active' ? true : groupScope.value === 'removed' ? false : undefined,
      search: search.value.trim() || undefined,
      page_size: 200,
    }
    const collected: DisplayGroup[] = []
    for (let page = 1; page <= 20; page++) {
      const result = await listSupplierGroups({ ...params, page })
      if (token !== requestToken) return
      collected.push(...withDisplayFields(result.items || []))
      total.value = result.total || 0
      if (collected.length >= total.value || (result.items || []).length < 200) break
    }
    items.value = collected
    if (sectionPage.value > sectionPageCount.value) sectionPage.value = sectionPageCount.value
  } catch (err) {
    if (token !== requestToken) return
    items.value = []
    total.value = 0
    appStore.showError(extractApiErrorMessage(err, '加载上游分组失败'))
  } finally {
    if (token === requestToken) loading.value = false
  }
}

function reload() {
  void loadGroups()
}

async function syncKeys(providerId: number) {
  if (syncingProviderId.value !== null || !providerId) return
  syncingProviderId.value = providerId
  try {
    const result = await syncProvider(providerId, 'accounts')
    appStore.showSuccess(`上游密钥同步${result.status === 'failed' ? '失败，请查看同步日志' : '完成'}`)
    await loadGroups()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '同步上游密钥失败'))
  } finally {
    syncingProviderId.value = null
  }
}

function resetFilters() {
  search.value = ''
  providerID.value = 0
  platformFilter.value = ''
  groupScope.value = 'active'
  setProviderScope('enabled')
  setViewMode('missing')
}

watch(
  [search, providerID, platformFilter, groupScope, keyStatusFilter, providerScope],
  () => {
    window.clearTimeout(searchTimer)
    searchTimer = window.setTimeout(() => {
      sectionPage.value = 1
      reload()
    }, 250)
  },
)

watch(keyStatusFilter, value => {
  viewMode.value = value === 'not_created' ? 'missing' : 'all_groups'
})

watch(
  () => [sectionPage.value, sectionPageCount.value],
  ([page, count]) => {
    if (count > 0 && page > count) sectionPage.value = count
  },
)

onMounted(async () => {
  await Promise.all([
    ensureCustomPlatformLabels(),
    customPlatformsAPI.list()
      .then(list => {
        customPlatforms.value = list
        updateCustomPlatformColors(list)
      })
      .catch(() => {}),
    supplierProvidersAPI.list({ page: 1, page_size: 200 }).then(result => { providers.value = result.items }).catch(() => {}),
  ])
  await loadGroups()
})

onBeforeUnmount(() => {
  window.clearTimeout(searchTimer)
})
</script>

<style scoped>
.mk-scope-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 1.25rem;
  margin-bottom: 0.75rem;
}

.mk-scope-group {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.375rem;
}

.mk-scope-label {
  color: var(--sp-muted);
  font-size: 0.8125rem;
  margin-right: 0.25rem;
}

.mk-scope-tab {
  border: 1px solid var(--sp-line);
  border-radius: 0.45rem;
  padding: 0.3rem 0.7rem;
  background: var(--sp-panel);
  color: var(--sp-muted);
  font-size: 0.8125rem;
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease, color 0.15s ease;
}

.mk-scope-tab:hover {
  border-color: var(--sp-green, #22c55e);
}

.mk-scope-tab.active {
  border-color: var(--sp-blue, #2563eb);
  background: color-mix(in srgb, var(--sp-blue, #2563eb) 10%, var(--sp-panel));
  color: var(--sp-blue, #2563eb);
  font-weight: 600;
}

.mk-filter-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  margin-bottom: 1rem;
  padding: 0.875rem 1rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.75rem;
  background: var(--sp-panel);
  box-shadow: var(--sp-shadow);
}

/* 供应商筛选改为胶囊标签组：全部供应商 + 各供应商，选中态与顶部标签口径一致。 */
.mk-provider-tags {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.375rem;
  width: 100%;
  max-height: 5.5rem;
  overflow-y: auto;
  padding-bottom: 0.625rem;
  margin-bottom: 0.125rem;
  border-bottom: 1px solid var(--sp-soft);
}

.mk-provider-tag {
  border: 1px solid var(--sp-line);
  border-radius: 9999px;
  padding: 0.22rem 0.65rem;
  background: var(--sp-panel-2);
  color: var(--sp-muted);
  font-size: 0.75rem;
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease, color 0.15s ease;
}

.mk-provider-tag:hover {
  border-color: var(--sp-blue, #2563eb);
  color: var(--sp-blue, #2563eb);
}

.mk-provider-tag.active {
  border-color: var(--sp-blue, #2563eb);
  background: color-mix(in srgb, var(--sp-blue, #2563eb) 14%, var(--sp-panel));
  color: var(--sp-blue, #2563eb);
  font-weight: 600;
}

.mk-filter-fields {
  display: flex;
  flex: 1 1 640px;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.625rem;
}

.mk-filter-control {
  width: 10.5rem;
  min-width: 0;
}

.mk-filter-control:first-child {
  width: 14rem;
}

.mk-filter-actions {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.mk-panel-head {
  min-height: 4rem;
}

.mk-sections {
  display: flex;
  flex-direction: column;
}

.mk-section {
  border-top: 1px solid var(--sp-soft);
}

.mk-section:first-child {
  border-top: 0;
}

.mk-section-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.625rem 1rem;
  background: var(--sp-soft);
}

.mk-section-identity {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.mk-section-toggle {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
}

.mk-section-caret {
  color: var(--sp-muted);
  font-size: 0.8125rem;
}

.mk-provider-cell {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 0.625rem;
  border-width: 1px;
  border-radius: 0.55rem;
  padding: 0.3rem 0.55rem;
  cursor: pointer;
  font: inherit;
  transition: filter 0.15s ease;
}

.mk-provider-cell:hover {
  filter: brightness(1.08);
}

.mk-provider-cell:focus-visible {
  outline: 2px solid var(--sp-green, #22c55e);
  outline-offset: 2px;
}

.mk-provider-cell .sp-entity {
  color: inherit;
}

.mk-section-meta {
  display: flex;
  align-items: center;
  gap: 0.625rem;
}

.mk-section-meta .sp-status.good,
.mk-section-meta .sp-status.info {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
}

.mk-section-meta .sp-status i {
  display: inline-block;
  width: 0.4rem;
  height: 0.4rem;
  border-radius: 9999px;
  background: currentColor;
}

.mk-table {
  overflow-x: auto;
}

.mk-row {
  display: grid;
  grid-template-columns: minmax(220px, 1.35fr) minmax(210px, 1.35fr) minmax(110px, 0.85fr) minmax(145px, 1.05fr) minmax(180px, 1.15fr) minmax(170px, 1.05fr);
  gap: 0.625rem;
  align-items: start;
  padding: 0.625rem 1rem;
  border-top: 1px solid var(--sp-soft);
}

.mk-row-head {
  border-top: 0;
  background: var(--sp-panel-2);
  color: var(--sp-muted);
  font-size: 0.75rem;
  align-items: center;
}

.mk-group-identity {
  display: flex;
  align-items: center;
  gap: 0.625rem;
  min-width: 0;
}

.sp-account-avatar {
  display: inline-flex;
  width: 2rem;
  height: 2rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border: 1px solid color-mix(in srgb, var(--sp-cyan) 24%, var(--sp-line));
  border-radius: 0.5rem;
  background: color-mix(in srgb, var(--sp-cyan) 8%, var(--sp-panel-2));
  color: var(--sp-cyan);
  font-size: 0.75rem;
  font-weight: 800;
}

.sp-account-copy {
  min-width: 0;
}

.sp-account-meta {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 0.375rem;
  margin-top: 0.2rem;
}

.sp-platform-badge {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  border-width: 1px;
  border-radius: 0.3rem;
  padding: 0.08rem 0.35rem;
  font-size: 0.625rem;
  font-weight: 700;
  line-height: 1rem;
}

.sp-account-key {
  max-width: 12rem;
  overflow: hidden;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 分组名、推荐密钥名与推荐本地账号名都跟随平台类型色；混入当前文字色保证明暗主题对比度。
   用 scoped 选择器而非 Tailwind text-*，避免被全局 .sp-entity / .sp-sub 的 color 覆盖。 */
.mk-platform-text {
  color: color-mix(in srgb, var(--mk-platform-color, var(--sp-text)) 82%, var(--sp-text));
}

.mk-key-name-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.2rem;
  min-width: 0;
}

.mk-key-name-cell > span {
  max-width: 100%;
}

.mk-key-name {
  font-size: 0.8125rem;
  font-weight: 600;
}

.mk-local-match {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.3rem;
  min-width: 0;
  max-width: 100%;
}

.mk-local-account-name {
  min-width: 0;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-match-badge {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  border: 1px solid var(--sp-soft);
  border-radius: 999px;
  padding: 0.1rem 0.45rem;
  background: var(--sp-panel-2);
  color: var(--sp-muted);
  font-size: 0.6875rem;
  font-weight: 600;
  line-height: 1.1rem;
  white-space: nowrap;
}

.sp-match-badge.matched {
  border-color: color-mix(in srgb, var(--sp-green) 28%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 8%, var(--sp-panel));
  color: var(--sp-green);
}

.sp-match-badge.unmatched {
  color: var(--sp-muted);
}

.sp-match-badge.conflict {
  border-color: color-mix(in srgb, var(--sp-amber, #d97706) 32%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber, #d97706) 8%, var(--sp-panel));
  color: var(--sp-amber, #d97706);
}

.mk-status-rate-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.25rem;
}

.sp-local-status {
  display: inline-flex;
  align-items: center;
  border: 1px solid var(--sp-soft);
  border-radius: 0.4rem;
  padding: 0.22rem 0.5rem;
  background: var(--sp-panel-2);
  color: var(--sp-muted);
  font-size: 0.75rem;
  line-height: 1.2;
  white-space: nowrap;
}

.sp-local-status.good {
  border-color: color-mix(in srgb, var(--sp-green) 28%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 8%, var(--sp-panel));
  color: var(--sp-green);
}

.sp-local-status.bad {
  color: var(--sp-muted);
}

.sp-local-status.info {
  border-color: color-mix(in srgb, var(--sp-blue) 28%, var(--sp-line));
  color: var(--sp-blue);
}

.sp-account-rate {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.8125rem;
  font-weight: 600;
}

.sp-account-muted {
  color: var(--sp-muted);
  font-size: 0.75rem;
}

.mk-key-status-cell,
.mk-sync-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.2rem;
}

.mk-key-status-cell .sp-status i {
  display: inline-block;
  width: 0.4rem;
  height: 0.4rem;
  border-radius: 9999px;
  background: currentColor;
}

.mk-actions {
  display: flex;
  align-items: center;
  gap: 0.375rem;
  flex-wrap: wrap;
}

.mk-pagination-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.75rem 1rem;
  border-top: 1px solid var(--sp-soft);
}

.mk-page-controls {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.sp-empty-state {
  color: var(--sp-muted);
  font-size: 0.875rem;
}

@media (max-width: 900px) {
  .mk-filter-control,
  .mk-filter-control:first-child {
    width: calc(50% - 0.3125rem);
  }
}
</style>
