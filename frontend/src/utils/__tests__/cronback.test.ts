import { describe, expect, it } from 'vitest'
import { backupSocketUnsupported, backupableEngine } from '@/utils/cronback'
import drawerSource from '@/views/cron-backup/components/BackupJobDrawer.vue?raw'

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
