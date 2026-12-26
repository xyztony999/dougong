---
slug: modules/database-mgmt
title: 数据库管理
summary: 接管 MySQL/MariaDB、Redis、MongoDB 与 PostgreSQL，管理库表用户和备份。
category: module_manual
order: 70
updated: 2026-12-26
modules: [database-mgmt]
relatedErrorCodes: [DBM_]
---

## 模块定位

数据库管理用于发现和接管本机数据库实例，管理数据库、表、用户与权限，查看键与文档，并执行受控的 SQL 或备份操作。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `instances` | 实例列表 |
| `mysql` | MySQL / MariaDB |
| `redis` | Redis |
| `mongo` | MongoDB |
| `postgres` | PostgreSQL |
| `backups` | 备份 |

## 常用操作

1. 删除库表、修改用户权限前确认实例与对象名称，避免影响线上业务。
2. SQL 工作台一次只执行一条语句，单次最多返回 1000 行。
3. 实例凭据加密保存且不回显，验证失败会给出检查方向。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`DBM_`。遇到问题时先在错误码页面按码查询处理建议。
