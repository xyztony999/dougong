# 斗拱面板 应用管理（app-mgmt）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.7 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-19（v1.7 interface_added / table_added / enum_added / rule_added：一键部署应用目录增量——新增 /deploy 第二接口前缀 8 接口（deployTemplateList/deployAppList/deployAppLogs 两角色 + deployAppCreate/Start/Stop/Restart/Remove admin+CSRF），接口 17→25；迁移 035 quick_deploy_app；错误码 QD_001~012；枚举 deploy_app_status；审计动作码 +3 字典 177→180；模板 8 个；详见增量 v1.7）；2026-11-30（v1.6 接口路径订正（M2 三段式口径）：应用日志接口由两段式 GET /app/log 订正为 **GET /app/log/tail**，前后端同版本发布、旧路径不留；3.3 矩阵 / 接口清单 / 接口详情 / 5.1 / D-11 与 v1.2、v1.5 增量节一并同步；接口数 17 不变、请求与响应形状不变。v1.5 用户裁决 1 口径同步：应用单元日志同样仅管理员可经服务管理日志接口查看——service-mgmt GET /services/unit/logs 对只读角色拒绝 `dougong-app-*` 单元（AUTH_008）；⚠️A8 边界覆盖两个入口；零接口、零逻辑变更。v1.4 site-mgmt v3.0 跨模块登记：建站联动产物为「面板创建」站点，可在网站管理页删除；删除后 hasSite 随站点实况变 false；补齐提供方登记；零接口、零逻辑变更。v1.3 v0.7 迭代增量 D3：C6 应用健康检查——新增 POST /app/app/health、list 条目增 health、新增错误码 APP_017、新增枚举 app_health_status、迁移 022_app_health.sql 表重建；接口 16→17。v1.2 2026-11-23 宝塔式重组 D3：create 增 runtime 与 Node 启动方式、容器形态下线 APP_014；list 增运行时与 Node 就绪度；迁移 018）。**跨模块登记（不升版本，2026-12-09）**：+进程内读契约 HasNodeProjects（供 env-mgmt 卸载警示在用判定消费——api-env-mgmt.md v1.9 D-30 PanelUsageGateway；v0.7.1 用户裁决）；零 HTTP 接口变更、零逻辑变更（新增一个只读方法） |
| 输入 | prd-app-mgmt.md v1.5（FR-01~13；完备性检查通过：G 5/5、T 适用 8/8、N 4/4；**FR-13 应用健康检查，D0 v0.7 C6**；v1.4 跨模块登记；v1.5 服务日志可见范围同步）、**用户裁决 1（2026-11-30，服务日志对只读角色的可见范围）与 api-service-mgmt.md v1.2（D-12：readonly 请求 `dougong-app-*` 单元日志 → AUTH_008）**、domain-model.md v1.27（app+app_task 双聚合根+启动方式值对象）、D1 三文档（BA v2.1 / AA v2.2 / FL v2.1，⚠️A1~A12+⚠️A14+安全四道防线）、d0-clarification-v0.7-iteration-2026-11-30.md（C6 + §4 迁移号预分配 022）、**api-site-mgmt.md v3.1（站点来源 site_origin、面板创建标记、POST /sites/site/delete 与 site/unmanage，D-24~D-26）**、api-env-mgmt.md v1.8、prd-env-mgmt.md v1.8 |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3）；认证=HttpOnly Cookie 会话 + CSRF token（R-02，复用 account-auth）；鉴权=RBAC 两角色边界矩阵（ADR-018；日志 admin 专属 ⚠️A8）；外部命令一律字面量参数数组（R-08） |

## 1. 模块设计概述

### 1.1 业务背景及目标

应用管理是面板的 Python 应用托管模块（2026-11-20 用户拍板，d0-clarification-app-mgmt-2026-11-20.md）：把「装运行时 → 建 venv → 装依赖 → 写 systemd 服务 → 建反代站点 → 看日志」六步手工链收拢为应用生命周期管理——创建应用（目录校验 → venv → 依赖安装 → 生成服务单元，异步任务 ⚠️A3）、运行管理（启停/自启/参数/日志）、对外暴露（建站联动 ⚠️A7）、删除（保守保全 ⚠️A5）。Python 运行环境本体由 env-mgmt 供给（v1.4 FR-09 第九环境 +python，⚠️A18），本模块经环境实况读契约消费依赖就绪度（python3/venv/pip 能力位），缺失分层如实拒绝并软引导（⚠️A2，不代装）。与既有模块分界：环境软件包层归 env-mgmt、通用单元层归 service-mgmt（双入口并存 ⚠️A12）、站点层归 site-mgmt、文件层归 file-manager。服务对象：admin 执行全部操作与应用日志查看（⚠️A8）；readonly 查看应用清单与任务状态输出（ADR-018）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 应用全景（档案+实况+端口+站点提示+**健康结论，v1.3**）、创建/依赖安装/删除（异步任务+安全写入）、任务台账观测、服务操作（应用语义入口，双入口并存）、参数编辑（.env/启动参数）、应用日志（admin 专属）、建站联动、**应用健康检查（v1.3：HTTP 探活配置 + 后台周期探测 + 三态结论）** |
| 本模块不做（接口边界） | ① 容器路线应用部署——docker-mgmt（本轮容器侧仅排查零开发，D0 Q1）；② Python 多版本——OUT（⚠️A11）；③ 应用市场/代码上传——OUT（⚠️A1）；④ 任务取消——OUT（⚠️A3）；⑤ 运行环境代装——软引导 env-mgmt（⚠️A2）；⑥ 数据库代建——database-mgmt 既有能力；⑦ 域名/HTTPS/证书本体——site-mgmt/panel-core（本模块仅消费建站能力）；⑧ .env 内容密文托管——OUT-14（用户自有配置，文件为唯一事实源）；⑨ 认证/鉴权/审计本体——复用 account-auth；⑩ 页面外壳与导航——归 panel-core；⑪ 健康检查之外的处置与告警（自动重启 / 自愈、告警通知、多探活点、连续失败阈值）——OUT（v1.3；健康检查本身已纳入，只检查不处置 ⚠️A14） |
| 与存储的关系 | SQLite 单文件（与全模块同库）；app + app_task 双表（5.3）；实况（服务态/就绪度/端口监听）零台账实时探测投影；.env/unit 文件为外部事实源不入库 |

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
| D-11 | **应用日志**（⚠️A8）：GET /app/log/tail（**v1.6 订正**：原两段式 /app/log 改为三段式，前后端同版本发布、旧路径不留）经日志网关查询本应用单元日志尾部（`journalctl -u {unit} -n {lines} --no-pager` 参数数组）；档位 lines ∈ {200,500,1000}（沿容器日志先例）；**admin 专属**（⚠️A8：readonly 请求全局 RoleRequired 拒绝 + 前端入口不渲染——沿 database-mgmt key 数据内容先例）；只读呈现不提供清理（日志轮转归系统 journald 机制）；LOG_QUERY_TIMEOUT=10s。**v1.5（用户裁决 1 口径同步）：应用单元日志同样仅管理员可经服务管理的服务日志接口查看**——service-mgmt `GET /services/unit/logs` 对 admin、readonly 开放，但 readonly 请求名称以 `dougong-app-` 开头（即本模块 APP_UNIT_PREFIX）的单元时被其服务层拒绝（复用 AUTH_008，不新增错误码；判定先于存在性校验；实时跟随的每次续取同样受限，api-service-mgmt.md v1.2 D-12）。即 ⚠️A8 的边界覆盖两个入口（本模块 GET /app/log/tail 与服务管理的 GET /services/unit/logs），不再存在经服务管理读到应用运行日志的路径；前缀同值由 service-mgmt 侧跨包测试锁定；本模块零逻辑变更（无新接口、无接口形状变更） | prd FR-09/待对齐-4 部分落定：档位/超时定稿；v1.5：⚠️A8 边界经 service-mgmt 闭合 |
| D-12 | **建站联动 OHS 消费**（⚠️A7）：POST /app/site/link 消费 site-mgmt 建站能力（进程内单向 OHS）——`SiteLinkGateway.CreateReverseProxySite(ctx, req) → {siteRef, err}`（reverse_proxy 类型站点，上游 127.0.0.1:{应用端口}，可选域名；经 site-mgmt 安全写入管线 R-06 落盘）；req `{appId, domain?}`；域名/HTTPS/证书本体归 site-mgmt/panel-core 既有能力；**本模块不持久化站点引用**（站点存在性经 site-mgmt 清单联动查询呈现——值快照口径，domain-model v1.27 关联领域对象零项）；失败透传 site-mgmt 错误语义（APP_011 data.reason）；重复建站（同名站点已存在）返回 site-mgmt 语义错误如实引导站点管理；契约签名与 api-site-mgmt.md §5.1 提供方登记为跨模块待同步项（归 site-mgmt 联动轮，本轮消费方定义）。**v1.4（site-mgmt v3.0 登记）**：①提供方已登记——api-site-mgmt.md v3.0 §5.1 记为 `sitesvc.CreateSite`（进程内 OHS，← app-mgmt S-61-04），与本模块消费方命名 `SiteLinkGateway.CreateReverseProxySite` 指同一调用（适配器 internal/service/appmgmt/site_link.go），原「跨模块待同步项」就此关闭；②建站产物自 site-mgmt v3.0 起带面板创建标记，属「面板创建」站点，用户可在网站管理页删除（1.5 节登记）；本模块零逻辑变更 | prd FR-10；⚠️A7 拍板；待对齐-2 落定：进程内 OHS 沿 db-tools ConfigApply 消费先例 |
| D-13 | **失败重试语义**（⚠️A3）：POST /app/task/retry 仅对 failed 且 action ∈ {deps_install, create} 的任务可重试——create 重试=重新执行依赖安装类步骤（venv 已存在则跳过创建步骤，幂等）；deps_install 重试=重新执行 pip 安装；delete 失败不可重试（保守——删除链中断态需人工核实，重新发起删除=新任务）；重试=复用原任务行（状态回 running，沿「重新发起=新任务」的例外显式声明：依赖安装类步骤天然幂等，原任务重试不产生台账膨胀） | prd FR-06/FR-04；与 env-mgmt「重新发起=新任务」的差异显式登记（依赖安装幂等性承载重试语义） |
| D-14 | 混合模式（MIXED）声明：全部对象实际为自管（无外部数据同步源；应用为用户自有代码面板不分发），不设 manage_mode 字段，权限管控按角色区分（ADR-018） | 分册 Step 2 默认混合模式；本模块无托管侧 |
| D-15 | **任务台账全量保留**：不建清理任务（低频操作量级小）；任务列表分页（默认 50 上限 100，沿 env_install_task 公共分页约定） | prd N1；沿 env-mgmt D-11 |
| D-19 | **健康检查配置随档案持久化，结论只存内存**（v1.3，C6，⚠️A14）：app 表增三列 `health_url`（NULL=未配置/关闭）、`health_interval_seconds`（10~3600，默认 30）、`health_expected_status`（100~599，默认 200）——配置是管理员显式保存的设置，必须持久化；健康结论（healthy / unhealthy / unknown + 原因 / 检查时刻 / 耗时）由后台探测循环写入进程内 map，**不落库**（每 10~3600 秒一次的探测结果写库是无谓的写放大；面板重启后从「未知」重新开始即可，如实且无害）；保存配置后**同步探测一次并随响应返回**（保存 ≤5s 内即见结论，无需额外「立即检查」接口）；关闭健康检查（url 置空）→ 停止探测、结论置 unknown | 配置与结论分离：配置是档案事实（需要跨重启保持），结论是瞬时探测（过期快照无价值）；同步首探测避免新增接口，也让「保存→看到结果」闭环（prd FR-13⑥） |
| D-20 | **后台探测循环**（v1.3）：HealthChecker 由 main 统一编排（wg + ctx 取消退出，G-06——与 monitoring Collector / audit Worker 同构），基础节拍 HEALTH_CHECK_TICK=10s（=最小检查间隔）；每拍读取已配置健康检查的应用清单，对「距上次检查 ≥ 该应用间隔」的应用发起探测；并发上限 HEALTH_PROBE_CONCURRENCY=8（超出排队到下一拍）；单次探测超时 HEALTH_CHECK_TIMEOUT=5s；探测结果覆盖写入内存 map，状态发生变化时记一条 Info 日志（不逐次刷日志）；**不自动重启、不告警、不改动应用**；应用删除（delete 任务终态）时清除其配置与结论；**不做连续失败阈值**——结论=最近一次探测（如实，prd OUT-6） | 单进程单探测器即可覆盖全部应用（量级 <20/机，prd N1）；无 DB 写、无常驻连接；「只检查不处置」是 D0 C6 的硬口径 |
| D-21 | **健康地址安全约束**（v1.3，防线一/R-09/SSRF）：`url` 必须满足——①绝对地址，scheme ∈ {http, https}；②主机 ∈ {127.0.0.1, localhost, [::1]}（仅本机环回；IPv6 环回写作 `[::1]`）；③端口可省略，给出时 1~65535；④路径与查询串为 ASCII 可见字符，不含空白、`#`、反引号、引号、尖括号、反斜杠；⑤不允许 userinfo（`user@host`）；⑥长度 ≤ HEALTH_URL_MAX_LEN=512。探测请求：GET，不跟随重定向（`CheckRedirect = ErrUseLastResponse`，3xx 以状态码本身参与比较）、不携带面板 Cookie / CSRF（独立 http.Client，无 CookieJar）、`User-Agent: dougong-panel-health`、响应体最多读取 HEALTH_BODY_READ_LIMIT=4096 字节后丢弃并关闭；**端口不限定为应用自身 listen_port**（允许探本机其他端口——如应用另开的管理端口；是否收紧见 prd 待对齐-8）。校验失败 → APP_017 data.reason + data.field | 健康检查由管理员配置、面板以 root 身份周期执行——若允许任意外部地址，等于给了一个持续的 SSRF 探针（云元数据 169.254.169.254、内网其他主机），且违反 R-09 零外呼；限环回 + 不跟随重定向 + 不带登录态三件套把探测面收敛到「应用自己的本机端点」；响应体丢弃避免把应用返回内容带入面板内存 |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| app（应用档案）、app_task（应用变更任务，四态状态机） | 启动方式（值对象，内嵌 app：start_mode+启动命令）；应用条目呈现（=档案+实况投影合并，无独立实体）；**健康检查配置（v1.3：内嵌 app 的三项设置 health_url / health_interval_seconds / health_expected_status）；健康结论（v1.3：后台探测循环的内存态结果，不持久化、零台账）** | 无（任务状态机为聚合根本体，与 backup_run/env_install_task 同构） | 无（不持久化站点引用——建站联动值快照口径；消费均进程内契约或软引导，domain-model v1.27） |

无领域事件与 MQ（单机单体；审计为进程内 OHS 出站调用）。

**功能类型判定**（分册 Step 1）：聚合根 app/app_task 存在、由本模块管理且有写操作、状态为**数据生命周期**（档案存在性+四态任务状态机 ⚠️A3，非审批流转）→ **主数据类子形态**（与 env-mgmt「单据型聚合根+投影实体+工具类服务动作集合」混合形态同构，差异在双聚合根）；据此裁剪：第 2 章必填（双聚合根跨聚合编排）、4.2 按 app_task_status 状态机填写、第 5 章必填（有 DDL）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | 全部接口位于 Cookie 会话后（R-02，AuthRequired）；应用列表/任务两角色同等、全部变更与日志 admin 专属（RoleRequired + AUTH_008 ⚠️A8）；写接口 CSRF（CsrfGuard）；审计写入 AuditService.Record（R-03，发起/终态/服务操作/参数/建站联动） |
| panel-core | 消费其 HTTP 骨架 | `/app` 路由组挂载；外壳与菜单归 panel-core（B 批增量登记菜单「应用管理」） |
| env-mgmt | OHS 消费（进程内读契约，单向） | Python 就绪度读契约 `EnvReadySource.PythonReadiness()`（D-08；venv/pip 能力位 v1.4 扩展，api-env-mgmt v1.8 登记）+ **Node 就绪度读契约 `EnvReadySource.NodeReadiness()`（v1.5 扩展：NodeAvailable/NpmAvailable/Pm2Available/NodeVersion，api-env-mgmt v1.8 §5.1 提供方登记；W-12 补齐）**；Python / Node 环境缺失软引导到环境管理安装页（无跨模块 API 硬依赖） |
| site-mgmt | OHS 消费（进程内，单向） | 建站联动 `SiteLinkGateway.CreateReverseProxySite`（D-12；reverse_proxy 站点，经安全写入管线 R-06）；提供方已登记于 api-site-mgmt.md v3.1 §5.1（提供方命名 `sitesvc.CreateSite`，与本行消费方命名指同一进程内调用——v1.4 关闭原「跨模块待同步项」） |
| **site-mgmt（站点来源与站点删除，v3.0 跨模块登记）** | **被依赖关系的生命周期延伸（app-mgmt 零逻辑变更）** | ①**来源**：建站联动生成的站点自 site-mgmt v3.0 起带面板创建标记（配置文件首行 `# dougong: site type=reverse_proxy`），在站点管理页归为「面板创建」（site_origin=panel）；本版本之前经建站联动生成的站点无标记，按面板建站命名规则 `dougong-{域名}.conf` 同样归为「面板创建」并标「旧版建站」。②**删除**：用户可在网站管理页删除它——POST /sites/site/delete（admin；删配置文件并重载 nginx，其证书部署一并解除；站点配置文件需只含该站点，否则 site-mgmt 以 SITE_017 引导先拆分）；**应用本身、服务与档案不受影响**，本模块不参与、不感知该动作。③**删除后的呈现**：app/list 的 `hasSite` 由站点清单实况推导（清单中存在上游含 `127.0.0.1:{listenPort}` 的站点即 true，只读值快照不持久化）——站点被删除（或被移出管理）后，下次 list 即为 false，应用列表站点列回到「仅本机可访问」、「建站」入口重新可用；面板不自动重建站点、不产生任何应用侧动作。④**边界**：app-mgmt 不提供「解除建站」动作（本模块不持站点引用，D-12），撤除站点一律在网站管理页进行；「移出管理」（POST /sites/site/unmanage）仅适用于存量导入站点，与本模块建站产物无关。依据 api-site-mgmt.md v3.0 D-24 / D-25 / D-26 与其 §1.5 登记 |
| service-mgmt | 共享适配层 | SysdGateway systemd 网关实现共享（进程内适配器，非模块间调用）；本模块服务操作限定档案单元；应用单元在其服务清单如实可见（双入口并存 ⚠️A12）；**v1.5（用户裁决 1）：应用单元的运行日志同样仅管理员可经其服务日志接口查看**——readonly 请求 `dougong-app-*` 单元被其服务层拒绝 AUTH_008（api-service-mgmt.md v1.2 D-12），与本模块 ⚠️A8 口径一致；单元命名前缀常量同值由其跨包测试锁定（本模块常量不变） |
| file-manager | 被消费（软引导） | 创建校验目录/入口缺失时呈现「经文件管理器放置代码」指引（PageSpec 层，无跨模块 API 硬依赖） |
| python3/pip、systemd、journald（本机系统组件） | 数据源与动作通道 | AppPyGateway/AppUnitWriter/LogGateway 承载（R-08 参数数组）；本机资源非外部业务系统对接，无 ACL 必要；pip 索引为第三方依赖源（用户主动 R-09 例外，与 ACME 同判） |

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
| 路径格式 | `/app/{resource}/{action}` 三段式；资源单数（app/task/service/log/site）。**v1.6 订正**：原 `GET /app/log` 只有「域/资源」两段（M2 不合规，v1.0 生成时误记为三段式），改为 `GET /app/log/tail`（资源 log + 动作 tail）；订正后全模块 17 个接口均为三段式 |
| HTTP 方法 | 读=GET，写=POST（面板内部契约） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`（全项目同一契约） |
| 时间格式 | ISO-8601 UTC（公共约定） |
| 认证 | 复用 account-auth：HttpOnly Cookie `dg_session`（AuthRequired） |
| CSRF | 全部 POST 动作须带 `X-CSRF-Token` 头（R-02）；GET 豁免 |
| 中间件链 | AuthRequired → CsrfGuard（POST）→ RoleRequired（按接口，3.3 矩阵）；就绪度/互斥/白名单校验为服务层编排（D-03/D-04），非中间件 |
| 用户类型标注 | 查看接口（app/list、task/list、task/detail；**健康结论随 app/list 下发——两角色可看，v1.3**）：admin+readonly；全部写接口 + **env 读取与 log 读取**（admin 专属 ⚠️A8/.env 为参数面）+ **健康检查配置保存（v1.3）**：admin |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 | 框架 | AuthRequired/CsrfGuard/RoleRequired；不得自建会话解析 |
| account-auth AuditService.Record | OHS | 操作审计（R-03）；任务创建/终态与审计同事务（SQLite 侧）；服务操作/参数/建站联动同事务 |
| env-mgmt EnvReadySource | OHS（进程内读契约） | Python 就绪度（D-08）；venv/pip 能力位 v1.4 扩展；不代装环境（软引导） |
| site-mgmt SiteLinkGateway | OHS（进程内，消费方定义本轮） | 建站联动（D-12）；经安全写入管线 R-06；契约提供方已登记（api-site-mgmt.md v3.1 §5.1：`sitesvc.CreateSite` ← app-mgmt S-61-04） |
| service-mgmt SysdGateway | 共享适配层 | 服务启停自启与状态查询（D-10）；不复制 systemd 通道实现 |
| AppPyGateway/AppUnitWriter/LogGateway 适配器 | 动作通道 | venv/pip/单元写入/日志查询（R-08 参数数组，D-05/D-06/D-11 超时）；命令失败归一任务 failed 语义/APP_010 |
| 本机应用 HTTP 端点（环回，HealthProbe，v1.3） | 探测目标 | 后台周期 GET 探测（D-20/D-21）：仅环回地址、不跟随重定向、不带 Cookie、响应体读取上限后丢弃；单次超时 5s；探测失败只影响健康结论，不产生错误流 |
| SQLite | 存储 | app+app_task 双表（5.3）；单连接写串行承载互斥原子性（D-04） |
| panel-core | 框架 | 路由组挂载 `/app`；菜单登记「应用管理」 |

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

数据权限规则：无行级隔离——应用全景与任务台账两角色可见集完全一致（**含健康结论，v1.3**）；角色差异体现在写接口（**含健康检查配置保存**）与 env/log 两个 admin 专属读取面。readonly 越界由 RoleRequired 拦截返回 AUTH_008（附边界原因）。**v1.5：应用单元的运行日志经服务管理入口（service-mgmt GET /services/unit/logs）同样仅 admin 可读**——readonly 请求 `dougong-app-*` 单元被 service-mgmt 拒绝 AUTH_008（用户裁决 1，api-service-mgmt.md v1.2 D-12）；应用单元的存在与运行状态在服务清单中对两角色仍同等可见（⚠️A12 不变）。

### 3.4 公共规范

**错误码**（APP_ 前缀本模块新增 12 个；鉴权/CSRF/越界复用 account-auth 码族）：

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
| AUTH_001/002/003/008 | （复用） | — | 未登录/过期/CSRF 失败/readonly 越界（account-auth 归口） |

**枚举**（本模块 D2 定稿入池 3 项 + env_type 引用，本次引用）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| app_task_action | create \| deps_install \| delete | 任务动作（task/list·detail 响应） |
| app_task_status | pending \| running \| succeeded \| failed | 任务状态（task/list·detail 响应与筛选；D-04 四态机） |
| app_start_mode | preset_fastapi \| custom（v1.2 增 node_file \| npm_script，container 下线） | 启动方式（app/list 响应+create 请求+params 编辑；D-06） |
| app_health_status | healthy \| unhealthy \| unknown | 健康结论（**v1.3 新增入池**；app/list 响应 health.status：healthy=健康 / unhealthy=异常 / unknown=未知〔未配置或尚未检查〕；D-19/D-20） |
| env_type | （引用，九值） | 就绪度呈现与 Python 环境引导（env-mgmt 定稿；本模块仅消费 python 项就绪度） |
| panel_role / audit_action / audit_result | （引用） | 权限与审计（account-auth 定稿） |

**业务常量**（审计细粒度动作码，非枚举池条目）：`app_task_started（创建任务，detail 含 appName/action）/ app_task_finished（终态，detail 含 action/status/error 摘要）/ app_service_started / app_service_stopped / app_service_restarted / app_service_enabled / app_service_disabled / app_params_updated（detail 不含参数值）/ app_site_linked（detail 含 appName/siteRef）/ app_health_updated（**v1.3**：健康检查配置保存或关闭，detail={enabled, intervalSeconds, expectedStatus}，**不含健康地址内容**）`（category 均为 change；object_type=`app_task`/`app`，object_id=taskId 或 appId）。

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
SysdGateway（复用 service-mgmt 适配器，D-10）{ UnitState(unit) / Start / Stop / Restart / Enable / Disable }
约束：全部命令字面量参数数组（R-08）；白名单校验（D-03/D-06）；TaskWorker 组合 CreateVenv→PipInstall→WriteUnit→[Start] 完成创建链（D-05）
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
| 中间件 AuthRequired / CsrfGuard / RoleRequired | （复用） | account-auth 提供（3.1） |
| AuditService.Record | （出站调用） | 操作审计（R-03，同事务） |
| **env-mgmt EnvReadySource（消费）** | **（出站调用，进程内 OHS）** | **Python 就绪度（D-08）+ Node 就绪度（v1.5，W-12 补齐）；api-env-mgmt.md v1.8 §5.1 提供方登记** |
| **HasNodeProjects（提供，2026-12-09 跨模块登记，不升版本）** | **env-mgmt（进程内 OHS 读契约消费）** | **面板依赖包卸载警示的在用判定数据源（api-env-mgmt.md v1.9 D-30 PanelUsageGateway）：应用档案中是否存在 Node 项目；纯读档案、不探测运行态；main 装配适配器注入 env-mgmt（Go 包依赖方向不变）** |
| **site-mgmt SiteLinkGateway（消费）** | **（出站调用，进程内 OHS）** | **建站联动（D-12）；api-site-mgmt.md v3.1 §5.1 提供方已登记（`sitesvc.CreateSite` ← app-mgmt S-61-04）** |

本模块对外提供的 OHS 服务契约一项（**跨模块登记 2026-12-09，不升版本**：HasNodeProjects 读契约，供 env-mgmt 卸载警示在用判定消费；零 HTTP 变更）；service-mgmt 服务清单可见应用单元为通用单元层如实呈现行为（⚠️A12），非契约消费。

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

语义化版本：vMAJOR.MINOR——**v1.6 修订（W-09）**：接口新增（additive，不破坏既有调用）升 MINOR；删除接口或改变既有语义（不兼容）升 MAJOR；字段/枚举/规则微调升 MINOR；本文档随模块迭代在 6.1 追加行。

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
