/**
 * 任务轮询器测试（PageSpec D4-4 / frontend-contract §6.1.6）：
 * 2s 节奏、终态即停、SEC_042 停止、连续 3 次失败暂停并可重试、dispose 清理、同 taskId 复用。
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createSecurityTaskPoller } from '@/composables/useSecurityTaskPolling'
import { SECURITY_POLL_INTERVAL_MS } from '@/types/security'

interface FakeDetail {
  status: 'pending' | 'running' | 'succeeded' | 'failed'
}

function setup(fetchDetail: (id: number) => Promise<FakeDetail>) {
  const onDetail = vi.fn()
  const onTerminal = vi.fn()
  const onPollFailed = vi.fn()
  const onTaskNotFound = vi.fn()
  const poller = createSecurityTaskPoller<FakeDetail>({
    fetchDetail,
    isInFlight: (d) => d.status === 'pending' || d.status === 'running',
    onDetail,
    onTerminal,
    onPollFailed,
    onTaskNotFound
  })
  return { poller, onDetail, onTerminal, onPollFailed, onTaskNotFound }
}

beforeEach(() => {
  vi.useFakeTimers()
})

afterEach(() => {
  vi.useRealTimers()
})

describe('useSecurityTaskPolling：任务轮询器', () => {
  it('每 2000ms 拉取详情；终态（succeeded）停止并回调 onTerminal', async () => {
    const fetchDetail = vi
      .fn<(id: number) => Promise<FakeDetail>>()
      .mockResolvedValueOnce({ status: 'running' })
      .mockResolvedValueOnce({ status: 'succeeded' })
    const { poller, onDetail, onTerminal } = setup(fetchDetail)

    expect(SECURITY_POLL_INTERVAL_MS).toBe(2000)
    poller.start(11)
    expect(poller.taskId).toBe(11)

    await vi.advanceTimersByTimeAsync(2000)
    expect(fetchDetail).toHaveBeenCalledTimes(1)
    expect(fetchDetail).toHaveBeenLastCalledWith(11)
    expect(onDetail).toHaveBeenCalledWith(11, { status: 'running' })
    expect(onTerminal).not.toHaveBeenCalled()

    await vi.advanceTimersByTimeAsync(2000)
    expect(fetchDetail).toHaveBeenCalledTimes(2)
    expect(onTerminal).toHaveBeenCalledWith(11, { status: 'succeeded' })
    expect(poller.taskId).toBeNull()

    // 终态后不再拉取
    await vi.advanceTimersByTimeAsync(6000)
    expect(fetchDetail).toHaveBeenCalledTimes(2)
  })

  it('连续 3 次失败后暂停并回调 onPollFailed；retry() 后恢复', async () => {
    const fetchDetail = vi
      .fn<(id: number) => Promise<FakeDetail>>()
      .mockRejectedValueOnce({ code: 'NETWORK_ERROR', message: '网络请求失败' })
      .mockRejectedValueOnce({ code: 'BAD_RESPONSE', message: '响应解析失败' })
      .mockRejectedValueOnce({ code: 'NOT_FOUND', message: '请求的资源不存在（404）' })
      .mockResolvedValueOnce({ status: 'succeeded' })
    const { poller, onPollFailed, onTerminal } = setup(fetchDetail)

    poller.start(22)
    await vi.advanceTimersByTimeAsync(2000)
    expect(poller.failures).toBe(1)
    expect(onPollFailed).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(2000)
    expect(poller.failures).toBe(2)
    await vi.advanceTimersByTimeAsync(2000)
    expect(fetchDetail).toHaveBeenCalledTimes(3)
    expect(poller.pollFailed).toBe(true)
    expect(onPollFailed).toHaveBeenCalledWith(22)

    // 暂停后不再自动拉取
    await vi.advanceTimersByTimeAsync(6000)
    expect(fetchDetail).toHaveBeenCalledTimes(3)

    // 手动重试：重置计数并恢复 2s 轮询 → 终态
    poller.retry()
    expect(poller.pollFailed).toBe(false)
    await vi.advanceTimersByTimeAsync(2000)
    expect(fetchDetail).toHaveBeenCalledTimes(4)
    expect(onTerminal).toHaveBeenCalledWith(22, { status: 'succeeded' })
  })

  it('SEC_042 立即停止并回调 onTaskNotFound', async () => {
    const fetchDetail = vi
      .fn<(id: number) => Promise<FakeDetail>>()
      .mockRejectedValue({ code: 'SEC_042', message: '任务不存在' })
    const { poller, onTaskNotFound, onPollFailed } = setup(fetchDetail)

    poller.start(33)
    await vi.advanceTimersByTimeAsync(2000)
    expect(onTaskNotFound).toHaveBeenCalledWith(33)
    expect(onPollFailed).not.toHaveBeenCalled()
    expect(poller.taskId).toBeNull()
    await vi.advanceTimersByTimeAsync(4000)
    expect(fetchDetail).toHaveBeenCalledTimes(1)
  })

  it('同一 taskId 复用定时器不重复计时；despose/stop 清理定时器', async () => {
    const fetchDetail = vi.fn<(id: number) => Promise<FakeDetail>>().mockResolvedValue({ status: 'running' })
    const { poller } = setup(fetchDetail)

    poller.start(44)
    poller.start(44)
    await vi.advanceTimersByTimeAsync(2000)
    expect(fetchDetail).toHaveBeenCalledTimes(1)

    poller.dispose()
    expect(poller.taskId).toBeNull()
    await vi.advanceTimersByTimeAsync(6000)
    expect(fetchDetail).toHaveBeenCalledTimes(1)
  })
})
