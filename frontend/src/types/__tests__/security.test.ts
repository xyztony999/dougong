/**
 * server-security 类型/字典/错误视图测试（PageSpec 第 3 节字典 7 项 + 1.1 错误处理表）。
 * - 7 项枚举字典取值与 04-business-enum.md 定稿逐值一致、Tag 语义色符合颜色方案；
 * - SEC_001~SEC_044 默认文案齐全、无感叹号/emoji 堆叠；
 * - securityErrorView 从任意异常收窄 risks/fields/reason/detail/invalid/items 等载荷。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import {
  SECURITY_CHECK_FIX_RESULT,
  SECURITY_CHECK_STATUS,
  SECURITY_TASK_ACTION,
  SECURITY_TASK_PACKAGE_RESULT,
  SECURITY_TASK_STATUS,
  SSH_KEY_TYPE,
  SSH_PERMIT_ROOT_LOGIN
} from '../enums'
import {
  SECURITY_ERROR_TEXT,
  SECURITY_PAGE_SIZE_MAX,
  SECURITY_POLL_INTERVAL_MS,
  SECURITY_POLL_MAX_FAILURES,
  isGloballyHandledCode,
  isRollbackCode,
  isSecurityTaskInFlight,
  isSecurityTaskTerminal,
  securityErrorText,
  securityErrorView,
  securityRisksOf
} from '../security'

afterEach(() => {
  resetLang()
})

const CJK = /[\u4e00-\u9fff]/

describe('server-security 7 项枚举字典（取值 = 04-business-enum.md 定稿；tag 颜色方案 D4 定稿）', () => {
  it('ssh_permit_root_login 4 值', () => {
    expect(Object.keys(SSH_PERMIT_ROOT_LOGIN)).toEqual([
      'yes',
      'no',
      'prohibit-password',
      'forced-commands-only'
    ])
    expect(SSH_PERMIT_ROOT_LOGIN.yes.tag).toBe('warning')
    expect(SSH_PERMIT_ROOT_LOGIN.no.tag).toBe('success')
    expect(SSH_PERMIT_ROOT_LOGIN['prohibit-password'].tag).toBe('success')
    expect(SSH_PERMIT_ROOT_LOGIN['forced-commands-only'].tag).toBe('info')
  })

  it('ssh_key_type 7 值（default 色）', () => {
    expect(Object.keys(SSH_KEY_TYPE)).toEqual([
      'ssh-ed25519',
      'ssh-rsa',
      'ecdsa-sha2-nistp256',
      'ecdsa-sha2-nistp384',
      'ecdsa-sha2-nistp521',
      'sk-ssh-ed25519@openssh.com',
      'sk-ecdsa-sha2-nistp256@openssh.com'
    ])
    for (const item of Object.values(SSH_KEY_TYPE)) expect(item.tag).toBe('default')
  })

  it('security_check_status 4 值', () => {
    expect(Object.keys(SECURITY_CHECK_STATUS)).toEqual(['pass', 'info', 'risk', 'unknown'])
    expect(SECURITY_CHECK_STATUS).toMatchObject({
      pass: { tag: 'success' },
      info: { tag: 'info' },
      risk: { tag: 'error' },
      unknown: { tag: 'default' }
    })
  })

  it('security_check_fix_result 4 值', () => {
    expect(Object.keys(SECURITY_CHECK_FIX_RESULT)).toEqual([
      'succeeded',
      'failed',
      'skipped',
      'manual'
    ])
    expect(SECURITY_CHECK_FIX_RESULT).toMatchObject({
      succeeded: { tag: 'success' },
      failed: { tag: 'error' },
      skipped: { tag: 'default' },
      manual: { tag: 'warning' }
    })
  })

  it('security_task_action 2 值', () => {
    expect(Object.keys(SECURITY_TASK_ACTION)).toEqual([
      'fail2ban_install',
      'security_update_install'
    ])
    expect(SECURITY_TASK_ACTION).toMatchObject({
      fail2ban_install: { tag: 'default' },
      security_update_install: { tag: 'default' }
    })
  })

  it('security_task_status 4 值', () => {
    expect(Object.keys(SECURITY_TASK_STATUS)).toEqual([
      'pending',
      'running',
      'succeeded',
      'failed'
    ])
    expect(SECURITY_TASK_STATUS).toMatchObject({
      pending: { tag: 'default' },
      running: { tag: 'info' },
      succeeded: { tag: 'success' },
      failed: { tag: 'error' }
    })
  })

  it('security_task_package_result 3 值', () => {
    expect(Object.keys(SECURITY_TASK_PACKAGE_RESULT)).toEqual(['succeeded', 'failed', 'skipped'])
    expect(SECURITY_TASK_PACKAGE_RESULT).toMatchObject({
      succeeded: { tag: 'success' },
      failed: { tag: 'error' },
      skipped: { tag: 'default' }
    })
  })

  it('切到 en-US：7 项字典 label 均有英文译文（无中文残留）', () => {
    setLang('en-US')
    const dicts = [
      SSH_PERMIT_ROOT_LOGIN,
      SSH_KEY_TYPE,
      SECURITY_CHECK_STATUS,
      SECURITY_CHECK_FIX_RESULT,
      SECURITY_TASK_ACTION,
      SECURITY_TASK_STATUS,
      SECURITY_TASK_PACKAGE_RESULT
    ]
    for (const dict of dicts) {
      for (const [code, item] of Object.entries(dict)) {
        expect(item.label, `${code} 英文缺失`).not.toBe('')
        expect(item.label, `${code} 英文含中文`).not.toMatch(CJK)
      }
    }
  })
})

describe('SEC_001~SEC_044 默认文案与常量', () => {
  it('44 个 SEC 码全部有默认文案，无感叹号/emoji', () => {
    for (let i = 1; i <= 44; i += 1) {
      const code = `SEC_${String(i).padStart(3, '0')}`
      expect(SECURITY_ERROR_TEXT[code], code).toBeDefined()
      const text = SECURITY_ERROR_TEXT[code]
      expect(text.trim()).not.toBe('')
      expect(text).not.toMatch(/[！!]|🎉|✨|太棒/)
    }
    expect(securityErrorText('SEC_999')).toBeNull()
    expect(securityErrorText('SEC_010')).not.toBeNull()
  })

  it('运行期常量：轮询 2000ms / 3 次失败 / 分页上限 100', () => {
    expect(SECURITY_POLL_INTERVAL_MS).toBe(2000)
    expect(SECURITY_POLL_MAX_FAILURES).toBe(3)
    expect(SECURITY_PAGE_SIZE_MAX).toBe(100)
  })

  it('任务在途/终态与回滚/全局码判定', () => {
    expect(isSecurityTaskInFlight('pending')).toBe(true)
    expect(isSecurityTaskInFlight('running')).toBe(true)
    expect(isSecurityTaskInFlight('succeeded')).toBe(false)
    expect(isSecurityTaskTerminal('succeeded')).toBe(true)
    expect(isSecurityTaskTerminal('failed')).toBe(true)
    expect(isSecurityTaskTerminal('running')).toBe(false)
    expect(isRollbackCode('SEC_007')).toBe(true)
    expect(isRollbackCode('SEC_010')).toBe(true)
    expect(isRollbackCode('SEC_011')).toBe(false)
    for (const c of ['AUTH_001', 'AUTH_002', 'AUTH_003', 'AUTH_008', 'RATE_LIMITED', 'NETWORK_ERROR']) {
      expect(isGloballyHandledCode(c), c).toBe(true)
    }
    expect(isGloballyHandledCode('SEC_004')).toBe(false)
  })
})

describe('securityErrorView / securityRisksOf 载荷收窄', () => {
  it('SEC_004：risks + needNoKeysAck / needRemoveHomeConfirm', () => {
    const view = securityErrorView({
      code: 'SEC_004',
      message: '该操作风险较高，请确认后再提交',
      data: {
        risks: [
          { code: 'port_changed', message: '将修改 SSH 端口' },
          { code: 'no_usable_keys', message: '未检测到可用公钥' }
        ],
        needNoKeysAck: true,
        needRemoveHomeConfirm: false
      }
    })
    expect(view.code).toBe('SEC_004')
    expect(view.risks).toHaveLength(2)
    expect(view.risks[0].code).toBe('port_changed')
    expect(view.needNoKeysAck).toBe(true)
    expect(view.needRemoveHomeConfirm).toBe(false)
    const risks = securityRisksOf(view.data)
    expect(risks?.risks).toHaveLength(2)
    expect(risks?.needNoKeysAck).toBe(true)
  })

  it('SEC_001 fields / SEC_040 invalid / SEC_035 items / 其余 data 字段', () => {
    const v1 = securityErrorView({
      code: 'SEC_001',
      message: '参数不合法',
      data: { fields: [{ field: 'port', message: '端口不合法' }] }
    })
    expect(v1.fields).toEqual([{ field: 'port', message: '端口不合法' }])

    const v2 = securityErrorView({
      code: 'SEC_040',
      message: '包名不合法',
      data: { invalid: ['bad-pkg', 'other'] }
    })
    expect(v2.invalid).toEqual(['bad-pkg', 'other'])

    const v3 = securityErrorView({
      code: 'SEC_035',
      message: '不可修复',
      data: { items: [{ id: 'ssh_port', reason: 'not_fixable' }] }
    })
    expect(v3.checkItems).toEqual([{ id: 'ssh_port', reason: 'not_fixable' }])

    const v4 = securityErrorView({
      code: 'SEC_012',
      message: '端口冲突',
      data: { reason: 'panel_port' }
    })
    expect(v4.reason).toBe('panel_port')

    const v5 = securityErrorView({
      code: 'SEC_042',
      message: '',
      data: { taskId: 7, groupName: 'devops', ip: '203.0.113.10', fingerprint: 'SHA256:abc' }
    })
    expect(v5.taskId).toBe(7)
    expect(v5.group).toBe('devops')
    expect(v5.ip).toBe('203.0.113.10')
    expect(v5.fingerprint).toBe('SHA256:abc')
    // 空 message 回退到默认文案（SEC_042 = 安全任务不存在）
    expect(v5.message).toBe('安全任务不存在')
  })

  it('非对象 / 无 code 异常归一为 NETWORK_ERROR', () => {
    const view = securityErrorView(new Error('boom'))
    expect(view.code).toBe('NETWORK_ERROR')
    expect(view.risks).toEqual([])
    expect(view.fields).toEqual([])
    expect(view.data).toBeNull()
    expect(securityRisksOf(null)).toBeNull()
  })
})
