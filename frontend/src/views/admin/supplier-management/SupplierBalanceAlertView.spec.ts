import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const source = readFileSync(
  resolve(process.cwd(), 'src/views/admin/supplier-management/SupplierBalanceAlertView.vue'),
  'utf8'
)

describe('SupplierBalanceAlertView', () => {
  it('uses the supplier layout and shared controls for the balance alert workflow', () => {
    expect(source).toContain('<SupplierModuleLayout>')
    expect(source).toContain('<DataTable')
    expect(source).toContain('<Pagination')
    expect(source).toContain('<Toggle')
    expect(source).toContain('<BaseDialog')
    expect(source).toContain('scanSupplierBalanceAlerts')
    expect(source).toContain('updateSupplierBalanceAlertConfig')
  })

  it('exposes provider configuration, event history, and scan feedback', () => {
    expect(source).toContain('供应商余额预警')
    expect(source).toContain('余额预警事件')
    expect(source).toContain('手动扫描')
    expect(source).toContain('cooldown_seconds')
    expect(source).toContain('last_scan_status')
  })

  it('provides resolved-event deletion with an active-event guard', () => {
    expect(source).toContain('deleteSupplierBalanceAlertEvent')
    expect(source).toContain('删除余额预警事件')
    expect(source).toContain("row.status === 'resolved'")
    expect(source).toContain(":disabled=\"row.status !== 'resolved' || deletingEventId !== null\"")
    expect(source).toContain('window.confirm')
    expect(source).toContain('if (!(await loadEvents())) return')
    expect(source).toContain('Math.ceil(eventTotal.value / eventPageSize.value)')
  })

  it('does not report a scan as fully refreshed when event loading fails', () => {
    expect(source).toContain('const [globalSettings, configResult, eventsLoaded]')
    expect(source).toContain('if (!eventsLoaded) return false')
    expect(source).toContain('if (!(await loadAll())) return')
  })

  it('applies supplier type preset colors and alert preset tones', () => {
    expect(source).toContain("sub2api: 'type-sub2api'")
    expect(source).toContain('providerNameTypeClass(row.provider_type)')
    expect(source).toContain('providerNameTypeStyle(row.provider_type)')
    expect(source).toContain('function providerNameTypeStyle')
    expect(source).toContain("function eventBalanceTone(event: SupplierBalanceAlertEvent): string")
    expect(source).toContain("return event.event_type === 'balance_recovered' ? 'sp-balance-alert-recovered' : 'sp-balance-alert-low'")
    expect(source).toContain("function thresholdTone(config: SupplierBalanceAlertConfig): string")
    expect(source).toContain("return isActiveLowConfig(config) ? 'sp-balance-alert-low' : 'sp-balance-alert-muted'")
    expect(source).toContain("function eventThresholdTone(event: SupplierBalanceAlertEvent): string")
    expect(source).toContain('.sp-balance-alert-recovered { color: var(--sp-green)')
    expect(source).toContain('.sp-balance-alert-muted { color: var(--sp-muted)')
  })

  it('exposes depletion-expected configuration and event details', () => {
    expect(source).toContain("value: 'balance_depletion_expected'")
    expect(source).toContain('depletion_enabled')
    expect(source).toContain('depletion_window_minutes')
    expect(source).toContain('depletion_minutes')
    expect(source).toContain('depletion_min_drop')
    expect(source).toContain('function depletionDetail')
    expect(source).toContain('depletion_triggered')
  })

  it('keeps manual close guarded and uses the global success toast after closing', () => {
    const closeStart = source.indexOf('function closeConfigDialog')
    const saveStart = source.indexOf('async function saveConfig')
    const closeBody = source.slice(closeStart, saveStart)
    const saveEnd = source.indexOf('async function toggleConfig', saveStart)
    const saveBody = source.slice(saveStart, saveEnd)
    expect(closeBody).toContain('if (savingProviderId.value !== null) return')
    const closeAt = saveBody.indexOf('forceCloseConfigDialog()')
    const toastAt = saveBody.indexOf('appStore.showSuccess(')
    expect(closeAt).toBeGreaterThan(-1)
    expect(toastAt).toBeGreaterThan(closeAt)
    expect(source).toContain("import { useAppStore } from '@/stores/app'")
    expect(source).not.toContain('data-test="balance-alert-toast"')
  })

  it('exposes a global depletion master switch with per-provider overrides', () => {
    expect(source).toContain('data-test="depletion-global-section"')
    expect(source).toContain('getSupplierBalanceDepletionGlobalSettings')
    expect(source).toContain('updateSupplierBalanceDepletionGlobalSettings')
    expect(source).toContain('预计耗尽预警总开关')
    expect(source).toContain("value: 'inherit'")
    expect(source).toContain("value: 'enabled'")
    expect(source).toContain("value: 'disabled'")
    expect(source).toContain('depletion_enabled_override')
    expect(source).toContain('depletion_window_seconds_override')
    expect(source).toContain('depletion_minutes_override')
    expect(source).toContain('depletion_min_drop_override')
    expect(source).toContain('总开关关闭')
    expect(source).toContain('仅作波动过滤：窗口内余额下降不足该金额直接跳过')
    expect(source).toContain('按该速率推算余额将在此时长内耗尽时才触发预警')
    expect(source).toContain('预计耗尽 ≤ 预计耗尽阈值')
    expect(source).toContain('data-test="depletion-global-toggle"')
    expect(source).toContain('const globalExpanded = ref(false)')
    expect(source).toContain('v-if="globalExpanded && globalForm.enabled"')
    expect(source).toContain('grid-template-columns: repeat(3, minmax(0, 1fr))')
  })

  it('moves overview stats into clickable filter tags in the config table header', () => {
    expect(source).not.toContain('sp-balance-alert-metrics')
    expect(source).toContain('sp-balance-alert-stat-tags')
    expect(source).toContain('v-for="tag in configStatTags"')
    expect(source).toContain('@click="setConfigFilter(tag.key)"')
    expect(source).toContain(":data-test=\"`config-stat-${tag.key}`\"")
    expect(source).toContain("key: 'all' as const, label: '供应商数'")
    expect(source).toContain("key: 'enabled' as const, label: '已启用预警'")
    expect(source).toContain("key: 'low' as const, label: '活动低余额'")
    expect(source).toContain("key: 'error' as const, label: '最近扫描失败'")
    expect(source).toContain("key: 'disabled' as const, label: '已停用供应商'")
    expect(source).toContain('disabledProviderCount')
    expect(source).toContain("case 'disabled':")
    expect(source).toContain(':data="filteredConfigs"')
    expect(source).toContain("configFilter.value = configFilter.value === key && key !== 'all' ? 'all' : key")
  })

  it('grays out all cells of disabled providers', () => {
    expect(source).toContain('const disabledCellClass = (config: SupplierBalanceAlertConfig) =>')
    expect(source).toContain("config.provider_enabled ? '' : 'sp-balance-alert-disabled-cell'")
    expect(source).toContain('.sp-balance-alert-disabled-cell {')
    expect(source).toContain('filter: grayscale(1);')
    expect(source.match(/disabledCellClass\(row\)/g)?.length).toBeGreaterThanOrEqual(8)
  })

  it('enables header sorting on comparable configuration columns', () => {
    for (const key of ['provider_name', 'last_balance', 'threshold', 'enabled', 'cooldown_seconds', 'last_scan_status']) {
      expect(source).toContain(`{ key: '${key}', label:`)
    }
    const columnsStart = source.indexOf('const configColumns: Column[]')
    const columnsEnd = source.indexOf('const eventColumns: Column[]', columnsStart)
    const configColumnsSource = source.slice(columnsStart, columnsEnd)
    expect(configColumnsSource.match(/sortable: true/g)?.length).toBe(6)
    expect(source).toContain('default-sort-key="enabled"')
    expect(source).toContain('default-sort-order="asc"')
  })

  it('supports inline threshold editing and saving with toast feedback', () => {
    expect(source).toContain('v-if="editingProviderId === row.provider_id"')
    expect(source).toContain('@click="startInlineThreshold(row)"')
    expect(source).toContain('@enter="saveInlineThreshold(row)"')
    expect(source).toContain('@click="saveInlineThreshold(row)"')
    expect(source).toContain('@click="cancelInlineThreshold"')
    expect(source).toContain('async function saveInlineThreshold')
    expect(source).toContain('await updateSupplierBalanceAlertConfig(config.provider_id, {')
    expect(source).toContain('appStore.showSuccess(`${config.provider_name}预警阈值已保存`)')
    expect(source).toContain("appStore.showError('余额阈值必须是大于或等于 0 的数字')")
    expect(source).toContain('appStore.showError(extractApiErrorMessage(err, \'保存余额预警阈值失败\'))')
    expect(source).not.toContain('data-test="balance-alert-toast"')
  })

  it('shows effective depletion params and distinguishes overrides from global inheritance', () => {
    expect(source).toContain('const minutes = config.depletion_minutes || global.depletion_minutes || 60')
    expect(source).toContain('config.depletion_window_seconds || global.window_seconds || 1800')
    expect(source).toContain('const hasParamOverride =')
    expect(source).toContain("? '参数覆盖'")
    expect(source).toContain(": '跟随全局'")
    expect(source).toContain('最小下降 ${formatBalance(config.depletion_min_drop)}')
  })
})
