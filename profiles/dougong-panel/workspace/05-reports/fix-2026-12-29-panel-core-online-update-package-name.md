# /fix 报告：在线更新安装包结构校验期望文件名错误（panel-core）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-29 |
| 模块 | panel-core（面板内在线更新，`backend/internal/service/panel`） |
| 变更类型 | 纯代码缺陷（代码与既有设计/注释口径不符） |
| 修复前基线 | `v0.8.3`（`8ac4dd0`） |
| 入口模式 | /fix 会话轨（不做模式选择题、不用多代理） |
| 计划确认 | **已跳过确认**：改动只有一处生产调用参数（加注释）与对应测试夹具/一个回归用例，无设计/接口/前端影响，验证项显然（符合 fix skill Step 3 免问阈值） |

## 1. 问题陈述与根因

- **现象**：在面板内执行「下载并校验」在线更新时，下载/签名校验通过后停在包结构阶段，失败态 `PANEL_019`，`stage=package`，原因：`安装包结构不符：根目录只允许一个文件 dougong-linux-amd64.tar.gz（发现 "dougong-linux-amd64"）`。
- **期望**：发布包 `dougong-linux-<arch>.tar.gz` 根目录内唯一文件是二进制 `dougong-linux-<arch>`（`.github/workflows/release.yml:53-60`：`go build -o ../out/dougong-linux-amd64` → `tar -czf dougong-linux-amd64.tar.gz dougong-linux-amd64`）；包结构校验应接受该文件并继续可执行性预检。
- **根因**：`backend/internal/service/panel/updatedownload.go` 把发布**资产名** `pkgName`（`dougong-linux-<arch>.tar.gz`）传给 `extractUpdatePackage(..., wantName, ...)`，而正确的包内条目名是去后缀的二进制名 `dougong-linux-<arch>`（同文件注释 :188 与 `api-panel-core.md` D-P30 已写明）；测试夹具 `goodUpdateFixture` 也用资产名作为 tar 条目名，导致缺陷长期未被测试暴露。

## 2. 改了什么

| 文件 | 改动 |
|------|------|
| `backend/internal/service/panel/updatedownload.go` | 新增 `binName := strings.TrimSuffix(pkgName, ".tar.gz")`（注释注明与 release.yml 一致），第 191 行 `extractUpdatePackage(pkgPath, binTmp, binName, ...)` 改传包内二进制名；错误文案/流程/接口无变化 |
| `backend/internal/service/panel/update_test.go` | 新增 `updateBinaryName()` 从资产名派生真实包内文件名；`goodUpdateFixture`、extra-entry 与 symlink 夹具改用真实二进制名；`TestUpdateDownloadFailures` 新增用例 `package root entry uses asset filename instead of binary name`（旧错误结构必须被 `PANEL_019 / stage=package` 拒绝） |

设计文档未改：仓库既有 `api-panel-core.md` D-P30 与 `updatedownload.go:188` 注释均已写「只允许根目录一个常规文件 `dougong-linux-{arch}`」，代码向文档回归。前端 / 接口 / 数据库 / 领域视图 / README 无需变更。

## 3. 验证了什么（轻量验证四项）

1. **编译**：`go build ./... && go vet ./...` 通过；`gofmt -l backend/internal/service/panel/updatedownload.go backend/internal/service/panel/update_test.go` 无输出。
2. **受影响的测试（含反向验证，红→绿）**：
   - **修复前（红）**：`go test ./backend/internal/service/panel -run 'TestUpdateDownloadInstallFinalizeRollback|TestUpdateDownloadFailures' -count=1` 失败，输出精确复现线上问题：
     - `TestUpdateDownloadInstallFinalizeRollback`：`timeout waiting for update state [ready] (have failed, err=&{Stage:package Code:PANEL_019 Reason:安装包结构不符：根目录只允许一个文件 dougong-linux-amd64.tar.gz（发现 "dougong-linux-amd64"）})`
     - `TestUpdateDownloadFailures/package_root_entry_uses_asset_filename_instead_of_binary_name`：旧结构被错误接受（`have ready`），修复后应被拒绝
     - `TestUpdateDownloadFailures/executable_version_mismatch`：真实包结构在包结构阶段提前失败（本应进入 executable 阶段）
   - **修复后（绿）**：同命令通过（`ok github.com/dougong/dougong/backend/internal/service/panel 1.664s`）；随后全包回归 `go test ./backend/internal/service/panel ./backend/internal/api/panel -count=1` 两包全过（2.926s / 3.727s）。
3. **范围内规则扫描**：只扫本次改动两文件——无外部命令/shell 拼接、无 SQL、无凭据/敏感信息、无新增用户可见文案（错误消息未改）、无 `fmt.Print`/panic/goroutine 变更；`git diff --check` 无告警。
4. **契约核对**：接口无变更（`POST /panel/update/download` 路径/字段/错误码/响应不变），无需前后端契约核对。

真实发布包佐证：从 v0.8.3 Release 下载的 `dougong-linux-amd64.tar.gz` 用 `tarfile` 检查根目录条目为 `['dougong-linux-amd64']`，与修复后期望一致（arm64 包因核对脚本只下载 amd64 未检查，但 release.yml 打包命令同构）。

## 4. 没验证什么

- 未跑全量规则扫描 / 全量测试（按 /fix 轻量口径；`make test-linux` 全仓 78 包、前端/vitest/e2e 未跑，`/validate` 可做全量）。
- 未在真实服务器执行「设置页 → 在线更新 → 安装到 v0.8.4+」的整链（需要目标服务器发布新版本与管理员确认重启；本次只在单元/HTTP 夹具中验证打包结构校验与后续阶段）。
- 未变更前端，无需前端/浏览器验收。

## 5. 待跟进项

- 本次只修正包结构校验的期望名；若后续发布包格式变更，需同步 `updateReleaseAssetFmt`、`binName` 派生与测试夹具。
- `doc-center.json` 仍是仓库既有生成器元数据改动（与本次修复无关，未纳入 diff 自查范围外的提交）。

## 6. 发版建议（按 docs/RELEASING.md）

- 本次改动修改了后端 Go 代码，**会改变发布二进制**，按 RELEASING.md 需要发版（打 tag + GitHub Release），不能只 commit。
- 因 `v0.8.3` 刚刚发布且用户服务器尚未升级，建议按既有「未部署前的小增量并入重发」惯例并入 `v0.8.3` 重发（删旧 Release/tag 后在新提交重打），或按语义化发 `v0.8.4` PATCH 修复版；由用户决定发版指令后执行（本次 /fix 未提交、未推送、未发版）。
- **后续（2026-12-29）**：用户拍板并入 `v0.8.3` 重发——提交 `f0de98a`（修复+报告+INDEX）与 `c3c2f3a`（CHANGELOG 中英文补记）推送 main，CI `52348215183` 与 Integration `52348215157` 绿后删除旧 Release/tag，在新提交 `c3c2f3a` 重打 annotated `v0.8.3`（tag 对象 `3a8f48d`）；Release run `52351223552` 绿，`verify_release.py` 18/18 通过。
