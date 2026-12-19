/**
 * env-mgmt api 层 —— 25 Action（S7，无虚构接口）。
 * 读 11 GET 两角色（envList/envProfile/envConfigFile/envVersions/envUpgradeCheck/taskList/
 * taskDetail + 包与扩展 packageList/packageVersions/packageTaskList/packageTaskDetail，
 * ADR-018 全可看）；写 14 POST admin+CSRF（envInstall/envUninstall/envMajorUpgrade/
 * envUninstallPurge/envSaveConfigFile/envSaveSettings/service×5 + packageInstall/
 * packageUpgrade/packageUninstall）。
 */
import { request } from './http'
import type {
  EnvConfigFileContent,
  EnvListData,
  EnvPackageListData,
  EnvPackageTaskCreated,
  EnvPackageTaskDetail,
  EnvPackageTaskListData,
  EnvPackageVersionsData,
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
import type { EnvTaskStatus, EnvType, PackageManager } from '@/types/enums'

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

/** envUninstall：卸载（保守 remove；已装前置；配置和数据保留） */
export function envUninstall(envType: EnvType): Promise<EnvTaskCreated> {
  return request<EnvTaskCreated>('/env/env/uninstall', { method: 'POST', body: { envType } })
}

/** 跨大版本升级（只对 MySQL / MariaDB）。走指定版本安装，审计与普通切换分开。 */
export function envMajorUpgrade(envType: EnvType, version: string): Promise<EnvTaskCreated> {
  return request<EnvTaskCreated>('/env/env/major-upgrade', {
    method: 'POST',
    body: { envType, version }
  })
}

/** 卸载并删除这份实例的数据目录和配置。confirmName 必须是页面上的环境名。 */
export function envUninstallPurge(envType: EnvType, confirmName: string): Promise<EnvTaskCreated> {
  return request<EnvTaskCreated>('/env/env/uninstall-purge', {
    method: 'POST',
    body: { envType, confirmName }
  })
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

/** ---- 包与扩展管理（api v1.9 D-27~D-32；manager 省略=该环境默认管理器） ---- */

/** envPackageList：包清单（实时查询零台账 D-27；ENV_004/009/010） */
export function envPackageList(envType: EnvType, manager?: PackageManager): Promise<EnvPackageListData> {
  return request<EnvPackageListData>('/env/package/list', { query: { envType, manager } })
}

/** envPackageVersions：可用版本列表（联网查询 D-31——用户在安装弹窗主动打开时才发；
 *  ENV_004/009/013） */
export function envPackageVersions(
  envType: EnvType,
  packageName: string,
  manager?: PackageManager
): Promise<EnvPackageVersionsData> {
  return request<EnvPackageVersionsData>('/env/package/versions', {
    query: { envType, manager, packageName }
  })
}

/** envPackageInstall：安装单包，可指定版本（已装带 version=切换到该版本）；bun/pnpm
 *  代装同走（manager=npm、包名 bun|pnpm，D-32）。ENV_003/004/009/011 */
export function envPackageInstall(
  envType: EnvType,
  packageName: string,
  opts: { manager?: PackageManager; version?: string } = {}
): Promise<EnvPackageTaskCreated> {
  return request<EnvPackageTaskCreated>('/env/package/install', {
    method: 'POST',
    body: { envType, manager: opts.manager, packageName, version: opts.version }
  })
}

/** envPackageUpgrade：升级单包到通道最新版（已装前置 ENV_012） */
export function envPackageUpgrade(
  envType: EnvType,
  packageName: string,
  manager?: PackageManager
): Promise<EnvPackageTaskCreated> {
  return request<EnvPackageTaskCreated>('/env/package/upgrade', {
    method: 'POST',
    body: { envType, manager, packageName }
  })
}

/** envPackageUninstall：卸载单包或多选批量（≤20；逐包串行任一失败即止 D-28） */
export function envPackageUninstall(
  envType: EnvType,
  packageNames: string[],
  manager?: PackageManager
): Promise<EnvPackageTaskCreated> {
  return request<EnvPackageTaskCreated>('/env/package/uninstall', {
    method: 'POST',
    body: { envType, manager, packageNames }
  })
}

/** envPackageTaskList：包任务台账（envType/manager/status 筛选 + 分页） */
export function envPackageTaskList(q: {
  envType?: EnvType
  manager?: PackageManager
  status?: EnvTaskStatus
  page?: number
  pageSize?: number
}): Promise<EnvPackageTaskListData> {
  return request<EnvPackageTaskListData>('/env/package-task/list', {
    query: {
      envType: q.envType,
      manager: q.manager,
      status: q.status,
      page: q.page,
      pageSize: q.pageSize
    }
  })
}

/** envPackageTaskDetail：单包任务详情（输出尾部排障） */
export function envPackageTaskDetail(taskId: number): Promise<EnvPackageTaskDetail> {
  return request<EnvPackageTaskDetail>('/env/package-task/detail', { query: { taskId } })
}
