/**
 * 应用健康检查呈现与前端预校验（PageSpec app-mgmt v1.4 4.3.1；api-app-mgmt v1.6
 * D-21 前端预校验——服务端 APP_017 权威校验不信任前端）。
 * 纯函数无 DOM 依赖，vitest 行为级覆盖。
 */
import { t } from '@/i18n'
import { formatDateTime } from '@/utils/format'
import type { AppHealthView } from '@/types/app'
import type { AppHealthStatus } from '@/types/enums'

/** 检查间隔取值域（秒；api HEALTH_INTERVAL_MIN/MAX，越界 APP_017 field=intervalSeconds） */
export const HEALTH_INTERVAL_MIN = 10
export const HEALTH_INTERVAL_MAX = 3600
/** 期望状态码取值域（api HEALTH_EXPECTED_STATUS 100~599） */
export const HEALTH_EXPECTED_STATUS_MIN = 100
export const HEALTH_EXPECTED_STATUS_MAX = 599
/** 检查间隔与期望状态码的缺省值（首次配置预填） */
export const HEALTH_INTERVAL_DEFAULT = 30
export const HEALTH_EXPECTED_STATUS_DEFAULT = 200

/**
 * 健康地址前端预校验（api D-21 前端侧同源收窄）：
 * ①必填；②以 http:// 或 https:// 开头；③主机限本机环回
 * 127.0.0.1 / localhost / [::1]（端口不限——允许探应用另开的本机端口）。
 * 返回错误文案；null=通过（不发请求的拦截只到这里，更深格式交服务端权威校验）。
 */
export function validateHealthUrl(raw: string): string | null {
  const url = raw.trim()
  if (url === '') return t('请填写健康地址')
  let parsed: URL
  try {
    parsed = new URL(url)
  } catch {
    return t('健康地址格式不正确，需以 http:// 或 https:// 开头')
  }
  if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
    return t('健康地址只能以 http:// 或 https:// 开头')
  }
  const host = parsed.hostname.toLowerCase()
  if (host !== '127.0.0.1' && host !== 'localhost' && host !== '[::1]' && host !== '::1') {
    return t('健康地址只能填本机地址（127.0.0.1 / localhost / [::1]）')
  }
  return null
}

/** 检查间隔预校验（10~3600 秒） */
export function validateHealthInterval(value: number | null): string | null {
  if (value == null) return t('请填写检查间隔')
  if (!Number.isFinite(value) || value < HEALTH_INTERVAL_MIN || value > HEALTH_INTERVAL_MAX) {
    return t('检查间隔须在 {min}~{max} 秒之间', { min: HEALTH_INTERVAL_MIN, max: HEALTH_INTERVAL_MAX })
  }
  return null
}

/** 期望状态码预校验（100~599） */
export function validateHealthExpectedStatus(value: number | null): string | null {
  if (value == null) return t('请填写期望状态码')
  if (!Number.isFinite(value) || value < HEALTH_EXPECTED_STATUS_MIN || value > HEALTH_EXPECTED_STATUS_MAX) {
    return t('期望状态码须在 {min}~{max} 之间', {
      min: HEALTH_EXPECTED_STATUS_MIN,
      max: HEALTH_EXPECTED_STATUS_MAX
    })
  }
  return null
}

/** APP_017 data.field → 前端表单字段键（其余字段交 errText 通道） */
export type HealthFieldKey = 'url' | 'intervalSeconds' | 'expectedStatus'

export function healthFieldKey(field: unknown): HealthFieldKey | null {
  if (field === 'url' || field === 'intervalSeconds' || field === 'expectedStatus') return field
  return null
}

/**
 * 「健康」列 tooltip 文案（PageSpec 4.1：已配置 → 最近检查时间·耗时 +（异常时）原因
 * + 检查间隔；未配置 → 按角色指路；已配置但尚无结论 → 等待第一次检查）。
 * readonly 无配置入口——文案指向联系管理员而非运维抽屉。
 */
export function healthTooltip(health: AppHealthView | null | undefined, isAdmin: boolean): string {
  if (health == null) return t('健康状态未能读取')
  if (!health.enabled) {
    return isAdmin
      ? t('未配置健康检查——到运维抽屉「健康检查」页签设置')
      : t('未配置健康检查，如需配置请联系管理员')
  }
  const lines: string[] = []
  if (health.checkedAt != null && health.checkedAt !== '') {
    const time = formatDateTime(health.checkedAt)
    lines.push(
      health.latencyMs != null
        ? t('最近检查 {time} · 耗时 {ms} ms', { time, ms: health.latencyMs })
        : t('最近检查 {time}', { time })
    )
  } else {
    return t('已配置，等待第一次检查')
  }
  if (health.status === 'unhealthy' && health.detail != null && health.detail !== '') {
    lines.push(t('原因：{detail}', { detail: health.detail }))
  }
  lines.push(t('每 {seconds} 秒检查一次', { seconds: health.intervalSeconds }))
  return lines.join('\n')
}

/** 「健康」列 Tag 配色（dict tag 同源：healthy=success / unhealthy=error / unknown=default） */
export function healthTagType(status: AppHealthStatus): 'success' | 'error' | 'default' {
  if (status === 'healthy') return 'success'
  if (status === 'unhealthy') return 'error'
  return 'default'
}

/** 健康异常时状态区的一句说明（只检查不处置——面板不会自动重启应用，⚠️A14） */
export function healthUnhealthyNote(): string {
  return t('面板只做检查，不会自动重启应用；可到「概要」或列表执行启动 / 重启。')
}
