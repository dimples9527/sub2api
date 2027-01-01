import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const viewPath = resolve(process.cwd(), 'src/views/admin/supplier-management/SupplierMissingKeyGroupsView.vue')
const source = readFileSync(viewPath, 'utf8')
const tabsSource = readFileSync(
  resolve(process.cwd(), 'src/components/admin/supplier-management/supplierSectionTabs.ts'),
  'utf8',
)
const routerSource = readFileSync(resolve(process.cwd(), 'src/router/index.ts'), 'utf8')

describe('供应商账号管理 · 未创建密钥分组页签', () => {
  it('在账号视图页签与路由中注册入口', () => {
    expect(tabsSource).toContain("{ label: '未创建密钥分组', to: '/admin/supplier-management/missing-key-groups' }")
    expect(routerSource).toContain("path: '/admin/supplier-management/missing-key-groups'")
    expect(routerSource).toContain("component: () => import('@/views/admin/supplier-management/SupplierMissingKeyGroupsView.vue')")
    expect(source).toContain('active="/admin/supplier-management/missing-key-groups"')
    expect(source).toContain(':tabs="supplierAccountTabs"')
  })

  it('顶部两组筛选标签默认选中已启用供应商与未创建密钥上游分组，并传递服务端筛选参数', () => {
    expect(source).toContain("const providerScope = ref<ProviderScope>('enabled')")
    expect(source).toContain("const viewMode = ref<ViewMode>('missing')")
    expect(source).toContain("{ value: 'enabled', label: '已启用供应商' }")
    expect(source).toContain("{ value: 'all', label: '全部供应商' }")
    expect(source).toContain("{ value: 'missing', label: '未创建密钥上游分组' }")
    expect(source).toContain("{ value: 'all_groups', label: '供应商所有分组' }")
    expect(source).toContain("provider_enabled: providerScope.value === 'enabled' ? true : undefined")
    expect(source).toContain("key_status: keyStatusFilter.value || undefined")
    expect(source).toContain("const keyStatusFilter = ref<KeyStatusFilter>('not_created')")
    expect(source).toContain("const groupScope = ref<GroupScope>('active')")
  })

  it('切换查看模式联动密钥状态筛选，重置恢复默认', () => {
    const setViewMode = source.match(/function setViewMode\(mode: ViewMode\) \{[\s\S]*?\n\}/)?.[0] ?? ''
    expect(setViewMode).toContain("keyStatusFilter.value = mode === 'missing' ? 'not_created' : ''")
    // 切换查看模式时保持当前供应商标签筛选（含「全部供应商」），只联动密钥状态。
    expect(setViewMode).not.toContain('providerID.value')
    expect(setViewMode).not.toContain('providerScope.value')
    expect(source).toContain("viewMode.value = value === 'not_created' ? 'missing' : 'all_groups'")
    const resetFilters = source.match(/function resetFilters\(\) \{[\s\S]*?\n\}/)?.[0] ?? ''
    expect(resetFilters).toContain("setProviderScope('enabled')")
    expect(resetFilters).toContain("setViewMode('missing')")
    expect(resetFilters).toContain("groupScope.value = 'active'")
  })

  it('列表按供应商分节展示，区块可折叠并给出小计和启用状态', () => {
    expect(source).toContain('providerSections')
    expect(source).toContain('visibleSections')
    expect(source).toContain('missingKeyCount')
    expect(source).toContain('groupCount')
    expect(source).toContain('toggleSection(section.providerId)')
    expect(source).toContain("section.enabled ? '已启用' : '已停用'")
    expect(source).toContain('mk-section-head')
    expect(source).toContain('mk-row mk-row-head')
  })

  it('聚焦上游分组与同名密钥，不展示本地分组映射', () => {
    for (const column of [
      '上游分组',
      '推荐上游密钥 / 本地账号匹配',
      '上游状态 / 倍率',
      '上游密钥状态',
      '同步信息',
      '操作',
    ]) {
      expect(source).toContain(column)
    }
    expect(source).not.toContain('local_group_name')
    expect(source).not.toContain('GroupBadge')
    expect(source).toContain('expectedKeyName(group)')
    expect(source).toContain('expectedLocalAccountName(group)')
    expect(source).toContain('account_name_prefix')
    expect(source).toContain('platformBadgeClass(effectivePlatform(group))')
    expect(source).toContain('formatRate(group.rate_multiplier)')
    expect(source).toContain('groupSyncLabel(group.group_sync_status)')
    expect(source).toContain('accountSyncLabel(group.key_sync_status)')
  })

  it('密钥状态区分已创建/未创建/无法确认，不再把已创建误显示为无法确认', () => {
    expect(source).toContain("if (group.key_status === 'created') return '已创建密钥'")
    expect(source).toContain("if (group.key_status === 'not_created') return '未创建密钥'")
    expect(source).toContain("return '无法确认'")
    expect(source).toContain("if (group.key_status === 'created') return 'good'")
    expect(source).toContain("if (group.key_status === 'not_created') return 'warn'")
    expect(source).toContain(':class="keyStatusTone(group)"')
    expect(source).toContain('{{ keyStatusLabel(group) }}')
    expect(source).toContain("if (group.key_status === 'created') return '上游已有同名活跃密钥'")
    expect(source).toContain("if (group.key_status === 'not_created') return '尚无同名活跃密钥'")
  })

  it('本地账号列按命名规则展示匹配结果，命中时显示实际本地账号名', () => {
    expect(source).toContain('local_account_match_status')
    expect(source).toContain('local_account_match_count')
    expect(source).toContain('local_account_name')
    expect(source).toContain('localAccountMatchTone(group)')
    expect(source).toContain('localAccountMatchBadge(group)')
    expect(source).toContain('localAccountMatchText(group)')
    expect(source).toContain('localAccountMatchTitle(group)')
    expect(source).toContain("if (group.local_account_match_status === 'matched') return '本地账号已存在'")
    expect(source).toContain("return `匹配冲突（${group.local_account_match_count || 0}）`")
    expect(source).toContain("return '本地未找到'")
    expect(source).toContain('`本地账号：${name}`')
    expect(source).toContain('`命中 ${group.local_account_match_count || 0} 个本地账号`')
    expect(source).toContain('`推荐：${expectedLocalAccountName(group) || \'—\'}`')
    expect(source).toContain('.sp-match-badge.matched {')
    expect(source).toContain('.sp-match-badge.unmatched {')
    expect(source).toContain('.sp-match-badge.conflict {')
  })

  it('供应商筛选改为胶囊标签选择，覆盖全部供应商与具体供应商', () => {
    expect(source).toContain('class="mk-provider-tags" role="group" aria-label="按供应商筛选"')
    expect(source).toContain('v-for="option in providerOptions"')
    expect(source).toContain(':class="{ active: providerID === option.value }"')
    expect(source).toContain('@click="providerID = option.value"')
    expect(source).toContain('`missing-key-provider-filter-${option.value}`')
    expect(source).toContain("{ value: 0, label: '全部供应商' }")
    expect(source).not.toContain('v-model="providerID"')
    expect(source).toContain('.mk-provider-tag.active {')
  })

  it('点击供应商名称在新窗口打开对应供应商配置，折叠箭头仍独立控制折叠', () => {
    expect(source).toContain("import { useRouter } from 'vue-router'")
    expect(source).toContain('const router = useRouter()')
    expect(source).toContain('openProviderInNewTab(section.providerId)')
    expect(source).toContain('`missing-key-provider-open-${section.providerId}`')
    expect(source).toContain("router.resolve({ name: 'AdminSupplierProviders', query: { provider_id: String(id) } }).href")
    expect(source).toContain("window.open(href, '_blank', 'noopener,noreferrer')")
    expect(source).toContain('toggleSection(section.providerId)')
    expect(source).toContain('mk-section-identity')
  })

  it('分组名/推荐密钥名/本地账号匹配文案跟随平台类型配色', () => {
    expect(source).toContain('{{ localAccountMatchText(group) }}')
    expect(source).toContain('const platform = effectivePlatform(group)')
    expect(source).toContain("'--mk-platform-color': resolvePlatformColor(platform)")
    expect(source).toContain("from '@/utils/customPlatformColors'")
    expect(source).toContain('updateCustomPlatformColors(list)')
    expect(source.match(/class="[^"]*mk-platform-text[^"]*"/g)?.length).toBe(3)
    expect(source).toContain('.mk-platform-text {')
    expect(source).toContain('color: color-mix(in srgb, var(--mk-platform-color, var(--sp-text)) 82%, var(--sp-text));')
  })

  it('行内「上游账号」改为弹窗，支持同步密钥与统一 Toast 反馈', () => {
    expect(source).toContain('SupplierProviderAccountsDialog')
    expect(source).toContain('openAccountsDialog(group.provider_id)')
    expect(source).not.toContain("router.push('/admin/supplier-management/accounts')")
    expect(source).toContain("syncProvider(providerId, 'accounts')")
    expect(source).toContain('appStore.showSuccess(')
    expect(source).toContain("appStore.showError(extractApiErrorMessage(err, '加载上游分组失败'))")
    expect(source).toContain("appStore.showError(extractApiErrorMessage(err, '同步上游密钥失败'))")
  })

  it('仅使用现有组件，筛选控件以 sr-only 提供无障碍名称且不叠加 sp-search 边框', () => {
    expect(source).toContain("import Input from '@/components/common/Input.vue'")
    expect(source).toContain("import Select, { type SelectOption } from '@/components/common/Select.vue'")
    expect(source).toContain("import SupplierProviderAccountsDialog from '@/components/admin/supplier-management/SupplierProviderAccountsDialog.vue'")
    expect(source).toContain('class="sr-only"')
    expect(source).toContain('role="group"')
    expect(source).not.toContain('sp-search')
    expect(source).not.toContain('sp-alert')
    expect(source).not.toContain('sp-toast')
  })
})
