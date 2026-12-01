import type { EnvApplyResult } from '@/types/env'
import type { EnvType } from '@/types/enums'

/** 品牌色：logo 底与卡片色条 */
export const ENV_ACCENT: Record<EnvType, string> = {
  nginx: '#009639',
  apache: '#d22128',
  docker: '#2496ed',
  mysql: '#4479a1',
  redis: '#dc382d',
  php_fpm: '#777bb4',
  mongodb: '#47a248',
  node: '#5fa04e',
  python: '#3776ab'
}

export function isRuntimeEnv(envType: EnvType): boolean {
  return envType === 'node' || envType === 'python'
}

/**
 * 卡片上的短版本：只留开头的数字段，丢掉发行版后缀。
 * 29.1.3-0ubuntu3-24.04.2 → 29.1.3；1.30.6-1~noble → 1.30.6
 */
export function shortEnvVersion(raw: string | null | undefined): string {
  if (raw == null) return ''
  const t = raw.trim()
  if (t === '') return ''
  const m = t.match(/^v?(\d+(?:\.\d+){1,3})/)
  return m ? m[1] : t
}

export function installedLabel(version: string | null | undefined): string {
  const short = shortEnvVersion(version)
  return short === '' ? '已安装' : `已安装 · ${short}`
}

/**
 * 数据库类环境（api-env-mgmt v1.8 W-10：切换到更旧版本时额外提示数据格式风险）。
 */
export function isDatabaseEnv(envType: EnvType): boolean {
  return envType === 'mysql' || envType === 'redis' || envType === 'mongodb'
}

/**
 * 切换版本确认弹层的新旧关系文案（versions[].relation，服务端计算——前端不自行推导
 * 版本先后；relation=null 不显示新旧提示、不虚构）。
 */
export function switchRelationNote(relation: 'newer' | 'same' | 'older' | null, envType: EnvType): string {
  if (relation === 'newer') return '这一版比当前版本新。'
  if (relation === 'same') return '这一版与当前版本相同。'
  if (relation === 'older') {
    const risk = isDatabaseEnv(envType) ? '降级可能导致数据格式不兼容，请先备份。' : ''
    return `注意：这一版比当前版本旧。${risk}`
  }
  return ''
}

/**
 * 保存生效失败警示条标题（PageSpec 4.2.9：按 apply.action 区分；action 缺失按
 * reload 口径兜底——failed 恒带 action，此形态契约外，取标题不空白即可）。
 */
export function applyFailedTitle(action: EnvApplyResult['action']): string {
  return action === 'restart' ? '配置已保存，但服务未能重启' : '配置已保存，但服务未能重新加载'
}

/** 生效成功 toast（PageSpec 4.2.9：applied 按 reload / restart 区分文案） */
export function appliedToastText(action: EnvApplyResult['action']): string {
  return action === 'restart' ? '已保存，服务已重启' : '已保存，服务已重新加载'
}

/** 生效跳过 toast（skipped：说明原因——无服务单元 / 服务未运行等，原因取服务端 apply.reason） */
export function skippedToastText(reason: string | null): string {
  return reason != null && reason !== '' ? `已保存。${reason}` : '已保存'
}
