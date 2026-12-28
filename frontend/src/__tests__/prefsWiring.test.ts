/**
 * 界面语言与三主题切换的接线守卫（源码断言，沿全仓先例）：
 * - 设置页「常规」组顺序：外观卡 → 界面语言偏好卡（唯一语言设置；面板参数里的重复语言项已合并移除）；
 * - 设置页不渲染 AI 味说明性提示文案；
 * - 外观卡保留明暗模式 / 配色主题两个 NSelect（只传变更项）；
 * - 顶栏不再用下拉框：只保留明暗切换（日/月图标）与语言切换（Language 图标）两个图标按钮；
 * - 登录后 MainLayout 拉取 appearanceGet / languageGet；登出/会话失效回到面板默认语言。
 */
import { describe, expect, it } from 'vitest'
import settingsSource from '@/views/panel-core/settings/index.vue?raw'
import appearanceCardSource from '@/views/panel-core/settings/components/AppearanceCard.vue?raw'
import languageCardSource from '@/views/panel-core/settings/components/LanguageCard.vue?raw'
import sessionCardSource from '@/views/panel-core/settings/components/SessionCard.vue?raw'
import rateLimitCardSource from '@/views/panel-core/settings/components/RateLimitCard.vue?raw'
import updateCheckCardSource from '@/views/panel-core/settings/components/UpdateCheckCard.vue?raw'
import listenCardSource from '@/views/panel-core/settings/components/ListenCard.vue?raw'
import bindDomainCardSource from '@/views/panel-core/settings/components/BindDomainCard.vue?raw'
import entryPathCardSource from '@/views/panel-core/settings/components/EntryPathCard.vue?raw'
import layoutSource from '@/layouts/MainLayout.vue?raw'
import authStoreSource from '@/stores/auth.ts?raw'

describe('设置页：外观卡 → 界面语言卡（唯一语言设置）', () => {
  it('只保留一张语言设置卡，面板参数里的重复语言项已移除', () => {
    const appearanceIdx = settingsSource.indexOf('<appearance-card')
    const languageIdx = settingsSource.indexOf('<language-card')
    expect(appearanceIdx).toBeGreaterThan(-1)
    expect(languageIdx).toBeGreaterThan(appearanceIdx)
    expect(settingsSource).toContain("import LanguageCard from './components/LanguageCard.vue'")
    expect(settingsSource).not.toContain('lang-card')
    expect(settingsSource).not.toContain('LangCard')
    expect(languageCardSource).toContain("t('界面语言')")
  })

  it('设置页去掉 AI 味说明文案（外观/语言/会话/访问频次/更新检查/监听/域名/入口提示）', () => {
    expect(appearanceCardSource).not.toContain('主题与明暗互不影响')
    expect(languageCardSource).not.toContain('选择会记在你的账号上')
    expect(languageCardSource).not.toContain('跟随面板默认语言')
    for (const src of [
      appearanceCardSource,
      languageCardSource,
      sessionCardSource,
      rateLimitCardSource,
      updateCheckCardSource,
      listenCardSource,
      bindDomainCardSource,
      entryPathCardSource
    ]) {
      expect(src).not.toContain('class="hint"')
    }
  })
})

describe('外观卡与顶栏：明暗模式 + 配色主题', () => {
  it('外观卡：明暗模式 NSelect + 6 主题 2×3 色板网格（PALETTE_LABELS/PALETTE_PREVIEW）、只传变更项', () => {
    expect(appearanceCardSource).toContain("t('明暗模式')")
    expect(appearanceCardSource).toContain("t('配色主题')")
    expect(appearanceCardSource).toContain('PALETTE_LABELS')
    expect(appearanceCardSource).toContain('PALETTE_PREVIEW')
    expect(appearanceCardSource).toContain('PALETTE_VALUES')
    expect(appearanceCardSource).toContain('t(PALETTE_LABELS[value])')
    expect(appearanceCardSource).toContain('role="radiogroup"')
    expect(appearanceCardSource).toContain('palette-option-')
    expect(appearanceCardSource).toContain(':aria-checked="paletteChoice === palette.value"')
    expect(appearanceCardSource).toContain('appearanceUpdate({ theme: value })')
    expect(appearanceCardSource).toContain('appearanceUpdate({ palette: value })')
    expect(appearanceCardSource).toContain("t('外观没有保存到账号，这台浏览器上仍然有效')")
  })

  it('顶栏只保留两个图标按钮（明暗切换 / 语言切换），没有下拉框', () => {
    expect(layoutSource).not.toContain('theme-select')
    expect(layoutSource).not.toContain('palette-select')
    expect(layoutSource).not.toContain('lang-select')
    expect(layoutSource).not.toContain('themeOptions')
    expect(layoutSource).not.toContain('paletteOptions')
    expect(layoutSource).not.toContain('langOptions')
    expect(layoutSource).toContain('class="theme-toggle"')
    expect(layoutSource).toContain('class="lang-toggle"')
    expect(layoutSource).toContain('SunnyOutline')
    expect(layoutSource).toContain('MoonOutline')
    expect(layoutSource).toContain('LanguageOutline')
    expect(layoutSource).toContain('onThemeToggle')
    expect(layoutSource).toContain('onLangToggle')
    expect(layoutSource).toContain('appearanceUpdate({ theme: next })')
    expect(layoutSource).toContain('languageUpdate(next)')
    expect(layoutSource).toContain('appearanceGet()')
    expect(layoutSource).toContain('languageGet()')
    expect(layoutSource).toContain('setPaletteChoice')
    expect(layoutSource).toContain('paletteExplicit')
  })
})

describe('界面语言卡', () => {
  it('个人偏好卡：languageGet / languageUpdate / 成功后 setLang、失败保持原语言', () => {
    expect(languageCardSource).toContain('languageGet()')
    expect(languageCardSource).toContain('languageUpdate(value)')
    expect(languageCardSource).toContain('setLang(')
    expect(languageCardSource).toContain("t('简体中文')")
    expect(languageCardSource).toContain("t('English')")
    expect(languageCardSource).toContain('setPanelDefaultLang')
  })
})

describe('语言初始化与登出回落', () => {
  it('未登录页用 initCheck 的 lang，登出/会话失效回到面板默认语言', () => {
    expect(authStoreSource).toContain('data.lang')
    expect(authStoreSource).toContain('panelDefaultLang')
    expect(authStoreSource).toContain('setLang(panelDefaultLang.value)')
  })

  it('顶栏标题与菜单按当前语言翻译（接口仍下发中文 title）', () => {
    expect(layoutSource).toContain('label: t(it.title)')
    expect(layoutSource).toContain('t(headerTitle.value)')
  })
})
