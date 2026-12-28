/**
 * v0.7 panel-core 新增入口可达性测试（源码断言，site-mgmt remove-entry.test.ts 先例）——
 * 新增的用户可见动作逐环断言「触发按钮 → 确认层 → 提交函数 → 前端 API 函数 → 接口地址」
 * 在代码里真实连通，缺任一环即失败：
 *
 *   ① 会话时长保存（Card 7，PageSpec 5.1 v1.5 / api D-P23）：修改任一输入「保存」可用 →
 *      NPopconfirm「保存后需重启面板服务才生效」→ 确认才发 sessionUpdate →
 *      POST /panel/config/update-session → 成功 re-fetch configDetail
 *   ② 访问频次 Card 9（只读展示）：无任何写入口（两角色一致，prd OUT-9）
 *   ③ 页面级横幅：session.pending !== null → 「会话时长已修改，重启服务后生效」；
 *      Card 9 挂在「网络与访问」组末尾（v1.5 8→9 Card）
 *   ④ Card 2 依赖方自动同步一句（v1.5，A3）：三条成功提示均含追加句
 *
 * 确认类按钮不得自带执行（Popconfirm 触发按钮不直接调写接口）、一次点击只发一个写请求。
 */
import { readFileSync, readdirSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import settingsSource from '../index.vue?raw'
import sessionCardSource from '../components/SessionCard.vue?raw'
import rateLimitCardSource from '../components/RateLimitCard.vue?raw'
import entryPathActionsSource from '../components/entryPathActions.ts?raw'
import apiSource from '@/api/panel.ts?raw'

// 本文件在 views/panel-core/settings/__tests__ 下，比 views/<m>/__tests__ 深一层：回仓库根需 6 级
const BACKEND_API = path.resolve(__dirname, '../../../../../../backend/internal/api')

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

/** 断言前端 API 函数请求的地址在后端真实注册（失败信息带函数名与端点） */
function expectApiRoute(apiRoutes: Set<string>, apiSrc: string, fnName: string): void {
  const body = bodyOf(apiSrc, fnName)
  const route = /request(?:<[^>]*>)?\(\s*[`']([^`']+)[`']/.exec(body)?.[1]
  expect(route, `前端 API 函数 ${fnName} 的请求地址未找到`).toBeTruthy()
  expect(apiRoutes.has(route as string), `前端 ${fnName} 调用 ${route}，但后端没有注册这个地址`).toBe(true)
}

/** 取源码中某函数体（从 function 定义起，到下一个顶层 function〔含 export 前缀〕/ 结尾） */
function bodyOf(src: string, name: string): string {
  const start = src.search(new RegExp(`(?:async )?function ${name}\\(`))
  expect(start, `缺少函数 ${name}`).toBeGreaterThanOrEqual(0)
  const rest = src.slice(start + 1)
  const next = rest.search(/\n(?:export )?(?:async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

describe('① 会话时长保存链路（Card 7，api D-P23）', () => {
  it('api 层：sessionUpdate ↔ POST /panel/config/update-session（S7 v3.0 第 11 接口）', () => {
    const api = bodyOf(apiSource, 'sessionUpdate')
    expect(api).toContain("'/panel/config/update-session'")
    expect(api).toContain("method: 'POST'")
    expect(api).toContain('body: req')
  })

  it('后端路由注册（跨层断言，R4 报告预留）：POST /panel/config/update-session 已注册', () => {
    const routes = backendRoutes('panel')
    expect(routes.has('/panel/config/update-session'), '后端没有注册 /panel/config/update-session').toBe(true)
    expectApiRoute(routes, apiSource, 'sessionUpdate')
  })

  it('触发：保存按钮初始禁用（dirty + 预检通过 + 未锁定才可用）；锁定态隐藏保存按钮', () => {
    expect(sessionCardSource).toMatch(/:disabled="saveDisabled"/)
    expect(sessionCardSource).toMatch(/lockedByEnv\.value \|\| !dirty\.value \|\| !check\.value\.canSave/)
    expect(sessionCardSource).toMatch(/v-if="authStore\.isAdmin && !lockedByEnv"/)
  })

  it('确认层：NPopconfirm 只做说明与确认，触发按钮不直接调写接口（确认前零请求）', () => {
    expect(sessionCardSource).toMatch(/<n-popconfirm @positive-click="onConfirmSave">/)
    expect(sessionCardSource).toContain('保存后需重启面板服务才生效。确认保存？')
    // 触发按钮（#trigger 插槽）不得直接发请求
    const triggerIdx = sessionCardSource.indexOf('#trigger')
    const popIdx = sessionCardSource.indexOf('<n-popconfirm')
    expect(popIdx).toBeGreaterThanOrEqual(0)
    expect(triggerIdx).toBeGreaterThan(popIdx)
    expect(sessionCardSource.slice(popIdx, popIdx + 600)).not.toMatch(/sessionUpdate\(/)
  })

  it('提交：确认才发 sessionUpdate（两项秒数整体替换）→ 成功 re-fetch configDetail（一次点击一个写请求）', () => {
    const submit = bodyOf(sessionCardSource, 'onConfirmSave')
    expect(submit).toContain('sessionUpdate({')
    expect(submit).toContain('absoluteTimeout: absoluteSeconds.value')
    expect(submit).toContain('idleTimeout: idleSeconds.value')
    expect((submit.match(/sessionUpdate\(/g) ?? []).length).toBe(1)
    expect(submit).toContain('panelStore.loadConfig()')
    expect(submit).toContain('sessionSaveToast(res.session.pending)')
  })

  it('失败分流：PANEL_013/014 → Card 内 NAlert（不进拦截器公共文案）；其余交给拦截器', () => {
    expect(sessionCardSource).toContain('sessionSaveErrorText(err')
    expect(sessionCardSource).toMatch(/v-if="errorText !== null"/)
    expect(sessionCardSource).toContain(`:title="t('保存失败')"`)
    const types = sessionCardSource.match(/import \{[\s\S]*?\} from '@\/types\/panel'/)
    expect(types?.[0]).not.toContain('PANEL_ERROR_TEXT')
  })

  it('readonly 负空间：输入禁用 + 不渲染单位选择（n-select 仅 admin 渲染）', () => {
    expect((sessionCardSource.match(/:disabled="!authStore\.isAdmin \|\| lockedByEnv"/g) ?? []).length).toBe(2)
    expect((sessionCardSource.match(/v-if="authStore\.isAdmin"\s*\n?\s*:value="\w+Draft\.unitSeconds"/g) ?? []).length).toBe(2)
  })

  it('横幅与角标：pending NAlert 待重启生效值并呈 + effectMode「需重启」角标', () => {
    expect(sessionCardSource).toMatch(/v-if="pending !== null"/)
    expect(sessionCardSource).toContain('已保存，重启服务后生效：绝对过期')
    expect(sessionCardSource).toContain('dictItem(CONFIG_EFFECT_MODE, props.detail.session.effectMode)')
    // 设置页说明性提示文案已移除（UI 反馈轮）
    expect(sessionCardSource).not.toContain('登录后最长保持登录的时间')
    // 环境变量锁定态说明（告警，不是说明性提示）
    expect(sessionCardSource).toContain('会话时长由服务启动环境变量指定，无法在页面修改')
  })
})

describe('② 访问频次 Card 9 只读展示（api D-P24/D-P25，prd OUT-9）', () => {
  it('无任何写入口：不引写 API、无 POST、无保存按钮（两角色一致）', () => {
    expect(rateLimitCardSource).toMatch(/import type \{ PanelConfigDetail \} from '@\/types\/panel'/)
    expect(rateLimitCardSource).not.toMatch(/from '@\/api\//)
    expect(rateLimitCardSource).not.toMatch(/n-popconfirm|n-button/)
    expect(rateLimitCardSource).not.toContain('class="hint"')
  })

  it('呈现四要素：全部接口上限 / 认证入口上限 / 可信代理 / 本次识别的来源地址', () => {
    expect(rateLimitCardSource).toContain('次 / 分钟（每个来源地址）')
    expect(rateLimitCardSource).toContain('登录、passkey、恢复码登录')
    expect(rateLimitCardSource).toContain('trustedProxyTags(')
    expect(rateLimitCardSource).toContain('detail.rateLimit.clientIp')
  })

  it('v1.7 裁决呈现：默认本机回环标注 / 空列表未登记 / trustedProxiesFromEnv「由启动环境变量指定」', () => {
    expect(rateLimitCardSource).toContain('未登记（不信任任何转发地址）')
    expect(rateLimitCardSource).toContain('由启动环境变量指定')
    expect(rateLimitCardSource).toContain('修改配置文件不生效，需调整环境变量后重启面板')
  })
})

describe('③ 设置页接线（顶部胶囊 4 分类 + 双列布局与页面级横幅）', () => {
  it('页面级横幅：session.pending 派生（与监听横幅独立、可同时出现）', () => {
    expect(settingsSource).toMatch(/configDetail\?\.session\.pending != null/)
    expect(settingsSource).toContain('会话时长已修改，重启服务后生效（systemctl restart dougong）')
    expect(settingsSource).toMatch(/v-if="panelStore\.pendingRestart"[\s\S]*v-if="showSessionPending"/)
  })

  it('Card 9 挂在「网络与访问」分类面板（监听之后、安全与证书面板之前）；分类标签与面板齐全', () => {
    expect(settingsSource).toContain('<rate-limit-card :detail="panelStore.configDetail" />')
    const networkPanelIdx = settingsSource.indexOf('id="settings-panel-network"')
    const listenIdx = settingsSource.indexOf('<listen-card')
    const rateIdx = settingsSource.indexOf('<rate-limit-card')
    const entryIdx = settingsSource.indexOf('<entry-path-card')
    const bindIdx = settingsSource.indexOf('<bind-domain-card')
    const securityPanelIdx = settingsSource.indexOf('id="settings-panel-security"')
    expect(networkPanelIdx).toBeGreaterThan(-1)
    expect(listenIdx).toBeGreaterThan(networkPanelIdx)
    expect(rateIdx).toBeGreaterThan(listenIdx)
    expect(entryIdx).toBeGreaterThan(rateIdx)
    expect(bindIdx).toBeGreaterThan(entryIdx)
    expect(securityPanelIdx).toBeGreaterThan(bindIdx)
    expect(settingsSource).toContain('import RateLimitCard from')
    expect(settingsSource).toContain('import SessionCard from')
    expect(settingsSource).toContain('role="tablist"')
    expect(settingsSource).toContain("id: 'general'")
    expect(settingsSource).toContain("id: 'network'")
    expect(settingsSource).toContain("id: 'security'")
    expect(settingsSource).toContain("id: 'update'")
  })
})

describe('④ Card 2 依赖方自动同步一句（v1.5，A3；api D-P21）', () => {
  it('三个动作成功提示均含「依赖入口路径的功能（如数据库工具）会自动同步，无需重装」', () => {
    expect(
      entryPathActionsSource.match(/依赖入口路径的功能（如数据库工具）会自动同步，无需重装/g) ?? []
    ).toHaveLength(3)
    for (const key of ['enabled', 'regenerated', 'disabled'] as const) {
      expect(entryPathActionsSource).toMatch(new RegExp(`${key}: '[^']*依赖入口路径的功能`))
    }
  })
})
