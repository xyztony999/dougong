import { describe, expect, it } from 'vitest'
import {
  THEME_STORAGE_KEY,
  THEME_VALUES,
  applyResolvedTheme,
  isThemePreference,
  normalizeThemePreference,
  readStoredTheme,
  resolveTheme,
  themeLabelKey,
  writeStoredTheme
} from '../theme'

describe('help_site_theme 三态主题纯函数', () => {
  it('取值仅 system / light / dark，非法与缺省回落 system', () => {
    expect([...THEME_VALUES]).toEqual(['system', 'light', 'dark'])
    expect(THEME_STORAGE_KEY).toBe('dougong-site-theme')
    expect(isThemePreference('dark')).toBe(true)
    expect(isThemePreference('auto')).toBe(false)
    expect(normalizeThemePreference('light')).toBe('light')
    expect(normalizeThemePreference(null)).toBe('system')
    expect(normalizeThemePreference('sepia')).toBe('system')
  })

  it('解析：system 跟随 matchMedia，light/dark 固定', () => {
    expect(resolveTheme('system', true)).toBe('dark')
    expect(resolveTheme('system', false)).toBe('light')
    expect(resolveTheme('light', true)).toBe('light')
    expect(resolveTheme('dark', false)).toBe('dark')
  })

  it('localStorage 读写：异常回落 system 且不抛错', () => {
    const store = new Map<string, string>()
    const storage = {
      getItem(key: string) {
        return store.get(key) ?? null
      },
      setItem(key: string, value: string) {
        store.set(key, value)
      }
    }
    expect(readStoredTheme(storage)).toBe('system')
    expect(writeStoredTheme(storage, 'dark')).toBe(true)
    expect(store.get(THEME_STORAGE_KEY)).toBe('dark')
    expect(readStoredTheme(storage)).toBe('dark')
    writeStoredTheme(storage, 'light')
    expect(readStoredTheme(storage)).toBe('light')

    const throwing = {
      getItem() {
        throw new Error('denied')
      },
      setItem() {
        throw new Error('denied')
      }
    }
    expect(readStoredTheme(throwing)).toBe('system')
    expect(writeStoredTheme(throwing, 'dark')).toBe(false)
    expect(readStoredTheme(null)).toBe('system')
    expect(writeStoredTheme(null, 'dark')).toBe(false)
  })

  it('应用 data-theme 与 color-scheme', () => {
    const root = { dataset: {} as Record<string, string | undefined>, style: {} as { colorScheme?: string } }
    applyResolvedTheme(root, 'dark')
    expect(root.dataset.theme).toBe('dark')
    expect(root.style.colorScheme).toBe('dark')
    applyResolvedTheme(root, 'light')
    expect(root.dataset.theme).toBe('light')
    expect(root.style.colorScheme).toBe('light')
  })

  it('主题文案键映射', () => {
    expect(themeLabelKey('system')).toBe('theme.system')
    expect(themeLabelKey('light')).toBe('theme.light')
    expect(themeLabelKey('dark')).toBe('theme.dark')
  })
})
