import { test, expect, type Page } from '@playwright/test'
import { FATAL_CODES, REQUIRED_MENU_KEYS, ROUTE_TITLES, login, watchPage, type MenuNode } from './helpers'

interface Leaf {
  key: string
  title: string
  path: string
  /** 所属的侧栏分组标题（一级菜单没有）。 */
  group?: string
}

/** 把菜单树摊平成叶子页面；分组本身没有页面，不下发路由。 */
function leavesOf (items: MenuNode[], group?: string): Leaf[] {
  return items.flatMap((it) =>
    it.children?.length
      ? leavesOf(it.children, it.title)
      : it.path
        ? [{ key: it.key, title: it.title, path: it.path, group }]
        : [])
}

/** 菜单树里的全部键，分组（如「用户与安全」）也算。 */
function allKeysOf (items: MenuNode[]): string[] {
  return items.flatMap((it) => [it.key, ...allKeysOf(it.children ?? [])])
}

/** 在侧栏上点开一个页面：分组里的子项先把分组展开再点。 */
async function openMenuItem (page: Page, leaf: Leaf): Promise<void> {
  const sidebar = page.locator('.n-layout-sider .n-menu')
  const item = sidebar.getByText(leaf.title, { exact: true })
  if (await item.isVisible()) {
    await item.click()
    return
  }
  if (!leaf.group) throw new Error(`侧栏里找不到「${leaf.title}」`)
  await sidebar.getByText(leaf.group, { exact: true }).click()
  await expect(item).toBeVisible()
  await item.click()
}

test('侧栏上的每个页面都能点开、标题正确，且没有未处理的错误', async ({ page }) => {
  test.setTimeout(180_000)
  const baseURL = test.info().project.use.baseURL!
  await login(page)

  const menu = await (await page.request.get('/panel/menu/list')).json()
  expect(menu.code).toBe(0)
  const leaves = leavesOf(menu.data.items as MenuNode[])
  // 少任何一个都说明菜单登记出了问题；以后后端新增菜单页会自动纳入巡检。
  expect(allKeysOf(menu.data.items as MenuNode[])).toEqual(expect.arrayContaining(REQUIRED_MENU_KEYS))
  test.info().annotations.push({ type: '巡检页面', description: leaves.map((l) => `${l.title} → ${l.path}`).join('；') })

  const issues = watchPage(page, baseURL)
  // 等「监控概览」自己的首轮请求落定，再开始逐页记录。
  await page.waitForLoadState('networkidle')
  issues.take()

  const problems: string[] = []
  const degraded: string[] = []
  for (const leaf of leaves) {
    await test.step(`${leaf.title} ${leaf.path}`, async () => {
      await openMenuItem(page, leaf)
      await expect(page, '地址栏应切到该页面').toHaveURL(new RegExp(`${leaf.path}/?$`))
      // 数据库一族的页面顶栏是面包屑（如「数据库/」带分隔符），所以按「包含标题」核对。
      await expect(page.locator('.header-title'), '顶栏标题应是该页面的路由标题')
        .toContainText(ROUTE_TITLES[leaf.path] ?? /\S+/)
      // 等这一页自己的请求回来（没有长连接的页面很快；有长连接的页面最多等 5 秒）。
      await page.waitForLoadState('networkidle', { timeout: 5_000 }).catch(() => {})

      const body = (await page.locator('.n-layout-content').innerText()).trim()
      if (body.length === 0) problems.push(`${leaf.path}：页面主体是空白的`)

      const seen = issues.take()
      for (const e of seen.pageErrors) problems.push(`${leaf.path}：前端未捕获异常 ${e}`)
      for (const b of seen.badResponses) problems.push(`${leaf.path}：接口响应异常 ${b}`)
      for (const [path, code] of Object.entries(seen.apiCodes)) {
        if (FATAL_CODES.includes(code)) problems.push(`${leaf.path}：接口 ${path} 返回 ${code}`)
        else degraded.push(`${path} → ${code}`)
      }
    })
  }

  console.log(`巡检了 ${leaves.length} 个侧栏页面：${leaves.map((l) => l.path).join(' ')}`)
  if (degraded.length > 0) {
    // 宿主机缺少对应组件时（没有 Docker、ufw、systemd……），页面如实显示不可用，不算失败；列出来供参考。
    const summary = [...new Set(degraded)].join('；')
    console.log(`环境相关接口返回的业务码（不计失败）：${summary}`)
    test.info().annotations.push({ type: '环境相关接口返回的业务码', description: summary })
  }
  expect(problems, '巡检中发现的问题').toEqual([])
})
