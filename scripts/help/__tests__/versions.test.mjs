import test from 'node:test'
import assert from 'node:assert/strict'
import { loadVersions } from '../lib/validate.mjs'
import { HELP_RELEASE_ASSETS } from '../lib/constants.mjs'
import { createFixture, cleanupFixture, readFile, writeFile } from './lib/fixture.mjs'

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

function load(root) {
  const diagnostics = []
  const manifest = loadVersions(root, diagnostics)
  return { manifest, diagnostics, rules: diagnostics.map((d) => d.rule) }
}

test('versions：解析 CHANGELOG 正式小节、英文摘要、固定 6 项资产与排序', () => {
  withFixture((root) => {
    const { manifest, diagnostics } = load(root)
    assert.deepEqual(diagnostics, [])
    assert.equal(manifest.schemaVersion, 1)
    assert.equal(manifest.latest, 'v1.0.1')
    assert.deepEqual(manifest.releases.map((r) => r.tag), ['v1.0.1', 'v1.0.0'])
    assert.deepEqual(manifest.releases.map((r) => r.latest), [true, false])
    const first = manifest.releases[0]
    assert.equal(first.version, '1.0.1')
    assert.equal(first.date, '2026-01-05')
    assert.ok(first.notes.includes('<h3') || first.notes.includes('<li>'))
    assert.ok(first.notesEn.includes('Migration improvements'))
    assert.ok(first.summary.length > 0 && Array.from(first.summary).length <= 200)
    assert.ok(first.summaryEn.length > 0 && Array.from(first.summaryEn).length <= 200)
    assert.equal(first.releaseUrl, 'https://github.com/xyztony999/dougong/releases/tag/v1.0.1')
    assert.deepEqual(first.assets.map((a) => a.name), HELP_RELEASE_ASSETS)
    assert.equal(first.assets.length, 6)
    for (const asset of first.assets) {
      assert.equal(asset.url, `https://github.com/xyztony999/dougong/releases/download/v1.0.1/${asset.name}`)
    }
    // 未发布草稿（非正式标题）被跳过
    assert.ok(!manifest.releases.some((r) => r.tag.includes('Unreleased')))
  })
})

test('versions：缺失或空英文摘要失败、多余英文摘要失败', () => {
  withFixture((root) => {
    writeFile(root, 'docs/help/en/changelog/v1.0.0.md', '   \n')
    const { rules, diagnostics } = load(root)
    assert.ok(rules.includes('changelog-en-missing'))
    assert.ok(diagnostics.length > 0)
  })

  withFixture((root) => {
    writeFile(root, 'docs/help/en/changelog/v9.9.9.md', '## Highlights\n\nExtra notes.\n')
    const { rules } = load(root)
    assert.ok(rules.includes('changelog-en-extra'))
  })
})

test('versions：空清单、非法日期、重复 tag 与 release.yml 产物一致性', () => {
  withFixture((root) => {
    writeFile(root, 'CHANGELOG.md', '# Changelog\n\n## Unreleased - draft\n\ntext\n')
    const { manifest, rules } = load(root)
    assert.equal(manifest, null)
    assert.ok(rules.includes('versions-empty'))
  })

  withFixture((root) => {
    writeFile(
      root,
      'CHANGELOG.md',
      `## v1.0.1 - 2026-02-30\n\nnotes\n\n## v1.0.1 - 2026-01-05\n\nnotes 2\n`
    )
    const { rules } = load(root)
    assert.ok(rules.includes('versions-date'))
    assert.ok(rules.includes('versions-duplicate'))
  })

  withFixture((root) => {
    writeFile(root, '.github/workflows/release.yml', 'name: Release\n')
    const { rules } = load(root)
    assert.ok(rules.includes('release-assets-mismatch'))
  })

  withFixture((root) => {
    const content = readFile(root, 'CHANGELOG.md') + '\n## v1.0.2 - 2026-01-06\n\nnotes\n'
    writeFile(root, 'CHANGELOG.md', content)
    writeFile(root, 'docs/help/en/changelog/v1.0.2.md', '## Highlights\n\nNew notes.\n')
    writeFile(root, '.github/workflows/release.yml', 'name: Release\n')
    const { rules } = load(root)
    assert.ok(rules.includes('release-assets-mismatch'))
  })
})

test('versions：摘要截断 ≤200 字、安全 HTML 与卸载/非白名单链接转为纯文本', () => {
  withFixture((root) => {
    const longZh = '长'.repeat(260)
    const longEn = 'word '.repeat(80).trim()
    writeFile(
      root,
      'CHANGELOG.md',
      `## v2.0.0 - 2026-03-01\n\n### Changes\n\n- ${longZh}\n- [外部](https://github.com/sigstore/cosign)\n\n## v1.0.1 - 2026-01-05\n\nMaintenance.\n\n## v1.0.0 - 2026-01-01\n\nInitial.\n`
    )
    writeFile(root, 'docs/help/en/changelog/v2.0.0.md', `## Highlights\n\n${longEn}\n`)
    writeFile(root, 'docs/help/en/changelog/v1.0.0.md', '## Highlights\n\nInitial.\n')
    const { manifest, diagnostics } = load(root)
    assert.deepEqual(diagnostics, [])
    assert.equal(manifest.latest, 'v2.0.0')
    const top = manifest.releases[0]
    assert.equal(Array.from(top.summary).length, 200)
    assert.ok(top.summary.endsWith('…'))
    assert.equal(Array.from(top.summaryEn).length, 200)
    assert.ok(!top.notes.includes('<a '))
    assert.ok(top.notes.includes('外部'))
    assert.ok(!top.notes.includes('href="https://github.com/sigstore/cosign"'))
  })
})

test('versions：发布说明中的原始 HTML 被拦截', () => {
  withFixture((root) => {
    writeFile(
      root,
      'CHANGELOG.md',
      `## v1.0.1 - 2026-01-05\n\n- <script>alert(1)</script>\n\n## v1.0.0 - 2026-01-01\n\nInitial.\n`
    )
    const { rules } = load(root)
    assert.ok(rules.includes('raw-html'))
  })
})
