import { ref, type Ref } from 'vue'
import { fetchRecentCacheHitRates, type RecentCacheScope } from '@/api/usageRecentCache'

/**
 * 给使用记录列表补上「近期窗口缓存命中率」。
 *
 * 用独立接口而不是塞进列表返回：列表渲染不受影响，指标算慢了也不会阻塞表格；
 * 失败时静默降级（行里没有该字段，页面自然不展示那一行小字）。
 */
export function useRecentCacheHitRate<T extends { id: number }>(
  rows: Ref<T[]>,
  scope: RecentCacheScope
) {
  const requestSeq = ref(0)

  async function attach(signal?: AbortSignal) {
    const current = rows.value
    if (!current.length) return

    const seq = ++requestSeq.value
    try {
      const rates = await fetchRecentCacheHitRates(current.map((row) => row.id), scope, { signal })
      // 期间列表已重新加载过，丢弃这次结果
      if (seq !== requestSeq.value) return
      rows.value = current.map((row) => {
        if (!rates.has(row.id)) return row
        return { ...row, recent_cache_hit_rate: rates.get(row.id) ?? null }
      })
    } catch {
      // 派生指标失败不提示：列表本身是正常的
    }
  }

  return { attach }
}
