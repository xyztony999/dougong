<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useMonitorStore } from '@/stores/monitoring'
import ComputeCard from './components/ComputeCard.vue'
import LayoutCustomizer from './components/LayoutCustomizer.vue'
import NoteCard from './components/NoteCard.vue'
import ProcessesCard from './components/ProcessesCard.vue'
import ResourceBar from './components/ResourceBar.vue'
import ShortcutCard from './components/ShortcutCard.vue'
import StorageNetworkCard from './components/StorageNetworkCard.vue'
import SystemInfoCard from './components/SystemInfoCard.vue'
import type { MonitorLayoutItem } from '@/types/monitoring'

/**
 * 监控概览（PageSpec 6.1，路由 /monitoring，admin+readonly 完全一致——ADR-018 全可看；
 * 2026-11-23 起为登录后默认首页）。v1.3 三栏均衡拆卡 + 概览自定义（api v1.3）：
 * 统计条模块入口可显隐（ResourceBar 过滤）；四张卡（算力/存储与网络/系统信息/TOP
 * 进程）可显隐 + 拖拽排序——布局按用户存库（GET/POST /monitoring/layout），弹层
 * 编辑即时生效、防抖保存。轮询生命周期与页面挂载/卸载配对——快照 3s + 系统信息 60s
 * （store 内集中管理，document.hidden 暂停、恢复可见立即拉取；onUnmounted 清全部）。
 */
const store = useMonitorStore()
const customizing = ref(false)

onMounted(() => {
  store.startRealtimePolling()
  void store.loadLayout()
})

onUnmounted(() => {
  store.stopRealtimePolling()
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
      <h3 class="page-title">监控概览</h3>
      <!-- 数据滞后/连接中断顶角角标（orange；保留上次数据，恢复后自动消失——轮询不停） -->
      <div class="head-right">
        <div class="badges">
          <n-tag v-if="store.connectionLost" type="warning" size="small" :bordered="false">
            连接中断
          </n-tag>
          <n-tag v-else-if="store.stale" type="warning" size="small" :bordered="false">
            数据滞后
          </n-tag>
          <n-tag v-if="store.layoutSaveError" type="warning" size="small" :bordered="false">
            布局保存失败
          </n-tag>
        </div>
        <n-button size="small" quaternary @click="customizing = true">自定义</n-button>
      </div>
    </div>

    <!-- degraded 横幅（D-08：部分指标采集失败，缺失项暂不显示，不虚构数据） -->
    <n-alert v-if="store.latestSnapshot?.degraded === true" type="info" class="banner">
      本轮部分指标采集失败，缺失项暂不显示，不影响其他指标
    </n-alert>

    <!-- MON_004 空态：启动后尚无成功采样（内联提示，轮询不停止） -->
    <n-alert v-if="store.initializing" type="default" class="banner">监控数据初始化中</n-alert>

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
