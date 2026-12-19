/**
 * app-mgmt 一键部署类型（api-app-mgmt.md v1.7 增量 v1.7 §B 逐字段对齐）。
 *
 * 路径统一收在 /app/deploy/* 三段式（旧 v0.8 的 /deploy/templates、/deploy/up 已删除）。
 * 凭证只在创建响应 DeployAppCreateData 中出现一次，前端不持久化、不回填列表。
 */

/** 模板分类（DeployTemplateItem.category）：blog / cloud / code / knowledge */
export type DeployTemplateCategory = 'blog' | 'cloud' | 'code' | 'knowledge'

/** GET /app/deploy/templates 条目（§B DeployTemplateItem） */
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
