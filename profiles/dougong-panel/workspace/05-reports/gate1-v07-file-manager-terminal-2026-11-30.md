# Gate 1 报告 — v0.7 迭代设计→代码门控（file-manager + terminal）

- **日期**：2026-11-30
- **增量**：d0-clarification-v0.7-iteration-2026-11-30.md（D0 报告）批4 后两个模块——file-manager：B4 递归 chmod、回收站对外入站 TrashIntake（迁移 026、FILE_016、C-06-05）；terminal：B3 空闲临期预告、E2 粘贴大文本确认、托管会话（TerminalSessionHost / HostedMeta，D-12）
- **复核人**：Gate 1 只读子代理（范围：两模块 7 份文档 + 聚合文档对应段 + 分派的 5 项跨模块契约的本侧核对；只读，未改任何设计文档 / 聚合文档 / INDEX / 代码）
- **文档基线**（文档头实测）：file-manager——BA v1.2 / AA v1.2 / FL v1.2 / prd v1.2 / api v1.2 / PageSpec admin v1.3 / readonly v1.3；terminal——BA v1.4 / AA v1.2 / FL v1.2 / prd v1.4 / api v1.5 / PageSpec admin v1.4 / readonly v1.2。对侧与聚合：api-docker-mgmt v1.3、api-site-mgmt v3.0、api-panel-core v3.2、domain-model v1.30、function-list v2.11、business-arch v2.10

## 1. 机械核验（实跑；脚本在 `E:\Temp\dg-v07\gate1\fmterm\`）

| # | 检查 | 方法 | 结果 |
|---|------|------|------|
| M1a | 版本头 = 更新记录最新行；「最后更新」有说明 | mech1.py（读 bytes 解析表头与变更行，取最大版本） | 14/14 一致；14/14「最后更新」带说明 |
| M1b | 「输入 / 唯一数据源」指针 = 对方当前版本 | mech1.py | 唯一数据源 4/4 当前（api-file-manager v1.2、api-terminal v1.5）；输入行 13 处当前、5 处过时（3 处文档版本 + 2 处「D1 三文档 v1.2」，见 W-04） |
| M2 | 接口表 / 3.3 矩阵 / 5.1 清单端点集合；三段式；方法与权限 | mech2.py（合并书写的条目展开后比） | file-manager 22/22/22、terminal 2/2/2，差集为空；24 条路径全为 `/domain/resource/action`；方法、admin/readonly、CSRF 列 0 处不一致 |
| M3 | api 枚举表取值 = 枚举池；本迭代新增值入池；池无重号 | mech2.py | 12 行枚举引用逐值一致；terminal_end_reason 7 值、terminal_identity_source 3 值与池相同；池 65 个标识、0 重号、0 同标识异值 |
| M4 | 改动段落无未闭合的过时状态词 | mech1.py（git diff HEAD 的 + 行扫描） | 「需入池 / 待入池」残留全部带「已入池」后续说明（0 未闭合）；另有 9 处过时状态词（W-01 / W-02） |
| M5 | 表格列数、代码围栏、CR、章节编号 | mech1.py / mech4.py | 14 份 CR=0；围栏成对；249 张表 0 行列数不齐；子章节编号连续（两份 api 无第 2 章，为单聚合根的声明裁剪） |
| S7 | admin Action 表 ↔ api 接口；readonly 可达 = 矩阵 ✓；负空间逐项对应 | mech2.py | file-manager 22 Action = 22 接口，readonly 2 = ✓2，负空间 20 名 = ✗20（15 行）；terminal 2 = 2，readonly 0 = ✓0，负空间 2 = ✗2 |
| S8 | PageSpec 字典 Key 取值 = 枚举池 | mech2.py | file-manager 4 行、terminal 3 行全部一致 |
| 错误码 | 新增码有定义；前缀属本模块；无撞码；RATE_LIMITED 在提供方有定义 | mech2.py（全 api 目录 + backend/internal/errcode） | FILE_016 仅 api-file-manager 3.4 定义（backend 现有 FILE_001~015）；SITE_018 在 api-site-mgmt 3.4；RATE_LIMITED 在 api-panel-core 3.4；FILE_/TERM_ 无跨模块撞码 |
| 迁移 | 迁移号 = D0 §4 终表；不与现有文件撞号 | mech2.py（列 backend/internal/store/migrations） | 现有 001~020（最高 020）；026_file_manager_trash_source.sql 未占用；003 建表 + 026 两列 = api 5.3 DDL |
| 子模块编码 | 新增编码在 AA 与 FL 同现；全工作区无跨模块重号 | mech2.py | C-06-05（AA 10 / FL 2 / PRD 3）、S-40-03（9/5/3）、C-11-04（9/1/3）；C-06- / S-40- / C-11- 仅在本模块 AA 定义 |
| 契约代码块 | TerminalSessionHost / HostedMeta 字节级比对 | mech2.py（截取两处代码块比 bytes） | 完全一致：1242 字节 / 17 行，sha256 前缀 88faefe8c98a2912（api-terminal.md:243 起、api-docker-mgmt.md:580 起），CR 均为 0 |
| 残留旧口径 | 「仍在运行 → self_close」「被停止或删除」只应出现在更新记录 | mech2.py（按所在章节区分正文 / 变更记录） | 「仍在运行 → self_close」仅 api-terminal.md:347（v1.5 变更行引旧写法）；正文 13 处「仍在运行」均为新口径（其中 api-terminal.md:267 为 Wait 语义，与归因无关）；「被停止或删除」正文仅 api-terminal.md:7 且带「v1.5 已统一」注 |
| 计数 | FL 菜单行、PRD N2 分支、PageSpec 第 8 节行数 | mech2.py / mech3.py | FL file-manager 19/3、terminal 5/0（与自述一致）；PRD N2 24 / 23（与自述一致）；admin PageSpec 第 8 节 15 行 / 21 行（terminal 脚注写 19 项，见 W-06） |

## 2. G1-01~G1-11 逐项结论

| 项 | 结论 | 证据 |
|----|------|------|
| G1-01 架构文档一致 | 通过 | BA/AA/FL 与 PRD/API 同口径：file-manager L4 19→20（BA v1.2 2.3.1.5、AA 2.1.1.5、FL 附录A）；terminal L4 11→13（BA 2.2.1.3 / 2.2.2.4、AA S-40-03 / C-11-04）；「容器内终端二期」「消费终模块」两处边界修订三文档同改 |
| G1-02 PRD 覆盖 | 通过 | file-manager：B4（prd FR-12，含属主不递归、仅目录、二次确认）、对外入站（FR-20，只读仅看来源、无触发路径）；terminal：B3（FR-12，硬上限不预告）、E2（FR-13，服务端不强制）、托管会话（FR-14，仅管理员）；两角色与「不做」边界齐备 |
| G1-03 API 完整 | 通过 | chmod：req `recursive?`（布尔、缺省 false）、响应 5 个新增字段、FILE_001/011/013 分支、admin+CSRF；trash/list +source/+sourceRef；WS ready limits +2、idle_warning 帧；TrashIntake 与 TerminalSessionHost 的签名、校验顺序、错误映射、幂等齐备；变更类型均如实标 additive |
| G1-04 交互覆盖 | 通过 | file-manager 列表 / 回收站 / 编辑三类页 + 权限弹窗递归确认；terminal code 型页 + 预告条 + 粘贴确认弹窗 + 4.5 复用约定；两份 readonly 负空间显式 |
| G1-05 api ↔ PageSpec 字段 | 通过 | chmod 请求 `{path, mode, recursive}` 与响应 appliedCount / skippedCount / failedCount / failures[{path, reason}]（PageSpec 4.4.4）；trash/list items 8 键（4A.2）；ready limits、idle_warning 的 remainingSeconds、data.target（terminal 第 2/3/6 节、4.5）逐字对齐 |
| G1-06 状态定义 | 通过 | terminal 仍只有「活跃→断开」，7 类触发与判定方列全（api 4.1.2）；idleWarned 明示为瞬时标记非状态（I-08、PRD 第六部分辨析⑤⑥）；trash_entry 状态机不变，递归过程与入站拒绝均声明为非状态 |
| G1-07 枚举统一 | 通过 | 见 M3 / S8；TRASH_ENTRY_SOURCES 声明为模块常量（I-01） |
| G1-08 路径规范 | 通过 | 见 M2 |
| G1-09 changelog | 通过 | 14/14 有本轮变更行；terminal 6.1 排序已为降序（批4 范围外发现 #5 已闭合） |
| G1-10 INDEX | 通过 | INDEX.md:95-106、131-142：requirement / api / interaction 三行的版本号与文档头逐一相同（BA v1.4、prd v1.4、api v1.5、PageSpec v1.4/v1.2；BA/AA/FL/prd v1.2、api v1.2、PageSpec v1.3/v1.3）；gates.gate1 两行仍是 2026-11-14 轮记录，待主会话本次写回 |
| G1-11 跨阶段一致 | 通过 | domain-model.md:287 trash_entry +source/+source_ref、:307-309 terminal_session 托管变体与两枚举取值 = api；PageSpec Action ↔ api 见 S7 |

CH 条目取舍：引擎 CH 系列为演示栈（MQ、TransactionTemplate、VARCHAR(32) 主键、标签池、审批回调等）编写，与 go-vue3 及本两模块（无 MQ、无审批、SQLite 自增主键沿既有）不适用，未逐条列；适用的 GL-009/010/011、GL-021/022、CT-001~005、CT-007 已由 M2 / M3 / S7 / S8 覆盖。

## 3. 裁决符合性（D0 §1.2 / §3 / §4 / §8）

| 裁决 | 落点 | 结论 |
|------|------|------|
| B4 递归 chmod 默认关；勾选递归；取消仅当前对象 | prd-file-manager FR-12；api D-06 / D-17；admin PageSpec 4.4.4 | 一致 |
| §8.1 上限 5 万条、文件与目录同权限值、部分失败返回汇总 | api D-17 ②④⑤、常量 CHMOD_RECURSIVE_MAX_ENTRIES；PRD FR-12；PageSpec 4.4.4 | 一致 |
| B3 空闲临期预告；§8.1 阈值 5 分钟；不新增会话状态 | prd-terminal FR-12；api D-10 / I-08；PageSpec 第 6 节 | 一致 |
| E2 超阈值弹确认；配置文件可调；可勾选「不再提示」 | prd-terminal FR-13；api D-11；PageSpec 4.2 / 4.4 | 一致 |
| §8.1「不再提示」只对当前终端标签页生效 | api D-11 ②、PageSpec 4.4、BA 2.2.1.3、FL 附录B | 设计一致；prd 待对齐-7 与 FL 仍写「待裁决」（W-02） |
| Q10 / §8.1 站点根目录移入文件管理回收站（ADR-021） | prd-file-manager FR-20；api D-18~D-20、§4.3；PageSpec 4A.2 | 一致 |
| §3 主会话裁定：以 terminal 的 PtyHandle 形态为准，docker 侧 ExecPty 适配 | api-terminal 3.2、4.1.4 被调用方约定；api-docker-mgmt 4.4.5 | 一致 |
| §3 + §8.4：暂停不结束通道；target_gone = 被停止、重启或删除；归因框架四点 | api-terminal D-12 ④、3.4、4.1.1、4.1.2、4.1.4「归因框架与承载方义务」；prd FR-11 / FR-14 / 状态表 / N2；BA 2.2.2；admin PageSpec 第 3/6 节 | 一致（四点全部落地） |
| §3 模块编码：批4 既有模块内递增 | C-06-05、S-40-03、C-11-04；S-78~S-81 未用 | 一致 |
| §4 迁移号终表 026 file-manager（trash_entry 加 source / source_ref） | api 5.3；prd 说明行；domain-model :287；INDEX | 一致（prd 状态列仍写「待主会话确认」，W-01） |
| §4 错误码只在所辖模块号段接力；公共码由提供方定义 | FILE_016（file-manager）；terminal 零新增；RATE_LIMITED 引用 panel-core | 一致 |
| §4 新增入口逐个核验；确认类按钮不得自带执行 | 见第 5 节后「入口可达性」 | 一致 |
| §4 ADD COLUMN 型迁移同样要重放升级测试 | api-file-manager 5.3 五项升级测试要求 | 一致 |
| §4 用户文案不出现内部术语 | PageSpec 新增文案自查行（file-manager 第 8 节 15、terminal 第 8 节 16 / 19 / 21）逐句核对 | 一致 |
| §8.4「需入池 / 待入池」更新为已入池 | terminal 五份文档 | 一致（file-manager 无此项） |
| §2 回收站自动清理 / 断点续传 / 目录打包下载不做 | prd-file-manager OUT-3/4/5 | 一致 |

## 4. 跨模块契约核对（本侧）

| # | 契约 | 本侧 ↔ 对侧 | 结论 |
|---|------|-------------|------|
| 1 | terminal 提供 TerminalSessionHost / HostedMeta → docker-mgmt 容器内终端 | api-terminal.md §4.1.4 ↔ api-docker-mgmt.md §4.4.5：代码块 1242 字节完全一致（方法 4 个、HostedMeta 字段 7 个、ClassifyEnd 签名）；D0 §8.4 四点在 §4.1.4「归因框架与承载方义务」1~4 条逐条落地，与对侧 D-22（不存在 / 未运行 → target_gone；运行中比对启动时间，晚于 → target_gone、早于 → self_close、相等或取不到从严；复核失败 → network_error）、Kill / Wait 语义（Wait 返回值不参与归因与审计、清理先 Kill 后 Wait、Kill 不触发归因）一致；cause 取值仅对侧 §4.4.5 定义，本侧引用其 D-22（节号略偏，不影响实现） | 一致 |
| 2 | file-manager 提供 TrashIntake → site-mgmt 站点删除 | api-file-manager.md §4.3 ↔ api-site-mgmt.md D-25 / SITE_018 / 3.2 / 5.1：方法名、入参（DirPath / Source=site_mgmt / SourceRef≤255 / Actor）、返回（TrashID / OriginalPath / Size ↔ trashId / trashOriginalPath / trashSize）、错误映射（FILE_001/003/012/016 四个 reason / 013 入 warnings）、调用时序（预检 + reload 成功后执行）、失败语义（零变更、站点删除成立 + 告警）逐项一致。**不一致一处**：本侧 D-18 与 3.4 常量表写「与 api-site-mgmt.md PROTECTED_ROOT_PATHS 一致（各自维护常量）」，对侧已移除该常量并声明「系统关键目录清单归 file-manager」（W-03，无功能缺口） | 一致（1 处过时表述） |
| 3 | terminal 消费 panel-core 访问频次（D-P24） | api-terminal 3.1「访问频次」行 ↔ api-panel-core D-P24 ④⑤⑧：WebSocket 仅握手计一次、HTTP 429 + Retry-After + RATE_LIMITED、`ratelimit.global_per_minute` 默认 600；两个新配置键在 api-panel-core 3.4「他模块配置键汇总登记」:221-222 登记（默认 30 / 4096、0 = 不设限、非法启动失败） | 一致 |
| 4 | 容器内终端 2 端点的 Action 归属 | terminal admin PageSpec 第 2 节（2 Action，注明归 docker-mgmt）↔ docker-mgmt admin PageSpec 第 2c 节（containerTerminalCheck / containerTerminalConnect 两行）+ 5.9；readonly：terminal 注明归 docker-mgmt readonly 第 2c 节，该节确有 2 端点负空间；对侧 api 3.3 两端点 admin ✓ / readonly ✗ | 一致（无重复登记、无遗漏） |
| 5 | terminal 收尾订正后无残留旧口径 | 见机械表「残留旧口径」；admin PageSpec 第 3 节文案与第 6 节映射均为「容器已停止、重启或已删除」；readonly 唯一数据源 = api v1.5 | 通过（第 8 节自查行 19 / 20 仍带旧文案，见 W-06） |

**入口可达性**（新增按钮 / 弹窗逐个走「触发→弹窗→Action→端点」）：
- 权限弹窗「应用到目录内全部内容」：行操作「权限」→ 权限弹窗（仅目录渲染、每次重置）→ 勾选后点「保存」不提交，弹强确认 →「确认执行」才发 1 个 `entryChmod {path, mode, recursive:true}`；「取消」回权限弹窗；未勾选点「保存」发 1 个 `{path, mode}`。
- 回收站「来源」列：只读展示，无按钮。
- 空闲预告条「继续使用」：发 1 帧 resize（非写请求）；粘贴确认弹窗：弹窗打开不写入，「继续粘贴」唯一触发下发；预告条与「不再提示」均按标签页独立（每标签一份状态，等价于带 key）。
- 容器终端入口归 docker-mgmt PageSpec 5.9（「终端」按钮只开窗口，预检通过后才连接；同页单窗口）。

**PageSpec 第 8 节抽查**（FX 清单全文不可用，替代做法）：file-manager admin 第 8 节行 2 / 8 / 14 / 15 / 16、readonly 行 2 / 7；terminal admin 行 2 / 6 / 13 / 14 / 17 / 18 / 19 / 20 / 21、readonly 行 7 / 8。逐行到所引章节核对：除 terminal 行 19 / 20 的文案已被 v1.4 取代（W-06）外，声明均属实。

## 5. 发现清单

| 编号 | 级别 | 文件 + 位置 | 问题 | 证据 | 建议修法 |
|------|------|-------------|------|------|----------|
| W-01 | WARN | prd-file-manager.md:285、305、340、345 | 过时状态词：迁移 026「待主会话确认」「聚合文档待同步」 | 同一行的正文已写「主会话已批准」；D0 §4 终表与 api 5.3 已定 026；domain-model.md:287 已含两列 | :285 状态列改「已登记（迁移 026 主会话已批准）」；:305、:340 删「聚合文档待同步」字样；:345 改「迁移 026」；:353 变更行补「（后已批准）」 |
| W-02 | WARN | prd-terminal.md:254、316；function-list-terminal.md:162 | 「本次会话不再提示」作用域仍标「待裁决 / 待主会话裁决」；影响范围表仍写「不改其文档」「跨模块待同步」 | D0 §8.1 已接受「只对当前终端标签页生效」；api-panel-core v3.1 3.4 已登记两键；枚举已入池、docker 文档 ready 帧样例已补 | 待对齐-7 改「已裁决（D0 §8.1：当前标签页）」；FL 附录B 同改；影响范围表「跨模块」行改为已完成口径 |
| W-03 | WARN | api-file-manager.md:46（D-18）、:180（3.4 常量表） | 称 TRASH_PROTECTED_DIRS「与 api-site-mgmt.md PROTECTED_ROOT_PATHS 一致（各自维护常量）」，对侧已删除该常量 | api-site-mgmt.md:249「原 PROTECTED_ROOT_PATHS 移除…系统关键目录清单归 file-manager」 | 两处改为「系统关键目录清单由本模块单方维护（TRASH_PROTECTED_DIRS），site-mgmt 只维护 PANEL_OWNED_DIRS」 |
| W-04 | WARN | prd-terminal.md:8；api-terminal.md:8；application-arch-terminal.md:13 | 输入指针过时 | 「D1 三文档（BA/AA/FL v1.2）」而 BA 实为 v1.4；AA 1.1 写 BA v1.2；api 输入写 api-panel-core v3.0（现 v3.2）、domain-model v1.11（现 v1.30）；api-file-manager.md:8 的 domain-model v1.5 同属历史锚点 | 指针改当前版本（BA v1.4、api-panel-core v3.2、domain-model v1.30） |
| W-05 | WARN | function-list.md:1408；business-arch.md:545 | 聚合文档 terminal 增量行版本号停在收尾订正前 | 写 BA v1.3 / PRD v1.3 / API v1.4 / admin PageSpec v1.3，实为 v1.4 / v1.4 / v1.5 / v1.4 | 主会话同步脚本补一轮 |
| W-06 | WARN | interaction/admin/terminal/terminal.md:235、221、222 | 脚注「第 8 节自查 19 项」实为 21 行；第 8 节行 19 / 20 仍写 v1.3 及以前的 target_gone 文案（已被行 21 取代） | mech2.py 计数 21；行 21 为现行文案 | 脚注改「21 项（+v1.3 1 项 +v1.4 1 项）」；行 19 / 20 末尾加「（文案已于 v1.4 更新，见行 21）」 |
| W-07 | WARN（需主会话裁定） | interaction/admin/terminal/terminal.md:117（4.4） | 粘贴确认弹窗把 Enter 默认映射到「继续粘贴」 | 行文「Enter/Esc 默认映射到「继续粘贴」/「取消」（NModal 默认行为保留）」；NModal 并无 Enter 默认行为，需显式实现；粘贴后习惯性回车会直接确认，削弱 D0 Q6「超阈值弹确认」的防误触目的 | 两种判法：按设计选择计 INFO；按「用户应知情」计 WARN。建议 Enter 不绑定或绑定「取消」，仅鼠标点击「继续粘贴」生效；若保留，宜让用户确认 |
| I-01 | INFO | api-file-manager.md:181（3.4 常量表）；admin PageSpec 第 3 节 | TRASH_ENTRY_SOURCES（file_manager / site_mgmt）声明为模块常量而非枚举池条目，与 cron_source、site_origin 两个「来源」字段入池的先例不同；取值在 api 与 PageSpec 一致，不影响实现 | 3.4 常量表；PageSpec 第 3 节局部常量 | 可择机入池，本轮无需改 |
| I-02 | INFO | api-file-manager.md、api-terminal.md | 两份 api 均无第 2 章（单聚合根，文内声明不适用）；6.1 变更记录一份升序、一份降序 | mech4.py 章节编号；mech1.py order 列 | 无需改 |
| I-03 | INFO | interaction/admin/file-manager/file-manager.md:320-334；readonly :95 | admin 第 8 节编号跳过 13（共 15 行，与脚注一致）；readonly 第 8 节行 2 的分项相加为 21 而总数写 20（总数正确，历史行） | mech2.py：负空间 20 = ✗20 | 编号补齐或注记；分项「元数据 3 项」应为 2 项 |
| I-04 | INFO | interaction/readonly/terminal/terminal.md:70；04-business-enum.md:49-50；domain-model.md:133 | 只读 PageSpec 第 8 节行 5 仍写「FL v1.0」（现 v1.2）；枚举池与 domain-model 把两个增补值归到 api-terminal v1.4（实为 v1.3 增补、v1.5 统一口径） | 行号如左 | 择机订正 |
| I-05 | INFO | api-file-manager.md:400 | 契约中 `*authsvc.Identity` 为包别名记法；实际包为 internal/service/auth（package auth）；WsActor / Session / PtyHandle 与现行代码同形 | backend/internal/service/auth/identity.go:8、service/terminal/ports.go:25、service.go:46、registry.go:15 | 落码时按实际导入路径 |
| I-06 | INFO | interaction/admin/terminal/terminal.md:128、170 ↔ docker-mgmt.md:365、393 | 两处措辞差：窗口标题的容器名来源（ready 帧 target.name / 预检响应）；terminal 写「关闭并刷新容器清单」按钮，docker 5.9 实为收到 target_gone 自动重拉 + 「关闭」 | 行号如左 | terminal 侧改为与 5.9 一致的说法 |
| I-07 | INFO | api-file-manager.md:386、425 | CheckTrashable 只收 dirPath，但「同一套校验」第 1 步含 source / sourceRef（仅 TrashDirectory 能校验） | §4.3 校验顺序表 | 表头注明「第 1 步的来源两项仅 TrashDirectory 执行」 |
| I-08 | INFO | api-terminal.md:273 | ClassifyEnd 仅在通道自行结束时调用；清理路径 Kill 造成的 EOF 需以会话关闭标记抑制，否则 idle_timeout 等原因可能被 self_close 覆盖（清理幂等 + closed 单点写入可兜底） | 4.1.4 归因框架第 2 条 | 落码提示，无需改文档 |
| I-09 | INFO | api-file-manager.md:434、466 | TrashDirectory 在 rename 前同步累计目录大小，而对接注意称「无需长超时」；体量很大的站点根目录下该提示偏乐观（与既有 HTTP 删除路径同口径） | §4.3 执行步骤② | 可注一句「大小统计耗时随目录规模增长」 |
| I-10 | INFO | api-file-manager.md:37 | D-09 把回收站同事务规则引作 D-12（实为 D-15）；HEAD 已有，非本轮引入 | git show HEAD 比对 | 择机订正 |
| I-11 | INFO | prd-terminal.md 第六部分 | PRD 状态表 6 类业务触发，api 4.1.2 为 7 类（protocol_error 为接口层防御路径，文内已声明） | mech3.py：state transitions 6 | 无需改 |

## 6. 判定

**WARN**——FAIL 0 / WARN 7 / INFO 11。两模块本迭代需求点均有落点，api ↔ PageSpec 的接口与字段、枚举、迁移号、错误码、子模块编码全部机械一致，TerminalSessionHost / HostedMeta 代码块与对侧字节级相同，TrashIntake 与 site-mgmt 的用法逐项吻合，D0 §8.4 归因框架四点全部落地，未发现与裁决矛盾之处；7 项 WARN 均为过时指针 / 状态词 / 计数与一处需用户知情的交互取舍（W-07），不阻塞进入代码阶段。

## 7. 未覆盖与限制

- FX-001~141 清单全文未随引擎发布，按任务书以 PageSpec 第 8 节抽查替代（抽查行见第 4 节末）。
- BA / AA / FL / PRD 八份文档以 `git diff HEAD` 的改动段落及其直接上下文为主，未通读的历史章节未重审；api 与四份 PageSpec 通读全文。
- 引擎 CH 条目按「适用 / 不适用」处理，未逐条列示（取舍见第 2 节末）。
- 对侧文档只读了与本侧契约相关的章节（api-docker-mgmt §4.4 / §4.4.5 / D-22 / 3.3 / 文末增量 v1.3 节；api-site-mgmt D-25 / SITE_018 / 3.2 / 5.1 / 4.2.5；api-panel-core D-P24 / 3.4；docker-mgmt admin PageSpec 第 2c 节、5.9 与 readonly 第 2c 节），其自身完整性归对应复核者。
- 未运行 engine-cli check、未跑编译或测试（设计门控，只读）；backend 仅做只读取证（errcode、migrations 目录、三个类型的定义位置）。
- INDEX.md 仅核对 file-manager、terminal 两个块（:95-106、:131-142），未核全文件。
