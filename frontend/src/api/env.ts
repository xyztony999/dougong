/**
 * env-mgmt api 层 —— 16 Action 与 api-env-mgmt.md v1.8 4.1.4 一一对应（S7，无虚构接口）。
 * 读 7 GET 两角色（envList/envProfile/envConfigFile/envVersions/envUpgradeCheck/taskList/
 * taskDetail，ADR-018 全可看）；写 9 POST admin+CSRF（envInstall/envUninstall/
 * envSaveConfigFile/envSaveSettings/service×5）。
 */
import { request } from './http'
import type {
  EnvConfigFileContent,
  EnvListData,
  EnvProfileData,
  EnvSaveConfigFileData,
  EnvSaveSettingsData,
  EnvServiceOp,
  EnvServiceOpResult,
  EnvTaskCreated,
  EnvTaskDetail,
  EnvTaskListData,
  EnvUpgradeCheckData,
  EnvVersionListData
} from '@/types/env'
import type { EnvTaskStatus, EnvType } from '@/types/enums'

/** envList：环境全景（目录+实况+通道状态；实时探测 D-01 无缓存） */
export function envList(): Promise<EnvListData> {
  return request<EnvListData>('/env/env/list')
}

/** envUpgradeCheck：全部已装环境的新版本检测结论（C5，D-24；只读本机包索引、
 *  服务端缓存 600s；列表页在 envList 返回后异步调用，失败静默不打扰列表） */
export function envUpgradeCheck(): Promise<EnvUpgradeCheckData> {
  return request<EnvUpgradeCheckData>('/env/env/upgrade-check')
}

/** envInstall：安装/升级（已装=升级幂等 D-05；异步任务 D-04；ENV_001/002/003）
 * version 可选：指定仓库版本（切换版本走同一通道，D-23） */
export function envInstall(envType: EnvType, version?: string): Promise<EnvTaskCreated> {
  return request<EnvTaskCreated>('/env/env/install', {
    method: 'POST',
    body: version ? { envType, version } : { envType }
  })
}

export function envProfile(envType: EnvType): Promise<EnvProfileData> {
  return request<EnvProfileData>('/env/env/profile', { query: { envType } })
}

export function envConfigFile(envType: EnvType, fileId: string): Promise<EnvConfigFileContent> {
  return request<EnvConfigFileContent>('/env/env/config-file', { query: { envType, fileId } })
}

/** envSaveConfigFile：保存环境主配置文件全文（校验失败还原 ENV_008；响应带生效结果
 *  apply——保存成功恒 code=0，生效失败不回滚文件，D-25） */
export function envSaveConfigFile(
  envType: EnvType,
  fileId: string,
  content: string
): Promise<EnvSaveConfigFileData> {
  return request<EnvSaveConfigFileData>('/env/env/save-config-file', {
    method: 'POST',
    body: { envType, fileId, content }
  })
}

/** envSaveSettings：保存常用设置（清单驱动整行替换 D-22；响应带生效结果 apply，D-25） */
export function envSaveSettings(
  envType: EnvType,
  values: Record<string, string>
): Promise<EnvSaveSettingsData> {
  return request<EnvSaveSettingsData>('/env/env/save-settings', {
    method: 'POST',
    body: { envType, values }
  })
}

/** envVersions：仓库版本列表 + 新版本检测结论（latest/upgradeAvailable/note C5 additive；
 *  versions[].relation 服务端按版本比较给出，v1.8 W-10） */
export function envVersions(envType: EnvType): Promise<EnvVersionListData> {
  return request<EnvVersionListData>('/env/env/versions', { query: { envType } })
}

/** envUninstall：卸载（保守 remove D-07；已装前置 ENV_004；强确认归前端） */
export function envUninstall(envType: EnvType): Promise<EnvTaskCreated> {
  return request<EnvTaskCreated>('/env/env/uninstall', { method: 'POST', body: { envType } })
}

/** envTaskList：任务台账（envType/status 筛选 + 分页） */
export function envTaskList(q: {
  envType?: EnvType
  status?: EnvTaskStatus
  page?: number
  pageSize?: number
}): Promise<EnvTaskListData> {
  return request<EnvTaskListData>('/env/task/list', { query: { envType: q.envType, status: q.status, page: q.page, pageSize: q.pageSize } })
}

/** envTaskDetail：单任务详情（输出尾部排障，D-08） */
export function envTaskDetail(taskId: number): Promise<EnvTaskDetail> {
  return request<EnvTaskDetail>('/env/task/detail', { query: { taskId } })
}

/** envServiceOp：服务启停/自启（SysdGateway 复用 D-09；ENV_004/006） */
export function envServiceOp(op: EnvServiceOp, envType: EnvType): Promise<EnvServiceOpResult> {
  return request<EnvServiceOpResult>(`/env/service/${op}`, { method: 'POST', body: { envType } })
}
