import { h } from 'vue'
import { NButton, NTag, NTooltip } from 'naive-ui'
import type { DataTableColumns, SelectOption } from 'naive-ui'
import type { EnvPackageTaskItem, EnvTaskItem } from '@/types/env'
import type { EnvTaskStatus, EnvType, PackageManager } from '@/types/enums'
import {
  BOOTSTRAP_STATUS,
  ENV_PACKAGE_TASK_ACTION,
  ENV_TASK_ACTION,
  ENV_TASK_STATUS,
  ENV_TYPE,
  PACKAGE_MANAGER,
  dictItem
} from '@/types/enums'
import { formatDateTime } from '@/utils/format'
import { packageNamesBrief } from './packageMeta'
import { t } from '@/i18n'

export const envTypeOptions: SelectOption[] = (Object.keys(ENV_TYPE) as EnvType[]).map((v) => ({
  get label() {
    return ENV_TYPE[v].label
  },
  value: v
}))

export const statusOptions: SelectOption[] = (Object.keys(ENV_TASK_STATUS) as EnvTaskStatus[]).map(
  (v) => ({
    get label() {
      return ENV_TASK_STATUS[v].label
    },
    value: v
  })
)

/** 「包任务」筛选的环境选项：只有提供包与扩展管理的三类环境（PageSpec 4.3.3） */
export const packageEnvTypeOptions: SelectOption[] = (['php_fpm', 'python', 'node'] as const).map(
  (v) => ({
    get label() {
      return ENV_TYPE[v].label
    },
    value: v
  })
)

export const packageManagerOptions: SelectOption[] = (
  Object.keys(PACKAGE_MANAGER) as PackageManager[]
).map((v) => ({
  get label() {
    return PACKAGE_MANAGER[v].label
  },
  value: v
}))

export function envTaskColumns(onDetail: (id: number) => void): DataTableColumns<EnvTaskItem> {
  return [
    { title: 'ID', key: 'id', width: 70 },
    {
      title: t('环境'),
      key: 'envType',
      width: 110,
      render: (row) => dictItem(ENV_TYPE, row.envType).label
    },
    {
      title: t('动作'),
      key: 'action',
      width: 90,
      render: (row) => dictItem(ENV_TASK_ACTION, row.action).label
    },
    {
      // v1.11 PHP 版本任务落在 env_install_task(target_version)；环境级任务显示「—」
      title: t('目标版本'),
      key: 'targetVersion',
      width: 90,
      render: (row) => {
        const v = row.targetVersion
        return v !== null && v !== undefined && v !== ''
          ? h('span', { style: { fontFamily: 'var(--dg-font-mono)' } }, v)
          : '—'
      }
    },
    {
      title: t('状态'),
      key: 'status',
      width: 110,
      render: (row) =>
        h(
          NTag,
          { type: dictItem(ENV_TASK_STATUS, row.status).tag, size: 'small', bordered: false },
          { default: () => dictItem(ENV_TASK_STATUS, row.status).label }
        )
    },
    {
      title: t('引导'),
      key: 'bootstrapStatus',
      width: 90,
      render: (row) => {
        if (!row.bootstrapStatus) return '—'
        const d = dictItem(BOOTSTRAP_STATUS, row.bootstrapStatus)
        const tag = h(NTag, { type: d.tag, size: 'small', bordered: false }, { default: () => d.label })
        if (!row.bootstrapNote) return tag
        return h(NTooltip, { trigger: 'hover' }, { trigger: () => tag, default: () => row.bootstrapNote })
      }
    },
    { title: t('发起者'), key: 'requestedBy', width: 100 },
    { title: t('发起时间'), key: 'createdAt', width: 170, render: (row) => formatDateTime(row.createdAt) },
    { title: t('结束时间'), key: 'finishedAt', width: 170, render: (row) => formatDateTime(row.finishedAt) },
    {
      title: t('操作'),
      key: 'actions',
      width: 80,
      render: (row) =>
        h(
          NButton,
          { size: 'small', text: true, type: 'primary', onClick: () => onDetail(row.id) },
          { default: () => t('详情') }
        )
    }
  ]
}

/** 包任务的包名列文字：单包直显；多包「a、b 等 N 个」；指定版本时后缀「@目标版本」 */
export function packageNamesText(row: Pick<EnvPackageTaskItem, 'packageNames' | 'version'>): string {
  const text = packageNamesBrief(row.packageNames)
  return row.version === null ? text : `${text}@${row.version}`
}

/** 单元格等宽字体（列渲染函数生成的节点不带调用方组件的局部样式，走主题令牌内联） */
const MONO = { fontFamily: 'var(--dg-font-mono)' }

/** 「包任务」列表列（PageSpec 4.3.3）：序号 + ID 链接（点击打开详情）；无「引导」列——
 *  包任务没有引导步骤；failed 行的状态 Tag 悬浮显示失败原因 */
export function packageTaskColumns(onDetail: (id: number) => void): DataTableColumns<EnvPackageTaskItem> {
  return [
    { title: t('序号'), key: 'index', width: 60, render: (_row, index) => index + 1 },
    {
      title: 'ID',
      key: 'id',
      width: 70,
      render: (row) =>
        h(
          NButton,
          { size: 'small', text: true, type: 'primary', onClick: () => onDetail(row.id) },
          { default: () => String(row.id) }
        )
    },
    {
      title: t('环境'),
      key: 'envType',
      width: 100,
      render: (row) => dictItem(ENV_TYPE, row.envType).label
    },
    {
      title: t('管理器'),
      key: 'manager',
      width: 100,
      render: (row) => dictItem(PACKAGE_MANAGER, row.manager).label
    },
    {
      title: t('包名'),
      key: 'packageNames',
      width: 180,
      render: (row) => {
        const text = h('span', { style: MONO }, packageNamesText(row))
        if (row.packageNames.length <= 1) return text
        return h(
          NTooltip,
          { trigger: 'hover' },
          { trigger: () => text, default: () => row.packageNames.join(t('、')) }
        )
      }
    },
    {
      title: t('动作'),
      key: 'action',
      width: 90,
      render: (row) => dictItem(ENV_PACKAGE_TASK_ACTION, row.action).label
    },
    {
      title: t('状态'),
      key: 'status',
      width: 110,
      render: (row) => {
        const d = dictItem(ENV_TASK_STATUS, row.status)
        const tag = h(NTag, { type: d.tag, size: 'small', bordered: false }, { default: () => d.label })
        if (row.status !== 'failed' || row.error === null || row.error === '') return tag
        return h(NTooltip, { trigger: 'hover' }, { trigger: () => tag, default: () => row.error ?? '' })
      }
    },
    { title: t('发起者'), key: 'requestedBy', width: 100 },
    { title: t('发起时间'), key: 'createdAt', width: 170, render: (row) => formatDateTime(row.createdAt) },
    { title: t('结束时间'), key: 'finishedAt', width: 170, render: (row) => formatDateTime(row.finishedAt) }
  ]
}
