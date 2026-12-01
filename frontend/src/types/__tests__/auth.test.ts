/**
 * account-auth 类型纯函数测试（v0.7 增量）：
 * - 用户名失焦查重（B5①，PageSpec 4.1）：usernameCheckTrigger 触发条件（非空/格式预检/
 *   与上次查询值不同）与 usernameCheckConclusion 竞态丢弃；
 * - extractRetryAfterSeconds（RATE_LIMITED data 收窄，登录页 scope=auth 倒计时数据源）；
 * - USERNAME_PATTERN（api I-10）锚点。
 */
import { describe, expect, it } from 'vitest'
import {
  USERNAME_PATTERN,
  extractRetryAfterSeconds,
  usernameCheckConclusion,
  usernameCheckTrigger
} from '../auth'

describe('usernameCheckTrigger（失焦查重触发判定）', () => {
  it('空值不查', () => {
    expect(usernameCheckTrigger('', null)).toBe(false)
  })

  it('格式预检不通过不查（只显示格式错误，不发请求）', () => {
    expect(usernameCheckTrigger('含 空格', null)).toBe(false)
    expect(usernameCheckTrigger('a'.repeat(33), null)).toBe(false)
    expect(usernameCheckTrigger('user/name', null)).toBe(false)
  })

  it('与上一次查询过的值相同不查；不同才查', () => {
    expect(usernameCheckTrigger('alice', 'alice')).toBe(false)
    expect(usernameCheckTrigger('alice', 'bob')).toBe(true)
    expect(usernameCheckTrigger('alice', null)).toBe(true)
  })

  it('边界合法值：1~32 字符的字母/数字/下划线/点/连字符', () => {
    expect(usernameCheckTrigger('a', null)).toBe(true)
    expect(usernameCheckTrigger('a'.repeat(32), null)).toBe(true)
    expect(usernameCheckTrigger('Alice_01.d-r', null)).toBe(true)
  })
})

describe('usernameCheckConclusion（响应 → 结论，竞态丢弃）', () => {
  it('响应返回时输入框的值已变化：丢弃该次响应（返回 null，不显示任何结论）', () => {
    expect(usernameCheckConclusion('alice2', 'alice', false)).toBeNull()
    expect(usernameCheckConclusion('', 'alice', true)).toBeNull()
  })

  it('值一致：available=true → available；available=false → taken', () => {
    expect(usernameCheckConclusion('alice', 'alice', true)).toBe('available')
    expect(usernameCheckConclusion('alice', 'alice', false)).toBe('taken')
  })
})

describe('extractRetryAfterSeconds（RATE_LIMITED data.retryAfterSeconds）', () => {
  it('正常秒数原样；小数向上取整（倒计时按整秒递减）', () => {
    expect(extractRetryAfterSeconds({ retryAfterSeconds: 45 })).toBe(45)
    expect(extractRetryAfterSeconds({ retryAfterSeconds: 1.2 })).toBe(2)
    expect(extractRetryAfterSeconds({ retryAfterSeconds: 0 })).toBe(0)
  })

  it('缺失/非法/负值返回 null（调用方回退静态提示）', () => {
    expect(extractRetryAfterSeconds(null)).toBeNull()
    expect(extractRetryAfterSeconds(undefined)).toBeNull()
    expect(extractRetryAfterSeconds({})).toBeNull()
    expect(extractRetryAfterSeconds({ retryAfterSeconds: '45' })).toBeNull()
    expect(extractRetryAfterSeconds({ retryAfterSeconds: -3 })).toBeNull()
    expect(extractRetryAfterSeconds({ retryAfterSeconds: Number.NaN })).toBeNull()
  })
})

describe('USERNAME_PATTERN（api I-10）', () => {
  it('非空 1~32 字符、仅字母/数字/下划线/点/连字符', () => {
    expect(USERNAME_PATTERN.test('')).toBe(false)
    expect(USERNAME_PATTERN.test('root')).toBe(true)
    expect(USERNAME_PATTERN.test('a'.repeat(32))).toBe(true)
    expect(USERNAME_PATTERN.test('a'.repeat(33))).toBe(false)
    expect(USERNAME_PATTERN.test('a b')).toBe(false)
    expect(USERNAME_PATTERN.test('用户')).toBe(false)
  })
})
