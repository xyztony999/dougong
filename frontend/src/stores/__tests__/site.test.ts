/**
 * sitesStore v0.7 增量测试：loadList 缓存 coverage（D-22 配置加载目录检测结论）与
 * unmanagedItems（D-26 已移出清单，两角色可看、弹窗数据源不额外发请求）、enabled
 * 筛选透传、列表在途防抖；nginxAvailable=false 时 coverage/unmanagedItems 照常缓存
 * （检测不依赖 nginx 二进制）。挂载级组件用例沿仓库先例不引入。
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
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

vi.mock('@/api/site', () => ({
  siteList: vi.fn(),
  certList: vi.fn()
}))

import { siteList } from '@/api/site'
import { useCertsStore, useSitesStore } from '@/stores/site'
import type { SiteListData } from '@/types/site'

const mockSiteList = vi.mocked(siteList)

const listData = (over: Partial<SiteListData>): SiteListData => ({
  nginxAvailable: true,
  items: [],
  duplicates: [],
  coverage: {
    status: 'ok',
    mainConf: '/etc/nginx/nginx.conf',
    reason: null,
    writableDir: '/etc/nginx/conf.d',
    fallback: false,
    dirs: [],
    otherLoadedDirs: []
  },
  unmanagedItems: [],
  webServers: [],
  generatedAt: '2026-11-30T08:00:00Z',
  ...over
})

beforeEach(() => {
  setActivePinia(createPinia())
  mockSiteList.mockReset()
})

describe('sitesStore：coverage 与 unmanagedItems 缓存（v0.7 D-22/D-26）', () => {
  it('loadList 缓存 coverage 与 unmanagedItems（随每次拉取覆盖）', async () => {
    const store = useSitesStore()
    mockSiteList.mockResolvedValueOnce(
      listData({
        items: [],
        unmanagedItems: [{ id: 7, sourceFile: '/etc/nginx/conf.d/old.conf', serverNames: ['old.com'], movedAt: '2026-11-30T07:00:00Z' }],
        coverage: { status: 'unknown', mainConf: '/etc/nginx/nginx.conf', reason: '主配置不可读', writableDir: null, fallback: false, dirs: [], otherLoadedDirs: [] }
      })
    )
    await store.loadList()
    expect(store.coverage?.status).toBe('unknown')
    expect(store.unmanagedItems).toHaveLength(1)
    expect(store.unmanagedItems[0]?.id).toBe(7)

    // 第二次拉取覆盖（写动作成功后重拉实况，D-01）
    mockSiteList.mockResolvedValueOnce(listData({ unmanagedItems: [] }))
    await store.loadList()
    expect(store.coverage?.status).toBe('ok')
    expect(store.unmanagedItems).toHaveLength(0)
  })

  it('nginxAvailable=false 时 coverage/unmanagedItems 照常缓存（空态页提示条仍可渲染）', async () => {
    const store = useSitesStore()
    mockSiteList.mockResolvedValueOnce(
      listData({
        nginxAvailable: false,
        items: [],
        coverage: { status: 'partial', mainConf: '/etc/nginx/nginx.conf', reason: '一个 include 目标不可读', writableDir: '/etc/nginx/conf.d', fallback: false, dirs: [], otherLoadedDirs: [] }
      })
    )
    await store.loadList()
    expect(store.nginxAvailable).toBe(false)
    expect(store.coverage?.status).toBe('partial')
  })

  it('enabled 筛选透传到 siteList query（null→undefined 不下发）', async () => {
    const store = useSitesStore()
    mockSiteList.mockResolvedValue(listData({}))
    await store.loadList()
    expect(mockSiteList).toHaveBeenLastCalledWith(undefined)
    store.setEnabledFilter('disabled')
    expect(mockSiteList).toHaveBeenLastCalledWith('disabled')
  })

  it('在途防抖：listLoading 期间重复调用不重入（service-mgmt 先例）', async () => {
    const store = useSitesStore()
    let release!: (v: SiteListData) => void
    mockSiteList.mockReturnValueOnce(
      new Promise<SiteListData>((resolve) => {
        release = resolve
      })
    )
    const first = store.loadList()
    const second = store.loadList()
    release(listData({}))
    await Promise.all([first, second])
    expect(mockSiteList).toHaveBeenCalledTimes(1)
  })
})


describe('sitesStore / certsStore：v3.6 多 Web 服务器与导出在途态', () => {
  it('webServers 随 siteList 缓存；缺省（旧后端）按 nginxAvailable 兜底三项', async () => {
    const store = useSitesStore()
    mockSiteList.mockResolvedValueOnce(
      listData({
        webServers: [
          { type: 'nginx', available: true, reason: null, version: '1.26.0', configRoot: '/etc/nginx', capabilities: { create: true } },
          { type: 'apache', available: false, reason: 'binary_missing', version: null, configRoot: null, capabilities: {} },
          { type: 'caddy', available: false, reason: 'binary_missing', version: null, configRoot: null, capabilities: {} }
        ]
      })
    )
    await store.loadList()
    expect(store.webServers).toHaveLength(3)
    expect(store.webServers[0].type).toBe('nginx')
    expect(store.webServers[0].version).toBe('1.26.0')

    mockSiteList.mockResolvedValueOnce(listData({ nginxAvailable: false, webServers: [] }))
    await store.loadList()
    expect(store.webServers).toHaveLength(3)
    expect(store.webServers.every((w) => !w.available)).toBe(true)
    expect(store.webServers[1].reason).toBe('binary_missing')
  })

  it('migratingSiteId 在途态写入/清理', () => {
    const store = useSitesStore()
    store.setMigratingSiteId('a.conf#0')
    expect(store.migratingSiteId).toBe('a.conf#0')
    store.setMigratingSiteId(null)
    expect(store.migratingSiteId).toBeNull()
  })

  it('certsStore exportingId 在途态（导出按钮 loading 防抖）', () => {
    const certs = useCertsStore()
    certs.setExportingId(3)
    expect(certs.exportingId).toBe(3)
    certs.setExportingId(null)
    expect(certs.exportingId).toBeNull()
  })
})
