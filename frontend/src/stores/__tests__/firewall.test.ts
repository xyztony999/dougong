/**
 * firewallStore 回归 + v0.7 增量测试（api-firewall.md v1.1 / PageSpec firewall admin v1.1 第 2 节纪律）：
 * 三份新清单（服务规则 / 名单 / 区域）加载与懒加载、名单类型筛选 → query action 映射
 * （白名单=allow / 黑名单=deny,reject / 空=不传）、规则所在区域 currentZone 随行同步（D-12）、
 * 写后过期标记链（服务规则→portList；区域切换→四清单 D-12）、弹窗态、
 * FW_009 引导态兜底（capabilities=[]）/ FW_010 清数据 / FW_013 能力面缺失提示。
 * 用替身接住 api 层（http.ts 以最小 ApiError 假体替换——service.test.ts 先例）。
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'

// http.ts 模块级 createDiscreteApi 依赖 DOM——以最小 ApiError 假体替换（store 仅用 instanceof + is()）
vi.mock('@/api/http', () => {
  class ApiError extends Error {
    readonly code: string
    readonly data: unknown
    constructor(code: string, message: string, data: unknown) {
      super(message)
      this.name = 'ApiError'
      this.code = code
      this.data = data
    }
    is(code: string): boolean {
      return this.code === code
    }
  }
  return { ApiError }
})

vi.mock('@/api/firewall', () => ({
  backendStatus: vi.fn(),
  ruleList: vi.fn(),
  portList: vi.fn(),
  serviceRuleList: vi.fn(),
  serviceRuleCreate: vi.fn(),
  serviceRuleDelete: vi.fn(),
  addressRuleList: vi.fn(),
  addressRuleCreate: vi.fn(),
  addressRuleDelete: vi.fn(),
  zoneList: vi.fn(),
  zoneSetDefault: vi.fn(),
  zoneBindInterface: vi.fn(),
  ruleCreate: vi.fn(),
  ruleDelete: vi.fn()
}))

import { ApiError } from '@/api/http'
import {
  addressRuleList,
  backendStatus,
  portList,
  ruleList,
  serviceRuleList,
  zoneList
} from '@/api/firewall'
import { useFirewallStore } from '@/stores/firewall'

const mockBackendStatus = vi.mocked(backendStatus)
const mockRuleList = vi.mocked(ruleList)
const mockServiceRuleList = vi.mocked(serviceRuleList)
const mockAddressRuleList = vi.mocked(addressRuleList)
const mockZoneList = vi.mocked(zoneList)
const mockPortList = vi.mocked(portList)

const STATUS = {
  backend: 'firewalld' as const,
  active: true,
  version: '1.2.0',
  supportedActions: ['allow', 'deny', 'reject'] as Array<'allow' | 'deny' | 'reject'>,
  capabilities: ['port_rule', 'service_rule', 'address_rule', 'zone'] as Array<
    'port_rule' | 'service_rule' | 'address_rule' | 'zone'
  >,
  generatedAt: '2026-11-30T00:00:00Z'
}

async function seedFirewalld() {
  const store = useFirewallStore()
  mockBackendStatus.mockResolvedValue(STATUS)
  await store.loadStatus()
  return store
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('页头状态与能力面', () => {
  it('loadStatus 写入 capabilities；页签能力面计算（D-19）', async () => {
    const store = await seedFirewalld()
    expect(store.capabilities).toEqual(['port_rule', 'service_rule', 'address_rule', 'zone'])
    expect(store.noBackend).toBe(false)
  })

  it('markNoBackend 合成结论带空能力面（兜底不虚构能力）', async () => {
    const store = await seedFirewalld()
    store.markNoBackend()
    expect(store.backend?.backend).toBe('none')
    expect(store.capabilities).toEqual([])
    expect(store.currentZone).toBeNull()
  })
})

describe('三份新清单加载（v1.1）', () => {
  it('loadServiceRules：items/total/availableServices + backend.zone 同步 currentZone（D-12）', async () => {
    const store = await seedFirewalld()
    mockServiceRuleList.mockResolvedValue({
      items: [{ ruleKey: 'service:ssh', service: 'ssh', source: null, action: 'allow', rawSpec: 'service ssh', isPanelPort: false }],
      total: 1,
      backend: { backend: 'firewalld', active: true, zone: 'public' },
      availableServices: ['ssh', 'http'],
      generatedAt: '2026-11-30T01:00:00Z'
    })
    await store.loadServiceRules()
    expect(store.serviceRuleItems).toHaveLength(1)
    expect(store.serviceRuleLoaded).toBe(true)
    expect(store.availableServices).toEqual(['ssh', 'http'])
    expect(store.currentZone).toBe('public')
    expect(mockServiceRuleList).toHaveBeenCalledTimes(1)
  })

  it('loadAddressRules：名单类型筛选 → query action 映射（白名单=allow / 黑名单=deny,reject / 空=不传）', async () => {
    const store = await seedFirewalld()
    mockAddressRuleList.mockResolvedValue({
      items: [],
      total: 0,
      backend: { backend: 'firewalld', active: true, zone: 'public' },
      generatedAt: '2026-11-30T01:00:00Z'
    })
    store.setAddressListType('whitelist')
    await vi.waitFor(() => expect(mockAddressRuleList).toHaveBeenCalledTimes(1))
    expect(mockAddressRuleList).toHaveBeenLastCalledWith({ action: 'allow' })
    store.setAddressListType('blacklist')
    await vi.waitFor(() => expect(mockAddressRuleList).toHaveBeenCalledTimes(2))
    expect(mockAddressRuleList).toHaveBeenLastCalledWith({ action: 'deny,reject' })
    store.setAddressListType(null)
    await vi.waitFor(() => expect(mockAddressRuleList).toHaveBeenCalledTimes(3))
    expect(mockAddressRuleList).toHaveBeenLastCalledWith({ action: undefined })
    await vi.waitFor(() => expect(store.addressRuleLoaded).toBe(true))
  })

  it('loadZones：defaultZone / interfaces / currentZone 同步', async () => {
    const store = await seedFirewalld()
    mockZoneList.mockResolvedValue({
      defaultZone: 'public',
      items: [
        {
          name: 'public',
          isDefault: true,
          active: true,
          target: 'ACCEPT',
          interfaces: ['eth0'],
          sources: [],
          services: ['ssh'],
          ports: ['8080/tcp'],
          richRules: [],
          allowsPanelPort: true
        }
      ],
      total: 1,
      interfaces: [{ name: 'eth0', zone: 'public' }],
      backend: { backend: 'firewalld', active: true },
      generatedAt: '2026-11-30T02:00:00Z'
    })
    await store.loadZones()
    expect(store.defaultZone).toBe('public')
    expect(store.zoneInterfaces).toEqual([{ name: 'eth0', zone: 'public' }])
    expect(store.currentZone).toBe('public')
    expect(store.zoneLoaded).toBe(true)
  })
})

describe('懒加载与过期标记（第 2 节纪律 v1.1 增补）', () => {
  it('ensureTabLoaded：首次切入拉取；已加载且未过期不重拉；过期切回重拉', async () => {
    const store = await seedFirewalld()
    mockServiceRuleList.mockResolvedValue({
      items: [],
      total: 0,
      backend: { backend: 'firewalld', active: true, zone: 'public' },
      availableServices: [],
      generatedAt: '2026-11-30T01:00:00Z'
    })
    store.ensureTabLoaded('serviceRules')
    await vi.waitFor(() => expect(mockServiceRuleList).toHaveBeenCalledTimes(1))
    store.ensureTabLoaded('serviceRules')
    expect(mockServiceRuleList).toHaveBeenCalledTimes(1) // 已加载不重拉
    store.markServiceRulesStale()
    store.ensureTabLoaded('serviceRules')
    await vi.waitFor(() => expect(mockServiceRuleList).toHaveBeenCalledTimes(2)) // 过期重拉
  })

  it('端口规则 stale 切回重拉（区域切换后的 D-12 过期链）', async () => {
    const store = await seedFirewalld()
    mockRuleList.mockResolvedValue({
      items: [],
      total: 0,
      backend: { backend: 'firewalld', active: true, zone: 'public' },
      generatedAt: '2026-11-30T03:00:00Z'
    })
    store.ensureTabLoaded('rules')
    await vi.waitFor(() => expect(mockRuleList).toHaveBeenCalledTimes(1))
    store.markAllRuleListsStale()
    store.ensureTabLoaded('rules')
    await vi.waitFor(() => expect(mockRuleList).toHaveBeenCalledTimes(2))
  })

  it('markAllRuleListsStale：端口规则/服务规则过期 + 名单复位重拉 + 端口对照过期（D-12）', async () => {
    const store = await seedFirewalld()
    store.markAllRuleListsStale()
    expect(store.ruleStale).toBe(true)
    expect(store.serviceRuleStale).toBe(true)
    expect(store.addressRuleLoaded).toBe(false)
    expect(store.portStale).toBe(true)
  })

  it('noBackend 引导态不触任何清单（status 先行）', async () => {
    const store = useFirewallStore()
    mockBackendStatus.mockResolvedValue({ ...STATUS, backend: 'none', capabilities: [] })
    await store.loadStatus()
    store.ensureTabLoaded('rules')
    store.ensureTabLoaded('addressRules')
    expect(mockRuleList).not.toHaveBeenCalled()
    expect(mockAddressRuleList).not.toHaveBeenCalled()
  })
})

describe('FW_009/010/013 兜底分流', () => {
  it('清单返回 FW_009 → 降级引导态并清空全部清单（无后端≠无规则）', async () => {
    const store = await seedFirewalld()
    mockRuleList.mockRejectedValue(new ApiError('FW_009', '未检测到受支持的防火墙后端', null))
    await store.loadRules()
    expect(store.noBackend).toBe(true)
    expect(store.ruleItems).toEqual([])
  })

  it('清单返回 FW_010 → 页面级横幅 + 清空（I-01 不显示过期数据）', async () => {
    const store = await seedFirewalld()
    mockPortList.mockRejectedValue(new ApiError('FW_010', '防火墙后端不可用', null))
    await store.loadPorts()
    expect(store.listUnavailable).toBe(true)
    expect(store.portItems).toEqual([])
  })

  it('清单返回 FW_013 → featureMissing 提示（能力面缺失，页签正常 UI 不可达）', async () => {
    const store = await seedFirewalld()
    mockServiceRuleList.mockRejectedValue(new ApiError('FW_013', '当前后端不具备该能力面', null))
    await store.loadServiceRules()
    expect(store.featureMissing).toBe(true)
    expect(store.listUnavailable).toBe(false)
  })
})

describe('弹窗态（第 1 节 v1.1：addServiceDialog·addAddressDialog·bindInterfaceModal）', () => {
  it('三个弹窗 open/close 配对', async () => {
    const store = await seedFirewalld()
    store.openAddServiceDialog()
    expect(store.addServiceDialogVisible).toBe(true)
    store.closeAddServiceDialog()
    expect(store.addServiceDialogVisible).toBe(false)

    store.openAddAddressDialog()
    expect(store.addAddressDialogVisible).toBe(true)
    store.closeAddAddressDialog()
    expect(store.addAddressDialogVisible).toBe(false)

    store.openBindInterface({ name: 'eth0', zone: null })
    expect(store.bindInterfaceTarget).toEqual({ name: 'eth0', zone: null })
    store.closeBindInterface()
    expect(store.bindInterfaceTarget).toBeNull()
  })

  it('resetView 清理弹窗/在途/过期标记', async () => {
    const store = await seedFirewalld()
    store.openAddServiceDialog()
    store.setInFlight('k')
    store.markPortsStale()
    store.resetView()
    expect(store.addServiceDialogVisible).toBe(false)
    expect(store.hasInFlight).toBe(false)
    expect(store.portStale).toBe(false)
    expect(store.zoneBusy).toBe(false)
  })
})
