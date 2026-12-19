import type { K8sDeployment, K8sList, K8sLogTail, K8sNamespace, K8sPod, K8sStatus } from '@/views/k8s/check'
import { request } from './http'

export function k8sStatus(): Promise<K8sStatus> {
  return request<K8sStatus>('/k8s/status')
}

export function k8sSave(kubeconfig: string): Promise<K8sStatus> {
  return request<K8sStatus>('/k8s/config/save', { method: 'POST', body: { kubeconfig } })
}

export function k8sClear(): Promise<K8sStatus> {
  return request<K8sStatus>('/k8s/config/clear', { method: 'POST', body: {} })
}

export function k8sNamespaces(): Promise<K8sList<K8sNamespace>> {
  return request<K8sList<K8sNamespace>>('/k8s/namespace/list')
}

export function k8sDeployments(namespace: string): Promise<K8sList<K8sDeployment>> {
  return request<K8sList<K8sDeployment>>('/k8s/deployment/list', { query: { namespace } })
}

export function k8sPods(namespace: string): Promise<K8sList<K8sPod>> {
  return request<K8sList<K8sPod>>('/k8s/pod/list', { query: { namespace } })
}

export function k8sPodLogs(namespace: string, name: string, tail = 200): Promise<K8sLogTail> {
  return request<K8sLogTail>('/k8s/pod/logs', { query: { namespace, name, tail } })
}

export function k8sScale(namespace: string, name: string, replicas: number): Promise<{ replicas: number }> {
  return request('/k8s/deployment/scale', {
    method: 'POST',
    body: { namespace, name, replicas }
  })
}

export function k8sRestart(namespace: string, name: string): Promise<{ restartedAt: string }> {
  return request('/k8s/deployment/restart', { method: 'POST', body: { namespace, name } })
}

export function k8sDeletePod(namespace: string, name: string): Promise<{ deleted: boolean }> {
  return request('/k8s/pod/delete', { method: 'POST', body: { namespace, name } })
}
