import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { validateRepository, scanCompliance } from '../lib/validate.mjs'
import { createFixture, cleanupFixture, readFile, writeFile, readJson } from './lib/fixture.mjs'

function withFixture(fn) {
  const root = createFixture()
  try {
    const out = fn(root)
    if (out && typeof out.then === 'function') {
      return out.finally(() => cleanupFixture(root))
    }
    cleanupFixture(root)
    return out
  } catch (err) {
    cleanupFixture(root)
    throw err
  }
}

function validate(root) {
  return validateRepository(root, { target: 'site', needVersions: true, needDownloadGuide: true, needI18n: true })
}

function rulesOf(result) {
  return result.diagnostics.map((d) => d.rule)
}

test('validation：夹具仓库全部校验通过', () => {
  withFixture((root) => {
    const result = validate(root)
    assert.deepEqual(result.diagnostics, [])
    assert.equal(result.catalog.total, 3)
    assert.equal(result.orderedDocs['zh-CN'].length, 26)
  })
})

test('validation：双语完整性（不成对 / slug / category / order 不一致）', () => {
  withFixture((root) => {
    fs.rmSync(path.join(root, 'docs/help/en/faq/common.md'))
    const result = validate(root)
    assert.ok(rulesOf(result).includes('bilingual-missing'))
  })

  withFixture((root) => {
    const file = 'docs/help/en/quick-start/install.md'
    writeFile(root, file, readFile(root, file).replace('category: quick_start', 'category: faq'))
    const result = validate(root)
    assert.ok(rulesOf(result).includes('bilingual-mismatch'))
  })

  withFixture((root) => {
    const file = 'docs/help/en/quick-start/install.md'
    writeFile(root, file, readFile(root, file).replace('slug: quick-start/install', 'slug: quick-start/other'))
    const result = validate(root)
    const rules = rulesOf(result)
    assert.ok(rules.includes('frontmatter-slug'))
    assert.ok(rules.includes('bilingual-missing'))
  })
})

test('validation：分类内 order 重复与分类缺失', () => {
  withFixture((root) => {
    for (const lang of ['zh', 'en']) {
      const file = `docs/help/${lang}/modules/help.md`
      writeFile(root, file, readFile(root, file).replace('order: 170', 'order: 10'))
    }
    const result = validate(root)
    assert.ok(rulesOf(result).includes('order-duplicate'))
  })

  withFixture((root) => {
    fs.rmSync(path.join(root, 'docs/help/zh/faq/common.md'))
    fs.rmSync(path.join(root, 'docs/help/en/faq/common.md'))
    const result = validate(root)
    assert.ok(rulesOf(result).includes('category-missing'))
  })
})

test('validation：覆盖清单校验（模块集合 / 空 pages / 空 docs / 未知 slug / 非手册分类）', () => {
  withFixture((root) => {
    const cov = readJson(root, 'docs/help/coverage.json')
    cov.modules[0].key = 'not-a-module'
    writeFile(root, 'docs/help/coverage.json', JSON.stringify(cov, null, 2))
    const result = validate(root)
    const msgs = result.diagnostics.filter((d) => d.rule === 'coverage-module').map((d) => d.message)
    assert.ok(msgs.some((m) => m.includes('not-a-module')))
    assert.ok(msgs.some((m) => m.includes('account-auth')))
  })

  withFixture((root) => {
    const cov = readJson(root, 'docs/help/coverage.json')
    cov.modules[0].pages = []
    cov.modules[1].pages = ['main', 'main']
    cov.modules[2].docs = []
    cov.modules[3].docs = ['modules/does-not-exist']
    cov.modules[4].docs = ['quick-start/install']
    writeFile(root, 'docs/help/coverage.json', JSON.stringify(cov, null, 2))
    const result = validate(root)
    const rules = rulesOf(result)
    assert.ok(rules.includes('coverage-pages'))
    assert.ok(rules.includes('coverage-docs'))
    const docMsgs = result.diagnostics.filter((d) => d.rule === 'coverage-docs').map((d) => d.message)
    assert.ok(docMsgs.some((m) => m.includes('does-not-exist')))
    assert.ok(docMsgs.some((m) => m.includes('module_manual')))
  })
})

test('validation：相对链接缺失与 relatedErrorCodes 引用校验', () => {
  withFixture((root) => {
    for (const lang of ['zh', 'en']) {
      const file = `docs/help/${lang}/quick-start/install.md`
      writeFile(root, file, readFile(root, file) + '\n[坏链接](../nope/missing)\n')
    }
    const result = validate(root)
    assert.ok(rulesOf(result).includes('link-missing'))
  })

  withFixture((root) => {
    for (const lang of ['zh', 'en']) {
      const file = `docs/help/${lang}/quick-start/install.md`
      writeFile(root, file, readFile(root, file).replace('relatedErrorCodes: [AUTH_001]', 'relatedErrorCodes: [AUTH_999]'))
    }
    const result = validate(root)
    assert.ok(rulesOf(result).includes('related-error-unknown'))
  })

  withFixture((root) => {
    for (const lang of ['zh', 'en']) {
      const file = `docs/help/${lang}/quick-start/install.md`
      writeFile(root, file, readFile(root, file).replace('relatedErrorCodes: [AUTH_001]', 'relatedErrorCodes: [NOPE_]'))
    }
    const result = validate(root)
    const msgs = result.diagnostics.filter((d) => d.rule === 'related-error-unknown').map((d) => d.message)
    assert.ok(msgs.some((m) => m.includes('NOPE_')))
  })
})

test('validation：合规扫描（示例域名/IP、凭据、路径、外部资源、危险 HTML、术语词表、外链白名单）', () => {
  const base = validateRepository
  void base

  const cases = [
    ['示例 IP 198.51.100.24。', 'compliance-example-ip'],
    ['示例域名 evil.example.org。', 'compliance-example-domain'],
    ['-----BEGIN PRIVATE KEY-----', 'compliance-credential'],
    ['password = "supersecret"', 'compliance-credential'],
    ['Authorization: Bearer abcdef', 'compliance-credential'],
    ['路径 /home/alice/secret 与 /root/x。', 'compliance-path'],
    ['<script src="https://example.com/x.js"></script>', 'compliance-external-resource'],
    ['<div style="color:red">x</div>', 'compliance-dangerous-html'],
    ['TODO 后续补充。', 'compliance-forbidden-term'],
    ['这里还是草稿。', 'compliance-forbidden-term'],
    ['外链 https://evil.example.com/path。', 'compliance-external-link'],
    ['链接 [x](https://evil.example.com/path)。', 'compliance-external-link']
  ]
  for (const [payload, expectedRule] of cases) {
    withFixture((root) => {
      const file = 'docs/help/zh/faq/common.md'
      writeFile(root, file, readFile(root, file) + `\n${payload}\n`)
      const result = validate(root)
      assert.ok(
        result.diagnostics.some((d) => d.rule === expectedRule),
        `expected ${expectedRule} for payload ${payload}; got ${JSON.stringify(result.diagnostics.map((d) => d.rule))}`
      )
    })
  }

  // 允许的示例地址与白名单外链
  withFixture((root) => {
    const file = 'docs/help/zh/faq/common.md'
    writeFile(
      root,
      file,
      readFile(root, file) + '\n示例地址 example.com 与 203.0.113.10。\n[仓库](https://github.com/xyztony999/dougong)\n'
    )
    const result = validate(root)
    assert.deepEqual(result.diagnostics, [])
  })

  // scanCompliance 直接调用：允许项不产生诊断
  const clean = scanCompliance('示例 example.com / 203.0.113.10 与 https://github.com/xyztony999/dougong', 'x.md')
  assert.deepEqual(clean, [])
})

test('validation：错误码目录与 meta 结构校验', () => {
  withFixture((root) => {
    const meta = readJson(root, 'docs/help/error-codes/meta.json')
    delete meta.AUTH_001
    meta.MIG_001.messageZh = '手抄文案'
    writeFile(root, 'docs/help/error-codes/meta.json', JSON.stringify(meta, null, 2))
    const result = validate(root)
    const rules = rulesOf(result)
    assert.ok(rules.includes('meta-missing'))
    assert.ok(rules.includes('meta-extra-field'))
  })

  withFixture((root) => {
    const catalog = readJson(root, 'docs/help/generated/error-codes.json')
    catalog.total = 99
    catalog.entries[0].order = 9
    catalog.entries[0].family = 'WRONG'
    writeFile(root, 'docs/help/generated/error-codes.json', JSON.stringify(catalog, null, 2))
    const result = validate(root)
    const rules = rulesOf(result)
    assert.ok(rules.includes('catalog-total'))
    assert.ok(rules.includes('catalog-order'))
    assert.ok(rules.includes('catalog-entry'))
  })
})
