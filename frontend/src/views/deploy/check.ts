/**
 * 一键部署页（/deploy）的纯函数与常量 —— 模板顺序、状态/分类映射、访问入口、
 * 前端预校验（api-app-mgmt.md v1.8 增量 v1.7 + v1.8；服务端权威校验不信任前端）。
 * v1.8（v0.8.1 B2 一键部署增强）：16 内置模板顺序、六分类、模板来源、自定义模板表单
 * 预校验与 QD_013/015 错误定位、已部署应用在途锁定 / 任务原因文案 / 备份状态映射。
 * 纯函数无 DOM 依赖，vitest 行为级覆盖；文案统一经 t() 取值（响应式切换语言）。
 */
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import {
  APP_TASK_STATUS,
  DB_ENGINE,
  DEPLOY_APP_STATUS,
  DEPLOY_APP_TASK_ACTION,
  DEPLOY_TEMPLATE_SOURCE,
  dictItem
} from '@/types/enums'
import type { DictItem, TagType } from '@/types/enums'
import type { DbInstanceItem } from '@/types/database'
import type {
  DeployAppTaskAction,
  DeployAppTaskItem,
  DeployTemplateCategory,
  DeployTemplateContentErrorData,
  DeployTemplateItem,
  DeployedAppItem,
  DeployWarning
} from '@/types/deploy'

export type * from '@/types/deploy'

/** 内置模板固定顺序（api v1.8 §B：16 个内置模板按此顺序返回；前端按此顺序渲染兜底） */
export const DEPLOY_TEMPLATE_ORDER: readonly string[] = [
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
]

/** 按内置固定顺序排列模板（未知 id 排在末尾，保持后端相对顺序） */
export function sortDeployTemplates(items: DeployTemplateItem[]): DeployTemplateItem[] {
  const rank = (id: string): number => {
    const idx = DEPLOY_TEMPLATE_ORDER.indexOf(id)
    return idx === -1 ? DEPLOY_TEMPLATE_ORDER.length : idx
  }
  return [...items].sort((a, b) => rank(a.id) - rank(b.id))
}

/** 模板分类 → Tag 文案与配色（Category ∈ blog/cloud/code/knowledge/tools/custom；英文经 t 字典） */
const DEPLOY_CATEGORY_META: Record<DeployTemplateCategory, { label: string; tag: TagType }> = {
  blog: { label: '博客', tag: 'info' },
  cloud: { label: '云存储', tag: 'success' },
  code: { label: '代码托管', tag: 'default' },
  knowledge: { label: '知识库', tag: 'warning' },
  tools: { label: '工具', tag: 'info' },
  custom: { label: '自定义', tag: 'default' }
}

/** 分类 Tag（未知分类原样展示、default 色） */
export function deployCategoryItem(category: string): DictItem {
  const meta = DEPLOY_CATEGORY_META[category as DeployTemplateCategory]
  if (meta === undefined) return { label: category, tag: 'default' }
  return { label: t(meta.label), tag: meta.tag }
}

/** 模板分类筛选选项（全部 + 六分类；显示名：博客 / 云存储 / 代码托管 / 知识库 / 工具 / 自定义） */
export const DEPLOY_CATEGORY_VALUES: readonly DeployTemplateCategory[] = [
  'blog',
  'cloud',
  'code',
  'knowledge',
  'tools',
  'custom'
]
export function deployCategoryOptions(): Array<{ label: string; value: string }> {
  return [
    { label: t('全部'), value: '' },
    ...DEPLOY_CATEGORY_VALUES.map((c) => ({ label: deployCategoryItem(c).label, value: c }))
  ]
}

/** 模板来源 Tag（deploy_template_source：内置 green / 自定义 blue） */
export function deploySourceItem(source: string): DictItem {
  return dictItem(DEPLOY_TEMPLATE_SOURCE, source)
}

/** 已部署应用状态 → 中文文案与 NTag 配色（deploy_app_status 字典，api v1.7 §E） */
export function deployStatusItem(status: string): DictItem {
  return dictItem(DEPLOY_APP_STATUS, status)
}

/** 启动按钮可用状态：仅 stopped / missing（api 交互规范：missing 也允许尝试拉起） */
export function deployCanStart(status: string): boolean {
  return status === 'stopped' || status === 'missing'
}

/** 停止 / 重启按钮可用状态：仅 running / partial */
export function deployCanStopOrRestart(status: string): boolean {
  return status === 'running' || status === 'partial'
}

/** 访问入口形态（域名非空为链接；空为 http://<当前主机>:<端口> 文本） */
export function deployAccessIsLink(app: Pick<DeployedAppItem, 'domain'>): boolean {
  return app.domain.trim() !== ''
}

/**
 * 访问入口 URL：domain 非空 → 后端 accessUrl（http(s)://domain），缺失时按 https 布尔兜底；
 * domain 为空 → `http://<当前 window.location.hostname>:<hostPort>`。
 */
export function deployAccessUrl(
  app: Pick<DeployedAppItem, 'domain' | 'https' | 'hostPort' | 'accessUrl'>,
  hostname: string
): string {
  const domain = app.domain.trim()
  if (domain !== '') {
    if (app.accessUrl !== '') return app.accessUrl
    return `${app.https ? 'https' : 'http'}://${domain}`
  }
  return `http://${hostname}:${app.hostPort}`
}

/** 创建结果 warnings[].kind：已知两类用中文文案；未知 kind 显示后端 message 原文 */
export function deployWarningText(warning: Pick<DeployWarning, 'kind' | 'message'>): string {
  if (warning.kind === 'https_no_certificate') {
    return t('没有找到可用的有效证书，已保持 HTTP；可到 SSL 证书页申请或部署证书')
  }
  if (warning.kind === 'https_attach_failed') {
    return t('自动开启 HTTPS 失败，已保持 HTTP；请到 SSL 证书页处理')
  }
  return warning.message
}

/** 日志抽屉 tail 档位（api：tail 1~2000、缺省 500；UI 档位 200/500/1000） */
export const DEPLOY_LOG_TAIL_OPTIONS = [200, 500, 1000] as const
export const DEPLOY_LOG_TAIL_DEFAULT = 500

/** 安装目录缺省前缀：/opt/dougong-apps/<模板id> */
export const DEPLOY_DEFAULT_DIR_PREFIX = '/opt/dougong-apps'

/** 资源上限取值域（api v1.7 §B：memoryLimitMb 64~1048576；cpuLimit 0.1~64） */
export const DEPLOY_MEMORY_MIN = 64
export const DEPLOY_MEMORY_MAX = 1048576
export const DEPLOY_CPU_MIN = 0.1
export const DEPLOY_CPU_MAX = 64

/** 目录基名 = compose 项目名（api QD_004：^[a-z0-9][a-z0-9-]{0,63}$） */
const DEPLOY_DIR_BASENAME = /^[a-z0-9][a-z0-9-]{0,63}$/

/** 安装目录预校验：非空、绝对路径（以 / 开头）、目录名合法；返回错误文案，null=通过 */
export function validateDeployDirectory(raw: string): string | null {
  const dir = raw.trim()
  if (dir === '') return t('请填写安装目录')
  if (!dir.startsWith('/')) return t('安装目录须为绝对路径')
  const base = dir.replace(/\/+$/, '').split('/').pop() ?? ''
  if (!DEPLOY_DIR_BASENAME.test(base)) {
    return t('目录名只能包含小写字母、数字和连字符，且以字母或数字开头')
  }
  return null
}

/** 访问端口预校验：1~65535 的整数；返回错误文案，null=通过 */
export function validateDeployPort(port: number | null): string | null {
  if (port === null || !Number.isInteger(port) || port < 1 || port > 65535) {
    return t('访问端口须为 1~65535 的整数')
  }
  return null
}

export interface DeployFormValues {
  requiresDatabase: boolean
  directory: string
  hostPort: number | null
  domain: string
  https: boolean
  dbInstanceId: number | null
}

export interface DeployFormErrors {
  directory: string | null
  hostPort: string | null
  https: string | null
  dbInstanceId: string | null
}

/**
 * 部署表单前端预校验（PageSpec v1.5）：A 目录（非空/绝对路径/基名正则）；
 * B 端口（1~65535 整数）；C https 需 domain；D requiresDatabase 需 dbInstanceId。
 */
export function validateDeployForm(values: DeployFormValues): DeployFormErrors {
  const domain = values.domain.trim()
  return {
    directory: validateDeployDirectory(values.directory),
    hostPort: validateDeployPort(values.hostPort),
    https: values.https && domain === '' ? t('填写域名后才能开启 HTTPS') : null,
    dbInstanceId:
      values.requiresDatabase && values.dbInstanceId === null
        ? t('请选择数据库实例')
        : null
  }
}

export function hasDeployFormErrors(errors: DeployFormErrors): boolean {
  return (
    errors.directory !== null ||
    errors.hostPort !== null ||
    errors.https !== null ||
    errors.dbInstanceId !== null
  )
}

/** 表单可用的数据库引擎（仅复用已装 MySQL/MariaDB；PostgreSQL 等不自动建库） */
export function isDeployableDbEngine(engine: string): boolean {
  return engine === 'mysql' || engine === 'mariadb'
}

/** 数据库实例下拉文案：引擎名 + host:port（socket 实例显示 socketPath） */
export function dbInstanceOptionLabel(
  item: Pick<DbInstanceItem, 'engine' | 'host' | 'port' | 'socketPath'>
): string {
  const engine = dictItem(DB_ENGINE, item.engine).label
  let address = ''
  if (item.host !== undefined && item.host !== '') {
    address = item.port !== undefined ? `${item.host}:${item.port}` : item.host
  } else if (item.socketPath !== undefined && item.socketPath !== '') {
    address = item.socketPath
  }
  return address === '' ? engine : `${engine} · ${address}`
}

/** 写操作失败文案：ApiError 的 message 拼接 data.reason；无原因用 message；非 ApiError → 「操作失败」 */
export function deployErrorText(e: unknown): string {
  if (!(e instanceof ApiError)) return t('操作失败')
  let reason: string | null = null
  if (typeof e.data === 'object' && e.data !== null && 'reason' in e.data) {
    const value = (e.data as { reason?: unknown }).reason
    if (typeof value === 'string' && value !== '') reason = value
  }
  if (reason !== null) return t('{message}：{reason}', { message: e.message, reason })
  return e.message !== '' ? e.message : t('操作失败')
}

/** ---- v1.8 一键部署增强（D-23/D-25~D-28） ---- */

/** 自定义模板标识白名单（D-23：^[a-z0-9][a-z0-9-]{0,31}$） */
export const DEPLOY_TEMPLATE_SLUG_RE = /^[a-z0-9][a-z0-9-]{0,31}$/
/** 自定义模板 compose 文本上限（64 KiB；api COMPOSE_CONTENT_MAX_BYTES） */
export const COMPOSE_CONTENT_MAX_BYTES = 65536
/** 模板白名单占位符（9 个；D-23 保存校验链） */
export const COMPOSE_PLACEHOLDERS: readonly string[] = [
  '{{PROJECT_NAME}}',
  '{{HOST_PORT}}',
  '{{INSTALL_DIR}}',
  '{{DB_HOST}}',
  '{{DB_PORT}}',
  '{{DB_NAME}}',
  '{{DB_USER}}',
  '{{DB_PASSWORD}}',
  '{{ADMIN_PASSWORD}}'
]
/** 模板默认保存分类（新建自定义模板缺省） */
export const DEPLOY_TEMPLATE_DEFAULT_CATEGORY: DeployTemplateCategory = 'custom'

/** 文本 UTF-8 字节数（compose 大小实时计数与上限预校验） */
export function composeByteLength(text: string): number {
  return new TextEncoder().encode(text).length
}

/** 自定义模板标识预校验：返回错误文案，null=通过 */
export function validateTemplateSlug(raw: string): string | null {
  const slug = raw.trim()
  if (slug === '') return t('请填写模板标识')
  if (!DEPLOY_TEMPLATE_SLUG_RE.test(slug)) {
    return t('标识须为小写字母、数字和连字符，以字母或数字开头，最长 32 个字符')
  }
  return null
}

export interface DeployTemplateFormValues {
  slug: string
  name: string
  containerPort: number | null
  defaultHostPort: number | null
  composeContent: string
}

export interface DeployTemplateFormErrors {
  slug: string | null
  name: string | null
  containerPort: string | null
  defaultHostPort: string | null
  composeContent: string | null
}

/** 自定义模板表单前端预校验（形态与上限；校验链由服务端权威执行） */
export function validateDeployTemplateForm(values: DeployTemplateFormValues): DeployTemplateFormErrors {
  const name = values.name.trim()
  let nameError: string | null = null
  if (name === '') nameError = t('请填写模板名称')
  else if (name.length > 64) nameError = t('模板名称不能超过 64 个字符')
  const portError = (port: number | null): string | null =>
    port === null || !Number.isInteger(port) || port < 1 || port > 65535
      ? t('端口须为 1~65535 的整数')
      : null
  let composeError: string | null = null
  if (values.composeContent.trim() === '') composeError = t('请填写 compose 内容')
  else if (composeByteLength(values.composeContent) > COMPOSE_CONTENT_MAX_BYTES) {
    composeError = t('compose 内容不能超过 64 KiB')
  }
  return {
    slug: validateTemplateSlug(values.slug),
    name: nameError,
    containerPort: portError(values.containerPort),
    defaultHostPort: portError(values.defaultHostPort),
    composeContent: composeError
  }
}

export function hasDeployTemplateFormErrors(errors: DeployTemplateFormErrors): boolean {
  return (
    errors.slug !== null ||
    errors.name !== null ||
    errors.containerPort !== null ||
    errors.defaultHostPort !== null ||
    errors.composeContent !== null
  )
}

/** QD_013 data 收窄（reason / detail / hits） */
export function deployTemplateContentErrorData(data: unknown): DeployTemplateContentErrorData {
  if (typeof data !== 'object' || data === null) return { reason: '' }
  const o = data as Record<string, unknown>
  const out: DeployTemplateContentErrorData = {
    reason: typeof o.reason === 'string' ? o.reason : ''
  }
  if (typeof o.detail === 'string') out.detail = o.detail
  if (Array.isArray(o.hits)) {
    out.hits = o.hits.filter(
      (h): h is string | { rule?: string; line?: number } =>
        typeof h === 'string' || (typeof h === 'object' && h !== null)
    ) as Array<string | { rule?: string; line?: number }>
  }
  return out
}

/** QD_013 hits[] 呈现文案（字符串原样；{rule, line} 拼为「规则（第 N 行）」） */
export function deployTemplateHitsText(hits: DeployTemplateContentErrorData['hits']): string {
  if (!Array.isArray(hits)) return ''
  return hits
    .map((h) => {
      if (typeof h === 'string') return h
      const rule = typeof h.rule === 'string' ? h.rule : ''
      const line = typeof h.line === 'number' ? h.line : null
      if (rule !== '' && line !== null) return t('{rule}（第 {line} 行）', { rule, line })
      if (rule !== '') return rule
      return line !== null ? t('第 {line} 行', { line }) : ''
    })
    .filter((x) => x !== '')
    .join('、')
}

export interface DeployTemplateErrorView {
  title: string
  detail: string
  hits: string
}

/**
 * QD_013 三步定位呈现（PageSpec 4.6）：syntax → 语法校验未通过 + detail；
 * docker_unavailable → 本机不能执行 docker compose；placeholder → 白名单占位符 + hits；
 * guard → 高危配置 + hits；builtin → 内置模板不可改。
 */
export function deployTemplateErrorView(data: unknown): DeployTemplateErrorView {
  const parsed = deployTemplateContentErrorData(data)
  const hits = deployTemplateHitsText(parsed.hits)
  if (parsed.reason === 'syntax') {
    return { title: t('compose 语法校验未通过'), detail: parsed.detail ?? '', hits }
  }
  if (parsed.reason === 'docker_unavailable') {
    return { title: t('本机不能执行 docker compose，无法校验模板语法'), detail: '', hits }
  }
  if (parsed.reason === 'placeholder') {
    return {
      title: t('只允许以下占位符：{list}', { list: COMPOSE_PLACEHOLDERS.join('、') }),
      detail: '',
      hits
    }
  }
  if (parsed.reason === 'guard') {
    return { title: t('模板包含面板不允许的高危配置'), detail: '', hits }
  }
  if (parsed.reason === 'builtin') {
    return { title: t('内置模板不能编辑或删除'), detail: '', hits }
  }
  return { title: t('模板内容未通过校验'), detail: parsed.detail ?? '', hits }
}

/** QD_015 data.apps[] 提取（被引用项目名清单） */
export function deployTemplateInUseApps(data: unknown): string[] {
  if (typeof data !== 'object' || data === null) return []
  const apps = (data as Record<string, unknown>).apps
  if (!Array.isArray(apps)) return []
  return apps.filter((a): a is string => typeof a === 'string')
}

/** QD_016 等在途互斥 data.taskId 提取 */
export function deployTaskIdOf(data: unknown): number | null {
  if (typeof data !== 'object' || data === null) return null
  const id = (data as Record<string, unknown>).taskId
  return typeof id === 'number' ? id : null
}

/** 已部署应用在途锁定：runningTaskId 非空 → 写入口全部禁用（QD_016 兜底） */
export function deployAppLocked(app: Pick<DeployedAppItem, 'runningTaskId'>): boolean {
  return app.runningTaskId !== null
}

/** 任务动作文案（deploy_app_task_action：升级 / 备份） */
export function deployTaskActionItem(action: DeployAppTaskAction | string): DictItem {
  return dictItem(DEPLOY_APP_TASK_ACTION, action)
}

/** 任务 / 备份状态 Tag（复用 app_task_status 取值域；备份三态 running/succeeded/failed） */
export function deployTaskStatusItem(status: string): DictItem {
  return dictItem(APP_TASK_STATUS, status)
}

/**
 * 任务失败原因文案（PageSpec 4.9）：按 reason 分类码映射；无法识别时原样呈现服务端
 * 文案（如「面板重启中断」）；空串返回 ''。
 */
export function deployTaskReasonText(
  task: Pick<DeployAppTaskItem, 'reason' | 'errorCode'>
): string {
  const reason = task.reason?.trim() ?? ''
  const map: Record<string, string> = {
    pull_failed: t('镜像拉取失败'),
    rebuild_failed: t('容器重建失败'),
    port_conflict: t('端口冲突'),
    dump_failed: t('数据库转储失败'),
    write_failed: t('磁盘写入失败'),
    archive_failed: t('磁盘写入失败'),
    timeout: t('超时'),
    compose_unavailable: t('本机不能执行 docker compose'),
    compose_marker_missing: t('编排文件缺少面板标记，无法改写')
  }
  if (reason in map) return map[reason]
  if (reason !== '') return reason
  if (task.errorCode !== null && task.errorCode !== '') return task.errorCode
  return ''
}

/**
 * 已部署应用写接口错误提示（v1.8）：QD_016 → 带 taskId；其余走 deployErrorText。
 * 返回 { text, taskId }——调用方据 taskId 引导打开任务记录抽屉。
 */
export function deployWriteError(e: unknown): { text: string; taskId: number | null } {
  if (e instanceof ApiError && e.is('QD_016')) {
    return { text: t('该应用已有任务进行中'), taskId: deployTaskIdOf(e.data) }
  }
  return { text: deployErrorText(e), taskId: null }
}

/** 备份归档大小展示（formatBytes 1 位小数；0 显示 0.0 B） */
export function deployBackupSizeText(bytes: number | null | undefined): string {
  if (bytes === null || bytes === undefined || !Number.isFinite(bytes)) return '—'
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB']
  let v = Math.max(0, bytes)
  let i = 0
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i += 1
  }
  return `${v.toFixed(1)} ${units[i]}`
}
