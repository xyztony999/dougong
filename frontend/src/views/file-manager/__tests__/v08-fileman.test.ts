import { readFileSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import { ApiError } from '@/api/http'
import indexSource from '../index.vue?raw'
import { fileActionError } from '../errors'
import {
  findChunkSession,
  receivedIndexSet,
  removeChunkSession,
  saveChunkSession,
  sessionsInDir,
  type KeyValueStorage
} from '../chunk-resume'
import { trashCleanupDaysError, trashCleanupSummary } from '../trash-cleanup-text'

const routes = readFileSync(
  path.resolve(__dirname, '../../../../../backend/internal/api/fileman/routes.go'),
  'utf8'
)

class MemoryStorage implements KeyValueStorage {
  private data = new Map<string, string>()
  getItem(key: string): string | null {
    return this.data.get(key) ?? null
  }
  setItem(key: string, value: string): void {
    this.data.set(key, value)
  }
  removeItem(key: string): void {
    this.data.delete(key)
  }
}

describe('分块续传会话', () => {
  const session = {
    uploadId: 'abc',
    dir: '/data',
    fileName: 'movie.bin',
    totalSize: 10,
    totalChunks: 2
  }

  it('保存后按目录、文件名、大小和块数找回同一个 uploadId', () => {
    const storage = new MemoryStorage()
    saveChunkSession(storage, session)
    expect(findChunkSession(storage, '/data', 'movie.bin', 10, 2)?.uploadId).toBe('abc')
    expect(findChunkSession(storage, '/data', 'movie.bin', 11, 2)).toBeNull()
    expect(sessionsInDir(storage, '/data').map((s) => s.fileName)).toEqual(['movie.bin'])
    expect(sessionsInDir(storage, '/other')).toEqual([])
  })

  it('同一文件再次保存替换旧 uploadId，完成后按 uploadId 删除', () => {
    const storage = new MemoryStorage()
    saveChunkSession(storage, session)
    saveChunkSession(storage, { ...session, uploadId: 'def' })
    expect(findChunkSession(storage, '/data', 'movie.bin', 10, 2)?.uploadId).toBe('def')
    expect(sessionsInDir(storage, '/data')).toHaveLength(1)
    removeChunkSession(storage, 'def')
    expect(findChunkSession(storage, '/data', 'movie.bin', 10, 2)).toBeNull()
  })

  it('已收到的块序号只保留非负整数', () => {
    expect([...receivedIndexSet([2, 0, 2, -1, 1.5])].sort((a, b) => a - b)).toEqual([0, 2])
    expect(receivedIndexSet(null).size).toBe(0)
  })

  it('没有存储时不报错', () => {
    expect(findChunkSession(null, '/data', 'a', 1, 1)).toBeNull()
    saveChunkSession(null, session)
    removeChunkSession(null, 'abc')
  })
})

describe('回收站自动清理文案', () => {
  it('关闭时说明不会删，开启时写明天数', () => {
    expect(trashCleanupSummary(false, 7)).toContain('已关闭')
    expect(trashCleanupSummary(false, 7)).toContain('只删除回收站里超过保留天数的条目')
    expect(trashCleanupSummary(true, 14)).toBe('自动清理已开启，保留 14 天。超过 14 天的条目会被删除。')
  })

  it('天数只接受 1 到 90 的整数', () => {
    expect(trashCleanupDaysError(1)).toBeNull()
    expect(trashCleanupDaysError(90)).toBeNull()
    expect(trashCleanupDaysError(0)).toBe('保留天数须在 1 到 90 之间')
    expect(trashCleanupDaysError(91)).toBe('保留天数须在 1 到 90 之间')
    expect(trashCleanupDaysError(null)).toBe('保留天数须在 1 到 90 之间')
    expect(trashCleanupDaysError(1.5)).toBe('保留天数须在 1 到 90 之间')
  })
})

describe('打包下载超限提示', () => {
  it('FILE_017 展示服务端说明', () => {
    const info = fileActionError(
      new ApiError('FILE_017', '目录超出打包下载上限', {
        reason: '目录内文件超过 10000 个，无法打包下载'
      })
    )
    expect(info).toEqual({
      level: 'warning',
      text: '目录内文件超过 10000 个，无法打包下载',
      refreshAfter: false
    })
  })

  it('保留天数非法时展示字段说明', () => {
    const info = fileActionError(
      new ApiError('FILE_001', '路径形态非法', {
        fields: [{ field: 'retainDays', message: '保留天数须在 1 到 90 之间' }]
      })
    )
    expect(info?.text).toBe('保留天数须在 1 到 90 之间')
  })
})

describe('打包下载只给管理员', () => {
  it('后端：目录打包下载和单文件下载同受 file.download 权限（v2.12 权限键，readonly 无）', () => {
    expect(routes).toContain(`download := rg.Group("", middleware.AuthRequired(m.auth),\n\t\tmiddleware.RequirePerm(authsvc.PermFileDownload))`)
    expect(routes).toContain(`download.GET("/entry/download", m.h.Download)`)
    expect(routes).toContain(`download.GET("/entry/archive-download", m.h.ArchiveDownload)`)
    expect(routes).not.toContain('both.GET("/entry/archive-download"')
  })

  it('前端：工具栏、图标卡片、名称列三处入口都只在管理员下出现', () => {
    const template = indexSource.slice(indexSource.indexOf('<template>'))
    const tags = template.match(/<n-button\b[^>]*>/g) ?? []
    const archiveTags = tags.filter((tag) => tag.includes('onArchiveDownload'))
    expect(archiveTags).toHaveLength(2)
    for (const tag of archiveTags) expect(tag).toContain('v-if="authStore.isAdmin')

    const render = indexSource.slice(
      indexSource.indexOf('function renderName'),
      indexSource.indexOf('const columns')
    )
    const gate = render.indexOf('if (authStore.isAdmin) {')
    const call = render.indexOf('onArchiveDownload(row.path)')
    expect(gate).toBeGreaterThan(-1)
    expect(call).toBeGreaterThan(gate)
    expect(call - gate).toBeLessThan(200)
  })
})
