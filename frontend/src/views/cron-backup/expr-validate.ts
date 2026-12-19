/**
 * 表达式校验预览（PageSpec 5.1/5.3 校验预览区；api D-03/D2 口径-2 单一表达式语义）：
 * 任务 Dialog 与备份任务 Drawer 调度字段共用同一 jobValidate Action（机制型双消费）。
 * 输入防抖 500ms → jobValidate；态机 idle → checking → valid | invalid；
 * valid 前禁止保存（预览为提交前置，PageSpec 5.1）。
 * 防抖定时器 onUnmounted 配对清理（frontend-rules §4.5）。
 */
import { onUnmounted, ref, watch } from 'vue'
import type { Ref } from 'vue'
import { jobValidate } from '@/api/cron'
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { CB_ERROR_TEXT, cronDescription, cronValidateErrors } from '@/types/cron'

export type ExprValidateState = 'idle' | 'checking' | 'valid' | 'invalid'

const DEBOUNCE_MS = 500

export function useExprValidate(exprRef: Ref<string>) {
  const state = ref<ExprValidateState>('idle')
  /** 合法时的未来 5 次执行时间（ISO-8601，PREVIEW_COUNT=5） */
  const nextFires = ref<string[]>([])
  /** 合法时的服务端人话；空串表示没有可显示的一句 */
  const description = ref('')
  /** 非法时的段位级错误文案（CB_002 data.errors[] 拼接） */
  const errorText = ref<string | null>(null)
  let timer: ReturnType<typeof setTimeout> | null = null

  function clearTimer(): void {
    if (timer !== null) {
      clearTimeout(timer)
      timer = null
    }
  }

  /** 表单打开/复位：清态与定时器（由消费组件在 watch(show) 中调用） */
  function reset(): void {
    clearTimer()
    state.value = 'idle'
    nextFires.value = []
    description.value = ''
    errorText.value = null
  }

  async function run(): Promise<void> {
    const expr = exprRef.value.trim()
    if (expr === '') {
      reset()
      return
    }
    state.value = 'checking'
    errorText.value = null
    description.value = ''
    try {
      const data = await jobValidate({ expr })
      // 迟到守卫：响应到达时输入已再变（下一次 run 覆盖，此处以最新输入判定）
      if (exprRef.value.trim() !== expr) return
      nextFires.value = Array.isArray(data.nextFires) ? data.nextFires : []
      description.value = cronDescription(data.description)
      state.value = 'valid'
    } catch (e) {
      if (exprRef.value.trim() !== expr) return
      nextFires.value = []
      description.value = ''
      if (e instanceof ApiError && e.is('CB_002')) {
        const errors = cronValidateErrors(e.data)
        errorText.value =
          errors.length > 0 ? errors.join(t('；')) : CB_ERROR_TEXT['CB_002']
      } else {
        // 网络/会话级错误已由拦截器 toast；占位文案避免「校验中」悬停（下次输入自动重试）
        errorText.value = t('校验服务暂不可用，请稍后重试')
      }
      state.value = 'invalid'
    }
  }

  watch(exprRef, () => {
    clearTimer()
    timer = setTimeout(() => {
      void run()
    }, DEBOUNCE_MS)
  })

  /** 打开表单时补一次校验：表达式没变的话，上面的 watch 不会自己跑 */
  function schedule(): void {
    clearTimer()
    timer = setTimeout(() => {
      void run()
    }, DEBOUNCE_MS)
  }

  onUnmounted(clearTimer)

  return { state, nextFires, description, errorText, reset, schedule }
}
