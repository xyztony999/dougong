/** 工作台与建表的纯函数。服务端仍会再检查一次。 */
import { t } from '@/i18n'

const READ_WORDS = new Set(['SELECT', 'WITH', 'SHOW', 'EXPLAIN', 'VALUES', 'TABLE', 'DESC', 'DESCRIBE'])

export function sqlRejectReason(raw: string): string | null {
  const text = raw.trim()
  if (text === '') return t('请输入一条语句')
  let body = text
  if (body.endsWith(';')) body = body.slice(0, -1).trim()
  if (body === '' || body.includes(';')) return t('一次只能执行一条语句')
  return null
}

export function sqlNeedsConfirm(raw: string): boolean {
  if (sqlRejectReason(raw) !== null) return false
  let body = raw.trim()
  if (body.endsWith(';')) body = body.slice(0, -1).trim()
  while (body.startsWith('(')) body = body.slice(1).trim()
  const word = /^[A-Za-z]+/.exec(body)?.[0]?.toUpperCase() ?? ''
  return !READ_WORDS.has(word)
}

export type ColumnTypeValue = 'int' | 'bigint' | 'varchar' | 'text' | 'datetime' | 'decimal' | 'bool'

export const COLUMN_TYPE_OPTIONS: { label: string; value: ColumnTypeValue }[] = [
  { label: '整数', value: 'int' },
  { label: '大整数', value: 'bigint' },
  { label: '短文本', value: 'varchar' },
  { label: '长文本', value: 'text' },
  { label: '日期时间', value: 'datetime' },
  { label: '小数', value: 'decimal' },
  { label: '是否', value: 'bool' }
]

export interface ColumnDraft {
  name: string
  type: ColumnTypeValue
  length: number
  precision: number
  scale: number
  nullable: boolean
  primaryKey: boolean
}

const IDENT_RE = /^[A-Za-z_][A-Za-z0-9_]{0,63}$/

export function emptyColumn(): ColumnDraft {
  return {
    name: '',
    type: 'varchar',
    length: 255,
    precision: 10,
    scale: 2,
    nullable: true,
    primaryKey: false
  }
}

export function columnDraftError(col: ColumnDraft): string | null {
  if (!IDENT_RE.test(col.name)) {
    return t('列名只能包含字母、数字和下划线，并且要以字母或下划线开头')
  }
  if (col.type === 'varchar' && (col.length < 1 || col.length > 16383)) {
    return t('短文本长度须为 1 到 16383')
  }
  if (col.type === 'decimal' && (col.precision < 1 || col.precision > 65 || col.scale < 0 || col.scale > col.precision)) {
    return t('小数的精度须为 1 到 65，小数位数不能超过精度')
  }
  if (col.primaryKey && col.type === 'text') return t('长文本不能作为主键')
  if (col.primaryKey && col.nullable) return t('主键不能为空')
  return null
}

export function createTableError(table: string, columns: ColumnDraft[]): string | null {
  if (!IDENT_RE.test(table)) {
    return t('表名只能包含字母、数字和下划线，并且要以字母或下划线开头')
  }
  if (columns.length === 0) return t('请至少添加一列')
  const names = new Set<string>()
  let pk = 0
  for (const col of columns) {
    const err = columnDraftError(col)
    if (err !== null) return err
    if (names.has(col.name)) return t('列名重复')
    names.add(col.name)
    if (col.primaryKey) pk += 1
  }
  if (pk > 1) return t('只能有一个主键')
  return null
}
