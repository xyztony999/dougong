/**
 * v0.8 监控告警与进程操作：接口路径、角色边界、概览提示、确认框写明 pid 与进程名。
 */
import { readFileSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import apiSource from '@/api/monitoring.ts?raw'
import typesSource from '@/types/monitoring.ts?raw'
import indexSource from '../index.vue?raw'
import processesSource from '../components/ProcessesCard.vue?raw'
import alertSource from '../components/AlertRulesModal.vue?raw'

const routes = readFileSync(
  path.resolve(__dirname, '../../../../../backend/internal/api/monitoring/routes.go'),
  'utf8'
)

describe('v0.8 告警规则与进程信号', () => {
  it('接口与后端路由对齐：查询两角色，改写与信号仅管理员且带 CSRF', () => {
    expect(apiSource).toContain("request<AlertRuleList>('/monitoring/alert/rules')")
    expect(apiSource).toContain("request<AlertsData>('/monitoring/alerts')")
    expect(apiSource).toContain("'/monitoring/alert/rule/create'")
    expect(apiSource).toContain("'/monitoring/alert/rule/update'")
    expect(apiSource).toContain("'/monitoring/alert/rule/delete'")
    expect(apiSource).toContain("'/monitoring/process/signal'")
    expect(routes).toContain(`sess.GET("/alert/rules", m.h.ListAlertRules)`)
    expect(routes).toContain(`sess.GET("/alerts", m.h.ListAlerts)`)
    expect(routes).toContain(`admin := sess.Group("", middleware.CsrfGuard(), middleware.RequirePerm(authsvc.PermMonitoringManage))`)
    expect(routes).toContain(`admin.POST("/alert/rule/create", m.h.CreateAlertRule)`)
    expect(routes).toContain(`admin.POST("/alert/rule/update", m.h.UpdateAlertRule)`)
    expect(routes).toContain(`admin.POST("/alert/rule/delete", m.h.DeleteAlertRule)`)
    expect(routes).toContain(`admin.POST("/process/signal", m.h.SignalProcess)`)
    expect(typesSource).toContain("value: 'cpu'")
    expect(typesSource).toContain("value: 'mem'")
    expect(typesSource).toContain("value: 'disk'")
    expect(typesSource).toContain("value: 'load'")
    expect(typesSource).toContain('MON_006')
    expect(typesSource).toContain('MON_008')
  })

  it('概览有告警提示，规则弹层对只读隐藏增删改', () => {
    expect(indexSource).toContain(":title=\"t('有告警')\"")
    expect(indexSource).toContain('listAlerts')
    expect(indexSource).toContain('告警规则')
    expect(indexSource).toContain('clearInterval(alertTimer)')
    expect(alertSource).toContain('当前没有告警')
    expect(alertSource).toContain('只读账号')
    expect(alertSource).toContain('v-if="authStore.isAdmin"')
    expect(alertSource).toContain('删除这条告警规则')
    expect(alertSource).not.toMatch(/[\u{1F300}-\u{1FAFF}]/u)
    expect(indexSource).not.toMatch(/[\u{1F300}-\u{1FAFF}]/u)
  })

  it('TOP 进程的结束按钮只在管理员分支里，确认文案包含进程名和 PID', () => {
    const start = processesSource.indexOf('if (authStore.isAdmin)')
    const end = processesSource.indexOf('return cols')
    expect(start).toBeGreaterThan(-1)
    expect(end).toBeGreaterThan(start)
    const block = processesSource.slice(start, end)
    expect(block).toContain("'结束'")
    expect(block).toContain("'强制结束'")
    expect(block).toContain("onSignal(row, 'term')")
    expect(block).toContain("onSignal(row, 'kill')")
    expect(processesSource).toContain('结束进程')
    expect(processesSource).toContain('强制结束进程')
    expect(processesSource).toContain('PID')
    expect(processesSource).toContain('signalProcess')
    expect(processesSource).not.toMatch(/[\u{1F300}-\u{1FAFF}]/u)
  })
})
