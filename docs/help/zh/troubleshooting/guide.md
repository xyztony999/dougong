---
slug: troubleshooting/guide
title: 排障指南
summary: 面板无法访问、站点配置失败、备份失败与迁移被阻断时的定位步骤。
category: troubleshooting
order: 10
updated: 2026-12-26
modules: [panel-core, site-mgmt, cron-backup, migration]
relatedErrorCodes: [SITE_, CB_, MIG_]
---

## 面板无法访问

1. 在服务器上执行 `dougong status` 查看服务是否运行与监听地址。
2. 执行 `dougong visit-urls` 确认当前访问地址，检查是否开启了安全入口路径或域名绑定。
3. 检查防火墙是否放行面板端口，确认没有规则阻断当前来源。

## 站点配置保存失败

站点配置保存前会做语法校验，失败会自动回滚并展示校验输出。按输出中的行号修正配置，或先在编辑器中查看最近一次备份，确认无误后再保存。

## 备份失败

- 检查备份目标是否可写、剩余空间是否充足。
- 数据库备份依赖本机客户端程序，确认对应客户端已安装并可在命令行执行。
- 在备份记录中查看本次执行的输出尾部，按失败阶段逐项排查。

## 迁移被阻断

先刷新迁移预览。若提示存在未迁移依赖、迁移前快照不完整或环境不支持，按页面上的原因逐项处理后重新预览；需要回滚时使用迁移任务页的回滚操作，并在回滚前确认快照仍然完整。

```bash
dougong status
dougong migrate-bt status
```

> 每个错误码的处理建议可在错误码页面按码查询，或查看对应的 [模块手册](../modules/panel-core)。
