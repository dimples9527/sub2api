/**
 * Vue Router configuration for Sub2API frontend
 * Defines all application routes with lazy loading and navigation guards
 */

import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { useAdminSettingsStore } from '@/stores/adminSettings'
import { useAdminComplianceStore } from '@/stores/adminCompliance'
import { useNavigationLoadingState } from '@/composables/useNavigationLoading'
import { useRoutePrefetch } from '@/composables/useRoutePrefetch'
import { getSetupStatus } from '@/api/setup'
import { resolveCompletedSetupRedirectPath } from './setupRedirect'
import { resolveRouteDocumentTitle } from './title'

/**
 * Route definitions with lazy loading
 */
const routes: RouteRecordRaw[] = [
  // ==================== Setup Routes ====================
  {
    path: '/setup',
    name: 'Setup',
    component: () => import('@/views/setup/SetupWizardView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Setup'
    }
  },

  // ==================== Public Routes ====================
  {
    path: '/home',
    name: 'Home',
    component: () => import('@/views/HomeView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Home'
    }
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/auth/LoginView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Login',
      titleKey: 'home.login'
    }
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/auth/RegisterView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Register',
      titleKey: 'auth.createAccount'
    }
  },
  {
    path: '/email-verify',
    name: 'EmailVerify',
    component: () => import('@/views/auth/EmailVerifyView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Verify Email'
    }
  },
  {
    path: '/auth/callback',
    name: 'OAuthCallback',
    alias: '/auth/oauth/callback',
    component: () => import('@/views/auth/OAuthCallbackView.vue'),
    meta: {
      requiresAuth: false,
      title: 'OAuth Callback',
      titleKey: 'auth.oauthCallbackPageTitle'
    }
  },
  {
    path: '/auth/linuxdo/callback',
    name: 'LinuxDoOAuthCallback',
    component: () => import('@/views/auth/LinuxDoCallbackView.vue'),
    meta: {
      requiresAuth: false,
      title: 'LinuxDo OAuth Callback',
      titleKey: 'auth.linuxdoCallbackPageTitle'
    }
  },
  {
    path: '/auth/wechat/callback',
    name: 'WeChatOAuthCallback',
    component: () => import('@/views/auth/WechatCallbackView.vue'),
    meta: {
      requiresAuth: false,
      title: 'WeChat OAuth Callback',
      titleKey: 'auth.wechatCallbackPageTitle'
    }
  },
  {
    path: '/auth/wechat/payment/callback',
    name: 'WeChatPaymentOAuthCallback',
    component: () => import('@/views/auth/WechatPaymentCallbackView.vue'),
    meta: {
      requiresAuth: false,
      title: 'WeChat Payment Callback',
      titleKey: 'auth.wechatPaymentCallbackPageTitle'
    }
  },
  {
    path: '/auth/dingtalk/callback',
    name: 'DingTalkOAuthCallback',
    component: () => import('@/views/auth/DingTalkCallbackView.vue'),
    meta: {
      requiresAuth: false,
      title: 'DingTalk OAuth Callback',
      titleKey: 'auth.dingtalkCallbackPageTitle'
    }
  },
  {
    path: '/auth/dingtalk/email-completion',
    name: 'dingtalk-email-completion',
    component: () => import('@/views/auth/DingTalkEmailCompletionView.vue'),
    meta: {
      requiresAuth: false,
      title: 'DingTalk Email Completion'
    }
  },
  {
    path: '/auth/oidc/callback',
    name: 'OIDCOAuthCallback',
    component: () => import('@/views/auth/OidcCallbackView.vue'),
    meta: {
      requiresAuth: false,
      title: 'OIDC OAuth Callback',
      titleKey: 'auth.oidcCallbackPageTitle'
    }
  },
  {
    path: '/forgot-password',
    name: 'ForgotPassword',
    component: () => import('@/views/auth/ForgotPasswordView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Forgot Password',
      titleKey: 'auth.forgotPasswordTitle'
    }
  },
  {
    path: '/reset-password',
    name: 'ResetPassword',
    component: () => import('@/views/auth/ResetPasswordView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Reset Password'
    }
  },
  {
    path: '/key-usage',
    name: 'KeyUsage',
    component: () => import('@/views/KeyUsageView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Key Usage',
    }
  },
  {
    path: '/legal/:documentId',
    name: 'LegalDocument',
    component: () => import('@/views/public/LegalDocumentView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Legal Document'
    }
  },
  {
    path: '/model-plaza',
    name: 'ModelPlaza',
    component: () => import('@/views/ModelPlazaView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Model Plaza',
      titleKey: 'modelPlaza.title'
    }
  },

  // ==================== User Routes ====================
  {
    path: '/',
    redirect: () => {
      const authStore = useAuthStore()
      if (authStore.isAuthenticated && authStore.isAdmin) {
        return '/admin/dashboard'
      }
      return '/dashboard'
    }
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/views/user/DashboardView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Dashboard',
      titleKey: 'dashboard.title',
      descriptionKey: 'dashboard.welcomeMessage'
    }
  },
  {
    path: '/keys',
    name: 'Keys',
    component: () => import('@/views/user/KeysView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'API Keys',
      titleKey: 'keys.title',
      descriptionKey: 'keys.description'
    }
  },
  {
    path: '/batch-image',
    name: 'BatchImageGuide',
    alias: '/docs/batch-image',
    component: () => import('@/views/user/BatchImageGuideView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Batch Image Guide',
      titleKey: 'batchImageGuide.title',
      descriptionKey: 'batchImageGuide.description'
    }
  },
  {
    path: '/usage',
    name: 'Usage',
    component: () => import('@/views/user/UsageView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Usage Records',
      titleKey: 'usage.title',
      descriptionKey: 'usage.description'
    }
  },
  {
    path: '/image',
    name: 'ImageGeneration',
    component: () => import('@/views/user/ImageStudioView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Image Generation',
      titleKey: 'imageGeneration.title',
      descriptionKey: 'imageGeneration.description'
    }
  },
  {
    path: '/redeem',
    name: 'Redeem',
    component: () => import('@/views/user/RedeemView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Redeem Code',
      titleKey: 'redeem.title',
      descriptionKey: 'redeem.description'
    }
  },
  {
    path: '/affiliate',
    name: 'Affiliate',
    component: () => import('@/views/user/AffiliateView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Affiliate',
      titleKey: 'affiliate.title',
      descriptionKey: 'affiliate.description'
    }
  },
  {
    path: '/check-in',
    name: 'CheckIn',
    component: () => import('@/views/user/CheckInView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Check-in Center',
      titleKey: 'checkin.title',
      descriptionKey: 'checkin.subtitle'
    }
  },
  {
    path: '/leaderboards',
    name: 'Leaderboards',
    component: () => import('@/features/leaderboard/LeaderboardView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      requiresLeaderboardAccess: true,
      title: 'Leaderboards',
      titleKey: 'leaderboard.title',
      descriptionKey: 'leaderboard.subtitle'
    }
  },
  {
    path: '/theme',
    name: 'ThemeWorkshop',
    component: () => import('@/views/user/ThemeWorkshopView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Theme Workshop',
      titleKey: 'theme.title',
      descriptionKey: 'theme.subtitle'
    }
  },
  {
    path: '/feedback',
    name: 'Feedback',
    component: () => import('@/features/feedback/FeedbackView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Feedback',
      titleKey: 'nav.feedback'
    }
  },
  {
    path: '/available-channels',
    name: 'UserAvailableChannels',
    component: () => import('@/views/user/AvailableChannelsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Available Channels',
      titleKey: 'availableChannels.title',
      descriptionKey: 'availableChannels.description'
    }
  },
  {
    path: '/settings/mcp',
    name: 'MCP',
    component: () => import('@/views/user/MCPView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'MCP Connection',
      titleKey: 'mcp.title',
      descriptionKey: 'mcp.description'
    }
  },
  {
    path: '/oauth/mcp/authorize',
    name: 'MCPOAuthAuthorize',
    component: () => import('@/views/auth/MCPOAuthAuthorizeView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Authorize MCP Application',
      titleKey: 'mcp.consentTitle'
    }
  },
  {
    path: '/model-degradation',
    name: 'ModelDegradation',
    component: () => import('@/views/user/ModelDegradationView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Model Degradation Check',
      titleKey: 'modelDegradation.title',
      descriptionKey: 'modelDegradation.description'
    }
  },
  {
    path: '/model-square',
    name: 'ModelSquare',
    component: () => import('@/views/admin/upstream-management/ModelSquareView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Model Square',
      titleKey: 'admin.modelSquare.title',
      descriptionKey: 'admin.modelSquare.description'
    }
  },
  {
    path: '/profile',
    name: 'Profile',
    component: () => import('@/views/user/ProfileView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Profile',
      titleKey: 'profile.title',
      descriptionKey: 'profile.description'
    }
  },
  {
    path: '/subscriptions',
    name: 'Subscriptions',
    component: () => import('@/views/user/SubscriptionsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'My Subscriptions',
      titleKey: 'userSubscriptions.title',
      descriptionKey: 'userSubscriptions.description',
      requiresSubscription: true
    }
  },
  {
    path: '/purchase',
    name: 'PurchaseSubscription',
    component: () => import('@/views/user/PaymentView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Purchase Subscription',
      titleKey: 'nav.buySubscription',
      descriptionKey: 'purchase.description',
      requiresPayment: true
    }
  },
  {
    path: '/orders',
    name: 'OrderList',
    component: () => import('@/views/user/UserOrdersView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'My Orders',
      titleKey: 'nav.myOrders',
      requiresPayment: true
    }
  },
  {
    path: '/help',
    name: 'HelpCenter',
    component: () => import('@/views/user/HelpView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Help Docs',
      titleKey: 'nav.helpCenter'
    }
  },
  {
    path: '/payment/qrcode',
    name: 'PaymentQRCode',
    component: () => import('@/views/user/PaymentQRCodeView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Payment',
      titleKey: 'payment.qr.scanToPay',
      requiresPayment: true
    }
  },
  {
    path: '/payment/result',
    name: 'PaymentResult',
    component: () => import('@/views/user/PaymentResultView.vue'),
    meta: {
      requiresAuth: false,
      requiresAdmin: false,
      title: 'Payment Result',
      titleKey: 'payment.result.title',
      requiresPayment: false
    }
  },
  {
    path: '/payment/stripe',
    name: 'StripePayment',
    component: () => import('@/views/user/StripePaymentView.vue'),
    meta: {
      requiresAuth: false,
      requiresAdmin: false,
      title: 'Stripe Payment',
      titleKey: 'payment.stripePay',
      requiresPayment: false
    }
  },
  {
    path: '/payment/airwallex',
    name: 'AirwallexPayment',
    component: () => import('@/views/user/AirwallexPaymentView.vue'),
    meta: {
      requiresAuth: false,
      requiresAdmin: false,
      title: 'Airwallex Payment',
      titleKey: 'payment.airwallexPay',
      requiresPayment: false
    }
  },
  {
    path: '/payment/stripe-popup',
    name: 'StripePopup',
    component: () => import('@/views/user/StripePopupView.vue'),
    meta: {
      requiresAuth: false,
      requiresAdmin: false,
      title: 'Payment',
      requiresPayment: false
    }
  },
  {
    path: '/custom/:id',
    name: 'CustomPage',
    component: () => import('@/views/user/CustomPageView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Custom Page',
      titleKey: 'customPage.title',
    }
  },

  // ==================== Admin Routes ====================
  {
    path: '/admin',
    redirect: '/admin/dashboard'
  },
  {
    path: '/admin/dashboard',
    name: 'AdminDashboard',
    component: () => import('@/views/admin/DashboardView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Admin Dashboard',
      titleKey: 'admin.dashboard.title',
      descriptionKey: 'admin.dashboard.description'
    }
  },
  {
    path: '/admin/ops',
    name: 'AdminOps',
    component: () => import('@/views/admin/ops/OpsDashboard.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Ops Monitoring',
      titleKey: 'admin.ops.title',
      descriptionKey: 'admin.ops.description'
    }
  },
  {
    path: '/admin/audit-logs',
    name: 'AdminAuditLogs',
    component: () => import('@/views/admin/AuditLogView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Audit Logs',
      titleKey: 'admin.audit.title',
      descriptionKey: 'admin.audit.description'
    }
  },
  {
    path: '/admin/users',
    name: 'AdminUsers',
    component: () => import('@/views/admin/UsersView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'User Management',
      titleKey: 'admin.users.title',
      descriptionKey: 'admin.users.description'
    }
  },
  {
    path: '/admin/groups',
    name: 'AdminGroups',
    component: () => import('@/views/admin/GroupsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Group Management',
      titleKey: 'admin.groups.title',
      descriptionKey: 'admin.groups.description'
    }
  },
  {
    path: '/admin/channels',
    redirect: '/admin/channels/pricing'
  },
  {
    path: '/admin/channels/pricing',
    name: 'AdminChannels',
    component: () => import('@/views/admin/ChannelsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Channel Management',
      titleKey: 'admin.channels.title',
      descriptionKey: 'admin.channels.description'
    }
  },
  {
    path: '/admin/channels/monitor',
    name: 'AdminChannelMonitor',
    component: () => import('@/views/admin/ChannelMonitorView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Channel Monitor',
      titleKey: 'admin.channelMonitor.title',
      descriptionKey: 'admin.channelMonitor.description'
    }
  },
  {
    path: '/monitor',
    name: 'ChannelStatus',
    component: () => import('@/views/user/ChannelStatusView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: false,
      title: 'Channel Status',
      titleKey: 'nav.channelStatus'
    }
  },
  {
    path: '/admin/subscriptions',
    name: 'AdminSubscriptions',
    component: () => import('@/views/admin/SubscriptionsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Subscription Management',
      titleKey: 'admin.subscriptions.title',
      descriptionKey: 'admin.subscriptions.description'
    }
  },
  {
    path: '/admin/accounts',
    name: 'AdminAccounts',
    component: () => import('@/views/admin/AccountsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Account Management',
      titleKey: 'admin.accounts.title',
      descriptionKey: 'admin.accounts.description'
    }
  },
  {
    path: '/admin/plugins',
    name: 'AdminPlugins',
    component: () => import('@/views/admin/PluginsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Plugin Management',
      titleKey: 'admin.plugins.title',
      descriptionKey: 'admin.plugins.description'
    }
  },
  {
    path: '/admin/upstream-management',
    name: 'AdminUpstreamDashboard',
    component: () => import('@/views/admin/upstream-management/UpstreamDashboardView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Upstream Operations',
      titleKey: 'admin.upstreamDashboard.title',
      descriptionKey: 'admin.upstreamDashboard.description'
    }
  },
  {
    path: '/admin/upstream-management/providers',
    name: 'AdminUpstreamProviders',
    component: () => import('@/views/admin/upstream-management/UpstreamProvidersView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Upstream Management',
      titleKey: 'admin.upstreamProviders.title',
      descriptionKey: 'admin.upstreamProviders.description'
    }
  },
  {
    path: '/admin/upstream-management/automations',
    name: 'AdminUpstreamAutomations',
    component: () => import('@/views/admin/upstream-management/UpstreamAutomationCenterView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Upstream Automations',
      titleKey: 'admin.upstreamAutomations.title',
      descriptionKey: 'admin.upstreamAutomations.description'
    }
  },
  {
    path: '/admin/upstream-management/groups',
    name: 'AdminUpstreamGroups',
    component: () => import('@/views/admin/upstream-management/UpstreamGroupsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Upstream Groups',
      titleKey: 'admin.upstreamGroups.title',
      descriptionKey: 'admin.upstreamGroups.description'
    }
  },
  {
    path: '/admin/upstream-management/accounts',
    name: 'AdminUpstreamAccounts',
    component: () => import('@/views/admin/upstream-management/UpstreamAccountsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Upstream Accounts',
      titleKey: 'admin.upstreamAccounts.title',
      descriptionKey: 'admin.upstreamAccounts.description'
    }
  },
  {
    path: '/admin/upstream-management/model-square',
    name: 'AdminModelSquare',
    component: () => import('@/views/admin/upstream-management/ModelSquareView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Model Square',
      titleKey: 'admin.modelSquare.title',
      descriptionKey: 'admin.modelSquare.description'
    }
  },
  {
    path: '/admin/supplier-management',
    name: 'AdminSupplierDashboard',
    component: () => import('@/views/admin/supplier-management/SupplierDashboardView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '供应商运维驾驶舱'
    }
  },
  {
    path: '/admin/supplier-management/automations',
    name: 'AdminSupplierAutomations',
    component: () => import('@/views/admin/supplier-management/SupplierAutomationView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '供应商自动化任务中心'
    }
  },
  {
    path: '/admin/supplier-management/providers',
    name: 'AdminSupplierProviders',
    component: () => import('@/views/admin/supplier-management/SupplierProvidersView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '供应商管理'
    }
  },
  {
    path: '/admin/supplier-management/groups',
    name: 'AdminSupplierGroups',
    component: () => import('@/views/admin/supplier-management/SupplierGroupsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '供应商分组管理'
    }
  },
  {
    path: '/admin/supplier-management/accounts',
    name: 'AdminSupplierAccounts',
    component: () => import('@/views/admin/supplier-management/SupplierAccountsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '供应商上游账号'
    }
  },
  {
    path: '/admin/supplier-management/account-health',
    name: 'SupplierAccountHealth',
    component: () => import('@/views/admin/supplier-management/SupplierAccountHealthView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '账号健康趋势'
    }
  },
  {
    path: '/admin/supplier-management/monitor-bindings',
    name: 'AdminSupplierMonitorBindings',
    component: () => import('@/views/admin/supplier-management/SupplierMonitorBindingsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '供应商监控绑定'
    }
  },
  {
    path: '/admin/supplier-management/missing-key-groups',
    name: 'AdminSupplierMissingKeyGroups',
    component: () => import('@/views/admin/supplier-management/SupplierMissingKeyGroupsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '未创建密钥分组'
    }
  },

  {
    path: '/admin/supplier-management/balance-alert',
    name: 'AdminSupplierBalanceAlert',
    component: () => import('@/views/admin/supplier-management/SupplierBalanceAlertView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '供应商余额预警'
    }
  },
  {
    path: '/admin/supplier-management/cost-reviews',
    name: 'AdminSupplierCostReviews',
    component: () => import('@/views/admin/supplier-management/SupplierCostReviewView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '供应商上游成本核对'
    }
  },
  {
    path: '/admin/supplier-management/account-costs',
    name: 'AdminSupplierAccountCosts',
    component: () => import('@/views/admin/supplier-management/SupplierAccountCostsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '账号成本明细'
    }
  },
  {
    path: '/admin/supplier-management/cost-attribution',
    name: 'AdminSupplierCostAttribution',
    component: () => import('@/views/admin/supplier-management/SupplierCostAttributionView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '上游花费诊断'
    }
  },
  {
    path: '/admin/supplier-management/notifications',
    name: 'AdminSupplierNotifications',
    component: () => import('@/views/admin/supplier-management/SupplierNotificationView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '供应商通知配置'
    }
  },
  {
    path: '/admin/supplier-management/captcha-settings',
    name: 'AdminSupplierCaptchaSettings',
    component: () => import('@/views/admin/supplier-management/SupplierCaptchaSettingsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '上游打码设置'
    }
  },
  {
    path: '/admin/model-monitor/platform-overrides',
    name: 'AdminModelMonitorPlatformOverrides',
    component: () => import('@/views/admin/model-monitor/PlatformOverridesView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '模型监控平台配置'
    }
  },
  {
    path: '/admin/model-monitor/group-health',
    name: 'AdminModelMonitorGroupHealth',
    component: () => import('@/views/admin/model-monitor/GroupHealthTrendView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '分组健康趋势'
    }
  },
  {
    path: '/admin/model-monitor/custom-platforms',
    name: 'AdminCustomPlatforms',
    component: () => import('@/views/admin/model-monitor/CustomPlatformsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '自定义平台管理'
    }
  },
  {
    path: '/admin/model-degradation/history-visibility',
    name: 'AdminModelDegradationHistoryVisibility',
    component: () => import('@/views/admin/model-degradation/HistoryVisibilityView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '降智检测历史可见性'
    }
  },
  {
    path: '/admin/model-degradation/schedules',
    name: 'AdminModelDegradationSchedules',
    component: () => import('@/views/admin/model-degradation/ScheduleConfigView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '定时测试配置'
    }
  },
  {
    path: '/admin/model-degradation/scheduled-results',
    name: 'AdminModelDegradationScheduledResults',
    component: () => import('@/views/admin/model-degradation/ScheduledResultReviewView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '定时测试结果'
    }
  },
  {
    path: '/admin/model-degradation/task-presets',
    name: 'AdminModelDegradationTaskPresets',
    component: () => import('@/views/admin/model-degradation/TaskPresetConfigView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '降智检测默认题库'
    }
  },
  {
    path: '/admin/model-square/config',
    name: 'AdminModelSquareConfig',
    component: () => import('@/views/admin/model-square/ModelSquareConfigView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: '模型广场配置'
    }
  },
  {
    path: '/admin/announcements',
    name: 'AdminAnnouncements',
    component: () => import('@/views/admin/AnnouncementsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Announcements',
      titleKey: 'admin.announcements.title',
      descriptionKey: 'admin.announcements.description'
    }
  },
  {
    path: '/admin/feedback',
    name: 'AdminFeedback',
    component: () => import('@/features/feedback/AdminFeedbackView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Feedback',
      titleKey: 'nav.feedback'
    }
  },
  {
    path: '/admin/proxies',
    name: 'AdminProxies',
    component: () => import('@/views/admin/ProxiesView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Proxy Management',
      titleKey: 'admin.proxies.title',
      descriptionKey: 'admin.proxies.description'
    }
  },
  {
    path: '/admin/redeem',
    name: 'AdminRedeem',
    component: () => import('@/views/admin/RedeemView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Redeem Code Management',
      titleKey: 'admin.redeem.title',
      descriptionKey: 'admin.redeem.description'
    }
  },
  {
    path: '/admin/promo-codes',
    name: 'AdminPromoCodes',
    component: () => import('@/views/admin/PromoCodesView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Promo Code Management',
      titleKey: 'admin.promo.title',
      descriptionKey: 'admin.promo.description'
    }
  },
  {
    path: '/admin/settings',
    name: 'AdminSettings',
    component: () => import('@/views/admin/SettingsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'System Settings',
      titleKey: 'admin.settings.title',
      descriptionKey: 'admin.settings.description'
    }
  },
  {
    path: '/admin/risk-control',
    name: 'AdminRiskControl',
    component: () => import('@/views/admin/RiskControlView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Risk Control',
      titleKey: 'admin.riskControl.title',
      descriptionKey: 'admin.riskControl.description',
      requiresRiskControl: true
    }
  },
  {
    path: '/admin/prompt-audit',
    name: 'AdminPromptAudit',
    component: () => import('@/features/prompt-audit/PromptAuditView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Prompt Audit',
      titleKey: 'admin.promptAudit.title',
      descriptionKey: 'admin.promptAudit.description',
      requiresRiskControl: true
    }
  },
  {
    path: '/admin/usage',
    name: 'AdminUsage',
    component: () => import('@/views/admin/UsageView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Usage Records',
      titleKey: 'admin.usage.title',
      descriptionKey: 'admin.usage.description'
    }
  },
  {
    path: '/admin/affiliates',
    redirect: '/admin/affiliates/invites'
  },
  {
    path: '/admin/affiliates/invites',
    name: 'AdminAffiliateInvites',
    component: () => import('@/views/admin/affiliates/AdminAffiliateInvitesView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Affiliate Invite Records',
      titleKey: 'nav.affiliateInviteRecords',
      descriptionKey: 'admin.affiliates.invitesDescription'
    }
  },
  {
    path: '/admin/affiliates/rebates',
    name: 'AdminAffiliateRebates',
    component: () => import('@/views/admin/affiliates/AdminAffiliateRebatesView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Affiliate Rebate Records',
      titleKey: 'nav.affiliateRebateRecords',
      descriptionKey: 'admin.affiliates.rebatesDescription'
    }
  },
  {
    path: '/admin/affiliates/transfers',
    name: 'AdminAffiliateTransfers',
    component: () => import('@/views/admin/affiliates/AdminAffiliateTransfersView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Affiliate Transfer Records',
      titleKey: 'nav.affiliateTransferRecords',
      descriptionKey: 'admin.affiliates.transfersDescription'
    }
  },


  // ==================== Payment Admin Routes ====================
  {
    path: '/admin/orders/dashboard',
    name: 'AdminPaymentDashboard',
    component: () => import('@/views/admin/orders/AdminPaymentDashboardView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Payment Dashboard',
      titleKey: 'nav.paymentDashboard',
      requiresPayment: true
    }
  },
  {
    path: '/admin/orders',
    name: 'AdminOrders',
    component: () => import('@/views/admin/orders/AdminOrdersView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Order Management',
      titleKey: 'nav.orderManagement',
      requiresPayment: true
    }
  },
  {
    path: '/admin/orders/plans',
    name: 'AdminPaymentPlans',
    component: () => import('@/views/admin/orders/AdminPaymentPlansView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Subscription Plans',
      titleKey: 'nav.paymentPlans',
      requiresPayment: true
    }
  },
  {
    path: '/admin/orders/recharge-promo',
    name: 'AdminRechargePromo',
    component: () => import('@/views/admin/orders/RechargePromoView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Holiday Recharge Promotion',
      titleKey: 'nav.rechargePromo',
      requiresPayment: true
    }
  },

  {
    path: '/admin/check-in-config',
    name: 'AdminCheckInConfig',
    component: () => import('@/views/admin/CheckInConfigView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Check-in Rewards',
      titleKey: 'admin.checkInConfig.title'
    }
  },

  {
    path: '/admin/check-in-records',
    name: 'AdminCheckInRecords',
    component: () => import('@/views/admin/CheckInRecordsView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Check-in Activity Log',
      titleKey: 'admin.checkInRecords.title'
    }
  },

  {
    path: '/admin/check-in-suspicious',
    name: 'AdminCheckInSuspicious',
    component: () => import('@/views/admin/CheckInSuspiciousView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'High-frequency check-ins without recharge',
      titleKey: 'admin.checkInSuspicious.title'
    }
  },

  {
    path: '/admin/qq-bot-checkin',
    name: 'AdminQQBotCheckInConfig',
    component: () => import('@/views/admin/QQBotCheckInConfigView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'QQ Bot Check-in',
      titleKey: 'admin.checkInConfig.qqTitle',
      descriptionKey: 'admin.checkInConfig.qqDescription'
    }
  },

  {
    path: '/admin/check-in-engagement',
    name: 'AdminCheckInEngagementConfig',
    component: () => import('@/views/admin/CheckInEngagementConfigView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Check-in engagement settings',
      titleKey: 'admin.checkInEngagement.title',
      descriptionKey: 'admin.checkInEngagement.description'
    }
  },

  {
    path: '/admin/leaderboards/access',
    name: 'AdminLeaderboardAccessConfig',
    component: () => import('@/features/leaderboard/admin/LeaderboardAccessConfigView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Leaderboard visibility settings',
      titleKey: 'leaderboard.access.title',
      descriptionKey: 'leaderboard.access.description'
    }
  },
  {
    path: '/admin/leaderboards/rules',
    name: 'AdminLeaderboardRuleConfig',
    component: () => import('@/features/leaderboard/admin/LeaderboardRuleConfigView.vue'),
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Leaderboard masking rules',
      titleKey: 'leaderboard.rules.title',
      descriptionKey: 'leaderboard.rules.description'
    }
  },

  // ==================== 404 Not Found ====================
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/NotFoundView.vue'),
    meta: {
      title: '404 Not Found'
    }
  }
]

/**
 * Create router instance
 */
const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
  scrollBehavior(_to, _from, savedPosition) {
    // Scroll to saved position when using browser back/forward
    if (savedPosition) {
      return savedPosition
    }
    // Scroll to top for new routes
    return { top: 0 }
  }
})

/**
 * Navigation guard: Authentication check
 */
let authInitialized = false

// 初始化导航加载状态和预加载
const navigationLoading = useNavigationLoadingState()
// 延迟初始化预加载，传入 router 实例
let routePrefetch: ReturnType<typeof useRoutePrefetch> | null = null
const BACKEND_MODE_ALLOWED_PATHS = ['/login', '/key-usage', '/setup', '/payment/result', '/payment/airwallex', '/legal']
const BACKEND_MODE_CALLBACK_PATHS = [
  '/auth/callback',
  '/auth/linuxdo/callback',
  '/auth/dingtalk/callback',
  '/auth/dingtalk/email-completion',
  '/auth/oidc/callback',
  '/auth/wechat/callback',
  '/auth/wechat/payment/callback',
]
const BACKEND_MODE_PENDING_AUTH_PATHS = ['/register', '/email-verify']

function isBackendModePublicRouteAllowed(path: string, hasPendingAuthSession: boolean): boolean {
  if (BACKEND_MODE_ALLOWED_PATHS.some((allowedPath) => path === allowedPath || path.startsWith(allowedPath))) {
    return true
  }

  if (BACKEND_MODE_CALLBACK_PATHS.some((callbackPath) => path === callbackPath)) {
    return true
  }

  if (hasPendingAuthSession && BACKEND_MODE_PENDING_AUTH_PATHS.some((allowedPath) => path === allowedPath)) {
    return true
  }

  return false
}

router.beforeEach(async (to, _from, next) => {
  // 开始导航加载状态
  navigationLoading.startNavigation()

  const authStore = useAuthStore()

  // Restore auth state from localStorage on first navigation (page refresh)
  if (!authInitialized) {
    authStore.checkAuth()
    authInitialized = true
  }

  // Set page title
  const appStore = useAppStore()
  const adminSettingsStore = useAdminSettingsStore()
  const customMenuItems = [
    ...(appStore.cachedPublicSettings?.custom_menu_items ?? []),
    ...(authStore.isAdmin ? adminSettingsStore.customMenuItems : []),
  ]
  document.title = resolveRouteDocumentTitle(to, appStore.siteName, customMenuItems)

  // Check if route requires authentication
  const requiresAuth = to.meta.requiresAuth !== false // Default to true
  const requiresAdmin = to.meta.requiresAdmin === true

  if (to.path === '/setup') {
    try {
      const status = await getSetupStatus()
      if (!status.needs_setup) {
        next(resolveCompletedSetupRedirectPath(authStore.isAuthenticated, authStore.isAdmin))
        return
      }
    } catch {
      // If setup status cannot be determined, keep the setup page reachable.
    }
  }

  // If route doesn't require auth, allow access
  if (!requiresAuth) {
    // If already authenticated and trying to access login/register, redirect to appropriate dashboard
    if (authStore.isAuthenticated && (to.path === '/login' || to.path === '/register')) {
      // In backend mode, non-admin users should NOT be redirected away from login
      // (they are blocked from all protected routes, so redirecting would cause a loop)
      if (appStore.backendModeEnabled && !authStore.isAdmin) {
        next()
        return
      }
      // Admin users go to admin dashboard, regular users go to user dashboard
      next(authStore.isAdmin ? '/admin/dashboard' : '/dashboard')
      return
    }
    // Model Plaza:公开路由但受「启用开关 + 可选强制登录」双重控制(后端同口径 fail-closed)
    if (to.path === '/model-plaza') {
      if (!appStore.publicSettingsLoaded) {
        try {
          await appStore.fetchPublicSettings()
        } catch (error) {
          console.warn('Failed to load public settings in route guard', error)
        }
      }
      const plazaSettings = appStore.cachedPublicSettings
      // 仅在设置成功加载且明确为 false 时拦截(瞬时加载失败视为未知,由后端 404 兜底)
      if (appStore.publicSettingsLoaded && plazaSettings?.model_plaza_enabled === false) {
        next(
          authStore.isAuthenticated
            ? authStore.isAdmin
              ? '/admin/dashboard'
              : '/dashboard'
            : '/home'
        )
        return
      }
      if (!authStore.isAuthenticated) {
        next({ path: '/login', query: { redirect: to.fullPath } })
        return
      }
      // 模型广场页面仅允许管理员查看，普通用户回到用户首页。
      if (!authStore.isAdmin) {
        next('/dashboard')
        return
      }
    }
    // Backend mode: block public pages for unauthenticated users (except login, key-usage, setup)
    if (appStore.backendModeEnabled && !authStore.isAuthenticated) {
      const isAllowed = isBackendModePublicRouteAllowed(to.path, authStore.hasPendingAuthSession)
      if (!isAllowed) {
        next('/login')
        return
      }
    }
    next()
    return
  }

  // Route requires authentication
  if (!authStore.isAuthenticated) {
    // Not authenticated, redirect to login
    next({
      path: '/login',
      query: { redirect: to.fullPath } // Save intended destination
    })
    return
  }

  // Check admin requirement
  if (requiresAdmin && !authStore.isAdmin) {
    // User is authenticated but not admin, redirect to user dashboard
    next('/dashboard')
    return
  }

  if (requiresAdmin && authStore.isAdmin) {
    const adminComplianceStore = useAdminComplianceStore()
    if (!adminComplianceStore.initialized) {
      try {
        await adminComplianceStore.fetchStatus()
      } catch (error) {
        const err = error as { status?: number; code?: string; metadata?: Record<string, string> }
        if (err.status === 423 && err.code === 'ADMIN_COMPLIANCE_ACK_REQUIRED') {
          adminComplianceStore.requireAcknowledgement(err.metadata)
        }
      }
    }
  }

  if (to.meta.requiresLeaderboardAccess === true && !authStore.isAdmin) {
    const { ensureLeaderboardAccessLoaded } = await import('@/features/leaderboard/access')
    const allowed = await ensureLeaderboardAccessLoaded(true)
    if (!allowed) {
      next('/dashboard')
      return
    }
  }


  // 公共设置可能尚未加载（App.vue 的 onMounted 异步拉取晚于首次导航，且纯静态部署
  // 无 __APP_CONFIG__ 注入）。此时 cachedPublicSettings 为空会把 payment/risk_control
  // 误判为“未启用”而错误拦截，故这里先确保设置加载完成。
  if ((to.meta.requiresPayment || to.meta.requiresRiskControl || to.meta.requiresSubscription) && !appStore.publicSettingsLoaded) {
    try {
      await appStore.fetchPublicSettings()
    } catch (error) {
      console.warn('Failed to load public settings in route guard', error)
    }
  }

  // Only an explicit value from successfully loaded settings can disable a route.
  // A transient settings failure is unknown state, not a confirmed feature toggle.
  if (
    to.meta.requiresPayment &&
    appStore.publicSettingsLoaded &&
    appStore.cachedPublicSettings?.payment_enabled === false
  ) {
    next(authStore.isAdmin ? '/admin/dashboard' : '/dashboard')
    return
  }

  if (
    to.meta.requiresRiskControl &&
    appStore.publicSettingsLoaded &&
    appStore.cachedPublicSettings?.risk_control_enabled === false
  ) {
    next(authStore.isAdmin ? '/admin/settings' : '/dashboard')
    return
  }

  // 订阅功能是 opt-out 开关：只有显式 false 才拦截「我的订阅」页直达。
  if (
    to.meta.requiresSubscription &&
    appStore.publicSettingsLoaded &&
    appStore.cachedPublicSettings?.subscription_enabled === false
  ) {
    next(authStore.isAdmin ? '/admin/dashboard' : '/dashboard')
    return
  }

  // 简易模式下限制访问某些页面
  if (authStore.isSimpleMode) {
    const restrictedPaths = [
      '/admin/subscriptions',
      '/admin/redeem',
      '/subscriptions',
      '/redeem'
    ]

    if (restrictedPaths.some((path) => to.path.startsWith(path))) {
      // 简易模式下访问受限页面,重定向到仪表板
      next(authStore.isAdmin ? '/admin/dashboard' : '/dashboard')
      return
    }
  }

  // Backend mode: admin gets full access, non-admin blocked
  if (appStore.backendModeEnabled) {
    if (authStore.isAuthenticated && authStore.isAdmin) {
      next()
      return
    }
    const isAllowed = isBackendModePublicRouteAllowed(to.path, authStore.hasPendingAuthSession)
    if (!isAllowed) {
      next('/login')
      return
    }
  }

  // All checks passed, allow navigation
  next()
})

/**
 * Navigation guard: End loading and trigger prefetch
 */
router.afterEach((to) => {
  // 结束导航加载状态
  navigationLoading.endNavigation()

  // 懒初始化预加载（首次导航时创建，传入 router 实例）
  if (!routePrefetch) {
    routePrefetch = useRoutePrefetch(router)
  }
  // 触发路由预加载（在浏览器空闲时执行）
  routePrefetch.triggerPrefetch(to)
})

/**
 * Navigation guard: Error handling
 * Handles dynamic import failures caused by deployment updates
 */
router.onError((error) => {
  console.error('Router error:', error)

  // Check if this is a dynamic import failure (chunk loading error)
  const isChunkLoadError =
    error.message?.includes('Failed to fetch dynamically imported module') ||
    error.message?.includes('Loading chunk') ||
    error.message?.includes('Loading CSS chunk') ||
    error.name === 'ChunkLoadError'

  if (isChunkLoadError) {
    // Avoid infinite reload loop by checking sessionStorage
    const reloadKey = 'chunk_reload_attempted'
    const lastReload = sessionStorage.getItem(reloadKey)
    const now = Date.now()

    // Allow reload if never attempted or more than 10 seconds ago
    if (!lastReload || now - parseInt(lastReload) > 10000) {
      sessionStorage.setItem(reloadKey, now.toString())
      console.warn('Chunk load error detected, reloading page to fetch latest version...')
      window.location.reload()
    } else {
      console.error('Chunk load error persists after reload. Please clear browser cache.')
    }
  }
})

export default router
