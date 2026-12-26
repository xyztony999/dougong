---
slug: modules/account-auth
title: 账户与认证
summary: 登录、初始化向导、用户、会话、角色权限与审计日志的使用说明。
category: module_manual
order: 10
updated: 2026-12-26
modules: [account-auth]
relatedErrorCodes: [AUTH_, RATE_LIMITED]
---

## 模块定位

账户与认证负责面板的登录会话、内置与自定义角色、权限键以及变更审计。未登录访问面板会被导向登录页，会话过期后需要重新登录。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `login` | 登录 |
| `init-wizard` | 初始化向导 |
| `users` | 用户管理 |
| `sessions` | 会话管理 |
| `audit-logs` | 审计日志 |
| `profile` | 个人资料 |
| `roles` | 角色管理 |

## 常用操作

1. 首次使用先走初始化向导创建管理员账号，之后可在用户管理里创建只读用户或自定义角色。
2. 自定义角色最多 50 个，权限变更立即生效并写入审计日志。
3. 连续登录失败会临时锁定账户，稍等片刻后再试。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`AUTH_`、`RATE_LIMITED`。遇到问题时先在错误码页面按码查询处理建议。
