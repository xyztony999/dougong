/**
 * help 模块 i18n 守卫（PageSpec help admin/readonly 第 7 节 / D4-8 / D4-13）：
 * - views/help 与 utils/helpSearch.ts / types/help.ts 非测试源码中的全部 t('…') 键在 EN_US_DICT 有英文译文，
 *   且译文不含中文（不回落中文）；
 * - 帮助页新增的中文原文（含 enums.ts help 字典标签）均有英文词条；
 * - 字典分组 core 包含帮助新增词条且无空译文。
 */
import { readFileSync, readdirSync } from 'node:fs'
import path from 'node:path'
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import { DICTIONARY_GROUPS, EN_US_DICT } from '@/i18n/locales/en-US'
import { HELP_DOC_CATEGORY, HELP_DOC_LANG, HELP_SITE_THEME, type DictItem } from '@/types/enums'

const FRONTEND_ROOT = path.resolve(__dirname, '../../..')
const HELP_VIEWS_DIR = path.resolve(FRONTEND_ROOT, 'src/views/help')
const CJK = /[\u4e00-\u9fff]/

function collectSourceFiles(dir: string): string[] {
  const out: string[] = []
  for (const ent of readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, ent.name)
    if (ent.isDirectory()) {
      if (ent.name === '__tests__') continue
      out.push(...collectSourceFiles(p))
    } else if (/\.(vue|ts)$/.test(ent.name) && !ent.name.endsWith('.test.ts')) {
      out.push(p)
    }
  }
  return out
}

/** 提取源码里的 t('...') / t("...") 第一个参数（占位符原样保留） */
function extractTKeys(source: string): string[] {
  const keys: string[] = []
  const re = /\bt\(\s*(['"])((?:\\.|(?!\1)[^\\])*?)\1/g
  let m: RegExpExecArray | null
  while ((m = re.exec(source)) !== null) {
    const raw = m[2]
    const key = raw
      .replace(/\\'/g, "'")
      .replace(/\\"/g, '"')
      .replace(/\\\\/g, '\\')
      .replace(/\\n/g, '\n')
    if (key.trim() !== '') keys.push(key)
  }
  return keys
}

const HELP_FILES = [
  ...collectSourceFiles(HELP_VIEWS_DIR),
  path.resolve(FRONTEND_ROOT, 'src/types/help.ts'),
  path.resolve(FRONTEND_ROOT, 'src/utils/helpSearch.ts')
]

afterEach(() => {
  resetLang()
})

describe('help i18n 守卫（en-US 无缺失）', () => {
  it('help 全部 t() 键在 EN_US_DICT 有英文译文（不回落中文）', () => {
    const keys = new Set<string>()
    for (const file of HELP_FILES) {
      for (const key of extractTKeys(readFileSync(file, 'utf8'))) keys.add(key)
    }
    expect(keys.size).toBeGreaterThanOrEqual(70)
    const missing = [...keys].filter((k) => EN_US_DICT[k] === undefined)
    expect(
      missing,
      `缺少英文译文的 t() 键: ${JSON.stringify(missing.slice(0, 10))}`
    ).toEqual([])
    for (const key of keys) {
      expect(EN_US_DICT[key], `英文译文含中文: ${key}`).not.toMatch(CJK)
    }
  })

  it('帮助页核心锚点文案在 EN_US_DICT 有译文（帮助标题、搜索占位、错误码查询等）', () => {
    const mustHave = [
      '帮助',
      '搜索帮助文档和错误码，例如 MIG_007',
      '输入关键词后再搜索。',
      '帮助内容加载失败',
      '错误码查询',
      '固定文案',
      '中文：{text}',
      'English：{text}',
      '复制失败，已选中内容，请手动复制。',
      '没有找到这篇帮助文档',
      '这篇文档暂时没有当前语言版本。',
      '输入错误码或关键词开始搜索',
      '没有找到和「{q}」相关的内容。',
      '清空关键词',
      '清空筛选',
      '查看错误码大全',
      '浏览文档分类'
    ]
    for (const key of mustHave) {
      expect(EN_US_DICT[key], key).toBeDefined()
      expect(EN_US_DICT[key], `${key} 英文含中文`).not.toMatch(CJK)
    }
    expect(EN_US_DICT['帮助']).toBe('Help')
  })

  it('help 三个枚举字典标签在 en-US 下不回落中文', () => {
    setLang('en-US')
    for (const dict of [HELP_DOC_CATEGORY, HELP_DOC_LANG, HELP_SITE_THEME]) {
      for (const [code, item] of Object.entries(dict)) {
        const label = (item as DictItem).label
        expect(label, `help 字典 ${code} 英文缺失`).not.toMatch(CJK)
        expect(label.trim(), `help 字典 ${code} 英文为空`).not.toBe('')
      }
    }
  })

  it('DICTIONARY_GROUPS.core 含帮助新增词条且无空译文 / 无中文残留', () => {
    const group = DICTIONARY_GROUPS.core
    expect(group).toBeDefined()
    for (const key of ['帮助', '错误码查询', '固定文案', '含义', '触发原因', '处理建议', '复制错误码', '查看错误码大全']) {
      expect(group[key], `core 分组缺少 ${key}`).toBeDefined()
    }
    const helpKeys = Object.keys(group).filter((k) => k.startsWith('帮助') || k.includes('错误码') || k.includes('帮助文档'))
    expect(helpKeys.length).toBeGreaterThan(10)
    for (const [key, value] of Object.entries(group)) {
      expect(value.trim(), `core 分组空译文: ${key}`).not.toBe('')
      expect(value, `core 分组译文含中文: ${key}`).not.toMatch(CJK)
    }
  })

  it('占位符一致性：帮助页帮助类词条的 {name} 占位符键集与译文一致', () => {
    const placeholderKeys = (text: string): string[] =>
      [...text.matchAll(/\{([A-Za-z0-9_]+)\}/g)].map((m) => m[1]).sort()
    const keys = new Set<string>()
    for (const file of HELP_FILES) {
      for (const key of extractTKeys(readFileSync(file, 'utf8'))) keys.add(key)
    }
    for (const key of keys) {
      const en = EN_US_DICT[key]
      if (en === undefined) continue
      expect(placeholderKeys(en), `占位符不一致: ${key}`).toEqual(placeholderKeys(key))
    }
  })
})
