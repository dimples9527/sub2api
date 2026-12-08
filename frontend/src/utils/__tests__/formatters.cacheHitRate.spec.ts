import { describe, expect, it } from 'vitest'
import { computeCacheHitRate, formatCacheHitRate, formatRatePercent } from '../formatters'

describe('computeCacheHitRate', () => {
  it('divides cache read by new input plus cache read plus cache creation', () => {
    // 输入 497 / 缓存读取 205,568 / 缓存创建 0
    expect(computeCacheHitRate({ input_tokens: 497, cache_read_tokens: 205568, cache_creation_tokens: 0 }))
      .toBeCloseTo(0.997588, 6)
  })

  it('counts cache creation as miss on the input side', () => {
    expect(computeCacheHitRate({ input_tokens: 0, cache_read_tokens: 500, cache_creation_tokens: 500 })).toBe(0.5)
  })

  it('returns 100% when every input token was served from cache', () => {
    expect(computeCacheHitRate({ input_tokens: 0, cache_read_tokens: 1000, cache_creation_tokens: 0 })).toBe(1)
  })

  it('returns null without any token input so per-request/image rows stay blank', () => {
    expect(computeCacheHitRate({ input_tokens: 0, cache_read_tokens: 0, cache_creation_tokens: 0 })).toBeNull()
    expect(computeCacheHitRate({})).toBeNull()
    expect(computeCacheHitRate({ input_tokens: null, cache_read_tokens: null, cache_creation_tokens: null })).toBeNull()
  })
})

describe('formatCacheHitRate', () => {
  it('renders percentages with at most two decimals and trims trailing zeros', () => {
    expect(formatCacheHitRate({ input_tokens: 497, cache_read_tokens: 205568, cache_creation_tokens: 0 })).toBe('99.76%')
    expect(formatCacheHitRate({ input_tokens: 0, cache_read_tokens: 1000, cache_creation_tokens: 0 })).toBe('100%')
    expect(formatCacheHitRate({ input_tokens: 947, cache_read_tokens: 53, cache_creation_tokens: 0 })).toBe('5.3%')
  })

  it('renders 0% for token requests without any cache activity', () => {
    expect(formatCacheHitRate({ input_tokens: 1000, cache_read_tokens: 0, cache_creation_tokens: 0 })).toBe('0%')
  })

  it('never rounds a tiny non-zero hit rate down to 0%', () => {
    expect(formatCacheHitRate({ input_tokens: 200000, cache_read_tokens: 1, cache_creation_tokens: 0 })).toBe('<0.01%')
  })

  it('renders a dash when there is no token input', () => {
    expect(formatCacheHitRate({ input_tokens: 0, cache_read_tokens: 0, cache_creation_tokens: 0 })).toBe('-')
  })
})

describe('formatRatePercent', () => {
  it('formats a 0~1 ratio the same way as per-row rates', () => {
    expect(formatRatePercent(0.783)).toBe('78.3%')
    expect(formatRatePercent(1)).toBe('100%')
    expect(formatRatePercent(0)).toBe('0%')
  })

  it('returns a dash for absent or invalid values', () => {
    expect(formatRatePercent(null)).toBe('-')
    expect(formatRatePercent(undefined)).toBe('-')
    expect(formatRatePercent(Number.NaN)).toBe('-')
    expect(formatRatePercent(-0.1)).toBe('-')
  })
})
