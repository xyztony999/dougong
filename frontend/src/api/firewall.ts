/**
 * firewall api 层 —— 31 Action 与 api-firewall.md v1.2 一一对应（S7，无虚构接口）。
 * 读 12 GET（admin+readonly，ADR-018 全可看）；写 19 POST（admin 专属 + CSRF——
 * http.ts 统一注入 X-CSRF-Token）。函数名 = PageSpec 第 2 节 Action 名。
 * v1.1 新增 9 Action：服务规则（仅 firewalld 能力面 FW_013）/ IP 黑白名单（双后端）/
 * 区域（仅 firewalld）；涉险写请求经 FW_005 两段式——confirmDanger 由前端危险确认 Modal 追加。
 * v1.2 新增 17 Action：端口转发×3 / 地址伪装×2 / ICMP 阻断×3 / 出站规则×3 / 地区封禁×3 /
 * 应用配置规则×3；高风险动作经 FW_016 二次确认，确认标记 confirmDanger 与 FW_005 共用。
 */
import type {
  FirewallAddressRuleCreateReq,
  FirewallAppRuleCreateReq,
  FirewallAppRuleCreateResult,
  FirewallAppRuleDeleteReq,
  FirewallAppRuleDeleteResult,
  FirewallAppRuleListData,
  FirewallForwardRuleCreateReq,
  FirewallForwardRuleCreateResult,
  FirewallForwardRuleDeleteReq,
  FirewallForwardRuleDeleteResult,
  FirewallForwardRuleListData,
  FirewallGeoRuleCreateReq,
  FirewallGeoRuleCreateResult,
  FirewallGeoRuleDeleteReq,
  FirewallGeoRuleDeleteResult,
  FirewallGeoRuleListData,
  FirewallIcmpRuleCreateReq,
  FirewallIcmpRuleCreateResult,
  FirewallIcmpRuleDeleteReq,
  FirewallIcmpRuleDeleteResult,
  FirewallIcmpRuleListData,
  FirewallMasqueradeSetReq,
  FirewallMasqueradeSetResult,
  FirewallMasqueradeStatusData,
  FirewallOutboundRuleCreateReq,
  FirewallOutboundRuleCreateResult,
  FirewallOutboundRuleDeleteReq,
  FirewallOutboundRuleDeleteResult,
  FirewallOutboundRuleListData,
  FirewallAddressRuleCreateResult,
  FirewallAddressRuleDeleteReq,
  FirewallAddressRuleDeleteResult,
  FirewallAddressRuleListData,
  FirewallBackendStatusData,
  FirewallPortListData,
  FirewallRuleCreateReq,
  FirewallRuleCreateResult,
  FirewallRuleDeleteReq,
  FirewallRuleDeleteResult,
  FirewallRuleListData,
  FirewallServiceRuleCreateReq,
  FirewallServiceRuleCreateResult,
  FirewallServiceRuleDeleteReq,
  FirewallServiceRuleDeleteResult,
  FirewallServiceRuleListData,
  FirewallZoneBindInterfaceReq,
  FirewallZoneBindInterfaceResult,
  FirewallZoneListData,
  FirewallZoneSetDefaultReq,
  FirewallZoneSetDefaultResult
} from '@/types/firewall'
import { request } from './http'

export interface RuleListQuery {
  /** firewall_rule_action 多值逗号拼接（如 allow,limit）；空=全部（api D-02） */
  action?: string
  /** 单值；空=全部 */
  protocol?: string
}

/** backendStatus：后端识别结论（即时探测 D-01；supportedActions 权威动作面 + capabilities 权威能力面 D-19） */
export function backendStatus(): Promise<FirewallBackendStatusData> {
  return request<FirewallBackendStatusData>('/firewall/backend/status')
}

/** ruleList：规则投影清单（全量不分页 D-02；服务端筛选+端口数值升序+isPanelPort 标注） */
export function ruleList(q: RuleListQuery = {}): Promise<FirewallRuleListData> {
  return request<FirewallRuleListData>('/firewall/rule/list', {
    query: { action: q.action, protocol: q.protocol }
  })
}

/** portList：监听端口对照清单（无筛选参数，全量视图；external/openState 服务端计算 D-04；v1.1 放行判定并入服务规则 D-20） */
export function portList(): Promise<FirewallPortListData> {
  return request<FirewallPortListData>('/firewall/port/list')
}

/** ruleCreate：添加规则（面板端口保护两段式——confirmDanger 由 FW_005 流程追加，I-05/D-06） */
export function ruleCreate(req: FirewallRuleCreateReq): Promise<FirewallRuleCreateResult> {
  return request<FirewallRuleCreateResult>('/firewall/rule/create', {
    method: 'POST',
    body: req
  })
}

/** ruleDelete：删除规则（ruleKey 不透明引用寻址，D-03；涉险两段式同上） */
export function ruleDelete(req: FirewallRuleDeleteReq): Promise<FirewallRuleDeleteResult> {
  return request<FirewallRuleDeleteResult>('/firewall/rule/delete', {
    method: 'POST',
    body: req
  })
}

/** ---- 服务规则（v1.1；仅 firewalld，否则 FW_013） ---- */

/** serviceRuleList：默认区域服务规则清单 + isPanelPort 标注 + 服务名候选（D-14） */
export function serviceRuleList(): Promise<FirewallServiceRuleListData> {
  return request<FirewallServiceRuleListData>('/firewall/service-rule/list')
}

/** serviceRuleCreate：添加服务规则（原生服务或富规则双写；涉险两段式同 ruleCreate，D-16 端口维度） */
export function serviceRuleCreate(
  req: FirewallServiceRuleCreateReq
): Promise<FirewallServiceRuleCreateResult> {
  return request<FirewallServiceRuleCreateResult>('/firewall/service-rule/create', {
    method: 'POST',
    body: req
  })
}

/** serviceRuleDelete：删除服务规则（ruleKey 分派：`service:` 前缀→原生，否则富规则；涉险两段式） */
export function serviceRuleDelete(
  req: FirewallServiceRuleDeleteReq
): Promise<FirewallServiceRuleDeleteResult> {
  return request<FirewallServiceRuleDeleteResult>('/firewall/service-rule/delete', {
    method: 'POST',
    body: req
  })
}

/** ---- IP 黑白名单（v1.1；ufw 与 firewalld 均有） ---- */

export interface AddressRuleListQuery {
  /** firewall_rule_action 多值逗号拼接（白名单=allow；黑名单=deny,reject）；空=全部 */
  action?: string
}

/** addressRuleList：来源地址规则清单 + isClientSource 标注（D-15；全端口） */
export function addressRuleList(q: AddressRuleListQuery = {}): Promise<FirewallAddressRuleListData> {
  return request<FirewallAddressRuleListData>('/firewall/address-rule/list', {
    query: { action: q.action }
  })
}

/** addressRuleCreate：添加名单条目（双后端写入；来源维度涉险守卫 D-16②——取不到访问地址一律二次确认） */
export function addressRuleCreate(
  req: FirewallAddressRuleCreateReq
): Promise<FirewallAddressRuleCreateResult> {
  return request<FirewallAddressRuleCreateResult>('/firewall/address-rule/create', {
    method: 'POST',
    body: req
  })
}

/** addressRuleDelete：删除名单条目（ruleKey 寻址；来源维度涉险守卫） */
export function addressRuleDelete(
  req: FirewallAddressRuleDeleteReq
): Promise<FirewallAddressRuleDeleteResult> {
  return request<FirewallAddressRuleDeleteResult>('/firewall/address-rule/delete', {
    method: 'POST',
    body: req
  })
}

/** ---- 区域（v1.1；仅 firewalld，否则 FW_013） ---- */

/** zoneList：全部区域运行态配置 + 默认区域 + 网卡归属 + allowsPanelPort（D-17） */
export function zoneList(): Promise<FirewallZoneListData> {
  return request<FirewallZoneListData>('/firewall/zone/list')
}

/** zoneSetDefault：切换默认区域（双写 D-18；目标状态已达成返回 changed:false；区域维度涉险守卫） */
export function zoneSetDefault(req: FirewallZoneSetDefaultReq): Promise<FirewallZoneSetDefaultResult> {
  return request<FirewallZoneSetDefaultResult>('/firewall/zone/set-default', {
    method: 'POST',
    body: req
  })
}

/** zoneBindInterface：调整网卡所属区域（网卡须存在于主机网卡清单 FW_015；区域维度涉险守卫） */
export function zoneBindInterface(
  req: FirewallZoneBindInterfaceReq
): Promise<FirewallZoneBindInterfaceResult> {
  return request<FirewallZoneBindInterfaceResult>('/firewall/zone/bind-interface', {
    method: 'POST',
    body: req
  })
}

/** ---- v1.2 端口转发（仅 firewalld，否则 FW_013） ---- */

export function forwardRuleList(): Promise<FirewallForwardRuleListData> {
  return request<FirewallForwardRuleListData>('/firewall/forward-rule/list')
}

/** forwardRuleCreate：添加端口转发（FW_005 端口维度 / FW_016 高风险确认：首次不带 confirmDanger） */
export function forwardRuleCreate(
  req: FirewallForwardRuleCreateReq
): Promise<FirewallForwardRuleCreateResult> {
  return request<FirewallForwardRuleCreateResult>('/firewall/forward-rule/create', {
    method: 'POST',
    body: req
  })
}

export function forwardRuleDelete(
  req: FirewallForwardRuleDeleteReq
): Promise<FirewallForwardRuleDeleteResult> {
  return request<FirewallForwardRuleDeleteResult>('/firewall/forward-rule/delete', {
    method: 'POST',
    body: req
  })
}

/** ---- v1.2 地址伪装（仅 firewalld） ---- */

export function masqueradeStatus(): Promise<FirewallMasqueradeStatusData> {
  return request<FirewallMasqueradeStatusData>('/firewall/masquerade/status')
}

/** masqueradeSet：开启/关闭地址伪装（已为目标态 changed:false 不要求确认；变更需 FW_016 确认） */
export function masqueradeSet(req: FirewallMasqueradeSetReq): Promise<FirewallMasqueradeSetResult> {
  return request<FirewallMasqueradeSetResult>('/firewall/masquerade/set', {
    method: 'POST',
    body: req
  })
}

/** ---- v1.2 ICMP 阻断（仅 firewalld） ---- */

export function icmpRuleList(): Promise<FirewallIcmpRuleListData> {
  return request<FirewallIcmpRuleListData>('/firewall/icmp-rule/list')
}

export function icmpRuleCreate(req: FirewallIcmpRuleCreateReq): Promise<FirewallIcmpRuleCreateResult> {
  return request<FirewallIcmpRuleCreateResult>('/firewall/icmp-rule/create', {
    method: 'POST',
    body: req
  })
}

export function icmpRuleDelete(req: FirewallIcmpRuleDeleteReq): Promise<FirewallIcmpRuleDeleteResult> {
  return request<FirewallIcmpRuleDeleteResult>('/firewall/icmp-rule/delete', {
    method: 'POST',
    body: req
  })
}

/** ---- v1.2 出站规则（ufw / firewalld） ---- */

export function outboundRuleList(): Promise<FirewallOutboundRuleListData> {
  return request<FirewallOutboundRuleListData>('/firewall/outbound-rule/list')
}

export function outboundRuleCreate(
  req: FirewallOutboundRuleCreateReq
): Promise<FirewallOutboundRuleCreateResult> {
  return request<FirewallOutboundRuleCreateResult>('/firewall/outbound-rule/create', {
    method: 'POST',
    body: req
  })
}

export function outboundRuleDelete(
  req: FirewallOutboundRuleDeleteReq
): Promise<FirewallOutboundRuleDeleteResult> {
  return request<FirewallOutboundRuleDeleteResult>('/firewall/outbound-rule/delete', {
    method: 'POST',
    body: req
  })
}

/** ---- v1.2 地区封禁（仅 firewalld；联网拉取国家地址段=R-09 用户主动例外） ---- */

export function geoRuleList(): Promise<FirewallGeoRuleListData> {
  return request<FirewallGeoRuleListData>('/firewall/geo-rule/list')
}

/** geoRuleCreate：添加地区封禁（FW_005 来源维度 / FW_016 高风险确认；FW_018 拉取失败） */
export function geoRuleCreate(req: FirewallGeoRuleCreateReq): Promise<FirewallGeoRuleCreateResult> {
  return request<FirewallGeoRuleCreateResult>('/firewall/geo-rule/create', {
    method: 'POST',
    body: req
  })
}

export function geoRuleDelete(req: FirewallGeoRuleDeleteReq): Promise<FirewallGeoRuleDeleteResult> {
  return request<FirewallGeoRuleDeleteResult>('/firewall/geo-rule/delete', {
    method: 'POST',
    body: req
  })
}

/** ---- v1.2 ufw 应用配置规则（仅 ufw，否则 FW_013） ---- */

export function appRuleList(): Promise<FirewallAppRuleListData> {
  return request<FirewallAppRuleListData>('/firewall/app-rule/list')
}

export function appRuleCreate(req: FirewallAppRuleCreateReq): Promise<FirewallAppRuleCreateResult> {
  return request<FirewallAppRuleCreateResult>('/firewall/app-rule/create', {
    method: 'POST',
    body: req
  })
}

export function appRuleDelete(req: FirewallAppRuleDeleteReq): Promise<FirewallAppRuleDeleteResult> {
  return request<FirewallAppRuleDeleteResult>('/firewall/app-rule/delete', {
    method: 'POST',
    body: req
  })
}
