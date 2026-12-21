# PageSpec · 文件管理器（file-manager） · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.5 |
| 状态 | 稳定（v1.4 增量 ⚠️A13~A15 设计默认用户 2026-12-21 已确认（ADR-040）） |
| 最后更新 | 2026-12-21（**v1.5 v0.8.0 文档同步补登**：Action 36→40（+entryArchiveDownload / chunkStatus / trashCleanupGet / trashCleanupUpdate），补登目录打包下载（工具栏「打包下载」+目录行「打包下载」）、分块续传（刷新后续传）、回收站自动清理设置条（4A.1）；FILE_017 错误映射；第 8 节自查同步）；2026-12-21（**Gate 1 订正，不升版本**：W-07 Action 表 quotaUsage 行与 4.8.1/4.8.2 正文对齐（删除「行操作『立即统计』」）；I-07 FILE_016 版本标注 v1.3 → v1.2；第 9 节 +Gate 1 订正行）；2026-12-21（v1.4 v0.8.1 B3 增量：目录内文件搜索 / 路径输入跳转 / 文件版本历史 / 磁盘配额页——Action 22→36（+14），新增 4.6 版本历史、4.7 搜索与路径跳转、4.8 磁盘配额页与 /files/quota 路由；错误码 FILE_018~020；字典 +quota_status / quota_alert_level；编辑页版本历史入口与保存版本留存反馈；readonly 同步见 readonly v1.4）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-03 第 7 节补 `/files/trash/cleanup/update` 四段式永久例外登记；W-07 第 8 节检查 11 改 32 个 ✗ 项（v1.5）；W-10 状态行 ⚠️A13~A15 改为用户 2026-12-21 已确认（ADR-040）；6.1 +Gate 1 订正行） |
| 用户类型 | admin（readonly 视角为本文档子集，差异见 ../readonly/file-manager/file-manager.md） |
| 唯一数据源 | 02-detailed/api/api-file-manager.md v1.4 |
| 组件体系 | Vue 3 + Naive UI（NDataTable/NSelect/NInput/NButton/NSwitch/NTag/NPopconfirm/NModal/NDrawer/NAlert/NEmpty/NDescriptions/NProgress/NGrid/NUpload 触发/NCheckbox；在线编辑器=Monaco Editor 深度集成；栈 profile 为 go-vue3〔**2026-11-30 订正**：原写「无激活栈 profile，不使用 vue3-engine 栈 Scm\* 组件」，与 profile 已激活 go-vue3 的现状不符〕，该栈规范未定义 Scm\* 组件体系，组件选型为 Naive UI（Monaco 为 idea.md §5.3 前端关键组件给定选型）） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-file-manager.md D-01~D-26）+ ADR-018 + ⚠️A12 + FL v1.3 推导，标注于各节；v1.4 增量依据 ADR-040（⚠️A13~A15 设计默认已确认）与 api v1.3 4.4/4.5；v1.5 为 v0.8.0 已发布能力补登（api v1.4 D-26，无新设计默认） |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | file-manager（域前缀 /files） | api 文档 3.1 |
| 业务类型 | **混合形态（诚实标注）**：主数据型聚合根 trash_entry（in_trash→restored/purged 生命周期，回收站页承载）+ 工具类文件动作集合（file_entry 实时投影零台账，D2/D3 判定）——分册 2.1 三型之外，与 service-mgmt「诚实标注」同口径 | api 1.4；domain-model.md file-manager 域 |
| 页面类型 | **config ×3 + code ×1**：files（文件管理列表页，标准列表：无 Tab/无左树右表——回收站与磁盘配额为独立路由页非 Tab，不触发 hybrid）、trash（回收站列表页，config）、**quota（磁盘配额页，config，第 4.8 节，v1.4）**、edit（在线编辑页，**code**——Monaco 第三方组件深度集成，分册 2.2 触发条件） | 分册 2.2；api 3.1 |
| UI 框架 | Naive UI + Monaco Editor（edit 页） | 栈版本表 |
| 状态管理 | Pinia：fileStore（currentPath/breadcrumb/viewMode 列表图标/sortParams/entries/generatedAt/inFlightSet/selection 多选/目录选择器态；**v1.4：searchQuery/searchRecursive/searchResult/searchActive/highlightPath 定位高亮**）；trashStore（trashItems/total/inFlightSet）；editorStore（path/content/dirty/savedMeta；**v1.4：versionPanelOpen/versions/versionContent/versionSettings**）；**quotaStore（v1.4：quotas/totals/alerts/alertsTotal/inFlightSet/usagePreview）**；枚举常量 store（与 account-auth/monitoring/service-mgmt 共用 enums.ts） | 栈版本表 |
| 错误处理 | 统一拦截器按 api 3.4 code 分流：AUTH_001/002→跳登录（全局）、AUTH_003→CSRF 提示（全局）、AUTH_008→「权限不足：只读角色禁止该操作」（全局边界拒绝，正常 UI 无入口不触发）、AUTH_012→字段级校验提示（**v1.4：搜索关键词 q、版本设置 keepPerFile/capacityBytes、配额 limitBytes/warnPercent、告警 limit** 等，优先展示 data.fields[].message；正常 UI 由控件约束不可达）、FILE_001/007/008/010/015→「参数非法」兜底提示（正常 UI 由控件约束不可达，api R-14）、FILE_002→error「该路径不受管理（越界或命中排除目录）」+ data.reason（D-01；正常导航不可达，符号链接外指等兜底；**v1.4：路径输入跳转、搜索起始目录、恢复版本、配额创建同码**）、FILE_003→warning「条目不存在（可能已被删除）」+ 自动刷新列表、FILE_004→warning「{目标} 已存在」（D-13 无覆盖语义动作）、FILE_005→**冲突决策 Modal**（4.4.8，D-07 核心交互）、FILE_006→warning「该文件为二进制或超过 1MiB，请下载后本地编辑」（D-05）、FILE_009→error「压缩包包含越界条目（安全拦截），已整体取消解压」（zip slip，D-07）、FILE_011→warning「超过单请求 5MiB 上限」（兜底，前端预判走分块；**v1.2：递归 chmod 清点超上限同码——error「目录内条目超过 50000 项，无法一次性应用，请分目录操作」，零修改**；**v1.4：版本恢复时当前文件超过 1MiB 无法留存同码——error「当前文件超过 1MiB，无法安全恢复历史版本」，当前文件不动**）、FILE_012→warning「目标目录不存在」+ 刷新、FILE_013→error「文件系统错误：{data.reason}」（磁盘满/权限等如实呈现；**v1.2：递归 chmod 目录自身失败同码，此时内容未改动**；**v1.4：版本恢复留存当前内容失败同码，当前文件不动**）、FILE_014→warning「回收站条目不存在或已处理」+ 刷新回收站；**v1.5：FILE_017→error「{data.reason}」（目录打包下载超限：文件数 >10000 或未压缩总量 >1GiB，服务端文案写明超限项与上限，开流前返回无半截流）；**v1.4：FILE_018→warning「历史版本不存在或已被清理」+ 重拉版本列表；FILE_019→warning「配额不存在或已被删除」+ 重拉配额列表；FILE_020→warning「该目录已存在配额」（data.path 指向已有配额，编辑已有项而非新建）**；**FILE_016（v1.2）不经本模块 HTTP 接口产生**——仅进程内契约返回给调用方模块（站点管理），前端无映射、不虚构文案 | api 3.4 + D-01/D-05/D-07/D-13/D-17/D-18/D-21~D-25 |

## 第 2 节 Action 定义（与 API 一一对应）

| Action | 方法 | 路径 | 页面 | 权限 | CSRF |
|--------|------|------|------|------|------|
| pathScopeGet | GET | /files/path-scope/get | files·路径边界设置 Dialog | admin | —（GET） |
| pathScopeUpdate | POST | /files/path-scope/update | files·路径边界设置 Dialog | admin | ✓ |
| entryList | GET | /files/entry/list | files（列表主数据）+ 移动/解压目录选择器 | admin+readonly | —（GET） |
| entrySearch（v1.4） | GET | /files/entry/search | files·搜索框（4.1/4.7） | admin+readonly | —（GET） |
| entryResolve（v1.4） | GET | /files/entry/resolve | files·路径输入框跳转（4.1/4.7） | admin+readonly | —（GET） |
| entryUpload | POST | /files/entry/upload | files·工具栏上传（≤5MiB 分支） | admin | ✓ |
| chunkInit | POST | /files/upload/chunk-init | files·工具栏上传（>5MiB 分支第 1 步） | admin | ✓ |
| chunkUpload | POST | /files/upload/chunk | files·工具栏上传（>5MiB 分支第 2 步，逐块循环） | admin | ✓ |
| chunkComplete | POST | /files/upload/chunk-complete | files·工具栏上传（>5MiB 分支第 3 步） | admin | ✓ |
| entryDownload | GET | /files/entry/download | files·行操作「下载」 | admin | —（GET 只读） |
| entryContent | GET | /files/entry/content | edit 页进入加载 | admin | —（GET 只读） |
| entryContentSave | POST | /files/entry/content-save | edit 页「保存」 | admin | ✓ |
| entryCreate | POST | /files/entry/create | files·工具栏「新建」Dialog | admin | ✓ |
| entryRename | POST | /files/entry/rename | files·行操作「重命名」Dialog | admin | ✓ |
| entryMove | POST | /files/entry/move | files·行操作「移动」Dialog | admin | ✓ |
| entryDelete | POST | /files/entry/delete | files·行操作「删除」 | admin | ✓ |
| entryChmod | POST | /files/entry/chmod | files·行操作「权限」Dialog（含「应用到目录内全部内容」确认 Modal，v1.2） | admin | ✓ |
| entryChown | POST | /files/entry/chown | files·行操作「属主」Dialog | admin | ✓ |
| systemAccountsList | GET | /files/system-accounts/list | files·属主 Dialog 候选数据源 | admin | —（GET） |
| entryArchive | POST | /files/entry/archive | files·工具栏「压缩」Dialog（4.4.9） | admin | ✓ |
| entryUnarchive | POST | /files/entry/unarchive | files·行操作「解压」Dialog（归档行） | admin | ✓ |
| trashList | GET | /files/trash/list | trash（列表主数据） | admin+readonly | —（GET） |
| trashRestore | POST | /files/trash/restore | trash·行操作「还原」 | admin | ✓ |
| trashPurge | POST | /files/trash/purge | trash·工具栏「清空」 | admin | ✓ |
| versionList（v1.4） | GET | /files/version/list | 4.6 版本历史面板（行操作「版本」/ edit 页头部入口） | admin | —（GET） |
| versionContent（v1.4） | GET | /files/version/content | 4.6 版本历史面板·版本预览 | admin | —（GET） |
| versionRestore（v1.4） | POST | /files/version/restore | 4.6 版本历史面板·行操作「恢复此版本」 | admin | ✓ |
| versionSettingGet（v1.4） | GET | /files/version/setting | 4.4.10 版本设置 Dialog | admin | —（GET） |
| versionSettingSave（v1.4） | POST | /files/version/setting-save | 4.4.10 版本设置 Dialog | admin | ✓ |
| quotaList（v1.4） | GET | /files/quota/list | quota 页（4.8 列表主数据） | admin+readonly | —（GET） |
| quotaUsage（v1.4） | GET | /files/quota/usage | quota 页·工具栏「占用速查」+ 新建/编辑 Dialog「统计此目录」预览（两角色） | admin+readonly | —（GET） |
| quotaAlertList（v1.4） | GET | /files/quota/alert-list | quota 页·告警记录区 | admin+readonly | —（GET） |
| quotaCreate（v1.4） | POST | /files/quota/create | quota 页·工具栏「新建配额」Dialog（4.8.2） | admin | ✓ |
| quotaUpdate（v1.4） | POST | /files/quota/update | quota 页·行操作「编辑」Dialog（4.8.2） | admin | ✓ |
| quotaDelete（v1.4） | POST | /files/quota/delete | quota 页·行操作「删除」 | admin | ✓ |
| quotaRefresh（v1.4） | POST | /files/quota/refresh | quota 页·行操作「刷新统计」 | admin | ✓ |
| entryArchiveDownload（v1.5） | GET | /files/entry/archive-download | files·工具栏「打包下载」+ 目录行名称旁「打包下载」 | admin | —（GET；权限 file.download） |
| chunkStatus（v1.5） | GET | /files/upload/chunk-status | files·上传管线（刷新后继续上传前查询已收块） | admin | —（GET） |
| trashCleanupGet（v1.5） | GET | /files/trash/cleanup | trash 页·自动清理设置条（两角色可见） | admin+readonly | —（GET） |
| trashCleanupUpdate（v1.5） | POST | /files/trash/cleanup/update | trash 页·自动清理设置条「保存」 | admin | ✓ |

> S7 一致性：**v1.5 起 40 Action 与 api-file-manager.md v1.4 文档口径 40 接口一一对应**（v1.4 基线 36 + v1.5 补登 4：entryArchiveDownload / chunkStatus / trashCleanupGet / trashCleanupUpdate；一接口一 Action，无未覆盖、无虚构）。CSRF Token 由全局拦截器统一注入 `X-CSRF-Token`（**23 个 POST 全覆盖**：既有 16 + v1.4 新增 6〔versionRestore、versionSettingSave、quotaCreate/Update/Delete/Refresh〕+ v1.5 新增 1〔trashCleanupUpdate〕，api 3.3 矩阵）。

**刷新纪律**（api D-03「按需拉取」契约的前端落法；写操作响应多不含投影快照，与 service-mgmt「快照直更」的差异点）：

| 触发 | 行为 |
|------|------|
| 进入页面 / 点击「刷新」/ 面包屑与上级导航 / 路径输入跳转成功 | entryList 重拉（loading 态）；trash 页同构 trashList；**v1.4：quota 页进入/刷新 → quotaList + quotaAlertList 并行重拉** |
| **改变目录内容**的操作成功（upload/chunkComplete/create/rename/move/delete/archive/unarchive/restore） | **重拉当前列表**（响应无投影快照，api 4.2.4；操作驱动刷新，D-03） |
| **v1.4 搜索**（entrySearch 成功） | 进入搜索结果视图（不重拉 entryList）；点「返回当前目录」/面包屑导航/「刷新」→ 退出搜索视图并重拉 entryList；搜索态下执行写操作成功 → 重拉当前目录并退出搜索态（结果可能已过期，不保留陈旧结果） |
| **v1.4 版本**（versionRestore 成功 changed=true） | 版本面板内重拉 versionList（保留面板打开）；当前文件内容已变 → 若 edit 页打开则提示「已恢复到历史版本，请重新加载内容」并由用户点「重新加载」重拉 entryContent（不自动覆盖编辑器未保存内容）；文件列表行 mtime/size 直更或下次刷新可见 |
| **v1.4 配额**（quotaCreate/Update/Delete/Refresh 成功） | 重拉 quotaList（+ quotaAlertList 当刷新产生告警或删除级联）；不整页刷新 |
| **仅改元数据**的操作成功（chmod/chown/content-save） | 以响应新值直更对应行（mode/mtime/size，api 响应含刷新值），不整表重拉；**v1.2：递归 chmod 同样只直更当前行**（子项不在当前目录列表内呈现，无需重拉；部分失败的明细经页面级 NAlert 呈现） |
| pathScopeUpdate 成功 | 关闭 Dialog + message「已生效」；当前目录可能变为越界（排除自身）→ FILE_002 页面提示兜底（api FR-02） |
| 无自动轮询 | 不设定时轮询（D-03：按需拉取；文件系统无推送语义，手动+操作驱动） |
| purge 成功 | message「已清空 N 条」+ 重拉 trashList |
| 页面卸载 | 清理 inFlight/目录选择器/editor 态；edit 页有 dirty 拦截（第 5 节） |

## 第 3 节 字典 Key 清单

| Key | 取值（=01-solution/04-business-enum.md 定稿） | 用途 |
|-----|--------------------------------------------|------|
| file_type | file / directory / symlink | entryType 列 dict + 图标映射（第 4.2 节） |
| archive_format | tar / tar.gz / zip | 压缩 Dialog format NSelect（第 4.4.9 节）+ 解压行识别（第 4.4.6 节） |
| panel_role | admin / readonly | 菜单可见性判定（authStore 复用；readonly 为子集视角，见 readonly 文档） |
| trash_entry_status | in_trash / restored / purged | **不进入 UI 字典**——trash/list 恒为 in_trash 子集（api I-02 服务端过滤），页面无状态列；登记于此仅作枚举池对齐声明，不渲染 |
| quota_status（v1.4） | ok / warning / exceeded / unavailable | quota 页配额状态列 NTag 字典（第 4.8 节；null=待统计单独以「待统计」灰字呈现，不虚构枚举值） |
| quota_alert_level（v1.4） | warning / exceeded / recovered | quota 页告警记录「级别」列 NTag 字典（第 4.8 节：warning=预警，exceeded=超限，recovered=已恢复） |

局部常量（非枚举池条目，前端 TS 常量）：回收站条目类型 `file / directory`（api 4.1.1 内联 CHECK 两值，与 file_type 值域不同——symlink 删除归 file）；排序域 `name / size / mtime` + `asc / desc`；冲突策略 `ask / overwrite / skip`（还原 `ask / overwrite`）；**v1.3：回收站来源 `file_manager / site_mgmt`**（api 3.4 TRASH_ENTRY_SOURCES，本模块常量、非池枚举）及展示名映射 `file_manager → 文件管理`、`site_mgmt → 站点管理`；**v1.4**：配额状态展示名 `ok → 正常`、`warning → 预警`、`exceeded → 超限`、`unavailable → 不可用`、`null → 待统计`；告警级别展示名 `warning → 预警`、`exceeded → 超限`、`recovered → 已恢复`；配额阈值范围常量 `QUOTA_LIMIT_MIN=1 MiB`、`QUOTA_LIMIT_MAX=10 TiB`、`warnPercent` 1~99 默认 80；版本设置范围 `keepPerFile` 1~100 默认 20、`capacityBytes` 64 MiB~10 GiB 默认 512 MiB（输入以 MiB 展示、提交换算为字节）；搜索上限展示文字 `SEARCH_MAX_RESULTS=500`、`SEARCH_MAX_SCANNED=100000`（仅文案引用，不参与计算）。

**数据源规范偏差声明**（同 account-auth/panel-core/monitoring/service-mgmt 先例）：不实现 `POST /{domain}/dict/batch`（分册 3.6）——枚举全部固定值，字典由前端 TS 常量提供（enums.ts 单一事实源，共用同一文件）。此偏差为设计决策，待 Gate 1 复核。

**状态/类型颜色方案**（分册语义映射）：

| 值 | 颜色/图标 | 语义依据 |
|----|----------|---------|
| entryType=directory | 文件夹图标（蓝灰） | 目录 |
| entryType=symlink | 链接图标（紫色）+ 名称尾注「→ 目标」（列表不展开目标，api 4.2.4） | 符号链接 |
| entryType=file | 按扩展名文件图标映射表（.md/.json/.sh/.go/.py/.js/.log/归档类/默认文档图标）；未识别扩展名→默认文件图标 | 文件 |
| 回收站 entryType | file/directory 两值同上映射（api 内联两值） | — |
| quota_status（v1.4） | ok=success / warning=warning / exceeded=error / unavailable=default（灰）+ 文字；null→default「待统计」 | 配额页状态列（第 4.8.2 节） |
| quota_alert_level（v1.4） | warning=warning / exceeded=error / recovered=success | 配额页告警级别列（第 4.8.2 节） |

## 第 4 节 列表页（核心页，/files）

**权限**：admin 全功能；readonly 为子集（无工具栏写按钮、无行写操作、无路径边界设置，见 readonly 文档）。

### 4.1 工具条（确认项 2 的落位）

| 区 | 控件 | 组件 | 行为 |
|----|------|------|------|
| 导航区 | 面包屑 + 上级按钮 | NBreadcrumb + NButton（NArrowUp 图标） | currentPath 逐段拆分（受管根为根段）；逐级点击=切换目录重拉 entryList；**v1.4：路径输入跳转**——工具条右侧（或面包屑下方）路径输入框 NInput（placeholder「输入绝对路径后回车跳转，如 /www/example.com」；预填当前路径或空，获焦全选；两角色可见）+「跳转」NButton；回车/点击 → entryResolve `{path}`（第 4.7 节完整错误流）；成功后目录→更新 currentPath 重拉 entryList、文件→进入 parentPath 目录重拉并定位高亮该文件行（message「已定位到文件 {name}」）；**原「无路径输入框（api OUT-6）」随 v1.3 PRD OUT 翻转失效，本行修订** |
| 搜索区（v1.4） | 搜索框 + 包含子目录 + 搜索/清除 | NInput（search，placeholder「在当前目录中搜索文件名…」）+ NCheckbox「包含子目录」（默认勾选，对应 recursive:true）+ NButton「搜索」/「清除」 | 输入 ≥1 字符后回车或点「搜索」→ entrySearch `{path: currentPath, q, recursive}`（第 4.7 节）；搜索中按钮 loading；清除→退出搜索结果视图回到当前目录列表（不重拉，复用已缓存列表）；**两角色可见** |
| 排序区 | 排序字段 + 方向 | NSelect + NButton（asc/desc 切换） | name/size/mtime（默认 name/asc，api D-03）；变更即重拉（服务端排序）；搜索视图下隐藏排序/视图切换（结果按路径升序固定） |
| 视图区 | 列表/图标切换 | NButtonGroup | viewMode 切换（P3 前端呈现态，不调接口）；列表=NDataTable，图标=NGrid 卡片（4.2） |
| 操作区（admin） | 上传 | NButton + 隐形 file input multiple + 全表格区拖拽放置（dragover 高亮） | 走上传管线（4.5；>5MiB 自动分块分支） |
| 操作区（admin） | 新建 | NButton → 4.4.1 Dialog | — |
| 操作区（admin） | 压缩 | NButton（selection≥1 时可用）→ 4.4.9 Dialog | 多选行打包 |
| 操作区（admin） | 路径边界设置 | NButton（齿轮图标）→ 4.4.7 Dialog | ⚠️A12 |
| 操作区（admin） | 版本设置（v1.4） | NButton（图标）→ 4.4.10 Dialog | 全局版本留存设置（keepPerFile/capacityBytes） |
| 操作区（admin） | 打包下载（当前目录，v1.5） | NButton（当前目录已解析时可用；loading 防抖） | 以当前浏览目录为根调 entryArchiveDownload（GET 流下载，文件名 `{目录名}.tar.gz`）；FILE_017 → error 呈现 data.reason（开流前返回，无半截流）；越界 FILE_002 走页面横幅 |
| 信息区 | 刷新 | NButton（loading 防抖） | 重拉 entryList（搜索态下=退出搜索并重拉） |

表格上方灰字「数据生成于 {generatedAt 本地时区}」；selection 状态提示「已选 N 项」（多选框列承载压缩与批量删除——批量删除=逐行 entryDelete 循环 + 单一确认，见 4.3）。

### 4.2 表格列（NDataTable，确认项 3；图标视图=NGrid 卡片：图标+名称，操作经选中后工具栏，与列表视图同一 Action 集）

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 选择 | checkbox | 50 | 多选（admin；readonly 不渲染选择列——无批量操作场景） |
| 名称 | link + 图标 | 260 fixed:left | items[].name（前置文件图标，第 3 节映射）；点击行为分流：directory→进入目录（重拉）；symlink→无动作（不展开目标，api 4.2.4）；file→打开编辑页（第 5 节；仅 admin——readonly 侧 file 点击无动作，编辑为其负空间）；**v1.4：路径跳转定位到文件时该行高亮（highlightPath，滚动到可见，5 秒后或下一次操作清除；目录不存在回退受管根）**；**v1.5：目录行名称右侧追加「打包下载」轻按钮（仅 admin，独立 loading 防抖）→ entryArchiveDownload(该目录 path)；readonly 不渲染** |
| 类型 | dict(file_type) + 图标 | 100 | items[].entryType |
| 大小 | text（右对齐） | 120 | items[].size 人类可读格式（B/KB/MB，前端格式化；目录恒 0，api 4.2.1） |
| 权限 | text | 110 | items[].mode 八进制原值（如 `0644`；rwx 分组呈现归后续迭代，PageSpec v1.0 从简） |
| 属主 | text | 160 | items[].ownerUser / ownerGroup |
| 修改时间 | text | 180 | items[].mtime 本地时区 |
| 操作 | action | 320 fixed:right | 见 4.3（readonly 视角整列不渲染） |

无分页（全量返回 D-03）、排序控件在工具条（服务端排序）；total 展示（「共 N 项」）；空目录 → NEmpty「此目录为空」（常态非错误）；加载中 → 表格骨架；FILE_002 → 页面级 NAlert error「该路径不受管理（越界或命中排除目录）」+「返回受管根」按钮（重置到受管根重拉）。

### 4.3 操作列（operList，确认项 4）

**按钮集合与可见性**（前端维护完整按钮集；可见性由条目类型权威值 entryType + 归档扩展名识别控制——api 无逐条目 canOperate 布尔，类型判断为前端呈现约束、服务端各自校验兜底，R-14 职责分离同 service-mgmt 先例）：

| 按钮 | 可见性条件 | 二次确认 | 调用 |
|------|-----------|---------|------|
| 下载 | entryType=file（symlink 不提供——下载目标为链接本体无意义，从紧；**v1.5：目录行不提供单文件下载，目录走名称旁「打包下载」entryArchiveDownload**） | 无 | entryDownload（window 触发流下载；下载动作经 api 记 security 审计，D-08，前端无感知） |
| 编辑 | entryType=file | 无 | 跳转 edit 页（第 5 节；FILE_006 由 entryContent 加载时返回） |
| 版本（v1.4） | entryType=file（常规文件；symlink 不提供——版本按文件真实路径记录，symlink 行以其解析目标为准但入口从紧仅常规 file 行） | 无 | versionList → 打开 4.6 版本历史面板（Drawer；不离开列表；无版本时面板内 NEmpty「暂无历史版本」+ 提示「保存文件内容时自动留存写前版本」） |
| 重命名 | 恒显 | 无（同名 FILE_004 直接反馈，D-13） | 4.4.2 Dialog |
| 移动 | 恒显 | 无（冲突走 4.4.8 决策） | 4.4.3 目录选择器 Dialog |
| 解压 | 归档扩展名识别（.tar/.tar.gz/.zip，第 3 节局部映射） | 无（越界 FILE_009 安全拦截、冲突走 4.4.8） | 4.4.6 Dialog |
| 权限 | 恒显 | 无 | 4.4.4 Dialog |
| 属主 | 恒显 | 无 | 4.4.5 Dialog |
| 删除 | 恒显 | NPopconfirm「确认删除？条目将移入回收站，可在回收站还原。」 | entryDelete（R-17 可逆删除，轻确认即可） |

批量删除：selection>1 时工具栏出现「删除所选」（NPopconfirm「确认删除所选 N 项？将移入回收站。」）→ 逐行 entryDelete 循环（inFlight 汇总进度）→ 完成后统一重拉；部分失败（FILE_013/003）汇总呈现失败清单、成功项不回滚（各自已入回收站）。

**在途互斥**（PRD N2/P3）：行级 inFlightSet 登记——该行全部操作按钮置 loading/禁用；动作完成（成功或错误终态）解除；无假进度。

### 4.4 Dialog 集合（确认项 5；全部 <5 字段 → NModal Dialog，分册 3.2 表单类型规则）

#### 4.4.1 新建（entryCreate）

| 字段 | 组件 | 校验 |
|------|------|------|
| 类型 | NRadioGroup（文件/目录） | 必选 |
| 名称 | NInput | 必填；不含路径分隔符（FILE_007 兜底，前端预校验分隔符与空值） |

按钮：创建/取消。成功 → message + 重拉。FILE_004 → warning「{名称} 已存在」（D-13）。

#### 4.4.2 重命名（entryRename）

| 字段 | 组件 | 校验 |
|------|------|------|
| 新名称 | NInput（预填当前名） | 同上 |

成功 → 重拉。FILE_004 → warning「目标名称已存在」。

#### 4.4.3 移动（entryMove，目录选择器）

NModal（内嵌 mini 目录浏览器）：面包屑（起始=当前浏览目录）+ 子目录列表（entryList 结果过滤 entryType=directory，点击进入）+「选择此目录」确认按钮。确认 → entryMove `{sourcePath, targetDir, onConflict:"ask"}`。移动到自身/自身子目录 → 服务端 FILE_013/行为拒绝如实呈现（api 未单独建模，从服务端错误如实反馈；不做前端预判虚设规则）。冲突 → 4.4.8。

#### 4.4.4 权限（entryChmod）

| 字段 | 组件 | 校验 |
|------|------|------|
| 权限九宫格 | 3×3 NCheckbox（所有者/组/其他 × 读/写/执行；预勾选自 mode 解析） | 八进制合成显示随勾选联动 |
| 八进制值 | 只读展示 | 合成值 ∈ 0~0777（FILE_015 兜底） |
| 应用到目录内全部内容（v1.2，recursive） | NCheckbox——**仅当 entry.entryType=directory 时渲染**（文件行不出现该选项）；每次打开弹窗重置为不勾选（默认关） | 勾选后选项下方出现说明文字「将把权限 {mode} 同时应用到该目录内的全部文件和子目录（目录内的符号链接不改动）」 |

**完整链路（触发 → 弹窗 → 确认 → Action → 接口；v1.2，api D-17）**：

| 环节 | 行为 |
|------|------|
| 触发 | 行操作「权限」→ 打开权限 Dialog（预勾选自 mode 解析；递归选项重置为不勾选） |
| 未勾选「应用到目录内全部内容」 | 点「保存」→ 直接 entryChmod `{path, mode}`（缺省行为与 v1.1 一致：仅作用于所选对象自身） |
| 勾选「应用到目录内全部内容」 | 点「保存」→ **不直接提交**，弹出 NModal 强确认（标题「应用到目录内全部内容」）：正文「将把权限 {mode} 应用到 {path} 及其内部的全部文件和子目录。此操作会影响目录下的所有内容，且无法一键撤销。确认继续？」；按钮「取消」（关闭确认框、回到权限弹窗，可调整勾选）/「确认执行」（关闭两弹窗并调用 entryChmod `{path, mode, recursive:true}`）。**仅「确认执行」发起请求，确认框自身不带执行** |
| 全部成功（failedCount=0） | message.success「权限已修改」；递归时「已应用到目录内全部内容：{appliedCount} 项」 |
| 部分失败（failedCount>0） | message.warning「已生效 {appliedCount} 项，跳过 {skippedCount} 项（符号链接），失败 {failedCount} 项」+ 页面级可关闭 NAlert（warning）列出失败明细（响应 failures[]，至多 20 条：路径 + 原因）；不重试、不自动续做（用户据汇总修正后可再次发起） |
| FILE_011（清点超上限） | error「目录内条目超过 50000 项，无法一次性应用，请分目录操作」（data.reason 优先）；零修改 |
| FILE_013（目录自身修改失败） | error「文件系统错误：{data.reason}」；此时目录内容未改动 |
| FILE_001（对非目录提交 recursive） | 正常 UI 不可达（选项对文件不渲染）；兜底 error |
| 刷新 | 直更当前行 mode（响应不含投影快照）；目录内子项不在当前列表呈现，无需重拉 |

成功（未勾选递归）→ 行 mode 直更（响应刷新值）。

#### 4.4.5 属主（entryChown）

| 字段 | 组件 | 校验 |
|------|------|------|
| 属主用户 | NSelect（候选 systemAccountsList.users，可清空） | 至少填一项 |
| 属主组 | NSelect（候选 systemAccountsList.groups，可清空） | 同上 |

候选清单打开 Dialog 时加载一次（D-14 实时读取；不缓存）。成功 → 行 owner 直更。

#### 4.4.6 解压（entryUnarchive，仅归档行）

| 字段 | 组件 | 校验 |
|------|------|------|
| 目标目录 | 目录选择器（同 4.4.3，起始=归档所在目录） | 必选 |
| 冲突策略 | NRadioGroup（逐项询问 ask[默认]/覆盖 overwrite/跳过 skip） | api ON_CONFLICT 取值域 |

确认 → entryUnarchive。FILE_009 → error 安全拦截提示（整体取消，零落盘，D-07）；FILE_005 → 4.4.8（ask 分支）。

#### 4.4.7 路径边界设置（pathScopeGet/pathScopeUpdate，⚠️A12）

| 字段 | 组件 | 校验 |
|------|------|------|
| 受管根 | NInput（预填当前值） | 绝对路径形态（FILE_001 兜底）；前端预校验 |
| 排除目录 | NDynamicTags（逐项添加/删除；预填拆分） | 每项绝对路径；不含受管根本身（前端预校验 + FILE_002 兜底，api 4.2.4） |

打开时 pathScopeGet 加载；保存 → pathScopeUpdate → 成功 message「配置已保存并生效」（D-02 同事务审计+副本刷新，前端无感）+ 关闭。

#### 4.4.8 冲突决策 Modal（FILE_005 统一处理，D-07 前端落法）

| 要素 | 行为 |
|------|------|
| 触发 | 任一写 Action 返回 FILE_005（data.conflicts[]） |
| 呈现 | NModal 列出冲突项（名称/类型；还原场景为原路径占用项）；说明文案「目标位置存在同名条目」 |
| 选项 | 上传/移动/解压：「覆盖全部」→ 重发 onConflict=overwrite；「跳过全部」→ 重发 onConflict=skip（还原无此项）；「取消」→ 关闭不重发（放弃；还原场景语义=放弃，api D-07） |
| 落盘保证 | ask 分支服务端零落盘（api D-07 预检），前端无「部分完成」中间态 |
| 重发后 | 按原 Action 刷新纪律收尾（4.x 各节） |

#### 4.4.9 压缩（entryArchive，Gate 1 W2 修复补全）

| 字段 | 组件 | 校验 |
|------|------|------|
| 打包对象 paths | 只读摘要「已选 N 项」（4.1 多选框 selection 承载，不逐项罗列不可编辑） | 进入 Dialog 前由工具栏按钮 selection≥1 保证；req 以 selection 对应 items[].path[] 提交（api 4.2.4 paths[]） |
| 格式 format | NSelect（archive_format 三选一：tar / tar.gz / zip；必选，默认预选 zip 为 UI 呈现选择——请求恒带 format，api req 必填无缺省） | 取值 ∈ archive_format（FILE_008 兜底，正常 UI 由 NSelect 约束不可达） |
| 产物名 targetName | NInput（选填；placeholder「留空 = archive.{ext}（按格式）」） | 不含路径分隔符（FILE_007 兜底，前端预校验）；留空=服务端缺省名 `archive.{ext}` 按 format 扩展名生成（api 4.2.4） |

确认 → entryArchive `{paths[], format, targetName?}`；产物落**当前浏览目录**（含目录条目递归打包，api 4.2.4）。成功 → message「已压缩 N 项 → {data.path}」+ 重拉当前列表（刷新纪律「改变目录内容」行）；FILE_004 → warning「{产物名} 已存在」（**D-13 同名直接错误、无覆盖决策**——非 D-07 冲突决策流，不触发 4.4.8）；FILE_002 → error 越界提示（paths 任一越界整体不执行，第 1 节兜底）。

#### 4.4.10 版本设置 Dialog（versionSettingGet / versionSettingSave，v1.4）

入口：files 工具条操作区「版本设置」按钮（admin）或 4.6 版本面板头部「版本设置」按钮（admin）。打开时调用 versionSettingGet。

| 字段 | 组件 | 校验 |
|------|------|------|
| 每文件保留版本数 keepPerFile | NInputNumber（整数，1~100，默认 20） | 整数 1~100（AUTH_012 field=keepPerFile 兜底）；说明文字「每个文件最多保留最近 N 个历史版本，更旧的自动清理」 |
| 全局总容量上限 capacityMiB | NInputNumber（单位 MiB，64~10240，默认 512；步进 64；输入值×1048576 提交为 capacityBytes） | 整数 64 MiB~10 GiB（AUTH_012 field=capacityBytes 兜底）；右侧辅助文字实时换算「= {人类可读}」 |
| 当前占用（只读） | NAlert（default）：显示 response `{usedBytes, versionCount}` →「当前历史版本 {versionCount} 个，占用 {usedBytes 人类可读}」 | — |

- **容量收缩警示**：当新设置估算将导致裁剪（keepPerFile 小于当前某文件版本数无法前端精确判断，故以「新容量上限 < 当前已用字节」为触发条件）→ 表单下方出现 NAlert（warning）「新设置低于当前已用容量，保存后将立即清理最旧的历史版本直至上限内，清理后不可恢复。」；保存按钮文案变为「保存并清理」。
- 保存 → versionSettingSave `{keepPerFile, capacityBytes}` → 成功 message「版本设置已保存，已清理 {prunedCount} 个最旧版本」（prunedCount=0 时「版本设置已保存」）+ 关闭 Dialog + 若版本面板打开则重拉 versionList（retention 更新）。
- 错误：AUTH_012 → 字段下方内联错误（data.fields[].message）；FILE_013 → error 如实呈现（设置未保存）；取消 → 关闭不请求。

### 4.5 上传管线（工具栏/拖拽统一入口；api D-04/D-10 前端落法）

| 分支 | 条件 | 流程 |
|------|------|------|
| 直传 | 所有文件 ≤5MiB | entryUpload（multipart：dir + files + onConflict=ask）→ FILE_005 冲突决策 → 成功 message「已上传 N 个文件」+ 重拉 |
| 分块 | 任一文件 >5MiB | 逐文件：前端按 5MiB 切片 → chunkInit（dir/fileName/totalSize/totalChunks）→ chunk 循环（uploadId/index/chunk；顺序上传，NProgress=received/total）→ chunkComplete（合并落盘）→ 下一文件。**v1.5 断点续传**：本地（localStorage）按目录+文件名+大小+总块数记 uploadId；重选同一文件/刷新后再传时先调 chunkStatus（GET /files/upload/chunk-status）——返回匹配则沿用 uploadId、跳过 received 中已收块（message.info「继续上传「{name}」，已跳过 {count} 个已收到的块」）；返回 FILE_010（任务不存在/已过期/已合并）则清除本地记录并重新 chunkInit |
| 失败 | chunk 任一块 FILE_010/013 | 终止该文件管线 → error 如实呈现（api D-10：中断即整任务作废；**v1.5：任务在最后活动后保留 24h，期内重选同一文件可按 chunkStatus 续传（见分块行）；面板重启任务作废，返回 FILE_010 时清除本地记录重走 chunkInit**） |
| 进度 | 分块分支 | NProgress 按已完成块数推进（前端计算，非服务端推送；P2 展示数据）；直传为按钮 loading |
| 冲突 | 分块分支 | chunkInit 阶段同名预检（api 4.2.4 chunk-init 同名预检）→ FILE_005 → 4.4.8（ask 重发=重新 chunkInit 携带 overwrite？——**api chunk-init 无 onConflict 参数**，冲突决策仅直传/移动/解压/还原承载；分块分支遇 FILE_005 呈现冲突提示 + 用户改名或取消（不提供覆盖决策——诚实对齐 api 契约，不虚构参数）） |

> 4.5 冲突行修正声明：api chunk-init 同名预检返回 FILE_005 但请求体无 onConflict（api 4.2.4）——前端落法=提示「目标已存在同名文件」+ 用户修改文件名（本地重命名后重传）或取消；此为 api 契约的如实承接，PageSpec 不虚构 overwrite 通道。若后续迭代需分块覆盖决策，属 API 变更（interface_changed），经变更管理联动。

### 4.6 文件版本历史（v1.4，admin only；api 4.4 / D-22）

**定位**：在线编辑保存前的历史内容留存与恢复（⚠️A13 设计默认）。**仅保存（content-save）触发版本留存**；上传覆盖、解压覆盖、移动覆盖、回收站还原覆盖等其他覆盖写通道不留存并会清理该路径旧历史（api D-22 ①）。版本列表/预览/恢复/设置均 admin 专属（readonly 无入口，见 readonly 文档负空间）。

#### 4.6.1 版本历史面板（NDrawer，宽 720，不离开当前页）

| 区域 | 控件 / 内容 | 行为 |
|------|------------|------|
| 头部 | 标题「版本历史 · {文件名}」+「版本设置」NButton + 关闭 | 打开时 versionList `{path}`（path=目标文件真实路径）；「版本设置」→ 4.4.10 Dialog |
| 留存说明条 | NAlert（default，不可关闭） | 文案「这里显示文件保存前自动留存的历史内容。恢复某个版本前，当前内容会先保存为一个新版本（当前文件超过 1MiB 时无法恢复）。」；下方显示 retention：「每文件保留最近 {keepPerFile} 个版本 · 全局容量 {capacityBytes 人类可读} · 已用 {usedBytes} / 共 {versionCount} 个版本」 |
| 版本列表 | NDataTable（或简洁列表，条目数 ≤ keepPerFile）列：版本（`#{id}`）、大小（size 人类可读）、保存时间（createdAt 本地时区，倒序首列语义）、保存人（operatorName）、操作（「预览」「恢复」） | loading 骨架；空 → NEmpty「暂无历史版本」+ 副文案「保存文件内容时自动留存写前版本」；每行 inFlight 互斥（预览/恢复） |
| 预览 | 行操作「预览」→ versionContent `{id}` → **预览 NModal（宽 760）** | 头部元信息：版本 #id / 大小 / 时间 / 保存人；正文：`binary=false` → 只读 Monaco（readOnly，不加载编辑态、无保存按钮，language 同编辑页映射）展示 content；`binary=true` → NAlert（info）「该版本为二进制或非 UTF-8 内容，无法在线预览」（content 为空，**不提供下载/导出**，api D-22 ⑦）；loading 态；FILE_018 → warning「历史版本不存在或已被清理」+ 关闭预览并重拉 versionList；FILE_002 → error 越界提示 |
| 恢复 | 行操作「恢复」→ **恢复确认 NModal**：标题「恢复历史版本 #{id}」；正文「将把 {path} 的内容替换为版本 #{id}（保存于 {createdAt}）。当前内容会先自动保存为一个新历史版本，之后仍可恢复回来；若当前文件超过 1MiB 则无法恢复。」；若从 edit 页打开且编辑器 dirty，追加 warning「编辑器中还有未保存的更改，恢复后将丢弃并重新加载。」；按钮「取消」/「确认恢复」（danger 主按钮） | 仅「确认恢复」调用 versionRestore `{id}`；成功后见 4.6.2；取消关闭不请求 |
| 刷新 | 头部「刷新」图标按钮 | 重拉 versionList（retention 与列表同步更新） |

#### 4.6.2 恢复结果与反馈

| 场景 | 反馈 | 刷新 |
|------|------|------|
| changed=true（恢复成功） | message.success「已恢复到版本 #{restoredVersionId}，原内容已保存为版本 #{previousVersionId}」；若是从 edit 页打开：重拉 entryContent 并替换编辑器内容（dirty 置 false，savedMeta 更新） | 重拉 versionList（新版本出现且当前版本已追加）；文件列表行 mtime/size 下次刷新可见 |
| changed=false（当前内容与目标版本一致） | message.info「当前内容与该版本一致，无需恢复」；不产生新版本、不记审计 | 重拉 versionList |
| FILE_011（当前文件 >1MiB 无法先留存） | error「当前文件超过 1MiB，无法安全恢复历史版本」（data.reason 优先）；当前文件不动、不写回 | 不刷新（可关闭面板） |
| FILE_018（版本不存在/内容缺失） | warning「历史版本不存在或已被清理」 | 重拉 versionList |
| FILE_003（关联文件已被删除） | warning「文件不存在（可能已被删除或移动）」 | 关闭面板并重拉当前目录列表 |
| FILE_002（路径已不受管理） | error 越界提示（第 1 节） | 不刷新 |
| FILE_013（留存当前内容或写回失败） | error「文件系统错误：{data.reason}」；当前文件不动（api 4.4.4：留存失败中止恢复） | 不刷新 |

- **版本内容无下载/导出入口**；版本记录无状态列（无状态机，api 4.4.2）。
- 版本面板只对**常规文件**提供：行操作「版本」仅 entryType=file 显示（4.3）；symlink/目录行不显示。

### 4.7 搜索与路径跳转（v1.4，admin+readonly；api D-21）

#### 4.7.1 目录内文件搜索（entrySearch）

| 环节 | 行为 |
|------|------|
| 触发 | 搜索框输入关键词（去首尾空白后 ≥1 字符，≤128 字符；超长前端截断并在输入框下提示「关键词最长 128 个字符」，AUTH_012 field=q 兜底）→ 回车或点「搜索」；「包含子目录」勾选状态作为 recursive（默认 true） |
| 请求 | entrySearch `{path: currentPath, q, recursive}`；in-flight 防抖（按钮 loading，不重复发） |
| 进入搜索结果视图 | searchActive=true；**主表格区切换为搜索结果表**（排序区/视图切换/上传等管理控件保留但排序与视图切换禁用或隐藏——结果按 path 升序固定）；顶部信息条（NAlert info，不可关闭）：「在 {path} 中搜索「{q}」：扫描 {scannedCount} 项，命中 {total} 项（{含子目录 / 仅当前目录}）」；**truncated=true 时追加 NAlert（warning）**：「搜索结果已达上限（最多 500 条 / 最多扫描 100000 项），仅显示前 {items.length} 条；请缩小关键词或目录范围后重试。」——如实标注截断，不静默 |
| 搜索结果表列 | 名称（link + 图标；directory → 点击进入该目录并退出搜索视图重拉 entryList；file → admin 点击进入 edit 页、readonly 点击无动作；symlink → 无动作）｜所在目录（parentPath 文本 +「打开所在目录」链接 → 进入该目录并退出搜索视图，两角色可用）｜类型（dict file_type + 图标）｜大小（人类可读）｜修改时间（本地时区）；**无选择列、无操作列、无分页**（全量结果 ≤500 条一次呈现） |
| 空结果 | NEmpty「未找到匹配「{q}」的文件」+ 副文案「可尝试勾选『包含子目录』或更换关键词」+ NButton「返回当前目录」 |
| 错误 | AUTH_012 → 搜索框下方内联错误（data.fields[].message）；FILE_002 → 与列表页相同的页面级 NAlert error「该路径不受管理（越界或命中排除目录）」+「返回受管根」；FILE_003 / FILE_012（当前目录已不存在/已非目录）→ warning + 退出搜索视图并重拉 entryList |
| 退出搜索 | 「清除」按钮 /「返回当前目录」/ 面包屑导航 / 路径输入跳转成功 / 点击「刷新」/ 搜索态下任一写操作成功（重拉当前目录并退出，不保留可能陈旧的结果）；**无自动轮询、不缓存结果、不建索引**（每次搜索实时遍历，api D-21） |

- 搜索**不读取文件内容、不跟随符号链接**（符号链接仅按自身名称匹配）、跳过排除目录与 `.dougong-trash/`（api D-21）。
- readonly：搜索框与搜索结果视图完全可用（同列、同「打开所在目录」），仅 file 名称点击不进入编辑页（负空间，见 readonly 文档）。

#### 4.7.2 路径输入跳转（entryResolve）

| 环节 | 行为 |
|------|------|
| 触发 | 工具条路径输入框（placeholder「输入绝对路径后回车跳转」）输入路径 → 回车或点「跳转」；空串或非绝对路径（不以 `/` 开头）前端内联提示「请输入绝对路径（如 /www/example.com）」，不发请求 |
| 请求 | entryResolve `{path}`（**仅绝对路径、不得含 `..`/`.` 段**；R-04 强制前置，api D-21） |
| 成功：目录 | `entryType="directory"` → 退出搜索视图；currentPath = data.path；重拉 entryList（高亮清除）；输入框预填 data.path |
| 成功：文件 | `entryType="file"` → 退出搜索视图；currentPath = data.parentPath；重拉 entryList；**定位高亮该文件行**（highlightPath=data.path，滚动至可见，5 秒后或下一次操作清除）；message「已定位到文件 {data.name}」；不自动打开编辑页（编辑由用户点击文件名进入） |
| FILE_001 | 内联 NAlert（warning）「请输入绝对路径（如 /www/example.com）」；停留在当前目录，输入框保留原值供修改 |
| FILE_002 | 内联 NAlert（error）「该路径不受管理（越界或命中排除目录）」+ data.reason（不泄露是否存在）；停留在当前目录 |
| FILE_003 | 内联 NAlert（warning）「路径不存在，请检查后重试」；停留在当前目录，输入框保留原值 |
| 其他错误 | 按第 1 节统一映射（FILE_013 等如实提示） |

- 跳转不改变受管根/排除目录配置；两角色均可用（entryResolve admin+readonly）；只读用户跳转定位到的 file 行点击名称仍无动作（负空间同 4.7.1）。

### 4.8 磁盘配额页（/files/quota，config 页，v1.4；api 4.5 / D-23 / D-24）

**定位**：面板级**软配额**——只统计目录占用并在状态跃迁时记录告警，**不阻断任何文件写入**；不做文件系统级硬配额（⚠️A14 设计默认，文件系统配额二期按发行版能力评估，PRD OUT-11）。**权限**：quotaList / quotaUsage / quotaAlertList 两角色可看；quotaCreate / quotaUpdate / quotaDelete / quotaRefresh admin 专属（readonly 整列操作不渲染，见 readonly 文档）。**无监控通知联动**（告警仅在本页查看，OUT-12；无「发送通知」入口）。

#### 4.8.1 工具栏与总览

| 区 | 控件 / 内容 | 行为 |
|----|------------|------|
| 顶部说明 | NAlert（info，不可关闭） | 「面板级软配额：仅统计目录占用并在超过预警/上限时记录告警，不会阻止文件写入。后台每 5 分钟自动评估一次；新建或修改配额后请等待下一轮评估或手动刷新。」 |
| 总览条 | 文本/计数（来自 quotaList `totals`） | 「共 {count} 个配额：正常 {okCount} · 预警 {warningCount} · 超限 {exceededCount} · 不可用 {unavailableCount} · 待统计 {pendingCount}」——各计数可带状态色点 |
| 刷新 | NButton（loading 防抖） | 并行重拉 quotaList + quotaAlertList |
| 占用速查（两角色） | NInput（placeholder「输入受管目录绝对路径即时统计占用」）+ NButton「统计」 | quotaUsage `{path}`（不落库、不告警、不记审计）；成功在控件下方显示「{path}：{usedBytes 人类可读}，{fileCount} 个文件 / {dirCount} 个目录{partial ? '（部分条目无法读取）' : ''}」；错误按第 1 节映射内联（FILE_001/002/003/012）；只读用户同样可用（quotaUsage 两角色 ✓） |
| 新建配额（admin） | NButton（primary）→ 4.8.2 新建 Dialog | — |

#### 4.8.2 配额表格与新建/编辑 Dialog

**配额表格（NDataTable，无分页——全量返回，配额量级小）**：

| 列 | 类型 | 说明 |
|----|------|------|
| 目录 | text | items[].path（真实路径；超长省略 + tooltip 全文） |
| 状态 | dict(quota_status) NTag | status=null → 灰字「待统计」（不虚构枚举值）；ok=正常（success）/ warning=预警（warning）/ exceeded=超限（error）/ unavailable=不可用（default 灰）+ tooltip lastError |
| 已用 / 上限 | text + NProgress | `usedBytes 人类可读 / limitBytes 人类可读`（usedBytes=null → 「—」）；下方 NProgress 线形，percentage=usedPercent（null 不显示；>100 封顶 100 展示，文字百分比可 >100）；颜色随状态（exceeded=error / warning=warning / 其余默认） |
| 预警阈值 | text | warnPercent% |
| 已用占比 | text（右对齐） | usedPercent（保留 2 位；null → 「—」） |
| 启用 | NTag | enabled=true「启用」/ false「停用」 |
| 文件数 / 目录数 | text | fileCount / dirCount（未评估 → 「—」）；partial=true 时行尾附 warning 图标 + tooltip「部分条目无法读取：{lastError}」 |
| 最近评估 | text | lastEvaluatedAt 本地时区（null → 「未评估」）；unavailable 时副行显示原因中文映射：not_found=目录不存在 / not_directory=已不是目录 / out_of_scope=不在受管范围 / read_error=读取失败 / timeout=统计超时（未知原因原样显示） |
| 操作（admin） | action | 「编辑」→ 4.8.2 编辑态 Dialog；「刷新统计」→ quotaRefresh `{id}`（行内 loading；成功 message「统计已更新：{状态展示名}」，若 data.alertsAdded 非空追加 message.info「新增 {n} 条告警记录」+ 重拉 quotaAlertList；返回 item 直更该行）；「删除」→ NPopconfirm「确认删除该配额？其全部告警记录将一并删除。」→ quotaDelete `{id}`（成功 message「已删除配额及 {data.deletedAlerts} 条告警记录」+ 重拉 quotaList 与 quotaAlertList）；readonly 整列不渲染（行操作均 admin 专属；两角色可用的即时统计在 4.8.1「占用速查」） |

空态（count=0）：NEmpty「尚未配置磁盘配额」+（admin）NButton「新建配额」；加载中 → 表格骨架。

**新建 / 编辑配额 Dialog（NModal，5 字段内）**：

| 字段 | 新建 | 编辑 | 组件与校验 |
|------|------|------|-----------|
| 目录路径 path | NInput（placeholder「绝对路径，如 /www/example.com」）+ NButton「统计此目录」 | **只读展示不可改**（D-23：配额路径唯一，改路径请删除后重建） | 新建：非空且以 `/` 开头（前端预校验）；后端 FILE_001/002（越界）/003（不存在）/012（不是目录）/020（该目录已存在配额，data.path 内联提示「该目录已存在配额，请编辑已有配额」）；「统计此目录」→ quotaUsage `{path}` → 下方显示预览「当前占用 {usedBytes 人类可读}，{fileCount} 个文件 / {dirCount} 个目录{partial ? '（部分条目无法读取）' : ''}」，错误按第 1 节映射内联呈现（不阻塞继续填写） |
| 容量上限 limitMiB | NInputNumber（单位 MiB，1~10485760，默认 1024，步进 128；输入值×1048576 提交 limitBytes） | 预填 limitBytes/1048576 取整展示 | 整数 1 MiB~10 TiB（AUTH_012 field=limitBytes 兜底）；右侧辅助文字实时换算人类可读（如「= 1 GiB」） |
| 预警阈值 warnPercent | NInputNumber（1~99，默认 80，后缀 %） | 预填当前值 | 整数 1~99（AUTH_012 field=warnPercent 兜底）；说明「已用达到上限的该百分比时状态变为『预警』」 |
| 启用 enabled | NSwitch（默认开） | 预填当前值 | 停用后后台不评估（保留上次统计结论，api 4.5.4） |

- 表单上方 NAlert（default，不可关闭）：「面板级软配额：仅记录状态与告警，不会阻止任何文件写入。」
- 提交：新建 → quotaCreate `{path, limitBytes, warnPercent, enabled}` → 成功 message「配额已创建，后台将尽快完成首次统计」+ 关闭 + 重拉 quotaList（新行 status=null「待统计」）；编辑 → quotaUpdate `{id, limitBytes, warnPercent, enabled}`（至少一项变化，无变化则「保存」禁用）→ 成功 message「配额已更新」+ 关闭 + 重拉 quotaList。
- 错误：AUTH_012 → 字段下方内联错误（data.fields[].message）；FILE_019（编辑时配额已被删）→ warning + 关闭并重拉；FILE_020（新建重复）→ 路径字段内联提示；FILE_002/003/012 → 路径字段内联提示；FILE_013 → error 如实呈现（未保存）。
- 取消 → 关闭不请求；每次打开重置表单（编辑态按行预填）。

#### 4.8.3 告警记录区（quotaAlertList）

- 位于配额表格下方独立 Card，标题「告警记录」+ 右侧 NSelect「显示条数」（50 / 100 / 200，默认 50，对应 limit；变更即重拉）与「共 {total} 条」文本。
- 表格列：时间（createdAt 本地时区，倒序固定）｜目录（path）｜级别（dict quota_alert_level NTag：warning=预警〔warning〕/ exceeded=超限〔error〕/ recovered=已恢复〔success〕）｜已用 / 上限（usedBytes / limitBytes 人类可读）｜占比（usedPercent%）。无操作列、无分页（最多 200 条）。
- 说明条（灰字）：「仅在配额状态发生跃迁时追加记录（如正常→预警、预警→超限、超限→恢复正常，以及首次评估即超限/预警）；全局最多保留最近 200 条。手动刷新统计或后台评估产生跃迁时记录。」
- 空态：NEmpty「暂无告警记录」；加载中骨架；错误按第 1 节统一映射 + 区域级重试按钮。
- **只读（readonly）可见**：配额表格与告警记录区照常展示（状态/记录可看），工具栏「新建配额」、操作列整列不渲染（负空间）。手动刷新不记审计（统计动作，api D-25）。

## 第 4A 节 回收站列表页（/files/trash，Gate 1 W1 修复补全）

**权限**：admin 全功能（还原/清空）；readonly 子集——仅浏览列表（无清空按钮、无操作列，见 readonly 文档差异表）。数据源 trashList（GET /files/trash/list，第 2 节 Action 表）。

### 4A.1 工具栏

| 控件 | 组件 | 行为 |
|------|------|------|
| 刷新 | NButton（loading 防抖） | 重拉 trashList（刷新纪律表第 1 行「trash 页同构」） |
| 清空（admin） | NButton（danger 类型）→ **NModal 强警告确认** | 确认文案「清空回收站为**终局销毁**：全部 {total} 条条目将被永久删除，不可还原、不可恢复。确认清空？」；确认 → trashPurge（无 req，清空全部在站条目，api 4.1.4）；取消 → 关闭不请求 |
| 自动清理设置条（v1.5，两角色可见） | 文本摘要 +（admin）NSwitch「开启自动清理」+ NInputNumber「保留天数」（1~90，整数）+ NButton「保存」 | 进入页面调 trashCleanupGet → `{enabled, retainDays}`；摘要文案按开关生成（已关闭：「回收站不会自动清理」；已开启：「超过 {retainDays} 天的条目会自动清理」）；admin 修改后天数越界（<1 或 >90）本地 warning 不请求（对应 api 服务端 FILE_001 field=retainDays），合法则调 trashCleanupUpdate `{enabled, retainDays}` → 成功 message「已保存自动清理设置」+ 回填响应值；关闭时仍可保存天数；readonly 仅显示摘要与当前天数（无开关/输入/保存按钮） |

- 清空成功 → message「已清空 {data.purgedCount} 条」+ 重拉 trashList（刷新纪律表 purge 行）；空站（total=0）时清空按钮禁用（服务端幂等语义仍在——purge 空站幂等成功 purgedCount=0，api N3；前端禁用仅为避免无意义请求）。
- **两级确认口径**（R-17）：purge 为物理删除（记录不留行，销毁事实由审计 trash_purged 留痕，api I-02）→ 强警告 NModal（红字「不可还原」+ 条数明示）；对比 4.3 删除=NPopconfirm 轻确认（可逆——条目入回收站）。

### 4A.2 表格列（NDataTable）

无排序控件（deleted_at 倒序服务端固定，api D-03）；无分页（全量返回 D-03）；无选择列（还原为逐行操作、清空为全站动作，无多选场景）。

| 列 | 类型 | 宽度 | 说明 |
|----|------|------|------|
| 原路径 | text（前置文件图标，第 3 节回收站 entryType 颜色映射） | 360 fixed:left | items[].originalPath（还原目标，api 4.1.1）；**只读展示、点击无动作**——原路径当前存在与否未知，不做导航跳转（与 4.2 名称列的差异，如实承接） |
| 类型 | 局部常量 + 图标 | 100 | items[].entryType（**file/directory 两值内联域**，与 file_type 值域不同，第 3 节局部常量声明；symlink 删除归 file，api 4.1.1） |
| 大小 | text（右对齐） | 120 | items[].size 人类可读格式（删除入站时快照——目录为累计值，与 4.2 实时投影「目录恒 0」的差异，api 4.1.1） |
| 删除人 | text | 140 | items[].operatorName（D-12 操作者快照：面板用户改名/删除后仍可读） |
| 来源（v1.3） | text | 170 | items[].source / sourceRef（api 4.1.4，D-19）：source=file_manager → 灰字「文件管理」（本页删除的条目）；site_mgmt → 「站点管理」+ sourceRef 非空时追加「 · {sourceRef}」（如站点主域名）——用于还原前辨认「这是删站点时留下的目录」；未登记的编码（未来调用方）原样显示编码，不虚构名称 |
| 删除时间 | text | 180 | items[].deletedAt 本地时区（倒序首列语义） |
| 操作（admin） | action | 120 fixed:right | 见 4A.3（readonly 整列不渲染） |

- **items[].id 不渲染**——服务端 trashId 寻址键，仅供还原请求 trashRestore req `{trashId}` 使用（api 4.1.4）；前端行键可用 id，不作为可见列。
- total 展示「共 N 条」；空站 → NEmpty「回收站为空」（常态非错误）；加载中 → 表格骨架。
- 孤儿记录（trash 目录内容已被面板外干预删除）由服务端列表对账剔除（api 4.1.4「trash 实况对账」，PRD N2），前端不建模孤儿态。
- trash/list 响应无 generatedAt（api 4.1.4：data={items, total}）——**不渲染**「数据生成于…」灰字（与 files 页差异，不虚构字段）。

### 4A.3 操作列（admin；readonly 整列不渲染）

| 按钮 | 可见性条件 | 二次确认 | 调用 |
|------|-----------|---------|------|
| 还原 | 恒显（在站条目恒可还原，api I-02） | 无（冲突走 4.4.8 决策，非轻/强确认） | trashRestore `{trashId, onConflict:"ask"}` → 成功 message「已还原至 {data.originalPath}」+ 重拉 trashList 与原目录列表（刷新纪律「改变目录内容」行含 restore）；**FILE_005 → 4.4.8 冲突决策 Modal**（还原场景选项=「覆盖全部」重发 onConflict=overwrite /「取消」=放弃——**无「跳过全部」**，api D-07）；FILE_002 → error「原路径已不受管理（白名单可能已收紧）」+ 重拉（第 1 节兜底）；FILE_014 → warning「回收站条目不存在或已处理」+ 重拉（第 1 节） |

- **来源为「站点管理」的条目（v1.3）**：还原、清空与其他条目同流程、同确认口径（4A.1 / 4.4.8），不因来源不同而差异化；若网站根目录不在当前受管根内，还原同样返回 FILE_002（上方提示）——需先在「路径边界设置」（4.4.7）把受管根调整到覆盖原路径后再还原。来源列只作辨认用途，不提供按来源筛选（在站条目量级小，D-03 全量返回）。

## 第 5 节 在线编辑页（edit，code 类型页，/files/edit?path=…）

**页面类型依据**：Monaco Editor 第三方组件深度集成（分册 2.2 code 触发条件）；独立路由而非 Dialog——编辑器需要完整工作区，且运维场景常对照多个文件。

| 环节 | 行为 |
|------|------|
| 进入 | 读取 query path → entryContent（loading 态）→ 成功：Monaco 加载 content（language=扩展名映射表：.js/.ts/.go/.py/.sh/.md/.json/.yaml/.conf/.ini/.sql 等，未识别→plaintext，诚实声明局部映射）；FILE_006 → warning + router.back（二进制/超限拒绝进入，D-05）；FILE_002/003 → 错误提示 + 返回 |
| 保存 | NButton「保存」（dirty 时可用，Ctrl/Cmd+S 同义）→ entryContentSave（全量覆盖，api I-09）→ 成功 message「已保存」+ savedMeta 更新（响应 mtime/size）；**v1.4：响应 `versionRecorded=true` 时追加副提示「已留存保存前的历史版本 #{versionId}」（轻量 message/灰色提示，不阻断）；`versionRecorded=false` 时 warning「已保存；本次未能生成历史版本」（保存成功事实如实带出，api D-22 ② / I-14）**；FILE_011/013 → error，编辑器内容保留待重试（api N2：不合并不自动解决） |
| dirty 检测 | 编辑内容≠加载内容 → 路由离开/beforeunload 拦截 confirm「有未保存更改，确认离开？」（P3 前端态；无自动保存、无草稿） |
| 头部 | 文件路径只读展示 + savedMeta（大小/修改时间）+ **「版本历史」NButton（v1.4，admin；打开 4.6 版本面板，标记当前文件上下文）** +「返回列表」按钮 |
| 权限 | admin only——readonly 不进入此页（负空间：readonly 侧 file 点击无动作，第 2 节 readonly 文档） |
| 版本历史/协同 | **v1.4：版本历史经头部「版本历史」入口打开 4.6 面板；版本恢复成功（changed=true）→ 重拉 entryContent 并替换编辑器内容（若 dirty 已在恢复确认框内提示将丢弃未保存更改）；** 不提供多人协同/冲突合并界面（api D-05 最后写者胜，真实能力边界如实声明；OUT-2「无版本历史」自 v1.3 起翻转） |

## 第 6 节 详情页

**N/A——无独立详情页**：api 无 detail 类接口（v1.5 起文档口径 40 接口无单点属性查看；条目属性全量呈现于列表列 4.2，文件内容查看经编辑页第 5 节承载，历史版本与配额经 Drawer/独立 config 页承载）。分册 3.3 详情页推断不触发（无详情数据源）。确认项 6 落定：Card 划分 N/A。

## 第 7 节 路由定义与框架行为

| 路由 | 页面 | meta |
|------|------|------|
| /files | files（文件管理列表页：工具条/搜索与路径跳转/表格/图标视图/Dialog 集合/上传管线/版本历史 Drawer） | `{requiresAuth:true}` |
| /files/trash | trash（回收站列表页，第 4A 节） | `{requiresAuth:true}` |
| /files/quota | quota（磁盘配额页，config 类型，第 4.8 节；两角色可看，admin 可写） | `{requiresAuth:true}` |
| /files/edit | edit（在线编辑页，code 类型，query path 必带；v1.4 头部「版本历史」入口） | `{requiresAuth:true}` |

**路径例外登记（W-03）**：`POST /files/trash/cleanup/update` 为 v0.8.0 已发布路径，四段式，作为永久例外保留（沿 monitoring v1.5 3.1 先例；api-file-manager.md 3.1 已登记，不改名）。

**守卫**：复用全局守卫（initCheck → sessionCurrent → roles）；edit 页组件内校验 query path 存在性（缺失→返回列表）；quota 页无额外守卫（两角色可进入，写入口按角色渲染）。

**框架级边界**（复用 panel-core 框架行为，同 service-mgmt 先例）：菜单渲染/安全入口前缀透明/顶栏归 panel-core 宿主；4 个路由经模块页面挂载点接入（panel-core S-10）；菜单项由 ModuleMenuRegistry 登记、服务端按角色下发——「文件管理」菜单对 admin/readonly 均可见（readonly 可浏览），「回收站」与「磁盘配额」子项同（trash/list 与 quota/* 读接口均两角色 ✓）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api-file-manager.md 接口一一对应（S7） | ✅ **v1.5：40/40 接口全映射**（第 2 节表：v1.4 基线 36 + v1.5 补登 4：entryArchiveDownload / chunkStatus / trashCleanupGet / trashCleanupUpdate；无虚构、无遗漏） |
| 2 | 字典 Key ↔ 04-business-enum.md 定稿枚举（S8） | ✅ file_type/archive_format 引用逐字一致 + panel_role 复用 + **v1.4：quota_status / quota_alert_level 逐字一致**；trash_entry_status 声明不进 UI（I-02 服务端过滤）无虚假渲染；回收站两值类型、配额状态文案映射、阈值范围为局部常量已声明 |
| 3 | 写 Action CSRF 注入完整（**v1.5：23 POST 全 ✓**） | ✅ 第 2 节 + 全局拦截器（既有 16 + versionRestore / versionSettingSave / quotaCreate / quotaUpdate / quotaDelete / quotaRefresh + **v1.5：trashCleanupUpdate**） |
| 4 | 冲突决策 D-07 落法：FILE_005 统一 Modal、ask 零落盘、还原无 skip、分块分支无覆盖通道（如实承接 api 契约） | ✅ 第 4.4.8/4.5 节 |
| 5 | 上传管线 D-04/D-10：5MiB 阈值、三段式分块、中断作废；**v1.5：断点续传 chunkStatus（24h TTL，跳过已收块，FILE_010 清记录重来）** | ✅ 第 4.5 节 |
| 6 | 编辑页 D-05/D-16：1MiB+二进制拒绝进入、全量覆盖保存、dirty 拦截；**v1.4：版本历史入口（4.6）与保存留存反馈（versionRecorded）** | ✅ 第 5 节 + 4.6 |
| 6A（v1.4） | 保存前版本留存不阻断：content-save 成功但 versionRecorded=false → 仍提示已保存并如实告知未生成历史版本；版本恢复 changed=false 幂等、FILE_011 当前文件超限不写回、FILE_018 重拉 | ✅ 第 1 节 / 4.6.2 / 第 5 节 |
| 6B（v1.4） | 搜索与路径跳转：entrySearch 截断（truncated）如实提示不静默、不跟随符号链接/跳过 `.dougong-trash` 与排除目录为服务端行为；entryResolve 仅绝对路径、FILE_001/002/003 内联映射、文件跳转父目录+高亮；两角色可用（readonly 仅禁 file 点击编辑） | ✅ 4.1 / 4.7 |
| 6C（v1.4） | 磁盘配额：软配额不阻断写入（页面说明+无写路径耦合）；quota 页两角色可看（表 + 告警记录），admin 才有新建/编辑/删除/刷新；手动刷新不记审计；新建响应 status=null 待统计；删除级联告警提示；权限错误 AUTH_008/FILE_018~020 映射 | ✅ 4.8 + 第 1 节 |
| 7 | 刷新纪律符合 D-03：手动+操作驱动、无轮询；目录内容类操作重拉、元数据类直更（响应含新值） | ✅ 第 2 节纪律表 |
| 8 | FILE_001~015 + AUTH_001/002/003/008 错误文案与 api 3.4 一一对应；**v1.4：+FILE_018~020 与 AUTH_012 字段级映射**；**v1.5：+FILE_017 打包下载超限（data.reason 如实呈现，开流前返回）**；FILE_016 仅进程内契约返回、前端无映射（v1.3） | ✅ 第 1 节错误处理 + 4.x/第 5 节/4.6/4.8/4A.1 |
| 9 | ⚠️A12 落法：路径边界设置 Dialog（pathScopeGet/Update），readonly 无入口 | ✅ 第 4.4.7 节 + readonly 文档 |
| 10 | R-17 落法：删除=轻确认移入回收站（可逆），purge=强警告终局销毁 | ✅ 第 4.3 节（删除 NPopconfirm 轻确认）+ 第 4A.1 节（清空 NModal 强警告，两级确认口径）+ 4.4.8（还原冲突决策） |
| 11 | ADR-018：readonly 为子集视角（工具栏写按钮/行写操作/编辑页/边界设置/版本面板/配额写操作整组不渲染），**v1.5：32 个 ✗ 项**逐项负空间 | ✅ readonly v1.5 文档对应 |
| 12 | 无 📎 Scm* 组件；Naive UI+Monaco 为栈版本表选型；时间本地时区；枚举原值透传不翻译 | ✅ 头部组件体系 + 第 3/4.2 节 |
| 14（v1.2） | 递归 chmod 完整链路「触发 → 权限弹窗 → 勾选 → 强确认 Modal →『确认执行』→ entryChmod(recursive:true)」：选项仅目录渲染且默认关、确认框不带执行、取消回到权限弹窗；结果反馈覆盖全成功/部分失败汇总/FILE_011 超限零修改/FILE_013 目录自身失败；Action/接口零新增（S7 22/22 不变，api v1.1 additive 参数） | ✅ 第 2 节 / 4.4.4 |
| 15（v1.2） | 新增用户可见文案不含内部术语：「应用到目录内全部内容」「此操作会影响目录下的所有内容，且无法一键撤销。确认继续？」「目录内条目超过 50000 项，无法一次性应用，请分目录操作」 | ✅ 4.4.4 / 第 1 节 |
| 17（v1.5） | v0.8.0 已发布能力补登闭环：①目录打包下载（工具栏「打包下载」+ 目录行「打包下载」，仅 admin；FILE_017 呈现 data.reason；无半截流）；②分块续传（chunkStatus 匹配 uploadId 跳过已收块，FILE_010 清本地记录）；③回收站自动清理设置条（两角色可读、admin 可改，天数 1~90，默认关闭 7 天）；Action 40/40、CSRF 23 POST、错误码 FILE_017 映射 | ✅ 第 2/4.1/4.2/4.3/4.5/4A.1/第 1 节 |
| 16（v1.3） | 回收站「来源」列完整链路：trashList items[].source/sourceRef → 展示名映射（文件管理 / 站点管理 · 站点域名）→ 还原前可辨认；来源为局部常量非池枚举（S8 不受影响）；来源条目还原/清空同流程、不按来源筛选；进程内契约 TrashIntake（api §4.3）无前端承载——无入口、无 Action、无弹窗（S7 22/22 不变） | ✅ 第 3 节 / 4A.2 / 4A.3 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-11-12 | initial | 首次生成：3 页面（files 列表 config + trash 回收站 config + edit 在线编辑 code/Monaco）、22 Action（6 读 + 16 写，与 api 一一对应）、2 池枚举 + panel_role 复用（trash_entry_status 声明不进 UI）、8 类 Dialog（新建/重命名/移动目录选择器/权限九宫格/属主/解压/路径边界设置/冲突决策统一 Modal）、上传管线直传+分块双分支、刷新纪律（内容类重拉/元数据直更）；冲突决策（D-07）、分块 5MiB（D-04/D-10）、编辑 1MiB+二进制（D-05）、删除入站轻确认 vs 清空强警告（R-17）为本阶段核心交互定义 |
| v1.1 | 2026-11-14 | update | Gate 1 WARN 收尾（05-reports/gate1-file-manager-2026-11-12.md W1~W3，Action 集/接口契约零变更）：**W1** 补第 4A 节回收站列表页（4A.1 工具栏=刷新+清空 NModal 强警告「终局销毁不可还原」文案+空站禁用、4A.2 列定义对照 api trash/list items 六键 id/originalPath/entryType/size/operatorName/deletedAt——id 不渲染、deleted_at 倒序无排序控件、无 generatedAt 不虚构、4A.3 还原行操作触发既有 4.4.8 冲突 Modal[还原无 skip]），第 7 节路由行与第 8 节自查项 10 指向同步修正（原「第 4 节对话框」失准指向已除）；**W2** 补 4.4.9 压缩 Dialog（paths=selection 只读摘要、format=NSelect archive_format 三选一、targetName=选填 NInput 缺省 archive.{ext}、FILE_004 同名直接错误 D-13 无覆盖不触发 4.4.8），修正 4.1 工具条（原错指 4.4.4）与 Action 表 entryArchive 行（补 4.4.9 编号）两处指向；**W3** 第 3 节 archive_format 行解压指向 4.4.5→4.4.6 并补压缩 Dialog 4.4.9 指向。机械复验摘录（grep 实跑 2026-11-14，修复后行号）：`grep -n "4A"`=8 行（:231 节标题/:235 4A.1/:245 4A.2/:256/:263 4A.3/:291 路由行/:311 自查项 10）；`grep -n "第 4 节对话框"` exit=1 无残留；`grep -n "4\.4\.9"`=4 行（:45 Action 表/:70 dict 行/:100 工具条/:209 小节标题）；`grep -c "targetName"`=2（4.4.9 字段行+确认段，原 0 落点已补）；`grep -n "4\.4\.4"`仅剩 :132（4.3 权限行正确指向）+:163（4.4.4 标题自身）；`grep -n "第 4\.4\.5 节"` exit=1、`grep -n "第 4\.4\.6 节"`=1 行（:70） |
| v1.2 | 2026-11-30 | interface_changed（additive）/ rule_changed | v0.7 迭代增量（api v1.1 同步，D0 报告 B4 文件递归 chmod 选项）：①4.4.4 权限弹窗 +「应用到目录内全部内容」NCheckbox（仅目录行渲染、默认不勾选、每次打开重置）与勾选后的说明文字；②完整链路——勾选后点「保存」先弹 NModal 强确认（影响范围 + 无法一键撤销），仅「确认执行」调用 entryChmod `{path, mode, recursive:true}`，「取消」回到权限弹窗；未勾选行为与 v1.1 一致；③结果反馈——全成功/部分失败（生效/跳过/失败计数 + 页面级 NAlert 明细至多 20 条）/FILE_011 超限零修改/FILE_013 目录自身失败/FILE_001 兜底；④第 1 节错误处理 FILE_011/FILE_013 适用范围扩、第 2 节 Action 表 entryChmod 行与刷新纪律（递归 chmod 只直更当前行）同步；⑤第 8 节 +检查 14/15。**Action 22/22 不变（S7）**；字典零新增（S8）；readonly 无同步项（权限弹窗整体负空间，见 readonly v1.2） |
| v1.3 | 2026-11-30 | interface_changed（additive）/ rule_added | 新裁决登记增量（api v1.2 同步：用户选定「删除站点时勾选连网站根目录一起删，根目录移入文件管理的回收站」；本模块提供进程内契约 TrashIntake，消费方为站点管理）：①4A.2 回收站列表 +「来源」列（items[].source/sourceRef：文件管理 / 站点管理 · 站点域名，用于还原前辨认）；②4A.3 +说明——来源条目还原/清空同流程，原路径不在受管根内时同样 FILE_002 需先调整受管根；不提供按来源筛选；③第 3 节 +来源局部常量与展示名映射；第 1 节注明 FILE_016 仅进程内契约返回、前端无映射；④第 8 节 +检查 16。**Action 22/22 不变（S7）；字典零新增（S8）**；进程内契约无前端承载（无入口/Action/弹窗）；readonly 同步见 readonly v1.3（「来源」列两角色同见）；**同日收尾订正（不升版本）**：头部组件体系「无激活栈 profile」订正为 go-vue3 现状口径（沿 api-firewall.md / docker-mgmt PageSpec 先例），文档头「最后更新」补更新说明（原只有日期）；**Gate 1 订正（不升版本，2026-11-30，I-03）**：文末 FX 脚注补第 8 节编号说明（13 号未启用、实数 15 行，不重排以保持既有「+检查 14/15/16」引用稳定） |
| v1.4 | 2026-12-21 | interface_added / interface_changed / rule_added | v0.8.1 B3 文件管理增强（api-file-manager.md v1.3 同步；ADR-040 设计默认待复核 ⚠️A13~A15；D0 §1.1 第 7 项）：①**Action 22→36（+14）**——entrySearch / entryResolve；versionList / versionContent / versionRestore / versionSettingGet / versionSettingSave；quotaList / quotaUsage / quotaAlertList / quotaCreate / quotaUpdate / quotaDelete / quotaRefresh（CSRF POST 16→22）；②4.1 工具条：导航区 + 路径输入框跳转（entryResolve，原「无路径输入框」随 OUT-6 翻转修订）、+ 搜索区（搜索框 + 包含子目录 + 搜索/清除）；4.3 + 行操作「版本」（仅 file 行）；③4.4.10 版本设置 Dialog（keepPerFile 1~100 / capacityBytes 64MiB~10GiB 以 MiB 展示、容量收缩警示、prunedCount 反馈）；④**4.6 文件版本历史**（Drawer：retention 说明、版本列表、只读 Monaco 预览与 binary 提示、恢复确认与 changed=true/false 反馈、FILE_011/018/002/003/013 映射、恢复后 edit 页重载、无版本下载/导出）；⑤**4.7 搜索与路径跳转**（搜索结果视图：信息条 + truncated 截断警示、结果表列/空态/错误/退出；路径跳转：绝对路径校验、目录进入、文件定位父目录+高亮、FILE_001/002/003 内联错误；两角色可用）；⑥**4.8 磁盘配额页（/files/quota，config）**——工具栏/总览条/配额表格（状态 NTag、已用/上限 NProgress、partial、unavailable 原因、admin 操作列编辑/刷新统计/删除）、新建/编辑配额 Dialog（路径 + 统计此目录预览、MiB 容量输入、阈值、启用、FILE_020 内联）、告警记录区（50/100/200 条数选择、级别 NTag、跃迁记录说明、只读可见）；⑦第 5 节编辑页：头部「版本历史」入口、保存响应 versionRecorded 反馈（false 时 warning 但不影响已保存事实）、恢复后重载编辑器；⑧第 7 节 + 路由 /files/quota（4 路由）；第 1 节 + 错误 FILE_018~020/AUTH_012、状态管理 + quotaStore 与搜索/版本态、页面类型 config ×3 + code ×1；第 3 节 + quota_status / quota_alert_level 字典与展示名/范围常量；第 8 节 S7 36/36、CSRF 22 POST、+检查 6A/6B/6C、11 → 29 项负空间；readonly 同步见 readonly v1.4（Action 2→7、负空间 20→29）；**B5 说明**：代码 4 条未登记路由与 FILE_017 不在本轮，归 B5 |
| v1.5 | 2026-12-21 | interface_added / rule_added / content_changed | v0.8.0 已发布能力文档同步补登（数据源 api-file-manager.md v1.4；D0 §1.2 文档同步欠账；保留 v1.4 设计）：①**Action 36→40**——entryArchiveDownload（GET /files/entry/archive-download，files 工具栏「打包下载」与目录行名称旁「打包下载」，仅 admin / file.download）、chunkStatus（GET /files/upload/chunk-status，上传管线刷新后续传）、trashCleanupGet（GET /files/trash/cleanup，trash 页自动清理设置条，两角色可见）、trashCleanupUpdate（POST /files/trash/cleanup/update，admin）；CSRF POST 22→23；②4.1 + 操作区「打包下载（当前目录）」，4.2 名称列目录行 +「打包下载」轻按钮，4.3 下载行注明目录走打包下载；③4.5 分块分支 + 断点续传（本地记录 uploadId → chunkStatus 跳过已收块 → FILE_010 清记录重来；面板重启任务作废）；④4A.1 + 自动清理设置条（两角色摘要可见、admin 开关+天数 1~90+保存，关闭仍保存天数）；⑤第 1 节错误处理 + FILE_017；第 8 节检查 1/3/5/8 更新、+检查 17；⑥第 6 节接口数 36→40；**无新增设计默认** | 全文 |
| v1.4（Gate 1 订正，不升版本） | 2026-12-21 | content_changed | Gate 1 订正落实（05-reports/gate1-v081-B3-2026-12-20.md，用户裁定 2026-12-21）：①**W-07**——第 2 节 Action 表 quotaUsage 行「页面」列改为「quota 页·工具栏「占用速查」+ 新建/编辑 Dialog「统计此目录」预览（两角色）」，删除「行操作『立即统计』」（与 4.8.1 工具栏「占用速查」、4.8.2 新建/编辑 Dialog「统计此目录」正文一致）；②**I-07**——第 1 节错误处理 FILE_016 版本标注 v1.3 → v1.2（v1.2 引入）；③头部最后更新同步 |
| v1.5（Gate 1 订正，不升版本） | 2026-12-21 | content_changed（文档口径订正） | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：①**W-03**——第 7 节补路径例外登记：POST /files/trash/cleanup/update 为 v0.8.0 已发布路径（四段式），作为永久例外保留（沿 monitoring v1.5 3.1 先例；api-file-manager.md 3.1 已登记，不改名）；②**W-07**——第 8 节检查 11 由「v1.4：29 个 ✗ 项」改为「v1.5：32 个 ✗ 项」（与 readonly v1.5 一致）；③**W-10**——状态行 ⚠️A13~A15 设计默认改为「用户 2026-12-21 已确认（ADR-040）」；④头部最后更新同步 | 第 7 节 / 第 8 节 / 6.1 |

> FX 质量清单说明：FX-001~FX-141 逐条清单文件未随引擎 0.5.2 payload 发布（account-auth/panel-core/monitoring/service-mgmt 先例同口径复核），本节按分册 9 节结构逐节落实，并以第 8 节全局一致性自查替代可机械执行部分（v1.1 12 项，v1.2 起 14 项，v1.3 起 15 项，**v1.4 起 19 行〔新增 6A/6B/6C 与 §11 口径更新〕**；**编号说明〔Gate 1 I-03〕：自查项编号自 v1.2 起从 14 续编、13 号未启用——为保持既有更新记录中「+检查 14/15/16」的引用稳定不重排编号**）；全量 141 项留待 Gate 1 validation 执行。
