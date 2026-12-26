/**
 * 字典常量单一事实源（PageSpec 第 3 节；取值 = 01-solution/04-business-enum.md 定稿值）。
 * 设计决策：面板单机、8 枚举全固定值，不实现 POST /{domain}/dict/batch，
 * 字典由前端 TS 常量提供（PageSpec 第 3 节偏差声明）。
 * 颜色方案 = PageSpec 第 3 节语义映射（NTag type）。
 */
import type { Component } from 'vue'
import { t, translatedRecord } from '@/i18n'

export type TagType = 'default' | 'primary' | 'info' | 'success' | 'warning' | 'error'

export interface DictItem {
  label: string
  tag: TagType
}

/**
 * 把字典项的 label 换成 getter：访问时经 t(中文原文, undefined, 语境) 取当前语言（中文不变，英文查字典）。
 * 全站 dictItem(...).label / MAP[key].label 因此自动随语言切换。
 * ctxByKey：按字典项 key 指定英文语境（例：状态标签「健康」=Healthy，表头「健康」=Health）。
 */
function localized<T extends Record<string, DictItem>>(
  map: T,
  ctxByKey?: Partial<Record<keyof T, string>>
): T {
  for (const [key, item] of Object.entries(map)) {
    const source = item.label
    const ctx = ctxByKey?.[key as keyof T]
    Object.defineProperty(item, 'label', {
      enumerable: true,
      configurable: true,
      get(): string {
        return t(source, undefined, ctx)
      }
    })
  }
  return map
}

/** panel_role：admin / readonly */
export type PanelRole = 'admin' | 'readonly'
export const PANEL_ROLE: Record<PanelRole, DictItem> = localized({
  admin: { label: '管理员', tag: 'default' },
  readonly: { label: '只读', tag: 'default' }
})

/** panel_user_status：active / locked */
export type PanelUserStatus = 'active' | 'locked'
export const PANEL_USER_STATUS: Record<PanelUserStatus, DictItem> = localized({
  active: { label: '正常', tag: 'success' },
  locked: { label: '已锁定', tag: 'error' }
})

/** session_status：active / expired / revoked（派生展示，预留） */
export type SessionStatus = 'active' | 'expired' | 'revoked'
export const SESSION_STATUS: Record<SessionStatus, DictItem> = localized({
  active: { label: '有效', tag: 'success' },
  expired: { label: '已过期', tag: 'default' },
  revoked: { label: '已吊销', tag: 'error' }
})

/** session_end_reason：self_logout / forced_logout / cascade（预留） */
export type SessionEndReason = 'self_logout' | 'forced_logout' | 'cascade'
export const SESSION_END_REASON: Record<SessionEndReason, DictItem> = localized({
  self_logout: { label: '主动登出', tag: 'default' },
  forced_logout: { label: '强制下线', tag: 'error' },
  cascade: { label: '级联吊销', tag: 'warning' }
})

/** audit_action（审计类别）：change / security */
export type AuditCategory = 'change' | 'security'
export const AUDIT_CATEGORY: Record<AuditCategory, DictItem> = localized({
  change: { label: '变更', tag: 'info' },
  security: { label: '安全', tag: 'warning' }
})

/** audit_result：success / failure */
export type AuditResult = 'success' | 'failure'
export const AUDIT_RESULT: Record<AuditResult, DictItem> = localized({
  success: { label: '成功', tag: 'success' },
  failure: { label: '失败', tag: 'error' }
})

/** audit_source：web / cli / system */
export type AuditSource = 'web' | 'cli' | 'system'
export const AUDIT_SOURCE: Record<AuditSource, DictItem> = localized({
  web: { label: 'Web', tag: 'default' },
  cli: { label: 'CLI', tag: 'default' },
  system: { label: '系统', tag: 'default' }
})

/** init_status：uninitialized / initialized（路由守卫判定，不展示） */
export type InitStatus = 'uninitialized' | 'initialized'
export const INIT_STATUS: Record<InitStatus, DictItem> = localized({
  uninitialized: { label: '未初始化', tag: 'warning' },
  initialized: { label: '已初始化', tag: 'success' }
})

/** https_mode：off / self_signed / imported / acme（panel-core，R-10 三态 + v2.0 扩展 acme——D-P14，ADR-029） */
export type HttpsMode = 'off' | 'self_signed' | 'imported' | 'acme'
export const HTTPS_MODE: Record<HttpsMode, DictItem> = localized({
  off: { label: '关闭（HTTP 明文）', tag: 'default' },
  self_signed: { label: '自签证书', tag: 'info' },
  imported: { label: '导入证书', tag: 'success' },
  acme: { label: 'ACME 证书', tag: 'info' }
})

/** listen_scope：all / localhost / custom（默认 all=0.0.0.0） */
export type ListenScope = 'all' | 'localhost' | 'custom'
export const LISTEN_SCOPE: Record<ListenScope, DictItem> = localized({
  all: { label: '全部地址（0.0.0.0）', tag: 'default' },
  localhost: { label: '仅本机（localhost）', tag: 'default' },
  custom: { label: '自定义地址', tag: 'default' }
})

/** panel_cert_source：self_signed / imported / acme（证书摘要来源 tag；v2.0 扩展 acme，ADR-029） */
export type PanelCertSource = 'self_signed' | 'imported' | 'acme'
export const PANEL_CERT_SOURCE: Record<PanelCertSource, DictItem> = localized(
  {
    self_signed: { label: '自签', tag: 'info' },
    imported: { label: '导入', tag: 'success' },
    acme: { label: 'ACME', tag: 'info' }
  },
  { imported: 'source' }
)

/**
 * 面板证书状态呈现子集（cert_status 池引用——site-mgmt D2 定稿 / ADR-024 六状态语义，类型见下方 CertStatus）：
 * 本模块呈现 4 值子集（同步终态无 pending 停留，api-panel-core.md v2.0 D-P13）；
 * 颜色/文案 = PageSpec panel-core v1.1 第 3 节颜色方案（expired=gray、expiring_soon=「30 天内到期」，
 * 与 site-mgmt 侧 CERT_STATUS 呈现（expired=red）按模块颜色表各自映射，池值集同源）。
 */
export type PanelCertStatus = Exclude<CertStatus, 'pending'>
export const PANEL_CERT_STATUS: Record<PanelCertStatus, DictItem> = localized({
  valid: { label: '有效', tag: 'success' },
  expiring_soon: { label: '30 天内到期', tag: 'warning' },
  renew_failed: { label: '续期失败', tag: 'error' },
  expired: { label: '已过期', tag: 'default' }
})

/** config_effect_mode：immediate / restart_required（Card 角标，仅 listen.* 为 restart_required） */
export type ConfigEffectMode = 'immediate' | 'restart_required'
export const CONFIG_EFFECT_MODE: Record<ConfigEffectMode, DictItem> = localized({
  immediate: { label: '即时生效', tag: 'success' },
  restart_required: { label: '需重启', tag: 'warning' }
})

/**
 * panel_update_state：idle / downloading / verifying / ready / installing / failed（v0.8.1 面板内在线更新，ADR-037）。
 * 读时派生的过程数据（不落库）：downloading / verifying / installing=进行中（info 附 loading，downloading 另显进度条）/
 * ready=已校验可安装（success）/ failed=最近一次下载或校验失败（error 附原因）/ idle=无任务（default，不显示）。
 * 自动回滚与手动回滚的结果经 lastResult.outcome 字段表达，不占本枚举。
 */
export type PanelUpdateState =
  | 'idle'
  | 'downloading'
  | 'verifying'
  | 'ready'
  | 'installing'
  | 'failed'
export const PANEL_UPDATE_STATE: Record<PanelUpdateState, DictItem> = localized({
  idle: { label: '无任务', tag: 'default' },
  downloading: { label: '下载中', tag: 'info' },
  verifying: { label: '校验中', tag: 'info' },
  ready: { label: '已校验，可安装', tag: 'success' },
  installing: { label: '安装中', tag: 'info' },
  failed: { label: '失败', tag: 'error' }
})

/** ---- monitoring 字典（api-monitoring.md 3.4；取值 = 04-business-enum.md 定稿，趋势查询条件非状态枚举 → default 色） ---- */

/**
 * metric_window：last_1h / last_24h / last_7d / last_30d / last_custom（趋势时间窗口，默认 last_1h）。
 * v0.8.1 B1（ADR-034 监控历史落库）扩三值：last_7d / last_30d 读落库历史并降采样；
 * last_custom 须同时传 from / to。「自定义」在窗口语境下是 Custom（与概览页「自定义」=Customize 同中文不同英文，
 * 经 ctxByKey 语境词条取值）。
 */
export type MetricWindow = 'last_1h' | 'last_24h' | 'last_7d' | 'last_30d' | 'last_custom'
export const METRIC_WINDOW: Record<MetricWindow, DictItem> = localized(
  {
    last_1h: { label: '近 1 小时', tag: 'default' },
    last_24h: { label: '近 24 小时', tag: 'default' },
    last_7d: { label: '近 7 天', tag: 'default' },
    last_30d: { label: '近 30 天', tag: 'default' },
    last_custom: { label: '自定义', tag: 'default' }
  },
  { last_custom: 'window' }
)

/** metric_dimension：cpu / memory / disk / network / load（趋势指标维度，默认 cpu） */
export type MetricDimension = 'cpu' | 'memory' | 'disk' | 'network' | 'load'
export const METRIC_DIMENSION: Record<MetricDimension, DictItem> = localized({
  cpu: { label: 'CPU', tag: 'default' },
  memory: { label: '内存', tag: 'default' },
  disk: { label: '磁盘', tag: 'default' },
  network: { label: '网络', tag: 'default' },
  load: { label: '负载', tag: 'default' }
})

/** metric_scope：total / per_core（CPU 口径，默认 total；仅 dimension=cpu 时合法，D-04） */
export type MetricScope = 'total' | 'per_core'
export const METRIC_SCOPE: Record<MetricScope, DictItem> = localized({
  total: { label: '总体', tag: 'default' },
  per_core: { label: '分核', tag: 'default' }
})

/**
 * alert_event_kind：open / close（告警事件类型，v0.8.0 落码、v1.5 补登；内存事件字段不落库）。
 * open=触发（red）/ close=解除（green）。事件文案在告警规则弹层呈现（api-monitoring.md v1.5 第 3 节颜色方案）。
 */
export type AlertEventKind = 'open' | 'close'
export const ALERT_EVENT_KIND: Record<AlertEventKind, DictItem> = localized({
  open: { label: '触发', tag: 'error' },
  close: { label: '解除', tag: 'success' }
})

/** process_signal：term / kill（结束进程信号；term=温和结束〔默认〕/ kill=强制结束——仅在温和结束无效时使用） */
export type ProcessSignalName = 'term' | 'kill'
export const PROCESS_SIGNAL: Record<ProcessSignalName, DictItem> = localized({
  term: { label: '温和结束', tag: 'default' },
  kill: { label: '强制结束', tag: 'error' }
})

/**
 * notify_channel_type：smtp / webhook / wecom / dingtalk / feishu / telegram（v0.8.1 告警通知渠道，ADR-036）。
 * 判别字段：决定渠道表单字段集（按类型字段矩阵，PageSpec monitoring 6.1.2）与适配器路由。
 * tag 无语义色（default）——渠道清单以文字 Tag 呈现类型名。
 */
export type NotifyChannelType = 'smtp' | 'webhook' | 'wecom' | 'dingtalk' | 'feishu' | 'telegram'
export const NOTIFY_CHANNEL_TYPE: Record<NotifyChannelType, DictItem> = localized({
  smtp: { label: '邮件', tag: 'default' },
  webhook: { label: 'Webhook', tag: 'default' },
  wecom: { label: '企业微信', tag: 'default' },
  dingtalk: { label: '钉钉', tag: 'default' },
  feishu: { label: '飞书', tag: 'default' },
  telegram: { label: 'Telegram', tag: 'default' }
})

/** notify_send_status：success / failure（发送记录结果，结果标注非状态机；success=green / failure=red） */
export type NotifySendStatus = 'success' | 'failure'
export const NOTIFY_SEND_STATUS: Record<NotifySendStatus, DictItem> = localized({
  success: { label: '成功', tag: 'success' },
  failure: { label: '失败', tag: 'error' }
})

/** notify_event_kind：alert / recover / test（发送记录触发来源；alert=red / recover=green / test=gray） */
export type NotifyEventKind = 'alert' | 'recover' | 'test'
export const NOTIFY_EVENT_KIND: Record<NotifyEventKind, DictItem> = localized(
  {
    alert: { label: '告警', tag: 'error' },
    recover: { label: '恢复', tag: 'success' },
    test: { label: '测试', tag: 'default' }
  },
  { recover: 'event' }
)

/** ---- file-manager 字典（api-file-manager.md 3.4；取值 = 04-business-enum.md 定稿，PageSpec 第 3 节） ---- */

/** file_type：file / directory / symlink（目录条目类型；图标/颜色映射见 views/file-manager/icons.ts） */
export type FileEntryType = 'file' | 'directory' | 'symlink'
export const FILE_TYPE: Record<FileEntryType, DictItem> = localized({
  file: { label: '文件', tag: 'default' },
  directory: { label: '目录', tag: 'info' },
  symlink: { label: '符号链接', tag: 'warning' }
})

/** archive_format：tar / tar.gz / zip（技术标识原值透传不翻译，PageSpec 第 8 节 #12） */
export type ArchiveFormat = 'tar' | 'tar.gz' | 'zip'
export const ARCHIVE_FORMAT: Record<ArchiveFormat, DictItem> = localized({
  tar: { label: 'tar', tag: 'default' },
  'tar.gz': { label: 'tar.gz', tag: 'default' },
  zip: { label: 'zip', tag: 'default' }
})

/**
 * quota_status（v0.8.1 B3 file-manager v1.4 / api-file-manager.md v1.3）：
 * ok / warning / exceeded / unavailable（null=待统计，单独以灰字呈现，不虚构枚举值）。
 * 颜色方案（PageSpec 第 3 节）：ok=success / warning=warning / exceeded=error / unavailable=default（灰）。
 * 「正常」在 core 词典中另有 Active 译法（panel_user_status），此处经 quota 语境取 Normal。
 */
export type QuotaStatus = 'ok' | 'warning' | 'exceeded' | 'unavailable'
export const QUOTA_STATUS: Record<QuotaStatus, DictItem> = localized(
  {
    ok: { label: '正常', tag: 'success' },
    warning: { label: '预警', tag: 'warning' },
    exceeded: { label: '超限', tag: 'error' },
    unavailable: { label: '不可用', tag: 'default' }
  },
  { ok: 'quota' }
)

/** quota_alert_level（v0.8.1 B3 file-manager v1.4）：warning / exceeded / recovered（仅在状态跃迁时产生） */
export type QuotaAlertLevel = 'warning' | 'exceeded' | 'recovered'
export const QUOTA_ALERT_LEVEL: Record<QuotaAlertLevel, DictItem> = localized(
  {
    warning: { label: '预警', tag: 'warning' },
    exceeded: { label: '超限', tag: 'error' },
    recovered: { label: '已恢复', tag: 'success' }
  },
  { recovered: 'quota' }
)

/** ---- service-mgmt 字典（api-service-mgmt.md 3.4；取值 = 04-business-enum.md 定稿，PageSpec 第 3 节颜色方案） ---- */

/** service_active_state：active / inactive / failed（运行维度；active=green/inactive=gray/failed=red） */
export type ServiceActiveState = 'active' | 'inactive' | 'failed'
export const SERVICE_ACTIVE_STATE: Record<ServiceActiveState, DictItem> = localized({
  active: { label: '运行中', tag: 'success' },
  inactive: { label: '已停止', tag: 'default' },
  failed: { label: '失败', tag: 'error' }
})

/** activeState 三态收窄（SVC_007 data.activeState 为透传 string，入行前判定） */
export function isServiceActiveState(v: unknown): v is ServiceActiveState {
  return v === 'active' || v === 'inactive' || v === 'failed'
}

/** service_enabled_state：enabled / disabled（两态主轴 enabled=blue/disabled=gray；响应可透传 static 等非两态值——dict 未命中降级原值灰字，⚠️A14/D-05） */
export type ServiceEnabledState = 'enabled' | 'disabled'
export const SERVICE_ENABLED_STATE: Record<ServiceEnabledState, DictItem> = localized({
  enabled: { label: '已启用', tag: 'info' },
  disabled: { label: '未启用', tag: 'default' }
})

/** unit_type：官方 11 类全集（类型列 dict，无语义色） */
export type UnitType =
  | 'service'
  | 'socket'
  | 'timer'
  | 'mount'
  | 'path'
  | 'target'
  | 'automount'
  | 'slice'
  | 'swap'
  | 'scope'
  | 'device'
export const UNIT_TYPE: Record<UnitType, DictItem> = localized({
  service: { label: '服务', tag: 'default' },
  socket: { label: '套接字', tag: 'default' },
  timer: { label: '定时器', tag: 'default' },
  mount: { label: '挂载', tag: 'default' },
  path: { label: '路径', tag: 'default' },
  target: { label: '目标', tag: 'default' },
  automount: { label: '自动挂载', tag: 'default' },
  slice: { label: '分片', tag: 'default' },
  swap: { label: '交换分区', tag: 'default' },
  scope: { label: '作用域', tag: 'default' },
  device: { label: '设备', tag: 'default' }
})

/** ---- site-mgmt 字典（api-site-mgmt.md 3.4；取值 = 04-business-enum.md 定稿，PageSpec 第 3 节颜色方案） ---- */

/** site_type：static / php_fpm / reverse_proxy（新建站点模板类型；无语义色） */
export type SiteType = 'static' | 'php_fpm' | 'reverse_proxy'
export const SITE_TYPE: Record<SiteType, DictItem> = localized({
  static: { label: '静态站点', tag: 'default' },
  php_fpm: { label: 'PHP 站点', tag: 'default' },
  reverse_proxy: { label: '反向代理', tag: 'default' }
})

/** site_enabled：enabled / disabled（启停投影，enabled=green/disabled=gray） */
export type SiteEnabled = 'enabled' | 'disabled'
export const SITE_ENABLED: Record<SiteEnabled, DictItem> = localized({
  enabled: { label: '已启用', tag: 'success' },
  disabled: { label: '已停用', tag: 'default' }
})

/** cert_source：acme / imported（acme=blue/imported=gray） */
export type CertSource = 'acme' | 'imported'
export const CERT_SOURCE: Record<CertSource, DictItem> = localized({
  acme: { label: 'ACME 签发', tag: 'info' },
  imported: { label: '手动导入', tag: 'default' }
})

/** acme_challenge：http_01 / tls_alpn（ACME 挑战方式；无语义色） */
export type AcmeChallenge = 'http_01' | 'tls_alpn' | 'dns_01'
export const ACME_CHALLENGE: Record<AcmeChallenge, DictItem> = localized({
  http_01: { label: 'HTTP-01', tag: 'default' },
  tls_alpn: { label: 'TLS-ALPN', tag: 'default' },
  dns_01: { label: 'DNS-01', tag: 'default' }
})

/** cert_status：pending/valid/expiring_soon/expired/renew_failed（pending=blue、valid=green、expiring_soon=orange、expired/renew_failed=red） */
export type CertStatus = 'pending' | 'valid' | 'expiring_soon' | 'expired' | 'renew_failed'
export const CERT_STATUS: Record<CertStatus, DictItem> = localized({
  pending: { label: '申请中', tag: 'info' },
  valid: { label: '有效', tag: 'success' },
  expiring_soon: { label: '即将到期', tag: 'warning' },
  expired: { label: '已过期', tag: 'error' },
  renew_failed: { label: '续期失败', tag: 'error' }
})

/** site_log_type：access / error（Drawer 日志 Card Tab；无语义色） */
export type SiteLogType = 'access' | 'error'
export const SITE_LOG_TYPE: Record<SiteLogType, DictItem> = localized({
  access: { label: '访问日志', tag: 'default' },
  error: { label: '错误日志', tag: 'default' }
})

/** site_origin：panel / existing（v3.0 站点来源，D-24 读时推导；panel=blue「面板创建」/ existing=gray「存量导入」） */
export type SiteOrigin = 'panel' | 'existing'
export const SITE_ORIGIN: Record<SiteOrigin, DictItem> = localized({
  panel: { label: '面板创建', tag: 'info' },
  existing: { label: '存量导入', tag: 'default' }
})

/**
 * include_coverage_status：ok / partial / unknown（v3.0 配置加载目录检测结论，D-22；
 * ok=green「配置目录正常」/ partial·unknown=orange——检测态非状态机）。
 */
export type IncludeCoverageStatus = 'ok' | 'partial' | 'unknown'
export const INCLUDE_COVERAGE_STATUS: Record<IncludeCoverageStatus, DictItem> = localized({
  ok: { label: '配置目录正常', tag: 'success' },
  partial: { label: '加载情况可能不准', tag: 'warning' },
  unknown: { label: '无法读取 nginx 主配置', tag: 'warning' }
})

/**
 * web_server（v0.8.1 B3 site-mgmt v1.8 / api-site-mgmt.md v3.6）：nginx / apache / caddy。
 * 颜色方案（PageSpec 第 3 节）：nginx=blue→info / apache=orange→warning / caddy=green→success。
 */
export type WebServer = 'nginx' | 'apache' | 'caddy'
export const WEB_SERVER: Record<WebServer, DictItem> = localized({
  nginx: { label: 'nginx', tag: 'info' },
  apache: { label: 'Apache', tag: 'warning' },
  caddy: { label: 'Caddy', tag: 'success' }
})

/** tls_protocol（v1.8）：tls12 / tls13（展示名 TLS 1.2 / TLS 1.3，固定序 tls12 在前） */
export type TlsProtocol = 'tls12' | 'tls13'
export const TLS_PROTOCOL: Record<TlsProtocol, DictItem> = localized({
  tls12: { label: 'TLS 1.2', tag: 'default' },
  tls13: { label: 'TLS 1.3', tag: 'default' }
})

/** tls_cipher_preset（v1.8）：default / modern / intermediate / custom（config 为读时推导态，不入字典） */
export type TlsCipherPreset = 'default' | 'modern' | 'intermediate' | 'custom'
export const TLS_CIPHER_PRESET: Record<TlsCipherPreset, DictItem> = localized({
  default: { label: '默认（不指定）', tag: 'default' },
  modern: { label: '现代', tag: 'default' },
  intermediate: { label: '兼容', tag: 'default' },
  custom: { label: '自定义套件字符串', tag: 'default' }
})

/** ---- database-mgmt 字典（api-database-mgmt.md 3.4；取值 = 04-business-enum.md 定稿，PageSpec 第 3 节颜色方案） ---- */

/** db_engine：mysql / mariadb / redis / mongodb（v1.2 +mongodb；mysql/mariadb=blue→info；redis=purple——NTag 无紫色语义型，视图层 rgba 语义色承载，见 views/database-mgmt/render.ts；mongodb=green→success） */
export type DbEngine = 'mysql' | 'mariadb' | 'redis' | 'mongodb' | 'postgres'
export const DB_ENGINE: Record<DbEngine, DictItem> = localized({
  mysql: { label: 'MySQL', tag: 'info' },
  mariadb: { label: 'MariaDB', tag: 'info' },
  redis: { label: 'Redis', tag: 'default' },
  mongodb: { label: 'MongoDB', tag: 'success' },
  postgres: { label: 'PostgreSQL', tag: 'info' }
})

/** db_conn_mode：socket / tcp（连接方式列+凭据弹窗下拉；无语义色） */
export type DbConnMode = 'socket' | 'tcp'
export const DB_CONN_MODE: Record<DbConnMode, DictItem> = localized({
  socket: { label: 'Socket', tag: 'default' },
  tcp: { label: 'TCP', tag: 'default' }
})

/** instance_conn_state：reachable / unreachable（探测态 I-03；reachable=green / unreachable=orange） */
export type InstanceConnState = 'reachable' | 'unreachable'
export const INSTANCE_CONN_STATE: Record<InstanceConnState, DictItem> = localized({
  reachable: { label: '可达', tag: 'success' },
  unreachable: { label: '不可达', tag: 'warning' }
})

/** grant_level：readonly / write / all（库级授权三档 D-10；readonly=gray / write=blue / all=red 高危着色） */
export type GrantLevel = 'readonly' | 'write' | 'all'
export const GRANT_LEVEL: Record<GrantLevel, DictItem> = localized({
  readonly: { label: '只读', tag: 'default' },
  write: { label: '读写', tag: 'info' },
  all: { label: '全部权限', tag: 'error' }
})

/** mongo_role：read / readWrite / dbAdmin（MongoDB 库级角色三档 D-19，v1.2 新增；read=gray / readWrite=blue / dbAdmin=red 高危着色——与 grant_level 平行不合并） */
export type MongoRole = 'read' | 'readWrite' | 'dbAdmin'
export const MONGO_ROLE: Record<MongoRole, DictItem> = localized({
  read: { label: '只读', tag: 'default' },
  readWrite: { label: '读写', tag: 'info' },
  dbAdmin: { label: '库管理', tag: 'error' }
})

/** ---- firewall 字典（api-firewall.md 3.4；取值 = 04-business-enum.md 定稿，PageSpec 第 3 节颜色方案） ---- */

/** firewall_backend：ufw / firewalld / none（识别结论；ufw/firewalld=blue→info，none 引导态降级灰） */
export type FirewallBackend = 'ufw' | 'firewalld' | 'none'
export const FIREWALL_BACKEND: Record<FirewallBackend, DictItem> = localized({
  ufw: { label: 'UFW', tag: 'info' },
  firewalld: { label: 'firewalld', tag: 'info' },
  none: { label: '未检测到', tag: 'default' }
})

/** firewall_rule_action：allow=green / deny=red / reject=orange→warning / limit=blue→info（PageSpec 第 3 节） */
export type FirewallRuleAction = 'allow' | 'deny' | 'reject' | 'limit'
export const FIREWALL_RULE_ACTION: Record<FirewallRuleAction, DictItem> = localized({
  allow: { label: '放行', tag: 'success' },
  deny: { label: '丢弃', tag: 'error' },
  reject: { label: '拒绝', tag: 'warning' },
  limit: { label: '限速放行', tag: 'info' }
})

/** firewall_rule_protocol：tcp / udp（无语义色） */
export type FirewallRuleProtocol = 'tcp' | 'udp'
export const FIREWALL_RULE_PROTOCOL: Record<FirewallRuleProtocol, DictItem> = localized({
  tcp: { label: 'TCP', tag: 'default' },
  udp: { label: 'UDP', tag: 'default' }
})

/** listen_port_state：allowed_by_rule=green / no_allow_rule=orange→warning（PageSpec 第 3 节；风险行另加橙底高亮 4.4） */
export type ListenPortState = 'allowed_by_rule' | 'no_allow_rule'
export const LISTEN_PORT_STATE: Record<ListenPortState, DictItem> = localized({
  allowed_by_rule: { label: '已被规则放行', tag: 'success' },
  no_allow_rule: { label: '无放行规则', tag: 'warning' }
})

/** ---- terminal 字典（api-terminal.md 3.4；取值 = 04-business-enum.md 定稿，PageSpec 第 3 节颜色方案） ---- */

/**
 * terminal_end_reason：closed 帧断开原因（7 值：6 值含 D3 增补 protocol_error + v1.3 增补 target_gone，
 * 已入池 04-business-enum.md）。颜色：self_close=gray / idle_timeout·hard_limit·target_gone=orange /
 * panel_session_invalid=blue / network_error·protocol_error=red。
 * target_gone 仅容器内终端会话出现（承载对象被停止、重启或删除——v1.5 口径统一，PageSpec 第 3 节）。
 */
export type TerminalEndReason =
  | 'self_close'
  | 'idle_timeout'
  | 'hard_limit'
  | 'panel_session_invalid'
  | 'network_error'
  | 'protocol_error'
  | 'target_gone'
export const TERMINAL_END_REASON: Record<TerminalEndReason, DictItem> = localized({
  self_close: { label: '会话已关闭', tag: 'default' },
  idle_timeout: { label: '会话因 30 分钟无操作已自动断开（服务端持续输出不重置计时）', tag: 'warning' },
  hard_limit: { label: '会话已达最长 8 小时上限被断开，如需继续请新建会话', tag: 'warning' },
  panel_session_invalid: { label: '面板登录会话已失效，终端已断开——请重新登录', tag: 'info' },
  network_error: { label: '连接中断（网络异常或浏览器休眠）', tag: 'error' },
  protocol_error: { label: '连接因协议异常被断开', tag: 'error' },
  target_gone: { label: '容器已停止、重启或已删除，终端已断开', tag: 'warning' }
})

/**
 * terminal_identity_source：panel_run_user / specified_system_user + v1.3 增补 container_exec（已入池）。
 * 新建会话对话框仅列前两值（container_exec 仅经容器内终端通道进入、ready 帧 identity.source 回显，
 * PageSpec 第 5 节——对话框为显式两 radio，不遍历本字典）。
 */
export type TerminalIdentitySource = 'panel_run_user' | 'specified_system_user' | 'container_exec'
export const TERMINAL_IDENTITY_SOURCE: Record<TerminalIdentitySource, DictItem> = localized({
  panel_run_user: { label: '默认身份（面板运行用户，通常 root）', tag: 'default' },
  specified_system_user: { label: '指定系统用户', tag: 'default' },
  container_exec: { label: '容器内终端（以容器默认用户运行）', tag: 'default' }
})

/** closed 帧 reason 收窄（parseServerFrame 入库前判定；未知值不构造 closed 帧） */
export function isTerminalEndReason(v: unknown): v is TerminalEndReason {
  return (
    v === 'self_close' ||
    v === 'idle_timeout' ||
    v === 'hard_limit' ||
    v === 'panel_session_invalid' ||
    v === 'network_error' ||
    v === 'protocol_error' ||
    v === 'target_gone'
  )
}

/** identitySource 收窄（ready 帧 identity.source / 握手参数共用；握手端点不接受 container_exec——TERM_005 兜底） */
export function isTerminalIdentitySource(v: unknown): v is TerminalIdentitySource {
  return (
    v === 'panel_run_user' || v === 'specified_system_user' || v === 'container_exec'
  )
}

/** ---- cron-backup 字典（api-cron-backup.md 3.4；取值 = 04-business-enum.md 定稿，PageSpec 第 3 节颜色方案） ---- */

/** cron_source：panel / existing（panel=blue→info 活跃管理态 / existing=gray 接管存量中性，D-02） */
export type CronSource = 'panel' | 'existing'
export const CRON_SOURCE: Record<CronSource, DictItem> = localized({
  panel: { label: '面板创建', tag: 'info' },
  existing: { label: '系统既有', tag: 'default' }
})

/** backup_source_type：site_dir / database（site_dir=green 就近稳定 / database=blue→info） */
export type BackupSourceType = 'site_dir' | 'database'
export const BACKUP_SOURCE_TYPE: Record<BackupSourceType, DictItem> = localized({
  site_dir: { label: '站点目录', tag: 'success' },
  database: { label: '数据库', tag: 'info' }
})

/** backup_target_type：local / rsync / s3 */
export type BackupTargetType = 'local' | 'rsync' | 's3'
export const BACKUP_TARGET_TYPE: Record<BackupTargetType, DictItem> = localized({
  local: { label: '本地目录', tag: 'success' },
  rsync: { label: 'rsync 远程', tag: 'info' },
  s3: { label: '对象存储', tag: 'warning' }
})

/** backup_trigger：cron / manual（cron=gray 系统常态 / manual=blue→info 即时动作态） */
export type BackupTrigger = 'cron' | 'manual'
export const BACKUP_TRIGGER: Record<BackupTrigger, DictItem> = localized({
  cron: { label: '定时触发', tag: 'default' },
  manual: { label: '手动触发', tag: 'info' }
})

/** backup_run_status：running / success / failure（running=blue→info 附 loading / success=green / failure=red，ADR-016） */
export type BackupRunStatus = 'running' | 'success' | 'failure'
export const BACKUP_RUN_STATUS: Record<BackupRunStatus, DictItem> = localized({
  running: { label: '执行中', tag: 'info' },
  success: { label: '成功', tag: 'success' },
  failure: { label: '失败', tag: 'error' }
})

/**
 * restore_run_status：running / success / partial / failure（v0.8.1 B1 备份自动还原，ADR-035）。
 * running=还原进行中（info 附 loading）/ success=全部源成功（success）/ partial=部分源成功（warning——
 * 警示但不等同失败，已还原的源不回滚）/ failure=无一源成功或面板重启中断（error）。
 */
export type RestoreRunStatus = 'running' | 'success' | 'partial' | 'failure'
export const RESTORE_RUN_STATUS: Record<RestoreRunStatus, DictItem> = localized({
  running: { label: '执行中', tag: 'info' },
  success: { label: '成功', tag: 'success' },
  partial: { label: '部分成功', tag: 'warning' },
  failure: { label: '失败', tag: 'error' }
})

/**
 * restore_item_status：pending / running / success / failure / skipped（还原详情逐源结果，v0.8.1）。
 * pending=未开始 / skipped=受理后因阻断未执行（中性灰，非异常）/ running=该源还原进行中（info 附 loading）/
 * success / failure=green / red（failure 含「恢复前快照创建失败」情形，error 注明阶段）。
 */
export type RestoreItemStatus = 'pending' | 'running' | 'success' | 'failure' | 'skipped'
export const RESTORE_ITEM_STATUS: Record<RestoreItemStatus, DictItem> = localized(
  {
    pending: { label: '未开始', tag: 'default' },
    running: { label: '进行中', tag: 'info' },
    success: { label: '成功', tag: 'success' },
    failure: { label: '失败', tag: 'error' },
    skipped: { label: '跳过', tag: 'default' }
  },
  { skipped: 'status' }
)

/** ---- docker-mgmt 字典（api-docker-mgmt.md 3.4；取值 = 04-business-enum.md 定稿，PageSpec 第 3 节颜色方案） ---- */

/** container_status：running / stopped / paused（running=green / paused=orange / stopped=gray） */
export type ContainerStatus = 'running' | 'stopped' | 'paused'
export const CONTAINER_STATUS: Record<ContainerStatus, DictItem> = localized({
  running: { label: '运行中', tag: 'success' },
  stopped: { label: '已停止', tag: 'default' },
  paused: { label: '已暂停', tag: 'warning' }
})

/** container 六动作标识（supportedActions 服务端权威面的值域，api D-02/D-04；中文文案见 types/docker.ts） */
export type ContainerAction = 'start' | 'stop' | 'restart' | 'pause' | 'unpause' | 'delete'

/** docker_daemon_state：available / unavailable（available=green「已接管」/ unavailable=orange 引导态，D-01） */
export type DockerDaemonState = 'available' | 'unavailable'
export const DOCKER_DAEMON_STATE: Record<DockerDaemonState, DictItem> = localized({
  available: { label: '已接管 Docker', tag: 'success' },
  unavailable: { label: 'Docker 不可用', tag: 'warning' }
})

/** compose_action：up / down / restart / logs（操作集权威口径——操作列按钮组渲染依据；非 dict 组件用途，无语义色） */
export type ComposeAction = 'up' | 'down' | 'restart' | 'logs'
export const COMPOSE_ACTION: Record<ComposeAction, DictItem> = localized({
  up: { label: 'up', tag: 'default' },
  down: { label: 'down', tag: 'default' },
  restart: { label: 'restart', tag: 'default' },
  logs: { label: '日志', tag: 'default' }
})

/** WS end 帧 reason 收窄（帧文本入库前判定；未知值不构造 end 帧由调用方按协议违规收口） */
export function isDockerLogEndReason(v: unknown): v is DockerLogEndReason {
  return (
    v === 'container_removed' ||
    v === 'container_stopped' ||
    v === 'project_gone' ||
    v === 'locate_failed' ||
    v === 'daemon_lost'
  )
}

/**
 * docker 日志跟随 end 帧终止原因（api 3.4 业务常量非枚举池条目，D-03）。
 * 颜色：container_removed/container_stopped/project_gone/locate_failed=info 提示级；
 * daemon_lost=red 连接中断（PageSpec 5.1/5.2 分级：前两者 info、daemon_lost error）。
 */
export type DockerLogEndReason =
  | 'container_removed'
  | 'container_stopped'
  | 'project_gone'
  | 'locate_failed'
  | 'daemon_lost'
export const DOCKER_LOG_END_REASON: Record<DockerLogEndReason, DictItem> = localized({
  container_removed: { label: '容器已删除，日志流结束', tag: 'info' },
  container_stopped: { label: '容器已停止，日志流结束', tag: 'info' },
  project_gone: { label: '项目已不存在，日志流结束', tag: 'info' },
  locate_failed: { label: '工作目录或配置文件缺失，日志流结束', tag: 'info' },
  daemon_lost: { label: 'daemon 连接中断', tag: 'error' }
})

/**
 * 审计动作码中文释义字典（跨模块汇总，唯一数据源 = api-account-auth.md v2.12 §3.4
 * 「审计动作码中文释义」246 码全量（v2.12 Gate 1 B5 订正 237→246）；v0.7 Gate 1 W-01 落实 170 码，v0.7.0 补发 W-06 随
 * api v2.5 增至 173——+panel-core 面板证书生命周期三码；v0.7.1 随 api v2.6 增至 177——
 * +env-mgmt 包与扩展管理四码；PageSpec account-auth 第 3 节
 * auditActionLabel 行；v2.8 增至 180——+app-mgmt 一键部署应用目录三码；
 * v2.9 增至 199——v0.8.1 B1 三模块 19 码；v2.10 增至 212——v0.8.1 B2 三模块 13 码（env-mgmt PHP 版本 2 / site-mgmt pool 与 PHP 切换 4 / app-mgmt 一键部署增强 7）；
 * v2.11 增至 221——v0.8.1 B3 两模块 9 码（file-manager 5 / site-mgmt 4）；
 * v2.12 增至 237——v0.8.1 B4 三模块 16 码（account-auth 角色 3 / env-mgmt 导出 1 / firewall 12））。
 * v2.12 Gate 1 订正（B5 文档同步 W-02）增至 246——补登 9 码（file-manager 回收站清理 1 /
 * docker-mgmt 构建镜像 1 / env-mgmt 大版本升级与卸载清理 2 / k8s-mgmt 5）。
 * v2.13 增至 259——migration 首次登记 13 码（api-account-auth.md v2.13 §3.4，B.2-8 跨模块登记）。
 * v2.14 增至 282——server-security 首次登记 23 码（api-account-auth.md v2.14 §3.4，B.1 跨模块登记，259→282）。
 * 按模块分组、码与释义逐字对齐字典表；审计日志页「动作」列 tooltip
 * 与筛选项标签都从这里取。表外码（后端新增而字典未跟上）原样显示动作码、不虚构释义。
 */
export const AUDIT_ACTION_TEXT: Readonly<Record<string, string>> = translatedRecord({
  // account-auth（23；v0.8.1 B4 +3 角色管理，api-account-auth.md v2.12 §3.4）
  account_locked: '锁定账户',
  account_unlocked: '解除账户锁定',
  audit_exported: '导出审计日志',
  audit_purged: '清理审计日志',
  force_logout: '强制下线',
  init_completed: '完成初始化',
  login_failed: '登录失败',
  login_success: '登录成功',
  logout: '退出登录',
  password_changed: '修改密码',
  password_reset: '重置密码',
  recovery_codes_generated: '生成恢复码',
  second_factor_disabled: '关闭两步验证',
  totp_disabled: '关闭动态码验证',
  totp_enabled: '开启动态码验证',
  user_created: '创建用户',
  user_deleted: '删除用户',
  username_changed: '修改用户名',
  webauthn_deleted: '删除 passkey',
  webauthn_registered: '注册 passkey',
  role_created: '新建自定义角色',
  role_deleted: '删除自定义角色',
  role_updated: '修改自定义角色',
  // panel-core（14；v0.7.0 补发 +3：面板证书生命周期，api-panel-core.md v3.4；
  // v0.8.1 B1 +4：面板内在线更新，api-panel-core.md v3.8）
  panel_cert_deployed: '安装证书到面板',
  panel_cert_detached: '解除面板证书',
  panel_cert_renewal_retried: '重试证书续期',
  panel_cert_renewed: '续期面板证书',
  panel_cert_requested: '申请面板证书',
  panel_cert_updated: '更新面板证书',
  panel_config_changed: '修改面板配置',
  panel_entry_path_regenerated: '重新生成安全入口路径',
  panel_https_forced_off: '强制关闭面板 HTTPS',
  panel_session_timeout_changed: '修改会话时长',
  panel_update_auto_rolled_back: '自动回滚面板更新',
  panel_update_downloaded: '下载面板更新包',
  panel_update_installed: '安装面板更新',
  panel_update_rolled_back: '回退面板版本',
  // db-tools（7）
  dbt_credential_refreshed: '同步数据库连接信息',
  dbt_credential_rotated: '更换工具访问密码',
  dbt_install_started: '开始安装数据库工具',
  dbt_task_finished: '结束数据库工具任务',
  dbt_tool_accessed: '打开数据库工具',
  dbt_uninstall_started: '开始卸载数据库工具',
  dbt_upgrade_started: '开始升级数据库工具',
  // site-mgmt（21）
  cert_deleted: '删除站点证书',
  cert_deployed: '部署证书到站点',
  cert_manual_renewed: '手动续期站点证书',
  cert_renewal_retried: '重试续期站点证书',
  cert_renewed: '自动续期站点证书',
  cert_replaced: '替换导入的证书',
  cert_requested: '申请站点证书',
  cert_undeployed: '撤销站点证书部署',
  dns_credential_created: '新增 DNS 凭证',
  dns_credential_deleted: '删除 DNS 凭证',
  nginx_reloaded: '重载 nginx 配置',
  proxy_updated: '修改反向代理设置',
  site_created: '新建站点',
  site_deleted: '删除站点',
  site_disabled: '停用站点',
  site_enabled: '启用站点',
  site_managed: '重新管理站点',
  site_security_headers_updated: '修改安全响应头',
  site_source_saved: '保存站点配置文件',
  site_unmanaged: '移出站点管理',
  site_updated: '修改站点',
  // site-mgmt PHP-FPM pool 与站点 PHP 版本（api-account-auth.md v2.10 字典 199→212）
  php_pool_created: '新建 PHP-FPM pool',
  php_pool_deleted: '删除 PHP-FPM pool',
  php_pool_updated: '修改 PHP-FPM pool',
  site_php_switched: '切换站点 PHP 版本',
  // site-mgmt v0.8.1 B3（api-account-auth.md v2.11 字典 212→221 的 site-mgmt 4 码）
  cert_exported: '导出站点证书',
  site_config_migrated: '迁移站点配置到已加载目录',
  site_ocsp_updated: '修改 OCSP 装订设置',
  site_tls_updated: '修改站点 TLS 设置',
  // cron-backup（18；v0.8.1 B1 +5：备份还原，api-cron-backup.md v2.4 审计列）
  backup_artifact_downloaded: '下载备份文件',
  backup_job_created: '新建备份任务',
  backup_job_deleted: '删除备份任务',
  backup_job_disabled: '停用备份任务',
  backup_job_enabled: '启用备份任务',
  backup_job_updated: '修改备份任务',
  backup_restore_finished: '结束备份还原',
  backup_restore_rolled_back: '回退到还原前',
  backup_restore_started: '发起备份还原',
  backup_rotated: '清理过期备份',
  backup_run_interrupted: '标记备份任务中断',
  backup_run_triggered: '手动执行备份',
  backup_snapshot_removed: '删除恢复前快照',
  backup_snapshots_expired: '清理到期的恢复前快照',
  cron_job_created: '新建计划任务',
  cron_job_deleted: '删除计划任务',
  cron_job_triggered: '立即执行计划任务',
  cron_job_updated: '修改计划任务',
  // monitoring（10；v0.8.1 B1 归 B1 前端同步——v1.5 六码 + v0.8.0 落码补登四码，
  // api-monitoring.md v1.5 审计动作码行；此前字典未收录）
  alert_rule_create: '新建告警规则',
  alert_rule_delete: '删除告警规则',
  alert_rule_update: '修改告警规则',
  monitoring_retention_changed: '修改监控历史保留天数',
  notify_channel_create: '新建通知渠道',
  notify_channel_delete: '删除通知渠道',
  notify_channel_test: '测试通知渠道',
  notify_channel_update: '修改通知渠道',
  process_priority_changed: '调整进程优先级',
  process_signal: '结束进程',
  // database-mgmt（28）
  database_created: '新建数据库',
  database_dropped: '删除数据库',
  database_exported: '导出数据库',
  database_imported: '导入数据库',
  dbuser_created: '新建数据库用户',
  dbuser_deleted: '删除数据库用户',
  dbuser_granted: '授予用户权限',
  dbuser_revoked: '收回用户权限',
  instance_bootstrapped: '创建数据库管理账号',
  instance_credentials_set: '设置数据库账号密码',
  instance_merged: '合并重复的实例记录',
  instance_removed: '解除数据库实例管理',
  instance_rescanned: '重新扫描数据库实例',
  instance_root_password_changed: '修改 root 密码',
  mongo_collection_created: '新建 Mongo 集合',
  mongo_collection_dropped: '删除 Mongo 集合',
  mongo_database_dropped: '删除 Mongo 数据库',
  mongo_document_deleted: '删除 Mongo 文档',
  mongo_document_inserted: '新增 Mongo 文档',
  mongo_document_updated: '修改 Mongo 文档',
  mongo_user_created: '新建 Mongo 用户',
  mongo_user_deleted: '删除 Mongo 用户',
  mongo_user_granted: '授予 Mongo 用户权限',
  mongo_user_revoked: '收回 Mongo 用户权限',
  redis_password_set: '设置 Redis 密码',
  row_deleted: '删除数据行',
  row_updated: '修改数据行',
  table_dropped: '删除数据表',
  // file-manager（14）
  file_archived: '压缩打包文件',
  file_chmod: '修改文件权限',
  file_chown: '修改文件所有者',
  file_content_saved: '保存文件内容',
  file_created: '新建文件',
  file_deleted: '删除文件',
  file_downloaded: '下载文件',
  file_moved: '移动文件',
  file_renamed: '重命名文件',
  file_unarchived: '解压文件',
  file_uploaded: '上传文件',
  path_scope_updated: '修改路径边界设置',
  trash_purged: '清空回收站',
  trash_restored: '还原回收站文件',
  trash_cleanup_updated: '修改回收站清理设置', // v0.8.1 B5 补登（api-account-auth.md v2.12 §3.4，237→246）
  // file-manager v0.8.1 B3（api-account-auth.md v2.11 字典 212→221 的 file-manager 5 码）
  file_version_restored: '恢复文件历史版本',
  file_version_setting_updated: '修改文件版本设置',
  quota_created: '新建磁盘配额',
  quota_deleted: '删除磁盘配额',
  quota_updated: '修改磁盘配额',
  // terminal（2）
  terminal_session_closed: '关闭终端会话',
  terminal_session_opened: '打开终端会话',
  // service-mgmt（5）
  service_disabled: '关闭服务自启',
  service_enabled: '开启服务自启',
  service_restarted: '重启服务',
  service_started: '启动服务',
  service_stopped: '停止服务',
  // env-mgmt（17：v0.7.1 包与扩展管理 +4，api-account-auth.md v2.6 173→177；
  // v0.8.1 B4 +env_package_exported，api v2.12 221→237）
  env_bootstrap: '完成环境安装后配置',
  env_config_updated: '保存环境配置',
  env_install_started: '开始安装环境',
  env_package_exported: '导出包清单',
  env_package_install_started: '开始安装包',
  env_package_task_finished: '结束包操作任务',
  env_package_uninstall_started: '开始卸载包',
  env_package_upgrade_started: '开始升级包',
  env_repo_configured: '配置软件仓库',
  env_service_disabled: '关闭环境服务自启',
  env_service_enabled: '开启环境服务自启',
  env_service_restarted: '重启环境服务',
  env_service_started: '启动环境服务',
  env_service_stopped: '停止环境服务',
  env_task_finished: '结束环境任务',
  env_uninstall_started: '开始卸载环境',
  env_upgrade_started: '开始升级环境',
  // env-mgmt v0.8.1 B5 补登（api-account-auth.md v2.12 §3.4，237→246）
  env_major_upgrade_started: '开始环境大版本升级',
  env_purge_uninstall_started: '开始卸载并删除环境数据',
  // env-mgmt PHP 多版本并存（api-account-auth.md v2.10 字典 199→212）
  env_php_version_install_started: '开始安装 PHP 版本',
  env_php_version_uninstall_started: '开始卸载 PHP 版本',
  // app-mgmt（10）
  app_health_updated: '修改健康检查设置',
  app_params_updated: '修改启动参数',
  app_service_disabled: '关闭应用自启',
  app_service_enabled: '开启应用自启',
  app_service_restarted: '重启应用服务',
  app_service_started: '启动应用服务',
  app_service_stopped: '停止应用服务',
  app_site_linked: '创建应用站点', // app-mgmt / docker-mgmt 双模块同码（字典单行登记）
  app_task_finished: '结束应用任务',
  app_task_started: '发起应用任务',
  // app-mgmt 一键部署应用目录（api-account-auth.md v2.8 字典 177→180）
  quick_deploy_app_created: '部署应用',
  quick_deploy_app_operated: '操作已部署应用',
  quick_deploy_app_removed: '移除已部署应用',
  // app-mgmt 一键部署增强（api-account-auth.md v2.10 字典 199→212）
  deploy_template_created: '新建自定义部署模板',
  deploy_template_deleted: '删除自定义部署模板',
  deploy_template_updated: '修改自定义部署模板',
  quick_deploy_app_backed_up: '备份已部署应用',
  quick_deploy_app_backup_deleted: '删除应用备份',
  quick_deploy_app_updated: '修改已部署应用配置',
  quick_deploy_app_upgraded: '升级已部署应用',
  // docker-mgmt（22+1：app_site_linked 见上，双模块同码单行）
  app_created: '新建面板应用',
  app_deleted: '删除面板应用',
  app_service_op: '操作面板应用服务',
  compose_down: '停止 Compose 项目',
  compose_project_created: '新建 Compose 项目',
  compose_project_deleted: '删除 Compose 项目',
  compose_restarted: '重启 Compose 项目',
  compose_up: '启动 Compose 项目',
  container_created: '新建容器',
  container_deleted: '删除容器',
  container_paused: '暂停容器',
  container_restarted: '重启容器',
  container_started: '启动容器',
  container_stopped: '停止容器',
  container_terminal_closed: '关闭容器终端',
  container_terminal_opened: '打开容器终端',
  container_unpaused: '取消暂停容器',
  image_built: '构建镜像', // v0.8.1 B5 补登（api-account-auth.md v2.12 §3.4，237→246）
  image_deleted: '删除镜像',
  image_pulled: '拉取镜像',
  network_created: '新建容器网络',
  network_deleted: '删除容器网络',
  volume_created: '新建数据卷',
  volume_deleted: '删除数据卷',
  // firewall（20：v1.2 防火墙增强 +12，api-account-auth.md v2.12 221→237）
  firewall_address_rule_created: '添加名单条目',
  firewall_address_rule_deleted: '删除名单条目',
  firewall_app_rule_created: '添加应用配置规则',
  firewall_app_rule_deleted: '删除应用配置规则',
  firewall_forward_rule_created: '添加端口转发规则',
  firewall_forward_rule_deleted: '删除端口转发规则',
  firewall_geo_rule_created: '添加地区封禁',
  firewall_geo_rule_deleted: '删除地区封禁',
  firewall_icmp_rule_created: '添加 ICMP 阻断',
  firewall_icmp_rule_deleted: '删除 ICMP 阻断',
  firewall_masquerade_disabled: '关闭地址伪装',
  firewall_masquerade_enabled: '开启地址伪装',
  firewall_outbound_rule_created: '添加出站规则',
  firewall_outbound_rule_deleted: '删除出站规则',
  firewall_rule_created: '添加端口规则',
  firewall_rule_deleted: '删除端口规则',
  firewall_service_rule_created: '添加服务规则',
  firewall_service_rule_deleted: '删除服务规则',
  firewall_zone_default_changed: '切换默认区域',
  firewall_zone_interface_changed: '调整网卡所属区域',
  // k8s-mgmt（5；v0.8.1 B5 补登，api-account-auth.md v2.12 §3.4，237→246）
  k8s_config_clear: '清除 Kubernetes 配置',
  k8s_config_save: '保存 Kubernetes 配置',
  k8s_pod_delete: '删除 Pod',
  k8s_restart: '重启工作负载',
  k8s_scale: '调整副本数',
  // migration（13；api-account-auth.md v2.13 增量 v2.13，B.2-8 字典 246→259，逐条抄录 api-migration.md v1.0 §3.4）
  migration_apply_started: '开始迁移',
  migration_apply_finished: '迁移任务结束',
  migration_rollback_started: '开始迁移回滚',
  migration_rollback_finished: '迁移回滚结束',
  migration_switch_started: '开始标准版切换',
  migration_switch_finished: '标准版切换结束',
  migration_switch_rollback_started: '开始标准版切换回滚',
  migration_switch_rollback_finished: '标准版切换回滚结束',
  migration_cleanup_started: '开始清理宝塔残留',
  migration_cleanup_finished: '清理宝塔残留结束',
  migration_cleanup_restore_started: '开始恢复宝塔残留',
  migration_cleanup_restore_finished: '恢复宝塔残留结束',
  migration_snapshots_pruned: '清理旧迁移快照',
  // server-security（23；api-account-auth.md v2.14 增量 v2.14，B.1 字典 259→282，逐条抄录 server-security-api.md v1.0 §3.4）
  sshd_config_updated: '保存 SSH 配置',
  ssh_key_added: '添加 SSH 公钥',
  ssh_key_deleted: '删除 SSH 公钥',
  ssh_key_permission_fixed: '修正 SSH 公钥权限',
  fail2ban_jail_updated: '保存 fail2ban sshd jail 参数',
  fail2ban_service_changed: 'fail2ban 服务操作',
  fail2ban_ban_removed: '解封 fail2ban 封禁 IP',
  system_user_created: '创建系统用户',
  system_user_deleted: '删除系统用户',
  system_user_locked: '锁定系统用户',
  system_user_unlocked: '解锁系统用户',
  system_user_password_reset: '重置系统用户密码',
  system_group_created: '创建系统用户组',
  system_group_deleted: '删除系统用户组',
  system_group_member_added: '添加系统用户组成员',
  system_group_member_removed: '移除系统用户组成员',
  sudo_grant_created: '新建 sudo 授权',
  sudo_grant_updated: '更新 sudo 授权',
  sudo_grant_deleted: '删除 sudo 授权',
  security_check_fixed: '一键修复安全巡检项',
  security_update_index_refreshed: '刷新软件源索引',
  security_task_created: '创建安全变更任务',
  security_task_finished: '安全变更任务结束'
})

export const AUDIT_ACTION_CODES: readonly string[] = Object.keys(AUDIT_ACTION_TEXT)

/** 字典安全取值：未知值（如后端透传的过渡态）原值展示、default 色 */
export function dictItem(
  map: Readonly<Record<string, DictItem>>,
  value: string
): DictItem {
  return map[value] ?? { label: value, tag: 'default' }
}

/** 布尔 tag（totpEnabled 等）：true=green / false=gray（PageSpec 第 3 节） */
export function boolTag(value: boolean, trueLabel: string, falseLabel: string): DictItem {
  return value ? { label: trueLabel, tag: 'success' } : { label: falseLabel, tag: 'default' }
}

/** 图标类型别名（菜单/按钮用） */
export type IconComponent = Component


/** dns_provider（v2.0 ⚠️A20/Gate 1 改判）：Cloudflare/阿里云 DNS/腾讯云 DNSPod */
export type DnsProvider = 'cloudflare' | 'aliyun' | 'dnspod'
export const DNS_PROVIDER: Record<DnsProvider, DictItem> = localized({
  cloudflare: { label: 'Cloudflare', tag: 'info' },
  aliyun: { label: '阿里云 DNS', tag: 'info' },
  dnspod: { label: '腾讯云 DNSPod', tag: 'info' }
})

/** env_type（env-mgmt v1.3 ⚠️A1/A16）：八环境目录（v1.1 +mongodb；v1.3 +node〔Node.js LTS，db-tools 轮 W2 同步〕；与池/DDL CHECK/api 四方 S8 同值） */
/** env_type（env-mgmt v1.3 ⚠️A1/A16/A18）：九环境目录（v1.1 +mongodb；v1.3 +node〔Node.js LTS，db-tools 轮 W2 同步〕；v1.5 +python〔发行版仓库包，app-mgmt 轮同步〕；与池/DDL CHECK/api 五方 S8 同值） */
export type EnvType =
  | 'nginx'
  | 'apache'
  | 'docker'
  | 'mysql'
  | 'redis'
  | 'php_fpm'
  | 'mongodb'
  | 'node'
  | 'python'
  | 'postgresql'
export const ENV_TYPE: Record<EnvType, DictItem> = localized({
  nginx: { label: 'nginx', tag: 'default' },
  apache: { label: 'Apache', tag: 'default' },
  docker: { label: 'Docker', tag: 'default' },
  mysql: { label: 'MySQL', tag: 'default' },
  redis: { label: 'Redis', tag: 'default' },
  php_fpm: { label: 'PHP-FPM', tag: 'default' },
  mongodb: { label: 'MongoDB', tag: 'default' },
  node: { label: 'Node.js', tag: 'default' },
  python: { label: 'Python', tag: 'default' },
  postgresql: { label: 'PostgreSQL', tag: 'default' }
})

/** env_task_action（⚠️A3/A5）：install=首装、upgrade=已装再装（升级幂等）、uninstall */
export type EnvTaskAction = 'install' | 'upgrade' | 'uninstall'
export const ENV_TASK_ACTION: Record<EnvTaskAction, DictItem> = localized({
  install: { label: '安装', tag: 'info' },
  upgrade: { label: '升级', tag: 'info' },
  uninstall: { label: '卸载', tag: 'warning' }
})

/** env_task_status（⚠️A3 四态机）：pending gray/running blue/succeeded green/failed red */
export type EnvTaskStatus = 'pending' | 'running' | 'succeeded' | 'failed'
export const ENV_TASK_STATUS: Record<EnvTaskStatus, DictItem> = localized({
  pending: { label: '等待中', tag: 'default' },
  running: { label: '执行中', tag: 'info' },
  succeeded: { label: '成功', tag: 'success' },
  failed: { label: '失败', tag: 'error' }
})

/** package_manager_family（⚠️A2 探测结论）：通道不可用=null 呈现 */
export type PackageManagerFamily = 'apt' | 'dnf' | 'yum'
export const PACKAGE_MANAGER_FAMILY: Record<PackageManagerFamily, DictItem> = localized({
  apt: { label: 'apt', tag: 'success' },
  dnf: { label: 'dnf', tag: 'success' },
  yum: { label: 'yum', tag: 'success' }
})

/** package_manager（v1.9 入池；v1.12 扩六值 +pecl）：npm / bun / pnpm / pip / distro / pecl——
 *  「包与扩展」页签的包管理器通道；distro 显示名「系统包管理器」，实际族（apt/dnf/yum）另取
 *  环境列表 channel.family；pecl 显示名「PECL 扩展」（仅 php_fpm，Debian/Ubuntu） */
export type PackageManager = 'npm' | 'bun' | 'pnpm' | 'pip' | 'distro' | 'pecl'
export const PACKAGE_MANAGER: Record<PackageManager, DictItem> = localized({
  npm: { label: 'npm', tag: 'default' },
  bun: { label: 'bun', tag: 'default' },
  pnpm: { label: 'pnpm', tag: 'default' },
  pip: { label: 'pip', tag: 'default' },
  distro: { label: '系统包管理器', tag: 'default' },
  pecl: { label: 'PECL 扩展', tag: 'default' }
})

/** 包任务的动作显示名（取值域复用 env_task_action，不另立枚举——v1.9）：
 *  install=「安装包」/ upgrade=「升级包」/ uninstall=「卸载包」 */
export const ENV_PACKAGE_TASK_ACTION: Record<EnvTaskAction, DictItem> = localized({
  install: { label: '安装包', tag: 'info' },
  upgrade: { label: '升级包', tag: 'info' },
  uninstall: { label: '卸载包', tag: 'warning' }
})

/** ---- db-tools 字典（api-db-tools.md 3.4；取值 = 04-business-enum.md 定稿，PageSpec db-tools 第 3 节颜色方案） ---- */

/** db_tool_type：phpmyadmin / mongo_express（D2 定稿，与池/api 三方 S8 同值；工具卡片标识与任务筛选） */
export type DbToolType = 'phpmyadmin' | 'mongo_express'
export const DB_TOOL_TYPE: Record<DbToolType, DictItem> = localized({
  phpmyadmin: { label: 'phpMyAdmin', tag: 'default' },
  mongo_express: { label: 'mongo-express', tag: 'default' }
})

/** db_tool_task_action：install / upgrade / uninstall（任务动作 Tag，Drawer） */
export type DbToolTaskAction = 'install' | 'upgrade' | 'uninstall'
export const DB_TOOL_TASK_ACTION: Record<DbToolTaskAction, DictItem> = localized({
  install: { label: '安装', tag: 'info' },
  upgrade: { label: '升级', tag: 'info' },
  uninstall: { label: '卸载', tag: 'warning' }
})

/** db_tool_task_status：pending / running / succeeded / failed（四态机 D-04；pending gray/running blue/succeeded green/failed red） */
export type DbToolTaskStatus = 'pending' | 'running' | 'succeeded' | 'failed'
export const DB_TOOL_TASK_STATUS: Record<DbToolTaskStatus, DictItem> = localized({
  pending: { label: '等待中', tag: 'default' },
  running: { label: '执行中', tag: 'info' },
  succeeded: { label: '成功', tag: 'success' },
  failed: { label: '失败', tag: 'error' }
})

/** bootstrap_status（v1.2 安装后配置就绪，⚠️A14 独立结果维度）：succeeded green/
 * failed orange（包已装故非红）/skipped gray；NULL=无引导步骤非枚举值不渲染。
 * 与 env_task_status 独立——任务 status 仍包操作四态，引导失败不改 succeeded。 */
export type BootstrapStatus = 'succeeded' | 'failed' | 'skipped'
export const BOOTSTRAP_STATUS: Record<BootstrapStatus, DictItem> = localized(
  {
    succeeded: { label: '已就绪', tag: 'success' },
    failed: { label: '引导失败', tag: 'warning' },
    skipped: { label: '跳过', tag: 'default' }
  },
  { skipped: 'status' }
)

/** app_task_action（app-mgmt D2 定稿 ⚠️A3）：创建/依赖安装/删除；服务操作为瞬时命令不占任务通道 */
export type AppTaskAction = 'create' | 'deps_install' | 'delete'
export const APP_TASK_ACTION: Record<AppTaskAction, DictItem> = localized({
  create: { label: '创建应用', tag: 'info' },
  deps_install: { label: '安装依赖', tag: 'info' },
  delete: { label: '删除应用', tag: 'warning' }
})

/** app_task_status（app-mgmt D2 定稿 ⚠️A3 四态机，与 env_task_status 同构）：pending gray/running blue/succeeded green/failed red */
export type AppTaskStatus = 'pending' | 'running' | 'succeeded' | 'failed'
export const APP_TASK_STATUS: Record<AppTaskStatus, DictItem> = localized({
  pending: { label: '等待中', tag: 'default' },
  running: { label: '执行中', tag: 'info' },
  succeeded: { label: '成功', tag: 'success' },
  failed: { label: '失败', tag: 'error' }
})

/** app_start_mode（ADR-033 四值）：Python=FastAPI 预设（venv 内 uvicorn 模板）/自定义命令（venv 内相对路径白名单）；
 *  Node=启动文件（项目内相对路径）/npm 脚本（npm run <脚本名>）。容器运行已下线（归容器管理「应用」页签）。 */
export type AppStartMode = 'preset_fastapi' | 'custom' | 'node_file' | 'npm_script'
export const APP_START_MODE: Record<AppStartMode, DictItem> = localized({
  preset_fastapi: { label: 'FastAPI 预设', tag: 'info' },
  custom: { label: '自定义命令', tag: 'default' },
  node_file: { label: '启动文件', tag: 'info' },
  npm_script: { label: 'npm 脚本', tag: 'default' }
})

/** app_runtime（ADR-033）：Python 项目（venv + 系统服务）/ Node 项目（PM2 托管） */
export type AppRuntime = 'python' | 'node'
export const APP_RUNTIME: Record<AppRuntime, DictItem> = localized({
  python: { label: 'Python', tag: 'info' },
  node: { label: 'Node', tag: 'default' }
})

/** deploy_app_status（api-app-mgmt.md v1.7 增量 v1.7；04-business-enum.md 入池）：
 *  已部署应用列表状态（实时推导，不落库）——运行中/部分运行/已停止/已丢失/不可用。 */
export type DeployAppStatus = 'running' | 'partial' | 'stopped' | 'missing' | 'unavailable'
export const DEPLOY_APP_STATUS: Record<DeployAppStatus, DictItem> = localized({
  running: { label: '运行中', tag: 'success' },
  partial: { label: '部分运行', tag: 'warning' },
  stopped: { label: '已停止', tag: 'default' },
  missing: { label: '已丢失', tag: 'error' },
  unavailable: { label: '不可用', tag: 'default' }
})

/** deploy_template_source（api-app-mgmt.md v1.8 入池；PageSpec v1.6 第 3 节）：
 *  模板卡片 / 行「来源」Tag——内置 green / 自定义 blue。 */
export type DeployTemplateSource = 'builtin' | 'custom'
export const DEPLOY_TEMPLATE_SOURCE: Record<DeployTemplateSource, DictItem> = localized({
  builtin: { label: '内置', tag: 'success' },
  custom: { label: '自定义', tag: 'info' }
})

/** deploy_app_task_action（api-app-mgmt.md v1.8 入池；PageSpec v1.6 第 3 节）：
 *  已部署应用变更任务动作（升级 / 备份）。 */
export type DeployAppTaskAction = 'upgrade' | 'backup'
export const DEPLOY_APP_TASK_ACTION: Record<DeployAppTaskAction, DictItem> = localized({
  upgrade: { label: '升级', tag: 'info' },
  backup: { label: '备份', tag: 'default' }
})

/** app_health_status（v0.7 C6，api-app-mgmt v1.6 D-19/D-20，与池/api/前端三方 S8 同值）：
 *  健康结论三态——unknown 含「未配置」与「尚未检查」两种情形（tooltip 说明）；
 *  结论为后台探测循环的内存结果，面板只检查不处置。 */
export type AppHealthStatus = 'healthy' | 'unhealthy' | 'unknown'
export const APP_HEALTH_STATUS: Record<AppHealthStatus, DictItem> = localized(
  {
    healthy: { label: '健康', tag: 'success' },
    unhealthy: { label: '异常', tag: 'error' },
    unknown: { label: '未知', tag: 'default' }
  },
  { healthy: 'status', unhealthy: 'status' }
)

/** docker_app_state（ADR-033）：面板应用实况聚合状态（非状态机，零持久化） */
export type DockerAppState = 'running' | 'stopped' | 'partial'
export const DOCKER_APP_STATE: Record<DockerAppState, DictItem> = localized({
  running: { label: '运行中', tag: 'success' },
  stopped: { label: '已停止', tag: 'default' },
  partial: { label: '部分运行', tag: 'warning' }
})

/** ---- migration 字典（api-migration.md v1.0 §3.4；取值 = 04-business-enum.md D2 定稿，PageSpec migration 第 3 节颜色方案） ---- */

/** migration_item_category：site_cert / database / cron_firewall / env_container（8 项 migration 定稿枚举之一，S8 与池同值） */
export type MigrationItemCategory = 'site_cert' | 'database' | 'cron_firewall' | 'env_container'
export const MIGRATION_ITEM_CATEGORY: Record<MigrationItemCategory, DictItem> = localized({
  site_cert: { label: '网站与证书', tag: 'default' },
  database: { label: '数据库', tag: 'default' },
  cron_firewall: { label: '计划任务与防火墙', tag: 'default' },
  env_container: { label: '环境与容器', tag: 'default' }
})

/** migration_item_feasibility：migratable green / manual orange / unmigratable red（PageSpec 第 3 节） */
export type MigrationItemFeasibility = 'migratable' | 'manual' | 'unmigratable'
export const MIGRATION_ITEM_FEASIBILITY: Record<MigrationItemFeasibility, DictItem> = localized({
  migratable: { label: '可迁移', tag: 'success' },
  manual: { label: '需人工', tag: 'warning' },
  unmigratable: { label: '不可迁移', tag: 'error' }
})

/** migration_source_state：present green / uninstalled orange / absent gray（PageSpec 第 3 节） */
export type MigrationSourceState = 'present' | 'uninstalled' | 'absent'
export const MIGRATION_SOURCE_STATE: Record<MigrationSourceState, DictItem> = localized({
  present: { label: '检测到宝塔面板', tag: 'success' },
  uninstalled: { label: '宝塔已卸载、仅余残留', tag: 'warning' },
  absent: { label: '未发现宝塔残留', tag: 'default' }
})

/** migration_task_action：apply / rollback / switch_standard / switch_standard_rollback / cleanup / cleanup_restore（无语义色，中性 Tag） */
export type MigrationTaskAction =
  | 'apply'
  | 'rollback'
  | 'switch_standard'
  | 'switch_standard_rollback'
  | 'cleanup'
  | 'cleanup_restore'
export const MIGRATION_TASK_ACTION: Record<MigrationTaskAction, DictItem> = localized({
  apply: { label: '迁移执行', tag: 'default' },
  rollback: { label: '迁移回滚', tag: 'default' },
  switch_standard: { label: '标准版切换', tag: 'default' },
  switch_standard_rollback: { label: '标准版切换回滚', tag: 'default' },
  cleanup: { label: '残留清理', tag: 'default' },
  cleanup_restore: { label: '残留清理恢复', tag: 'default' }
})

/** migration_task_status：pending gray / running blue / succeeded green / partial orange / failed red（PageSpec 第 3 节） */
export type MigrationTaskStatus = 'pending' | 'running' | 'succeeded' | 'partial' | 'failed'
export const MIGRATION_TASK_STATUS: Record<MigrationTaskStatus, DictItem> = localized({
  pending: { label: '等待执行', tag: 'default' },
  running: { label: '执行中', tag: 'info' },
  succeeded: { label: '成功', tag: 'success' },
  partial: { label: '部分成功', tag: 'warning' },
  failed: { label: '失败', tag: 'error' }
})

/** migration_item_result：succeeded green / failed red / skipped gray / manual orange（PageSpec 第 3 节） */
export type MigrationItemResult = 'succeeded' | 'failed' | 'skipped' | 'manual'
export const MIGRATION_ITEM_RESULT: Record<MigrationItemResult, DictItem> = localized({
  succeeded: { label: '成功', tag: 'success' },
  failed: { label: '失败', tag: 'error' },
  skipped: { label: '跳过', tag: 'default' },
  manual: { label: '需人工', tag: 'warning' }
})

/** migration_switch_conclusion：switchable green / manual orange / unsupported red（PageSpec 第 3 节） */
export type MigrationSwitchConclusion = 'switchable' | 'manual' | 'unsupported'
export const MIGRATION_SWITCH_CONCLUSION: Record<MigrationSwitchConclusion, DictItem> = localized({
  switchable: { label: '可以切换', tag: 'success' },
  manual: { label: '需要人工评估', tag: 'warning' },
  unsupported: { label: '不支持自动切换', tag: 'error' }
})

/** migration_cleanup_kind：service / autostart / directory / cron（PageSpec 第 3 节：无状态色约定 → default） */
export type MigrationCleanupKind = 'service' | 'autostart' | 'directory' | 'cron'
export const MIGRATION_CLEANUP_KIND: Record<MigrationCleanupKind, DictItem> = localized({
  service: { label: '面板服务', tag: 'default' },
  autostart: { label: '开机自启', tag: 'default' },
  directory: { label: '程序与数据目录', tag: 'default' },
  cron: { label: '面板计划任务', tag: 'default' }
})

/** ---- help 字典（api-help.md v1.0 §3.4；取值 = 04-business-enum.md D2 定稿，S8 与池同值） ---- */

/**
 * help_doc_category：9 值固定顺序（help_doc_category，S8 与池同值）。
 * 分类标题在页面一律取构建期 nav.<lang>.json 的 categories[].title——本字典标签供类型 / 测试对齐，页面不硬编码。
 * 无状态语义色约定（PageSpec help 第 3 节）→ default。
 */
export type HelpDocCategory =
  | 'quick_start'
  | 'module_manual'
  | 'reference'
  | 'error_codes'
  | 'faq'
  | 'troubleshooting'
  | 'security'
  | 'changelog'
  | 'migration'
export const HELP_DOC_CATEGORY: Record<HelpDocCategory, DictItem> = localized({
  quick_start: { label: '快速开始', tag: 'default' },
  module_manual: { label: '功能手册', tag: 'default' },
  reference: { label: 'CLI 与配置参考', tag: 'default' },
  error_codes: { label: '错误码大全', tag: 'default' },
  faq: { label: '常见问题', tag: 'default' },
  troubleshooting: { label: '排障指南', tag: 'default' },
  security: { label: '安全与权限', tag: 'default' },
  changelog: { label: '更新日志', tag: 'default' },
  migration: { label: '迁移指南', tag: 'default' }
})

/** help_doc_lang：zh-CN / en-US（面板帮助随既有 currentLang；官网由 URL 前缀决定） */
export type HelpLang = 'zh-CN' | 'en-US'
export const HELP_DOC_LANG: Record<HelpLang, DictItem> = localized({
  'zh-CN': { label: '简体中文', tag: 'default' },
  'en-US': { label: 'English', tag: 'default' }
})

/** help_site_theme：system / light / dark（官网主题三态，localStorage dougong-site-theme；面板帮助不适用） */
export type HelpSiteTheme = 'system' | 'light' | 'dark'
export const HELP_SITE_THEME: Record<HelpSiteTheme, DictItem> = localized({
  system: { label: '跟随系统', tag: 'default' },
  light: { label: '浅色', tag: 'default' },
  dark: { label: '深色', tag: 'default' }
})

/** ---- server-security 字典（server-security-api.md v1.0 §3.4；取值 = 04-business-enum.md 定稿） ---- */

/** ssh_permit_root_login：PermitRootLogin 取值域（表单下拉选项；生效值展示附 label） */
export type SshPermitRootLogin = 'yes' | 'no' | 'prohibit-password' | 'forced-commands-only'
export const SSH_PERMIT_ROOT_LOGIN: Record<SshPermitRootLogin, DictItem> = localized({
  yes: { label: '允许 root 登录（yes）', tag: 'warning' },
  no: { label: '禁止 root 登录（no）', tag: 'success' },
  'prohibit-password': { label: '禁止密码登录（prohibit-password）', tag: 'success' },
  'forced-commands-only': { label: '仅允许强制命令（forced-commands-only）', tag: 'info' }
})

/** ssh_key_type：authorized_keys 公钥类型白名单（7 值；列表 type 列与添加校验提示） */
export type SshKeyType =
  | 'ssh-ed25519'
  | 'ssh-rsa'
  | 'ecdsa-sha2-nistp256'
  | 'ecdsa-sha2-nistp384'
  | 'ecdsa-sha2-nistp521'
  | 'sk-ssh-ed25519@openssh.com'
  | 'sk-ecdsa-sha2-nistp256@openssh.com'
export const SSH_KEY_TYPE: Record<SshKeyType, DictItem> = localized({
  'ssh-ed25519': { label: 'ssh-ed25519', tag: 'default' },
  'ssh-rsa': { label: 'ssh-rsa', tag: 'default' },
  'ecdsa-sha2-nistp256': { label: 'ecdsa-sha2-nistp256', tag: 'default' },
  'ecdsa-sha2-nistp384': { label: 'ecdsa-sha2-nistp384', tag: 'default' },
  'ecdsa-sha2-nistp521': { label: 'ecdsa-sha2-nistp521', tag: 'default' },
  'sk-ssh-ed25519@openssh.com': { label: 'sk-ssh-ed25519@openssh.com', tag: 'default' },
  'sk-ecdsa-sha2-nistp256@openssh.com': { label: 'sk-ecdsa-sha2-nistp256@openssh.com', tag: 'default' }
})

/** security_check_status：巡检项逐项状态（pass green / info blue / risk red / unknown gray） */
export type SecurityCheckStatus = 'pass' | 'info' | 'risk' | 'unknown'
export const SECURITY_CHECK_STATUS: Record<SecurityCheckStatus, DictItem> = localized({
  pass: { label: '通过', tag: 'success' },
  info: { label: '提示', tag: 'info' },
  risk: { label: '风险', tag: 'error' },
  unknown: { label: '无法判定', tag: 'default' }
})

/** security_check_fix_result：巡检一键修复逐项结果（succeeded green / failed red / skipped gray / manual orange） */
export type SecurityCheckFixResult = 'succeeded' | 'failed' | 'skipped' | 'manual'
export const SECURITY_CHECK_FIX_RESULT: Record<SecurityCheckFixResult, DictItem> = localized({
  succeeded: { label: '修复成功', tag: 'success' },
  failed: { label: '修复失败', tag: 'error' },
  skipped: { label: '无需修复', tag: 'default' },
  manual: { label: '需人工处理', tag: 'warning' }
})

/** security_task_action：任务动作（列表/详情/筛选） */
export type SecurityTaskAction = 'fail2ban_install' | 'security_update_install'
export const SECURITY_TASK_ACTION: Record<SecurityTaskAction, DictItem> = localized({
  fail2ban_install: { label: 'fail2ban 安装', tag: 'default' },
  security_update_install: { label: '系统安全更新安装', tag: 'default' }
})

/** security_task_status：任务四态（pending gray / running blue / succeeded green / failed red） */
export type SecurityTaskStatus = 'pending' | 'running' | 'succeeded' | 'failed'
export const SECURITY_TASK_STATUS: Record<SecurityTaskStatus, DictItem> = localized({
  pending: { label: '等待执行', tag: 'default' },
  running: { label: '执行中', tag: 'info' },
  succeeded: { label: '成功', tag: 'success' },
  failed: { label: '失败', tag: 'error' }
})

/** security_task_package_result：任务逐包结果（类型别名加 Value 后缀，避免与 DTO 接口 SecurityTaskPackageResult 重名） */
export type SecurityTaskPackageResultValue = 'succeeded' | 'failed' | 'skipped'
export const SECURITY_TASK_PACKAGE_RESULT: Record<SecurityTaskPackageResultValue, DictItem> = localized({
  succeeded: { label: '成功', tag: 'success' },
  failed: { label: '失败', tag: 'error' },
  skipped: { label: '跳过', tag: 'default' }
})
