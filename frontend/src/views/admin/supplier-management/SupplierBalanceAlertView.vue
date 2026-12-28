<template>
  <SupplierModuleLayout>
    <AdminSectionTabs
      :tabs="supplierProviderTabs"
      active="/admin/supplier-management/balance-alert"
      aria-label="供应商视图切换"
    />
    <header class="sp-page-head">
      <div>
        <div class="sp-eyebrow">供应商运营 / 余额预警</div>
        <h1>供应商余额预警</h1>
        <p class="sp-subtitle">按供应商设置余额阈值与预计耗尽预警，追踪低余额、耗尽风险与恢复事件，并把事件交给独立通知渠道投递。</p>
      </div>
      <div class="sp-controls">
        <span v-if="lastLoadedAt" class="sp-data-note sp-balance-alert-loaded">更新于 {{ formatDateTime(lastLoadedAt) }}</span>
        <button class="sp-button" type="button" :disabled="loading || scanning" @click="loadAll">
          {{ loading ? '刷新中…' : '刷新数据' }}
        </button>
        <button class="sp-button primary" data-test="scan-balance" type="button" :disabled="scanning" @click="runScan">
          {{ scanning ? '扫描中…' : '手动扫描' }}
        </button>
      </div>
    </header>

    <div v-if="error" class="sp-alert sp-error-line" data-test="balance-alert-error">{{ error }}</div>

    <section class="sp-panel sp-balance-alert-panel" data-test="depletion-global-section">
      <header class="sp-panel-head">
        <div class="sp-panel-title">
          <span class="sp-section-index">00</span>
          <div>
            <h2>
              <button
                type="button"
                class="sp-link-button sp-balance-alert-collapse-trigger"
                data-test="depletion-global-toggle"
                :aria-expanded="globalExpanded"
                aria-controls="depletion-global-body"
                @click="globalExpanded = !globalExpanded"
              >
                <Icon :name="globalExpanded ? 'chevronDown' : 'chevronRight'" size="sm" />
                预计耗尽预警总开关
              </button>
            </h2>
            <span v-if="globalExpanded">开启后按供应商余额下降速率提前预警；单个供应商可在下方配置中覆盖开关与参数</span>
            <span v-else class="sp-balance-alert-global-summary">
              窗口 {{ Math.round(globalForm.window_seconds / 60) }} 分钟 · 预计耗尽 {{ globalForm.depletion_minutes }} 分钟 · 最小下降 {{ globalForm.min_drop }}
            </span>
          </div>
        </div>
        <label class="sp-switch-field">
          <span>全局启用</span>
          <span class="sp-inline">
            <Toggle v-model="globalForm.enabled" />
            <span class="sp-status" :class="globalForm.enabled ? 'good' : 'info'">{{ globalForm.enabled ? '已启用' : '已停用' }}</span>
          </span>
        </label>
      </header>
      <div v-if="globalExpanded && globalForm.enabled" id="depletion-global-body" class="sp-panel-body sp-form sp-balance-alert-global-form">
        <div class="sp-form-grid">
          <Input
            v-model="globalForm.window_minutes"
            type="number"
            min="1"
            max="1440"
            step="1"
            label="默认速率观测窗口（分钟）"
            hint="取窗口内最早的有效余额快照作基线，与当前余额之差按实际耗时折算消耗速率；默认 30 分钟。"
          />
          <Input
            v-model="globalForm.depletion_minutes"
            type="number"
            min="1"
            max="10080"
            step="1"
            label="默认预计耗尽阈值（分钟）"
            hint="按该速率推算余额将在此时长内耗尽时才触发预警，默认 60 分钟；还需同时满足下方最小下降金额。"
          />
          <Input
            v-model="globalForm.min_drop"
            type="number"
            min="0"
            step="0.01"
            label="默认窗口最小下降金额"
            hint="仅作波动过滤：窗口内余额下降不足该金额直接跳过；达到后仍须满足「预计耗尽阈值」才会预警，默认 1。"
          />
        </div>
        <div class="sp-form-note">需同时满足「下降 ≥ 最小下降金额」且「预计耗尽 ≤ 预计耗尽阈值」；总开关关闭时全部不触发，未覆盖的供应商继承以上默认值。修改后请点击「保存全局默认」。</div>
        <div class="sp-balance-alert-global-actions">
          <button class="sp-button primary" type="button" :disabled="savingGlobal" @click="saveGlobalSettings">
            {{ savingGlobal ? '保存中…' : '保存全局默认' }}
          </button>
        </div>
      </div>
    </section>

    <section class="sp-panel sp-balance-alert-panel" data-test="balance-config-section">
      <header class="sp-panel-head sp-balance-alert-config-head">
        <div class="sp-panel-title">
          <span class="sp-section-index">01</span>
          <div>
            <h2>供应商余额配置</h2>
            <span>余额严格小于阈值时产生低余额事件；余额同步后自动触发一次检查</span>
          </div>
        </div>
        <div class="sp-balance-alert-stat-tags" role="group" aria-label="按供应商状态筛选">
          <button
            v-for="tag in configStatTags"
            :key="tag.key"
            type="button"
            class="sp-tag sp-balance-alert-stat-tag"
            :class="[tag.tone, { active: configFilter === tag.key }]"
            :aria-pressed="configFilter === tag.key"
            :data-test="`config-stat-${tag.key}`"
            :title="tag.hint"
            @click="setConfigFilter(tag.key)"
          >
            {{ tag.label }} <strong>{{ tag.count }}</strong>
          </button>
        </div>
        <span class="sp-status info">{{ filteredConfigs.length }} / {{ configs.length }} 个供应商</span>
      </header>

      <DataTable
        :columns="configColumns"
        :data="filteredConfigs"
        :loading="loading"
        row-key="provider_id"
        :virtualize-threshold="1000"
        default-sort-key="enabled"
        default-sort-order="asc"
      >
        <template #cell-provider_name="{ row }">
          <div :class="disabledCellClass(row)">
            <div
              class="sp-entity sp-provider-name"
              :class="providerNameTypeClass(row.provider_type)"
              :style="providerNameTypeStyle(row.provider_type)"
            >{{ row.provider_name }}</div>
            <div class="sp-sub">{{ row.provider_code }} · {{ row.provider_type }}</div>
          </div>
        </template>
        <template #cell-last_balance="{ row }">
          <span :class="[balanceTone(row), disabledCellClass(row)]">{{ formatBalance(row.last_balance) }}</span>
        </template>
        <template #cell-threshold="{ row }">
          <div
            v-if="editingProviderId === row.provider_id"
            class="sp-inline sp-balance-alert-threshold-editor"
            :class="disabledCellClass(row)"
            @click.stop
          >
            <Input
              ref="inlineThresholdInput"
              v-model="editingThreshold"
              type="number"
              min="0"
              step="0.01"
              :aria-label="`${row.provider_name}预警阈值`"
              class="sp-balance-alert-threshold-input"
              @enter="saveInlineThreshold(row)"
            />
            <button
              class="sp-button small primary"
              type="button"
              :disabled="savingProviderId !== null"
              @click="saveInlineThreshold(row)"
            >
              {{ savingProviderId === row.provider_id ? '保存中…' : '保存' }}
            </button>
            <button
              class="sp-button small ghost"
              type="button"
              :disabled="savingProviderId !== null"
              @click="cancelInlineThreshold"
            >
              取消
            </button>
          </div>
          <button
            v-else
            type="button"
            class="sp-balance-alert-threshold-trigger"
            :class="[thresholdTone(row), disabledCellClass(row)]"
            :title="`点击修改 ${row.provider_name} 的预警阈值`"
            :aria-label="`点击修改 ${row.provider_name} 的预警阈值`"
            @click="startInlineThreshold(row)"
          >
            {{ formatBalance(row.threshold) }}
          </button>
        </template>
        <template #cell-enabled="{ row }">
          <div class="sp-inline" :class="disabledCellClass(row)">
            <Toggle
              :model-value="row.enabled"
              :aria-label="`${row.provider_name}余额预警${row.enabled ? '已启用' : '已停用'}`"
              @click.stop
              @update:model-value="toggleConfig(row, $event)"
            />
            <span class="sp-status" :class="row.enabled ? 'good' : 'info'">{{ row.enabled ? '已启用' : '已停用' }}</span>
          </div>
        </template>
        <template #cell-cooldown_seconds="{ row }">
          <span :class="disabledCellClass(row)">{{ formatCooldown(row.cooldown_seconds) }}</span>
        </template>
        <template #cell-depletion_minutes="{ row }">
          <div :class="disabledCellClass(row)">
            <span v-if="row.depletion_enabled">{{ formatDepletionConfig(row) }}</span>
            <span v-else-if="row.depletion_enabled_override === false" class="sp-sub">强制停用</span>
            <span v-else-if="!globalForm.enabled" class="sp-sub">总开关关闭</span>
            <span v-else class="sp-sub">未启用</span>
          </div>
        </template>
        <template #cell-last_scan_status="{ row }">
          <div :class="disabledCellClass(row)">
            <span class="sp-status" :class="scanStatusTone(row.last_scan_status)">{{ scanStatusLabel(row.last_scan_status) }}</span>
            <div v-if="row.last_scan_error" class="sp-sub sp-balance-alert-error-text">{{ row.last_scan_error }}</div>
          </div>
        </template>
        <template #cell-actions="{ row }">
          <button class="sp-button small ghost" :class="disabledCellClass(row)" type="button" @click="openConfigDialog(row)">编辑配置</button>
        </template>
        <template #empty>
          <div class="sp-panel-body sp-empty-state">
            {{ configFilter === 'all'
              ? '暂无已配置供应商，请先在供应商管理中创建供应商。'
              : '当前筛选下暂无供应商，点击上方「供应商数」标签可查看全部。' }}
          </div>
        </template>
      </DataTable>
    </section>

    <section class="sp-panel sp-balance-alert-panel" data-test="balance-events-section">
      <header class="sp-panel-head sp-balance-alert-filter-head">
        <div class="sp-panel-title">
          <span class="sp-section-index">02</span>
          <div>
            <h2>余额预警事件</h2>
            <span>低余额事件去重并自动闭环，耗尽风险按余额下降速率实时预警</span>
          </div>
        </div>
        <div class="sp-controls sp-balance-alert-filters">
          <Select
            v-model="eventTypeFilter"
            :options="eventTypeOptions"
            clearable
            aria-label="事件类型"
            class="sp-balance-alert-filter-control"
          />
          <Select
            v-model="eventStatusFilter"
            :options="eventStatusOptions"
            clearable
            aria-label="事件状态"
            class="sp-balance-alert-filter-control"
          />
          <button class="sp-button small ghost" type="button" @click="resetEventFilters">重置筛选</button>
        </div>
      </header>

      <DataTable
        :columns="eventColumns"
        :data="events"
        :loading="eventsLoading"
        row-key="id"
        :virtualize-threshold="1000"
      >
        <template #cell-provider_name="{ row }">
          <div
            class="sp-entity sp-provider-name"
            :class="providerNameTypeClass(row.provider_type)"
            :style="providerNameTypeStyle(row.provider_type)"
          >{{ row.provider_name }}</div>
          <div class="sp-sub">{{ row.provider_code }}</div>
        </template>
        <template #cell-event_type="{ row }">
          <span class="sp-tag" :class="row.event_type === 'balance_recovered' ? 'good' : 'warn'">{{ eventTypeLabel(row.event_type) }}</span>
          <div v-if="row.event_type === 'balance_depletion_expected'" class="sp-sub">{{ depletionDetail(row) }}</div>
        </template>
        <template #cell-status="{ row }">
          <span class="sp-status" :class="row.status === 'active' ? 'warn' : 'good'">{{ eventStatusLabel(row.status) }}</span>
        </template>
        <template #cell-balance="{ row }">
          <span :class="eventBalanceTone(row)">{{ formatBalance(row.balance) }}</span>
        </template>
        <template #cell-threshold="{ row }">
          <span v-if="row.event_type === 'balance_depletion_expected'" :class="eventThresholdTone(row)">
            ≤ {{ formatBalance(row.threshold) }} 分钟
          </span>
          <span v-else :class="eventThresholdTone(row)">{{ formatBalance(row.threshold) }}</span>
        </template>
        <template #cell-observed_at="{ row }">{{ formatDateTime(row.observed_at) }}</template>
        <template #cell-actions="{ row }">
          <button
            class="sp-button small"
            :class="row.status === 'resolved' ? 'danger' : 'ghost'"
            type="button"
            :disabled="row.status !== 'resolved' || deletingEventId !== null"
            :title="row.status === 'resolved' ? '删除余额预警事件' : '活动中的事件需等待余额恢复后才能删除'"
            @click="deleteEvent(row)"
          >
            {{ deletingEventId === row.id ? '删除中…' : row.status === 'resolved' ? '删除' : '等待恢复' }}
          </button>
        </template>
        <template #empty>
          <div class="sp-panel-body sp-empty-state">暂无余额预警事件。</div>
        </template>
      </DataTable>

      <div class="sp-pagination-row">
        <Pagination
          v-model:page="eventPage"
          v-model:page-size="eventPageSize"
          :total="eventTotal"
          :show-jump="eventTotal > 100"
          @update:page="loadEvents"
          @update:page-size="onEventPageSizeChange"
        />
      </div>
    </section>

    <BaseDialog :show="configDialogVisible" :title="configDialogTitle" width="normal" @close="closeConfigDialog">
      <div v-if="configForm" class="sp-form sp-balance-alert-config-dialog">
        <div class="sp-balance-alert-config-summary" aria-label="供应商余额预警摘要">
          <div>
            <span>供应商</span>
            <strong
              :class="providerNameTypeClass(configForm.providerType)"
              :style="providerNameTypeStyle(configForm.providerType)"
              :title="configForm.providerName"
            >{{ configForm.providerName }}</strong>
          </div>
          <div>
            <span>当前余额</span>
            <strong :class="configForm.balanceTone">{{ configForm.balanceDisplay }}</strong>
          </div>
          <div>
            <span>最近扫描</span>
            <strong :class="configForm.scanTone">{{ configForm.scanLabel }}</strong>
          </div>
        </div>
        <Input v-model="configForm.threshold" type="number" min="0" step="0.01" label="余额阈值" hint="余额严格小于该值时触发预警；填写 0 表示跳过预警。" />
        <Input
          :model-value="configForm.cooldown_seconds"
          type="number"
          min="0"
          step="60"
          label="通知冷却（秒）"
          hint="同一供应商、同一事件类型在冷却时间内不会重复投递。"
          @update:model-value="configForm.cooldown_seconds = $event"
        />
        <label class="sp-switch-field">
          <span>启用余额预警</span>
          <span class="sp-inline">
            <Toggle v-model="configForm.enabled" />
            <span class="sp-status" :class="configForm.enabled ? 'good' : 'info'">{{ configForm.enabled ? '已启用' : '已停用' }}</span>
          </span>
        </label>
        <label class="sp-switch-field">
          <span>预计耗尽预警</span>
          <span class="sp-inline">
            <Select
              v-model="configForm.depletion_mode"
              :options="depletionModeOptions"
              :searchable="false"
              aria-label="预计耗尽预警"
            />
          </span>
        </label>
        <div class="sp-form-note">当前全局总开关{{ globalForm.enabled ? '已启用' : '已停用' }}；默认窗口 {{ Math.round(globalForm.window_seconds / 60) }} 分钟、预计耗尽 {{ globalForm.depletion_minutes }} 分钟、最小下降 {{ globalForm.min_drop }}。下方参数留空即继承全局默认。</div>
        <template v-if="configForm.depletion_mode !== 'disabled'">
          <Input
            v-model="configForm.depletion_window_minutes"
            type="number"
            min="1"
            max="1440"
            step="1"
            label="速率观测窗口覆盖（分钟）"
            hint="留空表示继承全局默认；填写后仅对该供应商生效。"
          />
          <Input
            v-model="configForm.depletion_minutes"
            type="number"
            min="1"
            max="10080"
            step="1"
            label="预计耗尽阈值覆盖（分钟）"
            hint="留空表示继承全局默认；填写后仅对该供应商生效。"
          />
          <Input
            v-model="configForm.depletion_min_drop"
            type="number"
            min="0"
            step="0.01"
            label="窗口最小下降金额覆盖"
            hint="仅作波动过滤：窗口内下降不足该金额直接跳过，达到后仍需满足预计耗尽阈值；留空表示继承全局默认。"
          />
        </template>
        <div class="sp-form-note">余额同步成功后会立即触发该供应商检查；定时扫描每 15 分钟执行一次。</div>
      </div>
      <template #footer>
        <button class="sp-button" type="button" @click="closeConfigDialog">取消</button>
        <button class="sp-button primary" type="button" :disabled="savingProviderId !== null" @click="saveConfig">
          {{ savingProviderId !== null ? '保存中…' : '保存配置' }}
        </button>
      </template>
    </BaseDialog>
  </SupplierModuleLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import AdminSectionTabs from '@/components/admin/AdminSectionTabs.vue'
import { SupplierModuleLayout } from '@/components/admin/supplier-management'
import { supplierProviderTabs } from '@/components/admin/supplier-management/supplierSectionTabs'
import BaseDialog from '@/components/common/BaseDialog.vue'
import DataTable from '@/components/common/DataTable.vue'
import Input from '@/components/common/Input.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import type { Column } from '@/components/common/types'
import {
  getSupplierBalanceDepletionGlobalSettings,
  updateSupplierBalanceDepletionGlobalSettings,
  listSupplierBalanceAlertConfigs,
  listSupplierBalanceAlertEvents,
  deleteSupplierBalanceAlertEvent,
  scanSupplierBalanceAlerts,
  updateSupplierBalanceAlertConfig,
  type SupplierBalanceAlertConfig,
  type SupplierBalanceAlertConfigInput,
  type SupplierBalanceAlertEvent,
  type SupplierBalanceAlertEventListParams,
  type SupplierBalanceAlertScanResult,
} from '@/api/admin/supplierBalanceAlert'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const appStore = useAppStore()
const globalForm = ref({
  enabled: false,
  window_seconds: 1800,
  depletion_minutes: 60,
  min_drop: '1',
  window_minutes: '30',
})
const savingGlobal = ref(false)
const globalExpanded = ref(false)
const configs = ref<SupplierBalanceAlertConfig[]>([])
const events = ref<SupplierBalanceAlertEvent[]>([])
const loading = ref(false)
const eventsLoading = ref(false)
const scanning = ref(false)
const error = ref('')
const lastLoadedAt = ref('')
const scanResult = ref<SupplierBalanceAlertScanResult | null>(null)
const savingProviderId = ref<number | null>(null)
const editingProviderId = ref<number | null>(null)
const editingThreshold = ref('')
const inlineThresholdInput = ref<{ focus: () => void } | null>(null)
const eventPage = ref(1)
const eventPageSize = ref(10)
const eventTotal = ref(0)
const deletingEventId = ref<number | null>(null)
const eventTypeFilter = ref<string | number | boolean | null>(null)
const eventStatusFilter = ref<string | number | boolean | null>(null)
const configDialogVisible = ref(false)
const configDialogTitle = ref('编辑余额预警配置')
const configForm = ref<{
  providerId: number
  providerName: string
  providerType: string
  enabled: boolean
  threshold: string
  cooldown_seconds: string
  depletion_mode: 'inherit' | 'enabled' | 'disabled'
  depletion_window_minutes: string
  depletion_minutes: string
  depletion_min_drop: string
  balanceDisplay: string
  balanceTone: string
  scanLabel: string
  scanTone: string
} | null>(null)

const configColumns: Column[] = [
  { key: 'provider_name', label: '供应商', sortable: true },
  { key: 'last_balance', label: '当前余额', sortable: true },
  { key: 'threshold', label: '预警阈值', sortable: true },
  { key: 'enabled', label: '预警开关', sortable: true },
  { key: 'cooldown_seconds', label: '冷却时间', sortable: true },
  { key: 'depletion_minutes', label: '预计耗尽预警' },
  { key: 'last_scan_status', label: '最近扫描', sortable: true },
  { key: 'actions', label: '操作' },
]

const eventColumns: Column[] = [
  { key: 'provider_name', label: '供应商' },
  { key: 'event_type', label: '事件类型' },
  { key: 'status', label: '状态' },
  { key: 'balance', label: '观测余额' },
  { key: 'threshold', label: '阈值' },
  { key: 'observed_at', label: '发生时间' },
  { key: 'actions', label: '操作' },
]

const eventTypeOptions: SelectOption[] = [
  { value: 'balance_low', label: '余额不足' },
  { value: 'balance_recovered', label: '余额恢复' },
  { value: 'balance_depletion_expected', label: '余额预计耗尽' },
]

const eventStatusOptions: SelectOption[] = [
  { value: 'active', label: '活动中' },
  { value: 'resolved', label: '已恢复' },
]

const depletionModeOptions: SelectOption[] = [
  { value: 'inherit', label: '跟随全局' },
  { value: 'enabled', label: '强制启用' },
  { value: 'disabled', label: '强制停用' },
]

type ConfigStatFilter = 'all' | 'enabled' | 'low' | 'error' | 'disabled'
const configFilter = ref<ConfigStatFilter>('all')

const enabledConfigCount = computed(() => configs.value.filter((item) => item.enabled).length)
const activeLowCount = computed(() => configs.value.filter((item) => isActiveLowConfig(item)).length)
const scanFailureCount = computed(() => configs.value.filter((item) => item.last_scan_status === 'error').length)
const disabledProviderCount = computed(() => configs.value.filter((item) => !item.provider_enabled).length)

const configStatTags = computed(() => [
  { key: 'all' as const, label: '供应商数', count: configs.value.length, tone: 'info', hint: '已纳入余额扫描范围，点击查看全部' },
  { key: 'enabled' as const, label: '已启用预警', count: enabledConfigCount.value, tone: 'good', hint: '只看已启用预警的供应商' },
  { key: 'low' as const, label: '活动低余额', count: activeLowCount.value, tone: 'warn', hint: '只看当前余额低于阈值的供应商' },
  { key: 'error' as const, label: '最近扫描失败', count: scanFailureCount.value, tone: 'bad', hint: '只看最近一次扫描失败的供应商' },
  { key: 'disabled' as const, label: '已停用供应商', count: disabledProviderCount.value, tone: '', hint: '只看供应商本身已停用的记录' },
])

const disabledCellClass = (config: SupplierBalanceAlertConfig) =>
  config.provider_enabled ? '' : 'sp-balance-alert-disabled-cell'

const filteredConfigs = computed(() => {
  switch (configFilter.value) {
    case 'enabled':
      return configs.value.filter((item) => item.enabled)
    case 'low':
      return configs.value.filter((item) => isActiveLowConfig(item))
    case 'error':
      return configs.value.filter((item) => item.last_scan_status === 'error')
    case 'disabled':
      return configs.value.filter((item) => !item.provider_enabled)
    default:
      return configs.value
  }
})

function setConfigFilter(key: ConfigStatFilter): void {
  cancelInlineThreshold()
  configFilter.value = configFilter.value === key && key !== 'all' ? 'all' : key
}

async function loadAll(): Promise<boolean> {
  loading.value = true
  error.value = ''
  try {
    const [globalSettings, configResult, eventsLoaded] = await Promise.all([
      getSupplierBalanceDepletionGlobalSettings(),
      listSupplierBalanceAlertConfigs(),
      loadEvents(),
    ])
    globalForm.value = {
      enabled: globalSettings.enabled,
      window_seconds: globalSettings.window_seconds,
      depletion_minutes: globalSettings.depletion_minutes,
      min_drop: globalSettings.min_drop || '1',
      window_minutes: String(Math.round((globalSettings.window_seconds || 1800) / 60)),
    }
    configs.value = configResult.items ?? []
    if (!eventsLoaded) return false
    lastLoadedAt.value = new Date().toISOString()
    return true
  } catch (err) {
    error.value = extractApiErrorMessage(err, '加载余额预警数据失败')
    return false
  } finally {
    loading.value = false
  }
}

async function saveGlobalSettings(): Promise<void> {
  const form = globalForm.value
  const windowMinutes = Number(form.window_minutes)
  const minutes = Number(form.depletion_minutes)
  const minDrop = form.min_drop.trim()
  if (!Number.isFinite(windowMinutes) || windowMinutes < 1 || windowMinutes > 1440) {
    error.value = '默认速率观测窗口必须是 1 到 1440 之间的分钟数'
    return
  }
  if (!Number.isFinite(minutes) || minutes < 1 || minutes > 10080) {
    error.value = '默认预计耗尽阈值必须是 1 到 10080 之间的分钟数'
    return
  }
  if (!minDrop || Number.isNaN(Number(minDrop)) || Number(minDrop) < 0) {
    error.value = '默认窗口最小下降金额必须是大于或等于 0 的数字'
    return
  }
  savingGlobal.value = true
  error.value = ''
  try {
    const saved = await updateSupplierBalanceDepletionGlobalSettings({
      enabled: form.enabled,
      window_seconds: Math.floor(windowMinutes * 60),
      depletion_minutes: Math.floor(minutes),
      min_drop: minDrop,
    })
    globalForm.value = {
      enabled: saved.enabled,
      window_seconds: saved.window_seconds,
      depletion_minutes: saved.depletion_minutes,
      min_drop: saved.min_drop || '1',
      window_minutes: String(Math.round((saved.window_seconds || 1800) / 60)),
    }
    const configResult = await listSupplierBalanceAlertConfigs()
    configs.value = configResult.items ?? []
    appStore.showSuccess('预计耗尽预警全局设置已保存')
  } catch (err) {
    error.value = extractApiErrorMessage(err, '保存预计耗尽预警全局设置失败')
  } finally {
    savingGlobal.value = false
  }
}

async function loadEvents(): Promise<boolean> {
  eventsLoading.value = true
  try {
    const params: SupplierBalanceAlertEventListParams = {
      page: eventPage.value,
      page_size: eventPageSize.value,
      event_type: asStringFilter(eventTypeFilter.value) as SupplierBalanceAlertEventListParams['event_type'],
      status: asStringFilter(eventStatusFilter.value) as SupplierBalanceAlertEventListParams['status'],
    }
    const result = await listSupplierBalanceAlertEvents(params)
    events.value = result.items ?? []
    eventTotal.value = result.total ?? 0
    return true
  } catch (err) {
    error.value = extractApiErrorMessage(err, '加载余额预警事件失败')
    return false
  } finally {
    eventsLoading.value = false
  }
}

async function deleteEvent(event: SupplierBalanceAlertEvent): Promise<void> {
  if (deletingEventId.value !== null) return
  if (event.status !== 'resolved') {
    error.value = '活动中的余额预警事件不能删除，请等待余额恢复后再删除'
    return
  }
  if (!window.confirm(`确认删除「${event.provider_name}」的${eventTypeLabel(event.event_type)}事件？删除后无法恢复。`)) return

  deletingEventId.value = event.id
  error.value = ''
  try {
    await deleteSupplierBalanceAlertEvent(event.id)
    if (!(await loadEvents())) return
    const maxPage = Math.max(1, Math.ceil(eventTotal.value / eventPageSize.value))
    if (eventPage.value > maxPage) {
      eventPage.value = maxPage
      if (!(await loadEvents())) return
    }
    appStore.showSuccess('余额预警事件已删除')
  } catch (err) {
    error.value = extractApiErrorMessage(err, '删除余额预警事件失败')
  } finally {
    deletingEventId.value = null
  }
}

async function runScan(): Promise<void> {
  scanning.value = true
  error.value = ''
  scanResult.value = null
  try {
    scanResult.value = await scanSupplierBalanceAlerts()
    if (!(await loadAll())) return
    appStore.showSuccess(scanSummary(scanResult.value))
  } catch (err) {
    error.value = extractApiErrorMessage(err, '手动扫描余额失败')
  } finally {
    scanning.value = false
  }
}

function openConfigDialog(config: SupplierBalanceAlertConfig): void {
  configDialogTitle.value = `编辑「${config.provider_name}」余额预警`
  configForm.value = {
    providerId: config.provider_id,
    providerName: config.provider_name,
    providerType: config.provider_type,
    enabled: config.enabled,
    threshold: config.threshold || '0',
    cooldown_seconds: String(config.cooldown_seconds || 0),
    depletion_mode: config.depletion_enabled_override === true
      ? 'enabled'
      : config.depletion_enabled_override === false
        ? 'disabled'
        : 'inherit',
    depletion_window_minutes: config.depletion_window_seconds_override
      ? String(Math.round(config.depletion_window_seconds_override / 60))
      : '',
    depletion_minutes: config.depletion_minutes_override ? String(config.depletion_minutes_override) : '',
    depletion_min_drop: config.depletion_min_drop_override ?? '',
    balanceDisplay: formatBalance(config.last_balance),
    balanceTone: isActiveLowConfig(config) ? 'sp-balance-alert-low' : 'sp-balance-alert-normal',
    scanLabel: scanStatusLabel(config.last_scan_status),
    scanTone: scanStatusTone(config.last_scan_status),
  }
  configDialogVisible.value = true
}

function forceCloseConfigDialog(): void {
  configDialogVisible.value = false
  configForm.value = null
}

function closeConfigDialog(): void {
  if (savingProviderId.value !== null) return
  forceCloseConfigDialog()
}

async function saveConfig(): Promise<void> {
  const form = configForm.value
  if (!form) return
  const threshold = form.threshold.trim()
  const cooldownSeconds = Number(form.cooldown_seconds)
  if (!threshold || Number.isNaN(Number(threshold)) || Number(threshold) < 0) {
    error.value = '余额阈值必须是大于或等于 0 的数字'
    return
  }
  if (!Number.isFinite(cooldownSeconds) || cooldownSeconds < 0) {
    error.value = '通知冷却时间必须是大于或等于 0 的秒数'
    return
  }

  let depletionWindowSecondsOverride: number | null = null
  let depletionMinutesOverride: number | null = null
  let depletionMinDropOverride = ''
  if (form.depletion_mode !== 'disabled') {
    const windowRaw = form.depletion_window_minutes.trim()
    const minutesRaw = form.depletion_minutes.trim()
    const minDrop = form.depletion_min_drop.trim()
    if (windowRaw !== '') {
      const windowMinutes = Number(windowRaw)
      if (!Number.isFinite(windowMinutes) || windowMinutes < 1 || windowMinutes > 1440) {
        error.value = '速率观测窗口必须是 1 到 1440 之间的分钟数'
        return
      }
      depletionWindowSecondsOverride = Math.floor(windowMinutes * 60)
    }
    if (minutesRaw !== '') {
      const minutes = Number(minutesRaw)
      if (!Number.isFinite(minutes) || minutes < 1 || minutes > 10080) {
        error.value = '预计耗尽阈值必须是 1 到 10080 之间的分钟数'
        return
      }
      depletionMinutesOverride = Math.floor(minutes)
    }
    if (minDrop !== '') {
      if (Number.isNaN(Number(minDrop)) || Number(minDrop) < 0) {
        error.value = '窗口最小下降金额必须是大于或等于 0 的数字'
        return
      }
      depletionMinDropOverride = minDrop
    }
  }

  const input: SupplierBalanceAlertConfigInput = {
    enabled: form.enabled,
    threshold,
    cooldown_seconds: Math.floor(cooldownSeconds),
    depletion_enabled_override: form.depletion_mode === 'inherit' ? null : form.depletion_mode === 'enabled',
    depletion_window_seconds_override: depletionWindowSecondsOverride,
    depletion_minutes_override: depletionMinutesOverride,
    depletion_min_drop_override: depletionMinDropOverride === '' ? null : depletionMinDropOverride,
  }
  savingProviderId.value = form.providerId
  error.value = ''
  try {
    const saved = await updateSupplierBalanceAlertConfig(form.providerId, input)
    const index = configs.value.findIndex((item) => item.provider_id === form.providerId)
    if (index >= 0) configs.value[index] = saved
    forceCloseConfigDialog()
    appStore.showSuccess('余额预警配置已保存')
  } catch (err) {
    error.value = extractApiErrorMessage(err, '保存余额预警配置失败')
  } finally {
    savingProviderId.value = null
  }
}

async function toggleConfig(config: SupplierBalanceAlertConfig, enabled: boolean): Promise<void> {
  if (savingProviderId.value !== null) return
  savingProviderId.value = config.provider_id
  try {
    const saved = await updateSupplierBalanceAlertConfig(config.provider_id, {
      enabled,
      threshold: config.threshold,
      cooldown_seconds: config.cooldown_seconds,
      depletion_enabled_override: config.depletion_enabled_override ?? null,
      depletion_window_seconds_override: config.depletion_window_seconds_override ?? null,
      depletion_minutes_override: config.depletion_minutes_override ?? null,
      depletion_min_drop_override: config.depletion_min_drop_override ?? null,
    })
    const index = configs.value.findIndex((item) => item.provider_id === config.provider_id)
    if (index >= 0) configs.value[index] = saved
    appStore.showSuccess(`${config.provider_name}余额预警已${enabled ? '启用' : '停用'}`)
  } catch (err) {
    error.value = extractApiErrorMessage(err, '更新余额预警开关失败')
  } finally {
    savingProviderId.value = null
  }
}

function startInlineThreshold(config: SupplierBalanceAlertConfig): void {
  if (savingProviderId.value !== null) return
  editingProviderId.value = config.provider_id
  editingThreshold.value = config.threshold || '0'
}

function cancelInlineThreshold(): void {
  if (savingProviderId.value !== null) return
  editingProviderId.value = null
  editingThreshold.value = ''
}

async function saveInlineThreshold(config: SupplierBalanceAlertConfig): Promise<void> {
  if (savingProviderId.value !== null || editingProviderId.value !== config.provider_id) return
  const threshold = editingThreshold.value.trim()
  if (!threshold || !Number.isFinite(Number(threshold)) || Number(threshold) < 0) {
    appStore.showError('余额阈值必须是大于或等于 0 的数字')
    return
  }
  savingProviderId.value = config.provider_id
  try {
    const saved = await updateSupplierBalanceAlertConfig(config.provider_id, {
      enabled: config.enabled,
      threshold,
      cooldown_seconds: config.cooldown_seconds,
      depletion_enabled_override: config.depletion_enabled_override ?? null,
      depletion_window_seconds_override: config.depletion_window_seconds_override ?? null,
      depletion_minutes_override: config.depletion_minutes_override ?? null,
      depletion_min_drop_override: config.depletion_min_drop_override ?? null,
    })
    const index = configs.value.findIndex((item) => item.provider_id === config.provider_id)
    if (index >= 0) configs.value[index] = saved
    editingProviderId.value = null
    editingThreshold.value = ''
    appStore.showSuccess(`${config.provider_name}预警阈值已保存`)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '保存余额预警阈值失败'))
  } finally {
    savingProviderId.value = null
  }
}

function resetEventFilters(): void {
  eventTypeFilter.value = null
  eventStatusFilter.value = null
  eventPage.value = 1
  void loadEvents()
}

function onEventPageSizeChange(): void {
  eventPage.value = 1
  void loadEvents()
}

function scanSummary(result: SupplierBalanceAlertScanResult): string {
  return `扫描完成：检查 ${result.checked} 个，触发 ${result.triggered} 个，恢复 ${result.recovered} 个，预计耗尽 ${result.depletion_triggered ?? 0} 个，失败 ${result.failed} 个`
}

function formatDepletionConfig(config: SupplierBalanceAlertConfig): string {
  const global = globalForm.value
  const minutes = config.depletion_minutes || global.depletion_minutes || 60
  const windowMinutes = Math.round((config.depletion_window_seconds || global.window_seconds || 1800) / 60)
  const hasParamOverride =
    config.depletion_window_seconds_override != null ||
    config.depletion_minutes_override != null ||
    (config.depletion_min_drop_override != null && config.depletion_min_drop_override !== '')
  const prefix =
    config.depletion_enabled_override === true
      ? '强制启用'
      : hasParamOverride
        ? '参数覆盖'
        : '跟随全局'
  return `${prefix} · ≤ ${minutes} 分钟（窗口 ${windowMinutes} 分钟 · 最小下降 ${formatBalance(config.depletion_min_drop)}）`
}

function depletionDetail(event: SupplierBalanceAlertEvent): string {
  const parts: string[] = []
  if (event.depletion_eta_minutes) parts.push(`预计 ${formatBalance(event.depletion_eta_minutes)} 分钟耗尽`)
  if (event.burn_rate_per_hour) parts.push(`速率 ${formatBalance(event.burn_rate_per_hour)}/小时`)
  if (event.window_seconds) parts.push(`窗口 ${Math.round(event.window_seconds / 60)} 分钟`)
  return parts.join(' · ')
}

function formatBalance(value?: string | null): string {
  if (value === undefined || value === null || value === '') return '—'
  const number = Number(value)
  return Number.isFinite(number) ? number.toLocaleString('zh-CN', { maximumFractionDigits: 8 }) : value
}

function formatCooldown(seconds: number): string {
  if (!seconds || seconds < 0) return '不冷却'
  if (seconds % 86400 === 0) return `${seconds / 86400} 天`
  if (seconds % 3600 === 0) return `${seconds / 3600} 小时`
  if (seconds % 60 === 0) return `${seconds / 60} 分钟`
  return `${seconds} 秒`
}

function formatDateTime(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString('zh-CN', { hour12: false })
}

function isActiveLowConfig(config: SupplierBalanceAlertConfig): boolean {
  if (!config.enabled || !config.last_balance || !config.threshold || Number(config.threshold) <= 0) return false
  return Number(config.last_balance) < Number(config.threshold)
}

function balanceTone(config: SupplierBalanceAlertConfig): string {
  return isActiveLowConfig(config) ? 'sp-balance-alert-low' : 'sp-balance-alert-normal'
}

function scanStatusTone(status: string): string {
  if (status === 'ok') return 'good'
  if (status === 'error') return 'bad'
  if (status === 'skipped') return 'warn'
  return 'info'
}

function scanStatusLabel(status: string): string {
  if (status === 'ok') return '正常'
  if (status === 'error') return '失败'
  if (status === 'skipped') return '已跳过'
  return '未扫描'
}

const PROVIDER_NAME_TYPE_CLASSES: Record<string, string> = {
  sub2api: 'type-sub2api',
  newapi: 'type-newapi',
}

function providerNameTypeClass(providerType?: string): string {
  const normalized = providerType?.trim().toLowerCase() || ''
  if (PROVIDER_NAME_TYPE_CLASSES[normalized]) {
    return PROVIDER_NAME_TYPE_CLASSES[normalized]
  }
  // 未知类型使用随机色类，具体颜色由 providerNameTypeStyle 按类型稳定哈希生成
  return normalized ? 'type-random' : 'type-default'
}

function providerNameTypeStyle(providerType?: string): Record<string, string> | undefined {
  const normalized = providerType?.trim().toLowerCase() || ''
  if (!normalized || PROVIDER_NAME_TYPE_CLASSES[normalized]) return undefined
  let hash = 0
  for (let i = 0; i < normalized.length; i += 1) {
    hash = ((hash << 5) - hash + normalized.charCodeAt(i)) | 0
  }
  const hue = Math.abs(hash) % 360
  return { color: `hsl(${hue} 62% 42%)` }
}

function eventBalanceTone(event: SupplierBalanceAlertEvent): string {
  return event.event_type === 'balance_recovered' ? 'sp-balance-alert-recovered' : 'sp-balance-alert-low'
}

function thresholdTone(config: SupplierBalanceAlertConfig): string {
  return isActiveLowConfig(config) ? 'sp-balance-alert-low' : 'sp-balance-alert-muted'
}

function eventThresholdTone(event: SupplierBalanceAlertEvent): string {
  return event.event_type === 'balance_recovered' ? 'sp-balance-alert-recovered' : 'sp-balance-alert-low'
}

function eventTypeLabel(eventType: string): string {
  if (eventType === 'balance_recovered') return '余额恢复'
  if (eventType === 'balance_depletion_expected') return '余额预计耗尽'
  return '余额不足'
}

function eventStatusLabel(status: string): string {
  return status === 'active' ? '活动中' : status === 'resolved' ? '已恢复' : status
}

function asStringFilter(value: string | number | boolean | null): string | undefined {
  return typeof value === 'string' && value ? value : undefined
}

watch([eventTypeFilter, eventStatusFilter], () => {
  eventPage.value = 1
  void loadEvents()
})

watch(editingProviderId, async (providerId) => {
  if (providerId === null) return
  await nextTick()
  inlineThresholdInput.value?.focus()
})

onMounted(() => {
  void loadAll()
})
</script>

<style scoped>
.sp-balance-alert-config-head { flex-wrap: wrap; }
.sp-balance-alert-stat-tags {
  display: flex;
  flex: 1 1 auto;
  justify-content: center;
  flex-wrap: wrap;
  gap: 0.5rem;
  min-width: 0;
}
.sp-balance-alert-stat-tag {
  cursor: pointer;
  font-family: inherit;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.sp-balance-alert-stat-tag:hover {
  border-color: currentColor;
}
.sp-balance-alert-stat-tag strong {
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
.sp-balance-alert-stat-tag.active {
  border-color: currentColor;
  box-shadow: inset 0 0 0 1px currentColor;
  font-weight: 600;
}
.sp-balance-alert-disabled-cell {
  filter: grayscale(1);
  opacity: 0.62;
}
.sp-balance-alert-disabled-cell,
.sp-balance-alert-disabled-cell :deep(*) {
  color: var(--sp-muted) !important;
}
.sp-balance-alert-disabled-cell :deep(.sp-status),
.sp-balance-alert-disabled-cell :deep(.sp-balance-alert-threshold-trigger) {
  border-color: var(--sp-line);
  background: transparent;
}
.sp-balance-alert-panel { margin-bottom: 1rem; }
.sp-balance-alert-collapse-trigger {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  color: inherit;
  font: inherit;
}
.sp-balance-alert-collapse-trigger:hover { color: var(--sp-cyan); text-decoration: none; }
.sp-balance-alert-global-summary { font-variant-numeric: tabular-nums; }
.sp-balance-alert-global-form {
  grid-template-columns: minmax(0, 1fr);
  gap: 0.75rem;
  align-content: start;
}
.sp-balance-alert-global-form .sp-form-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 1rem;
}
.sp-balance-alert-global-actions { display: flex; justify-content: flex-end; }
@media (max-width: 900px) {
  .sp-balance-alert-global-form .sp-form-grid { grid-template-columns: 1fr; }
}
.sp-balance-alert-loaded { margin: 0; padding: 0.45rem 0.65rem; border-left: 0; background: var(--sp-panel-2); }
.sp-balance-alert-filter-head { align-items: flex-start; }
.sp-balance-alert-filters { justify-content: flex-end; }
.sp-balance-alert-filter-control { min-width: 9rem; }
.sp-balance-alert-error-text { max-width: 16rem; overflow: hidden; color: var(--sp-red); text-overflow: ellipsis; }
.sp-balance-alert-low { color: var(--sp-red); font-weight: 700; font-variant-numeric: tabular-nums; }
.sp-balance-alert-normal { color: var(--sp-text); font-variant-numeric: tabular-nums; }
.sp-balance-alert-recovered { color: var(--sp-green); font-weight: 600; font-variant-numeric: tabular-nums; }
.sp-balance-alert-muted { color: var(--sp-muted); font-variant-numeric: tabular-nums; }
.sp-balance-alert-threshold-trigger {
  padding: 0.2rem 0.35rem;
  border: 1px solid transparent;
  border-radius: 0.4rem;
  background: transparent;
  font-family: inherit;
  font-size: 0.875rem;
  cursor: pointer;
  transition: border-color 0.15s ease, background 0.15s ease;
}
.sp-balance-alert-threshold-trigger:hover {
  border-color: color-mix(in srgb, currentColor 40%, transparent);
  background: color-mix(in srgb, currentColor 7%, transparent);
}
.sp-balance-alert-threshold-editor { flex-wrap: nowrap; gap: 0.375rem; }
.sp-balance-alert-threshold-input { width: 7rem; }
.sp-balance-alert-threshold-input :deep(.input) {
  padding-top: 0.3rem;
  padding-bottom: 0.3rem;
  font-size: 0.8125rem;
}
.sp-balance-alert-panel .sp-num { font-variant-numeric: tabular-nums; }
.sp-empty-state { color: var(--sp-muted); text-align: center; }
.sp-pagination-row { display: flex; justify-content: flex-end; padding: 0.75rem 1rem 1rem; }

/* 编辑配置弹窗内容（BaseDialog Teleport 后脱离 .supplier-management-page） */
.sp-balance-alert-config-dialog { grid-template-columns: 1fr; gap: 1rem; }
.sp-balance-alert-config-summary {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 0.625rem;
  padding: 0.75rem;
  border: 1px solid color-mix(in srgb, var(--sp-cyan) 22%, var(--sp-line));
  border-radius: 0.7rem;
  background: color-mix(in srgb, var(--sp-cyan) 5%, var(--sp-panel));
}
.sp-balance-alert-config-summary > div { display: grid; gap: 0.25rem; min-width: 0; }
.sp-balance-alert-config-summary span { color: var(--sp-muted); font-size: 0.72rem; }
.sp-balance-alert-config-summary strong {
  overflow: hidden;
  color: var(--sp-text);
  font-size: 0.875rem;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sp-balance-alert-config-summary strong.sp-balance-alert-low { color: var(--sp-red); }
.sp-balance-alert-config-summary strong.type-sub2api { color: var(--sp-green); }
.sp-balance-alert-config-summary strong.type-newapi { color: var(--sp-violet); }
.sp-balance-alert-config-summary strong.good { color: var(--sp-green); }
.sp-balance-alert-config-summary strong.bad { color: var(--sp-red); }
.sp-balance-alert-config-summary strong.warn { color: var(--sp-amber); }
.sp-balance-alert-config-summary strong.info { color: var(--sp-blue); }
.sp-balance-alert-config-dialog .sp-switch-field {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  color: var(--sp-text);
  font-size: 0.875rem;
  font-weight: 600;
}

/* BaseDialog Teleport 到 body 后需要重声明 sp 变量，避免弹窗内容配色失效 */
:global(.modal-content:has(.sp-balance-alert-config-dialog)) {
  --sp-panel: #ffffff;
  --sp-panel-2: #f9fafb;
  --sp-panel-3: #f3f4f6;
  --sp-line: #e5e7eb;
  --sp-soft: #f1f5f9;
  --sp-text: #111827;
  --sp-muted: #64748b;
  --sp-dim: #94a3b8;
  --sp-cyan: rgb(var(--color-primary-500));
  --sp-green: #16a34a;
  --sp-amber: #d97706;
  --sp-orange: #ea580c;
  --sp-red: #dc2626;
  --sp-blue: #2563eb;
  --sp-violet: #7c3aed;
  color: var(--sp-text);
  background: var(--sp-panel);
}
:global(.dark .modal-content:has(.sp-balance-alert-config-dialog)) {
  --sp-panel: #1f2937;
  --sp-panel-2: #111827;
  --sp-panel-3: #374151;
  --sp-line: #374151;
  --sp-soft: #374151;
  --sp-text: #f9fafb;
  --sp-muted: #9ca3af;
  --sp-dim: #6b7280;
  color: var(--sp-text);
  background: var(--sp-panel);
}
:global(.modal-content:has(.sp-balance-alert-config-dialog) .modal-footer) {
  border-color: var(--sp-line);
  background: var(--sp-panel);
}
:global(.modal-content:has(.sp-balance-alert-config-dialog) .modal-footer .sp-button.primary) {
  border-color: var(--sp-cyan, #3b82f6);
  background: var(--sp-cyan, #3b82f6);
  color: #fff;
}
:global(.modal-content:has(.sp-balance-alert-config-dialog) .modal-footer .sp-button.primary:hover) {
  border-color: rgb(var(--color-primary-600));
  background: rgb(var(--color-primary-600));
  color: #fff;
}

@media (max-width: 760px) {
  .sp-balance-alert-config-head { align-items: flex-start; }
  .sp-balance-alert-stat-tags { flex: 1 1 100%; justify-content: flex-start; }
  .sp-balance-alert-filter-head { align-items: stretch; }
  .sp-balance-alert-filters { justify-content: stretch; }
  .sp-balance-alert-filter-control { min-width: 0; flex: 1 1 8rem; }
  .sp-balance-alert-config-summary { grid-template-columns: 1fr; }
}
</style>
