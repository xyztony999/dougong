/**
 * migration api 层契约断言（api-migration.md v1.0 §3.5 / §3.1 / §4）：
 * 13 个函数与 13 个接口一一对应（路径 / 方法 / query / 请求体逐字）；
 * 写接口 POST 由 http.ts 统一注入 X-CSRF-Token；写函数缺省字段不传（pruneOldSnapshots /
 * uninstallStandardPackage / itemIds）；包络错误按 symbol 抛出 ApiError（data 原样保留给页面分流）。
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../http'
import { registerCsrfProvider } from '../http'
import {
  migrationCleanupApply,
  migrationCleanupPreview,
  migrationCleanupRestore,
  migrationPreviewDetail,
  migrationPreviewList,
  migrationSwitchApply,
  migrationSwitchList,
  migrationSwitchPreview,
  migrationSwitchRollback,
  migrationTaskApply,
  migrationTaskDetail,
  migrationTaskList,
  migrationTaskRollback
} from '../migration'

function stubFetch(data: unknown = {}): ReturnType<typeof vi.fn> {
  const mock = vi.fn(async (_url: string, _init?: RequestInit) => {
    return new Response(JSON.stringify({ code: 0, message: 'ok', data }), {
      status: 200,
      headers: { 'Content-Type': 'application/json' }
    })
  })
  vi.stubGlobal('fetch', mock)
  return mock
}

afterEach(() => {
  vi.unstubAllGlobals()
  registerCsrfProvider(() => null)
})

describe('migration api 读接口（7 GET，路径/query 逐字对齐 api §3.5）', () => {
  it('migrationPreviewList：GET /migration/preview/list；无筛选不拼 query；筛选透传 category/feasibility/processed', async () => {
    const fetchMock = stubFetch({ items: [] })
    await migrationPreviewList()
    expect(String(fetchMock.mock.calls[0][0])).toBe('/migration/preview/list')
    expect(fetchMock.mock.calls[0][1]?.method).toBe('GET')

    await migrationPreviewList({ category: 'database', feasibility: 'manual', processed: false })
    expect(String(fetchMock.mock.calls[1][0])).toBe(
      '/migration/preview/list?category=database&feasibility=manual&processed=false'
    )
  })

  it('migrationPreviewDetail：GET /migration/preview/detail?itemId=…（itemId 原样编码回传）', async () => {
    const fetchMock = stubFetch({ item: {}, runningTaskId: null, scannedAt: '' })
    await migrationPreviewDetail('site_cert:site:/www/server/panel/vhost/nginx/a.conf#0')
    expect(String(fetchMock.mock.calls[0][0])).toBe(
      '/migration/preview/detail?itemId=site_cert%3Asite%3A%2Fwww%2Fserver%2Fpanel%2Fvhost%2Fnginx%2Fa.conf%230'
    )
    expect(fetchMock.mock.calls[0][1]?.method).toBe('GET')
  })

  it('migrationTaskList：GET /migration/task/list?action=&status=&page=&pageSize=', async () => {
    const fetchMock = stubFetch({ items: [], total: 0, page: 1, pageSize: 20 })
    await migrationTaskList({ action: 'switch_standard', status: 'failed', page: 2, pageSize: 50 })
    expect(String(fetchMock.mock.calls[0][0])).toBe(
      '/migration/task/list?action=switch_standard&status=failed&page=2&pageSize=50'
    )
    await migrationTaskList({ action: 'cleanup' })
    expect(String(fetchMock.mock.calls[1][0])).toBe('/migration/task/list?action=cleanup')
  })

  it('migrationTaskDetail：GET /migration/task/detail?taskId=…', async () => {
    const fetchMock = stubFetch({ id: 12 })
    await migrationTaskDetail(12)
    expect(String(fetchMock.mock.calls[0][0])).toBe('/migration/task/detail?taskId=12')
  })

  it('migrationSwitchList：GET /migration/switch/list（无参）', async () => {
    const fetchMock = stubFetch({ items: [], generatedAt: '' })
    await migrationSwitchList()
    expect(String(fetchMock.mock.calls[0][0])).toBe('/migration/switch/list')
  })

  it('migrationSwitchPreview：GET /migration/switch/preview?service=…', async () => {
    const fetchMock = stubFetch({ service: 'nginx' })
    await migrationSwitchPreview('nginx')
    expect(String(fetchMock.mock.calls[0][0])).toBe('/migration/switch/preview?service=nginx')
    await migrationSwitchPreview('php_fpm')
    expect(String(fetchMock.mock.calls[1][0])).toBe('/migration/switch/preview?service=php_fpm')
  })

  it('migrationCleanupPreview：GET /migration/cleanup/preview（无参）', async () => {
    const fetchMock = stubFetch({ items: [] })
    await migrationCleanupPreview()
    expect(String(fetchMock.mock.calls[0][0])).toBe('/migration/cleanup/preview')
  })
})

describe('migration api 写接口（6 POST，CSRF 统一注入；缺省字段不传）', () => {
  it('migrationTaskApply：POST /migration/task/apply；默认不带 pruneOldSnapshots；true 才携带', async () => {
    registerCsrfProvider(() => 'csrf-token')
    const fetchMock = stubFetch({ taskId: 12, status: 'pending' })
    await migrationTaskApply({ items: ['a', 'b'] })
    const [url, init] = fetchMock.mock.calls[0]
    expect(String(url)).toBe('/migration/task/apply')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual({ items: ['a', 'b'] })
    expect((init?.headers as Record<string, string>)['X-CSRF-Token']).toBe('csrf-token')

    await migrationTaskApply({ items: ['a'], pruneOldSnapshots: false })
    expect(JSON.parse(String(fetchMock.mock.calls[1][1]?.body))).toEqual({ items: ['a'] })

    await migrationTaskApply({ items: ['a'], pruneOldSnapshots: true })
    expect(JSON.parse(String(fetchMock.mock.calls[2][1]?.body))).toEqual({
      items: ['a'],
      pruneOldSnapshots: true
    })
  })

  it('migrationTaskRollback：POST /migration/task/rollback body={taskId}', async () => {
    const fetchMock = stubFetch({ taskId: 13, sourceTaskId: 12, status: 'pending' })
    await migrationTaskRollback(12)
    const [url, init] = fetchMock.mock.calls[0]
    expect(String(url)).toBe('/migration/task/rollback')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual({ taskId: 12 })
  })

  it('migrationSwitchApply：POST /migration/switch/apply body={service}', async () => {
    const fetchMock = stubFetch({ taskId: 20, status: 'pending' })
    await migrationSwitchApply({ service: 'nginx' })
    const [url, init] = fetchMock.mock.calls[0]
    expect(String(url)).toBe('/migration/switch/apply')
    expect(JSON.parse(String(init?.body))).toEqual({ service: 'nginx' })
  })

  it('migrationSwitchRollback：POST /migration/switch/rollback body={service, uninstallStandardPackage?}（缺省 false 不传）', async () => {
    const fetchMock = stubFetch({ taskId: 21, sourceTaskId: 20, status: 'pending' })
    await migrationSwitchRollback({ service: 'mysql' })
    expect(JSON.parse(String(fetchMock.mock.calls[0][1]?.body))).toEqual({ service: 'mysql' })
    await migrationSwitchRollback({ service: 'mysql', uninstallStandardPackage: true })
    expect(JSON.parse(String(fetchMock.mock.calls[1][1]?.body))).toEqual({
      service: 'mysql',
      uninstallStandardPackage: true
    })
    await migrationSwitchRollback({ service: 'mysql', uninstallStandardPackage: false })
    expect(JSON.parse(String(fetchMock.mock.calls[2][1]?.body))).toEqual({ service: 'mysql' })
  })

  it('migrationCleanupApply：POST /migration/cleanup/apply body={itemIds, confirmText}', async () => {
    const fetchMock = stubFetch({ taskId: 23, status: 'pending' })
    await migrationCleanupApply({ itemIds: ['cleanup:service:bt-panel'], confirmText: '清理宝塔残留' })
    const [url, init] = fetchMock.mock.calls[0]
    expect(String(url)).toBe('/migration/cleanup/apply')
    expect(JSON.parse(String(init?.body))).toEqual({
      itemIds: ['cleanup:service:bt-panel'],
      confirmText: '清理宝塔残留'
    })
  })

  it('migrationCleanupRestore：POST /migration/cleanup/restore；全选不传 itemIds，部分传数组', async () => {
    const fetchMock = stubFetch({ taskId: 24, sourceTaskId: 23, status: 'pending' })
    await migrationCleanupRestore({ taskId: 23 })
    expect(String(fetchMock.mock.calls[0][0])).toBe('/migration/cleanup/restore')
    expect(JSON.parse(String(fetchMock.mock.calls[0][1]?.body))).toEqual({ taskId: 23 })

    await migrationCleanupRestore({ taskId: 23, itemIds: ['a', 'b'] })
    expect(JSON.parse(String(fetchMock.mock.calls[1][1]?.body))).toEqual({
      taskId: 23,
      itemIds: ['a', 'b']
    })
  })
})

describe('包络错误：symbol 码抛出 ApiError（data 保留给页面分流）', () => {
  it('MIG_023：抛 ApiError(code=MIG_023, data.reason)', async () => {
    const mock = vi.fn(async () => {
      return new Response(
        JSON.stringify({
          code: 'MIG_023',
          message: '当前环境不支持迁移',
          data: { reason: '仅支持 Linux 与 systemd' }
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } }
      )
    })
    vi.stubGlobal('fetch', mock)
    await expect(migrationPreviewList()).rejects.toMatchObject({
      name: 'ApiError',
      code: 'MIG_023',
      message: '当前环境不支持迁移',
      data: { reason: '仅支持 Linux 与 systemd' }
    })
    try {
      await migrationPreviewList()
    } catch (e) {
      expect(e).toBeInstanceOf(ApiError)
    }
  })
})
