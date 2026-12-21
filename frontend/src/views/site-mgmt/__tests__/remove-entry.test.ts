/**
 * v0.7 site-mgmt 新增入口可达性测试（源码断言，restructure-entry.test.ts 先例）——
 * 每个新增的用户可见动作逐环断言「触发按钮 → 打开/处理函数 → 弹窗/确认层 → 提交函数
 * → 前端 API 函数 → 接口地址」在代码里真实连通，缺任一环即失败：
 *
 *   ① 删除站点：operList「更多 ▾」/ Drawer 底部 → SiteRemoveModal → siteRemovePreview
 *      → 输入主域名解锁 → siteDelete → POST /sites/site/delete
 *   ② 移出管理：同上入口（origin=existing）→ 弹窗 → 预检 → siteUnmanage → POST /sites/site/unmanage
 *   ③ 重新管理：状态区「已移出的站点 (N)」→ UnmanagedSitesModal → NPopconfirm → siteManage
 *      → POST /sites/site/manage
 *   ④ 安全响应头：Drawer「安全响应头」Card NSwitch+NPopconfirm → siteSecurityHeaders
 *      → POST /sites/site/security-headers
 *   ⑤ 建站 SITE_005 unmanaged / SITE_020 联动（建站弹窗 → 事件 → 已移出弹窗/刷新列表）
 *   ⑥ 后端路由注册（跨层）：五个新端点逐一核对 backend sitemgmt 路由源码已注册
 *      （R3 报告预留位——后端已落齐，收尾轮补入；写法沿 restructure-entry.test.ts 先例）
 *
 * 确认类按钮不得自带执行（入口函数不得直接调写接口）、一次点击只发一个写请求。
 */
import { readFileSync, readdirSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import paneSource from '../index.vue?raw'
import removeModalSource from '../components/SiteRemoveModal.vue?raw'
import unmanagedModalSource from '../components/UnmanagedSitesModal.vue?raw'
import drawerSource from '../components/SiteDetailDrawer.vue?raw'
import createModalSource from '../components/SiteCreateModal.vue?raw'
import apiSource from '@/api/site.ts?raw'

const drawerTemplate = drawerSource.slice(drawerSource.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
const BACKEND_API = path.resolve(__dirname, '../../../../../backend/internal/api')

/** 读取后端某模块注册的全部接口地址：Prefix() + 各 .GET/.POST 路径
 *  （restructure-entry.test.ts 先例：前缀与路由可能分布在不同源文件，逐文件扫描；
 *  排列顺序与空白格式不影响判定） */
function backendRoutes(moduleDir: string): Set<string> {
  const dir = path.join(BACKEND_API, moduleDir)
  const sources = readdirSync(dir)
    .filter((file) => file.endsWith('.go') && !file.endsWith('_test.go'))
    .map((file) => readFileSync(path.join(dir, file), 'utf8'))
  const prefix = sources.map((src) => /Prefix\(\) string \{ return "([^"]+)" \}/.exec(src)?.[1]).find((p) => p !== undefined)
  expect(prefix, `后端模块 ${moduleDir} 未定义路由前缀`).toBeTruthy()
  const routes = new Set<string>()
  for (const src of sources) {
    for (const m of src.matchAll(/\.(?:GET|POST)\("([^"]+)"/g)) {
      routes.add(`${prefix}${m[1]}`)
    }
  }
  return routes
}

/** 断言前端 API 函数请求的地址在后端真实注册（失败信息带函数名与端点） */
function expectApiRoute(apiRoutes: Set<string>, apiSrc: string, fnName: string): void {
  const body = bodyOf(apiSrc, fnName)
  const route = /request(?:<[^>]*>)?\(\s*[`']([^`']+)[`']/.exec(body)?.[1]
  expect(route, `前端 API 函数 ${fnName} 的请求地址未找到`).toBeTruthy()
  expect(apiRoutes.has(route as string), `前端 ${fnName} 调用 ${route}，但后端没有注册这个地址`).toBe(true)
}

/** 取源码中某函数体（从 function 定义起，到下一个顶层 function〔含 export 前缀〕/ 结尾） */
function bodyOf(src: string, name: string): string {
  const start = src.search(new RegExp(`(?:async )?function ${name}\\(`))
  expect(start, `缺少函数 ${name}`).toBeGreaterThanOrEqual(0)
  const rest = src.slice(start + 1)
  const next = rest.search(/\n(?:export )?(?:async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

describe('①② 删除站点 / 移出管理（D-24~D-26 终点动作）', () => {
  it('列表入口：「更多 ▾」下拉按来源二选一，选中仅打开弹窗（不自带执行、不发预检）', () => {
    expect(paneSource).toMatch(/NDropdown,\s*\{\s*options: moreOptions,\s*trigger: 'click'/)
    expect(paneSource).toMatch(/row\.origin === 'panel'\s*\n\s*\? \{ key: 'delete', label: t\('删除站点'\) \}/)
    expect(paneSource).toContain("{ key: 'unmanage', label: t('移出管理') }")
    const open = bodyOf(paneSource, 'openRemove')
    expect(open).toContain('removeShow.value = true')
    // 入口不自带执行：openRemove 不触达任何写接口，预检由弹窗打开时发起
    expect(open).not.toMatch(/siteDelete|siteUnmanage|siteRemovePreview|siteManage\(/)
    expect(paneSource).toContain('v-model:show="removeShow"')
    expect(paneSource).toContain(':target="removeTarget"')
  })

  it('弹窗打开即预检：loadPreview → siteRemovePreview（GET /sites/site/remove-preview）', () => {
    expect(bodyOf(removeModalSource, 'loadPreview')).toContain('siteRemovePreview(')
    const api = bodyOf(apiSource, 'siteRemovePreview')
    expect(api).toContain("'/sites/site/remove-preview'")
    expect(api).toContain('query: { siteId }')
    expect(api).not.toContain("method: 'POST'")
  })

  it('删除确认：输入主域名解锁 + 根目录开关默认关；确认按钮才发 siteDelete（一次点击一个写请求）', () => {
    expect(removeModalSource).toContain('const trashRoot = ref(false)')
    expect(removeModalSource).toMatch(
      /:disabled="!deleteUnlocked \|\| preview\?\.fileShared === true \|\| reloadFailed \|\| submitting"/
    )
    expect(removeModalSource).toMatch(/@click="submitDelete"/)
    const submit = bodyOf(removeModalSource, 'submitDelete')
    expect(submit).toContain('siteDelete(')
    expect(submit).toContain('trashRoot: trashRoot.value')
    // 预检函数不发写请求（预检只读，D-25）
    expect(bodyOf(removeModalSource, 'loadPreview')).not.toMatch(/siteDelete|siteUnmanage\(/)
  })

  it('移出确认：无输入锁定（可逆动作），确认按钮才发 siteUnmanage；unmanageBlocked 禁用', () => {
    expect(removeModalSource).toMatch(/:disabled="preview\?\.unmanageBlocked === true \|\| submitting"/)
    const submit = bodyOf(removeModalSource, 'submitUnmanage')
    expect(submit).toContain('siteUnmanage(')
    const api = bodyOf(apiSource, 'siteUnmanage')
    expect(api).toContain("'/sites/site/unmanage'")
    expect(api).toContain("method: 'POST'")
  })

  it('Drawer 底部终点动作：emit 通知宿主打开弹窗（不自带执行），宿主收起 Drawer 再开弹窗', () => {
    expect(drawerSource).toMatch(/emit\('remove', \{/)
    const emitRemove = bodyOf(drawerSource, 'emitRemove')
    expect(emitRemove).not.toMatch(/siteDelete|siteUnmanage|siteRemovePreview/)
    expect(paneSource).toContain('@remove="onDrawerRemove"')
    expect(bodyOf(paneSource, 'onDrawerRemove')).toContain('openRemoveBySiteId')
    expect(bodyOf(paneSource, 'openRemoveBySiteId')).toContain('removeShow.value = true')
    // readonly 负空间：终点动作区仅 admin 渲染
    expect(drawerSource).toContain('v-if="authStore.isAdmin && detail !== null"')
  })

  it('删除强确认的 SITE_004 分支：弹窗保持、清空确认输入（禁用直到重新输入）、提供重载入口', () => {
    const catchBody = removeModalSource.slice(removeModalSource.indexOf("e.is('SITE_004')"))
    expect(catchBody).toContain('reloadFailed.value = true')
    expect(catchBody).toContain("confirmInput.value = ''")
    expect(removeModalSource).toContain('reloadNginx')
    expect(bodyOf(removeModalSource, 'reloadNginx')).toContain('nginxReload(')
  })

  it('readonly 负空间：终点动作下拉仅存在于 admin 操作列内', () => {
    const adminBlock = paneSource.slice(paneSource.indexOf('if (authStore.isAdmin) {'))
    expect(adminBlock).toContain("key: 'delete'")
    // admin 块之前（readonly 可见的 base 列定义）不得出现终点动作
    const baseOnly = paneSource.slice(0, paneSource.indexOf('if (authStore.isAdmin) {'))
    expect(baseOnly).not.toContain("key: 'delete'")
  })
})

describe('③ 已移出的站点 / 重新管理（D-26）', () => {
  it('状态区入口 N>0 语义按钮 → 打开弹窗；弹窗数据=store（不额外发请求）', () => {
    expect(paneSource).toContain("t('已移出的站点 ({n})', { n: store.unmanagedItems.length })")
    expect(paneSource).toContain('@click="unmanagedShow = true"')
    expect(paneSource).toContain('<unmanaged-sites-modal')
    expect(unmanagedModalSource).toContain('store.unmanagedItems')
    expect(unmanagedModalSource).not.toMatch(/unmanagedList|siteList\(/)
  })

  it('重新管理：行内按钮是确认层的触发器 → siteManage（POST /sites/site/manage）→ 刷新', () => {
    // 按钮必须只是 NPopconfirm 的 trigger，确认后 onPositiveClick 才执行（确认类按钮不自带执行）
    expect(unmanagedModalSource).toMatch(
      /const btn = h\(\s*NButton,[\s\S]*'重新管理'[\s\S]*\)\s*return h\(\s*NPopconfirm,\s*\{ onPositiveClick: \(\) => void onManage\(row\) \}/
    )
    const manage = bodyOf(unmanagedModalSource, 'onManage')
    expect(manage).toContain('siteManage(')
    expect(manage).toContain('store.loadList()')
    const api = bodyOf(apiSource, 'siteManage')
    expect(api).toContain("'/sites/site/manage'")
    expect(api).toContain("method: 'POST'")
  })

  it('readonly 负空间：重新管理列仅 admin 渲染', () => {
    expect(unmanagedModalSource).toMatch(/if \(authStore\.isAdmin\) \{\s*base\.push\(\{\s*title: t\('操作'\)/)
  })
})

describe('④ 安全响应头（v3.6 逐项自定义 items 模式）', () => {
  it('Drawer Card：四项逐项表单 + 保存按钮 onSecurityHeaders → siteSecurityHeaders({siteId, items})', () => {
    expect(drawerSource).toContain('@click="onSecurityHeaders"')
    expect(drawerTemplate).toContain("t('保存安全响应头')")
    const fn = bodyOf(drawerSource, 'onSecurityHeaders')
    expect(fn).toContain('siteSecurityHeaders(siteId, securityHeaderPayload(shRows.value))')
    expect(fn).toContain("e.is('SITE_015')")
    expect(fn).toContain('shNotHttps.value = true') // 内联提示；HSTS 开关回弹
    const api = bodyOf(apiSource, 'siteSecurityHeaders')
    expect(api).toContain("'/sites/site/security-headers'")
    expect(api).toContain('body: { siteId, items }')
    expect(api).not.toContain('enabled:')
  })

  it('readonly 负空间：无开关/无取值控件/无保存按钮，仅只读逐项状态', () => {
    expect(drawerSource).toContain('v-if="authStore.isAdmin"') // 逐项编辑区门控
    expect(drawerSource).toContain('<div v-else class="sh-rows">')
    expect(drawerSource).toContain("t('安全响应头')")
    expect(drawerSource).toContain("t('手工配置（保留）')")
  })
})

describe('⑤ 建站弹窗联动（SITE_005 unmanaged / SITE_020）', () => {
  it('SITE_005 unmanaged=true → 「查看已移出的站点」事件（不自动重新纳入）；false 维持查看已有站点', () => {
    expect(createModalSource).toContain('normalizeSiteDuplicateData(')
    expect(createModalSource).toContain("emit('view-unmanaged')")
    expect(createModalSource).toContain('这个站点之前被移出管理')
    expect(createModalSource).toContain("emit('view-site', dup.existingSiteId)")
    expect(paneSource).toContain('@view-unmanaged="unmanagedShow = true"')
  })

  it('右上角关闭写入 show：受控弹窗只靠 update:show，不写 show 则 X 点了不关', () => {
    expect(createModalSource).toContain('@update:show="onClose"')
    expect(createModalSource).toContain(':show="show"')
    const close = bodyOf(createModalSource, 'onClose')
    expect(close).toContain('show.value = v')
    expect(createModalSource).toMatch(/if \(!open\) \{\s*resetForm\(\)/)
  })

  it('SITE_020 → 关闭弹窗并刷新列表（更新加载提示条）', () => {
    expect(createModalSource).toContain("e.is('SITE_020')")
    const branch = createModalSource.slice(createModalSource.indexOf("e.is('SITE_020')"))
    expect(branch).toContain('show.value = false')
    expect(branch).toContain("emit('refresh-list')")
    expect(paneSource).toContain('@refresh-list="store.loadList()"')
  })
})

describe('前端 API 地址契约（api-site-mgmt.md v3.1 五新端点）', () => {
  it('五个新 Action 地址与读写方法一一对应', () => {
    expect(bodyOf(apiSource, 'siteRemovePreview')).toContain("'/sites/site/remove-preview'")
    expect(bodyOf(apiSource, 'siteDelete')).toContain("'/sites/site/delete'")
    expect(bodyOf(apiSource, 'siteUnmanage')).toContain("'/sites/site/unmanage'")
    expect(bodyOf(apiSource, 'siteManage')).toContain("'/sites/site/manage'")
    expect(bodyOf(apiSource, 'siteSecurityHeaders')).toContain("'/sites/site/security-headers'")
    for (const fn of ['siteDelete', 'siteUnmanage', 'siteManage', 'siteSecurityHeaders']) {
      expect(bodyOf(apiSource, fn)).toContain("method: 'POST'")
    }
  })
})

describe('⑥ 后端路由注册（跨层断言：R3 预留位，后端 sitemgmt 路由已落齐）', () => {
  const siteRoutes = backendRoutes('sitemgmt')
  it.each([
    'siteRemovePreview',
    'siteDelete',
    'siteUnmanage',
    'siteManage',
    'siteSecurityHeaders',
  ])('%s 调用的地址后端已注册（读 backend sitemgmt 路由源码核对）', (fn) =>
    expectApiRoute(siteRoutes, apiSource, fn)
  )
})
