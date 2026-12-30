import { mount, flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import FeedbackView from '../FeedbackView.vue'

const showSuccess = vi.fn()
const showError = vi.fn()
const getMock = vi.fn()
const postMock = vi.fn()

vi.mock('@/components/layout/AppLayout.vue', () => ({
  default: { template: '<div><slot /></div>' }
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({ showSuccess, showError })
}))

vi.mock('@/api/client', () => ({
  apiClient: {
    get: (...args: unknown[]) => getMock(...args),
    post: (...args: unknown[]) => postMock(...args)
  }
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ locale: ref('zh') })
}))

function mountView() {
  return mount(FeedbackView)
}

describe('FeedbackView 意见反馈页面', () => {
  beforeEach(() => {
    showSuccess.mockReset()
    showError.mockReset()
    getMock.mockReset()
    postMock.mockReset()
    getMock.mockResolvedValue({ data: [] })
    postMock.mockResolvedValue({ data: { id: 1 } })
  })

  it('渲染中文标题、分类按钮与空列表提示', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('意见反馈')
    expect(wrapper.text()).toContain('功能建议')
    expect(wrapper.text()).toContain('问题反馈')
    expect(wrapper.text()).toContain('体验优化')
    expect(wrapper.text()).toContain('还没有任何反馈')
    expect(getMock).toHaveBeenCalledWith('/feedback', { params: { scope: 'all' } })
  })

  it('默认展示全部反馈与提交用户名，并可切换到我的反馈', async () => {
    getMock.mockImplementation((_url: string, config?: { params?: { scope?: string } }) => {
      if (config?.params?.scope === 'mine') {
        return Promise.resolve({
          data: [
            {
              id: 1,
              user_id: 1,
              username: 'alice',
              category: 'suggestion',
              content: '我的建议',
              contact: 'me@example.com',
              status: 'pending',
              created_at: '2026-12-30T10:00:00Z'
            }
          ]
        })
      }
      return Promise.resolve({
        data: [
          {
            id: 2,
            user_id: 2,
            username: 'bob',
            category: 'bug',
            content: '别人的问题',
            contact: '',
            status: 'processing',
            created_at: '2026-12-30T09:00:00Z'
          },
          {
            id: 3,
            user_id: 3,
            username: '',
            category: 'other',
            content: '匿名建议',
            contact: '',
            status: 'pending',
            created_at: '2026-12-30T08:00:00Z'
          }
        ]
      })
    })

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('bob')
    expect(wrapper.text()).toContain('别人的问题')
    expect(wrapper.text()).toContain('匿名用户')
    expect(wrapper.text()).not.toContain('我的建议')

    const mineTab = wrapper.findAll('button[role="tab"]').find((button) => button.text() === '我的反馈')!
    await mineTab.trigger('click')
    await flushPromises()

    expect(getMock).toHaveBeenCalledWith('/feedback', { params: { scope: 'mine' } })
    expect(wrapper.text()).toContain('我的建议')
    expect(wrapper.text()).not.toContain('别人的问题')
  })

  it('提交 trimmed 内容后显示统一 Toast 并刷新列表', async () => {
    getMock.mockResolvedValueOnce({ data: [] }).mockResolvedValueOnce({
      data: [
        {
          id: 9,
          user_id: 1,
          category: 'bug',
          content: '模型偶尔超时',
          contact: 'user@example.com',
          status: 'pending',
          created_at: '2026-12-30T10:00:00Z'
        }
      ]
    })
    const wrapper = mountView()
    await flushPromises()

    const bugButton = wrapper.findAll('button').find((button) => button.text() === '问题反馈')!
    await bugButton.trigger('click')
    await wrapper.get('#feedback-content').setValue('  模型偶尔超时  ')
    await wrapper.get('#feedback-contact').setValue(' user@example.com ')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(postMock).toHaveBeenCalledWith('/feedback', {
      category: 'bug',
      content: '模型偶尔超时',
      contact: 'user@example.com'
    })
    expect(showSuccess).toHaveBeenCalledWith('反馈已提交，感谢你的支持')
    expect(wrapper.text()).toContain('模型偶尔超时')
    expect(wrapper.text()).toContain('待处理')
    expect(wrapper.get('#feedback-content').element.value).toBe('')
  })

  it('内容不足 5 字时禁止提交', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('#feedback-content').setValue('太短')
    const submitButton = wrapper.findAll('button').find((button) => button.text() === '提交反馈')!
    expect(submitButton.attributes('disabled')).toBeDefined()
    expect(postMock).not.toHaveBeenCalled()
  })
})
