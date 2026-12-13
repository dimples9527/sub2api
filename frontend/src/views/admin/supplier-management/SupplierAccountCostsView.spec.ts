import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import SupplierAccountCostsView from './SupplierAccountCostsView.vue'

const mocks = vi.hoisted(() => ({
  listCosts: vi.fn(),
  listAlerts: vi.fn(),
  listProviders: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
  getAlertSettings: vi.fn(),
  updateAlertSettings: vi.fn(),
  listOverrides: vi.fn(),
  upsertOverride: vi.fn(),
  deleteOverride: vi.fn(),
}))

vi.mock('@/api/admin/supplierAccountCost', () => ({
  listAccountCosts: mocks.listCosts,
  listAccountCostAlerts: mocks.listAlerts,
  getAccountCostAlertSettings: mocks.getAlertSettings,
  updateAccountCostAlertSettings: mocks.updateAlertSettings,
  listAccountCostAlertOverrides: mocks.listOverrides,
  upsertAccountCostAlertOverride: mocks.upsertOverride,
  deleteAccountCostAlertOverride: mocks.deleteOverride,
}))

// 只给 listSupplierAccounts 会让 @/api/admin/index.ts 里的 supplierProviderDataAPI 变成
// undefined（同 supplierProviders 那次的坑），必须连聚合对象一起给出。
vi.mock('@/api/admin/supplierProviderData', () => {
  const listSupplierAccounts = vi.fn().mockResolvedValue({ items: [], total: 0 })
  const api = { listSupplierAccounts }
  return {
    listSupplierAccounts,
    supplierProviderDataAPI: api,
    default: api,
  }
})

vi.mock('@/api/admin/supplierProviders', () => ({
  list: mocks.listProviders,
  supplierProvidersAPI: { list: mocks.listProviders },
  default: { list: mocks.listProviders },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError: mocks.showError, showSuccess: mocks.showSuccess }),
}))

function toDateValue(date: Date) {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

const costRow = {
  stat_date: '2026-12-12',
  provider_id: 3,
  provider_name: '示例供应商',
  account_id: 101,
  account_name: 'sk-pro-001',
  upstream_account_key: '771',
  upstream_cost: 3.865305,
  local_cost: 0,
  // 收益 = 本地 - 上游 = -3.865305（倒亏）
  profit: -3.865305,
  has_active_alert: true,
  row_key: '101-2026-12-12',
}

const alertRow = {
  id: 9,
  provider_id: 3,
  provider_name: '示例供应商',
  account_id: 101,
  account_name: 'sk-pro-001',
  upstream_key: '771',
  event_type: 'account_cost_overrun',
  status: 'active',
  stat_date: '2026-12-12',
  upstream_cost: 3.865305,
  local_cost: 0,
  overrun_amount: 3.865305,
  threshold: 2,
  observed_at: '2026-12-12T10:00:00Z',
  resolved_at: null,
  last_seen_at: '2026-12-12T10:00:00Z',
}

function mountView() {
  return mount(SupplierAccountCostsView, {
    global: {
      stubs: {
        SupplierModuleLayout: { template: '<div><slot /></div>' },
        BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' },
        Select: { props: ['modelValue', 'options'], template: '<div />' },
        Input: {
          props: ['modelValue', 'type', 'label'],
          emits: ['update:modelValue', 'keyup', 'change'],
          template: '<input :value="modelValue" />',
        },
        Toggle: { props: ['modelValue'], template: '<button />' },
        Pagination: { template: '<div />' },
        DataTable: {
          props: ['data', 'columns', 'loading', 'rowKey'],
          template: `<div>
            <div v-for="row in data" :key="row.id || row.row_key">
              <slot name="cell-stat_date" :row="row" />
              <slot name="cell-observed_at" :row="row" />
              <slot name="cell-account_name" :row="row" />
              <slot name="cell-upstream_cost" :row="row" />
              <slot name="cell-local_cost" :row="row" />
              <slot name="cell-profit" :row="row" />
              <slot name="cell-alert" :row="row" />
              <slot name="cell-event_type" :row="row" />
              <slot name="cell-status" :row="row" />
              <slot name="cell-overrun_amount" :row="row" />
              <slot name="cell-threshold" :row="row" />
            </div>
          </div>`,
        },
      },
    },
  })
}

describe('SupplierAccountCostsView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    // 每个用例从桌面视口开始：窄屏用例会临时改成 375，靠这里复位，避免串用例。
    Object.defineProperty(window, 'innerWidth', { configurable: true, writable: true, value: 1024 })
    mocks.listProviders.mockResolvedValue({ items: [{ id: 3, name: '示例供应商' }], total: 1 })
    mocks.listCosts.mockResolvedValue({
      items: [costRow],
      total: 1,
      page: 1,
      page_size: 20,
      summary: { upstream_cost: 3.865305, local_cost: 0, profit: -3.865305, loss_alert_days: 1, account_count: 1 },
    })
    mocks.listAlerts.mockResolvedValue({ items: [alertRow], total: 1, page: 1, page_size: 10 })
    mocks.getAlertSettings.mockResolvedValue({ amount: 1 })
    mocks.updateAlertSettings.mockImplementation(async (amount: number) => ({ amount }))
    mocks.listOverrides.mockResolvedValue([])
    mocks.upsertOverride.mockImplementation(async (accountID: number, amount: number) => ({
      account_id: accountID,
      account_name: 'sk-pro-001',
      upstream_account_key: '771',
      provider_id: 3,
      provider_name: '示例供应商',
      amount,
    }))
    mocks.deleteOverride.mockResolvedValue(undefined)
  })

  it('默认按最近 7 天拉取成本与事件，并渲染汇总和超额状态', async () => {
    const wrapper = mountView()
    await flushPromises()

    const today = toDateValue(new Date())
    const sevenDaysAgo = toDateValue(new Date(Date.now() - 6 * 24 * 60 * 60 * 1000))

    expect(mocks.listCosts).toHaveBeenCalledWith(expect.objectContaining({
      start_date: sevenDaysAgo,
      end_date: today,
      page: 1,
      page_size: 20,
    }))
    expect(mocks.listAlerts).toHaveBeenCalledWith(expect.objectContaining({
      start_date: sevenDaysAgo,
      end_date: today,
    }))

    // 汇总取接口返回值，不是前端累加当前页：跨页时前端无法算出真实合计。
    expect(wrapper.text()).toContain('3.87')
    // 收益为负 → 带减号展示
    expect(wrapper.text()).toContain('-¥3.87')

    // 有 active 事件的行必须优先显示「超额中」，而不是按差额大小猜。
    expect(wrapper.text()).toContain('亏损预警')
    expect(wrapper.text()).toContain('sk-pro-001')
    expect(wrapper.text()).toContain('771')

    wrapper.unmount()
  })

  it('按筛选条件重新请求并回到第一页', async () => {
    const wrapper = mountView()
    await flushPromises()

    const filters = wrapper.vm as unknown as { filters: { onlyOverrun: boolean }, applyFilters: () => void }
    filters.filters.onlyOverrun = true
    filters.applyFilters()
    await flushPromises()

    expect(mocks.listCosts).toHaveBeenLastCalledWith(expect.objectContaining({
      only_overrun: true,
      page: 1,
    }))

    wrapper.unmount()
  })

  it('排序变化会带 sort_by / sort_order 重新请求并回到第一页', async () => {
    const wrapper = mountView()
    await flushPromises()

    const vm = wrapper.vm as unknown as { handleCostSort: (key: string, order: 'asc' | 'desc') => void }
    vm.handleCostSort('profit', 'desc')
    await flushPromises()

    expect(mocks.listCosts).toHaveBeenLastCalledWith(expect.objectContaining({
      sort_by: 'profit',
      sort_order: 'desc',
      page: 1,
    }))

    wrapper.unmount()
  })

  it('窄屏渲染卡片列表而不是横向表格', async () => {
    Object.defineProperty(window, 'innerWidth', { configurable: true, writable: true, value: 375 })
    const wrapper = mountView()
    await flushPromises()

    // 卡片一条一行：表格在 375px 上要横滑才能看到差额，扫读容易串行。
    const cards = wrapper.findAll('[data-test="cost-card"]')
    expect(cards).toHaveLength(1)
    expect(cards[0].text()).toContain('sk-pro-001')
    expect(cards[0].text()).toContain('亏损预警')
    expect(cards[0].text()).toContain('-¥3.87')
    // 窄屏下排序改由下拉承担，因此下拉必须存在。
    expect(wrapper.find('.cost-mobile-sort').exists()).toBe(true)

    wrapper.unmount()
  })

  it('预警阈值弹窗加载默认值并可保存账号覆盖', async () => {
    const wrapper = mountView()
    await flushPromises()

    type Vm = {
      openAlertSettings: () => Promise<void>
      alertSettingsAmount: string
      overrideAccountID: string | number
      overrideAmount: string
      addOverride: () => Promise<void>
    }
    const vm = wrapper.vm as unknown as Vm

    await vm.openAlertSettings()
    await flushPromises()

    expect(mocks.getAlertSettings).toHaveBeenCalled()
    expect(mocks.listOverrides).toHaveBeenCalled()
    // 全局默认阈值回填为后端返回的 1。
    expect(vm.alertSettingsAmount).toBe('1')

    vm.overrideAccountID = 101
    vm.overrideAmount = '2.5'
    await vm.addOverride()
    await flushPromises()

    expect(mocks.upsertOverride).toHaveBeenCalledWith(101, 2.5)
    expect(mocks.showSuccess).toHaveBeenCalledWith('账号阈值覆盖已保存')

    wrapper.unmount()
  })

  it('筛选区域可以折叠与展开', async () => {
    const wrapper = mountView()
    await flushPromises()

    const toggle = wrapper.get('[data-test="account-cost-filter-toggle"]')
    const panel = wrapper.get('.account-cost-filters')

    // 桌面默认展开：条件应当一屏可见，不需要多点一次。
    expect(panel.attributes('style') ?? '').not.toContain('display: none')
    expect(toggle.attributes('aria-expanded')).toBe('true')

    await toggle.trigger('click')
    // v-show 的可见性直接看 inline display：jsdom 没有布局，isVisible() 在这里不可靠。
    expect(panel.attributes('style') ?? '').toContain('display: none')
    expect(toggle.attributes('aria-expanded')).toBe('false')

    await toggle.trigger('click')
    expect(panel.attributes('style') ?? '').not.toContain('display: none')
    expect(toggle.attributes('aria-expanded')).toBe('true')

    wrapper.unmount()
  })
})
