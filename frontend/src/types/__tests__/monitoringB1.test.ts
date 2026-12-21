/**
 * v0.8.1 B1 监控纯函数测试（api-monitoring.md v1.5 / PageSpec admin monitoring v1.5）：
 * 进程优先级（Card C-1）、历史落库与长窗口（6.2 / 6.3：自定义范围预检、保留天数、落库起点文案）、
 * 通知渠道机密矩阵（6.1.2 / I-19）、告警规则显示名，以及新增字典与错误码文案的 i18n。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import {
  ALERT_EVENT_KIND,
  METRIC_WINDOW,
  NOTIFY_CHANNEL_TYPE,
  NOTIFY_EVENT_KIND,
  NOTIFY_SEND_STATUS,
  PANEL_UPDATE_STATE,
  PROCESS_SIGNAL
} from '@/types/enums'
import {
  CUSTOM_SPAN_MAX_DAYS,
  HISTORY_RETENTION_DEFAULT,
  HISTORY_RETENTION_MAX,
  HISTORY_RETENTION_MIN,
  MON_ERROR_TEXT,
  NICE_MAX,
  NICE_MIN,
  NOTIFY_CHANNEL_MAX,
  NOTIFY_RECIPIENTS_MAX,
  NOTIFY_SECRET_FIELDS,
  alertRuleLabel,
  alertThresholdText,
  canAdjustPriority,
  canKillProcess,
  checkCustomRange,
  customSpanMaxDays,
  dataStartHintText,
  headersToRows,
  isHttpsUrl,
  monitorErrorReason,
  niceInRange,
  notifySecretAnyFilled,
  notifySecretHttpsProblem,
  notifySecretIncompleteProblem,
  notifySecretRequiredProblem,
  priorityFailedText,
  prioritySuccessText,
  retentionCleanupError,
  retentionDaysValid,
  retentionShrinkWarning,
  rowsToHeaders,
  stepIntervalText,
  trendWindowStartMs
} from '@/types/monitoring'
import type { ProcessItem } from '@/types/monitoring'

const MINUTE = 60_000
const HOUR = 3_600_000
const DAY = 86_400_000
/** 固定「现在」：2026-12-21 00:00 UTC（断言不依赖运行时刻） */
const NOW = Date.UTC(2026, 11, 21)
const iso = (ms: number): string => new Date(ms).toISOString()
const identity = (s: string): string => s

afterEach(() => {
  resetLang()
})

describe('进程优先级（Card C-1，api D-14）', () => {
  it('nice 取值范围常量与 niceInRange：-20~19 整数', () => {
    expect([NICE_MIN, NICE_MAX]).toEqual([-20, 19])
    for (const v of [-20, 0, 19]) expect(niceInRange(v)).toBe(true)
    for (const v of [-21, 20, 1.5, Number.NaN, null, undefined]) {
      expect(niceInRange(v)).toBe(false)
    }
  })

  it('成功提示：有调整前值 →「从 X 调整为 Y」；niceBefore 为 null →「调整为 Y」', () => {
    expect(prioritySuccessText('nginx', 5, 10)).toBe('已把 nginx 的 nice 值从 5 调整为 10')
    expect(prioritySuccessText('nginx', null, 10)).toBe('已把 nginx 的 nice 值调整为 10')
    expect(prioritySuccessText('nginx', undefined, -5)).toBe('已把 nginx 的 nice 值调整为 -5')
  })

  it('MON_013 文案：有 reason 附原因；缺失退固定文案', () => {
    expect(priorityFailedText('permission denied')).toBe('优先级调整失败：permission denied')
    expect(priorityFailedText(null)).toBe(MON_ERROR_TEXT['MON_013'])
    expect(priorityFailedText('')).toBe(MON_ERROR_TEXT['MON_013'])
    expect(monitorErrorReason({ reason: 'x' })).toBe('x')
    expect(monitorErrorReason({ reason: '' })).toBeNull()
    expect(monitorErrorReason(null)).toBeNull()
  })

  it('行级入口开关：canSetPriority / canKill 缺失按可操作（v1.5 前后端行为不变），显式 false 才隐藏', () => {
    const legacy = { pid: 10, name: 'a', cpuPercent: 1, memBytes: 1 } as ProcessItem
    expect(canAdjustPriority(legacy)).toBe(true)
    expect(canKillProcess(legacy)).toBe(true)
    const own = { ...legacy, canSetPriority: false, canKill: false } as ProcessItem
    expect(canAdjustPriority(own)).toBe(false)
    expect(canKillProcess(own)).toBe(false)
    expect(canAdjustPriority({ ...legacy, canSetPriority: true } as ProcessItem)).toBe(true)
  })
})

describe('历史落库与长窗口（PageSpec 6.2 / 6.3，api D-11~D-13）', () => {
  it('保留天数：常量与合法判定（7~365 整数）', () => {
    expect([HISTORY_RETENTION_MIN, HISTORY_RETENTION_MAX, HISTORY_RETENTION_DEFAULT, CUSTOM_SPAN_MAX_DAYS]).toEqual([
      7, 365, 30, 365
    ])
    expect(retentionDaysValid(7)).toBe(true)
    expect(retentionDaysValid(365)).toBe(true)
    for (const v of [6, 366, 7.5, null, undefined]) expect(retentionDaysValid(v)).toBe(false)
  })

  it('自定义范围跨度上限 = min(保留天数, 365)；保留天数未取到按默认 30', () => {
    expect(customSpanMaxDays(30)).toBe(30)
    expect(customSpanMaxDays(400)).toBe(365)
    expect(customSpanMaxDays(null)).toBe(HISTORY_RETENTION_DEFAULT)
    expect(customSpanMaxDays(3)).toBe(HISTORY_RETENTION_DEFAULT)
  })

  it('checkCustomRange：未选全 / 起止倒置 / 跨度超限 → 不通过并给原因（不发请求）', () => {
    expect(checkCustomRange(null, 30)).toEqual({
      ok: false,
      from: undefined,
      to: undefined,
      problem: '请选择起止时间'
    })
    expect(checkCustomRange([NOW, NOW], 30).problem).toBe('开始时间须早于结束时间')
    expect(checkCustomRange([NOW, NOW - MINUTE], 30).problem).toBe('开始时间须早于结束时间')
    // 恰好 30 天通过；多 1 毫秒即超限
    expect(checkCustomRange([NOW - 30 * DAY, NOW], 30).ok).toBe(true)
    expect(checkCustomRange([NOW - 30 * DAY - 1, NOW], 30).problem).toBe('时间跨度不能超过 30 天')
    expect(checkCustomRange([NOW - 365 * DAY - 1, NOW], 400).problem).toBe('时间跨度不能超过 365 天')
  })

  it('checkCustomRange 通过时输出 ISO-8601 UTC 起止', () => {
    const check = checkCustomRange([NOW - HOUR, NOW], undefined)
    expect(check).toEqual({ ok: true, from: iso(NOW - HOUR), to: iso(NOW), problem: null })
  })

  it('调小保留天数的预告写明将删除的最早日期（今天 − 新天数）；调大 / 未变 / 非法 → null', () => {
    const now = new Date(2026, 11, 21, 10, 30)
    expect(retentionShrinkWarning(7, 30, now)).toBe(
      '保存后，2026-12-14 之前的历史数据会在下一次每日清理时删除，删除后无法恢复。'
    )
    expect(retentionShrinkWarning(30, 30, now)).toBeNull()
    expect(retentionShrinkWarning(60, 30, now)).toBeNull()
    expect(retentionShrinkWarning(null, 30, now)).toBeNull()
    expect(retentionShrinkWarning(7, null, now)).toBeNull()
  })

  it('上次清理失败原因 / 降采样步长文案', () => {
    expect(retentionCleanupError({ deletedRows: 3, error: 'disk full' })).toBe('上次清理失败：disk full')
    expect(retentionCleanupError({ deletedRows: 3 })).toBeNull()
    expect(retentionCleanupError(null)).toBeNull()
    expect(retentionCleanupError(undefined)).toBeNull()
    expect(stepIntervalText(3600)).toBe('每点间隔 1 小时')
    expect(stepIntervalText(21600)).toBe('每点间隔 6 小时')
    expect(stepIntervalText(300)).toBe('每点间隔 5 分钟')
    expect(stepIntervalText(45)).toBe('每点间隔 45 秒')
    expect(stepIntervalText(0)).toBeNull()
    expect(stepIntervalText(null)).toBeNull()
  })

  it('时间窗口起点：固定窗口按长度回推，自定义取 from，缺失 → null', () => {
    expect(trendWindowStartMs('last_1h', undefined, NOW)).toBe(NOW - HOUR)
    expect(trendWindowStartMs('last_24h', undefined, NOW)).toBe(NOW - DAY)
    expect(trendWindowStartMs('last_7d', undefined, NOW)).toBe(NOW - 7 * DAY)
    expect(trendWindowStartMs('last_30d', undefined, NOW)).toBe(NOW - 30 * DAY)
    expect(trendWindowStartMs('last_custom', iso(NOW - 2 * DAY))).toBe(NOW - 2 * DAY)
    expect(trendWindowStartMs('last_custom', undefined)).toBeNull()
    expect(trendWindowStartMs('last_custom', 'not-a-date')).toBeNull()
  })

  it('落库起点文案：窗口起点早于落库起点才提示（含保留天数）；窗口完整覆盖 / 无落库起点 → null', () => {
    const dataStart = iso(NOW - 3 * DAY)
    expect(dataStartHintText(dataStart, NOW - 7 * DAY, 30, identity)).toBe(
      '更早的历史没有记录（记录自 ' + dataStart + ' 起，保留 30 天）'
    )
    // 窗口起点不早于落库起点：窗口内历史完整
    expect(dataStartHintText(dataStart, NOW - DAY, 30, identity)).toBeNull()
    expect(dataStartHintText(dataStart, Date.parse(dataStart), 30, identity)).toBeNull()
    expect(dataStartHintText(null, NOW - 7 * DAY, 30, identity)).toBeNull()
    expect(dataStartHintText('', NOW - 7 * DAY, 30, identity)).toBeNull()
    expect(dataStartHintText(dataStart, null, 30, identity)).toBeNull()
    // 保留天数未取到 → 默认 30
    expect(dataStartHintText(dataStart, NOW - 7 * DAY, undefined, identity)).toContain('保留 30 天')
    expect(dataStartHintText(dataStart, NOW - 7 * DAY, 90, identity)).toContain('保留 90 天')
  })
})

describe('通知渠道机密矩阵（PageSpec 6.1.2，api 4.5.1 字段矩阵 / I-19）', () => {
  it('常量与机密字段矩阵：上限 10 条、收件人 ≤20；机器人地址类字段须 https', () => {
    expect(NOTIFY_CHANNEL_MAX).toBe(10)
    expect(NOTIFY_RECIPIENTS_MAX).toBe(20)
    expect(NOTIFY_SECRET_FIELDS.smtp).toEqual([{ key: 'password', required: true, https: false }])
    expect(NOTIFY_SECRET_FIELDS.webhook).toEqual([{ key: 'headers', required: false, https: false }])
    expect(NOTIFY_SECRET_FIELDS.wecom).toEqual([{ key: 'webhookUrl', required: true, https: true }])
    expect(NOTIFY_SECRET_FIELDS.dingtalk).toEqual([
      { key: 'webhookUrl', required: true, https: true },
      { key: 'signSecret', required: false, https: false }
    ])
    expect(NOTIFY_SECRET_FIELDS.feishu).toEqual(NOTIFY_SECRET_FIELDS.dingtalk)
    expect(NOTIFY_SECRET_FIELDS.telegram).toEqual([{ key: 'botToken', required: true, https: false }])
  })

  it('新建渠道：必填机密须齐全', () => {
    const problem = '请填写该渠道类型的全部必填机密字段'
    expect(notifySecretRequiredProblem({ password: '' }, 'smtp')).toBe(problem)
    expect(notifySecretRequiredProblem({ password: 'p' }, 'smtp')).toBeNull()
    // 只填签名密钥、Webhook 地址缺失 → 不通过
    expect(notifySecretRequiredProblem({ webhookUrl: '', signSecret: 's' }, 'dingtalk')).toBe(problem)
    expect(notifySecretRequiredProblem(null, 'telegram')).toBe(problem)
  })

  it('编辑渠道：全部留空 = 不带 secret（null）；填写任一须把必填项填全', () => {
    expect(notifySecretIncompleteProblem({ password: '' }, 'smtp')).toBeNull()
    expect(notifySecretIncompleteProblem(null, 'smtp')).toBeNull()
    expect(notifySecretIncompleteProblem({ webhookUrl: '', signSecret: '' }, 'feishu')).toBeNull()
    // 只填签名密钥会丢失原 Webhook 地址——须提示填全
    expect(notifySecretIncompleteProblem({ webhookUrl: '', signSecret: 's' }, 'feishu')).toBe(
      '请填写该渠道类型的全部必填机密字段'
    )
    expect(notifySecretIncompleteProblem({ webhookUrl: 'https://example.com/hook', signSecret: '' }, 'feishu')).toBeNull()
  })

  it('notifySecretAnyFilled：字符串字段非空或 headers 对象非空即视为填写', () => {
    expect(notifySecretAnyFilled({ password: '  ' }, 'smtp')).toBe(false)
    expect(notifySecretAnyFilled({ password: 'x' }, 'smtp')).toBe(true)
    expect(notifySecretAnyFilled({ headers: {} }, 'webhook')).toBe(false)
    expect(notifySecretAnyFilled({ headers: { Authorization: 'Bearer x' } }, 'webhook')).toBe(true)
  })

  it('地址类机密须 https：首个不以 https:// 开头的字段名；空值不校验', () => {
    expect(notifySecretHttpsProblem({ webhookUrl: 'http://example.com/hook' }, 'wecom')).toBe('webhookUrl')
    expect(notifySecretHttpsProblem({ webhookUrl: 'https://example.com/hook' }, 'wecom')).toBeNull()
    expect(notifySecretHttpsProblem({ webhookUrl: '' }, 'wecom')).toBeNull()
    expect(notifySecretHttpsProblem(null, 'dingtalk')).toBeNull()
    expect(isHttpsUrl('https://example.com/a')).toBe(true)
    expect(isHttpsUrl('HTTPS://example.com/a')).toBe(true)
    expect(isHttpsUrl('http://example.com/a')).toBe(false)
    expect(isHttpsUrl('example.com')).toBe(false)
    expect(isHttpsUrl(null)).toBe(false)
  })

  it('请求头键值对行 ↔ headers 对象：空键行忽略、键去首尾空白、值原样保留', () => {
    expect(
      rowsToHeaders([
        { key: ' Authorization ', value: 'Bearer x' },
        { key: '   ', value: 'ignored' }
      ])
    ).toEqual({ Authorization: 'Bearer x' })
    expect(headersToRows({ a: '1', b: '2' })).toEqual([
      { key: 'a', value: '1' },
      { key: 'b', value: '2' }
    ])
    expect(headersToRows(null)).toEqual([])
    expect(headersToRows(undefined)).toEqual([])
  })
})

describe('告警规则显示名（通知渠道「绑定规则」下拉 / 清单 Tag）', () => {
  it('百分比指标阈值带 %，负载取原值；格式「指标 · 阈值 · 持续分钟 · #编号」', () => {
    expect(alertThresholdText({ metric: 'cpu', threshold: 90 })).toBe('90%')
    expect(alertThresholdText({ metric: 'load', threshold: 2.5 })).toBe('2.5')
    expect(alertRuleLabel({ id: 3, metric: 'cpu', threshold: 90, durationMinutes: 5 })).toBe(
      'CPU 使用率 · 90% · 5 分钟 · #3'
    )
    expect(alertRuleLabel({ id: 7, metric: 'load', threshold: 2.5, durationMinutes: 3 })).toBe(
      '1 分钟负载 · 2.5 · 3 分钟 · #7'
    )
  })
})

describe('v1.5 新增字典与错误码文案 i18n（zh-CN 原样 / en-US 切语言）', () => {
  it('metric_window 五值：长窗口两值与「自定义」窗口语境', () => {
    expect(Object.keys(METRIC_WINDOW)).toEqual([
      'last_1h',
      'last_24h',
      'last_7d',
      'last_30d',
      'last_custom'
    ])
    expect(METRIC_WINDOW.last_7d.label).toBe('近 7 天')
    expect(METRIC_WINDOW.last_30d.label).toBe('近 30 天')
    expect(METRIC_WINDOW.last_custom.label).toBe('自定义')
    setLang('en-US')
    expect(METRIC_WINDOW.last_7d.label).toBe('Last 7 days')
    expect(METRIC_WINDOW.last_30d.label).toBe('Last 30 days')
    // 概览页「自定义」=Customize，窗口语境 =Custom
    expect(METRIC_WINDOW.last_custom.label).toBe('Custom')
  })

  it('告警事件 / 进程信号 / 通知渠道 / 发送状态 / 事件种类 / 更新任务状态：标签随语言切换', () => {
    expect(ALERT_EVENT_KIND.close.label).toBe('解除')
    expect(PROCESS_SIGNAL.term.label).toBe('温和结束')
    expect(PROCESS_SIGNAL.kill.label).toBe('强制结束')
    expect(NOTIFY_CHANNEL_TYPE.wecom.label).toBe('企业微信')
    expect(NOTIFY_CHANNEL_TYPE.feishu.label).toBe('飞书')
    expect(NOTIFY_SEND_STATUS.failure.tag).toBe('error')
    expect(Object.values(NOTIFY_EVENT_KIND).map((i) => i.label)).toEqual(['告警', '恢复', '测试'])
    expect(Object.values(PANEL_UPDATE_STATE).map((i) => i.label)).toEqual([
      '无任务',
      '下载中',
      '校验中',
      '已校验，可安装',
      '安装中',
      '失败'
    ])
    setLang('en-US')
    expect(ALERT_EVENT_KIND.close.label).toBe('Cleared')
    expect(PROCESS_SIGNAL.term.label).toBe('Terminate')
    expect(PROCESS_SIGNAL.kill.label).toBe('Force kill')
    expect(NOTIFY_CHANNEL_TYPE.wecom.label).toBe('WeCom')
    expect(NOTIFY_CHANNEL_TYPE.dingtalk.label).toBe('DingTalk')
    expect(Object.values(NOTIFY_EVENT_KIND).map((i) => i.label)).toEqual(['Alert', 'Recovered', 'Test'])
    expect(PANEL_UPDATE_STATE.ready.label).toBe('Verified, ready to install')
  })

  it('MON_009~013 与纯函数文案取英文', () => {
    expect(MON_ERROR_TEXT['MON_009']).toBe('通知渠道不存在')
    expect(MON_ERROR_TEXT['MON_013']).toBe('优先级调整失败')
    setLang('en-US')
    expect(MON_ERROR_TEXT['MON_009']).toBe('Notification channel not found')
    expect(MON_ERROR_TEXT['MON_010']).toBe('At most 10 notification channels')
    expect(prioritySuccessText('nginx', 5, 10)).toBe('Changed the nice value of nginx from 5 to 10')
    expect(priorityFailedText('x')).toBe('Failed to change priority: x')
    expect(checkCustomRange(null, 30).problem).toBe('Select a start and end time')
    expect(stepIntervalText(300)).toBe('5 min per point')
    expect(dataStartHintText(iso(NOW - DAY), NOW - 2 * DAY, 30, identity)).toBe(
      'No earlier history recorded (records start at ' + iso(NOW - DAY) + ', kept for 30 days)'
    )
    expect(notifySecretRequiredProblem(null, 'smtp')).toBe(
      'Fill in all required secret fields for this channel type'
    )
    expect(alertRuleLabel({ id: 3, metric: 'cpu', threshold: 90, durationMinutes: 5 })).toBe(
      'CPU usage · 90% · 5m · #3'
    )
  })
})
