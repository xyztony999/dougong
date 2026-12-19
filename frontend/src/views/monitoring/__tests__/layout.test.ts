/**
 * 监控概览 v1.3（三栏拆卡 + 概览自定义）源码断言：沿本项目源码断言先例——
 * 逐环断言「触发 → 弹层 → Action → 端点」在代码里真实连通，并跨层读后端路由：
 *
 *   ① 接口对齐：布局 GET/POST 的路径与 CsrfGuard ↔ 后端 routes 注册
 *   ② 类型层：布局契约与卡片/模块注册表（id 与服务端白名单同源同值）
 *   ③ 三栏拆卡：SnapshotCard → ComputeCard/StorageNetworkCard，网卡明细随迁
 *   ④ 自定义弹层：拖拽 + 上移/下移 + 显隐开关 + 模块入口开关
 *   ⑤ 应用：页头「自定义」入口、按布局渲染（隐藏卡不出现）、ResourceBar 过滤
 *   ⑥ TOP 进程：条数选择 10/25/50（快照同源切片，不新增请求）+ TopN 50 跨层
 */
import { readFileSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import apiSource from '@/api/monitoring.ts?raw'
import storeSource from '@/stores/monitoring.ts?raw'
import typesSource from '@/types/monitoring.ts?raw'
import indexSource from '../index.vue?raw'
import computeSource from '../components/ComputeCard.vue?raw'
import storageSource from '../components/StorageNetworkCard.vue?raw'
import processesSource from '../components/ProcessesCard.vue?raw'
import customizerSource from '../components/LayoutCustomizer.vue?raw'
import resourceSource from '../components/ResourceBar.vue?raw'

/** 后端源码（跨层断言：路由注册与白名单的事实源） */
const BACKEND = path.resolve(__dirname, '../../../../../backend/internal')
const backendRoutes = readFileSync(path.join(BACKEND, 'api/monitoring/routes.go'), 'utf8')
const backendLayout = readFileSync(path.join(BACKEND, 'service/monitoring/layout.go'), 'utf8')

describe('监控概览 v1.3：三栏拆卡 + 概览自定义', () => {
  it('① 接口对齐：布局 GET/POST ↔ 后端路由注册（POST 走 CsrfGuard）', () => {
    expect(apiSource).toContain("request<MonitorLayoutData>('/monitoring/layout')")
    expect(apiSource).toContain("method: 'POST', body: data")
    expect(backendRoutes).toContain(`sess.GET("/layout", m.h.GetLayout)`)
    expect(backendRoutes).toContain(`write := sess.Group("", middleware.CsrfGuard())`)
    expect(backendRoutes).toContain(`write.POST("/layout", m.h.PutLayout)`)
  })

  it('② 类型层：卡片/模块注册表与服务端白名单同源同值', () => {
    expect(typesSource).toContain("id: 'compute'")
    expect(typesSource).toContain("id: 'storage'")
    expect(typesSource).toContain("id: 'system'")
    expect(typesSource).toContain("id: 'processes'")
    expect(typesSource).toContain("id: 'sites'")
    expect(typesSource).toContain("id: 'envs'")
    expect(backendLayout).toContain('"compute", "storage", "system", "processes"')
    expect(backendLayout).toContain('"sites", "databases", "containers", "apps", "envs"')
    expect(backendLayout).toContain('LayoutValueMaxBytes = 16 * 1024')
  })

  it('③ 三栏拆卡：算力/存储与网络两张卡就位，网卡明细随迁 StorageNetworkCard', () => {
    expect(computeSource).toContain(":title=\"t('算力')\"")
    expect(computeSource).toContain('CPU')
    expect(computeSource).toContain('内存')
    expect(computeSource).toContain('负载')
    expect(storageSource).toContain(":title=\"t('存储与网络')\"")
    expect(storageSource).toContain('磁盘容量')
    expect(storageSource).toContain('网卡明细')
    // 网卡明细的三态降级与 rowKey 随卡迁移（原 SnapshotCard 断言保持语义）
    expect(storageSource).toContain("v-if=\"nicList.kind === 'items'\"")
    expect(storageSource).toContain(':row-key="nicRowKey"')
    expect(storageSource).toContain('默认只列物理网卡；回环、容器与网桥等虚拟接口不计入')
  })

  it('④ 自定义弹层：拖拽 + 上移/下移 + 显隐开关 + 模块入口开关 + 提交走 store', () => {
    expect(customizerSource).toContain('draggable="true"')
    expect(customizerSource).toContain('@dragstart="onDragStart(i, $event)"')
    expect(customizerSource).toContain('@drop="onDrop(i)"')
    expect(customizerSource).toContain(":aria-label=\"t('上移')\"")
    expect(customizerSource).toContain(":aria-label=\"t('下移')\"")
    expect(customizerSource).toContain('store.applyLayout')
    expect(customizerSource).toContain('统计条模块入口')
    expect(customizerSource).toContain('width: 480px')
    expect(customizerSource).not.toContain('变更即时生效并自动保存')
    expect(customizerSource).toContain('添加说明卡')
    expect(customizerSource).toContain('添加快捷入口')
    expect(indexSource).toContain('NoteCard')
    expect(indexSource).toContain('ShortcutCard')
    for (const target of ['/monitoring/history', '/sites', '/cron/backup', '/audit-logs']) {
      expect(typesSource).toContain(`target: '${target}'`)
      expect(backendLayout).toContain(`"${target}"`)
    }
  })

  it('⑤ 应用：页头自定义入口、按布局渲染、ResourceBar 过滤、store 防抖保存', () => {
    expect(indexSource).toContain('@click="customizing = true"')
    expect(indexSource).toContain('store.loadLayout()')
    expect(indexSource).toContain(':hidden-modules="hiddenModules"')
    expect(indexSource).toContain('v-for="card in visibleCards"')
    expect(resourceSource).toContain('v-for="c in visibleCells"')
    expect(resourceSource).toContain('hiddenModules?: Set<string>')
    expect(storeSource).toContain('layoutSaveTimer')
    expect(storeSource).toContain('saveMonitorLayout(next)')
  })

  it('⑥ TOP 进程：条数选择 10/25/50（切片不新增请求）+ TopN 50 跨层同值', () => {
    expect(processesSource).toContain("'10 行'")
    expect(processesSource).toContain("'25 行'")
    expect(processesSource).toContain("'50 行'")
    expect(processesSource).toContain('.slice(0, rowCount.value)')
    expect(apiSource).not.toContain('/monitoring/processes/top?')
    const backendConsts = readFileSync(
      path.join(BACKEND, 'service/monitoring/consts.go'),
      'utf8'
    )
    expect(backendConsts).toContain('TopN = 50')
  })
})
