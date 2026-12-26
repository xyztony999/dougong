/**
 * security 任务轮询器（PageSpec D4-4 / frontend-contract §1.6 / §6.1.6）：
 * - 每 2000 ms 调用一次 fetchDetail(taskId)（store 侧传 securityTaskDetail(taskId, { silent: true })）；
 * - detail 进入终态（!isInFlight）即停并回调 onTerminal；SEC_042 立即停止并回调 onTaskNotFound；
 * - 连续 maxFailures（默认 3）次失败后暂停轮询，置 pollFailed 并可 retry() 重试；
 * - 同一 taskId 复用已有定时器；dispose()/stop() 清理定时器（页面卸载配对清理）。
 *
 * 纯工厂（不依赖组件实例），可直接用 vitest fake timers 测试；store 持有一个共享句柄
 * （页头在途横幅 / 任务详情 Drawer / 安装进度区共用同一 taskId，不重复起定时器）。
 */
import { SECURITY_POLL_INTERVAL_MS, SECURITY_POLL_MAX_FAILURES } from '@/types/security'

export interface SecurityTaskPollerOptions<T> {
  fetchDetail: (taskId: number) => Promise<T>
  isInFlight: (detail: T) => boolean
  onDetail: (taskId: number, detail: T) => void
  onTerminal: (taskId: number, detail: T) => void
  onPollFailed: (taskId: number) => void
  onTaskNotFound: (taskId: number) => void
  intervalMs?: number
  maxFailures?: number
}

export interface SecurityTaskPoller {
  start(taskId: number): void
  stop(): void
  retry(): void
  dispose(): void
  readonly taskId: number | null
  readonly pollFailed: boolean
  readonly failures: number
}

function errorCodeOf(e: unknown): string | null {
  if (typeof e === 'object' && e !== null && 'code' in e) {
    const code = (e as { code?: unknown }).code
    return typeof code === 'string' ? code : null
  }
  return null
}

export function createSecurityTaskPoller<T>(
  opts: SecurityTaskPollerOptions<T>
): SecurityTaskPoller {
  const intervalMs = opts.intervalMs ?? SECURITY_POLL_INTERVAL_MS
  const maxFailures = opts.maxFailures ?? SECURITY_POLL_MAX_FAILURES
  let timer: ReturnType<typeof setInterval> | null = null
  let currentId: number | null = null
  let failures = 0
  let pollFailed = false
  let ticking = false

  function clearTimer(): void {
    if (timer !== null) {
      clearInterval(timer)
      timer = null
    }
  }

  function schedule(): void {
    clearTimer()
    timer = setInterval(() => {
      void tick()
    }, intervalMs)
  }

  async function tick(): Promise<void> {
    const id = currentId
    if (id === null || ticking) return
    ticking = true
    try {
      const detail = await opts.fetchDetail(id)
      if (currentId !== id) return
      failures = 0
      pollFailed = false
      opts.onDetail(id, detail)
      if (!opts.isInFlight(detail)) {
        clearTimer()
        currentId = null
        opts.onTerminal(id, detail)
      }
    } catch (e) {
      if (currentId !== id) return
      if (errorCodeOf(e) === 'SEC_042') {
        clearTimer()
        currentId = null
        failures = 0
        pollFailed = false
        opts.onTaskNotFound(id)
        return
      }
      failures += 1
      if (failures >= maxFailures) {
        clearTimer()
        pollFailed = true
        opts.onPollFailed(id)
      }
    } finally {
      ticking = false
    }
  }

  function start(taskId: number): void {
    if (currentId === taskId && timer !== null) return
    clearTimer()
    currentId = taskId
    failures = 0
    pollFailed = false
    schedule()
  }

  function stop(): void {
    clearTimer()
    currentId = null
    failures = 0
    pollFailed = false
    ticking = false
  }

  function retry(): void {
    if (currentId === null) return
    failures = 0
    pollFailed = false
    schedule()
  }

  return {
    start,
    stop,
    retry,
    dispose: stop,
    get taskId(): number | null {
      return currentId
    },
    get pollFailed(): boolean {
      return pollFailed
    },
    get failures(): number {
      return failures
    }
  }
}
