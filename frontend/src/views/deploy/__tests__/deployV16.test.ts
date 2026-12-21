/**
 * v0.8.1 B2 一键部署增强（PageSpec app-mgmt v1.6 4.6~4.9；api v1.8）测试：
 *   ① api 层 11 个新 Action（/app/deploy/*）+ templates category 筛选 + download 流式
 *   ② 类型字段（模板 source/composeContent；已部署应用 image/templateImage/upgradeAvailable/
 *      runningTaskId/memoryLimitMb/cpuLimit；备份 / 任务 / 更新请求）
 *   ③ check 纯函数：模板校验表单 / QD_013 三步定位 / QD_015 引用清单 / 任务原因文案 /
 *      在途锁定 / 备份状态 / deployWriteError
 *   ④ 页面结构：分类筛选 + 自定义模板入口（admin）+ 自定义卡片编辑删除 + 镜像/有新版本列 +
 *      在途任务替换「查看任务」+ 行操作完整性；写入口 admin 专属、抽屉两角色共用
 *   ⑤ 新增弹窗 / 抽屉源码断言（QD_013~020 落点、5s 轮询、无还原/回滚/取消入口）
 *   ⑥ 中英文文案键齐备、样式变量、无 fetch/localStorage
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import apiSource from '@/api/deploy.ts?raw'
import typesSource from '@/types/deploy.ts?raw'
import indexSource from '../index.vue?raw'
import checkSource from '../check.ts?raw'
import templateModalSource from '../components/DeployTemplateModal.vue?raw'
import templateDeleteSource from '../components/DeployTemplateDeleteModal.vue?raw'
import configModalSource from '../components/DeployConfigModal.vue?raw'
import upgradeModalSource from '../components/DeployUpgradeModal.vue?raw'
import backupModalSource from '../components/DeployBackupModal.vue?raw'
import backupsDrawerSource from '../components/DeployBackupsDrawer.vue?raw'
import tasksDrawerSource from '../components/DeployTasksDrawer.vue?raw'
import { ApiError } from '@/api/http'
import { EN_US_DICT } from '@/i18n/locales/en-US'
import { resetLang, setLang } from '@/i18n'
import {
  COMPOSE_CONTENT_MAX_BYTES,
  COMPOSE_PLACEHOLDERS,
  DEPLOY_CATEGORY_VALUES,
  deployAppLocked,
  deployBackupSizeText,
  deployCategoryOptions,
  deploySourceItem,
  deployTaskActionItem,
  deployTaskIdOf,
  deployTaskReasonText,
  deployTaskStatusItem,
  deployTemplateErrorView,
  deployTemplateInUseApps,
  deployWriteError,
  validateDeployTemplateForm,
  validateTemplateSlug,
  composeByteLength
} from '../check'
import {
  deployAppBackup,
  deployAppBackupDelete,
  deployAppBackups,
  deployAppTaskDetail,
  deployAppTaskList,
  deployAppUpdate,
  deployAppUpgrade,
  deployTemplateCreate,
  deployTemplateDelete,
  deployTemplateList,
  deployTemplateUpdate
} from '@/api/deploy'
import type { DeployedAppItem } from '@/types/deploy'

const ALL_SOURCES = [
  indexSource,
  checkSource,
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
    createdAt: '2026-12-21T00:00:00Z',
    image: 'wordpress:6-apache',
    templateImage: 'wordpress:6.5-apache',
    upgradeAvailable: true,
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

describe('① api 层（11 个新 Action + templates 分类筛选）', () => {
  const ACTIONS: ReadonlyArray<[string, 'GET' | 'POST', string]> = [
    ['deployTemplateCreate', 'POST', '/app/deploy/template-create'],
    ['deployTemplateUpdate', 'POST', '/app/deploy/template-update'],
    ['deployTemplateDelete', 'POST', '/app/deploy/template-delete'],
    ['deployAppUpdate', 'POST', '/app/deploy/update'],
    ['deployAppUpgrade', 'POST', '/app/deploy/upgrade'],
    ['deployAppBackup', 'POST', '/app/deploy/backup'],
    ['deployAppBackups', 'GET', '/app/deploy/backups'],
    ['deployAppBackupDelete', 'POST', '/app/deploy/backup-delete'],
    ['deployAppTaskList', 'GET', '/app/deploy/task-list'],
    ['deployAppTaskDetail', 'GET', '/app/deploy/task-detail']
  ]

  it('每个 Action 函数与路径 / 方法对齐（全部 /app/deploy/* 三段式）', () => {
    for (const [fn, method, path] of ACTIONS) {
      expect(apiSource, fn).toContain(`export function ${fn}(`)
      const body = fnBody(apiSource, `export function ${fn}`)
      expect(body, fn).toContain(`'${path}'`)
      if (method === 'POST') expect(body, fn).toContain("method: 'POST'")
      else expect(body, fn).not.toContain("method: 'POST'")
    }
    expect(apiSource).toContain("'/app/deploy/backup-download'")
    expect(apiSource).toContain('downloadFile')
    expect(apiSource).toContain('export function deployAppBackupDownload(')
  })

  it('templates 支持可选 category；backups/task-list/task-detail 查询参数齐全', () => {
    expect(fnBody(apiSource, 'export function deployTemplateList')).toContain('query: { category }')
    const backups = fnBody(apiSource, 'export function deployAppBackups')
    expect(backups).toContain('query: { project }')
    const taskList = fnBody(apiSource, 'export function deployAppTaskList')
    for (const q of ['project: q.project', 'action: q.action', 'status: q.status', 'page: q.page', 'pageSize: q.pageSize']) {
      expect(taskList).toContain(q)
    }
    expect(fnBody(apiSource, 'export function deployAppTaskDetail')).toContain('query: { taskId }')
  })

  it('运行时调用命中路径 / 方法与请求体', async () => {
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
    await deployTemplateList('tools')
    await deployTemplateCreate({
      slug: 'my-app',
      name: 'My App',
      containerPort: 80,
      defaultHostPort: 8080,
      requiresDatabase: false,
      composeContent: 'services: {}'
    })
    await deployTemplateUpdate({
      slug: 'my-app',
      name: 'My App',
      containerPort: 80,
      defaultHostPort: 8080,
      requiresDatabase: false,
      composeContent: 'services: {}'
    })
    await deployTemplateDelete('my-app')
    await deployAppUpdate({ project: 'my-app', hostPort: 8080, domain: '', https: false })
    await deployAppUpgrade('my-app')
    await deployAppBackup('my-app', true)
    await deployAppBackups('my-app')
    await deployAppBackupDelete(3)
    await deployAppTaskList({ project: 'my-app', action: 'upgrade', status: 'running', page: 2, pageSize: 20 })
    await deployAppTaskDetail(9)

    expect(calls.map((c) => c.url)).toEqual([
      '/app/deploy/templates?category=tools',
      '/app/deploy/template-create',
      '/app/deploy/template-update',
      '/app/deploy/template-delete',
      '/app/deploy/update',
      '/app/deploy/upgrade',
      '/app/deploy/backup',
      '/app/deploy/backups?project=my-app',
      '/app/deploy/backup-delete',
      '/app/deploy/task-list?project=my-app&action=upgrade&status=running&page=2&pageSize=20',
      '/app/deploy/task-detail?taskId=9'
    ])
    expect(calls.map((c) => c.method)).toEqual([
      'GET', 'POST', 'POST', 'POST', 'POST', 'POST', 'POST', 'GET', 'POST', 'GET', 'GET'
    ])
    expect(calls[3].body).toEqual({ slug: 'my-app' })
    expect(calls[5].body).toEqual({ project: 'my-app' })
    expect(calls[6].body).toEqual({ project: 'my-app', includeData: true })
    expect(calls[8].body).toEqual({ backupId: 3 })
  })
})

describe('② 类型字段（api v1.8 逐字段）', () => {
  it('DeployTemplateItem / DeployedAppItem / 新接口结构字段齐备', () => {
    for (const field of [
      'source: DeployTemplateSource',
      'composeContent?: string',
      "export type DeployTemplateSource = 'builtin' | 'custom'",
      'image: string',
      'templateImage: string',
      'upgradeAvailable: boolean',
      'runningTaskId: number | null',
      'memoryLimitMb: number | null',
      'cpuLimit: string | null'
    ]) {
      expect(typesSource, field).toContain(field)
    }
    for (const field of [
      'export interface DeployTemplateSaveRequest',
      'export interface DeployTemplateContentErrorData',
      'export interface DeployAppUpdateRequest',
      'export interface DeployAppUpdateData',
      'export interface DeployAppBackupData',
      'export interface DeployBackupItem',
      'export interface DeployAppTaskItem',
      'export interface DeployAppTaskDetail',
      'change: string[]'.replace('change', 'changed')
    ]) {
      expect(typesSource, field).toContain(field)
    }
  })
})

describe('③ check 纯函数', () => {
  it('模板标识 / 表单预校验 / compose 字节上限与占位符', () => {
    expect(validateTemplateSlug('my-app')).toBeNull()
    expect(validateTemplateSlug('')).not.toBeNull()
    expect(validateTemplateSlug('Bad_Name')).not.toBeNull()
    expect(validateTemplateSlug('a'.repeat(33))).not.toBeNull()
    expect(COMPOSE_PLACEHOLDERS).toHaveLength(9)
    expect(COMPOSE_PLACEHOLDERS).toContain('{{ADMIN_PASSWORD}}')
    expect(COMPOSE_CONTENT_MAX_BYTES).toBe(65536)
    expect(composeByteLength('abc')).toBe(3)
    expect(composeByteLength('中文')).toBe(6)
    const ok = validateDeployTemplateForm({
      slug: 'my-app',
      name: 'My App',
      containerPort: 80,
      defaultHostPort: 8080,
      composeContent: 'services: {}'
    })
    expect(ok).toEqual({ slug: null, name: null, containerPort: null, defaultHostPort: null, composeContent: null })
    const bad = validateDeployTemplateForm({
      slug: '',
      name: '',
      containerPort: 0,
      defaultHostPort: 70000,
      composeContent: 'x'.repeat(COMPOSE_CONTENT_MAX_BYTES + 1)
    })
    expect(bad.slug).not.toBeNull()
    expect(bad.name).not.toBeNull()
    expect(bad.containerPort).not.toBeNull()
    expect(bad.defaultHostPort).not.toBeNull()
    expect(bad.composeContent).not.toBeNull()
  })

  it('QD_013 三步定位：syntax / docker_unavailable / placeholder / guard / builtin', () => {
    expect(deployTemplateErrorView({ reason: 'syntax', detail: 'yaml: line 3 bad' })).toEqual({
      title: 'compose 语法校验未通过',
      detail: 'yaml: line 3 bad',
      hits: ''
    })
    expect(deployTemplateErrorView({ reason: 'docker_unavailable' }).title).toContain('本机不能执行 docker compose')
    const placeholder = deployTemplateErrorView({ reason: 'placeholder', hits: ['{{NOPE}}'] })
    expect(placeholder.title).toContain('只允许以下占位符')
    expect(placeholder.hits).toContain('{{NOPE}}')
    const guard = deployTemplateErrorView({ reason: 'guard', hits: [{ rule: 'privileged', line: 5 }] })
    expect(guard.title).toContain('高危配置')
    expect(guard.hits).toContain('privileged')
    expect(guard.hits).toContain('5')
    expect(deployTemplateErrorView({ reason: 'builtin' }).title).toContain('内置模板')
    setLang('en-US')
    expect(deployTemplateErrorView({ reason: 'syntax' }).title).toBe(EN_US_DICT['compose 语法校验未通过'])
  })

  it('分类筛选选项 / 来源 Tag / QD_015 / QD_016 / 原因文案 / 备份大小', () => {
    expect(DEPLOY_CATEGORY_VALUES).toEqual(['blog', 'cloud', 'code', 'knowledge', 'tools', 'custom'])
    expect(deployCategoryOptions()[0]).toEqual({ label: '全部', value: '' })
    expect(deploySourceItem('builtin').tag).toBe('success')
    expect(deploySourceItem('custom').tag).toBe('info')
    expect(deployTemplateInUseApps({ apps: ['a', 'b'] })).toEqual(['a', 'b'])
    expect(deployTemplateInUseApps(null)).toEqual([])
    expect(deployTaskIdOf({ taskId: 12 })).toBe(12)
    expect(deployTaskIdOf({})).toBeNull()
    expect(deployAppLocked(appFixture())).toBe(false)
    expect(deployAppLocked(appFixture({ runningTaskId: 7 }))).toBe(true)
    expect(deployTaskActionItem('upgrade').label).toBe('升级')
    expect(deployTaskActionItem('backup').label).toBe('备份')
    expect(deployTaskStatusItem('running').tag).toBe('info')
    expect(deployTaskStatusItem('succeeded').tag).toBe('success')
    expect(deployTaskStatusItem('failed').tag).toBe('error')
    expect(deployTaskReasonText({ reason: 'pull_failed', errorCode: 'QD_019' })).toBe('镜像拉取失败')
    expect(deployTaskReasonText({ reason: 'rebuild_failed', errorCode: 'QD_019' })).toBe('容器重建失败')
    expect(deployTaskReasonText({ reason: 'port_conflict', errorCode: 'QD_019' })).toBe('端口冲突')
    expect(deployTaskReasonText({ reason: 'dump_failed', errorCode: 'QD_020' })).toBe('数据库转储失败')
    expect(deployTaskReasonText({ reason: 'write_failed', errorCode: 'QD_020' })).toBe('磁盘写入失败')
    expect(deployTaskReasonText({ reason: 'timeout', errorCode: 'QD_020' })).toBe('超时')
    expect(deployTaskReasonText({ reason: '面板重启中断', errorCode: 'QD_019' })).toBe('面板重启中断')
    expect(deployTaskReasonText({ reason: null, errorCode: 'QD_019' })).toBe('QD_019')
    const qd16 = deployWriteError(new ApiError('QD_016', 'busy', { taskId: 5 }))
    expect(qd16).toEqual({ text: '该应用已有任务进行中', taskId: 5 })
    expect(deployBackupSizeText(0)).toBe('0.0 B')
    expect(deployBackupSizeText(1536)).toBe('1.5 KiB')
    expect(deployBackupSizeText(null)).toBe('—')
  })
})

describe('④ 页面结构（/deploy v1.6）', () => {
  const indexTemplate = templateOf(indexSource)

  it('应用目录：分类筛选 + 新建自定义模板（仅 admin）+ 来源 Tag + 自定义模板编辑/删除 + 部署', () => {
    expect(indexTemplate).toContain('categoryOptions')
    expect(indexTemplate).toContain('onCategoryChange')
    expect(indexSource).toContain("deployTemplateList(categoryFilter.value === '' ? undefined : categoryFilter.value)")
    const createIdx = indexTemplate.indexOf('openTemplateCreate')
    expect(createIdx).toBeGreaterThan(-1)
    expect(indexTemplate.slice(createIdx - 160, createIdx)).toContain('v-if="auth.isAdmin"')
    expect(indexTemplate).toContain('deploySourceItem(tpl.source).tag')
    expect(indexTemplate).toContain('deploySourceItem(tpl.source).label')
    const editIdx = indexTemplate.indexOf('openTemplateEdit(tpl)')
    expect(editIdx).toBeGreaterThan(-1)
    expect(indexTemplate.slice(0, editIdx)).toContain('v-if="tpl.source === \'custom\'"')
    expect(indexTemplate).toContain('openTemplateDelete(tpl)')
    expect(indexTemplate).toContain('t(\'新建自定义模板\')')
  })

  it('已部署应用列：镜像 + 有新版本 Tag；在途锁定分支显示「任务进行中」+「查看任务」', () => {
    expect(indexSource).toContain("title: t('镜像')")
    expect(indexSource).toContain('row.upgradeAvailable')
    expect(indexSource).toContain("t('有新版本')")
    expect(indexSource).toContain('upgradeAvailable')
    expect(indexSource).toContain('templateImage')
    const fn = fnBody(indexSource, 'function renderActions')
    expect(fn).toContain('deployAppLocked(row)')
    expect(fn).toContain("t('任务进行中')")
    expect(fn).toContain("t('查看任务')")
    expect(fn).toContain("key: 'view-task'")
    expect(fn).toContain('openTasks(row.project, row.runningTaskId)')
    for (const key of ['start', 'stop', 'restart', 'config', 'upgrade', 'backup', 'logs', 'backups', 'tasks', 'remove']) {
      expect(fn, key).toContain(`key: '${key}'`)
    }
    expect(fn).toContain("key: 'config'")
    expect(fn).toContain('openConfig(row)')
    expect(fn).toContain('openUpgrade(row)')
    expect(fn).toContain('openBackup(row)')
    expect(fn).toContain('openBackups(row.project)')
    expect(fn).toContain('openTasks(row.project)')
  })

  it('写弹窗 / 模板管理仅 admin 挂载；备份记录与任务记录抽屉两角色共用；页头入口两角色可见', () => {
    for (const tag of [
      '<deploy-template-modal',
      '<deploy-template-delete-modal',
      '<deploy-config-modal',
      '<deploy-upgrade-modal',
      '<deploy-backup-modal'
    ]) {
      const idx = indexTemplate.indexOf(tag)
      expect(idx, tag).toBeGreaterThan(-1)
      expect(indexTemplate.slice(idx, idx + 120), tag).toContain('v-if="auth.isAdmin"')
    }
    for (const tag of ['<deploy-backups-drawer', '<deploy-tasks-drawer']) {
      const idx = indexTemplate.indexOf(tag)
      expect(idx, tag).toBeGreaterThan(-1)
      expect(indexTemplate.slice(idx, idx + 140), tag).not.toContain('auth.isAdmin')
    }
    expect(indexTemplate).toContain("t('备份记录')")
    expect(indexTemplate).toContain("t('任务记录')")
    expect(indexTemplate).toContain('@app-changed="loadApps"')
  })

  it('写入口执行函数有 admin + 在途双重守卫', () => {
    expect(fnBody(indexSource, 'function openConfig')).toContain('if (!auth.isAdmin || deployAppLocked(row)) return')
    expect(fnBody(indexSource, 'function openUpgrade')).toContain('if (!auth.isAdmin || deployAppLocked(row)) return')
    expect(fnBody(indexSource, 'function openBackup')).toContain('if (!auth.isAdmin || deployAppLocked(row)) return')
    expect(fnBody(indexSource, 'async function operate')).toContain('if (deployAppLocked(row)) return')
  })
})

describe('⑤ 新增弹窗 / 抽屉源码断言', () => {
  const tplModal = templateOf(templateModalSource)
  const tplDelete = templateOf(templateDeleteSource)
  const configModal = templateOf(configModalSource)
  const upgradeModal = templateOf(upgradeModalSource)
  const backupModal = templateOf(backupModalSource)
  const backupsDrawer = templateOf(backupsDrawerSource)
  const tasksDrawer = templateOf(tasksDrawerSource)

  it('自定义模板表单：mask-closable=false；三组字段；compose 字节计数与 9 占位符；slug 编辑只读', () => {
    expect(tplModal).toContain(':mask-closable="false"')
    expect(tplModal).toContain("t('基本信息')")
    expect(tplModal).toContain("t('部署参数')")
    expect(tplModal).toContain("t('compose 文本')")
    expect(tplModal).toContain(':disabled="isEdit || submitting"')
    expect(tplModal).toContain('composeBytes')
    expect(tplModal).toContain('COMPOSE_CONTENT_MAX_BYTES')
    expect(tplModal).toContain('COMPOSE_PLACEHOLDERS.join')
    expect(tplModal).toContain('contentAlert')
    expect(tplModal).toContain('fieldError(\'slug\')')
    expect(templateModalSource).toContain('deployTemplateCreate(payload)')
    expect(templateModalSource).toContain('deployTemplateUpdate(payload)')
    expect(templateModalSource).toContain("e.is('QD_014')")
    expect(templateModalSource).toContain("e.is('QD_013')")
    expect(templateModalSource).toContain('deployTemplateErrorView(e.data)')
    expect(templateModalSource).toContain("t('该模板标识已被占用，请换一个')")
  })

  it('删除模板强确认：写明 slug/名称；QD_015 列出引用项目且不关闭；调用 deployTemplateDelete', () => {
    expect(tplDelete).toContain('template.id')
    expect(tplDelete).toContain('template.name')
    expect(templateDeleteSource).toContain('deployTemplateInUseApps(e.data)')
    expect(tplDelete).toContain("t('以下应用正在使用该模板，请先移除后再删除模板')")
    expect(tplDelete).toContain('inUseApps')
    expect(templateDeleteSource).toContain('deployTemplateDelete(tpl.id)')
    expect(tplDelete).toContain(':mask-closable="false"')
    expect(tplDelete).toContain("t('确认删除')")
  })

  it('修改配置弹窗：不可改项说明 / 重建警告 / 保存并重建容器 / QD_018 内联 / QD_010 刷新', () => {
    expect(configModal).toContain("t('模板、数据库凭据、安装目录不可改——改动这些等于重新部署')")
    expect(configModal).toContain("t('重建会短暂中断应用访问；数据与数据库不受影响。')")
    expect(configModal).toContain("t('保存并重建容器')")
    expect(configModalSource).toContain('deployAppUpdate(')
    expect(configModalSource).toContain("e.is('QD_018')")
    expect(configModalSource).toContain("t('容器重建失败（配置已写入，可重试）')")
    expect(configModalSource).toContain("e.is('QD_010')")
    expect(configModalSource).toContain("t('站点同步失败，请到网站管理处理')")
    expect(configModalSource).toContain("emit('saved', null)")
    expect(configModalSource).toContain('deployWarningText(w)')
    expect(configModal).toContain(':mask-closable="false"')
  })

  it('升级强确认：文案含 templateImage/不会自动备份；「先去备份」只 emit backup；确认才调 deployAppUpgrade', () => {
    expect(upgradeModal).toContain('将拉取 {templateImage} 并重建容器；数据与数据库不受影响；会有短暂中断；不会自动备份。')
    expect(upgradeModal).toContain("t('先去备份')")
    expect(upgradeModal).toContain("t('确认升级')")
    expect(upgradeModal).toContain('@click="goBackup"')
    expect(upgradeModal).toContain('@click="confirmUpgrade"')
    expect(upgradeModalSource).toContain("emit('backup')")
    expect(upgradeModalSource).toContain('deployAppUpgrade(target.project)')
    expect(upgradeModalSource).toContain("emit('upgraded', data.taskId)")
    expect(fnBody(upgradeModalSource, 'function goBackup')).not.toContain('deployAppUpgrade')
  })

  it('备份弹窗：包含数据目录默认不勾；hint；开始备份才调用；QD_020 备份目录不可写原因', () => {
    expect(backupModal).toContain('includeData')
    expect(backupModal).toContain("t('包含数据目录')")
    expect(backupModal).toContain("t('不勾选只备份编排文件与数据库转储（如有）')")
    expect(backupModal).toContain("t('开始备份')")
    expect(backupModalSource).toContain('const includeData = ref(false)')
    expect(backupModalSource).toContain('deployAppBackup(target.project, includeData.value)')
    expect(backupModalSource).toContain("e.is('QD_020')")
    expect(backupModalSource).toContain("t('备份目录不可写，请检查面板数据目录权限后重试')")
    expect(backupModalSource).toContain("emit('backed'")
  })

  it('备份记录抽屉：宽 880；5s 轮询终态即停；admin 才渲染下载/删除；QD_017 刷新；无还原入口', () => {
    expect(backupsDrawer).toContain(':width="880"')
    expect(backupsDrawerSource).toContain('deployAppBackups(props.project !== \'\' ? props.project : undefined)')
    expect(backupsDrawerSource).toContain('5000')
    expect(backupsDrawerSource).toContain('stopPoll()')
    expect(backupsDrawerSource).toContain('onUnmounted')
    expect(backupsDrawerSource).toContain("if (auth.isAdmin) {")
    expect(backupsDrawerSource).toContain('deployAppBackupDownload(row.id)')
    expect(backupsDrawerSource).toContain('deployAppBackupDelete(row.id)')
    expect(backupsDrawerSource).toContain("e.is('QD_017')")
    expect(backupsDrawerSource).toContain("t('备份文件已不存在，请刷新列表')")
    expect(backupsDrawer).not.toContain('还原')
    expect(backupsDrawerSource).not.toContain('restoreBackup')
    expect(backupsDrawer).toContain("t('还没有备份')")
    expect(backupsDrawerSource).not.toContain('localStorage')
  })

  it('任务记录抽屉：来源/筛选/分页/详情/失败原因文案/关联备份/5s 轮询终态即停/无取消', () => {
    expect(tasksDrawer).toContain(':width="880"')
    expect(tasksDrawerSource).toContain("deployAppTaskList({")
    expect(tasksDrawerSource).toContain('deployAppTaskDetail(taskId)')
    expect(tasksDrawerSource).toContain('PAGE_SIZE = 20')
    expect(tasksDrawerSource).toContain('n-pagination')
    expect(tasksDrawerSource).toContain("deployTaskReasonText(detail.value)")
    expect(tasksDrawerSource).toContain("emit('app-changed')")
    expect(tasksDrawerSource).toContain("emit('open-backups'")
    expect(tasksDrawerSource).toContain('5000')
    expect(tasksDrawerSource).toContain('stopPoll()')
    expect(tasksDrawer).toContain("t('暂无任务')")
    expect(tasksDrawerSource).not.toContain('取消任务')
    for (const title of ['应用', '动作', '状态', '发起人', '发起时间', '耗时']) {
      expect(tasksDrawerSource).toContain(`title: t('${title}')`)
    }
  })
})

describe('⑥ 文案 / 样式 / 卫生', () => {
  it('新增源所有 t() 字面量键都在 EN_US_DICT 且英文不含中文', () => {
    const keys = new Set<string>()
    for (const src of ALL_SOURCES) {
      for (const m of src.matchAll(/\bt\(\s*'([^']*)'/g)) keys.add(m[1])
    }
    expect(keys.size).toBeGreaterThan(80)
    for (const key of keys) {
      expect(EN_US_DICT[key], `缺少英文词条：${key}`).toBeDefined()
      expect(EN_US_DICT[key]).not.toMatch(/[\u4e00-\u9fff]/)
    }
  })

  it('样式仅使用 var(--dg-*) / Naive 变量；无写死 hex/rgba；无 fetch / storage / 裸 any', () => {
    for (const src of VUE_SOURCES) {
      const style = styleOf(src)
      expect(style, 'missing style block').toContain('<style scoped>')
      expect(style).not.toMatch(/#[0-9a-fA-F]{3,8}\b/)
      expect(style).not.toMatch(/rgba?\(/)
      expect(style).toContain('var(--dg-')
    }
    for (const src of ALL_SOURCES) {
      expect(src).not.toMatch(/\bfetch\s*\(/)
      expect(src).not.toMatch(/localStorage|sessionStorage|indexedDB/)
      expect(src).not.toMatch(/(?::\s*any\b|as\s+any\b|<any>)/)
    }
  })
})
