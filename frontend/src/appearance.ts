/**
 * 外观选择（v0.8 D0 第 1 节）。
 * 跟随系统是默认。浅色 / 深色锁定后，不再读 prefers-color-scheme。
 * 这台浏览器立刻记住；登录后的账号同步由调用方负责。
 */
import { computed, ref } from 'vue'

export type ThemeChoice = 'system' | 'light' | 'dark'

const STORAGE_KEY = 'dougong.theme'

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

export const themeChoice = ref<ThemeChoice>(readStored())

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
  themeChoice.value = choice
  try {
    localStorage.setItem(STORAGE_KEY, choice)
  } catch {
    // 记不住也不影响当前页面
  }
}
