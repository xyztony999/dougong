import { afterEach, describe, expect, it } from 'vitest'
import { resetLang, setLang } from '@/i18n'
import {
  backupSocketUnsupported,
  backupableEngine,
  normalizeRestoreDetail,
  normalizeRestoreList,
  normalizeRestorePreview,
  normalizeRestoreSourceBase
} from '@/utils/cronback'
import drawerSource from '@/views/cron-backup/components/BackupJobDrawer.vue?raw'

afterEach(() => {
  resetLang()
})

describe('备份源可备份引擎门槛（D-18/I-12 前端镜像；v2.3 +postgres）', () => {
  it('mysql/mariadb/mongodb/postgres 可选；redis 与其他值不可选', () => {
    expect(backupableEngine('mysql')).toBe(true)
    expect(backupableEngine('mariadb')).toBe(true)
    expect(backupableEngine('mongodb')).toBe(true)
    expect(backupableEngine('postgres')).toBe(true)
    expect(backupableEngine('redis')).toBe(false)
    expect(backupableEngine('unknown')).toBe(false)
  })

  it('mongodb 与 postgres 的 socket 连接方式不支持备份；TCP 可用；mysql 族不看连接方式', () => {
    expect(backupSocketUnsupported('mongodb', 'socket')).toBe(true)
    expect(backupSocketUnsupported('postgres', 'socket')).toBe(true)
    expect(backupSocketUnsupported('mongodb', 'tcp')).toBe(false)
    expect(backupSocketUnsupported('postgres', 'tcp')).toBe(false)
    expect(backupSocketUnsupported('mysql', 'socket')).toBe(false)
    expect(backupSocketUnsupported('redis', 'socket')).toBe(false)
  })

  it('BackupJobDrawer 用统一门槛过滤实例与禁用 socket 选项，库清单对 postgres 走 databaseList', () => {
    expect(drawerSource).toContain('backupableEngine(it.engine)')
    expect(drawerSource).toContain('backupSocketUnsupported(it.engine, it.connMode)')
    // PostgreSQL 不单独走 mongoDatabaseList：默认分支即 databaseList
    expect(drawerSource).toContain("inst.engine === 'mongodb'")
    expect(drawerSource).toContain('databaseList(id)')
  })
})

describe('v0.8.1 备份还原响应归一（api v2.4 §4.4.4；Gate 2 E1 同判——api 层归一、契约类型单一来源）', () => {
  it('逐源条目：契约 ref 直通；缺失时 site_dir 取 path、database 取 实例名·库 / 整实例「·全部库」', () => {
    expect(normalizeRestoreSourceBase({ index: 1, type: 'site_dir', ref: '/var/www/a', engine: null })).toEqual({
      index: 1,
      type: 'site_dir',
      ref: '/var/www/a',
      engine: null,
      path: null,
      instanceId: null,
      instanceName: null,
      database: null
    })
    // 后端现状分支：未产出 ref（dto.go SourceItemDTO 形态 {type,path?,instanceId?,database?}）
    expect(normalizeRestoreSourceBase({ type: 'site_dir', path: '/srv/x' })?.ref).toBe('/srv/x')
    expect(
      normalizeRestoreSourceBase({ type: 'database', instanceId: 7, instanceName: 'db1', database: 'shop', engine: 'mysql' })
    ).toMatchObject({ ref: 'db1·shop', engine: 'mysql', instanceId: 7 })
    expect(
      normalizeRestoreSourceBase({ type: 'database', instanceId: 7, instanceName: 'db1' })?.ref
    ).toBe('db1·全部库')
    expect(normalizeRestoreSourceBase({ type: 'database', instanceId: 7 })?.ref).toBe('实例 7·全部库')
    // 无可推导字段 → ''（渲染层降级「—」，不虚构）；非对象 / 缺 type → null 剔除
    expect(normalizeRestoreSourceBase({ type: 'unknown' })?.ref).toBe('')
    expect(normalizeRestoreSourceBase(null)).toBeNull()
    expect(normalizeRestoreSourceBase({ path: '/x' })).toBeNull()
  })

  it('预览归一：restorable 缺失按 false、可用性缺失按 false（不虚构可用）、估算字段缺失 null', () => {
    const data = normalizeRestorePreview({
      runId: 9,
      jobId: 1,
      jobName: 'nightly',
      blockers: [{ code: 'CB_009', sourceIndex: 1, message: '备份产物缺失' }, { nope: true }],
      warnings: null,
      sources: [
        { index: 1, type: 'site_dir', path: '/var/www/a', artifactAvailable: true, targetAvailable: true },
        { index: 2, type: 'database', instanceId: 3, database: 'shop', artifactAvailable: false }
      ]
    })
    expect(data.restorable).toBe(false)
    expect(data.blockers).toHaveLength(1)
    expect(data.warnings).toEqual([])
    expect(data.sources.map((s) => s.index)).toEqual([1, 2])
    expect(data.sources[0]).toMatchObject({ ref: '/var/www/a', artifactAvailable: true, targetAvailable: true })
    expect(data.sources[1]).toMatchObject({ ref: '实例 3·shop', artifactAvailable: false, targetAvailable: false })
    expect(data.snapshotSpaceBytes).toBeNull()
    expect(data.freeSpaceBytes).toBeNull()
    expect(data.estimatedDurationSec).toBeNull()
  })

  it('清单归一：summary / rollbackOf / snapshotAvailable 缺省补齐；total 缺失取条数', () => {
    const data = normalizeRestoreList({
      items: [
        { id: 5, runId: 9, jobId: 1, jobName: 'nightly', status: 'partial', requestedBy: 'admin', startedAt: '2026-12-20T00:00:00Z', finishedAt: null, durationMs: null },
        { id: 4, runId: 9, jobId: 1, jobName: 'nightly', rollbackOf: 5, status: 'success', requestedBy: 'admin',
          startedAt: '2026-12-20T00:00:00Z', finishedAt: '2026-12-20T00:01:00Z', durationMs: 60000,
          summary: { success: 2, failure: 0, skipped: 0 }, snapshotAvailable: true }
      ]
    })
    expect(data.total).toBe(2)
    expect(data.items[0]).toMatchObject({
      rollbackOf: null,
      summary: { success: 0, failure: 0, skipped: 0 },
      snapshotAvailable: false
    })
    expect(data.items[1]).toMatchObject({ rollbackOf: 5, snapshotAvailable: true })
  })

  it('详情归一：artifact / snapshot / error 缺失按 null；canRollback 缺失按 false', () => {
    const data = normalizeRestoreDetail({
      id: 5,
      runId: 9,
      jobId: 1,
      jobName: 'nightly',
      status: 'success',
      requestedBy: 'admin',
      startedAt: '2026-12-20T00:00:00Z',
      finishedAt: '2026-12-20T00:01:00Z',
      durationMs: 60000,
      errorMessage: null,
      sources: [
        { index: 1, type: 'site_dir', ref: '/var/www/a', engine: null, artifact: { name: 'site-1.tar.gz', size: 10 }, status: 'success', error: null, snapshot: { size: 10, state: 'available' } },
        { index: 2, type: 'database', ref: 'db1·shop', engine: 'mysql', status: 'pending' }
      ]
    })
    expect(data.canRollback).toBe(false)
    expect(data.sources[0]).toMatchObject({
      artifact: { name: 'site-1.tar.gz', size: 10 },
      snapshot: { size: 10, state: 'available' }
    })
    expect(data.sources[1]).toMatchObject({ artifact: null, snapshot: null, error: null, status: 'pending' })
    expect(normalizeRestoreDetail({ sources: 'nope' }).sources).toEqual([])
  })

  it('归一器内文案随语言切换（实例 #id / ·全部库 推导文本）', () => {
    setLang('en-US')
    expect(normalizeRestoreSourceBase({ type: 'database', instanceId: 7 })?.ref).toBe('Instance 7 · all databases')
    resetLang()
    expect(normalizeRestoreSourceBase({ type: 'database', instanceId: 7 })?.ref).toBe('实例 7·全部库')
  })
})
