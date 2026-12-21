<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { listAlerts } from '@/api/monitoring'
import { t } from '@/i18n'
import { useMonitorStore } from '@/stores/monitoring'
import type { AlertsData, MonitorLayoutItem } from '@/types/monitoring'
import AlertRulesModal from './components/AlertRulesModal.vue'
import ComputeCard from './components/ComputeCard.vue'
import LayoutCustomizer from './components/LayoutCustomizer.vue'
import NoteCard from './components/NoteCard.vue'
import NotifyChannelDrawer from './components/NotifyChannelDrawer.vue'
import NotifyLogDrawer from './components/NotifyLogDrawer.vue'
import ProcessesCard from './components/ProcessesCard.vue'
import ResourceBar from './components/ResourceBar.vue'
import ShortcutCard from './components/ShortcutCard.vue'
import StorageNetworkCard from './components/StorageNetworkCard.vue'
import SystemInfoCard from './components/SystemInfoCard.vue'

/**
 * 监控概览（PageSpec 6.1，路由 /monitoring，admin+readonly 完全一致——ADR-018 全可看；
 * 2026-11-23 起为登录后默认首页）。v1.3 三栏均衡拆卡 + 概览自定义（api v1.3）：
 * 统计条模块入口可显隐（ResourceBar 过滤）；四张卡（算力/存储与网络/系统信息/TOP
 * 进程）可显隐 + 拖拽排序——布局按用户存库（GET/POST /monitoring/layout），弹层
 * 编辑即时生效、防抖保存。轮询生命周期与页面挂载/卸载配对——快照 3s + 系统信息 60s
 * （store 内集中管理，document.hidden 暂停、恢复可见立即拉取；onUnmounted 清全部）。
 * v0.8：页头打开告警规则；有当前告警时顶部提示。告警 5 秒拉一次，页面隐藏时暂停。
 * 结束进程的按钮在 TOP 进程卡里，只读账号不显示。
 * v0.8.1（v1.5）：页头 +「通知渠道」「发送记录」两个文字按钮（两角色可见，readonly 打开为只读视角），
 * 各自打开独立 Drawer；告警规则弹层与告警横幅沿 v0.8.0 实现（补登项，完整对齐归 B5）。
 */
const store = useMonitorStore()
const customizing = ref(false)
const rulesOpen = ref(false)
const channelsOpen = ref(false)
const logsOpen = ref(false)
const logDrawer = ref<InstanceType<typeof NotifyLogDrawer> | null>(null)
const alertState = ref<AlertsData>({ active: [], events: [] })
const activeAlerts = computed(() => alertState.value.active ?? [])
let alertTimer: ReturnType<typeof setInterval> | null = null

async function refreshAlerts(): Promise<void> {
  try {
    alertState.value = await listAlerts()
  } catch {
    // 保留上次结果。连接中断由页头角标提示。
  }
}

onMounted(() => {
  store.startRealtimePolling()
  void store.loadLayout()
  void refreshAlerts()
  alertTimer = setInterval(() => {
    if (!document.hidden) void refreshAlerts()
  }, 5000)
})

onUnmounted(() => {
  store.stopRealtimePolling()
  if (alertTimer !== null) {
    clearInterval(alertTimer)
    alertTimer = null
  }
})

/** 可见卡片（系统卡、说明卡、快捷入口），顺序即布局顺序 */
const visibleCards = computed<MonitorLayoutItem[]>(() =>
  (store.layout?.cards ?? []).filter((c) => !c.hidden)
)

/** 被隐藏的模块入口集合（统计条过滤用） */
const hiddenModules = computed<Set<string>>(() => {
  const ids = (store.layout?.modules ?? []).filter((m) => m.hidden).map((m) => m.id)
  return new Set(ids)
})
</script>

<template>
  <div class="page">
    <div class="page-head">
      <h3 class="page-title">{{ t('监控概览') }}</h3>
      <!-- 数据滞后/连接中断顶角角标（orange；保留上次数据，恢复后自动消失——轮询不停） -->
      <div class="head-right">
        <div class="badges">
          <n-tag v-if="store.connectionLost" type="warning" size="small" :bordered="false">
            {{ t('连接中断') }}
          </n-tag>
          <n-tag v-else-if="store.stale" type="warning" size="small" :bordered="false">
            {{ t('数据滞后') }}
          </n-tag>
          <n-tag v-if="store.layoutSaveError" type="warning" size="small" :bordered="false">
            {{ t('布局保存失败') }}
          </n-tag>
        </div>
        <n-button size="small" quaternary @click="rulesOpen = true">{{ t('告警规则') }}</n-button>
        <n-button size="small" quaternary @click="channelsOpen = true">{{ t('通知渠道') }}</n-button>
        <n-button size="small" quaternary @click="logsOpen = true">{{ t('发送记录') }}</n-button>
        <n-button size="small" quaternary @click="customizing = true">{{ t('自定义') }}</n-button>
      </div>
    </div>

    <n-alert v-if="activeAlerts.length > 0" type="warning" class="banner" :title="t('有告警')">
      <div v-for="item in activeAlerts" :key="item.ruleId">{{ item.message }}</div>
    </n-alert>

    <!-- degraded 横幅（D-08：部分指标采集失败，缺失项暂不显示，不虚构数据） -->
    <n-alert v-if="store.latestSnapshot?.degraded === true" type="info" class="banner">
      {{ t('本轮部分指标采集失败，缺失项暂不显示，不影响其他指标') }}
    </n-alert>

    <!-- MON_004 空态：启动后尚无成功采样（内联提示，轮询不停止） -->
    <n-alert v-if="store.initializing" type="default" class="banner">{{ t('监控数据初始化中') }}</n-alert>

    <!-- 第一屏：资源计数条（这台服务器上有什么；点击直达模块；入口可显隐） -->
    <ResourceBar :hidden-modules="hiddenModules" />

    <!-- 三栏信息卡（算力/存储与网络/系统信息，顺序与显隐按用户布局）+ TOP 进程跨栏 -->
    <div class="monitor-grid">
      <template v-for="card in visibleCards" :key="card.id">
        <ComputeCard v-if="card.id === 'compute'" :snapshot="store.latestSnapshot" />
        <StorageNetworkCard v-else-if="card.id === 'storage'" :snapshot="store.latestSnapshot" />
        <SystemInfoCard v-else-if="card.id === 'system'" :info="store.systemInfoData" />
        <ProcessesCard
          v-else-if="card.id === 'processes'"
          :processes="store.latestSnapshot?.processes ?? null"
          class="span-all"
        />
        <NoteCard
          v-else-if="card.kind === 'note'"
          :title="card.title ?? ''"
          :body="card.body ?? ''"
        />
        <ShortcutCard v-else-if="card.kind === 'shortcut'" :target="card.target ?? ''" />
      </template>
    </div>

    <LayoutCustomizer v-model:show="customizing" />
    <AlertRulesModal
      v-model:show="rulesOpen"
      :active="activeAlerts"
      :events="alertState.events ?? []"
      @changed="refreshAlerts"
    />
    <!-- v1.5：通知渠道（增删改 / 启停 / 发送测试——admin）与发送记录（只读台账）两个独立 Drawer；
         发送测试后重拉发送记录（Drawer 未打开时 reload 不发请求） -->
    <NotifyChannelDrawer v-model:show="channelsOpen" @tested="logDrawer?.reload()" />
    <NotifyLogDrawer ref="logDrawer" v-model:show="logsOpen" />
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.page-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
}
.head-right {
  display: flex;
  align-items: center;
  gap: 12px;
}
.badges {
  display: flex;
  gap: 8px;
}
.banner {
  margin-bottom: 0;
}
.monitor-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
  align-items: start;
}
.span-all {
  grid-column: 1 / -1;
}
@media (max-width: 1100px) {
  .monitor-grid {
    grid-template-columns: 1fr 1fr;
  }
}
@media (max-width: 720px) {
  .monitor-grid {
    grid-template-columns: 1fr;
  }
}
</style>
