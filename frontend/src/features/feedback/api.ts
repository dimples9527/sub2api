import { apiClient } from '@/api/client'

export type FeedbackCategory = 'suggestion' | 'bug' | 'experience' | 'other'

export interface FeedbackItem {
  id: number
  user_id: number
  username?: string
  category: FeedbackCategory
  content: string
  contact: string
  status: string
  created_at: string
  updated_at?: string
}

export interface FeedbackSubmitPayload {
  category: FeedbackCategory
  content: string
  contact?: string
}

/** 提交一条意见反馈（非框架业务接口）。 */
export async function submitFeedback(payload: FeedbackSubmitPayload): Promise<FeedbackItem> {
  const { data } = await apiClient.post<FeedbackItem>('/feedback', payload)
  return data
}

export type FeedbackScope = 'all' | 'mine'

/** 查询反馈列表：all 为全部用户公开的反馈，mine 仅当前用户提交的反馈。 */
export async function listFeedback(scope: FeedbackScope = 'all'): Promise<FeedbackItem[]> {
  const { data } = await apiClient.get<FeedbackItem[]>('/feedback', { params: { scope } })
  return Array.isArray(data) ? data : []
}

/** 查询当前用户最近提交的反馈记录。 */
export async function listMyFeedback(): Promise<FeedbackItem[]> {
  return listFeedback('mine')
}
