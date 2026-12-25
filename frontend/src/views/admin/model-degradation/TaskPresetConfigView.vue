<template>
  <AppLayout>
    <AdminSectionTabs
      :tabs="modelDegradationTabs"
      active="/admin/model-degradation/task-presets"
      aria-label="模型降智检测视图切换"
    />
    <div class="md-preset-page">
      <header class="md-page-head">
        <div class="md-page-head-copy">
          <h1>默认题库维护</h1>
          <p>
            逻辑题与生成题同时用于用户端手动检测和定时测试；每类至少保留一道题，每轮默认取排序最靠前的题目。
            内置默认题会在首次打开本页时落库，之后可直接在此修改。
          </p>
        </div>
        <div class="md-page-head-actions">
          <button type="button" class="md-btn" :disabled="loading" @click="reload">
            <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
            刷新
          </button>
          <button type="button" class="md-btn md-btn-primary" @click="openCreateDialog('logic')">
            <Icon name="plus" size="sm" />
            新建题目
          </button>
        </div>
      </header>

      <div v-if="loading && presets.length === 0" class="md-empty">正在加载默认题库…</div>

      <template v-else>
        <section v-for="group in groups" :key="group.type" class="md-preset-section">
          <header class="md-section-head">
            <div>
              <h2>
                {{ group.label }}
                <span class="md-section-count">{{ group.items.length }}</span>
              </h2>
              <p>{{ group.description }}</p>
            </div>
          </header>

          <div v-if="group.items.length === 0" class="md-empty md-empty-compact">
            <Icon :name="group.type === 'logic' ? 'lightbulb' : 'image'" size="lg" />
            <strong>暂无{{ group.label }}</strong>
            <p>{{ group.emptyHint }}</p>
            <button type="button" class="md-btn md-btn-primary" @click="openCreateDialog(group.type)">
              <Icon name="plus" size="sm" />新建{{ group.label }}
            </button>
          </div>

          <div v-else class="md-preset-grid">
            <article v-for="preset in group.items" :key="preset.id" class="md-preset-card">
              <header class="md-card-head">
                <div class="md-card-title">
                  <h3>{{ preset.title }}</h3>
                  <code class="md-code">{{ preset.key }}</code>
                </div>
                <span class="md-status md-status-order">排序 {{ preset.sort_order }}</span>
              </header>

              <p class="md-preset-prompt">{{ preset.prompt }}</p>

              <div v-if="preset.task_type === 'logic'" class="md-card-block">
                <span class="md-block-label">期望答案</span>
                <div>
                  <code class="md-code md-answer">{{ preset.expected }}</code>
                </div>
              </div>
              <div v-else class="md-card-block">
                <span class="md-block-label">场景池（{{ preset.scenes.length }}）</span>
                <div v-if="preset.scenes.length" class="md-tags">
                  <span v-for="scene in preset.scenes" :key="scene" class="md-tag">{{ scene }}</span>
                </div>
                <span v-else class="md-muted">未配置场景池，{sceneClause} 将替换为空（不限定场景）</span>
              </div>

              <footer class="md-card-actions">
                <button type="button" class="md-btn" @click="openEditDialog(preset)">
                  <Icon name="edit" size="sm" />编辑
                </button>
                <button type="button" class="md-btn md-btn-danger" @click="pendingDelete = preset">
                  <Icon name="trash" size="sm" />删除
                </button>
              </footer>
            </article>
          </div>
        </section>
      </template>

      <BaseDialog
        :show="dialogOpen"
        :title="editingId ? '编辑题目' : '新建题目'"
        width="wide"
        @close="closeDialog"
      >
        <form class="md-form" @submit.prevent="submitForm">
          <div class="md-form-row">
            <div class="md-form-field md-form-type">
              <label class="md-form-label" for="tp-preset-type">题目类型 <span class="md-required">*</span></label>
              <Select
                id="tp-preset-type"
                v-model="form.taskType"
                :options="typeOptions"
                :disabled="!!editingId"
                :searchable="false"
                :clearable="false"
                aria-label="题目类型"
              />
              <span v-if="editingId" class="md-form-hint">题目创建后不可修改类型。</span>
            </div>
            <div class="md-form-field md-form-grow">
              <label class="md-form-label" for="tp-preset-key">标识 key <span class="md-required">*</span></label>
              <Input
                id="tp-preset-key"
                v-model="form.key"
                placeholder="如 draw-cat"
                aria-label="标识 key"
              />
              <span class="md-form-hint">小写字母、数字与连字符，不能使用保留值 custom。</span>
            </div>
            <div class="md-form-field md-form-sort">
              <label class="md-form-label" for="tp-preset-sort">排序</label>
              <Input
                id="tp-preset-sort"
                v-model="form.sortOrder"
                type="number"
                placeholder="0"
                aria-label="排序"
              />
            </div>
          </div>

          <div class="md-form-field">
            <label class="md-form-label" for="tp-preset-title">标题 <span class="md-required">*</span></label>
            <Input
              id="tp-preset-title"
              v-model="form.title"
              placeholder="展示在用户端题库里的名称"
              aria-label="标题"
            />
          </div>

          <div class="md-form-field">
            <label class="md-form-label" for="tp-preset-prompt">题面 <span class="md-required">*</span></label>
            <TextArea
              id="tp-preset-prompt"
              v-model="form.prompt"
              :rows="6"
              :placeholder="form.taskType === 'logic' ? '输入逻辑题题面' : '输入生成题题面模板'"
            />
            <template v-if="form.taskType === 'logic'">
              <span class="md-form-hint">逻辑题仅判唯一数字答案；模型需给出可解析的数字。</span>
            </template>
            <template v-else>
              <span class="md-form-hint">
                {nonce} 必填，每轮会替换为 8 位随机校验码；{sceneClause} 可选，选了场景时替换为场景描述，未选时为空。
                配置场景池时题面必须包含 {sceneClause}。
              </span>
              <div class="md-token-presets">
                <button type="button" class="md-preset" @click="insertPromptToken('{sceneClause}')">
                  插入 {sceneClause}
                </button>
                <button type="button" class="md-preset" @click="insertPromptToken('{nonce}')">
                  插入 {nonce}
                </button>
              </div>
            </template>
          </div>

          <div v-if="form.taskType === 'logic'" class="md-form-field">
            <label class="md-form-label" for="tp-preset-expected">期望答案 <span class="md-required">*</span></label>
            <Input
              id="tp-preset-expected"
              v-model="form.expected"
              placeholder="如 21"
              aria-label="期望答案"
            />
            <span class="md-form-hint">期望答案需要能解析为数字，判分时会按独立数字与模型答案比对。</span>
          </div>

          <div v-else class="md-form-field">
            <label class="md-form-label" for="tp-preset-scene">场景池</label>
            <div v-if="form.scenes.length" class="md-tags md-tags-input">
              <span v-for="scene in form.scenes" :key="scene" class="md-tag md-tag-removable">
                {{ scene }}
                <button type="button" :aria-label="`移除场景 ${scene}`" @click="removeScene(scene)">
                  <Icon name="x" size="xs" />
                </button>
              </span>
            </div>
            <div class="md-scene-add-row">
              <Input
                v-model="sceneDraft"
                placeholder="输入场景名称，如 热带海岛"
                :input-attrs="{ 'aria-label': '新增场景' }"
                @enter="addScene"
              />
              <button type="button" class="md-btn" :disabled="!sceneDraft.trim()" @click="addScene">
                添加
              </button>
            </div>
            <span class="md-form-hint">
              最多 50 个场景，单个不超过 40 字；留空表示不提供场景池，定时测试也不能指定场景。
            </span>
          </div>

          <div class="md-form-footer">
            <button type="button" class="md-btn" :disabled="saving" @click="closeDialog">取消</button>
            <button type="submit" class="md-btn md-btn-primary" :disabled="saving">
              {{ saving ? '保存中…' : '保存题目' }}
            </button>
          </div>
        </form>
      </BaseDialog>

      <ConfirmDialog
        :show="pendingDelete !== null"
        title="删除题目"
        :message="pendingDelete ? `确定删除「${pendingDelete.title}」吗？删除后用户端与定时测试将不再使用该题。` : ''"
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
import AdminSectionTabs from '@/components/admin/AdminSectionTabs.vue'
import { modelDegradationTabs } from '@/features/model-monitor/sectionTabs'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { adminAPI } from '@/api/admin'
import type {
  ModelDegradationTaskPreset,
  ModelDegradationTaskPresetPayload,
  ModelDegradationTaskPresetType,
} from '@/api/admin/modelDegradation'
import type { SelectOption } from '@/components/common/Select.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Input from '@/components/common/Input.vue'
import Select from '@/components/common/Select.vue'
import TextArea from '@/components/common/TextArea.vue'
import Icon from '@/components/icons/Icon.vue'

const appStore = useAppStore()

const loading = ref(false)
const presets = ref<ModelDegradationTaskPreset[]>([])

const dialogOpen = ref(false)
const editingId = ref<number | null>(null)
const saving = ref(false)
const pendingDelete = ref<ModelDegradationTaskPreset | null>(null)
const sceneDraft = ref('')

const maxScenes = 50
const maxSceneRunes = 40
const presetKeyPattern = /^[a-z0-9][a-z0-9-]{0,63}$/

interface PresetFormState {
  taskType: ModelDegradationTaskPresetType
  key: string
  title: string
  prompt: string
  expected: string
  scenes: string[]
  sortOrder: string
}

const defaultForm = (taskType: ModelDegradationTaskPresetType = 'logic'): PresetFormState => ({
  taskType,
  key: '',
  title: '',
  prompt: '',
  expected: '',
  scenes: [],
  sortOrder: '0',
})

const form = reactive<PresetFormState>(defaultForm())

const typeOptions: SelectOption[] = [
  { value: 'logic', label: '逻辑题（唯一数字答案）' },
  { value: 'render', label: '生成题（绘图题面模板）' },
]

const logicPresets = computed(() => presets.value.filter((preset) => preset.task_type === 'logic'))
const renderPresets = computed(() => presets.value.filter((preset) => preset.task_type === 'render'))

const groups = computed(() => [
  {
    type: 'logic' as const,
    label: '逻辑题',
    description: '唯一数字答案，自动正则判分；每轮最多抽取排序最靠前的一道。',
    emptyHint: '至少保留一道逻辑题，模型降智检测才能正常执行。',
    items: logicPresets.value,
  },
  {
    type: 'render' as const,
    label: '生成题',
    description: '绘图题面模板，每轮随机生成校验码，防止模型复用历史结果。',
    emptyHint: '至少保留一道生成题，定时测试与手动检测才能正常执行。',
    items: renderPresets.value,
  },
])

const reload = async () => {
  loading.value = true
  try {
    presets.value = await adminAPI.modelDegradation.listModelDegradationTaskPresets()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '加载默认题库失败'))
  } finally {
    loading.value = false
  }
}

const resetForm = (next: PresetFormState) => {
  Object.assign(form, next)
  sceneDraft.value = ''
}

const openCreateDialog = (taskType: ModelDegradationTaskPresetType = 'logic') => {
  editingId.value = null
  resetForm(defaultForm(taskType))
  dialogOpen.value = true
}

const openEditDialog = (preset: ModelDegradationTaskPreset) => {
  editingId.value = preset.id
  resetForm({
    taskType: preset.task_type,
    key: preset.key,
    title: preset.title,
    prompt: preset.prompt,
    expected: preset.expected,
    scenes: [...preset.scenes],
    sortOrder: String(preset.sort_order ?? 0),
  })
  dialogOpen.value = true
}

const closeDialog = () => {
  if (saving.value) return
  dialogOpen.value = false
}

const insertPromptToken = (token: string) => {
  form.prompt = `${form.prompt}${token}`
}

const addScene = () => {
  const scene = sceneDraft.value.trim()
  if (!scene) return
  if ([...scene].length > maxSceneRunes) {
    appStore.showError(`单个场景不能超过 ${maxSceneRunes} 个字`)
    return
  }
  if (form.scenes.includes(scene)) {
    appStore.showError('场景池里已有相同场景')
    return
  }
  if (form.scenes.length >= maxScenes) {
    appStore.showError(`场景池最多 ${maxScenes} 个场景`)
    return
  }
  form.scenes.push(scene)
  sceneDraft.value = ''
}

const removeScene = (scene: string) => {
  form.scenes = form.scenes.filter((item) => item !== scene)
}

const buildPayload = (): ModelDegradationTaskPresetPayload | null => {
  const key = form.key.trim()
  if (!key) {
    appStore.showError('请填写标识 key')
    return null
  }
  if (key === 'custom') {
    appStore.showError('标识 key 不能使用保留值 custom')
    return null
  }
  if (!presetKeyPattern.test(key)) {
    appStore.showError('标识 key 需为小写字母、数字或连字符组成的字符串')
    return null
  }
  const title = form.title.trim()
  if (!title) {
    appStore.showError('请填写标题')
    return null
  }
  const prompt = form.prompt.trim()
  if (!prompt) {
    appStore.showError('请填写题面')
    return null
  }
  const expected = form.expected.trim()
  if (form.taskType === 'logic') {
    if (!expected) {
      appStore.showError('请填写期望答案')
      return null
    }
    if (!Number.isFinite(Number(expected))) {
      appStore.showError('期望答案需为数字')
      return null
    }
  } else {
    if (!prompt.includes('{nonce}')) {
      appStore.showError('生成题题面必须包含 {nonce} 占位符')
      return null
    }
    if (form.scenes.length > 0 && !prompt.includes('{sceneClause}')) {
      appStore.showError('已配置场景池时题面必须包含 {sceneClause} 占位符')
      return null
    }
  }
  const rawSortOrder = form.sortOrder.trim()
  let sortOrder = 0
  if (rawSortOrder !== '') {
    sortOrder = Number(rawSortOrder)
    if (!Number.isInteger(sortOrder)) {
      appStore.showError('排序需为整数')
      return null
    }
    if (sortOrder < 0) sortOrder = 0
  }
  return {
    task_type: form.taskType,
    key,
    title,
    prompt,
    expected: form.taskType === 'logic' ? expected : '',
    scenes: form.taskType === 'render' ? [...form.scenes] : [],
    sort_order: sortOrder,
  }
}

const submitForm = async () => {
  if (saving.value) return
  const payload = buildPayload()
  if (!payload) return
  saving.value = true
  try {
    if (editingId.value) {
      await adminAPI.modelDegradation.updateModelDegradationTaskPreset(editingId.value, payload)
      appStore.showSuccess('题目已更新')
    } else {
      await adminAPI.modelDegradation.createModelDegradationTaskPreset(payload)
      appStore.showSuccess('题目已创建')
    }
    dialogOpen.value = false
    await reload()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '保存题目失败'))
  } finally {
    saving.value = false
  }
}

const confirmDelete = async () => {
  const target = pendingDelete.value
  if (!target) return
  pendingDelete.value = null
  try {
    await adminAPI.modelDegradation.deleteModelDegradationTaskPreset(target.id)
    appStore.showSuccess(`已删除「${target.title}」`)
    await reload()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, '删除题目失败'))
  }
}

onMounted(reload)
</script>

<style scoped>
.md-preset-page {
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

.md-empty-compact {
  padding: 1.75rem 1rem;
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

.md-preset-section {
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}

.md-section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
}

.md-section-head h2 {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  margin: 0;
  font-size: 1rem;
  font-weight: 700;
  color: #111827;
}

.dark .md-section-head h2 {
  color: #f9fafb;
}

.md-section-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 1.4rem;
  padding: 0.05rem 0.4rem;
  border-radius: 999px;
  background: rgb(var(--color-primary-50));
  color: rgb(var(--color-primary-700));
  font-size: 0.6875rem;
  font-weight: 600;
}

.dark .md-section-count {
  background: rgb(var(--color-primary-500) / 0.16);
  color: rgb(var(--color-primary-300));
}

.md-section-head p {
  margin-top: 0.25rem;
  font-size: 0.75rem;
  line-height: 1.5;
  color: #6b7280;
}

.dark .md-section-head p {
  color: #9ca3af;
}

.md-preset-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(340px, 1fr));
  gap: 1rem;
}

.md-preset-card {
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
  padding: 1rem 1.1rem;
  border: 1px solid #e5e7eb;
  border-radius: 1rem;
  background: #ffffff;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
}

.dark .md-preset-card {
  border-color: #374151;
  background: #1f2937;
}

.md-card-head {
  display: flex;
  justify-content: space-between;
  gap: 0.75rem;
  align-items: flex-start;
}

.md-card-title {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.3rem;
  min-width: 0;
}

.md-card-title h3 {
  margin: 0;
  font-size: 1rem;
  font-weight: 700;
  color: #111827;
  overflow-wrap: anywhere;
}

.dark .md-card-title h3 {
  color: #f9fafb;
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

.md-status {
  display: inline-flex;
  align-items: center;
  flex: 0 0 auto;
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

.md-preset-prompt {
  margin: 0;
  padding: 0.6rem 0.7rem;
  border: 1px solid #f3f4f6;
  border-radius: 0.6rem;
  background: #f9fafb;
  font-size: 0.8125rem;
  line-height: 1.6;
  color: #374151;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  max-height: 7.5rem;
  overflow: hidden;
}

.dark .md-preset-prompt {
  border-color: #374151;
  background: #111827;
  color: #d1d5db;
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

.md-answer {
  font-size: 0.8125rem;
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

.md-muted {
  font-size: 0.6875rem;
  color: #9ca3af;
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
  flex: 1 1 220px;
  min-width: 0;
}

.md-form-type {
  flex: 0 0 14rem;
  min-width: 12rem;
}

.md-form-sort {
  flex: 0 0 6.5rem;
  min-width: 5.5rem;
}

.md-token-presets {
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

.md-scene-add-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 0.5rem;
  align-items: center;
}

.md-form-footer {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
  padding-top: 0.25rem;
}

@media (max-width: 640px) {
  .md-scene-add-row {
    grid-template-columns: 1fr;
  }
}
</style>
