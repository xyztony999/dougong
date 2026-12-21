/**
 * 一键部署（/deploy 页面重做，PageSpec app-mgmt v1.5 增量 / api-app-mgmt.md v1.7）测试：
 * 沿用全仓范式（源码断言 + 纯函数行为级，不引入 @vue/test-utils）：
 *   ① api 层：8 个 Action 全部 /app/deploy/* 三段式；旧 /deploy/templates、/deploy/up 不留；
 *      运行时替换 fetch 核对 URL/method/query/JSON body。
 *   ② 类型逐字段对齐 api v1.7 §B（DeployTemplateItem / DeployedAppItem / 创建/操作/移除/日志）。
 *   ③ 模板固定顺序 + 16 条 summary/description 中文原文逐字进 en-US 字典且英文无中文。
 *   ④ 状态/分类映射、启动/停止/重启启用规则、访问入口、warning 中文提示、错误文案拼接。
 *   ⑤ 表单预校验函数（目录/端口/HTTPS/数据库实例）与数据库引擎过滤/下拉文案。
 *   ⑥ 只读负空间：模板部署按钮、三个写弹窗仅 admin 挂载；行写按钮 isAdmin 门控，日志两角色可用。
 *   ⑦ 凭证一次性/不持久化：只有结果弹窗展示 credentials，完成后清空 resultData；无 storage。
 *   ⑧ 日志档位 200/500/1000 默认 500；关闭清理；加载失败提示。
 *   ⑨ 移除确认：deleteData 默认不勾、勾选才显示破坏性说明、error 确认按钮、失败不关弹窗。
 *   ⑩ 刷新纪律、样式只用 var(--dg-*) / 无写死色值、views 无 fetch/axios、无裸 any。
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import apiSource from '@/api/deploy.ts?raw'
import typesSource from '@/types/deploy.ts?raw'
import indexSource from '../index.vue?raw'
import checkSource from '../check.ts?raw'
import formSource from '../components/DeployFormModal.vue?raw'
import resultSource from '../components/DeployResultModal.vue?raw'
import removeSource from '../components/DeployRemoveModal.vue?raw'
import logSource from '../components/DeployLogDrawer.vue?raw'
import templateModalSource from '../components/DeployTemplateModal.vue?raw'
import templateDeleteSource from '../components/DeployTemplateDeleteModal.vue?raw'
import configModalSource from '../components/DeployConfigModal.vue?raw'
import upgradeModalSource from '../components/DeployUpgradeModal.vue?raw'
import backupModalSource from '../components/DeployBackupModal.vue?raw'
import backupsDrawerSource from '../components/DeployBackupsDrawer.vue?raw'
import tasksDrawerSource from '../components/DeployTasksDrawer.vue?raw'
import { ApiError } from '@/api/http'
import { resetLang, setLang } from '@/i18n'
import { EN_US_DICT } from '@/i18n/locales/en-US'
import {
  DEPLOY_CPU_MAX,
  DEPLOY_CPU_MIN,
  DEPLOY_DEFAULT_DIR_PREFIX,
  DEPLOY_LOG_TAIL_DEFAULT,
  DEPLOY_LOG_TAIL_OPTIONS,
  DEPLOY_MEMORY_MAX,
  DEPLOY_MEMORY_MIN,
  DEPLOY_TEMPLATE_ORDER,
  dbInstanceOptionLabel,
  deployAccessIsLink,
  deployAccessUrl,
  deployCanStart,
  deployCanStopOrRestart,
  deployCategoryItem,
  deployErrorText,
  deployStatusItem,
  deployWarningText,
  hasDeployFormErrors,
  isDeployableDbEngine,
  sortDeployTemplates,
  validateDeployDirectory,
  validateDeployForm,
  validateDeployPort
} from '../check'
import {
  deployAppCreate,
  deployAppList,
  deployAppLogs,
  deployAppRemove,
  deployAppRestart,
  deployAppStart,
  deployAppStop,
  deployTemplateList
} from '@/api/deploy'
import type { DeployTemplateItem, DeployedAppItem } from '@/types/deploy'

const ALL_SOURCES = [
  indexSource,
  checkSource,
  formSource,
  resultSource,
  removeSource,
  logSource,
  templateModalSource,
  templateDeleteSource,
  configModalSource,
  upgradeModalSource,
  backupModalSource,
  backupsDrawerSource,
  tasksDrawerSource
]
const VUE_SOURCES = [
  indexSource,
  formSource,
  resultSource,
  removeSource,
  logSource,
  templateModalSource,
  templateDeleteSource,
  configModalSource,
  upgradeModalSource,
  backupModalSource,
  backupsDrawerSource,
  tasksDrawerSource
]

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

function styleOf(src: string): string {
  return src.slice(src.indexOf('<style scoped>'))
}

function fnBody(src: string, marker: string): string {
  const start = src.indexOf(marker)
  expect(start, `缺少 ${marker}`).toBeGreaterThan(-1)
  const rest = src.slice(start + marker.length)
  const next = rest.search(/\n(?:export\s+)?(?:async\s+)?function\s|\n<\/script>/)
  return next === -1 ? src.slice(start) : src.slice(start, start + marker.length + next)
}

function tKeysOf(src: string): string[] {
  return [...src.matchAll(/\bt\(\s*'([^']*)'/g)].map((m) => m[1])
}

function tplFixture(id: string): DeployTemplateItem {
  return {
    id,
    name: id,
    summary: '',
    description: '',
    category: 'blog',
    image: 'img',
    containerPort: 80,
    defaultHostPort: 8080,
    requiresDatabase: false,
    databaseEngine: '',
    source: 'builtin'
  }
}

function appFixture(patch: Partial<DeployedAppItem> = {}): DeployedAppItem {
  return {
    project: 'wordpress',
    templateId: 'wordpress',
    templateName: 'WordPress',
    directory: '/opt/dougong-apps/wordpress',
    hostPort: 8080,
    domain: '',
    https: false,
    siteId: '',
    dbInstanceId: null,
    dbName: '',
    dbUser: '',
    status: 'running',
    containers: { total: 1, running: 1 },
    accessUrl: '',
    createdBy: 'admin',
    createdAt: '2026-12-19T02:03:04Z',
    image: 'wordpress:6-apache',
    templateImage: 'wordpress:6-apache',
    upgradeAvailable: false,
    runningTaskId: null,
    memoryLimitMb: null,
    cpuLimit: null,
    ...patch
  }
}

afterEach(() => {
  resetLang()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

/** 后端内置 8 模板的中文原文（与 api v1.7 §B 模板表逐字一致） */
const BUILTIN_TEMPLATE_TEXT: ReadonlyArray<{
  id: string
  name: string
  category: string
  summary: string
  description: string
}> = [
  {
    id: 'wordpress',
    name: 'WordPress',
    category: 'blog',
    summary: 'WordPress 博客与内容站点',
    description: '开源博客与内容管理系统；需要 MySQL 或 MariaDB，首次访问向导设置管理员。'
  },
  {
    id: 'cloudreve',
    name: 'Cloudreve',
    category: 'cloud',
    summary: 'Cloudreve 网盘与文件分享',
    description: '自建网盘与分享服务；使用内置 SQLite 存储，管理员密码在首次启动日志查看。'
  },
  {
    id: 'halo',
    name: 'Halo',
    category: 'blog',
    summary: 'Halo 博客与内容站点',
    description: '现代化博客与内容管理系统；使用内置 H2 存储，首次访问设置管理员。'
  },
  {
    id: 'typecho',
    name: 'Typecho',
    category: 'blog',
    summary: 'Typecho 轻量博客',
    description: '轻量博客系统；需要 MySQL 或 MariaDB，使用部署结果中的数据库信息在首次向导中配置。'
  },
  {
    id: 'alist',
    name: 'Alist',
    category: 'cloud',
    summary: 'Alist 网盘与目录列表',
    description: '多存储网盘与目录列表；使用内置 SQLite 存储，首次启动日志查看初始密码。'
  },
  {
    id: 'gitea',
    name: 'Gitea',
    category: 'code',
    summary: 'Gitea 代码托管',
    description: '轻量代码托管与协作平台；使用内置 SQLite 存储，仅暴露 Web 端口，首次访问设置管理员。'
  },
  {
    id: 'wikijs',
    name: 'Wiki.js',
    category: 'knowledge',
    summary: 'Wiki.js 知识库',
    description: '团队知识库与文档系统；使用 SQLite 存储模式，首次访问设置管理员。'
  },
  {
    id: 'nextcloud',
    name: 'Nextcloud',
    category: 'cloud',
    summary: 'Nextcloud 私有云盘',
    description: '私有云盘与协作平台；需要 MySQL 或 MariaDB，自动创建管理员 admin 与随机密码（只显示一次）。'
  }
]

describe('① api 层：8 个接口全部 /app/deploy/* 三段式', () => {
  it('路径齐备且旧路径 /deploy/templates、/deploy/up 不留', () => {
    const paths = [
      '/app/deploy/templates',
      '/app/deploy/apps',
      '/app/deploy/logs',
      '/app/deploy/create',
      '/app/deploy/start',
      '/app/deploy/stop',
      '/app/deploy/restart',
      '/app/deploy/remove'
    ]
    for (const path of paths) {
      expect(apiSource, path).toContain(`'${path}'`)
    }
    expect(apiSource).not.toContain("'/deploy/templates'")
    expect(apiSource).not.toContain("'/deploy/up'")
    expect(apiSource).not.toContain('deployTemplates')
    expect(apiSource).not.toContain('deployUp')
  })

  it('8 个函数名与 PageSpec Action 一一对应；5 个写操作 POST + CSRF', () => {
    const fns = [
      'deployTemplateList',
      'deployAppList',
      'deployAppLogs',
      'deployAppCreate',
      'deployAppStart',
      'deployAppStop',
      'deployAppRestart',
      'deployAppRemove'
    ]
    for (const fn of fns) {
      expect(apiSource, fn).toContain(`export function ${fn}(`)
    }
    for (const fn of ['deployAppCreate', 'deployAppStart', 'deployAppStop', 'deployAppRestart', 'deployAppRemove']) {
      expect(fnBody(apiSource, `export function ${fn}`), fn).toContain("method: 'POST'")
    }
    for (const fn of ['deployTemplateList', 'deployAppList', 'deployAppLogs']) {
      expect(fnBody(apiSource, `export function ${fn}`), fn).not.toContain("method: 'POST'")
    }
    expect(fnBody(apiSource, 'export function deployAppLogs')).toContain('query: { project, tail }')
  })

  it('运行时：8 次调用分别命中 /app/deploy/*、方法与请求体正确', async () => {
    const calls: Array<{ url: string; method: string; body: unknown }> = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init?: RequestInit) => {
        calls.push({
          url: String(url),
          method: init?.method ?? 'GET',
          body: init?.body === undefined ? undefined : JSON.parse(String(init.body))
        })
        return new Response(JSON.stringify({ code: 0, message: '', data: {} }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' }
        })
      })
    )
    await deployTemplateList()
    await deployAppList()
    await deployAppLogs('wordpress', 500)
    await deployAppCreate({
      templateId: 'wordpress',
      directory: '/opt/dougong-apps/wordpress',
      hostPort: 8080
    })
    await deployAppStart({ project: 'wordpress' })
    await deployAppStop({ project: 'wordpress' })
    await deployAppRestart({ project: 'wordpress' })
    await deployAppRemove({ project: 'wordpress', deleteData: true })

    expect(calls.map((c) => c.url)).toEqual([
      '/app/deploy/templates',
      '/app/deploy/apps',
      '/app/deploy/logs?project=wordpress&tail=500',
      '/app/deploy/create',
      '/app/deploy/start',
      '/app/deploy/stop',
      '/app/deploy/restart',
      '/app/deploy/remove'
    ])
    expect(calls.map((c) => c.method)).toEqual([
      'GET',
      'GET',
      'GET',
      'POST',
      'POST',
      'POST',
      'POST',
      'POST'
    ])
    expect(calls[2].body).toBeUndefined()
    expect(calls[3].body).toEqual({
      templateId: 'wordpress',
      directory: '/opt/dougong-apps/wordpress',
      hostPort: 8080
    })
    expect(calls[4].body).toEqual({ project: 'wordpress' })
    expect(calls[7].body).toEqual({ project: 'wordpress', deleteData: true })
  })
})

describe('② 类型逐字段对齐 api v1.7 §B', () => {
  it('DeployTemplateItem / DeployedAppItem / 创建 / 日志 / 操作 / 移除字段齐备', () => {
    for (const field of [
      'summary: string',
      'description: string',
      'category: DeployTemplateCategory',
      'image: string',
      'containerPort: number',
      'defaultHostPort: number',
      'requiresDatabase: boolean',
      "databaseEngine: '' | 'mysql'"
    ]) {
      expect(typesSource, field).toContain(field)
    }
    for (const field of [
      'templateId: string',
      'templateName: string',
      'directory: string',
      'hostPort: number',
      'domain: string',
      'https: boolean',
      'siteId: string',
      'dbInstanceId: number | null',
      'dbName: string',
      'dbUser: string',
      'status: DeployAppStatus',
      'containers: DeployAppContainers',
      'accessUrl: string',
      'createdBy: string',
      'createdAt: string'
    ]) {
      expect(typesSource, field).toContain(field)
    }
    for (const field of [
      'credentials?: DeployCredentials',
      'warnings: DeployWarning[]',
      'lines: string[]',
      'generatedAt: string',
      'memoryLimitMb?: number',
      'cpuLimit?: number',
      'deleteData?: boolean',
      'dataDeleted: boolean',
      'siteRemoved: boolean',
      'databaseRemoved: boolean',
      'port: number',
      'password: string'
    ]) {
      expect(typesSource, field).toContain(field)
    }
    expect(typesSource).toContain("export type DeployAppStatus = 'running' | 'partial' | 'stopped' | 'missing' | 'unavailable'")
  })
})

describe('③ 模板固定顺序与 en-US 字典（summary/description 逐字）', () => {
  it('固定顺序 wordpress → cloudreve → halo → typecho → alist → gitea → wikijs → nextcloud + 8 个新增内置模板', () => {
    expect(DEPLOY_TEMPLATE_ORDER).toEqual([
      'wordpress',
      'cloudreve',
      'halo',
      'typecho',
      'alist',
      'gitea',
      'wikijs',
      'nextcloud',
      'uptime-kuma',
      'vaultwarden',
      'n8n',
      'ghost',
      'memos',
      'syncthing',
      'nocodb',
      'freshrss'
    ])
    const shuffled = [
      tplFixture('nextcloud'),
      tplFixture('wordpress'),
      tplFixture('freshrss'),
      tplFixture('gitea'),
      tplFixture('halo'),
      tplFixture('unknown-app'),
      tplFixture('cloudreve'),
      tplFixture('n8n'),
      tplFixture('wikijs'),
      tplFixture('typecho'),
      tplFixture('alist')
    ]
    expect(sortDeployTemplates(shuffled).map((item) => item.id)).toEqual([
      'wordpress',
      'cloudreve',
      'halo',
      'typecho',
      'alist',
      'gitea',
      'wikijs',
      'nextcloud',
      'n8n',
      'freshrss',
      'unknown-app'
    ])
  })

  it('8 模板 × summary/description 16 条中文原文逐字进 EN_US_DICT，英文非空且不含中文', () => {
    expect(BUILTIN_TEMPLATE_TEXT).toHaveLength(8)
    for (const tpl of BUILTIN_TEMPLATE_TEXT) {
      for (const key of [tpl.summary, tpl.description]) {
        const en = EN_US_DICT[key]
        expect(en, `字典缺少模板文案：${key}`).toBeDefined()
        expect(en.trim().length).toBeGreaterThan(0)
        expect(en).not.toMatch(/[\u4e00-\u9fff]/)
      }
    }
  })

  it('部署视图/check 中所有 t() 字面量键都在 EN_US_DICT 中', () => {
    const keys = new Set<string>()
    for (const src of ALL_SOURCES) {
      for (const key of tKeysOf(src)) keys.add(key)
    }
    expect(keys.size).toBeGreaterThan(50)
    for (const key of keys) {
      expect(EN_US_DICT[key], `缺少英文词条：${key}`).toBeDefined()
      expect(EN_US_DICT[key]).not.toMatch(/[\u4e00-\u9fff]/)
    }
  })

  it('分类与状态标签的中文原文也在字典中（经函数动态 t()）', () => {
    for (const category of ['blog', 'cloud', 'code', 'knowledge', 'tools', 'custom']) {
      expect(() => deployCategoryItem(category)).not.toThrow()
    }
    setLang('en-US')
    for (const category of ['blog', 'cloud', 'code', 'knowledge', 'tools', 'custom']) {
      const item = deployCategoryItem(category)
      expect(item.label).not.toMatch(/[\u4e00-\u9fff]/)
    }
    for (const status of ['running', 'partial', 'stopped', 'missing', 'unavailable']) {
      const item = deployStatusItem(status)
      expect(item.label).not.toMatch(/[\u4e00-\u9fff]/)
    }
    resetLang()
  })
})

describe('④ 状态/分类映射、操作启用规则、访问入口、warnings、错误文案', () => {
  it('deploy_app_status 5 态映射（中文 + NTag 配色）；未知状态原样 default', () => {
    expect(deployStatusItem('running')).toEqual({ label: '运行中', tag: 'success' })
    expect(deployStatusItem('partial')).toEqual({ label: '部分运行', tag: 'warning' })
    expect(deployStatusItem('stopped')).toEqual({ label: '已停止', tag: 'default' })
    expect(deployStatusItem('missing')).toEqual({ label: '已丢失', tag: 'error' })
    expect(deployStatusItem('unavailable')).toEqual({ label: '不可用', tag: 'default' })
    expect(deployStatusItem('other')).toEqual({ label: 'other', tag: 'default' })
    setLang('en-US')
    expect(deployStatusItem('running').label).toBe(EN_US_DICT['运行中'])
    expect(deployStatusItem('partial').label).toBe(EN_US_DICT['部分运行'])
    expect(deployStatusItem('stopped').label).toBe(EN_US_DICT['已停止'])
    expect(deployStatusItem('missing').label).toBe(EN_US_DICT['已丢失'])
    expect(deployStatusItem('unavailable').label).toBe(EN_US_DICT['不可用'])
  })

  it('分类映射：blog/cloud/code/knowledge/tools/custom + 未知分类原样 default', () => {
    expect(deployCategoryItem('blog')).toEqual({ label: '博客', tag: 'info' })
    expect(deployCategoryItem('cloud')).toEqual({ label: '云存储', tag: 'success' })
    expect(deployCategoryItem('code')).toEqual({ label: '代码托管', tag: 'default' })
    expect(deployCategoryItem('knowledge')).toEqual({ label: '知识库', tag: 'warning' })
    expect(deployCategoryItem('tools')).toEqual({ label: '工具', tag: 'info' })
    expect(deployCategoryItem('custom')).toEqual({ label: '自定义', tag: 'default' })
    expect(deployCategoryItem('misc')).toEqual({ label: 'misc', tag: 'default' })
  })

  it('启动仅 stopped/missing 可点；停止/重启仅 running/partial 可点', () => {
    expect(deployCanStart('stopped')).toBe(true)
    expect(deployCanStart('missing')).toBe(true)
    expect(deployCanStart('running')).toBe(false)
    expect(deployCanStart('partial')).toBe(false)
    expect(deployCanStart('unavailable')).toBe(false)
    expect(deployCanStopOrRestart('running')).toBe(true)
    expect(deployCanStopOrRestart('partial')).toBe(true)
    expect(deployCanStopOrRestart('stopped')).toBe(false)
    expect(deployCanStopOrRestart('missing')).toBe(false)
    expect(deployCanStopOrRestart('unavailable')).toBe(false)
  })

  it('访问入口：domain 非空 → accessUrl 链接；为空 → http://<当前主机>:<port> 文本', () => {
    const linked = appFixture({
      domain: 'blog.example.com',
      https: true,
      hostPort: 8080,
      accessUrl: 'https://blog.example.com'
    })
    expect(deployAccessIsLink(linked)).toBe(true)
    expect(deployAccessUrl(linked, '203.0.113.10')).toBe('https://blog.example.com')
    expect(deployAccessUrl({ ...linked, accessUrl: '' }, '203.0.113.10')).toBe('https://blog.example.com')
    expect(deployAccessUrl({ ...linked, https: false, accessUrl: '' }, '203.0.113.10')).toBe(
      'http://blog.example.com'
    )
    const plain = appFixture({ domain: '', https: false, hostPort: 8080, accessUrl: '' })
    expect(deployAccessIsLink(plain)).toBe(false)
    expect(deployAccessUrl(plain, '203.0.113.10')).toBe('http://203.0.113.10:8080')
  })

  it('warnings：https_no_certificate / https_attach_failed 中文提示；未知 kind 用 message 原文', () => {
    expect(deployWarningText({ kind: 'https_no_certificate', message: 'raw' })).toBe(
      '没有找到可用的有效证书，已保持 HTTP；可到 SSL 证书页申请或部署证书'
    )
    expect(deployWarningText({ kind: 'https_attach_failed', message: 'raw' })).toBe(
      '自动开启 HTTPS 失败，已保持 HTTP；请到 SSL 证书页处理'
    )
    expect(deployWarningText({ kind: 'future_kind', message: '后端原文消息' })).toBe('后端原文消息')
  })

  it('deployErrorText：ApiError message + data.reason；无 reason 用 message；否则「操作失败」', () => {
    expect(deployErrorText(new ApiError('QD_002', '安装目录不可用', { reason: '目录不存在' }))).toBe(
      '安装目录不可用：目录不存在'
    )
    expect(deployErrorText(new ApiError('QD_007', '应用不存在', null))).toBe('应用不存在')
    expect(deployErrorText(new ApiError('QD_999', '', null))).toBe('操作失败')
    expect(deployErrorText(new Error('boom'))).toBe('操作失败')
  })
})

describe('⑤ 表单预校验与数据库实例选项', () => {
  it('目录：非空 / 绝对路径 / 基名正则', () => {
    expect(validateDeployDirectory('')).toBe('请填写安装目录')
    expect(validateDeployDirectory('   ')).toBe('请填写安装目录')
    expect(validateDeployDirectory('opt/app')).toBe('安装目录须为绝对路径')
    expect(validateDeployDirectory('D:\\opt\\app')).toBe('安装目录须为绝对路径')
    expect(validateDeployDirectory('/')).not.toBeNull()
    expect(validateDeployDirectory('/opt/MyApp')).not.toBeNull()
    expect(validateDeployDirectory('/opt/bad_name')).not.toBeNull()
    expect(validateDeployDirectory('/opt/-bad')).not.toBeNull()
    expect(validateDeployDirectory('/opt/whoami')).toBeNull()
    expect(validateDeployDirectory('/opt/dougong-apps/nextcloud')).toBeNull()
    expect(validateDeployDirectory('/opt/a-b-c9/')).toBeNull()
    expect(validateDeployDirectory(`/${'a'.repeat(65)}`)).not.toBeNull()
  })

  it('端口：1~65535 整数', () => {
    expect(validateDeployPort(null)).toBe('访问端口须为 1~65535 的整数')
    expect(validateDeployPort(0)).toBe('访问端口须为 1~65535 的整数')
    expect(validateDeployPort(65536)).toBe('访问端口须为 1~65535 的整数')
    expect(validateDeployPort(80.5)).toBe('访问端口须为 1~65535 的整数')
    expect(validateDeployPort(Number.NaN)).toBe('访问端口须为 1~65535 的整数')
    expect(validateDeployPort(1)).toBeNull()
    expect(validateDeployPort(8080)).toBeNull()
    expect(validateDeployPort(65535)).toBeNull()
  })

  it('validateDeployForm：A 目录 / B 端口 / C HTTPS 需 domain / D 需数据库须选实例', () => {
    const ok = validateDeployForm({
      requiresDatabase: false,
      directory: '/opt/dougong-apps/halo',
      hostPort: 8090,
      domain: '',
      https: false,
      dbInstanceId: null
    })
    expect(ok).toEqual({ directory: null, hostPort: null, https: null, dbInstanceId: null })
    expect(hasDeployFormErrors(ok)).toBe(false)

    const bad = validateDeployForm({
      requiresDatabase: true,
      directory: 'relative/dir',
      hostPort: 70000,
      domain: '  ',
      https: true,
      dbInstanceId: null
    })
    expect(bad.directory).toBe('安装目录须为绝对路径')
    expect(bad.hostPort).toBe('访问端口须为 1~65535 的整数')
    expect(bad.https).toBe('填写域名后才能开启 HTTPS')
    expect(bad.dbInstanceId).toBe('请选择数据库实例')
    expect(hasDeployFormErrors(bad)).toBe(true)

    const dbOnly = validateDeployForm({
      requiresDatabase: true,
      directory: '/opt/dougong-apps/wordpress',
      hostPort: 8080,
      domain: 'blog.example.com',
      https: true,
      dbInstanceId: null
    })
    expect(dbOnly.directory).toBeNull()
    expect(dbOnly.hostPort).toBeNull()
    expect(dbOnly.https).toBeNull()
    expect(dbOnly.dbInstanceId).toBe('请选择数据库实例')

    const withDb = validateDeployForm({
      requiresDatabase: true,
      directory: '/opt/dougong-apps/wordpress',
      hostPort: 8080,
      domain: 'blog.example.com',
      https: true,
      dbInstanceId: 3
    })
    expect(hasDeployFormErrors(withDb)).toBe(false)
  })

  it('数据库引擎过滤仅 mysql/mariadb；下拉 label 含引擎名 + host:port', () => {
    expect(isDeployableDbEngine('mysql')).toBe(true)
    expect(isDeployableDbEngine('mariadb')).toBe(true)
    expect(isDeployableDbEngine('redis')).toBe(false)
    expect(isDeployableDbEngine('mongodb')).toBe(false)
    expect(isDeployableDbEngine('postgres')).toBe(false)

    const tcpLabel = dbInstanceOptionLabel({
      engine: 'mariadb',
      host: '203.0.113.10',
      port: 3307
    })
    expect(tcpLabel).toContain('MariaDB')
    expect(tcpLabel).toContain('203.0.113.10:3307')
    const mysqlLabel = dbInstanceOptionLabel({ engine: 'mysql', host: '127.0.0.1', port: 3306 })
    expect(mysqlLabel).toContain('MySQL')
    expect(mysqlLabel).toContain('127.0.0.1:3306')
    const socketLabel = dbInstanceOptionLabel({
      engine: 'mysql',
      socketPath: '/run/mysqld/mysqld.sock'
    })
    expect(socketLabel).toContain('MySQL')
  })

  it('常量：tail 档位 200/500/1000 默认 500；目录前缀 /opt/dougong-apps；资源上下限', () => {
    expect([...DEPLOY_LOG_TAIL_OPTIONS]).toEqual([200, 500, 1000])
    expect(DEPLOY_LOG_TAIL_DEFAULT).toBe(500)
    expect(DEPLOY_DEFAULT_DIR_PREFIX).toBe('/opt/dougong-apps')
    expect(DEPLOY_MEMORY_MIN).toBe(64)
    expect(DEPLOY_MEMORY_MAX).toBe(1048576)
    expect(DEPLOY_CPU_MIN).toBe(0.1)
    expect(DEPLOY_CPU_MAX).toBe(64)
  })
})

describe('⑥ 页面结构与只读负空间', () => {
  const indexTemplate = templateOf(indexSource)
  const formTemplate = templateOf(formSource)
  const resultTemplate = templateOf(resultSource)
  const removeTemplate = templateOf(removeSource)
  const logTemplate = templateOf(logSource)

  it('页面标题「一键部署」+ 两区块（应用目录 / 已部署应用）', () => {
    expect(indexTemplate).toContain("{{ t('一键部署') }}")
    expect(indexTemplate).toContain(":title=\"t('应用目录')\"")
    expect(indexTemplate).toContain(":title=\"t('已部署应用')\"")
  })

  it('模板卡片：名称/分类 Tag/简介/说明/默认端口/镜像/需要数据库标记；summary/description 经 t()', () => {
    expect(indexSource).toContain('templates.value = sortDeployTemplates(data.items ?? [])')
    const grid = indexTemplate.slice(
      indexTemplate.indexOf('class="template-grid"'),
      indexTemplate.indexOf('</n-card>')
    )
    expect(grid).toContain('v-for="tpl in templates"')
    expect(grid).toContain('{{ tpl.name }}')
    expect(grid).toContain('deployCategoryItem(tpl.category).label')
    expect(grid).toContain('{{ t(tpl.summary) }}')
    expect(grid).toContain('{{ t(tpl.description) }}')
    expect(grid).toContain("t('默认端口：{port}', { port: tpl.defaultHostPort })")
    expect(grid).toContain("t('镜像：{image}', { image: tpl.image })")
    expect(grid).toContain('v-if="tpl.requiresDatabase"')
    expect(grid).toContain("t('需要数据库')")
  })

  it('模板「部署」按钮仅 admin 渲染（readonly 不渲染）；空/失败/加载态齐备', () => {
    const idx = indexTemplate.indexOf('@click="openDeploy(tpl)"')
    expect(idx).toBeGreaterThan(-1)
    const seg = indexTemplate.slice(Math.max(0, idx - 240), idx + 80)
    expect(seg).toContain('v-if="auth.isAdmin"')
    expect(indexTemplate).toContain("t('暂无可用模板')")
    expect(indexTemplate).toContain(':show="templatesLoading"')
    expect(indexTemplate).toContain('v-if="templatesError"')
    expect(indexTemplate).toContain('@click="loadTemplates">{{ t(\'重试\') }}')
  })

  it('写弹窗仅 admin 挂载；日志抽屉两角色共用（无 isAdmin 门控）', () => {
    for (const tag of ['<deploy-form-modal', '<deploy-result-modal', '<deploy-remove-modal']) {
      const idx = indexTemplate.indexOf(tag)
      expect(idx, tag).toBeGreaterThan(-1)
      const seg = indexTemplate.slice(idx, idx + 120)
      expect(seg, tag).toContain('v-if="auth.isAdmin"')
    }
    const logIdx = indexTemplate.indexOf('<deploy-log-drawer')
    expect(logIdx).toBeGreaterThan(-1)
    expect(indexTemplate.slice(logIdx, logIdx + 120)).not.toContain('auth.isAdmin')
  })

  it('行操作：启动/停止/重启/修改配置/升级/备份/移除仅在 isAdmin 分支内；日志/备份记录/任务记录两角色可用', () => {
    const fn = fnBody(indexSource, 'function renderActions')
    expect(fn).toContain('if (auth.isAdmin && !locked)')
    const logsIdx = fn.indexOf("key: 'logs'")
    expect(logsIdx).toBeGreaterThan(-1)
    const beforeLogs = fn.slice(0, logsIdx)
    const afterLogs = fn.slice(logsIdx)
    expect(beforeLogs).toContain('if (auth.isAdmin && !locked)')
    expect(beforeLogs).toContain("key: 'start'")
    expect(beforeLogs).toContain("key: 'stop'")
    expect(beforeLogs).toContain("key: 'restart'")
    expect(beforeLogs).toContain("key: 'config'")
    expect(beforeLogs).toContain("key: 'upgrade'")
    expect(beforeLogs).toContain("key: 'backup'")
    expect(afterLogs).toContain('if (auth.isAdmin && !locked)')
    expect(afterLogs).toContain("key: 'remove'")
    expect(afterLogs).toContain("key: 'backups'")
    expect(afterLogs).toContain("key: 'tasks'")
    // 操作守卫：非 admin 不发写请求；两处入口函数同样 isAdmin 门控
    const operate = fnBody(indexSource, 'async function operate')
    expect(operate).toContain('if (!auth.isAdmin || actingKey.value !== null) return')
    expect(fnBody(indexSource, 'function openDeploy')).toContain('if (!auth.isAdmin) return')
    expect(fnBody(indexSource, 'function openRemove')).toContain('if (!auth.isAdmin || deployAppLocked(row)) return')
    // 日志打开无角色门控
    expect(fnBody(indexSource, 'function openLogs')).not.toContain('isAdmin')
  })

  it('表格列：应用/状态/访问入口/镜像/安装目录/端口/创建时间/操作；空态「还没有部署应用」', () => {
    for (const title of ['应用', '状态', '访问入口', '镜像', '安装目录', '端口', '创建时间', '操作']) {
      expect(indexSource, title).toContain(`title: t('${title}')`)
    }
    expect(indexSource).toContain('deployStatusItem(row.status)')
    expect(indexSource).toContain("ellipsis: { tooltip: true }")
    expect(indexSource).toContain('formatDateTime(row.createdAt)')
    expect(indexTemplate).toContain(`:description="t('还没有部署应用')"`)
  })

  it('操作中 loading 防重复（一次一个写请求）', () => {
    expect(indexSource).toContain('const actingKey = ref<string | null>(null)')
    expect(indexSource).toContain('const busy = actingKey.value !== null')
    expect(indexSource).toContain('loading: actingKey.value === opKey(row.project, \'start\')')
    expect(indexSource).toContain('disabled: busy || !deployCanStart(row.status)')
    expect(indexSource).toContain('disabled: busy || !deployCanStopOrRestart(row.status)')
    expect(indexSource).toContain('disabled: busy,')
    expect(indexSource).toContain('actingKey.value = null')
  })

  it('部署弹窗字段/默认值/校验/数据库选择/失败处理', () => {
    expect(formTemplate).toContain(':mask-closable="false"')
    expect(formSource).toContain('`${DEPLOY_DEFAULT_DIR_PREFIX}/${tpl.id}`')
    expect(formSource).toContain('form.hostPort = tpl.defaultHostPort')
    expect(formTemplate).toContain(':min="1"')
    expect(formTemplate).toContain(':max="65535"')
    expect(formTemplate).toContain('placeholder="blog.example.com"')
    expect(formTemplate).toContain(':disabled="!domainFilled || submitting"')
    expect(formSource).toContain('if (value.trim() === \'\') form.https = false')
    expect(formTemplate).toContain('v-if="requiresDatabase"')
    expect(formSource).toContain('instanceList()')
    expect(formSource).toContain('isDeployableDbEngine')
    expect(formSource).toContain('dbInstanceOptionLabel')
    expect(formTemplate).toContain("t('自动建库建用户并写入应用配置，随机密码只在结果里显示一次。')")
    expect(formTemplate).toContain('v-if="dbError"')
    expect(formTemplate).toContain('@click="loadDbInstances"')
    expect(formTemplate).toContain('type="warning"')
    expect(formTemplate).toContain('<router-link to="/env">')
    expect(formTemplate).toContain("t('去环境管理安装')")
    expect(formSource).toContain('dbLoading.value || dbError.value !== null || dbOptions.value.length === 0')
    expect(formTemplate).toContain(':min="DEPLOY_MEMORY_MIN"')
    expect(formTemplate).toContain(':max="DEPLOY_MEMORY_MAX"')
    expect(formTemplate).toContain(':min="DEPLOY_CPU_MIN"')
    expect(formTemplate).toContain(':max="DEPLOY_CPU_MAX"')
    expect(formTemplate).toContain(':step="0.1"')
    expect(formTemplate).toContain(":placeholder=\"t('不限')\"")
  })

  it('部署提交：先预校验再 deployAppCreate；成功 emit deployed；失败 message.error；不展示密码', () => {
    const submit = fnBody(formSource, 'async function submit')
    const validateIdx = submit.indexOf('validateDeployForm(')
    const createIdx = submit.indexOf('deployAppCreate(')
    expect(validateIdx).toBeGreaterThan(-1)
    expect(createIdx).toBeGreaterThan(validateIdx)
    expect(submit).toContain('if (hasDeployFormErrors(checked)) return')
    expect(submit).toContain("emit('deployed', data)")
    expect(submit).toContain('message.error(deployErrorText(e))')
    expect(formTemplate).toContain(':loading="submitting"')
    expect(formTemplate).toContain(':disabled="submitDisabled"')
    expect(formTemplate).not.toContain('password')
    expect(formSource.toLowerCase()).not.toContain('password')
    expect(formSource).not.toContain('localStorage')
    expect(formSource).not.toContain('sessionStorage')
  })

  it('部署成功：关闭表单并打开结果弹窗；完成关闭后清空凭证并重拉列表', () => {
    const onDeployed = fnBody(indexSource, 'function onDeployed')
    expect(onDeployed).toContain('formShow.value = false')
    expect(onDeployed).toContain('resultData.value = data')
    expect(onDeployed).toContain('resultShow.value = true')
    const onDone = fnBody(indexSource, 'function onResultDone')
    expect(onDone).toContain('resultData.value = null')
    expect(onDone).toContain('loadApps()')
  })

  it('凭证只显示一次/不持久化：仅结果弹窗展示 credentials；页面/表格不出现 password；无 storage', () => {
    for (const src of ALL_SOURCES) {
      expect(src).not.toContain('localStorage')
      expect(src).not.toContain('sessionStorage')
      expect(src).not.toContain('indexedDB')
    }
    expect(indexSource.toLowerCase()).not.toContain('password')
    expect(formSource.toLowerCase()).not.toContain('password')
    expect(removeSource.toLowerCase()).not.toContain('password')
    expect(logSource.toLowerCase()).not.toContain('password')
    expect(resultSource).toContain('credentials')
    expect(resultSource).toContain('db.password')
    expect(resultSource).toContain('admin.password')
  })

  it('结果弹窗：访问入口 + warnings + 数据库/管理员凭证 + 复制 + 警告 + 完成', () => {
    expect(resultTemplate).toContain('deployWarningText(warning)')
    expect(resultTemplate).toContain("t('访问入口')")
    expect(resultTemplate).toContain("t('密码只显示这一次，请立即保存')")
    expect(resultTemplate).toContain("t('数据库连接信息')")
    expect(resultTemplate).toContain("t('管理员账号')")
    expect(resultTemplate).toContain('{{ databaseHint }}')
    expect(resultTemplate).toContain('{{ row.value }}')
    expect(resultTemplate).toContain("t('复制')")
    expect(resultTemplate).toContain("t('完成')")
    expect(resultTemplate).toContain('v-if="hasCredentials"')
    expect(resultSource).toContain('navigator.clipboard.writeText(value)')
    expect(resultSource).toContain("t('容器内连接地址为 {host}:{port}'")
    for (const field of ['db.host', 'db.port', 'db.name', 'db.user', 'db.password', 'admin.username', 'admin.password']) {
      expect(resultSource, field).toContain(field)
    }
    expect(resultSource).toContain(':mask-closable="false"')
    expect(resultSource).toContain(':closable="false"')
    expect(resultSource).toContain('show.value = false')
    expect(resultSource).toContain("emit('done')")
    const finish = fnBody(resultSource, 'function finish')
    expect(finish).toContain('show.value = false')
    expect(finish).toContain("emit('done')")
  })

  it('移除确认弹窗：展示四字段；deleteData 默认不勾；勾选才显示破坏性说明；error 确认按钮', () => {
    expect(removeTemplate).toContain('{{ app.project }}')
    expect(removeTemplate).toContain('{{ app.directory }}')
    expect(removeTemplate).toContain('v-if="app.dbName !== \'\'"')
    expect(removeTemplate).toContain('{{ app.dbName }}')
    expect(removeTemplate).toContain('v-if="app.domain !== \'\'"')
    expect(removeTemplate).toContain('{{ app.domain }}')
    expect(removeSource).toContain('const deleteData = ref(false)')
    expect(removeSource).toContain(':mask-closable="false"')
    expect(removeTemplate).toContain("t('同时删除数据')")
    expect(removeTemplate).toContain('v-if="deleteData"')
    expect(removeTemplate).toContain('type="error"')
    expect(removeTemplate).toContain("t('确认移除')")
    expect(resultSource).not.toContain('deleteData')
    expect(removeSource).toContain('deployAppRemove({ project: target.project, deleteData: deleteData.value })')
    expect(removeSource).toContain("message.success(t('已移除'))")
    expect(removeSource).toContain("emit('removed')")
    expect(removeSource).toContain('message.error(deployErrorText(e))')
    expect(fnBody(indexSource, 'function onRemoved')).toContain('loadApps()')
  })

  it('日志抽屉：宽 720；标题含项目名；tail 档位默认 500；空态/失败/清理', () => {
    expect(logTemplate).toContain(':width="720"')
    expect(logTemplate).toContain('placement="right"')
    expect(logTemplate).toContain("t('应用日志 · {project}', { project })")
    expect(logSource).toContain("import { DEPLOY_LOG_TAIL_DEFAULT, DEPLOY_LOG_TAIL_OPTIONS, deployErrorText } from '../check'")
    expect(logSource).toContain('const tail = ref<number>(DEPLOY_LOG_TAIL_DEFAULT)')
    expect(logSource).toContain('DEPLOY_LOG_TAIL_OPTIONS.map')
    expect(logSource).toContain('deployAppLogs(props.project, tail.value)')
    expect(logTemplate).toContain("t('暂无日志')")
    expect(logTemplate).toContain('v-if="loadError"')
    expect(logTemplate).toContain("t('刷新')")
    expect(logSource).toContain('function onTailChange')
    expect(logSource).toContain('void loadLogs()')
    const watchClose = logSource.slice(logSource.indexOf('watch(\n  show'))
    expect(watchClose).toContain('resetState()')
    expect(logSource).toContain('lines.value = []')
  })

  it('刷新纪律：进入页面并行拉两份清单；模板不随刷新按钮重复拉取；成功后重拉 appList', () => {
    expect(indexSource).toContain('void Promise.all([loadTemplates(), loadApps()])')
    expect(indexTemplate).toContain('@click="loadApps">{{ t(\'刷新\') }}')
    expect(fnBody(indexSource, 'async function loadTemplates')).not.toContain('deployAppList')
    expect(fnBody(indexSource, 'async function loadApps')).not.toContain('deployTemplateList')
    const operate = fnBody(indexSource, 'async function operate')
    expect(operate).toContain('await loadApps()')
  })

  it('样式只用 var(--dg-*) / Naive 主题变量：无写死 hex/rgba；模板网格响应式', () => {
    for (const src of VUE_SOURCES) {
      const style = styleOf(src)
      expect(style, 'style block missing').toContain('<style scoped>')
      expect(style).not.toMatch(/#[0-9a-fA-F]{3,8}\b/)
      expect(style).not.toMatch(/rgba?\(/)
      expect(style).toContain('var(--dg-')
    }
    expect(styleOf(indexSource)).toContain('grid-template-columns: repeat(auto-fill, minmax(280px, 1fr))')
  })

  it('views 无 fetch/axios；部署源码无裸 any；仅用 Naive UI', () => {
    for (const src of ALL_SOURCES) {
      expect(src).not.toMatch(/\bfetch\s*\(/)
      expect(src).not.toMatch(/\baxios\b/)
      expect(src).not.toMatch(/(?::\s*any\b|as\s+any\b|<any>)/)
    }
    expect(apiSource).not.toMatch(/\bfetch\s*\(/)
    expect(apiSource).toContain("from './http'")
    for (const src of VUE_SOURCES) {
      expect(src).not.toMatch(/from 'element-plus'|from 'ant-design-vue'|from 'vuetify'/)
    }
  })
})
