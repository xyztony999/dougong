<script setup lang="ts">
/**
 * 容器终端窗口（docker-mgmt PageSpec 5.9，v0.7 v1.3 FR-26）。
 * 链路：容器 Tab 操作列「终端」（父页，仅 admin ∧ running）→ 本窗口 NModal（960px、终端区
 * 520px、mask/esc/X 均不可关——唯一关闭路径=底部「关闭」）→ 打开即预检
 * containerTerminalCheck（失败分流 DK_003/004/033/034/TERM_001/006：toast 呈现原因后关窗；
 * DK_002 跳引导态）→ 通过后经 terminalStore.createSession 的 endpoint 注入
 * /docker/container/terminal-connect 建立会话（PageSpec terminal 4.5 复用约定：
 * 帧协议/预告条/粘贴确认随会话逻辑层同源生效，本组件不复制实现）。
 * 断开反馈（5.9 文案表）：target_gone 自动重拉容器清单并按实况细分（已删除/已停止/已重启/
 * 拉取失败通用）、仅「关闭」；其余原因「重新连接」=重新预检+新会话；panel_session_invalid
 * 「重新登录」。握手失败（预检已过、连接被拒或网络不可达，含访问频次超限 HTTP 429）窗口保留，
 * NAlert +「重新连接」。
 * 关闭/卸载与 WS 清理配对：removeTab（连接中/已连接=WS close → 服务端 self_close 清理；
 * closed=纯前端移除）；组件卸载（含页面离开）同样收口，无残留会话。
 * 跨模块复用说明：SessionPane 为 PageSpec terminal 4.5 明示的可复用会话面板
 * （terminal 页同一文件），此处按其 window 形态挂载——设计约定优先于目录就近原则。
 */
import { computed, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import { ApiError } from '@/api/http'
import { containerList, containerTerminalCheck } from '@/api/docker'
import { useAuthStore } from '@/stores/auth'
import { useDockerStore } from '@/stores/docker'
import { useTerminalStore } from '@/stores/terminal'
import { TERMINAL_END_REASON, dictItem } from '@/types/enums'
import {
  DOCKER_CONTAINER_TERMINAL_WS_PATH,
  DOCKER_TERMINAL_CLOSE_TEXT,
  DK_ERROR_TEXT,
  dockerErrorReason,
  targetGoneCloseText
} from '@/types/docker'
import type { DockerContainerItem, DockerTerminalCheckData } from '@/types/docker'
import { idleRemainingSeconds, terminalErrorText } from '@/types/terminal'
import SessionPane from '@/views/terminal/components/SessionPane.vue'
import { t } from '@/i18n'

type AlertType = 'default' | 'info' | 'success' | 'warning' | 'error'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  /** 目标容器（父页容器行；预检/握手 query 用） */
  containerId: string
  /** 容器名（窗口标题；与预检响应 name 同值——PageSpec 5.9 口径） */
  name: string
}>()

const store = useTerminalStore()
const dockerStore = useDockerStore()
const authStore = useAuthStore()
const message = useMessage()
const router = useRouter()

/** 窗口阶段：checking=预检中；session=已发起 WS（标签在 terminalStore）；failed=握手失败（窗口保留） */
const phase = ref<'checking' | 'session' | 'failed'>('checking')
const check = ref<DockerTerminalCheckData | null>(null)
const tabId = ref<string | null>(null)
const failText = ref<string | null>(null)

const titleText = computed(() => t('容器终端 · {name}', { name: props.name }))

const tab = computed(() =>
  tabId.value === null ? null : (store.tabs.find((t) => t.id === tabId.value) ?? null)
)
const closeInfo = computed(() =>
  tab.value !== null && tab.value.status === 'closed' ? tab.value.closeInfo : null
)

/** ---- 预检 → 建立会话（PageSpec 5.9 连接流程） ---- */

/** 会话建立序号（竞态守卫：预检期间换目标/关窗时，旧流程的结果一律作废） */
let startSeq = 0

async function startSession(): Promise<void> {
  const seq = ++startSeq
  phase.value = 'checking'
  check.value = null
  failText.value = null
  tabId.value = null
  let data: DockerTerminalCheckData
  try {
    data = await containerTerminalCheck(props.containerId)
  } catch (e) {
    if (seq !== startSeq) return // 期间已被换目标/关窗取代——旧预检失败不提示
    handleCheckError(e)
    return
  }
  if (seq !== startSeq || !show.value) return
  check.value = data
  // 预检通过 → 新会话（endpoint 注入容器终端地址与标题；container_exec 不做身份选择）
  const id = store.createSession('container_exec', '', {
    wsPath: DOCKER_CONTAINER_TERMINAL_WS_PATH,
    query: { containerId: props.containerId },
    title: t('容器终端 · {name}', { name: data.name })
  })
  if (seq !== startSeq || !show.value) {
    store.removeTab(id) // 竞态兜底：会话建立后窗口已被关闭/换目标——立即回收
    return
  }
  tabId.value = id
  phase.value = 'session'
}

/** 预检失败分流（PageSpec 5.9 预检失败分流表；toast 呈现原因，随后关窗或跳引导态） */
function handleCheckError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('DK_002')) {
    dockerStore.markDaemonUnavailable() // 兜底跳引导态（4.0，正常流程不可达）
    closeWindow()
    return
  }
  if (e.is('DK_003')) {
    message.warning(DK_ERROR_TEXT['DK_003'])
    void dockerStore.loadContainers()
    closeWindow()
    return
  }
  if (e.is('DK_004')) {
    message.warning(t('只有运行中的容器才能打开终端'))
    void dockerStore.loadContainers()
    closeWindow()
    return
  }
  if (e.is('DK_033')) {
    message.warning(DK_ERROR_TEXT['DK_033'])
    closeWindow()
    return
  }
  if (e.is('DK_034')) {
    message.error(
      t('{message}：{reason}', {
        message: DK_ERROR_TEXT['DK_034'],
        reason: dockerErrorReason(e.data) ?? t('未知原因')
      })
    )
    closeWindow()
    return
  }
  if (e.is('TERM_001')) {
    message.warning(terminalErrorText('TERM_001', e.data))
    closeWindow()
    return
  }
  if (e.is('TERM_006')) {
    message.error(t('审计服务暂不可用，终端未连接'))
    closeWindow()
    return
  }
  const text = DK_ERROR_TEXT[e.code]
  if (text !== undefined) message.error(text) // DK_001 兜底（正常 UI 不可达，R-14）
  closeWindow()
}

/** 唯一启动入口=containerId 变化（父页约定：打开/换目标都改 terminalTarget，关闭先归 null →
 *  container-id 复位空串，再开任何容器都表现为一次 containerId 变化）——避免 show 与
 *  containerId 双 watcher 同帧双启动。同页开新窗口时旧会话先行关闭（「打开新的即关闭旧的」）。 */
watch(
  () => props.containerId,
  () => {
    if (!show.value || props.containerId === '') return
    if (tabId.value !== null) {
      store.removeTab(tabId.value)
      tabId.value = null
    }
    void startSession()
  }
)

/** ---- 握手失败（ready 前被拒/网络不可达；store 移除「连接中…」标签并广播 failure） ---- */

watch(
  () => store.handshakeFailure,
  (failure) => {
    if (failure === null) return
    // 只接本窗口会话的失败：窗口处于 session 阶段且句柄已被 store 移除
    if (phase.value !== 'session' || tabId.value === null) return
    if (store.tabs.some((t) => t.id === tabId.value)) return
    if (failure.code === 'AUTH_001' || failure.code === 'AUTH_002') {
      message.error(failure.code === 'AUTH_002' ? t('登录已过期，请重新登录') : t('请先登录'))
      authStore.reset()
      void router.replace('/login')
      closeWindow()
      return
    }
    // 窗口保留 + NAlert（「终端连接失败：连接被拒绝或网络不可达」为兜底文案；访问频次超限
    // 同落本分流——握手被拒 HTTP 429，浏览器读不到错误体，稍后重试即可）
    phase.value = 'failed'
    failText.value = terminalErrorText(failure.code, failure.data)
    tabId.value = null
  }
)

/** ---- 断开反馈（PageSpec 5.9 断开原因文案表 + target_gone 细分） ---- */

const closeTextOverride = ref<string | null>(null)

const closeDisplayText = computed<string | null>(() => {
  const info = closeInfo.value
  if (info === null) return null
  if (info.reason === 'target_gone') {
    return closeTextOverride.value ?? targetGoneCloseText(null, props.containerId)
  }
  return DOCKER_TERMINAL_CLOSE_TEXT[info.reason]
})

const closeAlertType = computed<AlertType>(() => {
  const info = closeInfo.value
  if (info === null) return 'default'
  const tag = dictItem(TERMINAL_END_REASON, info.reason).tag
  return tag === 'primary' ? 'info' : tag
})

/** target_gone 仅「关闭」（清单已重拉，容器恢复运行后可再次打开）；其余原因给「重新连接」 */
const showReconnect = computed(() => {
  const info = closeInfo.value
  if (info === null) return false
  return info.reason !== 'target_gone' && info.reason !== 'panel_session_invalid'
})
const isPanelSessionInvalid = computed(() => closeInfo.value?.reason === 'panel_session_invalid')

// closed 帧：target_gone → 自动重拉容器清单（无筛选全量，避免状态筛选干扰实况判定）
// 并按清单细分文案；页面清单同步刷新（第 2 节纪律）
watch(
  () => tab.value?.status,
  async (status) => {
    if (status !== 'closed' || tab.value === null) return
    const info = tab.value.closeInfo
    if (info === null) return
    closeTextOverride.value = null
    if (info.reason === 'target_gone') {
      let items: DockerContainerItem[] | null = null
      try {
        items = (await containerList()).items
      } catch {
        // 拉取失败保留通用文案（PageSpec 5.9 细分说明）
      }
      closeTextOverride.value = targetGoneCloseText(items, props.containerId)
      void dockerStore.loadContainers()
    }
  }
)

/** 「重新连接」=重新预检 + 新会话（旧标签先行移除——closed 纯前端移除、failed 已无标签） */
function reconnect(): void {
  if (tabId.value !== null) {
    store.removeTab(tabId.value)
    tabId.value = null
  }
  void startSession()
}

function relogin(): void {
  closeWindow()
  authStore.reset()
  void router.replace('/login')
}

/** ---- 关闭（唯一路径：底部「关闭」——WS close → 服务端主动关闭清理 → 销毁面板 → 关窗） ---- */

function closeWindow(): void {
  if (tabId.value !== null) {
    store.removeTab(tabId.value)
    tabId.value = null
  }
  show.value = false
}

// 组件卸载（含页面离开）兜底收口：无残留 WS 会话（PageSpec 第 8 节第 20 行）
onUnmounted(() => {
  if (tabId.value !== null) store.removeTab(tabId.value)
  if (idleTimer !== null) {
    clearInterval(idleTimer)
    idleTimer = null
  }
})

/** ---- 状态条（PageSpec 5.9：shell · 容器默认用户 · 会话前 8 位 · 限额 + 并发提示） ---- */

const statusText = computed(() => {
  if (phase.value === 'checking') return t('正在检查容器状态…')
  if (phase.value === 'failed') return t('终端未连接')
  const cur = tab.value
  if (cur === null) return ''
  if (cur.status === 'connecting') return t('正在建立会话…')
  if (cur.status === 'closed') return t('会话已断开')
  const shell = cur.target?.shell ?? check.value?.shell ?? ''
  const runUser = cur.runUser ?? check.value?.runUser ?? ''
  const parts = [t('{shell} · 以容器默认用户 {user} 运行', { shell, user: runUser })]
  if (cur.sessionId !== null) parts.push(t('会话 {id}', { id: cur.sessionId.slice(0, 8) }))
  if (cur.limits !== null) {
    parts.push(t('空闲上限 {limit}', { limit: formatLimitZh(cur.limits.idleTimeoutSeconds) }))
    parts.push(t('最长 {limit}', { limit: formatLimitZh(cur.limits.hardLimitSeconds) }))
  }
  return parts.join(' · ')
})

/** 预检 concurrent.current ≥ 1 时追加（含主机终端，服务端合并计数） */
const concurrentHint = computed<string | null>(() => {
  const c = check.value?.concurrent
  if (c === undefined || c === null) return null
  if (c.current < 1) return null
  return t('你当前已打开 {current} 个终端（含主机终端，上限 {limit} 个）', {
    current: c.current,
    limit: c.limit
  })
})

/** 限额中文呈现（ready 帧 limits 权威值；1800→30 分钟 / 28800→8 小时） */
function formatLimitZh(seconds: number): string {
  if (seconds % 3600 === 0) return t('{n} 小时', { n: seconds / 3600 })
  if (seconds % 60 === 0) return t('{minutes} 分钟', { minutes: seconds / 60 })
  return t('{total} 秒', { total: seconds })
}

/** ---- 空闲临期预告 tick（与终端页同口径：存在预告才起 1s 定时，卸载清理） ---- */

const idleNow = ref(Date.now())
let idleTimer: ReturnType<typeof setInterval> | null = null

const hasIdleWarning = computed(() => tab.value !== null && tab.value.idleWarning !== null)

watch(hasIdleWarning, (active) => {
  if (active && idleTimer === null) {
    idleTimer = setInterval(() => {
      idleNow.value = Date.now()
    }, 1000)
  } else if (!active && idleTimer !== null) {
    clearInterval(idleTimer)
    idleTimer = null
  }
})

const idleRemaining = computed<number | null>(() => {
  const w = tab.value?.idleWarning
  if (w == null) return null
  return idleRemainingSeconds(w.startedAt, w.remainingSeconds, idleNow.value)
})
</script>

<template>
  <n-modal
    :show="show"
    preset="card"
    :title="titleText"
    style="width: 960px"
    :mask-closable="false"
    :closable="false"
    :close-on-esc="false"
  >
    <div class="ct-status">
      <span class="ct-status-text">{{ statusText }}</span>
      <span v-if="concurrentHint !== null" class="ct-status-hint">{{ concurrentHint }}</span>
    </div>
    <n-alert v-if="phase === 'failed' && failText !== null" type="error" class="ct-banner" :bordered="false">
      {{ failText }}
    </n-alert>
    <div class="ct-term">
      <SessionPane
        v-if="tabId !== null"
        :key="tabId"
        :tab-id="tabId"
        :idle-remaining="idleRemaining"
        variant="window"
      />
      <div v-else class="ct-holding">
        <n-spin v-if="phase === 'checking'" size="small" />
        <span v-if="phase === 'checking'" class="ct-holding-text">{{ t('正在检查容器状态…') }}</span>
        <n-button v-if="phase === 'failed'" size="small" type="primary" @click="reconnect">
          {{ t('重新连接') }}
        </n-button>
      </div>
    </div>
    <n-alert v-if="closeDisplayText !== null" :type="closeAlertType" class="ct-banner" :bordered="false">
      {{ closeDisplayText }}
    </n-alert>
    <div v-if="showReconnect || isPanelSessionInvalid" class="ct-close-actions">
      <n-button v-if="showReconnect" size="small" type="primary" @click="reconnect">
        {{ t('重新连接') }}
      </n-button>
      <n-button v-else-if="isPanelSessionInvalid" size="small" type="primary" @click="relogin">
        {{ t('重新登录') }}
      </n-button>
    </div>
    <template #footer>
      <div class="ct-footer">
        <n-button @click="closeWindow">{{ t('关闭') }}</n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.ct-status {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 8px;
  min-height: 20px;
}
.ct-status-text {
  font-size: 12px;
  opacity: 0.65;
}
.ct-status-hint {
  font-size: 12px;
  opacity: 0.65;
}
.ct-term {
  height: 520px;
}
.ct-holding {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  /* 终端底=表面令牌（控制室规格 §6：黑底白字改 surface-0/text-1） */
  background: var(--dg-surface-0);
  border-radius: 4px;
}
.ct-holding-text {
  color: var(--dg-text-1);
  font-size: 13px;
}
.ct-banner {
  margin-top: 8px;
}
.ct-close-actions {
  margin-top: 8px;
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
.ct-footer {
  display: flex;
  justify-content: flex-end;
}
</style>
