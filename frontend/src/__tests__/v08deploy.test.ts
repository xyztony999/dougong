import { describe, expect, it } from 'vitest'
import { validateDeployDirectory, validateDeployPort } from '@/views/deploy/check'
import { namespaceOk } from '@/views/k8s/check'

describe('一键部署表单（v1.5 增量：目录/端口预校验）', () => {
  it('安装目录：非空、绝对路径、目录名合法', () => {
    expect(validateDeployDirectory('/opt/whoami')).toBeNull()
    expect(validateDeployDirectory('/opt/dougong-apps/wordpress')).toBeNull()
    expect(validateDeployDirectory('')).not.toBeNull()
    expect(validateDeployDirectory('opt/whoami')).not.toBeNull()
    expect(validateDeployDirectory('/opt/MyApp')).not.toBeNull()
    expect(validateDeployDirectory('/')).not.toBeNull()
    expect(validateDeployPort(8080)).toBeNull()
    expect(validateDeployPort(1)).toBeNull()
    expect(validateDeployPort(65535)).toBeNull()
    expect(validateDeployPort(0)).not.toBeNull()
    expect(validateDeployPort(65536)).not.toBeNull()
    expect(validateDeployPort(80.5)).not.toBeNull()
    expect(validateDeployPort(null)).not.toBeNull()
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
