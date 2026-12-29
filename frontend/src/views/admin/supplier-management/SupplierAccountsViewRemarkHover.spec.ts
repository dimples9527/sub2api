import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const source = readFileSync(
  resolve(process.cwd(), 'src/views/admin/supplier-management/SupplierAccountsView.vue'),
  'utf8'
)

const script = source.match(/<script setup lang="ts">([\s\S]*?)<\/script>/)?.[1] || ''
const template = source.match(/<template>([\s\S]*?)\n<\/template>/)?.[1] || ''
const hoverHandler = script.match(/function openRemarkHover\([\s\S]*?\n\}/)?.[0] || ''
const closeHandler = script.match(/function scheduleCloseRemarkHover\([\s\S]*?\n\}/)?.[0] || ''

describe('供应商账号页备注悬浮显示', () => {
  it('本地账号列与本地账号状态列整格 hover 都能触发备注浮层', () => {
    expect(template).toContain('class="sp-local-account-hover-zone"')
    expect(template.match(/@mouseenter="openRemarkHover\(\$event, account\)"/g)?.length).toBe(2)
    expect(template.match(/@mouseleave="scheduleCloseRemarkHover"/g)?.length).toBe(2)
    const localAccountCell = template.match(/#cell-local_account_name[\s\S]*?#cell-upstream_cost/)?.[0] || ''
    expect(localAccountCell).toContain('class="sp-local-account-hover-zone"')
    const localStatusCell = template.match(/#cell-local_account_status[\s\S]*?#cell-local_account_last_test_status/)?.[0] || ''
    expect(localStatusCell).toContain('@mouseenter="openRemarkHover($event, account)"')
  })

  it('列内印章仍为两行截断，完整备注通过浮层展示且不再叠加原生 title', () => {
    const localStatusCell = template.match(/#cell-local_account_status[\s\S]*?#cell-local_account_last_test_status/)?.[0] || ''
    expect(localStatusCell).toContain('class="sp-account-remark"')
    expect(localStatusCell).not.toContain(':title="account.remark"')
    expect(source).toContain('-webkit-line-clamp: 2;')
    expect(template).toContain('{{ remarkHover.text }}')
    expect(template).not.toContain('sp-remark-hover-popover-label')
  })

  it('无备注不弹浮层；浮层经 Teleport 挂载并自动避让视口边缘', () => {
    expect(hoverHandler).toContain('if (!text)')
    expect(hoverHandler).toContain('getTooltipPosition(')
    expect(hoverHandler).toContain('remarkHover.visible = true')
    expect(template).toContain('<Teleport to="body">')
    expect(template).toContain('role="tooltip"')
    expect(template).toContain('local-account-remark-hover-')
  })

  it('指针移向浮层不闪断，滚动或卸载时立即关闭并清理定时器', () => {
    expect(closeHandler).toContain('120')
    expect(template).toContain('@mouseenter="clearRemarkHoverTimer"')
    expect(template).toContain('@mouseleave="closeRemarkHoverImmediate"')
    expect(script).toContain('window.addEventListener(\'scroll\', closeRemarkHoverImmediate, true)')
    expect(script).toContain('window.removeEventListener(\'scroll\', closeRemarkHoverImmediate, true)')
    expect(script).toContain('closeRemarkHoverImmediate()')
  })

  it('浮层使用明确色值兜底，不依赖 Teleport 后失效的 --sp-* 变量', () => {
    const popoverStyle = source.match(/\.sp-remark-hover-popover \{[\s\S]*?\n\}/)?.[0] || ''
    expect(popoverStyle).toContain('position: fixed;')
    expect(popoverStyle).toContain('border: 1px solid #c2410c;')
    expect(popoverStyle).toContain('border-radius: 0.125rem;')
    expect(popoverStyle).toContain('font-weight: 700;')
    expect(popoverStyle).toContain('white-space: pre-wrap;')
    expect(popoverStyle).not.toContain('var(--sp-')
  })
})
