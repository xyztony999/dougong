/**
 * v0.7 db-tools 同步状态区块可达性测试（源码断言，panel-core sessionActions.test.ts 先例）——
 * 工具卡片「待同步」标记逐环断言「渲染层 → 纯函数 → 数据字段」在代码里真实连通：
 *
 *   工具卡片 tool-row → syncStateTags(item)（types/dbtool.ts 纯函数）→
 *   tool/list DbToolItem.entryPathStale / landingLoaded / credentialStale（api v1.7/v1.9 additive）
 *   → 后端 dbtools dto.go 的 json 标签 / /dbtool/tool/list 路由注册（跨层断言，R4 报告
 *   预留位——后端已落齐，收尾轮补入；写法沿 restructure-entry.test.ts 先例）
 *
 * 只提示不搬移：标记区不得出现任何「同步 / 迁移」按钮或写接口调用（同步在打开工具时
 * 由后端完成，无对应 Action——api D-27/D-28）；两角色同等只读呈现（标记区在操作区之外）。
 */
import { readFileSync, readdirSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import paneSource from '../index.vue?raw'
import dbtoolTypesSource from '@/types/dbtool.ts?raw'
import dbtoolApiSource from '@/api/dbtool.ts?raw'

const BACKEND_API = path.resolve(__dirname, '../../../../../backend/internal/api')

/** 读取后端某模块注册的全部接口地址：Prefix() + 各 .GET/.POST 路径
 *  （restructure-entry.test.ts 先例：逐文件扫描，排列顺序与空白格式不影响判定） */
function backendRoutes(moduleDir: string): Set<string> {
  const dir = path.join(BACKEND_API, moduleDir)
  const sources = readdirSync(dir)
    .filter((file) => file.endsWith('.go') && !file.endsWith('_test.go'))
    .map((file) => readFileSync(path.join(dir, file), 'utf8'))
  const prefix = sources.map((src) => /Prefix\(\) string \{ return "([^"]+)" \}/.exec(src)?.[1]).find((p) => p !== undefined)
  expect(prefix, `后端模块 ${moduleDir} 未定义路由前缀`).toBeTruthy()
  const routes = new Set<string>()
  for (const src of sources) {
    for (const m of src.matchAll(/\.(?:GET|POST)\("([^"]+)"/g)) {
      routes.add(`${prefix}${m[1]}`)
    }
  }
  return routes
}

/** 取源码中某函数体（从 function 定义起，到下一个顶层 function〔含 export 前缀〕/ 结尾） */
function bodyOf(src: string, name: string): string {
  const start = src.search(new RegExp(`(?:async )?function ${name}\\(`))
  expect(start, `缺少函数 ${name}`).toBeGreaterThanOrEqual(0)
  const rest = src.slice(start + 1)
  const next = rest.search(/\n(?:export )?(?:async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

/** 断言前端 API 函数请求的地址在后端真实注册（失败信息带函数名与端点） */
function expectApiRoute(apiRoutes: Set<string>, apiSrc: string, fnName: string): void {
  const body = bodyOf(apiSrc, fnName)
  const route = /request(?:<[^>]*>)?\(\s*[`']([^`']+)[`']/.exec(body)?.[1]
  expect(route, `前端 API 函数 ${fnName} 的请求地址未找到`).toBeTruthy()
  expect(apiRoutes.has(route as string), `前端 ${fnName} 调用 ${route}，但后端没有注册这个地址`).toBe(true)
}

describe('工具卡片同步状态标记（PageSpec admin/readonly 4.1 同步状态区块）', () => {
  it('渲染层：卡片内 syncStateTags 驱动的 NTag+NTooltip 行，长度为 0 整块不渲染', () => {
    expect(paneSource).toContain('syncStateTags')
    expect(paneSource).toMatch(/v-if="syncStateTags\(item\)\.length > 0"/)
    expect(paneSource).toMatch(/v-for="tag in syncStateTags\(item\)"/)
    expect(paneSource).toContain('type="warning"')
    // tooltip 呈现处理方法（PageSpec：NTag + NTooltip）
    expect(paneSource).toMatch(/<n-tooltip[^>]*>\s*<template #trigger>\s*<n-tag/)
  })

  it('只提示不搬移：无「同步」「迁移」按钮、无写接口调用（打开工具时由后端自动同步）', () => {
    // 模板段扫描、剔除 HTML 注释（注释可引用设计术语，非用户可见）
    const templateSource = paneSource
      .slice(paneSource.indexOf('<template>'))
      .replace(/<!--[\s\S]*?-->/g, '')
    expect(templateSource).not.toContain('迁移')
    expect(templateSource).not.toMatch(/一键同步|立即同步|同步配置|搬移/)
    expect(templateSource).not.toMatch(/from '@\/api\//)
  })

  it('纯函数：三标记判定与文案锚点（types/dbtool.ts，vitest 逻辑覆盖见 types/__tests__/dbtool.test.ts）', () => {
    expect(dbtoolTypesSource).toContain("if (item.entryPathStale === true)")
    expect(dbtoolTypesSource).toContain("if (item.landingLoaded === false)")
    expect(dbtoolTypesSource).toContain("if (item.credentialStale === true)")
    expect(dbtoolTypesSource).toContain('export function DBTOOL_ENTRY_PATH_STALE_LABEL(): string')
    expect(dbtoolTypesSource).toContain("t('访问配置待同步')")
    expect(dbtoolTypesSource).toContain('export function DBTOOL_LANDING_NOT_LOADED_LABEL(): string')
    expect(dbtoolTypesSource).toContain("t('工具配置未被 nginx 加载')")
    expect(dbtoolTypesSource).toContain('export function DBTOOL_CREDENTIAL_STALE_LABEL(): string')
    expect(dbtoolTypesSource).toContain("t('连接信息待同步')")
    // W-05 术语：新增文案不出现「凭据」
    expect(dbtoolTypesSource).not.toMatch(/待同步凭据|凭据待同步/)
  })
})

describe('后端契约（跨层断言：三字段 ↔ dbtools dto.go；端点 ↔ 后端路由）', () => {
  // 三字段名此处集中一处（与 DbToolItem / syncStateTags 的判定字段同源）
  const SYNC_STATE_FIELDS = ['entryPathStale', 'credentialStale', 'landingLoaded'] as const

  it('后端 DTO：tool/list 响应三字段的 json 标签在 dbtools dto.go 中存在（不依赖字段排列顺序）', () => {
    const dtoSrc = readFileSync(path.resolve(BACKEND_API, '../service/dbtools/dto.go'), 'utf8')
    for (const field of SYNC_STATE_FIELDS) {
      expect(dtoSrc, `后端 dbtools dto.go 缺少 json:"${field}"（tool/list 响应契约缺字段）`)
        .toContain(`json:"${field}"`)
    }
  })

  it('前端类型：DbToolItem 三字段与后端 json 标签同名（boolean | null 三态）', () => {
    for (const field of SYNC_STATE_FIELDS) {
      expect(dbtoolTypesSource, `前端 DbToolItem 缺少 ${field} 字段`)
        .toContain(`${field}: boolean | null`)
    }
  })

  it('dbtoolList ↔ 后端 /dbtool/tool/list 已注册（dbtools 路由源码逐文件扫描）', () => {
    const routes = backendRoutes('dbtools')
    expect(routes.has('/dbtool/tool/list'), '后端没有注册 /dbtool/tool/list').toBe(true)
    expectApiRoute(routes, dbtoolApiSource, 'dbtoolList')
  })
})
