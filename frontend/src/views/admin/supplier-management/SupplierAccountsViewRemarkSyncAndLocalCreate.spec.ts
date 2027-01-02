import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const viewSource = readFileSync(
  resolve(process.cwd(), 'src/views/admin/supplier-management/SupplierAccountsView.vue'),
  'utf8'
)
const apiSource = readFileSync(
  resolve(process.cwd(), 'src/api/admin/supplierProviderData.ts'),
  'utf8'
)

describe('供应商账号页行级同步备注与一键创建本地账号', () => {
  it('同步备注仅对已匹配本地账号出现，且不改名不改分组', () => {
    expect(viewSource).toContain('supplier-account-remark-sync-')
    expect(viewSource).toMatch(
      /v-if="account\.local_account_match_status === 'matched' && account\.local_account_id"[\s\S]{0,400}supplier-account-remark-sync-/
    )
    expect(viewSource).toContain('syncAccountRemarkFromUpstream')
    expect(viewSource).toContain('只同步上游分组描述到本地账号备注，不覆盖名称、分组与倍率')
  })

  it('一键创建本地账号仅对未匹配行出现', () => {
    expect(viewSource).toContain('supplier-account-local-create-')
    expect(viewSource).toMatch(
      /v-if="account\.local_account_match_status === 'unmatched' && !account\.local_account_id"[\s\S]{0,400}supplier-account-local-create-/
    )
    expect(viewSource).toContain('createLocalAccountForUpstream')
  })

  it('两个动作都使用框架 Toast 并刷新列表', () => {
    const syncHandler = viewSource.match(/async function syncAccountRemarkFromUpstream[\s\S]*?\n\}/)?.[0] || ''
    const createHandler = viewSource.match(/async function runLocalAccountCreate[\s\S]*?\n\}/)?.[0] || ''
    for (const handler of [syncHandler, createHandler]) {
      expect(handler).toContain('appStore.showSuccess')
      expect(handler).toContain('appStore.showError')
      expect(handler).toContain('extractApiErrorMessage')
      expect(handler).toContain('await loadAccounts()')
    }
    expect(syncHandler).toContain('syncSupplierAccountRemark')
    expect(createHandler).toContain('createSupplierAccountLocalAccount')
  })

  it('点击一键创建先弹框，平台默认不选走自动推导，也可手动指定', () => {
    const openHandler = viewSource.match(/function createLocalAccountForUpstream[\s\S]*?\n\}/)?.[0] || ''
    const createHandler = viewSource.match(/async function runLocalAccountCreate[\s\S]*?\n\}/)?.[0] || ''
    const confirmHandler = viewSource.match(/async function confirmLocalCreateWithPlatform[\s\S]*?\n\}/)?.[0] || ''
    expect(openHandler).toContain('localCreatePlatformAccount.value = account')
    expect(openHandler).toContain("localCreatePlatformDraft.value = ''")
    expect(openHandler).not.toContain('runLocalAccountCreate')
    expect(confirmHandler).toContain("(localCreatePlatformDraft.value || '').trim()")
    expect(confirmHandler).toContain('platform || undefined')
    expect(createHandler).toContain("extractApiErrorCode(err) === 'SUPPLIER_ACCOUNT_PLATFORM_UNRESOLVED'")
    expect(createHandler).toContain('localCreatePlatformRequired.value = true')
    expect(viewSource).toContain('一键创建本地账号')
    expect(viewSource).toContain('默认（自动推导平台）')
    expect(viewSource).toContain(':clearable="true"')
    expect(apiSource).toContain('platform?: string')
    expect(apiSource).toContain('platform ? { platform } : {}')
  })

  it('两个接口使用独立的静态路由段，避免 Gin 通配冲突', () => {
    expect(apiSource).toContain('/admin/supplier-management/account-remark-sync/${accountID}')
    expect(apiSource).toContain('/admin/supplier-management/account-local-create/${accountID}')
  })
})
