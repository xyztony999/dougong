export interface DeployTemplate {
  id: string
  name: string
  summary: string
  image: string
  containerPort: number
}

export interface DeployTemplateList {
  items: DeployTemplate[]
}

export interface DeployResult {
  templateId: string
  projectName: string
  directory: string
  configFile: string
  hostPort: number
  started: boolean
}

/** 目录名会当作 compose 项目名。 */
export function projectNameOk(directory: string): boolean {
  const name = directory.trim().replace(/[\\/]+$/, '').split(/[\\/]/).pop() ?? ''
  return /^[a-z0-9][a-z0-9-]{0,63}$/.test(name)
}

export function hostPortOk(port: number | null): boolean {
  return typeof port === 'number' && Number.isInteger(port) && port >= 1 && port <= 65535
}
