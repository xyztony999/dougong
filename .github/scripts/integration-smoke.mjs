#!/usr/bin/env node
// 集成冒烟：对着 install.sh 装好的面板走一遍真实链路（零依赖，Node 20+）。
//
// 只读为主，写操作限定在「装完面板后用户必做的几步」：初始化、登录、建一个静态站点并
// 确认 nginx 真的把它服出来、确认证书扫描能纳管存量证书、让面板连上 MySQL / Redis。
// 外围功能（环境装包、Python 项目、容器、备份执行）不在这里测——见工作流说明。
//
// 用法：node .github/scripts/integration-smoke.mjs
// 环境变量（由 integration-env.sh 写出）：
//   SMOKE_BASE_URL              面板地址，必填
//   SMOKE_SYSTEMD / SMOKE_DBUS  1 = 该能力可用（对应步骤真实执行），否则跳过并写明原因
//   SMOKE_DB_USER / SMOKE_DB_PASS / SMOKE_REDIS_PASS   数据库账号
//   SMOKE_ADMIN_USER / SMOKE_ADMIN_PASSWORD            面板管理员账号；面板未初始化时用它初始化。
//                                缺省用户名 admin，密码每次随机生成。
//
// 退出码：0 全部通过或跳过；1 有步骤失败；2 参数不对。
import { randomBytes } from 'node:crypto'
import { execFileSync } from 'node:child_process'
import { appendFileSync, existsSync } from 'node:fs'

const SITE_DOMAIN = 'smoke.dougong.test'
const SITE_PORT = 18081
const SITE_ROOT = '/var/www/dougong-smoke'
const NGINX_MARKER = 'dougong-integration-smoke'
const TLS_DOMAIN = 'tls.dougong.test'
const TLS_CERT_PATH = '/etc/nginx/ssl/dougong-smoke.crt'
const READONLY_USER = 'smoke-readonly'
// 管理员菜单里应当出现的页面（分组取它的 key）。少任何一个都说明菜单登记出了问题。
const REQUIRED_MENU_KEYS = [
  'monitoring', 'monitoring-history', 'services', 'files', 'files-trash', 'user-security', 'panel-settings',
  'panel-about', 'sites', 'certificates', 'database', 'db-tools', 'terminal', 'firewall', 'docker',
  'cron', 'cron-backup', 'env'
]

const baseUrl = (process.env.SMOKE_BASE_URL ?? '').replace(/\/+$/, '')
const capability = (name) => process.env[name] === '1'
const adminUser = process.env.SMOKE_ADMIN_USER ?? 'admin'
const adminPassword = process.env.SMOKE_ADMIN_PASSWORD ?? randomBytes(16).toString('hex')

if (!/^https?:\/\/[^/]+$/.test(baseUrl)) {
  console.error('SMOKE_BASE_URL 没有设置或不是 http(s)://主机:端口 的形式。先运行 integration-env.sh，或手动指定。')
  process.exit(2)
}

// ---------------------------------------------------------------- 结果记录

const results = []
let failed = 0

function record (status, name, detail) {
  results.push({ status, name, detail })
  console.log(`${status.padEnd(4)}  ${name}${detail ? ` — ${detail}` : ''}`)
}

class StepFailure extends Error {}

// step 运行一步；断言失败记为 FAIL 并返回 false，不抛出，后续步骤照常运行。
async function step (name, fn) {
  try {
    const detail = await fn()
    record('PASS', name, detail ?? '')
    return true
  } catch (err) {
    if (err instanceof StepFailure) {
      failed++
      record('FAIL', name, err.message)
      return false
    }
    throw err
  }
}

function check (condition, message) {
  if (!condition) throw new StepFailure(message)
}

function same (actual, expected, what) {
  if (String(actual) !== String(expected)) {
    throw new StepFailure(`${what}：期望 ${JSON.stringify(expected)}，实际 ${JSON.stringify(actual)}`)
  }
}

// ---------------------------------------------------------------- 面板 API 会话

// 会话 = Cookie 罐 + CSRF 令牌。面板的变更类接口要求 X-CSRF-Token 与 Origin 同源。
class Session {
  constructor () {
    this.cookies = new Map()
    this.csrf = ''
  }

  absorb (res) {
    // Node 20 起的 getSetCookie 会把多条 Set-Cookie 分开返回。
    const raw = typeof res.headers.getSetCookie === 'function'
      ? res.headers.getSetCookie()
      : [res.headers.get('set-cookie')].filter(Boolean)
    for (const line of raw) {
      const [pair, ...attrs] = line.split(';')
      const eq = pair.indexOf('=')
      const name = pair.slice(0, eq).trim()
      const maxAge = attrs.map((a) => a.trim()).find((a) => /^max-age=/i.test(a))
      if (maxAge !== undefined && Number(maxAge.split('=')[1]) <= 0) {
        this.cookies.delete(name) // 登出时服务端用 Max-Age=0 清 Cookie
      } else {
        this.cookies.set(name, pair.slice(eq + 1).trim())
      }
    }
  }

  // api 返回包络：{ code, message, data }。面板一律 HTTP 200，成败看 code。
  async api (method, path, { body, query, withCsrf = true } = {}) {
    const url = new URL(path, baseUrl)
    for (const [k, v] of Object.entries(query ?? {})) url.searchParams.set(k, String(v))
    const headers = { Accept: 'application/json', Origin: baseUrl }
    if (this.cookies.size > 0) {
      headers.Cookie = [...this.cookies].map(([k, v]) => `${k}=${v}`).join('; ')
    }
    if (method === 'POST' && withCsrf && this.csrf) headers['X-CSRF-Token'] = this.csrf
    if (body !== undefined) headers['Content-Type'] = 'application/json'
    let res
    try {
      res = await fetch(url, {
        method,
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
        redirect: 'manual'
      })
    } catch (err) {
      // 面板没起来、端口不对……把网络层错误说成人话，而不是甩一堆堆栈。
      // Node 对回环地址的连接失败会包成 AggregateError（里层才是 ECONNREFUSED 之类），所以多挖一层。
      const cause = err?.cause
      const reason = cause?.code ?? cause?.errors?.[0]?.code ?? cause?.message ?? err?.message ?? String(err)
      throw new StepFailure(`${method} ${path}：连上面板失败（${reason}）`)
    }
    this.absorb(res)
    const text = await res.text()
    let env
    try {
      env = JSON.parse(text)
    } catch {
      throw new StepFailure(`${method} ${path}：响应不是 JSON（HTTP ${res.status}）：${text.slice(0, 160)}`)
    }
    return { status: res.status, code: String(env.code), message: env.message, data: env.data }
  }

  async ok (method, path, options) {
    const res = await this.api(method, path, options)
    check(res.code === '0', `${method} ${path}：期望 code=0，实际 ${res.code} ${res.message ?? ''}`)
    return res.data
  }
}

async function loginAs (username, password) {
  const s = new Session()
  const data = await s.ok('POST', '/auth/session/login', { body: { username, password } })
  check(typeof data.csrfToken === 'string' && data.csrfToken.length > 0, '登录响应里没有 csrfToken')
  s.csrf = data.csrfToken
  return { session: s, user: data.user }
}

// 直接请求 nginx（不经面板），确认面板写出的配置真的被 nginx 服出来了。
async function nginxServes (url) {
  const res = await fetch(url, { redirect: 'manual' })
  const body = await res.text()
  check(res.status === 200 && body.includes(NGINX_MARKER),
    `GET ${url}：HTTP ${res.status}，正文${body.includes(NGINX_MARKER) ? '含' : '不含'}标记`)
}

const flattenKeys = (items) => (items ?? []).flatMap((it) => [it.key, ...flattenKeys(it.children)])

// ---------------------------------------------------------------- 主流程

async function main () {
  const anonymous = new Session()
  let admin = null

  // ---- 初始化与登录 ----

  if (!await step('面板可访问（GET /auth/init/check）', async () => {
    const data = await anonymous.ok('GET', '/auth/init/check')
    return `initialized=${data.initialized}`
  })) {
    return // 面板都访问不到，后面的步骤没有意义
  }

  const init = await anonymous.ok('GET', '/auth/init/check')
  if (init.initialized) {
    record('SKIP', '初始化向导', '面板已初始化，直接用给定账号登录')
  } else {
    await step('初始化向导创建管理员（POST /auth/init/wizard）', async () => {
      const data = await anonymous.ok('POST', '/auth/init/wizard', { body: { username: adminUser, password: adminPassword } })
      check(data.user?.role === 'admin', `初始化出的账号角色应为 admin，实际 ${data.user?.role}`)
      return `用户 ${data.user.username}`
    })
  }

  if (!await step('密码登录（POST /auth/session/login）', async () => {
    const { session, user } = await loginAs(adminUser, adminPassword)
    check(user.role === 'admin', `登录账号的角色应为 admin，实际 ${user.role}`)
    admin = session
    return `用户 ${user.username}（${user.role}）`
  })) {
    return // 登不上，后面都做不了
  }

  await step('错误密码被拒绝', async () => {
    const bad = new Session()
    const res = await bad.api('POST', '/auth/session/login', { body: { username: adminUser, password: 'definitely-wrong-' + randomBytes(6).toString('hex') } })
    same(res.code, 'AUTH_005', '错误密码应返回')
    return '返回 AUTH_005'
  })

  await step('变更类接口没有 CSRF 令牌时被拒绝', async () => {
    const res = await admin.api('POST', '/sites/site/create', { withCsrf: false, body: {} })
    same(res.code, 'AUTH_003', '缺 CSRF 令牌应返回')
    return '返回 AUTH_003'
  })

  // ---- 菜单 ----

  await step('管理员菜单包含全部已登记页面（GET /panel/menu/list）', async () => {
    const data = await admin.ok('GET', '/panel/menu/list')
    const keys = flattenKeys(data.items)
    const missing = REQUIRED_MENU_KEYS.filter((k) => !keys.includes(k))
    check(missing.length === 0, `菜单里缺少：${missing.join('、')}`)
    return `${data.items.length} 个顶层项，${keys.length} 个页面`
  })

  // ---- 建站：面板写配置 → nginx -t → 重载 → 真的能访问 ----

  let siteCreated = false
  siteCreated = await step(`创建静态站点 ${SITE_DOMAIN}（POST /sites/site/create）`, async () => {
    const data = await admin.ok('POST', '/sites/site/create', {
      body: { type: 'static', serverNames: [SITE_DOMAIN], listen: `127.0.0.1:${SITE_PORT}`, root: SITE_ROOT }
    })
    check(typeof data.siteId === 'string' && data.siteId.length > 0, `没有返回 siteId：${JSON.stringify(data)}`)
    // 面板把新建站点的配置写成 dougong-<主域名>.conf，落在首个可写的惯例目录里。
    check(data.sourceFile?.endsWith(`dougong-${SITE_DOMAIN}.conf`),
      `配置文件应写成 dougong-${SITE_DOMAIN}.conf，实际 ${data.sourceFile}`)
    check(existsSync(data.sourceFile), `配置文件不存在：${data.sourceFile}`)
    return data.sourceFile
  })

  if (siteCreated) {
    await step('nginx 已加载面板写出的站点配置', async () => {
      await nginxServes(`http://127.0.0.1:${SITE_PORT}/`)
      return `http://127.0.0.1:${SITE_PORT}/ 返回了站点根目录的页面`
    })

    await step('站点列表能看到新建的站点（GET /sites/site/list）', async () => {
      const data = await admin.ok('GET', '/sites/site/list')
      check(data.nginxAvailable === true, '站点列表应报告 nginx 可用')
      check((data.items ?? []).some((s) => (s.serverNames ?? []).includes(SITE_DOMAIN)), `列表里没有 ${SITE_DOMAIN}`)
      return `${data.items.length} 个站点`
    })
  }

  await step('建站参数在服务端被校验（域名含分号应被拒绝）', async () => {
    const res = await admin.api('POST', '/sites/site/create', {
      body: { type: 'static', serverNames: ['bad;injection'], listen: `127.0.0.1:${SITE_PORT + 1}`, root: SITE_ROOT }
    })
    same(res.code, 'SITE_007', '非法域名应返回')
    return '返回 SITE_007'
  })

  // ---- 证书扫描：预置的 HTTPS 站点引用了一张自签证书，面板扫描时应把它纳管进来 ----

  await step('证书扫描纳管存量证书（GET /sites/cert/list）', async () => {
    const data = await admin.ok('GET', '/sites/cert/list')
    const hit = (data.items ?? []).find((c) => c.originPath === TLS_CERT_PATH)
    check(hit, `证书列表里没有来源为 ${TLS_CERT_PATH} 的证书；现有 ${(data.items ?? []).length} 条`)
    same(hit.source, 'imported', '存量证书的来源应为')
    check((hit.domains ?? []).includes(TLS_DOMAIN), `证书的域名里应有 ${TLS_DOMAIN}，实际 ${JSON.stringify(hit.domains)}`)
    return `${hit.primaryDomain}（${hit.source}）`
  })

  // ---- 数据库：发现 → 保存凭据（面板用客户端真实连一次）→ 读状态 ----

  const instances = {}
  if (await step('发现 MySQL 与 Redis 实例（POST /db/instance/rescan）', async () => {
    await admin.ok('POST', '/db/instance/rescan')
    const data = await admin.ok('GET', '/db/instance/list')
    for (const engine of ['mysql', 'redis']) {
      const item = (data.items ?? []).find((i) => i.engine === engine && i.connMode === 'tcp')
      check(item, `实例列表里没有 ${engine}；实际 ${JSON.stringify((data.items ?? []).map((i) => i.engine))}`)
      check(item.connState === 'reachable', `${engine} 实例应可达，实际状态 ${item.connState}`)
      instances[engine] = item
    }
    return `mysql #${instances.mysql.id}、redis #${instances.redis.id}`
  })) {
    await step('面板连上 MySQL（保存凭据 + 读取状态与库清单）', async () => {
      const cred = await admin.ok('POST', '/db/instance/credentials', {
        body: { instanceId: instances.mysql.id, username: process.env.SMOKE_DB_USER, password: process.env.SMOKE_DB_PASS }
      })
      check(cred.connState === 'reachable', `保存凭据后连接状态应为 reachable，实际 ${cred.connState}`)
      const status = await admin.ok('GET', '/db/mysql/status', { query: { instanceId: instances.mysql.id } })
      check(typeof status.version === 'string' && status.version.length > 0, `没有拿到 MySQL 版本：${JSON.stringify(status)}`)
      const dbs = await admin.ok('GET', '/db/database/list', { query: { instanceId: instances.mysql.id } })
      check(Array.isArray(dbs.items) && dbs.items.length > 0, '库清单应为非空数组')
      return `MySQL ${status.version}，${dbs.items.length} 个库`
    })

    await step('面板连上 Redis（保存凭据 + 读取 INFO）', async () => {
      const cred = await admin.ok('POST', '/db/instance/credentials', {
        body: { instanceId: instances.redis.id, username: 'default', password: process.env.SMOKE_REDIS_PASS }
      })
      check(cred.connState === 'reachable', `保存凭据后连接状态应为 reachable，实际 ${cred.connState}`)
      const info = await admin.ok('GET', '/db/redis/info', { query: { instanceId: instances.redis.id } })
      // 面板按白名单下发 INFO：server 节里的 version 字段对应 Redis 的 redis_version。
      const version = info.sections?.server?.version
      check(typeof version === 'string' && version.length > 0, `INFO 的 server 节里没有 version：${JSON.stringify(info)}`)
      return `Redis ${version}`
    })
  }

  // ---- 只读角色：看得见面板，但菜单里没有终端，也做不了变更 ----

  const readonlyPassword = randomBytes(12).toString('hex')
  await step('只读账号登录后没有终端菜单、不能建站', async () => {
    // 上一次运行留下的同名账号先删掉，免得创建时撞名。
    const users = await admin.ok('GET', '/auth/user/list')
    const stale = (users.items ?? []).find((u) => u.username === READONLY_USER)
    if (stale) await admin.ok('POST', '/auth/user/delete', { body: { userId: stale.id } })
    await admin.ok('POST', '/auth/user/create', { body: { username: READONLY_USER, password: readonlyPassword, role: 'readonly' } })

    const { session, user } = await loginAs(READONLY_USER, readonlyPassword)
    same(user.role, 'readonly', '新账号的角色应为')
    const menu = await session.ok('GET', '/panel/menu/list')
    const keys = flattenKeys(menu.items)
    check(!keys.includes('terminal'), '只读账号的菜单里不应出现终端')
    check(keys.includes('sites') && keys.includes('monitoring'), '只读账号应能看到网站管理与监控')
    const denied = await session.api('POST', '/sites/site/create', {
      body: { type: 'static', serverNames: ['readonly.dougong.test'], listen: `127.0.0.1:${SITE_PORT + 2}`, root: SITE_ROOT }
    })
    same(denied.code, 'AUTH_008', '只读账号建站应返回')
    return `只读账号共 ${keys.length} 个可见页面；建站被拒（AUTH_008）`
  })

  // ---- systemd 类能力：能力探测说不可用就如实跳过 ----

  if (capability('SMOKE_DBUS')) {
    await step('服务管理能读到 systemd 单元（GET /services/unit/list）', async () => {
      const data = await admin.ok('GET', '/services/unit/list')
      check(Array.isArray(data.items) && data.items.length > 0, '单元列表应为非空数组')
      return `${data.items.length} 个单元`
    })
  } else {
    record('SKIP', '服务管理能读到 systemd 单元', '本环境没有系统 D-Bus 总线，面板的服务管理不可用；需要自建 runner 或实机验证')
  }

  if (capability('SMOKE_SYSTEMD')) {
    await step('install.sh 装的服务处于 active', async () => {
      const state = execFileSync('systemctl', ['is-active', 'dougong'], { encoding: 'utf8' }).trim()
      same(state, 'active', 'dougong.service 状态应为')
      return 'dougong.service=active'
    })
  } else {
    record('SKIP', 'install.sh 装的服务处于 active', '本环境没有可用的 systemd，面板是手工拉起的；需要自建 runner 或实机验证')
  }

  // ---- 登出 ----

  await step('登出后会话失效', async () => {
    await admin.ok('POST', '/auth/session/logout')
    const after = await admin.api('GET', '/auth/session/current')
    same(after.code, 'AUTH_001', '登出后读取当前会话应返回')
    return '返回 AUTH_001'
  })
}

// ---------------------------------------------------------------- 收尾

function summary () {
  const passed = results.filter((r) => r.status === 'PASS').length
  const skipped = results.filter((r) => r.status === 'SKIP').length
  console.log(`\n集成冒烟：通过 ${passed}、失败 ${failed}、跳过 ${skipped}`)
  const file = process.env.GITHUB_STEP_SUMMARY
  if (!file) return
  const lines = [
    '## 集成冒烟结果', '',
    `通过 ${passed}、失败 ${failed}、跳过 ${skipped}`, '',
    '| 结果 | 步骤 | 说明 |', '|---|---|---|',
    ...results.map((r) => `| ${r.status} | ${r.name} | ${String(r.detail).replaceAll('|', '\\|')} |`),
    ''
  ]
  try {
    appendFileSync(file, lines.join('\n'))
  } catch (err) {
    // 摘要只是锦上添花：写不进去（比如文件权限不对）不能把已经跑完的结果变成失败。
    console.error(`摘要没能写进 ${file}（${err?.message ?? err}）；结果以上面的输出为准。`)
  }
}

try {
  await main()
} catch (err) {
  // 网络层一类的意外错误：记一条失败，把现场打出来。
  failed++
  console.error(`FAIL  冒烟意外中断：${err?.stack ?? err}`)
}
summary()
process.exit(failed > 0 ? 1 : 0)
