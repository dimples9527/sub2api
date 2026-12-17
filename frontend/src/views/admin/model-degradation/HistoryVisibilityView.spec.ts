import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import HistoryVisibilityView from './HistoryVisibilityView.vue'

const { adminAPIMock, appStoreMock } = vi.hoisted(() => ({
  adminAPIMock: {
    groups: {
      getAllIncludingInactive: vi.fn(),
    },
    modelDegradation: {
      getModelDegradationHistoryVisibility: vi.fn(),
      setModelDegradationHistoryGroupHidden: vi.fn(),
      setModelDegradationHistoryHostHidden: vi.fn(),
    },
  },
  appStoreMock: {
    showError: vi.fn(),
    showSuccess: vi.fn(),
  },
}))

vi.mock('@/api/admin', () => ({
  adminAPI: adminAPIMock,
  default: adminAPIMock,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStoreMock,
}))

function createGroup(
  index: number,
  overrides: Partial<{ name: string; platform: string; status: string; rate_multiplier: number }> = {}
) {
  return {
    id: index,
    name: overrides.name ?? `group-${String(index).padStart(3, '0')}`,
    platform: overrides.platform ?? 'anthropic',
    status: overrides.status ?? 'active',
    rate_multiplier: overrides.rate_multiplier ?? 1,
    description: '',
  }
}

function createVisibility(overrides: Partial<{
  hidden_group_ids: number[]
  hidden_hosts: string[]
  hosts: Array<{ host: string; run_count: number }>
  groups: Array<{
    group_id: number
    run_count: number
    platform?: string
    rate_multiplier?: number
    names: Array<{ name: string; run_count: number; first_seen_at: string; last_seen_at: string }>
  }>
}> = {}) {
  return {
    hidden_group_ids: [],
    hidden_hosts: [],
    hosts: [],
    groups: [],
    ...overrides,
  }
}

function mountView(groups: ReturnType<typeof createGroup>[], visibility: ReturnType<typeof createVisibility>) {
  adminAPIMock.groups.getAllIncludingInactive.mockResolvedValue(groups)
  adminAPIMock.modelDegradation.getModelDegradationHistoryVisibility.mockResolvedValue(visibility)
  adminAPIMock.modelDegradation.setModelDegradationHistoryGroupHidden.mockResolvedValue({ hidden: true })
  adminAPIMock.modelDegradation.setModelDegradationHistoryHostHidden.mockResolvedValue({ hidden: true })

  return mount(HistoryVisibilityView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: {
          template:
            '<div><slot name="actions" /><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>',
        },
        DataTable: {
          props: ['data'],
          template:
            '<div>'
            + '<div v-for="row in data" :key="row.key" class="row">'
            + '<span class="row-title">{{ row.title }}</span>'
            + '<slot name="cell-hidden" :row="row" :value="row.hidden" />'
            + '</div>'
            + '</div>',
        },
        Pagination: {
          props: ['page', 'total', 'pageSize'],
          emits: ['update:page', 'update:pageSize'],
          template:
            '<div class="pagination" :data-total="total" :data-page="page" :data-page-size="pageSize">'
            + '<button class="next" @click="$emit(\'update:page\', page + 1)" /></div>',
        },
        SearchInput: {
          props: ['modelValue'],
          emits: ['update:modelValue'],
          template:
            '<input class="search" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
        },
        Select: { template: '<div />' },
        Toggle: {
          props: ['modelValue', 'disabled'],
          emits: ['update:modelValue'],
          template:
            '<button class="toggle" :data-checked="String(modelValue)" @click="$emit(\'update:modelValue\', !modelValue)" />',
        },
        EmptyState: { template: '<div />' },
      },
    },
  })
}

describe('HistoryVisibilityView 列表与开关', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('合并渲染分组与上游主机行并展示 KPI 统计', async () => {
    const wrapper = mountView(
      [createGroup(1), createGroup(2)],
      createVisibility({
        hidden_group_ids: [2],
        hidden_hosts: ['api.bar.com'],
        hosts: [
          { host: 'api.foo.com', run_count: 5 },
          { host: 'api.bar.com', run_count: 2 },
        ],
      })
    )
    await flushPromises()

    const rows = wrapper.findAll('.row')
    expect(rows.map((row) => row.find('.row-title').text())).toEqual([
      'group-001',
      'group-002',
      'api.foo.com',
      'api.bar.com',
    ])

    const kpis = wrapper.findAll('.hv-kpi-value').map((item) => item.text())
    expect(kpis).toEqual(['2', '1', '1'])

    const toggles = wrapper.findAll('.row .toggle')
    expect(toggles[0].attributes('data-checked')).toBe('true')
    expect(toggles[1].attributes('data-checked')).toBe('false')
    expect(toggles[3].attributes('data-checked')).toBe('false')
  })

  it('数据超过每页容量时只渲染当前页并支持翻页', async () => {
    const wrapper = mountView(
      Array.from({ length: 25 }, (_, index) => createGroup(index + 1)),
      createVisibility()
    )
    await flushPromises()

    expect(wrapper.findAll('.row')).toHaveLength(20)
    expect(wrapper.find('.row').text()).toContain('group-001')

    const pagination = wrapper.find('.pagination')
    expect(pagination.attributes('data-total')).toBe('25')

    await wrapper.find('.pagination .next').trigger('click')

    const rows = wrapper.findAll('.row')
    expect(rows).toHaveLength(5)
    expect(rows[0].text()).toContain('group-021')
  })

  it('切换分组开关时调用分组隐藏接口并提示成功', async () => {
    const wrapper = mountView([createGroup(11)], createVisibility())
    await flushPromises()

    await wrapper.find('.row .toggle').trigger('click')
    await flushPromises()

    expect(adminAPIMock.modelDegradation.setModelDegradationHistoryGroupHidden).toHaveBeenCalledWith(11, true)
    expect(appStoreMock.showSuccess).toHaveBeenCalled()
    expect(wrapper.find('.row .toggle').attributes('data-checked')).toBe('false')
  })

  it('切换上游主机开关时调用主机隐藏接口', async () => {
    const wrapper = mountView(
      [],
      createVisibility({ hosts: [{ host: 'api.foo.com', run_count: 3 }] })
    )
    await flushPromises()

    await wrapper.find('.row .toggle').trigger('click')
    await flushPromises()

    expect(adminAPIMock.modelDegradation.setModelDegradationHistoryHostHidden).toHaveBeenCalledWith('api.foo.com', true)
    expect(adminAPIMock.modelDegradation.setModelDegradationHistoryGroupHidden).not.toHaveBeenCalled()
  })

  it('保存失败时回滚开关状态并提示错误', async () => {
    adminAPIMock.modelDegradation.setModelDegradationHistoryGroupHidden.mockRejectedValueOnce(new Error('boom'))

    const wrapper = mountView([createGroup(7)], createVisibility())
    await flushPromises()

    await wrapper.find('.row .toggle').trigger('click')
    await flushPromises()

    expect(appStoreMock.showError).toHaveBeenCalledWith('boom')
    expect(wrapper.find('.row .toggle').attributes('data-checked')).toBe('true')
  })

  it('分组按平台分类展示，同平台按倍率升序排列', async () => {
    const wrapper = mountView(
      [
        createGroup(1, { name: 'openai-2x', platform: 'openai', rate_multiplier: 2 }),
        createGroup(2, { name: 'anthropic-1.5x', platform: 'anthropic', rate_multiplier: 1.5 }),
        createGroup(3, { name: 'openai-1x', platform: 'openai', rate_multiplier: 1 }),
      ],
      createVisibility()
    )
    await flushPromises()

    expect(wrapper.findAll('.row-title').map((item) => item.text())).toEqual([
      'anthropic-1.5x',
      'openai-1x',
      'openai-2x',
    ])
  })

  it('历史里出现过但分组列表中已不存在的分组仍补一行，并展示名称快照', async () => {
    const wrapper = mountView(
      [],
      createVisibility({
        groups: [
          {
            group_id: 180,
            run_count: 3,
            names: [{ name: '测试', run_count: 3, first_seen_at: '2026-12-01T00:00:00Z', last_seen_at: '2026-12-10T00:00:00Z' }],
          },
        ],
      })
    )
    await flushPromises()

    const rows = wrapper.findAll('.row')
    expect(rows).toHaveLength(1)
    expect(rows[0].find('.row-title').text()).toBe('测试')

    await rows[0].find('.toggle').trigger('click')
    await flushPromises()
    expect(adminAPIMock.modelDegradation.setModelDegradationHistoryGroupHidden).toHaveBeenCalledWith(180, true)
  })

  it('历史分组按名称匹配当前列表：匹配上的合并为现有分组，对不上的才是已删除', async () => {
    const wrapper = mountView(
      [createGroup(10, { name: '新名' })],
      createVisibility({
        groups: [
          {
            group_id: 180,
            run_count: 2,
            names: [
              { name: '旧名', run_count: 1, first_seen_at: '2026-12-01T00:00:00Z', last_seen_at: '2026-12-01T00:00:00Z' },
              { name: '新名', run_count: 1, first_seen_at: '2026-12-10T00:00:00Z', last_seen_at: '2026-12-10T00:00:00Z' },
            ],
          },
        ],
      })
    )
    await flushPromises()

    const rows = wrapper.findAll('.row')
    expect(rows).toHaveLength(1)
    expect(rows[0].find('.row-title').text()).toBe('新名')
  })

  it('状态标签筛选：点已删除只保留已删除分组行', async () => {
    const wrapper = mountView(
      [createGroup(1)],
      createVisibility({
        groups: [
          {
            group_id: 180,
            run_count: 1,
            names: [
              { name: '测试', run_count: 1, first_seen_at: '2026-12-01T00:00:00Z', last_seen_at: '2026-12-01T00:00:00Z' },
            ],
          },
        ],
      })
    )
    await flushPromises()
    expect(wrapper.findAll('.row-title').map((item) => item.text())).toEqual(['group-001', '测试'])

    const deletedTag = wrapper.findAll('.hv-status-tag').find((button) => button.text().includes('已删除'))
    expect(deletedTag).toBeTruthy()
    await deletedTag!.trigger('click')
    await flushPromises()

    expect(wrapper.findAll('.row-title').map((item) => item.text())).toEqual(['测试'])
  })

  it('关键词搜索只保留匹配的行', async () => {
    const wrapper = mountView(
      [createGroup(1), createGroup(2)],
      createVisibility({ hosts: [{ host: 'api.bar.com', run_count: 2 }] })
    )
    await flushPromises()

    await wrapper.find('.search').setValue('bar')
    await flushPromises()

    const rows = wrapper.findAll('.row')
    expect(rows).toHaveLength(1)
    expect(rows[0].text()).toContain('api.bar.com')
  })
})
