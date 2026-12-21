/**
 * v0.8.1 B3 site-mgmt 纯函数（PageSpec site-mgmt v1.8；api-site-mgmt.md v3.6 D-32~D-37）：
 * - 安全响应头逐项自定义：四项规范顺序 / 默认值 / 取值白名单校验 / 表单行归一 / items 提交载荷 /
 *   结果 toast 汇总 / AUTH_012 字段定位；
 * - TLS 与 OCSP：表单初始化 / 协议固定序 / 套件预设与 custom 校验 / 提交载荷 / 错误原因映射；
 * - 未加载配置块迁移：SITE_031 八 reason / SITE_032 失败 / warnings 文案映射；
 * - 证书导出：CERT_011 三 reason 映射。
 */
import { t } from '@/i18n'
import type { TlsCipherPreset, TlsProtocol } from '@/types/enums'
import type {
  SecurityHeadersRequestItem,
  SecurityHeadersResult,
  SiteSecurityHeaderItem,
  SiteSecurityHeaders,
  SiteTlsRequest,
  TlsState
} from '@/types/site'
import { fieldOfString } from '@/types/site'

/** ---- 安全响应头（D-33） ---- */

export const SECURITY_HEADER_ORDER: readonly string[] = [
  'Strict-Transport-Security',
  'X-Content-Type-Options',
  'X-Frame-Options',
  'Referrer-Policy'
]

export const SECURITY_HEADER_VALUE_MAX = 256

export const SECURITY_HEADER_DEFAULTS: Readonly<Record<string, string>> = {
  'Strict-Transport-Security': 'max-age=31536000',
  'X-Content-Type-Options': 'nosniff',
  'X-Frame-Options': 'SAMEORIGIN',
  'Referrer-Policy': 'strict-origin-when-cross-origin'
}

export const HSTS_VALUE_RE = /^max-age=[0-9]+(\s*;\s*includeSubDomains)?(\s*;\s*preload)?$/
export const X_CONTENT_TYPE_OPTIONS: readonly string[] = ['nosniff']
export const X_FRAME_OPTIONS: readonly string[] = ['DENY', 'SAMEORIGIN']
export const REFERRER_POLICY_OPTIONS: readonly string[] = [
  'no-referrer',
  'no-referrer-when-downgrade',
  'origin',
  'origin-when-cross-origin',
  'same-origin',
  'strict-origin',
  'strict-origin-when-cross-origin',
  'unsafe-url'
]

/** 响应头中文说明（行标题；英文名并列小字由组件以 name 原样呈现） */
export function securityHeaderLabel(name: string): string {
  switch (name) {
    case 'Strict-Transport-Security':
      return t('强制 HTTPS 访问')
    case 'X-Content-Type-Options':
      return t('禁止类型嗅探')
    case 'X-Frame-Options':
      return t('防嵌入页面')
    case 'Referrer-Policy':
      return t('来源策略')
    default:
      return name
  }
}

/** 取值控件形态：HSTS 为输入框，其余三项为白名单下拉 */
export function securityHeaderControl(name: string): 'text' | 'select' {
  return name === 'Strict-Transport-Security' ? 'text' : 'select'
}

/** 下拉选项（按头名白名单；非下拉头返回空数组） */
export function securityHeaderOptions(name: string): readonly string[] {
  if (name === 'X-Content-Type-Options') return X_CONTENT_TYPE_OPTIONS
  if (name === 'X-Frame-Options') return X_FRAME_OPTIONS
  if (name === 'Referrer-Policy') return REFERRER_POLICY_OPTIONS
  return []
}

/** 从 detail.securityHeaders 归一四项（固定顺序；旧后端缺 items 时由 HSTS 状态兜底，不虚构已写入项） */
export function securityHeaderItemsOf(sh: SiteSecurityHeaders): SiteSecurityHeaderItem[] {
  const byName = new Map<string, SiteSecurityHeaderItem>()
  for (const it of sh.items ?? []) byName.set(it.name, it)
  return SECURITY_HEADER_ORDER.map((name) => {
    const hit = byName.get(name)
    if (hit !== undefined) return hit
    if (name === 'Strict-Transport-Security' && sh.enabled) {
      return {
        name,
        value: SECURITY_HEADER_DEFAULTS[name],
        enabled: true,
        managed: sh.panelManaged
      }
    }
    return { name, value: null, enabled: false, managed: false }
  })
}

export interface SecurityHeaderFormRow {
  name: string
  enabled: boolean
  /** 编辑器当前取值（value=null 时以默认值作为初始编辑值，不虚构已写入状态） */
  value: string
  /** 后端读到的 managed（面板形态 add_header） */
  managed: boolean
  /** managed=false 且有值 → 手工配置（保留）：开关与取值禁用、保存时原样回传 */
  manual: boolean
}

export function securityHeaderFormFromDetail(sh: SiteSecurityHeaders): SecurityHeaderFormRow[] {
  return securityHeaderItemsOf(sh).map((it) => ({
    name: it.name,
    enabled: it.enabled,
    value: it.value ?? SECURITY_HEADER_DEFAULTS[it.name] ?? '',
    managed: it.managed,
    manual: it.managed === false && it.value !== null && it.value !== ''
  }))
}

export interface SecurityHeaderErrors {
  /** 按头名索引的行下内联错误 */
  rows: Record<string, string>
  /** 非行级错误（通用提示） */
  general: string | null
}

export function validateSecurityHeaderRows(rows: readonly SecurityHeaderFormRow[]): SecurityHeaderErrors {
  const out: SecurityHeaderErrors = { rows: {}, general: null }
  for (const row of rows) {
    if (row.manual) continue // 手工配置行原样保留，不校验不改写
    const v = row.value.trim()
    let msg: string | null = null
    if (v === '') {
      msg = t('取值不能为空')
    } else if (v.length > SECURITY_HEADER_VALUE_MAX) {
      msg = t('取值长度不能超过 {max} 个字符', { max: SECURITY_HEADER_VALUE_MAX })
    } else if (/[\u0000-\u001f\u007f]/.test(v)) {
      msg = t('取值不能包含控制字符或换行')
    } else if (row.name === 'Strict-Transport-Security') {
      if (!HSTS_VALUE_RE.test(v)) {
        msg = t('Strict-Transport-Security 取值须为 max-age=数字，可附 ; includeSubDomains / ; preload')
      }
    } else if (row.name === 'X-Content-Type-Options') {
      if (!X_CONTENT_TYPE_OPTIONS.includes(v)) msg = t('X-Content-Type-Options 仅支持 nosniff')
    } else if (row.name === 'X-Frame-Options') {
      if (!X_FRAME_OPTIONS.includes(v)) msg = t('X-Frame-Options 仅支持 DENY 或 SAMEORIGIN')
    } else if (row.name === 'Referrer-Policy') {
      if (!REFERRER_POLICY_OPTIONS.includes(v)) msg = t('Referrer-Policy 取值不在允许列表中')
    }
    if (msg !== null) out.rows[row.name] = msg
  }
  return out
}

/** 提交载荷（四项全量期望集；手工配置行按读到的 name/value/enabled 原样回传） */
export function securityHeaderPayload(
  rows: readonly SecurityHeaderFormRow[]
): SecurityHeadersRequestItem[] {
  return rows.map((row) => {
    if (row.manual) {
      return { name: row.name, value: row.value, enabled: row.enabled }
    }
    const trimmed = row.value.trim()
    const value = trimmed === '' ? (SECURITY_HEADER_DEFAULTS[row.name] ?? '') : trimmed
    return { name: row.name, value, enabled: row.enabled }
  })
}

/** 保存结果 toast 汇总（applied/updated/removed 全空 → 未检测到变化；kept 追加保留说明） */
export function securityHeadersSaveToast(r: SecurityHeadersResult): string {
  const applied = r.applied ?? []
  const updated = r.updated ?? []
  const removed = r.removed ?? []
  const kept = r.kept ?? []
  const noChange = applied.length === 0 && updated.length === 0 && removed.length === 0
  let text = noChange
    ? t('未检测到变化')
    : t('安全响应头已保存：新增 {applied} 项、更新 {updated} 项、移除 {removed} 项', {
        applied: applied.length,
        updated: updated.length,
        removed: removed.length
      })
  if (kept.length > 0) {
    text += t('；手工编写的 {names} 已保留', { names: kept.join(t('、')) })
  }
  return text
}

/** AUTH_012 data.fields → 行错误（field=items[i].value / items[i].name）或通用错误 */
export function securityHeaderFieldErrors(
  data: unknown,
  rows: readonly SecurityHeaderFormRow[]
): SecurityHeaderErrors {
  const out: SecurityHeaderErrors = { rows: {}, general: null }
  if (typeof data !== 'object' || data === null) return out
  const fields = (data as { fields?: unknown }).fields
  if (!Array.isArray(fields)) return out
  for (const f of fields) {
    if (typeof f !== 'object' || f === null) continue
    const field = (f as { field?: unknown }).field
    const msg = (f as { message?: unknown }).message
    if (typeof msg !== 'string' || msg === '') continue
    if (typeof field === 'string') {
      const m = /^items\[(\d+)\]\./.exec(field)
      const idx = m !== null ? Number(m[1]) : -1
      if (idx >= 0 && idx < rows.length) {
        out.rows[rows[idx].name] = msg
        continue
      }
    }
    if (out.general === null) out.general = msg
  }
  return out
}

/** ---- TLS 与 OCSP（D-34） ---- */

export const TLS_CIPHER_STRING_RE = /^[A-Za-z0-9:_\-!+.,= ]{1,512}$/

export const TLS_PROTOCOL_ORDER: readonly TlsProtocol[] = ['tls12', 'tls13']

export interface TlsFormState {
  protocols: TlsProtocol[]
  /** 'config' = 沿用配置文件（未改动，不提交 cipherPreset） */
  cipherPreset: TlsCipherPreset | 'config'
  cipherString: string
  ocspStapling: boolean
}

export function orderedTlsProtocols(list: readonly TlsProtocol[]): TlsProtocol[] {
  const set = new Set<TlsProtocol>(list)
  return TLS_PROTOCOL_ORDER.filter((p) => set.has(p))
}

export function tlsFormFromState(tls: TlsState): TlsFormState {
  return {
    protocols: orderedTlsProtocols(tls.protocols),
    cipherPreset: tls.cipherPreset,
    cipherString: tls.cipherString ?? '',
    ocspStapling: tls.ocspStapling.enabled
  }
}

export function protocolsSourceText(source: TlsState['protocolsSource']): string {
  switch (source) {
    case 'panel':
      return t('由面板设置')
    case 'config':
      return t('配置文件中手工设置')
    default:
      return t('未显式配置（nginx 默认）')
  }
}

export function cipherPresetText(preset: TlsState['cipherPreset']): string {
  switch (preset) {
    case 'default':
      return t('默认（不指定）')
    case 'modern':
      return t('现代')
    case 'intermediate':
      return t('兼容')
    case 'custom':
      return t('自定义套件字符串')
    case 'config':
      return t('沿用配置文件（未改动）')
    default:
      return preset
  }
}

export interface TlsFormErrors {
  protocols: string | null
  cipherPreset: string | null
  cipherString: string | null
}

export function emptyTlsFormErrors(): TlsFormErrors {
  return { protocols: null, cipherPreset: null, cipherString: null }
}

export function validateTlsForm(form: TlsFormState): TlsFormErrors {
  const errors = emptyTlsFormErrors()
  if (form.protocols.length === 0) {
    errors.protocols = t('至少保留一个 TLS 版本')
  }
  if (form.cipherPreset === 'custom') {
    const raw = form.cipherString.trim()
    if (raw === '') {
      errors.cipherString = t('自定义套件字符串不能为空')
    } else if (!TLS_CIPHER_STRING_RE.test(raw)) {
      errors.cipherString = t(
        '套件字符串仅允许字母、数字与 : _ - ! + . , = 和空格，最长 512 个字符'
      )
    }
  }
  return errors
}

export function hasTlsFormErrors(errors: TlsFormErrors): boolean {
  return errors.protocols !== null || errors.cipherPreset !== null || errors.cipherString !== null
}

/** 组装 siteTls 请求：protocols 恒提交（tls12 在前固定序）；cipherPreset 按需（config 省略）；
 *  custom 时携带 cipherString；ocspStapling 恒提交 */
export function buildTlsRequest(siteId: string, form: TlsFormState): SiteTlsRequest {
  const req: SiteTlsRequest = {
    siteId,
    protocols: orderedTlsProtocols(form.protocols),
    ocspStapling: form.ocspStapling
  }
  if (form.cipherPreset !== 'config') {
    req.cipherPreset = form.cipherPreset
    if (form.cipherPreset === 'custom') {
      req.cipherString = form.cipherString.trim()
    }
  }
  return req
}

/** AUTH_012 data.fields → TLS 表单字段错误（protocols / cipherPreset / cipherString） */
export function tlsFieldErrors(data: unknown): TlsFormErrors {
  const errors = emptyTlsFormErrors()
  if (typeof data !== 'object' || data === null) return errors
  const fields = (data as { fields?: unknown }).fields
  if (!Array.isArray(fields)) return errors
  for (const f of fields) {
    if (typeof f !== 'object' || f === null) continue
    const field = (f as { field?: unknown }).field
    const msg = (f as { message?: unknown }).message
    if (typeof msg !== 'string' || msg === '') continue
    if (field === 'protocols') errors.protocols = msg
    else if (field === 'cipherPreset') errors.cipherPreset = msg
    else if (field === 'cipherString') errors.cipherString = msg
  }
  return errors
}

/** SITE_028 原因映射（data.hint 有则优先，PageSpec 第 1 节） */
export function ocspPrereqText(data: unknown): string {
  const hint = fieldOfString(data, 'hint')
  if (hint !== null && hint !== '') return hint
  const reason = fieldOfString(data, 'reason')
  switch (reason) {
    case 'no_certificate':
      return t('该站点未配置证书')
    case 'cert_unreadable':
      return t('证书文件不可读或无法解析')
    case 'chain_incomplete':
      return t('证书文件未包含完整证书链（至少需要证书与签发者两张）')
    case 'no_resolver':
      return t('未找到可用的 DNS 服务器，无法开启 OCSP 装订')
    default:
      return t('开启 OCSP 装订的前置条件不满足')
  }
}

/** 配置来源提示 */
export function tlsProtocolsSourceHint(source: TlsState['protocolsSource']): string {
  return t('当前配置来源：{source}', { source: protocolsSourceText(source) })
}

/** 套件预设选择后的说明（modern/intermediate/default 隐藏 cipherString 并提示） */
export function cipherPresetHint(preset: TlsFormState['cipherPreset']): string {
  if (preset === 'default') return t('将移除 ssl_ciphers 指令，跟随 nginx 默认套件')
  if (preset === 'modern') return t('将使用面板预设套件（仅 ECDHE 与 AEAD 套件）')
  if (preset === 'intermediate') return t('将使用面板预设套件（兼容，含 DHE 套件）')
  if (preset === 'custom') return t('将按填写的套件字符串写入 ssl_ciphers 指令')
  return t('保持配置文件中的套件设置不变')
}

/** ---- 未加载配置块迁移（D-36） ---- */

function namesOfOtherSites(data: unknown): string {
  if (typeof data !== 'object' || data === null) return ''
  const arr = (data as { otherSites?: unknown }).otherSites
  if (!Array.isArray(arr)) return ''
  const names: string[] = []
  for (const it of arr) {
    if (typeof it === 'string') {
      names.push(it)
      continue
    }
    if (typeof it !== 'object' || it === null) continue
    const o = it as { serverNames?: unknown }
    if (Array.isArray(o.serverNames) && o.serverNames.length > 0) {
      names.push(o.serverNames.filter((x): x is string => typeof x === 'string').join(', '))
    }
  }
  return names.join(t('、'))
}

/** SITE_031 八 reason 映射（弹窗内联 error；拒绝时零变更） */
export function migrationRejectText(data: unknown): string {
  const reason = fieldOfString(data, 'reason')
  switch (reason) {
    case 'unsupported_backend':
      return t('该站点不是 nginx 站点，不支持迁移')
    case 'coverage_not_ok':
      return t('nginx 配置加载情况未能完整确认，请先处理列表上方的加载提示')
    case 'already_loaded':
      return t('该站点的配置文件已被 nginx 加载，无需迁移')
    case 'panel_owned':
      return t('这是面板自有的配置文件，不能迁移')
    case 'file_shared': {
      const names = namesOfOtherSites(data)
      return names !== ''
        ? t('配置文件内还包含其他站点，请先到源码编辑拆分：{names}', { names })
        : t('配置文件内还包含其他站点，请先到源码编辑拆分')
    }
    case 'no_writable_dir': {
      const mainConf = fieldOfString(data, 'mainConf')
      return mainConf !== null && mainConf !== ''
        ? t(
            '没有找到已被 nginx 加载且可写入的目录，请先在主配置 {conf} 的 http 段加入站点目录 include',
            { conf: mainConf }
          )
        : t('没有找到已被 nginx 加载且可写入的目录，请先在主配置的 http 段加入站点目录 include')
    }
    case 'same_dir':
      return t('站点已经在可加载的目录内，无需迁移')
    case 'target_exists': {
      const toFile = fieldOfString(data, 'toFile')
      return toFile !== null && toFile !== ''
        ? t('目标目录已存在同名文件 {file}，请先处理', { file: toFile })
        : t('目标目录已存在同名文件，请先处理')
    }
    default:
      return t('迁移条件不满足，未做任何修改')
  }
}

export interface MigrationFailureView {
  text: string
  /** rollback_failed：必须关闭弹窗并常驻强提示（人工检查 fromFile/toFile） */
  rollbackFailed: boolean
}

/** SITE_032 失败原因映射（move_failed 保持打开 / rollback_failed 关闭并强提示） */
export function migrationFailedView(data: unknown): MigrationFailureView {
  const reason = fieldOfString(data, 'reason')
  if (reason === 'rollback_failed') {
    const fromFile = fieldOfString(data, 'fromFile') ?? '—'
    const toFile = fieldOfString(data, 'toFile') ?? '—'
    return {
      text: t(
        '迁移校验失败且无法把文件移回原位置，请立即手动检查（原位置 {fromFile}、新位置 {toFile}）',
        { fromFile, toFile }
      ),
      rollbackFailed: true
    }
  }
  if (reason === 'move_failed') {
    return { text: t('配置文件移动失败，原配置仍在原位置'), rollbackFailed: false }
  }
  if (reason === 'backup_failed') {
    return { text: t('写前快照失败，未做修改'), rollbackFailed: false }
  }
  const message = fieldOfString(data, 'message')
  return {
    text: message !== null && message !== '' ? message : t('迁移失败，配置未按预期完成'),
    rollbackFailed: false
  }
}

/** 迁移 warnings 常驻提示文案（未知 kind 呈现服务端 message） */
export function migrationWarningText(kind: string, message: string | null | undefined): string | null {
  if (kind === 'cert_ref_remap_failed') {
    return t('证书部署关系记录同步未完成，可到证书页检查')
  }
  return message !== null && message !== undefined && message !== '' ? message : null
}

/** ---- 证书导出（D-32） ---- */

export function certExportErrorText(data: unknown): string {
  const reason = fieldOfString(data, 'reason')
  switch (reason) {
    case 'acme_material_missing':
      return t('找不到证书或私钥文件，无法导出')
    case 'imported_key_missing':
      return t('未在引用该证书的站点配置中找到私钥文件，无法导出')
    case 'read_failed':
      return t('证书材料读取失败（文件不可读或超过 1MiB），无法导出')
    default: {
      const hint = fieldOfString(data, 'hint')
      return hint !== null && hint !== '' ? hint : t('证书或私钥文件不可用，无法导出')
    }
  }
}
