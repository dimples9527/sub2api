import type { NavItem, SidebarTranslate } from '@/components/layout/nav'
import { ShieldIcon } from '@/components/layout/navIcons'

export function modelDegradationUserNavItem(t: SidebarTranslate): NavItem {
  return {
    path: '/model-degradation',
    label: t('nav.modelDegradation'),
    icon: ShieldIcon,
    hideInSimpleMode: true,
  }
}

export function modelDegradationAdminNavItem(): NavItem {
  return { path: '/admin/model-degradation/schedules', label: '模型降智检测', icon: ShieldIcon }
}
