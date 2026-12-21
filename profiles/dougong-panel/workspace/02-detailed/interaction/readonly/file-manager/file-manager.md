# PageSpec · 文件管理器（file-manager） · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.5 |
| 状态 | 稳定（v1.4 增量 ⚠️A13~A15 设计默认用户 2026-12-21 已确认（ADR-040）） |
| 最后更新 | 2026-12-21（**v1.5 v0.8.0 文档同步补登**：回收站自动清理设置只读可见（trashCleanupGet ✓）；打包下载 / 分块续传状态 / 自动清理修改整组负空间——Action 7→8、负空间 29→32、+检查 10）；2026-12-21（v1.4 v0.8.1 B3 同步：搜索与路径跳转可用、/files/quota 只读可见、版本历史整组负空间——Action 2→7、负空间 20→29、+检查 8；字典 +quota_status/quota_alert_level）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-08 现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；W-03 第 7 节补 `/files/trash/cleanup/update` 四段式永久例外登记；W-10 状态行 ⚠️A13~A15 改为用户 2026-12-21 已确认（ADR-040）；6.1 +Gate 1 订正行） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/api-file-manager.md v1.4 |
| 公共页定义 | **以 admin 文档（../admin/file-manager/file-manager.md）为单一事实源**——files/trash/quota 三页及搜索/路径跳转/版本历史/配额各节的结构、面包屑导航、排序/视图切换、表格列、错误处理、刷新纪律逐字复用（readonly 适用部分）；本文档仅声明子集差异与负空间（**v1.5：本模块 40 个文档口径接口中 readonly ✓ 8 / ✗ 32**，为子集视角，对照 service-mgmt 模式） |
| 边界依据 | ADR-018：全模块可查看 + 禁一切变更 + **禁上传下载**——readonly 界面无入口、越界请求被全局边界管控拒绝（api 3.3 权限矩阵 **32 个 ✗ 项** + AUTH_008；v1.4 新增 9 个 ✗ 项：版本 5 + 配额写 4；v1.5 新增 3 个 ✗ 项：entryArchiveDownload / chunkStatus / trashCleanupUpdate） |
| 组件体系 | Vue 3 + Naive UI（同 admin 文档；Monaco 不加载——edit 页与版本只读预览均为 admin 专属） |

## 第 1 节 模块元信息

| 项 | 值 |
|----|-----|
| 模块编码 | file-manager |
| 业务类型 | 混合形态（同 admin 判定） |
| 页面类型 | config ×3（files / trash / **quota，v1.4**，同 admin）；**edit 页（code）不可达**（编辑为变更语义前置，负空间） |
| 可见页面 | /files、/files/trash、**/files/quota（v1.4）**——与 admin 同路由（readonly 可浏览目录内容、回收站列表与磁盘配额视图，FL v1.3「文件搜索/路径跳转/配额清单与告警查看 = 两角色 ✓」；版本历史整组 admin 专属） |
| 错误处理 | 与 admin 一致（含 v1.4 FILE_018~020 映射仅 admin 写操作可达；只读侧文件搜索/路径跳转/配额查看涉及 FILE_001/002/003/012 与 AUTH_012 同 admin 映射），另含 AUTH_008 全局边界拒绝提示「权限不足：只读角色禁止该操作」（正常 UI 无入口不触发——api 3.3 readonly 全 ✗ + 全局中间件拦截） |

## 第 2 节 Action 定义

| Action | 方法 | 路径 | 页面 | 说明 |
|--------|------|------|------|------|
| entryList | GET | /files/entry/list | files | 与 admin 一致（同参数/同刷新纪律） |
| entrySearch（v1.4） | GET | /files/entry/search | files·搜索框与搜索结果视图 | 与 admin 一致（4.7.1；截断警示同显；file 名称点击无动作） |
| entryResolve（v1.4） | GET | /files/entry/resolve | files·路径输入框跳转 | 与 admin 一致（4.7.2；目录进入 / 文件定位父目录+高亮） |
| trashList | GET | /files/trash/list | trash | 与 admin 一致 |
| trashCleanupGet（v1.5） | GET | /files/trash/cleanup | trash·自动清理设置条（只读摘要） | 与 admin 一致（只读查看当前开关与保留天数；无开关/输入/保存） |
| quotaList（v1.4） | GET | /files/quota/list | quota | 与 admin 一致（列表 + 总览条） |
| quotaUsage（v1.4） | GET | /files/quota/usage | quota·工具栏「占用速查」 | 与 admin 一致（4.8.1；只读可用） |
| quotaAlertList（v1.4） | GET | /files/quota/alert-list | quota·告警记录区 | 与 admin 一致（50/100/200 条数选择） |

**负空间声明**（api 3.3 权限矩阵 **v1.5：32 个 ✗ 项**逐项对应；既有 20 + v1.4 新增 9 + v1.5 新增 3）：

| admin Action（readonly 不注册） | api 权限矩阵 ✗ 项 | 负空间落法 |
|--------------------------------|------------------|-----------|
| pathScopeGet / pathScopeUpdate | GET/POST /files/path-scope/* = ✗ | 工具条「路径边界设置」按钮不渲染（⚠️A12 安全配置 admin 专属） |
| entryUpload / chunkInit / chunkUpload / chunkComplete | POST /files/entry/upload、/files/upload/* = ✗（ADR-018 禁上传） | 工具条「上传」按钮不渲染 + 表格区**不启用拖拽放置**（dragover/drop 监听不注册——无入口可探） |
| entryDownload | GET /files/entry/download = ✗（ADR-018 禁下载） | 行操作「下载」不渲染 |
| entryContent / entryContentSave | GET/POST /files/entry/content* = ✗ | 行操作「编辑」不渲染；名称列 file 点击**无动作**（不跳转 edit 页，edit 路由组件内角色兜底 + Monaco 不加载） |
| entryCreate | POST /files/entry/create = ✗ | 工具条「新建」按钮不渲染 |
| entryRename | POST /files/entry/rename = ✗ | 行操作「重命名」不渲染 |
| entryMove | POST /files/entry/move = ✗ | 行操作「移动」不渲染 |
| entryDelete | POST /files/entry/delete = ✗ | 行操作「删除」不渲染 + 选择列不渲染（无批量场景） |
| entryChmod | POST /files/entry/chmod = ✗ | 行操作「权限」不渲染（mode 列仍展示——元数据查看属全可看）；**v1.2：「应用到目录内全部内容」递归选项随权限弹窗整体负空间，不存在任何触发路径** |
| entryChown | POST /files/entry/chown = ✗ | 行操作「属主」不渲染（owner 列仍展示） |
| systemAccountsList | GET /files/system-accounts/list = ✗ | 随属主 Dialog 负空间（候选数据源无消费场景） |
| entryArchive | POST /files/entry/archive = ✗ | 工具条「压缩」按钮不渲染（选择列已无，无多选场景） |
| entryUnarchive | POST /files/entry/unarchive = ✗ | 行操作「解压」不渲染（归档行仅浏览） |
| trashRestore | POST /files/trash/restore = ✗ | trash 页操作列整列不渲染 |
| trashPurge | POST /files/trash/purge = ✗ | trash 页工具栏「清空」按钮不渲染 |
| versionList / versionContent / versionRestore / versionSettingGet / versionSettingSave（v1.4） | GET/POST /files/version/* = ✗（5 项） | 4.3 行操作「版本」不渲染；edit 页不可达（头部「版本历史」无入口）；工具条「版本设置」按钮不渲染；4.6 版本历史 Drawer 与 4.4.10 版本设置 Dialog 均不加载（Monaco 不加载，无版本预览）；4.7.1 搜索结果中 file 名称点击无动作（不进 edit 页） |
| quotaCreate / quotaUpdate / quotaDelete / quotaRefresh（v1.4） | POST /files/quota/{create,update,delete,refresh} = ✗（4 项） | quota 页工具栏「新建配额」按钮不渲染；配额表格操作列整列不渲染（编辑/刷新统计/删除均无入口）；「占用速查」（quotaUsage）与只读列表/告警记录照常可用 |
| entryArchiveDownload（v1.5） | GET /files/entry/archive-download = ✗（数据取出，内置 readonly 无 file.download） | 工具栏「打包下载（当前目录）」与目录行名称旁「打包下载」按钮均不渲染（与单文件下载同持 ADR-018 禁下载） |
| chunkStatus（v1.5） | GET /files/upload/chunk-status = ✗（随上传能力，file.manage） | 上传管线整体负空间（无上传入口即无续传查询） |
| trashCleanupUpdate（v1.5） | POST /files/trash/cleanup/update = ✗ | trash 页自动清理设置条不渲染开关/天数输入/「保存」按钮（仅显示只读摘要） |

> 越界兜底：即使伪造请求，全局中间件 RequirePerm（权限键见 3.3）拦截返回 AUTH_008（api 3.3「接口层不自建权限分支」）；本 PageSpec 层面以不渲染保证无入口（api D-07/D-13 的服务端校验为第二层）。面包屑/上级导航/排序/视图切换/刷新/generatedAt 展示等 readonly 全部保留（查看能力对齐 ADR-018「全可看」）；FILE_003 自动刷新/FILE_002 页面横幅等只读错误流保留；**v1.4：路径输入跳转、搜索与搜索结果视图、quota 页（列表/总览/占用速查/告警记录）为两角色可看，均在只读保留集内**。

## 第 3 节 字典 Key 清单

与 admin 文档第 3 节完全一致（同一 enums.ts 常量源）：file_type / archive_format（UI 渲染用途相同）+ panel_role 复用；**v1.4：quota_status / quota_alert_level（quota 页状态/级别展示，两角色同见）**；trash_entry_status 不进 UI（同 admin 声明）；颜色/图标映射与展示名映射同源。

## 第 4 节 列表页（/files、/files/trash 与 /files/quota，只读视角）

与 admin 文档第 4 节（files 页）、第 4A 节（trash 页）、4.6/4.7/4.8 节（版本 / 搜索与路径跳转 / 磁盘配额页）逐字一致（适用部分），仅以下差异：

| 项 | admin | readonly |
|----|-------|----------|
| files 工具条（4.1） | 导航/路径跳转/搜索/排序/视图区 + 上传/新建/压缩/路径边界/版本设置/刷新 | **导航（含路径输入跳转）/搜索区/排序/视图/刷新**——操作区 5 按钮（上传/新建/压缩/路径边界设置/版本设置）整组不渲染（负空间，第 2 节）；搜索与路径跳转可用（4.7） |
| files 表格列（4.2） | 选择列 + 8 列 + 操作列 | **无选择列、无操作列**（fixed:right 列消失，名称列仍 fixed:left）；名称列 file 点击无动作（第 2 节） |
| 搜索结果视图（4.7.1，v1.4） | 名称（file→edit）/ 所在目录（打开所在目录）/ 类型 / 大小 / 修改时间 | **完全一致，照常可用**——仅 file 名称点击无动作（不进入 edit 页）；「打开所在目录」与目录名称点击可用 |
| files Dialog（4.4） | 9 类基础 Dialog + 4.4.10 版本设置（v1.4） | **全部不渲染**（触发入口均已负空间；冲突决策 Modal 随写 Action 不存在） |
| 上传管线（4.5） | 直传+分块双分支 | **整节 N/A**（无入口；拖拽监听不注册） |
| 版本历史（4.6，v1.4） | 行操作「版本」/ edit 头部入口 → Drawer + 预览/恢复 + 4.4.10 设置 | **整节 N/A**（无入口；Drawer/预览/设置 Dialog 不加载；File 行无「版本」按钮） |
| 磁盘配额页（4.8，v1.4） | 工具栏（总览/刷新/占用速查/新建）+ 配额表（含操作列）+ 告警记录区 | **只读可见**：说明条、总览条、刷新、占用速查（quotaUsage）、配额表（无操作列）、告警记录区（条数选择可用）均照常；「新建配额」按钮与操作列（编辑/刷新统计/删除）不渲染（第 2 节负空间） |
| trash 工具栏（admin 第 4A.1 节） | 清空（NModal 强警告）+ 刷新 | **仅刷新**（清空按钮不渲染） |
| trash 自动清理设置条（admin 第 4A.1 节，v1.5） | 摘要 + 开关 + 天数输入（1~90）+ 保存 | **只读摘要可见（trashCleanupGet ✓），开关/输入/保存不渲染**（trashCleanupUpdate ✗，第 2 节负空间） |
| trash 操作列（admin 第 4A.3 节） | 还原（冲突决策 Modal 4.4.8） | **整列不渲染** |
| trash 表格「来源」列（admin 第 4A.2 节，v1.3） | 「来源」列：文件管理 / 站点管理 · 站点域名 | **完全一致，照常显示**（来源为展示信息，查看能力全可看；只读用户不触发任何入站——删除站点与文件管理删除均为管理员专属） |

空态/加载态/FILE_002 页面横幅/generatedAt 展示与 admin 一致。

## 第 5 节 在线编辑页（edit）

**整页不可达**：编辑为变更语义（content 读取为编辑前置、content-save 为变更），readonly 无入口——名称列 file 点击无动作（第 2 节）、搜索结果 file 名称点击无动作（4.7.1）、edit 路由组件内角色兜底跳回列表、Monaco 不加载（组件体系声明）；**v1.4：版本历史（4.6）随编辑能力整组负空间——无版本面板/预览/恢复/设置入口**。

## 第 6 节 详情页

N/A（同 admin 第 6 节：无详情类接口，属性在列表列呈现）。

## 第 7 节 路由定义

| 路由 | meta | 与 admin 差异 |
|------|------|--------------|
| /files | `{requiresAuth:true}` | 同路由同页面组件（组件内部按角色渲染子集视图）；无独立 readonly 路由；v1.4 搜索/路径跳转可用 |
| /files/trash | `{requiresAuth:true}` | 同上 |
| /files/quota | `{requiresAuth:true}` | 同路由同页面组件（v1.4）：只读展示配额表/总览/告警记录/占用速查，无新建与操作列 |
| /files/edit | `{requiresAuth:true}` | 组件内角色兜底（readonly 跳回 /files）——入口已在第 2 节负空间；v1.4 版本历史面板同不可达 |
| 框架菜单 | — | 「文件管理」「回收站」「磁盘配额」菜单项对 admin/readonly 均可见（服务端按 ADR-018「全可看」下发） |

**路径例外登记（W-03）**：`POST /files/trash/cleanup/update` 为 v0.8.0 已发布路径，四段式，作为永久例外保留（沿 monitoring v1.5 3.1 先例；api-file-manager.md 3.1 已登记，不改名）；readonly 侧该接口整组负空间（不渲染开关/输入/保存）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | readonly Action 与 api 只读接口一致、无虚构接口 | ✅ **v1.5：8 Action**（entryList / trashList / trashCleanupGet / entrySearch / entryResolve / quotaList / quotaUsage / quotaAlertList）=api 3.3 readonly ✓ 项全集（8/40） |
| 2 | 负空间检查：api 3.3 权限矩阵 ✗ 项逐项对应 | ✅ **v1.5：32/32**（第 2 节表：既有 20〔上传下载 5/编辑 2/整理 4/元数据 2/压缩解压 2/回收站治理 2/路径边界 2/候选清单 1〕+ v1.4 新增 9〔版本 5：versionList/versionContent/versionRestore/versionSettingGet/versionSettingSave；配额写 4：quotaCreate/quotaUpdate/quotaDelete/quotaRefresh〕+ v1.5 新增 3〔entryArchiveDownload / chunkStatus / trashCleanupUpdate〕=32；8 ✓ + 32 ✗ = 40 机械对齐；**Gate 1 I-03 订正：既有 20 分项中「元数据 3 项」为笔误，chmod/chown 共 2 项**） |
| 3 | 子集视角与 admin 公共定义单一事实源（无字段差异、无查询差异、排序视图全等） | ✅ 第 4 节引用声明 |
| 4 | S8 字典同源 enums.ts（取值逐字一致；trash_entry_status 不进 UI 同声明；v1.4 +quota_status / quota_alert_level） | ✅ 第 3 节 |
| 5 | AUTH_008 边界拒绝文案与全局拦截器一致（正常 UI 不可达） | ✅ 第 1 节 |
| 6 | ADR-018 三禁落法：禁变更=写操作/编辑页负空间；禁上传下载=上传按钮/拖拽监听/下载按钮不渲染；禁终端=本模块无终端作用对象 | ✅ 第 2/4/5 节 |
| 7（v1.3） | 回收站「来源」列随 admin 第 4A.2 节同源呈现（两角色同见，FL 附录A「回收站对外入站：只读用户不可触发、仅在列表看到来源」）；回收站对外入站的进程内契约（api v1.2 §4.3）对只读用户无入口、无触发路径；Action（2）/负空间（20）/字典/路由零变更 | ✅ 第 2/4 节 |
| 8（v1.4） | 搜索与路径跳转两角色可用（entrySearch/entryResolve ✓）：搜索结果视图与「打开所在目录」照常，仅 file 名称点击无动作（不进 edit 页）；路径跳转目录进入/文件定位高亮照常（entryResolve 两角色 ✓） | ✅ 第 2/4 节 + admin 4.7 |
| 10（v1.5） | v0.8.0 已发布能力只读闭环：trashCleanupGet 只读可见（摘要与当前天数），自动清理开关/天数/保存不渲染（trashCleanupUpdate ✗）；打包下载与分块续传状态均为负空间（entryArchiveDownload ✗ / chunkStatus ✗，与 ADR-018 禁下载、上传整节负空间一致） | ✅ 第 2/4 节 |
| 9（v1.4） | 磁盘配额只读可见：quotaList / quotaUsage / quotaAlertList 3 个 ✓ Action 落点（列表/总览条/占用速查/告警记录区），新建按钮与操作列（quotaCreate/Update/Delete/Refresh 4 ✗）不渲染；版本历史 5 ✗ 整组负空间（行操作「版本」/版本设置/4.6 Drawer 不加载）；字典 +2 与路由 /files/quota 同步 | ✅ 第 2/4 节 + admin 4.6/4.8 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-11-12 | initial | 首次生成：只读视角为 admin 子集（2 Action、/files 与 /files/trash 同页面、edit 页不可达）；api 3.3 权限矩阵 20 个 ✗ 项逐项负空间对应（含 ADR-018 禁上传下载专项：上传按钮+拖拽监听+下载按钮不渲染）；公共页定义单一事实源 = admin 文档 |
| v1.1 | 2026-11-14 | update | Gate 1 WARN 收尾随 admin v1.1 联动（W1~W3 修复主体在 admin 文档，本文档维持子集视角）：第 4 节引用行扩为「第 4 节（files）+ 第 4A 节（trash）」，trash 工具栏/操作列差异行标注 admin 第 4A.1/4A.3 节引用（trash 公共定义回归 admin 单一事实源，消除「子集文档反客为主」），files Dialog 差异行 8 类→9 类（4.4.1~4.4.9，压缩 Dialog 补全随负空间不变）。机械复验摘录（grep 实跑 2026-11-14）：`grep -c "targetName" readonly` = 0（exit=1——readonly 无写表单，targetName 无落点为正确负空间）；admin 侧三处修正复验输出见 admin 文档 v1.1 行 |
| v1.2 | 2026-11-30 | 无交互变更（负空间复核） | v0.7 迭代随 admin PageSpec v1.2 / api v1.1 同步（D0 报告 B4 文件递归 chmod 选项）：①负空间 entryChmod 行补注——「应用到目录内全部内容」递归选项随权限弹窗整体不渲染，readonly 无触发路径（伪造 recursive 请求同被 AUTH_008 拦截）；②Action（2）/负空间（20）/字典/路由零变更；③admin 侧权限弹窗递归确认 Modal 为 admin 专属，readonly 文档无对应节 |
| v1.3 | 2026-11-30 | interface_changed（additive，随 admin 同步） | 新裁决登记随 admin PageSpec v1.3 / api v1.2 同步（回收站接收站点管理删除站点时交来的网站根目录，trash/list 响应 +source/+sourceRef）：①第 4 节差异表 +「trash 表格『来源』列」行——与 admin 完全一致、照常显示（查看能力全可看）；②第 8 节 +检查 7；③**Action（2）/负空间（20）/字典/路由零变更**——回收站对外入站为进程内契约，只读用户无入口无触发路径；**同日收尾订正（不升版本）**：文档头「最后更新」补更新说明（原只有日期）；**Gate 1 订正（不升版本，2026-11-30，I-03）**：第 8 节行 2 分项「元数据 3 项」订正为 2 项（分项相加=20，与总数一致） |
| v1.5 | 2026-12-21 | rule_added / action_changed（随 admin 同步） | v0.8.0 已发布能力文档同步补登（admin v1.5 / api v1.4 同步；保留 v1.4 设计）：①**Action 7→8（+1 读）**——trashCleanupGet（GET /files/trash/cleanup，trash 页自动清理设置条只读摘要）；**负空间 29→32（+3）**——entryArchiveDownload（数据取出，file.download 无）、chunkStatus（上传管线整体负空间）、trashCleanupUpdate（自动清理设置条开关/输入/保存不渲染）；②第 4 节差异表 + 自动清理设置条行；③第 8 节检查 1/2 更新、+检查 10；**8 ✓ + 32 ✗ = 40 机械对齐** |
| v1.4 | 2026-12-21 | interface_added（随 admin 同步）/ rule_added | v0.8.1 B3 文件管理增强只读同步（admin PageSpec v1.4 / api v1.3 同步；ADR-040 设计默认待复核 ⚠️A13~A15）：①**Action 2→7（+5 读）**——entrySearch、entryResolve、quotaList、quotaUsage、quotaAlertList（GET 7 个）；**负空间 20→29（+9）**——version 5（versionList / versionContent / versionRestore / versionSettingGet / versionSettingSave 整组负空间：行操作「版本」/版本设置按钮/4.6 Drawer/4.4.10 设置 Dialog 不渲染）+ quota 写 4（quotaCreate / quotaUpdate / quotaDelete / quotaRefresh：新建按钮与操作列不渲染）；②可见页面 +/files/quota（config，只读展示配额表/总览/告警记录/占用速查）；③第 4 节差异表：v1.4 新增 4.7 搜索与路径跳转（可用）、4.6 版本历史（N/A）、4.8 磁盘配额页（只读可见）三行，files 工具条/表格/搜索结果视图/Dialog 行同步；④第 3 节字典 +quota_status / quota_alert_level；⑤第 7 节路由 +/files/quota、菜单 +「磁盘配额」；⑥第 8 节检查 1/2/4 更新、+检查 8/9；readonly 不加载 Monaco（版本只读预览亦不加载）；**7 ✓ + 29 ✗ = 36 机械对齐** |
| v1.5（Gate 1 订正，不升版本） | 2026-12-21 | content_changed（文档口径订正） | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：①**W-08**——第 2 节越界兜底现况描述旧守卫名 RoleRequired → RequirePerm（权限键见 3.3）；②**W-03**——第 7 节补路径例外登记：POST /files/trash/cleanup/update 为 v0.8.0 已发布路径（四段式），作为永久例外保留（readonly 侧整组负空间不变）；③**W-10**——状态行 ⚠️A13~A15 设计默认改为「用户 2026-12-21 已确认（ADR-040）」；④头部最后更新同步 | 第 2 节 / 第 7 节 / 6.1 |

> FX 清单执行方式同 admin 文档第 9 节注记（清单文件未随 payload 发布，按 9 节结构落实 + 第 8 节自查；全量留待 Gate 1）。
