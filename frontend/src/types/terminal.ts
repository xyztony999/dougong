/**
 * terminal 业务类型 —— 与 api-terminal.md v1.5 端点/帧协议逐字对齐（F06/F07）。
 * 零持久化（I-04 无表无 DDL）：前端全部为运行时态；
 * WS 帧协议（D-01）= JSON 文本帧 + data Base64；ready 帧 limits 为前端权威值（R-14：前端不自行推断）。
 * v1.2 增量：idle_warning 帧（D-10）、ready 帧 limits +idleWarnSeconds/pasteConfirm（D-11）、
 * ready 帧可选 target（托管会话承载对象，D-12）；帧解析白名单同步（PageSpec 第 3 节实现前置——
 * 未同步时服务端预告帧/容器会话首帧会被误判违规而断开）。
 */
import { t } from '@/i18n'
import { isTerminalEndReason, isTerminalIdentitySource } from './enums'
import type { TerminalEndReason, TerminalIdentitySource } from './enums'

/** ---- GET /terminal/user/options（api 4.1.4：登录 shell 过滤候选，name 字典序升序，全量不分页） ---- */

export interface TerminalSystemUser {
  name: string
  uid: number
  shell: string
}

export interface TerminalUserOptionsData {
  items: TerminalSystemUser[]
  generatedAt: string
}

/** ---- ready 帧 data（连接后首帧，api 4.1.4） ---- */

/** 粘贴确认阈值（D-11：terminal.paste_confirm_lines/chars 的会话建立时下发值，前端唯一事实源） */
export interface TerminalPasteConfirmLimits {
  maxLines: number
  maxChars: number
}

export interface TerminalLimits {
  maxConcurrent: number
  idleTimeoutSeconds: number
  hardLimitSeconds: number
  /** 空闲临期预告阈值秒数（v1.2 additive；预告以 idle_warning 帧为准，本值供展示一致性） */
  idleWarnSeconds?: number
  /** 粘贴确认阈值（v1.2 additive；缺省=后端未下发，前端不自行推断、不弹确认） */
  pasteConfirm?: TerminalPasteConfirmLimits
}

/** 托管会话承载对象（v1.3，仅容器内终端 ready 帧携带；kind 当前仅 "container"） */
export interface TerminalReadyTarget {
  kind: string
  id: string
  name: string
  shell: string
}

export interface TerminalReadyData {
  sessionId: string
  identity: { source: TerminalIdentitySource; runUser: string }
  limits: TerminalLimits
  /** 托管会话承载对象（可选，缺省容忍；容器终端窗口标题依据，PageSpec 4.5） */
  target?: TerminalReadyTarget
}

/** ---- idle_warning 帧 data（v1.2 D-10：空闲临期预告，服务端单向推送、无回执） ---- */

export interface TerminalIdleWarningData {
  remainingSeconds: number
  thresholdSeconds: number
  idleTimeoutSeconds: number
}

/** ---- closed 帧 data（断开通知：reason/closedAt/durationSeconds，api 4.1.2 七原因） ---- */

export interface TerminalClosedData {
  reason: TerminalEndReason
  closedAt: string
  durationSeconds: number
}

/** ---- WS 帧（D-01；单帧 data 解码后 ≤16KB，I-06） ---- */

/** 客户端 → 服务端：input（data=Base64 键入字节）/ resize（cols/rows）——类型集合不增（I-06） */
export type TerminalClientFrame =
  | { type: 'input'; data: string }
  | { type: 'resize'; cols: number; rows: number }

/** 服务端 → 客户端：ready / output（truncated=背压丢弃标记 D-04）/ idle_warning（v1.2）/ closed */
export type TerminalServerFrame =
  | { type: 'ready'; data: TerminalReadyData }
  | { type: 'output'; data: string; truncated?: boolean }
  | { type: 'idle_warning'; data: TerminalIdleWarningData }
  | { type: 'closed'; data: TerminalClosedData }

function isRecord(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null
}

/** 可选字段收窄：缺省容忍（undefined 通过），出现则必须合法（否则整帧判违规） */
function optionalPasteConfirm(v: unknown): TerminalPasteConfirmLimits | undefined {
  if (v === undefined) return undefined
  if (!isRecord(v)) throw new TypeError('pasteConfirm')
  if (typeof v.maxLines !== 'number' || typeof v.maxChars !== 'number') throw new TypeError('pasteConfirm')
  return { maxLines: v.maxLines, maxChars: v.maxChars }
}

function optionalTarget(v: unknown): TerminalReadyTarget | undefined {
  if (v === undefined) return undefined
  if (
    !isRecord(v) ||
    typeof v.kind !== 'string' ||
    typeof v.id !== 'string' ||
    typeof v.name !== 'string' ||
    typeof v.shell !== 'string'
  ) {
    throw new TypeError('target')
  }
  return { kind: v.kind, id: v.id, name: v.name, shell: v.shell }
}

/**
 * 服务端帧解析守卫（I-06 前端镜像）：非法 JSON / 未知帧类型 / 字段残缺 → null（协议违规，
 * 上层按 protocol_error 断开处理）。字段逐项收窄，不信任服务端形状。
 */
export function parseServerFrame(raw: string): TerminalServerFrame | null {
  let parsed: unknown
  try {
    parsed = JSON.parse(raw)
  } catch {
    return null
  }
  if (!isRecord(parsed)) return null
  switch (parsed.type) {
    case 'ready': {
      if (!isRecord(parsed.data)) return null
      const d = parsed.data
      if (
        typeof d.sessionId !== 'string' ||
        !isRecord(d.identity) ||
        !isRecord(d.limits)
      ) {
        return null
      }
      const { identity, limits } = d
      if (
        typeof identity.runUser !== 'string' ||
        !isTerminalIdentitySource(identity.source) ||
        typeof limits.maxConcurrent !== 'number' ||
        typeof limits.idleTimeoutSeconds !== 'number' ||
        typeof limits.hardLimitSeconds !== 'number'
      ) {
        return null
      }
      // v1.2/v1.3 可选字段（idleWarnSeconds/pasteConfirm/target）：出现即校验，畸形帧判违规
      try {
        const idleWarn =
          limits.idleWarnSeconds === undefined
            ? undefined
            : typeof limits.idleWarnSeconds === 'number'
              ? limits.idleWarnSeconds
              : null
        if (idleWarn === null) return null
        const pasteConfirm = optionalPasteConfirm(limits.pasteConfirm)
        const target = optionalTarget(d.target)
        return {
          type: 'ready',
          data: {
            sessionId: d.sessionId,
            identity: { source: identity.source, runUser: identity.runUser },
            limits: {
              maxConcurrent: limits.maxConcurrent,
              idleTimeoutSeconds: limits.idleTimeoutSeconds,
              hardLimitSeconds: limits.hardLimitSeconds,
              ...(idleWarn !== undefined ? { idleWarnSeconds: idleWarn } : {}),
              ...(pasteConfirm !== undefined ? { pasteConfirm } : {})
            },
            ...(target !== undefined ? { target } : {})
          }
        }
      } catch {
        return null
      }
    }
    case 'output': {
      if (typeof parsed.data !== 'string') return null
      return parsed.truncated === true
        ? { type: 'output', data: parsed.data, truncated: true }
        : { type: 'output', data: parsed.data }
    }
    case 'idle_warning': {
      // v1.2 D-10：三字段均 number，缺一判违规（预告丢失不影响断开语义，但不接受残缺帧）
      if (!isRecord(parsed.data)) return null
      const d = parsed.data
      if (
        typeof d.remainingSeconds !== 'number' ||
        typeof d.thresholdSeconds !== 'number' ||
        typeof d.idleTimeoutSeconds !== 'number'
      ) {
        return null
      }
      return {
        type: 'idle_warning',
        data: {
          remainingSeconds: d.remainingSeconds,
          thresholdSeconds: d.thresholdSeconds,
          idleTimeoutSeconds: d.idleTimeoutSeconds
        }
      }
    }
    case 'closed': {
      if (!isRecord(parsed.data)) return null
      const d = parsed.data
      if (
        !isTerminalEndReason(d.reason) ||
        typeof d.closedAt !== 'string' ||
        typeof d.durationSeconds !== 'number'
      ) {
        return null
      }
      return { type: 'closed', data: { reason: d.reason, closedAt: d.closedAt, durationSeconds: d.durationSeconds } }
    }
    default:
      return null
  }
}

/** ---- 输入分片（v1.2 D-11④：超 16KB 的单次输入按 UTF-8 字节分片，修复 v1.0 超限粘贴被断开） ---- */

/** 单帧 data 解码后上限（api 3.4 协议常量 16KB；超过=协议违规断开，前端分片确保不超） */
export const FRAME_DATA_LIMIT = 16 * 1024

/** 单个 Unicode 码点的 UTF-8 字节长度（RFC 3629） */
function utf8ByteLength(cp: number): number {
  if (cp < 0x80) return 1
  if (cp < 0x800) return 2
  if (cp < 0x10000) return 3
  return 4
}

/**
 * 把一次 onData 产出按 UTF-8 字节上限切片：每片编码后 ≤limit、不在多字节字符中间截断、
 * 保持顺序（D-11④）。空串产出空数组（不发帧）；limit ≥ 4 时任何单码点均可容纳。
 */
export function splitUtf8Input(text: string, limit: number = FRAME_DATA_LIMIT): string[] {
  if (text === '') return []
  const chunks: string[] = []
  let current = ''
  let currentBytes = 0
  for (const ch of text) {
    const cp = ch.codePointAt(0) ?? 0
    const size = utf8ByteLength(cp)
    if (currentBytes + size > limit && current !== '') {
      chunks.push(current)
      current = ''
      currentBytes = 0
    }
    current += ch
    currentBytes += size
  }
  if (current !== '') chunks.push(current)
  return chunks
}

/** ---- 粘贴确认判定（v1.2 D-11②：拦截→统计→任一严格大于阈值→确认） ---- */

export interface TerminalPasteMetrics {
  /** 行数（CRLF 归一为 LF 后换行符数+1；空内容为 0） */
  lines: number
  /** 字符数（Unicode 码点数，原始文本） */
  chars: number
}

/** 粘贴文本统计（D-11②：行数按 CRLF 归一；字符数按 Unicode 码点） */
export function pasteMetrics(text: string): TerminalPasteMetrics {
  if (text === '') return { lines: 0, chars: 0 }
  const normalized = text.replace(/\r\n/g, '\n').replace(/\r/g, '\n')
  const lines = (normalized.match(/\n/g) ?? []).length + 1
  const chars = [...text].length
  return { lines, chars }
}

/**
 * 是否需要粘贴确认：行数或字符数任一**严格大于**阈值（等于不触发），且本会话未勾选「不再提示」；
 * 阈值 0 = 该维度不设限；阈值缺省（后端未下发）= 前端不自行推断、不确认（R-14 精神）。
 */
export function needsPasteConfirm(
  metrics: TerminalPasteMetrics,
  limits: TerminalPasteConfirmLimits | null | undefined,
  muted: boolean
): boolean {
  if (muted || limits === null || limits === undefined) return false
  const overLines = limits.maxLines > 0 && metrics.lines > limits.maxLines
  const overChars = limits.maxChars > 0 && metrics.chars > limits.maxChars
  return overLines || overChars
}

/** 确认弹窗正文（PageSpec 4.4：单行超长只显示字符数；多行显示行数+字符数） */
export function pasteConfirmText(metrics: TerminalPasteMetrics): string {
  if (metrics.lines <= 1) {
    return t('即将向终端粘贴 {chars} 个字符的内容。多行文本会被逐行执行，请确认内容无误。', {
      chars: metrics.chars
    })
  }
  return t('即将向终端粘贴 {lines} 行、{chars} 个字符的内容。多行文本会被逐行执行，请确认内容无误。', {
    lines: metrics.lines,
    chars: metrics.chars
  })
}

/** 弹窗内操作方式说明（Gate 1 W-07 裁定：回车不绑定「继续粘贴」，弹窗内写明） */
export function pasteConfirmHint(): string {
  return t('只有点击「继续粘贴」才会粘贴；按 Esc 或关闭此窗口都不会粘贴。')
}

/** ---- 空闲临期预告（v1.2 D-10：预告条本地逐秒倒计时） ---- */

/**
 * 倒计时现值：帧内 remainingSeconds 为初值，之后本地每秒减 1（PageSpec 第 6 节）；
 * 归零后恒 0（呈现层转「即将断开…」）。
 */
export function idleRemainingSeconds(startedAt: number, initialSeconds: number, nowMs: number): number {
  const elapsed = Math.floor(Math.max(0, nowMs - startedAt) / 1000)
  return Math.max(0, initialSeconds - elapsed)
}

/** 剩余时间格式（PageSpec 第 6 节：≥60s「m 分 s 秒」、<60s「s 秒」） */
export function formatIdleRemaining(seconds: number): string {
  const s = Math.max(0, seconds)
  if (s >= 60) {
    const m = Math.floor(s / 60)
    const rest = s % 60
    return rest === 0
      ? t('{minutes} 分', { minutes: m })
      : t('{minutes} 分 {seconds} 秒', { minutes: m, seconds: rest })
  }
  return t('{seconds} 秒', { seconds: s })
}

/** 非激活标签标题后缀（PageSpec 第 6 节：「{m} 分钟后断开」，逐分钟刷新） */
export function idleTabSuffix(remainingSeconds: number): string {
  return t('{minutes} 分钟后断开', {
    minutes: Math.max(1, Math.ceil(remainingSeconds / 60))
  })
}

/** ---- 握手失败详情（尽力而为通道） ---- */

/**
 * 握手拒绝为升级前 HTTP 4xx/5xx + 错误码 JSON（api 3.1）——浏览器 WS API 不透出 HTTP 错误体，
 * 仅 CloseEvent.reason 为服务端可选通道。容忍解析：纯符号串 / JSON 包络 {code,data} 两种形态。
 */
export interface TerminalHandshakeFailure {
  code: string
  data: unknown
}

export function parseHandshakeFailure(reason: string): TerminalHandshakeFailure | null {
  if (reason === '') return null
  const trimmed = reason.trim()
  if (/^(TERM|AUTH)_\d{3}$/.test(trimmed)) return { code: trimmed, data: null }
  try {
    const parsed: unknown = JSON.parse(trimmed)
    if (
      isRecord(parsed) &&
      typeof parsed.code === 'string' &&
      /^(TERM|AUTH)_\d{3}$/.test(parsed.code)
    ) {
      return { code: parsed.code, data: parsed.data ?? null }
    }
  } catch {
    // 非 JSON 形态：无法识别
  }
  return null
}

/** 握手失败 toast 文案（PageSpec 第 1/5 节逐字；TERM_007 走对话框 NAlert 非 toast） */
export function terminalErrorText(code: string, data: unknown): string {
  if (code === 'TERM_001') {
    if (isRecord(data) && typeof data.limit === 'number' && typeof data.current === 'number') {
      return t('已达并发上限（{current}/{limit}），请先关闭其他终端会话', {
        current: data.current,
        limit: data.limit
      })
    }
    return t('已达并发上限，请先关闭其他终端会话')
  }
  switch (code) {
    case 'TERM_002':
      return t('指定的系统用户不存在')
    case 'TERM_003':
      return t('指定的系统用户无可登录 shell')
    case 'TERM_004':
      return t('终端进程创建失败，请稍后重试')
    case 'TERM_005':
      return t('参数校验失败：请检查身份来源与系统用户选择')
    case 'TERM_006':
      return t('审计服务暂不可用，会话未建立')
    case 'AUTH_003':
      return t('终端连接被拒绝：非同源请求')
    case 'AUTH_008':
      return t('权限不足：只读角色禁止使用 Web 终端')
    default:
      return t('终端连接失败：连接被拒绝或网络不可达')
  }
}

/** TERM_007 候选清单失败文案（对话框 NAlert + 重试；不显示虚构数据，api 3.4） */
export function term007Text(): string {
  return t('系统用户列表读取失败，无法提供候选清单')
}
