---
slug: modules/service-mgmt
title: 服务管理
summary: 查看和启停 systemd 服务，阅读服务日志并确认执行结果。
category: module_manual
order: 40
updated: 2026-12-26
modules: [service-mgmt]
relatedErrorCodes: [SVC_]
---

## 模块定位

服务管理用于查看本机 systemd 服务单元状态，执行启动、停止、重启、启用或禁用，并查看服务日志。操作结果与失败原因会直接展示在页面中。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `units` | 服务列表 |
| `logs` | 服务日志 |
| `actions` | 启停操作 |

## 常用操作

1. 执行危险操作前先确认服务名称，避免误停面板依赖的服务。
2. 启用或禁用服务会改变开机自启行为，按需操作。
3. 操作失败时先查看服务日志中的最后几行输出。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`SVC_`。遇到问题时先在错误码页面按码查询处理建议。
