import type { NavItem, SidebarTranslate } from '@/components/layout/nav'
import { CalendarIcon, CogIcon, OrderListIcon, ShieldIcon } from '@/components/layout/navIcons'

export function checkInUserNavItem(t: SidebarTranslate): NavItem {
  return {
    path: '/check-in',
    label: t('nav.checkIn'),
    icon: CalendarIcon,
    hideInSimpleMode: true,
  }
}

export function checkInAdminNavGroup(t: SidebarTranslate): NavItem {
  return {
    path: '/admin/check-in',
    label: '签到管理',
    icon: CalendarIcon,
    expandOnly: true,
    children: [
      { path: '/admin/check-in-config', label: t('admin.checkInConfig.title'), icon: CalendarIcon },
      { path: '/admin/check-in-records', label: t('admin.checkInRecords.title'), icon: OrderListIcon },
      { path: '/admin/check-in-suspicious', label: t('admin.checkInSuspicious.title'), icon: ShieldIcon },
      { path: '/admin/qq-bot-checkin', label: t('admin.checkInConfig.qqTitle'), icon: CogIcon },
      { path: '/admin/check-in-engagement', label: t('admin.checkInEngagement.title'), icon: CogIcon },
    ],
  }
}
