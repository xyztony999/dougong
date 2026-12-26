/**
 * env-mgmt API 类型 —— 与 api-env-mgmt.md v1.9 4.1.4 对齐（唯一事实源）。
 * - 环境条目为实时探测投影（D-01/I-06 三态）：installed=null 仅条目级探测真错误
 *   （通道级不可用由 channel.available=false 页头横幅承载）；false=未装（含包名不在
 *   包数据库形态，D-14）；服务状态经 systemd 单元查询；
 * - env_install_task 四态任务台账（⚠️A3）：running 态详情 5s 轮询终态即停；
 * - v0.7 增量：C5 新版本检测（upgrade-check / versions 扩展）、保存生效结果 apply
 *   （D-25）、配置文件大小上限 tooLarge/sizeBytes（D-26）、versions[].relation（D-23 v1.8）；
 * - v0.7.1 增量（D-27~D-32）：包与扩展管理——包清单（实时查询零台账）、可用版本
 *   （联网按需查询，relation 服务端给出）、env_package_task 包任务台账（独立于环境任务；
 *   包任务终态不改变环境条目实况）、profile.packageSupported（非 Linux 为 false）；
 * - children:null 契约（v0.1.1 教训）：菜单分组启用后 MenuNode.children 在叶节点
 *   为 JSON null——TS 类型如实 `T[] | null`，消费侧判空。
 */
import type { DnsProvider } from './enums'
import type {
  BootstrapStatus,
  EnvTaskAction,
  EnvTaskStatus,
  EnvType,
  PackageManager,
  PackageManagerFamily
} from './enums'

/** 通道状态（D-03 探测结论；family=null 呈现「探测不可用」） */
/** 环境来源维度（api-env-mgmt v1.14 B.2-1） */
export type EnvSource = 'external_bt' | 'standard'

export interface EnvChannel {
  family: PackageManagerFamily | null
  available: boolean
}

/** 环境全景条目（目录+实况+在途标记） */
export interface EnvItem {
  envType: EnvType
  displayName: string
  description: string
  installed: boolean | null
  version: string | null
  serviceRunning: boolean | null
  serviceEnabled: boolean | null
  unitName: string
  runningTaskId: number | null
  /** v1.14 B.2-1 环境来源维度：external_bt=外部（宝塔装）/ standard=标准版；未装或探测不可用为 null */
  source?: EnvSource | null
  /** v1.11 PHP 多版本（仅 php_fpm 条目；其余环境为 null/空数组）：已装版本升序 */
  phpVersions?: string[] | null
  /** v1.11 默认版本（已装最高；仅 php_fpm） */
  defaultPhpVersion?: string | null
  /** v1.11 是否支持并存（仅 php_fpm） */
  multiVersionSupported?: boolean | null
}

/** v1.11 按版本寻址的版本引用（profile.phpVersions[]；installed / default 标记） */
export interface EnvPhpVersionRef {
  version: string
  installed: boolean
  default: boolean
}

/** GET /env/env/list 响应 data */
export interface EnvListData {
  channel: EnvChannel
  items: EnvItem[]
  generatedAt: string
}

/** POST /env/env/install · uninstall 响应（taskId 即刻返回，D-04） */
export interface EnvTaskCreated {
  taskId: number
  action: EnvTaskAction
}

/** 任务清单项 */
export interface EnvTaskItem {
  id: number
  envType: EnvType
  action: EnvTaskAction
  status: EnvTaskStatus
  requestedBy: string
  createdAt: string
  startedAt: string | null
  finishedAt: string | null
  error: string | null
  /** 引导结果（v1.2 安装后配置就绪，D-18）：null=无引导步骤；与 status 独立。 */
  bootstrapStatus: BootstrapStatus | null
  bootstrapNote: string | null
  /** v1.11 PHP 版本任务的目标版本；环境级任务 null */
  targetVersion: string | null
}

/** GET /env/task/list 响应 data */
export interface EnvTaskListData {
  items: EnvTaskItem[]
  total: number
}

/** GET /env/task/detail 响应 data（+输出尾部） */
export interface EnvTaskDetail extends EnvTaskItem {
  outputTail: string
}

/** POST /env/service/{start,stop,restart,enable,disable} 响应 */
export interface EnvServiceOpResult {
  envType: EnvType
  unit: string
}

/** 服务动作路径段（D-09：目录环境单元限定） */
export type EnvServiceOp = 'start' | 'stop' | 'restart' | 'enable' | 'disable'

/** GET /env/env/profile */
export interface EnvConfigFileView {
  id: string
  label: string
  path: string
  exists: boolean
  /** 文件字节数（不存在为 null；v1.7 D-26 additive） */
  sizeBytes: number | null
  /** sizeBytes > 1 MiB——不可查看/编辑/保存（v1.7 D-26 additive） */
  tooLarge: boolean
}

export interface EnvSettingView {
  key: string
  label: string
  hint: string
  type: 'text' | 'number' | 'switch' | string
  value: string
  fileId: string
  options?: string[]
  /** v1.10：取值单位（大小类字段，如 M/mb）。有值时按「数字输入 + 固定 MB 后缀」渲染；
   *  0/-1/异单位等特殊形态回退文本框（value 原样进出） */
  unit?: string
}

export interface EnvProfileData {
  item: EnvItem
  hasService: boolean
  configFiles: EnvConfigFileView[]
  settings: EnvSettingView[]
  /** v1.9：该环境是否提供「包与扩展」页签（Linux 且 envType ∈ {php_fpm, python, node}；
   *  非 Linux（如 Windows 开发机）为 false，页签不渲染） */
  packageSupported: boolean
  /** v1.11：实际解析到的 PHP 版本（仅 php_fpm；其余 null） */
  phpVersion: string | null
  /** v1.11：版本引用清单（已装 / 默认标记；仅 php_fpm） */
  phpVersions: EnvPhpVersionRef[]
  /** v1.11：默认版本（已装最高；仅 php_fpm） */
  defaultPhpVersion: string | null
  /** v1.11：是否支持多版本并存（仅 php_fpm；其余环境为 null） */
  multiVersionSupported: boolean | null
  generatedAt: string
}

export interface EnvConfigFileContent {
  fileId: string
  path: string
  content: string
}

/**
 * 配置保存后的生效结果（api v1.7 D-25）：保存成功恒 code=0，生效结果只在本结构表达——
 * 生效失败时文件已保存且不回滚，界面不得把「已保存但未生效」显示成保存成功。
 * outcome/action 为编译期结果值（非枚举池条目）。
 */
export interface EnvApplyResult {
  outcome: 'applied' | 'failed' | 'skipped'
  action: 'reload' | 'restart' | null
  reason: string | null
  unit: string | null
}

/** POST /env/env/save-config-file 响应 data（v1.7 +apply；v1.12 +historyRecorded） */
export interface EnvSaveConfigFileData {
  fileId: string
  path: string
  apply: EnvApplyResult
  /** v1.12：保存成功后配置历史快照是否留存（false=未留存，不影响已保存的配置，D-40） */
  historyRecorded: boolean
}

/** POST /env/env/save-settings 响应 data（v1.7 +apply；v1.12 +historyRecorded） */
export interface EnvSaveSettingsData {
  envType: EnvType
  keys: string[]
  apply: EnvApplyResult
  /** v1.12：保存成功后配置历史快照是否留存（false=未留存，不影响已保存的配置，D-40） */
  historyRecorded: boolean
}

/** GET /env/env/versions 列表项（v1.8 +relation：服务端按版本比较给出，前端不自行推导） */
export interface EnvVersionItem {
  version: string
  current: boolean
  relation: 'newer' | 'same' | 'older' | null
}

export interface EnvVersionListData {
  envType: EnvType
  current: string
  /** C5 扩展（v1.6 additive 可空）：仓库最新版本；null=无法判断 */
  latest: string | null
  /** true=有新版本 / false=已是最新 / null=无法判断（未装、通道不可用、检测失败或超时） */
  upgradeAvailable: boolean | null
  /** 仅 upgradeAvailable=null 时非空（可读原因） */
  note: string | null
  versions: EnvVersionItem[]
}

/** GET /env/env/upgrade-check 单环境结论（C5，D-24；items 覆盖九环境，按 envType 对位） */
export interface EnvUpgradeCheckItem {
  envType: EnvType
  installed: boolean | null
  current: string | null
  latest: string | null
  upgradeAvailable: boolean | null
  note: string | null
  checkedAt: string | null
}

/** GET /env/env/upgrade-check 响应 data（查看类，失败静默不打扰列表） */
export interface EnvUpgradeCheckData {
  items: EnvUpgradeCheckItem[]
  generatedAt: string
}

/** ---- 包与扩展管理（api v1.9，D-27~D-32） ---- */

/** GET /env/package/list 的 managers[] 项（恒下发该环境的全候选集含未检出项；
 *  distro / pip 的版本不经二进制查询，为 null） */
export interface EnvPackageManager {
  manager: PackageManager
  available: boolean
  version: string | null
}

/** packages[] 项：warning=命中面板依赖包且面板实际在用时的加重警示文案（服务端单点
 *  维护，前端只呈现不复制）；未命中或没用到为 null */
export interface EnvPackageEntry {
  name: string
  version: string
  warning: string | null
}

/** GET /env/package/list 响应 data（实时查询 D-27，零台账） */
export interface EnvPackageListData {
  envType: EnvType
  /** 解析后的管理器（入参为空取该环境默认：php_fpm→distro / python→pip / node→npm） */
  manager: PackageManager
  managers: EnvPackageManager[]
  packages: EnvPackageEntry[]
  /** php_fpm 的 php -m 已加载扩展参考区；非 php_fpm 或 php CLI 缺席为 null */
  loadedExtensions: string[] | null
  /** PEP 668 标记探测结论：python 为 true/false，其余环境 null */
  externallyManaged: boolean | null
  /** 如实注记（「清单为空」「未能解析包清单输出」等）；无注记为 null */
  note: string | null
  generatedAt: string
}

/** GET /env/package/versions 的 versions[] 项（relation 相对当前已装版本，服务端比较
 *  给出——前端不自行推导；未装或比较不了为 null） */
export interface EnvPackageVersionItem {
  version: string
  relation: 'newer' | 'same' | 'older' | null
  /** v1.10：semver 带预发布段（beta/rc 等）→ 测试版，稳定版在前单独成组；其余通道恒 false */
  prerelease: boolean
}

/** GET /env/package/versions 响应 data（新→旧、≤100；联网查询，用户主动打开时才发） */
export interface EnvPackageVersionsData {
  envType: EnvType
  manager: PackageManager
  packageName: string
  /** 当前已装版本；未装或查询不到为 null（此时 relation 全部 null） */
  current: string | null
  latest: string | null
  versions: EnvPackageVersionItem[]
  /** 截取注记（可用版本超上限时说明）；无注记为 null */
  note: string | null
  generatedAt: string
}

/** 包任务清单项（env_package_task 四态机；无引导步骤——不带 bootstrap 字段） */
export interface EnvPackageTaskItem {
  id: number
  envType: EnvType
  manager: PackageManager
  action: EnvTaskAction
  packageNames: string[]
  /** 目标版本（指定版本安装/切换）；未指定为 null */
  version: string | null
  status: EnvTaskStatus
  requestedBy: string
  createdAt: string
  startedAt: string | null
  finishedAt: string | null
  error: string | null
}

/** GET /env/package-task/list 响应 data */
export interface EnvPackageTaskListData {
  items: EnvPackageTaskItem[]
  total: number
}

/** GET /env/package-task/detail 响应 data（+输出尾部） */
export interface EnvPackageTaskDetail extends EnvPackageTaskItem {
  outputTail: string
}

/** POST /env/package/{install,upgrade,uninstall} 响应（taskId 即刻返回，D-28） */
export interface EnvPackageTaskCreated {
  taskId: number
  action: EnvTaskAction
}

/** 环境主配置文件读写大小上限（api v1.7 D-26 编译期常量 1 MiB；用户可见文案写「1 MB」） */
export const ENV_CONFIG_FILE_MAX_BYTES = 1_048_576

/** 提交内容字节数（UTF-8；前端保存前拦截，服务端 AUTH_012 field=content 兜底） */
export function contentByteLength(content: string): number {
  return new TextEncoder().encode(content).length
}

/** ---- v1.11 PHP 多版本并存（D-33~D-36） ---- */

/** PHP 版本行的安装阻断原因（installBlock 编译期取值，不入字典） */
export type PhpVersionInstallBlock =
  | 'installed'
  | 'out_of_track'
  | 'unsupported_distro'
  | 'unsupported_version'
  | null

/** GET /env/php/versions 版本行 */
export interface EnvPhpVersionItem {
  version: string
  installed: boolean | null
  inTrack: boolean
  installable: boolean
  installBlock: PhpVersionInstallBlock
  serviceRunning: boolean | null
  serviceEnabled: boolean | null
  isDefault: boolean
  /** 是否仍被站点使用（读取失败 null——不虚构） */
  inUseBySites: boolean | null
  runningTaskId: number | null
}

/** GET /env/php/versions 响应 data */
export interface EnvPhpVersionsData {
  supported: boolean
  supportedReason: 'unsupported_distro' | 'channel_unavailable' | string | null
  channel: EnvChannel
  defaultVersion: string | null
  tracks: string[]
  versions: EnvPhpVersionItem[]
  generatedAt: string
}

/** POST /env/php/install 响应 data（action 按实况判定：未装=install / 已装=upgrade） */
export interface EnvPhpInstallResult {
  taskId: number
  phpVersion: string
  action: 'install' | 'upgrade'
}

/** POST /env/php/uninstall 响应 data */
export interface EnvPhpUninstallResult {
  taskId: number
  phpVersion: string
  action: 'uninstall'
}

/** DnsProvider 再导出（凭证管理在 site-mgmt 域；此处避免循环引用时直用 enums） */
export type { DnsProvider }


/** ---- v1.12 包管理增强与配置历史回看（D-37~D-40） ---- */

/** GET /env/package/upgrade-check 逐包结论（三态：true 有新版本 / false 已是最新 / null 无法判断） */
export interface EnvPackageUpdateItem {
  packageName: string
  current: string
  latest: string | null
  upgradeAvailable: boolean | null
  /** 无法判断时的原因说明（可读文案） */
  note: string | null
}

/** GET /env/package/upgrade-check 响应 data（用户主动查询；不缓存不入库） */
export interface EnvPackageUpgradeCheckData {
  envType: EnvType
  manager: PackageManager
  phpVersion: string | null
  checkedAt: string
  /** true=仅 distro 通道（基于本机包索引）；联网通道为 false */
  indexBased: boolean
  items: EnvPackageUpdateItem[]
  note: string | null
  generatedAt: string
}

/** 依赖树节点（root 与 dependencies 同构；depth 由服务端给出） */
export interface EnvPackageTreeNode {
  name: string
  version: string
  depth: number
  dependencies: EnvPackageTreeNode[]
}

/** GET /env/package/tree 响应 data（truncated/note 如实降级） */
export interface EnvPackageTreeData {
  envType: EnvType
  manager: PackageManager
  phpVersion: string | null
  root: EnvPackageTreeNode
  truncated: boolean
  note: string | null
  generatedAt: string
}

/** GET /env/config-history/list 单版本元数据（不含 content） */
export interface EnvConfigHistoryItem {
  id: number
  savedAt: string
  savedBy: string
  /** 快照来源（编译期取值，不入字典） */
  source: 'config_file' | 'settings'
  sizeBytes: number
  sha256: string
}

/** GET /env/config-history/list 响应 data（时间倒序，最多 20 条） */
export interface EnvConfigHistoryListData {
  envType: EnvType
  fileId: string
  phpVersion: string | null
  items: EnvConfigHistoryItem[]
  total: number
  generatedAt: string
}

/** GET /env/config-history/content 响应 data（只读全文 ≤1 MB） */
export interface EnvConfigHistoryContentData {
  historyId: number
  savedAt: string
  savedBy: string
  source: 'config_file' | 'settings'
  sizeBytes: number
  sha256: string
  content: string
}

/** 批量安装 / 批量升级单次包数上限（api v1.12 编译期常量 PACKAGE_BATCH_MAX=20） */
export const PACKAGE_BATCH_MAX = 20

/** 配置历史保留份数（api v1.12 编译期常量 CONFIG_HISTORY_KEEP=20） */
export const CONFIG_HISTORY_KEEP = 20
