# 斗拱面板 应用管理（app-mgmt）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.10 |
| 状态 | 稳定（**v1.8 增量 ⚠️A15〔一键部署增强〕设计默认已由用户 2026-12-21 已确认——ADR-039（Gate 1 报告 05-reports/gate1-v081-B2-2026-12-20.md 第七节第 1 项）**） |
| 最后更新 | 2026-12-25（**v1.10 migration 跨模块契约登记（B.2-7，Gate 1 W-05 用户拍板 2026-12-25）**：Node 项目接管登记 OHS（`NodeProjectAdopter`）；零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举变更；6.1 +v1.10 行；详见文末增量 v1.10）；2026-12-21（**v1.9 B5 文档同步**：3.3 补登权限键映射 app.view / app.manage（对齐 account-auth v2.12 §D 与 B4 落码现况）；D-30 消费方注记闭环——docker-mgmt v1.4 已登记 ComposeRunner.Pull/ConfigCheck 且 B5 裁定不新增对外 HTTP compose pull 动作；6.1 +v1.9 行）；2026-12-21（**Gate 1 订正注记，不升版本（B3 I-05）**：消费方注记——site-mgmt `sitesvc.CreateSite` 新增可选 `webServer` 字段（缺省 nginx），本模块建站联动 / AutoSiteGateway 未传该字段、消费方零改动（5.1 消费行注记；6.1 +订正行））；2026-12-21（**Gate 1 订正，不升版本**：I-03 D-32「plan→running」笔误订正为「pending→running」；6.1 更新记录 +Gate 1 订正行）；2026-12-21（v1.8 interface_added×11 + interface_changed + table_added + table_changed + enum_added×2 + rule_added×11：v0.8.1 B2 一键部署增强（prd-app-mgmt.md v1.7 4.5 节 FR-14~21 / ⚠️A15，d0-clarification-v081-2026-12-20.md §1.1 第 1 项 / §3；设计默认待用户复核→**用户 2026-12-21 已确认**〔订正复核 R2 顺手同步〕）——①interface_added×11（/app/deploy 再 +11：POST template-create / template-update / template-delete、POST update、POST upgrade、POST backup、GET backups、POST backup-delete、GET backup-download、GET task-list / task-detail），接口 25→36（GET 8→12 / POST 17→24）；②interface_changed：templates 增 8 个内置模板（16 个，分类 +tools）+ 自定义模板条目（source / composeContent，query +category?）、deploy/create 支持自定义模板与 9 个占位符替换（credentials.admin）、deploy/apps 条目 +image / templateImage / upgradeAvailable / runningTaskId；③table_added：deploy_template（迁移 041）、deploy_app_task + deploy_app_backup（迁移 042）；table_changed：quick_deploy_app +image / +memory_limit_mb / +cpu_limit 三列（迁移 043）；④错误码 +QD_013~020（QD 段 12→20）；⑤枚举 +deploy_template_source / +deploy_app_task_action（deploy_app_task 与 deploy_app_backup 复用 app_task_status 取值域）；⑥审计 +7 动作码（字典 199→212 的组成部分）；⑦rule_added D-22~D-32。权威增量见文末「增量 v1.8」。）；2026-12-19（v1.7 interface_added / table_added / enum_added / rule_added：一键部署应用目录增量——新增 /deploy 第二接口前缀 8 接口（deployTemplateList/deployAppList/deployAppLogs 两角色 + deployAppCreate/Start/Stop/Restart/Remove admin+CSRF），接口 17→25；迁移 035 quick_deploy_app；错误码 QD_001~012；枚举 deploy_app_status；审计动作码 +3 字典 177→180；模板 8 个；详见增量 v1.7）；2026-11-30（v1.6 接口路径订正（M2 三段式口径）：应用日志接口由两段式 GET /app/log 订正为 **GET /app/log/tail**，前后端同版本发布、旧路径不留；3.3 矩阵 / 接口清单 / 接口详情 / 5.1 / D-11 与 v1.2、v1.5 增量节一并同步；接口数 17 不变、请求与响应形状不变。v1.5 用户裁决 1 口径同步：应用单元日志同样仅管理员可经服务管理日志接口查看——service-mgmt GET /services/unit/logs 对只读角色拒绝 `dougong-app-*` 单元（AUTH_008）；⚠️A8 边界覆盖两个入口；零接口、零逻辑变更。v1.4 site-mgmt v3.0 跨模块登记：建站联动产物为「面板创建」站点，可在网站管理页删除；删除后 hasSite 随站点实况变 false；补齐提供方登记；零接口、零逻辑变更。v1.3 v0.7 迭代增量 D3：C6 应用健康检查——新增 POST /app/app/health、list 条目增 health、新增错误码 APP_017、新增枚举 app_health_status、迁移 022_app_health.sql 表重建；接口 16→17。v1.2 2026-11-23 宝塔式重组 D3：create 增 runtime 与 Node 启动方式、容器形态下线 APP_014；list 增运行时与 Node 就绪度；迁移 018）。**跨模块登记（不升版本，2026-12-09）**：+进程内读契约 HasNodeProjects（供 env-mgmt 卸载警示在用判定消费——api-env-mgmt.md v1.9 D-30 PanelUsageGateway；v0.7.1 用户裁决）；零 HTTP 接口变更、零逻辑变更（新增一个只读方法）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-07 输入指针 prd-app-mgmt.md v1.7→v1.8；W-08 现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）（D-11 / 1.5 / 3.1 / 3.2 / 5.1）；6.1 +Gate 1 订正行） |
| 输入 | **prd-app-mgmt.md v1.8（v1.8 增量输入：4.5 节 FR-14~21 一键部署增强——FR-17 自定义模板管理 / FR-18 配置修改 / FR-19 升级 / FR-20 备份 / FR-21 任务跟踪，BR-27~31、N2 #24~36、⚠️A15 设计默认、待对齐-11；完备性 G 5/5、T 适用 12/12、N 4/4）、d0-clarification-v081-2026-12-20.md §1.1 第 1 项 / §3、domain-model.md v1.34、D1 三文档（BA v2.3 / AA v2.4 / FL v2.3，⚠️A15）、api-docker-mgmt.md（ComposeRunner 既有契约）、api-database-mgmt.md §4.10 / §5.1（DumpStream）、api-site-mgmt.md v3.5（AutoSiteGateway 既有服务方法）、ADR-039（设计默认，用户 2026-12-21 已确认）**；prd-app-mgmt.md v1.5（FR-01~13；完备性检查通过：G 5/5、T 适用 8/8、N 4/4；**FR-13 应用健康检查，D0 v0.7 C6**；v1.4 跨模块登记；v1.5 服务日志可见范围同步）、**用户裁决 1（2026-11-30，服务日志对只读角色的可见范围）与 api-service-mgmt.md v1.2（D-12：readonly 请求 `dougong-app-*` 单元日志 → AUTH_008）**、domain-model.md v1.27（app+app_task 双聚合根+启动方式值对象）、D1 三文档（BA v2.1 / AA v2.2 / FL v2.1，⚠️A1~A12+⚠️A14+安全四道防线）、d0-clarification-v0.7-iteration-2026-11-30.md（C6 + §4 迁移号预分配 022）、**api-site-mgmt.md v3.1（站点来源 site_origin、面板创建标记、POST /sites/site/delete 与 site/unmanage，D-24~D-26）**、api-env-mgmt.md v1.8、prd-env-mgmt.md v1.8 |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3）；认证=HttpOnly Cookie 会话 + CSRF token（R-02，复用 account-auth）；鉴权=RBAC 两角色边界矩阵（ADR-018；日志 admin 专属 ⚠️A8）；外部命令一律字面量参数数组（R-08） |

## 1. 模块设计概述

### 1.1 业务背景及目标

应用管理是面板的 Python 应用托管模块（2026-11-20 用户拍板，d0-clarification-app-mgmt-2026-11-20.md）：把「装运行时 → 建 venv → 装依赖 → 写 systemd 服务 → 建反代站点 → 看日志」六步手工链收拢为应用生命周期管理——创建应用（目录校验 → venv → 依赖安装 → 生成服务单元，异步任务 ⚠️A3）、运行管理（启停/自启/参数/日志）、对外暴露（建站联动 ⚠️A7）、删除（保守保全 ⚠️A5）。Python 运行环境本体由 env-mgmt 供给（v1.4 FR-09 第九环境 +python，⚠️A18），本模块经环境实况读契约消费依赖就绪度（python3/venv/pip 能力位），缺失分层如实拒绝并软引导（⚠️A2，不代装）。与既有模块分界：环境软件包层归 env-mgmt、通用单元层归 service-mgmt（双入口并存 ⚠️A12）、站点层归 site-mgmt、文件层归 file-manager。服务对象：admin 执行全部操作与应用日志查看（⚠️A8）；readonly 查看应用清单与任务状态输出（ADR-018）。**v1.7 一键部署线（v0.8.0 落码，v1.8 补登正文）**：内置应用模板目录、一键部署（compose 生成 + 自动建站 + 复用 MySQL 建库）、已部署应用启停 / 重启 / 日志 / 移除。**v1.8 一键部署增强（⚠️A15）**：本地自定义模板（用户 compose / 配置，保存校验 + 安全守卫）、已部署应用配置修改（同步）/ 升级（异步任务：拉取镜像 → 重生成编排 → 重建 → 回写部署镜像）/ 备份（异步任务：manifest + 编排 + 可选数据目录 + 可选数据库转储，每应用保留 5 份）、内置模板 8→16（不做远端商店）、操作任务跟踪（deploy_app_task，同应用在途互斥）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 应用全景（档案+实况+端口+站点提示+**健康结论，v1.3**）、创建/依赖安装/删除（异步任务+安全写入）、任务台账观测、服务操作（应用语义入口，双入口并存）、参数编辑（.env/启动参数）、应用日志（admin 专属）、建站联动、**应用健康检查（v1.3：HTTP 探活配置 + 后台周期探测 + 三态结论）**；**v1.7/v1.8 一键部署线（/app/deploy 子资源，⚠️A15）：应用模板目录（16 个内置模板 + 自定义模板并列）、一键部署（内置 / 自定义模板、占位符替换、自动建站、复用 MySQL 建库）、自定义模板管理（保存校验链 + 安全守卫；被引用不可删）、已部署应用管理（启停 / 重启 / 日志 / 移除）、配置修改（同步重建 + 域名变化同步站点）、升级（异步任务）、备份（异步任务，归档 app-backups/，无面板内还原）、操作任务跟踪（deploy_app_task；同应用在途互斥）** |
| 本模块不做（接口边界） | ① 容器路线应用部署——docker-mgmt（本轮容器侧仅排查零开发，D0 Q1；**v1.7 起一键部署线经 compose 模板另立**）；② Python 多版本——OUT（⚠️A11）；③ 应用市场 / 远端模板商店 / 模板导入导出与分享 / 跨服务器迁移——OUT（~~应用市场/代码上传——OUT（⚠️A1）~~ 本地内置 + 自定义模板自 v1.7/v1.8 纳入；远端商店 v1.8 明确不做）；④ 任务取消——OUT（⚠️A3；**v1.8：升级 / 备份任务取消亦不做**）；⑤ 运行环境代装——软引导 env-mgmt（⚠️A2）；⑥ 数据库代建——database-mgmt 既有能力；⑦ 域名/HTTPS/证书本体——site-mgmt/panel-core（本模块仅消费建站能力）；⑧ .env 内容密文托管——OUT-14（用户自有配置，文件为唯一事实源；**v1.8：自定义模板 compose 内容为用户自有配置，明文落库，审计不含全文**）；⑨ 认证/鉴权/审计本体——复用 account-auth；⑩ 页面外壳与导航——归 panel-core；⑪ 健康检查之外的处置与告警——OUT（v1.3）；**⑫（v1.8）已部署应用备份的面板内还原、升级回滚与升级前自动备份、备份纳入计划任务、文件级编辑与多容器拓扑编辑、高危形态模板（privileged / Docker socket / host 网络等——保存即拒绝）、模板内硬编码宿主机敏感路径——不做（OUT-15~21）** |
| 与存储的关系 | SQLite 单文件（与全模块同库）；app + app_task 双表（5.3）；实况（服务态/就绪度/端口监听）零台账实时探测投影；.env/unit 文件为外部事实源不入库；**v1.7：quick_deploy_app（迁移 035，v1.8 +image / memory_limit_mb / cpu_limit 三列迁移 043——已部署应用登记，不存任何密码）；v1.8：deploy_template（迁移 041，自定义模板）、deploy_app_task + deploy_app_backup（迁移 042，升级 / 备份任务与备份记录）三表；备份归档为面板数据目录 app-backups/ 文件系统事实不入库；内置模板目录 / 占位符白名单 / 安全守卫清单为编译期常量** |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | **实时探测投影**：app/list 每请求即时探测逐应用实况（服务运行态/自启态经 SysdGateway 单元查询、venv 存在性文件判定、Python 就绪度经 env-mgmt 读契约、依赖安装态 venv 内包查询、端口监听本机查询）与在途任务标记，无缓存层，响应带 generatedAt；探测失败字段 null 如实（不虚构运行态）；探测失败仅归条目级 null（非全局拒绝——与 env-mgmt D-01 通道级/条目级三态同哲学，本模块无通道级概念） | site-mgmt/env-mgmt D-01「投影真实性」同口径；systemd/文件系统/env-mgmt 实况/本机网络栈为事实源 |
| D-02 | **档案+任务双聚合落 SQLite**（domain-model v1.27）：app 单表（应用名唯一 UNIQUE 约束承载 I-02）+ app_task 单表（四态任务台账，与 env_install_task 同构）；实况投影零台账；.env/unit 文件为外部事实源（面板编辑器直读写不入库 OUT-14） | prd FR-01/FR-03/FR-06；创建/删除/依赖安装的执行事实与档案无法从外部完整推导必须面板自持 |
| D-03 | **创建前置校验链**（⚠️A1/A2/A4）：create 同步校验逐项如实——应用名格式（APP_001，`^[a-z0-9][a-z0-9-]{0,31}$`）→ 唯一性（APP_002，UNIQUE+预查）→ 目录存在（APP_003，EvalSymlinks 规范化+绝对路径约束，防逃逸沿 file-manager R-04 同构）→ 入口文件存在（APP_003）→ Python 就绪度（APP_004，data.missing 分层=[python\|venv\|pip]）→ 端口冲突（APP_005，本机监听查询）→ 同应用在途互斥（APP_006，新应用无历史任务故仅档案名冲突域）；校验全过 → INSERT app_task(pending) 同事务发起审计 → 返回 taskId | prd FR-03①/N2-1~4；服务端权威校验（R-14）不信任前端；软链解析防目录逃逸 |
| D-04 | **异步任务与同应用互斥**（⚠️A3）：create/deps/delete 同步校验 → INSERT app_task(status=pending) 与发起审计同事务 → 立即返回 taskId；worker goroutine（wg 编排，创建即触发）消费：running 落库 → 执行链 → 终态落库+终态审计；互斥=创建事务内判定同 app_id 存在 pending/running 即拒（APP_006，data.taskId；SQLite 单连接写串行保证原子）；服务操作（start/stop/restart/enable/disable）为瞬时命令不占任务通道（D-10）；**重启恢复**：启动扫描 running 任务标 failed（error=面板重启中断），不续跑（venv/pip 中断态不安全，沿 env-mgmt 同判）；任务取消不做（OUT-4） | prd FR-03②/FR-06/N2-9；与 env_install_task 互斥粒度差异：本模块按 app_id（多应用并存各自独立互斥） |
| D-05 | **创建执行链**（worker）：CreateVenv（`python3 -m venv .venv` 于应用目录，R-08 参数数组）→ 依赖安装（存在 requirements.txt 则 `.venv/bin/pip install -r requirements.txt`；无清单跳过该步如实记输出）→ 服务单元生成（D-06）→ 可选立即启动（create 请求 startNow 布尔，经 SysdGateway start）；任一步失败=任务 failed（error 含 data.reason，输出尾部定格）；**创建失败不残留半档案**——档案登记仅在任务 succeeded 终态同事务执行（I-C02；失败时已建 venv 保留〔重试/重建可复用，删除任务或勾选删目录时清理〕）；pip 安装超时 PY_OP_TIMEOUT=600s（沿 PKG_OP_TIMEOUT 同量级）单命令超时 | prd FR-03③；无 requirements.txt 为合法形态（⚠️A11 纯入口应用）；半档案不残留保证列表真实性 |
| D-06 | **服务单元生成与安全写入**（⚠️A4/A6）：单元名 `dougong-app-{name}.service`（命名前缀区分用户自建单元，service-mgmt 清单如实可见 ⚠️A12）；单元内容编译期模板渲染（User=运行用户候选默认面板运行用户/WorkingDirectory=应用目录/ExecStart=启动命令〔preset_fastapi=`.venv/bin/uvicorn {module}:{app} --host 127.0.0.1 --port {port}` 参数化模板；custom=用户自定义命令经 venv 内相对路径白名单校验 APP_012〕/EnvironmentFile={dir}/.env/Restart=on-failure）；写入经安全管线：备份原文件 → 原子写 → `systemd-analyze verify` 校验 → 失败回滚原字节（沿 site-mgmt R-06 四步同构）；单元落位 /etc/systemd/system/（编译期常量）；写入后 `systemctl daemon-reload`（参数数组） | prd FR-03③/FR-08③；⚠️A6 拍板；白名单校验=仅接受 `.venv/bin/` 前缀可执行相对路径+参数不含分号、竖线、&、$、反引号等 shell 元字符（含则 APP_012 拒绝） |
| D-07 | **删除执行链**（⚠️A5）：delete 请求携带 purgeDir 布尔（默认 false=保留代码目录）；强确认交互归前端（NModal 明示删除范围知情提示）；执行：stop（幂等，已停止无副作用）→ disable（自启撤除）→ 单元文件移除（备份保留回滚能力，移除后 daemon-reload）→ **purgeDir=true 时删应用目录**（含 .venv；rm 参数数组，目录路径过 D-03 同款规范化校验防逃逸；默认 false 绝不删代码）→ 档案删除；**关联站点不自动删除**（呈现提示归前端；本模块不持站点引用，无站点撤除动作——FR-10 说明）；执行链对「服务/单元已不存在」保守继续（跳过该步如实记输出，N2-10）；档案删除与终态同事务 | prd FR-05；绝不静默删代码（⚠️A5 底线）；purgeDir 为显式勾选载体 |
| D-08 | **实况探测与就绪度读契约**（⚠️A2）：Python 就绪度经 env-mgmt 环境实况读契约（进程内，单向）——`EnvReadySource.PythonReadiness() → {Installed bool, Version string, VenvSupport bool, PipAvailable bool}`（env-mgmt v1.8 登记：venv/pip 能力位，探测口径 python3 --version + venv 模块判定 + pip 可执行判定；契约扩展字段登记归 api-env-mgmt v1.4）；缺失分层呈现（missing 集合：python/venv/pip）；venv 存在性=应用目录 .venv/ 判定；依赖安装态=`.venv/bin/pip list` 计数（只读查询）；端口监听=本机监听表查询（复用 netlisten 类适配器资产口径） | prd FR-02/FR-11；pr d-app-mgmt 待对齐-3 落定：扩展字段=venvSupport/pipAvailable 布尔（本节为权威定义）；就绪度失败如实 null |
| D-09 | **参数编辑安全写回**（⚠️A6/A10）：GET /app/app/env 读 .env 现文件内容（行数组原样呈现——用户自有配置 admin 可见，OUT-14 不入库不加密；文件不存在=空数组如实）；POST /app/app/params 保存 .env 整文件替换（先读取现文件比对呈现差异提示归前端；服务端保存前重读做基线比对防覆盖外部修改——基线不一致返回 APP_012 data.reason=文件已变更请刷新，乐观锁语义）+ 启动参数变更触发单元文件更新（D-06 安全管线）；保存后提示重启生效（不自动重启，FR-07 执行）；行解析支持 KEY=VALUE/注释/#/export 前缀（解析呈现用，保存整文件替换）；审计 detail 不含参数值（⚠️A9） | prd FR-08/待对齐-7 落定：整文件替换+基线比对；.env 为用户自有配置零密钥语义（domain-model 启动方式值对象注记） |
| D-10 | **服务操作瞬时通道**（⚠️A12）：start/stop/restart/enable/disable 经 SysdGateway（复用 service-mgmt 适配器，单元名=档案 unit_name，R-14 请求仅 appId 不开放任意单元名）；等待终态语义与 service-mgmt 一致；与 service-mgmt 通用入口双入口并存同结果（同一 systemctl 通道）；操作对象限定本模块档案单元（APP_007 前置）；瞬时命令不占任务通道（与在途变更任务并发由 systemctl 语义兜底，prd 待对齐-6 落定）；**v1.6（W-05）：服务操作须检查 JobResult——`Succeeded=false` → APP_010，`data.reason` 取 systemd 的 Reason（如 `exit-code`、`timeout`）；等待超时（ErrJobTimeout）同码 APP_010，reason=「服务操作超时（90 秒内未完成）」；v0.6.x 实况丢弃 JobResult 只看 err（service/appmgmt/service.go L596–600），代码阶段修正** | prd FR-07；档案寻址防任意单元操作越界面；W-05：JobResult 检查与 env-mgmt D-09 同源修正 |
| D-11 | **应用日志**（⚠️A8）：GET /app/log/tail（**v1.6 订正**：原两段式 /app/log 改为三段式，前后端同版本发布、旧路径不留）经日志网关查询本应用单元日志尾部（`journalctl -u {unit} -n {lines} --no-pager` 参数数组）；档位 lines ∈ {200,500,1000}（沿容器日志先例）；**admin 专属**（⚠️A8：readonly 请求全局 RequirePerm（权限键见 3.3）拒绝 + 前端入口不渲染——沿 database-mgmt key 数据内容先例）；只读呈现不提供清理（日志轮转归系统 journald 机制）；LOG_QUERY_TIMEOUT=10s。**v1.5（用户裁决 1 口径同步）：应用单元日志同样仅管理员可经服务管理的服务日志接口查看**——service-mgmt `GET /services/unit/logs` 对 admin、readonly 开放，但 readonly 请求名称以 `dougong-app-` 开头（即本模块 APP_UNIT_PREFIX）的单元时被其服务层拒绝（复用 AUTH_008，不新增错误码；判定先于存在性校验；实时跟随的每次续取同样受限，api-service-mgmt.md v1.2 D-12）。即 ⚠️A8 的边界覆盖两个入口（本模块 GET /app/log/tail 与服务管理的 GET /services/unit/logs），不再存在经服务管理读到应用运行日志的路径；前缀同值由 service-mgmt 侧跨包测试锁定；本模块零逻辑变更（无新接口、无接口形状变更） | prd FR-09/待对齐-4 部分落定：档位/超时定稿；v1.5：⚠️A8 边界经 service-mgmt 闭合 |
| D-12 | **建站联动 OHS 消费**（⚠️A7）：POST /app/site/link 消费 site-mgmt 建站能力（进程内单向 OHS）——`SiteLinkGateway.CreateReverseProxySite(ctx, req) → {siteRef, err}`（reverse_proxy 类型站点，上游 127.0.0.1:{应用端口}，可选域名；经 site-mgmt 安全写入管线 R-06 落盘）；req `{appId, domain?}`；域名/HTTPS/证书本体归 site-mgmt/panel-core 既有能力；**本模块不持久化站点引用**（站点存在性经 site-mgmt 清单联动查询呈现——值快照口径，domain-model v1.27 关联领域对象零项）；失败透传 site-mgmt 错误语义（APP_011 data.reason）；重复建站（同名站点已存在）返回 site-mgmt 语义错误如实引导站点管理；契约签名与 api-site-mgmt.md §5.1 提供方登记为跨模块待同步项（归 site-mgmt 联动轮，本轮消费方定义）。**v1.4（site-mgmt v3.0 登记）**：①提供方已登记——api-site-mgmt.md v3.0 §5.1 记为 `sitesvc.CreateSite`（进程内 OHS，← app-mgmt S-61-04），与本模块消费方命名 `SiteLinkGateway.CreateReverseProxySite` 指同一调用（适配器 internal/service/appmgmt/site_link.go），原「跨模块待同步项」就此关闭；②建站产物自 site-mgmt v3.0 起带面板创建标记，属「面板创建」站点，用户可在网站管理页删除（1.5 节登记）；本模块零逻辑变更 | prd FR-10；⚠️A7 拍板；待对齐-2 落定：进程内 OHS 沿 db-tools ConfigApply 消费先例 |
| D-13 | **失败重试语义**（⚠️A3）：POST /app/task/retry 仅对 failed 且 action ∈ {deps_install, create} 的任务可重试——create 重试=重新执行依赖安装类步骤（venv 已存在则跳过创建步骤，幂等）；deps_install 重试=重新执行 pip 安装；delete 失败不可重试（保守——删除链中断态需人工核实，重新发起删除=新任务）；重试=复用原任务行（状态回 running，沿「重新发起=新任务」的例外显式声明：依赖安装类步骤天然幂等，原任务重试不产生台账膨胀） | prd FR-06/FR-04；与 env-mgmt「重新发起=新任务」的差异显式登记（依赖安装幂等性承载重试语义） |
| D-14 | 混合模式（MIXED）声明：全部对象实际为自管（无外部数据同步源；应用为用户自有代码面板不分发），不设 manage_mode 字段，权限管控按角色区分（ADR-018） | 分册 Step 2 默认混合模式；本模块无托管侧 |
| D-15 | **任务台账全量保留**：不建清理任务（低频操作量级小）；任务列表分页（默认 50 上限 100，沿 env_install_task 公共分页约定） | prd N1；沿 env-mgmt D-11 |
| D-19 | **健康检查配置随档案持久化，结论只存内存**（v1.3，C6，⚠️A14）：app 表增三列 `health_url`（NULL=未配置/关闭）、`health_interval_seconds`（10~3600，默认 30）、`health_expected_status`（100~599，默认 200）——配置是管理员显式保存的设置，必须持久化；健康结论（healthy / unhealthy / unknown + 原因 / 检查时刻 / 耗时）由后台探测循环写入进程内 map，**不落库**（每 10~3600 秒一次的探测结果写库是无谓的写放大；面板重启后从「未知」重新开始即可，如实且无害）；保存配置后**同步探测一次并随响应返回**（保存 ≤5s 内即见结论，无需额外「立即检查」接口）；关闭健康检查（url 置空）→ 停止探测、结论置 unknown | 配置与结论分离：配置是档案事实（需要跨重启保持），结论是瞬时探测（过期快照无价值）；同步首探测避免新增接口，也让「保存→看到结果」闭环（prd FR-13⑥） |
| D-20 | **后台探测循环**（v1.3）：HealthChecker 由 main 统一编排（wg + ctx 取消退出，G-06——与 monitoring Collector / audit Worker 同构），基础节拍 HEALTH_CHECK_TICK=10s（=最小检查间隔）；每拍读取已配置健康检查的应用清单，对「距上次检查 ≥ 该应用间隔」的应用发起探测；并发上限 HEALTH_PROBE_CONCURRENCY=8（超出排队到下一拍）；单次探测超时 HEALTH_CHECK_TIMEOUT=5s；探测结果覆盖写入内存 map，状态发生变化时记一条 Info 日志（不逐次刷日志）；**不自动重启、不告警、不改动应用**；应用删除（delete 任务终态）时清除其配置与结论；**不做连续失败阈值**——结论=最近一次探测（如实，prd OUT-6） | 单进程单探测器即可覆盖全部应用（量级 <20/机，prd N1）；无 DB 写、无常驻连接；「只检查不处置」是 D0 C6 的硬口径 |
| D-21 | **健康地址安全约束**（v1.3，防线一/R-09/SSRF）：`url` 必须满足——①绝对地址，scheme ∈ {http, https}；②主机 ∈ {127.0.0.1, localhost, [::1]}（仅本机环回；IPv6 环回写作 `[::1]`）；③端口可省略，给出时 1~65535；④路径与查询串为 ASCII 可见字符，不含空白、`#`、反引号、引号、尖括号、反斜杠；⑤不允许 userinfo（`user@host`）；⑥长度 ≤ HEALTH_URL_MAX_LEN=512。探测请求：GET，不跟随重定向（`CheckRedirect = ErrUseLastResponse`，3xx 以状态码本身参与比较）、不携带面板 Cookie / CSRF（独立 http.Client，无 CookieJar）、`User-Agent: dougong-panel-health`、响应体最多读取 HEALTH_BODY_READ_LIMIT=4096 字节后丢弃并关闭；**端口不限定为应用自身 listen_port**（允许探本机其他端口——如应用另开的管理端口；是否收紧见 prd 待对齐-8）。校验失败 → APP_017 data.reason + data.field | 健康检查由管理员配置、面板以 root 身份周期执行——若允许任意外部地址，等于给了一个持续的 SSRF 探针（云元数据 169.254.169.254、内网其他主机），且违反 R-09 零外呼；限环回 + 不跟随重定向 + 不带登录态三件套把探测面收敛到「应用自己的本机端点」；响应体丢弃避免把应用返回内容带入面板内存 |
| D-22 | **模板目录：内置 16 个 + 自定义模板并列（v1.8，⚠️A15，ADR-039 设计默认）**：`GET /app/deploy/templates`（两角色）响应 `{items: DeployTemplateItem[]}`，条目统一为 `{id, name, summary, description, category, image, containerPort, defaultHostPort, requiresDatabase, databaseEngine, source, composeContent?}`——**内置模板** `source=builtin`（v1.7 的 8 个在前 + v1.8 新增 8 个按表序在后，固定顺序、编译期常量、零外呼；无 composeContent——compose 由服务端按模板常量渲染；**新增 8 个的镜像标签为设计取值、实现期联网核对**；单数据路径模板，多数据路径模板首批不纳入——现渲染器把全部数据路径映射到同一目录）；**自定义模板** `source=custom`、`id=slug`、`composeContent` 为已保存的 compose 原文（≤64 KiB）、`summary` 取 description 首行派生（≤120 字符）、`image` 可为空串（空 = 未知，不参与「有新版本」判定）。`category ∈ {blog, cloud, code, knowledge, tools, custom}`（内置既有 4 值 + v1.8 `tools`；自定义模板可选任一值、缺省 `custom`）；query +`category?` 筛选（非法值 → AUTH_012 field=category）。内置模板不可编辑不可删除（模板管理接口对内置 id 拒绝 → QD_013 data.reason=builtin）；不做远端商店（R-09 零外呼） | PRD FR-14/FR-17、⚠️A15；自定义模板与内置模板并列在同一目录、同一下拉——用户视角只有「模板」；内置模板编译期常量（与 v1.7 同哲学，不落库）；分类扩 tools 覆盖新增工具类模板 |
| D-23 | **自定义模板保存校验链与安全守卫（v1.8）**：`POST /app/deploy/template-create`（admin+CSRF）req `{slug, name, description?, category?, containerPort, defaultHostPort, requiresDatabase, databaseEngine?, image?, composeContent}`；①**形态校验**：slug 匹配 `^[a-z0-9][a-z0-9-]{0,31}$`（不合 → AUTH_012 field=slug）且不与内置模板 id 及既有自定义模板重名（→ **QD_014** data.slug）；name 非空 ≤64；description ≤2000（缺省空串）；category ∈ 集合（缺省 custom）；containerPort / defaultHostPort 1~65535（AUTH_012 字段级）；requiresDatabase=true 时 databaseEngine ∈ {"mysql"}（缺省 "mysql"），false 时必须为空串；image 可空（非空时 `名称[:tag]` 格式校验 → AUTH_012 field=image）；composeContent 非空且 ≤ COMPOSE_CONTENT_MAX_BYTES=65536（超限 AUTH_012 field=composeContent）；②**保存校验链（顺序执行，失败即拒绝并说明是哪一步——统一 QD_013，data.reason 指明步骤）**：a. **语法**——`ComposeRunner.ConfigCheck(ctx, composeContent)`（`docker compose -f - config -q`，文本经标准输入传入零落盘；Docker 不可用 → QD_013 data.reason=docker_unavailable）；b. **占位符**——只允许 9 个白名单占位符 `{{PROJECT_NAME}}` `{{HOST_PORT}}` `{{INSTALL_DIR}}` `{{DB_HOST}}` `{{DB_PORT}}` `{{DB_NAME}}` `{{DB_USER}}` `{{DB_PASSWORD}}` `{{ADMIN_PASSWORD}}`，出现其它 `{{…}}` → QD_013 data.reason=placeholder（data.hits[] 列出非法占位符）；c. **安全守卫**——任一命中拒绝（data.reason=guard，data.hits[]={rule, line}）：`privileged: true`、挂载 Docker socket（`/var/run/docker.sock` / `/run/docker.sock`）、`pid: host`、`network_mode: host`、绑定挂载宿主机敏感路径（面板数据目录 / `/etc` / `/root` / `/boot` / `/proc` / `/sys` / `/dev` / `/run` 与 `/var/run`——含其子路径）；**拒绝清单为设计默认（用户 2026-12-21 已确认，ADR-039）**；③通过 → INSERT deploy_template + 审计 deploy_template_created（detail={slug, name}，**不含 compose 全文**）同事务；④**编辑** `template-update`：req 同 create 但 **slug 不可改**（作为寻址键；slug 不存在 → QD_001 data.kind=custom）；标识外字段可改、重新走完整校验链；被应用使用中的模板修改不影响已有应用（配置修改 / 升级的编排参数重写只认记录与编排文件，不重新套用模板文本——D-25/D-26）；⑤**删除** `template-delete` req `{slug}`：仍被已部署应用引用（quick_deploy_app.template_id = slug）→ **QD_015** data.apps[]（列出项目名，提示先移除）；否则删行 + 审计；内置模板 id 不可删（QD_013 data.reason=builtin）；⑥删除后 slug 释放（可重新创建）；⑦模板全文两角色可看（查看类） | PRD FR-17、BR-27/28/31、⚠️A15；校验链顺序=语法 → 占位符 → 守卫（先排除不可解析文本再谈语义）；`docker compose -f - config -q` 标准输入零落盘（不在面板数据目录产生临时文件，沿 R-08 参数数组纪律）；守卫清单堵住「一键部署变成本机提权」的入口；被引用不可删=quick_deploy_app.template_id 弱引用完整性 |
| D-24 | **一键部署消费自定义模板与占位符替换（v1.8，扩展 v1.7 deploy/create）**：req.templateId 可为内置 id 或自定义模板 slug（两集合均无 → QD_001）；**自定义模板**：取 composeContent → 按部署参数替换白名单占位符（`{{PROJECT_NAME}}`=project、`{{HOST_PORT}}`=hostPort、`{{INSTALL_DIR}}`=directory、`{{DB_HOST}}`=`host.docker.internal`、`{{DB_PORT}}`=实例端口、`{{DB_NAME}}` / `{{DB_USER}}` / `{{DB_PASSWORD}}`=本次建库结果、`{{ADMIN_PASSWORD}}`=随机管理员密码〔crypto/rand〕）→ 写入 `docker-compose.yml`（0600，首行 `# dougong-quick-deploy`、`# template=<id>`）→ 其余编排（建库 / ComposeRunner.Run(up) / 建站 / HTTPS 复用 / 登记 / 回滚）沿 v1.7；**requiresDatabase=false 的模板在部署时出现 DB 占位符 → QD_013 data.reason=placeholder（data.hits[]）**；`{{ADMIN_PASSWORD}}` 出现时响应 `credentials.admin={username:"admin", password}`（一次性，不落库、不进审计、不回显）；部署记录 `image` = 内置模板当前镜像 / 自定义模板 `image`（空串=未知）；**回滚口径沿 v1.7**（任一步失败尽力回滚本次新建资源，不写记录） | PRD FR-15 v1.7 增项、BR-27、⚠️A15；占位符替换是 v1.7 自定义模板部署的既有口径，本条写入主文并补「DB 占位符须模板声明需要数据库」的前置校验；凭据只进一次性响应与编排文件（0600），记录与审计零密码 |
| D-25 | **已部署应用配置修改（v1.8，`POST /app/deploy/update`，同步）**：req `{project, hostPort?, domain?, https?, memoryLimitMb?, cpuLimit?}`（至少一项）——**可改**：访问端口（hostPort）/ 域名 / HTTPS 开关 / 内存 / CPU 上限；**不可改**：模板、数据库凭据（库名 / 用户名）、安装目录（界面如实说明「改动这些等于重新部署」）。校验：记录存在（QD_007）→ 无在途任务（**QD_016** data.taskId）→ hostPort 1~65535（QD_003）、domain / https 形态（QD_011，https=true 需 domain 非空）、memoryLimitMb 64~1048576、cpuLimit 0.1~64（AUTH_012 字段级）→ 所改字段至少一项（否则 AUTH_012 field=values）。执行（同步）：**编排参数重写（不整体重渲染）**——读现有编排文件（校验首行 `# dougong-quick-deploy` 属本面板生成，否则 QD_018 data.reason=compose_marker_missing）→ 只改写与可改参数相关的行：端口映射行的宿主机侧 `"{hostPort}:{containerPort}"`、`mem_limit` / `cpus`（改为新值或删除/追加）→ 原子写回 → `ComposeRunner.Run(up)` 重建容器（数据卷保留；有一次短暂中断，提交前明示）→ **域名变化同步站点**（AutoSiteGateway 既有服务方法）：原无域名为现在有 → CreateSite（+ https 复用沿 v1.7：CertList → UpdateSite +443 ssl → CertDeploy，无可用证书 → warning https_no_certificate / 复用失败 warning https_attach_failed）；原域名改为新域名 → UpdateSite 改 serverNames（+ https 同口径）；域名清空 → DeleteSite（不存在视为已清理）→ 更新记录（updated_at；domain / https / host_port / memory_limit_mb / cpu_limit）→ 审计 quick_deploy_app_updated（detail={project, changed:[字段名]}，不含密码）。失败语义：**重建失败 → QD_018**（data.reason；编排文件已写入、记录保留，可重试）；**站点同步失败 → QD_010**（容器已重建、记录保留，提示到网站管理处理）；https=true 但无可用证书 → 不报错，warning 保持 HTTP | PRD FR-18、BR-29、⚠️A15；**编排参数重写而非整体重渲染**：数据库密码 / 管理员密码在部署时固化进编排文件、记录不存密码（不存任何密码底线），整体重渲染无法还原凭据占位符——只改写参数行即可达成「改端口 / 资源上限 / 升级镜像」的全部目标；由此配置修改不重新套用自定义模板文本（模板更新后要生效 = 移除后重新部署，与「使用中的模板修改不影响已有应用」一致）；与站点同步失败仍保留容器结果（不整体回滚）沿 v1.7 建站失败语义 |
| D-26 | **升级（v1.8，`POST /app/deploy/upgrade`，异步任务）**：①**「有新版本」判定（离线比对，不联网）**：`templateImage` = 模板当前镜像（内置模板编译期常量 / 自定义模板当前 `image` 字段；空串 → 未知）；`upgradeAvailable = templateImage ≠ "" ∧ templateImage ≠ 记录 image`（列表条目下发）；浮动标签（如 `:latest`）刷新不显示标记，由管理员主动发起；②**发起**（admin+CSRF）：req `{project}`；校验：记录存在（QD_007）→ 无在途任务（QD_016）→ 创建 deploy_app_task（action=upgrade，pending）+ 发起审计 quick_deploy_app_upgraded（detail={project, taskId, fromImage, toImage}，不含密码）同事务 → 立即返回 `{taskId, action:"upgrade"}`；**强确认归前端**（弹层写明：拉取镜像并重建容器、数据与数据库不受影响、短暂中断、建议先备份 + 「先去备份」入口——**升级前不自动备份**）；③**执行链（worker）**：`ComposeRunner.Pull(ctx, project)`（`docker compose pull`）→ 模板镜像非空且 ≠ 记录 image 时**改写编排文件的 image 行**（编排参数重写，D-25 同口径）→ `ComposeRunner.Run(up)` 重建 → 回写记录 `image` = 模板当前镜像（模板镜像为空串时记录 image 不变）→ 任务 succeeded；任一步失败 → 任务 failed：error_code=**QD_019**、reason ∈ {pull_failed, rebuild_failed, port_conflict, compose_unavailable, compose_marker_missing, timeout}（可读文案入 output_tail）；记录与编排保持可重试形态（重新发起 = 新任务）；数据卷与数据库不动；④**回滚不做**（OUT-16）；⑤任务进度与结果经 task-list / task-detail（D-28）呈现；不自动重试 | PRD FR-19、BR-29、⚠️A15；异步 + 同应用互斥（deploy_app_task 部分唯一索引 + 创建事务内判定）；「upgrade 失败保留可重试形态」与 env-mgmt 任务 failed 同构；不自动备份/不回滚=知情决策（强确认弹层给出「先去备份」入口）；镜像拉取为 daemon 侧外呼、用户主动发起（R-09 用户主动例外，与 docker-mgmt 镜像拉取同判） |
| D-27 | **备份（v1.8，`POST /app/deploy/backup`，异步任务）**：①**发起**（admin+CSRF）：req `{project, includeData?: boolean（默认 false）}`；校验：记录存在（QD_007）→ 无在途任务（QD_016）→ 备份根目录 `{面板数据目录}/app-backups/` 可写（不可写 → QD_020 data.reason=backup_root_unwritable，同步拒绝）→ 创建 deploy_app_task（action=backup，pending）+ INSERT deploy_app_backup（status=running，file_path=NULL）+ 发起审计 quick_deploy_app_backed_up（detail={project, taskId, includeData}）同事务 → 返回 `{taskId, backupId, action:"backup"}`；②**产物**：`app-backups/{project}/{project}-{yyyyMMdd-HHmmss}.tar.gz`（先写同目录 `.partial` 临时文件、成功后 rename；目录 0700、文件 0600）；归档内容：`manifest.json`（项目 / 模板 / 部署镜像 / 端口 / 域名 / 是否含数据与数据库 / 生成时间——**不含任何密码**）、`compose/docker-compose.yml`、可选 `data/`（安装目录内除编排文件外的全部内容）、可选 `database.sql`（需要数据库的应用经 **DumpStreamer.DumpStream(ctx, instanceID, database)** 取转储流边读边写入归档——数据库凭据只在 database-mgmt 内部使用，不进本域）；③**结果**：成功 → backup 记录 succeeded + file_path / size_bytes / has_data / has_database 回写 + 任务 succeeded；失败 → 删除 `.partial` 临时文件、backup 记录 failed（file_path=NULL）、任务 failed（error_code=**QD_020**，reason ∈ {write_failed, dump_failed, archive_failed, timeout}）；④**保留策略**：每个应用保留最近 BACKUP_KEEP=5 份**成功**备份，超量删除最旧归档与其记录（先删文件〔不存在视为已清理〕再删记录）；失败记录保留供排障、不占保留份数；⑤**清单** `GET /app/deploy/backups`（两角色）：query `{project?}`，data=`{items:[{id, project, taskId, fileName, sizeBytes, hasData, hasDatabase, status, createdBy, createdAt}], generatedAt}`（created_at 倒序；不含 file_path 绝对路径）；⑥**下载** `GET /app/deploy/backup-download`：query `{backupId}`——**仅管理员**（ADR-018；归档内含编排文件可能含库密码，属数据导出）；记录不存在 / 未成功 / 归档文件缺失 → **QD_017**；流式下载（Content-Disposition 附件名=归档文件名）；**不写审计**（与 prd 审计列一致；数据出口径审计如需另加列为待复核）；⑦**删除** `POST /app/deploy/backup-delete`（admin+CSRF）：req `{backupId}`；记录不存在 → QD_017；删除归档文件（不存在视为已清理）→ 删记录 → 审计 quick_deploy_app_backup_deleted（detail={project, backupId}）；⑧**面板内还原不做**（OUT-15）；⑨备份不纳入计划任务（OUT-19） | PRD FR-20、BR-30、⚠️A15；备份=面板自持的面板侧记录 + 文件系统归档（记录表存路径 / 大小 / 内容构成 / 任务来源）；数据库转储经既有 DumpStream 读契约（流式，不落中间文件）；归档先 `.partial` 再改名=不留半截压缩包；每应用 5 份成功备份=编译期常量（与 conf.backup / cert-backup 保留份数同哲学） |
| D-28 | **操作任务跟踪（v1.8，`GET /app/deploy/task-list` · `GET /app/deploy/task-detail`）**：①**task-list**（两角色）：query `{project?, action?(deploy_app_task_action), status?(app_task_status), page?, pageSize?(默认 50 上限 100)}`；**仅保留最近 100 条**（DEPLOY_TASK_KEEP=100：新任务创建后清理最旧的终态记录——超量时删除最旧已终态行；有在途任务时不删在途行）；data=`{items:[{id, project, action, status, requestedBy, createdAt, startedAt, finishedAt, errorCode, reason, durationMs}], total}`（created_at 倒序）；②**task-detail**（两角色）：query `{taskId}`（不存在 → **APP_008** TASK_NOT_FOUND 语义复用，data.kind="deploy"）；data=`{...list 项全字段, outputTail, backup?: {backupId, fileName, sizeBytes}}`（备份任务关联该任务的备份记录；升级任务无 backup）；③**互斥**：同一应用同时至多一个在途任务（升级 / 备份）——deploy_app_task 部分唯一索引 + 创建事务内判定 → **QD_016** data={taskId, action}；**在途期间启停 / 重启 / 移除 / 配置修改同样拒绝（QD_016）**；④**恢复**：面板重启时 running 与遗留 pending 一并置 failed（reason=「面板重启中断」，error_code 按 action 记 QD_019 / QD_020；输出尾部注记）；worker 不续跑（沿 env-mgmt 重启恢复同判）；⑤任务取消不做；失败任务可重新发起（新任务）；⑥两角色可看（ADR-018） | PRD FR-21、N2 #34、⚠️A15；deploy_app_task 与 app/app_task 分表（寻址维度 project、互斥粒度不同——app_task 按 app_id 管的是 Python/Node 项目，deploy_app_task 管已部署容器应用）；最近 100 条=任务详情抽屉的滚动窗口（保留量小，避免无界增长）；同应用单在途由部分唯一索引兜底（沿 backup_run idx 部分唯一先例） |
| D-29 | **列表条目扩展与互斥联动（v1.8，`GET /app/deploy/apps` 及既有 deploy 写接口）**：①`GET /app/deploy/apps` 条目 +`image`（记录部署镜像，空串=未知）、`templateImage`（模板当前镜像，空串=未知）、`upgradeAvailable:boolean`（D-26 ① 离线比对）、`runningTaskId: number|null`（该应用在途 deploy_app_task 的 id，用于禁用操作入口与展示进度）；②v1.7 既有写接口（`start` / `stop` / `restart` / `remove`）在存在在途任务时拒绝 **QD_016**（data.taskId）；`create` 无记录无在途；③`GET /app/deploy/templates` 响应 +`source` / `composeContent`（D-22）；④v1.7 既有 8 接口路径与请求形状零变化（additive 字段除外） | PRD FR-16 v1.7 增项 ①③；「有新版本」仅离线比对（模板常量 vs 记录镜像），不联网查询镜像仓库（R-09）；在途互斥让「操作入口禁用 + 服务端拒绝」双保险（前端禁用是 UX，服务端 QD_016 是权威） |
| D-30 | **跨模块契约扩展（v1.8）**：①**ComposeRunner（docker-mgmt 适配器，进程内共享）**+`Pull(ctx, project)`（`docker compose pull`）与 +`ConfigCheck(ctx, composeYAML) (ok bool, output string, err error)`（`docker compose -f - config -q`，标准输入零落盘）——**compose 动词 pull 不入 compose_action 枚举池**（沿 v1.7 stop 先例，池仅覆盖 docker-mgmt HTTP 动作；api-docker-mgmt.md 补登记）；②**database-mgmt**：`DumpStreamer.DumpStream(ctx, instanceID, database) (io.ReadCloser, error)` 消费（提供方登记 api-database-mgmt.md §4.10 / §5.1；消费方登记本模块 5.1；db_instance_id 弱引用为关联领域对象——domain-model v1.34 补登）；③**site-mgmt**：AutoSiteGateway 既有服务方法（CreateSite / UpdateSite / CertList / CertDeploy / DeleteSite，api-site-mgmt.md v3.5）用于配置修改的域名同步；④审计动作码 +7 入字典（api-account-auth.md v2.10） | PRD T1a、AA v2.4 附录B、⚠️A15；全部进程内、零新增对方 HTTP；ComposeRunner 为共享适配器资产（与 SysdGateway 同性质，非模块间调用）；DumpStream 流式读取避免把数据库转储整份放进内存 |
| D-31 | **审计与权限边界（v1.8）**：①readonly 可见：templates、apps、logs、backups、task-list、task-detail（ADR-018 全可看面）；admin 专属：template-create / template-update / template-delete、update、upgrade、backup、backup-delete、**backup-download**（备份下载仅管理员——归档内编排含库密码）；②**+7 审计动作码**（category=change）：`deploy_template_created` / `deploy_template_updated` / `deploy_template_deleted`（detail={slug, name}，不含 compose 全文）、`quick_deploy_app_updated`（detail={project, changed[]}）、`quick_deploy_app_upgraded`（detail={project, taskId, fromImage, toImage}）、`quick_deploy_app_backed_up`（detail={project, taskId, includeData}）、`quick_deploy_app_backup_deleted`（detail={project, backupId}）——detail 均不含密码；③备份下载不写审计（只读导出、管理员专属；数据出口径审计列为待复核）；④边界：不做远端商店、不做面板内还原、不做升级回滚与自动备份、不提供任务取消 | PRD 第三部分角色、R-03、⚠️A15；审计动作码 13 个新增码之一组（env 2 / site 4 / app 7，字典 199→212）；写操作 admin+CSRF 全覆盖 |
| D-32 | **数据层口径（v1.8，迁移 041~043）**：①**deploy_template**（迁移 041_deploy_template.sql，纯建新表）——slug UNIQUE、compose_content TEXT ≤64 KiB 明文落库、无外键；②**deploy_app_task**（迁移 042_deploy_app_task.sql）——action CHECK ∈ {upgrade, backup}、status CHECK 复用 app_task_status 取值域（pending→running→succeeded/failed 四态定义，同域不另立枚举）、error_code / reason 列、部分唯一索引 `idx_deploy_app_task_inflight ON deploy_app_task(project) WHERE status IN ('pending','running')` 承载同应用在途互斥；③**deploy_app_backup**（迁移 042 同文件）——status CHECK ∈ {running, succeeded, failed}（app_task_status 取值域复用）、file_path 可空（失败 / 进行中为 NULL）、部分唯一索引（file_path IS NOT NULL 时唯一）；task_id 弱引用无 FK；④**quick_deploy_app +image / +memory_limit_mb / +cpu_limit 三列**（迁移 043_quick_deploy_app_enhance.sql，ADD COLUMN 型：`image TEXT NOT NULL DEFAULT ''`（部署镜像快照，既有行空串=未知）、`memory_limit_mb INTEGER NOT NULL DEFAULT 0`（0=未设置）、`cpu_limit TEXT NOT NULL DEFAULT ''`（空串=未设置）——v1.7 deploy/create 已接受 memoryLimitMb / cpuLimit 但未落库，v1.8 配置修改需回写与回显，故一并补列）；⑤任务台账保留最近 100 条、备份每应用保留 5 份成功（D-28/D-27）；⑥全量 SQL 仅在 store 层（quickdeploy / 新 repo 包） | 迁移号接力：036~039 v0.8.1 B1、040 env-mgmt、041~043 app-mgmt（后续批次自 044 起）；ADD COLUMN 带默认值不重建表；部分唯一索引沿 backup_run / restore_run 先例；不存任何密码口径不变 |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| app（应用档案）、app_task（应用变更任务，四态状态机） | 启动方式（值对象，内嵌 app：start_mode+启动命令）；应用条目呈现（=档案+实况投影合并，无独立实体）；**健康检查配置（v1.3：内嵌 app 的三项设置 health_url / health_interval_seconds / health_expected_status）；健康结论（v1.3：后台探测循环的内存态结果，不持久化、零台账）** | 无（任务状态机为聚合根本体，与 backup_run/env_install_task 同构） | 无（不持久化站点引用——建站联动值快照口径；消费均进程内契约或软引导，domain-model v1.27） |
| **quick_deploy_app（v1.7 落码迁移 035，v1.8 补登主文；已部署应用登记）** | — | 无（容器运行态 / 有新版本为实况与离线比对投影） | **db_instance（v1.34 补登：db_instance_id 弱引用——一键部署建库联动；备份经 DumpStream 取转储）** |
| **deploy_template（v1.8 新增，自定义部署模板）** | —（内置模板 16 个为编译期目录不入库） | 无 | 无 |
| **deploy_app_task（v1.8 新增，已部署应用变更任务）** | —（与 quick_deploy_app 同域两个独立聚合；最近 100 条） | 无（deploy_app_task 即任务状态机本体，复用 app_task_status 取值域） | 无 |
| **deploy_app_backup（v1.8 新增，应用备份记录）** | —（按 project 归组；task_id 弱引用） | 无（status 为结果标注非状态机） | 无 |

无领域事件与 MQ（单机单体；审计为进程内 OHS 出站调用）。**v1.7/v1.8**：+4 聚合根（quick_deploy_app 补登、deploy_template、deploy_app_task、deploy_app_backup，domain-model v1.34）；deploy_app_task / deploy_app_backup 状态复用 `app_task_status` 取值域（同域不另立枚举：app_task_status 承载表 1→3）；新增关联领域对象 db_instance 一项（quick_deploy_app.db_instance_id 弱引用，v1.8 补登）；内置模板 16 个 / 占位符白名单 / 安全守卫清单为编译期常量不入库；备份归档为文件系统事实不入库。

**功能类型判定**（分册 Step 1）：聚合根 app/app_task 存在、由本模块管理且有写操作、状态为**数据生命周期**（档案存在性+四态任务状态机 ⚠️A3，非审批流转）→ **主数据类子形态**（与 env-mgmt「单据型聚合根+投影实体+工具类服务动作集合」混合形态同构，差异在双聚合根）；据此裁剪：第 2 章必填（双聚合根跨聚合编排）、4.2 按 app_task_status 状态机填写、第 5 章必填（有 DDL）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | 全部接口位于 Cookie 会话后（R-02，AuthRequired）；应用列表/任务两角色同等、全部变更与日志 admin 专属（RequirePerm（权限键见 3.3）+ AUTH_008 ⚠️A8）；写接口 CSRF（CsrfGuard）；审计写入 AuditService.Record（R-03，发起/终态/服务操作/参数/建站联动） |
| panel-core | 消费其 HTTP 骨架 | `/app` 路由组挂载；外壳与菜单归 panel-core（B 批增量登记菜单「应用管理」） |
| env-mgmt | OHS 消费（进程内读契约，单向） | Python 就绪度读契约 `EnvReadySource.PythonReadiness()`（D-08；venv/pip 能力位 v1.4 扩展，api-env-mgmt v1.8 登记）+ **Node 就绪度读契约 `EnvReadySource.NodeReadiness()`（v1.5 扩展：NodeAvailable/NpmAvailable/Pm2Available/NodeVersion，api-env-mgmt v1.8 §5.1 提供方登记；W-12 补齐）**；Python / Node 环境缺失软引导到环境管理安装页（无跨模块 API 硬依赖） |
| site-mgmt | OHS 消费（进程内，单向） | 建站联动 `SiteLinkGateway.CreateReverseProxySite`（D-12；reverse_proxy 站点，经安全写入管线 R-06）；提供方已登记于 api-site-mgmt.md v3.1 §5.1（提供方命名 `sitesvc.CreateSite`，与本行消费方命名指同一进程内调用——v1.4 关闭原「跨模块待同步项」） |
| **site-mgmt（站点来源与站点删除，v3.0 跨模块登记）** | **被依赖关系的生命周期延伸（app-mgmt 零逻辑变更）** | ①**来源**：建站联动生成的站点自 site-mgmt v3.0 起带面板创建标记（配置文件首行 `# dougong: site type=reverse_proxy`），在站点管理页归为「面板创建」（site_origin=panel）；本版本之前经建站联动生成的站点无标记，按面板建站命名规则 `dougong-{域名}.conf` 同样归为「面板创建」并标「旧版建站」。②**删除**：用户可在网站管理页删除它——POST /sites/site/delete（admin；删配置文件并重载 nginx，其证书部署一并解除；站点配置文件需只含该站点，否则 site-mgmt 以 SITE_017 引导先拆分）；**应用本身、服务与档案不受影响**，本模块不参与、不感知该动作。③**删除后的呈现**：app/list 的 `hasSite` 由站点清单实况推导（清单中存在上游含 `127.0.0.1:{listenPort}` 的站点即 true，只读值快照不持久化）——站点被删除（或被移出管理）后，下次 list 即为 false，应用列表站点列回到「仅本机可访问」、「建站」入口重新可用；面板不自动重建站点、不产生任何应用侧动作。④**边界**：app-mgmt 不提供「解除建站」动作（本模块不持站点引用，D-12），撤除站点一律在网站管理页进行；「移出管理」（POST /sites/site/unmanage）仅适用于存量导入站点，与本模块建站产物无关。依据 api-site-mgmt.md v3.0 D-24 / D-25 / D-26 与其 §1.5 登记 |
| service-mgmt | 共享适配层 | SysdGateway systemd 网关实现共享（进程内适配器，非模块间调用）；本模块服务操作限定档案单元；应用单元在其服务清单如实可见（双入口并存 ⚠️A12）；**v1.5（用户裁决 1）：应用单元的运行日志同样仅管理员可经其服务日志接口查看**——readonly 请求 `dougong-app-*` 单元被其服务层拒绝 AUTH_008（api-service-mgmt.md v1.2 D-12），与本模块 ⚠️A8 口径一致；单元命名前缀常量同值由其跨包测试锁定（本模块常量不变） |
| file-manager | 被消费（软引导） | 创建校验目录/入口缺失时呈现「经文件管理器放置代码」指引（PageSpec 层，无跨模块 API 硬依赖） |
| python3/pip、systemd、journald（本机系统组件） | 数据源与动作通道 | AppPyGateway/AppUnitWriter/LogGateway 承载（R-08 参数数组）；本机资源非外部业务系统对接，无 ACL 必要；pip 索引为第三方依赖源（用户主动 R-09 例外，与 ACME 同判） |
| **docker-mgmt（v1.7 起复用，v1.8 扩展）** | **共享适配层（ComposeRunner 进程内适配器共享）** | 已部署应用的启停 / 重启 / 移除 / 日志沿 v1.7 既有复用（Run / ListProjectFacts / Logs）；**v1.8 +`Pull(ctx, project)`（升级前 `docker compose pull`）与 +`ConfigCheck(ctx, composeYAML)`（自定义模板语法校验 `docker compose -f - config -q`，标准输入零落盘）**——进程内适配器共享（与 SysdGateway 同性质，非模块间调用）；**compose 动词 pull 不入 compose_action 枚举池**（沿 v1.7 stop 先例，池仅覆盖 docker-mgmt HTTP 动作；api-docker-mgmt.md 补登记）；Docker 镜像仓库为 daemon 侧外呼、用户主动发起（R-09 用户主动例外） |
| **database-mgmt（v1.7 起消费，v1.8 扩展）** | **OHS 消费（进程内，单向）** | v1.7 AppDatabaseProvisioner：实例校验 + CreateDatabase / CreateDBUser / GrantDBUser / DeleteDBUser / DeleteDatabase（api-app-mgmt 增量 v1.7 F 节；api-database-mgmt.md v2.9 登记）；**v1.8 +`DumpStreamer.DumpStream(ctx, instanceID, database) (io.ReadCloser, error)`——应用备份取该库转储流（边读边写入归档 `database.sql`）；连接用 database-mgmt 已存凭据建连，凭据值不进入本域**（提供方登记 api-database-mgmt.md §4.10 / §5.1；消费方登记本文 5.1）；**db_instance 为关联领域对象一项**（quick_deploy_app.db_instance_id 弱引用，domain-model v1.34 补登） |

## 2. 跨聚合根设计

### 2.1 聚合根关系图

```
app（应用档案）
  │ 1:N（按 app_id 归组；同域聚合引用非父子隶属——沿 backup_job/backup_run、db_tool/tool_deploy_task 先例）
  └── app_task（应用变更任务，四态状态机）
        └── 任务终态驱动 app 档案登记/删除（跨聚合同事务协作）
```

### 2.2 跨聚合根不变量

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-C01 | **任务终态与档案同事务**：create 任务 succeeded ↔ app 档案 INSERT 同事务（两半不可分——无档案的 succeeded 任务/无任务的档案均不出现）；delete 任务 succeeded ↔ app 档案 DELETE 同事务；deps_install 任务终态不改档案（依赖态为实况投影） | worker Finish 扩展（事务内档案操作，SQL #8/#9） |
| I-C02 | **创建失败不残留半档案**：create 任务 failed 时 app 表无该应用行（venv 等已建产物保留供重试/重建，目录清理归 delete 或用户手动） | D-05；档案登记仅在 succeeded 终态 |
| I-C03 | **互斥约束跨聚合生效**：同 app_id 至多一个 pending/running app_task（创建事务内判定 APP_006）；档案存在的应用才可发起 deps/delete（APP_007） | 创建事务内判定（SQLite 单写者串行） |
| I-C04 | **删除范围显式性**：delete 任务执行链中目录删除仅当请求 purgeDir=true（D-07）；档案删除与终态同事务（I-C01）——purge 失败不阻断档案撤除（目录残留如实记输出，用户可手动清理） | D-07 执行链 |

### 2.3 跨聚合根编排

创建/依赖安装/删除均经 TaskWorker 统一编排：同步校验（app 侧前置）→ INSERT app_task（pending，同事务发起审计）→ worker 异步执行链（running 落库 → 步骤执行 → 终态+档案协作+审计同事务）；服务操作/参数编辑/日志/建站联动不经任务通道（瞬时动作或同步动作，D-10/D-09/D-12）。

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/app/{resource}/{action}` 三段式；资源单数（app/task/service/log/site；**v1.7 +deploy**——`/app/deploy/*` 8 接口、**v1.8 再 +11** 共 19 个 deploy 动作，全部三段式 `/{domain}/{resource}/{action}`，不新增第二前缀）。**v1.6 订正**：原 `GET /app/log` 只有「域/资源」两段（M2 不合规，v1.0 生成时误记为三段式），改为 `GET /app/log/tail`（资源 log + 动作 tail）；订正后全模块三段式 |
| HTTP 方法 | 读=GET，写=POST（面板内部契约） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`（全项目同一契约） |
| 时间格式 | ISO-8601 UTC（公共约定） |
| 认证 | 复用 account-auth：HttpOnly Cookie `dg_session`（AuthRequired） |
| CSRF | 全部 POST 动作须带 `X-CSRF-Token` 头（R-02）；GET 豁免 |
| 中间件链 | AuthRequired → CsrfGuard（POST）→ RequirePerm（权限键见 3.3；按接口，3.3 矩阵）；就绪度/互斥/白名单校验为服务层编排（D-03/D-04），非中间件 |
| 用户类型标注 | 查看接口（app/list、task/list、task/detail；**健康结论随 app/list 下发——两角色可看，v1.3**；**v1.7 +deploy/templates、deploy/apps、deploy/logs**；**v1.8 +deploy/backups、deploy/task-list、deploy/task-detail**）：admin+readonly；全部写接口 + **env 读取与 log 读取**（admin 专属 ⚠️A8/.env 为参数面）+ **健康检查配置保存（v1.3）** + **v1.7 deploy/create·start·stop·restart·remove** + **v1.8 deploy/template-create·template-update·template-delete·update·upgrade·backup·backup-delete 与 deploy/backup-download**：admin |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 | 框架 | AuthRequired/CsrfGuard/RequirePerm；不得自建会话解析 |
| account-auth AuditService.Record | OHS | 操作审计（R-03）；任务创建/终态与审计同事务（SQLite 侧）；服务操作/参数/建站联动同事务 |
| env-mgmt EnvReadySource | OHS（进程内读契约） | Python 就绪度（D-08）；venv/pip 能力位 v1.4 扩展；不代装环境（软引导） |
| site-mgmt SiteLinkGateway | OHS（进程内，消费方定义本轮） | 建站联动（D-12）；经安全写入管线 R-06；契约提供方已登记（api-site-mgmt.md v3.1 §5.1：`sitesvc.CreateSite` ← app-mgmt S-61-04） |
| service-mgmt SysdGateway | 共享适配层 | 服务启停自启与状态查询（D-10）；不复制 systemd 通道实现 |
| AppPyGateway/AppUnitWriter/LogGateway 适配器 | 动作通道 | venv/pip/单元写入/日志查询（R-08 参数数组，D-05/D-06/D-11 超时）；命令失败归一任务 failed 语义/APP_010 |
| 本机应用 HTTP 端点（环回，HealthProbe，v1.3） | 探测目标 | 后台周期 GET 探测（D-20/D-21）：仅环回地址、不跟随重定向、不带 Cookie、响应体读取上限后丢弃；单次超时 5s；探测失败只影响健康结论，不产生错误流 |
| SQLite | 存储 | app+app_task 双表（5.3）；单连接写串行承载互斥原子性（D-04）；**v1.7 +quick_deploy_app（迁移 035）；v1.8 +deploy_template（041）+ deploy_app_task / deploy_app_backup（042）+ quick_deploy_app.image（043，D-32）** |
| panel-core | 框架 | 路由组挂载 `/app`；菜单登记「应用管理」 |
| **docker-mgmt ComposeRunner（v1.7 起复用，v1.8 扩展）** | **共享适配器（进程内）** | 已部署应用的 Run / ListProjectFacts / Logs（v1.7）；**v1.8 +Pull（`docker compose pull`）与 +ConfigCheck（`docker compose -f - config -q` 标准输入零落盘）**——进程内适配器共享（D-30）；compose 动词 pull 不入 compose_action 池（api-docker-mgmt.md 补登记）；R-08 参数数组 |
| **database-mgmt DumpStreamer（v1.8 新增消费）** | **OHS（进程内读）** | 应用备份取数据库转储流 `DumpStream(ctx, instanceID, database) (io.ReadCloser, error)`（D-27/D-30）；凭据值不进入本域；提供方登记 api-database-mgmt.md §4.10 / §5.1；流读取超时沿 PY_OP_TIMEOUT / 备份超时 BACKUP_TASK_TIMEOUT |
| **file-manager（v1.8 软引导）** | 软引导 | 备份归档目录 `{面板数据目录}/app-backups/` 由面板自管，不提供文件管理器入口（用户经下载接口取归档）；沿既有「代码放置指引」软引导口径 |

### 3.3 权限模型

角色：admin / readonly（panel_role）；无访客可达面。

**接口权限矩阵**：

| 接口 | admin | readonly | CSRF |
|------|-------|----------|------|
| GET /app/app/list | ✓ | ✓（ADR-018 全可看） | —（GET） |
| POST /app/app/create | ✓ | ✗（ADR-018 禁变更） | ✓ |
| POST /app/app/delete | ✓ | ✗（同上） | ✓ |
| GET /app/app/env | ✓ | ✗（参数面 admin 专属——参数编辑只读视角无入口） | —（GET） |
| POST /app/app/params | ✓ | ✗ | ✓ |
| POST /app/app/health | ✓ | ✗（ADR-018 禁变更；健康结论本身随 list 对两角色可见，v1.3） | ✓ |
| POST /app/app/deps | ✓ | ✗ | ✓ |
| GET /app/task/list | ✓ | ✓（ADR-018） | —（GET） |
| GET /app/task/detail | ✓ | ✓（ADR-018） | —（GET） |
| POST /app/task/retry | ✓ | ✗ | ✓ |
| POST /app/service/start / stop / restart | ✓ | ✗（ADR-018 禁变更） | ✓ |
| POST /app/service/enable / disable | ✓ | ✗（同上） | ✓ |
| GET /app/log/tail | ✓ | ✗（**日志 admin 专属 ⚠️A8**，沿 key 数据内容先例；v1.6 路径订正自两段式 /app/log） | —（GET） |
| POST /app/site/link | ✓ | ✗ | ✓ |
| GET /app/deploy/templates | ✓ | ✓（ADR-018；v1.7） | —（GET） |
| GET /app/deploy/apps | ✓ | ✓（同上；v1.7） | —（GET） |
| GET /app/deploy/logs | ✓ | ✓（同上；v1.7） | —（GET） |
| POST /app/deploy/create / start / stop / restart / remove | ✓ | ✗（ADR-018 禁变更；v1.7） | ✓ |
| POST /app/deploy/template-create / template-update / template-delete | ✓ | ✗（同上；v1.8） | ✓ |
| POST /app/deploy/update / upgrade / backup | ✓ | ✗（同上；v1.8） | ✓ |
| GET /app/deploy/backups | ✓ | ✓（ADR-018；v1.8） | —（GET） |
| POST /app/deploy/backup-delete | ✓ | ✗（同上；v1.8） | ✓ |
| GET /app/deploy/backup-download | ✓ | ✗（备份下载仅管理员——归档内编排含库密码；v1.8） | —（GET） |
| GET /app/deploy/task-list / task-detail | ✓ | ✓（ADR-018；v1.8） | —（GET） |

数据权限规则：无行级隔离——应用全景与任务台账两角色可见集完全一致（**含健康结论，v1.3**）；角色差异体现在写接口（**含健康检查配置保存**）与 env/log 两个 admin 专属读取面。readonly 越界由权限守卫拦截返回 AUTH_008（附边界原因）。

**权限键映射（v1.9 补登，对齐 account-auth v2.12 §D 与 B4 落码现况）**：全部 GET 读接口（app/list、task/list·detail、deploy/templates·apps·logs·backups·task-list·task-detail）→ `app.view`；全部 POST 写接口、GET /app/app/env、GET /app/log/tail 与 GET /app/deploy/backup-download → `app.manage`（内置 admin 持有、readonly 无，与上表 admin/readonly 列逐项一致；自定义角色按权限键判定）。**v1.5：应用单元的运行日志经服务管理入口（service-mgmt GET /services/unit/logs）同样仅 admin 可读**——readonly 请求 `dougong-app-*` 单元被 service-mgmt 拒绝 AUTH_008（用户裁决 1，api-service-mgmt.md v1.2 D-12）；应用单元的存在与运行状态在服务清单中对两角色仍同等可见（⚠️A12 不变）。**v1.7/v1.8：一键部署线两角色可看 templates / apps / logs / backups / task-list / task-detail（已部署应用日志两角色可看，ADR-018）；全部写动作与备份下载 admin 专属——readonly 越界 AUTH_008（D-31）**。

### 3.4 公共规范

**错误码**（APP_ 前缀 17 个〔APP_001~017；文首 12 个为 v1.0 计〕+ **QD_ 前缀 20 个（一键部署线：v1.7 QD_001~012 + v1.8 QD_013~020）**；鉴权/CSRF/越界复用 account-auth 码族）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| APP_001 | INVALID_APP_NAME | 参数错误 | 应用名非法（D-03 格式约束 `^[a-z0-9][a-z0-9-]{0,31}$`；R-14） |
| APP_002 | APP_NAME_TAKEN | 参数冲突 | 应用名已存在（I-02 唯一性；data.appId 指向既有档案） |
| APP_003 | APP_DIR_INVALID | 参数错误 | 代码目录或入口文件不存在（D-03；data.reason 区分 dir/entry；含目录逃逸拒绝语义） |
| APP_004 | ENV_MISSING | 拒绝 | Python 环境未就绪（D-08；data.missing=["python"\|"venv"\|"pip"] 分层；引导到环境管理） |
| APP_005 | PORT_OCCUPIED | 参数冲突 | 端口已被占用（D-03 端口冲突检测；data.port；不静默换端口） |
| APP_006 | TASK_IN_FLIGHT | 参数冲突 | 该应用已有任务进行中——同应用在途任务互斥（D-04，data.taskId 指向在途任务） |
| APP_007 | APP_NOT_FOUND | 拒绝 | 应用不存在（deps/delete/params/service/log/site/link 前置） |
| APP_008 | TASK_NOT_FOUND | 拒绝 | 任务不存在（台账实况） |
| APP_009 | VENV_MISSING | 拒绝 | 运行环境（venv）缺失——venv 不存在（deps 前置 D-05；data.reason=运行环境缺失请重建应用或修复目录） |
| APP_010 | UNIT_OP_FAILED | 操作失败 | systemd 服务操作失败（D-10）；data.reason（网关错误详情） |
| APP_011 | SITE_LINK_FAILED | 操作失败 | 建站联动失败（D-12）；data.reason（site-mgmt OHS 错误透传，如端口/命名冲突语义） |
| APP_012 | PARAMS_INVALID | 参数错误 | 参数校验失败（.env 基线不一致/行格式非法/自定义命令白名单不通过 D-06/D-09；data.reason 细分） |
| APP_013 | IMAGE_INVALID | 参数错误 | 容器化应用镜像引用格式非法（`名称[:tag]` 服务端格式校验，复用 DK_012 同规则；R-14） |
| APP_014~016 | （见文末「增量 v1.2」C 节） | — | START_MODE_RETIRED / NODE_ENV_INCOMPLETE / NODE_START_SPEC_INVALID（v1.2 宝塔式重组） |
| APP_017 | HEALTH_CONFIG_INVALID | 参数错误 | 健康检查配置不合法（v1.3，D-21/R-14）：健康地址非 http/https、主机非本机环回、含非法字符或过长、含 userinfo；检查间隔不在 10~3600；期望状态码不在 100~599；data.reason（哪一项不对）+ data.field（url / intervalSeconds / expectedStatus）；不落库 |
| QD_001~012 | （见文末「增量 v1.7」C 节） | — | 一键部署 12 码（v1.7）：TEMPLATE_NOT_FOUND / DEPLOY_DIR_INVALID / HOST_PORT_INVALID / DEPLOY_CONFLICT / COMPOSE_FAILED / COMPOSE_UNAVAILABLE / APP_NOT_FOUND（已部署应用）/ DATABASE_UNAVAILABLE / DATABASE_PROVISION_FAILED / SITE_LINK_FAILED / DOMAIN_INVALID / APP_REMOVE_FAILED |
| QD_013 | TEMPLATE_CONTENT_INVALID | 参数错误 | 自定义模板内容未通过保存校验（v1.8，D-23）：data.reason ∈ `syntax`（compose 语法校验失败，data.detail 检测输出首行）/ `docker_unavailable`（Docker 不可用，无法做语法校验）/ `placeholder`（出现白名单外 `{{…}}` 或未声明需要数据库却使用 DB 占位符，data.hits[]）/ `guard`（安全守卫命中，data.hits[]={rule, line}）/ `builtin`（内置模板不可编辑 / 删除） |
| QD_014 | TEMPLATE_ID_CONFLICT | 参数冲突 | 模板标识与内置模板 id 或既有自定义模板重名（v1.8，D-23）；data.slug；消息「该模板标识已被占用，请换一个」 |
| QD_015 | TEMPLATE_IN_USE | 拒绝 | 模板仍被已部署应用引用，不能删除（v1.8，D-23）；data.apps[]（引用该模板的项目名）；消息「以下应用正在使用该模板，请先移除后再删除模板」 |
| QD_016 | APP_TASK_IN_FLIGHT | 参数冲突 | 该应用已有在途任务（升级 / 备份），或任务在途期间不可执行该操作（启停 / 重启 / 移除 / 配置修改）（v1.8，D-25/D-26/D-28）；data={taskId, action} |
| QD_017 | BACKUP_NOT_FOUND | 拒绝 | 备份记录不存在，或备份未成功、归档文件已缺失（v1.8，D-27）；data.backupId |
| QD_018 | APP_UPDATE_FAILED | 操作失败 | 已部署应用配置修改后重建失败（v1.8，D-25）：编排文件已写入、记录保留，可重试；data.reason（compose 输出首行 / compose_marker_missing——编排文件非本面板生成） |
| QD_019 | APP_UPGRADE_FAILED | 操作失败 | 升级任务失败时写入 deploy_app_task.error_code 的分类码（v1.8，D-26；**异步任务终态分类，不作为同步响应错误码**）：reason ∈ pull_failed / rebuild_failed / port_conflict / compose_unavailable / compose_marker_missing / timeout |
| QD_020 | APP_BACKUP_FAILED | 操作失败 | 备份任务失败时写入 deploy_app_task.error_code 的分类码（v1.8，D-27；异步任务终态分类）；发起前备份根目录不可写时同步返回本码（data.reason=backup_root_unwritable）；reason ∈ write_failed / dump_failed / archive_failed / timeout |
| AUTH_001/002/003/008 | （复用） | — | 未登录/过期/CSRF 失败/readonly 越界（account-auth 归口） |
| AUTH_012 | （复用）VALIDATION | 参数错误 | 请求参数字段级校验失败（v1.8 登记：模板 slug / name / 分类 / 端口 / image / composeContent 超限、category 筛选非法、update 无所改字段、memoryLimitMb / cpuLimit 越界、task-list 筛选非法——data.fields[].field 指明字段；account-auth 码族） |

**枚举**（本模块 D2 定稿入池 3 项 + env_type 引用，本次引用）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| app_task_action | create \| deps_install \| delete | 任务动作（task/list·detail 响应） |
| app_task_status | pending \| running \| succeeded \| failed | 任务状态（task/list·detail 响应与筛选；D-04 四态机） |
| app_start_mode | preset_fastapi \| custom（v1.2 增 node_file \| npm_script，container 下线） | 启动方式（app/list 响应+create 请求+params 编辑；D-06） |
| app_health_status | healthy \| unhealthy \| unknown | 健康结论（**v1.3 新增入池**；app/list 响应 health.status：healthy=健康 / unhealthy=异常 / unknown=未知〔未配置或尚未检查〕；D-19/D-20） |
| deploy_app_status | running \| partial \| stopped \| missing \| unavailable | 已部署应用状态（v1.7 入池；deploy/apps 条目 status，实时合并 ComposeRunner.ListProjectFacts） |
| **deploy_template_source** | builtin \| custom | 模板来源（**v1.8 入池**；deploy/templates 条目 source——builtin=编译期目录内置模板 / custom=自定义模板表，D-22） |
| **deploy_app_task_action** | upgrade \| backup | 已部署应用变更任务动作（**v1.8 入池**；deploy_app_task.action 列 CHECK 与 task-list·detail 响应；D-26~D-28） |
| **app_task_status（注记扩展）** | pending \| running \| succeeded \| failed | 任务状态（v1.8：取值域与状态机定义由 app_task 与 deploy_app_task 共同承载、deploy_app_backup.status 复用其三值〔running / succeeded / failed〕——**承载表 1→3、零新状态机定义、不另立枚举**） |
| env_type | （引用，九值） | 就绪度呈现与 Python 环境引导（env-mgmt 定稿；本模块仅消费 python 项就绪度） |
| panel_role / audit_action / audit_result | （引用） | 权限与审计（account-auth 定稿） |

**业务常量**（审计细粒度动作码，非枚举池条目）：`app_task_started（创建任务，detail 含 appName/action）/ app_task_finished（终态，detail 含 action/status/error 摘要）/ app_service_started / app_service_stopped / app_service_restarted / app_service_enabled / app_service_disabled / app_params_updated（detail 不含参数值）/ app_site_linked（detail 含 appName/siteRef）/ app_health_updated（**v1.3**：健康检查配置保存或关闭，detail={enabled, intervalSeconds, expectedStatus}，**不含健康地址内容**）`（category 均为 change；object_type=`app_task`/`app`，object_id=taskId 或 appId）。**v1.7 一键部署 3 码（已落码）**：`quick_deploy_app_created / quick_deploy_app_operated / quick_deploy_app_removed`（object_type=`quick_deploy_app`，object_id=project；detail 不含密码；字典 177→180）。**v1.8 新增 7 码（category 均为 change）**：`deploy_template_created / deploy_template_updated / deploy_template_deleted`（object_type=`deploy_template`，object_id=slug，detail={slug, name}——**不含 compose 全文**）、`quick_deploy_app_updated`（object_type=`quick_deploy_app`，object_id=project，detail={project, changed[]}）、`quick_deploy_app_upgraded`（detail={project, taskId, fromImage, toImage}）、`quick_deploy_app_backed_up`（detail={project, taskId, includeData}）、`quick_deploy_app_backup_deleted`（detail={project, backupId}）——均不含密码；七码登记 api-account-auth.md §3.4 字典（v2.10）。

**业务常量**（操作参数与阈值，非枚举池条目）：

| 常量 | 值 | 说明 |
|------|-----|------|
| PY_OP_TIMEOUT | 600s | venv 创建/单次 pip 安装命令超时上限（D-05；超时任务终态 failed error=timeout） |
| TASK_OUTPUT_TAIL_LINES | 200 | 任务输出尾部采集行数（沿 env-mgmt D-08 同值；终态定格 output_tail） |
| TASK_LIST_PAGE_SIZE | 50 | 任务列表默认分页（上限 100，公共分页约定内取值） |
| APP_UNIT_PREFIX | dougong-app- | 服务单元命名前缀（D-06；单元名=dougong-app-{name}.service） |
| APP_UNIT_DIR | /etc/systemd/system | 服务单元落位目录（D-06 编译期常量） |
| LOG_TAIL_OPTIONS | 200,500,1000 | 日志尾部档位（D-11） |
| LOG_QUERY_TIMEOUT | 10s | 日志查询超时（D-11） |
| APP_NAME_PATTERN | ^[a-z0-9][a-z0-9-]{0,31}$ | 应用名格式约束（D-03/APP_001） |
| HEALTH_CHECK_TICK（v1.3） | 10s | 后台探测循环基础节拍（=最小检查间隔；D-20） |
| HEALTH_INTERVAL_DEFAULT / MIN / MAX（v1.3） | 30s / 10s / 3600s | 检查间隔缺省与取值域（D-19；越界 → APP_017 field=intervalSeconds） |
| HEALTH_EXPECTED_STATUS_DEFAULT（v1.3） | 200 | 期望状态码缺省（取值域 100~599；越界 → APP_017 field=expectedStatus） |
| HEALTH_CHECK_TIMEOUT（v1.3） | 5s | 单次探测超时（D-20；超时 → unhealthy，reason=连接超时） |
| HEALTH_PROBE_CONCURRENCY（v1.3） | 8 | 同时在途的探测数上限（D-20；超出排到下一拍） |
| HEALTH_URL_MAX_LEN（v1.3） | 512 | 健康地址长度上限（D-21） |
| HEALTH_BODY_READ_LIMIT（v1.3） | 4096 字节 | 探测响应体读取上限，读后丢弃（D-21） |
| HEALTH_URL_PATTERN（v1.3） | 规则见 D-21（scheme http/https；host ∈ 127.0.0.1 / localhost / [::1]；可选端口；ASCII 路径与查询串，禁空白 `#` 反引号 引号 尖括号 反斜杠；禁 userinfo） | 健康地址服务端校验（R-14；实现以 net/url 解析后逐项校验为主、正则为辅） |
| TEMPLATE_SLUG_PATTERN（v1.8） | `^[a-z0-9][a-z0-9-]{0,31}$` | 自定义模板标识白名单（D-23；首字符恒非 `-`；不合 → AUTH_012 field=slug） |
| COMPOSE_CONTENT_MAX_BYTES（v1.8） | 65536（64 KiB） | 自定义模板 compose 文本上限（D-23；超限 → AUTH_012 field=composeContent） |
| TEMPLATE_PLACEHOLDERS（v1.8） | {{PROJECT_NAME}} / {{HOST_PORT}} / {{INSTALL_DIR}} / {{DB_HOST}} / {{DB_PORT}} / {{DB_NAME}} / {{DB_USER}} / {{DB_PASSWORD}} / {{ADMIN_PASSWORD}}（9 个） | 占位符白名单（D-23/D-24；编译期常量；白名单外 `{{…}}` → QD_013 reason=placeholder） |
| TEMPLATE_GUARD_RULES（v1.8） | privileged / docker_socket / pid_host / network_mode_host / sensitive_mount；敏感路径前缀：面板数据目录、/etc、/root、/boot、/proc、/sys、/dev、/run、/var/run | 自定义模板安全守卫清单（D-23；**设计默认，用户 2026-12-21 已确认**；命中 → QD_013 reason=guard） |
| BUILTIN_TEMPLATES（v1.8） | 16 个（v1.7 8 个 + v1.8 8 个：uptime-kuma / vaultwarden / n8n / ghost / memos / syncthing / nocodb / freshrss；镜像标签实现期联网核对） | 内置模板编译期目录（D-22；见增量 v1.8 B 节表） |
| DEPLOY_TEMPLATE_CATEGORIES（v1.8） | blog / cloud / code / knowledge / tools / custom | 模板分类取值集合（D-22；编译期目录键不入池；tools 为 v1.8 新增） |
| DEPLOY_TASK_KEEP（v1.8） | 100 | deploy_app_task 台账保留条数（D-28；新任务创建后清理最旧终态行） |
| BACKUP_KEEP（v1.8） | 5 | 每个已部署应用保留的成功备份份数（D-27；超量删除最旧归档与记录） |
| BACKUP_DIR_NAME（v1.8） | app-backups | 备份根目录名（`{面板数据目录}/app-backups/{project}/`，目录 0700 / 文件 0600、归档命名 `{project}-{yyyyMMdd-HHmmss}.tar.gz`、`.partial` 临时文件成功后改名；D-27） |
| BACKUP_TASK_TIMEOUT（v1.8） | 3600s | 单次备份任务超时上限（D-27；超时 → failed reason=timeout、error_code=QD_020） |
| UPGRADE_TASK_TIMEOUT（v1.8） | 1800s | 单次升级任务超时上限（D-26；超时 → failed reason=timeout、error_code=QD_019） |
| DEPLOY_TASK_OUTPUT_TAIL_LINES（v1.8） | 200 | 升级 / 备份任务输出尾部采集行数（D-28；沿 TASK_OUTPUT_TAIL_LINES 同值） |

## 4. 聚合根与领域对象详细设计

### 4.1 app（聚合根，应用档案）

#### 4.1.1 领域模型

**表结构组合**：app 单表（5.3；实况投影零台账不落库 D-01；.env/unit 文件为外部事实源不入库）。

**字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识（appId） |
| name | TEXT | NOT NULL UNIQUE | 应用名（全局唯一 I-02；D-03 格式约束） |
| dir | TEXT | NOT NULL | 代码目录（绝对路径规范化，D-03 防逃逸） |
| entry | TEXT | NOT NULL | 入口文件（相对 dir） |
| start_mode | TEXT | NOT NULL CHECK(in preset_fastapi,custom) | app_start_mode（D-06） |
| start_spec | TEXT | NOT NULL DEFAULT '{}' | 启动方式值对象 JSON 序列化（D-06：preset 参数段/自定义命令；整列替换式更新） |
| listen_port | INTEGER | NOT NULL CHECK(1024..65535) | 监听端口（默认 127.0.0.1 绑定语义 ⚠️A4） |
| unit_name | TEXT | NOT NULL | 服务单元名（dougong-app-{name}.service，D-06） |
| created_by | TEXT | NOT NULL | 创建者用户名（admin） |
| created_at / updated_at | DATETIME | NOT NULL | 创建 / 更新时间 |
| health_url（v1.3） | TEXT | NULL | HTTP 健康检查地址（⚠️A14/D-21：仅本机环回 http/https 地址，长度 ≤512）；NULL=未配置/关闭健康检查（存量行与新建应用缺省 NULL） |
| health_interval_seconds（v1.3） | INTEGER | NOT NULL DEFAULT 30 CHECK (10~3600) | 检查间隔（秒；D-19） |
| health_expected_status（v1.3） | INTEGER | NOT NULL DEFAULT 200 CHECK (100~599) | 期望状态码（D-19） |

**不变量**（聚合内）：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | 档案-单元对应：unit_name 恒等于 APP_UNIT_PREFIX+name+.service（派生列一致性，命名前缀承载面板归属标识 ⚠️A12） | 写侧保证（D-06 渲染） |
| I-02 | 应用名全局唯一（UNIQUE 约束 + 创建预查 APP_002） | D-03 |
| I-03 | 档案仅随 create 任务 succeeded 登记、delete 任务 succeeded 撤除（I-C01/C02——无手工 INSERT/DELETE 通道） | 写侧编排 |
| I-04 | 参数引用外部事实源：.env/unit 文件内容不入库（OUT-14）；档案仅存引用（dir/entry/unit_name/start_spec） | 结构保证 |
| I-11 | 健康检查配置合法（v1.3）：health_url 为 NULL 或满足 D-21 安全约束；间隔与期望状态码恒在取值域内（DDL CHECK 兜底 + APP_017 前置校验）；配置只经 POST /app/app/health 变更并恒留审计（不含地址） | 写侧校验 + CHECK 约束 |
| I-12 | 只检查不处置（v1.3，D-20）：健康探测不触发任何服务操作、不写任务、不改档案；结论只存在于进程内存，面板重启即清空（首轮探测前为 unknown） | 结构保证（HealthChecker 无写路径，仅访问 HealthProbe 与内存 map） |

**领域服务**：AppCatalog（呈现编排：档案×实况投影合并）、AppProber（实况探测编排 D-01：SysdGateway 单元态+venv 判定+EnvReadySource+端口监听）、ParamEditor（D-09 安全写回编排）、ServiceOps（D-10 服务操作编排+审计）、SiteLinker（D-12 建站联动编排）、**HealthChecker（v1.3：后台探测循环 D-20——到期判定、并发受限探测、内存结论维护）、HealthConfigService（v1.3：配置校验 D-21 + 保存 + 同步首探测 + 审计）**。

#### 4.1.2 状态模型

面板侧无自有状态机（档案存在性+服务实况投影；prd-app-mgmt.md 第六部分辨析五项：服务运行态/档案存在性/依赖就绪度/建站状态均非状态机）；服务运行/自启状态为 systemd 实况投影；「任务 succeeded 但服务未启动」合法（创建时未勾选立即启动），如实分开呈现。

#### 4.1.3 接口设计（app 侧接口）

见 4.3 接口设计（跨聚合统一）；app 侧接口：app/list（读）、app/create·delete·deps（异步任务发起）、app/env·params（参数面）、service/*（服务操作）、log（日志）、site/link（建站联动）。

#### 4.1.4 领域事件与集成

无 MQ、无领域事件。app 侧仓储契约：`AppRepository { Create(tx)(I-C01), GetByID, GetByName, List, Delete(tx)(I-C01), UpdateStartSpec(tx) }`。网关契约见 4.4。

### 4.2 app_task（聚合根，应用变更任务）

#### 4.2.1 领域模型

**表结构组合**：app_task 单表（5.3；与 env_install_task 台账同构）。

**字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识（taskId） |
| app_id | INTEGER | NOT NULL | 目标应用（app 弱引用；create 场景档案未登记时=预分配 id 语义，见备注） |
| app_name | TEXT | NOT NULL | 应用名快照（列表/详情呈现；档案撤除后任务仍可读——沿 backup_job job_name 快照先例） |
| action | TEXT | NOT NULL CHECK(in create,deps_install,delete) | app_task_action |
| status | TEXT | NOT NULL DEFAULT 'pending' CHECK(in pending,running,succeeded,failed) | app_task_status（四态机 D-04） |
| purge_dir | INTEGER | NOT NULL DEFAULT 0 | 删除范围（D-07；0=保留代码目录/1=同时删除；仅 delete 任务语义） |
| output_tail | TEXT | NOT NULL DEFAULT '' | 输出尾部（终态定格，≤200 行） |
| error | TEXT | NULL | 失败原因（failed 终态；含 data.reason/timeout/面板重启中断） |
| requested_by | TEXT | NOT NULL | 发起者用户名（admin） |
| created_at / updated_at | DATETIME | NOT NULL | 发起时间 / 状态更新时间 |
| started_at / finished_at | DATETIME | NULL | 执行开始 / 终态时间 |

> 备注（app_id 语义）：create 任务的 app_id 在档案登记前不存在——取「任务先行、档案后置」形态：app_id 对 create 任务存 0（未登记），档案登记（I-C01 同事务）后按 name 关联呈现；deps/delete 任务的 app_id 为既有档案 ID。呈现层以 app_name 快照归组（app/list 在途标记按 name 匹配）。

**不变量**（聚合内）：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-05 | 同应用在途唯一：同 app_name（create 场景）/app_id（deps/delete 场景）至多一个 pending/running 任务 | 创建事务内判定（APP_006，data.taskId） |
| I-06 | 终态不可逆：succeeded/failed 不再迁移；**例外：failed 且 action ∈ {create,deps_install} 可经 retry 回 running（D-13 显式声明，重试复用原任务行）** | 写侧编排 |
| I-07 | 任务创建与发起审计同事务；终态落库+档案协作+终态审计同事务（I-C01） | D-04/D-05 |
| I-08 | 重启恢复：启动扫描 running 任务标 failed（error=面板重启中断），不续跑 | main 装配启动环节（D-04） |
| I-09 | 输出尾部上限：output_tail 恒为最近 ≤TASK_OUTPUT_TAIL_LINES 行 | 采集侧保证 |
| I-10 | 删除范围显式：purge_dir 仅 delete 任务携带且默认 0（D-07/I-C04） | 写侧保证 |

#### 4.2.2 状态模型

app_task_status 四态状态机（⚠️A3）：

| 当前状态 | 目标状态 | 触发 | 接口 |
|---------|---------|------|------|
| pending | running | worker 取出任务开始执行 | create/deps/delete 创建后异步 |
| running | succeeded | 执行链全部成功 | worker 终态回写（+档案协作 I-C01） |
| running | failed | 步骤失败/超时（PY_OP_TIMEOUT） | worker 终态回写（error+输出定格） |
| running | failed | 面板重启恢复 | 启动扫描（I-08，error=面板重启中断） |
| failed | running | retry（仅 create/deps_install，D-13） | POST /app/task/retry |

无审批/驳回环节；状态变迁历史经任务台账本体+审计（started/finished 两段）。

#### 4.2.3 接口设计（task 侧接口）

见 4.3（task/list、task/detail、task/retry）。

#### 4.2.4 领域事件与集成

无 MQ。app_task 侧仓储契约：`AppTaskRepository { Create(tx), GetByID, List(筛选+分页), UpdateStatus(tx), AppendOutputTail, Finish(tx)(status/error+档案协作 I-C01 同事务), FailRunningAll(tx)(重启恢复), Retry(tx)(failed→running，D-13), InFlightByApp(name/id) }`。

### 4.3 接口设计（跨聚合统一）

**接口清单**（17 接口：GET 5 / POST 12；v1.3 +POST /app/app/health）：

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /app/app/list | GET | admin+readonly | 应用全景（档案+实况+在途标记+站点提示，D-01） |
| /app/app/create | POST | admin | 创建应用（前置校验链 D-03 → 异步任务 D-04/D-05） |
| /app/app/delete | POST | admin | 删除应用（purgeDir 范围 D-07 → 异步任务） |
| /app/app/env | GET | admin | .env 内容读取（D-09；admin 专属） |
| /app/app/params | POST | admin | 参数保存（.env+启动参数，安全写回 D-09） |
| /app/app/health | POST | admin | 保存健康检查配置并同步探测一次；置空地址=关闭（v1.3，D-19~D-21） |
| /app/app/deps | POST | admin | 依赖重装（venv 前置 → 异步任务） |
| /app/task/list | GET | admin+readonly | 任务台账（action/status 筛选+按应用筛选，分页） |
| /app/task/detail | GET | admin+readonly | 单任务详情（输出尾部排障） |
| /app/task/retry | POST | admin | 失败任务重试（D-13：仅 create/deps_install） |
| /app/service/{start,stop,restart,enable,disable} | POST | admin | 服务操作（瞬时通道 D-10，5 接口） |
| /app/log/tail | GET | admin | 应用日志尾部（D-11；admin 专属 ⚠️A8；v1.6 订正自两段式 /app/log，旧路径不留） |
| /app/site/link | POST | admin | 建站联动（消费 site-mgmt OHS D-12） |

> **v1.7**：一键部署线 `/app/deploy/*` 8 接口（templates / apps / logs / create / start / stop / restart / remove）作用于 quick_deploy_app 与已部署应用投影，详情见文末「增量 v1.7」A~G 节；模块接口全集 17→25（GET 5→8 / POST 12→17）。
>
> **v1.8**：一键部署增强 11 接口（template-create / template-update / template-delete / update / upgrade / backup / backups / backup-delete / backup-download / task-list / task-detail）作用于 deploy_template / deploy_app_task / deploy_app_backup 与 quick_deploy_app，详情见文末「增量 v1.8」A~G 节；模块接口全集 25→36（GET 8→12 / POST 17→24）。

**接口详情**（全部写接口隐含 CSRF 与 AUTH_008 角色边界；create/delete/deps 隐含互斥 APP_006、档案前置 APP_007，不再逐条重复）：

- **GET /app/app/list**：无参。处理：AppRepository.List 全量 → AppProber 逐应用探测（服务运行/自启经 SysdGateway 单元态〔unit_name=档案映射〕；venv 存在性文件判定；Python 就绪度经 EnvReadySource〔D-08，模块级一次探测全应用共享——就绪度为环境事实非应用事实〕；依赖安装态 venv 内包查询；端口监听本机查询）→ 在途任务标记（I-05 按 name/id 归组查询 pending/running）→ 站点提示（经 site-mgmt 站点清单联动查询按端口/命名匹配呈现，只读值快照）。响应 data=`{pythonReadiness: {installed: boolean, version: string|null, venvSupport: boolean, pipAvailable: boolean}, items:[{id, name, dir, entry, startMode: app_start_mode, listenPort, serviceRunning: boolean|null, serviceEnabled: boolean|null, venvExists: boolean, depsInstalled: boolean|null, portListening: boolean|null, runningTaskId: number|null, hasSite: boolean|null, health: HealthView}], generatedAt}`（探测失败字段 null 如实不虚构）。**v1.3：条目增 `health`（HealthView，结构见下）——两角色可见；`health.status` 为后台探测循环的内存结论（未配置或尚无结论 = unknown），不触发任何实时探测（list 请求不等待 HTTP 探测，D-19）。**v1.4 呈现口径（site-mgmt v3.0 登记）**：`hasSite` 为站点清单实况的值快照——站点在网站管理页被删除（或被移出管理）后，下次 list 即为 false，界面回到「仅本机可访问」且「建站」入口恢复；不自动重建、不产生应用侧动作；清单读取失败仍为 null（不虚构）。**审计：—（查看类）。
- **POST /app/app/create**：req `{name, startMode: app_start_mode, listenPort, startNow?: boolean, ...形态分支字段}`——**v1.1 双形态（⚠️A13）**：venv 形态（startMode=preset_fastapi|custom）字段不变 `{dir, entry, startSpec}`；**〔v1.2 起下线，以下为历史记录〕container 形态（startMode=container）**：`{image, ports?: [{host, container, protocol?}], env?: [{key, value}], mounts?: [{source, target}], restartPolicy?: "no"|"always"|"unless-stopped"|"on-failure"}`——镜像必填（格式校验 APP_013，复用 DK_012 规则）；无 dir/entry/Python 就绪度校验；服务端生成单应用 compose.yml（含 dougong-app 归属标签 ⚠️A13）→ 经 docker-mgmt Compose 项目创建通道（api-docker-mgmt.md v1.1 D-11，消费方定义）落盘并自动 up -d → app 档案持 compose 项目名引用（unit_name 为空；venv 探测/端口监听实况口径分支）。**v1.2 起 startMode=container 请求被拒绝（APP_014），容器化部署归容器管理「应用」页签（ADR-033）。** 校验链（D-03 顺序）：APP_001 → APP_002 → APP_003（dir 规范化+entry 存在）→ APP_004（data.missing 分层）→ APP_005 → 白名单校验（custom 时 APP_012）。执行：INSERT app_task（action=create，app_name=name，app_id=0，pending）+发起审计同事务 → worker（D-05：CreateVenv→pip install〔有 requirements.txt〕→单元生成〔D-06 安全管线〕→startNow 时 start→succeeded+档案 INSERT 同事务〔I-C01/C02〕）。响应 data=`{taskId}`。审计：app_task_started + app_task_finished。
- **POST /app/app/delete**：req `{appId, purgeDir?: boolean=false}`。校验：APP_007。执行：INSERT app_task（action=delete，purge_dir=请求值）+审计 → worker（D-07：stop→disable→单元移除+daemon-reload→〔purgeDir〕目录删除→succeeded+档案 DELETE 同事务〔I-C01/C04〕）。响应 data=`{taskId}`。审计：app_task_started + app_task_finished（detail 含删除范围）。
- **GET /app/app/env**：query `{appId}`。校验：APP_007。处理：读 {dir}/.env（不存在=空数组如实；行原样呈现，KEY=VALUE 解析仅供前端表单渲染）。响应 data=`{appId, lines: string[], updatedAt: string|null}`。审计：—（查看类，参数面 admin 专属）。
- **POST /app/app/params**：req `{appId, envLines?: string[], startSpec?: 同 create（可选，仅变更段提交）, baseMtime?: string}`。校验：APP_007；基线比对（D-09：.env 现 mtime 与 baseMtime 不一致 → APP_012 data.reason=「文件已被外部修改，请刷新后重试」）；行格式/白名单（APP_012）。执行：.env 整文件原子写（备份原文件失败还原）+ startSpec 变更时单元更新（D-06 安全管线）→ 同事务审计。响应 data=`{appId, needRestart: true}`（前端呈现「需重启应用生效」提示，不自动重启）。审计：app_params_updated（change，detail 不含参数值）。
- **POST /app/app/health**（v1.3，C6，D-19~D-21）：req `{appId, url: string|null, intervalSeconds?: number, expectedStatus?: number}`。校验：APP_007（应用存在）→ `url` 为 null 或空串=关闭健康检查（跳过格式校验）；非空须满足 D-21 安全约束，否则 APP_017 data={reason, field:"url"} → `intervalSeconds` 省略=沿用现值（首次配置取 HEALTH_INTERVAL_DEFAULT），给出时须 10~3600，否则 APP_017 field=intervalSeconds → `expectedStatus` 省略=沿用现值（首次取 200），给出时须 100~599，否则 APP_017 field=expectedStatus。执行：UPDATE app 三列（与审计同事务，app_health_updated detail={enabled, intervalSeconds, expectedStatus}）→ url 非空时**同步探测一次**（≤HEALTH_CHECK_TIMEOUT）并把结论写入内存 map；url 置空时清除该应用结论（置 unknown）并使后台循环不再探测。响应 data=`{appId, health: HealthView}`——保存成功即 code=0；探测结论如实体现在 health.status（探测为「异常」不使保存失败）。幂等语义：覆盖式保存，重复提交同一配置结果一致；关闭后再次配置即为重新开启。审计：app_health_updated（change，不含地址内容）。
  - **HealthView**（v1.3 新增结构，app/list 条目与 health 保存响应共用）：`{enabled: boolean, url: string|null, intervalSeconds: number, expectedStatus: number, status: app_health_status, checkedAt: string|null, detail: string|null, latencyMs: number|null}`——enabled=配置了健康地址；url=配置值（关闭时 null，两角色均可见——仅本机环回地址，无敏感信息）；intervalSeconds/expectedStatus=存储值（关闭时仍回存储值供再次开启时预填）；status=最近一次探测结论（healthy / unhealthy / unknown）；checkedAt=最近检查时刻（RFC3339 UTC，无则 null）；detail=异常原因（仅 unhealthy 时非空，如「返回 503」「连接被拒绝」「连接超时」）；latencyMs=最近一次收到响应的耗时（请求失败为 null）。
- **POST /app/app/deps**：req `{appId}`。校验：APP_007；venv 存在（APP_009）；requirements.txt 存在（缺失如实拒绝 data.reason=「应用无 requirements.txt，无需安装依赖」——不虚构任务）。执行：INSERT app_task（action=deps_install）+审计 → worker（pip install → succeeded；不重启服务提示归前端 D-09）。响应 data=`{taskId}`。审计：app_task_started + app_task_finished。
- **GET /app/task/list**：query `{appId?(按应用筛选), action?(app_task_action), status?(app_task_status), page?, pageSize?(默认 50 上限 100)}`。响应 data=`{items:[{id, appId, appName, action, status, purgeDir, requestedBy, createdAt, startedAt?, finishedAt?, error?, retryable: boolean}], total}`（created_at 倒序；retryable=failed 且 action∈{create,deps_install}——D-13 前端按钮态数据源）。审计：—（查看类）。
- **GET /app/task/detail**：query `{taskId}`。校验：APP_008。响应 data=`{...list 项全字段, outputTail}`。审计：—（查看类）。
- **POST /app/task/retry**：req `{taskId}`。校验：APP_008；retryable 判定（D-13：failed 且 action∈{create,deps_install}，否则 APP_008 data.reason=该任务不可重试）；互斥复查（I-05——重试时若同应用已有新在途任务如实拒绝 APP_006）。执行：状态回 running（Retry tx）→ worker 重新执行（create 重试=venv 已存在跳过创建步骤，幂等）。响应 data=`{taskId}`。审计：app_task_started（detail 含 retry 语义）+ app_task_finished。
- **POST /app/service/{start|stop|restart|enable|disable}**：req `{appId}`。校验：APP_007。执行：SysdGateway 按档案 unit_name 操作（D-10，等待终态语义同 service-mgmt）→ 同事务审计。响应 data=`{appId, unit: unitName, result: "ok"|失败 APP_010 data.reason}`。审计：app_service_started/stopped/restarted/enabled/disabled（change，detail={appId, unit}）。
- **GET /app/log/tail**（v1.6 订正：原 `GET /app/log` 两段式，旧路径不留——请求、响应形状不变）：query `{appId, lines?(200|500|1000, 默认 200)}`。校验：APP_007；lines ∈ LOG_TAIL_OPTIONS（R-14）。处理：LogGateway journalctl 查询（D-11，LOG_QUERY_TIMEOUT）。响应 data=`{appId, unit: unitName, lines: 档位, content: string}`。审计：—（查看类；admin 专属 ⚠️A8）。
- **POST /app/site/link**：req `{appId, domain?: string}`。校验：APP_007；域名格式（携带时 RFC 1123 校验，沿 panel-core bindDomain 规则语义）。执行：SiteLinkGateway.CreateReverseProxySite（D-12：reverse_proxy 站点，上游 127.0.0.1:{listen_port}；经 site-mgmt R-06 管线）→ 同事务审计。响应 data=`{appId, siteRef: {file, index, serverName, scheme, port}}`（值快照呈现，不落库）。失败：APP_011 data.reason（site-mgmt 错误透传）。审计：app_site_linked（change，detail 含 appName/siteRef）。**v1.4（site-mgmt v3.0 登记）**：建站产物为「面板创建」站点，用户可在网站管理页删除；删除后 `hasSite=false`、「建站」入口恢复，可再次发起建站（重复建站的冲突语义不变——同名站点仍在时仍由 site-mgmt 语义拒绝并引导站点管理）；本接口零变更。

**跨接口复用规则**：实况探测统一 AppProber（list/create 前置/呈现共用；Python 就绪度模块级一次探测共享）；任务执行统一 TaskWorker（create/deps/delete 共用链骨架，步骤编排差异内聚）；服务操作统一 ServiceOps；参数写回统一 ParamEditor（D-06 安全管线复用）；审计统一 AuditService.Record（同事务）。

**幂等语义**：create 重复提交经 I-02/I-05 拒绝（APP_002/APP_006 如实）；delete/deps 在途互斥拒绝（APP_006）；服务操作对已处目标态幂等（systemd 语义）；retry 幂等由互斥复查承载（I-05）；params 基线比对防覆盖（D-09 乐观锁语义）；task/detail 重复读无副作用。防重复提交为前端在途态（P3 过程数据）。

### 4.4 领域事件与集成

无 MQ、无领域事件。本机资源侧网关契约（进程内适配层，非 SQL）：

```
AppPyGateway {
  CreateVenv(ctx, dir, timeout) (outputTail string, err)   // python3 -m venv .venv（D-05，R-08 参数数组）
  PipInstall(ctx, dir, timeout) (outputTail string, err)   // .venv/bin/pip install -r requirements.txt（D-05）
  VenvExists(dir) bool                                      // .venv/ 目录判定（D-08）
  DepsProbe(dir) (count int, err)                           // .venv/bin/pip list 只读计数（D-01；探测失败=错误如实）
  RemoveDir(ctx, dir) (outputTail string, err)              // 目录删除（D-07 purgeDir=true；路径过规范化校验）
}
AppUnitWriter {
  WriteUnit(unitName, content) (rollback func(), err)       // 安全写入管线（D-06：备份→原子写→systemd-analyze verify→失败回滚）
  RemoveUnit(unitName) (rollback func(), err)               // 单元移除（D-07；备份保留）
  DaemonReload(ctx) err                                     // systemctl daemon-reload（参数数组）
  VerifyUnit(unitPath) err                                  // systemd-analyze verify（参数数组）
}
LogGateway {
  Tail(unitName string, lines int, timeout) (content string, err)  // journalctl -u {unit} -n {lines} --no-pager（D-11）
}
HealthProbe（v1.3，adapter/appx 承载；接口定义在消费方 service/appmgmt）{
  Probe(ctx, url string, expectedStatus int, timeout) appx.HealthResult
    // 单返回值（代码对齐订正 2026-12-01，A-APP7：原写 (HealthResult, err) 双返回——Err 已在
    // HealthResult 内承载，双返回会令同一失败有两种表达；契约语义不变，接口随消费者）
    // GET url（已过 D-21 校验）；独立 http.Client：无 CookieJar、CheckRedirect=ErrUseLastResponse、
    // User-Agent: dougong-panel-health；响应体最多读 HEALTH_BODY_READ_LIMIT 后丢弃；ctx 超时
  HealthResult { StatusCode int; LatencyMs int64; Err error }   // Err≠nil = 请求失败（连接拒绝/超时/TLS），原因转可读 detail 归 service
}
约束：url 仅接受环回主机（调用方 HealthConfigService 校验后才传入）；Probe 无副作用、不重试、不写任何状态
SiteLinkGateway（site-mgmt OHS 消费契约，本轮消费方定义，D-12）{
  CreateReverseProxySite(ctx, req {name, port, domain?}) (siteRef SiteRef, err)
}
EnvReadySource（env-mgmt 读契约消费，D-08；权威定义见 api-env-mgmt.md v1.8 §5.1）{
  PythonReadiness() (PythonReadiness {Installed bool, Version string|null, VenvSupport bool, PipAvailable bool}, err)
  NodeReadiness() (NodeReadiness {NodeAvailable bool, NpmAvailable bool, Pm2Available bool, NodeVersion string|null}, err)  // v1.5 扩展（W-12 补齐主文登记）
}
PanelUsageSource（进程内读契约提供，2026-12-09 跨模块登记〔不升版本〕；env-mgmt 消费——api-env-mgmt.md v1.9 D-30 PanelUsageGateway 的提供方）{
  HasNodeProjects(ctx) (bool, error)  // 应用档案中 runtime=node 的条目数 ≥1；纯读档案、不探测进程状态
}
// ---- v1.7/v1.8 一键部署线适配器契约（进程内适配层；D-30；接口定义在消费方 service/appmgmt/quickdeploy，main 装配注入）----
ComposeRunner（复用 dockerx 适配器，v1.7；v1.8 扩 2 方法）{
  Run(up|stop|restart|down) / ListProjectFacts / Logs              // v1.7 既有
  Pull(ctx, project) (outputTail string, err error)                // v1.8：docker compose pull（升级前；D-26）
  ConfigCheck(ctx, composeYAML string) (ok bool, output string, err error)  // v1.8：docker compose -f - config -q（compose 文本经标准输入零落盘；D-23）
}
DumpStreamer（database-mgmt 提供，v1.8 新增消费；提供方登记 api-database-mgmt.md §4.10 / §5.1）{
  DumpStream(ctx, instanceID int64, database string) (io.ReadCloser, error)  // 应用备份 database.sql 来源（D-27）；凭据值不进入本域；调用方负责 Close
}
// AutoSiteGateway（site-mgmt 既有服务方法适配，v1.7 F 节）：CreateSite / UpdateSite / CertList / CertDeploy / DeleteSite——v1.8 配置修改的域名变化同步复用（D-25）
SysdGateway（复用 service-mgmt 适配器，D-10）{ UnitState(unit) / Start / Stop / Restart / Enable / Disable }
约束：全部命令字面量参数数组（R-08）；白名单校验（D-03/D-06）；TaskWorker 组合 CreateVenv→PipInstall→WriteUnit→[Start] 完成创建链（D-05）；**v1.8：DeployTaskWorker 组合 [Pull→RewriteImage→Run(up)→WriteBackImage]（upgrade）与 [Snapshot→tar.gz(.partial→rename)→Rotate]（backup）两条链（D-26/D-27）；全部配置 / 模板 / 归档文件 IO 经注入面（测试零实况依赖）**
```

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP 接口）

| 服务（接口） | 消费方 | 契约要点 |
|-------------|--------|---------|
| GET /app/app/list | 前端应用管理页（两角色） | 档案+实况实时投影（D-01）；在途标记（I-05）；Python 就绪度分层呈现 |
| POST /app/app/create | 前端应用管理页（admin） | 前置校验链（D-03）；异步任务（D-04/D-05）；档案终态登记（I-C01/C02）；APP_001~006/012 |
| POST /app/app/delete | 前端应用管理页（admin） | 删除范围显式（D-07/I-C04）；绝不静默删代码；站点不自动删 |
| GET /app/app/env · POST /app/app/params | 前端应用管理页（admin） | .env 外部事实源直读写（D-09）；基线比对乐观锁；安全写回 |
| POST /app/app/deps | 前端应用管理页（admin） | venv 前置 APP_009；失败可重试（D-13） |
| POST /app/app/health | 前端应用管理页（admin；结论随 list 对两角色可见） | 健康检查配置保存 / 关闭 + 同步首探测（v1.3，D-19~D-21）；APP_007/017；审计 app_health_updated 不含地址 |
| GET /app/task/list · GET /app/task/detail · POST /app/task/retry | 前端应用管理页（list/detail 两角色，retry admin） | 任务台账与输出尾部；retryable 按钮态（D-13）；ADR-018 |
| POST /app/service/{start,stop,restart,enable,disable} | 前端应用管理页（admin） | SysdGateway 复用（D-10）；档案单元限定；双入口并存 ⚠️A12 |
| GET /app/log/tail | 前端应用管理页（admin 专属 ⚠️A8） | journalctl 尾部档位（D-11）；v1.6 订正自 /app/log，旧路径不留 |
| POST /app/site/link | 前端应用管理页（admin） | site-mgmt OHS 消费（D-12）；站点引用值快照不落库 |
| Python 就绪度（软引导，非 HTTP） | 前端创建拒绝提示 | 「到环境管理安装 Python」指引链接 |
| 中间件 AuthRequired / CsrfGuard / RequirePerm（权限键见 3.3） | （复用） | account-auth 提供（3.1） |
| AuditService.Record | （出站调用） | 操作审计（R-03，同事务） |
| **env-mgmt EnvReadySource（消费）** | **（出站调用，进程内 OHS）** | **Python 就绪度（D-08）+ Node 就绪度（v1.5，W-12 补齐）；api-env-mgmt.md v1.8 §5.1 提供方登记** |
| **HasNodeProjects（提供，2026-12-09 跨模块登记，不升版本）** | **env-mgmt（进程内 OHS 读契约消费）** | **面板依赖包卸载警示的在用判定数据源（api-env-mgmt.md v1.9 D-30 PanelUsageGateway）：应用档案中是否存在 Node 项目；纯读档案、不探测运行态；main 装配适配器注入 env-mgmt（Go 包依赖方向不变）** |
| **site-mgmt SiteLinkGateway（消费）** | **（出站调用，进程内 OHS）** | **建站联动（D-12）；api-site-mgmt.md v3.1 §5.1 提供方已登记（`sitesvc.CreateSite` ← app-mgmt S-61-04）；v1.8：配置修改的域名变化同步复用 AutoSiteGateway 既有服务方法（CreateSite / UpdateSite / CertList / CertDeploy / DeleteSite，api-site-mgmt.md v3.5）**；**消费方注记（2026-12-21，v0.8.1 B3 Gate 1 订正 I-05，不升版本）：site-mgmt `sitesvc.CreateSite` 新增可选 `webServer` 字段（缺省 nginx）——本模块建站联动 / AutoSiteGateway 未传该字段，行为不变、消费方零改动（api-site-mgmt.md v3.6 §F）** |
| GET /app/deploy/templates · apps · logs · task-list · task-detail · backups（v1.7/v1.8） | 前端一键部署页（两角色） | 模板目录（16 内置 + 自定义，source / composeContent）、已部署应用清单（+image / templateImage / upgradeAvailable / runningTaskId）、日志尾部、操作任务台账与详情、备份记录清单（ADR-018 两角色可看；D-22/D-28/D-29） |
| POST /app/deploy/create · start · stop · restart · remove（v1.7） | 前端一键部署页（admin） | 一键部署（含自定义模板与占位符替换，D-24）/ 启停重启 / 移除；在途任务期间 start / stop / restart / remove 拒绝 QD_016；QD_001~012、QD_013、QD_016 |
| POST /app/deploy/template-create · template-update · template-delete（v1.8） | 前端自定义模板表单（admin） | 保存校验链（语法 → 占位符 → 安全守卫）QD_013 + QD_014（标识冲突）+ QD_015（被引用不可删）；审计 deploy_template_created / updated / deleted（D-23） |
| POST /app/deploy/update（v1.8） | 前端已部署应用「修改配置」弹窗（admin） | 可改 hostPort / domain / https / memoryLimitMb / cpuLimit；编排参数重写 → up 重建 → 域名变化同步站点；QD_016 / QD_018（重建失败）/ QD_010（站点同步失败）；审计 quick_deploy_app_updated（D-25） |
| POST /app/deploy/upgrade · POST /app/deploy/backup（v1.8） | 前端已部署应用行操作（admin） | 异步任务（deploy_app_task，同应用在途互斥 QD_016）；升级：pull → 改写 image → up → 回写（QD_019 终态分类）；备份：manifest + 编排 + 可选 data/ + 可选 database.sql（DumpStream），每应用保留 5 份（QD_020 终态分类）；审计 quick_deploy_app_upgraded / quick_deploy_app_backed_up（D-26/D-27） |
| GET /app/deploy/backup-download · POST /app/deploy/backup-delete（v1.8） | 前端备份记录抽屉（admin） | 下载仅管理员（流式附件；QD_017 记录或文件缺失）；删除归档文件与记录（审计 quick_deploy_app_backup_deleted）；无面板内还原（D-27） |
| **ComposeRunner（docker-mgmt 共享适配器，v1.7/v1.8 消费）** | **（出站调用，进程内共享适配器）** | v1.7 Run / ListProjectFacts / Logs；**v1.8 +Pull（`docker compose pull`）与 +ConfigCheck（`docker compose -f - config -q` 标准输入零落盘）**；compose 动词 pull 不入 compose_action 枚举池（api-docker-mgmt.md 补登记；D-30） |
| **DumpStreamer.DumpStream（database-mgmt，v1.8 新增消费）** | **（出站调用，进程内 OHS）** | 应用备份取数据库转储流（D-27/D-30）；凭据值不进入本域、流式写入归档 database.sql；提供方登记 api-database-mgmt.md §4.10 / §5.1 |

本模块对外提供的 OHS 服务契约一项（**跨模块登记 2026-12-09，不升版本**：HasNodeProjects 读契约，供 env-mgmt 卸载警示在用判定消费；零 HTTP 变更）；service-mgmt 服务清单可见应用单元为通用单元层如实呈现行为（⚠️A12），非契约消费。**v1.8 出站消费 +2**：ComposeRunner 扩展（docker-mgmt 适配器共享：Pull / ConfigCheck）与 DumpStreamer.DumpStream（database-mgmt 读契约：应用备份）；**关联领域对象 db_instance 一项**（quick_deploy_app.db_instance_id 弱引用，domain-model v1.34 补登）；对外提供的 OHS 仍 HasNodeProjects 一项。

### 5.2 SQL 清单

| # | SQL | 场景 |
|---|-----|------|
| 1 | INSERT INTO app_task(app_id, app_name, action, status, purge_dir, requested_by, created_at, updated_at) VALUES(...) | 任务创建（pending，同事务发起审计，D-04/I-07） |
| 2 | SELECT * FROM app_task WHERE (app_id=? OR app_name=?) AND status IN ('pending','running') | 互斥判定（I-05，创建事务内） |
| 3 | SELECT * FROM app_task WHERE id=? | 任务详情 |
| 4 | SELECT * FROM app_task WHERE [app_id=?] [AND action=?] [AND status=?] ORDER BY created_at DESC LIMIT ? OFFSET ? | 任务列表（筛选+分页） |
| 5 | UPDATE app_task SET status='running', started_at=?, updated_at=? WHERE id=? | 执行开始（worker） |
| 6 | UPDATE app_task SET output_tail=?, updated_at=? WHERE id=? | 输出尾部追加/定格 |
| 7 | UPDATE app_task SET status='running', started_at=?, updated_at=? WHERE id=? AND status='failed' | 重试（D-13/I-06 例外；worker 重新消费） |
| 8 | INSERT INTO app(name, dir, entry, start_mode, start_spec, listen_port, unit_name, created_by, created_at, updated_at) VALUES(...) | 档案登记（create 任务 succeeded 终态同事务，I-C01/C02） |
| 9 | DELETE FROM app WHERE id=? | 档案撤除（delete 任务 succeeded 终态同事务，I-C01） |
| 10 | UPDATE app_task SET status=?, error=?, finished_at=?, updated_at=? WHERE id=? | 终态回写（与 SQL#8/#9 同事务，I-C01） |
| 11 | UPDATE app_task SET status='failed', error='面板重启中断', finished_at=?, updated_at=? WHERE status='running' | 重启恢复（I-08，启动扫描） |
| 12 | SELECT id, name FROM app_task WHERE status IN ('pending','running') | 应用列表在途标记（I-05 查询） |
| 13 | UPDATE app SET start_spec=?, updated_at=? WHERE id=? | 启动参数变更（params，与审计同事务） |
| 14 | UPDATE app SET health_url=?, health_interval_seconds=?, health_expected_status=?, updated_at=? WHERE id=? | 健康检查配置保存或关闭（v1.3，POST /app/app/health；与审计同事务；关闭时 health_url 写 NULL） |
| 15 | SELECT id, health_url, health_interval_seconds, health_expected_status FROM app WHERE health_url IS NOT NULL AND health_url <> '' | 后台探测循环每拍读取待检应用（v1.3，D-20） |
| 16 | INSERT INTO deploy_template(slug, name, description, category, container_port, default_host_port, requires_database, database_engine, image, compose_content, created_by, created_at, updated_at) VALUES(...) | 自定义模板创建（v1.8，D-23；与审计同事务） |
| 17 | UPDATE deploy_template SET name=?, description=?, category=?, container_port=?, default_host_port=?, requires_database=?, database_engine=?, image=?, compose_content=?, updated_at=? WHERE slug=? | 自定义模板编辑（v1.8；slug 不可改） |
| 18 | SELECT COUNT(*) FROM quick_deploy_app WHERE template_id=? | 模板删除前的被引用判定（v1.8，QD_015 data.apps；同查询取项目名列表） |
| 19 | DELETE FROM deploy_template WHERE slug=? | 自定义模板删除（v1.8；被引用不可删先行守卫） |
| 20 | INSERT INTO deploy_app_task(project, action, status, requested_by, created_at, updated_at) VALUES(...) | 升级 / 备份任务创建（pending，同事务发起审计，v1.8；部分唯一索引承载在途互斥 QD_016） |
| 21 | SELECT * FROM deploy_app_task WHERE project=? AND status IN ('pending','running') LIMIT 1 | 在途互斥判定与在途标记（v1.8，D-28；SQLite 部分唯一索引 idx_deploy_app_task_inflight 为兜底） |
| 22 | UPDATE deploy_app_task SET status='running', started_at=?, updated_at=? WHERE id=? | 执行开始（worker；v1.8） |
| 23 | UPDATE deploy_app_task SET output_tail=?, updated_at=? WHERE id=? | 输出尾部追加 / 定格（v1.8；同 SQL #6 口径） |
| 24 | UPDATE deploy_app_task SET status=?, error_code=?, reason=?, output_tail=?, finished_at=?, updated_at=? WHERE id=? | 任务终态回写（v1.8；与备份记录回写同事务） |
| 25 | UPDATE deploy_app_task SET status='failed', error_code=?, reason='面板重启中断', finished_at=?, updated_at=? WHERE status IN ('pending','running') | 重启恢复（v1.8，D-28 ④；running 与遗留 pending 一并终态化，沿 env-mgmt SQL #8/#18 口径） |
| 26 | DELETE FROM deploy_app_task WHERE id IN (SELECT id FROM deploy_app_task WHERE status IN ('succeeded','failed') ORDER BY created_at ASC LIMIT ?) | 任务台账保留最近 100 条（v1.8，D-28；仅删终态行，DEPLOY_TASK_KEEP=100） |
| 27 | INSERT INTO deploy_app_backup(project, task_id, file_path, size_bytes, has_data, has_database, status, created_by, created_at) VALUES(...) | 备份记录创建（v1.8：发起时 status=running、file_path=NULL） |
| 28 | UPDATE deploy_app_backup SET status=?, file_path=?, size_bytes=?, has_data=?, has_database=? WHERE id=? | 备份终态回写（v1.8；成功写路径与大小，失败 file_path 保持 NULL） |
| 29 | SELECT * FROM deploy_app_backup WHERE [project=?] ORDER BY created_at DESC | 备份记录清单（v1.8，D-27 ⑤） |
| 30 | SELECT * FROM deploy_app_backup WHERE id=? | 备份下载 / 删除寻址（v1.8，QD_017 判定） |
| 31 | DELETE FROM deploy_app_backup WHERE id=? | 备份记录删除（v1.8；归档文件先删、记录后删） |
| 32 | SELECT id FROM deploy_app_backup WHERE project=? AND status='succeeded' ORDER BY created_at DESC LIMIT -1 OFFSET ? | 超出 BACKUP_KEEP=5 的成功备份轮转（v1.8，D-27 ④；删最旧归档与记录） |
| 33 | UPDATE quick_deploy_app SET image=? WHERE project=? | 升级后回写部署镜像（v1.8，D-26） |
| 34 | UPDATE quick_deploy_app SET host_port=?, domain=?, https=?, memory_limit_mb=?, cpu_limit=?, updated_at=? WHERE project=? | 配置修改回写记录（v1.8，D-25；所改字段） |

### 5.3 DDL

```sql
CREATE TABLE IF NOT EXISTS app (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  name         TEXT    NOT NULL UNIQUE,                -- 应用名（全局唯一，I-02；APP_UNIT_PREFIX 派生单元名）
  dir          TEXT    NOT NULL,                       -- 代码目录（绝对路径规范化，D-03）
  entry        TEXT    NOT NULL,                       -- 入口文件（相对 dir）
  start_mode   TEXT    NOT NULL CHECK (start_mode IN ('preset_fastapi','custom')),
  start_spec   TEXT    NOT NULL DEFAULT '{}',          -- 启动方式值对象 JSON（D-06；整列替换式更新）
  listen_port  INTEGER NOT NULL CHECK (listen_port BETWEEN 1024 AND 65535),
  unit_name    TEXT    NOT NULL,                       -- 服务单元名（dougong-app-{name}.service，D-06）
  created_by   TEXT    NOT NULL,
  created_at   DATETIME NOT NULL,
  updated_at   DATETIME NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_app_unit ON app(unit_name);

CREATE TABLE IF NOT EXISTS app_task (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  app_id       INTEGER NOT NULL DEFAULT 0,             -- 目标应用（create 任务=0 未登记语义，4.2.1 备注）
  app_name     TEXT    NOT NULL,                       -- 应用名快照（沿 backup_job job_name 先例）
  action       TEXT    NOT NULL CHECK (action IN ('create','deps_install','delete')),
  status       TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','failed')),
  purge_dir    INTEGER NOT NULL DEFAULT 0,             -- 删除范围（D-07；0=保留代码目录）
  output_tail  TEXT    NOT NULL DEFAULT '',            -- 输出尾部（≤200 行定格）
  error        TEXT,                                   -- 失败原因（failed；含 data.reason/timeout/面板重启中断）
  requested_by TEXT    NOT NULL,
  created_at   DATETIME NOT NULL,
  updated_at   DATETIME NOT NULL,
  started_at   DATETIME,
  finished_at  DATETIME
);
CREATE INDEX IF NOT EXISTS idx_app_task_app_status ON app_task(app_id, status);
CREATE INDEX IF NOT EXISTS idx_app_task_created ON app_task(created_at);
```

> 迁移：**015_app_mgmt.sql**（初建两表；014 已被 env-mgmt Node CHECK 重建占用，015 为下一空号）。app/app_task 均为新建表零数据迁移风险；索引见上（idx_app_unit 唯一索引承载单元名一致性 I-01；idx_app_task_app_status 承载互斥查询 I-05）。**后续迁移**：017_app_container.sql（v1.1）、018_app_runtime.sql（v1.2，见文末增量 v1.2 E 节）、**022_app_health.sql（v1.3，app 表增健康检查三列，表重建——见文末增量 v1.3 E 节）**；上文 DDL 为 v1.0 初建形态，当前 app 表的完整列以增量 v1.2 E 节 + 增量 v1.3 E 节为准。

**v1.7 增量 DDL（迁移 035）**：quick_deploy_app（见文末「增量 v1.7」D 节，已落码）。**v1.8 增量 DDL（迁移 041~043；逐表说明与升级测试要求见文末「增量 v1.8」E 节）**：

```sql
-- 041_deploy_template.sql（纯建新表；无外键）
CREATE TABLE deploy_template (
  id                INTEGER PRIMARY KEY AUTOINCREMENT,
  slug              TEXT    NOT NULL UNIQUE,                      -- 模板标识（= item.id；不与内置模板 id 重名，QD_014）
  name              TEXT    NOT NULL,
  description       TEXT    NOT NULL DEFAULT '',
  category          TEXT    NOT NULL DEFAULT 'custom',            -- blog/cloud/code/knowledge/tools/custom（编译期目录键）
  container_port    INTEGER NOT NULL CHECK (container_port BETWEEN 1 AND 65535),
  default_host_port INTEGER NOT NULL CHECK (default_host_port BETWEEN 1 AND 65535),
  requires_database INTEGER NOT NULL DEFAULT 0,                   -- 0/1 布尔
  database_engine   TEXT    NOT NULL DEFAULT '',                  -- "" 或 "mysql"
  image             TEXT    NOT NULL DEFAULT '',                  -- 可选镜像（空串=未知）
  compose_content   TEXT    NOT NULL,                             -- 用户 compose 文本（明文；≤64 KiB 由应用层校验，D-23）
  created_by        TEXT    NOT NULL,
  created_at        DATETIME NOT NULL,
  updated_at        DATETIME NOT NULL
);

-- 042_deploy_app_task.sql（纯建两表 + 索引；四态复用 app_task_status 取值域，D-28/D-32）
CREATE TABLE deploy_app_task (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  project       TEXT    NOT NULL,                                 -- 目标已部署应用（quick_deploy_app.project 弱引用，无 FK）
  action        TEXT    NOT NULL CHECK (action IN ('upgrade','backup')),
  status        TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','failed')),
  output_tail   TEXT    NOT NULL DEFAULT '',                      -- 输出尾部（≤200 行定格）
  error_code    TEXT    NOT NULL DEFAULT '',                      -- 失败分类码（QD_019 / QD_020）
  reason        TEXT    NOT NULL DEFAULT '',                      -- 失败分类（pull_failed 等）
  requested_by  TEXT    NOT NULL,
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL,
  started_at    DATETIME,
  finished_at   DATETIME
);
CREATE INDEX idx_deploy_app_task_project_status ON deploy_app_task(project, status);
CREATE INDEX idx_deploy_app_task_created ON deploy_app_task(created_at);
-- 同应用在途互斥（D-28 ③；沿 backup_run / restore_run 部分唯一索引先例）
CREATE UNIQUE INDEX idx_deploy_app_task_inflight ON deploy_app_task(project) WHERE status IN ('pending','running');

CREATE TABLE deploy_app_backup (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  project       TEXT    NOT NULL,
  task_id       INTEGER NOT NULL,                                 -- 来源任务（弱引用，无 FK；备份任务 1:1）
  file_path     TEXT,                                             -- 归档文件路径（进行中 / 失败为 NULL）
  size_bytes    INTEGER NOT NULL DEFAULT 0,
  has_data      INTEGER NOT NULL DEFAULT 0,                       -- 0/1 布尔
  has_database  INTEGER NOT NULL DEFAULT 0,                       -- 0/1 布尔
  status        TEXT    NOT NULL DEFAULT 'running' CHECK (status IN ('running','succeeded','failed')),  -- app_task_status 取值域复用（三值）
  created_by    TEXT    NOT NULL,
  created_at    DATETIME NOT NULL
);
CREATE INDEX idx_deploy_app_backup_project_created ON deploy_app_backup(project, created_at);
CREATE INDEX idx_deploy_app_backup_task ON deploy_app_backup(task_id);
CREATE UNIQUE INDEX idx_deploy_app_backup_file ON deploy_app_backup(file_path) WHERE file_path IS NOT NULL;

-- 043_quick_deploy_app_enhance.sql（ADD COLUMN 型，无表重建；既有行取默认值）
ALTER TABLE quick_deploy_app ADD COLUMN image TEXT NOT NULL DEFAULT '';
ALTER TABLE quick_deploy_app ADD COLUMN memory_limit_mb INTEGER NOT NULL DEFAULT 0;
ALTER TABLE quick_deploy_app ADD COLUMN cpu_limit TEXT NOT NULL DEFAULT '';
```

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.0 | 2026-11-20 | initial | 首次生成：16 个 HTTP 接口（/app/{app,task,service,log,site}/*——GET 5〔app/list、app/env、task/list、task/detail、log〕/ POST 11〔app/create·delete·params·deps、task/retry、service/{start,stop,restart,enable,disable}×5、site/link〕）+ 2 表 DDL（app 档案〔UNIQUE name+unit 唯一索引〕+ app_task 四态任务台账〔app_id/app_name 快照+purge_dir 删除范围〕，迁移 015_app_mgmt.sql）+ 5 网关契约（AppPyGateway/AppUnitWriter/LogGateway/SiteLinkGateway〔site-mgmt OHS 消费，跨模块待同步项〕/EnvReadySource〔env-mgmt 读契约 v1.4〕）+ SysdGateway 复用 + 12 错误码（APP_001~012 + 复用 AUTH 族）+ 3 枚举引用（app_task_action/app_task_status/app_start_mode 本域 D2 定稿入池）+ 9 审计动作常量 + 15 项设计决策（D-01 实时探测/D-02 双聚合落库/D-03 创建校验链/D-04 异步任务互斥+重启恢复/D-05 创建执行链+半档案不残留/D-06 单元生成安全写入/D-07 删除保守执行链/D-08 就绪度读契约/D-09 参数安全写回+基线比对/D-10 服务操作瞬时通道/D-11 日志 admin 专属/D-12 建站联动 OHS/D-13 失败重试语义/D-14 混合模式/D-15 台账全量保留）；第 2 章跨聚合设计（I-C01~C04：终态档案同事务/半档案不残留/互斥跨聚合/删除范围显式）；关闭 prd-app-mgmt.md 待对齐-3（就绪度能力位字段=venvSupport/pipAvailable）/待对齐-4 部分（日志档位 200/500/1000、超时 10s、PY_OP_TIMEOUT=600s、APP_UNIT_PREFIX）/待对齐-5（应用名 Pattern）/待对齐-6（服务操作瞬时通道不占任务互斥）/待对齐-7（.env 整文件替换+基线比对）；待对齐-1（迁移编号=015 落定关闭）；待对齐-2（建站 OHS 消费方定义落定，提供方登记归 site-mgmt 联动轮）；无旧版对比 | — |
| v1.2 | 2026-11-23 | 增量 | 宝塔式重组 D3（ADR-033）：POST /app/app/create 增 runtime 与 Node 启动方式（node_file / npm_script，PM2 托管），startMode=container 拒绝 APP_014；GET /app/app/list 条目增 runtime、startSpec 与 PM2 观测字段、响应增 nodeReadiness；service/enable 与 service/disable 对 Node 的语义；log 对 Node 返回 PM2 日志；新增 APP_014~016；迁移 018_app_runtime.sql（表重建）；D-16~D-18。同日实现核对更正两处初版笔误：就绪度字段名 nodeReady → nodeReadiness、迁移方式「仅加列」→ 表重建 | 文末「增量 v1.2」节 A~E |
| v1.3 | 2026-11-30 | interface_added + field_added + enum_added + table_changed | v0.7 迭代增量 D3（d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C6 应用健康检查；prd-app-mgmt v1.3 FR-13 ⚠️A14）：①POST /app/app/health 新增（保存健康检查配置并同步探测一次；置空地址=关闭）；②GET /app/app/list 条目增 health: HealthView；③新增错误码 APP_017 HEALTH_CONFIG_INVALID；④新增枚举 app_health_status（healthy / unhealthy / unknown，入池）；⑤审计动作 +app_health_updated（不含地址）；⑥设计决策 +D-19（配置持久化、结论只存内存、保存后同步首探测）/ D-20（后台探测循环：10s 节拍、并发 8、超时 5s、只检查不处置）/ D-21（健康地址仅本机环回、不跟随重定向、不带登录态）；⑦新增端口 HealthProbe + HealthChecker / HealthConfigService；不变量 +I-11 / I-12；常量 +8；SQL +#14 / #15；⑧迁移 022_app_health.sql（app 表增三列，表重建沿 010/014/016/017/018 先例，含自增序号迁移与带数据升级测试要求）。接口数 16→17（POST 11→12） | 1.2、1.3（D-19~D-21）、1.4、3.1~3.4、4.1.1、4.3、4.4、5.2、5.3、文末「增量 v1.3」节 |
| v1.4 | 2026-11-30 | rule_changed（跨模块登记，零接口变更） | site-mgmt v3.0 跨模块登记（批1 设计；依据 api-site-mgmt.md v3.0 D-24~D-26 与 §1.5）：①1.5 上下文映射 +1 行「site-mgmt（站点来源与站点删除）」——建站联动产物为「面板创建」站点（配置文件带面板创建标记；旧版建站按命名规则归入），用户可在网站管理页删除（POST /sites/site/delete：删配置文件并重载 nginx、证书部署一并解除；应用不受影响）；删除后 `hasSite` 随站点清单实况变 false、「建站」入口恢复；app-mgmt 不提供「解除建站」动作；「移出管理」仅适用存量导入站点；②既有 site-mgmt 行与 D-12 补记「提供方已登记」（api-site-mgmt.md v3.0 §5.1 `sitesvc.CreateSite` ← app-mgmt S-61-04），关闭原「跨模块待同步项」；③GET /app/app/list 与 POST /app/site/link 接口详情补 v1.4 呈现口径注（接口路径、请求、响应形状零变更）。接口数不变 17；无新错误码、无新枚举、零 DDL、零迁移；app-mgmt 逻辑零变更 | 1.5、1.3（D-12）、4.3（list·site/link 详情注）、文末「增量 v1.4」节 |
| v1.5 | 2026-11-30 | rule_changed（跨模块口径同步，零接口变更） | 用户裁决 1 口径同步（服务日志对只读角色的可见范围；依据 api-service-mgmt.md v1.2 D-12 / prd-service-mgmt.md v1.2 FR-10 ⑥）：①D-11 补记——应用单元日志同样仅管理员可经服务管理的 GET /services/unit/logs 查看：readonly 请求 `dougong-app-*` 单元被其服务层拒绝（AUTH_008，不新增错误码；先于存在性校验；跟随每次续取同样受限），⚠️A8 边界覆盖两个入口；②1.5 service-mgmt 行补记同口径；③3.3 数据权限规则补记同口径。接口数不变 17；无新错误码、无新枚举、零 DDL、零迁移；app-mgmt 逻辑零变更（常量 APP_UNIT_PREFIX 不变） | 1.3（D-11）、1.5、3.3、文末「增量 v1.5」节 |
| v1.6 | 2026-11-30 | interface_changed（路径订正，M2 口径） | **接口路径订正**：应用日志接口由两段式 `GET /app/log` 改为三段式 `GET /app/log/tail`（资源 log + 动作 tail）——v1.0 生成时 M2 将其误记为三段式，批3 设计阶段机械自检复核发现（批3 报告的范围外发现 1），用户裁决订正；**前后端同版本发布、旧路径不留**（前端 api/app.ts 常量同步，不留兼容跳转）；请求参数与响应形状不变、权限不变（admin 专属 ⚠️A8）。同步处：3.1 路径格式说明、1.3 D-11、3.3 权限矩阵、4.3 接口清单与接口详情、5.1、机械自检记录 M2 行、文末「增量 v1.2」A 表该行（初版误写为 /app/app/log）与「增量 v1.5」两处路径提及；PageSpec admin v1.4 / readonly v1.4 的 Action 路径同步。接口数 17 不变、零错误码变更、零枚举变更、零 DDL；**2026-11-30 一致性订正**：文末「增量 v1.2」A 表的服务操作路径原写 `/app/app/service/…`，订正为实际的 `/app/service/…`（start、stop、restart 与 enable、disable 两行）；**Gate 1 订正（不升版本）**：①输入指针 api-site-mgmt v3.0→v3.1、api-env-mgmt v1.4→v1.8（W-01）；②3.2 / 5.1 site-mgmt 提供方登记「跨模块待同步项」→「已登记」（W-02a）；③增量 v1.3 C 节 app_health_status「聚合文档待同步」→「已入池」（W-02b）；④D-10 补 JobResult 检查要求（W-05，与 env-mgmt D-09 同源）；⑤4.3 create 详情 container/Compose 分支前加「v1.2 起下线，以下为历史记录」（W-06）；⑥6.3 版本规则修订——additive 接口新增升 MINOR（W-09）；⑦1.5 / 3.2 / 4.4 / 5.1 补齐 NodeReadiness（W-12）；env-mgmt 侧消费方编号 D-16→D-20（W-12）；⑧6.1 v1.3 行变更类型「增量」→ interface_added + field_added + enum_added + table_changed（I-08）；⑨增量 v1.5「C. 跨模块待同步」→「C. 跨模块同步约定」（I-11）；**代码对齐订正（不升版本，2026-12-01）**：4.4 HealthProbe 契约块 Probe 签名由 `(HealthResult, err)` 双返回订正为单返回值 `appx.HealthResult`（Err 已在 HealthResult 内承载，双返回令同一失败有两种表达；接口随消费者，契约语义不变——backend/tasks.md R7 报告 A-APP7）；错误码表 APP_004~015 行说明列文案逐字对齐 errcode 现行消息（c9312a3 口径） | 3.1、1.3（D-10/D-11）、1.5、3.2、3.3、4.3、4.4、5.1、机械自检记录（M2）、6.1（v1.3 行）、6.3、文末增量 v1.2 / v1.3 / v1.5 / v1.6 节 |；**跨模块登记（不升版本，2026-12-09）**：+进程内读契约 HasNodeProjects(ctx) (bool, error)（4.4 契约块 + 5.1 提供行 + 概述句同步）——供 env-mgmt 面板依赖包卸载警示的在用判定消费（api-env-mgmt.md v1.9 D-30 PanelUsageGateway，v0.7.1 用户裁决）；零 HTTP 接口变更、零错误码、零枚举、零 DDL

| v1.7（补登） | 2026-12-19 | interface_added + table_added + enum_added + rule_added | 一键部署应用目录（/app/deploy 子资源；补登 6.1 行，正文见文末增量 v1.7）：新增 /app/deploy/* 8 接口（接口 17→25）；迁移 035 quick_deploy_app；错误码 QD_001~012；枚举 deploy_app_status 入池；审计 +3；模板 8 个（编译期目录） | 文末增量 v1.7 A~G、5.1、5.3 |
| v1.9（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | rule_changed（文档口径订正） | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：**W-08**——现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）（D-11 / 1.5 / 3.1 / 3.2 / 5.1）；**W-07**——输入指针 prd-app-mgmt.md v1.7→v1.8；头部最后更新同步；零接口 / 零错误码 / 零 DDL / 零枚举变更 | D-11 / 1.5 / 3.1 / 3.2 / 5.1 / 头部 |
| v1.9 | 2026-12-21 | rule_added（文档口径对齐） | **B5 文档同步（D0 §1.2）**：①3.3 补登权限键映射 app.view / app.manage（对齐 account-auth v2.12 §D 与 B4 代码 RequirePerm 现况；内置角色行为不变）；②D-30 跨模块消费注记闭环——docker-mgmt `api-docker-mgmt.md` v1.4 已登记进程内 ComposeRunner `Pull(ctx, project)` / `ConfigCheck`，并确认不新增对外 HTTP compose pull 动作（待复核-7 关闭）；③零接口 / 零错误码 / 零 DDL / 零枚举变更 | 3.3 / 6.1 |
| v1.8（Gate 1 订正，不升版本） | 2026-12-21 | rule_changed | Gate 1 订正落实（05-reports/gate1-v081-B2-2026-12-20.md，用户裁定 2026-12-21）：**I-03**——D-32「status CHECK 复用 app_task_status 取值域（plan→running→succeeded/failed 四态定义）」笔误订正为「pending→running→succeeded/failed」（与 5.3 DDL 042 的 CHECK 取值域及 D-28 一致）；接口 / 字段 / DDL 语义零变化 | 1.3 D-32；5.3 |
| v1.8 | 2026-12-21 | interface_added + interface_changed + table_added + table_changed + enum_added + rule_added | v0.8.1 B2 一键部署增强（输入 prd-app-mgmt.md v1.7 4.5 节 FR-14~21 / ⚠️A15、domain-model.md v1.34、d0-clarification-v081-2026-12-20.md §1.1 第 1 项 / §3；**ADR-039 设计默认、待用户复核→用户 2026-12-21 已确认**）：①**interface_added×11**（接口 25→36，GET 8→12 / POST 17→24）——POST /app/deploy/template-create、template-update、template-delete、update、upgrade、backup、backup-delete，GET /app/deploy/backups、backup-download、task-list、task-detail；②**interface_changed**——templates 16 内置（+8：uptime-kuma / vaultwarden / n8n / ghost / memos / syncthing / nocodb / freshrss；分类 +tools）+ 自定义模板（source / composeContent，query +category?）；deploy/create 消费自定义模板与 9 个占位符替换（credentials.admin）；deploy/apps 条目 +image / templateImage / upgradeAvailable / runningTaskId、+memoryLimitMb / cpuLimit；既有 start / stop / restart / remove 在途拒绝 QD_016；③**table_added**——deploy_template（迁移 041）、deploy_app_task + deploy_app_backup（迁移 042，部分唯一索引承载同应用在途互斥）；**table_changed**——quick_deploy_app +image / +memory_limit_mb / +cpu_limit（迁移 043）；④**错误码 +QD_013~020**（QD 段 12→20）；AUTH_012 登记字段级；⑤**枚举 +2**——deploy_template_source{builtin, custom}、deploy_app_task_action{upgrade, backup}；app_task_status 取值域由 app_task / deploy_app_task 共同承载、deploy_app_backup.status 复用其三值（承载表 1→3，零新状态机）；⑥**审计 +7 码**（deploy_template_created / updated / deleted、quick_deploy_app_updated / upgraded / backed_up / backup_deleted；字典 api-account-auth.md v2.10）；⑦**rule_added D-22~D-32**（模板目录 / 保存校验链与安全守卫 / 自定义模板管理 / 占位符替换 / 配置修改=编排参数重写 / 升级 / 备份 / 任务跟踪 / 列表与互斥联动 / 跨模块契约扩展 / 审计权限边界 / 数据层口径）；⑧4.4 契约块 +ComposeRunner Pull·ConfigCheck + DumpStreamer；5.1 +8 行；5.2 +SQL #16~34；5.3 +DDL 041~043 | 1.1~1.5、3.1~3.4、4.3（指针）、4.4、5.1、5.2、5.3、6.3、文末增量 v1.8 |
| v1.8（Gate 1 订正注记，不升版本；B3 I-05 消费方注记） | 2026-12-21 | rule_added（消费方注记） | Gate 1 订正落实（05-reports/gate1-v081-B3-2026-12-20.md，用户裁定 2026-12-21）：**I-05**——5.1 消费行补消费方注记：site-mgmt `sitesvc.CreateSite` 新增可选 `webServer` 字段（缺省 nginx），本模块建站联动 / AutoSiteGateway 未传该字段，行为不变、消费方零改动（提供方 api-site-mgmt.md v3.6 §F）；接口 / 字段 / 错误码 / 枚举零变更 | 5.1 |
| v1.10 | 2026-12-25 | rule_added / event_added（OHS 提供方登记） | migration 跨模块契约登记（B.2-7，Gate 1 W-05 用户拍板，api-migration.md v1.0 §4.5）：`NodeProjectAdopter { AdoptNodeProject(ctx, BtNodeProject) (NodeProjectAdoptionResult, error); ReleaseNodeProjectAdoption(ctx, name string) error }`（`BtNodeProject{Name, ProjectDir, NodeVersion, StartCommand, Port, Domains, PM2ProcessName}`）；登记为 Node 项目档案并接管既有 PM2 进程（不重复启动、不重装依赖）；PM2 不可识别 → 需人工；回滚仅撤销本次登记（保守不删项目目录/不停既有进程）；零 HTTP / DDL / 错误码 / 枚举变更；详见增量 v1.10 | 1.5 / 3.2 / 5.1 / 6.1 |

### 6.2 变更类型词汇表

| 变更类型 | 含义 | 需要目标节号 |
|---------|------|------------|
| `initial` | 首次生成 | 否 |
| `structural` | 章节增删/重组 | 否 |
| `table_added` / `table_changed` | 新增/变更数据表 | 是 |
| `field_added` / `field_changed` / `field_removed` | 字段增删改 | 是 |
| `enum_added` / `enum_value_added` / `enum_value_changed` | 枚举增删改 | 是 |
| `interface_added` / `interface_changed` / `interface_removed` | 接口增删改 | 是 |
| `state_added` / `state_changed` / `flow_added` / `flow_changed` | 状态/流转增删改 | 是 |
| `rule_added` / `rule_changed` | 规则增删改 | 是 |
| `event_added` / `event_changed` | 领域事件增删改 | 是 |

### 6.3 版本号规则

语义化版本：vMAJOR.MINOR——**v1.6 修订（W-09）**：接口新增（additive，不破坏既有调用）升 MINOR；删除接口或改变既有语义（不兼容）升 MAJOR；字段/枚举/规则微调升 MINOR；本文档随模块迭代在 6.1 追加行。**v1.7→v1.8 为 additive 接口新增×11 + 新表×2 + 补列×1 + 新枚举×2（既有 25 接口形状零变化），按规则升 MINOR。**

---

## 机械自检记录（M1~M5，生成时实跑口径）

| # | 自检项 | 结果 |
|---|--------|------|
| M1 | 章节结构完整（1.x/2.x/3.x/4.x/5.x/6.x 🔒 全在） | ✅ |
| M2 | 接口路径三段式（v1.0 生成时记 16/16 `/app/{resource}/{action}` 形态；service/{verb} 为路径段承载动作沿 env-mgmt 先例）。**v1.6 订正**：`GET /app/log` 实为「域/资源」两段式，生成时误记为三段式——已改为 `GET /app/log/tail`，现 17/17 三段式（含 v1.3 的 /app/app/health） | ✅（v1.6 订正后复核） |
| M3 | 枚举引用有定义（app_task_action/app_task_status/app_start_mode/env_type/panel_role/audit_action/audit_result 均在 04-business-enum.md 有定义；本域 3 项 D2 已入池） | ✅ |
| M4 | 占位符残留（🔒 章节无 {按需填写}/TODO） | ✅ |
| M5 | 变更记录（6.1 含 v1.0 initial 行；6.2/6.3 在位） | ✅ |
| v1.1 | 2026-11-22 | 容器化应用增量 D1（BA/AA/FL v1.1 级联，d0-clarification-docker-mgmt-create-2026-11-21.md Q5「本轮一起做」）：①enum_value_added：app_start_mode +container（DDL CHECK 迁移 017_app_container.sql 表重建沿 015 先例）；②rule_changed：POST /app/app/create 请求扩 container 形态分支（image 必填 APP_013/端口映射/环境变量/挂载/重启策略；无 dir/entry/Python 就绪度校验）；③跨模块消费 +docker-mgmt Compose 项目创建通道（api-docker-mgmt.md v1.1 S-50-04/D-11 提供方在位——归属标签 dougong.app 注入；消费方契约本侧登记）；④field_changed：app 档案 unit_name 对容器化形态为空、改持 compose 项目名引用（start_spec JSON 承载容器化参数）；⑤错误码 +APP_013 IMAGE_INVALID（镜像格式校验，复用 DK_012 规则）；⑥建站联动（FR-10/S-61-04）对容器化形态同等适用（反代到容器映射端口）；⑦app_start_mode 枚举池 +container 值（D2 确认，四方同值归 D4 前端 enums 同步） |

## 增量 v1.2（2026-11-23）：宝塔式重组 D3——Node 运行时（PM2 托管）与容器形态下线

> 依据 baota-restructure-design-2026-11-23.md 第三、四章。本节是权威增量；上文 v1.1 中「容器运行」形态相关字段与校验以本节为准（下线）。

### A. 接口变更

| 接口 | 变更 |
|------|------|
| POST /app/app/create | 请求体增 runtime?: string（python \| node，缺省 python）。startMode 取值域按运行时：python → preset_fastapi \| custom；node → node_file \| npm_script。startSpec 增 file?: string（node_file：项目内入口文件相对路径）、script?: string（npm_script：npm 脚本名，缺省 start）。startMode=container → APP_014 |
| GET /app/app/list | 条目增 runtime: string、startSpec（应用实际保存的启动参数，对象形状同 create；参数页签据此预填）；runtime=node 的条目增 pm2Status: string（online / stopped / errored 等原值）、restarts: number、memoryBytes: number；响应增 nodeReadiness: NodeReadiness（与既有 pythonReadiness 并列）；query 增 runtime?: string（可选过滤，缺省返回全部） |
| POST /app/service/start、stop、restart（本表初版误写为 /app/app/service/…，2026-11-30 订正） | 对 Node 项目经 PM2 执行；请求与响应形状不变 |
| POST /app/service/enable、disable（同上订正） | 对 Node 项目：enable=启动应用并保存 PM2 进程列表；disable=停止应用并保存 PM2 进程列表（与 systemd 的 enable / disable 不同——会改变当前运行状态）；请求与响应形状不变 |
| GET /app/log/tail（本表初版误写为 /app/app/log，v1.6 一并订正） | 对 Node 项目返回 PM2 日志文件尾部：标准输出与错误输出合并，错误输出行以「[错误]」开头；响应形状不变 |
| 其余接口 | 不变——删除 / 依赖重装 / 参数 / 任务 / 建站对 Node 项目同等适用（依赖重装对 Node 执行 npm install） |

### B. 新增结构

| 结构 | 字段 | 说明 |
|------|------|------|
| NodeReadiness | nodeAvailable: boolean；npmAvailable: boolean；pm2Available: boolean；nodeVersion: string \| null | Node 环境就绪度（来源 env-mgmt NodeReadiness 探测；版本不可知时为 null 不虚构）；在 list 响应里的字段名是 nodeReadiness，与既有 pythonReadiness 并列 |

### C. 新增错误码

| code | 标识 | HTTP 语义 | 说明 |
|------|------|---------|------|
| APP_014 | START_MODE_RETIRED | 参数错误 | 该启动方式已下线：容器化部署请到「容器管理 › 应用」创建 |
| APP_015 | NODE_ENV_INCOMPLETE | 前置条件不满足 | Node 环境不完整，请到环境管理安装或升级 Node（缺 node、npm 或 PM2 之一） |
| APP_016 | NODE_START_SPEC_INVALID | 参数错误 | Node 启动参数非法：入口文件须为项目内的相对路径；脚本名只允许字母、数字与 . _ : - |

### D. 设计决策（增补）

| 编号 | 决策 | 理由 |
|------|------|------|
| D-16 | Node 进程由 PM2 托管（进程名 dougong-app-{名称}，fork 模式，崩溃自动拉起）；PM2 进程的执行目标是面板内嵌的启动器脚本，启动器读取项目目录 .env 后按启动方式拉起应用；node 与 npm 用创建时解析到的绝对路径并记入档案 | 用户拍板与宝塔一致；.env 仍是环境变量唯一来源，面板不把它的内容复制到任何别的文件；不依赖 PM2 守护进程的 PATH |
| D-17 | 开机自启开关：enable=启动并保存进程列表，disable=停止并保存进程列表；创建、删除、切换开关三处执行保存，手动启停不保存 | PM2 按保存时的状态恢复（实测：保存前已停止的进程恢复后仍停止）；这样开关是持久设置，与 systemd 的 enable / disable 语义等价 |
| D-18 | Node 依赖安装为 npm install（存在 package.json 时执行，不存在则跳过），复用 deps_install 任务动作与状态机；不建隔离环境，依赖落在项目目录 | Node 依赖天然属于项目目录；任务观测面复用，不新增动作 |

### E. DDL（迁移 018_app_runtime.sql）

app 表增列 runtime TEXT NOT NULL DEFAULT 'python' CHECK (runtime IN ('python','node'))，start_mode 的 CHECK 扩为五值（preset_fastapi / custom / container / node_file / npm_script）；container 为历史值保留在约束里（该形态已下线，由服务层拒绝，APP_014）。

实现方式是**表重建**，不是一条 ALTER：SQLite 的 CHECK 约束不能 ALTER，而 start_mode 的约束必须扩值。迁移在单事务内完成——建新表 → 全量拷贝（既有行 runtime 取缺省 python）→ 把旧表的自增序号带到新表 → 弃旧表 → 改名 → 重建唯一索引 idx_app_unit；沿 010 / 014 / 016 / 017 先例，既有档案零丢失。

自增序号那一步是必要的：只拷贝行时新表的序号只会到现存最大 id，升级前已删除项目的 id 会被重新发放（项目全部删除过则从 1 重新开始），而 app_task 永久保留，新项目会挂上旧项目的历史任务。带数据升级测试（store 包 TestMigrate018*）覆盖三种情形：有既有项目且删除过更大的 id / 项目全部删除 / 从未建过项目。

> ⚠️ 2026-11-23 更正（实现核对）：本节与 D-app-08 初版写作「仅加列，不重建表」，与实现不符——扩 CHECK 必须重建表；同日 list 响应的就绪度字段名由 nodeReady 更正为 nodeReadiness（与 pythonReadiness 同构）。

---

## 增量 v1.3（2026-11-30）：应用健康检查（C6）

> 依据 d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C6 与 prd-app-mgmt.md v1.3 FR-13（⚠️A14）。本节是权威增量；上文第 3、4、5 章已同步并入本节内容（权限矩阵 / 错误码 / 枚举 / 接口清单与详情 / 网关契约 / SQL 清单），本节按 A~E 汇总并给出迁移全文。

### A. 接口变更

| 接口 | 变更 |
|------|------|
| POST /app/app/health（新增） | admin + CSRF。req `{appId, url: string\|null, intervalSeconds?: number, expectedStatus?: number}`；url 为 null/空串=关闭健康检查；校验链 APP_007 → D-21 地址约束（APP_017 field=url）→ 间隔 10~3600（APP_017 field=intervalSeconds）→ 状态码 100~599（APP_017 field=expectedStatus）；省略的数值项沿用现值（首次配置取缺省 30 / 200）。执行=UPDATE 三列（与审计同事务）→ url 非空时同步探测一次（≤5s）写入内存；响应 data=`{appId, health: HealthView}` |
| GET /app/app/list | 条目增 `health: HealthView`（两角色可见；additive）。list 请求**不触发**实时探测——health.status 读取后台循环的内存结论，不增加请求耗时 |
| GET /app/task/detail、delete 任务 | 删除应用成功时同时清除其健康结论与配置（随档案删除） |
| 其余接口 | 不变 |

### B. 新增结构

| 结构 | 字段 | 说明 |
|------|------|------|
| HealthView | enabled: boolean；url: string\|null；intervalSeconds: number；expectedStatus: number；status: app_health_status；checkedAt: string\|null；detail: string\|null；latencyMs: number\|null | enabled=配置了健康地址；status=最近一次探测结论（未配置或尚无结论=unknown）；detail 仅 unhealthy 时非空（「返回 503」「连接被拒绝」「连接超时」等可读原因）；latencyMs 请求失败为 null；关闭后 intervalSeconds / expectedStatus 仍回存储值供预填 |
| HealthProbe.Probe 结果 | StatusCode int；LatencyMs int64；Err error | Err≠nil=请求失败；适配层不解释业务含义，结论判定归 service |

### C. 新增错误码与枚举

| 类别 | 标识 | 取值 / 语义 | 说明 |
|------|------|------------|------|
| 错误码 | APP_017 HEALTH_CONFIG_INVALID | 参数错误 | 健康检查配置不合法；data.reason + data.field（url / intervalSeconds / expectedStatus）；不落库 |
| 枚举 | app_health_status | healthy \| unhealthy \| unknown | 健康结论三态；**已入池 04-business-enum.md（Gate 1 订正：原写「聚合文档待同步」，池内已有）**；DDL 不设 CHECK（结论不落库） |
| 审计动作 | app_health_updated | change | detail={enabled, intervalSeconds, expectedStatus}，object_type=app，object_id=appId；不含地址内容 |

### D. 设计决策（增补）

| 编号 | 决策 | 理由 |
|------|------|------|
| D-19 | 配置随档案持久化（app 三列），结论只存内存；保存后同步探测一次并随响应返回；关闭=置空地址 | 配置是档案事实、结论是瞬时探测；零写放大；「保存→看到结果」闭环且不增接口 |
| D-20 | 后台探测循环：main 编排（ctx 取消退出），基础节拍 10s，逐应用按各自间隔到期探测，并发上限 8，单次超时 5s；状态变化记一条日志；不自动重启、不告警、不做连续失败阈值 | 单探测器覆盖 <20 应用；「只检查不处置」是 D0 硬口径；结论=最近一次探测（如实） |
| D-21 | 健康地址安全约束：仅 http/https、主机仅 127.0.0.1 / localhost / [::1]、禁 userinfo、ASCII 路径与查询串、长度 ≤512；探测不跟随重定向、不带 Cookie / CSRF、响应体读 4KB 后丢弃 | 管理员可配且面板 root 周期执行——不加约束等于持续 SSRF 探针并违反 R-09 零外呼；三件套把探测面收敛到「应用自己的本机端点」 |

### E. DDL（迁移 022_app_health.sql）

迁移号 **022**（D0 报告 §4 预分配：021 → 批4 cron-backup；022 → 批3 app-mgmt；按文件名登记，未使用编号留空不复用）。文件：`internal/store/migrations/022_app_health.sql`。

**变更**：app 表增三列——`health_url TEXT NULL`、`health_interval_seconds INTEGER NOT NULL DEFAULT 30 CHECK (BETWEEN 10 AND 3600)`、`health_expected_status INTEGER NOT NULL DEFAULT 200 CHECK (BETWEEN 100 AND 599)`。

**实现方式=表重建**（沿 010 / 014 / 016 / 017 / 018 先例）：三列带 NOT NULL DEFAULT 与 CHECK 约束，为与 018 后的 app 表规范 DDL 保持单一形态、避免「半数列靠 ALTER 追加」的漂移，迁移在单事务内完成——建新表（含 018 的 runtime 列与五值 start_mode CHECK + 本轮三列）→ 全量拷贝（既有行 health_url 取 NULL、间隔取 30、状态码取 200）→ 把旧表自增序号带到新表 → 弃旧表 → 改名 → 重建唯一索引 idx_app_unit；既有档案零丢失。

```sql
CREATE TABLE app_rebuild (
  id                      INTEGER PRIMARY KEY AUTOINCREMENT,
  name                    TEXT    NOT NULL UNIQUE,
  dir                     TEXT    NOT NULL,
  entry                   TEXT    NOT NULL,
  runtime                 TEXT    NOT NULL DEFAULT 'python' CHECK (runtime IN ('python','node')),
  start_mode              TEXT    NOT NULL CHECK (start_mode IN ('preset_fastapi','custom','container','node_file','npm_script')),
  start_spec              TEXT    NOT NULL DEFAULT '{}',
  listen_port             INTEGER NOT NULL CHECK (listen_port BETWEEN 1024 AND 65535),
  unit_name               TEXT    NOT NULL,
  health_url              TEXT,                                                       -- v1.3 健康检查地址（NULL=未配置/关闭）
  health_interval_seconds INTEGER NOT NULL DEFAULT 30  CHECK (health_interval_seconds BETWEEN 10 AND 3600),
  health_expected_status  INTEGER NOT NULL DEFAULT 200 CHECK (health_expected_status  BETWEEN 100 AND 599),
  created_by              TEXT    NOT NULL,
  created_at              DATETIME NOT NULL,
  updated_at              DATETIME NOT NULL
);
INSERT INTO app_rebuild (id, name, dir, entry, runtime, start_mode, start_spec, listen_port, unit_name,
  health_url, health_interval_seconds, health_expected_status, created_by, created_at, updated_at)
  SELECT id, name, dir, entry, runtime, start_mode, start_spec, listen_port, unit_name,
         NULL, 30, 200, created_by, created_at, updated_at FROM app;
-- 自增高水位（沿 018，必需）：拷贝只会把新表序号带到「现存最大 id」；旧表若删除过更大的 id，
-- 不带旧序号则那些 id 会被重新发放给新项目，而 app_task 永久保留，新项目会挂上旧项目的历史任务。
UPDATE sqlite_sequence
   SET seq = MAX(seq, COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'app'), 0))
 WHERE name = 'app_rebuild';
INSERT INTO sqlite_sequence (name, seq)
  SELECT 'app_rebuild', seq FROM sqlite_sequence
   WHERE name = 'app' AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'app_rebuild');
DROP TABLE app;
ALTER TABLE app_rebuild RENAME TO app;
CREATE UNIQUE INDEX IF NOT EXISTS idx_app_unit ON app(unit_name);
```

**自增序号迁移要求**（硬要求）：弃旧表之前必须把 `sqlite_sequence` 中 `app` 的 seq 带到 `app_rebuild`（上两条语句缺一不可：前者处理新表已有序号行的情况，后者处理新表尚无序号行的情况）；旧表从未写入过时两条语句自然不生效。缺这一步的重建会使升级前已删除项目的 id 被重新发放。

**带数据升级测试要求**（store 包，沿 `TestMigrate018*` 先例，迁移落地时必须同交）：

| 测试 | 前置数据 | 断言 |
|------|---------|------|
| TestMigrate022PreservesExistingApps | 升级前库（仅迁移 ≤021）中有 3 个应用：preset_fastapi / custom / node_file 各一（覆盖两种运行时），其中一个 id 更大的项目已被删除（序号停在更大值）；各有若干 app_task 行 | 升级后 app 行数不变、既有列逐字段不变；health_url 全为 NULL、health_interval_seconds=30、health_expected_status=200（列定义含 NOT NULL 与缺省值，`pragma_table_info` 断言）；app_task 行数与归属不变；升级后新建项目 id = 已删除项目 id + 1（序号不回落）；新约束生效（间隔 5 / 4000、状态码 99 / 600 的写入被拒；health_url 可为 NULL）；`PRAGMA integrity_check` = ok；schema_migrations 含 022 |
| TestMigrate022KeepsAutoincrementHighWaterMark | ①建过 5 个项目后全部删除再升级；②从未建过项目即升级 | ①升级后新建项目 id=6（已删除项目的 id 不被重新发放）；②空库升级后新建项目 id=1 |
| TestMigrate022Idempotent | 已在 022 的库再次执行迁移 | 无变更、无错误（迁移框架按文件名登记幂等） |

> 说明：本批次为设计阶段，迁移文件与测试随 B/F 代码阶段落地；上表为落地验收口径。迁移 022 不被使用的编号不回收、不复用（D0 §4）。

---

## 增量 v1.4（2026-11-30）：站点删除关系登记（site-mgmt v3.0 跨模块同步）

> 依据 api-site-mgmt.md v3.0（D-24 站点来源判定与面板标记 / D-25 站点删除管线 / D-26 移出管理登记）及其 §1.5 对 app-mgmt 的登记。本节是权威增量；**app-mgmt 逻辑零变更**——无新接口、无接口形状变更、无新错误码、无新枚举、零 DDL。

### A. 关系登记（正文落位：1.5 上下文映射）

| 项 | 内容 |
|----|------|
| 站点来源 | 建站联动（POST /app/site/link → `SiteLinkGateway.CreateReverseProxySite` → site-mgmt `sitesvc.CreateSite`）生成的站点，自 site-mgmt v3.0 起配置文件首行带面板创建标记 `# dougong: site type=reverse_proxy`，在站点管理页归为「面板创建」（site_origin=panel）。本版本之前经建站联动生成的站点无标记，按面板建站命名规则 `dougong-{域名}.conf` 同样归为「面板创建」并标「旧版建站」 |
| 站点删除 | 用户可在网站管理页删除「面板创建」的站点（POST /sites/site/delete，admin）：删除配置文件并重载 nginx，其证书部署一并解除；配置文件内若还有别的站点则 site-mgmt 拒绝并引导先拆分（SITE_017）。**应用本身、服务与档案不受影响**；本模块不参与、不感知该动作 |
| 删除后的呈现 | `GET /app/app/list` 的 `hasSite` 由站点清单实况推导（清单中存在上游含 `127.0.0.1:{listenPort}` 的站点即 true；只读值快照，不持久化）。站点被删除后下次 list 即为 false：应用列表站点列回到「仅本机可访问」、「建站」入口重新可用；面板不自动重建站点、不产生任何应用侧动作。反向代理到同一端口的存量导入站点被「移出管理」后同样不再计入 |
| 解除建站 | app-mgmt **不提供**「解除建站」动作（本模块不持站点引用，D-12）；需要撤除站点时到网站管理页删除。「移出管理」（POST /sites/site/unmanage）只适用于存量导入站点，与建站联动的产物无关 |
| 删除应用 | 行为不变：删除应用不删站点（D-07、⚠️A5），界面提示到站点管理自行处置——该站点为「面板创建」，可在那里删除 |
| 提供方登记 | 原记为「跨模块待同步项」的建站契约提供方登记已由 site-mgmt v3.0 完成（api-site-mgmt.md §5.1：`sitesvc.CreateSite` ← app-mgmt S-61-04）；与本模块消费方命名 `SiteLinkGateway.CreateReverseProxySite` 指同一进程内调用（适配器 internal/service/appmgmt/site_link.go） |

### B. 接口与契约

接口清单（17 个）、权限矩阵、请求与响应形状均不变。仅在接口详情补了两处呈现口径注：

| 接口 | 补注 |
|------|------|
| GET /app/app/list | `hasSite` 为站点清单实况的值快照；站点在网站管理页被删除（或被移出管理）后下次 list 即为 false；不自动重建；清单读取失败仍为 null |
| POST /app/site/link | 站点被删除后可再次发起建站；重复建站的冲突语义不变 |

网关契约 `SiteLinkGateway` 不变：`CreateReverseProxySite` 建站（4.4）；站点存在性经其清单联动查询方法得出 hasSite（实现为 `HasUpstreamSite`，按上游 `127.0.0.1:{port}` 匹配，internal/service/appmgmt/site_link.go）。

---

## 增量 v1.5（2026-11-30）：服务日志可见范围同步（用户裁决 1 跨模块口径同步）

> 依据用户裁决 1（2026-11-30，服务日志对只读角色的可见范围）与 api-service-mgmt.md v1.2（D-12）、prd-service-mgmt.md v1.2（FR-10 ⑥）。本节是权威增量；**app-mgmt 逻辑零变更**——无新接口、无接口形状变更、无新错误码、无新枚举、零 DDL；常量 `APP_UNIT_PREFIX` 不变。

### A. 口径（正文落位：1.3 D-11 / 1.5 / 3.3）

| 项 | 内容 |
|----|------|
| 结论 | **应用单元日志同样仅管理员可经服务日志接口查看**：面板托管应用的运行日志，无论从应用管理（GET /app/log/tail，v1.6 订正路径）还是服务管理（service-mgmt GET /services/unit/logs）进入，都只有管理员能读 |
| 对方侧规则 | service-mgmt 的服务日志接口对 admin、readonly 开放；readonly 请求名称以 `dougong-app-` 开头的单元（即本模块 APP_UNIT_PREFIX 派生的单元名 `dougong-app-{name}.service`）时，由其服务层拒绝——复用 account-auth 角色边界码 AUTH_008（不新增错误码），判定先于存在性校验，实时跟随的每次续取同样受限 |
| 不变的部分 | 应用单元在服务管理清单中对两角色仍如实可见、运行状态与属性两角色同等可看（⚠️A12 不变）；本模块 GET /app/log/tail（v1.6 订正路径）的 admin 专属不变（⚠️A8）；Node 应用的日志走 PM2 日志文件（D-11 既有口径），不经系统日志单元可读，不受此规则影响 |
| 前缀一致性 | 两侧各持一份同值前缀常量：本模块 `APP_UNIT_PREFIX`（代码 appmgmt.UnitPrefix）、service-mgmt `APP_UNIT_PREFIX`（代码 servicemgmt.AppUnitPrefix）；对方生产代码不 import 本模块，同值由其跨包测试锁定；若本模块调整单元命名前缀，需同步通知 service-mgmt（跨模块待同步项，见本节 C） |

### B. 接口与契约

接口清单（17 个）、权限矩阵、请求与响应形状均不变。D-11 / 1.5 / 3.3 各补一句同口径说明。

### C. 跨模块同步约定

- 本模块若调整单元命名前缀（APP_UNIT_PREFIX）或新增非 systemd 单元形态的日志通道，需同步 service-mgmt 的日志可见范围守卫（api-service-mgmt.md D-12）。

---

## 增量 v1.6（2026-11-30）：应用日志接口路径订正（M2 三段式口径）

> 依据用户裁决（2026-11-30，批3 范围外发现 1：GET /app/log 为两段式）。本节是权威增量；**仅接口路径变更**——请求参数、响应形状、权限（admin 专属 ⚠️A8）均不变；接口数 17 不变、无新错误码、无新枚举、零 DDL。

### A. 路径订正

| 项 | 内容 |
|----|------|
| 旧路径 | `GET /app/log`（「域/资源」两段——域 app、资源 log；v1.0 生成时机械自检 M2 误记为三段式） |
| 新路径 | **`GET /app/log/tail`**（「域/资源/动作」三段——资源 log、动作 tail，与处理器语义 logTail 一致；保留 log 作为独立资源，便于后续同资源增动作而不必再造复合动作名） |
| 兼容 | **不留旧路径、不做兼容跳转**：前后端同版本发布（前端 `frontend/src/api/app.ts` 的日志请求常量同步改为 `/app/log/tail`）；旧路径请求按未注册路由返回 404 |
| 定名备选 | 另一候选 `GET /app/app/log`（与 /app/app/env 同族）未采用：会把「日志」并入 app 资源的动作集，与 3.1 声明的资源单数清单（含 log）不一致，且 v1.2 增量节曾误写该形态，易与订正前后的文档混淆 |

### B. 同步落位

3.1 路径格式说明、1.3 D-11、3.3 权限矩阵、4.3 接口清单与接口详情、5.1 对外服务清单、机械自检记录 M2 行；文末「增量 v1.2」A 表该行（初版误写为 /app/app/log）与「增量 v1.5」两处路径提及；PageSpec admin v1.4（appLogGet 路径）与 readonly v1.4（负空间行路径标注）。

### C. 不受影响的接口

健康检查 `POST /app/app/health`、服务操作 `/app/service/{verb}`（路径段承载动作，沿 env-mgmt 先例）、建站 `POST /app/site/link` 等其余 16 个接口均为三段式，本节零变更；订正后全模块 17/17 三段式。

## 增量 v1.7（2026-12-19）：一键部署应用目录（/app/deploy 子资源）

> 依据 prd-app-mgmt.md v1.6（FR-14~16）、application-arch-app-mgmt.md v2.3、d0-clarification-oneclick-2026-12-19.md。**接口 17→25**（既有 `/app` 17 个不变，新增 `/app/deploy/*` 8 个——统一收在既有 `/app` 前缀内，域 `app`/资源 `deploy`/动作段 8 个，全部三段式 `/{domain}/{resource}/{action}`，不新增第二前缀）；**表 +1**（quick_deploy_app，迁移 035）；**错误码 +12**（QD_001~QD_012，QD 段沿用 v0.8 既有代号并补齐）；**枚举 +1**（deploy_app_status 入池）；**审计动作码 +3**（quick_deploy_app_created / quick_deploy_app_operated / quick_deploy_app_removed → 字典 177→180）；零配置键。替代 v0.8 未登记的 `/deploy/templates` 与 `/deploy/up`（不留旧路径，前后端同版本发布）。

### A. 接口清单与权限矩阵（/app/deploy 8 个）

| Action | Method | Path | admin | readonly | CSRF | 说明 |
|--------|--------|------|-------|----------|------|------|
| deployTemplateList | GET | /app/deploy/templates | ✓ | ✓ | — | 内置应用模板目录（8 个，固定顺序） |
| deployAppList | GET | /app/deploy/apps | ✓ | ✓ | — | 已部署应用清单 + 实时状态 |
| deployAppLogs | GET | /app/deploy/logs | ✓ | ✓ | — | 已部署应用日志尾部（两角色可看，ADR-018） |
| deployAppCreate | POST | /app/deploy/create | ✓ | ✗（AUTH_008） | ✓ | 一键部署应用（含建库/建站/启动/登记） |
| deployAppStart | POST | /app/deploy/start | ✓ | ✗（AUTH_008） | ✓ | 启动已部署应用（compose up -d） |
| deployAppStop | POST | /app/deploy/stop | ✓ | ✗（AUTH_008） | ✓ | 停止已部署应用（compose stop，保留容器与数据） |
| deployAppRestart | POST | /app/deploy/restart | ✓ | ✗（AUTH_008） | ✓ | 重启已部署应用（compose restart） |
| deployAppRemove | POST | /app/deploy/remove | ✓ | ✗（AUTH_008） | ✓ | 移除已部署应用（可选删除数据） |

### B. 结构与逐接口规格

**DeployTemplateItem**：`{id, name, summary, description, category, image, containerPort, defaultHostPort, requiresDatabase, databaseEngine}`；`category ∈ {blog, cloud, code, knowledge}`；`databaseEngine ∈ {"", "mysql"}`（`requiresDatabase=true` 时 "mysql" 表示 MySQL/MariaDB 族）。

**内置模板表（固定顺序）**：

| id | name | category | image | containerPort | defaultHostPort | requiresDatabase |
|----|------|----------|-------|---------------|-----------------|------------------|
| wordpress | WordPress | blog | wordpress:6-apache | 80 | 8080 | true |
| cloudreve | Cloudreve | cloud | cloudreve/cloudreve:3.8.3 | 5212 | 5212 | false |
| halo | Halo | blog | halohub/halo:2.20 | 8090 | 8090 | false |
| typecho | Typecho | blog | joyqi/typecho:1.2.1-php8.2-apache | 80 | 8081 | true |
| alist | Alist | cloud | xhofe/alist:v3.44.0 | 5244 | 5244 | false |
| gitea | Gitea | code | gitea/gitea:1.23 | 3000 | 3000 | false |
| wikijs | Wiki.js | knowledge | requarks/wiki:2 | 3000 | 3001 | false |
| nextcloud | Nextcloud | cloud | nextcloud:30-apache | 80 | 8082 | true |

- **GET /app/deploy/templates**：无参；data=`{items: DeployTemplateItem[]}`。两角色；零外呼。
- **DeployedAppItem**：`{project, templateId, templateName, directory, hostPort, domain, https, siteId, dbInstanceId: int64|null, dbName, dbUser, status, containers:{total,running}, accessUrl, createdBy, createdAt}`；`status ∈ deploy_app_status {running, partial, stopped, missing, unavailable}`；`accessUrl`：domain 非空时 `http(s)://<domain>`（https 按记录布尔），否则空串（前端显示 `http://<当前主机>:<port>`）；`templateName` 按 templateId 映射（未知 id 原样回显）；列表不含任何密码。
- **GET /app/deploy/apps**：无参；data=`{items: DeployedAppItem[], generatedAt}`；按 createdAt 倒序；记录来自 quick_deploy_app，状态实时合并 ComposeRunner.ListProjectFacts：daemon 读取失败则全部项 status=unavailable；有记录但无 compose 项目或安装目录/编排文件缺失 → missing；项目容器全 running → running；部分 running → partial；无 running（含全 exited/created/paused? paused 不算 running）→ stopped。
- **GET /app/deploy/logs**：query `project`（必填）、`tail`（缺省 500，1~2000，越界 AUTH_012）；记录不存在 QD_007；两角色；data=`{lines: string[], generatedAt}`；项目不存在或未运行返回 `lines: []`（不报错）；经 ComposeRunner.Logs 聚合。
- **POST /app/deploy/create**：req=`{templateId, directory, hostPort, domain?, https?, dbInstanceId?, memoryLimitMb?, cpuLimit?}`。校验（顺序）：模板存在（QD_001）→ 目录合法（QD_002：非空、绝对路径、非根、非面板数据目录及其子目录；不存在则将被创建）→ hostPort 1~65535（QD_003）→ 项目名 = 目录基名匹配 `^[a-z0-9][a-z0-9-]{0,63}$` 且 quick_deploy_app.project 无记录、目录无 foreign compose / 非本面板 compose（QD_004）→ domain 非空时域名形态合法（QD_011），https=true 要求 domain 非空（QD_011）→ memoryLimitMb 64~1048576、cpuLimit 0.1~64（AUTH_012 fields）→ requiresDatabase 时 dbInstanceId 必填且经 database-mgmt 校验为已装可达且凭据就绪的 mysql/mariadb 实例（QD_008）。执行编排：①需要数据库→调用 database-mgmt：CreateDatabase(`qd_<slug>`, charset=utf8mb4) / CreateDBUser(user `qd_<slug>`, host `%`, 随机 24 位密码) / GrantDBUser(level=all)；②创建安装目录（MkdirAll 0755，记录本次新建）→ 写 `docker-compose.yml`（0600，含 `# dougong-quick-deploy` 首行与 `# template=<id>`；service `app`；镜像、端口 `"{hostPort}:{containerPort}"`、restart unless-stopped、bind 卷 `./data:...` 按模板；需要数据库时 env 用 `host.docker.internal:<端口>` 与库名/用户/密码并加 `extra_hosts: host.docker.internal:host-gateway`；Nextcloud 加 `NEXTCLOUD_ADMIN_USER=admin` 与随机密码 env、`NEXTCLOUD_TRUSTED_DOMAINS`；可选 `mem_limit: "{n}m"`、`cpus: "<n>"`）→ ③ComposeRunner.Run(up)（失败 QD_005 / QD_006）→ ④domain 非空：site-mgmt CreateSite（reverse_proxy、listen 80、serverNames=[domain]、upstream `127.0.0.1:<hostPort>`、websocket true）失败→QD_010；https=true：site-mgmt CertList 找覆盖 domain 的 valid/expiring_soon 证书→找到则 UpdateSite 补 `443 ssl` 监听 + CertDeploy（失败→warning https_attach_failed 保持 HTTP）；无可用→warning https_no_certificate→ ⑤插入 quick_deploy_app 记录 → ⑥审计 quick_deploy_app_created。任一步失败尽力回滚本次新建（ComposeRunner down、DeleteSite、DeleteDBUser/DeleteDatabase 反向、删新建目录/编排文件），回滚失败记日志，返回主错误。响应 data=`{app: DeployedAppItem, credentials: {database?: {host, port, name, user, password}, admin?: {username, password}}, warnings: [{kind, message}]}`；`database.host="host.docker.internal"`（提示容器内连接地址）、`port` 为实例端口；`admin` 仅 Nextcloud 返回；凭证不落库、不写审计。
- **POST /app/deploy/start | stop | restart**：req=`{project}`；记录不存在 QD_007；按记录 directory/configFile 组 fact 执行 ComposeRunner.Run（up / stop / restart）；ComposeRunner 不可用 QD_006，ErrBusy/ExecError→QD_005 data.reason；成功后审计 quick_deploy_app_operated(detail={project, action})；响应 data=`{project, action, done:true}`。
- **POST /app/deploy/remove**：req=`{project, deleteData?: bool（默认 false）}`；记录不存在 QD_007；执行：ComposeRunner.Run(down)（项目/容器不存在视为已清理；其它错误 QD_012）→ siteId 非空时 site-mgmt DeleteSite（站点不存在视为已清理；其它错误 QD_012，记录保留）→ deleteData=true：若 dbInstanceId/dbName 非空调 database-mgmt DeleteDBUser + DeleteDatabase（不存在视为已清理；错误 QD_009 记录保留）；递归删除安装目录（路径安全校验：绝对路径、非根、非面板数据目录、基名=project；不存在视为已清理；错误 QD_012 记录保留）→ 删除 quick_deploy_app 记录 → 审计 quick_deploy_app_removed(detail={project, deleteData, siteId, dbName})；响应 data=`{project, removed:true, dataDeleted: bool, siteRemoved: bool, databaseRemoved: bool}`。deleteData=false 时保留安装目录与数据库（仅停容器、删站点、删记录）。

### C. 错误码（QD 段；全部双语）

| 码 | 符号 | 说明 |
|----|------|------|
| QD_001 | TEMPLATE_NOT_FOUND | 没有这个模板 |
| QD_002 | DEPLOY_DIR_INVALID | 安装目录不可用（data.reason：空/非绝对路径/根目录/面板数据目录/存在非目录等） |
| QD_003 | HOST_PORT_INVALID | 宿主机端口不合法（1~65535 整数） |
| QD_004 | DEPLOY_CONFLICT | 目录或项目已被占用（已有同项目部署记录 / 目录含原有编排文件 / 已有非面板 docker-compose.yml；data.reason） |
| QD_005 | COMPOSE_FAILED | 应用启动或操作失败（data.reason：compose 错误首行/互斥繁忙） |
| QD_006 | COMPOSE_UNAVAILABLE | 本机不能执行 docker compose（data.reason） |
| QD_007 | APP_NOT_FOUND | 应用不存在（project 无记录） |
| QD_008 | DATABASE_UNAVAILABLE | 数据库实例不可用（未选/不存在/非 MySQL 或 MariaDB/未配置登录信息/不可达，data.reason） |
| QD_009 | DATABASE_PROVISION_FAILED | 应用数据库操作失败（建库/建用户/授权/删除失败，data.reason 含上游原因） |
| QD_010 | SITE_LINK_FAILED | 自动建站失败（data.reason：site-mgmt 错误原因） |
| QD_011 | DOMAIN_INVALID | 域名不合法（格式非法或 https=true 但域名为空） |
| QD_012 | APP_REMOVE_FAILED | 移除已部署应用失败（compose/站点/目录清理失败，data.reason；记录保留可重试） |

### D. 表 DDL（迁移 035_quick_deploy_app.sql）

```sql
CREATE TABLE quick_deploy_app (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  project       TEXT    NOT NULL UNIQUE,
  template_id   TEXT    NOT NULL,
  directory     TEXT    NOT NULL,
  host_port     INTEGER NOT NULL,
  domain        TEXT    NOT NULL DEFAULT '',
  https         INTEGER NOT NULL DEFAULT 0,
  site_id       TEXT    NOT NULL DEFAULT '',
  db_instance_id INTEGER,
  db_name       TEXT    NOT NULL DEFAULT '',
  db_user       TEXT    NOT NULL DEFAULT '',
  created_by    TEXT    NOT NULL,
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL
);
CREATE INDEX idx_quick_deploy_app_created ON quick_deploy_app(created_at);
```
不存任何密码；`https` 为 0/1 布尔；无外键（dbInstanceId 弱引用）。

### E. 枚举 / 审计

- 枚举池新增 `deploy_app_status`（running | partial | stopped | missing | unavailable）——见 04-business-enum.md；池 S8 引用清单 +1。
- 审计动作码 +3（字典 177→180，api-account-auth.md v2.8）：`quick_deploy_app_created`=部署应用、`quick_deploy_app_operated`=操作已部署应用（detail={project, action}）、`quick_deploy_app_removed`=移除已部署应用；detail 均不含密码。
- 图标/菜单：菜单沿用既有 `quick-deploy`（「一键部署」/deploy，order 820，两角色可见）；不新增菜单行。

### F. 跨模块 OHS 与装配

| 契约 | 消费方 | 提供方 | 方法/语义 |
|------|--------|--------|-----------|
| AppDatabaseProvisioner（进程内） | app-mgmt quickdeploy | database-mgmt 既有公开服务方法（adapter 在 app-mgmt） | 实例校验（存在、engine∈mysql/mariadb、可达、凭据已配，返回端口）；Provision：CreateDatabase/CreateDBUser(host=%)/GrantDBUser(all)；Drop：DeleteDBUser + DeleteDatabase（不存在视为成功）；审计沿用 dbmgmt 既有动作；登记见 api-database-mgmt.md v2.9 |
| AutoSiteGateway（进程内） | app-mgmt quickdeploy | site-mgmt 既有公开服务方法（adapter 在 app-mgmt） | CreateSite(reverse_proxy, listen 80, upstream 127.0.0.1:<port>, websocket=true) / CertList + UpdateSite(+443 ssl) + CertDeploy（HTTPS 复用）/ DeleteSite（不存在视为成功）；无新 site-mgmt HTTP；登记见 api-site-mgmt.md v3.4 |
| ComposeRunner（进程内） | app-mgmt quickdeploy | dockerx.ComposeRunner（main 装配，既有适配器） | Run(up/stop/restart/down)、ListProjectFacts、Logs |
| 仓储 | app-mgmt quickdeploy | store 层 quick_deploy_app repo（新增，SQL 只在 store） | Crud/ListByProject 等 |

main 装配：`NewQuickDeploy(composeRunner, dbAdapter, siteAdapter, store, auditSvc)`（具体构造签名实现定；adapter 编译期断言满足 quickdeploy 定义接口）。

### G. 机械自检 M1~M5

- M1：8 个新路径全部 `/app/deploy/{action}` 三段式（域 app / 资源 deploy / 动作段；与既有 /app 17 个合计 25 个，零四段、单前缀 /app）；旧 v0.8 的 `/deploy/templates`、`/deploy/up` 删除不留（页面路由 `/deploy` 不变）。
- M2：权限矩阵 8/8 覆盖（3 GET 两角色 + 5 POST admin+CSRF）；readonly 对 5 个写 Action AUTH_008。
- M3：新增枚举 deploy_app_status 入池（04-business-enum.md）；其余引用沿用 db_engine 等池内枚举，无未入池值。
- M4：无占位符残留；模板 id/错误码/字段名以本文为准。
- M5：changelog/版本头齐备（v1.7）。

## 增量 v1.8（2026-12-21）：v0.8.1 B2 一键部署增强（自定义模板 / 配置修改 / 升级 / 备份 / 更多内置模板）

> 依据 prd-app-mgmt.md v1.7 4.5 节 FR-14~21 / ⚠️A15（设计默认、用户 2026-12-21 已确认；prd 第九部分待复核清单 7 项）、domain-model.md v1.34、api-docker-mgmt.md（ComposeRunner 既有契约）、api-database-mgmt.md §4.10 / §5.1（DumpStream）、api-site-mgmt.md v3.5 与 d0-clarification-v081-2026-12-20.md §1.1 第 1 项 / §3「一键部署」。本节是权威增量；第 1 / 3 / 4 / 5 / 6 章相关行已同步（标 **v1.8**）。ADR-039 为设计默认，~~**待用户复核**~~ **用户 2026-12-21 已确认**（Gate 1 报告 05-reports/gate1-v081-B2-2026-12-20.md 第七节第 1 项）。**接口 25→36**（/app/deploy 由 8 个增至 19 个，全部 `/app/deploy/{action}` 三段式）；**表 +2**（deploy_template 迁移 041；deploy_app_task + deploy_app_backup 迁移 042）+ **补列 ×1**（quick_deploy_app +image / +memory_limit_mb / +cpu_limit，迁移 043）；**错误码 +8**（QD_013~020，QD 段 12→20）；**枚举 +2**（deploy_template_source、deploy_app_task_action）；**审计 +7**；零新配置键；不做远端商店。

### A. 接口清单与权限矩阵（/app/deploy 新增 11 个）

| Action | Method | Path | admin | readonly | CSRF | 说明 |
|--------|--------|------|-------|----------|------|------|
| deployTemplateCreate | POST | /app/deploy/template-create | ✓ | ✗（AUTH_008） | ✓ | 新建自定义模板（保存校验链 + 安全守卫；D-23） |
| deployTemplateUpdate | POST | /app/deploy/template-update | ✓ | ✗（AUTH_008） | ✓ | 编辑自定义模板（slug 不可改；重新走校验链） |
| deployTemplateDelete | POST | /app/deploy/template-delete | ✓ | ✗（AUTH_008） | ✓ | 删除自定义模板（被引用 → QD_015） |
| deployAppUpdate | POST | /app/deploy/update | ✓ | ✗（AUTH_008） | ✓ | 已部署应用配置修改（同步：编排参数重写 → up 重建 → 域名同步站点；D-25） |
| deployAppUpgrade | POST | /app/deploy/upgrade | ✓ | ✗（AUTH_008） | ✓ | 升级（异步任务：pull → 改写 image → up → 回写；D-26） |
| deployAppBackup | POST | /app/deploy/backup | ✓ | ✗（AUTH_008） | ✓ | 备份（异步任务：manifest + 编排 + 可选 data/ + 可选 database.sql；D-27） |
| deployAppBackups | GET | /app/deploy/backups | ✓ | ✓ | — | 备份记录清单（query project?；D-27 ⑤） |
| deployAppBackupDelete | POST | /app/deploy/backup-delete | ✓ | ✗（AUTH_008） | ✓ | 删除备份（归档文件 + 记录；D-27 ⑦） |
| deployAppBackupDownload | GET | /app/deploy/backup-download | ✓ | ✗（仅管理员——归档内编排含库密码） | —（GET） | 流式下载备份归档（QD_017；D-27 ⑥） |
| deployAppTaskList | GET | /app/deploy/task-list | ✓ | ✓ | — | 升级 / 备份任务台账（最近 100 条；D-28） |
| deployAppTaskDetail | GET | /app/deploy/task-detail | ✓ | ✓ | — | 任务详情（输出尾部 + 关联备份；D-28） |

既有接口 additive 变更（形状不变）：`GET /app/deploy/templates`（16 内置 + 自定义；条目 +source / composeContent，query +category?）；`POST /app/deploy/create`（自定义模板 + 占位符替换 + credentials.admin + 记录 image）；`GET /app/deploy/apps`（条目 +image / templateImage / upgradeAvailable / runningTaskId / memoryLimitMb / cpuLimit）；`POST /app/deploy/{start,stop,restart,remove}`（在途任务存在 → QD_016）。

### B. 结构与逐接口规格

**DeployTemplateItem（v1.8）**：`{id, name, summary, description, category, image, containerPort, defaultHostPort, requiresDatabase, databaseEngine, source, composeContent?}`；`source ∈ deploy_template_source {builtin, custom}`；内置模板无 composeContent、`id` 为内置 id；自定义模板 `id = slug`、`composeContent` 为 compose 原文、`summary` 由 description 首行派生（≤120 字符）；`category ∈ {blog, cloud, code, knowledge, tools, custom}`。

**内置模板表（v1.8 新增 8 个，接在 v1.7 的 8 个之后；镜像标签为设计取值、实现期联网核对）**：

| id | name | category | image | containerPort | defaultHostPort | requiresDatabase | 数据路径（单路径） |
|----|------|----------|-------|---------------|-----------------|------------------|-------------------|
| uptime-kuma | Uptime Kuma | tools | louislam/uptime-kuma:1 | 3001 | 3003 | false | /data |
| vaultwarden | Vaultwarden | tools | vaultwarden/server:1 | 80 | 8083 | false | /data |
| n8n | n8n | tools | n8nio/n8n:1 | 5678 | 5678 | false | /home/node/.n8n |
| ghost | Ghost | blog | ghost:5-alpine | 2368 | 2368 | false | /var/lib/ghost/content |
| memos | Memos | tools | usememos/memos:stable | 5230 | 5230 | false | /var/opt/memos |
| syncthing | Syncthing | tools | syncthing/syncthing:1 | 8384 | 8384 | false | /config |
| nocodb | NocoDB | tools | nocodb/nocodb:latest | 8080 | 8084 | false | /usr/app/data |
| freshrss | FreshRSS | tools | freshrss/freshrss:latest | 80 | 8085 | false | /var/www/FreshRSS/data |

（多数据路径模板首批不纳入——现渲染器把全部数据路径映射到同一目录，D-22。）

- **GET /app/deploy/templates**：query `{category?}`；data=`{items: DeployTemplateItem[]}`（内置 16 个固定顺序在前、自定义模板按 created_at 倒序在后）；两角色；零外呼。
- **POST /app/deploy/template-create**：req `{slug, name, description?, category?, containerPort, defaultHostPort, requiresDatabase, databaseEngine?, image?, composeContent}`；校验链见 D-23；响应 data=`{template: DeployTemplateItem}`；审计 deploy_template_created（detail={slug, name}）。
- **POST /app/deploy/template-update**：req 同 create（slug 作为寻址键、不可改）；slug 不存在 → QD_001（data.kind=custom）；响应 data=`{template: DeployTemplateItem}`；审计 deploy_template_updated。
- **POST /app/deploy/template-delete**：req `{slug}`；内置模板 id → QD_013 data.reason=builtin；被引用 → QD_015 data.apps[]；响应 data=`{slug, deleted:true}`；审计 deploy_template_deleted。
- **DeployedAppItem（v1.8 additive）**：+`image`（记录部署镜像，空串=未知）、`templateImage`（模板当前镜像；未知/空串）、`upgradeAvailable:boolean`（`templateImage ≠ "" ∧ templateImage ≠ image`）、`runningTaskId: number|null`、`memoryLimitMb: number|null`（0→null）、`cpuLimit: string|null`（空串→null）。
- **POST /app/deploy/create（v1.8 增项）**：templateId 可为内置 id 或自定义 slug；自定义模板按 D-24 替换 9 个占位符后写编排；`credentials.admin` 在 `{{ADMIN_PASSWORD}}` 出现时返回（`{username:"admin", password}`）；记录 `image` = 模板当前镜像（自定义模板取其 `image` 字段）。
- **POST /app/deploy/update**：req `{project, hostPort?, domain?, https?, memoryLimitMb?, cpuLimit?}`；校验 / 执行 / 失败语义见 D-25；响应 data=`{project, changed:[字段名], warnings:[{kind, message}], siteId: string|null, updatedAt}`；审计 quick_deploy_app_updated。
- **POST /app/deploy/upgrade**：req `{project}`；校验记录存在（QD_007）→ 无在途（QD_016）→ 创建任务（pending）；响应 data=`{taskId, action:"upgrade"}`；执行链见 D-26；审计 quick_deploy_app_upgraded（发起时）。
- **POST /app/deploy/backup**：req `{project, includeData?: boolean（默认 false）}`；校验记录存在（QD_007）→ 无在途（QD_016）→ 备份根目录可写（否则 QD_020 data.reason=backup_root_unwritable）→ 创建任务 + 备份记录（running）；响应 data=`{taskId, backupId, action:"backup"}`；执行链见 D-27；审计 quick_deploy_app_backed_up（发起时）。
- **GET /app/deploy/backups**：query `{project?}`；data=`{items:[{id, project, taskId, fileName, sizeBytes, hasData, hasDatabase, status, createdBy, createdAt}], generatedAt}`（created_at 倒序；fileName=归档文件名，不下发绝对路径）。
- **GET /app/deploy/backup-download**：query `{backupId}`；记录不存在 / 未成功 / 归档文件缺失 → QD_017；响应为文件流（`Content-Type: application/gzip`、`Content-Disposition: attachment; filename="<归档文件名>"`）；仅管理员；不写审计。
- **POST /app/deploy/backup-delete**：req `{backupId}`；记录不存在 → QD_017；先删归档文件（不存在视为已清理）再删记录；响应 data=`{backupId, deleted:true}`；审计 quick_deploy_app_backup_deleted。
- **GET /app/deploy/task-list**：query `{project?, action?, status?, page?, pageSize?}`；data=`{items:[{id, project, action, status, requestedBy, createdAt, startedAt, finishedAt, errorCode, reason, durationMs}], total}`（created_at 倒序；最多 100 条）。
- **GET /app/deploy/task-detail**：query `{taskId}`（不存在 → APP_008，data.kind="deploy"）；data=`{...list 项全字段, outputTail, backup?: {backupId, fileName, sizeBytes}}`。

### C. 错误码（QD 段新增 8 个；QD 段 12→20，全模块 3.4 表已登记）

| 码 | 符号 | 说明 |
|----|------|------|
| QD_013 | TEMPLATE_CONTENT_INVALID | 自定义模板内容未通过保存校验（data.reason：syntax / docker_unavailable / placeholder / guard / builtin；可附 data.detail / data.hits[]） |
| QD_014 | TEMPLATE_ID_CONFLICT | 模板标识与内置模板 id 或既有自定义模板重名（data.slug） |
| QD_015 | TEMPLATE_IN_USE | 模板仍被已部署应用引用，不能删除（data.apps[]） |
| QD_016 | APP_TASK_IN_FLIGHT | 该应用已有在途任务，或任务在途期间不可执行该操作（data={taskId, action}） |
| QD_017 | BACKUP_NOT_FOUND | 备份记录不存在，或未成功、归档文件缺失（data.backupId） |
| QD_018 | APP_UPDATE_FAILED | 配置修改后重建失败（编排已写入、记录保留、可重试；data.reason） |
| QD_019 | APP_UPGRADE_FAILED | 升级任务失败写入 deploy_app_task.error_code 的分类码（异步终态分类；reason ∈ pull_failed / rebuild_failed / port_conflict / compose_unavailable / compose_marker_missing / timeout） |
| QD_020 | APP_BACKUP_FAILED | 备份任务失败写入 deploy_app_task.error_code 的分类码（异步终态分类；发起前根目录不可写同步返回 data.reason=backup_root_unwritable；reason ∈ write_failed / dump_failed / archive_failed / timeout） |

### D. 表与迁移（041~043）

逐列 DDL 见 5.3「v1.8 增量 DDL」段（041_deploy_template.sql / 042_deploy_app_task.sql〔两张表〕/ 043_quick_deploy_app_enhance.sql）。要点：deploy_template.slug UNIQUE、compose_content 明文；deploy_app_task 部分唯一索引 `idx_deploy_app_task_inflight (project) WHERE status IN ('pending','running')` 承载同应用在途互斥；deploy_app_backup.file_path 可空 + 部分唯一索引（非 NULL 时唯一）；quick_deploy_app 三列 ADD COLUMN 带默认值（既有行空串 / 0 / 空串=未知）。

**升级测试要求**：①预置已迁移至 039 且含 quick_deploy_app 行的库 → 执行 Migrate → 断言三新表存在、约束与索引如 DDL、quick_deploy_app 既有行 image='' / memory_limit_mb=0 / cpu_limit=''、既有行数与逐字段不变、schema_migrations 含 041 / 042 / 043 三个版本号、重复执行幂等；②部分唯一索引：对同 project 插入第二条 pending/running deploy_app_task 报 UNIQUE 违例（终态后可再插入）；③deploy_app_backup 两条 file_path=NULL 的记录允许并存、两条相同非空 file_path 报 UNIQUE 违例；④迁移号接力：036~039 v0.8.1 B1 / 040 env-mgmt / 041~043 app-mgmt，后续批次自 044 起。

### E. 枚举 / 审计

- 枚举池新增（04-business-enum.md）：`deploy_template_source`（builtin | custom）、`deploy_app_task_action`（upgrade | backup）；`app_task_status` 池行注记承载表 1→3（app_task / deploy_app_task / deploy_app_backup〔三值〕——零新状态机定义）。模板分类 `blog/cloud/code/knowledge/tools/custom` 为编译期目录键不入池。
- 审计动作码 +7（category=change；登记 api-account-auth.md §3.4 字典 v2.10，199→212 的组成部分）：`deploy_template_created` / `deploy_template_updated` / `deploy_template_deleted`（detail={slug, name}，不含 compose 全文）、`quick_deploy_app_updated`（detail={project, changed[]}）、`quick_deploy_app_upgraded`（detail={project, taskId, fromImage, toImage}）、`quick_deploy_app_backed_up`（detail={project, taskId, includeData}）、`quick_deploy_app_backup_deleted`（detail={project, backupId}）——均不含密码。
- 备份下载不写审计（只读数据导出、管理员专属；数据出口径审计列为待复核，prd-app-mgmt.md 待复核清单）。

### F. 跨模块 OHS 与装配

| 契约 | 消费方 | 提供方 | 方法 / 语义 |
|------|--------|--------|-----------|
| ComposeRunner（进程内共享适配器，v1.7 既有；v1.8 +2 方法） | app-mgmt quickdeploy | dockerx.ComposeRunner（main 装配） | 既有 Run(up/stop/restart/down)、ListProjectFacts、Logs；**+Pull(ctx, project)（`docker compose pull`）与 +ConfigCheck(ctx, composeYAML)（`docker compose -f - config -q`，标准输入零落盘）**——compose 动词 pull 不入 compose_action 枚举池（api-docker-mgmt.md 补登记，不升版本） |
| DumpStreamer.DumpStream（进程内 OHS，v1.8 新增消费） | app-mgmt quickdeploy | database-mgmt（既有公开服务方法，提供方登记 api-database-mgmt.md §4.10 / §5.1） | `DumpStream(ctx, instanceID, database) (io.ReadCloser, error)`——应用备份 `database.sql` 来源（D-27）；凭据值不进入本域；调用方负责 Close |
| AutoSiteGateway（进程内，v1.7 既有） | app-mgmt quickdeploy | site-mgmt 既有服务方法（api-site-mgmt.md v3.5） | CreateSite / UpdateSite / CertList / CertDeploy / DeleteSite——v1.8 配置修改的域名变化同步复用（D-25） |
| 仓储（v1.8 新增） | app-mgmt quickdeploy | store 层（SQL 仅 in store） | deploy_template / deploy_app_task / deploy_app_backup 三 repo；quick_deploy_app repo 扩展（UpdateImage / UpdateParams / ListByTemplate） |

main 装配：`NewQuickDeploy(composeRunner, dbAdapter, siteAdapter, store, auditSvc)` 不变（DumpStreamer 随 dbAdapter 暴露；DeployTaskWorker 由 quickdeploy 自有 goroutine + wg 编排，启动恢复扫描两表）。

### G. 机械自检 M1~M5

- M1：11 个新路径全部 `/app/deploy/{action}` 三段式（与既有 /app 25 个合计 36 个，零四段、单前缀 /app）。
- M2：权限矩阵 11/11 覆盖（4 GET 中 3 个两角色 + 1 个 admin 专属〔backup-download〕；7 POST admin+CSRF）；readonly 对 7 个写 Action 与 backup-download 越界 AUTH_008。
- M3：新增枚举 deploy_template_source / deploy_app_task_action 入池（04-business-enum.md），app_task_status 池行注记承载表 1→3；其余引用沿用池内枚举。
- M4：无占位符残留（🔒 章节与增量节无 TODO / {按需填写}）；模板 id / 错误码 / 字段名以本文为准。
- M5：changelog 6.1 含 v1.8 行（并补登 v1.7 行）、6.2 / 6.3 在位；版本头 v1.8。

## 增量 v1.10（2026-12-25）：migration 跨模块契约登记（B.2-7）

> 依据 api-migration.md v1.0（D-07 / §4.5 B.2-7）与 D1 AA 附录B.2；2026-12-25 用户拍板（Gate 1 W-05）同步登记。本节为权威增量（1.5 / 3.2 / 5.1 的 migration 提供登记以本节为准）；**零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举**。

### A. Node 项目接管登记 OHS（B.2-7）

- **契约（提供方登记，迁移侧消费）**：`NodeProjectAdopter { AdoptNodeProject(ctx, BtNodeProject) (NodeProjectAdoptionResult, error); ReleaseNodeProjectAdoption(ctx, name string) error }`
- `BtNodeProject{Name, ProjectDir, NodeVersion, StartCommand string, Port int, Domains []string, PM2ProcessName string}`（宝塔 Node 项目管理器项目：项目目录、Node 版本、启动方式/PM2 进程、端口与反代域名）。
- 语义：登记为 app-mgmt 的 Node 项目档案并接管既有 PM2 进程（不重复启动、不重装依赖）；PM2 不可识别/进程不存在 → 需人工（结果如实）；幂等（同名项目已登记则跳过或按规则更新）；`ReleaseNodeProjectAdoption` 仅撤销本次登记（保守不删项目目录、不停已确认既有进程）。
- 调用点：迁移 apply 阶段① Node 项目接管登记；迁移回滚撤销本次登记。
