import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h } from 'vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import SupplierAccountsView from './SupplierAccountsView.vue'

const supplierAccountMocks = vi.hoisted(() => ({
  listProviders: vi.fn(),
  listGroups: vi.fn(),
  listProxies: vi.fn(),
  listAccounts: vi.fn(),
  listCustomPlatforms: vi.fn(),
  listAccountRateGuardUnbindLogs: vi.fn(),
  listAutomationTasks: vi.fn(),
  listAccountHealthRecords: vi.fn(),
  getAccountById: vi.fn(),
  getAvailableModels: vi.fn(),
  duplicate: vi.fn(),
  setSchedulable: vi.fn(),
  updateAccount: vi.fn(),
  routerPush: vi.fn(),
  windowOpen: vi.fn(),
  getCostAlertSettings: vi.fn(),
  listCostAlertOverrides: vi.fn(),
  listAccountCostAttribution: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: {
      getById: supplierAccountMocks.getAccountById,
      getAvailableModels: supplierAccountMocks.getAvailableModels,
      duplicate: supplierAccountMocks.duplicate,
      setSchedulable: supplierAccountMocks.setSchedulable,
      update: supplierAccountMocks.updateAccount,
    },
    groups: {
      getAll: supplierAccountMocks.listGroups,
    },
    proxies: {
      getAll: supplierAccountMocks.listProxies,
    },
  },
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({
    push: supplierAccountMocks.routerPush,
  }),
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError: supplierAccountMocks.showError,
    showSuccess: supplierAccountMocks.showSuccess,
  }),
}))

vi.mock('@/api/admin/supplierProviders', () => ({
  default: {
    list: supplierAccountMocks.listProviders,
  },
}))

vi.mock('@/api/admin/supplierAccountCost', () => ({
  getAccountCostAlertSettings: supplierAccountMocks.getCostAlertSettings,
  listAccountCostAlertOverrides: supplierAccountMocks.listCostAlertOverrides,
  listAccountCostAttribution: supplierAccountMocks.listAccountCostAttribution,
}))

vi.mock('@/api/admin/customPlatforms', () => ({
  customPlatformsAPI: {
    list: supplierAccountMocks.listCustomPlatforms,
  },
  default: {
    list: supplierAccountMocks.listCustomPlatforms,
  },
}))

vi.mock('@/api/admin/supplierAutomation', () => ({
  listAccountRateGuardUnbindLogs: supplierAccountMocks.listAccountRateGuardUnbindLogs,
  listTasks: supplierAccountMocks.listAutomationTasks,
}))

vi.mock('@/api/admin/supplierAccountHealth', () => ({
  listSupplierAccountHealthRecords: supplierAccountMocks.listAccountHealthRecords,
}))

vi.mock('@/api/admin/supplierProviderData', async importOriginal => {
  const actual = await importOriginal<typeof import('@/api/admin/supplierProviderData')>()
  return {
    ...actual,
    listSupplierAccounts: supplierAccountMocks.listAccounts,
    default: {
      ...actual.default,
      listSupplierAccounts: supplierAccountMocks.listAccounts,
    },
  }
})

const currentDir = dirname(fileURLToPath(import.meta.url))

const groupsSource = readFileSync(resolve(currentDir, 'SupplierGroupsView.vue'), 'utf-8')
const accountsSource = readFileSync(resolve(currentDir, 'SupplierAccountsView.vue'), 'utf-8')
const supplierProviderDataSource = readFileSync(
  resolve(currentDir, '../../../api/admin/supplierProviderData.ts'),
  'utf-8'
)

const runtimeCellKeys = [
  'provider_name',
  'upstream_account_key',
  'rate_multiplier',
  'local_account_name',
  'upstream_cost',
  'local_account_priority',
  'group_name',
  'local_account_status',
  'local_account_last_test_status',
  'local_account_last_tested_at',
  'actions',
]

const DataTableStub = defineComponent({
  props: {
    data: {
      type: Array,
      default: () => [],
    },
    columns: {
      type: Array,
      default: () => [],
    },
  },
  emits: ['row-click', 'sort'],
  setup(props, { emit, slots }) {
    return () => h('div', { class: 'data-table-stub' }, props.data.flatMap((row, index) => [
      h('button', {
        class: 'account-row-trigger',
        type: 'button',
        onClick: () => emit('row-click', row),
      }, `账号行 ${index + 1}`),
      ...runtimeCellKeys.map(key => h(
        'div',
        { class: `runtime-cell runtime-cell-${key}`, 'data-row-index': index },
        slots[`cell-${key}`]?.({ row })
      )),
    ]))
  },
})

const SupplierDrawerStub = defineComponent({
  props: {
    show: Boolean,
    title: String,
  },
  setup(props, { slots }) {
    return () => props.show
      ? h('aside', { class: 'supplier-drawer-stub' }, [
          h('h2', props.title),
          slots.default?.(),
        ])
      : null
  },
})

const BaseDialogStub = defineComponent({
  props: {
    show: Boolean,
    title: String,
  },
  emits: ['close'],
  setup(props, { slots }) {
    return () => props.show
      ? h('section', { class: 'base-dialog-stub' }, [
          h('h2', props.title),
          slots.default?.(),
          slots.footer?.(),
        ])
      : null
  },
})

const ConfirmDialogStub = defineComponent({
  props: {
    show: Boolean,
    title: String,
    message: String,
    confirmText: String,
    cancelText: String,
  },
  emits: ['confirm', 'cancel'],
  setup(props, { emit }) {
    return () => props.show
      ? h('section', { class: 'confirm-dialog-stub' }, [
          h('h2', props.title),
          h('p', props.message),
          h('button', {
            type: 'button',
            onClick: () => emit('cancel'),
          }, props.cancelText || '取消'),
          h('button', {
            type: 'button',
            onClick: () => emit('confirm'),
          }, props.confirmText || '确认'),
        ])
      : null
  },
})

const AccountTestModalStub = defineComponent({
  props: {
    show: Boolean,
    account: {
      type: Object,
      default: null,
    },
  },
  emits: ['close', 'test-result'],
  setup(props) {
    return () => props.show
      ? h('section', { class: 'account-test-modal-stub' }, String(props.account?.name || ''))
      : null
  },
})

const EditAccountModalStub = defineComponent({
  props: {
    show: Boolean,
    account: {
      type: Object,
      default: null,
    },
  },
  emits: ['close', 'updated'],
  setup(props) {
    return () => props.show
      ? h('section', { class: 'edit-account-modal-stub' }, String(props.account?.name || ''))
      : null
  },
})

const SupplierModuleLayoutStub = defineComponent({
  setup(_props, { slots }) {
    return () => h('main', slots.default?.())
  },
})

const InputStub = defineComponent({
  inheritAttrs: false,
  // 支持 v-model 与 enter/blur：行内编辑（如账号优先级）要靠它们才能真正驱动业务逻辑，
  // 只渲染裸 input 会让「编辑能保存」这类断言变成空转。
  props: {
    modelValue: {
      type: [String, Number],
      default: undefined,
    },
  },
  emits: ['update:modelValue', 'enter', 'blur'],
  setup(props, { attrs, emit }) {
    return () =>
      h('input', {
        ...attrs,
        type: (attrs.type as string) ?? 'text',
        value: props.modelValue ?? '',
        onInput: (event: Event) => emit('update:modelValue', (event.target as HTMLInputElement).value),
        onBlur: (event: Event) => emit('blur', event),
        onKeyup: (event: KeyboardEvent) => {
          if (event.key === 'Enter') emit('enter', event)
        },
      })
  },
})

const SelectStub = defineComponent({
  inheritAttrs: false,
  props: {
    modelValue: {
      type: [String, Number, Boolean],
      default: undefined,
    },
    options: {
      type: Array,
      default: () => [],
    },
  },
  emits: ['update:modelValue'],
  setup(props, { attrs, emit }) {
    return () => h('button', {
      ...attrs,
      class: ['select-trigger', attrs.class],
      type: 'button',
      'aria-label': 'Select option',
      'data-option-labels': props.options.map(option => option.label).join('|'),
      onClick: () => {
        const nextOption = props.options.find(option => (
          option.value !== props.modelValue && option.value !== '' && option.value !== 0
        ))
        if (nextOption) emit('update:modelValue', nextOption.value)
      },
    }, '筛选控件')
  },
})

const PaginationStub = defineComponent({
  setup() {
    return () => h('div')
  },
})

const GroupBadgeStub = defineComponent({
  props: {
    name: { type: String, required: true },
    platform: { type: String, default: '' },
    rateMultiplier: { type: Number, default: undefined },
  },
  setup(props) {
    return () => h('span', {
      class: [
        'group-badge-stub',
        props.platform === 'openai' ? 'text-green-700' : '',
        props.platform === 'anthropic' ? 'text-orange-700' : '',
      ],
    }, `${props.name} ${props.rateMultiplier}x`)
  },
})

const guardFreshCheckedAt = new Date(Date.now() - 2 * 60 * 1000).toISOString()
const guardStaleCheckedAt = new Date(Date.now() - 45 * 60 * 1000).toISOString()

const testAccounts = [
  {
    id: 1,
    provider_id: 11,
    provider_name: '供应商 A',
    upstream_account_key: 'key-a',
    name: '上游账号 A',
    status: 'active',
    group_key: 'group-a',
    group_name: '分组 A',
    platform: 'openai',
    local_account_platform: 'anthropic',
    local_account_type: 'apikey',
    rate_multiplier: 1.23456,
    upstream_cost: 3.865305,
    local_cost: 0,
    subscription_real_cost: 1.5,
    binding_groups: [
      {
        id: 201,
        name: 'OpenAI 专线',
        platform: 'openai',
        rate_multiplier: 1.5,
        subscription_type: 'standard',
      },
      {
        id: 202,
        name: 'Claude 订阅',
        platform: 'anthropic',
        rate_multiplier: 2,
        subscription_type: 'subscription',
      },
    ],
    raw_status: 'active',
    active: true,
    last_seen_at: '2026-07-22T01:00:00Z',
    local_account_match_status: 'matched',
    local_account_match_count: 1,
    local_account_id: 101,
    local_account_name: '本地账号 A',
    local_account_priority: 0,
    local_account_status: 'active',
    local_account_schedulable: false,
    local_account_last_test_status: 'success',
    local_account_last_tested_at: '2026-07-22T02:00:00Z',
    local_account_last_test_error: '',
    local_account_health_guard_last_checked_at: guardFreshCheckedAt,
    local_account_health_guard_failure_count: 0,
    local_account_health_guard_healthy_count: 2,
    supplier_current_balance: 0,
    supplier_today_cost: 0,
  },
  {
    id: 2,
    provider_id: 11,
    provider_name: '供应商 A',
    upstream_account_key: 'key-b',
    name: '上游账号 B',
    status: 'active',
    group_key: 'group-a',
    group_name: '分组 A',
    rate_multiplier: 1,
    binding_groups: [],
    raw_status: 'active',
    active: true,
    last_seen_at: '2026-07-22T01:00:00Z',
    local_account_match_status: 'unmatched',
    local_account_match_count: 0,
    local_account_name: '不应展示的本地账号',
    local_account_priority: 99,
    local_account_schedulable: true,
    supplier_current_balance: 12.34,
    supplier_today_cost: 1.23,
  },
  {
    id: 3,
    provider_id: 11,
    provider_name: '供应商 A',
    upstream_account_key: 'key-c',
    name: '上游账号 C',
    status: 'active',
    group_key: 'group-a',
    group_name: '分组 A',
    rate_multiplier: 1,
    binding_groups: [],
    raw_status: 'active',
    active: true,
    last_seen_at: '2026-07-22T01:00:00Z',
    local_account_match_status: 'conflict',
    local_account_match_count: 2,
    supplier_current_balance: 12.34,
    supplier_today_cost: 1.23,
  },
  {
    id: 4,
    provider_id: 11,
    provider_name: '供应商 A',
    upstream_account_key: 'key-d',
    name: '上游账号 D',
    status: 'active',
    group_key: 'group-a',
    group_name: '分组 A',
    rate_multiplier: 1,
    binding_groups: [],
    raw_status: 'active',
    active: true,
    last_seen_at: '2026-07-22T01:00:00Z',
    local_account_match_status: 'unexpected',
    local_account_match_count: 0,
    local_account_name: '异常状态不应展示',
    local_account_priority: 88,
    supplier_current_balance: 12.34,
    supplier_today_cost: 1.23,
  },
  {
    id: 5,
    provider_id: 12,
    provider_name: '供应商 B',
    upstream_account_key: 'key-e',
    name: '上游账号 E',
    status: 'active',
    group_key: 'group-b',
    group_name: '分组 B',
    local_account_platform: 'anthropic',
    rate_multiplier: 1.5,
    binding_groups: [],
    raw_status: 'active',
    active: true,
    last_seen_at: '2026-07-22T01:00:00Z',
    local_account_match_status: 'matched',
    local_account_match_count: 1,
    local_account_id: 105,
    local_account_name: '本地账号 E',
    local_account_priority: 10,
    local_account_status: 'error',
    local_account_schedulable: true,
    local_account_last_test_status: 'failed',
    local_account_last_tested_at: '2026-07-22T03:00:00Z',
    local_account_last_test_error: '上游鉴权失败：invalid key',
    local_account_health_guard_last_checked_at: guardStaleCheckedAt,
    local_account_health_guard_failure_count: 4,
    supplier_current_balance: 20,
    supplier_today_cost: 2,
  },
]

async function mountSupplierAccounts() {
  const wrapper = mount(SupplierAccountsView, {
    global: {
      stubs: {
        SupplierModuleLayout: SupplierModuleLayoutStub,
        SupplierDrawer: SupplierDrawerStub,
        BaseDialog: BaseDialogStub,
        ConfirmDialog: ConfirmDialogStub,
        AccountTestModal: AccountTestModalStub,
        EditAccountModal: EditAccountModalStub,
        DataTable: DataTableStub,
        Input: InputStub,
        Select: SelectStub,
        Pagination: PaginationStub,
        GroupBadge: GroupBadgeStub,
      },
    },
  })
  await flushPromises()
  return wrapper
}

describe('supplier local data views component usage', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.spyOn(window, 'open').mockImplementation(supplierAccountMocks.windowOpen as never)
    // 预警阈值默认关闭：避免既有断言因亏损色变化而受影响，需测标红的用例单独覆盖。
    supplierAccountMocks.getCostAlertSettings.mockResolvedValue({ amount: 0 })
    supplierAccountMocks.listCostAlertOverrides.mockResolvedValue([])
    supplierAccountMocks.listAccountCostAttribution.mockResolvedValue({
      date: '2026-12-15',
      items: [
        {
          stat_date: '2026-12-15',
          provider_id: 11,
          provider_name: '供应商 A',
          account_id: 1,
          account_name: '上游账号 A',
          upstream_account_key: 'key-a',
          local_account_id: 101,
          local_account_name: '本地账号 A',
          local_account_schedulable: false,
          upstream_cost: 3.865305,
          upstream_rate: 0.3,
          usage_cost: 0,
          expected_cost: 0,
          extra_cost: 3.865305,
          standard_cost: 0,
          revenue: 0,
          requests: 0,
          health_test_count: 12,
          health_failed_count: 0,
          health_models: 'gemini-4-neon',
          reason_code: 'idle_health_tests',
        },
      ],
      summary: {
        upstream_cost: 3.865305,
        expected_cost: 0,
        usage_cost: 0,
        extra_cost: 3.865305,
        total_accounts: 1,
        abnormal_account_count: 1,
        idle_account_count: 1,
        health_test_count: 12,
      },
    })
    supplierAccountMocks.listProviders.mockResolvedValue({ items: [] })
    supplierAccountMocks.listCustomPlatforms.mockResolvedValue([])
    supplierAccountMocks.listAccountRateGuardUnbindLogs.mockResolvedValue({
      items: [],
      total: 0,
      page: 1,
      page_size: 1,
      pending_count: 0,
    })
    supplierAccountMocks.listAutomationTasks.mockResolvedValue([
      { task_code: 'supplier_data_sync', cron_expression: '@every 900s' },
      { task_code: 'supplier_account_health_guard', cron_expression: '@every 600s' },
    ])
    supplierAccountMocks.listGroups.mockResolvedValue([
      { id: 201, name: '本地分组 A', platform: 'openai' },
      { id: 202, name: '本地分组 B', platform: 'anthropic' },
    ])
    supplierAccountMocks.listProxies.mockResolvedValue([])
    supplierAccountMocks.listAccounts.mockResolvedValue({
      items: testAccounts,
      total: testAccounts.length,
      page: 1,
      page_size: 20,
    })
    supplierAccountMocks.getAccountById.mockResolvedValue({
      id: 101,
      name: '本地账号 A',
      platform: 'openai',
      status: 'active',
    })
    supplierAccountMocks.getAvailableModels.mockResolvedValue([])
    supplierAccountMocks.listAccountHealthRecords.mockResolvedValue({ items: [], limit: 20 })
    supplierAccountMocks.duplicate.mockResolvedValue({ id: 1001, name: '本地账号 A (Copy)' })
    supplierAccountMocks.setSchedulable.mockImplementation(async (_id, schedulable) => ({
      schedulable,
    }))
  })

  it('renders matching states, false, and zero values from API data', async () => {
    const wrapper = await mountSupplierAccounts()

    expect(wrapper.get('.runtime-cell-local_account_name[data-row-index="0"]').text())
      .toContain('本地账号 A')
    expect(wrapper.get('.runtime-cell-local_account_priority[data-row-index="0"]').text()).toContain('0')
    expect(wrapper.get('.runtime-cell-local_account_priority[data-row-index="0"] button[aria-label="是否调度"]').attributes('title'))
      .toBe('当前不参与调度，点击启用')
    expect(wrapper.get('.runtime-cell-rate_multiplier[data-row-index="0"]').text())
      .toContain('× 1.23456')

    expect(wrapper.get('.runtime-cell-local_account_name[data-row-index="1"]').text()).toBe('未匹配')
    expect(wrapper.get('.runtime-cell-local_account_priority[data-row-index="1"]').text()).toContain('—')
    expect(wrapper.find('.runtime-cell-local_account_priority[data-row-index="1"] button[aria-label="是否调度"]').exists())
      .toBe(false)

    expect(wrapper.get('.runtime-cell-local_account_name[data-row-index="2"]').text())
      .toBe('匹配冲突（2）')
    expect(wrapper.get('.runtime-cell-local_account_name[data-row-index="3"]').text()).toBe('—')
    expect(wrapper.get('.runtime-cell-local_account_priority[data-row-index="3"]').text()).toContain('—')

    wrapper.unmount()
  })

  it('uses stable supplier colors, hides the supplier platform subtitle, and colors rates by platform', async () => {
    const wrapper = await mountSupplierAccounts()
    const providerCells = wrapper.findAll('.sp-provider-cell')

    expect(providerCells[0].classes()).not.toEqual(providerCells[4].classes())
    expect(providerCells[0].text()).not.toContain('OpenAI')
    expect(providerCells[4].text()).not.toContain('Anthropic')
    expect(wrapper.get('.runtime-cell-rate_multiplier[data-row-index="0"] .sp-account-rate').classes())
      .toContain('text-orange-600')
    expect(wrapper.get('.runtime-cell-rate_multiplier[data-row-index="4"] .sp-account-rate').classes())
      .toContain('text-orange-600')

    wrapper.unmount()
  })

  it('shows every bound group with its rate and platform color without collapsing', async () => {
    const wrapper = await mountSupplierAccounts()
    const groupCell = wrapper.get('.runtime-cell-group_name[data-row-index="0"]')
    const badges = groupCell.findAll('.sp-account-groups > span')

    expect(groupCell.text()).toContain('OpenAI 专线')
    expect(groupCell.text()).toContain('1.5x')
    expect(groupCell.text()).toContain('Claude 订阅')
    expect(groupCell.text()).toContain('2x')
    expect(badges).toHaveLength(2)
    expect(badges[0].classes()).toContain('text-green-700')
    expect(badges[1].classes()).toContain('text-orange-700')
    expect(accountsSource).toContain('class="sp-account-groups"')
    expect(accountsSource).not.toContain('max-h-')
    expect(accountsSource).not.toContain('overflow-hidden')

    wrapper.unmount()
  })

  it('adds counted quick filters and filters accounts by their real binding relationship', async () => {
    const wrapper = await mountSupplierAccounts()
    const quickFilters = wrapper.findAll('[data-test^="supplier-account-quick-filter-"]')

    expect(quickFilters.map(button => button.text())).toEqual([
      '全部5',
      '未匹配本地账号1',
      '已绑定分组1',
      '未绑定分组4',
      '可参与调度1',
      '暂停调度1',
      '测试失败1',
      '上游分组已删除0',
      '上游密钥已删除0',
    ])

    await wrapper.get('[data-test="supplier-account-quick-filter-bound"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('.runtime-cell-group_name')).toHaveLength(1)
    expect(wrapper.get('.runtime-cell-group_name').text()).toContain('OpenAI 专线')

    await wrapper.get('[data-test="supplier-account-quick-filter-unbound"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('.runtime-cell-group_name')).toHaveLength(4)
    expect(wrapper.findAll('.runtime-cell-group_name').every(cell => cell.text() === '—')).toBe(true)
    expect(accountsSource).toContain('function accountMatchesQuickFilter(')
    expect(accountsSource).toContain('page.value = 1')

    wrapper.unmount()
  })

  it('uses server-side sorting for unambiguous account columns', async () => {
    const wrapper = await mountSupplierAccounts()

    expect(accountsSource).toContain('server-side-sort')
    expect(accountsSource).toContain('@sort="handleAccountSort"')
    for (const key of [
      'provider_name',
      'upstream_account_key',
      'local_account_name',
      'local_account_priority',
      'rate_multiplier',
      'local_account_status',
      'local_account_last_test_status',
      'local_account_last_tested_at',
    ]) {
      expect(accountsSource).toMatch(
        new RegExp(`\\{ key: '${key}', label: '[^']+', sortable: true`)
      )
    }
    expect(accountsSource).toContain("{ key: 'provider_name', label: '供应商', sortable: true")
    expect(accountsSource).not.toContain("{ key: 'group_name', label: '账号绑定的分组', sortable: true")
    expect(accountsSource).not.toContain("{ key: 'actions', label: '操作', sortable: true")

    const table = wrapper.findComponent(DataTableStub)
    table.vm.$emit('sort', 'rate_multiplier', 'desc')
    await flushPromises()

    expect(supplierAccountMocks.listAccounts).toHaveBeenLastCalledWith(expect.objectContaining({
      sort_by: 'rate_multiplier',
      sort_order: 'desc',
      page: 1,
    }))

    wrapper.unmount()
  })

  it('uses platform-aware colors and selection summary in the binding dialog', () => {
    expect(accountsSource).toContain('platformButtonClass')
    expect(accountsSource).toContain('platformAccentBarClass')
    expect(accountsSource).toContain("['sp-account-binding-primary', platformButtonClass(bindingPlatform || '')]")
    expect(accountsSource).toContain('sp-account-binding-primary')
    expect(accountsSource).toContain('const selectedBindingGroups = computed')
    expect(accountsSource).toContain('v-for="group in selectedBindingGroups"')
    expect(accountsSource).toContain(':rate-multiplier="group.rate_multiplier"')
    expect(accountsSource).toContain('sp-account-binding-selected-groups')
    expect(accountsSource).toContain('selectedBindingGroupIDs.length')
    expect(accountsSource).toContain('sp-account-binding-empty')
    expect(accountsSource).not.toContain('选择该账号允许参与调度的分组')
  })

  it('shows local account status and test results in Chinese with distinct states', async () => {
    const wrapper = await mountSupplierAccounts()

    expect(wrapper.get('.runtime-cell-local_account_status[data-row-index="0"]').text()).toBe('正常')
    expect(wrapper.get('.runtime-cell-local_account_status[data-row-index="4"]').text()).toBe('异常')
    expect(wrapper.get('.runtime-cell-local_account_last_test_status[data-row-index="0"]').text())
      .toBe('成功守护连续成功 2 次')
    expect(wrapper.get('.runtime-cell-local_account_last_test_status[data-row-index="0"] .sp-test-status').classes())
      .toContain('success')
    expect(wrapper.get('.runtime-cell-local_account_last_test_status[data-row-index="4"]').text())
      .toContain('失败')
    expect(wrapper.get('.runtime-cell-local_account_last_test_status[data-row-index="4"] .sp-test-status').classes())
      .toContain('failed')

    wrapper.unmount()
  })

  it('在测试结果列展示上次测试成功的用时，失败态不展示', async () => {
    supplierAccountMocks.listAccounts.mockResolvedValue({
      items: [
        { ...testAccounts[0], local_account_last_test_latency_ms: 1234 },
        {
          ...testAccounts[0],
          id: 91,
          upstream_account_key: 'key-latency-failed',
          local_account_last_test_status: 'failed',
          local_account_last_test_error: '上游鉴权失败',
          local_account_last_test_latency_ms: 1234,
        },
        { ...testAccounts[0], id: 92, upstream_account_key: 'key-latency-ms', local_account_last_test_latency_ms: 850 },
      ],
      total: 3,
      page: 1,
      page_size: 20,
    })
    const wrapper = await mountSupplierAccounts()

    const successCell = wrapper.get('.runtime-cell-local_account_last_test_status[data-row-index="0"]')
    expect(successCell.get('.sp-test-latency').text()).toBe('用时 1.2s')
    expect(successCell.get('.sp-test-latency').attributes('title')).toBe('上次测试成功用时 1.2s')
    expect(wrapper.get('.runtime-cell-local_account_last_test_status[data-row-index="2"] .sp-test-latency').text())
      .toBe('用时 850ms')

    // 失败态即便库里还留着上次成功的耗时也不能展示，否则会被读成「本次失败花掉的时间」
    const failedCell = wrapper.get('.runtime-cell-local_account_last_test_status[data-row-index="1"]')
    expect(failedCell.text()).toContain('失败')
    expect(failedCell.find('.sp-test-latency').exists()).toBe(false)

    // 详情抽屉也要展示：抽屉 Teleport 到 body，但根节点挂了 supplier-management-page，
    // --sp-muted 仍可取到，所以这里复用列表同一个样式类
    await wrapper.findAll('.account-row-trigger')[0].trigger('click')
    expect(wrapper.get('.supplier-drawer-stub').text()).toContain('用时 1.2s')

    await wrapper.findAll('.account-row-trigger')[1].trigger('click')
    expect(wrapper.get('.supplier-drawer-stub').text()).toContain('失败')
    expect(wrapper.find('.supplier-drawer-stub .sp-test-latency').exists()).toBe(false)

    wrapper.unmount()
  })

  it('emphasizes the guard check time and flags lagging checks and repeated guard failures', async () => {
    const wrapper = await mountSupplierAccounts()
    const freshGuard = wrapper.get('.runtime-cell-local_account_last_tested_at[data-row-index="0"] .sp-guard-test-time')
    const staleGuard = wrapper.get('.runtime-cell-local_account_last_tested_at[data-row-index="4"] .sp-guard-test-time')

    expect(freshGuard.find('strong').exists()).toBe(true)
    expect(freshGuard.classes()).not.toContain('is-stale')
    expect(freshGuard.find('strong').attributes('title')).toBeUndefined()

    expect(staleGuard.classes()).toContain('is-stale')
    expect(staleGuard.get('strong').attributes('title')).toContain('守护检测已滞后 45 分钟，超过 20 分钟阈值')
    expect(staleGuard.text()).toContain('守护检测已滞后')

    expect(wrapper.get('.runtime-cell-local_account_last_test_status[data-row-index="4"] .sp-guard-failure-hint').text())
      .toBe('守护连续失败 4 次')
    expect(wrapper.get('.runtime-cell-local_account_last_test_status[data-row-index="0"]').text())
      .toContain('守护连续成功 2 次')
    expect(wrapper.find('.runtime-cell-local_account_last_test_status[data-row-index="0"] .sp-guard-failure-hint').exists())
      .toBe(false)

    wrapper.unmount()
  })

  it('derives the guard lag threshold from twice the guard cron interval', async () => {
    supplierAccountMocks.listAutomationTasks.mockResolvedValue([
      { task_code: 'supplier_account_health_guard', cron_expression: '@every 3600s' },
    ])
    const hourlyWrapper = await mountSupplierAccounts()
    expect(hourlyWrapper.get('.runtime-cell-local_account_last_tested_at[data-row-index="4"] .sp-guard-test-time').classes())
      .not.toContain('is-stale')
    hourlyWrapper.unmount()

    supplierAccountMocks.listAutomationTasks.mockResolvedValue([])
    const fallbackWrapper = await mountSupplierAccounts()
    expect(fallbackWrapper.get('.runtime-cell-local_account_last_tested_at[data-row-index="4"] .sp-guard-test-time').classes())
      .toContain('is-stale')
    fallbackWrapper.unmount()
  })

  it('shows upstream versus local cost and marks profit as local minus upstream', async () => {
    const wrapper = await mountSupplierAccounts()

    const cell = wrapper.get('.runtime-cell-upstream_cost[data-row-index="0"]').text()
    expect(cell).toContain('上游')
    expect(cell).toContain('¥3.87')
    expect(cell).toContain('本地')
    expect(cell).toContain('¥0.00')
    // 收益 = 本地 - 上游。本行本地 0、上游 3.87 ⇒ 倒亏 3.87。
    expect(cell).toContain('收益')
    expect(cell).toContain('-¥3.87')
    // 默认阈值 0（未启用预警）⇒ 亏损只标数字色，不进 is-loss 告警态。
    expect(
      wrapper.get('.runtime-cell-upstream_cost[data-row-index="0"] .sp-cost-delta').classes()
    ).not.toContain('is-loss')

    // 没有成本数据的行显示破折号，而不是 0。
    expect(wrapper.get('.runtime-cell-upstream_cost[data-row-index="1"]').text()).toContain('—')
    expect(wrapper.find('.runtime-cell-upstream_cost[data-row-index="1"] .sp-cost-delta').exists())
      .toBe(false)

    wrapper.unmount()
  })

  it('opens the configured supplier homepage in a new tab when the provider chip is clicked', async () => {
    supplierAccountMocks.listProviders.mockResolvedValue({
      items: [{ id: 11, name: '供应商 A', base_url: 'https://supplier-a.example.com' }],
    })
    const wrapper = await mountSupplierAccounts()

    await wrapper.get('[data-test="provider-chip-11"]').trigger('click')

    // 与供应商管理页「主页」列口径一致：新标签打开配置的主页地址，不再跳管理页。
    expect(supplierAccountMocks.windowOpen).toHaveBeenCalledWith(
      'https://supplier-a.example.com', '_blank', 'noopener,noreferrer'
    )
    expect(supplierAccountMocks.routerPush).not.toHaveBeenCalled()
    // 点击必须阻止冒泡：否则会顺带触发行点击，把详情抽屉也打开。
    expect(wrapper.find('.supplier-drawer-stub').exists()).toBe(false)

    wrapper.unmount()
  })

  it('falls back to the management page when the supplier has no configured homepage', async () => {
    // 列表里找不到供应商（没配主页地址）时，降级到原管理页入口，胶囊不能变成死链。
    const wrapper = await mountSupplierAccounts()

    await wrapper.get('[data-test="provider-chip-11"]').trigger('click')

    expect(supplierAccountMocks.windowOpen).not.toHaveBeenCalled()
    expect(supplierAccountMocks.routerPush).toHaveBeenCalledWith({
      name: 'AdminSupplierProviders',
      query: { provider_id: '11' },
    })

    wrapper.unmount()
  })

  it('marks positive profit (local above upstream) with income color', async () => {
    supplierAccountMocks.listAccounts.mockResolvedValue({
      items: [{ ...testAccounts[0], upstream_cost: 1.2, local_cost: 2.5 }],
      total: 1,
      page: 1,
      page_size: 100,
    })
    const wrapper = await mountSupplierAccounts()

    const cell = wrapper.get('.runtime-cell-upstream_cost[data-row-index="0"]')
    expect(cell.text()).toContain('收益')
    expect(cell.text()).toContain('+¥1.30')
    expect(cell.get('.sp-cost-delta').classes()).toContain('is-income')

    wrapper.unmount()
  })

  it('marks a loss red only when it exceeds the global alert threshold', async () => {
    supplierAccountMocks.getCostAlertSettings.mockResolvedValue({ amount: 3 })
    const wrapper = await mountSupplierAccounts()

    // 账号 0 倒亏 3.865305 > 全局阈值 3 ⇒ 标红。
    expect(
      wrapper.get('.runtime-cell-upstream_cost[data-row-index="0"] .sp-cost-delta').classes()
    ).toContain('is-loss')

    wrapper.unmount()
  })

  it('keeps a loss neutral when it is below the threshold', async () => {
    supplierAccountMocks.getCostAlertSettings.mockResolvedValue({ amount: 5 })
    const wrapper = await mountSupplierAccounts()

    // 倒亏 3.87 < 全局阈值 5 ⇒ 不标红。
    expect(
      wrapper.get('.runtime-cell-upstream_cost[data-row-index="0"] .sp-cost-delta').classes()
    ).not.toContain('is-loss')

    wrapper.unmount()
  })

  it('prefers the per-account threshold override over the global default', async () => {
    supplierAccountMocks.getCostAlertSettings.mockResolvedValue({ amount: 100 })
    supplierAccountMocks.listCostAlertOverrides.mockResolvedValue([
      { account_id: 1, amount: 1, account_name: '上游账号 A', upstream_account_key: 'key-a', provider_id: 11, provider_name: '供应商 A' },
    ])
    const wrapper = await mountSupplierAccounts()

    // 全局 100 本不该标红，但账号 1 覆盖为 1 ⇒ 倒亏 3.87 > 1 ⇒ 标红。
    expect(
      wrapper.get('.runtime-cell-upstream_cost[data-row-index="0"] .sp-cost-delta').classes()
    ).toContain('is-loss')

    wrapper.unmount()
  })

  it('sums today local and upstream cost across all filtered accounts', async () => {
    const wrapper = await mountSupplierAccounts()

    const summary = wrapper.get('[data-test="supplier-account-cost-summary"]')
    // 只有账号 0 有成本数据（本地 0 / 上游 3.865305），其余账号取不到、不计入。
    expect(summary.text()).toContain('今日总成本')
    expect(summary.text()).toContain('¥0.00')
    expect(summary.text()).toContain('今日订阅真实成本')
    expect(summary.text()).toContain('¥1.50')
    expect(summary.text()).toContain('今日上游总成本')
    expect(summary.text()).toContain('¥3.87')
    // 收益 = 本地 − 上游：0 − 3.865305 ⇒ -¥3.87，与收益列口径一致。
    expect(summary.text()).toContain('今日总收益')
    expect(summary.text()).toContain('-¥3.87')

    // 汇总在按钮上方单独一行：汇总块嵌在 filter-actions 内、排在按钮之前，
    // 用 flex: 0 0 100% 占满一行 + 底部分隔线与下方按钮分成上下两块。
    expect(accountsSource).toContain('class="sp-account-filter-actions"')
    expect(accountsSource.indexOf('data-test="supplier-account-cost-summary"')).toBeGreaterThan(
      accountsSource.indexOf('class="sp-account-filter-actions"')
    )
    expect(accountsSource).toContain('flex: 0 0 100%;')
    expect(accountsSource).toContain('grid-column: 1 / -1;')
    expect(summary.element.classList.contains('sp-account-cost-summary')).toBe(true)

    wrapper.unmount()
  })

  it('recalculates cost summary from accounts visible under quick filter', async () => {
    const wrapper = await mountSupplierAccounts()

    // 只有账号 0（已匹配、已绑定分组）有成本；切到「未匹配本地账号」后它被隐藏，
    // 顶部合计必须跟着变为「—」，不能继续统计表格里看不见的行。
    await wrapper.get('[data-test="supplier-account-quick-filter-unmatched"]').trigger('click')
    await flushPromises()

    const summary = wrapper.get('[data-test="supplier-account-cost-summary"]')
    expect(summary.findAll('b').map(node => node.text())).toEqual(['—', '—', '—', '—'])
    expect(summary.text()).not.toContain('¥3.87')

    wrapper.unmount()
  })

  it('opens upstream cost detail dialog from the upstream total summary', async () => {
    const wrapper = await mountSupplierAccounts()

    await wrapper.get('[data-test="supplier-account-upstream-cost-trigger"]').trigger('click')
    await flushPromises()

    const dialog = wrapper.get('[data-test="supplier-account-upstream-cost-dialog"]')
    expect(dialog.text()).toContain('额外花费合计')
    expect(dialog.text()).toContain('¥3.87')
    expect(dialog.text()).toContain('12 次')
    expect(supplierAccountMocks.listAccountCostAttribution).toHaveBeenCalledWith({ only_abnormal: false })

    wrapper.unmount()
  })

  it('shows dash instead of zero when no account has cost data', async () => {
    supplierAccountMocks.listAccounts.mockResolvedValue({
      items: [{ ...testAccounts[0], upstream_cost: undefined, local_cost: undefined, subscription_real_cost: undefined }],
      total: 1,
      page: 1,
      page_size: 100,
    })
    const wrapper = await mountSupplierAccounts()

    const summary = wrapper.get('[data-test="supplier-account-cost-summary"]')
    const dashes = summary.findAll('b').filter(node => node.text() === '—')
    expect(dashes.length).toBe(4)
    expect(summary.text()).not.toContain('¥0.00')

    wrapper.unmount()
  })

  it('shows supplier today cost and balance inside the provider chip', async () => {
    const wrapper = await mountSupplierAccounts()

    const finance = wrapper.get('.runtime-cell-provider_name[data-row-index="1"] .sp-provider-finance')
    expect(finance.text()).toContain('今日')
    expect(finance.text()).toContain('余额')
    expect(finance.text()).toContain('¥1.23')
    expect(finance.text()).toContain('¥12.34')
    // 标签用 em、数字用 b 加粗：形成「弱标签 → 强数字」的层级。
    expect(finance.findAll('em')).toHaveLength(2)
    expect(finance.findAll('b')).toHaveLength(2)

    wrapper.unmount()
  })

  it('marks low supplier balance in red inside the provider chip', async () => {
    const wrapper = await mountSupplierAccounts()

    // 账号 0 的供应商余额为 0（低于 10 元阈值）⇒ 余额数字带 is-low 标记。
    const balanceValue = wrapper.get('.runtime-cell-provider_name[data-row-index="0"] .sp-provider-finance .sp-finance-item:last-child b')
    expect(balanceValue.classes()).toContain('is-low')
    // 余额充足的账号 1 不带该标记。
    const normalBalance = wrapper.get('.runtime-cell-provider_name[data-row-index="1"] .sp-provider-finance .sp-finance-item:last-child b')
    expect(normalBalance.classes()).not.toContain('is-low')

    wrapper.unmount()
  })

  it('toggles the matched local account with the existing account API without opening the drawer', async () => {
    const wrapper = await mountSupplierAccounts()
    const toggle = wrapper.get('.runtime-cell-local_account_priority[data-row-index="0"] button[aria-label="是否调度"]')

    await toggle.trigger('click')
    await flushPromises()

    expect(supplierAccountMocks.setSchedulable).toHaveBeenCalledWith(101, true)
    expect(wrapper.find('.supplier-drawer-stub').exists()).toBe(false)
    expect(toggle.attributes('title')).toBe('当前参与调度，点击停用')
    expect(wrapper.find('.runtime-cell-local_account_priority[data-row-index="1"] button[aria-label="是否调度"]').exists())
      .toBe(false)
    expect(wrapper.find('.runtime-cell-local_account_priority[data-row-index="2"] button[aria-label="是否调度"]').exists())
      .toBe(false)

    wrapper.unmount()
  })

  it('keeps the original schedulable state and reports the API error when toggling fails', async () => {
    supplierAccountMocks.setSchedulable.mockRejectedValueOnce(new Error('切换失败'))
    const wrapper = await mountSupplierAccounts()
    const toggle = wrapper.get('.runtime-cell-local_account_priority[data-row-index="0"] button[aria-label="是否调度"]')

    await toggle.trigger('click')
    await flushPromises()

    expect(toggle.attributes('title')).toBe('当前不参与调度，点击启用')
    expect(supplierAccountMocks.showError).toHaveBeenCalledWith('切换失败')

    wrapper.unmount()
  })

  it('opens an existing dialog with the failed test error details', async () => {
    const wrapper = await mountSupplierAccounts()

    expect(wrapper.find('.base-dialog-stub').exists()).toBe(false)
    await wrapper.get('.runtime-cell-local_account_last_test_status[data-row-index="4"] button.sp-test-status').trigger('click')

    expect(wrapper.get('.base-dialog-stub').text()).toContain('测试失败详情')
    expect(wrapper.get('.base-dialog-stub').text()).toContain('本地账号 E')
    expect(wrapper.get('.base-dialog-stub').text()).toContain('上游鉴权失败：invalid key')

    wrapper.unmount()
  })

  it('opens the guard failure records dialog from the repeated failure badge', async () => {
    supplierAccountMocks.listAccountHealthRecords.mockResolvedValue({
      items: [
        {
          checked_at: '2026-07-22T04:00:00Z',
          status: 'failed',
          model_id: 'gpt-4o',
          action: 'disabled',
          consecutive_failed: 4,
          reason: '上游鉴权失败',
          error_message: '401 invalid api key',
        },
        {
          checked_at: '2026-07-22T03:30:00Z',
          status: 'failed',
          action: 'none',
          consecutive_failed: 3,
        },
      ],
      limit: 20,
    })
    const wrapper = await mountSupplierAccounts()

    expect(wrapper.find('.base-dialog-stub').exists()).toBe(false)
    await wrapper.get('[data-test="supplier-account-guard-failures-105"]').trigger('click')
    await flushPromises()

    expect(supplierAccountMocks.listAccountHealthRecords).toHaveBeenCalledWith({
      account_id: 105,
      status: 'failed',
      limit: 20,
    })
    const dialog = wrapper.get('.base-dialog-stub')
    expect(dialog.text()).toContain('守护检测失败记录')
    expect(dialog.text()).toContain('本地账号 E')
    expect(dialog.text()).toContain('连续失败 4 次')
    expect(dialog.text()).toContain('已暂停调度')
    expect(dialog.text()).toContain('上游鉴权失败 · 401 invalid api key')
    expect(dialog.text()).toContain('暂无失败原因')
    // 徽标点击不能顺带打开账号抽屉。
    expect(wrapper.find('.supplier-drawer-stub').exists()).toBe(false)

    wrapper.unmount()
  })

  it('shows the API error inside the guard failure dialog without a global toast', async () => {
    supplierAccountMocks.listAccountHealthRecords.mockRejectedValueOnce({ error: '账号不存在' })
    const wrapper = await mountSupplierAccounts()

    await wrapper.get('[data-test="supplier-account-guard-failures-105"]').trigger('click')
    await flushPromises()

    expect(wrapper.get('.sp-guard-failure-state.is-error').text()).toBe('账号不存在')
    expect(supplierAccountMocks.showError).not.toHaveBeenCalled()

    wrapper.unmount()
  })

  it('opens the account drawer from row clicks and the view action', async () => {
    const rowClickWrapper = await mountSupplierAccounts()
    expect(rowClickWrapper.find('.supplier-drawer-stub').exists()).toBe(false)
    await rowClickWrapper.get('.account-row-trigger').trigger('click')
    expect(rowClickWrapper.get('.supplier-drawer-stub').text()).toContain('上游账号 A')
    expect(rowClickWrapper.get('.supplier-drawer-stub').text()).toContain('本地账号 A')
    rowClickWrapper.unmount()

    const actionWrapper = await mountSupplierAccounts()
    expect(actionWrapper.find('.supplier-drawer-stub').exists()).toBe(false)
    // 「查看」已收进操作栏的「更多」下拉，而面板 Teleport 到 body：
    // wrapper 查不到 Teleport 之后的内容，所以先展开，再从 document.body 里取面板项。
    await actionWrapper.get('[data-test="supplier-account-more-1"]').trigger('click')
    const viewAction = document.body.querySelector<HTMLButtonElement>('.sp-account-action-view')
    expect(viewAction).not.toBeNull()
    viewAction!.click()
    await flushPromises()
    expect(actionWrapper.get('.supplier-drawer-stub').text()).toContain('上游账号 A')
    actionWrapper.unmount()
  })

  it('gives every account filter a screen-reader-only accessible name', async () => {
    const wrapper = await mountSupplierAccounts()
    const filterGroups = wrapper.findAll('.sp-account-filter-control[role="group"]')

    expect(filterGroups).toHaveLength(8)
    expect(filterGroups.map(group => group.attributes('aria-labelledby'))).toEqual([
      'supplier-account-search-label',
      'supplier-account-provider-label',
      'supplier-account-provider-status-label',
      'supplier-account-platform-label',
      'supplier-account-group-label',
      'supplier-account-active-label',
      'supplier-account-upstream-status-label',
      'supplier-account-model-label',
    ])
    expect(filterGroups.map(group => group.get('.sr-only').text())).toEqual([
      '账号搜索',
      '供应商',
      '供应商状态',
      '平台',
      '本地分组',
      '同步有效性',
      '上游状态',
      '模型白名单',
    ])
    expect(filterGroups.map(group => {
      const control = group.find('input, button')
      return control.attributes('aria-labelledby')
    })).toEqual([
      'supplier-account-search-label',
      'supplier-account-provider-label',
      'supplier-account-provider-status-label',
      'supplier-account-platform-label',
      'supplier-account-group-label',
      'supplier-account-active-label',
      'supplier-account-upstream-status-label',
      'supplier-account-model-label',
    ])

    wrapper.unmount()
  })

  it('defaults the platform filter to openai without selecting a specific local group', async () => {
    const wrapper = await mountSupplierAccounts()
    const setupState = (wrapper.vm as any).$?.setupState

    // 默认是按平台过滤而不是选中第一个 openai 分组：分组名与数量随时会变，
    // 落到单个分组会随接口返回顺序选中用户没预期的分组。
    expect(setupState.platformFilter).toBe('openai')
    expect(setupState.groupID).toBe(0)
    expect(supplierAccountMocks.listAccounts).toHaveBeenLastCalledWith(expect.objectContaining({
      platform: 'openai',
      group_id: undefined,
      page: 1,
    }))

    wrapper.unmount()
  })

  it('keeps the platform filter empty when no openai local group exists', async () => {
    supplierAccountMocks.listGroups.mockResolvedValue([
      { id: 202, name: '本地分组 B', platform: 'anthropic' },
    ])
    const wrapper = await mountSupplierAccounts()
    const setupState = (wrapper.vm as any).$?.setupState

    expect(setupState.platformFilter).toBe('')
    expect(supplierAccountMocks.listAccounts).toHaveBeenLastCalledWith(expect.objectContaining({
      platform: undefined,
    }))

    wrapper.unmount()
  })

  it('loads local groups and sends the selected local group to the paged account query', async () => {
    const wrapper = await mountSupplierAccounts()
    const setupState = (wrapper.vm as any).$?.setupState

    expect(supplierAccountMocks.listGroups).toHaveBeenCalledTimes(1)

    // 本用例验证的是「选中的本地分组会传给分页查询」，与首屏默认值无关：
    // 首屏默认只做平台过滤、不选中具体分组，直接从「全部本地分组」的起点断言。
    expect(setupState.groupID).toBe(0)
    expect(supplierAccountMocks.listAccounts).toHaveBeenLastCalledWith(expect.objectContaining({
      group_id: undefined,
    }))

    await wrapper.findAll('.select-trigger')[3].trigger('click')
    await flushPromises()

    expect(supplierAccountMocks.listAccounts).toHaveBeenLastCalledWith(expect.objectContaining({
      group_id: 201,
      page: 1,
    }))

    wrapper.unmount()
  })

  it('includes the local group in the batch-test query contract', () => {
    expect(accountsSource).toContain('group_id: snapshot.groupID || undefined')
  })

  it('sends the AND model filter to the paged account query', async () => {
    const wrapper = await mountSupplierAccounts()
    const setupState = (wrapper.vm as any).$?.setupState

    // 模型筛选和搜索一样走 350ms 防抖，要等它落地再断言最后一次请求。
    // 顺带覆盖「逗号分隔 + 去空白 + 保序去重」这一段输入归一化。
    setupState.modelFilter = ' gpt-5 , claude-opus-4-1 , gpt-5 '
    await new Promise(resolve => setTimeout(resolve, 400))
    await flushPromises()

    expect(supplierAccountMocks.listAccounts).toHaveBeenLastCalledWith(expect.objectContaining({
      models: ['gpt-5', 'claude-opus-4-1'],
      page: 1,
    }))

    wrapper.unmount()
  })

  it('includes the model filter in the batch-test query contract', () => {
    expect(accountsSource).toContain('models: modelFilterModels.value.length > 0 ? modelFilterModels.value : undefined')
    expect(accountsSource).toContain('models: snapshot.models.length > 0 ? snapshot.models : undefined')
  })

  it('filters local-group options by platform and clears an incompatible selection', async () => {
    const wrapper = await mountSupplierAccounts()
    const setupState = (wrapper.vm as any).$?.setupState
    const selectTriggers = wrapper.findAll('.select-trigger')

    // 本用例验证的是「平台筛选会过滤分组选项并清掉不兼容的选择」，
    // 先把首屏默认的 OpenAI 平台过滤清回「全部平台」，让两个分组选项都可见。
    setupState.platformFilter = ''
    await flushPromises()
    expect(setupState.groupID).toBe(0)

    // select-trigger 顺序：供应商、供应商状态、平台、本地分组、同步有效性、上游状态。
    expect(selectTriggers[3].attributes('data-option-labels')).toContain('本地分组 A #201')
    expect(selectTriggers[3].attributes('data-option-labels')).toContain('本地分组 B #202')

    await selectTriggers[3].trigger('click')
    await flushPromises()
    expect(supplierAccountMocks.listAccounts).toHaveBeenLastCalledWith(expect.objectContaining({
      group_id: 201,
    }))

    await selectTriggers[2].trigger('click')
    await flushPromises()

    expect(wrapper.findAll('.select-trigger')[3].attributes('data-option-labels'))
      .not.toContain('本地分组 A #201')
    expect(wrapper.findAll('.select-trigger')[3].attributes('data-option-labels'))
      .toContain('本地分组 B #202')
    expect(supplierAccountMocks.listAccounts).toHaveBeenLastCalledWith(expect.objectContaining({
      platform: 'anthropic',
      group_id: undefined,
      page: 1,
    }))

    wrapper.unmount()
  })

  it('defines the local-account matching and supplier-summary account API contract', () => {
    const accountInterface = supplierProviderDataSource.match(
      /export interface SupplierProviderAccount \{([\s\S]*?)\n\}/
    )?.[1]

    expect(accountInterface).toBeDefined()
    ;[
      "local_account_match_status: 'unmatched' | 'matched' | 'conflict'",
      'local_account_match_count: number',
      'local_account_id?: number',
      'local_account_name?: string',
      'local_account_priority?: number',
      'local_account_status?: string',
      'local_account_schedulable?: boolean',
      'local_account_last_test_status?: string',
      'local_account_last_tested_at?: string',
      'local_account_last_test_error?: string',
      'local_account_health_guard_last_checked_at?: string',
      'local_account_health_guard_failure_count?: number',
      'local_account_health_guard_healthy_count?: number',
      'supplier_current_balance: number',
      'supplier_today_cost: number',
    ].forEach(field => expect(accountInterface).toContain(field))
  })
  it.each([
    ['SupplierGroupsView', groupsSource],
    ['SupplierAccountsView', accountsSource],
  ])('%s uses existing framework controls for filters, tables, and pagination', (_name, source) => {
    expect(source).toContain("import DataTable from '@/components/common/DataTable.vue'")
    expect(source).toContain("import Input from '@/components/common/Input.vue'")
    expect(source).toContain("import Pagination from '@/components/common/Pagination.vue'")
    expect(source).toContain("import Select, { type SelectOption } from '@/components/common/Select.vue'")
    expect(source).toContain('<DataTable')
    expect(source).toContain('<Input')
    expect(source).toContain('<Pagination')
    expect(source).toContain('<Select')
    expect(source).not.toContain('<table')
    expect(source).not.toContain('<select')
    expect(source).not.toContain('<input')
  })

  it('adds enabled custom platforms to the group platform filter and editor dropdown', () => {
    expect(groupsSource).toContain("import { customPlatformsAPI, type CustomPlatform } from '@/api/admin/customPlatforms'")
    expect(groupsSource).toContain("import { buildPlatformOptions, CORE_PLATFORM_OPTIONS } from '@/utils/platformOptions'")
    expect(groupsSource).toContain('const customPlatforms = ref<CustomPlatform[]>([])')
    expect(groupsSource).toContain('const platformOptions = computed<SelectOption[]>(() => buildPlatformOptions(customPlatforms.value))')
    expect(groupsSource).toContain('const platformFilterOptions = computed<SelectOption[]>(() => [')
    expect(groupsSource).toContain("await Promise.all([ensureCustomPlatformLabels(), loadCustomPlatforms(), loadProviders(), loadLocalGroups()])")
    expect(groupsSource).toContain('customPlatforms.value = await customPlatformsAPI.list(true)')
  })

  it('routes supplier group platform configuration to the unified model monitor platform page', () => {
    expect(supplierProviderDataSource).toContain('platform_override?: string')
    expect(supplierProviderDataSource).toContain('effective_platform?: string')
    expect(supplierProviderDataSource).toContain('setSupplierLocalGroupPlatformOverride')
    expect(supplierProviderDataSource).toContain('/admin/supplier-management/local-groups/${localGroupID}/platform-override')
    expect(groupsSource).toContain('openMonitorPlatformConfig(group)')
    expect(groupsSource).toContain("void router.push('/admin/model-monitor/platform-overrides')")
    expect(groupsSource).toContain('模型监控平台配置')
    expect(groupsSource).toContain('groupEffectivePlatform(group)')
    expect(groupsSource).not.toContain('title="配置业务平台"')
    expect(groupsSource).not.toContain('setSupplierLocalGroupPlatformOverride')
    expect(groupsSource).not.toContain('adminAPI.groups.update(localGroupID, { platform')
  })



  it('uses a compact account workbench with the required 11-column order', () => {
    const accountColumnsSource = accountsSource.match(
      /const accountColumns: Column\[\] = \[([\s\S]*?)\n\]/
    )?.[1]
    const accountColumns = [
      ...accountColumnsSource!.matchAll(/\{ key: '([^']+)', label: '([^']+)'/g),
    ].map(([, key, label]) => ({ key, label }))

    // 上游状态与倍率合并成一列、优先级与是否调度合并成一列，把原来 12 列压到 10 列；
    // 再补一列「成本对比」（上游 / 本地），最终 11 列。
    expect(accountColumns).toEqual([
      { key: 'provider_name', label: '供应商' },
      { key: 'upstream_account_key', label: '上游账号' },
      { key: 'rate_multiplier', label: '上游状态 / 倍率' },
      { key: 'local_account_name', label: '本地账号' },
      { key: 'upstream_cost', label: '成本对比（上游 / 本地 / 收益）' },
      { key: 'local_account_priority', label: '优先级 / 调度' },
      { key: 'group_name', label: '账号绑定的分组' },
      { key: 'local_account_status', label: '本地账号状态' },
      { key: 'local_account_last_test_status', label: '测试结果' },
      { key: 'local_account_last_tested_at', label: '上次测试时间' },
      { key: 'actions', label: '操作' },
    ])
    // 合并列的表头排序只能落在倍率与优先级上；上游状态、是否调度只作展示，
    // 一旦有人把 key 换回这两个字段，排序语义就会悄悄变成按枚举/布尔排。
    expect(accountColumnsSource).toContain("{ key: 'rate_multiplier', label: '上游状态 / 倍率', sortable: true")
    expect(accountColumnsSource).toContain("{ key: 'local_account_priority', label: '优先级 / 调度', sortable: true")
    expect(accountColumnsSource).not.toContain("{ key: 'upstream_account_status'")
    expect(accountColumnsSource).not.toContain("{ key: 'local_account_schedulable'")
    expect(accountColumnsSource).not.toContain("{ key: 'platform'")
    expect(accountsSource).not.toContain('Local Supplier Accounts')
    expect(accountsSource).not.toContain('<h1>上游账号</h1>')
    expect(accountsSource).not.toContain('只展示已同步到本地数据库的供应商账号')
    expect(accountsSource).toContain('sp-account-toolbar')
    // 筛选卡片上的说明性卡片头（「筛选条件」眉题 + 「筛选账号」标题 + 用法说明 + 计数胶囊）已撤掉：
    // 它不承载任何操作，却把吸顶的筛选卡片整体撑高约 80px。断言它不再出现，防止以后被顺手加回来。
    expect(accountsSource).not.toContain('class="sp-filter-card-head"')
    // ⚠️ 只能匹配完整的 h2 标签：源码里还有 '加载当前筛选账号失败' 这类提示语，
    // 以及说明本次删除的注释本身，都含有「筛选账号」四个字，裸词断言会误报。
    expect(accountsSource).not.toContain('<h2>筛选账号</h2>')
    expect(accountsSource).toContain('class="sp-account-filter-body"')
    expect(accountsSource).toContain('class="sp-account-filter-actions"')
    expect(accountsSource).toContain('sp-account-table-shell')
    expect(accountsSource).toContain('sp-account-pagination')
    expect(accountsSource).toContain('pageSize = ref(100)')
    expect(accountsSource).toContain(':options="pageSizeOptions"')
    expect(accountsSource).toContain('v-model="platformFilter"')
    expect(accountsSource).toContain(':options="platformFilterOptions"')
    expect(accountsSource).toContain('platform: platformFilter.value || undefined')
    expect(accountsSource).toContain('platformBadgeClass')
    expect(accountsSource).toContain('platformLabel')
    expect(accountsSource).toContain('platformTextClass')
    expect(accountsSource).toContain('handlePageSizeChange')
    expect(accountsSource).toContain(':show-page-size-selector="false"')
    expect(accountsSource).toContain('@update:page="handlePageChange"')
    expect(accountsSource).toContain('.sp-account-table-shell :deep(.table-wrapper)')
    expect(accountsSource).toContain('overflow-x: auto')
    expect(accountsSource).toContain('@media (max-width: 760px)')
    expect(accountsSource).not.toContain('查询说明')
    expect(accountsSource).not.toContain('sp-grid-2')
  })

  it('keeps platform labels only in upstream-account secondary information', () => {
    const providerCellSource = accountsSource.match(
      /<template #cell-provider_name[\s\S]*?<\/template>/
    )?.[0]
    const upstreamAccountCellSource = accountsSource.match(
      /<template #cell-upstream_account_key[\s\S]*?<\/template>/
    )?.[0]

    expect(providerCellSource).not.toContain('platformBadgeClass(account.platform)')
    expect(providerCellSource).not.toContain('platformLabel(account.platform)')
    expect(providerCellSource).toContain('supplierTone(account.provider_id).chip')
    expect(upstreamAccountCellSource).toContain('platformBadgeClass(effectivePlatform(account))')
    expect(upstreamAccountCellSource).toContain('platformLabel(effectivePlatform(account))')
    expect(upstreamAccountCellSource).toContain("account.name || '—'")
    expect(upstreamAccountCellSource).toContain("account.upstream_account_key || '—'")
    expect(accountsSource).not.toContain('<template #cell-platform')
  })

  it('uses the supplier business-platform override before the matched local account platform', async () => {
    const wrapper = await mountSupplierAccounts()

    expect(wrapper.get('.runtime-cell-upstream_account_key[data-row-index="0"]').text()).toContain('Anthropic')
    expect(wrapper.get('.runtime-cell-upstream_account_key[data-row-index="0"]').text()).not.toContain('OpenAI')
    expect(wrapper.get('.runtime-cell-upstream_account_key[data-row-index="4"]').text()).toContain('Anthropic')
    expect(accountsSource).toContain('function effectivePlatform(account: SupplierProviderAccount): string')
    expect(accountsSource).toContain('normalizePlatform(account.effective_platform)')
    expect(accountsSource).toContain('normalizePlatform(account.local_account_platform)')
    expect(supplierProviderDataSource).toContain('platform_override?: string')
    expect(supplierProviderDataSource).toContain('effective_platform?: string')
    expect(supplierProviderDataSource).toContain('local_account_platform?: string')

    const view = wrapper.vm as unknown as {
      openSupplierBatchTestDialog: (snapshot: Record<string, unknown>) => Promise<void>
      batchTestTargets: Array<{ accountID: number; platform: string }>
    }
    await view.openSupplierBatchTestDialog({
      providerID: 0,
      groupID: 0,
      platform: '',
      models: [],
      quickFilter: 'all',
      summary: '全部账号',
    })

    expect(view.batchTestTargets).toEqual(expect.arrayContaining([
      expect.objectContaining({ accountID: 101, platform: 'anthropic' }),
      expect.objectContaining({ accountID: 105, platform: 'anthropic' }),
    ]))
    expect(view.batchTestTargets.some(target => target.platform === 'unknown')).toBe(false)

    wrapper.unmount()
  })

  it('provides a separate supplier-only business platform configuration action', () => {
    expect(accountsSource).toContain('配置业务平台')
    // 配置业务平台已收进「更多」下拉，回调统一走先收起面板再执行的分发函数。
    expect(accountsSource).toContain('@click="runAccountActionMenuAction(openBusinessPlatformDialog)"')
    expect(accountsSource).toContain('title="配置业务平台"')
    expect(accountsSource).toContain('sp-business-platform-save')
    expect(accountsSource).toContain('sp-business-platform-cancel')
    expect(accountsSource).toContain(':global(.modal-content:has(.sp-business-platform-dialog))')
    expect(accountsSource).toContain('业务平台跟随接入平台')
    expect(accountsSource).toContain('setSupplierLocalAccountPlatformOverride')
    expect(accountsSource).toContain('clearSupplierLocalAccountPlatformOverride')
    // 「编辑」已提到行内，不再走「更多」下拉的分发函数。
    expect(accountsSource).toContain('@click.stop="openLocalAccountEditor(account)"')
    expect(supplierProviderDataSource).toContain('export async function setSupplierLocalAccountPlatformOverride')
    expect(supplierProviderDataSource).toContain('export async function clearSupplierLocalAccountPlatformOverride')
    expect(supplierProviderDataSource).toContain('`/admin/supplier-management/accounts/${localAccountID}/platform-override`')
  })

  it('reuses account duplication and assigns semantic colors to supplier account actions', () => {
    expect(supplierProviderDataSource).toContain('local_account_type?: string')
    expect(accountsSource).toContain('function canDuplicateLocalAccount(account: SupplierProviderAccount): boolean')
    expect(accountsSource).toContain('@click="runAccountActionMenuAction(requestDuplicateLocalAccount)"')
    expect(accountsSource).toContain('function confirmDuplicateLocalAccount()')
    expect(accountsSource).toContain('ConfirmDialog')
    expect(accountsSource).toContain("'复制账号'")
    expect(accountsSource).toContain('adminAPI.accounts.duplicate(localAccountID)')
    expect(accountsSource).toContain('sp-account-action-view')
    expect(accountsSource).toContain('sp-account-action-test')
    expect(accountsSource).toContain('sp-account-action-edit')
    expect(accountsSource).toContain('sp-account-action-copy')
    expect(accountsSource).toContain('sp-account-action-platform')
    expect(accountsSource).toContain('sp-account-action-binding')
    expect(accountsSource).toContain('sp-account-action-delete')
  })

  it('duplicates a uniquely matched supported local account through the shared account API', async () => {
    const wrapper = await mountSupplierAccounts()
    // 「复制账号」已收进操作栏的「更多」下拉，而面板 Teleport 到 body，先展开再取。
    await wrapper.get('[data-test="supplier-account-more-1"]').trigger('click')
    const copyButton = document.body.querySelector<HTMLButtonElement>(
      '[data-test="supplier-account-duplicate"]'
    )

    expect(copyButton).not.toBeNull()
    copyButton!.click()
    await flushPromises()

    // 点击后先弹出确认，不立即调用复制接口
    expect(supplierAccountMocks.duplicate).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('\u786e\u8ba4\u590d\u5236\u672c\u5730\u8d26\u53f7')

    const confirmButton = wrapper
      .findAll('button')
      .find(button => button.text().includes('\u786e\u8ba4\u590d\u5236') && !button.text().includes('\u786e\u8ba4\u590d\u5236\u672c\u5730\u8d26\u53f7'))
    expect(confirmButton).toBeDefined()
    await confirmButton!.trigger('click')
    await flushPromises()

    expect(supplierAccountMocks.duplicate).toHaveBeenCalledWith(101)
    expect(supplierAccountMocks.showSuccess).toHaveBeenCalledWith(
      '账号已复制为「本地账号 A (Copy)」，已暂停调度，请确认凭据后再启用'
    )
    expect(supplierAccountMocks.listAccounts).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('\u8d26\u53f7\u5df2\u590d\u5236')
    expect(wrapper.text()).toContain('(Copy)')

    wrapper.unmount()
  })

  it('shows local-account matching states, supplier summaries, and explicit missing values', () => {
    expect(accountsSource).toContain("account.local_account_match_status === 'unmatched'")
    expect(accountsSource).toContain("account.local_account_match_status === 'conflict'")
    expect(accountsSource).toContain("v-else-if=\"account.local_account_match_status === 'matched'\"")
    expect(accountsSource).toContain('未匹配')
    expect(accountsSource).toContain('匹配冲突（{{ account.local_account_match_count }}）')
    expect(accountsSource).toContain('isMatchedLocalAccount(account)')
    expect(accountsSource).toContain('handleToggleSchedulable(account)')
    expect(accountsSource).toContain('adminAPI.accounts.setSchedulable')
    // 余额 / 今日消费已从表格列撤掉，只在查看抽屉里保留供应商汇总口径
    expect(accountsSource).toContain('formatCNY(selected.supplier_current_balance)')
    expect(accountsSource).toContain('formatCNY(selected.supplier_today_cost)')
    expect(accountsSource).toContain("currency: 'CNY'")
    expect(accountsSource.match(/供应商汇总/g)?.length).toBeGreaterThanOrEqual(2)
    expect(accountsSource).toContain("if (value === null || value === undefined || value === '') return '—'")
    expect(accountsSource).toContain("if (account.local_account_match_status === 'matched') return '已匹配'")
    expect(accountsSource).toContain("return '—'")
  })

  it('edits a matched local-account priority inline through the account API', () => {
    expect(accountsSource).toContain('@click.stop="startPriorityEdit(account)"')
    expect(accountsSource).toContain('v-model="priorityDraft"')
    expect(accountsSource).toContain('@enter="savePriority(account)"')
    expect(accountsSource).toContain('@keydown.esc="cancelPriorityEdit"')
    expect(accountsSource).toContain('@blur="savePriority(account)"')
    expect(accountsSource).toContain('adminAPI.accounts.update(localAccountID, { priority: nextPriority })')
    expect(accountsSource).toContain('local_account_priority: priority')
    expect(accountsSource).toContain('请输入有效的整数优先级')
    expect(accountsSource).toContain('修改账号优先级失败')
  })

  it('keeps inline priority editing working inside the merged column', async () => {
    supplierAccountMocks.updateAccount.mockResolvedValue({ priority: 7 })
    const wrapper = await mountSupplierAccounts()

    const cell = '.runtime-cell-local_account_priority[data-row-index="0"]'
    await wrapper.get(`${cell} .sp-priority-trigger`).trigger('click')
    await flushPromises()

    const input = wrapper.get(`${cell} input`)
    await input.setValue('7')
    await input.trigger('keyup', { key: 'Enter' })
    await flushPromises()

    // 合并成「优先级 / 调度」后，优先级数字仍要能点开就地编辑，不能被开关挤掉。
    expect(supplierAccountMocks.updateAccount).toHaveBeenCalledWith(101, { priority: 7 })
    expect(supplierAccountMocks.showSuccess).toHaveBeenCalledWith('账号优先级已保存')
    expect(wrapper.get(cell).text()).toContain('7')

    wrapper.unmount()
  })

  it('opens the existing drawer from both row clicks and the small view button', () => {
    expect(accountsSource).toContain('@row-click="openDrawer"')
    expect(accountsSource).toContain('<template #cell-actions="{ row: account }">')
    expect(accountsSource).toContain('class="sp-button small')
    // 「查看」已收进操作栏的「更多」下拉，不再是行内的小按钮。
    expect(accountsSource).toContain('@click="runAccountActionMenuAction(openDrawer)"')
    expect(accountsSource).toContain('<span>查看</span>')
    expect(accountsSource).toContain('function openDrawer(account: SupplierProviderAccount)')
    expect(accountsSource).toContain(':show="Boolean(selected)"')
    expect(accountsSource).toContain('<SupplierDrawer')
    expect(accountsSource).toContain('本地账号状态')
    expect(accountsSource).toContain('是否调度')
    expect(accountsSource).toContain('测试结果')
    expect(accountsSource).toContain('上次测试时间')
    expect(accountsSource).toContain('余额（供应商汇总）')
    expect(accountsSource).toContain('今日消费（供应商汇总）')
  })

  it('provides edit, binding, and delete actions for matched local accounts', () => {
    expect(accountsSource).toContain("import { CreateAccountModal, EditAccountModal } from '@/components/account'")
    expect(accountsSource).toContain("import GroupSelector from '@/components/common/GroupSelector.vue'")
    // 「编辑」是行内高频动作，直接调用，不再经过「更多」下拉。
    expect(accountsSource).toContain('@click.stop="openLocalAccountEditor(account)"')
    expect(accountsSource).toContain('@click.stop="openAccountBindingEditor(account)"')
    expect(accountsSource).toContain('@click="runAccountActionMenuAction(requestDeleteLocalAccount)"')
    expect(accountsSource).toContain('<EditAccountModal')
    expect(accountsSource).toContain('<GroupSelector')
    expect(accountsSource).toContain('adminAPI.accounts.getById(localAccountID)')
    expect(accountsSource).toContain('adminAPI.accounts.update(account.id, { group_ids: bindingGroupIDs })')
    expect(accountsSource).toContain('adminAPI.accounts.delete(localAccountID)')
    // 二次确认走页面通用 ConfirmDialog，不用原生 window.confirm（会阻塞页面且不跟主题）。
    expect(accountsSource).toContain('function confirmDeleteLocalAccount()')
    expect(accountsSource).toContain('@confirm="confirmDeleteLocalAccount"')
    expect(accountsSource).toContain('账号已删除')
  })

  it('tests a uniquely matched local account through the shared account test modal', async () => {
    const wrapper = await mountSupplierAccounts()

    expect(wrapper.find('[data-test="supplier-account-test-101"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="supplier-account-test-105"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="supplier-account-test-2"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="supplier-account-test-3"]').exists()).toBe(false)

    await wrapper.get('[data-test="supplier-account-test-101"]').trigger('click')
    await flushPromises()

    expect(supplierAccountMocks.getAccountById).toHaveBeenCalledWith(101)
    expect(wrapper.get('.account-test-modal-stub').text()).toBe('本地账号 A')

    const testModal = wrapper.findComponent(AccountTestModalStub)
    testModal.vm.$emit('test-result', { accountId: 101, status: 'success' })
    await flushPromises()

    expect(supplierAccountMocks.listAccounts).toHaveBeenCalledTimes(2)
    expect(accountsSource).toContain("import AccountTestModal from '@/components/admin/account/AccountTestModal.vue'")
    expect(accountsSource).toContain('@test-result="handleAccountTestResult"')

    wrapper.unmount()
  })

  it('opens the local-account editor from the row-level edit action', async () => {
    const wrapper = await mountSupplierAccounts()

    expect(wrapper.find('[data-test="supplier-account-edit-101"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="supplier-account-edit-105"]').exists()).toBe(true)
    // 未匹配 / 匹配冲突的行没有可管理的本地账号，行内编辑也一并隐藏。
    expect(wrapper.find('[data-test="supplier-account-edit-2"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="supplier-account-edit-3"]').exists()).toBe(false)

    await wrapper.get('[data-test="supplier-account-edit-101"]').trigger('click')
    await flushPromises()

    expect(supplierAccountMocks.getAccountById).toHaveBeenCalledWith(101)
    expect(wrapper.get('.edit-account-modal-stub').text()).toBe('本地账号 A')

    wrapper.unmount()
  })

  it('opens the existing create-account modal from the supplier account toolbar', () => {
    expect(accountsSource).toContain('data-test="supplier-account-toolbar-more"')
    expect(accountsSource).toContain('@click="runToolbarMoreAction(openCreateAccountDialog)"')
    expect(accountsSource).toContain('<CreateAccountModal')
    expect(accountsSource).toContain('@created="handleAccountCreated"')
    expect(accountsSource).toContain('await loadAccountEditorOptions()')
    expect(accountsSource).toContain('添加账号')
  })

  it('shows the account actions plus the two task-config entries in the desktop toolbar menu and dismisses it', async () => {
    const wrapper = await mountSupplierAccounts()
    const trigger = wrapper.find('[data-test="supplier-account-toolbar-more"]')
    const menu = wrapper.find('#supplier-account-toolbar-more-menu')

    expect(trigger.exists()).toBe(true)
    expect((menu.element as HTMLElement).style.display).toBe('none')
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect((menu.element as HTMLElement).style.display).not.toBe('none')
    // 前四个是账号级操作；后两个原地打开自动化任务的配置弹窗（与自动化页共用同一份组件），
    // 改的是全局任务配置、不属于某一行账号，所以也挂在「更多」里而不是行内。
    expect(menu.findAll('button').map(button => button.attributes('data-test'))).toEqual([
      'supplier-account-create',
      'supplier-account-sync-upstream-models',
      'supplier-account-batch-sync-remarks',
      'supplier-account-batch-bind-groups',
      'supplier-account-bind-by-group',
      'supplier-account-config-health-guard',
      'supplier-account-config-election-groups',
    ])
    expect(menu.find('[data-test="supplier-account-batch-bind-groups"]').attributes('disabled')).toBeDefined()

    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    expect(trigger.attributes('aria-expanded')).toBe('false')
    await trigger.trigger('click')
    document.dispatchEvent(new Event('pointerdown', { bubbles: true }))
    await flushPromises()
    expect((menu.element as HTMLElement).style.display).toBe('none')
    wrapper.unmount()
  })

  it('opens the shared account rate guard log dialog from the account toolbar', () => {
    expect(accountsSource).toContain('倍率守护日志')
    expect(accountsSource).toContain('<SupplierAccountRateGuardLogDialog')
    expect(accountsSource).toContain('@click="openAccountRateGuardLogs"')
    expect(accountsSource).not.toContain('@click.stop="openAccountRateGuardLogs(account)"')
  })

  it('shows pending account rate guard log count on the toolbar button', () => {
    expect(accountsSource).toContain("import { listAccountRateGuardUnbindLogs, listRuns, listTasks as listAutomationTasks } from '@/api/admin/supplierAutomation'")
    expect(accountsSource).toContain('const accountRateGuardPendingCount = ref(0)')
    expect(accountsSource).toContain('await loadAccountRateGuardPendingCount()')
    expect(accountsSource).toContain("result: 'unbound'")
    expect(accountsSource).toContain("status: 'pending'")
    expect(accountsSource).toContain('accountRateGuardPendingCount.value = Number(result.pending_count) || 0')
    expect(accountsSource).toContain('v-if="accountRateGuardPendingCount > 0"')
    expect(accountsSource).toContain('class="sp-account-rate-guard-pending-count"')
    expect(accountsSource).toContain('@pending-count-change="updateAccountRateGuardPendingCount"')
    expect(accountsSource).toContain('data-test="supplier-account-rate-guard-pending-count"')
    expect(accountsSource).toContain('@click="refreshAccountsWorkbench"')
    expect(accountsSource).toContain('async function refreshAccountsWorkbench()')
  })

  it('runs an independently implemented batch test for all filtered matched accounts', () => {
    expect(accountsSource).toContain('测试当前筛选')
    expect(accountsSource).toContain('type SupplierAccountFilterSnapshot = {')
    expect(accountsSource).toContain('quickFilter: AccountQuickFilterKey')
    expect(accountsSource).toContain('quickFilter: accountQuickFilter.value')
    expect(accountsSource).toContain('loadFilteredTestAccounts(snapshot: SupplierAccountFilterSnapshot)')
    expect(accountsSource).toContain('accountMatchesQuickFilter(account, snapshot.quickFilter)')
    expect(accountsSource).toContain('loadFilteredTestAccounts(snapshot)')
    expect(accountsSource).toContain('batchTestFilterSummary.value = snapshot.summary')
    expect(accountsSource).toContain('{{ batchTestFilterSummary }}')
    expect(accountsSource).toContain('page_size: SUPPLIER_BATCH_TEST_PAGE_SIZE')
    expect(accountsSource).toContain("account.local_account_match_status === 'matched'")
    expect(accountsSource).toContain('const uniqueTargets = new Map<number, SupplierBatchTestTarget>()')
    expect(accountsSource).toContain('uniqueTargets.has(localAccountID)')
    expect(accountsSource).toContain('startSupplierAccountBatchTest')
    expect(accountsSource).toContain('getSupplierAccountBatchTestJob')
    expect(accountsSource).toContain('cancelSupplierAccountBatchTestJob')
    expect(accountsSource).toContain('title="供应商账号批量测试"')
    expect(accountsSource).toContain('title="批量测试结果"')
    expect(accountsSource).toContain(':disabled="!batchTesting && (loading || batchTestPreparing || total === 0)"')
    expect(accountsSource).toContain("return status === 'queued' || status === 'running'")
  })

  it('uses a wide filtered batch-result view with failure-first ordering and platform colors', () => {
    expect(accountsSource).toContain("| 'failed_schedulable'")
    expect(accountsSource).toContain("| 'failed_unschedulable'")
    expect(accountsSource).toContain("| 'success_unschedulable'")
    expect(accountsSource).toContain("| 'success_upstream_disabled'")
    expect(accountsSource).toContain("| 'skipped'")
    expect(accountsSource).toContain("const batchTestResultFilter = ref<SupplierBatchResultFilter>('all')")
    expect(accountsSource).toContain('const batchTestResultFilterOptions = computed')
    expect(accountsSource).toContain('const filteredBatchTestResultItems = computed')
    expect(accountsSource).toContain('function batchTestIsSkipped(item: BatchAccountTestItem)')
    expect(accountsSource).toContain('function batchTestIsFailedSchedulable(item: BatchAccountTestItem)')
    expect(accountsSource).toContain('function batchTestIsFailedUnschedulable(item: BatchAccountTestItem)')
    expect(accountsSource).toContain('function batchTestIsSuccessUnschedulable(item: BatchAccountTestItem)')
    expect(accountsSource).toContain('function batchTestIsSuccessUpstreamDisabled(item: BatchAccountTestItem)')
    expect(accountsSource).toContain(':data-test="`supplier-batch-result-filter-${option.key}`"')
    expect(accountsSource).toContain('`batch-result-tab-${option.key}`')
    expect(accountsSource).toContain('v-for="item in filteredBatchTestResultItems"')
    expect(accountsSource).toContain("['sp-platform-badge', platformBadgeClass(")
    expect(accountsSource).toContain('width="full"')
    expect(accountsSource).toContain(':global(.modal-content:has(.sp-batch-result-dialog))')
    expect(accountsSource).toContain('width: min(1600px, calc(100vw - 32px))')
  })

  it('shows and switches schedulable state inside supplier batch-test results', () => {
    expect(accountsSource).toContain('schedulable: boolean')
    expect(accountsSource).toContain('providerEnabled: boolean')
    expect(accountsSource).toContain('batchTestItemSchedulable(item)')
    expect(accountsSource).toContain('失败但仍在调度')
    expect(accountsSource).toContain(':data-test="`supplier-batch-result-schedulable-toggle-${item.account_id}`"')
    expect(accountsSource).toContain('@click="toggleBatchTestItemSchedulable(item)"')
    expect(accountsSource).toContain('async function toggleBatchTestItemSchedulable(item: BatchAccountTestItem)')
    expect(accountsSource).toContain('adminAPI.accounts.setSchedulable(accountID, nextSchedulable)')
    expect(accountsSource).toContain('local_account_schedulable: schedulable')
    expect(accountsSource).toContain('.batch-result-schedule-status')
    expect(accountsSource).toContain('.batch-result-card-actions')
    expect(accountsSource).toContain('.batch-result-schedule-button')
    expect(accountsSource).toContain('.batch-result-risk-tag')
  })

  it('filters supplier batch results and updates schedulable state after switching', async () => {
    const wrapper = await mountSupplierAccounts()
    const view = wrapper.vm as unknown as {
      showBatchTestResultDialog: boolean
      batchTestTargets: Array<{
        accountID: number
        accountName: string
        platform: string
        schedulable: boolean
        providerEnabled: boolean
      }>
      batchTestResult: {
        job_id: string
        status: string
        total: number
        completed: number
        success: number
        failed: number
        results: Array<Record<string, unknown>>
      }
    }

    view.batchTestTargets = [
      {
        accountID: 101,
        accountName: '失败账号',
        platform: 'openai',
        schedulable: false,
        providerEnabled: true,
      },
      {
        accountID: 105,
        accountName: '禁用供应商成功账号',
        platform: 'anthropic',
        schedulable: true,
        providerEnabled: false,
      },
    ]
    view.batchTestResult = {
      job_id: 'supplier-batch-test',
      status: 'completed',
      total: 2,
      completed: 2,
      success: 1,
      failed: 1,
      results: [
        { account_id: 101, status: 'failed', latency_ms: 120, schedulable: false },
        { account_id: 105, status: 'success', latency_ms: 80, schedulable: true },
      ],
    }
    view.showBatchTestResultDialog = true
    await wrapper.vm.$nextTick()

    expect(wrapper.get('[data-test="supplier-batch-result-filter-failed_unschedulable"]').text())
      .toContain('失败且调度关闭1')
    expect(wrapper.get('[data-test="supplier-batch-result-filter-success_upstream_disabled"]').text())
      .toContain('成功且上游禁用1')

    await wrapper.get('[data-test="supplier-batch-result-filter-failed_unschedulable"]').trigger('click')
    expect(wrapper.findAll('.batch-result-card')).toHaveLength(1)
    expect(wrapper.get('.batch-result-schedule-status').text()).toBe('调度关闭')

    await wrapper.get('[data-test="supplier-batch-result-schedulable-toggle-101"]').trigger('click')
    await flushPromises()

    expect(supplierAccountMocks.setSchedulable).toHaveBeenCalledWith(101, true)
    expect(supplierAccountMocks.showSuccess).toHaveBeenCalledWith('账号调度已打开')
    expect(wrapper.get('[data-test="supplier-batch-result-filter-failed_unschedulable"]').text())
      .toContain('失败且调度关闭0')
    expect(wrapper.find('.batch-result-card').exists()).toBe(false)
  })
  it('matches the upstream batch-test result structure and button hierarchy', () => {
    expect(accountsSource).toContain('class="sp-batch-summary-metric accounts"')
    expect(accountsSource).toContain('class="sp-batch-summary-metric platforms"')
    expect(accountsSource).toContain("['sp-batch-test-platform-accent', platformAccentBarClass(summary.platform)]")
    expect(accountsSource).toContain('class="sp-button sp-batch-start-button"')
    expect(accountsSource).toContain('class="sync-confirm-summary"')
    expect(accountsSource).toContain('class="sync-confirm-body"')
    expect(accountsSource).toContain('class="sync-confirm-section"')
    expect(accountsSource).toContain('class="batch-result-toolbar"')
    expect(accountsSource).toContain('class="batch-result-list"')
    expect(accountsSource).toContain('batchTestItemTone(item.status),')
    expect(accountsSource).toContain("{ 'failed-schedulable': batchTestIsFailedSchedulable(item) }")
    expect(accountsSource).toContain('class="batch-result-button"')
    expect(accountsSource).toContain('class="batch-result-button batch-result-button-primary"')
    expect(accountsSource).toContain('.batch-result-button-primary')
    expect(accountsSource).toContain('background: #059669')
    expect(accountsSource).toContain('color: #fff')
  })

  it('uses semantic color layers for both supplier batch-test dialogs', () => {
    expect(accountsSource).toContain('class="sync-result-stat total"')
    expect(accountsSource).toContain('class="sync-result-stat completed"')
    expect(accountsSource).toContain('`batch-result-tab-${option.key}`')
    expect(accountsSource).toContain(':global(.modal-content:has(.sp-batch-test-dialog)),')
    expect(accountsSource).toContain(':global(.modal-content:has(.sp-batch-result-dialog)) {')
    expect(accountsSource).toContain('--sp-panel: #ffffff;')
    expect(accountsSource).toContain(':global(.dark .modal-content:has(.sp-batch-test-dialog)),')
    expect(accountsSource).toContain('--sp-panel: #172033;')
    expect(accountsSource).toContain('.sp-batch-test-dialog {')
    expect(accountsSource).toContain('.sp-batch-result-dialog {')
    expect(accountsSource).toContain('.sync-result-stat.total')
    expect(accountsSource).toContain('.sync-result-stat.completed')
    expect(accountsSource).toContain('.batch-result-card.success')
    expect(accountsSource).toContain('.batch-result-card.failed')
    expect(accountsSource).toContain('.batch-result-tab-failed.active')
    expect(accountsSource).toContain('color-mix(in srgb, var(--sp-green)')
    expect(accountsSource).toContain('color-mix(in srgb, var(--sp-red)')
  })

  it('compresses supplier batch-test result summary on mobile', () => {
    expect(accountsSource).toContain('@media (max-width: 640px)')
    expect(accountsSource).toContain(':global(.modal-overlay:has(.sp-batch-result-dialog))')
    expect(accountsSource).toContain(':global(.modal-content:has(.sp-batch-result-dialog))')
    expect(accountsSource).toContain('height: 100%')
    expect(accountsSource).toContain('.sp-batch-result-dialog .batch-result-scroll')
    expect(accountsSource).toContain('overflow: auto')
    expect(accountsSource).toContain('scroll-padding-bottom: 2rem')
    expect(accountsSource).toContain('.sp-batch-result-dialog .batch-result-list')
    expect(accountsSource).toContain('padding: 0.5rem 0.5rem 2rem')
    expect(accountsSource).toContain('.sp-batch-result-dialog .batch-result-hint')
    expect(accountsSource).toContain('display: none')
    expect(accountsSource).toContain('grid-template-columns: repeat(2, minmax(0, 1fr))')
    expect(accountsSource).toContain('env(safe-area-inset-bottom, 0px)')
  })

  it('declares supplier-account-specific batch-test API functions', () => {
    expect(supplierProviderDataSource).toContain('export async function startSupplierAccountBatchTest')
    expect(supplierProviderDataSource).toContain('export async function getSupplierAccountBatchTestJob')
    expect(supplierProviderDataSource).toContain('export async function cancelSupplierAccountBatchTestJob')
    expect(supplierProviderDataSource).toContain("'/admin/supplier-management/accounts/batch-test'")
    expect(supplierProviderDataSource).toContain('`/admin/supplier-management/accounts/batch-test/${jobID}`')
    expect(supplierProviderDataSource).toContain('`/admin/supplier-management/accounts/batch-test/${jobID}/cancel`')
    expect(supplierProviderDataSource).toContain('model_ids_by_account?: Record<number, string>')
    expect(accountsSource).toContain('selectedBatchTestModelsByAccount')
    expect(accountsSource).toContain('model_ids_by_account: modelIDsByAccount')
  })

  it('uses upstream-account semantics for the empty state', () => {
    expect(accountsSource).toContain('暂无上游账号数据')
    expect(accountsSource).toContain('请先同步供应商上游账号，或调整当前筛选条件。')
    expect(accountsSource).not.toContain('暂无本地账号数据')
  })
  it('uses full-filter summary cards and keeps group controls easy to scan', () => {
		expect(groupsSource).not.toContain('Supplier Group Matching')
		expect(groupsSource).not.toContain('<h1>分组管理</h1>')
		expect(groupsSource).not.toContain('对照最近一次采集到的上游分组与本地分组')
		expect(groupsSource).toContain('sp-filter-toolbar')
    expect(groupsSource).toContain('class="sp-filter-card-head"')
    expect(groupsSource).toContain('class="sp-filter-card-body"')
    expect(groupsSource).toContain('class="sp-filter-control')
    expect(groupsSource).toContain('筛选分组')
		expect(groupsSource).toContain('sp-filter-fields')
		expect(groupsSource).toContain('sp-filter-actions')
		expect(groupsSource).toContain('v-model="platformFilter"')
		expect(groupsSource).toContain('v-model="matchStatusFilter"')
		expect(groupsSource).toContain('v-model="rateStatusFilter"')
		expect(groupsSource).toContain(':searchable="true"')
    expect(groupsSource).toContain('resetGroupFilters')
    expect(groupsSource).toContain('canResetFilters')
    expect(groupsSource).toContain('handleGroupPageSizeChange')
    expect(groupsSource).toContain('pageSize = ref(20)')
    expect(groupsSource).toContain('@update:pageSize="handleGroupPageSizeChange"')
    expect(groupsSource).toContain(':show-page-size-selector="true"')
    expect(groupsSource).toContain("import StatCard from '@/components/common/StatCard.vue'")
    expect(groupsSource).toContain('<StatCard')
    expect(groupsSource).toContain('上游分组')
    expect(groupsSource).toContain('已匹配')
    expect(groupsSource).toContain('待匹配')
    expect(groupsSource).toContain('倒挂风险')
    expect(groupsSource).toContain('groupSummary')
    expect(groupsSource).toContain('result.summary')
    expect(groupsSource).toContain('matchedGroupRate')
    expect(groupsSource).toContain('unmatchedGroupRate')
    expect(groupsSource).not.toContain('var(--sp-bg)')
    expect(groupsSource).not.toContain('<article')
    expect(groupsSource).not.toContain('signalCards')
    const columns = [
      "{ key: 'provider_name', label: '供应商'",
      "{ key: 'name', label: '上游分组'",
      "{ key: 'rate_multiplier', label: '上游倍率'",
      "{ key: 'raw_status', label: '上游状态'",
      "{ key: 'local_group_name', label: '匹配本地分组'",
      "{ key: 'local_rate_multiplier', label: '本地分组倍率'",
      "{ key: 'rate_delta', label: '价差'",
      "{ key: 'account_count', label: '绑定账号'",
      "{ key: 'rate_status', label: '倍率状态'",
      "{ key: 'actions', label: '操作'",
    ]
    columns.forEach(column => expect(groupsSource).toContain(column))
    expect(groupsSource).toContain('修改后价差')
    expect(groupsSource).not.toContain('收益倍率')
    expect(groupsSource).not.toContain('formatProfitRate')
    columns.slice(1).forEach((column, index) => {
      expect(groupsSource.indexOf(columns[index])).toBeLessThan(groupsSource.indexOf(column))
    })
    expect(groupsSource).toContain('sp-console-shell')
    expect(groupsSource).toContain('sp-summary-grid')
		expect(groupsSource).toContain('sp-summary-filter')
		expect(groupsSource).toContain('applySummaryFilter')
		expect(groupsSource).toContain(':aria-pressed="isSummaryFilterActive')
    expect(groupsSource).toContain('sp-console-panel')
    expect(groupsSource).toContain('sp-table-shell')
    expect(groupsSource).toContain('height: min(64vh, 680px)')
    const mobileMediaIndex = groupsSource.indexOf('@media (max-width: 760px)')
    expect(groupsSource.indexOf('.sp-table-shell { height: auto;', mobileMediaIndex)).toBeGreaterThan(mobileMediaIndex)
		const reducedMotionIndex = groupsSource.indexOf('@media (prefers-reduced-motion: reduce)')
		const mobileStyles = groupsSource.slice(mobileMediaIndex, reducedMotionIndex)
		expect(mobileStyles).toContain('.sp-summary-grid { grid-template-columns: repeat(4, minmax(0, 1fr)); }')
		expect(mobileStyles).not.toContain('.sp-summary-grid { grid-template-columns: 1fr; }')
  })

  it('显示上游分组记录及其同步状态', () => {
    expect(groupsSource).not.toContain('activeFilter')
    expect(groupsSource).not.toContain("{ key: 'active'")
    expect(groupsSource).not.toContain('selected.active')
    expect(groupsSource).not.toContain('inactiveGroupCount')
    expect(groupsSource).not.toContain('失效记录')
    expect(groupsSource).toContain('group.active')
    expect(groupsSource).toContain('group.inactive_at')
  })

  it('uses existing dialogs and APIs for local-group operations', () => {
    expect(groupsSource).toContain("import BaseDialog from '@/components/common/BaseDialog.vue'")
    expect(groupsSource).toContain("import ConfirmDialog from '@/components/common/ConfirmDialog.vue'")
    expect(groupsSource).toContain('updateSupplierGroupMapping')
		expect(groupsSource).toContain('updateSupplierGroupRateGuard')
    expect(groupsSource).toContain('adminAPI.groups.create')
    expect(groupsSource).toContain('adminAPI.groups.update')
    expect(groupsSource).toContain('匹配分组')
    expect(groupsSource).toContain('新建分组')
    expect(groupsSource).toContain('调倍率')
    expect(groupsSource).toContain('更换本地分组')
    expect(groupsSource).toContain('取消关联')
		expect(groupsSource).toContain("{ key: 'rate_guard_status', label: '倍率守护'")
		expect(groupsSource).toContain('toggleRateGuard')
		expect(groupsSource).toContain('设为守护')
  })

  it('uses distinct supplier tones and the existing group platform palette', () => {
    expect(groupsSource).toContain("import GroupBadge from '@/components/common/GroupBadge.vue'")
    expect(groupsSource).toContain('<GroupBadge')
    expect(groupsSource).toContain('SUPPLIER_TONES')
    expect(groupsSource).toContain('supplierTone(group.provider_id)')
    expect(groupsSource).toContain('sp-supplier-chip')
    expect(groupsSource).toContain('groupPlatform(groupEffectivePlatform(group))')
    expect(groupsSource).toContain('UPSTREAM_GROUP_TONES')
    expect(groupsSource).toContain('upstreamGroupTone(group.upstream_group_key)')
    expect(groupsSource).toContain('sp-upstream-group-chip')
    expect(groupsSource).toContain(
      `<span :class="['sp-rate-value', platformTextClass(group.local_group_platform || '')]">`
    )
    expect(groupsSource).toContain(
      `class="sp-rate-value" :class="platformTextClass(groupEffectivePlatform(group))"`
    )
    expect(groupsSource).not.toContain('upstreamRateTone')
    expect(groupsSource).not.toContain('UPSTREAM_RATE_TONES')
    expect(groupsSource).not.toContain('getSupplierUpstreamRateBand')
    expect(groupsSource).not.toContain('.sp-rate-value.upstream')
    expect(groupsSource).toContain('{{ supplierTypeLabel(group.provider_id) }}</span>')
    expect(groupsSource).toContain('<span>#{{ group.provider_id }}</span>')
    expect(groupsSource).not.toContain('【{{ supplierTypeLabel(group.provider_id) }}】')
    expect(groupsSource).toContain('SUPPLIER_TYPE_TONES')
    expect(groupsSource).toContain('supplierTypeTone(group.provider_id)')
    expect(groupsSource).toContain('sp-provider-type')
    expect(groupsSource).toContain('【{{ upstreamPlatformLabel(group) }}】')
  })

  it('uses semantic themes for supplier group dialogs', () => {
    expect(groupsSource).toContain('sp-dialog-context match')
    expect(groupsSource).toContain('sp-dialog-context create')
    expect(groupsSource).toContain('sp-dialog-context rate')
    expect(groupsSource).toContain('sp-dialog-primary match')
    expect(groupsSource).toContain('sp-dialog-primary create')
    expect(groupsSource).toContain('sp-dialog-primary rate')
    expect(groupsSource).toContain('sp-dialog-primary log')
    expect(groupsSource).toContain('localRateDeltaTone')
    expect(groupsSource).toContain('.sp-match-preview-card.platform')
    expect(groupsSource).toContain('.sp-rate-recommendation.create')
    expect(groupsSource).toContain('.sp-rate-recommendation.danger')
    // 暗色覆盖必须写普通的 `.dark X`（scoped 块里的 `:global(.dark) X` 会被编译成裸 `.dark`，
    // 后代选择器整体丢失 ⇒ 暗色静默失效）。注意 `:global(.modal-content:has(...))` 那种
    // **整个选择器都包在括号里**的写法是合法的，不在禁止之列。
    expect(groupsSource).toContain('.dark .sp-dialog-context')
    expect(groupsSource.replace(/\/\*[\s\S]*?\*\//g, '')).not.toContain(':global(.dark)')
  })

  it('keeps supplier group dialog theme variables after teleport', () => {
    expect(groupsSource).toContain(':global(.modal-content:has(.sp-dialog-context))')
    expect(groupsSource).toContain('--sp-panel: #ffffff')
    expect(groupsSource).toContain('--sp-cyan: rgb(var(--color-primary-500))')
    expect(groupsSource).toContain('--sp-amber: #d97706')
    expect(groupsSource).toContain(':global(.modal-content:has(.sp-dialog-context.match))')
    expect(groupsSource).toContain(':global(.modal-content:has(.sp-dialog-context.rate))')
    expect(groupsSource).toContain('--sp-dialog-shell-accent')
  })

  it('adds supplier quick filters to the group table header', () => {
    expect(groupsSource).toContain('sp-provider-shortcuts')
    expect(groupsSource).toContain('quickProviderOptions')
    expect(groupsSource).toContain('selectProviderShortcut')
    expect(groupsSource).toContain(':aria-pressed="providerID === option.value"')
    expect(groupsSource).toContain('@click="selectProviderShortcut(option.value)"')
  })

  it('widens desktop supplier quick filters in the group table header', () => {
    expect(groupsSource).toContain('max-width: min(58vw, 52rem);')
  })

  it('supports toggling participation in automatic rate guard for a supplier group', () => {
    expect(groupsSource).toContain('updateSupplierGroupRateGuardEnabled')
    expect(groupsSource).toContain('toggleRateGuardEnabled')
    expect(groupsSource).toContain('参与守护')
    expect(groupsSource).toContain('已暂停参与')
    expect(groupsSource).toContain('保留守护来源，已暂停自动倍率调整')
    expect(supplierProviderDataSource).toContain('rate_guard_enabled')
    expect(supplierProviderDataSource).toContain('updateSupplierGroupRateGuardEnabled')
  })

  it('shows the back-to-top button only after scrolling and scrolls back on click', async () => {
    // 监听注册发生在 onMounted 里，所以必须在 mount 之前装上 spy
    const addSpy = vi.spyOn(window, 'addEventListener')
    const removeSpy = vi.spyOn(window, 'removeEventListener')
    const scrollYSpy = vi.spyOn(window, 'scrollY', 'get').mockReturnValue(0)
    const scrollToSpy = vi.spyOn(window, 'scrollTo').mockImplementation(() => {})

    const wrapper = await mountSupplierAccounts()

    try {
      // 顶部时不渲染：按钮不该留在 DOM 里，否则 Tab 会落到看不见的控件上
      expect(wrapper.find('[data-test="supplier-account-scroll-top"]').exists()).toBe(false)

      scrollYSpy.mockReturnValue(900)
      window.dispatchEvent(new Event('scroll'))
      await wrapper.vm.$nextTick()

      const button = wrapper.get('[data-test="supplier-account-scroll-top"]')
      expect(button.attributes('aria-label')).toBe('回到顶部')

      await button.trigger('click')
      expect(scrollToSpy).toHaveBeenCalledTimes(1)
      expect(scrollToSpy.mock.calls[0][0]).toMatchObject({ top: 0 })
    } finally {
      wrapper.unmount()
    }

    // 卸载必须解绑 window 监听，否则切换路由后仍会响应滚动
    const scrollListener = addSpy.mock.calls.find(([type]) => type === 'scroll')
    expect(scrollListener).toBeTruthy()
    expect(removeSpy.mock.calls.some(([type, handler]) => type === 'scroll' && handler === scrollListener![1]))
      .toBe(true)

    addSpy.mockRestore()
    removeSpy.mockRestore()
    scrollYSpy.mockRestore()
    scrollToSpy.mockRestore()
  })
})
