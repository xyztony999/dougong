/**
 * env-mgmt API 类型 —— 与 api-env-mgmt.md v1.8 4.1.4 对齐（唯一事实源）。
 * - 环境条目为实时探测投影（D-01/I-06 三态）：installed=null 仅条目级探测真错误
 *   （通道级不可用由 channel.available=false 页头横幅承载）；false=未装（含包名不在
 *   包数据库形态，D-14）；服务状态经 systemd 单元查询；
 * - env_install_task 四态任务台账（⚠️A3）：running 态详情 5s 轮询终态即停；
 * - v0.7 增量：C5 新版本检测（upgrade-check / versions 扩展）、保存生效结果 apply
 *   （D-25）、配置文件大小上限 tooLarge/sizeBytes（D-26）、versions[].relation（D-23 v1.8）；
 * - children:null 契约（v0.1.1 教训）：菜单分组启用后 MenuNode.children 在叶节点
 *   为 JSON null——TS 类型如实 `T[] | null`，消费侧判空。
 */
import type { DnsProvider } from './enums'
import type { BootstrapStatus, EnvTaskAction, EnvTaskStatus, EnvType, PackageManagerFamily } from './enums'

/** 通道状态（D-03 探测结论；family=null 呈现「探测不可用」） */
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
}

export interface EnvProfileData {
  item: EnvItem
  hasService: boolean
  configFiles: EnvConfigFileView[]
  settings: EnvSettingView[]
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

/** POST /env/env/save-config-file 响应 data（v1.7 +apply） */
export interface EnvSaveConfigFileData {
  fileId: string
  path: string
  apply: EnvApplyResult
}

/** POST /env/env/save-settings 响应 data（v1.7 +apply） */
export interface EnvSaveSettingsData {
  envType: EnvType
  keys: string[]
  apply: EnvApplyResult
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

/** 环境主配置文件读写大小上限（api v1.7 D-26 编译期常量 1 MiB；用户可见文案写「1 MB」） */
export const ENV_CONFIG_FILE_MAX_BYTES = 1_048_576

/** 提交内容字节数（UTF-8；前端保存前拦截，服务端 AUTH_012 field=content 兜底） */
export function contentByteLength(content: string): number {
  return new TextEncoder().encode(content).length
}

/** DnsProvider 再导出（凭证管理在 site-mgmt 域；此处避免循环引用时直用 enums） */
export type { DnsProvider }
