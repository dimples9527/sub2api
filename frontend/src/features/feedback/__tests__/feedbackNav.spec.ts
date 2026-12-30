import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import AppSidebar from '@/components/layout/AppSidebar.vue'
import { useAppStore, useAuthStore } from '@/stores'
import type { User } from '@/types'

vi.mock('vue-i18n', () => ({
  createI18n: () => ({
    install: vi.fn(),
    global: { t: (key: string) => key, locale: { value: 'en' }, setLocaleMessage: vi.fn() },
  }),
  useI18n: () => ({ t: (key: string) => key }),
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ path: '/dashboard' }),
  useRouter: () => ({ push: vi.fn() }),
}))

vi.mock('@/api', () => ({
  adminAPI: {
    settings: { getSettings: vi.fn().mockResolvedValue({ custom_menu_items: [] }) },
    payment: { getConfig: vi.fn().mockResolvedValue({ data: { enabled: false } }) },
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
      stubs: { RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' } },
    },
  })
}

describe('意见反馈菜单接入', () => {
  beforeEach(() => {
    Object.defineProperty(window, 'matchMedia', {
      configurable: true,
      value: vi.fn().mockImplementation(() => ({
        matches: false,
        media: '',
        onchange: null,
        addListener: vi.fn(),
        removeListener: vi.fn(),
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
        dispatchEvent: vi.fn(),
      })),
    })
  })

  it('在用户端与管理员个人区均位于主题工坊和帮助文档之间', () => {
    for (const role of ['user', 'admin'] as const) {
      const wrapper = mountSidebar(role)
      const hrefs = wrapper.findAll('a').map((link) => link.attributes('href'))
      const themeIndex = hrefs.indexOf('/theme')
      const feedbackIndex = hrefs.indexOf('/feedback')
      const helpIndex = hrefs.indexOf('/help')

      expect(themeIndex).toBeGreaterThanOrEqual(0)
      expect(feedbackIndex).toBe(themeIndex + 1)
      expect(helpIndex).toBe(feedbackIndex + 1)
      expect(wrapper.find('a[href="/feedback"]').text()).toContain('nav.feedback')
    }
  })

  it('管理员菜单提供反馈处理入口', () => {
    const wrapper = mountSidebar('admin')
    const link = wrapper.find('a[href="/admin/feedback"]')

    expect(link.exists()).toBe(true)
    expect(link.text()).toContain('nav.feedback')
  })
})
