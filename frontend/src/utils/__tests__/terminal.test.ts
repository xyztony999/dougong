import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import {
  FRAME_DATA_LIMIT,
  formatIdleRemaining,
  idleRemainingSeconds,
  idleTabSuffix,
  needsPasteConfirm,
  parseHandshakeFailure,
  parseServerFrame,
  pasteConfirmHint,
  pasteConfirmText,
  pasteMetrics,
  splitUtf8Input,
  term007Text,
  terminalErrorText
} from '@/types/terminal'
import type { TerminalPasteMetrics } from '@/types/terminal'
import { base64ToBytes, bytesToBase64 } from '@/utils/terminal'
import { isTerminalEndReason, isTerminalIdentitySource, TERMINAL_END_REASON, TERMINAL_IDENTITY_SOURCE } from '@/types/enums'

afterEach(() => {
  resetLang()
})

describe('terminal base64 编解码（D-01 帧 data 通道）', () => {
  it('控制字符/ANSI 转义/UTF-8 多字节/emoji 字节往返一致', () => {
    const src = new Uint8Array([
      0x1b, 0x5b, 0x41, 0x0d, 0x0a, 0x7f, 0xe6, 0x96, 0x87, 0xf0, 0x9f, 0x8c, 0x80
    ])
    expect(base64ToBytes(bytesToBase64(src))).toEqual(src)
  })

  it('UTF-8 文本 TextEncoder→Base64→解码 roundtrip', () => {
    const text = 'ls -la /var/log 中文 ✓'
    const encoded = bytesToBase64(new TextEncoder().encode(text))
    expect(new TextDecoder().decode(base64ToBytes(encoded))).toBe(text)
  })

  it('空字节流往返为空串', () => {
    expect(bytesToBase64(new Uint8Array(0))).toBe('')
    expect(base64ToBytes('').length).toBe(0)
  })
})

describe('parseServerFrame（I-06 前端镜像：逐字段收窄）', () => {
  const readyFrame = JSON.stringify({
    type: 'ready',
    data: {
      sessionId: 'a1b2c3d4e5f6a7b8',
      identity: { source: 'specified_system_user', runUser: 'www-data' },
      limits: { maxConcurrent: 5, idleTimeoutSeconds: 1800, hardLimitSeconds: 28800 }
    }
  })

  it('ready 帧合法解出（limits 权威值字段一致）', () => {
    const frame = parseServerFrame(readyFrame)
    expect(frame).not.toBeNull()
    if (frame?.type === 'ready') {
      expect(frame.data.sessionId).toBe('a1b2c3d4e5f6a7b8')
      expect(frame.data.identity.runUser).toBe('www-data')
      expect(frame.data.limits.maxConcurrent).toBe(5)
    } else {
      throw new Error('frame type mismatch')
    }
  })

  it('ready 帧 limits 缺字段 → null（协议违规）', () => {
    const broken = JSON.stringify({
      type: 'ready',
      data: { sessionId: 'x', identity: { source: 'panel_run_user', runUser: 'root' }, limits: { maxConcurrent: 5 } }
    })
    expect(parseServerFrame(broken)).toBeNull()
  })

  it('output 帧 truncated 标记保留/缺省不携带', () => {
    const truncated = parseServerFrame(JSON.stringify({ type: 'output', data: 'aGk=', truncated: true }))
    const plain = parseServerFrame(JSON.stringify({ type: 'output', data: 'aGk=' }))
    expect(truncated).toEqual({ type: 'output', data: 'aGk=', truncated: true })
    if (plain?.type === 'output') {
      expect(plain.truncated).toBeUndefined()
    } else {
      throw new Error('frame type mismatch')
    }
  })

  it('closed 帧 6 原因合法值解出、未知 reason → null', () => {
    const closed = parseServerFrame(
      JSON.stringify({ type: 'closed', data: { reason: 'idle_timeout', closedAt: '2026-11-15T08:00:00Z', durationSeconds: 1812 } })
    )
    expect(closed).toEqual({
      type: 'closed',
      data: { reason: 'idle_timeout', closedAt: '2026-11-15T08:00:00Z', durationSeconds: 1812 }
    })
    expect(
      parseServerFrame(
        JSON.stringify({ type: 'closed', data: { reason: 'mystery', closedAt: 'x', durationSeconds: 1 } })
      )
    ).toBeNull()
  })

  it('未知帧类型/坏 JSON → null', () => {
    expect(parseServerFrame(JSON.stringify({ type: 'ping' }))).toBeNull()
    expect(parseServerFrame('not json')).toBeNull()
  })

  it('v1.2：ready 帧 limits +idleWarnSeconds/pasteConfirm 解出（additive 字段）', () => {
    const frame = parseServerFrame(
      JSON.stringify({
        type: 'ready',
        data: {
          sessionId: 'a1b2c3d4e5f6a7b8',
          identity: { source: 'panel_run_user', runUser: 'root' },
          limits: {
            maxConcurrent: 5,
            idleTimeoutSeconds: 1800,
            hardLimitSeconds: 28800,
            idleWarnSeconds: 300,
            pasteConfirm: { maxLines: 30, maxChars: 4096 }
          }
        }
      })
    )
    expect(frame).not.toBeNull()
    if (frame?.type === 'ready') {
      expect(frame.data.limits.idleWarnSeconds).toBe(300)
      expect(frame.data.limits.pasteConfirm).toEqual({ maxLines: 30, maxChars: 4096 })
    } else {
      throw new Error('frame type mismatch')
    }
  })

  it('v1.2：ready 帧缺新字段照常解出（缺省容忍——并行期旧后端）', () => {
    expect(parseServerFrame(readyFrame)).not.toBeNull()
  })

  it('v1.2：ready 帧 pasteConfirm/idleWarnSeconds 畸形 → null（出现即校验）', () => {
    const broken = (extra: Record<string, unknown>): string =>
      JSON.stringify({
        type: 'ready',
        data: {
          sessionId: 'x',
          identity: { source: 'panel_run_user', runUser: 'root' },
          limits: { maxConcurrent: 5, idleTimeoutSeconds: 1800, hardLimitSeconds: 28800, ...extra }
        }
      })
    expect(parseServerFrame(broken({ idleWarnSeconds: '300' }))).toBeNull()
    expect(parseServerFrame(broken({ pasteConfirm: { maxLines: 30 } }))).toBeNull()
    expect(parseServerFrame(broken({ pasteConfirm: 'no' }))).toBeNull()
  })

  it('v1.3：ready 帧 target（托管会话承载对象）解出；畸形 target → null', () => {
    const withTarget = JSON.stringify({
      type: 'ready',
      data: {
        sessionId: 'a1b2c3d4e5f6a7b8',
        identity: { source: 'container_exec', runUser: 'app' },
        limits: { maxConcurrent: 5, idleTimeoutSeconds: 1800, hardLimitSeconds: 28800 },
        target: { kind: 'container', id: 'c9d8', name: 'web', shell: 'sh' }
      }
    })
    const frame = parseServerFrame(withTarget)
    expect(frame).not.toBeNull()
    if (frame?.type === 'ready') {
      expect(frame.data.identity.source).toBe('container_exec')
      expect(frame.data.target).toEqual({ kind: 'container', id: 'c9d8', name: 'web', shell: 'sh' })
    } else {
      throw new Error('frame type mismatch')
    }
    const malformed = JSON.stringify({
      type: 'ready',
      data: {
        sessionId: 'x',
        identity: { source: 'container_exec', runUser: 'app' },
        limits: { maxConcurrent: 5, idleTimeoutSeconds: 1800, hardLimitSeconds: 28800 },
        target: { kind: 'container', id: 'c9d8' }
      }
    })
    expect(parseServerFrame(malformed)).toBeNull()
  })

  it('v1.2：idle_warning 帧解出（三 number 字段）；残缺 → null', () => {
    const ok = parseServerFrame(
      JSON.stringify({
        type: 'idle_warning',
        data: { remainingSeconds: 291, thresholdSeconds: 300, idleTimeoutSeconds: 1800 }
      })
    )
    expect(ok).toEqual({
      type: 'idle_warning',
      data: { remainingSeconds: 291, thresholdSeconds: 300, idleTimeoutSeconds: 1800 }
    })
    expect(
      parseServerFrame(JSON.stringify({ type: 'idle_warning', data: { remainingSeconds: 291 } }))
    ).toBeNull()
    // 白名单同步前该帧会被判违规断开（PageSpec 第 3 节实现前置）——同步后必须合法
  })

  it('v1.3：closed 帧 target_gone 合法值解出（枚举增补值入白名单）', () => {
    const closed = parseServerFrame(
      JSON.stringify({
        type: 'closed',
        data: { reason: 'target_gone', closedAt: '2026-11-30T08:00:00Z', durationSeconds: 612 }
      })
    )
    expect(closed).toEqual({
      type: 'closed',
      data: { reason: 'target_gone', closedAt: '2026-11-30T08:00:00Z', durationSeconds: 612 }
    })
    expect(isTerminalEndReason('target_gone')).toBe(true)
    expect(TERMINAL_END_REASON.target_gone).toEqual({
      label: '容器已停止、重启或已删除，终端已断开',
      tag: 'warning'
    })
    expect(isTerminalIdentitySource('container_exec')).toBe(true)
    expect(TERMINAL_IDENTITY_SOURCE.container_exec.tag).toBe('default')
    // 主机两值不受影响
    expect(isTerminalIdentitySource('panel_run_user')).toBe(true)
    expect(isTerminalIdentitySource('specified_system_user')).toBe(true)
  })
})

describe('splitUtf8Input（v1.2 D-11④：超 16KB 输入按 UTF-8 字节分片）', () => {
  it('短文本不分片（单帧原样）', () => {
    expect(splitUtf8Input('ls -la\n')).toEqual(['ls -la\n'])
  })

  it('空串产出空数组（不发帧）', () => {
    expect(splitUtf8Input('')).toEqual([])
  })

  it('超限 ASCII 按字节边界切片、重组一致', () => {
    const text = 'a'.repeat(FRAME_DATA_LIMIT + 100)
    const chunks = splitUtf8Input(text)
    expect(chunks.length).toBe(2)
    expect(chunks.join('')).toBe(text)
    for (const c of chunks) {
      expect(new TextEncoder().encode(c).length).toBeLessThanOrEqual(FRAME_DATA_LIMIT)
    }
    expect(new TextEncoder().encode(chunks[0]).length).toBe(FRAME_DATA_LIMIT)
  })

  it('多字节字符不在中间截断（每片独立合法 UTF-8）', () => {
    const text = '文'.repeat(6000) // 18000 字节 > 16KB
    const chunks = splitUtf8Input(text)
    expect(chunks.length).toBe(2)
    expect(chunks.join('')).toBe(text)
    const decoder = new TextDecoder('utf-8', { fatal: true })
    for (const c of chunks) {
      expect(new TextEncoder().encode(c).length).toBeLessThanOrEqual(FRAME_DATA_LIMIT)
      expect(decoder.decode(new TextEncoder().encode(c))).toBe(c) // fatal 解码不抛 = 无截断字符
    }
  })

  it('emoji（4 字节码点）分片后逐片合法、顺序保持', () => {
    const text = '🎉'.repeat(5000) // 20000 字节
    const chunks = splitUtf8Input(text)
    expect(chunks.join('')).toBe(text)
    for (const c of chunks) {
      expect(new TextEncoder().encode(c).length).toBeLessThanOrEqual(FRAME_DATA_LIMIT)
      expect(c.length % 2).toBe(0) // 代理对不被拆开
    }
  })

  it('自定义上限按同样规则切片', () => {
    expect(splitUtf8Input('ab', 1)).toEqual(['a', 'b'])
    expect(splitUtf8Input('ab', 2)).toEqual(['ab'])
  })
})

describe('pasteMetrics / needsPasteConfirm（v1.2 D-11②：粘贴确认阈值判定）', () => {
  it('行数统计：CRLF 归一为 LF、非空内容行数=换行符数+1', () => {
    expect(pasteMetrics('ls -la')).toEqual({ lines: 1, chars: 6 })
    expect(pasteMetrics('a\nb\nc')).toEqual({ lines: 3, chars: 5 })
    // 行数按归一后的换行符数；字符数按原始文本码点（D-11 只对行数注记归一）
    expect(pasteMetrics('a\r\nb\r\nc')).toEqual({ lines: 3, chars: 7 })
    expect(pasteMetrics('\n')).toEqual({ lines: 2, chars: 1 })
  })

  it('字符数按 Unicode 码点（emoji/生僻字计 1 码点）', () => {
    expect(pasteMetrics('ab🎉文').chars).toBe(4)
    expect(pasteMetrics('🎉'.repeat(10)).chars).toBe(10)
  })

  it('空串不触发确认', () => {
    expect(pasteMetrics('')).toEqual({ lines: 0, chars: 0 })
    expect(needsPasteConfirm(pasteMetrics(''), { maxLines: 1, maxChars: 1 }, false)).toBe(false)
  })

  const metrics = (lines: number, chars: number): TerminalPasteMetrics => ({ lines, chars })

  it('任一维度严格大于阈值触发；等于阈值不触发', () => {
    const limits = { maxLines: 30, maxChars: 4096 }
    expect(needsPasteConfirm(metrics(31, 10), limits, false)).toBe(true)
    expect(needsPasteConfirm(metrics(10, 4097), limits, false)).toBe(true)
    expect(needsPasteConfirm(metrics(30, 4096), limits, false)).toBe(false)
    expect(needsPasteConfirm(metrics(29, 4095), limits, false)).toBe(false)
  })

  it('阈值 0 = 该维度不设限；两维均 0 不触发', () => {
    expect(needsPasteConfirm(metrics(9999, 10), { maxLines: 0, maxChars: 4096 }, false)).toBe(false)
    expect(needsPasteConfirm(metrics(10, 99999), { maxLines: 30, maxChars: 0 }, false)).toBe(false)
    expect(needsPasteConfirm(metrics(99999, 99999), { maxLines: 0, maxChars: 0 }, false)).toBe(false)
  })

  it('勾选「本次会话不再提示」短路；阈值缺省（后端未下发）不自行推断', () => {
    expect(needsPasteConfirm(metrics(9999, 99999), { maxLines: 1, maxChars: 1 }, true)).toBe(false)
    expect(needsPasteConfirm(metrics(9999, 99999), null, false)).toBe(false)
    expect(needsPasteConfirm(metrics(9999, 99999), undefined, false)).toBe(false)
  })

  it('确认弹窗正文：多行=行数+字符数；单行超长只显示字符数（PageSpec 4.4）', () => {
    expect(pasteConfirmText(metrics(42, 5000))).toBe(
      '即将向终端粘贴 42 行、5000 个字符的内容。多行文本会被逐行执行，请确认内容无误。'
    )
    expect(pasteConfirmText(metrics(1, 5000))).toBe(
      '即将向终端粘贴 5000 个字符的内容。多行文本会被逐行执行，请确认内容无误。'
    )
  })
})

describe('空闲临期预告（v1.2 D-10：本地逐秒倒计时）', () => {
  it('idleRemainingSeconds 每秒递减、归零钳住', () => {
    const startedAt = 1_000_000
    expect(idleRemainingSeconds(startedAt, 300, startedAt + 1500)).toBe(299)
    expect(idleRemainingSeconds(startedAt, 300, startedAt + 2000)).toBe(298)
    expect(idleRemainingSeconds(startedAt, 300, startedAt)).toBe(300)
    expect(idleRemainingSeconds(startedAt, 300, startedAt + 400_000)).toBe(0)
    expect(idleRemainingSeconds(startedAt, 300, startedAt - 1000)).toBe(300)
  })

  it('formatIdleRemaining：≥60「m 分 s 秒」、整分省秒、<60「s 秒」', () => {
    expect(formatIdleRemaining(300)).toBe('5 分')
    expect(formatIdleRemaining(291)).toBe('4 分 51 秒')
    expect(formatIdleRemaining(59)).toBe('59 秒')
    expect(formatIdleRemaining(0)).toBe('0 秒')
  })

  it('非激活标签后缀「{m} 分钟后断开」逐分钟取整', () => {
    expect(idleTabSuffix(300)).toBe('5 分钟后断开')
    expect(idleTabSuffix(291)).toBe('5 分钟后断开')
    expect(idleTabSuffix(1)).toBe('1 分钟后断开')
  })
})

describe('parseHandshakeFailure（握手拒绝详情容忍解析）', () => {
  it('空 reason（浏览器不透出 HTTP 错误体的常态）→ null', () => {
    expect(parseHandshakeFailure('')).toBeNull()
  })

  it('纯符号串形态解出', () => {
    expect(parseHandshakeFailure('TERM_001')).toEqual({ code: 'TERM_001', data: null })
    expect(parseHandshakeFailure(' AUTH_008 ')).toEqual({ code: 'AUTH_008', data: null })
  })

  it('JSON 包络形态解出（含 data）', () => {
    const parsed = parseHandshakeFailure('{"code":"TERM_001","message":"limit","data":{"limit":5,"current":5}}')
    expect(parsed?.code).toBe('TERM_001')
    expect(parsed?.data).toEqual({ limit: 5, current: 5 })
  })

  it('不可识别文本 → null', () => {
    expect(parseHandshakeFailure('upstream error')).toBeNull()
  })
})

describe('terminalErrorText（PageSpec 第 1/5 节文案）', () => {
  it('TERM_001 带 data 格式化 current/limit', () => {
    expect(terminalErrorText('TERM_001', { limit: 5, current: 5 })).toBe(
      '已达并发上限（5/5），请先关闭其他终端会话'
    )
  })

  it('TERM_001 无 data 降级通用文案', () => {
    expect(terminalErrorText('TERM_001', null)).toBe('已达并发上限，请先关闭其他终端会话')
  })

  it('各码文案与 AUTH_003/008 逐字', () => {
    expect(terminalErrorText('TERM_004', null)).toBe('终端进程创建失败，请稍后重试')
    expect(terminalErrorText('TERM_006', null)).toBe('审计服务暂不可用，会话未建立')
    expect(terminalErrorText('AUTH_003', null)).toBe('终端连接被拒绝：非同源请求')
    expect(terminalErrorText('AUTH_008', null)).toBe('权限不足：只读角色禁止使用 Web 终端')
  })

  it('未知码兜底', () => {
    expect(terminalErrorText('UNKNOWN', null)).toBe('终端连接失败：连接被拒绝或网络不可达')
  })

  it('en-US：文案函数与提示常量按当前语言取值（占位符插值保留语义）', () => {
    setLang('en-US')
    expect(pasteConfirmText({ lines: 1, chars: 5000 })).toBe(
      'About to paste 5000 characters into the terminal. Multi-line text runs line by line; make sure the content is correct.'
    )
    expect(pasteConfirmText({ lines: 42, chars: 5000 })).toBe(
      'About to paste 42 lines and 5000 characters into the terminal. Multi-line text runs line by line; make sure the content is correct.'
    )
    expect(pasteConfirmHint()).toBe(
      'Pasting happens only when you click "Paste anyway"; pressing Esc or closing this dialog will not paste.'
    )
    expect(formatIdleRemaining(300)).toBe('5 min')
    expect(formatIdleRemaining(291)).toBe('4 min 51 s')
    expect(formatIdleRemaining(59)).toBe('59 s')
    expect(idleTabSuffix(291)).toBe('Disconnects in 5 min')
    expect(terminalErrorText('TERM_001', { limit: 5, current: 5 })).toBe(
      'Concurrency limit reached (5/5). Close other terminal sessions first'
    )
    expect(terminalErrorText('TERM_001', null)).toBe(
      'Concurrency limit reached. Close other terminal sessions first'
    )
    expect(terminalErrorText('TERM_004', null)).toBe(
      'Failed to create the terminal process. Try again later'
    )
    expect(terminalErrorText('AUTH_008', null)).toBe(
      'Permission denied: read-only accounts cannot use the terminal'
    )
    expect(terminalErrorText('UNKNOWN', null)).toBe(
      'Terminal connection failed: connection refused or network unreachable'
    )
    expect(term007Text()).toBe(
      'Failed to load the system user list; no candidates available'
    )
  })
})
