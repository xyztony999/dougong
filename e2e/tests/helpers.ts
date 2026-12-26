import { expect, type Page } from '@playwright/test'

/**
 * 面板账号。E2E_PASSWORD 缺省值只适用于 Playwright 自己拉起的那套本地面板（首次运行时用它初始化）；
 * 接一套已经在跑的面板（E2E_BASE_URL）时，必须用 E2E_USERNAME / E2E_PASSWORD 给出它的真实账号。
 */
export const credentials = {
  username: process.env.E2E_USERNAME ?? 'e2e-admin',
  password: process.env.E2E_PASSWORD ?? 'e2e-local-only'
}

/** 管理员菜单里应当出现的页面（分组取它的 key）。少任何一个都说明菜单登记出了问题。 */
export const REQUIRED_MENU_KEYS = [
  'monitoring', 'monitoring-history', 'services', 'files', 'files-trash', 'files-quota', 'user-security', 'panel-settings',
  'panel-about', 'sites', 'certificates', 'database', 'db-tools', 'terminal', 'firewall', 'docker',
  'cron', 'cron-backup', 'env', 'security'
]

/** 菜单路径 → 前端路由登记的页面标题（router/index.ts 的 meta.title），巡检时核对顶栏。 */
export const ROUTE_TITLES: Record<string, string> = {
  '/monitoring': '系统监控',
  '/monitoring/history': '历史趋势',
  '/users': '用户管理',
  '/sessions': '在线会话',
  '/audit-logs': '审计日志',
  '/profile': '个人安全设置',
  '/settings': '面板设置',
  '/about': '关于',
  '/services': '服务管理',
  '/files': '文件管理',
  '/files/trash': '回收站',
  '/files/quota': '磁盘配额',
  '/sites': '网站管理',
  '/certificates': 'SSL 证书',
  '/databases': '数据库',
  '/db-tools': '数据库工具',
  '/firewall': '防火墙',
  '/terminal': 'Web 终端',
  '/docker': '容器管理',
  '/cron': '计划任务',
  '/cron/backup': '备份',
  '/env': '环境管理',
  '/security': '服务器安全'
}

/**
 * 这些错误码在任何环境下都不该出现：
 *   AUTH_001 / AUTH_002  会话丢了（没登录就跳到受保护页，或会话被意外吊销）
 *   INTERNAL            服务端未归类的错误——接口把异常直接漏给了用户
 * 宿主机缺少某个系统组件时，接口应返回空清单或对应的业务码，而不是 INTERNAL（v0.7 起没有 crontab、
 * nginx 等组件的机器也应全绿）。确实遇到环境导致、又确认与改动无关的 INTERNAL 时，
 * 可临时用 E2E_TOLERATE_CODES=INTERNAL 把它降为「记录但不判失败」，并先给面板提 issue。
 */
const TOLERATED = (process.env.E2E_TOLERATE_CODES ?? '').split(',').map((s) => s.trim()).filter(Boolean)
export const FATAL_CODES = ['AUTH_001', 'AUTH_002', 'INTERNAL'].filter((c) => !TOLERATED.includes(c))

/** 接口路径前缀（与后端模块挂载前缀一致）。 */
const API_PREFIX = /^\/(auth|panel|monitoring|services|files|sites|db|dbtool|terminal|firewall|docker|cron|env|app|security)\//

export interface MenuNode {
  key: string
  title: string
  path: string
  children?: MenuNode[]
}

/** 用登录页登录，并等到进入登录后的落地页（监控概览）。 */
export async function login (page: Page): Promise<void> {
  await page.goto('/login')
  await page.getByPlaceholder('用户名').fill(credentials.username)
  await page.getByPlaceholder('密码', { exact: true }).fill(credentials.password)
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await expect(page).toHaveURL(/\/monitoring\/?$/)
  await expect(page.locator('.username')).toHaveText(credentials.username)
}

export interface PageIssues {
  /** 未捕获的前端异常（pageerror）。 */
  pageErrors: string[]
  /** HTTP 5xx、或接口返回了非 JSON（比如把登录页的 HTML 当成了接口响应）。 */
  badResponses: string[]
  /** 接口路径 → 业务错误码（HTTP 200 但 code 不为 0）。 */
  apiCodes: Record<string, string>
}

/**
 * 盯着页面：记录前端未捕获异常、接口的异常响应与业务错误码。
 * 一个页面对应的请求可能在路由切换后才陆续回来，所以 take() 把截至此刻的记录整段取走，
 * 下一段从空开始。baseURL 用来只盯面板自己的接口，不盯外部资源。
 */
export function watchPage (page: Page, baseURL: string): { take: () => PageIssues } {
  const origin = new URL(baseURL).origin
  let current: PageIssues = { pageErrors: [], badResponses: [], apiCodes: {} }
  page.on('pageerror', (err) => { current.pageErrors.push(String(err)) })
  page.on('response', async (res) => {
    const url = new URL(res.url())
    if (url.origin !== origin || !API_PREFIX.test(url.pathname)) return
    const label = `${res.request().method()} ${url.pathname}`
    if (res.status() >= 500) {
      current.badResponses.push(`${label} → HTTP ${res.status()}`)
      return
    }
    if (!(res.headers()['content-type'] ?? '').includes('application/json')) {
      current.badResponses.push(`${label} → HTTP ${res.status()}，响应不是 JSON`)
      return
    }
    try {
      const env = await res.json()
      if (env.code !== 0) current.apiCodes[url.pathname] = String(env.code)
    } catch {
      current.badResponses.push(`${label} → 响应体解析失败`)
    }
  })
  return {
    take: () => {
      const out = current
      current = { pageErrors: [], badResponses: [], apiCodes: {} }
      return out
    }
  }
}
