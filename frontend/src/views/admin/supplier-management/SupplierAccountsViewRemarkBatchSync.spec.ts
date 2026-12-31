import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const currentDirectory = dirname(fileURLToPath(import.meta.url))
const source = readFileSync(resolve(currentDirectory, 'SupplierAccountsView.vue'), 'utf8')
const apiSource = readFileSync(
  resolve(currentDirectory, '../../../api/admin/supplierProviderData.ts'),
  'utf8'
)

describe('SupplierAccountsView 批量同步备注', () => {
  it('顶部「更多」菜单提供批量同步备注入口，并回显勾选数量', () => {
    expect(source).toContain('data-test="supplier-account-batch-sync-remarks"')
    expect(source).toContain('data-test="supplier-account-batch-sync-remarks-count"')
    expect(source).toContain('>{{ selectedAccounts.length }}</span>')
    expect(source).toContain(':disabled="selectedAccounts.length === 0 || remarkBatchSubmitting"')
    expect(source).toContain('@click="runToolbarMoreAction(runBatchSyncRemark)"')
  })

  it('点击即打开弹窗并逐条同步，按真实处理条数推进进度条', () => {
    expect(source).toContain("'supplier-account-batch-sync-remarks-progress' : 'supplier-account-batch-sync-remarks-result'")
    expect(source).toContain('role="progressbar"')
    expect(source).toContain(':style="{ width: `${remarkBatchProgress.percent}%` }"')
    expect(source).toContain('showRemarkBatchResultDialog.value = true')
    expect(source).toContain('items.push(await syncSupplierAccountRemark(id))')
    expect(source).toContain('remarkBatchProgress.value.done += 1')
    expect(source).toContain("extractApiErrorCode(err) === 'SUPPLIER_ACCOUNT_UNMATCHED' ? 'skipped' : 'failed'")
    expect(source).toContain('function closeRemarkBatchResultDialog()')
    expect(source).toContain('未匹配本地账号的会自动跳过')
  })

  it('结果弹窗按页签切换已同步/没有备注/失败，每个页签内按供应商分组展示明细', () => {
    expect(source).toContain("'supplier-account-batch-sync-remarks-result'")
    expect(source).toContain('`supplier-account-batch-sync-remarks-tab-${tab.key}`')
    expect(source).toContain('`supplier-account-batch-sync-remarks-group-${group.providerId}`')
    expect(source).toContain('`supplier-account-batch-sync-remarks-item-${item.account_id}`')
    expect(source).toContain('const remarkBatchGroups = computed(')
    expect(source).toContain('providerId = account?.provider_id ?? 0')
    expect(source).toContain('providerName = account?.provider_name || \'未知供应商\'')
    expect(source).toContain("label: '没有备注'")
    expect(source).toContain('remarkBatchResult?.synced ?? 0')
    expect(source).toContain('remarkBatchResult?.skipped ?? 0')
    expect(source).toContain('remarkBatchResult?.failed ?? 0')
    expect(source).toContain('appStore.showSuccess(summary)')
    expect(source).toContain('appStore.showError(summary)')
    expect(source).toContain(':global(.modal-content:has(.sp-account-remark-batch-dialog))')
  })

  it('行级与批量同步接口契约均落在供应商模块', () => {
    expect(apiSource).toContain('export async function syncSupplierAccountRemark(')
    expect(apiSource).toContain('export async function syncSupplierAccountRemarkBatch(')
    expect(apiSource).toContain("'/admin/supplier-management/account-remark-sync-batch'")
    expect(apiSource).toContain('{ account_ids: accountIDs }')
  })
})
