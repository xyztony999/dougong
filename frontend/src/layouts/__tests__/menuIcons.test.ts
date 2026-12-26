/**
 * 侧栏图标：订正断言（控制室视觉轮规格 §5，2026-12-09）+ 菜单图标唯一性规则守卫。
 *
 * 用户第 3 点意见：「服务管理」误用数据库图标。订正口径：
 *   - services/server → PowerOutline（启停/自启是该页主动作；原 ServerOutline 是
 *     椭圆堆叠鼓形，被误读为数据库）；
 *   - database → ServerOutline（鼓形=数据库的正宗字形；原 DiscOutline 光盘语义不符）；
 *   - 其余映射与 AppsOutline 兜底不动。
 *
 * 菜单图标唯一性（2026-12-26 用户规则，2026-12-26 起门禁）：
 *   - 每个菜单项必须有自己的图标：后端 `ModuleMenuRegistry` 登记的 Icon 键互不相同，
 *     且每个键在前端 MENU_ICONS 里解析到的图标组件也互不相同；
 *   - 防火墙=flame、服务器安全=shield、角色管理=key、一键部署=rocket、Kubernetes=GitNetworkOutline，
 *     不再与其它菜单项撞图标；
 *   - 规则写进 CONTRIBUTING「必须遵守的约定」；新增/调整菜单必须同步本测试。
 */
import { readdirSync, readFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import layoutSource from '../MainLayout.vue?raw'

const HERE = path.dirname(fileURLToPath(import.meta.url))
const BACKEND_CMD_DIR = path.resolve(HERE, '../../../../backend/cmd/dougong')

/** 后端菜单登记源码（backend/cmd/dougong 下全部非测试 .go；`Icon:` 字面量即菜单图标键） */
const backendSources = readdirSync(BACKEND_CMD_DIR)
  .filter((name) => name.endsWith('.go') && !name.endsWith('_test.go'))
  .map((name) => readFileSync(path.join(BACKEND_CMD_DIR, name), 'utf-8'))

/** 按登记顺序取每个 MenuItem 的 (Key, Icon)；用于唯一性 + 具体菜单项断言 */
function parseBackendMenuIcons(): Array<{ key: string; icon: string }> {
  const out: Array<{ key: string; icon: string }> = []
  for (const src of backendSources) {
    for (const m of src.matchAll(/Key:\s*"([^"]+)"[^}]*?Icon:\s*"([^"]+)"/g)) {
      out.push({ key: m[1], icon: m[2] })
    }
  }
  return out
}

/** 解析 MainLayout.vue 的 MENU_ICONS 映射：图标键 → @vicons/ionicons5 组件名 */
function parseMenuIcons(): Map<string, string> {
  const start = layoutSource.indexOf('const MENU_ICONS')
  const end = layoutSource.indexOf('function resolveIcon', start)
  const block = layoutSource.slice(start, end)
  const map = new Map<string, string>()
  for (const rawLine of block.split('\n')) {
    const line = rawLine.replace(/\/\/.*$/, '')
    const m = /^\s*(?:'([^']+)'|([A-Za-z0-9-]+)):\s*([A-Za-z0-9_]+)\s*,?\s*$/.exec(line)
    if (m) map.set(m[1] ?? m[2], m[3])
  }
  return map
}

const backendMenu = parseBackendMenuIcons()
const menuIcons = parseMenuIcons()

describe('MENU_ICONS 图标订正', () => {
  it('services / server → PowerOutline', () => {
    expect(layoutSource).toContain('services: PowerOutline')
    expect(layoutSource).toContain('server: PowerOutline')
  })

  it('database → ServerOutline（DiscOutline 已移除）', () => {
    expect(layoutSource).toContain('database: ServerOutline')
    expect(layoutSource).not.toContain('DiscOutline')
  })

  it('PowerOutline 已在 @vicons/ionicons5 导入清单；未知名兜底 AppsOutline 不变', () => {
    const importBlock = layoutSource.slice(
      layoutSource.indexOf("from '@vicons/ionicons5'") > -1
        ? layoutSource.lastIndexOf('import {', layoutSource.indexOf("from '@vicons/ionicons5'"))
        : 0,
      layoutSource.indexOf("from '@vicons/ionicons5'")
    )
    expect(importBlock).toContain('PowerOutline')
    expect(importBlock).toContain('ServerOutline')
    expect(layoutSource).toContain('MENU_ICONS[name] ?? AppsOutline')
  })

  it('映射注释说明订正原因（防回改）', () => {
    expect(layoutSource).toContain('图标订正')
    expect(layoutSource).toContain('被用户误读为数据库')
  })
})

describe('菜单图标唯一性（后端登记键 + 前端解析组件双重唯一）', () => {
  it('后端每个菜单项登记的 icon 键互不相同', () => {
    expect(backendMenu.length).toBeGreaterThanOrEqual(25)
    const icons = backendMenu.map((item) => item.icon)
    const duplicated = icons.filter((icon, i) => icons.indexOf(icon) !== i)
    expect(duplicated).toEqual([])
  })

  it('每个后端 icon 键都有前端映射，且解析出的图标组件互不相同', () => {
    const missing = backendMenu.map((item) => item.icon).filter((icon) => !menuIcons.has(icon))
    expect(missing).toEqual([])
    const resolved = backendMenu.map((item) => menuIcons.get(item.icon)!)
    const duplicated = resolved.filter((name, i) => resolved.indexOf(name) !== i)
    expect(duplicated).toEqual([])
  })

  it('防火墙与服务器安全图标已区分：firewall=flame / security=shield', () => {
    const byKey = new Map(backendMenu.map((item) => [item.key, item.icon]))
    expect(byKey.get('firewall')).toBe('flame')
    expect(byKey.get('security')).toBe('shield')
    expect(menuIcons.get('flame')).toBe('FlameOutline')
    expect(menuIcons.get('shield')).toBe('ShieldCheckmarkOutline')
  })

  it('其余撞图标菜单已区分：roles=key / quick-deploy=rocket / k8s=GitNetworkOutline', () => {
    const byKey = new Map(backendMenu.map((item) => [item.key, item.icon]))
    expect(byKey.get('roles')).toBe('key')
    expect(byKey.get('quick-deploy')).toBe('rocket')
    expect(byKey.get('k8s')).toBe('k8s')
    expect(menuIcons.get('key')).toBe('KeyOutline')
    expect(menuIcons.get('rocket')).toBe('RocketOutline')
    expect(menuIcons.get('k8s')).toBe('GitNetworkOutline')
  })

  it('被前端映射消费的图标组件都在 @vicons/ionicons5 导入清单里', () => {
    const end = layoutSource.indexOf("from '@vicons/ionicons5'")
    const importBlock = layoutSource.slice(layoutSource.lastIndexOf('import {', end), end)
    const used = new Set(backendMenu.map((item) => menuIcons.get(item.icon)!))
    const notImported = [...used].filter((name) => !importBlock.includes(name))
    expect(notImported).toEqual([])
  })
})
