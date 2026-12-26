---
slug: modules/panel-core
title: 面板核心
summary: 面板设置、外观主题、界面语言、面板证书、在线更新与命令行入口。
category: module_manual
order: 20
updated: 2026-12-26
modules: [panel-core]
relatedErrorCodes: [PANEL_, AUTH_008]
---

## 模块定位

面板核心提供全局设置、外观与语言偏好、面板自身证书、在线更新开关以及命令行管理入口。多数设置按账号保存，部分全局项保存在面板配置中。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `settings` | 面板设置 |
| `about` | 关于 |
| `appearance` | 外观 |
| `language` | 界面语言 |
| `updates` | 在线更新 |
| `cert` | 面板证书 |
| `cli` | 命令行 |

## 常用操作

1. 主题与界面语言按账号保存，切换后立即生效，无需刷新页面。
2. 在线更新默认关闭，需要同时打开检查更新与在线更新两个开关。
3. 命令行支持状态查看、密码重置、入口路径调整与紧急救援等子命令。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`PANEL_`、`AUTH_008`。遇到问题时先在错误码页面按码查询处理建议。
