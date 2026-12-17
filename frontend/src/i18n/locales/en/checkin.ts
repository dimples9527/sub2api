export default {
  checkin: {
    title: 'Check-in Center',
    subtitle: 'Check in daily for 50–100 random points, unlock extra points at 7 / 30 day streaks, and redeem points for account balance.',
    localOnlyHint: 'Check-in records are stored in this browser and will sync once the server API is connected.',
    stats: {
      streak: 'Current streak',
      total: 'Total check-ins',
      earned: 'Points earned',
      todayReward: 'Today’s reward',
      todayEarned: 'Earned today'
    },
    unit: {
      day: 'days',
      currency: '$',
      points: 'pts'
    },
    progress: {
      title: 'Check-in progress',
      next: '{days} more days to unlock {reward}',
      done: 'All tiers unlocked — keep checking in for daily rewards',
      unlocked: 'Unlocked'
    },
    leaderboard: {
      title: 'Check-in leaderboard',
      totalTab: 'All time',
      monthTab: 'This month',
      rank: 'Rank',
      user: 'User',
      streak: 'Streak',
      total: 'Total',
      totalPoints: 'Points',
      monthPoints: 'Month pts',
      me: 'Me',
      updateHint: 'Updated daily',
      empty: 'No ranking data yet'
    },
    calendar: {
      title: 'This month',
      today: 'Back to today',
      refresh: 'Refresh',
      pointsHint: '+N under a checked day is the points earned that day',
      prevMonth: 'Previous month',
      nextMonth: 'Next month',
      weekday1: 'Mon',
      weekday2: 'Tue',
      weekday3: 'Wed',
      weekday4: 'Thu',
      weekday5: 'Fri',
      weekday6: 'Sat',
      weekday7: 'Sun',
      checked: 'Checked in',
      todayBadge: 'Today',
      missed: 'Not checked in'
    },
    mine: {
      title: 'My check-in',
      todayStatus: 'Today’s status',
      checked: 'Checked in',
      unchecked: 'Not checked in',
      nextTitle: 'Next reward',
      dayStrip: 'Streak rewards',
      current: 'Current progress',
      pointsBalance: 'Points balance',
      checkIn: 'Check in now',
      checking: 'Checking in…',
      checkedButton: 'Checked in today',
      success: 'Checked in! You earned {points}',
      alreadyDone: 'You already checked in today. Come back tomorrow!',
      checkInFailed: 'Check-in failed. Please try again later.'
    },
    rewards: {
      title: 'Check-in rewards',
      subtitle: 'Points go to your points balance and can be redeemed for account balance on the right',
      day1: 'First check-in',
      day7: '7-day streak',
      day30: '30-day streak',
      daily: 'Daily check-in',
      random: 'Random',
      dailyCondition: 'Regular days: {range}, randomly granted',
      unlocked: 'Unlocked',
      pending: 'Locked',
      condition: 'Requirement'
    },
    redeem: {
      title: 'Redeem points',
      rateHint: '{points} points = {amount} balance; redeem in multiples of {step}',
      all: 'All',
      estimate: 'You will receive: {amount}',
      currentBalance: 'Account balance: {balance}',
      action: 'Redeem',
      redeeming: 'Redeeming…',
      success: 'Redeemed {points} for +{amount}',
      failed: 'Redemption failed. Please try again later.',
      localOnly: 'Points redemption is available after connecting to the server.'
    },
    qqBind: {
      title: 'QQ group check-in',
      desc: 'Bind the QQ bot, then send "签到" in the group to check in automatically, or "余额" to query your balance.',
      statusBound: 'Bound',
      statusUnbound: 'Not bound',
      boundHint: 'Bound to QQ ({openid}). Send "签到" in the group to check in automatically.',
      unbind: 'Unbind',
      unboundSuccess: 'Unbound',
      unbindFailed: 'Failed to unbind. Please try again later.',
      generate: 'Generate bind code',
      regenerate: 'Regenerate bind code',
      processing: 'Processing…',
      codeHint: 'Send this in the QQ group with the bot:',
      codeSend: '绑定 {code}',
      expiresIn: 'Code expires in {time}; single use only',
      copied: 'Bind code copied',
      copyAria: 'Copy bind code',
      copyFailed: 'Copy failed. Please type it manually.',
      codeFailed: 'Failed to generate bind code. Please try again later.',
      codeExpired: 'Bind code expired. Please generate a new one.'
    }
  }
}
