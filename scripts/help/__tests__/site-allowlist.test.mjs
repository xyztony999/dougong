import test from 'node:test'
import assert from 'node:assert/strict'
import {
  HELP_SITE_DEFAULT_DOMAIN,
  HELP_SITE_CUSTOM_DOMAIN,
  HELP_SITE_OFFICIAL_HOSTS,
  isAllowedExternalUrl,
  isAllowedHostForText
} from '../lib/constants.mjs'
import { scanCompliance } from '../lib/validate.mjs'

test('constants：官方站点主机白名单常量（api-help §3.4 / §3.6.2）', () => {
  assert.equal(HELP_SITE_DEFAULT_DOMAIN, 'dougong.pages.dev')
  assert.equal(HELP_SITE_CUSTOM_DOMAIN, 'dougong.tonyxyz.com')
  assert.deepEqual(HELP_SITE_OFFICIAL_HOSTS, ['dougong.tonyxyz.com', 'dougong.pages.dev'])
})

test('isAllowedExternalUrl：官方站点 https 链接放行（主机精确匹配，任意路径）', () => {
  const allowed = [
    'https://dougong.tonyxyz.com',
    'https://dougong.tonyxyz.com/',
    'https://dougong.tonyxyz.com/en/docs/modules/help',
    'https://dougong.tonyxyz.com/docs/error-codes#SEC_001',
    'https://dougong.pages.dev/',
    'https://dougong.pages.dev/docs/error-codes?q=SEC_001'
  ]
  for (const url of allowed) {
    assert.equal(isAllowedExternalUrl(url), true, url)
  }
})

test('isAllowedExternalUrl：拒绝 http / 子域 / 伪装后缀 / @ 凭据伪装', () => {
  const rejected = [
    'http://dougong.tonyxyz.com/',
    'http://dougong.pages.dev/',
    'https://sub.dougong.tonyxyz.com/',
    'https://evil.tonyxyz.com/',
    'https://dougong.tonyxyz.com.evil.com/',
    'https://dougong.pages.dev.evil.com/',
    'https://dougong.pages.dev@evil.com/',
    'https://user@dougong.tonyxyz.com/',
    'https://user:pass@dougong.tonyxyz.com/',
    'https://evil.com/dougong.tonyxyz.com',
    'https://evil.com/?u=https://dougong.tonyxyz.com',
    'ftp://dougong.tonyxyz.com/',
    'javascript:alert(1)',
    'dougong.tonyxyz.com'
  ]
  for (const url of rejected) {
    assert.equal(isAllowedExternalUrl(url), false, url)
  }
})

test('isAllowedExternalUrl：既有白名单规则保持不变', () => {
  assert.equal(isAllowedExternalUrl('https://github.com/xyztony999/dougong'), true)
  assert.equal(isAllowedExternalUrl('https://github.com/xyztony999/dougong/releases/tag/v0.8.3'), true)
  assert.equal(isAllowedExternalUrl('https://github.com/xyztony999/dougong-evil'), false)
  assert.equal(isAllowedExternalUrl('https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh'), true)
  assert.equal(isAllowedExternalUrl('https://token.actions.githubusercontent.com'), true)
  assert.equal(isAllowedExternalUrl('https://evil.example.com/path'), false)
})

test('isAllowedHostForText：仅精确放行两官方主机与既有白名单', () => {
  const allowed = [
    'dougong.tonyxyz.com',
    'dougong.pages.dev',
    'DOUGONG.TONYXYZ.COM',
    'DOUGONG.PAGES.DEV',
    'example.com',
    'docs.example.com',
    'github.com',
    'raw.githubusercontent.com',
    'token.actions.githubusercontent.com'
  ]
  for (const host of allowed) {
    assert.equal(isAllowedHostForText(host), true, host)
  }
  const rejected = [
    'sub.dougong.tonyxyz.com',
    'evil.tonyxyz.com',
    'dougong.tonyxyz.com.evil.com',
    'dougong.pages.dev.evil.com',
    'dougong.pages.dev@evil.com',
    'user@dougong.tonyxyz.com',
    'dougong.tonyxyz.com.',
    'evil.com'
  ]
  for (const host of rejected) {
    assert.equal(isAllowedHostForText(host), false, host)
  }
})

test('scanCompliance：docs/help 文本中的官方站点地址放行，非白名单仍拦截', () => {
  const clean = scanCompliance(
    '官网 https://dougong.tonyxyz.com/ 与默认域名 https://dougong.pages.dev/，见 [文档](https://dougong.tonyxyz.com/docs)。',
    'x.md'
  )
  assert.deepEqual(clean, [])

  const sub = scanCompliance('外链 https://sub.dougong.tonyxyz.com/ 不在白名单。', 'x.md')
  assert.ok(sub.some((d) => d.rule === 'compliance-example-domain'))
  assert.ok(sub.some((d) => d.rule === 'compliance-external-link'))

  const http = scanCompliance('外链 http://dougong.tonyxyz.com/ 不是 https。', 'x.md')
  assert.ok(http.some((d) => d.rule === 'compliance-external-link'))
})
