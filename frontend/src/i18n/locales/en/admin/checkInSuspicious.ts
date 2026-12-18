export default {
  checkInSuspicious: {
    title: 'High-frequency check-ins without recharge',
    description: 'Find accounts that keep checking in daily but have not recharged for a long time.',
    export: 'Export CSV',
    exporting: 'Exporting…',
    window: 'Days since recharge',
    minCheckins: 'Minimum check-ins',
    rechargeState: 'Recharge status',
    days: 'days',
    columns: {
      user: 'User',
      recharged: 'Total recharged',
      balance: 'Balance',
      checkins: 'Check-ins',
      streak: 'Streak',
      lastCheckin: 'Last check-in',
      lastRecharge: 'Last recharge',
      state: 'Recharge status',
      actions: 'Actions'
    },
    viewRecords: 'View activity',
    stateAll: 'All',
    stateNever: 'Never recharged',
    stateExhausted: 'Recharged, balance exhausted',
    stateInactive: 'Recharged, long inactive',
    empty: 'No users matched the current filters',
    loadFailed: 'Failed to load the list',
    exportSuccess: 'CSV exported',
    exportFailed: 'Failed to export CSV'
  }
}
