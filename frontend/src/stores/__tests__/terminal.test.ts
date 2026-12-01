/**
 * terminalStore v0.7 增量测试（api-terminal.md v1.5 / PageSpec terminal admin v1.4）：
 * idle_warning 帧写入与续期清除（D-10）、sendInput UTF-8 分片（D-11④）、粘贴确认静默开关生命周期
 * （D-11②）、ready 帧 target 回显与端点参数化（PageSpec 4.5——WS 地址/标题注入）。
 * 用替身接住 WS 通道（api 层 mock），只看 store 发出的帧与标签状态。
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { connectTerminalSession, connectTerminalSocket } from '@/api/terminal'
import type { TerminalSocketEvents } from '@/api/terminal'
import { useTerminalStore } from '@/stores/terminal'
import type { TerminalClientFrame } from '@/types/terminal'
import { base64ToBytes } from '@/utils/terminal'
import type { Mock } from 'vitest'

/** WS 通道替身：记录发出的帧与 close 调用 */
function makeFakeSocket() {
  const sent: TerminalClientFrame[] = []
  return {
    sent,
    closed: false,
    send(frame: TerminalClientFrame): void {
      sent.push(frame)
    },
    close(): void {
      this.closed = true
    }
  }
}

vi.mock('@/api/terminal', () => {
  return {
    TERMINAL_HOST_WS_PATH: '/terminal/session/connect',
    hostTerminalQuery: (p: { identitySource: string; username?: string }) => ({
      identitySource: p.identitySource,
      username: p.username
    }),
    userOptions: vi.fn(),
    connectTerminalSession: vi.fn(() => makeFakeSocket()),
    connectTerminalSocket: vi.fn(() => makeFakeSocket())
  }
})

const mockConnectSession = vi.mocked(connectTerminalSession)
const mockConnectSocket = vi.mocked(connectTerminalSocket)

/** 最近一次会话的事件回调（store 在 createSession 时注册；按参数个数区分两个入口） */
function lastEvents(fn: Mock): TerminalSocketEvents {
  const calls = fn.mock.calls as unknown[][]
  const args = calls[calls.length - 1]!
  return (args.length === 3 ? args[2] : args[1]) as TerminalSocketEvents
}

const READY = {
  type: 'ready' as const,
  data: {
    sessionId: 'a1b2c3d4e5f6a7b8',
    identity: { source: 'panel_run_user' as const, runUser: 'root' },
    limits: {
      maxConcurrent: 5,
      idleTimeoutSeconds: 1800,
      hardLimitSeconds: 28800,
      idleWarnSeconds: 300,
      pasteConfirm: { maxLines: 30, maxChars: 4096 }
    }
  }
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('idle_warning 帧（v1.2 D-10：预告条数据源）', () => {
  it('connected 时写入 idleWarning（remainingSeconds + 收到时刻）', () => {
    const store = useTerminalStore()
    store.createSession('panel_run_user', '')
    const events = lastEvents(mockConnectSession)
    events.onFrame(READY)
    const before = Date.now()
    events.onFrame({
      type: 'idle_warning',
      data: { remainingSeconds: 291, thresholdSeconds: 300, idleTimeoutSeconds: 1800 }
    })
    const tab = store.tabs[0]
    expect(tab.status).toBe('connected')
    expect(tab.idleWarning).not.toBeNull()
    expect(tab.idleWarning?.remainingSeconds).toBe(291)
    expect((tab.idleWarning?.startedAt ?? 0) - before).toBeLessThan(100)
    expect(tab.limits?.pasteConfirm).toEqual({ maxLines: 30, maxChars: 4096 })
    expect(tab.limits?.idleWarnSeconds).toBe(300)
  })

  it('未连接（ready 前）收到预告帧不写入', () => {
    const store = useTerminalStore()
    store.createSession('panel_run_user', '')
    const events = lastEvents(mockConnectSession)
    events.onFrame({
      type: 'idle_warning',
      data: { remainingSeconds: 291, thresholdSeconds: 300, idleTimeoutSeconds: 1800 }
    })
    expect(store.tabs[0].idleWarning).toBeNull()
  })

  it('键入（input 帧）发出即续期：清空预告', () => {
    const store = useTerminalStore()
    store.createSession('panel_run_user', '')
    const events = lastEvents(mockConnectSession)
    events.onFrame(READY)
    events.onFrame({
      type: 'idle_warning',
      data: { remainingSeconds: 291, thresholdSeconds: 300, idleTimeoutSeconds: 1800 }
    })
    store.sendInput(store.tabs[0].id, 'ls\n')
    expect(store.tabs[0].idleWarning).toBeNull()
  })

  it('resize 帧发出即续期（「继续使用」按钮走同一通道）', () => {
    const store = useTerminalStore()
    store.createSession('panel_run_user', '')
    const events = lastEvents(mockConnectSession)
    events.onFrame(READY)
    events.onFrame({
      type: 'idle_warning',
      data: { remainingSeconds: 291, thresholdSeconds: 300, idleTimeoutSeconds: 1800 }
    })
    store.sendResize(store.tabs[0].id, 120, 40)
    expect(store.tabs[0].idleWarning).toBeNull()
  })

  it('closed 帧清空预告并转 closed（预告条随 closed 清除）', () => {
    const store = useTerminalStore()
    store.createSession('panel_run_user', '')
    const events = lastEvents(mockConnectSession)
    events.onFrame(READY)
    events.onFrame({
      type: 'idle_warning',
      data: { remainingSeconds: 1, thresholdSeconds: 300, idleTimeoutSeconds: 1800 }
    })
    events.onFrame({
      type: 'closed',
      data: { reason: 'idle_timeout', closedAt: '2026-11-30T08:00:00Z', durationSeconds: 1801 }
    })
    const tab = store.tabs[0]
    expect(tab.status).toBe('closed')
    expect(tab.idleWarning).toBeNull()
    expect(tab.closeInfo?.reason).toBe('idle_timeout')
  })
})

describe('sendInput 分片（v1.2 D-11④：单帧 ≤16KB、UTF-8 不截断、保序）', () => {
  it('短输入单帧下发', () => {
    const store = useTerminalStore()
    store.createSession('panel_run_user', '')
    const events = lastEvents(mockConnectSession)
    events.onFrame(READY)
    store.sendInput(store.tabs[0].id, 'echo hi')
    // 经 mock 返回值拿替身：mockConnectSession.mock.results
    const fake = mockConnectSession.mock.results[
      mockConnectSession.mock.results.length - 1
    ]!.value as unknown as ReturnType<typeof makeFakeSocket>
    expect(fake.sent).toHaveLength(1)
    const frame = fake.sent[0]!
    expect(frame.type).toBe('input')
    expect(new TextDecoder().decode(base64ToBytes((frame as { data: string }).data))).toBe('echo hi')
  })

  it('超 16KB 输入分片为多帧连续发送（ASCII）', () => {
    const store = useTerminalStore()
    store.createSession('panel_run_user', '')
    const events = lastEvents(mockConnectSession)
    events.onFrame(READY)
    const text = 'a'.repeat(16 * 1024 + 100)
    store.sendInput(store.tabs[0].id, text)
    const fake = mockConnectSession.mock.results[mockConnectSession.mock.results.length - 1]!.value as unknown as ReturnType<typeof makeFakeSocket>
    expect(fake.sent.length).toBe(2)
    const joined = fake.sent
      .map((f) => new TextDecoder().decode(base64ToBytes((f as { data: string }).data)))
      .join('')
    expect(joined).toBe(text)
    for (const f of fake.sent) {
      const bytes = base64ToBytes((f as { data: string }).data)
      expect(bytes.length).toBeLessThanOrEqual(16 * 1024)
    }
  })

  it('多字节字符不在帧边界截断（每帧独立合法 UTF-8）', () => {
    const store = useTerminalStore()
    store.createSession('panel_run_user', '')
    const events = lastEvents(mockConnectSession)
    events.onFrame(READY)
    const text = '文'.repeat(6000) // 18000 字节
    store.sendInput(store.tabs[0].id, text)
    const fake = mockConnectSession.mock.results[mockConnectSession.mock.results.length - 1]!.value as unknown as ReturnType<typeof makeFakeSocket>
    expect(fake.sent.length).toBe(2)
    const decoder = new TextDecoder('utf-8', { fatal: true })
    const parts: string[] = []
    for (const f of fake.sent) {
      const decoded = decoder.decode(base64ToBytes((f as { data: string }).data))
      parts.push(decoded)
      expect(base64ToBytes((f as { data: string }).data).length).toBeLessThanOrEqual(16 * 1024)
    }
    expect(parts.join('')).toBe(text)
  })

  it('空输入不发帧', () => {
    const store = useTerminalStore()
    store.createSession('panel_run_user', '')
    const events = lastEvents(mockConnectSession)
    events.onFrame(READY)
    store.sendInput(store.tabs[0].id, '')
    const fake = mockConnectSession.mock.results[mockConnectSession.mock.results.length - 1]!.value as unknown as ReturnType<typeof makeFakeSocket>
    expect(fake.sent).toHaveLength(0)
  })
})

describe('粘贴确认静默开关（v1.2 D-11②：仅当前标签、新标签复位）', () => {
  it('setPasteMuted 置位/解除', () => {
    const store = useTerminalStore()
    store.createSession('panel_run_user', '')
    const id = store.tabs[0].id
    expect(store.tabs[0].pasteConfirmMuted).toBe(false)
    store.setPasteMuted(id, true)
    expect(store.tabs[0].pasteConfirmMuted).toBe(true)
    store.setPasteMuted(id, false)
    expect(store.tabs[0].pasteConfirmMuted).toBe(false)
  })

  it('新标签复位为 false（关闭标签即失效，PageSpec 4.4）', () => {
    const store = useTerminalStore()
    store.createSession('panel_run_user', '')
    store.setPasteMuted(store.tabs[0].id, true)
    store.createSession('panel_run_user', '')
    expect(store.tabs[1].pasteConfirmMuted).toBe(false)
  })
})

describe('ready 帧 target 回显（v1.3 D-12：托管会话承载对象）', () => {
  it('target 写入标签；主机会话无 target 保持 null', () => {
    const store = useTerminalStore()
    store.createSession('panel_run_user', '')
    const events = lastEvents(mockConnectSession)
    events.onFrame(READY)
    expect(store.tabs[0].target).toBeNull()
    mockConnectSocket.mockImplementationOnce(() => makeFakeSocket())
    store.createSession('panel_run_user', '', {
      wsPath: '/docker/container/terminal-connect',
      query: { containerId: 'c9d8' },
      title: '容器终端 · web'
    })
    const events2 = lastEvents(mockConnectSocket)
    events2.onFrame({
      type: 'ready',
      data: {
        ...READY.data,
        identity: { source: 'container_exec' as const, runUser: 'app' },
        target: { kind: 'container', id: 'c9d8', name: 'web', shell: 'sh' }
      }
    })
    const hosted = store.tabs[1]
    expect(hosted.target).toEqual({ kind: 'container', id: 'c9d8', name: 'web', shell: 'sh' })
    expect(hosted.title).toBe('容器终端 · web')
  })
})

describe('端点参数化（PageSpec 4.5：WS 地址与标题注入，缺省=主机终端流程）', () => {
  it('缺省 endpoint 走 connectTerminalSession（主机地址与 query 不变）', () => {
    const store = useTerminalStore()
    store.createSession('specified_system_user', 'www-data')
    expect(mockConnectSession).toHaveBeenCalledTimes(1)
    expect(mockConnectSession.mock.calls[0]![0]).toEqual({
      identitySource: 'specified_system_user',
      username: 'www-data'
    })
    expect(mockConnectSocket).not.toHaveBeenCalled()
    expect(store.tabs[0].title).toBeNull()
  })

  it('注入 endpoint：connectTerminalSocket 收到 wsPath/query，标题写入标签', () => {
    const store = useTerminalStore()
    store.createSession('container_exec' as never, '', {
      wsPath: '/docker/container/terminal-connect',
      query: { containerId: 'c9d8' },
      title: '容器终端 · web'
    })
    expect(mockConnectSocket).toHaveBeenCalledTimes(1)
    const [wsPath, query] = mockConnectSocket.mock.calls[0]!
    expect(wsPath).toBe('/docker/container/terminal-connect')
    expect(query).toEqual({ containerId: 'c9d8' })
    expect(store.tabs[0].title).toBe('容器终端 · web')
    expect(store.tabs[0].status).toBe('connecting')
  })

  it('注入 endpoint 不带 query 时按主机终端 query 组装（同主机参数）', () => {
    const store = useTerminalStore()
    store.createSession('specified_system_user', 'deploy', { wsPath: '/other/connect' })
    const [, query] = mockConnectSocket.mock.calls[0]!
    expect(query).toEqual({ identitySource: 'specified_system_user', username: 'deploy' })
  })
})
