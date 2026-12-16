import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import AdminSectionTabs from './AdminSectionTabs.vue'

const tabs = [
  { label: '成本核对', to: '/admin/supplier-management/cost-reviews' },
  { label: '账号成本明细', to: '/admin/supplier-management/account-costs' },
]

function mountTabs(active: string) {
  return mount(AdminSectionTabs, {
    props: { tabs, active, ariaLabel: '成本分析视图切换' },
    global: {
      stubs: {
        RouterLink: {
          props: ['to'],
          template: '<a :href="to"><slot /></a>',
        },
      },
    },
  })
}

describe('AdminSectionTabs', () => {
  it('renders every merged page as a link and marks the active tab', () => {
    const wrapper = mountTabs('/admin/supplier-management/account-costs')

    expect(wrapper.get('nav').attributes('aria-label')).toBe('成本分析视图切换')
    expect(wrapper.findAll('a').map((link) => link.text())).toEqual(['成本核对', '账号成本明细'])

    const active = wrapper.get('a[href="/admin/supplier-management/account-costs"]')
    expect(active.attributes('aria-current')).toBe('page')
    expect(active.classes()).toContain('bg-primary-50')

    const inactive = wrapper.get('a[href="/admin/supplier-management/cost-reviews"]')
    expect(inactive.attributes('aria-current')).toBeUndefined()
  })
})
