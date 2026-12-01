/**
 * 开发代理前缀完整性 —— vite.config.ts 的 server.proxy 必须覆盖 api 层用到的全部接口前缀。
 *
 * 背景（v0.7 R2 附带缺陷）：api/app.ts 的接口全部在 /app/ 之下，但 vite.config.ts 的开发代理
 * 漏了 '/app' 前缀——npm run dev 联调时 app-mgmt 的请求直接打到 dev server（404），接口走不通。
 * 各域前缀的登记随模块新增而增长，容易漏；这里从结构上守住：api 层源码里出现的「/域/…」路径
 * 首段，每一个都要在 proxy 里有对应键。
 */
import { readdirSync, readFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { stripComments } from './support/scanSitePaths'

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..')

/** vite.config.ts 里登记的代理前缀（键形如 '/auth': {） */
const proxyKeys = new Set(
  [...stripComments(readFileSync(path.join(ROOT, 'vite.config.ts'), 'utf8')).matchAll(/'\/([A-Za-z0-9_-]+)':\s*\{/g)].map(
    (m) => m[1]
  )
)

/** api 层用到的接口首段前缀（request/postForm/downloadFile 等入参与 WS 地址里的 '/域/…' 字面量） */
const usedPrefixes = new Set<string>()
for (const name of readdirSync(path.join(ROOT, 'src', 'api'))) {
  if (!name.endsWith('.ts') || name.endsWith('.test.ts') || name.endsWith('.d.ts')) continue
  const src = stripComments(readFileSync(path.join(ROOT, 'src', 'api', name), 'utf8'))
  for (const m of src.matchAll(/['"`]\/([A-Za-z0-9_-]+)\//g)) {
    usedPrefixes.add(m[1])
  }
}

describe('vite 开发代理：api 层用到的每个接口前缀都有代理', () => {
  it('api 层确实扫到了各域前缀（扫描器自检，防正则失配空转）', () => {
    expect(usedPrefixes.size).toBeGreaterThanOrEqual(10)
    for (const expected of ['auth', 'files', 'terminal', 'docker', 'app']) {
      expect(usedPrefixes.has(expected)).toBe(true)
    }
  })

  it(`proxy 键覆盖全部使用中的前缀（当前使用：${[...usedPrefixes].sort().join(', ')}）`, () => {
    const missing = [...usedPrefixes].filter((p) => !proxyKeys.has(p))
    expect(missing).toEqual([])
  })
})
