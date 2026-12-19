/**
 * v0.8 环境管理：MySQL/MariaDB 跨大版本、卸载时清数据、PostgreSQL 进目录。
 * 源码断言：确认文案、动作和接口是分开的，普通卸载仍写明保留数据和配置。
 */
import { describe, expect, it } from 'vitest'
import detailSource from '../detail.vue?raw'
import apiSource from '@/api/env.ts?raw'
import enumsSource from '@/types/enums.ts?raw'

function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

const detailTemplate = templateOf(detailSource)

describe('跨大版本升级（与切换分开）', () => {
  it('版本页有单独入口，确认文案写明重启、不能降级、不自动备份', () => {
    expect(detailTemplate).toContain('跨大版本升级')
    expect(detailTemplate).toContain('同大版本请用上面的「切换」')
    expect(detailTemplate).toContain('升级过程中数据库会重启，正在使用的连接会断开。')
    expect(detailTemplate).toContain('不能降级。升上去之后，面板不能把它降回现在的大版本。')
    expect(detailTemplate).toContain('面板不会自动备份。请先自行备份数据。')
    expect(detailTemplate).toContain('@click="onMajorUpgrade"')
    expect(detailTemplate).not.toContain('@positive-click="onMajorUpgrade"')
  })

  it('接口是 POST /env/env/major-upgrade，不复用普通安装的调用', () => {
    expect(apiSource).toContain("'/env/env/major-upgrade'")
    expect(detailSource).toContain('envMajorUpgrade(envType.value, version)')
    expect(detailTemplate).toContain('@positive-click="onInstall(row.version)"')
  })
})

describe('卸载并删除数据（与普通卸载分开）', () => {
  it('普通卸载仍说明配置和数据目录会保留', () => {
    expect(detailTemplate).toContain("{{ t('卸载 {name} 会立即停用对应功能，配置和数据目录会保留。', { name: item?.displayName ?? '' }) }}")
    expect(detailSource).toContain('envUninstall(envType.value)')
  })

  it('清数据要输入环境名，文案写明会删数据目录和配置', () => {
    expect(detailTemplate).toContain('卸载并删除数据')
    expect(detailTemplate).toContain('这不是普通卸载。普通卸载会留下数据和配置。')
    expect(detailTemplate).toContain('删除这个实例的数据目录和配置文件')
    expect(detailTemplate).toContain('@click="onPurge"')
    expect(detailSource).toContain('envUninstallPurge(envType.value, purgeConfirmName.value)')
    expect(apiSource).toContain("'/env/env/uninstall-purge'")
  })
})

describe('PostgreSQL 进入环境目录', () => {
  it('类型表有 postgresql', () => {
    expect(enumsSource).toContain("postgresql: { label: 'PostgreSQL'")
  })
})
