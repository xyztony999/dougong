/**
 * panel-core 业务类型 —— 与 api-panel-core.md v3.3 请求/响应字段逐字对齐（F02）。
 * detail 九分组结构 = api 4.1.4 GET /panel/config/detail data（v2.0 +bindDomain 组，
 * v3.0 session 组扩为可编辑 + 新增 rateLimit 组——D-P23/D-P24/D-P25）；
 * update 为部分字段集语义（api 4.1.4：仅提交本 Card 字段；session 字段经独立接口 update-session）。
 */
import type {
  ConfigEffectMode,
  HttpsMode,
  ListenScope,
  PanelCertSource,
  PanelCertStatus
} from './enums'

/** 错误码标识（api 3.4；PANEL_001~PANEL_014，AUTH_* 复用 account-auth 码族；v2.0 +PANEL_007~011、v3.0 +PANEL_013/014） */
export type PanelErrorCode =
  | 'PANEL_001'
  | 'PANEL_002'
  | 'PANEL_003'
  | 'PANEL_004'
  | 'PANEL_005'
  | 'PANEL_006'
  | 'PANEL_007'
  | 'PANEL_008'
  | 'PANEL_009'
  | 'PANEL_010'
  | 'PANEL_011'
  | 'PANEL_013'
  | 'PANEL_014'

/**
 * 拦截器统一提示文案（PageSpec 第 1 节错误处理行文案逐字）。
 * PANEL_009/010/011 不在此列——需 data.reason/notAfter/currentStatus 联动文案，
 * 由面板证书 Card 页面级处理（PageSpec 5.1 Card 5），避免拦截器无数据双提示。
 */
export const PANEL_ERROR_TEXT: Readonly<Record<string, string>> = {
  PANEL_001: '监听范围为自定义时必须填写合法的监听地址',
  PANEL_002: '证书解析失败或与私钥不配对，请检查 PEM 内容',
  PANEL_003: '请先导入证书与私钥',
  PANEL_004: '更新检查未开启',
  PANEL_005: '版本源不可达，可稍后手动重试',
  PANEL_006: '所选语言暂不支持',
  PANEL_007: '请先绑定域名再申请证书',
  PANEL_008: 'nginx 不可用或 80 端口未监听（无法完成 HTTP-01 验证）'
}

/** ---- GET /panel/config/detail（api 4.1.4） ---- */

/** 证书摘要（I-P06：仅摘要，key_pem 永不下发） */
export interface PanelCertSummary {
  source: PanelCertSource
  issuer: string | null
  notBefore: string | null
  notAfter: string | null
}

/** 颁发者展示：空串/空白按未填写处理（导入证书 CN 为空时后端可能回空串） */
export function certIssuerText(issuer: string | null | undefined): string {
  const t = (issuer ?? '').trim()
  return t !== '' ? t : '—'
}

export interface PanelListenConfig {
  scope: ListenScope
  address: string | null
  port: number
  effectMode: ConfigEffectMode
}

export interface PanelEntryPathConfig {
  enabled: boolean
  path: string | null
  effectMode: ConfigEffectMode
}

/** 域名绑定（v2.0 新增，ADR-028/D-P12）：value=bind_domain 当前值（null=未绑定，readonly 可见——ADR-018 全可看）；即时生效（HostGuard 下一请求即用，D-P16） */
export interface PanelBindDomainConfig {
  value: string | null
  effectMode: ConfigEffectMode
}

export interface PanelHttpsConfig {
  mode: HttpsMode
  cert: PanelCertSummary | null
  effectMode: ConfigEffectMode
}

export interface PanelUpdateCheckConfig {
  enabled: boolean
  effectMode: ConfigEffectMode
}

export interface PanelLangConfig {
  value: string
  supported: string[]
  effectMode: ConfigEffectMode
}

/**
 * 会话时长组（v3.0 由只读透传扩为可编辑，api D-P23）：absoluteTimeout/idleTimeout 为
 * 运行中生效值（进程启动时读入，秒数整数 int64——2026-11-16 W1 钉死）；pending=配置文件
 * 待生效值（与运行值一致或文件不存在时 null）；lockedByEnv=被服务启动环境变量接管
 * （DOUGONG_SESSION_*，页面禁用修改，写入口 PANEL_013）；配置文件项恒需重启生效。
 */
export interface PanelSessionPending {
  absoluteTimeout: number
  idleTimeout: number
}

export interface PanelSessionConfig {
  absoluteTimeout: number
  idleTimeout: number
  effectMode: ConfigEffectMode
  pending: PanelSessionPending | null
  lockedByEnv: boolean
}

/** 访问频次组（v3.0 新增，api D-P24/D-P25；配置文件项，页面只读展示无写入口，prd OUT-9）：
 * 两阈值为启动时读入的生效值（次/分钟/每来源地址）；trustedProxies=生效的可信代理列表
 * （配置文件顶层 trusted_proxies，默认本机回环地址）；trustedProxiesFromEnv=true 表示列表
 * 来自环境变量 DOUGONG_TRUSTED_PROXIES 覆盖（改配置文件不生效，页面据此刻意标注，v3.2）；
 * clientIp=本次请求识别出的来源地址（管理员核对反代/CDN 部署下的来源识别） */
export interface PanelRateLimitConfig {
  globalPerMinute: number
  authPerMinute: number
  trustedProxies: string[]
  trustedProxiesFromEnv: boolean
  clientIp: string
  effectMode: ConfigEffectMode
}

export interface PanelConfigDetail {
  listen: PanelListenConfig
  entryPath: PanelEntryPathConfig
  /** v2.0 新增分组（api 4.1.4 detail 结构逐字对齐） */
  bindDomain: PanelBindDomainConfig
  https: PanelHttpsConfig
  updateCheck: PanelUpdateCheckConfig
  lang: PanelLangConfig
  /** v3.0 扩展：运行值 + 待生效值 + 环境变量锁定态（D-P23） */
  session: PanelSessionConfig
  /** v3.0 新增组：访问频次阈值 / 可信代理 / 本次来源地址只读透传（D-P24/D-P25） */
  rateLimit: PanelRateLimitConfig
  /** 落库监听值 ≠ 进程启动绑定值（D-P02 派生，readonly 可见；重启后自动消失） */
  pendingRestart: boolean
}

/** ---- POST /panel/config/update（部分字段集；响应 data = 更新后配置视图，结构同 detail） ---- */

export interface PanelConfigUpdateReq {
  listenScope?: ListenScope
  /** scope≠custom 时显式传 null 清残留自定义地址（I-P02） */
  listenAddress?: string | null
  listenPort?: number
  entryPathEnabled?: boolean
  /** 域名绑定/解绑唯一写入口（D-P12）：携带 null/空串=解绑、非空合法域名=绑定、未携带=不变 */
  bindDomain?: string | null
  httpsMode?: HttpsMode
  updateCheck?: boolean
  lang?: string
}

/** ---- POST /panel/config/regenerate-entry-path ---- */

export interface EntryPathRegeneratedData {
  entryPath: string
}

/** ---- POST /panel/config/update-session（v3.0 新增，D-P23：admin+CSRF；写配置文件、重启生效） ---- */

/** 两项必填、整体替换（秒）；范围 60s..30d 且 idleTimeout ≤ absoluteTimeout（服务端 AUTH_012 权威） */
export interface PanelSessionUpdateReq {
  absoluteTimeout: number
  idleTimeout: number
}

/** 响应 data：absoluteTimeout/idleTimeout 仍为运行中生效值，pending=刚写入的待生效值
 * （与运行值一致时 null——前端据此显示「会话时长未变化」） */
export interface PanelSessionUpdateData {
  session: PanelSessionConfig
}

/** ---- POST /panel/config/upload-certificate（D-P05：PEM 文本 JSON 字段） ---- */

export interface CertUploadReq {
  certPem: string
  keyPem: string
}

export interface CertUploadData {
  cert: PanelCertSummary
}

/** ---- GET /panel/cert/status（v2.0 新增，两角色——面板证书状态视图，D-P13） ---- */

/** 证书行（cert=null 即未配置证书）；status 读时惰性推算——source≠acme 时为 null（自签/导入无续期语义）；lastError=renew_failed 落库态（首次申请失败无行不落库，D-P13） */
export interface PanelCertStatusItem {
  source: PanelCertSource
  status: PanelCertStatus | null
  issuer: string | null
  notBefore: string | null
  notAfter: string | null
  lastError: string | null
}

/** ACME 概要：domain=bind_domain 当前值（未绑定为 null）；挑战固定 http_01；autoRenew 固定 true（每日后台调度内置，4.1.3） */
export interface PanelCertAcmeSummary {
  domain: string | null
  challenge: 'http_01'
  autoRenew: boolean
}

export interface PanelCertStatusData {
  cert: PanelCertStatusItem | null
  acme: PanelCertAcmeSummary
}

/** ---- POST /panel/cert/request · /panel/cert/retry-renewal（v2.0 新增，admin；响应 data 同形态，api 4.1.4） ---- */

/** 成功后 https_mode 联动切换 acme（D-P14 唯一自动切换路径） */
export interface PanelCertActionResultData {
  cert: {
    source: 'acme'
    status: PanelCertStatus
    issuer: string | null
    notBefore: string | null
    notAfter: string | null
  }
  httpsMode: 'acme'
}

/** ---- GET /panel/menu/list（D-P07：构建期登记 + 服务端按角色过滤） ---- */

export interface PanelMenuItem {
  key: string
  title: string
  path: string
  icon: string
  order: number
  /** 叶子节点后端序列化为 null（api-panel-core 契约），消费端须双防护。 */
  children?: PanelMenuItem[] | null
}

export interface MenuListData {
  items: PanelMenuItem[]
}

/** ---- GET /panel/system/version（FR-03：构建 ldflags 注入） ---- */

export interface PanelVersionData {
  version: string
  gitCommit: string
  buildTime: string
}

/** ---- POST /panel/system/update-check（过程数据不落库，D-P09） ---- */

export interface UpdateCheckResultData {
  currentVersion: string
  latestVersion: string | null
  updateAvailable: boolean
  checkedAt: string
}

/** ---- 会话时长呈现与预检纯函数（v3.0 Card 7，api D-P23；逻辑入 types 供 vitest 覆盖） ---- */

/** update-session 两项时长的允许范围（api 3.4 SESSION_TIMEOUT_MIN/MAX 同值：60s..30d） */
export const SESSION_TIMEOUT_MIN = 60
export const SESSION_TIMEOUT_MAX = 2_592_000

/** 单位选项（PageSpec Card 7：分钟 / 小时 / 天；提交值 = 数值 × 单位秒数） */
export const SESSION_UNIT_MINUTE = 60
export const SESSION_UNIT_HOUR = 3600
export const SESSION_UNIT_DAY = 86_400
export const SESSION_UNIT_OPTIONS: ReadonlyArray<{ label: string; value: number }> = [
  { label: '分钟', value: SESSION_UNIT_MINUTE },
  { label: '小时', value: SESSION_UNIT_HOUR },
  { label: '天', value: SESSION_UNIT_DAY }
]

/** 秒数 → 人类可读（PageSpec 换算规则：整天→「N 天」、整小时→「N 小时」、整分→「N 分钟」、
 * 否则「N 分 M 秒」；不足一分钟退化为秒级，避免「0 分 30 秒」） */
export function formatSessionTimeout(seconds: number | null | undefined): string {
  if (seconds === null || seconds === undefined) return '—'
  const total = Math.max(0, Math.floor(seconds))
  if (total > 0 && total % SESSION_UNIT_DAY === 0) return `${total / SESSION_UNIT_DAY} 天`
  if (total > 0 && total % SESSION_UNIT_HOUR === 0) return `${total / SESSION_UNIT_HOUR} 小时`
  if (total > 0 && total % SESSION_UNIT_MINUTE === 0) return `${total / SESSION_UNIT_MINUTE} 分钟`
  if (total < SESSION_UNIT_MINUTE) return `${total} 秒`
  return `${Math.floor(total / SESSION_UNIT_MINUTE)} 分 ${total % SESSION_UNIT_MINUTE} 秒`
}

/**
 * 初值 → 「整数 + 单位」：取能整除的最大单位（天→小时→分钟）；不能整分换算时以分钟为单位
 * 显示（向下取整），调用方据 roundingNeeded 标注「保存后将按分钟取整」（PageSpec Card 7）。
 * 非法/零值回退分钟 1（不虚构换算结果，提交校验兜底）。
 */
export function pickSessionUnit(seconds: number): {
  value: number
  unitSeconds: number
  roundingNeeded: boolean
} {
  if (!Number.isFinite(seconds) || seconds <= 0) {
    return { value: 1, unitSeconds: SESSION_UNIT_MINUTE, roundingNeeded: false }
  }
  if (seconds % SESSION_UNIT_DAY === 0) {
    return { value: seconds / SESSION_UNIT_DAY, unitSeconds: SESSION_UNIT_DAY, roundingNeeded: false }
  }
  if (seconds % SESSION_UNIT_HOUR === 0) {
    return { value: seconds / SESSION_UNIT_HOUR, unitSeconds: SESSION_UNIT_HOUR, roundingNeeded: false }
  }
  const minutes = Math.floor(seconds / SESSION_UNIT_MINUTE)
  return {
    value: Math.max(1, minutes),
    unitSeconds: SESSION_UNIT_MINUTE,
    roundingNeeded: minutes * SESSION_UNIT_MINUTE !== seconds
  }
}

/** 秒数 → 「N 分 M 秒」展示复用 formatSessionTimeout；此处仅数值换算（提交值 = 数值 × 单位秒数） */
export function sessionSeconds(value: number, unitSeconds: number): number {
  return value * unitSeconds
}

/** 前端预检结论（PageSpec Card 7：逐项内联提示，任一不通过时「保存」禁用；
 * 服务端 AUTH_012 fields 为最终判定） */
export interface SessionDraftCheck {
  canSave: boolean
  /** 绝对过期时长输入的内联提示（① 正整数 ② 范围） */
  absoluteHint: string | null
  /** 空闲超时时长输入的内联提示（①② + ③ 倒置） */
  idleHint: string | null
}

const SESSION_RANGE_HINT = '范围为 1 分钟到 30 天'

function singleFieldHint(seconds: number | null): string | null {
  if (seconds === null) return '请先填写时长'
  if (!Number.isFinite(seconds) || !Number.isInteger(seconds) || seconds <= 0) return '须为正整数'
  if (seconds < SESSION_TIMEOUT_MIN || seconds > SESSION_TIMEOUT_MAX) return SESSION_RANGE_HINT
  return null
}

export function checkSessionDraft(
  absoluteSeconds: number | null,
  idleSeconds: number | null
): SessionDraftCheck {
  const absoluteHint = singleFieldHint(absoluteSeconds)
  const idleHint = singleFieldHint(idleSeconds)
  let crossHint: string | null = null
  if (
    absoluteHint === null &&
    idleHint === null &&
    absoluteSeconds !== null &&
    idleSeconds !== null &&
    idleSeconds > absoluteSeconds
  ) {
    crossHint = '空闲超时时长不能大于绝对过期时长'
  }
  return {
    canSave: absoluteHint === null && idleHint === null && crossHint === null,
    absoluteHint,
    idleHint: idleHint ?? crossHint
  }
}

/** 保存成功 toast（PageSpec Card 7 交互流 4：与配置文件当前值相同（响应 pending=null）→
 * 「会话时长未变化」；否则「已保存，重启服务后生效（变更已记入审计）」） */
export function sessionSaveToast(pending: PanelSessionPending | null): {
  kind: 'success' | 'info'
  text: string
} {
  if (pending === null) return { kind: 'info', text: '会话时长未变化' }
  return { kind: 'success', text: '已保存，重启服务后生效（变更已记入审计）' }
}

/**
 * 保存失败 → Card 7 页面级 NAlert 文案（PageSpec 第 1 节错误处理行）：
 * PANEL_013 环境变量锁定态固定文案；PANEL_014 附 data.reason；AUTH_012 由拦截器统一
 * 逐字段提示（返回 null 不重复）；其余码/network 亦返回 null（拦截器已提示）。
 */
export function sessionSaveErrorText(err: { code?: unknown; data?: unknown }): string | null {
  if (typeof err.code !== 'string') return null
  if (err.code === 'PANEL_013') {
    return '会话时长由服务启动环境变量指定，无法在页面修改；请在服务环境中修改后重启面板'
  }
  if (err.code === 'PANEL_014') {
    const reason = reasonTextOf(err.data)
    return reason !== null ? `配置文件写入失败：${reason}` : '配置文件写入失败，请稍后重试'
  }
  return null
}

function reasonTextOf(data: unknown): string | null {
  if (typeof data === 'object' && data !== null) {
    const v = (data as Record<string, unknown>).reason
    if (typeof v === 'string' && v !== '') return v
  }
  return null
}

/** ---- 访问频次组呈现纯函数（v3.0 Card 9，api D-P24/D-P25） ---- */

/** 可信代理默认值（本机回环地址；api D-P25 v3.2 用户裁决：默认信任本机回环） */
export const TRUSTED_PROXY_LOOPBACK_DEFAULT: readonly string[] = ['127.0.0.1', '::1']

/**
 * 可信代理 → 展示标签列表：默认值 127.0.0.1、::1 合并展示为「本机回环地址（默认）」，
 * 其余（手工登记的代理/CDN 地址段）逐项原样；空列表 → []（页面显示「未登记」文案）。
 */
export function trustedProxyTags(proxies: ReadonlyArray<string>): string[] {
  const rest: string[] = []
  let hasLoopback = false
  for (const p of proxies) {
    if (TRUSTED_PROXY_LOOPBACK_DEFAULT.includes(p)) hasLoopback = true
    else rest.push(p)
  }
  return hasLoopback ? ['本机回环地址（默认）', ...rest] : rest
}

/** ---- 跨模块公共码 RATE_LIMITED（v3.0，api D-P24：拦截器全局提示——HTTP 429 仍按包络解析） ---- */

/** data.retryAfterSeconds 收窄（非法缺失时 null——拦截器回退包络 message 呈现） */
function rateLimitedRetrySeconds(data: unknown): number | null {
  if (typeof data === 'object' && data !== null) {
    const v = (data as Record<string, unknown>).retryAfterSeconds
    if (typeof v === 'number' && Number.isFinite(v) && v >= 0) return Math.ceil(v)
  }
  return null
}

/** scope=auth 由登录页作页面级倒计时处理（PageSpec account-auth 5.2），拦截器不重复提示 */
export function rateLimitedScope(data: unknown): 'global' | 'auth' | null {
  if (typeof data === 'object' && data !== null) {
    const v = (data as Record<string, unknown>).scope
    if (v === 'global' || v === 'auth') return v
  }
  return null
}

/** RATE_LIMITED 全局提示文案（retryAfterSeconds 缺失时 null，调用方回退 err.message） */
export function rateLimitedHint(data: unknown): string | null {
  const seconds = rateLimitedRetrySeconds(data)
  if (seconds === null) return null
  if (seconds <= 0) return '请求过于频繁，请稍后再试'
  return `请求过于频繁，请 ${seconds} 秒后再试`
}
