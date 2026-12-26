/**
 * helpSearch 纯函数单测（api-help.md v1.0 §3.5 / help-frontend-contract.md v1.0 §3.5 / C-2）：
 * - 归一化（trim / 压缩空白 / 空查询 / 128 截断）；
 * - 分词与匹配边界：中文子串 + 相邻二元组回退、英文 / 数字词边界（不做英文子串）、多词 AND、大小写；
 * - 分值表 12 项逐项命中、同记录取最高分不累加、错误码精确 1000 / 前缀 800；
 * - 排序（分值降序 → error 先于 doc → title/code 字典序）、上限 50、结果形状与摘要片段；
 * - filterErrorCodes（family / module / keyword / 多词 AND / 双语字段 / 按 order 升序）；
 * - groupErrorCodes（HELP_ERROR_FAMILY_ORDER → module 字典序 → order 升序）；
 * - highlightPlainText（先 escapeHtml 再包 <mark>，XSS 样本安全）。
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import {
  HELP_SEARCH_SCORES,
  escapeHtml,
  filterErrorCodes,
  groupErrorCodes,
  highlightPlainText,
  normalizeHelpQuery,
  searchHelp,
  termMatchesField
} from '../helpSearch'
import {
  HELP_ERROR_FAMILY_ORDER,
  HELP_SEARCH_MAX_QUERY_LENGTH,
  HELP_SEARCH_RESULT_LIMIT,
  type HelpErrorCodeCatalog,
  type HelpErrorCodeEntry,
  type HelpSearchDocRecord,
  type HelpSearchErrorRecord,
  type HelpSearchIndex,
  type HelpSearchResult
} from '@/types/help'

function doc(
  partial: Partial<HelpSearchDocRecord> & { slug: string; title: string }
): HelpSearchDocRecord {
  return {
    summary: '',
    category: 'module_manual',
    text: '',
    headings: [],
    relatedErrorCodes: [],
    ...partial
  }
}

function err(
  partial: Partial<HelpSearchErrorRecord> & { code: string; message: string }
): HelpSearchErrorRecord {
  return {
    family: partial.code.includes('_') ? partial.code.slice(0, partial.code.indexOf('_')) : 'COMMON',
    module: 'common',
    meaning: '',
    trigger: '',
    suggestion: '',
    interfaces: [],
    ...partial
  }
}

function idx(
  docs: HelpSearchDocRecord[],
  errors: HelpSearchErrorRecord[]
): HelpSearchIndex {
  return { schemaVersion: 1, lang: 'zh-CN', docs, errors }
}

const slugOf = (result: HelpSearchResult): string =>
  result.type === 'doc' ? result.slug : result.code

function entry(partial: Partial<HelpErrorCodeEntry> & { code: string; order: number }): HelpErrorCodeEntry {
  return {
    family: partial.code.includes('_') ? partial.code.slice(0, partial.code.indexOf('_')) : 'COMMON',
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

function catalog(entries: HelpErrorCodeEntry[]): HelpErrorCodeCatalog {
  return { schemaVersion: 1, total: entries.length, families: [], entries }
}

describe('归一化与查询边界', () => {
  it('trim、压缩连续空白、空查询返回空数组', () => {
    expect(normalizeHelpQuery('  备份   任务  ')).toBe('备份 任务')
    expect(normalizeHelpQuery('   ')).toBe('')
    expect(searchHelp(idx([doc({ slug: 'a', title: '备份' })], []), '   ')).toEqual([])
    expect(searchHelp(idx([doc({ slug: 'a', title: '备份' })], []), '')).toEqual([])
  })

  it('超过 128 字符截断', () => {
    expect(HELP_SEARCH_MAX_QUERY_LENGTH).toBe(128)
    expect(normalizeHelpQuery('x'.repeat(200)).length).toBe(128)
    const data = idx([doc({ slug: 'a', title: 'x'.repeat(128) })], [])
    expect(searchHelp(data, 'x'.repeat(128))).toEqual(searchHelp(data, 'x'.repeat(160)))
    expect(searchHelp(data, 'x'.repeat(128)).length).toBe(1)
  })

  it('中文词项：子串匹配；≥2 字整体未命中时按相邻二元组回退（含 CJK 的二元组）', () => {
    const data = idx(
      [
        doc({ slug: 'a', title: '磁盘空间不足的处理' }),
        doc({ slug: 'b', title: '无关文档' })
      ],
      []
    )
    // 整体子串命中
    expect(searchHelp(data, '磁盘空间').map(slugOf)).toEqual(['a'])
    // 整体未命中，二元组「磁盘」命中（「盘满」不命中）
    expect(termMatchesField('无关文本', '权限abc')).toBe(false)
    expect(searchHelp(data, '磁盘满').map(slugOf)).toEqual(['a'])
    // 混合词项 nginx配置：整体未命中；含 CJK 的二元组「配置」命中
    expect(searchHelp(idx([doc({ slug: 'c', title: 'nginx 配置说明' })], []), 'nginx配置').length).toBe(1)
  })

  it('英文 / 数字词项：词边界匹配，不做英文子串匹配', () => {
    expect(termMatchesField('website uses nginx.conf', 'site')).toBe(false)
    expect(termMatchesField('website uses nginx.conf', 'nginx')).toBe(true)
    expect(termMatchesField('website uses nginx.conf', 'conf')).toBe(true)
    expect(termMatchesField('nginx.conf', 'nginx.conf')).toBe(true)
    expect(termMatchesField('path/to/file_1.md', 'file_1')).toBe(true)
    // 大小写不敏感
    expect(termMatchesField('website uses nginx.conf', 'NGINX')).toBe(false)
    expect(termMatchesField('website uses nginx.conf'.toLowerCase(), 'nginx')).toBe(true)
    const data = idx([doc({ slug: 'web', title: 'Website', text: 'website uses nginx.conf' })], [])
    expect(searchHelp(data, 'site')).toEqual([])
    expect(searchHelp(data, 'NGINX').map(slugOf)).toEqual(['web'])
  })

  it('多词 AND：每个词项都要命中；单词查询退化为单词匹配', () => {
    const data = idx(
      [
        doc({ slug: 'both', title: '备份任务', text: '需要目录权限' }),
        doc({ slug: 'only', title: '备份任务', text: '其他说明' })
      ],
      []
    )
    expect(searchHelp(data, '备份 权限').map(slugOf)).toEqual(['both'])
    expect(searchHelp(data, '备份').map(slugOf).sort()).toEqual(['both', 'only'])
  })
})

describe('分值表 12 项（每条记录取最高分，不累加）', () => {
  it('文档四类分值与精确/包含', () => {
    const data = idx(
      [
        doc({ slug: 'exact', title: 'tokenexact' }),
        doc({ slug: 'title', title: 'tokentitlex 说明' }),
        doc({ slug: 'summary', title: '摘要文档', summary: '这里的 tokensum 只在摘要' }),
        doc({ slug: 'headings', title: '目录文档', headings: ['tokenhead'] }),
        doc({ slug: 'text', title: '正文文档', text: '这里的 tokentext 只在正文' })
      ],
      []
    )
    const bySlug = (q: string): Record<string, number> =>
      Object.fromEntries(
        searchHelp(data, q).map((r) => [r.type === 'doc' ? r.slug : r.code, r.score])
      )
    expect(bySlug('tokenexact')).toEqual({ exact: HELP_SEARCH_SCORES.docTitleExact })
    expect(bySlug('tokentitlex')).toEqual({ title: HELP_SEARCH_SCORES.docTitleContains })
    expect(bySlug('tokensum')).toEqual({ summary: HELP_SEARCH_SCORES.docSummary })
    expect(bySlug('tokenhead')).toEqual({ headings: HELP_SEARCH_SCORES.docHeadings })
    expect(bySlug('tokentext')).toEqual({ text: HELP_SEARCH_SCORES.docText })
    expect(HELP_SEARCH_SCORES.docTitleExact).toBe(600)
    expect(HELP_SEARCH_SCORES.docTitleContains).toBe(400)
    expect(HELP_SEARCH_SCORES.docSummary).toBe(150)
    expect(HELP_SEARCH_SCORES.docHeadings).toBe(120)
    expect(HELP_SEARCH_SCORES.docText).toBe(20)
  })

  it('错误码六类分值与精确/前缀', () => {
    const data = idx(
      [],
      [
        err({ code: 'TST_001', message: 'tokenmsg 固定文案' }),
        err({ code: 'TST_002', message: '接口', interfaces: ['GET /tokeniface'] }),
        err({ code: 'TST_003', message: '释义', meaning: 'tokenmean 含义' }),
        err({ code: 'TST_004', message: '原因', trigger: 'tokentrig 触发' }),
        err({ code: 'TST_005', message: '建议', suggestion: 'tokensugg 建议' })
      ]
    )
    const byCode = (q: string): Record<string, number> =>
      Object.fromEntries(
        searchHelp(data, q).map((r) => (r.type === 'error' ? [r.code, r.score] : ['?', r.score]))
      )
    expect(byCode('TST_003')).toEqual({ TST_003: HELP_SEARCH_SCORES.errorExact })
    expect(byCode('TST_00')).toMatchObject({
      TST_001: HELP_SEARCH_SCORES.errorPrefix,
      TST_002: HELP_SEARCH_SCORES.errorPrefix,
      TST_003: HELP_SEARCH_SCORES.errorPrefix,
      TST_004: HELP_SEARCH_SCORES.errorPrefix,
      TST_005: HELP_SEARCH_SCORES.errorPrefix
    })
    expect(byCode('tokenmsg')).toEqual({ TST_001: HELP_SEARCH_SCORES.errorMessage })
    expect(byCode('tokeniface')).toEqual({ TST_002: HELP_SEARCH_SCORES.errorInterfaces })
    expect(byCode('tokenmean')).toEqual({ TST_003: HELP_SEARCH_SCORES.errorMeaning })
    expect(byCode('tokentrig')).toEqual({ TST_004: HELP_SEARCH_SCORES.errorTrigger })
    expect(byCode('tokensugg')).toEqual({ TST_005: HELP_SEARCH_SCORES.errorSuggestion })
    expect(HELP_SEARCH_SCORES.errorExact).toBe(1000)
    expect(HELP_SEARCH_SCORES.errorPrefix).toBe(800)
    expect(HELP_SEARCH_SCORES.errorMessage).toBe(200)
    expect(HELP_SEARCH_SCORES.errorInterfaces).toBe(100)
    expect(HELP_SEARCH_SCORES.errorMeaning).toBe(80)
    expect(HELP_SEARCH_SCORES.errorTrigger).toBe(60)
    expect(HELP_SEARCH_SCORES.errorSuggestion).toBe(50)
  })

  it('同记录多处命中取最高分不累加（错误码精确 1000 压过含义/文案；文档标题精确 600 压过摘要/正文）', () => {
    const data = idx(
      [doc({ slug: 'a', title: '备份', summary: '备份', text: '备份备份备份', headings: ['备份'] })],
      [err({ code: 'AUTH_001', message: '未登录 AUTH_001', meaning: '未登录', trigger: '未登录', suggestion: '未登录' })]
    )
    const results = searchHelp(data, 'AUTH_001')
    expect(results[0]?.type).toBe('error')
    expect(results[0]?.score).toBe(1000)
    const docResults = searchHelp(data, '备份')
    expect(docResults[0]?.score).toBe(600)
    expect(searchHelp(data, '未登录')[0]?.score).toBe(200)
  })
})

describe('排序、上限与结果形状', () => {
  it('排序：分值降序 → error 先于 doc → title/code 字典序升序', () => {
    const data = idx(
      [
        doc({ slug: 'doc', title: '备份说明' }),
        doc({ slug: 'guide', title: '备份指南' }),
        doc({ slug: 'exact', title: '备份' })
      ],
      [err({ code: 'AUTH_002', message: '备份失败' }), err({ code: 'AUTH_001', message: '备份失败' })]
    )
    const results = searchHelp(data, '备份')
    // 分值降序：exact 600 → guide/doc 400 → error message 200；
    // 同分：doc 按 title 字典序（指南 < 说明），error 按 title/code 字典序（AUTH_001 < AUTH_002）
    expect(
      results.map((r) => (r.type === 'error' ? `${r.code}:${r.score}` : `${r.slug}:${r.score}`))
    ).toEqual(['exact:600', 'guide:400', 'doc:400', 'AUTH_001:200', 'AUTH_002:200'])
  })

  it('结果上限 50', () => {
    expect(HELP_SEARCH_RESULT_LIMIT).toBe(50)
    const docs = Array.from({ length: 60 }, (_, i) => doc({ slug: `d${String(i).padStart(2, '0')}`, title: `备份 ${i}` }))
    expect(searchHelp(idx(docs, []), '备份').length).toBe(50)
  })

  it('结果形状：error title = code + 空格 + message，含 family/module/excerpt；doc 含 slug/category/excerpt', () => {
    const data = idx(
      [doc({ slug: 'modules/site', title: '网站管理', summary: '管理站点。', category: 'module_manual', text: '在网站管理里编辑配置。' })],
      [err({ code: 'MIG_007', family: 'MIG', module: 'migration', message: '迁移前备份失败', meaning: '迁移执行前生成迁移前快照失败。' })]
    )
    const errorHit = searchHelp(data, 'MIG_007')[0]
    expect(errorHit).toEqual({
      type: 'error',
      score: 1000,
      code: 'MIG_007',
      family: 'MIG',
      module: 'migration',
      title: 'MIG_007 迁移前备份失败',
      excerpt: '迁移前备份失败'
    })
    const docHit = searchHelp(data, '网站管理')[0]
    expect(docHit).toMatchObject({
      type: 'doc',
      score: 600,
      slug: 'modules/site',
      title: '网站管理',
      category: 'module_manual'
    })
    if (docHit?.type === 'doc') expect(docHit.excerpt.length).toBeGreaterThan(0)
  })

  it('摘要：错误码优先命中 meaning/trigger/message；文档摘要取首个命中位置上下文约 40 字', () => {
    const longText = `${'前文'.repeat(30)}关键令牌${'后文'.repeat(30)}`
    const data = idx([doc({ slug: 'long', title: '长文档', text: longText })], [])
    const hit = searchHelp(data, '关键令牌')[0]
    expect(hit?.excerpt).toContain('关键令牌')
    expect(hit?.excerpt.startsWith('…')).toBe(true)
    expect(hit?.excerpt.endsWith('…')).toBe(true)
    expect(hit?.excerpt.length).toBeLessThanOrEqual(48)

    const data2 = idx(
      [],
      [err({ code: 'MIG_007', message: '迁移前备份失败', meaning: '迁移执行前生成迁移前快照失败。', trigger: '快照目录不可写' })]
    )
    const hit2 = searchHelp(data2, '快照')[0]
    expect(hit2?.excerpt).toContain('快照')
    const data3 = idx(
      [],
      [err({ code: 'TST_001', message: '专属固定文案', meaning: '其他释义', trigger: '其他触发', suggestion: '其他建议' })]
    )
    const hit3 = searchHelp(data3, '专属固定文案')[0]
    expect(hit3?.excerpt).toContain('专属固定文案')
  })
})

describe('filterErrorCodes（family / module / keyword，多词 AND，按 order 升序）', () => {
  const entries: HelpErrorCodeEntry[] = [
    entry({
      code: 'MIG_007',
      order: 3,
      module: 'migration',
      messageZh: '迁移前备份失败',
      messageEn: 'Pre-migration backup failed',
      meaningZh: '迁移执行前生成迁移前快照失败。',
      meaningEn: 'Pre-migration snapshot failed.',
      triggerZh: '磁盘空间不足或目录不可写。',
      suggestionZh: '检查权限后重试。',
      relatedInterfaces: ['POST /migration/task/apply']
    }),
    entry({
      code: 'AUTH_001',
      order: 1,
      module: 'account-auth',
      messageZh: '未登录',
      messageEn: 'Not signed in',
      meaningZh: '尚未登录或会话不可用',
      meaningEn: 'Not signed in or session unavailable',
      triggerZh: '未携带有效会话访问受保护页面或接口',
      suggestionZh: '请先登录后再访问',
      relatedInterfaces: ['GET /panel/menu/list']
    }),
    entry({
      code: 'AUTH_002',
      order: 2,
      module: 'account-auth',
      messageZh: '会话过期',
      messageEn: 'Session expired',
      meaningZh: '登录状态已超时',
      meaningEn: 'The session timed out',
      triggerZh: '空闲超过会话时长',
      suggestionZh: '请重新登录',
      relatedInterfaces: []
    }),
    entry({
      code: 'RATE_LIMITED',
      order: 4,
      family: 'COMMON',
      module: 'panel-core',
      messageZh: '请求过于频繁',
      messageEn: 'Too many requests',
      meaningZh: '访问频次超过限制',
      meaningEn: 'Rate limit exceeded',
      triggerZh: '短时间请求过多',
      suggestionZh: '稍后再试',
      relatedInterfaces: []
    })
  ]
  const cat = catalog(entries)

  it('空筛选返回全部并按 order 升序', () => {
    expect(filterErrorCodes(cat, {}).map((e) => e.code)).toEqual([
      'AUTH_001',
      'AUTH_002',
      'MIG_007',
      'RATE_LIMITED'
    ])
    expect(filterErrorCodes(cat, { family: '', module: '', keyword: '   ' }).map((e) => e.code)).toEqual([
      'AUTH_001',
      'AUTH_002',
      'MIG_007',
      'RATE_LIMITED'
    ])
  })

  it('family / module 精确匹配', () => {
    expect(filterErrorCodes(cat, { family: 'AUTH' }).map((e) => e.code)).toEqual(['AUTH_001', 'AUTH_002'])
    expect(filterErrorCodes(cat, { module: 'migration' }).map((e) => e.code)).toEqual(['MIG_007'])
    expect(filterErrorCodes(cat, { family: 'AUTH', module: 'account-auth' }).map((e) => e.code)).toEqual([
      'AUTH_001',
      'AUTH_002'
    ])
    expect(filterErrorCodes(cat, { family: 'NOPE' })).toEqual([])
  })

  it('关键词：错误码全等 / 前缀、大小写不敏感、双语字段、中文子串 + 二元组、英文词边界', () => {
    expect(filterErrorCodes(cat, { keyword: 'auth_001' }).map((e) => e.code)).toEqual(['AUTH_001'])
    expect(filterErrorCodes(cat, { keyword: 'auth' }).map((e) => e.code)).toEqual(['AUTH_001', 'AUTH_002'])
    expect(filterErrorCodes(cat, { keyword: 'BACKUP' }).map((e) => e.code)).toEqual(['MIG_007'])
    expect(filterErrorCodes(cat, { keyword: 'backup' }).map((e) => e.code)).toEqual(['MIG_007'])
    expect(filterErrorCodes(cat, { keyword: '备份' }).map((e) => e.code)).toEqual(['MIG_007'])
    // 中文二元组回退：整体「磁盘满」未命中，「磁盘」命中触发原因
    expect(filterErrorCodes(cat, { keyword: '磁盘满' }).map((e) => e.code)).toEqual(['MIG_007'])
    // 英文词边界：session 命中；sees 不命中（AUTH_001 的 meaningEn 也含 session）
    expect(filterErrorCodes(cat, { keyword: 'session' }).map((e) => e.code)).toEqual(['AUTH_001', 'AUTH_002'])
    expect(filterErrorCodes(cat, { keyword: 'sees' })).toEqual([])
    // 接口字段参与匹配
    expect(filterErrorCodes(cat, { keyword: '/migration/task/apply' }).map((e) => e.code)).toEqual(['MIG_007'])
  })

  it('多词 AND 与筛选组合', () => {
    expect(filterErrorCodes(cat, { keyword: '登录 会话' }).map((e) => e.code)).toEqual(['AUTH_001', 'AUTH_002'])
    expect(filterErrorCodes(cat, { keyword: '备份 权限' }).map((e) => e.code)).toEqual(['MIG_007'])
    expect(filterErrorCodes(cat, { keyword: '备份 不存在词' })).toEqual([])
    expect(filterErrorCodes(cat, { family: 'AUTH', keyword: '过期' }).map((e) => e.code)).toEqual(['AUTH_002'])
  })
})

describe('groupErrorCodes（码族固定顺序 → module 字典序 → order 升序）', () => {
  it('分组顺序 = HELP_ERROR_FAMILY_ORDER；组内 module 字典序、条目 order 升序；未知码族排最后', () => {
    expect(HELP_ERROR_FAMILY_ORDER).toEqual([
      'AUTH', 'APP', 'CB', 'CERT', 'DBM', 'DBT', 'DK', 'ENV', 'FILE', 'FW',
      'K8S', 'MON', 'PANEL', 'QD', 'SITE', 'SVC', 'TERM', 'MIG', 'SEC', 'COMMON'
    ])
    const cat = catalog([
      entry({ code: 'MIG_002', order: 20, module: 'migration' }),
      entry({ code: 'MIG_001', order: 10, module: 'migration' }),
      entry({ code: 'SEC_001', order: 45, module: 'server-security' }),
      entry({ code: 'RATE_LIMITED', order: 40, family: 'COMMON', module: 'panel-core' }),
      entry({ code: 'AUTH_002', order: 3, module: 'account-auth' }),
      entry({ code: 'AUTH_001', order: 1, module: 'account-auth' }),
      entry({ code: 'APP_001', order: 5, module: 'app-mgmt' }),
      entry({ code: 'ZZZ_001', order: 50, family: 'ZZZ', module: 'zzz' }),
      entry({ code: 'AUTH_003', order: 2, module: 'aa-other' })
    ])
    const groups = groupErrorCodes(cat)
    expect(groups.map((g) => g.family)).toEqual(['AUTH', 'APP', 'MIG', 'SEC', 'COMMON', 'ZZZ'])
    expect(groups[0]?.modules.map((m) => m.module)).toEqual(['aa-other', 'account-auth'])
    expect(groups[0]?.modules[1]?.entries.map((e) => e.code)).toEqual(['AUTH_001', 'AUTH_002'])
    expect(groups[2]?.modules[0]?.entries.map((e) => e.code)).toEqual(['MIG_001', 'MIG_002'])
    expect(groups[3]?.modules[0]?.entries.map((e) => e.code)).toEqual(['SEC_001'])
    expect(groups[4]?.modules[0]?.entries.map((e) => e.code)).toEqual(['RATE_LIMITED'])
  })

  it('空目录返回空分组', () => {
    expect(groupErrorCodes(catalog([]))).toEqual([])
  })
})

describe('highlightPlainText（先 escapeHtml 再包 <mark>；纯文本输入）', () => {
  it('escapeHtml 转义 & < > " \'', () => {
    expect(escapeHtml(`<a href="x">'&'</a>`)).toBe('&lt;a href=&quot;x&quot;&gt;&#39;&amp;&#39;&lt;/a&gt;')
  })

  it('XSS 样本被转义（不产生可执行标签），仅匹配片段包 mark', () => {
    const out = highlightPlainText('<script>alert("script")</script>', 'script')
    expect(out).not.toContain('<script>')
    expect(out).toContain('&lt;')
    expect(out).toContain('&gt;')
    expect(out).toContain('<mark>script</mark>')
    expect(out).not.toContain('"script"')
    expect(highlightPlainText('<img src=x onerror=alert(1)>', '备份')).not.toContain('<img')
  })

  it('不区分大小写；英文按词边界高亮（不命中 website 里的 site）；中文二元组回退', () => {
    expect(highlightPlainText('Website site nginx.conf', 'site')).toBe(
      'Website <mark>site</mark> nginx.conf'
    )
    expect(highlightPlainText('Website site', 'SITE')).toBe('Website <mark>site</mark>')
    expect(highlightPlainText('备份与恢复', '备份恢复')).toBe('<mark>备份</mark>与<mark>恢复</mark>')
    expect(highlightPlainText('备份与恢复', '备份 恢复')).toBe('<mark>备份</mark>与<mark>恢复</mark>')
  })

  it('重叠命中合并为一个 mark；空查询仅转义', () => {
    expect(highlightPlainText('备份份量', '备份 份量')).toBe('<mark>备份份量</mark>')
    expect(highlightPlainText('<b>备份</b>', '  ')).toBe('&lt;b&gt;备份&lt;/b&gt;')
  })
})

interface SharedVectorCase {
  name: string
  query: string
  expected: { type: 'doc' | 'error'; key: string; score: number }[]
  queryLength?: number
}

interface SharedVectorFile {
  version: number
  description: string
  index: HelpSearchIndex
  cases: SharedVectorCase[]
}

describe('共享搜索测试向量 C-2（与官网读取同一 scripts/help/__tests__/search-vectors.json）', () => {
  const vectorsPath = fileURLToPath(
    new URL('../../../../scripts/help/__tests__/search-vectors.json', import.meta.url)
  )
  const vectors = JSON.parse(readFileSync(vectorsPath, 'utf8')) as SharedVectorFile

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
