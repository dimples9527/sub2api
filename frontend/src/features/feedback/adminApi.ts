import { apiClient } from '@/api/client'
import type { FeedbackCategory, FeedbackItem } from './api'

export type FeedbackStatus = 'pending' | 'processing' | 'resolved' | 'closed'

export interface FeedbackAdminListParams {
  status?: FeedbackStatus | ''
  category?: FeedbackCategory | ''
  keyword?: string
  page?: number
  page_size?: number
}

export interface FeedbackAdminListResponse {
  items: FeedbackItem[]
  total: number
  page: number
  page_size: number
  pages: number
}

/** 管理端分页查询反馈列表（非框架业务接口）。 */
export async function listAdminFeedback(params: FeedbackAdminListParams): Promise<FeedbackAdminListResponse> {
  const { data } = await apiClient.get<FeedbackAdminListResponse>('/admin/feedback', { params })
  return {
    items: Array.isArray(data?.items) ? data.items : [],
    total: Number(data?.total ?? 0),
    page: Number(data?.page ?? params.page ?? 1),
    page_size: Number(data?.page_size ?? params.page_size ?? 20),
    pages: Number(data?.pages ?? 1)
  }
}

/** 管理端更新单条反馈的处理状态。 */
export async function updateFeedbackStatus(id: number, status: FeedbackStatus): Promise<FeedbackItem> {
  const { data } = await apiClient.patch<FeedbackItem>(`/admin/feedback/${id}/status`, { status })
  return data
}
