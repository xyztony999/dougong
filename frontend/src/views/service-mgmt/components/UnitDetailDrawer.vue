<script setup lang="ts">
/**
 * unit 属性 / 日志 Drawer（PageSpec 第 6 节）：右侧 760px（v1.1 由 480px 加宽——日志按行
 * 阅读需要横向空间，属性区块在 760px 下仍为单列 NDescriptions）。
 * - 「属性 / 日志」两页签（v1.1）；**「日志」页签是否渲染由服务端字段 canViewLogs 决定
 *   （v1.2 用户裁决 1，D-12——admin 恒渲染；canViewLogs=false 不渲染页签也不置灰占位，
 *   整条页签条不显示回到单区块属性形态，属性区块下方灰字说明原因）；前端不根据服务名称
 *   自行判断、不内置任何名称前缀**；
 * - 切到「日志」页签才发起首次日志请求（不预取）；同一服务再次进入沿用已加载内容（store 判定）；
 * - Drawer 头部「刷新」图标按钮重拉 unitDetail（打开时刻快照不自动刷新）；
 * - Drawer 内无变更类操作按钮；SVC_003 → NEmpty「该服务已不存在」；SVC_008 → NAlert 错误
 *   （不显示过期数据，I-01）。
 * 日志页签（PageSpec 6.1）：控件条（行数档位 / 实时跟随开关 / 重新加载）+ 等宽只读日志区
 * （行 key=cursor、时间本地时区、正文纯文本渲染、跟随开启且位于底部时自动滚动、
 * 截断分隔行「中间部分日志未显示」、空态）；跟随为 2 秒轮询续读，启停在 store 内配对清理。
 */
import { computed, nextTick, ref, watch } from 'vue'
import { useThemeVars } from 'naive-ui'
import { RefreshOutline } from '@vicons/ionicons5'
import { t } from '@/i18n'
import { useServiceStore } from '@/stores/service'
import { LOG_TAIL_OPTIONS } from '@/types/service'
import type { LogTailLines } from '@/types/service'
import { formatDateTime, formatTime } from '@/utils/format'
import UnitPropsBlock from './UnitPropsBlock.vue'

const store = useServiceStore()
const themeVars = useThemeVars()

const show = computed<boolean>({
  get: () => store.drawerOpen,
  set: (v) => {
    if (!v) store.closeDrawer()
  }
})

const detail = computed(() => store.unitDetail)

/** 「日志」页签可见性 = 服务端 canViewLogs（v1.2 D-12 权威口径，前端不自行推断） */
const canViewLogs = computed(() => detail.value?.canViewLogs === true)

type DrawerTab = 'props' | 'logs'
const activeTab = ref<DrawerTab>('props')

// 打开抽屉（含在列表中打开另一个服务）默认停在「属性」页签并调用 unitDetail（PageSpec 第 6 节）
watch(
  () => [store.drawerOpen, store.drawerName] as const,
  () => {
    activeTab.value = 'props'
  }
)

// 切到「日志」页签才发起首次日志请求；切回「属性」页签即停跟随（PageSpec 6.1 停止条件）
watch(activeTab, (tab) => {
  if (tab === 'logs') {
    store.onLogTabOpened()
  } else {
    store.stopLogFollow()
  }
})

// detail 刷新后 canViewLogs 变 false（如角色被改）：收回单区块形态并停止跟随
watch(canViewLogs, (v) => {
  if (!v) {
    activeTab.value = 'props'
    store.stopLogFollow()
  }
})

/** ---- 控件条（6.1） ---- */

const lineOptions = computed(() =>
  LOG_TAIL_OPTIONS.map((n) => ({ label: t('{n} 行', { n }), value: n }))
)

/** 档位变更走 store.setLogLines：重新加载最近 N 行（读取位置重置、跟随状态保持） */
function onLinesChange(v: number): void {
  store.setLogLines(v as LogTailLines)
}

/** ---- 日志区（等宽只读滚动区） ---- */

const logScrollRef = ref<HTMLElement | null>(null)
/** 滚动条位于底部（距底 < 24px）——跟随追加后自动滚到底的前提；向上滚动即暂停自动滚动 */
const atBottom = ref(true)

function onLogScroll(): void {
  const el = logScrollRef.value
  if (el === null) return
  atBottom.value = el.scrollHeight - el.scrollTop - el.clientHeight < 24
}

function scrollLogToBottom(): void {
  const el = logScrollRef.value
  if (el === null) return
  el.scrollTop = el.scrollHeight
  atBottom.value = true
}

// 跟随开启且位于底部时，新内容追加后自动滚到底（行数组为整体替换，引用变化即触发）
watch(
  () => store.logRows,
  () => {
    if (store.logFollowing && atBottom.value) void nextTick(scrollLogToBottom)
  }
)
</script>

<template>
  <n-drawer v-model:show="show" :width="760" placement="right">
    <!-- NDrawerContent 无 header-extra 插槽（naive-ui 仅 NCard 系提供；插槽面
         = header/default/footer，DrawerContent.mjs:65-81）——标题行自绘：
         标题 + 刷新按钮，closable 关闭图标由组件独立渲染于行尾。 -->
    <n-drawer-content closable>
      <template #header>
        <div class="drawer-header">
          <span class="drawer-header__title">{{ store.drawerName ?? t('服务属性') }}</span>
          <n-button
            quaternary
            circle
            size="small"
            :loading="store.detailLoading"
            :title="t('刷新')"
            @click="store.refreshDetail()"
          >
            <template #icon>
              <n-icon><RefreshOutline /></n-icon>
            </template>
          </n-button>
        </div>
      </template>

      <!-- SVC_008：通道不可用（不显示过期数据，I-01） -->
      <n-alert
        v-if="store.detailError === 'unavailable'"
        type="error"
        :title="t('systemd 不可用，无法获取服务属性')"
      />
      <!-- SVC_003：unit 已不存在 -->
      <n-empty
        v-else-if="store.detailError === 'notfound'"
        :description="t('该服务已不存在')"
        class="state-block"
      />
      <!-- 首次加载中 -->
      <n-spin
        v-else-if="store.detailLoading && detail === null"
        class="state-block"
      />
      <template v-else-if="detail !== null">
        <!-- 「属性 / 日志」两页签（日志页签仅 canViewLogs=true 渲染，v1.2 D-12） -->
        <n-tabs v-if="canViewLogs" v-model:value="activeTab" type="line" size="small">
          <n-tab-pane name="props" :tab="t('属性')" display-directive="show">
            <unit-props-block :detail="detail" />
          </n-tab-pane>
          <n-tab-pane name="logs" display-directive="show">
            <!-- 页签标题旁跟随状态：blue 小圆点 +「跟随中」，关闭即消失（6.1） -->
            <template #tab>
              <span class="tab-label">
                {{ t('日志') }}
                <template v-if="store.logFollowing">
                  <span class="follow-dot" :style="{ background: themeVars.infoColor }" />
                  <span class="follow-text">{{ t('跟随中') }}</span>
                </template>
              </span>
            </template>

            <!-- 控件条（档位 / 实时跟随 / 重新加载——均为查看类，点击即生效，无确认类按钮） -->
            <div class="log-controls">
              <n-select
                :value="store.logLines"
                :options="lineOptions"
                size="small"
                class="log-lines"
                @update:value="onLinesChange"
              />
              <!-- 1000 行档位单次响应上限约 4 MiB（api 实现约定 ④）——选高档位时如实提示 -->
              <span v-if="store.logLines === 1000" class="lines-hint">{{ t('单次返回的内容较大') }}</span>
              <div class="follow-ctl">
                <n-switch
                  :value="store.logFollowing"
                  size="small"
                  @update:value="store.setLogFollowing"
                />
                <span class="follow-label">{{ t('实时跟随') }}</span>
              </div>
              <n-button size="small" :loading="store.logLoading" @click="store.reloadLogs()">
                {{ t('重新加载') }}
              </n-button>
            </div>

            <!-- SVC_009：读取失败 → NAlert + 服务端原因（实现约定 ① 固定文案）+「重新加载」；
                 网络中断 → 保留已加载内容 +「重试」；AUTH_008 续取被拒 → 清空 + 权限说明；
                 SVC_003 → NEmpty「该服务已不存在」 -->
            <n-alert v-if="store.logError === 'unavailable'" type="error" :title="t('无法读取该服务的日志')">
              <div class="alert-body">
                <span>{{ store.logErrorReason ?? t('读取日志时出现意外错误') }}</span>
                <n-button size="tiny" @click="store.reloadLogs()">{{ t('重新加载') }}</n-button>
              </div>
            </n-alert>
            <n-alert v-else-if="store.logError === 'network'" type="warning" :title="t('连接中断')">
              <div class="alert-body">
                <span>{{ t('网络连接已中断，已加载的日志内容保留。') }}</span>
                <n-button size="tiny" @click="store.reloadLogs()">{{ t('重试') }}</n-button>
              </div>
            </n-alert>
            <n-alert
              v-else-if="store.logError === 'forbidden'"
              type="warning"
              :title="t('权限不足：应用的运行日志仅管理员可查看')"
            >
              <div class="alert-body">
                <span>{{ t('当前账号已无查看该日志的权限。') }}</span>
                <n-button size="tiny" @click="store.closeDrawer()">{{ t('关闭') }}</n-button>
              </div>
            </n-alert>
            <n-empty
              v-else-if="store.logError === 'notfound'"
              :description="t('该服务已不存在')"
              class="log-state"
            />
            <template v-else>
              <!-- 首次加载中 -->
              <n-spin v-if="store.logLoading && store.logRows.length === 0" class="log-state" />
              <!-- 空态：该服务暂无日志（常态非错误） -->
              <n-empty
                v-else-if="store.logRows.length === 0"
                :description="t('该服务暂无日志')"
                class="log-state"
              />
              <div v-else class="log-wrap">
                <!-- 等宽只读滚动区：行 key=cursor（同一时间戳可有多条、追加后下标漂移，实现约定 ⑤）；
                     正文纯文本渲染（插值自动转义，不当作 HTML 解析）；长行横向滚动不换行 -->
                <div ref="logScrollRef" class="log-area" @scroll="onLogScroll">
                  <template v-for="row in store.logRows" :key="row.key">
                    <!-- truncated=true 的续取在追加位置插入分隔行（api D-11） -->
                    <div
                      v-if="row.kind === 'gap'"
                      class="log-gap"
                      :style="{ color: themeVars.warningColor }"
                    >
                      {{ t('中间部分日志未显示') }}
                    </div>
                    <div v-else class="log-line">
                      <!-- 时间=本地时区 HH:mm:ss（悬浮显示完整时间）；读取位置标识本身不展示（FR-10 ①） -->
                      <span class="log-ts" :title="formatDateTime(row.ts)">{{
                        formatTime(row.ts)
                      }}</span>
                      <span class="log-msg">{{ row.message }}</span>
                    </div>
                  </template>
                </div>
                <!-- 用户向上滚动即暂停自动滚动，右下角「回到底部」恢复 -->
                <n-button
                  v-if="!atBottom"
                  size="tiny"
                  secondary
                  class="back-bottom"
                  @click="scrollLogToBottom"
                >
                  {{ t('回到底部') }}
                </n-button>
              </div>
            </template>
          </n-tab-pane>
        </n-tabs>

        <!-- canViewLogs=false（v1.2 条件负空间）：单区块属性形态——页签条不渲染、不置灰占位；
             不发起日志请求（无入口；伪造请求由服务端守卫拒绝）；下方灰字说明原因 -->
        <template v-else>
          <unit-props-block :detail="detail" />
          <div class="logs-admin-note">{{ t('应用的运行日志仅管理员可查看') }}</div>
        </template>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<style scoped>
.state-block {
  padding: 48px 0;
}
.drawer-header {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-width: 0;
}
.drawer-header__title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tab-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.follow-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
}
.follow-text {
  font-size: 12px;
  opacity: 0.75;
}
.log-controls {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 12px;
}
.log-lines {
  width: 110px;
}
.lines-hint {
  font-size: 12px;
  opacity: 0.6;
}
.follow-ctl {
  display: flex;
  align-items: center;
  gap: 8px;
}
.follow-label {
  font-size: 13px;
  opacity: 0.8;
}
.alert-body {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.log-state {
  padding: 48px 0;
}
.log-wrap {
  position: relative;
}
.log-area {
  height: calc(100vh - 320px);
  min-height: 240px;
  overflow: auto;
  font-size: 12px;
  line-height: 1.7;
}
.log-line {
  display: flex;
  gap: 12px;
}
.log-ts {
  flex: none;
  opacity: 0.65;
  font-variant-numeric: tabular-nums;
}
.log-msg {
  white-space: pre;
  font-family: var(--dg-font-mono);
}
.log-gap {
  margin: 6px 0;
  font-size: 12px;
}
.back-bottom {
  position: absolute;
  right: 12px;
  bottom: 12px;
}
.logs-admin-note {
  margin-top: 12px;
  font-size: 12px;
  opacity: 0.6;
}
</style>
