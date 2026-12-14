import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import CommunityGroupCta from '../CommunityGroupCta.vue'

function makeI18n(locale: 'zh' | 'en') {
  return createI18n({ legacy: false, locale, messages: { zh: {}, en: {} } })
}

function mountCta(options: { locale?: 'zh' | 'en'; collapsed?: boolean } = {}) {
  return mount(CommunityGroupCta, {
    props: { collapsed: options.collapsed ?? false },
    global: { plugins: [makeI18n(options.locale ?? 'zh')] }
  })
}

describe('CommunityGroupCta', () => {
  it('opens the QQ group invite in a new tab with safe rel', () => {
    const wrapper = mountCta()
    const link = wrapper.get('a')

    expect(link.attributes('href')).toBe('https://qm.qq.com/q/OcDy9wcViY')
    expect(link.attributes('target')).toBe('_blank')
    expect(link.attributes('rel')).toBe('noopener noreferrer')
  })

  it('renders Chinese copy when locale is zh', () => {
    const wrapper = mountCta({ locale: 'zh' })

    expect(wrapper.get('.community-cta-title').text()).toBe('加入交流群')
    expect(wrapper.get('.community-cta-sub').text()).toBe('codex · gpt · claude')
    expect(wrapper.get('a').attributes('aria-label')).toBe('加入交流群 · codex · gpt · claude')
  })

  it('renders English copy when locale is en', () => {
    const wrapper = mountCta({ locale: 'en' })

    expect(wrapper.get('.community-cta-title').text()).toBe('Join Community')
    expect(wrapper.get('a').attributes('aria-label')).toBe('Join Community · codex · gpt · claude')
  })

  it('keeps only the icon when the sidebar is collapsed', () => {
    const wrapper = mountCta({ collapsed: true })
    const link = wrapper.get('a')

    expect(link.classes()).toContain('community-cta-collapsed')
    expect(wrapper.get('.community-cta-text').attributes('aria-hidden')).toBe('true')
    expect(link.attributes('title')).toBe('加入交流群 · codex · gpt · claude')
  })

  it('does not set a redundant title when expanded', () => {
    const wrapper = mountCta({ collapsed: false })

    expect(wrapper.get('a').attributes('title')).toBeUndefined()
    expect(wrapper.get('.community-cta-text').attributes('aria-hidden')).toBe('false')
  })
})
