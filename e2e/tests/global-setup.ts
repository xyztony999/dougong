import type { FullConfig } from '@playwright/test'
import { credentials } from './helpers'

/**
 * 测试开跑前，确认面板上有一套能用的管理员账号：
 *   - 面板还没初始化：用给定账号初始化（Playwright 自己拉起的面板就是这种情况）；
 *   - 已经初始化：确认给定账号能登录，不能就直说怎么办，别等到用例里才莫名失败。
 *
 * 这里的成功登录还会把该账号的登录失败计数清零，所以后面用例里故意输错密码不会累积到锁定。
 */
export default async function globalSetup (config: FullConfig): Promise<void> {
  // 基址在项目级配置里（playwright.config.ts 的 use.baseURL）；只有一个项目。
  const baseURL = config.projects[0]?.use.baseURL
  if (!baseURL) throw new Error('playwright.config.ts 没有设置 use.baseURL')

  const call = async (method: 'GET' | 'POST', path: string, body?: unknown): Promise<{ code: unknown; message?: string }> => {
    const res = await fetch(baseURL + path, {
      method,
      headers: { Accept: 'application/json', 'Content-Type': 'application/json', Origin: baseURL },
      body: body === undefined ? undefined : JSON.stringify(body)
    })
    return await res.json() as { code: unknown; message?: string }
  }

  const hint = '用 E2E_USERNAME / E2E_PASSWORD 指定这套面板的管理员账号；如果用的是临时数据目录，也可以删掉它（E2E_DATA_DIR）让面板重新初始化'

  const check = await call('GET', '/auth/init/check')
  if (check.code !== 0) {
    throw new Error(`读不到面板的初始化状态（${baseURL}/auth/init/check 返回 code=${check.code} ${check.message ?? ''}）`)
  }
  const initialized = (check as { data?: { initialized?: boolean } }).data?.initialized === true
  if (!initialized) {
    const wizard = await call('POST', '/auth/init/wizard', { username: credentials.username, password: credentials.password })
    if (wizard.code !== 0) {
      throw new Error(`初始化面板失败：code=${wizard.code} ${wizard.message ?? ''}`)
    }
    return
  }
  const login = await call('POST', '/auth/session/login', { username: credentials.username, password: credentials.password })
  if (login.code !== 0) {
    throw new Error(
      `面板已经初始化，但账号 ${credentials.username} 登录失败（code=${login.code} ${login.message ?? ''}）。${hint}`
    )
  }
}
