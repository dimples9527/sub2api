export default {
  checkInSuspicious: {
    title: '未充值高频签到用户',
    description: '筛选长期未充值却仍每天签到的账号，便于管理员核查异常用户。',
    export: '导出 CSV',
    exporting: '导出中…',
    window: '未充值天数',
    minCheckins: '最少签到天数',
    rechargeState: '充值情况',
    days: '天',
    columns: {
      user: '用户',
      recharged: '累计充值',
      balance: '当前余额',
      checkins: '签到天数',
      streak: '连续签到',
      lastCheckin: '最后签到',
      lastRecharge: '最后充值',
      state: '充值状态',
      actions: '操作'
    },
    viewRecords: '查看流水',
    stateAll: '全部',
    stateNever: '从未充值',
    stateExhausted: '充值过但余额耗尽',
    stateInactive: '充值过但已长期未充值',
    empty: '当前条件下没有命中用户',
    loadFailed: '名单加载失败',
    exportSuccess: 'CSV 已导出',
    exportFailed: 'CSV 导出失败'
  }
}
