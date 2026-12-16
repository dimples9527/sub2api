<template>
  <SupplierModuleLayout>
    <AdminSectionTabs
      :tabs="supplierCostTabs"
      active="/admin/supplier-management/cost-attribution"
      aria-label="成本分析视图切换"
    />
    <header class="sp-page-head">
      <div>
        <div class="sp-eyebrow">供应商运营 / 上游花费诊断</div>
        <h1>上游花费诊断</h1>
        <p class="sp-subtitle">
          按供应商账号对比「上游实际成本」与「本地用户用量按账号倍率折算成本」。差额为正说明存在用量之外的额外上游花费，结合当天健康守护测试次数判断原因，便于及时调整健康检查频率或账号绑定。
        </p>
      </div>
      <div class="sp-controls">
        <span v-if="lastLoadedAt" class="sp-data-note">更新于 {{ lastLoadedAt }}</span>
        <router-link class="sp-button ghost" to="/admin/supplier-management/automations">去调整健康守护</router-link>
        <button class="sp-button primary" type="button" :disabled="loading" @click="loadAttribution">
          {{ loading ? '刷新中…' : '刷新数据' }}
        </button>
      </div>
    </header>

    <section class="sp-metric-grid attribution-metrics" aria-label="上游花费摘要">
      <article class="sp-metric-card sp-amber">
        <div class="sp-metric-label">上游成本合计</div>
        <div class="sp-metric-value">{{ formatCost(summary.upstream_cost) }}</div>
        <div class="sp-metric-foot">{{ summary.total_accounts }} 个当日有上游扣费的账号</div>
      </article>
      <article class="sp-metric-card sp-blue">
        <div class="sp-metric-label">按用量折算成本</div>
        <div class="sp-metric-value">{{ formatCost(summary.expected_cost) }}</div>
        <div class="sp-metric-foot">本地用户用量 × 上游账号倍率</div>
      </article>
      <article class="sp-metric-card sp-red">
        <div class="sp-metric-label">额外花费合计</div>
        <div class="sp-metric-value">{{ formatCost(summary.extra_cost) }}</div>
        <div class="sp-metric-foot">仅统计正差额账号：{{ summary.abnormal_account_count }} 个</div>
      </article>
      <article class="sp-metric-card sp-violet">
        <div class="sp-metric-label">健康守护测试次数</div>
        <div class="sp-metric-value">{{ formatNumber(summary.health_test_count) }}</div>
        <div class="sp-metric-foot">当日全部账号守护测试调用次数</div>
      </article>
      <article class="sp-metric-card sp-gray">
        <div class="sp-metric-label">无本地用量账号</div>
        <div class="sp-metric-value">{{ formatNumber(summary.idle_account_count) }}</div>
        <div class="sp-metric-foot">当日有上游成本但没有用户请求的账号</div>
      </article>
    </section>

    <section class="sp-panel attribution-filter-panel" aria-label="花费诊断筛选">
      <div class="attribution-filters">
        <Input v-model="filters.date" type="date" label="统计日期" aria-label="统计日期" @change="loadAttribution" />
        <Select
          v-model="filters.providerId"
          :options="providerOptions"
          clearable
          aria-label="供应商"
          placeholder="全部供应商"
          @change="loadAttribution"
        />
        <Input
          v-model="filters.search"
          aria-label="账号搜索"
          placeholder="搜索上游账号、本地账号或上游标识"
          @keyup.enter="loadAttribution"
        />
        <label class="attribution-switch">
          <span>仅看额外花费</span>
          <Toggle v-model="filters.onlyAbnormal" @update:model-value="loadAttribution" />
        </label>
        <button class="sp-button ghost" type="button" :disabled="loading" @click="resetFilters">重置筛选</button>
      </div>
    </section>

    <section class="sp-panel">
      <header class="sp-panel-head">
        <div class="sp-panel-title">
          <span class="sp-section-index">01</span>
          <div>
            <h2>账号花费去向</h2>
            <span>共 {{ items.length }} 条，按额外花费从高到低排序；金额保留两位小数</span>
          </div>
        </div>
        <span class="sp-status info">{{ resultDate || filters.date || '—' }}</span>
      </header>

      <div v-if="isNarrow" class="attribution-mobile">
        <article v-for="row in items" :key="row.account_id" class="attribution-card" data-test="attribution-card">
          <div class="attribution-card-head">
            <div class="attribution-card-title">{{ row.account_name || '—' }}</div>
            <span class="sp-status" :class="reasonTone(row.reason_code)">{{ reasonLabel(row) }}</span>
          </div>
          <div class="attribution-card-sub">
            {{ row.provider_name }} · {{ row.local_account_name || '未绑定本地账号' }}
          </div>
          <div class="attribution-card-metrics">
            <div><span>上游</span><strong>{{ formatCost(row.upstream_cost) }}</strong></div>
            <div><span>折算</span><strong>{{ formatCost(row.expected_cost) }}</strong></div>
            <div><span>额外</span><strong :class="{ 'is-extra': row.extra_cost > 0 }">{{ formatSignedCost(row.extra_cost) }}</strong></div>
          </div>
          <div class="attribution-card-reason">{{ reasonDetail(row) }}</div>
          <div v-if="row.health_test_count > 0" class="attribution-card-foot">
            健康守护 {{ row.health_test_count }} 次<template v-if="row.health_models"> · {{ row.health_models }}</template>
          </div>
        </article>
        <div v-if="!items.length && !loading" class="sp-panel-body sp-empty-state">当前条件下没有上游花费记录</div>
      </div>

      <DataTable
        v-else
        :columns="columns"
        :data="items"
        :loading="loading"
        row-key="account_id"
        :virtualize-threshold="500"
      >
        <template #cell-provider_name="{ row }">{{ row.provider_name }}</template>
        <template #cell-account_name="{ row }">
          <div class="sp-entity">{{ row.account_name || '—' }}</div>
          <div class="sp-sub">
            上游标识 {{ row.upstream_account_key || '—' }} · 本地账号 {{ row.local_account_name || '未绑定' }}
            <template v-if="row.local_account_id">（{{ row.local_account_schedulable ? '可调度' : '不可调度' }}）</template>
          </div>
        </template>
        <template #cell-upstream_cost="{ row }">{{ formatCost(row.upstream_cost) }}</template>
        <template #cell-expected_cost="{ row }">
          <span :title="`本地用量账号口径费用 ${formatCost(row.usage_cost)} × 上游账号倍率 ${formatRate(row.upstream_rate)}`">
            {{ formatCost(row.expected_cost) }}
          </span>
        </template>
        <template #cell-extra_cost="{ row }">
          <span :class="row.extra_cost > 0 ? 'extra-cost is-extra' : 'extra-cost'">{{ formatSignedCost(row.extra_cost) }}</span>
        </template>
        <template #cell-usage="{ row }">
          <div>{{ formatNumber(row.requests) }} 次请求 · 用户扣费 {{ formatCost(row.revenue) }}</div>
          <div class="sp-sub">标准价 {{ formatCost(row.standard_cost) }}</div>
        </template>
        <template #cell-health="{ row }">
          <template v-if="row.health_test_count > 0">
            <div>{{ row.health_test_count }} 次<template v-if="row.health_failed_count">（失败 {{ row.health_failed_count }}）</template></div>
            <div class="sp-sub">{{ row.health_models || '—' }}</div>
          </template>
          <span v-else class="sp-sub">—</span>
        </template>
        <template #cell-reason="{ row }">
          <span class="sp-status reason-tag" :class="reasonTone(row.reason_code)">{{ reasonLabel(row) }}</span>
          <div class="sp-sub reason-detail">{{ reasonDetail(row) }}</div>
        </template>
        <template #empty>
          <div class="sp-panel-body sp-empty-state">当前条件下没有上游花费记录；可尝试切换日期或关闭「仅看额外花费」</div>
        </template>
      </DataTable>
    </section>
  </SupplierModuleLayout>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import SupplierModuleLayout from '@/components/admin/supplier-management/SupplierModuleLayout.vue'
import AdminSectionTabs from '@/components/admin/AdminSectionTabs.vue'
import { supplierCostTabs } from '@/components/admin/supplier-management/supplierSectionTabs'
import DataTable from '@/components/common/DataTable.vue'
import Input from '@/components/common/Input.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import type { Column } from '@/components/common/types'
import { useAppStore } from '@/stores/app'
import { list as listProviders } from '@/api/admin/supplierProviders'
import {
  listAccountCostAttribution,
  type SupplierAccountCostAttributionRow,
  type SupplierAccountCostAttributionSummary,
} from '@/api/admin/supplierAccountCost'
import { extractApiErrorMessage } from '@/utils/apiError'
import {
  costAttributionReasonDetail,
  costAttributionReasonLabel,
  costAttributionReasonTone,
} from './costAttributionPresentation'

const appStore = useAppStore()

const columns: Column[] = [
  { key: 'provider_name', label: '供应商', class: 'min-w-28' },
  { key: 'account_name', label: '上游账号 / 本地账号', class: 'min-w-56' },
  { key: 'upstream_cost', label: '上游成本', class: 'text-right tabular-col cost-col' },
  { key: 'expected_cost', label: '用量折算', class: 'text-right tabular-col cost-col' },
  { key: 'extra_cost', label: '额外花费', class: 'text-right tabular-col cost-col' },
  { key: 'usage', label: '本地用量 / 收入', class: 'min-w-44' },
  { key: 'health', label: '健康守护测试', class: 'min-w-36' },
  { key: 'reason', label: '原因', class: 'min-w-60' },
]

const items = ref<SupplierAccountCostAttributionRow[]>([])
const loading = ref(false)
const resultDate = ref('')
const lastLoadedAt = ref('')
const providerOptions = ref<SelectOption[]>([])
const isNarrow = ref(false)

const emptySummary: SupplierAccountCostAttributionSummary = {
  upstream_cost: 0,
  expected_cost: 0,
  usage_cost: 0,
  extra_cost: 0,
  total_accounts: 0,
  abnormal_account_count: 0,
  idle_account_count: 0,
  health_test_count: 0,
}
const summary = ref<SupplierAccountCostAttributionSummary>({ ...emptySummary })

const filters = reactive({
  date: toDateValue(new Date()),
  providerId: '' as string | number,
  search: '',
  onlyAbnormal: true,
})

const costFormatter = new Intl.NumberFormat('zh-CN', {
  style: 'currency',
  currency: 'CNY',
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

function toDateValue(date: Date): string {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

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

function formatNumber(value?: number | null): string {
  if (value === null || value === undefined || !Number.isFinite(Number(value))) return '—'
  return new Intl.NumberFormat('zh-CN').format(Number(value))
}

function formatRate(value?: number | null): string {
  if (value === null || value === undefined || !Number.isFinite(Number(value))) return '—'
  return Number(value).toFixed(3).replace(/\.?0+$/, '') || '0'
}

function formatDateTime(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString('zh-CN', { hour12: false })
}

function reasonTone(code: string): string {
  return costAttributionReasonTone(code)
}

function reasonLabel(row: SupplierAccountCostAttributionRow): string {
  return costAttributionReasonLabel(row.reason_code)
}

function reasonDetail(row: SupplierAccountCostAttributionRow): string {
  return costAttributionReasonDetail(row, formatCost)
}

async function loadProviders() {
  try {
    const result = await listProviders({ page: 1, page_size: 200 })
    providerOptions.value = (result.items || []).map(provider => ({ label: provider.name, value: provider.id }))
  } catch {
    providerOptions.value = []
  }
}

async function loadAttribution() {
  loading.value = true
  try {
    const result = await listAccountCostAttribution({
      date: filters.date || undefined,
      provider_id: filters.providerId === '' || filters.providerId === null ? undefined : Number(filters.providerId),
      search: filters.search.trim() || undefined,
      only_abnormal: filters.onlyAbnormal,
    })
    items.value = result.items || []
    summary.value = result.summary || { ...emptySummary }
    resultDate.value = result.date || filters.date
    lastLoadedAt.value = formatDateTime(new Date().toISOString())
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '加载上游花费诊断失败'))
  } finally {
    loading.value = false
  }
}

function resetFilters() {
  filters.date = toDateValue(new Date())
  filters.providerId = ''
  filters.search = ''
  filters.onlyAbnormal = true
  void loadAttribution()
}

function syncViewport() {
  if (typeof window === 'undefined') return
  isNarrow.value = window.innerWidth <= 760
}

onMounted(async () => {
  syncViewport()
  window.addEventListener('resize', syncViewport)
  await loadProviders()
  await loadAttribution()
})

onBeforeUnmount(() => {
  if (typeof window !== 'undefined') window.removeEventListener('resize', syncViewport)
})
</script>

<style scoped>
.attribution-metrics .sp-metric-card.sp-red {
  --sp-metric-accent: var(--sp-red);
}

.attribution-filter-panel {
  padding: 16px;
}

.attribution-filters {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px;
  align-items: end;
}

.attribution-switch {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
}

.extra-cost.is-extra {
  color: var(--sp-red, #dc2626);
  font-weight: 600;
}

.reason-tag {
  white-space: nowrap;
}

.reason-detail {
  margin-top: 4px;
  white-space: normal;
  line-height: 1.45;
}

.attribution-mobile {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
}

.attribution-card {
  padding: 10px 12px;
  border: 1px solid var(--sp-line);
  border-radius: 10px;
  background: var(--sp-panel);
}

.attribution-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 4px;
}

.attribution-card-title {
  font-weight: 600;
  color: var(--sp-text);
}

.attribution-card-sub {
  font-size: 12px;
  color: var(--sp-muted);
  margin-bottom: 8px;
}

.attribution-card-metrics {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  margin-bottom: 8px;
}

.attribution-card-metrics div {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 12px;
  color: var(--sp-muted);
}

.attribution-card-metrics strong {
  font-size: 14px;
  color: var(--sp-text);
  font-variant-numeric: tabular-nums;
}

.attribution-card-metrics strong.is-extra {
  color: var(--sp-red, #dc2626);
}

.attribution-card-reason {
  font-size: 12px;
  line-height: 1.5;
  color: var(--sp-text);
}

.attribution-card-foot {
  margin-top: 6px;
  font-size: 12px;
  color: var(--sp-muted);
}

/* 手机端汇总卡：共享样式在 <=460px 会强制单列，5 张卡纵向拉太长；
   这里在 2 列内压缩卡片高度与字号，并让长金额可折行，避免挤压溢出。 */
@media (max-width: 760px) {
  .attribution-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.5rem;
  }

  .attribution-metrics .sp-metric-card {
    min-height: 0;
    padding: 0.65rem 0.7rem;
  }

  .attribution-metrics .sp-metric-label {
    font-size: 0.7rem;
  }

  .attribution-metrics .sp-metric-value {
    margin-top: 0.25rem;
    font-size: 1.25rem;
    line-height: 1.3;
    overflow-wrap: anywhere;
  }

  .attribution-metrics .sp-metric-foot {
    margin-top: 0.25rem;
    font-size: 0.66rem;
    line-height: 1.3;
  }

  .attribution-filters {
    grid-template-columns: 1fr;
    gap: 10px;
  }

  .attribution-switch {
    justify-content: space-between;
  }
}

@media (max-width: 420px) {
  .attribution-metrics .sp-metric-value {
    font-size: 1.08rem;
  }
}
</style>
