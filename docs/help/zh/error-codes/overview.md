---
slug: error-codes/overview
title: 错误码大全说明
summary: 错误码的码族结构、查询方式、固定文案与中英双语释义的说明。
category: error_codes
order: 10
updated: 2026-12-26
modules: [help]
relatedErrorCodes: [AUTH_001, RATE_LIMITED, NOT_FOUND, INTERNAL]
---

## 错误码是什么

面板返回的每个业务错误都带有稳定错误码，例如 `AUTH_001` 或 `MIG_007`。错误码由码族前缀与三位数字组成，通用码 `RATE_LIMITED`、`NOT_FOUND`、`INTERNAL` 归入 `COMMON` 码族。

## 码族一览

| 码族 | 所属模块 |
| --- | --- |
| AUTH | 账户与认证 |
| APP / QD | 应用与一键部署 |
| CB | 计划任务与备份 |
| CERT / SITE | 站点管理 |
| DBM | 数据库管理 |
| DBT | 数据库工具 |
| DK | 容器管理 |
| ENV | 环境管理 |
| FILE | 文件管理 |
| FW | 防火墙 |
| K8S | Kubernetes 管理 |
| MON | 监控 |
| PANEL | 面板核心 |
| SVC | 服务管理 |
| TERM | 终端 |
| MIG | 迁移 |
| COMMON | 跨模块通用码 |

## 如何查询

- 在面板帮助的错误码页面按码族、模块或关键词筛选，也可以直接输入错误码。
- 在官网错误码大全页可以直接打开带错误码的链接，例如错误码页地址后加 `#MIG_007`。
- 每条错误码同时展示中文与英文固定文案，释义与处理建议按当前界面语言显示。

## 固定文案与释义

固定文案取自错误码注册表，与面板返回保持一致；释义、触发原因与处理建议由维护者维护，用于帮助定位问题。关键词筛选同时匹配中英文字段，因此中文或英文关键词都能查到同一条错误码。

> 错误码只用于定位问题，不要把它当作界面唯一提示；请结合返回的说明与 [排障指南](../troubleshooting/guide) 操作。
