import type { NavItem, SidebarTranslate } from '@/components/layout/nav'
import { CogIcon, ShieldIcon, TrophyIcon } from '@/components/layout/navIcons'

export function leaderboardUserNavItem(t: SidebarTranslate, isVisible: () => boolean): NavItem {
  return {
    path: '/leaderboards',
    label: t('leaderboard.title'),
    icon: TrophyIcon,
    hideInSimpleMode: true,
    featureFlag: isVisible,
  }
}

export function leaderboardAdminNavGroup(t: SidebarTranslate): NavItem {
  return {
    path: '/admin/leaderboards',
    label: t('leaderboard.settings.title'),
    icon: TrophyIcon,
    hideInSimpleMode: true,
    expandOnly: true,
    children: [
      { path: '/admin/leaderboards/access', label: t('leaderboard.access.menu'), icon: ShieldIcon },
      { path: '/admin/leaderboards/rules', label: t('leaderboard.rules.menu'), icon: CogIcon },
    ],
  }
}
