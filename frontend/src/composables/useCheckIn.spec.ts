import { describe, expect, it } from 'vitest'
import { calculateStreak, rewardForStreakDay, toDateKey } from './useCheckIn'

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

  it('里程碑当天发放对应档位奖励', () => {
    expect(rewardForStreakDay(1)).toBeCloseTo(0.02)
    expect(rewardForStreakDay(7)).toBeCloseTo(0.62)
    expect(rewardForStreakDay(30)).toBeCloseTo(6)
    expect(rewardForStreakDay(8)).toBeCloseTo(0.02)
  })
})
