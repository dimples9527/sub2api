import type { NavItem, SidebarTranslate } from '@/components/layout/nav'
import { CogIcon, SignalIcon } from '@/components/layout/navIcons'
import { modelDegradationAdminNavItem } from '@/features/model-degradation/nav'

export function modelMonitorUserNavItem(t: SidebarTranslate): NavItem {
  return {
    path: '/model-monitor-local.html',
    label: t('nav.modelMonitor'),
    icon: SignalIcon,
    external: true,
  }
}

export function modelMonitorAdminNavGroup(): NavItem {
  return {
    path: '/admin/model-monitor',
    label: '模型监控',
    icon: SignalIcon,
    hideInSimpleMode: true,
    expandOnly: true,
    children: [
      { path: '/model-monitor-local.html', label: '监控看板', icon: SignalIcon, external: true },
      { path: '/admin/model-monitor/platform-overrides', label: '平台配置', icon: CogIcon },
      { path: '/admin/model-monitor/group-health', label: '分组健康监测', icon: SignalIcon },
      modelDegradationAdminNavItem(),
    ],
  }
}
