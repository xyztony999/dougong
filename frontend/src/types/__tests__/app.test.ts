/**
 * app-mgmt 类型层测试（v0.7 C6 应用健康检查）：
 * - APP_HEALTH_STATUS 字典 S8 锚点（枚举池 04-business-enum.md 同值：healthy green /
 *   unhealthy red / unknown gray，PageSpec 第 3 节颜色方案）；
 * - APP_ERROR_TEXT 覆盖 APP_001~017（APP_013 码位保留不复用；APP_017 兜底文案）；
 * - HealthView / appHealthSave 契约在源码层落位（api-app-mgmt.md v1.6，源码断言）。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import { APP_HEALTH_STATUS } from '../enums'
import { APP_ERROR_TEXT } from '../app'
import apiSource from '@/api/app.ts?raw'
import typesSource from '@/types/app.ts?raw'

afterEach(() => {
  resetLang()
})

describe('APP_HEALTH_STATUS 字典 S8 锚点（v0.7 C6，池同值）', () => {
  it('三值 healthy/unhealthy/unknown，label 与配色同 PageSpec', () => {
    expect(Object.keys(APP_HEALTH_STATUS)).toEqual(['healthy', 'unhealthy', 'unknown'])
    expect(APP_HEALTH_STATUS.healthy.label).toBe('健康')
    expect(APP_HEALTH_STATUS.healthy.tag).toBe('success')
    expect(APP_HEALTH_STATUS.unhealthy.label).toBe('异常')
    expect(APP_HEALTH_STATUS.unhealthy.tag).toBe('error')
    expect(APP_HEALTH_STATUS.unknown.label).toBe('未知')
    expect(APP_HEALTH_STATUS.unknown.tag).toBe('default')
  })
})

describe('APP_ERROR_TEXT（APP_001~017）', () => {
  it('APP_017 健康检查配置不合法有兜底文案（页签内按 data.field 内联）', () => {
    expect(APP_ERROR_TEXT.APP_017).toBe('健康检查配置不合法')
  })

  it('APP_013 码位保留不复用（已下线的容器运行形态）；无 APP_013 之外断档', () => {
    expect(APP_ERROR_TEXT.APP_013).toBeUndefined()
    for (const code of ['APP_001', 'APP_002', 'APP_003', 'APP_004', 'APP_005', 'APP_006', 'APP_007', 'APP_008', 'APP_009', 'APP_010', 'APP_011', 'APP_012', 'APP_014', 'APP_015', 'APP_016', 'APP_017']) {
      expect(APP_ERROR_TEXT[code], code).toBeTruthy()
    }
  })

  it('i18n：zh-CN 原样中文；en-US 随语言切换，全部条目均有英文译文', () => {
    expect(APP_ERROR_TEXT.APP_001).toBe('应用名非法：请用小写字母、数字、连字符（不超过 32 个字符）')
    setLang('en-US')
    expect(APP_ERROR_TEXT.APP_017).toBe('Invalid health check configuration')
    expect(APP_ERROR_TEXT.APP_001).toBe(
      'Invalid app name: use lowercase letters, digits, and hyphens (up to 32 characters)'
    )
    expect(APP_ERROR_TEXT.APP_014).toBe(
      'This startup mode is retired. For containerized deployment, create it under Containers › Apps.'
    )
    for (const code of Object.keys(APP_ERROR_TEXT)) {
      expect(APP_ERROR_TEXT[code], code).not.toMatch(/[\u4e00-\u9fff]/)
    }
  })
})

describe('健康检查契约在源码层落位（api-app-mgmt.md v1.6）', () => {
  it('HealthView 8 字段齐备（enabled/url/intervalSeconds/expectedStatus/status/checkedAt/detail/latencyMs）', () => {
    for (const field of ['enabled', 'url', 'intervalSeconds', 'expectedStatus', 'status', 'checkedAt', 'detail', 'latencyMs']) {
      expect(typesSource.includes(`${field}:`), `HealthView.${field}`).toBe(true)
    }
    expect(typesSource).toMatch(/export interface AppHealthView \{[\s\S]*?status: AppHealthStatus[\s\S]*?\}/)
  })

  it('AppItem +health（additive，两角色可见）；AppHealthSaveRequest url 可空（null=关闭）', () => {
    expect(typesSource).toMatch(/export interface AppItem \{[\s\S]*?health: AppHealthView[\s\S]*?\}/)
    expect(typesSource).toMatch(/export interface AppHealthSaveRequest \{[\s\S]*?url: string \| null[\s\S]*?\}/)
    expect(typesSource).toMatch(/export interface AppHealthSaveData \{[\s\S]*?health: AppHealthView[\s\S]*?\}/)
  })

  it('api 层 appHealthSave = POST /app/app/health（S7 17 Action）', () => {
    expect(apiSource).toContain("'/app/app/health'")
    const fn = apiSource.slice(apiSource.indexOf('export function appHealthSave'))
    expect(fn).toContain("method: 'POST'")
  })
})
