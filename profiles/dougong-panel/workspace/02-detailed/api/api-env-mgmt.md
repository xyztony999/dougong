# 斗拱面板 环境管理（env-mgmt）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.8 |
| 状态 | 稳定 |
| 最后更新 | 2026-11-30（v1.8 Gate 1 订正（W-10 additive 字段，按 6.3 升 MINOR）：versions[] 每项增 `relation`（newer / same / older，服务端按版本比较给出），前端切换确认弹层据此写明新旧关系，降级时对数据库类环境额外提示数据格式风险；D-23 补 relation 计算规则与 rpm 系 `--cacheonly`（W-04）；D-09 补 JobResult 检查要求（W-05）；D-25 ③ 补 Docker daemon.json 保存前强确认（W-11）；D-26 ⑤ 补请求体上限数值（I-07）；6.3 版本规则修订（W-09）；5.1 NodeReadiness 消费方编号订正（W-12）；输入指针 BA/AA/FL v1.5→v1.6（W-01）；D-05 理由栏过时状态词订正（W-02c）。v1.7 用户裁决落实——对 v0.6.0 已发布环境设置页行为的设计补全〔代码阶段落〕：①保存接口带回生效结果 `apply{outcome, action, reason, unit}`（生效失败不回滚文件，code 仍为 0，不新增错误码；nginx 重载失败不再自动回退重启；服务未运行时不因保存而启动）+D-25；②常用设置多文件写回全有或全无、示例占位行按未配置读取、Redis 内存上限提示修正；③配置文件读取大小上限 CONFIG_FILE_MAX_BYTES=1 MiB +D-26（profile 的 configFiles[] +sizeBytes/tooLarge；保存超限 AUTH_012 field=content）；零新接口、零新错误码、零枚举变更、零 DDL。v1.6 v0.7 迭代增量轮——①补登 v0.6.0 已发布的环境设置页 5 接口〔profile / config-file / save-config-file / save-settings / versions〕与 install 的 version 参数、错误码 ENV_007/ENV_008、审计动作 env_config_updated；②C5 环境新版本提示新增 GET /env/env/upgrade-check 与 versions 响应扩展；零 DDL、零枚举变更、接口 10→16） |
| 输入 | prd-env-mgmt.md v1.8（完备性检查通过：G 5/5、T 适用 6/6、N 4/4；FR-10 新版本检测、FR-11~13 v0.6.0 补登；**v1.8 用户裁决：环境设置页产品局限修 4 处 + 读取大小上限、四类操作二次确认补齐**）、**用户裁决（2026-11-30，原 prd 待对齐-7/-8 的处理结论）**、domain-model.md v1.27、D1 三文档（BA/AA/FL v1.6，⚠️A1~A22）、d0-clarification-v0.7-iteration-2026-11-30.md（C5 + §1.6 文档同步包）、v0.6.0 代码实况（internal/api/envmgmt/module.go、internal/service/envmgmt/config.go、internal/adapter/envpack/versions.go） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3）；认证=HttpOnly Cookie 会话 + CSRF token（R-02，复用 account-auth）；鉴权=RBAC 两角色边界矩阵（ADR-018）；外部命令一律字面量参数数组（R-08） |

## 1. 模块设计概述

### 1.1 业务背景及目标

环境管理是面板的运行环境供给模块（v0.1.2 用户反馈第 4 项，参照宝塔「软件商店」按本项目定位裁剪）：经发行版包管理器（apt / dnf·yum 双系探测择一，⚠️A2）安装、升级、卸载九类运行环境（nginx/Apache/Docker/MySQL/Redis/PHP-FPM/MongoDB/Node.js/Python，⚠️A1——v1.1 扩 MongoDB；v1.3 扩 Node.js ⚠️A16，db-tools D0 Q1 一步到位；v1.4 扩 Python ⚠️A18，app-mgmt D0 Q2），提供已装环境版本/服务状态观测与服务启停自启入口（复用 service-mgmt SysdGateway 通道资产；Node/Python 为运行时型无服务单元 ⚠️A17/A18——服务态 null、服务操作不适用）。安装/卸载为异步任务（四态状态机 ⚠️A3，任务台账落 SQLite），升级=重装幂等（⚠️A4），卸载保守（⚠️A6）。与既有模块四层分界：本模块管软件包层；实例层归 database-mgmt、容器层归 docker-mgmt、通用单元层归 service-mgmt、站点层归 site-mgmt。服务对象：admin 执行全部变更；readonly 查看环境全景与任务状态输出（ADR-018）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 环境全景（目录+实况+通道状态）、安装/升级/卸载（异步任务+官方仓库代配）、任务台账观测、已装环境服务启停自启；**v1.6：环境设置页——环境概要（profile）、环境主配置文件查看/编辑、常用设置、仓库版本列表与指定版本切换、新版本检测与提示（C5）** |
| 本模块不做（接口边界） | ① 源码编译安装/多版本并存切换（PHP 多版本、Python pyenv）/降级路径规划——OUT（**指定版本切换 v1.6 起已纳入，见 ④′**）；② 任务取消——OUT（⚠️A3）；③ purge 与数据清理——二期；④ 自动升级——不做（**v1.6：新版本检测与提示已纳入，仍只提示不自动升级**）；④′ 跨大版本系列升级路径与回滚保障——不做；⑤ 跨模块动态数据计数（容器数/实例数/站点数）——OUT（无跨模块硬调用）；⑥ 站点/实例/容器等运行环境**业务**配置——归 site-mgmt/database-mgmt/docker-mgmt/service-mgmt（**v1.6：环境自身的主配置文件编辑与常用设置已纳入本模块**）；⑦ 日志清理/导出/上传下载/配置历史版本回看——不做；⑧ 认证/鉴权/审计本体——复用 account-auth；⑨ 页面外壳与导航——归 panel-core |
| 与存储的关系 | SQLite 单文件（与全模块同库）；env_install_task 单表（5.3，本模块唯一持久化对象）；环境实况零台账（包管理器/systemd 实时探测投影）；**v1.6：配置文件内容、常用项取值、仓库版本列表、新版本检测结论均为只读投影——不入库、零 DDL（配置文件清单与常用项清单为编译期目录数据）** |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | **实时探测投影**：env/list 每请求即时探测八环境实况（已装/版本/服务状态）与通道可用性，无缓存层、无陈旧回退，响应带 generatedAt；**三态如实区分（v1.1 精确化，⚠️A9）**：通道级不可用（channel.available=false，全条目 installed/version=null + 页头横幅）/ 条目级探测失败（installed=null「探测不可用」角标——仅真错误：查询命令超时/通道异常；包名不在包数据库**不算**错误）/ 未装（installed=false）；服务状态仍可经 systemd 探测 | site-mgmt D-01「投影真实性」同口径；包管理器数据库与 systemd 为事实源；八条目探测成本可接受；W1 实机缺陷 2（未装误显「探测不可用」）修复口径；v1.3 Node 运行时型版本经 `node --version` 查询（FR-08②，二进制缺席 version=null 不虚构），服务态/自启态 null（无单元不发起查询，⚠️A17） |
| D-02 | **编译期目录与映射表**（⚠️A1/A7）：env_type 八值目录（v1.1 六→七 +MongoDB；v1.3 七→八 +Node.js ⚠️A16，Node 目录条目见 4.2.1；显示名/描述/关联模块提示）与每发行版族映射为编译期常量，非用户可配；**映射表结构 v1.1**：包名=有序候选数组（检测任一命中即已装；安装取首选〔发行版原生优先，MongoDB 例外=mongodb-org〕；卸载移除实际命中者）+ systemd 单元名=规范全名（.service 后缀，⚠️A8/D-13）+ php-fpm apt 系版本化单元（phpX.Y-fpm.service）经 systemd ListUnits 前缀扫描解析；目录扩展走面板版本迭代 | BA ⚠️A1/A7 拍板 + v1.1 修订（多候选覆盖官方源自装形态 docker-ce/mysql-community-server；Ubuntu php-fpm 版本化单元实况） |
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
| D-22 | **常用设置=清单驱动的整行替换**（v1.6 补登，⚠️A20）：每环境一张编译期清单（4.2.1 常用项清单表：键 / 显示名 / 提示 / 控件类型 text·number·switch / 所属文件 / 匹配正则 / 写回模板 / 开关取值）；读取=按正则捕获当前值（文件不存在或未找到 → 空串；**v1.7：匹配到的是被注释的示例行且取值为占位符形态 `<…>`〔如 Redis 默认配置 `# maxmemory <bytes>`〕时同样为空串**）；保存 `POST /env/env/save-settings {envType, values}`——未知键 → AUTH_012 字段级（field=该键）；取值白名单 SETTING_VALUE_PATTERN（去空白后非空、≤64 字符）不合法 → ENV_008 data.reason=「取值不合法：{key}」；按键所属文件分组，**先在内存中算出每个涉及文件的新内容，再按清单顺序逐个写入；多文件时任一文件写入或校验失败 → 已写入的文件全部还原（全有或全无，v1.7 设计补全）→ 生效只做一次（D-25）**；涉及文件须 ≤ CONFIG_FILE_MAX_BYTES（D-26）；审计 detail={envType, keys, 生效结果}（不含取值）；只改提交的项（界面只提交改动过的项，D4） | 面板不解析配置文件语法，只做受控的行级替换——实现简单、对发行版差异不敏感；取值白名单杜绝把换行/分号等注入配置（R-14）；整行替换而非字符级拼接，避免正则替换语义污染 |
| D-23 | **仓库版本列表与指定版本安装**（v1.6 补登，⚠️A22）：`GET /env/env/versions`——apt 系 `apt-cache madison <pkg>`、rpm 系 `dnf` 或 `yum list --showduplicates <pkg> --cacheonly`（参数数组，只读本机索引；**v1.8 W-04：rpm 系只读命令一律带 `--cacheonly`（dnf 用 `-C`，yum 用 `--cacheonly`），确保不触发联网刷新元数据；元数据过期时结果标记「缓存可能过期」而不自动刷新——需 RHEL 实机验证**），解析为去重保序的版本数组（rpm 系去除 epoch）；`current`=包数据库已装版本，「当前」标记=完全相等或任一侧前缀匹配（发行版给包版本加后缀，如 `1.24.0-1ubuntu3.x`），当前值不在列表时置顶补入；**列表顺序=命令输出顺序**（apt 新→旧；rpm 系不保证有序，前端原序呈现）；**v1.8（W-10）：每项增 `relation` 字段（newer / same / older），服务端按版本比较给出——apt 系经 `dpkg --compare-versions <v1> <op> <v2>`（op ∈ eq/lt/gt，逐一判定，退出码 0=关系成立、1=不成立、其余=命令失败如实报错；**代码对齐订正（2026-12-01）：原写 `apt-cache compare-versions`，该子命令在 apt 3.x 不存在〔apt 3.2.1 实测 Invalid operation〕，改用 Debian 同族权威工具 dpkg——同一 dpkg 版本比较实现，语义等价**），rpm 系优先 rpm 内建比较 `rpm --eval "%{lua:print(rpm.vercmp('<v1>','<v2>'))}"`（输出恰为 -1/0/1，与 rpm.labelCompare 同一底层 rpmvercmp 实现），`rpmdev-vercmp`（退出码 0=相同 / 11=前者新 / 12=前者旧）作回退，两者都不可用 → relation=null（不虚构；原备选 `dnf repoquery --latest-limit=1` 未采用）（参数数组，R-08）；version 与 current 完全相等时直接 same 不发比较命令；current 为空（未装）时 relation=null；relation 为 additive 字段，前端据此在切换确认弹层写明「目标版本比当前新 / 相同 / 旧」，降级（older）时对数据库类环境额外提示数据格式风险（PRD FR-11 ⑤、BA ⚠️A22 对齐）**；`POST /env/env/install` 增可选 `version`——格式白名单 VERSION_PATTERN（R-08：进入命令参数前收窄）否则 AUTH_012 field=version；带版本时 worker 调 `InstallAtVersion`（apt：`pkg=ver`；rpm 系：`pkg-ver`；`-y` 与 conffile 保守选项沿 D-05），任务输出环注记 `[version] <ver>`；**动作仍按实况判定**（未装=install / 已装=upgrade——切到更旧版本也记 upgrade，不扩 env_task_action）；目标版本仅存内存（taskID→version），面板重启在途任务本就标 failed（I-04）故无需落库；发起审计 detail +version；候选包名=目录首选 | 复用既有安装任务通道、互斥与台账——零新表零迁移零新枚举；版本格式白名单是 R-08 的落地；切换在业务上就是一次安装/升级，差异仅在是否钉版本；W-04：rpm 系 `--cacheonly` 确保只读不联网（与 D-24 / ⚠️A21 / I-11 一致）；W-10：relation 由服务端计算，前端不自行推导版本先后（rpm 系列表不保证有序） |
| D-24 | **环境新版本检测**（v1.6，C5，⚠️A21）：①**只读、依据本机包索引**——不刷新索引、不联网：apt 系 `apt-cache policy <pkg>` 取 Installed / Candidate，candidate 存在且 ≠ installed 时再经 `dpkg --compare-versions <installed> <op> <candidate>` 判先后（op=lt 成立即有新版本；**代码对齐订正（2026-12-01）：原写 `apt-cache compare-versions`，该子命令在 apt 3.x 不存在，改用 dpkg——同 D-23 relation 比较**）；rpm 系 `dnf` 或 `yum check-update <pkg> --cacheonly`（**v1.8 W-04：rpm 系只读检测命令一律带 `--cacheonly`，确保不触发联网刷新元数据；元数据过期时结果标记「缓存可能过期」而不自动刷新——代码对齐订正（2026-12-01）：缓存过期判据为关键词启发式**——非 0/100 退出且输出（stdout+stderr）含 expired / cache-only / no cache / metadata 类关键词即判缓存可能过期（CacheStale），结论 null、note=「包索引缓存可能过期，无法判断是否新版本」；dnf/yum 元数据过期的真实退出码与文案需 RHEL 实机验证），退出码 0=无更新、100=有更新、其他=检测失败（均为参数数组）；②结论 `upgradeAvailable ∈ {true, false, null}` + `latest`（apt=Candidate；rpm 系=check-update 输出中的可更新版本）+ `note`（null 时说明：未安装 / 探测不可用〔实况探测失败，条目级 installed=null〕/ 包管理器通道不可用 / 检测失败或缓存可能过期原因）；**null ≠ false**——拿不到结论不冒充「已是最新」；③**服务端缓存**：进程内，键=envType+包管理器族，TTL UPGRADE_CHECK_CACHE_TTL=600s；同键并发请求合并为一次命令执行；安装/升级/卸载/切换任务进入终态时清除该 envType 的缓存；面板重启缓存清空；④两个读口：`GET /env/env/upgrade-check`（全部已装环境，列表页异步加载标记）与 `GET /env/env/versions` 响应 +latest / +upgradeAvailable（设置页版本栏，同一检测逻辑）；⑤只提示不升级——不产生任务、不写审计（查看类）；单条检测命令超时 UPGRADE_CHECK_TIMEOUT，超时 → 结论 null | D0 v0.7 C5「对已装环境提示有新版本可升；不自动升级」；取本机索引而非联网刷新——检测保持只读，「打开列表」不触发包索引刷新这类写动作（索引刷新只在用户发起升级任务时发生，D-05）；缓存与合并——rpm 系单条检测可达数秒，不能每次列表请求都逐环境执行；口径零 DDL 零枚举 |
| D-25 | **配置生效结果回报（v1.7 设计补全，用户裁决 2026-11-30；原 prd 待对齐-7）**：保存管线在文件写入并校验通过后执行一次「生效」——①**前置**：目录条目无服务单元（hasService=false）→ 不生效（outcome=skipped，reason=「该环境没有需要重新加载的服务」）；有单元但服务当前未运行（activeState≠active）→ 不生效（outcome=skipped，reason=「服务当前未运行，新配置将在服务下次启动时生效」），**不因保存而启动服务**；②**nginx 且运行中**：`nginx -s reload`（参数数组，超时 CONFIG_APPLY_TIMEOUT）——退出码 0=已生效（action=reload）；非 0 或超时=生效失败（action=reload），原因取命令输出（截断 ≤ CONFIG_APPLY_REASON_MAX_BYTES）；**不再自动回退为 RestartUnit**（v0.6.0 实况：重载失败后自动重启且结果丢弃）；③**其余有单元且运行中**：RestartUnit（SysdGateway，等待 Job 终态 ≤90s，与 service-mgmt D-01 同口径）——`JobResult.Succeeded`=true=已生效（action=restart）；false=生效失败，原因=「服务重启失败（{JobResult.Reason}）」；等待超时（ErrJobTimeout）=生效失败，原因=「服务重启超时（90 秒内未完成），服务可能仍在启动中」；**v1.8（W-11）：Docker 的 daemon.json 保存后自动重启 Docker 守护进程会中断全部运行中的容器（除非已启用 live-restore）——PageSpec 在保存前弹强确认「保存后会自动重启 Docker，正在运行的容器会中断（除非已启用 live-restore）」，确认后才保存并生效；「自动重启 vs 改手动」这一产品选择列给用户定，两种选择都需要此警示**；④**生效失败不回滚文件**：文件已通过校验且为用户想要的内容，失败原因通常在服务进程一侧——回滚不能解决问题且会丢失编辑；生效结果经响应 `apply` 结构带回（4.1.4），界面按 PageSpec 呈现警示与「重启服务」入口；⑤**响应语义**：保存成功恒为 `code=0`（文件已写入并留审计），生效结果只在 `apply.outcome` 表达——不另设错误码，避免前端把「已保存但未生效」当作「未保存」而丢弃刚保存的内容；`apply.outcome` 取值 `applied` / `failed` / `skipped` 为编译期结果值（非枚举池条目）；⑥审计 `env_config_updated` detail 增 `applyOutcome` / `applyAction`；⑦再次保存同一内容会重新尝试生效（保存即重试通道之一）；⑧「重启服务」入口复用既有 `POST /env/service/restart`（经确认弹层，PageSpec），不新增接口 | 用户裁决（不回滚文件、如实提示失败原因、给出重新加载服务入口）；不设新错误码的理由见⑤；取消 nginx 自动回退重启的理由：重启有中断，应由管理员经入口显式决定——与四类操作二次确认补齐（prd FR-06/FR-11）同一取向 |
| D-26 | **配置文件读取大小上限（v1.7 设计补全，用户裁决 2026-11-30；原 prd 待对齐-8 之一）**：编译期常量 `CONFIG_FILE_MAX_BYTES = 1,048,576`（1 MiB），作为面板读写环境主配置文件的唯一上限——①`GET /env/env/config-file` 读取前取文件大小，超限 → ENV_007 `data={path, sizeBytes, limitBytes, reason}`，reason 写明上限（「文件大小超过读取上限 1 MB，无法在面板中打开」）；②`GET /env/env/profile` 的 configFiles[] 增 `sizeBytes`（不存在为 null）与 `tooLarge`（additive）；超限文件不读内容，其常用项当前值为空串；③`POST /env/env/save-config-file`：提交 content 字节数超限 → AUTH_012 field=content（写入前拒绝）；原文件已超限 → ENV_007（无法在不读取原内容的前提下安全保存）；④`POST /env/env/save-settings`：涉及文件超限 → ENV_007；改写后内容将超限 → ENV_008（写入前拒绝）；⑤请求体上限 = CONFIG_FILE_MAX_BYTES + 64 KiB JSON 开销（MaxBytesReader 双保险，沿 dbmgmt 先例），超限 → AUTH_012 field=body（正常界面不可达——前端在提交前已按 CONFIG_FILE_MAX_BYTES 拦截）；⑥主配置文件通常 KB 级（php.ini 约 70~90 KB、redis.conf 约 100 KB），1 MiB 留足余量，同时约束响应包络与编辑框渲染 | 用户裁决（读取加大小上限、超限拒绝并提示上限、上限为编译期常量写进 api）；不设新错误码：ENV_007「配置文件不可用」已覆盖「不可查看」语义，data 携带机器可读的 sizeBytes / limitBytes 供前端标注；取 1 MiB：覆盖发行版默认配置体量且远低于内存与响应风险线 |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| env_install_task（主数据类子形态：四态任务状态机，非流程流转） | 环境条目（实体，目录常量+实况探测合并投影不落库）、发行版映射（值对象，编译期内嵌目录条目） | 无（任务状态机为聚合根本体，与 backup_run 同构） | 无（软引导被消费方向；SysdGateway 为共享适配层非业务域） |

无领域事件与 MQ（单机单体；审计为进程内 OHS 出站调用）。**v1.6**：环境设置页的配置文件清单与常用项清单为编译期目录数据（与发行版映射同性质，D-21/D-22）；配置文件内容、常用项取值、仓库版本列表、新版本检测结论均为只读投影（过程数据 P2/P4，不入领域对象清单、不入库）；零新聚合根、零新实体、零新枚举。

**功能类型判定**（分册 Step 1）：聚合根 env_install_task 存在、由本模块管理且有写操作（任务创建）、状态为**数据生命周期**（四态任务状态机 ⚠️A3，非审批流转）→ **主数据类子形态**；模块整体为「单据型聚合根（env_install_task）+ 投影实体（环境条目）+ 工具类服务动作集合（启停自启）」混合形态。据此裁剪：第 2 章不适用（单聚合根）、4.2 按 env_task_status 状态机填写、第 5 章必填（有 DDL）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | 全部接口位于 Cookie 会话后（R-02，AuthRequired）；环境列表/任务两角色同等（ADR-018）、全部变更 admin 专属（RoleRequired + AUTH_008）；写接口 CSRF（CsrfGuard）；审计写入 AuditService.Record（R-03，发起/终态/仓库写入/服务操作） |
| panel-core | 消费其 HTTP 骨架 | `/env` 路由组挂载；外壳与菜单归 panel-core（本轮 B 批增量同步登记菜单「环境管理」） |
| service-mgmt | 共享适配层 | SysdGateway systemd 网关实现共享（进程内适配器，非模块间调用）；本模块服务操作限定目录环境单元 |
| docker-mgmt / database-mgmt / site-mgmt | 被消费（软引导） | 关联模块未装引导态呈现「到环境管理安装」指引链接（PageSpec 层，无跨模块 API 硬依赖） |
| database-mgmt（v1.2 安装后配置就绪） | **OHS 消费（进程内，单向硬依赖）** | 数据库类环境安装成功后 worker 消费 `BootstrapAfterInstall(ctx, engine, actorName) → BootstrapOutcome{Status, Note, InstanceID}`（建账户/设密码/注册实例与凭据归 db-mgmt 实例层，D-15/D-16）；引导结果回写任务台账（bootstrap_status/note）；契约见 api-database-mgmt.md §5.1；与 cron-backup 消费 DumpStream 同构（env-mgmt→db-mgmt 单向，无环） |
| apt/dnf/yum、systemd（本机系统组件） | 数据源与动作通道 | envpack 适配器（R-08 参数数组）承载包操作与通道探测；SysdGateway 承载服务操作；本机资源非外部业务系统对接，无 ACL 必要 |

> 跨聚合根设计（第 2 章）：不适用——本模块单聚合根（env_install_task）；环境条目为无守门投影实体（domain-model.md 第一部分判定）。

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/env/{resource}/{action}` 三段式；资源单数（env/task/service） |
| HTTP 方法 | 读=GET，写=POST（面板内部契约） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`（全项目同一契约） |
| 时间格式 | ISO-8601 UTC（公共约定） |
| 认证 | 复用 account-auth：HttpOnly Cookie `dg_session`（AuthRequired） |
| CSRF | 全部 POST 动作须带 `X-CSRF-Token` 头（R-02）；GET 豁免 |
| 中间件链 | AuthRequired → CsrfGuard（POST）→ RoleRequired（按接口，3.3 矩阵）；通道可用性/互斥校验为服务层编排（4.1/4.2），非中间件 |
| 用户类型标注 | 查看接口（env/list、task/list、task/detail；**v1.6 +env/profile、env/config-file、env/versions、env/upgrade-check**）：admin+readonly；全部写接口（install/uninstall/service/*；**v1.6 +env/save-config-file、env/save-settings**）：admin |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 | 框架 | AuthRequired/CsrfGuard/RoleRequired；不得自建会话解析 |
| account-auth AuditService.Record | OHS | 操作审计（R-03）；任务创建/终态与审计同事务（SQLite 侧）；服务操作同事务 |
| envpack 适配器 + 包管理器二进制 | 动作通道 | 通道探测/索引刷新/装卸/版本查询（R-08 参数数组，D-03/D-10 超时）；通道错误归一 ENV_001/任务 failed 语义 |
| service-mgmt SysdGateway | 共享适配层 | 服务启停自启与状态查询（D-09）；不复制 systemd 通道实现 |
| SQLite | 存储 | env_install_task 单表（5.3）；单连接写串行承载互斥原子性（D-04） |
| 环境配置文件与校验命令（os/exec 注入面，v1.6） | 文件 IO + 动作通道 | 主配置文件读写（D-21：内置清单内路径，R-08 文件写入非命令拼接）；配置校验命令参数数组（nginx -t / apache2ctl configtest / httpd -t）；**v1.7：文件大小上限 CONFIG_FILE_MAX_BYTES 读取前/写入前判定（D-26）；生效命令（nginx -s reload）与 RestartUnit 的 JobResult 必须被检查并经 apply 结构回报（D-25）**；文件 IO 与命令经注入面，测试零实况依赖 |
| 包管理器版本查询（envpack ListVersions / UpgradeCheck，v1.6） | 只读数据源 | 仓库版本列表与新版本检测命令参数数组（D-23/D-24）；只读本机索引、不刷新索引、不联网；命令失败归一 ENV_007 / 结论 null |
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
| POST /env/env/save-config-file | ✓ | ✗（ADR-018 禁变更；v1.6 补登） | ✓ |
| POST /env/env/save-settings | ✓ | ✗（同上；v1.6 补登） | ✓ |
| GET /env/task/list | ✓ | ✓（ADR-018） | —（GET） |
| GET /env/task/detail | ✓ | ✓（ADR-018） | —（GET） |
| POST /env/service/start / stop / restart | ✓ | ✗（ADR-018 禁变更） | ✓ |
| POST /env/service/enable / disable | ✓ | ✗（同上） | ✓ |

数据权限规则：无行级隔离——环境全景与任务台账两角色可见集完全一致；**v1.6：环境概要、配置文件内容、仓库版本列表、新版本检测结论同样两角色可见集一致**；角色差异仅体现在写接口（含配置保存与版本切换）。readonly 越界由 RoleRequired 拦截返回 AUTH_008（附边界原因）。

### 3.4 公共规范

**错误码**（ENV_ 前缀本模块 8 个：v1.0 新增 ENV_001~006，v1.6 补登 ENV_007/ENV_008〔v0.6.0 已落码〕；v1.7 零新增——生效失败以 code=0 + apply 结构表达〔D-25〕、超读取上限复用 ENV_007〔D-26〕；鉴权/CSRF/越界/参数校验复用 account-auth 码族）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| ENV_001 | CHANNEL_UNAVAILABLE | 拒绝 | 包管理器不可用（非 Linux / apt 与 dnf·yum 皆未检出，D-03）；data.reason；变更接口前置拒绝，列表不报错（channel.available=false 呈现） |
| ENV_002 | INVALID_ENV_TYPE | 参数错误 | 环境类型非法——envType 不在 env_type 九值内（R-14；v1.1 七值，v1.3 八值 +node，v1.4 九值 +python） |
| ENV_003 | TASK_IN_FLIGHT | 参数冲突 | 该环境已有任务进行中——同环境在途任务互斥（D-04，data.taskId 指向在途任务） |
| ENV_004 | NOT_INSTALLED | 拒绝 | 环境未安装（uninstall/service 前置；data.installed=false 实况） |
| ENV_005 | TASK_NOT_FOUND | 拒绝 | 任务不存在（台账实况） |
| ENV_006 | UNIT_OP_FAILED | 操作失败 | systemd 服务操作失败（D-09）；data.reason（网关错误详情）；**v1.3 Node 运行时型无服务单元（⚠️A17）：服务操作对 node 如实拒绝 ENV_006（reason=「运行时环境无常驻服务单元，服务操作不适用」），不发起任何 systemd 调用** |
| ENV_007 | CONFIG_UNAVAILABLE | 拒绝 | 配置文件不可用（v1.6 补登 v0.6.0）：文件不存在 / 环境未装 / 未知的文件标识 / 该环境无可调常用项 / 仓库版本列表查询失败；data.reason（可读原因），可附 data.path / data.fileId；**v1.7：文件超过读取大小上限 CONFIG_FILE_MAX_BYTES（D-26）——data={path, sizeBytes, limitBytes, reason}，reason 写明上限（「文件大小超过读取上限 1 MB，无法在面板中打开」）；保存时原文件已超限、常用设置涉及文件超限同用本码** |
| ENV_008 | CONFIG_INVALID | 操作失败 | 配置未能保存（v1.6 补登 v0.6.0）：常用项取值不合法（reason=「取值不合法：{key}」）/ 文件写入失败 / 配置校验失败（已回滚原内容，reason=校验器输出首行）；data.reason；**v1.7：多文件写回中途失败——已写入的文件全部还原后才返回（全有或全无，D-22），reason 写明写失败的文件；常用设置改写后将超过读取上限同用本码（写入前拒绝）。本码不含「生效失败」——生效失败文件已保存，走 code=0 + apply.outcome=failed（D-25）** |
| AUTH_001/002/003/008 | （复用） | — | 未登录/过期/CSRF 失败/readonly 越界（account-auth 归口） |
| AUTH_012 | （复用）VALIDATION | 参数错误 | 请求参数字段级校验失败（v1.6 登记：save-settings 未知键〔field=该键〕、install 的 version 格式非法〔field=version〕、task/list 的 status 筛选非法、task/detail 缺 taskId——data.fields[].field 指明字段；account-auth 码族，v0.6.0 已落码）；**v1.7：save-config-file 的 content 字节数超过 CONFIG_FILE_MAX_BYTES〔field=content，写入前拒绝〕、请求体超过上限〔field=body〕（D-26）** |

**枚举**（本模块 D2 定稿入池 4 项，本次引用）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| env_type | nginx \| apache \| docker \| mysql \| redis \| php_fpm \| mongodb \| node \| python | 环境标识（全部接口 envType 参数/响应；目录键；v1.1 增 mongodb，v1.3 增 node，v1.4 增 python，九值） |
| env_task_action | install \| upgrade \| uninstall | 任务动作（task/list·detail 响应；D-05 实况判定） |
| env_task_status | pending \| running \| succeeded \| failed | 任务状态（task/list·detail 响应与筛选；D-04 四态机） |
| package_manager_family | apt \| dnf \| yum | 通道族（env/list channel.family；探测结论） |
| bootstrap_status | succeeded \| failed \| skipped | 引导结果（v1.2，task/list·detail bootstrapStatus；NULL=无引导步骤非枚举值；D-18；与 env_task_status 独立） |
| panel_role / audit_action / audit_result | （引用） | 权限与审计（account-auth 定稿） |

> v1.6 说明：常用项控件类型 `type ∈ {text, number, switch}` 为**编译期控件类型**（仅驱动前端控件选择，D-22），非枚举池条目、不入池；新版本检测结论 `upgradeAvailable` 为布尔可空字段，非枚举。本模块枚举引用零新增。**v1.7 说明**：配置生效结果 `apply.outcome ∈ {applied, failed, skipped}` 与 `apply.action ∈ {reload, restart, null}` 同为编译期结果值（D-25），非枚举池条目、不入池；枚举引用仍零新增。

**业务常量**（审计细粒度动作码，非枚举池条目）：`env_install_started / env_upgrade_started / env_uninstall_started / env_task_finished（终态，detail 含 action/status/error 摘要）/ env_repo_configured / env_bootstrap（v1.2 引导动作，detail 含 envType/bootstrapStatus，**不含密码**）/ env_service_started / env_service_stopped / env_service_restarted / env_service_enabled / env_service_disabled / env_config_updated（v1.6 补登：配置文件保存 detail={envType, fileId, path}；常用设置保存 detail={envType, keys}；**均不含文件内容与取值**；**v1.7：detail 增 applyOutcome / applyAction——生效结果随审计留痕**）`（category 均为 change；object_type=`env_install_task`/`env`，object_id=taskId 或 envType）。db-mgmt 侧引导注册审计 `instance_bootstrapped`（脱敏，见 api-database-mgmt.md）。**v1.6**：版本切换复用 env_install_started / env_upgrade_started，发起审计 detail 增 `version`（目标版本）。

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

**配置项**：无新增——v1.6/v1.7 全部阈值为编译期常量；无新配置键。

## 4. 聚合根与领域对象详细设计

### 4.1 env_install_task（聚合根，主数据类子形态）

#### 4.1.1 领域模型

**表结构组合**：env_install_task 单表（本模块唯一持久化对象；环境实况零台账投影不落库，D-01）。

**字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识（taskId） |
| env_type | TEXT | NOT NULL CHECK(in 九值，v1.4) | 目标环境（env_type；v1.1 七值，v1.3 +node，v1.4 +python） |
| action | TEXT | NOT NULL CHECK(in install,upgrade,uninstall) | env_task_action（D-05 实况判定落库） |
| status | TEXT | NOT NULL DEFAULT 'pending' CHECK(in pending,running,succeeded,failed) | env_task_status（四态机 D-04） |
| output_tail | TEXT | NOT NULL DEFAULT '' | 命令输出尾部（D-08 ring 采集，running 追加更新/终态定格） |
| error | TEXT | NULL | 失败原因（failed 终态；含 timeout/面板重启中断） |
| requested_by | TEXT | NOT NULL | 发起者用户名（admin） |
| created_at / updated_at | DATETIME | NOT NULL | 发起时间 / 状态更新时间 |
| started_at / finished_at | DATETIME | NULL | 执行开始 / 终态时间 |
| bootstrap_status | TEXT | NULL CHECK(in succeeded,failed,skipped) | 引导结果（v1.2，D-18；NULL=无引导步骤〔非数据库环境/卸载/包操作失败未达引导〕；终态定格） |
| bootstrap_note | TEXT | NULL | 引导摘要/原因（v1.2；不含密码；终态定格） |

**不变量**（聚合内）：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | 同环境在途唯一：同 env_type 至多一个 pending/running 任务 | 创建事务内判定（ENV_003，data.taskId）；SQLite 单写者串行保证原子 |
| I-02 | 终态不可逆：succeeded/failed 不再迁移；重新发起=新任务行 | 写侧编排（D-04） |
| I-03 | 任务创建与发起审计同事务；终态落库与终态审计同事务 | D-12 同构（均 SQLite 侧） |
| I-04 | 重启恢复：启动扫描 running 任务标 failed（error=「面板重启中断」），不续跑 | main 装配启动环节（D-04） |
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
| /env/env/profile | GET | admin+readonly | 环境设置页概要：条目实况 + 是否有服务 + 配置文件清单（v1.7 +sizeBytes/tooLarge）+ 常用项当前值（v1.6 补登，D-21/D-26） |
| /env/env/config-file | GET | admin+readonly | 环境主配置文件内容全文（v1.6 补登，D-21；大小上限 CONFIG_FILE_MAX_BYTES，v1.7 D-26） |
| /env/env/save-config-file | POST | admin | 保存环境主配置文件全文（校验失败还原；v1.6 补登，D-21；响应带生效结果 apply，v1.7 D-25/D-26） |
| /env/env/save-settings | POST | admin | 保存常用设置（清单驱动整行替换；多文件全有或全无；v1.6 补登，D-22；响应带生效结果 apply，v1.7 D-25） |
| /env/env/versions | GET | admin+readonly | 仓库版本列表 + 新版本检测结论（v1.6 补登 + C5 扩展，D-23/D-24） |
| /env/env/upgrade-check | GET | admin+readonly | 全部已装环境的新版本检测结论（v1.6 C5，D-24） |
| /env/task/list | GET | admin+readonly | 任务台账（envType/status 筛选，分页） |
| /env/task/detail | GET | admin+readonly | 单任务详情（输出尾部排障） |
| /env/service/start · stop · restart | POST | admin | 服务启停重启（SysdGateway D-09） |
| /env/service/enable · disable | POST | admin | 自启开关（同上） |

**接口详情**（全部写接口隐含 CSRF 与 AUTH_008 角色边界；install/uninstall 隐含通道可用性 ENV_001 前置与互斥 ENV_003，不再逐条重复）：

- **GET /env/env/list**：无参。处理：ChannelDetector 探测（D-03）→ EnvCatalog 九条目 × EnvProber 逐环境探测（已装/版本经 EnvPackGateway 多候选查询〔D-02/D-14〕，服务运行/自启经 SysdGateway 单元名映射〔⚠️A8 全名；php-fpm apt 版本化单元经 ListUnits 前缀扫描〕；**v1.3 Node 特化**：版本经 `node --version` 二进制查询〔FR-08②，去 v 前缀；二进制缺席 version=null 不虚构，已装判定仍归包数据库〕，单元映射空→不发起单元查询、unitName=""、serviceRunning/serviceEnabled=null 如实〔⚠️A17〕；**v1.4 Python 特化（⚠️A18）**：版本经 `python3 --version` 二进制查询〔FR-09②，去前缀；缺席 null 如实〕+ **venv/pip 能力位一并探测**〔venvSupport：`python3 -m venv` 模块判定；pipAvailable：pip 可执行判定——就绪度分层承载〕，单元映射空→unitName=""/serviceRunning/serviceEnabled=null 如实）→ 在途任务标记（I-01 查询 pending/running 归组）。响应 data=`{channel:{family: package_manager_family|null, available: boolean}, items:[{envType, displayName, description, installed: boolean|null, version: string|null, serviceRunning: boolean|null, serviceEnabled: boolean|null, unitName: string, venvSupport: boolean|null, pipAvailable: boolean|null, runningTaskId: number|null}], generatedAt}`（三态 D-01：通道不可用=全条目 null+页头横幅；条目级真错误=该条目 null「探测不可用」角标；未装=installed=false 含包名不在包数据库形态；unitName 随映射表下发供呈现；**v1.4：venvSupport/pipAvailable 仅 python 条目携带〔非 null〕，其余条目 null——additive 可空字段**）。审计：—（查看类）。
- **POST /env/env/install**：req `{envType, version?}`（**v1.6：version 可选**——指定目标版本；格式须匹配 VERSION_PATTERN，否则 AUTH_012 field=version；省略=安装仓库最新版；D-23）。校验：envType ∈ env_type（ENV_002）；通道可用（ENV_001，data.reason）；I-01 互斥（ENV_003，data.taskId）。执行：action 按实况判定（未装=install/已装=upgrade〔多候选任一命中即已装〕，D-05）→ INSERT 任务（pending）+ 发起审计同事务（I-03）→ worker 异步执行（D-06 仓库代配〔needsVendorRepo 时**先于索引刷新**，env_repo_configured 审计；发行版不支持组合任务 failed〕→索引刷新→安装〔候选首选〕→**安装后配置就绪引导〔v1.2，仅 env_type∈BOOTSTRAP_ENV_TYPES 且包操作成功：服务就绪（SysdGateway 幂等 start，D-19）→消费 db-mgmt BootstrapAfterInstall OHS（建账户/设密码/注册实例凭据，D-15/D-16）→引导结果 bootstrap_status/note，幂等保守 D-17；引导失败不改包安装 succeeded，D-18〕**→终态落库+审计〔bootstrap_status/note 同事务定格，I-09〕）。响应 data=`{taskId, action: env_task_action}`（引导异步执行，结果经 task/detail 呈现；**v1.6：带 version 时响应形状不变——worker 从内存取出该任务的目标版本调 `InstallAtVersion`，输出环注记 `[version] <ver>`；在途互斥同样生效，ENV_003**）。审计：env_install_started / env_upgrade_started（change，detail={envType, action}；**v1.6：指定版本时 detail 增 version**）+ env_repo_configured（代配时）+ **env_bootstrap（引导时，detail={envType, bootstrapStatus}，不含密码）** + env_task_finished（终态）。
- **POST /env/env/uninstall**：req `{envType}`。校验：envType（ENV_002）；通道（ENV_001）；已装（ENV_004，data.installed）；I-01 互斥（ENV_003）。执行：INSERT 任务（action=uninstall，pending）+审计 → worker 执行 remove（保留配置与数据，D-07；卸载目标=候选数组中实际命中〔已装〕的包）。响应 data=`{taskId, action:"uninstall"}`。审计：env_uninstall_started + env_task_finished。
- **GET /env/task/list**：query `{envType?(env_type), status?(env_task_status), page?, pageSize?(默认 50)}`。响应 data=`{items:[{id, envType, action, status, requestedBy, createdAt, startedAt?, finishedAt?, error?, bootstrapStatus?: bootstrap_status|null, bootstrapNote?: string|null}], total}`（created_at 倒序；**v1.2 +bootstrapStatus/bootstrapNote**——NULL=无引导步骤，前端列表引导角标数据源，D-18）。审计：—（查看类）。
- **GET /env/task/detail**：query `{taskId}`。校验：任务存在（ENV_005）。响应 data=`{...list 项全字段（含 bootstrapStatus/bootstrapNote）, outputTail}`（outputTail 含 [bootstrap] 行；前端详情引导结果横幅数据源，D-18）。审计：—（查看类）。
- **GET /env/env/profile**（v1.6 补登，D-21）：query `{envType}`。校验：envType ∈ env_type（ENV_002）。处理：条目实况（复用 EnvList 探测，等价于 env/list 中该环境的一项）+ hasService（目录条目有单元映射或版本化单元模式；Node/Python 为 false）+ 配置文件清单（内置清单逐项探测路径存在性；glob 命中优先于固定候选）+ 常用项当前值（读对应文件内容按正则捕获；文件不存在或未找到 → value=""；**v1.7：文件超过 CONFIG_FILE_MAX_BYTES 时不读内容，其常用项 value=""、该文件 tooLarge=true**；示例占位行按未配置读取，D-22）。响应 data=`{item: EnvItem, hasService: boolean, configFiles:[{id, label, path, exists, sizeBytes: number|null, tooLarge: boolean}], settings:[{key, label, hint, type, value, fileId, options?}], generatedAt}`（sizeBytes=文件字节数、不存在为 null；tooLarge=sizeBytes > CONFIG_FILE_MAX_BYTES——两项 v1.7 additive）——Node/Python：configFiles=[]、settings=[]、hasService=false；Docker：configFiles=[daemon.json]、settings=[]。审计：—（查看类）。
- **GET /env/env/config-file**（v1.6 补登，D-21）：query `{envType, fileId}`。校验：envType（ENV_002）；fileId ∈ 该环境内置清单（否则 ENV_007 data.reason=「未知配置文件」）；文件存在（否则 ENV_007 data={path, reason:"文件不存在"}）；**v1.7：文件大小 > CONFIG_FILE_MAX_BYTES → ENV_007 data={path, sizeBytes, limitBytes, reason:"文件大小超过读取上限 1 MB，无法在面板中打开"}（D-26，不读取内容）**；读取失败 → ENV_007 data={path, reason}。响应 data=`{fileId, path, content}`（content=文件全文，不截断不转义；字节数 ≤ CONFIG_FILE_MAX_BYTES）。审计：—（查看类，两角色）。
- **POST /env/env/save-config-file**（v1.6 补登，D-21；**v1.7 修订，D-25/D-26**）：req `{envType, fileId, content}`。校验：envType（ENV_002）；fileId ∈ 内置清单且文件存在（否则 ENV_007 data.reason=「配置文件不存在」）；**content 字节数 ≤ CONFIG_FILE_MAX_BYTES（否则 AUTH_012 field=content，写入前拒绝）；原文件大小 ≤ CONFIG_FILE_MAX_BYTES（否则 ENV_007 data={path, sizeBytes, limitBytes, reason}）**。执行（保存管线）：读原内容留内存 → 写入 content（0644）→ 配置校验（nginx / Apache）→ 失败**还原原内容**并返回 ENV_008 data.reason（校验器输出首行；nginx 二进制缺失 → reason=「找不到 nginx，无法校验配置」）→ 通过后**生效一次（D-25）**：无服务单元或服务未运行 → 不生效（skipped，不因保存而启动服务）；nginx 且运行中 → `nginx -s reload`（失败即 failed，**不再自动回退重启**）；其余有单元且运行中 → RestartUnit 等待终态 ≤90s（Job 失败 / 超时即 failed）→ 审计 env_config_updated（change；object_type=env，object_id=envType，detail={envType, fileId, path, applyOutcome, applyAction}）。**响应 data=`{fileId, path, apply: {outcome, action, reason, unit}}`**——`outcome ∈ {applied, failed, skipped}`、`action ∈ {reload, restart, null}`、`reason: string|null`（failed=用户可读失败原因〔≤512 字节〕；skipped=说明；applied=null）、`unit: string|null`（服务单元名）；**保存成功恒 code=0，生效失败不另设错误码、不回滚文件**。写入失败 → ENV_008 data.reason=「写入失败：…」。
- **POST /env/env/save-settings**（v1.6 补登，D-22）：req `{envType, values: {key: value, …}}`。校验：envType（ENV_002）；该环境有常用项（否则 ENV_007 data.reason=「该环境没有可调的常用项」）；values 中每个键 ∈ 内置清单（未知键 → AUTH_012 field=该键，message=「未知配置项」）；每个取值去空白后非空且匹配 SETTING_VALUE_PATTERN（否则 ENV_008 data.reason=「取值不合法：{key}」）。执行（**v1.7 修订：全有或全无**）：按键所属 fileId 分组 → **先在内存中对每个涉及文件完成「读取 → 已有项整行替换（保留缩进）/ 缺项追加文件末尾」得到新内容**（涉及文件大小 > CONFIG_FILE_MAX_BYTES → ENV_007 data={path, sizeBytes, limitBytes, reason}；改写后将超限 → ENV_008 data.reason，均写入前拒绝）→ 按清单顺序逐个写入 → **任一文件写入失败：已写入的文件全部还原为保存前内容后才返回 ENV_008 data={reason:「写入失败：{label}」， fileId}（reason 注明已恢复；某文件还原失败时 reason 追加「请人工检查 {path}」）** → 校验失败：全部还原并返回 ENV_008 → **全部写入且校验通过后生效一次（D-25）** → 审计 env_config_updated（detail={envType, keys:[所提交的键], applyOutcome, applyAction}，不含取值）。**响应 data=`{envType, keys:[…], apply: {outcome, action, reason, unit}}`**（apply 结构同 save-config-file；v1.6 响应仅 `{envType, keys}`，apply 为 v1.7 additive）。values 为空对象 → 无文件写入、不生效，返回 keys=[]、apply.outcome=skipped（如实）。
- **GET /env/env/versions**（v1.6 补登，D-23；C5 扩展 D-24）：query `{envType}`。校验：envType（ENV_002）；通道可用（否则 ENV_001 data.reason）。处理：候选包名=目录首选；无候选 → versions=[]；否则调用 envpack ListVersions（apt：`apt-cache madison <pkg>`；rpm 系：`dnf|yum list --showduplicates <pkg>`）解析去重保序；current=包数据库已装版本（未装 → current=""）；「当前」标记=完全相等或任一侧前缀匹配，未命中且 current 非空 → 置顶补入 {version: current, current: true}；**C5 扩展**：同一检测逻辑得出 latest / upgradeAvailable / note（经缓存，D-24）。查询失败 → ENV_007 data.reason。响应 data=`{envType, current, latest: string|null, upgradeAvailable: boolean|null, note: string|null, versions:[{version, current: boolean, relation: "newer"|"same"|"older"|null}]}`（latest/upgradeAvailable/note 为 v1.6 C5 additive 可空字段——未装环境 upgradeAvailable=null、note=「未安装」；**relation 为 v1.8 additive 字段——服务端按版本比较给出每项相对 current 的关系，current 为空时 relation=null；前端切换确认弹层据此写明新旧关系，降级时对数据库类环境额外提示数据格式风险**）。审计：—（查看类，两角色）。
- **GET /env/env/upgrade-check**（v1.6 C5，D-24）：无参。处理：通道不可用 → **全部环境条目**（九环境）结论 null（note=「包管理器通道不可用」，installed=null；接口本身 code=0，不报错——查看类不让列表报错；代码对齐订正 2026-12-01：原写「全部已装环境」，与实现逐目录条目返回不一致）；否则逐环境取检测结论（未装 → installed=false、note=「未安装」，不执行检测命令；实况探测失败 → installed=null、note=「探测不可用」〔A-ENV5〕；已装 → 检测结论缓存命中直接返回、未命中执行检测命令，同键并发合并）。响应 data=`{items:[{envType, installed: boolean|null, current: string|null, latest: string|null, upgradeAvailable: boolean|null, note: string|null, checkedAt: string|null}], generatedAt}`——items 覆盖九环境（与 env/list 同序，便于前端按 envType 对位）；installed 取自实况探测；`upgradeAvailable`：true=有新版本 / false=已是最新 / null=无法判断（未装、通道不可用、检测失败或超时）；`latest`=可升级到的版本（仅 upgradeAvailable=true 时非空）；`note` 仅 null 时非空（可读原因）；`checkedAt`=该结论的计算时刻（缓存命中时为原计算时刻；无结论时 null）。审计：—（查看类，不写审计）。性能约定：rpm 系单条检测可达数秒——前端在 env/list 返回后异步调用本接口，标记后到（D4）。
- **POST /env/service/{start|stop|restart|enable|disable}**：req `{envType}`（路径段承载服务动作）。校验：envType（ENV_002）；**v1.3 运行时型前置拒绝（⚠️A17）：node 无服务单元（单元映射空）→ ENV_006 data.reason=「运行时环境无常驻服务单元，服务操作不适用（node）」，先于已装校验、不发起任何 systemd 调用**；已装（ENV_004——服务操作对象为已装环境单元）；单元存在（单元不存在经网关错误 ENV_006）。执行：SysdGateway 按映射单元名操作（D-09，等待终态语义同 service-mgmt）→ 同事务审计。响应 data=`{envType, unit: unitName, result: "ok"|失败 ENV_006 data.reason}`。审计：env_service_started/stopped/restarted/enabled/disabled（change，detail={envType, unit}）。

**跨接口复用规则**：实况探测统一 EnvProber（list/安装 action 判定/卸载前置共用）；任务执行统一 TaskWorker（install/uninstall 共用命令链骨架）；服务操作统一 ServiceOps；审计统一 AuditService.Record（I-03 同事务）。

**幂等语义**：install 重复提交经 I-01 互斥拒绝（在途时 ENV_003 如实；终态后重复 install=新升级任务，幂等终态）；uninstall 未装报 ENV_004（如实）；服务操作对已处目标态幂等（systemd 语义，start 对已运行无副作用）；task/detail 重复读无副作用。防重复提交为前端在途态（P3 过程数据）。

#### 4.1.5 领域事件与集成

无 MQ、无领域事件。仓储契约：`EnvTaskRepository { Create(tx), GetByID, List(筛选+分页), UpdateStatus(tx)(running/终态), AppendOutputTail, Finish(tx)(status/error/bootstrap_status/bootstrap_note 同事务，v1.2 扩展), FailRunningAll(tx)(重启恢复) }`。**跨模块 OHS 消费契约（v1.2，进程内，单向 env-mgmt→db-mgmt）**：`BootstrapGateway { BootstrapAfterInstall(ctx, engine string, actorName string) (BootstrapOutcome, error) }`——db-mgmt Service 实现，main 装配注入；`BootstrapOutcome { Status string(succeeded|failed|skipped), Note string(摘要/原因，不含密码), InstanceID *int64(注册成功时) }`；契约权威定义见 api-database-mgmt.md §5.1。本机资源侧网关契约（进程内适配层，非 SQL）：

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
}
SysdGateway（复用 service-mgmt 适配器，D-09）{ UnitState(unit) / Start / Stop / Restart / Enable / Disable / ListUnits }
约束：全部命令字面量参数数组（R-08）；超时 PKG_OP_TIMEOUT；TaskWorker 组合 EnsureVendorRepo→RefreshIndex→Install/Remove 完成命令链（D-04/D-05/D-06 v1.1 次序）；单元名一律规范全名（⚠️A8/D-13）
```

### 4.2 环境条目（域内对象-实体，目录+实况投影链路）

#### 4.2.1 领域模型

**表结构组合**：无表（零环境台账 D2 判定——包管理器数据库与 systemd 为事实源，实况每次请求实时探测 D-01；目录条目为编译期常量 D-02）。

**Node 目录条目（v1.3，⚠️A16/A17，prd FR-08；与 service/envmgmt Catalog EnvNode 项同值）**：

| 项 | 值 | 说明 |
|----|-----|------|
| env_type / displayName | node / Node.js | 八值目录第八项（v1.3 +node） |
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
| env_type / displayName | python / Python | 九值目录第九项（v1.4 +python） |
| description | Python 运行时（发行版仓库包，含 venv/pip 支撑） | 运行时型环境 |
| 版本轨道 | 系统 python3 单版本（版本随发行版仓库） | 多版本 OUT（⚠️A11；沿 PHP 多版本二期先例） |
| 包名（候选数组） | apt：python3 → python3-venv → python3-pip（三包候选，Debian 系 venv 支撑需 python3-venv 单独包）；dnf/yum：python3（单候选，venv/pip 自含） | ⚠️A7 有序候选数组；候选包名矩阵 D3 终稿（api-app-mgmt 待对齐沿存） |
| 仓库代配 | 三系均不需（needsVendorRepo=false×3） | 发行版仓库源自带（区别于 Node/MongoDB，⚠️A18；无 env_repo_configured 步骤） |
| systemd 单元映射 | 空（运行时型无服务单元，⚠️A17 同构） | env/list 不发起单元查询：unitName=""、serviceRunning/serviceEnabled=null 如实；**ServiceOp 对 python 前置拒绝 ENV_006（非 systemd 服务，不发起 systemd 调用）**；前端服务操作入口对 Python 不渲染（PageSpec） |
| 版本查询 | `python3 --version` 参数数组（R-08，FR-09②） | 去 "Python " 前缀呈现；二进制缺席 version=null 不虚构（已装判定仍归包数据库候选） |
| 能力位探测 | venvSupport=`python3 -m venv --help` 判定 / pipAvailable=pip 可执行判定（FR-09②） | env/list python 条目 venvSupport/pipAvailable 携带（additive 可空，仅 python 条目非 null）；app-mgmt 经 PythonReadiness OHS 消费（5.1） |
| 安装后引导 | 无（不在 BOOTSTRAP_ENV_TYPES） | 运行时型装完即用（⚠️A17 同构）；app-mgmt 经 PythonReadiness OHS 消费其就绪度（api-app-mgmt D-08） |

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
| I-08 | 目录常量：九条目与映射表编译期内置（v1.1 六→七；v1.3 七→八 +Node；v1.4 八→九 +Python），运行期只读（⚠️A1/A7）；无用户配置入口。**v1.6 澄清**：环境主配置文件可经本模块编辑（D-21），其对象是文件系统上的环境配置文件而非目录常量；配置文件清单与常用项清单同为编译期内置、无用户配置入口 | 编译期保证 |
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

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP 接口）

| 服务（接口） | 消费方 | 契约要点 |
|-------------|--------|---------|
| GET /env/env/list | 前端环境管理页（两角色） | 目录+实况+通道实时投影（D-01/I-06）；在途任务标记（I-01）；**v1.6：列表不含新版本结论——标记经 upgrade-check 异步补充** |
| GET /env/env/profile | 前端环境设置页（两角色） | 单环境概要：条目实况+hasService+配置文件清单（v1.7 +sizeBytes/tooLarge）+常用项（v1.6 补登，D-21/D-26）；ENV_002 |
| GET /env/env/config-file | 前端环境设置页（两角色） | 主配置文件全文（v1.6 补登）；大小上限 CONFIG_FILE_MAX_BYTES（v1.7，超限 ENV_007 data.sizeBytes/limitBytes）；ENV_007 |
| POST /env/env/save-config-file | 前端环境设置页（admin） | 保存管线：校验失败还原、通过后生效一次并回报 apply{outcome, action, reason, unit}（v1.6 补登，v1.7 修订 D-25/D-26——生效失败不回滚、code=0）；AUTH_012/ENV_007/008；审计 env_config_updated（含生效结果） |
| POST /env/env/save-settings | 前端环境设置页（admin） | 清单驱动整行替换写回；多文件全有或全无；响应带 apply（v1.6 补登，v1.7 修订 D-22/D-25）；AUTH_012/ENV_007/008；审计 env_config_updated（含生效结果） |
| GET /env/env/versions | 前端环境设置页版本栏（两角色） | 仓库版本列表 + 新版本结论 latest/upgradeAvailable（v1.6 补登 + C5 扩展，D-23/D-24）；ENV_001/002/007 |
| GET /env/env/upgrade-check | 前端环境列表页（两角色） | 全部已装环境新版本结论（v1.6 C5，D-24）；只读、缓存 600s、任务终态失效；不产生任务不写审计 |
| POST /env/env/install（version） | 前端环境设置页版本栏（admin） | 指定版本切换：req +version（v1.6 补登，D-23）；复用任务通道与互斥；AUTH_012/ENV_001/002/003 |
| POST /env/env/install | 前端环境管理页（admin） | 安装/升级幂等（D-05）；异步任务（D-04）；仓库代配（D-06）；ENV_001/002/003 |
| POST /env/env/uninstall | 前端环境管理页（admin） | 保守 remove（D-07）；已装前置 ENV_004；异步任务；强确认归前端 |
| GET /env/task/list · GET /env/task/detail | 前端环境管理页（两角色） | 任务台账与输出尾部（D-08）；ADR-018 全可看 |
| POST /env/service/{start,stop,restart,enable,disable} | 前端环境管理页（admin） | SysdGateway 复用（D-09）；目录单元限定（I-08/R-14）；ENV_004/006 |
| 环境未装实况（软引导，非 HTTP） | docker-mgmt/database-mgmt/site-mgmt 引导态 | 关联模块 PageSpec 指引链接（无跨模块 API 硬依赖） |
| 中间件 AuthRequired / CsrfGuard / RoleRequired | （复用） | account-auth 提供（3.1） |
| AuditService.Record | （出站调用） | 操作审计（R-03，I-03 同事务） |
| **db-mgmt BootstrapAfterInstall（v1.2 消费）** | **（出站调用，进程内 OHS）** | **安装后配置就绪：建账户/设密码/注册实例与凭据（D-15/D-16）；BootstrapOutcome 回传引导结果；契约见 api-database-mgmt.md §5.1** |

本模块对外提供的 OHS 服务契约（进程内读契约，非 HTTP）：**环境实况读契约**——db-tools 消费 PHP-FPM/Node/nginx 依赖就绪度（v1.3，api-db-tools D-18）+ **app-mgmt 消费 Python 就绪度 PythonReadiness（v1.4：Installed/Version/VenvSupport/PipAvailable，api-app-mgmt D-08 消费方定义；能力位探测经 EnvPackGateway ProbeVenvSupport/ProbePipAvailable）** + **app-mgmt 消费 Node 就绪度 NodeReadiness（v1.5：NodeAvailable/NpmAvailable/Pm2Available/NodeVersion，api-app-mgmt v1.2 D-20 消费方定义；探测经 BinaryVersion + ProbeNpmAvailable + ProbePm2Available，不执行 pm2 命令）**；**v1.2 起消费 db-mgmt BootstrapAfterInstall OHS（单向硬依赖，安装后配置就绪）**。

### 5.2 SQL 清单

| # | SQL | 场景 |
|---|-----|------|
| 1 | INSERT INTO env_install_task(env_type, action, status, requested_by, created_at, updated_at) VALUES(...) | 任务创建（pending，同事务发起审计，D-04/I-03） |
| 2 | SELECT * FROM env_install_task WHERE env_type=? AND status IN ('pending','running') | 互斥判定（I-01，创建事务内） |
| 3 | SELECT * FROM env_install_task WHERE id=? | 任务详情 |
| 4 | SELECT * FROM env_install_task WHERE [env_type=?] [AND status=?] ORDER BY created_at DESC LIMIT ? OFFSET ? | 任务列表（筛选+分页） |
| 5 | UPDATE env_install_task SET status='running', started_at=?, updated_at=? WHERE id=? | 执行开始（worker） |
| 6 | UPDATE env_install_task SET output_tail=?, updated_at=? WHERE id=? | 输出尾部追加/定格（D-08） |
| 7 | UPDATE env_install_task SET status=?, error=?, bootstrap_status=?, bootstrap_note=?, finished_at=?, updated_at=? WHERE id=? | 终态回写（v1.2 +bootstrap_status/note 同事务定格，I-03/I-09；无引导步骤时 bootstrap 两列 NULL） |
| 8 | UPDATE env_install_task SET status='failed', error='面板重启中断', finished_at=?, updated_at=? WHERE status='running' | 重启恢复（I-04，启动扫描） |
| 9 | SELECT DISTINCT env_type, id FROM env_install_task WHERE status IN ('pending','running') | 环境列表在途标记（I-01 查询） |

### 5.3 DDL

```sql
CREATE TABLE IF NOT EXISTS env_install_task (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  env_type     TEXT    NOT NULL CHECK (env_type IN ('nginx','apache','docker','mysql','redis','php_fpm','mongodb','node','python')),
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
);
CREATE INDEX IF NOT EXISTS idx_env_task_env_status ON env_install_task(env_type, status);
CREATE INDEX IF NOT EXISTS idx_env_task_created ON env_install_task(created_at);
```

> 迁移：008_env_mgmt.sql（初建，env_type 六值）；v1.1 env_type CHECK 扩七值（+mongodb）经 **010_env_mgmt_mongodb.sql**（009 已被 site-mgmt DNS-01 占用）——SQLite CHECK 约束不可 ALTER，迁移内表重建（CREATE 新表（七值 CHECK）→ INSERT SELECT 全量拷贝 → DROP 旧表 → RENAME → 重建两索引；AUTOINCREMENT 序列经 sqlite_sequence 保持，无既有行丢失）。**v1.2 +bootstrap_status/bootstrap_note 经 012_env_bootstrap.sql（011 已被 database-mgmt MongoDB 占用）——新增可空列用 ALTER TABLE ADD COLUMN（SQLite 支持带 CHECK 的可空列追加，无需表重建）：`ALTER TABLE env_install_task ADD COLUMN bootstrap_status TEXT CHECK(...)` + `ADD COLUMN bootstrap_note TEXT`；既有行两列 NULL（无引导步骤），无数据丢失。** **v1.3 env_type CHECK 扩八值（+node）经 014_env_mgmt_node.sql（013 已被 db-tools 两表占用）——沿 010 先例表重建（CREATE 新表〔八值 CHECK〕→ INSERT SELECT 全量拷贝〔含 012 bootstrap_status/bootstrap_note 两列〕→ DROP 旧表 → RENAME → 重建两索引；AUTOINCREMENT 序列随显式 id 拷贝保持，既有台账零丢失）。** **v1.4 env_type CHECK 扩九值（+python）经 016_env_mgmt_python.sql（015 已被 app-mgmt 两表占用）——沿 010/014 先例表重建（CREATE 新表〔九值 CHECK〕→ INSERT SELECT 全量拷贝〔含 012 引导两列〕→ DROP 旧表 → RENAME → 重建两索引；既有台账零丢失）。**

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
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

语义化版本：vMAJOR.MINOR——**v1.8 修订（W-09）**：接口新增（additive，不破坏既有调用）升 MINOR；删除接口或改变既有语义（不兼容）升 MAJOR；字段/枚举/规则微调升 MINOR；本文档随模块迭代在 6.1 追加行。本轮 v1.7→v1.8 为 additive 字段（versions[] +relation），按修订后规则升 MINOR。
