import type { NavItem } from '@/components/layout/nav'
import {
  BellIcon,
  ChartIcon,
  DashboardIcon,
  ExternalLinkIcon,
  FolderIcon,
  GlobeIcon,
  ServerIcon,
  ShieldIcon,
} from '@/components/layout/navIcons'

export function supplierManagementNavGroup(): NavItem {
  return {
    path: '/admin/supplier-management',
    label: '供应商管理',
    icon: ServerIcon,
    hideInSimpleMode: true,
    expandOnly: true,
    children: [
      { path: '/admin/supplier-management', label: '上游运维总览', icon: DashboardIcon },
      { path: '/admin/supplier-management/automations', label: '上游自动化任务', icon: ShieldIcon },
      { path: '/admin/supplier-management/providers', label: '供应商列表', icon: ServerIcon },
      { path: '/admin/supplier-management/groups', label: '上游分组映射与倍率', icon: FolderIcon },
      { path: '/admin/supplier-management/accounts', label: '上游账号与监控绑定', icon: GlobeIcon },
      { path: '/admin/supplier-management/account-health', label: '上游账号健康监测', icon: ChartIcon },
      { path: '/admin/supplier-management/cost-reviews', label: '上游成本分析', icon: ChartIcon },
      { path: '/admin/supplier-management/notifications', label: '供应商通知配置', icon: BellIcon },
      { path: '/admin/supplier-management/captcha-settings', label: '上游打码设置', icon: ShieldIcon },
      { path: 'https://ops.sunshinefastlink.top/', label: '上游运维平台', icon: ExternalLinkIcon, external: true },
    ],
  }
}
