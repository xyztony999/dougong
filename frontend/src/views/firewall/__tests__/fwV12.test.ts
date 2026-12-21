/**
 * v0.8.1 B4 firewall 防火墙增强（PageSpec admin v1.2 / readonly v1.2；api-firewall.md v1.2）测试：
 *   ① API 层 17 个新 Action（6 读 + 11 写）路径/方法
 *   ② 类型层：能力面六项扩展 / 六类 DTO 可空字段 / FW_016 data 收窄 / FW_ERROR_TEXT 020
 *   ③ 纯函数：端口形态与单 IP 预校验、ICMP 类型释义、国家/地址展示口径
 *   ④ 页签矩阵：按 capabilities 渲染（ufw 五 / firewalld 十）
 *   ⑤ 写动作与确认链路：FW_005 与 FW_016 共用 confirmDanger（服务端权威顺序）、表单弹窗外置
 *   ⑥ FW_016 高风险确认 Modal 与详情行；changed=false 幂等不重拉；FW_017~020 字段/弹窗错误
 *   ⑦ readonly 负空间：新表操作列 admin 专属、无添加按钮、地址伪装只读 NTag
 *   ⑧ store：懒加载 / 写后重拉 / 区域切换标记过期
 *   ⑨ 文案：新增源 t() 字面量键都在 EN_US_DICT（含 action 语境词条）且英文不含中文
 */
import { afterEach, describe, expect, it } from 'vitest'
import apiSource from '@/api/firewall.ts?raw'
import storeSource from '@/stores/firewall.ts?raw'
import typesSource from '@/types/firewall.ts?raw'
import viewSource from '../index.vue?raw'
import metaSource from '../firewallMeta.ts?raw'
import forwardModalSource from '../components/AddForwardRuleModal.vue?raw'
import icmpModalSource from '../components/AddIcmpRuleModal.vue?raw'
import outboundModalSource from '../components/AddOutboundRuleModal.vue?raw'
import geoModalSource from '../components/GeoRuleModal.vue?raw'
import appModalSource from '../components/AddAppRuleModal.vue?raw'
import { EN_US_DICT } from '@/i18n/locales/en-US'
import { resetLang, setLang } from '@/i18n'
import {
  FW_ERROR_TEXT,
  highRiskActionLabel,
  highRiskHintText,
  isDangerInfo,
  isHighRiskInfo
} from '@/types/firewall'
import {
  countryLabel,
  destinationText,
  entryCountText,
  icmpTypeLabel,
  icmpTypeMeaning,
  isValidPortRange,
  isValidSingleIp,
  isValidSinglePort,
  toAddrText
} from '../firewallMeta'

const script = viewSource.slice(0, viewSource.indexOf('</script>'))
const template = viewSource.slice(viewSource.indexOf('<template>'))
const templateNoComments = template.replace(/<!--[\s\S]*?-->/g, '')

function fnBody(src: string, marker: string): string {
  const start = src.indexOf(marker)
  expect(start, `缺少 ${marker}`).toBeGreaterThanOrEqual(0)
  const rest = src.slice(start + marker.length)
  const next = rest.search(/\n(?:export\s+)?(?:async\s+)?function\s|\n<\/script>/)
  return next === -1 ? src.slice(start) : src.slice(start, start + marker.length + next)
}

afterEach(() => {
  resetLang()
})

describe('① API 层（v1.2 +17：6 读两角色 + 11 写 admin+CSRF）', () => {
  const GETS: ReadonlyArray<[string, string]> = [
    ['forwardRuleList', '/firewall/forward-rule/list'],
    ['masqueradeStatus', '/firewall/masquerade/status'],
    ['icmpRuleList', '/firewall/icmp-rule/list'],
    ['outboundRuleList', '/firewall/outbound-rule/list'],
    ['geoRuleList', '/firewall/geo-rule/list'],
    ['appRuleList', '/firewall/app-rule/list']
  ]
  const POSTS: ReadonlyArray<[string, string]> = [
    ['forwardRuleCreate', '/firewall/forward-rule/create'],
    ['forwardRuleDelete', '/firewall/forward-rule/delete'],
    ['masqueradeSet', '/firewall/masquerade/set'],
    ['icmpRuleCreate', '/firewall/icmp-rule/create'],
    ['icmpRuleDelete', '/firewall/icmp-rule/delete'],
    ['outboundRuleCreate', '/firewall/outbound-rule/create'],
    ['outboundRuleDelete', '/firewall/outbound-rule/delete'],
    ['geoRuleCreate', '/firewall/geo-rule/create'],
    ['geoRuleDelete', '/firewall/geo-rule/delete'],
    ['appRuleCreate', '/firewall/app-rule/create'],
    ['appRuleDelete', '/firewall/app-rule/delete']
  ]

  it('6 读 GET 端点与函数一一对应', () => {
    for (const [name, path] of GETS) {
      const body = fnBody(apiSource, `export function ${name}(`)
      expect(body, name).toContain(`'${path}'`)
      expect(body, name).not.toContain("method: 'POST'")
    }
  })

  it('11 写 POST 端点与函数一一对应（CSRF 由 http.ts 统一注入）', () => {
    for (const [name, path] of POSTS) {
      const body = fnBody(apiSource, `export function ${name}(`)
      expect(body, name).toContain(`'${path}'`)
      expect(body, name).toContain("method: 'POST'")
    }
    expect(apiSource).toContain('31 Action')
  })
})

describe('② 类型层（api v1.2 字段如实）', () => {
  it('capabilities 扩六项（forward_port / masquerade / icmp_block / geo_block / outbound_rule / app_rule）', () => {
    for (const cap of ['forward_port', 'masquerade', 'icmp_block', 'geo_block', 'outbound_rule', 'app_rule']) {
      expect(typesSource).toContain(`'${cap}'`)
    }
    expect(typesSource).toMatch(/export type FirewallCapability =[\s\S]*?'forward_port'[\s\S]*?'app_rule'/)
  })

  it('可空字段显式 null：toAddr / destination / v4EntryCount / v6EntryCount / isPanelPort', () => {
    expect(typesSource).toMatch(/export interface FirewallForwardRuleItem \{[\s\S]*?toAddr: string \| null[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface FirewallOutboundRuleItem \{[\s\S]*?destination: string \| null[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface FirewallGeoRuleItem \{[\s\S]*?v4EntryCount: number \| null[\s\S]*?v6EntryCount: number \| null[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface FirewallAppRuleItem \{[\s\S]*?isPanelPort: boolean \| null[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface FirewallMasqueradeSetResult \{[\s\S]*?enabled: boolean[\s\S]*?changed: boolean[\s\S]*?\n\}/)
    expect(typesSource).toMatch(/export interface FirewallGeoCountry \{[\s\S]*?code: string[\s\S]*?name: string[\s\S]*?\n\}/)
  })

  it('FW_016 data 收窄与错误码 FW_016~020', () => {
    expect(isHighRiskInfo({ action: 'forward_add', risk: 'high_risk', hint: 'h' })).toBe(true)
    expect(isHighRiskInfo({ action: '' })).toBe(false)
    expect(isHighRiskInfo(null)).toBe(false)
    expect(isDangerInfo({ hit: 'client_source', panelPort: 8080, rulePort: '1.2.3.0/24', action: 'create', hint: '' })).toBe(true)
    for (const code of ['FW_016', 'FW_017', 'FW_018', 'FW_019', 'FW_020']) {
      expect(FW_ERROR_TEXT[code], code).toBeTruthy()
    }
    expect(highRiskActionLabel('forward_add')).toBe('添加端口转发')
    expect(highRiskActionLabel('masquerade_disable')).toBe('关闭地址伪装')
    expect(highRiskActionLabel('geo_delete')).toBe('删除地区封禁')
    expect(highRiskActionLabel('unknown_action')).toBe('unknown_action')
    expect(highRiskHintText(null)).toBe('该操作会直接影响主机网络转发/封禁行为，请确认后执行。')
    expect(highRiskHintText({ action: 'geo_add', risk: 'high_risk', hint: 'server hint' })).toBe('server hint')
  })

  it('en-US：FW_ERROR_TEXT 与 FW_016 文案均有英文译文', () => {
    setLang('en-US')
    for (const code of Object.keys(FW_ERROR_TEXT)) {
      expect(FW_ERROR_TEXT[code], code).not.toMatch(/[\u4e00-\u9fff]/)
    }
    expect(highRiskActionLabel('forward_add')).toBe('Add port forward')
    expect(highRiskActionLabel('masquerade_enable')).toBe('Enable masquerading')
    expect(highRiskHintText(null)).toBe(
      'This operation directly affects host network forwarding or blocking. Confirm before continuing.'
    )
  })
})

describe('③ 纯函数：表单预校验与展示口径', () => {
  it('端口形态：N 或 N-M，1-65535 且 N≤M（FW_001）', () => {
    expect(isValidPortRange('80')).toBe(true)
    expect(isValidPortRange('8080-8090')).toBe(true)
    expect(isValidPortRange('80-80')).toBe(true)
    expect(isValidPortRange('0')).toBe(false)
    expect(isValidPortRange('65536')).toBe(false)
    expect(isValidPortRange('8090-8080')).toBe(false)
    expect(isValidPortRange('80-')).toBe(false)
    expect(isValidPortRange('abc')).toBe(false)
    expect(isValidSinglePort('443')).toBe(true)
    expect(isValidSinglePort('1-2')).toBe(false)
    expect(isValidSinglePort('0')).toBe(false)
    expect(isValidSinglePort('65536')).toBe(false)
  })

  it('单个 IP 校验：不带掩码；IPv4 / IPv6（端口转发目标地址 FW_011）', () => {
    expect(isValidSingleIp('203.0.113.10')).toBe(true)
    expect(isValidSingleIp('2001:db8::1')).toBe(true)
    expect(isValidSingleIp('203.0.113.0/24')).toBe(false)
    expect(isValidSingleIp('example.com')).toBe(false)
    expect(isValidSingleIp('')).toBe(false)
  })

  it('ICMP 类型释义：常见类型附中文，未收录原样显示', () => {
    expect(icmpTypeMeaning('echo-request')).toBe('回显请求（ping）')
    expect(icmpTypeLabel('echo-request')).toBe('echo-request（回显请求（ping））')
    expect(icmpTypeMeaning('mystery-type')).toBe('')
    expect(icmpTypeLabel('mystery-type')).toBe('mystery-type')
    setLang('en-US')
    expect(icmpTypeLabel('echo-request')).toBe('echo-request (Echo request (ping))')
  })

  it('展示口径：国家标签 / 端口转发目标地址 null=本机 / 出站目标 null=任意 / 地址段 null=—', () => {
    expect(countryLabel({ code: 'CN', name: '中国' })).toBe('中国（CN）')
    expect(toAddrText(null)).toBe('本机')
    expect(toAddrText('203.0.113.10')).toBe('203.0.113.10')
    expect(destinationText(null)).toBe('任意')
    expect(destinationText('10.0.0.0/8')).toBe('10.0.0.0/8')
    expect(entryCountText(null)).toBe('—')
    expect(entryCountText(42)).toBe('42')
    expect(metaSource).toContain('isValidIpv4')
  })
})

describe('④ 页签矩阵（按 capabilities 渲染：ufw 五 / firewalld 十）', () => {
  it('visibleTabs 逐一按能力面 gate（六项新增）', () => {
    for (const cap of ['forward_port', 'masquerade', 'icmp_block', 'outbound_rule', 'geo_block', 'app_rule']) {
      expect(script).toContain(`caps.includes('${cap}')`)
    }
    for (const tab of ['rules', 'serviceRules', 'appRules', 'addressRules', 'zones', 'forwards', 'masquerade', 'icmpRules', 'outboundRules', 'geoRules', 'ports']) {
      expect(viewSource, `页签 ${tab} 缺少 n-tab-pane`).toMatch(new RegExp(`name="${tab}"`))
    }
  })
})

describe('⑤ 写动作与确认链路（触发 → 弹窗/确认 → Action → 端点）', () => {
  it('六个新表单弹窗：admin 专属渲染、v-model:show 与 @submit 绑定、提交调用对应写 Action', () => {
    const modals: ReadonlyArray<[string, string, string, string]> = [
      ['add-forward-rule-modal', 'forwardDialogShow', 'onForwardCreateSubmit', 'forwardRuleCreate'],
      ['add-icmp-rule-modal', 'icmpDialogShow', 'onIcmpCreateSubmit', 'icmpRuleCreate'],
      ['add-outbound-rule-modal', 'outboundDialogShow', 'onOutboundCreateSubmit', 'outboundRuleCreate'],
      ['geo-rule-modal', 'geoDialogShow', 'onGeoCreateSubmit', 'geoRuleCreate'],
      ['add-app-rule-modal', 'appDialogShow', 'onAppCreateSubmit', 'appRuleCreate']
    ]
    for (const [tag, model, submit, action] of modals) {
      expect(viewSource, tag).toMatch(new RegExp(`<${tag}[\\s\\S]*?v-if="authStore\\.isAdmin"[\\s\\S]*?v-model:show="${model}"[\\s\\S]*?@submit="${submit}"`))
      expect(script, action).toMatch(new RegExp(`await ${action}\\(`))
    }
  })

  it('添加按钮只打开弹窗（不自带执行）；表单弹窗提交函数才发请求', () => {
    expect(viewSource).toMatch(/v-if="authStore\.isAdmin"[\s\S]{0,160}@click="openAddForwardDialog\(\)"/)
    expect(viewSource).toMatch(/v-if="authStore\.isAdmin"[\s\S]{0,160}@click="openAddIcmpDialog\(\)"/)
    expect(viewSource).toMatch(/v-if="authStore\.isAdmin"[\s\S]{0,160}@click="openAddOutboundDialog\(\)"/)
    expect(viewSource).toMatch(/v-if="authStore\.isAdmin"[\s\S]{0,160}@click="openAddGeoDialog\(\)"/)
    expect(viewSource).toMatch(/v-if="authStore\.isAdmin"[\s\S]{0,160}@click="openAddAppDialog\(\)"/)
    for (const fn of ['openAddForwardDialog', 'openAddIcmpDialog', 'openAddOutboundDialog', 'openAddGeoDialog', 'openAddAppDialog']) {
      const body = fnBody(script, `function ${fn}(`)
      expect(body, fn).not.toMatch(/Rule(Create|Delete)\(/)
    }
    expect(fnBody(script, 'async function onForwardCreateSubmit(')).toContain('execForwardCreate(values, false)')
    expect(fnBody(script, 'async function onGeoCreateSubmit(')).toContain('execGeoCreate(countryCode, false')
  })

  it('删除类操作走 NPopconfirm，确认回调才执行对应 exec（不自带执行）', () => {
    expect(script).toContain('onPositiveClick: () => void execForwardDelete(row.ruleKey, false)')
    expect(script).toContain('onPositiveClick: () => void execIcmpDelete(row.ruleKey)')
    expect(script).toContain('onPositiveClick: () => void execOutboundDelete(row.ruleKey)')
    expect(script).toContain('onPositiveClick: () => void execGeoDelete(row.ruleKey, false)')
    expect(script).toContain('onPositiveClick: () => void execAppDelete(row.ruleKey, false)')
    for (const fn of ['execForwardDelete', 'execIcmpDelete', 'execOutboundDelete', 'execGeoDelete', 'execAppDelete']) {
      expect(fnBody(script, `async function ${fn}(`)).toContain('await ')
    }
  })

  it('FW_005 与 FW_016 共用授权：pendingDanger 扩展七类，确认后带 confirmDanger=true 重提', () => {
    for (const kind of ['forwardRuleCreate', 'forwardRuleDelete', 'masqueradeSet', 'geoRuleCreate', 'geoRuleDelete', 'appRuleCreate', 'appRuleDelete']) {
      expect(script, `pendingDanger 缺少 ${kind}`).toContain(`kind: '${kind}'`)
      expect(script, `onDangerConfirm 缺少 ${kind} 分支`).toContain(`case '${kind}'`)
    }
    expect(fnBody(script, 'async function execForwardCreate(')).toContain('confirmDanger: confirmed ? true : undefined')
    expect(fnBody(script, 'async function execForwardDelete(')).toContain('confirmDanger: confirmed ? true : undefined')
    expect(fnBody(script, 'async function execMasquerade(')).toContain('confirmDanger: confirmed ? true : undefined')
    expect(fnBody(script, 'async function execGeoCreate(')).toContain('confirmDanger: confirmed ? true : undefined')
    expect(fnBody(script, 'async function execGeoDelete(')).toContain('confirmDanger: confirmed ? true : undefined')
    expect(fnBody(script, 'async function execAppCreate(')).toContain('confirmDanger: confirmed ? true : undefined')
    expect(fnBody(script, 'async function execAppDelete(')).toContain('confirmDanger: confirmed ? true : undefined')
    // 首次提交不带 confirmDanger：各入口提交函数传 false
    expect(fnBody(script, 'async function onForwardCreateSubmit(')).toContain('execForwardCreate(values, false)')
    expect(fnBody(script, 'async function onAppCreateSubmit(')).toContain('execAppCreate(values, false)')
  })

  it('FW_016 高风险确认 Modal：服务端权威触发，确认按钮为唯一执行点；操作中文化 + 关键参数详情', () => {
    expect(template).toContain(":title=\"t('高风险操作确认')\"")
    expect(template).toContain('该操作会直接影响主机网络转发/封禁行为，请确认后执行。')
    expect(template).toContain(':loading="highRiskBusy" @click="onHighRiskConfirm()"')
    expect(script).toContain('highRiskActionLabel(info.action)')
    expect(script).toContain('const highRiskDetailRows = computed')
    expect(fnBody(script, 'async function onHighRiskConfirm(')).toContain("case 'forwardRuleCreate':")
    expect(fnBody(script, 'async function onHighRiskConfirm(')).toContain("case 'masqueradeSet':")
    expect(fnBody(script, 'async function onHighRiskConfirm(')).toContain("case 'geoRuleCreate':")
    // FW_016 分派：各写动作错误处理调用 openHighRisk
    for (const fn of ['handleForwardCreateError', 'handleForwardDeleteError', 'handleMasqueradeError', 'handleGeoCreateError', 'handleGeoDeleteError']) {
      expect(fnBody(script, `function ${fn}(`), fn).toContain("e.is('FW_016')")
      expect(fnBody(script, `function ${fn}(`), fn).toContain('openHighRisk(')
    }
    // FW_005 来源维度（geo）带 countryCode 说明
    expect(script).toContain("if (info.countryCode != null && info.countryCode !== '')")
  })

  it('地址伪装：开关非乐观更新；changed=true 重拉，changed=false 仅提示不重拉；不自动弹 FW_016', () => {
    const exec = fnBody(script, 'async function execMasquerade(')
    expect(exec).toContain('if (out.changed)')
    expect(exec).toContain('await store.loadMasquerade()')
    const elseSeg = exec.slice(exec.indexOf('} else {'))
    expect(elseSeg).toContain('message.info')
    expect(elseSeg).not.toContain('loadMasquerade()')
    const toggle = fnBody(script, 'function onMasqueradeToggle(')
    expect(toggle).toContain('if (!authStore.isAdmin) return')
    expect(toggle).toContain('void execMasquerade(enabled, false)')
    expect(template).toContain('@update:value="onMasqueradeToggle"')
  })
})

describe('⑥ 错误与结果分流（FW_017~020 / FW_003 / FW_006 / FW_007 / FW_008）', () => {
  it('FW_017 国家字段错误；FW_018 弹窗内 NAlert + 原因 + 重试（保持打开）；FW_019/FW_020 字段错误', () => {
    const geo = fnBody(script, 'function handleGeoCreateError(')
    expect(geo).toContain("e.is('FW_017')")
    expect(geo).toContain("geoFieldError.value = FW_ERROR_TEXT['FW_017']")
    expect(geo).toContain("e.is('FW_018')")
    expect(geo).toContain("t('获取 {name} 地址段失败：{reason}'")
    expect(geo).not.toContain('loadGeoRules()')
    const icmp = fnBody(script, 'function handleIcmpCreateError(')
    expect(icmp).toContain("e.is('FW_019')")
    expect(icmp).toContain("icmpServerError.value = FW_ERROR_TEXT['FW_019']")
    const app = fnBody(script, 'function handleAppCreateError(')
    expect(app).toContain("e.is('FW_020')")
    expect(app).toContain("appServerErrors.value = { ...appServerErrors.value, app: FW_ERROR_TEXT['FW_020'] }")
    expect(geoModalSource).toContain('@click="onRetry"')
    expect(geoModalSource).toContain('sourceError: string | null')
    expect(script).toContain("function onGeoRetry(): void")
    expect(fnBody(script, 'function onGeoRetry(')).toContain('execGeoCreate(attempt.code, false, attempt.name)')
  })

  it('FW_003 不存在 → warning + 重拉对应清单；应用配置增删标记端口对照过期', () => {
    expect(fnBody(script, 'function handleForwardDeleteError(')).toContain("e.is('FW_003')")
    expect(fnBody(script, 'function handleForwardDeleteError(')).toContain('void store.loadForwardRules()')
    expect(fnBody(script, 'function handleGeoDeleteError(')).toContain('void store.loadGeoRules()')
    const appCreate = fnBody(script, 'async function execAppCreate(')
    expect(appCreate).toContain('await store.loadAppRules()')
    expect(appCreate).toContain('store.markPortsStale()')
    const appDelete = fnBody(script, 'async function execAppDelete(')
    expect(appDelete).toContain('store.markPortsStale()')
  })

  it('表单弹窗前端预校验：端口/单 IP/CIDR/必选（服务端 FW_001/002/011 兜底）', () => {
    expect(forwardModalSource).toContain('isValidPortRange')
    expect(forwardModalSource).toContain('isValidSinglePort')
    expect(forwardModalSource).toContain('isValidSingleIp')
    expect(forwardModalSource).toContain("{{ t('下一步') }}")
    expect(icmpModalSource).toContain(':disabled="submitDisabled"')
    expect(icmpModalSource).toContain('icmpTypeLabel')
    expect(outboundModalSource).toContain('isValidCidr')
    expect(outboundModalSource).toContain("['allow', 'deny', 'reject'] as FirewallRuleAction[]")
    expect(appModalSource).toContain('isValidCidr')
    expect(appModalSource).toContain("['allow', 'deny', 'reject'] as FirewallRuleAction[]")
    expect(geoModalSource).toContain('availableCountries')
    expect(geoModalSource).toContain("{{ t('下一步') }}")
  })
})

describe('⑦ readonly 负空间（ADR-018）', () => {
  it('五张新表操作列均 admin 专属渲染', () => {
    for (const name of ['forwardColumns', 'icmpColumns', 'outboundColumns', 'geoColumns', 'appColumns']) {
      const start = script.indexOf(`const ${name}`)
      expect(start, name).toBeGreaterThanOrEqual(0)
      const body = script.slice(start, start + 4500)
      expect(body, `${name} 缺少 admin 专属操作列 gate`).toMatch(/if \(authStore\.isAdmin\)/)
    }
  })

  it('地址伪装：readonly 仅只读 NTag（无 NSwitch）；两角色状态呈现一致', () => {
    const pane = template.slice(template.indexOf("name=\"masquerade\""), template.indexOf("name=\"icmpRules\""))
    expect(pane).toContain('v-if="authStore.isAdmin"')
    expect(pane).toContain(':type="store.masquerade?.enabled === true ? \'success\' : \'default\'"')
    expect(pane).toContain("store.masquerade?.enabled === true ? t('已开启') : t('未开启')")
    const sw = pane.slice(pane.indexOf('<n-switch'))
    expect(sw.slice(0, 80)).toContain('v-if="authStore.isAdmin"')
  })
})

describe('⑧ store：懒加载 / 写后重拉 / 过期标记', () => {
  it('六类新清单 loader 与 ensureTabLoaded / reloadTab 分支齐全', () => {
    const pairs: ReadonlyArray<[string, string]> = [
      ['loadForwardRules', 'forwards'],
      ['loadMasquerade', 'masquerade'],
      ['loadIcmpRules', 'icmpRules'],
      ['loadOutboundRules', 'outboundRules'],
      ['loadGeoRules', 'geoRules'],
      ['loadAppRules', 'appRules']
    ]
    for (const [fn, tab] of pairs) {
      expect(fnBody(storeSource, `async function ${fn}(`)).toContain('await fetch')
      expect(storeSource).toContain(`case '${tab}':`)
    }
  })

  it('clearAllLists 清空六类投影；区域切换使端口转发/ICMP 清单过期', () => {
    const clear = fnBody(storeSource, 'function clearAllLists(')
    for (const field of ['forwardRuleItems', 'masquerade', 'icmpRuleItems', 'outboundRuleItems', 'geoRuleItems', 'appRuleItems']) {
      expect(clear, field).toContain(`${field}.value`)
    }
    const stale = fnBody(storeSource, 'function markAllRuleListsStale(')
    expect(stale).toContain('forwardRuleStale.value = true')
    expect(stale).toContain('icmpRuleStale.value = true')
  })
})

describe('⑨ 文案 / 卫生', () => {
  it('新增源 t() 字面量键都在 EN_US_DICT；action 语境词条齐备', () => {
    const sources = [apiSource, typesSource, metaSource, viewSource, forwardModalSource, icmpModalSource, outboundModalSource, geoModalSource, appModalSource, storeSource]
    const keys = new Set<string>()
    for (const src of sources) {
      for (const m of src.matchAll(/\bt\(\s*'([^']*)'/g)) keys.add(m[1])
    }
    for (const key of keys) {
      expect(EN_US_DICT[key], `缺少英文词条：${key}`).toBeDefined()
      expect(EN_US_DICT[key]).not.toMatch(/[\u4e00-\u9fff]/)
    }
    for (const key of [
      '添加应用配置规则 [action]',
      '添加端口转发规则 [action]',
      '添加地区封禁 [action]',
      '添加 ICMP 阻断 [action]',
      '添加出站规则 [action]',
      '开启地址伪装 [action]',
      '关闭地址伪装 [action]',
      '删除地区封禁 [action]',
      '删除应用配置规则 [action]'
    ]) {
      expect(EN_US_DICT[key], key).toBeDefined()
    }
  })

  it('新视图/弹窗文案卫生：无错误码字样进模板、无全角感叹号堆叠；样式只用主题令牌', () => {
    for (const tpl of [
      templateNoComments,
      forwardModalSource.slice(forwardModalSource.indexOf('<template>')),
      icmpModalSource.slice(icmpModalSource.indexOf('<template>')),
      outboundModalSource.slice(outboundModalSource.indexOf('<template>')),
      geoModalSource.slice(geoModalSource.indexOf('<template>')),
      appModalSource.slice(appModalSource.indexOf('<template>'))
    ]) {
      expect(tpl.match(/FW_\d{3}/g)).toBeNull()
      expect(tpl.includes('！')).toBe(false)
    }
    for (const src of [forwardModalSource, icmpModalSource, outboundModalSource, geoModalSource, appModalSource]) {
      const style = src.slice(src.indexOf('<style scoped>'))
      expect(style).not.toMatch(/#[0-9a-fA-F]{3,8}\b/)
      expect(style).not.toMatch(/rgba?\(/)
    }
  })
})
