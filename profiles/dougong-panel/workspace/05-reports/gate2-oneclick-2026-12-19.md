# Gate 2 复核报告：一键部署应用目录增量（宝塔式应用/框架一键部署）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-19 |
| 范围 | 一键部署应用目录增量全部代码：后端（`/app/deploy/*` 8 接口、迁移 035 `quick_deploy_app`、8 个内置模板、compose 渲染、复用已装 MySQL/MariaDB 自动建库、自动反向代理站点与已有证书 HTTPS 复用、启停重启/日志/移除含 deleteData、审计 +3 码、QD_001~QD_012 双语、测试）；前端（`/deploy` 页面重做：8 模板目录卡片、已部署应用表、部署表单弹窗、一次性凭证结果弹窗、移除确认弹窗、日志抽屉、只读负空间、i18n 双语、测试）；设计增量文档（D0/D1/D2/D3/D4、枚举池、审计字典 180、边界注记） |
| 设计基线 | Gate 1 报告 `05-reports/gate1-oneclick-2026-12-19.md`（WARN → 用户：4 项直接调整消除 + 接受剩余 3 项，记 pass）；`00-architecture/d0-clarification-oneclick-2026-12-19.md`；app-mgmt BA v2.2 / AA v2.3 / FL v2.2 / prd v1.6 / api v1.7（增量 v1.7）/ PageSpec admin+readonly v1.5；api-database-mgmt v2.9、api-site-mgmt v3.4、api-account-auth v2.8（字典 180）、04-business-enum.md（+deploy_app_status） |
| 复核方式 | 主会话复核：实现由工作流 `dwfrun-dd07c9b9` 的后端/前端子代理并行完成；主会话独立复跑全部门禁、全仓读码、泄漏扫描与真实浏览器走查，并修复复核发现的问题（见 §5）。非独立第三方复核（见 W-03） |
| 判定 | **WARN**（CRITICAL 0 / 契约断裂 0）；按入口约定暂停等用户确认 |
| 报告 | 05-reports/gate2-oneclick-2026-12-19.md |

## 1. 编译门控（最终工作区实跑，2026-12-19）

| 门控 | 结果 |
|------|------|
| `gofmt -l ./internal ./cmd`（backend） | 空（0 文件） |
| `go build ./...` / `go vet ./...` | exit 0 / exit 0 |
| `make check-noshell` | 阻断 0、复核 0、已豁免 1（既有 A-C2：计划任务按 cron 语义代执行） |
| `make test-linux`（Linux 语义全量） | exit 0：**全部通过（68 个包，新增 internal/store/quickdeploy 包）** |
| `npm run build`（vue-tsc --noEmit + vite build） | exit 0（33.19s，既有 chunk 体积告警） |
| `npx vitest run` | **84 文件 / 1338 测试全部通过**（0 failed；含字体守卫 9/9、i18n 字典冲突/占位符守卫、enums 180 码字典测试、部署 36 条） |
| 测试期 i18n 告警 | `[i18n] 词条冲突` 0 条、`缺少词条` 0 条 |
| Playwright 冒烟（`make e2e`，系统 Edge） | **23/23 passed**（28.9s；侧栏巡检含 /deploy 页面，无未处理异常） |
| 真实浏览器专项走查（临时 spec，不入库，`E:\Temp\dg-v080\verify\oneclick-*.png` 5 张截图） | 通过：/deploy 8 模板卡片（WordPress/Cloudreve/Halo/Typecho/Alist/Gitea/Wiki.js/Nextcloud）；WordPress 部署弹窗默认目录/端口、DB 实例下拉只列 MySQL/MariaDB（排除 PostgreSQL）、域名填写；提交 payload 正确；凭证结果弹窗显示数据库连接信息与一次性密码提示；完成后已部署列表显示「运行中」与域名访问链接；日志抽屉 200/500/1000 档位与日志行；移除确认弹窗勾选「同时删除数据」出现破坏性说明且提交 `{project,deleteData:true}` |

## 2. 规则扫描

### 2.1 后端 G-01 ~ G-08（本增量新增/改动代码）

| 规则 | 命中 | 说明 |
|------|------|------|
| G-01 无 shell 拼接 | 0 新增 | 新代码无 exec.Command；compose 走既有 `dockerx.ComposeRunner` 参数数组；DB/site 走既有服务方法 |
| G-02 无 SQL 拼接 | 0 新增 | 新 SQL 全在 `internal/store/quickdeploy` 参数化查询 |
| G-03 无硬编码凭据 | 0 真实 | 新增测试/常量仅占位值（`A1b2C3`、`DbPw`、`AdminPw24` 等）与随机密码字符集常量；无真实凭据 |
| G-04 SQL 只在 store 层 | 0 新增违例 | `quick_deploy_app` SQL 仅 `internal/store/quickdeploy/models.go`（全参数化） |
| G-05 无 panic 滥用 | 0 新增 | 无 panic |
| G-06 goroutine 有退出路径 | 0 新增 | 无新增 goroutine |
| G-07 编译+vet+test | 全绿 | 见 §1（68 包） |
| G-08 用户可见错误消息无 AI 味 | 0 新增 | QD_001~QD_012 中英双语（errcode 注册测试校验英文非空/无汉字）；无 `！`/emoji；detail 不含密码 |

### 2.2 前端 F-01 ~ F-07（本增量）

| 规则 | 命中 | 说明 |
|------|------|------|
| F-01 无 Options API | 0 | 新增/改动 .vue 全部 script setup |
| F-02 无裸 any | 0（非测试） | |
| F-03 请求只走 api 层 | 0 | views/deploy 仅调 `@/api/deploy` 与 `@/api/database` |
| F-04 无混入其他组件库 | 0 | 唯一 grep 命中为 deploy 测试内「断言不含 element-plus/ant-design-vue/vuetify」的反向断言 |
| F-05 无原生弹窗 | 0 | |
| F-06 typecheck + build 全绿 | 绿 | 见 §1 |
| F-07 用户可见文案无 AI 味 | 0 新增 | 新增文案经 t() 双语；无 `！`/emoji/空泛文案 |
| 视图层硬编码色清扫 | deploy 相关文件 0 命中 | 全部使用 var(--dg-*)/Naive 主题变量；全仓 theme 守卫测试通过 |

### 2.3 泄漏扫描（工作区相对 HEAD 的改动文件 + 未跟踪新文件，只读扫描）

| 类别 | 结果 |
|------|------|
| 公网 IP 字面量 | 仅 RFC 5737 示例 `203.0.113.10`（deploy.test.ts 访问入口测试）与文档章节号（如 `2.1.1.1`）；无真实服务器地址 |
| 身份特征串 | **0 命中** |
| 凭据形态赋值 | 全部为测试占位值（`A1b2C3`/`DbPw`/`AdminPw24`）、错误文案注释（`<已 YAML 转义的密码>`）、随机密码字符集常量与审计动作标签；无真实凭据 |
| 已知专项串 | **全部 0 命中** |

## 3. 契约对齐

### 3.1 接口 ↔ 后端路由 ↔ 前端函数 ↔ PageSpec（8 个 Action）

| Action | 后端路由（api/appmgmt/quickdeploy/module.go，Prefix `/app`） | 权限/CSRF | 前端函数（api/deploy.ts） | PageSpec admin/readonly |
|--------|------------------------------------------------------------|-----------|------------------------------|--------------------------|
| deployTemplateList | GET `/app/deploy/templates` | 两角色 | `deployTemplateList()` | admin/readonly 可读 |
| deployAppList | GET `/app/deploy/apps` | 两角色 | `deployAppList()` | admin/readonly 可读 |
| deployAppLogs | GET `/app/deploy/logs`（query project/tail） | 两角色 | `deployAppLogs(project,tail)` | admin/readonly 可读 |
| deployAppCreate | POST `/app/deploy/create` | admin + CSRF | `deployAppCreate(req)` | admin |
| deployAppStart | POST `/app/deploy/start` | admin + CSRF | `deployAppStart(req)` | admin |
| deployAppStop | POST `/app/deploy/stop` | admin + CSRF | `deployAppStop(req)` | admin |
| deployAppRestart | POST `/app/deploy/restart` | admin + CSRF | `deployAppRestart(req)` | admin |
| deployAppRemove | POST `/app/deploy/remove` | admin + CSRF | `deployAppRemove(req)` | admin |

- app-mgmt 模块接口 17→25（既有 /app 17 + `/app/deploy/*` 8，全部三段式；旧 `/deploy/templates`、`/deploy/up` 已删除）；PageSpec admin Action 17→25（S7 25/25），readonly 可读 3→6、负空间 14→19。
- 模块注册：quickdeploy 模块与 api/appmgmt 模块共用 Prefix `/app`；`Server.RegisterModules` 各自 `engine.Group("/app")` 注册，路由无冲突（后端 module_test 同前缀共存用例覆盖）；`Prefixes()` 重复 "/app" 对限流前缀判定无副作用（按路径前缀遍历）。

### 3.2 DTO / 响应形状

- 模板条目 `{id,name,summary,description,category,image,containerPort,defaultHostPort,requiresDatabase,databaseEngine}`：`dto.go` ↔ api v1.7 §B ↔ `frontend/src/types/deploy.ts` 逐字段一致；8 模板固定顺序与 id 一致（后端 `catalog_compose_test` 与前端 `DEPLOY_TEMPLATE_ORDER`）。
- 已部署条目 `{project,templateId,templateName,directory,hostPort,domain,https,siteId,dbInstanceId,dbName,dbUser,status,containers{total,running},accessUrl,createdBy,createdAt}`：无密码字段；状态 5 态推导与文档一致（unavailable/missing/running/partial/stopped）。
- 创建请求 `{templateId,directory,hostPort,domain?,https?,dbInstanceId?,memoryLimitMb?,cpuLimit?}`、响应 `{app,credentials{database?{host,port,name,user,password},admin?{username,password}},warnings[{kind,message}]}`：`dto.go` ↔ api §B ↔ `types/deploy.ts` ↔ 前端结果弹窗逐字段一致；凭证只在创建响应返回（列表/日志/审计均无密码；测试断言）。
- 日志 query `tail` 1~2000 缺省 500；启停重启 `{project}` → `{project,action,done}`；移除 `{project,deleteData}` → `{project,removed,dataDeleted,siteRemoved,databaseRemoved}`：与文档及前端 API 一致。

### 3.3 错误码 / 枚举 / 审计字典

| 项 | 核对结果 |
|----|---------|
| 错误码 QD_001~QD_012 | `errcode/quickdeploy.go` 12 个全部 `New(symbol, zh, en)` 双语；errcode 注册测试（全部 sentinel 英文非空无汉字）通过；api v1.7 §C 逐码同名同义；前端以 ApiError.message/fields/reason 直接呈现（`deployErrorText`） |
| 枚举 `deploy_app_status` | 04-business-enum.md 入池（running/partial/stopped/missing/unavailable）；`frontend/src/types/enums.ts` 新增 `DeployAppStatus` + `DEPLOY_APP_STATUS = localized({...})`；`views/deploy/check.ts` 的 `deployStatusItem` 改走 `dictItem(DEPLOY_APP_STATUS, status)`（未知状态回落原值） |
| 审计动作码 +3 | 后端 `quick_deploy_app_created / _operated / _removed` 与 api-account-auth v2.8 字典 180 一致；**Gate 2 发现前端 `AUDIT_ACTION_TEXT` 仍为 177 码且 deploy_app_status 未入 enums，已修复**（见 §5 E-02）：AUDIT_ACTION_TEXT 180 码、en-US core.ts 三条标签英文、enums.test 计数 177→180 + 3 锚点通过 |
| 审计 detail 无密码 | 后端 `createAuditDetail` / operate / remove detail 均无 password 字段（测试断言）；凭证（DB 密码/Nextcloud admin 密码）不落库（迁移 035 表无密码列） |

### 3.4 数据表 / OHS / 装配 / 逻辑核对

| 项 | 核对结果 |
|----|---------|
| 迁移 035 | `035_quick_deploy_app.sql` 与 api §D DDL 逐列一致（project UNIQUE、https 0/1、db_instance_id 可空、两时间列、索引 idx_quick_deploy_app_created）；`store/migrate_035_test.go` 验证列/唯一/幂等；repo 全参数化（SQL 仅 internal/store/quickdeploy） |
| 数据库配套 OHS | `quickdeploy/adapters.go` dbProvisionerAdapter 调 dbmgmt 既有方法：校验 ListInstances（engine∈mysql/mariadb、ConnMode=tcp、ConnState=reachable、CredentialsSet、Port>0）→ QD_008；CreateDatabase(utf8mb4) / CreateDBUser(host `%`) / GrantDBUser(level all)；清理 DeleteDBUser + DeleteDatabase（不存在视为已清理）；登记 api-database-mgmt v2.9 |
| 自动建站 / HTTPS OHS | siteAdapter 调 sitemgmt：CreateSite(reverse_proxy, listen 80, upstream 127.0.0.1:port, websocket true) → QD_010；HTTPS：CertList 找 valid/expiring_soon 且覆盖域名（精确/通配单级）→ UpdateSite 补 `443 ssl` + CertDeploy；无证书→warning https_no_certificate；附证失败→warning https_attach_failed 并回退 listen 80；登记 api-site-mgmt v3.4 |
| 部署编排 / 回滚 | deploy.go：校验（QD_001~004/011/008、AUTH_012 资源上限）→ DB 配套 → 创建目录 0755 → 写 compose（0600，marker/镜像/端口/卷/DB env + host.docker.internal + extra_hosts/Nextcloud admin env/可选 mem_limit/cpus）→ compose up → 建站/HTTPS → 写入 quick_deploy_app → 审计 created；失败 defer 回滚本次新建（compose down、DeleteSite、DeleteDBUser/DeleteDatabase、删编排/新建目录），失败审计记 failure |
| 生命周期 | List 实时合并 ComposeRunner.ListProjectFacts 推导 5 态；Start/Stop/Restart 按记录 directory+configFile 组 fact（VerbUp/VerbStop/VerbRestart）+ 审计 operated；Logs（记录不存在 QD_007、未运行返回空 lines、tail 1~2000）；Remove（down 幂等 → 删站幂等 → deleteData 删用户+库+安全递归删目录 → 删记录 → 审计 removed；deleteData=false 保留目录与库） |
| main 装配 | `storequick.New(db)` + `NewQuickDeploy(composeRunner, AdaptDatabaseProvisioner(dbSvc), AdaptAutoSite(siteSvc), quickStore, auditSvc, WithPanelDataDir(panelDataDir))`；模块注册 `quickapi.NewModule(authSvc, quickDeploy)`；无新增配置键 |
| 设计文档同步 | D0/D1/D2/D3/D4、枚举池、api-database-mgmt v2.9、api-site-mgmt v3.4、api-account-auth v2.8、docker-mgmt 边界注记齐备；engine-cli check 11 pass / 0 warn / 0 fail（Gate 1 时复跑；最终再跑） |

## 4. 入口可达性（真实浏览器逐条）

1. 侧栏「一键部署」→ `/deploy`：应用目录 8 张模板卡片全部可见（名称/分类/简介/默认端口/镜像/需要数据库标记）；只读角色由 `auth.isAdmin` 隐藏部署按钮。
2. 点 WordPress「部署」→ 表单弹窗：默认安装目录 `/opt/dougong-apps/wordpress`、默认端口 8080、域名输入；数据库实例下拉只列 MySQL/MariaDB（mock 实例含 postgres 被过滤排除）；选择实例后提交（payload 含 templateId/directory/hostPort/domain/dbInstanceId）。
3. 部署结果弹窗：访问入口、数据库连接信息（host/port/name/user/password，含一次性密码提示与复制按钮）；关闭后刷新已部署列表（运行中 Tag、域名链接）。
4. 已部署应用操作：日志抽屉 200/500/1000 默认 500，显示日志行；移除确认弹窗显示目录/库/域名，勾选「同时删除数据」出现破坏性说明；确认提交 `{project,deleteData:true}`。启动/停止/重启按钮按状态启用（前端测试覆盖状态映射与 disabled）。
5. 只读负空间（源码断言 + 前端测试）：无部署按钮/表单/结果弹窗/启动/停止/重启/移除入口，仅模板目录、已部署清单与日志；写接口服务端 AUTH_008（后端 module_test 覆盖）。

## 5. 复核发现与已修复项

| 编号 | 发现 | 位置/证据 | 修复/验证 |
|------|------|-----------|-----------|
| E-01 | 前端全量 vitest 首跑 1 失败：字体守卫缺字「博」「团」（新增文案「博客」「团队」） | `fonts.test.ts` 报 missing `['博','团']` | 重跑 `python frontend/scripts/fonts/build-ui-fonts.py` 重建子集（字体资产/fonts.css/ui-corpus 更新）；fonts.test 9/9；全量 1338 通过 |
| E-02 | **前端审计动作字典未同步**：`AUDIT_ACTION_TEXT` 仍 177 码（缺 3 个新码），`enums.ts` 未建 `DEPLOY_APP_STATUS`（页面用本地状态映射） | `types/enums.ts` 键数 177 ≠ 文档 180；`grep deploy_app_status` 无命中 | 补 `quick_deploy_app_created/operated/removed` 三行 + core.ts en 标签；新增 `DEPLOY_APP_STATUS`（localized）并让 `check.ts` 走 `dictItem(DEPLOY_APP_STATUS)`；`enums.test.ts` 177→180 + 3 锚点 + 前缀计数；受影响 51 用例与全量 1338 全过 |
| E-03 | 浏览器走查脚本（临时）按 Escape 未能关闭 Naive 日志抽屉导致后续点击被遮罩拦截 | 临时 spec 首跑失败；非产品缺陷 | 脚本改用抽屉关闭按钮；复跑通过（未改业务代码） |

## 6. 测试证据

| 侧 | 新增/变更测试 | 实跑结果 |
|----|---------------|---------|
| 后端 | 24 个测试函数 / 45 个用例（quickdeploy 目录+compose 渲染+校验冲突+成功编排+回滚+HTTPS 复用+生命周期+API 权限/CSRF/英文错误），`internal/store/migrate_035_test.go`（迁移 035 列/唯一/幂等），`internal/store/quickdeploy/repo_test.go`；errcode 全量双语注册测试覆盖新增 QD 码 | `make test-linux` 68 包全过；`gofmt`/`go build`/`go vet`/`check-noshell` 绿 |
| 前端 | `views/deploy/__tests__/deploy.test.ts` 36 条；更新 `src/__tests__/v08deploy.test.ts`、`types/__tests__/enums.test.ts`（180 码）与 i18n 字典（misc.ts + core.ts）；字体子集重建 | `npx vitest run` 84 文件 / 1338 用例全过；`npm run build` 绿；i18n 告警 0 |
| 端到端/浏览器 | `make e2e` 23/23；临时浏览器走查 spec 1 项通过（5 张截图 `E:\Temp\dg-v080\verify\oneclick-*.png`） | 通过 |
| 变异检验/覆盖率 | **本轮未做系统变异检验与覆盖率测量**（如实登记，见 W-03） | — |

## 7. WARN 项（呈请确认，不阻断）

| 编号 | 内容 | 建议处置 |
|------|------|---------|
| W-01 | **真实 Linux/Docker 环境实机验证项**（开发机 Windows 无 Docker daemon/nginx，单元测试用 fake 网关，浏览器走查 mock 写接口与实例/列表/日志）：①真实环境 8 个模板镜像 tag 可拉取与容器启动（WordPress/Cloudreve/Halo/Typecho/Alist/Gitea/Wiki.js/Nextcloud）；②真实 MySQL/MariaDB 实例自动建库/建用户/授权与删除清理；③真实 nginx 站点自动创建（reverse_proxy）/已有证书 HTTPS 复用（UpdateSite 443 ssl + CertDeploy）与移除；④真实 compose 启停重启/日志/移除含 deleteData 删目录与库；⑤服务器升级后的浏览器复核部署流程 | 服务器升级后逐条验证（每步经用户确认）；与既有 Gate 1 W-01 口径一致 |
| W-02 | **镜像 tag 基线未联网核验**：设计表固定 8 个镜像引用，实现按同一表固定；离线环境无法验证 Docker Hub 上每个 tag 当前可拉取 | 首次真实部署时验证并按需仅调整镜像常量（实现阶段已允许）；如实登记 |
| W-03 | **Gate 2 为主会话复核 + 未做系统变异检验/覆盖率测量**（实现由工作流子代理完成，复核由主会话独立实跑门禁/读码/浏览器走查；非独立第三方） | 接受本次复核；如需独立复核或补变异/覆盖率测试另行安排 |
| W-04 | **设计裁量沿用（Gate 1 已确认）**：HTTPS 仅自动复用已有有效/临期证书（无证书保持 HTTP + warning，新申请仍到 SSL 证书页）；仅 Nextcloud 自动生成管理员凭证（其余首次访问向导设置）；数据库仅复用已装 MySQL/MariaDB；不自动装数据库/证书 | 已按用户 Gate 1 确认口径实现；如实登记为已知范围边界 |

## 8. 结论

**WARN**（CRITICAL 0 / 契约断裂 0）。编译门控全绿（后端 68 包 / 前端 84 文件 1338 用例 / 构建 / e2e 23/23 / 浏览器走查通过）；规则扫描本增量零新增违例；契约对齐零差（8 接口 ↔ 路由 ↔ 函数 ↔ PageSpec、DTO/响应形状、QD_001~QD_012、deploy_app_status、审计字典 180、迁移 035、OHS、回滚/生命周期）；泄漏扫描 0；复核发现 2 处真缺口（字体守卫缺字、前端审计字典/枚举未同步）均已修复复验。WARN 4 项中 W-01/W-02 归实机验证与镜像拉取核实，W-03 复核独立性/未做变异，W-04 为 Gate 1 已确认的设计裁量。

按入口约定（WARN 策略=暂停等我确认）暂停后，用户 2026-12-19 确认接受全部 WARN 并交付，Gate 2 记 **pass**（工作区改动未提交、未发版，待用户指示）。

## 9. 用户确认（2026-12-19）

| 项 | 用户选择 | 落实 |
|----|---------|------|
| WARN 处置 | **接受并交付** | 接受 W-01~W-04 全部 WARN；Gate 2 记 **pass**；代码与设计文档交付在工作区（未提交、未发版，待用户另行指示） |
| 实机验证 | 归服务器升级后逐条确认 | W-01 真实 Docker/MySQL/nginx 实机项、W-02 镜像 tag 拉取核实按既有流程在部署环境验证 |
