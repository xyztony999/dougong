import { describe, expect, it } from 'vitest'
import { hostPortOk, projectNameOk } from '@/views/deploy/check'
import { namespaceOk } from '@/views/k8s/check'

describe('一键部署表单', () => {
  it('接受合法目录名和端口', () => {
    expect(projectNameOk('/opt/whoami')).toBe(true)
    expect(projectNameOk('D:\\opt\\nginx-demo')).toBe(true)
    expect(projectNameOk('/opt/MyApp')).toBe(false)
    expect(projectNameOk('/')).toBe(false)
    expect(hostPortOk(8080)).toBe(true)
    expect(hostPortOk(0)).toBe(false)
    expect(hostPortOk(65536)).toBe(false)
  })
})

describe('Kubernetes 名称', () => {
  it('只接受小写命名空间', () => {
    expect(namespaceOk('default')).toBe(true)
    expect(namespaceOk('kube-system')).toBe(true)
    expect(namespaceOk('Bad_Name')).toBe(false)
    expect(namespaceOk('../etc')).toBe(false)
  })
})
