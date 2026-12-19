import { describe, expect, it } from 'vitest'
import { resolveDark } from '@/appearance'

describe('外观选择', () => {
  it('跟随系统时采用系统结果', () => {
    expect(resolveDark('system', true)).toBe(true)
    expect(resolveDark('system', false)).toBe(false)
  })

  it('手动锁定后不再看系统', () => {
    expect(resolveDark('light', true)).toBe(false)
    expect(resolveDark('dark', false)).toBe(true)
  })
})
