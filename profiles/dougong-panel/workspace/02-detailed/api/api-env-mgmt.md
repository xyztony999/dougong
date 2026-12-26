# 斗拱面板 环境管理（env-mgmt）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.15 |
| 状态 | 稳定（**v1.12 增量 ⚠️A25〔包管理增强与配置历史〕原为设计默认、待用户复核——用户 2026-12-21 已确认（ADR-042，原条目文字保留）；v1.11 增量 ⚠️A24 为用户 2026-12-21 已确认——ADR-038；v1.9 增量 ⚠️A23 口径已于 2026-12-09 经 Gate 1 用户逐项拍板；含用户裁决增补**） |
| 最后更新 | 2026-12-26（**v1.15 server-security 跨模块契约登记（B.5，Gate 1 WARN 自动修复轮）**：系统包通道 OHS `SystemPackageGateway` 提供方登记（`DetectSystemChannel` / `RefreshIndex` / `ListUpgradable` / `InstallSystemPackages` / `QueryInstalled`）；零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举；不新增 env_type、不改环境台账；6.1 +v1.15 行；详见文末增量 v1.15）；2026-12-25（**v1.14 migration 跨模块契约登记（B.2-1/B.2-2，Gate 1 W-05 用户拍板 2026-12-25；B.2-2 §B 补登 `CandidateVersion` / `UninstallStandardEnv` 两方法签名与语义，与 `ports.go` 对齐）**：外部环境登记 OHS（`ExternalEnvRegistry` + 来源维度 external_bt/standard）+ 包管理器通道复用/标准版切换不触发安装后配置就绪（`StandardPackageGateway`）；零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举变更；6.1 +v1.14 行；详见文末增量 v1.14）；2026-12-21（**Gate 2 订正，不升版本**：W-09——4.1.1 env_install_task.env_type 字段约束的版本标注由 v1.4 订正为 v1.13（CHECK(in 十值，v1.13)；十值为 v1.13 +postgresql 扩，同行说明与迁移 034 表重建 CHECK 一致）；接口 / 错误码 / 枚举 / DDL 语义零变更；6.1 +Gate 2 订正行）；2026-12-21（**v1.13 B5 文档同步**：补登 v0.8.0 已发布能力——①env_type 十值 +postgresql（环境目录第十条 PostgreSQL；迁移 034 表重建扩 CHECK）；②POST /env/env/major-upgrade（MySQL/MariaDB 跨大版本升级，同步拒绝降级/同大版本/源中无目标版本，审计 env_major_upgrade_started）；③POST /env/env/uninstall-purge（MySQL/MariaDB 卸载并删除数据目录与配置文件，输入环境名强确认，审计 env_purge_uninstall_started）；文档口径接口 31→33（POST 14→16）；新增 D-41；3.3 补登录权限键 env.view / env.manage；4.1.4/4.2.1/5.1/5.3 同步；6.1 +v1.13 行）；2026-12-21（**Gate 1 订正，不升版本**：W-02 正文回填增量 v1.12——1.2 边界翻转（pecl / 批量安装升级 / 依赖树与包清单导出 / 配置历史回看由 OUT 改 IN）、1.3 补 D-37~D-40 决策行、1.4 +env_config_history 聚合根与措辞修订、新增 4.4 env_config_history 聚合节、3.1 用户类型标注、3.4 枚举 package_manager 六值 +pecl（W-04）、4.1.4 save-config-file / save-settings 补 historyRecorded、4.1.5 EnvPackGateway +9 方法、4.3.4 package/list·versions·install·upgrade·uninstall 补 packageNames[] 与 manager=pecl、1.5 +PECL 源 R-09 例外、5.3 DDL 六值 CHECK + env_config_history 表（046/047）、I-01（I-22 与 SQL#19「同事务」措辞改「快照 insert+裁剪同一 DB 事务；快照事务失败捕获后不回滚已落盘文件，响应 historyRecorded=false」）、I-06（头部输入行 prd v1.11 / domain-model v1.36 / 迁移至 045）；设计默认确认——⚠️A25 与待复核清单状态改为「用户 2026-12-21 已确认」（ADR-042，原条目文字保留）；6.1 +Gate 1 订正行）；2026-12-21（v1.12 v0.8.1 B4 环境管理增强增量轮（prd-env-mgmt.md v1.11 FR-14 扩充/FR-16；d0-clarification-v081-2026-12-20.md §1.1 第 9 项；⚠️A25 原设计默认待用户复核——用户 2026-12-21 已确认〔ADR-042，原条目文字保留〕）：①interface_added×5——GET /env/package/upgrade-check（包更新检测，用户主动查询）/ GET /env/package/tree（依赖树）/ GET /env/package/export（包清单 CSV，仅 admin）/ GET /env/config-history/list / GET /env/config-history/content；接口 26→31（GET 12→17 / POST 14 不变）；②interface_changed（additive）——POST /env/package/install 与 /env/package/upgrade 请求 +packageNames[]（批量 ≤20，与 packageName 互斥、禁止 version）；package/list·versions/install/upgrade/uninstall 支持 manager=pecl；save-config-file / save-settings 响应 +historyRecorded；③enum_value_added——package_manager +pecl（六值）；env_package_task.manager CHECK 扩值（迁移 046 表重建）；④错误码 +ENV_016 PECL_UNAVAILABLE / ENV_017 PACKAGE_TREE_FAILED / ENV_018 PACKAGE_UPDATE_CHECK_FAILED / ENV_019 CONFIG_HISTORY_NOT_FOUND（本模块 15→19），AUTH_012 登记批量/pecl 字段级校验；⑤审计 +env_package_exported（批量/pecl 复用 env_package_* 四动作码）；⑥rule_added D-37~D-40（包更新检测五通道 / 批量与 pecl 通道 / 依赖树与 CSV 导出 / 配置历史快照留存与回看）；⑦迁移 046（env_package_task 表重建扩 manager CHECK）+ 047（env_config_history 新表）；⑧常量 +PACKAGE_BATCH_MAX / PECL_NAME_PATTERN / PKG_UPDATE_CHECK_TIMEOUT / PKG_TREE_MAX_DEPTH / PKG_TREE_MAX_NODES / CONFIG_HISTORY_KEEP / PECL_ENABLE_INI_TEMPLATE / PECL_PREREQ_PACKAGES / PECL_SOURCE_URL；⑨EnvPackGateway 契约 +9 方法（pecl 清单/版本/装卸/升级、五通道更新检测、依赖树、导出数据源）；零新任务动作枚举、零新状态机。权威增量见文末「增量 v1.12」。）；2026-12-21（**Gate 1 订正，不升版本**：W-05 4.1.5 契约块 / §C / 5.1 表与说明 / §F 补 PhpVersionSource.InstalledPhpVersions(ctx) → {versions []string（升序）, default string, multiVersionSupported bool} 提供方签名、读取失败语义（err → 调用方映射 SITE_025 data.reason=version_source_unavailable）与实现方断言；I-01 既有已落码未登记路由 2 条（major-upgrade / uninstall-purge，归 B5 文档同步）注记与接口数口径（实际既有 25 条 + B2 新增 3 条 = 28 条，文档 23→26 口径不变）；6.1 更新记录 +Gate 1 订正行）；2026-12-21（v1.11 v0.8.1 B2 PHP 多版本并存增量轮（prd-env-mgmt.md v1.10 FR-15/⚠️A24，d0-clarification-v081-2026-12-20.md §1.1 第 4 项 / §3；设计默认待用户复核→**用户 2026-12-21 已确认**〔订正复核 R2 顺手同步〕）：①interface_added×3——GET /env/php/versions（两角色）/ POST /env/php/install·uninstall（admin+CSRF）；接口 23→26（GET 11→12 / POST 12→14）；②field_added——env_install_task +target_version（迁移 040 ADD COLUMN 型）、env/list php_fpm 条目 +phpVersions/defaultPhpVersion/multiVersionSupported、profile +phpVersion/phpVersions/defaultPhpVersion/multiVersionSupported、task/list·detail +targetVersion；③interface_changed（additive 可选参数 phpVersion?）——profile / config-file / save-config-file / save-settings / package/* / service/*（按版本寻址，缺省默认版本）；④错误码 +ENV_014 PHP_VERSION_UNSUPPORTED / ENV_015 PHP_VERSION_IN_USE（本模块 13→15），ENV_004 data +phpVersion；⑤审计 +env_php_version_install_started / env_php_version_uninstall_started，env_repo_configured detail +repo=sury；⑥rule_added D-33~D-36；⑦EnvPackGateway 契约 +3 方法（ListPhpVersions / ListPhpVersionPackages / EnsureSuryRepo）+ PhpVersionUsageGateway 进程内读契约（site-mgmt 提供）；⑧常量 +PHP_VERSION_TRACKS / PHP_DISTRO_VERSIONS / PHP_VERSION_PATTERN / SURY_* / PHP_FPM_UNIT_TEMPLATE；零新枚举取值、零新表。权威增量见文末「增量 v1.11」。）；2026-12-10（v1.10 fix 轮：常用设置大小类字段单位（D-22）、可用版本稳定版优先（D-31）；2026-12-09（v1.9 v0.7.1 环境包管理增量轮（prd-env-mgmt.md v1.9 FR-14/⚠️A23，d0-clarification-v071-env-packages-2026-12-09.md Q1~Q9 推荐口径）：①interface_added×6——GET /env/package/list（三环境包/扩展清单：PHP=已装 php-* 扩展包查询+php -m 参考区、Python=pip list、Node=npm/bun/pnpm 全局清单+可用管理器集）、POST /env/package/install·upgrade·uninstall（单包装/升、卸载支持多选批量逐包串行）、GET /env/package-task/list·detail（包任务台账，两角色）；接口 16→22；②table_added——env_package_task（四态机同构复用 env_task_status/env_task_action 取值域；迁移 027_env_package_task.sql 纯建新表）；③错误码 +ENV_009~012（包管理器不可用/包清单查询失败/包任务在途互斥/包未安装），ENV_003 语义扩展（data +taskScope，环境级与包级任务同环境双向互斥）；④审计 +env_package_install_started/upgrade_started/uninstall_started/task_finished 四动作码；⑤rule_added D-27~D-30（清单通道与零台账投影/包任务台账与双层互斥/包名白名单与命令安全〔含 PEP 668 --break-system-packages〕/面板依赖包警示与 PHP 生效提示）；⑥枚举 +package_manager 入池（npm/bun/pnpm/pip/distro 五值）；⑦EnvPackGateway 契约 +16 方法（清单/装卸/探测/包升级，R-08 参数数组，只读 30s、变更沿 OpTimeout=600s）；⑧常量 +PKG_LIST_TIMEOUT/PKG_BATCH_UNINSTALL_MAX/PACKAGE_NAME_PATTERNS/PANEL_DEPENDENCY_PACKAGES/EXTERNALLY-MANAGED 标记探测。**Gate 1 订正（不升版本，2026-12-09；子代理额度用尽，由主会话复核——非独立子代理 Gate，逐条见 6.1 v1.9 行末）**：包任务台账路径改三段式 /env/package-task/*；apt 系 php 清单查询带 Status 字段只留已装两态、只列版本化真实包、基础包卸载服务端拒绝；PEP 668 探测改 python3 自报标准库目录；清单响应 +externallyManaged 与 packages[].warning；面板依赖清单按去版本段扩展名匹配并补 npm 自身；重启恢复明确 running 与遗留 pending 一并终态化。**用户裁决增补（不升版本，2026-12-09；Q1~Q11 逐项选择确认，本轮未落码未提交）**：①新增 GET /env/package/versions（五通道可用版本列表，联网、用户打开版本选择时才查）+ install 可带 version（指定版本安装/切换）+ env_package_task +version 列 + 新错误码 ENV_013；②bun/pnpm 代装（经 npm 安装，复用 install；pnpm 全局命令注入 PNPM_HOME 与 PATH）；③卸载警示按面板实际使用情况判断（经两条进程内读契约 PanelUsageGateway：app-mgmt HasNodeProjects / db-tools ToolDeployed；D-30 改述）；④profile +packageSupported（非 Linux 隐藏「包与扩展」页签）；接口 22→23；EnvPackGateway 契约 +7 方法（PipListVersions / NpmRegistryVersions / PipInstallVersion / NpmInstallGlobalVersion / BunInstallGlobalVersion / PnpmInstallGlobalVersion / PnpmGlobalEnv，合计 23）+ PanelUsageGateway 进程内读契约；rule_added D-31/D-32。**代码对齐订正（不升版本，2026-12-10；Gate 2 用户确认，逐条见 6.1 v1.9 行）**：D-29 npm 系包名正则首字符类收窄为 [a-z0-9~]；D-27① 登记元包规则局限；D-27④ 清单请求省略 manager 且默认管理器未检出时退到检出的候选管理器（变更类接口不回退），代装「安装」入口仅在 npm 可用时出现。v1.8 Gate 1 订正（W-10 additive 字段，按 6.3 升 MINOR）：versions[] 每项增 `relation`（newer / same / older，服务端按版本比较给出），前端切换确认弹层据此写明新旧关系，降级时对数据库类环境额外提示数据格式风险；D-23 补 relation 计算规则与 rpm 系 `--cacheonly`（W-04）；D-09 补 JobResult 检查要求（W-05）；D-25 ③ 补 Docker daemon.json 保存前强确认（W-11）；D-26 ⑤ 补请求体上限数值（I-07）；6.3 版本规则修订（W-09）；5.1 NodeReadiness 消费方编号订正（W-12）；输入指针 BA/AA/FL v1.5→v1.6（W-01）；D-05 理由栏过时状态词订正（W-02c）。v1.7 用户裁决落实——对 v0.6.0 已发布环境设置页行为的设计补全〔代码阶段落〕：①保存接口带回生效结果 `apply{outcome, action, reason, unit}`（生效失败不回滚文件，code 仍为 0，不新增错误码；nginx 重载失败不再自动回退重启；服务未运行时不因保存而启动）+D-25；②常用设置多文件写回全有或全无、示例占位行按未配置读取、Redis 内存上限提示修正；③配置文件读取大小上限 CONFIG_FILE_MAX_BYTES=1 MiB +D-26（profile 的 configFiles[] +sizeBytes/tooLarge；保存超限 AUTH_012 field=content）；零新接口、零新错误码、零枚举变更、零 DDL。v1.6 v0.7 迭代增量轮——①补登 v0.6.0 已发布的环境设置页 5 接口〔profile / config-file / save-config-file / save-settings / versions〕与 install 的 version 参数、错误码 ENV_007/ENV_008、审计动作 env_config_updated；②C5 环境新版本提示新增 GET /env/env/upgrade-check 与 versions 响应扩展；零 DDL、零枚举变更、接口 10→16）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-04 当前态九值/九条目/九环境机械刷新为十值口径（D-01/D-02/D-37/I-08/4.1.4/4.2.1/4.4.1/4.3.4/增量 v1.12 节），5.3 DDL 与迁移 047 副本 CHECK 改十值（+postgresql，与改后迁移 047 一致）；I-04 env_package_task 字段表 CHECK 改三值（php_fpm/node/python）；W-08 现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；W-07 输入指针改 prd-env-mgmt.md v1.12 / domain-model.md v1.37 / 代码实况至 048；6.1 +Gate 1 订正行） |
| 输入 | **prd-env-mgmt.md v1.12（B5 文档同步：IN 17→20 / FR-17~19 / OUT 翻转；prd v1.12 增量输入：FR-14 扩充 ⑩~⑭ / FR-16 / ⚠️A25 / IN-16~17 / OUT 27~29、待对齐-11；完备性 G 5/5、T 适用 6/6、N 4/4）、d0-clarification-v081-2026-12-20.md §1.1 第 9 项 / §3 设计默认、domain-model.md v1.37、D1 三文档（BA/AA/FL v1.9，⚠️A25）、ADR-042（设计默认，用户 2026-12-21 已确认）、代码实况（internal/store/migrations/ 至 048）**；prd-env-mgmt.md v1.10（v1.11 增量输入：FR-15 PHP 多版本并存供给 C-14-07、⚠️A24 设计默认九项、待对齐-10；完备性 G 5/5、T 适用 6/6、N 4/4）、d0-clarification-v081-2026-12-20.md §1.1 第 4 项 / §3「PHP 多版本」、domain-model.md v1.34、D1 三文档（BA/AA/FL v1.8，⚠️A24）、ADR-038（设计默认，用户 2026-12-21 已确认）、代码实况（internal/store/migrations/ 至 039）**；prd-env-mgmt.md v1.9（完备性检查通过：G 5/5、T 适用 6/6、N 4/4；FR-14 包与扩展管理、⚠️A23）、**d0-clarification-v071-env-packages-2026-12-09.md v1.2（Q1~Q11 用户裁决，2026-12-09 拍板）**、用户裁决（2026-11-30，原 prd 待对齐-7/-8 的处理结论）、domain-model.md v1.32、D1 三文档（BA/AA/FL v1.7，⚠️A1~A23）、d0-clarification-v0.7-iteration-2026-11-30.md（C5 + §1.6 文档同步包）、代码实况（internal/api/envmgmt/module.go、internal/service/envmgmt/{service,worker,config,dto}.go、internal/adapter/envpack/{gateway,versions}.go、internal/adapter/toolx/gateway.go〔PhpExtensions php -m 与 npm 全局装卸先例〕、internal/errcode/envmgmt.go〔ENV_001~008〕、internal/store/migrations/〔至 026，024 留空不复用〕） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3）；认证=HttpOnly Cookie 会话 + CSRF token（R-02，复用 account-auth）；鉴权=RBAC 两角色边界矩阵（ADR-018）；外部命令一律字面量参数数组（R-08） |

## 1. 模块设计概述

### 1.1 业务背景及目标

环境管理是面板的运行环境供给模块（v0.1.2 用户反馈第 4 项，参照宝塔「软件商店」按本项目定位裁剪）：经发行版包管理器（apt / dnf·yum 双系探测择一，⚠️A2）安装、升级、卸载十类运行环境（nginx/Apache/Docker/MySQL/Redis/PHP-FPM/MongoDB/Node.js/Python/PostgreSQL，⚠️A1——v1.1 扩 MongoDB；v1.3 扩 Node.js ⚠️A16，db-tools D0 Q1 一步到位；v1.4 扩 Python ⚠️A18，app-mgmt D0 Q2；**v1.13 补登 v0.8 扩 PostgreSQL（发行版仓库包）**），提供已装环境版本/服务状态观测与服务启停自启入口（复用 service-mgmt SysdGateway 通道资产；Node/Python 为运行时型无服务单元 ⚠️A17/A18——服务态 null、服务操作不适用）。安装/卸载为异步任务（四态状态机 ⚠️A3，任务台账落 SQLite），升级=重装幂等（⚠️A4），卸载保守（⚠️A6）。与既有模块四层分界：本模块管软件包层；实例层归 database-mgmt、容器层归 docker-mgmt、通用单元层归 service-mgmt、站点层归 site-mgmt。**v1.9 包层延伸（⚠️A23）**：php_fpm/python/node 三类已装环境的内部包/扩展（PHP 扩展包、系统 pip 包、npm/bun/pnpm 全局包）纳入本模块管理——清单查看/安装/升级/卸载经异步任务落 env_package_task（D-27~D-30）；**用户裁决增补（2026-12-09）：指定版本安装/切换、bun/pnpm 代装、可用版本查询、非 Linux 隐藏页签（D-31/D-32）**；项目级依赖归 app-mgmt，工具部署钉版本包归 db-tools 通道自管。**v1.11 PHP 多版本并存供给（⚠️A24）**：PHP-FPM 条目内新增版本维度——多版本安装 / 升级 / 卸载仍以 env_install_task 为载体（+target_version），版本清单为零台账实况投影；首批 Debian/Ubuntu（sury 源代配），RHEL 系二期；站点选版本与 pool 管理归 site-mgmt。服务对象：admin 执行全部变更；readonly 查看环境全景、任务状态输出、包清单与 PHP 版本清单（ADR-018）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 环境全景（目录+实况+通道状态）、安装/升级/卸载（异步任务+官方仓库代配）、任务台账观测、已装环境服务启停自启；**v1.6：环境设置页——环境概要（profile）、环境主配置文件查看/编辑、常用设置、仓库版本列表与指定版本切换、新版本检测与提示（C5）**；**v1.9：包与扩展管理——php_fpm/python/node 三类已装环境的包/扩展清单（PHP=发行版 php-\* 扩展包+php -m 参考、Python=pip list、Node=npm/bun/pnpm 全局清单）与安装/升级/卸载（异步任务落 env_package_task，⚠️A23/D-27~D-32；**用户裁决增补：指定版本安装与切换、bun/pnpm 代装、可用版本查询**）**；**v1.11：PHP 多版本并存供给——版本清单（面板轨道 ∪ 发行版自带 ∪ 实况检出）、指定版本并存安装 / 升级 / 卸载（env_install_task +target_version；sury 源代配）、卸载在用守卫硬阻断、其他页签按 phpVersion 寻址**；**v1.13 补登（v0.8.0 已发布，B5 文档同步）：PostgreSQL 环境条目（env_type=postgresql，rpm 系安装后 postgresql-setup --initdb）；MySQL/MariaDB 跨大版本升级（POST /env/env/major-upgrade，仅升不降、不自动备份/回滚）；卸载并删除数据和配置（POST /env/env/uninstall-purge，仅 MySQL/MariaDB，输入环境名强确认）** |
| 本模块不做（接口边界） | ① 源码编译安装/降级路径规划——OUT（**指定版本切换 v1.6 起已纳入，见 ④′**；**PHP 多版本并存 v1.11 起已纳入，见 ⑪；Python 多版本（pyenv）仍 OUT**；**v1.13：MySQL/MariaDB 跨大版本升级已纳入（仅升不降，D-41②）**）；② 任务取消——OUT（⚠️A3）；③ ~~purge 与数据清理——二期~~ **v1.13 翻转为已纳入（v0.8.0 已发布）：仅 MySQL/MariaDB 提供「卸载并删除数据」（POST /env/env/uninstall-purge，删除数据目录与 /etc 配置；其他环境不提供 purge，D-41③）**；④ 自动升级——不做（**v1.6：新版本检测与提示已纳入，仍只提示不自动升级**）；④′ ~~跨大版本系列升级路径与回滚保障——不做~~ **v1.13 部分翻转：MySQL/MariaDB 跨大版本升级已纳入（v0.8.0 已发布；由管理员指定软件源内存在的目标版本，仅升不降、面板不自动备份、不提供回滚保障、不支持为其他环境做跨大版本升级；D-41②）**；⑤ 跨模块动态数据计数（容器数/实例数/站点数）——OUT（无跨模块硬调用）；⑥ 站点/实例/容器等运行环境**业务**配置——归 site-mgmt/database-mgmt/docker-mgmt/service-mgmt（**v1.6：环境自身的主配置文件编辑与常用设置已纳入本模块**）；⑦ 日志清理/导出/上传下载——不做（**v1.12：配置历史版本回看已翻转移入，见 ⑫ 与 4.4 / FR-16**）；⑧ 认证/鉴权/审计本体——复用 account-auth；⑨ 页面外壳与导航——归 panel-core；**⑩（v1.9）pecl 扩展安装（**v1.12 修订：翻转为移入 IN，D-38**）、用户级/项目级包（pip --user、venv 内包、项目 node_modules——归 app-mgmt，OUT-17）、批量安装/升级（**v1.12 修订：翻转为移入 IN，D-38**）、包级「可升级检测」（**v1.12 修订：用户主动的包更新检测翻转为移入 IN，D-37；自动/定时检测与打开清单即自动逐包检测仍不做，OUT-27**——按需查看单个包的可用版本已纳入）、bun/pnpm 自身的镜像源配置（OUT-21，本体安装已纳入）、其余七环境的模块/插件管理（OUT-22）、包清单导出与依赖树（**v1.12 修订：翻转为移入 IN，D-39**）；**包版本钉死与包级降级原列 OUT-18，用户裁决（2026-12-09）转入本模块（D-31）**；**⑪（v1.11）RHEL 系 PHP 多版本（remi / SCL，OUT-24 二期）、EOL 版本 5.6~8.0（OUT-25）、站点选 PHP 版本与 PHP-FPM pool 管理（OUT-26，归 site-mgmt）、系统 `php` 命令行 alternatives 改写、跨版本配置迁移、PHP 版本的远程商店与在线刷新、按版本的 pool / 站点数呈现（归 site-mgmt）**；**⑫（v1.12）自动/定时包更新检测与自动升级（OUT-27）、配置文件历史版本的一键恢复与导出（OUT-28，仅只读回看）、RHEL 系 PECL 通道（OUT-29 二期）、面板外（终端等）对配置文件的修改记录** |**
| 与存储的关系 | SQLite 单文件（与全模块同库）；env_install_task 表（5.3）；**v1.9 +env_package_task 表（5.3，迁移 027——包操作任务台账，四态机同构）**；环境实况零台账（包管理器/systemd 实时探测投影）；**v1.6：配置文件内容、常用项取值、仓库版本列表、新版本检测结论均为只读投影——不入库、零 DDL（配置文件清单与常用项清单为编译期目录数据）**；**v1.9：包/扩展清单同为零台账只读投影（包数据库/pip 元数据/npm 全局目录为事实源；面板依赖包警示清单、PHP 基础包排除清单、包名白名单正则为编译期数据）；**用户裁决增补：目标版本落台账（env_package_task.version）、可用版本列表为联网只读投影不入库、面板依赖包「在用判定」经两条进程内读契约实时读取**；**v1.11：env_install_task +target_version 列（迁移 040，ADD COLUMN 型；NULL=环境级操作）；PHP 版本清单零台账只读投影（版本轨道 / 发行版自带矩阵 / sury 源路径为编译期数据）** |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | **实时探测投影**：env/list 每请求即时探测十环境实况（已装/版本/服务状态）与通道可用性，无缓存层、无陈旧回退，响应带 generatedAt；**三态如实区分（v1.1 精确化，⚠️A9）**：通道级不可用（channel.available=false，全条目 installed/version=null + 页头横幅）/ 条目级探测失败（installed=null「探测不可用」角标——仅真错误：查询命令超时/通道异常；包名不在包数据库**不算**错误）/ 未装（installed=false）；服务状态仍可经 systemd 探测 | site-mgmt D-01「投影真实性」同口径；包管理器数据库与 systemd 为事实源；十条目探测成本可接受；W1 实机缺陷 2（未装误显「探测不可用」）修复口径；v1.3 Node 运行时型版本经 `node --version` 查询（FR-08②，二进制缺席 version=null 不虚构），服务态/自启态 null（无单元不发起查询，⚠️A17） |
| D-02 | **编译期目录与映射表**（⚠️A1/A7）：env_type 十值目录（v1.1 六→七 +MongoDB；v1.3 七→八 +Node.js ⚠️A16；v1.4 八→九 +Python；v1.13 九→十 +PostgreSQL，Node 目录条目见 4.2.1；显示名/描述/关联模块提示）与每发行版族映射为编译期常量，非用户可配；**映射表结构 v1.1**：包名=有序候选数组（检测任一命中即已装；安装取首选〔发行版原生优先，MongoDB 例外=mongodb-org〕；卸载移除实际命中者）+ systemd 单元名=规范全名（.service 后缀，⚠️A8/D-13）+ php-fpm apt 系版本化单元（phpX.Y-fpm.service）经 systemd ListUnits 前缀扫描解析；目录扩展走面板版本迭代 | BA ⚠️A1/A7 拍板 + v1.1 修订（多候选覆盖官方源自装形态 docker-ce/mysql-community-server；Ubuntu php-fpm 版本化单元实况） |
| D-03 | **通道探测与双系择一**（⚠️A2）：exec.LookPath 探测 apt/dnf/yum（R-08，非 shell、非外呼）；择一规则=apt 存在→apt；否则 dnf→dnf；否则 yum→yum；皆无→通道不可用（ENV_001 前置拒绝变更接口，列表如实标注）；全部安装/升级/卸载命令经择一族执行 | Debian/RHEL 双系支持矩阵（install.sh 同源）；探测为二进制存在性检查零副作用 |
| D-04 | **异步任务与同环境互斥**（⚠️A3）：install/uninstall 同步校验（通道/envType/已装态/在途互斥 ENV_003）→ INSERT env_install_task（status=pending）与发起审计同事务 → 立即返回 taskId；worker goroutine（wg 编排，创建即触发非轮询调度）消费：running 落库 → 执行命令链 → 终态（succeeded/failed）落库 + 终态审计；互斥=创建事务内判定同 env_type 存在 pending/running 即拒（SQLite 单连接写串行保证原子）；任务取消不做（OUT-4）；**重启恢复**：启动扫描 running 任务标 failed（error=「面板重启中断」），worker 不续跑（包管理器中断态不安全） | prd FR-03/FR-05/N2；与 backup_run 执行互斥（idx 部分唯一索引）同构但互斥粒度为 env_type（一环境一任务） |
| D-05 | **升级=重装幂等**（⚠️A4）：install 对已装环境不拒绝——任务 action 按实况判定（未装=install / 已装=upgrade）；执行链统一「刷新包索引 → [仓库代配] → 安装仓库最新版」；重复升级终态一致。**v0.1.3a 实机补丁**：apt 系一律 `apt-get`（apt 无稳定脚本接口）+ `DEBIAN_FRONTEND=noninteractive` + `--force-confdef/--force-confold`（dpkg conffile 交互提示无 stdin 必败；本地已改配置保持现版、新版 .dpkg-dist 旁置） | ⚠️A4 拍板；「检测可升级版本并提示」已由 C5 落地（D-24，⚠️A21），非二期 OUT；conffile 保守策略=无人值守绝不静默覆盖生产配置 |
| D-06 | **官方仓库代配**（⚠️A2/⚠️A10）：映射表 needsVendorRepo 标志的环境-族组合（v1.1 清单：MongoDB 三系〔mongodb-org 不在任何发行版官方源〕+ RHEL 系 docker-ce；apt 系 docker 装发行版原生 docker.io 不代配；MySQL 官方源不代配——Debian12 无 mysql-server 属已知限制如实失败呈现；**v1.3 +Node 三系**〔nodejs LTS 轨道不在发行版官方源，NodeSource 官方源代配 ⚠️A16〕），任务执行链在**索引刷新之前**写入发行版仓库源配置（v1.1 次序前移：新源须参与本次 update/makecache）；实现（v1.1 落定，v1.0 为空转日志）：按 /etc/os-release 判定（ID/ID_LIKE + VERSION_CODENAME/VERSION_ID）目标发行版与代际，支持矩阵外组合任务 failed 如实（不写任何文件）；apt=写 /etc/apt/sources.list.d/mongodb-org-8.0.list（signed-by 引用面板 HTTPS 下载的官方公钥 .asc，经 Go net/http 落 /usr/share/keyrings/mongodb-server-8.0.asc，不依赖 curl/gpg 外部命令）；dnf/yum=写 /etc/yum.repos.d/{mongodb-org-8.0,docker-ce}.repo（gpgkey URL 内联，$releasever/$basearch 由包管理器展开）；**v1.3 Node**：apt=写 /etc/apt/sources.list.d/nodesource.list（NodeSource nodistro 统一代际 `deb [arch=… signed-by=/usr/share/keyrings/nodesource.asc] https://deb.nodesource.com/node_22.x nodistro main`，公钥经面板 HTTPS 下载 deb.nodesource.com/gpgkey/nodesource-repo.gpg.key；发行版身份限 debian/ubuntu、架构限 amd64/arm64——官方脚本同限定）；dnf/yum=写 /etc/yum.repos.d/nodesource-nodejs.repo（baseurl=rpm.nodesource.com/pub_22.x/nodistro/nodejs/$basearch，gpgkey=ns-operations-public.key，module_hotfixes=1 模块化过滤放行；RHEL 系主版本 8/9）；矩阵外组合同样 failed 如实零写入；文件写入经 os.WriteFile 字面量路径（R-08 非命令拼接；公钥内容校验 PGP armored 头防错页落盘）；写入动作独立审计 env_repo_configured（object_type=env，object_id=envType，detail 含路径与发行版判定结论）；写入/下载失败任务终态 failed（不进入安装步骤）；公钥下载与文件写入提供注入点（测试环境无关，CI 预防） | ⚠️A2 拍板（面板代配并审计留痕）+ v1.1 ⚠️A10 补真实现（MongoDB 8.0 轨道 ⚠️待主会话终确认）；R-08 文件写入非命令拼接。**v0.1.3b 实机补丁**：apt 单行源多选项以空格分隔（逗号把 signed-by 并入 arch 值被静默吞掉 → NO_PUBKEY；WSL noble 复现+验证），组件仅 multiverse/main 无附加 |
| D-07 | **卸载保守与风险提示两层**（⚠️A6，PRD FR-04 落地口径）：uninstall 前置已装校验（ENV_004）；执行包 remove（保留系统配置与数据目录，无 purge 选项）；强确认交互归前端（NModal 呈现：本域服务运行实况警示 + 关联模块静态影响文案），**服务端不硬阻断**（知情决策）；风险提示数据=env/list 实况（服务 running 态），无跨模块动态计数（OUT-9） | ⚠️A6 拍板；与 firewall FW_005 两段式的差异=无危险端口类硬阻断语义，知情决策口径 |
| D-08 | **任务输出尾部采集**：执行中 ring 缓冲采集 stdout/stderr 合并尾部 TASK_OUTPUT_TAIL_LINES=200 行；running 阶段每次追加即更新 output_tail 列（低频写入量级小，避免 running 中详情无输出可看），终态定格 | prd FR-05 排障呈现；行数上限防失控 |
| D-09 | **服务操作复用 SysdGateway**：start/stop/restart/enable/disable 经 service-mgmt 同一 systemd 网关实现（进程内适配器共享非模块调用）；单元名经映射表（⚠️A7）；操作等待终态语义与 service-mgmt 一致；操作对象限定目录环境单元（不开放任意单元名入参，R-14：请求仅 envType）；**v1.3/v1.4 运行时型排除（⚠️A17/A18）：node/python 无服务单元不在操作对象集，ServiceOp 前置拒绝 ENV_006 不发起 systemd 调用**；**v1.8（W-05）：服务操作须检查 JobResult——`Succeeded=false` → ENV_006，`data.reason` 取 systemd 的 Reason（如 `exit-code`、`timeout`）；等待超时（ErrJobTimeout）同码 ENV_006，reason=「服务操作超时（90 秒内未完成）」；v0.6.x 实况丢弃 JobResult 只看 err（service/envmgmt/dto.go L183–187），代码阶段修正** | AA 附录B 契约；防任意单元操作越界面（service-mgmt 保持通用治理）；W-05：JobResult 检查与 app-mgmt D-10 同源修正 |
| D-10 | **包操作最小权限与超时**：全部包命令字面量参数数组（R-08）；PKG_OP_TIMEOUT=600s（安装可达数分钟）单命令超时，超时终止进程组任务终态 failed（error=timeout）；命令执行不经 shell、无用户输入拼接（envType 经映射表转包名，无注入面） | prd 第五部分 R-08/最小权限拍板；timeout 按 failed 终态记不扩枚举（backup_run 超时同构） |
| D-11 | **任务台账全量保留**：不建清理任务（低频操作量级小；避免常驻清理 goroutine）；列表分页查询（公共分页约定） | N1 锁定项 |
| D-12 | 混合模式（MIXED）声明：全部对象实际为自管（无外部数据同步源；包管理器为本机通道非数据源），不设 manage_mode 字段，权限管控按角色区分（ADR-018） | 分册 Step 2 默认混合模式；本模块无托管侧 |
| D-13 | **systemd 单元名规范全名**（⚠️A8，v1.1）：目录映射单元名一律含 .service 后缀（nginx.service 等；mongod.service 随 MongoDB 入目）。根因：EnableUnitFiles/DisableUnitFiles 的 DBus 契约对单元名做 unit_name_to_type 校验、**无后缀补全**——无后缀名直接回 org.freedesktop.DBus.Error.InvalidArgs（W1 实机缺陷 1：enable nginx 报错逐字吻合；StartUnit/StopUnit/RestartUnit/LoadUnit 有服务端 .service 补全故 start 正常仅 enable/disable 报错）；SysdGateway 编组（as+bb / as+b）本身正确零改动 | W1 实机缺陷 1 根因定位（systemd dbus-manager.c 行为）；统一全名消除两类方法不对称 |
| D-14 | **已装查询未装判定口径**（⚠️A9，v1.1）：apt 分支改 `dpkg-query -W -f=${Status} ${Version}`——以 Status 数据字段判定（install ok installed / hold ok installed=已装；deinstall ok config-files / unknown ok not-installed=未装），不依赖本地化消息文本；命令 Env 注入 LC_ALL=C（沿 DEBIAN_FRONTEND 注入先例，输出确定化）；退出码非 0 且输出含 "no packages found matching" = **未装**（包名完全不在 dpkg 数据库——W1 缺陷 2 根因：该形态被误归通道错误）；rpm 分支退出码 1 且输出含 "not installed" = 未装；其余非 0 = 条目级探测错误（installed=null，D-01 三态）；候选包名数组由 service 层逐候选调用本查询编排（任一命中即已装，全部未装=未装，任一真错误且无命中=探测不可用） | W1 实机缺陷 2 根因（dpkg-query no-packages-found 分支未覆盖 + locale 影响 + 单候选映射）；数据字段判定优先于消息文本匹配 |
| D-15 | **安装后配置就绪触发与归属**（⚠️A11，v1.2）：worker 执行链在 Install/Upgrade 包操作**成功后**追加 post-install bootstrap 独立步骤（卸载与非数据库环境无此步骤）；仅 env_type ∈ {mysql,redis,mongodb} 触发。职责切分：**env-mgmt** 负责服务就绪（经 SysdGateway 幂等 start 目录单元，D-19）+ 消费 OHS + 引导结果回写任务台账；**database-mgmt** 负责建账户/设密码/注册实例与凭据（经进程内 OHS `BootstrapAfterInstall(ctx, engine, actorName) → BootstrapOutcome{Status, Note, InstanceID}`，单向依赖 env-mgmt→db-mgmt，与 cron-backup 消费 DumpStream 同构，契约见 api-database-mgmt.md §5.1）。引导失败**不改变包安装终态**（D-18） | D0 拍板（装完即配置就绪）；实例与凭据生命周期归 db-mgmt 实例层（四层分界），env-mgmt 止步触发与呈现 |
| D-16 | **引导通道与账户**（⚠️A12，v1.2，D0 拍板 Q1/Q2/Q4）：引导通道区别于 TCP+密码验证通道——**MySQL** 经 unix socket 以 root auth_socket 免密建连（面板 root 运行，dbmysql 网关 `--socket` + `-u root` + 空 MYSQL_PWD；socket 取 DISCOVERY_PROBE_SET 候选逐一尝试），CREATE USER **dougong@localhost** IDENTIFIED BY 随机强密码 + **GRANT ALL PRIVILEGES ON *.* WITH GRANT OPTION**（不动 root auth_socket）；**Redis** redis-cli 连 localhost:6379（初始免认证）CONFIG GET requirepass 判未设→CONFIG SET requirepass 随机密码 + CONFIG REWRITE 持久化（新密码认证）+ CONFIG GET bind 校验本机；**MongoDB** mongo-driver 免认证连 localhost:27017（localhost exception）admin 库建 dougong root 角色用户随机密码。随机强密码 crypto/rand（BOOTSTRAP_PASSWORD_BYTES=24 → base64url 32 字符）；注册经治理通道 TCP Ping 验证新凭据→AES-256-GCM 密文 UPSERT db_instance（db-mgmt CredentialVault/db-cred.key）；**密码永不回显**（审计 detail/任务输出/响应/BootstrapOutcome.Note 均不含密码） | D0 拍板 Q1（dougong@localhost）/Q2（ALL WITH GRANT OPTION——支撑 db-mgmt 三档授权 all 档）/Q4（CONFIG SET+REWRITE）；MySQL host 依赖默认名字解析（skip-name-resolve=OFF），开启后 TCP 落空如实呈现引导失败 |
| D-17 | **引导幂等保守**（⚠️A13，v1.2）：db-mgmt BootstrapAfterInstall 前置——目标本机默认 identity 已配置凭据（credentialsSet）→ skipped；引擎侧已存在配置（MySQL dougong 账户已存在 / Redis requirepass 已设 / MongoDB 已有用户或已开鉴权）→ skipped（不覆盖用户已有配置、不重置密码，conffile 保守先例）；skipped 携带 Note 说明。已装/已配置环境重复安装/升级不重复引导（重跑终态一致）。引导动作审计 env_bootstrap（env-mgmt 侧）+ instance_bootstrapped（db-mgmt 侧，脱敏） | D0 拍板；用户已有配置不覆盖；与 D-05 升级幂等同哲学 |
| D-18 | **引导失败独立维度**（⚠️A14，v1.2，D0 拍板 Q3）：env_install_task **+bootstrap_status TEXT NULL CHECK(in succeeded,failed,skipped) + bootstrap_note TEXT NULL**（NULL=无引导步骤）；任务 status 仍为包操作四态结果——安装成功但引导失败 → status=succeeded + bootstrap_status=failed + note 原因；引导结果与任务终态**同事务定格**（Finish 扩展，SQL #7/#10）；task/list·detail 响应 +bootstrapStatus/bootstrapNote（interface_changed，无新接口）；前端任务详情引导结果横幅（succeeded=已就绪可到数据库管理治理 / failed=已安装·引导失败+原因+「重新安装/升级以重试引导」/ skipped=保守跳过说明）；恢复路径=重新安装/升级（幂等重跑引导，无新重试接口） | D0 拍板 Q3；不混淆「已装」与「可治理」；引导结果非新状态机（domain-model v1.22 辨析） |
| D-19 | **引导服务就绪与超时**（⚠️A15，v1.2）：bootstrap 前 env-mgmt 经 SysdGateway 幂等 start 目录 DB 单元（start 对已运行无副作用；enable 不强制，沿 ⚠️A5）；db-mgmt 引导建连有界重试等待引擎就绪（**BOOTSTRAP_READY_TIMEOUT=60s**，间隔 2s 重试，超时→bootstrap_status=failed note=引擎未就绪）；引导各步受 ctx 超时约束（包操作链路上界外另计，单引擎引导 ≤BOOTSTRAP_READY_TIMEOUT+建连/命令超时）；**全注入化**——MySQL socket 建连/Redis CONFIG/MongoDB 建用户/凭据注册均经网关接口注入替身，零 runner 实况引擎依赖（CI 环境耦合第 7 起预防；引擎实联归 Linux 冒烟） | D0 拍板（⚠️A5 细化）；MySQL 首装初始化数据目录可达数十秒，有界重试承载；CI 预防沿 v0.1.2 教训 |
| D-20 | **Node 环境随装 PM2**（⚠️A19，v1.5，ADR-033）：Node 的 install / upgrade 任务在 nodejs 主包成功后追加两步——NpmInstallGlobal(pm2) → Pm2Startup（pm2 startup systemd，仅 Linux）；**两步均尽力而为**：失败写警告日志并往任务输出环追加 [warn] 注记，不改变任务终态、不触发重试语义（Node 环境本身已装好）；已装 Node 但缺 PM2 的存量主机经「升级」动作补装（与 v1.4 pip 补装同一机制）；uninstall 不执行任何 PM2 命令（面板无法判断是否仍有项目依赖 PM2 里保存的进程列表）；PM2 就绪度探测只查可执行文件、不执行 pm2 命令（实测任何 pm2 命令都会自动拉起守护进程，就绪度探测不应有此副作用） | 用户拍板 Node 项目由 PM2 托管（Gate 1）；PM2 是 Node 的随装件而非环境条目，故不新增 env_type、不建表；尽力而为是为了不让一个辅助组件的安装失败把 Node 环境标成失败；pm2 startup systemd 仅 Linux 可用，本机 Windows 无法验证（归服务器实机） |
| D-21 | **环境设置页与环境主配置文件编辑**（v1.6 补登，v0.6.0 已发布，⚠️A20）：每个已装环境一张设置页——`GET /env/env/profile` 一次取回条目实况 + 是否有服务（hasService）+ 配置文件清单 + 常用项当前值；**可编辑文件=内置清单**（4.2.1 配置文件清单表；按发行版常见路径探测，apt 系 php.ini / www.conf 经通配符定位版本化目录）；内容经 `GET /env/env/config-file` 全文读取、`POST /env/env/save-config-file` 全文保存（**读写均受 CONFIG_FILE_MAX_BYTES 约束，v1.7 D-26**）；**保存管线**：读取大小前置（原文件与提交内容均 ≤ 上限）→ 读原内容留在内存 → 写入（0644）→ 配置校验（nginx：`nginx -t`，二进制缺失视为校验失败；Apache：apache2ctl / apachectl configtest 或 httpd -t，找不到校验器则跳过；其余环境不校验）→ 校验失败**还原原内容**并返回 ENV_008 → 通过后**生效并把生效结果带回界面（v1.7，D-25）** → 审计 env_config_updated（detail 不含内容，含生效结果）；文件 IO 与校验命令经注入面（测试可伪化）；**不落备份文件**（原内容仅在保存管线内存中保留，保存成功后无历史版本——历史版本回看不做，prd OUT-15） | v0.6.0 已发布实况（internal/service/envmgmt/config.go）；只开放环境主配置文件、不开放站点/实例配置——与 OUT-8 四层分界一致；「先校验再生效、失败还原」与 site-mgmt R-06 写入管线同一思路，对象是环境自身的配置文件；生效结果回报口径见 D-25（v1.7 设计补全，原 prd 待对齐-7 已裁决；v0.6.0 实况为生效失败不回报、nginx 重载失败自动回退重启且结果丢弃） |
| D-22 | **常用设置=清单驱动的整行替换**（v1.6 补登，⚠️A20）：每环境一张编译期清单（4.2.1 常用项清单表：键 / 显示名 / 提示 / 控件类型 text·number·switch / 所属文件 / 匹配正则 / 写回模板 / 开关取值）；读取=按正则捕获当前值（文件不存在或未找到 → 空串；**v1.7：匹配到的是被注释的示例行且取值为占位符形态 `<…>`〔如 Redis 默认配置 `# maxmemory <bytes>`〕时同样为空串**）；保存 `POST /env/env/save-settings {envType, values}`——未知键 → AUTH_012 字段级（field=该键）；取值白名单 SETTING_VALUE_PATTERN（去空白后非空、≤64 字符）不合法 → ENV_008 data.reason=「取值不合法：{key}」；按键所属文件分组，**先在内存中算出每个涉及文件的新内容，再按清单顺序逐个写入；多文件时任一文件写入或校验失败 → 已写入的文件全部还原（全有或全无，v1.7 设计补全）→ 生效只做一次（D-25）**；涉及文件须 ≤ CONFIG_FILE_MAX_BYTES（D-26）；审计 detail={envType, keys, 生效结果}（不含取值）；只改提交的项（界面只提交改动过的项，D4）。**v1.10 大小类字段单位（fix 轮）**：settingDef +Unit（空=无），带单位字段（nginx client_max_body_size=m、php memory_limit/upload_max_filesize/post_max_size=M、redis maxmemory=mb）前端按「数字输入 + 固定 MB 后缀」渲染；保存时正整数自动补单位（256→256M），0（=不限制）/-1/异单位（1G/512k）原样进出由前端回退文本框；读取剥本字段单位回显数字（profile settings[] 每项 +unit，additive） | 面板不解析配置文件语法，只做受控的行级替换——实现简单、对发行版差异不敏感；取值白名单杜绝把换行/分号等注入配置（R-14）；整行替换而非字符级拼接，避免正则替换语义污染 |
| D-23 | **仓库版本列表与指定版本安装**（v1.6 补登，⚠️A22）：`GET /env/env/versions`——apt 系 `apt-cache madison <pkg>`、rpm 系 `dnf` 或 `yum list --showduplicates <pkg> --cacheonly`（参数数组，只读本机索引；**v1.8 W-04：rpm 系只读命令一律带 `--cacheonly`（dnf 用 `-C`，yum 用 `--cacheonly`），确保不触发联网刷新元数据；元数据过期时结果标记「缓存可能过期」而不自动刷新——需 RHEL 实机验证**），解析为去重保序的版本数组（rpm 系去除 epoch）；`current`=包数据库已装版本，「当前」标记=完全相等或任一侧前缀匹配（发行版给包版本加后缀，如 `1.24.0-1ubuntu3.x`），当前值不在列表时置顶补入；**列表顺序=命令输出顺序**（apt 新→旧；rpm 系不保证有序，前端原序呈现）；**v1.8（W-10）：每项增 `relation` 字段（newer / same / older），服务端按版本比较给出——apt 系经 `dpkg --compare-versions <v1> <op> <v2>`（op ∈ eq/lt/gt，逐一判定，退出码 0=关系成立、1=不成立、其余=命令失败如实报错；**代码对齐订正（2026-12-01）：原写 `apt-cache compare-versions`，该子命令在 apt 3.x 不存在〔apt 3.2.1 实测 Invalid operation〕，改用 Debian 同族权威工具 dpkg——同一 dpkg 版本比较实现，语义等价**），rpm 系优先 rpm 内建比较 `rpm --eval "%{lua:print(rpm.vercmp('<v1>','<v2>'))}"`（输出恰为 -1/0/1，与 rpm.labelCompare 同一底层 rpmvercmp 实现），`rpmdev-vercmp`（退出码 0=相同 / 11=前者新 / 12=前者旧）作回退，两者都不可用 → relation=null（不虚构；原备选 `dnf repoquery --latest-limit=1` 未采用）（参数数组，R-08）；version 与 current 完全相等时直接 same 不发比较命令；current 为空（未装）时 relation=null；relation 为 additive 字段，前端据此在切换确认弹层写明「目标版本比当前新 / 相同 / 旧」，降级（older）时对数据库类环境额外提示数据格式风险（PRD FR-11 ⑤、BA ⚠️A22 对齐）**；`POST /env/env/install` 增可选 `version`——格式白名单 VERSION_PATTERN（R-08：进入命令参数前收窄）否则 AUTH_012 field=version；带版本时 worker 调 `InstallAtVersion`（apt：`pkg=ver`；rpm 系：`pkg-ver`；`-y` 与 conffile 保守选项沿 D-05），任务输出环注记 `[version] <ver>`；**动作仍按实况判定**（未装=install / 已装=upgrade——切到更旧版本也记 upgrade，不扩 env_task_action）；目标版本仅存内存（taskID→version），面板重启在途任务本就标 failed（I-04）故无需落库；发起审计 detail +version；候选包名=目录首选 | 复用既有安装任务通道、互斥与台账——零新表零迁移零新枚举；版本格式白名单是 R-08 的落地；切换在业务上就是一次安装/升级，差异仅在是否钉版本；W-04：rpm 系 `--cacheonly` 确保只读不联网（与 D-24 / ⚠️A21 / I-11 一致）；W-10：relation 由服务端计算，前端不自行推导版本先后（rpm 系列表不保证有序） |
| D-24 | **环境新版本检测**（v1.6，C5，⚠️A21）：①**只读、依据本机包索引**——不刷新索引、不联网：apt 系 `apt-cache policy <pkg>` 取 Installed / Candidate，candidate 存在且 ≠ installed 时再经 `dpkg --compare-versions <installed> <op> <candidate>` 判先后（op=lt 成立即有新版本；**代码对齐订正（2026-12-01）：原写 `apt-cache compare-versions`，该子命令在 apt 3.x 不存在，改用 dpkg——同 D-23 relation 比较**）；rpm 系 `dnf` 或 `yum check-update <pkg> --cacheonly`（**v1.8 W-04：rpm 系只读检测命令一律带 `--cacheonly`，确保不触发联网刷新元数据；元数据过期时结果标记「缓存可能过期」而不自动刷新——代码对齐订正（2026-12-01）：缓存过期判据为关键词启发式**——非 0/100 退出且输出（stdout+stderr）含 expired / cache-only / no cache / metadata 类关键词即判缓存可能过期（CacheStale），结论 null、note=「包索引缓存可能过期，无法判断是否新版本」；dnf/yum 元数据过期的真实退出码与文案需 RHEL 实机验证），退出码 0=无更新、100=有更新、其他=检测失败（均为参数数组）；②结论 `upgradeAvailable ∈ {true, false, null}` + `latest`（apt=Candidate；rpm 系=check-update 输出中的可更新版本）+ `note`（null 时说明：未安装 / 探测不可用〔实况探测失败，条目级 installed=null〕/ 包管理器通道不可用 / 检测失败或缓存可能过期原因）；**null ≠ false**——拿不到结论不冒充「已是最新」；③**服务端缓存**：进程内，键=envType+包管理器族，TTL UPGRADE_CHECK_CACHE_TTL=600s；同键并发请求合并为一次命令执行；安装/升级/卸载/切换任务进入终态时清除该 envType 的缓存；面板重启缓存清空；④两个读口：`GET /env/env/upgrade-check`（全部已装环境，列表页异步加载标记）与 `GET /env/env/versions` 响应 +latest / +upgradeAvailable（设置页版本栏，同一检测逻辑）；⑤只提示不升级——不产生任务、不写审计（查看类）；单条检测命令超时 UPGRADE_CHECK_TIMEOUT，超时 → 结论 null | D0 v0.7 C5「对已装环境提示有新版本可升；不自动升级」；取本机索引而非联网刷新——检测保持只读，「打开列表」不触发包索引刷新这类写动作（索引刷新只在用户发起升级任务时发生，D-05）；缓存与合并——rpm 系单条检测可达数秒，不能每次列表请求都逐环境执行；口径零 DDL 零枚举 |
| D-25 | **配置生效结果回报（v1.7 设计补全，用户裁决 2026-11-30；原 prd 待对齐-7）**：保存管线在文件写入并校验通过后执行一次「生效」——①**前置**：目录条目无服务单元（hasService=false）→ 不生效（outcome=skipped，reason=「该环境没有需要重新加载的服务」）；有单元但服务当前未运行（activeState≠active）→ 不生效（outcome=skipped，reason=「服务当前未运行，新配置将在服务下次启动时生效」），**不因保存而启动服务**；②**nginx 且运行中**：`nginx -s reload`（参数数组，超时 CONFIG_APPLY_TIMEOUT）——退出码 0=已生效（action=reload）；非 0 或超时=生效失败（action=reload），原因取命令输出（截断 ≤ CONFIG_APPLY_REASON_MAX_BYTES）；**不再自动回退为 RestartUnit**（v0.6.0 实况：重载失败后自动重启且结果丢弃）；③**其余有单元且运行中**：RestartUnit（SysdGateway，等待 Job 终态 ≤90s，与 service-mgmt D-01 同口径）——`JobResult.Succeeded`=true=已生效（action=restart）；false=生效失败，原因=「服务重启失败（{JobResult.Reason}）」；等待超时（ErrJobTimeout）=生效失败，原因=「服务重启超时（90 秒内未完成），服务可能仍在启动中」；**v1.8（W-11）：Docker 的 daemon.json 保存后自动重启 Docker 守护进程会中断全部运行中的容器（除非已启用 live-restore）——PageSpec 在保存前弹强确认「保存后会自动重启 Docker，正在运行的容器会中断（除非已启用 live-restore）」，确认后才保存并生效；「自动重启 vs 改手动」这一产品选择列给用户定，两种选择都需要此警示**；④**生效失败不回滚文件**：文件已通过校验且为用户想要的内容，失败原因通常在服务进程一侧——回滚不能解决问题且会丢失编辑；生效结果经响应 `apply` 结构带回（4.1.4），界面按 PageSpec 呈现警示与「重启服务」入口；⑤**响应语义**：保存成功恒为 `code=0`（文件已写入并留审计），生效结果只在 `apply.outcome` 表达——不另设错误码，避免前端把「已保存但未生效」当作「未保存」而丢弃刚保存的内容；`apply.outcome` 取值 `applied` / `failed` / `skipped` 为编译期结果值（非枚举池条目）；⑥审计 `env_config_updated` detail 增 `applyOutcome` / `applyAction`；⑦再次保存同一内容会重新尝试生效（保存即重试通道之一）；⑧「重启服务」入口复用既有 `POST /env/service/restart`（经确认弹层，PageSpec），不新增接口 | 用户裁决（不回滚文件、如实提示失败原因、给出重新加载服务入口）；不设新错误码的理由见⑤；取消 nginx 自动回退重启的理由：重启有中断，应由管理员经入口显式决定——与四类操作二次确认补齐（prd FR-06/FR-11）同一取向 |
| D-26 | **配置文件读取大小上限（v1.7 设计补全，用户裁决 2026-11-30；原 prd 待对齐-8 之一）**：编译期常量 `CONFIG_FILE_MAX_BYTES = 1,048,576`（1 MiB），作为面板读写环境主配置文件的唯一上限——①`GET /env/env/config-file` 读取前取文件大小，超限 → ENV_007 `data={path, sizeBytes, limitBytes, reason}`，reason 写明上限（「文件大小超过读取上限 1 MB，无法在面板中打开」）；②`GET /env/env/profile` 的 configFiles[] 增 `sizeBytes`（不存在为 null）与 `tooLarge`（additive）；超限文件不读内容，其常用项当前值为空串；③`POST /env/env/save-config-file`：提交 content 字节数超限 → AUTH_012 field=content（写入前拒绝）；原文件已超限 → ENV_007（无法在不读取原内容的前提下安全保存）；④`POST /env/env/save-settings`：涉及文件超限 → ENV_007；改写后内容将超限 → ENV_008（写入前拒绝）；⑤请求体上限 = CONFIG_FILE_MAX_BYTES + 64 KiB JSON 开销（MaxBytesReader 双保险，沿 dbmgmt 先例），超限 → AUTH_012 field=body（正常界面不可达——前端在提交前已按 CONFIG_FILE_MAX_BYTES 拦截）；⑥主配置文件通常 KB 级（php.ini 约 70~90 KB、redis.conf 约 100 KB），1 MiB 留足余量，同时约束响应包络与编辑框渲染 | 用户裁决（读取加大小上限、超限拒绝并提示上限、上限为编译期常量写进 api）；不设新错误码：ENV_007「配置文件不可用」已覆盖「不可查看」语义，data 携带机器可读的 sizeBytes / limitBytes 供前端标注；取 1 MiB：覆盖发行版默认配置体量且远低于内存与响应风险线 |
| D-27 | **包与扩展清单通道（v1.9，⚠️A23/D0 Q1~Q3）**：`GET /env/package/list`——三类环境三个事实通道，全部只读命令（R-08 参数数组，PKG_LIST_TIMEOUT=30s 沿 QUERY_TIMEOUT 量级）、零台账投影（I-06 同哲学）：①**php_fpm（manager=distro）**：清单=已装 php-\* 扩展包查询（apt 系 `dpkg-query -W -f='${Package}|${Status}|${Version}\n' 'php-*'`、rpm 系 `rpm -qa --qf '%{NAME} %{VERSION}-%{RELEASE}\n' 'php-*'`，Env 注入 LC_ALL=C 沿 D-14），**apt 系必须带 `${Status}` 并只保留 install ok installed / hold ok installed 两态**（Gate 1 订正 W-07，实机只读核对 Ubuntu 24.04：`dpkg-query -W 'php-*'` 会连同包数据库里「已知但未装」的包名一并返回〔状态 unknown ok not-installed、版本为空——一台机器 114 行里 98 行是这种〕，不过滤就会列出几十个根本没装的扩展；已卸载留配置的 deinstall ok config-files 行同样剔除）；service 层按**编译期基础包排除清单**（按去掉版本段后的名称匹配：common/cli/fpm/cgi/dev/pear/phpdbg/embed 与主包 php）滤除运行时基础包（主包卸载属「环境卸载」不属扩展管理）；**apt 系清单只呈现带版本段的真实扩展包 phpX.Y-<名>，不带版本段的元包（php-<名>，如 php-mysql→php8.3-mysql）不单列**——元包只是指向真实包的空壳（版本形如 2:8.3+93），单列会让同一扩展出现两行、卸掉空壳后扩展仍在（实机：php-curl 与 php8.3-curl 并存）；**规则局限（代码对齐订正，2026-12-10）**：按「不带版本段即元包」判定，个别不带版本段的真实库包（同样以 php- 开头）会被一并隐藏——已知局限，实机遇到再按包数据库的依赖关系收窄；rpm 系无元包层，按名全列；显示过滤只作用于清单呈现，**已装判定（升级/卸载前置 ENV_012）一律以包数据库状态查询为准**；**基础包名卸载服务端拒绝**（AUTH_012 field=packageName——基础包不在清单里，移除 PHP 运行时请走「环境卸载」强确认通道；用户确认 2026-12-09）；apt 卸载真实包时依赖它的元包由 apt 连同移除，输出尾部如实呈现（实机模拟核对 apt-get -s、不改系统：卸载 php8.3-curl 连同元包 php-curl 一并移除，只卸元包则真实包仍在——元包不单列的依据；卸载基础包 php8.3-common 会连锁移除 15 个包即整个 PHP——基础包拒绝卸载的依据）；`php -m` 已加载扩展作 loadedExtensions 参考区（envpack 自持实现，与 toolx.PhpExtensions 同口径：30s/小写归一/段标题与空行剔除——适配器边界不跨模块借用；php CLI 缺席=null 不显示参考区、不影响包清单；标注内置扩展不能单独卸载）；**不做扩展名↔包名映射**（安装弹窗用户输入 php- 前缀包名，包不存在由包管理器如实报错）；②**python（manager=pip）**：`python3 -m pip list --format=json --disable-pip-version-check`（不依赖 pip3 独立可执行名，沿 ProbePipAvailable 口径；解析容错：剥离 pip 可能前置输出的警告行再取 JSON）；PEP 668 标记探测结论经响应字段 externallyManaged 下发（安装弹窗提示的数据源，Gate 1 订正 W-09）；清单含发行版经 apt 安装的 Python 包（pip 元数据同样收录 dist-packages，如实呈现不另标来源）——装卸这类包会动到系统组件，受保护系统的提示对它们同样成立；③**node（manager=npm/bun/pnpm）**：管理器集=LookPath+--version 检出（npm 随 nodejs 恒有 ⚠️A16；bun/pnpm 检出才纳入管理——**未检出的可由面板经 npm 代装（用户裁决 Q3/Q10，见 D-32）**），响应携带 managers[]（name/available/version）供前端二级页签；**bun 清单命令在全局目录为空时退出码非 0 且报 No package.json was found——按空清单处理不报错〔本机实测 bun 1.4.3〕；pnpm 清单 JSON 输出为数组形态〔本机实测 pnpm 12.14.0〕，解析取数组首项的 dependencies**；清单：npm `npm ls -g --depth=0 --json`（**退出码非 0 但 stdout 含可解析 JSON 时容忍解析 + note 如实**——npm ls 对缺失依赖树会非 0 退出）、pnpm `pnpm list -g --depth=0 --json`、bun `bun pm ls -g` 文本解析（**bun 无稳定 JSON 输出，格式随版本漂移——解析失败 → packages=[] + note「未能解析包清单输出」不虚构，输出格式实机验证归 prd 待对齐-9**）；**不做跨管理器聚合视图**（同名包在 npm 与 pnpm 全局各装一份是常态，聚合制造「卸了还在」错觉）；④前置：envType ∈ 十值（ENV_002）→ 支持包管理子集 {php_fpm, python, node}（否则 ENV_009 reason=「该环境不提供包与扩展管理」）→ 已装（ENV_004）→ manager 组合合法（AUTH_012 field=manager）→ 管理器二进制检出（ENV_009）；清单为空 → packages=[] + note（非错误）。**清单请求省略 manager 且默认管理器未检出时的回退（代码对齐订正，2026-12-10；Gate 2 用户确认）**：依次试其余候选管理器、取第一个检出的（如 npm 缺席而 bun 在），响应 manager 如实为实际使用的管理器；显式指定 manager 的请求不回退（如实 ENV_009）；**变更类接口（install/upgrade/uninstall/versions）一律不回退**——省略 manager 即默认管理器，不替用户换通道装包。前提说明：原文「npm 随 nodejs 恒有」（⚠️A16）未覆盖 npm 被卸载的情形，而 npm 卸载仅警示不拒绝 | D0 Q1~Q3 口径（2026-12-09 用户拍板）；php-* 包通道=ExtraPkgsByFamily 既成先例（apt 元包 php-mysql 等，见 D-30 代码对齐订正）；pecl OUT（源码编译冲突 OUT-16）；`php -m` 直接作管理清单会混入内置模块（Core/date/json）造成「列表里有但卸不掉」的虚假 affordance，故管理对象=包、php -m 仅参考 |
| D-28 | **包任务台账与双层互斥（v1.9，⚠️A23/D0 Q5）**：新表 **env_package_task**（5.3，迁移 027_env_package_task.sql 纯建新表无表重建）——与 env_install_task 同构（四态机 pending→running→succeeded/failed、输出尾部 200 行、PKG_OP_TIMEOUT=600s、重启恢复 running→failed「面板重启中断」+ pending 一并终态化——RecoverInFlight 扩展扫两表）、**status/action 复用 env_task_status/env_task_action 取值域**（同域不另立枚举——区别于 db-tools/app-mgmt 跨域独立先例；DDL CHECK 同值）；差异字段：+manager（package_manager 五值 CHECK）+package_names（TEXT JSON 数组——单包一项、批量卸载多项）**+version（TEXT，默认空串=未指定；用户裁决 Q8 增补——指定版本安装/切换的目标版本落台账，D-31）**；**env_type CHECK 收窄三值**（php_fpm/node/python，R-14 数据库层兜底）；**无 bootstrap 两列**（包任务不触发安装后引导/仓库代配/PM2 随装——D-15/D-06/D-20 均限环境本体任务）。**双层互斥**（创建事务内跨两表判定，SQLite 单写者串行原子，I-01 语义扩展）：①包级——同 env_type+manager 存在 pending/running 包任务 → ENV_011 data.taskId（npm 与 bun 全局目录不同可并行）；②环境级双向——创建包任务时查 env_install_task 同 env_type 在途 → ENV_003 data={taskId, taskScope:"env"}；**既有环境任务 createTask 的互斥判定同步扩展**查 env_package_task 同 env_type 在途（任一 manager）→ ENV_003 data={taskId, taskScope:"package"}（additive data 字段）；dpkg 全局锁为兜底非唯一防线（互斥是 UX 前置——避免晦涩 lock 报错）。worker 执行链：distro 通道 install/upgrade 先 RefreshIndex（⚠️A4 同构）再 Install / InstallAtVersion〔指定版本，D-31〕/ InstallOnlyUpgrade、uninstall 不刷新沿 D-07；pip/npm/bun/pnpm 直执行（pnpm 全局命令注入 PNPM_HOME 与 PATH，D-32）；批量卸载=**逐包串行**、输出环逐包 `[pkg <名>]` 注记、任一失败任务 failed（error 写明失败包名）、**已成功卸载不回滚如实呈现**（卸载无还原语义）；任务终态使前端重拉清单（服务端无缓存可失效） | D0 Q5 口径（2026-12-09 用户确认）；独立建表沿 tool_deploy_task/app_task 先例（寻址维度 envType+manager+包名 三维、互斥粒度不同，复用 env_install_task 需扩 action CHECK+两列〔表重建〕且污染环境列表 runningTaskId 归组语义）；批量仅卸载（D0 Q4：安装/升级批量的部分成功语义无法压缩为单一终态） |
| D-29 | **包名白名单与命令安全（v1.9，⚠️A23/D0 Q2/Q6）**：包名进入 argv 前逐 manager 白名单正则收窄（编译期常量 PACKAGE_NAME_PATTERNS，R-08 沿 ValidPkgVersion/VERSION_PATTERN 先例），不合 → AUTH_012 field=packageName：pip `^[A-Za-z0-9]([A-Za-z0-9._-]*[A-Za-z0-9])?$`（PEP 503 规范名，不含 extras/版本说明符，≤128）；npm/bun/pnpm `^(@[a-z0-9~][a-z0-9-._~]*/)?[a-z0-9~][a-z0-9-._~]*$`（含 scoped 包，≤214；**代码对齐订正（2026-12-10）**：原写首字符类 `[a-z0-9-~]` 含连字符，与本行「首字符恒非 -」的自述矛盾，`-typescript` 这类名字会原样进入命令参数被当成选项——实现与本订正均收窄为 `[a-z0-9~]`，前端白名单同值、跨层测试逐字比对）；distro `^php([0-9.]+)?-[a-z0-9][a-z0-9.+-]{0,63}$`（php-<名> 或版本化 phpX.Y-<名>）——**三正则首字符恒非 `-`**，杜绝 argv 选项注入（如 --registry=恶意源）；**版本串白名单（用户裁决 Q8 增补，D-31）**：install 的可选 version 复用 VERSION_PATTERN（`^[A-Za-z0-9][A-Za-z0-9.+:~_-]{0,63}$`，D-23 先例），不合 → AUTH_012 field=version——首字符同样恒非 `-`；命令一律字面量参数数组不经 shell（R-08），distro 通道沿 apt-get 无人值守三保险（D-05）；**只允许系统级/全局级**（pip 无 --user、npm/bun/pnpm 恒 -g、PHP 恒系统包——请求无层级选项可注入，R-14 manager×环境组合校验）；**PEP 668**：以**当前 python3 自报的标准库目录**为准探测标记文件——`python3 -c 'import sysconfig; print(sysconfig.get_path("stdlib"))'` 输出目录下存在 `EXTERNALLY-MANAGED` 即受保护（Gate 1 订正 W-08：原写固定 glob `/usr/lib/python3.*/`，漏掉 Fedora/RHEL 系的 `/usr/lib64/python3.X/` 布局，python3 不在 /usr 前缀时又会误判）；标记存在时 pip install/uninstall 自动附加 `--break-system-packages`（面板=系统级运维工具 root 责任自担，D0 Q2 用户确认 2026-12-09；确认弹窗与任务输出如实注记「该系统的 Python 受发行版保护，面板以系统级方式安装」；标记不存在不附加）；npm 安装复用既有 NpmInstallGlobal（--no-audit --no-fund --registry tools.npm_registry 镜像注入沿 ADR-033；bun/pnpm 代装同走此通道，D-32）；bun/pnpm 命令不注入镜像（其自身源配置不做，OUT-21）；pip/npm/bun/pnpm 安装联网=**用户主动 R-09 例外语义**（app-mgmt pip/db-tools npm 先例同判；清单查询纯本机只读；**可用版本列表查询同样联网，用户打开版本选择时才查——并入同一例外，D-31**）；卸载/升级前置已装校验（包数据库/元数据状态查询，不以显示过滤后的清单为准，未装 → ENV_012 data.packageName 如实拒绝非静默成功；distro 通道基础包名卸载直接拒绝 AUTH_012——基础包不在清单里，移除 PHP 运行时属环境卸载〔用户确认 2026-12-09〕；批量卸载任一包未装 → 整体拒绝指明包名——沿常用设置「整行拒绝」哲学避免部分执行歧义） | D0 Q2/Q6 口径（2026-12-09 用户拍板）；白名单正则是 R-08 的落地（与 VERSION_PATTERN 同思路）；--break-system-packages 为敏感项已单列请用户确认，裁决=自动附加并提示（备选「拒绝并引导 venv」会使 Debian 12+ 整体不可用，与用户诉求相悖） |
| D-30 | **面板依赖包卸载警示（按实际使用情况判断）与 PHP 生效提示（v1.9，⚠️A23/D0 Q7；用户裁决 2026-12-09 改选「按实际使用情况判断」，原「编译期清单命中即警示、无跨模块动态检测」不采纳）**：①**编译期面板依赖包警示清单 PANEL_DEPENDENCY_PACKAGES**（非用户可配，随面板版本更新）——包与它影响的面板功能：npm 全局 pm2（「PM2 由面板随 Node 安装，用于应用管理的 Node 项目托管；卸载后 Node 项目将无法启动，可在环境管理升级 Node 补装」）/mongo-express（「mongo-express 是数据库工具集成部署的组件；卸载后该工具不可用，可到数据库工具页重新安装」）/npm（「npm 是 Node 自带的包管理器；卸载后无法再管理全局包，重新安装 Node 可恢复」）/**bun·pnpm 本体（用户裁决 Q3 增补：「{name} 是经 npm 安装的包管理器；卸载后用它装的全局包无法再经面板管理，重新安装可恢复」）**；distro 按去版本段后的扩展名匹配 mysql·mysqli·mysqlnd·mbstring·zip·pecl-zip·gd·curl（「该扩展是数据库工具 phpMyAdmin 的运行依赖；卸载后 phpMyAdmin 将不可用」——apt 真实包为 phpX.Y-mysql〔提供 mysqli〕、元包 php-mysql，rpm 系为 php-mysqlnd、zip 为 php-pecl-zip；**按名称去版本段匹配**才不会漏掉带版本段的真实包）；pip 之 pip·setuptools（「卸载后 Python 包管理本身将不可用」）；②**在用判定（服务端，清单接口逐包执行后才生成警示）**：pm2 在用 ⇔ app-mgmt 存在 Node 项目（HasNodeProjects）；mongo-express 在用 ⇔ db-tools 的 mongo_express 已部署（ToolDeployed）；PHP 扩展在用 ⇔ phpmyadmin 已部署（同上）；包管理器自身与本体（npm/pip/setuptools/bun/pnpm）恒在用；**读契约读取失败或未装配 → 保守按在用**（宁多警示不漏警示）；③**两条进程内读契约（新增，4.1.5 PanelUsageGateway——消费方定义接口、main 装配注入，沿 BootstrapGateway 先例；Go 包依赖方向不变，env-mgmt 不 import app-mgmt/db-tools）**：提供方登记见 api-app-mgmt.md §5.1（HasNodeProjects）与 api-db-tools.md §5.1（ToolDeployed）；④**警示文案由服务端随清单下发**（GET /env/package/list 的 packages[].warning，在用且命中时为非空文案、否则 null——清单、在用判定与文案在服务端单点维护，前端只呈现不复制；Gate 1 订正 W-10）；**命中仅加重警示（前端 NAlert warning 呈现于确认弹层），服务端不硬阻断**（知情决策，⚠️A6 同构；面板无法可靠判断包是否仍被用户自有进程使用）；卸载后 app-mgmt PM2 就绪度探测/db-tools 依赖检测如实呈现缺位并各自引导补装（其既有机制）；审计 detail 不单独记警示命中（确认交互归前端，与环境卸载风险提示同粒度——detail 含包名即足）；⑤**PHP 扩展生效提示**：扩展装卸任务终态后 php-fpm **不自动重启**（⚠️A5 同构不强制联动；用户确认 2026-12-09），前端提示「如需让扩展生效，请重启 PHP-FPM 服务」并给既有 `POST /env/service/restart` 入口（经确认弹层，复用不新增接口）；服务未运行时提示下次启动生效（D-25 skipped 同语义） | D0 Q7 口径（用户裁决 2026-12-09）；静态清单=环境卸载「关联模块静态影响文案」（FR-04 落地口径）同构，叠加在用判定是为了「没用到就不拿警示打扰」——代价是多一层对 app-mgmt/db-tools 档案的只读依赖（进程内、无 HTTP、不持对方聚合根 ID）；pm2/mongo-express/npm 确在 npm -g 清单内（NpmInstallGlobal/toolx.NpmInstall 既有行为；npm 自身随 nodejs 包供给），phpMyAdmin 所需扩展经 apt php-* 元包随装（ExtraPkgsByFamily 既有行为）——警示清单与代码实况一一对应非虚构；**代码对齐订正（代码阶段落）**：ExtraPkgsByFamily apt 系清单里的 `php-mysqli` 在 Ubuntu/Debian 官方源不存在（实机只读核对：apt-cache policy 候选为 none），真实元包为 `php-mysql`——该随装项自 v0.1.15 起在 apt 系一直 best-effort 失败（失败只进任务输出的 [warn] 注记），本轮订正为 `php-mysql` |
| D-31 | **包可用版本列表与指定版本安装（v1.9 用户裁决增补，⚠️A23/D0 Q8/Q11；2026-12-09 用户改选「本轮纳入」，原「版本钉死 OUT-18」不采纳）**：①**`GET /env/package/versions`**（admin+readonly，查看类不写审计）——query `{envType, manager?, packageName}`，前置链同 list + 包名白名单（AUTH_012 field=packageName）；**五通道版本来源**：distro → 复用 ListVersions（apt-cache madison / dnf·yum list --showduplicates --cacheonly，只读本机索引不联网）与 dpkg / rpm 版本比较（D-23 既有）；pip → `python3 -m pip index versions <pkg> --disable-pip-version-check`（沿 pip 自身源配置，联网；输出为「包名 (最新版)」+「Available versions: …」〔服务器只读核对 pip 24.0〕；**包在源里不存在与源不可达是同一句 No matching distribution found——失败原因如实合写**）；npm/bun/pnpm → 面板直连 npm 源包元数据 `GET {源地址}/{包名}`（源=tools.npm_registry 配置，与 npm 安装命令同源；scoped 包 `/` 转 `%2f`；404=源里没有该包；HTTP 客户端注入面）——**不调用各管理器自带的查询子命令**（本机实测 bun 的 bun pm view / bun info 在无 package.json 的目录直接报错，不可用于任意目录）；响应 data=`{envType, manager, packageName, current: string|null, latest: string|null, versions:[{version, relation: "newer"|"same"|"older"|null}], note: string|null, generatedAt}`——versions 新→旧、上限 PKG_VERSIONS_MAX=100（超出只保留最新 100 个并在 note 说明）；relation 相对 current（已装版本取包元数据；未装 → 全部 null）：distro 沿 D-23 比较、npm 系按 semver（预发布参与比较、构建元数据忽略、非 semver 形态 → null）、pip 按点分数字段简化比较（含字母后缀等比较不了的 → null）；latest=distro 取列表首项、npm 系取 dist-tags.latest、pip 取输出首行版本；查询失败/超时（PKG_VERSION_QUERY_TIMEOUT=15s）→ **ENV_013** data.reason；②**指定版本安装**——`POST /env/package/install` req 增可选 `version`（白名单 VERSION_PATTERN，不合 → AUTH_012 field=version，D-29）；命令形态 pip `install <pkg>==<ver>`〔PEP 668 标记存在时同样附加 --break-system-packages〕、npm `install -g <pkg>@<ver>`、bun/pnpm `add -g <pkg>@<ver>`、distro → InstallAtVersion（apt `pkg=ver` / rpm `pkg-ver`，三保险沿 D-05）；**已装包带 version=切换到指定版本（可新可旧）**——action 按实况判定（未装=install / 已装=upgrade，切到更旧版本也记 upgrade，沿 D-23 不扩枚举）；目标版本落 env_package_task.version（未指定为空串，响应 version=null），任务输出环注记 `[version] <ver>`，发起审计 detail 含 version；upgrade 动作不变（恒到最新，请求形状不变）；指定版本在源里不存在 → 包管理器安装失败，任务 failed 输出尾部如实呈现；③**联网定性**：版本列表查询属 R-09 用户主动例外（用户打开版本选择时才查这一个包；清单页不自动逐包检测，OUT-20 不变）；④前端入口见 PageSpec 4.2.10（安装弹窗「查看可用版本」+ 已装包行「其他版本」）；⑤**稳定版优先（v1.10 fix 轮）**：npm 三通道 versions[] 每项 +prerelease:boolean（semver 去构建元数据后主段带「-」即测试版；distro/pip 恒 false，additive），列表改稳定版在前、测试版在后（各段内保持新→旧），前端下拉分「稳定版 / 测试版（预发布）」两组；截断注记同步写明（超出 100 个只保留前 100 个） | D0 Q8/Q11 口径（用户裁决 2026-12-09）；环境本体的 versions + 指定版本切换（⚠️A22/D-23）是同一能力的包级翻版，distro 通道零新增实现；新错误码 ENV_013 单列而不并入 ENV_010——「清单查询失败」与「版本查不到」的恢复动作不同（前者重试，后者多为包名写错） |
| D-32 | **bun/pnpm 代装与非 Linux 页签隐藏（v1.9 用户裁决增补，⚠️A23/D0 Q3/Q9/Q10；2026-12-09 用户改选）**：①**代装=经 npm 安装**：node 环境未检出的 bun/pnpm，页签内「安装」入口发起 `POST /env/package/install {envType:"node", manager:"npm", packageName:"bun"|"pnpm"}`（可带 version，D-31）——**本质是一次普通的 npm 全局包安装任务**（NpmInstallGlobal，--registry 镜像沿 tools.npm_registry；manager=npm、package_names=["bun"]、审计 env_package_install_started），零新接口零新枚举零新任务形态；装完后 managers[] 中该管理器 available=true；bun/pnpm 本体出现在 npm 清单（同一 npm 全局前缀下），升级、卸载在那一行操作（卸载警示恒在用，D-30）；②**pnpm 全局命令的运行环境注入**（面板运行的每条 pnpm 全局命令 list/add/remove 统一经 envpack 注入面组装环境）：`PNPM_HOME`（服务环境已设置则原样使用，否则取 pnpm 自身默认目录 `<HOME>/.local/share/pnpm`）+ `PATH` 前置 `${PNPM_HOME}/bin`——本机 WSL 隔离目录实测（pnpm 12.14.0）：全局目录不在 PATH 时 `pnpm add -g` / `remove -g` 报 ERR_PNPM_GLOBAL_BIN_DIR_NOT_IN_PATH，给齐后装/列/卸均正常；HOME 与 PNPM_HOME 都取不到 → ENV_009 reason=「服务环境未设置 PNPM_HOME，无法确定 pnpm 全局目录」；**不执行 `pnpm setup`**（实测会联网下载约 24 MB 的独立可执行包并改写当前用户 shell 配置——不是面板该替用户做的事）；③**bun 无需注入**（实测 `bun add -g` 开箱可用，全局目录 `<HOME>/.bun/install/global`、命令目录 `<HOME>/.bun/bin`，不改 shell 配置；面板运行时仅保证 HOME 存在）；④**终端可用性如实告知**：bun/pnpm 全局命令目录默认不在管理员终端的 PATH 上——代装任务成功后输出环注记「全局命令目录：{目录}；在终端里直接使用需自行加入 PATH」，面板不改写 shell 配置；⑤**非 Linux 隐藏「包与扩展」页签**：`GET /env/env/profile` 响应 +`packageSupported: boolean`（runtime.GOOS 为 linux 且 envType ∈ {php_fpm, python, node} 为 true；additive）——前端仅在 true 时渲染页签；接口侧不变（非 Linux 直调 package/* 仍 ENV_001/ENV_009 如实拒绝，不虚构）；GOOS 判定只出现在这一个字段上（原「零 GOOS 特判、页签保留如实报错」不采纳） |
| D-33 | **PHP 版本清单、轨道与默认版本（v1.11，⚠️A24，ADR-038 设计默认）**：①`GET /env/php/versions` 零台账投影（I-06 同哲学）——**版本轨道** = 编译期 `PHP_VERSION_TRACKS {8.1, 8.2, 8.3, 8.4}` ∪ 发行版自带版本（编译期矩阵 `PHP_DISTRO_VERSIONS`：Debian 12→8.2 / Debian 13→8.4 / Ubuntu 22.04→8.1 / Ubuntu 24.04→8.3，按 /etc/os-release 的 ID + VERSION_CODENAME 判定〔与 D-06 同判定通道〕；矩阵外发行版按环境级 php-fpm 元包已装实况的主次版本兜底；**矩阵为设计取值、实现期联网核对**）∪ 实况检出的轨道外已装版本（清单末尾、标注「非面板轨道」、只读仅可卸载）；②**已装判定**（envpack `ListPhpVersions`，R-08 参数数组，QUERY_TIMEOUT=30s）：apt 系 `dpkg-query -W -f='${Package}|${Status}|${Version}\n' 'php[0-9]*.[0-9]*-fpm'` 只留已装两态（D-14 同口径），版本号取包名 `php{X.Y}-fpm` 的 X.Y 段；rpm 系 `rpm -q --qf '%{VERSION}' php-fpm` 取主次版本（单版本）；探测失败 installed=null（三态如实）；③**并存支持判定** `supported`：发行版 ∈ {debian, ubuntu} 且通道为 apt → true；RHEL 系 / 非 Linux / 通道不可用 → false（`supportedReason`：unsupported_distro / channel_unavailable）——RHEL 系界面如实标注「该系统暂不支持多版本」并引导使用发行版自带 PHP-FPM（OUT-24）；④**每行实况**：installed / inTrack / installable（= supported ∧ 在轨道内 ∧ 未装；否则 `installBlock` 给出 installed / out_of_track / unsupported_distro / unsupported_version 之一）/ 服务态 serviceRunning·serviceEnabled（单元 `php{X.Y}-fpm.service`，未装或探测失败 null）/ isDefault / inUseBySites（经 `PhpVersionUsageGateway.VersionInUse` 读契约；读取失败 null「使用情况未知」）/ runningTaskId（同 env_type 在途任务，I-01）；⑤**默认版本** = 已装版本中的最高版本（按 X.Y 数值比较；无已装 = null）——仅为面板内预选值（site-mgmt 新建站点取用），**不改写系统 alternatives**；⑥**环境条目 php_fpm 的已装判定扩展（rule_changed，D-02/D-14）**：已装 = 元包 `php-fpm` 已装 ∪ 任一 `phpX.Y-fpm` 已装——卸载发行版默认版本时 apt 会连带移除依赖它的 `php-fpm` 元包，若仍按元包判定会把仍在运行的多版本环境误显「未装」；条目 version 字段 = 默认版本（已装最高）；⑦`env/list` php_fpm 条目 +`phpVersions[]`（已装版本升序）/ `defaultPhpVersion` / `multiVersionSupported`（additive） | PRD FR-15 ①⑤、⚠️A24 ①③⑥⑦；轨道编译期钉死与 Node LTS（⚠️A16）同哲学——面板只供给有安全维护的版本；默认版本取已装最高而非 alternatives：面板不触碰系统级命令行指向（副作用面大），站点实际使用版本以 fastcgi_pass 为准；发行版自带矩阵用于「该版本走发行版仓库不代配」的路由判定（D-34） |
| D-34 | **PHP 版本并存安装与 sury 源代配（v1.11，⚠️A24）**：`POST /env/php/install {phpVersion}`（admin+CSRF）——①校验链：phpVersion 匹配 `PHP_VERSION_PATTERN`（否则 AUTH_012 field=phpVersion，R-08）→ 通道可用（ENV_001）→ supported（否则 ENV_014 data.reason=unsupported_distro，不创建任务）→ 版本 ∈ 轨道（不在 → ENV_014：轨道外已装版本 reason=out_of_track〔面板不知道其来源仓库，不代为升级〕、其余 reason=unsupported_version〔含 EOL〕）→ I-01 互斥（ENV_003，data.taskId/taskScope——php_fpm 环境级任务与 php_fpm 包任务在途同样拒绝）；②动作按实况判定（未装=install / 已装=upgrade〔升级到该版本仓库最新补丁版，幂等，D-05 同构〕，不扩 env_task_action）→ INSERT env_install_task（env_type='php_fpm', target_version=phpVersion）+ 发起审计 env_php_version_install_started 同事务（I-03）→ 响应 `{taskId, phpVersion, action}`；③**worker 执行链**：发行版自带版本（∈ PHP_DISTRO_VERSIONS 命中值）→ 不代配、走发行版仓库；**轨道内其他版本 → 先代配 sury 源**（`EnsureSuryRepo`，D-06 同构：/etc/os-release 矩阵判定 → 写 `/etc/apt/sources.list.d/dougong-php.list`〔`deb [arch=<arch> signed-by=/usr/share/keyrings/sury-php.asc] https://packages.sury.org/php/ <codename> main`，arch 限 amd64/arm64〕+ 公钥经面板 HTTPS 下载落 `/usr/share/keyrings/sury-php.asc`〔PGP armored 头校验〕；**已存在且内容一致 = 零写入**；写入动作独立审计 env_repo_configured detail `repo=sury`；发行版 / 代际不在矩阵或下载失败 → 任务 failed、不写任何文件、不进入安装步骤）→ RefreshIndex → `Install(php{X.Y}-fpm)`（包名由版本串经编译期模板拼接，版本串已过白名单；无人值守三保险沿 D-05）→ 终态落库 + env_task_finished（detail 增 targetVersion）；该版本服务由包脚本默认启动并自启（⚠️A5 尊重发行版行为，面板不额外 start/enable）；④安装新版本不改动既有站点、不改写系统 alternatives；默认版本随之变为新的最高版本；⑤**源文件保留**：卸载版本后 dougong-php.list 与 keyring 不回收（与 MongoDB / NodeSource 代配同口径；源文件仅含仓库地址与公钥）；⑥已知效应（prd 待复核-6）：代配 sury 源后，环境级「升级 PHP-FPM」可能把 `php-fpm` 元包解析到 sury 的更高版本——表现为并存新增一个更高版本而非替换，界面如实呈现 | PRD FR-15 ②、⚠️A24 ②⑤；代配机制与次序完全复用 D-06（索引刷新之前写入，新源参与本次 update）；「发行版自带不代配」避免为一个发行版已提供的版本引入第三方源；sury 为 Debian/Ubuntu coinstallable PHP 的事实标准源（Debian 官方 php 打包者维护），包命名 phpX.Y-fpm 与本设计模板一致 |
| D-35 | **PHP 版本卸载三重守卫与执行前复查（v1.11，⚠️A24，设计默认——用户 2026-12-21 已确认）**：`POST /env/php/uninstall {phpVersion}`（admin+CSRF）——①校验链：phpVersion 格式（AUTH_012）→ 通道（ENV_001）→ 目标版本已装（未装 → ENV_004 data={installed:false, phpVersion}）→ I-01 互斥（ENV_003）；②**三重守卫（发起时，任一不通过即拒绝、不创建任务）**：a. **在用守卫**——经 `PhpVersionUsageGateway.VersionInUse(ctx, phpVersion)`（site-mgmt 提供，事实源 = nginx 配置 fastcgi_pass 实况，含面板自有配置块）→ inUse → **ENV_015** data={reason:"in_use", phpVersion, sites:[站点名]}（界面提示「先到网站管理切换这些站点的 PHP 版本」并给前往引导）；读契约返回错误 → ENV_015 data={reason:"usage_unknown", phpVersion}（保守拒绝，不虚构「未在用」）；b. **最后版本守卫**——已装版本数 ≤ 1 → ENV_015 data={reason:"last_installed", phpVersion}（提示「至少保留一个 PHP 版本；如需移除 PHP-FPM 请使用环境卸载」）；c. 互斥（①已含）；③通过后 INSERT env_install_task（env_type='php_fpm', target_version, action='uninstall'）+ 审计 env_php_version_uninstall_started 同事务 → 响应 `{taskId, phpVersion, action:"uninstall"}`；④**worker 执行前二次复查**（N3）：在用守卫与最后版本守卫在执行 remove 之前各重判一次（发起到执行之间站点可能新建 / 切换版本；I-01 互斥只管本域任务，管不到 site-mgmt 的变更）——复查不通过 → 任务 failed，error 写明「执行前复查未通过：<原因>」，不执行 remove；输出尾部注记 `[guard] in_use|usage_unknown|last_installed`；⑤**执行**：`ListPhpVersionPackages(phpVersion)` 取该版本全部已装包 `php{X.Y}-*`（逐包过 D-29 distro 白名单后作为独立 argv，R-08）→ `Remove` 逐包显式移除（**不使用 autoremove**——避免系统级连带删除；保留 conffile 与数据目录，D-07 同构；不带版本段的元包 `php-fpm` / `php-*` 由 apt 按依赖关系连带处理，输出尾部如实呈现）→ 终态 + env_task_finished；卸载后该版本服务单元随包移除；pool.d 下该版本配置文件保留于文件系统（未装版本的 pool 目录不进入 site-mgmt 清单）；sury 源文件保留（D-34 ⑤）；⑥强确认归前端（弹层写明版本、该版本服务状态、卸载后不可恢复的知情提示） | PRD FR-15 ③、N2 三行、⚠️A24 ④；**硬阻断区别于环境卸载的「知情决策不硬阻断」（D-07）**：多版本下误卸会直接打断线上站点，而用户可先切站点版本再卸、不困死——列为待复核-3；显式枚举而不 autoremove：卸载只动该版本的包，范围可预期、可回放（输出尾部逐包） |
| D-36 | **按版本寻址既有接口（v1.11，⚠️A24 ⑦）**：php_fpm 环境设置页各页签以 `phpVersion` 可选参数寻址——①**缺省 = 默认版本**（已装最高，D-33 ⑤）；传入未安装的版本 → ENV_004 data={installed:false, phpVersion}；传入格式非法 → AUTH_012 field=phpVersion；用于非 php_fpm 环境 → AUTH_012 field=phpVersion（R-14 组合校验）；②**profile**：+query `phpVersion?`，响应 +`phpVersion`（实际解析到的版本）、`phpVersions[{version, installed, default}]`、`defaultPhpVersion`、`multiVersionSupported`（additive；configFiles 的 globs `/etc/php/*/fpm/…` 按该版本定字）；③**config-file / save-config-file / save-settings**：+`phpVersion?`（query 或 body），配置文件清单的通配候选按该版本解析为 `/etc/php/{X.Y}/fpm/php.ini` 与 `/etc/php/{X.Y}/fpm/pool.d/www.conf`，保存管线（D-21/D-22/D-25/D-26）不变——生效动作对该版本单元 `php{X.Y}-fpm.service` 执行（D-25：有单元且运行中 → RestartUnit）；④**package/list·versions·install·upgrade·uninstall**：+`phpVersion?`（仅 manager=distro 通道有意义；distro 清单过滤为该版本的版本化真实包 `php{X.Y}-*`；带 phpVersion 时安装 / 升级 / 卸载的包名须带同一版本段〔`php{X.Y}-<名>`〕，否则 AUTH_012 field=packageName——不带版本段的 `php-<名>` 元包在多版本下指向不确定，沿用「元包不单列」口径一并拒绝；不带 phpVersion 时既有行为不变）；⑤**service/{start,stop,restart,enable,disable}**：req +`phpVersion?`，单元 = `php{X.Y}-fpm.service`（apt 系；rpm 系单版本——phpVersion 须等于该唯一版本）；已装校验按该版本（ENV_004 data.phpVersion）；⑥**任务台账**：task/list·detail 响应 +`targetVersion: string|null`（环境级任务 null）；包任务 env_package_task 不加版本列——包任务按 phpVersion 寻址时其 package_names 恒为版本化包名，版本可由包名推出（零 DDL）；⑦rpm 系（RHEL）单版本：phpVersion 只接受该唯一版本，多版本安装 ENV_014（OUT-24） | PRD FR-15 ⑤⑥、⚠️A24 ⑦；复用既有接口加可选参数而非新建版本化资源路径（/env/php/* 仅承载版本清单与版本级装卸）——23 个既有接口形状零变化、PageSpec 仅增版本切换器；「缺省默认版本」让既有调用方零改动 | D0 Q3/Q9/Q10 口径（用户裁决 2026-12-09）；经 npm 安装是复用度最高、与面板既有纪律一致的做法（mongo-express/pm2 皆为 npm 全局安装先例；官方发布包需为 amd64/arm64 各钉版本与校验值，官方脚本是下载即执行）；环境变量注入而非改 shell 配置——R-08 不经 shell 的延伸 |

| D-37 | **包更新检测（v1.12，⚠️A25/D-37，用户 2026-12-21 已确认）**：`GET /env/package/upgrade-check`（admin+readonly；查看类不写审计）——query `{envType, manager?, phpVersion?}`；前置同 package/list（envType 十值 ENV_002 → 支持包管理子集 ENV_009 → 已装 ENV_004 → manager 组合合法 AUTH_012 → 管理器二进制检出 ENV_009〔pecl 另：仅 Debian/Ubuntu 且该 PHP 版本已装 ENV_016〕）；**只由用户主动查询触发**（不自动/定时、不因打开清单联网、不缓存不入库）；逐包三态：`upgradeAvailable ∈ {true（有新版本）, false（已是最新）, null（无法判断，note 说明原因）}` + `latest` + `checkedAt`；**五通道检测**：distro 只读本机包索引（`apt list --upgradable` 或逐包 `apt-cache policy` 复用 D-24 比较 / `dnf·yum check-update --cacheonly`，不刷新不联网，`indexBased=true`，缓存过期/失败 → 对应项 null+note 不冒充已是最新）；pip `python3 -m pip list --outdated --format=json --disable-pip-version-check`（联网，命令成功则未出现的已装包视为 false，失败 → ENV_018）；npm `npm outdated -g --json` / pnpm `pnpm outdated -g --json`（退出码非 0 但 stdout 可解析 JSON 时容忍解析；联网）；bun 无稳定 outdated JSON → 逐包经 NpmRegistryVersions（源同 tools.npm_registry）取 latest 比较（单包失败计入 note 不整体失败）；pecl `pecl list-upgrades`（联网，解析 local/remote；失败 → ENV_018）；**联网属 R-09 用户主动例外**；部分可判定以 items[].upgradeAvailable=null + note 如实呈现，不整体报错；单命令超时 PKG_UPDATE_CHECK_TIMEOUT=30s；响应 data=`{envType, manager, phpVersion: string|null, checkedAt, indexBased: boolean, items:[{packageName, current, latest: string|null, upgradeAvailable: boolean|null, note: string|null}], note: string|null, generatedAt}`；**只提示不升级、不写审计** | PRD FR-14 ⑩、IN-16、T4；与 D-24 环境级新版本检测同哲学（只读本机索引/三态 null≠false/只提示不升级），差异在包级粒度与用户主动触发；不缓存使结论恒为当前查询结果，避免陈旧标记误导；需新错误码 ENV_018（命令失败/超时且无法给出任何可判定结论） |
| D-38 | **批量安装升级与 pecl 通道（v1.12，⚠️A25，用户 2026-12-21 已确认）**：①**批量**（additive）：`POST /env/package/install` 与 `/env/package/upgrade` 请求两种形态二选一——单包 `{packageName, version?}`（既有形态不变）或批量 `{packageNames:[…]}`（1~PACKAGE_BATCH_MAX=20；不得同时带 packageName；**批量禁带 version** → AUTH_012 field=version；packageNames 为空或超 20 → AUTH_012 field=packageNames；逐包白名单校验并指明不合法项）；批量 upgrade 前置全部已装（任一未装整体拒绝 ENV_012 data.packageName）；执行=单任务（`package_names` 数组、`version` 空串；批量 install 的 action 统一记 install、批量 upgrade 统一记 upgrade）；worker 逐包串行、输出环逐包 `[pkg <名>]` 注记、任一失败任务 failed（error 写明失败包名）、已成功不回滚如实呈现；复用 env_package_task 四态机、双层互斥（I-13/I-14）与审计四动作码（一次发起一次终态）。②**pecl 通道**：package_manager +pecl（六值；env_package_task.manager CHECK 扩值，迁移 046 表重建）；php_fpm 允许集 {distro, pecl}（按 PHP 版本寻址，缺省默认版本，D-36 同口径 `phpVersion?`）；仅 Debian/Ubuntu 首批（否则 ENV_016 reason=unsupported_distro；RHEL 系二期 OUT-29）；同步前置校验：所选 PHP 版本已装（否则 ENV_016 reason=version_not_installed）→ 构建工具链 **cc/make 缺失 → 创建前同步拒绝 ENV_016 data.reason=build_tools_missing（不创建任务；面板不代装编译器）**；pecl 工具缺失且经发行版通道补装 php-pear 失败 → ENV_016 reason=pecl_tool_missing；包名过 PECL_NAME_PATTERN、版本串复用 VERSION_PATTERN（不合 → AUTH_012 field=packageName / field=version）；清单 `pecl list`（按 PHP 版本）/ 可用版本 `PeclListVersions`（PECL REST 元数据，联网=R-09 用户主动例外）；**任务执行链**：前置步骤经 distro 通道自动补装 `php-pear` 与 `php{X.Y}-dev`（输出环 `[pecl]` 注记；**补装执行失败 → 任务 failed**）→ `pecl install <pkg>[-<ver>]`（非交互参数按实现期核对）→ 解析 `.so` 扩展名 → 写版本级启用 ini（`/etc/php/{X.Y}/{fpm,cli}/conf.d/99-dougong-<pkg>.ini`，内容 `extension=<ext>.so`，路径由白名单值拼接为字面量路径 R-08）；升级 `pecl upgrade <pkg>`（按需重写 ini）；卸载先移除两个 ini 再 `pecl uninstall <pkg>`；**php-fpm 不自动重启**（前端提示重启生效，⚠️A5 同构）；环境→管理器映射与响应 managers[] 同步（manager=pecl 仅 php_fpm） | PRD FR-14 ⑪⑫、IN-16、⚠️A25 ②③；批量与既有批量卸载同构（逐包串行、不回滚、一次发起一次终态），禁带 version 避免部分包指定版本的语义歧义；pecl 是 PHP 扩展的事实标准来源，但需源码编译——面板只代装 pear/开发头文件、不代装编译器（系统工具链缺失如实同步拒绝，用户自行装好 cc/make 后重试）；D-37~D-40 错误码接力 ENV_016 / ENV_017 / ENV_018 / ENV_019 |
| D-39 | **依赖树与包清单导出（v1.12，⚠️A25，用户 2026-12-21 已确认）**：①`GET /env/package/tree`（admin+readonly；查看类不写审计）——query `{envType, manager?, phpVersion?, packageName}`；前置同 package/versions + 已装确认（未装 → ENV_012 data.packageName）；**按管理器尽力构建**（上限深度 PKG_TREE_MAX_DEPTH=10 / 节点 PKG_TREE_MAX_NODES=500，超出截断并 `truncated=true` + note 说明）：npm `npm ls -g --all --json` 解析该包子树；pnpm `pnpm list -g --json --depth Infinity` 解析；bun 仅顶层（`bun pm ls -g`）根节点 + children 空 + note=「bun 不提供完整依赖树，仅显示直接安装的包」；pip `pip show <pkg>` 的 Requires 字段递归（以已装清单为界，每节点一次命令，超节点上限截断）；distro `apt-cache depends <pkg>` / `rpm -qR <pkg>` 直接依赖一层 + note 说明；pecl 返回根节点 + note=「PECL 扩展不提供依赖树」；查询失败/超时 → ENV_017 data={envType, manager, packageName, reason}（不可得渠道不归本码，note 如实降级）；响应 data=`{envType, manager, phpVersion, root:{name, version, depth, dependencies:[{name, version, depth, dependencies:[…]}]}, truncated: boolean, note: string|null, generatedAt}`；②`GET /env/package/export`（**admin 专属**；readonly → AUTH_008——下载类）——query `{envType, manager?, phpVersion?}`；复用 package/list 清单查询（不联网，只读本机事实源）；生成 CSV（UTF-8，表头 `envType,manager,packageName,version`，按包名升序；**不导出依赖树/警示文案**）；响应 200 + `Content-Type: text/csv; charset=utf-8` + `Content-Disposition: attachment; filename="dougong-packages-{envType}-{manager}-{yyyymmdd-HHmmss}.csv"`（下载流不套 JSON 包络，沿 audit-log/export 先例）；写流前失败以 JSON 包络返回 ENV_009/ENV_010；审计 **`env_package_exported`**（change；object_type=env，object_id=envType，detail={envType, manager, count, phpVersion?}；stream 写出前记审计，结果 success/failure；审计 detail 不含包清单内容） | PRD FR-14 ⑬⑭、IN-16、T5、⚠️A25 ④⑤；各管理器能力差异大，统一深度必然失真，如实降级优于虚构完整树；导出属数据取出（ADR-018 禁只读下载）→ 仅 admin 并写审计，沿 audit-log/export 先例 |
| D-40 | **配置历史快照留存与回看（v1.12，⚠️A25/⚠️A20，用户 2026-12-21 已确认）**：①**留存**：`POST /env/env/save-config-file` 与 `POST /env/env/save-settings` 成功时（每个被写入文件的写入+配置校验通过后），将**保存后内容**写入新表 **env_config_history**（迁移 047 纯建表 + 两索引：`idx_env_cfg_hist_file(env_type, file_id, php_version, saved_at DESC, id DESC)` 与 `idx_env_cfg_hist_created(saved_at)`）并与裁剪（保留最近 `CONFIG_HISTORY_KEEP=20` 份，按 saved_at DESC, id DESC 之外最旧，SQL#22）**同一 DB 事务**；**快照事务失败捕获后不回滚已落盘文件**——响应 `historyRecorded=false`（code 仍 0，失败记日志，不因历史留存失败否定保存结果）；校验失败已还原 / 无文件写入不留快照；②**口径**：按「env_type + file_id + php_version（空串归一，非 php_fpm 传 phpVersion → AUTH_012 field=phpVersion）」分桶；单份内容 ≤ CONFIG_FILE_MAX_BYTES（1 MiB）；字段 id / env_type（CHECK 十值）/ file_id / php_version（NULL）/ file_path / content（≤1 MB 应用层校验）/ size_bytes / sha256 / source（CHECK in `config_file`,`settings`）/ saved_by / saved_at；敏感性与当前配置文件同级（不写日志、不入审计 detail、不提供导出/下载）；不记录面板外（终端等）修改；Node/Python 无配置文件不涉及；③**回看**：`GET /env/config-history/list`（admin+readonly；查看类）——query `{envType, fileId, phpVersion?}`；前置 envType 十值（ENV_002）→ fileId ∈ 该环境内置配置文件清单（否则 ENV_007）→ phpVersion 组合校验（AUTH_012 field=phpVersion）→ 环境已装（ENV_004）；查询最近 20 条元数据（时间倒序）响应 data=`{envType, fileId, phpVersion: string|null, items:[{id, savedAt, savedBy, source, sizeBytes, sha256}], total, generatedAt}`（不含 content；两角色同等可看）；`GET /env/config-history/content`（admin+readonly；查看类）——query `{envType, fileId, phpVersion?, historyId}`（必填 historyId）；historyId 不存在或不属于所查环境+文件（+PHP 版本）→ **ENV_019** data={envType, fileId, historyId}；响应 data=`{historyId, savedAt, savedBy, source, sizeBytes, sha256, content}`（全文 ≤ CONFIG_FILE_MAX_BYTES，不截断不转义）；④**不做**：版本修改、导出、一键恢复（OUT-28）——恢复=复制历史内容经既有保存管线重新保存（校验/生效/审计/新快照同正常保存）；回看不写审计，保存本身仍写 env_config_updated | PRD FR-16、IN-17、⚠️A25 ⑥、T4；保存后内容快照使历史=各次保存结果、可复制重存完成恢复，避免引入新的写回通道；快照失败不阻断保存防止历史故障扩大为保存失败；与文件版本历史（ADR-040）同保留思路 |
| D-41 | **v0.8.0 已发布能力补登（v1.13 B5 文档同步）**：①**PostgreSQL 环境条目**（env_type 十值 +`postgresql`；迁移 034 表重建扩 CHECK）：发行版仓库包（apt 首选 postgresql / dnf·yum 首选 postgresql-server），三系均不代配第三方源；systemd 单元 `postgresql.service`；版本经包管理器查询；安装/升级后 rpm 系由 worker 执行发行版 `postgresql-setup --initdb`（已初始化按成功，失败任务 failed 并说明数据目录未初始化）；**不做安装后配置就绪引导**（不在 BOOTSTRAP_ENV_TYPES，不注册 database-mgmt 实例，与 MySQL/Redis/MongoDB 不同）。②**MySQL/MariaDB 跨大版本升级** `POST /env/env/major-upgrade`（req `{envType, version}`，admin+CSRF，env.manage）：仅 `envType=mysql`（含 MariaDB 实况）；前置校验（同步、失败不创建任务、不改配置、不刷新索引）：envType=mysql 否则 ENV_007 data.reason；version 非空且匹配 VERSION_PATTERN 否则 ENV_007；通道不可用 ENV_001；未装 ENV_004；目标版本与当前版本按 `主.次` 比较——降级（目标更低）、同大版本、无法解析均拒绝 ENV_007 data.reason（同大版本请用版本页「切换」）；读取软件源版本列表（失败 ENV_007）；目标版本须与源中某版本**完全一致**（仅大版本命中但无此精确版本亦拒绝 ENV_007，reason 区分「源里没有该大版本」「源里有该大版本但无完全一致版本」）；执行：创建 action=upgrade 任务（env_install_task，pending，互斥 ENV_003，同事务发起审计 `env_major_upgrade_started`，detail={envType, action:"upgrade", crossMajor:true, version, from, package}），进程内附注 crossMajor=true；worker 刷新索引后复查目标版本仍在，随后走 `InstallAtVersion` 同一条安装指定版本命令；复查不通过 → 任务 failed 不安装。任务详情不另加列（action 仍 upgrade）。③**卸载并删除数据** `POST /env/env/uninstall-purge`（req `{envType, confirmName}`，admin+CSRF，env.manage）：仅 `envType=mysql`；通道 ENV_001 / 未装 ENV_004 / 互斥 ENV_003；**强确认**：confirmName 须等于当前实例显示名（`MySQL` 或实况安装为 MariaDB 时的 `MariaDB`），不一致 ENV_007 data.reason（未卸载未删除）；解析配置与数据目录（`/etc/mysql/**`、`/etc/my.cnf`、`/etc/my.cnf.d` 等既有文件；配置文件缺失、datadir 缺失/非绝对路径/多个不同 datadir 均拒绝 ENV_007；datadir 拒绝系统目录及其子路径（/etc /usr /bin /sbin /lib /lib64 /boot /proc /sys /dev /run /tmp 及根 `/` 与常见顶层目录本身）、拒绝符号链接、拒绝不像 MySQL/MariaDB 数据目录（需含 ibdata1/auto.cnf/aria_log_control/ib_logfile0/undo_001/mysql.ibd 或 mysql/ 下 user.frm·user.ibd·db.opt 之一））；通过后创建 action=uninstall 任务 + 审计 `env_purge_uninstall_started`（detail={envType, purgeData:true, dataDir, configFiles}），附注 purge 信息；worker 先 `Remove` 卸包装，成功后删除数据目录（removeAll）与 /etc 下已登记的配置文件（逐项，不删 /etc 以外路径）；删除失败 → 任务 failed 并如实列明「包装已卸载，但数据未删净」路径；普通 `/env/env/uninstall` 语义不变（保留数据与配置）。 | ①-v0.8.0 已发布（CHANGELOG v0.8.0「环境」节），本版按「以现有代码和已发布版本为准」补登；②-b/c 校验失败统一走 ENV_007 data.reason（沿 refuse() 现况，不新增错误码）；③高破坏动作以输入环境名强确认 + 拒绝不安全路径双重把关；数据目录/配置清理失败与装包结果分别如实回报 |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| env_install_task（主数据类子形态：四态任务状态机，非流程流转） | 环境条目（实体，目录常量+实况探测合并投影不落库）、发行版映射（值对象，编译期内嵌目录条目） | 无（任务状态机为聚合根本体，与 backup_run 同构） | 无（软引导被消费方向；SysdGateway 为共享适配层非业务域） |
| **env_package_task（v1.9，主数据类子形态：四态任务状态机复用 env_task_status 取值域，D-28）** | 包/扩展清单（投影集合条目：包数据库/pip 元数据/npm 全局目录实况，零台账不落库）、包管理通道映射（值对象，编译期：环境→管理器集→命令形态/白名单正则/排除清单/警示清单） | 无（任务状态机为聚合根本体，与 env_install_task 同构） | 无（app-mgmt/db-tools 的项目与工具档案经进程内读契约读取、不持对方聚合根 ID——非关联领域对象；两任务台账间为同域互斥协作非聚合引用） |
| **env_config_history（v1.12，只增记录型聚合根，D-40；domain-model v1.36）** | 配置历史快照（聚合根本体：env_type + file_id + php_version + file_path + content + size_bytes + sha256 + source + saved_by + saved_at；创建即定格、无流转状态——裁剪为容量机制） | 无（保存管线后置留存步骤，非独立子流程） | 无（配置文件内容以文件系统为事实源，不持其他聚合根 ID） |

无领域事件与 MQ（单机单体；审计为进程内 OHS 出站调用）。**v1.6**：环境设置页的配置文件清单与常用项清单为编译期目录数据（与发行版映射同性质，D-21/D-22）；配置文件内容、常用项取值、仓库版本列表、新版本检测结论均为只读投影（过程数据 P2/P4，不入领域对象清单、不入库）；零新聚合根、零新实体、零新枚举。**v1.9**：包/扩展清单与可用管理器集为只读投影（零包台账，与环境条目投影同哲学）；新聚合根 env_package_task（+1）；新枚举 package_manager（npm/bun/pnpm/pip/distro 五值入池）；env_task_status/env_task_action 取值域复用（零新状态/动作枚举）。**v1.12**：新聚合根 env_config_history（+1，只增记录型，迁移 047 纯建表）；package_manager +pecl（六值）；env_package_task.manager CHECK 扩值（迁移 046 表重建）；包更新检测结论、依赖树、包清单导出内容为只读投影与一次性输出（不入领域对象清单、不入库）；env_task_status/env_task_action 取值域复用（零新状态/动作枚举）。**v1.11**：零新聚合根 / 零新实体 / 零新枚举取值——env_install_task +target_version（PHP 版本安装 / 升级 / 卸载沿同一四态机，寻址维度 env_type + target_version）；PHP 版本清单为只读投影（零台账，包数据库 / systemd 单元实况为事实源）；版本轨道 / 发行版自带矩阵 / sury 源路径为编译期常量；新增被消费读契约 PhpVersionUsage（site-mgmt 提供，D-35）。

**功能类型判定**（分册 Step 1）：聚合根 env_install_task、**env_package_task（v1.9）**存在、由本模块管理且有写操作（任务创建）、状态为**数据生命周期**（四态任务状态机 ⚠️A3，非审批流转）→ **主数据类子形态**；**env_config_history（v1.12）**为只增记录型聚合根（创建即定格、无状态流转，裁剪为容量机制）。模块整体为「单据型聚合根（env_install_task / env_package_task）+ 只增记录型聚合根（env_config_history）+ 投影实体（环境条目、包清单）+ 工具类服务动作集合（启停自启）」混合形态。据此裁剪：第 2 章不适用（两任务聚合根同构、env_config_history 无跨聚合流程——互斥为创建事务内查询协作）、4.2 按 env_task_status 状态机填写（两台账共用定义）、第 5 章必填（有 DDL）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | 全部接口位于 Cookie 会话后（R-02，AuthRequired）；环境列表/任务两角色同等（ADR-018）、全部变更 admin 专属（RequirePerm（权限键见 3.3）+ AUTH_008）；写接口 CSRF（CsrfGuard）；审计写入 AuditService.Record（R-03，发起/终态/仓库写入/服务操作） |
| panel-core | 消费其 HTTP 骨架 | `/env` 路由组挂载；外壳与菜单归 panel-core（本轮 B 批增量同步登记菜单「环境管理」） |
| service-mgmt | 共享适配层 | SysdGateway systemd 网关实现共享（进程内适配器，非模块间调用）；本模块服务操作限定目录环境单元 |
| docker-mgmt / database-mgmt / site-mgmt | 被消费（软引导） | 关联模块未装引导态呈现「到环境管理安装」指引链接（PageSpec 层，无跨模块 API 硬依赖） |
| database-mgmt（v1.2 安装后配置就绪） | **OHS 消费（进程内，单向硬依赖）** | 数据库类环境安装成功后 worker 消费 `BootstrapAfterInstall(ctx, engine, actorName) → BootstrapOutcome{Status, Note, InstanceID}`（建账户/设密码/注册实例与凭据归 db-mgmt 实例层，D-15/D-16）；引导结果回写任务台账（bootstrap_status/note）；契约见 api-database-mgmt.md §5.1；与 cron-backup 消费 DumpStream 同构（env-mgmt→db-mgmt 单向，无环） |
| apt/dnf/yum、systemd（本机系统组件） | 数据源与动作通道 | envpack 适配器（R-08 参数数组）承载包操作与通道探测；SysdGateway 承载服务操作；本机资源非外部业务系统对接，无 ACL 必要 |
| **python3 -m pip、npm/bun/pnpm（本机命令，v1.9）** | **数据源与动作通道** | envpack 适配器扩展承载包清单查询与装卸（R-08 参数数组 + 包名白名单 D-29）；清单纯本机只读 |
| **PyPI / npm registry（v1.9）** | **R-09 用户主动例外** | pip/npm/bun/pnpm 安装与升级联网拉取包索引源——用户主动发起例外语义（app-mgmt pip/db-tools npm/ACME 同判）；面板零遥测不变；npm 镜像沿 tools.npm_registry 既有配置；**用户裁决增补：包可用版本列表查询（pip index versions / npm 源包元数据）同样联网，用户打开版本选择时才查——并入同一例外（D-31）** |
| **app-mgmt / db-tools（v1.9；用户裁决增补）** | **OHS 消费（进程内读契约，单向 env-mgmt→app-mgmt/db-tools）+ 软警示被消费方向** | 卸载面板依赖包（pm2/mongo-express/PHP 五扩展）时经 `PanelUsageGateway`（4.1.5）读取「是否存在 Node 项目」「工具是否已部署」，**在用才加重警示文案**（D-30）；契约由消费方定义接口、main 装配注入（Go 包依赖方向仍为 app-mgmt/db-tools → env-mgmt）；卸载后其各自既有就绪度探测如实呈现缺位并引导补装 |
| **site-mgmt（v1.11，⚠️A24）** | **被消费（环境实况读契约：PHP 版本清单）+ OHS 消费（进程内读契约 PhpVersionUsage，单向 env-mgmt→site-mgmt）** | 本模块环境实况读契约向 site-mgmt 提供「已装 PHP 版本集合 / 默认版本 / 是否支持并存」（`PhpVersionSource.InstalledPhpVersions(ctx) → {versions []string（升序）, default string, multiVersionSupported bool}`，4.1.5 / 5.1；站点选版本与 pool 归属版本校验的数据源，api-site-mgmt.md v3.5）；PHP 版本卸载守卫经 `PhpVersionUsageGateway.VersionInUse(ctx, phpVersion)`（4.1.5）读取「该版本是否仍被在管站点引用 + 站点清单」（事实源 = nginx 配置 fastcgi_pass 实况）——在用硬阻断、读取失败保守拒绝（D-35）；契约由消费方定义接口、main 装配注入（Go 包依赖方向为单向 site-mgmt → env-mgmt——本轮新增：两域此前互不 import，site-mgmt 以编译期断言满足本模块定义的读契约，无环；与 PanelUsageGateway 同构；提供方登记 api-site-mgmt.md §5.1） |
| **Ondřej Surý PHP 软件源（v1.11）** | **R-09 用户主动例外** | Debian/Ubuntu coinstallable PHP 的第三方 apt 源：面板代配源文件与签名公钥（D-34，机制与 D-06 NodeSource / MongoDB 代配同构），包索引刷新与安装仍经 apt 本地通道；联网拉取为用户主动发起例外语义（面板零遥测不变）；源文件在版本卸载后保留不回收 |
| **PECL 源（pecl.php.net，v1.12）** | **R-09 用户主动例外** | pecl 通道的安装 / 升级 / 可用版本查询（PECL REST 元数据，HTTP 客户端注入面）/ `pecl list-upgrades` 更新检测联网拉取 PECL 官方扩展仓库（D-37/D-38，PECL_SOURCE_URL 常量；实现期联网核对）——用户主动发起的例外语义（与 PyPI/npm registry/sury 同判），面板零遥测不变 |

> 跨聚合根设计（第 2 章）：不适用——本模块三聚合根（env_install_task / env_package_task 同构，v1.12 +env_config_history 只增记录型）、无跨聚合流程（双层互斥为创建事务内跨表查询协作，D-28/I-13/I-14；Gate 1 订正：原文「单聚合根」已过时）；环境条目为无守门投影实体（domain-model.md 第一部分判定）。

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/env/{resource}/{action}` 三段式；资源单数（env/task/service；**v1.9 +package、package-task**——包任务台账资源名为连字符复合词，保持三段式、不出现四段路径〔Gate 1 订正：原 /env/package/task/* 四段式违反本行约定〕；**v1.11 +php**——PHP 版本清单与版本级安装 / 卸载：/env/php/{versions,install,uninstall}；**v1.12 +config-history**——配置历史回看资源为连字符复合词，保持三段式 /env/config-history/{list,content}） |
| HTTP 方法 | 读=GET，写=POST（面板内部契约） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`（全项目同一契约） |
| 时间格式 | ISO-8601 UTC（公共约定） |
| 认证 | 复用 account-auth：HttpOnly Cookie `dg_session`（AuthRequired） |
| CSRF | 全部 POST 动作须带 `X-CSRF-Token` 头（R-02）；GET 豁免 |
| 中间件链 | AuthRequired → CsrfGuard（POST）→ RequirePerm（权限键见 3.3；按接口，3.3 矩阵）；通道可用性/互斥校验为服务层编排（4.1/4.2），非中间件 |
| 用户类型标注 | 查看接口（env/list、task/list、task/detail；**v1.6 +env/profile、env/config-file、env/versions、env/upgrade-check**；**v1.9 +package/list、package/versions、package-task/list、package-task/detail**；**v1.11 +php/versions**；**v1.12 +package/upgrade-check、package/tree、config-history/list、config-history/content**）：admin+readonly；全部写接口（install/uninstall/service/*；**v1.6 +env/save-config-file、env/save-settings**；**v1.9 +package/install、package/upgrade、package/uninstall**；**v1.11 +php/install、php/uninstall**；**v1.12 +package/install·upgrade 批量形态（仍 admin）**）：admin；**v1.12：package/export（GET 下载类）仅 admin——readonly 越界 AUTH_008（ADR-018 禁只读下载）** |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 | 框架 | AuthRequired/CsrfGuard/RequirePerm；不得自建会话解析 |
| account-auth AuditService.Record | OHS | 操作审计（R-03）；任务创建/终态与审计同事务（SQLite 侧）；服务操作同事务 |
| envpack 适配器 + 包管理器二进制 | 动作通道 | 通道探测/索引刷新/装卸/版本查询（R-08 参数数组，D-03/D-10 超时）；通道错误归一 ENV_001/任务 failed 语义 |
| service-mgmt SysdGateway | 共享适配层 | 服务启停自启与状态查询（D-09）；不复制 systemd 通道实现 |
| SQLite | 存储 | env_install_task 与 env_package_task 两表（5.3；v1.9 +包任务台账，迁移 027）；单连接写串行承载双层互斥原子性（D-04/D-28）；**v1.11：env_install_task +target_version 列（迁移 040 ADD COLUMN 型，既有行 NULL——PHP 版本任务落同一台账）** |
| 环境配置文件与校验命令（os/exec 注入面，v1.6） | 文件 IO + 动作通道 | 主配置文件读写（D-21：内置清单内路径，R-08 文件写入非命令拼接）；配置校验命令参数数组（nginx -t / apache2ctl configtest / httpd -t）；**v1.7：文件大小上限 CONFIG_FILE_MAX_BYTES 读取前/写入前判定（D-26）；生效命令（nginx -s reload）与 RestartUnit 的 JobResult 必须被检查并经 apply 结构回报（D-25）**；文件 IO 与命令经注入面，测试零实况依赖 |
| 包管理器版本查询（envpack ListVersions / UpgradeCheck，v1.6） | 只读数据源 | 仓库版本列表与新版本检测命令参数数组（D-23/D-24）；只读本机索引、不刷新索引、不联网；命令失败归一 ENV_007 / 结论 null |
| **包管理命令（pip/npm/bun/pnpm/dpkg-query/rpm，envpack 扩展，v1.9）** | **数据源 + 动作通道** | **清单查询只读（PKG_LIST_TIMEOUT=30s，解析全注入化——伪执行器承载各管理器输出分支断言，零 runner 实况依赖，沿 envpack 全注入先例）；装卸沿 OpTimeout=600s；全部 R-08 参数数组 + 包名白名单（D-27/D-29）；二进制缺席=ENV_009 如实（非 Linux 上接口仍如实拒绝；页签隐藏由 profile.packageSupported 承载，D-32）**；**用户裁决增补：版本列表查询（pip index versions / npm 源包元数据 HTTP 客户端）注入面 + 超时 PKG_VERSION_QUERY_TIMEOUT=15s；pnpm 命令环境变量注入（PNPM_HOME/PATH，D-32）** |
| **app-mgmt / db-tools 使用情况读契约（PanelUsageGateway，v1.9 用户裁决增补）** | **OHS（进程内读）** | **卸载警示在用判定的数据源（D-30）：HasNodeProjects / ToolDeployed；消费方定义接口、main 装配注入（提供方 app-mgmt Service / db-tools Service）；读取失败保守按在用；契约见 4.1.5 与 api-app-mgmt.md §5.1 / api-db-tools.md §5.1** |
| **site-mgmt PHP 版本在用读契约（PhpVersionUsageGateway，v1.11）** | **OHS（进程内读）** | **PHP 版本卸载守卫的数据源（D-35）：VersionInUse(ctx, phpVersion) → {inUse, sites}；消费方定义接口、main 装配注入（提供方 site-mgmt Service）；读取失败保守拒绝卸载；契约见 4.1.5 与 api-site-mgmt.md §5.1** |
| **sury 源代配（文件 IO + HTTPS 公钥下载，v1.11）** | **动作通道** | **Debian/Ubuntu coinstallable PHP 源文件与 keyring 写入（D-34，D-06 同构）：os-release 矩阵判定、字面量路径写入、公钥经 Go net/http 下载并校验 PGP armored 头；探测 / 文件写入 / HTTP 均经注入面，测试零实况依赖** |
| panel-core | 框架 | 路由组挂载 `/env`；菜单登记「环境管理」 |

### 3.3 权限模型

角色：admin / readonly（panel_role）；无访客可达面。

**接口权限矩阵**：

| 接口 | admin | readonly | CSRF |
|------|-------|----------|------|
| GET /env/env/list | ✓ | ✓（ADR-018 全可看） | —（GET） |
| GET /env/env/profile | ✓ | ✓（ADR-018 全可看；v1.6 补登） | —（GET） |
| GET /env/env/config-file | ✓ | ✓（ADR-018 全可看；v1.6 补登——查看两角色） | —（GET） |
| GET /env/env/versions | ✓ | ✓（ADR-018 全可看；v1.6 补登；响应含新版本检测结论） | —（GET） |
| GET /env/env/upgrade-check | ✓ | ✓（ADR-018 全可看；v1.6 C5） | —（GET） |
| POST /env/env/install | ✓ | ✗（ADR-018 禁变更；v1.6 可带 version） | ✓ |
| POST /env/env/uninstall | ✓ | ✗（同上） | ✓ |
| POST /env/env/major-upgrade（v1.13 补登） | ✓ | ✗（ADR-018 禁变更） | ✓ |
| POST /env/env/uninstall-purge（v1.13 补登） | ✓ | ✗（同上） | ✓ |
| POST /env/env/save-config-file | ✓ | ✗（ADR-018 禁变更；v1.6 补登） | ✓ |
| POST /env/env/save-settings | ✓ | ✗（同上；v1.6 补登） | ✓ |
| GET /env/task/list | ✓ | ✓（ADR-018） | —（GET） |
| GET /env/task/detail | ✓ | ✓（ADR-018） | —（GET） |
| POST /env/service/start / stop / restart | ✓ | ✗（ADR-018 禁变更） | ✓ |
| POST /env/service/enable / disable | ✓ | ✗（同上） | ✓ |
| GET /env/package/list | ✓ | ✓（ADR-018 全可看；v1.9） | —（GET） |
| GET /env/package/versions | ✓ | ✓（ADR-018 全可看；v1.9 用户裁决增补——查看类） | —（GET） |
| GET /env/package-task/list | ✓ | ✓（ADR-018；v1.9） | —（GET） |
| GET /env/package-task/detail | ✓ | ✓（ADR-018；v1.9） | —（GET） |
| POST /env/package/install | ✓ | ✗（ADR-018 禁变更；v1.9） | ✓ |
| POST /env/package/upgrade | ✓ | ✗（同上；v1.9） | ✓ |
| POST /env/package/uninstall | ✓ | ✗（同上；v1.9） | ✓ |
| GET /env/php/versions | ✓ | ✓（ADR-018 全可看；v1.11） | —（GET） |
| POST /env/php/install | ✓ | ✗（ADR-018 禁变更；v1.11） | ✓ |
| POST /env/php/uninstall | ✓ | ✗（同上；v1.11） | ✓ |
| GET /env/package/upgrade-check | ✓ | ✓（ADR-018 全可看；v1.12，用户主动查询） | —（GET） |
| GET /env/package/tree | ✓ | ✓（ADR-018 全可看；v1.12） | —（GET） |
| GET /env/package/export | ✓ | ✗（**v1.12：下载类，ADR-018 禁只读下载**；AUTH_008） | —（GET） |
| GET /env/config-history/list | ✓ | ✓（ADR-018 全可看；v1.12，与配置文件查看同权限） | —（GET） |
| GET /env/config-history/content | ✓ | ✓（同上；v1.12） | —（GET） |

数据权限规则：无行级隔离——环境全景与任务台账两角色可见集完全一致；**v1.6：环境概要、配置文件内容、仓库版本列表、新版本检测结论同样两角色可见集一致**；**v1.9：包/扩展清单、可用版本列表、可用管理器集、包任务台账与输出同样两角色可见集一致**；**v1.11：PHP 版本清单与版本任务台账同样两角色可见集一致**；角色差异仅体现在写接口（含配置保存、版本切换、包安装/升级/卸载与 PHP 版本安装/卸载）。readonly 越界由权限守卫拦截返回 AUTH_008（附边界原因）。

**权限键映射（v1.13 补登，对齐 account-auth v2.12 §D 与 B4 落码现况）**：全部 GET 读接口（含 package/upgrade-check、package/tree、config-history/*）→ `env.view`；全部 POST 写接口与 GET /env/package/export（下载类）→ `env.manage`。内置 admin 全通、readonly 持 `env.view`（与上表内置角色列逐项一致）；自定义角色按权限键判定。

### 3.4 公共规范

**错误码**（ENV_ 前缀本模块 19 个：v1.0 新增 ENV_001~006，v1.6 补登 ENV_007/ENV_008〔v0.6.0 已落码〕；v1.7 零新增——生效失败以 code=0 + apply 结构表达〔D-25〕、超读取上限复用 ENV_007〔D-26〕；**v1.9 新增 ENV_009~013（包与扩展管理，D-27~D-32；ENV_013 为用户裁决增补）**；**v1.11 新增 ENV_014/ENV_015（PHP 多版本并存，D-33~D-36）**；**v1.12 新增 ENV_016~019（包管理增强与配置历史，D-37~D-40）**；鉴权/CSRF/越界/参数校验复用 account-auth 码族）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| ENV_001 | CHANNEL_UNAVAILABLE | 拒绝 | 包管理器不可用（非 Linux / apt 与 dnf·yum 皆未检出，D-03）；data.reason；变更接口前置拒绝，列表不报错（channel.available=false 呈现） |
| ENV_002 | INVALID_ENV_TYPE | 参数错误 | 环境类型非法——envType 不在 env_type 十值内（R-14；v1.1 七值，v1.3 八值 +node，v1.4 九值 +python，**v1.13 十值 +postgresql**） |
| ENV_003 | TASK_IN_FLIGHT | 参数冲突 | 该环境已有任务进行中——同环境在途任务互斥（D-04，data.taskId 指向在途任务）；**v1.9 语义扩展（D-28）：环境级与包级任务同环境双向互斥——data 增 `taskScope ∈ {"env","package"}`（additive）指明在途任务所在台账，前端提示文案区分「环境任务」/「包操作任务」** |
| ENV_004 | NOT_INSTALLED | 拒绝 | 环境未安装（uninstall/service 前置；data.installed=false 实况）；**v1.11 语义扩展：按 phpVersion 寻址的接口传入未安装的版本、php/uninstall 目标版本未装——data +phpVersion（D-35 / D-36）** |
| ENV_005 | TASK_NOT_FOUND | 拒绝 | 任务不存在（台账实况） |
| ENV_006 | UNIT_OP_FAILED | 操作失败 | systemd 服务操作失败（D-09）；data.reason（网关错误详情）；**v1.3 Node 运行时型无服务单元（⚠️A17）：服务操作对 node 如实拒绝 ENV_006（reason=「运行时环境无常驻服务单元，服务操作不适用」），不发起任何 systemd 调用** |
| ENV_007 | CONFIG_UNAVAILABLE | 拒绝 | 配置文件不可用（v1.6 补登 v0.6.0）：文件不存在 / 环境未装 / 未知的文件标识 / 该环境无可调常用项 / 仓库版本列表查询失败；data.reason（可读原因），可附 data.path / data.fileId；**v1.7：文件超过读取大小上限 CONFIG_FILE_MAX_BYTES（D-26）——data={path, sizeBytes, limitBytes, reason}，reason 写明上限（「文件大小超过读取上限 1 MB，无法在面板中打开」）；保存时原文件已超限、常用设置涉及文件超限同用本码** |
| ENV_008 | CONFIG_INVALID | 操作失败 | 配置未能保存（v1.6 补登 v0.6.0）：常用项取值不合法（reason=「取值不合法：{key}」）/ 文件写入失败 / 配置校验失败（已回滚原内容，reason=校验器输出首行）；data.reason；**v1.7：多文件写回中途失败——已写入的文件全部还原后才返回（全有或全无，D-22），reason 写明写失败的文件；常用设置改写后将超过读取上限同用本码（写入前拒绝）。本码不含「生效失败」——生效失败文件已保存，走 code=0 + apply.outcome=failed（D-25）** |
| ENV_009 | PACKAGE_MANAGER_UNAVAILABLE | 拒绝 | 包管理器不可用（v1.9，D-27）：环境不支持包与扩展管理（envType ∉ {php_fpm, python, node}）/ 指定管理器二进制未检出（bun/pnpm/python3/pip 缺席，含 Windows 开发机退化——沿 ENV_001 如实口径零 GOOS 特判）；**php CLI 缺席不归本码**（loadedExtensions=null、参考区不显示、不影响包清单，D-27①——Gate 1 订正：原写「php CLI 与 php-fpm 皆缺席」与 D-27 矛盾）；data={envType, manager, reason}（reason 写明未检出的二进制或不支持原因）；**用户裁决增补：pnpm 全局目录无法确定（服务环境未设置 PNPM_HOME 与 HOME）同归本码；非 Linux 上接口仍如实拒绝——页签隐藏由 profile.packageSupported 承载（D-32）**；**代码对齐订正（2026-12-10）**：清单请求省略 manager 且默认管理器未检出时先退到检出的候选管理器，全部未检出才报本码（D-27④） |
| ENV_010 | PACKAGE_LIST_FAILED | 操作失败 | 包清单查询失败（v1.9，D-27）：清单命令失败/超时/输出不可解析（bun 文本解析失败**不**归本码——空清单+note 如实，见 D-27③；bun 全局目录为空时的非 0 退出同样不归本码，按空清单〔用户裁决增补实测〕）；data.reason（用户可读原因） |
| ENV_011 | PACKAGE_TASK_IN_FLIGHT | 参数冲突 | 该包管理器已有任务进行中（v1.9，D-28）——同 env_type+manager 在途包任务互斥；data.taskId 指向在途包任务（与环境级互斥 ENV_003 分层：不同 manager 可并行） |
| ENV_012 | PACKAGE_NOT_INSTALLED | 拒绝 | 包未安装（v1.9，D-29）——卸载/升级前置已装校验未过；data.packageName（批量卸载任一包未装 → 整体拒绝，data.packageName 指明首个未装包；已装判定以包数据库/pip/npm 元数据状态查询为准，不以显示过滤后的清单为准——基础包不在清单里但在包数据库里是已装，其卸载走 AUTH_012 拒绝而非本码） |
| ENV_013 | PACKAGE_VERSION_LIST_FAILED | 操作失败 | 查不到可用版本（v1.9 用户裁决增补，D-31）：版本列表命令失败/超时、包在源里不存在、源不可达（pip 对后两者报同一句 No matching distribution found，如实合写）、npm 源返回 404；data={envType, manager, packageName, reason}（reason 为用户可读原因） |
| ENV_014 | PHP_VERSION_UNSUPPORTED | 拒绝 | PHP 版本不受支持（v1.11，D-33/D-34）：安装 / 升级的版本不可经面板供给——data={phpVersion, reason}：`unsupported_distro`（非 Debian/Ubuntu 或通道不可用——RHEL 系二期 OUT-24）/ `unsupported_version`（不在版本轨道——含 EOL 版本 5.6~8.0，OUT-25）/ `out_of_track`（实况检出的轨道外已装版本，面板不代为升级）；不创建任务 |
| ENV_015 | PHP_VERSION_IN_USE | 拒绝 | PHP 版本不可卸载（v1.11，D-35，**硬阻断**）：data={phpVersion, reason, sites?}——`in_use`（仍被在管站点引用，sites 列出站点名）/ `usage_unknown`（在用判定读取失败，保守拒绝）/ `last_installed`（最后一个已装版本）；发起时与任务执行前复查同口径（复查不通过 → 任务 failed，error 写明原因）；不创建任务 / 不执行 remove |
| ENV_016 | PECL_UNAVAILABLE | 拒绝 | pecl 通道不可用（v1.12，D-38）：data={envType, phpVersion, reason}——`unsupported_distro`（非 Debian/Ubuntu，RHEL 系二期）/ `version_not_installed`（所选 PHP 版本未装，同 ENV_004 语义但 pecl 同步前置）/ `pecl_tool_missing`（pecl 命令不可用且经发行版通道补装 php-pear 失败）/ `build_tools_missing`（构建工具链 cc/make 缺失——面板不代装编译器）；不创建任务 |
| ENV_017 | PACKAGE_TREE_FAILED | 操作失败 | 依赖树查询失败（v1.12，D-39）：清单/依赖查询命令失败或超时（PKG_LIST_TIMEOUT）；data={envType, manager, packageName, reason}；不可得渠道（bun/pecl）不归本码（返回根节点 + note 如实降级） |
| ENV_018 | PACKAGE_UPDATE_CHECK_FAILED | 操作失败 | 包更新检测失败（v1.12，D-37）：检测命令失败/超时/输出不可解析且全部通道不可判定；data={envType, manager, reason}；部分可判定时以 items[].upgradeAvailable=null + note 如实呈现不报本码 |
| ENV_019 | CONFIG_HISTORY_NOT_FOUND | 拒绝 | 配置历史版本不存在（v1.12，D-40）：historyId 不存在或不属于所查环境+文件（+PHP 版本）；data={envType, fileId, historyId} |
| AUTH_001/002/003/008 | （复用） | — | 未登录/过期/CSRF 失败/readonly 越界（account-auth 归口） |
| AUTH_012 | （复用）VALIDATION | 参数错误 | 请求参数字段级校验失败（v1.6 登记：save-settings 未知键〔field=该键〕、install 的 version 格式非法〔field=version〕、task/list 的 status 筛选非法、task/detail 缺 taskId——data.fields[].field 指明字段；account-auth 码族，v0.6.0 已落码）；**v1.7：save-config-file 的 content 字节数超过 CONFIG_FILE_MAX_BYTES〔field=content，写入前拒绝〕、请求体超过上限〔field=body〕（D-26）**；**v1.9：package/* 的包名不合法〔field=packageName，逐 manager 白名单正则 PACKAGE_NAME_PATTERNS，D-29〕、卸载目标为 distro 通道基础包〔field=packageName，message 写明「这是 PHP 运行时基础包，如需移除 PHP 请使用环境卸载」，D-27①〕、manager 非法或与环境组合不符〔field=manager，取值域 package_manager 枚举 + 环境映射〕、packageNames 为空或超批量上限〔field=packageNames〕、package-task/list 的 status·manager 筛选非法、package-task/detail 缺 taskId、package/versions 的 manager·packageName 非法〔同 list/install〕、install 的 version 格式非法〔field=version，复用 VERSION_PATTERN，D-31〕**；**v1.11：phpVersion 格式非法〔field=phpVersion，PHP_VERSION_PATTERN〕、phpVersion 用于非 php_fpm 环境〔field=phpVersion，R-14 组合校验〕、带 phpVersion 的包操作包名不带同一版本段〔field=packageName，D-36〕**；**v1.12（D-37~D-40）：批量 packageNames 为空 / 超 20 / 与 packageName 同时给出〔field=packageNames〕、批量带 version〔field=version〕、pecl 包名不合法〔field=packageName，PECL_NAME_PATTERN〕、pecl 用于非 php_fpm 环境〔field=manager〕、config-history 的 historyId 缺失 / phpVersion 组合非法〔field=phpVersion〕、依赖树 packageName 不合法〔field=packageName〕** |

**枚举**（本模块 D2 定稿入池 5 项，本次引用；v1.9 +package_manager；**v1.12 package_manager 扩为六值 +pecl（D-38，枚举池 04-business-enum.md 同步）**）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| env_type | nginx \| apache \| docker \| mysql \| redis \| php_fpm \| mongodb \| node \| python \| **postgresql** | 环境标识（全部接口 envType 参数/响应；目录键；v1.1 增 mongodb，v1.3 增 node，v1.4 增 python，**v1.13 增 postgresql（v0.8.0 已发布），十值**） |
| env_task_action | install \| upgrade \| uninstall | 任务动作（task/list·detail 响应；D-05 实况判定；**v1.9 取值域复用**：env_package_task.action 同值域——包级安装/升级/卸载，D-28，同域不另立枚举） |
| env_task_status | pending \| running \| succeeded \| failed | 任务状态（task/list·detail 响应与筛选；D-04 四态机；**v1.9 取值域复用**：env_package_task.status 同值域同四态机定义，D-28） |
| package_manager_family | apt \| dnf \| yum | 通道族（env/list channel.family；探测结论） |
| **package_manager（v1.9 入池；v1.12 六值）** | npm \| bun \| pnpm \| pip \| distro \| pecl | 包与扩展管理通道（package/* 全部接口 manager 参数与响应、env_package_task.manager 列 CHECK；distro=发行版包管理器通道〔PHP 扩展 php-* 包，实际族由 D-03 探测结论解析，不与 package_manager_family 取值重叠——D-27/Q3 口径〕；**pecl=PECL 扩展通道（v1.12，D-38：仅 php_fpm；按 PHP 版本寻址；仅 Debian/Ubuntu 首批，RHEL 二期）**；环境→允许集编译期映射：php_fpm→{distro, pecl}、python→{pip}、node→{npm,bun,pnpm}，R-14 组合校验） |
| bootstrap_status | succeeded \| failed \| skipped | 引导结果（v1.2，task/list·detail bootstrapStatus；NULL=无引导步骤非枚举值；D-18；与 env_task_status 独立；**v1.9：包任务无引导步骤，不涉及本枚举**） |
| panel_role / audit_action / audit_result | （引用） | 权限与审计（account-auth 定稿） |

> v1.6 说明：常用项控件类型 `type ∈ {text, number, switch}` 为**编译期控件类型**（仅驱动前端控件选择，D-22），非枚举池条目、不入池；新版本检测结论 `upgradeAvailable` 为布尔可空字段，非枚举。本模块枚举引用零新增。**v1.7 说明**：配置生效结果 `apply.outcome ∈ {applied, failed, skipped}` 与 `apply.action ∈ {reload, restart, null}` 同为编译期结果值（D-25），非枚举池条目、不入池。**v1.9 说明**：枚举 +1（package_manager 五值入池，04-business-enum.md 同步）；env_task_status/env_task_action 为取值域复用（承载表 +env_package_task，枚举池行注记，零新状态/动作枚举）；ENV_003 的 `taskScope ∈ {"env","package"}` 为编译期判别值不入池；PHP 基础包排除清单、面板依赖包警示清单与在用判定规则、包名白名单正则均为编译期常量数据（非用户可配，与配置文件清单同性质）；**用户裁决增补：版本列表响应的 relation 取值沿 D-23 的编译期结果值，不入池**。**v1.11 说明**：枚举零新增——PHP 版本轨道 PHP_VERSION_TRACKS、发行版自带矩阵 PHP_DISTRO_VERSIONS、sury 源路径、单元名 / 配置目录模板为编译期常量（非用户可配，与发行版映射同性质）；ENV_014 / ENV_015 的 data.reason 取值为编译期判别值不入池；env_task_action 取值域由 PHP 版本安装 / 卸载任务再次承载（仍 install / upgrade / uninstall，零新动作枚举）。**v1.12 说明**：package_manager 扩为六值（+pecl，D-38）；ENV_016~ENV_019 的 data.reason / 检测项 / history source（config_file·settings）为编译期判别值不入池；env_task_action / env_task_status 取值域由批量安装升级与 pecl 任务再次承载（零新状态/动作枚举）。

**业务常量**（审计细粒度动作码，非枚举池条目）：`env_install_started / env_upgrade_started / env_uninstall_started / env_task_finished（终态，detail 含 action/status/error 摘要）/ env_repo_configured / env_bootstrap（v1.2 引导动作，detail 含 envType/bootstrapStatus，**不含密码**）/ env_service_started / env_service_stopped / env_service_restarted / env_service_enabled / env_service_disabled / env_config_updated（v1.6 补登：配置文件保存 detail={envType, fileId, path}；常用设置保存 detail={envType, keys}；**均不含文件内容与取值**；**v1.7：detail 增 applyOutcome / applyAction——生效结果随审计留痕**）`（category 均为 change；object_type=`env_install_task`/`env`，object_id=taskId 或 envType）。db-mgmt 侧引导注册审计 `instance_bootstrapped`（脱敏，见 api-database-mgmt.md）。**v1.6**：版本切换复用 env_install_started / env_upgrade_started，发起审计 detail 增 `version`（目标版本）。**v1.9 新增 4 个包管理审计动作码（沿 env_ 前缀风格，category 均为 change，object_type=`env_package_task`，object_id=taskId）**：`env_package_install_started / env_package_upgrade_started / env_package_uninstall_started`（发起，detail={envType, manager, packageNames}；**用户裁决增补：指定版本时 detail 增 version**）+ `env_package_task_finished`（终态，detail 增 action/status/error 摘要；批量卸载一次发起一次终态——任务是审计对象，不逐包记审计，与 env_task_finished 粒度一致）。**v1.11 新增 2 个 PHP 版本审计动作码（category 均为 change，object_type=env_install_task，object_id=taskId）**：`env_php_version_install_started`（发起，detail={envType:"php_fpm", phpVersion, taskId, action}——安装与升级同一动作码）/ `env_php_version_uninstall_started`（发起，detail={envType:"php_fpm", phpVersion, taskId}）；sury 源代配复用 `env_repo_configured`（detail 增 `repo:"sury"`）；终态沿 `env_task_finished`（detail 增 targetVersion）。两个动作码登记 api-account-auth.md §3.4 字典（v2.10）。**v1.13 补登 2 个动作码（v0.8.0 已落码）**：`env_major_upgrade_started`（change，object_type=env_install_task，object_id=taskId，detail={envType, action:"upgrade", crossMajor:true, version, from, package}）与 `env_purge_uninstall_started`（change，object_type=env_install_task，object_id=taskId，detail={envType, purgeData:true, dataDir, configFiles}）——终态沿 `env_task_finished`；两码尚未登记 api-account-auth §3.4 字典（列待复核）。**v1.12 新增 1 个动作码**：`env_package_exported`（category=change，object_type=env，object_id=envType，detail={envType, manager, count, phpVersion?}，不含包清单内容）；批量安装/升级与 pecl 安装/升级/卸载复用既有 env_package_install_started / env_package_upgrade_started / env_package_uninstall_started / env_package_task_finished（一次发起一次终态，detail 含 manager 与 packageNames 数组/指定版本）；该码登记 api-account-auth.md §3.4 字典（v2.12）。

**业务常量**（操作参数与阈值，非枚举池条目）：

| 常量 | 值 | 说明 |
|------|-----|------|
| PKG_OP_TIMEOUT | 600s | 单包操作命令超时上限（D-10；超时任务终态 failed error=timeout） |
| TASK_OUTPUT_TAIL_LINES | 200 | 任务输出尾部采集行数（D-08；终态定格 output_tail） |
| TASK_LIST_PAGE_SIZE | 50 | 任务列表默认分页（公共分页约定内取值） |
| MONGODB_ORG_TRACK | 8.0 | MongoDB 仓库源版本轨道（⚠️A10；repo.mongodb.org baseurl/list 路径段；待主会话终确认 ⚠️） |
| NODE_LTS_TRACK | 22 | NodeSource LTS 大版本轨道（v1.3 ⚠️A16；编译期钉死——deb.nodesource.com/node_22.x 与 rpm.nodesource.com/pub_22.x 路径段；升级语义=轨道内仓库最新版，多版本切换 OUT；api-db-tools D-13 同值） |
| VENDOR_KEYRING_DIR | /usr/share/keyrings | apt 系第三方公钥落位目录（D-06；signed-by 引用） |
| VENDOR_APT_LIST_DIR | /etc/apt/sources.list.d | apt 系第三方源文件目录（D-06） |
| VENDOR_YUM_REPO_DIR | /etc/yum.repos.d | dnf/yum 系第三方源文件目录（D-06） |
| QUERY_TIMEOUT | 30s | 已装查询命令超时（D-14；dpkg-query/rpm） |
| BOOTSTRAP_READY_TIMEOUT | 60s | 引导等待引擎就绪上限（D-19；间隔 2s 有界重试，超时 bootstrap_status=failed） |
| BOOTSTRAP_PASSWORD_BYTES | 24 | 引导随机强密码随机字节数（D-16；crypto/rand → base64url 32 字符，不弱默认） |
| BOOTSTRAP_ENV_TYPES | mysql,redis,mongodb | 触发安装后配置就绪的环境集合（D-15；编译期常量，非数据库环境无引导） |
| SETTING_VALUE_PATTERN（v1.6） | `^[A-Za-z0-9._:+/=,-]{1,64}$` | 常用项取值白名单（D-22；去空白后非空、长度 ≤64；不合 → ENV_008） |
| VERSION_PATTERN（v1.6） | `^[A-Za-z0-9][A-Za-z0-9.+:~_-]{0,63}$` | 指定版本串白名单（D-23；envpack.ValidPkgVersion——进入命令参数前收窄，R-08；不合 → AUTH_012 field=version） |
| UPGRADE_CHECK_CACHE_TTL（v1.6 C5） | 600s | 新版本检测结论服务端缓存时长（D-24；任务终态失效、面板重启清空） |
| UPGRADE_CHECK_TIMEOUT（v1.6 C5，新设计） | 30s | 单条新版本检测命令超时（D-24；沿 QUERY_TIMEOUT 同量级；超时 → 结论 null） |
| 仓库版本列表查询超时（v1.6 补登） | 沿用 envpack 统一命令超时 PKG_OP_TIMEOUT=600s | v0.6.0 实况：`ListVersions` 经网关统一 `run` 执行，未单设短超时（只读本机索引命令通常亚秒级返回）；如实登记 |
| 配置文件清单 / 常用项清单（v1.6） | 见 4.2.1 两表 | 编译期目录数据（D-21/D-22；非用户可配，随面板版本更新） |
| CONFIG_FILE_MAX_BYTES（v1.7） | 1,048,576（1 MiB） | 环境主配置文件读写大小上限（D-26）：读取前判定（超限 → ENV_007 data.sizeBytes/limitBytes）、保存前判定（超限 → AUTH_012 field=content）；用户可见文案写「1 MB」 |
| CONFIG_APPLY_TIMEOUT（v1.7） | 30s | 配置生效时 `nginx -s reload` 单命令超时（D-25；超时按生效失败回报）；服务重启等待沿用 SysdGateway Job 等待上限 90s（service-mgmt D-01 同口径），不另设 |
| CONFIG_APPLY_REASON_MAX_BYTES（v1.7） | 512 | 生效失败原因文本截断上限（D-25；防止命令输出撑爆响应） |
| PKG_LIST_TIMEOUT（v1.9） | 30s | 包清单与管理器探测只读命令超时（D-27；沿 QUERY_TIMEOUT 量级；超时 → ENV_010 / 检出失败 ENV_009） |
| PKG_BATCH_UNINSTALL_MAX（v1.9） | 20 | 批量卸载单次包数上限（D-28；超限 AUTH_012 field=packageNames；安装/升级恒单包无此参数） |
| PACKAGE_NAME_PATTERNS（v1.9） | 见 D-29 三正则 | 包名白名单（编译期逐 manager：pip PEP 503 规范名 ≤128 / npm 系含 scoped ≤214 / distro php- 前缀；首字符恒非 `-`；不合 → AUTH_012 field=packageName） |
| PANEL_DEPENDENCY_PACKAGES（v1.9） | npm:{pm2, mongo-express, npm, bun, pnpm}；distro 按去版本段后的扩展名:{mysql, mysqli, mysqlnd, mbstring, zip, pecl-zip, gd, curl}；pip:{pip, setuptools} | 面板依赖包卸载警示清单（D-30；编译期常量随面板版本更新；**用户裁决增补：命中且面板实际在用**〔pm2 ⇔ 存在 Node 项目；mongo-express / PHP 扩展 ⇔ 对应数据库工具已部署；包管理器自身与本体恒在用；读取失败保守按在用〕时清单响应下发 packages[].warning 警示文案，前端加重呈现、服务端不阻断） |
| PKG_VERSIONS_MAX（v1.9 用户裁决增补） | 100 | 可用版本列表单次返回上限（D-31；新→旧截取，超出在 note 说明） |
| PKG_VERSION_QUERY_TIMEOUT（v1.9 用户裁决增补） | 15s | 可用版本列表查询超时（D-31；pip index versions 命令与 npm 源元数据 HTTP 请求；超时 → ENV_013） |
| PNPM_HOME 默认目录（v1.9 用户裁决增补） | `<HOME>/.local/share/pnpm`（pnpm 自身默认；服务环境已设置 PNPM_HOME 则用已有值） | pnpm 全局命令环境注入（D-32）：PATH 前置 `${PNPM_HOME}/bin`；非编译期路径常量——运行期解析，解析不了 → ENV_009 |
| EXTERNALLY-MANAGED 标记文件名（v1.9） | `EXTERNALLY-MANAGED`，位于 python3 自报的标准库目录（`python3 -c 'import sysconfig; print(sysconfig.get_path("stdlib"))'`） | PEP 668 标记探测（D-29；Gate 1 订正 W-08 由固定 glob /usr/lib/python3.*/ 改为 sysconfig 自报目录——覆盖 /usr/lib 与 /usr/lib64 两种布局、不误判非 /usr 前缀的 python3；存在 → pip install/uninstall 附加 --break-system-packages 并如实注记） |
| 包变更命令超时（v1.9） | 沿 PKG_OP_TIMEOUT=600s | 包安装/升级/卸载经 envpack 统一 run 通道（D-28；超时任务终态 failed error=timeout 同构） |
| PHP_VERSION_TRACKS（v1.11） | 8.1、8.2、8.3、8.4 | 面板供给的 PHP 版本轨道（D-33；编译期常量随面板版本更新，EOL 版本不提供；轨道外已装版本只读仅可卸载） |
| PHP_DISTRO_VERSIONS（v1.11） | Debian 12→8.2、Debian 13→8.4、Ubuntu 22.04→8.1、Ubuntu 24.04→8.3 | 发行版自带 PHP 版本矩阵（D-33/D-34；按 /etc/os-release 的 ID + VERSION_CODENAME 判定；**设计取值、实现期联网核对**；矩阵外发行版按环境级 php-fpm 元包已装实况的主次版本兜底；该版本安装走发行版仓库不代配） |
| PHP_VERSION_PATTERN（v1.11） | `^[0-9]+\.[0-9]+$` | PHP 版本串白名单（D-36；进入 apt 参数前收窄，R-08；不合 → AUTH_012 field=phpVersion） |
| SURY_LIST_PATH / SURY_KEYRING_PATH（v1.11） | /etc/apt/sources.list.d/dougong-php.list / /usr/share/keyrings/sury-php.asc | sury 源文件与公钥落位（D-34；signed-by 引用；沿 VENDOR_APT_LIST_DIR / VENDOR_KEYRING_DIR 既有目录） |
| SURY_REPO_URL / SURY_KEY_URL（v1.11） | https://packages.sury.org/php/（后接 {codename} main）/ https://packages.sury.org/php/apt.gpg | sury 仓库与公钥地址（D-34；公钥经面板 HTTPS 下载并校验 PGP armored 头，不依赖 curl/gpg；**实现期联网核对**；R-09 用户主动例外语义） |
| PHP_FPM_UNIT_TEMPLATE / PHP_FPM_CONFIG_DIR（v1.11） | `php{X.Y}-fpm.service` / `/etc/php/{X.Y}/fpm` | 版本化服务单元名与配置目录模板（D-36；{X.Y} 已过 PHP_VERSION_PATTERN；pool.d 子目录与 socket 路径约定归 site-mgmt，api-site-mgmt.md v3.5） |
| PHP 版本任务命令超时（v1.11） | 沿 PKG_OP_TIMEOUT=600s | PHP 版本安装 / 卸载经既有环境任务命令通道（D-34/D-35；超时任务终态 failed error=timeout） |
| PACKAGE_BATCH_MAX（v1.12） | 20 | 批量安装 / 批量升级单次包数上限（D-38；与 PKG_BATCH_UNINSTALL_MAX 同值，统一批量上限；超限 AUTH_012 field=packageNames） |
| PECL_NAME_PATTERN（v1.12） | `^[A-Za-z][A-Za-z0-9_.-]{0,63}$` | PECL 包名白名单（D-38；首字符字母杜绝 `-` 选项注入；不合 AUTH_012 field=packageName）；版本串复用 VERSION_PATTERN |
| PKG_UPDATE_CHECK_TIMEOUT（v1.12） | 30s | 包更新检测命令超时（D-37；distro 本机索引查询/各管理器 outdated 命令；超时 → 对应项无法判断或整体 ENV_018） |
| PKG_TREE_MAX_DEPTH / PKG_TREE_MAX_NODES（v1.12） | 10 / 500 | 依赖树深度与节点上限（D-39；超出置 truncated=true 并在 note 说明） |
| CONFIG_HISTORY_KEEP（v1.12） | 20 | 每「环境+文件+PHP 版本」保留的配置历史快照份数（D-40；超出裁剪最旧） |
| PECL_ENABLE_INI_TEMPLATE（v1.12） | `/etc/php/{X.Y}/{fpm,cli}/conf.d/99-dougong-{pkg}.ini`（内容 `extension={ext}.so`） | pecl 扩展版本级启用配置（D-38；{X.Y} 过 PHP_VERSION_PATTERN、{pkg} 过 PECL_NAME_PATTERN 后拼字面量路径；卸载移除该文件） |
| PECL_PREREQ_PACKAGES（v1.12） | `php-pear`、`php{X.Y}-dev` | pecl 安装前置构建依赖（D-38；任务前置经 distro 通道自动补装，输出环注记 `[pecl]`；构建工具链 cc/make 缺失 → ENV_016 build_tools_missing） |
| PECL_SOURCE_URL（v1.12） | `https://pecl.php.net`（REST 元数据 `/rest/r/{pkg}/allreleases2.xml`，实现期联网核对） | PECL 可用版本查询源（D-38；联网=R-09 用户主动例外，HTTP 客户端注入面） |
| 配置历史快照内容上限（v1.12） | 沿 CONFIG_FILE_MAX_BYTES = 1 MiB | 单份快照内容 ≤ 1 MB（D-40；与配置文件读写上限一致） |

**配置项**：无新增——v1.6/v1.7/v1.9/v1.11 全部阈值为编译期常量；无新配置键（npm 镜像沿既有配置 tools.npm_registry——bun/pnpm 代装与其版本列表同沿此配置；bun/pnpm 自身的源配置不做，OUT-21）。

## 4. 聚合根与领域对象详细设计

### 4.1 env_install_task（聚合根，主数据类子形态）

#### 4.1.1 领域模型

**表结构组合**：env_install_task 单表（本模块持久化对象之一；v1.9 +env_package_task、v1.12 +env_config_history；环境实况零台账投影不落库，D-01）。

**字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识（taskId） |
| env_type | TEXT | NOT NULL CHECK(in 十值，v1.13) | 目标环境（env_type；v1.1 七值，v1.3 +node，v1.4 +python，v1.13 +postgresql） |
| action | TEXT | NOT NULL CHECK(in install,upgrade,uninstall) | env_task_action（D-05 实况判定落库） |
| status | TEXT | NOT NULL DEFAULT 'pending' CHECK(in pending,running,succeeded,failed) | env_task_status（四态机 D-04） |
| output_tail | TEXT | NOT NULL DEFAULT '' | 命令输出尾部（D-08 ring 采集，running 追加更新/终态定格） |
| error | TEXT | NULL | 失败原因（failed 终态；含 timeout/面板重启中断） |
| requested_by | TEXT | NOT NULL | 发起者用户名（admin） |
| created_at / updated_at | DATETIME | NOT NULL | 发起时间 / 状态更新时间 |
| started_at / finished_at | DATETIME | NULL | 执行开始 / 终态时间 |
| bootstrap_status | TEXT | NULL CHECK(in succeeded,failed,skipped) | 引导结果（v1.2，D-18；NULL=无引导步骤〔非数据库环境/卸载/包操作失败未达引导〕；终态定格） |
| bootstrap_note | TEXT | NULL | 引导摘要/原因（v1.2；不含密码；终态定格） |
| target_version | TEXT | NULL CHECK(target_version IS NULL OR env_type='php_fpm') | 目标 PHP 版本（v1.11，D-33；如 "8.3"；NULL=环境级操作〔既有语义〕；迁移 040 ADD COLUMN 型） |

**不变量**（聚合内）：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | 同环境在途唯一：同 env_type 至多一个 pending/running 任务；**v1.9 扩展（D-28）：互斥判定跨两表——创建环境任务时同 env_type 存在在途包任务（任一 manager）同样拒绝（ENV_003 data.taskScope="package"）；反向由包任务侧 I-13 承载；**v1.11：PHP 版本任务（env_type=php_fpm 且 target_version 非空）同受本互斥约束——互斥粒度仍为 env_type 而非版本（同一时间只允许一个 PHP 版本任务；apt/dpkg 全局锁前置拦截）；版本任务在途时该环境的环境级装卸与包任务同样被拒** | 创建事务内判定（ENV_003，data.taskId+taskScope）；SQLite 单写者串行保证原子 |
| I-02 | 终态不可逆：succeeded/failed 不再迁移；重新发起=新任务行 | 写侧编排（D-04） |
| I-03 | 任务创建与发起审计同事务；终态落库与终态审计同事务 | D-12 同构（均 SQLite 侧） |
| I-04 | 重启恢复：启动扫描 running 任务标 failed（error=「面板重启中断」），不续跑；**v1.9：启动扫描扩展为两表（env_install_task + env_package_task），pending 一并终态化同口径** | main 装配启动环节（D-04/D-28） |
| I-05 | 输出尾部上限：output_tail 恒为最近 ≤TASK_OUTPUT_TAIL_LINES 行 | 采集侧保证（D-08） |
| I-09 | 引导结果与任务终态同事务定格（v1.2）：bootstrap_status/note 随 Finish 同事务落库；引导失败不改任务 status（包操作结果独立，D-18）；bootstrap_note/审计/输出不含密码 | D-18 同事务（Finish 扩展，SQL #7/#10） |

**领域服务**：EnvCatalog（编译期目录+映射，D-02）、ChannelDetector（D-03）、TaskWorker（D-04 执行链：索引刷新→仓库代配→装卸→**安装后配置就绪引导〔D-15~D-19，数据库类 install/upgrade 成功后〕**→终态+审计）、EnvProber（实况探测编排：EnvPackGateway 版本查询+SysdGateway 单元状态）、ServiceOps（D-09 启停自启编排+审计）、**BootstrapTrigger（v1.2：服务就绪〔SysdGateway 幂等 start〕+ 消费 db-mgmt BootstrapAfterInstall OHS + 引导结果回写，D-15/D-19）**。

#### 4.1.2 状态模型

env_task_status 四态状态机（⚠️A3）：

| 当前状态 | 目标状态 | 触发 | 接口 |
|---------|---------|------|------|
| pending | running | worker 取出任务开始执行 | install/uninstall 创建后异步 |
| running | succeeded | 命令链全部成功（退出码 0） | worker 终态回写 |
| running | failed | 命令失败 / 仓库写入失败 / 超时（PKG_OP_TIMEOUT） | worker 终态回写（error+输出定格） |
| running | failed | 面板重启恢复 | 启动扫描（I-04，error=面板重启中断） |

无审批/驳回环节（管理员即时发起异步执行）；状态变迁历史经任务台账本体（每任务一行全生命周期）+ 审计（started/finished 两段）。

#### 4.1.3 子流程设计

无（任务执行状态机为聚合根本体——与 backup_run 同构判定，domain-model.md 第四部分注记；worker 为后台机制链路非独立调度周期任务）。

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /env/env/list | GET | admin+readonly | 环境全景（目录+实况+通道状态；实时探测 D-01） |
| /env/env/install | POST | admin | 安装/升级（已装=升级幂等 D-05；异步任务 D-04；仓库代配 D-06） |
| /env/env/uninstall | POST | admin | 卸载（保守 remove D-07；已装前置；异步任务） |
| /env/env/major-upgrade（v1.13 补登） | POST | admin | MySQL/MariaDB 跨大版本升级（仅升不降；源中须存在完全一致的版本；异步 upgrade 任务，审计 env_major_upgrade_started；D-41②） |
| /env/env/uninstall-purge（v1.13 补登） | POST | admin | MySQL/MariaDB 卸载并删除数据目录与配置（输入环境名强确认；异步 uninstall 任务，审计 env_purge_uninstall_started；D-41③） |
| /env/env/profile | GET | admin+readonly | 环境设置页概要：条目实况 + 是否有服务 + 配置文件清单（v1.7 +sizeBytes/tooLarge）+ 常用项当前值（v1.6 补登，D-21/D-26）；**v1.9 用户裁决增补：+packageSupported（非 Linux 隐藏「包与扩展」页签的依据，D-32）** |
| /env/env/config-file | GET | admin+readonly | 环境主配置文件内容全文（v1.6 补登，D-21；大小上限 CONFIG_FILE_MAX_BYTES，v1.7 D-26） |
| /env/env/save-config-file | POST | admin | 保存环境主配置文件全文（校验失败还原；v1.6 补登，D-21；响应带生效结果 apply，v1.7 D-25/D-26） |
| /env/env/save-settings | POST | admin | 保存常用设置（清单驱动整行替换；多文件全有或全无；v1.6 补登，D-22；响应带生效结果 apply，v1.7 D-25） |
| /env/env/versions | GET | admin+readonly | 仓库版本列表 + 新版本检测结论（v1.6 补登 + C5 扩展，D-23/D-24） |
| /env/env/upgrade-check | GET | admin+readonly | 全部已装环境的新版本检测结论（v1.6 C5，D-24） |
| /env/task/list | GET | admin+readonly | 任务台账（envType/status 筛选，分页） |
| /env/task/detail | GET | admin+readonly | 单任务详情（输出尾部排障） |
| /env/service/start · stop · restart | POST | admin | 服务启停重启（SysdGateway D-09） |
| /env/service/enable · disable | POST | admin | 自启开关（同上） |
| /env/php/versions | GET | admin+readonly | PHP 版本清单（v1.11：轨道 ∪ 发行版自带 ∪ 实况检出的零台账投影；已装 / 服务态 / 默认版本 / 是否仍被站点使用；D-33） |
| /env/php/install | POST | admin | 并存安装 / 升级指定 PHP 版本（v1.11；异步任务 +target_version；sury 源代配 D-34） |
| /env/php/uninstall | POST | admin | 卸载指定 PHP 版本（v1.11；三重守卫硬阻断 + 执行前复查 D-35） |
| /env/config-history/list | GET | admin+readonly | 配置历史版本清单（v1.12，D-40；按环境+文件+PHP 版本时间倒序） |
| /env/config-history/content | GET | admin+readonly | 配置历史单版本内容（v1.12，D-40；只读，≤1 MB） |

> **v1.9**：包与扩展管理 7 接口（package/list·versions·install·upgrade·uninstall 与 package-task/list·detail）作用于 env_package_task 聚合与包清单投影，详情见 4.3.4；模块接口全集 16→23（GET 7→11 / POST 9→12）。
>
> **v1.11**：PHP 多版本 3 接口（php/versions·install·uninstall）作用于 env_install_task（+target_version）与 PHP 版本清单投影，详情见文末「增量 v1.11」A 节；模块接口全集 23→26（GET 11→12 / POST 12→14）。
>
> **I-01 注记（2026-12-21，Gate 1 订正）**：既有已落码未登记路由 2 条——POST /env/env/major-upgrade、POST /env/env/uninstall-purge（归 B5 文档同步）；**v1.13 B5 已补登（D-41）**：两条已入本表、3.3 权限矩阵与接口详情，文档口径接口数由 31 修正为 **33（GET 17 / POST 16）**，本文档接口数口径与代码注册路由对齐（实际已注册 33 条）。

**接口详情**（全部写接口隐含 CSRF 与 AUTH_008 角色边界；install/uninstall 隐含通道可用性 ENV_001 前置与互斥 ENV_003，不再逐条重复）：

- **GET /env/env/list**：无参。处理：ChannelDetector 探测（D-03）→ EnvCatalog 十条目 × EnvProber 逐环境探测（已装/版本经 EnvPackGateway 多候选查询〔D-02/D-14〕，服务运行/自启经 SysdGateway 单元名映射〔⚠️A8 全名；php-fpm apt 版本化单元经 ListUnits 前缀扫描〕；**v1.3 Node 特化**：版本经 `node --version` 二进制查询〔FR-08②，去 v 前缀；二进制缺席 version=null 不虚构，已装判定仍归包数据库〕，单元映射空→不发起单元查询、unitName=""、serviceRunning/serviceEnabled=null 如实〔⚠️A17〕；**v1.4 Python 特化（⚠️A18）**：版本经 `python3 --version` 二进制查询〔FR-09②，去前缀；缺席 null 如实〕+ **venv/pip 能力位一并探测**〔venvSupport：`python3 -m venv` 模块判定；pipAvailable：pip 可执行判定——就绪度分层承载〕，单元映射空→unitName=""/serviceRunning/serviceEnabled=null 如实）→ 在途任务标记（I-01 查询 pending/running 归组）。响应 data=`{channel:{family: package_manager_family|null, available: boolean}, items:[{envType, displayName, description, installed: boolean|null, version: string|null, serviceRunning: boolean|null, serviceEnabled: boolean|null, unitName: string, venvSupport: boolean|null, pipAvailable: boolean|null, runningTaskId: number|null}], generatedAt}`（三态 D-01：通道不可用=全条目 null+页头横幅；条目级真错误=该条目 null「探测不可用」角标；未装=installed=false 含包名不在包数据库形态；unitName 随映射表下发供呈现；**v1.4：venvSupport/pipAvailable 仅 python 条目携带〔非 null〕，其余条目 null——additive 可空字段**）。审计：—（查看类）。
- **POST /env/env/install**：req `{envType, version?}`（**v1.6：version 可选**——指定目标版本；格式须匹配 VERSION_PATTERN，否则 AUTH_012 field=version；省略=安装仓库最新版；D-23）。校验：envType ∈ env_type（ENV_002）；通道可用（ENV_001，data.reason）；I-01 互斥（ENV_003，data.taskId）。执行：action 按实况判定（未装=install/已装=upgrade〔多候选任一命中即已装〕，D-05）→ INSERT 任务（pending）+ 发起审计同事务（I-03）→ worker 异步执行（D-06 仓库代配〔needsVendorRepo 时**先于索引刷新**，env_repo_configured 审计；发行版不支持组合任务 failed〕→索引刷新→安装〔候选首选〕→**安装后配置就绪引导〔v1.2，仅 env_type∈BOOTSTRAP_ENV_TYPES 且包操作成功：服务就绪（SysdGateway 幂等 start，D-19）→消费 db-mgmt BootstrapAfterInstall OHS（建账户/设密码/注册实例凭据，D-15/D-16）→引导结果 bootstrap_status/note，幂等保守 D-17；引导失败不改包安装 succeeded，D-18〕**→终态落库+审计〔bootstrap_status/note 同事务定格，I-09〕）。响应 data=`{taskId, action: env_task_action}`（引导异步执行，结果经 task/detail 呈现；**v1.6：带 version 时响应形状不变——worker 从内存取出该任务的目标版本调 `InstallAtVersion`，输出环注记 `[version] <ver>`；在途互斥同样生效，ENV_003**）。审计：env_install_started / env_upgrade_started（change，detail={envType, action}；**v1.6：指定版本时 detail 增 version**）+ env_repo_configured（代配时）+ **env_bootstrap（引导时，detail={envType, bootstrapStatus}，不含密码）** + env_task_finished（终态）。
- **POST /env/env/uninstall**：req `{envType}`。校验：envType（ENV_002）；通道（ENV_001）；已装（ENV_004，data.installed）；I-01 互斥（ENV_003）。执行：INSERT 任务（action=uninstall，pending）+审计 → worker 执行 remove（保留配置与数据，D-07；卸载目标=候选数组中实际命中〔已装〕的包）。响应 data=`{taskId, action:"uninstall"}`。审计：env_uninstall_started + env_task_finished。
- **POST /env/env/major-upgrade**（v1.13 补登，D-41②）：req `{envType, version}`。校验（全部同步、不创建任务、不改配置）：envType 必须为 `mysql`（否则 ENV_007 data.reason「只有 MySQL 或 MariaDB 可以跨大版本升级」）；version 非空且合法版本号（否则 ENV_007）；通道可用（ENV_001）；已装（ENV_004）；按 `主.次` 比较目标与当前版本——降级 / 同大版本 / 无法解析（ENV_007 data.reason，同大版本提示改用版本页「切换」）；读源版本列表失败（ENV_007）；须存在与 version 完全一致的源版本（仅同大版本存在则 ENV_007 reason 说明无完全一致版本；该大版本不存在则 ENV_007 reason 说明软件源不支持）。执行：互斥 ENV_003 → INSERT env_install_task(action=upgrade, pending) + 审计 `env_major_upgrade_started`（同事务）→ 立即返回 `{taskId, action:"upgrade"}`；worker 刷新索引后复查目标版本仍在（不在则任务 failed 不安装）→ `InstallAtVersion` 安装；任务输出含 `[version]`/`[major] 跨大版本` 注记；附注仅在进程内（重启后任务已终态为 failed）。审计：env_major_upgrade_started / env_task_finished。
- **POST /env/env/uninstall-purge**（v1.13 补登，D-41③）：req `{envType, confirmName}`。校验（同步、不创建任务）：envType 必须为 `mysql`（否则 ENV_007）；通道可用（ENV_001）；已装（ENV_004）；**强确认** confirmName === 当前实例显示名（MySQL，实况为 MariaDB 时 MariaDB；不一致 ENV_007「请输入环境名「{name}」确认。没有卸载，也没有删除数据」）；解析配置文件（/etc/mysql/**、/etc/my.cnf、/etc/my.cnf.d 等存在文件）并从中取 datadir——配置文件缺失 / datadir 缺失 / 非绝对路径 / 出现多个不同 datadir / datadir 为系统目录或其子路径 / 不存在 / 是符号链接 / 不是目录 / 不像 MySQL·MariaDB 数据目录 均拒绝 ENV_007（零变更）。执行：互斥 ENV_003 → INSERT env_install_task(action=uninstall, pending) + 审计 `env_purge_uninstall_started`（detail={envType, purgeData:true, dataDir, configFiles}，同事务）→ 立即返回 `{taskId, action:"uninstall"}`；worker 先 remove 包装，成功后删数据目录（removeAll）并逐个删 /etc 下已登记配置文件（逐项跳过 /etc 以外路径与目录、未删净项列入错误），删净输出 `[purge] 已删除数据目录 {dir}`；任一删除失败 → 任务 failed，error 说明「包装已卸载，但……」及未删净路径。审计：env_purge_uninstall_started / env_task_finished。
- **GET /env/task/list**：query `{envType?(env_type), status?(env_task_status), page?, pageSize?(默认 50)}`。响应 data=`{items:[{id, envType, action, status, requestedBy, createdAt, startedAt?, finishedAt?, error?, bootstrapStatus?: bootstrap_status|null, bootstrapNote?: string|null}], total}`（created_at 倒序；**v1.2 +bootstrapStatus/bootstrapNote**——NULL=无引导步骤，前端列表引导角标数据源，D-18）。审计：—（查看类）。
- **GET /env/task/detail**：query `{taskId}`。校验：任务存在（ENV_005）。响应 data=`{...list 项全字段（含 bootstrapStatus/bootstrapNote）, outputTail}`（outputTail 含 [bootstrap] 行；前端详情引导结果横幅数据源，D-18）。审计：—（查看类）。
- **GET /env/env/profile**（v1.6 补登，D-21）：query `{envType}`。校验：envType ∈ env_type（ENV_002）。处理：条目实况（复用 EnvList 探测，等价于 env/list 中该环境的一项）+ hasService（目录条目有单元映射或版本化单元模式；Node/Python 为 false）+ 配置文件清单（内置清单逐项探测路径存在性；glob 命中优先于固定候选）+ 常用项当前值（读对应文件内容按正则捕获；文件不存在或未找到 → value=""；**v1.7：文件超过 CONFIG_FILE_MAX_BYTES 时不读内容，其常用项 value=""、该文件 tooLarge=true**；示例占位行按未配置读取，D-22）。响应 data=`{item: EnvItem, hasService: boolean, configFiles:[{id, label, path, exists, sizeBytes: number|null, tooLarge: boolean}], settings:[{key, label, hint, type, value, fileId, options?}], packageSupported: boolean, generatedAt}`（sizeBytes=文件字节数、不存在为 null；tooLarge=sizeBytes > CONFIG_FILE_MAX_BYTES——两项 v1.7 additive；**packageSupported=运行系统为 Linux 且 envType ∈ {php_fpm, python, node}——v1.9 用户裁决增补 additive，前端仅在 true 时渲染「包与扩展」页签，D-32**）——Node/Python：configFiles=[]、settings=[]、hasService=false；Docker：configFiles=[daemon.json]、settings=[]。审计：—（查看类）。
- **GET /env/env/config-file**（v1.6 补登，D-21）：query `{envType, fileId}`。校验：envType（ENV_002）；fileId ∈ 该环境内置清单（否则 ENV_007 data.reason=「未知配置文件」）；文件存在（否则 ENV_007 data={path, reason:"文件不存在"}）；**v1.7：文件大小 > CONFIG_FILE_MAX_BYTES → ENV_007 data={path, sizeBytes, limitBytes, reason:"文件大小超过读取上限 1 MB，无法在面板中打开"}（D-26，不读取内容）**；读取失败 → ENV_007 data={path, reason}。响应 data=`{fileId, path, content}`（content=文件全文，不截断不转义；字节数 ≤ CONFIG_FILE_MAX_BYTES）。审计：—（查看类，两角色）。
- **POST /env/env/save-config-file**（v1.6 补登，D-21；**v1.7 修订，D-25/D-26**）：req `{envType, fileId, content}`。校验：envType（ENV_002）；fileId ∈ 内置清单且文件存在（否则 ENV_007 data.reason=「配置文件不存在」）；**content 字节数 ≤ CONFIG_FILE_MAX_BYTES（否则 AUTH_012 field=content，写入前拒绝）；原文件大小 ≤ CONFIG_FILE_MAX_BYTES（否则 ENV_007 data={path, sizeBytes, limitBytes, reason}）**。执行（保存管线）：读原内容留内存 → 写入 content（0644）→ 配置校验（nginx / Apache）→ 失败**还原原内容**并返回 ENV_008 data.reason（校验器输出首行；nginx 二进制缺失 → reason=「找不到 nginx，无法校验配置」）→ 通过后**生效一次（D-25）**：无服务单元或服务未运行 → 不生效（skipped，不因保存而启动服务）；nginx 且运行中 → `nginx -s reload`（失败即 failed，**不再自动回退重启**）；其余有单元且运行中 → RestartUnit 等待终态 ≤90s（Job 失败 / 超时即 failed）→ 审计 env_config_updated（change；object_type=env，object_id=envType，detail={envType, fileId, path, applyOutcome, applyAction}）。**响应 data=`{fileId, path, apply: {outcome, action, reason, unit}, historyRecorded: boolean}`**——`outcome ∈ {applied, failed, skipped}`、`action ∈ {reload, restart, null}`、`reason: string|null`（failed=用户可读失败原因〔≤512 字节〕；skipped=说明；applied=null）、`unit: string|null`（服务单元名）；**保存成功恒 code=0，生效失败不另设错误码、不回滚文件**；**v1.12（D-40）：写入且校验通过后写入配置历史快照（与裁剪同一 DB 事务，SQL#19/#22）——快照事务失败捕获后不回滚已落盘文件，`historyRecorded=false`（code 仍 0）；`historyRecorded=true`=快照已留存**。写入失败 → ENV_008 data.reason=「写入失败：…」。
- **POST /env/env/save-settings**（v1.6 补登，D-22）：req `{envType, values: {key: value, …}}`。校验：envType（ENV_002）；该环境有常用项（否则 ENV_007 data.reason=「该环境没有可调的常用项」）；values 中每个键 ∈ 内置清单（未知键 → AUTH_012 field=该键，message=「未知配置项」）；每个取值去空白后非空且匹配 SETTING_VALUE_PATTERN（否则 ENV_008 data.reason=「取值不合法：{key}」）。执行（**v1.7 修订：全有或全无**）：按键所属 fileId 分组 → **先在内存中对每个涉及文件完成「读取 → 已有项整行替换（保留缩进）/ 缺项追加文件末尾」得到新内容**（涉及文件大小 > CONFIG_FILE_MAX_BYTES → ENV_007 data={path, sizeBytes, limitBytes, reason}；改写后将超限 → ENV_008 data.reason，均写入前拒绝）→ 按清单顺序逐个写入 → **任一文件写入失败：已写入的文件全部还原为保存前内容后才返回 ENV_008 data={reason:「写入失败：{label}」， fileId}（reason 注明已恢复；某文件还原失败时 reason 追加「请人工检查 {path}」）** → 校验失败：全部还原并返回 ENV_008 → **全部写入且校验通过后生效一次（D-25）** → 审计 env_config_updated（detail={envType, keys:[所提交的键], applyOutcome, applyAction}，不含取值）。**响应 data=`{envType, keys:[…], apply: {outcome, action, reason, unit}, historyRecorded: boolean}`**（apply 结构同 save-config-file；v1.6 响应仅 `{envType, keys}`，apply 为 v1.7 additive；**v1.12（D-40）：每个被写入文件各留一份保存后内容快照（source=`settings`），与裁剪同一 DB 事务；快照事务失败捕获后不回滚已落盘文件，`historyRecorded=false`（code 仍 0）**）。values 为空对象 → 无文件写入、不生效，返回 keys=[]、apply.outcome=skipped（如实）。
- **GET /env/env/versions**（v1.6 补登，D-23；C5 扩展 D-24）：query `{envType}`。校验：envType（ENV_002）；通道可用（否则 ENV_001 data.reason）。处理：候选包名=目录首选；无候选 → versions=[]；否则调用 envpack ListVersions（apt：`apt-cache madison <pkg>`；rpm 系：`dnf|yum list --showduplicates <pkg>`）解析去重保序；current=包数据库已装版本（未装 → current=""）；「当前」标记=完全相等或任一侧前缀匹配，未命中且 current 非空 → 置顶补入 {version: current, current: true}；**C5 扩展**：同一检测逻辑得出 latest / upgradeAvailable / note（经缓存，D-24）。查询失败 → ENV_007 data.reason。响应 data=`{envType, current, latest: string|null, upgradeAvailable: boolean|null, note: string|null, versions:[{version, current: boolean, relation: "newer"|"same"|"older"|null}]}`（latest/upgradeAvailable/note 为 v1.6 C5 additive 可空字段——未装环境 upgradeAvailable=null、note=「未安装」；**relation 为 v1.8 additive 字段——服务端按版本比较给出每项相对 current 的关系，current 为空时 relation=null；前端切换确认弹层据此写明新旧关系，降级时对数据库类环境额外提示数据格式风险**）。审计：—（查看类，两角色）。
- **GET /env/env/upgrade-check**（v1.6 C5，D-24）：无参。处理：通道不可用 → **全部环境条目**（十环境）结论 null（note=「包管理器通道不可用」，installed=null；接口本身 code=0，不报错——查看类不让列表报错；代码对齐订正 2026-12-01：原写「全部已装环境」，与实现逐目录条目返回不一致）；否则逐环境取检测结论（未装 → installed=false、note=「未安装」，不执行检测命令；实况探测失败 → installed=null、note=「探测不可用」〔A-ENV5〕；已装 → 检测结论缓存命中直接返回、未命中执行检测命令，同键并发合并）。响应 data=`{items:[{envType, installed: boolean|null, current: string|null, latest: string|null, upgradeAvailable: boolean|null, note: string|null, checkedAt: string|null}], generatedAt}`——items 覆盖十环境（与 env/list 同序，便于前端按 envType 对位）；installed 取自实况探测；`upgradeAvailable`：true=有新版本 / false=已是最新 / null=无法判断（未装、通道不可用、检测失败或超时）；`latest`=可升级到的版本（仅 upgradeAvailable=true 时非空）；`note` 仅 null 时非空（可读原因）；`checkedAt`=该结论的计算时刻（缓存命中时为原计算时刻；无结论时 null）。审计：—（查看类，不写审计）。性能约定：rpm 系单条检测可达数秒——前端在 env/list 返回后异步调用本接口，标记后到（D4）。
- **POST /env/service/{start|stop|restart|enable|disable}**：req `{envType}`（路径段承载服务动作）。校验：envType（ENV_002）；**v1.3 运行时型前置拒绝（⚠️A17）：node 无服务单元（单元映射空）→ ENV_006 data.reason=「运行时环境无常驻服务单元，服务操作不适用（node）」，先于已装校验、不发起任何 systemd 调用**；已装（ENV_004——服务操作对象为已装环境单元）；单元存在（单元不存在经网关错误 ENV_006）。执行：SysdGateway 按映射单元名操作（D-09，等待终态语义同 service-mgmt）→ 同事务审计。响应 data=`{envType, unit: unitName, result: "ok"|失败 ENV_006 data.reason}`。审计：env_service_started/stopped/restarted/enabled/disabled（change，detail={envType, unit}）。

**跨接口复用规则**：实况探测统一 EnvProber（list/安装 action 判定/卸载前置共用）；任务执行统一 TaskWorker（install/uninstall 共用命令链骨架）；服务操作统一 ServiceOps；审计统一 AuditService.Record（I-03 同事务）。

**幂等语义**：install 重复提交经 I-01 互斥拒绝（在途时 ENV_003 如实；终态后重复 install=新升级任务，幂等终态）；uninstall 未装报 ENV_004（如实）；服务操作对已处目标态幂等（systemd 语义，start 对已运行无副作用）；task/detail 重复读无副作用。防重复提交为前端在途态（P3 过程数据）。

#### 4.1.5 领域事件与集成

无 MQ、无领域事件。仓储契约：`EnvTaskRepository { Create(tx), GetByID, List(筛选+分页), UpdateStatus(tx)(running/终态), AppendOutputTail, Finish(tx)(status/error/bootstrap_status/bootstrap_note 同事务，v1.2 扩展), FailRunningAll(tx)(重启恢复), **InFlightAll(ctx)(v1.9 语义不变——环境列表在途标记仍只读本表)** }`；**v1.9 +`EnvPackageTaskRepository { Create(tx), GetByID, List(envType/manager/status 筛选+分页), MarkRunning, AppendOutput, Finish(tx)(status/error 同事务+终态审计), FailRunningAll(tx)(重启恢复), InFlight(envType, manager)(tx)(包级互斥), InFlightByEnv(envType)(tx)(供环境级任务创建反向互斥，D-28/I-13) }`（4.3.5）**。**跨模块 OHS 消费契约（v1.2，进程内，单向 env-mgmt→db-mgmt）**：`BootstrapGateway { BootstrapAfterInstall(ctx, engine string, actorName string) (BootstrapOutcome, error) }`——db-mgmt Service 实现，main 装配注入；`BootstrapOutcome { Status string(succeeded|failed|skipped), Note string(摘要/原因，不含密码), InstanceID *int64(注册成功时) }`；契约权威定义见 api-database-mgmt.md §5.1。**v1.9 用户裁决增补（D-30）：`PanelUsageGateway { HasNodeProjects(ctx) (bool, error); ToolDeployed(ctx, toolType) (bool, error) }`——卸载警示在用判定的读契约（进程内，单向 env-mgmt→app-mgmt/db-tools；消费方定义接口、main 装配注入，沿本段 BootstrapGateway 先例；提供方登记 api-app-mgmt.md §5.1 / api-db-tools.md §5.1）**。本机资源侧网关契约（进程内适配层，非 SQL）：

```
EnvPackGateway {
  DetectChannel() (family string, available bool)          // exec.LookPath apt/dnf/yum（D-03，非外呼）
  QueryInstalled(family, pkgName) (version string, installed bool, err)  // D-14：dpkg Status 字段判定 + LC_ALL=C；"no packages found matching"/rpm not installed=未装非错误；候选数组编排归 service 层
  RefreshIndex(family, timeout) (outputTail string, err)   // apt update / dnf makecache（D-05）
  EnsureVendorRepo(envType, family) (summary string, err)  // 仓库源代配（D-06 v1.1 实现：os-release 判定 + apt keyring 下载/yum repo 写入；summary 进任务输出；探测/文件写入/HTTP 可注入测试）
  Install(family, pkgName, timeout) (outputTail, err)      // 参数数组（D-10）
  Remove(family, pkgName, timeout) (outputTail, err)
  BinaryVersion(ctx, bin) (version string, err)            // v1.3：node --version；v1.4：python3 --version 参数数组（FR-08②/FR-09②）；二进制不存在=错误如实，调用方 version=null
  ProbeVenvSupport(ctx) (bool, err)                        // v1.4：python3 -m venv --help 判定 venv 支撑（FR-09②；R-08 参数数组）
  ProbePipAvailable(ctx) (bool, err)                       // v1.4：pip3/pip 可执行判定（FR-09②）
  ProbeNpmAvailable(ctx) (bool, err)                       // v1.5：npm --version 可执行判定（R-08 参数数组；缺席或不可执行=false 非错误）
  ProbePm2Available(ctx) (bool, err)                       // v1.5：PM2 可执行文件存在性判定——只查文件、不执行 pm2 命令（任何 pm2 命令都会拉起守护进程）；DOUGONG_PM2_BIN 可覆盖判定路径（开发机隔离验证）
  NpmInstallGlobal(ctx, pkg) (outputTail string, err)      // v1.5：npm install -g <pkg> --no-audit --no-fund [--registry 配置 tools.npm_registry]（D-20）
  Pm2Startup(ctx) (outputTail string, err)                 // v1.5：pm2 startup systemd 注册开机自启；非 Linux / 无 systemd 如实失败（D-20）
  SetNpmRegistry(registry string)                          // v1.5：装配期注入 npm 源镜像（空=官方源）
  ListVersions(ctx, family, pkgName) ([]string, error)      // v1.6 补登：仓库可安装版本（apt-cache madison / dnf|yum list --showduplicates；去重保序；R-08 参数数组）
  InstallAtVersion(ctx, family, pkgName, version) (outputTail string, err)  // v1.6 补登：按指定版本安装（apt pkg=ver / rpm pkg-ver；version 空等同 Install）
  UpgradeCheck(ctx, family, pkgName, installed) (UpgradeVerdict, error)     // v1.6 C5（新设计）：新版本检测——只读本机包索引；Verdict{Latest string|null; Available *bool; Note string}；缓存与合并在 service 层

  // ---- v1.9 包与扩展管理（D-27~D-32；PkgEntry{Name, Version}；只读命令 PKG_LIST_TIMEOUT=30s，变更命令沿统一 run 通道 OpTimeout=600s；解析/探测全注入化）----
  ListInstalledPhpPackages(ctx, family) ([]PkgEntry, error) // dpkg-query -W 'php-*'（带 ${Status}，适配器内只留已装两态）/ rpm -qa 'php-*'（LC_ALL=C；基础包排除与 apt 系元包不单列的呈现过滤在 service 层，编译期数据）
  PhpLoadedModules(ctx) ([]string, error)                   // php -m（与 toolx.PhpExtensions 同口径：30s/小写归一/段标题剔除——envpack 自持实现不跨适配器借用；php CLI 缺席=错误如实，调用方 loadedExtensions=null）
  PipList(ctx) ([]PkgEntry, error)                          // python3 -m pip list --format=json --disable-pip-version-check（解析容错剥离前置警告行）
  PipInstall(ctx, pkg, upgrade, breakSystemPackages) (string, error)   // python3 -m pip install [-U] <pkg> [--break-system-packages]（D-29；pkg 已过白名单）
  PipUninstall(ctx, pkg, breakSystemPackages) (string, error)          // python3 -m pip uninstall -y <pkg> [--break-system-packages]
  ExternallyManagedPython(ctx) bool                         // python3 自报标准库目录（python3 -c sysconfig）下的 EXTERNALLY-MANAGED 标记探测（命令与文件 IO 注入面；PEP 668，D-29）
  NpmListGlobal(ctx) ([]PkgEntry, error)                    // npm ls -g --depth=0 --json（退出码非 0 但输出可解析时容忍+note）
  NpmUninstallGlobal(ctx, pkg) (string, error)              // npm uninstall -g <pkg>（安装复用既有 NpmInstallGlobal：--no-audit --no-fund --registry 镜像）
  BunListGlobal(ctx) ([]PkgEntry, error)                    // bun pm ls -g 文本解析（无稳定 JSON，格式随版本漂移——解析失败空清单+note 不虚构，待对齐-9）
  BunInstallGlobal(ctx, pkg) (string, error)                // bun add -g <pkg>（重装即升级语义）
  BunUninstallGlobal(ctx, pkg) (string, error)              // bun remove -g <pkg>
  PnpmListGlobal(ctx) ([]PkgEntry, error)                   // pnpm list -g --depth=0 --json
  PnpmInstallGlobal(ctx, pkg) (string, error)               // pnpm add -g <pkg>（重装即升级语义）
  PnpmUninstallGlobal(ctx, pkg) (string, error)             // pnpm remove -g <pkg>
  ProbeManagerVersion(ctx, bin) (version string, available bool)  // LookPath+--version（npm/bun/pnpm 检出与版本；缺席=false 非错误，D-27）
  InstallOnlyUpgrade(ctx, family, pkgName, timeout) (string, error)  // apt-get install --only-upgrade（三保险沿 D-05）/ dnf·yum update -y <pkg>（distro 通道包升级，先 RefreshIndex）
  // ---- v1.9 用户裁决增补（D-31/D-32；HTTP 客户端与环境变量组装均走注入面，零实况依赖）----
  PipListVersions(ctx, pkg) ([]string, error)                // python3 -m pip index versions <pkg>（解析「包名 (x)」与 Available versions 行；超时 PKG_VERSION_QUERY_TIMEOUT；源里没有该包与源不可达同为非 0 退出，err 原样上抛）
  NpmRegistryVersions(ctx, pkg) (NpmRegistryVersions, error) // GET {tools.npm_registry}/{pkg} 包元数据（scoped 包 / 转 %2f；404=ErrPackageNotFound）；NpmRegistryVersions{Versions []string（升序）, Latest string}；npm/bun/pnpm 三通道共用
  PipInstallVersion(ctx, pkg, version, breakSystemPackages) (string, error)   // python3 -m pip install <pkg>==<version> [--break-system-packages]
  NpmInstallGlobalVersion(ctx, pkg, version) (string, error)                  // npm install -g <pkg>@<version>（其余参数同 NpmInstallGlobal）
  BunInstallGlobalVersion(ctx, pkg, version) (string, error)                  // bun add -g <pkg>@<version>
  PnpmInstallGlobalVersion(ctx, pkg, version) (string, error)                 // pnpm add -g <pkg>@<version>（环境注入同 PnpmGlobalEnv）
  PnpmGlobalEnv(ctx) ([]string, error)                       // pnpm 全局命令的环境变量注入（PNPM_HOME + PATH 前置其 bin 子目录；HOME 与 PNPM_HOME 都取不到=错误如实）

  // ---- v1.11 PHP 多版本并存（D-33~D-35；R-08 参数数组；只读探测沿 QUERY_TIMEOUT=30s，变更沿统一 run 通道 OpTimeout=600s；os-release 判定 / 文件写入 / HTTP 下载均走注入面）----
  ListPhpVersions(ctx, family) ([]PhpVersionFact, error)     // 已装 PHP-FPM 版本集合：apt dpkg-query -W 'php[0-9]*.[0-9]*-fpm'（带 ${Status} 只留已装两态，版本取包名 X.Y 段）/ rpm -q --qf '%{VERSION}' php-fpm（主次版本）；PhpVersionFact{Version string; PackageVersion string}
  ListPhpVersionPackages(ctx, family, phpVersion) ([]string, error)  // 该版本全部已装包名 php{X.Y}-*（apt dpkg-query 同形态 / rpm 无版本段包名时仅返回 php-fpm；卸载显式枚举用，包名逐个过 D-29 distro 白名单）
  EnsureSuryRepo(ctx) (summary string, changed bool, err error)     // sury 源代配（D-34，D-06 同构）：写 SURY_LIST_PATH + HTTPS 下载公钥落 SURY_KEYRING_PATH（PGP armored 头校验）；已存在且内容一致 changed=false；矩阵外组合 / 下载失败 = err 如实零写入

  // ---- v1.12 包管理增强与配置历史回看（D-37~D-39；R-08 参数数组；HTTP 客户端 / 命令 / 文件 IO 均走注入面）----
  ListPeclPackages(ctx, phpVersion) ([]PkgVersion, error)     // pecl list（按 PHP 版本绑定的通道清单）
  PeclListVersions(ctx, pkgName) ([]string, error)            // PECL REST 元数据（PECL_SOURCE_URL，HTTP 客户端注入；联网=R-09 用户主动例外）
  PeclInstall(ctx, phpVersion, pkg, version) (outputTail string, err error)   // pecl install <pkg>[-<ver>] + 解析 .so + 写版本级启用 ini（PECL_ENABLE_INI_TEMPLATE）
  PeclUpgrade(ctx, phpVersion, pkg) (outputTail string, err error)           // pecl upgrade <pkg>（按需重写 ini）
  PeclUninstall(ctx, phpVersion, pkg) (outputTail string, err error)         // 先移除两个启用 ini 再 pecl uninstall <pkg>
  PackageUpgradeCheck(ctx, envType, manager, phpVersion) ([]PkgUpdateItem, error)  // 五通道检测编排（D-37；distro 只读本机索引，pip/npm/pnpm/bun/pecl 联网）
  PackageDependencyTree(ctx, envType, manager, phpVersion, pkgName, maxDepth, maxNodes) (TreeNode, bool truncated, string note, error)  // D-39（上限 PKG_TREE_MAX_DEPTH=10 / PKG_TREE_MAX_NODES=500）
  ExportPackageRows(ctx, envType, manager, phpVersion) ([]PkgRow, error)     // 包清单导出数据源（复用清单查询，不联网）
  PeclPrerequisiteCheck(ctx, phpVersion) (ok bool, reason string) 与 EnsurePeclPrereqs(ctx, phpVersion) (outputTail string, err error)  // 构建工具链 cc/make 与 pecl 工具检查（缺失 → ENV_016 build_tools_missing / pecl_tool_missing，不创建任务）；php-pear / phpX.Y-dev 补装经既有 distro Install（补装执行失败 → 任务 failed）
}
PhpVersionUsageGateway（v1.11，进程内 OHS 消费契约——D-35；site-mgmt Service 提供，main 装配适配器注入 env-mgmt；测试注入替身）{ VersionInUse(ctx, phpVersion string) (inUse bool, sites []string, err error) }  // 事实源 = nginx 配置 fastcgi_pass 实况（含面板自有配置块）；err 非 nil = 读取失败（调用方保守按在用拒绝）
PhpVersionSource（v1.11，进程内 OHS 提供契约——环境实况读契约扩展；接口定义在消费方 site-mgmt，api-site-mgmt.md v3.5 D-30 / 5.1；env-mgmt Service 提供实现，main 装配注入 site-mgmt）{ InstalledPhpVersions(ctx) (PhpVersionFacts, error) }  // PhpVersionFacts{Versions []string（升序）, Default string, MultiVersionSupported bool}；Default = 已装最高版本（仅面板预选值）；错配/读取失败 ↔ err 非 nil（调用方 site-mgmt 映射 SITE_025 data.reason=version_source_unavailable，不虚构已装版本）；实现方断言：env-mgmt Service 方法签名满足 site-mgmt 定义的 PhpVersionSource 接口（编译期断言锁定）
PanelUsageGateway（v1.9 用户裁决增补，进程内 OHS 消费契约——D-30；app-mgmt Service / db-tools Service 提供，main 装配适配器注入 env-mgmt；测试注入替身）{ HasNodeProjects(ctx) (bool, error); ToolDeployed(ctx, toolType) (bool, error) }
SysdGateway（复用 service-mgmt 适配器，D-09）{ UnitState(unit) / Start / Stop / Restart / Enable / Disable / ListUnits }
约束：全部命令字面量参数数组（R-08）；超时 PKG_OP_TIMEOUT（清单类只读 PKG_LIST_TIMEOUT）；TaskWorker 组合 EnsureVendorRepo→RefreshIndex→Install/Remove 完成命令链（D-04/D-05/D-06 v1.1 次序）；**包任务 worker 链不含代配/引导/PM2 随装步骤（D-28）**；单元名一律规范全名（⚠️A8/D-13）；**v1.11：PHP 版本安装链 = [EnsureSuryRepo（仅轨道内非发行版自带版本，D-34）] → RefreshIndex → Install(php{X.Y}-fpm)；PHP 版本卸载链 = 执行前三重守卫复查 → ListPhpVersionPackages → Remove 逐包显式枚举、不 autoremove（D-35）**；**v1.12：pecl 任务链 = [EnsurePeclPrereqs 补装 php-pear / php{X.Y}-dev，输出环 [pecl] 注记；补装失败 → 任务 failed] → PeclInstall / PeclUpgrade / PeclUninstall（php-fpm 不自动重启）；批量任务 = 单任务 package_names 数组逐包串行 [pkg] 注记（D-38）**
```

### 4.2 环境条目（域内对象-实体，目录+实况投影链路）

#### 4.2.1 领域模型

**表结构组合**：无表（零环境台账 D2 判定——包管理器数据库与 systemd 为事实源，实况每次请求实时探测 D-01；目录条目为编译期常量 D-02）。

**Node 目录条目（v1.3，⚠️A16/A17，prd FR-08；与 service/envmgmt Catalog EnvNode 项同值）**：

| 项 | 值 | 说明 |
|----|-----|------|
| env_type / displayName | node / Node.js | 十值目录第八项（v1.3 +node） |
| description | Node.js 运行时（LTS 22.x 轨道，npm 随包供给） | 运行时型环境 |
| 版本轨道 | NODE_LTS_TRACK=22（Node.js LTS 22.x） | 编译期钉死（⚠️A16）；升级=轨道内仓库最新版（D-05），多版本切换 OUT |
| 包名（三系同） | apt/dnf/yum 均 nodejs（单候选） | NodeSource 仓库包；**npm 随 nodejs 包供给不单独安装**（FR-08①） |
| 仓库代配 | 三系均需（needsVendorRepo=true×3） | NodeSource 官方源（D-06 v1.3 清单；apt nodesource.list / rpm nodesource-nodejs.repo） |
| systemd 单元映射 | 空（运行时型无服务单元，⚠️A17） | env/list 不发起单元查询：unitName=""、serviceRunning/serviceEnabled=null 如实；**ServiceOp 对 node 前置拒绝 ENV_006（非 systemd 服务，不发起 systemd 调用）**；前端服务操作入口对 Node 不渲染（PageSpec） |
| 版本查询 | `node --version` 参数数组（R-08，FR-08②） | 去 v 前缀呈现；二进制缺席 version=null 不虚构（已装判定仍归包数据库 nodejs） |
| 安装后引导 | 无（不在 BOOTSTRAP_ENV_TYPES） | 运行时型装完即用（⚠️A17）；db-tools 经 EnvStatus OHS 消费其已装态/版本（api-db-tools D-18） |

**Python 目录条目（v1.4，⚠️A18，prd FR-09；与 service/envmgmt Catalog EnvPython 项同值）**：

| 项 | 值 | 说明 |
|----|-----|------|
| env_type / displayName | python / Python | 十值目录第九项（v1.4 +python） |
| description | Python 运行时（发行版仓库包，含 venv/pip 支撑） | 运行时型环境 |
| 版本轨道 | 系统 python3 单版本（版本随发行版仓库） | 多版本 OUT（⚠️A11；沿 PHP 多版本二期先例） |
| 包名（候选数组） | apt：python3 → python3-venv → python3-pip（三包候选，Debian 系 venv 支撑需 python3-venv 单独包）；dnf/yum：python3（单候选，venv/pip 自含） | ⚠️A7 有序候选数组；候选包名矩阵 D3 终稿（api-app-mgmt 待对齐沿存） |
| 仓库代配 | 三系均不需（needsVendorRepo=false×3） | 发行版仓库源自带（区别于 Node/MongoDB，⚠️A18；无 env_repo_configured 步骤） |
| systemd 单元映射 | 空（运行时型无服务单元，⚠️A17 同构） | env/list 不发起单元查询：unitName=""、serviceRunning/serviceEnabled=null 如实；**ServiceOp 对 python 前置拒绝 ENV_006（非 systemd 服务，不发起 systemd 调用）**；前端服务操作入口对 Python 不渲染（PageSpec） |
| 版本查询 | `python3 --version` 参数数组（R-08，FR-09②） | 去 "Python " 前缀呈现；二进制缺席 version=null 不虚构（已装判定仍归包数据库候选） |
| 能力位探测 | venvSupport=`python3 -m venv --help` 判定 / pipAvailable=pip 可执行判定（FR-09②） | env/list python 条目 venvSupport/pipAvailable 携带（additive 可空，仅 python 条目非 null）；app-mgmt 经 PythonReadiness OHS 消费（5.1） |
| 安装后引导 | 无（不在 BOOTSTRAP_ENV_TYPES） | 运行时型装完即用（⚠️A17 同构）；app-mgmt 经 PythonReadiness OHS 消费其就绪度（api-app-mgmt D-08） |
| **env_type / displayName（v1.13 补登）** | **postgresql / PostgreSQL** | **十值目录第十项（v0.8.0 已发布；迁移 034 扩 CHECK）** |
| **description** | **PostgreSQL 数据库服务器** | **发行版仓库包，不代配第三方源** |
| **包名（按 family）** | **apt：postgresql；dnf / yum：postgresql-server** | **apt 元包即服务端；rpm 系 postgresql 仅为客户端（D-41①）** |
| **systemd 单元映射** | **postgresql.service（三系同）** | **服务状态/启停自启经 SysdGateway** |
| **仓库代配** | **三系均不需** | **发行版仓库源自带** |
| **安装后处理** | **rpm 系（dnf / yum）worker 执行发行版 `postgresql-setup --initdb`（已初始化按成功；失败 → 任务 failed 并说明数据目录未初始化）** | **D-41①；不做安装后配置就绪引导（不在 BOOTSTRAP_ENV_TYPES，不注册 database-mgmt 实例）** |

**投影条目字段清单**（env/list 响应数据源）：见 4.1.4 env/list 响应结构（目录字段+实况字段+在途标记合并条目）。

**配置文件清单（v1.6 补登，编译期目录数据；D-21；与 service/envmgmt envFileDefs 同值）**——每环境可查看/编辑的环境主配置文件；`candidates` 按序探测取第一个存在者，均不存在时 path 取首个候选且 exists=false；`globs` 命中项置于候选之前（apt 系版本化目录定位）：

| 环境（env_type） | fileId | label | 候选路径（candidates） | 通配定位（globs） |
|------|--------|-------|------------------------|-------------------|
| nginx | main | nginx.conf | /etc/nginx/nginx.conf | — |
| apache | main | 主配置 | /etc/apache2/apache2.conf、/etc/httpd/conf/httpd.conf | — |
| docker | daemon | daemon.json | /etc/docker/daemon.json | — |
| mysql | mysqld | mysqld.cnf | /etc/mysql/mysql.conf.d/mysqld.cnf、/etc/mysql/my.cnf、/etc/my.cnf | — |
| redis | redis | redis.conf | /etc/redis/redis.conf、/etc/redis.conf | — |
| php_fpm | phpini | php.ini | /etc/php.ini | /etc/php/*/fpm/php.ini |
| php_fpm | pool | www.conf | /etc/php-fpm.d/www.conf | /etc/php/*/fpm/pool.d/www.conf |
| mongodb | mongod | mongod.conf | /etc/mongod.conf | — |
| node / python | — | — | 无（运行时型环境无主配置文件，⚠️A20） | — |

> **v1.11（PHP 多版本，D-36）**：php_fpm 两行的通配候选在多版本下按请求的 `phpVersion` 定字为 `/etc/php/{X.Y}/fpm/php.ini` 与 `/etc/php/{X.Y}/fpm/pool.d/www.conf`（缺省 = 默认版本）；pool.d 下其它 pool 文件归 site-mgmt pool 管理（api-site-mgmt.md v3.5），本模块只编辑各版本自带的 `www.conf`（pool 名 www 为保留名，site-mgmt 不可编辑 / 删除）。

**常用项清单（v1.6 补登，编译期目录数据；D-22；与 service/envmgmt envSettingDefs 同值）**——`type` 为编译期控件类型（text 文本 / number 数字 / switch 开关）；`options` 仅 switch（[开值, 关值]）；读取=按匹配规则在所属文件中捕获当前值，写回=整行替换（保留缩进）或缺项追加：

| 环境 | key | 显示名 | 提示 | type | fileId | 取值示例 / 开关取值 |
|------|-----|--------|------|------|--------|---------------------|
| nginx | worker_processes | 工作进程数 | auto 或正整数 | text | main | auto / 4 |
| nginx | worker_connections | 单进程连接数 | events 块内 | number | main | 1024 |
| nginx | keepalive_timeout | Keepalive 超时（秒） | — | number | main | 65 |
| nginx | client_max_body_size | 上传大小限制 | 如 64m | text | main | 64m |
| nginx | gzip | Gzip 压缩 | — | switch | main | on / off |
| apache | Timeout | 请求超时（秒） | — | number | main | 300 |
| apache | KeepAlive | KeepAlive | — | switch | main | On / Off |
| apache | MaxKeepAliveRequests | KeepAlive 最大请求数 | — | number | main | 100 |
| apache | KeepAliveTimeout | KeepAlive 超时（秒） | — | number | main | 5 |
| php_fpm | memory_limit | 内存上限 | 如 256M | text | phpini | 256M |
| php_fpm | upload_max_filesize | 上传文件上限 | — | text | phpini | 64M |
| php_fpm | post_max_size | POST 上限 | — | text | phpini | 64M |
| php_fpm | max_execution_time | 最长执行时间（秒） | — | number | phpini | 30 |
| php_fpm | pm.max_children | FPM 最大子进程 | — | number | pool | 10 |
| mysql | port | 端口 | — | number | mysqld | 3306 |
| mysql | max_connections | 最大连接数 | — | number | mysqld | 151 |
| mysql | bind-address | 监听地址 | — | text | mysqld | 127.0.0.1 |
| redis | port | 端口 | — | number | redis | 6379 |
| redis | bind | 监听地址 | — | text | redis | 127.0.0.1 |
| redis | maxmemory | 内存上限 | 如 256mb；填 0 表示不限制（v1.7 修正） | text | redis | 256mb / 0（不限制） |
| redis | timeout | 空闲超时（秒） | — | number | redis | 0 |
| mongodb | port | 端口 | — | number | mongod | 27017 |
| mongodb | bindIp | 监听地址 | — | text | mongod | 127.0.0.1 |

> docker、node、python 无常用项（settings=[]）。清单为编译期数据，扩展走面板版本迭代。**v1.7（用户裁决，原 prd 待对齐-8 之一）**：redis maxmemory 的提示按现有校验修正为「如 256mb；填 0 表示不限制」——v0.6.0 曾写「空表示不限制」但空值被校验拒绝；选「修正提示」而非「允许空值」的理由：Redis 自身以 `maxmemory 0` 表示不限制，`maxmemory` 后不带值在配置文件里是非法写法，「空=不限制」需面板自造一层翻译规则，而取值校验对所有常用项一致（非空、白名单、≤64）；同时约定读取侧对被注释的示例占位行（如默认配置 `# maxmemory <bytes>`，v0.6.0 会显示为 `<bytes>`）按未配置处理（value=""，D-22）。

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-06 | 投影真实性：env/list 恒为当次探测快照，无缓存层（D-01）；generatedAt 标注；探测失败字段为 null（不虚构已装/运行态） | 读取侧保证 |
| I-07 | 零持久化：环境条目不落库，面板重启无环境台账；变更历史经任务台账+审计 | 结构保证（无表） |
| I-08 | 目录常量：十条目与映射表编译期内置（v1.1 六→七；v1.3 七→八 +Node；v1.4 八→九 +Python；v1.13 九→十 +PostgreSQL），运行期只读（⚠️A1/A7）；无用户配置入口。**v1.6 澄清**：环境主配置文件可经本模块编辑（D-21），其对象是文件系统上的环境配置文件而非目录常量；配置文件清单与常用项清单同为编译期内置、无用户配置入口 | 编译期保证 |
| I-10 | 配置保存不写坏文件（v1.6，D-21/D-22）：配置校验失败时文件内容恒还原为保存前状态；常用项取值恒先过白名单再写入；保存动作恒留审计（不含内容与取值）；**v1.7：多文件写回全有或全无——任一文件写入或校验失败，已写入文件全部还原后才返回；生效结果恒经 apply 结构回报，生效失败不改变文件（D-25）** | 保存管线保证（还原 + 白名单 + 审计同请求 + 生效结果回报） |
| I-11 | 新版本检测只读（v1.6 C5，D-24）：检测不刷新包索引、不产生任务、不写审计；`upgradeAvailable=null` 恒不伪装为 false；结论缓存随该环境任务终态失效 | 读取侧结构保证 + 缓存失效钩子 |
| I-12 | 配置文件大小受控（v1.7，D-26）：经本模块读取或写入的环境主配置文件，字节数恒 ≤ CONFIG_FILE_MAX_BYTES——读取前（Stat）与写入前（内容长度）双向判定；请求体上限同源 | 读取侧前置判定 + 写入侧前置判定 + 请求体上限 |

**领域服务**：见 4.1.1（EnvCatalog/EnvProber 为本对象投影编排主体）。

#### 4.2.2 状态模型

面板侧无自有状态机（I-07 零持久化投影）；服务运行/自启状态为 systemd 实况投影（随系统实况实时变化，非面板状态迁移）；已装/未装为包管理器数据库探测结论（prd-env-mgmt.md 第六部分辨析）。

#### 4.2.3 子流程设计

无。

#### 4.2.4 接口设计

环境条目的**数据**无独立写接口（安装/升级/卸载/切换作用于 env_install_task 聚合，服务动作经 ServiceOps 直达 systemd）；**v1.6：环境设置页围绕环境条目新增 6 个接口**——读取经 env/list（全景）与 env/profile（单环境概要）、env/config-file（配置文件内容）、env/versions（版本列表+新版本结论）、env/upgrade-check（全部已装环境新版本结论）；写动作 env/save-config-file 与 env/save-settings 作用于**环境主配置文件**（文件系统事实源，非条目数据，不入库）。接口详情见 4.1.4。

#### 4.2.5 领域事件与集成

无。「仓储契约」：SQLite 侧无（零台账）；本机资源侧网关契约见 4.1.5（EnvPackGateway/SysdGateway）。

### 4.3 env_package_task（聚合根，v1.9 包与扩展任务，D-28）

#### 4.3.1 领域模型

**表结构组合**：env_package_task 单表（5.3；包/扩展清单零台账——包数据库/pip 元数据/npm 全局目录为事实源，D-27 实时查询投影）。

**字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识（taskId） |
| env_type | TEXT | NOT NULL CHECK(in php_fpm,node,python) | 目标环境（**三值收窄**——仅支持包管理的环境子集，R-14 数据库层兜底） |
| manager | TEXT | NOT NULL CHECK(in npm,bun,pnpm,pip,distro,pecl) | package_manager（本次操作解析后的通道，D-27；**v1.12 扩六值 +pecl，迁移 046 表重建，D-38**） |
| action | TEXT | NOT NULL CHECK(in install,upgrade,uninstall) | env_task_action 取值域复用（D-28；install/upgrade 单包、uninstall 单包或批量） |
| package_names | TEXT | NOT NULL DEFAULT '[]' | 目标包名 JSON 数组（单包操作一项；批量卸载多项 ≤PKG_BATCH_UNINSTALL_MAX=20；**v1.12：批量安装/批量升级多项 ≤PACKAGE_BATCH_MAX=20，version 恒为空串，D-38**；已过白名单 D-29） |
| version | TEXT | NOT NULL DEFAULT '' | 目标版本（用户裁决 Q8 增补，D-31）：指定版本安装/切换时记录，未指定为空串；已过 VERSION_PATTERN 白名单 |
| status | TEXT | NOT NULL DEFAULT 'pending' CHECK(in pending,running,succeeded,failed) | env_task_status 取值域复用（四态机同构 D-04） |
| output_tail | TEXT | NOT NULL DEFAULT '' | 命令输出尾部（≤TASK_OUTPUT_TAIL_LINES=200 行；批量卸载逐包 [pkg <名>] 注记；running 追加/终态定格） |
| error | TEXT | NULL | 失败原因（failed 终态；含 timeout/面板重启中断/批量卸载失败包名） |
| requested_by | TEXT | NOT NULL | 发起者用户名（admin） |
| created_at / updated_at | DATETIME | NOT NULL | 发起时间 / 状态更新时间 |
| started_at / finished_at | DATETIME | NULL | 执行开始 / 终态时间 |

（**无 bootstrap 两列**——包任务不触发安装后配置就绪引导/仓库代配/PM2 随装，D-28。）

**不变量**（聚合内）：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-13 | 同环境+同管理器在途唯一：同 env_type+manager 至多一个 pending/running 包任务（不同 manager 可并行——npm 与 bun 全局目录不同） | 创建事务内判定（ENV_011，data.taskId）；SQLite 单写者串行保证原子 |
| I-14 | 与环境级任务双向互斥：创建包任务时同 env_type 在途环境任务 → 拒（ENV_003 taskScope="env"）；创建环境任务时同 env_type 在途包任务（任一 manager）→ 拒（ENV_003 taskScope="package"，I-01 扩展） | 两侧创建事务内跨表判定（D-28；dpkg 全局锁为兜底非唯一防线） |
| I-15 | 终态不可逆 + 创建/发起审计同事务 + 终态/终态审计同事务 + 重启恢复两表扫描（running→failed「面板重启中断」、pending 一并终态化） | 与 I-02/I-03/I-04 同构（D-28） |
| I-16 | 输出尾部上限 ≤200 行；包名与目标版本恒先过白名单再入库入 argv（package_names / version 落库值即已校验值） | 采集侧 + 校验侧保证（D-08/D-29） |

**领域服务**：PackageManagerResolver（环境→管理器集映射 + LookPath 检出 + 默认解析，D-27）、PackageLister（三通道清单编排 + 排除清单过滤 + 解析容错）、PackageTaskWorker（执行链：distro install/upgrade 先 RefreshIndex → 装卸；pip/npm/bun/pnpm 直执行；批量逐包串行 [pkg] 注记；终态+审计，D-28）、PackageNameValidator（逐 manager 白名单 + 版本串白名单，D-29/D-31）、PackageVersionLister（五通道可用版本查询与新旧关系计算，D-31）、PanelDependencyJudge（面板依赖包在用判定——经 PanelUsageGateway，D-30）。

#### 4.3.2 状态模型

复用 env_task_status 四态机定义（D-04 同构：pending → running → succeeded/failed；终态不可逆；重启恢复），承载表为 env_package_task——**非新状态机定义**（prd 第六部分辨析）。

#### 4.3.3 子流程设计

无（任务执行状态机为聚合根本体，与 env_install_task/backup_run 同构判定；批量卸载的逐包串行为 worker 内执行步骤，非独立子流程）。

#### 4.3.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /env/package/list | GET | admin+readonly | 包/扩展清单 + 可用管理器集（D-27；实时查询零台账） |
| /env/package/versions | GET | admin+readonly | 可用版本列表与新旧关系（用户裁决增补，D-31；联网查询、用户打开版本选择时才查） |
| /env/package/install | POST | admin | 安装单包，可指定版本（异步任务，D-28/D-29/D-31；bun/pnpm 代装同走本接口，D-32） |
| /env/package/upgrade | POST | admin | 升级单包到通道最新版（同上；恒到最新——指定版本走 install 的 version，D-31） |
| /env/package/uninstall | POST | admin | 卸载单包或多选批量（逐包串行，同上；强确认与警示归前端 D-30） |
| /env/package-task/list | GET | admin+readonly | 包任务台账（筛选+分页） |
| /env/package-task/detail | GET | admin+readonly | 单包任务详情（输出尾部排障） |
| /env/package/upgrade-check | GET | admin+readonly | 包更新检测（v1.12，D-37；用户主动查询，逐包三态 + 最新版，不缓存） |
| /env/package/tree | GET | admin+readonly | 依赖树（v1.12，D-39；只读，truncated/note 如实降级） |
| /env/package/export | GET | admin | 包清单 CSV 导出（v1.12，D-39；仅 admin，写审计 env_package_exported） |

**接口详情**（写接口隐含 CSRF 与 AUTH_008；隐含前置链：envType ∈ 十值 ENV_002 → envType ∈ {php_fpm, python, node} 否则 ENV_009 → 环境已装 ENV_004 → manager 组合合法 AUTH_012 field=manager〔可省略，默认 php_fpm→distro / python→pip / node→npm〕→ 管理器二进制检出 ENV_009 → distro 通道另检 ENV_001，不再逐条重复）：

- **GET /env/package/list**：query `{envType, manager?, phpVersion?}`。处理：PackageManagerResolver 解析环境候选管理器集并逐一 ProbeManagerVersion（node→npm/bun/pnpm；python→pip；php_fpm→distro〔family 由 D-03 探测结论承载〕、**v1.12 +pecl（仅 Debian/Ubuntu 且所选 PHP 版本已装，否则 ENV_016；pecl 清单为 `pecl list` 按 PHP 版本，D-38）**）→ 按解析出的 manager 执行清单查询（省略 manager 且默认管理器未检出时退到第一个检出的候选管理器——代码对齐订正 2026-12-10，D-27④；D-27 三通道命令；php_fpm 另附 `php -m` loadedExtensions 参考区，php CLI 缺席为 null）。查询失败 → ENV_010 data.reason；bun 解析失败 → packages=[] + note（非错误，D-27③）。响应 data=`{envType, manager, managers:[{manager, available, version: string|null}], packages:[{name, version, warning: string|null}], loadedExtensions: [string]|null, externallyManaged: boolean|null, note: string|null, generatedAt}`（managers 恒下发全候选集含不可用项——前端二级页签只渲染 available 项、不可用项呈现「未检出」说明（bun/pnpm 另给「安装」入口——经 npm 代装，D-32；**代码对齐订正（2026-12-10）：「安装」入口仅在 npm 自身可用时出现**——代装要经 npm，npm 缺席时没有安装通道，改以说明文字呈现〔npm → 重新安装 Node 后可恢复；bun/pnpm → 需先有 npm 才能由面板安装〕）；**packages[].warning=命中编译期面板依赖包清单且面板实际在用时的加重警示文案（在用判定经 PanelUsageGateway，读取失败保守按在用；服务端单点维护，未命中或不在用为 null，D-30——用户裁决 2026-12-09）**；**externallyManaged 仅 python 条目为 true/false、其余环境 null（PEP 668 标记探测结论，安装弹窗提示的数据源，D-29）**——两项为 Gate 1 订正 additive 字段；清单不分页全量下发，量级数十至数百包）。审计：—（查看类）。
- **GET /env/package/versions**（v1.9 用户裁决增补，D-31）：query `{envType, manager?, packageName, phpVersion?}`。校验：前置链同 list + 包名白名单（AUTH_012 field=packageName；**v1.12 manager=pecl 用 PECL_NAME_PATTERN**）。处理：按解析出的 manager 查询可用版本——distro → ListVersions（只读本机索引）与 dpkg / rpm 比较；pip → PipListVersions；npm/bun/pnpm → NpmRegistryVersions（源=tools.npm_registry）；**v1.12 manager=pecl → PeclListVersions（PECL REST 元数据，联网=R-09 用户主动例外；仅 php_fpm，可带 phpVersion?，D-38）**；relation 相对当前已装版本（未装 → 全部 null）。失败/超时 → ENV_013 data.reason。响应 data=`{envType, manager, packageName, current, latest, versions:[{version, relation}], note, generatedAt}`（versions 新→旧、≤PKG_VERSIONS_MAX）。审计：—（查看类；联网查询属用户主动 R-09 例外）。
- **POST /env/package/install**：req `{envType, manager?, packageName, version?}`（**version 可选——用户裁决增补，D-31：指定版本安装/切换；省略=装最新版**）或批量形态 `{envType, manager?, packageNames:[…]}`（**v1.12，D-38：1~PACKAGE_BATCH_MAX=20；不得同时带 packageName；批量禁带 version → AUTH_012 field=version；packageNames 为空或超 20 → AUTH_012 field=packageNames；逐包白名单校验并指明不合法项**）。校验：packageName 匹配 PACKAGE_NAME_PATTERNS[manager]（AUTH_012 field=packageName，D-29；**pecl 用 PECL_NAME_PATTERN，组合前置于 manager=pecl 时仅 php_fpm、Debian/Ubuntu、所选版本已装（ENV_016 reason 区分），构建工具链 cc/make 缺失同步拒绝 ENV_016 build_tools_missing 不创建任务**）；version 给出时须匹配 VERSION_PATTERN（AUTH_012 field=version）；互斥双层（I-13 ENV_011 / I-14 ENV_003 taskScope="env"）。执行：INSERT env_package_task（action 按实况判定：未装=install / 已装且带 version=upgrade〔切换到指定版本，可新可旧〕，package_names=[packageName]，version=目标版本或空串，pending）+ env_package_install_started 审计同事务（I-15）→ PackageTaskWorker 异步：distro → RefreshIndex → Install（apt-get 三保险沿 D-05）；pip → PipInstall（PEP 668 标记存在时 --break-system-packages 并输出环注记「[note] 该系统的 Python 受发行版保护，面板以系统级方式安装」）；npm → NpmInstallGlobal（--registry 镜像沿既有）；bun/pnpm → *InstallGlobal；**带 version 时各通道改走指定版本命令形态（pip <pkg>==<ver> / npm·bun·pnpm <pkg>@<ver> / distro InstallAtVersion，输出环注记 [version] <ver>）**；**v1.12：批量形态单任务（package_names=数组、version=空串、action 统一记 install）逐包串行、输出环 `[pkg <名>]` 注记、任一失败任务 failed（error 写明失败包名）不回滚；manager=pecl 单/批量执行链见 D-38（EnsurePeclPrereqs → PeclInstall，php-fpm 不自动重启）**。响应 data=`{taskId, action}`（action 为实况判定结果 install / upgrade）。审计：env_package_install_started 或 env_package_upgrade_started（已装切换时；change，detail={envType, manager, packageNames, version?}）+ env_package_task_finished（终态）。
- **POST /env/package/upgrade**：req `{envType, manager?, packageName}` 或批量形态 `{envType, manager?, packageNames:[…]}`（**v1.12，D-38：≤20、与 packageName 互斥、批量禁带 version；批量升级前置全部已装——任一未装整体拒绝 ENV_012 data.packageName**）。校验：同 install + **已装前置**（包数据库状态查询未命中 → ENV_012 data.packageName；以包数据库为准、不以显示过滤后的清单为准）。执行：action=upgrade；distro → RefreshIndex → InstallOnlyUpgrade（apt --only-upgrade / dnf·yum update）；pip → PipInstall(upgrade=true)（-U）；npm → NpmInstallGlobal（重装即最新，输出环注记 [upgrade]）；bun/pnpm → *InstallGlobal（重装即升级语义）；**v1.12：manager=pecl → PeclUpgrade（按需重写版本级启用 ini）；批量形态单任务（package_names 数组、version 空串、action 统一记 upgrade）逐包串行、`[pkg <名>]` 注记、任一失败任务 failed 不回滚**。响应 data=`{taskId, action:"upgrade"}`。审计：env_package_upgrade_started + env_package_task_finished。
- **POST /env/package/uninstall**：req `{envType, manager?, packageNames:[…]}`（1~PKG_BATCH_UNINSTALL_MAX=20；单包卸载传单元素数组——接口形态统一；**v1.12 manager=pecl 支持：先移除版本级启用 ini（fpm 与 cli 两个）再 `pecl uninstall <pkg>`，D-38**）。校验：逐个包名白名单（AUTH_012 field=packageName，指明不合法项）；distro 通道基础包名拒绝（AUTH_012 field=packageName，D-27①）；**逐个已装前置——任一未装整体拒绝**（ENV_012 data.packageName=首个未装包，沿常用设置整行拒绝哲学避免部分执行歧义；已装判定以包数据库状态查询为准，不以显示过滤后的清单为准）；互斥双层（同 install）。执行：单任务（action=uninstall，package_names=数组）+ env_package_uninstall_started 审计同事务 → worker **逐包串行**卸载（distro → Remove〔不刷新索引，D-07 同构〕；pip → PipUninstall -y；npm → NpmUninstallGlobal；bun/pnpm → *UninstallGlobal），输出环逐包 `[pkg <名>]` 注记；**任一包失败 → 任务 failed（error 写明失败包名与原因），已成功卸载不回滚如实呈现**（卸载无还原语义）。强确认与面板依赖包加重警示归前端（D-30，服务端不硬阻断——知情决策沿 D-07）。响应 data=`{taskId, action:"uninstall"}`。审计：env_package_uninstall_started（detail 含 packageNames 数组）+ env_package_task_finished（批量一次发起一次终态，不逐包记审计）。
- **GET /env/package-task/list**：query `{envType?, manager?, status?(env_task_status), page?, pageSize?(默认 50)}`。响应 data=`{items:[{id, envType, manager, action, packageNames:[…], version: string|null, status, requestedBy, createdAt, startedAt?, finishedAt?, error?}], total}`（created_at 倒序；**无 bootstrapStatus 字段**——包任务无引导步骤）。审计：—（查看类）。
- **GET /env/package-task/detail**：query `{taskId}`。校验：任务存在（ENV_005 复用——「任务不存在」语义与台账无关）。响应 data=`{…list 项全字段, outputTail}`（含 [pkg]/[note]/[upgrade] 注记行）。审计：—（查看类）。

**跨接口复用规则**：管理器解析统一 PackageManagerResolver（list/install/upgrade/uninstall 共用）；已装校验与清单同一事实源（PackageLister 的包数据库/元数据查询，不经显示过滤）；任务执行统一 PackageTaskWorker；审计统一 AuditService.Record（I-15 同事务）。

**幂等语义**：install 对已装包重复提交=各管理器重装语义（pip 提示 already satisfied、npm 重装、apt 无操作成功），终态一致不拒绝；**带 version 且等于当前版本=各管理器幂等（已满足/无操作），带 version 且不同于当前版本=切换到该版本（任务 action=upgrade，D-31）**；upgrade 未装报 ENV_012（如实）；uninstall 未装报 ENV_012（非静默成功）；重复提交在途被 I-13/I-14 互斥拒绝（ENV_011/ENV_003 如实）。

#### 4.3.5 领域事件与集成

无 MQ、无领域事件。仓储契约见 4.1.5（EnvPackageTaskRepository）；本机资源侧网关契约见 4.1.5（EnvPackGateway v1.9 扩展段）。跨模块依赖仅一处（用户裁决增补）：卸载警示在用判定经进程内读契约 PanelUsageGateway 读取 app-mgmt/db-tools 档案（D-30；不持对方聚合根 ID、无 HTTP 调用）；Go 包依赖方向不变。


### 4.4 env_config_history（聚合根，v1.12 配置历史快照，D-40）

#### 4.4.1 领域模型

**表结构组合**：env_config_history 单表（5.3；迁移 047_env_mgmt_config_history.sql 纯建新表 + 两索引，无表重建、既有表零变更）。配置文件当前内容仍以文件系统为事实源（D-21）；本表只承载每次成功保存后的内容快照（只增记录，创建即定格，无状态流转；裁剪为容量机制而非状态迁移）。

**字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识（historyId） |
| env_type | TEXT | NOT NULL CHECK(in 三值：php_fpm/node/python) | 所属环境（env_type 十值；本表 CHECK 限定支持包管理的三值 php_fpm/node/python） |
| file_id | TEXT | NOT NULL | 内置配置文件标识（4.2.1 配置文件清单） |
| php_version | TEXT | NULL | 多版本 PHP 的版本串（仅 php_fpm 可非空；NULL/空串归一为同一桶） |
| file_path | TEXT | NOT NULL | 该次保存的物理路径（历史留痕用） |
| content | TEXT | NOT NULL | 保存后内容全文（应用层校验 ≤ CONFIG_FILE_MAX_BYTES=1 MiB） |
| size_bytes | INTEGER | NOT NULL | 内容字节数 |
| sha256 | TEXT | NOT NULL | 内容摘要（清单与详情返回） |
| source | TEXT | NOT NULL CHECK(in config_file,settings) | 来源：config_file=配置文件保存 / settings=常用设置保存 |
| saved_by | TEXT | NOT NULL | 保存操作者用户名（admin） |
| saved_at | DATETIME | NOT NULL | 保存时间（清单按 saved_at DESC, id DESC 倒序） |

**不变量**（聚合内）：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-22 | **快照 insert+裁剪同一 DB 事务**（v1.12）：配置文件保存 / 常用设置保存成功时，在每个被写入文件的写入+校验通过后，将保存后内容写入 env_config_history 并与裁剪（保留最近 CONFIG_HISTORY_KEEP=20 份，SQL#22）同一 DB 事务；**快照事务失败捕获后不回滚已落盘文件**，保存响应 `historyRecorded=false`（code 仍 0，失败记日志；不因历史留存失败否定保存结果） | 保存管线后置步骤捕获（D-40） |
| I-24 | **导出与回看权限边界**（v1.12）：package/export 仅 admin（ADR-018 禁只读下载，AUTH_008）；config-history 与 config-file 同权限两角色可看；历史内容与包导内容不写日志、不入审计 detail；historyId 必须属于所查环境+文件（+PHP 版本），否则 ENV_019 | 接口鉴权 + 查询条件校验 |

**领域服务**：ConfigHistoryRecorder（保存管线后置：计算 sha256 → insert 快照 → 同事务裁剪，D-40；失败捕获返回 false）；ConfigHistoryReader（清单元数据 / 单版本内容只读查询，I-24）。

#### 4.4.2 状态模型

无自有状态机：快照创建即定格（只增记录）；裁剪为容量机制（超出 CONFIG_HISTORY_KEEP=20 份删除最旧），不是状态流转（prd-env-mgmt.md 第六部分辨析）。

#### 4.4.3 子流程设计

无（保存管线后置留存步骤，随保存请求同步执行，非独立子流程）。

#### 4.4.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /env/config-history/list | GET | admin+readonly | 配置历史版本清单（元数据，时间倒序最近 20 条；D-40） |
| /env/config-history/content | GET | admin+readonly | 配置历史单版本内容只读（≤1 MB；不匹配 → ENV_019） |

接口详情见增量 v1.12 §B；保存写入侧见 4.1.4 save-config-file / save-settings（响应 +historyRecorded）；SQL 见 5.2 #19~#22；DDL 见 5.3。

#### 4.4.5 领域事件与集成

无 MQ、无领域事件。仓储契约：`EnvConfigHistoryRepository { Insert(tx)(快照), Trim(tx)(envType, fileId, phpVersion, keep)（与 Insert 同一 DB 事务）, ListByFile(envType, fileId, phpVersion, limit=20), GetContent(envType, fileId, phpVersion, historyId) }`；不涉及其他聚合根或跨模块契约（两角色可看，无导出通道）。


## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP 接口）

| 服务（接口） | 消费方 | 契约要点 |
|-------------|--------|---------|
| GET /env/env/list | 前端环境管理页（两角色） | 目录+实况+通道实时投影（D-01/I-06）；在途任务标记（I-01）；**v1.6：列表不含新版本结论——标记经 upgrade-check 异步补充** |
| GET /env/env/profile | 前端环境设置页（两角色） | 单环境概要：条目实况+hasService+配置文件清单（v1.7 +sizeBytes/tooLarge）+常用项（v1.6 补登，D-21/D-26）；**v1.9 用户裁决增补 +packageSupported（非 Linux 隐藏包页签的依据，D-32）**；ENV_002 |
| GET /env/env/config-file | 前端环境设置页（两角色） | 主配置文件全文（v1.6 补登）；大小上限 CONFIG_FILE_MAX_BYTES（v1.7，超限 ENV_007 data.sizeBytes/limitBytes）；ENV_007 |
| POST /env/env/save-config-file | 前端环境设置页（admin） | 保存管线：校验失败还原、通过后生效一次并回报 apply{outcome, action, reason, unit}（v1.6 补登，v1.7 修订 D-25/D-26——生效失败不回滚、code=0）；AUTH_012/ENV_007/008；审计 env_config_updated（含生效结果） |
| POST /env/env/save-settings | 前端环境设置页（admin） | 清单驱动整行替换写回；多文件全有或全无；响应带 apply（v1.6 补登，v1.7 修订 D-22/D-25）；AUTH_012/ENV_007/008；审计 env_config_updated（含生效结果） |
| GET /env/env/versions | 前端环境设置页版本栏（两角色） | 仓库版本列表 + 新版本结论 latest/upgradeAvailable（v1.6 补登 + C5 扩展，D-23/D-24）；ENV_001/002/007 |
| GET /env/env/upgrade-check | 前端环境列表页（两角色） | 全部已装环境新版本结论（v1.6 C5，D-24）；只读、缓存 600s、任务终态失效；不产生任务不写审计 |
| POST /env/env/install（version） | 前端环境设置页版本栏（admin） | 指定版本切换：req +version（v1.6 补登，D-23）；复用任务通道与互斥；AUTH_012/ENV_001/002/003 |
| POST /env/env/install | 前端环境管理页（admin） | 安装/升级幂等（D-05）；异步任务（D-04）；仓库代配（D-06）；ENV_001/002/003 |
| POST /env/env/uninstall | 前端环境管理页（admin） | 保守 remove（D-07）；已装前置 ENV_004；异步任务；强确认归前端 |
| POST /env/env/major-upgrade（v1.13 补登） | 前端环境设置页版本页签「跨大版本升级」（admin；仅 MySQL/MariaDB） | 跨大版本升级（仅升不降；同步校验源中须存在完全一致版本；异步 upgrade 任务；审计 env_major_upgrade_started；D-41②）；ENV_001/002/003/004/007 |
| POST /env/env/uninstall-purge（v1.13 补登） | 前端环境设置页头部「卸载并删除数据」（admin；仅 MySQL/MariaDB） | 卸载并删除数据目录与 /etc 配置（输入环境名强确认；拒绝不安全路径；D-41③）；ENV_001/002/003/004/007；审计 env_purge_uninstall_started |
| GET /env/task/list · GET /env/task/detail | 前端环境管理页（两角色） | 任务台账与输出尾部（D-08）；ADR-018 全可看 |
| POST /env/service/{start,stop,restart,enable,disable} | 前端环境管理页（admin） | SysdGateway 复用（D-09）；目录单元限定（I-08/R-14）；ENV_004/006 |
| GET /env/package/list | 前端环境设置页「包与扩展」页签（两角色；v1.9） | 三通道包清单（含 packages[].warning 警示文案——命中且面板实际在用；python 另含 externallyManaged）+ 可用管理器集 + php -m 参考区（D-27/D-29/D-30）；ENV_002/004/009/010 |
| GET /env/package/versions | 前端环境设置页「包与扩展」页签安装弹窗（两角色可查；v1.9 用户裁决增补） | 五通道可用版本列表 + 新旧关系 + 最新版（联网、用户打开版本选择时才查，D-31）；ENV_002/004/009/013 + AUTH_012 |
| POST /env/package/install | 前端环境设置页「包与扩展」页签（admin；v1.9） | 单包安装异步任务，可带 version 指定版本/切换（D-28/D-29/D-31）；bun/pnpm 代装同走本接口（D-32）；ENV_001/002/003/004/009/011 + AUTH_012 |
| POST /env/package/upgrade | 同上（admin；v1.9） | 单包升级到通道最新版；+已装前置 ENV_012 |
| POST /env/package/uninstall | 同上（admin；v1.9） | 单包/多选批量卸载（逐包串行不回滚）；强确认与面板依赖警示归前端（D-30）；ENV_012 整体拒绝 |
| GET /env/package-task/list · GET /env/package-task/detail | 前端环境设置页/任务 Drawer（两角色；v1.9） | 包任务台账与输出尾部（ADR-018 全可看）；ENV_005 |
| GET /env/package/upgrade-check（v1.12） | 前端「包与扩展」页签「检查更新」（两角色） | 用户主动触发的逐包更新检测（distro 只读本机索引；pecl/pip/npm 系联网=R-09 例外）；不缓存；ENV_001/002/004/009/018 + AUTH_012 |
| GET /env/package/tree（v1.12） | 前端「包与扩展」行内「依赖树」（两角色） | 只读依赖树（limit 深度 10 / 节点 500 / truncated；不可得渠道 note 降级）；ENV_002/004/009/017 + AUTH_012 |
| GET /env/package/export（v1.12） | 前端「包与扩展」工具栏「导出清单」（**仅 admin**） | CSV 流转（Content-Disposition）；写审计 env_package_exported；AUTH_008（readonly）；ENV_002/004/009/010 |
| GET /env/config-history/list · GET /env/config-history/content（v1.12） | 前端环境设置页「配置文件」页签「历史版本」（两角色） | 配置历史快照清单与单版本只读内容（≤1 MB，无恢复导出）；ENV_002/007/019 + AUTH_012 |
| GET /env/php/versions | 前端环境设置页「PHP 版本」页签 / site-mgmt 站点选版本与 pool 管理（两角色；v1.11） | PHP 版本清单零台账投影（面板轨道 ∪ 发行版自带 ∪ 实况检出；已装 / 服务态 / 默认版本 / 是否仍被站点使用 / 在途任务；D-33）；supported=false 时 RHEL 系如实标注二期；通道不可用已装态 null 不报错（查看类） |
| POST /env/php/install | 前端环境设置页「PHP 版本」页签（admin；v1.11） | 并存安装 / 升级指定版本（D-34）：异步任务 env_install_task +target_version；发行版自带走发行版仓库、其他先代配 sury 源；ENV_001/002/003/014 + AUTH_012；审计 env_php_version_install_started（代配时 +env_repo_configured repo=sury） |
| POST /env/php/uninstall | 同上（admin；v1.11） | 卸载指定版本（D-35）：三重守卫硬阻断 ENV_015（在用 / 读取失败 / 最后版本）+ 执行前复查；逐包显式 remove 不 autoremove；ENV_001/002/003/004/015；审计 env_php_version_uninstall_started |
| 环境未装实况（软引导，非 HTTP） | docker-mgmt/database-mgmt/site-mgmt 引导态 | 关联模块 PageSpec 指引链接（无跨模块 API 硬依赖） |
| 中间件 AuthRequired / CsrfGuard / RequirePerm（权限键见 3.3） | （复用） | account-auth 提供（3.1） |
| AuditService.Record | （出站调用） | 操作审计（R-03，I-03 同事务） |
| **db-mgmt BootstrapAfterInstall（v1.2 消费）** | **（出站调用，进程内 OHS）** | **安装后配置就绪：建账户/设密码/注册实例与凭据（D-15/D-16）；BootstrapOutcome 回传引导结果；契约见 api-database-mgmt.md §5.1** |
| **app-mgmt HasNodeProjects / db-tools ToolDeployed（v1.9 用户裁决增补，消费）** | **（出站调用，进程内 OHS 读契约）** | **卸载警示在用判定的数据源（PanelUsageGateway，D-30）：是否存在 Node 项目 / 数据库工具是否已部署；读取失败保守按在用；提供方登记 api-app-mgmt.md §5.1 / api-db-tools.md §5.1** |
| **site-mgmt PhpVersionUsage（v1.11，消费）** | **（出站调用，进程内 OHS 读契约）** | **PHP 版本卸载在用守卫的数据源（D-35）：该版本是否仍被在管站点引用 + 站点清单（VersionInUse）；发起时与任务执行前各调用一次；读取失败保守拒绝卸载；提供方登记 api-site-mgmt.md §5.1** |
| **env-mgmt PhpVersionSource（v1.11，提供）** | **（入站调用，进程内 OHS 读契约：site-mgmt 消费）** | **环境实况读契约 PHP 版本清单：`InstalledPhpVersions(ctx)` → `{versions []string（升序）, default string, multiVersionSupported bool}`（以 site-mgmt 侧定义为准，api-site-mgmt.md v3.5 D-30 / 5.1）；读取失败 err → 调用方映射 SITE_025 data.reason=version_source_unavailable；env-mgmt Service 提供实现（编译期断言满足），main 装配注入 site-mgmt** |

本模块对外提供的 OHS 服务契约（进程内读契约，非 HTTP）：**环境实况读契约**——db-tools 消费 PHP-FPM/Node/nginx 依赖就绪度（v1.3，api-db-tools D-18）+ **app-mgmt 消费 Python 就绪度 PythonReadiness（v1.4：Installed/Version/VenvSupport/PipAvailable，api-app-mgmt D-08 消费方定义；能力位探测经 EnvPackGateway ProbeVenvSupport/ProbePipAvailable）** + **app-mgmt 消费 Node 就绪度 NodeReadiness（v1.5：NodeAvailable/NpmAvailable/Pm2Available/NodeVersion，api-app-mgmt v1.2 D-20 消费方定义；探测经 BinaryVersion + ProbeNpmAvailable + ProbePm2Available，不执行 pm2 命令）**；**v1.2 起消费 db-mgmt BootstrapAfterInstall OHS（单向硬依赖，安装后配置就绪）**；**v1.9：包管理对 app-mgmt（PM2 就绪度）与 db-tools（mongo-express/phpMyAdmin 依赖检测）的影响面为软警示被消费方向——卸载警示命中编译期清单且面板实际在用时加重（D-30）；在用判定经两条进程内读契约（用户裁决增补：env-mgmt 消费 app-mgmt HasNodeProjects / db-tools ToolDeployed），卸载后由各模块既有探测如实呈现缺位**；**v1.11：环境实况读契约向 site-mgmt 提供 PHP 版本清单（`PhpVersionSource.InstalledPhpVersions(ctx) → {versions []string（升序）, default string, multiVersionSupported bool}`，已装版本集合 / 默认版本 / 是否支持并存——api-site-mgmt.md v3.5 消费：站点选版本与 pool 归属版本校验；读取失败 err → 调用方映射 SITE_025 data.reason=version_source_unavailable；env-mgmt Service 提供实现、编译期断言满足，main 装配注入）；PHP 版本卸载守卫消费 site-mgmt PhpVersionUsageGateway.VersionInUse 读契约（D-35，提供方登记 api-site-mgmt.md §5.1）；环境条目 php_fpm 的已装判定扩展为「元包已装 ∪ 任一版本化 fpm 包已装」（D-33 ⑥，既有消费方 db-tools 依赖就绪度同样受益）。接口数口径注记（Gate 1 订正 I-01）：既有已落码未登记路由 2 条（POST /env/env/major-upgrade、POST /env/env/uninstall-purge，归 B5 文档同步）不在本表；实际已注册路由 28 条（既有 25 + B2 新增 3），本文档接口数口径 23→26 不计未登记 2 条，不改变接口语义**。

### 5.2 SQL 清单

| # | SQL | 场景 |
|---|-----|------|
| 1 | INSERT INTO env_install_task(env_type, target_version, action, status, requested_by, created_at, updated_at) VALUES(...) | 任务创建（pending，同事务发起审计，D-04/I-03；**v1.11 +target_version**——PHP 版本任务写 "X.Y"，环境级任务 NULL） |
| 2 | SELECT * FROM env_install_task WHERE env_type=? AND status IN ('pending','running') | 互斥判定（I-01，创建事务内） |
| 3 | SELECT * FROM env_install_task WHERE id=? | 任务详情 |
| 4 | SELECT * FROM env_install_task WHERE [env_type=?] [AND status=?] ORDER BY created_at DESC LIMIT ? OFFSET ? | 任务列表（筛选+分页） |
| 5 | UPDATE env_install_task SET status='running', started_at=?, updated_at=? WHERE id=? | 执行开始（worker） |
| 6 | UPDATE env_install_task SET output_tail=?, updated_at=? WHERE id=? | 输出尾部追加/定格（D-08） |
| 7 | UPDATE env_install_task SET status=?, error=?, bootstrap_status=?, bootstrap_note=?, finished_at=?, updated_at=? WHERE id=? | 终态回写（v1.2 +bootstrap_status/note 同事务定格，I-03/I-09；无引导步骤时 bootstrap 两列 NULL） |
| 8 | UPDATE env_install_task SET status='failed', error='面板重启中断', finished_at=?, updated_at=? WHERE status IN ('running','pending') | 重启恢复（I-04，启动扫描；v1.9 Gate 1 订正 W-11：worker 重启后不续跑 pending，遗留 pending 会永久占住该环境互斥——条件由仅 running 扩为 running+pending，与 I-04「pending 一并终态化」对齐；v0.6.x 实况 FailRunningAll 只处理 running，代码阶段修正） |
| 9 | SELECT DISTINCT env_type, id FROM env_install_task WHERE status IN ('pending','running') | 环境列表在途标记（I-01 查询） |
| 10 | INSERT INTO env_package_task(env_type, manager, action, package_names, version, status, requested_by, created_at, updated_at) VALUES(...) | 包任务创建（pending，同事务发起审计；v1.9，D-28/I-15） |
| 11 | SELECT * FROM env_package_task WHERE env_type=? AND manager=? AND status IN ('pending','running') | 包级互斥判定（I-13，创建事务内；v1.9） |
| 12 | SELECT * FROM env_package_task WHERE env_type=? AND status IN ('pending','running') LIMIT 1 | 环境级任务创建的反向互斥判定（I-14/I-01 扩展——SQL #2 同事务内追加本查询；v1.9） |
| 13 | SELECT * FROM env_package_task WHERE id=? | 包任务详情（v1.9） |
| 14 | SELECT * FROM env_package_task WHERE [env_type=?] [AND manager=?] [AND status=?] ORDER BY created_at DESC LIMIT ? OFFSET ? | 包任务列表（筛选+分页；v1.9） |
| 15 | UPDATE env_package_task SET status='running', started_at=?, updated_at=? WHERE id=? | 执行开始（worker；v1.9） |
| 16 | UPDATE env_package_task SET output_tail=?, updated_at=? WHERE id=? | 输出尾部追加/定格（批量逐包 [pkg] 注记；v1.9） |
| 17 | UPDATE env_package_task SET status=?, error=?, finished_at=?, updated_at=? WHERE id=? | 终态回写（+终态审计同事务；v1.9） |
| 18 | UPDATE env_package_task SET status='failed', error='面板重启中断', finished_at=?, updated_at=? WHERE status IN ('running','pending') | 重启恢复（I-15，启动扫描第二表；v1.9；running 与遗留 pending 一并终态化，同 SQL #8） |
| 19 | INSERT INTO env_config_history(env_type, file_id, php_version, file_path, content, size_bytes, sha256, source, saved_by, saved_at) VALUES(...) | 配置历史快照留存（v1.12，D-40；保存成功后由保存管线写入：快照 insert+裁剪同一 DB 事务；快照事务失败捕获后不回滚已落盘文件，响应 historyRecorded=false；内容 ≤ CONFIG_FILE_MAX_BYTES） |
| 20 | SELECT id, saved_at, saved_by, source, size_bytes, sha256 FROM env_config_history WHERE env_type=? AND file_id=? AND COALESCE(php_version,'')=COALESCE(?,'') ORDER BY saved_at DESC, id DESC | 配置历史清单（v1.12；元数据，不含 content） |
| 21 | SELECT content, size_bytes, saved_by, saved_at, source FROM env_config_history WHERE id=? AND env_type=? AND file_id=? AND COALESCE(php_version,'')=COALESCE(?,'') | 配置历史单版本内容（v1.12；不匹配 → ENV_019） |
| 22 | DELETE FROM env_config_history WHERE id IN (SELECT id FROM env_config_history WHERE env_type=? AND file_id=? AND COALESCE(php_version,'')=COALESCE(?,'') ORDER BY saved_at DESC, id DESC LIMIT -1 OFFSET ?) | 保留最近 CONFIG_HISTORY_KEEP=20 份裁剪最旧（v1.12，D-40；与快照写入同事务） |

### 5.3 DDL

```sql
CREATE TABLE IF NOT EXISTS env_install_task (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  env_type     TEXT    NOT NULL CHECK (env_type IN ('nginx','apache','docker','mysql','redis','php_fpm','mongodb','node','python','postgresql')),
  action       TEXT    NOT NULL CHECK (action IN ('install','upgrade','uninstall')),
  status       TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','failed')),
  output_tail  TEXT    NOT NULL DEFAULT '',           -- 命令输出尾部（D-08，≤200 行定格）
  error        TEXT,                                   -- 失败原因（failed；timeout/面板重启中断等）
  requested_by TEXT    NOT NULL,                       -- 发起者用户名（admin）
  created_at   DATETIME NOT NULL,
  updated_at   DATETIME NOT NULL,
  started_at   DATETIME,
  finished_at  DATETIME,
  bootstrap_status TEXT CHECK (bootstrap_status IN ('succeeded','failed','skipped')),  -- v1.2 引导结果（NULL=无引导步骤，D-18）
  bootstrap_note   TEXT                                -- v1.2 引导摘要/原因（不含密码）
  target_version   TEXT CHECK (target_version IS NULL OR env_type = 'php_fpm')  -- v1.11 目标 PHP 版本（如 '8.3'；NULL=环境级操作；仅 php_fpm 可非空；迁移 040 ADD COLUMN）
);
CREATE INDEX IF NOT EXISTS idx_env_task_env_status ON env_install_task(env_type, status);
CREATE INDEX IF NOT EXISTS idx_env_task_created ON env_install_task(created_at);

-- v1.9 包与扩展任务台账（D-28；四态机同构复用 env_task_status/env_task_action 取值域）
CREATE TABLE IF NOT EXISTS env_package_task (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  env_type      TEXT    NOT NULL CHECK (env_type IN ('php_fpm','node','python')),   -- 支持包管理的环境子集（R-14 数据库层兜底）
  manager       TEXT    NOT NULL CHECK (manager IN ('npm','bun','pnpm','pip','distro','pecl')),  -- package_manager（D-27；v1.12 扩六值 +pecl，迁移 046 表重建，D-38）
  action        TEXT    NOT NULL CHECK (action IN ('install','upgrade','uninstall')),      -- env_task_action 取值域复用
  package_names TEXT    NOT NULL DEFAULT '[]',     -- 目标包名 JSON 数组（单包一项；批量卸载多项 ≤20；已过白名单 D-29）
  version       TEXT    NOT NULL DEFAULT '',     -- 目标版本（用户裁决 Q8 增补：指定版本安装/切换；空串=未指定；已过 VERSION_PATTERN）
  status        TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','failed')),  -- env_task_status 取值域复用
  output_tail   TEXT    NOT NULL DEFAULT '',       -- 命令输出尾部（≤200 行；批量逐包 [pkg] 注记）
  error         TEXT,                               -- 失败原因（timeout/面板重启中断/批量失败包名等）
  requested_by  TEXT    NOT NULL,
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL,
  started_at    DATETIME,
  finished_at   DATETIME
  -- 无 bootstrap 两列：包任务不触发安装后引导/仓库代配/PM2 随装（D-28）
);
CREATE INDEX IF NOT EXISTS idx_env_pkg_task_env_mgr_status ON env_package_task(env_type, manager, status);
CREATE INDEX IF NOT EXISTS idx_env_pkg_task_created ON env_package_task(created_at);

-- v1.12 配置历史快照（D-40；迁移 047 纯建新表 + 两索引，无种子行；内容 ≤ CONFIG_FILE_MAX_BYTES=1 MiB 应用层校验）
CREATE TABLE IF NOT EXISTS env_config_history (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  env_type    TEXT    NOT NULL CHECK (env_type IN ('nginx','apache','docker','mysql','redis','php_fpm','mongodb','node','python','postgresql')),
  file_id     TEXT    NOT NULL,
  php_version TEXT,
  file_path   TEXT    NOT NULL,
  content     TEXT    NOT NULL,
  size_bytes  INTEGER NOT NULL,
  sha256      TEXT    NOT NULL,
  source      TEXT    NOT NULL CHECK (source IN ('config_file','settings')),
  saved_by    TEXT    NOT NULL,
  saved_at    DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_env_cfg_hist_file ON env_config_history(env_type, file_id, php_version, saved_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_env_cfg_hist_created ON env_config_history(saved_at);
```

> 迁移：008_env_mgmt.sql（初建，env_type 六值）；v1.1 env_type CHECK 扩七值（+mongodb）经 **010_env_mgmt_mongodb.sql**（009 已被 site-mgmt DNS-01 占用）——SQLite CHECK 约束不可 ALTER，迁移内表重建（CREATE 新表（七值 CHECK）→ INSERT SELECT 全量拷贝 → DROP 旧表 → RENAME → 重建两索引；AUTOINCREMENT 序列经 sqlite_sequence 保持，无既有行丢失）。**v1.2 +bootstrap_status/bootstrap_note 经 012_env_bootstrap.sql（011 已被 database-mgmt MongoDB 占用）——新增可空列用 ALTER TABLE ADD COLUMN（SQLite 支持带 CHECK 的可空列追加，无需表重建）：`ALTER TABLE env_install_task ADD COLUMN bootstrap_status TEXT CHECK(...)` + `ADD COLUMN bootstrap_note TEXT`；既有行两列 NULL（无引导步骤），无数据丢失。** **v1.3 env_type CHECK 扩八值（+node）经 014_env_mgmt_node.sql（013 已被 db-tools 两表占用）——沿 010 先例表重建（CREATE 新表〔八值 CHECK〕→ INSERT SELECT 全量拷贝〔含 012 bootstrap_status/bootstrap_note 两列〕→ DROP 旧表 → RENAME → 重建两索引；AUTOINCREMENT 序列随显式 id 拷贝保持，既有台账零丢失）。** **v1.4 env_type CHECK 扩九值（+python）经 016_env_mgmt_python.sql（015 已被 app-mgmt 两表占用）——沿 010/014 先例表重建（CREATE 新表〔九值 CHECK〕→ INSERT SELECT 全量拷贝〔含 012 引导两列〕→ DROP 旧表 → RENAME → 重建两索引；既有台账零丢失）。** **v1.9 env_package_task 新表经 027_env_package_task.sql（迁移号接力：021~026 已用——021 cron-backup / 022 app-mgmt / 023 site-mgmt / 024 留空不复用〔firewall v1.30 既有口径〕/ 025 db-tools / 026 file-manager；纯建新表+两索引，无表重建、既有表零变更——env_install_task 不动，双层互斥为查询编排非 schema 变更，D-28）。** **v1.11 env_install_task +target_version 经 040_env_mgmt_php_version.sql（迁移号接力：036~039 已被 v0.8.1 B1 占用；040~043 为 v0.8.1 B2 预分配段，041~043 归 app-mgmt）——`ALTER TABLE env_install_task ADD COLUMN target_version TEXT CHECK (target_version IS NULL OR env_type = 'php_fpm');`（ADD COLUMN 型无表重建，沿 012 先例〔SQLite 支持带 CHECK 的可空列追加〕）；既有行全部 NULL（环境级任务），零数据丢失；升级测试要求：带既有任务行的库升级后列存在、全 NULL、环境级任务创建与查询不受影响、非 php_fpm 行写非空值被 CHECK 拒绝。** **v1.12 env_package_task.manager CHECK 扩六值（+pecl）经 046_env_mgmt_package_pecl.sql（迁移号接力：044~045 由 v0.8.1 B3 file-manager 占用；046~048 为 v0.8.1 B4 预分配段，047 归本模块配置历史、048 归 account-auth）——沿 010/014/016/018 先例表重建（CREATE 新表〔manager CHECK 六值 npm/bun/pnpm/pip/distro/pecl〕→ INSERT SELECT 全量拷贝〔含 version 列〕→ 带 sqlite_sequence 高水位迁移（沿 018 先例：先 MAX 旧序号并入新表再 DROP/RENAME）→ DROP 旧表 → RENAME → 重建两索引；既有台账零丢失）；v1.12 配置历史新表经 047_env_mgmt_config_history.sql（纯建新表 + 两索引，无表重建、既有表零变更）。**

**v0.8.0 迁移补登（v1.13，B5 文档同步）**——`034_env_mgmt_postgresql.sql`（v0.8.0 已落码）：在事务内重建 `env_install_task`，将 `env_type` CHECK 扩为十值 `IN ('nginx','apache','docker','mysql','redis','php_fpm','mongodb','node','python','postgresql')`，保留 bootstrap 两列与 `sqlite_sequence` 序号不乱发；既有任务逐行保留。**现行 DDL 的 env_type CHECK 以迁移 034（十值）为准**，上方 DDL 块已同步十值（迁移 034 实际早于 040；迁移 047 env_config_history.env_type CHECK 亦已扩为十值 +postgresql，与改后迁移 047 一致，v0.8.1 B5 Gate 1 W-04 订正）。

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.13 | 2026-12-21 | interface_added×2（文档口径补登）+ enum_value_added + table_changed（补登迁移 034）+ rule_added | **B5 文档同步（D0 §1.2）：v0.8.0 已发布能力补登**（保留全部既有设计）——①**env_type 十值 +postgresql**（迁移 034；目录第十条 PostgreSQL；ENV_002 / 4.2.1 / 5.3 同步）；②**POST /env/env/major-upgrade**（MySQL/MariaDB 跨大版本升级；同步前置校验、仅升不降、源中须存在完全一致版本；审计 env_major_upgrade_started）；③**POST /env/env/uninstall-purge**（MySQL/MariaDB 卸载并删除数据目录与 /etc 配置；输入环境名强确认；拒绝不安全 datadir；审计 env_purge_uninstall_started）；文档口径接口 31→33（GET 17 / POST 16）；D-41；4.1.4 详情、5.1、5.3；3.3 补登录权限键 env.view / env.manage；**待复核**：两个新审计码已登记 api-account-auth.md §3.4 字典（前端 AUDIT_ACTION_TEXT 已同步）；D1 三文档已加 B5 同步标注（PostgreSQL / 跨大版本 / 卸载清理）；零新错误码（校验统一 ENV_007 data.reason，沿代码 refuse() 现况）；D-41 编号接力 D-40 | 1.1 / 1.2 / 1.3（D-41）/ 3.3 / 3.4 / 4.1.4 / 4.2.1 / 5.1 / 5.3 / 6.1 |
| v1.13（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | rule_changed（文档口径订正） | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：①**W-04**——当前态「九值 / 九条目 / 九环境」机械刷新为十值口径（D-01 / D-02 / D-27 / D-37 / D-40 / I-08 / 4.1.1 字段约束 / 4.1.4 env/list·upgrade-check / 4.2.1 / 4.3.4 接口详情 / 增量 v1.12 节；历史变更行保留原文）；5.3 DDL 与迁移 047 副本（5.3 块及增量 v1.12 E 节）`env_config_history.env_type` CHECK 扩为十值（+`postgresql`），与改后迁移 047 一致，env_install_task CHECK 同步十值；②**I-04**——4.4.1 env_package_task 字段表 `env_type` 约束改「CHECK(in 三值：php_fpm/node/python)」（与 5.3 DDL 与迁移 046 一致）；③**W-08**——现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；④**W-07**——输入指针改 prd-env-mgmt.md v1.12 / domain-model.md v1.37 / 代码实况至 048；⑤**W-02**——env_major_upgrade_started / env_purge_uninstall_started 已登记 api-account-auth.md §3.4 字典（前端 AUDIT_ACTION_TEXT 已同步）；零接口 / 零错误码 / 零枚举变更 | 1.3 / 1.5 / 3.1 / 3.2 / 3.4 / 4.1.1 / 4.1.4 / 4.2.1 / 4.3.4 / 4.4.1 / 5.1 / 5.3 / 增量 v1.12 / 头部 |
| v1.13（Gate 2 订正，不升版本） | 2026-12-21 | rule_changed（文档标注订正） | **Gate 2 订正（05-reports/gate2-v081-2026-12-20.md，用户裁定 2026-12-21）**：W-09——4.1.1 env_install_task 字段清单 env_type 约束的版本标注由 v1.4 订正为 v1.13（CHECK(in 十值，v1.13)；十值为 v1.13 +postgresql 扩；同行说明「v1.13 +postgresql」与迁移 034 表重建 CHECK 一致）；接口 / 错误码 / 枚举 / DDL 语义零变更 | 4.1.1 / 6.1 |
| v1.12 | 2026-12-21 | interface_added×5 + interface_changed（additive）+ enum_value_added + table_added / table_changed + rule_added×4 | v0.8.1 B4 环境管理增强增量轮（prd-env-mgmt.md v1.11 FR-14 扩充 / FR-16；d0-clarification-v081-2026-12-20.md §1.1 第 9 项；⚠️A25 原设计默认待用户复核——用户 2026-12-21 已确认〔ADR-042，原条目文字保留〕）：①interface_added×5——GET /env/package/upgrade-check（包更新检测，用户主动查询，逐包三态+最新版，不缓存）、GET /env/package/tree（依赖树，两角色）、GET /env/package/export（包清单 CSV，仅 admin，审计 env_package_exported）、GET /env/config-history/list 与 /env/config-history/content（配置历史回看，两角色）；接口 26→31（GET 12→17 / POST 14 不变）；②interface_changed（additive）——package/install 与 package/upgrade 请求 +packageNames[]（批量 ≤20，与 packageName 互斥、批量禁带 version；一次任务逐包串行）；package/* 支持 manager=pecl（php_fpm 允许集 {distro, pecl}）；save-config-file / save-settings 响应 +historyRecorded（快照失败不阻断保存）；③enum_value_added——package_manager +pecl（六值）；env_package_task.manager CHECK 扩值（迁移 046 表重建）；④table_added——env_config_history（迁移 047 纯建表 + 两索引）；⑤错误码 +ENV_016~019（PECL_UNAVAILABLE / PACKAGE_TREE_FAILED / PACKAGE_UPDATE_CHECK_FAILED / CONFIG_HISTORY_NOT_FOUND；本模块 15→19）；AUTH_012 登记批量/pecl/树/历史字段级校验；⑥审计 +env_package_exported（批量与 pecl 复用 env_package_* 四动作码）；⑦rule_added D-37（包更新检测五通道）/ D-38（批量安装升级 + pecl 通道）/ D-39（依赖树 + CSV 导出）/ D-40（配置历史快照留存与回看）；⑧常量 +PACKAGE_BATCH_MAX / PECL_NAME_PATTERN / PKG_UPDATE_CHECK_TIMEOUT / PKG_TREE_MAX_DEPTH·NODES / CONFIG_HISTORY_KEEP / PECL_ENABLE_INI_TEMPLATE / PECL_PREREQ_PACKAGES / PECL_SOURCE_URL；⑨EnvPackGateway +9 方法；零新任务动作枚举、零新状态机；关闭 prd 待对齐-11 | 1.2 / 1.3（D-37~D-40）/ 1.4 / 3.1~3.4 / 4.1.4 / 4.3.4 / 5.1~5.3 / 6.3 / 文末增量 v1.12 |
| v1.12（Gate 1 订正，不升版本） | 2026-12-21 | rule_added（W-02/W-04）+ rule_changed（I-01/I-06）+ 设计默认确认 | Gate 1 订正落实（05-reports/gate1-v081-B4-2026-12-20.md，用户裁定 2026-12-21）：**W-02**——正文回填增量 v1.12：1.2 边界翻转（pecl / 批量安装升级 / 依赖树与包清单导出 / 配置历史回看由 OUT 改 IN）、1.3 补 D-37~D-40、1.4 +env_config_history 聚合根与措辞修订、新增 4.4 env_config_history 聚合节、3.1 用户类型标注与路径格式、4.1.4 响应 +historyRecorded、4.1.5 EnvPackGateway +9 方法、4.3.4 package/list·versions·install·upgrade/uninstall 补 packageNames[] 与 manager=pecl、1.5 +PECL 源 R-09 例外、5.3 DDL 六值 CHECK + env_config_history（046/047）；**W-04**——3.4 枚举 package_manager 补 pecl 并改六值口径；**I-01**——I-22 与 SQL#19「同事务」措辞改为「快照 insert+裁剪同一 DB 事务；快照事务失败捕获后不回滚已落盘文件，响应 historyRecorded=false」；**I-06**——头部输入行更新为 prd v1.11 / domain-model v1.36 / 迁移至 045；**设计默认确认**——⚠️A25 与待复核清单状态改为「用户 2026-12-21 已确认」（ADR-042，原条目文字保留）；接口 / 错误码 / 迁移语义零变更 | 1.2 / 1.3（D-37~D-40）/ 1.4 / 1.5 / 3.1 / 3.4 / 4.1.4 / 4.1.5 / 4.3.4 / 4.4 / 5.2 / 5.3 / 头部 / 增量 v1.12 |
| v1.11 | 2026-12-21 | interface_added×3 + interface_changed（additive 可选参数 phpVersion?）+ field_added + rule_added×4 | v0.8.1 B2 PHP 多版本并存增量轮（prd-env-mgmt.md v1.10 FR-15 C-14-07/⚠️A24 设计默认九项；d0-clarification-v081-2026-12-20.md §1.1 第 4 项 / §3；**ADR-038 设计默认、待用户复核→用户 2026-12-21 已确认**）：①**interface_added×3**——GET /env/php/versions（版本清单零台账投影：面板轨道 ∪ 发行版自带 ∪ 实况检出，已装 / 服务态 / 默认版本 / 是否仍被站点使用）/ POST /env/php/install（并存安装 / 升级指定版本，异步任务）/ POST /env/php/uninstall（三重守卫硬阻断 + 执行前复查）；接口 23→26（GET 11→12 / POST 12→14）；②**interface_changed（additive 可选参数 phpVersion?，D-36）**——profile / config-file / save-config-file / save-settings / package/list·versions·install·upgrade·uninstall / service/*（缺省默认版本；未装 → ENV_004 data.phpVersion）；env/list php_fpm 条目 +phpVersions / defaultPhpVersion / multiVersionSupported，profile +phpVersion / phpVersions / defaultPhpVersion / multiVersionSupported，task/list·detail +targetVersion；③**field_added**——env_install_task +target_version（TEXT NULL CHECK 仅 php_fpm 可非空；**迁移 040_env_mgmt_php_version.sql ADD COLUMN 型**）；④**错误码 +ENV_014 PHP_VERSION_UNSUPPORTED / ENV_015 PHP_VERSION_IN_USE**（本模块 13→15），ENV_004 data +phpVersion；AUTH_012 登记 +phpVersion 格式 / 组合 / 带版本段包名三项；⑤**审计 +2 动作码**：env_php_version_install_started / env_php_version_uninstall_started（object_type=env_install_task）；env_repo_configured detail +repo=sury；env_task_finished detail +targetVersion；⑥**rule_added D-33**（版本清单 / 轨道 = PHP_VERSION_TRACKS ∪ PHP_DISTRO_VERSIONS / 默认版本 = 已装最高 / 并存支持判定 / 环境条目 php_fpm 已装判定扩展为元包 ∪ 版本化 fpm 包）、**D-34**（并存安装：发行版自带走发行版仓库、其他先代配 sury 源〔EnsureSuryRepo 幂等、审计 repo=sury、矩阵外零写入〕、已装再装 = 升级、不改 alternatives、源文件保留）、**D-35**（卸载三重守卫：在用硬阻断 ENV_015 in_use / 读取失败 usage_unknown / 最后版本 last_installed；worker 执行前二次复查；逐包显式 remove 不 autoremove、保留 conffile）、**D-36**（按版本寻址既有接口：缺省默认版本、未装 ENV_004、带 phpVersion 的包操作须版本化包名、任务 +targetVersion、包任务零 DDL）；⑦EnvPackGateway 契约 +3 方法（ListPhpVersions / ListPhpVersionPackages / EnsureSuryRepo）+ PhpVersionUsageGateway 进程内读契约（site-mgmt 提供 VersionInUse）；I-01 互斥注记扩展；⑧常量 +PHP_VERSION_TRACKS / PHP_DISTRO_VERSIONS / PHP_VERSION_PATTERN / SURY_LIST_PATH / SURY_KEYRING_PATH / SURY_REPO_URL / SURY_KEY_URL / PHP_FPM_UNIT_TEMPLATE / PHP_FPM_CONFIG_DIR；⑨1.2 边界 +⑪、1.4 +v1.11 段、1.5 +2 行（site-mgmt 双向 / Ondřej Surý 源 R-09 例外）、3.1~3.3、5.1 +3 接口行与 OHS 提供 / 消费登记、5.2 SQL#1；零新枚举取值、零新表、零新配置键；关闭 prd 待对齐-10 | 1.1、1.2、1.3（D-33~D-36）、1.4、1.5、3.1~3.4、4.1.1（字段 / I-01）、4.1.4（指针）、4.1.5、5.1、5.2（SQL#1）、5.3（DDL + 迁移 040）、6.3、文末增量 v1.11 |
| v1.11（Gate 1 订正，不升版本） | 2026-12-21 | rule_added（W-05）+ rule_changed（I-01） | Gate 1 订正落实（05-reports/gate1-v081-B2-2026-12-20.md，用户裁定 2026-12-21）：**W-05**——4.1.5 契约块 / §C / 5.1 表与说明 / §F 跨模块表补 `PhpVersionSource.InstalledPhpVersions(ctx) → {versions []string（升序）, default string, multiVersionSupported bool}`（以 site 侧定义为准）提供方签名、读取失败语义（err → 调用方映射 SITE_025 data.reason=version_source_unavailable）与实现方断言（env-mgmt Service 编译期断言满足 site-mgmt 定义接口）；**I-01**——既有已落码未登记路由 2 条（POST /env/env/major-upgrade、POST /env/env/uninstall-purge，归 B5 文档同步）在 4.1.4 / 5.1 / 增量 A 节注明，接口数口径修正为实际既有 25 条 + B2 新增 3 条 = 28 条（文档 23→26 不计未登记 2 条）；接口语义不变 | 1.2 / 4.1.4 / 4.1.5 / §C / §F / 5.1 / 增量 v1.11 A |
| v1.9 | 2026-12-09 | interface_added×6 + table_added + enum_added + rule_added×4 + field_added（ENV_003 data.taskScope）+ interface_changed（既有 createTask 互斥判定跨表扩展，接口形状不变） | v0.7.1 环境包管理增量轮（prd-env-mgmt.md v1.9 FR-14/⚠️A23；d0-clarification-v071-env-packages-2026-12-09.md Q1~Q9 推荐口径 ⚠️ 待 Gate 1 拍板）：①**interface_added×6**——GET /env/package/list（三通道清单+managers 集+php -m 参考区）、POST /env/package/install·upgrade·uninstall（单包装/升、卸载 1~20 包批量逐包串行不回滚、已装前置 ENV_012）、GET /env/package-task/list·detail；接口 16→22（GET 7→10 / POST 9→12）；②**table_added**——env_package_task（env_type 三值收窄 CHECK / manager 五值 CHECK / package_names JSON / 四态复用 env_task_status 取值域 / 无 bootstrap 列；两索引；**迁移 027_env_package_task.sql 纯建新表**）；③**错误码 +ENV_009 PACKAGE_MANAGER_UNAVAILABLE / ENV_010 PACKAGE_LIST_FAILED / ENV_011 PACKAGE_TASK_IN_FLIGHT / ENV_012 PACKAGE_NOT_INSTALLED**（本模块 8→12）；ENV_003 语义扩展（data +taskScope="env"/"package"，环境级与包级任务同环境双向互斥——既有环境任务 createTask 互斥判定同步跨表扩展，I-01/I-04 修订）；AUTH_012 登记 +packageName/manager/packageNames 字段级；④**审计 +4 动作码**：env_package_install_started / env_package_upgrade_started / env_package_uninstall_started / env_package_task_finished（object_type=env_package_task；批量一次发起一次终态）；⑤**rule_added D-27**（清单通道：php-* 包查询+基础包排除清单+php -m 参考〔toolx.PhpExtensions 同口径 envpack 自持〕/ pip list --format=json 解析容错 / npm ls -g --json 非 0 退出容忍 / pnpm --json / bun 文本解析失败空清单+note / managers LookPath 检出 / 不聚合视图 / 前置校验链）、**D-28**（新台账沿 tool_deploy_task·app_task 独立建表先例；status/action 同域复用取值域零新枚举；双层互斥 I-13/I-14；worker 链不含代配/引导/PM2 随装；重启恢复两表扫描；批量卸载逐包 [pkg] 注记任一失败 failed 不回滚）、**D-29**（包名白名单三正则首字符非 `-`；只允许系统级/全局级；PEP 668 EXTERNALLY-MANAGED 探测→--break-system-packages+如实注记；npm 镜像沿 tools.npm_registry；pip/npm 联网=R-09 用户主动例外）、**D-30**（面板依赖包警示清单 PANEL_DEPENDENCY_PACKAGES 命中加重警示不硬阻断；无跨模块动态检测；PHP 扩展装卸后 php-fpm 不自动重启——界面提示+复用既有重启接口）；⑥**enum_added**：package_manager{npm,bun,pnpm,pip,distro} 入池（环境→允许集编译期映射，R-14）；⑦EnvPackGateway 契约 +16 方法（清单/装卸/探测/InstallOnlyUpgrade；只读 PKG_LIST_TIMEOUT=30s、变更沿 OpTimeout=600s）；仓储契约 +EnvPackageTaskRepository；SQL 清单 +9（#10~18）；⑧常量 +PKG_LIST_TIMEOUT / PKG_BATCH_UNINSTALL_MAX=20 / PACKAGE_NAME_PATTERNS / PANEL_DEPENDENCY_PACKAGES / EXTERNALLY-MANAGED 标记探测；⑨1.4 领域对象总览 +env_package_task 聚合根行、1.5 上下文映射 +3 行（pip·npm 本机命令 / PyPI·registry R-09 例外 / app-mgmt·db-tools 软警示）、3.2 +包管理命令行、5.1 +6 接口行与软警示登记；⑩新增 4.3 节（env_package_task：字段/不变量 I-13~I-16/领域服务/接口详情/幂等语义）。**Gate 1 订正（不升版本，2026-12-09；子代理额度用尽，由主会话独立复核——非独立子代理 Gate）**：W-01 头部「+12 方法」订正为 +16（与契约清单及本行一致）；W-02 包任务台账路径 /env/package/task/* → /env/package-task/*（四段式违反 3.1 三段式约定；admin/readonly PageSpec 与 prd 同步）；W-03 1.5 脚注「单聚合根」订正为两聚合根；W-04 3.2 存储行补 env_package_task；W-05 枚举入池数 4→5；W-06 ENV_009 去掉与 D-27 矛盾的「php CLI 缺席」归码；W-07 D-27① apt 系清单查询带 Status 字段只留已装两态（实机只读核对：dpkg-query 通配查询会把已知未装包名一并返回）+ 只列版本化真实包、元包不单列 + 已装判定以包数据库为准 + 基础包卸载服务端拒绝；W-08 PEP 668 探测由固定 glob 改 python3 自报标准库目录；W-09 清单响应 +externallyManaged（安装弹窗提示数据源）；W-10 面板依赖清单按去版本段扩展名匹配（补 mysql/pecl-zip/npm 自身）+ 警示文案经 packages[].warning 由服务端下发（前端不复制清单）；W-11 SQL #8/#18 重启恢复条件明确为 running 与遗留 pending（代码对齐：FailRunningAll 实况只处理 running，遗留 pending 永久占互斥，代码阶段修正）；W-12 InstallOnlyUpgrade 签名补 timeout；代码对齐订正：ExtraPkgsByFamily apt 系 php-mysqli 在 Ubuntu/Debian 官方源不存在（真实元包 php-mysql），既有随装步骤一直 best-effort 失败，代码阶段订正。**用户裁决增补（不升版本，2026-12-09；Q1~Q11 逐项选择确认，本轮未落码未提交）**：①interface_added GET /env/package/versions（接口 22→23）+ install 请求 +version（指定版本安装/切换，五通道）+ field_added：env_package_task +version 列（迁移 027 内，纯建表不变）、profile +packageSupported；②错误码 +ENV_013 PACKAGE_VERSION_LIST_FAILED（本模块 12→13）；③rule_added **D-31**（包可用版本列表与指定版本安装：distro 复用 ListVersions/InstallAtVersion、pip index versions、npm 系查 npm 源包元数据；relation 新旧关系；联网=用户打开版本选择时才查的 R-09 例外）、**D-32**（bun/pnpm 代装=经 npm 安装复用 install；pnpm 全局命令注入 PNPM_HOME 与 PATH、不执行 pnpm setup；bun 空清单的退出码处理；非 Linux 隐藏页签）；D-30 改述（卸载警示按实际使用情况判断——新增进程内读契约 PanelUsageGateway{HasNodeProjects, ToolDeployed}，app-mgmt/db-tools 提供、main 装配注入）；④常量 +PKG_VERSIONS_MAX=100 / PKG_VERSION_QUERY_TIMEOUT=15s / PNPM_HOME 默认目录；网关契约 +PipListVersions / NpmRegistryVersions / *InstallVersion / PnpmGlobalEnv；D-27 补 bun 空清单与 pnpm JSON 数组形态实测注记。代码对齐订正（不升版本，2026-12-10；Gate 2 用户确认，报告 05-reports/gate2-v071-env-packages-2026-12-10.md）：①D-29 npm 系包名正则首字符类由 [a-z0-9-~] 收窄为 [a-z0-9~]（原写法与「首字符恒非 -」矛盾）；②D-27① 登记「不带版本段即元包」规则的局限；③D-27④ 与 4.3.4 补「清单请求省略 manager 且默认管理器未检出时退到检出的候选管理器」——变更类接口不回退，代装「安装」入口仅在 npm 可用时出现；ENV_009 说明同步 | 1.2、1.3（D-27~D-32）、1.4、1.5、3.1~3.4、4.1.1（I-01/I-04）、4.1.4（指针）、4.1.5、4.3（新）、5.1、5.2（SQL#10~18）、5.3（DDL+迁移 027）、6.3 |
| v1.10 | 2026-12-10 | field_added + rule_changed | fix 轮（用户实测反馈，无 D0；报告 05-reports/fix-env-mgmt-panel-core-2026-12-10.md）：①**field_added**——profile settings[] 每项 +unit（D-22 大小类字段：nginx client_max_body_size=m、php memory_limit/upload_max_filesize/post_max_size=M、redis maxmemory=mb；保存正整数自动补单位、0/-1/异单位原样，前端数字输入+固定 MB 后缀）；②**rule_changed（D-31⑤）**——/env/package/versions versions[] 每项 +prerelease:boolean 且 npm 三通道改稳定版在前、测试版在后（各段内新→旧），前端下拉分两组；零新接口零 DDL 零错误码零枚举；受影响包测试与改动面规则重跑通过 | D-22/D-31/6.1 |
| v1.8 | 2026-11-30 | field_added + rule_changed×4（Gate 1 订正，W-10 additive 字段按修订后 6.3 升 MINOR） | Gate 1 订正（env-mgmt + app-mgmt 报告 WARN 12 / INFO 11；prd-env-mgmt.md v1.8 同步）：①**W-10**：GET /env/env/versions 响应 versions[] 每项 +`relation`（newer / same / older / null，服务端按版本比较给出，additive）——前端切换确认弹层据此写明新旧关系，降级时对数据库类环境额外提示数据格式风险（PRD FR-11 ⑤、BA ⚠️A22 对齐）；D-23 补 relation 计算规则（apt 经 apt-cache compare-versions，rpm 经 rpmdev-vercmp 或 dnf repoquery）；②**W-04**：D-23 / D-24 rpm 系只读命令一律带 `--cacheonly`（dnf `-C`，yum `--cacheonly`），确保不触发联网刷新元数据；元数据过期时标记「缓存可能过期」而不自动刷新——需 RHEL 实机验证；③**W-05**：D-09 补服务操作须检查 JobResult（Succeeded=false → ENV_006 data.reason 取 systemd Reason；超时同码；v0.6.x 实况丢弃 JobResult，代码阶段修正）；④**W-11**：D-25 ③ 补 Docker daemon.json 保存前强确认（自动重启 Docker 会中断运行中容器，除非 live-restore）；⑤**W-09**：6.3 版本规则修订——additive 接口新增升 MINOR，删除或不兼容变更升 MAJOR；⑥**W-12**：5.1 NodeReadiness 消费方编号 D-16→D-20（D-16 实为引导通道）；⑦**W-01**：输入指针 BA/AA/FL v1.5→v1.6；⑧**W-02c**：D-05 理由栏「检测可升级版本并提示二期 OUT」改为「已由 C5 落地（D-24）」；⑨**I-07**：D-26 ⑤ 请求体上限补数值（CONFIG_FILE_MAX_BYTES + 64 KiB）。接口数 16 不变、零新错误码、零枚举变更、零 DDL、零迁移；**代码对齐订正（不升版本，2026-12-01）**：①D-23/D-24 的 `apt-cache compare-versions` 子命令在 apt 3.x 不存在（apt 3.2.1 实测），apt 系版本比较改为 `dpkg --compare-versions`（eq/lt/gt，退出码 0/1）；②rpm 系 relation 比较定稿为优先 rpm 内建 Lua `rpm.vercmp`（-1/0/1）、`rpmdev-vercmp` 回退、都不可用 relation=null（原备选 dnf repoquery 未采用）（tasks.md R7 报告 A-ENV2/A-ENV3）；③D-24 的 `--cacheonly` 缓存过期判据为关键词启发式（A-ENV4，需 RHEL 实机验证）；④D-24 ② note 补「探测不可用」条目级形态、4.1.4 upgrade-check 通道不可用覆盖全部环境条目（A-ENV5）；响应形状、接口数与错误码零变化；错误码表 ENV_001~003 行说明列文案逐字对齐 errcode 现行消息（ENV_001=「包管理器不可用」，c9312a3 口径） | 1.3（D-05/D-09/D-23/D-24/D-25/D-26）、4.1.4（versions 响应）、5.1、6.3、文档头 |
| v1.7 | 2026-11-30 | interface_changed×2 + field_added + rule_changed×2 + rule_added×2 | 用户裁决落实（对 v0.6.0 已发布环境设置页行为的设计补全，代码阶段落；prd-env-mgmt.md v1.8 FR-12/FR-13 修订，原待对齐-7 关闭、待对齐-8 部分关闭）：①interface_changed：POST /env/env/save-config-file 与 POST /env/env/save-settings 响应 +`apply:{outcome, action, reason, unit}`（additive；保存成功恒 code=0，生效失败不另设错误码、不回滚文件）；②field_added：GET /env/env/profile 的 configFiles[] +sizeBytes/tooLarge（additive）；③rule_changed：D-21 保存管线（读取大小前置、生效一次并回报）、D-22 常用设置（示例占位行按未配置读取；多文件全有或全无——任一文件写入或校验失败，已写入文件全部还原；生效只做一次）；常用项清单表 redis maxmemory 提示修正为「如 256mb；填 0 表示不限制」；④rule_added：D-25 配置生效结果回报（前置=无单元或服务未运行不生效且不因保存而启动；nginx 平滑重载失败不再自动回退重启；RestartUnit 须检查 JobResult；生效失败不回滚；apply 取值为编译期结果值非枚举；审计 detail +applyOutcome/applyAction）、D-26 配置文件读取大小上限（CONFIG_FILE_MAX_BYTES=1 MiB：config-file 读取前、profile、save-config-file content 与原文件、save-settings 涉及文件、请求体上限五处判定）；⑤常量 +CONFIG_FILE_MAX_BYTES / CONFIG_APPLY_TIMEOUT / CONFIG_APPLY_REASON_MAX_BYTES；不变量 I-10 修订、+I-12；3.4 ENV_007/ENV_008/AUTH_012 说明扩充（零新错误码）；审计 env_config_updated detail 扩展；接口数不变 16、零新接口、零枚举变更、零 DDL、零迁移 | 1.3（D-21/D-22/D-25/D-26）、3.2、3.4（错误码说明/审计动作/常量/v1.7 说明）、4.1.1（I-10/I-12）、4.1.4（profile·config-file·save-config-file·save-settings）、4.2.1（常用项清单表与注）、5.1 |
| v1.6 | 2026-11-30 | interface_added×6 + interface_changed×2 + rule_added×4 | v0.7 迭代增量轮（d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C5 + §1.6 文档同步包；prd-env-mgmt.md v1.6 FR-10~13）。**A. v0.6.0 已发布能力补登**（按 internal/api/envmgmt/module.go、service/envmgmt/config.go、adapter/envpack/versions.go 取证，此前文档未跟上）：①interface_added：GET /env/env/profile、GET /env/env/config-file、POST /env/env/save-config-file、POST /env/env/save-settings、GET /env/env/versions；②interface_changed：POST /env/env/install 请求 +version（可选，指定版本切换）；③错误码补登 ENV_007 CONFIG_UNAVAILABLE / ENV_008 CONFIG_INVALID（已落码）；AUTH_012 字段级校验复用登记；④审计动作补登 env_config_updated；⑤rule_added D-21（环境设置页与主配置文件编辑：内置清单、保存管线校验失败还原、不落备份文件）、D-22（常用设置清单驱动整行替换、取值白名单）、D-23（仓库版本列表与 InstallAtVersion、动作不扩枚举）；⑥4.2.1 +配置文件清单表与常用项清单表；常量 +SETTING_VALUE_PATTERN / VERSION_PATTERN。**B. C5 新版本提示（新设计待落码）**：⑦interface_added：GET /env/env/upgrade-check；⑧interface_changed：GET /env/env/versions 响应 +latest / upgradeAvailable / note（additive 可空）；⑨rule_added D-24（只读依据本机包索引、三态结论 null≠false、服务端缓存 600s 与并发合并、任务终态失效、只提示不升级）；⑩常量 +UPGRADE_CHECK_CACHE_TTL / UPGRADE_CHECK_TIMEOUT；网关契约 +UpgradeCheck；不变量 +I-10 / I-11。接口数 10→16（GET 3→7 / POST 7→9）；枚举零新增、零 DDL、零迁移；关闭 prd 待对齐-6（检测口径与缓存定稿），待对齐-7/-8 如实登记不扩范围 | 1.1~1.5、3.1~3.4、4.1.1（I-10/I-11）、4.1.4、4.1.5、4.2.1（两表）、4.2.4、5.1 |
| v1.5 | 2026-11-23 | rule_added | 宝塔式重组增量同步轮（ADR-033，prd-env-mgmt v1.5 FR-08 ⑥⑦ ⚠️A19；零 HTTP 接口变更、零 DDL、零枚举变更）：①rule_added D-20 Node 环境随装 PM2（NpmInstallGlobal + Pm2Startup 尽力而为）；②网关接口 +ProbeNpmAvailable / ProbePm2Available / NpmInstallGlobal / Pm2Startup / SetNpmRegistry；③进程内读契约 +NodeReadiness（供 app-mgmt 创建 Node 项目前置校验）；④安装执行链 install/upgrade × node 追加随装两步，uninstall 不变。本行为已于同轮落码，文档在 Gate 2 核对时补登 | 1.3 设计决策表（D-20）、第 3 章网关接口清单、5.1 跨模块契约、第 4 章安装执行链 |
| v1.4 | 2026-11-20 | enum_value_added + field_added + rule_changed×3 + table_changed | Python 环境增量同步轮（app-mgmt D0 Q2 一步到位；prd-env-mgmt v1.4 FR-09 ⚠️A18）：①enum_value_added：env_type +python（九值；ENV_002 取值域九值；4.1.1 字段约束/I-08 目录九条目）；②field_added：env/list 响应 python 条目 +venvSupport/pipAvailable（additive 可空，仅 python 条目非 null——app-mgmt 就绪度消费数据源）；③rule_changed：D-01 九环境探测+Python 版本经 python3 --version+能力位探测/服务态 null、D-02 九值目录+4.2.1 Python 目录条目（发行版仓库包/apt python3·python3-venv·python3-pip 三包候选·rpm python3/单元映射空/能力位探测/无代配）、D-09 运行时型排除 +python（ServiceOp 对 python 前置拒绝 ENV_006）；④table_changed：env_type CHECK 八值→九值（016_env_mgmt_python.sql 表重建沿 010/014 先例，015 已被 app-mgmt 两表占用，含 012 引导两列全量拷贝）；⑤4.1.5 契约 +ProbeVenvSupport/ProbePipAvailable（BinaryVersion 扩 python3）；⑥5.1 OHS 提供方 +app-mgmt PythonReadiness 登记（消费方 api-app-mgmt D-08）；无新接口（S7 Action 数不变 10）；无代配步骤（needsVendorRepo=false×3，无 env_repo_configured） | 1.1、1.3（D-01/D-02/D-09）、3.4（ENV_002/枚举）、4.1.1（字段约束）、4.1.4（env/list）、4.1.5、4.2.1（Python 目录条目/I-08）、5.1、5.3（DDL+迁移 016） |
| v1.3 | 2026-11-19 | enum_value_added + rule_changed×4 + table_changed | Node 环境增量同步轮（db-tools Gate 2 W2 闭环，D0 Q1 一步到位；prd-env-mgmt v1.3 FR-08 ⚠️A16/A17）：①enum_value_added：env_type +node（八值；ENV_002 取值域八值；4.1.1 字段约束/I-08 目录八条目）；②rule_changed：D-01 八环境探测+Node 版本经 node --version/服务态 null、D-02 八值目录+4.2.1 Node 目录条目（Node.js LTS 22.x/NodeSource 三系源/nodejs 包三系同/npm 随包/单元映射空）、D-06 代配清单 +Node 三系（nodesource.list/nodesource-nodejs.repo，nodistro 统一代际，apt 限 debian/ubuntu+amd64/arm64，rpm 限 RHEL 8/9）、D-09 运行时型排除（ServiceOp 对 node 前置拒绝 ENV_006 不发起 systemd 调用）；③table_changed：env_type CHECK 七值→八值（014_env_mgmt_node.sql 表重建沿 010 先例，013 已占用，含 012 引导两列全量拷贝）；④业务常量 +NODE_LTS_TRACK=22；⑤4.1.5 契约 +BinaryVersion（node --version 参数数组 R-08）；⑥env/list Node 特化（unitName=""/serviceRunning/serviceEnabled=null）；无新接口（S7 Action 数不变 10）；db-tools 侧经 EnvStatus OHS 消费（api-db-tools D-18 跨模块待同步项本轮落定）；关闭 prd 待对齐-5（LTS 版本号=22/NodeSource 源落点/CHECK 迁移 014/node 拒绝码 ENV_006/PageSpec v1.4 呈现） | 1.1、1.3（D-01/D-02/D-06/D-09）、3.4（ENV_002/ENV_006/枚举/常量）、4.1.1（字段约束）、4.1.4（env/list·service/*）、4.1.5、4.2.1（Node 目录条目/I-08）、5.3（DDL+迁移 014） |
| v1.2 | 2026-11-17 | rule_added×5 + field_added×2 + enum_added + interface_changed×2 + table_changed | 安装后配置就绪增量轮（d0-clarification-2026-11-17-bootstrap.md，D0 拍板 Q1~Q4）：①rule_added D-15~D-19（触发与归属〔worker 后置步骤+db-mgmt BootstrapAfterInstall OHS 单向消费〕/引导通道与账户〔MySQL socket root auth_socket→dougong@localhost ALL WITH GRANT OPTION、Redis CONFIG SET+REWRITE、MongoDB localhost exception admin root、随机强密码密文零回显〕/幂等保守〔已配置跳过〕/引导失败独立维度〔bootstrap_status/note，任务 status 仍包操作结果〕/服务就绪与超时〔幂等 start+BOOTSTRAP_READY_TIMEOUT=60s 有界重试+全注入化 CI 预防〕）；②field_added：env_install_task +bootstrap_status(CHECK 三值可空)/bootstrap_note（迁移 012 ADD COLUMN，011 已占用）；③enum_added：bootstrap_status{succeeded,failed,skipped} 入池（NULL=无引导步骤非值）；④interface_changed：task/list·task/detail 响应 +bootstrapStatus/bootstrapNote（无新接口，S7 Action 数不变 10）；install 执行链 +引导步骤；⑤table_changed：DDL +两列；⑥业务常量 +env_bootstrap 审计动作 +BOOTSTRAP_READY_TIMEOUT/BOOTSTRAP_PASSWORD_BYTES/BOOTSTRAP_ENV_TYPES；⑦仓储契约 Finish 扩展 +BootstrapGateway OHS 消费契约；⑧I-09 引导结果与终态同事务；1.5/3.2/5.1 +db-mgmt OHS 消费登记；关闭 prd 待对齐-4 | 1.3（D-15~D-19）、1.5、3.4（枚举/常量/审计）、4.1.1（字段/I-09/领域服务）、4.1.4（install·task/list·task/detail）、4.1.5、5.1、5.2（SQL#7）、5.3（DDL+迁移 012） |
| v1.1a | 2026-11-17 | interface_changed（响应字段移除） | env/list 响应移除 relatedModule 字段、目录 description 去「（X 模块的运行环境）」括注（v0.1.3 UI 轮用户拍板：删除 AI 味软引导提示；PageSpec 4.1 卡片行同步） | — |
| v1.1 | 2026-11-17 | enum_value_added + rule_changed×4 + rule_added×2 + table_changed | W1 实机冒烟缺陷修复轮（v0.1.2 实测 3 项）：①enum_value_added：env_type +mongodb（七值；DDL CHECK 同步→迁移 010 表重建；ENV_002 取值域七值；4.1.1 字段约束/I-08 目录七条目）；②rule_changed：D-01 三态如实区分（通道级/条目级/未装，W1 缺陷 2 修复口径）、D-02 映射表多候选包名+单元名规范全名+php-fpm 版本化单元解析、D-05/D-07 多候选编排（安装首选/卸载命中者）、D-06 代配补真（os-release 判定/apt keyring/yum repo 文件/env_repo_configured 审计落地/次序前移至索引刷新前）；③rule_added：D-13 单元名规范全名（EnableUnitFiles 无后缀补全→InvalidArgs，W1 缺陷 1 根因）、D-14 QueryInstalled 未装判定口径（dpkg Status 字段+LC_ALL=C+no-packages-found=未装）；④table_changed：env_install_task env_type CHECK 六值→七值（010_env_mgmt_mongodb.sql 表重建，009 已占用）；⑤业务常量 +4（MONGODB_ORG_TRACK=8.0 ⚠️待主会话终确认/VENDOR_* 路径×3/QUERY_TIMEOUT=30s）；4.1.5 契约 EnsureVendorRepo 签名落定 | 1.3（D-01/D-02/D-06/D-13/D-14）、3.4（枚举/常量/ENV_002）、4.1.1（字段约束）、4.1.4（env/list·install·uninstall）、4.1.5、5.3（DDL+迁移）、4.2 I-08 |
| v1.0 | 2026-11-16 | initial | 首次生成：10 个 HTTP 接口（/env/{env,task,service}/*——GET 3 两角色（env/list、task/list、task/detail）/ POST 7 admin+CSRF（install、uninstall、service/{start,stop,restart,enable,disable}））+ 1 表 DDL（env_install_task：四态任务台账，env_type+status 索引承载互斥查询）+ 2 网关契约（EnvPackGateway 包操作 R-08 参数数组+PKG_OP_TIMEOUT=600s；SysdGateway 复用 service-mgmt 适配层）+ 6 错误码（ENV_001~006 + 复用 AUTH 族）+ 4 枚举引用（本域 D2 定稿入池）+ 10 审计动作常量 + 12 项设计决策（D-01 实时探测/D-02 编译期目录映射/D-03 双系通道/D-04 异步任务互斥+重启恢复/D-05 升级幂等/D-06 仓库代配/D-07 卸载保守/D-08 输出尾部 200 行/D-09 服务操作复用通道/D-10 超时与最小权限/D-11 台账全量保留/D-12 混合模式声明）；关闭 prd-env-mgmt.md 待对齐-1（DDL/上限值定稿：TASK_OUTPUT_TAIL_LINES=200）/待对齐-2（仓库代配落点=编译期模板内置，D-06）；待对齐-3（在途呈现节奏）归 D4；无旧版对比 | — |
| v1.14 | 2026-12-25 | rule_added / event_added（OHS 提供方登记） | migration 跨模块契约登记（B.2-1 / B.2-2，Gate 1 W-05 用户拍板，api-migration.md v1.0 §4.5）：`ExternalEnvRegistry`（RegisterExternalEnv / RemoveExternalEnvRegistration / ListExternalEnvs；`ExternalEnv.Source` = external_bt / standard）与 `StandardPackageGateway`（`InstallStandardEnv` / `CandidateVersion` / `UninstallStandardEnv`；`StandardInstallOptions{SkipPostInstallBootstrap:true}` 不触发 C-14-04 安装后配置就绪引导；超时 600s）；零 HTTP / DDL / 错误码 / 枚举变更；详见增量 v1.14 | 1.5 / 3.2 / 5.1 / 6.1 |
| v1.15 | 2026-12-26 | rule_added（OHS 提供方登记） | server-security 跨模块契约登记（B.5，Gate 1 WARN 自动修复轮，server-security-api.md v1.0 §3.6 B.5）：进程内系统包通道 OHS `SystemPackageGateway`——`DetectSystemChannel()` / `RefreshIndex(ctx)` / `ListUpgradable(ctx)` / `InstallSystemPackages(ctx, names, onOutput)` / `QueryInstalled(ctx, pkgName)`；零 HTTP / DDL / 错误码 / 枚举变更；不做环境台账变更、不新增 env_type；详见增量 v1.15 | 4.1.5 / 5.1 / 6.1 |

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

语义化版本：vMAJOR.MINOR——**v1.8 修订（W-09）**：接口新增（additive，不破坏既有调用）升 MINOR；删除接口或改变既有语义（不兼容）升 MAJOR；字段/枚举/规则微调升 MINOR；本文档随模块迭代在 6.1 追加行。本轮 v1.7→v1.8 为 additive 字段（versions[] +relation），按修订后规则升 MINOR。**v1.8→v1.9 为 additive 接口新增×6 + 新表 + 新枚举（既有 16 接口形状零变化；ENV_003 data.taskScope 为 additive 字段、既有调用不受影响），按 6.3 规则升 MINOR。** **v1.10→v1.11 为 additive 接口新增×3 + additive 可选参数与字段（phpVersion? / targetVersion / phpVersions 等，既有 23 接口形状零变化），按 6.3 规则升 MINOR。**

## 增量 v1.11（2026-12-21）：v0.8.1 B2 PHP 多版本并存供给（C-14-07）

> 依据 prd-env-mgmt.md v1.10 FR-15 / ⚠️A24（设计默认九项）与 d0-clarification-v081-2026-12-20.md §1.1 第 4 项 / §3「PHP 多版本」。本节是权威增量；第 1 / 3 / 4 / 5 / 6 章相关行已同步（标 **v1.11**）。⚠️A24 与 ADR-038 为设计默认，~~**待用户复核**~~ **用户 2026-12-21 已确认**（Gate 1 报告 05-reports/gate1-v081-B2-2026-12-20.md 第七节第 1 项；prd-env-mgmt.md 第九部分待复核清单 6 项已同步）。本增量只供给 PHP 版本本体；站点选版本与 PHP-FPM pool 管理归 site-mgmt（api-site-mgmt.md v3.5）。

### A. 接口清单与权限矩阵（/env/php 3 个新接口）

| 接口 | 方法 | admin | readonly | CSRF | 说明 |
|------|------|-------|----------|------|------|
| /env/php/versions | GET | ✓ | ✓（ADR-018 全可看） | — | PHP 版本清单（零台账投影：面板轨道 ∪ 发行版自带 ∪ 实况检出；D-33） |
| /env/php/install | POST | ✓ | ✗（AUTH_008） | ✓ | 并存安装 / 升级指定版本（异步任务 env_install_task +target_version；D-34） |
| /env/php/uninstall | POST | ✓ | ✗（AUTH_008） | ✓ | 卸载指定版本（三重守卫硬阻断 + 执行前复查；D-35） |

既有接口 additive 变更（形状不变、既有调用零改动）：

| 接口 | additive 参数 / 字段 | 语义 |
|------|---------------------|------|
| GET /env/env/list | php_fpm 条目 +`phpVersions[]` / `defaultPhpVersion` / `multiVersionSupported` | 已装版本升序 / 默认版本 / 是否支持并存（其余九环境条目三字段为 null 或空数组） |
| GET /env/env/profile | query +`phpVersion?`；响应 +`phpVersion` / `phpVersions[{version, installed, default}]` / `defaultPhpVersion` / `multiVersionSupported` | 按版本解析配置文件清单（globs 定字）；其余环境 phpVersion 恒 null |
| GET /env/env/config-file | query +`phpVersion?` | 读取该版本的 php.ini / pool.d/www.conf |
| POST /env/env/save-config-file | body +`phpVersion?` | 保存该版本配置；生效对象为该版本服务单元 |
| POST /env/env/save-settings | body +`phpVersion?` | 同上（常用项按该版本文件） |
| GET /env/package/list · /env/package/versions | query +`phpVersion?` | distro 通道清单 / 版本列表限定为该版本（`php{X.Y}-*`） |
| POST /env/package/install · upgrade · uninstall | body +`phpVersion?` | distro 通道按版本寻址；带 phpVersion 时包名须带同一版本段 |
| POST /env/service/{start,stop,restart,enable,disable} | req +`phpVersion?` | 单元 = `php{X.Y}-fpm.service` |
| GET /env/task/list · /env/task/detail | 响应 +`targetVersion: string\|null` | PHP 版本任务非空；环境级任务 null |

接口总数 23→26（GET 11→12 / POST 12→14）；全部新路径为 `/env/{resource}/{action}` 三段式。**接口数口径注记（Gate 1 订正 I-01，2026-12-21）**：既有已落码未登记路由 2 条（POST /env/env/major-upgrade、POST /env/env/uninstall-purge，归 B5 文档同步）；实际已注册路由 = 既有 25 条（文档口径 23 条 + 未登记 2 条）+ B2 新增 3 条 = 28 条，本文档 23→26 口径不计未登记 2 条，不改变接口语义。

### B. 接口详情

- **GET /env/php/versions**（admin+readonly；查看类不写审计）：无参。处理：①通道与发行版判定（D-03 / D-06 同通道）→ `supported` 与 `supportedReason`；②`ListPhpVersions` 取已装版本集合（探测失败 → 全部 installed=null，不报错——查看类）；③清单 = PHP_VERSION_TRACKS（轨道序）∪ 发行版自带版本（矩阵命中值，轨道内已含则去重）∪ 已装但不在前两者的版本（追加末尾、`inTrack=false`）；④逐版本：installed / inTrack / installable（= supported ∧ inTrack ∧ 未装；`installBlock` ∈ installed / out_of_track / unsupported_distro / unsupported_version / null）/ 服务态（已装才经 SysdGateway UnitState 查 `php{X.Y}-fpm.service`；未装或探测失败 null）/ `isDefault`（已装最高版本）/ `inUseBySites`（已装版本经 `PhpVersionUsageGateway.VersionInUse`；读取失败 null）/ `runningTaskId`（同 env_type 在途任务，全部版本同一值）。响应 data=`{supported, supportedReason: string|null, channel:{family, available}, defaultVersion: string|null, tracks:[...], versions:[{version, installed, inTrack, installable, installBlock, serviceRunning, serviceEnabled, isDefault, inUseBySites, runningTaskId}], generatedAt}`。性能约定：在用判定由 site-mgmt 在一次 nginx 配置扫描内得出全部版本的映射（契约以版本为入参，实现可复用同一次扫描结论）；版本数 ≤ 10 量级，UnitState 逐版本查询可接受。审计：—（查看类）。
- **POST /env/php/install**（admin+CSRF）：req `{phpVersion}`（必填）。校验：phpVersion 匹配 PHP_VERSION_PATTERN（否则 AUTH_012 field=phpVersion）→ 通道可用（ENV_001）→ supported（否则 ENV_014 data.reason=unsupported_distro）→ 版本 ∈ 轨道（轨道外已装 → ENV_014 reason=out_of_track；其余不在轨道 → reason=unsupported_version）→ I-01 互斥（ENV_003，data.taskId / taskScope）。执行：action 按实况判定（未装=install / 已装=upgrade）→ INSERT 任务（env_type=php_fpm, target_version, pending）+ 发起审计 env_php_version_install_started 同事务（I-03）→ worker 异步执行（D-34 ③：[EnsureSuryRepo（仅轨道内非发行版自带版本）→ env_repo_configured repo=sury] → RefreshIndex → Install(php{X.Y}-fpm) → 终态落库 + env_task_finished）。响应 data=`{taskId, phpVersion, action}`。审计：env_php_version_install_started（detail={envType:"php_fpm", phpVersion, taskId, action}）+ env_repo_configured（代配时，detail 含路径与 repo=sury）+ env_task_finished（终态，detail 增 targetVersion）。
- **POST /env/php/uninstall**（admin+CSRF）：req `{phpVersion}`（必填）。校验：phpVersion 格式（AUTH_012）→ 通道（ENV_001）→ 目标版本已装（否则 ENV_004 data={installed:false, phpVersion}）→ I-01 互斥（ENV_003）→ **三重守卫**（D-35 ②）：在用（ENV_015 data={reason:"in_use", phpVersion, sites}）/ 读取失败（ENV_015 data={reason:"usage_unknown", phpVersion}）/ 最后版本（ENV_015 data={reason:"last_installed", phpVersion}）。执行：INSERT 任务（env_type=php_fpm, target_version, action=uninstall, pending）+ 发起审计 env_php_version_uninstall_started 同事务 → worker 执行前二次复查（在用与最后版本守卫各重判一次；不通过 → 任务 failed、error 写明、零变更）→ `ListPhpVersionPackages` → `Remove` 逐包显式移除（不 autoremove；保留 conffile 与数据目录）→ 终态落库 + env_task_finished。响应 data=`{taskId, phpVersion, action:"uninstall"}`。审计：env_php_version_uninstall_started（detail={envType:"php_fpm", phpVersion, taskId}）+ env_task_finished（终态）。强确认归前端（PageSpec）。

### C. 字段、不变量与契约

- **env_install_task +target_version**（TEXT NULL；迁移 040）：NULL=环境级操作；非空仅允许 env_type='php_fpm'（CHECK 兜底）；任务列表 / 详情响应 `targetVersion`。
- **I-01 扩展**：PHP 版本任务同受 env_type 粒度互斥（不按版本并行）。
- **I-17（新增）版本寻址一致性**：target_version 非空 ⟺ env_type='php_fpm' 且该任务为版本级安装 / 升级 / 卸载；版本串在进入命令参数前恒过 PHP_VERSION_PATTERN（R-08）。违反处理：创建事务内校验 + DDL CHECK。
- **I-18（新增）卸载守卫不可绕过**：版本卸载任务在发起时与 worker 执行前两处均执行在用守卫与最后版本守卫；任一不通过零变更（发起时拒绝 / 任务 failed）。违反处理：服务层两处判定 + 输出尾部 `[guard]` 注记留痕。
- **EnvPackGateway +3 方法**：`ListPhpVersions` / `ListPhpVersionPackages` / `EnsureSuryRepo`（4.1.5 代码块 v1.11 段）。
- **PhpVersionUsageGateway**（进程内 OHS 消费契约，消费方 env-mgmt 定义接口、main 装配注入；提供方 site-mgmt Service，登记 api-site-mgmt.md §5.1）：`VersionInUse(ctx, phpVersion string) (inUse bool, sites []string, err error)`——事实源 = nginx 配置 fastcgi_pass 实况（含面板自有配置块）；err 非 nil = 读取失败，调用方保守按在用拒绝。
- **环境实况读契约扩展（提供，PhpVersionSource）**：提供方方法名与签名 `PhpVersionSource.InstalledPhpVersions(ctx) → {versions []string（升序）, default string, multiVersionSupported bool}`（以 site-mgmt 侧定义为准，api-site-mgmt.md v3.5 D-30 / 5.1 登记；Go 实现 `InstalledPhpVersions(ctx) (PhpVersionFacts, error)`，`PhpVersionFacts{Versions []string（升序）, Default string, MultiVersionSupported bool}`，Default = 已装最高版本、仅面板预选值）——供 site-mgmt 站点选版本与 pool 归属版本校验消费；**读取失败语义**：err 非 nil → 调用方 site-mgmt 映射 **SITE_025 data.reason=version_source_unavailable**，不虚构已装版本；**实现方断言**：env-mgmt Service 提供实现（接口定义在消费方 site-mgmt，main 装配注入 site-mgmt），以编译期断言锁定签名满足；环境条目 php_fpm 已装判定扩展为「元包已装 ∪ 任一版本化 fpm 包已装」（D-33 ⑥）。
- **常量**：PHP_VERSION_TRACKS / PHP_DISTRO_VERSIONS / PHP_VERSION_PATTERN / SURY_LIST_PATH / SURY_KEYRING_PATH / SURY_REPO_URL / SURY_KEY_URL / PHP_FPM_UNIT_TEMPLATE / PHP_FPM_CONFIG_DIR（3.4 常量表 v1.11 行）；零新配置键。

### D. 错误码与审计

- 错误码 +2（本模块 13→15）：ENV_014 PHP_VERSION_UNSUPPORTED（data={phpVersion, reason}：unsupported_distro / unsupported_version / out_of_track）、ENV_015 PHP_VERSION_IN_USE（data={phpVersion, reason, sites?}：in_use / usage_unknown / last_installed；硬阻断）。
- 既有码语义扩展：ENV_004 data +phpVersion（按版本寻址传入未安装版本 / 卸载目标未装）；AUTH_012 +三项字段级（phpVersion 格式 / phpVersion 用于非 php_fpm 环境 / 带 phpVersion 的包操作包名不带同一版本段）；ENV_003 / ENV_001 用法不变。
- 审计动作码 +2（登记 api-account-auth.md §3.4 字典，v2.10，199→212 的组成部分）：`env_php_version_install_started`=安装/升级 PHP 版本、`env_php_version_uninstall_started`=卸载 PHP 版本；env_repo_configured detail +repo=sury；env_task_finished detail +targetVersion；均不含敏感值（版本号与任务号为非敏感参数）。

### E. DDL（迁移 040_env_mgmt_php_version.sql）

```sql
-- 040 · env-mgmt PHP 多版本并存（api-env-mgmt.md v1.11 增量 E 节）：环境任务台账增目标版本列。
-- ADD COLUMN 型，无表重建（沿 012 先例：SQLite 支持带 CHECK 的可空列追加）；既有行全部 NULL。
ALTER TABLE env_install_task
  ADD COLUMN target_version TEXT
  CHECK (target_version IS NULL OR env_type = 'php_fpm');
```

升级测试要求：①带既有任务行的库升级后列存在且全为 NULL、环境级任务的创建 / 列表 / 详情不受影响；②向非 php_fpm 行写非空 target_version 被 CHECK 拒绝；③迁移账本语句可登记（`schema_migrations` 版本号 `040_env_mgmt_php_version`），重放幂等性沿既有迁移框架约定。迁移号接力：036~039 已被 v0.8.1 B1 占用；040~043 为 v0.8.1 B2 预分配段（041~043 归 app-mgmt），后续批次自 044 起。

### F. 跨模块 OHS 与装配

| 契约 | 方向 | 方法 / 语义 | 登记位置 |
|------|------|------------|---------|
| 环境实况读契约（进程内，既有） | env-mgmt 提供 → site-mgmt 消费 | +PHP 版本清单（PhpVersionSource）：`InstalledPhpVersions(ctx) → {versions []string（升序）, default string, multiVersionSupported bool}`（以 site-mgmt 侧定义为准；已装版本集合 / 默认版本 / 是否支持并存）；读取失败 err → 调用方映射 SITE_025 data.reason=version_source_unavailable；实现方断言：env-mgmt Service 编译期断言满足（main 装配注入 site-mgmt） | 提供方本文 4.1.5 / 5.1；消费方 api-site-mgmt.md v3.5 D-30 / 5.1 |
| PhpVersionUsageGateway（进程内读契约，新） | env-mgmt 消费 ← site-mgmt 提供 | VersionInUse(ctx, phpVersion) → {inUse, sites, err}；PHP 版本卸载守卫；读取失败保守拒绝 | 消费方本文 4.1.5 / 5.1；提供方 api-site-mgmt.md §5.1 |
| 环境实况读契约（进程内，既有） | env-mgmt 提供 → db-tools 消费 | php_fpm 已装判定扩展（元包 ∪ 版本化 fpm 包）——db-tools PHP-FPM 依赖就绪度自动受益，零契约变更 | 本文 5.1 |
| AuditService.Record | env-mgmt 消费（account-auth 提供） | +2 动作码入字典 | api-account-auth.md §3.4（v2.10） |

main 装配：`envSvc.Options.PhpVersionUsage = siteSvc`（具体构造签名实现定；site-mgmt Service 以编译期断言满足 env-mgmt 定义的 PhpVersionUsageGateway 接口；Go 包依赖方向为单向 site-mgmt → env-mgmt（本轮新增的包依赖，两域此前互不 import，无环））。

### G. 机械自检 M1~M5

- M1：章节结构完整（1.x / 3.x / 4.x / 5.x / 6.x 全在；第 2 章按 1.4 脚注不适用——两聚合根同构无跨聚合流程）。
- M2：接口路径三段式 26/26（`/env/{resource}/{action}`；新增 /env/php/versions·install·uninstall 三段式，零四段）。
- M3：枚举引用有定义——零新枚举入池；env_task_action / env_task_status 取值域由 PHP 版本任务再次承载（承载表不变，池行零变更）；PHP_VERSION_TRACKS / data.reason 为编译期常量不入池。
- M4：无占位符残留（🔒 章节与增量节无 TODO / {按需填写}）；版本号 / 错误码 / 字段名以本文为准。
- M5：变更记录 6.1 含 v1.11 行、6.2 / 6.3 在位；版本头 v1.11。

## 增量 v1.12（2026-12-21）：v0.8.1 B4 环境管理增强（包管理增强与配置历史回看，⚠️A25 原为设计默认待用户复核——用户 2026-12-21 已确认）

> 依据 prd-env-mgmt.md v1.11（FR-14 扩充 ⑩~⑭ / FR-16 新增 / ⚠️A25）与 d0-clarification-v081-2026-12-20.md §1.1 第 9 项 / §3 设计默认。本节是权威增量；第 1 / 3 / 4 / 5 / 6 章相关行已同步（标 v1.12）。**⚠️A25 原为设计默认、待用户复核**（prd-env-mgmt.md 第九部分待复核清单 6 项）——**用户 2026-12-21 已确认**（ADR-042，原条目文字保留）。

### A. 接口清单与权限矩阵（+5 只读接口；既有接口 additive 变更）

| 接口 | 方法 | admin | readonly | CSRF | 说明 |
|------|------|-------|----------|------|------|
| /env/package/upgrade-check | GET | ✓ | ✓（ADR-018 全可看） | — | 包更新检测（用户主动查询；逐包三态 + 最新版 + checkedAt；不缓存不入库；D-37） |
| /env/package/tree | GET | ✓ | ✓（ADR-018 全可看） | — | 依赖树（只读；truncated / note 如实降级；D-39） |
| /env/package/export | GET | ✓ | ✗（**下载类，AUTH_008**） | — | 包清单 CSV 流式下载（写审计 env_package_exported；D-39） |
| /env/config-history/list | GET | ✓ | ✓（ADR-018 全可看） | — | 配置历史版本清单（时间倒序，元数据；D-40） |
| /env/config-history/content | GET | ✓ | ✓（同上） | — | 配置历史单版本内容（只读，≤1 MB；D-40） |

既有接口 additive 变更（形状不变、既有调用零改动）：

| 接口 | additive 参数 / 字段 | 语义 |
|------|---------------------|------|
| POST /env/package/install | body +`packageNames: string[]`（可选，与 `packageName` 二选一） | 批量安装（1~PACKAGE_BATCH_MAX=20；与 version 互斥——批量禁带 version → AUTH_012 field=version；逐包串行、[pkg] 注记、任一失败任务 failed 不回滚）；`manager=pecl` 支持 |
| POST /env/package/upgrade | body +`packageNames: string[]`（可选，与 `packageName` 二选一） | 批量升级（≤20；前置全部已装——任一未装整体拒绝 ENV_012 data.packageName；逐包串行）；`manager=pecl` 支持 |
| GET /env/package/list · /env/package/versions | `manager=pecl`（仅 php_fpm；可带 `phpVersion?`） | pecl 通道清单（`pecl list` 按 PHP 版本）/ 可用版本（PECL 源元数据） |
| POST /env/package/uninstall | `manager=pecl`；packageNames 单/多包 | pecl 卸载（移除版本级启用 ini 后 `pecl uninstall`） |
| POST /env/env/save-config-file · save-settings | 响应 +`historyRecorded: boolean` | 保存成功后快照是否留存（失败不阻断保存、code 仍 0；D-40） |
| GET /env/env/profile | （无变更） | 不返回历史信息（历史由 config-history/list 提供） |

接口总数 26→31（GET 12→17 / POST 14 不变）；全部路径三段式（`/env/{resource}/{action}`；新资源 `config-history` 为连字符复合词）。

### B. 接口详情

- **GET /env/package/upgrade-check**（admin+readonly；查看类；**不写审计**）：query `{envType, manager?, phpVersion?}`。前置同 package/list（envType 十值 ENV_002 → 支持包管理子集 ENV_009 → 已装 ENV_004 → manager 组合合法 AUTH_012 → 管理器二进制检出 ENV_009〔pecl 另：仅 Debian/Ubuntu 且该 PHP 版本已装 ENV_016〕）。处理：按当前已装包清单取逐包 `current`，再按通道判定最新版：
  - **distro**：只读本机包索引（不刷新、不联网）：apt 经 `apt list --upgradable`（或逐包 `apt-cache policy` 复用 D-24 比较）/ dnf·yum `check-update --cacheonly`；与已装版本比较（D-23 比较器）→ `upgradeAvailable ∈ {true,false,null}`；`note` 标注「基于本机包索引」；命令失败/缓存过期 → 对应项 null + note（不冒充已是最新）。
  - **pip**：`python3 -m pip list --outdated --format=json --disable-pip-version-check`（联网，用户主动 R-09 例外；输出解析容错同 D-27）；命令成功则未出现在输出中的已装包视为已是最新（false，latest=current）；命令失败 → ENV_018。
  - **npm / pnpm**：`npm outdated -g --json` / `pnpm outdated -g --json`（退出码非 0 但 stdout 可解析 JSON 时容忍解析；联网）；bun：无稳定 outdated JSON → 逐包经 NpmRegistryVersions（源同 tools.npm_registry）取 latest 比较（单包失败计入 note 不整体失败）。
  - **pecl**：`pecl list-upgrades`（联网；输出解析）→ 逐包 local/remote；失败 → ENV_018。
  - 结果**不缓存、不入库**；不因打开清单自动触发。
  响应 data=`{envType, manager, phpVersion: string|null, checkedAt, indexBased: boolean, items:[{packageName, current, latest: string|null, upgradeAvailable: boolean|null, note: string|null}], note: string|null, generatedAt}`——`upgradeAvailable` true=有新版本 / false=已是最新 / null=无法判断（note 说明原因）；`indexBased=true` 仅 distro 通道。审计：—（查看类；联网=R-09 用户主动例外）。
- **POST /env/package/install / upgrade**（additive：批量）：请求两种形态二选一——单包 `{envType, manager?, packageName, version?}`（既有形态不变）或批量 `{envType, manager?, packageNames:[…]}`（1~20；不得同时带 packageName；**批量禁带 version** → AUTH_012 field=version；packageNames 为空或超 20 → AUTH_012 field=packageNames；逐包白名单校验，指明不合法项）。校验：envType/manager 组合（php_fpm 允许 distro·pecl；pecl 前置：Debian/Ubuntu 且 PHP 版本已装，否则 ENV_016；构建工具链 cc/make 缺失同步拒绝 ENV_016 build_tools_missing）；批量 upgrade 前置全部已装（任一未装整体拒绝 ENV_012 data.packageName）；互斥双层（ENV_011/ENV_003）。执行：单任务（env_package_task.package_names=数组、version=空串；**批量 install 的 action 统一记 install（逐包执行安装/重装语义）；批量 upgrade 统一记 upgrade**）；worker 逐包串行：输出环逐包 `[pkg <名>]` 注记、任一失败任务 failed（error 写明失败包名）、已成功不回滚如实呈现。**pecl 执行链（单/批量）**：前置步骤自动补装构建依赖（`php-pear` 与 `php{X.Y}-dev`，经 distro 通道 Install，输出环 `[pecl]` 注记；失败 → 任务 failed）→ `pecl install <pkg>[-<ver>]`（非交互参数按实现期核对）→ 解析 `.so` 扩展名 → 写版本级启用 ini（`/etc/php/{X.Y}/fpm/conf.d/99-dougong-<pkg>.ini` 与 cli 同名文件，内容 `extension=<ext>.so`）→ 卸载：先移除两个 ini 再 `pecl uninstall <pkg>`；升级：`pecl upgrade <pkg>`（按需重写 ini）；php-fpm 不自动重启（前端提示重启生效）。响应形状不变：`{taskId, action}`。审计同既有（一次发起一次终态，detail 含 manager 与 packageNames/version）。
- **GET /env/package/tree**（admin+readonly；查看类）：query `{envType, manager?, phpVersion?, packageName}`。前置同 package/versions + 已装确认（未装 → ENV_012）。处理：按管理器构建依赖树（上限深度 PKG_TREE_MAX_DEPTH=10 / 节点 PKG_TREE_MAX_NODES=500，超出截断并 `truncated=true`）：
  - npm：`npm ls -g --all --json` 解析该包子树；pnpm：`pnpm list -g --json --depth Infinity` 解析；bun：`bun pm ls -g` 仅顶层，返回根节点 + children 为空 + `note=「bun 不提供完整依赖树，仅显示直接安装的包」`；pip：`pip show <pkg>` 的 Requires 字段递归（以已装清单为界；每节点一次命令，超出节点上限截断）；distro：`apt-cache depends <pkg>` / `rpm -qR <pkg>` 直接依赖一层（`note` 说明仅一层）；pecl：返回根节点 + `note=「PECL 扩展不提供依赖树」`。查询失败/超时 → ENV_017。响应 data=`{envType, manager, phpVersion, root:{name, version, depth, dependencies:[{name, version, depth, dependencies:[…]}]}, truncated: boolean, note: string|null, generatedAt}`。审计：—（查看类）。
- **GET /env/package/export**（**admin 专属**；readonly → AUTH_008）：query `{envType, manager?, phpVersion?}`。处理：复用 package/list 清单查询（不联网，只读本机事实源）；生成 CSV（UTF-8，表头 `envType,manager,packageName,version`，按包名升序；不导出依赖树/警示文案）；响应 200 + `Content-Type: text/csv; charset=utf-8` + `Content-Disposition: attachment; filename="dougong-packages-{envType}-{manager}-{yyyymmdd-HHmmss}.csv"`（下载流不套 JSON 包络，沿 audit-log/export 先例）；失败（清单查询失败/通道不可用）→ 写流前以 JSON 包络返回 ENV_009/ENV_010。审计：`env_package_exported`（change；object_type=env，object_id=envType，detail={envType, manager, count, phpVersion?}；stream 写出前记审计，结果 success/failure）。
- **GET /env/config-history/list**（admin+readonly；查看类）：query `{envType, fileId, phpVersion?}`。前置：envType 十值（ENV_002）；fileId ∈ 该环境内置配置文件清单（否则 ENV_007）；phpVersion 组合校验（非 php_fpm 传 phpVersion → AUTH_012 field=phpVersion）；环境已装（ENV_004）。处理：按「env_type + file_id + php_version（空串归一）」查询最近 20 条元数据（按 saved_at DESC, id DESC）。响应 data=`{envType, fileId, phpVersion: string|null, items:[{id, savedAt, savedBy, source: "config_file"|"settings", sizeBytes, sha256}], total, generatedAt}`——不含 content；两角色同等可看。
- **GET /env/config-history/content**（admin+readonly；查看类）：query `{envType, fileId, phpVersion?, historyId}`（必填 historyId）。校验：同上 + historyId 存在且属于所查环境+文件（+PHP 版本），否则 ENV_019 data={envType, fileId, historyId}。响应 data=`{historyId, savedAt, savedBy, source, sizeBytes, sha256, content}`（content 全文，≤ CONFIG_FILE_MAX_BYTES；不截断不转义）。审计：—（查看类）。

### C. 字段、不变量与契约

- **env_package_task.manager CHECK 扩六值 +pecl**（迁移 046 表重建；字段与语义其余不变；批量安装/升级仍用 package_names 数组，version 单包专用）。
- **env_config_history 表**（迁移 047 纯建表）：id / env_type（CHECK in 十值）/ file_id / php_version（TEXT NULL）/ file_path / content（TEXT NOT NULL，≤1 MB 应用层校验）/ size_bytes / sha256 / source（CHECK in config_file,settings）/ saved_by / saved_at；索引 idx_env_cfg_hist_file(env_type, file_id, php_version, saved_at DESC, id DESC) 与 idx_env_cfg_hist_created(saved_at)。
- **不变量**：
  - I-22（v1.12）**配置历史快照 insert+裁剪同一 DB 事务**：配置文件保存 / 常用设置保存成功时，在每个被写入文件的写入+校验通过后，将保存后内容写入 env_config_history 并与裁剪（保留最近 CONFIG_HISTORY_KEEP=20 份）同一 DB 事务；**快照事务失败捕获后不回滚已落盘文件**——保存响应 `historyRecorded=false`（code 仍 0，失败记日志；不因历史留存失败否定保存结果）。
  - I-23（v1.12）**批量与 pecl 复用既有互斥与终态**：批量安装/升级与 pecl 任务沿用 env_package_task 四态机、同环境+同管理器互斥与环境级双向互斥（I-13/I-14）；批量请求包名数组全部先过白名单（I-16）；pecl 版本串复用 PHP_VERSION_PATTERN、包名过 PECL_NAME_PATTERN，启用 ini 路径由白名单值拼接为字面量路径（R-08）。
  - I-24（v1.12）**导出与回看权限边界**：package/export 仅 admin（ADR-018 禁只读下载）；config-history 与 config-file 同权限两角色可看；历史内容与包导出内容不写日志、不入审计 detail。
- **EnvPackGateway 新增方法（v1.12，R-08 参数数组）**：
  - `ListPeclPackages(ctx, phpVersion) ([]PkgVersion, error)`（`pecl list`，版本绑定）
  - `PeclListVersions(ctx, pkgName) ([]string, error)`（PECL REST 元数据，HTTP 客户端注入）
  - `PeclInstall(ctx, phpVersion, pkg, version) (outputTail string, err error)`（含版本级启用 ini 写入）
  - `PeclUpgrade(ctx, phpVersion, pkg) (outputTail string, err error)`
  - `PeclUninstall(ctx, phpVersion, pkg) (outputTail string, err error)`（含 ini 移除）
  - `PackageUpgradeCheck(ctx, envType, manager, phpVersion) ([]PkgUpdateItem, error)`（五通道检测编排）
  - `PackageDependencyTree(ctx, envType, manager, phpVersion, pkgName, maxDepth, maxNodes) (TreeNode, bool truncated, string note, error)`
  - `ExportPackageRows(ctx, envType, manager, phpVersion) ([]PkgRow, error)`（可复用既有清单查询结果）
  - `PeclPrerequisiteCheck(ctx, phpVersion) (ok bool, reason string)` 与 `EnsurePeclPrereqs(...)`（php-pear / phpX.Y-dev 补装经既有 distro Install）
- **常量**：见 3.4 常量表 v1.12 行。**配置项**：零新增。

### D. 错误码与审计

- 错误码 +4（本模块 15→19）：ENV_016 PECL_UNAVAILABLE / ENV_017 PACKAGE_TREE_FAILED / ENV_018 PACKAGE_UPDATE_CHECK_FAILED / ENV_019 CONFIG_HISTORY_NOT_FOUND（3.4 表已补）。
- AUTH_012 登记：批量 packageNames 为空/超 20 / 与 packageName 同时给出、批量带 version、pecl 包名不合法（field=packageName，PECL_NAME_PATTERN）、pecl 用于非 php_fpm 环境（field=manager）、config-history 的 historyId 缺失/phpVersion 组合非法（field=phpVersion）。
- 审计 +1 动作码：`env_package_exported`（category=change，object_type=env，detail={envType, manager, count, phpVersion?}）；批量与 pecl 复用 env_package_* 四动作码（一次发起一次终态）；登记 api-account-auth.md §3.4 字典（v2.12）。

### E. DDL（迁移 046 / 047）

```sql
-- 046 · env-mgmt 包管理器通道扩 pecl（api-env-mgmt.md v1.12 增量 E 节）：
-- SQLite CHECK 不可 ALTER → 表重建（沿 010/014/016/018 先例：建新表 → 全量拷贝 →
-- 带 sqlite_sequence 高水位迁移 → 弃旧表 → 改名 → 重建两索引；既有台账零丢失）。
CREATE TABLE env_package_task_rebuild (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  env_type      TEXT    NOT NULL CHECK (env_type IN ('php_fpm','node','python')),
  manager       TEXT    NOT NULL CHECK (manager IN ('npm','bun','pnpm','pip','distro','pecl')),
  action        TEXT    NOT NULL CHECK (action IN ('install','upgrade','uninstall')),
  package_names TEXT    NOT NULL DEFAULT '[]',
  version       TEXT    NOT NULL DEFAULT '',
  status        TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','failed')),
  output_tail   TEXT    NOT NULL DEFAULT '',
  error         TEXT,
  requested_by  TEXT    NOT NULL,
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL,
  started_at    DATETIME,
  finished_at   DATETIME
);
INSERT INTO env_package_task_rebuild (id, env_type, manager, action, package_names, version,
  status, output_tail, error, requested_by, created_at, updated_at, started_at, finished_at)
  SELECT id, env_type, manager, action, package_names, version,
         status, output_tail, error, requested_by, created_at, updated_at, started_at, finished_at
  FROM env_package_task;
UPDATE sqlite_sequence
   SET seq = MAX(seq, COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'env_package_task'), 0))
 WHERE name = 'env_package_task_rebuild';
INSERT INTO sqlite_sequence (name, seq)
  SELECT 'env_package_task_rebuild', seq FROM sqlite_sequence
   WHERE name = 'env_package_task' AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'env_package_task_rebuild');
DROP TABLE env_package_task;
ALTER TABLE env_package_task_rebuild RENAME TO env_package_task;
CREATE INDEX IF NOT EXISTS idx_env_pkg_task_env_mgr_status ON env_package_task(env_type, manager, status);
CREATE INDEX IF NOT EXISTS idx_env_pkg_task_created ON env_package_task(created_at);

-- 047 · env-mgmt 配置历史快照（api-env-mgmt.md v1.12 增量 E 节）：纯建新表 + 两索引，无种子行。
CREATE TABLE env_config_history (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  env_type    TEXT    NOT NULL CHECK (env_type IN ('nginx','apache','docker','mysql','redis','php_fpm','mongodb','node','python','postgresql')),
  file_id     TEXT    NOT NULL,
  php_version TEXT,
  file_path   TEXT    NOT NULL,
  content     TEXT    NOT NULL,
  size_bytes  INTEGER NOT NULL,
  sha256      TEXT    NOT NULL,
  source      TEXT    NOT NULL CHECK (source IN ('config_file','settings')),
  saved_by    TEXT    NOT NULL,
  saved_at    DATETIME NOT NULL
);
CREATE INDEX idx_env_cfg_hist_file ON env_config_history(env_type, file_id, php_version, saved_at DESC, id DESC);
CREATE INDEX idx_env_cfg_hist_created ON env_config_history(saved_at);
```

升级测试要求：①046 带既有 env_package_task 行的库升级后台账行数/字段完整保留、sqlite_sequence 高水位不回退、manager 可写 pecl、非法 manager 被 CHECK 拒绝、重放幂等；②047 新表结构与索引存在、既有表零变更、快照写入/裁剪/读取按 I-22 工作；③迁移号接力：044~045 由 B3 file-manager 占用，046~048 为 B4 预分配段（048 归 account-auth）。

### F. 跨模块与权限

- 零新增业务域契约；**PECL 源（pecl.php.net）与 pip/npm 系更新检测联网**属 R-09 用户主动例外（用户点击「检查更新」/安装/查询版本时触发，面板零遥测不变）。
- 权限守卫按 account-auth v2.12 权限目录：本模块接口映射 env.view（全部只读 GET，**package/export 例外：导出映射 env.manage**——下载类写审计，只读用户仅持 env.view 故不可导出）/ env.manage（全部 POST）——内置 admin/readonly 行为与 v1.11 完全一致。
- 面板依赖包警示清单/基础包排除清单不变；pecl 通道扩展不纳入面板依赖包卸载警示（仅 distro 通道按扩展名匹配）。

### G. 机械自检 M1~M5

- M1：章节结构完整（1.x / 3.x / 4.x / 5.x / 6.x 全在；第 2 章按 1.4 脚注不适用——env_config_history 为独立聚合）。
- M2：接口路径三段式 31/31（`/env/{resource}/{action}`；新增 /env/package/{upgrade-check,tree,export}、/env/config-history/{list,content} 均为三段式，零四段）。
- M3：枚举引用有定义——package_manager +pecl 已在 04-business-enum.md 入池；env_type / env_task_action / env_task_status / bootstrap_status 零取值变化；PECL_NAME_PATTERN / 检测项 / history source 取值为编译期常量不入池。
- M4：无占位符残留（🔒 章节与增量节无 TODO / {按需填写}）；版本号 / 错误码 / 字段名以本文为准。
- M5：变更记录 6.1 含 v1.12 行、6.2 / 6.3 在位；版本头 v1.12。

## 增量 v1.14（2026-12-25）：migration 跨模块契约登记（B.2-1 / B.2-2）

> 依据 api-migration.md v1.0（D-07 / D-09 / §4.5 B.2-1 / B.2-2）与 D1 AA 附录B.2；2026-12-25 用户拍板（Gate 1 W-05）本轮同步登记。本节为权威增量（1.5 上下文映射 / 3.2 依赖 / 5.1 对外服务清单的 migration 提供登记以本节为准，正文表格不逐一回填，沿既有增量先例）；**零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举**（env_type 十值不变）。

### A. 外部环境登记 OHS（B.2-1）

- **契约（提供方登记，迁移侧消费）**：`ExternalEnvRegistry { RegisterExternalEnv(ctx, ExternalEnv) error; RemoveExternalEnvRegistration(ctx, envType, installRoot string) error; ListExternalEnvs(ctx) ([]ExternalEnv, error) }`
- `ExternalEnv{EnvType env_type, Engine string, BinaryPath, ConfigRoot, DataDir, ServiceUnit, Version, InitMode string, Source string /* external_bt / standard */}`——`Source` 为环境来源维度：`external_bt`=外部（宝塔装）/ `standard`=标准版（系统包管理器）；环境实况与页面呈现「外部（宝塔装）」并纳入观测与服务运维。
- 语义：`RegisterExternalEnv` 幂等（同 envType + installRoot 已登记则跳过或按规则更新）；不重装、不替换、不强制启停；`RemoveExternalEnvRegistration` 仅撤销本次迁移登记（不删除文件/服务）；`ListExternalEnvs` 供迁移 switch/list 候选与预检读取（只读）。
- 调用点：迁移 apply 阶段① 外部环境登记；switch/apply 成功后切换来源为标准版；switch/rollback 后恢复「外部（宝塔装）」。
- 环境实况接入（additive，零新接口）：`GET /env/env/list` 的 `EnvItem` +`source: string|null`（`external_bt`=外部（宝塔装）/ `standard`=标准版（系统包管理器）/ null=未装或探测不可用）；已登记外部环境按已装呈现（版本取登记值、服务态经登记 `serviceUnit` 探测），并纳入 `EnvStatus` / `ServiceOp` 服务运维；外部登记按 `envType + installRoot` 幂等，落面板数据目录侧车文件（`env-external-registry.json`，0600 原子写，零 DDL / 零迁移）。

### B. 包管理器通道复用与标准版切换协作（B.2-2）

- **契约**：`StandardPackageGateway { InstallStandardEnv(ctx, envType env_type, opts StandardInstallOptions) error; CandidateVersion(ctx, envType env_type) (string, error); UninstallStandardEnv(ctx, envType env_type) error }`；`StandardInstallOptions{SkipPostInstallBootstrap: true}`（等价语义：标准版切换场景不触发 C-14-04 安装后配置就绪引导）；经 apt/dnf 与既有第三方源代配纪律；安装/卸载步骤独立超时 600s（`MIGRATION_SWITCH_INSTALL_TIMEOUT`，api-migration.md §3.4）。
- 语义：`InstallStandardEnv` 仅安装发行版标准版包；配置与凭据登记由迁移切换流程接管（不覆盖现有数据目录与凭据）；成功后经 B.2-1 将环境登记来源切换为 `standard`；失败由迁移 SwitchWorker 自动回滚（包与配置保留、不删业务数据）；不批量自动切换。`CandidateVersion` 只读查询该环境类型可用的标准版候选版本（供迁移 switch/preview 预检填充 `targetVersion` 与可行性；查询失败或空返回错误/空串，由迁移侧如实记 manual，不虚构版本）。`UninstallStandardEnv` 卸载标准版包（仅迁移 switch/rollback 显式 `uninstallStandardPackage=true` 的 `handle_standard` 步骤，或 switch/apply 失败回滚清理未完成 `install_standard` 时调用；不删除业务数据与配置；失败按项如实记录）。

## 增量 v1.15（2026-12-26）：server-security 跨模块契约登记（B.5：系统包通道 OHS `SystemPackageGateway`）

> 依据 server-security-api.md v1.0（§3.6 B.5）与 D1 AA 附录B.2；2026-12-26 Gate 1 WARN 自动修复轮同步登记。本节为权威增量；**零新 HTTP 接口 / 零 DDL / 零迁移 / 零错误码 / 零枚举**；不新增 env_type、不改环境台账。

### A. 进程内 OHS `SystemPackageGateway`（提供方登记，server-security 消费）

- `DetectSystemChannel() SystemChannelInfo`：`{Family string /* apt|dnf|yum */, Available bool, Reason string}`——探测系统包管理器通道可用性；不可用/不支持时 `Available=false` 并附 `Reason`。
- `RefreshIndex(ctx) error`：刷新本机软件源索引（apt-get update / dnf makecache；参数数组 R-08；联网仅由 server-security 管理员显式动作触发，属 R-09 用户主动例外）；失败返回 error。
- `ListUpgradable(ctx) ([]UpgradablePackage, error)`：只读本机软件源索引列出可升级包；`UpgradablePackage{Name, CurrentVersion, CandidateVersion, Source, Origin string, IsSecurity bool, Summary string}`（`IsSecurity` 或原始 `Source`/`Origin` 字段由通道返回；安全更新判定归 server-security）；查询/解析失败返回 error。
- `InstallSystemPackages(ctx, names []string, onOutput func(string)) (SystemInstallResult, error)`：按包名列表安装/升级系统包（apt 非交互 + `--force-confdef --force-confold`；dnf `-y`；参数数组 R-08；包名白名单由调用方校验；执行并回传输出尾部；超时 600s）；`SystemInstallResult{Packages []SystemPackageResult, OutputTail string}`、`SystemPackageResult{Name, CurrentVersion, TargetVersion, Result /* succeeded|failed|skipped */, Error string}`；不自动重启系统或服务；不做环境台账变更。
- `QueryInstalled(ctx, pkgName string) (installed bool, version string, err error)`：查询指定系统包是否已装及版本。
- 语义：进程内调用（非 HTTP、非 MQ），main 装配注入；由既有 envpack / 包管理器通道能力提供（复用既有通道探测、索引刷新、安装升级与查询能力，不新增外部网络行为与配置键）；调用失败如实返回（server-security 映射 SEC_036 / SEC_037 / SEC_038 / 任务 failed SEC_043/044），不虚构成功。

### B. 调用点（server-security）

- `POST /security/fail2ban/install` 通道可用性探测（`QueryInstalled` / 可执行探测）；`GET /security/update/list`（`ListUpgradable`）；`POST /security/update/refresh`（`RefreshIndex` + `ListUpgradable`）；`POST /security/update/install` 与 `fail2ban/install` 创建任务 → task worker 调 `InstallSystemPackages`。

### C. 说明

- 跨模块登记同步：api-account-auth.md v2.14（B.1）、api-panel-core.md v3.10（B.2）、api-firewall.md v1.4（B.3）、api-service-mgmt.md v1.3（B.4）、api-env-mgmt.md v1.15（本节）。
