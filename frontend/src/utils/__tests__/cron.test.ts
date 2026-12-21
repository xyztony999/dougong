import { describe, expect, it } from 'vitest'
import { CB_ERROR_TEXT, cronValidateErrors, isStringArray } from '@/types/cron'
import type { BackupJobDetailData } from '@/types/cron'
import {
  detailSourceRefText,
  engineDisplayLabel,
  normalizeBackupJobDetail,
  normalizeBackupJobListData,
  normalizeBackupRunDetail,
  normalizeSourceRef,
  normalizeSourceRefList,
  sourceRefText
} from '../cronback'

describe('CB_ERROR_TEXT（PageSpec 第 1 节错误处理 ↔ api 3.4 CB_001~015 一一对应；v0.8.1 B1 备份还原 +CB_010~015，api-cron-backup v2.4）', () => {
  it('15 码全覆盖且键名逐字对齐', () => {
    const codes = Object.keys(CB_ERROR_TEXT)
    expect(codes).toEqual([
      'CB_001',
      'CB_002',
      'CB_003',
      'CB_004',
      'CB_005',
      'CB_006',
      'CB_007',
      'CB_008',
      'CB_009',
      'CB_010',
      'CB_011',
      'CB_012',
      'CB_013',
      'CB_014',
      'CB_015'
    ])
  })

  it('关键分流文案逐字（PageSpec 第 1 节）', () => {
    expect(CB_ERROR_TEXT['CB_003']).toBe('该任务已不存在（可能已在面板外修改）')
    expect(CB_ERROR_TEXT['CB_005']).toBe('名称已存在')
    expect(CB_ERROR_TEXT['CB_006']).toBe('该任务已有备份正在执行，请稍后再试')
    expect(CB_ERROR_TEXT['CB_008']).toBe('仅成功的执行记录可下载产物')
    expect(CB_ERROR_TEXT['CB_009']).toContain('产物文件已缺失')
  })
})

describe('cronValidateErrors（CB_002 data.errors[] 段位级错误提取）', () => {
  it('合法 errors 数组提取', () => {
    expect(cronValidateErrors({ errors: ['分钟段越界（0-59）', '小时段非法'] })).toEqual([
      '分钟段越界（0-59）',
      '小时段非法'
    ])
  })

  it('形状不符回退空数组（走兜底文案）', () => {
    expect(cronValidateErrors(null)).toEqual([])
    expect(cronValidateErrors('oops')).toEqual([])
    expect(cronValidateErrors({ errors: 'not-array' })).toEqual([])
    expect(cronValidateErrors({ fields: [{ field: 'expr', message: 'x' }] })).toEqual([])
  })
})

describe('isStringArray（unknown 收窄，禁 any 纪律的运行时通道）', () => {
  it('仅全 string 数组通过', () => {
    expect(isStringArray([])).toBe(true)
    expect(isStringArray(['a', 'b'])).toBe(true)
    expect(isStringArray(['a', 1])).toBe(false)
    expect(isStringArray(undefined)).toBe(false)
    expect(isStringArray(null)).toBe(false)
  })
})

describe('normalizeSourceRef（Gate 2 E1：契约 ref 直通 / 后端现状 {type,path?,instanceId?,database?} 推导）', () => {
  it('契约形状 {type, ref} 直通（后端补 ref 后零改动接管；engine 缺省归 null）', () => {
    expect(normalizeSourceRef({ type: 'site_dir', ref: '/var/www/a' })).toEqual({
      type: 'site_dir',
      ref: '/var/www/a',
      engine: null
    })
    expect(
      normalizeSourceRef({ type: 'database', ref: 'mysql 127.0.0.1:3306·mydb', engine: 'mysql' })
    ).toEqual({
      type: 'database',
      ref: 'mysql 127.0.0.1:3306·mydb',
      engine: 'mysql'
    })
  })

  it('后端现状 site_dir → ref=path（dto.go SourceItemDTO 实际下发形状）', () => {
    expect(normalizeSourceRef({ type: 'site_dir', path: '/var/www/a' })).toEqual({
      type: 'site_dir',
      ref: '/var/www/a',
      engine: null
    })
  })

  it('后端现状 database → 实例·库；缺库=整实例（instanceId 为快照事实，D-12 同判）', () => {
    expect(normalizeSourceRef({ type: 'database', instanceId: 3, database: 'mydb' })).toEqual({
      type: 'database',
      ref: '实例 3·mydb',
      engine: null
    })
    expect(normalizeSourceRef({ type: 'database', instanceId: 3 })).toEqual({
      type: 'database',
      ref: '实例 3',
      engine: null
    })
  })

  it('无可推导字段 → ref 空串降级（渲染层降级不崩溃，不虚构）', () => {
    expect(normalizeSourceRef({ type: 'site_dir' })).toEqual({
      type: 'site_dir',
      ref: '',
      engine: null
    })
    expect(normalizeSourceRef({ type: 'database' })).toEqual({
      type: 'database',
      ref: '',
      engine: null
    })
    expect(normalizeSourceRef({ type: 'database', database: 'mydb' })).toEqual({
      type: 'database',
      ref: '',
      engine: null
    })
  })

  it('非对象/缺 type → null 剔除（协议违规不构造行）', () => {
    expect(normalizeSourceRef(null)).toBeNull()
    expect(normalizeSourceRef('oops')).toBeNull()
    expect(normalizeSourceRef({ ref: '/x' })).toBeNull()
  })

  it('归一输出恒满足契约形状（type: string、ref: string、engine: string|null——消费端不再对 undefined 崩）', () => {
    const inputs: unknown[] = [
      { type: 'site_dir', ref: '/a', engine: null },
      { type: 'site_dir', path: '/b' },
      { type: 'database', instanceId: 1, database: 'd', engine: 'mongodb' },
      { type: 'site_dir' },
      { type: 'weird', path: '/c' }
    ]
    for (const n of normalizeSourceRefList(inputs)) {
      expect(typeof n.type).toBe('string')
      expect(typeof n.ref).toBe('string')
      expect(n.engine === null || typeof n.engine === 'string').toBe(true)
    }
    expect(normalizeSourceRefList(inputs)).toHaveLength(5)
  })

  it('normalizeSourceRefList 非数组容忍为空清单', () => {
    expect(normalizeSourceRefList(undefined)).toEqual([])
    expect(normalizeSourceRefList(null)).toEqual([])
    expect(normalizeSourceRefList([null, { type: 'site_dir', path: '/a' }])).toEqual([
      { type: 'site_dir', ref: '/a', engine: null }
    ])
  })
})

describe('v0.7 engine 归一（api-cron-backup v2.0 D-10/D-18：实例已移除=null，并行期字段缺失如实降级）', () => {
  it('engine 字符串直通 / 空串与缺失归 null（不虚构引擎）', () => {
    expect(normalizeSourceRef({ type: 'database', instanceId: 1, engine: 'mongodb' })?.engine).toBe(
      'mongodb'
    )
    expect(normalizeSourceRef({ type: 'database', instanceId: 1, engine: '' })?.engine).toBeNull()
    expect(normalizeSourceRef({ type: 'database', instanceId: 1, engine: null })?.engine).toBeNull()
    expect(
      normalizeSourceRef({ type: 'database', instanceId: 1, engine: 42 })?.engine
    ).toBeNull()
  })
})

describe('normalizeBackupJobListData / normalizeBackupRunDetail（api 层接线管线断言）', () => {
  it('job list items[].sourceSummary 逐项归一 + enabled 归一（后端现状形状入 → 契约形状出）', () => {
    const raw = {
      items: [
        {
          id: 1,
          name: 'j',
          sourceSummary: [
            { type: 'site_dir', path: '/var/www/a' },
            { type: 'database', instanceId: 2, database: 'mydb', engine: 'mysql' }
          ],
          targetType: 'local',
          targetBrief: '/backups',
          retentionCount: 7,
          scheduleCron: '0 3 * * *',
          enabled: false,
          nextFireAt: null,
          lastRun: null
        }
      ]
    }
    const data = normalizeBackupJobListData(raw)
    expect(data.items[0].sourceSummary).toEqual([
      { type: 'site_dir', ref: '/var/www/a', engine: null },
      { type: 'database', ref: '实例 2·mydb', engine: 'mysql' }
    ])
    expect(data.items[0].enabled).toBe(false)
  })

  it('enabled 并行期归一：缺失 → true（迁移 021 DEFAULT 1 同语义，不虚构停用）；仅显式 false 停用', () => {
    const raw = {
      items: [
        { id: 1, name: 'a', sourceSummary: [], targetType: 'local', targetBrief: '', retentionCount: 1, scheduleCron: '* * * * *', nextFireAt: null, lastRun: null },
        { id: 2, name: 'b', sourceSummary: [], targetType: 'local', targetBrief: '', retentionCount: 1, scheduleCron: '* * * * *', enabled: true, nextFireAt: null, lastRun: null }
      ]
    }
    const data = normalizeBackupJobListData(raw)
    expect(data.items[0].enabled).toBe(true) // 字段缺失（后端并行期）按启用
    expect(data.items[1].enabled).toBe(true)
    const disabled = normalizeBackupJobListData({
      items: [{ id: 3, name: 'c', sourceSummary: [], targetType: 'local', targetBrief: '', retentionCount: 1, scheduleCron: '* * * * *', enabled: false, nextFireAt: null, lastRun: null }]
    })
    expect(disabled.items[0].enabled).toBe(false)
  })

  it('run detail sources 逐项归一；契约 ref 已有则直通不改写', () => {
    const raw = {
      id: 9,
      jobId: 1,
      jobName: 'j',
      trigger: 'manual',
      status: 'success',
      startedAt: '2026-11-14T00:00:00Z',
      finishedAt: '2026-11-14T00:01:00Z',
      durationMs: 60000,
      artifactPath: '/backups/j/x',
      artifactSize: 1024,
      files: [{ name: 'site-1.tar.gz', size: 1024 }],
      errorMessage: null,
      sources: [
        { type: 'site_dir', ref: '/原生 ref 直通' },
        { type: 'database', instanceId: 5, engine: 'mariadb' }
      ]
    }
    const data = normalizeBackupRunDetail(raw)
    expect(data.sources).toEqual([
      { type: 'site_dir', ref: '/原生 ref 直通', engine: null },
      { type: 'database', ref: '实例 5', engine: 'mariadb' }
    ])
  })

  it('坏形状容忍：非对象直通不构造（后续渲染层空态/拦截器暴露，不在归一器吞错）', () => {
    expect(normalizeBackupJobListData(null)).toBe(null)
    expect(normalizeBackupRunDetail(undefined)).toBe(undefined)
  })
})

describe('v0.7 normalizeBackupJobDetail（api v2.0 D-15：sourceItems database 项 engine 归一）', () => {
  function detailFixture(sourceItems: unknown[]): unknown {
    return {
      id: 5,
      name: 'nightly',
      sourceItems,
      targetType: 'rsync',
      targetConfig: { host: 'bak', user: 'root', port: 22, path: '/backups' },
      retentionCount: 7,
      scheduleCron: '0 3 * * *',
      enabled: true,
      nextFireAt: null,
      lastRun: null,
      createdAt: '2026-11-30T00:00:00Z',
      updatedAt: '2026-11-30T00:00:00Z'
    }
  }

  it('database 项 engine 直通 / 缺失归 null（并行期降级为「实例已移除」呈现）；site_dir 项不动', () => {
    const data = normalizeBackupJobDetail(
      detailFixture([
        { type: 'site_dir', path: '/var/www/a' },
        { type: 'database', instanceId: 3, database: 'mydb', engine: 'mongodb' },
        { type: 'database', instanceId: 4 } // 整实例项：无 database 键 + engine 缺失
      ])
    ) as BackupJobDetailData
    expect(data.sourceItems[0]).toEqual({ type: 'site_dir', path: '/var/www/a' })
    expect(data.sourceItems[1]).toEqual({
      type: 'database',
      instanceId: 3,
      database: 'mydb',
      engine: 'mongodb'
    })
    expect(data.sourceItems[2]).toEqual({ type: 'database', instanceId: 4, engine: null })
  })

  it('形状契约直通：targetConfig/enabled 透传不改写', () => {
    const data = normalizeBackupJobDetail(detailFixture([])) as BackupJobDetailData
    expect(data.enabled).toBe(true)
    expect(data.targetConfig).toEqual({ host: 'bak', user: 'root', port: 22, path: '/backups' })
  })
})

describe('v0.7 呈现助手（PageSpec admin v1.1 4.2.2/第 6 节）', () => {
  it('engineDisplayLabel：db_engine 字典映射 / 未知值原样 / null → null', () => {
    expect(engineDisplayLabel('mysql')).toBe('MySQL')
    expect(engineDisplayLabel('mariadb')).toBe('MariaDB')
    expect(engineDisplayLabel('mongodb')).toBe('MongoDB')
    expect(engineDisplayLabel('redis')).toBe('Redis')
    expect(engineDisplayLabel('future_engine')).toBe('future_engine') // 未知值不虚构
    expect(engineDisplayLabel(null)).toBeNull()
  })

  it('sourceRefText：MongoDB 整实例 ref「·*」→「·全部库」；其余原样', () => {
    expect(sourceRefText('mongo-main·*')).toBe('mongo-main·全部库')
    expect(sourceRefText('mongo-main·mydb')).toBe('mongo-main·mydb')
    expect(sourceRefText('实例 3·mydb')).toBe('实例 3·mydb')
    expect(sourceRefText('')).toBe('')
  })

  it('detailSourceRefText：site_dir=path；database=实例 #id·库 / 整实例→「全部库」', () => {
    expect(detailSourceRefText({ type: 'site_dir', path: '/var/www/a' })).toBe('/var/www/a')
    expect(
      detailSourceRefText({ type: 'database', instanceId: 7, database: 'mydb', engine: 'mysql' })
    ).toBe('实例 #7·mydb')
    expect(
      detailSourceRefText({ type: 'database', instanceId: 7, engine: null })
    ).toBe('实例 #7·全部库')
    expect(
      detailSourceRefText({ type: 'database', instanceId: 7, database: '', engine: null })
    ).toBe('实例 #7·全部库') // 空串与缺键同判整实例
  })
})
