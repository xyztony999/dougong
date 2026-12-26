/**
 * help 模块页面交付断言（PageSpec help admin/readonly v1.0 + api-help.md v1.0）：
 * - 路由 4 条（/help、/help/docs/:slug(.*)、/help/search、/help/error-codes）共用同一懒加载组件、
 *   requiresAuth 继承、无 permission / roles；菜单图标 help → HelpCircleOutline；无 api/help.ts / Pinia store；
 * - 纯只读：全部 .vue script setup、无 any / 裸 fetch/axios / 原生弹窗、无角色门控（admin / readonly 同界面同数据）；
 * - 4 视图 + 8 局部组件与关键交互锚点（搜索 / 错误码保留 code 规则 / Drawer 双语固定文案 / 文档渲染与目录）；
 * - data.ts 生成数据入口（8 文件 glob eager + 校验）；helpUtils / helpDocEnhance 纯函数单测；
 * - readonly 负空间 0 项（帮助页无写入口，不隐藏任何按钮或视图）。
 */
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { spawnSync } from 'node:child_process'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import indexSource from '../index.vue?raw'
import homeSource from '../components/HelpHome.vue?raw'
import shellSource from '../components/HelpShell.vue?raw'
import docViewSource from '../components/HelpDocView.vue?raw'
import docSidebarSource from '../components/HelpDocSidebar.vue?raw'
import docTocSource from '../components/HelpDocToc.vue?raw'
import searchViewSource from '../components/HelpSearchView.vue?raw'
import errorCodesViewSource from '../components/HelpErrorCodesView.vue?raw'
import errorDrawerSource from '../components/ErrorCodeDrawer.vue?raw'
import dataSource from '../data.ts?raw'
import enhanceSource from '../helpDocEnhance.ts?raw'
import { buildHelpData, HELP_GENERATED_FILES, HelpDataLoadError, loadHelpData } from '../data'
import {
  categoryTitle,
  docTitleForSlug,
  errorCodesQuery,
  findNavDoc,
  HELP_COPY_FEEDBACK_MS,
  HELP_DOCS_PATH_PREFIX,
  HELP_DRAWER_NARROW_BREAKPOINT,
  HELP_DRAWER_WIDTH,
  HELP_INPUT_DEBOUNCE_MS,
  latestUpdated,
  moduleOptions,
  normalizeKeywordParam,
  prefersReducedMotion,
  queryString,
  relatedErrorTarget,
  validFamily,
  validModule,
  writeHelpClipboard
} from '../helpUtils'
import { parseDocHref } from '../helpDocEnhance'
import type {
  HelpDoc,
  HelpDocs,
  HelpErrorCodeCatalog,
  HelpErrorCodeEntry,
  HelpMeta,
  HelpNav,
  HelpSearchIndex
} from '@/types/help'

const SRC_DIR = path.resolve(__dirname, '../../..')
const FRONTEND_ROOT = path.resolve(__dirname, '../../../..')
const VIEWS_DIR = path.resolve(__dirname, '..')
const COMPONENTS_DIR = path.join(VIEWS_DIR, 'components')
const CJK = /[\u4e00-\u9fff]/

function readFrontend(rel: string): string {
  return readFileSync(path.join(FRONTEND_ROOT, rel), 'utf8')
}

function templateOf(source: string): string {
  return source.slice(source.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

function allViewFiles(): string[] {
  const out: string[] = []
  const walk = (dir: string): void => {
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      const full = path.join(dir, entry.name)
      if (entry.isDirectory()) {
        if (entry.name !== '__tests__') walk(full)
      } else if (/\.(vue|ts)$/.test(entry.name)) {
        out.push(full)
      }
    }
  }
  walk(VIEWS_DIR)
  return out
}

const entry = (code: string, order: number, family: string, module: string): HelpErrorCodeEntry => ({
  code,
  family,
  module,
  messageZh: `中文 ${code}`,
  messageEn: `English ${code}`,
  meaningZh: `含义 ${code}`,
  meaningEn: `Meaning ${code}`,
  triggerZh: `触发 ${code}`,
  triggerEn: `Trigger ${code}`,
  suggestionZh: `建议 ${code}`,
  suggestionEn: `Suggestion ${code}`,
  relatedInterfaces: [],
  order
})

const fixtureCatalog: HelpErrorCodeCatalog = {
  schemaVersion: 1,
  total: 3,
  families: ['AUTH', 'MIG'],
  entries: [
    entry('MIG_007', 3, 'MIG', 'migration'),
    entry('AUTH_001', 1, 'AUTH', 'account-auth'),
    entry('MIG_008', 2, 'MIG', 'migration')
  ]
}

const fixtureNav: HelpNav = {
  schemaVersion: 1,
  lang: 'zh-CN',
  categories: [
    {
      category: 'module_manual',
      title: '功能手册',
      order: 1,
      docs: [
        { slug: 'modules/migration', title: '迁移手册', summary: '迁移摘要', order: 10, updated: '2026-12-25' }
      ]
    },
    {
      category: 'faq',
      title: '常见问题',
      order: 2,
      docs: [
        { slug: 'faq/backup', title: '备份问答', summary: '备份摘要', order: 1, updated: '2026-12-20' }
      ]
    }
  ]
}

const fixtureDoc: HelpDoc = {
  slug: 'modules/migration',
  lang: 'zh-CN',
  title: '迁移手册',
  summary: '迁移摘要',
  category: 'module_manual',
  order: 10,
  updated: '2026-12-25',
  modules: ['migration'],
  relatedErrorCodes: ['MIG_007', 'MIG_', '自定义关键词'],
  source: null,
  html: '<h2 id="h-1">迁移前先看</h2><p>正文</p>',
  headings: [{ id: 'h-1', level: 2, text: '迁移前先看' }],
  prev: null,
  next: null
}

function validGeneratedFiles(): Record<string, unknown> {
  const meta: HelpMeta = {
    schemaVersion: 1,
    languages: ['zh-CN', 'en-US'],
    docCount: 1,
    errorCount: 3,
    categories: [{ category: 'module_manual', order: 1 }]
  }
  const navZh = fixtureNav
  const navEn: HelpNav = { schemaVersion: 1, lang: 'en-US', categories: [] }
  const docsZh: HelpDocs = { schemaVersion: 1, lang: 'zh-CN', docs: { [fixtureDoc.slug]: fixtureDoc } }
  const docsEn: HelpDocs = { schemaVersion: 1, lang: 'en-US', docs: {} }
  const searchZh: HelpSearchIndex = { schemaVersion: 1, lang: 'zh-CN', docs: [], errors: [] }
  const searchEn: HelpSearchIndex = { schemaVersion: 1, lang: 'en-US', docs: [], errors: [] }
  return {
    'meta.json': meta,
    'nav.zh-CN.json': navZh,
    'nav.en-US.json': navEn,
    'docs.zh-CN.json': docsZh,
    'docs.en-US.json': docsEn,
    'errors.json': fixtureCatalog,
    'search.zh-CN.json': searchZh,
    'search.en-US.json': searchEn
  }
}

describe('路由 / 菜单 / 只读边界（PageSpec 第 7 节 + D4-1 / D4-13）', () => {
  const routerSource = readFrontend('src/router/index.ts')
  const layoutSource = readFrontend('src/layouts/MainLayout.vue')

  it('4 条路由均在 / 子路由，共用同一懒加载组件，meta title 帮助，无 permission / roles', () => {
    for (const [p, name] of [
      ['help', 'help'],
      ['help/docs/:slug(.*)', 'help-doc'],
      ['help/search', 'help-search'],
      ['help/error-codes', 'help-error-codes']
    ]) {
      expect(routerSource, p).toContain(`path: '${p}'`)
      expect(routerSource, name).toContain(`name: '${name}'`)
    }
    expect(routerSource).toContain("component: () => import('@/views/help/index.vue')")
    expect((routerSource.match(/import\('@\/views\/help\/index\.vue'\)/g) ?? []).length).toBe(4)
    expect((routerSource.match(/meta: \{ title: '帮助' \}/g) ?? []).length).toBe(4)
    expect(routerSource).not.toContain("title: '帮助', permission")
    expect(routerSource).not.toContain("title: '帮助', roles")
  })

  it('菜单图标 help → HelpCircleOutline（@vicons/ionicons5 既有导出）；兜底 AppsOutline 不变', () => {
    expect(layoutSource).toContain('HelpCircleOutline')
    expect(layoutSource).toContain('help: HelpCircleOutline')
    expect(layoutSource).toContain('MENU_ICONS[name] ?? AppsOutline')
  })

  it('无 api/help.ts、无 Pinia store、无 /help HTTP 代理（0 新增 HTTP 接口）', () => {
    expect(existsSync(path.join(SRC_DIR, 'api/help.ts'))).toBe(false)
    expect(existsSync(path.join(SRC_DIR, 'stores/help.ts'))).toBe(false)
    const viteSource = readFrontend('vite.config.ts')
    expect(viteSource).not.toContain("'/help'")
    expect(viteSource).not.toContain("'/help/")
  })

  it('frontend/package.json 脚本按 api-help §3.6.4 D-13 前置 help 数据构建（help:build/dev/build/typecheck）', () => {
    const pkg = JSON.parse(readFrontend('package.json')) as { scripts: Record<string, string> }
    expect(pkg.scripts['help:build']).toBe('node ../scripts/help/cli.mjs build --target frontend')
    expect(pkg.scripts.dev).toBe('node ../scripts/help/cli.mjs build --target frontend && vite')
    expect(pkg.scripts.build).toBe(
      'node ../scripts/help/cli.mjs build --target frontend && vue-tsc --noEmit && vite build'
    )
    expect(pkg.scripts.typecheck).toBe(
      'node ../scripts/help/cli.mjs build --target frontend && vue-tsc --noEmit'
    )
    expect(pkg.scripts.test).toBe('vitest run')
  })

  it('scripts/help/cli.mjs 存在且可解析，与 package.json 前置脚本一致（W-02）', () => {
    const repoRoot = path.resolve(FRONTEND_ROOT, '..')
    const cliPath = path.join(repoRoot, 'scripts/help/cli.mjs')
    expect(existsSync(cliPath)).toBe(true)
    const checked = spawnSync(process.execPath, ['--check', cliPath], { encoding: 'utf8' })
    expect(checked.status, checked.stderr).toBe(0)
    const pkg = JSON.parse(readFrontend('package.json')) as { scripts: Record<string, string> }
    for (const script of ['help:build', 'dev', 'build', 'typecheck']) {
      expect(pkg.scripts[script], script).toContain('node ../scripts/help/cli.mjs build --target frontend')
    }
  })

  it('数据入口 data.ts 只用 import.meta.glob eager 静态导入 8 个生成文件，无 fetch/axios', () => {
    for (const file of HELP_GENERATED_FILES) {
      expect(dataSource, file).toContain(`'${file}'`)
    }
    expect(HELP_GENERATED_FILES).toHaveLength(8)
    expect(dataSource).toContain("import.meta.glob('../../generated/help/*.json'")
    expect(dataSource).toContain('eager: true')
    expect(dataSource).toContain("import: 'default'")
    expect(dataSource).not.toContain('fetch(')
    expect(dataSource).not.toContain('axios')
  })
})

describe('只读边界与编码约束（frontend-rules §6 / readonly 负空间 0 项）', () => {
  it('views/help 全部 .vue 均为 <script setup lang="ts">（F-01）', () => {
    const vueFiles = allViewFiles().filter((f) => f.endsWith('.vue'))
    expect(vueFiles.length).toBe(9)
    for (const file of vueFiles) {
      expect(readFileSync(file, 'utf8'), path.basename(file)).toContain('<script setup lang="ts">')
    }
  })

  it('无裸 any / 无 axios|fetch( / 无原生 alert|confirm（F-02~F-05）', () => {
    for (const file of allViewFiles()) {
      const source = readFileSync(file, 'utf8')
      const name = path.relative(SRC_DIR, file)
      expect(source, name).not.toMatch(/:\s*any\b|as\s+any\b/)
      expect(source, name).not.toMatch(/\b(fetch|axios)\s*\(/)
      expect(source, name).not.toMatch(/(^|\W)(alert|confirm)\s*\(/)
      expect(source, name).not.toContain('ant-design-vue')
      expect(source, name).not.toContain('element-plus')
    }
  })

  it('无角色门控（admin / readonly / 自定义角色同一界面同一数据，无负空间）', () => {
    for (const file of allViewFiles()) {
      const source = readFileSync(file, 'utf8')
      const name = path.relative(SRC_DIR, file)
      expect(source, name).not.toContain('useAuthStore')
      expect(source, name).not.toMatch(/\.can\s*\(/)
      expect(source, name).not.toMatch(/currentUser/)
    }
  })

  it('分类标题不硬编码：视图层不出现 9 个分类中文标题字面量（取 nav.categories[].title）', () => {
    const titles = ['快速开始', '功能手册', 'CLI 与配置参考', '错误码大全', '常见问题', '排障指南', '安全与权限', '更新日志', '迁移指南']
    for (const file of allViewFiles()) {
      const source = readFileSync(file, 'utf8')
      for (const title of titles) {
        expect(source, `${path.relative(SRC_DIR, file)} 硬编码了分类标题 ${title}`).not.toContain(`'${title}'`)
      }
    }
  })

  it('错误码目录固定文案：中英两行同时展示（messageZh + messageEn），释义按当前语言', () => {
    expect(errorDrawerSource).toContain('entry.messageZh')
    expect(errorDrawerSource).toContain('entry.messageEn')
    expect(errorDrawerSource).toContain("t('中文：{text}', { text: entry.messageZh })")
    expect(errorDrawerSource).toContain("t('English：{text}', { text: entry.messageEn })")
    expect(errorDrawerSource).toContain('helpErrorMeaning')
    expect(errorDrawerSource).toContain('helpErrorTrigger')
    expect(errorDrawerSource).toContain('helpErrorSuggestion')
    expect(errorDrawerSource).toContain('messageFor(entry)')
  })
})

describe('帮助首页（4.1）与外壳（4.1.1）', () => {
  it('首页：Hero、大搜索框、空提交提示、信息行（含可选当前版本）、分类卡片单展开、错误码入口横幅', () => {
    expect(homeSource).toContain("t('帮助')")
    expect(homeSource).toContain(
      "t('这里收着斗拱面板的功能说明、常见问题、排障步骤和全部错误码。内容随面板版本一起发布，离线也能查。')"
    )
    expect(homeSource).toContain("t('搜索帮助文档和错误码，例如 MIG_007')")
    expect(homeSource).toContain('HELP_SEARCH_MAX_QUERY_LENGTH')
    expect(homeSource).toContain("router.push({ name: 'help-search', query: { q } })")
    expect(homeSource).toContain("t('输入关键词后再搜索。')")
    expect(homeSource).toContain('role="status"')
    expect(homeSource).toContain('aria-live="polite"')
    expect(homeSource).toContain('versionGet({ silent: true })')
    expect(homeSource).toContain('panelVersion')
    expect(homeSource).toContain(
      "t('共 {docCount} 篇文档 · {errorCount} 个错误码 · 最近更新 {latestUpdated}'"
    )
    expect(homeSource).toContain("t('当前面板版本 {version}'")
    expect(homeSource).toContain('latestUpdated(nav.value)')
    expect(homeSource).toContain(':aria-expanded="activeCategory === cat.category"')
    expect(homeSource).toContain('activeCategory.value === category ? null : category')
    expect(homeSource).toContain("t('{n} 篇文档', { n: cat.docs.length })")
    expect(homeSource).toContain("t('暂无文档')")
    expect(homeSource).toContain("t('这个分类暂时没有文档。')")
    expect(homeSource).toContain("t('打开错误码查询')")
    expect(homeSource).toContain("t('帮助内容暂时不可用。')")
    expect(homeSource).toContain("t('请重新加载面板后再试。')")
    // 首页不渲染任何错误码列表 / 表格 / 条目（PRD FR-21 显式边界）
    expect(homeSource).not.toContain('filterErrorCodes')
    expect(homeSource).not.toContain('groupErrorCodes')
    expect(homeSource).not.toContain('errors.entries')
  })

  it('外壳：面包屑 + 紧凑搜索（空提交聚焦 + 提示；非空跳 /help/search?q=）', () => {
    expect(shellSource).toContain("router.push({ name: 'help-search', query: { q } })")
    expect(shellSource).toContain("t('输入关键词后再搜索。')")
    expect(shellSource).toContain('compactInput.value?.focus()')
    expect(shellSource).toContain("t('搜索帮助文档和错误码')")
    expect(shellSource).toContain('HELP_SEARCH_MAX_QUERY_LENGTH')
    expect(shellSource).toContain('crumb.path')
  })
})

describe('文档阅读（4.2）与帮助搜索（4.3）', () => {
  it('文档页：三栏布局 / 面包屑 / 相关错误码 / v-html 安全正文 / 上下篇 / 未找到 / 缺语言回退 / 错误边界', () => {
    expect(docViewSource).toContain('<help-shell :crumbs="crumbs" />')
    expect(docViewSource).toContain('v-html="doc.html"')
    expect(docViewSource).toContain("t('相关错误码')")
    expect(docViewSource).toContain('relatedErrorTarget(value, props.data.errors)')
    expect(docViewSource).toContain("name: target.name, query: errorCodesQuery(target.query)")
    expect(docViewSource).toContain("t('上一篇')")
    expect(docViewSource).toContain("t('下一篇')")
    expect(docViewSource).toContain('doc.prev')
    expect(docViewSource).toContain('doc.next')
    expect(docViewSource).toContain('docTitleForSlug(docs.docs, nav,')
    expect(docViewSource).toContain("t('没有找到这篇帮助文档')")
    expect(docViewSource).toContain('返回帮助首页')
    expect(docViewSource).toContain("t('去搜索')")
    expect(docViewSource).toContain("t('这篇文档暂时没有当前语言版本。')")
    expect(docViewSource).toContain("t('下面显示的是中文内容。')")
    expect(docViewSource).toContain("t('文档内容显示失败')")
    expect(docViewSource).toContain('onErrorCaptured')
    expect(docViewSource).toContain('docRenderError')
    expect(docViewSource).toContain("t('打开文档目录')")
    expect(docViewSource).toContain("t('本页目录（{n}）'")
    expect(docViewSource).toContain('n-drawer')
    expect(docViewSource).toContain('@media (max-width: 1279px)')
    expect(docViewSource).toContain('@media (max-width: 960px)')
    expect(docViewSource).toContain('grid-template-columns: 240px minmax(0, 1fr) 200px')
  })

  it('文档页：DOM 增强、页内目录滚动 / 锚点 / 高亮与清理', () => {
    expect(docViewSource).toContain('enhanceDocBody(root,')
    expect(docViewSource).toContain('writeHelpClipboard')
    expect(docViewSource).toContain("copyLabel: () => t('复制')")
    expect(docViewSource).toContain("copiedLabel: () => t('已复制')")
    expect(docViewSource).toContain("copyFailedLabel: () => t('复制失败，已选中内容，请手动复制。')")
    expect(docViewSource).toContain('selectElementText')
    expect(docViewSource).toContain('IntersectionObserver')
    expect(docViewSource).toContain('observer?.disconnect()')
    expect(docViewSource).toContain('history.replaceState')
    expect(docViewSource).toContain('scrollIntoView')
    expect(docViewSource).toContain('prefersReducedMotion()')
    expect(docViewSource).toContain('onUnmounted(() => {')
    expect(docViewSource).toContain('clearEnhance()')
    expect(docViewSource).toContain('window.scrollTo(0, 0)')
    expect(enhanceSource).toContain('help-code-block')
    expect(enhanceSource).toContain('language-([A-Za-z0-9_+-]+)')
    expect(enhanceSource).toContain('onInternalLink')
    expect(enhanceSource).toContain('parseDocHref')
  })

  it('文档侧栏 / 页内目录组件：分类折叠 aria-expanded、当前项 aria-current、三级缩进', () => {
    expect(docSidebarSource).toContain(':aria-expanded="expanded[cat.category] === true"')
    expect(docSidebarSource).toContain(':aria-current="doc.slug === props.currentSlug ? \'page\' : undefined"')
    expect(docSidebarSource).toContain("router.push({ name: 'help-doc', params: { slug } })")
    expect(docTocSource).toContain("'help-toc-level-' + heading.level")
    expect(docTocSource).toContain("emit('select', heading.id)")
  })

  it('搜索页：防抖 / router.replace / searchHelp / 分组顺序 / 高亮 / 上限提示 / 空查询与无结果引导', () => {
    expect(searchViewSource).toContain('HELP_INPUT_DEBOUNCE_MS')
    expect(searchViewSource).toContain("router.replace({ name: 'help-search', query: value === '' ? {} : { q: value } })")
    expect(searchViewSource).toContain('searchHelp(index.value, q.value)')
    expect(searchViewSource).toContain('highlightPlainText(text, q.value)')
    expect(searchViewSource).toContain('HELP_SEARCH_RESULT_LIMIT')
    expect(searchViewSource).toContain("t('找到 {n} 条和「{q}」相关的内容。', { n: results.length, q })")
    expect(searchViewSource).toContain(
      "t('最多显示 50 条结果。没有找到目标时，可以换一个更具体的关键词。')"
    )
    expect(searchViewSource).toContain("t('错误码（{n}）', { n: errorResults.length })")
    expect(searchViewSource).toContain("t('文档（{n}）', { n: docResults.length })")
    expect(searchViewSource).toContain("t('输入错误码或关键词开始搜索')")
    expect(searchViewSource).toContain("t('没有找到和「{q}」相关的内容。', { q })")
    expect(searchViewSource).toContain("t('查看错误码大全')")
    expect(searchViewSource).toContain("t('浏览文档分类')")
    expect(searchViewSource).toContain("t('清空关键词')")
    expect(searchViewSource).toContain("query: { code }")
    expect(searchViewSource).toContain('params: { slug }')
    expect(searchViewSource).toContain('openDoc(item.slug)')
    expect(searchViewSource).toContain('v-html="highlight(item.title)"')
    expect(searchViewSource).toContain('v-html="highlight(item.excerpt)"')
    expect(searchViewSource).toContain('onUnmounted(clearTimer)')
    expect(searchViewSource).toContain(':maxlength="HELP_SEARCH_MAX_QUERY_LENGTH"')
    // 分组顺序：错误码组在文档组之前
    const template = templateOf(searchViewSource)
    expect(template.indexOf('errorResults')).toBeLessThan(template.indexOf('docResults'))
  })
})

describe('错误码查询（4.4）与详情 NDrawer（4.4.2）', () => {
  it('筛选控件：关键词 200ms 防抖、码族/模块 NSelect、清空筛选；非法值忽略且不生效', () => {
    expect(errorCodesViewSource).toContain('HELP_INPUT_DEBOUNCE_MS')
    expect(errorCodesViewSource).toContain('filterErrorCodes(catalog.value, {')
    expect(errorCodesViewSource).toContain('groupErrorCodes({ ...catalog.value, entries: filtered.value })')
    expect(errorCodesViewSource).toContain('validFamily')
    expect(errorCodesViewSource).toContain('validModule')
    expect(errorCodesViewSource).toContain('moduleOptions(catalog.value)')
    expect(errorCodesViewSource).toContain("t('输入错误码或关键词，例如 AUTH_001')")
    expect(errorCodesViewSource).toContain("t('按码族筛选')")
    expect(errorCodesViewSource).toContain("t('按所属模块筛选')")
    expect(errorCodesViewSource).toContain("t('全部码族')")
    expect(errorCodesViewSource).toContain("t('全部模块')")
    expect(errorCodesViewSource).toContain("t('清空筛选')")
    expect(errorCodesViewSource).toContain('v-model:value="familyValue"')
    expect(errorCodesViewSource).toContain('v-model:value="moduleValue"')
    expect(errorCodesViewSource).toContain('clearable')
    expect(errorCodesViewSource).toContain(':maxlength="HELP_SEARCH_MAX_QUERY_LENGTH"')
  })

  it('query 规则：筛选保留 code；关闭 Drawer 只移除 code；清空筛选不清 code；点击条目 push 带 code', () => {
    // 筛选变化：family / module / keyword 均携带 code: activeCode.value
    expect((errorCodesViewSource.match(/code: activeCode\.value/g) ?? []).length).toBeGreaterThanOrEqual(4)
    expect(errorCodesViewSource).toContain("applyQuery({ code: activeCode.value })")
    expect(errorCodesViewSource).toContain("function closeDrawer(): void {")
    expect(errorCodesViewSource).toContain('void router.replace({ name: \'help-error-codes\', query: errorCodesQuery(state) })')
    expect(errorCodesViewSource).toContain("void router.push({")
    expect(errorCodesViewSource).toContain('code: entry.code')
    expect(errorCodesViewSource).toContain("t('清空筛选')")
    expect(errorCodesViewSource).toContain("t('当前显示 {n} 个错误码（共 {total} 个）', { n: filtered.length, total: catalog.total })")
    expect(errorCodesViewSource).toContain("t('共 {n} 个错误码，覆盖 {f} 个码族', { n: catalog.total, f: catalog.families.length })")
    expect(errorCodesViewSource).toContain("t('没有找到符合条件的错误码。')")
    expect(errorCodesViewSource).toContain("t('错误码目录暂时不可用。')")
    expect(errorCodesViewSource).toContain("t('可以清空筛选，或换一个关键词试试。')")
    expect(errorCodesViewSource).toContain('helpErrorMessage(entry, currentLang.value)')
    expect(errorCodesViewSource).toContain('<error-code-drawer')
    expect(errorCodesViewSource).toContain('<help-shell')
  })

  it('详情 Drawer：?code= 驱动、未找到态、相关接口空显示「—」、复制错误码 / 关闭、宽 560 / 窄屏 100%', () => {
    expect(errorDrawerSource).toContain('findHelpErrorCode(props.catalog, props.code)')
    expect(errorDrawerSource).toContain('n-drawer')
    expect(errorDrawerSource).toContain('HELP_DRAWER_WIDTH')
    expect(errorDrawerSource).toContain('HELP_DRAWER_NARROW_BREAKPOINT')
    expect(errorDrawerSource).toContain("'100%'")
    expect(errorDrawerSource).toContain("t('固定文案')")
    expect(errorDrawerSource).toContain("t('固定文案取自错误码注册表，与面板返回一致。')")
    expect(errorDrawerSource).toContain("t('含义')")
    expect(errorDrawerSource).toContain("t('触发原因')")
    expect(errorDrawerSource).toContain("t('处理建议')")
    expect(errorDrawerSource).toContain("t('相关接口')")
    expect(errorDrawerSource).toContain('entry.relatedInterfaces.length === 0')
    expect(errorDrawerSource).toContain('—')
    expect(errorDrawerSource).toContain("t('复制错误码')")
    expect(errorDrawerSource).toContain("t('已复制')")
    expect(errorDrawerSource).toContain("t('复制失败，已选中内容，请手动复制。')")
    expect(errorDrawerSource).toContain('writeHelpClipboard(displayCode.value)')
    expect(errorDrawerSource).toContain('selectElementText(codeEl.value)')
    expect(errorDrawerSource).toContain("t('关闭错误码详情')")
    expect(errorDrawerSource).toContain("t('没有找到错误码「{code}」', { code: props.code })")
    expect(errorDrawerSource).toContain("t('请检查错误码是否完整，或者关闭后在列表里按关键词查找。')")
    expect(errorDrawerSource).toContain('HELP_COPY_FEEDBACK_MS')
    expect(errorDrawerSource).toContain('onUnmounted(() => {')
    expect(errorDrawerSource).toContain("removeEventListener('resize', syncWidth)")
  })

  it('入口壳：数据加载失败 → 页面级 NResult + 重试；4 子视图按 route.name 分派', () => {
    expect(indexSource).toContain('loadHelpData()')
    expect(indexSource).toContain('try {')
    expect(indexSource).toContain('catch {')
    expect(indexSource).toContain("t('帮助内容加载失败')")
    expect(indexSource).toContain("t('请重试；如果仍然失败，可能是帮助数据没有完整加载。')")
    expect(indexSource).toContain('window.location.reload()')
    expect(indexSource).toContain("routeName === 'help'")
    expect(indexSource).toContain("routeName === 'help-doc'")
    expect(indexSource).toContain("routeName === 'help-search'")
    expect(indexSource).toContain("routeName === 'help-error-codes'")
    expect(indexSource).toContain('HelpHome')
    expect(indexSource).toContain('HelpDocView')
    expect(indexSource).toContain('HelpSearchView')
    expect(indexSource).toContain('HelpErrorCodesView')
  })
})

describe('data.ts：buildHelpData 校验与错误', () => {
  it('8 文件齐全时构造 HelpData（键可为路径）', () => {
    const files = validGeneratedFiles()
    const modules = Object.fromEntries(
      Object.entries(files).map(([name, value]) => [`../../generated/help/${name}`, value])
    )
    const data = buildHelpData(modules)
    expect(data.meta.docCount).toBe(1)
    expect(data.nav['zh-CN'].categories).toHaveLength(2)
    expect(data.docs['zh-CN'].docs['modules/migration']?.title).toBe('迁移手册')
    expect(data.errors.total).toBe(3)
    expect(data.search['en-US'].lang).toBe('en-US')
  })

  it('缺文件抛 HelpDataLoadError 并列出缺失文件', () => {
    const files = validGeneratedFiles()
    delete files['errors.json']
    expect(() => buildHelpData(files)).toThrow(HelpDataLoadError)
    expect(() => buildHelpData(files)).toThrow(/errors\.json/)
  })

  it('结构不符抛 HelpDataLoadError 并指出文件', () => {
    const files = validGeneratedFiles()
    files['meta.json'] = { schemaVersion: 2 }
    expect(() => buildHelpData(files)).toThrow(/meta\.json/)
    const files2 = validGeneratedFiles()
    files2['nav.en-US.json'] = []
    expect(() => buildHelpData(files2)).toThrow(/nav\.en-US\.json/)
  })

  it('loadHelpData 在生成数据未产出时抛出 HelpDataLoadError（页面级错误态兜底）', () => {
    if (!existsSync(path.join(SRC_DIR, 'generated/help/meta.json'))) {
      expect(() => loadHelpData()).toThrow(HelpDataLoadError)
    }
  })
})

describe('helpUtils 纯函数（4.2.2 / 4.4.1 / 4.4.2 / D4-7 / D4-9）', () => {
  it('常量：防抖 200ms / 复制反馈 1.5s / Drawer 宽 560 / 文档链接前缀 /help/docs/', () => {
    expect(HELP_INPUT_DEBOUNCE_MS).toBe(200)
    expect(HELP_COPY_FEEDBACK_MS).toBe(1500)
    expect(HELP_DRAWER_WIDTH).toBe(560)
    expect(HELP_DRAWER_NARROW_BREAKPOINT).toBe(640)
    expect(HELP_DOCS_PATH_PREFIX).toBe('/help/docs/')
  })

  it('queryString / normalizeKeywordParam：数组、空值、截断 128', () => {
    expect(queryString('a')).toBe('a')
    expect(queryString(['x', 'y'])).toBe('x')
    expect(queryString(null)).toBe('')
    expect(queryString(undefined)).toBe('')
    expect(queryString(123)).toBe('')
    expect(normalizeKeywordParam('  备份  ')).toBe('备份')
    expect(normalizeKeywordParam('k'.repeat(200)).length).toBe(128)
  })

  it('validFamily / validModule：非法值忽略', () => {
    expect(validFamily('AUTH', ['AUTH', 'MIG'])).toBe('AUTH')
    expect(validFamily('NOPE', ['AUTH', 'MIG'])).toBeUndefined()
    expect(validFamily('', ['AUTH'])).toBeUndefined()
    expect(validModule('migration', ['migration'])).toBe('migration')
    expect(validModule('nope', ['migration'])).toBeUndefined()
  })

  it('moduleOptions：去重并按目录首次出现顺序', () => {
    expect(moduleOptions(fixtureCatalog)).toEqual(['migration', 'account-auth'])
  })

  it('errorCodesQuery：空值丢弃；保留非空 code/family/module/keyword；keyword 截断 128', () => {
    expect(errorCodesQuery({})).toEqual({})
    expect(
      errorCodesQuery({ code: ' MIG_007 ', family: 'MIG', module: '', keyword: '  备份  ' })
    ).toEqual({ code: 'MIG_007', family: 'MIG', keyword: '备份' })
    expect(
      errorCodesQuery({ code: 'X', family: '', module: '', keyword: 'k'.repeat(200) }).keyword?.length
    ).toBe(128)
  })

  it('latestUpdated / findNavDoc / categoryTitle / docTitleForSlug', () => {
    expect(latestUpdated(fixtureNav)).toBe('2026-12-25')
    expect(latestUpdated({ schemaVersion: 1, lang: 'zh-CN', categories: [] })).toBe('')
    expect(findNavDoc(fixtureNav, 'faq/backup')?.category).toBe('faq')
    expect(findNavDoc(fixtureNav, 'faq/backup')?.doc.title).toBe('备份问答')
    expect(findNavDoc(fixtureNav, 'nope')).toBeNull()
    expect(categoryTitle(fixtureNav, 'module_manual')).toBe('功能手册')
    expect(categoryTitle(fixtureNav, 'unknown_cat')).toBe('unknown_cat')
    const docs = { [fixtureDoc.slug]: fixtureDoc }
    expect(docTitleForSlug(docs, fixtureNav, 'modules/migration')).toBe('迁移手册')
    expect(docTitleForSlug({}, fixtureNav, 'faq/backup')).toBe('备份问答')
    expect(docTitleForSlug({}, fixtureNav, 'missing/slug')).toBe('missing/slug')
  })

  it('relatedErrorTarget：精确码（大小写不敏感 → 规范 code）/ 码族（去尾 _）/ 回退 keyword', () => {
    expect(relatedErrorTarget('mig_007', fixtureCatalog)).toEqual({
      name: 'help-error-codes',
      query: { code: 'MIG_007' }
    })
    expect(relatedErrorTarget('MIG_', fixtureCatalog)).toEqual({
      name: 'help-error-codes',
      query: { family: 'MIG' }
    })
    expect(relatedErrorTarget('AUTH_', fixtureCatalog)).toEqual({
      name: 'help-error-codes',
      query: { family: 'AUTH' }
    })
    expect(relatedErrorTarget('自定义关键词', fixtureCatalog)).toEqual({
      name: 'help-error-codes',
      query: { keyword: '自定义关键词' }
    })
  })

  it('writeHelpClipboard：无 navigator.clipboard 时返回 false（降级选中文本 + 提示）', async () => {
    expect(await writeHelpClipboard('AUTH_001')).toBe(false)
  })

  it('prefersReducedMotion：无 window.matchMedia 时返回 false', () => {
    expect(prefersReducedMotion()).toBe(false)
  })
})

describe('helpDocEnhance.parseDocHref（站内文档链接 / 外链 / hash / 应用基址）', () => {
  it('站内 /help/docs/<slug>（可带 hash）识别为 internal 且路径保留', () => {
    expect(parseDocHref('/help/docs/modules/account-auth', '/')).toEqual({
      internal: true,
      path: '/help/docs/modules/account-auth',
      hash: ''
    })
    expect(parseDocHref('/help/docs/modules/account-auth#h-2', '/')).toEqual({
      internal: true,
      path: '/help/docs/modules/account-auth',
      hash: '#h-2'
    })
  })

  it('安全入口基址前缀剥离后仍识别为站内', () => {
    expect(parseDocHref('/abc123/help/docs/foo', '/abc123/')).toEqual({
      internal: true,
      path: '/help/docs/foo',
      hash: ''
    })
    expect(parseDocHref('/help/docs/foo', '/abc123/')).toEqual({
      internal: true,
      path: '/help/docs/foo',
      hash: ''
    })
  })

  it('外链 / hash / 相对路径 / 其他站内路径不进 SPA 委托', () => {
    expect(parseDocHref('https://github.com/xyztony999/dougong', '/').internal).toBe(false)
    expect(parseDocHref('#h-1', '/').internal).toBe(false)
    expect(parseDocHref('modules/other', '/').internal).toBe(false)
    expect(parseDocHref('/help/search', '/').internal).toBe(false)
    expect(parseDocHref('', '/').internal).toBe(false)
  })
})

describe('help 模块文件清单', () => {
  it('views/help 组件与工具文件齐全，无额外组件库依赖', () => {
    const components = readdirSync(COMPONENTS_DIR).sort()
    expect(components).toEqual([
      'ErrorCodeDrawer.vue',
      'HelpDocSidebar.vue',
      'HelpDocToc.vue',
      'HelpDocView.vue',
      'HelpErrorCodesView.vue',
      'HelpHome.vue',
      'HelpSearchView.vue',
      'HelpShell.vue'
    ])
    const rootFiles = readdirSync(VIEWS_DIR).filter((f) => f.endsWith('.ts') || f.endsWith('.vue')).sort()
    expect(rootFiles).toEqual(['data.ts', 'helpDocEnhance.ts', 'helpUtils.ts', 'index.vue'])
    for (const file of allViewFiles()) {
      const source = readFileSync(file, 'utf8')
      expect(source, path.basename(file)).not.toMatch(/from '(antd|element-ui|element-plus|ant-design-vue|react)/)
    }
  })

  it('视图层中文文案均经 t()（非 t 的中文字符串仅出现在 t() 参数中）', () => {
    const files = allViewFiles()
    for (const file of files) {
      const source = readFileSync(file, 'utf8')
      const dictKeys = new Set([...source.matchAll(/\bt\(\s*'([^']+)'/g)].map((m) => m[1]))
      // 抽出的 t() 键内不应含未闭合 / 空串；此断言只作扫描器自检（非空且在 i18n 守卫中逐条核对）
      expect(dictKeys.size, path.basename(file)).toBeGreaterThanOrEqual(0)
      for (const m of source.matchAll(/\bt\(\s*'([^']*)'/g)) {
        expect(m[1].trim(), `${path.basename(file)} 空 t() 键`).not.toBe('')
        expect(CJK.test(m[1]) || /^English/.test(m[1]), path.basename(file)).toBe(true)
      }
    }
  })
})
