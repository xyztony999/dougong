/**
 * app-mgmt 一键部署 api 层 —— 8 Action 与 api-app-mgmt.md v1.7 增量 v1.7 §B 一一对应（S7）。
 *
 * 路径统一收在 /app/deploy/* 三段式：读 3 GET（templates / apps / logs，admin+readonly）；
 * 写 5 POST（create / start / stop / restart / remove，admin 专属 + CSRF——http.ts 统一注入
 * X-CSRF-Token）。旧 v0.8 的 /deploy/templates、/deploy/up 已删除不留（前后端同版本发布）。
 * 函数名 = PageSpec 第 2 节 Action 名。
 */
import type {
  DeployAppActionData,
  DeployAppActionRequest,
  DeployAppCreateData,
  DeployAppCreateRequest,
  DeployAppListData,
  DeployAppLogsData,
  DeployAppRemoveData,
  DeployAppRemoveRequest,
  DeployTemplateListData
} from '@/types/deploy'
import { request } from './http'

export type * from '@/types/deploy'

/** deployTemplateList：内置应用模板目录（8 个，固定顺序；两角色） */
export function deployTemplateList(): Promise<DeployTemplateListData> {
  return request<DeployTemplateListData>('/app/deploy/templates')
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
