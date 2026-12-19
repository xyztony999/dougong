<script setup lang="ts">
/**
 * 新建/编辑任务 Dialog（PageSpec 5.1；admin 专属，readonly 无入口不渲染宿主）。
 * 表达式分两段写入同一个 expr：「填写表达式」保留手填框；「按时间选择」生成五段式。
 * 只有用户改动选择器才覆盖 expr。编辑时能还原就停在按时间选择，否则停在手填。
 * 新建默认按时间选择、每天 4 点 0 分。人话只显示服务端 description。
 * 命令（textarea 2 行等宽）/ 备注（可空）。
 * 表达式校验预览为提交前置（valid 前保存禁用）；CB_001 字段级/CB_002 段位级回填、
 * CB_003 实况已删 → warning + 关闭 + 重拉（changed 事件）。
 */
import { computed, nextTick, reactive, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import type { FormInst, FormRules } from 'naive-ui'
import { jobCreate, jobUpdate } from '@/api/cron'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { useCronStore } from '@/stores/cron'
import { isFieldErrorList } from '@/types/auth'
import { CB_ERROR_TEXT, cronValidateErrors } from '@/types/cron'
import ExprPreview from './ExprPreview.vue'
import { useExprValidate } from '../expr-validate'
import {
  EVERY_N_MINUTES,
  WEEKDAY_OPTIONS,
  exprToPicker,
  fallbackPicker,
  newJobPicker,
  pickerToExpr
} from '../cron-picker'
import type { CronPickMode, CronPickerState } from '../cron-picker'

const show = defineModel<boolean>('show', { default: false })
const emit = defineEmits<{ changed: [] }>()

const store = useCronStore()
const message = useMessage()

const editing = computed(() => store.editingJob)

const form = reactive({ expr: '', command: '', remark: '' })
const formRef = ref<FormInst | null>(null)
const submitting = ref(false)
/** 服务端字段级错误（CB_001/CB_002 兜底回填；前端预校验不可达位） */
const serverErrors = ref<{ expr: string | null; command: string | null }>({
  expr: null,
  command: null
})

const exprMode = ref<'manual' | 'picker'>('picker')
const picker = reactive<CronPickerState>(newJobPicker())
/** 程序化填控件期间不回写 expr（含还原失败时的默认每天 0 点） */
let ignorePickerWrite = false

const repeatOptions = computed<{ label: string; value: CronPickMode }[]>(() => [
  { label: t('每天'), value: 'daily' },
  { label: t('每小时'), value: 'hourly' },
  { label: t('每周'), value: 'weekly' },
  { label: t('每月'), value: 'monthly' },
  { label: t('每隔 N 分钟'), value: 'everyN' }
])
const weekdayOptions = WEEKDAY_OPTIONS
const everyNOptions = computed(() =>
  EVERY_N_MINUTES.map((n) => ({ label: t('{n} 分钟', { n }), value: n }))
)

const exprRef = computed(() => form.expr)
const preview = useExprValidate(exprRef)

function pickerKey(state: CronPickerState): string {
  const days = [...state.weekdays].sort((a, b) => a - b).join(',')
  return [state.mode, state.minute, state.hour, state.day, state.everyN, days].join('|')
}

const pickerSnapshot = computed(() => pickerKey(picker))

function assignPicker(state: CronPickerState): void {
  ignorePickerWrite = true
  picker.mode = state.mode
  picker.minute = state.minute
  picker.hour = state.hour
  picker.weekdays = [...state.weekdays]
  picker.day = state.day
  picker.everyN = state.everyN
  void nextTick(() => {
    ignorePickerWrite = false
  })
}

watch(
  pickerSnapshot,
  () => {
    if (ignorePickerWrite) return
    if (exprMode.value !== 'picker') return
    const next = pickerToExpr(picker)
    if (next !== null) form.expr = next
  },
  { flush: 'sync' }
)

function onExprMode(value: string | number): void {
  if (value !== 'manual' && value !== 'picker') return
  if (value === 'picker') {
    const parsed = exprToPicker(form.expr.trim())
    assignPicker(parsed ?? fallbackPicker())
  }
  exprMode.value = value
}

watch(show, (open) => {
  if (!open) return
  serverErrors.value = { expr: null, command: null }
  const job = store.editingJob
  form.command = job !== null ? job.command : ''
  form.remark = job !== null ? (job.remark ?? '') : ''
  if (job === null) {
    const draft = newJobPicker()
    const expr = pickerToExpr(draft)
    form.expr = expr === null ? '0 4 * * *' : expr
    assignPicker(draft)
    exprMode.value = 'picker'
  } else {
    form.expr = job.expr
    const parsed = exprToPicker(job.expr.trim())
    if (parsed !== null) {
      assignPicker(parsed)
      exprMode.value = 'picker'
    } else {
      assignPicker(fallbackPicker())
      exprMode.value = 'manual'
    }
  }
  preview.reset()
  preview.schedule()
  formRef.value?.restoreValidation()
})

const rules = computed<FormRules>(() => ({
  expr: { required: true, message: t('请输入表达式'), trigger: 'blur' },
  command: { required: true, message: t('请输入命令'), trigger: 'blur' }
}))

/** 预览为提交前置（PageSpec 5.1：未通过校验禁止保存按钮） */
const canSave = computed(
  () => preview.state.value === 'valid' && form.command.trim() !== '' && !submitting.value
)

async function onSave(): Promise<void> {
  if (!canSave.value) return
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  const remark = form.remark.trim()
  const payload = {
    expr: form.expr.trim(),
    command: form.command,
    remark: remark === '' ? undefined : remark
  }
  submitting.value = true
  try {
    if (editing.value === null) {
      await jobCreate(payload)
      message.success(t('任务已创建'))
    } else {
      await jobUpdate({ jobKey: editing.value.jobKey, ...payload })
      message.success(t('任务已保存'))
    }
    show.value = false
    emit('changed') // 重拉 jobList（crontab 实况已变，PageSpec 第 2 节纪律）
  } catch (e) {
    handleError(e)
  } finally {
    submitting.value = false
  }
}

/** CB_001（字段级）/CB_002（段位级）/CB_003（实况已删）分流（PageSpec 第 1 节） */
function handleError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('CB_002')) {
    const errors = cronValidateErrors(e.data)
    serverErrors.value.expr =
      errors.length > 0 ? errors.join(t('；')) : CB_ERROR_TEXT['CB_002']
    return
  }
  if (e.is('CB_001')) {
    const fields = isFieldErrorList(e.data) ? e.data : []
    serverErrors.value = {
      expr: fields.find((f) => f.field === 'expr')?.message ?? null,
      command: fields.find((f) => f.field === 'command')?.message ?? null
    }
    if (serverErrors.value.expr === null && serverErrors.value.command === null) {
      message.error(
        fields.length > 0
          ? fields.map((f) => `${f.field}: ${f.message}`).join(t('；'))
          : CB_ERROR_TEXT['CB_001']
      )
    }
    return
  }
  if (e.is('CB_003')) {
    // 编辑目标已在面板外删除（实况投影 D-01）：提示 + 关闭 + 重拉
    message.warning(CB_ERROR_TEXT['CB_003'])
    show.value = false
    emit('changed')
    return
  }
  const text = CB_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text)
}
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    :title="editing === null ? t('新建任务') : t('编辑任务')"
    style="width: 560px"
    :mask-closable="false"
  >
    <n-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-placement="top"
      :show-require-mark="true"
    >
      <n-form-item :label="t('表达式')" path="expr" :feedback="serverErrors.expr ?? undefined">
        <div class="expr-editor">
          <n-tabs
            :value="exprMode"
            type="segment"
            size="small"
            class="expr-tabs"
            @update:value="onExprMode"
          >
            <n-tab-pane name="manual" :tab="t('填写表达式')">
              <n-input
                v-model:value="form.expr"
                class="mono-input"
                :placeholder="t('五段式（分 时 日 月 周），支持 * , - /步进 与标准宏（保存时归一化为五段）')"
                clearable
              />
            </n-tab-pane>
            <n-tab-pane name="picker" :tab="t('按时间选择')">
              <div class="picker">
                <div class="picker-row">
                  <span class="picker-label">{{ t('重复方式') }}</span>
                  <n-select
                    v-model:value="picker.mode"
                    :options="repeatOptions"
                    class="picker-mode"
                  />
                </div>
                <div v-if="picker.mode === 'weekly'" class="picker-row">
                  <span class="picker-label">{{ t('星期') }}</span>
                  <n-select
                    v-model:value="picker.weekdays"
                    multiple
                    :options="weekdayOptions"
                    :placeholder="t('选择星期')"
                    class="picker-week"
                  />
                </div>
                <div v-if="picker.mode === 'monthly'" class="picker-row">
                  <span class="picker-label">{{ t('日') }}</span>
                  <n-input-number
                    v-model:value="picker.day"
                    :min="1"
                    :max="31"
                    :precision="0"
                    class="picker-num"
                  />
                </div>
                <div v-if="picker.mode !== 'everyN'" class="picker-row">
                  <template v-if="picker.mode !== 'hourly'">
                    <span class="picker-label">{{ t('时') }}</span>
                    <n-input-number
                      v-model:value="picker.hour"
                      :min="0"
                      :max="23"
                      :precision="0"
                      class="picker-num"
                    />
                  </template>
                  <span class="picker-label">{{ t('分') }}</span>
                  <n-input-number
                    v-model:value="picker.minute"
                    :min="0"
                    :max="59"
                    :precision="0"
                    class="picker-num"
                  />
                </div>
                <div v-else class="picker-row">
                  <span class="picker-label">{{ t('间隔') }}</span>
                  <n-select
                    v-model:value="picker.everyN"
                    :options="everyNOptions"
                    class="picker-n"
                  />
                </div>
              </div>
            </n-tab-pane>
          </n-tabs>
        </div>
      </n-form-item>
      <expr-preview
        :state="preview.state.value"
        :next-fires="preview.nextFires.value"
        :error-text="preview.errorText.value"
        :description="preview.description.value"
      />
      <n-form-item
        :label="t('命令')"
        path="command"
        class="field-gap"
        :feedback="serverErrors.command ?? undefined"
      >
        <n-input
          v-model:value="form.command"
          type="textarea"
          :rows="2"
          class="mono-input"
          :placeholder="t('原样写入 root crontab')"
        />
      </n-form-item>
      <n-form-item :label="t('备注（可空）')" path="remark">
        <n-input v-model:value="form.remark" :placeholder="t('空=不写备注注释行')" clearable />
      </n-form-item>
    </n-form>
    <template #footer>
      <div class="modal-footer">
        <n-button :disabled="submitting" @click="show = false">{{ t('取消') }}</n-button>
        <n-button type="primary" :disabled="!canSave" :loading="submitting" @click="onSave()">
          {{ t('保存') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
.field-gap {
  margin-top: 8px;
}
.expr-editor {
  flex: 1;
  width: 100%;
  min-width: 0;
}
.picker {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.picker-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.picker-label {
  flex: 0 0 auto;
  font-size: 13px;
  opacity: 0.75;
}
.picker-mode {
  width: 180px;
}
.picker-num {
  width: 112px;
}
.picker-week {
  flex: 1;
  min-width: 180px;
}
.picker-n {
  width: 140px;
}
.mono-input :deep(input),
.mono-input :deep(textarea) {
  font-family: var(--dg-font-mono);
}
</style>
