import { test, expect, type Page } from '@playwright/test'
import { login } from './helpers'

/**
 * 侧栏菜单显示偏好（panel-core v0.8.2，api-panel-core.md v3.11 D-P35/D-P36）：
 * 设置页「菜单显示」卡片（Card 10）里关闭一个菜单开关即保存；对应侧栏菜单项立刻消失；
 * 点「显示全部」恢复后菜单重新出现。
 *
 * 通过 data-testid 定位卡内开关、通过可访问角色（menuitem / switch / button）定位侧栏与按钮，
 * 不依赖具体的样式类名。
 */

const HIDDEN_MENU_KEY = 'env'
const HIDDEN_MENU_TITLE = '环境管理'

/**
 * 直接经接口把当前账号的隐藏菜单偏好清空（「显示全部」），用于用例开始前对齐基线
 * 与失败后的兜底清理，避免写操作残留影响其他用例。
 * POST 需要会话 Cookie（page.request 共享）+ X-CSRF-Token + 同源 Origin。
 */
async function resetMenuPrefs (page: Page): Promise<void> {
  const current = await page.request.get('/auth/session/current')
  expect(current.status(), '读取当前会话的 HTTP 状态').toBe(200)
  const currentBody = await current.json() as { code: unknown; data?: { csrfToken?: unknown } }
  expect(currentBody.code, '读取当前会话').toBe(0)
  const csrf = currentBody.data?.csrfToken
  expect(typeof csrf, '会话应返回 CSRF token').toBe('string')

  const baseURL = test.info().project.use.baseURL
  expect(baseURL, 'playwright.config.ts 应设置 baseURL').toBeTruthy()
  const res = await page.request.post('/panel/menu-prefs/update', {
    headers: {
      'X-CSRF-Token': String(csrf),
      Origin: new URL(baseURL as string).origin
    },
    data: { hidden: [], clearAll: true }
  })
  expect(res.status(), '重置菜单显示偏好的 HTTP 状态').toBe(200)
  const body = await res.json() as { code: unknown; message?: string }
  expect(body.code, `重置菜单显示偏好应成功（${body.message ?? ''}）`).toBe(0)
}

function isMenuPrefsUpdate (url: string, method: string): boolean {
  return method === 'POST' && url.includes('/panel/menu-prefs/update')
}

test.describe('侧栏菜单显示偏好', () => {
  test.afterEach(async ({ page }) => {
    // 无论用例成败都尽量把偏好恢复为「全部显示」，不把隐藏状态留给后面的用例。
    try {
      await resetMenuPrefs(page)
    } catch {
      // 用例在登录前就失败时没有会话，忽略清理失败。
    }
  })

  test('设置页隐藏一个侧栏菜单项后侧栏消失，「显示全部」后恢复', async ({ page }) => {
    await login(page)

    // 先从干净基线开始（可重复运行；上一轮异常中断也不会让目标菜单已经隐藏）。
    await resetMenuPrefs(page)
    await page.goto('/settings')
    await expect(page).toHaveURL(/\/settings\/?$/)

    const card = page.getByTestId('menu-visibility-card')
    await expect(card, '设置页应显示「菜单显示」卡片').toBeVisible()
    await expect(card, '应显示 Card 10 标题').toContainText('菜单显示')

    const sidebarItem = page.getByRole('menuitem', { name: HIDDEN_MENU_TITLE, exact: true })
    await expect(sidebarItem, '隐藏前侧栏应有该菜单项').toBeVisible()

    const menuSwitch = card.getByTestId(`menu-visibility-switch-${HIDDEN_MENU_KEY}`)
    await expect(menuSwitch, '菜单显示卡片应有对应开关').toBeVisible()
    await expect(menuSwitch, '默认应处于显示（开启）状态').toHaveAttribute('aria-checked', 'true')

    // 关闭开关：每次切换即保存（无独立保存按钮），等 POST /panel/menu-prefs/update 返回。
    const hideResponse = page.waitForResponse((res) =>
      isMenuPrefsUpdate(res.url(), res.request().method())
    )
    await menuSwitch.click()
    const hideRes = await hideResponse
    expect(hideRes.status(), '保存隐藏偏好的 HTTP 状态').toBe(200)
    const hideBody = await hideRes.json() as { code: unknown; message?: string; data?: { hidden?: unknown } }
    expect(hideBody.code, `保存隐藏偏好应成功（${hideBody.message ?? ''}）`).toBe(0)
    expect(hideBody.data?.hidden, '服务端应记录该菜单项已隐藏').toEqual([HIDDEN_MENU_KEY])

    await expect(menuSwitch, '保存成功后开关应为关闭').toHaveAttribute('aria-checked', 'false')
    await expect(sidebarItem, '隐藏后对应侧栏菜单项应消失').toHaveCount(0)

    // 「显示全部」：清空隐藏集合，菜单项重新出现。
    const showAll = card.getByRole('button', { name: '显示全部' })
    await expect(showAll, '有隐藏项后「显示全部」应可用').toBeEnabled()
    const restoreResponse = page.waitForResponse((res) =>
      isMenuPrefsUpdate(res.url(), res.request().method())
    )
    await showAll.click()
    const restoreRes = await restoreResponse
    expect(restoreRes.status(), '恢复全部显示的 HTTP 状态').toBe(200)
    const restoreBody = await restoreRes.json() as { code: unknown; message?: string; data?: { hidden?: unknown } }
    expect(restoreBody.code, `恢复全部显示应成功（${restoreBody.message ?? ''}）`).toBe(0)
    expect(restoreBody.data?.hidden, '恢复后隐藏集合应为空').toEqual([])

    await expect(menuSwitch, '恢复后开关应回到开启').toHaveAttribute('aria-checked', 'true')
    await expect(sidebarItem, '恢复后对应侧栏菜单项应重新出现').toBeVisible()
  })
})
