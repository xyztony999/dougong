---
slug: quick-start/first-panel-tour
title: 面板导览
summary: 按模块浏览斗拱面板的主要菜单与页面，找到日常运维入口。
category: quick_start
order: 20
updated: 2026-12-26
modules: [panel-core, help]
relatedErrorCodes: [PANEL_, AUTH_008]
---

## 界面结构

面板左侧是模块菜单，顶部是当前页面标题、语言切换与明暗主题切换，主区域展示当前页面的内容。所有变更类操作都会写入审计日志。

## 主要模块

| 模块 | 入口 | 说明 |
| --- | --- | --- |
| 监控 | [监控](../modules/monitoring) | 查看主机指标、历史趋势与告警 |
| 服务管理 | [服务管理](../modules/service-mgmt) | 启停 systemd 服务、查看日志 |
| 站点管理 | [站点管理](../modules/site-mgmt) | 站点、证书、PHP-FPM pool 与日志 |
| 数据库管理 | [数据库管理](../modules/database-mgmt) | MySQL、Redis、MongoDB、PostgreSQL |
| 容器管理 | [容器管理](../modules/docker-mgmt) | 容器、镜像、Compose 与一键部署 |
| 文件管理 | [文件管理](../modules/file-manager) | 在线浏览、编辑、回收站与配额 |
| 计划任务与备份 | [计划任务与备份](../modules/cron-backup) | cron、备份、还原与执行记录 |
| 环境管理 | [环境管理](../modules/env-mgmt) | 运行环境、软件包与 PHP 扩展 |
| 防火墙 | [防火墙](../modules/firewall) | 规则、地址名单与地区封禁 |
| 终端 | [终端](../modules/terminal) | 浏览器终端会话 |
| 账户与认证 | [账户与认证](../modules/account-auth) | 用户、角色、权限与审计 |
| 迁移 | [迁移](../modules/migration) | 宝塔面板迁移、回滚与清理 |
| 帮助与文档 | [帮助与文档](../modules/help) | 内置帮助、搜索与错误码查询 |

## 常用入口

- 右上角可以切换界面语言与明暗主题，偏好按账号保存。
- 顶部「帮助」进入面板内置帮助，离线也能搜索文档与错误码。
- 需要查看全部错误码时，打开 [错误码大全说明](../error-codes/overview)。

## 建议的第一次配置

1. 在 [账户与认证](../modules/account-auth) 中创建只读账号或自定义角色。
2. 在 [监控](../modules/monitoring) 中确认告警通知渠道。
3. 在 [计划任务与备份](../modules/cron-backup) 中设置第一份备份。
