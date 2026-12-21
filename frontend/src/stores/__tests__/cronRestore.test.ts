/**
 * cronStore 还原态回归测试（v0.8.1 B1 备份自动还原，PageSpec admin v1.4 第 2 节纪律表 / 5.4 / 第 6 节）：
 * loadRestores 筛选参数投影（null→undefined、rollbackOnly false 不发）与分页复位、
 * 还原详情通道（迟到响应守卫 / CB_010 关 Drawer 重拉 / running→终态刷新一次列表）、
 * 还原向导（打开即预检、默认全选可选源、CB_007/CB_011 关向导错误通道、迟到响应守卫、勾选过滤、
 * step 切换清确认输入）、回退确认 Modal 态、还原高亮定时器与 resetBackupView 配对清理。
 * 挂载级组件用例沿全仓先例维持（@vue/test-utils 与 DOM 测试环境不在 devDependencies）。
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'

// http.ts 模块级 createDiscreteApi 依赖 DOM——以最小 ApiError 假体替换（cron.test.ts 先例）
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

vi.mock('@/api/cron', () => ({
  jobList: vi.fn(),
  logTail: vi.fn(),
  backupJobList: vi.fn(),
  backupJobDetail: vi.fn(),
  backupRunList: vi.fn(),
  backupRunDetail: vi.fn(),
  restoreDetail: vi.fn(),
  restoreList: vi.fn(),
  restorePreview: vi.fn()
}))

import { ApiError } from '@/api/http'
import { restoreDetail, restoreList, restorePreview } from '@/api/cron'
import { useCronStore } from '@/stores/cron'
import { CB_ERROR_TEXT } from '@/types/cron'
import type {
  BackupRestoreDetailData,
  BackupRestoreListData,
  BackupRestorePreviewData
} from '@/types/cron'

const mockRestoreList = vi.mocked(restoreList)
const mockRestoreDetail = vi.mocked(restoreDetail)
const mockRestorePreview = vi.mocked(restorePreview)

function listData(): BackupRestoreListData {
  return {
    items: [
      {
        id: 11,
        runId: 9,
        jobId: 1,
        jobName: 'nightly',
        rollbackOf: null,
        status: 'running',
        requestedBy: 'admin',
        startedAt: '2026-12-20T00:03:00Z',
        finishedAt: null,
        durationMs: null,
        summary: { success: 0, failure: 0, skipped: 0 },
        snapshotAvailable: false
      }
    ],
    total: 1
  }
}

function detailData(overrides: Partial<BackupRestoreDetailData> = {}): BackupRestoreDetailData {
  return {
    id: 11,
    runId: 9,
    jobId: 1,
    jobName: 'nightly',
    rollbackOf: null,
    status: 'running',
    requestedBy: 'admin',
    startedAt: '2026-12-20T00:03:00Z',
    finishedAt: null,
    durationMs: null,
    errorMessage: null,
    sources: [
      {
        index: 1,
        type: 'site_dir',
        ref: '/var/www/a',
        engine: null,
        artifact: { name: 'site-1.tar.gz', size: 10 },
        status: 'pending',
        error: null,
        snapshot: null
      }
    ],
    snapshotAvailable: false,
    canRollback: false,
    ...overrides
  }
}

function previewData(overrides: Partial<BackupRestorePreviewData> = {}): BackupRestorePreviewData {
  return {
    runId: 9,
    jobId: 1,
    jobName: 'nightly',
    restorable: true,
    blockers: [],
    warnings: [],
    sources: [
      { index: 1, type: 'site_dir', ref: '/var/www/a', engine: null, path: '/var/www/a', artifactAvailable: true, targetAvailable: true },
      { index: 2, type: 'database', ref: 'db1·shop', engine: 'mysql', instanceId: 3, database: 'shop', artifactAvailable: true, targetAvailable: true },
      { index: 3, type: 'database', ref: 'db1·gone', engine: 'mysql', instanceId: 4, artifactAvailable: false, targetAvailable: true }
    ],
    snapshotSpaceBytes: 1024,
    freeSpaceBytes: 2048,
    estimatedDurationSec: 120,
    ...overrides
  }
}

/** 手动 flush 微任务队列（store 内 void 调用不返回 Promise） */
async function flush(): Promise<void> {
  await new Promise((r) => setTimeout(r, 0))
}

beforeEach(() => {
  setActivePinia(createPinia())
  mockRestoreList.mockReset()
  mockRestoreDetail.mockReset()
  mockRestorePreview.mockReset()
})

afterEach(() => {
  vi.useRealTimers()
})

describe('cronStore 还原记录清单（Tab 3，PageSpec 4.2.5）', () => {
  it('loadRestores：listParams 投影为查询参数（null→undefined；rollbackOnly 仅 true 时发送）', async () => {
    const store = useCronStore()
    mockRestoreList.mockResolvedValue(listData())
    await store.loadRestores()
    expect(mockRestoreList).toHaveBeenLastCalledWith({
      jobId: undefined,
      runId: undefined,
      status: undefined,
      rollbackOnly: undefined,
      from: undefined,
      to: undefined,
      page: 1,
      pageSize: 20
    })
    expect(store.restoreTotal).toBe(1)
    expect(store.restoreLoaded).toBe(true)

    store.setRestoreFilter({ runId: 9, status: 'partial', rollbackOnly: true, from: '2026-12-19T00:00:00Z' })
    await flush()
    expect(mockRestoreList).toHaveBeenLastCalledWith(
      expect.objectContaining({ runId: 9, status: 'partial', rollbackOnly: true, from: '2026-12-19T00:00:00Z', page: 1 })
    )
  })

  it('setRestoreFilter page 复位；setRestorePage / setRestorePageSize 联动重拉', async () => {
    const store = useCronStore()
    mockRestoreList.mockResolvedValue(listData())
    store.restoreListParams.page = 4
    store.setRestoreFilter({ jobId: 1 })
    await flush()
    expect(store.restoreListParams.page).toBe(1) // 筛选变更复位页码
    store.setRestorePage(3)
    await flush()
    expect(mockRestoreList).toHaveBeenLastCalledWith(expect.objectContaining({ page: 3 }))
    store.setRestorePageSize(50)
    await flush()
    expect(store.restoreListParams).toMatchObject({ page: 1, pageSize: 50 })
  })

  it('失败吞错保持 loaded 不回退；在途防抖不重复请求', async () => {
    const store = useCronStore()
    mockRestoreList.mockResolvedValue(listData())
    await store.loadRestores()
    mockRestoreList.mockRejectedValue(new Error('network down'))
    await store.loadRestores()
    expect(store.restoreLoading).toBe(false)
    expect(store.restoreLoaded).toBe(true)
    expect(store.restoreItems).toHaveLength(1)

    let release!: (v: BackupRestoreListData) => void
    mockRestoreList.mockReturnValue(
      new Promise<BackupRestoreListData>((resolve) => {
        release = resolve
      })
    )
    const first = store.loadRestores()
    void store.loadRestores()
    await flush()
    expect(mockRestoreList).toHaveBeenCalledTimes(3) // 前两次 + 本次 1 次（防抖拦掉重复）
    release(listData())
    await first
  })
})

describe('cronStore 还原详情通道（RestoreDetailDrawer 数据面）', () => {
  it('openRestoreDetail 拉取；迟到响应守卫：Drawer 关闭后返回数据不写入', async () => {
    const store = useCronStore()
    let release!: (v: BackupRestoreDetailData) => void
    mockRestoreDetail.mockReturnValue(
      new Promise<BackupRestoreDetailData>((resolve) => {
        release = resolve
      })
    )
    store.openRestoreDetail(11)
    expect(store.restoreDrawerVisible).toBe(true)
    expect(store.restoreDetail).toBeNull() // 切换目标清旧内容
    store.closeRestoreDrawer()
    release(detailData())
    await flush()
    expect(store.restoreDetail).toBeNull() // 守卫生效
    expect(store.restoreDrawerVisible).toBe(false)
  })

  it('CB_010（还原记录不存在）：关 Drawer + restoreDetailError 文案 + 重拉清单', async () => {
    const store = useCronStore()
    mockRestoreDetail.mockRejectedValue(new ApiError('CB_010', CB_ERROR_TEXT['CB_010'], null))
    mockRestoreList.mockResolvedValue(listData())
    store.openRestoreDetail(99)
    await flush()
    expect(store.restoreDrawerVisible).toBe(false)
    expect(store.restoreDetail).toBeNull()
    expect(store.restoreDetailError).toBe(CB_ERROR_TEXT['CB_010'])
    expect(mockRestoreList).toHaveBeenCalledTimes(1)
    store.clearRestoreDetailError()
    expect(store.restoreDetailError).toBeNull()
  })

  it('轮询观测转终态：running→partial 刷新一次还原记录列表', async () => {
    const store = useCronStore()
    mockRestoreDetail.mockResolvedValueOnce(detailData({ status: 'running' }))
    store.openRestoreDetail(11)
    await flush()
    expect(store.restoreDetail?.status).toBe('running')
    mockRestoreList.mockResolvedValue(listData())
    mockRestoreDetail.mockResolvedValueOnce(
      detailData({ status: 'partial', finishedAt: '2026-12-20T00:04:00Z', durationMs: 60000, canRollback: true })
    )
    await store.loadRestoreDetail() // Drawer 组件 5s 轮询驱动
    expect(store.restoreDetail?.status).toBe('partial')
    expect(store.restoreDetail?.canRollback).toBe(true)
    expect(mockRestoreList).toHaveBeenCalledTimes(1)
  })
})

describe('cronStore 还原向导（PageSpec 5.4）', () => {
  it('打开即预检；默认全选可选源（产物或原位置不可用的行不入选）', async () => {
    const store = useCronStore()
    mockRestorePreview.mockResolvedValue(previewData())
    store.openRestoreWizard(9, 'nightly', '2026-12-20T00:00:00Z')
    expect(store.restoreWizard).toMatchObject({
      runId: 9,
      jobName: 'nightly',
      step: 1,
      previewLoading: true,
      selectedSourceIds: []
    })
    expect(mockRestorePreview).toHaveBeenCalledWith(9)
    await flush()
    expect(store.restoreWizard?.previewLoading).toBe(false)
    expect(store.restoreWizard?.preview?.restorable).toBe(true)
    expect(store.restoreWizard?.selectedSourceIds).toEqual([1, 2]) // index 3 产物缺失不可选
  })

  it('CB_007 / CB_011：restoreWizardError 文案通道 + 关闭向导（不保留 loading 态）', async () => {
    const store = useCronStore()
    mockRestorePreview.mockRejectedValue(new ApiError('CB_011', CB_ERROR_TEXT['CB_011'], null))
    store.openRestoreWizard(9, 'nightly')
    await flush()
    expect(store.restoreWizard).toBeNull()
    expect(store.restoreWizardError).toBe(CB_ERROR_TEXT['CB_011'])
    store.clearRestoreWizardError()
    expect(store.restoreWizardError).toBeNull()

    mockRestorePreview.mockRejectedValue(new ApiError('CB_007', CB_ERROR_TEXT['CB_007'], null))
    store.openRestoreWizard(9, 'nightly')
    await flush()
    expect(store.restoreWizard).toBeNull()
    expect(store.restoreWizardError).toBe(CB_ERROR_TEXT['CB_007'])
  })

  it('其余错误（网络级）：向导保留、previewLoading 复位（「重新检查」可重拉）', async () => {
    const store = useCronStore()
    mockRestorePreview.mockRejectedValueOnce(new Error('network down'))
    store.openRestoreWizard(9, 'nightly')
    await flush()
    expect(store.restoreWizard).not.toBeNull()
    expect(store.restoreWizard?.previewLoading).toBe(false)
    expect(store.restoreWizardError).toBeNull()
    mockRestorePreview.mockResolvedValueOnce(previewData())
    await store.loadRestorePreview()
    expect(store.restoreWizard?.preview?.runId).toBe(9)
  })

  it('迟到响应守卫：向导关闭后返回的预检数据不写入', async () => {
    const store = useCronStore()
    let release!: (v: BackupRestorePreviewData) => void
    mockRestorePreview.mockReturnValue(
      new Promise<BackupRestorePreviewData>((resolve) => {
        release = resolve
      })
    )
    store.openRestoreWizard(9, 'nightly')
    const stale = store.restoreWizard
    store.closeRestoreWizard()
    expect(store.restoreWizard).toBeNull()
    release(previewData())
    await flush()
    expect(store.restoreWizard).toBeNull()
    expect(stale?.preview ?? null).toBeNull()
  })

  it('勾选：不可选源忽略；批量回写剔除不可选；step 切换清确认输入与字段错误', async () => {
    const store = useCronStore()
    mockRestorePreview.mockResolvedValue(previewData())
    store.openRestoreWizard(9, 'nightly')
    await flush()
    const wizard = store.restoreWizard
    if (wizard === null) throw new Error('wizard should be open')

    wizard.selectedSourceIds = [1]
    store.toggleRestoreSource(3, true) // 产物缺失：忽略
    expect(store.restoreWizard?.selectedSourceIds).toEqual([1])
    store.toggleRestoreSource(2, true)
    expect(store.restoreWizard?.selectedSourceIds).toEqual([1, 2])
    store.toggleRestoreSource(1, false)
    expect(store.restoreWizard?.selectedSourceIds).toEqual([2])
    store.setRestoreSelectedIds([1, 2, 3, 99, '1'])
    expect(store.restoreWizard?.selectedSourceIds).toEqual([1, 2])

    store.setRestoreWizardStep(2)
    store.setRestoreConfirmInput('42')
    store.setRestoreConfirmError('不一致')
    expect(store.restoreWizard?.confirmInput).toBe('42')
    expect(store.restoreWizard?.confirmError).toBe('不一致')
    store.setRestoreWizardStep(1)
    expect(store.restoreWizard?.confirmInput).toBe('')
    expect(store.restoreWizard?.confirmError).toBeNull()
    store.setRestoreWizardStep(2)
    store.setRestoreConfirmInput('9')
    expect(store.restoreWizard?.confirmError).toBeNull() // 输入即清字段错误
  })

  it('阻断态预检（restorable=false）：阻断项全量返回，可选源仍按可用性勾选；向导可重新检查', async () => {
    const store = useCronStore()
    mockRestorePreview.mockResolvedValueOnce(
      previewData({
        restorable: false,
        blockers: [
          { code: 'CB_009', sourceIndex: 1, message: '备份产物缺失' },
          { code: 'CB_013', message: '已有还原正在进行' }
        ]
      })
    )
    store.openRestoreWizard(9, 'nightly')
    await flush()
    expect(store.restoreWizard?.preview?.restorable).toBe(false)
    expect(store.restoreWizard?.preview?.blockers).toHaveLength(2)
  })
})

describe('cronStore 回退确认 Modal 态（PageSpec 第 6 节）', () => {
  it('open 清空输入与字段错误；输入即清字段错误；close 复位', () => {
    const store = useCronStore()
    store.openRestoreRollback()
    expect(store.restoreRollbackOpen).toBe(true)
    expect(store.restoreRollbackConfirm).toBe('')
    store.setRestoreRollbackConfirm('11')
    store.setRestoreRollbackError(CB_ERROR_TEXT['CB_012'])
    expect(store.restoreRollbackError).toBe(CB_ERROR_TEXT['CB_012'])
    store.setRestoreRollbackConfirm(' 11 ')
    expect(store.restoreRollbackError).toBeNull()
    store.closeRestoreRollback()
    expect(store.restoreRollbackOpen).toBe(false)
    expect(store.restoreRollbackConfirm).toBe('')
  })
})

describe('cronStore 还原高亮定时器与页面卸载清理', () => {
  it('markRestoreHighlight 10s 后自动清除；resetBackupView 即时清并取消定时器，还原态一并复位', async () => {
    vi.useFakeTimers()
    const store = useCronStore()
    store.markRestoreHighlight(11)
    expect(store.highlightRestoreId).toBe(11)
    vi.advanceTimersByTime(10_000)
    expect(store.highlightRestoreId).toBeNull()

    store.openRestoreRollback()
    store.setInFlight('restore-execute:9')
    store.markRestoreHighlight(12)
    store.resetBackupView() // backup 页卸载
    expect(store.highlightRestoreId).toBeNull()
    expect(store.hasInFlight).toBe(false)
    expect(store.restoreRollbackOpen).toBe(false)
    expect(store.restoreWizard).toBeNull()
    expect(store.restoreDrawerVisible).toBe(false)
    vi.advanceTimersByTime(10_000)
    expect(store.highlightRestoreId).toBeNull() // 定时器已取消不复活
  })
})
