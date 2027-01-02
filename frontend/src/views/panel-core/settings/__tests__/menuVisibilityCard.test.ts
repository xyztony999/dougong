/**
 * v0.8.2 侧栏菜单显示偏好源码断言（PageSpec panel-core admin v1.15 / readonly v1.13；
 * api-panel-core.md v3.11 D-P35/D-P36；前端契约 panel-core-frontend-contract.md v1.0）：
 *   ① 设置页「常规」分组末尾挂 Card 10 菜单显示（外观 → 界面语言 → 菜单显示）；
 *   ② Card：数据源为完整菜单树 + 隐藏集合、加载态 / 失败重试、每次切换即保存（乐观更新 + 成功覆盖 +
 *      失败回滚提示）、面板设置固定开启不可隐藏、显示全部调 clearHiddenMenus、在途防重；
 *   ③ MainLayout：与 loadMenu 并行 loadMenuPrefs；侧栏用 filterMenuByHidden 渲染；
 *      顶栏标题 / 面包屑 / 菜单高亮仍取未过滤菜单树；登出重置偏好；
 *   ④ 文案 i18n：新增中文键均有英文译文、无 emoji / 感叹号堆叠。
 */
import { describe, expect, it } from 'vitest'
import settingsSource from '../index.vue?raw'
import cardSource from '../components/MenuVisibilityCard.vue?raw'
import layoutSource from '@/layouts/MainLayout.vue?raw'
import authStoreSource from '@/stores/auth.ts?raw'
import apiSource from '@/api/panel.ts?raw'
import typesSource from '@/types/panel.ts?raw'
import { EN_US_DICT } from '@/i18n/locales/en-US'

const EMOJI = /[\u{1F300}-\u{1FAFF}]/u

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

describe('① 设置页挂载：Card 10 菜单显示挂在「常规」分类面板内（v2.4 顶部胶囊 + 双列布局）', () => {
  it('import MenuVisibilityCard 并挂在 language-card 之后、常规面板内、网络与访问面板之前', () => {
    expect(settingsSource).toContain("import MenuVisibilityCard from './components/MenuVisibilityCard.vue'")
    expect(settingsSource).toContain('<menu-visibility-card />')
    const appearanceIdx = settingsSource.indexOf('<appearance-card')
    const languageIdx = settingsSource.indexOf('<language-card')
    const menuIdx = settingsSource.indexOf('<menu-visibility-card')
    const networkPanelIdx = settingsSource.indexOf('id="settings-panel-network"')
    expect(appearanceIdx).toBeGreaterThan(-1)
    expect(languageIdx).toBeGreaterThan(appearanceIdx)
    expect(menuIdx).toBeGreaterThan(languageIdx)
    expect(networkPanelIdx).toBeGreaterThan(menuIdx)
    // 顶部胶囊四分类：常规 / 网络与访问 / 安全与证书 / 更新
    expect(settingsSource).toContain("id: 'general'")
    expect(settingsSource).toContain("id: 'network'")
    expect(settingsSource).toContain("id: 'security'")
    expect(settingsSource).toContain("id: 'update'")
  })
})

describe('② Card 10 菜单显示（MenuVisibilityCard.vue）', () => {
  const tpl = templateOf(cardSource)

  it('数据源：当前账号可见菜单树（不过滤，含隐藏项）+ 当前隐藏集合', () => {
    expect(cardSource).toContain('panelStore.menuItems')
    expect(cardSource).toContain('panelStore.hiddenMenus')
    expect(tpl).toContain('v-for="item in panelStore.menuItems"')
    expect(tpl).toContain('v-for="child in item.children ?? []"')
    expect(cardSource).toContain('collectMenuKeys(panelStore.menuItems)')
    expect(cardSource).toContain('toggleVisibleHidden(panelStore.hiddenMenus')
  })

  it('加载态 / 加载失败重试：进入时未加载或上次失败调 loadMenuPrefs；失败态 NAlert + 重试', () => {
    expect(cardSource).toContain('if (!panelStore.menuPrefsLoaded || panelStore.menuPrefsError) void loadPrefs()')
    expect(cardSource).toContain('panelStore.loadMenuPrefs()')
    expect(tpl).toContain("t('正在加载菜单显示设置…')")
    expect(tpl).toContain(`t('菜单显示设置没有加载出来。请检查网络后再试')`)
    expect(tpl).toContain(`{{ t('重试') }}`)
    expect(tpl).toContain('@click="retryLoad"')
    expect(tpl).toMatch(/v-else-if="panelStore\.menuPrefsError"/)
  })

  it('每次切换即保存：乐观更新 → saveMenuPrefs({hidden}) → 成功「已保存」/ 失败回滚并提示', () => {
    expect(cardSource).toContain('const optimisticHidden = ref<string[] | null>(null)')
    expect(cardSource).toContain('optimisticHidden.value = next')
    expect(cardSource).toContain('await panelStore.saveMenuPrefs({ hidden: next })')
    expect(cardSource).toContain(`message.success(t('已保存'))`)
    expect(cardSource).toContain(`message.warning(t('菜单显示没有保存到账号，请稍后重试'))`)
    // 失败回滚：请求失败时 optimisticHidden 归 null，开关状态回到 panelStore.hiddenMenus（上次成功值）
    expect(cardSource).toMatch(/catch \{[\s\S]*?optimisticHidden\.value = null[\s\S]*?菜单显示没有保存到账号/)
    // 在途防重：请求中禁用本 Card 开关与显示全部
    expect(cardSource).toContain('if (saving.value || isProtectedKey(key)) return')
    expect(tpl).toContain(':disabled="saving"')
    expect(tpl).toContain(':disabled="!hasHidden || saving"')
  })

  it('面板设置固定开启不可隐藏：NSwitch disabled + tooltip 文案', () => {
    expect(cardSource).toContain('MENU_PREFS_PROTECTED_KEY')
    expect(cardSource).toContain('isProtectedKey(item.key)')
    expect(cardSource).toContain('isProtectedKey(child.key)')
    expect(tpl).toMatch(/:value="true"\s+disabled/)
    expect(tpl).toContain(`t('面板设置始终显示，不能隐藏')`)
  })

  it('「显示全部」：有隐藏项时可用、调 clearHiddenMenus，成功提示「已显示全部菜单」', () => {
    expect(cardSource).toContain('panelStore.clearHiddenMenus()')
    expect(cardSource).toContain('const hasHidden = computed<boolean>(() => panelStore.hiddenMenus.length > 0)')
    expect(cardSource).toContain(`message.success(t('已显示全部菜单'))`)
    expect(tpl).toContain(`{{ t('显示全部') }}`)
    expect(tpl).toContain('@click="onShowAll"')
    expect(cardSource).toContain('if (saving.value || panelStore.hiddenMenus.length === 0) return')
    expect(cardSource).not.toContain('n-popconfirm')
    expect(cardSource).not.toContain('useDialog')
  })

  it('卡片文案与约束：标题「菜单显示」+ 平实说明一句；仅 Naive UI、无直连请求、无硬编码色值', () => {
    expect(tpl).toContain(`<n-card :title="t('菜单显示')" data-testid="menu-visibility-card">`)
    expect(cardSource).toContain(`隐藏只影响侧栏显示，不影响权限和直接访问。`)
    expect(cardSource).not.toMatch(/(axios|fetch)\(/)
    expect(cardSource).not.toMatch(/:\s*any\b|as any\b/)
    expect(cardSource).not.toMatch(/#[0-9a-fA-F]{6}/)
    expect(cardSource).not.toContain('！')
    expect(cardSource).not.toMatch(EMOJI)
    expect(tpl).not.toContain('🎉')
    expect(tpl).toContain('var(--dg-line)')
    expect(tpl).toContain('var(--dg-text-2)')
  })

  it('全部 t() 中文键在 EN_US_DICT 有英文译文（不回落中文）', () => {
    const keys = new Set<string>()
    for (const m of cardSource.matchAll(/\bt\(\s*'([^']*)'/g)) keys.add(m[1])
    expect(keys.size).toBeGreaterThan(0)
    for (const key of keys) {
      expect(EN_US_DICT[key], `缺少英文词条：${key}`).toBeDefined()
      expect(EN_US_DICT[key], `英文含中文：${key}`).not.toMatch(/[\u4e00-\u9fff]/)
    }
  })
})

describe('③ MainLayout 接入：侧栏过滤 + 顶栏未过滤 + 并行加载 + 登出重置', () => {
  it('导入 filterMenuByHidden；侧栏 menuOptions 使用过滤结果（依赖 hiddenMenus 即时重算）', () => {
    expect(layoutSource).toContain("import { filterMenuByHidden } from './menuVisibility'")
    expect(layoutSource).toContain('toMenuOptions(filterMenuByHidden(panelStore.menuItems, panelStore.hiddenMenus))')
  })

  it('顶栏标题 / 菜单高亮仍用未过滤菜单树（当前页被隐藏仍正确、不跳转）', () => {
    expect(layoutSource).toContain('return find(panelStore.menuItems) ??')
    expect(layoutSource).toContain('collectMenuPaths(panelStore.menuItems)')
    expect(layoutSource).not.toContain('find(filterMenuByHidden(')
    expect(layoutSource).not.toContain('collectMenuPaths(filterMenuByHidden(')
  })

  it('onMounted 与 loadMenu 并行调用 loadMenuPrefs', () => {
    expect(layoutSource).toContain('void panelStore.loadMenu()')
    expect(layoutSource).toContain('void panelStore.loadMenuPrefs()')
  })

  it('退出登录 / 切换账号重置偏好：onLogout 调 authStore.reset，authStore.reset 调 resetMenuPrefs', () => {
    expect(layoutSource).toContain('authStore.reset()')
    expect(authStoreSource).toContain('usePanelStore().resetMenuPrefs()')
  })
})

describe('④ 契约与类型面', () => {
  it('api/panel.ts：menuPrefsGet GET /panel/menu-prefs/get、menuPrefsUpdate POST /panel/menu-prefs/update', () => {
    expect(apiSource).toContain("request<MenuPrefsData>('/panel/menu-prefs/get')")
    expect(apiSource).toContain("request<MenuPrefsData>('/panel/menu-prefs/update', { method: 'POST', body: req })")
    expect(apiSource).toContain('23 Action 与 api-panel-core.md v3.12')
  })

  it('types/panel.ts：MenuPrefsData / MenuPrefsUpdateReq / MENU_PREFS_PROTECTED_KEY', () => {
    expect(typesSource).toContain('export interface MenuPrefsData')
    expect(typesSource).toContain('hidden: string[]')
    expect(typesSource).toContain('explicit: boolean')
    expect(typesSource).toContain('export interface MenuPrefsUpdateReq')
    expect(typesSource).toContain("export const MENU_PREFS_PROTECTED_KEY = 'panel-settings'")
  })
})
