<script setup lang="ts">
/**
 * 新建 / 编辑 PHP-FPM pool 弹窗（admin only；PageSpec site-mgmt v1.7 4.5.2；api v3.5 D-28）。
 * 表单字段见 PhpPoolFormFields；确认按钮在弹窗内（「保存并重启服务」）。
 * 成功 → toast「pool 已保存」+ serviceRestarted=false 追加「配置已保存；PHP-FPM 服务当前未运行…」；
 * SITE_023 → 弹窗内 NAlert error「pool 配置未能保存，已恢复为保存前的内容」+ 检测输出（可折叠）；
 * SITE_024 → toast error + emit reload-failed 由父级常驻提示条 +「到环境管理重启 PHP-FPM」链接；
 * SITE_021 / SITE_025 / SITE_009 / AUTH_012 字段级如实呈现。
 */
import { computed, reactive, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { phpPoolCreate, phpPoolUpdate } from '@/api/site'
import { useAuthStore } from '@/stores/auth'
import type { PhpPoolItem, PhpPoolWriteResult, PhpVersionOption } from '@/types/site'
import { sortPhpVersions } from '@/types/site'
import { t } from '@/i18n'
import {
  classifyPhpPoolError,
  emptyPhpPoolErrors,
  emptyPhpPoolForm,
  hasPhpPoolFormErrors,
  phpPoolFormChanged,
  phpPoolFormFromPool,
  phpPoolPayloadFromForm,
  poolServiceNotRunningText,
  validatePhpPoolForm,
  type PhpPoolFormErrors,
  type PhpPoolFormState
} from '../phpPoolMeta'
import PhpPoolFormFields from './PhpPoolFormFields.vue'

const props = defineProps<{
  /** 编辑目标（null=新建） */
  pool: PhpPoolItem | null
  phpVersions: PhpVersionOption[]
  defaultPhpVersion?: string | null
}>()
const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{
  saved: [result: PhpPoolWriteResult]
  'reload-failed': [message: string]
  refresh: []
}>()

const auth = useAuthStore()
const message = useMessage()

const form = reactive<PhpPoolFormState>(emptyPhpPoolForm())
let initialSnapshot: PhpPoolFormState = emptyPhpPoolForm()
const errors = ref<PhpPoolFormErrors>(emptyPhpPoolErrors())
const alertText = ref('')
const alertConfigErrors = ref<string[]>([])
const alertConfigDiff = ref('')
const submitting = ref(false)

const isCreate = computed(() => props.pool === null)
const title = computed(() => (isCreate.value ? t('新建 pool') : t('编辑 pool')))
const versionOptions = computed(() =>
  sortPhpVersions(props.phpVersions).map((v) => ({
    label: v.default ? t('{version}（默认）', { version: v.version }) : v.version,
    value: v.version
  }))
)

function resetErrors(): void {
  errors.value = emptyPhpPoolErrors()
  alertText.value = ''
  alertConfigErrors.value = []
  alertConfigDiff.value = ''
}

watch(
  () => [show.value, props.pool] as const,
  ([open, pool]) => {
    if (!open) return
    resetErrors()
    submitting.value = false
    if (pool !== null) {
      const next = phpPoolFormFromPool(pool)
      Object.assign(form, next)
      initialSnapshot = { ...next }
    } else {
      const defaultVersion =
        props.defaultPhpVersion ??
        sortPhpVersions(props.phpVersions)[0]?.version ??
        ''
      const next = emptyPhpPoolForm(defaultVersion)
      Object.assign(form, next)
      initialSnapshot = { ...next }
    }
  },
  { immediate: true }
)

function cancel(): void {
  if (submitting.value) return
  show.value = false
}

function applyFieldErrors(fieldErrors: Record<string, string>): void {
  const next = emptyPhpPoolErrors()
  const keys = Object.keys(next) as Array<keyof PhpPoolFormErrors>
  for (const [field, msg] of Object.entries(fieldErrors)) {
    if ((keys as string[]).includes(field)) {
      next[field as keyof PhpPoolFormErrors] = msg
    } else if (field === 'phpVersion') {
      alertText.value = msg
    } else {
      alertText.value = alertText.value === '' ? msg : `${alertText.value}；${msg}`
    }
  }
  errors.value = next
}

async function submit(): Promise<void> {
  if (!auth.isAdmin || submitting.value) return
  if (form.phpVersion.trim() === '') {
    alertText.value = t('请选择已安装的 PHP 版本')
    return
  }
  const checked = validatePhpPoolForm(form, { isCreate: isCreate.value })
  if (!isCreate.value && !phpPoolFormChanged(initialSnapshot, form)) {
    checked.values = t('请至少修改一项')
  }
  errors.value = checked
  if (hasPhpPoolFormErrors(checked)) return
  submitting.value = true
  resetErrorsExceptFields()
  const payload = phpPoolPayloadFromForm(form)
  try {
    const result = isCreate.value
      ? await phpPoolCreate(payload)
      : await phpPoolUpdate(payload)
    message.success(t('pool 已保存'))
    if (result.serviceRestarted === false) message.warning(poolServiceNotRunningText())
    show.value = false
    emit('saved', result)
  } catch (e) {
    const info = classifyPhpPoolError(e)
    if (info.kind === 'field') {
      applyFieldErrors(info.fieldErrors)
      return
    }
    if (info.kind === 'config_invalid') {
      alertText.value = info.message
      alertConfigErrors.value = info.configError?.errors ?? []
      alertConfigDiff.value = info.configError?.diff ?? ''
      if (info.configError?.reasonText) {
        alertText.value = `${info.message}：${info.configError.reasonText}`
      }
      emit('refresh')
      return
    }
    if (info.kind === 'reload_failed') {
      message.error(info.message)
      show.value = false
      emit('reload-failed', info.message)
      return
    }
    if (info.kind === 'not_managed' || info.kind === 'in_use') {
      message.error(info.message)
      emit('refresh')
      return
    }
    message.error(info.message)
    alertText.value = info.message
  } finally {
    submitting.value = false
  }
}

function resetErrorsExceptFields(): void {
  alertText.value = ''
  alertConfigErrors.value = []
  alertConfigDiff.value = ''
  errors.value = emptyPhpPoolErrors()
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="title"
    style="width: 680px"
    :mask-closable="false"
    :closable="!submitting"
    :close-on-esc="!submitting"
  >
    <php-pool-form-fields
      :form="form"
      :errors="errors"
      :is-create="isCreate"
      :version-options="versionOptions"
      :version-locked="!isCreate"
      :disabled="submitting"
    />

    <n-alert v-if="alertText !== ''" type="error" :title="alertText" class="write-alert">
      <template v-if="alertConfigErrors.length > 0 || alertConfigDiff !== ''">
        <n-collapse>
          <n-collapse-item :title="t('检测输出')" name="detail">
            <pre v-if="alertConfigErrors.length > 0" class="detect-out">{{ alertConfigErrors.join('\n') }}</pre>
            <pre v-if="alertConfigDiff !== ''" class="detect-out">{{ alertConfigDiff }}</pre>
          </n-collapse-item>
        </n-collapse>
      </template>
    </n-alert>

    <template #footer>
      <n-space justify="end">
        <n-button :disabled="submitting" @click="cancel">{{ t('取消') }}</n-button>
        <n-button
          type="primary"
          :loading="submitting"
          :disabled="submitting"
          @click="submit"
        >
          {{ t('保存并重启服务') }}
        </n-button>
      </n-space>
    </template>
  </n-modal>
</template>

<style scoped>
.write-alert {
  margin-top: 12px;
}
.detect-out {
  margin: 0;
  padding: 8px 10px;
  border-radius: 6px;
  background: var(--dg-surface-2);
  font-family: var(--dg-font-mono);
  font-size: 12px;
  line-height: 1.5;
  max-height: 220px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
