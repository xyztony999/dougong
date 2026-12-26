---
slug: modules/cron-backup
title: 计划任务与备份
summary: 管理 cron 任务、站点与数据库备份、备份还原与执行记录。
category: module_manual
order: 110
updated: 2026-12-26
modules: [cron-backup]
relatedErrorCodes: [CB_]
---

## 模块定位

计划任务与备份负责定时任务、备份任务、备份执行与还原。备份目标支持本地、rsync 与 S3 兼容存储，并按保留份数轮转。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `tasks` | 计划任务 |
| `backup-jobs` | 备份任务 |
| `backup-runs` | 备份记录 |
| `restore` | 备份还原 |
| `runs` | 执行记录 |

## 常用操作

1. 还原备份前需要输入执行记录编号确认，还原前会自动创建快照。
2. 同一时间只允许一个还原任务，可在还原记录中查看明细。
3. mongorestore 与 psql 需要本机已安装对应客户端程序。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`CB_`。遇到问题时先在错误码页面按码查询处理建议。
