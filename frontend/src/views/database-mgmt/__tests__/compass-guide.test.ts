import { describe, expect, it } from 'vitest'
import { COMPASS_SSH_PORT, compassGuide } from '../compass-guide'

describe('Compass 连接说明', () => {
  it('TCP：地址是服务器上的 localhost，SSH 主机是面板地址，不含密码和 ssh 命令', () => {
    const guide = compassGuide(
      { connMode: 'tcp', host: '127.0.0.1', port: 27017, credUsername: 'dougong' },
      '203.0.113.10'
    )
    expect(guide.kind).toBe('tcp')
    if (guide.kind !== 'tcp') return
    expect(guide.mongoUri).toBe('mongodb://localhost:27017/')
    expect(guide.sshHost).toBe('203.0.113.10')
    expect(guide.sshPort).toBe(COMPASS_SSH_PORT)
    expect(guide.username).toBe('dougong')
    expect(guide.mongoUri).not.toContain('dougong')
    expect(guide.mongoUri).not.toContain('password')
    expect(JSON.stringify(guide)).not.toContain('ssh -N')
  })

  it('监听地址是 0.0.0.0 时，连接地址仍写 localhost', () => {
    const guide = compassGuide({ connMode: 'tcp', host: '0.0.0.0', port: 27017 }, '10.0.0.8')
    expect(guide.kind).toBe('tcp')
    if (guide.kind !== 'tcp') return
    expect(guide.mongoUri).toBe('mongodb://localhost:27017/')
    expect(guide.username).toBeNull()
  })

  it('套接字实例不生成连接说明', () => {
    expect(compassGuide({ connMode: 'socket' }, 'h').kind).toBe('socket')
  })

  it('没有地址或端口时不生成说明', () => {
    expect(compassGuide({ connMode: 'tcp', host: '127.0.0.1' }, 'h').kind).toBe('incomplete')
  })
})
