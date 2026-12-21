/**
 * v0.8.1 B3 stores 行为测试：
 * - fileStore：目录内搜索（runSearch / clearSearch / 错误分流）、搜索态退出、路径跳转落位与高亮；
 * - quotaStore：quotaList + quotaAlertList 并行重拉、告警条数、占用速查、行级在途与直更、错误态；
 * - editorStore：版本历史面板态（versionList / versionContent / versionSettings / setting-save）。
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'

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

vi.mock('@/api/file', () => ({
  entryList: vi.fn(),
  entrySearch: vi.fn(),
  entryContent: vi.fn(),
  versionList: vi.fn(),
  versionContent: vi.fn(),
  versionSettingGet: vi.fn(),
  versionSettingSave: vi.fn(),
  quotaList: vi.fn(),
  quotaAlertList: vi.fn(),
  quotaUsage: vi.fn()
}))

import { ApiError } from '@/api/http'
import {
  entryContent,
  entryList,
  entrySearch,
  quotaAlertList,
  quotaList,
  quotaUsage,
  versionContent,
  versionList,
  versionSettingGet,
  versionSettingSave
} from '@/api/file'
import { useEditorStore } from '@/stores/editor'
import { useFileStore } from '@/stores/file'
import { useQuotaStore } from '@/stores/quota'
import type { EntryListData, EntrySearchData, FileEntry } from '@/types/file'

const mockEntryList = vi.mocked(entryList)
const mockEntrySearch = vi.mocked(entrySearch)
const mockQuotaList = vi.mocked(quotaList)
const mockQuotaAlertList = vi.mocked(quotaAlertList)
const mockQuotaUsage = vi.mocked(quotaUsage)
const mockVersionList = vi.mocked(versionList)
const mockVersionContent = vi.mocked(versionContent)
const mockVersionSettingGet = vi.mocked(versionSettingGet)
const mockVersionSettingSave = vi.mocked(versionSettingSave)
const mockEntryContent = vi.mocked(entryContent)

function entry(name: string, entryType: FileEntry['entryType'] = 'file'): FileEntry {
  return {
    name,
    path: `/srv/${name}`,
    entryType,
    size: 10,
    mode: '0644',
    ownerUser: 'root',
    ownerGroup: 'root',
    mtime: '2026-12-21T00:00:00Z'
  }
}

const listData: EntryListData = {
  path: '/srv',
  items: [entry('a.txt'), entry('www', 'directory')],
  total: 2,
  generatedAt: '2026-12-21T00:00:00Z'
}

const searchData = (over: Partial<EntrySearchData> = {}): EntrySearchData => ({
  path: '/srv',
  q: 'a',
  recursive: true,
  items: [entry('a.txt')],
  total: 1,
  truncated: false,
  scannedCount: 2,
  generatedAt: '2026-12-21T00:00:00Z',
  ...over
})

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
})

describe('fileStore · 目录内搜索（v1.4）', () => {
  it('runSearch 进入搜索结果视图（不重拉 entryList）；normalize 关键词并传 recursive', async () => {
    mockEntryList.mockResolvedValue(listData)
    mockEntrySearch.mockResolvedValue(searchData())
    const store = useFileStore()
    await store.loadList()
    expect(store.currentPath).toBe('/srv')

    store.searchRecursive = false
    await store.runSearch('  a  ')
    expect(mockEntrySearch).toHaveBeenCalledWith('/srv', 'a', false)
    expect(store.searchActive).toBe(true)
    expect(store.searchQuery).toBe('a')
    expect(store.searchResult?.items).toHaveLength(1)
    expect(mockEntryList).toHaveBeenCalledTimes(1)
  })

  it('关键词超长截断并置 searchTooLong；AUTH_012 字段提示进 searchError', async () => {
    mockEntryList.mockResolvedValue(listData)
    mockEntrySearch.mockRejectedValue(new ApiError('AUTH_012', 'bad', { fields: [{ field: 'q', message: '关键词过长' }] }))
    const store = useFileStore()
    await store.loadList()
    await store.runSearch('x'.repeat(130))
    expect(store.searchQuery).toHaveLength(128)
    expect(store.searchTooLong).toBe(true)
    expect(store.searchError).toBe('关键词过长')
    expect(store.searchActive).toBe(false)
  })

  it('FILE_002 置页面横幅并清空；FILE_003 退出搜索 + 重拉 + warning', async () => {
    mockEntryList.mockResolvedValue(listData)
    mockEntrySearch.mockRejectedValueOnce(new ApiError('FILE_002', 'x', { reason: 'excluded' }))
    const store = useFileStore()
    await store.loadList()
    await store.runSearch('a')
    expect(store.scopeError).not.toBeNull()
    expect(store.entries).toHaveLength(0)

    mockEntrySearch.mockRejectedValueOnce(new ApiError('FILE_003', 'x', null))
    await store.runSearch('a')
    expect(store.searchActive).toBe(false)
    expect(store.listBizError).toBe('条目不存在（可能已被删除）')
  })

  it('清除搜索不重拉；刷新 loadList 退出搜索并清高亮', async () => {
    mockEntryList.mockResolvedValue(listData)
    mockEntrySearch.mockResolvedValue(searchData())
    const store = useFileStore()
    await store.loadList()
    await store.runSearch('a')
    const callsBefore = mockEntryList.mock.calls.length
    store.clearSearch()
    expect(store.searchActive).toBe(false)
    expect(store.searchQuery).toBe('')
    expect(store.entries).toHaveLength(2)
    expect(mockEntryList.mock.calls.length).toBe(callsBefore)

    await store.runSearch('a')
    store.setHighlight('/srv/a.txt')
    await store.loadList()
    expect(store.searchActive).toBe(false)
    expect(store.highlightPath).toBeNull()
  })
})

describe('fileStore · 路径输入跳转落位（v1.4）', () => {
  it('目录 → currentPath=data.path 重拉并清高亮', async () => {
    mockEntryList.mockResolvedValue(listData)
    const store = useFileStore()
    await store.loadList()
    mockEntryList.mockResolvedValue({ ...listData, path: '/srv/www' })
    await store.applyResolve({
      requestedPath: '/srv/www',
      path: '/srv/www',
      entryType: 'directory',
      name: 'www',
      parentPath: '/srv'
    })
    expect(mockEntryList).toHaveBeenLastCalledWith({ path: '/srv/www', sort: 'name', order: 'asc' })
    expect(store.currentPath).toBe('/srv/www')
    expect(store.highlightPath).toBeNull()
  })

  it('文件 → 父目录重拉并标记 highlightPath；不打开编辑页', async () => {
    mockEntryList.mockResolvedValue(listData)
    const store = useFileStore()
    await store.loadList()
    await store.applyResolve({
      requestedPath: '/srv/a.txt',
      path: '/srv/a.txt',
      entryType: 'file',
      name: 'a.txt',
      parentPath: '/srv'
    })
    expect(mockEntryList).toHaveBeenLastCalledWith({ path: '/srv', sort: 'name', order: 'asc' })
    expect(store.highlightPath).toBe('/srv/a.txt')
    expect(store.currentPath).toBe('/srv')
  })
})

describe('quotaStore（v1.4 磁盘配额）', () => {
  const quota = {
    id: 1,
    path: '/srv',
    limitBytes: 1024 * 1024 * 1024,
    warnPercent: 80,
    enabled: true,
    status: 'ok' as const,
    usedBytes: 512 * 1024 * 1024,
    fileCount: 3,
    dirCount: 1,
    usedPercent: 50,
    partial: false,
    lastError: null,
    lastEvaluatedAt: '2026-12-21T00:00:00Z',
    createdAt: '2026-12-21T00:00:00Z',
    updatedAt: '2026-12-21T00:00:00Z'
  }
  const alert = {
    id: 9,
    quotaId: 1,
    path: '/srv',
    level: 'warning' as const,
    usedBytes: 900 * 1024 * 1024,
    limitBytes: 1024 * 1024 * 1024,
    usedPercent: 87.89,
    createdAt: '2026-12-21T00:01:00Z'
  }

  it('loadAll 并行拉取配额与告警（默认 limit=50）并缓存 totals/alertsTotal', async () => {
    mockQuotaList.mockResolvedValue({
      items: [quota],
      totals: {
        count: 1,
        exceededCount: 0,
        warningCount: 0,
        unavailableCount: 0,
        okCount: 1,
        pendingCount: 0
      },
      generatedAt: '2026-12-21T00:00:00Z'
    })
    mockQuotaAlertList.mockResolvedValue({
      items: [alert],
      total: 1,
      generatedAt: '2026-12-21T00:00:00Z'
    })
    const store = useQuotaStore()
    await store.loadAll()
    expect(mockQuotaAlertList).toHaveBeenCalledWith(50)
    expect(store.quotas).toHaveLength(1)
    expect(store.totals.okCount).toBe(1)
    expect(store.alerts).toHaveLength(1)
    expect(store.alertsTotal).toBe(1)
    expect(store.loaded).toBe(true)
  })

  it('告警条数选择重拉；占用速查；在途互斥与行直更', async () => {
    mockQuotaAlertList.mockResolvedValue({ items: [], total: 0, generatedAt: '2026-12-21T00:00:00Z' })
    mockQuotaUsage.mockResolvedValue({
      path: '/srv',
      usedBytes: 1024,
      fileCount: 2,
      dirCount: 1,
      partial: false,
      error: null,
      generatedAt: '2026-12-21T00:00:00Z'
    })
    const store = useQuotaStore()
    store.setAlertLimit(200)
    await vi.waitFor(() => expect(mockQuotaAlertList).toHaveBeenCalledWith(200))
    const usage = await store.previewUsage('/srv')
    expect(usage.fileCount).toBe(2)
    expect(store.usagePreview?.path).toBe('/srv')
    store.setInFlight(1)
    expect(store.isInFlight(1)).toBe(true)
    store.releaseInFlight(1)
    expect(store.isInFlight(1)).toBe(false)
    store.quotas = [quota]
    store.replaceQuota({ ...quota, usedBytes: 100, status: 'warning' })
    expect(store.quotas[0].status).toBe('warning')
  })

  it('加载失败置区域错误（重试可恢复）', async () => {
    mockQuotaAlertList.mockRejectedValueOnce(new ApiError('FILE_013', 'x', null))
    const store = useQuotaStore()
    await store.loadAlerts()
    expect(store.alertsError).toBe('文件系统错误')
    mockQuotaAlertList.mockResolvedValueOnce({ items: [], total: 0, generatedAt: 'x' })
    await store.loadAlerts()
    expect(store.alertsError).toBeNull()
  })
})

describe('editorStore · 版本历史面板态（v1.4）', () => {
  it('openVersionPanel 后 loadVersions / loadVersionContent / settings 读写', async () => {
    mockVersionList.mockResolvedValue({
      path: '/srv/a.txt',
      items: [{ id: 5, size: 10, createdAt: '2026-12-21T00:00:00Z', operatorName: 'admin' }],
      total: 1,
      retention: { keepPerFile: 20, capacityBytes: 512 * 1024 * 1024, usedBytes: 10, versionCount: 1 }
    })
    mockVersionContent.mockResolvedValue({
      id: 5,
      path: '/srv/a.txt',
      size: 10,
      createdAt: '2026-12-21T00:00:00Z',
      operatorName: 'admin',
      content: 'hello',
      binary: false
    })
    mockVersionSettingGet.mockResolvedValue({
      keepPerFile: 20,
      capacityBytes: 512 * 1024 * 1024,
      usedBytes: 10,
      versionCount: 1
    })
    mockVersionSettingSave.mockResolvedValue({
      keepPerFile: 10,
      capacityBytes: 64 * 1024 * 1024,
      usedBytes: 5,
      versionCount: 1,
      prunedCount: 2
    })
    const store = useEditorStore()
    store.openVersionPanel('/srv/a.txt')
    expect(store.versionPanelOpen).toBe(true)
    await store.loadVersions()
    expect(mockVersionList).toHaveBeenCalledWith('/srv/a.txt')
    expect(store.versions).toHaveLength(1)
    expect(store.versionRetention?.keepPerFile).toBe(20)
    const content = await store.loadVersionContent(5)
    expect(content.content).toBe('hello')
    expect(store.versionContentData?.id).toBe(5)
    const setting = await store.loadVersionSettings()
    expect(setting.keepPerFile).toBe(20)
    const saved = await store.saveVersionSettings(10, 64 * 1024 * 1024)
    expect(saved.prunedCount).toBe(2)
    expect(store.versionSettings?.keepPerFile).toBe(10)
    store.closeVersionPanel()
    expect(store.versionPanelOpen).toBe(false)
  })

  it('load 重置 content/dirty；applySaved 直更 savedMeta 并复位 dirty', async () => {
    mockEntryContent.mockResolvedValue({
      path: '/srv/a.txt',
      size: 5,
      mtime: '2026-12-21T00:00:00Z',
      content: 'hello'
    })
    const store = useEditorStore()
    expect(await store.load('/srv/a.txt')).toBeNull()
    expect(store.content).toBe('hello')
    store.setDirty(true)
    store.applySaved(
      { path: '/srv/a.txt', size: 6, mtime: '2026-12-21T00:01:00Z', versionId: 7, versionRecorded: true },
      'hello!'
    )
    expect(store.dirty).toBe(false)
    expect(store.savedMeta?.size).toBe(6)
    expect(store.content).toBe('hello!')
  })
})
