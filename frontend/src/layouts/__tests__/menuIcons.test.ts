/**
 * 侧栏图标订正（控制室视觉轮规格 §5，2026-12-09）——源码断言。
 *
 * 用户第 3 点意见：「服务管理」误用数据库图标。订正口径：
 *   - services/server → PowerOutline（启停/自启是该页主动作；原 ServerOutline 是
 *     椭圆堆叠鼓形，被误读为数据库）；
 *   - database → ServerOutline（鼓形=数据库的正宗字形；原 DiscOutline 光盘语义不符）；
 *   - 其余映射与 AppsOutline 兜底不动。
 */
import { describe, expect, it } from 'vitest'
import layoutSource from '../MainLayout.vue?raw'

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
