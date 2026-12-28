<template>
  <AppLayout>
    <AdminSectionTabs
      :tabs="modelDegradationTabs"
      active="/admin/model-degradation/scheduled-results"
      aria-label="模型降智检测视图切换"
    />
    <div class="md-result-page">
      <header class="md-page-head">
        <h1>定时测试结果</h1>
        <div class="md-page-head-actions">
          <button type="button" class="md-btn" @click="goHistoryWall">
            <Icon name="externalLink" size="sm" />打开检测历史墙
          </button>
          <button type="button" class="md-btn" :disabled="loading" @click="reload">
            <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />刷新
          </button>
        </div>
      </header>

      <section class="md-tabs-card">
        <div class="md-tabs-row">
          <div class="md-tabs" role="tablist" aria-label="审核状态">
            <button
              v-for="tab in tabs"
              :key="tab.value"
              type="button"
              role="tab"
              :aria-selected="activeTab === tab.value"
              :class="['md-tab', { 'is-active': activeTab === tab.value }]"
              @click="switchTab(tab.value)"
            >
              <span>{{ tab.label }}</span>
              <span class="md-tab-count">{{ tabCount(tab.value) }}</span>
            </button>
          </div>

          <div class="md-view-switch" role="group" aria-label="结果展示方式">
            <button
              type="button"
              :class="['md-view-btn', { 'is-active': viewMode === 'group' }]"
              :aria-pressed="viewMode === 'group'"
              @click="switchViewMode('group')"
            >
              按分组
            </button>
            <button
              type="button"
              :class="['md-view-btn', { 'is-active': viewMode === 'round' }]"
              :aria-pressed="viewMode === 'round'"
              @click="switchViewMode('round')"
            >
              按轮次
            </button>
          </div>

          <div class="md-group-tags" role="group" aria-label="按分组筛选">
            <button
              type="button"
              :class="['md-group-tag', { 'is-active': selectedGroupIds === null }]"
              :aria-pressed="selectedGroupIds === null"
              @click="selectAllGroups"
            >
              全部
            </button>
            <button
              v-for="group in groupTagOptions"
              :key="group.group_id"
              type="button"
              :class="['md-group-tag', { 'is-active': isGroupSelected(group.group_id) }]"
              :aria-pressed="isGroupSelected(group.group_id)"
              @click="toggleGroupTag(group.group_id)"
            >
              {{ group.group_name }}
            </button>
          </div>
        </div>

        <div class="md-filter-row">
          <div class="md-filter-item">
            <Select
              v-model="platformFilter"
              :options="platformFilterOptions"
              :searchable="true"
              :clearable="false"
              aria-label="按平台筛选"
              @change="handlePlatformChange"
            />
          </div>
          <div class="md-filter-item">
            <Select
              v-model="statusFilter"
              :options="statusFilterOptions"
              :searchable="false"
              :clearable="false"
              aria-label="按运行状态筛选"
              @change="reload"
            />
          </div>
          <div class="md-filter-item">
            <Input
              v-model="modelFilter"
              placeholder="筛选模型"
              @enter="reload"
              @blur="handleModelFilterBlur"
            />
          </div>

          <div v-if="activeTab === 'pending' && selectableRuns.length > 0" class="md-batch-bar">
            <label class="md-check-label">
              <input
                type="checkbox"
                :checked="allSelectableSelected"
                :indeterminate.prop="someSelectableSelected && !allSelectableSelected"
                @change="toggleSelectAll($event)"
              />
              <span>全选（{{ selectableRuns.length }}）</span>
            </label>
            <span class="md-muted">已选 {{ selectedIds.length }} 条</span>
            <button
              type="button"
              class="md-btn md-btn-primary md-btn-sm"
              :disabled="reviewing || selectedIds.length === 0"
              @click="batchApprove"
            >
              <Icon name="check" size="sm" />批量通过
            </button>
            <button
              type="button"
              class="md-btn md-btn-sm"
              :disabled="reviewing || selectedIds.length === 0"
              @click="selectedIds = []"
            >
              清空选择
            </button>
          </div>
        </div>
      </section>

      <div v-if="loading && items.length === 0" class="md-empty">正在加载定时测试结果…</div>
      <div v-else-if="resultSections.length === 0" class="md-empty">
        <Icon name="inbox" size="lg" />
        <strong>暂无定时结果</strong>
      </div>

      <div v-else class="md-result-groups">
        <section v-for="section in resultSections" :key="section.key" class="md-result-group">
          <header class="md-result-group-head">
            <h2>{{ section.label }}</h2>
            <template v-if="section.round">
              <span class="md-round-trigger">{{ triggerTypeLabel(section.round.trigger_type) }}</span>
              <span :class="['md-badge', `md-run-${roundTone(section.round)}`]">
                {{ roundStatusLabel(section.round.status) }}
              </span>
              <span class="md-muted">{{ roundCountsLabel(section.round) }}</span>
              <span class="md-muted">
                {{ formatDateTimeToMinute(section.round.last_attempt_at || section.round.created_at) }}
              </span>
              <button
                v-if="canRetryRound(section.round)"
                type="button"
                class="md-btn md-btn-sm"
                :disabled="retryingRoundId === section.round.id"
                @click="retryRound(section.round)"
              >
                <Icon name="refresh" size="sm" />
                {{ retryingRoundId === section.round.id ? '重跑中…' : retryRoundLabel(section.round) }}
              </button>
            </template>
            <span v-else class="md-result-group-count">{{ section.runs.length }}</span>
            <span class="md-result-group-rule" aria-hidden="true"></span>
          </header>

          <div v-if="section.round && section.round.error_category" class="md-round-error">
            <Icon name="exclamationTriangle" size="sm" />
            <span>{{ failureCategoryLabel(section.round.error_category) }}：{{ section.round.error_message || '配置未就绪' }}</span>
            <span v-if="section.round.repeat_count > 1" class="md-round-repeat">
              连续 {{ section.round.repeat_count }} 次
            </span>
            <button
              v-if="roundNeedsSettings(section.round)"
              type="button"
              class="md-btn md-btn-sm"
              @click="goSettings"
            >
              去系统设置
            </button>
            <button
              v-if="roundNeedsKey(section.round) && section.round.group_id"
              type="button"
              class="md-btn md-btn-primary md-btn-sm"
              :disabled="keyCreatingRoundId === section.round.id"
              @click="createRoundKey(section.round)"
            >
              {{ keyCreatingRoundId === section.round.id ? '创建中…' : '创建同名密钥' }}
            </button>
          </div>

          <div v-if="section.runs.length" class="md-result-grid">
            <article v-for="run in section.runs" :key="run.id" class="md-result-card">
              <header class="md-result-head">
                <label
                  v-if="isSelectable(run)"
                  class="md-card-check"
                  :aria-label="`选择 ${run.model_id}`"
                >
                  <input
                    type="checkbox"
                    :checked="selectedIds.includes(run.id)"
                    @change="toggleSelected(run.id, $event)"
                  />
                </label>
                <div class="md-result-title">
                  <h2>{{ run.model_id }}</h2>
                </div>
                <div class="md-result-badges">
                  <span :class="['md-badge', `md-review-${run.review_status || 'pending'}`]">
                    {{ reviewLabel(run.review_status) }}
                  </span>
                  <span :class="['md-badge', `md-run-${runStatusTone(run)}`]">{{ runStatusLabel(run) }}</span>
                </div>
              </header>

              <div
                class="md-preview"
                role="button"
                tabindex="0"
                :aria-label="`查看 ${run.model_id} 的详情`"
                @click="openDetail(run)"
                @keydown.enter.prevent="openDetail(run)"
                @keydown.space.prevent="openDetail(run)"
              >
                <iframe
                  v-if="previewHtml(run)"
                  :srcdoc="artworkSrcdoc(previewHtml(run))"
                  sandbox=""
                  class="md-preview-frame"
                  tabindex="-1"
                  aria-hidden="true"
                  title="鹈鹕作品预览"
                ></iframe>
                <div v-else class="md-preview-placeholder">
                  <Icon :name="run.status === 'running' ? 'clock' : 'image'" size="md" />
                  <span>{{ previewPlaceholder(run) }}</span>
                </div>
              </div>

              <p class="md-result-meta-line">
                {{ formatDateTimeToMinute(run.created_at) }} · {{ formatDuration(run.duration_ms) }}
              </p>

              <p v-if="failureReasonOf(run)" class="md-error-line">
                <span v-if="run.failure_category" class="md-failure-tag">
                  {{ failureCategoryLabel(run.failure_category) }}
                </span>
                <Icon name="exclamationTriangle" size="sm" />{{ failureReasonOf(run) }}
              </p>
              <p v-if="artworkWarningOf(run)" class="md-warning-line">
                <Icon name="exclamationTriangle" size="sm" />{{ artworkWarningOf(run) }}
              </p>
              <p v-if="run.review_note" class="md-note-line">审核备注：{{ run.review_note }}</p>

              <footer class="md-result-actions">
                <button type="button" class="md-btn md-btn-sm" @click="openDetail(run)">
                  <Icon name="search" size="sm" />查看详情
                </button>
                <template v-if="run.review_status === 'pending'">
                  <button
                    type="button"
                    class="md-btn md-btn-primary md-btn-sm"
                    :disabled="reviewing || !isApprovable(run)"
                    :title="!isApprovable(run) ? '仅成功产出作品的检测结果可通过' : undefined"
                    @click="approveOne(run)"
                  >
                    <Icon name="check" size="sm" />通过
                  </button>
                  <button
                    type="button"
                    class="md-btn md-btn-danger md-btn-sm"
                    :disabled="reviewing"
                    @click="openRejectDialog([run.id])"
                  >
                    <Icon name="x" size="sm" />驳回
                  </button>
                </template>
              </footer>
            </article>
          </div>
          <p v-else-if="section.round && section.round.error_category" class="md-round-empty">
            本轮未生成模型检测记录
          </p>
        </section>
      </div>

      <BaseDialog
        :show="detailTarget !== null"
        title="定时结果详情"
        width="extra-wide"
        @close="detailTarget = null"
      >
        <div v-if="detailRunData" class="md-detail">
          <div class="md-detail-head">
            <div>
              <h3>{{ detailRunData.group_name || `分组 #${detailRunData.group_id ?? '—'}` }}</h3>
              <p class="md-muted">{{ detailRunData.model_id }} · {{ formatDateTimeToMinute(detailRunData.created_at) }}</p>
            </div>
            <div class="md-result-badges">
              <span :class="['md-badge', `md-review-${detailRunData.review_status || 'pending'}`]">
                {{ reviewLabel(detailRunData.review_status) }}
              </span>
              <span :class="['md-badge', `md-run-${runStatusTone(detailRunData)}`]">{{ runStatusLabel(detailRunData) }}</span>
            </div>
          </div>

          <div class="md-detail-stage">
            <template v-if="previewHtml(detailRunData)">
              <iframe
                :srcdoc="artworkSrcdoc(previewHtml(detailRunData))"
                sandbox=""
                class="md-detail-frame"
                title="鹈鹕作品预览"
              ></iframe>
            </template>
            <div v-else class="md-preview-placeholder">
              <Icon name="image" size="lg" />
              <span>{{ previewPlaceholder(detailRunData) }}</span>
            </div>
          </div>

          <p v-if="failureReasonOf(detailRunData)" class="md-error-line">
            <span v-if="detailRunData.failure_category" class="md-failure-tag">
              {{ failureCategoryLabel(detailRunData.failure_category) }}
            </span>
            <Icon name="exclamationTriangle" size="sm" />{{ failureReasonOf(detailRunData) }}
          </p>
          <p v-if="artworkWarningOf(detailRunData)" class="md-warning-line">
            <Icon name="exclamationTriangle" size="sm" />{{ artworkWarningOf(detailRunData) }}
          </p>

          <dl class="md-detail-grid">
            <div><dt>检测记录 ID</dt><dd>#{{ detailRunData.id }}</dd></div>
            <div><dt>定时配置 ID</dt><dd>{{ detailRunData.schedule_id ? `#${detailRunData.schedule_id}` : '—' }}</dd></div>
            <div v-if="detailRunData.round_id"><dt>批次 ID</dt><dd>#{{ detailRunData.round_id }}</dd></div>
            <div><dt>来源</dt><dd>定时任务</dd></div>
            <div><dt>耗时</dt><dd>{{ formatDuration(detailRunData.duration_ms) }}</dd></div>
            <div><dt>协议</dt><dd>{{ protocolLabel(detailRunData.protocol) }}</dd></div>
            <div><dt>思考等级</dt><dd>{{ detailRunData.reasoning_effort || '不指定' }}</dd></div>
            <div><dt>生成题超时</dt><dd>{{ Math.round((detailRunData.render_timeout_seconds || 0) / 60) }} 分钟</dd></div>
            <div><dt>输出上限</dt><dd>{{ detailRunData.max_output_tokens || '未记录' }} tokens</dd></div>
            <div v-if="detailRunData.reviewed_at"><dt>审核时间</dt><dd>{{ formatDateTimeToMinute(detailRunData.reviewed_at) }}</dd></div>
            <div v-if="detailRunData.review_note"><dt>审核备注</dt><dd>{{ detailRunData.review_note }}</dd></div>
          </dl>

          <div v-if="(detailRunData.items || []).length" class="md-items">
            <h4>题目明细</h4>
            <div v-for="item in detailRunData.items || []" :key="item.task_key" class="md-item">
              <div class="md-item-head">
                <span class="md-badge md-run-completed">{{ item.verdict || (item.passed ? '通过' : '未通过') }}</span>
                <span class="md-muted">{{ formatDuration(item.duration_ms) }}</span>
              </div>
              <p class="md-item-prompt">{{ item.prompt }}</p>
              <p v-if="item.detail" class="md-item-detail">
                {{ item.verdict === 'unknown' ? '失败原因：' : '判定说明：' }}{{ item.detail }}
              </p>
            </div>
          </div>

          <div v-if="detailRunData.review_status === 'pending'" class="md-detail-actions">
            <button
              type="button"
              class="md-btn md-btn-danger"
              :disabled="reviewing"
              @click="openRejectDialog([detailRunData.id])"
            >
              <Icon name="x" size="sm" />驳回
            </button>
            <button
              type="button"
              class="md-btn md-btn-primary"
              :disabled="reviewing || !isApprovable(detailRunData)"
              :title="!isApprovable(detailRunData) ? '仅成功产出作品的检测结果可通过' : undefined"
              @click="approveFromDetail"
            >
              <Icon name="check" size="sm" />通过并展示到历史墙
            </button>
          </div>
          <p v-else class="md-review-done">
            <template v-if="detailRunData.review_status === 'approved'">
              已通过审核，该记录已在检测历史墙展示。
            </template>
            <template v-else>该结果已驳回，不会在检测历史墙展示。</template>
          </p>
        </div>
        <div v-else class="md-empty">正在加载结果详情…</div>
      </BaseDialog>

      <BaseDialog
        :show="rejectDialogOpen"
        title="驳回定时结果"
        width="normal"
        @close="closeRejectDialog"
      >
        <div class="md-reject-form">
          <p class="md-form-hint">
            确定驳回选中的 {{ rejectTargets.length }} 条定时结果吗？驳回后不会在检测历史墙展示，记录仍保留在定时结果页。
          </p>
          <TextArea
            v-model="rejectNote"
            label="驳回备注（可选）"
            placeholder="填写驳回原因，便于后续追溯"
            :rows="3"
          />
        </div>
        <template #footer>
          <div class="md-form-footer">
            <button type="button" class="md-btn" :disabled="reviewing" @click="closeRejectDialog">取消</button>
            <button type="button" class="md-btn md-btn-danger" :disabled="reviewing" @click="confirmReject">
              {{ reviewing ? '提交中…' : '确认驳回' }}
            </button>
          </div>
        </template>
      </BaseDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import AdminSectionTabs from '@/components/admin/AdminSectionTabs.vue'
import { modelDegradationTabs } from '@/features/model-monitor/sectionTabs'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatDateTimeToMinute } from '@/utils/format'
import { adminAPI } from '@/api/admin'
import type {
  ModelDegradationRound,
  ModelDegradationScheduledResultCounts,
} from '@/api/admin/modelDegradation'
import { platformDisplayName } from '@/constants/platformCatalog'
import { getModelDegradationRun } from '@/api/modelDegradation'
import type { ModelDegradationRun } from '@/api/modelDegradation'
import type { SelectOption } from '@/components/common/Select.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Input from '@/components/common/Input.vue'
import Select from '@/components/common/Select.vue'
import TextArea from '@/components/common/TextArea.vue'
import Icon from '@/components/icons/Icon.vue'

const router = useRouter()
const appStore = useAppStore()

const tabs = [
  { value: 'pending', label: '待审核' },
  { value: 'approved', label: '已通过' },
  { value: 'rejected', label: '已驳回' },
  { value: '', label: '全部' },
] as const

type ReviewTab = (typeof tabs)[number]['value']

const activeTab = ref<ReviewTab>('pending')
// 结果展示方式：按分组（默认）或按轮次（每次任务一个批次章节）。
const viewMode = ref<'group' | 'round'>('group')
const loading = ref(false)
const reviewing = ref(false)
const retryingRoundId = ref<number | null>(null)
const keyCreatingRoundId = ref<number | null>(null)
const items = ref<ModelDegradationRun[]>([])
const rounds = ref<ModelDegradationRound[]>([])
const platformFilterOptions = computed<SelectOption[]>(() => {
  const platforms = new Set<string>()
  for (const group of observedGroups.value) {
    const platform = groupPlatformById.value[group.group_id]
    if (platform) platforms.add(platform)
  }
  return [
    { value: '', label: '全部平台' },
    ...[...platforms].map((platform) => ({ value: platform, label: platformDisplayName(platform) })),
  ]
})

// 当前平台下可见的分组标签：有平台过滤时只铺该平台的分组，避免标签过多。
const groupTagOptions = computed(() => {
  const platform = typeof platformFilter.value === 'string' ? platformFilter.value : ''
  if (!platform) return observedGroups.value
  return observedGroups.value.filter((group) => groupPlatformById.value[group.group_id] === platform)
})

const filteredRounds = computed(() => {
  const platform = typeof platformFilter.value === 'string' ? platformFilter.value : ''
  let list = rounds.value
  if (platform) {
    list = list.filter((round) => groupPlatformById.value[round.group_id] === platform)
  }
  const selected = selectedGroupIds.value
  if (selected === null) return list
  return list.filter((round) => selected.includes(round.group_id))
})

const filteredItems = computed(() => {
  if (viewMode.value === 'round') {
    return filteredRounds.value.flatMap((round) => round.runs ?? [])
  }
  const platform = typeof platformFilter.value === 'string' ? platformFilter.value : ''
  let list = items.value
  if (platform) {
    list = list.filter((run) => run.group_id != null && groupPlatformById.value[run.group_id] === platform)
  }
  const selected = selectedGroupIds.value
  if (selected === null) return list
  return list.filter((run) => run.group_id != null && selected.includes(run.group_id))
})

const handlePlatformChange = () => {
  selectedGroupIds.value = null
  selectedIds.value = []
}

const isGroupSelected = (groupId: number) => {
  const selected = selectedGroupIds.value
  return selected === null || selected.includes(groupId)
}

const selectAllGroups = () => {
  selectedGroupIds.value = null
  selectedIds.value = []
}

const toggleGroupTag = (groupId: number) => {
  const allIds = groupTagOptions.value.map((group) => group.group_id)
  const current = selectedGroupIds.value
  if (current === null) {
    // 从「全部」点某个分组时，直接收窄到该分组。
    selectedGroupIds.value = [groupId]
  } else if (current.includes(groupId)) {
    const next = current.filter((id) => id !== groupId)
    selectedGroupIds.value = next.length > 0 ? next : null
  } else {
    const next = [...current, groupId]
    selectedGroupIds.value = next.length >= allIds.length ? null : next
  }
  selectedIds.value = []
}

// 结果按分组归类展示：同一分组的模型结果放在同一节，节顺序按该组最近一条记录出现顺序。
const groupedResults = computed(() => {
  const buckets = new Map<string, { key: string; label: string; runs: ModelDegradationRun[] }>()
  for (const run of filteredItems.value) {
    const key = run.group_id != null ? `g:${run.group_id}` : `n:${run.group_name || 'none'}`
    const label = run.group_name || (run.group_id != null ? `分组 #${run.group_id}` : '未分组')
    const bucket = buckets.get(key)
    if (bucket) bucket.runs.push(run)
    else buckets.set(key, { key, label, runs: [run] })
  }
  return [...buckets.values()]
})

interface ResultSection {
  key: string
  label: string
  runs: ModelDegradationRun[]
  round: ModelDegradationRound | null
}

// 分组视图与轮次视图共用一套分节渲染：分组视图一节一个分组，轮次视图一节一个批次。
const resultSections = computed<ResultSection[]>(() => {
  if (viewMode.value === 'round') {
    return filteredRounds.value.map((round) => ({
      key: `r:${round.id}`,
      label: round.group_name || `分组 #${round.group_id}`,
      runs: round.runs ?? [],
      round,
    }))
  }
  return groupedResults.value.map((group) => ({
    key: group.key,
    label: group.label,
    runs: group.runs,
    round: null,
  }))
})
const counts = ref<ModelDegradationScheduledResultCounts>({ pending: 0, approved: 0, rejected: 0, total: 0 })
// 已观察到的定时结果分组（跨刷新累加）：只把确实有定时结果的分组铺成标签，
// 且切换 Tab 时已选分组的标签不会消失。
const observedGroups = ref<Array<{ group_id: number; group_name: string }>>([])
// 分组 ID → 平台：用于平台过滤与收窄分组标签（来自管理端分组列表；已删除分组无平台信息，归入「全部平台」）。
const groupPlatformById = ref<Record<number, string>>({})
const platformFilter = ref<string | number | null>('')

// 分组筛选改为标签多选：null 表示「全部」，否则只展示选中的分组（可同时选多个）。
const selectedGroupIds = ref<number[] | null>(null)
const statusFilter = ref<string | number | null>('')
const modelFilter = ref('')

const detailCache = ref<Record<number, ModelDegradationRun>>({})
const detailLoadingIds = ref<Record<number, boolean>>({})
const detailTarget = ref<ModelDegradationRun | null>(null)

const selectedIds = ref<number[]>([])
const rejectDialogOpen = ref(false)
const rejectTargets = ref<number[]>([])
const rejectNote = ref('')

const statusFilterOptions: SelectOption[] = [
  { value: '', label: '全部运行状态' },
  { value: 'running', label: '检测中' },
  { value: 'completed', label: '已完成' },
  { value: 'failed', label: '失败' },
  { value: 'cancelled', label: '已中止' },
]

const tabCount = (value: ReviewTab) => {
  if (value === '') return counts.value.total ?? 0
  return counts.value[value] ?? 0
}

const selectableRuns = computed(() => filteredItems.value.filter(isSelectable))

const allSelectableSelected = computed(
  () =>
    selectableRuns.value.length > 0 &&
    selectableRuns.value.every((run) => selectedIds.value.includes(run.id)),
)

const someSelectableSelected = computed(() =>
  selectableRuns.value.some((run) => selectedIds.value.includes(run.id)),
)

const detailRunData = computed<ModelDegradationRun | null>(() => {
  if (!detailTarget.value) return null
  return detailCache.value[detailTarget.value.id] ?? detailTarget.value
})

// 只有成功产出结果的完成轮次可通过审核；执行超时/上游失败会落成 completed + unknown，不可通过。
// 生成题看 render_verdict，逻辑题看 logic_total 与整体 verdict。
const isApprovable = (run: ModelDegradationRun) =>
  run.status === 'completed' &&
  ((run.render_verdict !== 'unknown' && run.render_verdict !== '') ||
    (run.logic_total > 0 && run.verdict !== 'unknown'))

const isSelectable = (run: ModelDegradationRun) => run.review_status === 'pending' && isApprovable(run)

const runStatusTone = (run: ModelDegradationRun) => {
  if (run.status === 'completed' && !isApprovable(run)) return 'failed'
  return run.status
}

// 失败原因：启动失败/中止等写在 run.error_message；执行期失败（超时、上游报错、未产出）
// 写在生成题明细的 item.detail 里，详情缓存加载后即可直接展示在卡片上。
const failureReasonOf = (run: ModelDegradationRun) => {
  if (run.error_message) return run.error_message
  const detail = detailCache.value[run.id]
  if (!detail) return ''
  const items = detail.items ?? []
  const renderItem = items.find((item) => item.task_type === 'render')
  if (renderItem && (renderItem.verdict === 'unknown' || run.render_verdict === 'unknown')) {
    return renderItem.detail || ''
  }
  const logicItem = items.find((item) => item.task_type === 'logic' && item.verdict === 'unknown')
  return logicItem?.detail || ''
}

// 作品已生成但缺少校验码等软警告：来自生成题明细 detail（不阻断通过，只提示审核人核对）。
const artworkWarningOf = (run: ModelDegradationRun) => {
  const detail = detailCache.value[run.id]
  if (!detail) return ''
  const renderItem = (detail.items ?? []).find((item) => item.task_type === 'render')
  if (!renderItem || renderItem.verdict === 'unknown') return ''
  return (renderItem.detail || '').trim()
}

const FAILURE_CATEGORY_LABELS: Record<string, string> = {
  config_key: '配置 · 密钥',
  config_gateway: '配置 · 网关',
  config_other: '配置问题',
  auth: '鉴权失败',
  model: '模型不可用',
  timeout: '响应超时',
  upstream: '上游异常',
  output_limit: '输出截断',
  invalid_artwork: '作品无效',
  interrupted: '执行中断',
  other: '执行失败',
}

const failureCategoryLabel = (category?: string) => {
  if (!category) return ''
  return FAILURE_CATEGORY_LABELS[category] ?? category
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

const roundTone = (round: ModelDegradationRound) => {
  switch (round.status) {
    case 'success':
      return 'completed'
    case 'partial_failed':
      return 'partial_failed'
    case 'failed':
      return 'failed'
    case 'running':
      return 'running'
    default:
      return round.status || 'failed'
  }
}

const triggerTypeLabel = (trigger?: string) => {
  if (trigger === 'manual') return '立即执行'
  if (trigger === 'retry') return '失败重跑'
  return '定时'
}

const roundCountsLabel = (round: ModelDegradationRound) => {
  if (round.error_category) return `共 ${round.total_models} 个模型未执行`
  return `成功 ${round.success_models} · 失败 ${round.failed_models} / 共 ${round.total_models}`
}

const roundNeedsSettings = (round: ModelDegradationRound) =>
  round.error_category === 'config_gateway' || round.error_category === 'config_other'

const roundNeedsKey = (round: ModelDegradationRound) => round.error_category === 'config_key'

const canRetryRound = (round: ModelDegradationRound) =>
  round.status !== 'running' && (round.failed_models > 0 || Boolean(round.error_category))

const retryRoundLabel = (round: ModelDegradationRound) =>
  round.error_category?.startsWith('config_') ? '重试本轮' : '重跑失败模型'

const reviewLabel = (status?: string) => {
  if (status === 'approved') return '已通过'
  if (status === 'rejected') return '已驳回'
  return '待审核'
}

const protocolLabel = (protocol?: string) => {
  if (protocol === 'responses') return 'Responses'
  if (protocol === 'messages') return 'Messages'
  if (protocol === 'chat_completions') return 'Chat Completions'
  return protocol || '—'
}

const runStatusLabel = (run: ModelDegradationRun) => {
  if (run.status === 'running') return '检测中'
  if (run.status === 'failed') return '失败'
  if (run.status === 'cancelled') return '已中止'
  if (run.status === 'completed') {
    if (run.render_verdict === 'degraded') return '降智'
    if (run.render_verdict === 'unknown') return '未产出'
    if (!run.render_verdict && run.logic_total > 0) {
      if (run.verdict === 'degraded') return '降智'
      if (run.verdict === 'unknown') return '未产出'
      return '已通过'
    }
    return '已生成'
  }
  return run.status || '—'
}

const formatDuration = (ms?: number) => {
  const value = Math.max(0, Number(ms ?? 0))
  if (value < 1000) return `${value} ms`
  const seconds = Math.round(value / 1000)
  if (seconds < 60) return `${seconds} 秒`
  return `${Math.floor(seconds / 60)} 分 ${seconds % 60} 秒`
}

// ---- 作品预览辅助（与用户端降智检测页口径一致：只截取模型输出里的 SVG/Canvas 源码）----
const ARTWORK_CODE_REGEX = /<(svg|canvas)\b/i
const ARTWORK_DOCTYPE_REGEX = /<!doctype\s+html\s*>/gi
const ARTWORK_HTML_TAG_REGEX = /<html[\s>]/gi

const lastMatchBefore = (regex: RegExp, text: string, limit: number) => {
  let found: RegExpMatchArray | null = null
  for (const match of text.matchAll(regex)) {
    if ((match.index ?? limit) >= limit) break
    found = match
  }
  return found
}

const extractArtworkHtml = (raw: string) => {
  if (!raw || !ARTWORK_CODE_REGEX.test(raw)) return ''
  const close = /<\/html\s*>/i.exec(raw)
  const limit = close ? close.index : raw.length
  const doctype = lastMatchBefore(ARTWORK_DOCTYPE_REGEX, raw, limit)
  const htmlTag = lastMatchBefore(ARTWORK_HTML_TAG_REGEX, raw, limit)
  const doctypeIsHead =
    !!doctype && /^\s*</.test(raw.slice((doctype.index ?? 0) + doctype[0].length))
  const start = doctypeIsHead ? (doctype?.index ?? -1) : (htmlTag?.index ?? -1)
  if (start >= 0) {
    return (close ? raw.slice(start, close.index + close[0].length) : raw.slice(start)).trim()
  }
  const codeStart = raw.search(ARTWORK_CODE_REGEX)
  const endSvg = raw.lastIndexOf('</svg>')
  const endCanvas = raw.lastIndexOf('</canvas>')
  const fragEnd = Math.max(endSvg < 0 ? -1 : endSvg + 6, endCanvas < 0 ? -1 : endCanvas + 9)
  return raw.slice(codeStart, fragEnd > codeStart ? fragEnd : undefined).trim()
}

const SCROLLBAR_HIDE_STYLE =
  '<style>html,body{scrollbar-width:none!important;-ms-overflow-style:none!important}' +
  'html::-webkit-scrollbar,body::-webkit-scrollbar{width:0!important;height:0!important;display:none!important}</style>'

const ARTWORK_FRAGMENT_DOC_STYLE =
  '<style>html,body{margin:0;width:100%;height:100%;overflow:hidden;background:#fff}' +
  'body>svg{display:block;width:100%!important;height:100%!important}' +
  'body>canvas{display:block;width:100%;height:100%}</style>'

const ARTWORK_SVG_OPEN_TAG_REGEX = /^<svg\b[^>]*>/i
const ARTWORK_SVG_VIEWBOX_REGEX = /\bviewBox\s*=/i
const ARTWORK_SVG_PAR_REGEX = /\bpreserveAspectRatio\s*=\s*(?:"[^"]*"|'[^']*')/i

const readArtworkSvgPixelSize = (openTag: string) => {
  const readAttr = (name: string) => {
    const match = new RegExp(`(?:^|\\s)${name}\\s*=\\s*(?:"([^"]*)"|'([^']*)')`, 'i').exec(openTag)
    const value = (match?.[1] ?? match?.[2] ?? '').trim()
    if (!/^\d+(?:\.\d+)?(?:px)?$/i.test(value)) return ''
    return value.replace(/px$/i, '')
  }
  const width = readAttr('width')
  const height = readAttr('height')
  return width && height ? `0 0 ${width} ${height}` : ''
}

const wrapArtworkFragment = (fragment: string) => {
  const openTag = ARTWORK_SVG_OPEN_TAG_REGEX.exec(fragment)?.[0] ?? ''
  let artwork = fragment
  if (openTag) {
    let tag = openTag
    // 无 viewBox 时按像素宽高补一个，否则拉大元素也没有缩放基准。
    if (!ARTWORK_SVG_VIEWBOX_REGEX.test(tag)) {
      const viewBox = readArtworkSvgPixelSize(tag)
      if (viewBox) tag = tag.replace(/^(<svg)\b/i, `$1 viewBox="${viewBox}"`)
    }
    // 强制铺满裁切：作品比例与 16:10 卡片不一致时不留白边（与用户端历史墙一致）。
    tag = ARTWORK_SVG_PAR_REGEX.test(tag)
      ? tag.replace(ARTWORK_SVG_PAR_REGEX, 'preserveAspectRatio="xMidYMid slice"')
      : tag.replace(/^(<svg)\b/i, '$1 preserveAspectRatio="xMidYMid slice"')
    artwork = tag + fragment.slice(openTag.length)
  }
  return `<!doctype html><html><head><meta charset="utf-8">${ARTWORK_FRAGMENT_DOC_STYLE}</head><body>${artwork}</body></html>`
}

const artworkSrcdoc = (html: string) => {
  if (!html) return ''
  const source = html.trimStart()
  const document = /^<(?:svg|canvas)\b/i.test(source) ? wrapArtworkFragment(source) : html
  return `${document}${SCROLLBAR_HIDE_STYLE}`
}

const previewHtml = (run: ModelDegradationRun | null) => {
  if (!run) return ''
  const detail = detailCache.value[run.id] ?? run
  const renderItem = (detail.items ?? []).find((item) => item.task_type === 'render')
  return renderItem ? extractArtworkHtml(renderItem.response) : ''
}

const previewPlaceholder = (run: ModelDegradationRun) => {
  if (run.status === 'running') return '检测进行中'
  if (detailLoadingIds.value[run.id]) return '正在加载作品预览…'
  if (!detailCache.value[run.id]) return '点击查看详情加载预览'
  if (run.status !== 'completed') return '未生成作品'
  if (run.render_verdict === 'unknown') return '未产出作品'
  return '本轮没有可预览的作品源码'
}

const loadDetail = async (run: ModelDegradationRun, force = false) => {
  if (!force && detailCache.value[run.id]) return
  if (detailLoadingIds.value[run.id]) return
  detailLoadingIds.value = { ...detailLoadingIds.value, [run.id]: true }
  try {
    const detail = await getModelDegradationRun(run.id)
    detailCache.value = { ...detailCache.value, [run.id]: detail }
  } catch (error) {
    console.error('Failed to load scheduled result detail:', error)
  } finally {
    const next = { ...detailLoadingIds.value }
    delete next[run.id]
    detailLoadingIds.value = next
  }
}

const prefetchVisibleDetails = async () => {
  const targets = filteredItems.value.slice(0, 24)
  for (const run of targets) {
    if (!detailCache.value[run.id]) {
      await loadDetail(run)
    }
  }
}

const loadGroupPlatforms = async () => {
  try {
    const groups = await adminAPI.modelDegradation.listModelDegradationScheduleGroups()
    const mapping: Record<number, string> = {}
    for (const group of groups) mapping[group.group_id] = group.platform
    groupPlatformById.value = mapping
  } catch (error) {
    console.error('Failed to load group platforms:', error)
  }
}

const buildQuery = () => ({
  review_status: activeTab.value,
  model_id: modelFilter.value.trim(),
  status: typeof statusFilter.value === 'string' ? statusFilter.value : '',
  limit: 100,
})

const rememberGroups = (list: Array<{ group_id?: number; group_name?: string }>) => {
  const knownIds = new Set(observedGroups.value.map((group) => group.group_id))
  const additions: Array<{ group_id: number; group_name: string }> = []
  for (const item of list) {
    if (item.group_id == null || knownIds.has(item.group_id)) continue
    knownIds.add(item.group_id)
    additions.push({
      group_id: item.group_id,
      group_name: item.group_name || `分组 #${item.group_id}`,
    })
  }
  if (additions.length) observedGroups.value = [...observedGroups.value, ...additions]
}

const reload = async () => {
  loading.value = true
  try {
    if (viewMode.value === 'round') {
      const response = await adminAPI.modelDegradation.listModelDegradationScheduledRounds(buildQuery())
      rounds.value = response.items
      items.value = []
      counts.value = response.counts
      rememberGroups(response.items.map((round) => ({ group_id: round.group_id, group_name: round.group_name })))
      // 补齐各批次内部的运行记录中未单独列出的分组（防御性）。
      rememberGroups(response.items.flatMap((round) => round.runs ?? []))
    } else {
      const response = await adminAPI.modelDegradation.listModelDegradationScheduledResults(buildQuery())
      items.value = response.items
      rounds.value = []
      counts.value = response.counts
      rememberGroups(response.items)
    }
    selectedIds.value = selectedIds.value.filter((id) =>
      filteredItems.value.some((run) => run.id === id && isSelectable(run)),
    )
    void prefetchVisibleDetails()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '加载定时测试结果失败'))
  } finally {
    loading.value = false
  }
}

const switchViewMode = (mode: 'group' | 'round') => {
  if (viewMode.value === mode) return
  viewMode.value = mode
  selectedIds.value = []
  void reload()
}

const goSettings = () => {
  void router.push('/admin/settings')
}

const createRoundKey = async (round: ModelDegradationRound) => {
  if (keyCreatingRoundId.value !== null) return
  keyCreatingRoundId.value = round.id
  try {
    const result = await adminAPI.modelDegradation.createModelDegradationScheduleGroupKey(round.group_id)
    appStore.showSuccess(
      result.created
        ? `已为分组「${round.group_name}」创建同名密钥`
        : `分组「${round.group_name}」已存在同名密钥`,
    )
    await reload()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '创建同名密钥失败'))
  } finally {
    keyCreatingRoundId.value = null
  }
}

const retryRound = async (round: ModelDegradationRound) => {
  if (retryingRoundId.value !== null) return
  retryingRoundId.value = round.id
  try {
    const isConfigFailure = Boolean(round.error_category?.startsWith('config_'))
    await adminAPI.modelDegradation.retryModelDegradationScheduledRound(round.id)
    appStore.showSuccess(
      isConfigFailure
        ? `已重试分组「${round.group_name}」本轮定时测试`
        : `已重跑分组「${round.group_name}」的失败模型`,
    )
    selectedIds.value = []
    await reload()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '重跑失败模型失败'))
  } finally {
    retryingRoundId.value = null
  }
}

const switchTab = (tab: ReviewTab) => {
  if (activeTab.value === tab) return
  activeTab.value = tab
  selectedIds.value = []
  void reload()
}

const handleModelFilterBlur = () => {
  void reload()
}

const toggleSelected = (runId: number, event: Event) => {
  const checked = (event.target as HTMLInputElement).checked
  if (checked) {
    if (!selectedIds.value.includes(runId)) selectedIds.value = [...selectedIds.value, runId]
  } else {
    selectedIds.value = selectedIds.value.filter((id) => id !== runId)
  }
}

const toggleSelectAll = (event: Event) => {
  const checked = (event.target as HTMLInputElement).checked
  selectedIds.value = checked ? selectableRuns.value.map((run) => run.id) : []
}

const openDetail = (run: ModelDegradationRun) => {
  detailTarget.value = run
  void loadDetail(run)
}

const runReview = async (runIds: number[], action: 'approve' | 'reject', note = '') => {
  if (reviewing.value || runIds.length === 0) return false
  reviewing.value = true
  try {
    const result = await adminAPI.modelDegradation.reviewModelDegradationScheduledResults({
      run_ids: runIds,
      action,
      note,
    })
    appStore.showSuccess(
      action === 'approve'
        ? `已通过 ${result.updated} 条定时结果，现已可在检测历史墙查看`
        : `已驳回 ${result.updated} 条定时结果`,
    )
    // 审核状态变化后清掉对应详情缓存，避免详情弹窗读取旧状态。
    const nextCache = { ...detailCache.value }
    for (const id of runIds) delete nextCache[id]
    detailCache.value = nextCache
    selectedIds.value = selectedIds.value.filter((id) => !runIds.includes(id))
    await reload()
    if (detailTarget.value && runIds.includes(detailTarget.value.id)) {
      detailTarget.value = null
    }
    return true
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, action === 'approve' ? '审核通过失败' : '驳回失败'))
    return false
  } finally {
    reviewing.value = false
  }
}

const approveOne = async (run: ModelDegradationRun) => {
  if (!isApprovable(run)) return
  await runReview([run.id], 'approve')
}

const approveFromDetail = async () => {
  if (!detailRunData.value || !isApprovable(detailRunData.value)) return
  await runReview([detailRunData.value.id], 'approve')
}

const batchApprove = async () => {
  if (selectedIds.value.length === 0) return
  await runReview([...selectedIds.value], 'approve')
}

const openRejectDialog = (runIds: number[]) => {
  rejectTargets.value = [...runIds]
  rejectNote.value = ''
  rejectDialogOpen.value = true
}

const closeRejectDialog = () => {
  if (reviewing.value) return
  rejectDialogOpen.value = false
  rejectTargets.value = []
  rejectNote.value = ''
}

const confirmReject = async () => {
  const ok = await runReview([...rejectTargets.value], 'reject', rejectNote.value)
  if (ok) {
    rejectDialogOpen.value = false
    rejectTargets.value = []
    rejectNote.value = ''
  }
}

const goHistoryWall = () => {
  void router.push('/model-degradation')
}

onMounted(async () => {
  await Promise.all([loadGroupPlatforms(), reload()])
})
</script>

<style scoped>
.md-result-page {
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
  max-width: 56rem;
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
.md-form-footer,
.md-detail-actions,
.md-result-actions {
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

.md-tabs-card {
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
  padding: 0.75rem 1rem;
  border: 1px solid #e5e7eb;
  border-radius: 1rem;
  background: #ffffff;
}

.dark .md-tabs-card {
  border-color: #374151;
  background: #1f2937;
}

.md-tabs-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.45rem 1rem;
}

.md-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
}

.md-tab {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.35rem 0.65rem;
  border: 1px solid transparent;
  border-radius: 0.55rem;
  background: transparent;
  color: #6b7280;
  font-size: 0.8125rem;
  font-weight: 500;
  cursor: pointer;
}

.md-tab:hover {
  background: #f3f4f6;
}

.dark .md-tab:hover {
  background: #374151;
}

.md-tab.is-active {
  border-color: rgb(var(--color-primary-200));
  background: rgb(var(--color-primary-50));
  color: rgb(var(--color-primary-700));
}

.dark .md-tab.is-active {
  border-color: rgb(var(--color-primary-500) / 0.4);
  background: rgb(var(--color-primary-500) / 0.15);
  color: rgb(var(--color-primary-300));
}

.md-tab-count {
  padding: 0 0.35rem;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.06);
  font-size: 0.6875rem;
  font-variant-numeric: tabular-nums;
}

.dark .md-tab-count {
  background: rgba(255, 255, 255, 0.1);
}

.md-view-switch {
  display: inline-flex;
  padding: 0.15rem;
  border: 1px solid #e5e7eb;
  border-radius: 0.55rem;
  background: #f9fafb;
}

.dark .md-view-switch {
  border-color: #374151;
  background: #111827;
}

.md-view-btn {
  padding: 0.28rem 0.6rem;
  border: none;
  border-radius: 0.4rem;
  background: transparent;
  color: #6b7280;
  font-size: 0.75rem;
  font-weight: 500;
  cursor: pointer;
}

.md-view-btn.is-active {
  background: #ffffff;
  color: rgb(var(--color-primary-700));
  font-weight: 600;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.08);
}

.dark .md-view-btn.is-active {
  background: #374151;
  color: rgb(var(--color-primary-300));
}

.md-group-tags {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem;
}

.md-group-tag {
  padding: 0.25rem 0.65rem;
  border: 1px solid #e5e7eb;
  border-radius: 999px;
  background: #ffffff;
  color: #4b5563;
  font-size: 0.75rem;
  line-height: 1.5;
  cursor: pointer;
  transition: background 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}

.md-group-tag:hover {
  border-color: rgb(var(--color-primary-200));
  color: rgb(var(--color-primary-700));
}

.md-group-tag.is-active {
  border-color: rgb(var(--color-primary-300));
  background: rgb(var(--color-primary-50));
  color: rgb(var(--color-primary-700));
  font-weight: 600;
}

.dark .md-group-tag {
  border-color: #374151;
  background: #1f2937;
  color: #d1d5db;
}

.dark .md-group-tag:hover,
.dark .md-group-tag.is-active {
  border-color: rgb(var(--color-primary-500) / 0.45);
  background: rgb(var(--color-primary-500) / 0.15);
  color: rgb(var(--color-primary-300));
}

.md-filter-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.6rem;
}

.md-filter-item {
  width: 11rem;
  max-width: 100%;
}

.md-batch-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.55rem;
  margin-left: auto;
  font-size: 0.75rem;
  color: #374151;
}

.dark .md-batch-bar {
  color: #d1d5db;
}

.md-check-label {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  cursor: pointer;
}

.md-muted {
  font-size: 0.75rem;
  color: #6b7280;
}

.dark .md-muted {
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
  max-width: 30rem;
  font-size: 0.8125rem;
}

.md-result-groups {
  display: flex;
  flex-direction: column;
  gap: 1.4rem;
}

.md-result-group {
  display: flex;
  flex-direction: column;
  gap: 0.7rem;
}

.md-result-group-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.45rem 0.6rem;
}

.md-round-trigger {
  padding: 0.05rem 0.4rem;
  border-radius: 0.35rem;
  background: #f3f4f6;
  color: #4b5563;
  font-size: 0.6875rem;
}

.dark .md-round-trigger {
  background: #374151;
  color: #d1d5db;
}

.md-round-error {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem 0.6rem;
  padding: 0.55rem 0.7rem;
  border: 1px solid #fde68a;
  border-radius: 0.6rem;
  background: #fffbeb;
  color: #92400e;
  font-size: 0.75rem;
  line-height: 1.5;
}

.dark .md-round-error {
  border-color: rgba(217, 119, 6, 0.35);
  background: rgba(217, 119, 6, 0.12);
  color: #fcd34d;
}

.md-round-repeat {
  padding: 0.05rem 0.4rem;
  border-radius: 999px;
  background: rgba(180, 83, 9, 0.12);
  font-size: 0.6875rem;
  font-weight: 600;
}

.md-round-empty {
  margin: 0;
  padding: 0.75rem 0.9rem;
  border: 1px dashed #e5e7eb;
  border-radius: 0.8rem;
  color: #6b7280;
  font-size: 0.75rem;
}

.dark .md-round-empty {
  border-color: #374151;
  color: #9ca3af;
}

.md-result-group-head h2 {
  margin: 0;
  font-size: 0.95rem;
  font-weight: 700;
  color: #111827;
}

.dark .md-result-group-head h2 {
  color: #f9fafb;
}

.md-result-group-count {
  padding: 0.05rem 0.45rem;
  border-radius: 999px;
  background: #f3f4f6;
  font-size: 0.6875rem;
  font-variant-numeric: tabular-nums;
  color: #6b7280;
}

.dark .md-result-group-count {
  background: #374151;
  color: #d1d5db;
}

.md-result-group-rule {
  flex: 1;
  height: 1px;
  background: #e5e7eb;
}

.dark .md-result-group-rule {
  background: #374151;
}

.md-result-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 1rem;
}

.md-result-card {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  padding: 1rem 1.1rem;
  border: 1px solid #e5e7eb;
  border-radius: 1rem;
  background: #ffffff;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
}

.dark .md-result-card {
  border-color: #374151;
  background: #1f2937;
}

.md-result-head {
  display: flex;
  align-items: flex-start;
  gap: 0.55rem;
}

.md-card-check {
  margin-top: 0.2rem;
  display: inline-flex;
  align-items: center;
}

.md-result-title {
  min-width: 0;
  flex: 1;
}

.md-result-title h2 {
  margin: 0;
  font-size: 0.86rem;
  font-weight: 600;
  color: #111827;
  overflow-wrap: anywhere;
}

.dark .md-result-title h2 {
  color: #f9fafb;
}

.md-model-name {
  display: block;
  margin-top: 0.15rem;
  font-size: 0.75rem;
  color: rgb(var(--color-primary-700));
  overflow-wrap: anywhere;
}

.dark .md-model-name {
  color: rgb(var(--color-primary-300));
}

.md-result-badges {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 0.3rem;
}

.md-badge {
  display: inline-flex;
  align-items: center;
  padding: 0.15rem 0.45rem;
  border-radius: 999px;
  font-size: 0.6875rem;
  font-weight: 600;
  white-space: nowrap;
  background: #f3f4f6;
  color: #4b5563;
}

.dark .md-badge {
  background: #374151;
  color: #d1d5db;
}

.md-review-pending {
  background: #fef3c7;
  color: #92400e;
}

.dark .md-review-pending {
  background: rgba(217, 119, 6, 0.2);
  color: #fcd34d;
}

.md-review-approved,
.md-run-completed {
  background: #dcfce7;
  color: #166534;
}

.dark .md-review-approved,
.dark .md-run-completed {
  background: rgba(22, 163, 74, 0.2);
  color: #86efac;
}

.md-review-rejected,
.md-run-failed {
  background: #fee2e2;
  color: #b91c1c;
}

.dark .md-review-rejected,
.dark .md-run-failed {
  background: rgba(220, 38, 38, 0.2);
  color: #fca5a5;
}

.md-run-running {
  background: #dbeafe;
  color: #1d4ed8;
}

.dark .md-run-running {
  background: rgba(37, 99, 235, 0.2);
  color: #93c5fd;
}

.md-run-cancelled {
  background: #f3f4f6;
  color: #4b5563;
}

.md-run-partial_failed {
  background: #ffedd5;
  color: #c2410c;
}

.dark .md-run-partial_failed {
  background: rgba(234, 88, 12, 0.2);
  color: #fdba74;
}

.md-preview {
  position: relative;
  display: block;
  width: 100%;
  aspect-ratio: 16 / 10;
  overflow: hidden;
  border: 1px solid #e5e7eb;
  border-radius: 0.75rem;
  background: #f8fafc;
  cursor: pointer;
}

.dark .md-preview {
  border-color: #374151;
  background: #111827;
}

.md-preview-frame {
  width: 100%;
  height: 100%;
  border: 0;
  pointer-events: none;
  background: #ffffff;
}

.md-preview-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.4rem;
  width: 100%;
  height: 100%;
  padding: 0.75rem;
  color: #9ca3af;
  font-size: 0.75rem;
  text-align: center;
}

.md-result-meta-line {
  margin: 0;
  font-size: 0.72rem;
  color: #6b7280;
  font-variant-numeric: tabular-nums;
}

.dark .md-result-meta-line {
  color: #9ca3af;
}

.md-detail-grid dt {
  font-size: 0.6875rem;
  color: #9ca3af;
}

.md-detail-grid dd {
  margin-top: 0.1rem;
  font-size: 0.78rem;
  color: #374151;
  overflow-wrap: anywhere;
}

.dark .md-detail-grid dd {
  color: #e5e7eb;
}

.md-error-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.35rem;
  padding: 0.45rem 0.6rem;
  border-radius: 0.5rem;
  background: #fef2f2;
  color: #b91c1c;
  font-size: 0.75rem;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.dark .md-error-line {
  background: rgba(220, 38, 38, 0.12);
  color: #fca5a5;
}

.md-failure-tag {
  padding: 0.05rem 0.35rem;
  border-radius: 0.35rem;
  background: rgba(185, 28, 28, 0.12);
  font-size: 0.6875rem;
  font-weight: 600;
  white-space: nowrap;
}

.dark .md-failure-tag {
  background: rgba(248, 113, 113, 0.18);
}

.md-warning-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.35rem;
  margin: 0;
  padding: 0.4rem 0.55rem;
  border-radius: 0.5rem;
  background: #fffbeb;
  color: #b45309;
  font-size: 0.75rem;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.dark .md-warning-line {
  background: rgba(217, 119, 6, 0.12);
  color: #fcd34d;
}

.md-note-line,
.md-failed-hint {
  font-size: 0.75rem;
  line-height: 1.5;
  color: #6b7280;
}

.dark .md-note-line,
.dark .md-failed-hint {
  color: #9ca3af;
}

.md-failed-hint {
  color: #b45309;
}

.dark .md-failed-hint {
  color: #fcd34d;
}

.md-result-actions {
  margin-top: auto;
  padding-top: 0.25rem;
}

.md-detail {
  display: flex;
  flex-direction: column;
  gap: 0.9rem;
}

.md-detail-head {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 0.75rem;
  align-items: flex-start;
}

.md-detail-head h3 {
  font-size: 1rem;
  font-weight: 700;
  color: #111827;
}

.dark .md-detail-head h3 {
  color: #f9fafb;
}

.md-detail-stage {
  width: 100%;
  aspect-ratio: 16 / 10;
  min-height: 260px;
  max-height: 62vh;
  overflow: hidden;
  border: 1px solid #e5e7eb;
  border-radius: 0.75rem;
  background: #ffffff;
}

.dark .md-detail-stage {
  border-color: #374151;
  background: #111827;
}

.md-detail-frame {
  width: 100%;
  height: 100%;
  border: 0;
  background: #ffffff;
}

.md-detail-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 0.65rem 1rem;
  padding: 0.75rem;
  border: 1px solid #e5e7eb;
  border-radius: 0.65rem;
  background: #f9fafb;
}

.dark .md-detail-grid {
  border-color: #374151;
  background: #111827;
}

.md-items {
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
}

.md-items h4 {
  font-size: 0.85rem;
  font-weight: 600;
  color: #374151;
}

.dark .md-items h4 {
  color: #e5e7eb;
}

.md-item {
  padding: 0.65rem 0.75rem;
  border: 1px solid #e5e7eb;
  border-radius: 0.6rem;
}

.dark .md-item {
  border-color: #374151;
}

.md-item-head {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.md-item-prompt {
  margin-top: 0.4rem;
  max-height: 6.5rem;
  overflow: auto;
  font-size: 0.75rem;
  line-height: 1.55;
  color: #4b5563;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.dark .md-item-prompt {
  color: #d1d5db;
}

.md-item-detail {
  margin-top: 0.3rem;
  font-size: 0.72rem;
  color: #6b7280;
}

.dark .md-item-detail {
  color: #9ca3af;
}

.md-detail-actions {
  justify-content: flex-end;
  padding-top: 0.25rem;
}

.md-review-done {
  padding: 0.55rem 0.7rem;
  border-radius: 0.55rem;
  background: #f3f4f6;
  font-size: 0.78rem;
  color: #4b5563;
}

.dark .md-review-done {
  background: #111827;
  color: #d1d5db;
}

.md-reject-form {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.md-form-hint {
  font-size: 0.78rem;
  line-height: 1.55;
  color: #6b7280;
}

.dark .md-form-hint {
  color: #9ca3af;
}

@media (max-width: 640px) {
  .md-filter-item {
    width: 100%;
  }
}
</style>
