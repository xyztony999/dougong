import { describe, expect, it } from 'vitest'
import { createTableError, emptyColumn, sqlNeedsConfirm, sqlRejectReason } from '../sql-workbench'

describe('SQL 工作台', () => {
  it('空语句和多条语句会被拦住', () => {
    expect(sqlRejectReason('  ')).toBe('请输入一条语句')
    expect(sqlRejectReason(';')).toBe('一次只能执行一条语句')
    expect(sqlRejectReason('SELECT 1; SELECT 2')).toBe('一次只能执行一条语句')
    expect(sqlRejectReason('SELECT 1')).toBeNull()
    expect(sqlRejectReason('SELECT 1;')).toBeNull()
  })

  it('查询直接执行，写入先确认', () => {
    expect(sqlNeedsConfirm('select 1')).toBe(false)
    expect(sqlNeedsConfirm('WITH t AS (SELECT 1) SELECT * FROM t')).toBe(false)
    expect(sqlNeedsConfirm('INSERT INTO t VALUES (1)')).toBe(true)
    expect(sqlNeedsConfirm('delete from t;')).toBe(true)
    expect(sqlNeedsConfirm('  ')).toBe(false)
  })
})

describe('建表草稿', () => {
  it('拒绝坏表名、重复列和两个主键', () => {
    const col = emptyColumn()
    col.name = 'id'
    col.type = 'bigint'
    col.primaryKey = true
    col.nullable = false
    expect(createTableError('1bad', [col])).toContain('表名')
    expect(createTableError('notes', [col, { ...col }])).toBe('列名重复')
    const other = emptyColumn()
    other.name = 'name'
    other.primaryKey = true
    other.nullable = false
    expect(createTableError('notes', [col, other])).toBe('只能有一个主键')
    expect(createTableError('notes', [col])).toBeNull()
  })
})
