import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { runBuild, runVerify, generateOutputs, expectedFilesForTarget } from '../lib/build.mjs'
import { validateRepository } from '../lib/validate.mjs'
import { runCli, parseArgs, formatDiagnostic } from '../cli.mjs'
import { HELP_GENERATED_BASE_FILES, HELP_SITE_EXTRA_FILES } from '../lib/constants.mjs'
import { createFixture, cleanupFixture, readJson, readFile, writeFile } from './lib/fixture.mjs'

function withFixture(fn) {
  const root = createFixture()
  try {
    const out = fn(root)
    if (out && typeof out.then === 'function') return out.finally(() => cleanupFixture(root))
    cleanupFixture(root)
    return out
  } catch (err) {
    cleanupFixture(root)
    throw err
  }
}

function collector() {
  const chunks = []
  return {
    write(chunk) {
      chunks.push(String(chunk))
    },
    text() {
      return chunks.join('')
    }
  }
}

test('build：frontend 生成 8 个文件、结构字段与链接改写正确', () => {
  withFixture((root) => {
    const result = runBuild(root, 'frontend')
    assert.equal(result.ok, true)
    assert.deepEqual(result.files, [...HELP_GENERATED_BASE_FILES].sort())
    const dir = path.join(root, 'frontend/src/generated/help')
    assert.deepEqual(fs.readdirSync(dir).sort(), [...HELP_GENERATED_BASE_FILES].sort())

    const meta = readJson(root, 'frontend/src/generated/help/meta.json')
    assert.equal(meta.schemaVersion, 1)
    assert.deepEqual(meta.languages, ['zh-CN', 'en-US'])
    assert.equal(meta.docCount, 26)
    assert.equal(meta.errorCount, 3)
    assert.equal(meta.categories.length, 9)
    assert.deepEqual(meta.categories.map((c) => c.order), [1, 2, 3, 4, 5, 6, 7, 8, 9])

    const navZh = readJson(root, 'frontend/src/generated/help/nav.zh-CN.json')
    assert.equal(navZh.lang, 'zh-CN')
    assert.equal(navZh.categories.length, 9)
    assert.equal(navZh.categories[0].title, '快速开始')
    assert.deepEqual(navZh.categories.map((c) => c.category), [
      'quick_start',
      'module_manual',
      'reference',
      'error_codes',
      'faq',
      'troubleshooting',
      'security',
      'changelog',
      'migration'
    ])
    const navEn = readJson(root, 'frontend/src/generated/help/nav.en-US.json')
    assert.equal(navEn.categories[0].title, 'Quick start')

    const docsZh = readJson(root, 'frontend/src/generated/help/docs.zh-CN.json')
    const doc = docsZh.docs['quick-start/install']
    assert.equal(doc.lang, 'zh-CN')
    assert.equal(doc.source, null)
    assert.deepEqual(doc.modules, ['panel-core'])
    assert.deepEqual(doc.relatedErrorCodes, ['AUTH_001'])
    assert.ok(doc.html.includes('href="/help/docs/modules/account-auth"'))
    assert.ok(doc.html.includes('<h2 id="h-1">安装</h2>'))
    assert.deepEqual(doc.headings, [{ id: 'h-1', level: 2, text: '安装' }])
    assert.equal(doc.prev, null)
    assert.equal(doc.next, null)
    // module_manual 内 prev/next 相邻
    assert.equal(docsZh.docs['modules/account-auth'].prev, null)
    assert.equal(docsZh.docs['modules/account-auth'].next, 'modules/panel-core')
    assert.equal(docsZh.docs['modules/help'].prev, 'modules/migration')
    assert.equal(docsZh.docs['modules/help'].next, 'modules/server-security')
    assert.equal(docsZh.docs['modules/server-security'].prev, 'modules/help')
    assert.equal(docsZh.docs['modules/server-security'].next, null)

    const docsEn = readJson(root, 'frontend/src/generated/help/docs.en-US.json')
    assert.ok(docsEn.docs['quick-start/install'].html.includes('href="/help/docs/modules/account-auth"'))

    const errors = readJson(root, 'frontend/src/generated/help/errors.json')
    assert.equal(errors.total, 3)
    assert.deepEqual(errors.families, ['AUTH', 'MIG', 'COMMON'])
    assert.deepEqual(errors.entries.map((e) => e.code), ['AUTH_001', 'MIG_001', 'RATE_LIMITED'])
    assert.deepEqual(errors.entries.map((e) => e.order), [1, 2, 3])
    assert.equal(errors.entries[0].messageEn, 'Not signed in or session invalid')
  })
})

test('build：site 生成 10 个文件，site 路由前缀与 versions / download-guide', () => {
  withFixture((root) => {
    const result = runBuild(root, 'site')
    assert.equal(result.ok, true)
    assert.deepEqual(result.files, [...HELP_GENERATED_BASE_FILES, ...HELP_SITE_EXTRA_FILES].sort())
    const dir = path.join(root, 'site/src/generated/help')
    assert.deepEqual(fs.readdirSync(dir).sort(), [...expectedFilesForTarget('site')].sort())

    const docsZh = readJson(root, 'site/src/generated/help/docs.zh-CN.json')
    assert.ok(docsZh.docs['quick-start/install'].html.includes('href="/docs/modules/account-auth"'))
    assert.ok(!docsZh.docs['quick-start/install'].html.includes('/help/docs/'))
    const docsEn = readJson(root, 'site/src/generated/help/docs.en-US.json')
    assert.ok(docsEn.docs['quick-start/install'].html.includes('href="/en/docs/modules/account-auth"'))

    const versions = readJson(root, 'site/src/generated/help/versions.json')
    assert.equal(versions.latest, 'v1.0.1')
    assert.equal(versions.releases.length, 2)
    assert.equal(versions.releases[0].assets.length, 6)
    const guide = readJson(root, 'site/src/generated/help/download-guide.json')
    assert.equal(guide.installCommand, guide.upgradeCommand)
  })
})

test('build：搜索索引（text / headings / 错误码当前语言字段 / 顺序确定性）', () => {
  withFixture((root) => {
    assert.equal(runBuild(root, 'frontend').ok, true)
    const zh = readJson(root, 'frontend/src/generated/help/search.zh-CN.json')
    const en = readJson(root, 'frontend/src/generated/help/search.en-US.json')
    assert.equal(zh.schemaVersion, 1)
    assert.equal(zh.lang, 'zh-CN')
    assert.equal(en.lang, 'en-US')
    assert.equal(zh.docs.length, 26)
    assert.equal(zh.errors.length, 3)
    // 顺序 = 导航顺序（分类顺序 + order）；先 quick_start 再 module_manual
    assert.equal(zh.docs[0].slug, 'quick-start/install')
    assert.equal(zh.docs[1].slug, 'modules/account-auth')
    const firstDoc = zh.docs[0]
    assert.equal(firstDoc.title, '安装与首次登录')
    assert.equal(firstDoc.category, 'quick_start')
    assert.ok(firstDoc.text.includes('安装'))
    assert.ok(!firstDoc.text.includes('##'))
    assert.ok(!firstDoc.text.includes(']('))
    assert.deepEqual(firstDoc.headings, ['安装'])
    assert.deepEqual(firstDoc.relatedErrorCodes, ['AUTH_001'])

    assert.equal(zh.errors[0].code, 'AUTH_001')
    assert.equal(zh.errors[0].message, '未登录或会话无效')
    assert.equal(zh.errors[0].meaning, '尚未登录或会话不可用。')
    assert.deepEqual(zh.errors[0].interfaces, ['GET /panel/menu/list'])
    assert.equal(en.errors[0].message, 'Not signed in or session invalid')
    assert.equal(en.errors[0].meaning, 'Not signed in or the session is unavailable.')
    assert.equal(en.errors[0].suggestion, 'Sign in and try again.')
    assert.equal(en.docs[0].title, 'Install and first sign-in')

    // 索引自身确定性
    const again = generateOutputs(
      validateRepository(root, { target: 'frontend', needVersions: false, needDownloadGuide: false, needI18n: false }),
      'frontend'
    )
    assert.equal(again.get('search.zh-CN.json'), JSON.stringify(zh, null, 2) + '\n')
    assert.equal(again.get('search.en-US.json'), JSON.stringify(en, null, 2) + '\n')
  })
})

test('build：同一输入重复生成字节完全一致（无时间戳）', () => {
  withFixture((root) => {
    assert.equal(runBuild(root, 'frontend').ok, true)
    const dir = path.join(root, 'frontend/src/generated/help')
    const first = Object.fromEntries(fs.readdirSync(dir).map((name) => [name, readFile(root, `frontend/src/generated/help/${name}`)]))
    assert.equal(runBuild(root, 'frontend').ok, true)
    const second = Object.fromEntries(fs.readdirSync(dir).map((name) => [name, readFile(root, `frontend/src/generated/help/${name}`)]))
    assert.deepEqual(second, first)
    for (const content of Object.values(first)) {
      assert.ok(content.endsWith('\n'))
      assert.ok(!content.includes('\r\n'))
      assert.ok(!content.includes('generatedAt'))
      assert.ok(!content.includes('timestamp'))
    }

    assert.equal(runBuild(root, 'site').ok, true)
    const siteDir = path.join(root, 'site/src/generated/help')
    const siteFirst = Object.fromEntries(
      fs.readdirSync(siteDir).map((name) => [name, readFile(root, `site/src/generated/help/${name}`)])
    )
    assert.equal(runBuild(root, 'site').ok, true)
    const siteSecond = Object.fromEntries(
      fs.readdirSync(siteDir).map((name) => [name, readFile(root, `site/src/generated/help/${name}`)])
    )
    assert.deepEqual(siteSecond, siteFirst)
  })
})

test('build：失败不覆盖既有输出、不产半成品；verify 不写文件', () => {
  withFixture((root) => {
    const ok = runBuild(root, 'frontend')
    assert.equal(ok.ok, true)
    const before = readFile(root, 'frontend/src/generated/help/meta.json')
    const beforeDocs = readFile(root, 'frontend/src/generated/help/docs.zh-CN.json')

    for (const lang of ['zh', 'en']) {
      const file = `docs/help/${lang}/quick-start/install.md`
      writeFile(root, file, readFile(root, file) + '\n[坏链接](../nope/missing)\n')
    }
    const failed = runBuild(root, 'frontend')
    assert.equal(failed.ok, false)
    assert.ok(failed.diagnostics.some((d) => d.rule === 'link-missing'))
    assert.equal(readFile(root, 'frontend/src/generated/help/meta.json'), before)
    assert.equal(readFile(root, 'frontend/src/generated/help/docs.zh-CN.json'), beforeDocs)
    const leftovers = fs.readdirSync(path.join(root, 'frontend/src/generated/help')).filter((n) => n.endsWith('.tmp'))
    assert.deepEqual(leftovers, [])
  })

  withFixture((root) => {
    const result = runVerify(root)
    assert.equal(result.ok, true)
    assert.equal(fs.existsSync(path.join(root, 'frontend/src/generated/help')), false)
    assert.equal(fs.existsSync(path.join(root, 'site/src/generated/help')), false)
  })
})

test('build：frontend target 不要求官网 UI 字典，site/verify 要求', () => {
  withFixture((root) => {
    fs.rmSync(path.join(root, 'site/src/i18n'), { recursive: true, force: true })
    assert.equal(runBuild(root, 'frontend').ok, true)
    const site = runBuild(root, 'site')
    assert.equal(site.ok, false)
    assert.ok(site.diagnostics.some((d) => d.rule === 'i18n-missing'))
    const verify = runVerify(root)
    assert.equal(verify.ok, false)
    assert.ok(verify.diagnostics.some((d) => d.rule === 'i18n-missing'))
  })
})

test('CLI：参数解析与退出码 0 / 1 / 2', () => {
  assert.deepEqual(parseArgs(['verify']), { ok: true, command: 'verify' })
  assert.deepEqual(parseArgs(['build', '--target', 'frontend']), { ok: true, command: 'build', target: 'frontend' })
  assert.deepEqual(parseArgs(['build', '--target=site']), { ok: true, command: 'build', target: 'site' })
  for (const argv of [
    [],
    ['nope'],
    ['build'],
    ['build', '--target'],
    ['build', '--target', 'bogus'],
    ['build', '--target', 'frontend', '--extra'],
    ['verify', 'extra']
  ]) {
    assert.equal(parseArgs(argv).ok, false, `expected usage error for ${argv.join(' ')}`)
  }

  withFixture((root) => {
    const run = (argv) => {
      const stdout = collector()
      const stderr = collector()
      const code = runCli(argv, { root, stdout, stderr })
      return { code, stdout: stdout.text(), stderr: stderr.text() }
    }
    assert.equal(run([]).code, 2)
    assert.ok(run([]).stderr.includes('用法'))
    assert.equal(run(['build', '--target', 'bad']).code, 2)
    assert.equal(run(['build']).code, 2)

    const built = run(['build', '--target', 'frontend'])
    assert.equal(built.code, 0)
    assert.ok(built.stdout.includes('help: build frontend ok'))
    assert.equal(built.stderr, '')

    const builtSite = run(['build', '--target=site'])
    assert.equal(builtSite.code, 0)
    assert.ok(builtSite.stdout.includes('help: build site ok'))
    assert.ok(builtSite.stdout.includes('2 releases'))

    const verified = run(['verify'])
    assert.equal(verified.code, 0)
    assert.ok(verified.stdout.includes('help: verify ok'))

    // 失败：退出码 1 + stderr 诊断格式
    fs.rmSync(path.join(root, 'docs/help/zh/faq/common.md'))
    const failed = run(['verify'])
    assert.equal(failed.code, 1)
    assert.ok(failed.stderr.includes('docs/help/en/faq/common.md:1: bilingual-missing:'))
    assert.ok(failed.stderr.includes('help: verify 失败'))

    const failedBuild = run(['build', '--target', 'frontend'])
    assert.equal(failedBuild.code, 1)
    assert.ok(failedBuild.stderr.includes('help: build 失败'))
  })
})

test('CLI：formatDiagnostic 输出 <文件>:<行>: <规则>: <说明>', () => {
  assert.equal(
    formatDiagnostic({ file: 'a/b.md', line: 3, rule: 'rule-x', message: '说明' }),
    'a/b.md:3: rule-x: 说明'
  )
})
