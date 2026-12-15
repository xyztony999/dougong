/**
 * MongoDB Compass 连接说明（纯展示，无新接口）。
 * 数据库端口不对外开放：用户在自己的电脑上做 SSH 本地转发，Compass 只连 127.0.0.1。
 * 密码不出现在命令或连接串里。
 */
import type { DbConnMode } from '@/types/enums'

/** 本机转发端口。固定不用实例端口，避免和用户电脑上已有的 MongoDB 抢 27017。 */
export const COMPASS_LOCAL_PORT = 27018

export interface CompassTcpGuide {
  kind: 'tcp'
  sshCommand: string
  compassUri: string
  remoteTarget: string
  localPort: number
  username: string | null
}

export interface CompassBlockedGuide {
  kind: 'socket' | 'incomplete'
}

export type CompassGuide = CompassTcpGuide | CompassBlockedGuide

export interface CompassInstance {
  connMode: DbConnMode
  host?: string
  port?: number
  credUsername?: string
}

/** 0.0.0.0 / :: 不能当作隧道对端，改连这台机器的回环。 */
function tunnelHost(host: string): string {
  const h = host.trim()
  if (h === '0.0.0.0' || h === '::' || h === '[::]') return '127.0.0.1'
  return h
}

export function compassGuide(instance: CompassInstance, sshHost: string): CompassGuide {
  if (instance.connMode === 'socket') return { kind: 'socket' }
  const host = instance.host?.trim() ?? ''
  const port = instance.port
  if (host === '' || port === undefined || !Number.isInteger(port) || port < 1 || port > 65535) {
    return { kind: 'incomplete' }
  }
  const remoteTarget = `${tunnelHost(host)}:${port}`
  const server = sshHost.trim() !== '' ? sshHost.trim() : '服务器地址'
  const sshCommand = `ssh -N -L ${COMPASS_LOCAL_PORT}:${remoteTarget} 你的SSH用户@${server}`
  const username = instance.credUsername?.trim() ?? ''
  const userPart = username !== '' ? `${encodeURIComponent(username)}@` : ''
  const compassUri = `mongodb://${userPart}127.0.0.1:${COMPASS_LOCAL_PORT}/?authSource=admin`
  return {
    kind: 'tcp',
    sshCommand,
    compassUri,
    remoteTarget,
    localPort: COMPASS_LOCAL_PORT,
    username: username !== '' ? username : null
  }
}
