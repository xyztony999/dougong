/**
 * panelStore 登录后新版本提醒测试（api-panel-core.md v3.12 D-P37/D-P38；
 * PageSpec panel-core admin v1.16 第 1/7 节；前端契约 panel-core-frontend-contract.md v1.1 §11.5 / §11.6）：
 * - 初始瞬态全为默认值（loginUpdatePending / loginUpdateNotice / pendingUpdateAutoDownload）；
 * - authStore.applySession 置一次性标记；probeCurrent（刷新）不置标记；
 * - runLoginUpdateCheck：仅管理员调用 updateCheckRun({ silent: true }) 一次；updateAvailable=true 才
 *   置 loginUpdateNotice；只读 / 自定义角色不调用、不弹窗；失败静默不弹窗不重试；标记消费即清零；
 * - dismissLoginUpdateNotice / requestUpdateAutoDownload / consumeUpdateAutoDownload（一次性）/
 *   resetLoginUpdatePrompt；authStore.reset 清空全部瞬态。
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { updateCheckRun } from '@/api/panel'
import { sessionCurrent } from '@/api/auth'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { usePanelStore } from '@/stores/panel'
import type { UpdateCheckResultData } from '@/types/panel'
import type { LoginResultData, SessionCurrentData, SessionUser } from '@/types/auth'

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

const mockUpdateCheckRun = vi.mocked(updateCheckRun)
const mockSessionCurrent = vi.mocked(sessionCurrent)

const ADMIN: SessionUser = {
  id: 1,
  username: 'admin',
  role: 'admin',
  roleName: '管理员',
  permissions: ['*']
}

const READONLY: SessionUser = {
  id: 2,
  username: 'viewer',
  role: 'readonly',
  roleName: '只读',
  permissions: ['monitoring.view']
}

/** 自定义角色：role 非 admin（api-account-auth role code 运行期标识）→ isAdmin=false */
const CUSTOM: SessionUser = {
  id: 3,
  username: 'ops',
  role: 'custom-3' as unknown as SessionUser['role'],
  roleName: '运维人员',
  permissions: ['monitoring.view']
}

/** 有新版本（v3.12 additive 三字段齐全） */
const NOTICE: UpdateCheckResultData = {
  currentVersion: '0.8.3',
  latestVersion: '0.8.4',
  updateAvailable: true,
  checkedAt: '2027-01-02T08:00:00Z',
  canDownload: true,
  releaseNotes: '本次更新：\n- 登录后自动检查新版本并弹窗提醒',
  releaseNotesTruncated: false,
  releaseUrl: 'https://github.com/xyztony999/dougong/releases/tag/v0.8.4'
}

/** 无新版本（additive 三字段 null / false / null） */
const UP_TO_DATE: UpdateCheckResultData = {
  currentVersion: '0.8.3',
  latestVersion: '0.8.3',
  updateAvailable: false,
  checkedAt: '2027-01-02T08:00:00Z',
  canDownload: false,
  releaseNotes: null,
  releaseNotesTruncated: false,
  releaseUrl: null
}

function login(): void {
  const auth = useAuthStore()
  auth.applySession({ csrfToken: 'csrf', user: ADMIN })
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  mockUpdateCheckRun.mockResolvedValue(NOTICE)
})

describe('登录后新版本提醒 · 瞬态初始状态', () => {
  it('初始 loginUpdatePending=false / loginUpdateNotice=null / pendingUpdateAutoDownload=false', () => {
    const store = usePanelStore()
    expect(store.loginUpdatePending).toBe(false)
    expect(store.loginUpdateNotice).toBeNull()
    expect(store.pendingUpdateAutoDownload).toBe(false)
  })

  it('无标记时 runLoginUpdateCheck 不发起任何请求', async () => {
    const store = usePanelStore()
    await store.runLoginUpdateCheck()
    expect(mockUpdateCheckRun).not.toHaveBeenCalled()
    expect(store.loginUpdateNotice).toBeNull()
  })
})

describe('登录后自动检查 · 管理员', () => {
  it('applySession 置标记 → runLoginUpdateCheck 调用 updateCheckRun({ silent: true }) 一次并弹窗', async () => {
    const auth = useAuthStore()
    const store = usePanelStore()
    auth.applySession({ csrfToken: 'csrf', user: ADMIN })
    expect(store.loginUpdatePending).toBe(true)

    await store.runLoginUpdateCheck()
    expect(mockUpdateCheckRun).toHaveBeenCalledTimes(1)
    expect(mockUpdateCheckRun).toHaveBeenCalledWith({ silent: true })
    expect(store.loginUpdatePending).toBe(false)
    expect(store.loginUpdateNotice).toEqual(NOTICE)
  })

  it('标记消费即清零：再次调用（切页 / 重复挂载）不重复外呼、不重复弹窗', async () => {
    login()
    const store = usePanelStore()
    await store.runLoginUpdateCheck()
    await store.runLoginUpdateCheck()
    expect(mockUpdateCheckRun).toHaveBeenCalledTimes(1)
  })

  it('无新版本（updateAvailable=false）不弹窗（additive 字段不参与判断）', async () => {
    mockUpdateCheckRun.mockResolvedValueOnce(UP_TO_DATE)
    login()
    const store = usePanelStore()
    await store.runLoginUpdateCheck()
    expect(mockUpdateCheckRun).toHaveBeenCalledTimes(1)
    expect(store.loginUpdateNotice).toBeNull()
  })

  it('失败静默：PANEL_005 / PANEL_004 / 网络错误均不抛错、不弹窗、不重试', async () => {
    for (const err of [
      new ApiError('PANEL_005', '版本源不可达', null),
      new ApiError('PANEL_004', '更新检查未开启', null),
      new Error('NETWORK_ERROR')
    ]) {
      setActivePinia(createPinia())
      mockUpdateCheckRun.mockClear()
      mockUpdateCheckRun.mockRejectedValueOnce(err)
      login()
      const store = usePanelStore()
      await expect(store.runLoginUpdateCheck()).resolves.toBeUndefined()
      expect(mockUpdateCheckRun).toHaveBeenCalledTimes(1)
      expect(store.loginUpdateNotice).toBeNull()
      expect(store.loginUpdatePending).toBe(false)
      // 不自动重试
      await store.runLoginUpdateCheck()
      expect(mockUpdateCheckRun).toHaveBeenCalledTimes(1)
    }
  })
})

describe('登录后自动检查 · 只读与自定义角色不触发', () => {
  it('只读用户登录：不调用 update-check、不弹窗（标记仍被消耗）', async () => {
    const auth = useAuthStore()
    const store = usePanelStore()
    auth.applySession({ csrfToken: 'csrf', user: READONLY })
    await store.runLoginUpdateCheck()
    expect(mockUpdateCheckRun).not.toHaveBeenCalled()
    expect(store.loginUpdateNotice).toBeNull()
    expect(store.loginUpdatePending).toBe(false)
  })

  it('自定义角色（role 非 admin）：不调用 update-check、不弹窗', async () => {
    const auth = useAuthStore()
    const store = usePanelStore()
    auth.applySession({ csrfToken: 'csrf', user: CUSTOM })
    await store.runLoginUpdateCheck()
    expect(mockUpdateCheckRun).not.toHaveBeenCalled()
    expect(store.loginUpdateNotice).toBeNull()
  })
})

describe('弹窗关闭与自动下载标记（瞬态，不持久化）', () => {
  it('dismissLoginUpdateNotice 仅关闭本次弹窗（标记已清零，同会话不再自动弹）', async () => {
    login()
    const store = usePanelStore()
    await store.runLoginUpdateCheck()
    expect(store.loginUpdateNotice).not.toBeNull()
    store.dismissLoginUpdateNotice()
    expect(store.loginUpdateNotice).toBeNull()
    await store.runLoginUpdateCheck()
    expect(mockUpdateCheckRun).toHaveBeenCalledTimes(1)
  })

  it('requestUpdateAutoDownload 置位；consumeUpdateAutoDownload 一次性消费（第二次返回 false）', () => {
    const store = usePanelStore()
    expect(store.consumeUpdateAutoDownload()).toBe(false)
    store.requestUpdateAutoDownload()
    expect(store.pendingUpdateAutoDownload).toBe(true)
    expect(store.consumeUpdateAutoDownload()).toBe(true)
    expect(store.pendingUpdateAutoDownload).toBe(false)
    expect(store.consumeUpdateAutoDownload()).toBe(false)
  })

  it('resetLoginUpdatePrompt 清空标记 / 弹窗 / 自动下载状态', async () => {
    login()
    const store = usePanelStore()
    await store.runLoginUpdateCheck()
    store.requestUpdateAutoDownload()
    store.resetLoginUpdatePrompt()
    expect(store.loginUpdatePending).toBe(false)
    expect(store.loginUpdateNotice).toBeNull()
    expect(store.pendingUpdateAutoDownload).toBe(false)
  })

  it('退出后重新登录再触发一次（新标记 → 再调用 update-check）', async () => {
    const auth = useAuthStore()
    const store = usePanelStore()
    auth.applySession({ csrfToken: 'csrf', user: ADMIN })
    await store.runLoginUpdateCheck()
    expect(mockUpdateCheckRun).toHaveBeenCalledTimes(1)
    store.dismissLoginUpdateNotice()
    auth.reset()
    auth.applySession({ csrfToken: 'csrf2', user: ADMIN })
    await store.runLoginUpdateCheck()
    expect(mockUpdateCheckRun).toHaveBeenCalledTimes(2)
    expect(store.loginUpdateNotice).toEqual(NOTICE)
  })
})

describe('authStore 接线：applySession 置标记 / probeCurrent 不置 / reset 清空', () => {
  it('applySession 成功后 loginUpdatePending=true', () => {
    const auth = useAuthStore()
    const store = usePanelStore()
    const data: LoginResultData = { csrfToken: 'csrf', user: ADMIN }
    auth.applySession(data)
    expect(store.loginUpdatePending).toBe(true)
    expect(auth.currentUser).toEqual(ADMIN)
  })

  it('probeCurrent（页面刷新 / 首访探测）不置标记 → MainLayout 挂载不自动检查', async () => {
    mockSessionCurrent.mockResolvedValueOnce({
      authenticated: true,
      user: ADMIN,
      csrfToken: 'csrf'
    } as SessionCurrentData)
    const auth = useAuthStore()
    const store = usePanelStore()
    expect(await auth.probeCurrent()).toBe('ok')
    expect(store.loginUpdatePending).toBe(false)
    await store.runLoginUpdateCheck()
    expect(mockUpdateCheckRun).not.toHaveBeenCalled()
  })

  it('reset 清空登录后提醒瞬态（含弹窗与自动下载标记），不串用上一账号状态', async () => {
    const auth = useAuthStore()
    const store = usePanelStore()
    auth.applySession({ csrfToken: 'csrf', user: ADMIN })
    await store.runLoginUpdateCheck()
    store.requestUpdateAutoDownload()
    expect(store.loginUpdateNotice).not.toBeNull()
    auth.reset()
    expect(store.loginUpdatePending).toBe(false)
    expect(store.loginUpdateNotice).toBeNull()
    expect(store.pendingUpdateAutoDownload).toBe(false)
  })
})
