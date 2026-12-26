// Node 22.22 在部分平台（Windows）把目录参数按单个文件解析：通过目录下的 index.js
// 兜底加载同目录全部 *.test.mjs，保证 `node --test scripts/help/__tests__/` 在所有平台
// 都能发现并执行全部用例。Linux 上目录扫描会直接发现 *.test.mjs（本文件不匹配测试文件
// 命名模式，不会重复注册用例）。
const fs = require('node:fs')
const path = require('node:path')
const { pathToFileURL } = require('node:url')

const dir = __dirname
const files = fs
  .readdirSync(dir)
  .filter((name) => name.endsWith('.test.mjs'))
  .sort()

Promise.all(files.map((name) => import(pathToFileURL(path.join(dir, name)).href))).catch((err) => {
  console.error(err)
  process.exitCode = 1
})
