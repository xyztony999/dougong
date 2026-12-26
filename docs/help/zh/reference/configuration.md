---
slug: reference/configuration
title: 配置参考
summary: 面板配置项、默认值口径与修改后的生效方式。
category: reference
order: 20
updated: 2026-12-26
modules: [panel-core]
relatedErrorCodes: [PANEL_]
---

## 配置来源

面板配置由配置文件与运行时设置组成：配置文件提供启动期参数，设置页提供可在线修改的面板项。配置在启动时一次性校验，非法值会阻止启动并输出原因。

## 常用配置键

| 配置键 | 说明 |
| --- | --- |
| `panel.lang` | 面板默认界面语言，支持 zh-CN 与 en-US |
| `update.api_base_url` | 在线更新检查的接口基础地址，仅接受 https |
| `update.download_base_url` | 在线更新下载的基础地址，仅接受 https |
| `sites.apache_bin` | Apache 可执行文件位置，未设置时自动探测 |
| `sites.apache_conf_root` | Apache 配置根目录，未设置时自动探测 |
| `sites.caddy_bin` | Caddy 可执行文件位置，未设置时自动探测 |
| `sites.caddy_conf_root` | Caddy 配置根目录，未设置时自动探测 |
| `cron.mongorestore_bin` | mongorestore 可执行文件位置，未设置时自动探测 |
| `cron.psql_bin` | psql 可执行文件位置，未设置时自动探测 |
| `firewall.geoip_base_url` | 地区封禁地址表的下载来源，未设置时使用内置默认来源 |

## 修改方式

1. 修改配置文件前先备份原文件，确认服务有重启窗口。
2. 修改后重启面板服务，使启动期配置生效。
3. 在线设置项保存后立即生效，并在审计日志中留下记录。

> 镜像地址必须使用 https，示例主机可参考 example.com。配置项缺失时按默认值或自动探测处理。
