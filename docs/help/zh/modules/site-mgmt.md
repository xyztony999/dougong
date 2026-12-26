---
slug: modules/site-mgmt
title: 站点管理
summary: 站点配置、证书申请与部署、PHP-FPM pool、Apache / Caddy 与日志。
category: module_manual
order: 60
updated: 2026-12-26
modules: [site-mgmt]
relatedErrorCodes: [SITE_, CERT_]
---

## 模块定位

站点管理负责站点导入、配置编辑、证书申请与部署、安全响应头、TLS 选项、PHP-FPM pool 与站点日志。保存配置前会先校验语法并在失败时回滚。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `sites` | 站点列表 |
| `source-editor` | 配置编辑 |
| `certificates` | 证书管理 |
| `php-pools` | PHP-FPM pool |
| `logs` | 站点日志 |

## 常用操作

1. 修改配置前先了解站点当前拓扑，保存失败会自动回滚并给出校验输出。
2. 证书导出会打包证书与私钥，仅内置管理员可执行并写入安全审计。
3. Apache 与 Caddy 站点适用于面板创建的站点，存量 nginx 站点不做自动迁移。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`SITE_`、`CERT_`。遇到问题时先在错误码页面按码查询处理建议。
