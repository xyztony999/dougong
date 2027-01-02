/**
 * panel-core 业务类型 —— 与 api-panel-core.md 请求/响应字段逐字对齐（F02）。
 * detail 九分组结构 = api 4.1.4 GET /panel/config/detail data（v2.0 +bindDomain 组，
 * v3.0 session 组扩为可编辑 + 新增 rateLimit 组——D-P23/D-P24/D-P25；
 * v3.4 https 组 +bootMode/restartPending——A-P3「配置即时保存、监听随重启生效」的
 * 待重启派生标识，D-P26/F6）；
 * update 为部分字段集语义（api 4.1.4：仅提交本 Card 字段；session 字段经独立接口 update-session）。
 * v3.4 面板证书生命周期（D-P26）：cert/status +bindDomain 与 cert.{domainMismatch, certDomains}、
 * +cert/deploy 与 cert/detach 两接口及其呈现纯函数（Gate 1 W-08：domainMismatch/certDomains
 * 只由 cert/status 下发，detail 不带——页面一律从 cert/status 取数）。
 */
import { t, translatedRecord } from '@/i18n'
import type {
  ConfigEffectMode,
  HttpsMode,
  ListenScope,
  PanelCertSource,
  PanelCertStatus
} from './enums'

/** 错误码标识（api 3.4；PANEL_001~PANEL_025，AUTH_* 复用 account-auth 码族；v2.0 +PANEL_007~011、v3.0 +PANEL_013/014、v3.4 +PANEL_015、v3.8 +PANEL_016~025〔在线更新〕） */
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
  | 'PANEL_015'
  | 'PANEL_016'
  | 'PANEL_017'
  | 'PANEL_018'
  | 'PANEL_019'
  | 'PANEL_020'
  | 'PANEL_021'
  | 'PANEL_022'
  | 'PANEL_023'
  | 'PANEL_024'
  | 'PANEL_025'

/**
 * 拦截器统一提示文案（PageSpec 第 1 节错误处理行文案逐字）。
 * PANEL_009/010/011 不在此列——需 data.reason/notAfter/currentStatus 联动文案，
 * 由面板证书 Card 页面级处理（PageSpec 5.1 Card 5），避免拦截器无数据双提示。
 * PANEL_015 同样不在此列——固定两态文案（域名不符 / 证书不可用）由安装入口按
 * 发起时所选行判态后内联呈现（panelCertDeployDeniedText，Gate 1 W-07 订正）。
 * PANEL_016~025（在线更新）亦不在此列——由更新 Card / 确认框页面级分流（PANEL_017/023 须重拉状态、
 * PANEL_021/024/025 须附 data 逐项呈现），文案见 PANEL_UPDATE_ERROR_TEXT。
 */
export const PANEL_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  PANEL_001: '监听范围为自定义时必须填写合法的监听地址',
  PANEL_002: '证书解析失败或与私钥不配对，请检查 PEM 内容',
  PANEL_003: '请先导入证书与私钥',
  PANEL_004: '更新检查未开启',
  PANEL_005: '版本源不可达，可稍后手动重试',
  PANEL_006: '所选语言暂不支持',
  PANEL_007: '请先绑定域名再申请证书',
  PANEL_008: 'nginx 不可用或 80 端口未监听（无法完成 HTTP-01 验证）'
})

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
  /** v3.4（A-P3/D-P26-F6）：进程启动时读取的 https_mode——TLS/明文监听形态据此决定，随重启生效 */
  bootMode: HttpsMode
  /** v3.4：当前配置 mode ≠ 启动时 bootMode（改模式后未重启期间 true；派生展示态不落库，重启后自动消失） */
  restartPending: boolean
  cert: PanelCertSummary | null
  effectMode: ConfigEffectMode
}

export interface PanelUpdateCheckConfig {
  enabled: boolean
  effectMode: ConfigEffectMode
}

/**
 * 在线更新开关组（v3.8 新增，api D-P29 / I-P11：panel_config.online_update 只读呈现，默认关；
 * 修改经 config/update 的 onlineUpdate 字段；与 GET /panel/update/status 的 onlineUpdate.enabled 同值）。
 */
export interface PanelOnlineUpdateConfig {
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
  /** v3.8 新增组（D-P29）；旧版后端不下发时为 undefined——页面按「未开启」处理 */
  onlineUpdate?: PanelOnlineUpdateConfig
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
  /** v3.8 新增：在线更新开关（0/1；携带即整体替换，审计 panel_config_changed field=onlineUpdate） */
  onlineUpdate?: boolean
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

/** 证书行（cert=null 即未配置证书）；status 读时惰性推算——source≠acme 时为 null（自签/导入无续期语义）；lastError=renew_failed 落库态（首次申请失败无行不落库，D-P13）。
 * v3.4（D-P26/F1）：domainMismatch=证书 SAN 不包含当前 bind_domain（无绑定域名视为相符，cert=null 恒 false）；
 * certDomains=证书 SAN 全集（解析自 cert_pem；cert=null 时空数组）——只由 cert/status 下发（Gate 1 W-08） */
export interface PanelCertStatusItem {
  source: PanelCertSource
  status: PanelCertStatus | null
  issuer: string | null
  notBefore: string | null
  notAfter: string | null
  lastError: string | null
  domainMismatch: boolean
  certDomains: string[]
}

/** ACME 概要。challenge 默认 http_01；dns_01 时带已选凭据 id，不带密钥。 */
export interface PanelCertAcmeSummary {
  domain: string | null
  challenge: 'http_01' | 'dns_01'
  autoRenew: boolean
  dnsCredentialId?: number
}

export interface PanelCertStatusData {
  cert: PanelCertStatusItem | null
  acme: PanelCertAcmeSummary
  /** v3.4：panel_config.bind_domain 当前值（与 acme.domain 同值，恒下发便于消费方单次取全） */
  bindDomain: string | null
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

/** ---- POST /panel/cert/deploy（v3.4 新增，D-P26/F3：证书表已有证书安装到面板，admin） ---- */

/** certId = site-mgmt 证书表行 id（证书页「安装到面板」或设置页「安装已有证书」触发） */
export interface PanelCertDeployReq {
  certId: number
}

/** panel_cert 整行替换 + https_mode 联动（acme→acme / imported→imported） */
export interface PanelCertDeployData {
  cert: PanelCertSummary
  httpsMode: HttpsMode
  /** 联动后 https_mode ≠ 启动时模式（A-P3：HTTPS 关闭状态下安装不会立即开启 TLS 监听，需重启生效） */
  restartRequired: boolean
}

/** ---- POST /panel/cert/detach（v3.4 新增，D-P26/F4：解除面板证书——删 panel_cert 行 + https_mode 一律置 off 不降自签；证书表行不动） ---- */

export interface PanelCertDetachData {
  httpsMode: 'off'
  /** off ≠ 启动时模式（重启前 TLS 监听若在跑则继续按启动时方式提供服务） */
  restartRequired: boolean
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

/** ---- GET /panel/menu-prefs/get · POST /panel/menu-prefs/update（v3.11 新增，D-P35/D-P36） ---- */

/** 永不可隐藏的菜单 Key（面板设置固定显示；api 3.4 MENU_PREFS_PROTECTED_KEY） */
export const MENU_PREFS_PROTECTED_KEY = 'panel-settings'

/** 账号侧栏菜单显示偏好视图（读取与保存响应同形） */
export interface MenuPrefsData {
  /** 隐藏的菜单 Key（去重、字典序；可能含当前账号暂不可见的已登记 Key——权限变化保留偏好） */
  hidden: string[]
  /** 是否存在合法账号偏好记录（false=未设置/损坏，按空数组「全部显示」回落） */
  explicit: boolean
}

/** 保存请求：普通保存传 hidden（仅当前账号可见菜单 Key）；「显示全部」传 clearAll: true */
export interface MenuPrefsUpdateReq {
  /** 期望隐藏的菜单 Key 列表（普通保存必填；clearAll=true 时须缺省或为空数组） */
  hidden?: string[]
  /** true=清空本账号全部隐藏项（含暂不可见的已存项） */
  clearAll?: boolean
}

/** ---- GET /panel/system/version（FR-03：构建 ldflags 注入） ---- */

export interface PanelVersionData {
  version: string
  gitCommit: string
  buildTime: string
  /** v3.5 additive：运行环境（关于页「运行环境」卡）；startedAt=进程启动时刻 RFC3339 */
  goVersion: string
  os: string
  arch: string
  startedAt: string
}

/** ---- POST /panel/system/update-check（过程数据不落库，D-P09；v3.12 additive 发布说明/发布链接，D-P37） ---- */

export interface UpdateCheckResultData {
  currentVersion: string
  latestVersion: string | null
  updateAvailable: boolean
  checkedAt: string
  /** v3.8 additive（D-P34）：=updateAvailable 且 online_update=1——页面据此出现「下载并校验」入口 */
  canDownload?: boolean
  /** v3.12 additive（D-P37）：发布说明纯文本（空/缺失 → null；不落库；弹窗按不可信纯文本渲染） */
  releaseNotes?: string | null
  /** v3.12 additive（D-P37）：发布说明是否因超长被截断（true 时前端标注截断提示） */
  releaseNotesTruncated?: boolean
  /** v3.12 additive（D-P37）：发布链接（仅 https 绝对 URL，否则 null；null 时不显示「在 GitHub 查看」） */
  releaseUrl?: string | null
}

/**
 * 发布链接白名单（v3.12 D-P37 / 前端契约 v1.1 §11.7）：仅接受 https:// 绝对 URL。
 * 服务端已校验（scheme=https 且 host 非空、≤2048 字符），前端渲染外链前再防御一层；
 * 不合法 / 空 → null（不渲染「在 GitHub 查看」）。
 */
export function releaseLinkAvailable(url: string | null | undefined): string | null {
  if (typeof url !== 'string') return null
  const trimmed = url.trim()
  if (!trimmed.startsWith('https://') || trimmed.length <= 'https://'.length) return null
  if (/\s/.test(trimmed)) return null
  return trimmed
}

/** ---- 在线更新（v3.8 新增，api D-P29~D-P34；PageSpec panel-core v1.14 Card 8） ---- */

/** panel_update_state：一次性异步任务的进度标注（读时派生、不落库；面板重启后回到 idle） */
export type PanelUpdateState = 'idle' | 'downloading' | 'verifying' | 'ready' | 'installing' | 'failed'

/** 失败发生的阶段（status.error.stage） */
export type PanelUpdateErrorStage =
  | 'download'
  | 'sha256'
  | 'sigstore'
  | 'package'
  | 'executable'
  | 'rollback_safe'
  | 'install'
  | 'guard'

/** 环境预检四项（与 install 的 PANEL_021 判定同源；下载不要求通过） */
export type PanelUpdateEnvKey = 'linux' | 'systemd' | 'writable' | 'binaryPath'

export interface PanelUpdateMigration {
  id: string
  kind: string
}

/** 五项校验结论（sha256 / Sigstore / 包结构 / 可运行检查 / 回滚安全） */
export interface PanelUpdateStagedChecks {
  sha256: boolean
  sigstore: boolean
  package: boolean
  executable: boolean
  rollbackSafe: boolean
}

export interface PanelUpdateStaged {
  version: string
  sizeBytes: number
  sha256: string
  verifiedAt: string
  checks: PanelUpdateStagedChecks
}

export interface PanelUpdateProgress {
  receivedBytes: number
  /** null=总大小未知（不确定进度） */
  totalBytes: number | null
}

/** 仅 failed 时非空；code 为 PANEL_019 / PANEL_020 / PANEL_025 之一，reason 为可直接展示的中文说明 */
export interface PanelUpdateError {
  stage: PanelUpdateErrorStage
  code: string
  reason: string
}

export interface PanelUpdateEnvItem {
  key: PanelUpdateEnvKey
  ok: boolean
  reason: string | null
}

export interface PanelUpdateEnvCheck {
  supported: boolean
  items: PanelUpdateEnvItem[]
}

/** previous=null 表示无上一版文件；available=false 表示已在自动回滚中用掉 */
export interface PanelUpdatePrevious {
  version: string
  available: boolean
  reason: string | null
}

/** 配置文件 update.* 的生效值只读透传（downloadBaseUrl 空串=使用 release 资产下载地址） */
export interface PanelUpdateSource {
  apiBaseUrl: string
  downloadBaseUrl: string
}

/** 最近一次更新结果（读自 update/result.json；无记录为 null） */
export interface PanelUpdateLastResult {
  outcome: 'success' | 'rolled_back' | 'failed'
  fromVersion: string
  toVersion: string
  at: string
  reason: string | null
}

/** GET /panel/update/status 响应（POST /panel/update/download 受理响应同构，此刻 state=downloading） */
export interface PanelUpdateStatusData {
  onlineUpdate: PanelOnlineUpdateConfig
  currentVersion: string
  state: PanelUpdateState
  progress: PanelUpdateProgress | null
  error: PanelUpdateError | null
  /** 仅 error.code=PANEL_025 时非空——被判为非纯新增的迁移清单 */
  migrations: PanelUpdateMigration[] | null
  /** ready 时必有；failed 且原因为 PANEL_025 时保留供查看；其余 failed 为 null */
  staged: PanelUpdateStaged | null
  previous: PanelUpdatePrevious | null
  envCheck: PanelUpdateEnvCheck
  source: PanelUpdateSource
  lastResult: PanelUpdateLastResult | null
}

/** POST /panel/update/install、/panel/update/rollback 请求体（强确认输入版本号） */
export interface PanelUpdateConfirmReq {
  version: string
}

/** install / rollback 成功响应（守护在宽限期 5s 后重启面板） */
export interface PanelUpdateActionResult {
  state: 'installing'
  fromVersion: string
  toVersion: string
  restartExpected: boolean
}

/**
 * 在线更新错误文案（PageSpec panel-core 第 1 节 v1.14 新增码；页面级分流——不入拦截器 PANEL_ERROR_TEXT，
 * 因 PANEL_017/023 须重拉状态、PANEL_021/024/025 须附 data 逐项呈现）。PANEL_019/020 为异步任务失败态，
 * 正常经 status.error.reason 呈现，此处仅作 reason 缺失时的兜底。
 */
export const PANEL_UPDATE_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  PANEL_016: '面板内在线更新未开启，请先在面板设置中开启',
  PANEL_017: '已有更新任务正在进行，请等待其结束',
  PANEL_018: '没有已校验通过的版本，请先下载并校验',
  PANEL_019: '安装包校验未通过',
  PANEL_020: '安装包下载失败',
  PANEL_021: '当前运行环境不支持在面板内安装',
  PANEL_022: '输入的版本号不一致，请核对后重新输入',
  PANEL_023: '没有可回退的版本',
  PANEL_024: '面板程序替换失败，已恢复原状，面板继续以当前版本运行',
  PANEL_025: '该版本的数据库变更不能在面板内回退，请在服务器终端执行安装脚本升级'
})

/** 版本号归一（强确认比对口径，api D-P32：忽略首尾空白与前导 v） */
export function normalizeVersionInput(input: string): string {
  return input.trim().replace(/^[vV]/, '')
}

/** 强确认输入是否与目标版本一致（输入与目标均归一后比对；空输入不匹配） */
export function versionInputMatches(input: string, expected: string | null | undefined): boolean {
  if (expected === null || expected === undefined) return false
  const normalized = normalizeVersionInput(input)
  return normalized !== '' && normalized === normalizeVersionInput(expected)
}

/** 任务进行中（downloading / verifying / installing）：期间再次发起一律 PANEL_017，Card 每 2s 轮询 */
export function updateTaskActive(state: PanelUpdateState | undefined): boolean {
  return state === 'downloading' || state === 'verifying' || state === 'installing'
}

/** 「下载并校验」可用：无进行中任务（idle / failed 可发起，ready 可重新下载）；不要求环境预检通过 */
export function updateCanDownload(state: PanelUpdateState | undefined): boolean {
  return state === 'idle' || state === 'failed' || state === 'ready'
}

function allChecksPass(checks: PanelUpdateStagedChecks | null | undefined): boolean {
  if (checks === null || checks === undefined) return false
  return (
    checks.sha256 === true &&
    checks.sigstore === true &&
    checks.package === true &&
    checks.executable === true &&
    checks.rollbackSafe === true
  )
}

/** 「安装并重启」可用：state=ready 且暂存五项结论全为 true 且环境预检通过（PANEL_021 前端预判，服务端为权威） */
export function updateInstallable(status: PanelUpdateStatusData | null | undefined): boolean {
  if (status === null || status === undefined) return false
  return status.state === 'ready' && status.staged !== null && allChecksPass(status.staged?.checks) && status.envCheck?.supported === true
}

/** 「回退到上一版」可用：上一版存在且可用、无进行中任务（idle / failed）、环境预检通过 */
export function updateCanRollback(status: PanelUpdateStatusData | null | undefined): boolean {
  if (status === null || status === undefined) return false
  return (
    status.previous?.available === true &&
    (status.state === 'idle' || status.state === 'failed') &&
    status.envCheck?.supported === true
  )
}

/**
 * v1.16 登录后新版本提醒跳转自动下载判定（PageSpec 5.1「登录后新版本提醒跳转自动下载」表；
 * 前端契约 v1.1 §11.8）：true = 设置页更新卡在消费 pendingUpdateAutoDownload 后自动调用
 * updateDownload 一次。判定顺序：① 在线更新开关未开启（status 或 configDetail 非 true）→ false；
 * ② 已有进行中任务（downloading / verifying / installing）或已有已就绪暂存版本（staged !== null）→ false；
 * ③ 否则 true。
 */
export function updateAutoDownloadAllowed(
  status: PanelUpdateStatusData | null | undefined,
  configOnlineEnabled: boolean | undefined
): boolean {
  if (status === null || status === undefined) return false
  if (status.onlineUpdate?.enabled !== true || configOnlineEnabled !== true) return false
  if (updateTaskActive(status.state)) return false
  if (status.staged !== null && status.staged !== undefined) return false
  return true
}

/** 任务失败态文案：优先取 status.error.reason；缺失时按 code 取固定文案（PANEL_019/020/025），再退「更新失败」 */
export function updateFailureText(status: PanelUpdateStatusData | null | undefined): string | null {
  if (status === null || status === undefined || status.state !== 'failed') return null
  const error = status.error
  if (error !== null && error !== undefined && typeof error.reason === 'string' && error.reason !== '') {
    return error.reason
  }
  const code = typeof error?.code === 'string' ? error.code : ''
  return PANEL_UPDATE_ERROR_TEXT[code] ?? t('更新失败')
}

/** 「上一版」行文案（PageSpec Card 8 在线更新区） */
export function updatePreviousText(previous: PanelUpdatePrevious | null | undefined): string {
  if (previous === null || previous === undefined) return t('没有上一版')
  if (previous.available !== true) return t('上一版 {version}（已用掉，不可再回退）', { version: previous.version })
  return t('上一版 {version}，可回退', { version: previous.version })
}

/** 「更新来源」下载地址文案（downloadBaseUrl 为空 → 发布页默认地址） */
export function updateDownloadSourceText(downloadBaseUrl: string | null | undefined): string {
  return typeof downloadBaseUrl === 'string' && downloadBaseUrl !== '' ? downloadBaseUrl : t('发布页默认地址')
}

/** 环境预检四项的显示名（固定顺序同接口 items；未知 key 回落原值） */
export function updateEnvItemLabel(key: string): string {
  switch (key) {
    case 'linux':
      return t('Linux')
    case 'systemd':
      return t('面板服务由 systemd 托管')
    case 'writable':
      return t('安装位置可写')
    case 'binaryPath':
      return t('面板程序路径可定位')
    default:
      return key
  }
}

/** 环境预检不满足项文案清单（PANEL_021：确认框内逐项展示 ok=false 的 reason） */
export function updateEnvProblems(
  envCheck: PanelUpdateEnvCheck | null | undefined
): Array<{ key: string; label: string; reason: string | null }> {
  if (envCheck === null || envCheck === undefined || !Array.isArray(envCheck.items)) return []
  return envCheck.items
    .filter((item) => item !== null && typeof item === 'object' && item.ok !== true)
    .map((item) => ({ key: item.key, label: updateEnvItemLabel(item.key), reason: item.reason ?? null }))
}

/** 五项校验结论显示名 */
export function updateCheckLabel(check: keyof PanelUpdateStagedChecks): string {
  switch (check) {
    case 'sha256':
      return t('SHA-256 校验')
    case 'sigstore':
      return t('签名验证')
    case 'package':
      return t('包结构')
    case 'executable':
      return t('可运行检查')
    case 'rollbackSafe':
      return t('数据库变更可回退')
  }
}

/** 非纯新增迁移清单文案（PANEL_025：「编号（类型）」逐条） */
export function updateMigrationsText(
  migrations: ReadonlyArray<PanelUpdateMigration> | null | undefined
): string[] {
  if (migrations === null || migrations === undefined) return []
  return migrations.map((m) => (m.kind !== '' ? `${m.id}（${m.kind}）` : m.id))
}

/** PANEL_021 / PANEL_024 / PANEL_023 的 data.reason 收窄（非法缺失时 null） */
export function panelDataReason(data: unknown): string | null {
  if (typeof data !== 'object' || data === null) return null
  const v = (data as { reason?: unknown }).reason
  return typeof v === 'string' && v !== '' ? v : null
}

/** PANEL_025 响应 data.migrations[] 收窄（install 对不可回退暂存版本的同步拒绝；非法缺失为空数组） */
export function panelDataMigrations(data: unknown): PanelUpdateMigration[] {
  if (typeof data !== 'object' || data === null) return []
  const list = (data as { migrations?: unknown }).migrations
  if (!Array.isArray(list)) return []
  return list
    .filter(
      (m): m is PanelUpdateMigration =>
        typeof m === 'object' && m !== null && typeof (m as { id?: unknown }).id === 'string'
    )
    .map((m) => ({ id: m.id, kind: typeof m.kind === 'string' ? m.kind : '' }))
}

/** PANEL_021 响应 data.items[] 中 ok=false 的环境条件（确认框内逐项展示） */
export function panelDataEnvProblems(
  data: unknown
): Array<{ key: string; label: string; reason: string | null }> {
  if (typeof data !== 'object' || data === null) return []
  const items = (data as { items?: unknown }).items
  if (!Array.isArray(items)) return []
  return items
    .filter((it) => typeof it === 'object' && it !== null && (it as { ok?: unknown }).ok !== true)
    .map((it) => {
      const key = (it as { key?: unknown }).key
      const reason = (it as { reason?: unknown }).reason
      return {
        key: typeof key === 'string' ? key : '',
        label: typeof key === 'string' ? updateEnvItemLabel(key) : '',
        reason: typeof reason === 'string' && reason !== '' ? reason : null
      }
    })
}

/** 「最近一次结果」文案（PageSpec Card 8；null →「尚无更新记录」） */
export function updateLastResultText(
  lastResult: PanelUpdateLastResult | null | undefined,
  formatTime: (iso: string) => string
): { tone: 'success' | 'warning' | 'error' | 'default'; text: string } {
  if (lastResult === null || lastResult === undefined) return { tone: 'default', text: t('尚无更新记录') }
  const at = formatTime(lastResult.at)
  switch (lastResult.outcome) {
    case 'success':
      return { tone: 'success', text: t('{at} 已更新到 {toVersion}', { at, toVersion: lastResult.toVersion }) }
    case 'rolled_back':
      return {
        tone: 'warning',
        text: t('{at} 更新到 {toVersion} 后未能启动，已自动回退到 {fromVersion}', {
          at,
          toVersion: lastResult.toVersion,
          fromVersion: lastResult.fromVersion
        })
      }
    default:
      return {
        tone: 'error',
        text: t('{at} 更新到 {toVersion} 后未能启动，自动回退也未成功：{reason}。请在服务器终端重新运行安装脚本', {
          at,
          toVersion: lastResult.toVersion,
          reason: lastResult.reason ?? ''
        })
      }
  }
}

/** 关于页「更新状态」行文案（仅 rolled_back / failed 呈现；success / null → null） */
export function aboutUpdateStatusText(
  lastResult: PanelUpdateLastResult | null | undefined
): { tone: 'warning' | 'error'; text: string } | null {
  if (lastResult === null || lastResult === undefined) return null
  if (lastResult.outcome === 'rolled_back') {
    return {
      tone: 'warning',
      text: t('上次更新到 {toVersion} 未能启动，已自动回退到 {fromVersion}', {
        toVersion: lastResult.toVersion,
        fromVersion: lastResult.fromVersion
      })
    }
  }
  if (lastResult.outcome === 'failed') {
    return { tone: 'error', text: t('上次更新失败：{reason}', { reason: lastResult.reason ?? '' }) }
  }
  return null
}

/**
 * 重启等待探测结论（PageSpec Card 8 重启等待遮罩）：恢复后版本等于目标 → 'done'（整页刷新）；
 * 版本未变 → 按 lastResult 分流：rolled_back → 'rolled_back'、failed → 'failed'、其余（含 null / success
 * 但版本未变，例如守护尚未重启或另一浏览器会话发起了别的任务）→ 'waiting'（继续探测直至超时）。
 */
export function restartProbeOutcome(
  probedVersion: string | null,
  targetVersion: string | null,
  lastResult: PanelUpdateLastResult | null | undefined
): 'done' | 'rolled_back' | 'failed' | 'waiting' {
  if (probedVersion !== null && versionInputMatches(probedVersion, targetVersion)) return 'done'
  if (lastResult === null || lastResult === undefined) return 'waiting'
  if (lastResult.outcome === 'rolled_back' && versionInputMatches(lastResult.toVersion, targetVersion)) {
    return 'rolled_back'
  }
  if (lastResult.outcome === 'failed' && versionInputMatches(lastResult.toVersion, targetVersion)) {
    return 'failed'
  }
  return 'waiting'
}

/** ---- 会话时长呈现与预检纯函数（v3.0 Card 7，api D-P23；逻辑入 types 供 vitest 覆盖） ---- */

/** update-session 两项时长的允许范围（api 3.4 SESSION_TIMEOUT_MIN/MAX 同值：60s..30d） */
export const SESSION_TIMEOUT_MIN = 60
export const SESSION_TIMEOUT_MAX = 2_592_000

/** 单位选项（PageSpec Card 7：分钟 / 小时 / 天；提交值 = 数值 × 单位秒数） */
export const SESSION_UNIT_MINUTE = 60
export const SESSION_UNIT_HOUR = 3600
export const SESSION_UNIT_DAY = 86_400
const SESSION_UNIT_LABELS = translatedRecord({
  minute: '分钟',
  hour: '小时',
  day: '天'
})

export const SESSION_UNIT_OPTIONS: ReadonlyArray<{ label: string; value: number }> = [
  {
    get label(): string {
      return SESSION_UNIT_LABELS.minute
    },
    value: SESSION_UNIT_MINUTE
  },
  {
    get label(): string {
      return SESSION_UNIT_LABELS.hour
    },
    value: SESSION_UNIT_HOUR
  },
  {
    get label(): string {
      return SESSION_UNIT_LABELS.day
    },
    value: SESSION_UNIT_DAY
  }
]

/** 秒数 → 人类可读（PageSpec 换算规则：整天→「N 天」、整小时→「N 小时」、整分→「N 分钟」、
 * 否则「N 分 M 秒」；不足一分钟退化为秒级，避免「0 分 30 秒」） */
export function formatSessionTimeout(seconds: number | null | undefined): string {
  if (seconds === null || seconds === undefined) return '—'
  const total = Math.max(0, Math.floor(seconds))
  if (total > 0 && total % SESSION_UNIT_DAY === 0) {
    const days = total / SESSION_UNIT_DAY
    return days === 1 ? t('1 天') : t('{count} 天', { count: days })
  }
  if (total > 0 && total % SESSION_UNIT_HOUR === 0) {
    const hours = total / SESSION_UNIT_HOUR
    return hours === 1 ? t('1 小时') : t('{count} 小时', { count: hours })
  }
  if (total > 0 && total % SESSION_UNIT_MINUTE === 0) {
    const minutes = total / SESSION_UNIT_MINUTE
    return minutes === 1 ? t('1 分钟') : t('{count} 分钟', { count: minutes })
  }
  if (total < SESSION_UNIT_MINUTE) {
    return total === 1 ? t('1 秒') : t('{count} 秒', { count: total })
  }
  return t('{mins} 分 {secs} 秒', {
    mins: Math.floor(total / SESSION_UNIT_MINUTE),
    secs: total % SESSION_UNIT_MINUTE
  })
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

function singleFieldHint(seconds: number | null): string | null {
  if (seconds === null) return t('请先填写时长')
  if (!Number.isFinite(seconds) || !Number.isInteger(seconds) || seconds <= 0) return t('须为正整数')
  if (seconds < SESSION_TIMEOUT_MIN || seconds > SESSION_TIMEOUT_MAX) {
    return t('范围为 1 分钟到 30 天')
  }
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
    crossHint = t('空闲超时时长不能大于绝对过期时长')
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
  if (pending === null) return { kind: 'info', text: t('会话时长未变化') }
  return { kind: 'success', text: t('已保存，重启服务后生效（变更已记入审计）') }
}

/**
 * 保存失败 → Card 7 页面级 NAlert 文案（PageSpec 第 1 节错误处理行）：
 * PANEL_013 环境变量锁定态固定文案；PANEL_014 附 data.reason；AUTH_012 由拦截器统一
 * 逐字段提示（返回 null 不重复）；其余码/network 亦返回 null（拦截器已提示）。
 */
export function sessionSaveErrorText(err: { code?: unknown; data?: unknown }): string | null {
  if (typeof err.code !== 'string') return null
  if (err.code === 'PANEL_013') {
    return t('会话时长由服务启动环境变量指定，无法在页面修改；请在服务环境中修改后重启面板')
  }
  if (err.code === 'PANEL_014') {
    const reason = reasonTextOf(err.data)
    return reason !== null
      ? t('配置文件写入失败：{reason}', { reason })
      : t('配置文件写入失败，请稍后重试')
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
  return hasLoopback ? [t('本机回环地址（默认）'), ...rest] : rest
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
  if (seconds <= 0) return t('请求过于频繁，请稍后再试')
  return t('请求过于频繁，请 {seconds} 秒后再试', { seconds })
}

/** ---- 面板证书生命周期呈现纯函数（v3.4 D-P26，设置页 Card 4/5 与网站管理证书页共用） ---- */

/** 「面板访问证书」卡的来源文案（PageSpec site-mgmt 4.2：ACME 证书 / 手动导入 / 自签生成） */
export const PANEL_CERT_SOURCE_TEXT: Readonly<Record<PanelCertSource, string>> = translatedRecord({
  self_signed: '自签生成',
  imported: '手动导入',
  acme: 'ACME 证书'
})

/** 证书覆盖域名 → 展示文本（逗号拼接；空集/null →「—」） */
export function certDomainsText(domains: ReadonlyArray<string> | null | undefined): string {
  const list = domains ?? []
  return list.length > 0 ? list.join(', ') : '—'
}

/** 域名相符判定（api D-P26 口径的前端同构）：证书 SAN 包含绑定域名即相符；无绑定域名视为相符 */
export function certCoversDomain(
  domains: ReadonlyArray<string>,
  bindDomain: string | null | undefined
): boolean {
  if (bindDomain === null || bindDomain === undefined || bindDomain === '') return true
  return domains.includes(bindDomain)
}

/** 域名不符警示全文（设置页 Card 4 警示条与证书页卡共用，文案按 D0 §4 口径逐字） */
export function certMismatchAlertText(
  certDomains: ReadonlyArray<string>,
  bindDomain: string | null | undefined
): string {
  return t(
    '当前证书属于旧域名 {domains}，与绑定域名 {bindDomain} 不符，浏览器可能提示证书与访问域名不一致。需要为新域名单独申请证书',
    { domains: certDomainsText(certDomains), bindDomain: bindDomain ?? '' }
  )
}

/** 证书摘要旁「域名不符」tag 的 tooltip（PageSpec Card 5 v1.8） */
export function certMismatchTagText(
  certDomains: ReadonlyArray<string>,
  bindDomain: string | null | undefined
): string {
  return t(
    '这张证书属于域名 {domains}，与当前绑定的 {bindDomain} 不符；需要为新域名单独申请',
    { domains: certDomainsText(certDomains), bindDomain: bindDomain ?? '' }
  )
}

/** 启动时按哪种方式在服务（bootMode → 「HTTPS」/「HTTP 明文」） */
export function httpsBootServiceText(bootMode: HttpsMode | null | undefined): string {
  return bootMode === 'off' ? t('HTTP 明文') : 'HTTPS'
}

/** 页面级 HTTPS 待重启横幅文案（v3.4 F6/A-P3：含启动时按哪种方式在服务，重启后随 restartPending=false 消失） */
export function httpsRestartBannerText(bootMode: HttpsMode | null | undefined): string {
  return t('HTTPS 模式的修改在重启面板服务后生效，当前仍在按启动时的{mode}方式提供服务', {
    mode: httpsBootServiceText(bootMode)
  })
}

/** cert/deploy 与 cert/detach 成功 toast（PageSpec 固定文案；重启语义随确认文案与待重启横幅呈现） */
export const PANEL_CERT_INSTALL_TOAST = '证书已安装到面板'
export const PANEL_CERT_DETACH_TOAST = '已解除面板证书，HTTPS 已关闭（重启面板服务后生效）'

/**
 * PANEL_015 前端固定两态文案（Gate 1 W-07 订正：单句、不依赖 data 两值非空）。
 * 按发起安装时所选行的域名与当前绑定域名判态——域名不符（仅 bindDomain 非空时可能出现）
 * →「证书不适用于当前绑定的域名」；证书不可用（状态非 valid/expiring_soon、材料不可读、
 * 配对失败）→「证书尚未签发成功或已失效」。bindDomain 为空时不会出现不符态。
 */
export const PANEL_CERT_DEPLOY_DENIED_TEXT_MISMATCH = '证书不适用于当前绑定的域名'
export const PANEL_CERT_DEPLOY_DENIED_TEXT_UNUSABLE = '证书尚未签发成功或已失效'

/** 「安装已有证书」弹窗行级预禁与证书行「安装到面板」按钮同款规则（Gate 1 W-07 订正；
 * 服务端校验为权威）：已安装到面板 → 禁用；面板已绑定域名且证书不覆盖 → 禁用；
 * 面板未绑定域名 → 不按域名禁用（后端视为相符、允许安装） */
export interface PanelInstallRowState {
  disabled: boolean
  /** 禁用原因（tooltip 文案）；未禁用时 null */
  tooltip: string | null
}

export const PANEL_INSTALL_ROW_CONFIRM_TEXT =
  '把这张证书安装到面板？面板将改用该证书提供 HTTPS（重启面板服务后对新域名的监听生效）'
export const PANEL_INSTALL_ROW_INSTALLED_TOOLTIP = '这张证书已安装到面板'
export const PANEL_INSTALL_ROW_MISMATCH_TOOLTIP = PANEL_CERT_DEPLOY_DENIED_TEXT_MISMATCH
/** 弹窗内面板未绑定域名时的说明文案（W-07：不按域名禁用，改为说明） */
export const PANEL_INSTALL_NO_BIND_HINT = '未绑定域名，任何有效证书均可安装'

export function panelInstallRowState(
  row: { installedOnPanel: boolean; domains: ReadonlyArray<string> },
  bindDomain: string | null | undefined
): PanelInstallRowState {
  if (row.installedOnPanel) {
    return { disabled: true, tooltip: t(PANEL_INSTALL_ROW_INSTALLED_TOOLTIP) }
  }
  if (!certCoversDomain(row.domains, bindDomain)) {
    return { disabled: true, tooltip: t(PANEL_INSTALL_ROW_MISMATCH_TOOLTIP) }
  }
  return { disabled: false, tooltip: null }
}

export function panelCertDeployDeniedText(
  row: { domains: ReadonlyArray<string> } | null,
  bindDomain: string | null | undefined
): string {
  if (row !== null && !certCoversDomain(row.domains, bindDomain)) {
    return t(PANEL_CERT_DEPLOY_DENIED_TEXT_MISMATCH)
  }
  return t(PANEL_CERT_DEPLOY_DENIED_TEXT_UNUSABLE)
}

/** 「解除面板证书」强确认文案（设置页卡与网站管理证书页卡按各自 PageSpec 传入差异句，前缀共用） */
export function panelCertDetachConfirmText(contextSentence: string): string {
  return t(
    '解除后面板 HTTPS 将关闭（不换用自签证书）；{context}重启面板服务前，面板仍按启动时的方式提供服务',
    { context: contextSentence }
  )
}
