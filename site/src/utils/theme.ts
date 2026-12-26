/**
 * 官网主题偏好纯函数（help-frontend-contract §4.4 / help_site_theme 枚举）。
 * localStorage 键固定 `dougong-site-theme`，值 ∈ system | light | dark；缺省/非法回落 system。
 */
import type { HelpSiteTheme } from '../types/help'

export const THEME_STORAGE_KEY = 'dougong-site-theme'
export const THEME_VALUES: readonly HelpSiteTheme[] = ['system', 'light', 'dark']

export type ResolvedTheme = 'light' | 'dark'

export function isThemePreference(value: unknown): value is HelpSiteTheme {
  return value === 'system' || value === 'light' || value === 'dark'
}

export function normalizeThemePreference(value: unknown): HelpSiteTheme {
  return isThemePreference(value) ? value : 'system'
}

export function resolveTheme(preference: HelpSiteTheme, systemPrefersDark: boolean): ResolvedTheme {
  if (preference === 'light') return 'light'
  if (preference === 'dark') return 'dark'
  return systemPrefersDark ? 'dark' : 'light'
}

export interface ThemeStorageLike {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
}

export function readStoredTheme(storage: ThemeStorageLike | null | undefined): HelpSiteTheme {
  if (!storage) return 'system'
  try {
    return normalizeThemePreference(storage.getItem(THEME_STORAGE_KEY))
  } catch {
    return 'system'
  }
}

export function writeStoredTheme(
  storage: ThemeStorageLike | null | undefined,
  preference: HelpSiteTheme
): boolean {
  if (!storage) return false
  try {
    storage.setItem(THEME_STORAGE_KEY, normalizeThemePreference(preference))
    return true
  } catch {
    return false
  }
}

export interface ThemeRootLike {
  dataset: Record<string, string | undefined>
  style: { colorScheme?: string }
}

export function applyResolvedTheme(root: ThemeRootLike, resolved: ResolvedTheme): void {
  root.dataset.theme = resolved
  root.style.colorScheme = resolved
}

export function themeLabelKey(preference: HelpSiteTheme): string {
  if (preference === 'light') return 'theme.light'
  if (preference === 'dark') return 'theme.dark'
  return 'theme.system'
}
