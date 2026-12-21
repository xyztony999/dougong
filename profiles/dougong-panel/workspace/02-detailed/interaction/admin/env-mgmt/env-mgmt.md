# PageSpec · env-mgmt · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.11 |
| 状态 | 稳定（v1.10 增量 ⚠️A25 原为设计默认、待用户复核〔v0.8.1 B4〕——用户 2026-12-21 已确认（ADR-042，原条目文字保留）；v1.9 增量 ⚠️A24 为用户 2026-12-21 已确认——ADR-038；v1.8 增量 ⚠️A23 口径已于 2026-12-09 经 Gate 1 用户逐项拍板；含用户裁决增补） |
| 最后更新 | 2026-12-21（**v1.11 B5 文档同步**：补登 v0.8.0 已发布能力——env_type 十值 +postgresql（卡片十条目）；Action 31→33（+envMajorUpgrade / envUninstallPurge）；4.2.1 头部「卸载并删除数据」入口 + 4.2.8a 卸载并删除数据强确认；4.2.7 版本页签「跨大版本升级」区块 + 4.2.7a 跨大版本升级弹窗；数据源 api v1.13）；2026-12-21（**Gate 1 订正，不升版本，B5 文档同步**：W-04 当前态「其余六环境 / 其余八环境 / env_type 九值」改七环境 / 九环境 / 十值（4.2.3 / 4.2.11 / 第 6 节 / 第 7 节）；W-05 4.2.2 入口链路删重复 2 行（共 27 行），第 8 节检查 11 改「v1.11 起 27 行（+跨大版本升级 / 卸载并删除数据）」；9 节变更记录 +Gate 1 订正行）；2026-12-21（**Gate 1 订正，不升版本**：W-08 第 8 节检查 1 改 31/31、检查 2 改 package_manager 六值、检查 5 错误码改 ENV_001~019、检查 11 入口数按 v1.10 起 25 行、4.2.2 入口主表并入 v1.10 六入口；W-05 pecl ENV_016 build_tools_missing 文案对齐（不创建任务）；设计默认确认——用户 2026-12-21 已确认（ADR-042，原条目文字保留）；9 节变更记录 +Gate 1 订正行）；2026-12-21（v1.10 v0.8.1 B4 环境管理增强增量轮（数据源升 api v1.12 / prd v1.11 FR-14 扩充·FR-16；⚠️A25 设计默认待用户复核）：①**Action 26→31**（+envPackageUpgradeCheck / envPackageTree / envPackageExport / envConfigHistoryList / envConfigHistoryContent，S7 31/31）；②「包与扩展」页签（4.2.10）扩充——「检查更新」（用户主动）、批量安装/批量升级（多选升级所选）、pecl 二级通道、依赖树弹窗、导出清单（CSV）；③「配置文件」页签新增「历史版本」抽屉（4.2.6 增补；保存后快照回看，无恢复导出）；④字典 package_manager 五→六值（+pecl）；错误处理 +ENV_016~019；⑤第 8 节 +第 16 项）；2026-12-21（**Gate 1 订正，不升版本**：W-07 4.2.3 页签总览表补「PHP 版本（v1.9）」行（六页签，与 4.2.11 / 第 6 节一致））；2026-12-21（v1.9 v0.8.1 B2 PHP 多版本并存增量轮（数据源升 api v1.11 / prd v1.10 FR-15 ⚠️A24 / FL v1.8；ADR-038 设计默认待复核→用户 2026-12-21 已确认）：php_fpm 环境设置页新增第六页签「PHP 版本」（4.2.11）——版本清单（面板轨道 ∪ 发行版自带 ∪ 实况检出的轨道外版本）、并存安装 / 升级、卸载强确认与守卫提示（ENV_015 in_use / usage_unknown / last_installed）、默认版本与在用标记；多版本（已装 ≥2）时「常用配置」「配置文件」「包与扩展」页签顶部与头部服务操作呈现版本切换器（phpVersion 寻址，缺省默认版本）；**Action 23→26**（+envPhpVersions / envPhpInstall / envPhpUninstall，S7 26/26）；字典零新增；4.2.2 入口链路 17→19（+安装 PHP 版本 / 卸载 PHP 版本）；第 1 节错误处理 +ENV_014 / ENV_015 / AUTH_012 field=phpVersion；第 8 节 +第 15 项）；2026-12-09（v1.8 v0.7.1 环境包管理增量轮（数据源升 api v1.9 D-27~D-30 / prd v1.9 FR-14 ⚠️A23）：环境设置页新增第五页签「包与扩展」（php_fpm/python/node 三类已装环境；4.2.10）——包清单（node 多管理器二级页签）、安装弹窗（包名输入+白名单校验）、升级/卸载（单包气泡确认；卸载多选批量 NModal；面板依赖包加重警示不硬阻断）、页签内任务横幅+5s 轮询、任务 Drawer 增「包任务」类型切换；Action 16→22（+envPackageList/Install/Upgrade/Uninstall/TaskList/TaskDetail）；字典 +package_manager（7 Key）；4.2.2 入口链路 10→15（+安装包/升级包/卸载单包/卸载所选/重启 PHP-FPM 使扩展生效）；**用户裁决增补（2026-12-09，不升版本）：Action 22→23（+envPackageVersions）；安装弹窗增「查看可用版本」与版本下拉（指定版本可选）；已装包行增「其他版本」；未检出的 bun/pnpm 增「安装」入口（经 npm 代装）；非 Linux 不渲染页签（profile.packageSupported）；卸载警示按 packages[].warning 是否为空分流（在用判定在服务端）；入口链路 15→17**；**代码对齐订正（不升版本，2026-12-10；Gate 2 用户确认）：manager 二级页签改 segment 型、代装「安装」入口仅在 npm 可用时出现、任务结果呈现（失败常驻 / php_fpm 成功常驻生效提示 / 其余只弹提示）、「其他版本」打开即查版本、环境任务在途时包写入口一并禁用、「刷新」同时恢复在途跟踪**。v1.7 用户裁决落实——对 v0.6.0 已发布环境设置页的设计补全〔代码阶段落〕：①保存后生效结果必须提示——`apply.outcome=failed` 时不弹成功，页签内常驻警示条 +「重启服务」入口（新增 4.2.9）；②常用配置输入框与开关对 readonly 置为 disabled、「保存配置」只提交改动过的项；③配置文件超过读取上限（1 MB）不可查看/编辑/保存；④四类中断类操作二次确认登记为补齐（v0.6.0 实况停止/重启/升级到最新为直接执行）） |
| 用户类型 | admin |
| 唯一数据源 | 02-detailed/api/api-env-mgmt.md v1.13（含 D-33~D-41 与 2026-12-09 用户裁决增补 D-31/D-32） |
| 组件体系 | Vue 3 + Naive UI（NGrid/NCard/NTag/NButton/NModal/NPopconfirm/NDrawer/NAlert/NSwitch/NSpin/NTabs/NTabPane/NInput/NSelect/NEmpty/NResult）；栈 profile 为 go-vue3〔**2026-11-30 订正**：原写「无激活栈 profile」，与 profile 已激活 go-vue3 的现状不符〕，该栈规范未定义 Scm* 组件体系，组件选型为 Naive UI |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-env-mgmt.md D-01~D-30）+ ⚠️A1~A23 + FL v1.7 + PRD FR-01~14 推导；其中 v0.6.0 补登部分按前端实况核对（views/env-mgmt/index.vue、detail.vue〔四页签实况〕、components/EnvTaskDrawer.vue），与栈规则不一致处按规则写目标态并标注；v1.7 部分为对 v0.6.0 已发布行为的设计补全（用户裁决 2026-11-30）；**v1.8 部分为 v0.7.1 包管理增量新设计（d0-clarification-v071-env-packages-2026-12-09.md v1.2 Q1~Q11 用户裁决，2026-12-09 拍板），代码阶段落** |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | env-mgmt（域前缀 /env） | api 3.1 |
| 业务类型 | master_data 子形态 + 工具动作混合（env_install_task：四态任务状态机；环境条目：实况投影；配置文件/版本/新版本结论：只读投影） | 分册 2.1 判据；api 1.4 功能类型判定 |
| 页面类型 | env-list = **hybrid**（环境卡片网格 + 任务详情 Drawer 组合）；**env-detail = hybrid**（v0.6.0 起：头部操作区 + 页签组〔服务 / 常用配置 / 配置文件 / 版本 / 包与扩展（v1.8）/ **PHP 版本（v1.9，仅 php_fpm）**〕） | 分册 2.2；设置页为多独立区块组合 |
| UI 框架 | Naive UI | 栈版本表 |
| 状态管理 | Pinia：envStore（环境投影缓存/generatedAt/通道状态/刷新、任务列表/当前任务详情、**v1.6：新版本结论表 upgradeMap**）；设置页局部状态留在页面组件（profile/页签/配置文件内容/常用项表单/版本列表；**v1.8：包页签局部状态——当前 manager/包清单/多选集/在途包任务与轮询句柄；用户裁决增补：安装弹窗的可用版本列表与所选版本**；**v1.9：PHP 版本页签局部状态——版本清单与在途任务；版本切换器所选 phpVersion 为设置页级局部状态（「常用配置」「配置文件」「包与扩展」与头部服务操作共享，缺省=默认版本，切换页签不重置）**） | 栈版本表 |
| 错误处理 | 统一拦截器按 api 3.4 code 分流：AUTH_001/002→跳登录、AUTH_003→提示刷新、AUTH_008→边界原因提示（ADR-018）；ENV_001→安装/升级/切换按钮禁用 + 通道不可用横幅（列表不报错，channel.available=false 呈现）、ENV_003→「该环境已有任务进行中」+ 查看任务引导（data.taskId）、ENV_004→「环境未安装」提示并刷新、ENV_005→任务不存在提示刷新、ENV_006→「服务操作失败」弹框 + 原因（data.reason）；**v1.6 补登：ENV_007→提示原因（data.reason，如「配置文件不存在」「未知配置文件」「该环境没有可调的常用项」）、ENV_008→提示原因（「取值不合法：X」「配置未能保存」——校验失败时文件已自动还原）、AUTH_012→字段级提示（「未知配置项」「版本号不合法」）**；**v1.7：ENV_007 另含「文件大小超过读取上限 1 MB，无法在面板中打开」（data.sizeBytes / data.limitBytes）——「配置文件」页签内警示条呈现、编辑与保存禁用（4.2.6）；AUTH_012 另含 content 超上限（「内容超过 1 MB 上限，无法保存」）；ENV_008 另含多文件写回失败（服务端已整体还原，文案说明「保存失败，已恢复为保存前的内容」）；保存成功后的生效失败不走错误码——按 `apply.outcome=failed` 渲染警示条（4.2.9）**；**v1.8（包与扩展页签，4.2.10）：ENV_003 → 「该环境已有任务进行中」按 data.taskScope 区分文案（env=「环境任务」/package=「包操作任务」）+ 查看任务引导；ENV_009 → 页签内 NAlert warning「包管理器不可用」+ data.reason（如「未检测到 bun」「该环境不提供包与扩展管理」），安装/升级/卸载入口禁用；ENV_010 → 清单加载失败 NResult error + data.reason +「重试」；ENV_011 → 「该包管理器已有任务进行中」+ 查看任务引导；ENV_012 → 「包未安装」提示并刷新清单；AUTH_012 field=packageName → 输入框下方字段级提示（「包名不合法」+ 该管理器的命名规则说明）；卸载时基础包名被服务端拒绝 → 提示「这是 PHP 运行时基础包，如需移除 PHP 请使用环境卸载」（清单内不出现基础包，正常界面不可达——API 直调兜底）**；**用户裁决增补：ENV_013 → 安装弹窗版本选择区内 NAlert warning「查不到可用版本」+ data.reason +「重试」（不影响不指定版本直接安装）；AUTH_012 field=version → 弹窗内字段级提示「版本号不合法」**；**v1.9（PHP 版本页签，4.2.11）：ENV_014 → 页签内 NAlert warning 按 data.reason 分文案（unsupported_distro=「该系统暂不支持多版本 PHP」+ 引导使用发行版自带 PHP-FPM / unsupported_version=「该版本不在面板支持范围」/ out_of_track=「该版本非面板轨道，不支持安装或升级」）；ENV_015 → 卸载强确认弹层内 NAlert error 按 data.reason 分流（in_use=列出 data.sites 站点名 +「到网站管理切换这些站点的 PHP 版本」链接 / usage_unknown=「暂时无法确认该版本是否仍被站点使用，请稍后重试或到网站管理确认」/ last_installed=「至少保留一个 PHP 版本；如需移除 PHP-FPM 请使用环境卸载」），弹层不关闭、不创建任务；AUTH_012 field=phpVersion → 字段级提示（正常界面不可达——版本切换器只列已装版本）；ENV_003 → 同 v1.8（data.taskScope）**；upgrade-check 失败静默（不显示标记，不打扰列表） | api 3.4 错误码表 + D-21~D-36 |

**7 项交互确认**（headless 推导，逐项落点）：① 模块元信息见本节；② 查询条件见 4.3（任务列表 envType/status 筛选——环境全景与设置页均无筛选参数，诚实不虚构）；③ 表格列见 4.3；④ operList 见 4.1（卡片操作区）与 4.2（设置页头部操作区）；⑤ 表单分组见 4.2 常用配置页签（行式表单）与配置文件页签（全文编辑）；⑥ 详情 Card 见 4.2 设置页各页签与 4.3 任务 Drawer；⑦ 页面类型覆盖：env-list=hybrid、env-detail=hybrid。

## 第 2 节 Action 定义（与 API 一一对应）

| Action | 方法 | 路径 | 页面 | 权限 | CSRF |
|--------|------|------|------|------|------|
| envList | GET | /env/env/list | env-list（卡片网格）；env-detail 进入时同步刷新全景 | admin+readonly | — |
| envProfile | GET | /env/env/profile | env-detail（进入页面 / 写后刷新） | admin+readonly | — |
| envConfigFile | GET | /env/env/config-file | env-detail·「配置文件」页签（v1.6 补登） | admin+readonly | — |
| envSaveConfigFile | POST | /env/env/save-config-file | env-detail·「配置文件」页签「保存文件」（v1.6 补登） | admin | ✓ |
| envSaveSettings | POST | /env/env/save-settings | env-detail·「常用配置」页签「保存配置」（v1.6 补登） | admin | ✓ |
| envVersions | GET | /env/env/versions | env-detail·「版本」页签（v1.6 补登；C5 响应含新版本结论） | admin+readonly | — |
| envUpgradeCheck | GET | /env/env/upgrade-check | env-list（卡片「有新版本可升」标记，列表返回后异步调用；v1.6 C5） | admin+readonly | — |
| envInstall | POST | /env/env/install | env-list 未装卡片「安装」；env-detail「安装」/「升级到最新」/「切换」（后两者可带 version） | admin | ✓ |
| envUninstall | POST | /env/env/uninstall | env-detail 头部「卸载」强确认 | admin | ✓ |
| envMajorUpgrade（v1.11） | POST | /env/env/major-upgrade | env-detail·「版本」页签「跨大版本升级」弹窗（仅 mysql 已装；4.2.7/4.2.7a） | admin | ✓ |
| envUninstallPurge（v1.11） | POST | /env/env/uninstall-purge | env-detail 头部「卸载并删除数据」强确认（仅 mysql 已装；4.2.8a） | admin | ✓ |
| envTaskList | GET | /env/task/list | env-list / env-detail 任务 Drawer「历史」区 | admin+readonly | — |
| envTaskDetail | GET | /env/task/detail | env-list / env-detail 任务 Drawer「详情」区 | admin+readonly | — |
| envServiceStart | POST | /env/service/start | env-detail 头部操作区 | admin | ✓ |
| envServiceStop | POST | /env/service/stop | env-detail 头部操作区 | admin | ✓ |
| envServiceRestart | POST | /env/service/restart | env-detail 头部操作区；配置生效失败警示条「重启服务」（v1.7，4.2.9） | admin | ✓ |
| envServiceEnable | POST | /env/service/enable | env-detail 头部自启开关 | admin | ✓ |
| envServiceDisable | POST | /env/service/disable | env-detail 头部自启开关 | admin | ✓ |
| envPackageList | GET | /env/package/list | env-detail·「包与扩展」页签（进入页签 / 切换 manager / 手动刷新 / 写后刷新；v1.8） | admin+readonly | — |
| envPackageInstall | POST | /env/package/install | env-detail·「包与扩展」页签「安装包」弹窗（v1.8；可带 version——指定版本安装/切换、已装包「其他版本」、bun/pnpm 代装同走，用户裁决增补） | admin | ✓ |
| envPackageVersions | GET | /env/package/versions | env-detail·「包与扩展」页签安装弹窗「查看可用版本」（用户裁决增补；v1.8） | admin+readonly | — |
| envPackageUpgrade | POST | /env/package/upgrade | env-detail·「包与扩展」页签行内「升级」（v1.8） | admin | ✓ |
| envPackageUninstall | POST | /env/package/uninstall | env-detail·「包与扩展」页签行内「卸载」与多选「卸载所选」（v1.8） | admin | ✓ |
| envPackageTaskList | GET | /env/package-task/list | 任务 Drawer「包任务」类型（v1.8） | admin+readonly | — |
| envPackageTaskDetail | GET | /env/package-task/detail | 任务 Drawer「包任务」详情区（v1.8） | admin+readonly | — |
| envPhpVersions | GET | /env/php/versions | env-detail·「PHP 版本」页签（v1.9，仅 php_fpm；进入页签 / 写后 / 任务终态后重拉） | admin+readonly | — |
| envPhpInstall | POST | /env/php/install | env-detail·「PHP 版本」页签行内「安装」/「升级」（v1.9；并存安装——不弹强确认） | admin | ✓ |
| envPhpUninstall | POST | /env/php/uninstall | env-detail·「PHP 版本」页签行内「卸载」强确认（v1.9，4.2.11） | admin | ✓ |
| envPackageUpgradeCheck | GET | /env/package/upgrade-check | env-detail·「包与扩展」页签工具栏「检查更新」（v1.10，用户主动触发） | admin+readonly | — |
| envPackageTree | GET | /env/package/tree | env-detail·「包与扩展」页签行内「依赖树」（v1.10） | admin+readonly | — |
| envPackageExport | GET | /env/package/export | env-detail·「包与扩展」页签工具栏「导出清单」（v1.10；CSV 流下载，写审计） | admin | — |
| envConfigHistoryList | GET | /env/config-history/list | env-detail·「配置文件」页签「历史版本」抽屉（v1.10） | admin+readonly | — |
| envConfigHistoryContent | GET | /env/config-history/content | env-detail·「配置历史」抽屉内容查看（v1.10） | admin+readonly | — |

> S7 一致性：**v1.11：33 Action 与 api-env-mgmt.md v1.13 的 33 接口一一对应**（无未覆盖接口、无虚构接口；v1.8 +7 包管理 Action——含用户裁决增补的 envPackageVersions；v1.9 +3：envPhpVersions / envPhpInstall / envPhpUninstall；v1.10 +5：envPackageUpgradeCheck / envPackageTree / envPackageExport / envConfigHistoryList / envConfigHistoryContent；**v1.11 +2：envMajorUpgrade / envUninstallPurge**）。CSRF Token 由全局拦截器统一注入。

**刷新纪律**（确认项 2/7 交叉）：

| Action | 策略 |
|--------|------|
| envList | 进入 env-list 拉一次；手动「刷新」；任务在途→终态跃迁时重拉（任务 Drawer 轮询驱动）；env-detail 进入时同步拉一次以刷新全景；**无自动轮询**（D-01 实时探测，手动 + 写后刷新） |
| envUpgradeCheck | envList 每次成功返回后异步调用一次（不阻塞卡片渲染）；envList 重拉时同步重拉（任务终态后标记即时更新）；**无自动轮询**；失败静默 |
| envProfile | 进入 env-detail、切回该路由、任一写操作成功后重拉；无轮询 |
| envConfigFile | 进入「配置文件」页签、切换文件时拉取；无轮询 |
| envVersions | 进入「版本」页签时拉取；发起升级/切换成功后重拉；无轮询 |
| envTaskDetail | running/pending 态 5s 轮询，终态即停（onUnmounted 清理） |
| envPackageList | 进入「包与扩展」页签拉一次；切换 manager 二级页签重拉；手动「刷新」（**代码对齐订正 2026-12-10：同时重新接管在途包任务**——轮询因请求失败自停后的恢复入口）；包任务在途→终态跃迁后重拉（页签内轮询驱动）；**无自动轮询**（实时查询 D-27，手动 + 写后刷新） |
| envPackageVersions | 用户在安装弹窗点「查看可用版本」时按需查询一次（切换包/切换 manager 后重新查询）；不预取、不轮询（联网查询——只在用户主动打开时发起，用户裁决增补） |
| envPackageTaskDetail | 页签内任务横幅与 Drawer「包任务」详情区：running/pending 态 5s 轮询，终态即停（onUnmounted 清理；与 envTaskDetail 同构） |
| envPhpVersions | 进入「PHP 版本」页签拉一次（仅 php_fpm）；安装 / 卸载发起后与任务终态跃迁后重拉（并重拉 envList——默认版本与版本集合变化）；**无自动轮询**（D-01 实时探测口径） |
| envPackageUpgradeCheck（v1.10） | **仅用户点击「检查更新」时调用一次**（不预取、不随清单加载、不轮询）；检查结果保持在页签内（切 manager/切换 PHP 版本/刷新清单时清空，需重新点击）；包任务终态后清空旧结果（需重新点击） |
| envPackageTree（v1.10） | 用户点击行内「依赖树」时按需查询一次（每次打开弹窗重查；不缓存不轮询） |
| envConfigHistoryList / envConfigHistoryContent（v1.10） | 打开「历史版本」抽屉时拉一次清单；点击某版本时拉一次内容（同一版本不重复请求）；保存成功（含 status 提示）后若抽屉打开则重拉清单 |
| 页面隐藏 / 卸载 | 无常驻定时器；任务详情轮询（环境任务与包任务）在卸载时清理；upgrade-check 为一次性请求无定时器 |

## 第 3 节 字典 Key 清单

| Key | 取值（=01-solution/04-business-enum.md 定稿） | 用途 |
|-----|--------------------------------------------|------|
| env_type | nginx / apache / docker / mysql / redis / php_fpm / mongodb / node / python / **postgresql**（**v1.11 十值**，与池/DDL CHECK/api/前端 enums 同值） | 环境卡片标识、路由参数校验与任务筛选 |
| env_task_action | install / upgrade / uninstall | 任务动作 Tag（Drawer；**v1.6：版本切换任务按实况显示为「安装」或「升级」，不新增动作值**；**v1.8：包任务复用同一取值域——Drawer「包任务」列表现「安装包/升级包/卸载包」**） |
| env_task_status | pending / running / succeeded / failed | 任务状态 Tag（colorTag）+筛选（**v1.8：包任务同取值域同配色**） |
| package_manager_family | apt / dnf / yum | 通道状态呈现 |
| **package_manager（v1.8）** | npm / bun / pnpm / pip / distro / **pecl（v1.10）** | 「包与扩展」页签 manager 二级页签与任务列表 manager 列（distro 显示名「系统包管理器」，副文案呈现实际族 apt/dnf/yum；pecl 显示名「PECL 扩展」；php_fpm 页签内两通道并列：系统包管理器 / PECL 扩展） |
| bootstrap_status | succeeded / failed / skipped（NULL=无引导步骤非枚举值，不渲染角标） | 任务引导结果角标（列表）+ 详情横幅（4.3；包任务无引导步骤，不涉及） |
| panel_role | admin / readonly | 角色判断（按钮可见性） |

> 非字典的取值集合（不入字典表）：常用项控件类型 `type ∈ {text, number, switch}` 仅决定渲染哪种控件（api 3.4 v1.6 说明，非枚举池条目）；新版本结论 `upgradeAvailable ∈ {true,false,null}` 为布尔可空字段；**（v1.8）ENV_003 的 `taskScope ∈ {"env","package"}` 为编译期判别值（决定提示文案），不入字典**；**（v1.9）PHP 版本页签零新字典 Key**：版本号串（如 `8.3`）、`installBlock` 取值（installed / out_of_track / unsupported_distro / unsupported_version）、`inUseBySites ∈ {true, false, null}` 均为编译期取值或读时推导字段，不入字典（api 3.4 v1.11 说明）。

**数据源规范偏差声明**（同 account-auth/panel-core/monitoring 先例）：不实现 `POST /{domain}/dict/batch`（分册 3.6）——枚举全部固定值，字典由前端 TS 常量提供（enums.ts 单一事实源）。此偏差为设计决策，待 Gate 1 复核。

**状态颜色方案**（分册状态颜色语义映射）：

| Key::值 | 颜色 |
|---------|------|
| env_task_status::pending | gray |
| env_task_status::running | blue（进行中，Spin 图标伴随） |
| env_task_status::succeeded | green |
| env_task_status::failed | red |
| bootstrap_status::succeeded | green（已就绪） |
| bootstrap_status::failed | orange（已安装·引导失败——区别任务 failed 红，包已装故非红） |
| bootstrap_status::skipped | gray（保守跳过） |
| 卡片版本 Tag：已安装 | green（「已安装 · 短版本号」） |
| 卡片版本 Tag：未安装 | gray |
| 卡片版本 Tag：探测不可用（通道可用但条目级真错误） | orange |
| 卡片版本 Tag：未探测（通道不可用，整列 null） | gray |
| 服务运行 / 自启开 | green |
| 服务停止 / 自启关 | gray |
| 通道 available=true | green；false=orange（变更不可用警示） |
| **有新版本可升（v1.6 C5）** | **orange（提示可行动，非告警；已是最新与无法判断不着色）** |
| PHP 版本行：已安装（默认版本） | green Tag「已安装」+ blue Tag「默认」 |
| PHP 版本行：已安装（非默认） | green Tag「已安装」 |
| PHP 版本行：未安装 | gray Tag「未安装」 |
| PHP 版本行：非面板轨道（实况检出的轨道外已装） | gray Tag「非面板轨道」（只读、仅可卸载） |
| PHP 版本行：被站点使用中（v1.9） | orange Tag「{n} 个站点在用」（inUseBySites=true）；null=gray「使用情况未知」不虚构 |
| PHP 版本任务状态（v1.9） | 复用 env_task_status 配色（pending gray / running blue / succeeded green / failed red） |

**度量单位与文本格式化**：卡片与设置页显示**短版本号**（只取开头数字段，丢弃发行版后缀：`29.1.3-0ubuntu3-24.04.2` → `29.1.3`；取不到数字段时原样显示）；完整版本号放在 title 悬浮；时间本地时区展示（接口原值 ISO-8601 UTC 不改写）。

## 第 4 节 列表页

### 4.1 环境列表页（env-list，hybrid）— 路由 /env

**权限**：admin+readonly 可见（ADR-018 全可看）；安装入口与「设置」按钮 admin 专属（readonly 可点卡片进入设置页查看）。

**页头**：通道状态条（channel.available=true → NTag green「包管理通道：{family}」；false → NTag orange「包管理器不可用（安装/卸载已禁用）」）+ generatedAt「探测于 HH:mm:ss」+「刷新」按钮（重新 envList）+「任务记录」按钮（打开任务 Drawer，4.3）。列表加载失败 → NAlert error「环境状态加载失败」+「重试」（不显示过期卡片）。

**环境卡片网格**（NGrid 响应式；**十条目 D-02（v1.11 +PostgreSQL）**；每卡片 = 左侧色条 + 环境图标 + 标题区 + 实况区 + 底部操作区；已装卡片整体可点击进入设置页，hover 高亮）：

| 区块 | 内容 | 数据源 |
|------|------|--------|
| 标题 | 环境图标 + displayName；在途任务 → NTag blue「任务进行中」 | items[].displayName / runningTaskId |
| 描述 | description（v1.1a 起仅环境本体描述，无「关联模块提示」） | items[].description |
| 版本 Tag | installed=true → green「已安装 · {短版本}」（title=完整版本）；false → gray「未安装」；null 且通道可用 → orange「探测不可用」（仅条目级真错误）；null 且通道不可用 → gray「未探测」（通道语义由页头横幅承载，角标不重复） | items[].installed / version |
| **「有新版本可升」标记（v1.6 C5）** | 紧跟版本 Tag 之后：NTag orange「有新版本可升」（title=「仓库有更新的版本 {latest}；到「设置」的「版本」栏可升级。面板不会自动升级。」）；点击卡片进入设置页；**仅 upgradeAvailable===true 时渲染**——已是最新与无法判断均不显示；数据未返回前不渲染；未安装不渲染 | envUpgradeCheck items[] 按 envType 对位（latest / upgradeAvailable） |
| 服务状态行 | installed≠false 且 unitName 非空：serviceRunning 非 null → 「运行中 / 已停止 · 自启开/关」；null → 灰字「服务状态未知」；**Node/Python（unitName 为空）不渲染此行**（运行时型无服务，⚠️A17/A18） | items[].unitName / serviceRunning / serviceEnabled |
| 底部操作区 | runningTaskId 非空 → 文字按钮「查看任务」（打开 Drawer 定位）；**admin 且通道可用**：installed=true → 「设置」（primary，进入设置页）；installed=false → 「安装」（primary，NPopconfirm，4.1.1） | items[].runningTaskId / installed |

> v1.6 补登说明：v0.6.0 起卡片不再放行内「升级 / 卸载 / 服务启停」按钮——这些操作全部移入环境设置页（4.2）；卡片只保留「设置」与「安装」两个入口 + 「查看任务」。

#### 4.1.1 「有新版本可升」标记的加载与刷新（v1.6 C5）

| 项 | 规则 |
|----|------|
| 时机 | envList 成功返回后**异步**调用 envUpgradeCheck（不阻塞卡片渲染；rpm 系检测可达数秒，标记后到属正常） |
| 对位 | 按 envType 把结论写入 envStore.upgradeMap；卡片渲染只读 upgradeMap，与 items 分离（items 结构不变） |
| 显示条件 | `upgradeAvailable === true`；`false`（已是最新）与 `null`（无法判断：未安装 / 通道不可用 / 检测失败或超时）一律不显示，不显示任何错误提示（查看类不打扰列表） |
| 刷新 | envList 每次重拉（手动刷新、任务终态跃迁）后同步重拉 envUpgradeCheck——服务端缓存在环境任务终态时已失效，重拉即得新结论 |
| 服务端缓存 | 结论缓存 10 分钟（api D-24），同一环境短时间多次进入列表不重复执行检测命令 |
| 文案 | Tag 文字「有新版本可升」；title 说明含目标版本与「面板不会自动升级」；设置页版本页签同一结论以横幅呈现（4.2.7） |

#### 4.1.2 安装确认（未装环境；NPopconfirm）

| 环节 | 内容 |
|------|------|
| 触发 | 未装卡片「安装」按钮（admin；通道不可用时禁用） |
| 弹窗 | NPopconfirm，文案「将安装 {displayName}，大约几分钟。」（v0.6.0 起直说结果；触发按钮只打开气泡，确认由气泡内「确认」触发——确认类按钮不自带执行） |
| Action | envInstall（不带 version） |
| 接口 | POST /env/env/install |
| 结果 | 成功 toast「安装任务已创建」→ 刷新全景 → 打开任务 Drawer 定位新任务（taskId）；ENV_001 → 「包管理器不可用（未检出 apt/dnf/yum）——无法安装/卸载」；ENV_003 → 「该环境已有任务进行中」+ 查看任务引导 |

### 4.2 环境设置页（env-detail，hybrid）— 路由 /env/:envType（v1.6 补登 v0.6.0）

**权限**：admin+readonly 可进入（只读角色点卡片进入）；头部操作区、保存按钮、「升级到最新」「切换」admin 专属（readonly 负空间）；**「常用配置」的输入框与开关对 readonly 置为 disabled（v1.7，不只是没有保存按钮）**。

**进入**：env-list 已装卡片点击或「设置」按钮 → 路由 `/env/{envType}` → envProfile + envList（同步刷新全景）；未装环境也可经 URL 直达（显示「未安装」与安装入口）。envType 不在 env_type 十值内 → 重定向 /env。加载失败 → NResult error「加载失败」+「重试」。

**面包屑**：「环境管理」（点击回列表）/ {displayName}。

#### 4.2.1 头部（hero）

| 区块 | 内容 | 数据源（envProfile） |
|------|------|---------------------|
| 标识 | 环境图标（大）+ displayName | item.displayName |
| 状态 chips | installed=true：短版本号 chip（title=完整版本）+ 单元非空时「运行中 / 已停止」chip（运行中绿色）+「自启开/关」chip；installed=false：「未安装」；null：「状态未知」 | item.installed / version / unitName / serviceRunning / serviceEnabled |
| 操作区（admin only） | **有服务且已装**（hasService ∧ installed）：启动 / 停止 / 重启按钮组（按钮各自 loading；在途互斥——同一时刻只允许一个服务操作在途）+「自启」NSwitch；**已装**：「卸载」（error ghost）→ 强确认（4.2.8）；**v1.11：envType=mysql 且已装时另有「卸载并删除数据」（error ghost）→ 强确认（4.2.8a）**；**未装**：「安装」（primary，NPopconfirm，文案同 4.1.2） | hasService / item.installed |

**服务操作**（4.2.2 入口链路见下表）：启动 / 停止 / 重启经 SysdGateway 等待终态（≤90s，service-mgmt D-01 同口径）；**停止与重启先经二次确认弹层（v1.7：PRD FR-06 登记为补齐，代码阶段必须落——v0.6.0 实况为点击直接执行）**；成功 toast「已执行」→ 重拉 envProfile；失败 ENV_006 → dialog.error「服务操作失败」+ data.reason（无原因时「服务端未返回原因」）。自启开关切换即调用 enable/disable（开关语义即操作语义，无需确认弹层），结果以重拉后的 serviceEnabled 为准（不做乐观更新）。

#### 4.2.2 入口完整链路（触发 → 弹窗 → Action → 接口）

| 入口 | 触发 | 弹窗 | Action | 接口 |
|------|------|------|--------|------|
| 安装（未装） | 头部「安装」 | NPopconfirm「将安装 {displayName}，大约几分钟。」 | envInstall（无 version） | POST /env/env/install |
| 升级到最新 | 版本页签「升级到最新」 | NPopconfirm「将把 {displayName} 升级到仓库最新版，大约几分钟。」（**v1.7：PRD FR-11 ⑤ 已登记为补齐，代码阶段必须落——v0.6.0 实况为点击直接执行**；栈规则 §4.2 重启类操作须确认） | envInstall（无 version） | POST /env/env/install |
| 切换版本 | 版本列表行「切换」 | NPopconfirm「将切换到 {version}，大约几分钟。」；**v1.8（W-10）：据 versions[].relation 写明新旧关系——relation=newer 追加「这一版比当前版本新」；relation=same 追加「与当前版本相同」；relation=older 追加「注意：这一版比当前版本旧」，数据库类环境（MySQL / Redis / MongoDB）额外追加「降级可能导致数据格式不兼容，请先备份」**；relation=null（rpm 系无法比较或当前版本由置顶补入）时只显示目标版本、不虚构新旧（**v1.7：PRD FR-11 ⑤ 已登记为补齐——v0.6.0 实况已有轻量确认，但未写明新旧关系，按本稿文案落**） | envInstall（version=目标版本） | POST /env/env/install |
| 卸载 | 头部「卸载」 | NModal 强确认（4.2.8） | envUninstall | POST /env/env/uninstall |
| 服务启动 | 头部「启动」 | 无（启动无破坏性） | envServiceStart | POST /env/service/start |
| 服务停止 / 重启 | 头部「停止」/「重启」 | NPopconfirm「确认停止该服务？运行中的服务将被中断。」/「确认重启该服务？服务将短暂中断。」（**v1.7：PRD FR-06 已登记为补齐，代码阶段必须落——v0.6.0 实况为点击直接执行**） | envServiceStop / envServiceRestart | POST /env/service/stop · restart |
| 开机自启 | 头部「自启」NSwitch | 无（开关即操作） | envServiceEnable / envServiceDisable | POST /env/service/enable · disable |
| 保存常用配置 | 常用配置页签「保存配置」 | 无（非破坏性；写坏有校验与还原兜底，4.2.5）；保存后的生效结果按 4.2.9 呈现 | envSaveSettings | POST /env/env/save-settings |
| 保存配置文件 | 配置文件页签「保存文件」 | 无（非破坏性；校验失败自动还原，4.2.6）；**Docker daemon.json 保存前弹强确认（W-11）：「保存后会自动重启 Docker，正在运行的容器会中断（除非已启用 live-restore）」——确认后才保存并生效**；保存后的生效结果按 4.2.9 呈现 | envSaveConfigFile | POST /env/env/save-config-file |
| 重启服务（配置生效失败后，v1.7） | 「配置已保存，但服务未能重新加载」警示条内「重启服务」（4.2.9） | NPopconfirm「确认重启 {displayName}？服务将短暂中断。」（与头部「重启」同一确认口径） | envServiceRestart | POST /env/service/restart |
| 安装包（v1.8） | 「包与扩展」页签「安装包」按钮 | NModal 安装弹窗（4.2.10：包名输入+白名单校验提示+PEP 668 注记〔pip 且受保护系统〕+指定版本〔可选，用户裁决增补〕；确认按钮在弹窗内） | envPackageInstall（version 可选） | POST /env/package/install |
| 升级包（v1.8） | 「包与扩展」页签包行「升级」 | NPopconfirm「将把 {包名} 升级到最新版本。」 | envPackageUpgrade | POST /env/package/upgrade |
| 卸载包（单包，v1.8） | 「包与扩展」页签包行「卸载」 | NPopconfirm「将卸载 {包名}。」；命中面板依赖包清单时改用 NModal（4.2.10 加重警示） | envPackageUninstall | POST /env/package/uninstall |
| 卸载所选（批量，v1.8） | 「包与扩展」页签多选后「卸载所选（N）」 | NModal 列出全部选中包名 + 命中警示（4.2.10）；确认按钮在弹窗内 | envPackageUninstall（packageNames 多项） | POST /env/package/uninstall |
| 重启 PHP-FPM 使扩展生效（v1.8） | 「包与扩展」页签 php_fpm 扩展任务终态提示条内「重启服务」 | NPopconfirm「确认重启 PHP-FPM？服务将短暂中断。」（与头部「重启」同一确认口径） | envServiceRestart（复用既有服务重启，不新增接口） | POST /env/service/restart |
| 其他版本（已装包，用户裁决增补） | 「包与扩展」页签已装包行「其他版本」 | 安装弹窗（标题「切换版本」；包名锁定为该包、不可改；必须从可用版本里选一个非当前版本才能确认；选中比当前旧的版本时弹窗内提示「注意：这一版比当前版本旧」；确认按钮在弹窗内） | envPackageInstall（version=所选版本） | POST /env/package/install |
| 安装 bun / pnpm（未检出的管理器，用户裁决增补） | 「包与扩展」页签「未检测到 bun/pnpm」旁的「安装」 | 安装弹窗（标题「安装 bun」/「安装 pnpm」；包名锁定、不可改；版本可选，不选=最新；确认按钮在弹窗内） | envPackageInstall（manager=npm） | POST /env/package/install |
| 安装 PHP 版本（v1.9） | 「PHP 版本」页签行内「安装」（或已装版本的「升级」） | **无确认弹层**（并存安装——不影响已装版本与站点）；点击即发起，行进入在途态 → 追踪任务（4.2.11） | envPhpInstall（phpVersion） | POST /env/php/install |
| 卸载 PHP 版本（v1.9） | 「PHP 版本」页签行内「卸载」 | NModal 强确认（写明版本、该版本服务状态、卸载后该版本及其扩展包将被移除且不可恢复、配置文件保留）；守卫拒绝（ENV_015）时弹层内呈现原因不关闭（4.2.11） | envPhpUninstall（phpVersion） | POST /env/php/uninstall |
| 检查更新（v1.10） | 「包与扩展」页签工具栏「检查更新」（两角色） | 无弹窗；结果就地渲染「可升级到 {latest} / 无法判断 / 已是最新」列与 checkedAt 灰字（不缓存，切换后清空） | envPackageUpgradeCheck | GET /env/package/upgrade-check |
| 跨大版本升级（v1.11） | 「版本」页签「跨大版本升级」按钮 | NModal 风险提示 + 目标版本输入（4.2.7a） | envMajorUpgrade（version） | POST /env/env/major-upgrade |
| 卸载并删除数据（v1.11） | 头部「卸载并删除数据」（仅 mysql 已装） | NModal 强确认 + 输入实例显示名（4.2.8a） | envUninstallPurge（confirmName） | POST /env/env/uninstall-purge |
| 批量安装（v1.10） | 「包与扩展」页签工具栏「批量安装」（admin） | NModal：多个包名（≤20，不指定版本；前端白名单校验）；确认后发起 | envPackageInstall（packageNames） | POST /env/package/install |
| 升级所选（v1.10） | 包表格多选后批量操作条「升级所选（N）」（admin） | NModal：列出所选包名；确认后发起 | envPackageUpgrade（packageNames） | POST /env/package/upgrade |
| 依赖树（v1.10） | 包行「依赖树」（两角色） | NModal/Drawer：NTree + truncated/note 说明 + ENV_017 重试 | envPackageTree | GET /env/package/tree |
| 导出清单（v1.10） | 「包与扩展」页签工具栏「导出清单」（admin only） | 无弹窗；触发浏览器下载 CSV（readonly 不渲染） | envPackageExport | GET /env/package/export |
| 历史版本（v1.10） | 「配置文件」页签「历史版本」按钮（两角色） | 4.2.6a NDrawer：版本列表 + 只读内容 + 与当前对比开关 | envConfigHistoryList / envConfigHistoryContent | GET /env/config-history/list · /content |

> 确认类弹层（NPopconfirm / NModal）的触发按钮只负责打开弹层，执行一律发生在弹层内的确认动作上；未匹配确认条件（如卸载未输入显示名、批量卸载未勾选任何包）时确认按钮保持禁用。

#### 4.2.3 页签总览（NTabs line）

| 页签 | 显示条件 | 默认停留 |
|------|---------|---------|
| 服务 | hasService=true | 有服务 → 默认 |
| 常用配置 | settings.length > 0 | 无服务但有常用项 → 默认 |
| 配置文件 | configFiles.length > 0 | — |
| 版本 | 恒显 | 既无服务也无常用项（Node / Python）→ 默认 |
| **包与扩展（v1.8）** | profile.packageSupported === true（Linux 且 envType ∈ {php_fpm, python, node}；其余七环境与非 Linux〔如 Windows 开发机〕不渲染本页签——用户裁决增补） | —（不抢默认；未装环境页签保留、内容区提示先安装，同「服务」页签口径） |
| **PHP 版本（v1.9）** | envType === php_fpm（仅 PHP-FPM 环境；其余九环境不渲染本页签；数据源 envPhpVersions / envPhpInstall / envPhpUninstall；见 4.2.11） | —（不抢默认；未装 PHP-FPM 时页签可见，内容区按版本清单引导安装；不参与多版本切换器） |

运行时型 Node / Python：hasService=false、configFiles=[]、settings=[]，设置页只有「版本」与「包与扩展」两个页签（如实呈现，不显示空的服务/配置页签；v1.8 修订——原「只有版本一个页签」）；非 Linux 上 packageSupported=false，回到只有「版本」一个页签（用户裁决增补）。

#### 4.2.4「服务」页签

未安装 → NAlert info「安装后可在这里启停服务。」；已安装 → 三格统计：单元（unitName，等宽字体，空显示「—」）/ 运行（运行中绿色，否则已停止）/ 开机自启（开 / 关）。数据为 envProfile 快照，无独立刷新（写后刷新由头部操作驱动）。

#### 4.2.5「常用配置」页签（行式表单；v0.6.0 补登）

| 元素 | 组件 | 说明 |
|------|------|------|
| 未安装提示 | NAlert info | 「安装后可改这些常用项。」 |
| 行 | 每项一行：左「名称 + 提示（灰字）」、右控件 | settings[]（key / label / hint / type / value） |
| 开关型（type=switch） | NSwitch | 开 = value 等于 options[0]（如 on / On）；切换时写入 options[0] 或 options[1] |
| 文本 / 数字型（type=text·number） | NInput（size=small） | placeholder = hint 或 key；数字型不做前端数值校验（取值校验在服务端白名单，api D-22）；提示文案取服务端 hint 原文（v1.7：Redis 内存上限为「如 256mb；填 0 表示不限制」，api D-22 / 4.2.1 清单表） |
| readonly 视图（v1.7） | NInput / NSwitch 一律 `disabled` | 输入框与开关置为不可编辑——不只是没有保存按钮（用户裁决 d；v0.6.0 实况为可输入、仅隐藏保存按钮，代码阶段落）；当前值与提示同等可见 |
| 「保存配置」 | NButton primary（admin only；loading 防抖） | **仅提交改动过的项**：与进入页签时的服务端值逐项比较（脏检查，v1.7 补齐——v0.6.0 实况为提交表单内全部项，未改动的空值或示例占位值会阻断保存）；无改动时按钮禁用 → envSaveSettings |

保存结果（v1.7）：`code=0` → 按响应 `apply.outcome` 分流（4.2.9）——applied → toast「已保存，服务已重新加载」；skipped → toast「已保存」+ 说明（服务未运行时「服务当前未运行，新配置将在服务下次启动时生效」）；failed → **不弹成功提示**，页签顶部渲染常驻警示条（4.2.9）；三种结果之后都重拉 envProfile（当前值以服务端回读为准）并重置脏检查基线。ENV_008 → message.error(data.reason，如「取值不合法：max_connections」；多文件写回失败时服务端已整体还原，文案说明「保存失败，已恢复为保存前的内容」)；AUTH_012 → message.error（「未知配置项」，正常 UI 不可达）；ENV_007 → message.error(data.reason，如「配置文件不存在」「文件大小超过读取上限 1 MB，无法在面板中打开」）。未改动任何项时不发起请求（不再有「未修改也可保存」）。

#### 4.2.6「配置文件」页签（全文编辑；v0.6.0 补登；v1.10 增历史版本）

| 元素 | 组件 | 说明 |
|------|------|------|
| 编辑器栏 | NSelect（文件，label 显示；默认选中首个存在的文件，否则首个）+ 路径灰字（path）+「保存文件」+「历史版本」（v1.10） | configFiles[]（id / label / path / exists；v1.7 +sizeBytes / tooLarge）；「历史版本」打开 4.2.6a 抽屉（文件不存在时禁用） |
| **历史版本抽屉（4.2.6a，v1.10，⚠️A25）** | NDrawer（宽 560px） | 标题「历史版本 · {文件 label}」；进入调 envConfigHistoryList（按当前 phpVersion）→ 列表（保存时间本地时区、操作者、来源 Tag〔配置文件保存 / 常用设置保存〕、大小；时间倒序，最多 20 条，不分页）+ 空态 NEmpty「暂无历史版本——每次在面板中保存成功后，这里会保留一份当时的文件内容」；点击任一版本行 → 右侧/下方只读内容区（NInput textarea disabled 等宽或等宽文本块，调 envConfigHistoryContent；超过 1 MB 不会出现——快照本身 ≤1 MB）；提供「与当前对比」开关（打开时按行对照当前文件内容——当前内容取 envConfigFile；仅前端对比，不另调接口；差异行着色，图例「+ 当前新增 / - 历史版本」）；抽屉底部灰字「保留最近 20 份保存后的内容。需要恢复时，可复制历史内容到编辑框后重新保存（会生成一份新的历史版本）。」；**无「恢复」「导出」「下载」按钮**（后端亦不提供） | 两角色同等可看（readonly 只读视图）；ENV_019（historyId 不存在/不匹配）→ 抽屉内 NAlert warning + 重拉清单；ENV_004（环境未装，按版本寻址）→ NAlert warning |
| 正文 | NInput type=textarea rows=22、等宽字体 | envConfigFile data.content 原文（不转义不高亮；v0.6.0 为等宽多行文本框，不是代码编辑器） |
| 切换文件 | watch fileId → 重拉 envConfigFile | 文件不存在（exists=false）→ 正文清空、路径显示候选路径、编辑框禁用、placeholder「文件不存在或尚未安装」；**文件超过读取上限（tooLarge=true，>1 MB；v1.7）→ 不请求内容，正文清空并禁用、「保存文件」禁用、编辑区顶部 NAlert warning「文件大小超过读取上限 1 MB，无法在面板中打开」+ 灰字「请在服务器上直接查看和修改」** |
| 「保存文件」 | NButton primary（admin only；文件不存在或超过读取上限时禁用；loading 防抖） | 提交当前正文全文 → envSaveConfigFile；内容字节数超过 1 MB → 不发请求并提示「内容超过 1 MB 上限，无法保存」（服务端同以 AUTH_012 field=content 兜底） |

保存结果（v1.7）：`code=0` → 按响应 `apply.outcome` 分流（4.2.9）——applied → toast「已保存，服务已重新加载」；skipped → toast「已保存」+ 说明；failed → **不弹成功提示**，页签顶部渲染常驻警示条（4.2.9）；之后重拉 envProfile。ENV_008 → message.error(data.reason——校验失败时服务端已把文件还原为保存前内容，提示文案说明「配置未能保存，已还原为保存前的内容」)；ENV_007 → message.error(data.reason，含「文件大小超过读取上限 1 MB，无法在面板中打开」)。保存后**不重拉文件内容**（以用户刚保存的正文为准，避免覆盖继续编辑）。无自动保存、无离开页签脏检查（如实登记：切换页签未保存的编辑会丢失——不在本轮修复范围，prd 未列为待对齐项）。**v1.10：保存成功（code=0）后若响应 `historyRecorded=false`，在保存结果提示（toast/警示条）下方追加一行 info「本次保存的历史快照未留存（不影响已保存的配置）」；historyRecorded=true 不额外提示（可在「历史版本」查看）。常用设置保存成功后同样留存（source=settings，与配置文件保存共用同一历史列表）。**

#### 4.2.7「版本」页签（v0.6.0 补登 + v1.6 C5）

| 元素 | 组件 | 说明 |
|------|------|------|
| 当前版本横幅 | 「当前版本」标签 + 短版本号（title=完整版本）+（admin 且已装）「升级到最新」按钮 | envVersions data.current / item.version |
| **新版本提示（v1.6 C5）** | upgradeAvailable=true → 横幅内 NTag orange「有新版本可升：{latest}」+ 灰字「检测基于本机包索引，升级会先刷新索引」；false / null → 不显示（null 时若 note 为「未安装」由「未安装」chip 承载，其余不提示） | envVersions data.latest / upgradeAvailable |
| 版本列表 | 列表（每行：版本号等宽 + 右侧状态/操作）：current=true → NTag green「当前」、行底色高亮；非当前且 admin → 「切换」按钮（NPopconfirm，4.2.2）；非当前且 readonly → 无按钮 | data.versions[]（按接口顺序呈现：apt 新→旧；rpm 系原序） |
| 新旧提示判定 | **v1.8（W-10）：据 versions[].relation 字段判定**——relation=newer →「这一版比当前版本新」；relation=same →「与当前版本相同」；relation=older →「注意：这一版比当前版本旧」+ 数据库类环境（MySQL / Redis / MongoDB）额外提示数据格式风险；relation=null（rpm 系无法比较或当前版本由置顶补入）→ 不显示新旧提示，只显示目标版本（不虚构） | 服务端计算（api D-23 v1.8），前端不自行推导版本先后 |
| 空态 / 加载 | versions=[] → NEmpty「仓库里没有读到版本，可以直接升级到最新。」；加载中 NSpin；加载失败 → 列表清空 + message.error（ENV_001 通道不可用 / ENV_007 查询失败原因） | — |

发起升级 / 切换成功 → toast「任务已创建」/「切换任务已创建」→ 打开任务 Drawer 定位新任务 → envStore.refreshAfterWrite（全景 + 任务清单）→ 重拉 envProfile 与 envVersions（任务在途期间版本仍是旧值，终态跃迁后再次刷新）。ENV_003 → 「该环境已有任务进行中」+ 查看任务引导（在途互斥）；AUTH_012 field=version → 「版本号不合法」（正常 UI 不可达）。

#### 4.2.7a 跨大版本升级（v1.11，仅 mysql 环境，admin）

| 项 | 内容 |
|----|------|
| 入口 | 「版本」页签底部区块「跨大版本升级」：标题 + 说明「同大版本请用上面的「切换」。跨到另一个大版本用这个动作。」+ NButton「跨大版本升级」——仅 `envType==='mysql' && installed===true` 且 admin 渲染（readonly 不渲染） |
| 弹窗 | NModal（480px，标题「跨大版本升级」，maskClosable=false）：NAlert warning 三行——「升级过程中数据库会重启，正在使用的连接会断开。」「不能降级。升上去之后，面板不能把它降回现在的大版本。」「面板不会自动备份。请先自行备份数据。」；NInput「目标版本，例如 8.4.3」；按钮「取消」/「确认升级」（目标版本为空禁用，请求中 loading） |
| 提交 | envMajorUpgrade `{envType, version}` → 成功 toast「跨大版本升级任务已创建」+ 关闭弹窗 + 打开任务 Drawer 定位新任务；ENV_007 → error 呈现 data.reason（降级/同大版本/版本不合法/软件源无该版本/无完全一致版本/无法解析等，均为同步拒绝不创建任务）；ENV_001/003/004 同既有映射 |
| 约束 | 请求进行中禁用重复提交；弹窗内不提供「自动备份」选项（面板不自动备份，文案如实告知） |

#### 4.2.8 卸载强确认（NModal）

| 元素 | 内容 |
|------|------|
| 标题 | 「卸载环境」 |
| 警示 | NAlert warning「卸载 {displayName} 会立即停用对应功能，配置和数据目录会保留。」（v0.6.0 起直说结果；不提供「同时删除数据目录」——purge 为二期 OUT） |
| 操作锁定 | NInput，placeholder「输入 {displayName} 确认」；输入值等于显示名时「确认卸载」才可点（高危双因子先例） |
| 按钮 | 「取消」/「确认卸载」（error；loading；mask-closable=false） |
| 链路 | 触发=头部「卸载」→ 弹窗=本 Modal → Action=envUninstall → 接口=POST /env/env/uninstall |
| 结果 | 成功 toast「卸载任务已创建」→ 关闭 Modal、清空输入 → 打开任务 Drawer 定位新任务 → 刷新全景 + envProfile；ENV_004 → 「环境未安装」并刷新 |

#### 4.2.8a 卸载并删除数据强确认（v1.11，仅 mysql 环境，admin）

| 项 | 内容 |
|----|------|
| 入口 | 头部操作区「卸载并删除数据」（error ghost）——仅 `envType==='mysql' && installed===true` 且 admin 渲染（readonly 不渲染） |
| 弹窗 | NModal（480px，标题「卸载并删除数据」，maskClosable=false）：NAlert warning「这不是普通卸载。普通卸载会留下数据和配置。这里会卸掉包装，并删除这个实例的数据目录和配置文件。删除后数据找不回来。」；NInput（placeholder「输入 {displayName} 确认」，必须与当前实例显示名完全一致——MySQL 或实况安装为 MariaDB 时的 MariaDB）；按钮「取消」/「确认删除」（error，输入不匹配时禁用，请求中 loading） |
| 提交 | envUninstallPurge `{envType, confirmName}` → 成功 toast「卸载并删除数据的任务已创建」+ 关闭弹窗 + 打开任务 Drawer 定位新任务；ENV_007 → error 呈现 data.reason（确认名不一致、配置文件缺失、datadir 缺失/不安全/不像数据目录等，均为同步拒绝且未卸载未删除）；ENV_001/003/004 同既有映射 |
| 约束 | 普通「卸载」入口保持原行为（保留数据与配置，4.2.8）；两入口并存、语义在弹窗文案中明确区分 |

#### 4.2.9 配置生效结果呈现（v1.7，用户裁决 a；「常用配置」与「配置文件」页签共用）

保存成功（`code=0`）后按响应 `apply.outcome` 分流——**保存成功与配置生效是两件事，生效失败时文件已保存且不回滚**（api D-25），界面不得把「已保存但未生效」显示成保存成功：

| apply.outcome | 呈现 | 后续 |
|--------------|------|------|
| applied | toast success（action=reload →「已保存，服务已重新加载」；action=restart →「已保存，服务已重启」）；无警示条 | 重拉 envProfile |
| skipped | toast info「已保存」+ 灰字说明（取 apply.reason：「服务当前未运行，新配置将在服务下次启动时生效」/「该环境没有需要重新加载的服务」） | 重拉 envProfile |
| failed | **不弹任何成功提示**；当前页签顶部渲染**常驻 NAlert error**：标题按 action 区分——action=reload →「配置已保存，但服务未能重新加载」；action=restart →「配置已保存，但服务未能重启」；+ 失败原因（apply.reason 纯文本原样呈现，HTML 转义，不做关键字着色）+ 按钮组「重启服务」（primary）/「稍后处理」 | 重拉 envProfile（头部状态 chip 如实反映服务当前运行/停止） |

**警示条生命周期**：组件级状态（applyAlert），切换页签不丢失、再次进入仍可见；以下任一情况清除——点击「稍后处理」、下一次保存返回任意结果、切换到其他环境、离开页面。保存前内容不提供一键还原（面板不保留历史版本，prd OUT-15）。

**入口完整链路（「重启服务」）**：

| 环节 | 内容 |
|------|------|
| 触发 | 警示条内「重启服务」按钮（只打开弹层，不自带执行） |
| 弹窗 | NPopconfirm「确认重启 {displayName}？服务将短暂中断。」——与头部「重启」同一确认口径（二次确认） |
| Action | envServiceRestart（复用既有服务重启，不新增接口） |
| 接口 | POST /env/service/restart |
| 结果 | 成功 → toast「已执行」→ 清除警示条 → 重拉 envProfile；失败 ENV_006 → dialog.error「服务操作失败」+ 原因，警示条保留 |

> 文案约束：标题与按钮为前端固定文案，不出现内部术语；失败原因取服务端 `apply.reason`（api 承诺为用户可读文案，截断 ≤512 字节）原样呈现，其中出现的路径或服务名属如实呈现。

#### 4.2.10「包与扩展」页签（v1.8，⚠️A23/D-27~D-30；php_fpm/python/node 三类环境）

**权限**：清单与任务观测两角色同等（ADR-018）；「安装包」「升级」「卸载」「卸载所选」「其他版本」「安装 bun/pnpm」admin 专属（readonly 负空间，见 readonly 文档）。

**v1.10 增量（v0.8.1 B4，⚠️A25 原设计默认待用户复核——用户 2026-12-21 已确认〔ADR-042〕）**：在既有基础上扩充——①**php_fpm 二级通道页签**：php_fpm 页签内出现二级通道切换（segment 型）「系统包管理器（{family}）」/「PECL 扩展」；非 Debian/Ubuntu 时 PECL 通道以灰字说明「该系统暂不支持 PECL 扩展通道（二期）」且不可选；python/node 仍为单通道静态标签；②**「检查更新」按钮**（工具栏，两角色可点）：点击调 envPackageUpgradeCheck，逐包在表格「版本」列后新增「最新版本/可升级」标注列（可升级 → NTag orange「可升级到 {latest}」；无法判断 → 灰色「无法判断」+ Tooltip note；已是最新 → 空白）；上方灰字「检查于 {checkedAt} · 基于本机包索引（升级会先刷新索引）」或（联网通道无此句）；不自动检查，切换通道/版本/刷新后结果清空；③**批量安装**（工具栏「批量安装」按钮，admin）：NModal 内以 NSelect multiple filterable 或逐行输入多个包名（≤20，前端即时白名单校验；不指定版本；提示「将按顺序逐个安装，任一失败时其余已成功的不会撤销」）→ 确认后调 envPackageInstall（packageNames，不带 version）；④**批量升级**（多选勾选后操作条新增「升级所选（N）」，admin）：NModal 列出所选已装包 → 确认后调 envPackageUpgrade（packageNames）；与「卸载所选」并存；v1.10 起多选不再仅用于卸载；⑤**pecl 安装**：复用「安装包」弹窗（manager=pecl 时说明行改为「经 PECL 源码编译安装到所选 PHP 版本；面板会自动准备编译依赖，完成提示重启 PHP-FPM 生效」；包名白名单为 PECL 命名规则；「查看可用版本」查 PECL 源）；pecl 任务输出含 `[pecl]` 依赖准备注记；⑥**「依赖树」**（行内文字按钮，两角色）：NModal/Drawer 以 NTree 呈现依赖树（根节点包名+版本，子节点名称+版本，超深/超节点时 NAlert info「依赖树较大，已截断显示」；note 非空时显示对应说明——bun/pecl/distro 降级说明如实呈现）；加载失败 ENV_017 → 弹窗内 NAlert error + 重试；⑦**「导出清单」**（工具栏按钮，admin only）：点击调 envPackageExport（下载 CSV，文件名由服务端 Content-Disposition 给出；成功 toast「包清单已开始下载」；失败按包清单错误码提示）；readonly 不渲染该按钮；⑧**任务列表/详情**：批量任务「包名」列显示「a、b 等 N 个」（title 全量）；pecl 任务管理器列显示「PECL 扩展」；输出尾部含 `[pkg]`/`[pecl]` 注记行。

**未安装环境**：NAlert info「安装后可在这里管理包与扩展。」（同「服务」页签口径；入口不渲染）。

| 元素 | 组件 | 说明 |
|------|------|------|
| manager 二级页签 | NTabs（segment 型，仅 node 且检出 ≥2 个管理器时渲染；**代码对齐订正 2026-12-10：原写 card 型——深色主题下选中项比未选中项更暗、看着像反的，改为应用内页内二级切换的既有形态 segment**） | managers[] 中 available=true 项逐个成页签（npm / bun / pnpm）；单管理器不渲染选择器、以静态标签呈现管理器名；不可用管理器不出现在页签、以灰字说明呈现于页签下方（「未检测到 bun」+ admin 专属「安装」按钮——面板经 npm 全局安装代装，用户裁决增补；readonly 只见说明文字；**代码对齐订正 2026-12-10：「安装」入口只在 bun/pnpm 且 npm 自身可用时出现**——npm 缺席时没有安装通道，说明文字写明下一步〔npm → 重新安装 Node 后可恢复；bun/pnpm → 需先有 npm 才能由面板安装〕）；切换页签重拉 envPackageList（manager=对应值） |
| php_fpm / python 的 manager 呈现 | 静态标签 | php_fpm →「系统包管理器（{family}）」（family 取环境列表 channel.family：apt/dnf/yum）；python →「pip」；无选择器（单通道） |
| 工具栏 | NButton + NInput | 「安装包」（primary，admin only，打开安装弹窗）+「刷新」（重拉 envPackageList）+ 包名筛选输入框（**前端本地筛选**——清单全量下发不分页，D-27；筛选仅过滤显示不请求服务端，诚实不虚构查询参数）+ generatedAt「查询于 HH:mm:ss」 |
| php -m 参考区（仅 php_fpm） | NCollapse 折叠面板 | loadedExtensions 非 null 时显示「已加载扩展（php -m）」折叠区：扩展名 chip 平铺 + 灰字说明「已加载扩展含内置组件，内置扩展不能单独卸载；安装扩展请填扩展包名（如 php-redis）」；null（php CLI 缺席）时整个折叠区不渲染、不报错 |
| 包清单 | NDataTable（多选列 admin only） | 列：勾选框（admin，批量卸载用）/ 包名（等宽字体）/ 版本 / 操作（admin：「升级」「其他版本」「卸载」文字按钮；readonly 无操作列）；**排序=接口原序**（各管理器输出序，不重排不虚构）；空清单 → NEmpty（note 非空时呈现 note 原文，如「未能解析包清单输出」——bun 文本解析失败如实，D-27③；note 为空时「没有已安装的包」） |
| 批量操作条（admin，勾选 ≥1 时浮现） | NButton + 文本 | 「卸载所选（N）」（error ghost；N>PKG_BATCH_UNINSTALL_MAX=20 时禁用并提示上限）；勾选集跨 manager 切换自动清空 |
| 在途任务横幅 | NAlert info + 详情展开 | 该环境+当前 manager 有 pending/running 包任务（进入页签时经 envPackageTaskList 按 envType+manager 查询在途项，或发起写操作返回 taskId 后）：「{动作} {包名} 进行中」+「查看输出」（展开页签内输出尾部只读块，envPackageTaskDetail 5s 轮询终态即停）；在途期间「安装包/升级/卸载」按钮全部禁用（前端防重 + 服务端 ENV_011/ENV_003 兜底；**代码对齐订正 2026-12-10：该环境有环境任务在途时同样禁用**——服务端两个方向都拒绝，提前禁用省一次必败请求）；**终态跃迁 → 重拉 envPackageList；结果呈现（代码对齐订正 2026-12-10）**：失败 → 页签内常驻 NAlert error（含 error 原文，可关闭）；php_fpm 成功 → 常驻 NAlert success 生效提示（见下行）；其余成功 → 只弹结果 toast（原写成功也转常驻结果态——每次操作后都要手动关，改为不留常驻）（不重拉 envList——环境列表的在途标记只跟环境任务，包任务不改变环境条目实况，与 4.3.3 同口径；Gate 1 订正） |
| 任务历史 | 文字链接 | 「包任务历史」→ 打开任务 Drawer 并定位「包任务」类型（4.3.3）；两角色可点（观测能力） |
| PHP 生效提示（仅 php_fpm） | NAlert success 附注 | php_fpm 扩展安装/升级/卸载任务 succeeded 后横幅转结果态时附加「如需让扩展生效，请重启 PHP-FPM 服务」+「重启服务」按钮（NPopconfirm 二次确认，复用 envServiceRestart，4.2.2）；服务未运行（头部 chips serviceRunning=false）时改为「服务当前未运行，扩展将在服务下次启动时生效」（不渲染重启按钮）；**不自动重启**（D-30） |
| 代装完成提示（用户裁决增补） | 文案 + 结果 toast | bun/pnpm 代装任务 succeeded 后，结果 toast 旁给一次性说明：「已安装 pnpm。它的全局命令目录是 {目录}，在终端里直接使用需要把该目录加入 PATH」（目录取任务输出的 [note] 注记；面板不改 shell 配置、不执行 pnpm setup）；随后重拉 envPackageList，二级页签出现新管理器 |

**安装弹窗（NModal，admin）**：

| 元素 | 内容 |
|------|------|
| 标题 | 「安装包」；从已装包行「其他版本」进入时「切换版本」；从「安装 bun/pnpm」进入时「安装 bun」/「安装 pnpm」 |
| 说明行 | 按 manager 区分：pip →「安装到系统 Python（python3 -m pip），不指定版本时装最新版」；npm/bun/pnpm →「全局安装（-g），不指定版本时装最新版」；distro →「经系统包管理器安装 PHP 扩展包，包名形如 php-redis；Ubuntu/Debian 上会连同真实扩展包（phpX.Y-redis）一起安装，清单里显示的是后者」 |
| PEP 668 注记（仅 python 且清单响应 externallyManaged=true 时） | NAlert info「该系统的 Python 受发行版保护，面板将以系统级方式安装（--break-system-packages）」（依据 GET /env/package/list 响应的 externallyManaged 字段渲染——null 或 false 不显示；如实呈现，D-29；用户确认 2026-12-09） |
| 包名输入 | NInput（placeholder 按 manager：如「如 requests」/「如 yarn」/「如 php-xdebug」）；**前端即时白名单校验**（与服务端 PACKAGE_NAME_PATTERNS 同正则——npm 系含 @scope/ 说明；不合时确认按钮禁用 + 输入框下方规则说明）；不做候选联想（无包搜索接口——搜索需联网调 registry API，OUT）；从「其他版本」或「安装 bun/pnpm」进入时包名锁定不可编辑 |
| 指定版本（可选，用户裁决增补） | 「查看可用版本」按钮 → envPackageVersions（manager + 当前包名；包名未过白名单时按钮禁用；**代码对齐订正 2026-12-10：从已装包行「其他版本」进入时打开弹窗即自动查询一次**——这个入口的意图就是选版本；「安装包」入口仍需手动点，不预取）→ NSelect 下拉列出可用版本（接口原序新→旧；每项标注「当前」「更新」「更旧」——取 versions[].relation，relation=null 只显示版本号）；选中后确认按钮文案变为「确认安装 {版本}」；查询失败 ENV_013 → 弹窗内 NAlert warning「查不到可用版本」+ data.reason +「重试」，不影响不指定版本直接安装；已装包行「其他版本」入口必须选一个非当前版本才能确认；选中比当前旧的版本时弹窗内提示「注意：这一版比当前版本旧」 |
| 按钮 | 「取消」/「确认安装」（primary，loading；触发 envPackageInstall——选了版本则带 version） |
| 结果 | 成功 toast「安装任务已创建」→ 关闭弹窗 → 页签内在途横幅接管（轮询）；ENV_011/ENV_003 → 「已有任务进行中」+ 查看任务引导；AUTH_012 field=packageName → 输入框字段级提示 |

**卸载确认（单包 NPopconfirm / 命中警示与批量 NModal）**：

| 场景 | 形态与文案 |
|------|-----------|
| 单包、未命中面板依赖清单 | NPopconfirm「将卸载 {包名}。」（确认按钮在气泡内） |
| 单包、命中面板依赖清单且面板实际在用（packages[].warning 非空，D-30——用户裁决增补：在用判定在服务端，没用到不下发警示，前端按 warning 是否为空分流） | NModal：NAlert warning 加重警示（文案取清单响应 packages[].warning——服务端编译期清单与在用判定单点维护，前端只呈现；命中示例——pm2：「PM2 由面板随 Node 安装，用于应用管理的 Node 项目托管；卸载后 Node 项目将无法启动，可在环境管理升级 Node 补装」；mongo-express：「mongo-express 是数据库工具集成部署的组件；卸载后该工具不可用，可到数据库工具页重新安装」；PHP 的 mysql 系/mbstring/zip/gd/curl 扩展（按去版本段后的扩展名匹配，rpm 系含 php-mysqlnd·php-pecl-zip）：「该扩展是数据库工具 phpMyAdmin 的运行依赖；卸载后 phpMyAdmin 将不可用」；npm：「npm 是 Node 自带的包管理器；卸载后无法再管理全局包，重新安装 Node 可恢复」；bun/pnpm 本体（经 npm 安装的包管理器）：「bun 是经 npm 安装的包管理器；卸载后用它装的全局包无法再经面板管理，重新安装可恢复」；pip/setuptools：「卸载后 Python 包管理本身将不可用」）+「取消」/「确认卸载」（error；**不硬阻断**——知情决策，无输入解锁〔区别于环境卸载：包级影响面小于环境本体〕） |
| 批量（卸载所选） | NModal：列出全部选中包名（NTag 平铺；>20 禁用入口见批量操作条）+ 命中警示（任一命中即显示对应 NAlert warning，逐包列出）+「取消」/「确认卸载（N）」；提交 packageNames 数组；**逐包串行执行、任一失败任务 failed（error 写明失败包名）、已成功卸载不回滚**——结果态横幅如实呈现（D-28） |

**升级确认**：行内「升级」→ NPopconfirm「将把 {包名} 升级到最新版本。」→ envPackageUpgrade；成功后同安装走任务横幅。升级恒到最新；要装指定版本走已装包行「其他版本」（用户裁决增补——原「不提供升级到指定版本」口径撤销）。

> 文案约束：页签内不出现内部术语（manager 显示名用「npm / bun / pnpm / pip / 系统包管理器」；错误码按第 1 节映射为用户可读文案）；面板依赖警示文案取清单响应 packages[].warning（api PANEL_DEPENDENCY_PACKAGES 服务端单点维护，前端不复制清单与匹配规则；面板是否实际在用同样在服务端判定——没用到时 warning 为空，前端不自行判断）；版本下拉里「更新/更旧」的标注取服务端 relation，前端不自行比较版本号；apt 系 PHP 清单只显示带版本段的真实扩展包（元包不单列），基础包不在清单内、卸载接口对基础包名直接拒绝（AUTH_012，提示「这是 PHP 运行时基础包，如需移除 PHP 请使用环境卸载」）。

### 4.3 任务 Drawer（env-list 与 env-detail 共用同一组件）

> **v1.8 任务类型切换**：Drawer 顶部增 NTabs（「环境任务」/「包任务」）——「环境任务」为既有 4.3.1/4.3.2（envTaskList/envTaskDetail，数据源 env_install_task）；「包任务」为 4.3.3（envPackageTaskList/envPackageTaskDetail，数据源 env_package_task）；默认停留「环境任务」（env-list 页头「任务记录」进入时）；从「包与扩展」页签「包任务历史」进入时直接定位「包任务」。两类型两角色同等可看（ADR-018）。

#### 4.3.1 历史区（筛选 + 列表）

**查询条件**（对应 api task/list query 参数）：

| 条件 | 字段 | 组件 | 查询方式 |
|------|------|------|---------|
| 环境 | envType | NSelect（env_type，含「全部」） | eq |
| 状态 | status | NSelect（env_task_status，含「全部」） | eq |

**表格列**（NDataTable）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 序号 | — | index | 60 | — |
| ID | id | link | 70 | 点击打开任务详情（4.3.2） |
| 环境 | envType | dict env_type | 110 | displayName 渲染 |
| 动作 | action | dict env_task_action | 90 | install=「安装」/upgrade=「升级」/uninstall=「卸载」 |
| 状态 | status | dict env_task_status | 110 | colorTag；failed 行附 error NTooltip |
| 引导 | bootstrapStatus | dict bootstrap_status | 90 | 非空→colorTag（succeeded=「已就绪」green/failed=「引导失败」orange/skipped=「跳过」gray）+ bootstrapNote NTooltip；NULL（无引导步骤）→「—」不渲染角标 |
| 发起者 | requestedBy | text | 100 | — |
| 发起时间 | createdAt | text | 170 | 本地时区 |
| 结束时间 | finishedAt | text | 170 | 未结束「—」 |

**刷新纪律**：进入 Drawer 拉取一次（无自动轮询，手动刷新 + 写后刷新）；在途任务存在时 Drawer 顶部 NAlert info「有任务进行中。点「详情」可看输出。」；空态 NEmpty「暂无环境变更任务」。

#### 4.3.2 详情区

**打开方式**：任务列表行 ID link / 卡片或设置页在途标记「查看任务」/ 安装·卸载·升级·切换发起成功后自动定位。

**内容**（envTaskDetail）：

| 区块 | 内容 |
|------|------|
| 概要 | envType（displayName）/action/status（colorTag）/requestedBy/createdAt/startedAt/finishedAt |
| 失败原因 | error 非空 → NAlert error（含 timeout/面板重启中断如实呈现，D-04/I-04） |
| 引导结果（bootstrapStatus 非空时渲染） | **succeeded** → NAlert success「配置就绪：已创建管理账户并注册到数据库管理，可直接治理」+「前往数据库管理」链接（/databases）；**failed** → NAlert warning「已安装·引导失败」+ bootstrapNote 原因 + 恢复指引「可重新安装/升级以重试引导（幂等）」（任务 status 仍 succeeded——包已装，引导失败独立维度，D-18/⚠️A14）；**skipped** → NAlert info「保守跳过：」+ bootstrapNote（如「实例已配置凭据」/「管理账户已存在」，不覆盖用户已有配置，⚠️A13）；NULL（无引导步骤）→ 不渲染 |
| 命令输出尾部 | outputTail 只读等宽文本块（≤200 行，D-08；含 [bootstrap] 引导步骤行、[version] 指定版本注记行〔v1.6〕、[warn] 尽力而为注记行〔PM2 / 附加包〕）；running 态伴随 Spin +「执行中」 |
| 刷新 | 手动刷新按钮；**running/pending 态自动轮询 5s**（终态即停，onUnmounted 清理——cron-backup 详情 Drawer 同构先例）；**终态跃迁触发环境全景与任务清单重拉**（v1.2：任务完成后 installed/version/service 态与在途标记落定；v1.6：全景重拉连带 envUpgradeCheck 重拉，卡片「有新版本可升」标记随之更新） |

#### 4.3.3 「包任务」类型（v1.8，envPackageTaskList / envPackageTaskDetail）

**历史区**——查询条件：环境（envType，限 php_fpm/python/node 三项+全部）/ 管理器（manager，package_manager 五值+全部）/ 状态（status，env_task_status 四值+全部）；改筛选条件后点「刷新」才重查（沿 4.3.1 环境任务的既有约定；代码对齐订正 2026-12-10 补明）。表格列（NDataTable）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 序号 | — | index | 60 | — |
| ID | id | link | 70 | 点击打开包任务详情 |
| 环境 | envType | dict env_type | 100 | displayName 渲染 |
| 管理器 | manager | dict package_manager | 100 | distro 显示「系统包管理器」 |
| 包名 | packageNames | text | 180 | 单包直显；多包「a、b 等 N 个」（title 悬浮全量）；指定版本时包名后缀「@目标版本」（version 字段，未指定不显示） |
| 动作 | action | dict env_task_action | 90 | install=「安装包」/upgrade=「升级包」/uninstall=「卸载包」（包任务语境显示名） |
| 状态 | status | dict env_task_status | 110 | colorTag 同环境任务；failed 行附 error NTooltip |
| 发起者 | requestedBy | text | 100 | — |
| 发起时间 | createdAt | text | 170 | 本地时区 |
| 结束时间 | finishedAt | text | 170 | 未结束「—」 |

（**无「引导」列**——包任务无引导步骤，bootstrapStatus 字段不存在，如实不渲染。）

**详情区**：概要（envType/manager/action/packageNames/status/requestedBy/时间三项；指定版本时含「目标版本」）+ 失败原因 NAlert error（含 timeout/面板重启中断/批量失败包名如实）+ 输出尾部只读等宽块（含 [pkg]/[note]/[upgrade]/[version] 注记行）+ 刷新纪律同 4.3.2（running/pending 5s 轮询终态即停；终态跃迁触发 envPackageList 重拉〔若停留在包页签〕与包任务清单重拉；**不触发环境全景重拉**——包任务不改变环境条目实况，诚实不虚构刷新需求）。空态 NEmpty「暂无包操作任务」。

#### 4.2.11 「PHP 版本」页签（v1.9，仅 php_fpm 环境；数据源 envPhpVersions / envPhpInstall / envPhpUninstall）

**显示条件**：envType=php_fpm（其余九环境不渲染本页签）；页签始终渲染（非 Linux / 通道不可用：清单照常呈现、已装态「探测不可用」，安装 / 卸载如实拒绝 ENV_001）。新路由无（页签内承载）。

**顶部提示**：`supported=false` → NAlert info「该系统暂不支持多版本 PHP，面板将使用发行版自带 PHP-FPM」（supportedReason=unsupported_distro）；通道不可用 → NAlert warning（ENV_001 同文案）；在途任务（任一版本 runningTaskId 非空）→ 页签内任务横幅（版本 + 动作 + 状态 +「查看任务」，5s 轮询终态即停；终态 → 重拉 envPhpVersions + envList）。

**版本清单**（NDataTable，data.versions 原序——轨道版本在前、轨道外已装版本追加末尾）：

| 列 | 内容 | 数据源 |
|----|------|--------|
| 版本 | 版本号（如 `8.3`）；非面板轨道 → 追加 gray Tag「非面板轨道」；默认版本 → 追加 blue Tag「默认」 | versions[].version / inTrack / isDefault |
| 状态 | 已装（green）/ 未安装（gray）/ 探测不可用（orange，installed=null） | versions[].installed |
| 服务 | serviceRunning / serviceEnabled → 「运行中 · 自启开/关」；未装或 null → 「—」/「未知」 | versions[].serviceRunning / serviceEnabled |
| 使用情况 | inUseBySites=true → orange Tag「{n} 个站点在用」；false → 「未被站点使用」；null → gray「使用情况未知」（不虚构） | versions[].inUseBySites |
| 操作 | 见下 | installable / installBlock / runningTaskId |

**操作列**：①未装且可安装（installable=true）→「安装」（primary；点击即 envPhpInstall，**无确认弹层**；成功 toast「已发起安装 PHP {X.Y}」→ 在途态追踪任务）；②未装不可安装 → 灰色「安装」禁用 + tooltip（installBlock：out_of_track=「非面板轨道，不支持安装」/ unsupported_distro / unsupported_version）；③已装且 inTrack →「升级」（升级到该版本最新补丁版；envPhpInstall，无确认弹层）；④已装且 inTrack=false → 无「升级」（只读，仅可卸载）；⑤已装 →「卸载」（danger；打开 4.2.11 卸载强确认 NModal）；⑥该版本有在途任务（runningTaskId 非空，或同环境任务在途 runningTaskId 归组）→ 操作列替换为「查看任务」（打开任务 Drawer 定位）；⑦全部版本共用同一 env_type 互斥（api I-01）——有任一在途环境任务时其余版本操作按钮一并禁用并提示「该环境已有任务进行中」。

**卸载强确认 NModal**：两段警示——第一段写明「将卸载 PHP {X.Y} 及其已安装的扩展包，卸载后不可恢复；该版本的配置文件（pool.d）保留在服务器上」+ 该版本服务运行态（运行中 → 额外提示「该版本上的站点服务将立即中断」）；确认按钮「卸载 PHP {X.Y}」；提交 envPhpUninstall → 成功 toast + 关闭弹层 + 在途追踪；**ENV_015 守卫拒绝** → 弹层内 NAlert error 呈现 data.reason 分支（in_use：列出 data.sites 站点名 +「到网站管理切换这些站点的 PHP 版本」链接；usage_unknown：保守拒绝说明；last_installed：「至少保留一个 PHP 版本；如需移除 PHP-FPM 请使用环境卸载」）——弹层不关闭、列表不刷新（未变更）。

**多版本时的版本切换器**（已装版本数 ≥2 且 envType=php_fpm 时呈现）：置于「常用配置」「配置文件」「包与扩展」页签顶部与头部服务操作区旁——NSelect（选项=已装版本，升序；默认版本追加「默认」标注；缺省选中=默认版本）；切换即记录为设置页级 phpVersion 并以该版本重新拉取当前页签数据（profile 的 phpVersion / configFiles 定字 / 包清单过滤）与头部服务操作对象（`php{X.Y}-fpm.service`，req phpVersion）；「版本」页签（仓库版本列表，指环境本体）与「PHP 版本」页签（本页签）不受切换器影响。已装版本数 ≤1 时不渲染切换器（既有行为不变）。非 php_fpm 环境无切换器。

**在途任务与列表**：PHP 版本任务落在 env_install_task（target_version）——任务 Drawer「环境任务」列表增「目标版本」列（targetVersion 非空时显示，环境级任务显示「—」）；详情输出尾部含 `[guard]` 注记（执行前复查未通过时）。任务终态 → 页签重拉 + envList 重拉（默认版本 / 已装版本集合 / 卡片版本 Tag 随之更新）。

## 第 5 节 表单页

无独立表单路由页——安装确认（NPopconfirm）、卸载强确认（NModal + 输入锁定）、服务操作（按钮组 + NPopconfirm / NSwitch）均为即时动作形态；**v1.6 补登**：「常用配置」为设置页内的行式表单（页签内，无独立路由、无草稿态），「配置文件」为设置页内的全文编辑（页签内）。**v1.8**：包安装弹窗为「包与扩展」页签内的 NModal 表单（单字段包名 + 可选指定版本〔用户裁决增补〕+ 前端白名单即时校验，无草稿态、提交即任务，4.2.10）；批量卸载确认 NModal 为即时动作形态。**v1.9**：PHP 版本「卸载」强确认 NModal（4.2.11）；「安装 / 升级 PHP 版本」无确认弹层（并存安装，点击即发起任务）。

## 第 6 节 详情页

**环境设置页**（路由 /env/:envType，独立详情路由页；v0.6.0 起）：结构见 4.2（头部 + 页签组；**v1.8：四→五页签**——服务 / 常用配置 / 配置文件 / 版本 / 包与扩展〔Linux 上 php_fpm·python·node 限定（packageSupported），非 Linux 不渲染——用户裁决增补，4.2.3/4.2.10〕；**v1.9：五→六页签——php_fpm 增「PHP 版本」页签（4.2.11），其余九环境仍五页签**）。任务详情仍为 Drawer 详情区（4.3.2 环境任务 / 4.3.3 包任务），不是独立路由页。

## 第 7 节 路由定义

| 路由 | 页面 | meta |
|------|------|------|
| /env | env-list | `{requiresAuth:true, title:'环境管理'}`（readonly 只读视图） |
| /env/:envType | env-detail | `{requiresAuth:true}`；参数 envType ∈ env_type 十值，非法值重定向 /env（v1.6 补登） |

**守卫顺序**（与全局框架一致）：sessionCurrent 探测 → roles 校验（两角色均可达；unauthorized → 403 页）。

**侧边菜单（本模块贡献）**：环境管理（/env，Order 位于容器管理之后——构建期登记 D-P18/api-panel-core v2.2）；两角色同项。环境设置页不单列菜单（经列表卡片进入）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api-env-mgmt.md 接口一一对应（S7） | ✅ **v1.11：33/33 全映射，无虚构**（v1.11 +2：envMajorUpgrade / envUninstallPurge，数据源 api v1.13；v1.6 +6：profile / config-file / save-config-file / save-settings / versions / upgrade-check；v1.3 引导为 worker 机制 + OHS，无新 HTTP Action；**v1.8 +7：package/list·versions·install·upgrade·uninstall·package-task/list·detail**；**v1.9 +3：php/versions·install·uninstall**；**v1.10 +5：package/upgrade-check·tree·export、config-history/list·content**） |
| 2 | 字典 Key ↔ 04-business-enum.md 定稿枚举一一对应（S8） | ✅ 7/7（**v1.11：env_type 十值 +postgresql**/env_task_action/env_task_status/package_manager_family/bootstrap_status/panel_role/**package_manager 六值〔v1.8 五值；v1.10 +pecl〕**，取值逐字对齐定稿；**v1.9 零新增**、**v1.10 package_manager 扩为六值 +pecl**——PHP 版本串、installBlock 与更新检测三态/依赖树节点为编译期取值不入字典）；常用项控件类型、upgradeAvailable、taskScope 与 PHP 版本页签取值集合为非字典取值集合，已在第 3 节声明不入字典 |
| 3 | 所有 POST Action 均携带 X-CSRF-Token（拦截器统一注入） | ✅ 第 2 节（**v1.11：16 个 POST**；v1.8 +package/install·upgrade·uninstall；v1.9 +php/install·uninstall；**v1.11 +env/major-upgrade·env/uninstall-purge**） |
| 4 | ADR-018 边界：readonly 操作区/安装/卸载/服务操作/保存按钮/升级与切换不渲染 + 后端 AUTH_008 双保险；readonly 可进入设置页查看（**v1.11：跨大版本升级与卸载并删除数据入口 admin 专属，readonly 不渲染**）；（**v1.8：包清单两角色可看，包安装/升级/卸载入口 readonly 不渲染**；**v1.9：PHP 版本清单两角色可看，安装 / 卸载入口 readonly 不渲染**） | ✅ 4.1 / 4.2 / 4.2.10 / 4.2.11（详见 readonly 文档） |
| 5 | 错误文案与 api 3.4 错误码一一对应（ENV_001~019 / AUTH 族；**v1.11：major-upgrade / uninstall-purge 的同步拒绝统一复用 ENV_007 data.reason（不新增错误码）**；v1.8 +ENV_009~013 与 ENV_003 taskScope 分流；**v1.9 +ENV_014 / ENV_015 三分支与 AUTH_012 field=phpVersion**；**v1.10 +ENV_016~019 与 AUTH_012 field=packageNames/packageName/version/historyId/phpVersion**） | ✅ 第 1 节错误处理 |
| 6 | 查询条件仅含 API 真实参数（任务列表 envType/status；**包任务列表 envType/manager/status，v1.8**；环境全景、设置页、版本、新版本检测均无筛选；**包清单接口无筛选参数——页签内包名筛选为前端本地过滤，如实标注，v1.8**）——不虚构 | ✅ 4.3.1 / 4.3.3 / 4.2.10 |
| 7 | 字典数据源偏差（无 dict/batch，前端常量）已声明 | ✅ 第 3 节 |
| 8 | 实况如实呈现：三态区分（通道级不可用=页头横幅 + 整列 null；条目级真错误=「探测不可用」角标；未装=「未安装」）≠ 混同；面板重启中断任务如实展示；**新版本结论 null 不显示标记、不冒充「已是最新」（v1.6）** | ✅ 4.1 / 4.3.2 / 4.1.1 |
| 9 | ⚠️A6 卸载强确认 + 输入显示名解锁；⚠️A5 安装后不强制启动（无「安装并启动」选项） | ✅ 4.2.8 / 4.1.2 |
| 10 | 时间展示本地时区、提交 ISO UTC；generatedAt 投影时刻呈现（D-01） | ✅ 4.1 |
| 11 | **v1.6 入口链路完整（触发→弹窗→Action→接口）且确认类按钮不自带执行** | ✅ 4.2.2 入口链路表（v1.8 起 17 行：既有 10 行〔含 v1.7 配置生效失败后的「重启服务」〕+ 包管理 7 行〔安装包/升级包/卸载单包/卸载所选/重启 PHP-FPM 使扩展生效/其他版本/安装 bun·pnpm〕；**v1.9 起 19 行：+安装 PHP 版本〔无弹层〕/ 卸载 PHP 版本〔NModal 强确认〕**；**v1.10 起 25 行：+检查更新〔无弹层〕/ 批量安装〔NModal〕/ 升级所选〔NModal〕/ 依赖树〔NModal/Drawer 只读〕/ 导出清单〔下载，admin only〕/ 历史版本〔4.2.6a NDrawer 只读〕**；**v1.11 起 27 行（+跨大版本升级 / 卸载并删除数据）**） |
| 12 | **v1.6 新版本提示只提示不升级**：卡片标记与版本页签横幅均无自动升级动作；升级 / 切换均为 admin 主动点击并经二次确认 | ✅ 4.1.1 / 4.2.7 |
| 13 | **v1.7 配置生效结果必须提示**：`apply.outcome=failed` 时不弹成功、渲染常驻警示条与「重启服务」入口（经二次确认）；服务未运行时保存不启动服务只提示；常用配置输入框与开关对 readonly disabled、「保存配置」只提交改动项；超过读取上限的文件不可查看/编辑/保存；停止 / 重启 / 升级到最新 / 切换版本二次确认已登记为补齐（PRD FR-06 / FR-11），代码阶段落 | ✅ 4.2.2 / 4.2.5 / 4.2.6 / 4.2.9 + readonly 文档 |
| 14 | **v1.8 包与扩展页签如实呈现**：manager 二级页签只渲染检出项（未检出的 bun/pnpm 以灰字说明并给「安装」入口——面板经 npm 代装，用户裁决增补）；包名前端白名单与服务端 PACKAGE_NAME_PATTERNS 同源同值（双重校验）；批量卸载 ≤20、勾选集跨 manager 切换清空；面板依赖包加重警示文案取清单响应 packages[].warning（服务端单点维护——含面板是否实际在用的判定，前端不复制）、**不硬阻断**（知情决策；没用到不下发警示）；apt 系 PHP 清单只显示带版本段的真实扩展包、基础包不在清单内且卸载接口直接拒绝；PHP 扩展任务终态后提示重启生效、**不自动重启**；bun 清单解析失败呈现 note 原文（空清单不虚构包）；包任务 Drawer 无「引导」列（包任务无引导步骤，如实不渲染）；包任务终态不触发环境全景重拉（包任务不改变环境条目实况）；**指定版本（用户裁决增补）：安装弹窗可选版本、已装包行「其他版本」、版本下拉的新旧标注取服务端 relation；非 Linux 上 packageSupported=false 不渲染页签** | ✅ 4.2.2 / 4.2.3 / 4.2.10 / 4.3.3 |

| 15 | **v1.9 PHP 版本页签如实呈现（ADR-038 待复核）**：版本清单零台账投影（面板轨道 ∪ 发行版自带 ∪ 实况检出的轨道外版本，轨道外只读仅可卸载）；supported=false 时如实标注「该系统暂不支持多版本 PHP」；inUseBySites=null 显示「使用情况未知」不虚构；安装无确认弹层（并存安装）、卸载 NModal 强确认且 ENV_015 三分支弹层内呈现不关闭；多版本切换器只在已装 ≥2 时渲染、「版本 / PHP 版本」两页签不受切换器影响；在途互斥（env_type 粒度）时其余版本操作禁用；任务终态重拉 envPhpVersions + envList | ✅ 4.2.11 / 4.2.2 |
| 16 | **v1.10 包管理增强与配置历史如实呈现（⚠️A25 待复核）**：「检查更新」仅用户点击时调用（不预取/不随清单联网），结果不缓存、切换后清空；distro 标明「基于本机包索引」、无法判断不冒充已是最新；批量安装/升级 ≤20 前端校验 + 服务端兜底（批量不带 version）；pecl 通道仅 php_fpm 且 Debian/Ubuntu 显示，RHEL 系说明二期；依赖树 truncated/note 如实降级（bun/pecl 不虚构完整树）；导出清单 admin 专属（CSV 流下载，readonly 按钮不渲染）；配置历史抽屉只读回看（无恢复/导出按钮）、快照 ≤1 MB、保存响应 historyRecorded=false 如实提示；ENV_016~019 按码映射呈现 | ✅ 4.2.2 / 4.2.6 / 4.2.10 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.11 | 2026-12-21 | action_added / content_changed | v0.8.0 已发布能力文档同步补登（数据源 api-env-mgmt.md v1.13 D-41；保留 v1.10 设计）：①字典 env_type 九→十值（+postgresql），环境卡片十条目；②**Action 31→33**（+envMajorUpgrade / envUninstallPurge；CSRF POST 14→16）；③4.2.1 头部操作区 +「卸载并删除数据」（仅 mysql 已装），4.2.2 入口表 +2 行；④4.2.7a 跨大版本升级弹窗（三行风险提示 + 目标版本输入）与 4.2.8a 卸载并删除数据强确认（输入实例显示名）；⑤第 8 节检查 1/2/3/4/5 更新；**错类校验统一 ENV_007 data.reason（不新增错误码）** |
| v1.11（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | content_changed | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：①**W-04**——当前态「其余六环境 / 其余八环境 / env_type 九值」改「其余七环境 / 其余九环境 / env_type 十值」（4.2.3 页签总览、4.2.11 显示条件、第 6 节、第 7 节路由参数）；②**W-05**——4.2.2 入口链路表删除与 v1.11 参数行重复的 2 行（保留带参数说明的「跨大版本升级」「卸载并删除数据」行），数据行实为 27 行；第 8 节检查 11 补「v1.11 起 27 行（+跨大版本升级 / 卸载并删除数据）」；③头部最后更新同步；Action / 字段 / 路由零变更 | 4.2.2 / 4.2.3 / 4.2.11 / 第 6 节 / 第 7 节 / 第 8 节 / 9 节 |
| v1.10（Gate 1 订正，不升版本） | 2026-12-21 | content_changed | Gate 1 订正落实（05-reports/gate1-v081-B4-2026-12-20.md，用户裁定 2026-12-21）：**W-08**——第 8 节检查 1 改 31/31（+v1.10 +5）、检查 2 改 package_manager 六值、检查 5 错误码改 ENV_001~019、检查 11 入口数改 v1.10 起 25 行、4.2.2 入口主表并入 v1.10 六入口（检查更新 / 批量安装 / 升级所选 / 依赖树 / 导出清单 / 历史版本）；**W-05**——ENV_016 build_tools_missing 按创建前同步拒绝（不创建任务）口径对齐；**设计默认确认**——状态行 / 最后更新 / 增量节注 / 变更记录同步为「用户 2026-12-21 已确认」（ADR-042）；Action / 字段零变更 |
| v1.10 | 2026-12-21 | action_added + content_changed | v0.8.1 B4 环境管理增强增量轮（数据源升 api v1.12 / prd v1.11 FR-14 扩充·FR-16 / ⚠️A25 原设计默认待用户复核——用户 2026-12-21 已确认〔ADR-042，原条目文字保留〕 / FL v1.9）：①**Action 26→31**（+envPackageUpgradeCheck / envPackageTree / envPackageExport / envConfigHistoryList / envConfigHistoryContent；S7 31/31）；②4.2.10「包与扩展」页签 v1.10 段（php_fpm 二级通道页签、检查更新与可升级标注、批量安装、升级所选、依赖树、导出清单、pecl 安装说明与 [pecl] 注记、批量任务包名列）；③4.2.6「配置文件」页签增「历史版本」入口与 4.2.6a 历史版本抽屉（只读回看、与当前对比、无恢复导出）、保存响应 historyRecorded=false 提示；④第 2 节 Action 表 +5 与刷新纪律 +3 行；第 3 节 package_manager 五→六值（+pecl）；第 8 节检查 1 修订 +第 16 项；错误处理新增 ENV_016~019（见增量节）。**路由不变**；readonly 同步（4 个只读 Action + 1 个导出负空间） |
| v1.9（Gate 1 订正，不升版本） | 2026-12-21 | content_changed | Gate 1 订正落实（05-reports/gate1-v081-B2-2026-12-20.md，用户裁定 2026-12-21）：**W-07** 4.2.3 页签总览表补「PHP 版本（v1.9）」行（envType === php_fpm，仅 PHP-FPM 环境渲染；不抢默认；与 4.2.11 / 第 6 节「五→六页签」一致） |
| v1.9 | 2026-12-21 | action_added + content_changed | v0.8.1 B2 PHP 多版本并存增量轮（数据源升 api v1.11 D-33~D-36 / prd v1.10 FR-15 ⚠️A24〔设计默认，用户 2026-12-21 已确认，ADR-038〕 / FL v1.8）：①**Action 23→26**（+envPhpVersions / envPhpInstall / envPhpUninstall，S7 26/26）；②**字典零新增**（第 3 节非字典取值集合与颜色方案 +PHP 版本行 6 行）；③环境设置页五→六页签——php_fpm 新增 4.2.11「PHP 版本」页签（版本清单表 5 列、操作列分流、卸载强确认 NModal 与 ENV_015 三分支呈现、supported=false 提示、多版本版本切换器（常用配置 / 配置文件 / 包与扩展 / 头部服务操作以 phpVersion 寻址，缺省默认版本）、在途互斥与任务终态重拉）；④4.2.2 入口链路 17→19 行；⑤第 1 节页面类型/状态管理/错误处理（+ENV_014 / ENV_015 / AUTH_012 field=phpVersion）、刷新纪律 +1 行、第 5/6 节注记；⑥第 8 节检查 1/2/3/4/5/11 修订 +15 新增。**路由不变**（页签内承载）；readonly 同步（版本清单两角色可看，安装 / 卸载负空间） |
| v1.8 | 2026-12-09 | action_added + dict_changed + content_changed | v0.7.1 环境包管理增量轮（数据源升 api v1.9 D-27~D-30 / prd v1.9 FR-14 ⚠️A23 / FL v1.7；d0-clarification-v071-env-packages-2026-12-09.md Q1~Q9 推荐口径 ⚠️ 待 Gate 1 拍板，代码阶段落）：①**Action 16→22**（+envPackageList / envPackageInstall / envPackageUpgrade / envPackageUninstall / envPackageTaskList / envPackageTaskDetail；S7 22/22）；②**字典 6→7**（+package_manager 五值 npm/bun/pnpm/pip/distro，distro 显示名「系统包管理器」；env_task_action/status 包任务语境显示名注记）；③环境设置页四→五页签——新增 4.2.10「包与扩展」（php_fpm/python/node 限定）：node 多管理器二级页签（只渲染检出项）、包清单 NDataTable（接口原序、前端本地筛选、多选批量卸载 ≤20）、php -m 参考折叠区（loadedExtensions null 不渲染）、安装 NModal（包名白名单即时校验、PEP 668 注记、无候选联想）、卸载确认（单包 NPopconfirm / 命中面板依赖清单与批量 NModal 加重警示不硬阻断、无输入解锁）、升级 NPopconfirm（装到最新，无指定版本）、在途任务横幅 + 5s 轮询终态即停、PHP 扩展终态「重启 PHP-FPM 生效」提示（复用 envServiceRestart 经确认，不自动重启）；④任务 Drawer 顶部增「环境任务 / 包任务」类型切换，新增 4.3.3 包任务列表（+管理器/包名列，无引导列）与详情（[pkg]/[note]/[upgrade] 注记行；终态不触发环境全景重拉）；⑤4.2.2 入口链路 10→15 行、4.2.3 页签总览 +1 行（Node/Python 设置页改「版本+包与扩展」两页签）、第 1 节错误处理 +ENV_003 taskScope/ENV_009~012/AUTH_012 packageName、刷新纪律 +2 行、第 5/6 节注记、第 8 节检查 1/2/3/4/5/6/11 修订 +14 新增。**路由不变**（页签内承载，无新路由）；readonly 同步（清单与包任务两角色可看、三个写 Action 负空间）。涉及节：1 / 2 / 3 / 4.2 / 4.3 / 5 / 6 / 8；**Gate 1 订正（不升版本，2026-12-09，主会话复核）**：包任务 Action 路径改 /env/package-task/*（三段式）；PEP 668 注记依据改为清单响应 externallyManaged 字段；面板依赖警示文案改取清单响应 packages[].warning（服务端单点维护，补 npm 自身与去版本段匹配）；apt 系 PHP 清单只显示带版本段真实包、基础包卸载接口直接拒绝；包任务终态不重拉环境全景（与 4.3.3 同口径）；PHP 生效提示补「卸载」 |；**用户裁决增补（不升版本，2026-12-09）**：①Action 22→23（+envPackageVersions，S7 23/23）；②安装弹窗增「查看可用版本」与版本下拉（指定版本可选；ENV_013 弹窗内提示）、已装包行「其他版本」入口（包名锁定、必选非当前版本、更旧版本提示）；③未检出的 bun/pnpm 给「安装」入口（包名锁定，经 npm 代装，复用 envPackageInstall）与代装完成提示；④页签显示条件改为 profile.packageSupported（非 Linux 不渲染）；⑤卸载警示按 packages[].warning 是否为空分流（在用判定在服务端）；⑥入口链路 15→17、包任务列表/详情含目标版本；readonly 同步；代码对齐订正（不升版本，2026-12-10；Gate 2 用户确认，报告 05-reports/gate2-v071-env-packages-2026-12-10.md）：⑦manager 二级页签 card 型→segment 型（深色主题下可读性）；⑧代装「安装」入口仅在 npm 可用时出现（api D-27④ 代码对齐订正同批）；⑨任务结果呈现：失败常驻、php_fpm 成功常驻生效提示、其余成功只弹提示；⑩「其他版本」入口打开即查可用版本；⑪该环境有环境任务在途时包写入口一并禁用；⑫页签「刷新」同时恢复在途跟踪；⑬包任务筛选改动后点「刷新」才重查（补明）
| v1.0 | 2026-11-16 | initial | 首次生成：1 hybrid 页面（环境卡片网格 + 任务 Drawer 双区）+ 10 Action、5 字典 Key、0 独立表单路由/0 独立详情路由；安装/升级 NPopconfirm、卸载强确认 NModal（两段警示+输入锁定）、服务操作组；任务详情 running 态 5s 轮询终态即停 **代码对齐订正（不升版本，2026-12-01）**：ENV_001 提示与通道横幅对齐前端现行文案（「包管理器不可用（未检出 apt/dnf/yum）——无法安装/卸载」/「包管理器不可用（安装/卸载已禁用）」，随 errcode c9312a3 净化）；流程与字段零变化|
| v1.1a | 2026-11-17 | content_changed | UI 轮用户拍板：卡片移除「安装后可配合「X」模块使用」软引导行（relatedModule 字段随 api v1.1a 移除）；描述行仅环境本体描述 |
| v1.1 | 2026-11-17 | dict_changed + content_changed | W1 实机冒烟缺陷修复轮（数据源升 api v1.1）：①字典 env_type 六值→七值（+mongodb，S8 与池/DDL/api 同值）；②4.1 卡片网格六→七条目（+MongoDB 卡片：displayName=MongoDB/relatedModule=数据库管理）；③实况三态呈现精确化（⚠️A9：null=条目级真错误角标，通道级不可用归页头横幅不重复渲染；false=未安装含包名不在数据库形态）；④安装确认文案提及 MongoDB/Docker CE 第三方源代配；卸载警示二补 MongoDB、提交文案补源文件保留说明；⑤第 8 节检查 2/8 同步修订 |
| v1.2 | 2026-11-17 | content_changed | v0.1.4 用户反馈第 1 项（环境页刷新机制缺陷修复）：任务详情在途→终态跃迁时触发环境全景（loadList）与任务清单（loadTasks）重拉——修复「任务完成后环境列表不重拉、用户看到旧 installed/版本/服务态」；轮询纪律不变（running 5s/终态即停/无 SSE/WS，D 阶段口径保持）；readonly 同步（任务 Drawer 两角色可看）。涉及节：4.3 |
| v1.3 | 2026-11-17 | dict_changed + content_changed | 安装后配置就绪增量（数据源升 api v1.2，D-15~D-19/⚠️A11~A15）：①字典 +bootstrap_status（三值 succeeded/failed/skipped，S8 6/6 与池/DDL/api 同值；NULL=无引导步骤不渲染）+颜色方案（succeeded green/failed orange〔包已装故非红〕/skipped gray）；②4.3 任务列表 +「引导」列（bootstrapStatus colorTag + bootstrapNote NTooltip）；③4.3 任务详情 +引导结果横幅（succeeded=已就绪+前往数据库管理链接 / failed=已安装·引导失败+原因+重新安装/升级重试指引 / skipped=保守跳过说明；任务 status 仍包操作结果，引导失败独立维度 D-18）；④outputTail 含 [bootstrap] 行注记；⑤第 8 节检查 1/2 同步（S7 10/10 不变——引导无新 HTTP Action）。**Action/路由/表单零变更**；readonly 同步（引导结果两角色可看）。涉及节：3 / 4.3 / 8 |
| v1.4 | 2026-11-19 | dict_changed + content_changed | Node 环境增量（数据源升 api v1.3，db-tools Gate 2 W2 闭环，D0 Q1 一步到位；prd FR-08 ⚠️A16/A17）：①字典 env_type 七值→八值（+node，displayName=Node.js，S8 与池/DDL CHECK/api/前端 enums 四方同值）；②卡片网格七→八条目（+Node.js 卡片）；③Node 特化呈现：安装/升级/卸载照常可达；服务操作组对 Node 不渲染——serviceRunning/serviceEnabled=null 运行时型无服务单元（⚠️A17，后端 ServiceOp ENV_006 兜底）；版本经 node --version（二进制缺席 null 不虚构）；④安装确认文案第三方源清单 +Node.js（NodeSource 三系 LTS 22.x）；卸载警示二 +Node.js（数据库工具 mongo-express）；⑤第 8 节检查 2 同步。**Action/路由/表单零变更**（S7 10/10 不变）；readonly 同步。涉及节：3 / 4.1 / 8 |
| v1.5 | 2026-11-20 | dict_changed + content_changed | Python 环境增量（数据源升 api v1.4，app-mgmt D0 Q2 一步到位；prd FR-09 ⚠️A18）：①字典 env_type 八值→九值（+python，displayName=Python，S8 五方同值）；②卡片网格八→九条目（+Python 卡片）；③Python 特化呈现：安装/升级/卸载照常可达（无第三方源）；服务操作组对 Python 不渲染——运行时型 ⚠️A17 同构（后端 ServiceOp ENV_006 兜底）；版本经 python3 --version（缺席 null 不虚构）；**venv/pip 能力位呈现**（python 条目 additive 字段：venvSupport/pipAvailable——绿字「venv ✓ pip ✓」/orange「缺 venv」/「缺 pip」+应用创建前置说明 tooltip）；④安装确认文案注明 Python 发行版仓库包无需第三方源；卸载警示二 +Python（应用管理）；⑤第 8 节检查 2 同步。**Action/路由/表单零变更**（S7 10/10 不变）；readonly 同步。涉及节：3 / 4.1 / 8 |
| v1.5a | 2026-11-23 | content_changed | 宝塔式重组登记（ADR-033，api v1.5 D-20 ⚠️A19）：**界面零变更**——安装或升级 Node 时面板会连带安装 PM2 并注册其开机自启（尽力而为），结果只出现在任务详情的输出区（失败为 [warn] 注记，任务终态不变）；PM2 就绪度供应用管理（Node 项目）消费，环境页不单列 PM2 卡片或能力位；Action、字典、菜单行数均不变 |
| v1.6 | 2026-11-30 | action_added + content_changed + 路由新增 | v0.7 迭代增量轮（数据源升 api v1.6 / prd v1.6 FR-10~13 / FL v1.5；d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C5 + §1.6 文档同步包）。**A. v0.6.0 环境设置页文档补登**（功能已做、文档未跟上；按 views/env-mgmt/index.vue、detail.vue 实况核对）：①页面结构由单层改为两层——环境列表页（卡片只保留「设置」「安装」「查看任务」入口）+ 环境设置页（新路由 /env/:envType：头部操作区〔服务启停/自启/卸载/安装〕+ 四页签〔服务 / 常用配置 / 配置文件 / 版本〕）；②Action +5（envProfile / envConfigFile / envSaveConfigFile / envSaveSettings / envVersions）与 envInstall 增 version（指定版本切换）；③4.2.2 新增「入口完整链路」表（10 条入口）；卸载确认改为 v0.6.0 实况文案 + 输入显示名解锁；安装确认文案改直说结果；④与栈规则不一致处按规则写目标态并标注：停止/重启/升级到最新/切换在本稿要求二次确认（v0.6.0 实况停止/重启/升级为直接执行，落码时补）。**B. C5 新版本提示（新设计）**：⑤Action +envUpgradeCheck；卡片版本 Tag 后「有新版本可升」标记（仅 upgradeAvailable===true 渲染；envList 返回后异步加载；任务终态重拉）；版本页签横幅同源提示；颜色方案 +1 行。**S7 16/16**；字典零新增；readonly 同步。涉及节：1 / 2 / 3 / 4.1 / 4.2 / 7 / 8 |
| v1.7 | 2026-11-30 | content_changed（用户裁决落实，代码阶段落） | 对 v0.6.0 已发布环境设置页行为的设计补全（数据源升 api v1.7 D-25/D-26 / prd v1.8 FR-06/11/12/13；用户裁决 2026-11-30）。**Action 16 不变、路由不变、字典零新增**：①**配置生效结果必须提示**——新增 4.2.9：保存成功后按 `apply.outcome` 分流，failed 时不弹成功、页签顶部常驻警示条「配置已保存，但服务未能重新加载」+ 原因 +「重启服务」/「稍后处理」；「重启服务」入口复用 envServiceRestart（NPopconfirm 二次确认，入口链路表 +1 → 11 条）；skipped（服务未运行/无服务单元）toast 说明；②**常用配置**：readonly 的 NInput/NSwitch 一律 disabled（不只是没有保存按钮）；「保存配置」改为只提交改动过的项（脏检查，无改动禁用）——v0.6.0 实况为可输入 + 提交全部项；Redis 内存上限提示取服务端新文案；③**配置文件**：超过读取上限（configFiles[].tooLarge，1 MB）的文件不请求内容、编辑与保存禁用并说明上限；提交内容超限不发请求；④**二次确认登记为补齐**：停止 / 重启 / 升级到最新 / 切换版本四条入口链路行改注「PRD 已登记为补齐，代码阶段必须落」（v0.6.0 实况：前三项点击直接执行，切换有轻量确认但未写明新旧关系）；⑤第 1 节错误处理（ENV_007 超限 / AUTH_012 content 超限 / ENV_008 多文件还原）、第 2 节 envServiceRestart 页面列、第 8 节 +第 13 项。readonly 同步。涉及节：1 / 2 / 4.2 / 8；2026-11-30 一致性订正：头部「组件体系」原写「无激活栈 profile」，改为 go-vue3 现状口径；**Gate 1 订正（不升版本）**：①「确认方式」FL v1.5→v1.6（W-01）；②4.2.2 卸载行交叉引用 4.2.6→4.2.8（W-08）；③4.2.2 切换版本行改为据 versions[].relation 写明新旧关系、数据库类降级额外提示数据格式风险（W-10）；④4.2.2 保存配置文件行补 Docker daemon.json 保存前强确认（W-11）；⑤4.2.5 删除重复的「文本 / 数字型」行（W-08）；⑥4.2.6 编辑器栏「filePath」→「path」（I-06）；⑦4.2.7 新旧提示判定改为据 relation 字段（W-10）；⑧4.2.9 applied 文案按 reload/restart 区分、failed 标题按 action 区分（I-06）；⑨第 8 节第 11 项入口计数 11→10（4.2.2 表实为 10 行，「重启服务」在 4.2.9 单独登记）（W-08）；⑩第 9 节脚注「12 项」→13 项（W-08） |

> FX 质量清单说明：FX-001~FX-141 逐条清单文件未随引擎 payload 发布，本节按分册 9 节结构逐节落实，并以第 8 节 13 项全局一致性自查替代可机械执行部分（全仓先例）；全量 141 项留待 Gate 1 validation 执行。

## 增量 v1.10（2026-12-21）：v0.8.1 B4 环境管理增强（包管理增强与配置历史回看）

> 依据 prd-env-mgmt.md v1.11（FR-14 扩充 / FR-16）、api-env-mgmt.md v1.12 与 FL v1.9。本节是权威增量；第 1 / 2 / 3 / 4.2.6 / 4.2.10 / 8 / 9 节已同步（标 v1.10）。⚠️A25 **原为设计默认、待用户复核**——**用户 2026-12-21 已确认**（ADR-042，原条目文字保留）。

### 新增入口（触发 → 弹窗 → Action → 接口）

| 入口 | 触发 | 弹窗 / 形态 | Action | 接口 |
|------|------|------------|--------|------|
| 检查更新 | 「包与扩展」页签工具栏「检查更新」（两角色） | 无弹窗；结果就地渲染「可升级到 X / 无法判断 / 已是最新」列与 checkedAt 灰字 | envPackageUpgradeCheck | GET /env/package/upgrade-check |
| 批量安装 | 「包与扩展」页签工具栏「批量安装」（admin） | NModal：多个包名（≤20，不指定版本）；确认后发起 | envPackageInstall（packageNames） | POST /env/package/install |
| 升级所选 | 包表格多选后批量操作条「升级所选（N）」（admin） | NModal：列出所选包名；确认后发起 | envPackageUpgrade（packageNames） | POST /env/package/upgrade |
| 依赖树 | 包行「依赖树」（两角色） | NModal/Drawer：NTree + truncated/note 说明 + ENV_017 重试 | envPackageTree | GET /env/package/tree |
| 导出清单 | 「包与扩展」页签工具栏「导出清单」（admin only） | 无弹窗；触发浏览器下载 CSV | envPackageExport | GET /env/package/export |
| 历史版本 | 「配置文件」页签「历史版本」按钮（两角色） | 4.2.6a NDrawer：版本列表 + 只读内容 + 与当前对比开关 | envConfigHistoryList / envConfigHistoryContent | GET /env/config-history/list · /content |

### Action 计数与字典

- Action 26→31（+5 GET：envPackageUpgradeCheck / envPackageTree / envPackageExport / envConfigHistoryList / envConfigHistoryContent）；S7 31/31；全部 POST 仍带 CSRF（本增量无新增 POST）。
- 字典 package_manager 五→六值（+`pecl`）；无新字典 Key（`history source`、依赖树节点、更新检测三态为编译期取值或展示派生，不入字典）。
- 错误处理追加（第 1 节错误映射口径）：ENV_016 → 安装/升级/清单前置拒绝时按 data.reason 分文案（unsupported_distro：「该系统暂不支持 PECL 扩展」/ version_not_installed：「请先安装该 PHP 版本」/ pecl_tool_missing / build_tools_missing：「缺少编译工具链（cc / make），请先在服务器上安装」）；ENV_017 → 依赖树弹窗内 NAlert error + 重试；ENV_018 → 「检查更新」结果区 NAlert warning + data.reason + 重试（不清空既有清单）；ENV_019 → 历史抽屉内 NAlert warning + 重拉清单。AUTH_012 field=packageNames / packageName / version / historyId / phpVersion 按字段提示（正常 UI 由前端预校验不可达）。

### 权限（readonly 负空间，同步 readonly 文档）

- 只读角色新增 4 个只读 Action（envPackageUpgradeCheck / envPackageTree / envConfigHistoryList / envConfigHistoryContent）可点；**新增负空间 1 个：envPackageExport**（工具栏「导出清单」不渲染——只读不可下载；接口 AUTH_008 兜底）。
- 只读用户「包与扩展」页签可看 php_fpm 两个二级通道（系统包管理器 / PECL 扩展）清单与「检查更新」「依赖树」；不渲染「安装包」「批量安装」「升级」「升级所选」「其他版本」「卸载」「卸载所选」「导出清单」与多选勾选框。
- 只读用户「配置文件」页签可看「历史版本」抽屉（只读内容与对比）；不渲染「保存文件」。

## 增量 v1.11（2026-12-21）：B5 文档同步——v0.8.0 已发布能力补登

> 依据 prd-env-mgmt.md v1.12、api-env-mgmt.md v1.13 D-41。本节为权威增量；第 2/3/4.1/4.2/7/8/9 节已同步。

- **PostgreSQL 环境卡片**：环境目录第十条（postgresql / PostgreSQL），卡片/设置页与既有环境同一形态（服务状态与启停可用；安装后 rpm 系由任务初始化数据目录；无安装后配置引导横幅）。
- **跨大版本升级（4.2.7a）**：仅 mysql 已装环境在「版本」页签显示入口；弹窗强提示（重启/不能降级/不自动备份）+ 目标版本输入；提交 envMajorUpgrade；同步校验拒绝以 ENV_007 data.reason 呈现。
- **卸载并删除数据（4.2.8a）**：仅 mysql 已装环境在头部显示入口；弹窗说明与普通卸载的区别 + 输入实例显示名；提交 envUninstallPurge；校验失败以 ENV_007 data.reason 呈现且零变更。
- **权限/字典/计数**：Action 33/33、CSRF 16 POST、env_type 十值；readonly 对应负空间 +2（见 readonly v1.11）。
