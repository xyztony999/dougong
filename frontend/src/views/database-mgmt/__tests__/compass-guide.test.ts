import { describe, expect, it } from 'vitest'
import { COMPASS_LOCAL_PORT, compassGuide } from '../compass-guide'

describe('Compass SSH 隧道说明', () => {
  it('TCP：本机固定端口转发到实例地址，连接串不含密码', () => {
    const guide = compassGuide(
      { connMode: 'tcp', host: '127.0.0.1', port: 27017, credUsername: 'dougong' },
      'db.example.com'
    )
    expect(guide.kind).toBe('tcp')
    if (guide.kind !== 'tcp') return
    expect(guide.localPort).toBe(COMPASS_LOCAL_PORT)
    expect(guide.sshCommand).toBe(
      'ssh -N -L 27018:127.0.0.1:27017 你的SSH用户@db.example.com'
    )
    expect(guide.compassUri).toBe('mongodb://dougong@127.0.0.1:27018/?authSource=admin')
    expect(guide.sshCommand).not.toContain('password')
    expect(guide.compassUri).not.toContain('password')
  })

  it('监听地址是 0.0.0.0 时，隧道对端改成 127.0.0.1', () => {
    const guide = compassGuide({ connMode: 'tcp', host: '0.0.0.0', port: 27017 }, '10.0.0.8')
    expect(guide.kind).toBe('tcp')
    if (guide.kind !== 'tcp') return
    expect(guide.remoteTarget).toBe('127.0.0.1:27017')
    expect(guide.compassUri).not.toContain('@')
  })

  it('套接字实例不生成隧道命令', () => {
    expect(compassGuide({ connMode: 'socket' }, 'h').kind).toBe('socket')
  })

  it('没有地址或端口时不生成命令', () => {
    expect(compassGuide({ connMode: 'tcp', host: '127.0.0.1' }, 'h').kind).toBe('incomplete')
  })
})
