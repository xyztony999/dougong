/**
 * monitorStore 趋势参数投影测试（v0.8.1 B1，api-monitoring v1.5 / PageSpec 6.2）：
 * device 仅 disk / network 维度携带、from / to 仅 last_custom 携带；切到自定义但未选全范围不发请求；
 * setTrendRange 预检（未选全 / 起止倒置 → false 且不写入）；切换维度设备重置；loadRetention 成败语义。
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { historyRetention, metricsHistory } from '@/api/monitoring'
import { useMonitorStore } from '@/stores/monitoring'
import type { HistoryRetentionData } from '@/types/monitoring'

vi.mock('@/api/monitoring', () => ({
  metricsSnapshot: vi.fn(),
  metricsHistory: vi.fn(),
  systemInfo: vi.fn(),
  getMonitorLayout: vi.fn(),
  saveMonitorLayout: vi.fn(),
  historyRetention: vi.fn()
}))

const mockHistory = vi.mocked(metricsHistory)
const mockRetention = vi.mocked(historyRetention)

const RETENTION: HistoryRetentionData = {
  retentionDays: 30,
  earliestTs: '2026-12-01T00:00:00.000Z',
  dataBytes: 123456,
  devices: { disk: ['sda', 'sdb'], net: ['eth0', 'eth1'] },
  lastCleanupAt: null,
  lastCleanupInfo: null,
  updatedAt: null
}

type HistoryData = Awaited<ReturnType<typeof metricsHistory>>
const emptyHistory = (over: Partial<HistoryData> = {}): HistoryData => ({
  window: 'last_1h',
  dimension: 'cpu',
  scope: 'total',
  startTime: null,
  partial: false,
  series: [],
  ...over
})

/** 等待所有已受理的 loadTrend / loadRetention 异步落定（mockResolvedValue + await + finally） */
async function flush(): Promise<void> {
  await new Promise((resolve) => setTimeout(resolve, 0))
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  mockHistory.mockResolvedValue({
    window: 'last_1h',
    dimension: 'cpu',
    scope: 'total',
    startTime: null,
    partial: false,
    series: []
  })
  mockRetention.mockResolvedValue(RETENTION)
})

describe('趋势查询参数投影（api v1.5 D-04 / D-11 / D-12）', () => {
  it('cpu 维度：携带 scope，不带 device / from / to', async () => {
    const store = useMonitorStore()
    await store.loadTrend()
    expect(mockHistory).toHaveBeenCalledTimes(1)
    const q = mockHistory.mock.calls[0][0]
    expect(q.window).toBe('last_1h')
    expect(q.dimension).toBe('cpu')
    expect(q.scope).toBe('total')
    expect(q.device).toBeUndefined()
    expect(q.from).toBeUndefined()
    expect(q.to).toBeUndefined()
  })

  it('切到 disk 维度：scope 重置为 total、设备为空，请求不带 device', async () => {
    const store = useMonitorStore()
    store.setTrendScope('per_core')
    store.setTrendDimension('disk')
    await flush()
    expect(store.trendParams.scope).toBe('total')
    expect(store.trendParams.device).toBeNull()
    const q = mockHistory.mock.calls[mockHistory.mock.calls.length - 1][0]
    expect(q.dimension).toBe('disk')
    expect(q.device).toBeUndefined()
  })

  it('选设备后请求携带 device；切到 network 时设备重置', async () => {
    const store = useMonitorStore()
    store.setTrendDimension('disk')
    await flush()
    store.setTrendDevice('sdb')
    await flush()
    expect(mockHistory.mock.calls[mockHistory.mock.calls.length - 1][0].device).toBe('sdb')
    store.setTrendDimension('network')
    await flush()
    expect(store.trendParams.device).toBeNull()
    expect(mockHistory.mock.calls[mockHistory.mock.calls.length - 1][0].device).toBeUndefined()
    // 清空设备 = 合计口径，仍触发一次拉取
    store.setTrendDevice('eth1')
    await flush()
    store.setTrendDevice(null)
    await flush()
    expect(mockHistory.mock.calls[mockHistory.mock.calls.length - 1][0].device).toBeUndefined()
  })
  it('进行中再次切参：只补拉一次并以最新参数为准，过期响应丢弃（快速连改不丢最后一次选择）', async () => {
    const store = useMonitorStore()
    // 手动控制首个请求的落定时刻
    let resolveFirst: (v: HistoryData) => void = () => undefined
    mockHistory.mockImplementationOnce(
      () =>
        new Promise<HistoryData>((resolve) => {
          resolveFirst = resolve
        })
    )
    mockHistory.mockResolvedValue(
      emptyHistory({
        dimension: 'disk',
        device: 'sdb',
        series: [{ key: 'read', label: '读', unit: 'bytes', points: [] }]
      })
    )
    store.setTrendDimension('disk')
    store.setTrendDevice('sdb')
    store.setTrendDevice('sda')
    await flush()
    // 首个请求（disk 合计）仍在进行：未发第二个请求
    expect(mockHistory).toHaveBeenCalledTimes(1)
    expect(store.trendLoading).toBe(true)
    resolveFirst(emptyHistory({ dimension: 'disk' }))
    await flush()
    // 过期响应（device 为空）被丢弃 → 以最新参数补拉一次（device=sda）
    expect(mockHistory).toHaveBeenCalledTimes(2)
    expect(mockHistory.mock.calls[1][0].device).toBe('sda')
    expect(store.trendParams.device).toBe('sda')
    expect(store.trendData?.series).toHaveLength(1)
    expect(store.trendLoading).toBe(false)
  })

  it('「刷新」按钮：进行中不重复发请求（loading 防抖，PageSpec 6.2）', async () => {
    const store = useMonitorStore()
    let release: () => void = () => undefined
    mockHistory.mockImplementationOnce(
      () =>
        new Promise<HistoryData>((resolve) => {
          release = () => resolve(emptyHistory())
        })
    )
    void store.loadTrend()
    await flush()
    await store.loadTrend()
    expect(mockHistory).toHaveBeenCalledTimes(1)
    release()
    await flush()
    expect(store.trendLoading).toBe(false)
    await store.loadTrend()
    expect(mockHistory).toHaveBeenCalledTimes(2)
  })
})

describe('自定义窗口（window=last_custom）', () => {
  it('切到自定义但尚未选全范围：不发请求', async () => {
    const store = useMonitorStore()
    store.setTrendWindow('last_custom')
    await flush()
    expect(store.trendParams.window).toBe('last_custom')
    expect(mockHistory).not.toHaveBeenCalled()
  })

  it('setTrendRange：未选全 / 起止倒置 → false，不写入不发请求', async () => {
    const store = useMonitorStore()
    store.setTrendWindow('last_custom')
    expect(store.setTrendRange(undefined, undefined)).toBe(false)
    expect(store.setTrendRange('2026-12-21T00:00:00.000Z', '')).toBe(false)
    expect(
      store.setTrendRange('2026-12-21T02:00:00.000Z', '2026-12-21T01:00:00.000Z')
    ).toBe(false)
    await flush()
    expect(store.trendParams.from).toBeUndefined()
    expect(store.trendParams.to).toBeUndefined()
    expect(mockHistory).not.toHaveBeenCalled()
  })

  it('setTrendRange 合法：写入参数并以 from / to 拉取（不带 scope 之外的 device）', async () => {
    const store = useMonitorStore()
    store.setTrendWindow('last_custom')
    expect(store.setTrendRange('2026-12-20T00:00:00.000Z', '2026-12-21T00:00:00.000Z')).toBe(true)
    await flush()
    expect(store.trendParams.from).toBe('2026-12-20T00:00:00.000Z')
    expect(store.trendParams.to).toBe('2026-12-21T00:00:00.000Z')
    expect(mockHistory).toHaveBeenCalledTimes(1)
    const q = mockHistory.mock.calls[0][0]
    expect(q.window).toBe('last_custom')
    expect(q.from).toBe('2026-12-20T00:00:00.000Z')
    expect(q.to).toBe('2026-12-21T00:00:00.000Z')
  })

  it('已选范围后再切回固定窗口：from / to 不再携带', async () => {
    const store = useMonitorStore()
    store.setTrendRange('2026-12-20T00:00:00.000Z', '2026-12-21T00:00:00.000Z')
    await flush()
    store.setTrendWindow('last_7d')
    await flush()
    const q = mockHistory.mock.calls[mockHistory.mock.calls.length - 1][0]
    expect(q.window).toBe('last_7d')
    expect(q.from).toBeUndefined()
    expect(q.to).toBeUndefined()
  })
})

describe('历史保留设置（loadRetention，api D-13）', () => {
  it('成功写入 retention（保留天数与 devices 设备清单）', async () => {
    const store = useMonitorStore()
    await store.loadRetention()
    expect(store.retention).toEqual(RETENTION)
    expect(store.retentionLoading).toBe(false)
  })

  it('失败保留上次值并复位 loading；成功前 loading=true 防重入', async () => {
    const store = useMonitorStore()
    await store.loadRetention()
    mockRetention.mockRejectedValueOnce(new Error('NETWORK_ERROR'))
    await store.loadRetention()
    expect(store.retention).toEqual(RETENTION)
    expect(store.retentionLoading).toBe(false)
    mockRetention.mockImplementationOnce(async () => {
      expect(store.retentionLoading).toBe(true)
      return RETENTION
    })
    await store.loadRetention()
    expect(mockRetention).toHaveBeenCalledTimes(3)
  })
})
