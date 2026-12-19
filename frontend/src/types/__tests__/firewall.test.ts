/**
 * firewall v0.7 增量类型测试（api-firewall.md v1.1 / PageSpec firewall admin v1.1）：
 * capabilities 能力面契约（D-19）、FW_005 三维度 data 收窄与文案（5.3，Gate 1 W-03——
 * clientIp 为空时替代文案）、FW_011~015 登记与文案卫生（F-07）。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import {
  FW_ERROR_TEXT,
  dangerClientIpText,
  dangerHintText,
  isDangerInfo
} from '@/types/firewall'
import type { FirewallBackendStatusData, FirewallDangerInfo } from '@/types/firewall'
import type { FirewallCapability } from '@/types/firewall'

afterEach(() => {
  resetLang()
})

describe('capabilities 能力面（v1.1 D-19：页签照此渲染，前端不自行推断）', () => {
  it('FirewallCapability 四值类型（编译期收敛，运行时抽验形状契约）', () => {
    // 类型存在性由编译保证；此处锁定取值域与 04-business-enum/D-19 的四个字面量
    const all: FirewallCapability[] = ['port_rule', 'service_rule', 'address_rule', 'zone']
    expect(all).toHaveLength(4)
  })

  it('status 契约含 capabilities 字段（ufw 无 service_rule/zone；合成兜底 capabilities=[]）', () => {
    const ufw: FirewallBackendStatusData = {
      backend: 'ufw',
      active: true,
      version: '0.34',
      supportedActions: ['allow', 'deny', 'reject', 'limit'],
      capabilities: ['port_rule', 'address_rule'],
      generatedAt: '2026-11-30T00:00:00Z'
    }
    expect(ufw.capabilities).not.toContain('zone')
    const none: FirewallBackendStatusData = {
      backend: 'none',
      active: false,
      version: null,
      supportedActions: [],
      capabilities: [],
      generatedAt: '2026-11-30T00:00:00Z'
    }
    expect(none.capabilities).toEqual([])
  })
})

describe('isDangerInfo（FW_005 data 收窄，ApiError.data 为 unknown）', () => {
  const base = { panelPort: 8443, rulePort: '8443', action: 'deny', hint: '' }

  it('三维度 hit 均收窄通过，可选字段透传', () => {
    for (const hit of ['panel_port', 'client_source', 'zone_switch'] as const) {
      expect(isDangerInfo({ ...base, hit })).toBe(true)
    }
    const info: unknown = {
      hit: 'client_source',
      panelPort: 8443,
      rulePort: 'any',
      action: 'deny',
      hint: '',
      address: '203.0.113.0/24',
      clientIp: '198.51.100.7'
    }
    expect(isDangerInfo(info)).toBe(true)
  })

  it('缺 hit / hit 未知 / 非对象 → 拒绝（v1.0 旧四字段 shape 不再收窄）', () => {
    expect(isDangerInfo({ ...base })).toBe(false) // 旧 shape 无 hit
    expect(isDangerInfo({ ...base, hit: 'other' })).toBe(false)
    expect(isDangerInfo({ hit: 'panel_port', panelPort: 'x', rulePort: '80', action: 'deny' })).toBe(false)
    expect(isDangerInfo(null)).toBe(false)
    expect(isDangerInfo('x')).toBe(false)
  })
})

describe('dangerHintText（PageSpec 5.3 警示文案；clientIp 空 → 替代文案，Gate 1 W-03）', () => {
  const info = (over: Partial<FirewallDangerInfo>): FirewallDangerInfo =>
    ({
      hit: 'panel_port',
      panelPort: 8443,
      rulePort: '8443',
      action: 'deny',
      hint: '',
      ...over
    }) as FirewallDangerInfo

  it('data.hint 服务端优先（自然语言原文呈现）', () => {
    const text = dangerHintText(info({ hint: '服务端给出的原因。' }))
    expect(text).toBe('服务端给出的原因。')
  })

  it('三维度 hint 缺失时按 PageSpec 固定文案回退', () => {
    expect(dangerHintText(info({ hit: 'panel_port' }))).toContain('服务器本地 / SSH 救援通道')
    expect(dangerHintText(info({ hit: 'client_source', clientIp: '198.51.100.7' }))).toContain(
      '包含你当前访问面板所用的地址'
    )
    expect(dangerHintText(info({ hit: 'zone_switch', zone: 'drop' }))).toContain('目标区域未放行面板自身端口')
  })

  it('client_source 且 clientIp 为空（null/undefined/空串）→ 「无法确定你当前的访问地址」替代文案', () => {
    for (const clientIp of [undefined, null, '']) {
      const text = dangerHintText(info({ hit: 'client_source', clientIp: clientIp as string | null | undefined }))
      expect(text).toContain('无法确定你当前的访问地址')
      expect(text).toContain('把你挡在面板之外')
      expect(text).not.toContain('包含你当前访问面板所用的地址')
    }
  })

  it('info=null（data 收窄失败，正常 UI 不可达）→ 端口维度兜底文案，不呈现空警示', () => {
    expect(dangerHintText(null)).toContain('服务器本地 / SSH 救援通道')
  })
})

describe('dangerClientIpText（命中详情「你的访问地址」行；为空不显示该行）', () => {
  it('有值原样呈现；null/undefined/空串 → null（改用替代文案）', () => {
    expect(dangerClientIpText({ hit: 'client_source', panelPort: 1, rulePort: 'x', action: 'deny', hint: '', clientIp: '198.51.100.7' })).toBe('198.51.100.7')
    expect(dangerClientIpText({ hit: 'client_source', panelPort: 1, rulePort: 'x', action: 'deny', hint: '' })).toBeNull()
    expect(dangerClientIpText({ hit: 'client_source', panelPort: 1, rulePort: 'x', action: 'deny', hint: '', clientIp: null })).toBeNull()
    expect(dangerClientIpText(null)).toBeNull()
  })
})

describe('FW_011~015 登记与文案卫生（PageSpec 第 1 节 v1.1）', () => {
  it('五码文案与 PageSpec 一致', () => {
    expect(FW_ERROR_TEXT['FW_011']).toBe('请输入单个 IP 或网段')
    expect(FW_ERROR_TEXT['FW_012']).toBe('请从列表中选择一个服务')
    expect(FW_ERROR_TEXT['FW_013']).toBe('该功能仅适用于 firewalld')
    expect(FW_ERROR_TEXT['FW_014']).toBe('区域不存在（可能已在面板外变更）')
    expect(FW_ERROR_TEXT['FW_015']).toBe('网卡不存在，请刷新后重试')
  })

  it('新增文案卫生：无感叹号、无内部编号进用户面（F-07）', () => {
    for (const code of ['FW_011', 'FW_012', 'FW_013', 'FW_014', 'FW_015']) {
      const text = FW_ERROR_TEXT[code]
      expect(text).toBeTruthy()
      expect(text).not.toMatch(/[！!]/)
      expect(text).not.toMatch(/FW_\d/)
    }
  })
})

describe('i18n 文案随语言切换（FW_ERROR_TEXT / dangerHintText）', () => {
  const info = (over: Partial<FirewallDangerInfo>): FirewallDangerInfo =>
    ({
      hit: 'panel_port',
      panelPort: 8443,
      rulePort: '8443',
      action: 'deny',
      hint: '',
      ...over
    }) as FirewallDangerInfo

  it('zh-CN 原样返回中文原文（导出形态不变，属性访问仍为 string）', () => {
    expect(FW_ERROR_TEXT['FW_011']).toBe('请输入单个 IP 或网段')
    expect(dangerHintText(info({ hit: 'panel_port' }))).toBe(
      '此操作可能导致面板失去访问，确认执行前请确保保有服务器本地 / SSH 救援通道。'
    )
    expect(dangerHintText(info({ hit: 'zone_switch' }))).toBe(
      '目标区域未放行面板自身端口，切换后可能导致面板失去访问。确认执行前请确保保有服务器本地 / SSH 救援通道。'
    )
  })

  it('en-US：错误文案映射表与三维度警示文案（含 clientIp 空替代文案）切到英文', () => {
    setLang('en-US')
    expect(dangerHintText(info({ hit: 'panel_port' }))).toBe(
      'This operation may cut off access to the panel. Before confirming, make sure you have local server or SSH recovery access.'
    )
    expect(dangerHintText(info({ hit: 'client_source', clientIp: '198.51.100.7' }))).toBe(
      'The address range in this list rule includes the address you are using to access the panel. You may lose access immediately after applying it. Before confirming, make sure you have local server or SSH recovery access.'
    )
    expect(dangerHintText(info({ hit: 'zone_switch' }))).toBe(
      'The target zone does not allow the panel\'s own port. Switching to it may cut off access to the panel. Before confirming, make sure you have local server or SSH recovery access.'
    )
    expect(dangerHintText(info({ hit: 'client_source', clientIp: null }))).toBe(
      'Your current access address could not be determined, so this list rule may lock you out of the panel. Before confirming, make sure you have local server or SSH recovery access.'
    )
    expect(dangerHintText(null)).toBe(
      'This operation may cut off access to the panel. Before confirming, make sure you have local server or SSH recovery access.'
    )
    expect(FW_ERROR_TEXT['FW_006']).toBe('An equivalent rule already exists; it was not added again.')
    expect(FW_ERROR_TEXT['FW_007']).toBe('The permanent configuration was written, but applying it at runtime failed.')
    expect(FW_ERROR_TEXT['FW_010']).toBe(
      'Firewall backend unavailable (for example, the firewalld service is stopped)'
    )
    expect(FW_ERROR_TEXT['FW_011']).toBe('Enter a single IP or network')
    expect(FW_ERROR_TEXT['FW_012']).toBe('Select a service from the list')
    expect(FW_ERROR_TEXT['FW_013']).toBe('This feature is only available with firewalld')
    expect(FW_ERROR_TEXT['FW_014']).toBe('Zone not found (it may have been changed outside the panel).')
    expect(FW_ERROR_TEXT['FW_015']).toBe('Interface not found. Refresh and try again.')
  })

  it('en-US：FW_ERROR_TEXT 全部条目均有英文译文（不缺词条回落中文）', () => {
    setLang('en-US')
    for (const code of Object.keys(FW_ERROR_TEXT)) {
      expect(FW_ERROR_TEXT[code], code).not.toMatch(/[\u4e00-\u9fff]/)
    }
  })

  it('服务端 data.hint 原样呈现，不二次翻译', () => {
    setLang('en-US')
    expect(dangerHintText(info({ hint: 'Server-provided reason.' }))).toBe('Server-provided reason.')
  })
})
