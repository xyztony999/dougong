import type { EnvApplyResult } from '@/types/env'
import { t } from '@/i18n'
import type { EnvType } from '@/types/enums'

// 控制室视觉轮（v0.7.1）：原厂商色表已移入 EnvLogo.vue（VENDOR_INK，全前端唯一
// 写死 hex 的豁免处）——厂商色只作 logo 字形色，不再铺卡底/描卡边。

export function isRuntimeEnv(envType: EnvType): boolean {
  return envType === 'node' || envType === 'python'
}

/**
 * 环境来源维度中文/英文标签（api-env-mgmt v1.14 B.2-1）：
 * external_bt=外部（宝塔装） / standard=标准版；null/undefined 不显示。
 */
export function envSourceLabel(source: 'external_bt' | 'standard' | null | undefined): string {
  if (source === 'external_bt') return t('外部（宝塔装）')
  if (source === 'standard') return t('标准版')
  return ''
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
  return short === '' ? t('已安装') : t('已安装 · {version}', { version: short })
}

/**
 * 数据库类环境（api-env-mgmt v1.8 W-10：切换到更旧版本时额外提示数据格式风险）。
 */
export function isDatabaseEnv(envType: EnvType): boolean {
  return envType === 'mysql' || envType === 'redis' || envType === 'mongodb' || envType === 'postgresql'
}

/**
 * 切换版本确认弹层的新旧关系文案（versions[].relation，服务端计算——前端不自行推导
 * 版本先后；relation=null 不显示新旧提示、不虚构）。
 */
export function switchRelationNote(relation: 'newer' | 'same' | 'older' | null, envType: EnvType): string {
  if (relation === 'newer') return t('这一版比当前版本新。')
  if (relation === 'same') return t('这一版与当前版本相同。')
  if (relation === 'older') {
    if (isDatabaseEnv(envType)) {
      return t('注意：这一版比当前版本旧。{risk}', {
        risk: t('降级可能导致数据格式不兼容，请先备份。')
      })
    }
    return t('注意：这一版比当前版本旧。')
  }
  return ''
}

/**
 * 保存生效失败警示条标题（PageSpec 4.2.9：按 apply.action 区分；action 缺失按
 * reload 口径兜底——failed 恒带 action，此形态契约外，取标题不空白即可）。
 */
export function applyFailedTitle(action: EnvApplyResult['action']): string {
  return action === 'restart' ? t('配置已保存，但服务未能重启') : t('配置已保存，但服务未能重新加载')
}

/** 生效成功 toast（PageSpec 4.2.9：applied 按 reload / restart 区分文案） */
export function appliedToastText(action: EnvApplyResult['action']): string {
  return action === 'restart' ? t('已保存，服务已重启') : t('已保存，服务已重新加载')
}

/** 生效跳过 toast（skipped：说明原因——无服务单元 / 服务未运行等，原因取服务端 apply.reason） */
export function skippedToastText(reason: string | null): string {
  return reason != null && reason !== '' ? t('已保存。{reason}', { reason }) : t('已保存')
}
