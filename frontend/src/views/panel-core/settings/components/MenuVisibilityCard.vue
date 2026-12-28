<script setup lang="ts">
/**
 * Card 10 菜单显示（PageSpec panel-core admin v1.15 / readonly v1.13 5.1；
 * api-panel-core.md v3.11 D-P35/D-P36；前端契约 panel-core-frontend-contract.md v1.0 §7）。
 * 账号个人偏好：两角色与自定义角色均可改自己的，仅影响本人侧栏（不写审计、不新增权限键）。
 * 数据源：panelStore.menuItems（menuList 服务端按角色 / 有效权限过滤的完整菜单树，不过滤——
 * 含被隐藏的分组 / 子项供恢复，两级）+ panelStore.hiddenMenus（menuPrefsGet）。
 * 交互：每次切换即保存（menuPrefsUpdate）——乐观更新开关显示，成功以响应 hidden 覆盖本地
 * 集合并让侧栏即时重算；失败回滚到上次成功状态并提示；同一时间只允许一个在途保存。
 * 面板设置（panel-settings）固定开启不可隐藏；「显示全部」调 clearHiddenMenus（clearAll:true）。
 */
import { computed, onMounted, ref } from 'vue'
import { useMessage } from 'naive-ui'
import { t } from '@/i18n'
import { usePanelStore } from '@/stores/panel'
import { MENU_PREFS_PROTECTED_KEY } from '@/types/panel'
import { collectMenuKeys, toggleVisibleHidden } from '@/layouts/menuVisibility'

const message = useMessage()
const panelStore = usePanelStore()

/** 加载偏好（Card 首次进入 / 失败重试） */
const loading = ref(false)
/** 有保存请求在途（禁用本 Card 全部开关与「显示全部」，避免乱序覆盖） */
const saving = ref(false)
/** 「显示全部」在途（按钮 loading 态） */
const clearing = ref(false)

/** 乐观显示的隐藏集合（请求在途期间用；null=以 store 中上次成功状态为准） */
const optimisticHidden = ref<string[] | null>(null)

/** 开关当前读到的隐藏集合：请求在途显示本次切换结果，失败回滚时回到 store 的上次成功值 */
const displayHidden = computed<string[]>(() => optimisticHidden.value ?? panelStore.hiddenMenus)
const hasHidden = computed<boolean>(() => panelStore.hiddenMenus.length > 0)
const visibleKeys = computed<Set<string>>(() => new Set(collectMenuKeys(panelStore.menuItems)))

function isProtectedKey(key: string): boolean {
  return key === MENU_PREFS_PROTECTED_KEY
}

/** 开关状态：开启 = 未隐藏（默认全部开启） */
function isOn(key: string): boolean {
  return !displayHidden.value.includes(key)
}

function isGroup(children: unknown): boolean {
  return Array.isArray(children) && children.length > 0
}

async function loadPrefs(): Promise<void> {
  loading.value = true
  try {
    await panelStore.loadMenuPrefs()
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  // 布局挂载时已并行加载（通常就绪）；未加载过或上次失败则在此补拉 / 重试
  if (!panelStore.menuPrefsLoaded || panelStore.menuPrefsError) void loadPrefs()
})

function retryLoad(): void {
  void loadPrefs()
}

/**
 * 开关切换（每次切换即保存，PageSpec 5.1 Card 10 交互流）：
 * 1) 立即乐观切换开关显示；
 * 2) 计算当前可见菜单中的隐藏 Key 集合并增删被切换的 Key（不提交暂不可见的已存 Key，
 *    服务端自动合并保留）；
 * 3) 成功以响应 hidden 覆盖 panelStore.hiddenMenus（侧栏即时重算）+ 轻提示「已保存」；
 * 4) 失败回滚开关到上次成功状态 + 提示「菜单显示没有保存到账号，请稍后重试」。
 */
async function onToggle(key: string, nextOn: boolean): Promise<void> {
  if (saving.value || isProtectedKey(key)) return
  if (!panelStore.menuPrefsLoaded || panelStore.menuPrefsError) return
  saving.value = true
  try {
    const next = toggleVisibleHidden(panelStore.hiddenMenus, visibleKeys.value, key, nextOn)
    optimisticHidden.value = next
    await panelStore.saveMenuPrefs({ hidden: next })
    optimisticHidden.value = null
    message.success(t('已保存'))
  } catch {
    optimisticHidden.value = null
    message.warning(t('菜单显示没有保存到账号，请稍后重试'))
  } finally {
    saving.value = false
  }
}

function handleToggle(key: string, value: boolean): void {
  void onToggle(key, value)
}

/** 显示全部：非破坏性、无需二次确认；hiddenMenus.length===0 时按钮禁用 */
async function onShowAll(): Promise<void> {
  if (saving.value || panelStore.hiddenMenus.length === 0) return
  saving.value = true
  clearing.value = true
  try {
    await panelStore.clearHiddenMenus()
    optimisticHidden.value = null
    message.success(t('已显示全部菜单'))
  } catch {
    optimisticHidden.value = null
    message.warning(t('菜单显示没有保存到账号，请稍后重试'))
  } finally {
    clearing.value = false
    saving.value = false
  }
}
</script>

<template>
  <n-card :title="t('菜单显示')" data-testid="menu-visibility-card">
    <template #header-extra>
      <n-button
        secondary
        size="small"
        :loading="clearing"
        :disabled="!hasHidden || saving"
        @click="onShowAll"
      >
        {{ t('显示全部') }}
      </n-button>
    </template>

    <p class="menu-note">{{ t('隐藏只影响侧栏显示，不影响权限和直接访问。') }}</p>

    <div
      v-if="!panelStore.menuPrefsLoaded || panelStore.menuLoading"
      class="menu-loading"
      role="status"
    >
      <n-spin size="small" />
      <span>{{ t('正在加载菜单显示设置…') }}</span>
    </div>

    <n-alert v-else-if="panelStore.menuPrefsError" type="error" :closable="false">
      <div class="menu-error">
        <span>{{ t('菜单显示设置没有加载出来。请检查网络后再试') }}</span>
        <n-button size="small" :loading="loading" @click="retryLoad">{{ t('重试') }}</n-button>
      </div>
    </n-alert>

    <n-empty v-else-if="panelStore.menuItems.length === 0" :description="t('没有可显示的菜单')" />

    <div v-else class="menu-tree">
      <div v-for="item in panelStore.menuItems" :key="item.key" class="menu-group">
        <div class="menu-row" :class="{ 'menu-row-group': isGroup(item.children) }">
          <span class="menu-title">{{ t(item.title) }}</span>
          <n-tooltip v-if="isProtectedKey(item.key)" trigger="hover">
            <template #trigger>
              <span class="switch-wrap">
                <n-switch
                  :value="true"
                  disabled
                  :aria-label="t(item.title)"
                  :data-testid="`menu-visibility-switch-${item.key}`"
                />
              </span>
            </template>
            {{ t('面板设置始终显示，不能隐藏') }}
          </n-tooltip>
          <n-switch
            v-else
            :value="isOn(item.key)"
            :disabled="saving"
            :aria-label="t(item.title)"
            :data-testid="`menu-visibility-switch-${item.key}`"
            @update:value="handleToggle(item.key, $event)"
          />
        </div>
        <template v-if="isGroup(item.children)">
          <div
            v-for="child in item.children ?? []"
            :key="child.key"
            class="menu-row menu-child"
          >
            <span class="menu-title">{{ t(child.title) }}</span>
            <n-tooltip v-if="isProtectedKey(child.key)" trigger="hover">
              <template #trigger>
                <span class="switch-wrap">
                  <n-switch
                    :value="true"
                    disabled
                    :aria-label="t(child.title)"
                    :data-testid="`menu-visibility-switch-${child.key}`"
                  />
                </span>
              </template>
              {{ t('面板设置始终显示，不能隐藏') }}
            </n-tooltip>
            <n-switch
              v-else
              :value="isOn(child.key)"
              :disabled="saving"
              :aria-label="t(child.title)"
              :data-testid="`menu-visibility-switch-${child.key}`"
              @update:value="handleToggle(child.key, $event)"
            />
          </div>
        </template>
      </div>
    </div>
  </n-card>
</template>

<style scoped>
.menu-note {
  margin: 0 0 12px;
  font-size: 13px;
  color: var(--dg-text-2);
}
.menu-loading {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 0;
  font-size: 13px;
  color: var(--dg-text-2);
}
.menu-error {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}
.menu-tree {
  display: flex;
  flex-direction: column;
  max-height: 420px;
  overflow-y: auto;
  padding-right: 4px;
}
.menu-group + .menu-group {
  border-top: 1px solid var(--dg-line);
}
.menu-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-height: 40px;
  padding: 4px 0;
}
.menu-row-group .menu-title {
  font-weight: 600;
}
.menu-child {
  padding-left: 20px;
}
.menu-title {
  font-size: 14px;
}
.switch-wrap {
  display: inline-flex;
}
</style>
