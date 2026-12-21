<script setup lang="ts">
/**
 * 磁盘配额新建/编辑 Dialog（PageSpec 4.8.2，v1.4；admin 专属）。
 * 新建：目录路径可填（绝对路径）+「统计此目录」预览当前占用；编辑：路径只读展示不可改（D-23）。
 * 容量上限以 MiB 展示（1~10485760，默认 1024，×1048576 提交 limitBytes）；预警阈值 1~99 默认 80；
 * 启用开关（默认开，停用后后台不评估）。提交：
 *  - 新建 quotaCreate {path, limitBytes, warnPercent, enabled} → 「配额已创建，后台将尽快完成首次统计」
 *  - 编辑 quotaUpdate {id, limitBytes, warnPercent, enabled}（至少一项变化，无变化保存禁用）→「配额已更新」
 * 错误：AUTH_012 字段下方内联；FILE_019 关闭并刷新；FILE_020 路径字段内联；FILE_002/003/012 路径内联；
 * FILE_013 如实呈现（未保存）。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { ApiError } from '@/api/http'
import { quotaCreate, quotaUpdate } from '@/api/file'
import { t } from '@/i18n'
import { useQuotaStore } from '@/stores/quota'
import {
  MIB,
  QUOTA_LIMIT_DEFAULT_MIB,
  QUOTA_LIMIT_MAX_MIB,
  QUOTA_LIMIT_MIN_MIB,
  QUOTA_WARN_PERCENT_DEFAULT,
  QUOTA_WARN_PERCENT_MAX,
  QUOTA_WARN_PERCENT_MIN,
  firstFieldMessageOf,
  formatCapacity,
  scopeReason,
  validateQuotaForm
} from '@/types/file'
import type { QuotaItem } from '@/types/file'
import { fileActionError } from '../errors'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  /** 编辑目标（null=新建） */
  editing: QuotaItem | null
}>()

const emit = defineEmits<{
  /** 保存成功（页面重拉 quotaList） */
  saved: []
}>()

const message = useMessage()
const store = useQuotaStore()

const path = ref('')
const limitMiB = ref<number | null>(QUOTA_LIMIT_DEFAULT_MIB)
const warnPercent = ref<number | null>(QUOTA_WARN_PERCENT_DEFAULT)
const enabled = ref(true)
const fieldErrors = ref<{
  path: string | null
  limitMiB: string | null
  warnPercent: string | null
}>({ path: null, limitMiB: null, warnPercent: null })
const generalError = ref('')
const previewError = ref('')
const previewLoading = ref(false)
const saving = ref(false)

const isEdit = computed(() => props.editing !== null)
const title = computed(() => (isEdit.value ? t('编辑配额') : t('新建配额')))

const limitBytes = computed(() =>
  limitMiB.value === null ? 0 : limitMiB.value * MIB
)

const limitHint = computed(() =>
  limitMiB.value === null || limitMiB.value <= 0
    ? ''
    : t('= {size}', { size: formatCapacity(limitBytes.value) })
)

/** 编辑态至少一项变化才可保存（无变化禁用） */
const unchanged = computed(() => {
  const e = props.editing
  if (e === null) return false
  return (
    limitBytes.value === e.limitBytes &&
    warnPercent.value === e.warnPercent &&
    enabled.value === e.enabled
  )
})

const saveDisabled = computed(() => saving.value || (isEdit.value && unchanged.value))

const usagePreviewText = computed(() => {
  const u = store.usagePreview
  if (u === null) return ''
  const base = t('当前占用 {used}，{files} 个文件 / {dirs} 个目录', {
    used: formatCapacity(u.usedBytes),
    files: u.fileCount,
    dirs: u.dirCount
  })
  return u.partial ? `${base}${t('（部分条目无法读取）')}` : base
})

function resetForm(): void {
  const e = props.editing
  if (e !== null) {
    path.value = e.path
    limitMiB.value = Math.max(1, Math.round(e.limitBytes / MIB))
    warnPercent.value = e.warnPercent
    enabled.value = e.enabled
  } else {
    path.value = ''
    limitMiB.value = QUOTA_LIMIT_DEFAULT_MIB
    warnPercent.value = QUOTA_WARN_PERCENT_DEFAULT
    enabled.value = true
  }
  fieldErrors.value = { path: null, limitMiB: null, warnPercent: null }
  generalError.value = ''
  previewError.value = ''
  store.clearUsagePreview()
}

watch(show, (open) => {
  if (open) resetForm()
})

function mapPreviewError(e: ApiError): string {
  if (e.is('FILE_002')) {
    const reason = scopeReason(e.data)
    return reason !== null ? t('该路径不受管理（{reason}）', { reason }) : t('该路径不受管理（越界或命中排除目录）')
  }
  if (e.is('FILE_003')) return t('条目不存在（可能已被删除）')
  if (e.is('FILE_012')) return t('目标目录不存在')
  if (e.is('FILE_001')) return firstFieldMessageOf(e.data) ?? t('请输入绝对路径（如 /www/example.com）')
  const info = fileActionError(e)
  return info !== null ? info.text : e.message
}

/** 新建/编辑 Dialog「统计此目录」→ quotaUsage（不落库不告警；错误内联不阻塞继续填写） */
async function onPreviewUsage(): Promise<void> {
  if (previewLoading.value) return
  previewError.value = ''
  fieldErrors.value.path = null
  const p = path.value.trim()
  if (p === '' || !p.startsWith('/')) {
    previewError.value = t('请输入绝对路径（如 /www/example.com）')
    return
  }
  previewLoading.value = true
  try {
    await store.previewUsage(p)
  } catch (e) {
    store.clearUsagePreview()
    previewError.value = e instanceof ApiError ? mapPreviewError(e) : t('统计失败')
  } finally {
    previewLoading.value = false
  }
}

function applyFieldErrors(data: unknown): boolean {
  if (typeof data !== 'object' || data === null) return false
  const fields = (data as { fields?: unknown }).fields
  if (!Array.isArray(fields)) return false
  let hit = false
  for (const f of fields) {
    if (typeof f !== 'object' || f === null) continue
    const name = (f as { field?: unknown }).field
    const msg = (f as { message?: unknown }).message
    if (typeof msg !== 'string' || msg === '') continue
    if (name === 'limitBytes') {
      fieldErrors.value.limitMiB = msg
      hit = true
    } else if (name === 'warnPercent') {
      fieldErrors.value.warnPercent = msg
      hit = true
    } else if (name === 'path') {
      fieldErrors.value.path = msg
      hit = true
    }
  }
  return hit
}

async function onSave(): Promise<void> {
  if (saveDisabled.value) return
  generalError.value = ''
  fieldErrors.value = { path: null, limitMiB: null, warnPercent: null }
  const checked = validateQuotaForm({
    path: path.value,
    limitMiB: limitMiB.value,
    warnPercent: warnPercent.value,
    isCreate: !isEdit.value
  })
  if (checked.path !== null || checked.limitMiB !== null || checked.warnPercent !== null) {
    fieldErrors.value = {
      path: checked.path,
      limitMiB: checked.limitMiB,
      warnPercent: checked.warnPercent
    }
    return
  }
  if (limitMiB.value === null || warnPercent.value === null) return
  saving.value = true
  try {
    if (props.editing !== null) {
      await quotaUpdate({
        id: props.editing.id,
        limitBytes: limitBytes.value,
        warnPercent: warnPercent.value,
        enabled: enabled.value
      })
      message.success(t('配额已更新'))
    } else {
      await quotaCreate({
        path: path.value.trim(),
        limitBytes: limitBytes.value,
        warnPercent: warnPercent.value,
        enabled: enabled.value
      })
      message.success(t('配额已创建，后台将尽快完成首次统计'))
    }
    emit('saved')
    show.value = false
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('AUTH_012')) {
        if (!applyFieldErrors(e.data)) {
          generalError.value = firstFieldMessageOf(e.data) ?? t('参数校验失败')
        }
        return
      }
      if (e.is('FILE_019')) {
        message.warning(t('配额不存在或已被删除'))
        emit('saved')
        show.value = false
        return
      }
      if (e.is('FILE_020')) {
        fieldErrors.value.path = t('该目录已存在配额，请编辑已有配额')
        return
      }
      if (e.is('FILE_001') || e.is('FILE_002') || e.is('FILE_003') || e.is('FILE_012')) {
        fieldErrors.value.path = mapPreviewError(e)
        return
      }
      const info = fileActionError(e)
      if (info !== null) {
        if (e.is('FILE_013')) message.error(info.text)
        else generalError.value = info.text
        return
      }
    }
    generalError.value = t('保存失败')
  } finally {
    saving.value = false
  }
}

function onClose(v: boolean): void {
  show.value = v
}
</script>

<template>
  <n-modal
    :show="show"
    preset="card"
    :title="title"
    style="width: 560px"
    :mask-closable="false"
    @update:show="onClose"
  >
    <div class="form">
      <n-alert type="default" :bordered="false" :closable="false">
        {{ t('面板级软配额：仅记录状态与告警，不会阻止任何文件写入。') }}
      </n-alert>
      <n-alert v-if="generalError !== ''" type="error" :show-icon="true">
        {{ generalError }}
      </n-alert>

      <div class="field">
        <div class="label">{{ t('目录路径') }}</div>
        <div v-if="isEdit" class="readonly-path mono">{{ path }}</div>
        <div v-else class="path-row">
          <n-input
            v-model:value="path"
            :placeholder="t('绝对路径，如 /www/example.com')"
            :status="fieldErrors.path !== null ? 'error' : undefined"
          />
          <n-button size="small" :loading="previewLoading" @click="onPreviewUsage">
            {{ t('统计此目录') }}
          </n-button>
        </div>
        <div v-if="isEdit" class="hint">{{ t('配额路径唯一，改路径请删除后重建') }}</div>
        <div v-if="fieldErrors.path !== null" class="field-error">{{ fieldErrors.path }}</div>
        <div v-if="!isEdit && store.usagePreview !== null" class="preview-ok">
          {{ usagePreviewText }}
        </div>
        <div v-if="previewError !== ''" class="field-error">{{ previewError }}</div>
      </div>

      <div class="field">
        <div class="label">{{ t('容量上限（MiB）') }}</div>
        <div class="inline">
          <n-input-number
            v-model:value="limitMiB"
            :min="QUOTA_LIMIT_MIN_MIB"
            :max="QUOTA_LIMIT_MAX_MIB"
            :step="128"
            :precision="0"
            class="input"
            :status="fieldErrors.limitMiB !== null ? 'error' : undefined"
          />
          <span class="hint">{{ limitHint }}</span>
        </div>
        <div v-if="fieldErrors.limitMiB !== null" class="field-error">{{ fieldErrors.limitMiB }}</div>
      </div>

      <div class="field">
        <div class="label">{{ t('预警阈值（%）') }}</div>
        <n-input-number
          v-model:value="warnPercent"
          :min="QUOTA_WARN_PERCENT_MIN"
          :max="QUOTA_WARN_PERCENT_MAX"
          :precision="0"
          class="input"
          :status="fieldErrors.warnPercent !== null ? 'error' : undefined"
        />
        <div class="hint">{{ t('已用达到上限的该百分比时状态变为『预警』') }}</div>
        <div v-if="fieldErrors.warnPercent !== null" class="field-error">
          {{ fieldErrors.warnPercent }}
        </div>
      </div>

      <div class="field">
        <div class="label">{{ t('启用') }}</div>
        <n-switch v-model:value="enabled" size="small" />
        <div class="hint">{{ t('停用后后台不评估（保留上次统计结论）') }}</div>
      </div>
    </div>
    <template #footer>
      <div class="footer">
        <n-button :disabled="saving" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="saving" :disabled="saveDisabled" @click="onSave">
          {{ t('保存') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.label {
  font-size: 13px;
  font-weight: 500;
}
.path-row {
  display: flex;
  align-items: center;
  gap: 8px;
}
.readonly-path {
  font-size: 12px;
  padding: 6px 10px;
  border-radius: 4px;
  background-color: var(--dg-surface-2);
  word-break: break-all;
}
.inline {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.input {
  width: 180px;
}
.hint {
  font-size: 12px;
  opacity: 0.65;
}
.field-error {
  font-size: 12px;
  color: var(--dg-stop);
}
.preview-ok {
  font-size: 12px;
  color: var(--dg-run);
  word-break: break-all;
}
.mono {
  font-family: var(--dg-font-mono);
}
.footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
