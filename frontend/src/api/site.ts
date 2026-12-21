/**
 * site-mgmt api 层 —— 36 Action 与 api-site-mgmt.md v3.6 4.1.4/4.2.4 一一对应（S7 36/36，无虚构接口）。
 * 读 GET 两角色：siteList/siteDetail/logTail/certList + v3.5 phpPoolsList/phpPoolsDetail；
 * admin 专属 GET：siteSource、siteRemovePreview + v3.6 certExport（blob 流式接收）；
 * 写 POST（admin + CSRF——http.ts 统一注入 X-CSRF-Token）：原有 21 + v3.5 phpPoolCreate /
 * phpPoolUpdate / phpPoolDelete / sitePhpSwitch 4 个 + v3.6 siteTls / siteMigrateConfig 2 个。
 * v3.6 siteSecurityHeaders 扩为 items[] 逐项模式（legacy {enabled} 前端不再使用，兼容保留）。
 * 函数名 = PageSpec 第 2 节 Action 名（service-mgmt/monitoring 先例）。
 */
import type {
  AcmeChallenge,
  CertSource,
  CertStatus,
  SiteEnabled,
  SiteLogType
} from '@/types/enums'
import type {
  CertDeleteResult,
  CertDeployResult,
  CertItem,
  CertListData,
  CertRenewResult,
  CertReplaceRequest,
  CertReplaceResult,
  CertRequestResult,
  DnsCredentialCreateRequest,
  DnsCredentialCreateResult,
  DnsCredentialDeleteResult,
  DnsCredentialListData,
  LogTailData,
  NginxReloadResult,
  PhpPoolDetailData,
  PhpPoolWriteRequest,
  PhpPoolWriteResult,
  PhpPoolsData,
  ProxyUpdateRequest,
  ProxyUpdateResult,
  SecurityHeadersRequestItem,
  SecurityHeadersResult,
  SiteCreateRequest,
  SiteCreateResult,
  SiteDeleteRequest,
  SiteDeleteResult,
  SiteDetail,
  SiteListData,
  SiteManageResult,
  SiteMigrateConfigResult,
  SitePhpSwitchRequest,
  SitePhpSwitchResult,
  SiteRemovePreviewData,
  SiteSourceData,
  SiteSourceSaveResult,
  SiteTlsRequest,
  SiteTlsResult,
  SiteToggleResult,
  SiteUnmanageResult,
  SiteUpdateRequest,
  SiteUpdateResult
} from '@/types/site'
import { downloadFile, request } from './http'

/** siteList：站点列表投影（唯一 query 参数 enabled；实时扫描 D-01 无缓存） */
export function siteList(enabled?: SiteEnabled): Promise<SiteListData> {
  return request<SiteListData>('/sites/site/list', { query: { enabled } })
}

/** siteDetail：站点详情（locations/Raw 块/来源文件） */
export function siteDetail(siteId: string): Promise<SiteDetail> {
  return request<SiteDetail>('/sites/site/detail', { query: { siteId } })
}

/** siteCreate：三模板建站（D-15 防重 SITE_005；落点优先级 D-03） */
export function siteCreate(req: SiteCreateRequest): Promise<SiteCreateResult> {
  return request<SiteCreateResult>('/sites/site/create', { method: 'POST', body: req })
}

/** siteUpdate：基本信息结构化编辑（serverNames/listen/root；I-09 Raw 保全） */
export function siteUpdate(req: SiteUpdateRequest): Promise<SiteUpdateResult> {
  return request<SiteUpdateResult>('/sites/site/update', { method: 'POST', body: req })
}

/** proxyUpdate：反代参数写回（M3 验收主场景） */
export function proxyUpdate(req: ProxyUpdateRequest): Promise<ProxyUpdateResult> {
  return request<ProxyUpdateResult>('/sites/proxy/update', { method: 'POST', body: req })
}

/** siteSource：读取配置原文（admin 编辑前置读取；baseMtime 基线 D-06） */
export function siteSource(siteId: string): Promise<SiteSourceData> {
  return request<SiteSourceData>('/sites/site/source', { query: { siteId } })
}

/** siteSourceSave：源码保存（baseMtime 乐观锁 SITE_010 + 保存前 nginx -t 前置） */
export function siteSourceSave(
  siteId: string,
  content: string,
  baseMtime: string
): Promise<SiteSourceSaveResult> {
  return request<SiteSourceSaveResult>('/sites/site/source-save', {
    method: 'POST',
    body: { siteId, content, baseMtime }
  })
}

/** siteEnable / siteDisable：启停投影（D-16 注释/还原；对已处目标态幂等成功） */
export function siteEnable(siteId: string): Promise<SiteToggleResult> {
  return request<SiteToggleResult>('/sites/site/enable', { method: 'POST', body: { siteId } })
}

export function siteDisable(siteId: string): Promise<SiteToggleResult> {
  return request<SiteToggleResult>('/sites/site/disable', { method: 'POST', body: { siteId } })
}

/**
 * siteRemovePreview：移除预检（v3.0 D-24/D-25/D-26，admin；只读不产生副作用）——
 * 删除与移出管理弹窗打开时调用，渲染来源/可用动作/文件共享/根目录可否移入回收站/
 * 将解除的证书部署；真正执行时服务端按同一函数重新校验（不信任预检）。
 */
export function siteRemovePreview(siteId: string): Promise<SiteRemovePreviewData> {
  return request<SiteRemovePreviewData>('/sites/site/remove-preview', { query: { siteId } })
}

/** siteDelete：删除面板创建站点（v3.0 D-25；trashRoot=true=根目录同时移入文件管理回收站） */
export function siteDelete(req: SiteDeleteRequest): Promise<SiteDeleteResult> {
  return request<SiteDeleteResult>('/sites/site/delete', { method: 'POST', body: req })
}

/** siteUnmanage：存量导入站点移出管理（v3.0 D-26；登记例外不改文件不 reload，SITE_019 证书守卫） */
export function siteUnmanage(siteId: string): Promise<SiteUnmanageResult> {
  return request<SiteUnmanageResult>('/sites/site/unmanage', { method: 'POST', body: { siteId } })
}

/** siteManage：重新纳入管理（v3.0 D-26 幂等；id 自 unmanagedItems[].id 取得） */
export function siteManage(id: number): Promise<SiteManageResult> {
  return request<SiteManageResult>('/sites/site/manage', { method: 'POST', body: { id } })
}

/**
 * siteSecurityHeaders：安全响应头逐项保存（v3.6 D-33 items 模式，全量期望集；
 * 与 legacy enabled 互斥，前端不再使用 legacy 模式）。applied/updated/removed/kept 头名清单。
 */
export function siteSecurityHeaders(
  siteId: string,
  items: SecurityHeadersRequestItem[]
): Promise<SecurityHeadersResult> {
  return request<SecurityHeadersResult>('/sites/site/security-headers', {
    method: 'POST',
    body: { siteId, items }
  })
}

/** siteTls：TLS 版本 / 加密套件 + OCSP 装订（v3.6 D-34；仅 nginx HTTPS server 块） */
export function siteTls(req: SiteTlsRequest): Promise<SiteTlsResult> {
  return request<SiteTlsResult>('/sites/site/tls', {
    method: 'POST',
    body: req
  })
}

/** siteMigrateConfig：未加载配置块迁移到已加载目录（v3.6 D-36；仅 nginx 单站点独占文件） */
export function siteMigrateConfig(siteId: string): Promise<SiteMigrateConfigResult> {
  return request<SiteMigrateConfigResult>('/sites/site/migrate-config', {
    method: 'POST',
    body: { siteId }
  })
}

/** logTail：访问/错误日志尾部（lines 默认 100 上限 1000；⚠️A15 回退链穷尽 → SITE_011） */
export function logTail(
  siteId: string,
  type: SiteLogType,
  lines = 100
): Promise<LogTailData> {
  return request<LogTailData>('/sites/log/tail', { query: { siteId, type, lines } })
}

/** nginxReload：用户主动平滑 reload（失败 SITE_004 配置保留，D-05） */
export function nginxReload(): Promise<NginxReloadResult> {
  return request<NginxReloadResult>('/sites/nginx/reload', { method: 'POST', body: {} })
}

/** phpPoolsList：php-fpm pool 清单（v3.5 两角色；按版本分组的完整投影；query phpVersion 可选筛选） */
export function phpPoolsList(phpVersion?: string): Promise<PhpPoolsData> {
  return request<PhpPoolsData>('/sites/php-pools/list', { query: { phpVersion } })
}

/** phpPoolsDetail：单个 pool 详情（配置文件内容 + 表单管理键解析值 + 引用站点；两角色） */
export function phpPoolsDetail(phpVersion: string, pool: string): Promise<PhpPoolDetailData> {
  return request<PhpPoolDetailData>('/sites/php-pools/detail', {
    query: { phpVersion, pool }
  })
}

/** phpPoolCreate：新建 pool（poolPipeline + 重启该版本服务；admin+CSRF） */
export function phpPoolCreate(req: PhpPoolWriteRequest): Promise<PhpPoolWriteResult> {
  return request<PhpPoolWriteResult>('/sites/php-pools/create', {
    method: 'POST',
    body: req
  })
}

/** phpPoolUpdate：编辑 pool（仅 managed；只替换表单管理的键；admin+CSRF） */
export function phpPoolUpdate(req: PhpPoolWriteRequest): Promise<PhpPoolWriteResult> {
  return request<PhpPoolWriteResult>('/sites/php-pools/update', {
    method: 'POST',
    body: req
  })
}

/** phpPoolDelete：删除 pool（仅 managed；引用守卫 SITE_022；admin+CSRF） */
export function phpPoolDelete(phpVersion: string, pool: string): Promise<PhpPoolWriteResult> {
  return request<PhpPoolWriteResult>('/sites/php-pools/delete', {
    method: 'POST',
    body: { phpVersion, pool }
  })
}

/** sitePhpSwitch：站点 PHP 版本切换（改写该 server 块全部 fastcgi_pass → 写回 → reload；admin+CSRF） */
export function sitePhpSwitch(req: SitePhpSwitchRequest): Promise<SitePhpSwitchResult> {
  return request<SitePhpSwitchResult>('/sites/site/php-switch', {
    method: 'POST',
    body: req
  })
}

/** certList：证书清单（source/status 筛选；状态读时推算 D-08） */
export function certList(
  q: { source?: CertSource; status?: CertStatus } = {}
): Promise<CertListData> {
  return request<CertListData>('/sites/cert/list', { query: { source: q.source, status: q.status } })
}

/**
 * certRequest：ACME 申请（同步终态 ≤120s，D-09；v2.0 扩展——challenge 覆盖三挑战
 * 方式；域名来源 siteId 与 domains 二选一（domains 支持泛域名 *.domain，适用无
 * 站点/泛域名场景，CERT_010）；challenge=dns_01 时 dnsCredentialId 必填（CERT_009，
 * DNS API 自动化 D-20）。
 */
export function certRequest(
  req: { siteId?: string; domains?: string[]; challenge: AcmeChallenge; dnsCredentialId?: number }
): Promise<CertRequestResult> {
  return request<CertRequestResult>('/sites/cert/request', { method: 'POST', body: req })
}

/** certDeploy / certUndeploy：部署（写 ssl_cert 引用）/ 解除（恢复部署前原值 D-11） */
export function certDeploy(certId: number, siteId: string): Promise<CertDeployResult> {
  return request<CertDeployResult>('/sites/cert/deploy', {
    method: 'POST',
    body: { certId, siteId }
  })
}

export function certUndeploy(certId: number, siteId: string): Promise<CertDeployResult> {
  return request<CertDeployResult>('/sites/cert/undeploy', {
    method: 'POST',
    body: { certId, siteId }
  })
}

/** certRetryRenewal：renew_failed 手动重试（同步终态，进入自动续期同一通道） */
export function certRetryRenewal(certId: number): Promise<CertRequestResult> {
  return request<CertRequestResult>('/sites/cert/retry-renewal', {
    method: 'POST',
    body: { certId }
  })
}

/** certDelete：删除（引用守卫 CERT_005；acme 连带托管文件、imported 仅删行，I-04） */
export function certDelete(certId: number): Promise<CertDeleteResult> {
  return request<CertDeleteResult>('/sites/cert/delete', { method: 'POST', body: { certId } })
}

/** certRenew：手动立即续期/更新证书（v1.2 D-18：acme 行 valid/expiring_soon/renew_failed；失败分流——valid 行失败保持 valid+lastError） */
export function certRenew(certId: number): Promise<CertRenewResult> {
  return request<CertRenewResult>('/sites/cert/renew', { method: 'POST', body: { certId } })
}

/** certReplace：imported 证书文件替换（v1.2 D-18：PEM 校验 CERT_008+备份原子写回+reload） */
export function certReplace(req: CertReplaceRequest): Promise<CertReplaceResult> {
  return request<CertReplaceResult>('/sites/cert/replace', { method: 'POST', body: req })
}

/**
 * certExport：导出证书包（v3.6 D-32；ZIP 含 fullchain.pem / privkey.pem / meta.json）。
 * GET 以 blob 方式接收（downloadFile 双形态：成功=文件流、失败=JSON 包络错误体）；
 * 成功触发浏览器下载 `{primaryDomain}-cert-bundle.zip`（服务端文件名优先）。
 */
export async function certExport(certId: number, primaryDomain: string): Promise<void> {
  const { blob, filename } = await downloadFile('/sites/cert/export', { certId })
  const fallback = `${primaryDomain}-cert-bundle.zip`
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename ?? fallback
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

/** dnsCredList：DNS 凭证清单（v2.0 D-20：凭据材料零回显；admin 专属） */
export function dnsCredList(): Promise<DnsCredentialListData> {
  return request<DnsCredentialListData>('/sites/dns-credential/list')
}

/** dnsCredCreate：新建 DNS 凭证（v2.0 D-20：形态校验+AES 密文落库） */
export function dnsCredCreate(req: DnsCredentialCreateRequest): Promise<DnsCredentialCreateResult> {
  return request<DnsCredentialCreateResult>('/sites/dns-credential/create', {
    method: 'POST',
    body: req
  })
}

/** dnsCredDelete：删除 DNS 凭证（v2.0 D-20：引用警示不硬阻断 I-C01） */
export function dnsCredDelete(id: number): Promise<DnsCredentialDeleteResult> {
  return request<DnsCredentialDeleteResult>('/sites/dns-credential/delete', {
    method: 'POST',
    body: { id }
  })
}

/** 便捷别名类型（CertItem 供页面行类型引用） */
export type { CertItem }
