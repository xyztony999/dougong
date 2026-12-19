import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  DEFAULT_LANG,
  SUPPORTED_LANGS,
  currentLang,
  interpolate,
  isLang,
  resetLang,
  setLang,
  t,
  translatedRecord
} from '@/i18n'
import {
  DICTIONARY_GROUPS,
  EN_US_DICT,
  detectDictionaryConflicts,
  mergeDictionaries
} from '@/i18n/locales/en-US'
import { APP_HEALTH_STATUS, BOOTSTRAP_STATUS, PANEL_CERT_SOURCE, PANEL_ROLE, dictItem } from '@/types/enums'

afterEach(() => {
  resetLang()
  vi.restoreAllMocks()
})

describe('i18n 核心（zh-CN 源语言 / en-US 英文字典）', () => {
  it('默认 zh-CN，t 原样返回中文并做 {name} 插值', () => {
    expect(DEFAULT_LANG).toBe('zh-CN')
    expect(currentLang.value).toBe('zh-CN')
    expect(SUPPORTED_LANGS).toEqual(['zh-CN', 'en-US'])
    expect(t('保存')).toBe('保存')
    expect(t('{n} 次 / 分钟（每个来源地址）', { n: 5 })).toBe('5 次 / 分钟（每个来源地址）')
    // 参数里没有的占位符原样保留
    expect(interpolate('{a} / {b}', { a: 1 })).toBe('1 / {b}')
  })

  it('切到 en-US：命中字典返回英文并插值；未命中回落中文并开发期警告（同键一次）', () => {
    setLang('en-US')
    expect(currentLang.value).toBe('en-US')
    expect(t('保存')).toBe('Save')
    expect(t('{n} 次 / 分钟（每个来源地址）', { n: 5 })).toBe('5 requests/min (per source address)')
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
    expect(t('这条文案没有英文')).toBe('这条文案没有英文')
    expect(t('这条文案没有英文')).toBe('这条文案没有英文')
    expect(warn).toHaveBeenCalledTimes(1)
  })

  it('setLang 校验取值；isLang 收窄', () => {
    expect(isLang('zh-CN')).toBe(true)
    expect(isLang('en-US')).toBe(true)
    expect(isLang('fr-FR')).toBe(false)
    setLang('en-US')
    setLang('fr-FR' as never)
    expect(currentLang.value).toBe('en-US')
    resetLang()
  })

  it('translatedRecord：属性访问时按当前语言取值（响应式 getter）', () => {
    const NAV = translatedRecord({ loading: '正在加载页面…' })
    expect(NAV.loading).toBe('正在加载页面…')
    setLang('en-US')
    expect(NAV.loading).toBe('Loading page…')
    expect(Object.keys(NAV)).toEqual(['loading'])
  })

  it('字典标签（DictItem.label）经 t 取值：中文不变，英文自动切换', () => {
    expect(dictItem(PANEL_ROLE, 'admin').label).toBe('管理员')
    expect(PANEL_ROLE.readonly.label).toBe('只读')
    setLang('en-US')
    expect(dictItem(PANEL_ROLE, 'admin').label).toBe('Admin')
    expect(PANEL_ROLE.readonly.label).toBe('Read-only')
  })

  it('语境词条（第三参数 ctx）：zh-CN 仍返回原文；en-US 优先语境词条，缺省回落基础译文', () => {
    expect(t('关闭', undefined, 'state')).toBe('关闭')
    setLang('en-US')
    expect(t('关闭')).toBe('Close')
    expect(t('关闭', undefined, 'state')).toBe('Off')
    expect(t('开启', undefined, 'state')).toBe('On')
    expect(t('恢复', undefined, 'event')).toBe('Recovered')
    // 未定义的语境回落基础译文
    expect(t('保存', undefined, 'no-such-ctx')).toBe('Save')
    // 字典项按语境取英文：状态标签与表头/按钮同中文不同英文
    expect(APP_HEALTH_STATUS.healthy.label).toBe('Healthy')
    expect(APP_HEALTH_STATUS.unhealthy.label).toBe('Unhealthy')
    expect(PANEL_CERT_SOURCE.imported.label).toBe('Imported')
    expect(BOOTSTRAP_STATUS.skipped.label).toBe('Skipped')
    // zh-CN 下字典项仍是原文
    resetLang()
    expect(APP_HEALTH_STATUS.unhealthy.label).toBe('异常')
  })
})

describe('分组字典合并与冲突检测', () => {
  it('同一键出现在多个分组且译文不同 → 报告冲突；值相同不算冲突', () => {
    const conflicts = detectDictionaryConflicts({
      a: { 保存: 'Save', 关闭: 'Close' },
      b: { 保存: 'Store', 关闭: 'Close' }
    })
    expect(conflicts).toEqual([
      { key: '保存', groups: ['a', 'b'], values: ['Save', 'Store'] }
    ])
  })

  it('合并时先出现者生效', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
    const merged = mergeDictionaries({
      a: { 保存: 'Save' },
      b: { 保存: 'Store', 关闭: 'Close' }
    })
    expect(merged).toEqual({ 保存: 'Save', 关闭: 'Close' })
    expect(warn).toHaveBeenCalledTimes(1)
  })

  it('真实分组字典合并后无冲突、无空译文、英文不含中文', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
    expect(detectDictionaryConflicts(DICTIONARY_GROUPS)).toEqual([])
    expect(mergeDictionaries(DICTIONARY_GROUPS)).toEqual(EN_US_DICT)
    expect(warn).not.toHaveBeenCalled()

    const placeholderKeys = (text: string): string[] =>
      [...text.matchAll(/\{([A-Za-z0-9_]+)\}/g)].map((m) => m[1]).sort()

    for (const [group, dict] of Object.entries(DICTIONARY_GROUPS)) {
      for (const [key, value] of Object.entries(dict)) {
        expect(value.trim(), `${group}: 空译文 ${JSON.stringify(key)}`).not.toBe('')
        expect(value, `${group}: 英文含中文 ${JSON.stringify(key)}`).not.toMatch(/[\u4e00-\u9fff]/)
        expect(placeholderKeys(value), `${group}: 占位符不一致 ${JSON.stringify(key)}`).toEqual(
          placeholderKeys(key)
        )
      }
    }
  })
})
