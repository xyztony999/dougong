/**
 * monitoring api 层 —— 快照、趋势、进程、系统信息，以及布局、告警和进程信号。
 * 读接口两角色可用；写接口带 CSRF。
 */
import type {
  AlertRule,
  AlertRuleList,
  AlertRuleWrite,
  AlertsData,
  MetricsHistoryData,
  MetricsHistoryQuery,
  MetricsSnapshot,
  MonitorLayoutData,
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

/** 历史趋势（窗口 × 维度 × 口径；仅进入/切换/刷新时拉取，无自动轮询——D-01） */
export function metricsHistory(q: MetricsHistoryQuery): Promise<MetricsHistoryData> {
  return request<MetricsHistoryData>('/monitoring/metrics/history', {
    query: {
      window: q.window,
      dimension: q.dimension,
      // scope 仅 dimension=cpu 时携带（D-04；其余维度携带即 MON_003）
      scope: q.dimension === 'cpu' ? q.scope : undefined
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
