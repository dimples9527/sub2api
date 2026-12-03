import { ref } from 'vue'

import {
  getDashboardGroupsOutputTps,
  type GroupOutputTPSStats,
  type GroupsOutputTPSTimeRange
} from '@/api/groupsOutputTps'

const isAbortError = (error: unknown): boolean =>
  error instanceof DOMException
    ? error.name === 'AbortError'
    : error instanceof Error && error.name === 'AbortError'

/**
 * 密钥列表的「所属分组最近窗口输出 TPS」状态。
 *
 * 按分组而不是按密钥取数：同一分组下所有密钥共享上游通道，分组级指标才能
 * 反映实际速度。独立于列表请求：聚合要扫 usage_logs，可能比列表慢，
 * 因此不阻塞表格渲染；与现有用量统计互不影响，任一方失败都不影响另一方。
 */
export function useGroupsOutputTps(timeRange: GroupsOutputTPSTimeRange = '1h') {
  const stats = ref<Record<string, GroupOutputTPSStats>>({})
  const loading = ref(false)

  const load = async (groupIds: number[], signal?: AbortSignal) => {
    if (groupIds.length === 0) {
      stats.value = {}
      loading.value = false
      return
    }
    loading.value = true
    try {
      const response = await getDashboardGroupsOutputTps(groupIds, timeRange, { signal })
      if (signal?.aborted) return
      stats.value = response.stats
    } catch (error) {
      if (!isAbortError(error)) {
        console.error('Failed to load group output TPS:', error)
      }
    } finally {
      if (!signal?.aborted) {
        loading.value = false
      }
    }
  }

  /**
   * 0 或缺失都表示「没有可用样本」：服务端在无有效请求时返回 0，
   * 显示 0.0 tok/s 会让人误以为速度极慢，所以统一显示占位符。
   */
  const formatTPS = (value: number | null | undefined): string => {
    if (value == null || !Number.isFinite(value) || value <= 0) return '—'
    return `${value.toFixed(1)} tok/s`
  }

  return { stats, loading, load, formatTPS }
}
