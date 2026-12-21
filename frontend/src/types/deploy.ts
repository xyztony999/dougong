/**
 * app-mgmt 一键部署类型（api-app-mgmt.md v1.8 增量 v1.7 + v1.8 逐字段对齐）。
 *
 * 路径统一收在 /app/deploy/* 三段式（旧 v0.8 的 /deploy/templates、/deploy/up 已删除）。
 * 凭证只在创建响应 DeployAppCreateData 中出现一次，前端不持久化、不回填列表。
 * v1.8（v0.8.1 B2 一键部署增强）：模板 +source/composeContent + 自定义模板 3 个写接口；
 * 已部署应用 +image/templateImage/upgradeAvailable/runningTaskId/memoryLimitMb/cpuLimit；
 * 修改配置 / 升级 / 备份 / 备份记录 / 任务记录 8 个新接口（D-25~D-28）。
 */

/** 模板分类（DeployTemplateItem.category）：blog / cloud / code / knowledge / tools / custom */
export type DeployTemplateCategory = 'blog' | 'cloud' | 'code' | 'knowledge' | 'tools' | 'custom'

/** 模板来源（deploy_template_source 入池枚举）：内置 / 自定义 */
export type DeployTemplateSource = 'builtin' | 'custom'

/** GET /app/deploy/templates 条目（§B DeployTemplateItem v1.8） */
export interface DeployTemplateItem {
  id: string
  name: string
  summary: string
  description: string
  category: DeployTemplateCategory
  image: string
  containerPort: number
  defaultHostPort: number
  requiresDatabase: boolean
  /** requiresDatabase=true 时为 'mysql'（MySQL/MariaDB 族）；否则空串 */
  databaseEngine: '' | 'mysql'
  /** 模板来源（v1.8）：builtin 内置 / custom 自定义 */
  source: DeployTemplateSource
  /** 自定义模板的 compose 原文（内置模板不下发） */
  composeContent?: string
}

/** POST /app/deploy/template-create 请求体（D-23；template-update 同形状，slug 作为寻址键不可改） */
export interface DeployTemplateSaveRequest {
  slug: string
  name: string
  description?: string
  category?: DeployTemplateCategory
  containerPort: number
  defaultHostPort: number
  requiresDatabase: boolean
  databaseEngine?: '' | 'mysql'
  image?: string
  composeContent: string
}

/** POST /app/deploy/template-create · template-update 成功 data */
export interface DeployTemplateSaveData {
  template: DeployTemplateItem
}

/** POST /app/deploy/template-delete 成功 data */
export interface DeployTemplateDeleteData {
  slug: string
  deleted: boolean
}

/** QD_013 data（自定义模板保存校验链失败的三个定位字段） */
export interface DeployTemplateContentErrorData {
  reason: 'syntax' | 'docker_unavailable' | 'placeholder' | 'guard' | 'builtin' | string
  detail?: string
  hits?: Array<string | { rule?: string; line?: number }>
}

/** QD_015 data：模板仍被已部署应用引用 */
export interface DeployTemplateInUseData {
  apps?: string[]
}

export interface DeployTemplateListData {
  items: DeployTemplateItem[]
}

/** deploy_app_status（04-business-enum.md 入池） */
export type DeployAppStatus = 'running' | 'partial' | 'stopped' | 'missing' | 'unavailable'

export interface DeployAppContainers {
  total: number
  running: number
}

/** GET /app/deploy/apps 条目（§B DeployedAppItem；列表不含任何密码） */
export interface DeployedAppItem {
  project: string
  templateId: string
  templateName: string
  directory: string
  hostPort: number
  domain: string
  https: boolean
  siteId: string
  dbInstanceId: number | null
  dbName: string
  dbUser: string
  status: DeployAppStatus
  containers: DeployAppContainers
  /** domain 非空时 http(s)://<domain>；否则空串（前端显示 http://<当前主机>:<port>） */
  accessUrl: string
  createdBy: string
  createdAt: string
  /** 记录部署镜像（v1.8；空串=未知） */
  image: string
  /** 模板当前镜像（v1.8；未知 / 空串） */
  templateImage: string
  /** 有新版本：templateImage ≠ "" ∧ templateImage ≠ image（v1.8，仅离线比对） */
  upgradeAvailable: boolean
  /** 该应用在途 deploy_app_task 的 id（null=无在途；用于禁用操作入口与展示进度） */
  runningTaskId: number | null
  /** 内存上限（MB；null=未设置，后端 0→null） */
  memoryLimitMb: number | null
  /** CPU 上限（null=未设置，后端空串→null） */
  cpuLimit: string | null
}

export interface DeployAppListData {
  items: DeployedAppItem[]
  generatedAt: string
}

/** GET /app/deploy/logs 响应 data（§B） */
export interface DeployAppLogsData {
  lines: string[]
  generatedAt: string
}

/** POST /app/deploy/create 请求体（§B req） */
export interface DeployAppCreateRequest {
  templateId: string
  directory: string
  hostPort: number
  domain?: string
  https?: boolean
  dbInstanceId?: number
  memoryLimitMb?: number
  cpuLimit?: number
}

/** 创建响应中的数据库凭证（需要数据库的模板返回） */
export interface DeployDatabaseCredentials {
  /** 固定 "host.docker.internal"（容器内连接宿主机） */
  host: string
  /** 数据库实例端口 */
  port: number
  name: string
  user: string
  password: string
}

/** 创建响应中的管理员凭证（仅 Nextcloud 返回） */
export interface DeployAdminCredentials {
  username: string
  password: string
}

export interface DeployCredentials {
  database?: DeployDatabaseCredentials
  admin?: DeployAdminCredentials
}

/** 创建成功但附带提示（https_no_certificate / https_attach_failed 等） */
export interface DeployWarning {
  kind: string
  message: string
}

/** POST /app/deploy/create 成功 data（§B） */
export interface DeployAppCreateData {
  app: DeployedAppItem
  credentials?: DeployCredentials
  warnings: DeployWarning[]
}

export type DeployAppAction = 'start' | 'stop' | 'restart'

/** POST /app/deploy/start | stop | restart 请求体 */
export interface DeployAppActionRequest {
  project: string
}

/** POST /app/deploy/start | stop | restart 成功 data */
export interface DeployAppActionData {
  project: string
  action: DeployAppAction
  done: boolean
}

/** POST /app/deploy/remove 请求体（deleteData 默认 false） */
export interface DeployAppRemoveRequest {
  project: string
  deleteData?: boolean
}

/** POST /app/deploy/remove 成功 data */
export interface DeployAppRemoveData {
  project: string
  removed: boolean
  dataDeleted: boolean
  siteRemoved: boolean
  databaseRemoved: boolean
}

/** ---- v1.8 一键部署增强（D-25~D-28） ---- */

/**
 * POST /app/deploy/update 请求体（D-25）：可改访问端口 / 域名 / HTTPS / 内存 / CPU 上限。
 * 清空上限时送 0（与记录列哨兵值一致：memory_limit_mb 0 / cpu_limit 空串=未设置）。
 */
export interface DeployAppUpdateRequest {
  project: string
  hostPort?: number
  domain?: string
  https?: boolean
  memoryLimitMb?: number
  cpuLimit?: number
}

/** POST /app/deploy/update 成功 data（D-25） */
export interface DeployAppUpdateData {
  project: string
  changed: string[]
  warnings: DeployWarning[]
  siteId: string | null
  updatedAt: string
}

/** POST /app/deploy/upgrade 请求体（D-26 异步任务） */
export interface DeployAppUpgradeRequest {
  project: string
}

/** POST /app/deploy/upgrade 成功 data */
export interface DeployAppUpgradeData {
  taskId: number
  action: 'upgrade'
}

/** POST /app/deploy/backup 请求体（D-27 异步任务；includeData 默认 false） */
export interface DeployAppBackupRequest {
  project: string
  includeData?: boolean
}

/** POST /app/deploy/backup 成功 data */
export interface DeployAppBackupData {
  taskId: number
  backupId: number
  action: 'backup'
}

/** 备份状态（复用 app_task_status 取值域中的三态：running / succeeded / failed） */
export type DeployBackupStatus = 'running' | 'succeeded' | 'failed'

/** GET /app/deploy/backups 条目（D-27 ⑤；不含 file_path 绝对路径） */
export interface DeployBackupItem {
  id: number
  project: string
  taskId: number | null
  fileName: string
  sizeBytes: number
  hasData: boolean
  hasDatabase: boolean
  status: DeployBackupStatus
  createdBy: string
  createdAt: string
}

export interface DeployAppBackupsData {
  items: DeployBackupItem[]
  generatedAt: string
}

/** POST /app/deploy/backup-delete 成功 data */
export interface DeployAppBackupDeleteData {
  backupId: number
  deleted: boolean
}

/** 已部署应用任务动作（deploy_app_task_action 入池）：upgrade / backup */
export type DeployAppTaskAction = 'upgrade' | 'backup'

/** 已部署应用任务状态（app_task_status 取值域复用）：pending / running / succeeded / failed */
export type DeployAppTaskStatus = 'pending' | 'running' | 'succeeded' | 'failed'

/** GET /app/deploy/task-list 条目（D-28 ①；最近 100 条） */
export interface DeployAppTaskItem {
  id: number
  project: string
  action: DeployAppTaskAction
  status: DeployAppTaskStatus
  requestedBy: string
  createdAt: string
  startedAt: string | null
  finishedAt: string | null
  errorCode: string | null
  reason: string | null
  durationMs: number | null
}

export interface DeployAppTaskListData {
  items: DeployAppTaskItem[]
  total: number
}

/** GET /app/deploy/task-detail 响应 data（D-28 ②；备份任务带关联备份） */
export interface DeployAppTaskDetail extends DeployAppTaskItem {
  outputTail: string
  backup?: {
    backupId: number
    fileName: string
    sizeBytes: number
  }
}

/** QD_016 data：在途任务互斥（taskId / action） */
export interface DeployTaskInFlightData {
  taskId?: number
  action?: string
}
