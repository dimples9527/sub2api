import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import AppSidebar from './AppSidebar.vue'
import { useAppStore, useAuthStore } from '@/stores'
import type { User } from '@/types'

vi.mock('vue-i18n', () => ({
  createI18n: () => ({
    install: vi.fn(),
    global: {
      t: (key: string) => key,
      locale: { value: 'en' },
      setLocaleMessage: vi.fn(),
    },
  }),
  useI18n: () => ({
    t: (key: string) => key,
  }),
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ path: '/dashboard' }),
  useRouter: () => ({ push: vi.fn() }),
}))

vi.mock('@/api', () => ({
  adminAPI: {
    settings: {
      getSettings: vi.fn().mockResolvedValue({ custom_menu_items: [] }),
    },
    payment: {
      getConfig: vi.fn().mockResolvedValue({ data: { enabled: false } }),
    },
  },
}))

function makeUser(role: User['role']): User {
  return {
    id: role === 'admin' ? 1 : 2,
    username: role,
    email: `${role}@example.com`,
    role,
    balance: 0,
    concurrency: 0,
    status: 'active',
    allowed_groups: null,
    balance_notify_enabled: false,
    balance_notify_threshold: null,
    balance_notify_extra_emails: [],
    created_at: '2026-06-29T00:00:00Z',
    updated_at: '2026-06-29T00:00:00Z',
  }
}

function mountSidebar(role: User['role']) {
  const pinia = createPinia()
  setActivePinia(pinia)

  const authStore = useAuthStore()
  authStore.user = makeUser(role)
  authStore.token = 'test-token'

  const appStore = useAppStore()
  appStore.cachedPublicSettings = {
    backend_mode_enabled: false,
    custom_menu_items: [],
    channel_monitor_enabled: true,
    available_channels_enabled: true,
    payment_enabled: true,
    affiliate_enabled: true,
  } as typeof appStore.cachedPublicSettings

  return mount(AppSidebar, {
    global: {
      plugins: [pinia],
      stubs: {
        RouterLink: {
          props: ['to'],
          template: '<a :href="to"><slot /></a>',
        },
      },
    },
  })
}

describe('AppSidebar image generation visibility', () => {
  beforeEach(() => {
    Object.defineProperty(window, 'matchMedia', {
      configurable: true,
      value: vi.fn().mockImplementation((query: string) => ({
        matches: false,
        media: query,
        onchange: null,
        addListener: vi.fn(),
        removeListener: vi.fn(),
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
        dispatchEvent: vi.fn(),
      })),
    })
  })

  it('shows image generation for all users', () => {
    const wrapper = mountSidebar('user')

    expect(wrapper.find('a[href="/image"]').exists()).toBe(true)
  })

  it('keeps image generation visible for admins in the personal navigation', () => {
    const wrapper = mountSidebar('admin')

    expect(wrapper.find('a[href="/image"]').exists()).toBe(true)
  })

  it('shows the model square menu entry for regular users', () => {
    const wrapper = mountSidebar('user')

    expect(wrapper.find('a[href="/model-square"]').exists()).toBe(true)
  })

  it('keeps the model square menu entry visible for admins', () => {
    const wrapper = mountSidebar('admin')

    expect(wrapper.find('a[href="/model-square"]').exists()).toBe(true)
  })

  it('opens the model monitor entry as an external link for regular users', () => {
    const wrapper = mountSidebar('user')

    // public/ 下的静态页没有路由记录，必须是 <a target="_blank">，router-link 会 404
    const link = wrapper.find('a[href="/model-monitor-local.html"]')
    expect(link.exists()).toBe(true)
    expect(link.attributes('target')).toBe('_blank')
    expect(link.attributes('rel')).toContain('noopener')
  })

  it('also shows the model monitor entry in the admin personal section', () => {
    const wrapper = mountSidebar('admin')

    // 管理员走的是另一套菜单（管理区分组 + 「我的账户」区），个人区这个入口是「查看」用，
    // 与上方折叠的「模型监控」配置分组分工不同，两边都要有。
    const link = wrapper.find('a[href="/model-monitor-local.html"]')
    expect(link.exists()).toBe(true)
    expect(link.attributes('target')).toBe('_blank')
  })

  it('uses explicit supplier prefixes for supplier group and account entries', async () => {
    const wrapper = mountSidebar('admin')

    const supplierMenu = wrapper.findAll('button').find((button) => button.text().includes('供应商管理'))
    expect(supplierMenu).toBeDefined()

    await supplierMenu!.trigger('click')

    expect(wrapper.text()).toContain('上游分组映射与倍率')
    expect(wrapper.text()).toContain('上游账号与监控绑定')
    expect(wrapper.text()).toContain('上游成本分析')
    expect(wrapper.text()).toContain('供应商通知配置')
    expect(wrapper.text()).toContain('上游打码设置')
    expect(wrapper.text()).not.toContain('上游成本核对')
    expect(wrapper.text()).not.toContain('上游花费诊断')
    expect(wrapper.text()).not.toContain('账号监控项绑定')
    expect(wrapper.text()).not.toContain('供应商余额预警')
  })

  it('opens monitoring links and upstream ops in their separate menu groups', async () => {
    const wrapper = mountSidebar('admin')

    const supplierMenu = wrapper.findAll('button').find((button) => button.text().includes('供应商管理'))
    expect(supplierMenu).toBeDefined()

    await supplierMenu!.trigger('click')

    const externalLink = wrapper.find('a[href="https://ops.sunshinefastlink.top/"]')
    expect(externalLink.exists()).toBe(true)
    expect(externalLink.attributes('target')).toBe('_blank')
    expect(externalLink.attributes('rel')).toContain('noopener')
    expect(externalLink.text()).toContain('上游运维平台')

    const monitorMenu = wrapper.findAll('button').find((button) => button.text().includes('模型监控'))
    expect(monitorMenu).toBeDefined()
    await monitorMenu!.trigger('click')

    const localMonitorLink = wrapper.find('a[href="/model-monitor-local.html"]')
    expect(localMonitorLink.exists()).toBe(true)
    expect(localMonitorLink.attributes('target')).toBe('_blank')
    expect(localMonitorLink.attributes('rel')).toContain('noopener')
    expect(localMonitorLink.text()).toContain('监控看板')

    const overridesLink = wrapper.find('a[href="/admin/model-monitor/platform-overrides"]')
    expect(overridesLink.exists()).toBe(true)
    expect(overridesLink.text()).toContain('平台配置')
    expect(wrapper.find('a[href="/admin/model-monitor/custom-platforms"]').exists()).toBe(false)
    expect(wrapper.find('a[href="/admin/model-degradation/schedules"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/admin/model-degradation/scheduled-results"]').exists()).toBe(false)
    expect(wrapper.find('a[href="/admin/model-degradation/history-visibility"]').exists()).toBe(false)
  })
})
