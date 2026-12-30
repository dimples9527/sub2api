import { computed, type ComputedRef } from 'vue'
import { useI18n } from 'vue-i18n'

/**
 * 意见反馈模块自持文案，避免把业务文案写进框架全局 i18n。
 * 侧边栏菜单标题仅复用 nav.feedback 一项最小接入。
 */
export interface FeedbackTexts {
  title: string
  subtitle: string
  formTitle: string
  categoryLabel: string
  categories: Record<string, string>
  contentLabel: string
  contentPlaceholder: string
  contactLabel: string
  contactPlaceholder: string
  submit: string
  submitting: string
  reset: string
  mineTitle: string
  mineEmpty: string
  allTitle: string
  allEmpty: string
  tabAll: string
  tabMine: string
  anonymous: string
  status: Record<string, string>
  charCount: string
  contentTooShort: string
  success: string
  hint: string
  adminTitle: string
  adminSubtitle: string
  allStatus: string
  allCategories: string
  keywordPlaceholder: string
  search: string
  searchReset: string
  adminEmpty: string
  totalCount: string
  statusUpdated: string
  prevPage: string
  nextPage: string
  pageInfo: string
  userLabel: string
  statusLabel: string
  updatedAt: string
}

const TEXTS: Record<'zh' | 'en', FeedbackTexts> = {
  zh: {
    title: '意见反馈',
    subtitle: '你的每一条建议，都会帮助我们做得更好',
    formTitle: '提交反馈',
    categoryLabel: '反馈类型',
    categories: {
      suggestion: '功能建议',
      bug: '问题反馈',
      experience: '体验优化',
      other: '其他'
    },
    contentLabel: '反馈内容',
    contentPlaceholder: '请描述你遇到的问题或希望改进的地方（至少 5 个字，最多 2000 字）',
    contactLabel: '联系方式（选填）',
    contactPlaceholder: '邮箱或 QQ，方便我们进一步联系你',
    submit: '提交反馈',
    submitting: '提交中...',
    reset: '清空',
    mineTitle: '我的反馈记录',
    mineEmpty: '还没有提交过反馈，欢迎留下你的建议',
    allTitle: '全部反馈',
    allEmpty: '还没有任何反馈，欢迎留下你的第一条建议',
    tabAll: '全部反馈',
    tabMine: '我的反馈',
    anonymous: '匿名用户',
    status: {
      pending: '待处理',
      processing: '处理中',
      resolved: '已处理',
      closed: '已关闭'
    },
    charCount: '{count} / 2000',
    contentTooShort: '反馈内容至少需要 5 个字',
    success: '反馈已提交，感谢你的支持',
    hint: '如需即时沟通，也可通过侧边栏底部的「加入交流群」联系管理员。',
    adminTitle: '意见反馈管理',
    adminSubtitle: '查看用户反馈并更新处理状态',
    allStatus: '全部状态',
    allCategories: '全部类型',
    keywordPlaceholder: '搜索反馈内容、联系方式或用户名',
    search: '查询',
    searchReset: '重置',
    adminEmpty: '暂无符合条件的反馈记录',
    totalCount: '共 {count} 条',
    statusUpdated: '反馈状态已更新',
    prevPage: '上一页',
    nextPage: '下一页',
    pageInfo: '第 {page} / {pages} 页',
    userLabel: '提交用户',
    statusLabel: '处理状态',
    updatedAt: '更新于'
  },
  en: {
    title: 'Feedback',
    subtitle: 'Every suggestion helps us make the panel better',
    formTitle: 'Submit Feedback',
    categoryLabel: 'Category',
    categories: {
      suggestion: 'Feature Suggestion',
      bug: 'Bug Report',
      experience: 'UX Improvement',
      other: 'Other'
    },
    contentLabel: 'Details',
    contentPlaceholder: 'Describe the issue or improvement (5 to 2000 characters)',
    contactLabel: 'Contact (optional)',
    contactPlaceholder: 'Email or QQ so we can follow up',
    submit: 'Submit Feedback',
    submitting: 'Submitting...',
    reset: 'Clear',
    mineTitle: 'My Feedback',
    mineEmpty: 'No submissions yet — feel free to share your ideas',
    allTitle: 'All Feedback',
    allEmpty: 'No feedback yet — be the first to share an idea',
    tabAll: 'All Feedback',
    tabMine: 'My Feedback',
    anonymous: 'Anonymous',
    status: {
      pending: 'Pending',
      processing: 'In Progress',
      resolved: 'Resolved',
      closed: 'Closed'
    },
    charCount: '{count} / 2000',
    contentTooShort: 'Please enter at least 5 characters',
    success: 'Feedback submitted. Thank you!',
    hint: 'For a quicker conversation, use "Join Community" at the bottom of the sidebar.',
    adminTitle: 'Feedback Management',
    adminSubtitle: 'Review user feedback and update handling status',
    allStatus: 'All Statuses',
    allCategories: 'All Categories',
    keywordPlaceholder: 'Search content, contact, or username',
    search: 'Search',
    searchReset: 'Reset',
    adminEmpty: 'No feedback matches the current filters',
    totalCount: '{count} total',
    statusUpdated: 'Feedback status updated',
    prevPage: 'Previous',
    nextPage: 'Next',
    pageInfo: 'Page {page} / {pages}',
    userLabel: 'Submitted by',
    statusLabel: 'Status',
    updatedAt: 'Updated'
  }
}

export function useFeedbackI18n(): { t: ComputedRef<FeedbackTexts> } {
  const { locale } = useI18n()
  const t = computed<FeedbackTexts>(() => {
    const current = String(locale?.value ?? 'zh').toLowerCase()
    return current.startsWith('zh') ? TEXTS.zh : TEXTS.en
  })
  return { t }
}
