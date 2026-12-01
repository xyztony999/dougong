/**
 * serviceStore 回归测试（Gate 2 W1 修复轮 2026-11-16——serviceStore 此前 0 用例）：
 * 覆盖 loadList 成败流（SVC_008 横幅清数据 I-01 / SVC_002 兜底文案 / 在途防抖）、
 * 参数联动（state 逗号拼接 query）、行级 inFlight 互斥、applySnapshot 直更 +
 * applyActiveStateRaw 三态防御收窄、Drawer 成败流与迟到响应守卫（关闭后到达不写入）、
 * resetView 清理。
 * v0.7 C3 服务日志（api-service-mgmt.md v1.2 D-11/D-12 + PageSpec 6.1 跟随纪律）：
 * 首次进入才请求 / 同一服务沿用已加载内容、跟随 2s 轮询启停与游标传递（nextCursor=null
 * 省略 afterCursor）、在途不重入、迟到响应按序号丢弃、document.hidden 暂停恢复、
 * 四类错误（SVC_009 服务端原因 / SVC_003 / AUTH_008 清空 / 网络保留内容）均停止跟随、
 * 档位切换保持跟随、停止条件（关闭抽屉 / 切换服务 / 页面卸载）配对清理监听。
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'

// http.ts 模块级 createDiscreteApi 依赖 DOM——以最小 ApiError 假体替换（store 仅用 instanceof + is()，file.test.ts 先例）
vi.mock('@/api/http', () => {
  class ApiError extends Error {
    readonly code: string
    readonly data: unknown
    constructor(code: string, message: string, data: unknown) {
      super(message)
      this.name = 'ApiError'
      this.code = code
      this.data = data
    }
    is(code: string): boolean {
      return this.code === code
    }
  }
  return { ApiError }
})

vi.mock('@/api/service', () => ({
  unitList: vi.fn(),
  unitDetail: vi.fn(),
  unitLogs: vi.fn()
}))

import { ApiError } from '@/api/http'
import { unitDetail, unitList, unitLogs } from '@/api/service'
import { LOG_FOLLOW_INTERVAL, routeLogError, useServiceStore } from '@/stores/service'
import type {
  ServiceLogEntry,
  ServiceUnitDetail,
  ServiceUnitItem,
  ServiceUnitListData,
  ServiceUnitLogsData
} from '@/types/service'

const mockUnitList = vi.mocked(unitList)
const mockUnitDetail = vi.mocked(unitDetail)
const mockUnitLogs = vi.mocked(unitLogs)

function makeItem(overrides: Partial<ServiceUnitItem> = {}): ServiceUnitItem {
  return {
    name: 'nginx.service',
    unitType: 'service',
    activeState: 'active',
    subState: 'running',
    enabledState: 'enabled',
    canOperate: true,
    canToggleAutostart: true,
    canViewLogs: true,
    ...overrides
  }
}

const LIST_DATA: ServiceUnitListData = {
  items: [
    makeItem({ name: 'nginx.service', activeState: 'active' }),
    makeItem({ name: 'ssh.service', activeState: 'inactive', subState: 'dead', enabledState: 'disabled' })
  ],
  total: 2,
  generatedAt: '2026-11-16T00:00:00Z'
}

const DETAIL: ServiceUnitDetail = {
  ...makeItem(),
  description: 'nginx web server',
  loadState: 'loaded'
}

/** 每次返回深拷贝：store 直存 items 引用且 applySnapshot 原地改写行，防跨用例污染共享 fixture */
function freshList(): ServiceUnitListData {
  return structuredClone(LIST_DATA)
}

/** 手动 flush 微任务队列（store 内 void 调用不返回 Promise；不依赖 setTimeout——假时钟下同样可用） */
async function flush(): Promise<void> {
  for (let i = 0; i < 20; i++) await Promise.resolve()
}

/** ---- v0.7 C3 日志页签 fixtures ---- */

function logEntry(cursor: string, ts = '2026-11-30T00:00:01Z', message = 'log line'): ServiceLogEntry {
  return { ts, message, cursor }
}

function logsData(overrides: Partial<ServiceUnitLogsData> = {}): ServiceUnitLogsData {
  return {
    name: 'nginx.service',
    lines: 200,
    entries: [],
    nextCursor: null,
    truncated: false,
    generatedAt: '2026-11-30T00:00:00Z',
    ...overrides
  }
}

/** node 环境无 document——以可控行为的假体替换（visibilitychange 监听由 store 配对注册） */
const docState = { hidden: false }

beforeEach(() => {
  setActivePinia(createPinia())
  // resetAllMocks（非 clearAllMocks）：mock*Once 队列一旦残留会串到后续用例的调用序
  vi.resetAllMocks()
  docState.hidden = false
  vi.stubGlobal('document', {
    get hidden(): boolean {
      return docState.hidden
    },
    addEventListener: vi.fn(),
    removeEventListener: vi.fn()
  })
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

/** 打开抽屉并等待 unitDetail 落位（日志页签的前置） */
async function openDetail(name = 'nginx.service'): Promise<ReturnType<typeof useServiceStore>> {
  mockUnitDetail.mockResolvedValueOnce({ ...DETAIL, name })
  const store = useServiceStore()
  store.openDrawer(name)
  await flush()
  return store
}

describe('serviceStore · loadList 加载流', () => {
  it('成功：units/total/generatedAt 落位、loading 复位、无横幅；空过滤 query 不带 state', async () => {
    mockUnitList.mockResolvedValueOnce(freshList())
    const store = useServiceStore()
    await store.loadList()

    expect(mockUnitList).toHaveBeenCalledWith({ state: undefined, search: '' })
    expect(store.units).toEqual(LIST_DATA.items)
    expect(store.total).toBe(2)
    expect(store.generatedAt).toBe('2026-11-16T00:00:00Z')
    expect(store.listLoading).toBe(false)
    expect(store.listUnavailable).toBe(false)
    expect(store.listBizError).toBeNull()
  })

  it('SVC_008：页面级横幅置位 + 既有数据清空（I-01 不显示过期数据）', async () => {
    mockUnitList.mockResolvedValueOnce(freshList())
    const store = useServiceStore()
    await store.loadList()
    expect(store.units).toHaveLength(2)

    mockUnitList.mockRejectedValueOnce(new ApiError('SVC_008', 'unavailable', null))
    await store.loadList()
    expect(store.listUnavailable).toBe(true)
    expect(store.units).toEqual([])
    expect(store.total).toBe(0)
    expect(store.generatedAt).toBeNull()
  })

  it('SVC_002：兜底文案置位（页面 watch 提示）、既有数据保留', async () => {
    mockUnitList.mockResolvedValueOnce(freshList())
    const store = useServiceStore()
    await store.loadList()

    mockUnitList.mockRejectedValueOnce(new ApiError('SVC_002', 'bad param', null))
    await store.loadList()
    expect(store.listBizError).toBe('参数非法')
    expect(store.units).toEqual(LIST_DATA.items)
    expect(store.listUnavailable).toBe(false)
  })

  it('在途防抖：listLoading 期间二次 loadList 早退，不重复请求', async () => {
    let resolveList!: (v: ServiceUnitListData) => void
    mockUnitList.mockReturnValueOnce(
      new Promise<ServiceUnitListData>((r) => {
        resolveList = r
      })
    )
    const store = useServiceStore()
    const first = store.loadList() // 同步段即置 listLoading=true
    void store.loadList() // 刷新按钮防抖：早退
    expect(mockUnitList).toHaveBeenCalledTimes(1)

    resolveList(freshList())
    await first
    expect(store.units).toEqual(LIST_DATA.items)
    expect(store.listLoading).toBe(false)
  })
})

describe('serviceStore · 参数联动（参数变更即触发 unitList，PageSpec 4.1）', () => {
  it('setStateFilter：多选逗号拼接为 state query 并重拉', async () => {
    mockUnitList.mockResolvedValue(freshList())
    const store = useServiceStore()
    store.setStateFilter(['active', 'failed'])
    await flush()
    expect(mockUnitList).toHaveBeenLastCalledWith({ state: 'active,failed', search: '' })
  })

  it('setSearch：搜索词更新并重拉', async () => {
    mockUnitList.mockResolvedValue(freshList())
    const store = useServiceStore()
    store.setSearch('nginx')
    await flush()
    expect(mockUnitList).toHaveBeenLastCalledWith({ state: undefined, search: 'nginx' })
  })
})

describe('serviceStore · 行级 inFlight 互斥（PageSpec 4.3）', () => {
  it('set/release 互斥且不同行互不影响', () => {
    const store = useServiceStore()
    store.setInFlight('nginx.service')
    expect(store.isInFlight('nginx.service')).toBe(true)
    expect(store.isInFlight('ssh.service')).toBe(false)

    store.releaseInFlight('nginx.service')
    expect(store.isInFlight('nginx.service')).toBe(false)
  })
})

describe('serviceStore · 动作成功快照直更（D-03 不整表重拉）', () => {
  it('applySnapshot：命中行三字段直更 + generatedAt 更新为响应时刻', async () => {
    mockUnitList.mockResolvedValueOnce(freshList())
    const store = useServiceStore()
    await store.loadList()

    store.applySnapshot({ name: 'nginx.service', activeState: 'inactive', subState: 'dead', enabledState: 'disabled' })
    const row = store.units.find((u) => u.name === 'nginx.service')
    expect(row?.activeState).toBe('inactive')
    expect(row?.subState).toBe('dead')
    expect(row?.enabledState).toBe('disabled')
    expect(store.generatedAt).not.toBe('2026-11-16T00:00:00Z')
    expect(Number.isNaN(Date.parse(store.generatedAt ?? ''))).toBe(false)
    expect(mockUnitList).toHaveBeenCalledTimes(1) // 未重拉
  })

  it('applySnapshot：未命中行数据不动、generatedAt 仍更新', async () => {
    mockUnitList.mockResolvedValueOnce(freshList())
    const store = useServiceStore()
    await store.loadList()

    store.applySnapshot({ name: 'ghost.service', activeState: 'active' })
    expect(store.units).toHaveLength(2)
    expect(store.units.map((u) => u.name)).toEqual(['nginx.service', 'ssh.service'])
    expect(store.generatedAt).not.toBe('2026-11-16T00:00:00Z')
  })

  it('applyActiveStateRaw：非三态（如 activating）拒绝直更（防御收窄），三态生效', async () => {
    mockUnitList.mockResolvedValueOnce(freshList())
    const store = useServiceStore()
    await store.loadList()

    store.applyActiveStateRaw('nginx.service', 'activating')
    expect(store.units.find((u) => u.name === 'nginx.service')?.activeState).toBe('active')

    store.applyActiveStateRaw('nginx.service', 'failed')
    expect(store.units.find((u) => u.name === 'nginx.service')?.activeState).toBe('failed')
  })

  it('markListUnavailable：动作路径 SVC_008 归一为横幅 + 清数据（I-01）', async () => {
    mockUnitList.mockResolvedValueOnce(freshList())
    const store = useServiceStore()
    await store.loadList()

    store.markListUnavailable()
    expect(store.listUnavailable).toBe(true)
    expect(store.units).toEqual([])
    expect(store.generatedAt).toBeNull()
  })
})

describe('serviceStore · 属性 Drawer（打开时刻快照，不自动刷新）', () => {
  it('openDrawer 成功：drawerOpen/drawerName 置位、unitDetail 落位', async () => {
    mockUnitDetail.mockResolvedValueOnce(DETAIL)
    const store = useServiceStore()
    store.openDrawer('nginx.service')
    expect(store.drawerOpen).toBe(true)
    expect(store.drawerName).toBe('nginx.service')
    await flush()
    expect(store.unitDetail).toEqual(DETAIL)
    expect(store.detailLoading).toBe(false)
    expect(store.detailError).toBeNull()
  })

  it('SVC_003 → notfound；SVC_008 → unavailable；unitDetail 保持 null', async () => {
    const store = useServiceStore()
    mockUnitDetail.mockRejectedValueOnce(new ApiError('SVC_003', 'gone', null))
    store.openDrawer('gone.service')
    await flush()
    expect(store.detailError).toBe('notfound')
    expect(store.unitDetail).toBeNull()

    mockUnitDetail.mockRejectedValueOnce(new ApiError('SVC_008', 'unavailable', null))
    store.openDrawer('nginx.service')
    await flush()
    expect(store.detailError).toBe('unavailable')
    expect(store.unitDetail).toBeNull()
  })

  it('迟到响应守卫：关闭 Drawer 后到达的响应不写入（drawerOpen 检查）', async () => {
    let resolveDetail!: (v: ServiceUnitDetail) => void
    mockUnitDetail.mockReturnValueOnce(
      new Promise<ServiceUnitDetail>((r) => {
        resolveDetail = r
      })
    )
    const store = useServiceStore()
    store.openDrawer('nginx.service')
    store.closeDrawer()
    resolveDetail(DETAIL)
    await flush()
    expect(store.unitDetail).toBeNull()
    expect(store.drawerOpen).toBe(false)
  })

  it('refreshDetail：按当前 drawerName 重拉', async () => {
    mockUnitDetail.mockResolvedValue(DETAIL)
    const store = useServiceStore()
    store.openDrawer('nginx.service')
    await flush()
    store.refreshDetail()
    await flush()
    expect(mockUnitDetail).toHaveBeenCalledTimes(2)
    expect(mockUnitDetail).toHaveBeenLastCalledWith('nginx.service')
  })

  it('resetView：页面卸载清理 Drawer 与 inFlight 态', async () => {
    mockUnitDetail.mockResolvedValue(DETAIL)
    const store = useServiceStore()
    store.setInFlight('nginx.service')
    store.openDrawer('nginx.service')
    await flush()

    store.resetView()
    expect(store.drawerOpen).toBe(false)
    expect(store.drawerName).toBeNull()
    expect(store.unitDetail).toBeNull()
    expect(store.detailError).toBeNull()
    expect(store.detailLoading).toBe(false)
    expect(store.isInFlight('nginx.service')).toBe(false)
  })
})

describe('serviceStore · 日志页签打开（v0.7 C3：首次进入才请求，同一服务沿用已加载内容）', () => {
  it('首次切到日志页签：lines=200 不带 afterCursor（尾部读取，实现约定 ③）', async () => {
    mockUnitLogs.mockResolvedValueOnce(
      logsData({ entries: [logEntry('c1'), logEntry('c2')], nextCursor: 'c2' })
    )
    const store = await openDetail()
    store.onLogTabOpened()
    await flush()
    expect(mockUnitLogs).toHaveBeenCalledTimes(1)
    expect(mockUnitLogs).toHaveBeenCalledWith('nginx.service', {
      lines: 200,
      afterCursor: undefined
    })
    expect(store.logRows.map((r) => r.key)).toEqual(['c1', 'c2'])
    expect(store.logNextCursor).toBe('c2')
    expect(store.logLoadedFor).toBe('nginx.service')
    expect(store.logLoading).toBe(false)
  })

  it('同一服务再次进入：沿用已加载内容，不重复拉取', async () => {
    mockUnitLogs.mockResolvedValueOnce(logsData({ entries: [logEntry('c1')], nextCursor: 'c1' }))
    const store = await openDetail()
    store.onLogTabOpened()
    await flush()
    store.onLogTabOpened()
    await flush()
    expect(mockUnitLogs).toHaveBeenCalledTimes(1)
    expect(store.logRows).toHaveLength(1)
  })

  it('打开另一个服务：内容与读取位置重置、跟随停止，再次进入按新服务拉取', async () => {
    mockUnitLogs
      .mockResolvedValueOnce(logsData({ entries: [logEntry('c1')], nextCursor: 'c1' })) // 初次加载
      .mockResolvedValue(logsData({ entries: [logEntry('c2')], nextCursor: 'c2' })) // 跟随续取
    const store = await openDetail()
    store.onLogTabOpened()
    await flush()
    store.setLogFollowing(true) // 立即续取一次（消费第二个 mock）
    await flush()
    expect(store.logFollowing).toBe(true)

    mockUnitDetail.mockResolvedValueOnce({ ...DETAIL, name: 'ssh.service' })
    store.openDrawer('ssh.service')
    await flush()
    expect(store.logFollowing).toBe(false)
    expect(store.logRows).toEqual([])
    expect(store.logLoadedFor).toBeNull()

    mockUnitLogs.mockResolvedValueOnce(
      logsData({ name: 'ssh.service', entries: [logEntry('s1')], nextCursor: 's1' })
    )
    store.onLogTabOpened()
    await flush()
    expect(mockUnitLogs).toHaveBeenLastCalledWith('ssh.service', {
      lines: 200,
      afterCursor: undefined
    })
    expect(store.logRows.map((r) => r.key)).toEqual(['s1'])
  })
})

describe('serviceStore · 实时跟随（2s 轮询续读，api D-11 + PageSpec 6.1 跟随纪律）', () => {
  it('开启跟随：立即续取一次并携带 afterCursor=nextCursor，其后每 2s 一次', async () => {
    vi.useFakeTimers()
    mockUnitLogs
      .mockResolvedValueOnce(logsData({ entries: [logEntry('c1')], nextCursor: 'c1' })) // 首次进入
      .mockResolvedValueOnce(logsData({ entries: [logEntry('c2')], nextCursor: 'c2' })) // 开启跟随
      .mockResolvedValueOnce(logsData({ entries: [logEntry('c3')], nextCursor: 'c3' })) // 2s 节拍
      .mockResolvedValue(logsData({ entries: [], nextCursor: 'c3' })) // 持续返回空增量
    const store = await openDetail()
    store.onLogTabOpened()
    await flush()
    expect(mockUnitLogs).toHaveBeenCalledTimes(1)

    store.setLogFollowing(true)
    await flush() // 开启立即续取一次
    expect(mockUnitLogs).toHaveBeenCalledTimes(2)
    expect(mockUnitLogs).toHaveBeenLastCalledWith('nginx.service', {
      lines: 200,
      afterCursor: 'c1' // 游标传递：上次响应 nextCursor 原样携带
    })
    expect(store.logRows.map((r) => r.key)).toEqual(['c1', 'c2'])
    expect(store.logFollowing).toBe(true)
    expect(document.addEventListener).toHaveBeenCalledWith('visibilitychange', expect.any(Function))

    await vi.advanceTimersByTimeAsync(2000) // 2s 节拍
    expect(mockUnitLogs).toHaveBeenCalledTimes(3)
    expect(mockUnitLogs).toHaveBeenLastCalledWith('nginx.service', {
      lines: 200,
      afterCursor: 'c2'
    })
    await vi.advanceTimersByTimeAsync(1999)
    expect(mockUnitLogs).toHaveBeenCalledTimes(3) // 不足 2s 不发
    await vi.advanceTimersByTimeAsync(1)
    expect(mockUnitLogs).toHaveBeenCalledTimes(4)
    await vi.advanceTimersByTimeAsync(60000) // 持续以 2s 节拍轮询（60s = 30 轮）
    expect(mockUnitLogs).toHaveBeenCalledTimes(34)
  })

  it('nextCursor=null（尾部读取无条目）时续取省略 afterCursor（实现约定 ③）', async () => {
    vi.useFakeTimers()
    mockUnitLogs
      .mockResolvedValueOnce(logsData({ entries: [], nextCursor: null })) // 首次进入无条目
      .mockResolvedValueOnce(logsData({ entries: [logEntry('c1')], nextCursor: 'c1' })) // 开启跟随
      .mockResolvedValue(logsData({ entries: [], nextCursor: 'c1' }))
    const store = await openDetail()
    store.onLogTabOpened()
    await flush()
    store.setLogFollowing(true)
    await flush()
    expect(mockUnitLogs).toHaveBeenLastCalledWith('nginx.service', {
      lines: 200,
      afterCursor: undefined // null → 省略，退化为尾部读取重建基线
    })
    await vi.advanceTimersByTimeAsync(4000) // 两轮节拍
    expect(mockUnitLogs).toHaveBeenCalledTimes(4)
  })

  it('请求在途不重入（上一轮未返回跳过本轮）；迟到响应按序号丢弃', async () => {
    vi.useFakeTimers()
    let pendingResolve!: (v: ServiceUnitLogsData) => void
    mockUnitLogs
      .mockResolvedValueOnce(logsData({ entries: [logEntry('c1')], nextCursor: 'c1' })) // 首次进入
      .mockImplementationOnce(
        () =>
          new Promise<ServiceUnitLogsData>((resolve) => {
            pendingResolve = resolve
          })
      ) // 开启跟随的立即续取：保持在途
    const store = await openDetail()
    store.onLogTabOpened()
    await flush()

    store.setLogFollowing(true)
    await flush()
    expect(mockUnitLogs).toHaveBeenCalledTimes(2)
    await vi.advanceTimersByTimeAsync(4000) // 在途期间两轮节拍均跳过
    expect(mockUnitLogs).toHaveBeenCalledTimes(2)

    // 在途期间用户重新加载（新序号）：在途响应到达后被丢弃，行以重载结果为准
    mockUnitLogs.mockResolvedValueOnce(logsData({ entries: [logEntry('r1')], nextCursor: 'r1' }))
    store.reloadLogs()
    await flush()
    pendingResolve(logsData({ entries: [logEntry('stale')], nextCursor: 'stale' }))
    await flush()
    expect(store.logRows.map((r) => r.key)).toEqual(['r1'])
    expect(store.logNextCursor).toBe('r1')
  })

  it('关闭跟随：定时器清除、内容保留、监听解绑', async () => {
    vi.useFakeTimers()
    mockUnitLogs
      .mockResolvedValueOnce(logsData({ entries: [logEntry('c1')], nextCursor: 'c1' }))
      .mockResolvedValue(logsData({ entries: [], nextCursor: 'c1' }))
    const store = await openDetail()
    store.onLogTabOpened()
    await flush()
    store.setLogFollowing(true)
    await flush()

    store.setLogFollowing(false)
    expect(store.logFollowing).toBe(false)
    expect(store.logRows.map((r) => r.key)).toEqual(['c1']) // 内容保留
    expect(document.removeEventListener).toHaveBeenCalledWith(
      'visibilitychange',
      expect.any(Function)
    )
    const after = mockUnitLogs.mock.calls.length
    await vi.advanceTimersByTimeAsync(6000)
    expect(mockUnitLogs.mock.calls.length).toBe(after) // 定时器已停
  })

  it('document.hidden 暂停续取；恢复可见立即续取一次并重启节拍', async () => {
    vi.useFakeTimers()
    mockUnitLogs
      .mockResolvedValueOnce(logsData({ entries: [logEntry('c1')], nextCursor: 'c1' }))
      .mockResolvedValue(logsData({ entries: [], nextCursor: 'c1' }))
    const store = await openDetail()
    store.onLogTabOpened()
    await flush()
    store.setLogFollowing(true)
    await flush()
    expect(document.addEventListener).toHaveBeenCalledTimes(1)
    const handler = vi.mocked(document.addEventListener).mock.calls[0]?.[1] as () => void

    docState.hidden = true
    handler()
    const after = mockUnitLogs.mock.calls.length
    await vi.advanceTimersByTimeAsync(6000)
    expect(mockUnitLogs.mock.calls.length).toBe(after) // 后台标签页不请求

    docState.hidden = false
    handler() // 恢复可见立即续取一次
    await flush()
    expect(mockUnitLogs.mock.calls.length).toBe(after + 1)
    await vi.advanceTimersByTimeAsync(2000)
    expect(mockUnitLogs.mock.calls.length).toBe(after + 2) // 节拍重启
  })

  it('档位切换：重新加载最近 N 行（读取位置重置），跟随保持并从新读取位置继续', async () => {
    vi.useFakeTimers()
    mockUnitLogs
      .mockResolvedValueOnce(
        logsData({ entries: [logEntry('c1'), logEntry('c2')], nextCursor: 'c2' })
      ) // 首次进入
      .mockResolvedValueOnce(logsData({ entries: [], nextCursor: 'c2' })) // 开启跟随（无增量）
      .mockResolvedValueOnce(logsData({ lines: 500, entries: [logEntry('n1')], nextCursor: 'n1' })) // 档位切换重载
      .mockResolvedValue(logsData({ entries: [], nextCursor: 'n1' }))
    const store = await openDetail()
    store.onLogTabOpened()
    await flush()
    store.setLogFollowing(true)
    await flush()

    store.setLogLines(500)
    expect(store.logLines).toBe(500)
    await flush()
    expect(mockUnitLogs).toHaveBeenLastCalledWith('nginx.service', {
      lines: 500,
      afterCursor: undefined // 重新加载为尾部读取
    })
    expect(store.logRows.map((r) => r.key)).toEqual(['n1']) // 已追加内容被替换
    expect(store.logFollowing).toBe(true) // 跟随状态保持
    await vi.advanceTimersByTimeAsync(2000)
    expect(mockUnitLogs).toHaveBeenLastCalledWith('nginx.service', {
      lines: 500,
      afterCursor: 'n1'
    })
  })

  it('页面卸载 resetView：跟随与日志态全部清理，同服务重进亦重新拉取', async () => {
    mockUnitLogs.mockResolvedValueOnce(logsData({ entries: [logEntry('c1')], nextCursor: 'c1' }))
    const store = await openDetail()
    store.onLogTabOpened()
    await flush()

    store.resetView()
    expect(store.logFollowing).toBe(false)
    expect(store.logRows).toEqual([])
    expect(store.logLoadedFor).toBeNull()
    expect(store.logLines).toBe(200)
    expect(store.drawerOpen).toBe(false)
  })
})

describe('serviceStore · 日志读取失败分流（PageSpec 6.1 续取失败行 + v1.2 续取被拒）', () => {
  /**
   * 公共前置（伪时钟，避免真实 2s 定时器在用例中途触发）：内容已加载、跟随已开启
   * （开启跟随的立即续取已成功返回），错误经下一轮节拍的续取触发。
   */
  async function loadAndFollow(): Promise<ReturnType<typeof useServiceStore>> {
    vi.useFakeTimers()
    const store = await openDetail()
    mockUnitLogs.mockResolvedValueOnce(logsData({ entries: [logEntry('c1')], nextCursor: 'c1' }))
    store.onLogTabOpened()
    await flush()
    mockUnitLogs.mockResolvedValueOnce(logsData({ entries: [logEntry('c2')], nextCursor: 'c2' }))
    store.setLogFollowing(true) // 立即续取（成功）
    await flush()
    return store
  }

  /** 伪时钟推进一轮节拍（触发下一次续取） */
  async function followTick(): Promise<void> {
    await vi.advanceTimersByTimeAsync(LOG_FOLLOW_INTERVAL)
  }

  it('SVC_009：停止跟随、开关回弹到关、页签内提示取服务端 data.reason（实现约定 ①）', async () => {
    const store = await loadAndFollow()
    mockUnitLogs.mockRejectedValueOnce(
      new ApiError('SVC_009', '日志读取失败', { reason: '没有权限读取这个服务的日志' })
    )
    await followTick() // 续取失败
    expect(store.logFollowing).toBe(false)
    expect(store.logError).toBe('unavailable')
    expect(store.logErrorReason).toBe('没有权限读取这个服务的日志')
    expect(store.logRows.map((r) => r.key)).toEqual(['c1', 'c2']) // 保留已加载内容
  })

  it('SVC_009 无 data.reason：回退包络 message；成功重载后错误态清除', async () => {
    const store = await loadAndFollow()
    mockUnitLogs.mockRejectedValueOnce(new ApiError('SVC_009', '读取日志时出现意外错误', null))
    await followTick()
    expect(store.logError).toBe('unavailable')
    expect(store.logErrorReason).toBe('读取日志时出现意外错误')

    mockUnitLogs.mockResolvedValueOnce(logsData({ entries: [logEntry('c3')], nextCursor: 'c3' }))
    store.reloadLogs() // 「重新加载」按钮：恢复入口
    await flush()
    expect(store.logError).toBeNull()
    expect(store.logErrorReason).toBeNull()
    expect(store.logRows.map((r) => r.key)).toEqual(['c3'])
  })

  it('SVC_003：服务已不存在 → notfound 并停止跟随', async () => {
    const store = await loadAndFollow()
    mockUnitLogs.mockRejectedValueOnce(new ApiError('SVC_003', 'gone', null))
    await followTick()
    expect(store.logError).toBe('notfound')
    expect(store.logFollowing).toBe(false)
  })

  it('AUTH_008 续取被拒（v1.2）：停止跟随、清空已加载内容、forbidden 态', async () => {
    const store = await loadAndFollow()
    mockUnitLogs.mockRejectedValueOnce(
      new ApiError('AUTH_008', '权限不足', { reason: 'app_log_admin_only' })
    )
    await followTick() // 跟随的每次续取独立鉴权（D-12）
    expect(store.logError).toBe('forbidden')
    expect(store.logFollowing).toBe(false)
    expect(store.logRows).toEqual([]) // 日志区已加载内容清空
  })

  it('网络中断：保留已加载内容、network 态提示重试、跟随停止（开关回弹到关）', async () => {
    const store = await loadAndFollow()
    mockUnitLogs.mockRejectedValueOnce(
      new ApiError('NETWORK_ERROR', '网络请求失败，请检查面板服务是否可达', null)
    )
    await followTick()
    expect(store.logError).toBe('network')
    expect(store.logFollowing).toBe(false)
    expect(store.logRows.map((r) => r.key)).toEqual(['c1', 'c2'])
  })

  it('routeLogError 纯决策：非 ApiError 同网络中断；AUTH_008 → forbidden；SVC_009 服务端原因收窄', () => {
    expect(routeLogError(new Error('boom'))).toEqual({ kind: 'network', reason: null })
    expect(routeLogError(new ApiError('AUTH_008', '权限不足', null))).toEqual({
      kind: 'forbidden',
      reason: null
    })
    expect(routeLogError(new ApiError('SVC_003', 'gone', null))).toEqual({
      kind: 'notfound',
      reason: null
    })
    expect(
      routeLogError(new ApiError('SVC_009', 'fallback', { reason: '读取日志超时，请稍后重试' }))
    ).toEqual({ kind: 'unavailable', reason: '读取日志超时，请稍后重试' })
    // data.reason 非字符串（契约外形态）→ 回退包络 message
    expect(routeLogError(new ApiError('SVC_009', 'fallback', { reason: 42 }))).toEqual({
      kind: 'unavailable',
      reason: 'fallback'
    })
  })
})
