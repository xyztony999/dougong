import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const here = path.dirname(fileURLToPath(import.meta.url))
const vectorsPath = path.join(here, 'search-vectors.json')

test('shared search vectors：覆盖 C-2 要求的 ≥10 组固定用例与分类', () => {
  const raw = JSON.parse(fs.readFileSync(vectorsPath, 'utf8'))
  assert.equal(raw.version, 1)
  assert.ok(Array.isArray(raw.cases))
  assert.ok(raw.cases.length >= 10)
  const names = raw.cases.map((item) => item.name)
  for (const required of [
    '中文子串',
    '中文二元组',
    '英文词边界',
    '英文不匹配子串',
    '错误码精确',
    '错误码前缀',
    '多词 AND',
    '无结果',
    '特殊字符',
    '超长截断',
    '大小写'
  ]) {
    assert.ok(names.includes(required), `缺少向量分类：${required}`)
  }
  assert.ok(Array.isArray(raw.index?.docs) && raw.index.docs.length > 0)
  assert.ok(Array.isArray(raw.index?.errors) && raw.index.errors.length > 0)
  for (const item of raw.cases) {
    assert.equal(typeof item.query, 'string')
    assert.ok(Array.isArray(item.expected))
    for (const exp of item.expected) {
      assert.ok(exp.type === 'doc' || exp.type === 'error')
      assert.equal(typeof exp.key, 'string')
      assert.equal(typeof exp.score, 'number')
    }
  }
  const longCase = raw.cases.find((item) => item.name === '超长截断')
  assert.equal(longCase.queryLength, 128)
  assert.ok(longCase.query.length > 128)
})
