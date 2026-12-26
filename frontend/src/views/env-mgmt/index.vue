<script setup lang="ts">
/**
 * 环境管理页（PageSpec env-mgmt，hybrid；路由 /env；admin+readonly 同路由
 * 按角色渲染子集——操作区整区不渲染，ADR-018 负空间）。
 * 页头通道状态条 + 环境卡片网格（九条目：目录字段+实况+在途标记；实况三态
 * ⚠️A9——通道级不可用归页头横幅、条目级真错误才显「探测不可用」角标、未装含
 * 包名不在包数据库形态）+「有新版本可升」标记（v0.7 C5：upgrade-check 异步结论，
 * 仅 upgradeAvailable===true 渲染，只提示不自动升级）+ 任务 Drawer（历史筛选
 * 列表 / 详情输出尾部 running 5s 轮询终态即停）。安装 NPopconfirm；卡片只保留
 * 「设置」「安装」「查看任务」入口（升级/卸载/服务操作在环境设置页）。
 */
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useMessage } from 'naive-ui'
import { envInstall } from '@/api/env'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { useEnvStore } from '@/stores/env'
import { PACKAGE_MANAGER_FAMILY, dictItem } from '@/types/enums'
import type { EnvItem } from '@/types/env'
import { formatTime } from '@/utils/format'
import { t } from '@/i18n'
import EnvTaskDrawer from './components/EnvTaskDrawer.vue'
import { envSourceLabel, installedLabel } from './envMeta'
import EnvLogo from './EnvLogo.vue'
import { envTaskColumns, envTypeOptions, statusOptions } from './taskColumns'
import { useRouter } from 'vue-router'

const authStore = useAuthStore()
const store = useEnvStore()
const message = useMessage()
const router = useRouter()

/** ---- 任务 Drawer ---- */

const drawerShow = ref(false)
/** 任务 Drawer 的类型（环境任务 / 包任务）；列表页进入默认「环境任务」 */
const drawerKind = ref<'env' | 'package'>('env')

function openTasks(): void {
  drawerKind.value = 'env'
  drawerShow.value = true
  void store.loadTasks(1)
}

function onDrawerTaskClick(taskId: number): void {
  void store.loadTaskDetail(taskId)
}

/** 在途任务「查看」引导（卡片标记 → Drawer 定位任务） */
function viewRunningTask(taskId: number): void {
  drawerKind.value = 'env'
  drawerShow.value = true
  void store.loadTasks(1).then(() => store.loadTaskDetail(taskId))
}

/** ---- 安装/升级（NPopconfirm 文案含刷新索引与仓库代配提示，D-05/D-06） ---- */

const installing = ref<string | null>(null)

async function onInstall(item: EnvItem): Promise<void> {
  installing.value = item.envType
  try {
    const res = await envInstall(item.envType)
    message.success(res.action === 'upgrade' ? t('升级任务已创建') : t('安装任务已创建'))
    await store.refreshAfterWrite()
    viewRunningTask(res.taskId)
  } catch (e) {
    handleEnvError(e)
  } finally {
    installing.value = null
  }
}

/** env 域错误分流（ENV_001~006；文本与 api 3.4 一一对应） */
function handleEnvError(e: unknown): void {
  if (!(e instanceof ApiError)) return
  if (e.is('ENV_001')) {
    message.error(t('包管理器不可用（未检出 apt/dnf/yum）——无法安装/卸载'))
    return
  }
  if (e.is('ENV_003')) {
    const data = e.data as Record<string, unknown> | null
    // taskScope 区分挡路的是环境任务还是包操作任务（文案与 Drawer 定位随之不同）
    const kind = data?.taskScope === 'package' ? 'package' : 'env'
    message.error(
      kind === 'package' ? t('该环境已有包操作任务进行中') : t('该环境已有环境任务进行中')
    )
    const taskId = data?.taskId
    if (typeof taskId === 'number') {
      drawerKind.value = kind
      drawerShow.value = true
      const load = kind === 'package' ? store.loadPackageTasks(1) : store.loadTasks(1)
      void load.then(() => {
        void (kind === 'package' ? store.loadPackageTaskDetail(taskId) : store.loadTaskDetail(taskId))
      })
    }
    return
  }
  if (e.is('ENV_004')) {
    message.error(t('环境未安装'))
    void store.loadList()
    return
  }
  message.error(e.message)
}

/** ---- 通道状态条 ---- */

const channelTag = computed(() => {
  if (!store.channel.available) {
    return { text: t('包管理器不可用（安装/卸载已禁用）'), type: 'warning' as const }
  }
  const label = store.channel.family != null ? dictItem(PACKAGE_MANAGER_FAMILY, store.channel.family).label : ''
  return { text: t('包管理器：{manager}', { manager: label }), type: 'success' as const }
})

/** 卡片实况渲染辅助（v1.1 三态 ⚠️A9：installed=null 仅条目级真错误显橙——通道级
 * 不可用由页头横幅承载语义，角标降级灰「未探测」不重复渲染；false=未安装含
 * 包名不在包数据库形态） */
function installedText(item: EnvItem): { text: string; type: 'default' | 'success' | 'warning'; title: string } {
  if (item.installed === null) {
    return store.channel.available
      ? { text: t('探测不可用'), type: 'warning', title: '' }
      : { text: t('未探测'), type: 'default', title: '' }
  }
  if (!item.installed) return { text: t('未安装'), type: 'default', title: '' }
  return { text: installedLabel(item.version), type: 'success', title: item.version ?? '' }
}

/** 版本行 chip 的语义类（控制室规格 §3：语义 chip=语义色 12% 底；版本类文字等宽） */
function installedChipClass(item: EnvItem): string {
  const t = installedText(item).type
  if (t === 'success') return 'run mono'
  if (t === 'warning') return 'warn'
  return ''
}

/** 标题行状态点（控制室规格 4.1）：任务进行中=warn（换掉服务态色）；运行=run+3px 环；停止=stop */
function dotClass(item: EnvItem): string {
  if (item.runningTaskId !== null) return 'task'
  return item.serviceRunning === true ? 'on' : 'off'
}

/** 「有新版本可升」标记（C5）：仅 upgradeAvailable===true 渲染——已是最新（false）
 *  与无法判断（null：未装/通道不可用/检测失败或超时）一律不显示，不冒充结论 */
function upgradeMark(item: EnvItem): { latest: string; title: string } | null {
  const verdict = store.upgradeMap[item.envType]
  if (verdict?.upgradeAvailable !== true) return null
  const latest = verdict.latest ?? ''
  return {
    latest,
    title: t('仓库有更新的版本{version}；到「设置」的「版本」栏可升级。面板不会自动升级。', {
      version: latest !== '' ? ` ${latest}` : ''
    })
  }
}

const taskColumns = computed(() => envTaskColumns(onDrawerTaskClick))

onMounted(() => {
  void store.loadList()
})

onUnmounted(() => {
  store.stopPoll()
  store.clearTaskDetail()
  store.stopPackagePoll()
  store.clearPackageTaskDetail()
})
</script>

<template>
  <div class="page">
    <!-- 页头：通道状态条 + 刷新 + 任务入口 -->
    <n-card size="small">
      <div class="head-row">
        <n-tag :type="channelTag.type" size="small">{{ channelTag.text }}</n-tag>
        <span class="meta">{{ t('探测于 {time}', { time: formatTime(store.generatedAt) }) }}</span>
        <div class="spacer"></div>
        <n-button size="small" :loading="store.listLoading" @click="store.loadList()">{{ t('刷新') }}</n-button>
        <n-button size="small" @click="openTasks">{{ t('任务记录') }}</n-button>
      </div>
      <n-alert
        v-if="store.listError"
        type="error"
        closable
        style="margin-top: 8px"
        :title="t('环境状态加载失败')"
      >
        {{ t('环境列表加载失败，请重试。') }}
        <n-button size="tiny" @click="store.loadList()">{{ t('重试') }}</n-button>
      </n-alert>
    </n-card>

    <!-- 清单卡（控制室规格 4.1，v0.7.1 修重叠）：固定四行区——标题行（logo+名称单行
         ellipsis+右侧状态点组）/ 描述 2 行截断 / 版本 chip（等宽）+升级 warning chip
         独立成行（永不与标题同行）/ 动作右下。彩色边条已删除（无装饰性填色）。 -->
    <div class="grid">
      <article
        v-for="item in store.items"
        :key="item.envType"
        class="env-tile"
        :class="{ clickable: item.installed === true }"
        @click="item.installed === true && router.push(`/env/${item.envType}`)"
      >
        <div class="tile-head">
          <env-logo :env-type="item.envType" :size="40" />
          <div class="env-name">{{ item.displayName }}</div>
          <div class="tile-status">
            <span v-if="item.runningTaskId !== null" class="chip warn">{{ t('任务进行中') }}</span>
            <template v-if="item.installed !== false && item.unitName !== ''">
              <template v-if="item.serviceRunning !== null">
                <span class="dot" :class="dotClass(item)"></span>
                <span class="status-text">{{ item.serviceRunning ? t('运行中') : t('已停止') }}</span>
                <span class="status-text sep">·</span>
                <span class="status-text">{{ item.serviceEnabled ? t('自启开') : t('自公关') }}</span>
              </template>
              <span v-else class="status-text">{{ t('服务状态未知') }}</span>
            </template>
          </div>
        </div>
        <div class="env-desc">{{ item.description }}</div>
        <div class="tile-ver">
          <span
            class="chip"
            :class="installedChipClass(item)"
            :title="installedText(item).title || undefined"
          >
            {{ installedText(item).text }}
          </span>
          <span
            v-if="item.source"
            class="chip"
            :class="item.source === 'standard' ? 'run' : 'warn'"
            :title="t('环境来源')"
          >
            {{ envSourceLabel(item.source) }}
          </span>
          <span
            v-if="upgradeMark(item) !== null"
            class="chip warn"
            :title="upgradeMark(item)?.title"
          >
            {{ t('有新版本可升') }}
          </span>
        </div>
        <div class="tile-foot" @click.stop>
          <n-button
            v-if="item.runningTaskId !== null"
            size="tiny"
            text
            type="primary"
            @click="viewRunningTask(item.runningTaskId ?? 0)"
          >
            {{ t('查看任务') }}
          </n-button>
          <template v-if="authStore.isAdmin && store.channel.available">
            <n-button
              v-if="item.installed === true"
              size="small"
              type="primary"
              @click="router.push(`/env/${item.envType}`)"
            >
              {{ t('设置') }}
            </n-button>
            <n-popconfirm v-else-if="item.installed === false" @positive-click="onInstall(item)">
              <template #trigger>
                <n-button size="small" type="primary" :loading="installing === item.envType">
                  {{ t('安装') }}
                </n-button>
              </template>
              {{ t('将安装 {name}，大约几分钟。', { name: item.displayName }) }}
            </n-popconfirm>
          </template>
        </div>
      </article>
    </div>

    <!-- 任务 Drawer -->
    <env-task-drawer
      v-model:show="drawerShow"
      v-model:kind="drawerKind"
      :columns="taskColumns"
      :env-type-options="envTypeOptions"
      :status-options="statusOptions"
      @refresh="store.loadTasks(1)"
    />

  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.head-row {
  display: flex;
  align-items: center;
  gap: 12px;
}
.spacer {
  flex: 1;
}
.meta {
  font-size: 12px;
  opacity: 0.65;
}
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
}
/* 卡片（规格 §3）：surface-1 + 1px line + 10px 圆角；无彩色边条；hover 只提亮 border */
.env-tile {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 14px 16px 12px;
  border-radius: 10px;
  border: 1px solid var(--dg-line);
  background: var(--dg-surface-1);
  transition: border-color 0.15s ease;
}
.env-tile.clickable {
  cursor: pointer;
}
.env-tile.clickable:hover {
  border-color: color-mix(in srgb, var(--dg-primary) 35%, var(--dg-line));
}
/* 行 1：logo + 名称（单行 ellipsis）+ 右侧状态点组（flex 不压缩） */
.tile-head {
  display: flex;
  gap: 12px;
  align-items: center;
  min-width: 0;
}
.env-name {
  flex: 1;
  min-width: 0;
  font-weight: 600;
  font-size: 15px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--dg-text-1);
}
.tile-status {
  flex: none;
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
}
/* 状态点（规格 §3）：7px 圆点 + text-2 文字成对；运行态外加 3px run 14% 环 */
.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex: none;
  background: var(--dg-idle);
}
.dot.on {
  background: var(--dg-run);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--dg-run) 14%, transparent);
}
.dot.off {
  background: var(--dg-stop);
}
.dot.task {
  background: var(--dg-warn);
}
.status-text {
  color: var(--dg-text-2);
}
.sep {
  opacity: 0.4;
}
/* 行 2：描述 2 行截断 */
.env-desc {
  font-size: 12px;
  color: var(--dg-text-2);
  line-height: 1.45;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
/* 行 3：版本 chip + 升级 chip——独立成行，永不与标题同行（v0.7.1 修重叠） */
.tile-ver {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
/* chip（规格 §3）：中性=surface-2 底+text-2 字；语义=语义色 12% 底+语义色字；全圆 */
.chip {
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 12px;
  background: var(--dg-surface-2);
  color: var(--dg-text-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.chip.run {
  background: color-mix(in srgb, var(--dg-run) 12%, transparent);
  color: var(--dg-run);
}
.chip.warn {
  background: color-mix(in srgb, var(--dg-warn) 12%, transparent);
  color: var(--dg-warn);
}
/* 版本类 chip 内文字等宽（规格 §1.3） */
.chip.mono {
  font-family: var(--dg-font-mono);
}
/* 行 4：动作右下 */
.tile-foot {
  margin-top: auto;
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  align-items: center;
}
</style>
