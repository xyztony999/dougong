---
slug: modules/monitoring
title: 监控
summary: CPU、内存、磁盘、网络与负载趋势，历史回看，告警规则与通知渠道。
category: module_manual
order: 30
updated: 2026-12-26
modules: [monitoring]
relatedErrorCodes: [MON_]
---

## 模块定位

监控采集主机与进程指标，提供实时概览与落库历史回看，并可按阈值配置告警规则与通知渠道。监控数据保留天数与降采样策略可在历史设置中调整。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `overview` | 监控概览 |
| `history` | 历史趋势 |
| `alerts` | 告警规则 |
| `notify-channels` | 通知渠道 |

## 常用操作

1. 历史回看支持 7 天、30 天与自定义时间段，长窗口会自动降采样。
2. 告警通知渠道最多 10 条，保存后密钥不再回显。
3. 通知发送失败会重试并记录发送结果，不影响告警本身。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`MON_`。遇到问题时先在错误码页面按码查询处理建议。
