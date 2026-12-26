/**
 * migration 模块 i18n 守卫（W-01）：
 * - views/migration 非测试源码的全部 t('…') 键在 EN_US_DICT 有英文译文（不回落中文）；
 * - types/migration.ts 的用户可见中文字面量均有英文译文；
 * - types/enums.ts migration 字典标签（8 项）与 failedStage / finding kind 等
 *   常量映射在 en-US 下不回落中文；
 * - locale 分组 DICTIONARY_GROUPS.migration 存在且无空译文。
 */
import { readFileSync, readdirSync } from 'node:fs'
import path from 'node:path'
import ts from 'typescript'
import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import { DICTIONARY_GROUPS, EN_US_DICT } from '@/i18n/locales/en-US'
import {
  MIGRATION_CLEANUP_KIND,
  MIGRATION_ITEM_CATEGORY,
  MIGRATION_ITEM_FEASIBILITY,
  MIGRATION_ITEM_RESULT,
  MIGRATION_SOURCE_STATE,
  MIGRATION_SWITCH_CONCLUSION,
  MIGRATION_TASK_ACTION,
  MIGRATION_TASK_STATUS,
  type DictItem
} from '@/types/enums'
import {
  MIGRATION_FAILED_STAGE_TEXT,
  MIGRATION_FINDING_KIND_TEXT,
  MIGRATION_ITEM_KIND_TEXT,
  MIGRATION_PROTECTED_KIND_TEXT
} from '@/types/migration'

const FRONTEND_ROOT = path.resolve(__dirname, '../../..')
const VIEWS_DIR = path.resolve(FRONTEND_ROOT, 'src/views/migration')
const TYPES_FILE = path.resolve(FRONTEND_ROOT, 'src/types/migration.ts')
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

/** 提取源码里的 t('...') / t("...") 第一个参数（占位符原样保留）。 */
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

/** 提取 TS 文件里所有含中文的字符串字面量（用户可见文案源）。 */
function extractChineseLiterals(file: string): string[] {
  const sf = ts.createSourceFile(file, readFileSync(file, 'utf8'), ts.ScriptTarget.Latest, true, ts.ScriptKind.TS)
  const out = new Set<string>()
  const walk = (node: ts.Node): void => {
    if (ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node)) {
      if (CJK.test(node.text) && node.text.trim() !== '') out.add(node.text)
    }
    ts.forEachChild(node, walk)
  }
  walk(sf)
  return [...out]
}

afterEach(() => {
  resetLang()
})

describe('migration i18n 守卫（en-US 无缺失）', () => {
  it('views/migration 全部 t() 键在 EN_US_DICT 有英文译文', () => {
    const keys = new Set<string>()
    for (const file of collectSourceFiles(VIEWS_DIR)) {
      for (const k of extractTKeys(readFileSync(file, 'utf8'))) keys.add(k)
    }
    expect(keys.size).toBeGreaterThan(200)
    const missing = [...keys].filter((k) => EN_US_DICT[k] === undefined)
    expect(missing, `缺少英文译文的 t() 键: ${JSON.stringify(missing.slice(0, 10))}`).toEqual([])
    // 译文不得退回中文
    for (const k of keys) {
      expect(EN_US_DICT[k], `英文译文含中文: ${k}`).not.toMatch(CJK)
    }
  })

  it('types/migration.ts 的中文字面量均有英文译文', () => {
    const literals = extractChineseLiterals(TYPES_FILE)
    expect(literals.length).toBeGreaterThan(100)
    const missing = literals.filter((k) => EN_US_DICT[k] === undefined)
    expect(missing, `types/migration.ts 缺少英文译文: ${JSON.stringify(missing.slice(0, 10))}`).toEqual([])
  })

  it('migration 字典与 failedStage / finding kind 等映射在 en-US 下不回落中文', () => {
    setLang('en-US')
    const enumDicts = [
      MIGRATION_ITEM_CATEGORY,
      MIGRATION_ITEM_FEASIBILITY,
      MIGRATION_SOURCE_STATE,
      MIGRATION_TASK_ACTION,
      MIGRATION_TASK_STATUS,
      MIGRATION_ITEM_RESULT,
      MIGRATION_SWITCH_CONCLUSION,
      MIGRATION_CLEANUP_KIND
    ]
    for (const dict of enumDicts) {
      for (const [code, item] of Object.entries(dict)) {
        const label = (item as DictItem).label
        expect(label, `migration 字典 ${code} 英文缺失`).not.toMatch(CJK)
      }
    }
    for (const [code, raw] of Object.entries(MIGRATION_FAILED_STAGE_TEXT)) {
      expect(raw, `failedStage ${code} 英文缺失`).not.toMatch(CJK)
    }
    // W-03：切换回滚步骤码
    for (const code of ['stop_standard', 'restore_bt', 'handle_standard', 'register_bt']) {
      expect(MIGRATION_FAILED_STAGE_TEXT[code], `failedStage ${code} 缺失`).toBeDefined()
      expect(MIGRATION_FAILED_STAGE_TEXT[code]).not.toMatch(CJK)
    }
    // W-04：清理依赖检测 finding kind
    for (const code of ['read_failed', 'node_project_ref']) {
      expect(MIGRATION_FINDING_KIND_TEXT[code], `finding kind ${code} 缺失`).toBeDefined()
      expect(MIGRATION_FINDING_KIND_TEXT[code]).not.toMatch(CJK)
    }
    for (const map of [MIGRATION_ITEM_KIND_TEXT, MIGRATION_PROTECTED_KIND_TEXT]) {
      for (const [code, raw] of Object.entries(map)) {
        expect(raw, `${code} 英文缺失`).not.toMatch(CJK)
      }
    }
  })

  it('DICTIONARY_GROUPS 含 migration 分组且条目无空译文', () => {
    const group = DICTIONARY_GROUPS.migration
    expect(group).toBeDefined()
    expect(Object.keys(group).length).toBeGreaterThan(300)
    for (const [key, value] of Object.entries(group)) {
      expect(value.trim(), `migration 分组空译文: ${key}`).not.toBe('')
      expect(value, `migration 分组译文含中文: ${key}`).not.toMatch(CJK)
    }
  })
})
