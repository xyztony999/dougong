/**
 * server-security 页面统一写动作与错误处理入口（PageSpec 1.1 / frontend-contract §1.4~§1.5 / §6.1.2 / §7）。
 *
 * 两步强确认协议（全部 26 个写 Action 共用）：
 * 1. 首次提交不带 confirmDanger 调用写函数；
 * 2. 返回 SEC_004 → 弹出 DangerConfirmModal 展示服务端 risks[].message，按 data.needNoKeysAck /
 *    data.needRemoveHomeConfirm 要求勾选 → 确认后带 confirmDanger:true（+ 勾选标记）重试同一请求；
 * 3. 取消不发请求；硬拒绝（SEC_011/012/024/030/032/035 等）不进入确认弹层，直接按 §7 就地分流。
 *
 * 错误分流（§7 表）：SEC_001 data.fields 行内映射；SEC_007/008/009/010 持久 dialog.error + 刷新；
 * SEC_035 不可修复列表；SEC_041 在途任务提示；其余 SEC_* 按表 toast + 必要时刷新；
 * AUTH 系列 / RATE_LIMITED / 传输层错误由 http.ts 全局拦截器处理，本入口不重复提示。
 */
import { reactive, ref } from 'vue'
import { useDialog, useMessage } from 'naive-ui'
import { t } from '@/i18n'
import {
  isGloballyHandledCode,
  securityErrorView
} from '@/types/security'
import type {
  SecurityConfirmFlags,
  SecurityErrorView,
  SecurityRisk
} from '@/types/security'
import {
  checkItemName,
  groupNotEmptyText,
  sshKeyInvalidReasonText,
  sshPortConflictText,
  sudoFileNotManagedText
} from './securityMeta'
import type { SecurityCheckScanData } from '@/types/security'

export interface DangerConfirmState {
  show: boolean
  title: string
  risks: SecurityRisk[]
  needNoKeysAck: boolean
  needRemoveHomeConfirm: boolean
  loading: boolean
}

export interface SecurityErrorHandlingOptions {
  /** 组件自定义分流（返回 true 表示已处理，不再走通用处理） */
  onError?: (view: SecurityErrorView) => boolean | Promise<boolean>
  /** SEC_001 data.fields 行内映射目标 */
  formErrors?: Record<string, string>
  /** 刷新当前上下文视图（按错误码需要时调用） */
  refresh?: () => void | Promise<void>
  /** SEC_041：已有在途任务（跳任务页签并轮询 data.taskId） */
  onInFlightTask?: (taskId: number | null) => void
  /** SEC_042：任务不存在（关闭任务详情 Drawer） */
  onTaskNotFound?: () => void
  /** SEC_035 巡检项 id → 展示名（缺省回退 id） */
  scan?: SecurityCheckScanData | null
}

export interface SecurityActionOptions<T> {
  /** 强确认弹层标题（例：「确认保存 SSH 配置」） */
  title: string
  /** 首次调用 confirmDanger=false；确认后 confirmDanger=true + 勾选标记 */
  submit: (confirmDanger: boolean, flags: SecurityConfirmFlags) => Promise<T>
  /** 成功回调（changed=false 幂等也在此处理） */
  onSuccess: (result: T) => void | Promise<void>
  onError?: (view: SecurityErrorView) => boolean | Promise<boolean>
  formErrors?: Record<string, string>
  refresh?: () => void | Promise<void>
  onInFlightTask?: (taskId: number | null) => void
  onTaskNotFound?: () => void
  scan?: SecurityCheckScanData | null
}

interface PendingConfirm<T = unknown> {
  submit: (confirmDanger: boolean, flags: SecurityConfirmFlags) => Promise<T>
  onSuccess: (result: T) => void | Promise<void>
  errorOpts: SecurityErrorHandlingOptions
}

function errorOptsOf<T>(o: SecurityActionOptions<T>): SecurityErrorHandlingOptions {
  const opts: SecurityErrorHandlingOptions = {}
  if (o.onError !== undefined) opts.onError = o.onError
  if (o.formErrors !== undefined) opts.formErrors = o.formErrors
  if (o.refresh !== undefined) opts.refresh = o.refresh
  if (o.onInFlightTask !== undefined) opts.onInFlightTask = o.onInFlightTask
  if (o.onTaskNotFound !== undefined) opts.onTaskNotFound = o.onTaskNotFound
  if (o.scan !== undefined) opts.scan = o.scan
  return opts
}

export function useSecurityAction() {
  const message = useMessage()
  const dialog = useDialog()

  /** 当前写动作提交中（按钮 :loading + :disabled 防重） */
  const submitting = ref(false)

  const confirmState = reactive<DangerConfirmState>({
    show: false,
    title: '',
    risks: [],
    needNoKeysAck: false,
    needRemoveHomeConfirm: false,
    loading: false
  })

  let pending: PendingConfirm | null = null

  async function refreshOf(opts: SecurityErrorHandlingOptions): Promise<void> {
    if (opts.refresh !== undefined) await opts.refresh()
  }

  /** §7 错误处理表统一实现（页面 catch 与读接口错误均可复用） */
  async function handleError(
    view: SecurityErrorView,
    opts: SecurityErrorHandlingOptions = {}
  ): Promise<void> {
    // AUTH_*/RATE_LIMITED/传输层错误已由 http.ts 全局提示；仅当全局未处理（如测试替身）不重复
    if (isGloballyHandledCode(view.code)) return

    if (opts.onError !== undefined) {
      const handled = await opts.onError(view)
      if (handled) return
    }

    // SEC_001：表单上下文逐字段行内映射
    if (view.code === 'SEC_001' && opts.formErrors !== undefined && view.fields.length > 0) {
      for (const f of view.fields) opts.formErrors[f.field] = f.message
      return
    }

    // SEC_004 不应走到通用入口（由 runWrite 打开确认弹层）；兜底提示
    if (view.code === 'SEC_004') {
      message.error(view.message)
      return
    }

    // 已自动回滚（SEC_007/008/009）：持久 dialog.error + 刷新
    if (view.code === 'SEC_007' || view.code === 'SEC_008' || view.code === 'SEC_009') {
      const content =
        view.detail !== null
          ? `${view.message}\n${t('校验器输出：{detail}', { detail: view.detail })}`
          : view.message
      dialog.error({
        title: t('配置未生效，已自动回滚'),
        content,
        positiveText: t('知道了')
      })
      await refreshOf(opts)
      return
    }

    // 回滚失败（SEC_010）：不可自动关闭 / 不可点遮罩关闭，提示人工介入 + 刷新
    if (view.code === 'SEC_010') {
      const parts: string[] = [view.message]
      if (view.target !== null) parts.push(t('目标：{target}', { target: view.target }))
      if (view.reason !== null) parts.push(t('原因：{reason}', { reason: view.reason }))
      parts.push(t('请立即登录服务器本地核查相关配置与服务状态。'))
      dialog.error({
        title: t('自动回滚失败，请立即人工介入'),
        content: parts.join('\n'),
        positiveText: t('知道了'),
        closable: false,
        maskClosable: false
      })
      await refreshOf(opts)
      return
    }

    switch (view.code) {
      case 'SEC_011':
        message.error(t('不能同时关闭密码登录与公钥登录，否则将无法远程登录'))
        return
      case 'SEC_012':
        message.error(sshPortConflictText(view.reason))
        return
      case 'SEC_014':
        message.error(sshKeyInvalidReasonText(view.reason))
        return
      case 'SEC_015':
        message.error(
          view.fingerprint !== null
            ? t('该公钥已存在（指纹 {fingerprint}）', { fingerprint: view.fingerprint })
            : t('该公钥已存在')
        )
        return
      case 'SEC_026':
        message.error(t('该 shell 不在 /etc/shells 中，请更换'))
        return
      case 'SEC_030':
        message.error(groupNotEmptyText(view.reason, view.message))
        await refreshOf(opts)
        return
      case 'SEC_032':
        message.error(sudoFileNotManagedText(view.reason, view.message))
        await refreshOf(opts)
        return
      case 'SEC_035': {
        const lines =
          view.checkItems.length > 0
            ? view.checkItems.map(
                (it) =>
                  `${checkItemName(opts.scan ?? null, it.id)}：${it.reason !== '' ? it.reason : t('当前不可修复')}`
              )
            : [view.message]
        dialog.warning({
          title: t('以下项当前不可修复'),
          content: lines.join('\n'),
          positiveText: t('知道了')
        })
        await refreshOf(opts)
        return
      }
      case 'SEC_039':
        message.info(view.message)
        await refreshOf(opts)
        return
      case 'SEC_040': {
        const content =
          view.invalid.length > 0
            ? `${view.message}\n${t('不在当前安全更新列表：{names}', { names: view.invalid.join('、') })}`
            : view.message
        message.error(content)
        await refreshOf(opts)
        return
      }
      case 'SEC_041':
        message.warning(
          t('已有安全任务正在执行（#{taskId}）', { taskId: view.taskId ?? '—' })
        )
        opts.onInFlightTask?.(view.taskId)
        await refreshOf(opts)
        return
      case 'SEC_042':
        message.error(view.message)
        opts.onTaskNotFound?.()
        await refreshOf(opts)
        return
      case 'SEC_005': {
        const targetText = view.target !== null ? t('（目标：{target}）', { target: view.target }) : ''
        message.error(`${view.message}${targetText}，${t('请检查磁盘空间与备份目录权限')}`)
        return
      }
      case 'SEC_001':
      case 'SEC_003':
        message.error(view.message)
        return
      case 'SEC_024':
        message.warning(view.message)
        await refreshOf(opts)
        return
      case 'SEC_031':
        message.error(view.message)
        await refreshOf(opts)
        return
      case 'SEC_043':
      case 'SEC_044':
        message.error(view.message)
        return
      default: {
        // 其余 SEC_*（002/006/013/016/017/018/019/020/021/022/023/025/027/028/029/033/034/036/037/038）：
        // toast 服务端 message + 按需刷新当前上下文视图
        message.error(view.message)
        if (
          view.code === 'SEC_006' ||
          view.code === 'SEC_013' ||
          view.code === 'SEC_016' ||
          view.code === 'SEC_017' ||
          view.code === 'SEC_018' ||
          view.code === 'SEC_019' ||
          view.code === 'SEC_020' ||
          view.code === 'SEC_021' ||
          view.code === 'SEC_022' ||
          view.code === 'SEC_023' ||
          view.code === 'SEC_027' ||
          view.code === 'SEC_028' ||
          view.code === 'SEC_033' ||
          view.code === 'SEC_036' ||
          view.code === 'SEC_037'
        ) {
          await refreshOf(opts)
        }
        return
      }
    }
  }

  function openConfirm<T>(options: SecurityActionOptions<T>, view: SecurityErrorView): void {
    pending = {
      submit: (confirmDanger, flags) => options.submit(confirmDanger, flags),
      onSuccess: (result) => options.onSuccess(result as T),
      errorOpts: errorOptsOf(options)
    }
    confirmState.title = options.title
    confirmState.risks = view.risks
    confirmState.needNoKeysAck = view.needNoKeysAck
    confirmState.needRemoveHomeConfirm = view.needRemoveHomeConfirm
    confirmState.loading = false
    confirmState.show = true
  }

  /** 写动作统一入口：首次不带 confirmDanger；SEC_004 → 打开确认弹层 */
  async function runWrite<T>(options: SecurityActionOptions<T>): Promise<void> {
    if (submitting.value) return
    submitting.value = true
    try {
      const result = await options.submit(false, {})
      await options.onSuccess(result)
    } catch (e) {
      const view = securityErrorView(e)
      if (view.code === 'SEC_004') {
        openConfirm(options, view)
      } else {
        await handleError(view, errorOptsOf(options))
      }
    } finally {
      submitting.value = false
    }
  }

  /** DangerConfirmModal 确认：带 confirmDanger:true + 勾选标记重试同一请求 */
  async function confirmExecute(flags: SecurityConfirmFlags = {}): Promise<void> {
    const p = pending
    if (p === null || confirmState.loading) return
    confirmState.loading = true
    try {
      const result = await p.submit(true, flags)
      confirmState.show = false
      pending = null
      await p.onSuccess(result)
    } catch (e) {
      const view = securityErrorView(e)
      if (view.code === 'SEC_004') {
        // 风险清单变化：就地更新弹层内容（保持打开）
        confirmState.risks = view.risks
        confirmState.needNoKeysAck = view.needNoKeysAck
        confirmState.needRemoveHomeConfirm = view.needRemoveHomeConfirm
        return
      }
      confirmState.show = false
      pending = null
      await handleError(view, p.errorOpts)
    } finally {
      confirmState.loading = false
    }
  }

  /** 取消 / 关闭确认弹层：不发请求 */
  function cancelConfirm(): void {
    if (confirmState.loading) return
    confirmState.show = false
    pending = null
  }

  /** 弹层 after-leave：重置勾选项与风险列表（不缓存） */
  function resetConfirmState(): void {
    confirmState.risks = []
    confirmState.needNoKeysAck = false
    confirmState.needRemoveHomeConfirm = false
    confirmState.loading = false
    if (!confirmState.show) pending = null
  }

  return {
    message,
    dialog,
    submitting,
    confirmState,
    runWrite,
    confirmExecute,
    cancelConfirm,
    resetConfirmState,
    handleError
  }
}
