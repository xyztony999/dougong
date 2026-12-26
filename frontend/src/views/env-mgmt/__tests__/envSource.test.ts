/**
 * 环境来源维度呈现（api-env-mgmt v1.14 B.2-1 / 第 2 轮 Gate 2 W-01）：
 * eslint 与守卫：EnvItem 类型含 source；标签在 zh-CN / en-US 下均有译文。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import { envSourceLabel } from '../envMeta'
import type { EnvItem } from '@/types/env'

afterEach(() => resetLang())

describe('环境来源维度（external_bt / standard）', () => {
  it('EnvItem 类型声明 source 可选字段（additive）', () => {
    const item: EnvItem = {
      envType: 'nginx',
      displayName: 'nginx',
      description: 'web server',
      installed: true,
      version: '1.24.0',
      serviceRunning: true,
      serviceEnabled: true,
      unitName: 'nginx.service',
      runningTaskId: null,
      source: 'external_bt'
    }
    expect(item.source).toBe('external_bt')
  })

  it('标签：外部（宝塔装）/ 标准版 / 缺省空串，且 en-US 不回落中文', () => {
    expect(envSourceLabel('external_bt')).toBe('外部（宝塔装）')
    expect(envSourceLabel('standard')).toBe('标准版')
    expect(envSourceLabel(null)).toBe('')
    expect(envSourceLabel(undefined)).toBe('')
    setLang('en-US')
    expect(envSourceLabel('external_bt')).toBe('External (Baota-installed)')
    expect(envSourceLabel('standard')).toBe('Standard version')
  })
})
