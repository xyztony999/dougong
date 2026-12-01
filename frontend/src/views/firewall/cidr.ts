/**
 * 防火墙表单地址预校验（前端拦截明显非法输入；服务端 FW_002/FW_011 权威终审，R-14）。
 * 提取自 AddRuleModal 既有实现，供添加端口规则 / 添加服务规则 / 添加名单条目共用。
 */

/** IPv4 点分四段（0-255） */
export function isValidIpv4(addr: string): boolean {
  const parts = addr.split('.')
  if (parts.length !== 4) return false
  return parts.every((p) => /^\d{1,3}$/.test(p) && Number(p) <= 255)
}

/** IPv6 结构性校验（'::' 至多一次；十六进制组 1-4 位；内嵌 IPv4 形态与完整压缩校验由服务端终审） */
export function isValidIpv6(addr: string): boolean {
  const chunks = addr.split('::')
  if (chunks.length > 2) return false
  const head = chunks[0] === '' ? [] : chunks[0].split(':')
  const tail = chunks.length === 2 ? (chunks[1] === '' ? [] : chunks[1].split(':')) : []
  const groups = [...head, ...tail]
  if (groups.length > 8) return false
  if (groups.length === 0 && chunks.length !== 2) return false
  return groups.every((g) => /^[0-9a-fA-F]{1,4}$/.test(g))
}

/** 合法 IPv4/IPv6 CIDR 网段（FW_002：端口/服务规则的来源限制） */
export function isValidCidr(value: string): boolean {
  const first = value.indexOf('/')
  const last = value.lastIndexOf('/')
  if (first <= 0 || first !== last) return false
  const addr = value.slice(0, first)
  const prefix = value.slice(first + 1)
  if (!/^\d{1,3}$/.test(prefix)) return false
  const len = Number(prefix)
  return addr.includes(':') ? isValidIpv6(addr) && len <= 128 : isValidIpv4(addr) && len <= 32
}

/** 单个 IP 或 CIDR 网段（FW_011：名单条目地址——允许不带前缀的单地址） */
export function isValidIpOrCidr(value: string): boolean {
  if (value.includes('/')) return isValidCidr(value)
  return value.includes(':') ? isValidIpv6(value) : isValidIpv4(value)
}
