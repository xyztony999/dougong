/**
 * 关于页三卡与运行环境字段（fix 轮 2026-12-10，api-panel-core v3.5 additive）。
 * 沿源码断言先例：三方同源（types ↔ 后端 VersionInfo ↔ 页面渲染）+ 减弱动效兜底
 * 豁免工作指示旋转（用户实测：系统开启「减少动态效果」时旋转圈冻在半弧）。
 */
import { readFileSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'

const FRONTEND = path.resolve(__dirname, '../../../..')
const aboutSource = readFileSync(path.join(FRONTEND, 'src/views/panel-core/about/index.vue'), 'utf8')
const appSource = readFileSync(path.join(FRONTEND, 'src/App.vue'), 'utf8')
const panelTypes = readFileSync(path.join(FRONTEND, 'src/types/panel.ts'), 'utf8')
const backendVersion = readFileSync(
  path.resolve(__dirname, '../../../../../backend/internal/service/panel/version.go'),
  'utf8'
)

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

describe('关于页：三卡布局与运行环境字段', () => {
  it('三卡齐全：版本信息 / 运行环境 / 项目；项目卡给开源地址与问题反馈', () => {
    const t = templateOf(aboutSource)
    for (const s of ['版本信息', '运行环境', '项目', 'Go 版本', '操作系统', '架构', '已运行', '开源地址', '问题反馈', 'GPL-3.0']) {
      expect(t).toContain(s)
    }
    expect(aboutSource).toContain('target="_blank"')
    expect(aboutSource).toContain('formatUptime')
  })

  it('运行环境字段三方同源：types ↔ 后端 VersionInfo ↔ 页面渲染', () => {
    for (const f of ['goVersion', 'os', 'arch', 'startedAt']) {
      expect(panelTypes).toContain(f)
      expect(backendVersion).toContain(f)
    }
    expect(aboutSource).toContain('version.goVersion')
    expect(aboutSource).toContain('version.os')
    expect(aboutSource).toContain('version.arch')
    expect(aboutSource).toContain('startedAt')
  })

  it('减弱动效兜底豁免两处工作指示旋转（n-spin 与 n-base-loading）', () => {
    expect(appSource).toContain('.n-spin--rotate')
    expect(appSource).toContain('.n-base-loading__container')
    expect(appSource).toContain('animation: spin-rotate 2s linear infinite !important')
    expect(appSource).toContain('animation: rotator 3s linear infinite both !important')
  })
})
