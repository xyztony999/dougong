/**
 * 外观偏好（v0.8 D0 第 1 节；v0.8.0 重发增配色主题，visual-theme-reskin v2.0 §2）：
 * - 明暗模式（themeChoice）：跟随系统默认；浅色 / 深色锁定后不再读 prefers-color-scheme；
 * - 配色主题（paletteChoice）：wood / indigo / bright / forest / dusk / ink，默认 indigo（预装默认）；
 *   与明暗模式相互独立，可任意组合（6 主题 × 3 模式）。
 * 这台浏览器立刻记住（localStorage 兜底）；登录后的账号同步由调用方负责。
 */
import { computed, ref } from 'vue'
import { DEFAULT_PALETTE, isPalette, type Palette } from '@/theme'

export type ThemeChoice = 'system' | 'light' | 'dark'
export type { Palette }
export { DEFAULT_PALETTE, isPalette }

const STORAGE_KEY = 'dougong.theme'
const PALETTE_STORAGE_KEY = 'dougong.palette'

export function isThemeChoice(value: string): value is ThemeChoice {
  return value === 'system' || value === 'light' || value === 'dark'
}

export function resolveDark(choice: ThemeChoice, systemIsDark: boolean): boolean {
  if (choice === 'dark') return true
  if (choice === 'light') return false
  return systemIsDark
}

function readStored(): ThemeChoice {
  try {
    const value = localStorage.getItem(STORAGE_KEY)
    if (value !== null && isThemeChoice(value)) return value
  } catch {
    // 无痕模式写不了存储时，保持跟随系统
  }
  return 'system'
}

function readStoredPalette(): Palette {
  try {
    const value = localStorage.getItem(PALETTE_STORAGE_KEY)
    if (value !== null && isPalette(value)) return value
  } catch {
    // 存储不可用时用预装默认主题 indigo
  }
  return DEFAULT_PALETTE
}

export const themeChoice = ref<ThemeChoice>(readStored())

export const paletteChoice = ref<Palette>(readStoredPalette())

const darkQuery =
  typeof window !== 'undefined' && typeof window.matchMedia === 'function'
    ? window.matchMedia('(prefers-color-scheme: dark)')
    : null

export const systemDark = ref(darkQuery?.matches === true)

darkQuery?.addEventListener('change', (event) => {
  systemDark.value = event.matches
})

export const resolvedDark = computed(() => resolveDark(themeChoice.value, systemDark.value))

export function setThemeChoice(choice: ThemeChoice): void {
  if (!isThemeChoice(choice)) return
  themeChoice.value = choice
  try {
    localStorage.setItem(STORAGE_KEY, choice)
  } catch {
    // 记不住也不影响当前页面
  }
}

export function setPaletteChoice(palette: Palette): void {
  if (!isPalette(palette)) return
  paletteChoice.value = palette
  try {
    localStorage.setItem(PALETTE_STORAGE_KEY, palette)
  } catch {
    // 记不住也不影响当前页面
  }
}
