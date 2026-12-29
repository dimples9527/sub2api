import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const source = readFileSync(
  resolve(process.cwd(), 'src/components/admin/supplier-management/SupplierProviderAccountsDialog.vue'),
  'utf8',
)

describe('供应商账号管理 · 上游账号弹窗', () => {
  it('复用 BaseDialog 且内容区不重复标题眉题', () => {
    expect(source).toContain("import BaseDialog from '@/components/common/BaseDialog.vue'")
    expect(source).toContain('title="上游账号与分组"')
    expect(source).not.toContain('sp-dialog-eyebrow')
    expect(source).not.toContain('sp-dialog-subtitle')
  })

  it('带供应商下拉筛选，打开时默认定位到点击行的供应商', () => {
    expect(source).toContain('selectedProviderId.value = props.providerId || 0')
    expect(source).toContain("{ value: 0, label: '全部供应商' }")
    expect(source).toContain('provider_id: selectedProviderId.value || undefined')
    expect(source).toContain('watch(selectedProviderId, () => {')
  })

  it('按供应商分节展示上游账号明细，包含密钥名、所属分组、状态倍率、本地账号与最近同步', () => {
    expect(source).toContain('const sections = computed')
    expect(source).toContain('mk-provider-cell')
    expect(source).toContain('上游密钥名')
    expect(source).toContain('所属分组')
    expect(source).toContain('状态 / 倍率')
    expect(source).toContain('本地账号')
    expect(source).toContain('最近同步')
    expect(source).toContain('account.name || account.upstream_account_key')
    expect(source).toContain('account.group_name')
    expect(source).toContain('account.local_account_name')
    expect(source).toContain('account.last_seen_at')
    expect(source).toContain('toggleSection(section.providerId)')
  })

  it('Teleport 到 body 后自带 --sp-* 变量兜底并覆盖页面级布局副作用', () => {
    expect(source).toContain('spa-dialog supplier-management-page')
    expect(source).toContain('--sp-panel: #ffffff;')
    expect(source).toContain('--sp-green: #16a34a;')
    expect(source).toContain('min-height: 0;')
    expect(source).toContain(':global(.dark) .spa-dialog.supplier-management-page')
  })

  it('同步密钥与错误反馈走统一 Toast，关闭按钮触发 close', () => {
    expect(source).toContain("syncProvider(selectedProviderId.value, 'accounts')")
    expect(source).toContain('appStore.showSuccess(')
    expect(source).toContain("appStore.showError(extractApiErrorMessage(err, '加载上游账号失败'))")
    expect(source).toContain("appStore.showError(extractApiErrorMessage(err, '同步上游密钥失败'))")
    expect(source).toContain("emit('close')")
  })
})
