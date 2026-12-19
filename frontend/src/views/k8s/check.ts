export interface K8sStatus {
  configured: boolean
  source: 'none' | 'stored' | 'file' | string
  server: string
  context: string
}

export interface K8sNamespace {
  name: string
  status: string
}

export interface K8sDeployment {
  name: string
  namespace: string
  replicas: number
  ready: number
  image: string
}

export interface K8sPod {
  name: string
  namespace: string
  phase: string
  ready: string
  node: string
  restarts: number
}

export interface K8sList<T> {
  items: T[]
}

export interface K8sLogTail {
  namespace: string
  name: string
  lines: string[]
}

export function namespaceOk(name: string): boolean {
  return /^[a-z0-9]([-a-z0-9]*[a-z0-9])?$/.test(name) && name.length <= 63
}
