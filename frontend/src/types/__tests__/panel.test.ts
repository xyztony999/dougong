/**
 * panel-core 类型纯函数测试：
 * - certIssuerText（v2.0 既有）；
 * - v0.7 增量（api-panel-core.md v3.0/v3.3，Card 7 会话时长 + Card 9 访问频次 + RATE_LIMITED）：
 *   formatSessionTimeout 人类可读换算 / pickSessionUnit 整除最大单位与取整标注 /
 *   checkSessionDraft 预检（正整数、1 分钟..30 天、空闲 ≤ 绝对）/ sessionSeconds /
 *   sessionSaveToast 幂等分叉 / sessionSaveErrorText PANEL_013·014 分流 /
 *   trustedProxyTags 本机回环默认合并标注 / rateLimitedHint·rateLimitedScope；
 * - v0.7.0 补发增量（api-panel-core.md v3.4 D-P26，面板证书生命周期）：certDomainsText /
 *   PANEL_CERT_SOURCE_TEXT / certCoversDomain / certMismatchAlertText·certMismatchTagText /
 *   httpsBootServiceText·httpsRestartBannerText（detail.https.bootMode/restartPending，A-P3）/
 *   panelInstallRowState（安装预禁同款规则，Gate 1 W-07）/ panelCertDeployDeniedText
 *   （PANEL_015 固定两态单句）/ panelCertDetachConfirmText。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import {
  SESSION_TIMEOUT_MAX,
  SESSION_TIMEOUT_MIN,
  SESSION_UNIT_DAY,
  SESSION_UNIT_HOUR,
  SESSION_UNIT_MINUTE,
  SESSION_UNIT_OPTIONS,
  PANEL_ERROR_TEXT,
  PANEL_CERT_DETACH_TOAST,
  PANEL_CERT_INSTALL_TOAST,
  PANEL_CERT_SOURCE_TEXT,
  PANEL_INSTALL_NO_BIND_HINT,
  PANEL_INSTALL_ROW_CONFIRM_TEXT,
  certCoversDomain,
  certDomainsText,
  certIssuerText,
  certMismatchAlertText,
  certMismatchTagText,
  checkSessionDraft,
  formatSessionTimeout,
  httpsBootServiceText,
  httpsRestartBannerText,
  panelCertDeployDeniedText,
  panelCertDetachConfirmText,
  panelInstallRowState,
  pickSessionUnit,
  rateLimitedHint,
  rateLimitedScope,
  sessionSaveErrorText,
  sessionSaveToast,
  sessionSeconds,
  trustedProxyTags
} from '../panel'

afterEach(() => {
  resetLang()
})

describe('certIssuerText', () => {
  it('空值显示破折号', () => {
    expect(certIssuerText(null)).toBe('—')
    expect(certIssuerText(undefined)).toBe('—')
    expect(certIssuerText('')).toBe('—')
    expect(certIssuerText('  ')).toBe('—')
  })

  it('非空颁发者原样返回', () => {
    expect(certIssuerText("Let's Encrypt")).toBe("Let's Encrypt")
    expect(certIssuerText('R11')).toBe('R11')
  })
})

describe('formatSessionTimeout（Card 7 人类可读单位换算）', () => {
  it('整天→N 天；整小时→N 小时；整分→N 分钟（默认「12 小时」「2 小时」「7 天」）', () => {
    expect(formatSessionTimeout(43200)).toBe('12 小时')
    expect(formatSessionTimeout(7200)).toBe('2 小时')
    expect(formatSessionTimeout(604800)).toBe('7 天')
    expect(formatSessionTimeout(86400)).toBe('1 天')
    expect(formatSessionTimeout(60)).toBe('1 分钟')
    expect(formatSessionTimeout(30 * 86400)).toBe('30 天')
  })

  it('非整分→N 分 M 秒；不足一分钟→秒级', () => {
    expect(formatSessionTimeout(3661)).toBe('61 分 1 秒')
    expect(formatSessionTimeout(90)).toBe('1 分 30 秒')
    expect(formatSessionTimeout(45)).toBe('45 秒')
  })

  it('空值/非法回退', () => {
    expect(formatSessionTimeout(null)).toBe('—')
    expect(formatSessionTimeout(undefined)).toBe('—')
    expect(formatSessionTimeout(0)).toBe('0 秒')
  })
})

describe('pickSessionUnit（初值换算「整数 + 能整除的最大单位」）', () => {
  it('能整除时取最大单位且无需取整标注', () => {
    expect(pickSessionUnit(604800)).toEqual({
      value: 7,
      unitSeconds: SESSION_UNIT_DAY,
      roundingNeeded: false
    })
    expect(pickSessionUnit(43200)).toEqual({
      value: 12,
      unitSeconds: SESSION_UNIT_HOUR,
      roundingNeeded: false
    })
    expect(pickSessionUnit(600)).toEqual({
      value: 10,
      unitSeconds: SESSION_UNIT_MINUTE,
      roundingNeeded: false
    })
  })

  it('不能整分换算时以分钟显示（向下取整）并标取整', () => {
    expect(pickSessionUnit(3661)).toEqual({
      value: 61,
      unitSeconds: SESSION_UNIT_MINUTE,
      roundingNeeded: true
    })
    expect(pickSessionUnit(90)).toEqual({
      value: 1,
      unitSeconds: SESSION_UNIT_MINUTE,
      roundingNeeded: true
    })
  })

  it('非法/零值回退分钟 1（不虚构换算结果）', () => {
    expect(pickSessionUnit(0)).toEqual({
      value: 1,
      unitSeconds: SESSION_UNIT_MINUTE,
      roundingNeeded: false
    })
    expect(pickSessionUnit(-5)).toEqual({
      value: 1,
      unitSeconds: SESSION_UNIT_MINUTE,
      roundingNeeded: false
    })
    expect(pickSessionUnit(Number.NaN)).toEqual({
      value: 1,
      unitSeconds: SESSION_UNIT_MINUTE,
      roundingNeeded: false
    })
  })
})

describe('sessionSeconds + checkSessionDraft（前端预检，服务端 AUTH_012 为权威）', () => {
  it('换算 = 数值 × 单位秒数', () => {
    expect(sessionSeconds(30, SESSION_UNIT_MINUTE)).toBe(1800)
    expect(sessionSeconds(12, SESSION_UNIT_HOUR)).toBe(43200)
    expect(sessionSeconds(7, SESSION_UNIT_DAY)).toBe(604800)
  })

  it('合法组合：可保存且无内联提示', () => {
    const r = checkSessionDraft(43200, 7200)
    expect(r.canSave).toBe(true)
    expect(r.absoluteHint).toBeNull()
    expect(r.idleHint).toBeNull()
  })

  it('范围下限：小于 1 分钟 / 上限：超过 30 天 → 内联提示且禁用保存', () => {
    const low = checkSessionDraft(SESSION_TIMEOUT_MIN - 1, SESSION_TIMEOUT_MIN - 1)
    expect(low.canSave).toBe(false)
    expect(low.absoluteHint).toContain('1 分钟')
    expect(low.idleHint).toContain('1 分钟')

    const high = checkSessionDraft(SESSION_TIMEOUT_MAX + 1, SESSION_TIMEOUT_MAX + 1)
    expect(high.canSave).toBe(false)
    expect(high.absoluteHint).toContain('30 天')
  })

  it('倒置：空闲超时大于绝对过期 → 空闲项提示且禁用保存', () => {
    const r = checkSessionDraft(3600, 7200)
    expect(r.canSave).toBe(false)
    expect(r.absoluteHint).toBeNull()
    expect(r.idleHint).toBe('空闲超时时长不能大于绝对过期时长')
  })

  it('未填写/非整数 → 逐项提示', () => {
    expect(checkSessionDraft(null, 7200).absoluteHint).toBe('请先填写时长')
    expect(checkSessionDraft(3600, null).idleHint).toBe('请先填写时长')
    expect(checkSessionDraft(3600.5, 600).absoluteHint).toBe('须为正整数')
    expect(checkSessionDraft(0, 600).absoluteHint).toBe('须为正整数')
  })

  it('边界值（下限 60s、上限 30d、相等）可保存', () => {
    expect(checkSessionDraft(SESSION_TIMEOUT_MIN, SESSION_TIMEOUT_MIN).canSave).toBe(true)
    expect(checkSessionDraft(SESSION_TIMEOUT_MAX, SESSION_TIMEOUT_MAX).canSave).toBe(true)
    expect(checkSessionDraft(SESSION_TIMEOUT_MAX, SESSION_TIMEOUT_MIN).canSave).toBe(true)
  })
})

describe('sessionSaveToast（保存成功反馈分叉）', () => {
  it('响应 pending=null（与配置文件当前值相同，幂等）→「会话时长未变化」', () => {
    expect(sessionSaveToast(null)).toEqual({ kind: 'info', text: '会话时长未变化' })
  })

  it('pending 非空 →「已保存，重启服务后生效（变更已记入审计）」', () => {
    const r = sessionSaveToast({ absoluteTimeout: 604800, idleTimeout: 7200 })
    expect(r.kind).toBe('success')
    expect(r.text).toBe('已保存，重启服务后生效（变更已记入审计）')
  })
})

describe('sessionSaveErrorText（PANEL_013/014 Card 页面级分流）', () => {
  it('PANEL_013 环境变量锁定态固定文案', () => {
    expect(sessionSaveErrorText({ code: 'PANEL_013', data: { lockedBy: ['absoluteTimeout'] } })).toBe(
      '会话时长由服务启动环境变量指定，无法在页面修改；请在服务环境中修改后重启面板'
    )
  })

  it('PANEL_014 附 data.reason；无 reason 时兜底文案', () => {
    expect(sessionSaveErrorText({ code: 'PANEL_014', data: { reason: '文件不可写' } })).toBe(
      '配置文件写入失败：文件不可写'
    )
    expect(sessionSaveErrorText({ code: 'PANEL_014', data: null })).toBe(
      '配置文件写入失败，请稍后重试'
    )
    expect(sessionSaveErrorText({ code: 'PANEL_014', data: { reason: '' } })).toBe(
      '配置文件写入失败，请稍后重试'
    )
  })

  it('其余码（AUTH_012/网络等，拦截器统一提示）返回 null 不重复提示', () => {
    expect(sessionSaveErrorText({ code: 'AUTH_012', data: { fields: [] } })).toBeNull()
    expect(sessionSaveErrorText({ code: 'NETWORK_ERROR', data: null })).toBeNull()
    expect(sessionSaveErrorText({})).toBeNull()
  })
})

describe('trustedProxyTags（Card 9 可信代理展示）', () => {
  it('默认值（本机回环地址）合并为一条标注，其余手工登记项逐项保留', () => {
    expect(trustedProxyTags(['127.0.0.1', '::1'])).toEqual(['本机回环地址（默认）'])
    expect(
      trustedProxyTags(['127.0.0.1', '::1', '10.0.0.0/8', '203.0.113.5'])
    ).toEqual(['本机回环地址（默认）', '10.0.0.0/8', '203.0.113.5'])
  })

  it('未含回环默认时只列手工登记项', () => {
    expect(trustedProxyTags(['10.0.0.0/8'])).toEqual(['10.0.0.0/8'])
  })

  it('空列表 → []（页面显示「未登记（不信任任何转发地址）」）', () => {
    expect(trustedProxyTags([])).toEqual([])
  })
})

describe('RATE_LIMITED（跨模块公共码，拦截器全局提示）', () => {
  it('retryAfterSeconds → 提示带秒数', () => {
    expect(rateLimitedHint({ retryAfterSeconds: 12, scope: 'global' })).toBe(
      '请求过于频繁，请 12 秒后再试'
    )
  })

  it('retryAfterSeconds≤0 / 缺失 / 非法 → null（调用方回退包络 message）', () => {
    expect(rateLimitedHint({ retryAfterSeconds: 0, scope: 'global' })).toBe(
      '请求过于频繁，请稍后再试'
    )
    expect(rateLimitedHint(null)).toBeNull()
    expect(rateLimitedHint({})).toBeNull()
    expect(rateLimitedHint({ retryAfterSeconds: 'x' })).toBeNull()
    expect(rateLimitedHint({ retryAfterSeconds: 1.2 })).toBe('请求过于频繁，请 2 秒后再试') // 向上取整 ≥1
  })

  it('scope 收窄：global / auth / 缺失', () => {
    expect(rateLimitedScope({ scope: 'global' })).toBe('global')
    expect(rateLimitedScope({ scope: 'auth' })).toBe('auth')
    expect(rateLimitedScope(null)).toBeNull()
    expect(rateLimitedScope({})).toBeNull()
  })
})

describe('certDomainsText + PANEL_CERT_SOURCE_TEXT（v0.7.0 补发，cert/status 扩展字段呈现）', () => {
  it('certDomainsText：逗号拼接；空集/null →「—」', () => {
    expect(certDomainsText(['a.com', 'b.com'])).toBe('a.com, b.com')
    expect(certDomainsText([])).toBe('—')
    expect(certDomainsText(null)).toBe('—')
    expect(certDomainsText(undefined)).toBe('—')
  })

  it('PANEL_CERT_SOURCE_TEXT：证书页卡来源文案（ACME 证书 / 手动导入 / 自签生成）', () => {
    expect(PANEL_CERT_SOURCE_TEXT.acme).toBe('ACME 证书')
    expect(PANEL_CERT_SOURCE_TEXT.imported).toBe('手动导入')
    expect(PANEL_CERT_SOURCE_TEXT.self_signed).toBe('自签生成')
  })
})

describe('certCoversDomain + 域名不符文案（api D-P26/F1：SAN 不含绑定域名=不符，无绑定域名视为相符）', () => {
  it('certCoversDomain：无绑定域名恒相符；包含/不包含', () => {
    expect(certCoversDomain(['a.com'], null)).toBe(true)
    expect(certCoversDomain(['a.com'], '')).toBe(true)
    expect(certCoversDomain(['a.com'], 'a.com')).toBe(true)
    expect(certCoversDomain(['a.com'], 'b.com')).toBe(false)
  })

  it('certMismatchAlertText：Card 4 警示条全文（「需要为新域名单独申请证书」口径）', () => {
    expect(certMismatchAlertText(['old.example.com'], 'new.example.com')).toBe(
      '当前证书属于旧域名 old.example.com，与绑定域名 new.example.com 不符，浏览器可能提示证书与访问域名不一致。需要为新域名单独申请证书'
    )
  })

  it('certMismatchTagText：证书摘要旁「域名不符」tag tooltip', () => {
    expect(certMismatchTagText(['old.example.com'], 'new.example.com')).toBe(
      '这张证书属于域名 old.example.com，与当前绑定的 new.example.com 不符；需要为新域名单独申请'
    )
  })
})

describe('httpsBootServiceText + httpsRestartBannerText（detail.https.bootMode/restartPending，A-P3）', () => {
  it('bootMode=off → HTTP 明文；其余 → HTTPS', () => {
    expect(httpsBootServiceText('off')).toBe('HTTP 明文')
    expect(httpsBootServiceText('acme')).toBe('HTTPS')
    expect(httpsBootServiceText('self_signed')).toBe('HTTPS')
    expect(httpsBootServiceText('imported')).toBe('HTTPS')
    expect(httpsBootServiceText(null)).toBe('HTTPS')
  })

  it('横幅全文含「重启面板服务后生效」与启动时的服务方式', () => {
    expect(httpsRestartBannerText('acme')).toBe(
      'HTTPS 模式的修改在重启面板服务后生效，当前仍在按启动时的HTTPS方式提供服务'
    )
    expect(httpsRestartBannerText('off')).toBe(
      'HTTPS 模式的修改在重启面板服务后生效，当前仍在按启动时的HTTP 明文方式提供服务'
    )
  })
})

describe('panelInstallRowState（「安装已有证书」弹窗行级预禁 = 证书行「安装到面板」同款，Gate 1 W-07）', () => {
  const row = (over: Partial<{ installedOnPanel: boolean; domains: string[] }> = {}) => ({
    installedOnPanel: false,
    domains: ['a.com'],
    ...over
  })

  it('已安装到面板 → 禁用 +「这张证书已安装到面板」', () => {
    expect(panelInstallRowState(row({ installedOnPanel: true }), 'a.com')).toEqual({
      disabled: true,
      tooltip: '这张证书已安装到面板'
    })
  })

  it('已绑定域名且证书不覆盖 → 禁用 +「证书不适用于当前绑定的域名」', () => {
    expect(panelInstallRowState(row({ domains: ['b.com'] }), 'a.com')).toEqual({
      disabled: true,
      tooltip: '证书不适用于当前绑定的域名'
    })
  })

  it('已绑定域名且覆盖 → 不禁用（tooltip null）', () => {
    expect(panelInstallRowState(row(), 'a.com')).toEqual({ disabled: false, tooltip: null })
  })

  it('面板未绑定域名 → 不按域名禁用（后端视为相符、允许安装）', () => {
    expect(panelInstallRowState(row({ domains: ['b.com'] }), null)).toEqual({
      disabled: false,
      tooltip: null
    })
    expect(panelInstallRowState(row({ domains: ['b.com'] }), '')).toEqual({
      disabled: false,
      tooltip: null
    })
  })

  it('弹窗确认文案与未绑定说明、成功 toast 常量（PageSpec 逐字）', () => {
    expect(PANEL_INSTALL_ROW_CONFIRM_TEXT).toBe(
      '把这张证书安装到面板？面板将改用该证书提供 HTTPS（重启面板服务后对新域名的监听生效）'
    )
    expect(PANEL_INSTALL_NO_BIND_HINT).toBe('未绑定域名，任何有效证书均可安装')
    expect(PANEL_CERT_INSTALL_TOAST).toBe('证书已安装到面板')
    expect(PANEL_CERT_DETACH_TOAST).toBe('已解除面板证书，HTTPS 已关闭（重启面板服务后生效）')
  })
})

describe('panelCertDeployDeniedText（PANEL_015 前端固定两态单句，Gate 1 W-07：不依赖 data 两值非空）', () => {
  it('域名不符（bindDomain 非空且行不覆盖）→「证书不适用于当前绑定的域名」', () => {
    expect(panelCertDeployDeniedText({ domains: ['old.com'] }, 'new.com')).toBe(
      '证书不适用于当前绑定的域名'
    )
  })

  it('证书不可用（覆盖相符 / bindDomain=null / 行缺失）→「证书尚未签发成功或已失效」', () => {
    expect(panelCertDeployDeniedText({ domains: ['a.com'] }, 'a.com')).toBe(
      '证书尚未签发成功或已失效'
    )
    expect(panelCertDeployDeniedText({ domains: ['a.com'] }, null)).toBe(
      '证书尚未签发成功或已失效'
    )
    expect(panelCertDeployDeniedText(null, 'a.com')).toBe('证书尚未签发成功或已失效')
  })
})

describe('panelCertDetachConfirmText（解除强确认，前缀共用 + 场景句注入）', () => {
  it('设置页场景句 / 证书页场景句', () => {
    expect(panelCertDetachConfirmText('网站管理中的证书记录不受影响。')).toBe(
      '解除后面板 HTTPS 将关闭（不换用自签证书）；网站管理中的证书记录不受影响。重启面板服务前，面板仍按启动时的方式提供服务'
    )
    expect(panelCertDetachConfirmText('下方证书记录不受影响。')).toBe(
      '解除后面板 HTTPS 将关闭（不换用自签证书）；下方证书记录不受影响。重启面板服务前，面板仍按启动时的方式提供服务'
    )
  })
})

describe('types/panel.ts i18n（en-US 随语言切换）', () => {
  it('PANEL_ERROR_TEXT：错误码映射取英文（已有 core 词条沿用）', () => {
    setLang('en-US')
    expect(PANEL_ERROR_TEXT.PANEL_001).toBe(
      'A valid listen address is required when the listen scope is custom.'
    )
    expect(PANEL_ERROR_TEXT.PANEL_002).toBe(
      'Failed to parse the certificate, or it does not match the private key. Check the PEM content.'
    )
    expect(PANEL_ERROR_TEXT.PANEL_003).toBe('Import a certificate and private key first')
    expect(PANEL_ERROR_TEXT.PANEL_004).toBe('Update check is off.')
    expect(PANEL_ERROR_TEXT.PANEL_005).toBe(
      'The release source is unreachable. You can retry manually later.'
    )
    expect(PANEL_ERROR_TEXT.PANEL_006).toBe('The selected language is not supported yet.')
    expect(PANEL_ERROR_TEXT.PANEL_007).toBe('Bind a domain before requesting a certificate.')
    expect(PANEL_ERROR_TEXT.PANEL_008).toBe(
      'nginx is unavailable or port 80 is not listening (HTTP-01 validation cannot complete).'
    )
  })

  it('SESSION_UNIT_OPTIONS 与 formatSessionTimeout：单位与时长取英文', () => {
    setLang('en-US')
    expect(SESSION_UNIT_OPTIONS.map((u) => u.label)).toEqual(['Minutes', 'Hours', 'Days'])
    expect(formatSessionTimeout(86400)).toBe('1 day')
    expect(formatSessionTimeout(604800)).toBe('7 days')
    expect(formatSessionTimeout(3600)).toBe('1 hour')
    expect(formatSessionTimeout(43200)).toBe('12 hours')
    expect(formatSessionTimeout(60)).toBe('1 minute')
    expect(formatSessionTimeout(600)).toBe('10 minutes')
    expect(formatSessionTimeout(1)).toBe('1 second')
    expect(formatSessionTimeout(45)).toBe('45 seconds')
    expect(formatSessionTimeout(0)).toBe('0 seconds')
    expect(formatSessionTimeout(3661)).toBe('61 min 1 sec')
    expect(formatSessionTimeout(90)).toBe('1 min 30 sec')
  })

  it('checkSessionDraft / sessionSaveToast / sessionSaveErrorText 取英文', () => {
    setLang('en-US')
    expect(checkSessionDraft(null, 7200).absoluteHint).toBe('Enter a duration first')
    expect(checkSessionDraft(3600.5, 600).absoluteHint).toBe('Must be a positive integer')
    expect(checkSessionDraft(SESSION_TIMEOUT_MIN - 1, SESSION_TIMEOUT_MIN - 1).absoluteHint).toBe(
      'Must be between 1 minute and 30 days'
    )
    expect(checkSessionDraft(3600, 7200).idleHint).toBe(
      'Idle timeout cannot exceed the absolute timeout'
    )
    expect(sessionSaveToast(null)).toEqual({ kind: 'info', text: 'Session timeout unchanged' })
    expect(sessionSaveToast({ absoluteTimeout: 604800, idleTimeout: 7200 })).toEqual({
      kind: 'success',
      text: 'Saved. Restart the service to apply (recorded in the audit log)'
    })
    expect(sessionSaveErrorText({ code: 'PANEL_013', data: {} })).toContain('Session timeout is set by service environment variables')
    expect(sessionSaveErrorText({ code: 'PANEL_014', data: { reason: 'disk full' } })).toBe(
      'Failed to write the config file: disk full'
    )
    expect(sessionSaveErrorText({ code: 'PANEL_014', data: null })).toBe(
      'Failed to write the config file. Try again later'
    )
  })

  it('trustedProxyTags / rateLimitedHint 取英文', () => {
    setLang('en-US')
    expect(trustedProxyTags(['127.0.0.1', '::1', '10.0.0.0/8'])).toEqual([
      'Loopback address (default)',
      '10.0.0.0/8'
    ])
    expect(rateLimitedHint({ retryAfterSeconds: 12 })).toBe(
      'Too many requests. Try again in 12 seconds.'
    )
    expect(rateLimitedHint({ retryAfterSeconds: 0 })).toBe('Too many requests. Try again later.')
  })

  it('PANEL_CERT_SOURCE_TEXT / 证书文案函数取英文', () => {
    setLang('en-US')
    expect(PANEL_CERT_SOURCE_TEXT.self_signed).toBe('Self-signed')
    expect(PANEL_CERT_SOURCE_TEXT.imported).toBe('Manual import')
    expect(PANEL_CERT_SOURCE_TEXT.acme).toBe('ACME certificate')
    expect(certMismatchAlertText(['old.example.com'], 'new.example.com')).toBe(
      'The current certificate belongs to the old domain old.example.com, not the bound domain new.example.com. Browsers may warn that the certificate does not match the domain. Request a separate certificate for the new domain.'
    )
    expect(certMismatchTagText(['old.example.com'], 'new.example.com')).toBe(
      'This certificate belongs to old.example.com, not the currently bound new.example.com. Request a new certificate for the new domain.'
    )
    expect(httpsBootServiceText('off')).toBe('plain HTTP')
    expect(httpsBootServiceText('acme')).toBe('HTTPS')
    expect(httpsRestartBannerText('off')).toBe(
      'HTTPS mode changes take effect after the panel service restarts. The panel is still serving over plain HTTP, as at startup.'
    )
    expect(httpsRestartBannerText('acme')).toBe(
      'HTTPS mode changes take effect after the panel service restarts. The panel is still serving over HTTPS, as at startup.'
    )
  })

  it('panelInstallRowState / panelCertDeployDeniedText / panelCertDetachConfirmText 取英文', () => {
    setLang('en-US')
    expect(
      panelInstallRowState({ installedOnPanel: true, domains: ['a.com'] }, 'a.com')
    ).toEqual({
      disabled: true,
      tooltip: 'This certificate is already installed on the panel'
    })
    expect(
      panelInstallRowState({ installedOnPanel: false, domains: ['b.com'] }, 'a.com')
    ).toEqual({
      disabled: true,
      tooltip: 'This certificate does not cover the currently bound domain'
    })
    expect(panelCertDeployDeniedText({ domains: ['old.com'] }, 'new.com')).toBe(
      'This certificate does not cover the currently bound domain'
    )
    expect(panelCertDeployDeniedText({ domains: ['a.com'] }, 'a.com')).toBe(
      'The certificate has not been issued successfully or has expired'
    )
    expect(
      panelCertDetachConfirmText('Certificate records under Sites are not affected.')
    ).toBe(
      'After detaching, panel HTTPS will be turned off (no self-signed fallback). Certificate records under Sites are not affected. Until the panel service restarts, it keeps serving the way it did at startup.'
    )
  })
})
