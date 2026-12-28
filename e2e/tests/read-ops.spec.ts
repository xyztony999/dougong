import { test, expect, type APIRequestContext } from '@playwright/test'
import { credentials, login } from './helpers'

interface ReadCheck {
  path: string
  /** 校验数据形态；返回 null 表示通过，否则返回问题描述。 */
  ok: (data: unknown) => string | null
}

const isObject = (d: unknown): d is Record<string, unknown> => typeof d === 'object' && d !== null
const isList = (d: unknown): d is { items: unknown[] } => isObject(d) && Array.isArray(d.items)
const field = (d: unknown, name: string): unknown => (isObject(d) ? d[name] : undefined)
const isText = (v: unknown): boolean => typeof v === 'string' && v.length > 0

/**
 * 关键读操作：每条都必须 code=0 且数据形态正确。
 * 只收不依赖宿主机环境的接口——没有 nginx / Docker / systemd 的开发机上它们也应当正常，
 * 否则说明是代码问题而不是环境问题。
 */
const reads: ReadCheck[] = [
  { path: '/auth/session/current', ok: (d) => (field(field(d, 'user'), 'username') === credentials.username ? null : '当前会话的用户名不对') },
  { path: '/auth/user/list', ok: (d) => (isList(d) ? null : '应为 {items}') },
  { path: '/auth/audit-log/list?page=1&pageSize=5', ok: (d) => (isList(d) && typeof field(d, 'total') === 'number' ? null : '应为 {items,total}') },
  { path: '/panel/menu/list', ok: (d) => (isList(d) && d.items.length > 0 ? null : '菜单应为非空列表') },
  {
    path: '/panel/menu-prefs/get',
    ok: (d) =>
      Array.isArray(field(d, 'hidden')) && typeof field(d, 'explicit') === 'boolean'
        ? null
        : '应为 {hidden:数组,explicit:布尔}'
  },
  { path: '/panel/config/detail', ok: (d) => (isObject(field(d, 'listen')) ? null : '应包含 listen 配置') },
  { path: '/panel/system/version', ok: (d) => (isText(field(d, 'version')) ? null : '应有版本号') },
  { path: '/monitoring/metrics/snapshot', ok: (d) => (isObject(field(d, 'cpu')) && isObject(field(d, 'memory')) ? null : '应包含 cpu 与 memory') },
  { path: '/monitoring/system/info', ok: (d) => (isText(field(d, 'hostname')) && isText(field(d, 'kernel')) ? null : '应包含主机名与内核版本') },
  { path: '/monitoring/processes/top', ok: (d) => (Array.isArray(field(d, 'processes')) ? null : 'processes 应为数组') },
  { path: '/sites/site/list', ok: (d) => (isList(d) && typeof field(d, 'nginxAvailable') === 'boolean' ? null : '应为 {nginxAvailable,items}') },
  { path: '/sites/cert/list', ok: (d) => (isList(d) ? null : '应为 {items}') },
  { path: '/db/instance/list', ok: (d) => (isList(d) ? null : '应为 {items}') },
  { path: '/env/env/list', ok: (d) => (isList(d) ? null : '应为 {items}') },
  { path: '/cron/backup-job/list', ok: (d) => (isList(d) ? null : '应为 {items}') },
  // server-security：task/list 不受平台守卫限制（非 Linux 也返回空台账），可作跨环境基础冒烟。
  { path: '/security/task/list', ok: (d) => (isList(d) && typeof field(d, 'total') === 'number' ? null : '应为 {items,total}') }
]

async function readOk (request: APIRequestContext, path: string): Promise<Record<string, unknown>> {
  const res = await request.get(path)
  expect(res.status(), `${path} 的 HTTP 状态`).toBe(200)
  const env = await res.json() as { code: unknown; message?: string; data: unknown }
  expect(env.code, `${path} 应成功（${env.message ?? ''}）`).toBe(0)
  return env.data as Record<string, unknown>
}

test.describe('关键读操作', () => {
  for (const check of reads) {
    test(`GET ${check.path}`, async ({ page }) => {
      await login(page)
      const data = await readOk(page.request, check.path)
      const problem = check.ok(data)
      expect(problem, `${check.path} 返回的数据形态`).toBeNull()
    })
  }

  test('「关于」页显示的版本与接口返回的一致', async ({ page }) => {
    await login(page)
    const version = await readOk(page.request, '/panel/system/version')
    await page.locator('.n-layout-sider .n-menu').getByText('关于', { exact: true }).click()
    await expect(page).toHaveURL(/\/about\/?$/)
    await expect(page.locator('.n-card .version')).toHaveText(String(version.version))
  })

  test('「监控概览」页展示了 CPU 与内存', async ({ page }) => {
    await login(page)
    await expect(page.locator('.n-layout-content')).toContainText(/CPU/)
    await expect(page.locator('.n-layout-content')).toContainText(/内存/)
  })

  test('「审计日志」里能看到刚才的登录记录', async ({ page }) => {
    await login(page)
    const audit = await readOk(page.request, '/auth/audit-log/list?page=1&pageSize=20')
    const items = audit.items as Array<Record<string, unknown>>
    expect(items.length, '审计日志应有记录').toBeGreaterThan(0)
    expect(items.some((it) => it.actorName === credentials.username), `应有账号 ${credentials.username} 的审计记录`).toBe(true)
  })
})
