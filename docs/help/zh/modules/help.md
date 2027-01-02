---
slug: modules/help
title: 帮助与文档
summary: 面板内置帮助、本地搜索、错误码查询，以及公开的官网文档站。
category: module_manual
order: 170
updated: 2027-01-02
modules: [help]
relatedErrorCodes: [AUTH_001, RATE_LIMITED]
---

## 模块定位

帮助与文档提供面板内置的离线帮助：文档阅读、本地搜索与错误码查询；同一份内容源也会构建为独立的公开官网静态站。官网已正式上线，访问地址为 `https://dougong.tonyxyz.com`（默认域名 `https://dougong.pages.dev`）。帮助页只读，不写审计、不收集搜索词。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `home` | 帮助首页 |
| `docs` | 文档阅读 |
| `search` | 帮助搜索 |
| `error-codes` | 错误码查询 |
| `site` | 官网文档站 |

## 常用操作

1. 帮助数据随面板版本一起打包，离线也能查询。
2. 搜索结果按分值排序，错误码精确匹配排在最前。
3. 官网支持主题三态与中英双语，已正式上线：`https://dougong.tonyxyz.com`（默认域名 `https://dougong.pages.dev`）。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`AUTH_001`、`RATE_LIMITED`。遇到问题时先在错误码页面按码查询处理建议。
