/**
 * MongoDB Compass 连接说明（纯展示，无新接口）。
 * SSH 填在 Compass 的 Proxy/SSH 里，由 Compass 自己建隧道。
 * 连接地址里的 localhost 是服务器上的地址，不是用户电脑。
 * 密码不出现在任何可复制文本里。
 */
import { t } from '@/i18n'
import type { DbConnMode } from '@/types/enums'

export const COMPASS_SSH_PORT = 22

export interface CompassTcpGuide {
  kind: 'tcp'
  /** Compass 主界面的 URI。localhost 经 Compass 的 SSH 隧道落到服务器本机。 */
  mongoUri: string
  sshHost: string
  sshPort: number
  /** 面板里保存过登录账号时给出用户名；密码仍不展示。 */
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

/** 在服务器上能连到 MongoDB 的主机名。全零地址改成 localhost。 */
function mongoHostOnServer(host: string): string {
  const h = host.trim()
  if (h === '0.0.0.0' || h === '::' || h === '[::]' || h === '127.0.0.1') return 'localhost'
  return h
}

export function compassGuide(instance: CompassInstance, sshHost: string): CompassGuide {
  if (instance.connMode === 'socket') return { kind: 'socket' }
  const host = instance.host?.trim() ?? ''
  const port = instance.port
  if (host === '' || port === undefined || !Number.isInteger(port) || port < 1 || port > 65535) {
    return { kind: 'incomplete' }
  }
  const server = sshHost.trim() !== '' ? sshHost.trim() : t('服务器地址')
  const username = instance.credUsername?.trim() ?? ''
  return {
    kind: 'tcp',
    mongoUri: `mongodb://${mongoHostOnServer(host)}:${port}/`,
    sshHost: server,
    sshPort: COMPASS_SSH_PORT,
    username: username !== '' ? username : null
  }
}
