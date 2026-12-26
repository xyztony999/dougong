---
slug: modules/terminal
title: 终端
summary: 浏览器内终端会话，支持本机与容器目标、审计留痕和断线重连。
category: module_manual
order: 80
updated: 2026-12-26
modules: [terminal]
relatedErrorCodes: [TERM_]
---

## 模块定位

终端提供基于 xterm.js 与 PTY 的浏览器会话，可连接本机或已纳管容器。会话创建、关闭与命令活动会写入审计，连接断开后可重新打开。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `session` | 终端会话 |
| `history` | 终端历史 |

## 常用操作

1. 关闭标签页前确认没有正在执行的交互命令。
2. 终端目标不可用时先确认容器或主机状态。
3. 容器终端属于保留权限，仅内置管理员可用。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`TERM_`。遇到问题时先在错误码页面按码查询处理建议。
