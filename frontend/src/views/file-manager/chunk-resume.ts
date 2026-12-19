/**
 * 分块上传断点（v0.8）：刷新后用同一个 uploadId 接着传。
 * 会话记在 sessionStorage，服务端 chunk-status 才是已收到块的依据。
 */

const STORAGE_KEY = 'dougong.file.chunkUploads'

export interface ChunkUploadSession {
  uploadId: string
  dir: string
  fileName: string
  totalSize: number
  totalChunks: number
}

export interface KeyValueStorage {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
  removeItem(key: string): void
}

function isSession(v: unknown): v is ChunkUploadSession {
  if (typeof v !== 'object' || v === null) return false
  const o = v as Record<string, unknown>
  return (
    typeof o.uploadId === 'string' &&
    o.uploadId !== '' &&
    typeof o.dir === 'string' &&
    typeof o.fileName === 'string' &&
    typeof o.totalSize === 'number' &&
    typeof o.totalChunks === 'number'
  )
}

function readAll(storage: KeyValueStorage): ChunkUploadSession[] {
  try {
    const raw = storage.getItem(STORAGE_KEY)
    if (raw === null || raw === '') return []
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed.filter(isSession)
  } catch {
    return []
  }
}

function writeAll(storage: KeyValueStorage, rows: ChunkUploadSession[]): void {
  try {
    if (rows.length === 0) {
      storage.removeItem(STORAGE_KEY)
      return
    }
    storage.setItem(STORAGE_KEY, JSON.stringify(rows))
  } catch {
    // 存储满或被禁用时退回普通上传，不打断当前请求
  }
}

export function findChunkSession(
  storage: KeyValueStorage | null,
  dir: string,
  fileName: string,
  totalSize: number,
  totalChunks: number
): ChunkUploadSession | null {
  if (storage === null) return null
  return (
    readAll(storage).find(
      (s) =>
        s.dir === dir &&
        s.fileName === fileName &&
        s.totalSize === totalSize &&
        s.totalChunks === totalChunks
    ) ?? null
  )
}

export function saveChunkSession(storage: KeyValueStorage | null, session: ChunkUploadSession): void {
  if (storage === null) return
  const rows = readAll(storage).filter((s) => s.uploadId !== session.uploadId)
  const withoutSameFile = rows.filter(
    (s) =>
      !(
        s.dir === session.dir &&
        s.fileName === session.fileName &&
        s.totalSize === session.totalSize &&
        s.totalChunks === session.totalChunks
      )
  )
  withoutSameFile.push(session)
  writeAll(storage, withoutSameFile)
}

export function removeChunkSession(storage: KeyValueStorage | null, uploadId: string): void {
  if (storage === null || uploadId === '') return
  writeAll(
    storage,
    readAll(storage).filter((s) => s.uploadId !== uploadId)
  )
}

export function sessionsInDir(storage: KeyValueStorage | null, dir: string): ChunkUploadSession[] {
  if (storage === null || dir === '') return []
  return readAll(storage).filter((s) => s.dir === dir)
}

/** 已收到的块序号。非整数、负数丢掉。 */
export function receivedIndexSet(received: readonly number[] | null | undefined): Set<number> {
  const set = new Set<number>()
  if (!Array.isArray(received)) return set
  for (const n of received) {
    if (typeof n === 'number' && Number.isInteger(n) && n >= 0) set.add(n)
  }
  return set
}
