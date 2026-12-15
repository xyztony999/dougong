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
  it('品牌行 + 三卡齐全；项目卡给四个外链与技术栈行', () => {
    const t = templateOf(aboutSource)
    for (const s of ['斗拱 Dougong', '嵌入你的服务器，而不是重装它', '版本信息', '运行环境', '项目', 'Go 版本', '操作系统', '架构', '已运行',
                     '开源地址', '问题反馈', '版本历史', '参与贡献', 'GPL-3.0', '技术栈']) {
      expect(t).toContain(s)
    }
    expect(aboutSource).toContain('target="_blank"')
    expect(aboutSource).toContain('/releases')
    expect(aboutSource).toContain('CONTRIBUTING.md')
    expect(aboutSource).toContain('formatUptime')
    // 版本列居中：容器限宽且水平居中
    expect(aboutSource).toContain('max-width: 880px')
    expect(aboutSource).toContain('margin: 0 auto')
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

  it('加载图标接管：SMIL 摘除 + 固定缺口；再插入的动画节点也会摘掉；减少动效下容器旋转保留', () => {
    expect(appSource).toContain('takeOverLoadingIcon')
    expect(appSource).toContain('absorbLoadingNode')
    expect(appSource).toContain("querySelectorAll('animate, animateTransform')")
    expect(appSource).toContain("node.localName === 'animate'")
    expect(appSource).toContain('ownerSVGElement')
    expect(appSource).toContain('strokeDasharray')
    expect(appSource).toContain('setAttribute(\'stroke-dashoffset\', \'0\')')
    expect(appSource).toContain('.n-base-loading__container')
    expect(appSource).toContain('animation: rotator 3s linear infinite both !important')
    // n-spin--rotate 是已删除的死规则（naive 2.45 默认图标不带该类，且 SMIL 不受 CSS 影响）
    expect(appSource).not.toContain('.n-spin--rotate')
  })
})
