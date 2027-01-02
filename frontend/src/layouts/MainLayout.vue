<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import { appearanceGet, appearanceUpdate, languageGet, languageUpdate } from '@/api/panel'
import {
  DEFAULT_PALETTE,
  isPalette,
  isThemeChoice,
  paletteChoice,
  resolvedDark,
  setPaletteChoice,
  setThemeChoice,
  themeChoice
} from '@/appearance'
import { currentLang, isLang, setLang, t } from '@/i18n'
import { useRoute, useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import { NIcon } from 'naive-ui'
import type { MenuOption } from 'naive-ui'
import type { Component } from 'vue'
import {
  AppsOutline,
  CloudDownloadOutline,
  CloudUploadOutline,
  ConstructOutline,
  CubeOutline,
  DocumentTextOutline,
  FlameOutline,
  FolderOutline,
  GitNetworkOutline,
  GlobeOutline,
  HelpCircleOutline,
  InformationCircleOutline,
  KeyOutline,
  LanguageOutline,
  LockClosedOutline,
  MoonOutline,
  PeopleOutline,
  PersonCircleOutline,
  PersonOutline,
  PieChartOutline,
  PowerOutline,
  PulseOutline,
  RocketOutline,
  ServerOutline,
  SettingsOutline,
  ShieldCheckmarkOutline,
  SunnyOutline,
  SwapHorizontalOutline,
  TerminalOutline,
  TimeOutline,
  TimerOutline,
  TrashOutline,
  TrendingUpOutline
} from '@vicons/ionicons5'
import { logout } from '@/api/auth'
import { ApiError } from '@/api/http'
import { useDbCrumbs } from '@/composables/useDbCrumbs'
import type { DbCrumb } from '@/composables/useDbCrumbs'
import { useAuthStore } from '@/stores/auth'
import { usePanelStore } from '@/stores/panel'
import { useNavigationStore } from '@/stores/navigation'
import { NAV_TEXT } from '@/router/navFailure'
import { useDelayedTrue } from '@/composables/useDelayedTrue'
import { collectMenuPaths, resolveMenuValue } from './menuHighlight'
import { filterMenuByHidden } from './menuVisibility'
import { useClosingOverlayForwarder } from './closingOverlayClick'
import { PANEL_ROLE, dictItem } from '@/types/enums'
import type { PanelMenuItem } from '@/types/panel'
import { withBase } from '@/utils/base'
import NewVersionDialog from '@/components/NewVersionDialog.vue'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const authStore = useAuthStore()
const panelStore = usePanelStore()
const nav = useNavigationStore()

/** 面板图标：public/ 下的文件不参与打包，地址要自己带上应用基址（utils/base） */
const logoSrc = withBase('/favicon.svg')

/** 切换超过这么久还没完成才显示「正在加载页面…」（缓存命中的切换几十毫秒就完成，不该闪一下）。 */
const NAV_SLOW_AFTER_MS = 200
const navLoadingText = computed(() => NAV_TEXT.loading)

function renderIcon(icon: Component): () => ReturnType<typeof h> {
  return () => h(NIcon, null, { default: () => h(icon) })
}

/**
 * 侧边菜单 = menuList 服务端下发（panel-core PageSpec 第 7 节 / api D-P07）：
 * 服务端按角色 / 有效权限过滤（admin 全量 / readonly 查看类），前端不硬编码菜单。
 * v1.15（v3.11 D-P35/D-P36）：渲染层再叠加当前账号隐藏集合（filterMenuByHidden），
 * 隐藏 ≠ 禁用——顶栏标题 / 面包屑 / 路由仍取未过滤的 menuItems。
 * 图标名为 ModuleMenuRegistry 登记字符串，前端维护映射（未知名兜底，tasks 偏差 2）。
 */
const MENU_ICONS: Readonly<Record<string, Component>> = {
  people: PeopleOutline,
  time: TimeOutline,
  document: DocumentTextOutline,
  // 菜单图标唯一性规则（CONTRIBUTING「必须遵守的约定」）：每个菜单项一个不同图标；
  // 新增/调整菜单 icon 键时同步 menuIcons.test.ts，后端登记键也必须唯一。
  // shield 仅服务器安全使用；角色管理改用 key（钥匙=权限/授权）。
  shield: ShieldCheckmarkOutline,
  key: KeyOutline,
  settings: SettingsOutline,
  info: InformationCircleOutline,
  // 「用户与安全」分组子项（main.go 登记：users=person / sessions=time /
  // audit-logs=document / profile=person-circle）——分组用 people，与子项区分
  person: PersonOutline,
  'person-circle': PersonCircleOutline,
  // monitoring 菜单项（backend main.go 菜单登记：monitoring=pulse / monitoring-history=trend）
  pulse: PulseOutline,
  trend: TrendingUpOutline,
  // service-mgmt 菜单项（main.go ModuleMenuRegistry 登记名 services；server 为
  // 预置键保留兼容，未命中兜底 AppsOutline）。
  // 图标订正（控制室视觉轮 2026-12-09，规格 §5）：services/server → PowerOutline——
  // 启停/自启是该页主动作；原 ServerOutline 为椭圆堆叠鼓形，被用户误读为数据库。
  services: PowerOutline,
  server: PowerOutline,
  // file-manager 菜单项（main.go 登记名 files；folder 预置键保留兼容，同上兜底口径）
  files: FolderOutline,
  folder: FolderOutline,
  trash: TrashOutline,
  // v0.8.1 B3 磁盘配额菜单项（/files/quota；后端菜单登记 icon 键为 quota，未命中兜底 AppsOutline）
  quota: PieChartOutline,
  // site-mgmt 菜单项（后端模块 todo：「网站管理」globe /「SSL 证书」lock 预置映射，同上兜底口径）
  globe: GlobeOutline,
  lock: LockClosedOutline,
  // database-mgmt 菜单项（后端模块 todo：「数据库」database 预置映射，同上兜底口径）。
  // 图标订正（规格 §5）：database → ServerOutline——鼓形（椭圆堆叠）是数据库的正宗
  // 字形；原圆盘图标语义不符。
  database: ServerOutline,
  // terminal 菜单项（后端模块 todo：ModuleMenuRegistry 登记名暂按 terminal 预置映射；
  // 菜单项仅对 admin 下发——ADR-018 禁 Web 终端，readonly 零可达，服务端不下发即无入口）
  terminal: TerminalOutline,
  // firewall 菜单项（main.go 登记 icon=flame → 火焰；菜单项对 admin/readonly 均下发——
  // ADR-018 全可看，readonly 可进入查看）
  flame: FlameOutline,
  // docker-mgmt 菜单项（main.go 登记 icon 键 container（A-D19），此处映射 CubeOutline；
  // docker 预置键保留兼容，未命中兜底 AppsOutline；菜单项对 admin/readonly 均下发——
  // ADR-018 全可看，readonly 可进入查看五类清单与日志）
  docker: CubeOutline,
  container: CubeOutline,
  // quick-deploy 菜单项（main.go 登记 icon=rocket → 火箭；与容器管理的 container 区分）
  rocket: RocketOutline,
  // cron-backup 菜单项（后端模块 todo：「计划任务」cron /「备份」backup 预置映射，同上兜底口径；
  // 菜单项对 admin/readonly 均下发——ADR-018 全可看，readonly 可进入查看，操作面为其不可见）
  cron: TimerOutline,
  backup: CloudUploadOutline,
  // env-mgmt 菜单项（main.go 登记 icon=env；两角色下发——ADR-018 全可看）
  env: CloudDownloadOutline,
  // app-mgmt 菜单项（main.go 登记 icon=apps；两角色下发——ADR-018 全可看，
  // 日志 admin 专属 ⚠️A8：readonly 操作面不渲染+日志接口越界 AUTH_008 兜底）
  apps: AppsOutline,
  // db-tools 菜单项（main.go 登记 icon=dbtool；两角色下发——ADR-018 目录/任务可看，
  // 工具访问整体 admin 专属 ⚠️A10：readonly 操作面不渲染+工具路径 gating 不可达）
  dbtool: ConstructOutline,
  // k8s 菜单项（main.go 登记 icon=k8s → GitNetworkOutline 集群/网络拓扑；与数据库
  // ServerOutline 区分）
  k8s: GitNetworkOutline,
  // migration 菜单项（api-panel-core v3.9 B.2-9 菜单登记 icon=swap；两角色同项——ADR-018 观测全可看，
  // 写入口 admin 专属：前端不渲染 + 后端 RequirePerm(migration.manage) 双保险）
  swap: SwapHorizontalOutline,
  // help 菜单项（api-help.md v1.0 §3.1 / §4.6 XM-1：icon=help / order=920 / 无 Permission /
  // Visibility=[admin, readonly]；HelpCircleOutline 为 @vicons/ionicons5 既有真实导出；
  // 未命中仍兜底 AppsOutline）
  help: HelpCircleOutline
}

function resolveIcon(name: string): Component {
  return MENU_ICONS[name] ?? AppsOutline
}

function toMenuOptions(items: PanelMenuItem[]): MenuOption[] {
  return [...items]
    .sort((a, b) => a.order - b.order)
    .map((it) => {
      const option: MenuOption = {
        // 菜单接口仍下发中文 title（不改接口）；侧栏按当前界面语言翻译显示
        label: t(it.title),
        key: it.path !== '' ? it.path : it.key,
        icon: renderIcon(resolveIcon(it.icon))
      }
      // 契约：叶子节点后端序列化为 children:null（非 undefined），双防护。
      const kids = it.children
      if (kids != null && kids.length > 0) {
        option.children = toMenuOptions(kids)
      }
      return option
    })
}

const menuOptions = computed<MenuOption[]>(() =>
  toMenuOptions(filterMenuByHidden(panelStore.menuItems, panelStore.hiddenMenus))
)

/** 侧栏折叠态（品牌区折叠时仅留 logo）。 */
const siderCollapsed = ref(false)

/** 顶栏标题（D-P18）：路由 meta.title 优先；兜底按当前 path 在菜单树（含分组
 * children 遍历）中取 title；再兜底「斗拱面板」。 */
const headerTitle = computed<string>(() => {
  const metaTitle = route.meta.title
  if (typeof metaTitle === 'string' && metaTitle !== '') return metaTitle
  const path = route.path
  const find = (items: PanelMenuItem[]): string | null => {
    for (const it of items) {
      if (it.path !== '' && it.path === path) return it.title
      if (it.children != null && it.children.length > 0) {
        const hit = find(it.children)
        if (hit !== null) return hit
      }
    }
    return null
  }
  return find(panelStore.menuItems) ?? '斗拱面板'
})
/** 顶栏标题按当前界面语言翻译（meta.title / 菜单 title 均为中文原文） */
const headerTitleText = computed(() => t(headerTitle.value))

/**
 * 顶栏面包屑（database-mgmt PageSpec v1.4 7.2，F5——panel-core S-09-01 能力消费）：
 * 数据库域多级路由渲染可点击 crumb 链（末级当前页不可点）；其余模块保持单标题兜底。
 */
const { crumbs } = useDbCrumbs()

function onCrumbClick(crumb: DbCrumb): void {
  if (crumb.path !== null) void router.push(crumb.path)
}

const themeToggleTitle = computed(() => (resolvedDark.value ? t('切换到浅色') : t('切换到深色')))
const themeToggleIcon = computed(() => (resolvedDark.value ? SunnyOutline : MoonOutline))
const langToggleTitle = computed(() => (currentLang.value === 'zh-CN' ? 'English' : '简体中文'))
const langToggleIcon = LanguageOutline

async function onThemeToggle(): Promise<void> {
  const next = resolvedDark.value ? 'light' : 'dark'
  setThemeChoice(next)
  try {
    await appearanceUpdate({ theme: next })
  } catch {
    message.warning(t('外观没有保存到账号，这台浏览器上仍然有效'))
  }
}

const langSaving = ref(false)

async function onLangToggle(): Promise<void> {
  if (langSaving.value) return
  const next = currentLang.value === 'zh-CN' ? 'en-US' : 'zh-CN'
  langSaving.value = true
  try {
    const saved = await languageUpdate(next)
    setLang(isLang(saved.lang) ? saved.lang : next)
  } catch {
    message.warning(t('界面语言没有保存到账号，界面仍保持原语言'))
  } finally {
    langSaving.value = false
  }
}

/** 布局每次挂载重新拉取（登出换角色登录后不残留上一角色菜单）；菜单显示偏好与 loadMenu 并行加载；
 *  v1.16：消费登录成功回调置的一次性内存标记，仅管理员静默自动检查一次新版本
 *  （无标记 / 非管理员不发请求；失败静默；刷新不重复触发——PageSpec 第 7 节登录后新版本提醒） */
onMounted(() => {
  void panelStore.loadMenu()
  void panelStore.loadMenuPrefs()
  void panelStore.runLoginUpdateCheck()
  // 外观偏好（明暗模式 + 配色主题）：有效值生效；无记录时把本地兜底选择补存到账号
  void (async () => {
    try {
      const saved = await appearanceGet()
      try {
        if (saved.explicit && isThemeChoice(saved.theme)) setThemeChoice(saved.theme)
        else if (themeChoice.value !== 'system') await appearanceUpdate({ theme: themeChoice.value })
      } catch {
        // 明暗同步失败时继续用这台浏览器上的选择
      }
      try {
        if (saved.paletteExplicit && isPalette(saved.palette)) setPaletteChoice(saved.palette)
        else if (paletteChoice.value !== DEFAULT_PALETTE) await appearanceUpdate({ palette: paletteChoice.value })
        else setPaletteChoice(DEFAULT_PALETTE)
      } catch {
        // 配色主题同步失败时继续用这台浏览器上的选择
      }
    } catch {
      // 账号同步失败时继续用这台浏览器上的选择
    }
  })()
  // 账号界面语言偏好：返回的 lang 即有效值（explicit=false 时即面板默认语言）；default 供登出回落
  void (async () => {
    try {
      const saved = await languageGet()
      if (isLang(saved.default)) authStore.setPanelDefaultLang(saved.default)
      if (isLang(saved.lang)) setLang(saved.lang)
    } catch {
      // 保留 initCheck 得到的未登录页默认语言
    }
  })()
})

function retryMenu(): void {
  void panelStore.loadMenu()
}

/**
 * 菜单当前高亮的项（PageSpec 第 7 节 v1.3「页面切换的加载反馈」）：切换进行中且目标是菜单页
 * 时提前高亮目标——页面组件按需下载，慢链路上要等几秒路由才会切换，只跟随当前路由的话
 * 点了半天那一项都不亮，看着就像没点上。目标不是菜单页（在线编辑、表详情等）保持原样。
 */
const menuPaths = computed(() => collectMenuPaths(panelStore.menuItems))
const menuValue = computed(() => resolveMenuValue(nav.pendingPath, menuPaths.value, route.path))

/** 顶栏的「正在加载页面…」：只在真实等待时出现，见 NAV_SLOW_AFTER_MS。 */
const navSlow = useDelayedTrue(computed(() => nav.pending), NAV_SLOW_AFTER_MS)

/** 包着侧栏菜单的元素：弹窗/抽屉正在关闭时，据此判断被吃掉的点击底下是不是本侧栏。 */
const menuRoot = ref<Element | null>(null)

// 弹窗、抽屉正在关闭时，把落在侧栏上的点击转发给菜单项（PageSpec 第 7 节 v1.3；
// 卸载时自动移除监听）。菜单还没渲染出来时 menuRoot 为空，转发自然不生效。
useClosingOverlayForwarder(document, menuRoot)

function onMenuSelect(key: string): void {
  void router.push(key)
}

const roleDict = computed(() =>
  dictItem(PANEL_ROLE, authStore.currentUser?.role ?? 'readonly')
)

const logoutLoading = ref(false)

async function onLogout(): Promise<void> {
  logoutLoading.value = true
  let success = false
  try {
    await logout()
    success = true
  } catch (e) {
    // AUTH_001/002：会话已失效，同样按登出跳转（PageSpec 第 7 节顶栏容错）
    if (!(e instanceof ApiError && (e.is('AUTH_001') || e.is('AUTH_002')))) {
      // 其余错误已由拦截器提示
    }
  } finally {
    logoutLoading.value = false
    authStore.reset()
    if (success) message.success(t('已退出登录'))
    void router.replace('/login')
  }
}
</script>

<template>
  <n-layout class="shell">
    <n-layout has-sider class="shell">
      <n-layout-sider
        bordered
        collapse-mode="width"
        :collapsed-width="64"
        :width="220"
        show-trigger
        :native-scrollbar="false"
        v-model:collapsed="siderCollapsed"
      >
        <div class="brand" :class="{ 'brand-collapsed': siderCollapsed }">
          <img class="brand-logo" :src="logoSrc" :alt="t('斗拱 Dougong')" />
          <span v-show="!siderCollapsed">{{ t('斗拱面板') }}</span>
        </div>
        <n-spin v-if="panelStore.menuLoading" size="small" class="menu-state" />
        <div v-else-if="panelStore.menuError" class="menu-state menu-error">
          <span>{{ t('菜单加载失败') }}</span>
          <n-button size="tiny" @click="retryMenu">{{ t('重试') }}</n-button>
        </div>
        <div v-else ref="menuRoot" class="menu-root">
          <n-menu
            :options="menuOptions"
            :value="menuValue"
            :collapsed-width="64"
            :collapsed-icon-size="20"
            @update:value="onMenuSelect"
          />
        </div>
      </n-layout-sider>
      <n-layout>
        <n-layout-header bordered class="header">
          <!-- v0.1.2 反馈第 5 项（D-P18）：顶栏标题=当前页面标题（路由 meta.title 优先、
           菜单 title 兜底）；v1.4 F5：数据库域升级为 n-breadcrumb 返回导航（7.2 crumb 链，
           末级当前页不可点），其余模块保持单标题兜底（panel-core 通用能力渐进接入） -->
          <div class="header-left">
            <n-breadcrumb v-if="crumbs.length > 0" class="header-title">
              <n-breadcrumb-item
                v-for="(crumb, idx) in crumbs"
                :key="idx"
                :class="{ 'crumb-current': crumb.path === null }"
                @click="onCrumbClick(crumb)"
              >
                {{ crumb.label }}
              </n-breadcrumb-item>
            </n-breadcrumb>
            <span v-else class="header-title">{{ headerTitleText }}</span>
            <!-- 页面切换超过 200ms 仍未完成时的加载提示（PageSpec 第 7 节 v1.3） -->
            <span v-if="navSlow" class="header-nav-loading" role="status">
              <n-spin size="small" />
              <span>{{ navLoadingText }}</span>
            </span>
          </div>
          <div class="header-right">
            <n-tooltip trigger="hover">
              <template #trigger>
                <n-button
                  quaternary
                  circle
                  size="small"
                  class="theme-toggle"
                  :aria-label="themeToggleTitle"
                  @click="onThemeToggle"
                >
                  <template #icon>
                    <n-icon :component="themeToggleIcon" />
                  </template>
                </n-button>
              </template>
              {{ themeToggleTitle }}
            </n-tooltip>
            <n-tooltip trigger="hover">
              <template #trigger>
                <n-button
                  quaternary
                  circle
                  size="small"
                  class="lang-toggle"
                  :aria-label="langToggleTitle"
                  :loading="langSaving"
                  @click="onLangToggle"
                >
                  <template #icon>
                    <n-icon :component="langToggleIcon" />
                  </template>
                </n-button>
              </template>
              {{ langToggleTitle }}
            </n-tooltip>
            <span class="username">{{ authStore.currentUser?.username ?? '' }}</span>
            <n-tag :type="roleDict.tag" size="small">{{ roleDict.label }}</n-tag>
            <n-button size="small" :loading="logoutLoading" @click="onLogout">{{ t('登出') }}</n-button>
          </div>
        </n-layout-header>
        <n-layout-content class="content" :native-scrollbar="false">
          <router-view />
        </n-layout-content>
      </n-layout>
    </n-layout>
    <!-- 登录后新版本提醒弹窗（v1.16：MainLayout 根级单实例，由 panelStore.loginUpdateNotice 驱动显隐） -->
    <new-version-dialog />
  </n-layout>
</template>

<style scoped>
.shell {
  height: 100vh;
}
.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  font-size: 16px;
  letter-spacing: 0.02em;
  padding: 14px 24px;
}
.brand-collapsed {
  justify-content: center;
  padding: 14px 0;
}
.brand-logo {
  width: 26px;
  height: 26px;
  flex: none;
}
.menu-state {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px 0;
}
.menu-error {
  flex-direction: column;
  gap: 8px;
  font-size: 12px;
  opacity: 0.75;
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  height: 56px;
}
.header-left {
  display: flex;
  align-items: center;
  min-width: 0;
}
.header-title {
  font-weight: 600;
  font-size: 16px;
  letter-spacing: 0.01em;
}
.header-nav-loading {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-left: 16px;
  font-size: 13px;
  opacity: 0.7;
  white-space: nowrap;
}
.crumb-current {
  cursor: default;
}
.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}
.username {
  font-size: 14px;
}
.content {
  padding: 16px 24px;
}
</style>
