/**
 * panel-core 侧栏菜单显示偏好接口路径断言（api-panel-core.md v3.11 D-P35/D-P36；
 * 前端契约 panel-core-frontend-contract.md v1.0 §2 / §4）：
 * - menuPrefsGet → GET /panel/menu-prefs/get
 * - menuPrefsUpdate → POST /panel/menu-prefs/update，body={hidden} / {hidden:[], clearAll:true}
 * - 全部走 @/api/http 的 request（不直接 fetch）。
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { menuPrefsGet, menuPrefsUpdate } from '@/api/panel'

function stubFetch(data: unknown): ReturnType<typeof vi.fn> {
  const mock = vi.fn(async (_url: string, _init?: RequestInit) => {
    return new Response(JSON.stringify({ code: 0, message: '', data }), {
      status: 200,
      headers: { 'Content-Type': 'application/json' }
    })
  })
  vi.stubGlobal('fetch', mock)
  return mock
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('菜单显示偏好接口（v3.11 D-P35/D-P36）', () => {
  it('menuPrefsGet GET /panel/menu-prefs/get，返回 {hidden, explicit}', async () => {
    const fetchMock = stubFetch({ hidden: ['files-quota', 'monitoring'], explicit: true })
    const data = await menuPrefsGet()
    expect(data).toEqual({ hidden: ['files-quota', 'monitoring'], explicit: true })
    const [url, init] = fetchMock.mock.calls[0]
    expect(String(url)).toBe('/panel/menu-prefs/get')
    expect(init?.method).toBe('GET')
  })

  it('menuPrefsUpdate POST /panel/menu-prefs/update，普通保存 body={hidden}', async () => {
    const fetchMock = stubFetch({ hidden: ['files-trash', 'monitoring'], explicit: true })
    const data = await menuPrefsUpdate({ hidden: ['files-trash', 'monitoring'] })
    expect(data.hidden).toEqual(['files-trash', 'monitoring'])
    expect(data.explicit).toBe(true)
    const [url, init] = fetchMock.mock.calls[0]
    expect(String(url)).toBe('/panel/menu-prefs/update')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual({ hidden: ['files-trash', 'monitoring'] })
  })

  it('menuPrefsUpdate POST /panel/menu-prefs/update，「显示全部」body={hidden:[], clearAll:true}', async () => {
    const fetchMock = stubFetch({ hidden: [], explicit: true })
    const data = await menuPrefsUpdate({ hidden: [], clearAll: true })
    expect(data).toEqual({ hidden: [], explicit: true })
    const [url, init] = fetchMock.mock.calls[0]
    expect(String(url)).toBe('/panel/menu-prefs/update')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual({ hidden: [], clearAll: true })
  })
})
