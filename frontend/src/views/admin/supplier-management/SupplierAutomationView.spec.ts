import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

// 健康守护账号 / 配置参与择优的分组两个弹窗都已抽成共享组件（上游账号页复用同两个），
// 配套的纯函数层与派生逻辑单独成模块。
// 下面的断言关心的是「这套 UI 结构与规则存在于自动化配置入口里」，不关心它落在哪个文件，
// 因此把这几份源码按固定顺序拼成一个整体来断言 —— 逐条改写断言对象只会让守卫更难维护。
const supplierAutomationViewSource = readFileSync(
  resolve(dirname(fileURLToPath(import.meta.url)), 'SupplierAutomationView.vue'),
  'utf-8'
)
const supplierHealthGuardDialogSource = readFileSync(
  resolve(dirname(fileURLToPath(import.meta.url)), '../../../components/admin/supplier-management/SupplierHealthGuardAccountsDialog.vue'),
  'utf-8'
)
const supplierGroupElectionDialogSource = readFileSync(
  resolve(dirname(fileURLToPath(import.meta.url)), '../../../components/admin/supplier-management/SupplierGroupElectionGroupsDialog.vue'),
  'utf-8'
)
const supplierAutomationConfigSource = readFileSync(
  resolve(dirname(fileURLToPath(import.meta.url)), 'supplierAutomationConfig.ts'),
  'utf-8'
)
const supplierGroupElectionComposableSource = readFileSync(
  resolve(dirname(fileURLToPath(import.meta.url)), 'useGroupElectionConfig.ts'),
  'utf-8'
)
// 两个配置弹窗的候选数据（可用账号 / 已关闭的供应商）也抽成了共享模块：
// 上游账号页原地打开同一个弹窗时走的是同一份分页与过滤口径。
const supplierAccountCandidatesSource = readFileSync(
  resolve(dirname(fileURLToPath(import.meta.url)), 'supplierAutomationAccountCandidates.ts'),
  'utf-8'
)
const supplierAutomationSource = [
  supplierAutomationViewSource,
  supplierHealthGuardDialogSource,
  supplierGroupElectionDialogSource,
  supplierAutomationConfigSource,
  supplierGroupElectionComposableSource,
  supplierAccountCandidatesSource,
].join('\n')
const supplierAutomationAPISource = readFileSync(
  resolve(dirname(fileURLToPath(import.meta.url)), '../../../api/admin/supplierAutomation.ts'),
  'utf-8'
)
const supplierAutomationCronSource = readFileSync(
  resolve(dirname(fileURLToPath(import.meta.url)), 'supplierAutomationCron.ts'),
  'utf-8'
)
const testRequire = createRequire(import.meta.url)
const compilerSfcPath = testRequire.resolve('@vue/compiler-sfc', {
  paths: [dirname(testRequire.resolve('@vitejs/plugin-vue'))],
})
const { compileStyle } = testRequire(compilerSfcPath) as {
  compileStyle: (options: {
    id: string
    source: string
    scoped: boolean
    filename: string
  }) => { code: string; errors: unknown[] }
}

describe('SupplierAutomationView task status toggle', () => {
  it('uses the shared Toggle component to update the enabled state of each task', () => {
    expect(supplierAutomationSource).toContain('<template #cell-enabled="{ row: task }">')
    expect(supplierAutomationSource).toContain(':model-value="task.enabled"')
    expect(supplierAutomationSource).toContain(
      '@update:model-value="toggleTaskStatus(task.task_code, $event)"'
    )
  })

  it('greys out rows of disabled tasks via a row marker', () => {
    // 停用任务整行灰化：模板打标记，样式靠 :has 命中整行（不改 DataTable 组件）。
    expect(supplierAutomationSource).toContain('<span v-if="!task.enabled" class="sp-task-row-disabled"')
    expect(supplierAutomationSource).toContain('tr:has(.sp-task-row-disabled)')
  })

  it('prevents duplicate requests and restores the previous state when an update fails', () => {
    expect(supplierAutomationSource).toContain('const updatingTaskIDs = ref<Set<string>>(new Set())')
    expect(supplierAutomationSource).toContain(
      'async function toggleTaskStatus(taskCode: string, enabled: boolean)'
    )
    expect(supplierAutomationSource).toContain(
      'if (!task || task.enabled === enabled || updatingTaskIDs.value.has(taskCode)) return'
    )
    expect(supplierAutomationSource).toContain('task.enabled = previousEnabled')
    expect(supplierAutomationSource).toContain(
      "appStore.showError(extractApiErrorMessage(err, '更新任务运行状态失败'))"
    )
  })
})

describe('SupplierAutomationView second-level intervals', () => {
  it('reuses the shared account rate guard log dialog without duplicate headings', () => {
    expect(supplierAutomationSource).toContain('<SupplierAccountRateGuardLogDialog')
    expect(supplierAutomationSource).not.toContain('Account Rate Guard Audit')
    expect(supplierAutomationSource).not.toContain('账号与分组解绑轨迹')
  })

  it('stores positive integer seconds as @every descriptors', () => {
    expect(supplierAutomationSource).toContain('if (!Number.isInteger(seconds) || seconds < 1) return null')
    expect(supplierAutomationSource).toContain('return `@every ${seconds}s`')
    expect(supplierAutomationSource).toContain("appStore.showError('执行间隔必须是正整数秒')")
    expect(supplierAutomationSource).toContain('执行间隔最小为 1 秒，可按正整数秒配置。')
  })

  it('reads @every seconds and keeps legacy five-field cron compatibility', () => {
    expect(supplierAutomationSource).toContain("import { cronToIntervalSeconds } from './supplierAutomationCron'")
    expect(supplierAutomationCronSource).toContain("cronExpression.match(/^@every\\s+(\\d+)s$/)")
    expect(supplierAutomationCronSource).toContain('if (everyMatch) return Number(everyMatch[1])')
    expect(supplierAutomationCronSource).toContain('if (parts.length !== 5) return null')
    expect(supplierAutomationSource).toContain('editIntervalSeconds.value = cronToIntervalSeconds(task.cron_expression) || 300')
  })
})

describe('SupplierAutomationView edit dialog', () => {
  it('recognizes the supplier recharge sync task and keeps it on the shared interval editor', () => {
    expect(supplierAutomationAPISource).toContain('recharge_sync?: SupplierProviderRechargeSyncAllResult')
    expect(supplierAutomationAPISource).toContain('export interface SupplierProviderRechargeSyncResult')
    expect(supplierAutomationSource).toContain("supplier_provider_recharge_sync: '供应商充值记录同步'")
    expect(supplierAutomationSource).toContain("editForm.task_code === 'supplier_provider_recharge_sync'")
    expect(supplierAutomationSource).toContain('editIntervalSeconds.value = cronToIntervalSeconds(task.cron_expression) || 300')
  })

  it('shows recharge sync provider results in the structured run detail', () => {
    expect(supplierAutomationSource).toContain('detailRun.result_detail?.recharge_sync && rechargeSyncResult')
    expect(supplierAutomationSource).toContain('rechargeSyncResult.items')
    expect(supplierAutomationSource).toContain('同步记录数')
    expect(supplierAutomationSource).toContain('供应商充值记录同步')
  })

  it('exposes supplier monitor matching details from monitor item to local account and group', () => {
    expect(supplierAutomationAPISource).toContain('supplier_monitor?: SupplierProviderMonitorSyncResult')
    expect(supplierAutomationAPISource).toContain('local_group_names?: string[]')
    expect(supplierAutomationSource).toContain('监控项 / 本地账号 / 本地分组')
    expect(supplierAutomationSource).toContain('未匹配本地账号')
    expect(supplierAutomationSource).toContain('未归属本地分组')
    expect(supplierAutomationSource).toContain('detailRun.result_detail?.supplier_monitor')
  })


  it('shows only the newest timeline point for each supplier monitor in the result list', () => {
    expect(supplierAutomationSource).toContain('const supplierMonitorDisplayItems = computed<SupplierProviderMonitorSyncItem[]>(() => {')
    expect(supplierAutomationSource).toContain('const latestByMonitor = new Map<string, SupplierProviderMonitorSyncItem>()')
    expect(supplierAutomationSource).toContain('supplierMonitorCheckedAt(item) > supplierMonitorCheckedAt(previous)')
    expect(supplierAutomationSource).toContain('v-for="item in supplierMonitorDisplayItems"')
  })
  it('shows the task name and code in each run history row', () => {
    expect(supplierAutomationSource).toContain('<template #cell-task_code="{ row: run }">')
    expect(supplierAutomationSource).toContain('{{ taskName(run.task_code) }}')
    expect(supplierAutomationSource).toContain('<div class="sp-sub">{{ run.task_code }}</div>')
    expect(supplierAutomationSource).toContain('const taskNameByCode = computed<Record<string, string>>')
    expect(supplierAutomationSource).toContain('function taskName(taskCode: string): string')
  })

  it('assigns every task code a stable generated name color in tasks and run history', () => {
    expect(supplierAutomationSource).toContain(
      'class="sp-entity sp-task-name" :style="taskColorStyle(task.task_code)"'
    )
    expect(supplierAutomationSource).toContain(
      'class="sp-entity sp-task-name" :style="taskColorStyle(run.task_code)"'
    )
    expect(supplierAutomationSource).toContain('function stableTaskColorHash(value: string): number')
    expect(supplierAutomationSource).toContain('function taskColorStyle(taskCode: string): Record<string, string>')
    expect(supplierAutomationSource).toContain("'--sp-task-hue'")
    expect(supplierAutomationSource).toContain("'--sp-task-saturation'")
    expect(supplierAutomationSource).toContain('.sp-task-name {')
    expect(supplierAutomationSource).toContain(':global(.dark .sp-automation-console .sp-task-name) {')
  })

  it('uses a switch control for the enabled state instead of a raw checkbox', () => {
    expect(supplierAutomationSource).toContain("import Toggle from '@/components/common/Toggle.vue'")
    expect(supplierAutomationSource).toContain('<Toggle v-model="editForm.enabled"')
    expect(supplierAutomationSource).not.toContain('class="sp-switch"')
    expect(supplierAutomationSource).not.toContain('v-model="editForm.enabled" type="checkbox"')
  })

  it('renders result messages as previews with a details dialog', () => {
    expect(supplierAutomationSource).toContain('compactMessage(task.last_message ||')
    expect(supplierAutomationSource).toContain('openResultDetail(')
    expect(supplierAutomationSource).toContain('detailVisible')
    expect(supplierAutomationSource).toContain('sp-message-preview')
    expect(supplierAutomationSource).toContain('结果详情')
  })

  it('opens structured run detail after executing a task and surfaces API error messages', () => {
    expect(supplierAutomationSource).toContain('const run = await runTask(taskCode)')
    expect(supplierAutomationSource).toContain("appStore.showSuccess('任务已保存')")
    expect(supplierAutomationSource).toContain('appStore.showSuccess(`任务执行完成：${statusText(run.status)}`)')
    expect(supplierAutomationSource).toContain("import { useAppStore } from '@/stores/app'")
    expect(supplierAutomationSource).not.toContain('class="sp-toast"')
    expect(supplierAutomationSource).toContain('openRunDetail(run)')
    expect(supplierAutomationSource).toContain("import { extractApiErrorMessage } from '@/utils/apiError'")
    expect(supplierAutomationSource).toContain("extractApiErrorMessage(err, '运行任务失败')")
    expect(supplierAutomationSource).toContain('await openTaskLatestResult(task)')
    expect(supplierAutomationSource).not.toContain('openResultDetail(`${taskCode} 执行结果')
  })

  it('opens structured run details from latest result and run history rows', () => {
    expect(supplierAutomationSource).toContain('async function openTaskLatestResult')
    expect(supplierAutomationSource).toContain('task_code: task.task_code')
    expect(supplierAutomationSource).toContain('page_size: 1')
    expect(supplierAutomationSource).toContain('@click.stop="openTaskLatestResult(task)"')
    expect(supplierAutomationSource).toContain('@click="openRunDetail(run)"')
    expect(supplierAutomationSource).toContain('const detailRun = ref<SupplierAutomationRun | null>(null)')
    expect(supplierAutomationSource).toContain('v-if="detailRun"')
    expect(supplierAutomationSource).toContain('sp-run-detail-summary')
    expect(supplierAutomationSource).toContain('sp-provider-card')
    expect(supplierAutomationSource).toContain('sp-stage-card')
    expect(supplierAutomationSource).toContain('providerStagesByCategory(selectedDetailProvider)')
    expect(supplierAutomationSource).toContain('响应摘要')
  })

  it('opens the latest run detail from both the latest-result status tag and the details column', () => {
    const latestResultCell = supplierAutomationSource.match(
      /<template #cell-last_status="\{ row: task \}">[\s\S]*?<\/template>/
    )?.[0] || ''
    const detailsCell = supplierAutomationSource.match(
      /<template #cell-details="\{ row: task \}">[\s\S]*?<\/template>/
    )?.[0] || ''

    expect(supplierAutomationSource).toContain("{ key: 'details',")
    expect(detailsCell).toContain('@click.stop="openTaskLatestResult(task)"')
    // 2026-09-24 需求变更：最近结果列的状态标签也作为详情入口，两个入口共用同一动作
    // 与同一可用条件（无历史结果时禁用），任一处失去入口都算回归。
    expect(latestResultCell).toContain('@click.stop="openTaskLatestResult(task)"')
    expect(latestResultCell).toContain('sp-status-action')
    expect(latestResultCell).toContain(':disabled="!(task.last_message || latestRunByTask[task.task_code])"')
  })

  it('uses an indexed provider detail layout and defaults to the first failed provider', () => {
    expect(supplierAutomationSource).toContain('sp-provider-detail-layout')
    expect(supplierAutomationSource).toContain('sp-provider-index')
    expect(supplierAutomationSource).toContain('selectedDetailProvider')
    expect(supplierAutomationSource).toContain('selectDetailProvider(provider.provider_id)')
    expect(supplierAutomationSource).toContain('selectInitialDetailProvider(run)')
    expect(supplierAutomationSource).toContain("providers.find(provider => provider.status === 'failed')")
    expect(supplierAutomationSource).toContain('v-if="selectedDetailProvider"')
    expect(supplierAutomationSource).not.toContain('v-for="provider in detailRun.result_detail.providers" :key="provider.provider_id" class="sp-provider-card"')
  })

  it('uses light result detail cards instead of dark log panels', () => {
    expect(supplierAutomationSource).toContain('sp-response-summary')
    expect(supplierAutomationSource).not.toContain('background: rgba(15, 23, 42, 0.86)')
    expect(supplierAutomationSource).not.toContain('background: rgba(2, 6, 23, 0.34)')
    expect(supplierAutomationSource).not.toContain('linear-gradient(145deg, rgba(15, 23, 42, 0.82)')
  })

  it('adds status-aware visual hierarchy to the structured result dialog', () => {
    expect(supplierAutomationSource).toContain(":class=\"['sp-run-detail', statusTone(detailRun.status)]\"")
    expect(supplierAutomationSource).toContain(":class=\"['sp-provider-card', 'sp-provider-detail-card', statusTone(selectedDetailProvider.status)]\"")
    expect(supplierAutomationSource).toContain('.sp-run-detail.bad')
    expect(supplierAutomationSource).toContain('.sp-provider-detail-card.bad')
    expect(supplierAutomationSource).toContain('.sp-run-detail .sp-status.bad')
    expect(supplierAutomationSource).toContain('.sp-tag {')
    expect(supplierAutomationSource).toContain('<span class="sp-tag neutral">处理 {{ selectedDetailProvider.counts.checked_count }}</span>')
    expect(supplierAutomationSource).toContain('<span v-if="stage.http_status" class="sp-tag http">HTTP {{ stage.http_status }}</span>')
  })

  it('keeps the result modal palette while flattening the outer detail surface', () => {
    expect(supplierAutomationSource).toContain(':global(.modal-content:has(.sp-run-detail)) {')
    expect(supplierAutomationSource).toContain('--sp-panel: #ffffff;')
    expect(supplierAutomationSource).toContain('--sp-result-blue-soft: #eaf2ff;')
    expect(supplierAutomationSource).toContain(':global(.modal-content:has(.sp-run-detail) .modal-body) {')
    expect(supplierAutomationSource).toContain('.sp-run-detail {')
    expect(supplierAutomationSource).toContain('padding: 4px 2px 12px;')
    expect(supplierAutomationSource).not.toContain('.sp-run-detail::before {')
    expect(supplierAutomationSource).not.toContain('box-shadow: 0 18px 42px rgba(15, 23, 42, 0.08);')
  })

  it('uses restrained color accents across summary, provider, and stage content', () => {
    expect(supplierAutomationSource).toContain('sp-summary-task')
    expect(supplierAutomationSource).toContain('sp-summary-trigger')
    expect(supplierAutomationSource).toContain('sp-summary-status')
    expect(supplierAutomationSource).toContain('sp-summary-counts')
    expect(supplierAutomationSource).toContain('sp-summary-start')
    expect(supplierAutomationSource).toContain('sp-summary-end')
    expect(supplierAutomationSource).toContain('.sp-provider-detail-card.good')
    expect(supplierAutomationSource).toContain('.sp-provider-detail-card.warn')
    expect(supplierAutomationSource).toContain('.sp-provider-detail-card.bad')
    expect(supplierAutomationSource).toContain('.sp-stage-category.identity')
    expect(supplierAutomationSource).toContain('.sp-stage-category.metrics')
    expect(supplierAutomationSource).toContain('.sp-stage-category.other')
    expect(supplierAutomationSource).toContain('.sp-provider-index-item.bad:not(.active)')
    expect(supplierAutomationSource).toContain('.sp-stage-card.bad')
    expect(supplierAutomationSource).toContain('class="sp-tag success">新增')
    expect(supplierAutomationSource).toContain('class="sp-tag primary">更新')
    expect(supplierAutomationSource).toContain('class="sp-tag warning">跳过')
    expect(supplierAutomationSource).toContain('class="sp-tag http">HTTP')
    expect(supplierAutomationSource).toContain('.sp-tag.success')
    expect(supplierAutomationSource).toContain('.sp-tag.warning')
  })

  it('uses separators and flat rows instead of nested cards in the result detail', () => {
    expect(supplierAutomationSource).toContain('class="sp-summary-item sp-summary-task"')
    expect(supplierAutomationSource).toContain('.sp-summary-item {')
    expect(supplierAutomationSource).toContain('border-right: 1px solid var(--sp-line);')
    expect(supplierAutomationSource).toContain('.sp-stage-card + .sp-stage-card {')
    expect(supplierAutomationSource).toContain('.sp-response-summary {')
    expect(supplierAutomationSource).not.toContain('sp-summary-card')
  })

  it('shows raw response summaries in a wider dialog with a split stage layout', () => {
    expect(supplierAutomationSource).toContain('sp-stage-body')
    expect(supplierAutomationSource).toContain('sp-stage-main')
    expect(supplierAutomationSource).toContain('sp-response-panel')
    expect(supplierAutomationSource).toContain('<pre class="sp-response-summary">{{ stage.response_summary }}</pre>')
    expect(supplierAutomationSource).not.toContain('parseResponseSummaryItems')
    expect(supplierAutomationSource).not.toContain('sp-response-summary-list')
    expect(supplierAutomationSource).not.toContain('sp-response-summary-item')
    expect(supplierAutomationSource).toContain('width="extra-wide"')
    expect(supplierAutomationSource).toContain("import BaseDialog from '@/components/common/BaseDialog.vue'")
    expect(supplierAutomationSource).toContain('<BaseDialog :show="detailVisible"')
  })

  it('separates execution outcome from result detail while preserving every detail branch', () => {
    const detailDialogSource = supplierAutomationSource.match(
      /<BaseDialog :show="detailVisible"[\s\S]*?<\/BaseDialog>/
    )?.[0] || ''

    expect(detailDialogSource).toContain('<section class="sp-detail-outcome">')
    expect(detailDialogSource).toContain('<section class="sp-detail-content">')
    expect(detailDialogSource.match(/class="sp-detail-section-head"/g)).toHaveLength(2)
    // 2026-09-24：两个分区的英文眉题（Execution Outcome / Result Detail）已删除 ——
    // 弹窗内容区不得重复显示英文眉题（AGENTS.md），且每处实打实占 12px 高度。
    // 守卫改成直接断言两个中文分区标题，用例语义（执行结论与结果明细彼此分开）不变。
    expect(detailDialogSource).toContain('<h3>执行结论</h3>')
    expect(detailDialogSource).toContain('<h3>结果明细</h3>')
    expect(detailDialogSource).toContain(
      '<span class="sp-status" :class="statusTone(detailRun.status)">{{ statusText(detailRun.status) }}</span>'
    )

    const outcomeIndex = detailDialogSource.indexOf('<section class="sp-detail-outcome">')
    const summaryIndex = detailDialogSource.indexOf('<section class="sp-run-detail-summary">')
    const messageIndex = detailDialogSource.indexOf(
      '<div v-if="detailRun.message" class="sp-run-message">{{ detailRun.message }}</div>'
    )
    const contentIndex = detailDialogSource.indexOf('<section class="sp-detail-content">')
    const rateGuardIndex = detailDialogSource.indexOf(
      '<section v-if="detailRun.result_detail?.rate_guard && rateGuardResult" class="sp-rate-guard-detail">'
    )
    const providersIndex = detailDialogSource.indexOf(
      '<section v-else-if="detailRun.result_detail?.providers?.length" class="sp-provider-detail-layout">'
    )
    const cleanupIndex = detailDialogSource.indexOf(
      '<section v-else-if="detailRun.result_detail?.cleanup" class="sp-cleanup-grid">'
    )
    const textFallbackIndex = detailDialogSource.indexOf(
      '<pre v-else class="sp-message-detail">{{ detailMessage }}</pre>'
    )

    expect(outcomeIndex).toBeGreaterThanOrEqual(0)
    expect(summaryIndex).toBeGreaterThan(outcomeIndex)
    expect(messageIndex).toBeGreaterThan(summaryIndex)
    expect(contentIndex).toBeGreaterThan(messageIndex)
    expect(rateGuardIndex).toBeGreaterThan(contentIndex)
    expect(providersIndex).toBeGreaterThan(rateGuardIndex)
    expect(cleanupIndex).toBeGreaterThan(providersIndex)
    expect(textFallbackIndex).toBeGreaterThan(cleanupIndex)
    expect(detailDialogSource).toContain(
      '</div>\n        <pre v-else class="sp-message-detail">{{ detailMessage }}</pre>'
    )
  })

  it('uses restrained outcome emphasis, bounded response scrolling, and edge-only failure states', () => {
    expect(supplierAutomationSource).toMatch(
      /\.sp-detail-outcome,\r?\n\.sp-detail-content \{\r?\n\s+display: grid;\r?\n\s+gap: 14px;\r?\n\}/
    )
    expect(supplierAutomationSource).toContain('.sp-detail-section-head {')
    expect(supplierAutomationSource).toContain('.sp-detail-section-head h3 {')
    expect(supplierAutomationSource).toContain('text-transform: uppercase;')
    expect(supplierAutomationSource).toContain('border-left: 3px solid var(--sp-result-accent);')

    expect(supplierAutomationSource).toMatch(
      /\.sp-detail-content \{\r?\n\s+border-top: 1px solid var\(--sp-line\);\r?\n\s+margin-top: [^;]+;\r?\n\s+padding-top: [^;]+;\r?\n\}/
    )

    const responseSummaryStyles = supplierAutomationSource.match(
      /\.sp-response-summary \{[\s\S]*?\n\}/
    )?.[0] || ''
    expect(responseSummaryStyles).toContain('max-height: 240px;')
    expect(responseSummaryStyles).toContain('overflow: auto;')

    const failedStageCardStyles = supplierAutomationSource.match(
      /\.sp-stage-card\.bad \{[\s\S]*?\n\}/
    )?.[0] || ''
    expect(failedStageCardStyles).toContain('border-left: 3px solid var(--sp-red);')
    expect(failedStageCardStyles).not.toContain('background: var(--sp-result-red-soft);')
    expect(failedStageCardStyles).not.toContain('padding: 6px 10px;')
  })
  it('adds clear spacing between flat result detail sections', () => {
    expect(supplierAutomationSource).toContain('padding: 18px 0')
    expect(supplierAutomationSource).toContain('padding: 16px 0')
    expect(supplierAutomationSource).toContain('gap: 16px')
    expect(supplierAutomationSource).toContain('margin-top: 16px')
  })

  it('paginates automation run history', () => {
    expect(supplierAutomationSource).toContain("import Pagination from '@/components/common/Pagination.vue'")
    expect(supplierAutomationSource).toContain('<Pagination')
    expect(supplierAutomationSource).toContain('const runPage = ref(1)')
    expect(supplierAutomationSource).toContain('const runPageSize = ref(10)')
    expect(supplierAutomationSource).toContain('page: runPage.value')
    expect(supplierAutomationSource).toContain('page_size: runPageSize.value')
    expect(supplierAutomationSource).toContain('@update:page="changeRunPage"')
    expect(supplierAutomationSource).not.toContain('sp-run-pager')
  })

  it('filters automation run history with server-side task and status params', () => {
    expect(supplierAutomationSource).toContain('const runTaskFilter = ref(\'\')')
    expect(supplierAutomationSource).toContain('const runStatusFilter = ref(\'\')')
    expect(supplierAutomationSource).toContain('data-test="run-task-filter"')
    expect(supplierAutomationSource).toContain('data-test="run-status-filter"')
    expect(supplierAutomationSource).toContain('task_code: runTaskFilter.value || undefined')
    expect(supplierAutomationSource).toContain('status: runStatusFilter.value || undefined')
    expect(supplierAutomationSource).toContain('resetRunFilters')
  })

  it('uses common framework controls for form fields and reserves native input for account checkboxes', () => {
    const nativeInputs = supplierAutomationSource.match(/<input\b[\s\S]*?\/>/g) || []

    expect(supplierAutomationSource).toContain("import Select, { type SelectOption } from '@/components/common/Select.vue'")
    expect(supplierAutomationSource).toContain("import Input from '@/components/common/Input.vue'")
    expect(supplierAutomationSource).toContain('<Select')
    expect(supplierAutomationSource).toContain('<Input')
    expect(supplierAutomationSource).not.toContain('<select')
    // 原生 input 只允许用于多选列表：健康守护账号、账号倍率守护分组。
    expect(nativeInputs).toHaveLength(2)
    expect(nativeInputs[0]).toContain('type="checkbox"')
    expect(nativeInputs[0]).toContain('@change="toggleHealthGuardAccount(mapping.localAccountID)"')
    expect(nativeInputs[1]).toContain('type="checkbox"')
    expect(nativeInputs[1]).toContain('@change="toggleRateGuardGroup(group.id)"')
  })

  it('shows rate guard settings only for the rate guard task', () => {
    expect(supplierAutomationSource).toContain("editForm.task_code === 'supplier_rate_guard'")
    expect(supplierAutomationSource).not.toContain('rate_guard_safety_multiplier')
    expect(supplierAutomationSource).toContain('editForm.config.rate_guard_max_snapshot_age_seconds')
    expect(supplierAutomationSource).toContain('label="快照最大有效期（秒）"')
  })

  it('validates rate guard settings before saving the task', () => {
    expect(supplierAutomationSource).not.toContain('rate_guard_safety_multiplier')
    expect(supplierAutomationSource).toContain('editForm.config.rate_guard_max_snapshot_age_seconds < 60')
    expect(supplierAutomationSource).toContain("appStore.showError('快照最大有效期不能少于 60 秒')")
  })

  it('declares supplier account health guard configuration and result types', () => {
    const configFields = [
      'account_health_guard_max_accounts_per_run',
      'account_health_guard_concurrency',
      'account_health_guard_timeout_per_account_seconds',
      'account_health_guard_failure_threshold',
      'account_health_guard_slow_threshold',
      'account_health_guard_recovery_threshold',
      'account_health_guard_healthy_latency_ms',
      'account_health_guard_account_ids',
      'account_health_guard_account_models',
      'account_health_guard_platform_models',
      'account_health_guard_platform_latency_ms',
      'account_health_guard_account_intervals',
      'account_health_guard_account_scheduling_change',
      'account_health_guard_scheduling_change_enabled',
      'account_health_guard_auto_recover_error',
      'account_health_guard_account_failure_thresholds',
      'account_health_guard_account_slow_thresholds',
      'account_health_guard_account_recovery_thresholds',
      'account_health_guard_cursor_account_id',
    ]

    for (const field of configFields) {
      expect(supplierAutomationAPISource).toContain(field)
    }
    expect(supplierAutomationAPISource).toContain('export interface SupplierAccountHealthGuardResult')
    expect(supplierAutomationAPISource).toContain('export interface SupplierAccountHealthGuardItem')
    expect(supplierAutomationAPISource).toContain('export interface SupplierAccountHealthGuardSource')
    expect(supplierAutomationAPISource).toContain('export interface SupplierAccountHealthGuardSkipReason')
    expect(supplierAutomationAPISource).toContain('account_health_guard?: SupplierAccountHealthGuardResult')
    expect(supplierAutomationAPISource).toContain('selected_count: number')
    expect(supplierAutomationAPISource).toContain('unavailable_count: number')
    expect(supplierAutomationAPISource).toContain('pending_count: number')
    expect(supplierAutomationAPISource).toContain("status: 'healthy' | 'slow' | 'failed' | 'skipped' | 'unavailable' | string")
    expect(supplierAutomationAPISource).toContain("taskCode === 'supplier_account_health_guard'")
    expect(supplierAutomationAPISource).toContain('35 * 60 * 1000')
    expect(supplierAutomationAPISource).toContain('timeout ? { timeout } : undefined')
  })

  it('uses the ordinary immediate run action for account health guard', () => {
    expect(supplierAutomationSource).toContain("task.task_code === 'supplier_account_rate_guard'")
    expect(supplierAutomationSource).toContain('v-else class="sp-button small primary sp-task-primary"')
    expect(supplierAutomationSource).toContain('@click.stop="runNow(task.task_code)"')
    expect(supplierAutomationSource).not.toContain("runPreview('supplier_account_health_guard')")
    expect(supplierAutomationSource).not.toContain("openAccountRateGuardExecute('supplier_account_health_guard')")
  })

  it('renders and validates the account health guard policy form', () => {
    expect(supplierAutomationSource).toContain("editForm.task_code === 'supplier_account_health_guard'")
    expect(supplierAutomationSource).toContain('健康守护策略')
    expect(supplierAutomationSource).toContain('单次检查账号数')
    expect(supplierAutomationSource).toContain('并发数')
    expect(supplierAutomationSource).toContain('单账号超时（秒）')
    expect(supplierAutomationSource).toContain('连续失败暂停阈值')
    expect(supplierAutomationSource).toContain('连续慢响应暂停阈值')
    expect(supplierAutomationSource).toContain('连续健康恢复阈值')
    expect(supplierAutomationSource).toContain('默认健康延迟（毫秒）')
    expect(supplierAutomationSource).toContain('validateAccountHealthGuardConfig')
  })

  it('supports per-account check interval override in the health guard account dialog', () => {
    expect(supplierAutomationSource).toContain('account_health_guard_account_intervals: {}')
    expect(supplierAutomationSource).toContain('healthGuardAccountIntervalValue')
    expect(supplierAutomationSource).toContain('setHealthGuardAccountInterval')
    expect(supplierAutomationSource).toContain('normalizeAccountHealthGuardAccountIntervals')
    expect(supplierAutomationSource).toContain('检查间隔（秒）')
    expect(supplierAutomationSource).toContain('已设检查间隔')
    expect(supplierAutomationSource).toContain('interval >= 60')
    expect(supplierAutomationSource).toContain('的检查间隔不能小于 60 秒')
    expect(supplierAutomationSource).toContain('留空表示按任务全局执行间隔')
  })

  it('supports batch interval configuration for selected health guard accounts', () => {
    expect(supplierAutomationSource).toContain('healthGuardBatchIntervalInput')
    expect(supplierAutomationSource).toContain('healthGuardBatchIntervalValid')
    expect(supplierAutomationSource).toContain('healthGuardBatchTargetRows')
    expect(supplierAutomationSource).toContain('healthGuardBatchTargetCount')
    expect(supplierAutomationSource).toContain('selectAllFilteredHealthGuardAccounts')
    expect(supplierAutomationSource).toContain('deselectFilteredHealthGuardAccounts')
    expect(supplierAutomationSource).toContain('applyHealthGuardBatchInterval')
    expect(supplierAutomationSource).toContain('clearHealthGuardSelectedIntervals')
    expect(supplierAutomationSource).toContain('全选筛选结果')
    expect(supplierAutomationSource).toContain('取消全选')
    expect(supplierAutomationSource).toContain('应用到已选')
    expect(supplierAutomationSource).toContain('清除已选间隔')
    // 批量作用域必须收窄到「筛选结果 ∩ 已勾选 ∩ 可用」，否则给 B 组设间隔会覆盖 A 组。
    const batchTargetSource = supplierAutomationSource.match(
      /const healthGuardBatchTargetRows = computed\([\s\S]*?\n\)/
    )?.[0] || ''
    expect(batchTargetSource).toContain('healthGuardWorkspaceAccounts.value.filter')
    expect(batchTargetSource).toContain('mapping.available')
    expect(batchTargetSource).toContain('healthGuardCheckedAccountIDs.value.includes(mapping.localAccountID)')
  })

  it('separates the multi-select checkbox from the participate-in-guard switch', () => {
    // 勾选是纯界面状态（不写进 config），只决定批量作用范围；「参与守护」才是业务配置。
    // 合并成一个控件会让「想批量设阈值」被迫先把账号纳入守护。
    expect(supplierAutomationSource).toContain('const healthGuardCheckedAccountIDs = ref<number[]>([])')
    expect(supplierAutomationSource).toContain('function healthGuardAccountIsChecked(accountID: number): boolean {')
    expect(supplierAutomationSource).toContain('function toggleHealthGuardAccountCheck(accountID: number) {')
    // 每次打开弹窗都清空勾选，否则上一次的勾选会静默参与下一次批量设置。
    expect(supplierAutomationSource).toContain('healthGuardCheckedAccountIDs.value = []')
    // 全选/取消全选只切勾选，不得再直接改 account_health_guard_account_ids ——
    // 否则点一下「全选」就把几十个账号默默纳入守护（纳入守护是有副作用的业务配置）。
    const selectAllSource = supplierAutomationSource.match(
      /function selectAllFilteredHealthGuardAccounts\(\)[\s\S]*?\n\}/
    )?.[0] || ''
    expect(selectAllSource).toContain('healthGuardCheckedAccountIDs.value = normalizePositiveAccountIDs(')
    expect(selectAllSource).not.toContain('account_health_guard_account_ids')
    const deselectSource = supplierAutomationSource.match(
      /function deselectFilteredHealthGuardAccounts\(\)[\s\S]*?\n\}/
    )?.[0] || ''
    expect(deselectSource).toContain('healthGuardCheckedAccountIDs.value = healthGuardCheckedAccountIDs.value.filter(')
    expect(deselectSource).not.toContain('removeHealthGuardAccount')
  })

  it('supports per-account failure, slow and recovery threshold override in the health guard account dialog', () => {
    expect(supplierAutomationSource).toContain('account_health_guard_account_failure_thresholds: {}')
    expect(supplierAutomationSource).toContain('account_health_guard_account_slow_thresholds: {}')
    expect(supplierAutomationSource).toContain('account_health_guard_account_recovery_thresholds: {}')
    expect(supplierAutomationSource).toContain('healthGuardAccountThresholdValue')
    expect(supplierAutomationSource).toContain('setHealthGuardAccountThreshold')
    expect(supplierAutomationSource).toContain('normalizeAccountHealthGuardAccountThresholds')
    expect(supplierAutomationSource).toContain('deleteHealthGuardAccountThreshold')
    expect(supplierAutomationSource).toContain('失败阈值（全局')
    expect(supplierAutomationSource).toContain('慢响应阈值（全局')
    expect(supplierAutomationSource).toContain('恢复阈值（全局')
    expect(supplierAutomationSource).toContain('的${label}必须是正整数')
    // 留空即继承全局：非法输入必须落回删除分支，否则「空」会被写成 0 反而覆盖掉全局阈值。
    expect(supplierAutomationSource).toContain('delete thresholds[String(accountID)]')
  })

  it('allows each selected health guard account to opt out of scheduling changes', () => {
    expect(supplierAutomationAPISource).toContain('account_health_guard_account_scheduling_change: Record<string, boolean>')
    expect(supplierAutomationSource).toContain('account_health_guard_account_scheduling_change: {}')
    expect(supplierAutomationSource).toContain('healthGuardAccountSchedulingChangeValue')
    expect(supplierAutomationSource).toContain('setHealthGuardAccountSchedulingChange')
    // 账号级开关展示的是「最终生效值」：有显式覆盖用覆盖值，否则跟随全局开关（缺省视为开启）。
    expect(supplierAutomationSource).toContain('typeof override === \'boolean\' ? override : healthGuardGlobalSchedulingChange.value')
    // 改回与全局一致即删除覆盖、重新变回「跟随全局」，否则账号永远跟不上全局开关的后续变更。
    expect(supplierAutomationSource).toContain('if (value === healthGuardGlobalSchedulingChange.value)')
    expect(supplierAutomationSource).toContain('delete schedulingChange[String(accountID)]')
    expect(supplierAutomationSource).toContain('delete schedulingChange[String(id)]')
    expect(supplierAutomationSource).toContain('修改调度')
    expect(supplierAutomationSource).toContain('关闭后仅检测账号健康，不会自动暂停或恢复调度')
  })

  it('exposes a global scheduling change switch that per-account overrides can follow', () => {
    expect(supplierAutomationSource).toContain('account_health_guard_scheduling_change_enabled: true')
    expect(supplierAutomationSource).toContain('config.account_health_guard_scheduling_change_enabled !== false')
    expect(supplierAutomationSource).toContain('v-model="editForm.config.account_health_guard_scheduling_change_enabled"')
    expect(supplierAutomationSource).toContain('修改调度（全局）')
  })

  it('exposes an automatic error status recovery switch defaulting to enabled', () => {
    expect(supplierAutomationSource).toContain('account_health_guard_auto_recover_error: true')
    expect(supplierAutomationSource).toContain('config.account_health_guard_auto_recover_error = config.account_health_guard_auto_recover_error !== false')
    expect(supplierAutomationSource).toContain('v-model="editForm.config.account_health_guard_auto_recover_error"')
    expect(supplierAutomationSource).toContain('异常状态自动恢复')
    expect(supplierAutomationSource).toContain('healthGuard.recovered_error_count')
  })

  it('batches scheduling, model and threshold settings for the accounts under guard', () => {
    expect(supplierAutomationSource).toContain('healthGuardBatchSettingsVisible')
    expect(supplierAutomationSource).toContain('openHealthGuardBatchSettings')
    expect(supplierAutomationSource).toContain('applyHealthGuardBatchSettings')
    expect(supplierAutomationSource).toContain('批量设置账号')
    expect(supplierAutomationSource).toContain('healthGuardBatchSchedulingChangeOptions')
    expect(supplierAutomationSource).toContain('healthGuardBatchModelOptions')
    expect(supplierAutomationSource).toContain('healthGuardBatchThresholdValue')
    // 批量作用域必须与批量间隔共用同一个 healthGuardBatchTargetRows，
    // 否则「按钮说改了 N 个、实际改了 M 个」这类口径不一致会静默发生。
    expect(supplierAutomationSource).toContain('const targets = healthGuardBatchTargetRows.value')
    // 「跟随全局」必须能清掉账号级覆盖，否则全局开关改过之后账号再也回不到跟随状态。
    expect(supplierAutomationSource).toContain("if (schedulingChoice === 'global') {")
    expect(supplierAutomationSource).toContain('delete schedulingChange[accountID]')
    // 留空即不修改：没填的项一律不落库，避免一次「应用」把没打算改的配置清掉。
    expect(supplierAutomationSource).toContain('if (threshold === null) continue')
    // 「全选/取消全选」改成只管勾选后，批量纳入/移出守护的入口平移到了这里。
    expect(supplierAutomationSource).toContain('healthGuardBatchGuardOptions')
    expect(supplierAutomationSource).toContain("if (guardChoice === 'off') {")
    // 移出守护会清空账号级配置，必须先收敛作用对象，否则「提示说设了、实际没设」。
    expect(supplierAutomationSource).toContain('let effectiveTargets = targets')
    expect(supplierAutomationSource).toContain('if (effectiveTargets.length) {')
  })

  it('configures checked accounts with platform filters and searchable model overrides', () => {
    expect(supplierAutomationSource).toContain('listSupplierAccounts,')
    expect(supplierAutomationSource).toContain("from '@/api/admin/supplierProviderData'")
    expect(supplierAutomationSource).toContain("match_status: 'matched'")
    expect(supplierAutomationSource).toContain('page_size: 200')
    expect(supplierAutomationSource).toContain('while (items.length < result.total && result.items.length > 0)')
    expect(supplierAutomationSource).toContain('account_health_guard_account_ids')
    expect(supplierAutomationSource).not.toContain('account_health_guard_ignored_account_ids')
    expect(supplierAutomationSource).toContain('openHealthGuardAccounts')
    expect(supplierAutomationSource).toContain('healthGuardAccountsVisible')
    expect(supplierAutomationSource).toContain('healthGuardAccountPlatformFilter')
    expect(supplierAutomationSource).toContain('healthGuardAccountProviderFilter')
    expect(supplierAutomationSource).toContain('healthGuardProviderFilterOptions')
    expect(supplierAutomationSource).toContain('healthGuardAccountSearch')
    expect(supplierAutomationSource).toContain('供应商过滤')
    expect(supplierAutomationSource).toContain('平台默认测试模型')
    expect(supplierAutomationSource).toContain('需要检查的账号')
    expect(supplierAutomationSource).toContain('当前不可用')
    expect(supplierAutomationSource).toContain('adminAPI.modelSquareConfig.get')
    expect(supplierAutomationSource).toContain('searchable')
    expect(supplierAutomationSource).toContain('normalizePositiveAccountIDs')
    expect(supplierAutomationSource).toContain('type="checkbox"')
    // 账号行现在有两个各司其职的控件：行首勾选框只管「多选（= 批量作用范围）」，
    // 开关列管「是否参与守护」（业务配置）。刻意不合并 —— 合并后想批量设阈值就得先把账号纳入守护。
    expect(supplierAutomationSource).toContain('class="sp-health-guard-account-check"')
    expect(supplierAutomationSource).toContain(':checked="healthGuardAccountIsChecked(mapping.localAccountID)"')
    expect(supplierAutomationSource).toContain('@change="toggleHealthGuardAccountCheck(mapping.localAccountID)"')
    expect(supplierAutomationSource).toContain('class="sp-health-guard-account-guard-toggle"')
    expect(supplierAutomationSource).toContain(':model-value="healthGuardAccountIsSelected(mapping.localAccountID)"')
    expect(supplierAutomationSource).toContain('@update:model-value="toggleHealthGuardAccount(mapping.localAccountID)"')
  })

  it('allows manually entering health guard test models as a fallback', () => {
    expect(supplierAutomationSource).toContain(':creatable-prefix="healthGuardModelCreatablePrefix"')
    expect(supplierAutomationSource).toContain("const healthGuardModelCreatablePrefix = '使用模型'")
    expect(supplierAutomationSource).toContain('healthGuardModelSelectOptions')
    expect(supplierAutomationSource).toContain('adminAPI.modelSquareConfig.get()')
  })

  it('uses the supplier effective business platform for health guard account grouping', () => {
    expect(supplierAutomationSource).toContain(
      'function effectiveHealthGuardPlatform(account: SupplierProviderAccount): string {'
    )
    expect(supplierAutomationSource).toContain(
      'account.effective_platform || account.local_account_platform || account.platform'
    )
    expect(supplierAutomationSource).toContain("import { adminAPI } from '@/api/admin'")
    expect(supplierAutomationSource).toContain('const config = await adminAPI.modelSquareConfig.get()')
    expect(supplierAutomationSource).toContain('current.platform = effectiveHealthGuardPlatform(account)')
    expect(supplierAutomationSource).toContain('platform: effectiveHealthGuardPlatform(account)')
  })

  it('filters health guard accounts by their post-override platform', () => {
    expect(supplierAutomationSource).toContain(
      'function healthGuardLocalGroupPlatforms(account: SupplierProviderAccount): string[] {'
    )
    expect(supplierAutomationSource).toContain(
      'account.binding_groups.map(group => normalizeHealthGuardPlatform(group.platform))'
    )
    expect(supplierAutomationSource).toContain('localGroupPlatforms: string[]')
    // 平台筛选从单选改多选后，比较仍然是针对 mapping.platform（覆盖后的平台），
    // 只是挪进共用的 matchesPlatformFilter，语义不变。
    expect(supplierAutomationSource).toContain(
      'matchesPlatformFilter(mapping.platform, platformFilter)'
    )
    expect(supplierAutomationSource).toContain('const platform = mapping.platform')
  })

  it('renders health guard accounts as a unified selectable workspace', () => {
    expect(supplierAutomationSource).toContain('healthGuardSelectedOnly')
    expect(supplierAutomationSource).toContain('healthGuardWorkspaceAccounts')
    expect(supplierAutomationSource).toContain('healthGuardSelectionSummary')
    expect(supplierAutomationSource).toContain('仅看已选')
    expect(supplierAutomationSource).toContain('使用平台默认')
    expect(supplierAutomationSource).toContain('>账号覆盖</span>')
    expect(supplierAutomationSource).toContain('.sp-health-guard-account-row.selected')
    expect(supplierAutomationSource).toContain('.sp-health-guard-account-row.missing-model')
    expect(supplierAutomationSource).toContain('color: var(--sp-green)')
    expect(supplierAutomationSource).not.toContain('--sp-good')
    expect(supplierAutomationSource).not.toContain('sp-health-guard-account-columns')
  })

  it('keeps the selected-account filter from overlapping its result and colors account platforms', () => {
    expect(supplierAutomationSource).toContain("import { platformAccentColor, platformBadgeClass, platformTextClass } from '@/utils/platformColors'")
    expect(supplierAutomationSource).toContain("import { ensureCustomPlatformLabels, resolvePlatformDisplayLabel as platformLabel } from '@/utils/customPlatformLabels'")
    expect(supplierAutomationSource).toContain(":class=\"['sp-health-guard-account-platform', platformBadgeClass(mapping.platform)]\"")
    expect(supplierAutomationSource).toContain('.sp-health-guard-account-toolbar')
    expect(supplierAutomationSource).toContain('flex-wrap: wrap')
    expect(supplierAutomationSource).toContain('flex: 1 1 640px')
    expect(supplierAutomationSource).toContain('.sp-health-guard-account-source')
  })

  it('在健康守护账号名称后显示对应倍率并沿用账号名称颜色', () => {
    expect(supplierAutomationSource).toContain(
      '<strong :class="platformTextClass(mapping.platform)">{{ mapping.localAccountName }}{{ healthGuardAccountMultiplierText(mapping) }}</strong>'
    )
    expect(supplierAutomationSource).toContain(
      'function healthGuardAccountMultiplierText(mapping: HealthGuardAccountMapping): string {'
    )
    expect(supplierAutomationSource).toContain('source.rate_multiplier')
    expect(supplierAutomationSource).toContain("return `（倍率：${rates.join(' / ')}）`")
    expect(supplierAutomationSource).not.toContain('sp-health-guard-account-rate')
  })

  it('在健康守护账号列表显示去重后的绑定分组数量和悬浮信息', () => {
    expect(supplierAutomationSource).toContain('healthGuardAccountGroupCount(mapping)')
    expect(supplierAutomationSource).toContain(':title="healthGuardAccountGroupsTitle(mapping)"')
    expect(supplierAutomationSource).toContain('function healthGuardAccountGroupCount(mapping: HealthGuardAccountMapping): number {')
    expect(supplierAutomationSource).toContain('function healthGuardAccountGroupsTitle(mapping: HealthGuardAccountMapping): string {')
    expect(supplierAutomationSource).toContain('source.binding_groups')
    expect(supplierAutomationSource).toContain('new Map<number, SupplierProviderAccount[\'binding_groups\'][number]>()')
    expect(supplierAutomationSource).toContain('绑定分组')
    // 未展开编辑器的行是「勾选框 + 账号信息 + 开关列 + 绑定分组」四列（开关排在账号之后）；
    // 账号信息是唯一可伸缩的列，两个固定列用 auto 才不会随窗口变宽把账号名挤成省略号。
    expect(supplierAutomationSource).toContain('grid-template-columns: auto minmax(0, 1fr) auto minmax(140px, 0.35fr)')
  })

  it('applies the automation dialog palette to the teleported health guard workspace', () => {
    expect(supplierAutomationSource).toContain(':global(.modal-content:has(.sp-health-guard-account-dialog))')
    expect(supplierAutomationSource).toContain(':global(.dark .modal-content:has(.sp-health-guard-account-dialog))')
    expect(supplierAutomationSource).toContain(':global(.modal-content:has(.sp-health-guard-account-dialog) .modal-body)')
    expect(supplierAutomationSource).toContain(':global(.modal-content:has(.sp-health-guard-account-dialog) .modal-footer)')
  })

  // 任务编辑弹窗与账号配置弹窗是同一层级的配置入口（后者由前者内的按钮打开），
  // 两者必须共用同一条尺寸规则。历史上只写了一处选择器，导致另一处悄悄退回 BaseDialog 默认宽度。
  it('sizes the task edit dialog and the health guard account dialog with one shared rule', () => {
    const widthRule = supplierAutomationSource.slice(
      supplierAutomationSource.indexOf('@media (min-width: 768px)'),
    )
    expect(widthRule).toContain(
      ':global(.modal-content:has(.sp-health-guard-account-dialog)),\n  :global(.modal-content:has(.sp-edit-dialog)) {',
    )
    expect(widthRule).toContain('width: calc(100vw - 2rem);')
    expect(widthRule).toContain('max-width: calc(100vw - 2rem);')

    const heightRule = supplierAutomationSource.slice(
      supplierAutomationSource.indexOf('高度同样顶到 overlay 留白之内'),
    )
    expect(heightRule).toContain(
      ':global(.modal-content:has(.sp-health-guard-account-dialog)),\n:global(.modal-content:has(.sp-edit-dialog)) {',
    )
    expect(heightRule).toContain('height: calc(100dvh - 1rem);')
  })

  // 「配置检查账号」是健康守护策略区唯一的操作入口，卡片里也只有它一个可点目标。
  // 它继承的是 .small（32px / 12px），在那一片最容易漏看，因此在专属类上单点放大。
  // 这条断言防止以后有人「统一小按钮」把它一起改回去。
  it('renders the health guard account config button larger than the shared small preset', () => {
    const buttonRule = supplierAutomationSource.slice(
      supplierAutomationSource.indexOf('.sp-health-guard-account-card .sp-button.sp-health-guard-config-button {'),
    )
    expect(buttonRule).toMatch(/min-height:\s*2\.5rem;/)
    expect(buttonRule).toMatch(/font-size:\s*0\.8125rem;/)
    // 模板侧同步放大图标，否则 40px 的按钮里挂一个 16px 图标会显得头轻脚重。
    expect(supplierAutomationSource).toContain('<Icon name="cog" size="md" />')
  })

  it('keeps the mobile health guard account regions internally scrollable', () => {
    const mobileBreakpoint = supplierAutomationSource.indexOf('@media (max-width: 760px)')
    expect(mobileBreakpoint).toBeGreaterThan(-1)
    const mobileStyles = supplierAutomationSource.slice(mobileBreakpoint)
    expect(mobileStyles).toContain('.sp-health-guard-account-dialog')
    expect(mobileStyles).toContain('.sp-health-guard-platform-models')
    expect(mobileStyles).toMatch(/\.sp-health-guard-platform-models\s*\{[^}]*max-height:\s*min\(24vh,\s*180px\);[^}]*overflow:\s*auto;/s)
    expect(mobileStyles).toContain('.sp-health-guard-account-workspace')
    expect(mobileStyles).toContain('.sp-health-guard-account-list')
    expect(mobileStyles).toMatch(/\.sp-health-guard-account-list\s*\{[^}]*flex:\s*1 1 40vh;[^}]*overflow:\s*auto;/s)
  })

  it('compacts the mobile health guard account filters and summary', () => {
    expect(supplierAutomationSource).toContain('sp-health-guard-account-filters')
    const mobileBreakpoint = supplierAutomationSource.indexOf('@media (max-width: 760px)')
    const mobileStyles = supplierAutomationSource.slice(mobileBreakpoint)
    expect(mobileStyles).toMatch(/\.sp-health-guard-account-filters\s*\{[^}]*grid-template-columns:\s*1fr;/s)
    // 平台下拉改成独占一行的标签组后，这个 grid 里只剩一个下拉，
    // 「平台/供应商 2 列」的配对前提不再成立 ⇒ 移动端改单列堆叠。
    // ⚠️ 被移除的是第 1 个子节点，若沿用 :nth-child(n + 3) 跨列，落点会整体前移一位，
    // 变成「只有仅看已选通栏、搜索框掉进半列」，所以那条规则必须一并删掉。
    expect(mobileStyles).not.toContain('.sp-health-guard-account-filters > :nth-child(n + 3)')
    expect(mobileStyles).toMatch(/\.sp-health-guard-selection-summary\s*\{[^}]*grid-template-columns:\s*repeat\(2,\s*minmax\(0,\s*1fr\)\);/s)
  })

  it('validates checked accounts and effective models before saving or running', () => {
    expect(supplierAutomationSource).toContain('请至少选择一个需要检查的账号')
    expect(supplierAutomationSource).toContain('以下账号尚未配置测试模型：')
    expect(supplierAutomationSource).toContain('supplierAccountHealthGuardModelForMapping')
    expect(supplierAutomationSource).toContain("if (taskCode === 'supplier_account_health_guard')")
    expect(supplierAutomationSource).toContain('await ensureHealthGuardAccountCandidatesLoaded()')
  })
  it('provides dedicated preview, execute confirmation, and unbind log actions for account rate guard', () => {
    expect(supplierAutomationSource).toContain("task.task_code === 'supplier_account_rate_guard'")
    expect(supplierAutomationSource).toContain('检测预览')
    expect(supplierAutomationSource).toContain('立即执行')
    expect(supplierAutomationSource).toContain('解除绑定日志')
    expect(supplierAutomationSource).toContain("await runTask(taskCode, 'preview')")
    expect(supplierAutomationSource).toContain("await runTask(pendingExecuteTask.value.task_code, 'execute')")
    expect(supplierAutomationSource).toContain('accountRateGuardExecuteVisible')
    expect(supplierAutomationSource).toContain('执行前会重新同步账号倍率，并解除所有不合格的账号与分组绑定')
  })

  // 2026-09-24：健康守护结果明细拆成独立组件（数据重、需要搜索/聚合/折叠），
  // 明细渲染的断言随组件迁到 SupplierAccountHealthGuardResult.spec.ts，
  // 这里只守卫「页面把它交给组件渲染」这条接线不再被改回内联分支。
  it('renders the account health guard result through its own component', () => {
    expect(supplierAutomationSource).toContain('import { SupplierAccountHealthGuardResult')
    expect(supplierAutomationSource).toContain('<SupplierAccountHealthGuardResult')
    expect(supplierAutomationSource).toContain(
      'v-else-if="detailRun.result_detail?.account_health_guard && accountHealthGuardResult"'
    )
    expect(supplierAutomationSource).toContain(':result="accountHealthGuardResult"')
    expect(supplierAutomationSource).toContain(':key="detailRun.id"')
    expect(supplierAutomationSource).toContain('const accountHealthGuardResult = computed')
  })

  it('opens the shared account rate guard log dialog', () => {
    expect(supplierAutomationSource).toContain('SupplierAccountRateGuardLogDialog')
    expect(supplierAutomationSource).toContain('accountRateGuardLogsVisible')
    expect(supplierAutomationSource).toContain('@close="closeAccountRateGuardLogs"')
    expect(supplierAutomationSource).toContain('@pending-count-change="updateAccountRateGuardPendingCount"')
    expect(supplierAutomationSource).not.toContain('accountRateGuardLogColumns')
    expect(supplierAutomationSource).not.toContain('openAccountRateGuardLogError')
  })

  it('shows the current pending account rate guard log count on the action button', () => {
    expect(supplierAutomationSource).toContain('listAccountRateGuardUnbindLogs')
    expect(supplierAutomationSource).toContain('const accountRateGuardPendingCount = ref(0)')
    expect(supplierAutomationSource).toContain('await loadAccountRateGuardPendingCount()')
    expect(supplierAutomationSource).toContain("status: 'pending'")
    expect(supplierAutomationSource).toContain('accountRateGuardPendingCount.value = result.pending_count')
    expect(supplierAutomationSource).toContain('v-if="accountRateGuardPendingCount > 0"')
    expect(supplierAutomationSource).toContain('class="sp-unbind-log-count"')
    expect(supplierAutomationSource).toContain(
      'async function updateAccountRateGuardPendingCount() {\n  await loadAccountRateGuardPendingCount()\n}'
    )
  })

  it('renders rate guard summary counters and item details', () => {
    expect(supplierAutomationSource).toContain('detailRun.result_detail?.rate_guard')
    expect(supplierAutomationSource).toContain('rateGuardResult.checked')
    expect(supplierAutomationSource).toContain('rateGuardResult.raised')
    expect(supplierAutomationSource).toContain('rateGuardResult.unchanged')
    expect(supplierAutomationSource).toContain('rateGuardResult.duplicate')
    expect(supplierAutomationSource).toContain('rateGuardResult.stale')
    expect(supplierAutomationSource).toContain('rateGuardResult.invalid')
    expect(supplierAutomationSource).toContain('rateGuardResult.failed')
    expect(supplierAutomationSource).toContain('rateGuardResult.items')
    expect(supplierAutomationSource).toContain('item.old_rate')
    expect(supplierAutomationSource).toContain('item.target_rate')
    expect(supplierAutomationSource).toContain('rateGuardActionText(item.action)')
    expect(supplierAutomationSource).toContain('rateGuardReasonText(item.reason)')
  })

  it('surfaces rate guard warnings before the complete inspection list', () => {
    expect(supplierAutomationSource).toContain(
      "const rateGuardAlertActions = new Set(['invalid', 'stale', 'failed'])"
    )
    expect(supplierAutomationSource).toContain(
      'rateGuardResult.value?.items.filter(item => rateGuardAlertActions.has(item.action)) || []'
    )
    expect(supplierAutomationSource).toContain('<h4>告警记录</h4>')
    expect(supplierAutomationSource).toContain('v-for="item in rateGuardAlertItems"')
    expect(supplierAutomationSource).toContain('rateGuardReasonText(item.reason)')
    expect(supplierAutomationSource).toContain("'未关联本地分组'")

    const alertsIndex = supplierAutomationSource.indexOf('<section v-if="rateGuardAlertItems.length" class="sp-rate-guard-alerts">')
    const changesIndex = supplierAutomationSource.indexOf('<section class="sp-rate-guard-changes">')
    expect(alertsIndex).toBeGreaterThanOrEqual(0)
    expect(changesIndex).toBeGreaterThan(alertsIndex)
  })

  it('shows rate guard raised and warning counts in run history', () => {
    expect(supplierAutomationSource).toContain('rateGuardWarningCount(run)')
    expect(supplierAutomationSource).toContain('调高 {{ run.result_detail.rate_guard.raised }}')
    expect(supplierAutomationSource).toContain('告警 {{ rateGuardWarningCount(run) }}')
  })

  it('preserves meaningful rate precision in result details', () => {
    expect(supplierAutomationSource).toContain("rate.toFixed(4).replace(/\\.?0+$/, '')")
    expect(supplierAutomationSource).not.toContain('rate.toFixed(2)')
  })

  it('shows actual rate changes before the complete rate guard inspection results', () => {
    expect(supplierAutomationSource).toContain(
      "rateGuardResult.value?.items.filter(item => item.action === 'raised') || []"
    )
    expect(supplierAutomationSource).toContain('<h4>倍率变更记录</h4>')
    expect(supplierAutomationSource).toContain('v-for="item in rateGuardRaisedItems"')
    expect(supplierAutomationSource).toContain('本次未调整本地分组倍率。')
    expect(supplierAutomationSource).toContain('<h4>全部检查结果</h4>')

    const changesIndex = supplierAutomationSource.indexOf('<section class="sp-rate-guard-changes">')
    const allItemsIndex = supplierAutomationSource.indexOf('<section class="sp-rate-guard-inspections">')
    expect(changesIndex).toBeGreaterThanOrEqual(0)
    expect(allItemsIndex).toBeGreaterThan(changesIndex)
  })

  it('uses common framework table and dialog components instead of local table and modal markup', () => {
    expect(supplierAutomationSource).toContain("import DataTable from '@/components/common/DataTable.vue'")
    expect(supplierAutomationSource).toContain("import BaseDialog from '@/components/common/BaseDialog.vue'")
    expect(supplierAutomationSource).toContain('<DataTable')
    expect(supplierAutomationSource).toContain('<BaseDialog')
    expect(supplierAutomationSource).not.toContain('<table')
    expect(supplierAutomationSource).not.toContain('SupplierModal')
  })

  it('resets run history pagination when filters change', () => {
    expect(supplierAutomationSource).toContain('@change="applyRunFilters"')
    expect(supplierAutomationSource).toContain('async function applyRunFilters()')
    expect(supplierAutomationSource).toContain('runPage.value = 1')
    expect(supplierAutomationSource).toContain('await refreshRuns()')
  })

  it('shows run time in automation run history rows', () => {
    expect(supplierAutomationSource).toContain("{ key: 'started_at', label: '运行时间'")
    expect(supplierAutomationSource).toContain('{{ formatTime(run.started_at) }}')
    expect(supplierAutomationSource).toContain(':columns="runColumns"')
  })

  it('displays automation trigger and status values in Chinese', () => {
    expect(supplierAutomationSource).toContain('triggerText(run.trigger_source)')
    expect(supplierAutomationSource).toContain("if (trigger === 'scheduled') return '定时执行'")
    expect(supplierAutomationSource).toContain("if (trigger === 'manual') return '手动执行'")
    expect(supplierAutomationSource).toContain('statusText(run.status)')
    expect(supplierAutomationSource).toContain("if (status === 'skipped') return '已跳过'")
  })
})

describe('SupplierAutomationView operations console composition', () => {
  it('uses a vertical overview, task control, and run history hierarchy', () => {
    expect(supplierAutomationSource).toContain('class="sp-automation-console"')
    expect(supplierAutomationSource).toContain('class="sp-overview-strip"')
    expect(supplierAutomationSource).toContain('class="sp-console-stack"')
    expect(supplierAutomationSource).toContain('class="sp-console-panel sp-task-panel"')
    expect(supplierAutomationSource).toContain('class="sp-console-panel sp-history-panel"')
    expect(supplierAutomationSource).not.toContain('class="sp-grid-2"')

    expect(supplierAutomationSource).toMatch(
      /<div\b[^>]*class\s*=\s*["'][^"']*\bsp-console-stack\b[^"']*["'][^>]*>[\s\S]*?<section\b[^>]*class\s*=\s*["'][^"']*\bsp-task-panel\b[^"']*["'][^>]*>[\s\S]*?<\/section>[\s\S]*?<section\b[^>]*class\s*=\s*["'][^"']*\bsp-history-panel\b[^"']*["'][^>]*>[\s\S]*?<\/section>\s*<\/div>/
    )

    const classTokens = [...supplierAutomationSource.matchAll(/\sclass\s*=\s*["']([^"']*)["']/g)]
      .flatMap(([, classNames]) => classNames.trim().split(/\s+/))
    expect(classTokens).not.toContain('sp-grid-2')
  })

  it('shows operational metrics and refresh context without row-selection metrics', () => {
    expect(supplierAutomationSource).toContain("label: '任务总数'")
    expect(supplierAutomationSource).toContain("label: '已启用'")
    expect(supplierAutomationSource).toContain("label: '最近异常'")
    expect(supplierAutomationSource).toContain("label: '正在运行'")
    expect(supplierAutomationSource).toContain('lastRefreshLabel')
    expect(supplierAutomationSource).not.toContain("label: '当前选中'")
  })

  it('removes task row-selection state and interactions', () => {
    expect(supplierAutomationSource).not.toContain('const selectedCode')
    expect(supplierAutomationSource).not.toContain('const selectedTask')
    expect(supplierAutomationSource).not.toContain('clickable-rows')
    expect(supplierAutomationSource).not.toContain('@row-click')
  })

  it('records the refresh time only after run history is loaded', () => {
    const loadDataIndex = supplierAutomationSource.indexOf('async function loadData()')
    const loadRunsIndex = supplierAutomationSource.indexOf('await loadRuns()', loadDataIndex)
    const refreshedAtIndex = supplierAutomationSource.indexOf(
      'lastRefreshedAt.value = new Date().toISOString()',
      loadDataIndex
    )

    expect(loadDataIndex).toBeGreaterThanOrEqual(0)
    expect(loadRunsIndex).toBeGreaterThan(loadDataIndex)
    expect(refreshedAtIndex).toBeGreaterThan(loadRunsIndex)
  })

  it('keeps new console children visually nested in the source', () => {
    expect(supplierAutomationSource).toMatch(
      /^ {8}<section\b[^>]*class="[^"]*\bsp-task-panel\b[^"]*">\n {10}<header/m
    )
    expect(supplierAutomationSource).toMatch(
      /^ {8}<section\b[^>]*class="[^"]*\bsp-history-panel\b[^"]*">\n {10}<header/m
    )
    expect(supplierAutomationSource.match(/^ {6}<BaseDialog\b/gm)).toHaveLength(5)
    expect(supplierAutomationSource).toMatch(/^ {6}<SupplierAccountRateGuardLogDialog\b/m)
    expect(supplierAutomationSource).not.toContain('<Transition name="sp-fade">')
    expect(supplierAutomationSource).not.toContain('class="sp-toast"')
  })

  it('keeps shared table and dialog components unchanged', () => {
    expect(supplierAutomationSource).toContain('<DataTable')
    expect(supplierAutomationSource).toContain('<BaseDialog')
    expect(supplierAutomationSource).not.toContain('<table')
  })
})
describe('SupplierAutomationView task and history panels', () => {
  it('presents task signals and a primary run action', () => {
    expect(supplierAutomationSource).toContain('class="sp-panel-signals"')
    expect(supplierAutomationSource).toContain('已启用 {{ enabledTaskCount }} / {{ tasks.length }}')
    expect(supplierAutomationSource).toContain('class="sp-button small primary sp-task-primary"')
    expect(supplierAutomationSource).toContain("{ key: 'actions', label: '操作'")
  })

  it('uses a full-width history toolbar with a visible result count', () => {
    expect(supplierAutomationSource).toContain('class="sp-history-toolbar"')
    expect(supplierAutomationSource).toContain('class="sp-history-count"')
    expect(supplierAutomationSource).toContain('{{ runTotal }} 条记录')
    expect(supplierAutomationSource).toContain('data-test="run-task-filter"')
    expect(supplierAutomationSource).toContain('data-test="run-status-filter"')
  })

  it('removes secondary task columns that belong in the edit dialog', () => {
    expect(supplierAutomationSource).not.toContain("{ key: 'timeout_seconds', label: '超时' }")
    expect(supplierAutomationSource).not.toContain("{ key: 'next_run_at', label: '下次运行'")
  })
})
describe('SupplierAutomationView Task 5 visual system', () => {
  const styleSource = (supplierAutomationSource.match(/<style scoped>([\s\S]*?)<\/style>/)?.[1] || '').replace(/\r\n/g, '\n')
  const tabletBreakpoint = styleSource.indexOf('@media (max-width: 1024px)')
  const mobileBreakpoint = styleSource.indexOf('@media (max-width: 760px)')
  const tableCardBreakpoint = styleSource.indexOf('@media (max-width: 767px)')
  const darkOverrideIndex = styleSource.indexOf(':global(.dark', Math.max(tableCardBreakpoint, 0))
  const tabletStyles = tabletBreakpoint >= 0 && mobileBreakpoint > tabletBreakpoint
    ? styleSource.slice(tabletBreakpoint, mobileBreakpoint)
    : ''
  const mobileStyles = mobileBreakpoint >= 0
    ? styleSource.slice(mobileBreakpoint, tableCardBreakpoint > mobileBreakpoint ? tableCardBreakpoint : undefined)
    : ''
  const tableCardStyles = tableCardBreakpoint >= 0
    ? styleSource.slice(tableCardBreakpoint, darkOverrideIndex > tableCardBreakpoint ? darkOverrideIndex : undefined)
    : ''
  const compiledStyle = compileStyle({
    id: 'data-v-supplier-automation-task-5',
    source: styleSource,
    scoped: true,
    filename: 'SupplierAutomationView.vue',
  })

  it('defines the compact operations console hierarchy with page-private selectors', () => {
    const selectors = [
      '.sp-automation-console {',
      '.sp-console-head {',
      '.sp-overview-strip {',
      '.sp-overview-item {',
      '.sp-console-stack {',
      '.sp-console-panel {',
      '.sp-panel-head {',
      '.sp-panel-kicker {',
      '.sp-panel-title h2 {',
      '.sp-panel-title p {',
      '.sp-panel-signals,\n.sp-history-count {',
      '.sp-panel-signals span {',
      '.sp-panel-signals .bad {',
      '.sp-history-toolbar {',
      '.sp-task-primary {',
    ]

    for (const selector of selectors) {
      expect(styleSource).toContain(selector)
    }

    expect(styleSource).toMatch(/\.sp-automation-console\s*\{[^}]*display:\s*grid;[^}]*gap:\s*18px;[^}]*min-width:\s*0;/s)
    // 概览条间距在 127067492「style(supplier): 自动化任务编辑弹窗卡片化并整体压缩布局」里由 12px 压到 8px。
    expect(styleSource).toMatch(/\.sp-overview-strip\s*\{[^}]*grid-template-columns:\s*repeat\(4,\s*minmax\(0,\s*1fr\)\);[^}]*gap:\s*8px;[^}]*background:\s*transparent;/s)
    expect(styleSource).toMatch(/\.sp-overview-item\s*\{[^}]*position:\s*relative;[^}]*overflow:\s*hidden;[^}]*border:\s*1px solid color-mix\(in srgb, var\(--sp-metric-accent\) 18%, var\(--sp-soft\)\);[^}]*border-radius:\s*14px;/s)
    expect(styleSource).toMatch(/\.sp-console-panel\s*\{[^}]*border:\s*1px solid var\(--sp-soft\);[^}]*border-radius:\s*14px;[^}]*background:\s*var\(--sp-panel\);/s)
    expect(styleSource).toMatch(/\.sp-task-primary\s*\{[^}]*min-width:\s*76px;/s)
  })

  it('uses restrained semantic accents on independent overview cards', () => {
    for (const token of ['sp-metric-grid', 'sp-metric-card', 'sp-grid-2', 'sp-section-index']) {
      expect(supplierAutomationSource).not.toContain(token)
    }

    expect(supplierAutomationSource).toContain('class="sp-metric-head"')
    expect(supplierAutomationSource).toContain('class="sp-metric-signal" aria-hidden="true"')
    expect(styleSource).toMatch(/\.sp-overview-item::before\s*\{[^}]*background:\s*var\(--sp-metric-accent\);/s)
    expect(styleSource).toMatch(/\.sp-metric-signal\s*\{[^}]*background:\s*var\(--sp-metric-accent\);/s)
    expect(styleSource).toMatch(/\.sp-overview-item:hover\s*\{[^}]*transform:\s*translateY\(-2px\);/s)
    expect(styleSource).toMatch(/\.sp-overview-item\.sp-neutral\s*\{[^}]*--sp-metric-accent:\s*var\(--sp-muted\);/s)
    expect(styleSource).toMatch(/\.sp-overview-item\.sp-green\s*\{[^}]*--sp-metric-accent:\s*var\(--sp-green\);/s)
    expect(styleSource).toMatch(/\.sp-overview-item\.sp-red\s*\{[^}]*--sp-metric-accent:\s*var\(--sp-red\);/s)
    expect(styleSource).toMatch(/\.sp-overview-item\.sp-blue\s*\{[^}]*--sp-metric-accent:\s*var\(--sp-blue\);/s)
    expect(styleSource).toContain(':global(.dark .sp-automation-console .sp-overview-item) {')
    expect(styleSource).toMatch(/@media \(prefers-reduced-motion: reduce\)\s*\{[^}]*\.sp-overview-item\s*\{[^}]*transition:\s*none;/s)
    expect(styleSource).not.toMatch(/\.sp-overview-item\.sp-(?:red|green|blue|amber|orange|violet)\s*\{[^}]*background:/s)
    expect(supplierAutomationSource).not.toMatch(/<table\b/i)
  })

  it('keeps history filters compact inside the toolbar without changing shared components', () => {
    expect(styleSource).toMatch(/\.sp-history-panel \.sp-panel-body\s*\{[^}]*padding:\s*0;/s)
    expect(styleSource).toMatch(/\.sp-history-toolbar \.sp-run-filters\s*\{[^}]*margin-bottom:\s*0;/s)
    expect(supplierAutomationSource).toContain('<DataTable')
    expect(supplierAutomationSource).toContain('<Pagination')
    expect(supplierAutomationSource).toContain('<BaseDialog')
  })

  it('adapts overview and detail summaries at the 1024px breakpoint', () => {
    expect(tabletBreakpoint).toBeGreaterThanOrEqual(0)
    expect(tabletStyles).toContain('grid-template-columns: repeat(2, minmax(0, 1fr));')
    expect(tabletStyles).not.toContain('.sp-overview-item:nth-child(odd) {')
    expect(tabletStyles).not.toContain('.sp-overview-item:nth-child(n + 3) {')
    expect(tabletStyles).toContain('.sp-retention-grid,\n  .sp-run-detail-summary {')

    const summaryResetIndex = tabletStyles.indexOf('.sp-summary-item,\n  .sp-summary-item:nth-child(3n + 1) {')
    const oddSummaryIndex = tabletStyles.indexOf('.sp-summary-item:nth-child(odd) {')
    expect(summaryResetIndex).toBeGreaterThanOrEqual(0)
    expect(oddSummaryIndex).toBeGreaterThan(summaryResetIndex)
    expect(tabletStyles).toMatch(
      /\.sp-summary-item,\n {2}\.sp-summary-item:nth-child\(3n \+ 1\)\s*\{[^}]*border-left:\s*1px solid var\(--sp-line\);[^}]*padding-left:\s*18px;/s
    )
    expect(tabletStyles).toMatch(
      /\.sp-summary-item:nth-child\(odd\)\s*\{[^}]*border-left:\s*0;[^}]*padding-left:\s*0;/s
    )
  })

  it('uses one 760px breakpoint for single-column 390px layouts', () => {
    expect(styleSource.match(/@media \(max-width: 760px\)/g)).toHaveLength(1)
    expect(mobileStyles).toContain('.sp-console-head,\n  .sp-panel-head,\n  .sp-detail-section-head {')
    expect(mobileStyles).toContain('align-items: stretch;')
    expect(mobileStyles).toContain('flex-direction: column;')
    expect(mobileStyles).toContain('.sp-head-actions,\n  .sp-run-filters {')
    expect(mobileStyles).toContain('width: 100%;')
    expect(mobileStyles).toContain('.sp-edit-dialog,\n  .sp-edit-summary,\n  .sp-form-grid,\n  .sp-health-guard-policy-grid,\n  .sp-retention-grid,\n  .sp-group-election-policy-grid,\n  .sp-run-detail-summary,\n  .sp-provider-detail-layout,\n  .sp-cleanup-grid,\n  .sp-rate-guard-summary,\n  .sp-stage-body {')
    expect(mobileStyles).toMatch(/\.sp-overview-strip\s*\{[^}]*grid-template-columns:\s*repeat\(2,\s*minmax\(0,\s*1fr\)\);/s)
    expect(mobileStyles).toMatch(/\.sp-overview-item\s*\{[^}]*min-height:\s*0;/s)
    expect(mobileStyles).toContain('grid-template-columns: 1fr;')
    expect(mobileStyles).not.toContain('.sp-overview-item:first-child {')
    expect(mobileStyles).toMatch(/\.sp-head-actions \.sp-button\s*\{[^}]*min-width:\s*96px;/s)
    expect(mobileStyles).not.toContain('.sp-task-actions')
  })

  it('wraps both DataTable regions without adding desktop table padding', () => {
    const tableRegions = supplierAutomationSource.match(
      /class="sp-table-region sp-(?:task|history)-table-region"/g
    ) || []
    const taskPanelSource = supplierAutomationSource.match(
      /<section class="sp-console-panel sp-task-panel">[\s\S]*?<\/section>/
    )?.[0] || ''
    const historyPanelSource = supplierAutomationSource.match(
      /<section class="sp-console-panel sp-history-panel">[\s\S]*?<\/section>/
    )?.[0] || ''
    const baseTableRegionRule = styleSource.match(/\.sp-table-region\s*\{([^}]*)\}/)?.[1] || ''

    expect(tableRegions).toHaveLength(2)
    expect(taskPanelSource).toMatch(
      /<div class="sp-table-region sp-task-table-region">\s*<DataTable[\s\S]*?<\/DataTable>\s*<\/div>/
    )
    expect(historyPanelSource.indexOf('class="sp-history-toolbar"')).toBeLessThan(
      historyPanelSource.indexOf('class="sp-table-region sp-history-table-region"')
    )
    expect(historyPanelSource).toMatch(
      /<div class="sp-table-region sp-history-table-region">\s*<DataTable[\s\S]*?<\/DataTable>\s*<Pagination[\s\S]*?<\/div>/
    )
    expect(baseTableRegionRule).toContain('min-width: 0;')
    expect(baseTableRegionRule).not.toContain('padding:')
  })

  it('aligns table card spacing and task actions with the DataTable 767px breakpoint', () => {
    expect(styleSource.match(/@media \(max-width: 767px\)/g)).toHaveLength(1)
    expect(tableCardStyles).toMatch(/\.sp-table-region\s*\{[^}]*padding:\s*12px;/s)
    expect(tableCardStyles).toMatch(/\.sp-task-actions\s*\{[^}]*width:\s*100%;/s)
    expect(tableCardStyles).toMatch(
      /\.sp-task-actions \.sp-button\s*\{[^}]*flex:\s*1 1 0;[^}]*min-height:\s*40px;/s
    )
  })

  it('compiles the complete dark modal descendant selector for edit-section numbers', () => {
    expect(compiledStyle.errors).toEqual([])
    expect(styleSource).toContain(
      ':global(.dark .modal-content:has(.sp-edit-dialog) .sp-form-section-head > span) {'
    )
    expect(compiledStyle.code).toContain(
      '.dark .modal-content:has(.sp-edit-dialog) .sp-form-section-head > span'
    )
    expect(compiledStyle.code).not.toMatch(/(^|})\s*\.dark\s*\{/m)
  })
})

describe('SupplierAutomationView edit dialog composition', () => {
  const editDialogSource = supplierAutomationSource.match(
    /<BaseDialog :show="editVisible"[\s\S]*?<\/BaseDialog>/
  )?.[0] || ''
  const saveTaskSource = supplierAutomationSource.match(
    /async function saveTask\(\) \{[\s\S]*?\n\}\n\nasync function runNow/
  )?.[0] || ''

  it('keeps the wide BaseDialog and separates task identity, state, and scheduling', () => {
    expect(editDialogSource).toContain(
      '<BaseDialog :show="editVisible" :title="editingTask?.name || \'编辑任务\'" width="wide" @close="closeEdit">'
    )
    expect(editDialogSource).toContain('class="sp-edit-dialog"')
    expect(editDialogSource).toContain(":class=\"{ 'is-health-guard': editForm.task_code === 'supplier_account_health_guard' }\"")
    expect(editDialogSource).toContain('@submit.prevent="saveTask"')
    expect(editDialogSource).toContain('class="sp-form-section sp-state-section"')
    expect(editDialogSource).toContain('class="sp-form-section sp-schedule-section"')
    expect(editDialogSource).toContain('<Toggle v-model="editForm.enabled" />')
  })

  it('shows task code, enabled state, and formatted interval in the summary', () => {
    const summarySource = editDialogSource.match(
      /<section class="sp-edit-summary"[\s\S]*?<\/section>/
    )?.[0] || ''

    expect(summarySource).toContain('<span>任务编码</span><strong>{{ editForm.task_code }}</strong>')
    expect(summarySource).toContain(
      "<span>当前状态</span><strong>{{ editForm.enabled ? '已启用' : '已停用' }}</strong>"
    )
    expect(summarySource).toContain(
      '<span>当前周期</span><strong>{{ formatInterval(editForm.cron_expression) }}</strong>'
    )
  })

  it('uses independent conditional policy sections without an unconditional fallback', () => {
    const policyConditions = [...editDialogSource.matchAll(
      /<section v-if="editForm\.task_code === '(supplier_rate_guard|supplier_account_rate_guard|supplier_account_health_guard|supplier_data_cleanup)'" class="sp-form-section sp-policy-section">/g
    )].map(([, taskCode]) => taskCode)
    const policySectionCount = editDialogSource.match(
      /class="sp-form-section sp-policy-section"/g
    )?.length || 0

    expect(policyConditions).toEqual([
      'supplier_rate_guard',
      'supplier_account_rate_guard',
      'supplier_account_health_guard',
      'supplier_data_cleanup',
    ])
    expect(policySectionCount).toBe(4)
    expect(editDialogSource).not.toMatch(
      /<section(?![^>]*v-if=)[^>]*class="sp-form-section sp-policy-section"/
    )
    expect(editDialogSource).not.toContain('<section v-else class="sp-form-section sp-policy-section">')
  })

  // 择优区块的 8 个配置项都是「光看名字猜不出改大改小会怎样」的参数，说明文字是必需品而不是装饰。
  // 这条用例的作用是：以后加字段忘了写 hint 时，报错会直接点名是哪个 label。
  it('explains every group election config field with a non-empty hint', () => {
    const electionSource = editDialogSource.match(
      /<section v-if="editForm\.task_code === 'supplier_group_scheduling_election'"[\s\S]*?<\/section>/
    )?.[0] || ''
    expect(electionSource).not.toBe('')

    const inputTags = electionSource.match(/<Input\b[^>]*\/>/g) || []
    expect(inputTags).toHaveLength(8)
    const missing = inputTags
      .map(tag => ({
        label: tag.match(/label="([^"]+)"/)?.[1] || '(未命名字段)',
        hint: (tag.match(/hint="([^"]*)"/)?.[1] || '').trim(),
      }))
      .filter(field => field.hint.length <= 10)
      .map(field => field.label)
    expect(missing).toEqual([])

    // 「次数封顶」是最容易被误读的一条 —— 默认封顶 10 时连续成功 190 次与 142 次得分完全相同，
    // 说明里不点出来，用户会继续按「资历越老越优先」理解择优结果。
    expect(electionSource).toContain('封顶')

    // 说明文字需要宽度：3 列（约 260px/列）会把说明挤成 5~6 行，2 列是刻意的选择，不是漏改。
    expect(supplierAutomationSource).toMatch(
      /\.sp-group-election-policy-grid\s*\{[^}]*grid-template-columns:\s*repeat\(2,/
    )
  })

  it('marks dry-run suggestions as not applied in the summary, stats and detail rows', () => {
    // 演练轮次的「开启/关闭」恒为 0，摘要里不写明就会被读成任务空转。
    expect(supplierAutomationSource).toContain('groupElection.dry_run')
    expect(supplierAutomationSource).toContain('（演练：建议开启 ${groupElection.suggested_enabled_count ?? 0}')
    // 明细行同理：演练条目文案必须带「建议」，否则一条"开启调度"会被当成已生效的切换。
    expect(supplierAutomationSource).toContain('function groupElectionActionText(action: string, suggested?: boolean)')
    expect(supplierAutomationSource).toContain('groupElectionActionText(item.action, item.suggested)')
    // 两级开关都要落到配置上。
    expect(supplierAutomationSource).toContain('setElectionDryRunAll')
    expect(supplierAutomationSource).toContain('toggleElectionGroupDryRun(group.id)')
    // 保存时名单必须序列化成数组：后端是整块覆盖 config_json，省略等于清不掉旧值。
    expect(supplierAutomationSource).toContain(
      'editForm.config.group_scheduling_election_dry_run_group_ids = normalizePositiveAccountIDs('
    )
  })

  it('keeps every scheduling, rate guard, and retention input binding', () => {
    const bindings = [
      ['editIntervalSeconds', 'editIntervalSeconds = toNumber($event, editIntervalSeconds)'],
      ['editForm.timeout_seconds', 'editForm.timeout_seconds = toNumber($event, editForm.timeout_seconds)'],
      [
        'editForm.config.rate_guard_max_snapshot_age_seconds',
        'editForm.config.rate_guard_max_snapshot_age_seconds = toNumber($event, editForm.config.rate_guard_max_snapshot_age_seconds)',
      ],
      [
        'editForm.config.automation_run_retention_days',
        'editForm.config.automation_run_retention_days = toNumber($event, editForm.config.automation_run_retention_days)',
      ],
      [
        'editForm.config.sync_run_retention_days',
        'editForm.config.sync_run_retention_days = toNumber($event, editForm.config.sync_run_retention_days)',
      ],
      [
        'editForm.config.metric_snapshot_retention_days',
        'editForm.config.metric_snapshot_retention_days = toNumber($event, editForm.config.metric_snapshot_retention_days)',
      ],
      [
        'editForm.config.daily_stat_retention_days',
        'editForm.config.daily_stat_retention_days = toNumber($event, editForm.config.daily_stat_retention_days)',
      ],
      [
        'editForm.config.inactive_account_retention_days',
        'editForm.config.inactive_account_retention_days = toNumber($event, editForm.config.inactive_account_retention_days)',
      ],
      [
        'editForm.config.inactive_group_retention_days',
        'editForm.config.inactive_group_retention_days = toNumber($event, editForm.config.inactive_group_retention_days)',
      ],
    ]

    for (const [modelValue, updateBinding] of bindings) {
      expect(editDialogSource).toContain(`:model-value="${modelValue}"`)
      expect(editDialogSource).toContain(`@update:model-value="${updateBinding}"`)
    }
  })

  it('keeps cancel and save footer actions disabled while saving', () => {
    expect(editDialogSource).toContain('<template #footer>')
    expect(editDialogSource).toContain(
      '<button class="sp-button ghost" type="button" :disabled="Boolean(savingCode)" @click="closeEdit">取消</button>'
    )
    expect(editDialogSource).toContain(
      '<button class="sp-button primary" type="button" :disabled="Boolean(savingCode)" @click="saveTask">{{ savingCode ? \'保存中\' : \'保存任务\' }}</button>'
    )
  })

  it('keeps closeEdit and the existing saveTask validation branches and error assignments', () => {
    expect(supplierAutomationSource).toMatch(
      /function closeEdit\(\) \{\r?\n\s+editVisible\.value = false\r?\n\}/
    )
    expect(saveTaskSource).toContain('async function saveTask()')
    expect(saveTaskSource).toContain(
      'const cronExpression = intervalSecondsToCron(editIntervalSeconds.value)'
    )
    expect(saveTaskSource).toContain('if (!cronExpression) {')
    expect(saveTaskSource).toContain(
      "appStore.showError('执行间隔必须是正整数秒')"
    )
    expect(saveTaskSource).toContain("if (editForm.task_code === 'supplier_rate_guard') {")
    expect(saveTaskSource).not.toContain('rate_guard_safety_multiplier')
    expect(saveTaskSource).toContain(
      'if (editForm.config.rate_guard_max_snapshot_age_seconds < 60) {'
    )
    expect(saveTaskSource).toContain("appStore.showError('快照最大有效期不能少于 60 秒')")
    expect(saveTaskSource).toContain('editForm.cron_expression = cronExpression')
  })

  // 编辑弹窗是多任务共用的，宽度必须按内容走，不能一律铺满。
  // 决定宽度的是「最宽那一行的列数」：3 列网格（健康守护 7 个输入框 / 数据保留 4 个输入框）
  // 每列都要放得下标签+输入框，压窄会把标签折行；2 列及以下用窄档即可。
  // 实测铺满时账号倍率守护底部留 248px 空白（约 34%）、策略卡内空出 1012px。
  it('sizes the shared edit dialog by the widest grid in the active task, not by the task code', () => {
    // 分档属性由 computed 计算 —— 逐任务写死会在新增任务时静默落空。
    expect(editDialogSource).toContain(':data-grid-cols="editDialogGridCols"')
    expect(supplierAutomationSource).toContain('const editDialogGridCols = computed<2 | 3>(() =>')
    expect(supplierAutomationSource).toContain(
      "editForm.task_code === 'supplier_account_health_guard' ||"
    )
    expect(supplierAutomationSource).toContain("editForm.task_code === 'supplier_data_cleanup'")

    // 两档各自有独立的宽度规则，且必须排在「铺满」那条之后 ——
    // 同层选择器权重相同，靠源码顺序取胜；顺序颠倒会让窄档失效。
    const cols2Rule = supplierAutomationSource.indexOf(
      ':global(.modal-content:has(.sp-edit-dialog[data-grid-cols="2"]))'
    )
    const cols3Rule = supplierAutomationSource.indexOf(
      ':global(.modal-content:has(.sp-edit-dialog[data-grid-cols="3"]))'
    )
    const fullBleedRule = supplierAutomationSource.indexOf(
      '@media (min-width: 768px) {\n  :global(.modal-content:has(.sp-health-guard-account-dialog)),'
    )
    expect(fullBleedRule).toBeGreaterThan(-1)
    expect(cols2Rule).toBeGreaterThan(fullBleedRule)
    expect(cols3Rule).toBeGreaterThan(fullBleedRule)
    expect(supplierAutomationSource.slice(cols2Rule)).toContain('width: min(980px, calc(100vw - 2rem));')
  })

  it('extends every result-dialog modal surface selector to the edit dialog', () => {
    const selectorPairs = [
      [
        ':global(.modal-content:has(.sp-edit-dialog)),',
        ':global(.modal-content:has(.sp-run-detail)) {',
      ],
      [
        ':global(.dark .modal-content:has(.sp-edit-dialog)),',
        ':global(.dark .modal-content:has(.sp-run-detail)) {',
      ],
      [
        ':global(.modal-content:has(.sp-edit-dialog) .modal-header),',
        ':global(.modal-content:has(.sp-run-detail) .modal-header) {',
      ],
      [
        ':global(.modal-content:has(.sp-edit-dialog) .modal-title),',
        ':global(.modal-content:has(.sp-run-detail) .modal-title) {',
      ],
      [
        ':global(.modal-content:has(.sp-edit-dialog) .modal-body),',
        ':global(.modal-content:has(.sp-run-detail) .modal-body) {',
      ],
      [
        ':global(.modal-content:has(.sp-edit-dialog) .modal-footer),',
        ':global(.modal-content:has(.sp-run-detail) .modal-footer) {',
      ],
    ]

    for (const [editSelector, detailSelector] of selectorPairs) {
      expect(supplierAutomationSource).toContain(`${editSelector}\n${detailSelector}`)
    }
  })
})

describe('SupplierAutomationView account rate guard group switch', () => {
  it('stores the disabled groups in the task config so new groups stay enabled by default', () => {
    // 存"关闭项"而不是"开启项"是刻意的：新增分组默认参与守护，不需要任何补齐动作。
    expect(supplierAutomationAPISource).toContain('account_rate_guard_disabled_group_ids?: number[]')
    expect(supplierAutomationSource).toContain('account_rate_guard_disabled_group_ids: []')
    expect(supplierAutomationSource).toContain('function applyAccountRateGuardDefaults()')
    expect(supplierAutomationSource).toContain(
      'editForm.config.account_rate_guard_disabled_group_ids = normalizePositiveAccountIDs('
    )
  })

  it('renders the group policy section only for the account rate guard task', () => {
    expect(supplierAutomationSource).toContain(
      "<section v-if=\"editForm.task_code === 'supplier_account_rate_guard'\" class=\"sp-form-section sp-policy-section\">"
    )
    expect(supplierAutomationSource).toContain('账号倍率守护策略')
    expect(supplierAutomationSource).toContain('不参与守护的分组')
    // 空态必须明确"全部分组都参与"，否则用户无法判断当前是关闭了还是没配过。
    expect(supplierAutomationSource).toContain('所有分组都参与守护。新增分组也会自动参与。')
  })

  it('loads local groups including inactive ones and toggles the disabled list on uncheck', () => {
    expect(supplierAutomationSource).toContain(
      "import { getAllIncludingInactive as listAllGroups } from '@/api/admin/groups'"
    )
    expect(supplierAutomationSource).toContain('rateGuardGroups.value = await listAllGroups()')
    expect(supplierAutomationSource).toContain('function toggleRateGuardGroup(groupID: number)')
    expect(supplierAutomationSource).toContain('function rateGuardGroupIsDisabled(groupID: number)')
    expect(supplierAutomationSource).toContain('function enableAllRateGuardGroups()')
    // 面板里勾选 = 参与守护，因此取消勾选才写入关闭列表。
    expect(supplierAutomationSource).toContain(
      'const next = disabled.includes(groupID)'
    )
  })

  it('normalizes the group list before saving so illegal ids never reach the backend', () => {
    const saveTaskSource = supplierAutomationSource.slice(
      supplierAutomationSource.indexOf('async function saveTask()'),
      supplierAutomationSource.indexOf('async function runNow(taskCode: string)')
    )
    expect(saveTaskSource).toContain("if (editForm.task_code === 'supplier_account_rate_guard') {")
    expect(saveTaskSource).toContain('applyAccountRateGuardDefaults()')
  })

  it('keeps the group dialog filters and summary wired to the shared components', () => {
    expect(supplierAutomationSource).toContain(':show="rateGuardGroupsVisible"')
    expect(supplierAutomationSource).toContain('title="配置参与守护的分组"')
    expect(supplierAutomationSource).toContain('仅看已关闭')
    expect(supplierAutomationSource).toContain('const rateGuardGroupScopeSummary = computed(()')
    expect(supplierAutomationSource).toContain('const rateGuardFilteredGroups = computed(()')
  })
})

describe('SupplierAutomationView 弹窗的平台筛选与平台配色', () => {
  it('三个弹窗都渲染同一套平台标签筛选', () => {
    expect(
      supplierAutomationSource.match(/class="sp-platform-chip-row"/g)
    ).toHaveLength(3)
    expect(supplierAutomationSource).toContain('aria-label="按平台筛选分组"')
    expect(supplierAutomationSource).toContain('aria-label="按平台筛选账号"')
    expect(supplierAutomationSource).toContain(
      ':aria-pressed="rateGuardGroupPlatformFilter.includes(facet.platform)"'
    )
    expect(supplierAutomationSource).toContain(
      ':aria-pressed="electionGroupPlatformFilter.includes(facet.platform)"'
    )
    expect(supplierAutomationSource).toContain(
      ':aria-pressed="healthGuardAccountPlatformFilter.includes(facet.platform)"'
    )
  })

  it('平台选项从当前数据现算，不会列出没有内容的平台', () => {
    expect(supplierAutomationSource).toContain(
      'function buildPlatformFacets(items: Array<{ platform: string }>): PlatformFacet[] {'
    )
    expect(supplierAutomationSource).toContain(
      'const groupPlatformFacets = computed(() => buildPlatformFacets(rateGuardGroups.value))'
    )
    expect(supplierAutomationSource).toContain(
      'counts.set(item.platform, (counts.get(item.platform) ?? 0) + 1)'
    )
    expect(supplierAutomationSource).toContain(
      "})).sort((a, b) => a.label.localeCompare(b.label, 'zh-CN'))"
    )
  })

  it('平台筛选存「已选中」而不是「已排除」，空选即不过滤', () => {
    expect(supplierAutomationSource).toContain('const rateGuardGroupPlatformFilter = ref<string[]>([])')
    expect(supplierAutomationSource).toContain('const electionGroupPlatformFilter = ref<string[]>([])')
    expect(supplierAutomationSource).toContain('const healthGuardAccountPlatformFilter = ref<string[]>([])')
    expect(supplierAutomationSource).toContain(
      'function matchesPlatformFilter(platform: string, selected: string[]): boolean {'
    )
    expect(supplierAutomationSource).toContain(
      'return selected.length === 0 || selected.includes(platform)'
    )
  })

  it('平台标签是多选切换：再点一下能移除，而不是被下一个平台顶掉', () => {
    expect(supplierAutomationSource).toContain(
      'function togglePlatformFilter(current: string[], platform: string): string[] {'
    )
    expect(supplierAutomationSource).toContain('? current.filter(item => item !== platform)')
    expect(supplierAutomationSource).toContain(': [...current, platform]')
  })

  it('平台条件接进三个弹窗各自的过滤链', () => {
    const rateGuardBlock = supplierAutomationSource.slice(
      supplierAutomationSource.indexOf('const rateGuardFilteredGroups = computed(()'),
      supplierAutomationSource.indexOf('const healthGuardAvailableAccountMappings')
    )
    expect(rateGuardBlock).toContain(
      'matchesPlatformFilter(group.platform, rateGuardGroupPlatformFilter.value)'
    )
    // 择优弹窗的过滤链已随弹窗搬进共享 composable，区间改在该模块里取；
    // 结束标记取紧随其后的同族 computed，语义与原来的「编辑弹窗宽度注释」等价（都是「这一段到此为止」）。
    const electionBlock = supplierAutomationSource.slice(
      supplierAutomationSource.indexOf('const electionFilteredGroups = computed(()'),
      supplierAutomationSource.indexOf('const electionGroupAllChecked = computed(')
    )
    expect(electionBlock).toContain(
      'matchesPlatformFilter(group.platform, electionGroupPlatformFilter.value)'
    )
    const accountBlock = supplierAutomationSource.slice(
      supplierAutomationSource.indexOf('const healthGuardWorkspaceAccounts = computed(()'),
      supplierAutomationSource.indexOf('const healthGuardSelectionSummary = computed(()')
    )
    expect(accountBlock).toContain('matchesPlatformFilter(mapping.platform, platformFilter)')
  })

  it('账号弹窗的平台标签放在 grid 容器之外，平台下拉已随之移除', () => {
    // 这段模板已随弹窗搬进共享组件，区间改在组件源码里取；
    // 结束标记是同一段模板中紧随账号列表之后的「正在加载账号」分支，语义不变。
    const filtersBlock = supplierHealthGuardDialogSource.slice(
      supplierHealthGuardDialogSource.indexOf('<div class="sp-health-guard-account-filters">'),
      supplierHealthGuardDialogSource.indexOf('<div v-if="loadingAccounts"')
    )
    // 平台下拉连同「全部平台」空选项一起消失，这一行只剩供应商下拉。
    expect(filtersBlock).not.toContain('healthGuardPlatformFilterOptions')
    expect(filtersBlock).not.toContain("label: '全部平台'")
    expect(filtersBlock.match(/<Select/g)).toHaveLength(1)
    // 标签行必须落在 toolbar 里、grid 容器闭合之后 —— flex-basis 在 grid 里不生效。
    expect(filtersBlock).toContain('class="sp-platform-chip-row"')
    expect(filtersBlock.indexOf('class="sp-platform-chip-row"')).toBeGreaterThan(
      filtersBlock.indexOf('class="sp-health-guard-filter-result"')
    )
    // 桌面端列数相应从 4 减到 3。
    expect(supplierAutomationSource).toContain(
      'grid-template-columns: minmax(160px, 0.42fr) minmax(220px, 1fr) auto;'
    )
    expect(supplierAutomationSource).not.toContain(
      'grid-template-columns: minmax(130px, 0.3fr) minmax(160px, 0.42fr) minmax(220px, 1fr) auto;'
    )
  })

  it('账号弹窗的平台标签按可用账号数统计，并在打开时重置', () => {
    expect(supplierAutomationSource).toContain(
      'const healthGuardAccountPlatformFacets = computed(() =>'
    )
    // 统计口径仍是「可用账号」：联动只是在它之上再叠一层供应商筛选，不能把不可用账号算进来。
    expect(supplierAutomationSource).toContain(
      'const healthGuardProviderScopedMappings = computed(() => {'
    )
    expect(supplierAutomationSource).toContain(
      'if (!providerID) return healthGuardAvailableAccountMappings.value'
    )
    expect(supplierAutomationSource).toContain(
      'buildPlatformFacets(healthGuardProviderScopedMappings.value)'
    )
    // 打开弹窗时的重置逻辑随弹窗一起搬进共享组件（onDialogOpen），断言对象跟着搬：
    // 语义不变 —— 每次打开账号弹窗都必须清空平台筛选。
    const openBlock = supplierHealthGuardDialogSource.slice(
      supplierHealthGuardDialogSource.indexOf('async function onDialogOpen()'),
      supplierHealthGuardDialogSource.indexOf('function closeHealthGuardAccounts()')
    )
    expect(openBlock).toContain('healthGuardAccountPlatformFilter.value = []')
    // 多选比单选更容易把结果筛空，空态必须说明是筛选造成的（沿用原有文案）。
    expect(supplierAutomationSource).toContain("'当前筛选条件下没有可配置账号。'")
  })

  it('账号弹窗的平台标签与供应商下拉互相收窄，失效的选中项会被收回', () => {
    // 候选只应用对方那一个条件：拿最终列表（healthGuardWorkspaceAccounts）算候选，
    // 会让当前选中项永远留在候选里，联动退化成两个独立筛选。
    expect(supplierAutomationSource).toContain(
      'const healthGuardPlatformScopedMappings = computed(() => {'
    )
    expect(supplierAutomationSource).toContain(
      'return healthGuardAvailableAccountMappings.value.filter(mapping =>'
    )
    expect(supplierAutomationSource).toContain(
      'matchesPlatformFilter(mapping.platform, selected)'
    )
    expect(supplierAutomationSource).toContain(
      'for (const mapping of healthGuardPlatformScopedMappings.value) {'
    )
    // 平台标签被供应商挤掉后不会再渲染，连点击取消的机会都没有 ⇒ 必须主动收回，
    // 否则列表一直空着而用户找不到原因。收回的是**被挤掉的那个**（watch 挂在「值」上），
    // 不是刚点的那个 —— 否则表现是「点了没反应」。
    expect(supplierAutomationSource).toContain(
      'watch(healthGuardAccountPlatformFilter, () => {'
    )
    expect(supplierAutomationSource).toContain(
      'watch(healthGuardAccountProviderFilter, () => {'
    )
    expect(supplierAutomationSource).toContain(
      'const kept = healthGuardAccountPlatformFilter.value.filter(platform => available.has(platform))'
    )
    expect(supplierAutomationSource).toContain(
      "if (!healthGuardProviderFilterOptions.value.some("
    )
  })

  it('账号列表按倍率升序，倍率未知的排最后', () => {
    expect(supplierAutomationSource).toContain(
      'function healthGuardAccountMultiplierSortKey(mapping: HealthGuardAccountMapping): number {'
    )
    expect(supplierAutomationSource).toContain(
      'return filtered.sort((a, b) => healthGuardAccountMultiplierSortKey(a) - healthGuardAccountMultiplierSortKey(b))'
    )
    // 一个账号可能有多来源、倍率各不相同（行上显示成「0.5 / 0.8」），取最小值。
    expect(supplierAutomationSource).toContain('return rates.length ? Math.min(...rates) : Number.POSITIVE_INFINITY')
    // 取值过滤必须与行上显示倍率的过滤一致，否则排序键和看到的数字会对不上。
    expect(supplierAutomationSource).toContain('.filter(rate => Number.isFinite(rate))')
  })

  it('分组行按平台渲染徽标与左侧色条', () => {
    expect(
      supplierAutomationSource.match(
        /class="sp-rate-guard-group-platform" :class="platformBadgeClass\(group\.platform\)"/g
      )
    ).toHaveLength(2)
    expect(
      supplierAutomationSource.match(
        /'--sp-group-platform-color': platformAccentColor\(group\.platform\)/g
      )
    ).toHaveLength(2)
    expect(supplierAutomationSource).toContain('.sp-rate-guard-group-row::before {')
    expect(supplierAutomationSource).toContain(
      'background: var(--sp-group-platform-color, transparent);'
    )
  })

  it('平台配色取自集中式配色库，不在这里另写一份映射', () => {
    expect(supplierAutomationSource).toContain(
      "import { platformAccentColor, platformBadgeClass, platformTextClass } from '@/utils/platformColors'"
    )
    expect(
      supplierAutomationSource.match(
        /:style="\{ '--sp-chip-platform-color': platformAccentColor\(facet\.platform\) \}"/g
      )
    ).toHaveLength(3)
    expect(supplierAutomationSource).toContain(
      ".sp-platform-chip[aria-pressed='true'] {"
    )
  })

  it('已关闭行的竖条置灰，与平台色条共用同一条线而不是并排两条', () => {
    expect(supplierAutomationSource).toContain('.sp-rate-guard-group-row.disabled::before {')
    expect(supplierAutomationSource).toContain(
      'background: color-mix(in srgb, var(--sp-muted) 55%, var(--sp-line));'
    )
    // 原来的 box-shadow 竖条必须已经让位给 ::before ——
    // 两者都画在行的最左侧，留着会在左边堆出双色块，反而看不出哪个状态优先。
    const disabledBlock = supplierAutomationSource.slice(
      supplierAutomationSource.indexOf('.sp-rate-guard-group-row.disabled {'),
      supplierAutomationSource.indexOf('.sp-rate-guard-group-row.disabled::before {')
    )
    expect(disabledBlock).not.toContain('box-shadow')
  })

  it('打开弹窗时重置平台筛选，避免上次的选择静默生效', () => {
    const openRateGuardBlock = supplierAutomationSource.slice(
      supplierAutomationSource.indexOf('async function openRateGuardGroups()'),
      supplierAutomationSource.indexOf('function closeRateGuardGroups()')
    )
    expect(openRateGuardBlock).toContain('rateGuardGroupPlatformFilter.value = []')
    // 择优弹窗的筛选状态已随弹窗搬进共享组件（上游账号页复用同一个弹窗），
    // 重置逻辑也跟着落到共享 composable 的 resetElectionDialogFilters 里；
    // 断言对象改到那个函数本身，语义不变：打开弹窗时平台筛选必须被清空。
    const resetElectionBlock = supplierAutomationSource.slice(
      supplierAutomationSource.indexOf('function resetElectionDialogFilters()'),
      supplierAutomationSource.indexOf('function electionGroupIsDisabled(')
    )
    expect(resetElectionBlock).toContain('electionGroupPlatformFilter.value = []')
  })

  it('平台筛选把结果筛空时，空态说明是筛选造成的，而不是「没有分组」', () => {
    expect(supplierAutomationSource).toContain('function groupFilterEmptyHint(')
    // 没按平台筛时保持原有两种文案不变：「当前没有已关闭的…」比通用文案更具体。
    expect(supplierAutomationSource).toContain(
      "return disabledOnly ? disabledEmptyText : '当前没有可配置的分组。'"
    )
    expect(supplierAutomationSource).toContain("const actions = ['减少选中的平台']")
    // 只列出真正生效的筛选条件，别让用户去关一个本来就开着的开关。
    expect(supplierAutomationSource).toContain("actions.push('关闭「仅看已关闭」')")
    expect(supplierAutomationSource).toContain('{{ rateGuardGroupEmptyHint }}')
    expect(supplierAutomationSource).toContain('{{ electionGroupEmptyHint }}')
    // 原来写死在模板里的三元必须已经让位给 computed，否则筛空时仍会说「没有分组」。
    expect(supplierAutomationSource).not.toContain(
      "? '当前没有已关闭守护的分组。' : '当前没有可配置的分组。'"
    )
    expect(supplierAutomationSource).not.toContain(
      "? '当前没有已关闭择优的分组。' : '当前没有可配置的分组。'"
    )
  })

  it('分组名按平台着色，且不让写死的 color 把它压回去', () => {
    expect(
      supplierAutomationSource.match(
        /<strong :class="platformTextClass\(group\.platform\)">\{\{ group\.name \}\}<\/strong>/g
      )
    ).toHaveLength(2)
    // 权重陷阱：`.sp-rate-guard-group-choice-copy strong` 是 (0,1,1)，
    // 会压过 Tailwind 的平台文字色 (0,1,0) —— 这条规则里不能再写 color。
    const copyStrongStart = supplierAutomationSource.indexOf(
      '.sp-rate-guard-group-choice-copy strong {'
    )
    expect(copyStrongStart).toBeGreaterThan(-1)
    // 只取到该规则块的第一个右花括号，别把后面 disabled 规则的 color 算进来。
    const copyStrongBlock = supplierAutomationSource.slice(copyStrongStart).split('}')[0]
    expect(copyStrongBlock).not.toContain('color:')
    // 「已关闭」行的置灰规则权重更高（(0,2,1)），必须保留 ——
    // 否则被跳过的行还会是彩色，与「已关闭」的状态提示打架。
    expect(supplierAutomationSource).toContain(
      '.sp-rate-guard-group-row.disabled .sp-rate-guard-group-choice-copy strong {'
    )
  })
})
