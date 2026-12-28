/**
 * 模型降智检测 API。
 *
 * 凭据（Base URL / API Key）由用户在每次检测时提交，服务端只用一次、不保存，
 * 因此这里的请求体里带 api_key 是设计如此，不会在响应里回显。
 */

import { apiClient } from './client'

export type ModelDegradationTaskType = 'logic' | 'render'
export type ModelDegradationRunStatus = 'running' | 'completed' | 'failed' | 'cancelled'
export type ModelDegradationVerdict = 'normal' | 'degraded' | 'unknown'
export type ModelDegradationItemVerdict = 'ok' | 'degraded' | 'unknown' | 'generated'
export type ModelDegradationTriggerSource = 'manual' | 'scheduled'
export type ModelDegradationReviewStatus = 'approved' | 'pending' | 'rejected'

/**
 * 检测可选的上游协议。
 *
 * - chat_completions：OpenAI 兼容的 /chat/completions（Bearer 认证）
 * - responses：OpenAI Responses API 的 /responses（Bearer 认证）
 * - messages：Anthropic Messages API 的 /messages（x-api-key + anthropic-version）
 *
 * 后端 modelDegradationProtocols 是同一份清单，改动时要一起改。
 */
export const MODEL_AUDIT_PROTOCOLS = ['chat_completions', 'responses', 'messages'] as const

/** 检测使用的上游协议。 */
export type ModelDegradationProtocol = (typeof MODEL_AUDIT_PROTOCOLS)[number]

/**
 * 检测可选的思考等级档位（不含「不指定」）。
 *
 * 与源站（manxue.ai）的下拉一致，也是本仓 REASONING_EFFORT_LEVELS 的子集；
 * 后端 modelDegradationReasoningEfforts 是同一份清单，改动时要一起改。
 */
export const MODEL_AUDIT_REASONING_EFFORTS = ['low', 'medium', 'high', 'xhigh', 'max'] as const

/**
 * 检测可选的思考等级。
 *
 * 空串表示不指定 —— 请求体里不带该字段，由上游使用自身默认值。
 */
export type ModelDegradationReasoningEffort = '' | (typeof MODEL_AUDIT_REASONING_EFFORTS)[number]

/**
 * 生成题单题超时的可选档位（分钟）。
 *
 * 只是常用值，用户可以直接输入区间内的任意整数；
 * 区间与默认值与后端 modelDegradationRenderTaskTimeout(Min/Max) 一致，改动时要一起改。
 */
export const MODEL_AUDIT_RENDER_TIMEOUT_MINUTES = [5, 10, 15, 20, 30, 45, 60] as const

/** 生成题单题超时的默认值（分钟），与后端 modelDegradationRenderTaskTimeout 一致。 */
export const MODEL_AUDIT_RENDER_TIMEOUT_DEFAULT_MINUTES = 15

/** 生成题单题超时的可调范围（分钟），与后端 Min/Max 一致。 */
export const MODEL_AUDIT_RENDER_TIMEOUT_MIN_MINUTES = 1
export const MODEL_AUDIT_RENDER_TIMEOUT_MAX_MINUTES = 60

/**
 * 输出上限（token，含推理 token）的常用档位。
 *
 * 只是常用值，用户可以直接输入区间内的任意整数；不填表示按协议与模型自动取档
 * （Anthropic 老模型 8192、新一代 32000；chat / responses 16000）。
 * 区间与后端 modelDegradationMaxOutputTokensMin/Max 一致，改动时要一起改。
 */
export const MODEL_AUDIT_MAX_OUTPUT_TOKENS = [8192, 16000, 32000, 64000] as const

/** 输出上限的可调范围（token），与后端 Min/Max 一致。 */
export const MODEL_AUDIT_MAX_OUTPUT_TOKENS_MIN = 1024
export const MODEL_AUDIT_MAX_OUTPUT_TOKENS_MAX = 64000

export interface ModelDegradationItem {
  task_type: ModelDegradationTaskType
  task_key: string
  prompt: string
  expected: string
  response: string
  passed: boolean
  verdict: ModelDegradationItemVerdict | ''
  detail: string
  source_hash: string
  duration_ms: number
}

export interface ModelDegradationRun {
  id: number
  base_url: string
  model_id: string
  /** 本次检测使用的上游协议。 */
  protocol: ModelDegradationProtocol
  /** 本次检测使用的思考等级；空串表示未指定。 */
  reasoning_effort: ModelDegradationReasoningEffort
  /** 本次检测生成题的单题超时（秒）。 */
  render_timeout_seconds: number
  /**
   * 本次检测实际使用的输出上限（token，含推理 token）。
   * 新记录一定是解析后的确定值；0 只出现在该字段上线之前的历史行上。
   */
  max_output_tokens: number
  status: ModelDegradationRunStatus
  verdict: ModelDegradationVerdict
  logic_passed: number
  logic_total: number
  render_verdict: ModelDegradationItemVerdict | ''
  error_message: string
  duration_ms: number
  created_at: string
  completed_at?: string
  /** 这轮检测当前是否正有一次自动重试在进行（含退避等待期）；据此把状态文字切成「重试中」。 */
  retrying: boolean
  items?: ModelDegradationItem[]
  /** 发起者邮箱（脱敏），共享历史里所有人都看得到。 */
  owner_email: string
  /** 本次检测填的 Key 命中的平台分组名；空表示没识别出分组（第三方上游 Key 或未绑分组）。 */
  group_name: string
  /** 命中的分组 ID；没识别出分组时后端不下发这个字段。 */
  group_id?: number
  /** 命中分组的当前倍率（后端 JOIN groups 实时带出）；未命中分组时为 0。 */
  group_rate_multiplier: number
  /** 命中分组所属平台（后端 JOIN groups 实时带出）；未命中分组时为空串。 */
  group_platform: string
  /** 这条是不是当前登录者自己发起的；非本人不给「中止」入口。 */
  is_owner: boolean
  /** 本轮来源：manual（手动）/ scheduled（定时鹈鹕测试）。 */
  trigger_source?: ModelDegradationTriggerSource
  /** 定时轮次所属配置 ID；手动轮次不返回。 */
  schedule_id?: number
  /** 审核状态：手动轮次默认 approved；定时轮次先 pending，审核后流转。 */
  review_status?: ModelDegradationReviewStatus
  /** 审核备注（驳回原因等）。 */
  review_note?: string
  /** 审核时间，仅已审核的定时结果有。 */
  reviewed_at?: string
  /** 所属定时批次 ID；手动轮次不返回。 */
  round_id?: number
  /** 结构化失败分类（config_key / config_gateway / auth / timeout 等）；成功为空。 */
  failure_category?: string
  /** 管理员软删除时间；非空表示普通用户看不到这条结果，仅管理员可见并可恢复。 */
  deleted_at?: string | null
}

export interface StartModelDegradationPayload {
  base_url: string
  api_key: string
  model_id: string
  /** 上游协议；决定端点、认证头与响应体解析方式。 */
  protocol: ModelDegradationProtocol
  /** 思考等级；不传表示不指定，由上游使用默认值。 */
  reasoning_effort?: ModelDegradationReasoningEffort
  /** 生成题的单题超时（秒）；不传表示用服务端默认值（15 分钟）。 */
  render_timeout_seconds?: number
  /**
   * 输出上限（token，含推理 token）；不传表示按协议与模型自动取档。
   * 取值需落在 MODEL_AUDIT_MAX_OUTPUT_TOKENS_MIN~MAX 之间。
   */
  max_output_tokens?: number
  tasks?: ModelDegradationTaskType[]
  /** 本次要跑的具体题目；不传则按 tasks 跑该类型下的全部预制题。 */
  questions?: ModelDegradationQuestionPayload[]
}

/** 题库里的一道预制题。 */
export interface ModelDegradationTaskOption {
  task_type: ModelDegradationTaskType
  /** 预制题的标识；提交时原样回传即可。 */
  key: string
  /** 短标题，铺下拉选项用。 */
  title: string
  /** 题目全文。 */
  prompt: string
  /** 逻辑题的期望答案；生成题为空。 */
  expected: string
  /** 生成题的可选场景池；逻辑题没有这个字段。 */
  scenes?: string[]
}

/** 内置题库，按检测项分组。 */
export interface ModelDegradationTaskBank {
  logic: ModelDegradationTaskOption[]
  render: ModelDegradationTaskOption[]
}

/**
 * 一道要提交的题。
 *
 * 带 key 表示选的是预制题（服务端按 key 取正文与期望答案）；
 * key 为空则视为自定义题，正文取 prompt。
 */
export interface ModelDegradationQuestionPayload {
  task_type: ModelDegradationTaskType
  key?: string
  prompt?: string
  /** 自定义逻辑题的期望答案（数字）；预制题与生成题都不填。 */
  expected?: string
  /**
   * 预制生成题的场景；不传按服务端默认场景（热带海岛）处理。
   * 只对 key 为生成题的预制题生效，自定义题的题面里没有场景占位符。
   */
  scene?: string
}

export interface ListUpstreamModelsPayload {
  base_url: string
  api_key: string
  /** 协议决定 /models 用哪套认证头。 */
  protocol: ModelDegradationProtocol
}

/** 发起一次检测，立即返回任务记录（检测在服务端异步执行）。 */
export async function startModelDegradation(payload: StartModelDegradationPayload): Promise<ModelDegradationRun> {
  const { data } = await apiClient.post<ModelDegradationRun>('/model-degradation/runs', payload)
  return data
}

/**
 * 读取内置题库。
 *
 * 题库是编译期常量、与用户凭据无关，所以不需要先填 Base URL / API Key。
 * 放在服务端而不是前端硬编码，是为了让题目正文与判分用的期望答案只有一份。
 */
export async function listModelDegradationTasks(): Promise<ModelDegradationTaskBank> {
  const { data } = await apiClient.get<ModelDegradationTaskBank>('/model-degradation/tasks')
  return { logic: data.logic ?? [], render: data.render ?? [] }
}

/**
 * 用给定凭据读取上游的模型列表。
 *
 * 由服务端代理请求：浏览器直连第三方上游会被 CORS 挡掉，而且服务端还能
 * 复用与检测相同的地址校验（强制 HTTPS、拒绝私网）。
 */
export async function listUpstreamModels(
  payload: ListUpstreamModelsPayload
): Promise<string[]> {
  const { data } = await apiClient.post<{ models: string[] }>('/model-degradation/models', payload)
  return data.models ?? []
}

/** 读取单次检测详情（含各题明细）。 */
export async function getModelDegradationRun(id: number): Promise<ModelDegradationRun> {
  const { data } = await apiClient.get<ModelDegradationRun>(`/model-degradation/runs/${id}`)
  return data
}

/** 读取当前用户的检测历史。 */
export async function listModelDegradationRuns(limit = 20): Promise<ModelDegradationRun[]> {
  const { data } = await apiClient.get<{ items: ModelDegradationRun[] }>('/model-degradation/runs', {
    params: { limit }
  })
  return data.items ?? []
}

/**
 * 中止一轮仍在运行中的检测。
 *
 * 服务端会取消正在发出的上游请求，并把这一轮标记为已中止；
 * 已经跑完的题仍会保留在明细里。对已完结的记录会拿到 409。
 */
export async function cancelModelDegradationRun(id: number): Promise<void> {
  await apiClient.post(`/model-degradation/runs/${id}/cancel`)
}

export const modelDegradationAPI = {
  startModelDegradation,
  getModelDegradationRun,
  listModelDegradationRuns,
  listModelDegradationTasks,
  listUpstreamModels,
  cancelModelDegradationRun
}

export default modelDegradationAPI
