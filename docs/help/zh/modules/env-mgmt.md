---
slug: modules/env-mgmt
title: 环境管理
summary: 安装和升级运行环境、软件包、PHP 扩展，查看配置历史与版本检测。
category: module_manual
order: 120
updated: 2026-12-26
modules: [env-mgmt]
relatedErrorCodes: [ENV_]
---

## 模块定位

环境管理用于安装和升级常见运行环境（包括 PHP 多版本与 Node.js）、软件包与 PHP 扩展，支持依赖树查看、包清单导出与配置历史回看。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `environments` | 运行环境 |
| `packages` | 软件包 |
| `pecl` | PHP 扩展 |
| `config-history` | 配置历史 |
| `versions` | 版本检测 |

## 常用操作

1. 批量安装或升级最多 20 个包，逐包串行执行。
2. 卸载正在被站点或应用使用的版本会被阻止。
3. 配置文件保存后会保留历史快照，可只读回看。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`ENV_`。遇到问题时先在错误码页面按码查询处理建议。
