/**
 * migration api 层 —— 13 个接口与 api-migration.md v1.0 一一对应（S7，无虚构接口）。
 * 读 7 GET（两角色 migration.view）：migrationPreviewList / migrationPreviewDetail /
 *   migrationTaskList / migrationTaskDetail / migrationSwitchList / migrationSwitchPreview /
 *   migrationCleanupPreview；
 * 写 6 POST（admin migration.manage + CSRF，http.ts 统一注入 X-CSRF-Token）：
 *   migrationTaskApply / migrationTaskRollback / migrationSwitchApply / migrationSwitchRollback /
 *   migrationCleanupApply / migrationCleanupRestore。
 * 函数名 = PageSpec 第 2 节 Action 名 = api §3.5 函数名逐字一致；路径为三段式
 * `/migration/{resource}/{action}`（D-01）；页面 views/migration 不直接 fetch。
 * CLI 通道（api §3.6 `dougong migrate-bt`）非前端 Action，本文件无对应函数。
 */
import { request } from './http'
import type { EnvType } from '@/types/enums'
import type {
  MigrationCleanupApplyRequest,
  MigrationCleanupPreviewData,
  MigrationCleanupRestoreRequest,
  MigrationFollowUpCreated,
  MigrationPreviewDetailData,
  MigrationPreviewListData,
  MigrationPreviewListQuery,
  MigrationSwitchApplyRequest,
  MigrationSwitchListData,
  MigrationSwitchPreviewData,
  MigrationSwitchRollbackRequest,
  MigrationTaskApplyRequest,
  MigrationTaskCreated,
  MigrationTaskDetail,
  MigrationTaskListData,
  MigrationTaskListQuery
} from '@/types/migration'

/** migrationPreviewList：迁移预览清单（实时只读扫描 + 过滤；两角色） */
export function migrationPreviewList(
  q: MigrationPreviewListQuery = {}
): Promise<MigrationPreviewListData> {
  return request<MigrationPreviewListData>('/migration/preview/list', {
    query: {
      category: q.category,
      feasibility: q.feasibility,
      processed: q.processed
    }
  })
}

/** migrationPreviewDetail：单项详情（按 itemId 实时定位；不存在 → MIG_002） */
export function migrationPreviewDetail(itemId: string): Promise<MigrationPreviewDetailData> {
  return request<MigrationPreviewDetailData>('/migration/preview/detail', {
    query: { itemId }
  })
}

/** migrationTaskApply：开始迁移（勾选 itemId 原样回传；pruneOldSnapshots 默认不传=false） */
export function migrationTaskApply(body: MigrationTaskApplyRequest): Promise<MigrationTaskCreated> {
  const payload: MigrationTaskApplyRequest =
    body.pruneOldSnapshots === true
      ? { items: body.items, pruneOldSnapshots: true }
      : { items: body.items }
  return request<MigrationTaskCreated>('/migration/task/apply', {
    method: 'POST',
    body: payload
  })
}

/** migrationTaskList：迁移任务列表（action/status 筛选 + 分页 + inFlightTaskId） */
export function migrationTaskList(q: MigrationTaskListQuery = {}): Promise<MigrationTaskListData> {
  return request<MigrationTaskListData>('/migration/task/list', {
    query: {
      action: q.action,
      status: q.status,
      page: q.page,
      pageSize: q.pageSize
    }
  })
}

/** migrationTaskDetail：任务详情（逐项结果 / 快照 / 清理清单 / 输出尾部；不存在 → MIG_005） */
export function migrationTaskDetail(taskId: number): Promise<MigrationTaskDetail> {
  return request<MigrationTaskDetail>('/migration/task/detail', { query: { taskId } })
}

/** migrationTaskRollback：迁移回滚（对 apply 任务创建整批回滚任务；admin） */
export function migrationTaskRollback(taskId: number): Promise<MigrationFollowUpCreated> {
  return request<MigrationFollowUpCreated>('/migration/task/rollback', {
    method: 'POST',
    body: { taskId }
  })
}

/** migrationSwitchList：标准版切换候选服务列表（已接管外部宝塔装服务；两角色） */
export function migrationSwitchList(): Promise<MigrationSwitchListData> {
  return request<MigrationSwitchListData>('/migration/switch/list')
}

/** migrationSwitchPreview：标准版切换预检与计划（按 service 实时生成，不落库；不支持 → MIG_010） */
export function migrationSwitchPreview(service: EnvType): Promise<MigrationSwitchPreviewData> {
  return request<MigrationSwitchPreviewData>('/migration/switch/preview', {
    query: { service }
  })
}

/** migrationSwitchApply：切换为标准版（预检必须 switchable；异步任务；admin） */
export function migrationSwitchApply(body: MigrationSwitchApplyRequest): Promise<MigrationTaskCreated> {
  return request<MigrationTaskCreated>('/migration/switch/apply', {
    method: 'POST',
    body: { service: body.service }
  })
}

/** migrationSwitchRollback：标准版切换回滚（请求体 {service, uninstallStandardPackage?}，缺省 false；admin） */
export function migrationSwitchRollback(
  body: MigrationSwitchRollbackRequest
): Promise<MigrationFollowUpCreated> {
  const payload: MigrationSwitchRollbackRequest =
    body.uninstallStandardPackage === true
      ? { service: body.service, uninstallStandardPackage: true }
      : { service: body.service }
  return request<MigrationFollowUpCreated>('/migration/switch/rollback', {
    method: 'POST',
    body: payload
  })
}

/** migrationCleanupPreview：宝塔残留清理预览（可清理/受保护/依赖检测/确认短语/隔离目录可用性；两角色） */
export function migrationCleanupPreview(): Promise<MigrationCleanupPreviewData> {
  return request<MigrationCleanupPreviewData>('/migration/cleanup/preview')
}

/** migrationCleanupApply：清理宝塔残留（confirmText 服务端校验 MIG_017；异步任务；admin） */
export function migrationCleanupApply(
  body: MigrationCleanupApplyRequest
): Promise<MigrationTaskCreated> {
  return request<MigrationTaskCreated>('/migration/cleanup/apply', {
    method: 'POST',
    body: { itemIds: body.itemIds, confirmText: body.confirmText }
  })
}

/** migrationCleanupRestore：恢复宝塔残留（itemIds 缺省=全部清理项；异步任务；admin） */
export function migrationCleanupRestore(
  body: MigrationCleanupRestoreRequest
): Promise<MigrationFollowUpCreated> {
  const payload: MigrationCleanupRestoreRequest =
    body.itemIds === undefined
      ? { taskId: body.taskId }
      : { taskId: body.taskId, itemIds: body.itemIds }
  return request<MigrationFollowUpCreated>('/migration/cleanup/restore', {
    method: 'POST',
    body: payload
  })
}
