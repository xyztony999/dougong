/**
 * site-mgmt 写动作错误兜底分流（PageSpec 第 1 节错误处理；file-manager errors.ts 先例）。
 * 专项交互由调用方先截获（SITE_003 回滚 diff 弹窗 / SITE_010 基线冲突弹窗 /
 * SITE_005 existingSiteId 查看引导 / CERT_003 existingCertId 引导 / CERT_005 引用清单弹窗），
 * 其余码经本函数取文案；SITE_004 附 output（调用方以弹窗呈现并提示检查环境后重试，D-05）。
 * v1.8（v3.6）：SITE_027~032 / CERT_011 按 data.reason / data.hint 映射为自然语言（不暴露内部编码）。
 */
import { ApiError } from '@/api/http'
import { t } from '@/i18n'
import { WEB_SERVER, dictItem } from '@/types/enums'
import type { WebServer } from '@/types/enums'
import {
  CERT_ERROR_TEXT,
  SITE_ERROR_TEXT,
  fieldOfString,
  normalizeWebServer,
  webServerReasonText
} from '@/types/site'
import {
  certExportErrorText,
  migrationFailedView,
  migrationRejectText,
  ocspPrereqText
} from './webServerMeta'

export interface SiteActionErrorInfo {
  level: 'warning' | 'error'
  text: string
  /** SITE_004 data.output（配置已保存、重载失败——弹窗呈现） */
  output?: string
}

function backendLabel(raw: string): string {
  const ws: WebServer = normalizeWebServer(raw)
  return dictItem(WEB_SERVER, ws).label
}

export function siteActionError(e: unknown): SiteActionErrorInfo | null {
  if (!(e instanceof ApiError)) return null
  // v3.6 新增码：按 data.reason / data.hint 映射（SITE_029 附 backend）
  if (e.is('SITE_027')) {
    return { level: 'error', text: SITE_ERROR_TEXT['SITE_027'] ?? t('该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订') }
  }
  if (e.is('SITE_028')) {
    return { level: 'error', text: ocspPrereqText(e.data) }
  }
  if (e.is('SITE_029')) {
    const backend = fieldOfString(e.data, 'backend')
    return {
      level: 'error',
      text:
        backend !== null && backend !== ''
          ? t('当前 Web 服务器（{backend}）不支持该功能', { backend: backendLabel(backend) })
          : (SITE_ERROR_TEXT['SITE_029'] ?? t('当前 Web 服务器不支持该功能'))
    }
  }
  if (e.is('SITE_030')) {
    const mapped = webServerReasonText(fieldOfString(e.data, 'reason'))
    return {
      level: 'error',
      text:
        mapped !== ''
          ? t('所选 Web 服务器不可用：{reason}', { reason: mapped })
          : (SITE_ERROR_TEXT['SITE_030'] ?? t('所选 Web 服务器不可用'))
    }
  }
  if (e.is('SITE_031')) {
    return { level: 'error', text: migrationRejectText(e.data) }
  }
  if (e.is('SITE_032')) {
    return { level: 'error', text: migrationFailedView(e.data).text }
  }
  if (e.is('CERT_011')) {
    return { level: 'error', text: certExportErrorText(e.data) }
  }
  const text = SITE_ERROR_TEXT[e.code] ?? CERT_ERROR_TEXT[e.code]
  if (text === undefined) return null
  const output = fieldOfString(e.data, 'output')
  const reason = fieldOfString(e.data, 'reason')
  const detail = output !== null ? output : reason
  return {
    level: e.code === 'SITE_004' ? 'warning' : 'error',
    text: detail !== null ? t('{text}：{detail}', { text, detail }) : text,
    output: output !== null ? output : undefined
  }
}
