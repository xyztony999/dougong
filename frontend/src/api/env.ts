/**
 * env-mgmt api 层 —— 31 Action（S7，无虚构接口；v1.12 包管理增强与配置历史回看 +5 GET）。
 * 读 17 GET 两角色（envList/envProfile/envConfigFile/envVersions/envUpgradeCheck/taskList/
 * taskDetail + 包与扩展 packageList/packageVersions/packageUpgradeCheck/packageTree/
 * packageTaskList/packageTaskDetail + PHP 版本 envPhpVersions + 配置历史 configHistoryList/
 * configHistoryContent，ADR-018 全可看；packageExport 为下载类仅 admin）；写 14 POST admin+CSRF
 * （envInstall/envUninstall/envMajorUpgrade/envUninstallPurge/envSaveConfigFile/envSaveSettings/
 * service×5 + packageInstall/packageUpgrade/packageUninstall + PHP 版本 envPhpInstall/envPhpUninstall）。
 * v1.11 按版本寻址（D-36）：php_fpm 的 profile / config-file / save-config-file /
 * save-settings / package* / service* / config-history 均带可选 phpVersion。
 * v1.12（D-37~D-40）：批量安装/升级（packageNames，≤20，与 packageName 二选一、禁带 version）、
 * pecl 通道（manager=pecl）、导出 CSV 流下载、配置历史只读回看。
 */
import { downloadFile, request } from './http'
import type {
  EnvConfigFileContent,
  EnvConfigHistoryContentData,
  EnvConfigHistoryListData,
  EnvListData,
  EnvPackageListData,
  EnvPackageTaskCreated,
  EnvPackageTaskDetail,
  EnvPackageTaskListData,
  EnvPackageTreeData,
  EnvPackageUpgradeCheckData,
  EnvPackageVersionsData,
  EnvPhpInstallResult,
  EnvPhpUninstallResult,
  EnvPhpVersionsData,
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

/** envProfile：环境设置页概要（v1.11 php_fpm 可带 phpVersion 按版本寻址，缺省=默认版本） */
export function envProfile(envType: EnvType, phpVersion?: string): Promise<EnvProfileData> {
  return request<EnvProfileData>('/env/env/profile', { query: { envType, phpVersion } })
}

export function envConfigFile(
  envType: EnvType,
  fileId: string,
  phpVersion?: string
): Promise<EnvConfigFileContent> {
  return request<EnvConfigFileContent>('/env/env/config-file', {
    query: { envType, fileId, phpVersion }
  })
}

/** envSaveConfigFile：保存环境主配置文件全文（校验失败还原 ENV_008；响应带生效结果
 *  apply——保存成功恒 code=0，生效失败不回滚文件，D-25） */
export function envSaveConfigFile(
  envType: EnvType,
  fileId: string,
  content: string,
  phpVersion?: string
): Promise<EnvSaveConfigFileData> {
  return request<EnvSaveConfigFileData>('/env/env/save-config-file', {
    method: 'POST',
    body: { envType, fileId, content, phpVersion }
  })
}

/** envSaveSettings：保存常用设置（清单驱动整行替换 D-22；响应带生效结果 apply，D-25） */
export function envSaveSettings(
  envType: EnvType,
  values: Record<string, string>,
  phpVersion?: string
): Promise<EnvSaveSettingsData> {
  return request<EnvSaveSettingsData>('/env/env/save-settings', {
    method: 'POST',
    body: { envType, values, phpVersion }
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

/** envServiceOp：服务启停/自启（SysdGateway 复用 D-09；ENV_004/006；v1.11 phpVersion 指定版本单元） */
export function envServiceOp(
  op: EnvServiceOp,
  envType: EnvType,
  phpVersion?: string
): Promise<EnvServiceOpResult> {
  return request<EnvServiceOpResult>(`/env/service/${op}`, {
    method: 'POST',
    body: { envType, phpVersion }
  })
}

/** ---- PHP 多版本并存（api v1.11 D-33~D-35） ---- */

/** envPhpVersions：PHP 版本清单（零台账投影；轨道 ∪ 发行版自带 ∪ 实况检出的轨道外版本；两角色） */
export function envPhpVersions(): Promise<EnvPhpVersionsData> {
  return request<EnvPhpVersionsData>('/env/php/versions')
}

/** envPhpInstall：并存安装 / 升级指定 PHP 版本（异步任务 +target_version；admin+CSRF） */
export function envPhpInstall(phpVersion: string): Promise<EnvPhpInstallResult> {
  return request<EnvPhpInstallResult>('/env/php/install', {
    method: 'POST',
    body: { phpVersion }
  })
}

/** envPhpUninstall：卸载指定 PHP 版本（三重守卫硬阻断 ENV_015；admin+CSRF） */
export function envPhpUninstall(phpVersion: string): Promise<EnvPhpUninstallResult> {
  return request<EnvPhpUninstallResult>('/env/php/uninstall', {
    method: 'POST',
    body: { phpVersion }
  })
}

/** ---- 包与扩展管理（api v1.9 D-27~D-32；manager 省略=该环境默认管理器；v1.11 distro 可带 phpVersion） ---- */

/** envPackageList：包清单（实时查询零台账 D-27；ENV_004/009/010） */
export function envPackageList(
  envType: EnvType,
  manager?: PackageManager,
  phpVersion?: string
): Promise<EnvPackageListData> {
  return request<EnvPackageListData>('/env/package/list', { query: { envType, manager, phpVersion } })
}

/** envPackageVersions：可用版本列表（联网查询 D-31——用户在安装弹窗主动打开时才发；
 *  ENV_004/009/013） */
export function envPackageVersions(
  envType: EnvType,
  packageName: string,
  manager?: PackageManager,
  phpVersion?: string
): Promise<EnvPackageVersionsData> {
  return request<EnvPackageVersionsData>('/env/package/versions', {
    query: { envType, manager, packageName, phpVersion }
  })
}

/** envPackageInstall：安装单包，可指定版本（已装带 version=切换到该版本）；bun/pnpm
 *  代装同走（manager=npm、包名 bun|pnpm，D-32）。ENV_003/004/009/011 */
export function envPackageInstall(
  envType: EnvType,
  packageName: string,
  opts: { manager?: PackageManager; version?: string; phpVersion?: string } = {}
): Promise<EnvPackageTaskCreated> {
  return request<EnvPackageTaskCreated>('/env/package/install', {
    method: 'POST',
    body: { envType, manager: opts.manager, packageName, version: opts.version, phpVersion: opts.phpVersion }
  })
}

/** envPackageUpgrade：升级单包到通道最新版（已装前置 ENV_012） */
export function envPackageUpgrade(
  envType: EnvType,
  packageName: string,
  manager?: PackageManager,
  phpVersion?: string
): Promise<EnvPackageTaskCreated> {
  return request<EnvPackageTaskCreated>('/env/package/upgrade', {
    method: 'POST',
    body: { envType, manager, packageName, phpVersion }
  })
}

/** envPackageUninstall：卸载单包或多选批量（≤20；逐包串行任一失败即止 D-28） */
export function envPackageUninstall(
  envType: EnvType,
  packageNames: string[],
  manager?: PackageManager,
  phpVersion?: string
): Promise<EnvPackageTaskCreated> {
  return request<EnvPackageTaskCreated>('/env/package/uninstall', {
    method: 'POST',
    body: { envType, manager, packageNames, phpVersion }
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


/** ---- v1.12 包管理增强与配置历史回看（api-env-mgmt.md v1.12，D-37~D-40） ---- */

/** envPackageUpgradeCheck：包更新检测（用户主动查询，不缓存不入库；ENV_009/ENV_016/ENV_018） */
export function envPackageUpgradeCheck(
  envType: EnvType,
  manager?: PackageManager,
  phpVersion?: string
): Promise<EnvPackageUpgradeCheckData> {
  return request<EnvPackageUpgradeCheckData>('/env/package/upgrade-check', {
    query: { envType, manager, phpVersion }
  })
}

/** envPackageTree：依赖树（只读，按需查询；truncated/note 如实降级；ENV_012/ENV_017） */
export function envPackageTree(
  envType: EnvType,
  packageName: string,
  manager?: PackageManager,
  phpVersion?: string
): Promise<EnvPackageTreeData> {
  return request<EnvPackageTreeData>('/env/package/tree', {
    query: { envType, manager, packageName, phpVersion }
  })
}

/**
 * envPackageExport：包清单 CSV 流式下载（admin 专属；GET 无 CSRF；写审计 env_package_exported）。
 * 失败（清单查询失败/通道不可用）以 JSON 包络返回 ENV_009/ENV_010（downloadFile 统一分流）。
 */
export async function envPackageExport(
  envType: EnvType,
  manager?: PackageManager,
  phpVersion?: string
): Promise<void> {
  const { blob, filename } = await downloadFile('/env/package/export', {
    envType,
    manager,
    phpVersion
  })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename ?? `dougong-packages-${envType}.csv`
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

/** envPackageBatchInstall：批量安装（packageNames 1~20，不指定版本；POST+CSRF；ENV_011/016） */
export function envPackageBatchInstall(
  envType: EnvType,
  packageNames: string[],
  opts: { manager?: PackageManager; phpVersion?: string } = {}
): Promise<EnvPackageTaskCreated> {
  return request<EnvPackageTaskCreated>('/env/package/install', {
    method: 'POST',
    body: { envType, manager: opts.manager, packageNames, phpVersion: opts.phpVersion }
  })
}

/** envPackageBatchUpgrade：批量升级所选（≤20；前置全部已装；POST+CSRF；ENV_012/ENV_016） */
export function envPackageBatchUpgrade(
  envType: EnvType,
  packageNames: string[],
  manager?: PackageManager,
  phpVersion?: string
): Promise<EnvPackageTaskCreated> {
  return request<EnvPackageTaskCreated>('/env/package/upgrade', {
    method: 'POST',
    body: { envType, manager, packageNames, phpVersion }
  })
}

/** envConfigHistoryList：配置历史版本清单（时间倒序最多 20 条元数据；两角色可看） */
export function envConfigHistoryList(
  envType: EnvType,
  fileId: string,
  phpVersion?: string
): Promise<EnvConfigHistoryListData> {
  return request<EnvConfigHistoryListData>('/env/config-history/list', {
    query: { envType, fileId, phpVersion }
  })
}

/** envConfigHistoryContent：配置历史单版本内容（只读 ≤1 MB；ENV_019=不存在/不匹配） */
export function envConfigHistoryContent(
  envType: EnvType,
  fileId: string,
  historyId: number,
  phpVersion?: string
): Promise<EnvConfigHistoryContentData> {
  return request<EnvConfigHistoryContentData>('/env/config-history/content', {
    query: { envType, fileId, historyId, phpVersion }
  })
}
