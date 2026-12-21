/**
 * monitoring api 层 —— 快照、趋势、进程、系统信息，以及布局、告警、进程信号、历史保留、
 * 通知渠道与发送记录。读接口两角色可用；写接口 admin 专属 + CSRF（http 层统一注入）。
 * v0.8.1 B1（api-monitoring.md v1.5）：metricsHistory +device/from/to；+processPriority；
 * +historyRetention / historyRetentionUpdate；+notifyChannel 六接口；+notifyLogList。
 */
import type {
  AlertRule,
  AlertRuleList,
  AlertRuleWrite,
  AlertsData,
  HistoryRetentionData,
  HistoryRetentionUpdateReq,
  HistoryRetentionUpdateResult,
  MetricsHistoryData,
  MetricsHistoryQuery,
  MetricsSnapshot,
  NotifyChannel,
  NotifyChannelCreateReq,
  NotifyChannelListData,
  NotifyChannelTestResult,
  NotifyChannelUpdateReq,
  NotifyLogListData,
  NotifyLogListQuery,
  MonitorLayoutData,
  ProcessPriorityBody,
  ProcessPriorityResult,
  ProcessSignalBody,
  ProcessSignalResult,
  ProcessesTopData,
  SystemInfoData
} from '@/types/monitoring'
import { request } from './http'

/** 实时快照（最新采样条目，含同源 processes；概览页 3s 轮询唯一数据源） */
export function metricsSnapshot(): Promise<MetricsSnapshot> {
  return request<MetricsSnapshot>('/monitoring/metrics/snapshot')
}

/**
 * 历史趋势（窗口 × 维度 × 口径 × 设备；仅进入/切换/刷新时拉取，无自动轮询——D-01）。
 * v1.5：scope 仅 dimension=cpu 携带；device 仅 dimension=disk / network 携带（否则 MON_003，api 层裁剪）；
 * from / to 仅 window=last_custom 携带（ISO-8601）。
 */
export function metricsHistory(q: MetricsHistoryQuery): Promise<MetricsHistoryData> {
  return request<MetricsHistoryData>('/monitoring/metrics/history', {
    query: {
      window: q.window,
      dimension: q.dimension,
      // scope 仅 dimension=cpu 时携带（D-04；其余维度携带即 MON_003）
      scope: q.dimension === 'cpu' ? q.scope : undefined,
      // device 仅 dimension=disk / network 时携带（v1.5 D-11）
      device: (q.dimension === 'disk' || q.dimension === 'network') ? q.device : undefined,
      // from / to 仅 window=last_custom 携带（v1.5；缺失 / 非法由页面预检拦截，服务端 MON_001 兜底）
      from: q.window === 'last_custom' ? q.from : undefined,
      to: q.window === 'last_custom' ? q.to : undefined
    }
  })
}

/**
 * TOP 进程单取（独立契约保留：概览页默认用快照内 processes 同源同响应；
 * panel-core 仪表盘/后续页面单取时经此 Action——PageSpec 第 2 节轮询纪律）。
 */
export function processesTop(): Promise<ProcessesTopData> {
  return request<ProcessesTopData>('/monitoring/processes/top')
}

/** 系统信息（静态 + 运行时长单响应；进入页面一次 + 60s 慢轮询） */
export function systemInfo(): Promise<SystemInfoData> {
  return request<SystemInfoData>('/monitoring/system/info')
}

/** 概览布局偏好（按用户读取；无偏好返回全显默认序） */
export function getMonitorLayout(): Promise<MonitorLayoutData> {
  return request<MonitorLayoutData>('/monitoring/layout')
}

/** 保存概览布局偏好（POST 走 CsrfGuard，http 层自动注入 token；返回归一化后的布局） */
export function saveMonitorLayout(data: MonitorLayoutData): Promise<MonitorLayoutData> {
  return request<MonitorLayoutData>('/monitoring/layout', { method: 'POST', body: data })
}

/** 告警规则列表（两角色可看） */
export function listAlertRules(): Promise<AlertRuleList> {
  return request<AlertRuleList>('/monitoring/alert/rules')
}

/** 当前告警与内存事件（两角色可看；事件最多 200 条，不落库） */
export function listAlerts(): Promise<AlertsData> {
  return request<AlertsData>('/monitoring/alerts')
}

/** 新增告警规则（管理员，POST 自动带 CSRF） */
export function createAlertRule(body: AlertRuleWrite): Promise<AlertRule> {
  return request<AlertRule>('/monitoring/alert/rule/create', { method: 'POST', body })
}

/** 修改告警规则（管理员） */
export function updateAlertRule(body: AlertRuleWrite & { id: number }): Promise<AlertRule> {
  return request<AlertRule>('/monitoring/alert/rule/update', { method: 'POST', body })
}

/** 删除告警规则（管理员） */
export function deleteAlertRule(id: number): Promise<{ id: number }> {
  return request<{ id: number }>('/monitoring/alert/rule/delete', { method: 'POST', body: { id } })
}

/** 向进程发 term 或 kill（管理员）。pid 与信号由调用方在确认后提交。 */
export function signalProcess(body: ProcessSignalBody): Promise<ProcessSignalResult> {
  return request<ProcessSignalResult>('/monitoring/process/signal', { method: 'POST', body })
}

/** ---- v0.8.1 B1（api v1.5）进程优先级 / 历史保留 / 通知渠道 / 发送记录 ---- */

/**
 * 调整进程 nice 值（管理员，POST+CSRF；api §4.7 D-14）。pid ≤ 1 或面板自身 → MON_012；
 * setpriority 失败 → MON_013（data.reason 错误摘要）——均由调用方分流并写审计。
 */
export function processPriority(body: ProcessPriorityBody): Promise<ProcessPriorityResult> {
  return request<ProcessPriorityResult>('/monitoring/process/priority', { method: 'POST', body })
}

/**
 * 历史保留设置当前值与落库概览（两角色；api D-13）。响应同时下发 devices:{disk,net} 设备清单
 * ——历史页「设备」下拉的数据源（Gate 1 订正 W-01）。
 */
export function historyRetention(): Promise<HistoryRetentionData> {
  return request<HistoryRetentionData>('/monitoring/history/retention')
}

/** 修改历史保留天数（管理员；整数 7~365，越界 AUTH_012；同值无操作成功；审计 monitoring_retention_changed） */
export function historyRetentionUpdate(
  req: HistoryRetentionUpdateReq
): Promise<HistoryRetentionUpdateResult> {
  return request<HistoryRetentionUpdateResult>('/monitoring/history/retention-update', {
    method: 'POST',
    body: req
  })
}

/** 通知渠道清单（两角色；上限 10 条不分页；config 只含非机密字段，secretSet 表达是否已设置机密） */
export function notifyChannelList(): Promise<NotifyChannelListData> {
  return request<NotifyChannelListData>('/monitoring/notify-channel/list')
}

/** 单条渠道（编辑回填；机密字段不回填——表单显示「已设置，留空则不修改」） */
export function notifyChannelDetail(channelId: number): Promise<NotifyChannel> {
  return request<NotifyChannel>('/monitoring/notify-channel/detail', { query: { channelId } })
}

/** 新增渠道（管理员；MON_010 上限 / MON_011 重名 / AUTH_012 逐字段） */
export function notifyChannelCreate(req: NotifyChannelCreateReq): Promise<{ id: number }> {
  return request<{ id: number }>('/monitoring/notify-channel/create', { method: 'POST', body: req })
}

/** 编辑渠道（管理员；type 不在请求体；secret 省略或空对象=保持原密文） */
export function notifyChannelUpdate(req: NotifyChannelUpdateReq): Promise<{ channelId: number }> {
  return request<{ channelId: number }>('/monitoring/notify-channel/update', {
    method: 'POST',
    body: req
  })
}

/** 删除渠道（管理员；发送记录不级联） */
export function notifyChannelDelete(channelId: number): Promise<{ channelId: number }> {
  return request<{ channelId: number }>('/monitoring/notify-channel/delete', {
    method: 'POST',
    body: { channelId }
  })
}

/** 发送测试消息（管理员；同步 1 次尝试、超时 10s；被停用的渠道同样可测；必写一条 kind=test 记录） */
export function notifyChannelTest(channelId: number): Promise<NotifyChannelTestResult> {
  return request<NotifyChannelTestResult>('/monitoring/notify-channel/test', {
    method: 'POST',
    body: { channelId }
  })
}

/** 发送记录分页检索（两角色；筛选 channelId / status / kind / from / to + 公共分页） */
export function notifyLogList(q: NotifyLogListQuery): Promise<NotifyLogListData> {
  return request<NotifyLogListData>('/monitoring/notify-log/list', {
    query: {
      channelId: q.channelId,
      status: q.status,
      kind: q.kind,
      from: q.from,
      to: q.to,
      page: q.page,
      pageSize: q.pageSize
    }
  })
}
