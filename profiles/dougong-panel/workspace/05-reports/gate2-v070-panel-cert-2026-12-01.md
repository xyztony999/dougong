# Gate 2 复验报告：v0.7.0 补发增量（面板证书生命周期）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-01 |
| 范围 | panel-core + site-mgmt 面板证书生命周期增量（D0 F1~F9） |
| 设计基线 | api-panel-core.md v3.4 D-P26、api-site-mgmt.md v3.2、PageSpec panel-core v1.8 / site-mgmt v1.6 / readonly v1.8 / v1.5、api-account-auth.md v2.5（字典 173） |
| 判定 | **WARN**（CRITICAL 0 / 契约断裂 0） |
| 报告 | 05-reports/gate2-v070-panel-cert-2026-12-01.md |

## 1. 编译门控（全部实跑）

| 门控 | 结果 |
|------|------|
| `make test`（交叉编译 + WSL，60 包） | **全部通过** |
| `gofmt -l ./cmd ./internal` | 空（0 文件） |
| `go vet ./...` | exit 0 |
| `GOOS=linux GOARCH=amd64 go build` | exit 0 |
| `make check-noshell` | 阻断 0、复核 0、已豁免 1（既有 A-C2） |
| `npm run typecheck`（vue-tsc --noEmit） | exit 0 |
| `npm run test`（vitest，63 文件） | **1061 passed**（0 failed / 0 todo） |
| `npm run build`（vite build） | exit 0（30.59s） |
| `make build-dev` + Playwright e2e（msedge） | **21/21 passed**（21.4s） |

## 2. 规则扫描

### 后端 G-01 ~ G-08

| 规则 | 命中 | 说明 |
|------|------|------|
| G-01 exec.Command 带 -c | 32 | 全部在 `cmd/noshellcheck/testdata/`（测试夹具，非生产代码）；生产代码 0 新增 exec 调用点 |
| G-02 Sprintf 拼 SQL | 0 | |
| G-03 硬编码凭据 | 1 | 既有 `%%DROP%%` 标记（firewall/zone.go），非凭据 |
| G-04 store 层外 SQL | 0 新增 | |
| G-05 panic（非测试） | 0 | |
| G-06 goroutine 启动点 | 0 新增 | 本增量无新 goroutine |
| G-08 用户可见文案含 ！/emoji | 0 | |

### 前端 F-01 ~ F-07

| 规则 | 命中 | 说明 |
|------|------|------|
| F-01 非 setup 的 .vue | 0 | |
| F-02 裸 any | 0 | |
| F-03 views/components 直接 fetch/axios | 0 | |
| F-04 其它组件库 | 0 | |
| F-05 原生 alert/confirm | 0 | |
| F-07 文案（！/emoji/恭喜） | 6 + 62 | 全部为既有误报（`!==` 运算符匹配 `!`、模板表达式中的 `！`），本增量新增用户面字符串逐条人工读合规 |

## 3. 契约对齐

### 3.1 接口 ↔ Action ↔ 路由

| 接口 | 后端路由 | 前端 Action | 跨层断言 |
|------|---------|------------|---------|
| POST /panel/cert/deploy | routes.go write 组（admin+CSRF） | certDeployToPanel | panelCertLifecycle.test.ts ✓ |
| POST /panel/cert/detach | routes.go write 组（admin+CSRF） | certDetach | panelCertLifecycle.test.ts ✓ |
| GET /panel/cert/status（扩展字段） | 既有路由，DTO +bindDomain/domainMismatch/certDomains | certStatus（既有） | types/panel.test.ts ✓ |
| GET /panel/config/detail（https 组扩展） | 既有路由，HTTPSView +bootMode/restartPending | configDetail（既有） | types/panel.test.ts ✓ |
| GET /sites/cert/list（+installedOnPanel） | 既有路由，CertItem DTO +InstalledOnPanel | certList（既有） | panelCertCard.test.ts ✓ |

### 3.2 审计动作码字典（173 码）

| 码 | 后端常量 | 前端 AUDIT_ACTION_TEXT | api-account-auth §3.4 |
|----|---------|----------------------|---------------------|
| panel_cert_deployed | ActionPanelCertDeployed ✓ | 安装证书到面板 ✓ | ✓ |
| panel_cert_detached | ActionPanelCertDetached ✓ | 解除面板证书 ✓ | ✓ |
| panel_https_forced_off | ActionPanelHTTPSForcedOff ✓ | 强制关闭面板 HTTPS ✓ | ✓ |

字典全量交叉校验：文档 173 行 ↔ 前端 173 条，码与释义逐字一致，零差异。

### 3.3 错误码

| 码 | 后端 | 前端 | 文档 |
|----|------|------|------|
| PANEL_015 | ErrCertNotInstallable ✓ | PanelErrorCode 联合类型 ✓（不入拦截器表——两态文案页面级分流） | api v3.4 §3.4 ✓ |
| CERT_001（复用） | errcode.ErrCertNotFound ✓ | 安装弹窗 catch 分流 ✓ | api-site-mgmt v3.2 §3.4 ✓ |

### 3.4 OHS 跨模块装配

| 契约 | 提供方 | 消费方 | main 装配 |
|------|--------|--------|----------|
| PanelCertRecordReader.GetForPanelInstall | sitemgmt.Service（certpanel.go） | panel.Service（certdeploy.go） | main.go panelCertRecordReader 适配器 ✓ |
| PanelCertFingerprinter.CurrentPanelCertFingerprint | panel.Service（certdeploy.go） | sitemgmt.Service（certpanel.go） | main.go Options.PanelCertFingerprinter ✓ |

两方向并存、不构成包级循环（接口定义在各消费方，实现经 main 注入）。

## 4. 入口可达性（前端 9 条链路）

设置页 3 条 + 证书页 6 条，逐条核对「触发 → 弹窗/确认 → Action → 端点」：确认类按钮不自带执行、一次点击一个写请求、readonly 全部写入口不渲染。详见 frontend/tasks.md 入口可达性核对表。

## 5. 设计偏差登记

### 前端（A-F61 ~ A-F66）

| 编号 | 内容 |
|------|------|
| A-F61 | 安装弹窗下沉 `src/components/AppPanelCertInstallModal.vue`（跨模块 import views 内部文件禁令 vs D0「不复制实现」冲突，取公共组件下沉） |
| A-F62 | api 函数名沿 panel-core 自身 Action 名 certDeployToPanel/certDetach（site-mgmt PageSpec 的 panelCertDeploy/panelCertDetach 是页面侧 Action 编号） |
| A-F63 | PANEL_015 两态按「发起行+bindDomain」前端判态，不依赖响应 data（W-07 单句口径） |
| A-F64 | imported/acme 模式保存 toast 加「已保存，」前缀对齐「配置即时保存」口径 |
| A-F65 | 证书页写动作后同时刷新 panelStore.loadConfig（GET 读，面板卡模式/待重启 tag 数据源） |
| A-F66 | 域名不符警示文案两页统一（主会话裁定）：site-mgmt PageSpec admin/readonly 订正为与 panel-core Card 4 同一句（不升版本，记入更新记录） |

### 后端（A-P30 ~ A-P35、A-SM24）

| 编号 | 内容 |
|------|------|
| A-P31 | 域名覆盖=SAN 与 bind_domain 大小写不敏感全等、泛域名不自动展开（沿 D-P12 从紧口径） |
| A-P32 | deploy 通道未装配 fail-closed PANEL_015 |
| A-P35 | CLI 重启询问非交互输入视为 N |
| A-SM24 | imported 证书私钥路径取自扫描到的站点配置 ssl_certificate_key（配置中未指明视为不可定位） |

### 主会话处置

| 项 | 内容 |
|----|------|
| containerTerminal.test.ts | 既有用例在全量并行时撞 5s 默认预算（体内 resetModules 后动态 import 整个 store，耗时在转译不在逻辑）——为该用例单独放宽超时（it 第三参 30000），改后全量绿 |
| v0.8 注释残留 | 块级切换并入 v0.7.0 时前端 5 个文件注释仍写「v0.8」——订正为 v0.7.0（12 处，仅注释） |

## 6. WARN 项（非阻断）

| 编号 | 内容 | 处置 |
|------|------|------|
| W-01 | govulncheck 未在本机运行（不在 PATH）——CI 已转阻断，推送后由 CI 执行 | 推送后核对 CI 绿 |
| W-02 | F-07 扫描 6+62 命中均为既有误报（`!==` 运算符与模板表达式中的 `！`），本增量新增用户面字符串逐条人工读合规 | 不处理（既有债务） |
| W-03 | Linux 实机验证项：CLI https-off/cert-detach 的 systemd 重启交互、info 的 TLS 探测三态、ACME 真实签发——均归 Linux 冒烟 | 服务器升级后验证 |
| W-04 | CertDeployResult.Cert.Status 硬编码 CertStatusValid（API 文档响应契约不含 status 字段，该字段为 additive 多余；expiring_soon 证书安装后响应仍显示 valid） | INFO 级——前端不消费该字段，不影响行为；后续可改为读时推算 |

## 7. 结论

**WARN**（CRITICAL 0 / 契约断裂 0）。编译门控九项全绿、规则扫描零新增违例、契约五方对齐零差（接口↔Action↔路由↔DTO↔字典）、跨层断言 4 条补真、入口可达性 9 条逐环核对、e2e 21/21。WARN 4 项均非阻断（W-01 归 CI、W-02 既有债务、W-03 归实机、W-04 INFO 级）。
