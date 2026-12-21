# 斗拱面板 文件管理器（file-manager）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.4 |
| 状态 | 稳定（v1.3 增量 ⚠️A13~A15 设计默认已由用户 2026-12-21 确认〔ADR-040〕；v1.4 为 v0.8.0 已发布能力的文档同步补登，无新增设计默认） |
| 最后更新 | 2026-12-21（**v1.4 v0.8.0 文档同步补登**：补登 4 条已落码路由——GET /files/entry/archive-download、GET /files/upload/chunk-status、GET /files/trash/cleanup、POST /files/trash/cleanup/update——文档口径接口 36→40；+FILE_017 ARCHIVE_DOWNLOAD_LIMIT、+审计码 trash_cleanup_updated、+迁移 031 trash_cleanup 表；+D-26；3.3 权限矩阵补登 account-auth v2.12 权限键映射〔file.view / file.download / file.manage〕；详见文末 v1.4 行）；2026-12-21（**Gate 1 订正，不升版本**：W-10 接口规约持久化口径补 file_version / file_version_setting（044）+ dir_quota / dir_quota_alert（045）四表与 file-versions/ 内容载体；I-08 D-24 ④ 自问式留痕改陈述句；设计默认确认（用户 2026-12-21 已确认）；6.1 更新记录 +Gate 1 订正行）；2026-12-21（v1.3 v0.8.1 B3 增量：目录内文件搜索 / 路径输入跳转 / 文件版本历史（默认 20 版 + 容量上限）/ 磁盘配额（面板级软配额）——新增 14 个 HTTP 接口（GET search/resolve、version 5 个、quota 7 个），文档口径接口 22→36；content-save 响应 +versionId?/versionRecorded（additive）；新增聚合根 file_version / dir_quota 与域内对象 file_version_setting / dir_quota_alert，迁移 044 / 045 预分配；错误码 +FILE_018~020；枚举 +quota_status / quota_alert_level；审计 +5 码；D-21~D-25；详见文末增量 v1.3）；**2026-12-21 Gate 1 订正（不升版本，B5 文档同步）**：W-03 3.1 登记 `/files/trash/cleanup/update` 四段式为 v0.8.0 已发布永久例外；W-08 现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；W-07 输入指针升 prd-file-manager.md v1.4 / domain-model.md v1.37；W-02 `trash_cleanup_updated` 已登记 api-account-auth.md §3.4 字典（前端 AUDIT_ACTION_TEXT 已同步） |
| 输入 | prd-file-manager.md **v1.4**（完备性复检通过：G 5/5、T 适用项全过、N 4/4；v1.4 增量 FR-27~29 打包下载/断点续传/自动清理补登；**v1.3 增量输入 d0-clarification-v081-2026-12-20.md §1.1 第 7 项 / §3「文件版本历史」「磁盘配额」**）、domain-model.md **v1.37**（file-manager 域：聚合根 trash_entry + **file_version + dir_quota**；域内对象 file_entry、受管根配置 + **file_version_setting + dir_quota_alert** + **trash_cleanup 单行配置实体**）、d0-clarification-file-manager.md、D1 三文档（BA/AA/FL **v1.3**；v1.1/v1.2 输入见更新记录） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3；**2026-11-30 订正**——本格原写「无激活技术栈（ACTIVE_STACKS 为空）——按通用 REST/JSON 契约设计」，与 profile 已激活 go-vue3 的现状不符）；认证=HttpOnly Cookie 会话（R-02，复用 account-auth）；鉴权=RBAC 两角色边界矩阵（ADR-018）；路径沿项目三段式 `/files/{resource}/{action}`（G1-08）、读 GET / 写 POST；持久化=trash_entry + fs_path_scope（既有）+ file_version / file_version_setting（044）+ dir_quota / dir_quota_alert（045）；file_entry 仍实时投影不落库；版本内容存面板数据目录 file-versions/ |

## 1. 模块设计概述

### 1.1 业务背景及目标

文件管理器是斗拱面板 M2 里程碑的入口模块：服务器上的文件本就在那里，面板不导入、不镜像、不重建，直接在受管根范围内提供浏览与操作能力——「接管存量环境」哲学在文件维度的落点。安全是第一约束：全部路径类接口经「EvalSymlinks 解析真实路径 → 受管根前缀校验 → 排除目录校验」两步强制前置（R-04，files 适配器/安全路径层），路径逃逸测试为里程碑验收硬项（D0 §2）；删除不直接销毁而是入站回收站（R-17，ADR-021），trash_entry 为本模块首个持久化业务对象。服务对象：单机自托管的管理员（admin）与只读用户（readonly）——admin 执行全部变更与数据取出（下载），readonly 同等查看目录内容、导航与回收站列表（ADR-018：禁变更、禁上传下载）。**v1.2 增量（2026-11-30 用户裁决）**：回收站另向面板内其他模块提供「把其管理的目录移入回收站」的进程内能力（被依赖契约 TrashIntake，§4.3）——首个消费方为站点管理（删除站点时勾选连网站根目录一起处理），使这类删除同样可逆、可在回收站中还原（ADR-021 口径向模块间协作的延伸）。**v1.3 增量（2026-12-21，v0.8.1 B3，ADR-040 设计默认）**：目录内按名搜索与路径输入跳转（限受管根）补齐大目录定位；在线编辑保存时留存文件版本历史（默认每文件 20 版 + 全局容量上限 512 MiB，查看/恢复/设置，仅管理员）；面板级目录配额（软配额）：配额配置、后台定时/手动占用统计与预览、预警/超限/恢复告警记录（超限不阻断写入，不做文件系统级硬配额，不接入监控通知渠道）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 路径白名单校验机制与受管根配置（R-04）、目录浏览/导航、上传（单请求+分块）/下载、在线编辑、新建/重命名/移动/删除（入回收站）、权限/属主修改（v1.1：chmod 可选「应用到目录内全部内容」递归，D-17；chown 仍仅作用于目标自身）、压缩/解压（含 zip slip 防护）、回收站列表/还原/清空；v1.2：为进程内受信模块提供「目录移入回收站」能力（被依赖契约 TrashIntake，§4.3；回收站条目带来源标记）；**v1.3：目录内文件搜索（§4.2.4）、路径输入跳转解析（§4.2.4）、文件版本历史（列表/内容/恢复/设置，§4.4）、磁盘配额（配置/统计/告警，§4.5）** |
| 本模块不做（接口边界） | ① ~~磁盘配额、编辑器版本历史/协同、目录打包下载、断点续传、回收站自动清理~~ **v1.3 部分翻转**：面板级目录配额（软配额）与文件版本历史已纳入（§4.4/§4.5）；仍不做——**文件系统级硬配额**（ext4 quota / xfs_quota / btrfs qgroup，二期按发行版能力评估）、配额超限硬阻断写入、配额告警接入监控通知渠道、实时协同编辑、版本外置归档/压缩、非编辑保存通道的版本留存、全文内容检索与文件索引；~~目录打包下载、断点续传、回收站自动清理仍为二期~~ **v1.4 补登（v0.8.0 已落码，用户 2026-12-21 确认归 B5 文档同步）**：三者均已纳入并登记接口——目录打包下载（§4.2.4 / D-26）、断点续传状态查询（§4.2.4 / D-26）、回收站自动清理设置（§4.1.4 / D-26）；仍不做——全文内容检索与文件索引、文件系统级硬配额、配额超限硬阻断、实时协同编辑；② ~~路径输入跳转——不做~~ **v1.3 翻转**：路径输入跳转纳入（限受管根、经 R-04，§4.2.4）；③ 系统用户/组的管理（创建/删除系统账号）——本模块只读系统实况供 chown 候选；④ 面板页面外壳与导航——归 panel-core；⑤ 认证/鉴权/审计本体——复用 account-auth 中间件与 AuditService.Record（本模块仅声明依赖）；⑥ 面板外（shell 等）对文件与 `.dougong-trash/` 的直接改动——不在治理范围（列表按实况对账，PRD N2）；⑦ v1.2：对进程内调用方不做会话/角色校验与路径范围（fs_path_scope）校验——调用方是进程内受信模块而非浏览器，操作者权限与「该目录是否归它管、是否允许删」由调用方负责，本契约只做结构性校验（D-18）；经此能力入站的目录与回收站不在同一文件系统时拒绝、不复制（D-20）；⑧ **v1.4：原 v0.8 已落码但未登记的 4 条路由（archive-download / chunk-status / trash/cleanup ×2）已在 v1.4 补登（D-26），文档口径接口数 36→40（v1.3 基线 22 + v1.3 新增 14 + v1.4 补登 4 = 40）** |
| 与存储的关系 | SQLite 单文件（与 account-auth 同库）；trash_entry 表 + fs_path_scope 单行表（5.3）；file_entry 为文件系统实时投影不落库（kb 拍板）；v1.2：trash_entry +source/+source_ref 两列（迁移 026，ADD COLUMN 型），无新表；**v1.3：+file_version / file_version_setting（迁移 044）、+dir_quota / dir_quota_alert（迁移 045）四张新表（均纯建新表）；版本内容文件存 `{面板数据目录}/file-versions/`（文件系统载体，不入受管根）；file_entry 仍不落库** |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | 路径寻址与两步校验：全部携带路径的接口先经 PathScopeGuard（EvalSymlinks 解析真实路径 → 受管根前缀 → 排除清单），校验通过后**以真实路径执行**；任何一步不通过返回 FILE_002 并明确提示越界原因；校验机制为全接口强制前置，无白名单旁路 | R-04 强制前置（PRD FR-01）；越界拒绝不记审计（R-03 语义为变更留痕，PRD 第五部分口径）。解压场景延伸为逐条目校验（D-07） |
| D-02 | 受管根配置载体=**fs_path_scope 单行表**（非配置文件）：修改与审计**同事务**落库，事务提交后刷新进程内内存副本，对后续请求即予生效 | 与 account-auth D-10（会话策略=配置文件重启生效）的差异点：本配置有「修改即生效」业务要求（PRD FR-02/D1 BA 2.1.1.2），配置文件需热加载复杂度高；单行表沿 panel_config/init_state 单例先例。**关闭 prd-file-manager.md 待对齐-1** |
| D-03 | 目录浏览与回收站列表**全量返回不分页**：目录按 sort（name\|size\|mtime，默认 name）+order（asc\|desc，默认 asc）服务端排序；回收站按 deleted_at 倒序固定 | 单目录条目数十至数千条量级（PRD N1）、回收站为低频删除积累（PRD 第七部分）；全量返回免分页往返；视图刷新=按需拉取（操作响应内附刷新语义，D4 定呈现节奏，service-mgmt D-03 同口径）。**关闭 prd-file-manager.md 待对齐-6/-7** |
| D-04 | 分块参数拍板：**单请求直传上限=分块大小=5MiB**（超限返回 FILE_011 提示走分块）；分块接口三段式 chunk-init/chunk/chunk-complete；分块必须带 uploadId+index+total，complete 时校验累计大小=totalSize 后按 index 序合并、rename 原子落盘 | D0 建议 5MB 采纳为定值（编译期常量）；断点续传二期（OUT-4），任务中断即作废。**关闭 prd-file-manager.md 待对齐-3** |
| D-05 | 在线编辑**大小上限 1MiB**（全量加载内存安全边界）；可编辑性检测=前 8KB 空字节（\0）检测 + UTF-8 有效性探测，二进制或超限返回 FILE_006 并提示下载后本地处理 | PRD FR-08/待对齐-4；无版本历史（OUT-2），保存为全量覆盖写、最后写者胜（无乐观锁，PRD N2 口径）。**关闭 prd-file-manager.md 待对齐-4** |
| D-06 | **权限修改不提供递归**：chmod/chown 仅作用于目标条目自身，目录不做子树递归 → **v1.1 修订（D0 报告 B4，rule_changed）**：chmod 增可选递归参数 `recursive`（缺省 false——缺省行为与 v1.0 完全一致；true 时作用于目录内全部内容，规则见 D-17）；chown 维持不递归 | 递归改权限为高危不可逆放大操作，D0/D1 IN 未列（PRD 待对齐-5）；从紧把握，如需属二期扩展 → v1.1 按用户选定纳入（默认关 + 仅目录 + 上限预检 + 不跟随符号链接四重约束，D-17）。**关闭 prd-file-manager.md 待对齐-5**（状态回填于 prd v1.1） |
| D-07 | 冲突决策=**onConflict 请求参数**（`ask`（默认）\|`overwrite`\|`skip`；还原为 `ask`\|`overwrite`）：ask 时服务端先做**全量冲突预检**，任一冲突即返回 FILE_005（data.conflicts[] 清单）且**零落盘**（预检在先=天然整体回滚）；overwrite/skip 直接执行；「放弃」=客户端不再重发 | 上传/移动/解压冲突显式决策（D1 解释性决策）；解压逐条目越界（zip slip）同为全量预检（FILE_009 整体失败不落盘，PRD FR-15「整体失败回滚」的落法）。**关闭 prd-file-manager.md 待对齐-2** |
| D-08 | 下载审计 category=**security**（audit_action）：文件内容离开系统属数据取出，对齐 account-auth `audit_exported` 归 security 先例（解释性决策，D1 FL 附录B） | 只读角色禁下载（ADR-018）的同一安全语义在审计侧的表达；其余变更类操作 category=change |
| D-09 | **操作与审计非同事务**（文件系统操作）：动作在文件系统侧（非 SQLite 事务域），完成后经 AuditService.Record 独立写入，失败重试一次、仍失败记面板运行日志兜底（service-mgmt D-06 同口径）；**例外**：fs_path_scope 修改与审计同事务（均在 SQLite，D-02）；trash 入站登记与删除审计同事务（均在 SQLite，D-15） | account-auth I-05「同事务」前提是变更落 SQLite；文件系统动作不可回滚，强一致不可达成——如实降级并显式声明 |
| D-10 | 分块上传任务为**进程内内存态**（uploadId→任务 map + 临时分块目录），1 小时无活动自动作废清理；面板重启全部任务作废（客户端整任务重传） | 断点续传二期（OUT-4）；分块任务为过程数据 P7（PRD 第九部分），不落库 |
| D-11 | 混合模式（MIXED）声明：全部对象实际为自管（数据源=本机文件系统，无外部同步源，R-09），不设 manage_mode 字段，权限管控按角色区分（ADR-018） | 分册 Step 2 默认混合模式；本模块无托管侧 |
| D-12 | trash_entry 冗余 operator_name 快照（对齐 account-auth D-06）：面板用户删除后回收站记录仍可读；操作者仅作审计留痕，不作跨域聚合引用（domain-model.md 第五部分声明） | 数据溯源冗余策略 |
| D-13 | 重命名与压缩产物的同名冲突=**直接错误**（FILE_004），不提供覆盖决策 | 重命名误覆盖/压缩产物覆盖为意外损失，从紧把握（PRD FR-09/FR-14 未列覆盖语义）；上传/移动/解压的覆盖属操作者明确意图故走 D-07 决策流 |
| D-14 | 系统用户/组候选清单**每次请求实时读取**（读系统用户与组实况），无缓存、不落库 | 候选清单为下拉选项过程数据（P4，PRD 第九部分）；实时读取即最新实况（service-mgmt I-01 同口径）；本模块不做系统账号管理（1.2 边界） |
| D-15 | trash 内唯一标识子目录名=`{deletedAt 时间戳}-{8 字节随机串}`；入站=条目 rename 至 `.dougong-trash/{标识}` + trash_entry 落库**同一事务**；跨设备 EXDEV 降级为 copy+delete，降级事实记审计（detail.degraded=true），降级失败则整次删除失败、原条目不动 | D1 BA 2.3.1.1 落定方案；rename 与落库同事务保证「记录↔内容」一致性边界（domain-model.md trash_entry A1） |
| D-16 | 流式响应账：download/content 的错误必须发生在开流之前——校验链全部通过后才写响应头开流；开流后 IO 错误以截断流呈现、服务端日志兜底 | 通用 HTTP 约束（200 头已发不可改写 JSON），如实声明不做伪错误通道；审计仍按动作结果如实记录（D-09） |
| D-17 | **递归 chmod 规则（v1.1 新增，D0 报告 B4）**：`POST /files/entry/chmod` 增可选布尔参数 `recursive`（缺省 false——仅目标自身，行为与 v1.0 完全一致）；`recursive=true` 时：①**仅目录可递归**——目标真实路径非目录 → FILE_001（data.fields[{field:"recursive", message:"只有目录可以应用到目录内全部内容"}]）；②**先清点后执行**——执行前遍历子树清点条目数（不跟随符号链接；符号链接条目计入清点但不改），超过 `CHMOD_RECURSIVE_MAX_ENTRIES=50000` → FILE_011（data.reason 说明上限并建议分目录操作），**零变更整体拒绝**（预检在先=天然回滚，沿 D-07 口径）；③**不跟随符号链接**——子树内的符号链接条目一律跳过并计入 `skippedCount`（不改其指向的目标——防经符号链接改到受管根之外的对象，R-04 在递归场景的强制延伸；目标自身为符号链接时沿 D-01 以解析后的真实路径为目标）；④**应用顺序**——先目标目录自身（失败 → FILE_013，此时零子项变更），再按清点顺序逐项 chmod，文件与子目录使用同一 mode 值（与 `chmod -R mode dir` 语义一致，不区分文件/目录）；⑤**部分失败如实汇总**——子项失败（EPERM 等）不中断、不回滚（文件系统操作不可回滚，D-09），响应返回 `appliedCount/skippedCount/failedCount` 与至多 20 条 `failures[{path, reason}]`；遍历中遇不可读子目录 → 该子目录本身照常 chmod、其内容无法枚举计入 failures（reason=无法读取目录内容）；⑥**审计** file_chmod detail={mode, recursive, appliedCount, skippedCount, failedCount}（D-09 非同事务口径）；⑦chown 不提供递归（维持 OUT）。响应形状对非递归与递归统一（非递归：recursive=false, appliedCount=1, skippedCount=0, failedCount=0, failures=[]——additive） | 高危不可逆放大操作：默认关 + 仅目录 + 上限预检 + 不跟随符号链接四重约束把影响范围限定在「用户显式勾选的一个目录子树」；符号链接不跟随为安全硬约束（递归 chmod 若跟随链接可改写受管根外对象，等同路径逃逸）；「先目标自身、再子项」使最常见的失败（目标目录本身无权修改）发生在任何子项变更之前；不为文件/目录分别设 mode（如目录自动加执行位）——用户直接填写期望的 mode，面板不替用户改写语义 |
| D-18 | **被依赖契约「目录移入回收站」（v1.2 新增，TrashIntake，用户裁决 2026-11-30）**：本模块提供进程内接口 `TrashIntake { CheckTrashable(ctx, dirPath) error; TrashDirectory(ctx, TrashDirectoryRequest) (*TrashDirectoryResult, error) }`（完整签名见 §4.3；由本模块 Service 实现，main 装配期注入消费方），供进程内受信模块把其管理的一个绝对路径目录移入回收站并返回回收站条目标识与展示路径；首个消费方为 site-mgmt（删除站点时连网站根目录一起处理，api-site-mgmt.md D-25）。**安全边界**——调用方是进程内受信模块而非浏览器：**操作者权限校验与路径范围（fs_path_scope）的业务判断由调用方负责**（该目录确属其管理、其记录允许删除、发起者是管理员），本契约**不接会话、不进权限矩阵、不做受管根/排除目录校验**，只做结构性校验（预检与执行同一套、执行时重校）：①绝对路径且无 `..`/`.` 段；②存在；③是目录且**自身不是符号链接**（上级路径中的符号链接按真实路径解析，记录真实路径——与 D-01「以真实路径执行」同口径）；④不是受保护目录——文件系统根、系统关键目录清单 `TRASH_PROTECTED_DIRS`（精确匹配）、**面板自有目录清单 `PANEL_OWNED_DIRS`（装配期注入，Gate 1 防御性补强）本身及其上下级**、面板数据目录本身及其子目录、回收站目录本身/子目录/祖先；⑤不是挂载点；⑥与回收站目录在同一文件系统（D-20）。拒绝一律 `FILE_016 DIR_NOT_TRASHABLE`（data.reason 区分 protected / mount_point / cross_device / symlink）或既有 FILE_001/003/012，**零变更**。入站链路与 HTTP 删除共用 TrashService（标识生成 D-15、rename、同事务登记与补偿 I-01），条目同样可按既有流程还原/清空、遵循既有清理策略 | 用户选定「删除站点时勾选连网站根目录一起删，根目录移入文件管理的回收站」，与 ADR-021（文件删除进回收站）一致；路径范围判断不能放在本契约——站点根目录可位于受管根之外或排除目录内，而调用方有自己的权威依据（站点记录），本模块无从判断；但结构性保护必须由提供方把关：调用方传入错误路径（如把公共父目录当作站点根）的后果不可逆，受保护目录清单、挂载点与符号链接判定只有接触文件系统的一侧能可靠完成。**系统关键目录清单由本模块单方维护（`TRASH_PROTECTED_DIRS`，3.4）**；site-mgmt 只维护 `PANEL_OWNED_DIRS`（面板自有目录：nginx 配置根 / 面板数据目录及其 conf.backup·certs 子目录 / 证书验证目录 / 数据库工具程序目录，api-site-mgmt.md 3.4）——其原 PROTECTED_ROOT_PATHS 已移除（2026-11-30 用户裁决），两侧不再各持一份「系统关键目录」清单。**Gate 1 防御性补强（2026-11-30）**：`PANEL_OWNED_DIRS`（nginx 配置根 / 面板数据目录及其 conf.backup·certs 子目录 / 证书验证目录 / 数据库工具程序目录）在装配期注入本契约的保护集，使 TrashDirectory 对这些目录**也恒拒**（reason=protected），**不依赖调用方自觉**——当前唯一调用方 site-mgmt 会先自拒（cause=site_mgmt），但将来出现第二个调用方直接调用时同样被拦住；采用装配期注入而非本模块写死：清单取值随部署形态变化，其权威来源在 site-mgmt 侧（api-site-mgmt.md 3.4），本模块只负责拒绝 |
| D-19 | **来源标记与审计归属（v1.2 新增）**：trash_entry +`source`（TEXT NOT NULL DEFAULT 'file_manager'，取值域=本模块常量 `TRASH_ENTRY_SOURCES`：file_manager=本模块 HTTP 删除入站〔缺省值，调用方不得传〕、site_mgmt=站点管理删除站点时的根目录入站；新调用方须先登记编码）+`source_ref`（TEXT NULL，调用方给定的展示补充标识如站点主域名，≤255 字符）；回收站列表（GET /files/trash/list）items[] +source/+sourceRef，呈现「来源」列以便还原时识别「来自站点删除」。**审计归属**：①入站审计归本模块——与 trash_entry INSERT **同一事务**（I-01 不变），动作码复用 `file_deleted`（category=change，object_type=file_entry，object_id=真实路径），detail=`{source, sourceRef（有则记）, via:"in_process", trashId}`，操作者=调用方传入的发起者（nil=系统发起，operator_name 记 "system"）；②业务动作审计归调用方（如 site_deleted，detail 可含 rootTrashed/trashId——键名与 site-mgmt 实际使用一致，api-site-mgmt.md D-25）；两条记录互为补充（为什么删 / 文件去了哪里），不视为重复；③还原审计 `trash_restored` detail +source，清空审计不变 | 来源标记回答「回收站里这个目录是谁、为什么删的」——站点删除后站点记录不复存在，仅凭路径难以识别；用独立列而非塞进 operator_name：来源是条目属性，操作者是留痕快照（D-12），语义不同；入站审计必须留在提供方：文件系统侧的变更是本模块执行的，记录与审计同事务的一致性边界（I-01）是回收站可信的前提，交给调用方会在其审计失败时出现「无记录的文件变更」；复用 file_deleted 动作码而非新增：对文件系统而言这仍是一次「删除入站」，detail 的 via/source 已足以区分触发路径，避免审计动作码随调用方数量增长 |
| D-21 | **目录内文件搜索与路径解析（v1.3，⚠️A15）**：①`GET /files/entry/search`（admin+readonly）：`path` 起始目录（PathScopeGuard → FILE_002；存在/目录 FILE_003/FILE_012）；`q` 1~128 字符（AUTH_012 field=q），按**文件名子串不区分大小写**匹配；`recursive` 默认 true（可关=仅当前目录）；遍历不跟随符号链接（符号链接条目仅按自身名匹配，不进入其指向目录）、跳过排除目录与 `.dougong-trash/`；结果条目与 entry/list 同构（EntryItem）按路径升序；上限 `SEARCH_MAX_RESULTS=500` 与 `SEARCH_MAX_SCANNED=100000`，达限立即停止并返回 `truncated=true` 与 `scannedCount`（不静默截断、不虚构全量）；不读文件内容、不建索引。②`GET /files/entry/resolve`（admin+readonly）：`path` 绝对路径（FILE_001；含 `..`/相对路径拒绝）→ PathScopeGuard（FILE_002，词汇层越界先行不泄露存在性）→ 实况存在（FILE_003）；返回 `{requestedPath, path(真实路径), entryType(file\|directory), name, parentPath}`（符号链接按真实路径解析；目录跳转、文件定位父目录并高亮由前端完成） | ⚠️A15 设计默认；R-04 强制前置；不建索引（零台账）；上限防超大目录拖垮请求；两角色可用（ADR-018） |
| D-22 | **文件版本历史（v1.3，⚠️A13）**：①**触发**：仅 `POST /files/entry/content-save` 写回链路中留存写前内容为版本（读取当前目标文件旧字节；若目标存在且为常规文件且 ≤ `EDIT_SIZE_LIMIT`=1 MiB 才留存；其他覆盖写通道不留存且清理该路径旧历史：upload overwrite / unarchive overwrite / move overwrite / trash restore overwrite / create 覆盖等）；②**留存**：版本内容写 `{面板数据目录}/file-versions/{file_sha16}/{unixnano}-{rand8}.bin`（先写临时文件+rename；原子）+ `file_version` 行（id、file_path=真实路径、size、storage_relpath、operator_id/operator_name、created_at）；**快照/写文件/落库任一失败不阻断保存**——响应 `versionRecorded=false`，已写临时文件清理、记运行日志；成功响应 `versionRecorded=true` 且 `versionId`=本次留存（写前内容）的版本 id；③**裁剪**：每次留存后按 `file_version_setting` 裁剪——先按每文件保留 `keepPerFile`（默认 20，1~100）删最旧，再按全局总容量 `capacityBytes`（默认 536870912=512 MiB，64 MiB~10 GiB）删最旧（跨全部文件按 created_at, id 升序），**先删内容文件再删记录**；裁剪失败只记日志不阻断保存；④**恢复** `POST /files/version/restore {id}`：版本存在（FILE_018）→ 关联文件路径经 PathScopeGuard（FILE_002）→ 文件存在（FILE_003）→ 当前内容与目标版本内容相同（size 与字节比对）→ 零写回幂等成功（changed=false）；否则先把当前内容按②留存为新版本（失败则中止恢复、当前文件不动）→ 目标版本内容临时文件+rename 原子写回 → 审计 `file_version_restored`；响应 `{path, restoredVersionId, previousVersionId, changed, size, mtime}`；⑤**路径跟随与清理**：rename（单文件）/move（单文件与目录，按前缀 `file_path = newPrefix \| substr(file_path, len(oldPrefix)+1)` 同步更新）失败只记日志不阻断；delete 入回收站保留；trash purge / 回收站自动清理删除对应路径（或目录前缀）版本记录与内容文件；⑥**设置** `GET/POST /files/version/setting(-save)`：`keepPerFile` 1~100、`capacityBytes` 64 MiB~10 GiB（AUTH_012 字段级）；保存即按新设置裁剪并返回 `{keepPerFile, capacityBytes, usedBytes, versionCount, prunedCount}`；`file_version_setting` 单行由启动 EnsureSingleton 写入默认值（迁移 044 只含结构变更、无种子行）；⑦**权限**：列表/内容/恢复/设置均仅 admin（编辑能力延伸）；版本内容预览若含 NUL 或非 UTF-8 返回 `binary=true, content=""`（不截断不猜测）；版本内容无下载/导出接口 | ⚠️A13 设计默认；版本记录只增不流转（无状态机）；不阻断保存原则；路径跟随/清理钩子为跨接口内部行为（不改既有接口形状） |
| D-23 | **目录配额（v1.3，⚠️A14）**：`dir_quota` 聚合根 + `dir_quota_alert` 账本记录；**面板级软配额**：超限只告警、不阻断任何写入；**不做文件系统级硬配额**（ext4 quota / xfs_quota / btrfs qgroup 需挂载参数或专属工具且与不改造存量原则冲突，二期按发行版能力评估）；配额路径=真实路径（PathScopeGuard → FILE_002；存在/是目录 FILE_003/FILE_012；归一后唯一 → 重复 FILE_020）；`limitBytes` 1 MiB~10 TiB（1~1099511627776 字节）、`warnPercent` 1~99 默认 80、`enabled` 默认 true（AUTH_012 字段级）；编辑不可改路径；删除级联删告警记录；清单/告警/即时统计/预览两角色可看，新建/编辑/删除/刷新 admin；配额配置变更写审计 `quota_created/quota_updated/quota_deleted`；**手动刷新不写审计**（统计动作） | ⚠️A14 设计默认；软配额不阻断写入；配额目录唯一；配置变更审计 |
| D-24 | **配额评估与告警（v1.3，⚠️A14）**：①**统计口径** `WalkUsage(dir)`：递归遍历不跟随符号链接，累计字节数/文件数/目录数；遇到排除目录跳过（若配额目录本身位于排除目录内，创建时已被 FILE_002 拒绝）；**`.dougong-trash/` 在配额目录内时计入占用**（真实磁盘占用；搜索仍跳过）；单条目读取失败跳过并置 `partial=true`、记录 `lastError`；根目录不存在/越界/不是目录 → `unavailable` 带 reason（not_found / not_directory / out_of_scope / read_error / timeout）；②**触发**：后台 `QuotaEvaluator` 每 `QUOTA_EVAL_INTERVAL=5m` 评估全部启用配额（启动后 1 分钟首轮；单配额单次超时 `QUOTA_EVAL_TIMEOUT=60s`）；管理员 `POST /files/quota/refresh {id}` 同步评估该配额；新建/编辑后不阻塞请求、由后台下一轮评估（新建响应 `status=null` 待统计）；同配额评估串行互斥（内存锁，手动刷新与后台不并发写告警）；③**状态判定**：`unavailable` ＞ `exceeded`（usedBytes ≥ limitBytes）＞ `warning`（usedBytes*100 ≥ limitBytes*warnPercent）＞ `ok`；状态可为 `null`（尚未评估）；④**告警记录**：仅**状态跃迁**追加 `dir_quota_alert`（级别 warning / exceeded / recovered）：前一已评估状态为 ok（或 null 视为 ok）→warning/exceeded、warning→exceeded、exceeded→warning、warning/exceeded→ok 时记录（`{null,unavailable}`→warning/exceeded 视为进入并记录）；unavailable 与 ok/warning/exceeded 之间的变化不产生告警记录（仅更新 last_status 与 last_error）；每次插入后全局裁剪至最近 `QUOTA_ALERT_KEEP=200` 条；⑤**即时统计** `GET /files/quota/usage?path=`：任意受管根目录实时统计（不落库、不告警，响应 `{path, usedBytes, fileCount, dirCount, partial, generatedAt}`）；超时/读取失败如实标注；⑥**响应形状**：配额项 `{id, path, limitBytes, warnPercent, enabled, status(quota_status\|null), usedBytes, fileCount, dirCount, usedPercent, partial, lastError, lastEvaluatedAt, createdAt, updatedAt}`；告警项 `{id, quotaId, path, level, usedBytes, limitBytes, usedPercent, createdAt}` | ⚠️A14 设计默认；状态为统计派生结论（非状态机）；仅跃迁告警防刷屏；软配额不阻断写入 |
| D-25 | **权限、审计与边界（v1.3）**：①**权限**：search/resolve 两角色（查看类，ADR-018）；version 全部接口（list/content/restore/setting/setting-save）与 quota 写接口（create/update/delete/refresh）admin 专属；quota/list、quota/usage、quota/alert-list 两角色可看；②**审计**：`file_version_restored`（change，detail={path, versionId, previousVersionId, size}）、`file_version_setting_updated`（change，detail={keepPerFile, capacityBytes, prunedCount}）、`quota_created`（change，detail={id, path, limitBytes, warnPercent, enabled}）、`quota_updated`（change，detail={id, changed[], limitBytes?, warnPercent?, enabled?}）、`quota_deleted`（change，detail={id, path}）——新 5 码登记 api-account-auth.md §3.4 字典 v2.11；③**新错误码** FILE_018 VERSION_NOT_FOUND / FILE_019 QUOTA_NOT_FOUND / FILE_020 QUOTA_EXISTS（模块错误码 16→19；代码既有 FILE_017 ARCHIVE_DOWNLOAD_LIMIT 已随 v1.4 补登）；④**零新跨模块契约**：配额告警不接入监控通知渠道（OUT-12）；TrashIntake 不变 | 与既有 D-09 审计非同事务口径一致（文件系统侧降级）；查看类不审计；版本/配额仅本模块内持久化 |
| D-26 | **v0.8.0 已发布能力补登（v1.4，D0 §1.2「文档同步欠账」）**：①**目录打包下载** `GET /files/entry/archive-download`（query `path`，缺省=受管根）：PathScopeGuard → 存在/为目录（FILE_003/FILE_012）；递归清点文件数与未压缩总量（不跟随符号链接、符号链接条目跳过；排除目录与越界子路径整支跳过；`.dougong-upload-*` 分块临时目录跳过），文件数上限 `ARCHIVE_DOWNLOAD_MAX_FILES=10000`、未压缩总量上限 `ARCHIVE_DOWNLOAD_MAX_BYTES=1GiB`，越限 → FILE_017（data.reason 写明哪一项超限与上限，**开流前返回、零字节**）；清点通过才开流：200 + `Content-Disposition: attachment; filename="{目录名}.tar.gz"`（受管根为 `/` 时 `files.tar.gz`）+ `Content-Type: application/gzip`，流式 tar.gz；审计 `file_downloaded`（security，成功 detail={archiveDownload:true, format:"tar.gz", entries}，校验通过前的业务失败亦记 failure，越界 FILE_002 不记审计）；权限 `file.download`（敏感可授予，内置 admin；readonly 无）。②**大文件断点续传**：分块任务保留期 `CHUNK_TASK_TTL=24h`（自最后活动起算；面板重启任务全作废）；`GET /files/upload/chunk-status?uploadId=` 返回 `{uploadId, fileName, dir, totalSize, totalChunks, received[]}`（received 为已收到块序号升序数组、无块为 `[]`）；uploadId 为空、任务不存在、已合并或已过期 → FILE_010；查询不刷新最后活动时间、不写审计；前端用本地记录的同 uploadId 查已收块并跳过后续续传（chunk-init → chunk 循环 → chunk-complete 契约不变）。③**回收站自动清理**：单行配置表 `trash_cleanup`（迁移 031，id=1，enabled 默认 0 关，retain_days 默认 7、合法 1~90，updated_at；迁移含种子行）；`GET /files/trash/cleanup`（两角色）→ `{enabled, retainDays}`；`POST /files/trash/cleanup/update`（admin+CSRF）req `{enabled, retainDays}`：retainDays 越界 → FILE_001 data.fields[{field:"retainDays"}]（"保留天数须在 1 到 90 之间"），DB 错误 → FILE_013 data.reason=db_error；关闭时仍保存天数；成功/失败均记审计 `trash_cleanup_updated`（change，object_type=trash_entry，object_id="cleanup"，detail={enabled, retainDays}）；后台 `TrashCleanupSweeper` 启动先跑一轮、之后每 24h（main wg 编排、ctx 取消退出），仅 enabled=true 时删除 `deleted_at` 早于 now−retainDays 的在站条目（逐条删 `.dougong-trash/` 内容 + DELETE 记录，单条失败继续并记日志），同步清理对应路径版本（D-22 ⑤）；不碰已还原记录；**自动清理不记审计（后台机制）** | 三者均为 v0.8.0 已发布能力（CHANGELOG v0.8.0「文件」节），本版按「以现有代码和已发布版本为准」补登，不改变既有语义；④打包下载沿用 D-16 流式响应账与 D-08 security 审计；⑤续传状态查询为分块 D-10 的只读观察面（内存任务态）；⑥自动清理为独立单行配置（非聚合根、无状态机），清理动作沿用 trash purge 语义但不写审计——列入待复核（是否补记审计） |
| D-20 | **跨文件系统：拒绝、不复制（v1.2 新增，本契约裁定）**：经 TrashIntake 入站的目录与回收站目录（受管根下 `.dougong-trash/`）不在同一文件系统时返回 FILE_016 reason=cross_device，**不做「复制后删除」降级**（HTTP 删除路径的 D-15 降级行为不变）。调用方可经 CheckTrashable 在删除确认前得知并呈现（如提示把文件管理的受管根调整到站点根所在磁盘——回收站随受管根落在同一文件系统，即可改名入站） | 站点根目录体量不可预期（日志、上传、依赖目录可达数 GB）：同步请求内的跨盘复制耗时与占用不可控，且默认回收站位于系统盘，复制可能挤满系统盘；现有 D-15 降级实现为非原子复制（不响应取消、失败时不清理回收站内的不完整副本——现状取证见 §4.3 末注），不适合承载业务模块的级联步骤；拒绝发生在任何变更之前且带明确原因，调用方可在预检阶段就让操作者知情；HTTP 路径维持 D-15 是因为那里由操作者直接执行文件操作、可见结果。是否在本契约放开「有界大小的跨盘复制」待后续按实机反馈再议 |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|---------------|--------|-------------|
| trash_entry（主数据类子形态：生命周期状态机，非流程流转） | file_entry（实体，文件系统实时投影不落库）、受管根配置（域级单例配置实体，落 fs_path_scope） | —（分块上传为单任务过程，入站登记为删除动作同步链路，domain-model.md 第四部分声明） | 无（**v1.2 起不再是消费终模块**——对外提供进程内被依赖契约 TrashIntake〔4.3〕；trash_entry.operator_name 为审计留痕快照、source/source_ref 为来源标记，均非聚合引用）；**v1.4：域级单行配置实体 trash_cleanup（落 trash_cleanup 表，迁移 031；非聚合根，D-26③）** |
| **file_version（v1.3，无状态机：只增版本快照记录）** | file_version_setting（域级单例配置实体，落 file_version_setting 单行表） | —（留存/裁剪为保存同步链路；domain-model.md 第四部分声明） | 无 |
| **dir_quota（v1.3，无状态机：配额定义 + 最近评估结论）** | dir_quota_alert（1:N 隶属本聚合的只增告警记录，落 dir_quota_alert 表） | —（后台定时评估为机制链路，无独立调度子流程；domain-model.md 第四部分声明） | 无（配额告警不接入监控通知渠道） |

无领域事件与 MQ（单机单体，R-09；审计为进程内 OHS 出站调用，D-09）。

**功能类型判定**（分册 Step 1）：聚合根 trash_entry 存在、由本模块管理且有写操作（还原/清空）、状态为**数据生命周期**（in_trash → restored/purged，非流程流转、无审批）→ **主数据类子形态**；模块整体为「主数据型聚合根 + 工具类文件动作集合」的混合形态——无 CRUD+options 对外 HTTP 服务（v1.2 起另有进程内被依赖契约 TrashIntake，1.5/4.3）、无审批子流程。据此裁剪：第 2 章不适用（单聚合根）、4.1.2 状态模型按 trash_entry 状态机填写、4.2 按领域对象组织（file_entry 无状态机，service-mgmt 同构处理）、第 5 章必填（有 DDL）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | 全部接口位于 Cookie 会话后（R-02，AuthRequired）；查看两角色同等（含回收站列表）、变更与下载 admin 专属（ADR-018，RequirePerm（权限键见 3.3）+ AUTH_008 边界拒绝）；写接口 CSRF（R-02，CsrfGuard）；审计写入 AuditService.Record（R-03，D-09 降级语义与两处同事务例外） |
| panel-core | 消费其 HTTP 骨架 | `/files` 路由组挂载；入口面/外壳归 panel-core（R-10） |
| 本机文件系统 | 数据源与动作通道 | files 适配器（安全路径层，R-04 技术规约）+ FSGateway 包装（4.3.5）；路径逃逸测试为 M2 验收硬项（D0 §2）；非外部业务系统对接，无 ACL 必要（R-09 零外呼） |
| 本机系统账号实况 | 只读数据源 | chown 候选清单实时读取（D-14）；不做系统账号管理（1.2 边界） |
| 前端文件管理页 | HTTP 消费方 | **v1.4 经 40 个文档口径 HTTP 接口消费（5.1；含 v1.4 补登的 4 条 v0.8.0 路由）**；本模块无其他 HTTP 消费方 |
| **site-mgmt（站点管理，v1.2）** | **被消费（进程内契约提供）** | **本模块提供 TrashIntake（§4.3/D-18~D-20）**：删除站点时把站点根目录移入回收站——结构性校验、入站登记、来源标记与入站审计由本模块承载；站点记录、操作者权限与「根目录是否允许删除」的业务判断在 site-mgmt（api-site-mgmt.md D-25）；单向依赖 site-mgmt → file-manager |

> 跨聚合根设计（第 2 章）：不适用——本模块单聚合根（trash_entry），无跨聚合根约束/编排（裁剪矩阵第 2 章「仅多聚合根模块」）；file_entry/受管根配置为无守门域内对象（domain-model.md 第一部分判定），对象级约束以不变量形式列于 4.1/4.2。

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/files/{resource}/{action}` 三段式；资源单数（path-scope/entry/upload/trash/system-accounts）；**既有偏差登记（不改）**：`POST /files/trash/cleanup/update` 为 v0.8.0 已发布路径，四段式，作为永久例外保留（沿 monitoring v1.5 3.1 先例） |
| HTTP 方法 | 读=GET，写=POST（面板内部契约，account-auth D-07 同一约定）；下载为 GET 文件流 |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`；code=0 成功，非 0 见 3.4 错误码（与 account-auth D-07 同一契约）；下载/内容读取的流式成功为 200 + 文件流（校验先行，通过后才开流，D-16） |
| 时间格式 | ISO-8601 UTC（公共约定） |
| 认证 | 复用 account-auth：HttpOnly Cookie `dg_session`（AuthRequired） |
| CSRF | 全部 POST 动作须带 `X-CSRF-Token` 头（R-02，CsrfGuard）；GET 豁免 |
| 中间件链 | AuthRequired → CsrfGuard（POST）→ RequirePerm（权限键见 3.3；按接口，3.3 矩阵）→ PathScopeGuard（携带路径参数的接口，D-01） |
| 用户类型标注 | 查看接口（entry/list、trash/list、**v1.3：entry/search、entry/resolve、quota/list、quota/usage、quota/alert-list**）：admin+readonly（ADR-018 全可看）；全部写接口、下载/编辑读取、**v1.3：version/* 全部与 quota/create·update·delete·refresh**：admin（readonly 无界面入口 + 越界 AUTH_008 全局边界拒绝）；白名单配置读写：admin（安全配置，FL readonly 章无此功能） |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 | 框架 | AuthRequired/CsrfGuard/RequirePerm 注册顺序见 3.1；不得自建会话解析与角色判定 |
| account-auth AuditService.Record | OHS | 操作审计经其写入（R-03）；文件系统操作失败重试一次后日志兜底（D-09），不得自建审计表 |
| files 适配器（安全路径层）+ 本机文件系统 | 数据源与动作通道 | 全部路径先 EvalSymlinks 解析真实路径再白名单校验（R-04/D-01）；以真实路径执行；fs 通道错误归一 FILE_013；路径逃逸测试 M2 验收硬项 |
| panel-core | 框架 | 路由组挂载 `/files`；不得越界承载业务逻辑 |
| SQLite | 存储 | trash_entry/fs_path_scope 两表（5.3）；单连接写串行；D-09/D-12/D-15 事务语义 |
| 面板数据目录（v1.2） | 装配期注入的受保护路径 | 被依赖契约 TrashIntake 以其真实路径判定「面板数据目录本身及其子目录」为受保护目录（D-18）；本模块不读取、不写入该目录，仅作路径比对 |
| site-mgmt（v1.2，消费方） | 进程内契约消费方 | 经 main 装配获得 TrashIntake；调用方义务见 4.3（传入自己记录中的目录与发起者身份；自行完成权限校验与路径范围判断；未登记的来源编码被拒） |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举）；本模块无访客可达面（全部位于登录会话后）。

**接口权限矩阵**：

| 接口 | admin | readonly | CSRF |
|------|-------|----------|------|
| GET /files/path-scope/get | ✓ | ✗（安全配置，readonly 无入口） | —（GET） |
| POST /files/path-scope/update | ✓ | ✗（同上） | ✓ |
| GET /files/entry/list | ✓ | ✓（ADR-018 全可看） | —（GET） |
| POST /files/entry/upload | ✓ | ✗（ADR-018 禁上传） | ✓ |
| POST /files/upload/chunk-init / chunk / chunk-complete | ✓ | ✗（同上） | ✓ |
| GET /files/entry/download | ✓ | ✗（ADR-018 禁下载） | —（GET 只读） |
| GET /files/entry/content | ✓ | ✗（编辑前置读取，ADR-018 禁变更） | —（GET 只读） |
| POST /files/entry/content-save | ✓ | ✗（ADR-018 禁变更） | ✓ |
| POST /files/entry/create / rename / move / delete | ✓ | ✗（无界面入口 + AUTH_008 边界拒绝） | ✓ |
| POST /files/entry/chmod / chown | ✓ | ✗（同上） | ✓ |
| GET /files/system-accounts/list | ✓ | ✗（chown 候选数据源，随写接口 admin） | —（GET） |
| POST /files/entry/archive / unarchive | ✓ | ✗（同上） | ✓ |
| GET /files/trash/list | ✓ | ✓（ADR-018 全可看） | —（GET） |
| POST /files/trash/restore / purge | ✓ | ✗（ADR-018 禁变更） | ✓ |
| GET /files/entry/search（v1.3） | ✓ | ✓（查看类） | —（GET） |
| GET /files/entry/resolve（v1.3） | ✓ | ✓（查看类） | —（GET） |
| GET /files/version/list · GET /files/version/content（v1.3） | ✓ | ✗（编辑能力延伸，readonly 无入口） | —（GET） |
| POST /files/version/restore · POST /files/version/setting-save（v1.3） | ✓ | ✗（同上） | ✓ |
| GET /files/version/setting（v1.3） | ✓ | ✗（同上） | —（GET） |
| GET /files/quota/list · GET /files/quota/usage · GET /files/quota/alert-list（v1.3） | ✓ | ✓（查看类） | —（GET） |
| POST /files/quota/create / update / delete / refresh（v1.3） | ✓ | ✗（ADR-018 禁变更） | ✓ |
| GET /files/entry/archive-download（v1.4 补登） | ✓（file.download） | ✗（数据取出，内置 readonly 无 file.download） | —（GET） |
| GET /files/upload/chunk-status（v1.4 补登） | ✓（file.manage） | ✗（上传类管理读，随写组） | —（GET） |
| GET /files/trash/cleanup（v1.4 补登） | ✓（file.view） | ✓（查看类，ADR-018 全可看） | —（GET） |
| POST /files/trash/cleanup/update（v1.4 补登） | ✓（file.manage） | ✗（ADR-018 禁变更） | ✓ |

数据权限规则：无行级隔离——目录内容与回收站列表两角色可见集完全一致（含隐藏条目全量呈现，D1 解释性决策）；角色差异仅体现在写接口与下载/编辑读取。readonly 越界由全局中间件拦截返回 AUTH_008（附边界原因），接口层不自建权限分支。

**权限键映射（v1.4 补登，对齐 account-auth v2.12 §D 与 B4 落码现况）**：本模块路由守卫全部使用 `RequirePerm`——读组两角色 `file.view`（entry/list、entry/search、entry/resolve、quota/list、quota/usage、quota/alert-list、trash/list、trash/cleanup）；下载/内容读取组 `file.download`（敏感可授予，内置 admin 持有、readonly 无：entry/download、entry/archive-download、entry/content、version/content）；管理读组与全部写接口 `file.manage`（path-scope/get、system-accounts/list、upload/chunk-status、version/list、version/setting、path-scope/update、entry/upload、upload/chunk-*、entry/content-save、entry/create·rename·move·delete·chmod·chown·archive·unarchive、trash/restore·purge、trash/cleanup/update、version/restore、version/setting-save、quota/create·update·delete·refresh）。内置 admin/readonly 判定结果与既有角色矩阵逐项一致（上表 admin/readonly 列即内置角色视角）；自定义角色持 `file.view` 可见只读面、另授 `file.manage` 可写、另授 `file.download` 可下载。

**进程内契约（v1.2）**：被依赖契约 TrashIntake（4.3）无 HTTP 入口、不进权限矩阵与 CSRF 链——调用方为进程内受信模块，「变更类动作仅管理员」（ADR-018）由调用方在其自身的接口层校验；本契约以调用方传入的发起者身份留痕（trash_entry.operator_* 与入站审计）。

### 3.4 公共规范

**错误码**（FILE_ 前缀为本模块新增 **20 个**：v1.0 定 15 个，v1.2 +FILE_016〔仅进程内契约返回〕，**v1.4 补登 +FILE_017**，**v1.3 +FILE_018~020**；鉴权/CSRF/越界/字段级校验复用 account-auth 码族）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| FILE_001 | INVALID_PATH | 参数错误 | 路径形态非法（须为绝对路径且不含非法段）——非绝对路径/含非法段拒绝（R-14） |
| FILE_002 | PATH_OUT_OF_SCOPE | 拒绝 | 路径越界：不在受管根内或命中排除目录——R-04/D-01，data.reason 注明两类之一 |
| FILE_003 | ENTRY_NOT_FOUND | 拒绝 | 目标条目不存在（已删除/路径错误，实况校验） |
| FILE_004 | ENTRY_EXISTS | 拒绝 | 目标已存在且该操作不支持覆盖（新建/重命名/压缩产物，D-13） |
| FILE_005 | CONFLICT_DETECTED | 待决策 | 检测到同名冲突，请携带决策（overwrite/skip）重试——onConflict=ask 预检发现同名冲突；data.conflicts[] 逐项给出；**零落盘**（D-07），携带决策重发 |
| FILE_006 | NOT_EDITABLE | 拒绝 | 该文件不支持在线编辑（二进制），请下载后本地处理——不可在线编辑：二进制（空字节/UTF-8 探测）或超 1MiB（D-05），提示下载后本地处理 |
| FILE_007 | INVALID_NAME | 参数错误 | 名称非法（不能为空、含路径分隔符或保留名）——含路径分隔符/空/保留名拒绝（R-14） |
| FILE_008 | INVALID_ARCHIVE_FORMAT | 参数错误 | 压缩格式非法（仅支持 tar/tar.gz/zip）——format 不在 archive_format 取值内 |
| FILE_009 | ARCHIVE_ENTRY_UNSAFE | 拒绝 | 压缩包内条目路径不安全（zip slip），已整体拒绝解压——解压条目越界（zip slip，R-04 归档延伸）；全量预检失败**整体不落盘**（D-07） |
| FILE_010 | CHUNK_INVALID | 参数错误 | 分块上传参数非法（任务无效、序号越界或重复）——分块非法：uploadId 无效/已作废、index 越界、与 total 不一致（D-04/D-10） |
| FILE_011 | TOO_LARGE | 参数错误 | 文件超出大小上限（直传单文件 5MiB、编辑 1MiB）——超限：直传单文件>5MiB（提示走分块，D-04）或编辑内容>1MiB（D-05）；**v1.1 扩：递归 chmod 清点条目数 >50000（D-17，零变更整体拒绝，data.reason 说明上限并建议分目录操作）** |
| FILE_012 | NOT_A_DIRECTORY | 拒绝 | 目标目录不存在或不是目录（上传/移动/解压目标） |
| FILE_013 | FILESYSTEM_ERROR | 操作失败 | 文件系统错误（磁盘满/权限不足/EXDEV 降级失败/IO 错误），data.reason |
| FILE_014 | TRASH_ENTRY_NOT_FOUND | 拒绝 | 回收站条目不存在或已不在站内（已还原/已清空/面板外被清，FR-17 语义） |
| FILE_015 | INVALID_PERMISSION | 参数错误 | 权限位或属主候选非法——chmod 权限位非法（非 0~0777 八进制）/chown 候选不存在（D-14 实况校验） |
| FILE_016 | DIR_NOT_TRASHABLE | 拒绝 | 该目录不能移入回收站——**v1.2 新增**：目录不满足移入回收站的条件——仅进程内契约 TrashIntake 返回（§4.3/D-18），不经本模块 HTTP 接口产生；调用方按 data.reason 映射为自身提示（reason 取值：protected=文件系统根/系统关键目录/面板数据目录/回收站目录及其祖先；mount_point=挂载点；cross_device=与回收站不在同一文件系统〔D-20〕；symlink=目录自身为符号链接）；拒绝时零变更 |
| FILE_017 | ARCHIVE_DOWNLOAD_LIMIT | 参数错误（拒绝） | 目录超出打包下载上限（v0.8.0 落码，v1.4 补登）：目录内文件数 >10000 或未压缩总量 >1GiB；**开流前返回、零字节**；data.reason 写明超限项与上限 |
| FILE_018 | VERSION_NOT_FOUND | 拒绝 | 文件版本不存在，或版本内容文件已缺失（v1.3 新增，D-22；`/files/version/content` 与 `/files/version/restore` 返回；不自动重建、不虚构内容） |
| FILE_019 | QUOTA_NOT_FOUND | 拒绝 | 目录配额不存在（v1.3 新增，D-23；`/files/quota/update` / `delete` / `refresh` 按 id 寻址不到时返回） |
| FILE_020 | QUOTA_EXISTS | 参数冲突 | 该目录已设置配额（v1.3 新增，D-23；`/files/quota/create` 的真实路径与既有配额重复时返回；data.path 给出已存在配额的目录路径） |
| AUTH_001/002 | （复用） | 401 | 未登录/会话过期——中间件归 account-auth |
| AUTH_003 | （复用） | 403 | CSRF 校验失败（POST 动作） |
| AUTH_008 | （复用）FORBIDDEN | 拒绝 | readonly 越界，附边界原因（ADR-018） |

**枚举**（均在 workspace/01-solution/04-business-enum.md 定义；archive_format/trash_entry_status/file_type 为 D2 定稿；**v1.3 +quota_status / quota_alert_level 本模块 D2 定稿入池**）：

| 枚举标识 | 取值 | 用途 |
|---------|------|------|
| archive_format | tar \| tar.gz \| zip | 压缩格式三选一（archive 请求参数 + unarchive 支持格式，FR-14/15） |
| trash_entry_status | in_trash \| restored \| purged | 回收站条目状态（trash/list 仅列 in_trash；restored/purged 终态不出现，FR-17/第六部分状态机） |
| file_type | file \| directory \| symlink | 目录条目类型（entry/list、entry/search 响应 entryType，FR-03/FR-21） |
| **quota_status（v1.3）** | ok \| warning \| exceeded \| unavailable | 目录配额最近评估状态（quota/list、quota/refresh 条目 `status`；`null`=尚未评估；统计派生结论非状态机，D-24） |
| **quota_alert_level（v1.3）** | warning \| exceeded \| recovered | 配额告警记录级别（quota/alert-list 条目 `level`；仅状态跃迁产生，D-24） |
| panel_role | admin \| readonly | 权限模型角色（引用，account-auth 定稿） |
| audit_action / audit_result | change \| security / success \| failure | 操作审计类别与结果（引用；下载=security，D-08） |

**业务常量**（审计细粒度动作码，非枚举池条目）：`path_scope_updated / file_uploaded / file_downloaded / file_content_saved / file_created / file_renamed / file_moved / file_deleted / file_chmod / file_chown / file_archived / file_unarchived / trash_restored / trash_purged`（action 列存此码，category 见 4.x 各接口详情；object_type=`file_entry`/`trash_entry`/`fs_path_scope`，object_id=受管根内绝对路径或 trashId）；**v1.2：`file_deleted` 经进程内契约入站时 detail 增 `source`（来源编码）/ `sourceRef`（有则记）/ `via:"in_process"` / `trashId`，`trash_restored` 的 detail 增 `source`（还原时标明条目来自何处，D-19）**；**v1.3 新增 5 码（登记 api-account-auth.md §3.4 字典 v2.11）**：`file_version_restored`（change，object_type=file_entry，detail={path, versionId, previousVersionId, size}）、`file_version_setting_updated`（change，object_type=file_version_setting，detail={keepPerFile, capacityBytes, prunedCount}）、`quota_created`（change，object_type=dir_quota，detail={id, path, limitBytes, warnPercent, enabled}）、`quota_updated`（change，object_type=dir_quota，detail={id, changed[], limitBytes?, warnPercent?, enabled?}）、`quota_deleted`（change，object_type=dir_quota，detail={id, path}）；**配额手动刷新不写审计**（D-23/D-25）；**v1.4 补登：`trash_cleanup_updated`（change，object_type=trash_entry，object_id="cleanup"，detail={enabled, retainDays}；成功与失败均记；已登记 api-account-auth.md §3.4 字典（前端 AUDIT_ACTION_TEXT 已同步））**。

**业务常量**（操作参数与阈值，非枚举池条目）：

| 常量 | 值 | 说明 |
|------|-----|------|
| DIRECT_UPLOAD_LIMIT | 5MiB | 单请求直传单文件上限（D-04；超限 FILE_011 走分块） |
| UPLOAD_CHUNK_SIZE | 5MiB | 分块大小（D-04；编译期常量，D0 建议采纳） |
| CHUNK_TASK_TTL | **24h（v1.4 订正：v0.8.0 落码为 24 小时）** | 分块任务自最后活动起的作废时限（D-10；**断点续传见 D-26②**；原「1h / 断点续传二期」口径随 v0.8.0 落码作废） |
| EDIT_SIZE_LIMIT | 1MiB | 在线编辑大小上限（D-05） |
| EDIT_BINARY_PROBE | 前 8KB | 二进制检测窗口：空字节 + UTF-8 有效性探测（D-05） |
| SORT_FIELDS / ORDERS | name\|size\|mtime / asc\|desc | 目录排序参数取值域（接口参数，非业务枚举） |
| ON_CONFLICT | ask\|overwrite\|skip（还原为 ask\|overwrite） | 冲突决策参数取值域（D-07；ask 默认） |
| TRASH_DIR_NAME | `.dougong-trash/`（受管根下） | 单一回收站目录（R-17/ADR-021；标识子目录规则见 D-15） |
| CHMOD_RECURSIVE_MAX_ENTRIES（v1.1） | 50000 | 递归 chmod 单次可作用的子树条目数上限（含符号链接条目；不含目标自身）——超过即 FILE_011 零变更拒绝（D-17） |
| CHMOD_FAILURES_LIST_MAX（v1.1） | 20 | 递归 chmod 响应 failures[] 明细最多返回条数（failedCount 为总数，明细截断） |
| TRASH_PROTECTED_DIRS（v1.2） | `/` `/bin` `/boot` `/dev` `/etc` `/home` `/lib` `/lib64` `/media` `/mnt` `/opt` `/proc` `/root` `/run` `/sbin` `/snap` `/srv` `/sys` `/tmp` `/usr` `/var` | 被依赖契约 TrashIntake 拒绝的「文件系统根 + 系统关键目录」清单（真实路径精确匹配、非前缀，D-18）；**系统关键目录清单由本模块单方维护**——site-mgmt 只维护 PANEL_OWNED_DIRS（面板自有目录），其原 PROTECTED_ROOT_PATHS 已移除（api-site-mgmt.md 3.4，2026-11-30 用户裁决），本模块不依赖对侧清单；此外恒拒：面板数据目录本身及其子目录、回收站目录本身/子目录/祖先 |
| TRASH_ENTRY_SOURCES（v1.2） | file_manager \| site_mgmt | 回收站条目来源编码（trash_entry.source 取值域；本模块常量，非枚举池条目，D-19）：file_manager=本模块 HTTP 删除入站（缺省值，进程内调用方不得传）；site_mgmt=站点管理删除站点时的根目录入站；新调用方须先在本表登记编码 |
| PANEL_OWNED_DIRS（装配期注入，v1.2 Gate 1 补强） | nginx 配置根 `{conf_root}` / 面板数据目录及其 conf.backup·certs 子目录 / 证书验证目录 `/var/www/dougong-acme` / 数据库工具程序目录 `/var/www/dougong-tools` | 面板自有目录清单——TrashIntake 对其本身及其上下级恒拒（FILE_016 reason=protected），使保护不依赖调用方自觉；取值与 api-site-mgmt.md 3.4 同源（装配期由 main 注入，本模块不自行推断、不写死路径） |
| TRASH_SOURCE_REF_MAX（v1.2） | 255 | 来源补充标识 sourceRef 的最大字符数（超出 → FILE_001，D-19） |
| SEARCH_QUERY_MAX / SEARCH_MAX_RESULTS / SEARCH_MAX_SCANNED（v1.3） | 128 / 500 / 100000 | 搜索关键字最大字符数（AUTH_012 field=q）/ 结果条数上限 / 扫描条目数上限（达限 truncated=true，D-21） |
| VERSION_KEEP_DEFAULT / MIN / MAX（v1.3） | 20 / 1 / 100 | 每文件版本保留版数默认值（file_version_setting.keep_per_file）与可调范围（D-22） |
| VERSION_CAPACITY_DEFAULT / MIN / MAX（v1.3） | 536870912（512 MiB） / 67108864（64 MiB） / 10737418240（10 GiB） | 版本历史全局总容量上限默认值与可调范围（字节，D-22） |
| VERSION_STORAGE_DIR（v1.3） | `{面板数据目录}/file-versions/` | 版本内容存放根目录（不入受管根）；相对路径 `{file_sha16}/{unixnano}-{rand8}.bin`（D-22） |
| QUOTA_LIMIT_MIN / MAX（v1.3） | 1048576（1 MiB） / 1099511627776（10 TiB） | 配额容量上限 `limitBytes` 可调范围（字节，AUTH_012 字段级，D-23） |
| QUOTA_WARN_PERCENT_DEFAULT / MIN / MAX（v1.3） | 80 / 1 / 99 | 预警阈值默认值与范围（D-23） |
| QUOTA_EVAL_INTERVAL / QUOTA_EVAL_TIMEOUT（v1.3） | 5m / 60s | 后台配额评估周期（启动后 1 分钟首轮）与单配额单次评估超时（D-24） |
| QUOTA_ALERT_KEEP / QUOTA_ALERT_LIST_DEFAULT / MAX（v1.3） | 200 / 50 / 200 | 告警记录全局保留条数 / 列表默认条数 / 列表上限（D-24） |
| ARCHIVE_DOWNLOAD_MAX_FILES / ARCHIVE_DOWNLOAD_MAX_BYTES（v1.4 补登） | 10000 / 1073741824（1 GiB） | 目录打包下载的文件数上限（不含目录本身）/ 未压缩总量上限，超限 FILE_017（D-26①） |
| TRASH_CLEANUP_DEFAULTS / RANGE / SWEEP_INTERVAL（v1.4 补登） | 关闭 / 7 天；1~90 天；24h | 回收站自动清理默认值、保留天数合法范围（迁移 031 CHECK）与后台清理周期（启动先跑一轮，D-26③） |

**配置项**：无——阈值/上限/排序域均为编译期常量（D-03/D-04/D-05 定值，无用户可配置面）；白名单边界本身可配置（经 fs_path_scope 表与 /files/path-scope/update 接口，非配置键）。

## 4. 聚合根与领域对象详细设计

### 4.1 trash_entry（聚合根，主数据类子形态）

#### 4.1.1 领域模型

**表结构组合**：trash_entry 单表（唯一持久化业务对象，ADR-021）。

**字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 聚合根标识（trashId） |
| original_path | TEXT | NOT NULL | 原路径（入站时的真实路径——HTTP 入站恒在受管根内；v1.2 进程内入站可在受管根之外，还原仍受 I-04 约束；还原目标，FR-18） |
| trash_name | TEXT | NOT NULL UNIQUE | trash 内唯一标识子目录名（D-15 规则） |
| entry_type | TEXT | NOT NULL CHECK(in file,directory) | 条目类型（符号链接按 file 归类；与 file_type 枚举值域不同，仅两值） |
| size | INTEGER | NOT NULL DEFAULT 0 | 删除时条目大小（目录为累计值） |
| operator_id | INTEGER | NULL | panel_user.id（留痕） |
| operator_name | TEXT | NOT NULL | 冗余快照（D-12） |
| status | TEXT | NOT NULL DEFAULT 'in_trash' CHECK(in in_trash,restored,purged) | trash_entry_status |
| deleted_at | DATETIME | NOT NULL | 删除入站时间 |
| resolved_at | DATETIME | NULL | 还原时间（purged 行物理删除、无 resolved_at） |
| source | TEXT | NOT NULL DEFAULT 'file_manager'（v1.2，迁移 026） | 来源标记（取值域 TRASH_ENTRY_SOURCES）：本模块 HTTP 删除=file_manager；其他模块经进程内契约入站=调用方编码（当前 site_mgmt）——回收站列表「来源」列与还原识别依据（D-19） |
| source_ref | TEXT | NULL（v1.2，迁移 026） | 来源补充标识（调用方给定的展示文本，如站点主域名；仅展示，≤255 字符） |

索引：idx_trash_status(status, deleted_at DESC)（列表查询，D-03）。

**不变量**（聚合内）：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | 一致性边界：trash_entry 记录与 `.dougong-trash/{trash_name}` 条目内容必须同步——入站（rename+INSERT 同事务，D-15）、还原（移回+UPDATE restored 同事务）、清空（内容删除+记录 DELETE 同事务） | 三动作各自同事务（D-15/4.1.4）；破坏（面板外干预）时列表按实况对账剔除孤儿记录并标注（PRD N2） |
| I-02 | 状态机单向：in_trash → restored（记录保留）/ in_trash → purged（记录物理删除）；restored/purged 为终态，不可逆 | 非在站条目的 restore/purge 请求返回 FILE_014 |
| I-03 | 唯一标识唯一：trash_name 全局唯一（UNIQUE），含时间戳+随机串不重名（D-15） | 生成冲突重试（概率可忽略） |
| I-04 | 还原目标经 PathScopeGuard（R-04）：原路径已不受管（如白名单收紧）时还原拒绝 FILE_002 | D-01 前置 |
| I-05 | 操作者快照：operator_name 落库后不随用户删除/改名变化（D-12） | 冗余字段不可变 |
| I-12（v1.2） | 进程内入站的来源与留痕：经 TrashIntake 入站的条目 source 恒为调用方登记的来源编码（不为 file_manager），且 trash_entry INSERT 与 file_deleted 审计同一事务（与 HTTP 入站同一事务边界，I-01）；登记事务失败时条目补偿移回原位，不留「内容已在回收站却无记录」的孤儿 | TrashService 进程内入站编排（§4.3）；source 缺省值仅由 HTTP 入站路径写入 |

**领域服务**：TrashService（入站登记/还原/清空编排 + I-01 事务边界 + EXDEV 降级；**v1.2：+进程内入站编排——实现被依赖契约 TrashIntake〔结构性校验 + 同文件系统判定 + 同事务登记与补偿，不做路径范围校验，§4.3〕**）、TrashIdGenerator（D-15 标识生成）。

#### 4.1.2 状态模型

`in_trash → restored`（还原成功，记录保留供追溯，resolved_at 落库）/ `in_trash → purged`（清空，记录物理删除，销毁事实由审计留痕）。restored/purged 均终态不可逆；无驳回/撤回环节（还原失败条目保持 in_trash，PRD N2）。状态历史：还原/清空动作经 audit_log（trash_restored/trash_purged）追溯，purged 记录本身不留行。与 PRD 第六部分辨析一致：file_entry 无面板侧状态机（投影）、分块任务状态为过程数据。

#### 4.1.3 子流程设计

无（入站登记为删除动作的同步机制链路 FR-16；分块上传为单任务过程——domain-model.md 第四部分声明）。

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /files/trash/list | GET | admin+readonly | 在站条目清单（D-03 全量） |
| /files/trash/cleanup（v1.4 补登） | GET | admin+readonly | 回收站自动清理设置读取（D-26③） |
| /files/trash/cleanup/update（v1.4 补登） | POST | admin | 回收站自动清理设置修改（retainDays 1~90，audit trash_cleanup_updated） |
| /files/trash/restore | POST | admin | 还原至原路径（onConflict: ask\|overwrite，D-07） |
| /files/trash/purge | POST | admin | 清空全部在站条目（终局销毁） |

**接口详情**：

- **GET /files/trash/list**：无参数（全量在站）。处理：按 status=in_trash 查询（I-02）→ 按 trash 实况对账（trash 目录已不存在的孤儿记录剔除并附 warning 标注，PRD N2）→ deleted_at 倒序（D-03）。响应 data=`{items:[{id, originalPath, entryType, size, operatorName, deletedAt, source, sourceRef}], total}`（**v1.2：+source〔来源编码，TRASH_ENTRY_SOURCES〕/+sourceRef〔可空，无则显式 null〕，additive**——进程内入站的条目与本模块删除的条目同列呈现，由「来源」区分）。审计：—（查看类）。
- **POST /files/trash/restore**：req `{trashId, onConflict?}`（onConflict 默认 ask，取值 ask\|overwrite——「放弃」=客户端不重发，D-07）。校验顺序：条目存在且 in_trash（FILE_014）→ 原路径经 PathScopeGuard（FILE_002，I-04）→ 预检原路径占用：未占用直接执行；占用且 ask → FILE_005（data.conflicts=[{path}]）零动作；占用且 overwrite → 覆盖。执行：条目 rename 回原路径 + status=restored、resolved_at=now（同事务，I-01）。响应 data=`{id, originalPath, status:"restored"}`。审计：trash_restored（change；被覆盖时 detail.overwritten=true；**v1.2：detail +source——还原时标明条目来自何处**）。
- **POST /files/trash/purge**：无 req（清空全部在站）。执行：逐条删除 `.dougong-trash/{trash_name}` 内容 + DELETE 记录（同事务，I-01；purged 为物理删除语义，I-02）。响应 data=`{purgedCount}`。审计：trash_purged（change，detail={purgedCount}）；空站清空为幂等成功（purgedCount=0，PRD N3）。
- **GET /files/trash/cleanup**（v1.4 补登，admin+readonly）：无参。读 `trash_cleanup WHERE id=1`（迁移 031 种子行保证存在；读失败 FILE_013 data.reason=db_error）。响应 data=`{enabled, retainDays}`。审计：—（查看类；权限 `file.view`）。
- **POST /files/trash/cleanup/update**（v1.4 补登，admin+CSRF）：req `{enabled, retainDays}`。校验：retainDays 1~90（越界 → FILE_001 data.fields[{field:"retainDays", message:"保留天数须在 1 到 90 之间"}]，并记审计 failure）；enabled 布尔。执行：`UPDATE trash_cleanup SET enabled=?, retain_days=?, updated_at=? WHERE id=1`（关闭时仍保存天数）。响应 data=`{enabled, retainDays}`。审计：trash_cleanup_updated（change，object_type=trash_entry，object_id="cleanup"，detail={enabled, retainDays}；失败 detail.error；权限 `file.manage`）。
- **后台自动清理（TrashCleanupSweeper，v1.4 补登，D-26③）**：main 以 wg goroutine 编排（启动先跑一轮，之后每 24h，ctx 取消退出，单轮 panic 隔离）；每轮 `CleanupExpiredTrash(now)`：读取设置，`enabled=false` 直接返回 0；否则取出 `status=in_trash` 且 `deleted_at < now − retainDays×24h` 的条目，逐条删 `.dougong-trash/{trash_name}` 内容 + `DELETE FROM trash_entry WHERE id=?`（单条失败继续、记录日志），并清理对应路径版本历史（D-22 ⑤）；不触碰 restored 记录、不删回收站目录以外的文件；**不记审计**（沿后台机制口径，是否补记见待复核）。

**跨接口复用规则**：在站校验统一 TrashGuard（FILE_014）；还原目标校验复用 PathScopeGuard（D-01）；审计统一走 `AuditService.Record`（D-09）。

#### 4.1.5 领域事件与集成

仓储契约：`TrashRepository { Insert(tx), GetByID, ListInTrash, UpdateRestored(tx), DeleteAllInTrash(tx), Delete(tx) }`（v1.2：Insert 写入 source/source_ref，ListInTrash 返回两列）。无 MQ、无领域事件；关联域调用：AuditService.Record（出站，D-09）。**被调用契约（v1.2）：有**——进程内契约 `TrashIntake`（§4.3），消费方 site-mgmt；本模块不再是对外零契约的服务消费终模块（1.5 修订）。

### 4.2 file_entry（域内对象-实体，文件系统投影链路）

#### 4.2.1 领域模型

**表结构组合**：无表（kb 拍板零持久化）。file_entry 驻留进程内，为每次目录读取时重建的投影条目；全部动作（读/写/移/删）以真实路径直达文件系统（FSGateway），不经投影对象中转持久化。

**投影条目字段清单**（entry/list 与单点读取响应的共同数据源）：

| 字段 | 类型 | 说明 |
|------|------|------|
| name | string | 条目名（不含路径） |
| path | string | 受管根内绝对路径（单点寻址标识，D-01） |
| entryType | enum(file_type) | file/directory/symlink |
| size | integer | 字节数（目录为 0，目录大小不计子树） |
| mode | string | 权限位八进制（如 `0644`；rwx 分组呈现归 D4） |
| ownerUser / ownerGroup | string | 属主用户/组名（系统实况） |
| mtime | string | 修改时间（ISO-8601 UTC） |

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-06 | 投影真实性：list 响应恒为当次目录读取快照，无缓存层、无陈旧回退（含隐藏条目全量呈现，D1 解释性决策）；generatedAt 标注投影时刻 | 读取侧保证（每次请求即时读取，D-03） |
| I-07 | 零持久化：file_entry 不落库，面板重启无本地文件台账；操作历史经 audit_log（file_* 动作码） | 结构保证（无表） |
| I-08 | 寻址校验前置：任何携带路径的接口先 PathScopeGuard（真实路径在受管根内且未命中排除清单），后实况存在性校验（FILE_003），再执行（D-01） | PathScopeGuard 统一前置 |
| I-09 | 原子落盘：上传/编辑保存走「临时文件 + rename」，覆盖类替换无中间态（R-05）；失败清理临时文件、不留半写文件 | 写侧编排 |
| I-10 | 隐藏条目透明：不设过滤开关，`.` 开头条目随全量返回（运维场景直视 `.env` 等，D1 解释性决策） | 读取侧保证 |
| I-11（v1.1） | 递归 chmod 的安全边界：仅目录可递归；不跟随符号链接（子树内符号链接条目跳过不改）；清点超上限零变更拒绝；先目标自身后子项；子项部分失败不回滚、如实汇总（D-17）。递归作用范围恒为「经 PathScopeGuard 校验的目标真实路径的子树」，任何被改对象的真实路径仍在受管根内 | MetaService 递归编排保证（fslocal 不使用 Lchmod/不跟随的 WalkDir）；越界不可能由构造保证（不跟随符号链接 + 目标真实路径已校验） |

**领域服务**：FileProjector（目录投影组装 + 排序）、EntryActionService（新建/重命名/移动/删除编排）、TransferService（上传/分块/下载编排 + UploadChunkStore，D-10）、EditService（可编辑性检测 + 全量覆盖保存，D-05）、MetaService（chmod/chown 编排 + 候选清单读取，D-14/D-06；**v1.1：递归 chmod 编排——清点预检〔上限 FILE_011〕→ 目标自身 → 子项逐项 → 失败汇总，D-17**）、ArchiveService（压缩/解压编排 + 条目级 PathScopeGuard 预检，D-07）、PathScopeGuard（R-04 两步校验，全接口前置）、FSGateway（文件系统通道包装，4.2.5）。

#### 4.2.2 状态模型

面板侧无自有状态机（I-07 零持久化投影，PRD 第六部分辨析①）；条目属性变化=文件系统实况变迁的投影刷新。分块任务「进行中/完成/失败」为过程数据 P7 不入状态模型（D-10）。无审批/驳回环节；无状态历史表（操作追溯经 audit_log）。

#### 4.2.3 子流程设计

无（分块上传为「init→chunk×n→complete」单任务过程，无独立业务生命周期状态；压缩/解压为单动作执行——domain-model.md 第四部分声明）。

#### 4.2.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /files/path-scope/get | GET | admin | 白名单配置查看（FR-02，⚠️A12） |
| /files/path-scope/update | POST | admin | 受管根与排除目录修改（同事务审计+刷新副本，D-02） |
| /files/entry/list | GET | admin+readonly | 目录内容浏览（FR-03/04；S-20-02 导航为前端路径拆分+复用本接口，无独立接口） |
| /files/entry/search（v1.3） | GET | admin+readonly | 目录内文件搜索（FR-21；D-21；不建索引/不跟随符号链接/上限截断标注） |
| /files/entry/resolve（v1.3） | GET | admin+readonly | 路径输入跳转解析（FR-22；D-21；R-04 强制前置） |
| /files/entry/upload | POST | admin | 单请求直传（≤5MiB/文件，多文件，D-04/D-07） |
| /files/upload/chunk-init | POST | admin | 分块任务初始化（D-10） |
| /files/upload/chunk | POST | admin | 分块上传（逐块校验） |
| /files/upload/chunk-complete | POST | admin | 合并落盘（校验+原子 rename+审计） |
| /files/upload/chunk-status（v1.4 补登） | GET | admin | 分块任务已收到块序号（D-26②，不刷新活动时间） |
| /files/entry/download | GET | admin | 单文件流式下载（数据取出，D-08） |
| /files/entry/archive-download（v1.4 补登） | GET | admin | 目录打包 tar.gz 流式下载（数据取出，D-08；上限 FILE_017，D-26①） |
| /files/entry/content | GET | admin | 读取文本内容（编辑打开，D-05 可编辑性检测） |
| /files/entry/content-save | POST | admin | 全量覆盖保存（I-09，最后写者胜） |
| /files/entry/create | POST | admin | 新建空文件/空目录（FR-09） |
| /files/entry/rename | POST | admin | 原目录内重命名（同名直接错误，D-13） |
| /files/entry/move | POST | admin | 跨目录移动（含子树；EXDEV 降级同 D-15 口径） |
| /files/entry/delete | POST | admin | 删除入回收站（FR-11/FR-16 同事务，D-15） |
| /files/entry/chmod | POST | admin | 权限位修改（可选递归到目录内全部内容，缺省不递归；v1.1 D-17） |
| /files/entry/chown | POST | admin | 属主修改（候选经 system-accounts/list；不递归） |
| /files/system-accounts/list | GET | admin | 系统用户/组候选清单（实时读取，D-14） |
| /files/entry/archive | POST | admin | 压缩（archive_format 三选一；产物同名直接错误，D-13） |
| /files/entry/unarchive | POST | admin | 解压（逐条目防 zip slip 全量预检，D-07/D-01） |

**接口详情**（请求/响应/校验；全部写接口隐含 CSRF 与 AUTH_008 角色边界；携带路径接口隐含 PathScopeGuard→FILE_002 与实况校验→FILE_003 前置，不再逐条重复）：

- **GET /files/path-scope/get**：data=`{rootPath, excludedDirs[]}`（fs_path_scope 当前值）。审计：—。
- **POST /files/path-scope/update**：req `{rootPath, excludedDirs[]}`。校验（R-14）：rootPath 为绝对路径形态（FILE_001）；excludedDirs 每项为绝对路径（FILE_001）且均不等于/不包含 rootPath 本身（排除受管根=全禁无意义，FILE_002 语义拒绝）。执行：UPDATE fs_path_scope + 审计**同事务**（D-02/D-09 例外）→ 提交后刷新进程内副本（后续请求即予生效）。响应 data=`{rootPath, excludedDirs}`（刷新值）。审计：path_scope_updated（change）。
- **GET /files/entry/list**：query `{path, sort?(name\|size\|mtime，默认 name), order?(asc\|desc，默认 asc)}`。校验：path 形态（FILE_001）→ PathScopeGuard（FILE_002）→ 目标为目录（FILE_012）。处理：即时读取目录条目（I-06）→ 服务端排序（D-03）。响应 data=`{path, items:[{name, path, entryType, size, mode, ownerUser, ownerGroup, mtime}], total, generatedAt}`（符号链接不展开目标、按链接自身呈现）。审计：—（查看类）。
- **POST /files/entry/upload**：multipart/form-data（`dir` 字段 + 多个 `files` 字段 + `onConflict` 字段默认 ask）。校验：dir 为目录（FILE_012）；单文件 ≤5MiB（超限 FILE_011 提示走分块，D-04）；onConflict 取值域（D-07）。处理：全量同名预检（ask）→ FILE_005（data.conflicts=[{name}]）零落盘；overwrite/skip → 逐文件临时文件+rename（I-09）。响应 data=`{results:[{name, path, status:"ok"\|"skipped"}], uploadedCount}`（ask 冲突时整体 FILE_005）。审计：file_uploaded（change，detail={names, uploadedCount}；skip 不计入）。
- **POST /files/upload/chunk-init**：req `{dir, fileName, totalSize, totalChunks}`。校验：dir 目录（FILE_012）；totalSize/totalChunks 正整数且 totalChunks=ceil(totalSize/5MiB)（FILE_010）；同名预检（ask → FILE_005 零动作）。响应 data=`{uploadId}`（内存任务，D-10）。审计：—（未生效）。
- **POST /files/upload/chunk**：multipart（`uploadId` + `index` + `chunk`）。校验：任务存在未作废、index∈[0,totalChunks)、无重复（FILE_010）。执行：分块写入临时目录。响应 data=`{uploadId, received, total}`。审计：—（过程块）。
- **POST /files/upload/chunk-complete**：req `{uploadId}`。校验：任务存在（FILE_010）；全部块齐且累计大小=totalSize（FILE_010）。执行：按 index 序合并至临时文件 → rename 原子落盘（I-09）→ 清理临时目录与任务。响应 data=`{path, size}`。审计：file_uploaded（change，detail={chunked:true, totalSize}）。
- **GET /files/upload/chunk-status**（v1.4 补登，admin，D-26②）：query `{uploadId}`。校验：uploadId 非空且任务存在（不存在/已合并/过期 → FILE_010）。处理：惰性清理过期任务后返回已收到块序号（升序数组，无块为 `[]`）；**不刷新最后活动时间**。响应 data=`{uploadId, fileName, dir(真实目录路径), totalSize, totalChunks, received:[int]}`。审计：—。
- **GET /files/entry/archive-download**（v1.4 补登，admin，D-26①）：query `{path?}`（缺省=受管根）。校验链（全部在开流前完成，D-16）：PathScopeGuard（FILE_002 不记审计）→ 存在（FILE_003）→ 为目录（FILE_012）→ 递归清点（不跟随符号链接、跳过排除目录/越界子路径/`.dougong-upload-*`）：文件数 >10000 或未压缩总量 >1GiB → FILE_017（data.reason）。处理：校验通过后开流 200 + `Content-Disposition: attachment; filename="{base}.tar.gz"`（base 为目录名；根目录为 `files`）+ `Content-Type: application/gzip`，流式写 tar.gz（开流后 IO 错误截断并记服务端日志）。审计：file_downloaded（security；成功 detail={archiveDownload:true, format:"tar.gz", entries}；开流前业务失败记 failure；FILE_002 越界不记）。权限 `file.download`。
- **GET /files/entry/download**：query `{path}`。校验：PathScopeGuard → 存在 → 为文件（目录 FILE_012 拒绝；**v1.4：目录打包下载见 /files/entry/archive-download，D-26①**）。响应：校验全过才开流——200 + 文件流（Content-Disposition: attachment; filename，D-16 账）；流前置校验失败返回 JSON 错误体。审计：file_downloaded（**security**，D-08）。
- **GET /files/entry/content**：query `{path}`。校验：存在 → 为文件 → 大小 ≤1MiB（FILE_011，D-05）→ 前 8KB 空字节 + UTF-8 探测（FILE_006）。响应 data=`{path, size, mtime, content}`（UTF-8 文本全量）。审计：—（打开未变更）。
- **POST /files/entry/content-save**：req `{path, content}`。校验：UTF-8 编码、长度 ≤1MiB（FILE_011）。执行：临时文件+rename 全量覆盖（I-09；最后写者胜无乐观锁，D-05）；**v1.3：写回前读取目标旧内容并按 D-22 留存为 file_version（已存在且 ≤1MiB 时；留存失败不阻断保存并记 `versionRecorded=false`）→ 写回成功 → 裁剪最旧版本**。响应 data=`{path, size, mtime, versionId: int64\|null, versionRecorded: boolean}`（**后两项 v1.3 additive**：`versionId` 为本次留存的写前内容版本标识，未留存为 null；`versionRecorded=false` 表示留存/落库失败但保存成功）。审计：file_content_saved（change）。
- **GET /files/entry/search**（v1.3，admin+readonly，D-21）：query `{path, q, recursive?(默认 true)}`。校验：path 形态（FILE_001）→ PathScopeGuard（FILE_002）→ 目录存在（FILE_003/FILE_012）；q 去首尾空白后 1~128 字符（AUTH_012 field=q）；recursive 为布尔。处理：从 path 真实路径遍历（不跟随符号链接，跳过排除目录与 `.dougong-trash/`；recursive=false 仅列直接子项并匹配；匹配=名称包含 q 不区分大小写）；每个匹配条目按 EntryItem 形状输出；按 `path` 升序；命中结果达 500 或扫描条目达 100000 即停止并置 `truncated=true`。响应 data=`{path(真实路径), q, recursive, items:[EntryItem], total, truncated, scannedCount, generatedAt}`。审计：—（查看类）。
- **GET /files/entry/resolve**（v1.3，admin+readonly，D-21）：query `{path}`。校验：path 为绝对路径且无 `..`/`.` 段（FILE_001）→ PathScopeGuard（FILE_002，词汇层越界先行不探测存在性）→ 实况存在（FILE_003）。处理：解析真实路径并识别类型（file / directory；符号链接按解析后的真实目标类型）。响应 data=`{requestedPath, path(真实路径), entryType:"file"|"directory", name, parentPath}`（文件时 parentPath=其所在目录真实路径；目录时 parentPath 为上一级真实路径，受管根为 null）。审计：—（查看类）。
- **POST /files/entry/create**：req `{dir, name, type}`（type=file\|directory）。校验：name 合法（FILE_007）；同名已存在 → FILE_004 直接错误（D-13 不覆盖）。执行：创建空文件/空目录。响应 data=`{path, entryType}`。审计：file_created（change，detail={type}）。
- **POST /files/entry/rename**：req `{path, newName}`。校验：newName 合法（FILE_007）；同目录同名已存在 → FILE_004（D-13）。执行：同目录 rename。响应 data=`{path}`（新路径）。审计：file_renamed（change，detail={oldPath}）。
- **POST /files/entry/move**：req `{sourcePath, targetDir, onConflict?}`（默认 ask）。校验：targetDir 为目录（FILE_012）；目标同名预检（ask → FILE_005 零动作；skip → 跳过该项；overwrite → 覆盖，D-07）。执行：rename；EXDEV → copy+delete 降级（detail.degraded=true，D-15 同口径）。响应 data=`{moved:[{from, to}], skippedCount}`。审计：file_moved（change）。
- **POST /files/entry/delete**：req `{path}`。执行：TrashService 入站登记——生成 trash_name（D-15）→ rename 至 `.dougong-trash/{trash_name}`（EXDEV 降级 copy+delete，detail.degraded=true）+ trash_entry INSERT **同一事务**（I-01/D-15）。响应 data=`{trashId, trashName}`。审计：file_deleted（change；降级事实 detail.degraded=true 同事务落审计）。
- **POST /files/entry/chmod**：req `{path, mode, recursive?}`（mode 为八进制字符串，如 `0644`；**recursive 为可选布尔，v1.1，缺省 false**）。校验：mode ∈ 0~0777（FILE_015）→ PathScopeGuard（FILE_002）→ 存在（FILE_003）→ **recursive=true 时目标真实路径须为目录（否则 FILE_001，field=recursive）→ 子树清点 ≤50000（否则 FILE_011，data.reason，零变更）**（D-17）。执行：recursive=false（或缺省）仅目标自身（D-06 原行为）；recursive=true → 先目标目录自身（失败 FILE_013，零子项变更）→ 子项逐项 chmod（不跟随符号链接：符号链接条目跳过）→ 子项失败不中断、汇总。响应 data=`{path, mode, recursive, appliedCount, skippedCount, failedCount, failures[{path, reason}]}`（**后五项为 v1.1 additive 字段**：非递归恒为 recursive=false / appliedCount=1 / skippedCount=0 / failedCount=0 / failures=[]；递归时 appliedCount 含目标自身，skippedCount=跳过的符号链接条目数，failedCount=失败子项总数，failures 至多 20 条；failedCount>0 时仍为 200+code=0——动作已部分生效，如实汇总而非伪装整体成功或整体失败）。审计：file_chmod（change，detail={mode, recursive, appliedCount, skippedCount, failedCount}）。
- **POST /files/entry/chown**：req `{path, ownerUser?, ownerGroup?}`（至少一项）。校验：候选实况存在（FILE_015，D-14）。执行：仅目标自身（D-06；**不提供递归，v1.1 维持**）。响应 data=`{path, ownerUser, ownerGroup}`。审计：file_chown（change）。
- **GET /files/system-accounts/list**：实时读取系统用户与组清单（D-14；仅 name/uid、name/gid，home/shell 不下发——载荷考虑）。响应 data=`{users:[{name, uid}], groups:[{name, gid}]}`。审计：—（查看类）。
- **POST /files/entry/archive**：req `{paths[], format, targetName?}`。校验：format ∈ archive_format（FILE_008）；paths 全量 PathScopeGuard 预检（任一越界 FILE_002 整体不执行）；产物名缺省=`archive.{ext}`（按 format）、产物同名已存在 → FILE_004（D-13）。执行：多选打包（含目录递归）落当前浏览目录。响应 data=`{path, size, format}`。审计：file_archived（change，detail={format, count}）。
- **POST /files/entry/unarchive**：req `{archivePath, targetDir, onConflict?}`（默认 ask）。校验：format 识别（不识别 FILE_008）；targetDir 为目录（FILE_012）。处理：**全量条目预检**——①逐条目解析条目声明路径的还原真实路径并过 PathScopeGuard（任一越界 → FILE_009，整体不落盘=D-07 回滚语义，PRD FR-15）；②目标同名预检（ask → FILE_005 零落盘；overwrite/skip 照 D-07）。预检全过才解压落盘。响应 data=`{extractedCount, targetDir}`。审计：file_unarchived（change，detail={format, extractedCount}）。

**D-16（流式响应账）**：download/content 的成功响应为流/大载荷，错误必须发生在开流之前——校验链全部通过后才写响应头开流；开流后 IO 错误以截断流呈现并由服务端日志兜底（无法改写已发的 200 头，通用 HTTP 约束，如实声明）。

**跨接口复用规则**：PathScopeGuard 为全接口统一前置（D-01/I-08，SVC 无关码 FILE_002/009）；冲突决策统一 ConflictResolver（D-07：预检→FILE_005→零动作）；分块任务统一 UploadChunkStore（D-10）；入站登记统一 TrashService（D-15）；审计统一走 `AuditService.Record`（D-09）。

**幂等语义**：restore/purge 重复提交——前者第二请求报 FILE_014（条目已不在站，如实），后者幂等成功（purgedCount=0，PRD N3）；create/rename 重复提交报 FILE_004（如实）；上传重复提交产生重复文件（无去重语义，操作者可见后果后自行处理）；分块 chunk 重复提交拒绝（FILE_010 重复块）。**v1.1：chmod（含递归）幂等——重复提交同一 mode 结果一致（已生效条目再次 chmod 为无变化；appliedCount 按请求作用范围计数，不表示「发生了变化」的条目数）**。防重复提交为前端在途态（P3 过程数据），非服务端一致性手段。

#### 4.2.5 领域事件与集成

无 MQ、无领域事件。「仓储契约」两分：**SQLite 侧**——`PathScopeRepository { Get, Update(tx) }`（fs_path_scope；进程内副本由 PathScopeGuard 持有、D-02 写后刷新）；**文件系统侧网关契约**（进程内适配层，非 SQL；全部真实路径执行，R-04 出口收敛）：

```
FSGateway {
  ListDir(realPath) ([]EntrySnapshot, error)         // 目录投影（I-06；含隐藏条目）
  Stat(realPath) (EntryStat, error)                  // 单点属性
  ReadFile(realPath, limit) ([]byte, error)          // 编辑打开（D-05 上限）
  WriteFileAtomic(realPath, data) error              // 临时文件+rename（I-09）
  Mkdir / CreateFile(realPath) error                 // 新建
  Rename(from, to) error                             // 重命名/移动（EXDEV 错误上抛触发降级）
  CopyThenRemove(from, to) error                     // EXDEV 降级（D-15，调用方记审计）
  RemoveTree(realPath) error                         // 递归删除（仅 purge 清 trash 内容用）
  Chmod / Chown(realPath, ...) error                 // 元数据修改（chown 不递归 D-06；chmod 单目标）
  CountTree(realPath) (count int, err error)         // v1.1：递归 chmod 前置清点（不跟随符号链接；D-17）
  ChmodTree(realPath, mode) (ChmodTreeResult, error) // v1.1：先目标自身再子项逐项；符号链接跳过；子项失败汇总不中断
                                                     //   ChmodTreeResult{Applied, Skipped, Failed int; Failures []{Path, Reason}}
  OpenReadStream(realPath) (stream, error)           // 下载（校验后开流，D-16）
  ListSystemAccounts() (users, groups, error)        // 候选清单实时读取（D-14）
  // v1.3（D-21/D-24）：搜索与占用统计（不跟随符号链接；遍历可受 ctx 超时/取消）
  SearchTree(realDir, q string, recursive bool, maxResults, maxScanned int) (SearchResult, error)
      // SearchResult{Items []EntryItem(按 path 升序), Truncated bool, ScannedCount int}
  WalkUsage(ctx, realDir string) (UsageResult, error)
      // UsageResult{Bytes, Files, Dirs int64; Partial bool; ErrReason string}；不跟随符号链接、跳过排除目录（排除清单由调用方传入或经 PathScopeGuard 判定）
  // v1.3（D-22）：版本内容存储（面板数据目录，非受管根——不经 PathScopeGuard，路径由服务层按数据目录拼装并校验不越出 file-versions/）
  WriteVersionBlob(relPath string, data []byte) error   // 临时文件+rename 原子写（0644）
  ReadVersionBlob(relPath string, limit int64) ([]byte, error)
  RemoveVersionBlob(relPath string) error
}
约束：入参一律为 PathScopeGuard 校验后的真实路径（唯一放行口径）；错误归一 FILE_013 语义；v1.3 版本内容存储以面板数据目录为根且仅接受服务层生成的相对路径
```

ArchiveService 基于 FSGateway 流式读写归档，条目路径还原与逐条目 PathScopeGuard 预检在 ArchiveService 内完成（D-07）。关联域调用（出站）：AuditService.Record（account-auth OHS，R-03，D-09）；无其他出站；**被调用契约（v1.2 修订）：有**——进程内契约 TrashIntake（§4.3，site-mgmt 消费）；本模块不再是服务消费终模块（1.5 修订）。

### 4.3 被依赖契约（进程内）：目录移入回收站（TrashIntake，v1.2 新增）

**定位**：本模块向进程内受信模块提供的「把一个绝对路径目录移入回收站」能力（非 HTTP 接口，无权限矩阵/CSRF）——首个消费方为 site-mgmt（删除站点时勾选连网站根目录一起处理；用户裁决 2026-11-30，ADR-021 文件删除进回收站口径）。接口定义在本模块（提供方），由 `service/fileman` 的 Service 实现，main 装配期注入消费方；单向依赖 site-mgmt → file-manager。设计决策：D-18（契约与安全边界）、D-19（来源标记与审计归属）、D-20（跨文件系统拒绝）。

**契约签名**：

```go
// TrashIntake 由 file-manager 的 Service 实现（service/fileman 包），main 装配期注入消费方；
// 供进程内受信模块把其管理的一个绝对路径目录移入文件管理回收站（v1.2）。
// 当前消费方：site-mgmt（删除站点时连网站根目录一起处理）。无 HTTP 入口。
// 调用方负责：操作者权限校验（变更类动作仅管理员）与路径范围的业务判断（该目录确属其管理且允许删除）；
// 本契约不做会话/角色校验、不做路径范围（fs_path_scope）校验，只做结构性校验（见下）。
type TrashIntake interface {
    // CheckTrashable 预检：运行与 TrashDirectory 相同的结构性校验，只读、不做任何变更；
    // 通过返回 nil，不通过返回对应错误（FILE_001/003/012 或 FILE_016 data.reason）。
    CheckTrashable(ctx context.Context, dirPath string) error

    // TrashDirectory 把 dirPath 指向的目录移入回收站并登记 trash_entry；成功返回条目标识与展示路径。
    // 结构性校验：绝对路径 → 存在 → 是目录且自身不是符号链接 → 不是受保护目录（文件系统根 / 系统关键目录
    // / 面板数据目录 / 回收站目录及其祖先）→ 不是挂载点 → 与回收站在同一文件系统（否则拒绝，不复制）。
    // 任何不通过或失败均零变更（目录留在原位）。
    TrashDirectory(ctx context.Context, req TrashDirectoryRequest) (*TrashDirectoryResult, error)
}

// TrashDirectoryRequest 入参（DirPath 与 Source 必填）。
TrashDirectoryRequest struct {
    DirPath   string            // 绝对路径目录，取自调用方自己的记录（如站点配置的 root），不是浏览器原样输入
    Source    string            // 来源编码：已登记取值 file_manager | site_mgmt；调用方不得传 file_manager
    SourceRef string            // 来源补充标识，可空（如站点主域名；≤255 字符；仅用于回收站列表展示）
    Actor     *authsvc.Identity // 发起者（执行删除站点的管理员）；nil = 系统发起（operator_name 记 "system"）
}

// TrashDirectoryResult 返回值。
TrashDirectoryResult struct {
    TrashID      int64  // trash_entry.id——回收站条目标识（调用方可记入其业务审计 detail）
    OriginalPath string // 展示路径：入站时的真实路径（回收站列表显示；还原的目标位置）
    Size         int64  // 目录累计大小（入站时快照）
}
```

> 契约读法注（Gate 1 I-05，不改变签名）：`TrashDirectoryRequest.Actor` 的类型 `*authsvc.Identity` 为包别名记法——实际导入路径为 `internal/service/auth`（package auth，类型 `auth.Identity`），落码按实际路径。上方代码块为转交批1 的契约原文，注释不改写。

**职责划分（谁负责什么）**：

| 事项 | 负责方 | 说明 |
|------|--------|------|
| 发起者是否为管理员（变更类动作 admin 专属，ADR-018） | 调用方 | 在调用方自己的接口层校验；本契约不接会话、不判角色，只把调用方传入的发起者写入留痕 |
| 目录是否归调用方管理、其记录是否允许删除（路径范围的业务判断） | 调用方 | 站点根目录可位于文件管理的受管根之外或排除目录内；本模块不按 fs_path_scope（受管根/排除目录）校验，也不替调用方判断「这是不是一个站点根」 |
| 目录的形态与安全结构（下方校验顺序） | 本模块 | 调用方传入错误路径（如把公共父目录当作站点根）的后果不可逆，结构性保护由接触文件系统的一侧把关；**面板自有目录（PANEL_OWNED_DIRS，装配期注入）亦由本模块恒拒，不依赖调用方自觉**（Gate 1 补强） |
| 移入回收站、登记来源、入站审计 | 本模块 | 与 HTTP 删除共用 TrashService：标识生成（D-15）→ rename → trash_entry INSERT + file_deleted 审计同一事务（I-01/I-12）→ 失败补偿移回 |
| 业务动作审计（如 site_deleted） | 调用方 | 两条审计记录互为补充（D-19） |

**校验顺序（CheckTrashable 与 TrashDirectory 同一套；TrashDirectory 执行前重校）**——注（Gate 1 I-07）：第 1 步中的来源两项（`source` / `sourceRef`）**仅 TrashDirectory 执行**，CheckTrashable 只收 dirPath、不校验来源：

| # | 校验 | 不通过时 |
|---|------|---------|
| 1 | 形态：绝对路径、Clean 后无 `..`/`.` 段、非空；`source` 为 TRASH_ENTRY_SOURCES 中已登记编码且不为 file_manager；`sourceRef` ≤255 字符 | FILE_001 INVALID_PATH（data.fields 指明字段） |
| 2 | 存在：Lstat(dirPath) 成功 | FILE_003 ENTRY_NOT_FOUND |
| 3 | 是目录且自身不是符号链接 | 符号链接 → FILE_016 reason=symlink；非目录 → FILE_012 NOT_A_DIRECTORY |
| 4 | 受保护目录（真实路径精确匹配）：`/`、TRASH_PROTECTED_DIRS、**PANEL_OWNED_DIRS（装配期注入的面板自有目录：nginx 配置根 / 面板数据目录及其 conf.backup·certs 子目录 / 证书验证目录 / 数据库工具程序目录）本身及其上下级**、面板数据目录本身及其子目录、回收站目录本身/子目录/祖先 | FILE_016 reason=protected |
| 5 | 不是挂载点（目录与其父目录在同一文件系统） | FILE_016 reason=mount_point |
| 6 | 与回收站目录在同一文件系统（设备号比较；无法取得设备号时以 rename 的 EXDEV 结果为准） | FILE_016 reason=cross_device（D-20：不复制） |

任一不通过：零变更，目录留在原位。真实路径 = EvalSymlinks(dirPath)（上级路径中的符号链接被解析），original_path 与审计 object_id 记真实路径。

**TrashDirectory 执行步骤**：① 重跑上表校验 → ② 生成 trash_name（D-15）、计算目录累计大小（遍历子树，耗时随目录规模增长，Gate 1 I-09）→ ③ 确保回收站目录存在（EnsureDir）→ ④ rename 至 `.dougong-trash/{trash_name}`（同文件系统原子改名；D-20 保证不会遇到 EXDEV）→ ⑤ 事务：INSERT trash_entry（original_path=真实路径、entry_type=directory、size、operator=Actor〔nil 则 operator_id NULL、operator_name="system"〕、source、source_ref）+ file_deleted 审计（detail 见 3.4，D-19）→ 提交 → ⑥ 返回 `{TrashID, OriginalPath, Size}`。④ 失败：FILE_013（data.reason 为 IO 原因）；⑤ 失败或 ctx 在 ④ 之后被取消：回滚并把条目 rename 回原位（补偿失败记运行日志，由列表对账兜底），返回 FILE_013 reason=db_error。

**错误映射汇总**（调用方据此映射为自身提示；均不进入本模块 HTTP 响应）：

| 情形 | 错误 |
|------|------|
| 路径形态非法 / 来源编码未登记或为 file_manager / sourceRef 超长 | FILE_001 INVALID_PATH |
| 目录不存在 | FILE_003 ENTRY_NOT_FOUND |
| 不是目录 | FILE_012 NOT_A_DIRECTORY |
| 目录自身为符号链接 | FILE_016 DIR_NOT_TRASHABLE，reason=symlink |
| 文件系统根 / 系统关键目录 / 面板数据目录 / 回收站目录及其祖先 | FILE_016，reason=protected |
| 挂载点 | FILE_016，reason=mount_point |
| 与回收站不在同一文件系统 | FILE_016，reason=cross_device |
| 文件系统错误（权限/IO）或登记事务失败（已补偿） | FILE_013 FILESYSTEM_ERROR，data.reason |

**与 HTTP 删除路径（POST /files/entry/delete）的差异**：

| 项 | HTTP 删除 | TrashIntake |
|----|----------|-------------|
| 调用方 | 浏览器（经会话/CSRF/角色中间件） | 进程内受信模块 |
| 路径范围校验 | PathScopeGuard 强制前置（D-01/I-08） | 不做（调用方负责） |
| 结构性校验 | 随 PathScopeGuard | 上表 6 项 |
| 对象 | 文件或目录 | 仅目录 |
| 跨文件系统 | D-15 降级 copy+delete | 拒绝（D-20） |
| source | file_manager（缺省值） | 调用方编码 |
| 入站审计操作者 | 会话用户 | 调用方传入的发起者 |
| 标识生成 / 同事务登记 / 还原 / 清空 / 清理策略 | 相同 | 相同 |

**还原与处置**：入站条目与 HTTP 删除的条目同等——回收站列表可见（「来源」列显示「站点管理」及 sourceRef）、管理员可按既有 /files/trash/restore 还原、/files/trash/purge 清空；无自动清理（D1 落定）。**还原仍受 I-04 约束**：原路径当前不在文件管理受管根内时还原被拒（FILE_002），需先调整受管根——调用方的提示文案不应承诺「一定能还原」。

**幂等与并发**：对同一路径重复调用，第二次因目录已不存在返回 FILE_003；两个调用方并发对同一目录调用，rename 的原子性保证只有一个成功。

**调用方对接注意**（供 site-mgmt，批1）：① CheckTrashable 可用于删除确认窗口中「连网站根目录一起删」选项的可用性判定；执行时以 TrashDirectory 的返回为准（预检通过不等于一定成功）。② 任何拒绝与失败均零变更——目录留在原位，调用方据此如实告知（站点记录是否已删除取决于调用方自己的编排次序）。③ 返回的 TrashID / OriginalPath 建议记入调用方的业务审计 detail，便于对照回收站。④ 跨文件系统拒绝可通过把受管根调整到站点根所在磁盘化解（回收站随受管根落在同一文件系统）。⑤ 本契约为同步调用，rename 为快速原子操作，无需长超时；但执行步骤②的目录大小统计需遍历子树，**耗时随目录规模增长——很大的站点根目录下该请求会变慢**（与既有 HTTP 删除路径同口径，Gate 1 I-09）；调用方如需控制耗时可传入带超时的 ctx（超时按失败处理、零变更，目录留在原位）。⑥ 面板自有目录（PANEL_OWNED_DIRS）由本契约一并恒拒（reason=protected）——调用方无需依赖本模块即可自行预检，但保留自身预检可给出更贴近业务的提示与 cause（site-mgmt：cause=site_mgmt；本模块兜底：cause=FILE_016）。

**实现前置与现状说明（只读取证，设计阶段不改代码）**：`service/fileman` 现无 TrashIntake 实现；HTTP 删除路径的 EXDEV 降级（`adapter/fslocal` CopyThenRemove）为非原子复制——不检查 ctx、失败时不清理回收站内的不完整副本。本契约不依赖该路径（D-20 拒绝跨文件系统）；该现状对 HTTP 路径的影响登记为范围外发现。面板数据目录与面板自有目录清单（PANEL_OWNED_DIRS）的真实路径需在装配期注入（现 fileman.Service 不持有；取值须与 site-mgmt 侧同源——nginx 配置根取自面板/站点配置，证书验证目录与工具程序目录为固定路径），本模块不自行推断。**上述保护集注入不改变 TrashIntake 的接口签名与字段**（§4.3 代码块与转交批1 的副本保持逐字一致）。

### 4.4 file_version（聚合根，v1.3 新增，⚠️A13）

#### 4.4.1 领域模型

**表结构组合**：`file_version` 单表（版本快照记录）+ `file_version_setting` 单行配置表（迁移 044）；版本内容文件存面板数据目录 `file-versions/`（文件系统载体，不建子表）。

**file_version 字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 版本标识（versionId） |
| file_path | TEXT | NOT NULL | 关联文件真实路径（PathScopeGuard 解析后的绝对路径；重命名/移动时随路径更新，D-22 ⑤） |
| size | INTEGER | NOT NULL | 版本内容字节数（≤1 MiB） |
| storage_relpath | TEXT | NOT NULL UNIQUE | 版本内容相对路径 `{file_sha16}/{unixnano}-{rand8}.bin`（相对 `{面板数据目录}/file-versions/`） |
| operator_id | INTEGER | NULL | 操作者 panel_user.id（留痕快照；写前内容对应保存操作者） |
| operator_name | TEXT | NOT NULL | 操作者用户名快照（如 "system"） |
| created_at | DATETIME | NOT NULL | 版本创建时间（ISO-8601 UTC，保存时刻） |

索引：`idx_file_version_path(file_path, created_at DESC, id DESC)`（按文件列版本/裁剪最旧）、`idx_file_version_created(created_at, id)`（全局容量裁剪）。

**file_version_setting 字段清单**（单行表 id=1）：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK CHECK(id=1) | 单例 |
| keep_per_file | INTEGER | NOT NULL | 每文件保留最近版数（默认 20，1~100） |
| capacity_bytes | INTEGER | NOT NULL | 全局总容量上限（默认 536870912，64 MiB~10 GiB） |
| updated_at | DATETIME | NOT NULL | 更新时间 |

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-13 | 版本记录与版本内容文件一致：写入先版本内容文件（临时+rename）后 INSERT；裁剪/清理先删内容文件后 DELETE 行；孤儿内容文件由下次裁剪/启动清扫兜底 | VersionService 编排（D-22）；写入失败清临时文件不入库；裁剪失败记日志 |
| I-14 | 留存不阻断保存：content-save 的旧内容读取/版本文件写入/INSERT/裁剪任一失败不改变保存结果（文件已写回成功），响应如实 `versionRecorded=false` | 保存链路编排（try/catch 降级，D-22 ②） |
| I-15 | 路径一致性：file_path 恒为文件真实路径（已解析符号链接）；rename/move 成功后才更新（失败不回滚文件操作、记日志）；其他覆盖写通道与回收站清空/自动清理同步清理对应路径（或目录前缀）版本 | 各写通道编排钩子（D-22 ⑤） |
| I-16 | 设置范围：keep_per_file ∈ [1,100]、capacity_bytes ∈ [64MiB,10GiB]；保存设置后立即按新设置裁剪，裁剪在单次裁剪锁内串行 | 接口校验 AUTH_012；VersionService 互斥锁 |

#### 4.4.2 状态模型

无状态机：版本记录只增不流转（无 status 字段）；恢复＝留存当前内容为新版本 + 原子写回目标版本内容（追加语义）。

#### 4.4.3 子流程设计

无（版本留存/裁剪为 content-save 保存链路中的同步机制步骤；domain-model.md 第四部分声明）。

#### 4.4.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /files/version/list | GET | admin | 版本清单（FR-23） |
| /files/version/content | GET | admin | 版本内容预览（FR-23） |
| /files/version/restore | POST | admin | 恢复版本（FR-23） |
| /files/version/setting | GET | admin | 版本设置查看（FR-23） |
| /files/version/setting-save | POST | admin | 版本设置修改（FR-23） |

**接口详情**（全部 admin 专属；POST 隐含 CSRF）：

- **GET /files/version/list**：query `{path}`。校验：path 形态（FILE_001）→ PathScopeGuard（FILE_002）→ 存在（FILE_003）→ 为常规文件（目录 → FILE_012）。处理：按 `file_path=真实路径` 查询 `ORDER BY created_at DESC, id DESC`。响应 data=`{path(真实路径), items:[{id, size, createdAt, operatorName}], total, retention:{keepPerFile, capacityBytes, usedBytes, versionCount}}`（retention 为当前设置与全局已用；无版本返回空数组）。审计：—（查看类）。
- **GET /files/version/content**：query `{id}`。校验：版本存在（FILE_018）。处理：读版本内容文件（上限 1 MiB；缺失 → FILE_018）；若含空字节或非 UTF-8 → `binary=true, content=""`；否则 UTF-8 文本。响应 data=`{id, path, size, createdAt, operatorName, content, binary}`。审计：—（查看类）。
- **POST /files/version/restore**：req `{id}`。校验：版本存在（FILE_018）→ 关联路径 PathScopeGuard（FILE_002）→ 文件存在（FILE_003；不自动创建）→ 读取目标版本内容（FILE_018）→ 读取当前文件内容（若读失败 FILE_013；当前内容与目标相同 → 零写回幂等成功）。执行（D-22 ④）：①留存当前内容为新版本（若失败 → FILE_013，当前文件不动）→ ②临时文件 + rename 原子写回目标版本内容（复用 I-09）→ ③若当前内容 >1 MiB 或无法留存：v1.3 裁定**不执行恢复**并返回 FILE_011（data.reason 说明当前文件超过版本留存上限，无法安全恢复）；④响应 data=`{path, restoredVersionId, previousVersionId, changed:true, size, mtime}`（`previousVersionId` 为步骤①新版本 id；同内容幂等时 `changed:false, previousVersionId:null`）。审计：file_version_restored（change，仅 changed=true 时记；detail={path, versionId, previousVersionId, size}）。
- **GET /files/version/setting**：无参。响应 data=`{keepPerFile, capacityBytes, usedBytes, versionCount}`（usedBytes=SUM(size) 全表；单行缺失时返回默认值且启动 EnsureSingleton 应已写入）。审计：—。
- **POST /files/version/setting-save**：req `{keepPerFile, capacityBytes}`。校验：均为整数且范围合法（AUTH_012 fields：keepPerFile / capacityBytes）。执行：UPDATE file_version_setting + 立即裁剪（先每文件版数、再总容量，先删内容文件后删记录）→ 审计。响应 data=`{keepPerFile, capacityBytes, usedBytes, versionCount, prunedCount}`。审计：file_version_setting_updated（change，detail={keepPerFile, capacityBytes, prunedCount}）。

### 4.5 dir_quota（聚合根，v1.3 新增，⚠️A14）

#### 4.5.1 领域模型

**表结构组合**：`dir_quota` 单表（配额定义 + 最近评估结论）+ `dir_quota_alert` 单表（告警记录，隶属 dir_quota 聚合的只增账本；迁移 045）。

**dir_quota 字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 配额标识（quotaId） |
| path | TEXT | NOT NULL UNIQUE | 配额目录真实路径（PathScopeGuard 解析后的绝对路径；唯一） |
| limit_bytes | INTEGER | NOT NULL | 容量上限（字节，1 MiB~10 TiB） |
| warn_percent | INTEGER | NOT NULL DEFAULT 80 | 预警阈值百分比（1~99） |
| enabled | INTEGER | NOT NULL DEFAULT 1 | 启用开关（布尔 0/1） |
| last_status | TEXT | NULL CHECK(in ok,warning,exceeded,unavailable) | 最近评估状态（quota_status；NULL=待统计） |
| last_used_bytes | INTEGER | NULL | 最近评估已用字节 |
| last_file_count | INTEGER | NULL | 最近评估文件数 |
| last_dir_count | INTEGER | NULL | 最近评估目录数（不含根自身） |
| last_partial | INTEGER | NOT NULL DEFAULT 0 | 最近评估是否部分失败（跳过了不可读条目） |
| last_error | TEXT | NULL | 最近评估错误/不可用原因（如 not_found / not_directory / read_error / timeout / 跳过条目说明） |
| last_evaluated_at | DATETIME | NULL | 最近评估时间 |
| created_at / updated_at | DATETIME | NOT NULL | — |

**dir_quota_alert 字段清单**：

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK AUTOINCREMENT | 告警记录标识 |
| quota_id | INTEGER | NOT NULL | 所属配额（应用层级联删除） |
| path | TEXT | NOT NULL | 目录快照 |
| level | TEXT | NOT NULL CHECK(in warning,exceeded,recovered) | quota_alert_level |
| used_bytes | INTEGER | NOT NULL | 触发时已用字节 |
| limit_bytes | INTEGER | NOT NULL | 触发时容量上限 |
| used_percent | REAL | NOT NULL | 触发时占比（used_bytes*100/limit_bytes，保留 2 位） |
| created_at | DATETIME | NOT NULL | 记录时间 |

索引：`idx_quota_alert_created(created_at DESC, id DESC)`、`idx_quota_alert_quota(quota_id, created_at DESC)`。

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-17 | 配额路径唯一且受管：path 恒为受管根内真实目录路径（PathScopeGuard 校验）；同一真实路径只允许一个配额 | 创建时校验（FILE_020 重复；FILE_002/003/012）；编辑不可改 path |
| I-18 | 状态派生与告警跃迁一致：last_status 由统计结果与阈值比较得出；告警记录仅在跃迁时追加，且全局最多保留 200 条；删除配额级联删除其告警记录 | QuotaService 评估编排（D-24）；裁剪与级联在事务内 |
| I-19 | 软配额不阻断写入：任何文件写接口不读取配额状态、不因超限拒绝；评估/告警失败只影响配额视图与记录 | 结构保证（无写路径耦合） |

**领域服务**：VersionService（版本留存/恢复/裁剪/设置/路径跟随与清理编排，D-22）、QuotaService（配额 CRUD/手动刷新/即时统计/告警记录，D-23/D-24）、QuotaEvaluator（后台定时评估循环，入 main wg，可停止；D-24）、UsageWalker（遍历统计，基于 FSGateway.WalkUsage）。

#### 4.5.2 状态模型

无状态机：`last_status` 为每次评估后与阈值比较得出的派生结论（整值刷新；非流转状态）；告警记录只增；`unavailable` 为统计不可得标注。

#### 4.5.3 子流程设计

无（后台定时评估为机制链路，不构成独立聚合子流程；domain-model.md 第四部分声明）。

#### 4.5.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /files/quota/list | GET | admin+readonly | 配额清单（含最近统计） |
| /files/quota/usage | GET | admin+readonly | 任意目录即时占用统计（不落库） |
| /files/quota/alert-list | GET | admin+readonly | 配额告警记录 |
| /files/quota/create | POST | admin | 新建配额 |
| /files/quota/update | POST | admin | 编辑配额 |
| /files/quota/delete | POST | admin | 删除配额（级联告警） |
| /files/quota/refresh | POST | admin | 手动刷新某配额统计 |

**接口详情**（quota/create·update·delete·refresh 隐含 CSRF；list/usage/alert-list 查看类）：

- **GET /files/quota/list**：无参（全量，配额量级小）。处理：读 `dir_quota ORDER BY id ASC`；usedPercent 由 last_used_bytes*100/limit_bytes 计算（limit>0；未评估为 null）。响应 data=`{items:[{id, path, limitBytes, warnPercent, enabled, status(quota_status\|null), usedBytes(int64\|null), fileCount, dirCount, usedPercent(nullable), partial, lastError, lastEvaluatedAt, createdAt, updatedAt}], totals:{count, exceededCount, warningCount, unavailableCount, okCount, pendingCount}, generatedAt}`。审计：—。
- **GET /files/quota/usage**：query `{path}`。校验：path 形态（FILE_001）→ PathScopeGuard（FILE_002）→ 存在且为目录（FILE_003/FILE_012）。处理：同步遍历统计（不落库、不告警；受请求 ctx 控制；读取失败条目跳过并置 partial=true；`.dougong-trash/` 若在目录内计入占用；不跟随符号链接、跳过排除目录）。响应 data=`{path(真实路径), usedBytes, fileCount, dirCount, partial, error(string\|null), generatedAt}`。审计：—（查看类）。
- **GET /files/quota/alert-list**：query `{limit?(默认 50，上限 200)}`。校验：limit 1~200（AUTH_012 field=limit）。处理：`dir_quota_alert ORDER BY created_at DESC, id DESC LIMIT ?`。响应 data=`{items:[{id, quotaId, path, level(quota_alert_level), usedBytes, limitBytes, usedPercent, createdAt}], total, generatedAt}`。审计：—。
- **POST /files/quota/create**：req `{path, limitBytes, warnPercent?, enabled?}`。校验：path 形态（FILE_001）→ PathScopeGuard（FILE_002）→ 存在且为目录（FILE_003/FILE_012）→ 取真实路径；limitBytes 整数 1 MiB~10 TiB、warnPercent 整数 1~99（缺省 80）、enabled 布尔（缺省 true）→ AUTH_012 字段级；同一真实路径已存在配额 → FILE_020（data.path）。执行：INSERT（last_* 为 NULL/0）→ 审计（同事务可选：SQLite 侧写入与审计同事务——沿用 D-02 例外口径，审计与配置变更同事务）→ 不阻塞请求的评估（交给后台循环；下次刷新前 status=null）。响应 data=配额项（同 list 条目形状，status=null）。审计：quota_created（change，detail={id, path, limitBytes, warnPercent, enabled}）。
- **POST /files/quota/update**：req `{id, limitBytes?, warnPercent?, enabled?}`（至少一项；path 不可改）。校验：配额存在（FILE_019）；各字段范围（AUTH_012）；无变化时可幂等成功（不记审计）。执行：UPDATE 对应列 + updated_at → 审计（同事务）；下次评估/手动刷新按新阈值判定。响应 data=配额项。审计：quota_updated（change，detail={id, changed:[...], ...新值}）。
- **POST /files/quota/delete**：req `{id}`。校验：配额存在（FILE_019）。执行：单事务 DELETE dir_quota_alert WHERE quota_id=? + DELETE dir_quota WHERE id=? → 审计（同事务）。响应 data=`{id, deletedAlerts:int}`。审计：quota_deleted（change，detail={id, path}）。
- **POST /files/quota/refresh**：req `{id}`。校验：配额存在（FILE_019）。执行：`QuotaService.EvaluateOne(ctx, id)` 同步评估（与后台同锁串行；超时 60 秒按 unavailable reason=timeout 落库，不返回错误），按 D-24 状态跃迁规则写告警记录并按 200 条裁剪；返回最新配额项与本次新增告警摘要。响应 data=`{item:配额项, alertsAdded:[…同 alert 条目…]}`。审计：—（统计动作，不记审计，D-23/D-25）。
- **后台 QuotaEvaluator**：启动后 1 分钟首轮、此后每 5 分钟一轮；对全部 `enabled=1` 的配额逐个调用 EvaluateOne（单配额超时 60 秒；评估串行，互不阻塞）；`enabled=0` 的配额不评估（保留上次结论）；进程退出随 main ctx 停止；评估结果落库失败只记日志、不崩溃。

#### 4.5.5 领域事件与集成

无 MQ、无领域事件。仓储契约：`FileVersionRepository { Insert, GetByID, ListByPath, ListAll, MustUpdatePathPrefix(old,new), DeleteByID, DeleteByPathPrefix, SumSize, Count, Oldest(limit) }`；`FileVersionSettingRepository { Get, Upsert(tx) }`；`DirQuotaRepository { Insert(tx), GetByID, GetByPath, List, Update(tx), UpdateEval, Delete(tx), DeleteAlerts(tx), InsertAlert(tx), ListAlerts, PruneAlerts(keep) }`。关联域调用（出站）：AuditService.Record（account-auth OHS，R-09）。**无新增跨模块契约**（配额告警不接入监控通知渠道）；TrashIntake 不变。

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP 接口 + 进程内被依赖契约）

| 服务（接口） | 消费方 | 契约要点 |
|-------------|--------|---------|
| GET /files/path-scope/get · POST /files/path-scope/update | 前端文件管理页（admin） | 白名单配置治理（⚠️A12；同事务审计+副本刷新，D-02） |
| GET /files/entry/list | 前端文件管理页（两角色） | 目录全量投影 + 服务端排序（D-03/I-06） |
| POST /files/entry/upload · /files/upload/{chunk-init,chunk,chunk-complete} | 前端文件管理页（admin） | 直传 ≤5MiB / 分块三段式（D-04/D-10）；冲突 ask 预检（D-07） |
| GET /files/entry/download | 前端文件管理页（admin） | 单文件流式下载；审计 security（D-08/D-16） |
| GET /files/entry/archive-download（v1.4 补登） | 前端文件管理页（file.download） | 目录打包 tar.gz 流式下载；上限 10000 文件 / 1GiB FILE_017；审计 security（D-26①） |
| GET /files/upload/chunk-status（v1.4 补登） | 前端文件管理页（file.manage） | 分块续传状态查询（已收块序号，24h TTL；D-26②） |
| GET /files/trash/cleanup · POST /files/trash/cleanup/update（v1.4 补登） | 前端回收站页（读 file.view 两角色；写 file.manage） | 回收站自动清理设置（默认关 7 天，1~90；每 24h 后台清理；审计 trash_cleanup_updated；D-26③） |
| GET /files/entry/content · POST /files/entry/content-save | 前端文件管理页（admin） | 1MiB 上限 + 二进制探测（D-05）；全量覆盖最后写者胜 |
| POST /files/entry/{create,rename,move,delete} | 前端文件管理页（admin） | 整理动作；删除经 TrashService 入站同事务（D-15） |
| POST /files/entry/{chmod,chown} · GET /files/system-accounts/list | 前端文件管理页（admin） | chown 不递归（D-06）；**chmod 可选递归到目录内全部内容（v1.1 D-17：仅目录 / 上限 50000 预检零变更 / 不跟随符号链接 / 部分失败汇总）**；候选实时读取（D-14） |
| POST /files/entry/{archive,unarchive} | 前端文件管理页（admin） | archive_format 三格式；zip slip 全量预检（D-07） |
| GET /files/trash/list · POST /files/trash/{restore,purge} | 前端文件管理页（list 两角色） | 回收站治理；状态机 I-02；还原冲突决策（D-07）；**v1.2：list 响应 +source/+sourceRef（来源标记，D-19）** |
| **GET /files/entry/search · GET /files/entry/resolve（v1.3）** | 前端文件管理页（两角色） | 目录内名称搜索（不建索引/不跟随符号链接/上限截断标注）与路径输入解析（R-04 前置）；D-21 |
| **GET /files/version/list · content · setting；POST /files/version/restore · setting-save（v1.3）** | 前端文件管理页 / 在线编辑页（admin） | 文件版本历史：查看/预览/恢复/设置（默认 20 版 + 512 MiB，仅编辑保存触发，快照失败不阻断保存）；D-22；审计 file_version_restored / file_version_setting_updated |
| **GET /files/quota/list · usage · alert-list；POST /files/quota/create · update · delete · refresh（v1.3）** | 前端文件管理页「磁盘配额」视图（读三接口两角色；写四接口 admin） | 面板级目录配额（软配额）：配置 CRUD、即时统计、手动刷新、告警记录（200 条裁剪，状态跃迁才告警；不阻断写入）；D-23/D-24；审计 quota_created / updated / deleted |
| 中间件 AuthRequired / CsrfGuard / RequirePerm（权限键见 3.3） / PathScopeGuard | （复用/本模块） | 前三者 account-auth 提供；PathScopeGuard 本模块（D-01） |
| AuditService.Record | （出站调用） | 操作审计写入（R-03，D-09） |
| **TrashIntake.CheckTrashable / TrashDirectory（v1.2 提供，进程内被依赖契约）** | **site-mgmt（删除站点，api-site-mgmt.md D-25）** | **§4.3/D-18~D-20**：把调用方给定的绝对路径目录移入回收站——只做结构性校验（存在 / 是目录 / 自身非符号链接 / 非受保护目录 / 非挂载点 / 与回收站同文件系统），不做会话与路径范围校验（调用方负责）；跨文件系统拒绝、不复制；入站登记带来源标记（trash_entry.source / source_ref），file_deleted 审计与登记同事务（操作者=调用方传入的发起者）；返回 TrashID / OriginalPath / Size；拒绝码 FILE_016（data.reason 区分原因） |

**v1.2 修订**：本模块不再是服务消费终模块——除 22 个 HTTP 接口外，另提供进程内被依赖契约 TrashIntake（上表末行，site-mgmt 消费）；无新增 HTTP 端点。

### 5.2 SQL 清单

| # | SQL | 场景 |
|---|-----|------|
| 1 | INSERT INTO fs_path_scope(id,root_path,excluded_dirs,...) VALUES(1,'/','/proc,/sys,/dev',...) OR IGNORE | 启动初始化（D-02） |
| 2 | SELECT * FROM fs_path_scope WHERE id=1 | 启动加载内存副本（D-02） |
| 3 | UPDATE fs_path_scope SET root_path=?, excluded_dirs=?, updated_at=? WHERE id=1 | 白名单修改（同事务审计，D-02） |
| 4 | INSERT INTO trash_entry(original_path, trash_name, entry_type, size, operator_id, operator_name, status, deleted_at, source, source_ref) / GET by id | 入站登记（D-15 同事务；v1.2：+source/+source_ref 两列）/ 还原前置校验 |
| 5 | SELECT * FROM trash_entry WHERE status='in_trash' ORDER BY deleted_at DESC | 回收站列表（D-03/I-02） |
| 6 | UPDATE trash_entry SET status='restored', resolved_at=? WHERE id=? AND status='in_trash' | 还原（同事务 rename，I-01/I-02） |
| 7 | DELETE FROM trash_entry WHERE status='in_trash' | 清空（同事务内容删除，I-01/I-02） |
| 8 | INSERT INTO file_version(file_path, size, storage_relpath, operator_id, operator_name, created_at) VALUES(?,?,?,?,?,?) | 编辑保存留存写前版本（v1.3，D-22） |
| 9 | SELECT id, file_path, size, storage_relpath, operator_id, operator_name, created_at FROM file_version WHERE file_path=? ORDER BY created_at DESC, id DESC | 版本清单（v1.3） |
| 10 | SELECT ... FROM file_version WHERE id=? / SELECT ... ORDER BY created_at ASC, id ASC LIMIT ? | 版本内容预览 / 裁剪最旧（v1.3） |
| 11 | DELETE FROM file_version WHERE id=? / DELETE FROM file_version WHERE file_path=? OR file_path LIKE ? ESCAPE '\' | 裁剪/清理单版本 / 路径跟随清理（v1.3，目录前缀用转义 LIKE） |
| 12 | UPDATE file_version SET file_path=? WHERE file_path=? / UPDATE file_version SET file_path=? \|\| substr(file_path, ?) WHERE file_path LIKE ? ESCAPE '\' | 重命名/移动路径跟随（v1.3，D-22 ⑤） |
| 13 | SELECT keep_per_file, capacity_bytes, updated_at FROM file_version_setting WHERE id=1 / INSERT OR IGNORE INTO file_version_setting(id, keep_per_file, capacity_bytes, updated_at) VALUES(1, 20, 536870912, ?) / UPDATE file_version_setting SET keep_per_file=?, capacity_bytes=?, updated_at=? WHERE id=1 | 版本设置读取/启动 EnsureSingleton/保存（v1.3） |
| 14 | SELECT COALESCE(SUM(size),0), COUNT(*) FROM file_version | 全局已用容量与版本数（v1.3） |
| 15 | INSERT INTO dir_quota(path, limit_bytes, warn_percent, enabled, last_partial, created_at, updated_at) VALUES(?,?,?,?,0,?,?) | 新建配额（v1.3，同事务审计，D-23） |
| 16 | SELECT ... FROM dir_quota ORDER BY id ASC / SELECT ... WHERE id=? / SELECT ... WHERE path=? | 配额清单 / 寻址 / 重复检查（v1.3） |
| 17 | UPDATE dir_quota SET limit_bytes=?, warn_percent=?, enabled=?, updated_at=? WHERE id=? | 编辑配额（v1.3，同事务审计） |
| 18 | UPDATE dir_quota SET last_status=?, last_used_bytes=?, last_file_count=?, last_dir_count=?, last_partial=?, last_error=?, last_evaluated_at=? WHERE id=? | 评估结论落库（v1.3，D-24） |
| 19 | DELETE FROM dir_quota_alert WHERE quota_id=? / DELETE FROM dir_quota WHERE id=? | 删除配额（同事务级联，v1.3） |
| 20 | INSERT INTO dir_quota_alert(quota_id, path, level, used_bytes, limit_bytes, used_percent, created_at) VALUES(?,?,?,?,?,?,?) / DELETE FROM dir_quota_alert WHERE id IN (SELECT id FROM dir_quota_alert ORDER BY created_at DESC, id DESC LIMIT -1 OFFSET ?) | 追加告警记录 + 裁剪至最近 200 条（v1.3） |
| 21 | SELECT ... FROM dir_quota_alert ORDER BY created_at DESC, id DESC LIMIT ? | 告警记录列表（v1.3） |
| 22 | SELECT enabled, retain_days, updated_at FROM trash_cleanup WHERE id = 1 | 回收站自动清理设置读取（v1.4 补登，迁移 031） |
| 23 | UPDATE trash_cleanup SET enabled = ?, retain_days = ?, updated_at = ? WHERE id = 1 | 回收站自动清理设置修改（v1.4 补登，D-26③） |
| 24 | SELECT ... FROM trash_entry WHERE status='in_trash' AND deleted_at < ? | 后台清理到期条目（v1.4 补登，TrashCleanupSweeper） |

### 5.3 DDL

```sql
CREATE TABLE IF NOT EXISTS trash_entry (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  original_path TEXT    NOT NULL,
  trash_name    TEXT    NOT NULL UNIQUE,
  entry_type    TEXT    NOT NULL CHECK (entry_type IN ('file','directory')),
  size          INTEGER NOT NULL DEFAULT 0,
  operator_id   INTEGER,
  operator_name TEXT    NOT NULL,
  status        TEXT    NOT NULL DEFAULT 'in_trash' CHECK (status IN ('in_trash','restored','purged')),
  deleted_at    DATETIME NOT NULL,
  resolved_at   DATETIME,
  source        TEXT    NOT NULL DEFAULT 'file_manager',
  source_ref    TEXT
);
CREATE INDEX IF NOT EXISTS idx_trash_status ON trash_entry(status, deleted_at DESC);

CREATE TABLE IF NOT EXISTS fs_path_scope (
  id            INTEGER PRIMARY KEY CHECK (id = 1),
  root_path     TEXT    NOT NULL DEFAULT '/',
  excluded_dirs TEXT    NOT NULL DEFAULT '/proc,/sys,/dev',
  updated_at    DATETIME NOT NULL
);
```

列说明：`source`（v1.2，来源标记：file_manager=本模块 HTTP 删除入站〔缺省值〕、site_mgmt=站点管理删除站点时的根目录入站，取值域 TRASH_ENTRY_SOURCES）、`source_ref`（v1.2，来源补充标识，可空）——D-19。

**v0.8.0 迁移（v1.4 补登）**——`031_file_manager_trash_cleanup.sql`（v0.8.0 已落码；本版据实登记，不改动迁移文件）：

```sql
CREATE TABLE IF NOT EXISTS trash_cleanup (
  id          INTEGER PRIMARY KEY CHECK (id = 1),
  enabled     INTEGER NOT NULL DEFAULT 0 CHECK (enabled IN (0, 1)),
  retain_days INTEGER NOT NULL DEFAULT 7 CHECK (retain_days BETWEEN 1 AND 90),
  updated_at  DATETIME NOT NULL
);
INSERT INTO trash_cleanup (id, enabled, retain_days, updated_at)
VALUES (1, 0, 7, '1970-01-01T00:00:00Z');
```

升级测试要求：迁移 031 幂等（CREATE IF NOT EXISTS + 种子 INSERT 由迁移器保证只执行一次）；关闭自动清理时改天数仍可保存并在重新开启后生效。

**v1.2 迁移（trash_entry 加列，ADD COLUMN 型）**——文件 `026_file_manager_trash_source.sql`（编号 026 主会话已批准：工作区已登记 021 cron-backup 启停列 / 022 app-mgmt / 023 site-mgmt / 025 db-tools）：

```sql
ALTER TABLE trash_entry ADD COLUMN source     TEXT NOT NULL DEFAULT 'file_manager';
ALTER TABLE trash_entry ADD COLUMN source_ref TEXT;
```

升级测试要求：①**带数据升级**——存量行（含 in_trash / restored）升级后 source 读回 'file_manager'、source_ref 为 NULL，在站条目照常出现在回收站列表并可还原/清空；②**幂等重放**——迁移器按版本表保证不重复执行（重复 ADD COLUMN 会报错，须由迁移器保证）；③**全新安装**——003 建表 + 026 加列后的表结构与上方 DDL 一致；④**自增序号**——加列不影响 id 自增与既有主键；⑤**行为回归**——HTTP 删除入站 source=file_manager、进程内入站 source=调用方编码，GET /files/trash/list 返回两新字段，还原/清空不受影响。

**v1.3 迁移（新增 2 个迁移文件，纯建新表；编号 044 / 045 预分配——B1 用 036~039、B2 用 040~043、B3 取 044~045，B4 自 046 起）**：

```sql
-- 044_file_manager_version.sql（file_version + file_version_setting；纯建新表，无种子行）
CREATE TABLE IF NOT EXISTS file_version (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  file_path       TEXT    NOT NULL,
  size            INTEGER NOT NULL,
  storage_relpath TEXT    NOT NULL UNIQUE,
  operator_id     INTEGER,
  operator_name   TEXT    NOT NULL,
  created_at      DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_file_version_path ON file_version(file_path, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_file_version_created ON file_version(created_at, id);

CREATE TABLE IF NOT EXISTS file_version_setting (
  id             INTEGER PRIMARY KEY CHECK (id = 1),
  keep_per_file  INTEGER NOT NULL,
  capacity_bytes INTEGER NOT NULL,
  updated_at     DATETIME NOT NULL
);

-- 045_file_manager_quota.sql（dir_quota + dir_quota_alert；纯建新表）
CREATE TABLE IF NOT EXISTS dir_quota (
  id                INTEGER PRIMARY KEY AUTOINCREMENT,
  path              TEXT    NOT NULL UNIQUE,
  limit_bytes       INTEGER NOT NULL,
  warn_percent      INTEGER NOT NULL DEFAULT 80,
  enabled           INTEGER NOT NULL DEFAULT 1,
  last_status       TEXT    CHECK (last_status IS NULL OR last_status IN ('ok','warning','exceeded','unavailable')),
  last_used_bytes   INTEGER,
  last_file_count   INTEGER,
  last_dir_count    INTEGER,
  last_partial      INTEGER NOT NULL DEFAULT 0,
  last_error        TEXT,
  last_evaluated_at DATETIME,
  created_at        DATETIME NOT NULL,
  updated_at        DATETIME NOT NULL
);
CREATE TABLE IF NOT EXISTS dir_quota_alert (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  quota_id     INTEGER NOT NULL,
  path         TEXT    NOT NULL,
  level        TEXT    NOT NULL CHECK (level IN ('warning','exceeded','recovered')),
  used_bytes   INTEGER NOT NULL,
  limit_bytes  INTEGER NOT NULL,
  used_percent REAL    NOT NULL,
  created_at   DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_quota_alert_created ON dir_quota_alert(created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_quota_alert_quota ON dir_quota_alert(quota_id, created_at DESC);
```

**v1.3 升级测试要求**：
①**带数据升级**——在已迁移至 043 的库（含 trash_entry/fs_path_scope 数据）执行 044/045 → 四张新表存在且列/约束/索引与 DDL 一致；既有表与数据逐字段不变；
②**纯结构迁移**——迁移文件不含任何 INSERT/seed；全新安装启动后 `file_version_setting` 由 EnsureSingleton 幂等写入一行 (keep_per_file=20, capacity_bytes=536870912)；重复启动不重复插入、不覆盖用户已改值；
③**幂等重放**——迁移器按版本表保证 044/045 不重复执行；
④**约束测试**——dir_quota.path 重复 INSERT 报 UNIQUE 违例（接口层映射 FILE_020）；last_status/level 非法值报 CHECK 违例；file_version.storage_relpath 重复报 UNIQUE；
⑤**行为回归**——content-save 留存旧内容后 `GET /files/version/list` 可见，恢复后文件内容与元数据正确且新增一条版本记录；裁剪先按版本数后按容量；dir_quota 评估写回 last_* 并在跃迁时写告警、200 条裁剪与级联删除生效；服务重启后 EnsureSingleton 不破坏既有设置。

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.0 | 2026-11-12 | initial | 首次生成：22 个 HTTP 接口（/files/{path-scope,entry,upload,trash,system-accounts}/*，读=GET/写=POST；查看类 entry/list 与 trash/list 两角色，白名单配置/全部写/下载/编辑读取 admin+CSRF）+ 2 表 DDL（trash_entry 唯一持久化业务对象 + fs_path_scope 单行配置）+ 1 个 FSGateway 文件系统网关契约 + 15 错误码（FILE_001~015）+ 复用 account-auth 码族（AUTH_001/002/003/008）+ 5 枚举引用（archive_format/trash_entry_status/file_type D2 已定稿，panel_role/audit_action/audit_result 引用，无新增）+ 14 审计动作常量 + 16 项设计决策（D-01 两步校验、D-02 配置单行表即予生效、D-03 全量不分页、D-04 分块 5MiB、D-05 编辑 1MiB+二进制探测、D-06 不递归、D-07 onConflict 预检零落盘、D-08 下载审计 security、D-09 审计非同事务降级+两处例外、D-10 分块任务内存态、D-12 操作者快照、D-13 同名直接错误、D-14 候选实时读、D-15 入站同事务+EXDEV 降级、D-16 校验先行开流）；关闭 prd-file-manager.md 待对齐-1~-7；无旧版对比 | — **代码对齐订正（不升版本，2026-12-01）**：错误码表「说明」列的用户可见文案逐字对齐 backend/internal/errcode 现行消息（提交 c9312a3 文案净化 + v0.7 新增码；语义注记、data 字段与行为约定全部保留）；契约与行为零变化|
| v1.1 | 2026-11-30 | interface_changed（additive）/ rule_changed / rule_added | v0.7 迭代增量（d0-clarification-v0.7-iteration-2026-11-30.md 批4 B4 文件递归 chmod 选项；prd-file-manager.md v1.1）：**①interface_changed（additive，接口数 22 不变）**——POST /files/entry/chmod 请求 +可选 `recursive`（缺省 false，缺省行为与 v1.0 一致）、响应 +`recursive/appliedCount/skippedCount/failedCount/failures[]`；**②rule_changed**——D-06 由「chmod 不提供递归」修订为「chmod 可选递归（默认关）、chown 维持不递归」，1.2 边界同步；**③rule_added**——D-17 递归 chmod 规则（仅目录可递归 FILE_001 / 清点上限 CHMOD_RECURSIVE_MAX_ENTRIES=50000 超限 FILE_011 零变更拒绝 / 不跟随符号链接计入 skippedCount / 先目标自身后子项 / 子项部分失败不回滚如实汇总 failures≤20 条 / 审计 detail 扩字段）、不变量 I-11、领域服务 MetaService 递归编排、FSGateway +CountTree/+ChmodTree、常量 +2（CHMOD_RECURSIVE_MAX_ENTRIES / CHMOD_FAILURES_LIST_MAX）、FILE_011 适用范围扩、幂等语义补充；**错误码/枚举/审计动作码/DDL/配置项零新增**；递归确认交互归 D4（PageSpec v1.2） | 1.2 / 1.3（D-06 修订、D-17 新增）/ 3.4 / 4.2.1 / 4.2.4 / 4.2.5 / 5.1 / 6.1 |
| v1.2 | 2026-11-30 | event_added（被调用契约 OHS）/ table_changed（field_added）/ interface_changed（additive）/ rule_added | 新裁决登记（用户选定「删除站点时勾选连网站根目录一起删，根目录移入文件管理的回收站」，ADR-021 口径；消费方 site-mgmt〔批1〕，prd-file-manager.md v1.2）：**①event_added（被调用契约 OHS）**——新增 §4.3 进程内被依赖契约 `TrashIntake { CheckTrashable; TrashDirectory(TrashDirectoryRequest) → TrashDirectoryResult{TrashID, OriginalPath, Size} }`（由本模块 Service 实现、main 装配注入 site-mgmt）；本模块由「服务消费终模块」改为有对外契约（1.4/1.5/4.1.5/4.2.5/5.1 修订）；**②rule_added**——D-18 契约与安全边界（调用方负责操作者权限与路径范围判断；本契约只做结构性校验：绝对路径/存在/是目录且自身非符号链接/非受保护目录〔文件系统根、TRASH_PROTECTED_DIRS、面板数据目录、回收站目录及其祖先〕/非挂载点/同文件系统）、D-19 来源标记与审计归属（trash_entry +source/+source_ref；入站审计归本模块与登记同事务、复用 file_deleted 并扩 detail；业务审计归调用方）、D-20 跨文件系统拒绝不复制；不变量 I-12；常量 +3（TRASH_PROTECTED_DIRS / TRASH_ENTRY_SOURCES / TRASH_SOURCE_REF_MAX）；**③table_changed/field_added**——trash_entry +source（NOT NULL DEFAULT 'file_manager'）/+source_ref（迁移 026，ADD COLUMN 型，编号 026 主会话已批准；五项升级测试要求见 5.3）；**④interface_changed（additive，HTTP 接口数 22 不变）**——GET /files/trash/list items[] +source/+sourceRef；trash_restored 审计 detail +source；**⑤错误码 +FILE_016 DIR_NOT_TRASHABLE**（仅进程内契约返回，data.reason ∈ protected / mount_point / cross_device / symlink）；3.2 +面板数据目录与 site-mgmt 两行，3.3 +进程内契约权限说明；**枚举/配置项零新增**；D4 见 PageSpec v1.3（回收站「来源」列）；**同日收尾订正（不升版本）**：文档头「接口规约」由「无激活技术栈」改为 go-vue3 栈规约现状口径（沿 api-docker-mgmt.md / api-firewall.md 先例；接口 / DTO / 错误码零变更）；**Gate 1 订正（不升版本，2026-11-30）**：W-03——D-18 理由列与 3.4 常量表改为「系统关键目录清单由本模块单方维护（TRASH_PROTECTED_DIRS），site-mgmt 只维护 PANEL_OWNED_DIRS（面板自有目录）」（对侧 PROTECTED_ROOT_PATHS 已移除，2026-11-30 用户裁决），D-19 审计示例键名 rootDirTrashed 统一为 rootTrashed（与 api-site-mgmt.md D-25 实际用法一致）；I-05——§4.3 契约代码块后加注 `*authsvc.Identity` 的实际导入路径（internal/service/auth，package auth），代码块原文不改写（保持与转交批1 的副本一致）；I-07——§4.3 校验顺序表头注明第 1 步的来源两项（source / sourceRef）仅 TrashDirectory 执行、CheckTrashable 不校验；I-09——执行步骤②与对接注意⑤补「目录大小统计需遍历子树、耗时随目录规模增长，很大的站点根目录下请求会变慢（与既有 HTTP 删除路径同口径），可传带超时 ctx」；I-10——D-09 中回收站入站同事务规则的引用由 D-12 订正为 D-15；**防御性补强（主会话采纳，不升版本）**——D-18 / §4.3 校验顺序第 4 步 / §4.3 职责划分表 / 3.4 常量表 / 对接注意⑥ / 实现前置：面板自有目录清单 `PANEL_OWNED_DIRS`（nginx 配置根、面板数据目录及其 conf.backup·certs 子目录、证书验证目录、数据库工具程序目录）在**装配期注入本契约保护集**，TrashDirectory 对其本身及上下级恒拒（FILE_016 reason=protected），不再依赖调用方自觉（当前唯一调用方 site-mgmt 自拒为第一道，本模块为兜底）；**TrashIntake 接口签名与字段不变，§4.3 代码块与转交批1 的副本仍逐字一致** | 1.1 / 1.2 / 1.3（D-18~D-20 新增）/ 1.4 / 1.5 / 3.2 / 3.3 / 3.4 / 4.1.1 / 4.1.4 / 4.1.5 / 4.2.5 / 4.3（新增）/ 5.1 / 5.2 / 5.3 / 6.1 |
| v1.3 | 2026-12-21 | interface_added×14 / table_added×4 / enum_added×2 / rule_added / field_added（additive） | v0.8.1 B3 文件管理增强（输入 prd-file-manager.md v1.3 FR-21~26、D1 三文档 v1.3、domain-model.md v1.35、d0-clarification-v081-2026-12-20.md §1.1 第 7 项 / §3；**ADR-040 设计默认待复核**）：①**interface_added×14**（文档口径 22→36；既有未登记 4 条归 B5）——GET /files/entry/search、GET /files/entry/resolve；GET /files/version/{list,content,setting}、POST /files/version/{restore,setting-save}；GET /files/quota/{list,usage,alert-list}、POST /files/quota/{create,update,delete,refresh}；②**interface_changed（additive）**——POST /files/entry/content-save 响应 +versionId/versionRecorded（写前内容留存版本，失败不阻断保存）；③**table_added×4**——file_version、file_version_setting（迁移 044 `044_file_manager_version.sql`）、dir_quota、dir_quota_alert（迁移 045 `045_file_manager_quota.sql`）均纯建新表；版本内容存面板数据目录 file-versions/；单行设置由 EnsureSingleton 写入（迁移不含种子行）；④**enum_added×2**——quota_status{ok,warning,exceeded,unavailable}、quota_alert_level{warning,exceeded,recovered}；⑤**rule_added**——D-21 搜索与路径解析、D-22 文件版本历史、D-23 目录配额、D-24 配额评估与告警、D-25 权限审计与边界；不变量 +I-13~I-19；领域服务 +VersionService/QuotaService/QuotaEvaluator/UsageWalker；FSGateway +SearchTree/WalkUsage/版本存储三方法；仓储契约 +3；⑥**错误码 +FILE_018~020**（模块 16→19；代码既有 FILE_017 归 B5）；审计动作码 +5（file_version_restored / file_version_setting_updated / quota_created / quota_updated / quota_deleted；手动刷新不记审计）；⑦常量 +8 行（搜索/版本/配额）；枚举引用零变更；无新增配置键；**无新增跨模块契约**（配额告警不接入监控通知渠道）；接口规约三段式 36/36；M1~M5 自检通过 | 1.1 / 1.2 / 1.3（D-21~D-25 新增）/ 1.4 / 1.5 / 3.1 / 3.3 / 3.4 / 4.2.4 / 4.2.5 / 4.4（新增）/ 4.5（新增）/ 5.1 / 5.2 / 5.3 / 6.1 |
| v1.4 | 2026-12-21 | interface_added×4 / table_added×1 / rule_added / field_added | v0.8.0 已发布能力文档同步补登（D0 §1.2「文档同步欠账」；用户 2026-12-21 确认「归 B5 文档同步」）：①**interface_added×4**（文档口径 36→40）——GET /files/entry/archive-download、GET /files/upload/chunk-status、GET /files/trash/cleanup、POST /files/trash/cleanup/update；②**错误码 +FILE_017 ARCHIVE_DOWNLOAD_LIMIT**（模块 19→20）；③**审计动作码 +trash_cleanup_updated**（change）；④**table_added**——trash_cleanup 单行配置表（迁移 031，v0.8.0 已落码，本版补登）；⑤**rule_added**——D-26（打包下载/断点续传/自动清理）；CHUNK_TASK_TTL 1h→24h 订正、常量 +2 行；⑥**权限键映射补登**（file.view / file.download / file.manage，对齐 account-auth v2.12 §D 与 B4 代码现况；内置角色行为不变）；⑦接口边界/上下文映射/5.1/5.2/5.3 同步；**无新增设计默认**（均以已发布代码为准） | 1.2 / 1.3（D-26）/ 1.4 / 1.5 / 3.3 / 3.4 / 4.1.4 / 4.2.4 / 5.1 / 5.2 / 5.3 / 6.1 |
| v1.3（Gate 1 订正，不升版本） | 2026-12-21 | rule_changed（文档口径订正） | Gate 1 订正落实（05-reports/gate1-v081-B3-2026-12-20.md，用户裁定 2026-12-21）：①**W-10**——文头接口规约持久化行改为「trash_entry + fs_path_scope（既有）+ file_version / file_version_setting（044）+ dir_quota / dir_quota_alert（045）；file_entry 仍实时投影不落库；版本内容存面板数据目录 file-versions/」（与 1.2 与存储的关系、5.3 DDL 一致）；②**I-08**——D-24 ④ 告警跃迁自问式留痕改为陈述句（元数据与行为零变更）；③**设计默认确认**——状态行 ⚠️A13~A15 由「设计默认、待用户复核」改为「用户 2026-12-21 已确认」（原条目文字保留） | 文头接口规约、1.3（D-24）、6.1 |
| v1.4（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | rule_changed（文档口径订正） | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：①**W-03**——3.1 路径格式行补「既有偏差登记（不改）：`POST /files/trash/cleanup/update` 为 v0.8.0 已发布路径，四段式，作为永久例外保留（沿 monitoring v1.5 3.1 先例）」；②**W-08**——现况描述旧守卫名 RoleRequired 订正为 RequirePerm（权限键见 3.3）（1.5 / 3.1 / 3.2 / 5.1）；③**W-07**——输入指针升 prd-file-manager.md v1.4 / domain-model.md v1.37；④**W-02**——`trash_cleanup_updated` 已登记 api-account-auth.md §3.4 字典（前端 AUDIT_ACTION_TEXT 已同步）（3.4 注记同步）；零接口 / 零错误码 / 零 DDL / 零枚举变更 | 3.1 / 3.2 / 3.4 / 5.1 |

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

语义化版本：vMAJOR.MINOR——结构/接口增删改升 MAJOR；字段/枚举/规则微调升 MINOR；本文档随模块迭代在 6.1 追加行。
