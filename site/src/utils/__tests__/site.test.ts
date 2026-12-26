import { describe, expect, it } from 'vitest'
import {
  langPath,
  moduleOptions,
  normalizeKeywordParam,
  queryString,
  relatedErrorTarget,
  switchLanguagePath,
  validFamily,
  validModule
} from '../site'
import type { HelpErrorCodeCatalog } from '../../types/help'

const catalog: HelpErrorCodeCatalog = {
  schemaVersion: 1,
  total: 2,
  families: ['AUTH', 'MIG'],
  entries: [
    {
      code: 'MIG_007',
      family: 'MIG',
      module: 'migration',
      messageZh: '',
      messageEn: '',
      meaningZh: '',
      meaningEn: '',
      triggerZh: '',
      triggerEn: '',
      suggestionZh: '',
      suggestionEn: '',
      relatedInterfaces: [],
      order: 1
    },
    {
      code: 'AUTH_001',
      family: 'AUTH',
      module: 'account-auth',
      messageZh: '',
      messageEn: '',
      meaningZh: '',
      meaningEn: '',
      triggerZh: '',
      triggerEn: '',
      suggestionZh: '',
      suggestionEn: '',
      relatedInterfaces: [],
      order: 2
    }
  ]
}

describe('语言路由映射（zh / en 等价页面）', () => {
  it('中文 → 英文保持等价路径与查询/哈希由调用方保留', () => {
    expect(switchLanguagePath('/', 'zh-CN')).toBe('/en')
    expect(switchLanguagePath('/docs', 'zh-CN')).toBe('/en/docs')
    expect(switchLanguagePath('/docs/error-codes', 'zh-CN')).toBe('/en/docs/error-codes')
    expect(switchLanguagePath('/docs/modules/migration', 'zh-CN')).toBe('/en/docs/modules/migration')
    expect(switchLanguagePath('/download', 'zh-CN')).toBe('/en/download')
  })

  it('英文 → 中文反向映射', () => {
    expect(switchLanguagePath('/en', 'en-US')).toBe('/')
    expect(switchLanguagePath('/en/docs', 'en-US')).toBe('/docs')
    expect(switchLanguagePath('/en/docs/error-codes', 'en-US')).toBe('/docs/error-codes')
    expect(switchLanguagePath('/en/docs/modules/migration', 'en-US')).toBe('/docs/modules/migration')
    expect(switchLanguagePath('/en/download', 'en-US')).toBe('/download')
  })

  it('langPath 生成当前语言站内路径', () => {
    expect(langPath('zh-CN', '/docs')).toBe('/docs')
    expect(langPath('en-US', '/docs/error-codes')).toBe('/en/docs/error-codes')
    expect(langPath('en-US', '/')).toBe('/en')
    expect(langPath('zh-CN', '/en/download')).toBe('/download')
  })
})

describe('查询参数与错误码引用跳转', () => {
  it('queryString / normalizeKeywordParam / validFamily / validModule', () => {
    expect(queryString(['a', 'b'])).toBe('a')
    expect(queryString(undefined)).toBe('')
    expect(normalizeKeywordParam(`  ${'a'.repeat(200)} `)).toHaveLength(128)
    expect(validFamily('AUTH', catalog.families)).toBe('AUTH')
    expect(validFamily('NOPE', catalog.families)).toBeUndefined()
    expect(validModule('migration', ['migration', 'account-auth'])).toBe('migration')
    expect(validModule('nope', ['migration'])).toBeUndefined()
    expect(moduleOptions(catalog)).toEqual(['migration', 'account-auth'])
  })

  it('relatedErrorTarget：精确码 / 码族 / 关键词', () => {
    expect(relatedErrorTarget('mig_007', catalog)).toEqual({ code: 'MIG_007' })
    expect(relatedErrorTarget('MIG_', catalog)).toEqual({ family: 'MIG' })
    expect(relatedErrorTarget('RATE_LIMITED', catalog)).toEqual({ keyword: 'RATE_LIMITED' })
  })
})
