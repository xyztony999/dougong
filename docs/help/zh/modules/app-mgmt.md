---
slug: modules/app-mgmt
title: 应用与一键部署
summary: 托管 Python / Node 应用，管理一键部署模板、已部署应用与备份。
category: module_manual
order: 140
updated: 2026-12-26
modules: [app-mgmt]
relatedErrorCodes: [APP_, QD_]
---

## 模块定位

应用与一键部署包含应用托管（Python 与 Node 项目、依赖、环境变量、健康检查、服务与站点联动）和一键部署（内置与自定义模板、已部署应用配置、升级、备份与恢复）。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `apps` | 应用列表 |
| `deps` | 依赖管理 |
| `params` | 参数与命令 |
| `health` | 健康检查 |
| `logs` | 应用日志 |
| `deploy-apps` | 已部署应用 |
| `deploy-templates` | 部署模板 |

## 常用操作

1. 同一种应用同一时间只允许一个任务在途，等待完成后再操作。
2. 自定义模板保存前会做语法与安全守卫校验。
3. 已部署应用升级与备份会生成任务记录，可在任务列表中跟踪。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`APP_`、`QD_`。遇到问题时先在错误码页面按码查询处理建议。
