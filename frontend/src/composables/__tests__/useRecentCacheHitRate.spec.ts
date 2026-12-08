import { describe, expect, it, vi, beforeEach } from 'vitest'
import { ref } from 'vue'

const apiMocks = vi.hoisted(() => ({
  fetchRecentCacheHitRates: vi.fn(),
}))

vi.mock('@/api/usageRecentCache', () => apiMocks)

import { useRecentCacheHitRate } from '../useRecentCacheHitRate'

describe('useRecentCacheHitRate', () => {
  beforeEach(() => {
    apiMocks.fetchRecentCacheHitRates.mockReset()
  })

  it('把命中率合并进对应记录，未返回的记录保持原样', async () => {
    apiMocks.fetchRecentCacheHitRates.mockResolvedValue(new Map<number, number | null>([[1, 0.783], [2, null]]))
    const rows = ref([{ id: 1, model: 'a' }, { id: 2, model: 'b' }, { id: 3, model: 'c' }])
    const { attach } = useRecentCacheHitRate(rows, 'session')

    await attach()

    expect(apiMocks.fetchRecentCacheHitRates).toHaveBeenCalledWith([1, 2, 3], 'session', { signal: undefined })
    expect(rows.value[0].recent_cache_hit_rate).toBeCloseTo(0.783)
    expect(rows.value[1].recent_cache_hit_rate).toBeNull()
    expect(rows.value[2]).not.toHaveProperty('recent_cache_hit_rate')
  })

  it('接口失败时静默降级，列表数据保持不变', async () => {
    apiMocks.fetchRecentCacheHitRates.mockRejectedValue(new Error('boom'))
    const rows = ref([{ id: 1 }])
    const { attach } = useRecentCacheHitRate(rows, 'group')

    await expect(attach()).resolves.toBeUndefined()
    expect(rows.value[0]).toEqual({ id: 1 })
  })

  it('空列表不请求接口', async () => {
    const rows = ref<Array<{ id: number }>>([])
    const { attach } = useRecentCacheHitRate(rows, 'group')

    await attach()

    expect(apiMocks.fetchRecentCacheHitRates).not.toHaveBeenCalled()
  })
})
