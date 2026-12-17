<template>
  <BaseDialog :show="show" :title="title" width="full" @close="emit('close')">
    <div class="sp-summary-detail" data-test="supplier-summary-detail-dialog">
      <p v-if="subtitle" class="sp-summary-detail-subtitle">{{ subtitle }}</p>
      <div v-if="stats.length" class="sp-summary-detail-stats">
        <div v-for="stat in stats" :key="stat.label" class="sp-summary-detail-stat" :class="stat.tone ? `is-${stat.tone}` : ''">
          <span>{{ stat.label }}</span>
          <strong>{{ stat.value }}</strong>
        </div>
      </div>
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
              class="sp-summary-detail-cell"
              :class="[
                `cell-${col.key}`,
                row.cells[col.key].tone ? `is-${row.cells[col.key].tone}` : '',
              ]"
            >
              <span class="sp-summary-detail-value">{{ row.cells[col.key].text }}</span>
            </div>
            <div v-if="row.cells[col.key].sub" class="sp-sub">{{ row.cells[col.key].sub }}</div>
          </template>
          <span v-else class="sp-sub">—</span>
        </template>
        <template #empty>
          <div class="sp-summary-detail-empty">{{ emptyText || '当前没有明细数据' }}</div>
        </template>
      </DataTable>
      <p v-if="note" class="sp-summary-detail-note">{{ note }}</p>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import BaseDialog from '@/components/common/BaseDialog.vue'
import DataTable from '@/components/common/DataTable.vue'
import type { Column } from '@/components/common/types'

export interface SummaryDetailCell {
  text: string
  sub?: string
  tone?: 'danger' | 'warn' | 'ok' | 'muted'
}

export interface SummaryDetailRow {
  key: string
  cells: Record<string, SummaryDetailCell | undefined>
}

export interface SummaryDetailStat {
  label: string
  value: string
  tone?: 'danger' | 'warn' | 'ok'
}

withDefaults(defineProps<{
  show: boolean
  title: string
  subtitle?: string
  stats?: SummaryDetailStat[]
  columns: Column[]
  rows: SummaryDetailRow[]
  loading?: boolean
  emptyText?: string
  note?: string
}>(), {
  subtitle: '',
  stats: () => [],
  loading: false,
  emptyText: '',
  note: '',
})

const emit = defineEmits<{ (e: 'close'): void }>()
</script>

<style scoped>
/* BaseDialog 通过 Teleport 挂到 body，供应商页面根节点变量不可用；这里自行声明兜底变量。 */
/* 明细表列多，比标准 full 档再放宽一档，避免金额列挤在窄弹窗里换行；
   :has 精确命中本弹窗，不影响其他 BaseDialog。 */
:global(.modal-content:has(.sp-summary-detail)) {
  max-width: min(1600px, 94vw) !important;
}

.sp-summary-detail {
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

.dark .sp-summary-detail {
  --sp-panel: #111827;
  --sp-panel-2: #1f2937;
  --sp-line: #374151;
  --sp-text: #f1f5f9;
  --sp-muted: #94a3b8;
  --sp-cyan: rgb(var(--color-primary-400));
}

.sp-summary-detail-subtitle {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--sp-muted);
}

.sp-summary-detail-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 10px;
}

.sp-summary-detail-stat {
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

.sp-summary-detail-stat::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 3px;
  background: var(--stat-accent);
}

.sp-summary-detail-stat:nth-child(2) { --stat-accent: var(--sp-amber); }
.sp-summary-detail-stat:nth-child(3) { --stat-accent: var(--sp-blue); }
.sp-summary-detail-stat:nth-child(4) { --stat-accent: var(--sp-violet); }
.sp-summary-detail-stat.is-danger { --stat-accent: var(--sp-red); }
.sp-summary-detail-stat.is-warn { --stat-accent: var(--sp-amber); }
.sp-summary-detail-stat.is-ok { --stat-accent: var(--sp-green); }

.sp-summary-detail-stat span {
  font-size: 11.5px;
  color: var(--sp-muted);
}

.sp-summary-detail-stat strong {
  font-size: 20px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  line-height: 1.2;
  color: var(--stat-accent);
}

.sp-summary-detail :deep(.table-header) {
  background: var(--sp-panel-2);
}

.sp-summary-detail :deep(th) {
  height: 2.75rem;
  border-bottom-color: var(--sp-line);
  color: var(--sp-muted);
  font-size: 11px;
  letter-spacing: 0.05em;
}

.sp-summary-detail :deep(td) {
  height: 3.25rem;
  border-bottom-color: var(--sp-line);
}

/* 斑马纹：奇偶行淡色交替，密集数据逐行扫读更省力；悬浮色在其后覆盖。 */
.sp-summary-detail :deep(tbody tr:nth-child(even)) {
  background: color-mix(in srgb, var(--sp-panel-2) 55%, var(--sp-panel));
}

.sp-summary-detail :deep(tbody tr) {
  transition: background-color 140ms ease, box-shadow 140ms ease;
}

.sp-summary-detail :deep(tbody tr:hover) {
  background: color-mix(in srgb, var(--sp-cyan) 7%, var(--sp-panel));
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--sp-cyan) 72%, transparent);
}

.sp-summary-detail :deep(tbody tr:last-child td) {
  border-bottom: 0;
}

.sp-summary-detail-cell {
  font-size: 13px;
  font-variant-numeric: tabular-nums;
  color: var(--sp-text);
}

/* 数值胶囊：淡语义色底 + 圆角，数字从纯文本变成可扫读的标签；颜色字重交给下面按列/状态设置。 */
.sp-summary-detail-value {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 5px;
  font-weight: 600;
  line-height: 1.5;
  color: inherit;
  background: color-mix(in srgb, currentColor 9%, transparent);
}

/* 文本列（供应商/账号/原因/最近检查/健康模型）：不做胶囊，权重区分即可。 */
.sp-summary-detail-cell.cell-provider .sp-summary-detail-value,
.sp-summary-detail-cell.cell-account .sp-summary-detail-value,
.sp-summary-detail-cell.cell-reason .sp-summary-detail-value,
.sp-summary-detail-cell.cell-last_checked .sp-summary-detail-value {
  padding: 0;
  background: transparent;
}

/* 首列强调：供应商/账号名称加重，副信息弱化，形成两行层级。 */
.sp-summary-detail-cell.cell-provider,
.sp-summary-detail-cell.cell-account { font-weight: 600; }

.sp-summary-detail .sp-sub {
  font-size: 11px;
  color: var(--sp-muted);
  margin-top: 2px;
}

/* 数值列按语义上色，沿用供应商模块既有的青/琥珀/蓝/紫色板。tone 规则在后面覆盖。 */
.sp-summary-detail-cell.cell-balance,
.sp-summary-detail-cell.cell-local_cost,
.sp-summary-detail-cell.cell-cost,
.sp-summary-detail-cell.cell-expected_cost,
.sp-summary-detail-cell.cell-usage_cost,
.sp-summary-detail-cell.cell-estimated_days,
.sp-summary-detail-cell.cell-requests { color: var(--sp-cyan); }
.sp-summary-detail-cell.cell-upstream_cost { color: var(--sp-amber); }
.sp-summary-detail-cell.cell-effective_cost { color: var(--sp-blue); }
.sp-summary-detail-cell.cell-calculated_cost { color: var(--sp-violet); }
.sp-summary-detail-cell.cell-extra_cost { color: var(--sp-red); }
.sp-summary-detail-cell.cell-rate { color: var(--sp-muted); }
.sp-summary-detail-cell.cell-health { color: var(--sp-green); }

.sp-summary-detail-cell.is-danger { color: var(--sp-red); }
.sp-summary-detail-cell.is-warn { color: var(--sp-amber); }
.sp-summary-detail-cell.is-ok { color: var(--sp-green); }
.sp-summary-detail-cell.is-muted { color: var(--sp-muted); }
.sp-summary-detail-cell.is-danger .sp-summary-detail-value,
.sp-summary-detail-cell.is-warn .sp-summary-detail-value { font-weight: 700; }

.sp-summary-detail-note {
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

.sp-summary-detail-empty {
  padding: 32px 12px;
  text-align: center;
  font-size: 13px;
  color: var(--sp-muted);
}
</style>
