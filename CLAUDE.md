# 斗拱面板

业务项目仓（由 engine 工作台孵化向导创建；引擎不驻留本仓，栈资产经激活挂载）。

## Profile 绑定

当前激活：**dougong-panel**（business，depends: go-vue3）

@profiles/dougong-panel/CLAUDE.md

> 引擎各阶段执行前，按 skills 内「Profile 绑定」节完成槽位替换（manifest：profiles/dougong-panel/profile.yaml）。
> 切换/摘除：/profile use <name> / /profile off

## 文档

- profiles/<name>/workspace/ — 设计文档（00-architecture / 01-solution / 02-detailed / 05-reports）
- profiles/<name>/knowledge/ — 知识库四节（/profile kb 蒸馏）

## 本地测试（Windows 开发机）

后端测试统一走 `make test-linux`（Windows 交叉编译 linux/amd64 测试二进制 → WSL 执行）；
Windows 上 `make test` 会自动委派到它。原因：测试/被测代码会用通配地址（0.0.0.0）探测端口
（appmgmt 端口冲突检查、toolx 落点探针），Windows 原生 `go test` 会被防火墙按「每次编译出的
新临时 exe 路径」反复弹窗，且与 Linux CI 语义不一致。单包调试：`make test-linux PKG=./internal/xxx`。
前端测试（vitest）不受影响。实现与细节见 scripts/test-linux.sh 头注释。
