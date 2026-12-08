import { apiClient } from './client'

/**
 * 近期缓存命中率的聚合维度。
 * - session：普通用户口径，同 API Key + 同会话
 * - group：管理员口径，同分组
 */
export type RecentCacheScope = 'session' | 'group'

/** 后端返回的单条记录命中率 */
interface RecentCacheHitRateItem {
  id: number
  /** 0~1；窗口内没有 token 输入时为 null */
  rate: number | null
  requests: number
}

/**
 * 按使用记录 id 批量取「近期窗口」的加权缓存命中率。
 *
 * 独立于列表接口：列表本身不携带该派生字段，页面渲染完记录后再补一次，
 * 因此不会拖慢列表，也不影响导出等批量路径。
 */
export async function fetchRecentCacheHitRates(
  logIds: number[],
  scope: RecentCacheScope,
  options?: { signal?: AbortSignal }
): Promise<Map<number, number | null>> {
  const rates = new Map<number, number | null>()
  if (logIds.length === 0) return rates

  const path = scope === 'group' ? '/admin/usage/recent-cache' : '/usage/recent-cache'
  const { data } = await apiClient.get<{ items?: RecentCacheHitRateItem[] }>(path, {
    params: { ids: logIds.join(',') },
    signal: options?.signal,
  })

  for (const item of data?.items ?? []) {
    rates.set(item.id, item.rate ?? null)
  }
  return rates
}
