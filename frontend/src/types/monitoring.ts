/**
 * monitoring 业务类型 —— 与 api-monitoring.md v1.2 请求/响应字段逐字对齐（F02）。
 * D-08（采集失败不虚构数据）：快照/系统信息失败字段 null + degraded/errors 标注，
 * 指标组与叶子字段均可空；进程清单整体失败走 MON_004，而单项 cpuPercent/memBytes
 * 亦可空（无基线/单进程读取失败，backend *float64/*uint64）——两层降级并存。
 * v1.1 C4：net 组 +interfaces[] 逐网卡速率（D-09 所列网卡=物理网卡，合计=各行有值项之和 I-09）。
 */
import { t, translatedRecord } from '@/i18n'
import type { MetricDimension, MetricScope, MetricWindow } from './enums'

/** 错误码标识（MON_001~004 为原查询码；MON_005~008 为 v0.8 告警与进程信号） */
export type MonitorErrorCode =
  | 'MON_001'
  | 'MON_002'
  | 'MON_003'
  | 'MON_004'
  | 'MON_005'
  | 'MON_006'
  | 'MON_007'
  | 'MON_008'

/**
 * 页面级兜底文案（PageSpec 第 1 节错误处理行）：
 * MON_001/002/003 正常 UI 由选择器约束不会触发（R-14 服务端兜底）；MON_004 为空态非提示流。
 */
export const MON_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  MON_001: '查询参数非法：时间窗口不在支持范围内',
  MON_002: '查询参数非法：指标维度不在支持范围内',
  MON_003: '查询参数非法：统计方式仅 CPU 维度可用',
  MON_005: '告警规则不存在',
  MON_006: '不能向这个进程发信号（PID 过小，或是面板自己）',
  MON_007: '结束进程失败，进程可能已经退出或系统拒绝',
  MON_008: '告警规则已达上限（20 条）'
})

/** ---- GET /monitoring/metrics/snapshot（api 4.1.4） ---- */

/**
 * TOP 进程项（I-06：≤10、按 cpuPercent 降序）。cpuPercent/memBytes 可空——
 * null = 该进程本轮读取失败或无基线（新进程首轮无 CPU 基线必 null，常态可达；
 * backend service/monitoring/types.go ProcessInfo 为 *float64/*uint64，D-08 不虚构默认值）；
 * 进程清单整体采集失败走 MON_004（区别于字段级降级）。
 */
export interface ProcessItem {
  pid: number
  name: string
  cpuPercent: number | null
  memBytes: number | null
}

export interface DiskCapacityItem {
  mount: string
  totalBytes: number | null
  usedBytes: number | null
}

/**
 * 网卡明细项（v1.1 C4，api D-09）：name=系统接口名（服务端按名称稳定排序，前端 rowKey=name
 * 原位刷新）；upBps/downBps 可空——新加入网卡首轮无基线、计数回绕、单块网卡回采失败
 * （不虚构 0，Card B-1 空值「—」）。合计 net.upBps/downBps=各行有值项之和（I-09）。
 */
export interface NetInterfaceItem {
  name: string
  upBps: number | null
  downBps: number | null
}

export interface MetricsSnapshot {
  /** 采样时间戳（ISO-8601 UTC，本地时区展示不改写原值） */
  ts: string
  /** 本轮存在采集失败指标（D-08；页面横幅） */
  degraded: boolean
  cpu: { totalPercent: number | null; perCore: number[] | null } | null
  memory: { usedBytes: number | null; totalBytes: number | null; usedPercent: number | null } | null
  disk: {
    capacity: DiskCapacityItem[] | null
    ioReadBps: number | null
    ioWriteBps: number | null
  } | null
  net: {
    upBps: number | null
    downBps: number | null
    /** 逐网卡速率清单（v1.1 D-09；所列网卡=物理网卡）：null=整轮网络采集失败；[]=没有可列示的网卡 */
    interfaces: NetInterfaceItem[] | null
  } | null
  load: { l1: number | null; l5: number | null; l15: number | null } | null
  /** 最新 TOP 清单（快照页一次取全，避免快照与 TOP 两次轮询错拍，api 4.1.4） */
  processes: ProcessItem[] | null
}

/** ---- GET /monitoring/metrics/history（api 4.1.4；D-03 统一形状） ---- */

export interface MetricsHistoryQuery {
  window: MetricWindow
  dimension: MetricDimension
  /** 省略时默认 total；仅 dimension=cpu 合法（D-04，api 层按此裁剪发送） */
  scope?: MetricScope
}

/** 序列点：v=null 表达该分钟缺失（采样失败/未覆盖，D-03；前端断线不插值） */
export interface MetricPoint {
  ts: string
  v: number | null
}

/** series 单位（api series 契约；同一 dimension 内 unit 一致） */
export type MetricUnit = 'percent' | 'bytes' | 'bps' | 'value'

export interface MetricSeries {
  /** key 规范：cpu_total / cpu_core_{n} / memory_used / disk_capacity:{mount} / disk_io_read|write / network_up|down / load_1m|5m|15m */
  key: string
  label: string
  unit: MetricUnit
  points: MetricPoint[]
}

export interface MetricsHistoryData {
  window: MetricWindow
  dimension: MetricDimension
  scope: MetricScope
  /** 窗口内最早有效点（重启清零边界，ADR-014；无数据 null） */
  startTime: string | null
  /** 窗口内存在 v=null 点或未被数据完整覆盖 */
  partial: boolean
  series: MetricSeries[]
}

/** ---- GET /monitoring/processes/top（api 4.1.4；独立契约，概览页默认不调用） ---- */

export interface ProcessesTopData {
  ts: string
  processes: ProcessItem[]
}

/** ---- GET /monitoring/system/info（api 4.2.4；准静态实时投影） ---- */

export interface SystemInfoFieldError {
  field: string
  reason: string
}

export interface SystemInfoData {
  distro: string | null
  kernel: string | null
  hostname: string | null
  uptimeSeconds: number | null
  /** 部分获取失败清单（D-08：失败字段 null + errors，不虚构默认值） */
  errors: SystemInfoFieldError[] | null
}

/** ---- Card B-1 网卡明细（v1.1 C4；PageSpec admin/readonly Card B-1 降级三态的判定源） ---- */

/** 网卡明细呈现三态（api 4.1.4 snapshot net.interfaces[] 语义） */
export type NicListView =
  | { kind: 'items'; rows: NetInterfaceItem[] }
  /** interfaces=[]：没有可列示的网卡——只显示合计行，不渲染明细表 */
  | { kind: 'empty' }
  /** interfaces=null（或 net 组整体缺失）：整轮网络采集失败——合计与明细均「—」 */
  | { kind: 'failed' }

/** net 组 → 网卡明细视图（null 与 [] 语义分明，判空写 x != null——后端 JSON null 非 undefined） */
export function nicListView(net: MetricsSnapshot['net'] | undefined): NicListView {
  if (net == null) return { kind: 'failed' }
  if (net.interfaces == null) return { kind: 'failed' }
  if (net.interfaces.length === 0) return { kind: 'empty' }
  return { kind: 'items', rows: net.interfaces }
}

/** ---- 概览布局偏好（api v1.3：GET/POST /monitoring/layout，按用户存取） ---- */

export type MonitorCardID = 'compute' | 'storage' | 'system' | 'processes'
export type MonitorModuleID = 'sites' | 'databases' | 'containers' | 'apps' | 'envs'

export interface MonitorLayoutItem {
  id: string
  hidden: boolean
  /** 缺省=系统卡。note=说明卡，shortcut=快捷入口 */
  kind?: 'note' | 'shortcut'
  title?: string
  body?: string
  /** shortcut 的页面路径 */
  target?: string
}

/** 说明卡上限与字数，与服务端 layoutNoteMax / layoutTitleMaxRunes / layoutBodyMaxRunes 同值 */
export const MONITOR_NOTE_MAX = 8
export const MONITOR_NOTE_TITLE_MAX = 32
export const MONITOR_NOTE_BODY_MAX = 500

type LocalizedItem = { label?: string; hint?: string }

/** 把列表项的 label/hint 换成 getter：访问时经 t(中文原文) 取当前语言（切语言自动生效） */
function localizedItems<T extends LocalizedItem>(items: T[]): T[] {
  for (const item of items) {
    for (const key of ['label', 'hint'] as const) {
      const source = item[key]
      if (typeof source !== 'string') continue
      Object.defineProperty(item, key, {
        enumerable: true,
        configurable: true,
        get(): string {
          return t(source)
        }
      })
    }
  }
  return items
}

/** 可钉到概览的页面（target、id 与服务端 layoutShortcuts 同源同值） */
export const MONITOR_SHORTCUTS: ReadonlyArray<{ target: string; id: string; label: string }> =
  localizedItems<{ target: string; id: string; label: string }>([
    { target: '/monitoring/history', id: 'smonitoringhistory', label: '历史趋势' },
    { target: '/sites', id: 'ssites', label: '网站管理' },
    { target: '/certificates', id: 'scertificates', label: 'SSL 证书' },
    { target: '/databases', id: 'sdatabases', label: '数据库' },
    { target: '/db-tools', id: 'sdbtools', label: '数据库工具' },
    { target: '/docker', id: 'sdocker', label: '容器管理' },
    { target: '/files', id: 'sfiles', label: '文件管理' },
    { target: '/files/trash', id: 'sfilestrash', label: '回收站' },
    { target: '/services', id: 'sservices', label: '服务管理' },
    { target: '/firewall', id: 'sfirewall', label: '防火墙' },
    { target: '/cron', id: 'scron', label: '计划任务' },
    { target: '/cron/backup', id: 'scronbackup', label: '备份' },
    { target: '/env', id: 'senv', label: '环境管理' },
    { target: '/settings', id: 'ssettings', label: '面板设置' },
    { target: '/about', id: 'sabout', label: '关于' },
    { target: '/users', id: 'susers', label: '用户管理' },
    { target: '/sessions', id: 'ssessions', label: '在线会话' },
    { target: '/audit-logs', id: 'sauditlogs', label: '审计日志' }
  ])

export function shortcutLabel(target: string | undefined): string {
  return MONITOR_SHORTCUTS.find((s) => s.target === target)?.label ?? target ?? t('快捷入口')
}

export interface MonitorLayoutData {
  v: number
  cards: MonitorLayoutItem[]
  modules: MonitorLayoutItem[]
}

/** 卡片注册表（id → 卡名/说明；顺序=默认展示顺序，与服务端 layoutCardIDs 同源同值） */
export const MONITOR_CARDS: ReadonlyArray<{ id: MonitorCardID; label: string; hint: string }> =
  localizedItems<{ id: MonitorCardID; label: string; hint: string }>([
    { id: 'compute', label: '算力', hint: 'CPU、内存与负载' },
    { id: 'storage', label: '存储与网络', hint: '磁盘容量、IO 与网卡明细' },
    { id: 'system', label: '系统信息', hint: '发行版、内核、主机名与运行时长' },
    { id: 'processes', label: 'TOP 进程', hint: '按 CPU 排序的进程列表' }
  ])

/** 统计条模块入口注册表（隐藏≠权限变更：仅隐藏概览上的统计块与直达链接） */
export const MONITOR_MODULES: ReadonlyArray<{ id: MonitorModuleID; label: string }> =
  localizedItems<{ id: MonitorModuleID; label: string }>([
    { id: 'sites', label: '网站' },
    { id: 'databases', label: '数据库' },
    { id: 'containers', label: '容器' },
    { id: 'apps', label: '项目' },
    { id: 'envs', label: '环境' }
  ])

/** ---- v0.8 告警规则与当前告警 ---- */

export type AlertMetric = 'cpu' | 'mem' | 'disk' | 'load'
export type AlertEventKind = 'open' | 'close'
export type ProcessSignalName = 'term' | 'kill'

/** 指标说明。cpu/mem/disk 的阈值是百分比；load 是 1 分钟负载原值。 */
export const ALERT_METRICS: ReadonlyArray<{ value: AlertMetric; label: string; percent: boolean }> =
  localizedItems<{ value: AlertMetric; label: string; percent: boolean }>([
    { value: 'cpu', label: 'CPU 使用率', percent: true },
    { value: 'mem', label: '内存使用率', percent: true },
    { value: 'disk', label: '磁盘使用率', percent: true },
    { value: 'load', label: '1 分钟负载', percent: false }
  ])

export interface AlertRule {
  id: number
  metric: AlertMetric
  threshold: number
  durationMinutes: number
  enabled: boolean
  updatedAt: string
}

export interface AlertRuleList {
  rules: AlertRule[]
}

export interface AlertRuleWrite {
  id?: number
  metric: AlertMetric
  threshold: number
  durationMinutes: number
  enabled: boolean
}

export interface ActiveAlert {
  ruleId: number
  metric: AlertMetric
  threshold: number
  durationMinutes: number
  value: number
  mount?: string
  since: string
  message: string
}

export interface AlertEvent {
  id: number
  ruleId: number
  metric: AlertMetric
  kind: AlertEventKind
  value: number
  threshold: number
  at: string
  message: string
}

export interface AlertsData {
  active: ActiveAlert[]
  events: AlertEvent[]
}

export interface ProcessSignalBody {
  pid: number
  signal: ProcessSignalName
}

export interface ProcessSignalResult {
  pid: number
  signal: ProcessSignalName
}

export function alertMetricLabel(metric: string): string {
  return ALERT_METRICS.find((item) => item.value === metric)?.label ?? metric
}
