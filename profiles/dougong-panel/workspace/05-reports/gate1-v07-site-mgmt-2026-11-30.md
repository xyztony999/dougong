# Gate 1 报告 — v0.7 迭代 · site-mgmt（设计→代码门控）

- **日期**：2026-11-30
- **增量**：v0.7.0 跨模块增量 · 设计批1 · site-mgmt（A1 nginx include 覆盖检测 / A2 证书扫描排除工具落地块 / B1 站点删除 / C8 HSTS·安全头 / 文档同步项；迁移 023 site_exclusion；S-67、S-68）
- **检查人**：Gate 1 只读子代理（范围：site-mgmt 7 份文档、聚合文档 site 段、INDEX site-mgmt 块、分派的 3 条跨模块契约的本侧）
- **文档基线**：BA v1.4 / AA v1.4 / FL v1.4 / PRD v1.4 / API v3.0 / PageSpec admin v1.4 / PageSpec readonly v1.4；聚合 function-list.md v2.11、business-arch.md v2.10、domain-model.md v1.30、04-business-enum.md；对侧 api-db-tools.md v1.9、api-panel-core.md v3.2、api-file-manager.md v1.2、api-app-mgmt.md v1.6
- **裁决依据**：d0-clarification-v0.7-iteration-2026-11-30.md §1 / §3 / §4 / §8

## 1. 机械核验（实跑；脚本 `E:\Temp\dg-v07\gate1\site_01~06_*.py`，均为只读）

| # | 检查 | 方法 | 结果 |
|---|------|------|------|
| M1 | 版本头 = 更新记录最新行；指针指向对方当前版本；最后更新有说明 | site_04 | ✅ 7/7 一致且有说明；PRD→D1 v1.4、PageSpec→api v3.0 为当前版本。⚠ api 输入行仍写 domain-model.md v1.18（现 v1.30）（W-04） |
| M2 | 接口表 / 3.3 矩阵 / 5.1 对外清单端点集合、三段式、方法与权限 | site_04（合并书写先展开再比） | ✅ 矩阵 28 = 接口表 28（4.1.4 11 + 4.2.4 17）= 接口详情 28 = 5.1 28；非三段式 0；方法 / 权限 / CSRF / 5.1 角色不一致 0（GET 8、POST 20） |
| M3 | api 引用枚举在池有定义且逐值一致；新增已入池；池无重号 | site_04 | ✅ 池 65 个标识、重复 0、同标识异值 0；api 3.4 枚举表 12 个标识逐值同值（audit_action/audit_result 合并行拆开核对）；site_origin、include_coverage_status 已在池（L72、L73） |
| M4 | 改动段落无未闭合占位 / 过时状态词 | site_03（git diff -U0 定位新增行）+ site_04 | ⚠ 改动行 10 行（13 处）写「聚合文档待同步 / 待主会话同步 / 尚待写入」，而聚合文档已同步（W-03） |
| M5 | 表格行列数、代码围栏、CR、章节编号 | site_04 + site_05 | ✅ 7 份模块 + 4 份聚合：不齐表 0、围栏成对、CR 0（INDEX 193/193 行 CRLF，符合约定）；章节倒序 3 处均为 v1.2 / v2.0 遗留（I-05），本轮新增编号连续 |
| S7 | admin Action ↔ 接口；readonly 可达集与负空间 | site_04 | ✅ admin 28 Action ↔ 28 接口双向零差、权限 / CSRF 不一致 0；readonly 4 只读 = 矩阵 ✓ 集，负空间 24 = admin 专属集，4 + 24 = 28 |
| S8 | PageSpec 第 3 节字典取值 = 池 | site_04 | ✅ admin 10/10 同值；readonly 列 9 个（缺 dns_provider，I-01） |
| 错误码 | 新增码定义形状、号段、撞码、被消费码在提供方有定义 | site_05 | ✅ SITE_015~020 四列齐（码 / 符号 / HTTP 语义 / 消息，data 结构在说明列）；工作区无他处定义 SITE_ 码；backend 现有 SITE_001~014、CERT_001~010 不撞；FILE_001/003/012/013/016、PANEL_008、DBT_012 在提供方已定义；审计码 4 个已在 account-auth 释义字典 |
| 迁移 | 023 与 D0 §4 终表一致、不与现有文件撞号 | site_05 | ✅ 现有迁移 001~020（最高 020）；文档仅占用 023_site_mgmt_site_exclusion.sql（api 5.3 / domain-model / INDEX 一致） |
| 子模块编码 | AA 与 FL 同现一致；全工作区无跨模块重号 | site_05 | ✅ S-67-01 / S-68-01 / C-07-04 / C-07-05 在 AA、FL、PRD 同现；S-69 未用；docker-mgmt、firewall AA 里的 S-67 只是号段分配说明 |
| 契约片段 | 逐字比对 | site_05 | ✅ `ManagedWriteDir(ctx) (dir string, fallback bool, err error)` api-site ↔ api-db-tools IDENTICAL；`FileLoaded(report, file) bool` api-site ↔ api-panel-core IDENTICAL；ResolveIncludes 在 panel-core 侧是省略参数名的简写（个数 / 顺序一致，非逐字） |
| 计数 | BA / AA / FL / PRD / API 自报计数 | site_06 | ✅ BA L3 11、L4 34；AA 模块 11、子模块 34、树 34；FL admin 28 / readonly 6；PRD IN 34、OUT 有效 13、FR 34、N2 39（v1.4 +17）、规则 24；API D-01~27、I-01~18 |

## 2. G1-01 ~ G1-11 逐项结论

| 项 | 结论 | 证据（文件 + 章节 / 行） |
|----|------|------|
| G1-01 架构一致 | ✅ | BA 2.1.2 / 2.3.4 / 2.4.1.4·5 ↔ AA S-68-01 / S-67-01 / C-07-04·05 ↔ FL 2.1.1.1、2.1.2.4 ↔ PRD FR-31~34 ↔ api D-22~27（计数见上表） |
| G1-02 PRD 覆盖 | ✅ | A1 → FR-31 + FR-08/14~16/20；A2 → FR-06/25/26；B1 → FR-32/33；C8 → FR-34；不做 → OUT-12~15；两角色 → 第三部分（readonly 新增可看项与负空间） |
| G1-03 API 完整 | ✅（两处小缺口） | 5 个新端点请求 / 响应 / 错误码 / 权限 / CSRF 齐（api 3.3 L151-155、4.2.4 L481-485、5.1 L572-575）；变更类型如实（6.1 v3.0 行）。缺口：coverage.reason 只有类型没有内容（W-05）；SITE_015 的 data.reason 未枚举取值（I-04） |
| G1-04 交互覆盖 | ✅ | admin 4.1 删除 / 移出 / 已移出弹窗、4.4 安全响应头 Card 与底部终点动作；readonly 同步只读视图 |
| G1-05 字段对齐 | ✅ | PageSpec 全部 camelCase 标识符均能在 api 找到（仅 Action 名、store 名例外）；请求 `{siteId, trashRoot}` / `{siteId, enabled}` / `{id}` 与 PageSpec 一致；可空性（root / loaded / writableDir 为 null）有对应处理 |
| G1-06 状态与结论定义 | ⚠ | include_coverage_status（D-22）、loaded（L401）、origin（D-24）、securityHeaders（D-27）、SITE_018 的 reason 取值齐；缺口：HTTP-01 候选限定在结论 partial / unknown 时的行为未写（W-01） |
| G1-07 枚举统一 | ✅ | 见 M3 |
| G1-08 路径规范 | ✅ | 28/28 `/sites/{resource}/{action}` |
| G1-09 changelog | ✅ | 7 份 v1.4 / v3.0 行齐，裁决修订记在同一行 |
| G1-10 INDEX | ✅ | INDEX L110-114：requirement / api / interaction 的版本与计数、backend / frontend「设计已定稿待落码」与文档一致；gate1 行待本轮后更新 |
| G1-11 模型一致 | ✅ | domain-model.md L293（site +origin / legacy / siteType / loaded / securityHeaders）、L294（site_exclusion，迁移 023，UNIQUE）↔ api 4.2.1；Action ↔ 接口见 S7 |

## 3. 裁决符合性（D0 §1 / §3 / §4 / §8）

| 裁决 | 落点 | 结论 |
|------|------|------|
| §1.1 A1（未加载即提示并回退已加载目录；站点页可见结论；优先级不回退） | api D-22 / D-03、PRD FR-31、BA ⚠️A21、AA S-68-01、PageSpec 4.1 提示五态 | 一致 |
| §1.1 A2（扫描跳过 dougong-tools.conf；影子行可删） | api D-23、PRD FR-06/25/26、PageSpec 4.2 删除文案 | 一致 |
| §1.2 B1 + §3 Q3 + Q10（面板建的站可删；导入的只移出；根目录默认保留、勾选后移入回收站） | api D-24 / D-25 / D-26、PRD FR-32/33、BA 2.4.1.4·5、AA C-07-04/05 | 一致 |
| §1.3 C8（预设四项、默认关、仅 HTTPS） | api D-27、PRD FR-34、AA S-67-01、PageSpec 4.4 | 一致 |
| §1.6 文档同步（DNS-01 已做 / conf.backup 定稿 / 待对齐 1~10 回填） | PRD IN #29·30、OUT-10、第九部分 L374-383；api 1.2、D-04 | 一致 |
| §4 迁移号 023（site_exclusion，纯建表） | api 5.2 #10~12、5.3（含升级测试要求） | 一致 |
| §3 / §4 S-67、S-68（S-69 未用） | AA 1.1 编号口径、第三部分树；FL | 一致 |
| §4 错误码只在 SITE_ 段接力、新增码在批次报告列出 | api 3.4；design-batch1-report | 一致 |
| §4 nginxx 三方共用、三条调用链同时验证 | ①本模块建站 api D-03 / D-22；②db-tools 落地块 api D-23 + 5.1 + 对侧 D-19①；③panel-core 挑战注入 api 1.5 / D-22 + 对侧 D-P15 | 一致（本模块自身 HTTP-01 链路见 W-01） |
| §4 新增入口逐个核验、确认类按钮不自带执行 | PageSpec admin 4.1 L159 / 163 / 178 / 185、4.4 L295 / 300、第 8 节 #13 | 一致（6 条入口链路逐条走过，无一次点击两个写请求） |
| §4 文案自然语言、无内部术语 | PageSpec v1.4 新增文案 | 一致（历史「登记写回落点 / 未纳管」归代码阶段，批次报告已列） |
| §4 版本头与更新记录同步 | 7 份 | 一致 |
| §8.1 站点默认值五项 | api D-23 / D-24 / D-26、1.2 OUT-14 | 一致 |
| §8.4「需入池 / 待入池」类过时表述统一更新为已入池 | PRD L345 / 368 / 401 / 453；api L8 / 85 / 213 / 693；PageSpec admin L76 / 327 | **缺失**（W-03） |

## 4. 跨模块契约核对（本侧 ↔ 对侧）

| 契约 | 核对项与出处 | 结论 |
|------|------|------|
| ① 提供方：ManagedWriteDir / IncludeDetector 结论 → db-tools、panel-core | 签名 `ManagedWriteDir(ctx) (dir string, fallback bool, err error)`（api 4.2.5 L527 ↔ api-db-tools L370）逐字一致；择定规则（ok 取候选、空 → ErrNoWritableLoadedDir；partial / unknown 回退并置 fallback）↔ db-tools D-19①（L57）一致；错误由消费方各自映射（本模块 SITE_020 / DBT_012 / PANEL_008，api 5.1 L595 ↔ db-tools L374、panel-core D-P15）一致；NON_SITE_CONF_NAMES 含 dougong-tools.conf 且 db-tools 测试锁定（api D-23 ↔ db-tools D-19①）；panel-core 侧 `ResolveIncludes` + `FileLoaded(report, file)`、ok 时限定 / partial·unknown 不限定（api-panel-core L43、L380）↔ api 1.5 L75、D-22「三方共用」一致；对侧输入行均指向 api-site-mgmt.md v3.0 | ✅ 一致。缺口在本模块自身 HTTP-01 链路（W-01） |
| ② 消费方：file-manager TrashIntake（§4.3） | `CheckTrashable(ctx, dirPath) error` / `TrashDirectory(ctx, TrashDirectoryRequest) (*TrashDirectoryResult, error)`；入参 DirPath（取自站点 root）/ Source=site_mgmt（在 TRASH_ENTRY_SOURCES）/ SourceRef=主域名 ≤255 / Actor ↔ api 3.2 L132、D-25 一致；返回 TrashID / OriginalPath / Size ↔ trashId / trashOriginalPath / trashSize 一致；错误映射 FILE_001 / 003 / 012 / 016（symlink·mount_point·cross_device·protected）→ SITE_018 data{reason, cause, message}、FILE_013 → warnings.root_trash_failed，与 §4.3 错误映射汇总（L438-447）逐项对应；时序「删配置 → 清 deploy_prev_refs → reload 成功 → TrashDirectory」与失败语义（移入失败 = 删除成立 + 告警；重载失败不移走；提供方零变更）一致；职责划分（no_root / multiple_roots / shared_root / protected〔PANEL_OWNED_DIRS〕归本模块，结构性校验归提供方）一致；两条审计互为补充一致；回收站「来源」列「站点管理 · {sourceRef}」（file-manager PageSpec L270）↔ PageSpec L171 一致 | ✅ 一致。两处偏差：W-07（对侧）、W-08（本侧文案） |
| ③ 被消费：app-mgmt 建站联动依赖「面板创建」标记与站点清单 | 判定规则 D-24（标记行 `# dougong: site type=<模板>`；`dougong-*.conf` 且 ∉ NON_SITE_CONF_NAMES → 旧版建站；其余存量导入；枚举 site_origin）↔ api-app-mgmt 1.5 L65-66 与增量 v1.4（L663-676）：标记 `# dougong: site type=reverse_proxy`、site_origin=panel、旧版按命名规则、POST /sites/site/delete（admin，SITE_017）、unmanage 仅适用存量导入、hasSite 随清单实况，逐项一致；对侧引用 api-site-mgmt.md v3.0 D-24~D-26 与 1.5 / 5.1 均存在 | ✅ 一致 |

## 5. 发现清单

**FAIL：0**

**WARN：8**

| # | 位置 | 问题 | 证据 | 建议修法 |
|---|------|------|------|---------|
| W-01 | api D-19（L47）；PRD FR-20（L149）、FR-31（L109）；AA 2.1.2.1 | HTTP-01 候选「一律限定为已加载文件」没写结论为 partial / unknown 时的行为：unknown 时 IncludedFiles 为空，按字面全部签发会被拒且失败原因失真。panel-core 侧同类链路明确「partial / unknown 不限定」，本模块建站与 loaded 标记也各有保守规则，唯独此处缺失 | api L47 ↔ api-panel-core D-P15（L43）、5.1（L380）；api D-22 保守行为（L50） | D-19 补「仅 Status=ok 时限定；partial / unknown 不限定、沿既有择一规则（与 panel-core D-P15 同口径）」，PRD FR-20、AA 2.1.2.1 同步。**需主会话裁定**：按「会做得含糊」可上行 |
| W-02 | api remove-preview（L481）↔ unmanage（L483）、D-26（L54） | 移出管理的预检判据（deploy_prev_refs 含本站点键）与执行守卫判据（ssl_cert 命中 acme 证书 storage_path）不同源，却又声明共用同一函数；手工引用面板托管路径、或部署后手改证书引用时，预检与 SITE_019 结论可能相反（服务端守卫仍在，有安全缺省） | L481 deployedCerts 定义；L483；D-26「守卫通过时通常为空」 | 二者统一为同一判据（建议「ssl_cert 命中 acme 证书 storage_path 或 deploy_prev_refs 含键」），L481 与 L483 同改 |
| W-03 | PRD L345 / 368 / 401 / 453；api L8 / 85 / 213 / 693；PageSpec admin L76 / 327 | 仍写「聚合文档待同步 / 待主会话同步 / 尚待写入枚举池」，而枚举池（L72-73）、domain-model.md v1.30（L93 / 293 / 294）、聚合 BA / FL 均已同步；与 D0 §8.4「统一更新为已入池」不符 | site_04 M4：改动行 10 行 13 处 | 改为「已入池 / 已同步（domain-model.md v1.30）」；历史行保留原文加后续说明。**需主会话裁定**：严格按「与裁决矛盾」可判 FAIL，本报告按「过时状态词」判 WARN |
| W-04 | api L8；PageSpec admin L354 | 过时指针与计数：api 输入行 domain-model.md v1.18（现 v1.30）；FX 注仍写「第 8 节 12 项自查」（现 17 项） | site_04 M1 | 指针改 v1.30；计数改 17 |
| W-05 | api 4.2.1 coverage（L408）；PageSpec admin L115 | coverage.reason 只有类型（string\|null）没有内容定义；PageSpec 写成「data.reason（经拦截器语义化后呈现）」——路径应在 coverage 下，且成功响应不经拦截器语义化 | L408、L115 | api 补「reason = 面向用户的自然语言原因，可直接呈现」；PageSpec 改「coverage.reason（服务端给定的自然语言原因）」 |
| W-06 | PRD FR-33（L143）、N2（L328）↔ api site/create（L475）、SITE_005（L183）；PageSpec admin L204 | PRD 要求「移出站点上再次建站被拒并提示该站点已移出管理」，api 的 SITE_005 只给 data.existingSiteId（指向已移出站点时在管寻址会得 SITE_002），PageSpec 只有「同域名+端口站点已存在」 | L143、L328、L475 | SITE_005 的 data 增 `unmanaged:boolean`；PageSpec 建站弹窗增对应提示与「已移出的站点」入口 |
| W-07（对侧） | api-file-manager.md D-18（L46）、常量 TRASH_PROTECTED_DIRS（L180） | 仍写「与 api-site-mgmt.md PROTECTED_ROOT_PATHS 取值一致」，而本模块已移除该常量、声明系统目录清单归 file-manager（api L249） | 对侧 L46 / L180 ↔ 本侧 L249 | 对侧改为「系统关键目录清单由 file-manager 单点维护（site-mgmt 只维护 PANEL_OWNED_DIRS）」。转交批4 |
| W-08 | PageSpec admin L165 / L171；PRD FR-32（L142） | 文案「之后可在文件管理的回收站中还原」未带提供方约束：原路径不在文件管理受管根内时还原会被拒（FILE_002），提供方明确「调用方文案不应承诺一定能还原」 | api-file-manager.md L462；file-manager PageSpec L285 | 加一句「若该目录不在文件管理的管理范围内，还原前需先在文件管理里调整管理范围」 |

**INFO：7**

- I-01 PageSpec readonly L36 称第 3 节与 admin「完全一致」，实列 9 Key（缺 dns_provider）；v1.4 行（L95）写「10 Key」。
- I-02 FL 第三部分 3.1 树（L364-366）缺「申请证书（DNS-01）」「DNS 凭证管理」两叶（第二部分 L124 / L132 有），v1.2 遗留；AA 本轮同类漏登已补，FL 未补。
- I-03 BA 概览 L77「两条新依赖」实列三项、附录A 对应 4 行；聚合 business-arch.md L549 同一句里箭头前两条表消费、第三条表提供。
- I-04 api：SITE_015 的 data.reason 未枚举取值（L193 / L485）；site/manage 入参 id 未写类型；site_deleted 审计 detail 未含 trashOriginalPath（提供方为「建议」）；提供方 D-19 示例键 rootDirTrashed 与本模块 rootTrashed 不同。
- I-05 历史遗留（非本轮改动行）：BA 2.5.2.3、AA 2.1.3.3、FL「更新证书（imported）」仍写「粘贴新证书与私钥」，与 PRD FR-28、api D-18（私钥不在替换范围）相反；章节倒序 BA 2.5.1.4→.3、AA 2.1.2.4→.3、api 4.3.4。
- I-06 PageSpec 细节：SITE_004 后弹窗「保持打开」未写禁用「确认删除」（再点得 SITE_002，无害）；warnings 的 root_trash_skipped 无显式分支（由 SITE_004 分支覆盖）；trashId / trashOriginalPath / trashSize / deletedBlockIds / reloaded 未上界面。
- I-07 范围外观察（转交）：api-docker-mgmt.md 未登记「应用建站产物带面板标记、可在站点页删除」（批1 报告列为「文档登记即可」，app-mgmt 已登记）；api-app-mgmt.md 工作副本为 CRLF（CR=733）；批1 报告两条范围外发现（nginx -t 不带 -c、scanSites 每请求导入证书）未入任何设计文档。

## 6. 判定

**WARN** —— 无阻断项：三条跨模块契约的名称 / 签名 / 字段 / 错误码 / 时序两侧一致；枚举、迁移号、错误码、子模块编码无冲突；28 接口 ↔ 28 Action ↔ readonly 4 + 24 全对齐；裁决（含 Q10 回收站）均已落实，入口链路无「确认即执行」。8 条 WARN 中 W-01、W-03 标注「需主会话裁定」。

## 7. 未覆盖与限制

- **FX-001~141 全文不可用**（引擎未随插件发布逐条清单）。替代做法：抽查 admin PageSpec 第 8 节涉及本轮内容的 10 行（#1、#2、#5、#6、#12~#17）与 readonly 第 8 节 3 行（#1、#2、#7），逐行到被引章节核对，声明均属实；唯一瑕疵是 #2 自带的「待主会话写入枚举池」已过时（W-03）。
- **入口可达性**走查 6 条链路：operList「更多 ▾ › 删除站点」与 Drawer 底部「删除站点」→ 强确认弹窗 → GET remove-preview → 输入解锁 → siteDelete；同两入口「移出管理」→ 弹窗 → 预检 → siteUnmanage；状态区「已移出的站点 (N)」→ 弹窗 → NPopconfirm → siteManage；Drawer「安全响应头」NSwitch + NPopconfirm → siteSecurityHeaders。均为「入口只开弹窗、确认后才发一个写请求」；/files、/files/trash 路由现存（frontend/src/router/index.ts L126 / L132）。新增入口全部挂在「网站」分栏，无「同一组件挂多个分栏」情形（v1.3 的 key 约束不受影响）。
- **CH / GL 条目**按 go-vue3 取舍：CH4-005 系列（审计四字段 / 乐观锁 / 软删除 / VARCHAR(32) 主键）、CH2-004（领域事件 + MQ）、CH4-058 / 059（TransactionTemplate / MQ）、Result<T> / msg、dict/batch、options 接口等演示栈条目不适用（项目既定偏差已在 api 头部声明）；适用项（CH3-005 / 006 / 011 / 013~015、CH4-018 / 051 / 053、CH5-001 / 004 / 005、GL-009 / 021 / 022、CT-001~007）随 M2 / M3 / S7 / S8 与错误码检查覆盖。
- **对侧文档**只读相关章节：api-db-tools（D-19、1.5、3.2、DBT_012、常量、OHS 块、5.1）；api-panel-core（D-P13 / D-P15、1.5、PANEL_008、4.1.3、cert/request、5.1 消费表）；api-file-manager（D-18~20、1.5、3.4、§4.3）及其 PageSpec「来源」两行；api-app-mgmt（1.5、增量 v1.4）。其余章节与 docker-mgmt 侧未看。
- 7 份模块文档通读全文（按 git diff 定位改动段落后逐段核），聚合文档只看 site 段；未执行编译 / 测试（Gate 1 只读）。
- 检查脚本只向屏幕输出，未落盘任何中间文件。
