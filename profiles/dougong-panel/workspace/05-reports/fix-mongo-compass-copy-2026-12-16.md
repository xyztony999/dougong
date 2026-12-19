# fix 轮报告：Compass 连接说明改成自带 SSH（database-mgmt，2026-12-16）

## 问题

上一版让用户在电脑上自己执行 `ssh -L`，再让 Compass 连本机 27018。Compass 的 Proxy/SSH 已经能填 SSH 主机、端口、用户和私钥，连接地址按服务器上的 localhost 即可。

## 改了什么

- `compass-guide.ts`、`CompassConnectCard.vue`：连接地址改为 `mongodb://localhost:<实例端口>/`。SSH Hostname / Port 22 / 用户 / 私钥写在说明里，对应 Compass 的 Proxy/SSH。不再给出 `ssh -N -L`。
- 面板若保存过登录账号，只显示用户名。密码仍然不显示。
- PageSpec 6.3 的 v1.8 说明订正。无新接口。

## 验证了什么

- `compass-guide` 单测 4 项通过。
- 字体守卫通过。
- `vue-tsc --noEmit` 通过。
- 无接口变更，不做契约核对。

## 没验证什么

- 没有用 Compass 实际连过。
- 全量测试、全量规则扫描、覆盖率没跑。要升级时用 `/validate`。
