/**
 * v0.7.0 补发增量（api-site-mgmt.md v3.2 F3~F5，PageSpec site-mgmt v1.6 4.2）：
 * 证书页「面板访问证书」卡与证书行面板操作的入口可达性——每个新增动作逐环断言链路
 * 在代码里真实连通（触发 → 弹窗/确认 → 处理函数 → 前端 API 函数 → 接口地址）。
 * 挂载级组件测试沿全仓先例不引入，以源码断言承载（restructure-entry.test.ts 同法）。
 *
 * 关键口径：跨模块只消费 panel-core 的 api 函数（@/api/panel，D0 §4 不复制实现）；
 * 面板安装关系的解除走 certDetach（POST /panel/cert/detach），不走按站点寻址的
 * certUndeploy（CERT_006 面板场景订正，D0 P4/R4）；readonly 卡只读可见、行操作 admin 专属。
 */
import { readdirSync, readFileSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import pageSource from '../certificates/index.vue?raw'
import cardSource from '../certificates/components/PanelCertCard.vue?raw'
import detailSource from '../certificates/components/CertDetailModal.vue?raw'
import modalSource from '@/components/AppPanelCertInstallModal.vue?raw'
import panelApiSource from '@/api/panel.ts?raw'
import siteApiSource from '@/api/site.ts?raw'

const BACKEND_ROOT = path.resolve(__dirname, '../../../../../backend/internal')

/** 读取后端某模块注册的全部接口地址：Prefix() + 各 .GET/.POST 路径
 *  （restructure-entry.test.ts 先例：逐文件扫描，排列顺序与空白格式不影响判定） */
function backendRoutes(moduleDir: string): Set<string> {
  const dir = path.join(BACKEND_ROOT, 'api', moduleDir)
  const sources = readdirSync(dir)
    .filter((file) => file.endsWith('.go') && !file.endsWith('_test.go'))
    .map((file) => readFileSync(path.join(dir, file), 'utf8'))
  const prefix = sources
    .map((src) => /Prefix[(][)] string [{] return "([^"]+)" [}]/.exec(src)?.[1])
    .find((p) => p !== undefined)
  expect(prefix, `后端模块 ${moduleDir} 未定义路由前缀`).toBeTruthy()
  const routes = new Set<string>()
  for (const src of sources) {
    for (const m of src.matchAll(/[.](?:GET|POST)[(]"([^"]+)"/g)) {
      routes.add(`${prefix}${m[1]}`)
    }
  }
  return routes
}

/** 取源码中某函数/计算属性体（function 定义或 const X = computed( 起，到下一个顶层函数 / 结尾） */
function bodyOf(src: string, name: string): string {
  const start = src.search(
    new RegExp(`(?:async )?function ${name}\\(|const ${name} = computed\\(`)
  )
  expect(start, `缺少函数或计算属性 ${name}`).toBeGreaterThanOrEqual(0)
  const rest = src.slice(start + 1)
  const next = rest.search(/\n(?:async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

describe('「面板访问证书」卡（页面顶部常驻，跨模块消费 panel-core 只读接口，F5）', () => {
  it('卡片挂载在证书页顶部，写动作成功经 changed 通知宿主刷新证书清单', () => {
    expect(pageSource).toContain('<panel-cert-card @changed="onPanelWriteDone" />')
    const done = bodyOf(pageSource, 'onPanelWriteDone')
    expect(done).toContain('certsStore.loadList()')
    expect(done).toContain('panelStore.loadCertStatus()')
    expect(done).toContain('panelStore.loadConfig()')
  })

  it('卡数据源 = panelStore 的 certStatus + configDetail（本页只消费、不复制实现）', () => {
    expect(cardSource).toContain('panelStore.certStatusData?.cert')
    expect(cardSource).toContain('panelStore.configDetail?.https')
    expect(cardSource).toContain("from '@/api/panel'")
    // 不引入 site-mgmt 自己的证书写接口承载面板动作
    expect(cardSource).not.toContain("from '@/api/site'")
  })

  it('卡呈现：来源（PANEL_CERT_SOURCE_TEXT）/ 覆盖域名 / 有效期至 / 相符·不符 tag / 未配置空态', () => {
    expect(cardSource).toContain('面板访问证书')
    expect(cardSource).toContain('PANEL_CERT_SOURCE_TEXT[cert.source]')
    expect(cardSource).toContain('覆盖域名')
    expect(cardSource).toContain('有效期至')
    expect(cardSource).toContain('与当前绑定域名是否相符')
    expect(cardSource).toContain(">{{ t('相符') }}</n-tag>")
    expect(cardSource).toContain(">{{ t('不符') }}</n-tag>")
    expect(cardSource).toContain('面板尚未配置证书')
    expect(bodyOf(cardSource, 'domainsText')).toContain('certDomainsText(')
  })

  it('当前 HTTPS 模式 tag + 待重启 tag（tooltip 含按启动时方式在服务）', () => {
    expect(bodyOf(cardSource, 'httpsModeTag')).toContain('dictItem(HTTPS_MODE, httpsConfig.value.mode)')
    expect(bodyOf(cardSource, 'restartPending')).toContain('httpsConfig.value?.restartPending === true')
    expect(cardSource).toContain(">{{ t('待重启') }}</n-tag>")
    expect(bodyOf(cardSource, 'restartTooltip')).toContain('httpsRestartBannerText(')
  })

  it('域名不符警示条（certMismatchAlertText 共享文案；无绑定域名恒相符不警示）', () => {
    expect(cardSource).toContain('<n-alert v-if="mismatch"')
    expect(bodyOf(cardSource, 'mismatchBody')).toContain('certMismatchAlertText(')
    expect(bodyOf(cardSource, 'mismatch')).toContain('cert.value?.domainMismatch === true')
  })

  it('三个操作按钮全部收在 admin 门控内（readonly 负空间：三按钮均不渲染）', () => {
    expect(cardSource).toMatch(/<div v-if="authStore\.isAdmin" class="actions">/)
    const actions = cardSource.slice(
      cardSource.indexOf('<div v-if="authStore.isAdmin" class="actions">'),
      cardSource.indexOf('<app-panel-cert-install-modal')
    )
    expect(actions).toContain('为当前域名申请')
    expect(actions).toContain('v-if="mismatch"')
    expect(actions).toContain('安装已有证书')
    expect(actions).toContain('v-if="cert !== null"')
    expect(actions).toContain('从面板解除')
  })

  it('「为当前域名申请」替换式：成功 toast 与等待文案明示替换（api v3.4 F2）', () => {
    const req = bodyOf(cardSource, 'onRequest')
    expect(req).toContain('certRequest()')
    expect(req).toContain("'证书已签发并替换，面板 HTTPS 使用新域名的证书'")
    expect(bodyOf(cardSource, 'requestWaitHint')).toContain('正在为新域名')
    expect(bodyOf(cardSource, 'requestWaitHint')).toContain('请勿关闭页面')
  })

  it('「从面板解除」确认文案（下方证书记录不受影响口径）→ certDetach → changed 通知宿主', () => {
    expect(cardSource).toContain("panelCertDetachConfirmText(t('下方证书记录不受影响。'))")
    const detach = bodyOf(cardSource, 'onDetach')
    expect(detach).toContain('await certDetach()')
    expect(detach).toContain('PANEL_CERT_DETACH_TOAST')
    expect(detach).toContain("emit('changed')")
    // 不走按站点寻址的解除部署
    expect(cardSource).not.toContain('certUndeploy')
  })

  it('「安装已有证书」打开共享弹窗；成功经 done 刷新并 changed', () => {
    expect(cardSource).toContain('installShow = true')
    expect(cardSource).toContain('<app-panel-cert-install-modal')
    expect(cardSource).toContain(':bind-domain="bindDomain"')
    expect(cardSource).toContain('@done="onInstallDone"')
    const done = bodyOf(cardSource, 'onInstallDone')
    expect(done).toContain('refreshPanel()')
    expect(done).toContain("emit('changed')")
  })
})

describe('证书行「已安装到面板」tag 与「安装到面板 / 从面板解除」行操作（v1.6）', () => {
  it('主域名列：installedOnPanel=true → blue NTag「已安装到面板」+ tooltip（两角色可见，无角色门控）', () => {
    expect(pageSource).toContain("row.installedOnPanel")
    expect(pageSource).toContain('已安装到面板')
    expect(pageSource).toContain('这张证书当前正被面板 HTTPS 使用')
  })

  it('行内详情 Modal 同步呈现「已安装到面板」标识', () => {
    expect(detailSource).toContain('v-if="cert.installedOnPanel"')
    expect(detailSource).toContain('已安装到面板')
  })

  it('「安装到面板」仅 valid / expiring_soon 行渲染；禁用规则走 panelInstallRowState（弹窗同款）', () => {
    expect(pageSource).toContain("row.status === 'valid' || row.status === 'expiring_soon'")
    expect(pageSource).toContain('panelInstallRowState(row, panelBindDomain.value)')
    expect(pageSource).toContain("'安装到面板'")
    // 判据来自 certStatus.bindDomain（面板绑定域名）
    expect(bodyOf(pageSource, 'panelBindDomain')).toContain('panelStore.certStatusData?.bindDomain')
  })

  it('「安装到面板」确认框（不自带执行）→ onInstallToPanel → certDeployToPanel 一个写请求', () => {
    expect(pageSource).toContain('PANEL_INSTALL_ROW_CONFIRM_TEXT')
    const fn = bodyOf(pageSource, 'onInstallToPanel')
    expect(fn).toContain('await certDeployToPanel({ certId: row.id })')
    expect(fn.match(/await certDeployToPanel/g)?.length).toBe(1)
    expect(pageSource).toMatch(/NPopconfirm,\s*\{\s*onPositiveClick: \(\) => void onInstallToPanel\(row\)/)
  })

  it('服务端兜底分流：CERT_001 → 刷新重试提示；PANEL_015 → 固定两态单句', () => {
    const fn = bodyOf(pageSource, 'onInstallToPanel')
    expect(fn).toContain("e.is('CERT_001')")
    expect(fn).toContain("'证书不存在，请刷新后重试'")
    expect(fn).toContain("e.is('PANEL_015')")
    expect(fn).toContain('PANEL_CERT_DEPLOY_DENIED_TEXT_UNUSABLE')
    expect(fn).toContain('PANEL_CERT_DEPLOY_DENIED_TEXT_MISMATCH')
  })

  it('「从面板解除」仅 installedOnPanel 行渲染；确认文案（证书记录与文件不受影响）→ certDetach', () => {
    expect(pageSource).toMatch(/if \(row\.installedOnPanel\) \{[\s\S]*?从面板解除/)
    expect(pageSource).toContain(
      '解除后面板 HTTPS 将关闭（不换用自签证书）；这条证书记录与文件都不受影响。重启面板服务前，面板仍按启动时的方式提供服务'
    )
    const fn = bodyOf(pageSource, 'onDetachFromPanel')
    expect(fn).toContain('await certDetach()')
    expect(fn).toContain('PANEL_CERT_DETACH_TOAST')
    expect(pageSource).toMatch(/NPopconfirm,\s*\{\s*onPositiveClick: \(\) => void onDetachFromPanel\(row\)/)
  })

  it('面板解除不走「解除部署」：站点解除部署按钮与 certUndeploy 语义保留且互不混用', () => {
    // 站点部署解除仍是原入口（openUndeploy → CertUndeployModal → certUndeploy）
    expect(pageSource).toContain("'解除部署'")
    expect(pageSource).toContain('openUndeploy(row)')
    expect(bodyOf(pageSource, 'onDetachFromPanel')).not.toContain('certUndeploy')
    expect(bodyOf(pageSource, 'onInstallToPanel')).not.toContain('certUndeploy')
  })

  it('操作列仍整体收在 admin 门控内（readonly 无操作列）', () => {
    expect(pageSource).toMatch(/if \(authStore\.isAdmin\) \{\s*base\.push\(\{\s*title: t\('操作'\)/)
  })
})

describe('共享安装弹窗（AppPanelCertInstallModal）与 api 契约', () => {
  it('弹窗只发 certDeployToPanel；api 层 certDeployToPanel 指向 /panel/cert/deploy', () => {
    expect(modalSource).toContain('certDeployToPanel')
    expect(bodyOf(panelApiSource, 'certDeployToPanel')).toContain("'/panel/cert/deploy'")
  })

  it('api 层 certDetach 指向 /panel/cert/detach（证书页跨模块消费同一函数）', () => {
    expect(bodyOf(panelApiSource, 'certDetach')).toContain("'/panel/cert/detach'")
    expect(pageSource).toContain("import { certDetach, certDeployToPanel } from '@/api/panel'")
  })
})

describe('后端契约（跨层，api-site-mgmt.md v3.2 / api-panel-core.md v3.4）', () => {
  const panelRoutes = backendRoutes('panel')
  const siteRoutes = backendRoutes('sitemgmt')
  const certItemDto = readFileSync(
    path.join(BACKEND_ROOT, 'service', 'sitemgmt', 'dto.go'),
    'utf8'
  )

  it('panel 路由注册 cert/deploy 与 cert/detach（面板卡与行操作调用的两端点）', () => {
    expect(panelRoutes.has('/panel/cert/deploy'), '后端没有注册 /panel/cert/deploy').toBe(true)
    expect(panelRoutes.has('/panel/cert/detach'), '后端没有注册 /panel/cert/detach').toBe(true)
  })

  it('cert/list 已注册且前端 certList 指向它；行 DTO 含 installedOnPanel 字段（json 标签与前端 CertItem 同名）', () => {
    expect(siteRoutes.has('/sites/cert/list'), '后端没有注册 /sites/cert/list').toBe(true)
    expect(bodyOf(siteApiSource, 'certList')).toContain("'/sites/cert/list'")
    expect(certItemDto).toMatch(/InstalledOnPanel[ ]+bool[ ]+`json:"installedOnPanel"`/)
    // 字段落在本模块的证书清单行结构体内（CertItem struct）
    const structStart = certItemDto.indexOf('type CertItem struct {')
    const structEnd = certItemDto.indexOf('}', structStart)
    expect(structStart, '后端缺少 CertItem 结构体').toBeGreaterThanOrEqual(0)
    expect(certItemDto.slice(structStart, structEnd)).toContain('InstalledOnPanel')
  })
})
