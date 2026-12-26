/**
 * migrationStore 测试（PageSpec migration 第 1 节 / 第 2 节刷新纪律 / D4-3）：
 * 预览/项详情/任务列表/标准版候选与预检/清理预览的成败流与 MIG_023 页级留痕；
 * 在途状态单一来源（inFlightTaskId + 2s 轮询共用句柄）；终态即停、终态跃迁递增 refreshEpoch
 * 并重拉任务列表（沿用上次筛选）；关闭 Drawer / stopPoll 清理定时器；回滚入口派生；
 * 清理恢复前一次性取详情不干扰 Drawer 观测。
 */
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { MigrationTaskDetail, MigrationTaskListData, MigrationTaskSummary } from '@/types/migration'

type ApiMock = Record<string, ReturnType<typeof vi.fn>>

function taskSummary(over: Partial<MigrationTaskSummary> = {}): MigrationTaskSummary {
  return {
    id: 9,
    action: 'apply',
    status: 'running',
    source: 'web',
    requestedBy: 'admin',
    createdAt: '2026-12-25T08:00:00Z',
    startedAt: '2026-12-25T08:00:01Z',
    finishedAt: null,
    itemCount: 2,
    succeededCount: 0,
    failedCount: 0,
    skippedCount: 0,
    manualCount: 0,
    relatedTaskId: null,
    targetService: null,
    error: null,
    followUpTaskId: null,
    followUpDone: false,
    rollbackable: false,
    ...over
  }
}

function taskDetail(over: Partial<MigrationTaskDetail> = {}): MigrationTaskDetail {
  return {
    ...taskSummary(),
    failedStage: null,
    outputTail: '',
    items: [],
    itemResults: [],
    snapshot: null,
    cleanupManifest: null,
    ...over
  }
}

function emptyTaskList(over: Partial<MigrationTaskListData> = {}): MigrationTaskListData {
  return {
    items: [],
    total: 0,
    page: 1,
    pageSize: 20,
    inFlightTaskId: null,
    generatedAt: '2026-12-25T08:00:05Z',
    ...over
  }
}

/** 挂载 store（mock 全部 api 函数；返回同模块实例的 ApiError 以便构造业务错误） */
async function loadStore(api: Partial<ApiMock>): Promise<{
  store: ReturnType<typeof import('../migration').useMigrationStore>
  ApiError: typeof import('@/api/http').ApiError
  api: ApiMock
}> {
  const full: ApiMock = {
    migrationPreviewList: vi.fn(),
    migrationPreviewDetail: vi.fn(),
    migrationTaskApply: vi.fn(),
    migrationTaskList: vi.fn(),
    migrationTaskDetail: vi.fn(),
    migrationTaskRollback: vi.fn(),
    migrationSwitchList: vi.fn(),
    migrationSwitchPreview: vi.fn(),
    migrationSwitchApply: vi.fn(),
    migrationSwitchRollback: vi.fn(),
    migrationCleanupPreview: vi.fn(),
    migrationCleanupApply: vi.fn(),
    migrationCleanupRestore: vi.fn(),
    ...api
  }
  vi.doMock('@/api/migration', () => full)
  vi.resetModules()
  const { useMigrationStore } = await import('../migration')
  const { ApiError } = await import('@/api/http')
  return { store: useMigrationStore(), ApiError, api: full }
}

beforeEach(() => {
  setActivePinia(createPinia())
})

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

const previewPayload = {
  sourceState: 'present',
  source: {
    panelPath: '/www/server/panel',
    panelVersion: '8.x',
    panelRunning: true,
    metadataRead: true,
    metadataNote: null
  },
  summary: { total: 2, migratable: 1, manual: 1, unmigratable: 0, processed: 0 },
  items: [
    {
      itemId: 'site_cert:site:a',
      category: 'site_cert',
      kind: 'site',
      name: 'a.example.com',
      sourcePath: null,
      version: null,
      summary: '摘要',
      feasibility: 'migratable',
      risk: null,
      reason: null,
      guidance: null,
      processed: false,
      suggestedOrder: 20,
      credentialReady: null,
      detail: {}
    }
  ],
  snapshots: { count: 1, keep: 3, pruneNeeded: false },
  runningTaskId: null,
  scannedAt: '2026-12-25T08:00:00Z'
}

describe('预览与项详情', () => {
  it('loadPreview 成功流：previewData/runningTaskId 投影、透传筛选 query、清错误', async () => {
    const migrationPreviewList = vi.fn().mockResolvedValue(previewPayload)
    const { store, api } = await loadStore({ migrationPreviewList })
    await store.loadPreview({ category: 'site_cert', processed: false })
    expect(migrationPreviewList).toHaveBeenCalledWith({
      category: 'site_cert',
      feasibility: undefined,
      processed: false
    })
    expect(store.previewData?.summary.total).toBe(2)
    expect(store.runningTaskId).toBeNull()
    expect(store.previewError).toBeNull()
    expect(store.previewLoading).toBe(false)
    expect(api.migrationPreviewList).toHaveBeenCalledTimes(1)
  })

  it('loadPreview MIG_023：登记页级平台不支持（含 reason）与 previewError；成功重试后清除', async () => {
    const migrationPreviewList = vi.fn()
    const { store, ApiError, api } = await loadStore({ migrationPreviewList })
    api.migrationPreviewList.mockRejectedValueOnce(
      new ApiError('MIG_023', '当前环境不支持迁移', { reason: '仅支持 Linux 与 systemd' })
    )
    await store.loadPreview()
    expect(store.platformUnsupported).toBe(true)
    expect(store.platformReason).toBe('仅支持 Linux 与 systemd')
    expect(store.previewError).toEqual({
      code: 'MIG_023',
      message: '当前环境不支持迁移',
      reason: '仅支持 Linux 与 systemd'
    })

    api.migrationPreviewList.mockResolvedValueOnce(previewPayload)
    await store.loadPreview()
    expect(store.platformUnsupported).toBe(false)
    expect(store.platformReason).toBeNull()
    expect(store.previewError).toBeNull()
  })

  it('loadPreview 其他失败：previewError 留痕（非 023 不置平台标记）', async () => {
    const migrationPreviewList = vi.fn().mockRejectedValue(new Error('boom'))
    const { store } = await loadStore({ migrationPreviewList })
    await store.loadPreview()
    expect(store.previewError?.code).toBe('NETWORK_ERROR')
    expect(store.platformUnsupported).toBe(false)
    expect(store.previewLoading).toBe(false)
  })

  it('loadPreviewDetail 成功 / MIG_002 失败留痕 / clearItemDetail', async () => {
    const migrationPreviewDetail = vi
      .fn()
      .mockResolvedValueOnce({
        item: previewPayload.items[0],
        runningTaskId: null,
        scannedAt: '2026-12-25T08:00:00Z'
      })
    const { store, ApiError, api } = await loadStore({ migrationPreviewDetail })
    await store.loadPreviewDetail('site_cert:site:a')
    expect(store.itemDetail?.name).toBe('a.example.com')
    expect(store.itemDetailError).toBeNull()

    api.migrationPreviewDetail.mockRejectedValueOnce(
      new ApiError('MIG_002', '迁移项已变化，请刷新预览', { itemId: 'site_cert:site:a' })
    )
    await store.loadPreviewDetail('site_cert:site:a')
    expect(store.itemDetail).toBeNull()
    expect(store.itemDetailError).toEqual({
      code: 'MIG_002',
      message: '迁移项已变化，请刷新预览',
      reason: null
    })

    store.clearItemDetail()
    expect(store.itemDetailError).toBeNull()
  })
})

describe('任务列表与在途状态', () => {
  it('loadTasks 成功流：列表/分页/generatedAt/inFlightTaskId + 在途动作状态（全局非筛选维度）', async () => {
    const running = taskSummary({ id: 9, action: 'apply', status: 'running' })
    const migrationTaskList = vi.fn().mockResolvedValue(
      emptyTaskList({ items: [running], total: 1, inFlightTaskId: 9 })
    )
    const { store } = await loadStore({ migrationTaskList })
    await store.loadTasks({ page: 1, pageSize: 20 })
    expect(migrationTaskList).toHaveBeenCalledWith({ page: 1, pageSize: 20 })
    expect(store.tasks).toHaveLength(1)
    expect(store.tasksTotal).toBe(1)
    expect(store.tasksPage).toBe(1)
    expect(store.tasksPageSize).toBe(20)
    expect(store.tasksGeneratedAt).toBe('2026-12-25T08:00:05Z')
    expect(store.inFlightTaskId).toBe(9)
    expect(store.inFlightAction).toBe('apply')
    expect(store.inFlightStatus).toBe('running')
    store.stopPoll()
  })

  it('loadTasks 失败：tasksError 留痕（不抛错）', async () => {
    const migrationTaskList = vi.fn().mockRejectedValue(new Error('boom'))
    const { store } = await loadStore({ migrationTaskList })
    await store.loadTasks()
    expect(store.tasksError?.code).toBe('NETWORK_ERROR')
    expect(store.tasksLoading).toBe(false)
  })

  it('loadInFlight：只更新在途标记，不覆盖任务台账列表；列表无该条目时 action/status 留空不虚构', async () => {
    const migrationTaskList = vi
      .fn()
      .mockResolvedValueOnce(emptyTaskList({ inFlightTaskId: 15 }))
      .mockResolvedValueOnce(
        emptyTaskList({
          inFlightTaskId: 15,
          items: [taskSummary({ id: 15, action: 'cleanup', status: 'pending' })]
        })
      )
    const { store } = await loadStore({ migrationTaskList })
    await store.loadInFlight()
    expect(store.inFlightTaskId).toBe(15)
    expect(store.inFlightAction).toBeNull()
    expect(store.inFlightStatus).toBeNull()
    expect(store.tasks).toEqual([])
    store.stopPoll()

    await store.loadInFlight()
    expect(store.inFlightAction).toBe('cleanup')
    expect(store.inFlightStatus).toBe('pending')
    store.stopPoll()
  })

  it('loadTasks 透传筛选参数（action/status/page/pageSize）', async () => {
    const migrationTaskList = vi.fn().mockResolvedValue(emptyTaskList())
    const { store } = await loadStore({ migrationTaskList })
    await store.loadTasks({ action: 'rollback', status: 'failed', page: 3, pageSize: 50 })
    expect(migrationTaskList).toHaveBeenCalledWith({
      page: 3,
      pageSize: 50,
      action: 'rollback',
      status: 'failed'
    })
    store.stopPoll()
  })
})

describe('任务详情观测与 2s 轮询（共用句柄；终态即停；终态跃迁重拉）', () => {
  it('openTask：首拉 running 启动 2s 轮询；次拉 succeeded 终态即停 + refreshEpoch++ + 重拉任务列表', async () => {
    vi.useFakeTimers()
    const running = taskDetail({ id: 9, status: 'running' })
    const succeeded = taskDetail({
      id: 9,
      status: 'succeeded',
      finishedAt: '2026-12-25T08:01:00Z',
      succeededCount: 2,
      rollbackable: true
    })
    const migrationTaskDetail = vi
      .fn()
      .mockResolvedValueOnce(running)
      .mockResolvedValueOnce(succeeded)
    const migrationTaskList = vi.fn().mockResolvedValue(emptyTaskList())
    const { store, api } = await loadStore({ migrationTaskDetail, migrationTaskList })

    await store.openTask(9)
    expect(store.currentTaskId).toBe(9)
    expect(store.currentTask?.status).toBe('running')
    expect(store.currentTaskLoading).toBe(false)
    expect(store.refreshEpoch).toBe(0)

    await vi.advanceTimersByTimeAsync(1999)
    expect(migrationTaskDetail).toHaveBeenCalledTimes(1)
    await vi.advanceTimersByTimeAsync(1)
    expect(migrationTaskDetail).toHaveBeenCalledTimes(2)
    expect(store.currentTask?.status).toBe('succeeded')
    expect(store.refreshEpoch).toBe(1)
    expect(migrationTaskList).toHaveBeenCalledTimes(1)

    // 终态即停：继续推进不再请求详情
    await vi.advanceTimersByTimeAsync(6000)
    expect(api.migrationTaskDetail).toHaveBeenCalledTimes(2)
    store.stopPoll()
  })

  it('首拉即终态：不触发终态跃迁重拉、不启动轮询', async () => {
    vi.useFakeTimers()
    const migrationTaskDetail = vi.fn().mockResolvedValue(
      taskDetail({ id: 3, status: 'failed', error: '面板重启中断', failedStage: 'interrupted' })
    )
    const migrationTaskList = vi.fn().mockResolvedValue(emptyTaskList())
    const { store } = await loadStore({ migrationTaskDetail, migrationTaskList })
    await store.openTask(3)
    expect(store.currentTask?.error).toBe('面板重启中断')
    expect(store.refreshEpoch).toBe(0)
    await vi.advanceTimersByTimeAsync(6000)
    expect(migrationTaskDetail).toHaveBeenCalledTimes(1)
    expect(migrationTaskList).not.toHaveBeenCalled()
  })

  it('页头在途静默轮询：loadInFlight 后 2s 轮询 in-flight 任务；到达终态清除在途标记并重拉列表', async () => {
    vi.useFakeTimers()
    const running = taskSummary({ id: 15, action: 'cleanup', status: 'running' })
    const migrationTaskList = vi
      .fn()
      .mockResolvedValueOnce(emptyTaskList({ inFlightTaskId: 15, items: [running] }))
      .mockResolvedValueOnce(emptyTaskList({ inFlightTaskId: null }))
    const migrationTaskDetail = vi
      .fn()
      .mockResolvedValueOnce(taskDetail(running))
      .mockResolvedValueOnce(
        taskDetail({ id: 15, action: 'cleanup', status: 'partial', failedCount: 1 })
      )
    const { store } = await loadStore({ migrationTaskList, migrationTaskDetail })

    await store.loadInFlight()
    expect(store.inFlightTaskId).toBe(15)
    expect(store.inFlightStatus).toBe('running')

    await vi.advanceTimersByTimeAsync(2000)
    expect(migrationTaskDetail).toHaveBeenCalledWith(15)
    expect(store.inFlightStatus).toBe('running')
    // 仍未终态：继续轮询
    await vi.advanceTimersByTimeAsync(2000)
    expect(migrationTaskDetail).toHaveBeenCalledTimes(2)
    expect(store.inFlightTaskId).toBeNull()
    expect(store.inFlightAction).toBeNull()
    expect(store.inFlightStatus).toBeNull()
    expect(store.inFlightDetail).toBeNull()
    expect(store.refreshEpoch).toBe(1)
    expect(migrationTaskList).toHaveBeenCalledTimes(2)

    await vi.advanceTimersByTimeAsync(6000)
    expect(migrationTaskDetail).toHaveBeenCalledTimes(2)
    store.stopPoll()
  })

  it('closeTask：关闭 Drawer 清详情并停止轮询（无在途任务时不再请求）', async () => {
    vi.useFakeTimers()
    const migrationTaskDetail = vi.fn().mockResolvedValue(taskDetail({ id: 9, status: 'running' }))
    const { store } = await loadStore({ migrationTaskDetail })
    await store.openTask(9)
    await vi.advanceTimersByTimeAsync(2000)
    expect(migrationTaskDetail).toHaveBeenCalledTimes(2)

    store.closeTask()
    expect(store.currentTask).toBeNull()
    expect(store.currentTaskId).toBeNull()
    await vi.advanceTimersByTimeAsync(6000)
    expect(migrationTaskDetail).toHaveBeenCalledTimes(2)
  })

  it('openTask 失败（MIG_005）：currentTaskError 留痕、不轮询', async () => {
    vi.useFakeTimers()
    const migrationTaskDetail = vi.fn()
    const { store, ApiError, api } = await loadStore({ migrationTaskDetail })
    api.migrationTaskDetail.mockRejectedValueOnce(
      new ApiError('MIG_005', '任务不存在', { taskId: 99 })
    )
    await store.openTask(99)
    expect(store.currentTask).toBeNull()
    expect(store.currentTaskError).toEqual({ code: 'MIG_005', message: '任务不存在', reason: null })
    await vi.advanceTimersByTimeAsync(4000)
    expect(api.migrationTaskDetail).toHaveBeenCalledTimes(1)
  })

  it('pollTick 失败即停（手动刷新兜底）', async () => {
    vi.useFakeTimers()
    const migrationTaskDetail = vi
      .fn()
      .mockResolvedValueOnce(taskDetail({ id: 9, status: 'running' }))
      .mockRejectedValueOnce(new Error('network'))
    const { store } = await loadStore({ migrationTaskDetail })
    await store.openTask(9)
    await vi.advanceTimersByTimeAsync(2000)
    expect(migrationTaskDetail).toHaveBeenCalledTimes(2)
    await vi.advanceTimersByTimeAsync(6000)
    expect(migrationTaskDetail).toHaveBeenCalledTimes(2)
  })

  it('refreshCurrentTask：手动刷新重拉当前任务详情并检测终态跃迁', async () => {
    const migrationTaskDetail = vi
      .fn()
      .mockResolvedValueOnce(taskDetail({ id: 9, status: 'pending' }))
      .mockResolvedValueOnce(taskDetail({ id: 9, status: 'succeeded' }))
    const migrationTaskList = vi.fn().mockResolvedValue(emptyTaskList())
    const { store } = await loadStore({ migrationTaskDetail, migrationTaskList })
    await store.openTask(9)
    await store.refreshCurrentTask()
    expect(store.currentTask?.status).toBe('succeeded')
    expect(store.refreshEpoch).toBe(1)
    expect(migrationTaskList).toHaveBeenCalledTimes(1)
    store.stopPoll()
  })
})

describe('标准版切换与清理预览', () => {
  it('loadSwitchList / loadSwitchTasks / switchRollbackCandidate（派生最近成功且未回滚的切换任务）', async () => {
    const migrationSwitchList = vi.fn().mockResolvedValue({
      items: [
        {
          service: 'nginx',
          displayName: 'Nginx',
          engine: null,
          version: '1.24.0',
          running: true,
          installRoot: '/www/server/nginx',
          supported: true,
          unsupportedReason: null
        }
      ],
      generatedAt: '2026-12-25T08:00:00Z'
    })
    const migrationTaskList = vi.fn().mockResolvedValue(
      emptyTaskList({
        items: [
          taskSummary({
            id: 20,
            action: 'switch_standard',
            status: 'succeeded',
            targetService: 'nginx',
            followUpDone: false
          })
        ]
      })
    )
    const { store } = await loadStore({ migrationSwitchList, migrationTaskList })
    await store.loadSwitchList()
    expect(store.switchItems).toHaveLength(1)
    expect(store.switchGeneratedAt).toBe('2026-12-25T08:00:00Z')

    await store.loadSwitchTasks()
    expect(migrationTaskList).toHaveBeenCalledWith({
      action: 'switch_standard',
      page: 1,
      pageSize: 100
    })
    expect(store.switchRollbackCandidate('nginx')?.id).toBe(20)
    expect(store.switchRollbackCandidate('redis')).toBeNull()
    store.stopPoll()
  })

  it('loadSwitchPreview 成功 / MIG_010 失败留痕 / clearSwitchPreview', async () => {
    const migrationSwitchPreview = vi.fn().mockResolvedValue({
      service: 'nginx',
      conclusion: 'switchable',
      reasons: [],
      currentVersion: '1.24.0',
      targetVersion: '1.24.0',
      supportedPlatform: true,
      plan: null,
      generatedAt: '2026-12-25T08:00:00Z'
    })
    const { store, ApiError, api } = await loadStore({ migrationSwitchPreview })
    await store.loadSwitchPreview('nginx')
    expect(migrationSwitchPreview).toHaveBeenCalledWith('nginx')
    expect(store.switchPreview?.conclusion).toBe('switchable')
    expect(store.switchPreviewService).toBe('nginx')

    api.migrationSwitchPreview.mockRejectedValueOnce(
      new ApiError('MIG_010', '该服务不支持标准版切换', { reason: '服务不在支持矩阵' })
    )
    await store.loadSwitchPreview('apache')
    expect(store.switchPreview).toBeNull()
    expect(store.switchPreviewError).toEqual({
      code: 'MIG_010',
      message: '该服务不支持标准版切换',
      reason: '服务不在支持矩阵'
    })

    store.clearSwitchPreview()
    expect(store.switchPreviewService).toBeNull()
    expect(store.switchPreviewError).toBeNull()
  })

  it('loadSwitchList MIG_023：登记平台不支持', async () => {
    const migrationSwitchList = vi.fn()
    const { store, ApiError, api } = await loadStore({ migrationSwitchList })
    api.migrationSwitchList.mockRejectedValueOnce(
      new ApiError('MIG_023', '当前环境不支持迁移', { reason: '无 systemd' })
    )
    await store.loadSwitchList()
    expect(store.platformUnsupported).toBe(true)
    expect(store.switchError?.code).toBe('MIG_023')
  })

  it('loadCleanupPreview 成功 / MIG_025 失败留痕；loadCleanupTasks 取清理记录', async () => {
    const cleanupPayload = {
      items: [],
      protectedItems: [],
      dependencyCheck: { blocked: false, findings: [] },
      defaultKeep: true,
      confirmPhrase: '清理宝塔残留',
      quarantineAvailable: true,
      quarantineReason: null,
      scannedAt: '2026-12-25T08:10:00Z'
    }
    const migrationCleanupPreview = vi
      .fn()
      .mockResolvedValueOnce(cleanupPayload)
    const migrationTaskList = vi.fn().mockResolvedValue(
      emptyTaskList({
        items: [taskSummary({ id: 23, action: 'cleanup', status: 'succeeded', rollbackable: true })]
      })
    )
    const { store, ApiError, api } = await loadStore({ migrationCleanupPreview, migrationTaskList })
    await store.loadCleanupPreview()
    expect(store.cleanupData?.confirmPhrase).toBe('清理宝塔残留')
    await store.loadCleanupTasks()
    expect(migrationTaskList).toHaveBeenCalledWith({ action: 'cleanup', page: 1, pageSize: 100 })
    expect(store.cleanupTasks).toHaveLength(1)

    api.migrationCleanupPreview.mockRejectedValueOnce(
      new ApiError('MIG_025', '隔离目录不可用，不能清理', { reason: '磁盘空间不足' })
    )
    await store.loadCleanupPreview()
    expect(store.cleanupError).toEqual({
      code: 'MIG_025',
      message: '隔离目录不可用，不能清理',
      reason: '磁盘空间不足'
    })
    store.stopPoll()
  })
})

describe('写后刷新与一次性详情读取', () => {
  it('refreshAfterWrite：refreshEpoch++ 并按上次筛选/分页重拉任务列表', async () => {
    const migrationTaskList = vi.fn().mockResolvedValue(emptyTaskList())
    const { store } = await loadStore({ migrationTaskList })
    await store.loadTasks({ action: 'cleanup', status: 'partial', page: 2, pageSize: 10 })
    expect(migrationTaskList).toHaveBeenCalledTimes(1)
    await store.refreshAfterWrite()
    expect(store.refreshEpoch).toBe(1)
    expect(migrationTaskList).toHaveBeenCalledTimes(2)
    expect(migrationTaskList).toHaveBeenLastCalledWith({
      page: 2,
      pageSize: 10,
      action: 'cleanup',
      status: 'partial'
    })
    store.stopPoll()
  })

  it('fetchTaskDetailOnce：只读取详情，不改变 currentTask/currentTaskId 与轮询', async () => {
    const detail = taskDetail({
      id: 23,
      action: 'cleanup',
      status: 'succeeded',
      cleanupManifest: {
        quarantineDir: '/data/migration-quarantine/23',
        entries: [],
        cleanedAt: '2026-12-25T08:10:00Z',
        operator: 'admin'
      }
    })
    const migrationTaskDetail = vi.fn().mockResolvedValue(detail)
    const { store } = await loadStore({ migrationTaskDetail })
    const got = await store.fetchTaskDetailOnce(23)
    expect(migrationTaskDetail).toHaveBeenCalledWith(23)
    expect(got.cleanupManifest?.quarantineDir).toBe('/data/migration-quarantine/23')
    expect(store.currentTask).toBeNull()
    expect(store.currentTaskId).toBeNull()
  })

  it('stopPoll 幂等（无定时器时安全调用）；noteError 登记 MIG_023', async () => {
    const { store, ApiError } = await loadStore({})
    expect(() => {
      store.stopPoll()
      store.closeTask()
    }).not.toThrow()
    store.noteError(new ApiError('MIG_023', '当前环境不支持迁移', { reason: '非 Linux' }))
    expect(store.platformUnsupported).toBe(true)
    expect(store.platformReason).toBe('非 Linux')
    store.clearPlatform()
    expect(store.platformUnsupported).toBe(false)
  })
})
