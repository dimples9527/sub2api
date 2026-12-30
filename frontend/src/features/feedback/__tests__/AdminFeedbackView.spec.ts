import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import AdminFeedbackView from '../AdminFeedbackView.vue'

const showSuccess = vi.fn()
const showError = vi.fn()
const getMock = vi.fn()
const patchMock = vi.fn()

vi.mock('@/components/layout/AppLayout.vue', () => ({
  default: { template: '<div><slot /></div>' }
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({ showSuccess, showError })
}))

vi.mock('@/api/client', () => ({
  apiClient: {
    get: (...args: unknown[]) => getMock(...args),
    patch: (...args: unknown[]) => patchMock(...args)
  }
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ locale: ref('zh') })
}))

const sampleItems = [
  {
    id: 1,
    user_id: 7,
    username: 'alice',
    category: 'bug',
    content: '模型偶尔超时',
    contact: 'alice@example.com',
    status: 'pending',
    created_at: '2026-12-30T10:00:00Z'
  },
  {
    id: 2,
    user_id: 8,
    username: 'bob',
    category: 'suggestion',
    content: '希望支持更多模型',
    contact: '',
    status: 'resolved',
    created_at: '2026-12-30T09:00:00Z'
  }
]

function mountAdminView() {
  return mount(AdminFeedbackView)
}

describe('AdminFeedbackView 管理端意见反馈', () => {
  beforeEach(() => {
    showSuccess.mockReset()
    showError.mockReset()
    getMock.mockReset()
    patchMock.mockReset()
    getMock.mockResolvedValue({
      data: { items: sampleItems.map((item) => ({ ...item })), total: 2, page: 1, page_size: 20, pages: 1 }
    })
    patchMock.mockResolvedValue({ data: { id: 1, status: 'processing' } })
  })

  it('加载全部反馈列表并展示用户、分类与状态', async () => {
    const wrapper = mountAdminView()
    await flushPromises()

    expect(wrapper.text()).toContain('意见反馈管理')
    expect(wrapper.text()).toContain('共 2 条')
    expect(wrapper.text()).toContain('alice')
    expect(wrapper.text()).toContain('模型偶尔超时')
    expect(wrapper.text()).toContain('希望支持更多模型')
    expect(getMock).toHaveBeenCalledWith('/admin/feedback', {
      params: { status: '', category: '', keyword: '', page: 1, page_size: 20 }
    })
  })

  it('按状态筛选并查询', async () => {
    const wrapper = mountAdminView()
    await flushPromises()

    const selects = wrapper.findAll('select')
    await selects[0].setValue('pending')
    await flushPromises()

    expect(getMock).toHaveBeenLastCalledWith('/admin/feedback', {
      params: { status: 'pending', category: '', keyword: '', page: 1, page_size: 20 }
    })
  })

  it('通过状态下拉更新处理状态并显示统一 Toast', async () => {
    const wrapper = mountAdminView()
    await flushPromises()

    const statusSelects = wrapper.findAll('li select')
    await statusSelects[0].setValue('processing')
    await flushPromises()

    expect(patchMock).toHaveBeenCalledWith('/admin/feedback/1/status', { status: 'processing' })
    expect(showSuccess).toHaveBeenCalledWith('反馈状态已更新')
    expect(wrapper.text()).toContain('处理中')
  })

  it('更新失败时回滚下拉值并显示错误 Toast', async () => {
    patchMock.mockRejectedValueOnce({ response: { data: { message: '更新失败' } } })
    const wrapper = mountAdminView()
    await flushPromises()

    const statusSelect = wrapper.findAll('li select')[0]
    await statusSelect.setValue('resolved')
    await flushPromises()

    expect(showError).toHaveBeenCalled()
    expect((statusSelect.element as HTMLSelectElement).value).toBe('pending')
  })
})
