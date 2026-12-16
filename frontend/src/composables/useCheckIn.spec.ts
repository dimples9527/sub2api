import { describe, expect, it } from 'vitest'
import { calculateStreak, pointsForStreakDay, toDateKey } from './useCheckIn'

describe('签到计算', () => {
  const today = new Date(2026, 11, 16)
  const key = (offset: number) => {
    const date = new Date(today)
    date.setDate(date.getDate() + offset)
    return toDateKey(date)
  }

  it('按本地日期生成日期键', () => {
    expect(toDateKey(today)).toBe('2026-12-16')
  })

  it('今日已签到时从今天开始回算连续天数', () => {
    expect(calculateStreak([key(0), key(-1), key(-2)], today)).toBe(3)
  })

  it('今日未签到时从昨天开始回算连续天数', () => {
    expect(calculateStreak([key(-1), key(-2), key(-3)], today)).toBe(3)
  })

  it('中间断签时连续天数归零', () => {
    expect(calculateStreak([key(0), key(-2)], today)).toBe(1)
  })

  it('无签到记录时连续天数为零', () => {
    expect(calculateStreak([], today)).toBe(0)
  })

  it('里程碑当天发放固定档位积分', () => {
    expect(pointsForStreakDay(7)).toBe(600)
    expect(pointsForStreakDay(30)).toBe(6000)
  })

  it('普通日在每日区间内随机积分（含两端）', () => {
    expect(pointsForStreakDay(1, undefined, 50, 100, () => 0)).toBe(50)
    expect(pointsForStreakDay(8, undefined, 50, 100, () => 0.9999)).toBe(100)
    expect(pointsForStreakDay(2, undefined, 66, 66, () => 0.5)).toBe(66)
  })
})
