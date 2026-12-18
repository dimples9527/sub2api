export default {
  leaderboard: {
    title: '排行榜',
    subtitle: '签到、充值等全站榜单，每日更新',
    refresh: '刷新',
    loading: '榜单加载中…',
    myCheckInRank: '我的签到排名',
    myWeekRank: '我的周榜排名',
    myMonthRank: '我的月榜排名',
    myPointsRank: '我的积分排名',
    myRechargeRank: '我的充值排名',
    myTotalRecharged: '我的累计充值',
    me: '我',
    dashboard: {
      title: '排行榜前三名',
      subtitle: '签到、充值与积分榜单的前列用户',
      viewAll: '查看完整排行榜'
    },
    settings: {
      title: '排行榜设置',
      description: '统一管理排行榜页面的访问权限与榜单展示规则。'
    },
    columns: {
      rank: '排名',
      user: '用户'
    },
    week: {
      title: '周榜',
      subtitle: '本周签到积分排行',
      valueLabel: '本周积分',
      daysLabel: '本周签到 {days} 天',
      empty: '暂无周榜数据'
    },
    month: {
      title: '月榜',
      subtitle: '本月签到积分排行',
      valueLabel: '本月积分',
      daysLabel: '本月签到 {days} 天',
      empty: '暂无月榜数据'
    },
    points: {
      title: '积分榜',
      subtitle: '累计获得积分排行',
      valueLabel: '累计积分',
      daysLabel: '累计签到 {days} 天',
      empty: '暂无积分榜数据'
    },
    recharge: {
      title: '充值总榜',
      subtitle: '累计充值金额（含手动调整）',
      total: '累计充值',
      me: '我',
      limitHint: '仅显示前 {count} 名',
      empty: '暂无充值排行'
    },
    access: {
      menu: '排行榜可见性',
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
    },
    rules: {
      menu: '排行榜脱敏规则',
      title: '排行榜脱敏规则',
      description: '控制周榜、月榜、充值总榜和积分榜中账号的脱敏展示方式，保存后立即对所有榜单生效。',
      maskPrefixLabel: '保留前几个字符',
      maskPrefixHint: '可配置 1 到 10 之间的整数。用户名与邮箱各部分会保留前 N 个字符，其余使用 *** 代替；名称长度不超过 N 时至少隐藏最后 1 个字符。',
      maskPrefixPlaceholder: '请输入 1-10',
      maskPrefixInvalid: '请输入 1 到 10 之间的整数',
      currentRule: '当前规则：保留前 {count} 个字符；名称较短时至少隐藏 1 个字符。',
      previewTitle: '效果预览',
      previewUsernameLabel: '用户名',
      previewEmailLabel: '邮箱',
      save: '保存',
      saving: '保存中…',
      saved: '排行榜脱敏规则已保存',
      saveFailed: '保存排行榜脱敏规则失败',
      loadFailed: '加载排行榜脱敏规则失败'
    }
  }
}
