---
slug: reference/cli
title: CLI 命令参考
summary: 斗拱二进制的命令行子命令、退出码与常见用法。
category: reference
order: 10
updated: 2026-12-26
modules: [panel-core, migration]
relatedErrorCodes: [AUTH_012, AUTH_001]
---

## 调用方式

安装后的命令为 `dougong`，在服务器上直接执行：

```bash
dougong <子命令> [参数]
```

## 常用子命令

| 子命令 | 用途 |
| --- | --- |
| `status` | 查看面板运行状态与监听地址 |
| `info` | 查看版本、数据目录与当前配置摘要 |
| `version` | 输出版本号与构建信息 |
| `init -username admin` | 在无浏览器环境下初始化管理员账号 |
| `reset-password` | 重置管理员密码 |
| `rename-user` | 修改用户名 |
| `unbind-domain` | 解除面板域名绑定 |
| `disable-2fa` | 紧急关闭两步验证 |
| `visit-urls` | 打印面板访问地址 |
| `https-off` | 关闭面板 HTTPS |
| `cert-detach` | 解除面板证书绑定 |
| `migrations-list` | 查看数据库迁移清单 |
| `update-guard` | 检查或解除更新保护状态 |
| `set-port` | 设置面板监听端口 |
| `entrypath` | 设置或关闭安全入口路径 |
| `service` | 管理面板 systemd 服务 |
| `migrate-bt` | 宝塔面板迁移命令行通道 |

## 迁移命令行

`dougong migrate-bt` 提供 8 个子命令：`scan`、`preview`、`apply`、`rollback`、`status`、`standard-switch`、`cleanup`、`cleanup-restore`。写命令需要显式确认参数，详细用法与错误码见 [迁移指南](../migration/bt)。

## 退出码

- `0`：执行成功。
- `1`：执行失败或业务失败，输出中会带错误码与原因。
- `2`：用法或参数校验失败，例如缺少必填参数或确认参数。

> 所有子命令都支持通用参数 `-config <path>` 指定配置文件路径。需要人工救援时请先查看 [排障指南](../troubleshooting/guide)。
