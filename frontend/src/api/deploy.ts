import type { DeployResult, DeployTemplateList } from '@/views/deploy/check'
import { request } from './http'

export type { DeployResult, DeployTemplateList }

export function deployTemplates(): Promise<DeployTemplateList> {
  return request<DeployTemplateList>('/deploy/templates')
}

export function deployUp(body: {
  templateId: string
  directory: string
  hostPort: number
}): Promise<DeployResult> {
  return request<DeployResult>('/deploy/up', { method: 'POST', body })
}
