/**
 * site-mgmt API 类型 —— 与 api-site-mgmt.md v3.1 4.1.4/4.2.4 对齐（唯一事实源）。
 * - site 为配置文件实时投影（D-01/I-06）：列表/详情每请求即时扫描，响应带 generatedAt，
 *   无缓存层；nginx 未检出 list 返回空 items + nginxAvailable:false（SITE_012 语义空态非错误）；
 * - siteId=`{来源文件绝对路径}#{server 块序号}`（D-02）；
 * - certId/certStatus 为 D-11 实时推导值：certRef 非空但 certId 缺失=「未纳管引用」；
 * - listen 为监听声明列表（如 `80`、`443 ssl`）；create 请求 listen 为逗号分隔 string、
 *   update 请求/全部响应为 string[]（api 契约原样，不归一）；
 * - v3.0 增量：条目 +origin/legacy/siteType/loaded（读时推导），list 顶层 +coverage
 *   （include 检测结论 D-22，reason 为服务端给出的自然语言原因可直接呈现）与
 *   unmanagedItems（移出管理清单 D-26），detail +securityHeaders（D-27），
 *   +remove-preview / delete / unmanage / manage / security-headers 五接口；
 *   SITE_005 data 增 unmanaged（v3.1）；
 * - v0.7.0：详情抽屉「server 块级切换」补落（D-17 代码对齐补记）——呈现层纯函数
 *   currentBlockOf / applyToggleResult（当前块解析与启停响应按块回写）；
 * - v3.2：cert/list 条目 +installedOnPanel（指纹比对「已安装到面板」，F5）。
 */
import type {
  AcmeChallenge,
  CertSource,
  CertStatus,
  DnsProvider,
  IncludeCoverageStatus,
  SiteEnabled,
  SiteLogType,
  SiteOrigin,
  SiteType,
  TlsCipherPreset,
  TlsProtocol,
  WebServer
} from './enums'
import { t, translatedRecord } from '@/i18n'

/** 站点主反代段（值对象；非反代站点 proxy=null；多反代 location 仅呈现首个，D-03）。
 *  hostHeader 为 string 且恒序列化（backend ProxyDTO.HostHeader string 无 omitempty，
 *  dto.go:41）——""=无 Host 覆写（透传原 Host）。Gate 2 W-1 对齐。 */
export interface SiteProxy {
  upstream: string
  hostHeader: string
  websocket: boolean
}

/**
 * GET /sites/site/list items 条目（v2.0 D-17 聚合条目）：同来源文件且 server_name
 * 全集相同的多个 server 块合并——listen 合并去重、enabled=任一块生效、证书状态=
 * 组内最优（443/ssl 块优先）、root=首个非空、proxy=组内首个反代段；寻址经
 * blocks[].siteId（全部写接口仍单块寻址，仅展示层聚合）。
 */
export interface SiteListItem {
  serverNames: string[]
  listen: string[]
  root: string
  enabled: SiteEnabled
  /** 组内最优证书引用值（无证书引用为 null） */
  certRef: string | null
  certId?: number
  certStatus?: CertStatus
  proxy: SiteProxy | null
  sourceFile: string
  /** 站点来源（v3.0 D-24 读时推导；聚合条目内各块同文件故取值一致） */
  origin: SiteOrigin
  /** 旧版建站标注（v3.0）：true=面板创建但配置文件无面板标记；仅 origin=panel 时可能为 true */
  legacy: boolean
  /** 站点类型（v3.0）：面板创建取标记内 type 值；存量导入与旧版建站为 null */
  siteType: SiteType | null
  /** 配置文件是否被 nginx 实际加载（v3.0 D-22）；检测结论 unknown（主配置不可读）时为 null（不虚构）；v3.6：非 nginx 恒 true */
  loaded: boolean | null
  /** v3.6（D-35）：站点所属 Web 服务器后端（由适配器扫描/创建得出，不可修改） */
  webServer: WebServer
  /** v3.5 读时推导：该 server 块 PHP 处理 location 的 fastcgi_pass 所指 PHP 版本（非 PHP / 无法推导为 null） */
  phpVersion: string | null
  /** v3.5 读时推导：所指 pool 名（非 PHP / 无法推导为 null） */
  phpPool: string | null
  /** 块级子清单（单块条目为 1 元素数组，结构统一；siteId 寻址键在块级） */
  blocks: SiteBlock[]
}

/** 聚合条目块级子项（D-17：siteId/listen/enabled/证书引用级明细） */
export interface SiteBlock {
  siteId: string
  listen: string[]
  enabled: SiteEnabled
  certRef: string | null
  certId?: number
  certStatus?: CertStatus
  /** v3.6 后端（nginx / apache / caddy） */
  webServer?: WebServer
  /** v3.5 读时推导（块级） */
  phpVersion?: string | null
  phpPool?: string | null
}

/** 同域名多文件重复定义（D-03 如实呈现，不静默丢弃） */
export interface SiteDuplicate {
  serverNames: string[]
  listen: string[]
  files: string[]
  /** v3.6 后端归属（additive） */
  webServer?: WebServer
}

/** v3.6 Web 服务器后端能力矩阵（键集见 api-site-sgmt.md 3.4 WEB_SERVER_CAPS；以服务端下发为准） */
export type WebServerCapabilities = Record<string, boolean>

/** v3.6 list 顶层 webServers[] 条目（每次请求实时探测不缓存；固定 nginx/apache/caddy 顺序） */
export interface WebServerStatus {
  type: WebServer
  available: boolean
  reason: string | null
  version: string | null
  configRoot: string | null
  capabilities: WebServerCapabilities
}

/** ---- v3.0 列表级附带结构（D-22 coverage / D-26 unmanagedItems） ---- */

/** coverage.dirs 条目：面板管理的三个惯例目录各自的加载/可写结论 */
export interface SiteCoverageDir {
  dir: string
  loaded: boolean
  /** 目录可放入新的站点配置文件（include 模式匹配且上下文为 http 段） */
  acceptsNew: boolean
  exists: boolean
  writable: boolean
}

/**
 * 配置加载目录检测结论（D-22，随 site/list 每次请求实时计算，恒为对象）。
 * reason=服务端给出的自然语言原因（面向用户、可直接呈现；status=ok 时为 null）；
 * fallback=true 表示未能按加载结论择定新建落点、沿用既有固定优先级。
 */
export interface SiteCoverage {
  status: IncludeCoverageStatus
  mainConf: string
  reason: string | null
  writableDir: string | null
  fallback: boolean
  dirs: SiteCoverageDir[]
  otherLoadedDirs: string[]
}

/** 已移出管理的站点清单项（D-26；两角色可看） */
export interface UnmanagedSiteItem {
  id: number
  sourceFile: string
  serverNames: string[]
  movedAt: string
}

/** GET /sites/site/list 响应 data */
export interface SiteListData {
  nginxAvailable: boolean
  items: SiteListItem[]
  duplicates: SiteDuplicate[]
  coverage: SiteCoverage
  unmanagedItems: UnmanagedSiteItem[]
  /** v3.6 Web 服务器后端探测与能力矩阵（固定三项；并行期旧后端缺省时按 nginxAvailable 兜底推导） */
  webServers: WebServerStatus[]
  generatedAt: string
}

/** location 解析投影（4.2.1；只读清单，结构化单 location 编辑不做） */
export interface SiteLocation {
  path: string
  proxyPass?: string
  fastcgiPass?: string
}

/** Raw 未识别指令块原文（R-07 保全呈现） */
export interface SiteRawBlock {
  line: number
  text: string
}

/** 安全响应头规范名与取值白名单（v3.6 D-33，api 3.4 SECURITY_HEADER_NAMES） */
export type SecurityHeaderName =
  | 'Strict-Transport-Security'
  | 'X-Content-Type-Options'
  | 'X-Frame-Options'
  | 'Referrer-Policy'

/** v3.6 securityHeaders.items[] 条目（四项规范顺序；value=去引号取值或 null；managed=面板形态 add_header <名> "<值>" always） */
export interface SiteSecurityHeaderItem {
  name: SecurityHeaderName | string
  value: string | null
  enabled: boolean
  managed: boolean
}

/** 安全响应头当前状态（v3.0 D-27 读时推导零存储；enabled=块内存在 HSTS 响应头；v3.6 扩 items[]） */
export interface SiteSecurityHeaders {
  enabled: boolean
  /** 该头取值为面板预设（false=手工编写的 HSTS，面板不改动它） */
  panelManaged: boolean
  /** v3.6 四项逐项状态（Apache/Caddy 站点为空数组占位；并行期旧后端缺省） */
  items?: SiteSecurityHeaderItem[]
}

/** POST /sites/site/security-headers 请求项（items 模式全量期望集） */
export interface SecurityHeadersRequestItem {
  name: string
  value: string
  enabled: boolean
}

/** OCSP 装订状态摘要（v3.6 TlsState.ocspStapling） */
export interface OcspStaplingState {
  enabled: boolean
  verify: boolean
  trustedCertificate: string | null
  resolverConfigured: boolean
}

/**
 * TLS 与 OCSP 状态（v3.6 D-34 TlsState；读时推导零存储）。
 * 仅 nginx 且已启用 HTTPS 的 server 块返回对象，否则 detail.tls 恒为 null（以是否为对象判断）。
 * protocolsSource: panel=由面板设置 / config=配置文件中手工设置 / default=未显式配置（nginx 默认）；
 * cipherPreset="config"=配置文件中为面板预设之外的自定义值。
 */
export interface TlsState {
  supported: boolean
  https: boolean
  protocols: TlsProtocol[]
  protocolsSource: 'panel' | 'config' | 'default'
  cipherPreset: TlsCipherPreset | 'config'
  cipherString: string | null
  ocspStapling: OcspStaplingState
}

/** GET /sites/site/detail 响应 data（list 项全字段 + locations/rawBlocks + securityHeaders） */
export interface SiteDetail extends SiteListItem {
  locations: SiteLocation[]
  rawBlocks: SiteRawBlock[]
  securityHeaders: SiteSecurityHeaders
  /** v3.6：TLS 与 OCSP 状态（仅 nginx 且已启用 HTTPS 时为对象，否则恒为 null） */
  tls: TlsState | null
  /** v3.5：phpVersion / phpPool 无法按实况或约定形态推导（自定义 fastcgi_pass） */
  phpCustom: boolean
  /** v3.5：块内多个 PHP 处理 location 的 fastcgi_pass 推导结论不一致 */
  phpInconsistent: boolean
}

/** POST /sites/site/create req（字段按 type 条件必填；listen 逗号分隔 string） */
export interface SiteCreateRequest {
  type: SiteType
  serverNames: string[]
  listen: string
  root?: string
  poolName?: string
  /** v3.5：type=php_fpm 可选；缺省按 poolName 在清单中唯一确定 */
  phpVersion?: string
  upstream?: string
  hostHeader?: string
  websocket?: boolean
  /** v3.6：Web 服务器后端（缺省 nginx；建站后不可更换） */
  webServer?: WebServer
}

export interface SiteCreateResult {
  siteId: string
  type: SiteType
  serverNames: string[]
  /** 原样回传请求的逗号分隔 string（backend CreateSiteData.Listen string，dto.go:84——Gate 2 W-1 对齐；区别于 update 响应与投影字段的 string[]） */
  listen: string
  sourceFile: string
  /** 实际写入的目录（v3.0 D-22；coverage.fallback=true 时 toast 追加提示用） */
  sourceDir?: string
  /** v3.6：站点所属 Web 服务器后端 */
  webServer?: WebServer
}

/** POST /sites/site/update req（listen 数组，与 create 的 string 形态区分——api 契约原样） */
export interface SiteUpdateRequest {
  siteId: string
  serverNames: string[]
  listen: string[]
  root: string
}

export interface SiteUpdateResult {
  siteId: string
  serverNames: string[]
  listen: string[]
  root: string
}

/** POST /sites/proxy/update req（M3 验收主场景） */
export interface ProxyUpdateRequest {
  siteId: string
  upstream: string
  hostHeader?: string
  websocket?: boolean
}

export interface ProxyUpdateResult {
  siteId: string
  proxy: SiteProxy
}

/** POST enable/disable 响应 data：{siteId, enabled 新投影值} */
export interface SiteToggleResult {
  siteId: string
  enabled: SiteEnabled
}

/** GET /sites/site/source 响应 data（baseMtime 乐观锁基线，D-06） */
export interface SiteSourceData {
  siteId: string
  sourceFile: string
  content: string
  baseMtime: string
  size: number
}

export interface SiteSourceSaveResult {
  siteId: string
  baseMtime: string
}

/** 日志行：ts 有值显示时间，无值原样文本（D-07） */
export interface LogTailLine {
  ts?: string
  text: string
}

/** GET /sites/log/tail 响应 data（lines 默认 100 上限 1000，LOG_TAIL_MAX） */
export interface LogTailData {
  siteId: string
  type: SiteLogType
  logPath: string
  lines: LogTailLine[]
  truncated: boolean
}

/** POST /sites/nginx/reload 成功 data */
export interface NginxReloadResult {
  reloaded: boolean
}

/** ---- v3.5 PHP-FPM pool 管理（D-28，配置文件即事实源；零 pool 台账） ---- */

/** pool 引用项（引用站点 / 面板自有配置块） */
export interface PhpPoolReference {
  siteId: string
  serverNames: string[]
  sourceFile: string
  nonSite: boolean
}

/** pool 表单管理的限额键（detail.settings；后端 PoolLimitsDTO 均为字符串） */
export interface PhpPoolLimits {
  uploadMaxFilesize: string
  postMaxSize: string
  memoryLimit: string
  maxExecutionTime: string
}

/** pool 详情解析后的表单管理键（process 计数为 number|null；空闲超时为时长串如 10s） */
export interface PhpPoolSettings extends PhpPoolLimits {
  user: string
  group: string
  pm: string
  pmMaxChildren: number | null
  pmStartServers: number | null
  pmMinSpare: number | null
  pmMaxSpare: number | null
  pmMaxRequests: number | null
  pmProcessIdleTimeout: string
}

/** GET /sites/php-pools/list 条目（v3.5：按 PHP 版本分组的完整投影） */
export interface PhpPoolItem {
  name: string
  socket: string
  phpVersion: string | null
  managed: boolean
  file: string
  user: string
  group: string
  pm: string
  pmMaxChildren: number | null
  pmStartServers: number | null
  pmMinSpare: number | null
  pmMaxSpare: number | null
  pmMaxRequests: number | null
  /** 时长串（如 10s；未配置为 null） */
  pmProcessIdleTimeout: string | null
  limits: PhpPoolLimits
  reserved: boolean
  references: PhpPoolReference[]
  siteCount: number
}

/** 兼容别名（旧调用方 / 测试仍可按 PhpPool 引用） */
export type PhpPool = PhpPoolItem

/** phpPoolsList 顶层的 PHP 版本选项（已装版本；default=默认版本） */
export interface PhpVersionOption {
  version: string
  default: boolean
}

/** GET /sites/php-pools/list 响应 data（v3.5：versionSourceAvailable=false 时 phpVersions 为空数组） */
export interface PhpPoolsData {
  pools: PhpPoolItem[]
  phpVersions: PhpVersionOption[]
  defaultPhpVersion: string | null
  multiVersionSupported: boolean
  versionSourceAvailable: boolean
  generatedAt: string
}

/** pool 写操作 / 站点切换 warnings 条目（后端 WarningItem：kind + message） */
export interface PhpPoolWarning {
  kind: string
  message: string
}

/** GET /sites/php-pools/detail 响应 data（content 上限 64 KiB，超出 content=null + tooLarge=true） */
export interface PhpPoolDetailData {
  /** 存量单版本布局（RHEL）可为 null */
  phpVersion: string | null
  pool: string
  file: string
  managed: boolean
  reserved: boolean
  content: string | null
  tooLarge: boolean
  settings: PhpPoolSettings
  references: PhpPoolReference[]
  generatedAt: string
}

/** POST /sites/php-pools/create · update 请求体（D-28 ④；user/group 缺省 www-data） */
export interface PhpPoolWriteRequest {
  phpVersion: string
  name: string
  user?: string
  group?: string
  pm: 'static' | 'dynamic' | 'ondemand' | string
  pmMaxChildren?: number
  pmStartServers?: number
  pmMinSpare?: number
  pmMaxSpare?: number
  pmMaxRequests?: number
  /** 时长串（如 10s；后端 FlexString 也接受数字） */
  pmProcessIdleTimeout?: string
  uploadMaxFilesize?: string
  postMaxSize?: string
  memoryLimit?: string
  maxExecutionTime?: number | string
}

/** POST /sites/php-pools/create · update · delete 成功 data */
export interface PhpPoolWriteResult {
  phpVersion: string
  pool: string
  file?: string
  changed?: string[]
  serviceRestarted: boolean
  warnings: PhpPoolWarning[]
}

/** POST /sites/site/php-switch 请求体（D-29 ②；phpVersion 缺省按 pool 名唯一确定） */
export interface SitePhpSwitchRequest {
  siteId: string
  pool: string
  phpVersion?: string
}

/** POST /sites/site/php-switch 成功 data */
export interface SitePhpSwitchResult {
  siteId: string
  phpVersion: string
  pool: string
  fastcgiPass: string
  changedLocations: number
  serviceRunning: boolean | null
  warnings: PhpPoolWarning[]
}

/** ---- certificate（聚合根） ---- */

/** 证书被引用站点（D-11 实时推导；v3.6 附 Web 服务器后端标注） */
export interface CertReferencedSite {
  siteId: string
  serverNames: string[]
  webServer?: WebServer
}

/** GET /sites/cert/list items 条目（storage_path/acme_account_ref 不下发） */
export interface CertItem {
  id: number
  primaryDomain: string
  domains: string[]
  issuer: string
  source: CertSource
  status: CertStatus
  /** imported 来源缺失（api challenge?） */
  challenge?: AcmeChallenge | null
  notBefore?: string | null
  notAfter?: string | null
  /** imported 来源专属（源站原路径，⚠️A16 不迁移） */
  originPath?: string | null
  /** renew_failed 失败原因（FR-24 排障呈现） */
  lastError?: string | null
  referencedSites: CertReferencedSite[]
  /** v3.2（面板证书生命周期 F5）：行证书指纹与面板当前证书一致（「已安装到面板」，指纹比对读时判定、无持久化列；文件不可读时如实 false） */
  installedOnPanel: boolean
  createdAt: string
}

export interface CertListData {
  items: CertItem[]
  generatedAt: string
}

/** POST cert/request 与 cert/retry-renewal 成功 data（同步终态，D-09） */
export interface CertRequestResult {
  certId: number
  status: CertStatus
  notAfter: string
}

/** POST cert/deploy / cert/undeploy 成功 data（undeploy 的 certRef=恢复后的原引用值，D-11） */
export interface CertDeployResult {
  certId: number
  siteId: string
  certRef: string
}

export interface CertDeleteResult {
  certId: number
}

/** ---- 错误 data 载荷（api 3.4；ApiError.data 为 unknown，入交互前收窄） ---- */

/** SITE_003 data：写回已自动回滚 + errors 错误行 + diff 差异（R-06/D-04） */
export interface SiteRollbackData {
  errors: string[]
  diff: string
}

/** SITE_010 data：基线过期（文件在打开后被外部修改，D-06） */
export interface SiteStaleData {
  currentMtime: string
}

export function isSiteRollbackData(d: unknown): d is SiteRollbackData {
  if (typeof d !== 'object' || d === null) return false
  const o = d as Record<string, unknown>
  return (
    Array.isArray(o.errors) &&
    o.errors.every((x) => typeof x === 'string') &&
    (o.diff === undefined || typeof o.diff === 'string')
  )
}

export function isSiteStaleData(d: unknown): d is SiteStaleData {
  if (typeof d !== 'object' || d === null) return false
  const o = d as Record<string, unknown>
  return typeof o.currentMtime === 'string'
}

/** CERT_005 data：引用站点清单（先解除部署，I-02） */
export function isCertSitesData(d: unknown): d is { sites: CertReferencedSite[] } {
  if (typeof d !== 'object' || d === null) return false
  const o = d as Record<string, unknown>
  return (
    Array.isArray(o.sites) &&
    o.sites.every(
      (x) =>
        typeof x === 'object' &&
        x !== null &&
        typeof (x as Record<string, unknown>).siteId === 'string' &&
        Array.isArray((x as Record<string, unknown>).serverNames)
    )
  )
}

/** data.reason 收窄（SITE_004 output / SITE_012/013、CERT_004 reason 同形键挑选） */
export function fieldOfString(d: unknown, key: string): string | null {
  if (typeof d !== 'object' || d === null) return null
  const v = (d as Record<string, unknown>)[key]
  return typeof v === 'string' ? v : null
}

/**
 * SITE_001~020 错误文案（PageSpec 第 1 节错误处理，逐条对应 api 3.4）：
 * 003/004/010/012 为专项交互（回滚 diff 弹窗/output 弹窗/基线冲突弹窗/空态引导），
 * 005/015~019 为专项交互（建站防重提示 / 安全头内联 / 来源错配 / 文件共享 / 根目录原因 /
 * 证书守卫清单），由调用方先截获后兜底到本表。015~020 为 v3.0 新增。
 */
export const SITE_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  SITE_001: '参数非法',
  SITE_002: '站点不存在（可能已被面板外改动），请刷新列表',
  SITE_003: '保存失败：nginx -t 校验未通过，配置已自动回滚',
  SITE_004: '配置已保存，但 nginx 重载失败',
  SITE_005: '同域名+端口的站点已存在',
  SITE_006: '监听端口非法（须为 1~65535）',
  SITE_007: '域名形态非法（不允许空值、空格或通配符）',
  SITE_008: '上游地址非法（须为 http(s)://host[:port] 形态）',
  SITE_009: '该 PHP 版本下没有这个 pool',
  SITE_010: '配置已被外部修改，请重新加载后编辑',
  SITE_011: '日志文件不存在或不可读',
  SITE_012: '未检出 nginx 或无法执行 nginx -t',
  SITE_013: '写前快照失败，本次写入未执行（配置未动）',
  SITE_014: '内容非法：超过 1MiB 上限或非 UTF-8',
  SITE_015: '该站点未启用 HTTPS，无法开启安全响应头',
  SITE_016: '面板创建的站点请使用删除，存量导入的站点请使用移出管理',
  SITE_017: '该配置文件内还包含其他站点，不能整文件删除',
  SITE_018: '网站根目录不满足移入回收站的条件，已保留在原位置',
  SITE_019: '该站点仍部署着面板证书，请先解除部署再移出管理',
  SITE_020: 'nginx 没有加载任何可用于写入站点配置的目录',
  // v3.5 PHP-FPM pool 与站点 PHP 版本（SITE_009 语义扩展 + SITE_021~026）
  SITE_021: '该 pool 不是面板创建的，请在服务器上的配置文件中手动处理',
  SITE_022: '该 pool 仍被站点使用，不能删除',
  SITE_023: 'pool 配置未能保存，已恢复为保存前的内容',
  SITE_024: '配置已保存，但 PHP-FPM 服务未能重启',
  SITE_025: '该 PHP 版本未安装，请先到环境管理安装该版本',
  SITE_026: '该站点没有使用 PHP-FPM，无需切换 PHP 版本',
  // v3.6（v0.8.1 B3）：证书导出 / 安全响应头逐项 / TLS 与 OCSP / 多 Web 服务器 / 配置迁移
  SITE_027: '该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订',
  SITE_028: '开启 OCSP 装订的前置条件不满足',
  SITE_029: '当前 Web 服务器不支持该功能',
  SITE_030: '所选 Web 服务器不可用',
  SITE_031: '迁移条件不满足，未做任何修改',
  SITE_032: '迁移失败，配置未按预期完成'
})

/** CERT_001~007 错误文案（PageSpec 第 1 节；003/005 专项交互由调用方截获） */
export const CERT_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  CERT_001: '证书不存在',
  CERT_002: '证书状态不允许该操作',
  CERT_003: '该域名已有生效中的 ACME 证书或进行中的申请',
  CERT_004: 'ACME 签发/续期失败',
  CERT_005: '证书仍被站点引用，请先解除部署',
  CERT_006: '该站点当前未部署此证书',
  CERT_007: '参数非法',
  CERT_008: '证书 PEM 非法（解析失败或超 1MiB）',
  CERT_009: 'DNS 凭证不存在',
  CERT_010: '域名输入非法（siteId 与 domains 二选一；泛域名须为 *.domain 形态）',
  CERT_011: '证书或私钥文件不可用，无法导出'
})


/** ---- v1.2/v2.0 增量（D-18/D-20） ---- */

/** POST /sites/cert/renew 结果（与 CertRequestResult 同形） */
export type CertRenewResult = CertRequestResult

/** POST /sites/cert/replace req（imported 文件替换，D-18） */
export interface CertReplaceRequest {
  certId: number
  certPem: string
}

/** POST /sites/cert/replace 结果（读时解析元数据；域名差异如实呈现不阻断） */
export interface CertReplaceResult {
  certId: number
  notBefore?: string
  notAfter?: string
  issuer: string
  domains: string[]
}

/** DNS 凭证清单项（凭据材料零回显 I-D01；referencedCertCount 为 I-C02 实时推导） */
export interface DnsCredentialItem {
  id: number
  name: string
  provider: DnsProvider
  createdAt: string
  referencedCertCount: number
}

/** GET /sites/dns-credential/list 响应 data */
export interface DnsCredentialListData {
  items: DnsCredentialItem[]
}

/** DNS 凭据材料（按 provider 形态；明文仅本请求到达后端即加密，任何响应不回显） */
export interface DnsCredentialPayload {
  apiToken?: string
  accessKeyId?: string
  accessKeySecret?: string
  secretId?: string
  secretKey?: string
}

/** POST /sites/dns-credential/create req */
export interface DnsCredentialCreateRequest {
  name: string
  provider: DnsProvider
  credential: DnsCredentialPayload
}

/** POST /sites/dns-credential/create 结果（零凭据材料） */
export interface DnsCredentialCreateResult {
  id: number
  name: string
  provider: DnsProvider
}

/** 凭证删除时的引用证书呈现项（I-C01 警示不硬阻断） */
export interface DnsCertRefItem {
  certId: number
  primaryDomain: string
}

/** POST /sites/dns-credential/delete 结果 */
export interface DnsCredentialDeleteResult {
  id: number
  referencedCerts: DnsCertRefItem[]
}

/** ---- v3.0 增量（D-22~D-27；站点删除 / 移出管理 / 安全响应头） ---- */

/** 同配置文件内其他站点引用（SITE_017 data.otherSites 与 remove-preview otherSites 同形） */
export type SitePeerRef = CertReferencedSite

/** 站点仍部署着的面板证书引用项（remove-preview deployedCerts / SITE_019 data.certs /
 * site/delete releasedCerts 同形 {certId, primaryDomain}） */
export type SiteCertRef = DnsCertRefItem

/** remove-preview 的动作结论（由 origin 决定：panel→delete / existing→unmanage） */
export type SiteRemoveAction = 'delete' | 'unmanage'

/**
 * GET /sites/site/remove-preview 响应 data（D-24/D-25/D-26 只读预检；执行时服务端按
 * 同一函数重新校验，预检结论只用于弹窗呈现）。
 * rootTrashableReason 取值即 SITE_018 的 reason；rootTrashableCause=上游错误码
 * （FILE_001/003/012/016）或 site_mgmt；rootTrashableMessage=服务端给出的自然语言原因
 * （可直接呈现，缺失时前端按 reason 兜底文案呈现）。
 */
export interface SiteRemovePreviewData {
  siteId: string
  origin: SiteOrigin
  legacy: boolean
  siteType: SiteType | null
  sourceFile: string
  serverNames: string[]
  action: SiteRemoveAction
  /** 配置文件内存在不属于本聚合组的 server 块（fileShared=true → 不能整文件删除） */
  fileShared: boolean
  otherSites: SitePeerRef[]
  /** 聚合组内首个非空 root；站点没有根目录为 null */
  root: string | null
  rootTrashable: boolean
  rootTrashableReason: string | null
  rootTrashableCause: string | null
  rootTrashableMessage: string | null
  /** 仍部署着的面板证书（统一判据：ssl_cert 命中 acme 证书托管路径，或部署前引用含本站点键） */
  deployedCerts: SiteCertRef[]
  /** deployedCerts 非空 → 移出管理被阻断 */
  unmanageBlocked: boolean
}

/** POST /sites/site/delete req（trashRoot=true=同时把网站根目录移入文件管理的回收站） */
export interface SiteDeleteRequest {
  siteId: string
  trashRoot?: boolean
}

/** site/delete warnings.kind（api D-25；各分支呈现文案见 siteDeleteWarningNotice） */
export type SiteDeleteWarningKind =
  | 'root_trash_failed'
  | 'root_not_exists'
  | 'root_trash_skipped'
  | 'cert_ref_clear_failed'

/** site/delete warning 项（kind+message 均为服务端原文；message 可直接呈现） */
export interface SiteDeleteWarning {
  kind: SiteDeleteWarningKind
  message: string
}

/** POST /sites/site/delete 成功 data（trashId/trashOriginalPath/trashSize 供「前往回收站」
 * 与日志调试；deletedBlockIds/reloaded 不上界面） */
export interface SiteDeleteResult {
  siteId: string
  sourceFile: string
  deletedBlockIds: string[]
  /** 删除前配置快照路径（conf.backup/…） */
  backupFile: string
  releasedCerts: SiteCertRef[]
  reloaded: boolean
  /** 网站根目录是否已移入回收站（false 时看 warnings） */
  rootTrashed: boolean
  trashId: number | null
  trashOriginalPath: string | null
  trashSize: number | null
  warnings: SiteDeleteWarning[]
}

/** POST /sites/site/unmanage 成功 data（幂等：重复移出同一 exclusionId） */
export interface SiteUnmanageResult {
  siteId: string
  sourceFile: string
  serverNames: string[]
  exclusionId: number
}

/** POST /sites/site/manage 成功 data（D-26 幂等：影响 0 行=已是管理状态 restored=false） */
export interface SiteManageResult {
  id: number
  restored: boolean
}

/** POST /sites/site/security-headers 成功 data（D-27；v3.6 items 模式 +items/updated；头名清单） */
export interface SecurityHeadersResult {
  siteId: string
  /** 写后状态——关闭后若 HSTS 为手工编写值被保留则仍为 true */
  enabled: boolean
  applied: string[]
  updated?: string[]
  removed: string[]
  kept: string[]
  /** v3.6：写后四项状态 */
  items?: SiteSecurityHeaderItem[]
}

/**
 * SITE_005 data 收窄（v3.1 field_added）：unmanaged=true 表示命中的是「已移出管理」的
 * 站点（此时 existingSiteId 为 null——不在在管视图、不可寻址）。
 * 后端并行期归一口径：unmanaged 缺失视为 false（沿 v0.6 行为），显式 true 才生效。
 */
export interface SiteDuplicateData {
  existingSiteId: string | null
  unmanaged: boolean
}

export function isSiteDuplicateData(d: unknown): d is SiteDuplicateData {
  if (typeof d !== 'object' || d === null) return false
  const o = d as Record<string, unknown>
  const idOk =
    typeof o.existingSiteId === 'string' || o.existingSiteId === null || o.existingSiteId === undefined
  return idOk && (o.unmanaged === undefined || typeof o.unmanaged === 'boolean')
}

/** SITE_005 data 归一（unmanaged 缺省 false；existingSiteId 缺省 null） */
export function normalizeSiteDuplicateData(d: unknown): SiteDuplicateData {
  if (!isSiteDuplicateData(d)) return { existingSiteId: null, unmanaged: false }
  return {
    existingSiteId: typeof d.existingSiteId === 'string' ? d.existingSiteId : null,
    unmanaged: d.unmanaged === true
  }
}

/** ---- 呈现层纯函数（逻辑入 types 供 vitest 覆盖，utils 归一先例） ---- */

/** 主域名后的加载标记（PageSpec 4.1 行内标记）：false=「未被 nginx 加载」warning /
 * null=「无法确认是否加载」gray / true=null（不渲染，避免整列噪音） */
export function loadedTag(loaded: boolean | null): { label: string; tag: 'warning' | 'default' } | null {
  if (loaded === false) return { label: t('未被 nginx 加载'), tag: 'warning' }
  if (loaded === null) return { label: t('无法确认是否加载'), tag: 'default' }
  return null
}

/** 列表上方配置加载目录提示（五态按优先级只渲染命中的第一条；PageSpec 4.1，D-22）。
 * fallback=true 时并入手头这条提示的末句，不单独渲染。partial 分支的 reason 为
 * 服务端给出的自然语言原因（W-05），原样拼接呈现。 */
export interface CoverageAlertView {
  level: 'warning' | 'error'
  title: string
  /** 主文案 */
  text: string
  /** 处理方法文案 */
  advice: string
}

export function coverageAlert(
  coverage: SiteCoverage,
  items: ReadonlyArray<Pick<SiteListItem, 'loaded' | 'serverNames'>>
): CoverageAlertView | null {
  const loadedDirs = coverage.dirs.filter((d) => d.loaded).map((d) => d.dir)
  const unloadedDirs = coverage.dirs.filter((d) => !d.loaded).map((d) => d.dir)
  const fallbackNote =
    coverage.fallback && coverage.writableDir !== null
      ? t('；新建站点已按默认顺序选择了目录 {dir}，请核对该目录是否被 nginx 加载', {
          dir: coverage.writableDir
        })
      : ''
  if (coverage.status === 'ok') {
    const unloaded = items.filter((it) => it.loaded === false)
    if (unloaded.length > 0) {
      const names = unloaded.slice(0, 3).map((it) => it.serverNames[0] ?? it.serverNames.join(', '))
      const more = unloaded.length > 3 ? t('等') : ''
      const dirHint =
        loadedDirs.length > 0
          ? t('nginx 当前加载的站点目录：{dirs}。', { dirs: loadedDirs.join(t('、')) })
          : t('nginx 当前没有加载面板管理的站点目录。')
      const migrateHint = t('；单站点独占一个配置文件时，也可在行操作「更多 ▼ › 迁移到已加载目录」一键迁移')
      const unloadHint =
        unloadedDirs.length > 0
          ? t(
              '请在 nginx 配置文件（{conf}）的 http 段加入对 {dirs} 的 include，或把站点配置文件移动到已加载的目录',
              { conf: coverage.mainConf, dirs: unloadedDirs.join(t('、')) }
            ) + migrateHint
          : t('请检查 nginx 配置文件（{conf}）的 include 设置，或把站点配置文件移动到已加载的目录', {
              conf: coverage.mainConf
            }) + migrateHint
      return {
        level: 'warning',
        title: t('有站点的配置文件没有被 nginx 加载'),
        text: t(
          '有 {count} 个站点的配置文件所在目录没有被 nginx 加载，修改后不会生效：{names}{more}（其余在行内标记）{fallback}',
          {
            count: unloaded.length,
            names: names.join(t('、')),
            more,
            fallback: fallbackNote
          }
        ),
        advice: `${dirHint}${unloadHint}`
      }
    }
    if (coverage.writableDir === null) {
      return {
        level: 'error',
        title: t('无法新建站点'),
        text: `${t('nginx 没有加载任何可用于写入站点配置的目录，暂时无法新建站点')}${fallbackNote}`,
        advice: t(
          '请在 {conf} 的 http 段加入一行，例如 include /etc/nginx/conf.d/*.conf;（目录取面板管理的三个目录之一），保存后点刷新',
          { conf: coverage.mainConf }
        )
      }
    }
    return null
  }
  if (coverage.status === 'partial') {
    const reason = coverage.reason !== null && coverage.reason !== '' ? coverage.reason : null
    return {
      level: 'warning',
      title: t('nginx 配置读取不完整'),
      text:
        reason !== null
          ? t('未能完整读取 nginx 的配置引用，加载情况可能不准：{reason}{fallback}', {
              reason,
              fallback: fallbackNote
            })
          : t('未能完整读取 nginx 的配置引用，加载情况可能不准{fallback}', { fallback: fallbackNote }),
      advice: t('请检查 {conf} 中 include 指向的文件是否可读；新建站点将写入：{dir}', {
        conf: coverage.mainConf,
        dir: coverage.writableDir ?? t('（暂未确定）')
      })
    }
  }
  // unknown：主配置不存在或不可读（保守行为——不标记任何站点为未加载，item.loaded=null）
  return {
    level: 'warning',
    title: t('无法读取 nginx 主配置'),
    text: t('无法读取 nginx 主配置（{conf}），无法确认面板管理的目录是否被加载{fallback}', {
      conf: coverage.mainConf,
      fallback: fallbackNote
    }),
    advice: t(
      '新建站点时将按默认顺序（sites-enabled > conf.d > vhost.d）选择目录，请确认该目录已被 nginx 加载；并检查配置文件路径与读取权限'
    )
  }
}

/** otherLoadedDirs 提示（NAlert info 可关闭；独立于五态提示渲染） */
export function otherLoadedDirsNotice(dirs: readonly string[]): { text: string; advice: string } | null {
  if (dirs.length === 0) return null
  return {
    text: t(
      'nginx 还加载了面板管理范围之外的站点配置目录：{dirs}；这些目录中的站点不会出现在面板里',
      { dirs: dirs.join(t('、')) }
    ),
    advice: t('如需在面板中管理，请把站点配置放入面板管理的目录')
  }
}

/** 状态区检测状态 tag 的 tooltip 摘要（主配置路径 + 原因 + 各目录被加载/可放入新配置 + 新建落点） */
export function coverageSummaryLines(c: SiteCoverage): string[] {
  const lines: string[] = [t('主配置：{conf}', { conf: c.mainConf })]
  if (c.reason !== null && c.reason !== '') lines.push(c.reason)
  for (const d of c.dirs) {
    const parts = [
      d.loaded ? t('已被加载') : t('未被加载'),
      d.acceptsNew ? t('可放入新站点配置') : t('不可放入新配置')
    ]
    if (!d.exists) parts.push(t('目录不存在'))
    else if (!d.writable) parts.push(t('不可写'))
    lines.push(t('{dir}（{parts}）', { dir: d.dir, parts: parts.join(t('，')) }))
  }
  if (c.writableDir !== null) lines.push(t('新建站点将写入：{dir}', { dir: c.writableDir }))
  return lines
}

/** 删除强确认输入解锁（PageSpec：去首尾空白、不区分大小写） */
export function removeUnlocked(input: string, primaryDomain: string): boolean {
  return input.trim().toLowerCase() === primaryDomain.trim().toLowerCase()
}

/** 根目录开关禁用原因兜底文案（rootTrashableMessage 缺失时按 reason 映射，PageSpec 4.1） */
export function rootTrashFallbackText(reason: string | null | undefined): string {
  switch (reason) {
    case 'no_root':
      return t('该站点没有网站根目录')
    case 'multiple_roots':
      return t('该站点的各配置块声明的根目录不一致')
    case 'shared_root':
      return t('该目录同时被其他站点使用，不能整体移入回收站')
    case 'protected':
      return t('该目录属于系统目录或面板自身使用的目录，不允许移入回收站')
    case 'symlink':
      return t('该目录本身是一个符号链接，为避免误动其他位置的内容不会移入回收站')
    case 'mount_point':
      return t('该目录是一个挂载点，不允许移入回收站')
    case 'cross_device':
      return t('网站目录与回收站不在同一块磁盘上，无法移入回收站')
    case 'not_directory':
      return t('该路径不是一个目录，无法移入回收站')
    case 'invalid_path':
      return t('网站根目录路径无效，无法移入回收站')
    case 'not_exists':
      return t('网站根目录已不存在，无需处理')
    default:
      return t('网站根目录暂时无法移入回收站')
  }
}

/**
 * 删除成功后 warnings 的常驻提示文案（PageSpec 4.1 结果呈现；duration=0 closable）。
 * root_trash_skipped 正常只出现在 SITE_004 错误响应的 warnings 里、由该分支弹窗主呈现，
 * 走本通用分支时同样给出明确文案；未知 kind 呈现服务端 message 原文（无可呈现内容返回 null）。
 */
export function siteDeleteWarningNotice(kind: string, message: string | null | undefined): string | null {
  switch (kind) {
    case 'root_trash_failed':
      return t('站点已删除，但网站根目录未能移入回收站，仍在原位置。原因：{reason}。可到文件管理中手动处理', {
        reason: message ?? t('（服务端未返回原因）')
      })
    case 'root_not_exists':
      return t('站点已删除；网站根目录已不存在，未做处理')
    case 'root_trash_skipped':
      return t('站点已删除；因 nginx 重载失败，网站根目录未移入回收站，仍在原位置')
    case 'cert_ref_clear_failed':
      return t('证书部署关系记录清理未完成，可到证书页检查')
    default:
      return message !== null && message !== undefined && message !== '' ? message : null
  }
}

/** 安全响应头状态 tag（PageSpec 4.4：panelManaged=false 且 enabled=true 后缀「手工配置」） */
export function securityHeadersState(sh: SiteSecurityHeaders): { label: string; manual: boolean } {
  return sh.enabled
    ? { label: t('已开启'), manual: !sh.panelManaged }
    : { label: t('未开启'), manual: false }
}

/** 安全响应头开关结果 toast（PageSpec 4.4：关闭时 removed 为空且 kept 非空=只有手工头；
 * applied 用于调用方按需呈现本次插入项，本文案未用到） */
export function securityHeadersToast(
  enabled: boolean,
  _applied: readonly string[],
  removed: readonly string[],
  kept: readonly string[]
): string {
  if (!enabled && removed.length === 0 && kept.length > 0) {
    return t('未发现面板添加的响应头，手工编写的已保留')
  }
  return enabled ? t('已开启安全响应头并生效') : t('已关闭安全响应头并生效')
}

/** ---- v0.7.0 增量（D-17 块级切换，PageSpec 4.4 代码对齐补记）：详情抽屉当前块纯函数 ---- */

/**
 * 详情抽屉「当前块」解析：按 siteId 从 blocks[] 取块级子项——顶部启停开关与证书 Card
 * 呈现取此值（块级字段），不用组级聚合字段（enabled=任一块生效、证书=组内最优）。
 * detail 未载入或 blocks[] 暂无该 siteId（切换瞬间 detail 尚为上一块的响应）返回 null。
 */
export function currentBlockOf(detail: SiteDetail | null, siteId: string): SiteBlock | null {
  if (detail === null) return null
  return detail.blocks.find((b) => b.siteId === siteId) ?? null
}

/**
 * 启停写响应回写（PageSpec 4.4 块级切换边界②）：按响应 siteId 落到对应块（响应自带
 * siteId，不依赖发起时的选中态），并重算组级 enabled（聚合口径=任一块生效）。
 * 返回新对象、不修改入参；blocks[] 无该 siteId 时原样返回（抽屉已切到别的站点等）。
 */
export function applyToggleResult(detail: SiteDetail, r: SiteToggleResult): SiteDetail {
  if (!detail.blocks.some((b) => b.siteId === r.siteId)) return detail
  const blocks = detail.blocks.map((b) => (b.siteId === r.siteId ? { ...b, enabled: r.enabled } : b))
  return {
    ...detail,
    blocks,
    enabled: blocks.some((b) => b.enabled === 'enabled') ? 'enabled' : 'disabled'
  }
}

/** ---- v3.5 PHP-FPM pool 与站点 PHP 版本（D-28/D-29）呈现层纯函数 ---- */

/** 读时推导的站点 PHP 摘要：「PHP {version} · pool {pool}」；两者都空返回 ''（非 PHP / 无法推导） */
export function sitePhpText(
  phpVersion: string | null | undefined,
  phpPool: string | null | undefined
): string {
  const version = phpVersion ?? null
  const pool = phpPool ?? null
  if (version !== null && pool !== null) return `PHP ${version} · pool ${pool}`
  if (version !== null) return `PHP ${version}`
  if (pool !== null) return `pool ${pool}`
  return ''
}

/**
 * 列表「PHP」列呈现：有推导值 → 「PHP {version} · pool {pool}」；两者 null 且 siteType=php_fpm
 * → 「自定义」灰 Tag；其余（非 PHP 站点）→ 「—」。
 * 注：site/list 条目未下发 phpCustom 字段，仅能借 siteType 提示面板创建的 PHP 站点自定义形态。
 */
export function siteListPhpCell(
  row: Pick<SiteListItem, 'phpVersion' | 'phpPool' | 'siteType'>
): { label: string; custom: boolean } {
  const text = sitePhpText(row.phpVersion, row.phpPool)
  if (text !== '') return { label: text, custom: false }
  if (row.siteType === 'php_fpm') return { label: t('自定义'), custom: true }
  return { label: '—', custom: false }
}

/** pool 进程管理摘要（列表「进程管理」列）：pm + 关键进程数 */
export function phpPoolPmSummary(
  pool: Pick<
    PhpPoolItem,
    | 'pm'
    | 'pmMaxChildren'
    | 'pmStartServers'
    | 'pmMinSpare'
    | 'pmMaxSpare'
    | 'pmProcessIdleTimeout'
  >
): string {
  const parts: string[] = [pool.pm]
  if (pool.pmMaxChildren !== null && pool.pmMaxChildren !== undefined) {
    parts.push(`max_children ${pool.pmMaxChildren}`)
  }
  if (pool.pm === 'dynamic') {
    if (pool.pmStartServers !== null && pool.pmStartServers !== undefined) {
      parts.push(`start ${pool.pmStartServers}`)
    }
    if (pool.pmMinSpare !== null && pool.pmMinSpare !== undefined) {
      parts.push(`min_spare ${pool.pmMinSpare}`)
    }
    if (pool.pmMaxSpare !== null && pool.pmMaxSpare !== undefined) {
      parts.push(`max_spare ${pool.pmMaxSpare}`)
    }
  }
  if (pool.pm === 'ondemand' && typeof pool.pmProcessIdleTimeout === 'string' && pool.pmProcessIdleTimeout !== '') {
    parts.push(`idle_timeout ${pool.pmProcessIdleTimeout}`)
  }
  return parts.join(' · ')
}

/** pool 引用站点文案：站点域名清单；nonSite=面板自有配置块 */
export function phpPoolReferenceLabel(ref: PhpPoolReference): string {
  if (ref.nonSite) return t('面板自有配置块')
  return ref.serverNames.length > 0 ? ref.serverNames.join(t('、')) : ref.siteId
}

/** phpPoolsList 版本排序：默认版本置顶，其余按版本号升序（版本切换器 / 选项共用） */
export function sortPhpVersions<T extends { version: string; default: boolean }>(list: readonly T[]): T[] {
  return [...list].sort((a, b) => {
    if (a.default && !b.default) return -1
    if (!a.default && b.default) return 1
    return a.version.localeCompare(b.version, undefined, { numeric: true })
  })
}

/** ---- v3.6（v0.8.1 B3）：TLS 与 OCSP / 多 Web 服务器 / 配置迁移 / 证书导出 ---- */

/** POST /sites/site/tls 请求体（protocols 恒提交；cipherPreset 按需；ocspStapling 恒提交） */
export interface SiteTlsRequest {
  siteId: string
  protocols: TlsProtocol[]
  cipherPreset?: TlsCipherPreset
  cipherString?: string
  ocspStapling: boolean
}

/** POST /sites/site/tls 成功 data */
export interface SiteTlsResult {
  siteId: string
  tls: TlsState
}

/** 迁移映射项（聚合组内各块旧→新 siteId） */
export interface SiteMigrateMapping {
  oldSiteId: string
  newSiteId: string
}

/** POST /sites/site/migrate-config 成功 data */
export interface SiteMigrateConfigResult {
  oldSiteId: string
  newSiteId: string
  mappings: SiteMigrateMapping[]
  fromFile: string
  toFile: string
  targetDir: string
  backupFile: string
  reloaded: boolean
  warnings: Array<{ kind: string; message: string }>
}

/** 后端默认能力矩阵（WEB_SERVER_CAPS：nginx 全 true；Apache/Caddy 仅面板片段能力） */
const ALL_CAPS: readonly string[] = [
  'create',
  'static',
  'reverse_proxy',
  'php_fpm',
  'enable_disable',
  'proxy_update',
  'cert_deploy',
  'delete',
  'source_edit',
  'basic_edit',
  'log_tail',
  'security_headers',
  'tls',
  'ocsp',
  'migrate',
  'reload'
]

export function defaultCapabilities(ws: WebServer): WebServerCapabilities {
  const caps: WebServerCapabilities = {}
  const fragmentOnly: ReadonlySet<string> = new Set([
    'create',
    'static',
    'reverse_proxy',
    'enable_disable',
    'proxy_update',
    'cert_deploy',
    'delete',
    'reload'
  ])
  for (const key of ALL_CAPS) {
    caps[key] = ws === 'nginx' ? true : fragmentOnly.has(key)
  }
  return caps
}

export function normalizeWebServer(v: unknown): WebServer {
  return v === 'apache' || v === 'caddy' ? v : 'nginx'
}

/** 站点所属 Web 服务器（并行期缺省按 nginx 归一） */
export function siteWebServerOf(row: { webServer?: WebServer | null }): WebServer {
  return normalizeWebServer(row.webServer)
}

/** 并行期（旧后端未下发 webServers）兜底：按 nginxAvailable 推导三项探测结果 */
export function webServersOrFallback(
  webServers: readonly WebServerStatus[] | null | undefined,
  nginxAvailable: boolean
): WebServerStatus[] {
  if (webServers !== undefined && webServers !== null && webServers.length > 0) {
    return [...webServers]
  }
  const types: WebServer[] = ['nginx', 'apache', 'caddy']
  return types.map((type) => {
    const available = type === 'nginx' ? nginxAvailable : false
    return {
      type,
      available,
      reason: available ? null : 'binary_missing',
      version: null,
      configRoot: null,
      capabilities: defaultCapabilities(type)
    }
  })
}

export function webServerStatusOf(
  webServers: readonly WebServerStatus[],
  type: WebServer
): WebServerStatus | null {
  return webServers.find((w) => w.type === type) ?? null
}

/** 后端能力矩阵（以服务端下发为准；缺失回退默认矩阵） */
export function webServerCapabilities(
  webServers: readonly WebServerStatus[],
  type: WebServer
): WebServerCapabilities {
  const st = webServerStatusOf(webServers, type)
  if (st !== null && st.capabilities !== undefined && st.capabilities !== null) {
    return st.capabilities
  }
  return defaultCapabilities(type)
}

export function hasCapability(caps: WebServerCapabilities, key: string): boolean {
  return caps[key] === true
}

/** 不可用原因映射（PageSpec 4.1 后端探测摘要 / 新建弹窗禁用 tooltip；未知原样） */
export function webServerReasonText(reason: string | null | undefined): string {
  switch (reason) {
    case null:
    case undefined:
    case '':
      return ''
    case 'binary_missing':
      return t('未找到可执行文件')
    case 'config_root_missing':
      return t('配置目录不存在')
    case 'fragment_dir_not_included':
      return t('主配置未包含面板片段目录')
    default:
      return reason
  }
}

/** 全部后端不可用（空态三态之一） */
export function allBackendsUnavailable(
  webServers: readonly WebServerStatus[],
  nginxAvailable: boolean
): boolean {
  const list = webServersOrFallback(webServers, nginxAvailable)
  return list.every((w) => !w.available)
}

/** nginx 不可用但 Apache/Caddy 至少一个可用（不渲染整页空态，顶部 info 提示条） */
export function nginxUnavailableOthersAvailable(
  webServers: readonly WebServerStatus[],
  nginxAvailable: boolean
): boolean {
  const list = webServersOrFallback(webServers, nginxAvailable)
  const nginx = list.find((w) => w.type === 'nginx')
  const nginxOn = nginx?.available ?? nginxAvailable
  if (nginxOn) return false
  return list.some((w) => w.type !== 'nginx' && w.available)
}

/** 后端探测摘要行（tooltip）：可用 `{version} · 配置根 {configRoot}`；不可用给原因与处置提示 */
export function webServerStatusTooltip(status: WebServerStatus): string {
  if (status.available) {
    const version = status.version !== null && status.version !== '' ? status.version : t('版本未知')
    const root = status.configRoot !== null && status.configRoot !== '' ? status.configRoot : t('（未探测到）')
    return t('{version} · 配置根 {root}', { version, root })
  }
  const reason = webServerReasonText(status.reason)
  const hint =
    status.type === 'nginx'
      ? t('请检查 nginx 是否已安装及 sites.nginx_bin 的配置')
      : t('请检查 sites.apache_bin / sites.caddy_bin 配置或安装对应服务')
  return t('原因：{reason}。{hint}', {
    reason: reason !== '' ? reason : t('未知'),
    hint
  })
}
