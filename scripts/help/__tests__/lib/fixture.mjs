/**
 * 测试夹具仓库构造（scripts/help/__tests__ 专用；零第三方依赖）。
 * 生成一个最小但完整通过校验的仓库结构，测试按需改写其中一个文件验证失败诊断。
 */
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { HELP_DOC_CATEGORIES, HELP_PUBLISHED_MODULES } from '../../lib/constants.mjs'

export const INSTALL_COMMAND =
  'curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash'
export const IDENTITY =
  'https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/<版本 tag>'
export const ISSUER = 'https://token.actions.githubusercontent.com'
export const SKIP_ENV = 'DOUGONG_SKIP_SIGSTORE=1'

export function writeFile(rootOrAbs, relOrContent, maybeContent) {
  const isTwoArg = maybeContent === undefined
  const abs = isTwoArg ? rootOrAbs : path.join(rootOrAbs, relOrContent)
  const content = isTwoArg ? relOrContent : maybeContent
  fs.mkdirSync(path.dirname(abs), { recursive: true })
  fs.writeFileSync(abs, content, 'utf8')
  return abs
}

export function readFile(root, rel) {
  return fs.readFileSync(path.join(root, rel), 'utf8')
}

export function readJson(root, rel) {
  return JSON.parse(readFile(root, rel))
}

function fm(fields) {
  const lines = ['---']
  for (const [k, v] of Object.entries(fields)) {
    if (v === undefined || v === null) continue
    if (Array.isArray(v)) lines.push(`${k}: [${v.join(', ')}]`)
    else lines.push(`${k}: ${v}`)
  }
  lines.push('---')
  return lines.join('\n')
}

export const FIXTURE_DOCS = [
  {
    slug: 'quick-start/install',
    category: 'quick_start',
    order: 10,
    modules: ['panel-core'],
    relatedErrorCodes: ['AUTH_001'],
    zhTitle: '安装与首次登录',
    enTitle: 'Install and first sign-in',
    zhBody: '## 安装\n\n先安装面板，再参考 [账户与认证](../modules/account-auth)。',
    enBody: '## Install\n\nInstall the panel, then read [Accounts and authentication](../modules/account-auth).'
  },
  ...HELP_PUBLISHED_MODULES.map((key, i) => ({
    slug: `modules/${key}`,
    category: 'module_manual',
    order: (i + 1) * 10,
    modules: [key],
    relatedErrorCodes: [],
    zhTitle: `模块手册 ${key}`,
    enTitle: `Module manual ${key}`,
    zhBody: `## 模块定位\n\n介绍 ${key} 的页面与常用操作。`,
    enBody: `## Module overview\n\nPages and common tasks for ${key}.`
  })),
  {
    slug: 'reference/cli',
    category: 'reference',
    order: 10,
    modules: ['panel-core'],
    relatedErrorCodes: ['RATE_LIMITED'],
    zhTitle: 'CLI 命令参考',
    enTitle: 'CLI reference',
    zhBody: '## 命令\n\n运行 `dougong status` 查看状态。',
    enBody: '## Commands\n\nRun `dougong status` to inspect status.'
  },
  {
    slug: 'error-codes/overview',
    category: 'error_codes',
    order: 10,
    modules: ['help'],
    relatedErrorCodes: ['AUTH_001'],
    zhTitle: '错误码大全说明',
    enTitle: 'About error codes',
    zhBody: '## 说明\n\n每条错误码都有固定文案与释义。',
    enBody: '## Overview\n\nEvery error code has a fixed message and description.'
  },
  {
    slug: 'faq/common',
    category: 'faq',
    order: 10,
    modules: ['help'],
    relatedErrorCodes: [],
    zhTitle: '常见问题',
    enTitle: 'FAQ',
    zhBody: '## 常见问题\n\n- 安装后如何访问？',
    enBody: '## FAQ\n\n- How do I open the panel after install?'
  },
  {
    slug: 'troubleshooting/guide',
    category: 'troubleshooting',
    order: 10,
    modules: ['panel-core'],
    relatedErrorCodes: ['MIG_001'],
    zhTitle: '排障指南',
    enTitle: 'Troubleshooting guide',
    zhBody: '## 步骤\n\n1. 查看服务状态。',
    enBody: '## Steps\n\n1. Check service status.'
  },
  {
    slug: 'security/permissions',
    category: 'security',
    order: 10,
    modules: ['account-auth'],
    relatedErrorCodes: ['AUTH_001'],
    zhTitle: '安全与权限',
    enTitle: 'Security and permissions',
    zhBody: '## 角色\n\n管理员与只读用户。',
    enBody: '## Roles\n\nAdministrator and read-only users.'
  },
  {
    slug: 'changelog/index',
    category: 'changelog',
    order: 10,
    modules: ['help'],
    relatedErrorCodes: [],
    zhTitle: '更新日志',
    enTitle: 'Changelog',
    zhBody: '## 版本\n\n近期版本摘要。',
    enBody: '## Releases\n\nRecent release highlights.'
  },
  {
    slug: 'migration/bt',
    category: 'migration',
    order: 10,
    modules: ['migration'],
    relatedErrorCodes: ['MIG_'],
    zhTitle: '迁移指南',
    enTitle: 'Migration guide',
    zhBody: '## 迁移\n\n使用 `dougong migrate-bt scan` 扫描，错误码 MIG_001。',
    enBody: '## Migration\n\nRun `dougong migrate-bt scan`, see error MIG_001.'
  }
]

export function errorCatalogFixture() {
  const entries = [
    {
      code: 'AUTH_001',
      family: 'AUTH',
      module: 'account-auth',
      messageZh: '未登录或会话无效',
      messageEn: 'Not signed in or session invalid',
      meaningZh: '尚未登录或会话不可用。',
      meaningEn: 'Not signed in or the session is unavailable.',
      triggerZh: '未携带有效会话访问受保护页面。',
      triggerEn: 'Accessing a protected page without a valid session.',
      suggestionZh: '请先登录后再访问。',
      suggestionEn: 'Sign in and try again.',
      relatedInterfaces: ['GET /panel/menu/list'],
      order: 1
    },
    {
      code: 'MIG_001',
      family: 'MIG',
      module: 'migration',
      messageZh: '参数错误',
      messageEn: 'Invalid parameters',
      meaningZh: '迁移参数不合法。',
      meaningEn: 'Migration parameters are invalid.',
      triggerZh: '提交的迁移参数未通过校验。',
      triggerEn: 'The submitted migration parameters failed validation.',
      suggestionZh: '检查参数字段后重试。',
      suggestionEn: 'Check the fields and retry.',
      relatedInterfaces: ['POST /migration/task/apply'],
      order: 2
    },
    {
      code: 'RATE_LIMITED',
      family: 'COMMON',
      module: 'panel-core',
      messageZh: '访问过于频繁',
      messageEn: 'Too many requests',
      meaningZh: '请求频率超过限制。',
      meaningEn: 'The request rate exceeded the limit.',
      triggerZh: '短时间内请求次数过多。',
      triggerEn: 'Too many requests in a short period.',
      suggestionZh: '稍后重试。',
      suggestionEn: 'Retry later.',
      relatedInterfaces: ['GET /panel/menu/list'],
      order: 3
    }
  ]
  return { schemaVersion: 1, total: entries.length, families: ['AUTH', 'MIG', 'COMMON'], entries }
}

export function errorMetaFixture() {
  return {
    AUTH_001: {
      meaning: { zh: '尚未登录或会话不可用。', en: 'Not signed in or the session is unavailable.' },
      trigger: { zh: '未携带有效会话访问受保护页面。', en: 'Accessing a protected page without a valid session.' },
      suggestion: { zh: '请先登录后再访问。', en: 'Sign in and try again.' },
      relatedInterfaces: ['GET /panel/menu/list']
    },
    MIG_001: {
      meaning: { zh: '迁移参数不合法。', en: 'Migration parameters are invalid.' },
      trigger: { zh: '提交的迁移参数未通过校验。', en: 'The submitted migration parameters failed validation.' },
      suggestion: { zh: '检查参数字段后重试。', en: 'Check the fields and retry.' },
      relatedInterfaces: ['POST /migration/task/apply']
    },
    RATE_LIMITED: {
      meaning: { zh: '请求频率超过限制。', en: 'The request rate exceeded the limit.' },
      trigger: { zh: '短时间内请求次数过多。', en: 'Too many requests in a short period.' },
      suggestion: { zh: '稍后重试。', en: 'Retry later.' },
      relatedInterfaces: ['GET /panel/menu/list']
    }
  }
}

export function downloadGuideFixture() {
  return {
    schemaVersion: 1,
    installCommand: INSTALL_COMMAND,
    upgradeCommand: INSTALL_COMMAND,
    upgradeNote: { zh: '升级时重复执行同一命令。', en: 'Run the same command again to upgrade.' },
    mirrorExamples: [
      {
        label: { zh: '指定版本', en: 'Pinned version' },
        command: 'DOUGONG_VERSION=v1.0.1 sudo -E bash install.sh',
        note: null
      }
    ],
    requirements: {
      zh: ['Linux 服务器，使用 systemd 管理服务'],
      en: ['A Linux server with systemd']
    },
    afterInstall: {
      zh: ['打开安装输出的面板地址'],
      en: ['Open the panel address printed by the installer']
    },
    verification: {
      summary: { zh: '先校验 sha256，再校验 Sigstore 签名。', en: 'Verify sha256 first, then the Sigstore signature.' },
      identity: IDENTITY,
      issuer: ISSUER,
      steps: [
        {
          title: { zh: '校验摘要', en: 'Verify checksum' },
          detail: { zh: '比对下载文件的摘要。', en: 'Compare the digest of each downloaded file.' }
        }
      ],
      skipEnv: SKIP_ENV,
      skipNote: { zh: '仅在校验工具无法安装时使用。', en: 'Use only when the verification tool cannot be installed.' },
      manualCommands: [
        {
          title: { zh: '校验摘要', en: 'Verify checksum' },
          command: 'sha256sum -c sha256sums.txt --ignore-missing'
        }
      ]
    }
  }
}

export function createFixture() {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'dougong-help-fixture-'))
  writeFile(rawPath(root, 'README.md'), `# Dougong\n\n\`\`\`bash\n${INSTALL_COMMAND}\n\`\`\`\n`)
  writeFile(
    rawPath(root, 'SECURITY.md'),
    `# Security\n\n- certificate identity: ${IDENTITY}\n- issuer: ${ISSUER}\n- skip: ${SKIP_ENV}\n`
  )
  writeFile(rawPath(root, 'install.sh'), `#!/usr/bin/env bash\n# ${SKIP_ENV}\n`)
  writeFile(
    rawPath(root, '.github/workflows/release.yml'),
    [
      'name: Release',
      'jobs:',
      '  release:',
      '    steps:',
      '      - run: |',
      '          gh release create "$TAG" \\',
      '            out/dougong-linux-amd64.tar.gz \\',
      '            out/dougong-linux-amd64.tar.gz.sigstore.json \\',
      '            out/dougong-linux-arm64.tar.gz \\',
      '            out/dougong-linux-arm64.tar.gz.sigstore.json \\',
      '            out/sha256sums.txt \\',
      '            out/sha256sums.txt.sigstore.json'
    ].join('\n') + '\n'
  )
  writeFile(
    rawPath(root, 'CHANGELOG.md'),
    `# Changelog

## Unreleased - draft

Draft notes are skipped.

## v1.0.1 - 2026-01-05

### Changes

- Improved migration flow.
- Fixed backup edge case.

## v1.0.0 - 2026-01-01

### Changes

- Initial release.
`
  )
  writeFile(
    rawPath(root, 'docs/help/en/changelog/v1.0.1.md'),
    '## Highlights\n\nDougong v1.0.1 was released on 2026-01-05.\n\n- Migration improvements\n'
  )
  writeFile(
    rawPath(root, 'docs/help/en/changelog/v1.0.0.md'),
    '## Highlights\n\nDougong v1.0.0 was the initial release.\n'
  )
  writeFile(
    rawPath(root, 'docs/help/error-codes/meta.json'),
    JSON.stringify(errorMetaFixture(), null, 2) + '\n'
  )
  writeFile(
    rawPath(root, 'docs/help/error-codes/exemptions.json'),
    JSON.stringify({ codes: [] }, null, 2) + '\n'
  )
  writeFile(
    rawPath(root, 'docs/help/generated/error-codes.json'),
    JSON.stringify(errorCatalogFixture(), null, 2) + '\n'
  )
  writeFile(
    rawPath(root, 'docs/help/coverage.json'),
    JSON.stringify(
      {
        schemaVersion: 1,
        modules: HELP_PUBLISHED_MODULES.map((key) => ({
          key,
          pages: ['main'],
          docs: [`modules/${key}`]
        }))
      },
      null,
      2
    ) + '\n'
  )
  writeFile(
    rawPath(root, 'docs/help/releases/download-guide.json'),
    JSON.stringify(downloadGuideFixture(), null, 2) + '\n'
  )
  writeFile(
    rawPath(root, 'site/src/i18n/zh-CN.json'),
    JSON.stringify({ 'brand.name': '斗拱面板', 'docs.stats': '共 {docCount} 篇文档' }, null, 2) + '\n'
  )
  writeFile(
    rawPath(root, 'site/src/i18n/en-US.json'),
    JSON.stringify({ 'brand.name': 'Dougong Panel', 'docs.stats': '{docCount} docs' }, null, 2) + '\n'
  )
  for (const doc of FIXTURE_DOCS) {
    const zhBody = doc.zhBody ?? '## 内容\n\n测试正文。'
    const enBody = doc.enBody ?? '## Content\n\nTest body.'
    writeFile(
      rawPath(root, `docs/help/zh/${doc.slug}.md`),
      `${fm({
        slug: doc.slug,
        title: doc.zhTitle,
        summary: doc.zhTitle,
        category: doc.category,
        order: doc.order,
        updated: '2026-01-05',
        modules: doc.modules,
        relatedErrorCodes: doc.relatedErrorCodes,
        source: doc.source
      })}\n\n${zhBody}\n`
    )
    writeFile(
      rawPath(root, `docs/help/en/${doc.slug}.md`),
      `${fm({
        slug: doc.slug,
        title: doc.enTitle,
        summary: doc.enTitle,
        category: doc.category,
        order: doc.order,
        updated: '2026-01-05',
        modules: doc.modules,
        relatedErrorCodes: doc.relatedErrorCodes,
        source: doc.source
      })}\n\n${enBody}\n`
    )
  }
  void HELP_DOC_CATEGORIES
  return root
}

function rawPath(root, rel) {
  return path.join(root, rel)
}

export function cleanupFixture(root) {
  if (root && fs.existsSync(root)) fs.rmSync(root, { recursive: true, force: true })
}
