<template>
  <BaseDialog :show="show" :title="title" width="full" @close="emit('close')">
    <div class="sp-profit-detail" data-test="supplier-profit-detail-dialog">
      <p v-if="subtitle" class="sp-profit-detail-subtitle">{{ subtitle }}</p>
      <div v-if="stats.length" class="sp-profit-detail-stats">
        <div v-for="stat in stats" :key="stat.label" class="sp-profit-detail-stat" :class="stat.tone ? `is-${stat.tone}` : ''">
          <span>{{ stat.label }}</span>
          <strong>{{ stat.value }}</strong>
        </div>
      </div>
      <section class="sp-profit-history" data-test="supplier-profit-history">
        <header class="sp-profit-history-head">
          <div class="sp-profit-history-title">
            <h3>{{ historyTitle }}</h3>
            <p v-if="historySummary" class="sp-profit-history-summary">{{ historySummary }}</p>
          </div>
          <div class="sp-profit-history-legend" aria-hidden="true">
            <span class="profit"><i></i>盈利</span>
            <span class="loss"><i></i>倒亏</span>
          </div>
        </header>
        <div class="sp-profit-history-canvas">
          <div v-if="historyChartData" class="sp-profit-history-chart" data-test="supplier-profit-history-chart">
            <Line :data="historyChartData" :options="historyChartOptions" />
          </div>
          <div v-else-if="historyLoading" class="sp-profit-history-empty">历史收益加载中…</div>
          <div v-else class="sp-profit-history-empty">暂无历史收益数据</div>
        </div>
      </section>
      <DataTable
        :columns="columns"
        :data="rows"
        :loading="loading"
        row-key="key"
        :virtualize-threshold="500"
      >
        <template v-for="col in columns" :key="col.key" #[`cell-${col.key}`]="{ row }">
          <template v-if="row.cells[col.key]">
            <div
              class="sp-profit-detail-cell"
              :class="[
                `cell-${col.key}`,
                row.cells[col.key].tone ? `is-${row.cells[col.key].tone}` : '',
              ]"
            >
              <span class="sp-profit-detail-value">{{ row.cells[col.key].text }}</span>
            </div>
            <div v-if="row.cells[col.key].sub" class="sp-sub">{{ row.cells[col.key].sub }}</div>
          </template>
          <span v-else class="sp-sub">—</span>
        </template>
        <template #empty>
          <div class="sp-profit-detail-empty">{{ emptyText || '当前没有明细数据' }}</div>
        </template>
      </DataTable>
      <p v-if="note" class="sp-profit-detail-note">{{ note }}</p>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Filler,
  Tooltip,
  Legend,
  type ChartOptions,
  type TooltipItem,
} from 'chart.js'
import { Line } from 'vue-chartjs'
import BaseDialog from '@/components/common/BaseDialog.vue'
import DataTable from '@/components/common/DataTable.vue'
import type { Column } from '@/components/common/types'
import type { SummaryDetailRow, SummaryDetailStat } from './SupplierSummaryDetailDialog.vue'

ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, Filler, Tooltip, Legend)

export interface ProfitHistoryPoint {
  date: string
  profit: number
  local_cost: number
  upstream_cost: number
}

const props = withDefaults(defineProps<{
  show: boolean
  title: string
  subtitle?: string
  stats?: SummaryDetailStat[]
  columns: Column[]
  rows: SummaryDetailRow[]
  loading?: boolean
  emptyText?: string
  note?: string
  historyTitle?: string
  historyPoints?: ProfitHistoryPoint[]
  historyLoading?: boolean
}>(), {
  subtitle: '',
  stats: () => [],
  loading: false,
  emptyText: '',
  note: '',
  historyTitle: '近 30 天收益走势',
  historyPoints: () => [],
  historyLoading: false,
})

const emit = defineEmits<{ (e: 'close'): void }>()

function formatCurrency(value: number): string {
  const amount = Number.isFinite(value) ? value : 0
  return `¥ ${amount.toLocaleString('zh-CN', { maximumFractionDigits: 2 })}`
}

function formatSignedCurrency(value: number): string {
  const amount = Number.isFinite(value) ? value : 0
  const text = formatCurrency(Math.abs(amount))
  if (amount > 0) return `+${text}`
  if (amount < 0) return `-${text}`
  return text
}

function formatDateLabel(date: string): string {
  const parts = String(date || '').split('-')
  if (parts.length >= 3) return `${Number(parts[1])}/${Number(parts[2])}`
  return date
}

const historySummary = computed(() => {
  const points = props.historyPoints
  if (!points.length) return ''
  const total = points.reduce((sum, point) => sum + Number(point.profit || 0), 0)
  const profitDays = points.filter(point => Number(point.profit) > 0).length
  const lossDays = points.filter(point => Number(point.profit) < 0).length
  return `累计 ${formatSignedCurrency(total)} · 盈利 ${profitDays} 天 · 倒亏 ${lossDays} 天`
})

const historyChartData = computed(() => {
  const points = props.historyPoints
  if (!points.length) return null
  const profits = points.map(point => Number(point.profit || 0))
  return {
    labels: points.map(point => formatDateLabel(point.date)),
    datasets: [
      {
        label: '每日收益',
        data: profits,
        borderColor: '#3b82f6',
        backgroundColor: 'rgba(59, 130, 246, 0.10)',
        borderWidth: 2,
        fill: true,
        tension: 0.35,
        pointRadius: 3,
        pointHoverRadius: 5,
        pointBackgroundColor: profits.map(value => (value >= 0 ? '#16a34a' : '#dc2626')),
        pointBorderColor: 'rgba(255, 255, 255, 0.9)',
        pointBorderWidth: 1,
      },
    ],
  }
})

const historyChartOptions = computed<ChartOptions<'line'>>(() => {
  const isDark = typeof document !== 'undefined' && document.documentElement.classList.contains('dark')
  return {
    responsive: true,
    maintainAspectRatio: false,
    interaction: { mode: 'index' as const, intersect: false },
    plugins: {
      legend: { display: false },
      tooltip: {
        backgroundColor: isDark ? '#1f2937' : '#ffffff',
        titleColor: isDark ? '#f9fafb' : '#111827',
        bodyColor: isDark ? '#d1d5db' : '#334155',
        borderColor: isDark ? '#374151' : '#e2e8f0',
        borderWidth: 1,
        callbacks: {
          label(context: TooltipItem<'line'>) {
            return `当日收益: ${formatSignedCurrency(Number(context.parsed.y ?? 0))}`
          },
          afterBody(items: TooltipItem<'line'>[]) {
            const point = props.historyPoints[items[0]?.dataIndex ?? -1]
            if (!point) return []
            return [`本地成本 ${formatCurrency(point.local_cost)} · 上游成本 ${formatCurrency(point.upstream_cost)}`]
          },
        },
      },
    },
    scales: {
      x: {
        ticks: {
          color: isDark ? '#9ca3af' : '#64748b',
          maxRotation: 0,
          autoSkip: true,
          maxTicksLimit: 10,
        },
        grid: { display: false },
      },
      y: {
        beginAtZero: true,
        ticks: {
          color: isDark ? '#9ca3af' : '#64748b',
          callback(value: string | number) {
            return formatSignedCurrency(Number(value))
          },
        },
        grid: {
          color: isDark ? 'rgba(148, 163, 184, 0.16)' : 'rgba(100, 116, 139, 0.12)',
        },
      },
    },
  }
})
</script>

<style scoped>
/* BaseDialog 通过 Teleport 挂到 body，供应商页面根节点变量不可用；这里自行声明兜底变量。 */
:global(.modal-content:has(.sp-profit-detail)) {
  max-width: min(1400px, 94vw) !important;
}

.sp-profit-detail {
  --sp-panel: #ffffff;
  --sp-panel-2: #f8fafc;
  --sp-line: #e2e8f0;
  --sp-text: #0f172a;
  --sp-muted: #64748b;
  --sp-blue: #3b82f6;
  --sp-cyan: rgb(var(--color-primary-500));
  --sp-red: #dc2626;
  --sp-amber: #d97706;
  --sp-green: #16a34a;
  --sp-violet: #7c3aed;
  display: flex;
  flex-direction: column;
  gap: 14px;
  color: var(--sp-text);
}

.dark .sp-profit-detail {
  --sp-panel: #111827;
  --sp-panel-2: #1f2937;
  --sp-line: #374151;
  --sp-text: #f1f5f9;
  --sp-muted: #94a3b8;
  --sp-cyan: rgb(var(--color-primary-400));
}

.sp-profit-detail-subtitle {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--sp-muted);
}

.sp-profit-detail-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 10px;
}

.sp-profit-detail-stat {
  --stat-accent: var(--sp-cyan);
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 11px 13px 11px 15px;
  border: 1px solid var(--sp-line);
  border-radius: 10px;
  background: linear-gradient(180deg, color-mix(in srgb, var(--stat-accent) 9%, var(--sp-panel-2)), var(--sp-panel-2));
  overflow: hidden;
}

.sp-profit-detail-stat::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 3px;
  background: var(--stat-accent);
}

.sp-profit-detail-stat:nth-child(2) { --stat-accent: var(--sp-amber); }
.sp-profit-detail-stat:nth-child(3) { --stat-accent: var(--sp-blue); }
.sp-profit-detail-stat:nth-child(4) { --stat-accent: var(--sp-violet); }
.sp-profit-detail-stat.is-danger { --stat-accent: var(--sp-red); }
.sp-profit-detail-stat.is-warn { --stat-accent: var(--sp-amber); }
.sp-profit-detail-stat.is-ok { --stat-accent: var(--sp-green); }

.sp-profit-detail-stat span {
  font-size: 11.5px;
  color: var(--sp-muted);
}

.sp-profit-detail-stat strong {
  font-size: 20px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  line-height: 1.2;
  color: var(--stat-accent);
}

.sp-profit-history {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px 14px 14px;
  border: 1px solid var(--sp-line);
  border-radius: 10px;
  background: var(--sp-panel-2);
}

.sp-profit-history-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.sp-profit-history-title h3 {
  margin: 0;
  font-size: 14px;
  font-weight: 700;
  color: var(--sp-text);
}

.sp-profit-history-summary {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--sp-muted);
  font-variant-numeric: tabular-nums;
}

.sp-profit-history-legend {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 11.5px;
  color: var(--sp-muted);
}

.sp-profit-history-legend i {
  display: inline-block;
  width: 8px;
  height: 8px;
  margin-right: 5px;
  border-radius: 50%;
}

.sp-profit-history-legend .profit i { background: var(--sp-green); }
.sp-profit-history-legend .loss i { background: var(--sp-red); }

.sp-profit-history-canvas {
  height: 260px;
  padding: 8px 6px 4px;
  border: 1px solid var(--sp-line);
  border-radius: 8px;
  background: var(--sp-panel);
}

.sp-profit-history-chart {
  width: 100%;
  height: 100%;
}

.sp-profit-history-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: var(--sp-muted);
  font-size: 12.5px;
}

.sp-profit-detail :deep(.table-header) {
  background: var(--sp-panel-2);
}

.sp-profit-detail :deep(th) {
  height: 2.75rem;
  border-bottom-color: var(--sp-line);
  color: var(--sp-muted);
  font-size: 11px;
  letter-spacing: 0.05em;
}

.sp-profit-detail :deep(td) {
  height: 3.25rem;
  border-bottom-color: var(--sp-line);
}

/* 斑马纹：奇偶行淡色交替，密集数据逐行扫读更省力；悬浮色在其后覆盖。 */
.sp-profit-detail :deep(tbody tr:nth-child(even)) {
  background: color-mix(in srgb, var(--sp-panel-2) 55%, var(--sp-panel));
}

.sp-profit-detail :deep(tbody tr) {
  transition: background-color 140ms ease, box-shadow 140ms ease;
}

.sp-profit-detail :deep(tbody tr:hover) {
  background: color-mix(in srgb, var(--sp-cyan) 7%, var(--sp-panel));
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--sp-cyan) 72%, transparent);
}

.sp-profit-detail :deep(tbody tr:last-child td) {
  border-bottom: 0;
}

.sp-profit-detail-cell {
  font-size: 13px;
  font-variant-numeric: tabular-nums;
  color: var(--sp-text);
}

/* 数值胶囊：淡语义色底 + 圆角，数字从纯文本变成可扫读的标签；颜色字重交给下面按列/状态设置。 */
.sp-profit-detail-value {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 5px;
  font-weight: 600;
  line-height: 1.5;
  color: inherit;
  background: color-mix(in srgb, currentColor 9%, transparent);
}

/* 文本列（供应商）：不做胶囊，权重区分即可。 */
.sp-profit-detail-cell.cell-provider .sp-profit-detail-value {
  padding: 0;
  background: transparent;
}

/* 首列强调：供应商名称加重，副信息弱化，形成两行层级。 */
.sp-profit-detail-cell.cell-provider { font-weight: 600; }

.sp-profit-detail .sp-sub {
  font-size: 11px;
  color: var(--sp-muted);
  margin-top: 2px;
}

/* 数值列按语义上色，沿用供应商模块既有的青/琥珀/蓝/紫色板。tone 规则在后面覆盖。 */
.sp-profit-detail-cell.cell-local_cost { color: var(--sp-cyan); }
.sp-profit-detail-cell.cell-upstream_cost { color: var(--sp-amber); }

.sp-profit-detail-cell.is-danger { color: var(--sp-red); }
.sp-profit-detail-cell.is-warn { color: var(--sp-amber); }
.sp-profit-detail-cell.is-ok { color: var(--sp-green); }
.sp-profit-detail-cell.is-muted { color: var(--sp-muted); }
.sp-profit-detail-cell.is-danger .sp-profit-detail-value,
.sp-profit-detail-cell.is-warn .sp-profit-detail-value { font-weight: 700; }

.sp-profit-detail-note {
  margin: 0;
  padding: 9px 12px;
  border: 1px solid var(--sp-line);
  border-left: 3px solid var(--sp-muted);
  border-radius: 8px;
  background: var(--sp-panel-2);
  font-size: 11.5px;
  line-height: 1.55;
  color: var(--sp-muted);
}

.sp-profit-detail-empty {
  padding: 32px 12px;
  text-align: center;
  font-size: 13px;
  color: var(--sp-muted);
}
</style>
