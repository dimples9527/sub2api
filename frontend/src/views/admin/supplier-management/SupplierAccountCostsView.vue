<template>
  <SupplierModuleLayout>
    <AdminSectionTabs
      :tabs="supplierCostTabs"
      active="/admin/supplier-management/account-costs"
      aria-label="成本分析视图切换"
    />
    <header class="sp-page-head">
      <div>
        <div class="sp-eyebrow">供应商管理 / 账号成本</div>
        <h1>账号成本明细</h1>
        <p class="sp-subtitle">按天记录上游 key 的当日扣费与本地账号的实际花费。收益 = 本地花费 − 上游花费，负数表示这笔在倒亏；亏损额超过账号阈值会触发预警。</p>
      </div>
      <div class="sp-controls">
        <span v-if="lastLoadedAt" class="sp-data-note">更新于 {{ lastLoadedAt }}</span>
        <button class="sp-button ghost" type="button" data-test="account-alert-settings-button" @click="openAlertSettings">预警阈值</button>
        <button class="sp-button primary" type="button" :disabled="loading" @click="reload">{{ loading ? '刷新中…' : '刷新数据' }}</button>
      </div>
    </header>

    <section class="sp-metric-grid account-cost-metrics" aria-label="账号成本摘要">
      <article class="sp-metric-card sp-blue">
        <div class="sp-metric-label">上游成本合计</div>
        <div class="sp-metric-value">{{ formatCost(summary.upstream_cost) }}</div>
        <div class="sp-metric-foot">当前筛选范围内的上游扣费</div>
      </article>
      <article class="sp-metric-card sp-green">
        <div class="sp-metric-label">本地成本合计</div>
        <div class="sp-metric-value">{{ formatCost(summary.local_cost) }}</div>
        <div class="sp-metric-foot">本地账号成本（订阅套餐按实付/额度比例折算）</div>
      </article>
      <article class="sp-metric-card sp-amber">
        <div class="sp-metric-label">收益合计</div>
        <div class="sp-metric-value" :class="profitTone(summary.profit)">{{ formatSignedCost(summary.profit) }}</div>
        <div class="sp-metric-foot">正数代表上游多扣</div>
      </article>
      <article class="sp-metric-card sp-violet">
        <div class="sp-metric-label">亏损预警天数</div>
        <div class="sp-metric-value">{{ summary.loss_alert_days }}</div>
        <div class="sp-metric-foot">本地有值且上游高于本地的行数</div>
      </article>
      <article class="sp-metric-card sp-gray">
        <div class="sp-metric-label">涉及账号</div>
        <div class="sp-metric-value">{{ summary.account_count }}</div>
        <div class="sp-metric-foot">出现成本记录的账号数</div>
      </article>
    </section>

    <section class="sp-panel account-cost-filter-panel" aria-label="账号成本筛选">
      <button
        class="account-cost-filter-toggle"
        type="button"
        :aria-expanded="!filtersCollapsed"
        data-test="account-cost-filter-toggle"
        @click="toggleFilters"
      >
        <span>筛选条件</span>
        <span class="account-cost-filter-chevron" :class="{ 'is-open': !filtersCollapsed }" aria-hidden="true"></span>
      </button>
      <div v-show="!filtersCollapsed" class="account-cost-filters">
        <Select v-model="filters.providerId" :options="providerOptions" clearable aria-label="供应商" placeholder="全部供应商" @change="applyFilters" />
        <Input v-model="filters.search" aria-label="账号" placeholder="搜索账号名或上游标识" @keyup.enter="applyFilters" />
        <Input v-model="filters.startDate" type="date" aria-label="开始日期" label="开始日期" @change="applyFilters" />
        <Input v-model="filters.endDate" type="date" aria-label="结束日期" label="结束日期" @change="applyFilters" />
        <label class="account-cost-switch">
          <span>只看亏损预警</span>
          <Toggle v-model="filters.onlyOverrun" @update:model-value="applyFilters" />
        </label>
        <button class="sp-button ghost" type="button" :disabled="loading" @click="resetFilters">重置筛选</button>
      </div>
    </section>

    <section class="sp-panel">
      <header class="sp-panel-head">
        <div class="sp-panel-title">
          <span class="sp-section-index">01</span>
          <div>
            <h2>成本明细</h2>
            <span>共 {{ total }} 条记录，金额保留两位小数</span>
          </div>
        </div>
        <span class="sp-status info">第 {{ page }} / {{ pageCount }} 页</span>
      </header>
      <div v-if="isNarrow" class="cost-mobile">
        <div class="cost-mobile-sort">
          <Select v-model="mobileCostSort" :options="costSortOptions" :searchable="false" aria-label="排序方式" />
        </div>
        <article v-for="row in items" :key="row.row_key" class="cost-card" data-test="cost-card">
          <div class="cost-card-head">
            <span class="cost-card-date">{{ row.stat_date }}</span>
            <span class="sp-status" :class="alertTone(row)">{{ alertLabel(row) }}</span>
          </div>
          <div class="cost-card-title">{{ row.account_name || '—' }}</div>
          <div class="cost-card-sub">{{ row.provider_name }} · 上游标识 {{ row.upstream_account_key || '—' }}</div>
          <div class="cost-card-metrics">
            <div><span>上游</span><strong>{{ formatCost(row.upstream_cost) }}</strong></div>
            <div><span>本地</span><strong>{{ formatCost(row.local_cost) }}</strong></div>
            <div><span>收益</span><strong :class="profitTone(row.profit)">{{ formatSignedCost(row.profit) }}</strong></div>
          </div>
        </article>
        <div v-if="!items.length && !loading" class="sp-panel-body sp-empty-state">所选范围内没有成本记录；新部署需要等「供应商账号成本同步」任务至少跑一轮</div>
      </div>
      <DataTable
        v-else
        :key="costTableSortKey"
        :columns="costColumns"
        :data="items"
        :loading="loading"
        row-key="row_key"
        server-side-sort
        :default-sort-key="costSortBy"
        :default-sort-order="costSortOrder"
        :virtualize-threshold="500"
        @sort="handleCostSort"
      >
        <template #cell-stat_date="{ row }">{{ row.stat_date }}</template>
        <template #cell-account_name="{ row }">
          <div class="sp-entity">{{ row.account_name || '—' }}</div>
          <div class="sp-sub">上游标识 {{ row.upstream_account_key || '—' }}</div>
        </template>
        <template #cell-upstream_cost="{ row }">{{ formatCost(row.upstream_cost) }}</template>
        <template #cell-local_cost="{ row }">{{ formatCost(row.local_cost) }}</template>
        <template #cell-profit="{ row }">
          <span v-if="row.profit === null || row.profit === undefined" class="sp-sub">—</span>
          <span v-else :class="profitTone(row.profit)">{{ formatSignedCost(row.profit) }}</span>
        </template>
        <template #cell-alert="{ row }">
          <span class="sp-status" :class="alertTone(row)">{{ alertLabel(row) }}</span>
        </template>
        <template #empty><div class="sp-panel-body sp-empty-state">所选范围内没有成本记录；新部署需要等「供应商账号成本同步」任务至少跑一轮</div></template>
      </DataTable>
      <div class="sp-pagination-row">
        <Pagination v-model:page="page" v-model:page-size="pageSize" :total="total" :show-jump="total > 100" @update:page="loadCosts" @update:page-size="onPageSizeChange" />
      </div>
    </section>

    <section class="sp-panel">
      <header class="sp-panel-head">
        <div class="sp-panel-title">
          <span class="sp-section-index">02</span>
          <div>
            <h2>亏损预警事件</h2>
            <span>共 {{ alertTotal }} 条，事件永久保留；同一账号在报警期间只记一次</span>
          </div>
        </div>
        <span class="sp-status info">第 {{ alertPage }} / {{ alertPageCount }} 页</span>
      </header>
      <div v-if="isNarrow" class="cost-mobile">
        <div class="cost-mobile-sort">
          <Select v-model="mobileAlertSort" :options="alertSortOptions" :searchable="false" aria-label="排序方式" />
        </div>
        <article v-for="row in alerts" :key="row.id" class="cost-card" data-test="alert-card">
          <div class="cost-card-head">
            <span class="cost-card-date">{{ formatDateTime(row.observed_at) }}</span>
            <span class="sp-status" :class="row.status === 'active' ? 'warn' : 'good'">{{ row.status === 'active' ? '亏损预警中' : '已恢复' }}</span>
          </div>
          <div class="cost-card-title">{{ row.account_name || '—' }}</div>
          <div class="cost-card-sub">{{ row.provider_name }} · 上游标识 {{ row.upstream_key || '—' }} · {{ row.event_type === 'account_cost_overrun' ? '亏损' : '恢复' }}</div>
          <div class="cost-card-metrics">
            <div><span>上游</span><strong>{{ formatCost(row.upstream_cost) }}</strong></div>
            <div><span>本地</span><strong>{{ formatCost(row.local_cost) }}</strong></div>
            <div><span>亏损</span><strong class="profit-loss">{{ formatSignedCost(row.overrun_amount) }}</strong></div>
          </div>
          <div class="cost-card-foot">触发阈值 {{ formatCost(row.threshold) }}</div>
        </article>
        <div v-if="!alerts.length && !alertLoading" class="sp-panel-body sp-empty-state">所选范围内没有账号级超额事件</div>
      </div>
      <DataTable
        v-else
        :key="alertTableSortKey"
        :columns="alertColumns"
        :data="alerts"
        :loading="alertLoading"
        row-key="id"
        server-side-sort
        :default-sort-key="alertSortBy"
        :default-sort-order="alertSortOrder"
        :virtualize-threshold="500"
        @sort="handleAlertSort"
      >
        <template #cell-observed_at="{ row }">{{ row.observed_at ? formatDateTime(row.observed_at) : '—' }}</template>
        <template #cell-account_name="{ row }">
          <div class="sp-entity">{{ row.account_name || '—' }}</div>
          <div class="sp-sub">上游标识 {{ row.upstream_key || '—' }}</div>
        </template>
        <template #cell-event_type="{ row }">{{ row.event_type === 'account_cost_overrun' ? '亏损' : '恢复' }}</template>
        <template #cell-status="{ row }">
          <span class="sp-status" :class="row.status === 'active' ? 'warn' : 'good'">{{ row.status === 'active' ? '亏损预警中' : '已恢复' }}</span>
        </template>
        <template #cell-upstream_cost="{ row }">{{ formatCost(row.upstream_cost) }}</template>
        <template #cell-local_cost="{ row }">{{ formatCost(row.local_cost) }}</template>
        <template #cell-overrun_amount="{ row }"><span class="cost-positive">{{ formatSignedCost(row.overrun_amount) }}</span></template>
        <template #cell-threshold="{ row }">{{ formatCost(row.threshold) }}</template>
        <template #empty><div class="sp-panel-body sp-empty-state">所选范围内没有账号级超额事件</div></template>
      </DataTable>
      <div class="sp-pagination-row">
        <Pagination v-model:page="alertPage" v-model:page-size="alertPageSize" :total="alertTotal" :show-jump="alertTotal > 100" @update:page="loadAlerts" @update:page-size="onAlertPageSizeChange" />
      </div>
    </section>

    <BaseDialog :show="alertSettingsVisible" title="账号级成本预警阈值" width="full" @close="alertSettingsVisible = false">
      <div class="account-alert-dialog">
        <section class="account-alert-section">
          <h3>全局默认阈值</h3>
          <p class="account-alert-hint">默认 1 元：上游当日扣费比本地多出该金额即触发。填 0 表示关闭账号级预警。</p>
          <div class="account-alert-row">
            <Input v-model="alertSettingsAmount" type="number" min="0" step="0.01" label="默认阈值（元）" aria-label="账号级默认阈值" />
            <button class="sp-button primary" type="button" :disabled="alertSettingsSaving" @click="saveAlertSettings">
              {{ alertSettingsSaving ? '保存中…' : '保存默认值' }}
            </button>
          </div>
        </section>

        <section class="account-alert-section">
          <h3>账号级覆盖</h3>
          <p class="account-alert-hint">个别账号需要更宽或更严的判定线时在这里配置，优先于全局默认。</p>
          <div class="account-alert-row">
            <Input
              v-model="overrideAccountSearch"
              aria-label="搜索账号"
              placeholder="输入账号名或上游标识后回车搜索"
              @keyup.enter="searchOverrideAccounts"
            />
            <Select
              v-model="overrideAccountID"
              :options="overrideAccountOptions"
              searchable
              clearable
              aria-label="选择账号"
              placeholder="选择上游账号"
            />
            <Input v-model="overrideAmount" type="number" min="0" step="0.01" aria-label="覆盖阈值" placeholder="阈值（元）" />
            <button class="sp-button primary" type="button" :disabled="overrideSaving" @click="addOverride">
              {{ overrideSaving ? '保存中…' : '保存覆盖' }}
            </button>
          </div>

          <div v-if="alertOverrides.length" class="account-alert-override-list">
            <div v-for="item in alertOverrides" :key="item.account_id" class="account-alert-override-row" data-test="account-alert-override-row">
              <div class="account-alert-override-name">
                <strong>{{ item.account_name || `账号 #${item.account_id}` }}</strong>
                <span>{{ item.provider_name }} · 上游标识 {{ item.upstream_account_key || '—' }}</span>
              </div>
              <span class="account-alert-override-amount">{{ formatCost(item.amount) }}</span>
              <button class="sp-button small ghost" type="button" @click="removeOverride(item.account_id)">删除</button>
            </div>
          </div>
          <div v-else class="account-alert-hint">还没有账号级覆盖，全部账号按全局默认阈值判定。</div>
        </section>
      </div>
    </BaseDialog>
  </SupplierModuleLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import SupplierModuleLayout from '@/components/admin/supplier-management/SupplierModuleLayout.vue'
import AdminSectionTabs from '@/components/admin/AdminSectionTabs.vue'
import { supplierCostTabs } from '@/components/admin/supplier-management/supplierSectionTabs'
import BaseDialog from '@/components/common/BaseDialog.vue'
import DataTable from '@/components/common/DataTable.vue'
import Input from '@/components/common/Input.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import type { Column } from '@/components/common/types'
import { useAppStore } from '@/stores/app'
import { list as listProviders } from '@/api/admin/supplierProviders'
import { listSupplierAccounts } from '@/api/admin/supplierProviderData'
import {
  deleteAccountCostAlertOverride,
  getAccountCostAlertSettings,
  listAccountCostAlerts,
  listAccountCostAlertOverrides,
  listAccountCosts,
  updateAccountCostAlertSettings,
  upsertAccountCostAlertOverride,
  type SupplierAccountCostAlertEvent,
  type SupplierAccountCostAlertOverride,
  type SupplierAccountCostAlertSortKey,
  type SupplierAccountCostSortKey,
  type SupplierAccountCostSummary,
  type SupplierAccountCostItem,
} from '@/api/admin/supplierAccountCost'
import { extractApiErrorMessage } from '@/utils/apiError'

const appStore = useAppStore()

const costColumns: Column[] = [
  { key: 'stat_date', label: '统计日期', sortable: true, class: 'min-w-28' },
  { key: 'provider_name', label: '供应商', sortable: true, class: 'min-w-32' },
  { key: 'account_name', label: '上游账号', sortable: true, class: 'min-w-44' },
  { key: 'upstream_cost', label: '上游成本', sortable: true, class: 'text-right tabular-col cost-col' },
  { key: 'local_cost', label: '本地成本', sortable: true, class: 'text-right tabular-col cost-col' },
  { key: 'profit', label: '收益', sortable: true, class: 'text-right tabular-col cost-col' },
  { key: 'alert', label: '状态', class: 'cost-col' },
]

const alertColumns: Column[] = [
  { key: 'observed_at', label: '发生时间', sortable: true, class: 'min-w-40' },
  { key: 'provider_name', label: '供应商', class: 'min-w-32' },
  { key: 'account_name', label: '上游账号', sortable: true, class: 'min-w-44' },
  { key: 'event_type', label: '事件', class: 'cost-col' },
  { key: 'status', label: '状态', class: 'cost-col' },
  { key: 'upstream_cost', label: '上游成本', class: 'text-right tabular-col cost-col' },
  { key: 'local_cost', label: '本地成本', class: 'text-right tabular-col cost-col' },
  { key: 'overrun_amount', label: '亏损金额', sortable: true, class: 'text-right tabular-col cost-col' },
  { key: 'threshold', label: '触发阈值', sortable: true, class: 'text-right tabular-col cost-col' },
]

// 移动端没有表头可点，用「字段 + 方向」组合的排序下拉；值与桌面表头共用同一套状态。
const costSortOptions: SelectOption[] = [
  { label: '日期（新→旧）', value: 'stat_date:desc' },
  { label: '日期（旧→新）', value: 'stat_date:asc' },
  { label: '收益（高→低）', value: 'profit:desc' },
  { label: '收益（低→高，亏损优先）', value: 'profit:asc' },
  { label: '上游成本（高→低）', value: 'upstream_cost:desc' },
  { label: '本地成本（高→低）', value: 'local_cost:desc' },
  { label: '账号名（A→Z）', value: 'account_name:asc' },
]

const alertSortOptions: SelectOption[] = [
  { label: '时间（新→旧）', value: 'observed_at:desc' },
  { label: '时间（旧→新）', value: 'observed_at:asc' },
  { label: '超额金额（大→小）', value: 'overrun_amount:desc' },
  { label: '超额金额（小→大）', value: 'overrun_amount:asc' },
  { label: '账号名（A→Z）', value: 'account_name:asc' },
]

const items = ref<SupplierAccountCostItem[]>([])
const loading = ref(false)
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const summary = ref<SupplierAccountCostSummary>({ upstream_cost: 0, local_cost: 0, profit: 0, loss_alert_days: 0, account_count: 0 })

const alerts = ref<SupplierAccountCostAlertEvent[]>([])
const alertLoading = ref(false)
const alertTotal = ref(0)
const alertPage = ref(1)
const alertPageSize = ref(10)

const lastLoadedAt = ref('')
const providerOptions = ref<SelectOption[]>([])

// 排序状态前后端共用一个来源：表头点击与移动端下拉都改这两个值，再统一带参请求。
const costSortBy = ref<SupplierAccountCostSortKey>('stat_date')
const costSortOrder = ref<'asc' | 'desc'>('desc')
const alertSortBy = ref<SupplierAccountCostAlertSortKey>('observed_at')
const alertSortOrder = ref<'asc' | 'desc'>('desc')
// DataTable 的默认排序只在挂载时生效，排序变化时换 key 重建表头箭头。
const costTableSortKey = computed(() => `${costSortBy.value}:${costSortOrder.value}`)
const alertTableSortKey = computed(() => `${alertSortBy.value}:${alertSortOrder.value}`)

const isNarrow = ref(false)

// 账号级阈值配置：全局默认 1 元，可逐账号覆盖。
const alertSettingsVisible = ref(false)
const alertSettingsAmount = ref('1')
const alertSettingsSaving = ref(false)
const alertOverrides = ref<SupplierAccountCostAlertOverride[]>([])
const overrideAccountSearch = ref('')
const overrideAccountOptions = ref<SelectOption[]>([])
const overrideAccountID = ref<string | number>('')
const overrideAmount = ref('')
const overrideSaving = ref(false)

async function openAlertSettings() {
  alertSettingsVisible.value = true
  await Promise.all([loadAlertSettings(), loadOverrides(), searchOverrideAccounts()])
}

async function loadAlertSettings() {
  try {
    const settings = await getAccountCostAlertSettings()
    alertSettingsAmount.value = String(settings?.amount ?? 0)
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '加载账号预警设置失败'))
  }
}

async function saveAlertSettings() {
  const amount = Number(alertSettingsAmount.value)
  if (!Number.isFinite(amount) || amount < 0) {
    appStore.showError('请输入不小于 0 的阈值，0 表示关闭账号级预警')
    return
  }
  alertSettingsSaving.value = true
  try {
    await updateAccountCostAlertSettings(amount)
    appStore.showSuccess('账号级预警阈值已保存')
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '保存账号预警设置失败'))
  } finally {
    alertSettingsSaving.value = false
  }
}

async function loadOverrides() {
  try {
    alertOverrides.value = await listAccountCostAlertOverrides()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '加载账号阈值覆盖失败'))
  }
}

// 账号下拉按关键词远程搜索：账号可能上百个，一次性全量拉进选项既慢也没法选。
async function searchOverrideAccounts() {
  try {
    const result = await listSupplierAccounts({
      search: overrideAccountSearch.value.trim() || undefined,
      page: 1,
      page_size: 20,
    })
    overrideAccountOptions.value = (result.items || []).map(account => ({
      label: account.upstream_account_key
        ? `${account.name}（${account.upstream_account_key}）`
        : account.name,
      value: account.id,
    }))
  } catch {
    overrideAccountOptions.value = []
  }
}

async function addOverride() {
  const accountID = Number(overrideAccountID.value)
  const amount = Number(overrideAmount.value)
  if (!Number.isInteger(accountID) || accountID <= 0) {
    appStore.showError('请选择一个上游账号')
    return
  }
  if (!Number.isFinite(amount) || amount < 0) {
    appStore.showError('请输入不小于 0 的阈值')
    return
  }
  overrideSaving.value = true
  try {
    await upsertAccountCostAlertOverride(accountID, amount)
    overrideAccountID.value = ''
    overrideAmount.value = ''
    await loadOverrides()
    appStore.showSuccess('账号阈值覆盖已保存')
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '保存账号阈值覆盖失败'))
  } finally {
    overrideSaving.value = false
  }
}

async function removeOverride(accountID: number) {
  try {
    await deleteAccountCostAlertOverride(accountID)
    await loadOverrides()
    appStore.showSuccess('已删除该账号的阈值覆盖')
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '删除账号阈值覆盖失败'))
  }
}

// 移动端默认收起筛选：小屏上一整排筛选控件会把成本明细推到首屏之外。
// 桌面默认展开，保持一屏内可见全部条件。
//
// 用 innerWidth 而不是 matchMedia：测试环境的 matchMedia 被 mock 成恒定 matches=true，
// 拿它判视口会把桌面用例也判成移动端。这里只取初始值，不监听变化——用户旋转屏幕
// 后手动点一下即可，比多挂一个 resize 监听更划算。
const filtersCollapsed = ref(isMobileViewport())

function isMobileViewport(): boolean {
  if (typeof window === 'undefined') return false
  return window.innerWidth > 0 && window.innerWidth <= 760
}

function toggleFilters() {
  filtersCollapsed.value = !filtersCollapsed.value
}

function syncViewport() {
  if (typeof window === 'undefined') return
  isNarrow.value = window.innerWidth <= 760
}

const mobileCostSort = computed({
  get: () => `${costSortBy.value}:${costSortOrder.value}`,
  set: (value: string) => {
    const [key, order] = String(value).split(':')
    handleCostSort(key, order === 'asc' ? 'asc' : 'desc')
  },
})

const mobileAlertSort = computed({
  get: () => `${alertSortBy.value}:${alertSortOrder.value}`,
  set: (value: string) => {
    const [key, order] = String(value).split(':')
    handleAlertSort(key, order === 'asc' ? 'asc' : 'desc')
  },
})

function handleCostSort(key: string, order: 'asc' | 'desc') {
  costSortBy.value = key as SupplierAccountCostSortKey
  costSortOrder.value = order
  page.value = 1
  void loadCosts()
}

function handleAlertSort(key: string, order: 'asc' | 'desc') {
  alertSortBy.value = key as SupplierAccountCostAlertSortKey
  alertSortOrder.value = order
  alertPage.value = 1
  void loadAlerts()
}

const todayValue = toDateValue(new Date())
const filters = reactive({
  providerId: '' as string | number,
  search: '',
  // 默认近 7 天：看单日直接用结束日期，看趋势才有意义，默认区间能省一次点击。
  startDate: toDateValue(new Date(Date.now() - 6 * 24 * 60 * 60 * 1000)),
  endDate: todayValue,
  onlyOverrun: false,
})

const pageCount = computed(() => (pageSize.value > 0 ? Math.max(1, Math.ceil(total.value / pageSize.value)) : 1))
const alertPageCount = computed(() => (alertPageSize.value > 0 ? Math.max(1, Math.ceil(alertTotal.value / alertPageSize.value)) : 1))

function toDateValue(date: Date): string {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

const costFormatter = new Intl.NumberFormat('zh-CN', {
  style: 'currency',
  currency: 'CNY',
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

function formatCost(value?: number | null): string {
  if (value === null || value === undefined || !Number.isFinite(Number(value))) return '—'
  return costFormatter.format(Number(value))
}

function formatSignedCost(value?: number | null): string {
  if (value === null || value === undefined || !Number.isFinite(Number(value))) return '—'
  const text = formatCost(Math.abs(Number(value)))
  if (Number(value) > 0) return `+${text}`
  if (Number(value) < 0) return `-${text}`
  return text
}

// 收益为正（本地收得比上游多）显示绿色；为负即亏损，显示红色。
function profitTone(value?: number | null): string {
  if (value === null || value === undefined) return 'sp-sub'
  if (Number(value) > 0) return 'profit-income'
  if (Number(value) < 0) return 'profit-loss'
  return 'sp-sub'
}

// 行状态以「有没有 active 事件」为准，而不是靠差额大小猜：差额为正但没超阈值时只是有差额。
function alertLabel(row: SupplierAccountCostItem): string {
  if (row.has_active_alert) return '亏损预警'
  if (row.profit !== null && row.profit !== undefined && row.profit < 0) return '亏损'
  return '正常'
}

function alertTone(row: SupplierAccountCostItem): string {
  if (row.has_active_alert) return 'warn'
  if (row.profit !== null && row.profit !== undefined && row.profit < 0) return 'info'
  return 'good'
}

function formatDateTime(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString('zh-CN', { hour12: false })
}

function buildQuery() {
  return {
    provider_id: filters.providerId === '' || filters.providerId === null ? undefined : Number(filters.providerId),
    search: filters.search.trim() || undefined,
    start_date: filters.startDate || undefined,
    end_date: filters.endDate || undefined,
  }
}

async function loadCosts() {
  loading.value = true
  try {
    const result = await listAccountCosts({
      ...buildQuery(),
      only_overrun: filters.onlyOverrun,
      sort_by: costSortBy.value,
      sort_order: costSortOrder.value,
      page: page.value,
      page_size: pageSize.value,
    })
    // 行键用「账号 + 日期」：同一天不同账号、同一账号不同天都要唯一。
    items.value = (result.items || []).map(item => ({ ...item, row_key: `${item.account_id}-${item.stat_date}` }))
    total.value = result.total || 0
    summary.value = result.summary || { upstream_cost: 0, local_cost: 0, profit: 0, loss_alert_days: 0, account_count: 0 }
    lastLoadedAt.value = formatDateTime(new Date().toISOString())
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '加载账号成本明细失败'))
  } finally {
    loading.value = false
  }
}

async function loadAlerts() {
  alertLoading.value = true
  try {
    const result = await listAccountCostAlerts({
      ...buildQuery(),
      sort_by: alertSortBy.value,
      sort_order: alertSortOrder.value,
      page: alertPage.value,
      page_size: alertPageSize.value,
    })
    alerts.value = result.items || []
    alertTotal.value = result.total || 0
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '加载账号超额事件失败'))
  } finally {
    alertLoading.value = false
  }
}

async function loadProviders() {
  try {
    const result = await listProviders({ page: 1, page_size: 200 })
    providerOptions.value = (result.items || []).map(provider => ({ label: provider.name, value: provider.id }))
  } catch {
    providerOptions.value = []
  }
}

function applyFilters() {
  page.value = 1
  alertPage.value = 1
  void loadCosts()
  void loadAlerts()
}

function onPageSizeChange() {
  page.value = 1
  void loadCosts()
}

function onAlertPageSizeChange() {
  alertPage.value = 1
  void loadAlerts()
}

function resetFilters() {
  filters.providerId = ''
  filters.search = ''
  filters.startDate = toDateValue(new Date(Date.now() - 6 * 24 * 60 * 60 * 1000))
  filters.endDate = todayValue
  filters.onlyOverrun = false
  applyFilters()
}

function reload() {
  void loadCosts()
  void loadAlerts()
}

onMounted(async () => {
  syncViewport()
  window.addEventListener('resize', syncViewport)
  await loadProviders()
  await Promise.all([loadCosts(), loadAlerts()])
})

onBeforeUnmount(() => {
  if (typeof window !== 'undefined') window.removeEventListener('resize', syncViewport)
})
</script>

<style scoped>
.account-cost-filter-panel {
  padding: 0;
  overflow: hidden;
}

.account-cost-filter-toggle {
  display: none;
  width: 100%;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 12px 16px;
  font-size: 13px;
  color: var(--sp-text);
  background: transparent;
  border: 0;
  cursor: pointer;
}

.account-cost-filter-chevron {
  width: 8px;
  height: 8px;
  border-right: 1.5px solid currentColor;
  border-bottom: 1.5px solid currentColor;
  transform: rotate(-45deg);
  transition: transform 0.15s ease;
}

.account-cost-filter-chevron.is-open {
  transform: rotate(45deg);
}

.account-cost-filters {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px;
  align-items: end;
  padding: 16px;
}

.account-cost-switch {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
}

.profit-income {
  color: var(--sp-success, #16a34a);
}

.profit-loss {
  color: var(--sp-danger, #dc2626);
}

/* 窄屏把表格换成卡片：一条记录一张卡，金额三列并排。
   表格在 375px 上要横向滑动才能看到差额，扫读时反而更容易看错行。 */
.cost-mobile {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
}

.cost-mobile-sort {
  margin-bottom: 2px;
}

.cost-card {
  padding: 10px 12px;
  border: 1px solid var(--sp-line);
  border-radius: 10px;
  background: var(--sp-panel);
}

.cost-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 4px;
}

.cost-card-date {
  font-size: 12px;
  color: var(--sp-muted);
  font-variant-numeric: tabular-nums;
}

.cost-card-title {
  font-size: 13px;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cost-card-sub {
  margin-top: 2px;
  font-size: 11px;
  color: var(--sp-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cost-card-metrics {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px dashed var(--sp-line);
}

.cost-card-metrics > div {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.cost-card-metrics span {
  font-size: 11px;
  color: var(--sp-muted);
}

.cost-card-metrics strong {
  font-size: 13px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  overflow: hidden;
  text-overflow: ellipsis;
}

.cost-card-foot {
  margin-top: 6px;
  font-size: 11px;
  color: var(--sp-muted);
}

.account-alert-dialog {
  display: flex;
  flex-direction: column;
  gap: 20px;
  padding: 4px;
}

.account-alert-section h3 {
  margin: 0 0 4px;
  font-size: 14px;
  font-weight: 500;
}

.account-alert-hint {
  margin: 0 0 10px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--sp-muted);
}

.account-alert-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) minmax(0, 120px) auto;
  gap: 10px;
  align-items: end;
}

/* 全局默认那一行只有输入框和按钮，不需要 4 列。 */
.account-alert-section:first-child .account-alert-row {
  grid-template-columns: minmax(0, 220px) auto;
}

.account-alert-override-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 12px;
}

.account-alert-override-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 90px auto;
  gap: 10px;
  align-items: center;
  padding: 8px 10px;
  border: 1px solid var(--sp-line);
  border-radius: 8px;
}

.account-alert-override-name {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.account-alert-override-name strong {
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.account-alert-override-name span {
  font-size: 11px;
  color: var(--sp-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.account-alert-override-amount {
  text-align: right;
  font-variant-numeric: tabular-nums;
}

@media (max-width: 760px) {
  .account-alert-row,
  .account-alert-section:first-child .account-alert-row {
    grid-template-columns: 1fr;
  }

  .account-alert-override-row {
    grid-template-columns: minmax(0, 1fr) auto;
  }

  .account-alert-override-row .sp-button {
    grid-column: 2;
  }
}

/* 移动端：5 张统计卡压成一行横向滑动。
   原来 ≤460px 是每卡一行（5 行），会把成本明细整块推到首屏之外；
   横滑保持一眼看全 5 个指标，又不占纵向空间。 */
@media (max-width: 760px) {
  .account-cost-metrics {
    display: flex;
    gap: 8px;
    margin-bottom: 12px;
    overflow-x: auto;
    scroll-snap-type: x proximity;
    -webkit-overflow-scrolling: touch;
  }

  .account-cost-metrics > :deep(.sp-metric-card) {
    flex: 0 0 148px;
    min-width: 148px;
    min-height: 84px;
    padding: 10px 12px;
    scroll-snap-align: start;
  }

  .account-cost-metrics > :deep(.sp-metric-value) {
    font-size: 1.05rem;
  }

  .account-cost-filter-toggle {
    display: flex;
  }

  /* 折叠后不留空白分割线；展开时再补上间距。 */
  .account-cost-filters {
    grid-template-columns: 1fr;
    padding: 0 12px 12px;
  }
}
</style>
