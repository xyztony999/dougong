/**
 * panelStore 在线更新状态测试（v0.8.1 B1，api-panel-core v3.8 / PageSpec panel-core v1.14）：
 * loadUpdateStatus 成败流与 silent 透传、setUpdateStatus 直写、重启等待遮罩状态
 * （beginRestartWait / endRestartWait / restartKind / updateRestartFailure）。
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { updateStatus } from '@/api/panel'
import { usePanelStore } from '@/stores/panel'
import type { PanelUpdateStatusData } from '@/types/panel'

vi.mock('@/api/panel', () => ({
  certStatus: vi.fn(),
  configDetail: vi.fn(),
  menuList: vi.fn(),
  menuPrefsGet: vi.fn(),
  menuPrefsUpdate: vi.fn(),
  updateCheckRun: vi.fn(),
  updateStatus: vi.fn()
}))

const mockUpdateStatus = vi.mocked(updateStatus)

const IDLE: PanelUpdateStatusData = {
  onlineUpdate: { enabled: true, effectMode: 'immediate' },
  currentVersion: '0.8.0',
  state: 'idle',
  progress: null,
  error: null,
  migrations: null,
  staged: null,
  previous: { version: '0.7.9', available: true, reason: null },
  envCheck: {
    supported: true,
    items: [
      { key: 'linux', ok: true, reason: null },
      { key: 'systemd', ok: true, reason: null },
      { key: 'writable', ok: true, reason: null },
      { key: 'binaryPath', ok: true, reason: null }
    ]
  },
  source: { apiBaseUrl: 'https://api.example.com', downloadBaseUrl: '' },
  lastResult: null
}

const READY: PanelUpdateStatusData = {
  ...IDLE,
  state: 'ready',
  staged: {
    version: '0.8.1',
    sizeBytes: 1024,
    sha256: 'abc',
    verifiedAt: '2026-12-21T00:00:00.000Z',
    checks: { sha256: true, sigstore: true, package: true, executable: true, rollbackSafe: true }
  }
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  mockUpdateStatus.mockResolvedValue(IDLE)
})

describe('loadUpdateStatus / setUpdateStatus', () => {
  it('默认（非 silent）拉取：写入状态并复位 loading；调用 api 不带 silent', async () => {
    const store = usePanelStore()
    expect(store.updateStatus).toBeNull()
    await store.loadUpdateStatus()
    expect(store.updateStatus).toEqual(IDLE)
    expect(store.updateStatusError).toBe(false)
    expect(store.updateStatusLoading).toBe(false)
    expect(mockUpdateStatus).toHaveBeenCalledWith({})
  })

  it('silent 轮询：silent 透传给 api；失败只置 updateStatusError 并保留上次状态', async () => {
    const store = usePanelStore()
    await store.loadUpdateStatus()
    mockUpdateStatus.mockRejectedValueOnce(new Error('NETWORK_ERROR'))
    await store.loadUpdateStatus(true)
    expect(mockUpdateStatus).toHaveBeenLastCalledWith({ silent: true })
    expect(store.updateStatusError).toBe(true)
    expect(store.updateStatus).toEqual(IDLE)
    expect(store.updateStatusLoading).toBe(false)
  })

  it('首次拉取即失败：updateStatus 仍为 null（页面据此显示错误态）', async () => {
    const store = usePanelStore()
    mockUpdateStatus.mockRejectedValueOnce(new Error('NETWORK_ERROR'))
    await store.loadUpdateStatus()
    expect(store.updateStatus).toBeNull()
    expect(store.updateStatusError).toBe(true)
  })

  it('setUpdateStatus 直写（download 受理响应 / 遮罩探测后重拉）', () => {
    const store = usePanelStore()
    store.setUpdateStatus(READY)
    expect(store.updateStatus?.state).toBe('ready')
    expect(store.updateStatusLoading).toBe(false)
  })
})

describe('重启等待遮罩状态（PageSpec Card 8 重启等待）', () => {
  it('beginRestartWait 置位并记目标版本与任务种类；endRestartWait 只清遮罩', () => {
    const store = usePanelStore()
    expect(store.restartMask).toBe(false)
    store.beginRestartWait('0.8.1', 'install')
    expect(store.restartMask).toBe(true)
    expect(store.restartTarget).toBe('0.8.1')
    expect(store.restartKind).toBe('install')
    store.endRestartWait()
    expect(store.restartMask).toBe(false)
    expect(store.restartTarget).toBe('0.8.1')
  })

  it('回退任务记 rollback；自动回退失败提示可置位 / 清除', () => {
    const store = usePanelStore()
    store.beginRestartWait('0.8.0', 'rollback')
    expect(store.restartKind).toBe('rollback')
    store.setUpdateRestartFailure('自动回退也未成功，请在服务器终端重新运行安装脚本')
    expect(store.updateRestartFailure).toBe('自动回退也未成功，请在服务器终端重新运行安装脚本')
    store.setUpdateRestartFailure(null)
    expect(store.updateRestartFailure).toBeNull()
  })
})
