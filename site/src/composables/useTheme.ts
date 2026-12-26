/**
 * 官网主题组合式函数：三态（system / light / dark）+ localStorage['dougong-site-theme']
 * + matchMedia 跟随系统 + 立即应用 data-theme / color-scheme（help-frontend-contract §4.4）。
 */
import { onMounted, onUnmounted, ref } from 'vue'
import type { HelpSiteTheme } from '../types/help'
import type { ResolvedTheme } from '../utils/theme'
import {
  applyResolvedTheme,
  normalizeThemePreference,
  readStoredTheme,
  resolveTheme,
  writeStoredTheme
} from '../utils/theme'

function getStorage(): Storage | null {
  try {
    return window.localStorage
  } catch {
    return null
  }
}

function systemPrefersDark(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return false
  return window.matchMedia('(prefers-color-scheme: dark)').matches
}

export function useTheme() {
  const preference = ref<HelpSiteTheme>('system')
  const resolved = ref<ResolvedTheme>('light')
  let media: MediaQueryList | null = null
  let mediaHandler: ((event: MediaQueryListEvent) => void) | null = null

  function apply(): void {
    resolved.value = resolveTheme(preference.value, systemPrefersDark())
    if (typeof document !== 'undefined') {
      applyResolvedTheme(document.documentElement, resolved.value)
    }
  }

  function setPreference(next: HelpSiteTheme): void {
    preference.value = normalizeThemePreference(next)
    writeStoredTheme(getStorage(), preference.value)
    apply()
  }

  onMounted(() => {
    preference.value = readStoredTheme(getStorage())
    apply()
    if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
      media = window.matchMedia('(prefers-color-scheme: dark)')
      mediaHandler = () => {
        if (preference.value === 'system') apply()
      }
      media.addEventListener('change', mediaHandler)
    }
  })

  onUnmounted(() => {
    if (media !== null && mediaHandler !== null) {
      media.removeEventListener('change', mediaHandler)
    }
    media = null
    mediaHandler = null
  })

  return { preference, resolved, setPreference }
}
