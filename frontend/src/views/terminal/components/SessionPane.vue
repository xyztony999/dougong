<script setup lang="ts">
/**
 * SessionPane —— 单标签会话面板：AppTerminal 宿主 + closed 帧断开反馈（PageSpec 第 6 节）
 * + v1.2 空闲临期预告条（第 6 节：不写 xterm、不抢占焦点，倒计时归零转「即将断开…」）
 * + v1.2 粘贴大文本确认（4.2 拦截 / 4.4 弹窗：任一阈值严格大于且未静默才弹；
 *   「继续粘贴」唯一触发下发且仅鼠标点击生效——Gate 1 W-07；超 16KB 由 store 分片下发）。
 * 数据/通道归 terminalStore；本组件只做呈现与事件转发（output 直写、input/resize 上抛）。
 * closed 标签保留可查看尾部输出（4.3：关闭为纯前端移除、重连=重走新建流程不继承状态）。
 * 本面板随会话逻辑层被容器内终端窗口复用（PageSpec 4.5）：预告条与粘贴确认逐项相同，不因会话来源分叉。
 */
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import AppTerminal from '@/components/AppTerminal.vue'
import { t } from '@/i18n'
import { useTerminalStore } from '@/stores/terminal'
import { TERMINAL_END_REASON, dictItem } from '@/types/enums'
import type { TerminalEndReason } from '@/types/enums'
import { needsPasteConfirm, pasteConfirmHint, pasteMetrics } from '@/types/terminal'

type AlertType = 'default' | 'info' | 'success' | 'warning' | 'error'

const props = defineProps<{
  tabId: string
  /** 空闲预告剩余秒数（页面逐秒 tick 计算；null=无预告）。0 = 即将断开 */
  idleRemaining: number | null
  /**
   * 呈现形态（PageSpec 4.5 复用约定）：page=终端页标签（默认，现状不变——标签级断开反馈与
   * 操作行在本面板）；window=容器终端窗口宿主（v0.7 docker-mgmt R8）——断开反馈 NAlert 与
   * 「重新连接/重新登录/关闭」操作行由窗口侧按 docker-mgmt PageSpec 5.9 编排（target_gone
   * 细分文案 / 重拉清单 /「重新连接」=重新预检+新会话），面板内只保留 xterm 宿主、空闲预告条
   * 与粘贴确认，会话逻辑（帧解析/状态机/预告/粘贴）零分叉。
   */
  variant?: 'page' | 'window'
}>()

const store = useTerminalStore()
const router = useRouter()
const term = ref<InstanceType<typeof AppTerminal> | null>(null)
const termArea = ref<HTMLDivElement | null>(null)

const tab = computed(() => store.tabs.find((t) => t.id === props.tabId) ?? null)
/** window 形态（容器终端窗口）的断开反馈归窗口编排：面板内不渲染标签级 NAlert 与操作行 */
const isPage = computed(() => props.variant !== 'window')
const endInfo = computed(() => {
  const info = tab.value?.closeInfo
  if (tab.value?.status !== 'closed' || info === null || info === undefined) return null
  return { reason: info.reason as TerminalEndReason, ...dictItem(TERMINAL_END_REASON, info.reason) }
})

/** NTag 语义色 → NAlert 类型（TagType.primary 无 Alert 对应型，降级 info） */
const alertType = computed<AlertType>(() => {
  const tag = endInfo.value?.tag
  if (tag === undefined) return 'default'
  return tag === 'primary' ? 'info' : tag
})

/** 断开反馈按钮分级（第 6 节表）：self_close 仅关闭；idle/hard/network/protocol 重连；panel 失效重登；
 * target_gone（仅容器内终端会话）仅「关闭」——主机终端页不会收到，本映射供复用层兜底 */
const showReconnect = computed(() => {
  const reason = endInfo.value?.reason
  return (
    reason === 'idle_timeout' ||
    reason === 'hard_limit' ||
    reason === 'network_error' ||
    reason === 'protocol_error'
  )
})
const isPanelSessionInvalid = computed(() => endInfo.value?.reason === 'panel_session_invalid')

/** output 帧 + 背压标记直写（D-04：truncated → 终端内黄色提示行） */
function writeOutput(bytes: Uint8Array, truncated: boolean): void {
  if (truncated) {
    term.value?.write(`\r\n\u001b[33m${t('⚠ 输出缓冲溢出，部分历史输出已被丢弃')}\u001b[0m\r\n`)
  }
  term.value?.write(bytes)
}

onMounted(() => {
  store.attachTerminal(props.tabId, writeOutput)
  // 粘贴拦截挂终端容器 paste 事件 capture 阶段（PageSpec 4.2）——先于 xterm 默认粘贴
  termArea.value?.addEventListener('paste', onPasteCapture, true)
  term.value?.fit()
})

onUnmounted(() => {
  termArea.value?.removeEventListener('paste', onPasteCapture, true)
  store.detachTerminal(props.tabId)
})

// 标签激活时重适配（隐藏容器 fit 无效，AppTerminal 已守卫 0 宽高）
watch(
  () => store.activeTabId,
  async (id) => {
    if (id === props.tabId) {
      await nextTick()
      term.value?.fit()
    }
  }
)

// ready 定稿后首次尺寸同步（PTY 初始 80x24 → 容器实际 cols/rows）
watch(
  () => tab.value?.status,
  async (status, prev) => {
    if (status === 'connected' && prev !== 'connected') {
      await nextTick()
      term.value?.fit()
      const dims = term.value?.dims()
      if (dims !== undefined) store.sendResize(props.tabId, dims.cols, dims.rows)
    }
    // 会话断开：粘贴确认弹窗自动关闭、待粘贴内容丢弃（PageSpec 第 2 节纪律）
    if (status === 'closed') {
      pendingPaste.value = null
    }
  }
)

/** ---- 空闲临期预告条（v1.2 D-10；倒计时由页面 tick 驱动，经 props.idleRemaining 传入） ---- */

/** 剩余时间文案（≥60s「m 分 s 秒」、<60s「s 秒」；中文渲染与原 formatIdleRemaining 逐字一致） */
function idleRemainingText(seconds: number): string {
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

const idleText = computed(() => {
  if (props.idleRemaining === null) return ''
  if (props.idleRemaining <= 0) return t('即将断开…')
  return t('因 30 分钟无操作，这个终端将在 {remaining} 后断开。按任意键或点击「继续使用」可继续。', {
    remaining: idleRemainingText(props.idleRemaining)
  })
})

/** 「继续使用」：发一帧 resize（无尺寸变化也发送——服务端视作活跃并清零预告标记，api I-03/I-08）→
 *  预告条随 store 清空隐藏、焦点回到终端（不抢占键盘焦点，PageSpec 第 6 节） */
function keepAlive(): void {
  const dims = term.value?.dims()
  if (dims !== undefined) store.sendResize(props.tabId, dims.cols, dims.rows)
  term.value?.focus()
}

/** ---- 粘贴大文本确认（v1.2 D-11；弹窗仅鼠标点击「继续粘贴」下发——Gate 1 W-07） ---- */

const pendingPaste = ref<string | null>(null)
const pasteMuteChecked = ref(false)

/** 弹窗正文（行数/字符数 + 逐行执行提示；单行超长只显示字符数，PageSpec 4.4） */
const pasteBodyText = computed(() => {
  if (pendingPaste.value === null) return ''
  const metrics = pasteMetrics(pendingPaste.value)
  if (metrics.lines <= 1) {
    return t('即将向终端粘贴 {chars} 个字符的内容。多行文本会被逐行执行，请确认内容无误。', {
      chars: metrics.chars
    })
  }
  return t('即将向终端粘贴 {lines} 行、{chars} 个字符的内容。多行文本会被逐行执行，请确认内容无误。', {
    lines: metrics.lines,
    chars: metrics.chars
  })
})

/** 每次弹窗打开，「本次会话不再提示」复位为不勾选（PageSpec 4.4 默认不勾选） */
watch(pendingPaste, (v) => {
  if (v !== null) pasteMuteChecked.value = false
})

/** 终端容器 paste 事件 capture 拦截：阻止终端组件默认粘贴 → 统计 → 超阈值且未静默才弹确认 */
function onPasteCapture(e: ClipboardEvent): void {
  e.preventDefault()
  e.stopPropagation()
  if (tab.value?.status !== 'connected') return
  const text = e.clipboardData?.getData('text/plain') ?? ''
  if (text === '') return
  const limits = tab.value.limits?.pasteConfirm ?? null
  if (needsPasteConfirm(pasteMetrics(text), limits, tab.value.pasteConfirmMuted)) {
    pendingPaste.value = text // 弹窗打开本身不写入任何内容（文本仅存确认框内存态）
  } else {
    doPaste(text)
  }
}

/** 「取消」/Esc/关闭弹窗：关闭并丢弃本次粘贴，不写入终端（PageSpec 4.4） */
function cancelPaste(): void {
  pendingPaste.value = null
}

/**
 * 「继续粘贴」——唯一触发下发的按钮，且仅鼠标点击生效（Gate 1 W-07：不设 default/回车语义）：
 * 勾选「不再提示」→ 置本标签 muted → term.paste 原样送入 → onData → store 分片下发；
 * 焦点回到终端（粘贴后可直接继续键入）。
 */
function continuePaste(): void {
  const text = pendingPaste.value
  if (text === null) return
  if (pasteMuteChecked.value) store.setPasteMuted(props.tabId, true)
  pendingPaste.value = null
  doPaste(text)
  term.value?.focus()
}

function doPaste(text: string): void {
  term.value?.paste(text)
}

function onInput(data: string): void {
  store.sendInput(props.tabId, data)
}

function onResize(cols: number, rows: number): void {
  store.sendResize(props.tabId, cols, rows)
}

/** 重连入口（page 形态=重开主机终端新建对话框；window 形态的「重新连接」由容器终端窗口
 *  重新预检+新会话编排，不经过本函数） */
function reconnect(): void {
  store.openConnectDialog()
}

function relogin(): void {
  void router.replace('/login')
}

function closeTab(): void {
  store.removeTab(props.tabId)
}
</script>

<template>
  <div class="session-pane">
    <!-- 空闲临期预告条（v1.2，终端主体上方；closable=false，不覆盖 xterm、不抢焦点） -->
    <n-alert
      v-if="idleRemaining !== null"
      type="warning"
      class="idle-alert"
      :bordered="false"
    >
      <div class="idle-row">
        <span class="idle-text">{{ idleText }}</span>
        <n-button size="small" type="primary" class="idle-btn" @click="keepAlive">{{ t('继续使用') }}</n-button>
      </div>
    </n-alert>
    <div ref="termArea" class="term-area">
      <AppTerminal ref="term" @input="onInput" @resize="onResize" />
    </div>
    <n-alert v-if="isPage && endInfo !== null" :type="alertType" class="close-alert" :bordered="false">
      {{ endInfo.label }}
    </n-alert>
    <div v-if="isPage && endInfo !== null" class="close-actions">
      <n-button
        v-if="showReconnect"
        size="small"
        type="primary"
        @click="reconnect"
      >
        {{ t('重新连接') }}
      </n-button>
      <n-button
        v-else-if="isPanelSessionInvalid"
        size="small"
        type="primary"
        @click="relogin"
      >
        {{ t('重新登录') }}
      </n-button>
      <n-button v-if="!isPanelSessionInvalid" size="small" quaternary @click="closeTab">
        {{ t('关闭标签') }}
      </n-button>
    </div>

    <!-- 粘贴大文本确认（v1.2 D-11/PageSpec 4.4）：mask 不可点关、Esc 与右上角关闭均=取消；
         「继续粘贴」为唯一下发按钮且仅鼠标点击（非 primary、无回车语义）——弹窗内灰字写明 -->
    <n-modal
      :show="pendingPaste !== null"
      preset="card"
      :title="t('确认粘贴')"
      style="width: 460px"
      :mask-closable="false"
      @update:show="(v: boolean) => { if (!v) cancelPaste() }"
    >
      <div class="paste-body">{{ pasteBodyText }}</div>
      <div class="paste-hint">{{ pasteConfirmHint() }}</div>
      <n-checkbox v-model:checked="pasteMuteChecked" class="paste-mute">{{ t('本次会话不再提示') }}</n-checkbox>
      <template #footer>
        <div class="paste-footer">
          <n-button @click="cancelPaste">{{ t('取消') }}</n-button>
          <n-button @click="continuePaste">{{ t('继续粘贴') }}</n-button>
        </div>
      </template>
    </n-modal>
  </div>
</template>

<style scoped>
.session-pane {
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  /* 终端底=表面令牌（控制室规格 §6：黑底白字改 surface-0/text-1） */
  background: var(--dg-surface-0);
  border-radius: 4px;
  overflow: hidden;
}
.idle-alert {
  flex-shrink: 0;
  margin: 8px 8px 0;
}
.idle-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.idle-text {
  font-size: 13px;
}
.idle-btn {
  flex-shrink: 0;
}
.term-area {
  flex: 1;
  min-height: 0;
  padding: 8px;
}
.close-alert {
  flex-shrink: 0;
  margin: 0 8px;
}
.close-actions {
  flex-shrink: 0;
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding: 8px;
}
.paste-body {
  font-size: 13px;
  line-height: 1.6;
}
.paste-hint {
  margin-top: 8px;
  font-size: 12px;
  opacity: 0.65;
}
.paste-mute {
  margin-top: 12px;
}
.paste-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
