export default {
  leaderboard: {
    title: '排行榜',
    subtitle: '签到、充值等全站榜单，每日更新',
    refresh: '刷新',
    loading: '榜单加载中…',
    myCheckInRank: '我的签到排名',
    myRechargeRank: '我的充值排名',
    myTotalRecharged: '我的累计充值',
    recharge: {
      title: '充值总榜',
      subtitle: '累计充值金额（含手动调整）',
      total: '累计充值',
      me: '我',
      limitHint: '仅显示前 {count} 名',
      empty: '暂无充值排行'
    },
    access: {
      settings: '可见性设置',
      title: '排行榜可见性设置',
      description: '通过全局默认开关和允许/禁止名单叠加控制普通用户访问；禁止名单优先，管理员始终可见。',
      defaultLabel: '所有登录用户默认可见',
      defaultOnHint: '开启后，不在禁止名单中的登录用户默认可以访问排行榜页面。',
      defaultOffHint: '关闭后，普通用户默认不可访问排行榜页面，仅允许名单中的用户可见。',
      allowListLabel: '允许名单',
      allowListHint: '名单内的用户可以访问排行榜页面，即使全局默认开关已关闭。',
      denyListLabel: '禁止名单',
      denyListHint: '名单内的用户不可访问排行榜页面，即使全局默认已开启或已在允许名单中（禁止优先）。',
      priorityHint: '访问优先级：管理员 > 禁止名单 > 允许名单 > 全局默认开关。',
      adminHint: '管理员不受此配置限制，始终可见排行榜页面。',
      save: '保存',
      saving: '保存中…',
      saved: '排行榜可见性配置已保存',
      saveFailed: '保存排行榜可见性配置失败',
      loadFailed: '加载排行榜可见性配置失败'
    }
  }
}
