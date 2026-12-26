/**
 * help 数据构建（frontend / site 两个 target）与确定性输出（api-help.md §3.6.2 / §3.6.3）。
 */
import fs from 'node:fs'
import path from 'node:path'
import {
  HELP_SCHEMA_VERSION,
  HELP_DOC_CATEGORIES,
  HELP_CATEGORY_TITLES,
  FRONTEND_OUT_DIR,
  SITE_OUT_DIR,
  HELP_GENERATED_BASE_FILES,
  HELP_SITE_EXTRA_FILES
} from './constants.mjs'
import { validateRepository } from './validate.mjs'
import { markdownToPlainText } from './markdown.mjs'

function stableJSON(value) {
  return JSON.stringify(value, null, 2) + '\n'
}

function categoryOrderNumber(category) {
  return HELP_DOC_CATEGORIES.indexOf(category) + 1
}

function buildMeta(validation) {
  const docsList = validation.orderedDocs['zh-CN']
  const presentCategories = HELP_DOC_CATEGORIES.filter((category) =>
    docsList.some((rec) => rec.data.category === category)
  )
  return {
    schemaVersion: HELP_SCHEMA_VERSION,
    languages: ['zh-CN', 'en-US'],
    docCount: docsList.length,
    errorCount: validation.catalog ? validation.catalog.total : 0,
    categories: presentCategories.map((category) => ({
      category,
      order: categoryOrderNumber(category)
    }))
  }
}

function buildNav(validation, lang) {
  const list = validation.orderedDocs[lang]
  const categories = []
  for (const category of HELP_DOC_CATEGORIES) {
    const docs = list.filter((rec) => rec.data.category === category)
    if (docs.length === 0) continue
    categories.push({
      category,
      title: HELP_CATEGORY_TITLES[lang][category],
      order: categoryOrderNumber(category),
      docs: docs.map((rec) => ({
        slug: rec.slug,
        title: rec.data.title,
        summary: rec.data.summary,
        order: rec.data.order,
        updated: rec.data.updated
      }))
    })
  }
  return {
    schemaVersion: HELP_SCHEMA_VERSION,
    lang,
    categories
  }
}

function buildDocs(validation, lang) {
  const list = validation.orderedDocs[lang]
  const docs = {}
  for (const category of HELP_DOC_CATEGORIES) {
    const inCategory = list.filter((rec) => rec.data.category === category)
    for (let i = 0; i < inCategory.length; i++) {
      const rec = inCategory[i]
      const prev = i > 0 ? inCategory[i - 1].slug : null
      const next = i + 1 < inCategory.length ? inCategory[i + 1].slug : null
      docs[rec.slug] = {
        slug: rec.slug,
        lang,
        title: rec.data.title,
        summary: rec.data.summary,
        category: rec.data.category,
        order: rec.data.order,
        updated: rec.data.updated,
        modules: [...(rec.data.modules ?? [])],
        relatedErrorCodes: [...(rec.data.relatedErrorCodes ?? [])],
        source: rec.data.source ?? null,
        html: rec.rendered.html,
        headings: rec.rendered.headings.map((h) => ({ id: h.id, level: h.level, text: h.text })),
        prev,
        next
      }
    }
  }
  return {
    schemaVersion: HELP_SCHEMA_VERSION,
    lang,
    docs
  }
}

function normalizeCatalog(catalog) {
  return {
    schemaVersion: HELP_SCHEMA_VERSION,
    total: catalog.total,
    families: [...catalog.families],
    entries: catalog.entries.map((entry) => ({
      code: entry.code,
      family: entry.family,
      module: entry.module,
      messageZh: entry.messageZh,
      messageEn: entry.messageEn,
      meaningZh: entry.meaningZh,
      meaningEn: entry.meaningEn,
      triggerZh: entry.triggerZh,
      triggerEn: entry.triggerEn,
      suggestionZh: entry.suggestionZh,
      suggestionEn: entry.suggestionEn,
      relatedInterfaces: [...entry.relatedInterfaces],
      order: entry.order
    }))
  }
}

function buildSearch(validation, lang) {
  const docs = validation.orderedDocs[lang].map((rec) => ({
    slug: rec.slug,
    title: rec.data.title,
    summary: rec.data.summary,
    category: rec.data.category,
    text: rec.plainText ?? markdownToPlainText(rec.body),
    headings: rec.rendered.headings.map((h) => h.text),
    relatedErrorCodes: [...(rec.data.relatedErrorCodes ?? [])]
  }))
  const errors = validation.catalog.entries.map((entry) => ({
    code: entry.code,
    family: entry.family,
    module: entry.module,
    message: lang === 'zh-CN' ? entry.messageZh : entry.messageEn,
    meaning: lang === 'zh-CN' ? entry.meaningZh : entry.meaningEn,
    trigger: lang === 'zh-CN' ? entry.triggerZh : entry.triggerEn,
    suggestion: lang === 'zh-CN' ? entry.suggestionZh : entry.suggestionEn,
    interfaces: [...entry.relatedInterfaces]
  }))
  return {
    schemaVersion: HELP_SCHEMA_VERSION,
    lang,
    docs,
    errors
  }
}

/**
 * 内存中生成全部输出（确定性；不写文件）。返回 Map<filename, jsonString>。
 */
export function generateOutputs(validation, target) {
  if (validation.diagnostics.length > 0) return null
  const outputs = new Map()
  outputs.set('meta.json', stableJSON(buildMeta(validation)))
  outputs.set('nav.zh-CN.json', stableJSON(buildNav(validation, 'zh-CN')))
  outputs.set('nav.en-US.json', stableJSON(buildNav(validation, 'en-US')))
  outputs.set('docs.zh-CN.json', stableJSON(buildDocs(validation, 'zh-CN')))
  outputs.set('docs.en-US.json', stableJSON(buildDocs(validation, 'en-US')))
  outputs.set('errors.json', stableJSON(normalizeCatalog(validation.catalog)))
  outputs.set('search.zh-CN.json', stableJSON(buildSearch(validation, 'zh-CN')))
  outputs.set('search.en-US.json', stableJSON(buildSearch(validation, 'en-US')))
  if (target === 'site') {
    outputs.set('versions.json', stableJSON(validation.versions))
    outputs.set('download-guide.json', stableJSON(validation.downloadGuide))
  }
  return outputs
}

export function targetOutDir(root, target) {
  return path.join(root, target === 'site' ? SITE_OUT_DIR : FRONTEND_OUT_DIR)
}

/**
 * 原子写出：先全部写临时文件，再逐个 rename 覆盖目标；任一写入失败清理临时文件，
 * 不覆盖既有输出（失败不产半成品）。
 */
export function writeOutputsAtomic(dirAbs, outputs) {
  fs.mkdirSync(dirAbs, { recursive: true })
  const temps = []
  try {
    for (const [name, content] of outputs.entries()) {
      const tmp = path.join(dirAbs, `.${name}.${process.pid}.tmp`)
      fs.writeFileSync(tmp, content, 'utf8')
      temps.push({ tmp, dest: path.join(dirAbs, name) })
    }
    for (const { tmp, dest } of temps) {
      fs.renameSync(tmp, dest)
    }
    // 清理目标目录中不属于本次 target 的已知旧文件（例如 site 产物残留到 frontend 的情况不应发生）
    return [...outputs.keys()].sort()
  } catch (err) {
    for (const { tmp } of temps) {
      try {
        fs.unlinkSync(tmp)
      } catch {
        // best-effort 清理
      }
    }
    throw err
  }
}

export function runBuild(root, target) {
  const isSite = target === 'site'
  const validation = validateRepository(root, {
    target,
    needVersions: isSite,
    needDownloadGuide: isSite,
    needI18n: isSite
  })
  if (validation.diagnostics.length > 0) {
    return { ok: false, diagnostics: validation.diagnostics }
  }
  const outputs = generateOutputs(validation, target)
  const dir = targetOutDir(root, target)
  const files = writeOutputsAtomic(dir, outputs)
  return {
    ok: true,
    diagnostics: [],
    files,
    summary: {
      target,
      docs: validation.orderedDocs['zh-CN'].length,
      errors: validation.catalog.total,
      releases: isSite ? validation.versions.releases.length : 0,
      outDir: isSite ? SITE_OUT_DIR : FRONTEND_OUT_DIR
    }
  }
}

export function runVerify(root) {
  const validation = validateRepository(root, {
    target: 'site',
    needVersions: true,
    needDownloadGuide: true,
    needI18n: true
  })
  if (validation.diagnostics.length > 0) {
    return { ok: false, diagnostics: validation.diagnostics }
  }
  return {
    ok: true,
    diagnostics: [],
    summary: {
      docs: validation.orderedDocs['zh-CN'].length,
      errors: validation.catalog.total,
      releases: validation.versions.releases.length
    }
  }
}

export function expectedFilesForTarget(target) {
  return target === 'site' ? [...HELP_GENERATED_BASE_FILES, ...HELP_SITE_EXTRA_FILES] : [...HELP_GENERATED_BASE_FILES]
}
