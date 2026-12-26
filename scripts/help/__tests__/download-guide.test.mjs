import test from 'node:test'
import assert from 'node:assert/strict'
import { loadDownloadGuide } from '../lib/validate.mjs'
import {
  createFixture,
  cleanupFixture,
  readFile,
  writeFile,
  readJson,
  downloadGuideFixture,
  INSTALL_COMMAND,
  IDENTITY,
  ISSUER,
  SKIP_ENV
} from './lib/fixture.mjs'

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

function mutateGuide(root, mutator) {
  const guide = downloadGuideFixture()
  mutator(guide)
  writeFile(root, 'docs/help/releases/download-guide.json', JSON.stringify(guide, null, 2))
}

function load(root) {
  const diagnostics = []
  const guide = loadDownloadGuide(root, diagnostics)
  return { guide, diagnostics, rules: diagnostics.map((d) => d.rule) }
}

test('download-guide：夹具通过并输出归一化结构', () => {
  withFixture((root) => {
    const { guide, diagnostics } = load(root)
    assert.deepEqual(diagnostics, [])
    assert.equal(guide.schemaVersion, 1)
    assert.equal(guide.installCommand, INSTALL_COMMAND)
    assert.equal(guide.upgradeCommand, guide.installCommand)
    assert.equal(guide.verification.identity, IDENTITY)
    assert.equal(guide.verification.issuer, ISSUER)
    assert.equal(guide.verification.skipEnv, SKIP_ENV)
    assert.equal(guide.mirrorExamples.length, 1)
    assert.ok(guide.verification.manualCommands.length > 0)
  })
})

test('download-guide：upgradeCommand 必须与 installCommand 严格相等', () => {
  withFixture((root) => {
    mutateGuide(root, (g) => {
      g.upgradeCommand = `${INSTALL_COMMAND} --extra`
    })
    const { rules } = load(root)
    assert.ok(rules.includes('download-guide-upgrade-command'))
  })
  withFixture((root) => {
    mutateGuide(root, (g) => {
      g.upgradeCommand = ''
    })
    const { rules } = load(root)
    assert.ok(rules.includes('download-guide-field'))
  })
})

test('download-guide：installCommand 必须逐字出现在 README.md', () => {
  withFixture((root) => {
    writeFile(root, 'README.md', '# Dougong\n\nno command here\n')
    const { rules } = load(root)
    assert.ok(rules.includes('download-guide-install-command'))
  })
})

test('download-guide：64 位 hex 字面量命中即失败（说明字段与源文档全文，无豁免）', () => {
  const hex = 'a'.repeat(64)
  withFixture((root) => {
    mutateGuide(root, (g) => {
      g.verification.summary.zh = `参考哈希 ${hex}`
    })
    const { rules } = load(root)
    assert.ok(rules.includes('download-guide-hex-literal'))
  })
  for (const rel of ['README.md', 'SECURITY.md', 'install.sh']) {
    withFixture((root) => {
      writeFile(root, rel, readFile(root, rel) + `\n${'0123456789abcdef'.repeat(4)}\n`)
      const { rules } = load(root)
      assert.ok(rules.includes('download-guide-hex-literal'), `expected hex failure from ${rel}`)
    })
  }
})

test('download-guide：identity / issuer / skipEnv 与 SECURITY.md、install.sh 一致', () => {
  withFixture((root) => {
    mutateGuide(root, (g) => {
      g.verification.identity = 'https://github.com/other/repo/.github/workflows/release.yml@refs/tags/<tag>'
    })
    const { rules } = load(root)
    assert.ok(rules.includes('download-guide-identity'))
  })
  withFixture((root) => {
    mutateGuide(root, (g) => {
      g.verification.identity = 'https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/<版本 tag>'
    })
    writeFile(root, 'SECURITY.md', '# Security\n\nno identity here\n')
    const { rules } = load(root)
    assert.ok(rules.includes('download-guide-identity'))
  })
  withFixture((root) => {
    mutateGuide(root, (g) => {
      g.verification.issuer = 'https://accounts.example.com'
    })
    const { rules } = load(root)
    assert.ok(rules.includes('download-guide-issuer'))
  })
  withFixture((root) => {
    mutateGuide(root, (g) => {
      g.verification.skipEnv = 'SKIP=1'
    })
    const { rules } = load(root)
    assert.ok(rules.includes('download-guide-skip-env'))
  })
  withFixture((root) => {
    const security = readFile(root, 'SECURITY.md')
    writeFile(root, 'SECURITY.md', security.replace(SKIP_ENV, 'OTHER'))
    const installSh = readFile(root, 'install.sh')
    writeFile(root, 'install.sh', installSh.replace(SKIP_ENV, 'OTHER'))
    const { rules } = load(root)
    assert.ok(rules.includes('download-guide-skip-env'))
  })
})

test('download-guide：外链白名单、示例规范、manualCommands 非空与镜像上限', () => {
  withFixture((root) => {
    mutateGuide(root, (g) => {
      g.afterInstall.zh = ['打开 https://evil.example.com/panel']
    })
    const { rules } = load(root)
    assert.ok(rules.includes('download-guide-external-link'))
  })
  withFixture((root) => {
    mutateGuide(root, (g) => {
      g.requirements.zh = ['服务器 IP 198.51.100.24']
    })
    const { rules } = load(root)
    assert.ok(rules.includes('compliance-example-ip'))
  })
  withFixture((root) => {
    mutateGuide(root, (g) => {
      g.verification.manualCommands = []
    })
    const { rules } = load(root)
    assert.ok(rules.includes('download-guide-field'))
  })
  withFixture((root) => {
    mutateGuide(root, (g) => {
      g.mirrorExamples = Array.from({ length: 11 }, (_, i) => ({
        label: { zh: `镜像 ${i}`, en: `Mirror ${i}` },
        command: 'sudo bash install.sh',
        note: null
      }))
    })
    const { rules } = load(root)
    assert.ok(rules.includes('download-guide-mirrors'))
  })
  withFixture((root) => {
    mutateGuide(root, (g) => {
      g.upgradeNote.en = ''
    })
    const { rules } = load(root)
    assert.ok(rules.includes('schema-value'))
  })
  // 原始结构保持
  withFixture((root) => {
    const raw = readJson(root, 'docs/help/releases/download-guide.json')
    assert.equal(raw.installCommand, readFile(root, 'README.md').includes(raw.installCommand) ? raw.installCommand : '')
  })
})
