/**
 * 防火墙 v0.7 增量测试（api-firewall.md v1.1 / PageSpec firewall admin v1.1，R8）：
 * ①地址预校验行为级（cidr.ts：端口/服务规则的 CIDR 与名单条目的「单个 IP 或网段」）；②页签按
 * capabilities 渲染（D-19）源码断言；③六个新入口四环（触发 → 弹窗/确认 → Action → 端点）逐环
 * 连通源码断言；④FW_005 三维度危险确认（pendingDanger 八类、clientIp 空替代文案）；⑤三个新
 * 弹窗表单约束（服务必选/名单默认白名单/网卡默认当前区域）；⑥区域写结果分流（changed=false
 * 不重拉、FW_014/015 重拉）；⑦readonly 负空间与文案卫生；⑧审计动作码释义（R5 字典确认）；
 * ⑨后端路由注册跨层断言（R8 报告预留位——后端已落齐，收尾轮补入：9 新端点逐一核对
 * backend firewall 路由源码，写法沿 restructure-entry.test.ts 先例）。
 */
import { readFileSync, readdirSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import viewSource from '../index.vue?raw'
import serviceModalSource from '../components/AddServiceRuleModal.vue?raw'
import addressModalSource from '../components/AddAddressRuleModal.vue?raw'
import bindModalSource from '../components/BindInterfaceModal.vue?raw'
import apiSource from '@/api/firewall.ts?raw'
import { isValidCidr, isValidIpOrCidr, isValidIpv4, isValidIpv6 } from '../cidr'
import { AUDIT_ACTION_TEXT } from '@/types/enums'

const BACKEND_API = path.resolve(__dirname, '../../../../../backend/internal/api')

/** 读取后端某模块注册的全部接口地址：Prefix() + 各 .GET/.POST 路径
 *  （restructure-entry.test.ts 先例：逐文件扫描，排列顺序与空白格式不影响判定） */
function backendRoutes(moduleDir: string): Set<string> {
  const dir = path.join(BACKEND_API, moduleDir)
  const sources = readdirSync(dir)
    .filter((file) => file.endsWith('.go') && !file.endsWith('_test.go'))
    .map((file) => readFileSync(path.join(dir, file), 'utf8'))
  const prefix = sources.map((src) => /Prefix\(\) string \{ return "([^"]+)" \}/.exec(src)?.[1]).find((p) => p !== undefined)
  expect(prefix, `后端模块 ${moduleDir} 未定义路由前缀`).toBeTruthy()
  const routes = new Set<string>()
  for (const src of sources) {
    for (const m of src.matchAll(/\.(?:GET|POST)\("([^"]+)"/g)) {
      routes.add(`${prefix}${m[1]}`)
    }
  }
  return routes
}

/** 取源码中某函数体（从 function 定义起，到下一个顶层 function〔含 export 前缀〕/ 结尾） */
function bodyOf(src: string, name: string): string {
  const start = src.search(new RegExp(`(?:async )?function ${name}\\(`))
  expect(start, `缺少函数 ${name}`).toBeGreaterThanOrEqual(0)
  const rest = src.slice(start + 1)
  const next = rest.search(/\n(?:export )?(?:async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

/** 断言前端 API 函数请求的地址在后端真实注册（失败信息带函数名与端点） */
function expectApiRoute(apiRoutes: Set<string>, apiSrc: string, fnName: string): void {
  const body = bodyOf(apiSrc, fnName)
  const route = /request(?:<[^>]*>)?\(\s*[`']([^`']+)[`']/.exec(body)?.[1]
  expect(route, `前端 API 函数 ${fnName} 的请求地址未找到`).toBeTruthy()
  expect(apiRoutes.has(route as string), `前端 ${fnName} 调用 ${route}，但后端没有注册这个地址`).toBe(true)
}

/** index.vue 的 <script setup> 段（源码断言限定在逻辑区，避免误匹配样式） */
const script = viewSource.slice(0, viewSource.indexOf('</script>'))

describe('地址预校验（cidr.ts，服务端 FW_002/FW_011 权威终审前的前端拦截）', () => {
  it('isValidCidr：端口/服务规则来源限制须为网段', () => {
    expect(isValidCidr('10.0.0.0/8')).toBe(true)
    expect(isValidCidr('203.0.113.5/32')).toBe(true)
    expect(isValidCidr('2001:db8::/32')).toBe(true)
    expect(isValidCidr('203.0.113.5')).toBe(false) // 单地址不是网段
    expect(isValidCidr('10.0.0.0/33')).toBe(false)
    expect(isValidCidr('10.0.0.0')).toBe(false)
    expect(isValidCidr('999.1.1.0/8')).toBe(false)
  })

  it('isValidIpOrCidr：名单条目允许单地址或网段（FW_011 口径）', () => {
    expect(isValidIpOrCidr('203.0.113.5')).toBe(true)
    expect(isValidIpOrCidr('203.0.113.0/24')).toBe(true)
    expect(isValidIpOrCidr('2001:db8::1')).toBe(true)
    expect(isValidIpOrCidr('2001:db8::/64')).toBe(true)
    expect(isValidIpOrCidr('203.0.113.0/24/8')).toBe(false)
    expect(isValidIpOrCidr('example.com')).toBe(false)
    expect(isValidIpOrCidr('')).toBe(false)
  })

  it('IPv4/IPv6 结构校验基础用例', () => {
    expect(isValidIpv4('192.168.1.1')).toBe(true)
    expect(isValidIpv4('256.1.1.1')).toBe(false)
    expect(isValidIpv6('::1')).toBe(true)
    expect(isValidIpv6('1:2:3:4:5:6:7:8::9')).toBe(false) // 超过 8 组
  })
})

describe('页签按 capabilities 渲染（v1.1 D-19；ufw 三页签 / firewalld 五页签）', () => {
  it('能力面驱动：service_rule/address_rule/zone 逐一 gate，端口规则与端口对照恒在', () => {
    expect(script).toMatch(/caps\.includes\('service_rule'\)/)
    expect(script).toMatch(/caps\.includes\('address_rule'\)/)
    expect(script).toMatch(/caps\.includes\('zone'\)/)
    for (const tab of ['rules', 'serviceRules', 'addressRules', 'zones', 'ports']) {
      expect(viewSource, `页签 ${tab} 缺少 n-tab-pane`).toMatch(
        new RegExp(`name="${tab}"`)
      )
    }
  })

  it('能力面变化时当前页签失效回端口规则（页头刷新后重新判定）', () => {
    expect(script).toMatch(/watch\(visibleTabs[\s\S]*?activeTab\.value = 'rules'/)
  })

  it('三份新清单懒加载（ensureTabLoaded）与区域说明文案在位', () => {
    expect(script).toContain('store.ensureTabLoaded(tab)')
    expect(viewSource).toContain('面板的规则清单针对默认区域。切换默认区域后，端口规则、服务规则与名单显示新默认区域的内容。')
    expect(viewSource).toContain('规则所在区域')
  })
})

describe('六个新入口四环连通（触发 → 弹窗/确认 → Action → 端点）', () => {
  it('api 层 14 Action 与端点一一对应（S7：8 POST + 6 GET）', () => {
    const endpoints = [
      "/firewall/backend/status",
      "/firewall/rule/list",
      "/firewall/rule/create",
      "/firewall/rule/delete",
      "/firewall/port/list",
      "/firewall/service-rule/list",
      "/firewall/service-rule/create",
      "/firewall/service-rule/delete",
      "/firewall/address-rule/list",
      "/firewall/address-rule/create",
      "/firewall/address-rule/delete",
      "/firewall/zone/list",
      "/firewall/zone/set-default",
      "/firewall/zone/bind-interface"
    ]
    for (const ep of endpoints) {
      expect(apiSource, `api 层缺少端点 ${ep}`).toContain(`'${ep}'`)
    }
    // 写端点全部 POST（CSRF 由 http.ts 注入）
    for (const ep of [
      '/firewall/rule/create',
      '/firewall/rule/delete',
      '/firewall/service-rule/create',
      '/firewall/service-rule/delete',
      '/firewall/address-rule/create',
      '/firewall/address-rule/delete',
      '/firewall/zone/set-default',
      '/firewall/zone/bind-interface'
    ]) {
      const callSite = apiSource.slice(apiSource.indexOf(`'${ep}'`))
      expect(callSite.slice(0, 200), `${ep} 应为 POST`).toContain("method: 'POST'")
    }
  })

  it.each([
    { label: '添加服务规则', open: 'openAddServiceDialog', visible: 'store.addServiceDialogVisible', modal: 'add-service-rule-modal', submit: 'onServiceCreateSubmit', action: 'serviceRuleCreate' },
    { label: '添加名单条目', open: 'openAddAddressDialog', visible: 'store.addAddressDialogVisible', modal: 'add-address-rule-modal', submit: 'onAddressCreateSubmit', action: 'addressRuleCreate' }
  ])('$label：按钮 → open → store 弹窗态 → 组件 → submit → Action', ({ label, open, visible, modal, submit, action }) => {
    // 1) 工具栏触发按钮存在且 admin 专属（readonly 负空间）
    const btnPattern = new RegExp(
      `v-if="authStore\\.isAdmin"[^>]*@click="${open}\\(\\)"[^>]*>[\\s\\S]{0,60}t\\('${label}'\\)`
    )
    expect(viewSource, `工具栏缺少「${label}」按钮`).toMatch(btnPattern)
    // 2) open 函数把 store 弹窗态打开
    expect(script).toContain(`function ${open}()`)
    expect(script).toContain(`store.${open}()`)
    // 3) 弹窗组件绑定同一弹窗态并挂 submit
    const modalTag = new RegExp(`<${modal}[\\s\\S]*?v-model:show="${visible}"[\\s\\S]*?@submit="${submit}"`)
    expect(viewSource).toMatch(modalTag)
    // 4) submit 处理函数调用对应写 Action
    expect(script).toMatch(new RegExp(`await ${action}\\(`))
  })

  it('删除服务规则 / 删除名单条目：Popconfirm 确认回调 → exec → Action（确认类按钮不自带执行）', () => {
    expect(script).toMatch(/onPositiveClick: \(\) => void execServiceDelete\(row\.ruleKey, false\)/)
    expect(script).toMatch(/onPositiveClick: \(\) => void execAddressDelete\(row\.ruleKey, false\)/)
    expect(script).toContain('await serviceRuleDelete(')
    expect(script).toContain('await addressRuleDelete(')
    // 触发按钮无 onClick（结构性由 confirm-trigger 全仓扫描兜底，此处作行为锚点）
  })

  it('设为默认区域：Popconfirm 确认回调 → requestZoneSetDefault → zoneSetDefault（按钮只弹确认）', () => {
    expect(script).toMatch(/onPositiveClick: \(\) => requestZoneSetDefault\(row\.name\)/)
    expect(script).toMatch(/function requestZoneSetDefault[\s\S]*?execZoneSetDefault\(zone, false\)/)
    expect(script).toContain('await zoneSetDefault(')
    // 当前默认区域行不显示操作按钮
    expect(script).toMatch(/if \(row\.isDefault\) return h\('span', \{ class: 'muted' \}, '—'\)/)
  })

  it('调整网卡所属区域：操作列按钮 → openBindInterface → Modal → onZoneBindSubmit → zoneBindInterface', () => {
    expect(script).toContain('store.openBindInterface({ name: row.name, zone: row.zone })')
    const modalTag = /<bind-interface-modal[\s\S]*?v-model:show="bindInterfaceShow"[\s\S]*?@submit="onZoneBindSubmit"/
    expect(viewSource).toMatch(modalTag)
    expect(script).toContain('await zoneBindInterface(')
  })

  it('删除加强文案：服务规则命中面板端口 / 名单放行类包含访问地址（预警线索前置）', () => {
    expect(script).toContain('服务 {service} 覆盖面板自身端口，删除后可能导致面板失去访问。')
    expect(script).toContain('该条目放行了包含你当前访问地址的范围（{address}），删除后可能导致面板失去访问。')
    expect(script).toContain('区域 {zone} 未放行面板自身端口，切换后可能导致面板失去访问。')
  })
})

describe('FW_005 三维度危险确认（5.3 v1.1；pendingDanger 八类）', () => {
  it('pendingDanger 八类齐全，确认后按类回提（confirmDanger 不记忆）', () => {
    for (const kind of [
      'ruleCreate',
      'ruleDelete',
      'serviceRuleCreate',
      'serviceRuleDelete',
      'addressRuleCreate',
      'addressRuleDelete',
      'zoneSetDefault',
      'zoneBindInterface'
    ]) {
      expect(script, `pendingDanger 缺少 ${kind}`).toContain(`kind: '${kind}'`)
      expect(script, `onDangerConfirm 缺少 ${kind} 分支`).toContain(`case '${kind}'`)
    }
  })

  it('警示文案走 dangerHintText（clientIp 空时替代文案）；确认执行为 error 态按钮', () => {
    expect(script).toContain('dangerHintText(dangerInfo.value)')
    expect(viewSource).toMatch(/<n-button type="error" :loading="dangerBusy" @click="onDangerConfirm\(\)">\{\{ t\('确认执行'\) \}\}<\/n-button>/)
    // 命中详情按维度呈现，含「你的访问地址」（clientIp 为空时不显示该行）
    expect(script).toContain('你的访问地址')
    expect(script).toContain('dangerClientIpText(info)')
  })

  it('FW_005 → openDanger（端口规则既有链路 + 服务/名单/区域新链路）', () => {
    for (const kind of ['ruleCreate', 'serviceRuleCreate', 'addressRuleCreate']) {
      const fn = script.indexOf(`kind: '${kind}'`)
      expect(fn).toBeGreaterThan(-1)
    }
    expect(script).toMatch(/openDanger\(\{ kind: 'zoneSetDefault', zone \}, e\.data\)/)
    expect(script).toMatch(/openDanger\(\{ kind: 'zoneBindInterface', zone, iface \}, e\.data\)/)
  })
})

describe('三个新弹窗表单约束', () => {
  it('添加服务规则：服务必选（未选禁用添加）、来源可空 CIDR、处理方式固定三值不含限速', () => {
    expect(viewSource).toContain(':available-services="store.availableServices"')
    expect(serviceModalSource).toMatch(/availableServices: string\[\]/)
    expect(serviceModalSource).toMatch(/const submitDisabled = computed\(\(\) => form\.value\.service === null\)/)
    expect(serviceModalSource).toContain("['allow', 'deny', 'reject'] as FirewallRuleAction[]")
    expect(serviceModalSource).not.toContain("'limit'")
    expect(serviceModalSource).toContain('isValidCidr')
  })

  it('添加名单条目：默认白名单；白名单固定放行只读；黑名单选拒绝（默认）或丢弃并重置', () => {
    expect(addressModalSource).toMatch(/form\.value = \{ listType: 'whitelist', address: '', action: 'allow' \}/)
    expect(addressModalSource).toMatch(/form\.value\.listType === 'whitelist' \? 'allow' : 'reject'/)
    expect(addressModalSource).toContain('disabled')
    expect(addressModalSource).toContain("['reject', 'deny'] as FirewallRuleAction[]")
    // listType 为 UI 派生不入请求（api 4.3.4）
    expect(addressModalSource).toMatch(/emit\('submit', \{ address: form\.value\.address, action: form\.value\.action \}\)/)
    expect(addressModalSource).toContain('isValidIpOrCidr')
  })

  it('调整网卡所属区域：网卡只读；目标区域默认=当前所属区域，未指定时为默认区域', () => {
    expect(bindModalSource).toContain('props.target.zone ?? (props.defaultZone !== \'\' ? props.defaultZone : null)')
    expect(bindModalSource).toMatch(/class="iface-name"/)
    expect(bindModalSource).toMatch(/const submitDisabled = computed\(\(\) => zone\.value === null \|\| zone\.value === ''\)/)
  })
})

describe('区域写结果分流（4.7；D-18 changed 语义 / FW_014 / FW_015）', () => {
  it('changed=true：success + 重拉 zoneList + 四清单标记过期；changed=false：info 不重拉', () => {
    const fn = script.slice(
      script.indexOf('async function execZoneSetDefault'),
      script.indexOf('function handleZoneSetDefaultError')
    )
    expect(fn).toContain('if (out.changed)')
    expect(fn).toContain('loadZones()')
    expect(fn).toContain('markAllRuleListsStale()')
    const elseBranch = fn.slice(fn.indexOf('} else {'))
    expect(elseBranch).toContain('message.info')
    expect(elseBranch).not.toContain('loadZones()')
    expect(elseBranch).not.toContain('markAllRuleListsStale()')
  })

  it('FW_014/FW_015 → 提示 + 重拉区域清单（bind 在 Modal 内呈现错误）', () => {
    expect(script).toMatch(/e\.is\('FW_014'\)[\s\S]{0,200}loadZones\(\)/)
    expect(script).toMatch(/e\.is\('FW_015'\)[\s\S]{0,200}loadZones\(\)/)
    expect(script).toContain('zoneBindServerError.value')
    expect(script).toContain('区域不存在，请刷新后重试')
  })

  it('区域级互斥：zoneBusy 期间「设为默认区域」「调整所属区域」全部禁用', () => {
    expect(script).toMatch(/store\.zoneBusy = true/)
    expect(script).toMatch(/const disabled = store\.zoneBusy/)
    expect(script).toMatch(/disabled: store\.zoneBusy/)
  })
})

describe('readonly 负空间（ADR-018：无添加按钮、操作列整列不渲染）', () => {
  it('四份清单的操作列均 admin 专属渲染', () => {
    // ruleColumns / serviceRuleColumns / addressRuleColumns / zoneColumns / interfaceColumns
    const colNames = ['ruleColumns', 'serviceRuleColumns', 'addressRuleColumns', 'zoneColumns', 'interfaceColumns']
    for (const name of colNames) {
      const start = script.indexOf(`const ${name}`)
      const body = script.slice(start, start + 4000)
      expect(body, `${name} 缺少 admin 专属操作列 gate`).toMatch(/if \(authStore\.isAdmin\)/)
    }
  })

  it('工具栏添加按钮与筛选为 admin/查看分工（筛选保留、添加 admin 专属）', () => {
    expect(viewSource).toMatch(/v-if="authStore\.isAdmin"[\s\S]{0,200}@click="openAddDialog\(\)"/)
  })
})

describe('审计动作码释义（R5 字典确认：firewall 新 6 码 + 容器终端 2 码均有中文释义）', () => {
  it('字典覆盖本迭代新增动作码', () => {
    for (const code of [
      'firewall_service_rule_created',
      'firewall_service_rule_deleted',
      'firewall_address_rule_created',
      'firewall_address_rule_deleted',
      'firewall_zone_default_changed',
      'firewall_zone_interface_changed',
      'container_terminal_opened',
      'container_terminal_closed'
    ]) {
      expect(AUDIT_ACTION_TEXT[code], `${code} 缺少释义`).toBeTruthy()
    }
  })
})

describe('用户可见文案卫生（F-07）', () => {
  it('新增页面与弹窗：无感叹号堆叠、无 emoji、无错误码字样进文案', () => {
    const sources = [script, serviceModalSource, addressModalSource, bindModalSource]
    for (const s of sources) {
      // 用户可见文案不出现感叹号（ASCII ! 为 JS 语法字符，不在检查面；message 调用另行核对）
      expect(s).not.toMatch(/！/)
      expect(s).not.toMatch(/🎉|✨|太棒|恭喜/)
    }
    // message 调用的字符串字面量不出现错误码字样（引用 FW_ERROR_TEXT 常量的调用不在检查面）
    const literalMsgs =
      script.match(/message\.(?:success|warning|error|info)\(\s*'(?:[^'])*'/g) ?? []
    for (const call of literalMsgs) {
      expect(call, `message 文案疑似携带内部编号：${call}`).not.toMatch(/FW_\d|DK_\d|TERM_\d/)
    }
  })
})

describe('后端路由注册（跨层断言，R8 报告预留：9 新端点 ↔ 后端 firewall 路由）', () => {
  const fwRoutes = backendRoutes('firewall')
  it.each([
    ['serviceRuleList', '/firewall/service-rule/list'],
    ['serviceRuleCreate', '/firewall/service-rule/create'],
    ['serviceRuleDelete', '/firewall/service-rule/delete'],
    ['addressRuleList', '/firewall/address-rule/list'],
    ['addressRuleCreate', '/firewall/address-rule/create'],
    ['addressRuleDelete', '/firewall/address-rule/delete'],
    ['zoneList', '/firewall/zone/list'],
    ['zoneSetDefault', '/firewall/zone/set-default'],
    ['zoneBindInterface', '/firewall/zone/bind-interface'],
  ])('%s ↔ %s：前端调用的地址后端已注册', (fn, route) => {
    expect(fwRoutes.has(route), `后端没有注册 ${route}`).toBe(true)
    expectApiRoute(fwRoutes, apiSource, fn)
  })
})
