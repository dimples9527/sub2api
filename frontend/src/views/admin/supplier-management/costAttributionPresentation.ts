import type { SupplierAccountCostAttributionRow } from '@/api/admin/supplierAccountCost'

// 上游花费诊断的原因标签 / 语气 / 明细文案，花费诊断页与账号页弹窗共用，避免两处口径不一致。
export function costAttributionReasonTone(code: string): string {
  switch (code) {
    case 'idle_health_tests':
    case 'usage_extra_with_health_tests':
    case 'unbound_local_account':
    case 'usage_extra':
    case 'idle_no_usage':
      return 'warn'
    default:
      return 'good'
  }
}

export function costAttributionReasonLabel(code: string): string {
  switch (code) {
    case 'unbound_local_account':
      return '未绑定本地账号'
    case 'idle_health_tests':
      return '闲置·健康检查'
    case 'idle_no_usage':
      return '闲置·无记录消耗'
    case 'usage_extra_with_health_tests':
      return '用量外·含健康检查'
    case 'usage_extra':
      return '用量外·计费偏差'
    case 'normal_with_health_tests':
      return '正常·含健康检查'
    default:
      return '正常'
  }
}

export function costAttributionReasonDetail(
  row: SupplierAccountCostAttributionRow,
  formatCost: (value?: number | null) => string
): string {
  const models = row.health_models ? `（${row.health_models}）` : ''
  const healthText = row.health_test_count > 0
    ? `健康守护测试 ${row.health_test_count} 次${models}`
    : '无健康守护测试记录'
  switch (row.reason_code) {
    case 'unbound_local_account':
      return '未绑定本地账号，无法按本地用量折算；请检查账号绑定或上游是否被其他链路使用'
    case 'idle_health_tests':
      return `无本地用户用量，但有 ${healthText}`
    case 'idle_no_usage':
      return '无本地用户用量，也未见健康检查记录；疑似未记录的消耗或上游计费'
    case 'usage_extra_with_health_tests':
      return `本地用量之外多出 ${formatCost(row.extra_cost)}；当天 ${healthText}`
    case 'usage_extra':
      return `本地用量之外多出 ${formatCost(row.extra_cost)}；无健康检查记录，需核查上游计费或用量`
    case 'normal_with_health_tests':
      return `用量与上游成本基本匹配；当天 ${healthText}`
    default:
      return '用量与上游成本基本匹配'
  }
}
