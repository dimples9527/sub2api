export default {
  leaderboard: {
    title: 'Leaderboards',
    subtitle: 'Check-in, recharge and other site-wide rankings, updated daily',
    refresh: 'Refresh',
    loading: 'Loading leaderboards…',
    myCheckInRank: 'My check-in rank',
    myWeekRank: 'My weekly rank',
    myMonthRank: 'My monthly rank',
    myPointsRank: 'My points rank',
    myRechargeRank: 'My recharge rank',
    myTotalRecharged: 'My total recharged',
    me: 'Me',
    dashboard: {
      title: 'Top 3 leaderboard',
      subtitle: 'Top users across check-in, recharge and points boards',
      viewAll: 'View full leaderboard'
    },
    settings: {
      title: 'Leaderboard settings',
      description: 'Manage leaderboard page access and display rules in one place.'
    },
    columns: {
      rank: 'Rank',
      user: 'User'
    },
    week: {
      title: 'Weekly',
      subtitle: 'Check-in points this week',
      valueLabel: 'Week pts',
      daysLabel: '{days} check-ins this week',
      empty: 'No weekly ranking data yet'
    },
    month: {
      title: 'Monthly',
      subtitle: 'Check-in points this month',
      valueLabel: 'Month pts',
      daysLabel: '{days} check-ins this month',
      empty: 'No monthly ranking data yet'
    },
    points: {
      title: 'Points',
      subtitle: 'Cumulative points earned',
      valueLabel: 'Total points',
      daysLabel: '{days} total check-ins',
      empty: 'No points ranking data yet'
    },
    recharge: {
      title: 'Recharge leaderboard',
      subtitle: 'Total recharged (including manual adjustments)',
      total: 'Total recharged',
      me: 'Me',
      limitHint: 'Top {count} only',
      empty: 'No recharge ranking data yet'
    },
    access: {
      menu: 'Leaderboard visibility',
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
    },
    rules: {
      menu: 'Leaderboard masking rules',
      title: 'Leaderboard masking rules',
      description: 'Control how user accounts are masked across all leaderboards. Changes take effect immediately after saving.',
      maskPrefixLabel: 'Visible prefix length',
      maskPrefixHint: 'Enter an integer from 1 to 10. Each username and email part keeps the first N characters and masks the rest with ***. When a name is no longer than N, at least the last character stays hidden.',
      maskPrefixPlaceholder: 'Enter 1-10',
      maskPrefixInvalid: 'Please enter an integer between 1 and 10',
      currentRule: 'Current rule: keep the first {count} characters; shorter names keep at least one character hidden.',
      previewTitle: 'Preview',
      previewUsernameLabel: 'Username',
      previewEmailLabel: 'Email',
      save: 'Save',
      saving: 'Saving…',
      saved: 'Leaderboard masking rules saved',
      saveFailed: 'Failed to save leaderboard masking rules',
      loadFailed: 'Failed to load leaderboard masking rules'
    }
  }
}
