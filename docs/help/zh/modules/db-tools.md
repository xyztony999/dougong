---
slug: modules/db-tools
title: 数据库工具
summary: 部署 phpMyAdmin 与 mongo-express，通过受控访问入口打开工具。
category: module_manual
order: 130
updated: 2026-12-26
modules: [db-tools]
relatedErrorCodes: [DBT_]
---

## 模块定位

数据库工具用于部署与访问 phpMyAdmin、mongo-express 等 Web 工具，访问入口带有时效与校验，部署任务状态可在任务列表中查看。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `tools` | 工具列表 |
| `access` | 访问入口 |
| `tasks` | 部署任务 |

## 常用操作

1. 工具访问需要先在访问入口完成校验，入口超时后重新打开。
2. 部署失败时查看任务详情中的输出与依赖提示。
3. 工具访问受权限键控制，仅授权账号可见。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`DBT_`。遇到问题时先在错误码页面按码查询处理建议。
