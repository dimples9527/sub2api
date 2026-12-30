import { h } from 'vue'
import type { NavItem, SidebarTranslate } from '@/components/layout/nav'

/** 意见反馈图标（与侧边栏其他 Heroicons 描边图标保持一致）。 */
const FeedbackIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M8.625 12a.375.375 0 11-.75 0 .375.375 0 01.75 0zm0 0H8.25m4.125 0a.375.375 0 11-.75 0 .375.375 0 01.75 0zm0 0H12m4.125 0a.375.375 0 11-.75 0 .375.375 0 01.75 0zm0 0h-.375M21 12c0 4.556-4.03 8.25-9 8.25a9.764 9.764 0 01-2.555-.337A5.972 5.972 0 015.41 20.97a5.969 5.969 0 01-.474-.065 4.48 4.48 0 00.978-2.025c.09-.457-.133-.901-.467-1.226C3.93 16.178 3 14.189 3 12c0-4.556 4.03-8.25 9-8.25s9 3.694 9 8.25z'
        })
      ]
    )
}

/** 用户端意见反馈菜单入口（非框架业务代码，框架侧只在 AppSidebar 挂一行）。 */
export function feedbackUserNavItem(t: SidebarTranslate): NavItem {
  return {
    path: '/feedback',
    label: t('nav.feedback'),
    icon: FeedbackIcon
  }
}

/** 管理端意见反馈处理菜单入口。 */
export function feedbackAdminNavItem(t: SidebarTranslate): NavItem {
  return {
    path: '/admin/feedback',
    label: t('nav.feedback'),
    icon: FeedbackIcon
  }
}
