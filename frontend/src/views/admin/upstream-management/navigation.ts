import type { NavItem, SidebarTranslate } from '@/components/layout/nav'
import {
  DashboardIcon,
  FolderIcon,
  GlobeIcon,
  ServerIcon,
  ShieldIcon,
} from '@/components/layout/navIcons'
import { modelSquareUpstreamNavItem } from '@/views/admin/model-square/navigation'

export function upstreamManagementNavGroup(t: SidebarTranslate): NavItem {
  return {
    path: '/admin/upstream-management',
    label: t('nav.upstreamManagement'),
    icon: ServerIcon,
    hideInSimpleMode: true,
    expandOnly: true,
    children: [
      { path: '/admin/upstream-management', label: t('nav.upstreamOverview'), icon: DashboardIcon },
      { path: '/admin/upstream-management/automations', label: t('nav.upstreamAutomations'), icon: ShieldIcon },
      { path: '/admin/upstream-management/providers', label: t('nav.upstreamProviders'), icon: ServerIcon },
      { path: '/admin/upstream-management/groups', label: t('nav.upstreamGroups'), icon: FolderIcon },
      { path: '/admin/upstream-management/accounts', label: t('nav.upstreamAccounts'), icon: GlobeIcon },
      modelSquareUpstreamNavItem(t),
    ],
  }
}
