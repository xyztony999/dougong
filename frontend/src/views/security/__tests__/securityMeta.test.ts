/**
 * server-security 展示/表单解析/预校验纯函数测试（PageSpec 4.2.2/4.2.3/4.3.3/4.4.3/4.4.6/4.5.2.1）。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import type { JailParams, SecurityUserItem, SshManagedItem } from '@/types/security'
import {
  SSH_MANAGED_KEY_LABEL,
  SSH_MANAGED_KEY_ORDER,
  activeStateTag,
  checkFixActionText,
  checkItemName,
  diffJailParams,
  diffSshChanges,
  enabledStateTag,
  formatSize,
  groupNotEmptyText,
  groupOptionLabel,
  groupTypeTag,
  installedTag,
  isValidGroupName,
  isValidIpOrCidr,
  isValidIpv4,
  isValidIpv6,
  isValidPrincipal,
  isValidSudoCommand,
  isValidUsername,
  jailEnabledTag,
  normalizeSshManagedItems,
  parseSshForm,
  sshKeyInvalidReasonText,
  sshPortConflictText,
  sudoFileNotManagedText,
  sudoFixSkippedReasonText,
  taskActionQuery,
  taskStatusQuery,
  textOrDash,
  userFilterOptions,
  userFilterQuery,
  userOptionLabel,
  userStatusTags,
  userTypeTag,
  validateJailForm,
  validatePasswordPair,
  validatePublicKeyInput,
  validateSshForm
} from '../securityMeta'

afterEach(() => {
  resetLang()
})

function item(key: SshManagedItem['key'], value: string, source: 'file' | 'default' = 'file'): SshManagedItem {
  return { key, effectiveValue: value, source }
}

const SAMPLE_ITEMS: SshManagedItem[] = [
  item('port', '2222'),
  item('permitRootLogin', 'no'),
  item('passwordAuthentication', 'no'),
  item('pubkeyAuthentication', 'yes'),
  item('permitEmptyPasswords', 'no'),
  item('maxAuthTries', '4'),
  item('maxSessions', '5'),
  item('loginGraceTime', '30'),
  item('clientAliveInterval', '60'),
  item('clientAliveCountMax', '2'),
  item('allowUsers', 'alice bob@203.0.113.10'),
  item('denyUsers', 'root')
]

describe('SSH 受管 12 键：标签 / 补齐 / 解析 / diff / 校验', () => {
  it('固定顺序包含 12 键且每键有中文标签', () => {
    expect(SSH_MANAGED_KEY_ORDER).toHaveLength(12)
    for (const key of SSH_MANAGED_KEY_ORDER) {
      expect(SSH_MANAGED_KEY_LABEL[key]).toBeTruthy()
    }
  })

  it('normalizeSshManagedItems：缺失键按默认回显（source=default）', () => {
    const norm = normalizeSshManagedItems([item('port', '2222')])
    expect(norm).toHaveLength(12)
    const port = norm.find((x) => x.key === 'port')
    expect(port).toEqual({ key: 'port', effectiveValue: '2222', source: 'file' })
    const root = norm.find((x) => x.key === 'permitRootLogin')
    expect(root).toEqual({ key: 'permitRootLogin', effectiveValue: 'prohibit-password', source: 'default' })
    expect(norm.find((x) => x.key === 'allowUsers')?.effectiveValue).toBe('')
  })

  it('parseSshForm：把生效值解析为表单初值', () => {
    const parsed = parseSshForm(SAMPLE_ITEMS)
    expect(parsed).toEqual({
      port: 2222,
      permitRootLogin: 'no',
      passwordAuthentication: false,
      pubkeyAuthentication: true,
      permitEmptyPasswords: false,
      maxAuthTries: 4,
      maxSessions: 5,
      loginGraceTime: 30,
      clientAliveInterval: 60,
      clientAliveCountMax: 2,
      allowUsers: ['alice', 'bob@203.0.113.10'],
      denyUsers: ['root']
    })
  })

  it('parseSshForm：空 managedItems 用默认值；枚举外值回退 no', () => {
    const defaults = parseSshForm([])
    expect(defaults.port).toBe(22)
    expect(defaults.permitRootLogin).toBe('prohibit-password')
    expect(defaults.passwordAuthentication).toBe(true)
    expect(defaults.pubkeyAuthentication).toBe(true)
    expect(defaults.permitEmptyPasswords).toBe(false)
    expect(defaults.maxAuthTries).toBe(6)
    expect(defaults.maxSessions).toBe(10)
    expect(defaults.loginGraceTime).toBe(120)
    expect(defaults.clientAliveInterval).toBe(0)
    expect(defaults.clientAliveCountMax).toBe(3)
    expect(defaults.allowUsers).toEqual([])

    const weird = parseSshForm([item('permitRootLogin', 'whatever'), item('port', 'abc')])
    expect(weird.permitRootLogin).toBe('no')
    expect(weird.port).toBe(22)
  })

  it('diffSshChanges：仅包含改动键；未改返回空对象', () => {
    const base = parseSshForm(SAMPLE_ITEMS)
    expect(diffSshChanges(base, { ...base, allowUsers: [...base.allowUsers], denyUsers: [...base.denyUsers] })).toEqual({})
    const next = { ...base, port: 2200, allowUsers: ['alice'], denyUsers: [...base.denyUsers] }
    expect(diffSshChanges(base, next)).toEqual({ port: 2200, allowUsers: ['alice'] })
  })

  it('validateSshForm：各数值范围与名单规则', () => {
    const ok = parseSshForm(SAMPLE_ITEMS)
    expect(validateSshForm(ok)).toEqual({})

    const bad = validateSshForm({
      ...ok,
      port: 70000,
      maxAuthTries: 0,
      maxSessions: 101,
      loginGraceTime: -1,
      clientAliveInterval: 9999,
      clientAliveCountMax: 101,
      allowUsers: ['bad user'],
      denyUsers: Array.from({ length: 65 }, (_, i) => `u${i}`)
    })
    expect(Object.keys(bad).sort()).toEqual(
      [
        'allowUsers',
        'clientAliveCountMax',
        'clientAliveInterval',
        'denyUsers',
        'loginGraceTime',
        'maxAuthTries',
        'maxSessions',
        'port'
      ].sort()
    )

    const conflict = validateSshForm({ ...ok, allowUsers: ['root'], denyUsers: ['root'] })
    expect(conflict.allowUsers).toContain('root')
  })
})

describe('IP / CIDR 校验（jail ignoreip）', () => {
  it('IPv4', () => {
    expect(isValidIpv4('203.0.113.10')).toBe(true)
    expect(isValidIpv4('0.0.0.0')).toBe(true)
    expect(isValidIpv4('255.255.255.255')).toBe(true)
    expect(isValidIpv4('256.1.1.1')).toBe(false)
    expect(isValidIpv4('1.2.3')).toBe(false)
    expect(isValidIpv4('01.2.3.4')).toBe(false)
    expect(isValidIpv4('example.com')).toBe(false)
  })

  it('IPv6', () => {
    expect(isValidIpv6('2001:db8::1')).toBe(true)
    expect(isValidIpv6('::1')).toBe(true)
    expect(isValidIpv6('fe80::1:2:3:4')).toBe(true)
    expect(isValidIpv6('2001:db8:0:0:0:0:2:1')).toBe(true)
    expect(isValidIpv6('2001:db8:::1')).toBe(false)
    expect(isValidIpv6('1:2:3:4:5:6:7:8:9')).toBe(false)
    expect(isValidIpv6('2001:db8::1::2')).toBe(false)
    expect(isValidIpv6('gggg::1')).toBe(false)
  })

  it('IP 或 CIDR：拒绝主机名、通配、空白项', () => {
    expect(isValidIpOrCidr('203.0.113.10')).toBe(true)
    expect(isValidIpOrCidr('203.0.113.0/24')).toBe(true)
    expect(isValidIpOrCidr('2001:db8::/32')).toBe(true)
    expect(isValidIpOrCidr('10.0.0.1/33')).toBe(false)
    expect(isValidIpOrCidr('2001:db8::/129')).toBe(false)
    expect(isValidIpOrCidr('example.com')).toBe(false)
    expect(isValidIpOrCidr('*')).toBe(false)
    expect(isValidIpOrCidr(' 203.0.113.10')).toBe(false)
    expect(isValidIpOrCidr('')).toBe(false)
  })
})

describe('jail 参数校验与 diff', () => {
  const base: JailParams = {
    enabled: false,
    maxretry: 5,
    findtime: 600,
    bantime: 600,
    ignoreip: ['203.0.113.10']
  }

  it('validateJailForm：范围与 ignoreip 逐项校验', () => {
    expect(validateJailForm(base)).toEqual({})
    const bad = validateJailForm({
      enabled: true,
      maxretry: 21,
      findtime: 59,
      bantime: 30,
      ignoreip: ['example.com']
    })
    expect(Object.keys(bad).sort()).toEqual(['bantime', 'findtime', 'ignoreip', 'maxretry'])
    const tooMany = validateJailForm({ ...base, ignoreip: Array.from({ length: 65 }, (_, i) => `10.0.0.${i}`) })
    expect(tooMany.ignoreip).toBeDefined()
  })

  it('diffJailParams：仅改动键', () => {
    expect(diffJailParams(base, { ...base, ignoreip: [...base.ignoreip] })).toEqual({})
    expect(diffJailParams(base, { ...base, enabled: true, bantime: 3600, ignoreip: [] })).toEqual({
      enabled: true,
      bantime: 3600,
      ignoreip: []
    })
  })
})

describe('用户 / 组 / sudo 输入校验与密码规则', () => {
  it('用户名 / 组名 / 主体 / sudo 命令', () => {
    expect(isValidUsername('alice')).toBe(true)
    expect(isValidUsername('_svc-1')).toBe(true)
    expect(isValidUsername('Alice')).toBe(false)
    expect(isValidUsername('1alice')).toBe(false)
    expect(isValidGroupName('devops')).toBe(true)
    expect(isValidGroupName('')).toBe(false)
    expect(isValidPrincipal('alice')).toBe(true)
    expect(isValidPrincipal('_alice')).toBe(false)
    expect(isValidSudoCommand('/usr/bin/systemctl')).toBe(true)
    expect(isValidSudoCommand('/bin/echo hello')).toBe(false)
    expect(isValidSudoCommand('systemctl')).toBe(false)
    expect(isValidSudoCommand('/usr/bin/systemctl;rm')).toBe(false)
  })

  it('validatePublicKeyInput：非空 / ≤4096 / 单行', () => {
    expect(validatePublicKeyInput('ssh-ed25519 AAAA… comment')).toBeNull()
    expect(validatePublicKeyInput('')).not.toBeNull()
    expect(validatePublicKeyInput('   ')).not.toBeNull()
    expect(validatePublicKeyInput('ssh-ed25519 AAAA\nssh-rsa BBBB')).not.toBeNull()
    expect(validatePublicKeyInput('a'.repeat(4097))).not.toBeNull()
  })

  it('validatePasswordPair：长度 / 空白 / 换行 / 一致', () => {
    expect(validatePasswordPair('abcd1234', 'abcd1234')).toEqual({})
    expect(validatePasswordPair('', '').newPassword).toBeDefined()
    expect(validatePasswordPair('short', 'short').newPassword).toBeDefined()
    expect(validatePasswordPair('        ', '        ').newPassword).toBeDefined()
    expect(validatePasswordPair('abcd\n1234', 'abcd\n1234').newPassword).toBeDefined()
    expect(validatePasswordPair('abcd1234', 'abcd1235').confirmPassword).toBeDefined()
    expect(validatePasswordPair('abcd1234', '').confirmPassword).toBeDefined()
  })
})

describe('状态 Tag 与文案映射（PageSpec 第 3 节颜色方案）', () => {
  it('用户类型 Tag', () => {
    expect(userTypeTag({ isProtected: true, isRegular: false })).toEqual({ label: '受保护', tag: 'warning' })
    expect(userTypeTag({ isProtected: false, isRegular: true })).toEqual({
      label: '普通登录用户',
      tag: 'success'
    })
    expect(userTypeTag({ isProtected: false, isRegular: false })).toEqual({ label: '系统账号', tag: 'default' })
  })

  it('用户状态 Tag 组：locked=null → []；可并列；正常兜底', () => {
    expect(userStatusTags({ locked: null, passwordSet: null, emptyPassword: null })).toEqual([])
    const lockedNoPwd = userStatusTags({ locked: true, passwordSet: false, emptyPassword: false })
    expect(lockedNoPwd.map((t) => t.label)).toEqual(['已锁定', '未设密码'])
    expect(userStatusTags({ locked: false, passwordSet: true, emptyPassword: false })).toEqual([
      { label: '正常', tag: 'success' }
    ])
    expect(userStatusTags({ locked: true, passwordSet: true, emptyPassword: true }).map((t) => t.tag)).toEqual([
      'error',
      'warning'
    ])
  })

  it('服务运行态 / 自启 / 安装 / jail 启用 Tag', () => {
    expect(activeStateTag('active')).toEqual({ label: '运行中', tag: 'success' })
    expect(activeStateTag('inactive')).toEqual({ label: '已停止', tag: 'default' })
    expect(activeStateTag('failed')).toEqual({ label: '异常', tag: 'error' })
    expect(activeStateTag('activating')).toEqual({ label: 'activating', tag: 'default' })
    expect(activeStateTag(null)).toEqual({ label: '—', tag: 'default' })

    expect(enabledStateTag('enabled')).toEqual({ label: '已启用', tag: 'success' })
    expect(enabledStateTag('disabled')).toEqual({ label: '未启用', tag: 'default' })

    expect(installedTag(true)).toEqual({ label: '已安装', tag: 'success' })
    expect(installedTag(false)).toEqual({ label: '未安装', tag: 'warning' })

    expect(jailEnabledTag(true)).toEqual({ label: '已启用', tag: 'success' })
    expect(jailEnabledTag(false)).toEqual({ label: '未启用', tag: 'default' })
    expect(jailEnabledTag(null)).toBeNull()

    expect(groupTypeTag(true)).toEqual({ label: '系统组', tag: 'default' })
    expect(groupTypeTag(false)).toEqual({ label: '非系统组', tag: 'success' })
  })

  it('巡检修复动作中文映射（5 项 + null）', () => {
    expect(checkFixActionText('set_permit_root_login')).toContain('prohibit-password')
    expect(checkFixActionText('disable_password_auth')).toBe('关闭 SSH 密码登录')
    expect(checkFixActionText('disable_empty_passwords')).toBe('禁止 SSH 空口令')
    expect(checkFixActionText('enable_fail2ban_sshd_jail')).toBe('启用 fail2ban sshd jail')
    expect(checkFixActionText('fix_authorized_keys_permission')).toBe('修正公钥目录与文件权限')
    expect(checkFixActionText(null)).toBe('—')
  })

  it('巡检项名称映射：优先 scan.items[].name，找不到回退 id', () => {
    const scan = {
      items: [
        {
          id: 'ssh_port' as const,
          name: 'SSH 端口检查',
          status: 'pass' as const,
          evidence: '',
          suggestion: '',
          fixable: false,
          fixAction: null,
          reason: null
        }
      ],
      summary: { risk: 0, info: 0, pass: 1, unknown: 0 },
      scannedAt: '2026-12-26T00:00:00Z'
    }
    expect(checkItemName(scan, 'ssh_port')).toBe('SSH 端口检查')
    expect(checkItemName(scan, 'unknown_id')).toBe('unknown_id')
    expect(checkItemName(null, 'ssh_port')).toBe('ssh_port')
  })

  it('错误 reason 文案映射', () => {
    expect(sshPortConflictText('panel_port')).toBe('该端口是面板监听端口，请换一个')
    expect(sshPortConflictText('in_use')).toBe('该端口已被占用，请换一个')
    expect(sshPortConflictText(null)).toBe('该端口不可用，请换一个')
    expect(groupNotEmptyText('primary_group', 'x')).toContain('主组')
    expect(groupNotEmptyText('not_empty', 'x')).toContain('成员')
    expect(groupNotEmptyText(null, 'fallback')).toBe('fallback')
    expect(sudoFileNotManagedText('dir_unavailable', 'x')).toBe('/etc/sudoers.d 目录不可用')
    expect(sudoFileNotManagedText(null, 'x')).toBe('x')
    expect(sudoFixSkippedReasonText('symlink_or_invalid')).toContain('符号链接')
    expect(sudoFixSkippedReasonText('other')).toBe('other')
    expect(sshKeyInvalidReasonText('invalid_format')).toBe('公钥格式无效')
    expect(sshKeyInvalidReasonText(null)).toBe('公钥格式无效')
    expect(sshKeyInvalidReasonText('too_long')).toBe('公钥内容过长')
  })

  it('格式化与选项：空值 — / 字节 B·KB·MB·GB / 下拉选项', () => {
    expect(textOrDash(null)).toBe('—')
    expect(textOrDash('')).toBe('—')
    expect(textOrDash('x')).toBe('x')
    expect(formatSize(null)).toBe('—')
    expect(formatSize(0)).toBe('0 B')
    expect(formatSize(1023)).toBe('1023 B')
    expect(formatSize(1024)).toBe('1.0 KB')
    expect(formatSize(1024 * 1024 * 1.5)).toBe('1.5 MB')
    expect(formatSize(1024 * 1024 * 1024)).toBe('1.0 GB')

    expect(userFilterOptions.map((o) => o.value)).toEqual(['all', 'regular', 'system', 'locked'])
    expect(userFilterQuery('all')).toBeUndefined()
    expect(userFilterQuery('locked')).toBe('locked')
    expect(taskActionQuery('')).toBeUndefined()
    expect(taskActionQuery('fail2ban_install')).toBe('fail2ban_install')
    expect(taskStatusQuery('')).toBeUndefined()
    expect(taskStatusQuery('failed')).toBe('failed')
    expect(userOptionLabel({ username: 'alice', uid: 1000 })).toBe('alice（UID 1000）')
    expect(groupOptionLabel({ name: 'devops', gid: 1001 })).toBe('devops（GID 1001）')
  })

  it('en-US 下中文映射切英文（无中文残留）', () => {
    setLang('en-US')
    const user: Pick<SecurityUserItem, 'isProtected' | 'isRegular'> = {
      isProtected: false,
      isRegular: true
    }
    expect(userTypeTag(user).label).not.toMatch(/[\u4e00-\u9fff]/)
    expect(checkFixActionText('disable_password_auth')).not.toMatch(/[\u4e00-\u9fff]/)
    expect(activeStateTag('active').label).not.toMatch(/[\u4e00-\u9fff]/)
  })
})
