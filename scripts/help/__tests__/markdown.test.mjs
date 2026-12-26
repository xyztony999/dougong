import test from 'node:test'
import assert from 'node:assert/strict'
import { renderMarkdown, markdownToPlainText, escapeHtml, truncateSummary } from '../lib/markdown.mjs'

const docsSet = new Set(['quick-start/install', 'modules/account-auth', 'modules/help'])

function render(body, opts = {}) {
  return renderMarkdown(body, {
    file: 'doc.md',
    slug: opts.slug ?? 'quick-start/install',
    lang: opts.lang ?? 'zh-CN',
    target: opts.target ?? 'site',
    docsSet,
    linkMode: opts.linkMode ?? 'doc'
  })
}

test('markdown：标题 h2~h4 生成连续 id 与 headings，非法级别记录失败', () => {
  const out = render('## 第一节\n\n### 小节\n\n#### 细节\n\n正文')
  assert.equal(out.headings.length, 3)
  assert.deepEqual(out.headings, [
    { id: 'h-1', level: 2, text: '第一节' },
    { id: 'h-2', level: 3, text: '小节' },
    { id: 'h-3', level: 4, text: '细节' }
  ])
  assert.ok(out.html.includes('<h2 id="h-1">第一节</h2>'))
  assert.ok(out.html.includes('<h4 id="h-3">细节</h4>'))
  assert.deepEqual(out.diagnostics, [])

  const bad = render('# 一级标题\n\n##### 五级标题')
  assert.ok(bad.diagnostics.some((d) => d.rule === 'markdown-heading-level'))
  assert.equal(bad.headings.length, 0)
})

test('markdown：相对链接按 slug 解析并改写为目标语言路由', () => {
  const body = '参考 [账户](../modules/account-auth) 与 [帮助](../modules/help#h-1)。'
  const siteZh = render(body)
  assert.deepEqual(siteZh.diagnostics, [])
  assert.ok(siteZh.html.includes('href="/docs/modules/account-auth"'))
  assert.ok(siteZh.html.includes('href="/docs/modules/help#h-1"'))

  const siteEn = render(body, { lang: 'en-US' })
  assert.ok(siteEn.html.includes('href="/en/docs/modules/account-auth"'))

  const frontend = render(body, { target: 'frontend' })
  assert.ok(frontend.html.includes('href="/help/docs/modules/account-auth"'))

  const missing = render('参考 [不存在](../modules/nope)。')
  assert.ok(missing.diagnostics.some((d) => d.rule === 'link-missing'))
})

test('markdown：外链仅白名单并带 target/rel；非白名单与危险协议拒绝', () => {
  const allowed = render('[仓库](https://github.com/xyztony999/dougong) [许可](https://github.com/xyztony999/dougong/blob/main/LICENSE)')
  assert.deepEqual(allowed.diagnostics, [])
  assert.ok(
    allowed.html.includes(
      '<a href="https://github.com/xyztony999/dougong" target="_blank" rel="noopener noreferrer">仓库</a>'
    )
  )

  for (const bad of [
    '[evil](https://evil.example.com/xxx)',
    '[evil2](https://github.com/xyztony999/dougong-evil)',
    '[http](http://github.com/xyztony999/dougong)',
    '[js](javascript:alert(1))',
    '[data](data:text/html,<script>alert(1)</script>)',
    '[proto](//evil.com/x)'
  ]) {
    const out = render(bad)
    assert.ok(out.diagnostics.length > 0, `expected diagnostics for ${bad}`)
    assert.ok(!out.html.includes('<a '), `expected no anchor for ${bad}: ${out.html}`)
  }
})

test('markdown：代码块与行内代码一律转义（不解析内部 HTML / 链接 / 强调）', () => {
  const body = '```js\nconst x = "<script>alert(1)</script>"\nconst y = 1 < 2\n```\n\n行内 `<img src=x onerror=1>` 与 **加粗** *斜体*。'
  const out = render(body)
  assert.deepEqual(out.diagnostics, [])
  assert.ok(out.html.includes('<pre><code class="language-js">'))
  assert.ok(out.html.includes('&lt;script&gt;alert(1)&lt;/script&gt;'))
  assert.ok(out.html.includes('<code>&lt;img src=x onerror=1&gt;</code>'))
  assert.ok(out.html.includes('<strong>加粗</strong>'))
  assert.ok(out.html.includes('<em>斜体</em>'))
  assert.ok(!out.html.includes('<script>'))
})

test('markdown：表格、引用块、列表、分隔线、段落', () => {
  const body = `## 段落

第一行
第二行

- 项目一
- 项目二

1. 第一步
2. 第二步

| 列 A | 列 B |
| --- | --- |
| 值 1 | 值 2 |

> 引用内容

---

结尾`
  const out = render(body)
  assert.deepEqual(out.diagnostics, [])
  assert.ok(out.html.includes('<p>第一行 第二行</p>'))
  assert.ok(out.html.includes('<ul><li>项目一</li><li>项目二</li></ul>'))
  assert.ok(out.html.includes('<ol><li>第一步</li><li>第二步</li></ol>'))
  assert.ok(out.html.includes('<table><thead><tr><th>列 A</th><th>列 B</th></tr></thead><tbody><tr><td>值 1</td><td>值 2</td></tr></tbody></table>'))
  assert.ok(out.html.includes('<blockquote><p>引用内容</p></blockquote>'))
  assert.ok(out.html.includes('<hr>'))
})

test('markdown：XSS 用例（script / iframe / 事件属性 / 原始 HTML / 图片 / 实体 / 危险协议）', () => {
  const cases = [
    ['<script>alert(1)</script>', 'raw-html'],
    ['<iframe src="https://evil.example.com"></iframe>', 'raw-html'],
    ['<img src=x onerror=alert(1)>', 'raw-html'],
    ['<b>粗体</b>', 'raw-html'],
    ['![alt](https://example.com/a.png)', 'markdown-image'],
    ['&lt;script&gt;alert(1)&lt;/script&gt;', 'html-entity'],
    ['[x](javascript:alert(1))', 'markdown-link-protocol'],
    ['[x](data:text/html;base64,PHNjcmlwdD4=)', 'markdown-link-protocol']
  ]
  for (const [payload, rule] of cases) {
    const out = render(`前缀 ${payload} 后缀`)
    assert.ok(out.diagnostics.some((d) => d.rule === rule), `expected ${rule} for ${payload}: ${JSON.stringify(out.diagnostics)}`)
    assert.ok(!out.html.includes('<script'), payload)
    assert.ok(!out.html.includes('<iframe'), payload)
    assert.ok(!out.html.includes('<img'), payload)
    assert.ok(!/<[^>]*\sonerror=/i.test(out.html), payload)
    assert.ok(!out.html.includes('href="javascript:'), payload)
    assert.ok(!out.html.includes('href="data:'), payload)
    assert.ok(!out.html.includes('<b>'), payload)
  }

  const inlineStyle = render('<div style="background:url(https://evil.example.com/x)">x</div>')
  assert.ok(inlineStyle.diagnostics.some((d) => d.rule === 'raw-html'))
  assert.ok(!inlineStyle.html.includes('style="'))
  assert.ok(!inlineStyle.html.includes('<div'))

  const unclosed = render('```js\nconst x = 1')
  assert.ok(unclosed.diagnostics.some((d) => d.rule === 'code-fence-unclosed'))
})

test('markdown：纯文本提取与摘要截断', () => {
  const md = `## 标题

段落 **加粗** 与 \`代码\` 和 [链接](../modules/account-auth)。

- 列表项`
  const plain = markdownToPlainText(md)
  assert.ok(plain.includes('标题'))
  assert.ok(plain.includes('段落 加粗 与 代码 和 链接'))
  assert.ok(plain.includes('列表项'))
  assert.ok(!plain.includes('**'))
  assert.ok(!plain.includes('`'))
  assert.ok(!plain.includes('](../'))

  const long = '字'.repeat(250)
  const cut = truncateSummary(long, 200)
  assert.equal(Array.from(cut).length, 200)
  assert.ok(cut.endsWith('…'))
  assert.equal(truncateSummary('短文本', 200), '短文本')
})

test('markdown：escapeHtml 转义全部五类字符', () => {
  assert.equal(escapeHtml(`<>&"'`), '&lt;&gt;&amp;&quot;&#39;')
})
