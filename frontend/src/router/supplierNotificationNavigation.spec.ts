import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

describe('供应商余额预警导航', () => {
  it('registers both supplier notification routes and sidebar entries', () => {
    const routerSource = readFileSync(resolve(process.cwd(), 'src/router/index.ts'), 'utf8')
    const sidebarSource = readFileSync(resolve(process.cwd(), 'src/views/admin/supplier-management/navigation.ts'), 'utf8')
    const supplierTabsSource = readFileSync(
      resolve(process.cwd(), 'src/components/admin/supplier-management/supplierSectionTabs.ts'),
      'utf8'
    )

    expect(routerSource).toContain("path: '/admin/supplier-management/balance-alert'")
    expect(routerSource).toContain("path: '/admin/supplier-management/notifications'")
    expect(routerSource).toContain('SupplierBalanceAlertView.vue')
    expect(routerSource).toContain('SupplierNotificationView.vue')

    // 余额预警合并到供应商列表标签页，不再单独占侧边栏入口。
    expect(sidebarSource).not.toContain("/admin/supplier-management/balance-alert")
    expect(supplierTabsSource).toContain("to: '/admin/supplier-management/balance-alert'")
    expect(supplierTabsSource).toContain('余额预警')
    expect(sidebarSource).toContain("/admin/supplier-management/notifications")
    expect(sidebarSource).toContain("label: '供应商通知配置'")

    const cssSource = readFileSync(
      resolve(process.cwd(), 'src/components/admin/supplier-management/supplier-management.css'),
      'utf8'
    )
    expect(cssSource).toContain('.sp-button.primary')
    expect(cssSource).toContain('background: var(--sp-cyan, #3b82f6)')
    expect(cssSource).toContain('color: #fff')
  })
})
