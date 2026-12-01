import { defineConfig, devices } from '@playwright/test'
import { existsSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'

const repoRoot = resolve(__dirname, '..')

/**
 * 测哪一套面板：
 *  - 给了 E2E_BASE_URL：用已经在跑的面板（CI 里是 install.sh 装好的那套），账号用
 *    E2E_USERNAME / E2E_PASSWORD；
 *  - 没给：Playwright 自己把面板拉起来。二进制取 E2E_BINARY（缺省 backend/ 下 go build 的产物），
 *    数据目录是临时目录（E2E_DATA_DIR 可改），首次运行时初始化账号。
 */
const externalBaseURL = process.env.E2E_BASE_URL
const port = process.env.E2E_PORT ?? '18687'
const baseURL = externalBaseURL ?? `http://127.0.0.1:${port}`
const binary = process.env.E2E_BINARY ??
  join(repoRoot, 'backend', process.platform === 'win32' ? 'dougong.exe' : 'dougong')
const dataDir = process.env.E2E_DATA_DIR ?? join(tmpdir(), 'dougong-e2e')

if (!externalBaseURL && !existsSync(binary)) {
  throw new Error(
    `找不到面板二进制 ${binary}。在仓库根执行 make e2e 会先构建再运行；` +
      '也可以用 E2E_BINARY 指定二进制路径，或用 E2E_BASE_URL 指向一套已经在跑的面板。'
  )
}

// Windows 上命令经 cmd.exe 执行，路径用双引号；其他平台经 /bin/sh，用单引号。
const quote = (s: string) => (process.platform === 'win32' ? `"${s}"` : `'${s}'`)

export default defineConfig({
  testDir: './tests',
  // 串行执行：用例共用同一套面板，并行会让登录失败计数这类状态互相干扰。
  fullyParallel: false,
  workers: 1,
  retries: process.env.CI ? 1 : 0,
  timeout: 60_000,
  expect: { timeout: 10_000 },
  reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : [['list']],
  use: {
    baseURL,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    // 本机没有 Playwright 自带的 Chromium 时，可以指定系统浏览器，例如 E2E_BROWSER_CHANNEL=msedge。
    channel: process.env.E2E_BROWSER_CHANNEL || undefined
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  globalSetup: './tests/global-setup.ts',
  webServer: externalBaseURL
    ? undefined
    : {
        command: `${quote(binary)} start -config ${quote(join(dataDir, 'dougong.json'))}`,
        url: `${baseURL}/auth/init/check`,
        reuseExistingServer: true,
        timeout: 60_000,
        stderr: 'pipe',
        env: {
          ...process.env,
          // 固定端口（否则面板安装时随机取高位端口），数据落到临时目录，不碰开发机上的正式数据。
          DOUGONG_ADDR: `127.0.0.1:${port}`,
          DOUGONG_DB_PATH: join(dataDir, 'dougong.db')
        }
      }
})
