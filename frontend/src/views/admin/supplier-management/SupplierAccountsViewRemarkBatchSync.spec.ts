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

  it('按勾选行提交上游账号 ID，未匹配行的跳过由后端逐条处理', () => {
    expect(source).toContain('syncSupplierAccountRemarkBatch(selectedAccounts.value.map(account => account.id))')
    expect(source).toContain('未匹配本地账号的会自动跳过')
  })

  it('结果弹窗展示成功/跳过/失败汇总与逐条明细，并使用框架 Toast', () => {
    expect(source).toContain('data-test="supplier-account-batch-sync-remarks-result"')
    expect(source).toContain('`supplier-account-batch-sync-remarks-item-${item.account_id}`')
    expect(source).toContain('remarkBatchResult?.synced ?? 0')
    expect(source).toContain('remarkBatchResult?.skipped ?? 0')
    expect(source).toContain('remarkBatchResult?.failed ?? 0')
    expect(source).toContain('appStore.showSuccess(summary)')
    expect(source).toContain('appStore.showError(summary)')
    expect(source).toContain('extractApiErrorMessage(err, \'批量同步备注失败\')')
    expect(source).toContain(':global(.modal-content:has(.sp-account-remark-batch-dialog))')
  })

  it('批量接口契约落在供应商模块', () => {
    expect(apiSource).toContain('export async function syncSupplierAccountRemarkBatch(')
    expect(apiSource).toContain("'/admin/supplier-management/account-remark-sync-batch'")
    expect(apiSource).toContain('{ account_ids: accountIDs }')
  })
})
