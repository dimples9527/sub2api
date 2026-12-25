import type { AdminSectionTab } from '@/components/admin/adminSectionTabs'

export const modelPlatformTabs: AdminSectionTab[] = [
  { label: '分组平台', to: '/admin/model-monitor/platform-overrides' },
  { label: '自定义平台', to: '/admin/model-monitor/custom-platforms' },
]

export const modelDegradationTabs: AdminSectionTab[] = [
  { label: '定时测试配置', to: '/admin/model-degradation/schedules' },
  { label: '测试结果', to: '/admin/model-degradation/scheduled-results' },
  { label: '默认题库维护', to: '/admin/model-degradation/task-presets' },
  { label: '历史可见性', to: '/admin/model-degradation/history-visibility' },
]
