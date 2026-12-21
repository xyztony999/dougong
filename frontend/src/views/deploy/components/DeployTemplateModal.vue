<script setup lang="ts">
/**
 * 自定义模板表单弹窗（新建 / 编辑共用；admin only；PageSpec app-mgmt v1.6 4.6 / api v1.8 D-23）。
 * 分组 ① 基本信息（名称 / 标识 slug / 说明 / 分类）② 部署参数（容器端口 / 默认宿主端口 /
 * 是否需要数据库 + 数据库引擎 / 镜像可选）③ compose 文本（≤64 KiB，实时字节计数，
 * 白名单 9 个占位符提示）。
 * 保存校验链失败呈现（QD_013 data.reason 三步定位）：
 *   syntax → 「compose 语法校验未通过」+ detail；docker_unavailable → 「本机不能执行 docker compose…」；
 *   placeholder → 白名单占位符提示 + hits；guard → 「模板包含面板不允许的高危配置」+ hits；
 * QD_014 → slug 字段下方「该模板标识已被占用，请换一个」；AUTH_012 字段级 → 对应字段下方。
 * 编辑时 slug 只读；保存成功 emit saved 由父级重拉模板列表并关闭弹窗。
 */
import { computed, reactive, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { deployTemplateCreate, deployTemplateUpdate } from '@/api/deploy'
import { ApiError } from '@/api/http'
import { isFieldErrorList } from '@/types/auth'
import type { DeployTemplateCategory, DeployTemplateItem, DeployTemplateSaveRequest } from '@/types/deploy'
import { t } from '@/i18n'
import {
  COMPOSE_CONTENT_MAX_BYTES,
  COMPOSE_PLACEHOLDERS,
  DEPLOY_CATEGORY_VALUES,
  DEPLOY_TEMPLATE_DEFAULT_CATEGORY,
  composeByteLength,
  deployCategoryItem,
  deployErrorText,
  deployTemplateErrorView,
  hasDeployTemplateFormErrors,
  validateDeployTemplateForm,
  type DeployTemplateErrorView,
  type DeployTemplateFormErrors
} from '../check'

const props = defineProps<{ template: DeployTemplateItem | null }>()
const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{ saved: [template: DeployTemplateItem] }>()
const message = useMessage()

interface FormState {
  slug: string
  name: string
  description: string
  category: DeployTemplateCategory
  containerPort: number | null
  defaultHostPort: number | null
  requiresDatabase: boolean
  databaseEngine: 'mysql'
  image: string
  composeContent: string
}

function emptyForm(): FormState {
  return {
    slug: '',
    name: '',
    description: '',
    category: DEPLOY_TEMPLATE_DEFAULT_CATEGORY,
    containerPort: 80,
    defaultHostPort: 8080,
    requiresDatabase: false,
    databaseEngine: 'mysql',
    image: '',
    composeContent: ''
  }
}

const form = reactive<FormState>(emptyForm())
const errors = ref<DeployTemplateFormErrors>({
  slug: null,
  name: null,
  containerPort: null,
  defaultHostPort: null,
  composeContent: null
})
const fieldErrors = ref<Record<string, string>>({})
const contentAlert = ref<DeployTemplateErrorView | null>(null)
const submitting = ref(false)

const isEdit = computed(
  () => props.template !== null && props.template.source === 'custom'
)
const title = computed(() => (isEdit.value ? t('编辑自定义模板') : t('新建自定义模板')))
const composeBytes = computed(() => composeByteLength(form.composeContent))
const categoryOptions = computed(() =>
  (DEPLOY_CATEGORY_VALUES as readonly string[]).map((c) => ({
    label: deployCategoryItem(c).label,
    value: c
  }))
)
const databaseEngineOptions = [{ label: 'MySQL / MariaDB', value: 'mysql' }]

function slugOfCategory(raw: string): DeployTemplateCategory {
  return (DEPLOY_CATEGORY_VALUES as readonly string[]).includes(raw)
    ? (raw as DeployTemplateCategory)
    : DEPLOY_TEMPLATE_DEFAULT_CATEGORY
}

function resetState(): void {
  errors.value = { slug: null, name: null, containerPort: null, defaultHostPort: null, composeContent: null }
  fieldErrors.value = {}
  contentAlert.value = null
  submitting.value = false
}

watch(
  () => [show.value, props.template] as const,
  ([open, tpl]) => {
    if (!open) return
    resetState()
    if (tpl !== null) {
      Object.assign(form, {
        slug: tpl.id,
        name: tpl.name,
        description: tpl.description,
        category: slugOfCategory(tpl.category),
        containerPort: tpl.containerPort,
        defaultHostPort: tpl.defaultHostPort,
        requiresDatabase: tpl.requiresDatabase,
        databaseEngine: 'mysql',
        image: tpl.image,
        composeContent: tpl.composeContent ?? ''
      })
    } else {
      Object.assign(form, emptyForm())
    }
  },
  { immediate: true }
)

watch(
  () => form.requiresDatabase,
  (on) => {
    if (!on) form.databaseEngine = 'mysql'
  }
)

function fieldError(field: string): string {
  return fieldErrors.value[field] ?? ''
}

function cancel(): void {
  if (submitting.value) return
  show.value = false
}

function applyFieldErrors(e: ApiError): void {
  if (!isFieldErrorList(e.data)) return
  const next: Record<string, string> = {}
  for (const f of e.data) next[f.field] = f.message
  fieldErrors.value = next
  if (next.slug !== undefined) errors.value.slug = next.slug
  if (next.name !== undefined) errors.value.name = next.name
  if (next.containerPort !== undefined) errors.value.containerPort = next.containerPort
  if (next.defaultHostPort !== undefined) errors.value.defaultHostPort = next.defaultHostPort
  if (next.composeContent !== undefined) errors.value.composeContent = next.composeContent
}

async function submit(): Promise<void> {
  if (submitting.value) return
  const checked = validateDeployTemplateForm({
    slug: form.slug,
    name: form.name,
    containerPort: form.containerPort,
    defaultHostPort: form.defaultHostPort,
    composeContent: form.composeContent
  })
  errors.value = checked
  if (hasDeployTemplateFormErrors(checked)) return
  if (form.containerPort === null || form.defaultHostPort === null) return
  const payload: DeployTemplateSaveRequest = {
    slug: form.slug.trim(),
    name: form.name.trim(),
    description: form.description.trim(),
    category: slugOfCategory(form.category),
    containerPort: form.containerPort,
    defaultHostPort: form.defaultHostPort,
    requiresDatabase: form.requiresDatabase,
    databaseEngine: form.requiresDatabase ? 'mysql' : '',
    image: form.image.trim(),
    composeContent: form.composeContent
  }
  submitting.value = true
  fieldErrors.value = {}
  contentAlert.value = null
  try {
    const data = isEdit.value
      ? await deployTemplateUpdate(payload)
      : await deployTemplateCreate(payload)
    message.success(isEdit.value ? t('模板已保存') : t('模板已创建'))
    show.value = false
    emit('saved', data.template)
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('QD_014')) {
        errors.value.slug = t('该模板标识已被占用，请换一个')
        return
      }
      if (e.is('QD_013')) {
        contentAlert.value = deployTemplateErrorView(e.data)
        return
      }
      if (e.is('AUTH_012')) {
        applyFieldErrors(e)
        return
      }
      if (e.is('QD_001')) {
        message.error(t('模板不存在，请刷新列表'))
        return
      }
    }
    message.error(deployErrorText(e))
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="title"
    style="width: 760px"
    :mask-closable="false"
    :closable="!submitting"
    :close-on-esc="!submitting"
  >
    <div class="form-body">
      <section class="group">
        <div class="group-title">{{ t('基本信息') }}</div>
        <div class="field-row">
          <div class="field">
            <label class="field-label">{{ t('名称') }}</label>
            <n-input v-model:value="form.name" :disabled="submitting" :placeholder="t('模板名称')" />
            <p v-if="errors.name || fieldError('name')" class="field-err">
              {{ errors.name ?? fieldError('name') }}
            </p>
          </div>
          <div class="field">
            <label class="field-label">{{ t('标识（slug）') }}</label>
            <n-input
              v-model:value="form.slug"
              :disabled="isEdit || submitting"
              placeholder="my-template"
            />
            <p class="hint">{{ t('小写字母、数字和连字符，以字母或数字开头，最长 32 个字符；编辑时不可改') }}</p>
            <p v-if="errors.slug || fieldError('slug')" class="field-err">
              {{ errors.slug ?? fieldError('slug') }}
            </p>
          </div>
        </div>
        <div class="field">
          <label class="field-label">{{ t('说明') }}</label>
          <n-input
            v-model:value="form.description"
            type="textarea"
            :rows="2"
            :disabled="submitting"
            :placeholder="t('模板用途与首次访问说明（可选）')"
          />
          <p v-if="fieldError('description')" class="field-err">{{ fieldError('description') }}</p>
        </div>
        <div class="field">
          <label class="field-label">{{ t('分类') }}</label>
          <n-select v-model:value="form.category" :options="categoryOptions" :disabled="submitting" />
          <p v-if="fieldError('category')" class="field-err">{{ fieldError('category') }}</p>
        </div>
      </section>

      <section class="group">
        <div class="group-title">{{ t('部署参数') }}</div>
        <div class="field-row">
          <div class="field">
            <label class="field-label">{{ t('容器端口') }}</label>
            <n-input-number
              v-model:value="form.containerPort"
              :min="1"
              :max="65535"
              :show-button="false"
              :disabled="submitting"
              style="width: 100%"
            />
            <p v-if="errors.containerPort || fieldError('containerPort')" class="field-err">
              {{ errors.containerPort ?? fieldError('containerPort') }}
            </p>
          </div>
          <div class="field">
            <label class="field-label">{{ t('默认宿主端口') }}</label>
            <n-input-number
              v-model:value="form.defaultHostPort"
              :min="1"
              :max="65535"
              :show-button="false"
              :disabled="submitting"
              style="width: 100%"
            />
            <p v-if="errors.defaultHostPort || fieldError('defaultHostPort')" class="field-err">
              {{ errors.defaultHostPort ?? fieldError('defaultHostPort') }}
            </p>
          </div>
        </div>
        <div class="field-row">
          <div class="field switch-row">
            <div>
              <div class="field-label">{{ t('需要数据库') }}</div>
              <p class="hint">{{ t('开启后部署时会自动创建 MySQL/MariaDB 数据库并替换数据库占位符') }}</p>
            </div>
            <n-switch v-model:value="form.requiresDatabase" :disabled="submitting" />
          </div>
          <div v-if="form.requiresDatabase" class="field">
            <label class="field-label">{{ t('数据库引擎') }}</label>
            <n-select
              v-model:value="form.databaseEngine"
              :options="databaseEngineOptions"
              :disabled="submitting"
            />
            <p v-if="fieldError('databaseEngine')" class="field-err">{{ fieldError('databaseEngine') }}</p>
          </div>
        </div>
        <div class="field">
          <label class="field-label">{{ t('镜像（可选）') }}</label>
          <n-input
            v-model:value="form.image"
            :disabled="submitting"
            placeholder="nginx:1.27"
          />
          <p class="hint">{{ t('填写后用于「有新版本」比对；留空表示未知') }}</p>
          <p v-if="fieldError('image')" class="field-err">{{ fieldError('image') }}</p>
        </div>
      </section>

      <section class="group">
        <div class="group-title">
          <span>{{ t('compose 文本') }}</span>
          <span class="byte-count" :class="{ over: composeBytes > COMPOSE_CONTENT_MAX_BYTES }">
            {{ t('{n} / 65536 字节', { n: composeBytes }) }}
          </span>
        </div>
        <n-input
          v-model:value="form.composeContent"
          type="textarea"
          :rows="14"
          class="mono-input"
          :disabled="submitting"
          :placeholder="t('粘贴 docker compose 配置（YAML）')"
        />
        <p class="hint">
          {{ t('白名单占位符：') }}{{ COMPOSE_PLACEHOLDERS.join(t('、')) }}
        </p>
        <p v-if="errors.composeContent || fieldError('composeContent')" class="field-err">
          {{ errors.composeContent ?? fieldError('composeContent') }}
        </p>
        <n-alert v-if="contentAlert" type="error" :title="contentAlert.title" class="content-alert">
          <div v-if="contentAlert.detail" class="content-detail">{{ contentAlert.detail }}</div>
          <div v-if="contentAlert.hits" class="content-detail">{{ contentAlert.hits }}</div>
        </n-alert>
      </section>
    </div>

    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="submitting" @click="cancel">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="submitting" @click="submit">{{ t('保存') }}</n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.form-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
  max-height: 70vh;
  overflow: auto;
}
.group {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
}
.group-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--dg-text-1);
}
.field-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}
.field-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--dg-text-1);
}
.switch-row {
  flex-direction: row;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}
.hint {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--dg-text-3);
  word-break: break-all;
}
.field-err {
  margin: 0;
  font-size: 12px;
  color: var(--dg-stop);
}
.byte-count {
  font-size: 12px;
  font-weight: 400;
  color: var(--dg-text-3);
}
.byte-count.over {
  color: var(--dg-stop);
}
.mono-input :deep(textarea) {
  font-family: var(--dg-font-mono);
  font-size: 12.5px;
  line-height: 1.55;
}
.content-alert {
  margin-top: 2px;
}
.content-detail {
  font-size: 12.5px;
  line-height: 1.55;
  white-space: pre-wrap;
  word-break: break-all;
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
