# fix 轮报告：MongoDB Compass 连接说明（database-mgmt，2026-12-15）

## 问题

只用浏览器的人继续走 mongo-express 和本页。想用 MongoDB Compass 的人需要一套不把数据库端口暴露到公网的连法。

## 改了什么

- Mongo 实例页增加「用 MongoDB Compass 连接」。TCP 实例给出 SSH 隧道命令和 Compass 地址，可复制。本机端口固定 27018。密码不出现在命令或地址里。
- 套接字实例不生成隧道，说明改用本页或 mongo-express。
- 库行「高级管理」打开 mongo-express 的入口不动。
- 无新接口。PageSpec admin database-mgmt v1.8 的 6.3 节。

## 验证了什么

- `compass-guide` 单测 4 项通过：TCP 命令与地址、0.0.0.0 改写、套接字、缺地址。
- 界面字体子集已补上新文案用字，字体守卫通过。
- 无接口变更，不做契约核对。

## 没验证什么

- 没有在浏览器里点开这张卡，也没有用真实 SSH 和 Compass 连过。
- 全量测试、全量规则扫描、覆盖率没跑。要升级时用 `/validate`。
