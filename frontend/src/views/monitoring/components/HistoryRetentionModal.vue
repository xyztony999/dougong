<script setup lang="ts">
/**
 * 历史保留设置 Modal（PageSpec admin monitoring v1.5 6.3；api D-13）。
 * 入口=历史趋势页控件条右侧「历史保留设置」文字按钮（两角色可见；readonly 打开为只读）。NModal 宽 480px，
 * 打开即拉 historyRetention：NDescriptions 保留天数 / 最早记录 / 占用空间（估算值）/ 上次清理（失败红字）。
 * admin：NInputNumber + NSlider（7~365 联动，默认填当前值；值未变或越界时「保存」禁用）；输入值小于当前值时
 * NAlert warning 预告将删除的最早日期（下一次每日清理生效）；readonly 无输入与保存按钮。
 * 提交 historyRetentionUpdate `{retentionDays}` → message「历史保留天数已设为 {n} 天」+ 关闭 + 重拉
 * historyRetention 与当前趋势图（emit saved）。AUTH_012 越界由拦截器逐字段提示。审计 monitoring_retention_changed。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { historyRetentionUpdate } from '@/api/monitoring'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useMonitorStore } from '@/stores/monitoring'
import {
  HISTORY_RETENTION_MAX,
  HISTORY_RETENTION_MIN,
  retentionCleanupError,
  retentionDaysValid,
  retentionShrinkWarning
} from '@/types/monitoring'
import { formatBytes, formatDateTime } from '@/utils/format'

const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{
  /** 保留天数已修改（页面重拉当前趋势图——可回看上限与数据起点可能变化） */
  (e: 'saved'): void
}>()

const store = useMonitorStore()
const authStore = useAuthStore()
const message = useMessage()

const days = ref<number | null>(null)
const saving = ref(false)
/** 输入是否已被用户改动（未改动时随 store.retention 回填当前值） */
let touched = false

watch(show, (open) => {
  if (!open) return
  touched = false
  days.value = store.retention?.retentionDays ?? null
  saving.value = false
  void store.loadRetention()
})

watch(
  () => store.retention?.retentionDays,
  (v) => {
    if (!touched) days.value = v ?? null
  }
)

function onDaysInput(v: number | null): void {
  touched = true
  days.value = v
}

const currentDays = computed(() => store.retention?.retentionDays ?? null)
const earliestText = computed(() => {
  const ts = store.retention?.earliestTs
  return ts === null || ts === undefined ? t('暂无记录') : formatDateTime(ts)
})
const sizeText = computed(() => formatBytes(store.retention?.dataBytes))
const cleanupText = computed(() => {
  const at = store.retention?.lastCleanupAt
  return at === null || at === undefined ? t('尚未清理') : formatDateTime(at)
})
const cleanupError = computed(() => retentionCleanupError(store.retention?.lastCleanupInfo))
const shrinkWarning = computed(() => retentionShrinkWarning(days.value, currentDays.value))

/** 「保存」可用：值合法且与当前值不同 */
const canSave = computed(
  () => authStore.isAdmin && retentionDaysValid(days.value) && days.value !== currentDays.value
)

async function onSave(): Promise<void> {
  if (!authStore.isAdmin || saving.value || !retentionDaysValid(days.value)) return
  const next = days.value
  if (next === currentDays.value) return
  saving.value = true
  try {
    await historyRetentionUpdate({ retentionDays: next })
    message.success(t('历史保留天数已设为 {n} 天', { n: next }))
    show.value = false
    await store.loadRetention()
    emit('saved')
  } catch {
    // AUTH_012 由拦截器逐字段提示；其余网络错误同
  } finally {
    saving.value = false
  }
}

function onClose(): void {
  if (saving.value) return
  show.value = false
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="t('历史保留设置')"
    style="width: 480px"
    :mask-closable="!saving"
    :closable="!saving"
  >
    <n-spin :show="store.retentionLoading && store.retention === null">
      <n-descriptions label-placement="left" :column="1" bordered size="small" class="block">
        <n-descriptions-item :label="t('保留天数')">
          {{ currentDays === null ? '—' : t('{n} 天', { n: currentDays }) }}
        </n-descriptions-item>
        <n-descriptions-item :label="t('最早记录')">{{ earliestText }}</n-descriptions-item>
        <n-descriptions-item :label="t('占用空间')">
          <span>{{ sizeText }}</span>
          <span v-if="sizeText !== '—'" class="muted">（{{ t('估算值') }}）</span>
        </n-descriptions-item>
        <n-descriptions-item :label="t('上次清理')">
          <span>{{ cleanupText }}</span>
          <span v-if="cleanupError !== null" class="failed">{{ cleanupError }}</span>
        </n-descriptions-item>
      </n-descriptions>

      <template v-if="authStore.isAdmin">
        <div class="field">
          <div class="field-label">{{ t('保留天数') }}</div>
          <div class="range-row">
            <n-input-number
              class="nice-input"
              :value="days"
              :min="HISTORY_RETENTION_MIN"
              :max="HISTORY_RETENTION_MAX"
              :precision="0"
              :step="1"
              :disabled="saving"
              @update:value="onDaysInput"
            />
            <n-slider
              class="nice-slider"
              :value="days ?? HISTORY_RETENTION_MIN"
              :min="HISTORY_RETENTION_MIN"
              :max="HISTORY_RETENTION_MAX"
              :step="1"
              :disabled="days === null || saving"
              @update:value="onDaysInput"
            />
          </div>
          <n-alert v-if="shrinkWarning !== null" type="warning" class="shrink">{{ shrinkWarning }}</n-alert>
          <p class="muted">{{ t('调大保留天数不会恢复已经删除的数据。') }}</p>
        </div>
      </template>
    </n-spin>

    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="saving" @click="onClose">{{ t('关闭') }}</n-button>
        <n-button v-if="authStore.isAdmin" type="primary" :disabled="!canSave" :loading="saving" @click="onSave">
          {{ t('保存') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.block {
  margin-bottom: 14px;
}
.field {
  margin-top: 4px;
}
.field-label {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
}
.range-row {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 10px;
}
.nice-input {
  width: 120px;
  flex: none;
}
.nice-slider {
  flex: 1;
}
.shrink {
  margin-bottom: 8px;
}
.muted {
  margin: 0;
  font-size: 12px;
  opacity: 0.65;
}
.failed {
  margin-left: 8px;
  font-size: 12px;
  color: var(--dg-stop);
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
