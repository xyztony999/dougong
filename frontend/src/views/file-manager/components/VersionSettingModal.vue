<script setup lang="ts">
/**
 * 版本设置 Dialog（PageSpec 4.4.10，v1.4；admin 专属）。
 * 入口：files 工具条「版本设置」按钮或 4.6 版本面板头部「版本设置」按钮；打开时 versionSettingGet。
 * keepPerFile 1~100 默认 20；capacityMiB 64~10240 默认 512（×1048576 提交 capacityBytes）；
 * 容量收缩警示（新容量上限 < 当前已用字节）→ warning 提示 + 保存按钮文案「保存并清理」；
 * 保存 → versionSettingSave → message（prunedCount>0 时含清理数）+ 关闭 + emit('saved')。
 * AUTH_012 字段下方内联错误；FILE_013 如实呈现（设置未保存）。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useEditorStore } from '@/stores/editor'
import {
  MIB,
  VERSION_CAPACITY_MAX,
  VERSION_CAPACITY_MIN,
  VERSION_KEEP_DEFAULT,
  VERSION_KEEP_MAX,
  VERSION_KEEP_MIN,
  VERSION_CAPACITY_DEFAULT,
  firstFieldMessageOf,
  formatCapacity,
  validateVersionSetting,
  versionSettingSavedText
} from '@/types/file'
import type { VersionSettingData } from '@/types/file'
import { fileActionError } from '../errors'

const show = defineModel<boolean>('show', { default: false })

const emit = defineEmits<{
  /** 保存成功（版本面板打开时重拉 versionList） */
  saved: [data: VersionSettingData]
}>()

const store = useEditorStore()
const message = useMessage()

const loading = ref(false)
const saving = ref(false)
const keepPerFile = ref<number | null>(VERSION_KEEP_DEFAULT)
const capacityMiB = ref<number | null>(VERSION_CAPACITY_DEFAULT / MIB)
const loadedData = ref<VersionSettingData | null>(null)
const fieldErrors = ref<{ keepPerFile: string | null; capacityBytes: string | null }>({
  keepPerFile: null,
  capacityBytes: null
})
const generalError = ref('')

const capacityBytes = computed(() =>
  capacityMiB.value === null ? 0 : capacityMiB.value * MIB
)

const capacityHint = computed(() =>
  capacityMiB.value === null || capacityMiB.value <= 0
    ? ''
    : t('= {size}', { size: formatCapacity(capacityBytes.value) })
)

const shrinkWarning = computed(
  () => loadedData.value !== null && capacityBytes.value < loadedData.value.usedBytes
)

const saveText = computed(() => (shrinkWarning.value ? t('保存并清理') : t('保存')))

async function loadSetting(): Promise<void> {
  loading.value = true
  generalError.value = ''
  fieldErrors.value = { keepPerFile: null, capacityBytes: null }
  try {
    const data = await store.loadVersionSettings()
    loadedData.value = data
    keepPerFile.value = data.keepPerFile
    capacityMiB.value = Math.round(data.capacityBytes / MIB)
  } catch (e) {
    if (e instanceof ApiError) {
      const info = fileActionError(e)
      generalError.value = info !== null ? info.text : e.message
    } else {
      generalError.value = t('加载失败')
    }
  } finally {
    loading.value = false
  }
}

watch(show, (open) => {
  if (open) {
    loadedData.value = null
    keepPerFile.value = VERSION_KEEP_DEFAULT
    capacityMiB.value = VERSION_CAPACITY_DEFAULT / MIB
    void loadSetting()
  }
})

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
    if (name === 'keepPerFile') {
      fieldErrors.value.keepPerFile = msg
      hit = true
    } else if (name === 'capacityBytes') {
      fieldErrors.value.capacityBytes = msg
      hit = true
    }
  }
  return hit
}

async function onSave(): Promise<void> {
  if (saving.value || loading.value) return
  generalError.value = ''
  fieldErrors.value = { keepPerFile: null, capacityBytes: null }
  const checked = validateVersionSetting({
    keepPerFile: keepPerFile.value,
    capacityMiB: capacityMiB.value
  })
  if (checked.keepPerFile !== null || checked.capacityMiB !== null) {
    fieldErrors.value = { keepPerFile: checked.keepPerFile, capacityBytes: checked.capacityMiB }
    return
  }
  if (keepPerFile.value === null || capacityMiB.value === null) return
  saving.value = true
  try {
    const data = await store.saveVersionSettings(keepPerFile.value, capacityBytes.value)
    message.success(versionSettingSavedText(data.prunedCount))
    emit('saved', data)
    show.value = false
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.is('AUTH_012')) {
        if (!applyFieldErrors(e.data)) {
          generalError.value = firstFieldMessageOf(e.data) ?? t('参数校验失败')
        }
        return
      }
      const info = fileActionError(e)
      const text = info !== null ? info.text : e.message
      if (e.is('FILE_013')) message.error(text)
      else generalError.value = text
      return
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
    :title="t('版本设置')"
    style="width: 520px"
    :mask-closable="false"
    @update:show="onClose"
  >
    <n-spin :show="loading" size="small">
      <div class="form">
        <n-alert v-if="generalError !== ''" type="error" :show-icon="true">
          {{ generalError }}
        </n-alert>
        <div class="field">
          <div class="label">{{ t('每文件保留版本数') }}</div>
          <n-input-number
            v-model:value="keepPerFile"
            :min="VERSION_KEEP_MIN"
            :max="VERSION_KEEP_MAX"
            :precision="0"
            class="input"
          />
          <div class="hint">
            {{
              t('每个文件最多保留最近 {n} 个历史版本，更旧的自动清理', {
                n: keepPerFile ?? VERSION_KEEP_DEFAULT
              })
            }}
          </div>
          <div v-if="fieldErrors.keepPerFile !== null" class="field-error">
            {{ fieldErrors.keepPerFile }}
          </div>
        </div>
        <div class="field">
          <div class="label">{{ t('全局总容量上限（MiB）') }}</div>
          <div class="inline">
            <n-input-number
              v-model:value="capacityMiB"
              :min="VERSION_CAPACITY_MIN / MIB"
              :max="VERSION_CAPACITY_MAX / MIB"
              :step="64"
              :precision="0"
              class="input"
            />
            <span class="hint">{{ capacityHint }}</span>
          </div>
          <div v-if="fieldErrors.capacityBytes !== null" class="field-error">
            {{ fieldErrors.capacityBytes }}
          </div>
        </div>
        <n-alert v-if="loadedData !== null" type="default" :show-icon="false">
          {{
            t('当前历史版本 {count} 个，占用 {used}', {
              count: loadedData.versionCount,
              used: formatCapacity(loadedData.usedBytes)
            })
          }}
        </n-alert>
        <n-alert v-if="shrinkWarning" type="warning" :show-icon="true">
          {{ t('新设置低于当前已用容量，保存后将立即清理最旧的历史版本直至上限内，清理后不可恢复。') }}
        </n-alert>
      </div>
    </n-spin>
    <template #footer>
      <div class="footer">
        <n-button :disabled="saving" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :loading="saving" :disabled="loading" @click="onSave">
          {{ saveText }}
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
.footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
