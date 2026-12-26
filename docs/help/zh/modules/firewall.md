---
slug: modules/firewall
title: 防火墙
summary: 管理 ufw / firewalld 规则、地址名单、端口转发、地区封禁与后端状态。
category: module_manual
order: 90
updated: 2026-12-26
modules: [firewall]
relatedErrorCodes: [FW_]
---

## 模块定位

防火墙页面按当前后端（ufw 或 firewalld）展示可用能力，支持端口规则、地址名单、出站规则、端口转发、地址伪装、ICMP 阻断、地区封禁与应用配置规则。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `rules` | 规则列表 |
| `address-lists` | 地址名单 |
| `forward` | 端口转发 |
| `geoip` | 地区封禁 |
| `backend` | 后端状态 |

## 常用操作

1. 修改规则前确认不会阻断当前访问来源与面板端口。
2. 端口转发、地址伪装与地区封禁需要二次确认。
3. 地区封禁按需拉取国家地址表并缓存，需要网络可达。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`FW_`。遇到问题时先在错误码页面按码查询处理建议。
