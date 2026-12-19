import { describe, expect, it } from 'vitest'
import {
  DEFAULT_PALETTE,
  isPalette,
  paletteChoice,
  resolveDark,
  setPaletteChoice
} from '@/appearance'

describe('外观选择 · 明暗模式', () => {
  it('跟随系统时采用系统结果', () => {
    expect(resolveDark('system', true)).toBe(true)
    expect(resolveDark('system', false)).toBe(false)
  })

  it('手动锁定后不再看系统', () => {
    expect(resolveDark('light', true)).toBe(false)
    expect(resolveDark('dark', false)).toBe(true)
  })
})

describe('外观选择 · 配色主题（三主题，预装默认 indigo）', () => {
  it('默认主题是 indigo（预装 B）', () => {
    expect(DEFAULT_PALETTE).toBe('indigo')
    expect(isPalette('wood')).toBe(true)
    expect(isPalette('indigo')).toBe(true)
    expect(isPalette('bright')).toBe(true)
    expect(isPalette('dark')).toBe(false)
  })

  it('paletteChoice 默认 indigo；setPaletteChoice 立即切换；非法值忽略', () => {
    // 测试环境无 localStorage：初始按预装默认 indigo
    expect(paletteChoice.value).toBe('indigo')
    setPaletteChoice('wood')
    expect(paletteChoice.value).toBe('wood')
    setPaletteChoice('bright')
    expect(paletteChoice.value).toBe('bright')
    setPaletteChoice('dark' as never)
    expect(paletteChoice.value).toBe('bright')
    setPaletteChoice('indigo')
    expect(paletteChoice.value).toBe('indigo')
  })
})
