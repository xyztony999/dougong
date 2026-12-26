/**
 * help 类型 / 常量 / 枚举单测（PageSpec help admin·readonly v1.0 第 3 节 + api-help.md v1.0 §3.4/§3.5）：
 * - 枚举取值与 04-business-enum.md 定稿逐值一致（help_doc_category 9 值固定顺序 / help_doc_lang 2 值 /
 *   help_site_theme 3 值，S8）；字典标签经 t() 切换（en-US 不回落中文）；
 * - 契约常量（搜索上限 128 / 结果上限 50 / 码族固定顺序 19 / 通用码顺序 3 / 路由名与路径）；
 * - 双语字段助手（message / meaning / trigger / suggestion 按 currentLang）；
 * - 直达 code 查找大小写不敏感、未命中 / 空串返回 null；
 * - 共享 DTO 可空字段逐形状显式 | null（编译期约束 + 样例对象断言）。
 */
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import { EN_US_DICT } from '@/i18n/locales/en-US'
import {
  HELP_DOC_CATEGORY,
  HELP_DOC_LANG,
  HELP_SITE_THEME,
  type HelpDocCategory,
  type HelpLang,
  type HelpSiteTheme
} from '../enums'
import {
  findHelpErrorCode,
  helpErrorMessage,
  helpErrorMeaning,
  helpErrorSuggestion,
  helpErrorTrigger,
  HELP_ERROR_COMMON_ORDER,
  HELP_ERROR_FAMILY_ORDER,
  HELP_PATH,
  HELP_ROUTE_NAME,
  HELP_SEARCH_MAX_QUERY_LENGTH,
  HELP_SEARCH_RESULT_LIMIT,
  type HelpDoc,
  type HelpDocs,
  type HelpErrorCodeCatalog,
  type HelpErrorCodeEntry,
  type HelpMeta,
  type HelpNav,
  type HelpSearchIndex,
  type HelpSearchResult
} from '../help'

afterEach(() => {
  resetLang()
})

describe('help 枚举（S8 与枚举池 04-business-enum.md 同值）', () => {
  it('help_doc_category 9 值固定顺序', () => {
    const expected: HelpDocCategory[] = [
      'quick_start',
      'module_manual',
      'reference',
      'error_codes',
      'faq',
      'troubleshooting',
      'security',
      'changelog',
      'migration'
    ]
    expect(Object.keys(HELP_DOC_CATEGORY)).toEqual(expected)
    for (const key of expected) {
      expect(HELP_DOC_CATEGORY[key].label).not.toBe('')
      expect(HELP_DOC_CATEGORY[key].tag).toBe('default')
    }
  })

  it('help_doc_lang 2 值 / help_site_theme 3 值', () => {
    const langs: HelpLang[] = ['zh-CN', 'en-US']
    expect(Object.keys(HELP_DOC_LANG)).toEqual(langs)
    const themes: HelpSiteTheme[] = ['system', 'light', 'dark']
    expect(Object.keys(HELP_SITE_THEME)).toEqual(themes)
  })

  it('字典标签经 t() 随语言切换：zh-CN 中文原文，en-US 英文且无中文残留', () => {
    expect(HELP_DOC_CATEGORY.quick_start.label).toBe('快速开始')
    expect(HELP_DOC_CATEGORY.module_manual.label).toBe('功能手册')
    expect(HELP_DOC_CATEGORY.error_codes.label).toBe('错误码大全')
    expect(HELP_DOC_CATEGORY.migration.label).toBe('迁移指南')
    expect(HELP_DOC_LANG['zh-CN'].label).toBe('简体中文')
    expect(HELP_DOC_LANG['en-US'].label).toBe('English')
    expect(HELP_SITE_THEME.system.label).toBe('跟随系统')
    expect(HELP_SITE_THEME.light.label).toBe('浅色')
    expect(HELP_SITE_THEME.dark.label).toBe('深色')
    setLang('en-US')
    for (const dict of [HELP_DOC_CATEGORY, HELP_DOC_LANG, HELP_SITE_THEME]) {
      for (const [code, item] of Object.entries(dict)) {
        expect(item.label, `${code} 英文缺失`).not.toMatch(/[\u4e00-\u9fff]/)
        expect(item.label.trim(), `${code} 英文为空`).not.toBe('')
      }
    }
    expect(HELP_DOC_CATEGORY.migration.label).toBe('Migration Guide')
    expect(HELP_SITE_THEME.system.label).toBe('Follow system')
  })
})

describe('契约常量（api-help.md §3.4/§3.5）', () => {
  it('搜索上限 128 / 结果上限 50', () => {
    expect(HELP_SEARCH_MAX_QUERY_LENGTH).toBe(128)
    expect(HELP_SEARCH_RESULT_LIMIT).toBe(50)
  })

  it('HELP_ERROR_FAMILY_ORDER 20 码族固定顺序与通用码顺序', () => {
    expect(HELP_ERROR_FAMILY_ORDER).toEqual([
      'AUTH', 'APP', 'CB', 'CERT', 'DBM', 'DBT', 'DK', 'ENV', 'FILE', 'FW',
      'K8S', 'MON', 'PANEL', 'QD', 'SITE', 'SVC', 'TERM', 'MIG', 'SEC', 'COMMON'
    ])
    expect(HELP_ERROR_COMMON_ORDER).toEqual(['RATE_LIMITED', 'NOT_FOUND', 'INTERNAL'])
  })

  it('4 条路由名与 /help 前缀路径（D4-1 / D4-2）', () => {
    expect(HELP_ROUTE_NAME).toEqual({
      home: 'help',
      doc: 'help-doc',
      search: 'help-search',
      errorCodes: 'help-error-codes'
    })
    expect(HELP_PATH).toEqual({
      home: '/help',
      docs: '/help/docs',
      docsPrefix: '/help/docs/',
      search: '/help/search',
      errorCodes: '/help/error-codes'
    })
  })
})

const sampleEntry: HelpErrorCodeEntry = {
  code: 'MIG_007',
  family: 'MIG',
  module: 'migration',
  messageZh: '迁移前备份失败',
  messageEn: 'Pre-migration backup failed',
  meaningZh: '迁移执行前生成迁移前快照失败。',
  meaningEn: 'The pre-migration snapshot could not be created.',
  triggerZh: '快照目录不可写或磁盘空间不足。',
  triggerEn: 'The snapshot directory is not writable or disk space is insufficient.',
  suggestionZh: '检查数据目录权限与磁盘空间后重新发起迁移。',
  suggestionEn: 'Check data directory permissions and free disk space, then retry.',
  relatedInterfaces: ['POST /migration/task/apply'],
  order: 181
}

const sampleCatalog: HelpErrorCodeCatalog = {
  schemaVersion: 1,
  total: 2,
  families: ['AUTH', 'MIG'],
  entries: [
    { ...sampleEntry, code: 'MIG_007' },
    { ...sampleEntry, code: 'AUTH_001', family: 'AUTH', module: 'account-auth', order: 1 }
  ]
}

describe('双语字段助手与直达 code 查找', () => {
  it('message / meaning / trigger / suggestion 按语言取字段', () => {
    expect(helpErrorMessage(sampleEntry, 'zh-CN')).toBe('迁移前备份失败')
    expect(helpErrorMessage(sampleEntry, 'en-US')).toBe('Pre-migration backup failed')
    expect(helpErrorMeaning(sampleEntry, 'zh-CN')).toBe('迁移执行前生成迁移前快照失败。')
    expect(helpErrorMeaning(sampleEntry, 'en-US')).toBe('The pre-migration snapshot could not be created.')
    expect(helpErrorTrigger(sampleEntry, 'en-US')).toBe(
      'The snapshot directory is not writable or disk space is insufficient.'
    )
    expect(helpErrorSuggestion(sampleEntry, 'en-US')).toBe(
      'Check data directory permissions and free disk space, then retry.'
    )
  })

  it('findHelpErrorCode：大小写不敏感精确匹配；未命中 / 空串返回 null', () => {
    expect(findHelpErrorCode(sampleCatalog, 'MIG_007')?.code).toBe('MIG_007')
    expect(findHelpErrorCode(sampleCatalog, 'mig_007')?.code).toBe('MIG_007')
    expect(findHelpErrorCode(sampleCatalog, '  auth_001 ')?.code).toBe('AUTH_001')
    expect(findHelpErrorCode(sampleCatalog, 'MIG_00')).toBeNull()
    expect(findHelpErrorCode(sampleCatalog, '')).toBeNull()
    expect(findHelpErrorCode({ ...sampleCatalog, entries: [] }, 'MIG_007')).toBeNull()
  })
})

describe('共享生成数据类型（逐形状可空显式 | null）', () => {
  it('样例数据符合 api-help.md §3.5 / §4 结构', () => {
    const meta: HelpMeta = {
      schemaVersion: 1,
      languages: ['zh-CN', 'en-US'],
      docCount: 1,
      errorCount: 2,
      categories: [{ category: 'module_manual', order: 1 }]
    }
    const nav: HelpNav = {
      schemaVersion: 1,
      lang: 'zh-CN',
      categories: [
        {
          category: 'module_manual',
          title: '功能手册',
          order: 1,
          docs: [{ slug: 'modules/migration', title: '迁移', summary: '摘要', order: 10, updated: '2026-12-25' }]
        }
      ]
    }
    const doc: HelpDoc = {
      slug: 'modules/migration',
      lang: 'zh-CN',
      title: '迁移',
      summary: '摘要',
      category: 'module_manual',
      order: 10,
      updated: '2026-12-25',
      modules: ['migration'],
      relatedErrorCodes: ['MIG_'],
      source: null,
      html: '<h2 id="h-1">迁移</h2><p>正文</p>',
      headings: [{ id: 'h-1', level: 2, text: '迁移' }],
      prev: null,
      next: 'modules/help'
    }
    const docs: HelpDocs = { schemaVersion: 1, lang: 'zh-CN', docs: { [doc.slug]: doc } }
    const search: HelpSearchIndex = {
      schemaVersion: 1,
      lang: 'zh-CN',
      docs: [
        {
          slug: 'modules/migration',
          title: '迁移',
          summary: '摘要',
          category: 'module_manual',
          text: '正文',
          headings: ['迁移'],
          relatedErrorCodes: ['MIG_']
        }
      ],
      errors: [
        {
          code: 'MIG_007',
          family: 'MIG',
          module: 'migration',
          message: sampleEntry.messageZh,
          meaning: sampleEntry.meaningZh,
          trigger: sampleEntry.triggerZh,
          suggestion: sampleEntry.suggestionZh,
          interfaces: sampleEntry.relatedInterfaces
        }
      ]
    }
    const result: HelpSearchResult = {
      type: 'doc',
      score: 600,
      slug: 'modules/migration',
      title: '迁移',
      category: 'module_manual',
      excerpt: '摘要'
    }
    expect(meta.docCount).toBe(1)
    expect(nav.categories[0].docs[0].updated).toBe('2026-12-25')
    expect(docs.docs['modules/migration']?.source).toBeNull()
    expect(docs.docs['modules/migration']?.prev).toBeNull()
    expect(search.docs[0].headings).toEqual(['迁移'])
    expect(result.type).toBe('doc')
  })
})

describe('英文词条卫生（help 新增词条无中文残留）', () => {
  it('help 新增的枚举标签均有英文词条且无中文', () => {
    for (const key of Object.keys(HELP_DOC_CATEGORY)) {
      const label = HELP_DOC_CATEGORY[key as HelpDocCategory].label
      setLang('en-US')
      expect(EN_US_DICT[label], `${label} 缺少英文词条`).toBeDefined()
      expect(EN_US_DICT[label]).not.toMatch(/[\u4e00-\u9fff]/)
      resetLang()
    }
  })
})
