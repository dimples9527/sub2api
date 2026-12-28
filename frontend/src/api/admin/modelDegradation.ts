/**
 * 降智检测（模型审计）管理端接口。
 *
 * 处理「检测历史可见性」这类只给管理端使用的能力：
 * 管理端可以按分组 / 第三方上游主机隐藏，或按条软删除单次检测结果，
 * 普通用户读取检测历史时不再看到对应记录；管理员账号仍能看到全量并恢复。
 */

import { apiClient } from '../client'
import type {
  ModelDegradationProtocol,
  ModelDegradationReasoningEffort,
  ModelDegradationReviewStatus,
  ModelDegradationRun,
  ModelDegradationTriggerSource,
} from '../modelDegradation'

/** 按主机归桶的第三方上游记录数（供管理端挑选要隐藏的上游）。 */
export interface ModelDegradationHistoryHostStat {
  host: string
  run_count: number
}

/** 历史记录里某分组一度出现过的名称快照（改名时间线的一段）。 */
export interface ModelDegradationHistoryGroupNameSpan {
  name: string
  run_count: number
  first_seen_at: string
  last_seen_at: string
}

/** 历史里实际出现过的分组统计（含已删除分组）：名称快照按首次出现时间升序。 */
export interface ModelDegradationHistoryGroupStat {
  group_id: number
  run_count: number
  platform: string
  rate_multiplier: number
  names: ModelDegradationHistoryGroupNameSpan[]
}

/** 检测历史可见性配置。 */
export interface ModelDegradationHistoryVisibility {
  hidden_group_ids: number[]
  hidden_hosts: string[]
  hosts: ModelDegradationHistoryHostStat[]
  groups: ModelDegradationHistoryGroupStat[]
}

export interface ModelDegradationHistoryVisibilityUpdateResult {
  hidden: boolean
}

export async function getModelDegradationHistoryVisibility(): Promise<ModelDegradationHistoryVisibility> {
  const { data } = await apiClient.get<ModelDegradationHistoryVisibility>(
    '/admin/model-degradation/history-visibility',
  )
  return data
}

export async function setModelDegradationHistoryGroupHidden(
  groupId: number,
  hidden: boolean,
): Promise<ModelDegradationHistoryVisibilityUpdateResult> {
  const { data } = await apiClient.put<ModelDegradationHistoryVisibilityUpdateResult>(
    `/admin/model-degradation/history-visibility/groups/${groupId}`,
    { hidden },
  )
  return data
}

/**
 * host 允许传完整地址（如 https://api.example.com:8443/v1），
 * 服务端会归一化成小写主机名（去 scheme / 路径 / 端口）后再落库。
 */
export async function setModelDegradationHistoryHostHidden(
  host: string,
  hidden: boolean,
): Promise<ModelDegradationHistoryVisibilityUpdateResult> {
  const { data } = await apiClient.put<ModelDegradationHistoryVisibilityUpdateResult>(
    '/admin/model-degradation/history-visibility/hosts',
    { host, hidden },
  )
  return data
}

/** 定时批次状态：执行中 / 全部成功 / 部分失败 / 全部失败（含配置未就绪）。 */
export type ModelDegradationRoundStatus = 'running' | 'success' | 'partial_failed' | 'failed'
/** 定时批次触发方式：定时 / 立即执行 / 失败重跑。 */
export type ModelDegradationRoundTriggerType = 'cron' | 'manual' | 'retry'

/** 定时鹈鹕测试的一轮批次。 */
export interface ModelDegradationRound {
  id: number
  schedule_id: number
  group_id: number
  group_name: string
  trigger_type: ModelDegradationRoundTriggerType | string
  status: ModelDegradationRoundStatus | string
  total_models: number
  success_models: number
  failed_models: number
  error_category: string
  error_message: string
  repeat_count: number
  notified_at?: string
  last_attempt_at: string
  created_at: string
  completed_at?: string
  runs?: ModelDegradationRun[]
}

/** 定时鹈鹕测试配置（每个分组最多一条）。 */
export interface ModelDegradationSchedule {
  id: number
  group_id: number
  group_name: string
  enabled: boolean
  cron_expr: string
  model_ids: string[]
  protocol: ModelDegradationProtocol
  reasoning_effort: ModelDegradationReasoningEffort
  render_timeout_seconds: number
  max_output_tokens: number
  /** 所选题库题目；均为空时沿用题库首道生成题。 */
  task_type: string
  task_key: string
  scene: string
  last_status: string
  last_message: string
  last_run_at?: string
  next_run_at?: string
  /** 配置创建人名下是否仍存在同名可用密钥（运行时计算）。 */
  key_ready: boolean
  created_by: number
  created_at: string
  updated_at: string
  /** 最近一次定时批次汇总；尚无批次时不返回。 */
  latest_round?: ModelDegradationRound
}

/** 可作为定时测试目标的分组及密钥就绪状态。 */
export interface ModelDegradationScheduleGroup {
  group_id: number
  group_name: string
  platform: string
  status: string
  key_ready: boolean
}

export interface ModelDegradationSchedulePayload {
  group_id: number
  enabled: boolean
  cron_expr: string
  model_ids: string[]
  protocol: ModelDegradationProtocol
  reasoning_effort?: ModelDegradationReasoningEffort
  render_timeout_seconds?: number
  max_output_tokens?: number
  task_type?: string
  task_key?: string
  scene?: string
}

export interface ModelDegradationScheduledResultCounts {
  pending: number
  approved: number
  rejected: number
  total: number
}

export interface ModelDegradationScheduledResultsResponse {
  items: ModelDegradationRun[]
  counts: ModelDegradationScheduledResultCounts
}

export interface ModelDegradationScheduledResultQuery {
  review_status?: ModelDegradationReviewStatus | ''
  group_id?: number
  model_id?: string
  status?: string
  limit?: number
}

export interface ModelDegradationRoundQuery {
  review_status?: ModelDegradationReviewStatus | ''
  group_id?: number
  model_id?: string
  status?: string
  limit?: number
}

export interface ModelDegradationRoundsResponse {
  items: ModelDegradationRound[]
  counts: ModelDegradationScheduledResultCounts
}

export interface ModelDegradationReviewPayload {
  run_ids: number[]
  action: 'approve' | 'reject'
  note?: string
}

export interface ModelDegradationScheduledRunItem extends ModelDegradationRun {
  trigger_source?: ModelDegradationTriggerSource
  review_status?: ModelDegradationReviewStatus
}

/** 列出全部定时鹈鹕测试配置。 */
export async function listModelDegradationSchedules(): Promise<ModelDegradationSchedule[]> {
  const { data } = await apiClient.get<{ items: ModelDegradationSchedule[] }>(
    '/admin/model-degradation/schedules',
  )
  return data.items ?? []
}

/** 列出可作为定时目标的分组（含当前用户名下同名密钥是否就绪）。 */
export async function listModelDegradationScheduleGroups(): Promise<ModelDegradationScheduleGroup[]> {
  const { data } = await apiClient.get<{ items: ModelDegradationScheduleGroup[] }>(
    '/admin/model-degradation/schedules/groups',
  )
  return data.items ?? []
}

/** 为分组创建同名平台 API Key（已存在同名可用密钥时复用）。 */
export async function createModelDegradationScheduleGroupKey(
  groupId: number,
): Promise<{ group_id: number; key_id: number; key_name: string; key_ready: boolean; created: boolean }> {
  const { data } = await apiClient.post('/admin/model-degradation/schedules/groups/' + groupId + '/key')
  return data
}

export async function createModelDegradationSchedule(
  payload: ModelDegradationSchedulePayload,
): Promise<ModelDegradationSchedule> {
  const { data } = await apiClient.post<ModelDegradationSchedule>(
    '/admin/model-degradation/schedules',
    payload,
  )
  return data
}

export async function updateModelDegradationSchedule(
  id: number,
  payload: ModelDegradationSchedulePayload,
): Promise<ModelDegradationSchedule> {
  const { data } = await apiClient.put<ModelDegradationSchedule>(
    `/admin/model-degradation/schedules/${id}`,
    payload,
  )
  return data
}

export async function deleteModelDegradationSchedule(id: number): Promise<void> {
  await apiClient.delete(`/admin/model-degradation/schedules/${id}`)
}

export async function runModelDegradationScheduleNow(id: number): Promise<ModelDegradationSchedule> {
  const { data } = await apiClient.post<ModelDegradationSchedule>(
    `/admin/model-degradation/schedules/${id}/run`,
  )
  return data
}

/** 读取定时结果页列表（所有审核状态）与计数。 */
export async function listModelDegradationScheduledResults(
  params?: ModelDegradationScheduledResultQuery,
): Promise<ModelDegradationScheduledResultsResponse> {
  const { data } = await apiClient.get<ModelDegradationScheduledResultsResponse>(
    '/admin/model-degradation/scheduled-results',
    { params },
  )
  return {
    items: data.items ?? [],
    counts: data.counts ?? { pending: 0, approved: 0, rejected: 0, total: 0 },
  }
}

/** 读取定时结果页的批次视图（按轮次看每次任务），含配置失败批次与计数。 */
export async function listModelDegradationScheduledRounds(
  params?: ModelDegradationRoundQuery,
): Promise<ModelDegradationRoundsResponse> {
  const { data } = await apiClient.get<ModelDegradationRoundsResponse>(
    '/admin/model-degradation/scheduled-results/rounds',
    { params },
  )
  return {
    items: data.items ?? [],
    counts: data.counts ?? { pending: 0, approved: 0, rejected: 0, total: 0 },
  }
}

/** 重跑某批次中的失败模型；配置未就绪批次则按当前配置重跑整轮模型。 */
export async function retryModelDegradationScheduledRound(
  roundId: number,
): Promise<ModelDegradationSchedule> {
  const { data } = await apiClient.post<ModelDegradationSchedule>(
    `/admin/model-degradation/scheduled-results/rounds/${roundId}/retry`,
  )
  return data
}

/** 批量审核定时结果：通过后才在现有检测历史墙展示。 */
export async function reviewModelDegradationScheduledResults(
  payload: ModelDegradationReviewPayload,
): Promise<{ updated: number }> {
  const { data } = await apiClient.post<{ updated: number }>(
    '/admin/model-degradation/scheduled-results/review',
    payload,
  )
  return data
}

/** 降智检测预制题类型：逻辑题 / 生成题。 */
export type ModelDegradationTaskPresetType = 'logic' | 'render'

/** 管理端题库里的单道预制题（生成题 prompt 为未替换占位符的模板原文）。 */
export interface ModelDegradationTaskPreset {
  id: number
  task_type: ModelDegradationTaskPresetType
  key: string
  title: string
  prompt: string
  expected: string
  scenes: string[]
  sort_order: number
  updated_at: string
}

export interface ModelDegradationTaskPresetPayload {
  task_type: ModelDegradationTaskPresetType
  key: string
  title: string
  prompt: string
  expected: string
  scenes: string[]
  sort_order: number
}

/** 列出全部预制题（首次读取会把内置默认题落库）。 */
export async function listModelDegradationTaskPresets(): Promise<ModelDegradationTaskPreset[]> {
  const { data } = await apiClient.get<{ items: ModelDegradationTaskPreset[] }>(
    '/admin/model-degradation/task-presets',
  )
  return data.items ?? []
}

export async function createModelDegradationTaskPreset(
  payload: ModelDegradationTaskPresetPayload,
): Promise<ModelDegradationTaskPreset> {
  const { data } = await apiClient.post<ModelDegradationTaskPreset>(
    '/admin/model-degradation/task-presets',
    payload,
  )
  return data
}

export async function updateModelDegradationTaskPreset(
  id: number,
  payload: ModelDegradationTaskPresetPayload,
): Promise<ModelDegradationTaskPreset> {
  const { data } = await apiClient.put<ModelDegradationTaskPreset>(
    `/admin/model-degradation/task-presets/${id}`,
    payload,
  )
  return data
}

export async function deleteModelDegradationTaskPreset(id: number): Promise<void> {
  await apiClient.delete(`/admin/model-degradation/task-presets/${id}`)
}

/** 管理员按条软删除一次检测结果；仅对普通用户隐藏，管理员仍可见并可恢复。 */
export async function deleteModelDegradationRun(runId: number): Promise<void> {
  await apiClient.delete(`/admin/model-degradation/runs/${runId}`)
}

/** 管理员恢复一次被软删除的检测结果。 */
export async function restoreModelDegradationRun(runId: number): Promise<void> {
  await apiClient.post(`/admin/model-degradation/runs/${runId}/restore`)
}

export const modelDegradationAPI = {
  getModelDegradationHistoryVisibility,
  setModelDegradationHistoryGroupHidden,
  setModelDegradationHistoryHostHidden,
  deleteModelDegradationRun,
  restoreModelDegradationRun,
  listModelDegradationTaskPresets,
  createModelDegradationTaskPreset,
  updateModelDegradationTaskPreset,
  deleteModelDegradationTaskPreset,
  listModelDegradationSchedules,
  listModelDegradationScheduleGroups,
  createModelDegradationScheduleGroupKey,
  createModelDegradationSchedule,
  updateModelDegradationSchedule,
  deleteModelDegradationSchedule,
  runModelDegradationScheduleNow,
  listModelDegradationScheduledResults,
  listModelDegradationScheduledRounds,
  retryModelDegradationScheduledRound,
  reviewModelDegradationScheduledResults,
}

export default modelDegradationAPI
