---
slug: modules/migration
title: 迁移
summary: 从宝塔面板迁移站点、数据库、计划任务与防火墙，含回滚、标准版切换与清理。
category: module_manual
order: 160
updated: 2026-12-26
modules: [migration]
relatedErrorCodes: [MIG_]
---

## 模块定位

迁移模块只读扫描宝塔面板遗留，提供预览与可行性判定、勾选迁移、迁移前备份、任务跟踪与回滚，并可选标准版切换与残留清理；同时提供 `dougong migrate-bt` 命令行通道。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `preview` | 迁移预览 |
| `tasks` | 迁移任务 |
| `switch` | 标准版切换 |
| `cleanup` | 残留清理 |
| `cli` | 命令行 |

## 常用操作

1. 迁移前先刷新预览，确认三分类判定与迁移顺序。
2. 同一时间只允许一个迁移任务，备份失败会阻断执行。
3. 残留清理默认保留，移动而非删除，可在隔离目录恢复。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`MIG_`。遇到问题时先在错误码页面按码查询处理建议。
