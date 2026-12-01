import { test, expect } from '@playwright/test'
import { credentials, login } from './helpers'

const loginButton = (page: import('@playwright/test').Page) =>
  page.getByRole('button', { name: '登录', exact: true })

test.describe('登录', () => {
  test('没登录时访问受保护页面会回到登录页', async ({ page }) => {
    const res = await page.goto('/monitoring')
    expect(res?.status(), '入口页面的 HTTP 状态').toBeLessThan(400)
    await expect(page).toHaveURL(/\/login$/)
    await expect(page.getByText('登录斗拱面板')).toBeVisible()
  })

  test('空表单与错误密码都进不去，正确密码进入监控概览', async ({ page }) => {
    await page.goto('/login')

    await loginButton(page).click()
    await expect(page.getByText('请输入用户名')).toBeVisible()
    await expect(page).toHaveURL(/\/login$/)

    await page.getByPlaceholder('用户名').fill(credentials.username)
    await page.getByPlaceholder('密码', { exact: true }).fill('this-password-is-wrong')
    await loginButton(page).click()
    await expect(page.getByText('用户名或密码错误')).toBeVisible()
    await expect(page).toHaveURL(/\/login$/)

    await page.getByPlaceholder('密码', { exact: true }).fill(credentials.password)
    await loginButton(page).click()
    await expect(page).toHaveURL(/\/monitoring\/?$/)
    await expect(page.locator('.username')).toHaveText(credentials.username)
  })

  test('会话在刷新后保持；登出后受保护页面进不去', async ({ page }) => {
    await login(page)

    await page.reload()
    await expect(page).toHaveURL(/\/monitoring\/?$/)
    await expect(page.locator('.username')).toHaveText(credentials.username)

    await page.getByRole('button', { name: '登出' }).click()
    await expect(page).toHaveURL(/\/login$/)

    await page.goto('/settings')
    await expect(page).toHaveURL(/\/login$/)
  })
})
