<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { usePanelStore } from '@/stores/panel'
import { t } from '@/i18n'
import { httpsRestartBannerText } from '@/types/panel'
import BindDomainCard from './components/BindDomainCard.vue'
import EntryPathCard from './components/EntryPathCard.vue'
import HttpsCard from './components/HttpsCard.vue'
import AppearanceCard from './components/AppearanceCard.vue'
import LanguageCard from './components/LanguageCard.vue'
import MenuVisibilityCard from './components/MenuVisibilityCard.vue'
import ListenCard from './components/ListenCard.vue'
import RateLimitCard from './components/RateLimitCard.vue'
import SessionCard from './components/SessionCard.vue'
import UpdateCheckCard from './components/UpdateCheckCard.vue'

const panelStore = usePanelStore()
const route = useRoute()
const router = useRouter()

/** 设置分类标签（v2.4 顶部胶囊导航；四组沿用原分组，原「关于」更名为「更新」） */
type SettingsTab = 'general' | 'network' | 'security' | 'update'
const TABS: ReadonlyArray<{ id: SettingsTab; label: string }> = [
  { id: 'general', label: '常规' },
  { id: 'network', label: '网络与访问' },
  { id: 'security', label: '安全与证书' },
  { id: 'update', label: '更新与升级' }
]

function tabFromQuery(value: unknown): SettingsTab {
  const raw = Array.isArray(value) ? value[0] : value
  return raw === 'network' || raw === 'security' || raw === 'update' ? raw : 'general'
}

const activeTab = ref<SettingsTab>(tabFromQuery(route.query.tab))
watch(
  () => route.query.tab,
  (value) => {
    activeTab.value = tabFromQuery(value)
  }
)

function selectTab(id: SettingsTab): void {
  if (activeTab.value === id) return
  activeTab.value = id
  const query = { ...route.query }
  if (id === 'general') delete query.tab
  else query.tab = id
  void router.replace({ query }).catch(() => {})
}

/**
 * 页面级横幅（PageSpec 5.1；v1.5 +会话时长横幅；v1.8 +HTTPS 待重启横幅）：
 * - pendingRestart=true → 待重启警示（不可手动消除，重启后随 false 自动消失，D-P02）
 * - session.pending !== null → 会话时长待重启警示（与监听横幅各自独立判定、可同时出现；
 *   重启后随 pending=null 自动消失，D-P23 派生标识不落库）
 * - HTTP 明文 + https.mode=off → 建议启用 HTTPS（FR-07 建议但不强制；模式非 off 不展示）
 * - https.restartPending=true → HTTPS 模式修改待重启警示（A-P3：配置即时保存、监听随重启
 *   生效；含当前按启动时的哪种方式在服务；与监听/会话横幅各自独立判定、可同时出现，
 *   重启后随 restartPending=false 自动消失，api v3.4 D-P26/F6）
 * 横幅全局置顶，不随设置标签切换隐藏（高优先级提醒始终可见）。
 */
const showSessionPending = computed(() => panelStore.configDetail?.session.pending != null)
const showHttpHint = computed(
  () => window.location.protocol === 'http:' && panelStore.configDetail?.https.mode === 'off'
)
const httpsRestartBanner = computed(() =>
  httpsRestartBannerText(panelStore.configDetail?.https.bootMode)
)

function retry(): void {
  void panelStore.loadConfig()
  void panelStore.loadCertStatus()
}

onMounted(() => {
  // configDetail 与 certStatus 并行拉取（PageSpec 5.1 Card 5 数据源；两角色均可见）
  void panelStore.loadConfig()
  void panelStore.loadCertStatus()
})
</script>

<template>
  <div class="page">
    <n-alert
      v-if="panelStore.pendingRestart"
      type="warning"
      :title="t('监听配置待重启生效')"
      :closable="false"
    >
      {{ t('监听配置已修改，重启服务后生效（systemctl restart dougong）') }}
    </n-alert>
    <n-alert
      v-if="showSessionPending"
      type="warning"
      :title="t('会话时长已修改，重启服务后生效')"
      :closable="false"
    >
      {{ t('会话时长已修改，重启服务后生效（systemctl restart dougong）') }}
    </n-alert>
    <n-alert
      v-if="panelStore.configDetail?.https.restartPending === true"
      type="warning"
      :title="t('HTTPS 模式修改待重启生效')"
      :closable="false"
    >
      {{ httpsRestartBanner }}
    </n-alert>
    <n-alert v-if="showHttpHint" type="info" :title="t('建议启用 HTTPS')" :closable="false">
      {{ t('当前使用 HTTP 明文连接，建议启用 HTTPS（设置页下方可配置）') }}
    </n-alert>

    <n-spin v-if="panelStore.configLoading && panelStore.configDetail === null" class="loading">
      <div class="loading-inner">{{ t('正在加载面板配置…') }}</div>
    </n-spin>
    <n-result
      v-else-if="panelStore.configError && panelStore.configDetail === null"
      status="error"
      :title="t('配置加载失败')"
      :description="t('请检查面板服务是否可达后重试。')"
    >
      <template #footer>
        <n-button type="primary" :loading="panelStore.configLoading" @click="retry">{{ t('重试') }}</n-button>
      </template>
    </n-result>

    <!-- 顶部胶囊分类标签 + 双列卡片（短卡并排 / 长卡整行跨列；v2.4 设置页改版）。
         Card 语义编号不变：常规=Card 1/2/10；网络与访问=Card 3/4/8/9；安全与证书=Card 5/7；更新=Card 6。 -->
    <template v-else-if="panelStore.configDetail !== null">
      <div class="settings-tabs" role="tablist" :aria-label="t('设置分类')">
        <button
          v-for="tab in TABS"
          :id="`settings-tab-${tab.id}`"
          :key="tab.id"
          type="button"
          role="tab"
          class="settings-tab"
          :class="{ active: activeTab === tab.id }"
          :aria-selected="activeTab === tab.id"
          :aria-controls="`settings-panel-${tab.id}`"
          :data-testid="`settings-tab-${tab.id}`"
          @click="selectTab(tab.id)"
        >
          {{ t(tab.label) }}
        </button>
      </div>

      <div
        v-show="activeTab === 'general'"
        id="settings-panel-general"
        class="settings-grid"
        role="tabpanel"
        aria-labelledby="settings-tab-general"
      >
        <div class="settings-cell">
          <appearance-card />
        </div>
        <div class="settings-cell">
          <language-card />
        </div>
        <div class="settings-cell span-2">
          <menu-visibility-card />
        </div>
      </div>

      <div
        v-show="activeTab === 'network'"
        id="settings-panel-network"
        class="settings-grid"
        role="tabpanel"
        aria-labelledby="settings-tab-network"
      >
        <div class="settings-cell">
          <listen-card :detail="panelStore.configDetail" />
        </div>
        <div class="settings-cell">
          <rate-limit-card :detail="panelStore.configDetail" />
        </div>
        <div class="settings-cell">
          <entry-path-card :detail="panelStore.configDetail" />
        </div>
        <div class="settings-cell">
          <bind-domain-card :detail="panelStore.configDetail" />
        </div>
      </div>

      <div
        v-show="activeTab === 'security'"
        id="settings-panel-security"
        class="settings-grid"
        role="tabpanel"
        aria-labelledby="settings-tab-security"
      >
        <div class="settings-cell span-2">
          <https-card :detail="panelStore.configDetail" />
        </div>
        <div class="settings-cell span-2">
          <session-card :detail="panelStore.configDetail" />
        </div>
      </div>

      <div
        v-show="activeTab === 'update'"
        id="settings-panel-update"
        class="settings-grid"
        role="tabpanel"
        aria-labelledby="settings-tab-update"
      >
        <div class="settings-cell span-2">
          <update-check-card :detail="panelStore.configDetail" />
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
  max-width: 1040px;
  min-width: 0;
}
.settings-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  padding: 6px 8px;
  margin: -6px -8px 0;
  border-radius: 12px;
  background: var(--dg-surface-0);
}
.settings-tab {
  display: inline-flex;
  align-items: center;
  height: 34px;
  padding: 0 16px;
  border: 1px solid var(--dg-line);
  border-radius: 999px;
  background: transparent;
  color: var(--dg-text-2);
  font: inherit;
  font-size: 13px;
  line-height: 1;
  white-space: nowrap;
  cursor: pointer;
  transition: color 0.15s, background-color 0.15s, border-color 0.15s;
}
.settings-tab:hover {
  color: var(--dg-text-1);
  background: var(--dg-surface-3);
}
.settings-tab.active {
  color: var(--dg-text-1);
  font-weight: 500;
  background: color-mix(in srgb, var(--dg-accent-nav) 16%, var(--dg-surface-1));
  border-color: color-mix(in srgb, var(--dg-accent-nav) 55%, var(--dg-line));
}
.settings-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  align-items: stretch;
  min-width: 0;
}
.settings-cell {
  display: flex;
  min-width: 0;
}
.settings-cell > :deep(.n-card) {
  flex: 1;
  min-width: 0;
}
.settings-cell.span-2 {
  grid-column: 1 / -1;
}
@media (min-width: 1101px) {
  .settings-tabs {
    position: sticky;
    top: 0;
    z-index: 3;
    margin-left: -12px;
    margin-right: -12px;
    padding-left: 12px;
    padding-right: 12px;
  }
}
@media (max-width: 900px) {
  .settings-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .settings-cell.span-2 {
    grid-column: auto;
  }
}
.loading {
  padding: 48px 0;
}
.loading-inner {
  padding: 24px 48px;
  font-size: 13px;
  opacity: 0.65;
}
</style>
