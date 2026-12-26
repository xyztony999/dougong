---
slug: modules/file-manager
title: 文件管理
summary: 在线浏览、编辑、上传文件，使用回收站、版本历史与磁盘配额。
category: module_manual
order: 50
updated: 2026-12-26
modules: [file-manager]
relatedErrorCodes: [FILE_]
---

## 模块定位

文件管理限定在受管根目录内浏览与管理文件，提供在线编辑、上传下载、回收站、版本历史以及目录磁盘配额统计。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `browse` | 文件浏览 |
| `editor` | 在线编辑 |
| `trash` | 回收站 |
| `quota` | 磁盘配额 |

## 常用操作

1. 编辑保存时会自动保留旧版本，可在版本历史中查看、恢复或下载。
2. 路径输入只接受受管根目录内的路径，越界会被拒绝。
3. 磁盘配额达到阈值会发出告警，但不会阻断写入。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`FILE_`。遇到问题时先在错误码页面按码查询处理建议。
