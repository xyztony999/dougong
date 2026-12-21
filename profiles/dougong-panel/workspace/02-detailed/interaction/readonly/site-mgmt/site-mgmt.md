# PageSpec · site-mgmt · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.8 |
| 状态 | 稳定（**v1.8 增量 ⚠️A26~A29〔证书导出 / 安全响应头逐项自定义 / TLS 与 OCSP / Apache·Caddy 适配 / 未加载配置块迁移〕为设计默认、待用户复核——ADR-041**；v1.6 ⚠️A25 保留） |
| 最后更新 | 2026-12-21（v1.8 v0.8.1 B3 只读增量随 admin v1.8（数据源升 api-site-mgmt.md v3.6 / prd-site-mgmt.md v1.6 ⚠️A26~A29〔ADR-041 设计默认待复核〕 / FL v1.7）：**只读 Action 8 不变；负空间 30→33**（+siteTls / siteMigrateConfig / certExport，均 admin 专属）；可看项：站点列表 +「Web 服务器」列、状态区 + 后端探测摘要（webServers）、空态三态；Drawer **9 Card**（+「TLS 与 OCSP」Card 只读呈现；「安全响应头」Card 只读逐项呈现——四项开关状态 + 取值 + 手工配置标注，无编辑控件/保存；Apache/Caddy 站点适用 Card 与灰态同 admin）；证书列表「引用站点」tooltip 附后端；字典 +web_server / tls_protocol / tls_cipher_preset（10→13）；8 只读 + 33 负空间 = 41 = 本模块 36 接口 + 跨模块 5 接口）；2026-12-21（**Gate 1 订正，不升版本**：W-03 / W-06 4.1 同步——新建站点弹窗（含「就地新建 pool」入口与内嵌表单）为 admin 专属负空间，versionSourceAvailable=false 时版本筛选置空并提示、pool 清单照常呈现；W-07 详情 Drawer 同步 7→8 Card（v1.7「PHP 版本」Card 只读））；2026-12-21（v1.6 v0.8.1 B2 PHP-FPM pool 管理与站点 PHP 版本切换只读增量随 admin v1.7（数据源升 api-site-mgmt.md v3.5 / prd-site-mgmt.md v1.5 ⚠️A25；ADR-038 设计默认待复核）：站点「PHP 版本」列与 Drawer「PHP 版本」Card 只读可见（版本 · pool 推导值、自定义 / 不一致标记，无切换入口）；工具栏「PHP-FPM pool」只读可见 → pool 管理 Drawer 只读视图（清单与配置文件查看 Modal，无新建 / 编辑 / 删除）；**只读 Action 6→8**（+phpPoolsList / phpPoolsDetail——phpPoolsList 自负空间移出并放开两角色）、**负空间 27→30**（+phpPoolCreate / phpPoolUpdate / phpPoolDelete / sitePhpSwitch，-phpPoolsList）；8 只读 + 30 负空间 = 本模块 33 接口 + 跨模块 5 接口 = 38）；2026-12-01（v1.5 面板证书生命周期增量随 admin v1.6：证书页「面板访问证书」卡只读可见（来源 / 覆盖域名 / 有效期 / 是否相符 / 当前 HTTPS 模式与待重启——查看类，两角色同等）；证书行「已安装到面板」tag 只读可见；只读 Action 4→6（+panelCertStatus / panelConfigDetail，跨模块消费 panel-core）、负空间 24→27（+panelCertRequest / panelCertDeploy / panelCertDetach）） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/api-site-mgmt.md **v3.6**（本模块接口；v1.8 起）；面板访问证书卡另消费 02-detailed/api/api-panel-core.md v3.4（跨模块，同 admin 第 2 节注） |
| 边界依据 | D0 口径（readonly 查看站点列表/详情/证书状态/日志尾部）+ ADR-018：全可看 + 禁一切变更 |
| 组件体系 | Vue 3 + Naive UI + Monaco（同 admin 文档；readonly 不可达 Monaco 页） |

## 第 1 节 模块元信息

| 项 | 值 |
|----|-----|
| 模块编码 | site-mgmt |
| 业务类型 | master_data 子形态 + 工具动作混合（只读视角） |
| 页面类型 | site-list 只读视图 = hybrid（Drawer 只读 + 日志 Tab + 已移出站点只读弹窗）；cert-list 只读视图 = config |
| 可见页面 | 框架（菜单两项）· site-list（只读视图 + 只读 Drawer 含日志 + 已移出的站点只读弹窗）· cert-list（只读视图） |
| 错误处理 | 同 admin 拦截器；AUTH_008 边界提示文案明确「只读角色禁止变更操作」（ADR-018）；v1.4 新增的 SITE_015~020 属写接口错误码，只读用户无入口不可达；**v1.6：SITE_021~026 属写路径错误码，只读用户不可达；php-pools/list 与 php-pools/detail 只读可达（SITE_009 仅在只读寻址不存在的 pool 时提示并刷新清单）；pool 清单接口对只读开放查看（ADR-018 全可看）**；**v1.8：SITE_027~032 与 CERT_011 均属写接口/导出接口错误码（site/tls、site/migrate-config、site/create、security-headers、cert/export 均为 admin 专属），只读用户无入口不可达；只读可达的读接口（site/list·detail、cert/list、log/tail、php-pools/list·detail）不产生上述码；AUTH_012 仅在只读可达接口返回时按 admin 同款字段级提示呈现** |

## 第 2 节 Action 定义

| Action | 方法 | 路径 | 页面 | 说明 |
|--------|------|------|------|------|
| siteList | GET | /sites/site/list | site-list | 只读视图（D0 口径：查看站点列表）；v1.4：响应内的 coverage（配置加载目录检测结论）与 unmanagedItems（已移出站点清单）同为只读可见 |
| siteDetail | GET | /sites/site/detail | site-list（详情 Drawer） | 只读视图（D0 口径：查看站点详情）；v1.4：origin / securityHeaders 等新增字段只读呈现 |
| logTail | GET | /sites/log/tail | site-list（Drawer 日志 Card） | D0 口径：查看访问/错误日志尾部 |
| certList | GET | /sites/cert/list | cert-list | 只读视图（D0 口径：查看证书状态）；v1.5：条目 installedOnPanel（「已安装到面板」tag）只读可见 |
| panelCertStatus | GET | /panel/cert/status | cert-list「面板访问证书」卡（v1.5 新增，跨模块=panel-core；只读查看） | admin+readonly |
| panelConfigDetail | GET | /panel/config/detail | cert-list「面板访问证书」卡（https 组：当前模式 / 启动时模式 / 待重启；v1.5 新增，跨模块=panel-core；只读查看） | admin+readonly |
| phpPoolsList | GET | /sites/php-pools/list | site-list（「PHP-FPM pool」只读 Drawer 清单；新建 / 编辑弹窗的选项数据源；v1.6 自负空间移出并放开两角色） | admin+readonly（ADR-018 全可看） |
| phpPoolsDetail | GET | /sites/php-pools/detail | site-list（pool 管理 Drawer「查看配置」只读 Modal；v1.6 新增） | admin+readonly |

**负空间（readonly 不可见 Action，**v1.8：33 个**，ADR-018 矩阵 + D0 口径逐项对应；v1.1 +2、v1.2 +3、v1.4 +5、v1.5 +3、v1.6 +4 −1、**v1.8 +3：+siteTls / siteMigrateConfig / certExport**）**：siteCreate / siteUpdate / proxyUpdate / siteSource / siteSourceSave / siteEnable / siteDisable / nginxReload / ~~phpPoolsList~~（v1.6 移出负空间：pool 清单放开两角色）/ certRequest / certDeploy / certUndeploy / certRetryRenewal / certRenew / certReplace（v1.1：证书手动更新与文件替换）/ dnsCredList / dnsCredCreate / dnsCredDelete（v1.2 新增负空间：DNS 凭证管理 admin 专属——敏感配置最小暴露，api D-20 解释性决策）/ certDelete（证书变更类）/ siteRemovePreview / siteDelete / siteUnmanage / siteManage / siteSecurityHeaders（v1.4 新增负空间：移除预检、删除站点、移出管理、重新管理与安全响应头开关均为 admin 专属，api D-24~D-27）/ **panelCertRequest（为当前域名申请）· panelCertDeploy（安装到面板）· panelCertDetach（从面板解除）（v1.5 新增负空间：面板证书的申请 / 安装 / 解除均为变更动作，admin 专属；api-panel-core.md v3.4 权限矩阵）** / **phpPoolCreate（新建 pool）· phpPoolUpdate（编辑 pool）· phpPoolDelete（删除 pool）· sitePhpSwitch（站点 PHP 版本切换）（v1.6 新增负空间：均 admin 专属，api-site-mgmt.md v3.5 D-31）** / **siteTls（TLS 与 OCSP 设置保存）· siteMigrateConfig（未加载配置块迁移）· certExport（证书导出，含私钥）——v1.8 新增负空间（均 admin 专属：api-site-mgmt.md v3.6 D-32/D-34/D-36/D-37）**——前端按 role===admin 隐藏入口 + 后端 AUTH_008 双保险；site-source 路由（roles:['admin']）直达访问返回 403 语义边界页。

## 第 3 节 字典 Key 清单

与 admin 文档第 3 节完全一致（同一 enums.ts 常量源）：site_type（仅 drawer/引导文案语境，无编辑入口）/ site_enabled / cert_source / acme_challenge / cert_status / site_log_type / panel_role / dns_provider（同一常量源；DNS 凭证管理为只读负空间，只读视图当前不单独渲染该 Key）/ **site_origin（v1.4：来源列只读呈现）/ include_coverage_status（v1.4：配置加载目录检测状态 tag）** / **web_server（v1.8：「Web 服务器」列与后端探测摘要只读呈现）/ tls_protocol（v1.8：TLS Card 只读呈现已启用版本文案）/ tls_cipher_preset（v1.8：TLS Card 只读呈现套件预设文案）**；颜色方案同源。

## 第 4 节 列表页

### 4.1 站点管理（site-list，只读视图）— 路由 /sites

**v1.1 聚合条目**：列表 items 为聚合条目（⚠️A18/D-17，与 admin 视角同构——监听列合并、行展开 blocks 块清单只读呈现、证书列组内最优）；只读视角无组级启停等操作，展开仅为块级明细查看。

- 空态（**v1.8：后端可用性空态三态同 admin 版 4.1**——全不可用空态 / nginx 不可用但 Apache·Caddy 可用提示条 / nginx 可用；`webServers[]` 后端摘要只读可见）/ duplicates[] 提醒 / 查询条件（enabled 筛选）/ 表格列：与 admin 版 4.1 完全一致（ADR-018 全可看 + D0 口径；含证书状态列、Raw 与来源文件呈现；**v1.8：「Web 服务器」列只读呈现（nginx / Apache / Caddy 标签）**）。
- **v1.4 可看项（与 admin 视图同构，只读）**：「来源」列（面板创建 / 存量导入，旧版建站标注）；主域名后的加载标记（「未被 nginx 加载」/「无法确认是否加载」）；列表上方的配置加载目录提示条（五态文案同 admin 版 4.1——提示属查看类信息，两角色同等可见）；状态区的检测状态 tag 与「已移出的站点 (N)」入口（N>0 时渲染）。
- **v1.8 可看项（与 admin 视图同构，只读）**：①「Web 服务器」列；②状态区后端探测摘要（nginx / Apache / Caddy 三枚 tag，可用/不可用与原因 tooltip 同 admin）；③新建站点弹窗（含 Web 服务器选择、类型过滤、就地新建 pool）为 admin 专属负空间，只读不渲染；④`loaded=false` nginx 行的「更多 ▾ › 迁移到已加载目录」属 admin 专属负空间（只读无操作列，不渲染入口）。
- **已移出的站点弹窗（只读）**：入口=状态区「已移出的站点 (N)」；NModal 表格列=来源文件 / 域名 / 移出时间，**无操作列**（「重新管理」为 admin 专属负空间）；数据源=siteList.unmanagedItems，不额外发请求。
- **详情 Drawer**：与 admin 版 4.4 同构（**v1.8 共 9 Card** 全部只读呈现——v1.4 7 Card + v1.7「PHP 版本」Card + **v1.8「TLS 与 OCSP」Card**，含日志 Card Tab——logTail 为 readonly 四 Action 之一，D0 口径；行数选择与刷新按钮可用；**「安全响应头」Card 只读（v1.8 逐项版）**——四项响应头逐行显示：启用/未启用 tag + 当前取值（或「—」）+ `managed=false` 且有值时 gray tag「手工配置」；**不渲染开关、取值编辑控件与「保存安全响应头」按钮**；固定说明文案同 admin；**「TLS 与 OCSP」Card 只读**——显示当前 TLS 版本（TLS 1.2 / 1.3，附配置来源说明）、加密套件预设（default / modern / intermediate / custom 或「配置文件自定义」+ 原值）、OCSP 装订状态（开启/关闭 + verify / trusted_certificate / resolver 摘要）；未启用 HTTPS 时只读提示「该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订」；**不渲染复选框、NSelect、NSwitch、输入框与「保存 TLS 与 OCSP 设置」按钮**）；标题后的来源 tag 与 **v1.8 Web 服务器 tag** 只读。
- **差异**：无工具栏（无「新建站点」「重载 nginx」）；无操作列（operList 为空 → 不渲染 action 列）；Drawer 顶部 enabled 为只读 tag（非开关）；各 Card 无「编辑」按钮（**v1.8：Apache/Caddy 站点适用 Card 与灰态同 admin——安全响应头/TLS 与 OCSP/日志呈「当前 Web 服务器不支持…」灰态；location 清单 / Raw 块 / PHP 版本 Card 不渲染**）；Drawer 底部终点动作区（删除站点 / 移出管理）不渲染；基本信息/反代/证书 Card 的路由引导链接保留（证书页只读视图）；**v1.8：反向代理 Card 不渲染「编辑」按钮（proxyUpdate 为 admin 负空间）**。
- **v1.6 PHP 版本可看项（与 admin v1.7 同构，只读）**：①site-list「PHP」列只读可见（「PHP {phpVersion} · {phpPool}」/「—」非 PHP /「自定义」Tag）；②详情 Drawer「PHP 版本」Card 只读——当前「PHP {phpVersion} · pool {phpPool}」+ 说明，`phpInconsistent` / `phpCustom` 标记与提示同 admin；**不渲染切换 NSelect 与 NPopconfirm**；③工具栏「PHP-FPM pool」按钮对只读可见（查看类入口）→ pool 管理 Drawer **只读视图**：按版本分组的 pool 清单（pool 名 / 版本 / 来源 tag / pm / 引用站点数）、查看配置只读 Modal（detail.content 等宽文本与解析值）同等可见；**不渲染「新建 pool」「编辑」「删除」按钮与表单 / 强确认弹层**；PHP 版本筛选与「刷新」只读可用；versionSourceAvailable=false 时版本筛选置空并提示「PHP 版本清单读取失败，请稍后刷新重试」，pool 清单照常呈现；④新建站点弹窗（含 v1.7「就地新建 pool」入口与内嵌表单）为 admin 专属负空间（siteCreate / phpPoolCreate），只读不渲染（调用次序与不回滚语义同 admin 4.5.2）。

### 4.2 证书管理（cert-list，只读视图）— 路由 /certificates

- 查询条件（source/status 筛选）/ 表格列 / 只读详情 NModal（行数据源）：与 admin 版 4.2 完全一致（ADR-018 全可看）。
- **差异**：无工具栏（无「申请证书」）；无操作列（无部署/解除/续期重试/删除/**v1.8 导出证书**）；renew_failed 行 lastError 提示保留（排障观测口径）。
- v1.4：「引用站点」列数量为 0 的存量导入记录只读可见（含历史上由面板自有配置误导入的重复记录），不可删除——清理动作属 admin。
- **v1.8 可看项（与 admin 同构，只读）**：「引用站点」tooltip 每条附 Web 服务器标注（nginx / Apache / Caddy）；证书行「导出证书」为 admin 专属负空间（certExport 含私钥材料取出，readonly 不渲染入口；伪造请求被 AUTH_008 拦截，api D-37）；证书部署/解除弹窗不可达（certDeploy/certUndeploy 为负空间）。
- **v1.5「面板访问证书」卡只读可见（页面顶部，与 admin 同构——查看类信息，两角色同等；ADR-018 全可看）**：来源 / 覆盖域名 / 有效期 / 与当前绑定域名是否相符（domainMismatch=true 时 red NTag「不符」+ 警示条「当前证书属于旧域名…需要为新域名单独申请证书」）/ 当前 HTTPS 模式 tag 与「待重启」tag 全部可见；**无任何操作按钮**（「为当前域名申请」「安装已有证书」「从面板解除」均为负空间，见第 2 节）。证书行主域名后的「已安装到面板」tag 只读可见。

## 第 5 节 表单页

无（readonly 无任何表单入口；admin 版全部弹窗/编辑态对其负空间；v1.4 新增的删除强确认、移出管理、安全响应头开关同为负空间；**v1.8：Drawer 内「安全响应头」逐项编辑与「TLS 与 OCSP」编辑控件 / 保存按钮、迁移配置到已加载目录确认弹窗、新建站点弹窗 Web 服务器选择同为 admin 负空间**）。

## 第 6 节 详情页

无独立详情路由（同 admin：Drawer + 行内 Modal 承载，均只读；v1.4 增已移出的站点只读弹窗，宿主 site-list）。

## 第 7 节 路由定义

| 路由 | meta | 与 admin 差异 |
|------|------|--------------|
| /sites | `{requiresAuth:true}` | 同路由只读渲染（按 authStore.user.role 分支） |
| /certificates | `{requiresAuth:true}` | 同路由只读渲染 |
| /sites/:siteId/source | `{requiresAuth:true, roles:['admin']}` | readonly 直达 → 403 边界页 |
| 菜单 | 网站管理 / SSL 证书 两项 | 无管理动作入口 |

v1.4：零新增路由（已移出的站点弹窗挂在 site-list 页面内）。**v1.8：零新增路由**（TLS/安全头为 Drawer Card 只读呈现、迁移与导出为 admin 专属负空间；/sites/:siteId/source 仍仅 admin）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action 与 admin 文档/API 文档一致，无 readonly 专属虚构接口 | ✅ **v1.8：8 只读 Action 不变**（siteList/siteDetail/logTail/certList + 跨模块 panelCertStatus/panelConfigDetail + phpPoolsList/phpPoolsDetail）均为 API 真实接口；v1.4/v1.6/v1.8 新增可看项全部随既有读接口响应返回（coverage / unmanagedItems / origin·loaded / securityHeaders.items / tls / webServer / webServers / referencedSites[].webServer），未新增只读接口 |
| 2 | 负空间 **v1.8：33 个** Action 与 ADR-018 边界矩阵 + D0 口径逐项对应（v1.1 +certRenew/certReplace、v1.2 +dnsCred×3、v1.4 +siteRemovePreview/siteDelete/siteUnmanage/siteManage/siteSecurityHeaders、v1.5 +panelCertRequest/panelCertDeploy/panelCertDetach、v1.6 +phpPoolCreate/phpPoolUpdate/phpPoolDelete/sitePhpSwitch，−phpPoolsList；**v1.8 +siteTls/siteMigrateConfig/certExport**） | ✅ 第 2 节（**8 只读 + 33 负空间 = 41 = api-site-mgmt.md v3.6 36 接口 + api-panel-core v3.4 跨模块消费 5 接口全覆盖**；自有：6 只读 + 30 负空间 = 36；跨模块：2 只读 + 3 负空间 = 5） |
| 3 | 只读视图与 admin 视图共用列定义与 Drawer Card（无列差异、仅按钮/编辑态差异） | ✅ |
| 4 | 日志尾部查看（logTail）纳入 readonly 且标注 D0 口径依据 | ✅ 第 2/4 节 |
| 5 | site-source 路由级 roles 守卫 + 403 边界页（⚠️A17 + ADR-018） | ✅ 第 7 节 |
| 6 | CSRF/token 纪律同 admin；字典同源 enums.ts | ✅ |
| 7 | v1.4 新增可看项（来源 / 加载标记 / 加载提示 / 已移出清单 / 安全响应头状态）均为查看类，两角色同等；对应变更入口全部落入负空间 | ✅ 第 2/4 节 |
| 8 | **v1.6 PHP 版本与 pool 负空间完整**：详情 Drawer「PHP 版本」Card 不渲染切换 NSelect / NPopconfirm；pool 管理 Drawer 只读视图不渲染「新建 pool」「编辑」「删除」及表单 / 强确认弹层；SITE_021~026 对只读不可达；pool 清单与配置文件只读查看与 admin 同文案、同数据 | ✅ 第 1 / 2 / 4.1 节 |
| 9 | **v1.8 多 Web 服务器 / 安全响应头逐项 / TLS 与 OCSP 只读完整（ADR-041 待复核）**：站点列表「Web 服务器」列 + 后端探测摘要 + 空态三态只读可见；Drawer 9 Card（安全响应头逐项只读——开关状态 + 取值 + 手工配置 tag，无控件无保存；TLS 与 OCSP 只读——协议 / 套件预设或配置文件自定义原值 / OCSP 状态摘要，无控件无保存；未启用 HTTPS 只读提示同 admin；Apache/Caddy 站点灰态与不渲染 Card 同 admin）；「引用站点」tooltip 附后端；3 个 v1.8 Action（siteTls / siteMigrateConfig / certExport）全部落入负空间（负空间 30→33），SITE_027~032 与 CERT_011 只读不可达；字典 +web_server / tls_protocol / tls_cipher_preset（13 Key）；路由零新增 | ✅ 第 1/2/3/4/7 节 + admin 4.1/4.2/4.4 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.8 | 2026-12-21 | action_changed（负空间）/ content_changed | v0.8.1 B3 只读增量随 admin v1.8（数据源升 api-site-mgmt.md v3.6 / prd-site-mgmt.md v1.6 ⚠️A26~A29〔ADR-041 设计默认待复核〕 / FL v1.7）：①**只读 Action 8 不变；负空间 30→33**（+siteTls / siteMigrateConfig / certExport，均 admin 专属）；**8 只读 + 33 负空间 = 41 = 本模块 36 接口 + 跨模块 5 接口**；②可看项：站点列表「Web 服务器」列、状态区后端探测摘要（webServers）、后端空态三态（同 admin 4.1）；证书列表「引用站点」tooltip 附后端；③详情 Drawer **8→9 Card**（+「TLS 与 OCSP」Card 只读；「安全响应头」Card 改逐项只读呈现——四项启用状态 + 取值 + 手工配置 tag，无开关/取值控件/保存；未启用 HTTPS 与 Apache/Caddy 灰态口径同 admin）；④第 3 节字典 +web_server / tls_protocol / tls_cipher_preset（13 Key）；⑤第 1 节错误处理：SITE_027~032 与 CERT_011 只读不可达；⑥第 8 节检查 1/2 修订 +第 9 项；路由与菜单零变化；只读不加载 Monaco |
| v1.6（Gate 1 订正，不升版本） | 2026-12-21 | content_changed | Gate 1 订正落实（05-reports/gate1-v081-B2-2026-12-20.md，用户裁定 2026-12-21）：①**W-03 / W-06**——4.1 同步：versionSourceAvailable=false 时版本筛选置空并提示「PHP 版本清单读取失败，请稍后刷新重试」（pool 清单照常呈现）；新建站点弹窗（含 v1.7「就地新建 pool」入口与内嵌表单）为 admin 专属负空间（siteCreate / phpPoolCreate），只读不渲染；②**W-07**——详情 Drawer 同步 7→8 Card（v1.4 7 Card + v1.7「PHP 版本」Card 只读） |
| v1.6 | 2026-12-21 | action_added + content_changed | v0.8.1 B2 PHP-FPM pool 管理与站点 PHP 版本切换只读增量随 admin v1.7（数据源升 api-site-mgmt.md v3.5 / prd-site-mgmt.md v1.5 ⚠️A25〔ADR-038 设计默认待复核〕 / FL v1.6）：①**只读 Action 6→8**（+phpPoolsList〔自负空间移出并放开两角色〕 / phpPoolsDetail〔配置文件只读查看〕）；②**负空间 27→30**（+phpPoolCreate / phpPoolUpdate / phpPoolDelete / sitePhpSwitch，−phpPoolsList）；**8 只读 + 30 负空间 = 38 = 本模块 33 接口 + 跨模块 5 接口**；③4.1 增加 v1.6 PHP 版本可看项（「PHP」列、Drawer「PHP 版本」Card 只读、pool 管理 Drawer 只读视图）；④第 1 节错误处理：SITE_021~026 只读不可达、SITE_009 只读寻址提示；⑤第 8 节检查 1/2 修订 +第 8 项。路由与菜单零变化；字典零新增 |
| v1.0 | 2026-11-12 | initial | 首次生成：只读视角 2 列表页（site-list 含只读 Drawer+日志 Tab / cert-list）+ 4 只读 Action + 14 负空间标注 |
| v1.1 | 2026-11-16 | interface_changed | 增量 D4（数据源 api-site-mgmt.md v1.2）：负空间 14→16（+certRenew/certReplace 证书手动更新，admin 专属）；site-list 聚合条目只读呈现（⚠️A18/D-17 同 admin 视角，展开仅查看）；只读 Action 4 项与字典 Key 零变化 |
| v1.2 | 2026-11-16 | interface_changed | DNS-01 增量 D4（数据源 api v2.0 ⚠️A20）：负空间 16→19（+dnsCredList/dnsCredCreate/dnsCredDelete——DNS 凭证管理 admin 专属，敏感配置最小暴露）；证书 challenge 列 dns_01 值只读呈现；只读 Action 4 项零变化 |
| v1.3 | 2026-11-23 | 增量 | 宝塔式重组 D4（ADR-033）：网站管理页三分栏对只读用户全可进入查看；「Python 项目」「Node 项目」分栏的可看项与负空间沿 app-mgmt 只读文档 v1.1；站点部分零变化 |
| v1.4 | 2026-11-30 | interface_changed | v0.7 迭代 D4（数据源 api-site-mgmt.md v3.0，D0 A1/A2/B1/C8）：负空间 19→24（+siteRemovePreview / siteDelete / siteUnmanage / siteManage / siteSecurityHeaders，admin 专属）；可看项增来源列与旧版建站标注、加载标记、配置加载目录提示五态、检测状态 tag、已移出的站点只读弹窗（无操作列）、Drawer「安全响应头」Card 只读（7 Card）；字典 +site_origin / include_coverage_status（10 Key）；只读 Action 4 项零变化；第 8 节自查 6→7 项。2026-11-30 用户裁决修订（不另升版本）：「删除站点」强确认中的网站根目录处理由「删除」改为「移入文件管理的回收站」，对该角色仍为负空间（只读 Action 与负空间计数零变化）。Gate 1 订正（2026-11-30，不升版本）：I-01 第 3 节补列 dns_provider（与 admin 第 3 节 10 Key 一致，本行「10 Key」即为此实数）；数据源指针指向 api-site-mgmt.md v3.1——其 field_added（SITE_005 data.unmanaged）属建站写接口，对只读用户无影响，只读 Action 4 与负空间 24 零变化 |
| v1.5 | 2026-12-01 | interface_changed | 面板证书生命周期增量随 admin v1.6（数据源 api-site-mgmt.md v3.2 + api-panel-core.md v3.4，d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F3~F5）：**只读 Action 4→6**（+panelCertStatus / panelConfigDetail——「面板访问证书」卡数据源，跨模块消费 panel-core 只读接口）；**负空间 24→27**（+panelCertRequest / panelCertDeploy / panelCertDetach——面板证书的申请 / 安装 / 解除均为 admin 专属变更动作）；**可看项**：证书页顶部「面板访问证书」卡只读可见（来源 / 覆盖域名 / 有效期 / 是否相符〔domainMismatch 警示条〕/ 当前 HTTPS 模式与待重启 tag，两角色同等）与证书行「已安装到面板」tag（cert/list 条目 installedOnPanel）；字典/路由零变化；第 8 节自查 1/2 项同步；**主会话订正（2026-12-01，不升版本）**：域名不符警示文案与 panel-core 设置页 Card 4 统一为「当前证书属于旧域名 {certDomains}，与绑定域名 {bindDomain} 不符，浏览器可能提示证书与访问域名不一致。需要为新域名单独申请证书」——两页同一句话，D0 §4 口径不变 |

> FX 清单执行方式同 admin 文档第 9 节注记（清单文件未随 payload 发布，按 9 节结构落实 + 第 8 节自查；全量留待 Gate 1）。

## 增量 v1.3（2026-11-23）：宝塔式重组 D4

- 网站管理页三分栏（「网站」/「Python 项目」/「Node 项目」）对只读用户均可进入查看。
- 「Python 项目」「Node 项目」分栏：项目列表与任务状态可看；创建、删除、启停、重装依赖、建站等变更入口与日志内容为负空间——规格见 ../app-mgmt/app-mgmt.md v1.1。
- 站点部分：零变化。

## 增量 v1.4（2026-11-30）：v0.7 迭代 D4——只读视角的同步

> 依据 d0-clarification-v0.7-iteration-2026-11-30.md §1 A1/A2/B1/C8 与 api-site-mgmt.md v3.0；与 admin 文档 v1.4 对照。本节是权威增量；第 1~4 节、第 7~9 节已同步。

| 条目 | 只读可见 | 只读负空间 |
|------|---------|-----------|
| A1 配置加载目录提示 | 列表上方五态提示条、检测状态 tag、主域名后加载标记（「未被 nginx 加载」/「无法确认是否加载」） | 「新建站点」「重载 nginx」及其禁用态提示中的处理动作仍为 admin 入口 |
| A2 证书识别订正 | 证书列表「引用站点」数量为 0 的存量导入记录只读可见 | 删除该记录（certDelete） |
| B1 站点删除 / 移出管理 | 「来源」列；「已移出的站点 (N)」入口与只读弹窗（来源文件 / 域名 / 移出时间） | 删除站点强确认（含「同时把网站根目录移入回收站」开关——2026-11-30 用户裁决修订，与 ADR-021 一致）、移出管理、重新管理、移除预检（siteRemovePreview / siteDelete / siteUnmanage / siteManage）；Drawer 底部终点动作区不渲染；operList 整列不渲染 |
| C8 安全响应头 | Drawer「安全响应头」Card 只读状态 tag 与 nginx 继承规则说明 | 开关（siteSecurityHeaders）；无 NPopconfirm |

- **接口覆盖自检**：只读 Action 4 + 负空间 24 = api v3.0 全部 28 接口；无 readonly 专属接口、无虚构接口。
- **路由与菜单**：零变化。

## 增量 v1.8（2026-12-21）：v0.8.1 B3——只读视角的同步

> 依据 prd-site-mgmt.md v1.6 4.12 节 FR-40~46、⚠️A26~A29（设计默认待复核）、FL v1.7 与 api-site-mgmt.md v3.6；与 admin 文档 v1.8 对照。本节是权威增量；第 1~5、7~9 节已同步。**ADR-041** 为设计默认、待用户复核。

| 条目 | 只读可见 | 只读负空间 |
|------|---------|-----------|
| 多 Web 服务器 | 「Web 服务器」列（nginx / Apache / Caddy 标签）；状态区后端探测摘要（可用/不可用 + 原因 tooltip）；后端空态三态同 admin；Apache/Caddy 站点适用 Card 与灰态同 admin；Drawer 标题 Web 服务器 tag | 新建站点弹窗（Web 服务器选择 / 类型过滤）为 siteCreate 负空间；不支持能力入口（源码编辑 / 编辑 / 日志 / 安全头 / TLS 等）按能力矩阵隐藏或灰态 |
| 安全响应头逐项（v1.4 修订） | Drawer「安全响应头」Card 逐项只读：四项启用/未启用 tag + 当前取值 + `managed=false` 且有值时「手工配置」tag + 固定说明 | 四项开关、取值编辑控件与「保存安全响应头」（siteSecurityHeaders 负空间）；legacy 与 items 写模式均不可达 |
| TLS 与 OCSP | Drawer「TLS 与 OCSP」Card 只读：TLS 版本（附配置来源说明）、套件预设或配置文件自定义原值、OCSP 装订状态摘要（verify / trusted_certificate / resolver）；未启用 HTTPS 只读提示；Apache/Caddy 灰态 | 协议复选、套件 NSelect、自定义字符串输入、OCSP NSwitch 与「保存 TLS 与 OCSP 设置」（siteTls 负空间）；SITE_027 / SITE_028 不可达 |
| 证书导出 | 「引用站点」tooltip 附 Web 服务器标注 | operList「导出证书」（certExport 负空间：含私钥材料取出，admin 专属；只读无操作列不渲染入口） |
| 未加载配置块迁移 | 加载提示文案与 `loaded=false` 标记只读可见（同 admin） | operList「更多 ▾ › 迁移到已加载目录」与迁移确认弹窗（siteMigrateConfig 负空间；只读无操作列不渲染） |

- **接口覆盖自检**：只读 Action 8 + 负空间 33 = 41 = api-site-mgmt.md v3.6 全部 36 接口 + 跨模块 5 接口；无 readonly 专属接口、无虚构接口。
- **状态管理 / 路由与菜单**：零变化；只读不加载 Monaco（TLS/安全头只读卡不使用编辑器）。
