#!/usr/bin/env node
/**
 * help 共享构建/校验脚本（api-help.md v1.0 §3.6.2）。
 *
 * Node 22 ESM、仅标准库、零第三方依赖、只读本地文件、零网络。
 * 命令：
 *   node scripts/help/cli.mjs build --target frontend
 *   node scripts/help/cli.mjs build --target site
 *   node scripts/help/cli.mjs verify
 *
 * 退出码：0 = 成功；1 = 校验/生成失败；2 = 用法或参数错误。
 */
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { runBuild, runVerify } from './lib/build.mjs'

const USAGE = `用法:
  node scripts/help/cli.mjs build --target frontend|site
  node scripts/help/cli.mjs verify`

export function resolveRepoRoot() {
  const here = fileURLToPath(import.meta.url)
  return path.resolve(path.dirname(here), '..', '..')
}

export function parseArgs(argv) {
  if (!Array.isArray(argv) || argv.length === 0) {
    return { ok: false, error: '缺少子命令' }
  }
  const command = argv[0]
  if (command === 'verify') {
    if (argv.length > 1) return { ok: false, error: `verify 不接受额外参数：${argv.slice(1).join(' ')}` }
    return { ok: true, command: 'verify' }
  }
  if (command === 'build') {
    let target = null
    for (let i = 1; i < argv.length; i++) {
      const arg = argv[i]
      if (arg === '--target') {
        if (i + 1 >= argv.length) return { ok: false, error: '--target 缺少取值' }
        if (target !== null) return { ok: false, error: '--target 重复指定' }
        target = argv[i + 1]
        i++
      } else if (arg.startsWith('--target=')) {
        if (target !== null) return { ok: false, error: '--target 重复指定' }
        target = arg.slice('--target='.length)
      } else {
        return { ok: false, error: `未知参数：${arg}` }
      }
    }
    if (target === null) return { ok: false, error: 'build 必须指定 --target frontend 或 --target site' }
    if (target !== 'frontend' && target !== 'site') {
      return { ok: false, error: `--target 取值非法：${target}（仅允许 frontend / site）` }
    }
    return { ok: true, command: 'build', target }
  }
  return { ok: false, error: `未知子命令：${command}` }
}

function writeLine(writer, line) {
  writer.write(line + '\n')
}

export function formatDiagnostic(d) {
  return `${d.file}:${d.line}: ${d.rule}: ${d.message}`
}

/**
 * 运行 CLI（供入口与测试调用）。
 * @param {string[]} argv
 * @param {{root?:string, stdout?:{write:(s:string)=>void}, stderr?:{write:(s:string)=>void}}} options
 * @returns {number} 退出码
 */
export function runCli(argv, options = {}) {
  const stdout = options.stdout ?? process.stdout
  const stderr = options.stderr ?? process.stderr
  const root = options.root ?? resolveRepoRoot()
  const parsed = parseArgs(argv)
  if (!parsed.ok) {
    writeLine(stderr, `help: ${parsed.error}`)
    writeLine(stderr, USAGE)
    return 2
  }
  let result
  try {
    result = parsed.command === 'build' ? runBuild(root, parsed.target) : runVerify(root)
  } catch (err) {
    writeLine(stderr, `${path.relative(root, process.cwd()) || '.'}:1: internal-error: ${err.message}`)
    return 1
  }
  if (!result.ok) {
    for (const d of result.diagnostics) writeLine(stderr, formatDiagnostic(d))
    writeLine(stderr, `help: ${parsed.command} 失败（${result.diagnostics.length} 项校验未通过）`)
    return 1
  }
  if (parsed.command === 'build') {
    const s = result.summary
    writeLine(
      stdout,
      `help: build ${s.target} ok (${s.docs} docs, ${s.errors} error codes${s.target === 'site' ? `, ${s.releases} releases` : ''}) -> ${s.outDir}/`
    )
  } else {
    const s = result.summary
    writeLine(stdout, `help: verify ok (${s.docs} docs, ${s.errors} error codes, ${s.releases} releases)`)
  }
  return 0
}

const isEntrypoint = process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href
if (isEntrypoint) {
  process.exitCode = runCli(process.argv.slice(2))
}
