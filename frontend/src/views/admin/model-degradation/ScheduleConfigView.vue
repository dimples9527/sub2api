<template>
  <AppLayout>
    <AdminSectionTabs
      :tabs="modelDegradationTabs"
      active="/admin/model-degradation/schedules"
      aria-label="模型降智检测视图切换"
    />
    <div class="md-schedule-page">
      <header class="md-page-head">
        <h1>定时测试配置</h1>
        <div class="md-page-head-actions">
          <button type="button" class="md-btn" :disabled="loading" @click="reloadAll">
            <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
            刷新
          </button>
          <button type="button" class="md-btn md-btn-primary" @click="openCreateDialog">
            <Icon name="plus" size="sm" />
            新建配置
          </button>
        </div>
      </header>

      <div v-if="loading && schedules.length === 0" class="md-empty">正在加载定时配置…</div>
      <div v-else-if="schedules.length === 0" class="md-empty">
        <Icon name="calendar" size="lg" />
        <strong>暂无定时配置</strong>
        <button type="button" class="md-btn md-btn-primary" @click="openCreateDialog">
          <Icon name="plus" size="sm" />新建配置
        </button>
      </div>

      <section v-else class="md-schedule-grid">
        <article v-for="schedule in schedules" :key="schedule.id" class="md-schedule-card">
          <header class="md-card-head">
            <div class="md-card-title">
              <h2>{{ schedule.group_name || `分组 #${schedule.group_id}` }}</h2>
            </div>
            <div class="md-card-head-right">
              <span :class="['md-status', `md-status-${scheduleStatusTone(schedule)}`]">
                {{ scheduleStatusLabel(schedule) }}
              </span>
              <Toggle
                :model-value="schedule.enabled"
                :aria-label="schedule.enabled ? '停用该定时配置' : '启用该定时配置'"
                @update:model-value="(value) => toggleEnabled(schedule, value)"
              />
            </div>
          </header>

          <div v-if="!schedule.key_ready" class="md-warning">
            <Icon name="exclamationTriangle" size="sm" />
            <span>同名密钥不可用</span>
            <button
              type="button"
              class="md-btn md-btn-primary md-btn-sm"
              :disabled="keyCreatingId === schedule.id"
              @click="createCardKey(schedule)"
            >
              {{ keyCreatingId === schedule.id ? '创建中…' : '创建密钥' }}
            </button>
          </div>
          <div v-else-if="configFailureMessage(schedule)" class="md-warning">
            <Icon name="exclamationTriangle" size="sm" />
            <span>{{ configFailureMessage(schedule) }}</span>
            <button
              v-if="configFailureNeedsSettings(schedule)"
              type="button"
              class="md-btn md-btn-sm"
              @click="goSettings"
            >
              去系统设置
            </button>
          </div>

          <dl class="md-card-grid">
            <div>
              <dt>cron（Asia/Shanghai）</dt>
              <dd><code class="md-code">{{ schedule.cron_expr }}</code></dd>
            </div>
            <div>
              <dt>下次运行</dt>
              <dd>{{ schedule.next_run_at ? formatDateTimeToMinute(schedule.next_run_at) : '未启用' }}</dd>
            </div>
            <div>
              <dt>上次运行</dt>
              <dd>{{ schedule.last_run_at ? formatDateTimeToMinute(schedule.last_run_at) : '尚未运行' }}</dd>
            </div>
            <div>
              <dt>协议 / 思考等级</dt>
              <dd>{{ protocolLabel(schedule.protocol) }} · {{ effortLabel(schedule.reasoning_effort) }}</dd>
            </div>
            <div>
              <dt>测试题目</dt>
              <dd>{{ taskTitleOf(schedule.task_type, schedule.task_key) }}</dd>
            </div>
          </dl>

          <div v-if="schedule.latest_round" class="md-round-summary">
            <span :class="['md-round-badge', `md-status-${roundStatusTone(schedule.latest_round.status)}`]">
              {{ roundStatusLabel(schedule.latest_round.status) }}
            </span>
            <span>{{ roundSummary(schedule.latest_round) }}</span>
            <span class="md-muted">
              {{ formatDateTimeToMinute(schedule.latest_round.last_attempt_at || schedule.latest_round.created_at) }}
            </span>
          </div>

          <div class="md-card-block">
            <span class="md-block-label">测试模型（{{ schedule.model_ids.length }}）</span>
            <div class="md-tags">
              <span v-for="model in schedule.model_ids" :key="model" class="md-tag">{{ model }}</span>
            </div>
          </div>

          <p v-if="schedule.last_message && !schedule.latest_round" class="md-last-message">{{ schedule.last_message }}</p>

          <footer class="md-card-actions">
            <button
              type="button"
              class="md-btn md-btn-primary"
              :disabled="runningId === schedule.id"
              @click="runNow(schedule)"
            >
              <Icon name="play" size="sm" />
              {{ runningId === schedule.id ? '执行中…' : '立即执行' }}
            </button>
            <button
              v-if="canRetrySchedule(schedule)"
              type="button"
              class="md-btn"
              :disabled="retryingId === schedule.id"
              @click="retrySchedule(schedule)"
            >
              <Icon name="refresh" size="sm" />
              {{ retryingId === schedule.id ? '重跑中…' : retryButtonLabel(schedule) }}
            </button>
            <button type="button" class="md-btn" @click="openEditDialog(schedule)">
              <Icon name="cog" size="sm" />编辑
            </button>
            <button type="button" class="md-btn md-btn-danger" @click="pendingDelete = schedule">
              <Icon name="trash" size="sm" />删除
            </button>
          </footer>
        </article>
      </section>

      <BaseDialog
        :show="dialogOpen"
        :title="editingId ? '编辑定时配置' : '新建定时配置'"
        width="wide"
        @close="closeDialog"
      >
        <form class="md-form" @submit.prevent="submitForm">
          <div class="md-form-row">
            <div class="md-form-field md-form-platform">
              <label class="md-form-label">平台</label>
              <Select
                v-model="form.platform"
                :options="groupPlatformOptions"
                :disabled="!!editingId"
                :searchable="true"
                :clearable="false"
                aria-label="按平台筛选测试分组"
                @change="handlePlatformChange"
              />
            </div>
            <div class="md-form-field md-form-grow">
              <label class="md-form-label">测试分组 <span class="md-required">*</span></label>
              <Select
                v-model="form.groupId"
                :options="groupOptions"
                :disabled="!!editingId"
                placeholder="请选择分组"
                :searchable="true"
                :clearable="false"
                aria-label="测试分组"
                @change="handleGroupChange"
              />
              <div v-if="selectedGroup && !selectedGroup.key_ready" class="md-key-missing">
                <span>「{{ selectedGroup.group_name }}」尚未创建同名密钥。</span>
                <button
                  type="button"
                  class="md-btn md-btn-primary md-btn-sm"
                  :disabled="creatingKey"
                  @click="createGroupKey(selectedGroup)"
                >
                  {{ creatingKey ? '创建中…' : '创建同名密钥' }}
                </button>
              </div>
            </div>
          </div>

          <div class="md-form-row">
            <div class="md-form-field md-form-grow">
              <label class="md-form-label">cron 表达式（Asia/Shanghai） <span class="md-required">*</span></label>
              <Input
                v-model="form.cronExpr"
                placeholder="0 7 * * *"
                aria-label="cron 表达式"
              />
              <div class="md-cron-presets">
                <button
                  v-for="preset in cronPresets"
                  :key="preset.expr"
                  type="button"
                  class="md-preset"
                  @click="form.cronExpr = preset.expr"
                >
                  {{ preset.label }}
                </button>
              </div>
            </div>
            <div class="md-form-field md-form-toggle">
              <label class="md-form-label">启用</label>
              <div class="md-toggle-line">
                <Toggle
                  :model-value="form.enabled"
                  aria-label="启用定时配置"
                  @update:model-value="(value) => (form.enabled = value)"
                />
              </div>
            </div>
          </div>

          <div class="md-form-field">
            <label class="md-form-label">测试模型 <span class="md-required">*</span></label>
            <div v-if="form.modelIds.length" class="md-tags md-tags-input">
              <span v-for="model in form.modelIds" :key="model" class="md-tag md-tag-removable">
                {{ model }}
                <button type="button" :aria-label="`移除模型 ${model}`" @click="removeModel(model)">
                  <Icon name="x" size="xs" />
                </button>
              </span>
            </div>
            <div class="md-model-add-row">
              <Select
                v-model="modelPick"
                :options="modelPickOptions"
                :disabled="!form.groupId || loadingModelCandidates"
                :placeholder="loadingModelCandidates ? '加载模型候选中…' : '从分组可用模型中选择'"
                :searchable="true"
                :clearable="true"
                aria-label="从分组可用模型中选择"
                @change="handleAddCandidate"
              />
              <Input
                v-model="customModel"
                placeholder="或手动输入模型 ID"
                aria-label="手动输入模型 ID"
                @enter="addCustomModel"
              />
              <button type="button" class="md-btn" :disabled="!customModel.trim()" @click="addCustomModel">
                添加
              </button>
            </div>
          </div>

          <div class="md-form-field">
            <label class="md-form-label">测试题目 <span class="md-required">*</span></label>
            <Select
              v-model="form.taskSelection"
              :options="taskOptions"
              :searchable="true"
              :clearable="false"
              placeholder="从默认题库选择题目"
              aria-label="测试题目"
              @change="handleTaskSelectionChange"
            />
          </div>

          <details class="md-advanced">
            <summary>高级选项（协议、思考等级、超时与输出上限）</summary>
            <div class="md-form-row">
              <div class="md-form-field md-form-grow">
                <label class="md-form-label">上游协议</label>
                <Select
                  v-model="form.protocol"
                  :options="protocolOptions"
                  :searchable="false"
                  :clearable="false"
                  aria-label="上游协议"
                  @change="handleProtocolChange"
                />
              </div>
              <div class="md-form-field md-form-grow">
                <label class="md-form-label">思考等级</label>
                <Select
                  v-model="form.reasoningEffort"
                  :options="effortOptions"
                  :searchable="false"
                  :clearable="false"
                  aria-label="思考等级"
                />
              </div>
            </div>
            <div class="md-form-row">
              <div class="md-form-field md-form-grow">
                <label class="md-form-label">生成题超时（分钟）</label>
                <Input v-model="form.renderTimeoutMinutes" type="number" placeholder="15" aria-label="生成题超时分钟数" />
              </div>
              <div class="md-form-field md-form-grow">
                <label class="md-form-label">输出上限（tokens）</label>
                <Input v-model="form.maxOutputTokens" type="number" placeholder="留空按协议自动取档" aria-label="输出上限 tokens" />
              </div>
            </div>
            <div v-if="selectedRenderPreset" class="md-form-field">
              <label class="md-form-label">生成题场景</label>
              <Select
                v-model="form.scene"
                :options="sceneOptions"
                :searchable="false"
                aria-label="生成题场景"
              />
            </div>
          </details>

          <div class="md-form-footer">
            <button type="button" class="md-btn" :disabled="saving" @click="closeDialog">取消</button>
            <button type="submit" class="md-btn md-btn-primary" :disabled="saving">
              {{ saving ? '保存中…' : '保存配置' }}
            </button>
          </div>
        </form>
      </BaseDialog>

      <ConfirmDialog
        :show="pendingDelete !== null"
        title="删除定时配置"
        :message="pendingDelete ? `确定删除分组「${pendingDelete.group_name}」的定时测试配置吗？已产生的定时结果会保留。` : ''"
        confirm-text="删除"
        :danger="true"
        @cancel="pendingDelete = null"
        @confirm="confirmDelete"
      />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import AdminSectionTabs from '@/components/admin/AdminSectionTabs.vue'
import { modelDegradationTabs } from '@/features/model-monitor/sectionTabs'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatDateTimeToMinute } from '@/utils/format'
import { adminAPI } from '@/api/admin'
import type {
  ModelDegradationRound,
  ModelDegradationSchedule,
  ModelDegradationScheduleGroup,
  ModelDegradationSchedulePayload,
} from '@/api/admin/modelDegradation'
import type {
  ModelDegradationProtocol,
  ModelDegradationReasoningEffort,
} from '@/api/modelDegradation'
import { listModelDegradationTasks, type ModelDegradationTaskBank, type ModelDegradationTaskOption, type ModelDegradationTaskType } from '@/api/modelDegradation'
import { platformDisplayName } from '@/constants/platformCatalog'
import type { SelectOption } from '@/components/common/Select.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Input from '@/components/common/Input.vue'
import Select from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import Icon from '@/components/icons/Icon.vue'

const appStore = useAppStore()
const router = useRouter()

const loading = ref(false)
const schedules = ref<ModelDegradationSchedule[]>([])
const groups = ref<ModelDegradationScheduleGroup[]>([])
const taskBank = ref<ModelDegradationTaskBank>({ logic: [], render: [] })

const dialogOpen = ref(false)
const editingId = ref<number | null>(null)
const saving = ref(false)
const creatingKey = ref(false)
const runningId = ref<number | null>(null)
const retryingId = ref<number | null>(null)
const keyCreatingId = ref<number | null>(null)
const pendingDelete = ref<ModelDegradationSchedule | null>(null)

const modelCandidates = ref<string[]>([])
const loadingModelCandidates = ref(false)
const modelPick = ref<string | number | null>('')
const customModel = ref('')

interface ScheduleFormState {
  platform: string
  groupId: number | null
  enabled: boolean
  cronExpr: string
  modelIds: string[]
  protocol: ModelDegradationProtocol
  reasoningEffort: ModelDegradationReasoningEffort
  renderTimeoutMinutes: string
  maxOutputTokens: string
  taskSelection: string
  scene: string
}

const defaultForm = (): ScheduleFormState => ({
  platform: '',
  groupId: null,
  enabled: true,
  cronExpr: '0 7 * * *',
  modelIds: [],
  // 与手动降智检测的默认档保持一致：responses 协议 + medium 思考 + 15 分钟超时。
  protocol: 'responses',
  reasoningEffort: 'medium',
  renderTimeoutMinutes: '15',
  maxOutputTokens: '',
  taskSelection: '',
  scene: '',
})

const form = reactive<ScheduleFormState>(defaultForm())

const cronPresets = [
  { label: '每天 07:00', expr: '0 7 * * *' },
  { label: '每 6 小时', expr: '0 */6 * * *' },
  { label: '每天 00:00', expr: '0 0 * * *' },
]

const protocolOptions: SelectOption[] = [
  { value: 'responses', label: 'Responses API（/responses）' },
  { value: 'chat_completions', label: 'Chat Completions（/chat/completions）' },
  { value: 'messages', label: 'Anthropic Messages（/messages）' },
]

const effortOptions: SelectOption[] = [
  { value: '', label: '不指定' },
  { value: 'low', label: 'low' },
  { value: 'medium', label: 'medium' },
  { value: 'high', label: 'high' },
  { value: 'xhigh', label: 'xhigh' },
  { value: 'max', label: 'max' },
]

const taskOptionValue = (taskType: ModelDegradationTaskType, key: string) => `${taskType}:${key}`

const parseTaskSelection = (value: string): { taskType: ModelDegradationTaskType; taskKey: string } | null => {
  const sep = value.indexOf(':')
  if (sep <= 0) return null
  const taskType = value.slice(0, sep)
  const taskKey = value.slice(sep + 1)
  if ((taskType !== 'logic' && taskType !== 'render') || !taskKey) return null
  return { taskType, taskKey }
}

const allTaskPresets = computed<ModelDegradationTaskOption[]>(() => [
  ...taskBank.value.logic,
  ...taskBank.value.render,
])

const taskOptions = computed<SelectOption[]>(() =>
  allTaskPresets.value.map((preset) => ({
    value: taskOptionValue(preset.task_type, preset.key),
    label: `${preset.task_type === 'logic' ? '逻辑题' : '生成题'} · ${preset.title}`,
  })),
)

// 默认与旧行为一致：取题库里排序最靠前的生成题。
const defaultTaskSelection = () => {
  const firstRender = taskBank.value.render[0]
  return firstRender ? taskOptionValue(firstRender.task_type, firstRender.key) : ''
}

const selectedTaskPreset = computed<ModelDegradationTaskOption | null>(() => {
  const parsed = parseTaskSelection(form.taskSelection)
  if (!parsed) return null
  return allTaskPresets.value.find(
    (preset) => preset.task_type === parsed.taskType && preset.key === parsed.taskKey,
  ) ?? null
})

const selectedRenderPreset = computed(() =>
  selectedTaskPreset.value?.task_type === 'render' ? selectedTaskPreset.value : null,
)

const sceneOptions = computed<SelectOption[]>(() => [
  { value: '', label: '不限定场景（默认）' },
  ...(selectedRenderPreset.value?.scenes ?? []).map((scene) => ({ value: scene, label: scene })),
])

const taskTitleOf = (taskType: string, taskKey: string) => {
  if (!taskType && !taskKey) return '默认生成题（题库首道）'
  const preset = allTaskPresets.value.find(
    (item) => item.task_type === taskType && item.key === taskKey,
  )
  return preset
    ? `${preset.task_type === 'logic' ? '逻辑题' : '生成题'} · ${preset.title}`
    : `${taskType} · ${taskKey}`
}

const handleTaskSelectionChange = () => {
  if (!selectedRenderPreset.value) {
    form.scene = ''
    return
  }
  const allowed = selectedRenderPreset.value.scenes ?? []
  if (form.scene && !allowed.includes(form.scene)) form.scene = ''
}

const groupPlatformOptions = computed<SelectOption[]>(() => {
  const platforms = new Set<string>()
  for (const group of groups.value) {
    if (group.platform) platforms.add(group.platform)
  }
  return [
    { value: '', label: '全部平台' },
    ...[...platforms].map((platform) => ({ value: platform, label: platformDisplayName(platform) })),
  ]
})

const filteredGroups = computed(() => {
  const platform = form.platform
  if (!platform) return groups.value
  return groups.value.filter((group) => group.platform === platform)
})

const groupOptions = computed<SelectOption[]>(() =>
  filteredGroups.value.map((group) => ({
    value: group.group_id,
    label: group.key_ready
      ? `${group.group_name}（ID ${group.group_id}）`
      : `${group.group_name}（需创建同名密钥）`,
  })),
)

const selectedGroup = computed(() =>
  groups.value.find((group) => group.group_id === form.groupId) ?? null,
)

const modelPickOptions = computed<SelectOption[]>(() =>
  modelCandidates.value
    .filter((model) => !form.modelIds.includes(model))
    .map((model) => ({ value: model, label: model })),
)

const protocolLabel = (protocol: string) => {
  if (protocol === 'responses') return 'Responses'
  if (protocol === 'messages') return 'Messages'
  if (protocol === 'chat_completions') return 'Chat Completions'
  return protocol || '—'
}

const effortLabel = (effort: string) => effort || '不指定'

const statusLabel = (status: string) => {
  switch (status) {
    case 'running':
      return '执行中'
    case 'triggered':
      return '已触发'
    case 'skipped':
      return '已跳过'
    case 'failed':
      return '失败'
    default:
      return '暂无运行'
  }
}

const roundStatusLabel = (status: string) => {
  switch (status) {
    case 'running':
      return '执行中'
    case 'success':
      return '成功'
    case 'partial_failed':
      return '部分失败'
    case 'failed':
      return '失败'
    default:
      return status || '—'
  }
}

const roundStatusTone = (status: string) => {
  if (status === 'success') return 'triggered'
  return status || 'idle'
}

// 配置卡状态优先反映最近一轮的最终结果（成功 / 部分失败 / 失败 / 执行中），
// 没有批次时才退回 last_status（如已跳过）。
const scheduleStatusTone = (schedule: ModelDegradationSchedule) => {
  if (schedule.latest_round) return roundStatusTone(schedule.latest_round.status)
  return schedule.last_status || 'idle'
}

const scheduleStatusLabel = (schedule: ModelDegradationSchedule) => {
  if (schedule.latest_round) return roundStatusLabel(schedule.latest_round.status)
  return statusLabel(schedule.last_status)
}

const roundSummary = (round: ModelDegradationRound) => {
  if (round.error_category) {
    const prefix = round.repeat_count > 1 ? `连续 ${round.repeat_count} 次 · ` : ''
    return `${prefix}共 ${round.total_models} 个模型未执行`
  }
  const parts = [`成功 ${round.success_models}`]
  if (round.failed_models > 0) parts.push(`未产出/失败 ${round.failed_models}`)
  parts.push(`共 ${round.total_models} 个模型`)
  return parts.join(' · ')
}

const configFailureMessage = (schedule: ModelDegradationSchedule) => {
  const round = schedule.latest_round
  if (!round || !round.error_category?.startsWith('config_')) return ''
  return round.error_message || '配置未就绪'
}

const configFailureNeedsSettings = (schedule: ModelDegradationSchedule) => {
  const category = schedule.latest_round?.error_category || ''
  return category === 'config_gateway' || category === 'config_other'
}

const canRetrySchedule = (schedule: ModelDegradationSchedule) => {
  const round = schedule.latest_round
  if (!round || round.status === 'running') return false
  return round.failed_models > 0 || Boolean(round.error_category)
}

const retryButtonLabel = (schedule: ModelDegradationSchedule) =>
  schedule.latest_round?.error_category?.startsWith('config_') ? '重试本轮' : '重跑失败模型'

const goSettings = () => {
  void router.push('/admin/settings')
}

const createCardKey = async (schedule: ModelDegradationSchedule) => {
  if (keyCreatingId.value !== null) return
  keyCreatingId.value = schedule.id
  try {
    const result = await adminAPI.modelDegradation.createModelDegradationScheduleGroupKey(schedule.group_id)
    appStore.showSuccess(
      result.created
        ? `已为分组「${schedule.group_name}」创建同名密钥`
        : `分组「${schedule.group_name}」已存在同名密钥`,
    )
    await reloadAll()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '创建同名密钥失败'))
  } finally {
    keyCreatingId.value = null
  }
}

const retrySchedule = async (schedule: ModelDegradationSchedule) => {
  const round = schedule.latest_round
  if (!round || retryingId.value !== null) return
  retryingId.value = schedule.id
  try {
    const isConfigFailure = Boolean(round.error_category?.startsWith('config_'))
    await adminAPI.modelDegradation.retryModelDegradationScheduledRound(round.id)
    appStore.showSuccess(
      isConfigFailure
        ? `已重试分组「${schedule.group_name}」本轮定时测试`
        : `已重跑分组「${schedule.group_name}」的失败模型`,
    )
    await reloadAll()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '重跑失败模型失败'))
  } finally {
    retryingId.value = null
  }
}

const loadSchedules = async () => {
  schedules.value = await adminAPI.modelDegradation.listModelDegradationSchedules()
}

const loadGroups = async () => {
  groups.value = await adminAPI.modelDegradation.listModelDegradationScheduleGroups()
}

const loadModelCandidates = async (groupId: number | null) => {
  modelCandidates.value = []
  if (!groupId) return
  loadingModelCandidates.value = true
  try {
    modelCandidates.value = await adminAPI.groups.getModelAllowlistCandidates(groupId)
  } catch (error) {
    console.error('Failed to load group model candidates:', error)
  } finally {
    loadingModelCandidates.value = false
  }
}

const loadTasks = async () => {
  try {
    taskBank.value = await listModelDegradationTasks()
    if (dialogOpen.value && editingId.value === null && !form.taskSelection) {
      form.taskSelection = defaultTaskSelection()
    }
  } catch (error) {
    console.error('Failed to load degradation task options:', error)
  }
}

const reloadAll = async () => {
  loading.value = true
  try {
    await Promise.all([loadSchedules(), loadGroups()])
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '加载定时配置失败'))
  } finally {
    loading.value = false
  }
}

const resetForm = (next: ScheduleFormState) => {
  Object.assign(form, next)
  modelPick.value = ''
  customModel.value = ''
  modelCandidates.value = []
}

const openCreateDialog = async () => {
  editingId.value = null
  resetForm({ ...defaultForm(), taskSelection: defaultTaskSelection() })
  dialogOpen.value = true
  await reloadAll()
}

const openEditDialog = async (schedule: ModelDegradationSchedule) => {
  editingId.value = schedule.id
  resetForm({
    platform: groups.value.find((group) => group.group_id === schedule.group_id)?.platform || '',
    groupId: schedule.group_id,
    enabled: schedule.enabled,
    cronExpr: schedule.cron_expr,
    modelIds: [...schedule.model_ids],
    protocol: schedule.protocol || 'responses',
    reasoningEffort: schedule.reasoning_effort || '',
    renderTimeoutMinutes: String(Math.max(1, Math.round((schedule.render_timeout_seconds || 900) / 60))),
    maxOutputTokens: schedule.max_output_tokens > 0 ? String(schedule.max_output_tokens) : '',
    taskSelection: schedule.task_type && schedule.task_key
      ? taskOptionValue(schedule.task_type as ModelDegradationTaskType, schedule.task_key)
      : defaultTaskSelection(),
    scene: schedule.scene || '',
  })
  dialogOpen.value = true
  await loadModelCandidates(schedule.group_id)
}

const closeDialog = () => {
  if (saving.value) return
  dialogOpen.value = false
}

const handlePlatformChange = () => {
  const current = groups.value.find((group) => group.group_id === form.groupId)
  if (current && form.platform && current.platform !== form.platform) {
    form.groupId = null
    modelPick.value = ''
    modelCandidates.value = []
  }
}

const handleGroupChange = () => {
  modelPick.value = ''
  void loadModelCandidates(form.groupId)
}

const handleProtocolChange = () => {
  if (form.protocol === 'messages') form.reasoningEffort = ''
}

const addModel = (raw: string) => {
  const model = raw.trim()
  if (!model || form.modelIds.includes(model)) return
  form.modelIds.push(model)
}

const handleAddCandidate = (value: string | number | boolean | null) => {
  if (typeof value === 'string' && value.trim()) addModel(value)
  modelPick.value = ''
}

const addCustomModel = () => {
  if (!customModel.value.trim()) return
  addModel(customModel.value)
  customModel.value = ''
}

const removeModel = (model: string) => {
  form.modelIds = form.modelIds.filter((item) => item !== model)
}

const createGroupKey = async (group: ModelDegradationScheduleGroup) => {
  if (creatingKey.value) return
  creatingKey.value = true
  try {
    const result = await adminAPI.modelDegradation.createModelDegradationScheduleGroupKey(group.group_id)
    group.key_ready = true
    appStore.showSuccess(
      result.created
        ? `已为分组「${group.group_name}」创建同名密钥`
        : `分组「${group.group_name}」已存在同名密钥`,
    )
    await loadGroups()
    await loadSchedules()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '创建同名密钥失败'))
  } finally {
    creatingKey.value = false
  }
}

const buildPayload = (): ModelDegradationSchedulePayload | null => {
  if (!form.groupId) {
    appStore.showError('请选择测试分组')
    return null
  }
  if (selectedGroup.value && !selectedGroup.value.key_ready) {
    appStore.showError('该分组尚未创建同名可用密钥，请先点击「创建同名密钥」')
    return null
  }
  if (!form.cronExpr.trim()) {
    appStore.showError('请填写 cron 表达式')
    return null
  }
  if (form.modelIds.length === 0) {
    appStore.showError('请至少选择一个测试模型')
    return null
  }
  const selectedTask = parseTaskSelection(form.taskSelection)
  if (!selectedTask) {
    appStore.showError('请选择题库题目')
    return null
  }
  const timeoutMinutes = Number(form.renderTimeoutMinutes)
  if (!Number.isInteger(timeoutMinutes) || timeoutMinutes < 1 || timeoutMinutes > 60) {
    appStore.showError('生成题超时需在 1~60 分钟之间')
    return null
  }
  let maxOutputTokens = 0
  if (form.maxOutputTokens.trim() !== '') {
    maxOutputTokens = Number(form.maxOutputTokens)
    if (!Number.isInteger(maxOutputTokens) || maxOutputTokens < 1024 || maxOutputTokens > 64000) {
      appStore.showError('输出上限需在 1024~64000 tokens 之间')
      return null
    }
  }
  return {
    group_id: form.groupId,
    enabled: form.enabled,
    cron_expr: form.cronExpr.trim(),
    model_ids: [...form.modelIds],
    protocol: form.protocol,
    reasoning_effort: form.reasoningEffort || '',
    render_timeout_seconds: timeoutMinutes * 60,
    max_output_tokens: maxOutputTokens,
    task_type: selectedTask.taskType,
    task_key: selectedTask.taskKey,
    scene: selectedRenderPreset.value ? form.scene || '' : '',
  }
}

const submitForm = async () => {
  if (saving.value) return
  const payload = buildPayload()
  if (!payload) return
  saving.value = true
  try {
    if (editingId.value) {
      await adminAPI.modelDegradation.updateModelDegradationSchedule(editingId.value, payload)
      appStore.showSuccess('定时配置已更新')
    } else {
      await adminAPI.modelDegradation.createModelDegradationSchedule(payload)
      appStore.showSuccess('定时配置已创建')
    }
    dialogOpen.value = false
    await reloadAll()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '保存定时配置失败'))
  } finally {
    saving.value = false
  }
}

const toggleEnabled = async (schedule: ModelDegradationSchedule, enabled: boolean) => {
  if (schedule.enabled === enabled) return
  try {
    await adminAPI.modelDegradation.updateModelDegradationSchedule(schedule.id, {
      group_id: schedule.group_id,
      enabled,
      cron_expr: schedule.cron_expr,
      model_ids: [...schedule.model_ids],
      protocol: schedule.protocol,
      reasoning_effort: schedule.reasoning_effort || '',
      render_timeout_seconds: schedule.render_timeout_seconds,
      max_output_tokens: schedule.max_output_tokens,
      task_type: schedule.task_type || '',
      task_key: schedule.task_key || '',
      scene: schedule.scene || '',
    })
    appStore.showSuccess(enabled ? '已启用定时配置' : '已停用定时配置')
    await reloadAll()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '更新启停状态失败'))
  }
}

const runNow = async (schedule: ModelDegradationSchedule) => {
  if (runningId.value !== null) return
  runningId.value = schedule.id
  try {
    await adminAPI.modelDegradation.runModelDegradationScheduleNow(schedule.id)
    appStore.showSuccess(`已触发「${schedule.group_name}」本轮定时测试，结果请到定时测试结果页查看`)
    await reloadAll()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '立即执行失败'))
  } finally {
    runningId.value = null
  }
}

const confirmDelete = async () => {
  const target = pendingDelete.value
  if (!target) return
  pendingDelete.value = null
  try {
    await adminAPI.modelDegradation.deleteModelDegradationSchedule(target.id)
    appStore.showSuccess(`已删除分组「${target.group_name}」的定时配置`)
    await reloadAll()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '删除定时配置失败'))
  }
}

onMounted(async () => {
  await Promise.all([reloadAll(), loadTasks()])
})
</script>

<style scoped>
.md-schedule-page {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
}

.md-page-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 1rem 1.25rem;
  border: 1px solid #e5e7eb;
  border-radius: 1rem;
  background: #ffffff;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
}

.dark .md-page-head {
  border-color: #374151;
  background: linear-gradient(135deg, #1f2937 0%, #111827 55%);
}

.md-page-head-copy {
  max-width: 52rem;
}

.md-kicker {
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: rgb(var(--color-primary-600));
}

.dark .md-kicker {
  color: rgb(var(--color-primary-300));
}

.md-page-head h1 {
  margin: 0;
  font-size: 1.25rem;
  font-weight: 700;
  color: #111827;
}

.dark .md-page-head h1 {
  color: #f9fafb;
}

.md-page-head p {
  margin-top: 0.35rem;
  font-size: 0.8125rem;
  line-height: 1.6;
  color: #6b7280;
}

.dark .md-page-head p {
  color: #9ca3af;
}

.md-page-head-actions,
.md-card-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
}

.md-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  min-height: 2.25rem;
  padding: 0.45rem 0.8rem;
  border: 1px solid #e5e7eb;
  border-radius: 0.5rem;
  background: #ffffff;
  color: #374151;
  font-size: 0.8125rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}

.md-btn:hover:not(:disabled) {
  background: #f9fafb;
  border-color: #d1d5db;
}

.md-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.dark .md-btn {
  border-color: #374151;
  background: #1f2937;
  color: #e5e7eb;
}

.dark .md-btn:hover:not(:disabled) {
  background: #374151;
}

.md-btn-primary {
  border-color: rgb(var(--color-primary-600));
  background: rgb(var(--color-primary-600));
  color: #ffffff;
}

.md-btn-primary:hover:not(:disabled) {
  border-color: rgb(var(--color-primary-700));
  background: rgb(var(--color-primary-700));
}

.md-btn-danger {
  border-color: #fecaca;
  color: #b91c1c;
}

.md-btn-danger:hover:not(:disabled) {
  border-color: #fca5a5;
  background: #fef2f2;
}

.dark .md-btn-danger {
  border-color: rgba(248, 113, 113, 0.35);
  color: #fca5a5;
}

.md-btn-sm {
  min-height: 1.85rem;
  padding: 0.25rem 0.6rem;
  font-size: 0.75rem;
}

.md-summary-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 0.75rem;
}

.md-summary-card {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
  padding: 0.9rem 1rem;
  border: 1px solid #e5e7eb;
  border-radius: 0.85rem;
  background: #ffffff;
}

.dark .md-summary-card {
  border-color: #374151;
  background: #1f2937;
}

.md-summary-card span {
  font-size: 0.75rem;
  color: #6b7280;
}

.dark .md-summary-card span,
.dark .md-summary-card small {
  color: #9ca3af;
}

.md-summary-card strong {
  font-size: 1.5rem;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
  color: #111827;
}

.dark .md-summary-card strong {
  color: #f9fafb;
}

.md-summary-card strong.is-danger {
  color: #dc2626;
}

.md-summary-card small {
  font-size: 0.6875rem;
  color: #9ca3af;
}

.md-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.5rem;
  padding: 3rem 1rem;
  border: 1px dashed #d1d5db;
  border-radius: 1rem;
  color: #6b7280;
  text-align: center;
}

.dark .md-empty {
  border-color: #374151;
  color: #9ca3af;
}

.md-empty strong {
  color: #111827;
}

.dark .md-empty strong {
  color: #f9fafb;
}

.md-empty p {
  max-width: 28rem;
  font-size: 0.8125rem;
}

.md-schedule-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));
  gap: 1rem;
}

.md-schedule-card {
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
  padding: 1rem 1.1rem;
  border: 1px solid #e5e7eb;
  border-radius: 1rem;
  background: #ffffff;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
}

.dark .md-schedule-card {
  border-color: #374151;
  background: #1f2937;
}

.md-card-head {
  display: flex;
  justify-content: space-between;
  gap: 0.75rem;
  align-items: flex-start;
}

.md-card-title h2 {
  font-size: 1rem;
  font-weight: 700;
  color: #111827;
}

.dark .md-card-title h2 {
  color: #f9fafb;
}

.md-muted {
  font-size: 0.6875rem;
  color: #9ca3af;
}

.md-card-head-right {
  display: flex;
  align-items: center;
  gap: 0.6rem;
}

.md-status {
  display: inline-flex;
  align-items: center;
  padding: 0.15rem 0.5rem;
  border-radius: 999px;
  font-size: 0.6875rem;
  font-weight: 600;
  background: #f3f4f6;
  color: #4b5563;
}

.dark .md-status {
  background: #374151;
  color: #d1d5db;
}

.md-status-triggered {
  background: #dcfce7;
  color: #166534;
}

.dark .md-status-triggered {
  background: rgba(22, 163, 74, 0.2);
  color: #86efac;
}

.md-status-failed {
  background: #fee2e2;
  color: #b91c1c;
}

.dark .md-status-failed {
  background: rgba(220, 38, 38, 0.2);
  color: #fca5a5;
}

.md-status-skipped {
  background: #fef3c7;
  color: #92400e;
}

.dark .md-status-skipped {
  background: rgba(217, 119, 6, 0.2);
  color: #fcd34d;
}

.md-status-running {
  background: #dbeafe;
  color: #1d4ed8;
}

.dark .md-status-running {
  background: rgba(37, 99, 235, 0.2);
  color: #93c5fd;
}

.md-status-success {
  background: #dcfce7;
  color: #166534;
}

.dark .md-status-success {
  background: rgba(22, 163, 74, 0.2);
  color: #86efac;
}

.md-status-partial_failed {
  background: #ffedd5;
  color: #c2410c;
}

.dark .md-status-partial_failed {
  background: rgba(234, 88, 12, 0.2);
  color: #fdba74;
}

.md-warning {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem;
  padding: 0.55rem 0.65rem;
  border: 1px solid #fde68a;
  border-radius: 0.6rem;
  background: #fffbeb;
  color: #92400e;
  font-size: 0.75rem;
  line-height: 1.5;
}

.dark .md-warning {
  border-color: rgba(217, 119, 6, 0.35);
  background: rgba(217, 119, 6, 0.12);
  color: #fcd34d;
}

.md-card-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.6rem 0.9rem;
}

.md-card-grid dt {
  font-size: 0.6875rem;
  color: #9ca3af;
}

.md-card-grid dd {
  margin-top: 0.15rem;
  font-size: 0.8125rem;
  color: #111827;
}

.dark .md-card-grid dd {
  color: #e5e7eb;
}

.md-code {
  padding: 0.1rem 0.35rem;
  border-radius: 0.35rem;
  background: #f3f4f6;
  font-size: 0.75rem;
  color: rgb(var(--color-primary-700));
}

.dark .md-code {
  background: #111827;
  color: rgb(var(--color-primary-300));
}

.md-card-block {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}

.md-block-label {
  font-size: 0.6875rem;
  color: #9ca3af;
}

.md-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
}

.md-tag {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  padding: 0.15rem 0.45rem;
  border-radius: 0.4rem;
  background: rgb(var(--color-primary-50));
  color: rgb(var(--color-primary-700));
  font-size: 0.75rem;
}

.dark .md-tag {
  background: rgb(var(--color-primary-500) / 0.16);
  color: rgb(var(--color-primary-300));
}

.md-tag-removable button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: inherit;
  opacity: 0.7;
}

.md-tag-removable button:hover {
  opacity: 1;
}

.md-tags-input {
  padding: 0.4rem;
  border: 1px solid #e5e7eb;
  border-radius: 0.5rem;
  min-height: 2.4rem;
}

.dark .md-tags-input {
  border-color: #374151;
}

.md-last-message {
  font-size: 0.75rem;
  line-height: 1.5;
  color: #6b7280;
  overflow-wrap: anywhere;
}

.dark .md-last-message {
  color: #9ca3af;
}

.md-last-message span {
  color: #9ca3af;
}

.md-round-summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.75rem;
  color: #374151;
}

.dark .md-round-summary {
  color: #d1d5db;
}

.md-round-badge {
  display: inline-flex;
  align-items: center;
  padding: 0.1rem 0.45rem;
  border-radius: 999px;
  font-size: 0.6875rem;
  font-weight: 600;
}

.md-card-actions {
  margin-top: auto;
  padding-top: 0.25rem;
}

.md-form {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.md-form-field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}

.md-form-label {
  font-size: 0.8125rem;
  font-weight: 600;
  color: #374151;
}

.dark .md-form-label {
  color: #e5e7eb;
}

.md-required {
  color: #dc2626;
}

.md-form-hint {
  font-size: 0.75rem;
  line-height: 1.5;
  color: #6b7280;
}

.dark .md-form-hint {
  color: #9ca3af;
}

.md-form-row {
  display: flex;
  flex-wrap: wrap;
  gap: 0.9rem;
  align-items: flex-start;
}

.md-form-grow {
  flex: 1 1 200px;
  min-width: 0;
}

.md-form-platform {
  flex: 0 0 12rem;
  min-width: 10rem;
}

.md-form-toggle {
  flex: 0 0 auto;
  min-width: 150px;
}

.md-toggle-line {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  min-height: 2.4rem;
  font-size: 0.75rem;
  color: #6b7280;
}

.dark .md-toggle-line {
  color: #9ca3af;
}

.md-cron-presets {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
}

.md-preset {
  padding: 0.15rem 0.5rem;
  border: 1px solid #e5e7eb;
  border-radius: 999px;
  background: #f9fafb;
  color: #4b5563;
  font-size: 0.6875rem;
  cursor: pointer;
}

.md-preset:hover {
  border-color: rgb(var(--color-primary-600));
  color: rgb(var(--color-primary-700));
}

.dark .md-preset {
  border-color: #374151;
  background: #111827;
  color: #d1d5db;
}

.md-key-missing {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  padding: 0.55rem 0.7rem;
  border: 1px solid #fde68a;
  border-radius: 0.6rem;
  background: #fffbeb;
  color: #92400e;
  font-size: 0.75rem;
}

.dark .md-key-missing {
  border-color: rgba(217, 119, 6, 0.35);
  background: rgba(217, 119, 6, 0.12);
  color: #fcd34d;
}

.md-model-add-row {
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr) auto;
  gap: 0.5rem;
  align-items: center;
}

.md-advanced {
  padding: 0.65rem 0.8rem;
  border: 1px solid #e5e7eb;
  border-radius: 0.65rem;
  background: #f9fafb;
}

.dark .md-advanced {
  border-color: #374151;
  background: #111827;
}

.md-advanced summary {
  cursor: pointer;
  font-size: 0.8125rem;
  font-weight: 600;
  color: #374151;
}

.dark .md-advanced summary {
  color: #e5e7eb;
}

.md-advanced[open] summary {
  margin-bottom: 0.75rem;
}

.md-advanced .md-form-field + .md-form-field,
.md-advanced .md-form-row + .md-form-row {
  margin-top: 0.75rem;
}

.md-form-footer {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
  padding-top: 0.25rem;
}

@media (max-width: 640px) {
  .md-summary-grid {
    grid-template-columns: 1fr;
  }

  .md-model-add-row {
    grid-template-columns: 1fr;
  }
}
</style>
