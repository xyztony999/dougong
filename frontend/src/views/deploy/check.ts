/**
 * 一键部署页（/deploy）的纯函数与常量 —— 模板顺序、状态/分类映射、访问入口、
 * 前端预校验（api-app-mgmt.md v1.7 增量 v1.7 §B；服务端权威校验不信任前端）。
 * 纯函数无 DOM 依赖，vitest 行为级覆盖；文案统一经 t() 取值（响应式切换语言）。
 */
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { DB_ENGINE, DEPLOY_APP_STATUS, dictItem } from '@/types/enums'
import type { DictItem, TagType } from '@/types/enums'
import type { DbInstanceItem } from '@/types/database'
import type {
  DeployTemplateCategory,
  DeployTemplateItem,
  DeployedAppItem,
  DeployWarning
} from '@/types/deploy'

export type * from '@/types/deploy'

/** 内置模板固定顺序（api v1.7 §B：8 个模板按此顺序返回；前端按此顺序渲染兜底） */
export const DEPLOY_TEMPLATE_ORDER: readonly string[] = [
  'wordpress',
  'cloudreve',
  'halo',
  'typecho',
  'alist',
  'gitea',
  'wikijs',
  'nextcloud'
]

/** 按内置固定顺序排列模板（未知 id 排在末尾，保持后端相对顺序） */
export function sortDeployTemplates(items: DeployTemplateItem[]): DeployTemplateItem[] {
  const rank = (id: string): number => {
    const idx = DEPLOY_TEMPLATE_ORDER.indexOf(id)
    return idx === -1 ? DEPLOY_TEMPLATE_ORDER.length : idx
  }
  return [...items].sort((a, b) => rank(a.id) - rank(b.id))
}

/** 模板分类 → Tag 文案与配色（Category ∈ blog/cloud/code/knowledge；英文经 t 字典） */
const DEPLOY_CATEGORY_META: Record<DeployTemplateCategory, { label: string; tag: TagType }> = {
  blog: { label: '博客', tag: 'info' },
  cloud: { label: '网盘', tag: 'success' },
  code: { label: '代码托管', tag: 'default' },
  knowledge: { label: '知识库', tag: 'warning' }
}

/** 分类 Tag（未知分类原样展示、default 色） */
export function deployCategoryItem(category: string): DictItem {
  const meta = DEPLOY_CATEGORY_META[category as DeployTemplateCategory]
  if (meta === undefined) return { label: category, tag: 'default' }
  return { label: t(meta.label), tag: meta.tag }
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
