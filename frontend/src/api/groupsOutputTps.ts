/**
 * 分组输出 TPS 统计（最近时间窗口）
 *
 * 统计维度是分组而不是密钥：返回该分组下所有用户全部请求的聚合值，
 * 不含任何用户或密钥明细。分组是共享资源，同一分组内所有密钥走同一批
 * 上游通道，速度本身就是分组级指标。
 */

import { apiClient } from './client'

export interface GroupOutputTPSStats {
  group_id: number
  /** 参与平均值计算的请求数 */
  sample_count: number
  /** 逐条等权平均（tok/s），无有效样本时为 0 */
  avg_tps: number
  /** 满足最小样本门槛的单条最大 TPS */
  max_tps: number
  /** 满足门槛的请求数，为 0 时 max_tps 不可信 */
  max_tps_sample_count: number
}

export interface BatchGroupsOutputTPSResponse {
  stats: Record<string, GroupOutputTPSStats>
}

export type GroupsOutputTPSTimeRange = '5m' | '30m' | '1h' | '6h' | '24h'

/**
 * 批量获取若干分组的输出 TPS
 * @param groupIds - 分组 ID 列表（服务端上限 100）
 * @param timeRange - 统计窗口，默认最近 1 小时
 */
export async function getDashboardGroupsOutputTps(
  groupIds: number[],
  timeRange: GroupsOutputTPSTimeRange = '1h',
  options?: {
    signal?: AbortSignal
  }
): Promise<BatchGroupsOutputTPSResponse> {
  const { data } = await apiClient.post<BatchGroupsOutputTPSResponse>(
    '/usage/dashboard/groups-output-tps',
    {
      group_ids: groupIds,
      time_range: timeRange
    },
    {
      signal: options?.signal
    }
  )
  return data
}

/**
 * 管理端批量获取若干分组的输出 TPS（模型监控页面使用）。
 *
 * 与用户端接口共用同一套聚合实现，区别只在路由与鉴权分组：
 * 统计范围同样是分组下所有用户的全部请求。
 */
export async function getAdminGroupsOutputTps(
  groupIds: number[],
  timeRange: GroupsOutputTPSTimeRange = '1h',
  options?: {
    signal?: AbortSignal
  }
): Promise<BatchGroupsOutputTPSResponse> {
  const { data } = await apiClient.post<BatchGroupsOutputTPSResponse>(
    '/admin/ops/groups/output-tps/batch',
    {
      group_ids: groupIds,
      time_range: timeRange
    },
    {
      signal: options?.signal
    }
  )
  return data
}
