/**
 * docker v0.7 增量类型测试（api-docker-mgmt.md v1.3 / PageSpec docker-mgmt admin v1.3 5.9）：
 * 容器终端预检契约常量、target_gone 断开文案按重拉清单实况细分（api D-22 四次收尾）、
 * 容器窗口六原因文案表、DK_033/034 错误文案登记与用户可见文案卫生（F-07）。
 */
import { describe, expect, it } from 'vitest'
import {
  DOCKER_CONTAINER_TERMINAL_WS_PATH,
  DOCKER_TERMINAL_CLOSE_TEXT,
  DK_ERROR_TEXT,
  targetGoneCloseText
} from '@/types/docker'
import type { DockerContainerItem } from '@/types/docker'

/** 容器行工厂（targetGoneCloseText 只消费 containerId/state） */
function container(id: string, state: string): DockerContainerItem {
  return {
    containerId: id,
    name: `web-${id}`,
    image: 'nginx:latest',
    state,
    composeProject: null,
    supportedActions: []
  }
}

describe('容器终端 WS 地址常量（PageSpec terminal 4.5 复用约定①）', () => {
  it('指向 /docker/container/terminal-connect（同源路径，应用基址归 api 层拼接）', () => {
    expect(DOCKER_CONTAINER_TERMINAL_WS_PATH).toBe('/docker/container/terminal-connect')
  })
})

describe('targetGoneCloseText（PageSpec 5.9：按重拉清单实况细分，api D-22）', () => {
  it('容器已不在清单 → 「已删除」', () => {
    const items = [container('a', 'running'), container('b', 'stopped')]
    expect(targetGoneCloseText(items, 'gone')).toBe('容器已删除，终端已断开')
  })

  it('在清单但 state 非 running（stopped/paused/过渡态）→ 「已停止」', () => {
    const items = [container('a', 'running'), container('b', 'stopped')]
    expect(targetGoneCloseText(items, 'b')).toBe('容器已停止，终端已断开')
    expect(targetGoneCloseText([container('c', 'paused')], 'c')).toBe('容器已停止，终端已断开')
    expect(targetGoneCloseText([container('c', 'restarting')], 'c')).toBe('容器已停止，终端已断开')
  })

  it('清单里仍在 running → 「已重启」（会话期间被重启归入 target_gone，D-22）', () => {
    expect(targetGoneCloseText([container('a', 'running')], 'a')).toBe('容器已重启，终端已断开')
  })

  it('清单拉取失败（items=null）→ 通用文案，不虚构实况', () => {
    expect(targetGoneCloseText(null, 'a')).toBe('容器已停止、重启或已删除，终端已断开')
  })
})

describe('容器终端窗口断开文案表（PageSpec 5.9 断开原因文案表）', () => {
  it('覆盖除 target_gone 外的六原因（target_gone 由 targetGoneCloseText 细分）', () => {
    const keys = Object.keys(DOCKER_TERMINAL_CLOSE_TEXT).sort()
    expect(keys).toEqual(
      ['hard_limit', 'idle_timeout', 'network_error', 'panel_session_invalid', 'protocol_error', 'self_close'].sort()
    )
    expect('target_gone' in DOCKER_TERMINAL_CLOSE_TEXT).toBe(false)
  })

  it('关键文案与 PageSpec 5.9 逐条一致', () => {
    expect(DOCKER_TERMINAL_CLOSE_TEXT.self_close).toBe('命令行已退出，会话结束')
    expect(DOCKER_TERMINAL_CLOSE_TEXT.idle_timeout).toBe('会话因 30 分钟无操作已自动断开')
    expect(DOCKER_TERMINAL_CLOSE_TEXT.hard_limit).toContain('最长 8 小时上限')
    expect(DOCKER_TERMINAL_CLOSE_TEXT.panel_session_invalid).toContain('重新登录')
    expect(DOCKER_TERMINAL_CLOSE_TEXT.network_error).toBe('连接中断（网络异常或浏览器休眠）')
    expect(DOCKER_TERMINAL_CLOSE_TEXT.protocol_error).toBe('连接因协议异常被断开')
  })
})

describe('DK_033/034 错误文案登记（PageSpec 第 1 节 v1.3）', () => {
  it('两码均已登记且与 PageSpec 一致', () => {
    expect(DK_ERROR_TEXT['DK_033']).toBe('容器内没有可用的命令行程序，无法打开终端')
    expect(DK_ERROR_TEXT['DK_034']).toBe('无法在容器内启动终端')
  })

  it('新增文案卫生：无感叹号堆叠、无内部编号进用户面（F-07）', () => {
    for (const code of ['DK_033', 'DK_034']) {
      const text = DK_ERROR_TEXT[code]
      expect(text).toBeTruthy()
      expect(text).not.toMatch(/[！!]/)
      expect(text).not.toMatch(/DK_\d/)
    }
  })
})
