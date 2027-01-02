/**
 * panelStore 菜单显示偏好测试（api-panel-core.md v3.11 D-P35/D-P36；
 * 前端契约 panel-core-frontend-contract.md v1.0 §5 / §8 / §9）：
 * - 初始 hiddenMenus=[] / menuPrefsLoaded=false / menuPrefsError=false；
 * - loadMenuPrefs 成功落位、失败按空数组「全部显示」回落且 menuPrefsError 置位（不阻断侧栏）；
 * - saveMenuPrefs 用响应 hidden 覆盖本地集合（含服务端保留的暂不可见 Key）、失败抛出且保留原值；
 * - clearHiddenMenus 调 POST {hidden:[], clearAll:true}；
 * - resetMenuPrefs 清空全部状态；authStore.reset（退出登录 / 会话失效）触发菜单偏好重置，不串用账号。
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { menuPrefsGet, menuPrefsUpdate } from '@/api/panel'
import { useAuthStore } from '@/stores/auth'
import { usePanelStore } from '@/stores/panel'

vi.mock('@/api/panel', () => ({
  certStatus: vi.fn(),
  configDetail: vi.fn(),
  menuList: vi.fn(),
  menuPrefsGet: vi.fn(),
  menuPrefsUpdate: vi.fn(),
  updateCheckRun: vi.fn(),
  updateStatus: vi.fn()
}))
vi.mock('@/api/auth', () => ({
  initCheck: vi.fn(),
  sessionCurrent: vi.fn()
}))

const mockMenuPrefsGet = vi.mocked(menuPrefsGet)
const mockMenuPrefsUpdate = vi.mocked(menuPrefsUpdate)

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
})

describe('panelStore · loadMenuPrefs 读取流', () => {
  it('初始状态：hiddenMenus=[]、menuPrefsLoaded=false、menuPrefsError=false', () => {
    const store = usePanelStore()
    expect(store.hiddenMenus).toEqual([])
    expect(store.menuPrefsLoaded).toBe(false)
    expect(store.menuPrefsError).toBe(false)
  })

  it('成功：hiddenMenus 落位（含服务端保留的暂不可见 Key）、loaded=true、error=false', async () => {
    mockMenuPrefsGet.mockResolvedValueOnce({
      hidden: ['files-quota', 'monitoring'],
      explicit: true
    })
    const store = usePanelStore()
    await store.loadMenuPrefs()

    expect(store.hiddenMenus).toEqual(['files-quota', 'monitoring'])
    expect(store.menuPrefsLoaded).toBe(true)
    expect(store.menuPrefsError).toBe(false)
  })

  it('失败：按空数组「全部显示」回落、menuPrefsError=true、menuPrefsLoaded=true（不阻断侧栏）', async () => {
    mockMenuPrefsGet.mockResolvedValueOnce({ hidden: ['monitoring'], explicit: true })
    const store = usePanelStore()
    await store.loadMenuPrefs()
    expect(store.hiddenMenus).toEqual(['monitoring'])

    mockMenuPrefsGet.mockRejectedValueOnce(new Error('INTERNAL'))
    await store.loadMenuPrefs()
    expect(store.hiddenMenus).toEqual([])
    expect(store.menuPrefsError).toBe(true)
    expect(store.menuPrefsLoaded).toBe(true)
  })

  it('失败后重试成功：清掉 menuPrefsError 并落位 hiddenMenus', async () => {
    mockMenuPrefsGet.mockRejectedValueOnce(new Error('NETWORK_ERROR'))
    mockMenuPrefsGet.mockResolvedValueOnce({ hidden: ['roles'], explicit: true })
    const store = usePanelStore()
    await store.loadMenuPrefs()
    expect(store.menuPrefsError).toBe(true)

    await store.loadMenuPrefs()
    expect(store.menuPrefsError).toBe(false)
    expect(store.hiddenMenus).toEqual(['roles'])
    expect(store.menuPrefsLoaded).toBe(true)
  })
})

describe('panelStore · saveMenuPrefs / clearHiddenMenus / resetMenuPrefs', () => {
  it('saveMenuPrefs：用响应 hidden 覆盖本地集合（不能只合并提交项）并返回响应', async () => {
    const response = { hidden: ['files-quota', 'monitoring'], explicit: true as const }
    mockMenuPrefsUpdate.mockResolvedValueOnce(response)
    const store = usePanelStore()
    const result = await store.saveMenuPrefs({ hidden: ['monitoring'] })

    expect(mockMenuPrefsUpdate).toHaveBeenCalledWith({ hidden: ['monitoring'] })
    expect(result).toEqual(response)
    expect(store.hiddenMenus).toEqual(['files-quota', 'monitoring'])
    expect(store.menuPrefsLoaded).toBe(true)
    expect(store.menuPrefsError).toBe(false)
  })

  it('saveMenuPrefs 失败：抛出错误且本地 hiddenMenus 保持上次成功状态（由调用方回滚提示）', async () => {
    mockMenuPrefsGet.mockResolvedValueOnce({ hidden: ['roles'], explicit: true })
    mockMenuPrefsUpdate.mockRejectedValueOnce(new Error('AUTH_012'))
    const store = usePanelStore()
    await store.loadMenuPrefs()

    await expect(store.saveMenuPrefs({ hidden: ['services'] })).rejects.toThrow('AUTH_012')
    expect(store.hiddenMenus).toEqual(['roles'])
  })

  it('clearHiddenMenus：POST {hidden:[], clearAll:true}，成功清空本地隐藏集合', async () => {
    mockMenuPrefsGet.mockResolvedValueOnce({ hidden: ['roles', 'files-quota'], explicit: true })
    mockMenuPrefsUpdate.mockResolvedValueOnce({ hidden: [], explicit: true })
    const store = usePanelStore()
    await store.loadMenuPrefs()
    expect(store.hiddenMenus).toEqual(['roles', 'files-quota'])

    const res = await store.clearHiddenMenus()
    expect(mockMenuPrefsUpdate).toHaveBeenCalledWith({ hidden: [], clearAll: true })
    expect(res.hidden).toEqual([])
    expect(store.hiddenMenus).toEqual([])
  })

  it('resetMenuPrefs：清空 hiddenMenus / menuPrefsLoaded / menuPrefsError', async () => {
    mockMenuPrefsGet.mockResolvedValueOnce({ hidden: ['monitoring'], explicit: true })
    const store = usePanelStore()
    await store.loadMenuPrefs()
    expect(store.hiddenMenus).toEqual(['monitoring'])
    expect(store.menuPrefsLoaded).toBe(true)

    store.resetMenuPrefs()
    expect(store.hiddenMenus).toEqual([])
    expect(store.menuPrefsLoaded).toBe(false)
    expect(store.menuPrefsError).toBe(false)
  })

  it('authStore.reset（登出 / 会话失效）：清空菜单显示偏好，不串用上一账号', async () => {
    mockMenuPrefsGet.mockResolvedValueOnce({ hidden: ['monitoring'], explicit: true })
    const panel = usePanelStore()
    await panel.loadMenuPrefs()
    expect(panel.hiddenMenus).toEqual(['monitoring'])

    const auth = useAuthStore()
    auth.reset()
    expect(panel.hiddenMenus).toEqual([])
    expect(panel.menuPrefsLoaded).toBe(false)
    expect(panel.menuPrefsError).toBe(false)
  })
})
