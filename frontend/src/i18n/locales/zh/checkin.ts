export default {
  checkin: {
    title: '签到中心',
    subtitle: '每天签到随机领 50–100 积分，连续签到 7 天 / 30 天解锁额外积分奖励，积分可兑换账户余额。',
    localOnlyHint: '签到记录保存在当前浏览器，接入服务端后会自动同步。',
    stats: {
      streak: '连续签到',
      total: '累计签到',
      earned: '累计签到积分',
      todayReward: '今日可领',
      todayEarned: '今日已领'
    },
    unit: {
      day: '天',
      currency: '$',
      points: '积分'
    },
    progress: {
      title: '签到进度',
      next: '再签到 {days} 天，解锁 {reward}',
      done: '全部档位已解锁，继续签到每天都有奖励',
      unlocked: '已解锁'
    },
    leaderboard: {
      title: '签到榜单',
      totalTab: '总榜',
      monthTab: '月榜',
      rank: '排名',
      user: '用户',
      streak: '连续',
      total: '累计',
      totalPoints: '总积分',
      monthPoints: '月积分',
      me: '我',
      updateHint: '榜单每日更新',
      empty: '暂无排行数据'
    },
    calendar: {
      title: '本月打卡',
      today: '回到今天',
      refresh: '刷新',
      pointsHint: '已签到日期下方 +数字为当日获得积分',
      prevMonth: '上个月',
      nextMonth: '下个月',
      weekday1: '一',
      weekday2: '二',
      weekday3: '三',
      weekday4: '四',
      weekday5: '五',
      weekday6: '六',
      weekday7: '日',
      checked: '已签到',
      todayBadge: '今天',
      missed: '未签到'
    },
    mine: {
      title: '我的签到',
      todayStatus: '今日状态',
      checked: '已签到',
      unchecked: '未签到',
      nextTitle: '下一档奖励',
      dayStrip: '连续签到奖励',
      current: '当前进度',
      pointsBalance: '当前积分',
      checkIn: '立即签到',
      checking: '签到中…',
      checkedButton: '今日已签到',
      success: '签到成功，获得 {points}',
      alreadyDone: '今天已经签到啦，明天再来吧',
      checkInFailed: '签到失败，请稍后重试'
    },
    rewards: {
      title: '签到奖励',
      subtitle: '签到积分自动计入积分账户，可在右侧兑换账户余额',
      day1: '首次签到',
      day7: '连续 7 天',
      day30: '连续 30 天',
      daily: '每日签到',
      random: '随机',
      dailyCondition: '普通日 {range}，随机获得',
      unlocked: '已解锁',
      pending: '待解锁',
      condition: '解锁条件'
    },
    redeem: {
      title: '积分兑换余额',
      rateHint: '每 {points} 积分可兑 {amount} 余额；兑换需为 {step} 的整数倍',
      all: '全部',
      estimate: '预计到账：{amount}',
      currentBalance: '当前账户余额：{balance}',
      action: '确认兑换',
      redeeming: '兑换中…',
      success: '兑换成功：扣除 {points}，余额 +{amount}',
      failed: '兑换失败，请稍后重试',
      localOnly: '接入服务端后可使用积分兑换'
    },
    qqBind: {
      title: 'QQ 群签到',
      desc: '绑定 QQ 机器人后，在群内发送「签到」即可自动签到；发送「余额」可查询账户余额。',
      statusBound: '已绑定',
      statusUnbound: '未绑定',
      boundHint: '已绑定 QQ（{openid}），在群内发送「签到」即可自动签到。',
      unbind: '解除绑定',
      unboundSuccess: '已解除绑定',
      unbindFailed: '解绑失败，请稍后重试',
      generate: '生成绑定码',
      regenerate: '重新生成绑定码',
      processing: '处理中…',
      codeHint: '在已接入机器人的 QQ 群内发送：',
      codeSend: '绑定 {code}',
      expiresIn: '绑定码 {time} 后失效，仅可使用一次',
      copied: '绑定码已复制',
      copyAria: '复制绑定码',
      copyFailed: '复制失败，请手动输入',
      codeFailed: '生成绑定码失败，请稍后重试',
      codeExpired: '绑定码已过期，请重新生成'
    }
  }
}
