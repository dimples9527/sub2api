/**
 * API 密钥输出 TPS 统计（最近时间窗口）
 *
 * 与 /usage/dashboard/api-keys-usage 同属用户端仪表盘接口：
 * 只返回当前用户自己密钥的数据，服务端会做归属校验。
 */

import { apiClient } from './client'

export interface ApiKeyOutputTPSStats {
  api_key_id: number
  /** 参与平均值计算的请求数 */
  sample_count: number
  /** 逐条等权平均（tok/s），无有效样本时为 0 */
  avg_tps: number
  /** 满足最小样本门槛的单条最大 TPS */
  max_tps: number
  /** 满足门槛的请求数，为 0 时 max_tps 不可信 */
  max_tps_sample_count: number
}

export interface BatchApiKeysOutputTPSResponse {
  stats: Record<string, ApiKeyOutputTPSStats>
}

export type ApiKeysOutputTPSTimeRange = '5m' | '30m' | '1h' | '6h' | '24h'

/**
 * 批量获取当前用户若干密钥的输出 TPS
 * @param apiKeyIds - 密钥 ID 列表（服务端上限 100）
 * @param timeRange - 统计窗口，默认最近 1 小时
 */
export async function getDashboardApiKeysOutputTps(
  apiKeyIds: number[],
  timeRange: ApiKeysOutputTPSTimeRange = '1h',
  options?: {
    signal?: AbortSignal
  }
): Promise<BatchApiKeysOutputTPSResponse> {
  const { data } = await apiClient.post<BatchApiKeysOutputTPSResponse>(
    '/usage/dashboard/api-keys-output-tps',
    {
      api_key_ids: apiKeyIds,
      time_range: timeRange
    },
    {
      signal: options?.signal
    }
  )
  return data
}
