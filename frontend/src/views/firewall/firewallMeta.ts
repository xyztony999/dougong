/**
 * 防火墙 v1.2 展示与预校验纯函数（PageSpec 4.8~4.13 / 5.8~5.12；api v1.2）：
 * 端口形态校验（与 FW_001 同口径）、ICMP 类型中文释义、国家选项标签、
 * 高风险操作详情行（来自当前请求参数，不依赖服务端回显）。
 */
import { t, translatedRecord } from '@/i18n'
import type { FirewallGeoCountry } from '@/types/firewall'
import { isValidIpv4, isValidIpv6 } from './cidr'

/** 端口形态：`N` 或 `N-M`（1-65535 且 N≤M；FW_001 前端预校验） */
const PORT_RANGE_RE = /^([1-9]\d{0,4})(-([1-9]\d{0,4}))?$/

export function isValidPortRange(value: string): boolean {
  const m = PORT_RANGE_RE.exec(value)
  if (m === null) return false
  const start = Number(m[1])
  const end = m[3] !== undefined ? Number(m[3]) : start
  if (start < 1 || start > 65535 || end < 1 || end > 65535) return false
  return start <= end
}

/** 单个端口（1-65535；端口转发的目标端口） */
export function isValidSinglePort(value: string): boolean {
  return /^[1-9]\d{0,4}$/.test(value) && Number(value) <= 65535
}

/** 单个 IPv4 / IPv6 地址（不带掩码；端口转发的目标地址 FW_011） */
export function isValidSingleIp(value: string): boolean {
  if (value.includes('/')) return false
  return value.includes(':') ? isValidIpv6(value) : isValidIpv4(value)
}

/** 常见 ICMP 类型中文释义（展示常量，非字典池条目；未收录类型原样显示，不虚构） */
const ICMP_TYPE_MEANINGS: Readonly<Record<string, string>> = translatedRecord({
  'echo-request': '回显请求（ping）',
  'echo-reply': '回显应答',
  'destination-unreachable': '目标不可达',
  'source-quench': '源抑制',
  redirect: '重定向',
  'time-exceeded': '超时',
  'parameter-problem': '参数问题',
  'timestamp-request': '时间戳请求',
  'timestamp-reply': '时间戳应答',
  'address-mask-request': '地址掩码请求',
  'address-mask-reply': '地址掩码应答',
  'router-advertisement': '路由器通告',
  'router-solicitation': '路由器请求'
})

/** ICMP 类型中文释义（未收录返回空串） */
export function icmpTypeMeaning(icmpType: string): string {
  return ICMP_TYPE_MEANINGS[icmpType] ?? ''
}

/** ICMP 类型展示文本：有释义时 `type（中文）`；否则原样 */
export function icmpTypeLabel(icmpType: string): string {
  const meaning = icmpTypeMeaning(icmpType)
  return meaning === '' ? icmpType : t('{type}（{meaning}）', { type: icmpType, meaning })
}

/** 国家下拉/列表标签：`{name}（{code}）` */
export function countryLabel(c: Pick<FirewallGeoCountry, 'code' | 'name'>): string {
  return t('{name}（{code}）', { name: c.name, code: c.code })
}

/** 目标地址空值呈现口径：端口转发=本机 / 出站规则=任意 */
export function toAddrText(toAddr: string | null): string {
  return toAddr === null || toAddr === '' ? t('本机') : toAddr
}

export function destinationText(destination: string | null): string {
  return destination === null || destination === '' ? t('任意') : destination
}

/** 地址段条数（null 不虚构：显示「—」） */
export function entryCountText(n: number | null): string {
  return n === null ? '—' : String(n)
}
