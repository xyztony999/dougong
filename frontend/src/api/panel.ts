/**
 * panel-core api 层 —— 23 Action 与 api-panel-core.md v3.12 接口一一对应（S7，无虚构接口）。
 * 命名遵循 Action 定义（PageSpec 第 2 节；v1.1 增量 +certStatus/certRequest/certRetryRenewal，
 * 域名绑定/解绑并入 configUpdate.bindDomain——api D-P12，不设独立接口；
 * v3.0 增量 +sessionUpdate ↔ POST /panel/config/update-session——D-P23；
 * v3.4 增量 +certDeployToPanel ↔ POST /panel/cert/deploy、+certDetach ↔ POST /panel/cert/detach
 * ——D-P26 面板证书生命周期；网站管理证书页跨模块消费本模块函数（api-site-mgmt.md v3.2 消费登记）。
 * v3.7 增量（v0.8.0 重发）：+languageGet ↔ GET /panel/language/get、+languageUpdate ↔
 * POST /panel/language/update（D-P27）；appearanceGet 路径统一三段式 GET /panel/appearance/get、
 * appearanceUpdate 接收 {theme?, palette?}（D-P28，三主题）。
 * v3.8 增量（v0.8.1 B1 在线更新，D-P29~D-P34）：+updateStatus ↔ GET /panel/update/status、
 * +updateDownload ↔ POST /panel/update/download、+updateInstall ↔ POST /panel/update/install、
 * +updateRollback ↔ POST /panel/update/rollback；update-check 响应 +canDownload。
 * v3.11 增量（v0.8.2 侧栏菜单显示偏好，D-P35/D-P36）：+menuPrefsGet ↔ GET /panel/menu-prefs/get、
 * +menuPrefsUpdate ↔ POST /panel/menu-prefs/update（账号个人偏好，两角色与自定义角色改自己的）。
 * v3.12 增量（v1.16 登录后新版本提醒，D-P37/D-P38）：HTTP 接口数 23 不变——updateCheckRun 响应
 * additive +releaseNotes / +releaseNotesTruncated / +releaseUrl，并扩展 options.silent（登录后自动检查
 * 静默；设置页手动检查不传参行为不变）；updateDownload 兼供弹窗「开始更新」跳转后自动发起一次。
 */
import type {
  CertUploadData,
  CertUploadReq,
  EntryPathRegeneratedData,
  MenuListData,
  MenuPrefsData,
  MenuPrefsUpdateReq,
  PanelCertActionResultData,
  PanelCertDeployData,
  PanelCertDeployReq,
  PanelCertDetachData,
  PanelCertStatusData,
  PanelConfigDetail,
  PanelConfigUpdateReq,
  PanelSessionUpdateData,
  PanelSessionUpdateReq,
  PanelUpdateActionResult,
  PanelUpdateConfirmReq,
  PanelUpdateStatusData,
  PanelVersionData,
  UpdateCheckResultData
} from '@/types/panel'
import { request } from './http'

/** ---- config（api 4.1.4） ---- */

export function configDetail(): Promise<PanelConfigDetail> {
  return request<PanelConfigDetail>('/panel/config/detail')
}

/** 部分字段集更新（各 Card 分域提交）；响应 = 更新后配置视图（结构同 detail） */
export function configUpdate(req: PanelConfigUpdateReq): Promise<PanelConfigDetail> {
  return request<PanelConfigDetail>('/panel/config/update', { method: 'POST', body: req })
}

export function entryPathRegenerate(): Promise<EntryPathRegeneratedData> {
  return request<EntryPathRegeneratedData>('/panel/config/regenerate-entry-path', {
    method: 'POST'
  })
}

/**
 * 会话时长设置（v3.0 新增，D-P23：admin+CSRF；写配置文件 session.* 两键、原子写、重启生效）。
 * 两项秒数整体替换；范围 60s..30d 且空闲 ≤ 绝对（服务端 AUTH_012 权威；PANEL_013 环境变量
 * 锁定态 / PANEL_014 文件写入失败由 Card 页面级分流）。响应 session.pending=null 表示与
 * 配置文件当前值相同（幂等，零写入）。
 */
export function sessionUpdate(req: PanelSessionUpdateReq): Promise<PanelSessionUpdateData> {
  return request<PanelSessionUpdateData>('/panel/config/update-session', {
    method: 'POST',
    body: req
  })
}

export function certUpload(req: CertUploadReq): Promise<CertUploadData> {
  return request<CertUploadData>('/panel/config/upload-certificate', { method: 'POST', body: req })
}

/** ---- cert（api 4.1.4 v2.0：面板证书 ACME，HTTP-01 经服务器已有 nginx——site-mgmt 通道，D-P13/D-P15） ---- */

/** 状态视图（两角色；进入 settings 与 configDetail 并行拉取，申请/重试成功后 re-fetch） */
export function certStatus(): Promise<PanelCertStatusData> {
  return request<PanelCertStatusData>('/panel/cert/status')
}

/** ACME 申请。不传 body 时后端按 HTTP-01。dns_01 要带网站管理里的凭据 id。 */
export function certRequest(req?: {
  challenge?: 'http_01' | 'dns_01'
  dnsCredentialId?: number
}): Promise<PanelCertActionResultData> {
  return request<PanelCertActionResultData>('/panel/cert/request', { method: 'POST', body: req ?? {} })
}

/** renew_failed 手动重试（admin；进入 4.1.3 同一通道，同步终态同上） */
export function certRetryRenewal(): Promise<PanelCertActionResultData> {
  return request<PanelCertActionResultData>('/panel/cert/retry-renewal', { method: 'POST' })
}

/**
 * 证书表已有证书安装到面板（v3.4 新增，D-P26/F3：admin+CSRF；panel_cert 整行替换 +
 * https_mode 联动 acme/imported）。服务端校验为权威：证书行存在（CERT_001，复用
 * site-mgmt 码族）、状态 valid/expiring_soon 且材料配对有效、域名覆盖当前绑定域名
 * （PANEL_015，data={certDomains, bindDomain}——前端固定两态文案，bindDomain=null
 * 时不产生域名不符态）。
 */
export function certDeployToPanel(req: PanelCertDeployReq): Promise<PanelCertDeployData> {
  return request<PanelCertDeployData>('/panel/cert/deploy', { method: 'POST', body: req })
}

/**
 * 解除面板证书（v3.4 新增，D-P26/F4：admin+CSRF；删 panel_cert 行 + https_mode 一律置 off
 * 不降自签——自签仍令浏览器告警；证书表行不动，两张表无外键）。无前置域名/状态条件，
 * 幂等（无行且已 off 零写入零审计）。
 */
export function certDetach(): Promise<PanelCertDetachData> {
  return request<PanelCertDetachData>('/panel/cert/detach', { method: 'POST' })
}

/** ---- menu（D-P07：服务端按角色过滤，前端不二次过滤） ---- */

export function menuList(): Promise<MenuListData> {
  return request<MenuListData>('/panel/menu/list')
}

/** ---- menu-prefs（v3.11 新增，D-P35/D-P36：账号级侧栏菜单显示偏好；两角色与自定义角色改自己的） ---- */

/** 读取当前账号的隐藏菜单列表（布局挂载时与 menuList 并行调用；失败由调用方按空数组回落） */
export function menuPrefsGet(): Promise<MenuPrefsData> {
  return request<MenuPrefsData>('/panel/menu-prefs/get')
}

/** 保存当前账号的隐藏菜单列表（hidden 普通保存 / clearAll 显示全部；响应为合并保留项后的完整有效列表） */
export function menuPrefsUpdate(req: MenuPrefsUpdateReq): Promise<MenuPrefsData> {
  return request<MenuPrefsData>('/panel/menu-prefs/update', { method: 'POST', body: req })
}

/** ---- system ---- */

/** 版本与构建信息（options.silent=true 供重启等待遮罩探测：面板重启中请求失败属预期，不弹全局提示） */
export function versionGet(options: { silent?: boolean } = {}): Promise<PanelVersionData> {
  return request<PanelVersionData>('/panel/system/version', { silent: options.silent })
}

/**
 * 触发单次版本检查（I-P05 双重门控：update_check=1 且 admin；v3.12 起亦供管理员登录后自动检查复用）。
 * options.silent=true 抑制全局错误提示（登录后自动检查：任何失败静默、不弹窗、不重试）；
 * 设置页手动检查不传参，行为与既有完全一致。响应 v3.12 additive 含发布说明 / 发布链接（D-P37）。
 */
export function updateCheckRun(options: { silent?: boolean } = {}): Promise<UpdateCheckResultData> {
  return request<UpdateCheckResultData>('/panel/system/update-check', {
    method: 'POST',
    silent: options.silent
  })
}

/** ---- update（v3.8 新增：面板内在线更新，D-P29~D-P34；ADR-037） ---- */

/**
 * 更新状态视图（两角色；读时由进程内任务态 + update/ 文件事实派生）。settings 更新 Card 进入拉取、
 * downloading / verifying / installing 期间每 2s 轮询（silent——失败不弹全局提示）、关于页更新状态行拉取一次。
 */
export function updateStatus(options: { silent?: boolean } = {}): Promise<PanelUpdateStatusData> {
  return request<PanelUpdateStatusData>('/panel/update/status', { silent: options.silent })
}

/**
 * 下载并校验最新 release（admin+CSRF；无参，异步受理——响应 data 为更新状态视图，此刻 state=downloading；
 * 进度与结论经 status 轮询；同步拒绝 PANEL_016 / PANEL_017 由调用方分流）。
 */
export function updateDownload(): Promise<PanelUpdateStatusData> {
  return request<PanelUpdateStatusData>('/panel/update/download', { method: 'POST' })
}

/** 安装暂存版本并重启（admin+CSRF；version=目标版本号强确认；同步拒绝见 PANEL_016/017/018/021/022/024/025） */
export function updateInstall(req: PanelUpdateConfirmReq): Promise<PanelUpdateActionResult> {
  return request<PanelUpdateActionResult>('/panel/update/install', { method: 'POST', body: req })
}

/** 回滚到上一版并重启（admin+CSRF；version=上一版版本号确认；同步拒绝见 PANEL_016/017/021/022/023/024） */
export function updateRollback(req: PanelUpdateConfirmReq): Promise<PanelUpdateActionResult> {
  return request<PanelUpdateActionResult>('/panel/update/rollback', { method: 'POST', body: req })
}

/** ---- language（v3.7 新增，D-P27：按账号的界面语言偏好） ---- */

export interface LanguageData {
  lang: 'zh-CN' | 'en-US'
  explicit: boolean
  default: 'zh-CN' | 'en-US'
}

/** 该账号的有效界面语言（账号偏好 → 面板全局默认 → zh-CN） */
export function languageGet(): Promise<LanguageData> {
  return request<LanguageData>('/panel/language/get')
}

/** 保存该账号的界面语言偏好（两角色改自己的；失败保持原语言） */
export function languageUpdate(lang: LanguageData['lang']): Promise<LanguageData> {
  return request<LanguageData>('/panel/language/update', { method: 'POST', body: { lang } })
}

/** ---- appearance（v0.8 引入；v3.7 路径统一三段式 + 配色主题，D-P28） ---- */

export type AppearanceTheme = 'system' | 'light' | 'dark'
export type AppearancePalette = 'wood' | 'indigo' | 'bright' | 'forest' | 'dusk' | 'ink'

export interface AppearanceData {
  theme: AppearanceTheme
  explicit: boolean
  palette: AppearancePalette
  paletteExplicit: boolean
}

export interface AppearanceUpdateReq {
  theme?: AppearanceTheme
  palette?: AppearancePalette
}

export function appearanceGet(): Promise<AppearanceData> {
  return request<AppearanceData>('/panel/appearance/get')
}

export function appearanceUpdate(req: AppearanceUpdateReq): Promise<AppearanceData> {
  return request<AppearanceData>('/panel/appearance/update', { method: 'POST', body: req })
}
