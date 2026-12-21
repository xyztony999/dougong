/**
 * v0.7.0 补发增量（api-panel-core.md v3.4 D-P26，PageSpec panel-core v1.8 Card 4）：
 * 设置页 HTTPS 卡的「面板证书生命周期」入口可达性——每个新增动作逐环断言链路在代码里
 * 真实连通（触发 → 弹窗/确认 → 处理函数 → 前端 API 函数 → 接口地址），缺任一环即失败。
 * 挂载级组件测试沿全仓先例不引入，以源码断言承载（restructure-entry.test.ts 同法）。
 *
 * 覆盖：域名不符警示与「为当前域名申请」/「安装已有证书」弹窗（共享组件）/「解除面板证书」
 * 强确认 / HTTPS 待重启三处呈现（页面级横幅 + 卡顶警示 + 「监听待重启」角标）/ PANEL_011
 * 仅相符场景的既有分流保留。
 */
import { readdirSync, readFileSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import cardSource from '../components/HttpsCard.vue?raw'
import modalSource from '@/components/AppPanelCertInstallModal.vue?raw'
import settingsSource from '../index.vue?raw'
import panelApiSource from '@/api/panel.ts?raw'

const BACKEND_API = path.resolve(__dirname, '../../../../../../backend/internal/api')

/** 读取后端某模块注册的全部接口地址：Prefix() + 各 .GET/.POST 路径
 *  （restructure-entry.test.ts 先例：逐文件扫描，排列顺序与空白格式不影响判定） */
function backendRoutes(moduleDir: string): Set<string> {
  const dir = path.join(BACKEND_API, moduleDir)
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
    new RegExp(`(?:async )?function ${name}\\(|const ${name} = computed\\(|const ${name} = ref\\(`)
  )
  expect(start, `缺少函数或计算属性 ${name}`).toBeGreaterThanOrEqual(0)
  const rest = src.slice(start + 1)
  const next = rest.search(/\n(?:async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

describe('域名不符警示与「为当前域名申请」（Card 4 v1.8，F1/F2）', () => {
  it('警示条由 certStatus.cert.domainMismatch 驱动、绑定域名非空时渲染；正文走共享文案函数', () => {
    expect(cardSource).toContain('v-if="mismatchAlertVisible"')
    expect(cardSource).toContain('{{ mismatchAlertBody }}')
    // 判定条件：domainMismatch=true 且 bindDomain 非空（无绑定域名恒相符不警示）
    expect(bodyOf(cardSource, 'mismatchActive')).toContain('statusCert.value?.domainMismatch === true')
    const cond = bodyOf(cardSource, 'mismatchAlertVisible')
    expect(cond).toContain('mismatchActive.value')
    expect(cond).toContain("statusBindDomain.value !== null")
    expect(cond).toContain("statusBindDomain.value !== ''")
    // 数据源只取 certStatus（Gate 1 W-08：domainMismatch/certDomains 只由 cert/status 下发）
    expect(bodyOf(cardSource, 'statusBindDomain')).toContain('certStatusData?.bindDomain')
  })

  it('「为当前域名申请」按钮 admin 专属、复用同一动作 onRequest（与 Card 5 申请同一 Action）', () => {
    const alert = cardSource.slice(
      cardSource.indexOf('v-if="mismatchAlertVisible"'),
      cardSource.indexOf('<div class="tiles"')
    )
    expect(alert).toContain('为当前域名申请')
    expect(alert).toContain('v-if="authStore.isAdmin"')
    expect(alert).toContain('@click="onRequest"')
    expect(alert).toContain(':loading="requesting"')
  })

  it('申请成功 toast 分流：域名不符=替换式文案；正常=ACME 切换文案', () => {
    const req = bodyOf(cardSource, 'onRequest')
    expect(req).toContain(
      "mismatchActive.value) message.success(t('证书已签发并替换，HTTPS 使用新域名的证书'))"
    )
    expect(req).toContain(
      "else message.success(t('证书已签发，HTTPS 已切换为 ACME 证书（记入审计）'))"
    )
    expect(req).toContain('certRequest(')
  })

  it('申请动作成功后同时刷新 certStatus 与 configDetail（警示随新证书消失）', () => {
    expect(bodyOf(cardSource, 'onRequest')).toContain(
      'await Promise.all([panelStore.loadCertStatus(), panelStore.loadConfig()])'
    )
  })

  it('同步等待文案：域名不符时明示为新域名签发，并含「请勿关闭页面」', () => {
    expect(bodyOf(cardSource, 'waitHint')).toContain('正在为新域名')
    expect(bodyOf(cardSource, 'waitHint')).toContain('请勿关闭页面')
    expect(cardSource).toContain('{{ waitHint }}')
  })

  it('acme 面板申请按钮不符时可用（showAcmeRequest 含 mismatchActive），替换式 hint 呈现', () => {
    expect(bodyOf(cardSource, 'showAcmeRequest')).toContain('!hasUsableAcmeCert() || mismatchActive.value')
    expect(cardSource).toContain("t('将为当前绑定的 {domain} 重新签发并替换旧证书', { domain: acmeDomain ?? '' })")
  })

  it('自动续期 hint 注明不符证书不自动续期（F7）', () => {
    expect(cardSource).toContain('证书与绑定域名不符时不自动续期（不为旧域名续期），请为新域名重新申请')
  })

  it('证书摘要旁「域名不符」tag（readonly 同样可见，无角色门控）+ tooltip 共享文案', () => {
    expect(cardSource).toMatch(/<n-tooltip v-if="mismatchActive"[^>]*>/)
    expect(cardSource).toContain("{{ t('域名不符') }}</n-tag>")
    expect(cardSource).toContain('{{ mismatchTagTooltip }}')
  })

  it('PANEL_011 既有分流保留（该码仅证书域名相符时出现，v1.8 口径）', () => {
    expect(bodyOf(cardSource, 'onActionError')).toContain("err.is('PANEL_011')")
  })
})

describe('「安装已有证书」弹窗（Card 4 v1.8；共享组件 AppPanelCertInstallModal，F3）', () => {
  it('入口按钮 admin 专属；面板已有证书时文案「更换面板证书」', () => {
    expect(cardSource).toContain('installShow = true')
    expect(cardSource).toMatch(/<div v-if="authStore\.isAdmin" class="panel-cert-actions">/)
    expect(bodyOf(cardSource, 'installButtonLabel')).toContain(
      "cert.value !== null ? t('更换面板证书') : t('安装已有证书')"
    )
  })

  it('弹窗以共享组件挂载，传入绑定域名与成功回调（刷新 certStatus/configDetail）', () => {
    expect(cardSource).toContain('<app-panel-cert-install-modal')
    expect(cardSource).toContain(':bind-domain="statusBindDomain"')
    expect(cardSource).toContain('@done="onInstallDone"')
    expect(bodyOf(cardSource, 'onInstallDone')).toContain('panelStore.loadCertStatus()')
    expect(bodyOf(cardSource, 'onInstallDone')).toContain('panelStore.loadConfig()')
  })

  it('弹窗数据源 = GET /sites/cert/list，仅列 valid / expiring_soon 行', () => {
    expect(modalSource).toContain("certList()")
    expect(bodyOf(modalSource, 'load')).toContain("c.status === 'valid' || c.status === 'expiring_soon'")
  })

  it('行级预禁走 panelInstallRowState（与证书行「安装到面板」同款；未绑定域名不按域名禁用）', () => {
    expect(modalSource).toContain('panelInstallRowState(row, props.bindDomain)')
    expect(modalSource).toContain('PANEL_INSTALL_NO_BIND_HINT')
    // 禁用行 tooltip 呈现禁用原因
    expect(modalSource).toContain("state.tooltip !== null")
  })

  it('确认类按钮不自带执行：点「安装」只弹确认框，确认后才发 certDeployToPanel 一个写请求', () => {
    expect(modalSource).toContain('PANEL_INSTALL_ROW_CONFIRM_TEXT')
    const install = bodyOf(modalSource, 'onInstall')
    expect(install).toContain('certDeployToPanel({ certId: row.id })')
    expect(install.match(/await certDeployToPanel/g)?.length).toBe(1)
    expect(modalSource).toMatch(/NPopconfirm,\s*\{\s*onPositiveClick: \(\) => void onInstall\(row\)/)
  })

  it('安装成功 toast「证书已安装到面板」并关闭弹窗回调 done', () => {
    expect(bodyOf(modalSource, 'onInstall')).toContain('PANEL_CERT_INSTALL_TOAST')
    expect(bodyOf(modalSource, 'onInstall')).toContain("show.value = false")
    expect(bodyOf(modalSource, 'onInstall')).toContain("emit('done')")
  })

  it('服务端兜底分流：CERT_001 → 刷新重试提示；PANEL_015 → 两态单句（panelCertDeployDeniedText）', () => {
    const install = bodyOf(modalSource, 'onInstall')
    expect(install).toContain("e.is('CERT_001')")
    expect(install).toContain("'证书不存在，请刷新后重试'")
    expect(install).toContain("e.is('PANEL_015')")
    expect(install).toContain('panelCertDeployDeniedText(row, props.bindDomain)')
  })

  it('空态如实说明可安装范围', () => {
    expect(modalSource).toContain('没有可安装的证书（仅有效或即将到期的证书可安装）')
  })
})

describe('「解除面板证书」（Card 4 v1.8，F4）', () => {
  it('仅面板已有证书时渲染；NPopconfirm 强确认文案（不降自签 + 证书记录不受影响 + 重启前按启动时方式服务）', () => {
    expect(cardSource).toMatch(/<n-popconfirm v-if="cert !== null" @positive-click="onDetach">/)
    expect(cardSource).toContain('解除面板证书')
    expect(bodyOf(cardSource, 'detachConfirm')).toContain('panelCertDetachConfirmText(')
    expect(cardSource).toContain("panelCertDetachConfirmText(t('网站管理中的证书记录不受影响。'))")
  })

  it('确认后调 certDetach（POST /panel/cert/detach），成功 toast 明示重启生效', () => {
    const detach = bodyOf(cardSource, 'onDetach')
    expect(detach).toContain('await certDetach()')
    expect(detach).toContain('PANEL_CERT_DETACH_TOAST')
    expect(detach.match(/await certDetach\(\)/g)?.length).toBe(1)
    expect(detach).toContain('panelStore.loadCertStatus()')
    expect(detach).toContain('panelStore.loadConfig()')
  })

  it('certDetach 在 api 层指向 /panel/cert/detach；certDeployToPanel 指向 /panel/cert/deploy', () => {
    expect(bodyOf(panelApiSource, 'certDetach')).toContain("'/panel/cert/detach'")
    expect(bodyOf(panelApiSource, 'certDeployToPanel')).toContain("'/panel/cert/deploy'")
    expect(bodyOf(panelApiSource, 'certDeployToPanel')).toContain("{ method: 'POST', body: req }")
  })
})

describe('HTTPS 待重启三处呈现（A-P3/F6：页面级横幅 + 卡顶警示 + 「监听待重启」角标 + bootMode hint）', () => {
  it('页面级横幅：detail.https.restartPending 驱动、含启动时按哪种方式在服务、不可手动消除', () => {
    expect(settingsSource).toContain(
      'v-if="panelStore.configDetail?.https.restartPending === true"'
    )
    expect(settingsSource).toContain('{{ httpsRestartBanner }}')
    expect(settingsSource).toContain(':closable="false"')
    expect(settingsSource).toContain('httpsRestartBannerText(panelStore.configDetail?.https.bootMode)')
  })

  it('卡顶警示与角标：restartPending 驱动，两处同源（restartBanner / 「监听待重启」）', () => {
    expect(cardSource).toContain('<n-alert v-if="httpsRestartPending"')
    expect(cardSource).toContain('{{ restartBanner }}')
    expect(cardSource).toContain('监听待重启')
    expect(bodyOf(cardSource, 'httpsRestartPending')).toContain('props.detail.https.restartPending === true')
  })

  it('启动时模式内联 hint（bootMode 展示于模式行旁）', () => {
    expect(cardSource).toContain('{{ bootModeHint }}')
    expect(bodyOf(cardSource, 'bootModeHint')).toContain('bootModeLabel.value')
    expect(bodyOf(cardSource, 'bootModeLabel')).toContain('dictItem(HTTPS_MODE, props.detail.https.bootMode)')
  })

  it('模式保存 toast 订正（A-P3）：to off 明示重启后关闭；不再出现「已关闭 HTTPS」即时口径', () => {
    const apply = bodyOf(cardSource, 'applyMode')
    expect(apply).toContain("'已保存。HTTPS 将在重启面板服务后关闭'")
    expect(apply).not.toContain("'已关闭 HTTPS'")
    expect(apply).toContain("'已保存，自签证书已生成'")
  })
})

describe('后端路由注册（跨层契约，api-panel-core.md v3.4 §3.3 + v2.12：两接口均落在 CSRF + panel.cert 变更组）', () => {
  const routes = backendRoutes('panel')
  const routesSource = readFileSync(path.join(BACKEND_API, 'panel', 'routes.go'), 'utf8')

  it('POST /panel/cert/deploy 已注册，certDeployToPanel 调用的正是它（CSRF + panel.cert 组）', () => {
    expect(routes.has('/panel/cert/deploy'), '后端没有注册 /panel/cert/deploy').toBe(true)
    expect(bodyOf(panelApiSource, 'certDeployToPanel')).toContain("'/panel/cert/deploy'")
    expect(routesSource).toContain('cert := sess.Group("", middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermPanelCert))')
    expect(routesSource).toContain('cert.POST("/cert/deploy", m.h.CertDeploy)')
  })

  it('POST /panel/cert/detach 已注册，certDetach 调用的正是它（CSRF + panel.cert 组）', () => {
    expect(routes.has('/panel/cert/detach'), '后端没有注册 /panel/cert/detach').toBe(true)
    expect(bodyOf(panelApiSource, 'certDetach')).toContain("'/panel/cert/detach'")
    expect(routesSource).toContain('cert.POST("/cert/detach", m.h.CertDetach)')
  })
})
