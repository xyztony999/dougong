/**
 * 容器内终端入口与窗口测试（PageSpec docker-mgmt admin v1.3 4.2/5.9 + terminal PageSpec 4.5，
 * v0.7 R8）：
 * ①入口链路（触发 → 弹窗 → Action → 接口）源码断言——「终端」按钮（仅 admin ∧ state==='running'，
 * 不依据 supportedActions，api D-21）→ openContainerTerminal → terminalTarget → 窗口 v-model；
 * ②同页只开一个终端窗口（单实例 + 换目标旧会话先行关闭）；③预检 → WS 注入链路
 * （containerTerminalCheck → createSession endpoint=/docker/container/terminal-connect）；
 * ④预检失败分流七码与握手失败窗口保留；⑤target_gone 自动重拉清单 + 细分文案 + 仅「关闭」；
 * ⑥关闭/卸载与 WS 清理配对（唯一关闭路径 + onUnmounted removeTab）。
 * 挂载级组件测试沿全仓先例不引入（无 @vue/test-utils），以源码断言 + store 行为断言承载。
 */
import { readFileSync, readdirSync } from 'node:fs'
import path from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import viewSource from '../index.vue?raw'
import modalSource from '../components/ContainerTerminalModal.vue?raw'
import sessionPaneSource from '@/views/terminal/components/SessionPane.vue?raw'
import dockerApiSource from '@/api/docker.ts?raw'
import dockerTypesSource from '@/types/docker.ts?raw'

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

describe('容器 Tab 操作列「终端」入口（4.2 v1.3）', () => {
  /** renderContainerActions 函数体（终端入口与六动作按钮的所在区域） */
  const actionsBody = viewSource.slice(
    viewSource.indexOf('function renderContainerActions'),
    viewSource.indexOf('const containerColumns')
  )

  it('按钮居首且仅 running 渲染——不依据 supportedActions（api D-21）', () => {
    // state==='running' 条件在终端按钮渲染处（supportedActions 循环之外）
    expect(actionsBody).toMatch(/if \(row\.state === 'running'\) \{[\s\S]*?buttons\.push\(/)
    expect(actionsBody).toContain('openContainerTerminal(row)')
    // 终端先于六动作按钮（「终端」居首，PageSpec 5.9）
    const terminalIdx = actionsBody.indexOf("'终端'")
    const actionDefsIdx = actionsBody.indexOf('const actionDefs')
    expect(terminalIdx).toBeGreaterThan(-1)
    expect(terminalIdx).toBeLessThan(actionDefsIdx)
    // 按钮只负责打开窗口，不绑定任何执行动作（非确认类；无 Popconfirm）
    const entry = actionsBody.slice(actionsBody.indexOf('if (row.state'), actionDefsIdx)
    expect(entry).not.toContain('NPopconfirm')
    expect(entry).toContain('onClick: () => openContainerTerminal(row)')
  })

  it('操作列宽 300→340（运行中容器最多五按钮）', () => {
    expect(viewSource).toMatch(/key: 'actions',\s*\n\s*width: 340/)
  })

  it('同页只开一个终端窗口：单一 terminalTarget 状态 + 页面卸载自动关闭', () => {
    expect(viewSource).toMatch(/const terminalTarget = ref<\{ containerId: string; name: string \} \| null>\(null\)/)
    // 卸载清目标（WS 清理在组件 onUnmounted 配对收口）
    expect(viewSource).toMatch(/onUnmounted\(\(\) => \{[\s\S]*?terminalTarget\.value = null/)
    // 模板中终端窗口组件恰好一个实例
    const matches = viewSource.match(/<container-terminal-modal/g) ?? []
    expect(matches).toHaveLength(1)
    expect(viewSource).toMatch(/<container-terminal-modal\s+v-if="authStore\.isAdmin"\s+v-model:show="terminalShow"/)
  })

  it('readonly 负空间：无「终端」入口（按钮在 admin 专属操作列内，整列不渲染）', () => {
    // 操作列本身 admin 专属（既有断言口径）：终端按钮位于 renderContainerActions（仅 admin 列渲染）
    const col = viewSource.slice(viewSource.indexOf("title: t('操作')"), viewSource.indexOf("title: t('操作')") + 400)
    expect(col).toContain('authStore.isAdmin')
  })
})

describe('容器终端窗口（5.9）：预检 → 连接 → 会话反馈', () => {
  it('打开即预检 containerTerminalCheck（GET /docker/container/terminal-check）', () => {
    expect(modalSource).toContain('containerTerminalCheck(props.containerId)')
    expect(modalSource).toMatch(/phase\.value = 'checking'/)
    expect(modalSource).toContain('正在检查容器状态…')
  })

  it('预检通过 → createSession endpoint 注入容器终端地址与标题（terminal PageSpec 4.5）', () => {
    expect(modalSource).toContain("store.createSession('container_exec', ''")
    expect(modalSource).toContain('wsPath: DOCKER_CONTAINER_TERMINAL_WS_PATH')
    expect(modalSource).toContain('query: { containerId: props.containerId }')
    expect(modalSource).toContain('容器终端 · ')
  })

  it('预检失败分流七码齐全（DK_003/004/033/034/TERM_001/TERM_006/DK_002）', () => {
    for (const code of ['DK_002', 'DK_003', 'DK_004', 'DK_033', 'DK_034', 'TERM_001', 'TERM_006']) {
      expect(modalSource, `预检失败分流缺少 ${code}`).toMatch(new RegExp(`e\\.is\\('${code}'\\)`))
    }
    // DK_003/DK_004 关窗并重拉容器清单；DK_002 跳引导态
    expect(modalSource).toContain('只有运行中的容器才能打开终端')
    const dk3 = modalSource.slice(modalSource.indexOf("e.is('DK_003')"), modalSource.indexOf("e.is('DK_033')"))
    expect(dk3).toContain('loadContainers')
    expect(dk3).toContain('closeWindow()')
    const dk2 = modalSource.slice(modalSource.indexOf("e.is('DK_002')"), modalSource.indexOf("e.is('DK_003')"))
    expect(dk2).toContain('markDaemonUnavailable')
  })

  it('握手失败窗口保留：NAlert +「重新连接」（访问频次超限同落本分流）；登录失效跳登录', () => {
    expect(modalSource).toContain('store.handshakeFailure')
    expect(modalSource).toContain('terminalErrorText(failure.code, failure.data)')
    expect(modalSource).toMatch(/phase\.value = 'failed'/)
    expect(modalSource).toMatch(/AUTH_001' \|\| failure\.code === 'AUTH_002'/)
    expect(modalSource).toContain("router.replace('/login')")
  })

  it('会话经 terminalStore 挂载 SessionPane（window 形态，空闲预告/粘贴确认随会话逻辑层生效）', () => {
    expect(modalSource).toContain('variant="window"')
    expect(modalSource).toContain(':idle-remaining="idleRemaining"')
    // window 形态下面板内不渲染标签级断开反馈（由窗口按 5.9 编排）
    expect(sessionPaneSource).toMatch(/variant\?: 'page' \| 'window'/)
    expect(sessionPaneSource).toMatch(/v-if="isPage && endInfo !== null"/)
  })

  it('状态条呈现 shell / 容器默认用户 / 会话前 8 位 / 限额 + 并发提示', () => {
    expect(modalSource).toContain('以容器默认用户')
    expect(modalSource).toContain('sessionId.slice(0, 8)')
    expect(modalSource).toContain('空闲上限')
    expect(modalSource).toContain('你当前已打开')
    expect(modalSource).toContain('含主机终端')
  })
})

describe('断开反馈（5.9 文案表 + target_gone 细分）', () => {
  it('target_gone 自动重拉容器清单并按实况细分（拉取失败保留通用文案）；页面清单同步刷新', () => {
    expect(modalSource).toMatch(/info\.reason === 'target_gone'/)
    expect(modalSource).toMatch(/await containerList\(\)/)
    expect(modalSource).toContain('targetGoneCloseText(items, props.containerId)')
    expect(modalSource).toContain('void dockerStore.loadContainers()')
  })

  it('按钮映射：target_gone 仅「关闭」；其余原因「重新连接」；panel_session_invalid「重新登录」', () => {
    const showReconnect = modalSource.slice(
      modalSource.indexOf('const showReconnect'),
      modalSource.indexOf('const isPanelSessionInvalid')
    )
    expect(showReconnect).toContain("info.reason !== 'target_gone'")
    expect(showReconnect).toContain("info.reason !== 'panel_session_invalid'")
    expect(modalSource).toContain('重新登录')
  })

  it('断开文案取自容器窗口专用文案表（不解析服务端内部原因）', () => {
    expect(modalSource).toContain('DOCKER_TERMINAL_CLOSE_TEXT')
  })
})

describe('关闭/卸载与 WS 清理配对（第 8 节第 20 行）', () => {
  it('唯一关闭路径：底部「关闭」（mask/Esc/标题 X 均不可关）→ removeTab → 关窗', () => {
    expect(modalSource).toMatch(/:mask-closable="false"/)
    expect(modalSource).toMatch(/:closable="false"/)
    expect(modalSource).toMatch(/:close-on-esc="false"/)
    const closeFn = modalSource.slice(modalSource.indexOf('function closeWindow'), modalSource.indexOf('onUnmounted(() =>'))
    expect(closeFn).toContain('store.removeTab(tabId.value)')
    expect(closeFn).toContain('show.value = false')
    // 模板底部恰好一个「关闭」按钮调用 closeWindow
    expect(modalSource).toMatch(/<n-button @click="closeWindow">\{\{ t\('关闭'\) \}\}<\/n-button>/)
  })

  it('组件卸载兜底收口（含页面离开）：removeTab 无残留会话', () => {
    const unmounted = modalSource.slice(modalSource.indexOf('onUnmounted(() =>'))
    expect(unmounted).toContain('store.removeTab(tabId.value)')
    expect(unmounted).toContain('clearInterval(idleTimer)')
  })

  it('换目标竞态守卫：序号失效的预检/会话一律作废（同页开新的即关闭旧的）', () => {
    expect(modalSource).toContain('startSeq')
    expect(modalSource).toMatch(/if \(seq !== startSeq \|\| !show\.value\) return/)
  })
})

describe('terminalStore.createSession 返回标签句柄（容器窗口持有标签）', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  // 用例体内 resetModules 后动态 import 整个 terminal store（强制重新转译）——耗时取决于转译而非
  // 逻辑，机器繁忙时可达数秒；单独放宽超时，避免全量并行时撞 5s 默认预算
  it('endpoint 注入时返回新标签 id，标题写入 tab.title（主机流程零变化）', async () => {
    vi.resetModules()
    vi.doMock('@/api/terminal', () => {
      const fake = {
        sent: [] as unknown[],
        closed: false,
        send(frame: unknown): void {
          fake.sent.push(frame)
        },
        close(): void {
          fake.closed = true
        }
      }
      return {
        TERMINAL_HOST_WS_PATH: '/terminal/session/connect',
        hostTerminalQuery: (p: { identitySource: string; username?: string }) => ({
          identitySource: p.identitySource,
          username: p.username
        }),
        userOptions: vi.fn(),
        connectTerminalSession: vi.fn(() => fake),
        connectTerminalSocket: vi.fn(() => fake)
      }
    })
    const { useTerminalStore } = await import('@/stores/terminal')
    const { connectTerminalSocket } = await import('@/api/terminal')
    const store = useTerminalStore()
    const id = store.createSession('container_exec', '', {
      wsPath: '/docker/container/terminal-connect',
      query: { containerId: 'abc' },
      title: '容器终端 · web'
    })
    // 返回值与 tabs 中的新标签一致，且注入标题/身份
    const tab = store.tabs.find((t) => t.id === id)
    expect(tab).toBeDefined()
    expect(tab?.title).toBe('容器终端 · web')
    expect(tab?.identitySource).toBe('container_exec')
    expect(connectTerminalSocket).toHaveBeenCalledWith(
      '/docker/container/terminal-connect',
      { containerId: 'abc' },
      expect.anything()
    )
    // 主机流程（缺省 endpoint）同样返回 id
    const hostId = store.createSession('panel_run_user', '')
    expect(store.tabs.find((t) => t.id === hostId)).toBeDefined()
  }, 30000)
})

describe('后端路由注册（跨层断言，R8 报告预留：终端两端点 ↔ 后端 dockermgmt 路由）', () => {
  const routes = backendRoutes('dockermgmt')

  it('预检 GET /docker/container/terminal-check 已注册，containerTerminalCheck 调用的正是它', () => {
    expect(routes.has('/docker/container/terminal-check'), '后端没有注册 /docker/container/terminal-check').toBe(true)
    // 前端 api 层函数体里的请求地址与后端注册逐字对齐
    const body = dockerApiSource.slice(
      dockerApiSource.indexOf('export function containerTerminalCheck'),
      dockerApiSource.indexOf('export function imageList')
    )
    expect(body, '前端 containerTerminalCheck 的请求地址未找到').toContain("'/docker/container/terminal-check'")
  })

  it('WS GET /docker/container/terminal-connect 已注册，前端常量与之对齐', () => {
    expect(routes.has('/docker/container/terminal-connect'), '后端没有注册 /docker/container/terminal-connect').toBe(true)
    expect(dockerTypesSource).toContain(
      "DOCKER_CONTAINER_TERMINAL_WS_PATH = '/docker/container/terminal-connect'"
    )
  })
})
