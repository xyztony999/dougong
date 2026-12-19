/**
 * v0.7 service-mgmt 服务日志入口可达性测试（源码断言，account-auth b5-entry.test.ts 先例）——
 * 逐环断言「触发 → 处理函数 → 前端 API 函数 → 接口地址」在代码里真实连通：
 *
 *   ① api 层：unitLogs = GET /services/unit/logs（GET 无 CSRF；query name/lines/afterCursor）
 *   ② 类型层：list/detail +canViewLogs（v1.2 D-12 服务端权威，前端不内置名称前缀）
 *   ③ Drawer 两页签：切到「日志」页签才发起首次请求；canViewLogs=false 单区块形态 + 灰字说明
 *   ④ 日志页签控件条：档位（LOG_TAIL_OPTIONS）/ 实时跟随开关 / 重新加载——均查看类无确认框
 *   ⑤ 日志区：行 key=cursor、截断分隔行、空态、跟随中标记、自动滚动/回到底部
 *   ⑥ 错误分流：SVC_009 服务端原因 / 连接中断 / AUTH_008 权限提示 / SVC_003 空态
 *   ⑦ 只读角色现状：操作列整列不渲染（authStore.isAdmin 守卫），名称列链接两角色通用
 *   ⑧ 文案卫生：用户可见文案不出现「journalctl」「游标」等内部术语与错误码
 *
 * 轮询启停与游标传递的行为级覆盖在 stores/__tests__/service.test.ts（本文件不重复）。
 */
import { describe, expect, it } from 'vitest'
import drawerSource from '../components/UnitDetailDrawer.vue?raw'
import propsBlockSource from '../components/UnitPropsBlock.vue?raw'
import indexSource from '../index.vue?raw'
import actionErrorSource from '../actionError.ts?raw'
import apiSource from '@/api/service.ts?raw'
import typesSource from '@/types/service.ts?raw'
import storeSource from '@/stores/service.ts?raw'

/** 取源码中某函数体（从 export function 起，到下一个顶层 export function / 结尾） */
function bodyOf(src: string, name: string): string {
  const start = src.indexOf(`export function ${name}(`)
  expect(start, `缺少函数 ${name}`).toBeGreaterThanOrEqual(0)
  const next = src.slice(start + 1).search(/\nexport (async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

/** Drawer 模板段（用户可见文案与控件所在）；剥除 HTML 注释（模板内注释不属用户面） */
const drawerTemplate = drawerSource
  .slice(drawerSource.indexOf('<template>'))
  .replace(/<!--[\s\S]*?-->/g, '')

describe('① api 层：unitLogs（GET /services/unit/logs，无 CSRF）', () => {
  it('路径与 query：name 必带、lines/afterCursor 可选；无 POST 通道', () => {
    expect(apiSource).toContain("'/services/unit/logs'")
    expect(apiSource).toContain('query: { name, lines: opts.lines, afterCursor: opts.afterCursor }')
    const fn = bodyOf(apiSource, 'unitLogs')
    expect(fn).not.toContain("method: 'POST'")
  })

  it('头注释 S7：8 Action 与 api-service-mgmt.md 8 接口一一对应', () => {
    expect(apiSource).toContain('8 Action')
  })
})

describe('② 类型层：canViewLogs 与日志契约（v1.2 D-12）', () => {
  it('ServiceUnitItem/Detail +canViewLogs: boolean（服务端权威布尔，列表与属性同源）', () => {
    expect(typesSource).toMatch(/canViewLogs: boolean/)
  })

  it('前端不内置名称前缀判断：全仓 service 模块源码无 dougong-app- 字样（判定只在服务端）', () => {
    expect(typesSource).not.toContain('dougong-app-')
    expect(storeSource).not.toContain('dougong-app-')
    expect(drawerSource).not.toContain('dougong-app-')
  })

  it('LOG_TAIL_OPTIONS 档位与 nextAfterCursor 省略规则在 types/service.ts 落地', () => {
    expect(typesSource).toContain('LOG_TAIL_OPTIONS = [200, 500, 1000]')
    expect(typesSource).toContain('export function nextAfterCursor')
  })
})

describe('③ Drawer 两页签与条件负空间（v1.2 用户裁决 1）', () => {
  it('抽屉加宽至 760px（PageSpec 第 6 节）', () => {
    expect(drawerSource).toContain(':width="760"')
  })

  it('「属性 / 日志」两页签；页签条仅 canViewLogs=true 渲染（不置灰占位）', () => {
    expect(drawerSource).toContain('v-model:value="activeTab"')
    expect(drawerSource).toContain('<n-tabs v-if="canViewLogs"')
    expect(drawerSource).toContain('name="logs"')
  })

  it('切到「日志」页签才请求（store.onLogTabOpened）；切回「属性」即停跟随（停止条件）', () => {
    expect(drawerSource).toContain("if (tab === 'logs') {")
    expect(drawerSource).toContain('store.onLogTabOpened()')
    expect(drawerSource).toContain('store.stopLogFollow()')
  })

  it('canViewLogs=false：单区块属性形态 + 灰字说明「应用的运行日志仅管理员可查看」', () => {
    expect(drawerSource).toContain('<template v-else>')
    expect(drawerSource).toContain('<unit-props-block :detail="detail" />')
    expect(drawerSource).toContain('应用的运行日志仅管理员可查看')
  })

  it('detail 刷新后 canViewLogs 变 false：收回单区块并停止跟随', () => {
    expect(drawerSource).toMatch(/watch\(canViewLogs[\s\S]{0,120}store\.stopLogFollow\(\)/)
  })

  it('unitLogs 在组件层零直调（唯一出口在 store；数据经 logRows/logError 呈现）', () => {
    expect(drawerSource).not.toContain('unitLogs')
  })

  it('属性区块（6.0 既有内容）抽为 UnitPropsBlock，两形态共用同一字段定义', () => {
    expect(propsBlockSource).toContain(":label=\"t('名称')\"")
    expect(propsBlockSource).toContain(":label=\"t('加载状态')\"")
    expect(propsBlockSource).toContain('dictItem(SERVICE_ENABLED_STATE, props.detail.enabledState)')
  })
})

describe('④ 控件条：档位 / 实时跟随 / 重新加载（均查看类，无确认类按钮）', () => {
  it('行数档位下拉取 LOG_TAIL_OPTIONS（200/500/1000）；变更走 store.setLogLines', () => {
    expect(drawerSource).toContain('const lineOptions = computed')
    expect(drawerSource).toContain('LOG_TAIL_OPTIONS.map')
    expect(drawerSource).toContain('store.setLogLines')
  })

  it('实时跟随开关：:value 受控 + setLogFollowing；跟随中蓝点标记随 store.logFollowing 显隐', () => {
    expect(drawerSource).toContain(':value="store.logFollowing"')
    expect(drawerSource).toContain('@update:value="store.setLogFollowing"')
    expect(drawerSource).toContain('跟随中')
    expect(drawerSource).toContain('follow-dot')
  })

  it('重新加载按钮 → store.reloadLogs()（读取失败后的恢复入口）', () => {
    expect(drawerTemplate).toContain('store.reloadLogs()')
  })

  it('1000 行档位提示单次响应较大（实现约定 ④：约 4 MiB；仅高档位显示）', () => {
    expect(drawerTemplate).toMatch(/v-if="store\.logLines === 1000"[^>]*>\s*\{\{ t\('单次返回的内容较大'\) \}\}/)
    expect(drawerTemplate).toContain('单次返回的内容较大')
  })

  it('页签内无确认类按钮（档位/开关/重载均为查看类，点击即生效）', () => {
    expect(drawerSource).not.toMatch(/n-popconfirm/i)
    expect(drawerSource).not.toMatch(/NPopconfirm/)
  })
})

describe('⑤ 日志区：行 key=cursor、分隔行、空态、自动滚动', () => {
  it('行渲染 key 用 row.key（=entries[].cursor，实现约定 ⑤）；读取位置标识本身不展示', () => {
    expect(drawerSource).toContain(':key="row.key"')
    expect(drawerSource).not.toContain('nextCursor') // 游标不进模板（FR-10 ①）
  })

  it('正文纯文本插值渲染（自动转义，不当作 HTML 解析）；等宽长行横向滚动', () => {
    expect(drawerSource).toContain('{{ row.message }}')
    expect(drawerSource).toContain('white-space: pre')
    expect(drawerSource).toContain('var(--dg-font-mono)') // 等宽字体走主题令牌
  })

  it('截断分隔行「中间部分日志未显示」（api D-11 truncated）', () => {
    expect(drawerSource).toContain('中间部分日志未显示')
    expect(drawerSource).toMatch(/row\.kind === 'gap'/)
  })

  it('空态「该服务暂无日志」；时间列本地时区 + 悬浮完整时间', () => {
    expect(drawerSource).toContain('该服务暂无日志')
    expect(drawerSource).toContain('formatTime(row.ts)')
    expect(drawerSource).toContain(':title="formatDateTime(row.ts)"')
  })

  it('自动滚动：跟随开启且位于底部才滚；「回到底部」悬浮按钮恢复', () => {
    expect(drawerSource).toContain('if (store.logFollowing && atBottom.value)')
    expect(drawerSource).toContain('scrollLogToBottom')
    expect(drawerSource).toContain('回到底部')
    expect(drawerSource).toContain('- el.clientHeight < 24') // 距底 < 24px 判定
  })
})

describe('⑥ 错误分流（store 落地，页签内呈现）', () => {
  it('routeLogError 四分支在 actionError/store 侧接线（行为级覆盖见 store 测试）', () => {
    expect(actionErrorSource).not.toContain('routeLogError') // 分流决策在 store（ApiError 依赖不入 types）
    expect(storeSource).toContain('export function routeLogError')
    expect(storeSource).toContain("e.is('SVC_009')")
    expect(storeSource).toContain("e.is('SVC_003')")
    expect(storeSource).toContain("e.is('AUTH_008')")
  })

  it('页签内提示：SVC_009 + 服务端原因 / 连接中断 / 权限不足 / 服务已不存在（无错误码字样）', () => {
    expect(drawerTemplate).toContain('无法读取该服务的日志')
    expect(drawerTemplate).toContain('store.logErrorReason')
    expect(drawerTemplate).toContain('连接中断')
    expect(drawerTemplate).toContain('权限不足：应用的运行日志仅管理员可查看')
    expect(drawerTemplate).toContain('该服务已不存在')
    // 错误码不出用户面（模板段无码字样；script 注释不受限）
    expect(drawerTemplate).not.toContain('SVC_')
    expect(drawerTemplate).not.toContain('AUTH_')
  })

  it('停止条件配对清理：页面卸载 resetView → resetLogContent（onUnmounted 已有接线）', () => {
    expect(storeSource).toMatch(/function resetView\(\): void \{[\s\S]{0,200}resetLogContent\(\)/)
    expect(indexSource).toContain('store.resetView()')
    expect(indexSource).toMatch(/onUnmounted\(/)
  })

  it('跟随轮询间隔常量 2000 集中管理（api D-11 约 2s）', () => {
    expect(storeSource).toContain('export const LOG_FOLLOW_INTERVAL = 2000')
  })
})

describe('⑦ 只读角色现状核对：操作列整列不渲染（保持既有实现）', () => {
  it('操作列仅 authStore.isAdmin 渲染（负空间：整列不存在，非置灰）', () => {
    const pushIdx = indexSource.indexOf('base.push({')
    const adminGuard = indexSource.indexOf('if (authStore.isAdmin) {')
    expect(adminGuard).toBeGreaterThan(0)
    expect(pushIdx).toBeGreaterThan(adminGuard) // 操作列 push 在 admin 守卫之内
    expect(indexSource).toContain("title: t('操作')")
  })

  it('名称列链接为两角色通用详情入口（readonly 无操作列时唯一入口）', () => {
    const nameCol = indexSource.slice(indexSource.indexOf("title: t('名称')"), indexSource.indexOf("title: t('类型')"))
    expect(nameCol).toContain('store.openDrawer(row.name)')
    expect(indexSource).toContain('authStore.isAdmin ? 970 : 750') // readonly 无 fixed:right 操作列
  })
})

describe('⑧ 文案卫生（ER-04：用户可见文案说人话）', () => {
  it('用户可见文案不出现内部术语（journalctl / systemd 单元 / 游标 / 名称前缀）', () => {
    expect(drawerTemplate).not.toContain('journalctl')
    expect(drawerTemplate).not.toContain('游标')
    expect(drawerTemplate).not.toContain('单元')
    expect(drawerTemplate).not.toContain('dougong-app-')
  })

  it('抽屉内按钮文字均为动词短语，无感叹号与 emoji', () => {
    for (const text of ['重新加载', '重试', '关闭', '回到底部']) {
      expect(drawerTemplate).toContain(text)
    }
    expect(drawerTemplate).not.toMatch(/！/)
  })
})
