/**
 * firewall API 类型 —— 与 api-firewall.md v1.1 第 4 章对齐（唯一事实源）。
 * 零持久化投影（D-10）：rule/port/service-rule/address-rule/zone 响应为当次后端/系统实况快照
 * （I-01 无缓存，backend=none 不返回空规则列表而返回 FW_009——前端引导态先行判定）。
 * - ruleKey 为后端原生命令定位串（D-03），前端作不透明引用透传回 delete（v1.1 起服务规则
 *   ruleKey 含 `service:` 前缀=原生服务条目，前端不解析内容）；
 * - isPanelPort / isClientSource / allowsPanelPort 为服务端标注（从严口径，D-06/D-15/D-17：
 *   boolean 或 null=无法判定），前端仅作预警线索（权威判定 FW_005 服务端兜底）；
 * - supportedActions 为服务端权威动作支持面（D-01/I-04：ufw 全四值 / firewalld v1.1 起
 *   [allow, deny, reject]〔deny/reject 经富规则〕/ none []）；
 * - capabilities 为服务端权威能力面（v1.1 D-19：页签照此渲染，前端不自行推断；
 *   v1.2 D-27 扩六项：forward_port / masquerade / icmp_block / geo_block / outbound_rule / app_rule）。
 * - v1.2 新增端口转发 / 地址伪装 / ICMP 阻断 / 出站规则 / 地区封禁 / 应用配置规则六类投影与写接口；
 *   高风险动作二次确认（FW_016）与面板端口保护（FW_005）统一服务端权威顺序，confirmDanger 共用。
 * 无分页（D-02 全量返回）；generatedAt=投影生成时刻。
 */
import { t, translatedRecord } from '@/i18n'
import type { FirewallBackend, FirewallRuleAction, FirewallRuleProtocol, ListenPortState } from './enums'

/** 后端能力面取值（v1.1 D-19；v1.2 D-27 扩六项；backend=none 时为空集） */
export type FirewallCapability =
  | 'port_rule'
  | 'service_rule'
  | 'address_rule'
  | 'zone'
  | 'forward_port'
  | 'masquerade'
  | 'icmp_block'
  | 'geo_block'
  | 'outbound_rule'
  | 'app_rule'

/** GET /firewall/backend/status 响应 data（backend=none 时 active=false/version=null/supportedActions=[]/capabilities=[]） */
export interface FirewallBackendStatusData {
  backend: FirewallBackend
  active: boolean
  version: string | null
  /** 服务端权威计算的动作支持面（D-01/I-04：添加入口照此渲染，前端不自行推断） */
  supportedActions: FirewallRuleAction[]
  /** 服务端权威能力面（v1.1 D-19：页签照此渲染，前端不自行推断；ufw 无 service_rule/zone） */
  capabilities: FirewallCapability[]
  generatedAt: string
}

/** 规则投影条目（api 4.1.1 字段清单） */
export interface FirewallRuleItem {
  /** 后端原生命令定位串（D-03），删除寻址的不透明引用 */
  ruleKey: string
  /** 端口显示形："80" 或 "8080-8090"（D-05） */
  port: string
  protocol: FirewallRuleProtocol
  /** 方向固定入站（MVP 单值维度常量，api 4.1.1） */
  direction: 'ingress'
  /** 来源限制 CIDR；null=任意来源 */
  source: string | null
  action: FirewallRuleAction
  /** 后端原始语义标识（ufw 规则原文 / firewalld 端口串），与后端自身工具输出互认 */
  rawSpec: string
  /** 服务端计算：规则端口数值直接命中面板监听端口（D-06） */
  isPanelPort: boolean
}

/** rule/list 随行携带的后端摘要（宿主 S-42-01 页头呈现；v1.1 增 zone——清单作用的区域，ufw 为 null） */
export interface FirewallBackendSummary {
  backend: FirewallBackend
  active: boolean
  /** v1.1 D-12：firewalld 默认区域名 / ufw null（可空字段显式 null，前端判 x != null） */
  zone: string | null
}

/** GET /firewall/rule/list 响应 data（全量不分页 D-02；服务端筛选+端口数值升序） */
export interface FirewallRuleListData {
  items: FirewallRuleItem[]
  total: number
  backend: FirewallBackendSummary
  generatedAt: string
}

/** 监听进程（取不到时整体 null 或字段 null，不虚构——monitoring 同口径） */
export interface FirewallPortProcess {
  pid: number | null
  name: string | null
}

/** 监听端口对照条目（过程数据，读取响应即消亡；external/openState 为服务端计算 D-04） */
export interface FirewallPortItem {
  /** 透传 tcp/tcp6/udp/udp6（开放集合不枚举化，api D-04） */
  proto: string
  /** 监听地址原样 */
  addr: string
  port: number
  process: FirewallPortProcess | null
  /** 监听地址非 loopback（服务端计算，D-04） */
  external: boolean
  /** 对照派生值：allow 族命中→allowed_by_rule，否则 no_allow_rule（D-04） */
  openState: ListenPortState
}

/** GET /firewall/port/list 响应 data */
export interface FirewallPortListData {
  items: FirewallPortItem[]
  total: number
  generatedAt: string
}

/** POST /firewall/rule/create 请求（direction 不入表单/不入请求——D-05 单值维度） */
export interface FirewallRuleCreateReq {
  /** "N" 或 "N-M"（1-65535 且 N≤M，FW_001） */
  port: string
  protocol: FirewallRuleProtocol
  /** 缺省=任意来源；非缺省须为合法 IPv4/IPv6 CIDR（FW_002） */
  source?: string
  action: FirewallRuleAction
  /** FW_005 两段式确认载体（api 3.4；每次涉险操作独立要求、不记忆） */
  confirmDanger?: boolean
}

/** POST /firewall/rule/create 成功 data：写入后定位引用 */
export interface FirewallRuleCreateResult {
  ruleKey: string
  port: string
  protocol: FirewallRuleProtocol
  action: FirewallRuleAction
}

/** POST /firewall/rule/delete 请求（ruleKey 寻址 D-03） */
export interface FirewallRuleDeleteReq {
  ruleKey: string
  confirmDanger?: boolean
}

/** POST /firewall/rule/delete 成功 data */
export interface FirewallRuleDeleteResult {
  deleted: boolean
  ruleKey: string
}

/** ---- 服务规则（v1.1，api 4.2；仅 firewalld 能力面，越面访问 FW_013） ---- */

/** 服务规则投影条目（api 4.2.1；isPanelPort null=该服务的端口定义解析失败=无法判定，从严提示） */
export interface FirewallServiceRuleItem {
  ruleKey: string
  service: string
  /** 来源限制 CIDR；null=任意来源 */
  source: string | null
  action: FirewallRuleAction
  /** 后端原始语义（原生 `--add-service` 串或富规则原文），与后端自身工具输出互认 */
  rawSpec: string
  isPanelPort: boolean | null
}

/** GET /firewall/service-rule/list 响应 data（服务名字典序；availableServices=添加弹窗候选） */
export interface FirewallServiceRuleListData {
  items: FirewallServiceRuleItem[]
  total: number
  backend: FirewallBackendSummary
  availableServices: string[]
  generatedAt: string
}

/** POST /firewall/service-rule/create 请求（api 4.2.4：action 固定三值 allow/deny/reject） */
export interface FirewallServiceRuleCreateReq {
  service: string
  /** 缺省=任意来源；非缺省须为合法 IPv4/IPv6 CIDR（FW_002） */
  source?: string
  action: FirewallRuleAction
  confirmDanger?: boolean
}

/** POST /firewall/service-rule/create 成功 data */
export interface FirewallServiceRuleCreateResult {
  ruleKey: string
  service: string
  source: string | null
  action: FirewallRuleAction
}

/** POST /firewall/service-rule/delete 请求（ruleKey 寻址） */
export interface FirewallServiceRuleDeleteReq {
  ruleKey: string
  confirmDanger?: boolean
}

/** POST /firewall/service-rule/delete 成功 data */
export interface FirewallServiceRuleDeleteResult {
  deleted: boolean
  ruleKey: string
}

/** ---- IP 黑白名单（v1.1，api 4.3；ufw 与 firewalld 均有，名单作用于全部端口） ---- */

/** 名单条目投影（api 4.3.1；listType 由动作派生的展示值 whitelist/blacklist，family 透传） */
export interface FirewallAddressRuleItem {
  ruleKey: string
  /** 单个 IP 或网段 */
  address: string
  /** 透传 ipv4/ipv6（业务常量非枚举池条目） */
  family: string
  action: FirewallRuleAction
  /** whitelist=白名单（放行）/ blacklist=黑名单（丢弃·拒绝） */
  listType: string
  rawSpec: string
  /** 服务端计算：条目地址范围包含你当前访问面板所用的地址（I-15；恒 boolean） */
  isClientSource: boolean
}

/** GET /firewall/address-rule/list 响应 data（query action 多值逗号拼接筛选） */
export interface FirewallAddressRuleListData {
  items: FirewallAddressRuleItem[]
  total: number
  backend: FirewallBackendSummary
  generatedAt: string
}

/** POST /firewall/address-rule/create 请求（api 4.3.4：listType 为 UI 派生不入请求） */
export interface FirewallAddressRuleCreateReq {
  /** 必填，单个 IP 或 CIDR（FW_011） */
  address: string
  action: FirewallRuleAction
  confirmDanger?: boolean
}

/** POST /firewall/address-rule/create 成功 data */
export interface FirewallAddressRuleCreateResult {
  ruleKey: string
  address: string
  action: FirewallRuleAction
}

/** POST /firewall/address-rule/delete 请求（ruleKey 寻址） */
export interface FirewallAddressRuleDeleteReq {
  ruleKey: string
  confirmDanger?: boolean
}

/** POST /firewall/address-rule/delete 成功 data */
export interface FirewallAddressRuleDeleteResult {
  deleted: boolean
  ruleKey: string
}

/** ---- 区域（v1.1，api 4.4；仅 firewalld 能力面） ---- */

/** 区域运行态投影条目（api 4.4.1；allowsPanelPort null=区域内有服务的端口定义解析失败，从严） */
export interface FirewallZoneItem {
  name: string
  isDefault: boolean
  /** 使用中=已绑定网卡或来源 */
  active: boolean
  /** 区域目标动作原值透传（不翻译，如 ACCEPT） */
  target: string
  interfaces: string[]
  sources: string[]
  services: string[]
  ports: string[]
  /** 富规则原文（面板不解析的高级形态，只读呈现） */
  richRules: string[]
  allowsPanelPort: boolean | null
}

/** 网卡归属条目（zone=null=跟随默认区域，可空字段显式 null） */
export interface FirewallZoneInterface {
  name: string
  zone: string | null
}

/** GET /firewall/zone/list 响应 data（backend 摘要无 zone 字段——区域清单自身即携 defaultZone） */
export interface FirewallZoneListData {
  defaultZone: string
  items: FirewallZoneItem[]
  total: number
  interfaces: FirewallZoneInterface[]
  backend: { backend: FirewallBackend; active: boolean }
  generatedAt: string
}

/** POST /firewall/zone/set-default 请求 */
export interface FirewallZoneSetDefaultReq {
  zone: string
  confirmDanger?: boolean
}

/** POST /firewall/zone/set-default 成功 data（changed=false=目标状态已达成，未执行不记审计） */
export interface FirewallZoneSetDefaultResult {
  zone: string
  changed: boolean
}

/** POST /firewall/zone/bind-interface 请求 */
export interface FirewallZoneBindInterfaceReq {
  zone: string
  interface: string
  confirmDanger?: boolean
}

/** POST /firewall/zone/bind-interface 成功 data */
export interface FirewallZoneBindInterfaceResult {
  zone: string
  interface: string
  changed: boolean
}

/** ---- FW_005 三维度危险确认（v1.1，api D-16/I-05/I-11/I-15/I-19；权威判定在服务端） ---- */

/** FW_005 命中维度（hit）：panel_port=端口 / client_source=来源 / zone_switch=区域 */
export type FirewallDangerHit = 'panel_port' | 'client_source' | 'zone_switch'

/** FW_005 data（api 4.1.4 v1.1：{hit, panelPort, rulePort, action, hint, address?, zone?, service?, interface?, clientIp?}） */
export interface FirewallDangerInfo {
  hit: FirewallDangerHit
  panelPort: number
  /** 规则端口 / 服务名（端口维度为规则端口串；服务维度透传服务名） */
  rulePort: string
  action: string
  hint: string
  /** 以下 v1.1/v1.2 新增可选字段：按维度出现 */
  address?: string
  zone?: string
  service?: string
  interface?: string
  /** v1.2：地区封禁命中来源维度时附国家代码 */
  countryCode?: string
  /** 你的访问地址；为空（null/缺省）=服务端无法确定访问地址——从严一律二次确认并换文案（D-16②） */
  clientIp?: string | null
}

/** FW_005 data 收窄（ApiError.data 为 unknown；v1.1 起含 hit 三维度） */
export function isDangerInfo(d: unknown): d is FirewallDangerInfo {
  if (typeof d !== 'object' || d === null) return false
  const o = d as Record<string, unknown>
  return (
    (o.hit === 'panel_port' || o.hit === 'client_source' || o.hit === 'zone_switch') &&
    typeof o.panelPort === 'number' &&
    typeof o.rulePort === 'string' &&
    typeof o.action === 'string'
  )
}

/** 各维度常规警示文案（PageSpec 5.3；data.hint 服务端优先——缺失/空串时按维度回退固定文案） */
const DANGER_HINT_FALLBACK: Readonly<Record<FirewallDangerHit, string>> = translatedRecord({
  panel_port: '此操作可能导致面板失去访问，确认执行前请确保保有服务器本地 / SSH 救援通道。',
  client_source:
    '这条名单规则的地址范围包含你当前访问面板所用的地址，执行后你可能会立即失去面板访问。确认执行前请确保保有服务器本地 / SSH 救援通道。',
  zone_switch:
    '目标区域未放行面板自身端口，切换后可能导致面板失去访问。确认执行前请确保保有服务器本地 / SSH 救援通道。'
})

/** 危险确认警示文案：hint 优先（服务端自然语言），client_source 且访问地址未知时换替代文案
 *  （PageSpec 5.3，Gate 1 W-03：取不到访问地址一律二次确认）；
 *  data 收窄失败（info=null，正常 UI 不可达）按端口维度兜底——不呈现空警示 */
export function dangerHintText(info: FirewallDangerInfo | null): string {
  if (info === null) return DANGER_HINT_FALLBACK.panel_port
  if (info.hit === 'client_source' && (info.clientIp == null || info.clientIp === '')) {
    return t('无法确定你当前的访问地址，这条名单规则可能把你挡在面板之外。确认执行前请确保保有服务器本地 / SSH 救援通道。')
  }
  const hint = info.hint ?? ''
  return hint !== '' ? hint : DANGER_HINT_FALLBACK[info.hit]
}

/** 你的访问地址是否可呈现（clientIp 为空=服务端无法确定，命中详情不显示该行、改用替代文案） */
export function dangerClientIpText(info: FirewallDangerInfo | null): string | null {
  if (info === null) return null
  const ip = info.clientIp
  return ip != null && ip !== '' ? ip : null
}

/**
 * FW_001~015 错误文案（PageSpec 第 1 节错误处理，逐条对应 api 3.4）：
 * 001/004=「参数非法」兜底（正常 UI 由控件与 supportedActions 权威面约束不可达）；
 * 002=来源 CIDR 字段错误（正常 UI 预校验不可达）；003/006/008 为行为分支文案；
 * 005/007 走专属 Modal；009 兜底跳引导态；010 页面级 NAlert；
 * v1.1：011/012=名单地址/服务字段错误、013=能力面缺失（页签按 capabilities 渲染，正常 UI 不可达）、
 * 014/015=区域/网卡不存在（重拉区域清单）。
 */
export const FW_ERROR_TEXT: Readonly<Record<string, string>> = translatedRecord({
  FW_001: '参数非法',
  FW_002: '来源限制须为合法 IPv4/IPv6 CIDR',
  FW_003: '该规则已不存在（可能已在面板外删除）',
  FW_004: '参数非法',
  FW_005: '面板端口涉险，需二次确认',
  FW_006: '等价规则已存在，未重复添加',
  FW_007: '永久配置已写入，运行态应用失败',
  FW_008: '后端命令执行失败',
  FW_009: '未检测到受支持的防火墙后端',
  FW_010: '防火墙后端不可用（如 firewalld 服务停止）',
  FW_011: '请输入单个 IP 或网段',
  FW_012: '请从列表中选择一个服务',
  FW_013: '该功能仅适用于 firewalld',
  FW_014: '区域不存在（可能已在面板外变更）',
  FW_015: '网卡不存在，请刷新后重试',
  FW_016: '高风险操作需二次确认',
  FW_017: '请选择一个有效的国家/地区',
  FW_018: '获取国家地址段失败',
  FW_019: '请从列表中选择一个 ICMP 类型',
  FW_020: '请从列表中选择一个应用配置'
})

/** ---- v1.2 端口转发（仅 firewalld，D-22） ---- */

export interface FirewallForwardRuleItem {
  ruleKey: string
  /** 来源端口："8080" 或 "8080-8090" */
  sourcePort: string
  protocol: FirewallRuleProtocol
  toPort: string
  /** 目标地址；null=转发到本机（显式 null） */
  toAddr: string | null
  rawSpec: string
  /** 服务端标注：来源端口命中面板端口（预警线索，权威兜底 FW_005） */
  isPanelPort: boolean
}

export interface FirewallForwardRuleListData {
  items: FirewallForwardRuleItem[]
  total: number
  backend: FirewallBackendSummary
  generatedAt: string
}

export interface FirewallForwardRuleCreateReq {
  port: string
  protocol: FirewallRuleProtocol
  toPort: string
  toAddr?: string
  confirmDanger?: boolean
}

export interface FirewallForwardRuleCreateResult {
  ruleKey: string
  sourcePort: string
  protocol: FirewallRuleProtocol
  toPort: string
  toAddr: string | null
}

export interface FirewallForwardRuleDeleteReq {
  ruleKey: string
  confirmDanger?: boolean
}

export interface FirewallForwardRuleDeleteResult {
  deleted: boolean
  ruleKey: string
}

/** ---- v1.2 地址伪装（仅 firewalld，D-23） ---- */

export interface FirewallMasqueradeStatusData {
  enabled: boolean
  backend: { backend: FirewallBackend; active: boolean }
  generatedAt: string
}

export interface FirewallMasqueradeSetReq {
  enabled: boolean
  confirmDanger?: boolean
}

export interface FirewallMasqueradeSetResult {
  enabled: boolean
  changed: boolean
}

/** ---- v1.2 ICMP 阻断（仅 firewalld，D-24） ---- */

export interface FirewallIcmpRuleItem {
  ruleKey: string
  icmpType: string
  rawSpec: string
}

export interface FirewallIcmpRuleListData {
  items: FirewallIcmpRuleItem[]
  total: number
  availableTypes: string[]
  backend: { backend: FirewallBackend; active: boolean }
  generatedAt: string
}

export interface FirewallIcmpRuleCreateReq {
  icmpType: string
  confirmDanger?: boolean
}

export interface FirewallIcmpRuleCreateResult {
  ruleKey: string
  icmpType: string
}

export interface FirewallIcmpRuleDeleteReq {
  ruleKey: string
  confirmDanger?: boolean
}

export interface FirewallIcmpRuleDeleteResult {
  deleted: boolean
  ruleKey: string
}

/** ---- v1.2 出站规则（ufw / firewalld，D-25） ---- */

export interface FirewallOutboundRuleItem {
  ruleKey: string
  port: string
  protocol: FirewallRuleProtocol
  /** 目标地址 CIDR；null=任意目标 */
  destination: string | null
  action: FirewallRuleAction
  rawSpec: string
}

export interface FirewallOutboundRuleListData {
  items: FirewallOutboundRuleItem[]
  total: number
  backend: FirewallBackendSummary
  generatedAt: string
}

export interface FirewallOutboundRuleCreateReq {
  port: string
  protocol: FirewallRuleProtocol
  destination?: string
  action: FirewallRuleAction
  confirmDanger?: boolean
}

export interface FirewallOutboundRuleCreateResult {
  ruleKey: string
  port: string
  protocol: FirewallRuleProtocol
  destination: string | null
  action: FirewallRuleAction
}

export interface FirewallOutboundRuleDeleteReq {
  ruleKey: string
  confirmDanger?: boolean
}

export interface FirewallOutboundRuleDeleteResult {
  deleted: boolean
  ruleKey: string
}

/** ---- v1.2 地区封禁（仅 firewalld，D-26） ---- */

export interface FirewallGeoRuleItem {
  ruleKey: string
  countryCode: string
  countryName: string
  /** IPv4 地址段条数；null=不适用/未知（不虚构） */
  v4EntryCount: number | null
  v6EntryCount: number | null
  rawSpec: string
}

/** 可选国家（geoRuleList 响应 availableCountries 下发） */
export interface FirewallGeoCountry {
  code: string
  name: string
}

export interface FirewallGeoRuleListData {
  items: FirewallGeoRuleItem[]
  total: number
  availableCountries: FirewallGeoCountry[]
  backend: FirewallBackendSummary
  generatedAt: string
}

export interface FirewallGeoRuleCreateReq {
  countryCode: string
  confirmDanger?: boolean
}

export interface FirewallGeoRuleCreateResult {
  ruleKey: string
  countryCode: string
  countryName: string
  v4EntryCount: number | null
  v6EntryCount: number | null
}

export interface FirewallGeoRuleDeleteReq {
  ruleKey: string
  confirmDanger?: boolean
}

export interface FirewallGeoRuleDeleteResult {
  deleted: boolean
  ruleKey: string
}

/** ---- v1.2 ufw 应用配置规则（仅 ufw，D-28） ---- */

export interface FirewallAppRuleItem {
  ruleKey: string
  app: string
  source: string | null
  action: FirewallRuleAction
  rawSpec: string
  /** true=命中面板端口 / null=可能命中（解析失败从严）/ false=未命中 */
  isPanelPort: boolean | null
}

export interface FirewallAppRuleListData {
  items: FirewallAppRuleItem[]
  total: number
  availableApps: string[]
  backend: { backend: FirewallBackend; active: boolean }
  generatedAt: string
}

export interface FirewallAppRuleCreateReq {
  app: string
  source?: string
  action: FirewallRuleAction
  confirmDanger?: boolean
}

export interface FirewallAppRuleCreateResult {
  ruleKey: string
  app: string
  source: string | null
  action: FirewallRuleAction
}

export interface FirewallAppRuleDeleteReq {
  ruleKey: string
  confirmDanger?: boolean
}

export interface FirewallAppRuleDeleteResult {
  deleted: boolean
  ruleKey: string
}

/** ---- v1.2 FW_016 高风险操作二次确认（5.13；服务端权威判定，data={action, risk, hint}） ---- */

/** FW_016 action 取值域（api v1.2 增量 C 节） */
export type FirewallHighRiskAction =
  | 'forward_add'
  | 'forward_delete'
  | 'masquerade_enable'
  | 'masquerade_disable'
  | 'geo_add'
  | 'geo_delete'

/** FW_016 data 形状 */
export interface FirewallHighRiskInfo {
  action: string
  risk: string
  hint: string
}

/** FW_016 data 收窄（ApiError.data 为 unknown） */
export function isHighRiskInfo(d: unknown): d is FirewallHighRiskInfo {
  if (typeof d !== 'object' || d === null) return false
  const o = d as Record<string, unknown>
  return typeof o.action === 'string' && o.action !== ''
}

/** FW_016 data.action → 操作名（取值域固定；表外原样显示，不虚构；动作语境用 action 译文） */
export function highRiskActionLabel(action: string): string {
  switch (action) {
    case 'forward_add':
      return t('添加端口转发')
    case 'forward_delete':
      return t('删除端口转发')
    case 'masquerade_enable':
      return t('开启地址伪装', undefined, 'action')
    case 'masquerade_disable':
      return t('关闭地址伪装', undefined, 'action')
    case 'geo_add':
      return t('添加地区封禁', undefined, 'action')
    case 'geo_delete':
      return t('删除地区封禁', undefined, 'action')
    default:
      return action
  }
}

/** FW_016 警示文案（data.hint 服务端优先；缺失按固定文案；PageSpec 5.13） */
export function highRiskHintText(info: FirewallHighRiskInfo | null): string {
  const hint = info?.hint ?? ''
  return hint !== ''
    ? hint
    : t('该操作会直接影响主机网络转发/封禁行为，请确认后执行。')
}
