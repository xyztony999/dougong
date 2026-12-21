/**
 * app-mgmt 一键部署 api 层 —— 19 Action 与 api-app-mgmt.md v1.8 增量 v1.7 + v1.8 一一对应（S7）。
 *
 * 路径统一收在 /app/deploy/* 三段式：读 6 GET（templates / apps / logs / backups / task-list /
 * task-detail，admin+readonly）+ 1 GET admin 专属（backup-download）；写 12 POST（create /
 * start / stop / restart / remove + template-create / template-update / template-delete /
 * update / upgrade / backup / backup-delete，admin 专属 + CSRF——http.ts 统一注入 X-CSRF-Token）。
 * 旧 v0.8 的 /deploy/templates、/deploy/up 已删除不留（前后端同版本发布）。
 * 函数名 = PageSpec 第 2 节 Action 名。
 */
import type {
  DeployAppActionData,
  DeployAppActionRequest,
  DeployAppBackupData,
  DeployAppBackupDeleteData,
  DeployAppBackupsData,
  DeployAppCreateData,
  DeployAppCreateRequest,
  DeployAppListData,
  DeployAppLogsData,
  DeployAppRemoveData,
  DeployAppRemoveRequest,
  DeployAppTaskDetail,
  DeployAppTaskListData,
  DeployAppUpgradeData,
  DeployAppUpdateData,
  DeployAppUpdateRequest,
  DeployTemplateDeleteData,
  DeployTemplateListData,
  DeployTemplateSaveData,
  DeployTemplateSaveRequest
} from '@/types/deploy'
import { downloadFile, request } from './http'

export type * from '@/types/deploy'

/** deployTemplateList：模板目录（16 内置 + 自定义；两角色；category 可选筛选） */
export function deployTemplateList(category?: string): Promise<DeployTemplateListData> {
  return request<DeployTemplateListData>('/app/deploy/templates', { query: { category } })
}

/** deployAppList：已部署应用清单 + 实时状态（两角色） */
export function deployAppList(): Promise<DeployAppListData> {
  return request<DeployAppListData>('/app/deploy/apps')
}

/** deployAppLogs：已部署应用日志尾部（两角色；query project 必填、tail 缺省 500，1~2000） */
export function deployAppLogs(project: string, tail?: number): Promise<DeployAppLogsData> {
  return request<DeployAppLogsData>('/app/deploy/logs', { query: { project, tail } })
}

/** deployAppCreate：一键部署应用（admin+CSRF；凭证仅在响应返回一次，不落库） */
export function deployAppCreate(req: DeployAppCreateRequest): Promise<DeployAppCreateData> {
  return request<DeployAppCreateData>('/app/deploy/create', { method: 'POST', body: req })
}

/** deployAppStart：启动已部署应用（compose up -d；admin+CSRF） */
export function deployAppStart(req: DeployAppActionRequest): Promise<DeployAppActionData> {
  return request<DeployAppActionData>('/app/deploy/start', { method: 'POST', body: req })
}

/** deployAppStop：停止已部署应用（compose stop，保留容器与数据；admin+CSRF） */
export function deployAppStop(req: DeployAppActionRequest): Promise<DeployAppActionData> {
  return request<DeployAppActionData>('/app/deploy/stop', { method: 'POST', body: req })
}

/** deployAppRestart：重启已部署应用（compose restart；admin+CSRF） */
export function deployAppRestart(req: DeployAppActionRequest): Promise<DeployAppActionData> {
  return request<DeployAppActionData>('/app/deploy/restart', { method: 'POST', body: req })
}

/** deployAppRemove：移除已部署应用（可选 deleteData 删除数据；admin+CSRF） */
export function deployAppRemove(req: DeployAppRemoveRequest): Promise<DeployAppRemoveData> {
  return request<DeployAppRemoveData>('/app/deploy/remove', { method: 'POST', body: req })
}

/** deployTemplateCreate：新建自定义模板（保存校验链 + 安全守卫；admin+CSRF） */
export function deployTemplateCreate(req: DeployTemplateSaveRequest): Promise<DeployTemplateSaveData> {
  return request<DeployTemplateSaveData>('/app/deploy/template-create', { method: 'POST', body: req })
}

/** deployTemplateUpdate：编辑自定义模板（slug 不可改；重新走校验链；admin+CSRF） */
export function deployTemplateUpdate(req: DeployTemplateSaveRequest): Promise<DeployTemplateSaveData> {
  return request<DeployTemplateSaveData>('/app/deploy/template-update', { method: 'POST', body: req })
}

/** deployTemplateDelete：删除自定义模板（被引用 → QD_015；admin+CSRF） */
export function deployTemplateDelete(slug: string): Promise<DeployTemplateDeleteData> {
  return request<DeployTemplateDeleteData>('/app/deploy/template-delete', {
    method: 'POST',
    body: { slug }
  })
}

/** deployAppUpdate：修改已部署应用配置（同步重建容器；admin+CSRF） */
export function deployAppUpdate(req: DeployAppUpdateRequest): Promise<DeployAppUpdateData> {
  return request<DeployAppUpdateData>('/app/deploy/update', { method: 'POST', body: req })
}

/** deployAppUpgrade：升级已部署应用（异步任务；admin+CSRF） */
export function deployAppUpgrade(project: string): Promise<DeployAppUpgradeData> {
  return request<DeployAppUpgradeData>('/app/deploy/upgrade', {
    method: 'POST',
    body: { project }
  })
}

/** deployAppBackup：备份已部署应用（异步任务；includeData 默认 false；admin+CSRF） */
export function deployAppBackup(project: string, includeData?: boolean): Promise<DeployAppBackupData> {
  return request<DeployAppBackupData>('/app/deploy/backup', {
    method: 'POST',
    body: { project, includeData }
  })
}

/** deployAppBackups：备份记录清单（两角色；project 可选筛选） */
export function deployAppBackups(project?: string): Promise<DeployAppBackupsData> {
  return request<DeployAppBackupsData>('/app/deploy/backups', { query: { project } })
}

/** deployAppBackupDelete：删除备份（归档文件 + 记录；admin+CSRF） */
export function deployAppBackupDelete(backupId: number): Promise<DeployAppBackupDeleteData> {
  return request<DeployAppBackupDeleteData>('/app/deploy/backup-delete', {
    method: 'POST',
    body: { backupId }
  })
}

/** deployAppBackupDownload：流式下载备份归档（仅管理员；失败 QD_017 走包络错误通道） */
export function deployAppBackupDownload(backupId: number): Promise<{ blob: Blob; filename: string | null }> {
  return downloadFile('/app/deploy/backup-download', { backupId })
}

/** deployAppTaskList：升级 / 备份任务台账（两角色；project/action/status 筛选 + 分页） */
export function deployAppTaskList(q: {
  project?: string
  action?: string
  status?: string
  page?: number
  pageSize?: number
} = {}): Promise<DeployAppTaskListData> {
  return request<DeployAppTaskListData>('/app/deploy/task-list', {
    query: {
      project: q.project,
      action: q.action,
      status: q.status,
      page: q.page,
      pageSize: q.pageSize
    }
  })
}

/** deployAppTaskDetail：任务详情（两角色；输出尾部 + 关联备份） */
export function deployAppTaskDetail(taskId: number): Promise<DeployAppTaskDetail> {
  return request<DeployAppTaskDetail>('/app/deploy/task-detail', { query: { taskId } })
}
