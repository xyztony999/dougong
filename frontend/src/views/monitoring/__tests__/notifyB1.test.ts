/**
 * v0.8.1 B1 监控增量源码断言（PageSpec admin monitoring v1.5 6.1.2 / 6.1.3 / Card C-1 / 6.2 / 6.3）：
 * 沿本项目源码断言先例——逐环断言「触发 → 弹层 → Action → 端点」在代码里真实连通：
 *   ① api 层：新增 10 个端点路径与写接口 POST
 *   ② 概览页：页头「通知渠道」「发送记录」入口 → 两个独立 Drawer；发送测试后重拉记录
 *   ③ 通知渠道 Drawer：机密只写不回显、按类型字段组、MON_009/010/011 与 AUTH_012 分流、确认框文案、只读负空间
 *   ④ 发送记录 Drawer：只读台账（无操作列）、筛选与分页、空态与保留期脚注
 *   ⑤ TOP 进程：优先级列 + 行内「调整优先级」→ Modal → processPriority；MON_012/013 处置
 *   ⑥ 历史趋势：长窗口 / 自定义范围预检 / 设备下拉 / 落库起点与步长文案 / 历史保留设置 Modal
 * 后端并行开发中，本文件不读后端源码（跨层对齐归集成阶段）。
 */
import { describe, expect, it } from 'vitest'
import apiSource from '@/api/monitoring.ts?raw'
import storeSource from '@/stores/monitoring.ts?raw'
import indexSource from '../index.vue?raw'
import historySource from '../history/index.vue?raw'
import channelSource from '../components/NotifyChannelDrawer.vue?raw'
import logSource from '../components/NotifyLogDrawer.vue?raw'
import processesSource from '../components/ProcessesCard.vue?raw'
import prioritySource from '../components/ProcessPriorityModal.vue?raw'
import retentionSource from '../components/HistoryRetentionModal.vue?raw'

const EMOJI = /[\u{1F300}-\u{1FAFF}]/u

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

describe('① api 层：新增端点与写接口方法', () => {
  it('进程优先级 / 历史保留 / 通知渠道六接口 / 发送记录', () => {
    expect(apiSource).toContain("'/monitoring/process/priority'")
    expect(apiSource).toContain("'/monitoring/history/retention'")
    expect(apiSource).toContain("'/monitoring/history/retention-update'")
    expect(apiSource).toContain("'/monitoring/notify-channel/list'")
    expect(apiSource).toContain("'/monitoring/notify-channel/detail'")
    expect(apiSource).toContain("'/monitoring/notify-channel/create'")
    expect(apiSource).toContain("'/monitoring/notify-channel/update'")
    expect(apiSource).toContain("'/monitoring/notify-channel/delete'")
    expect(apiSource).toContain("'/monitoring/notify-channel/test'")
    expect(apiSource).toContain("'/monitoring/notify-log/list'")
    // 写接口带 POST（CSRF 由 http 层注入）；读接口不带
    const fnBody = (fn: string): string => {
      const start = apiSource.indexOf(`export function ${fn}(`)
      expect(start, fn).toBeGreaterThan(-1)
      return apiSource.slice(start, apiSource.indexOf('\n}', start))
    }
    for (const fn of ['processPriority', 'historyRetentionUpdate', 'notifyChannelCreate', 'notifyChannelUpdate', 'notifyChannelDelete', 'notifyChannelTest']) {
      expect(fnBody(fn), fn).toContain("method: 'POST'")
    }
    for (const fn of ['historyRetention', 'notifyChannelList', 'notifyChannelDetail', 'notifyLogList']) {
      expect(fnBody(fn), fn).not.toContain("method: 'POST'")
    }
  })

  it('metricsHistory：scope 仅 cpu、device 仅 disk / network、from / to 仅 last_custom 携带', () => {
    expect(apiSource).toContain("scope: q.dimension === 'cpu' ? q.scope : undefined")
    expect(apiSource).toContain("(q.dimension === 'disk' || q.dimension === 'network') ? q.device : undefined")
    expect(apiSource).toContain("from: q.window === 'last_custom' ? q.from : undefined")
    expect(apiSource).toContain("to: q.window === 'last_custom' ? q.to : undefined")
  })
})

describe('② 概览页：页头入口与两个独立 Drawer', () => {
  it('「通知渠道」「发送记录」文字按钮 → Drawer；发送测试后重拉记录', () => {
    const t = templateOf(indexSource)
    expect(t).toContain(`@click="channelsOpen = true">{{ t('通知渠道') }}`)
    expect(t).toContain(`@click="logsOpen = true">{{ t('发送记录') }}`)
    expect(t).toContain('<NotifyChannelDrawer v-model:show="channelsOpen" @tested="logDrawer?.reload()" />')
    expect(t).toContain('<NotifyLogDrawer ref="logDrawer" v-model:show="logsOpen" />')
  })

  it('v0.8.0 补登项保持：告警横幅 / 规则入口 / 5s 轮询清理', () => {
    expect(indexSource).toContain(":title=\"t('有告警')\"")
    expect(indexSource).toContain('listAlerts')
    expect(indexSource).toContain('告警规则')
    expect(indexSource).toContain('clearInterval(alertTimer)')
    expect(templateOf(indexSource)).not.toMatch(EMOJI)
  })
})

describe('③ 通知渠道 Drawer（6.1.2）', () => {
  const t = templateOf(channelSource)

  it('机密只写不回显：编辑态占位「已设置，留空则不修改」；机密输入框 password；类型编辑态只读', () => {
    expect(channelSource).toContain("t('已设置，留空则不修改')")
    expect(channelSource).toContain("notifySecretAnyFilled(secret, form.type) ? { secret } : {}")
    expect(channelSource).toContain('notifySecretIncompleteProblem(secret, form.type)')
    expect(channelSource).toContain('notifySecretRequiredProblem(secret, form.type)')
    expect(channelSource).toContain('notifySecretHttpsProblem(secret, form.type)')
    expect(t).toContain(':disabled="isEditing || saving"')
    expect(t).toContain('type="password"')
    expect(t).toContain('show-password-on="click"')
    expect(t).toContain(':max="NOTIFY_RECIPIENTS_MAX"')
    expect(t).toContain(':maxlength="NOTIFY_NAME_MAX"')
    expect(t).toContain(':disabled="items.length >= NOTIFY_CHANNEL_MAX"')
  })

  it('按类型字段组：smtp / webhook / 机器人预设 / telegram 的字段显隐', () => {
    expect(channelSource).toContain("const isSmtp = computed(() => form.type === 'smtp')")
    expect(channelSource).toContain("const isWebhook = computed(() => form.type === 'webhook')")
    expect(channelSource).toContain("form.type === 'wecom' || form.type === 'dingtalk' || form.type === 'feishu'")
    expect(channelSource).toContain("const isTelegram = computed(() => form.type === 'telegram')")
    expect(t).toContain('v-else-if="isWebhook"')
    expect(t).toContain('v-else-if="isBot"')
    expect(t).toContain('v-else-if="isTelegram"')
    expect(t).toContain(`t('告警解除时发送恢复通知')`)
    expect(t).toContain(`t('绑定规则')`)
    expect(t).toContain(`:placeholder="t('全部规则')"`)
  })

  it('确认框文案与成功 / 失败提示逐字', () => {
    expect(channelSource).toContain("t('停用后该渠道不再接收告警通知。确认停用？')")
    expect(channelSource).toContain("t('向该渠道发送一条测试消息？')")
    expect(channelSource).toContain("t('删除后该渠道不再接收通知，已有发送记录保留。确认删除？')")
    expect(channelSource).toContain("t('测试消息已发送（{durationMs} ms）'")
    expect(channelSource).toContain("t('测试消息发送失败：{error}'")
    expect(channelSource).toContain("t('通知渠道已创建')")
    expect(channelSource).toContain("t('通知渠道已保存')")
    // 停用走整行字段提交、不带 secret（机密保持原密文）
    const setEnabledBody = channelSource
      .slice(channelSource.indexOf('async function setEnabled('), channelSource.indexOf('function renderSwitch('))
      .replace(/\/\/.*$/gm, '')
    for (const piece of ['await notifyChannelUpdate({', 'channelId: row.id,', 'name: row.name,', 'enabled,', 'ruleIds: row.ruleIds ?? [],', 'notifyRecover: row.notifyRecover,', 'config: row.config']) {
      expect(setEnabledBody).toContain(piece)
    }
    expect(setEnabledBody).not.toContain('secret')
    expect(channelSource).toContain("emit('tested')")
  })

  it('错误处置：MON_009 → 回清单重拉；MON_010 → warning；MON_011 → 名称字段错误；AUTH_012 → 逐字段', () => {
    expect(channelSource).toContain("err.is('MON_009')")
    expect(channelSource).toContain("err.is('MON_010')")
    expect(channelSource).toContain("err.is('MON_011')")
    expect(channelSource).toContain("err.is('AUTH_012')")
    expect(channelSource).toContain("name: t('名称已存在')")
    expect(channelSource).toContain('isFieldErrorList(fields)')
    expect(channelSource).toContain("t('地址必须以 https 开头')")
    expect(channelSource).toContain('isHttpsUrl(form.webhookUrl)')
  })

  it('只读负空间：无「新建渠道」、状态仅 Tag、无操作列；不用原生 alert / confirm，不提供「不再询问」', () => {
    expect(t).toContain('v-if="authStore.isAdmin"')
    expect(channelSource).toContain('if (authStore.isAdmin) {\n    cols.push({\n      title: t(\'状态\')')
    expect(channelSource).toContain("cols.push({\n      title: t('操作')")
    expect(channelSource).toContain('if (!authStore.isAdmin) return')
    expect(channelSource).toContain("t('当前是只读账号，可以查看通知渠道，不能修改。')")
    expect(channelSource).not.toContain('window.alert')
    expect(channelSource).not.toContain('window.confirm')
    expect(channelSource).not.toContain('不再询问')
    expect(t).not.toMatch(EMOJI)
  })
})

describe('④ 发送记录 Drawer（6.1.3）', () => {
  const t = templateOf(logSource)

  it('只读台账：无操作列；筛选四项 + 刷新 + 分页；空态与保留期脚注', () => {
    expect(logSource).not.toContain("title: t('操作')")
    expect(logSource).toContain("title: t('时间')")
    expect(logSource).toContain("title: t('事件')")
    expect(logSource).toContain("title: t('渠道')")
    expect(logSource).toContain("title: t('规则', undefined, 'column')")
    expect(logSource).toContain("title: t('尝试')")
    expect(logSource).toContain("title: t('HTTP 状态')")
    expect(logSource).toContain("title: t('耗时')")
    expect(t).toContain('remote')
    expect(t).toContain(':pagination="pagination"')
    expect(t).toContain(`t('暂无发送记录')`)
    expect(t).toContain(`t('记录保留 30 天，到期自动清理')`)
    expect(logSource).toContain('const DEFAULT_PAGE_SIZE = 20')
    // 查询参数与 list query 一一对应
    for (const k of ['channelId', 'status', 'kind', 'from', 'to', 'page', 'pageSize']) {
      expect(logSource).toContain(`${k}: `)
    }
  })

  it('列呈现：测试事件规则列「—」；HTTP 状态 null →「—」；已删渠道标注', () => {
    expect(logSource).toContain("row.kind === 'test' ? '—' : (row.ruleLabel ?? '—')")
    expect(logSource).toContain("row.httpStatus === null ? '—' : String(row.httpStatus)")
    expect(logSource).toContain("t('渠道已删')")
    expect(logSource).toContain('formatDurationMs(row.durationMs)')
    // Drawer 未打开时 reload 不发请求
    expect(logSource).toContain('if (!show.value || loading.value) return')
  })
})

describe('⑤ TOP 进程：优先级列与「调整优先级」Modal（Card C / C-1）', () => {
  it('优先级列（null → —）；行内入口受 canSetPriority / canKill 驱动；Modal 仅 admin 挂载', () => {
    expect(processesSource).toContain("title: t('优先级')")
    expect(processesSource).toContain("key: 'nice'")
    expect(processesSource).toContain("row.nice === null || row.nice === undefined ? '—' : String(row.nice)")
    expect(processesSource).toContain('...(canAdjustPriority(row)')
    expect(processesSource).toContain('...(canKillProcess(row)')
    expect(processesSource).toContain("t('调整优先级')")
    expect(processesSource).toContain('<process-priority-modal')
    expect(processesSource).toContain('v-if="authStore.isAdmin"')
    // v0.8.0 结束 / 强制结束保持（补登项以 v0.8.0 实现为准）
    expect(processesSource).toContain("onSignal(row, 'term')")
    expect(processesSource).toContain("onSignal(row, 'kill')")
  })

  it('Modal：范围 -20~19、保存门控、成功 / 失败提示、MON_012 关闭并重拉快照', () => {
    const t = templateOf(prioritySource)
    expect(prioritySource).toContain('style="width: 480px"')
    expect(prioritySource).toContain('processPriority({ pid: props.pid, nice: value })')
    expect(prioritySource).toContain(':min="NICE_MIN"')
    expect(prioritySource).toContain(':max="NICE_MAX"')
    expect(prioritySource).toContain(':precision="0"')
    expect(t).toContain(':disabled="!canSave || saving"')
    expect(prioritySource).toContain('prioritySuccessText(props.name, res.niceBefore, value)')
    expect(prioritySource).toContain("err.is('MON_012')")
    expect(prioritySource).toContain('store.refreshSnapshot()')
    expect(prioritySource).toContain("err.is('MON_013')")
    expect(prioritySource).toContain('priorityFailedText(monitorErrorReason(err.data))')
    expect(prioritySource).toContain(`t('调整优先级 — {name}（PID {pid}）'`)
    expect(t).not.toMatch(EMOJI)
  })
})

describe('⑥ 历史趋势：长窗口 / 自定义范围 / 设备 / 文案 / 历史保留设置', () => {
  const t = templateOf(historySource)

  it('进入页面拉取一次 history/retention；自定义范围经预检；设备下拉清单为空禁用并提示', () => {
    expect(historySource).toContain('void store.loadRetention()')
    expect(historySource).toContain('checkCustomRange(v, store.retention?.retentionDays)')
    expect(historySource).toContain('store.setTrendRange(check.from, check.to)')
    expect(historySource).toContain('store.setTrendDevice(v ?? null)')
    expect(t).toContain('v-if="isCustom"')
    expect(t).toContain('type="datetimerange"')
    expect(t).toContain('v-if="isDeviceDimension"')
    expect(t).toContain(':disabled="deviceList.length === 0"')
    expect(t).toContain(`t('暂无可选设备')`)
    expect(historySource).toContain("store.trendParams.dimension === 'disk' ? devices.disk : devices.net")
  })

  it('文案：数据起点 / 落库起点 / 降采样步长 / 空态；旧「重启后清零」口径移除', () => {
    expect(historySource).toContain(`t('数据自 {time} 起'`)
    expect(historySource).toContain('dataStartHintText(')
    expect(historySource).toContain('trendWindowStartMs(')
    expect(historySource).toContain('stepIntervalText(store.trendData?.step)')
    expect(historySource).toContain(`t('所选时间范围内没有监控数据')`)
    expect(historySource).not.toContain('重启后历史清零')
    expect(historySource).not.toContain('重启后暂无历史数据')
  })

  it('「历史保留设置」入口 → Modal → historyRetentionUpdate；调小提示；readonly 无输入与保存', () => {
    expect(t).toContain(`{{ t('历史保留设置') }}`)
    expect(t).toContain('<HistoryRetentionModal v-model:show="retentionOpen" @saved="store.loadTrend()" />')
    expect(retentionSource).toContain('historyRetentionUpdate({ retentionDays: next })')
    expect(retentionSource).toContain(`t('历史保留天数已设为 {n} 天'`)
    expect(retentionSource).toContain('retentionShrinkWarning(days.value, currentDays.value)')
    expect(retentionSource).toContain('retentionCleanupError(store.retention?.lastCleanupInfo)')
    expect(retentionSource).toContain(`t('暂无记录')`)
    expect(retentionSource).toContain(`t('尚未清理')`)
    expect(retentionSource).toContain(`t('估算值')`)
    expect(retentionSource).toContain(':min="HISTORY_RETENTION_MIN"')
    expect(retentionSource).toContain(':max="HISTORY_RETENTION_MAX"')
    const rt = templateOf(retentionSource)
    expect(rt).toContain('<template v-if="authStore.isAdmin">')
    expect(rt).toContain('<n-button v-if="authStore.isAdmin" type="primary" :disabled="!canSave"')
  })

  it('store：切到自定义未选全不发请求；非法范围不写入', () => {
    expect(storeSource).toContain("if (w === 'last_custom' && (trendParams.value.from === undefined || trendParams.value.to === undefined)) return")
    expect(storeSource).toContain('function setTrendRange(from: string | undefined, to: string | undefined): boolean')
    expect(storeSource).toContain('function setTrendDevice(device: string | null): void')
    expect(storeSource).toContain('async function loadRetention(): Promise<void>')
  })
})
