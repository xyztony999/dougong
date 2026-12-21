<script setup lang="ts">
/**
 * 调整优先级 Modal（PageSpec admin monitoring v1.5 Card C-1；NModal 宽 480px，admin 专属）。
 * 入口=TOP 进程行「调整优先级」（canSetPriority 驱动）：当前 nice 值灰字 + 说明 + NInputNumber（-20..19，
 * 整数，步长 1）与 NSlider 联动，默认填当前 nice；「保存」值未变或超出范围时禁用，提交期间 loading。
 * 提交 processPriority `{pid, nice}`（POST /monitoring/process/priority）→ 成功 message
 * 「已把 {name} 的 nice 值从 {before} 调整为 {after}」（before 取响应 niceBefore，null 时回退行内原值，
 * 仍无则退化为「调整为 {after}」）+ 关闭 Modal（下一轮快照的优先级列反映新值）。
 * 错误处置：MON_012（不能调整：进程可能已退出或是面板自身）→ warning 并关闭 Modal、重拉快照；
 * MON_013（调整失败）→ warning「优先级调整失败：{原因}」，Modal 保留供重试。审计 process_priority_changed。
 */
import { computed, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { processPriority } from '@/api/monitoring'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useMonitorStore } from '@/stores/monitoring'
import {
  NICE_MAX,
  NICE_MIN,
  monitorErrorReason,
  niceInRange,
  priorityFailedText,
  prioritySuccessText
} from '@/types/monitoring'

const props = defineProps<{
  pid: number | null
  name: string
  /** 打开 Modal 时该行优先级列原值（niceBefore 响应为 null 时的回退取数） */
  currentNice: number | null
}>()

const emit = defineEmits<{
  /** 调整成功（下一轮快照反映新值） */
  (e: 'saved', nice: number): void
}>()

const show = defineModel<boolean>('show', { default: false })

const store = useMonitorStore()
const message = useMessage()

const nice = ref<number | null>(null)
const saving = ref(false)

/** 打开即以当前 nice 回填（null → 不预填，由操作者输入） */
watch(show, (open) => {
  if (open) {
    nice.value = props.currentNice
    saving.value = false
  }
})

/** 「保存」可用：值合法且与当前值不同（PageSpec Card C-1：值未变或超出范围时禁用） */
const canSave = computed(() => {
  const v = nice.value
  if (!niceInRange(v)) return false
  return props.currentNice === null || v !== props.currentNice
})

const title = computed(() =>
  t('调整优先级 — {name}（PID {pid}）', { name: props.name, pid: props.pid ?? '—' })
)

const currentNiceText = computed(() =>
  props.currentNice === null ? '—' : String(props.currentNice)
)

/** NSlider 只接受 number：未预填时以范围下限承托（「保存」由 canSave 另行把关） */
const sliderValue = computed<number>({
  get: () => nice.value ?? NICE_MIN,
  set: (v) => {
    nice.value = v
  }
})

function onCancel(): void {
  if (saving.value) return
  show.value = false
}

async function onSave(): Promise<void> {
  const value = nice.value
  if (props.pid === null || !niceInRange(value) || saving.value) return
  saving.value = true
  try {
    const res = await processPriority({ pid: props.pid, nice: value })
    message.success(prioritySuccessText(props.name, res.niceBefore, value))
    show.value = false
    emit('saved', value)
  } catch (err) {
    if (!(err instanceof ApiError)) return
    if (err.is('MON_012')) {
      // 进程可能已退出或不可操作：关闭 Modal 并重拉快照
      message.warning(t('不能调整该进程的优先级'))
      show.value = false
      void store.refreshSnapshot()
      return
    }
    if (err.is('MON_013')) {
      // Modal 保留供重试
      message.warning(priorityFailedText(monitorErrorReason(err.data)))
    }
    // 其余错误（AUTH_012 越界等）拦截器统一提示
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="title"
    style="width: 480px"
    :mask-closable="!saving"
    :closable="!saving"
  >
    <div class="meta current">{{ t('当前 nice 值：{value}', { value: currentNiceText }) }}</div>
    <p class="note">
      {{ t('nice 值范围 -20 到 19：数值越小越优先获得 CPU，越大越会让出 CPU。调整只对本次进程运行有效，进程重启后恢复默认。') }}
    </p>
    <div class="range-row">
      <n-input-number
        v-model:value="nice"
        class="nice-input"
        :min="NICE_MIN"
        :max="NICE_MAX"
        :precision="0"
        :step="1"
        :disabled="saving"
      />
      <n-slider
        v-model:value="sliderValue"
        class="nice-slider"
        :min="NICE_MIN"
        :max="NICE_MAX"
        :step="1"
        :disabled="saving"
      />
    </div>
    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="saving" @click="onCancel">{{ t('取消') }}</n-button>
        <n-button type="primary" :disabled="!canSave || saving" :loading="saving" @click="onSave">
          {{ t('保存') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.current {
  margin-bottom: 8px;
}
.meta {
  font-size: 12px;
  opacity: 0.65;
}
.note {
  margin: 0 0 14px;
  font-size: 13px;
  line-height: 1.6;
  opacity: 0.8;
}
.range-row {
  display: flex;
  align-items: center;
  gap: 16px;
}
.nice-input {
  width: 120px;
  flex: none;
}
.nice-slider {
  flex: 1;
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
