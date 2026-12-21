/**
 * cron-backup api 层 —— 24 Action 与 api-cron-backup.md v2.4 §4 一一对应（S7，无虚构接口）。
 * 读 10 GET（admin+readonly 9 + admin 专属 2：download、restorePreview）；写 14 POST
 * （admin 专属 + CSRF——http.ts 统一注入 X-CSRF-Token）。函数名 = PageSpec 第 2 节 Action 名。
 * v2.0 增量（v0.7 迭代）：+backupJobDetail（GET，编辑回填唯一来源 D-15，两角色）/
 * +backupJobEnable / +backupJobDisable（POST，幂等启停 D-16）。
 * v2.4 增量（v0.8.1 B1，备份自动还原 ADR-035）：+restorePreview（GET，admin——还原预检入口）/
 * +restoreExecute / +restoreRollback / +restoreSnapshotDelete（POST，强确认+CSRF）/
 * +restoreList / +restoreDetail（GET，两角色）。
 * 特殊通道：logTail 为 200+text/plain（requestText，D-04）；backupRunDownload 为
 * GET 文件流（downloadFile + 浏览器原生保存，D-10/D-16）。
 */
import type {
  BackupJobCreateReq,
  BackupJobCreateResult,
  BackupJobDeleteReq,
  BackupJobDetailData,
  BackupJobListData,
  BackupJobRunReq,
  BackupJobRunResult,
  BackupJobToggleReq,
  BackupJobToggleResult,
  BackupJobUpdateReq,
  BackupRestoreDetailData,
  BackupRestoreExecuteReq,
  BackupRestoreExecuteResult,
  BackupRestoreListData,
  BackupRestoreListQuery,
  BackupRestorePreviewData,
  BackupRestoreRollbackReq,
  BackupRestoreRollbackResult,
  BackupRestoreSnapshotDeleteReq,
  BackupRestoreSnapshotDeleteResult,
  BackupRunDetailData,
  BackupRunDownloadQuery,
  BackupRunListData,
  BackupRunListQuery,
  CronJobCreateReq,
  CronJobCreateResult,
  CronJobDeleteReq,
  CronJobListData,
  CronJobTriggerReq,
  CronJobTriggerResult,
  CronJobUpdateReq,
  CronJobUpdateResult,
  CronJobValidateReq,
  CronJobValidateResult
} from '@/types/cron'
import { cronDescription } from '@/types/cron'
import { downloadFile, request, requestText } from './http'
import {
  normalizeBackupJobDetail,
  normalizeBackupJobListData,
  normalizeBackupRunDetail,
  normalizeRestoreDetail,
  normalizeRestoreList,
  normalizeRestorePreview
} from '@/utils/cronback'

/** ---- cron_job 通道投影（api 4.3） ---- */

function withDescription<T extends object>(row: T): T & { description: string } {
  return {
    ...row,
    description: cronDescription((row as { description?: unknown }).description)
  }
}

/** 列表人话缺字段时补空串（旧响应无 description 仍可渲染） */
function normalizeCronJobList(data: CronJobListData): CronJobListData {
  const files = data.systemEntries?.cronDFiles
  const dirs = data.systemEntries?.cronDirs
  return {
    ...data,
    items: Array.isArray(data.items) ? data.items.map((item) => withDescription(item)) : [],
    systemEntries: {
      cronDFiles: Array.isArray(files)
        ? files.map((file) => ({
            ...file,
            entries: Array.isArray(file.entries)
              ? file.entries.map((entry) => withDescription(entry))
              : []
          }))
        : [],
      cronDirs: Array.isArray(dirs) ? dirs : []
    }
  }
}

/** jobList：root 任务投影 + 系统预置位只读分区（无参数，crontab 行序如实呈现 D-02） */
export function jobList(): Promise<CronJobListData> {
  return request<CronJobListData>('/cron/job/list').then(normalizeCronJobList)
}

/** jobCreate：写入 root crontab（含标记注释两行，D-02）；审计 cron_job_created */
export function jobCreate(req: CronJobCreateReq): Promise<CronJobCreateResult> {
  return request<CronJobCreateResult>('/cron/job/create', { method: 'POST', body: req })
}

/** jobUpdate：删旧行+写新行（jobKey 随内容变更，D-01）；审计 cron_job_updated */
export function jobUpdate(req: CronJobUpdateReq): Promise<CronJobUpdateResult> {
  return request<CronJobUpdateResult>('/cron/job/update', { method: 'POST', body: req })
}

/**
 * jobDelete：删除任务行+紧邻标记注释行；审计 cron_job_deleted。
 * 成功 data 形状契约未声明（api 4.3.4 仅记审计），前端不消费。
 */
export function jobDelete(req: CronJobDeleteReq): Promise<unknown> {
  return request<unknown>('/cron/job/delete', { method: 'POST', body: req })
}

/** jobValidate：表达式校验+未来 5 次预览（纯计算无副作用，D-03；机制型内嵌消费） */
export function jobValidate(req: CronJobValidateReq): Promise<CronJobValidateResult> {
  return request<CronJobValidateResult>('/cron/job/validate', { method: 'POST', body: req }).then(
    (data) => ({
      ...data,
      nextFires: Array.isArray(data.nextFires) ? data.nextFires : [],
      description: cronDescription(data.description)
    })
  )
}

/** jobTrigger：面板代执行（同步 120s/64KB 尾部截断，D-05）；审计 cron_job_triggered */
export function jobTrigger(req: CronJobTriggerReq): Promise<CronJobTriggerResult> {
  return request<CronJobTriggerResult>('/cron/job/trigger', { method: 'POST', body: req })
}

/** logTail：cron 执行日志尾部（200+纯文本，D-04；lines 档位越档服务端归 200） */
export function logTail(lines?: number): Promise<string> {
  return requestText('/cron/log/tail', { lines })
}

/** ---- backup_job 主数据（api 4.1） ---- */

/**
 * backupJobList：任务清单（含 enabled/nextFireAt/lastRun 派生回显，D-11/D-16；无分页）。
 * 响应经 cronback 归一：sourceSummary 逐项补 ref+engine（Gate 2 E1——后端 dto.go 未产出
 * 契约 ref，{type,path?,instanceId?,database?} 现状推导；后端补齐后契约分支直通零改动）。
 */
export function backupJobList(): Promise<BackupJobListData> {
  return request<unknown>('/cron/backup-job/list').then(normalizeBackupJobListData)
}

/**
 * backupJobDetail：任务完整定义（v2.0 D-15，两角色；编辑回填的唯一来源，读时派生零写副作用）。
 * 响应经 cronback 归一：sourceItems database 项 engine 缺失 → null（并行期降级如实）。
 */
export function backupJobDetail(jobId: number): Promise<BackupJobDetailData> {
  return request<unknown>('/cron/backup-job/detail', { query: { jobId } }).then(
    normalizeBackupJobDetail
  )
}

/** backupJobCreate：创建任务（四要素；I-06/I-07/I-09/I-10 校验服务端终审）；审计 backup_job_created */
export function backupJobCreate(req: BackupJobCreateReq): Promise<BackupJobCreateResult> {
  return request<BackupJobCreateResult>('/cron/backup-job/create', { method: 'POST', body: req })
}

/**
 * backupJobUpdate：整体替换定义（值对象替换语义，编辑=全量提交；不含 enabled——保持原值，D-16）。
 * 成功 data 形状契约未声明（api 4.1.4），前端不消费。
 */
export function backupJobUpdate(req: BackupJobUpdateReq): Promise<unknown> {
  return request<unknown>('/cron/backup-job/update', { method: 'POST', body: req })
}

/**
 * backupJobEnable：启用（v2.0 D-16，幂等——已启用无操作成功；调度自当时刻重算下次触发）。
 * 审计 backup_job_enabled。
 */
export function backupJobEnable(req: BackupJobToggleReq): Promise<BackupJobToggleResult> {
  return request<BackupJobToggleResult>('/cron/backup-job/enable', { method: 'POST', body: req })
}

/**
 * backupJobDisable：停用（v2.0 D-16，幂等；停用不参与调度、在途执行不受影响、立即备份仍可用）。
 * 审计 backup_job_disabled。
 */
export function backupJobDisable(req: BackupJobToggleReq): Promise<BackupJobToggleResult> {
  return request<BackupJobToggleResult>('/cron/backup-job/disable', { method: 'POST', body: req })
}

/**
 * backupJobDelete：删除任务（run/产物不级联留存至自身轮转，FR-09）；审计 backup_job_deleted。
 * 成功 data 形状契约未声明（api 4.1.4），前端不消费。
 */
export function backupJobDelete(req: BackupJobDeleteReq): Promise<unknown> {
  return request<unknown>('/cron/backup-job/delete', { method: 'POST', body: req })
}

/** backupJobRun：立即执行（异步返回 runId，D-07）；审计 backup_run_triggered */
export function backupJobRun(req: BackupJobRunReq): Promise<BackupJobRunResult> {
  return request<BackupJobRunResult>('/cron/backup-job/run', { method: 'POST', body: req })
}

/** ---- backup_run 业务流程（api 4.2） ---- */

/** backupRunList：历史分页检索（筛选 jobId/status/trigger/from/to + 公共分页，D-11） */
export function backupRunList(q: BackupRunListQuery): Promise<BackupRunListData> {
  return request<BackupRunListData>('/cron/backup-run/list', {
    query: {
      jobId: q.jobId,
      status: q.status,
      trigger: q.trigger,
      from: q.from,
      to: q.to,
      page: q.page,
      pageSize: q.pageSize
    }
  })
}

/**
 * backupRunDetail：单条完整信息（running 态产物字段 null；Drawer 5s 轮询承载，D-07）。
 * 响应经 cronback 归一：sources 逐项补 ref（Gate 2 E1，同 backupJobList 口径）。
 */
export function backupRunDetail(runId: number): Promise<BackupRunDetailData> {
  return request<unknown>('/cron/backup-run/detail', { query: { runId } }).then(
    normalizeBackupRunDetail
  )
}

/**
 * backupRunDownload：产物单文件流式下载（admin 专属 GET；两段校验 CB_008/009 后才开流，
 * D-10/D-16）。api 层触发浏览器原生保存（file-manager entryDownload 先例）；
 * 下载文件名=Content-Disposition 原名，缺失回退 manifest 内文件名。
 */
export async function backupRunDownload(q: BackupRunDownloadQuery): Promise<void> {
  const { blob, filename } = await downloadFile('/cron/backup-run/download', q)
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename ?? q.file
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

/** ---- backup-restore 备份还原（api v2.4 §4.4.4；v0.8.1 B1，ADR-035） ---- */

/**
 * restorePreview：还原预检（admin 专属 GET，无副作用——不写库不写审计）。
 * 阻断项 / 提醒项 / 逐源产物与原位置可用性 / 快照空间与耗时估算；预检结论不缓存，
 * 每次打开向导重拉（api 4.4.4）。CB_007（来源记录不存在）/ CB_011（不可还原）由调用方分流。
 */
export function restorePreview(runId: number): Promise<BackupRestorePreviewData> {
  return request<unknown>('/cron/backup-restore/preview', { query: { runId } }).then(
    normalizeRestorePreview
  )
}

/**
 * restoreExecute：执行还原（admin；强确认 confirmRunId=runId，D-21）。异步受理立即返回
 * restoreRunId——落点与空间按执行时刻实况再校验（CB_013 互斥 / CB_015 落点变化由调用方分流重拉预览）；
 * 审计 backup_restore_started。
 */
export function restoreExecute(req: BackupRestoreExecuteReq): Promise<BackupRestoreExecuteResult> {
  return request<BackupRestoreExecuteResult>('/cron/backup-restore/execute', {
    method: 'POST',
    body: req
  })
}

/**
 * restoreList：还原记录分页检索（两角色；筛选 jobId/runId/status/rollbackOnly/from/to + 公共分页）。
 * 响应经 cronback 归一（summary / rollbackOf / snapshotAvailable 缺省补齐）。
 */
export function restoreList(q: BackupRestoreListQuery): Promise<BackupRestoreListData> {
  return request<unknown>('/cron/backup-restore/list', {
    query: {
      jobId: q.jobId,
      runId: q.runId,
      status: q.status,
      rollbackOnly: q.rollbackOnly === true ? true : undefined,
      from: q.from,
      to: q.to,
      page: q.page,
      pageSize: q.pageSize
    }
  }).then(normalizeRestoreList)
}

/**
 * restoreDetail：还原记录详情（两角色；逐源进度 / 结果 / 快照状态）。running 态由还原详情
 * Drawer 5s 轮询承载（D-26）；CB_010（记录不存在）由 store 分流关 Drawer 重拉列表。
 */
export function restoreDetail(restoreRunId: number): Promise<BackupRestoreDetailData> {
  return request<unknown>('/cron/backup-restore/detail', { query: { restoreRunId } }).then(
    normalizeRestoreDetail
  )
}

/**
 * restoreRollback：回退到还原前（admin；强确认 confirmRestoreRunId=restoreRunId）。
 * 以原记录全部可用快照为来源新建一条还原记录（rollbackOf=原记录，无逐源选择）；
 * 审计 backup_restore_rolled_back。
 */
export function restoreRollback(req: BackupRestoreRollbackReq): Promise<BackupRestoreRollbackResult> {
  return request<BackupRestoreRollbackResult>('/cron/backup-restore/rollback', {
    method: 'POST',
    body: req
  })
}

/** restoreSnapshotDelete：删除恢复前快照（admin；此后该记录不可回退；无可用快照时幂等 removed=0） */
export function restoreSnapshotDelete(
  req: BackupRestoreSnapshotDeleteReq
): Promise<BackupRestoreSnapshotDeleteResult> {
  return request<BackupRestoreSnapshotDeleteResult>('/cron/backup-restore/snapshot-delete', {
    method: 'POST',
    body: req
  })
}
