import { describe, expect, it } from 'vitest'
import { dictionaries, setSiteLang, t, translate } from '../index'

function placeholders(value: string): string[] {
  const set = new Set<string>()
  const re = /\{([A-Za-z0-9_]+)\}/g
  let match: RegExpExecArray | null
  while ((match = re.exec(value)) !== null) set.add(match[1])
  return [...set].sort()
}

describe('官网 UI 字典（zh-CN / en-US）', () => {
  it('键集完全一致、值非空且占位符集合一致', () => {
    const zh = dictionaries['zh-CN']
    const en = dictionaries['en-US']
    expect(Object.keys(zh).sort()).toEqual(Object.keys(en).sort())
    for (const key of Object.keys(zh)) {
      expect(zh[key]?.trim(), `zh ${key}`).not.toBe('')
      expect(en[key]?.trim(), `en ${key}`).not.toBe('')
      expect(placeholders(zh[key] ?? ''), `placeholders ${key}`).toEqual(placeholders(en[key] ?? ''))
    }
  })

  it('翻译插值与当前语言切换', () => {
    expect(translate('zh-CN', 'docs.stats', { docCount: 28, errorCount: 345 })).toBe(
      '共 28 篇文档，345 个错误码'
    )
    expect(translate('en-US', 'docs.stats', { docCount: 28, errorCount: 345 })).toBe(
      '28 documents and 345 error codes'
    )
    expect(translate('zh-CN', 'missing.key')).toBe('missing.key')
    setSiteLang('en-US')
    expect(t('nav.home')).toBe('Home')
    setSiteLang('zh-CN')
    expect(t('nav.home')).toBe('首页')
  })
})
