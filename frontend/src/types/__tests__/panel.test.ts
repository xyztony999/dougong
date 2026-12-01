/**
 * panel-core 类型纯函数测试：
 * - certIssuerText（v2.0 既有）；
 * - v0.7 增量（api-panel-core.md v3.0/v3.3，Card 7 会话时长 + Card 9 访问频次 + RATE_LIMITED）：
 *   formatSessionTimeout 人类可读换算 / pickSessionUnit 整除最大单位与取整标注 /
 *   checkSessionDraft 预检（正整数、1 分钟..30 天、空闲 ≤ 绝对）/ sessionSeconds /
 *   sessionSaveToast 幂等分叉 / sessionSaveErrorText PANEL_013·014 分流 /
 *   trustedProxyTags 本机回环默认合并标注 / rateLimitedHint·rateLimitedScope。
 */
import { describe, expect, it } from 'vitest'
import {
  SESSION_TIMEOUT_MAX,
  SESSION_TIMEOUT_MIN,
  SESSION_UNIT_DAY,
  SESSION_UNIT_HOUR,
  SESSION_UNIT_MINUTE,
  certIssuerText,
  checkSessionDraft,
  formatSessionTimeout,
  pickSessionUnit,
  rateLimitedHint,
  rateLimitedScope,
  sessionSaveErrorText,
  sessionSaveToast,
  sessionSeconds,
  trustedProxyTags
} from '../panel'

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
