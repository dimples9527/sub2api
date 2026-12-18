export default {
  leaderboard: {
    title: 'Leaderboards',
    subtitle: 'Check-in, recharge and other site-wide rankings, updated daily',
    refresh: 'Refresh',
    loading: 'Loading leaderboards…',
    myCheckInRank: 'My check-in rank',
    myRechargeRank: 'My recharge rank',
    myTotalRecharged: 'My total recharged',
    recharge: {
      title: 'Recharge leaderboard',
      subtitle: 'Total recharged (including manual adjustments)',
      total: 'Total recharged',
      me: 'Me',
      limitHint: 'Top {count} only',
      empty: 'No recharge ranking data yet'
    },
    access: {
      settings: 'Visibility settings',
      title: 'Leaderboard visibility settings',
      description: 'Combine the global default toggle with allow and deny lists to control regular user access. The deny list takes precedence, and administrators always have access.',
      defaultLabel: 'Allow all signed-in users by default',
      defaultOnHint: 'When enabled, signed-in users not on the deny list can access the leaderboard page by default.',
      defaultOffHint: 'When disabled, regular users cannot access the leaderboard page unless they are on the allow list.',
      allowListLabel: 'Allow list',
      allowListHint: 'Users on this list can access the leaderboard page even when the global default toggle is off.',
      denyListLabel: 'Deny list',
      denyListHint: 'Users on this list cannot access the leaderboard page even if the global default is on or they are on the allow list (deny takes precedence).',
      priorityHint: 'Access priority: administrators > deny list > allow list > global default toggle.',
      adminHint: 'Administrators are not restricted by this setting and can always view the leaderboard page.',
      save: 'Save',
      saving: 'Saving…',
      saved: 'Leaderboard visibility settings saved',
      saveFailed: 'Failed to save leaderboard visibility settings',
      loadFailed: 'Failed to load leaderboard visibility settings'
    }
  }
}
