import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const currentDirectory = dirname(fileURLToPath(import.meta.url))
const source = readFileSync(resolve(currentDirectory, 'SupplierAccountsView.vue'), 'utf8')
// 本功能的 API 归供应商模块；框架的账号 API 只作为「不该被改」的对照。
const supplierApiSource = readFileSync(
  resolve(currentDirectory, '../../../api/admin/supplierProviderData.ts'),
  'utf8'
)
const frameworkAccountsApiSource = readFileSync(
  resolve(currentDirectory, '../../../api/admin/accounts.ts'),
  'utf8'
)

describe('SupplierAccountsView 批量同步上游模型', () => {
  it('工具栏提供独立入口，并把可同步数量写在按钮上', () => {
    expect(source).toContain('data-test="supplier-account-sync-upstream-models"')
    expect(source).toContain('data-test="supplier-account-sync-upstream-models-count"')
    // 数量取自与提交同源的 syncModelsTargets，不让用户点开弹窗才发现要同步几个。
    expect(source).toContain('>{{ syncModelsTargets.length }}</span>')
    expect(source).toContain(':disabled="syncModelsTargets.length === 0 || syncModelsSubmitting"')
  })

  it('只同步匹配到本地账号的勾选行，未匹配的不混进请求', () => {
    // 批量接口要的是本地 account ID；上游账号表里「未匹配 / 匹配冲突」的行拿不到。
    expect(source).toContain('const syncModelsTargets = computed(() => bindableLocalAccountIDs(selectedBindableAccounts.value))')
    expect(source).toContain('data-test="supplier-account-sync-upstream-models-skip-note"')
    expect(source).toContain('个未匹配账号会被跳过')
  })

  it('两个模式的叫法直白，不用「覆盖」这种读不出作用范围的词', () => {
    // 「用上游列表覆盖」会被理解成覆盖整份映射（其实只动白名单），
    // 所以统一改成「保留现有并增加新的」/「去除现有并增加新的」。
    expect(source).toContain("{ value: 'merge', label: '保留现有并增加新的' }")
    expect(source).toContain("{ value: 'replace', label: '去除现有并增加新的' }")
    const optionsBlock = source.match(/const upstreamSyncModeOptions: SelectOption\[\] = \[([\s\S]*?)\n\]/)?.[1] || ''
    expect(optionsBlock).not.toContain('覆盖')
    // 按钮与确认框的动词也要跟着走，别只改下拉
    expect(source).toContain("syncModelsMode === 'replace' ? '去除并增加' : '保留并增加'")
    expect(source).toContain("syncModelsMode.value === 'replace' ? '去除现有白名单并增加新的' : '保留现有并增加新的'")
  })

  it('写入方式用标签切换，默认「去除现有并增加新的」，不引入原生表单控件', () => {
    // 本页有条既有的产品决策守卫禁止 <input>：标签切换用按钮组实现，仍是页面层组合。
    expect(source).toContain('const upstreamSyncModeOptions: SelectOption[]')
    expect(source).toContain('class="sp-account-sync-mode-tabs" role="tablist"')
    expect(source).toContain(':aria-selected="syncModelsMode === option.value"')
    expect(source).toContain('@click="setSyncModelsMode(option.value)"')
    expect(source).toContain("const syncModelsMode = ref<UpstreamModelBatchSyncMode>('replace')")
    expect(source).toContain("syncModelsMode.value = 'replace'")
    const dialogBlock = source.match(/<div class="sp-account-sync-dialog"[\s\S]*?<\/div>\s*<template #footer>/)?.[0] || ''
    expect(dialogBlock).not.toContain('<input')
    expect(dialogBlock).not.toContain('<table')
  })

  it('提供「预览」与「应用」两个入口，apply 参数分别传 false / true', () => {
    expect(source).toContain('data-test="supplier-account-sync-upstream-models-preview"')
    expect(source).toContain('data-test="supplier-account-sync-upstream-models-apply"')
    expect(source).toContain('async function runSyncUpstreamModels(apply: boolean)')
    expect(source).toContain('@click="runSyncUpstreamModels(false)"')
    expect(source).toContain('@click="runSyncUpstreamModels(true)"')
    expect(source).toContain('apply,')
  })

  it('「去除现有并增加新的」是不可逆写入，多于一个账号时必须二次确认', () => {
    const runBlock = source.match(/async function runSyncUpstreamModels\(apply: boolean\) \{([\s\S]*?)\n\}/)?.[1] || ''
    // 二次确认走页面通用 ConfirmDialog，不用原生 window.confirm（会阻塞页面且不跟主题）。
    expect(runBlock).toContain('syncModelsPendingApply.value = apply')
    expect(source).toContain('@confirm="confirmSyncUpstreamModels"')
    // 只禁「调用」，不禁注释里的字面量（注释说明为什么换掉它时会提到这个词）。
    expect(source).not.toMatch(/window\.confirm\s*\(/)
    // 单个账号的操作认知成本低，不打断；预览不写入，也不该弹确认。
    expect(runBlock).toContain('syncModelsTargets.value.length > 1')
    expect(runBlock).toContain('apply &&')
  })

  it('明示手写映射不会被改动：两种模式都只作用于白名单条目', () => {
    // 白名单与别名映射在存储层是同一个 model_mapping，界面上必须把这条边界讲清楚，
    // 否则用户会以为写入方式会把他的手写映射一起清掉。
    expect(source).toContain('手写的别名映射与通配符规则不受影响，两种模式都原样保留。')
    expect(source).toContain('手写别名映射保留')
    // 结果里如实回显保留了多少条手写映射，让用户能确认自己的映射还在
    expect(source).toContain('item.custom_mapping_kept')
    expect(source).toContain('保留手写映射')
  })

  it('结果逐条列出成功与失败账号，而不是只弹一句总数', () => {
    expect(source).toContain('data-test="supplier-account-sync-upstream-models-result"')
    expect(source).toContain('`supplier-account-sync-upstream-models-item-${item.account_id}`')
    expect(source).toContain("item.status === 'success' ? 'ok' : 'failed'")
    expect(source).toContain('item.error_message')
    expect(source).toContain('appStore.showError(')
  })

  it('弹窗自行声明 --sp-* 兜底变量（Teleport 后拿不到页面根节点变量）', () => {
    expect(source).toContain(':global(.modal-content:has(.sp-account-sync-dialog))')
    expect(source).toContain(':global(.dark .modal-content:has(.sp-account-sync-dialog))')
    const block = source.match(/:global\(\.modal-content:has\(\.sp-account-sync-dialog\)\) \{([\s\S]*?)\n\}/)?.[1] || ''
    for (const token of ['--sp-panel:', '--sp-panel-2:', '--sp-line:', '--sp-text:', '--sp-muted:']) {
      expect(block).toContain(token)
    }
  })

  it('与「测试当前筛选」同族共用蓝色，不另造色号', () => {
    // 工具栏配色已排满（7 个 --sp-* 全占用），新增按钮按既有做法走「同族共用色」。
    expect(source).toContain('.sp-account-toolbar-sync-models')
    const rule = source.match(/\.sp-account-toolbar-sync-models \{([\s\S]*?)\n\}/)?.[1] || ''
    expect(rule).toContain('var(--sp-blue)')
    expect(rule).not.toContain('--sp-cyan')
  })

  it('接口契约：批量同步支持 merge / replace 与预览开关', () => {
    expect(supplierApiSource).toContain('export async function syncUpstreamModelsBatch')
    expect(supplierApiSource).toContain(
      "'/admin/supplier-management/accounts/models/sync-upstream/batch'"
    )
    expect(supplierApiSource).toContain("export type UpstreamModelBatchSyncMode = 'merge' | 'replace'")
  })

  it('接口与类型落在供应商模块，框架的账号 API 一行不改', () => {
    // AGENTS.md：供应商管理相关的 API 属非框架业务代码，不该写进框架的账号 API。
    // 页面也不该再从 accounts.ts 取这批类型（否则又把它耦合回框架）。
    expect(frameworkAccountsApiSource).not.toContain('syncUpstreamModelsBatch')
    expect(source).toContain('type UpstreamModelBatchSyncItem,')
    expect(source).not.toContain("} from '@/api/admin/accounts'")
  })

  it('接口契约：job 三件套提供启动 / 查询 / 取消，进度条靠它拿中间态', () => {
    expect(supplierApiSource).toContain('export async function startSyncUpstreamModelsBatchJob')
    expect(supplierApiSource).toContain('export async function getSyncUpstreamModelsBatchJob')
    expect(supplierApiSource).toContain('export async function cancelSyncUpstreamModelsBatchJob')
    expect(supplierApiSource).toContain(
      "'/admin/supplier-management/accounts/models/sync-upstream/batch/jobs'"
    )
    expect(supplierApiSource).toContain(
      '`/admin/supplier-management/accounts/models/sync-upstream/batch/jobs/${jobID}`'
    )
    expect(supplierApiSource).toContain(
      '`/admin/supplier-management/accounts/models/sync-upstream/batch/jobs/${jobID}/cancel`'
    )
    // 一次性同步结果没有「进行中」字段，进度条必须依赖任务快照的 phase / progress。
    expect(supplierApiSource).toContain('export interface UpstreamModelBatchSyncJob')
    expect(supplierApiSource).toContain('progress?: number')
  })

  it('每个账号一条进度条，等待中的账号也要占一行', () => {
    // 快照只含已出过状态的账号；若不按「本次要同步的账号」补全，
    // 等待中的账号会整行消失，用户会以为被漏掉了。
    expect(source).toContain('const syncModelsProgressRows = computed<UpstreamModelBatchSyncItem[]>')
    expect(source).toContain('v-for="item in syncModelsProgressRows"')
    expect(source).toContain('class="sp-account-sync-progress"')
    expect(source).toContain('class="sp-account-sync-progress-bar"')
    expect(source).toContain('role="progressbar"')
    // 宽度必须来自后端上报的阶段进度，不能是前端自己跑的假动画。
    expect(source).toContain(':style="{ width: `${syncModelsItemProgress(item)}%` }"')
    expect(source).toContain("return '正在拉取上游模型列表…'")
    expect(source).toContain("return '正在写入白名单…'")
  })

  it('轮询带令牌防竞态，并在关闭弹窗与卸载时清理', () => {
    expect(source).toContain('let syncModelsPollToken = 0')
    expect(source).toContain('if (pollToken !== syncModelsPollToken) return')
    expect(source).toContain('function clearSyncModelsPollTimer()')
    // 关窗/卸载后迟到的响应不能把结果再写回去。
    const unmountBlock = source.match(/onBeforeUnmount\(\(\) => \{([\s\S]*?)\n\}\)/)?.[1] || ''
    expect(unmountBlock).toContain('clearSyncModelsPollTimer()')
  })

  it('运行中提供中止入口，不把用户锁在弹窗里等满整批', () => {
    expect(source).toContain('data-test="supplier-account-sync-upstream-models-abort"')
    expect(source).toContain('async function cancelSyncUpstreamModels()')
    expect(source).toContain('cancelSyncUpstreamModelsBatchJob(jobID)')
  })
})
