<template>
  <BaseDialog :show="show" :title="title" width="extra-wide" @close="emit('close')">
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
            <div class="sp-summary-detail-cell" :class="row.cells[col.key].tone ? `is-${row.cells[col.key].tone}` : ''">
              {{ row.cells[col.key].text }}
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
.sp-summary-detail {
  --sp-panel: #ffffff;
  --sp-panel-2: #f8fafc;
  --sp-line: #e2e8f0;
  --sp-text: #0f172a;
  --sp-muted: #64748b;
  --sp-blue: #3b82f6;
  --sp-red: #dc2626;
  --sp-amber: #d97706;
  --sp-green: #16a34a;
  --sp-violet: #7c3aed;
  display: flex;
  flex-direction: column;
  gap: 12px;
  color: var(--sp-text);
}

.dark .sp-summary-detail {
  --sp-panel: #111827;
  --sp-panel-2: #1f2937;
  --sp-line: #374151;
  --sp-text: #f1f5f9;
  --sp-muted: #94a3b8;
}

.sp-summary-detail-subtitle {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--sp-muted);
}

.sp-summary-detail-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
  gap: 8px;
}

.sp-summary-detail-stat {
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 9px 11px;
  border: 1px solid var(--sp-line);
  border-radius: 8px;
  background: var(--sp-panel-2);
}

.sp-summary-detail-stat span {
  font-size: 11px;
  color: var(--sp-muted);
}

.sp-summary-detail-stat strong {
  font-size: 15px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  line-height: 1.3;
}

.sp-summary-detail-stat.is-danger strong { color: var(--sp-red); }
.sp-summary-detail-stat.is-warn strong { color: var(--sp-amber); }
.sp-summary-detail-stat.is-ok strong { color: var(--sp-green); }

.sp-summary-detail-cell {
  font-size: 13px;
  font-variant-numeric: tabular-nums;
  color: var(--sp-text);
}

.sp-summary-detail-cell.is-danger { color: var(--sp-red); font-weight: 600; }
.sp-summary-detail-cell.is-warn { color: var(--sp-amber); font-weight: 600; }
.sp-summary-detail-cell.is-ok { color: var(--sp-green); }
.sp-summary-detail-cell.is-muted { color: var(--sp-muted); }

.sp-summary-detail-note {
  margin: 0;
  padding: 8px 10px;
  border: 1px dashed var(--sp-line);
  border-radius: 8px;
  font-size: 11.5px;
  line-height: 1.55;
  color: var(--sp-muted);
}

.sp-summary-detail-empty {
  padding: 28px 12px;
  text-align: center;
  font-size: 13px;
  color: var(--sp-muted);
}
</style>
