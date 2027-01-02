import { test, expect, type Page, type Route } from '@playwright/test'
import { credentials, login } from './helpers'

/**
 * 登录后新版本提醒（panel-core v1.16，前端契约 v1.1 §11 / api-panel-core.md v3.12 D-P37/D-P38）：
 *   ① 管理员登录后弹窗渲染：标题 + 版本号对照 + 发布说明纯文本（HTML 样例不解析）+ https 外链 + 稍后 / 开始更新；
 *      点「稍后」关闭；刷新页面不再自动弹窗（登录标记只触发一次）；再次登录点「开始更新」跳 /settings?tab=update
 *      并自动发起一次 POST /panel/update/download（拦截计数，不真正下载）。
 *   ② canDownload=false：「开始更新」禁用 + 提示「需先在设置页开启在线更新」；「前往设置页」跳到更新标签、
 *      不置自动下载标记、不发起下载。
 *   ③ readonly 登录不弹窗、不发起 update-check 请求（临时创建只读账号，用例结束删除）。
 *
 * 所有面板接口经 page.route 拦截或改写，不依赖外部网络、不真正下载更新包。
 */

const UPDATE_CHECK_PATH = '/panel/system/update-check'
const UPDATE_STATUS_PATH = '/panel/update/status'
const UPDATE_DOWNLOAD_PATH = '/panel/update/download'
const CONFIG_DETAIL_PATH = '/panel/config/detail'

const CURRENT_VERSION = '0.8.3'
const LATEST_VERSION = '9.8.7'
const RELEASE_URL = 'https://github.com/dougong/dougong/releases/tag/v9.8.7'
/** 含列表与 HTML 样例：弹窗必须按纯文本渲染，不解析标签、不执行脚本 */
const RELEASE_NOTES = [
  '## v9.8.7 更新内容',
  '- 修复在线更新包校验',
  '- 新增侧栏菜单显示偏好',
  '<script>window.__xss = true</script><b>不解析 HTML</b>'
].join('\n')

interface UpdateCheckResultData {
  currentVersion: string
  latestVersion: string
  updateAvailable: boolean
  checkedAt: string
  canDownload: boolean
  releaseNotes: string
  releaseNotesTruncated: boolean
  releaseUrl: string
}

function updateCheckResult (canDownload: boolean): UpdateCheckResultData {
  return {
    currentVersion: CURRENT_VERSION,
    latestVersion: LATEST_VERSION,
    updateAvailable: true,
    checkedAt: '2027-01-02T08:00:00Z',
    canDownload,
    releaseNotes: RELEASE_NOTES,
    releaseNotesTruncated: false,
    releaseUrl: RELEASE_URL
  }
}

function envelope (data: unknown): string {
  return JSON.stringify({ code: 0, message: 'ok', data })
}

function projectBaseURL (): string {
  const base = test.info().project.use.baseURL
  if (typeof base !== 'string' || base === '') {
    throw new Error('playwright.config.ts 应设置 use.baseURL')
  }
  return base
}

/** 弹窗根定位（n-modal preset=card 带 role="dialog"；用标题元素收窄到本弹窗） */
function versionDialog (page: Page) {
  return page.locator('[role="dialog"]').filter({ has: page.locator('#new-version-dialog-title') })
}

async function fulfillUpdateCheck (route: Route, canDownload: boolean): Promise<void> {
  await route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: envelope(updateCheckResult(canDownload))
  })
}

/** 读取真实 /panel/config/detail 响应并仅把 onlineUpdate.enabled 置 true（其余字段保持真实后端形态） */
async function mockConfigOnlineEnabled (route: Route): Promise<void> {
  const response = await route.fetch()
  const body = await response.json() as { code?: unknown; data?: Record<string, unknown> | null }
  if (body.code === 0 && body.data !== undefined && body.data !== null) {
    body.data.onlineUpdate = { enabled: true, effectMode: 'immediate' }
  }
  await route.fulfill({ response, json: body })
}

/** 读取真实 /panel/update/status 响应并把在线更新置开启、任务态对齐到 idle（供自动下载判定放行） */
async function mockUpdateStatusOnlineEnabled (route: Route): Promise<void> {
  const response = await route.fetch()
  const body = await response.json() as { code?: unknown; data?: Record<string, unknown> | null }
  if (body.code === 0 && body.data !== undefined && body.data !== null) {
    body.data.onlineUpdate = { enabled: true, effectMode: 'immediate' }
    body.data.state = 'idle'
    body.data.staged = null
  }
  await route.fulfill({ response, json: body })
}

/** POST /panel/update/download 的受理响应（同 GET /panel/update/status 结构，此刻 state=downloading） */
function downloadAcceptedStatus (): Record<string, unknown> {
  return {
    onlineUpdate: { enabled: true, effectMode: 'immediate' },
    currentVersion: CURRENT_VERSION,
    state: 'downloading',
    progress: { receivedBytes: 0, totalBytes: null },
    error: null,
    migrations: [],
    staged: null,
    previous: null,
    envCheck: { supported: false, items: [] },
    source: {
      apiBaseUrl: 'https://api.github.com/repos/dougong/dougong/releases/latest',
      downloadBaseUrl: ''
    },
    lastResult: null
  }
}

test.describe('登录后新版本提醒', () => {
  test('管理员：弹窗渲染 → 稍后关闭 → 刷新不重弹 → 再次登录开始更新跳转并自动下载一次', async ({ page }) => {
    const updateCheckCalls: string[] = []
    const downloadCalls: Array<{ method: string; url: string }> = []

    await page.route(`**${UPDATE_CHECK_PATH}`, async (route) => {
      updateCheckCalls.push(route.request().method())
      await fulfillUpdateCheck(route, true)
    })
    await page.route(`**${CONFIG_DETAIL_PATH}`, mockConfigOnlineEnabled)
    await page.route(`**${UPDATE_STATUS_PATH}`, mockUpdateStatusOnlineEnabled)
    await page.route(`**${UPDATE_DOWNLOAD_PATH}`, async (route) => {
      const req = route.request()
      downloadCalls.push({ method: req.method(), url: req.url() })
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: envelope(downloadAcceptedStatus())
      })
    })

    await login(page)
    const dialog = versionDialog(page)
    await expect(dialog, '管理员登录后发现新版本应弹出提醒弹窗').toBeVisible()
    await expect(dialog.locator('#new-version-dialog-title')).toHaveText('发现新版本')
    await expect(dialog.locator('.dialog-header')).toContainText(`v${LATEST_VERSION}`)

    const versionRow = dialog.locator('.version-row')
    await expect(versionRow).toContainText('当前版本')
    await expect(versionRow).toContainText(`v${CURRENT_VERSION}`)
    await expect(versionRow).toContainText('新版本')
    await expect(versionRow).toContainText(`v${LATEST_VERSION}`)

    // 发布说明按不可信纯文本渲染：含列表与 HTML 样例原文，不产生元素、不执行脚本
    const notes = dialog.locator('.notes-text')
    await expect(notes, '应展示发布说明').toBeVisible()
    expect(await notes.textContent(), '发布说明应原样按纯文本展示（含 HTML 样例文本）').toBe(RELEASE_NOTES)
    await expect(dialog.locator('.notes-text script, .notes-text b'), '发布说明中的 HTML 不应被解析成元素').toHaveCount(0)
    expect(await page.evaluate(() => (window as unknown as Record<string, unknown>).__xss)).toBeUndefined()

    // GitHub 外链：https 地址、新窗口、noopener noreferrer
    const releaseLink = dialog.locator('a.release-link')
    await expect(releaseLink).toBeVisible()
    await expect(releaseLink).toHaveText('在 GitHub 查看')
    await expect(releaseLink).toHaveAttribute('href', RELEASE_URL)
    await expect(releaseLink).toHaveAttribute('target', '_blank')
    await expect(releaseLink).toHaveAttribute('rel', /noopener/)
    await expect(releaseLink).toHaveAttribute('rel', /noreferrer/)

    const later = dialog.getByRole('button', { name: '稍后', exact: true })
    const start = dialog.getByRole('button', { name: '开始更新', exact: true })
    await expect(later).toBeVisible()
    await expect(start).toBeVisible()
    await expect(start, 'canDownload=true 时「开始更新」应可用').toBeEnabled()
    expect(updateCheckCalls, '登录后应触发一次 update-check').toEqual(['POST'])
    expect(downloadCalls, '弹窗阶段不应发起下载').toHaveLength(0)

    // 「稍后」仅关闭本次
    await later.click()
    await expect(dialog).toBeHidden()

    // 刷新：probeCurrent 不置登录标记，不再自动弹窗、不再发 update-check
    await page.reload()
    await expect(page.locator('.username')).toHaveText(credentials.username)
    await page.waitForTimeout(600)
    await expect(dialog, '刷新后不应再次自动弹窗').toBeHidden()
    expect(updateCheckCalls, '刷新页面不应重复触发 update-check（登录标记只消费一次）').toEqual(['POST'])

    // 重新登录再次触发弹窗，点「开始更新」→ 跳设置页更新标签并自动发起一次下载
    await page.getByRole('button', { name: '登出', exact: true }).click()
    await expect(page).toHaveURL(/\/login$/)
    await login(page)
    await expect(dialog, '再次登录后应重新弹出新版本提醒').toBeVisible()
    expect(updateCheckCalls, '再次登录应再次触发一次 update-check').toEqual(['POST', 'POST'])
    await expect(start, '重新登录后的弹窗「开始更新」应可用').toBeEnabled()
    await start.click()

    await expect(page).toHaveURL(/\/settings\?tab=update$/)
    await expect(page.locator('#settings-tab-update')).toHaveAttribute('aria-selected', 'true')
    await expect(page.locator('#settings-panel-update')).toBeVisible()
    await expect(page.getByTestId('update-check-card')).toBeVisible()
    await expect.poll(() => downloadCalls.length, {
      message: '跳转设置页后应自动发起一次下载请求',
      timeout: 10_000
    }).toBe(1)
    expect(downloadCalls[0].method).toBe('POST')
    expect(new URL(downloadCalls[0].url).pathname).toBe(UPDATE_DOWNLOAD_PATH)
    await page.waitForTimeout(600)
    expect(downloadCalls, '自动下载只发起一次').toHaveLength(1)
  })

  test('canDownload=false：开始更新禁用并提示；前往设置页跳转更新标签且不发起下载', async ({ page }) => {
    const downloadCalls: string[] = []
    let statusCalls = 0

    await page.route(`**${UPDATE_CHECK_PATH}`, async (route) => {
      await fulfillUpdateCheck(route, false)
    })
    await page.route(`**${CONFIG_DETAIL_PATH}`, mockConfigOnlineEnabled)
    await page.route(`**${UPDATE_STATUS_PATH}`, async (route) => {
      statusCalls += 1
      await mockUpdateStatusOnlineEnabled(route)
    })
    await page.route(`**${UPDATE_DOWNLOAD_PATH}`, async (route) => {
      downloadCalls.push(route.request().method())
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: envelope(downloadAcceptedStatus())
      })
    })

    await login(page)
    const dialog = versionDialog(page)
    await expect(dialog).toBeVisible()

    const start = dialog.getByRole('button', { name: '开始更新', exact: true })
    await expect(start, 'canDownload=false 时「开始更新」应禁用').toBeDisabled()
    await expect(dialog.getByText('需先在设置页开启在线更新', { exact: true })).toBeVisible()
    const goSettings = dialog.getByRole('button', { name: '前往设置页', exact: true })
    await expect(goSettings).toBeVisible()
    await expect(dialog.getByRole('button', { name: '稍后', exact: true })).toBeVisible()
    expect(downloadCalls, '弹窗阶段不应发起下载').toHaveLength(0)

    await goSettings.click()
    await expect(dialog).toBeHidden()
    await expect(page).toHaveURL(/\/settings\?tab=update$/)
    await expect(page.locator('#settings-tab-update')).toHaveAttribute('aria-selected', 'true')
    await expect(page.locator('#settings-panel-update')).toBeVisible()
    await expect(page.getByTestId('update-check-card')).toBeVisible()
    await expect.poll(() => statusCalls, {
      message: '设置页更新卡应拉取 update/status',
      timeout: 10_000
    }).toBeGreaterThanOrEqual(1)
    await page.waitForTimeout(600)
    expect(downloadCalls, '「前往设置页」仅跳转，不置自动下载标记、不发起下载').toHaveLength(0)
  })

  test('readonly 登录：不弹窗、不发起 update-check 请求', async ({ page, request }) => {
    const base = projectBaseURL()
    const username = `e2e_ro_${Date.now()}`
    const password = 'e2e-readonly-pass-1'

    // 管理员经接口创建临时只读账号（用例结束删除）
    const loginRes = await request.post(`${base}/auth/session/login`, {
      headers: { Origin: base },
      data: { username: credentials.username, password: credentials.password }
    })
    expect(loginRes.status(), '管理员经接口登录的 HTTP 状态').toBe(200)
    const loginBody = await loginRes.json() as { code: unknown; message?: string; data?: { csrfToken?: unknown } }
    expect(loginBody.code, `管理员经接口登录应成功（${loginBody.message ?? ''}）`).toBe(0)
    const csrf = loginBody.data?.csrfToken
    expect(typeof csrf, '管理员登录应返回 CSRF token').toBe('string')

    const createRes = await request.post(`${base}/auth/user/create`, {
      headers: { Origin: base, 'X-CSRF-Token': String(csrf) },
      data: { username, password, role: 'readonly' }
    })
    const createBody = await createRes.json() as { code: unknown; message?: string; data?: { id?: unknown } }
    expect(createBody.code, `创建只读临时账号应成功（${createBody.message ?? ''}）`).toBe(0)
    const userId = createBody.data?.id
    expect(typeof userId, '创建只读账号应返回用户 ID').toBe('number')

    let updateCheckCalls = 0
    await page.route(`**${UPDATE_CHECK_PATH}`, async (route) => {
      updateCheckCalls += 1
      // 若只读账号错误地发起了请求，返回新版本响应以暴露弹窗回归
      await fulfillUpdateCheck(route, true)
    })

    try {
      await page.goto('/login')
      await page.getByPlaceholder('用户名').fill(username)
      await page.getByPlaceholder('密码', { exact: true }).fill(password)
      await page.getByRole('button', { name: '登录', exact: true }).click()
      await expect(page).toHaveURL(/\/monitoring\/?$/)
      await expect(page.locator('.username')).toHaveText(username)
      await page.waitForTimeout(800)
      expect(updateCheckCalls, '只读账号登录后不应发起 update-check 请求').toBe(0)
      await expect(versionDialog(page), '只读账号登录后不应弹出新版本提醒').toBeHidden()
    } finally {
      const deleteRes = await request.post(`${base}/auth/user/delete`, {
        headers: { Origin: base, 'X-CSRF-Token': String(csrf) },
        data: { userId }
      })
      const deleteBody = await deleteRes.json() as { code: unknown; message?: string }
      expect(deleteBody.code, `清理只读临时账号应成功（${deleteBody.message ?? ''}）`).toBe(0)
    }
  })
})
