/**
 * panel-core 登录后新版本提醒接口与纯函数断言（api-panel-core.md v3.12 D-P37/D-P38；
 * 前端契约 panel-core-frontend-contract.md v1.1 §11）：
 * - updateCheckRun POST /panel/system/update-check，响应 additive 三字段透传；
 * - updateCheckRun({ silent: true })：包络失败不触发全局提示（登录后自动检查静默）；
 *   手动检查（不传参）失败仍按既有拦截器提示；
 * - releaseLinkAvailable：仅 https:// 绝对 URL 才渲染外链；
 * - updateAutoDownloadAllowed：开关未开 / 已有进行中任务 / 已就绪暂存版本不重复发起下载。
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { notifyError } from '@/utils/notify'
import { updateCheckRun } from '@/api/panel'
import { ApiError } from '@/api/http'
import {
  releaseLinkAvailable,
  updateAutoDownloadAllowed,
  type PanelUpdateStatusData,
  type UpdateCheckResultData
} from '@/types/panel'

vi.mock('@/utils/notify', () => ({
  notifyError: vi.fn(),
  notifyInfo: vi.fn()
}))

const mockNotifyError = vi.mocked(notifyError)

function stubFetch(payload: unknown): ReturnType<typeof vi.fn> {
  const mock = vi.fn(async (_url: string, _init?: RequestInit) => {
    return new Response(JSON.stringify(payload), {
      status: 200,
      headers: { 'Content-Type': 'application/json' }
    })
  })
  vi.stubGlobal('fetch', mock)
  return mock
}

const RESULT: UpdateCheckResultData = {
  currentVersion: '0.8.3',
  latestVersion: '0.8.4',
  updateAvailable: true,
  checkedAt: '2027-01-02T08:00:00Z',
  canDownload: true,
  releaseNotes: '本次更新：\n- 登录后自动检查新版本并弹窗提醒',
  releaseNotesTruncated: false,
  releaseUrl: 'https://github.com/xyztony999/dougong/releases/tag/v0.8.4'
}

function status(over: Partial<PanelUpdateStatusData> = {}): PanelUpdateStatusData {
  return {
    onlineUpdate: { enabled: true, effectMode: 'immediate' },
    currentVersion: '0.8.3',
    state: 'idle',
    progress: null,
    error: null,
    migrations: null,
    staged: null,
    previous: null,
    envCheck: { supported: true, items: [] },
    source: { apiBaseUrl: 'https://api.github.com', downloadBaseUrl: '' },
    lastResult: null,
    ...over
  }
}

const STAGED = {
  version: '0.8.4',
  sizeBytes: 1024,
  sha256: 'abc',
  verifiedAt: '2027-01-02T08:00:00Z',
  checks: { sha256: true, sigstore: true, package: true, executable: true, rollbackSafe: true }
}

afterEach(() => {
  vi.unstubAllGlobals()
  vi.clearAllMocks()
})

describe('updateCheckRun（v3.12 D-P37/D-P38）', () => {
  it('POST /panel/system/update-check，响应 additive 三字段（releaseNotes / releaseNotesTruncated / releaseUrl）透传', async () => {
    const fetchMock = stubFetch({ code: 0, message: 'ok', data: RESULT })
    const data = await updateCheckRun()
    expect(data.releaseNotes).toBe(RESULT.releaseNotes)
    expect(data.releaseNotesTruncated).toBe(false)
    expect(data.releaseUrl).toBe(RESULT.releaseUrl)
    const [url, init] = fetchMock.mock.calls[0]
    expect(String(url)).toBe('/panel/system/update-check')
    expect(init?.method).toBe('POST')
  })

  it('updateCheckRun({ silent: true })：PANEL_005 包络失败不触发全局提示（静默、不重试）', async () => {
    stubFetch({ code: 'PANEL_005', message: '版本源不可达', data: null })
    await expect(updateCheckRun({ silent: true })).rejects.toMatchObject({ code: 'PANEL_005' })
    expect(mockNotifyError).not.toHaveBeenCalled()
  })

  it('updateCheckRun({ silent: true })：PANEL_004（更新检查未开启）同样静默', async () => {
    stubFetch({ code: 'PANEL_004', message: '更新检查未开启', data: null })
    await expect(updateCheckRun({ silent: true })).rejects.toBeInstanceOf(ApiError)
    expect(mockNotifyError).not.toHaveBeenCalled()
  })

  it('手动检查（不传参）保持既有行为：PANEL_004 / PANEL_005 仍由拦截器提示', async () => {
    stubFetch({ code: 'PANEL_004', message: '更新检查未开启', data: null })
    await expect(updateCheckRun()).rejects.toMatchObject({ code: 'PANEL_004' })
    expect(mockNotifyError).toHaveBeenCalledTimes(1)
  })
})

describe('releaseLinkAvailable（发布链接仅 https:// 绝对 URL）', () => {
  it('合法 https 链接返回（去首尾空白）', () => {
    expect(releaseLinkAvailable('https://github.com/xyztony999/dougong/releases/tag/v0.8.4')).toBe(
      'https://github.com/xyztony999/dougong/releases/tag/v0.8.4'
    )
    expect(releaseLinkAvailable('  https://example.com/release  ')).toBe('https://example.com/release')
  })

  it('null / undefined / 空串 / http / javascript / data / 相对地址 / 仅 scheme / 含空白 → null', () => {
    for (const bad of [
      null,
      undefined,
      '',
      '   ',
      'http://example.com/release',
      'javascript:alert(1)',
      'data:text/html,<script>alert(1)</script>',
      '/releases/v1',
      'https://',
      'https://example.com/a b'
    ]) {
      expect(releaseLinkAvailable(bad)).toBeNull()
    }
  })
})

describe('updateAutoDownloadAllowed（跳转后自动下载判定，前端契约 v1.1 §11.8）', () => {
  it('在线更新开启且无进行中任务 / 无已就绪暂存版本 → true（idle / failed 可自动发起）', () => {
    expect(updateAutoDownloadAllowed(status(), true)).toBe(true)
    expect(updateAutoDownloadAllowed(status({ state: 'failed' }), true)).toBe(true)
  })

  it('① 在线更新未开启（status 或 configDetail 非 true）→ false', () => {
    expect(updateAutoDownloadAllowed(status({ onlineUpdate: { enabled: false, effectMode: 'immediate' } }), true)).toBe(false)
    expect(updateAutoDownloadAllowed(status(), false)).toBe(false)
    expect(updateAutoDownloadAllowed(status(), undefined)).toBe(false)
    expect(updateAutoDownloadAllowed(null, true)).toBe(false)
  })

  it('② 已有进行中任务（downloading / verifying / installing）→ false', () => {
    for (const state of ['downloading', 'verifying', 'installing'] as const) {
      expect(updateAutoDownloadAllowed(status({ state }), true)).toBe(false)
    }
  })

  it('② 已有已就绪暂存版本（staged !== null）→ false（由管理员按既有流程强确认安装）', () => {
    expect(
      updateAutoDownloadAllowed(status({ state: 'ready', staged: STAGED }), true)
    ).toBe(false)
    expect(
      updateAutoDownloadAllowed(status({ state: 'failed', staged: STAGED }), true)
    ).toBe(false)
  })
})
