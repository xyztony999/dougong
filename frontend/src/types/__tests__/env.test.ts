/**
 * env-mgmt 字典 S8 锚点（枚举池 04-business-enum.md 同值）+ 安装后配置就绪
 * bootstrap_status 独立维度（v1.2，api-env-mgmt v1.2 D-18）。
 */
import { describe, expect, it } from 'vitest'
import {
  appliedToastText,
  applyFailedTitle,
  installedLabel,
  isDatabaseEnv,
  shortEnvVersion,
  skippedToastText,
  switchRelationNote
} from '@/views/env-mgmt/envMeta'
import { ENV_CONFIG_FILE_MAX_BYTES, contentByteLength } from '../env'
import {
  BOOTSTRAP_STATUS,
  ENV_PACKAGE_TASK_ACTION,
  ENV_TASK_ACTION,
  ENV_TASK_STATUS,
  ENV_TYPE,
  PACKAGE_MANAGER,
  PACKAGE_MANAGER_FAMILY
} from '../enums'

describe('env 字典 S8 锚点（枚举池同值）', () => {
  it('ENV_TYPE 九值含 mongodb/node/python（v1.1 +mongodb；v1.3 +node；v1.5 +python，app-mgmt 轮同步）', () => {
    expect(Object.keys(ENV_TYPE)).toEqual([
      'nginx',
      'apache',
      'docker',
      'mysql',
      'redis',
      'php_fpm',
      'mongodb',
      'node',
      'python',
      'postgresql'
    ])
    expect(ENV_TYPE.mongodb.label).toBe('MongoDB')
    expect(ENV_TYPE.node.label).toBe('Node.js')
    expect(ENV_TYPE.python.label).toBe('Python')
    expect(ENV_TYPE.postgresql.label).toBe('PostgreSQL')
  })

  it('ENV_TASK_ACTION 三动作', () => {
    expect(Object.keys(ENV_TASK_ACTION)).toEqual(['install', 'upgrade', 'uninstall'])
  })

  it('ENV_TASK_STATUS 四态机', () => {
    expect(Object.keys(ENV_TASK_STATUS)).toEqual(['pending', 'running', 'succeeded', 'failed'])
    expect(ENV_TASK_STATUS.succeeded.tag).toBe('success')
    expect(ENV_TASK_STATUS.failed.tag).toBe('error')
  })

  it('PACKAGE_MANAGER_FAMILY 双系三值', () => {
    expect(Object.keys(PACKAGE_MANAGER_FAMILY)).toEqual(['apt', 'dnf', 'yum'])
  })

  it('PACKAGE_MANAGER 六值（v1.9 入池五值；v1.12 +pecl；distro 显示名「系统包管理器」）', () => {
    expect(Object.keys(PACKAGE_MANAGER)).toEqual(['npm', 'bun', 'pnpm', 'pip', 'distro', 'pecl'])
    expect(PACKAGE_MANAGER.distro.label).toBe('系统包管理器')
    expect(PACKAGE_MANAGER.pnpm.label).toBe('pnpm')
    expect(PACKAGE_MANAGER.pecl.label).toBe('PECL 扩展')
  })

  it('ENV_PACKAGE_TASK_ACTION 复用 env_task_action 取值域，包语境显示名（v1.9）', () => {
    expect(Object.keys(ENV_PACKAGE_TASK_ACTION)).toEqual(Object.keys(ENV_TASK_ACTION))
    expect(ENV_PACKAGE_TASK_ACTION.install.label).toBe('安装包')
    expect(ENV_PACKAGE_TASK_ACTION.upgrade.label).toBe('升级包')
    expect(ENV_PACKAGE_TASK_ACTION.uninstall.label).toBe('卸载包')
  })

  it('BOOTSTRAP_STATUS 三值（v1.2 安装后配置就绪，D-18）', () => {
    expect(Object.keys(BOOTSTRAP_STATUS)).toEqual(['succeeded', 'failed', 'skipped'])
    // PageSpec 第 3 节颜色方案：succeeded green / failed orange（包已装故非红）/ skipped gray。
    expect(BOOTSTRAP_STATUS.succeeded.tag).toBe('success')
    expect(BOOTSTRAP_STATUS.failed.tag).toBe('warning')
    expect(BOOTSTRAP_STATUS.skipped.tag).toBe('default')
    expect(BOOTSTRAP_STATUS.succeeded.label).toBe('已就绪')
    expect(BOOTSTRAP_STATUS.failed.label).toBe('引导失败')
  })

  it('bootstrap_status 与 env_task_status 独立（同名 succeeded/failed 语义不同）', () => {
    // 引导 failed=warning（包已装），任务 failed=error（包操作失败）——独立维度不混淆。
    expect(BOOTSTRAP_STATUS.failed.tag).not.toBe(ENV_TASK_STATUS.failed.tag)
  })
})

describe('shortEnvVersion', () => {
  it('丢掉发行版后缀，只留开头数字段', () => {
    expect(shortEnvVersion('29.1.3-0ubuntu3-24.04.2')).toBe('29.1.3')
    expect(shortEnvVersion('1.30.6-1~noble')).toBe('1.30.6')
    expect(shortEnvVersion('8.0.42-0ubuntu0.24.04.1')).toBe('8.0.42')
    expect(shortEnvVersion('v22.14.0')).toBe('22.14.0')
  })

  it('无数字前缀时原样返回，空串则空', () => {
    expect(shortEnvVersion('noble')).toBe('noble')
    expect(shortEnvVersion('')).toBe('')
    expect(shortEnvVersion(null)).toBe('')
    expect(shortEnvVersion(undefined)).toBe('')
  })

  it('installedLabel 用短版本', () => {
    expect(installedLabel('29.1.3-0ubuntu3-24.04.2')).toBe('已安装 · 29.1.3')
    expect(installedLabel('')).toBe('已安装')
  })
})
describe('v0.7 envMeta 纯函数（切换确认 relation 文案 W-10 + 生效结果文案 D-25）', () => {
  it('isDatabaseEnv：MySQL/Redis/MongoDB 为数据库类', () => {
    expect(isDatabaseEnv('mysql')).toBe(true)
    expect(isDatabaseEnv('redis')).toBe(true)
    expect(isDatabaseEnv('mongodb')).toBe(true)
    expect(isDatabaseEnv('nginx')).toBe(false)
    expect(isDatabaseEnv('node')).toBe(false)
    expect(isDatabaseEnv('python')).toBe(false)
    expect(isDatabaseEnv('postgresql')).toBe(true)
  })

  it('switchRelationNote：newer/same/older 按服务端 relation 出文案，null 不虚构', () => {
    expect(switchRelationNote('newer', 'nginx')).toBe('这一版比当前版本新。')
    expect(switchRelationNote('same', 'nginx')).toBe('这一版与当前版本相同。')
    expect(switchRelationNote('older', 'nginx')).toBe('注意：这一版比当前版本旧。')
    expect(switchRelationNote(null, 'nginx')).toBe('')
  })

  it('switchRelationNote：older 对数据库类环境额外提示数据格式风险（PRD FR-11 ⑤）', () => {
    for (const env of ['mysql', 'redis', 'mongodb', 'postgresql'] as const) {
      const note = switchRelationNote('older', env)
      expect(note).toContain('比当前版本旧')
      expect(note).toContain('数据格式不兼容')
      expect(note).toContain('先备份')
    }
    // 非数据库类降级不叠加风险提示
    expect(switchRelationNote('older', 'nginx')).not.toContain('数据格式')
    expect(switchRelationNote('newer', 'mysql')).not.toContain('数据格式')
  })

  it('applyFailedTitle：按 apply.action 区分警示条标题（I-06）', () => {
    expect(applyFailedTitle('reload')).toBe('配置已保存，但服务未能重新加载')
    expect(applyFailedTitle('restart')).toBe('配置已保存，但服务未能重启')
  })

  it('appliedToastText：applied 按 reload/restart 区分文案', () => {
    expect(appliedToastText('reload')).toBe('已保存，服务已重新加载')
    expect(appliedToastText('restart')).toBe('已保存，服务已重启')
  })

  it('skippedToastText：skipped 说明服务端原因（无原因回退「已保存」）', () => {
    expect(skippedToastText('服务当前未运行，新配置将在服务下次启动时生效')).toBe(
      '已保存。服务当前未运行，新配置将在服务下次启动时生效'
    )
    expect(skippedToastText('该环境没有需要重新加载的服务')).toBe('已保存。该环境没有需要重新加载的服务')
    expect(skippedToastText(null)).toBe('已保存')
    expect(skippedToastText('')).toBe('已保存')
  })
})

describe('v0.7 配置文件读取上限（D-26）', () => {
  it('ENV_CONFIG_FILE_MAX_BYTES = 1 MiB（编译期常量，文案写「1 MB」）', () => {
    expect(ENV_CONFIG_FILE_MAX_BYTES).toBe(1_048_576)
  })

  it('contentByteLength 按 UTF-8 字节计（前端保存前拦截，服务端 AUTH_012 兜底）', () => {
    expect(contentByteLength('')).toBe(0)
    expect(contentByteLength('abc')).toBe(3)
    expect(contentByteLength('配置')).toBe(6) // 每个 CJK 字符 3 字节
  })
})
