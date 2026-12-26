/**
 * migration 各表格列定义（PageSpec migration 4.2.3 / 4.3.1 / 4.3.2 / 4.4 / 4.5）。
 * 列宽/顺序/固定列/折叠规则按 PageSpec 与 frontend-03 §2：
 * 序号 → 主键/名称 → 类别/判定 → 状态 → 时间 → 操作（操作列 fixed: 'right'，任务号 fixed: 'left'）。
 * 状态/枚举列一律 NTag 语义色 + 字典映射表文案（不硬编码文案在 render 里）。
 * 所有列构建函数接收 deps（角色相关入口由调用方显式传入——readonly 不传写回调、列内不渲染写按钮）。
 */
import { h } from 'vue'
import type { VNode } from 'vue'
import { NButton, NCheckbox, NSpin, NTag, NTooltip } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { t } from '@/i18n'
import type { DictItem, EnvType, MigrationTaskStatus } from '@/types/enums'
import {
  ENV_TYPE,
  MIGRATION_CLEANUP_KIND,
  MIGRATION_ITEM_CATEGORY,
  MIGRATION_TASK_ACTION,
  MIGRATION_TASK_STATUS,
  dictItem
} from '@/types/enums'
import type {
  MigrationCleanupItem,
  MigrationCleanupManifestEntry,
  MigrationCleanupFinding,
  MigrationInvalidItem,
  MigrationItem,
  MigrationProtectedItem,
  MigrationSwitchCandidate,
  MigrationSwitchStep,
  MigrationTaskItem,
  MigrationTaskItemResult,
  MigrationTaskSummary
} from '@/types/migration'
import {
  cleanableTag,
  cleanupPathText,
  credentialReadyTag,
  feasibilityTag,
  findingKindLabel,
  followUpDoneTag,
  invalidReasonLabel,
  itemKindLabel,
  itemResultTag,
  processedTag,
  protectedKindLabel,
  relatedTaskTitle,
  resultSummaryText,
  reversibleTag,
  runningStateTag,
  supportedTag,
  switchStepLabel,
  targetServiceLabel,
  taskErrorText,
  taskSourceLabel
} from '@/types/migration'
import { formatBytes, formatDateTime } from '@/utils/format'
import { textOrDash } from './migrationMeta'

function tagNode(d: DictItem): VNode {
  return h(NTag, { type: d.tag, size: 'small', bordered: false }, { default: () => d.label })
}

function linkButton(label: string, onClick: () => void, title?: string): VNode {
  return h(
    NButton,
    { text: true, type: 'primary', size: 'small', onClick, title },
    { default: () => label }
  )
}

function monoNode(text: string): VNode {
  return h('span', { style: { fontFamily: 'var(--dg-font-mono)' } }, text)
}

function resultComboText(row: {
  succeededCount: number
  failedCount: number
  skippedCount: number
  manualCount: number
}): string {
  return resultSummaryText(row)
}

/* ------------------------------------------------------------------ */
/* 4.2.3 迁移项表格                                                    */
/* ------------------------------------------------------------------ */

export interface PreviewColumnDeps {
  /** admin 才渲染勾选列（readonly 负空间：无勾选列、无「已选」计数） */
  canManage: boolean
  isSelected: (itemId: string) => boolean
  toggleSelected: (itemId: string, checked: boolean) => void
  /** 返回禁用原因（null=可选）：manual / unmigratable / processed（PageSpec 4.2.3） */
  selectDisabledReason: (row: MigrationItem) => string | null
  /** MIG_003 不合规项高亮（itemId → 原因） */
  highlighted: (itemId: string) => MigrationInvalidItem | null
  onDetail: (itemId: string) => void
}

export function buildPreviewColumns(deps: PreviewColumnDeps): DataTableColumns<MigrationItem> {
  const columns: DataTableColumns<MigrationItem> = []
  if (deps.canManage) {
    columns.push({
      title: '',
      key: 'select',
      width: 44,
      render: (row) => {
        const reason = deps.selectDisabledReason(row)
        const box = h(NCheckbox, {
          checked: deps.isSelected(row.itemId),
          disabled: reason !== null,
          'onUpdate:checked': (checked: boolean) => deps.toggleSelected(row.itemId, checked)
        })
        if (reason === null) return box
        return h(
          NTooltip,
          { trigger: 'hover' },
          { trigger: () => h('span', { class: 'mig-checkbox-wrap' }, [box]), default: () => reason }
        )
      }
    })
  }
  columns.push(
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    {
      title: t('名称'),
      key: 'name',
      width: 220,
      render: (row) => {
        const name = linkButton(row.name, () => deps.onDetail(row.itemId))
        const inv = deps.highlighted(row.itemId)
        if (inv === null) return name
        return h('span', { class: 'mig-name-cell' }, [
          name,
          h(
            NTag,
            { type: 'warning', size: 'small', bordered: false, style: 'margin-left: 6px' },
            { default: () => t('已变更：{reason}', { reason: invalidReasonLabel(inv.reason) }) }
          )
        ])
      }
    },
    {
      title: t('类别'),
      key: 'category',
      width: 120,
      render: (row) => dictItem(MIGRATION_ITEM_CATEGORY, row.category).label
    },
    {
      title: t('判定'),
      key: 'feasibility',
      width: 110,
      render: (row) => tagNode(feasibilityTag(row.feasibility))
    },
    {
      title: t('版本'),
      key: 'version',
      width: 110,
      ellipsis: { tooltip: true },
      render: (row) => textOrDash(row.version)
    },
    {
      title: t('来源路径'),
      key: 'sourcePath',
      width: 200,
      ellipsis: { tooltip: true },
      render: (row) => monoNode(textOrDash(row.sourcePath))
    },
    {
      title: t('摘要'),
      key: 'summary',
      width: 220,
      ellipsis: { tooltip: true },
      render: (row) => row.summary
    },
    {
      title: t('凭据'),
      key: 'credentialReady',
      width: 120,
      render: (row) => {
        const tag = credentialReadyTag(row.credentialReady)
        return tag === null ? '—' : tagNode(tag)
      }
    },
    {
      title: t('已处理'),
      key: 'processed',
      width: 90,
      render: (row) => {
        const tag = processedTag(row.processed)
        return tag === null ? '—' : tagNode(tag)
      }
    },
    {
      title: t('操作'),
      key: 'actions',
      width: 80,
      fixed: 'right',
      render: (row) => linkButton(t('详情'), () => deps.onDetail(row.itemId))
    }
  )
  return columns
}

/* ------------------------------------------------------------------ */
/* 4.3.1 任务表格                                                      */
/* ------------------------------------------------------------------ */

export interface TaskColumnDeps {
  canManage: boolean
  onDetail: (taskId: number) => void
  onRelated: (taskId: number) => void
  /** admin 且 rollbackable===true 时「回滚…」→ 按 action 打开对应确认弹层 */
  onRollback: (row: MigrationTaskSummary) => void
}

export function buildTaskColumns(deps: TaskColumnDeps): DataTableColumns<MigrationTaskSummary> {
  return [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    {
      title: t('任务号'),
      key: 'id',
      width: 90,
      fixed: 'left',
      render: (row) => linkButton(`#${row.id}`, () => deps.onDetail(row.id), t('查看任务详情'))
    },
    {
      title: t('动作'),
      key: 'action',
      width: 130,
      render: (row) => dictItem(MIGRATION_TASK_ACTION, row.action).label
    },
    {
      title: t('状态'),
      key: 'status',
      width: 110,
      render: (row) => statusCellNode(row)
    },
    {
      title: t('来源'),
      key: 'source',
      width: 70,
      render: (row) => taskSourceLabel(row.source)
    },
    { title: t('发起者'), key: 'requestedBy', width: 100, ellipsis: { tooltip: true } },
    { title: t('项数'), key: 'itemCount', width: 66 },
    {
      title: t('逐项结果'),
      key: 'resultCombo',
      width: 220,
      render: (row) => resultComboText(row)
    },
    {
      title: t('目标服务'),
      key: 'targetService',
      width: 100,
      render: (row) => targetServiceLabel(row.targetService)
    },
    {
      title: t('关联任务'),
      key: 'relatedTaskId',
      width: 90,
      render: (row) => {
        if (row.relatedTaskId === null) return '—'
        const title = relatedTaskTitle(row.action)
        return linkButton(
          `#${row.relatedTaskId}`,
          () => deps.onRelated(row.relatedTaskId as number),
          title === '' ? undefined : title
        )
      }
    },
    {
      title: t('发起时间'),
      key: 'createdAt',
      width: 170,
      render: (row) => formatDateTime(row.createdAt)
    },
    {
      title: t('结束时间'),
      key: 'finishedAt',
      width: 170,
      render: (row) => formatDateTime(row.finishedAt)
    },
    {
      title: t('操作'),
      key: 'actions',
      width: 180,
      fixed: 'right',
      render: (row) => {
        const nodes: VNode[] = [linkButton(t('详情'), () => deps.onDetail(row.id))]
        // 负空间：readonly 不渲染「回滚…」（6 写 Action 之一 migrationTaskRollback 等）
        if (deps.canManage && row.rollbackable) {
          nodes.push(
            h(
              NButton,
              { size: 'small', type: 'warning', text: true, onClick: () => deps.onRollback(row) },
              { default: () => t('回滚…') }
            )
          )
        }
        if (row.followUpTaskId !== null) {
          const followUpId = row.followUpTaskId
          nodes.push(linkButton(t('后续任务 #{id}', { id: followUpId }), () => deps.onRelated(followUpId)))
        }
        if (row.followUpDone) nodes.push(tagNode(followUpDoneTag(row.action)))
        return h('div', { class: 'mig-actions' }, nodes)
      }
    }
  ]
}

/** 任务状态单元格：状态 Tag + running 伴随 Spin + failed/partial 时 error 全文 tooltip（4.3.1） */
export function statusCellNode(row: { status: MigrationTaskStatus; error: string | null }): VNode {
  const d = dictItem(MIGRATION_TASK_STATUS, row.status)
  const nodes: VNode[] = []
  if (row.status === 'running') {
    nodes.push(h(NSpin, { size: 'small', style: 'margin-right: 4px' }))
  }
  nodes.push(tagNode(d))
  const wrap = h('span', { class: 'mig-status-cell' }, nodes)
  const err = taskErrorText(row)
  if (err === null) return wrap
  return h(NTooltip, { trigger: 'hover' }, { trigger: () => wrap, default: () => err })
}

/* ------------------------------------------------------------------ */
/* 4.4 标准版切换候选表 + 预检计划步骤表                                */
/* ------------------------------------------------------------------ */

export interface SwitchColumnDeps {
  canManage: boolean
  onPreview: (candidate: MigrationSwitchCandidate) => void
  /** admin 且该服务存在「最近一次成功且未回滚」的 switch_standard 任务（store.switchRollbackCandidate） */
  hasRollback: (service: EnvType) => boolean
  onRollback: (candidate: MigrationSwitchCandidate) => void
}

export function buildSwitchColumns(deps: SwitchColumnDeps): DataTableColumns<MigrationSwitchCandidate> {
  return [
    {
      title: t('服务'),
      key: 'displayName',
      width: 140,
      ellipsis: { tooltip: true },
      render: (row) =>
        h(
          'span',
          { title: row.service },
          row.engine !== null && row.engine !== ''
            ? `${row.displayName}（${row.engine}）`
            : row.displayName
        )
    },
    {
      title: t('当前版本'),
      key: 'version',
      width: 110,
      render: (row) => textOrDash(row.version)
    },
    {
      title: t('运行状态'),
      key: 'running',
      width: 100,
      render: (row) => tagNode(runningStateTag(row.running))
    },
    {
      title: t('安装目录'),
      key: 'installRoot',
      width: 200,
      ellipsis: { tooltip: true },
      render: (row) => monoNode(textOrDash(row.installRoot))
    },
    {
      title: t('能否切换'),
      key: 'supported',
      width: 100,
      render: (row) => {
        const tag = tagNode(supportedTag(row.supported))
        if (row.supported || row.unsupportedReason === null || row.unsupportedReason === '') return tag
        return h(
          NTooltip,
          { trigger: 'hover' },
          { trigger: () => h('span', [tag]), default: () => row.unsupportedReason }
        )
      }
    },
    {
      title: t('操作'),
      key: 'actions',
      width: 220,
      render: (row) => {
        const nodes: VNode[] = [
          linkButton(t('查看切换计划'), () => deps.onPreview(row))
        ]
        // 负空间：readonly 不渲染「回滚到宝塔版…」（migrationSwitchRollback）
        if (deps.canManage && deps.hasRollback(row.service)) {
          nodes.push(
            h(
              NButton,
              { size: 'small', type: 'warning', text: true, onClick: () => deps.onRollback(row) },
              { default: () => t('回滚到宝塔版…') }
            )
          )
        }
        return h('div', { class: 'mig-actions' }, nodes)
      }
    }
  ]
}

/** 预检计划步骤表（4.4 计划区：序号 / 步骤 / 说明 / 影响 / 校验点 / 可回滚） */
export function switchStepColumns(): DataTableColumns<MigrationSwitchStep> {
  return [
    { title: t('序号'), key: 'index', width: 50, render: (_row, index) => index + 1 },
    {
      title: t('步骤'),
      key: 'step',
      width: 150,
      render: (row) => {
        const label = switchStepLabel(row.step)
        return row.title !== '' && row.title !== label ? `${label} · ${row.title}` : label
      }
    },
    { title: t('说明'), key: 'description', width: 220, ellipsis: { tooltip: true } },
    { title: t('影响'), key: 'impact', width: 180, ellipsis: { tooltip: true } },
    { title: t('校验点'), key: 'verifyPoint', width: 180, ellipsis: { tooltip: true } },
    {
      title: t('可回滚'),
      key: 'reversible',
      width: 90,
      render: (row) => tagNode(reversibleTag(row.reversible))
    }
  ]
}

/* ------------------------------------------------------------------ */
/* 4.3.2 任务详情：逐项结果表 / 任务项小表 / 清理清单条目表             */
/* ------------------------------------------------------------------ */

/** 逐项结果表（8 列：序号 / 对象或步骤 / 类别 / 步骤 / 结果 / 原因 / 登记标识 / 回滚结果） */
export function itemResultColumns(): DataTableColumns<MigrationTaskItemResult> {
  return [
    { title: t('序号'), key: 'index', width: 50, render: (_row, index) => index + 1 },
    { title: t('对象或步骤'), key: 'name', width: 200, ellipsis: { tooltip: true } },
    {
      title: t('类别'),
      key: 'category',
      width: 110,
      render: (row) =>
        row.category === null ? '—' : dictItem(MIGRATION_ITEM_CATEGORY, row.category).label
    },
    {
      title: t('步骤'),
      key: 'step',
      width: 110,
      render: (row) => switchStepLabel(row.step)
    },
    {
      title: t('结果'),
      key: 'result',
      width: 90,
      render: (row) => tagNode(itemResultTag(row.result))
    },
    {
      title: t('原因'),
      key: 'reason',
      width: 200,
      ellipsis: { tooltip: true },
      render: (row) => textOrDash(row.reason)
    },
    {
      title: t('登记标识'),
      key: 'providerRef',
      width: 110,
      ellipsis: { tooltip: true },
      render: (row) => monoNode(textOrDash(row.providerRef))
    },
    {
      title: t('回滚结果'),
      key: 'rollbackResult',
      width: 90,
      render: (row) => (row.rollbackResult === null ? '—' : tagNode(itemResultTag(row.rollbackResult)))
    }
  ]
}

/** 任务项小表（折叠区「本次包含的项目」）：名称 / 类别 / 类型 / 来源路径 / 服务 / 原版本 / 目标版本 / 说明 */
export function taskItemColumns(): DataTableColumns<MigrationTaskItem> {
  return [
    { title: t('名称'), key: 'name', width: 160, ellipsis: { tooltip: true } },
    {
      title: t('类别'),
      key: 'category',
      width: 110,
      render: (row) =>
        row.category === null ? '—' : dictItem(MIGRATION_ITEM_CATEGORY, row.category).label
    },
    {
      title: t('类型'),
      key: 'kind',
      width: 110,
      render: (row) => (row.kind === null ? '—' : itemKindLabel(row.kind))
    },
    {
      title: t('来源路径'),
      key: 'sourcePath',
      width: 180,
      ellipsis: { tooltip: true },
      render: (row) => monoNode(textOrDash(row.sourcePath))
    },
    {
      title: t('服务'),
      key: 'service',
      width: 90,
      render: (row) =>
        row.service === null ? '—' : dictItem(ENV_TYPE, row.service).label
    },
    {
      title: t('原版本'),
      key: 'fromVersion',
      width: 90,
      render: (row) => textOrDash(row.fromVersion)
    },
    {
      title: t('目标版本'),
      key: 'targetVersion',
      width: 90,
      render: (row) => textOrDash(row.targetVersion)
    },
    {
      title: t('说明'),
      key: 'detail',
      width: 200,
      ellipsis: { tooltip: true },
      render: (row) => textOrDash(row.detail)
    }
  ]
}

/** 清理清单条目表（9 列：名称 / 类型 / 原路径 / 隔离路径 / 大小 / 摘要 sha256 / 移动时间 / 清理前服务状态 / 清理前自启） */
export function cleanupManifestColumns(): DataTableColumns<MigrationCleanupManifestEntry> {
  return [
    { title: t('名称'), key: 'name', width: 160, ellipsis: { tooltip: true } },
    {
      title: t('类型'),
      key: 'kind',
      width: 110,
      render: (row) => dictItem(MIGRATION_CLEANUP_KIND, row.kind).label
    },
    {
      title: t('原路径'),
      key: 'originalPath',
      width: 180,
      ellipsis: { tooltip: true },
      render: (row) => monoNode(row.originalPath)
    },
    {
      title: t('隔离路径'),
      key: 'quarantinePath',
      width: 160,
      ellipsis: { tooltip: true },
      render: (row) => monoNode(row.quarantinePath)
    },
    {
      title: t('大小'),
      key: 'sizeBytes',
      width: 90,
      render: (row) => formatBytes(row.sizeBytes)
    },
    {
      title: t('摘要'),
      key: 'sha256',
      width: 140,
      render: (row) =>
        h(
          NTooltip,
          { trigger: 'hover' },
          {
            trigger: () =>
              h(
                'span',
                {
                  class: 'mig-sha',
                  style: { fontFamily: 'var(--dg-font-mono)' }
                },
                row.sha256
              ),
            default: () => row.sha256
          }
        )
    },
    {
      title: t('移动时间'),
      key: 'movedAt',
      width: 160,
      render: (row) => formatDateTime(row.movedAt)
    },
    {
      title: t('清理前服务状态'),
      key: 'serviceActiveBefore',
      width: 120,
      render: (row) =>
        row.serviceActiveBefore === null ? '—' : row.serviceActiveBefore ? t('运行中') : t('已停止')
    },
    {
      title: t('清理前自启'),
      key: 'autostartEnabledBefore',
      width: 110,
      render: (row) =>
        row.autostartEnabledBefore === null
          ? '—'
          : row.autostartEnabledBefore
            ? t('已启用')
            : t('未启用')
    }
  ]
}

/** 恢复弹层待恢复条目表（4.5.2：勾选 + 名称 / 类型 / 原路径 / 隔离路径 / 大小；默认全选） */
export interface RestoreEntryColumnDeps {
  isSelected: (itemId: string) => boolean
  toggle: (itemId: string, checked: boolean) => void
  /** MIG_021 data.itemId → 高亮对应条目行 */
  conflict: (itemId: string) => boolean
}

export function buildRestoreEntryColumns(
  deps: RestoreEntryColumnDeps
): DataTableColumns<MigrationCleanupManifestEntry> {
  return [
    {
      title: '',
      key: 'select',
      width: 44,
      render: (row) =>
        h(NCheckbox, {
          checked: deps.isSelected(row.itemId),
          'onUpdate:checked': (checked: boolean) => deps.toggle(row.itemId, checked)
        })
    },
    {
      title: t('名称'),
      key: 'name',
      width: 160,
      ellipsis: { tooltip: true },
      render: (row) => {
        if (!deps.conflict(row.itemId)) return row.name
        return h('span', { class: 'mig-name-cell' }, [
          row.name,
          h(
            NTag,
            { type: 'error', size: 'small', bordered: false, style: 'margin-left: 6px' },
            { default: () => t('原路径冲突') }
          )
        ])
      }
    },
    {
      title: t('类型'),
      key: 'kind',
      width: 110,
      render: (row) => dictItem(MIGRATION_CLEANUP_KIND, row.kind).label
    },
    {
      title: t('原路径'),
      key: 'originalPath',
      width: 180,
      ellipsis: { tooltip: true },
      render: (row) => monoNode(row.originalPath)
    },
    {
      title: t('隔离路径'),
      key: 'quarantinePath',
      width: 160,
      ellipsis: { tooltip: true },
      render: (row) => monoNode(row.quarantinePath)
    },
    {
      title: t('大小'),
      key: 'sizeBytes',
      width: 90,
      render: (row) => formatBytes(row.sizeBytes)
    }
  ]
}

/* ------------------------------------------------------------------ */
/* 4.5 宝塔残留清理：可清理清单 / 受保护对象 / 清理记录                  */
/* ------------------------------------------------------------------ */

export interface CleanupItemColumnDeps {
  /** admin 才渲染勾选列（readonly 负空间：无勾选列、无「已选」计数） */
  canManage: boolean
  isSelected: (itemId: string) => boolean
  toggleSelected: (itemId: string, checked: boolean) => void
  /** MIG_018 失效项标红 */
  invalid: (itemId: string) => boolean
}

export function buildCleanupItemColumns(
  deps: CleanupItemColumnDeps
): DataTableColumns<MigrationCleanupItem> {
  const columns: DataTableColumns<MigrationCleanupItem> = []
  if (deps.canManage) {
    columns.push({
      title: '',
      key: 'select',
      width: 44,
      render: (row) => {
        const box = h(NCheckbox, {
          checked: deps.isSelected(row.itemId),
          disabled: !row.cleanable,
          'onUpdate:checked': (checked: boolean) => deps.toggleSelected(row.itemId, checked)
        })
        if (row.cleanable) return box
        return h(
          NTooltip,
          { trigger: 'hover' },
          { trigger: () => h('span', { class: 'mig-checkbox-wrap' }, [box]), default: () => row.blockReason ?? t('暂不可清理') }
        )
      }
    })
  }
  columns.push(
    {
      title: t('名称'),
      key: 'name',
      width: 200,
      ellipsis: { tooltip: true },
      render: (row) => {
        if (!deps.invalid(row.itemId)) return row.name
        return h('span', { class: 'mig-name-cell' }, [
          row.name,
          h(
            NTag,
            { type: 'error', size: 'small', bordered: false, style: 'margin-left: 6px' },
            { default: () => t('已变化') }
          )
        ])
      }
    },
    {
      title: t('类型'),
      key: 'kind',
      width: 110,
      render: (row) => dictItem(MIGRATION_CLEANUP_KIND, row.kind).label
    },
    {
      title: t('路径或服务'),
      key: 'path',
      width: 220,
      ellipsis: { tooltip: true },
      render: (row) => {
        const text = cleanupPathText(row)
        return row.path !== null && row.path !== '' ? monoNode(text) : text
      }
    },
    {
      title: t('大小'),
      key: 'sizeBytes',
      width: 100,
      render: (row) => formatBytes(row.sizeBytes)
    },
    {
      title: t('说明'),
      key: 'description',
      width: 240,
      ellipsis: { tooltip: true },
      render: (row) => row.description
    },
    {
      title: t('可清理'),
      key: 'cleanable',
      width: 120,
      render: (row) => {
        const tag = tagNode(cleanableTag(row.cleanable))
        if (row.cleanable || row.blockReason === null || row.blockReason === '') return tag
        return h(
          NTooltip,
          { trigger: 'hover' },
          { trigger: () => h('span', [tag]), default: () => row.blockReason }
        )
      }
    }
  )
  return columns
}

/** 受保护对象表（3 列：类型 / 路径 / 原因） */
export function protectedItemColumns(): DataTableColumns<MigrationProtectedItem> {
  return [
    {
      title: t('类型'),
      key: 'kind',
      width: 140,
      render: (row) => protectedKindLabel(row.kind)
    },
    {
      title: t('路径'),
      key: 'path',
      width: 240,
      ellipsis: { tooltip: true },
      render: (row) => monoNode(row.path)
    },
    { title: t('原因'), key: 'reason', ellipsis: { tooltip: true } }
  ]
}

export interface CleanupRecordColumnDeps {
  canManage: boolean
  onView: (taskId: number) => void
  /** admin 且 rollbackable===true：先 migrationTaskDetail(id) 取 cleanupManifest 再开恢复弹层 */
  onRestore: (row: MigrationTaskSummary) => void
}

export function buildCleanupRecordColumns(
  deps: CleanupRecordColumnDeps
): DataTableColumns<MigrationTaskSummary> {
  return [
    {
      title: t('任务号'),
      key: 'id',
      width: 90,
      render: (row) => linkButton(`#${row.id}`, () => deps.onView(row.id), t('查看任务详情'))
    },
    {
      title: t('状态'),
      key: 'status',
      width: 110,
      render: (row) => statusCellNode(row)
    },
    { title: t('项数'), key: 'itemCount', width: 70 },
    { title: t('逐项结果'), key: 'resultCombo', width: 220, render: (row) => resultComboText(row) },
    {
      title: t('发起时间'),
      key: 'createdAt',
      width: 170,
      render: (row) => formatDateTime(row.createdAt)
    },
    {
      title: t('结束时间'),
      key: 'finishedAt',
      width: 170,
      render: (row) => formatDateTime(row.finishedAt)
    },
    {
      title: t('操作'),
      key: 'actions',
      width: 180,
      render: (row) => {
        const nodes: VNode[] = [linkButton(t('查看'), () => deps.onView(row.id))]
        // 负空间：readonly 不渲染「恢复宝塔残留…」（migrationCleanupRestore）
        if (deps.canManage && row.rollbackable) {
          nodes.push(
            h(
              NButton,
              { size: 'small', type: 'primary', text: true, onClick: () => deps.onRestore(row) },
              { default: () => t('恢复宝塔残留…') }
            )
          )
        }
        return h('div', { class: 'mig-actions' }, nodes)
      }
    }
  ]
}

/** 依赖阻断 findings 行文案（PageSpec 4.5：`name` — `reason`；kind 映射中文名，未知原样） */
export function findingLine(finding: MigrationCleanupFinding): string {
  return `${findingKindLabel(finding.kind)}：${finding.name} — ${finding.reason}`
}
