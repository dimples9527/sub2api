import type { AdminSectionTab } from '@/components/admin/adminSectionTabs'

export const supplierProviderTabs: AdminSectionTab[] = [
  { label: '供应商列表', to: '/admin/supplier-management/providers' },
  { label: '余额预警', to: '/admin/supplier-management/balance-alert' },
]

export const supplierAccountTabs: AdminSectionTab[] = [
  { label: '上游账号', to: '/admin/supplier-management/accounts' },
  { label: '监控项绑定', to: '/admin/supplier-management/monitor-bindings' },
  { label: '未创建密钥分组', to: '/admin/supplier-management/missing-key-groups' },
]

export const supplierCostTabs: AdminSectionTab[] = [
  { label: '上游成本核对', to: '/admin/supplier-management/cost-reviews' },
  { label: '账号成本明细', to: '/admin/supplier-management/account-costs' },
  { label: '上游花费诊断', to: '/admin/supplier-management/cost-attribution' },
]
