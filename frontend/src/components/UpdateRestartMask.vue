<script setup lang="ts">
/**
 * 重启等待遮罩（PageSpec panel-core v1.14 Card 8「重启等待遮罩」/ 第 7 节「在线更新重启等待」；api D-P32）。
 * 安装 / 回退提交成功后 panelStore.restartMask=true → 全屏 NSpin「正在重启面板，稍后将自动恢复」；
 * 每 3s 调 versionGet（silent 探测——面板重启中请求失败属预期，不弹全局提示），恢复后比对版本：
 *   - 等于目标版本 → 遮罩文案转「已更新到 {version}，正在重新加载…」+ toast + 整页刷新
 *     （新前端资源哈希已变，主动重新加载，不依赖 D-P19 探测）；
 *   - 仍是原版本 → 重拉 updateStatus：lastResult.outcome=rolled_back → 遮罩消失 + toast
 *     「新版本 {toVersion} 未能启动，已回退到 {fromVersion}」；failed → 遮罩消失 + 更新 Card 页面级
 *     NAlert error「自动回退也未成功，请在服务器终端重新运行安装脚本」；其余 → 继续探测；
 *   - 超过 150 秒（守护时限 120 秒 + 余量）仍无结论 → 文案改为「面板重启耗时较长，请在服务器终端执行
 *     `systemctl status dougong` 检查」+「重试」按钮（继续探测）。
 * 守护由服务器上的独立进程执行，前端不参与回滚判定。挂在 App.vue 的 provider 内（需 useMessage）。
 */
import { computed, onUnmounted, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { updateStatus, versionGet } from '@/api/panel'
import { t } from '@/i18n'
import { usePanelStore } from '@/stores/panel'
import { restartProbeOutcome, type PanelUpdateLastResult } from '@/types/panel'

const PROBE_INTERVAL_MS = 3000
const RESTART_TIMEOUT_MS = 150_000
const RELOAD_DELAY_MS = 1200

type Phase = 'waiting' | 'timeout' | 'reloading'

const store = usePanelStore()
const message = useMessage()

const phase = ref<Phase>('waiting')
const reloadingVersion = ref('')
let timer: number | undefined
let startedAt = 0
let probing = false

const visible = computed(() => store.restartMask)

const text = computed(() => {
  switch (phase.value) {
    case 'timeout':
      return t('面板重启耗时较长，请在服务器终端执行 `systemctl status dougong` 检查')
    case 'reloading':
      return t('已更新到 {version}，正在重新加载…', { version: reloadingVersion.value })
    default:
      return t('正在重启面板，稍后将自动恢复')
  }
})

watch(visible, (on) => {
  if (on) start()
  else stop()
})

function start(): void {
  phase.value = 'waiting'
  startedAt = Date.now()
  schedule()
}

function stop(): void {
  if (timer !== undefined) {
    window.clearTimeout(timer)
    timer = undefined
  }
}

function schedule(): void {
  stop()
  timer = window.setTimeout(() => {
    void probe()
  }, PROBE_INTERVAL_MS)
}

/** 超过时限仍无结论：停止自动探测，交「重试」继续 */
function checkTimeout(): void {
  if (phase.value === 'waiting' && Date.now() - startedAt > RESTART_TIMEOUT_MS) phase.value = 'timeout'
}

function onRetry(): void {
  startedAt = Date.now()
  phase.value = 'waiting'
  schedule()
}

async function finish(version: string): Promise<void> {
  stop()
  phase.value = 'reloading'
  reloadingVersion.value = version
  message.success(
    store.restartKind === 'rollback'
      ? t('已回退到 {version}', { version })
      : t('已更新到 {version}', { version })
  )
  // 整页刷新：新版本前端资源哈希已变，主动重新加载（稍作停留让用户看到结论）
  window.setTimeout(() => {
    window.location.reload()
  }, RELOAD_DELAY_MS)
}

async function settle(lastResult: PanelUpdateLastResult | null): Promise<void> {
  const outcome = restartProbeOutcome(null, store.restartTarget, lastResult)
  if (outcome === 'rolled_back' && lastResult !== null) {
    stop()
    store.endRestartWait()
    message.warning(
      t('新版本 {toVersion} 未能启动，已回退到 {fromVersion}', {
        toVersion: lastResult.toVersion,
        fromVersion: lastResult.fromVersion
      })
    )
    return
  }
  if (outcome === 'failed') {
    stop()
    store.endRestartWait()
    store.setUpdateRestartFailure(t('自动回退也未成功，请在服务器终端重新运行安装脚本'))
    return
  }
  // 版本未变且无结论（守护尚未重启 / 宽限期内）：继续探测直至超时
  checkTimeout()
  if (phase.value === 'waiting') schedule()
}

async function probe(): Promise<void> {
  if (probing || !store.restartMask || phase.value === 'reloading') return
  probing = true
  try {
    let version: string
    try {
      version = (await versionGet({ silent: true })).version
    } catch {
      // 面板重启中不可达属预期
      checkTimeout()
      if (store.restartMask && phase.value === 'waiting') schedule()
      return
    }
    if (versionInputIsTarget(version)) {
      await finish(version)
      return
    }
    // 面板可达但版本未变：重拉更新状态读 lastResult
    let lastResult: PanelUpdateLastResult | null = store.updateStatus?.lastResult ?? null
    try {
      const status = await updateStatus({ silent: true })
      store.setUpdateStatus(status)
      lastResult = status.lastResult
    } catch {
      // 保留旧状态
    }
    await settle(lastResult)
  } finally {
    probing = false
  }
}

function versionInputIsTarget(version: string): boolean {
  return restartProbeOutcome(version, store.restartTarget, null) === 'done'
}

onUnmounted(() => {
  stop()
})
</script>

<template>
  <div
    v-if="visible"
    class="restart-mask"
    role="alertdialog"
    aria-live="assertive"
    :aria-busy="phase !== 'timeout'"
  >
    <n-spin size="large" />
    <p class="mask-text">{{ text }}</p>
    <n-button v-if="phase === 'timeout'" size="small" @click="onRetry">{{ t('重试') }}</n-button>
  </div>
</template>

<style scoped>
.restart-mask {
  position: fixed;
  inset: 0;
  z-index: 5000;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 18px;
  /* 磨砂遮罩：不写死颜色（随明暗主题自适应），底下的页面被虚化并拦截交互 */
  background: transparent;
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
}
.mask-text {
  margin: 0;
  font-size: 14px;
  color: inherit;
  text-align: center;
  max-width: 520px;
  line-height: 1.6;
}
</style>
