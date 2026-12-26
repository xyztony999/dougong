import test from 'node:test'
import assert from 'node:assert/strict'
import { parseFrontmatter, validateFrontmatter, isValidDate } from '../lib/frontmatter.mjs'

function parseAndValidate(text, opts = {}) {
  const parsed = parseFrontmatter(text, 'doc.md')
  const validated = validateFrontmatter(parsed.fields, 'doc.md', opts)
  return {
    parsed,
    validated,
    diagnostics: [...parsed.diagnostics, ...validated.diagnostics],
    rules: [...parsed.diagnostics, ...validated.diagnostics].map((d) => d.rule)
  }
}

function baseFm(extra = '') {
  return `---
slug: quick-start/install
title: 安装与首次登录
summary: 在 systemd 发行版上安装面板并完成首次登录。
category: quick_start
order: 10
updated: 2026-12-26
modules: [panel-core, help]
relatedErrorCodes: [AUTH_001, MIG_]
${extra}---

正文
`
}

test('frontmatter：合法文件解析（标量 / 内联数组 / 块列表）', () => {
  const text = `---
slug: modules/account-auth
title: 账户与认证
summary: 登录、用户、角色与审计。
category: module_manual
order: 10
updated: 2026-12-26
modules:
  - account-auth
  - help
relatedErrorCodes: [AUTH_, RATE_LIMITED]
source: api-account-auth.md
---

## 标题

正文
`
  const { parsed, validated, diagnostics } = parseAndValidate(text, { expectedSlug: 'modules/account-auth' })
  assert.deepEqual(diagnostics, [])
  assert.equal(parsed.hasFrontmatter, true)
  assert.equal(validated.data.slug, 'modules/account-auth')
  assert.equal(validated.data.title, '账户与认证')
  assert.equal(validated.data.order, 10)
  assert.equal(validated.data.updated, '2026-12-26')
  assert.deepEqual(validated.data.modules, ['account-auth', 'help'])
  assert.deepEqual(validated.data.relatedErrorCodes, ['AUTH_', 'RATE_LIMITED'])
  assert.equal(validated.data.source, 'api-account-auth.md')
  assert.ok(parsed.body.includes('## 标题'))
})

test('frontmatter：内联空数组与省略可选字段', () => {
  const text = `---
slug: faq/common
title: 常见问题
summary: 常见问答。
category: faq
order: 10
updated: 2026-12-26
relatedErrorCodes: []
---

内容
`
  const { validated, diagnostics } = parseAndValidate(text, { expectedSlug: 'faq/common' })
  assert.deepEqual(diagnostics, [])
  assert.deepEqual(validated.data.modules, [])
  assert.deepEqual(validated.data.relatedErrorCodes, [])
  assert.equal(validated.data.source, null)
})

test('frontmatter：缺少必填字段与未知字段', () => {
  const missing = parseAndValidate(`---
slug: faq/common
title: 常见问题
---

内容
`)
  const missingRules = missing.diagnostics.map((d) => `${d.rule}:${d.message}`)
  assert.ok(missingRules.some((m) => m.includes('frontmatter-required') && m.includes('summary')))
  assert.ok(missingRules.some((m) => m.includes('frontmatter-required') && m.includes('category')))
  assert.ok(missingRules.some((m) => m.includes('frontmatter-required') && m.includes('order')))
  assert.ok(missingRules.some((m) => m.includes('frontmatter-required') && m.includes('updated')))

  const unknown = parseAndValidate(baseFm('unknownKey: value\n'))
  assert.ok(unknown.rules.includes('frontmatter-unknown'))
})

test('frontmatter：类型错误（order 非整数、title 为数组、内联数组混入嵌套）', () => {
  const badOrder = parseAndValidate(baseFm().replace('order: 10', 'order: ten'))
  assert.ok(badOrder.rules.includes('frontmatter-type'))
  assert.ok(badOrder.diagnostics.some((d) => d.message.includes('order')))

  const titleArray = parseAndValidate(baseFm().replace('title: 安装与首次登录', 'title: [a, b]'))
  assert.ok(titleArray.rules.includes('frontmatter-type'))

  const nestedArray = parseAndValidate(baseFm('extra: [[a]]\n'))
  assert.ok(nestedArray.rules.includes('frontmatter-type') || nestedArray.rules.includes('frontmatter-unknown'))
})

test('frontmatter：嵌套对象 / 缩进 / 多行标量失败', () => {
  const nestedValue = parseAndValidate(baseFm().replace('title: 安装与首次登录', 'title: foo: bar'))
  assert.ok(nestedValue.rules.includes('frontmatter-nested'))

  const nestedObj = parseAndValidate(baseFm('extraObj: {a: 1}\n'))
  assert.ok(nestedObj.rules.includes('frontmatter-nested'))

  const indented = parseAndValidate(baseFm('  child: value\n'))
  assert.ok(indented.rules.includes('frontmatter-nested'))

  const multiline = parseAndValidate(baseFm().replace('summary: 在 systemd 发行版上安装面板并完成首次登录。', 'summary: |\n  多行内容'))
  assert.ok(multiline.rules.includes('frontmatter-nested'))
})

test('frontmatter：非法日期、摘要超长、负 order、未知枚举、模块与数组校验', () => {
  assert.equal(isValidDate('2026-12-26'), true)
  assert.equal(isValidDate('2026-02-30'), false)
  assert.equal(isValidDate('2026-13-01'), false)
  assert.equal(isValidDate('2026/12/26'), false)

  const badDate = parseAndValidate(baseFm().replace('updated: 2026-12-26', 'updated: 2026-02-30'))
  assert.ok(badDate.rules.includes('frontmatter-date'))

  const longSummary = parseAndValidate(baseFm().replace('summary: 在 systemd 发行版上安装面板并完成首次登录。', `summary: ${'长'.repeat(121)}`))
  assert.ok(longSummary.rules.includes('frontmatter-summary'))

  const negative = parseAndValidate(baseFm().replace('order: 10', 'order: -1'))
  assert.ok(negative.rules.includes('frontmatter-range'))

  const badCategory = parseAndValidate(baseFm().replace('category: quick_start', 'category: unknown_category'))
  assert.ok(badCategory.rules.includes('frontmatter-enum'))

  const badModule = parseAndValidate(baseFm().replace('modules: [panel-core, help]', 'modules: [panel-core, nope]'))
  assert.ok(badModule.rules.includes('frontmatter-module'))

  const dupModule = parseAndValidate(baseFm().replace('modules: [panel-core, help]', 'modules: [help, help]'))
  assert.ok(dupModule.rules.includes('frontmatter-array'))

  const dupRelated = parseAndValidate(baseFm().replace('relatedErrorCodes: [AUTH_001, MIG_]', 'relatedErrorCodes: [AUTH_001, AUTH_001]'))
  assert.ok(dupRelated.rules.includes('frontmatter-array'))
})

test('frontmatter：slug 与文件路径不一致', () => {
  const mismatch = parseAndValidate(baseFm(), { expectedSlug: 'quick-start/other' })
  assert.ok(mismatch.rules.includes('frontmatter-slug'))
})

test('frontmatter：缺少起止标记与未知行', () => {
  const noStart = parseAndValidate('title: x\n')
  assert.ok(noStart.rules.includes('frontmatter-start'))
  const noEnd = parseAndValidate('---\nslug: a\ntitle: x\n')
  assert.ok(noEnd.rules.includes('frontmatter-end'))
  const badLine = parseAndValidate(baseFm('not a key value line\n'))
  assert.ok(badLine.rules.includes('frontmatter-key'))
})
