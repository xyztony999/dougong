import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import {
  escapeHtml,
  filterErrorCodes,
  groupErrorCodes,
  highlightPlainText,
  normalizeHelpQuery,
  searchHelp
} from '../helpSearch'
import type {
  HelpErrorCodeCatalog,
  HelpErrorCodeEntry,
  HelpSearchDocRecord,
  HelpSearchIndex
} from '../../types/help'
import { HELP_ERROR_FAMILY_ORDER } from '../../types/help'

interface VectorExpectation {
  type: 'doc' | 'error'
  key: string
  score: number
}

interface VectorCase {
  name: string
  query: string
  expected: VectorExpectation[]
  queryLength?: number
}

interface VectorFile {
  version: number
  description: string
  index: HelpSearchIndex
  cases: VectorCase[]
}

const vectorsPath = fileURLToPath(
  new URL('../../../../scripts/help/__tests__/search-vectors.json', import.meta.url)
)
const vectors = JSON.parse(readFileSync(vectorsPath, 'utf8')) as VectorFile

describe('共享搜索测试向量（C-2：与面板读取同一文件）', () => {
  it('向量文件包含至少 10 组固定用例', () => {
    expect(vectors.version).toBe(1)
    expect(vectors.cases.length).toBeGreaterThanOrEqual(10)
  })

  for (const vector of vectors.cases) {
    it(`${vector.name}（${vector.query.slice(0, 20)}）`, () => {
      const results = searchHelp(vectors.index, vector.query)
      const actual = results.map((item) =>
        item.type === 'doc'
          ? { type: 'doc' as const, key: item.slug, score: item.score }
          : { type: 'error' as const, key: item.code, score: item.score }
      )
      expect(actual).toEqual(vector.expected)
      if (vector.queryLength !== undefined) {
        expect(normalizeHelpQuery(vector.query).length).toBe(vector.queryLength)
        expect(searchHelp(vectors.index, vector.query.slice(0, vector.queryLength))).toEqual(results)
      }
    })
  }
})

function doc(partial: Partial<HelpSearchDocRecord> & { slug: string }): HelpSearchDocRecord {
  return {
    title: '',
    summary: '',
    category: 'module_manual',
    text: '',
    headings: [],
    relatedErrorCodes: [],
    ...partial
  }
}

function err(partial: Partial<HelpErrorCodeEntry> & { code: string; order: number }): HelpErrorCodeEntry {
  const commonCodes = ['RATE_LIMITED', 'NOT_FOUND', 'INTERNAL']
  const family = commonCodes.includes(partial.code)
    ? 'COMMON'
    : partial.code.includes('_')
      ? partial.code.slice(0, partial.code.indexOf('_'))
      : 'COMMON'
  return {
    family,
    module: 'common',
    messageZh: '',
    messageEn: '',
    meaningZh: '',
    meaningEn: '',
    triggerZh: '',
    triggerEn: '',
    suggestionZh: '',
    suggestionEn: '',
    relatedInterfaces: [],
    ...partial
  }
}

function catalogOf(entries: HelpErrorCodeEntry[]): HelpErrorCodeCatalog {
  return { schemaVersion: 1, total: entries.length, families: [], entries }
}

describe('searchHelp 边界', () => {
  it('空查询与仅空白返回空数组', () => {
    expect(searchHelp(vectors.index, '')).toEqual([])
    expect(searchHelp(vectors.index, '   ')).toEqual([])
  })

  it('结果数量上限为 50', () => {
    const docs: HelpSearchDocRecord[] = Array.from({ length: 60 }, (_, index) =>
      doc({ slug: `docs/${index}`, title: `备份任务 ${index}` })
    )
    const index: HelpSearchIndex = { schemaVersion: 1, lang: 'zh-CN', docs, errors: [] }
    const results = searchHelp(index, '备份')
    expect(results).toHaveLength(50)
  })
})

describe('filterErrorCodes 与 groupErrorCodes', () => {
  const entries = [
    err({ code: 'MIG_001', order: 2, module: 'migration', messageZh: '参数错误', messageEn: 'Invalid parameters', meaningZh: '迁移参数不合法', meaningEn: 'Migration parameters are invalid' }),
    err({ code: 'AUTH_001', order: 1, messageZh: '未登录', messageEn: 'Not signed in', meaningZh: '尚未登录', meaningEn: 'Not signed in yet' }),
    err({ code: 'CB_001', order: 3, module: 'cron-backup', messageZh: '备份失败', messageEn: 'Backup failed', meaningZh: '备份任务失败', meaningEn: 'The backup task failed' })
  ]
  const catalog = catalogOf(entries)

  it('空筛选返回全部并按 order 升序', () => {
    expect(filterErrorCodes(catalog, {}).map((item) => item.code)).toEqual(['AUTH_001', 'MIG_001', 'CB_001'])
  })

  it('family / module 精确匹配并且非法值忽略', () => {
    expect(filterErrorCodes(catalog, { family: 'MIG' }).map((item) => item.code)).toEqual(['MIG_001'])
    expect(filterErrorCodes(catalog, { module: 'cron-backup' }).map((item) => item.code)).toEqual(['CB_001'])
    expect(filterErrorCodes(catalog, { family: 'NOPE' }).map((item) => item.code)).toEqual([])
  })

  it('关键词双语同查（中英文分别命中）与错误码前缀/多词 AND', () => {
    expect(filterErrorCodes(catalog, { keyword: '备份' }).map((item) => item.code)).toEqual(['CB_001'])
    expect(filterErrorCodes(catalog, { keyword: 'backup' }).map((item) => item.code)).toEqual(['CB_001'])
    expect(filterErrorCodes(catalog, { keyword: 'MIG_' }).map((item) => item.code)).toEqual(['MIG_001'])
    expect(filterErrorCodes(catalog, { keyword: '迁移 参数' }).map((item) => item.code)).toEqual(['MIG_001'])
    expect(filterErrorCodes(catalog, { keyword: '迁移 不存在' })).toEqual([])
  })

  it('分组顺序：码族固定顺序 → module 字典序 → order 升序', () => {
    const groupCatalog = catalogOf([
      err({ code: 'MIG_002', order: 5, module: 'migration' }),
      err({ code: 'AUTH_001', order: 1, module: 'account-auth' }),
      err({ code: 'AUTH_002', order: 2, module: 'panel-core' }),
      err({ code: 'MIG_001', order: 4, module: 'migration' }),
      err({ code: 'RATE_LIMITED', order: 6, module: 'panel-core' })
    ])
    const groups = groupErrorCodes(groupCatalog)
    expect(groups.map((group) => group.family)).toEqual(
      ['AUTH', 'MIG', 'COMMON'].sort(
        (a, b) => HELP_ERROR_FAMILY_ORDER.indexOf(a) - HELP_ERROR_FAMILY_ORDER.indexOf(b)
      )
    )
    const auth = groups.find((group) => group.family === 'AUTH')
    expect(auth?.modules.map((mod) => mod.module)).toEqual(['account-auth', 'panel-core'])
    const mig = groups.find((group) => group.family === 'MIG')
    expect(mig?.modules[0]?.entries.map((entry) => entry.code)).toEqual(['MIG_001', 'MIG_002'])
  })
})

describe('highlightPlainText（先转义再包 mark）', () => {
  it('转义 HTML 并仅高亮匹配片段', () => {
    expect(escapeHtml('<script>alert(1)</script>')).toBe('&lt;script&gt;alert(1)&lt;/script&gt;')
    const html = highlightPlainText('备份 <script>alert(1)</script> 指南', '备份')
    expect(html).toContain('<mark>备份</mark>')
    expect(html).toContain('&lt;script&gt;')
    expect(html).not.toContain('<script>')
  })

  it('无匹配与空查询仅返回转义文本', () => {
    expect(highlightPlainText('<b>x</b>', '')).toBe('&lt;b&gt;x&lt;/b&gt;')
    expect(highlightPlainText('<b>x</b>', 'zzz')).toBe('&lt;b&gt;x&lt;/b&gt;')
  })
})
