<script setup lang="ts">
/**
 * Web 终端页（/terminal，code 型——xterm.js 深度集成，PageSpec 第 4 节）。
 * 三区布局：标签栏（NTabs card closable + 尾部「+」，多标签上限=并发阈值）/
 * 终端主体（每标签一 AppTerminal 实例，display-directive=show 保活、仅激活可见；
 * v1.2 空闲预告条在 SessionPane 内呈现于终端主体上方）/ 状态条（ready 帧 limits 权威值 + 连接状态 Tag）。
 * v1.2 空闲临期预告（第 6 节）：页面持单一 1s tick（存在预告标签才起，卸载清理）——
 * 激活标签逐秒倒计时经 props 传入 SessionPane；非激活标签标题追加橙色后缀「{m} 分钟后断开」（逐分钟刷新）。
 * admin 专属路由（roles:['admin'] 守卫，readonly 零可达整域禁用——ADR-018，负空间见 readonly PageSpec）。
 * 无轮询（WS 通道即数据流）；页面卸载 disposeAll 全部 WS 尽力 close（PageSpec 第 2 节）。
 */
import { computed, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import { t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useTerminalStore } from '@/stores/terminal'
import type { TerminalIdentitySource } from '@/types/enums'
import type { TerminalTab } from '@/stores/terminal'
import type { TerminalHandshakeFailure } from '@/types/terminal'
import { idleRemainingSeconds, terminalErrorText } from '@/types/terminal'
import ConnectModal from './components/ConnectModal.vue'
import SessionPane from './components/SessionPane.vue'

const store = useTerminalStore()
const authStore = useAuthStore()
const message = useMessage()
const router = useRouter()

/** 标签基础标题：连接中态「连接中…」；注入标题（容器内终端「容器终端 · {name}」，PageSpec 4.5 ②）
 *  优先，主机终端=ready 帧 runUser（PageSpec 4.1） */
function tabBaseLabel(tab: TerminalTab): string {
  if (tab.status === 'connecting') return t('连接中…')
  return tab.title ?? tab.runUser ?? t('会话')
}

/** ---- 空闲临期预告 tick（v1.2；单一 interval，存在预告标签才运行） ---- */

const idleNow = ref(Date.now())
let idleTimer: ReturnType<typeof setInterval> | null = null

const anyIdleWarning = computed(() => store.tabs.some((t) => t.idleWarning !== null))

watch(
  anyIdleWarning,
  (active) => {
    if (active && idleTimer === null) {
      idleTimer = setInterval(() => {
        idleNow.value = Date.now()
      }, 1000)
    } else if (!active && idleTimer !== null) {
      clearInterval(idleTimer)
      idleTimer = null
    }
  },
  { immediate: true }
)

onUnmounted(() => {
  if (idleTimer !== null) clearInterval(idleTimer)
})

/** 标签空闲剩余秒数（本地逐秒倒计时；无预告/已断开 = null） */
function idleRemainingOf(tabId: string): number | null {
  const tab = store.tabs.find((t) => t.id === tabId)
  if (tab?.idleWarning === undefined || tab.idleWarning === null) return null
  return idleRemainingSeconds(tab.idleWarning.startedAt, tab.idleWarning.remainingSeconds, idleNow.value)
}

/** 非激活标签标题橙色后缀「{m} 分钟后断开」（激活标签在终端上方见预告条，第 6 节） */
function idleSuffixOf(tab: TerminalTab): string | null {
  if (tab.id === store.activeTabId) return null
  const remaining = idleRemainingOf(tab.id)
  return remaining === null
    ? null
    : t('{minutes} 分钟后断开', { minutes: Math.max(1, Math.ceil(remaining / 60)) })
}

/** limits 时长展示（1800→30min / 28800→8h；ready 帧权威值，R-14） */
function formatLimit(seconds: number): string {
  if (seconds % 3600 === 0) return `${seconds / 3600}h`
  if (seconds % 60 === 0) return `${seconds / 60}min`
  return `${seconds}s`
}

const activeTab = computed(() => store.tabs.find((t) => t.id === store.activeTabId) ?? null)

const statusText = computed(() => {
  const tab = activeTab.value
  if (tab === null) return ''
  if (tab.status === 'connecting') return t('正在建立会话…')
  const parts = [tab.title ?? tab.runUser ?? t('会话')]
  if (tab.sessionId !== null) parts.push(t('会话 {id}', { id: tab.sessionId.slice(0, 8) }))
  if (tab.limits !== null) {
    parts.push(t('空闲上限 {limit}', { limit: formatLimit(tab.limits.idleTimeoutSeconds) }))
    parts.push(t('最长 {limit}', { limit: formatLimit(tab.limits.hardLimitSeconds) }))
  }
  return parts.join(' · ')
})

/** 连接状态 Tag：connected=green / closed=gray（PageSpec 4.1；connecting=default 中间态） */
const statusTag = computed<{ label: string; type: 'default' | 'success' }>(() => {
  const status = activeTab.value?.status
  if (status === 'connected') return { label: t('已连接'), type: 'success' }
  if (status === 'closed') return { label: t('已断开'), type: 'default' }
  return { label: t('连接中'), type: 'default' }
})

/** 「+」达上限禁用（活跃标签数=并发阈值；上限取 ready 帧权威值，预置 ADR-023 标准档 5） */
const plusDisabled = computed(() => store.activeCount >= store.concurrentLimit)
const plusTooltip = computed(() => t('已达并发上限 {limit}，请先关闭其他会话', { limit: store.concurrentLimit }))

function onTabChange(name: string): void {
  store.activeTabId = name
}

function onTabClose(name: string): void {
  store.removeTab(name)
}

function openNewSession(): void {
  store.openConnectDialog()
}

function onConnect(identitySource: TerminalIdentitySource, username: string): void {
  store.createSession(identitySource, username)
}

/** 握手失败文案：TERM_001 带计数的形态用占位符翻，其余取共用错误文案再按当前语言展示 */
function handshakeErrorText(failure: TerminalHandshakeFailure): string {
  if (failure.code === 'TERM_001') {
    const data = failure.data
    if (typeof data === 'object' && data !== null) {
      const { current, limit } = data as { current?: unknown; limit?: unknown }
      if (typeof current === 'number' && typeof limit === 'number') {
        return t('已达并发上限（{current}/{limit}），请先关闭其他终端会话', { current, limit })
      }
    }
    return t('已达并发上限，请先关闭其他终端会话')
  }
  return terminalErrorText(failure.code, failure.data)
}

/**
 * 握手失败反馈（PageSpec 第 5 节流程表；store 无 Message 上下文 → 页面 watch 分流）：
 * AUTH_001/002 跳登录；TERM_002/003/005 重开对话框+自动重拉候选；TERM_001 warning；
 * TERM_004/006 及未识别 error（连接中标签已由 store 移除，I-02 对称回收）。
 */
watch(
  () => store.handshakeFailure,
  (failure) => {
    if (failure === null) return
    if (failure.code === 'AUTH_001' || failure.code === 'AUTH_002') {
      message.error(failure.code === 'AUTH_002' ? t('登录已过期，请重新登录') : t('请先登录'))
      authStore.reset()
      void router.replace('/login')
      return
    }
    const text = handshakeErrorText(failure)
    if (
      failure.code === 'TERM_002' ||
      failure.code === 'TERM_003' ||
      failure.code === 'TERM_005'
    ) {
      message.warning(text)
      void store.loadUserOptions() // 实况可能变化，自动重拉（第 5 节）
      store.openConnectDialog() // 保留对话框上下文重开
      return
    }
    if (failure.code === 'TERM_001') {
      message.warning(text)
      return
    }
    message.error(text)
  }
)
</script>

<template>
  <div class="terminal-page">
    <n-tabs
      v-if="store.tabs.length > 0"
      class="terminal-tabs"
      type="card"
      size="small"
      :value="store.activeTabId ?? undefined"
      @update:value="onTabChange"
      @close="onTabClose"
    >
      <n-tab-pane
        v-for="tab in store.tabs"
        :key="tab.id"
        :name="tab.id"
        display-directive="show"
        closable
      >
        <template #tab>
          <span>{{ tabBaseLabel(tab) }}</span>
          <span v-if="idleSuffixOf(tab) !== null" class="idle-suffix">{{ idleSuffixOf(tab) }}</span>
        </template>
        <SessionPane :tab-id="tab.id" :idle-remaining="idleRemainingOf(tab.id)" />
      </n-tab-pane>
      <template #suffix>
        <n-tooltip trigger="hover" :disabled="!plusDisabled">
          <template #trigger>
            <n-button
              size="tiny"
              quaternary
              class="new-tab-btn"
              :disabled="plusDisabled"
              @click="openNewSession"
            >
              ＋
            </n-button>
          </template>
          {{ plusTooltip }}
        </n-tooltip>
      </template>
    </n-tabs>
    <div v-else class="empty-area">
      <n-empty :description="t('暂无终端会话')">
        <template #extra>
          <n-button size="small" @click="openNewSession">{{ t('新建会话') }}</n-button>
        </template>
      </n-empty>
    </div>
    <div class="statusbar">
      <span class="status-text">{{ statusText }}</span>
      <n-tag v-if="activeTab !== null" :type="statusTag.type" size="small">
        {{ statusTag.label }}
      </n-tag>
    </div>
    <ConnectModal @connect="onConnect" />
  </div>
</template>

<style scoped>
.terminal-page {
  display: flex;
  flex-direction: column;
  height: calc(100vh - 88px); /* MainLayout 头部 56px + 内容区上下 padding 16px×2 */
  gap: 8px;
}
.terminal-tabs {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.terminal-tabs :deep(.n-tabs-nav) {
  flex-shrink: 0;
}
.terminal-tabs :deep(.n-tabs-pane-wrapper) {
  flex: 1 1 auto;
  min-height: 0;
}
.terminal-tabs :deep(.n-tabs-pane-scroll-wrapper) {
  height: 100%;
}
.terminal-tabs :deep(.n-tab-pane) {
  height: 100%;
  box-sizing: border-box;
}
/* 非激活标签空闲预告后缀（v1.2 第 6 节：warn 语义色，逐分钟刷新） */
.idle-suffix {
  margin-left: 6px;
  color: var(--dg-warn);
  font-size: 12px;
}
.new-tab-btn {
  margin: 0 4px;
}
.empty-area {
  flex: 1;
  min-height: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}
.statusbar {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 24px;
}
.status-text {
  font-size: 12px;
  opacity: 0.65;
}
</style>
