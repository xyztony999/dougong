/**
 * 界面语言与三主题切换的接线守卫（源码断言，沿全仓先例）：
 * - 设置页「常规」组顺序：外观卡 → 界面语言个人偏好卡 → Card 6 面板参数；
 * - 外观卡与顶栏都能切「明暗模式」与「配色主题」，只传变更项；
 * - 界面语言卡与顶栏都能切语言，成功后 setLang；失败保持原语言；
 * - 登录后 MainLayout 拉取 appearanceGet / languageGet；登出/会话失效回到面板默认语言。
 */
import { describe, expect, it } from 'vitest'
import settingsSource from '@/views/panel-core/settings/index.vue?raw'
import appearanceCardSource from '@/views/panel-core/settings/components/AppearanceCard.vue?raw'
import languageCardSource from '@/views/panel-core/settings/components/LanguageCard.vue?raw'
import langCardSource from '@/views/panel-core/settings/components/LangCard.vue?raw'
import layoutSource from '@/layouts/MainLayout.vue?raw'
import authStoreSource from '@/stores/auth.ts?raw'

describe('设置页：外观卡 → 界面语言卡 → Card 6 面板参数', () => {
  it('三张卡按 v1.12 常规组顺序呈现', () => {
    const appearanceIdx = settingsSource.indexOf('<appearance-card')
    const languageIdx = settingsSource.indexOf('<language-card')
    const langIdx = settingsSource.indexOf('<lang-card')
    expect(appearanceIdx).toBeGreaterThan(-1)
    expect(languageIdx).toBeGreaterThan(appearanceIdx)
    expect(langIdx).toBeGreaterThan(languageIdx)
    expect(settingsSource).toContain("import LanguageCard from './components/LanguageCard.vue'")
  })
})

describe('外观卡与顶栏：明暗模式 + 配色主题两个选择', () => {
  it('外观卡有两个 NSelect（明暗模式 / 配色主题）、三主题选项、只传变更项', () => {
    expect(appearanceCardSource).toContain("t('明暗模式')")
    expect(appearanceCardSource).toContain("t('配色主题')")
    expect(appearanceCardSource).toContain("t('木构 · 暖调')")
    expect(appearanceCardSource).toContain("t('靛蓝 · 冷调')")
    expect(appearanceCardSource).toContain("t('明亮 · 青绿')")
    expect(appearanceCardSource).toContain('appearanceUpdate({ theme: value })')
    expect(appearanceCardSource).toContain('appearanceUpdate({ palette: value })')
    expect(appearanceCardSource).toContain("t('外观没有保存到账号，这台浏览器上仍然有效')")
  })

  it('顶栏三个选择（明暗 / 配色 / 界面语言），两角色可见；挂载时拉取账号偏好', () => {
    expect(layoutSource).toContain('class="theme-select"')
    expect(layoutSource).toContain('class="palette-select"')
    expect(layoutSource).toContain('class="lang-select"')
    expect(layoutSource).toContain('appearanceGet()')
    expect(layoutSource).toContain('languageGet()')
    expect(layoutSource).toContain('appearanceUpdate({ palette: value })')
    expect(layoutSource).toContain('appearanceUpdate({ theme: value })')
    expect(layoutSource).toContain('languageUpdate(value)')
    expect(layoutSource).toContain('setLang(saved.lang)')
    expect(layoutSource).toContain('setPaletteChoice')
    expect(layoutSource).toContain('paletteExplicit')
  })
})

describe('界面语言卡与 Card 6 面板参数', () => {
  it('个人偏好卡：languageGet / languageUpdate / 成功后 setLang、失败保持原语言', () => {
    expect(languageCardSource).toContain('languageGet()')
    expect(languageCardSource).toContain('languageUpdate(value)')
    expect(languageCardSource).toContain('setLang(')
    expect(languageCardSource).toContain("t('简体中文')")
    expect(languageCardSource).toContain("t('English')")
    expect(languageCardSource).toContain("t('选择会记在你的账号上；未选择时跟随面板默认语言（{default}）。'")
    expect(languageCardSource).toContain('explicit')
  })

  it('Card 6 面板参数：面板级默认语言支持 zh-CN / en-US 两项', () => {
    expect(langCardSource).toContain("value === 'zh-CN'")
    expect(langCardSource).toContain("value === 'en-US'")
    expect(langCardSource).toContain('props.detail.lang.supported')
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
