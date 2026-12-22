import type { NavItem, SidebarTranslate } from '@/components/layout/nav'
import { ServerIcon } from '@/components/layout/navIcons'

export function modelSquareUserNavItem(t: SidebarTranslate): NavItem {
  return {
    path: '/model-square',
    label: t('nav.modelSquare'),
    icon: ServerIcon,
    hideInSimpleMode: true,
  }
}

export function modelSquareConfigNavItem(): NavItem {
  return {
    path: '/admin/model-square/config',
    label: '模型广场配置',
    icon: ServerIcon,
    hideInSimpleMode: true,
  }
}

export function modelSquareUpstreamNavItem(t: SidebarTranslate): NavItem {
  return {
    path: '/admin/upstream-management/model-square',
    label: t('nav.modelSquare'),
    icon: ServerIcon,
  }
}
