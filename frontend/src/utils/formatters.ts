/**
 * 格式化缓存 token 数量（1K/1M 缩写）
 */
export function formatCacheTokens(tokens: number): string {
  if (tokens >= 1000000) return `${(tokens / 1000000).toFixed(1)}M`
  if (tokens >= 1000) return `${(tokens / 1000).toFixed(1)}K`
  return tokens.toLocaleString()
}

/**
 * 自适应精度格式化倍率：保留至多 4 位小数并去掉末尾多余的 0，
 * 但至少保留 2 位小数（0.035 -> "0.035"，0.3 -> "0.30"，1 -> "1.00"）
 */
export function formatMultiplier(val: number): string {
  if (val < 0.0001) return val.toPrecision(2)
  return val.toFixed(4).replace(/(\.\d{2}\d*?)0+$/, '$1')
}

/** 缓存命中率计算所需的单条用量字段 */
export interface CacheHitRateInput {
  input_tokens?: number | null
  cache_read_tokens?: number | null
  cache_creation_tokens?: number | null
}

/**
 * 计算单次请求的缓存命中率。
 *
 * 口径：缓存读取 /（新输入 + 缓存读取 + 缓存创建）。
 * input_tokens 本身不含缓存部分（后端 billing_service 用 input + cache_creation + cache_read
 * 组成 totalContext），因此这里把三者相加作为输入侧总量，缓存写入计入未命中。
 * 图片按次计费等没有 token 输入的行返回 null，避免展示无意义的 0%。
 */
export function computeCacheHitRate(row: CacheHitRateInput): number | null {
  const read = Math.max(row.cache_read_tokens ?? 0, 0)
  const total = Math.max(row.input_tokens ?? 0, 0) + read + Math.max(row.cache_creation_tokens ?? 0, 0)
  if (total <= 0) return null
  return read / total
}

/**
 * 命中率的百分数展示：最多两位小数并去掉末尾多余的 0
 * （0.997588 -> "99.76%"，0.053 -> "5.3%"，0.002 -> "0.2%"，0 -> "0%"）。
 * 没有 token 输入时返回 "-"。
 */
export function formatCacheHitRate(row: CacheHitRateInput): string {
  const rate = computeCacheHitRate(row)
  if (rate === null) return '-'
  return formatRatePercent(rate)
}

/**
 * 把 0~1 的比率格式化成百分数（同样最多两位小数、去尾零）。
 * 用于后端已算好的比率（如近期窗口命中率），不做任何口径换算。
 */
export function formatRatePercent(rate: number | null | undefined): string {
  if (rate == null || !Number.isFinite(rate) || rate < 0) return '-'
  const percent = rate * 100
  // 极小值不能四舍五入成 0%，保留两位小数仍为 0 时给 "<0.01%"，避免误读为完全未命中
  if (percent > 0 && percent < 0.005) return '<0.01%'
  return `${percent.toFixed(2).replace(/\.?0+$/, '')}%`
}
