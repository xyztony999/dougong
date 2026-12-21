<script setup lang="ts">
/**
 * 修改已部署应用配置弹窗（admin only；PageSpec app-mgmt v1.6 4.7 / api v1.8 D-25）。
 * 可改字段：访问端口 / 内存上限 / CPU 上限 / 域名 / HTTPS；不可改项只读呈现并注明
 * 「模板、数据库凭据、安装目录不可改——改动这些等于重新部署」。
 * 弹窗内 NAlert warning：重建会短暂中断应用访问；数据与数据库不受影响。
 * 确认按钮「保存并重建容器」；成功关窗 toast + 重拉 appList（warnings 逐条 toast）；
 * QD_018 → 弹窗内 NAlert error「容器重建失败（配置已写入，可重试）」+ data.reason；
 * QD_010 → toast error「站点同步失败，请到网站管理处理」但列表已刷新（容器已重建）。
 */
import { computed, reactive, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { deployAppUpdate } from '@/api/deploy'
import { ApiError } from '@/api/http'
import type { DeployedAppItem, DeployAppUpdateData } from '@/types/deploy'
import { t } from '@/i18n'
import {
  DEPLOY_CPU_MAX,
  DEPLOY_CPU_MIN,
  DEPLOY_MEMORY_MAX,
  DEPLOY_MEMORY_MIN,
  deployErrorText,
  deployWarningText
} from '../check'

const props = defineProps<{ app: DeployedAppItem | null }>()
const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{
  saved: [data: DeployAppUpdateData | null]
  'view-task': [taskId: number]
}>()
const message = useMessage()

interface FormState {
  hostPort: number | null
  domain: string
  https: boolean
  memoryLimitMb: number | null
  cpuLimit: number | null
}

const form = reactive<FormState>({
  hostPort: null,
  domain: '',
  https: false,
  memoryLimitMb: null,
  cpuLimit: null
})
const initial = reactive<FormState>({
  hostPort: null,
  domain: '',
  https: false,
  memoryLimitMb: null,
  cpuLimit: null
})
const formError = ref('')
const updateError = ref('')
const submitting = ref(false)

function parsedCpu(raw: string | null): number | null {
  if (raw === null || raw.trim() === '') return null
  const n = Number(raw)
  return Number.isFinite(n) ? n : null
}

function fillFrom(app: DeployedAppItem): void {
  const state: FormState = {
    hostPort: app.hostPort,
    domain: app.domain,
    https: app.https,
    memoryLimitMb: app.memoryLimitMb,
    cpuLimit: parsedCpu(app.cpuLimit)
  }
  Object.assign(form, state)
  Object.assign(initial, state)
  formError.value = ''
  updateError.value = ''
  submitting.value = false
}

watch(
  () => [show.value, props.app] as const,
  ([open, app]) => {
    if (open && app !== null) fillFrom(app)
  },
  { immediate: true }
)

watch(
  () => form.domain,
  (value) => {
    if (value.trim() === '') form.https = false
  }
)

const domainFilled = computed(() => form.domain.trim() !== '')

const hasChanges = computed(
  () =>
    form.hostPort !== initial.hostPort ||
    form.domain.trim() !== initial.domain.trim() ||
    form.https !== initial.https ||
    form.memoryLimitMb !== initial.memoryLimitMb ||
    form.cpuLimit !== initial.cpuLimit
)

function validateForm(): string {
  const port = form.hostPort
  if (port === null || !Number.isInteger(port) || port < 1 || port > 65535) {
    return t('访问端口须为 1~65535 的整数')
  }
  if (form.https && form.domain.trim() === '') return t('填写域名后才能开启 HTTPS')
  if (form.memoryLimitMb === null && initial.memoryLimitMb !== null) {
    // 后端 UpdateAppRequest 指针区分未提供：清空上限会变成「不修改」，因此要求填写新值
    return t('内存上限须在 {min}~{max} MB 之间', { min: DEPLOY_MEMORY_MIN, max: DEPLOY_MEMORY_MAX })
  }
  if (form.memoryLimitMb !== null) {
    if (
      !Number.isInteger(form.memoryLimitMb) ||
      form.memoryLimitMb < DEPLOY_MEMORY_MIN ||
      form.memoryLimitMb > DEPLOY_MEMORY_MAX
    ) {
      return t('内存上限须在 {min}~{max} MB 之间', { min: DEPLOY_MEMORY_MIN, max: DEPLOY_MEMORY_MAX })
    }
  }
  if (form.cpuLimit === null && initial.cpuLimit !== null) {
    return t('CPU 上限须在 {min}~{max} 之间', { min: DEPLOY_CPU_MIN, max: DEPLOY_CPU_MAX })
  }
  if (form.cpuLimit !== null) {
    if (
      !Number.isFinite(form.cpuLimit) ||
      form.cpuLimit < DEPLOY_CPU_MIN ||
      form.cpuLimit > DEPLOY_CPU_MAX
    ) {
      return t('CPU 上限须在 {min}~{max} 之间', { min: DEPLOY_CPU_MIN, max: DEPLOY_CPU_MAX })
    }
  }
  if (!hasChanges.value) return t('请至少修改一项')
  return ''
}

function cancel(): void {
  if (submitting.value) return
  show.value = false
}

async function submit(): Promise<void> {
  const target = props.app
  if (target === null || submitting.value) return
  updateError.value = ''
  const check = validateForm()
  formError.value = check
  if (check !== '') return
  if (form.hostPort === null) return
  submitting.value = true
  try {
    // 只把已填的上限随请求发送（后端指针区分未提供；清空原非空上限已在预校验拦截）
    const payload = {
      project: target.project,
      hostPort: form.hostPort,
      domain: form.domain.trim(),
      https: form.https,
      ...(form.memoryLimitMb !== null ? { memoryLimitMb: form.memoryLimitMb } : {}),
      ...(form.cpuLimit !== null ? { cpuLimit: form.cpuLimit } : {})
    }
    const data = await deployAppUpdate(payload)
    message.success(t('配置已保存，容器已重建'))
    for (const w of data.warnings ?? []) message.warning(deployWarningText(w))
    show.value = false
    emit('saved', data)
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('QD_018')) {
        const reason = (e.data as Record<string, unknown> | null)?.reason
        updateError.value =
          typeof reason === 'string' && reason !== ''
            ? t('容器重建失败（配置已写入，可重试）：{reason}', { reason })
            : t('容器重建失败（配置已写入，可重试）')
        return
      }
      if (e.is('QD_010')) {
        message.error(t('站点同步失败，请到网站管理处理'))
        show.value = false
        emit('saved', null)
        return
      }
      if (e.is('QD_016')) {
        const taskId = (e.data as Record<string, unknown> | null)?.taskId
        message.error(t('该应用已有任务进行中'))
        show.value = false
        if (typeof taskId === 'number') emit('view-task', taskId)
        return
      }
    }
    formError.value = deployErrorText(e)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('修改配置')"
    style="width: 620px"
    :mask-closable="false"
    :closable="!submitting"
    :close-on-esc="!submitting"
  >
    <div v-if="app" class="cfg-body">
      <n-alert type="warning" :bordered="false" :closable="false">
        {{ t('重建会短暂中断应用访问；数据与数据库不受影响。') }}
      </n-alert>

      <div class="readonly-box">
        <div class="ro-row">
          <span class="ro-label">{{ t('模板') }}</span>
          <span class="ro-value">{{ app.templateName !== '' ? app.templateName : app.templateId }}</span>
        </div>
        <div v-if="app.dbName !== ''" class="ro-row">
          <span class="ro-label">{{ t('数据库凭据') }}</span>
          <span class="ro-value mono">{{ t('库名 {db} · 用户 {user}', { db: app.dbName, user: app.dbUser }) }}</span>
        </div>
        <div class="ro-row">
          <span class="ro-label">{{ t('安装目录') }}</span>
          <span class="ro-value mono">{{ app.directory }}</span>
        </div>
        <p class="hint">{{ t('模板、数据库凭据、安装目录不可改——改动这些等于重新部署') }}</p>
      </div>

      <div class="field-row">
        <div class="field">
          <label class="field-label">{{ t('访问端口') }}</label>
          <n-input-number
            v-model:value="form.hostPort"
            :min="1"
            :max="65535"
            :show-button="false"
            :disabled="submitting"
            style="width: 100%"
          />
        </div>
        <div class="field">
          <label class="field-label">{{ t('域名') }}</label>
          <n-input v-model:value="form.domain" placeholder="blog.example.com" :disabled="submitting" />
        </div>
      </div>

      <div class="field switch-row">
        <div>
          <div class="field-label">{{ t('HTTPS') }}</div>
          <p class="hint">{{ t('自动复用覆盖该域名的已有有效证书；没有可用证书会保持 HTTP 并提示到 SSL 证书页申请。') }}</p>
        </div>
        <n-switch v-model:value="form.https" :disabled="!domainFilled || submitting" />
      </div>

      <div class="field-row">
        <div class="field">
          <label class="field-label">{{ t('内存上限（MB）') }}</label>
          <n-input-number
            v-model:value="form.memoryLimitMb"
            :min="DEPLOY_MEMORY_MIN"
            :max="DEPLOY_MEMORY_MAX"
            :show-button="false"
            :placeholder="t('不限')"
            :disabled="submitting"
            style="width: 100%"
          />
        </div>
        <div class="field">
          <label class="field-label">{{ t('CPU 上限') }}</label>
          <n-input-number
            v-model:value="form.cpuLimit"
            :min="DEPLOY_CPU_MIN"
            :max="DEPLOY_CPU_MAX"
            :step="0.1"
            :show-button="false"
            :placeholder="t('不限')"
            :disabled="submitting"
            style="width: 100%"
          />
        </div>
      </div>

      <n-alert v-if="updateError !== ''" type="error" :bordered="false">
        {{ updateError }}
      </n-alert>
      <p v-if="formError !== ''" class="field-err">{{ formError }}</p>
    </div>

    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="submitting" @click="cancel">{{ t('取消') }}</n-button>
        <n-button
          type="primary"
          :loading="submitting"
          :disabled="submitting || app === null"
          @click="submit"
        >
          {{ t('保存并重建容器') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.cfg-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.readonly-box {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px 12px;
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  background: var(--dg-surface-2);
}
.ro-row {
  display: flex;
  align-items: baseline;
  gap: 10px;
}
.ro-label {
  flex: 0 0 96px;
  font-size: 12px;
  color: var(--dg-text-3);
}
.ro-value {
  flex: 1;
  min-width: 0;
  font-size: 13px;
  color: var(--dg-text-1);
  word-break: break-all;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 12px;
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
}
.field-err {
  margin: 0;
  font-size: 12px;
  color: var(--dg-stop);
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
