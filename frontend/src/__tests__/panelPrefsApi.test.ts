/**
 * panel-core 语言偏好 / 外观偏好接口路径断言（api-panel-core.md v3.7 D-P27 / D-P28）：
 * - languageGet → GET /panel/language/get；languageUpdate → POST /panel/language/update {lang}
 * - appearanceGet → GET /panel/appearance/get（三段式，W-01 统一）；appearanceUpdate → POST /panel/appearance/update {theme?, palette?}
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { appearanceGet, appearanceUpdate, languageGet, languageUpdate } from '@/api/panel'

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

describe('语言偏好接口（D-P27）', () => {
  it('languageGet GET /panel/language/get', async () => {
    const fetchMock = stubFetch({ lang: 'zh-CN', explicit: false, default: 'zh-CN' })
    const data = await languageGet()
    expect(data.lang).toBe('zh-CN')
    const [url, init] = fetchMock.mock.calls[0]
    expect(String(url)).toBe('/panel/language/get')
    expect(init?.method).toBe('GET')
  })

  it('languageUpdate POST /panel/language/update，body={lang}', async () => {
    const fetchMock = stubFetch({ lang: 'en-US', explicit: true, default: 'zh-CN' })
    await languageUpdate('en-US')
    const [url, init] = fetchMock.mock.calls[0]
    expect(String(url)).toBe('/panel/language/update')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual({ lang: 'en-US' })
  })
})

describe('外观偏好接口（D-P28，三段式 + 配色主题）', () => {
  it('appearanceGet GET /panel/appearance/get（不是旧的两段式 /panel/appearance）', async () => {
    const fetchMock = stubFetch({
      theme: 'system',
      explicit: false,
      palette: 'indigo',
      paletteExplicit: false
    })
    const data = await appearanceGet()
    expect(data.palette).toBe('indigo')
    const [url, init] = fetchMock.mock.calls[0]
    expect(String(url)).toBe('/panel/appearance/get')
    expect(String(url)).not.toBe('/panel/appearance')
    expect(init?.method).toBe('GET')
  })

  it('appearanceUpdate POST /panel/appearance/update，只携带变更项', async () => {
    const fetchMock = stubFetch({
      theme: 'dark',
      explicit: true,
      palette: 'wood',
      paletteExplicit: true
    })
    await appearanceUpdate({ theme: 'dark' })
    await appearanceUpdate({ palette: 'wood' })
    const first = fetchMock.mock.calls[0]
    const second = fetchMock.mock.calls[1]
    expect(String(first[0])).toBe('/panel/appearance/update')
    expect(first[1]?.method).toBe('POST')
    expect(JSON.parse(String(first[1]?.body))).toEqual({ theme: 'dark' })
    expect(JSON.parse(String(second[1]?.body))).toEqual({ palette: 'wood' })
  })
})
