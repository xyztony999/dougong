# PageSpec · site-mgmt · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.8 |
| 状态 | 稳定（**v1.8 增量 ⚠️A26~A29〔证书导出 / 安全响应头逐项自定义 / TLS 与 OCSP / Apache·Caddy 适配 / 未加载配置块迁移〕为设计默认、待用户复核——ADR-041**；v1.7 ⚠️A25 已随 v1.7 保留） |
| 最后更新 | 2026-12-21（**Gate 1 订正，不升版本**：W-05 Apache/Caddy 适配器「重载」文案统一改为「重启」（经既有 SysdGateway.RestartUnit，连接短暂中断）；I-04 `detail.tls` 非 nginx 或非 HTTPS 恒为 null（以是否为对象判断）；第 9 节 +Gate 1 订正行）；2026-12-21（v1.8 v0.8.1 B3 增量：证书导出 / 安全响应头逐项自定义 / TLS 版本·加密套件·OCSP 装订 / Apache·Caddy 多 Web 服务器适配 / 未加载配置块迁移——数据源升 api-site-mgmt.md v3.6 D-32~D-37 / prd-site-mgmt.md v1.6 4.12 节 FR-40~46 ⚠️A26~A29 / FL v1.7；ADR-041 设计默认待复核：①**Action 33→36（自有 +3）**：siteTls（POST /sites/site/tls）、siteMigrateConfig（POST /sites/site/migrate-config）、certExport（GET /sites/cert/export）；跨模块 5 Action 不变；②4.1 站点列表：+「Web 服务器」列、+ 后端探测摘要（webServers[]）、新建弹窗 + Web 服务器选择（默认 nginx；Apache/Caddy 仅静态/反代）、operList 更多 ▾ +「迁移到已加载目录」与迁移弹窗（SITE_031/032 原因映射）、加载提示补迁移入口说明、nginx 不可用但 Apache/Caddy 可用时的空态口径修订；③4.2 证书列表：operList +「导出证书」（ZIP 含私钥，NPopconfirm 提醒，CERT_011 原因映射）、引用站点 tooltip / 部署目标站点标注后端；④4.4 Drawer：**9 Card**（v1.7 8 + 「TLS 与 OCSP」Card：TLS 版本复选、套件预设/自定义、OCSP 开关与前置提示；SITE_027/028/029 映射）；安全响应头 Card 改为逐项自定义（四项逐项开关 + 值输入 + 保存，HSTS 需 HTTPS；legacy 兼容）；⑤Apache/Caddy 站点按能力矩阵隐藏/禁用不支持入口（源码编辑/基本编辑/日志/安全头/TLS/迁移/PHP 等）；⑥第 1 节错误处理 +SITE_027~032 / CERT_011 / AUTH_012 字段级；⑦第 3 节字典 +web_server / tls_protocol / tls_cipher_preset（10→13 Key）；⑧第 8 节检查 1/2/5 修订 + 第 20/21/22 项；readonly 同步见 readonly v1.8）；2026-12-21（**Gate 1 订正，不升版本**：W-03 4.5.2 补「就地新建 pool」入口链路与失败分支（内嵌表单复用 POST /sites/php-pools/create，携带当前所选 phpVersion；失败就地提示、建站表单保持打开且已填内容不丢、建站不自动提交；成功后自动选中；建站提交失败不回滚已建成 pool；已装版本为空不渲染入口），4.1 字段表同步；W-06 4.5.1 / 4.5.2 补 versionSourceAvailable=false 读取失败态；W-07 4.4 详情 Drawer 表补「PHP 版本」Card（8 Card）、第 8 节错误码范围改 SITE_001~026）；2026-12-21（v1.7 v0.8.1 B2 PHP-FPM pool 管理与站点 PHP 版本切换增量（数据源升 api-site-mgmt.md v3.5 D-28~D-31 / prd-site-mgmt.md v1.5 4.11 节 FR-35~39 ⚠️A25 / FL v1.6；ADR-038 设计默认待复核）：①新增 4.5「PHP-FPM pool 管理与站点 PHP 版本切换」——站点管理页工具栏「PHP-FPM pool」入口 → pool 管理 Drawer（按 PHP 版本分组的 pool 清单、新建 / 编辑 NModal、配置文件只读查看、删除强确认），站点详情 Drawer 新增「PHP 版本」Card（版本 · pool 读时推导呈现 + 切换 NSelect → sitePhpSwitch），新建 PHP 站点弹窗 pool 选择按版本分组（+phpVersion）；②**Action 28→33**（自有 +5：phpPoolsDetail / phpPoolCreate / phpPoolUpdate / phpPoolDelete / sitePhpSwitch；phpPoolsList 放开两角色并升级为完整清单；跨模块 5 Action 不变）；③**字典零新增**（pool pm 取值 / managed 等不入字典）；④第 1 节错误处理 +SITE_021~026 与 SITE_009 语义扩展、AUTH_012 字段级；⑤第 8 节检查 1/2/5/13 修订 +第 19 项；**路由不变**）；2026-12-01（v1.6 面板证书生命周期增量（数据源 api-site-mgmt.md v3.2 + api-panel-core.md v3.4 D-P26，输入 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F3~F5）：证书页顶部 +「面板访问证书」卡（来源 / 覆盖域名 / 有效期 / 与当前绑定域名是否相符 / 当前 HTTPS 模式与待重启；操作含「为当前域名申请」「安装已有证书」「从面板解除」——跨模块消费 panel-core 接口）；证书行 +「已安装到面板」标识与「安装到面板」「从面板解除」行操作（cert/list 条目 +installedOnPanel 指纹比对；面板解除不再走按站点寻址的「解除部署」，CERT_006 面板场景订正）；**跨模块 Action +5**（panelCertStatus / panelConfigDetail / panelCertRequest / panelCertDeploy / panelCertDetach，本模块自有 28 Action 零变化）） |
| 用户类型 | admin |
| 唯一数据源 | 02-detailed/api/api-site-mgmt.md **v3.6**（本模块接口；v1.8 起）；「面板访问证书」卡与行操作另消费 02-detailed/api/api-panel-core.md v3.4（跨模块，见第 2 节注） |
| 组件体系 | Vue 3 + Naive UI（knowledge/architecture-choices 栈版本表；不使用 vue3-engine 栈 Scm* 组件）；Monaco Editor（nginx 语法高亮，idea.md §5.3 选型） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-site-mgmt.md **v3.6 D-01~D-37**；v1.6 面板访问证书卡另依据 api-panel-core.md v3.4 D-P26 与 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F3~F5；**v1.8 依据 ADR-041（⚠️A26~A29 设计默认待复核）与 api v3.6 4.1.4/4.2.4/4.2.5**）+ ADR-018/024 + FL v1.7 + PRD v1.6 FR-01~46 + d0-clarification-v0.7-iteration-2026-11-30.md A1/A2/B1/C8 + d0-clarification-v081-2026-12-20.md §1.1 第 8 项推导，标注于各节；v1.4 强确认沿 app-mgmt 删除先例（两段警示 + 输入锁定，⚠️A5/D-07） |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | site-mgmt（域前缀 /sites） | api 3.1 |
| 业务类型 | master_data 子形态 + 工具动作混合（certificate：数据生命周期六状态机 ADR-024；site：配置投影 + 运维动作集合） | 分册 2.1 判据；api 1.4 功能类型判定 |
| 页面类型 | site-list = **hybrid**（列表 + 详情 Drawer 多区块组合 + 日志 Tab）；cert-list = config；site-source = **code**（Monaco 第三方组件深度集成）——v1.8 页面类型不变（新功能全部落在既有页与 Drawer/弹窗内） | 分册 2.2；service-mgmt Drawer 先例、file-manager edit 页先例 |
| UI 框架 | Naive UI（NDataTable/NForm/NModal/NPopconfirm/NTabs/NDrawer/NAlert/NTag/NSwitch/NInput/NCheckbox/NSelect/NRadioGroup）+ Monaco Editor | 栈版本表 |
| 状态管理 | Pinia：sitesStore（列表投影缓存/generatedAt/刷新/配置加载目录结论/已移出站点清单；**v1.8：webServers 后端探测缓存、迁移弹窗在途态**）、certsStore（**v1.8：导出在途态**）、枚举常量 store；Drawer 内 TLS/安全响应头条目态为组件局部（按 detail 重载，不入 store） | 栈版本表 |
| 错误处理 | 统一拦截器按 api 3.4 code 分流：AUTH_001/002→跳登录、AUTH_003→提示刷新、AUTH_008→边界原因提示（ADR-018）、**AUTH_012→字段级提示（v1.8：TLS protocols / cipherPreset / cipherString 白名单、安全头 items[].name/value、limit 等，优先 data.fields[].message）**；SITE_002→提示刷新列表、SITE_003→回滚 diff 弹窗（配置已回滚）、SITE_004→「配置已保存但重载失败」+output、SITE_010→基线冲突弹窗、SITE_011→日志空态、SITE_012→空态引导、SITE_013→「快照失败未做修改」、CERT_002→状态提示、CERT_003→引导复用部署、CERT_004→失败原因展示（certRenew 失败附迁移后状态呈现）、CERT_005→引用站点清单引导解除、CERT_008→PEM 非法提示（替换证书文件弹窗内联）。**v1.4 新增码**：SITE_015→「该站点未启用 HTTPS，无法开启安全响应头」（安全响应头区块内联提示）；SITE_016→「面板创建的站点请使用删除，存量导入的站点请使用移出管理」+ 刷新列表（站点来源可能已变化）；SITE_017→删除弹窗内列出同一配置文件里的其他站点 + 「去源码编辑拆分」引导，不可继续删除；SITE_018→删除弹窗内说明网站根目录未能移入回收站的原因（优先呈现 data.message；此时配置文件未删除、站点仍在），弹窗保持打开并刷新预检；SITE_019→移出管理确认框内列出仍部署着的面板证书 + 「去证书页解除部署」引导，不可继续移出；SITE_020→「新建站点」按钮禁用并提示「nginx 没有加载任何可用于写入站点配置的目录」（处理方法同 4.1 加载提示）。**v1.7 新增 / 扩展码（4.5）**：SITE_009（语义扩展 data +phpVersion / pool）→「该 PHP 版本下没有这个 pool」并刷新 pool 清单；SITE_021→「该 pool 不是面板创建的，请在服务器上的配置文件中手动处理」（存量 pool 不渲染编辑 / 删除入口，正常界面不可达）；SITE_022→删除 pool 弹窗内列出引用站点 +「请先在站点详情切换 PHP 版本 / pool」引导，不可继续删除；SITE_023→「pool 配置未能保存，已恢复为保存前的内容」+ 检测输出（data.errors[] / data.diff）或提示 reason（pool_dir_missing / test_binary_missing / backup_failed）；SITE_024→「配置已保存，但 PHP-FPM 服务未能重启」+「到环境管理重启 PHP-FPM」入口（配置保留，与 SITE_004 同语义）；SITE_025→「该 PHP 版本未安装，请先到环境管理安装该版本」（切换目标版本下拉只列已装版本，正常界面不可达；读契约失败同码）；SITE_026→「该站点没有使用 PHP-FPM，无需切换 PHP 版本」（非 PHP 站点不渲染「PHP 版本」Card）；AUTH_012→字段级提示（pool 名格式 / 保留名 www / 同名文件已存在、运行用户 / 组不存在、进程数组合越界、限额格式或 post_max_size < upload_max_filesize）。**v1.8 新增码（4.1/4.2/4.4 承载）**：SITE_027→TLS Card 内联「该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订」（data.reason=no_https；TLS 表单保存回弹/OCSP 开关回弹）；SITE_028→OCSP 开关旁内联原因（按 data.reason：no_certificate=「该站点未配置证书」/ cert_unreadable=「证书文件不可读或无法解析」/ chain_incomplete=「证书文件未包含完整证书链（至少需要证书与签发者两张）」/ no_resolver=「未找到可用的 DNS 服务器，无法开启 OCSP 装订」；data.hint 有则优先），开关回弹；SITE_029→「当前 Web 服务器（{data.backend}）不支持该功能」（正常 UI 按能力矩阵隐藏/禁用入口，兜底提示，data.capability 仅调试用不展示）；SITE_030→建站弹窗后端选项禁用并 tooltip 原因；兜底 error「所选 Web 服务器不可用」+ 刷新列表重算后端状态；SITE_031→迁移弹窗内联原因（按 data.reason：unsupported_backend=「该站点不是 nginx 站点，不支持迁移」/ coverage_not_ok=「nginx 配置加载情况未能完整确认，请先处理列表上方的加载提示」/ already_loaded=「该站点的配置文件已被 nginx 加载，无需迁移」/ panel_owned=「这是面板自有的配置文件，不能迁移」/ file_shared=「配置文件内还包含其他站点，请先到源码编辑拆分：{otherSites}」/ no_writable_dir=「没有找到已被 nginx 加载且可写入的目录，请先在主配置 {mainConf} 的 http 段加入站点目录 include」/ same_dir=「站点已经在可加载的目录内，无需迁移」/ target_exists=「目标目录已存在同名文件 {toFile}，请先处理」）；SITE_032→「迁移失败」+ 按 reason：move_failed=「配置文件移动失败，原配置仍在原位置」/ rollback_failed=「迁移校验失败且无法把文件移回原位置，请立即手动检查（原位置 {fromFile}、新位置 {toFile}）」；SITE_003→共用回滚 diff 弹窗（迁移场景：文件已恢复原位置，站点仍在原位置）；SITE_004→「配置文件已迁移到新位置，但 nginx 重载失败」+ data.output + 保留新位置 + 「重载 nginx」按钮（data.newSiteId 提示列表刷新后生效）；CERT_011→导出失败 error 按 data.reason：acme_material_missing=「找不到证书或私钥文件，无法导出」/ imported_key_missing=「未在引用该证书的站点配置中找到私钥文件，无法导出」/ read_failed=「证书材料读取失败（文件不可读或超过 1MiB），无法导出」 | api 3.4 错误码表（v3.6） |

**7 项交互确认**（headless 推导，逐项落点）：① 模块元信息见本节；② 查询条件见 4.1/4.2（仅 API 真实查询参数，不虚构关键字搜索）；③ 表格列见 4.1/4.2；④ operList 见 4.1/4.2；⑤ 表单分组见 4.1 新建弹窗、4.1 删除强确认弹窗与 4.4 Drawer Card；⑥ 详情 Card 见 4.4（证书详情为行内 Modal，api 无证书详情接口——不虚构）；⑦ 页面类型覆盖：site-source=code（Monaco）、site-list=hybrid（Drawer 多区块+日志 Tab+多个确认弹窗），cert-list 维持 config。**v1.4 确认要点**：站点行内按来源只提供一个终点动作（面板创建→删除，存量导入→移出管理），不并列两个入口；「已移出的站点」入口对两角色可见（清单属查看类）；安全响应头开关放在站点详情而非列表行内（需按 server 块操作并阅读 nginx 继承规则提示）。

## 第 2 节 Action 定义（与 API 一一对应）

| Action | 方法 | 路径 | 页面 | 权限 | CSRF |
|--------|------|------|------|------|------|
| siteList | GET | /sites/site/list | site-list | admin+readonly | — |
| siteDetail | GET | /sites/site/detail | site-list（详情 Drawer） | admin+readonly | — |
| siteCreate | POST | /sites/site/create | site-list（新建弹窗） | admin | ✓ |
| siteUpdate | POST | /sites/site/update | site-list（Drawer 基本信息 Card 编辑态） | admin | ✓ |
| proxyUpdate | POST | /sites/proxy/update | site-list（Drawer 反代 Card 编辑态） | admin | ✓ |
| siteSource | GET | /sites/site/source | site-source | admin | — |
| siteSourceSave | POST | /sites/site/source-save | site-source | admin | ✓ |
| siteEnable | POST | /sites/site/enable | site-list（operList + Drawer 顶部开关） | admin | ✓ |
| siteDisable | POST | /sites/site/disable | site-list（operList + Drawer 顶部开关） | admin | ✓ |
| siteRemovePreview | GET | /sites/site/remove-preview | site-list（删除弹窗 / 移出管理确认框打开时自动预检；v1.4 新增） | admin | — |
| siteDelete | POST | /sites/site/delete | site-list（删除强确认弹窗；v1.4 新增） | admin | ✓ |
| siteUnmanage | POST | /sites/site/unmanage | site-list（移出管理确认框；v1.4 新增） | admin | ✓ |
| siteManage | POST | /sites/site/manage | site-list（已移出的站点弹窗「重新管理」；v1.4 新增） | admin | ✓ |
| siteSecurityHeaders | POST | /sites/site/security-headers | site-list（Drawer 安全响应头 Card 逐项编辑保存；v1.4 新增，v1.8 扩 items 模式） | admin | ✓ |
| siteTls（v1.8） | POST | /sites/site/tls | site-list（Drawer「TLS 与 OCSP」Card 保存；v1.8 新增） | admin | ✓ |
| siteMigrateConfig（v1.8） | POST | /sites/site/migrate-config | site-list（operList 更多 ▾「迁移到已加载目录」确认弹窗；v1.8 新增） | admin | ✓ |
| logTail | GET | /sites/log/tail | site-list（Drawer 日志 Card Tab） | admin+readonly | — |
| nginxReload | POST | /sites/nginx/reload | site-list 工具栏 | admin | ✓ |
| phpPoolsList | GET | /sites/php-pools/list | site-list（新建弹窗 pool 选择数据源；v1.7：pool 管理 Drawer 与站点详情「PHP 版本」Card 版本 / pool 选择数据源；放开两角色） | admin+readonly（v1.7） | — |
| phpPoolsDetail | GET | /sites/php-pools/detail | site-list（pool 管理 Drawer 「查看配置文件」；v1.7 新增） | admin+readonly | — |
| phpPoolCreate | POST | /sites/php-pools/create | site-list（pool 管理 Drawer「新建 pool」NModal；v1.7 新增） | admin | ✓ |
| phpPoolUpdate | POST | /sites/php-pools/update | site-list（pool 管理 Drawer 行内「编辑」NModal；v1.7 新增） | admin | ✓ |
| phpPoolDelete | POST | /sites/php-pools/delete | site-list（pool 管理 Drawer 行内「删除」强确认；v1.7 新增） | admin | ✓ |
| sitePhpSwitch | POST | /sites/site/php-switch | site-list（详情 Drawer「PHP 版本」Card 切换；v1.7 新增） | admin | ✓ |
| certList | GET | /sites/cert/list | cert-list | admin+readonly | — |
| certRequest | POST | /sites/cert/request | cert-list（申请弹窗） | admin | ✓ |
| certDeploy | POST | /sites/cert/deploy | cert-list（部署弹窗） | admin | ✓ |
| certUndeploy | POST | /sites/cert/undeploy | cert-list（解除部署弹窗） | admin | ✓ |
| certRetryRenewal | POST | /sites/cert/retry-renewal | cert-list operList（v1.1 起由「更新证书」统一承载，本 Action 保留兼容不再渲染独立按钮） | admin | ✓ |
| certRenew | POST | /sites/cert/renew | cert-list operList「更新证书」（v1.1 新增） | admin | ✓ |
| certReplace | POST | /sites/cert/replace | cert-list operList「替换证书文件」（v1.1 新增，imported 行） | admin | ✓ |
| certDelete | POST | /sites/cert/delete | cert-list operList | admin | ✓ |
| certExport（v1.8） | GET | /sites/cert/export | cert-list operList「导出证书」（v1.8 新增） | admin | —（GET） |
| dnsCredList | GET | /sites/dns-credential/list | cert-list（DNS 凭证管理弹窗） | admin | — |
| dnsCredCreate | POST | /sites/dns-credential/create | cert-list（DNS 凭证管理弹窗） | admin | ✓ |
| dnsCredDelete | POST | /sites/dns-credential/delete | cert-list（DNS 凭证管理弹窗） | admin | ✓ |
| panelCertStatus | GET | /panel/cert/status | cert-list「面板访问证书」卡（v1.6 新增，跨模块=panel-core） | admin+readonly | — |
| panelConfigDetail | GET | /panel/config/detail | cert-list「面板访问证书」卡（https 组：当前模式 / 启动时模式 / 待重启；v1.6 新增，跨模块=panel-core） | admin+readonly | — |
| panelCertRequest | POST | /panel/cert/request | cert-list「面板访问证书」卡「为当前域名申请」（v1.6 新增，跨模块=panel-core） | admin | ✓ |
| panelCertDeploy | POST | /panel/cert/deploy | cert-list 行操作「安装到面板」与卡「安装已有证书」（v1.6 新增，跨模块=panel-core） | admin | ✓ |
| panelCertDetach | POST | /panel/cert/detach | cert-list 行操作「从面板解除」与卡内按钮（v1.6 新增，跨模块=panel-core） | admin | ✓ |

> S7 一致性：28 Action 与 api-site-mgmt.md v3.2 28 接口一一对应（无未覆盖接口、无虚构接口；cert/request 单接口覆盖三挑战方式——challenge 参数区分；certRetryRenewal 前端不再渲染独立按钮由 certRenew 统一承载、Action 与契约保留；v1.4 新增 siteRemovePreview/siteDelete/siteUnmanage/siteManage/siteSecurityHeaders 五项——site/list 响应扩展〔coverage / unmanagedItems / 条目 origin·legacy·siteType·loaded〕与 site/detail 扩展〔securityHeaders〕不新增 Action；**v1.6：cert/list 条目 +installedOnPanel 不新增 Action**）。**v1.7：自有 Action 28→33**（+phpPoolsDetail / phpPoolCreate / phpPoolUpdate / phpPoolDelete / sitePhpSwitch）——与 api-site-mgmt.md v3.5 33 接口一一对应；phpPoolsList 放开为两角色并升级为按版本分组的完整清单；list/detail 条目 +phpVersion / phpPool（读时推导）与 site/create +phpVersion 不新增 Action。**v1.6 跨模块 Action +5**（panelCertStatus / panelConfigDetail / panelCertRequest / panelCertDeploy / panelCertDetach）——与 api-panel-core.md v3.4 接口一一对应（其一接口多页面消费：panel-core 设置页 PageSpec 另有同名 Action，属不同页面实例），页面只消费、不复制实现（D0 §4）。**v1.8：自有 Action 33→36**（+siteTls / siteMigrateConfig / certExport）——与 api-site-mgmt.md v3.6 **36 接口一一对应**（S7 36/36）；site/list·detail +webServer/tls/securityHeaders.items[]、site/create +webServer?、security-headers 扩 items 模式、cert/list referencedSites +webServer、cert/deploy·undeploy 后端分派不新增 Action（additive）；跨模块 5 Action 不变；**总 Action 41 = 自有 36 + 跨模块 5**。

## 第 3 节 字典 Key 清单

| Key | 取值（=01-solution/04-business-enum.md 定稿） | 用途 |
|-----|--------------------------------------------|------|
| site_type | static / php_fpm / reverse_proxy | 新建弹窗 type 选择（条件显隐驱动） |
| site_enabled | enabled / disabled | 站点启停列 + 筛选（colorTag） |
| cert_source | acme / imported | 证书来源列 + 筛选 |
| acme_challenge | http_01 / tls_alpn / dns_01 | 申请弹窗挑战方式选择 + 证书 challenge 列（dns_01 为 v1.2 扩值 ⚠️A20） |
| dns_provider | cloudflare / aliyun / dnspod | DNS 凭证管理弹窗（v1.2 新增：服务商选择驱动凭据表单形态） |
| cert_status | pending / valid / expiring_soon / expired / renew_failed | 证书状态列 + 筛选（colorTag）+ 站点列表证书状态列 |
| site_log_type | access / error | Drawer 日志 Card Tab |
| panel_role | admin / readonly | 角色判断（按钮可见性） |
| site_origin | panel / existing | 站点来源列（v1.4 新增）：面板创建 / 存量导入；驱动行内终点动作二选一（panel→删除，existing→移出管理）与删除/移出弹窗形态 |
| include_coverage_status | ok / partial / unknown | 配置加载目录检测结论（v1.4 新增）：coverage.status 驱动列表上方提示的形态与文案 |
| web_server（v1.8） | nginx / apache / caddy | 站点列表「Web 服务器」列、新建弹窗后端选择、后端探测摘要（webServers[]）、能力矩阵判定（前端按 capabilities 决定入口渲染；取值逐字对齐 api 3.4 枚举 web_server） |
| tls_protocol（v1.8） | tls12 / tls13 | Drawer「TLS 与 OCSP」Card TLS 版本复选（展示名 TLS 1.2 / TLS 1.3；按 tls12 在前固定序） |
| tls_cipher_preset（v1.8） | default / modern / intermediate / custom | Drawer「TLS 与 OCSP」Card 加密套件预设 NSelect（default=默认不指定 / modern=现代 / intermediate=兼容 / custom=自定义套件字符串） |

**数据源规范偏差声明**：不实现 `POST /{domain}/dict/batch`（分册 3.6）——面板单机、枚举全部固定值（**v1.8 共 13 个字典 Key**），字典由前端 TS 常量提供（从 04-business-enum.md 定稿值生成 `enums.ts`，单一事实源；account-auth/monitoring/service-mgmt/file-manager 同偏差先例）。此偏差为设计决策，待 Gate 1 复核。**v1.4 注**：site_origin 与 include_coverage_status 为本轮新增枚举，已入池（04-business-enum.md），`enums.ts` 据此生成；取值以 api-site-mgmt.md 3.4 为准。**v1.8 注**：web_server / tls_protocol / tls_cipher_preset 为本轮新增枚举，已入池（04-business-enum.md）；`capabilities` 能力键、TlsState.protocolsSource（panel/config/default）等为编译期取值 / 推导态，不入字典。

**状态颜色方案**（分册 3.1 语义映射）：

| Key::值 | 颜色 |
|---------|------|
| site_enabled::enabled | green |
| site_enabled::disabled | gray |
| cert_status::pending | blue（进行中） |
| cert_status::valid | green |
| cert_status::expiring_soon | orange（临近异常） |
| cert_status::expired | red |
| cert_status::renew_failed | red |
| cert_source::acme | blue |
| cert_source::imported | gray |
| site_origin::panel | blue |
| site_origin::existing | gray |
| include_coverage_status::ok | green |
| include_coverage_status::partial | orange |
| include_coverage_status::unknown | orange |
| 布尔 nginxAvailable / truncated / loaded | false=orange / true=gray；loaded=null 不渲染标签 |
| securityHeaders.enabled | true=green / false=gray（panelManaged=false 且 enabled=true 时标签后缀「手工配置」） |
| web_server::nginx / apache / caddy（v1.8） | nginx=blue（文案「nginx」）/ apache=orange（「Apache」）/ caddy=green（「Caddy」） |
| 布尔 TLS 状态（v1.8）：ocspStapling.enabled / tls.supported | true=green / false=gray；tls.supported=false（非 nginx）时整 Card 呈现「当前 Web 服务器不支持 TLS 与 OCSP 设置」gray 态，不渲染标签组 |

## 第 4 节 列表页

### 4.1 站点管理（site-list，hybrid）— 路由 /sites

**权限**：admin+readonly 可见（ADR-018 全可看 + D0 口径）；全部变更按钮 admin 专属。

**空态与全局提示**（api D-01/D-15/D-03；v1.4 +D-22/D-23/D-26）：

- **后端可用性空态（v1.8 修订，api D-35 / webServers）**：以 `webServers[]`（nginx/apache/caddy 三后端实时探测）替代单一 nginxAvailable 判定——（a）**全部后端 `available=false`**（如 `nginxAvailable=false` 且 Apache/Caddy 均不可用）→ 页面渲染空态引导卡「未检出可用的 Web 服务器（nginx / Apache / Caddy），无可接管站点」+ 说明文案（各后端 reason 映射：binary_missing=未找到可执行文件 / config_root_missing=配置目录不存在 / fragment_dir_not_included=主配置未包含面板片段目录）；隐藏工具栏与筛选区（R-15 发现哲学：无对象不虚构列表）；配置加载目录结论（coverage）仍随响应返回、其提示条照常显示；「已移出的站点」入口照常可见。（b）**nginx 不可用但 Apache/Caddy 至少一个可用** → **不渲染整页空态**：列表照常展示可用后端的站点；顶部 NAlert info（可关闭）「未检出 nginx：nginx 站点暂不可查看与管理，nginx 专属功能不可用；Apache/Caddy 站点可正常管理」（nginx 专属提示条 coverage 照常按规则显示）。（c）**nginx 可用** → 维持 v1.4 行为；`webServers` 中 Apache/Caddy 状态在状态区后端摘要呈现（见下）。
- `duplicates[]` 非空：列表上方 NAlert warning——「检测到同域名多文件重复定义：{serverNames}（{files[]}）；面板已按消重优先级（sites-enabled > conf.d > vhost.d）登记写回落点，重复定义未被修改」（api D-03，接管不破坏口径）。
- **配置加载目录提示（v1.4，两角色可见，api D-22 / coverage）**——按优先级只渲染命中的第一条（后条让位于前条），文案用自然语言、给出处理方法：

  | 触发条件 | 组件与文案 | 处理方法文案 |
  |----------|-----------|-------------|
  | `coverage.status=ok` 且存在 `items[].loaded=false` | NAlert warning：「有 {n} 个站点的配置文件所在目录没有被 nginx 加载，修改后不会生效：{前 3 个主域名}…（其余在行内标记）」 | 「nginx 当前加载的站点目录：{coverage.dirs 中 loaded=true 的目录}。请在 nginx 配置文件（{mainConf}）的 http 段加入对 {未加载目录} 的 include，或把站点配置文件移动到已加载的目录。**v1.8：单站点独占文件也可在行操作『更多 ▾ › 迁移到已加载目录』一键迁移（D-36）**」 |
  | `coverage.status=ok` 且 `coverage.writableDir=null` | NAlert error：「nginx 没有加载任何可用于写入站点配置的目录，暂时无法新建站点」；`新建站点` 按钮禁用（tooltip 同文案） | 「请在 {mainConf} 的 http 段加入一行，例如 `include /etc/nginx/conf.d/*.conf;`（目录取面板管理的三个目录之一），保存后点刷新」 |
  | `coverage.status=partial` | NAlert warning：「未能完整读取 nginx 的配置引用，加载情况可能不准」+ coverage.reason（服务端给定的自然语言原因） | 「请检查 {mainConf} 中 include 指向的文件是否可读；新建站点将写入：{writableDir}」 |
  | `coverage.status=unknown` | NAlert warning：「无法读取 nginx 主配置（{mainConf}），无法确认面板管理的目录是否被加载」 | 「新建站点时将按默认顺序（sites-enabled > conf.d > vhost.d）选择目录，请确认该目录已被 nginx 加载；并检查配置文件路径与读取权限」 |
  | `coverage.fallback=true`（status≠ok 且已回退） | 并入上两条提示的末句，不单独渲染 | — |
  | `coverage.otherLoadedDirs` 非空 | NAlert info（可关闭）：「nginx 还加载了面板管理范围之外的站点配置目录：{dirs}；这些目录中的站点不会出现在面板里」 | 「如需在面板中管理，请把站点配置放入面板管理的目录」 |

- 行内标记：`loaded=false` 的站点在主域名后置 orange NTag「未被 nginx 加载」；`loaded=null` 置 gray NTag「无法确认是否加载」；`loaded=true` 不渲染（避免整列噪音）；**v1.8：仅 nginx 站点有加载标记（Apache/Caddy 面板片段恒 loaded=true，不渲染标记）；loaded=false 的 nginx 行在操作列「更多 ▾」内出现『迁移到已加载目录』（见 operList / 迁移弹窗）**。
- **多 Web 服务器（v1.8，D-35，⚠️A26）**：列表 items 条目 +`webServer`（nginx / apache / caddy），表格新增「Web 服务器」列（第 3 节颜色）；`webServers[]` 后端状态在状态区以摘要标签呈现（见下）。**能力矩阵按后端约束入口**：nginx 全能力；**Apache/Caddy 站点**（面板创建片段）可：查看、启停、反代参数编辑、证书部署 / 解除、删除、迁移不适用、重启（服务重启经既有 SysdGateway.RestartUnit，连接短暂中断；graceful reload 列二期）；**不渲染 / 不支持**：源码编辑（路由入口不渲染）、基本信息编辑（Drawer 基本信息 Card 无「编辑」）、日志 Tab（日志 Card 显示「当前 Web 服务器不支持查看日志」灰态）、安全响应头 Card（「当前 Web 服务器不支持安全响应头设置」灰态、无开关/无保存）、TLS 与 OCSP Card（同灰态）、PHP 版本 Card（非 PHP 站点整 Card 不渲染）、新建时 `type=php_fpm` 选项禁用并提示「当前 Web 服务器不支持 PHP 站点」（SITE_029 兜底）。后端返回 SITE_029 时按第 1 节统一提示并刷新列表。
- 列表数据为当次扫描投影（generatedAt 展示于工具栏右侧「扫描于 HH:mm:ss」+ 手动刷新按钮——刷新即重新 siteList，D-01 无缓存口径；配置加载结论随每次刷新重新计算）。
- 面板自有的非站点配置（如数据库工具的入口配置）不出现在列表中（api D-23），无需提示。

**查询条件**（对应 api site/list query 唯一参数，诚实不虚构）：

| 条件 | 字段 | 组件 | 查询方式 |
|------|------|------|---------|
| 启停状态 | enabled | NSelect（site_enabled，含「全部」清空项） | eq |

**表格列**（NDataTable，列顺序按分册 3.1）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 序号 | — | index | 60 | — |
| 主域名 | serverNames[0] | link | 200 fixed:left | 点击打开详情 Drawer（分册：详情不入 operList）；v1.1 行=聚合条目（同源文件同域名多块合并，⚠️A18/D-17）；v1.4：loaded=false/null 时域名后置加载标记 tag（见全局提示） |
| 全部域名 | serverNames | text | 200 | 逗号拼接，NTooltip 全集（多域名时） |
| 监听 | listen | text | 140 | 组内合并去重呈现（如 `80 / 443 ssl`，D-17）；行展开块清单见 blocks 呈现 |
| Web 服务器（v1.8） | webServer | dict web_server | 110 | colorTag：nginx（蓝）/ Apache（橙）/ Caddy（绿）；Apache/Caddy 面板片段站点在证书列/启停/反代等可用能力与 nginx 一致；不可用后端不会出条目 |
| 根目录 | root | text | 180 | NTooltip 长路径 |
| 证书 | certStatus（+certRef tooltip） | dict cert_status | 120 | colorTag；null=「无引用」gray tag；有引用未纳管=「未纳管」orange tag（certId 缺失时，D-11 推导） |
| 反代上游 | proxy.upstream | text | 180 | 非反代站点「—」；仅首个反代段（api D-03 口径） |
| 启停 | enabled | dict site_enabled | 90 | colorTag（聚合=任一块生效，D-17） |
| 来源 | origin | dict site_origin | 120 | v1.4 新增：colorTag「面板创建」/「存量导入」；legacy=true 时并列 gray 边框 tag「旧版建站」（NTooltip「该站点由早期版本的面板创建，配置文件中没有面板标记」）；NTooltip 另显示站点类型文案（siteType：静态站点 / PHP-FPM 站点 / 反向代理站点；null=不显示） |
| 来源文件 | sourceFile | text | 200 | NTooltip 全路径（⚠️A13 消重落点呈现） |
| 操作 | — | action | 280 fixed:right | operList（v1.8 宽度 260→280，容纳「更多 ▾」新增项） |

**工具栏**（admin only；readonly 整体隐藏）：`新建站点`（NButton primary；`coverage.status=ok` 且 `writableDir=null` 时禁用并以 NTooltip 说明原因与处理方法，api SITE_020 前置呈现）· `重载 nginx`（NPopconfirm：「将平滑重载 nginx 使配置生效」→ nginxReload；SITE_004 → 错误弹窗展示 data.output 并提示检查环境后重试，D-05 配置已保留语义）。

**状态区**（两角色可见，位于工具栏右侧 / readonly 视图下为列表右上角）：「扫描于 HH:mm:ss」+ `刷新` 按钮 · 配置加载目录检测状态 tag（include_coverage_status：ok=green「配置目录正常」/ partial=orange「加载情况可能不准」/ unknown=orange「无法读取 nginx 主配置」，NTooltip 展示 coverage 摘要：主配置路径、各目录被加载/可放入新配置）· **v1.8 后端探测摘要**：三枚小 tag（按 webServers 固定序 nginx / Apache / Caddy）——`available=true` → 对应 web_server 颜色的短名 tag（NTooltip「{version} · 配置根 {configRoot}」）；`available=false` → gray 短名 tag + 后缀「不可用」+ NTooltip 原因（reason 映射：binary_missing=未找到可执行文件 / config_root_missing=配置目录不存在 / fragment_dir_not_included=主配置未包含面板片段目录 / 其他原样）+ 处置提示（如「请检查 sites.apache_bin / sites.caddy_bin 配置或安装对应服务」）；摘要随每次 siteList 实时更新 · `已移出的站点 (N)` 文字按钮（N=unmanagedItems.length，N=0 时不渲染；点击打开 4.1「已移出的站点」弹窗）。

**聚合条目呈现（v1.1，⚠️A18/D-17）**：列表 items 为聚合条目（无顶层 siteId）；行操作寻址经 blocks[]——单块条目（blocks 长度 1）操作直接作用该块；多块条目：行首展开箭头展开块清单（siteId/listen/enabled/证书引用级明细），「启用/停用」为组级语义（对 blocks 顺序逐块调用，全部完成后刷新列表，任一失败如实提示并停止后续）；「源码编辑」取组内首块 siteId（编辑对象为整个 sourceFile，天然覆盖全组）；「日志/详情」经 Drawer（详情 Drawer 顶部呈现块清单 Card，块级定位单块详情）；blocks[].siteId 集合为空不可能（聚合键要求 ≥1 块）。证书列=组内最优状态（valid>expiring_soon>renew_failed>expired>无，443/ssl 块优先），块级差异经展开行如实呈现。

**operList**（按钮可见性 = role===admin，readonly 整列隐藏；启用/停用按行当前 enabled 二选一渲染，组级语义见聚合条目呈现）：

| 按钮 | Action | 交互 |
|------|--------|------|
| 启用 / 停用 | siteEnable / siteDisable | NPopconfirm（停用文案含「保留配置与证书引用，停用≠删除」OUT-6）→ 成功后刷新列表 + toast；SITE_003 回滚 diff 弹窗（见下） |
| 源码编辑 | —（路由跳转） | router.push `/sites/{siteId}/source`（Monaco 页，4.3） |
| 日志 | logTail | 打开详情 Drawer 并定位日志 Card Tab（便捷入口；数据加载同 Drawer 日志 Card） |
| 更多 ▾ | siteRemovePreview → siteDelete / siteUnmanage；**siteMigrateConfig（v1.8）** | v1.4 新增：操作列内联按钮已 3 个，终点动作折叠进 n-dropdown「更多」，**按站点来源只渲染一项**——origin=panel →「删除站点」（error 色）；origin=existing →「移出管理」；点击仅打开对应弹窗（入口按钮不自带执行，确认类按钮不得自带执行），弹窗打开时调用 siteRemovePreview 渲染预检结论。**v1.8：nginx 且 `loaded=false` 的行在「更多 ▾」内额外渲染一项「迁移到已加载目录」**（置于终点动作上方，分隔线隔开；点击打开迁移确认弹窗，见下；loaded≠false 的行不渲染；Apache/Caddy 站点不渲染） |

**删除站点强确认**（v1.4；NModal 两段警示 + 输入锁定，沿 app-mgmt 删除先例 ⚠️A5/D-07；仅 origin=panel 行可用；api D-25；**2026-11-30 用户裁决修订**：网站根目录改为「移入回收站」，与 ADR-021 一致）：

- **触发 → 弹窗 → Action → 接口**：operList「更多 ▾ › 删除站点」或详情 Drawer 底部「删除站点」→ 打开 NModal「删除站点 {主域名}」并调用 siteRemovePreview（GET /sites/site/remove-preview）→ 预检返回前按钮区显示 loading；→ 用户输入主域名解锁 → 点「确认删除」→ siteDelete（POST /sites/site/delete `{siteId, trashRoot}`）→ 成功关闭弹窗、按结果呈现（见下）、刷新 siteList。
- **警示一**（NAlert warning）：「将删除配置文件 {sourceFile} 并重载 nginx，站点 {主域名} 将立即无法访问。证书的部署关系会一并解除，证书本身保留。」
- **警示二**（范围开关，默认关）：NSwitch「同时把网站根目录 {root} 移入回收站」；开关下方说明「网站根目录（含全部内容）将移入文件管理的回收站，之后可在文件管理的回收站中还原；若网站根目录不在文件管理的管理范围内，还原前需要先在那里调整管理范围」。`rootTrashable=false` 时开关禁用，并直接显示 `rootTrashableMessage`（服务端给出的人话原因，可直接呈现）；`root` 为 null（站点没有根目录）同样禁用。预检不通过只禁用这个开关，不影响「只删配置」——「确认删除」仍可用。文案统一为「可还原」口径，不使用表示永久销毁的措辞。
  - 兜底文案（rootTrashableMessage 缺失时按 reason 映射）：no_root=「该站点没有网站根目录」/ multiple_roots=「该站点的各配置块声明的根目录不一致」/ shared_root=「该目录同时被其他站点使用，不能整体移入回收站」/ protected=「该目录属于系统目录或面板自身使用的目录，不允许移入回收站」/ symlink=「该目录本身是一个符号链接，为避免误动其他位置的内容不会移入回收站」/ mount_point=「该目录是一个挂载点，不允许移入回收站」/ cross_device=「网站目录与回收站不在同一块磁盘上，无法移入回收站」/ not_directory=「该路径不是一个目录，无法移入回收站」/ invalid_path=「网站根目录路径无效，无法移入回收站」/ not_exists=「网站根目录已不存在，无需处理」。
- **不可删除情形**（预检即呈现，「确认删除」按钮禁用）：`fileShared=true` → NAlert error「该配置文件内还包含其他站点：{otherSites 的域名列表}，不能整文件删除」+ 按钮「去源码编辑拆分」（路由跳转 `/sites/{siteId}/source`，取组内首块 siteId）。根目录不可移入回收站**不**属于此种情形——只禁用开关，仍可只删配置。
- **操作锁定**：NInput，placeholder=「输入 {主域名} 以确认」；输入值与主域名完全一致（去首尾空白，不区分大小写）时「确认删除」（NButton error，:loading 在途）才可点击。
- **结果呈现**（成功响应，code=0）：
  - 未勾选根目录 → toast「站点已删除」。
  - 勾选且 `rootTrashed=true` → toast「站点已删除，网站根目录已移入回收站」+ 按钮「前往文件管理的回收站」（路由跳转 `/files/trash`；回收站列表的「来源」列显示为「站点管理 · {主域名}」，可在那里还原；若网站根目录不在文件管理的管理范围内，还原前需要先在那里调整管理范围）。
  - 勾选但 `rootTrashed=false`（响应带 warnings）→ 站点删除成立，**不按失败处理，也不静默**：以可关闭的常驻提示（useMessage，duration=0、closable）呈现——kind=root_trash_failed：「站点已删除，但网站根目录未能移入回收站，仍在原位置。原因：{message}。可到文件管理中手动处理」+ 按钮「前往文件管理」（路由跳转 `/files`）；kind=root_not_exists：「站点已删除；网站根目录已不存在，未做处理」；kind=cert_ref_clear_failed：「证书部署关系记录清理未完成，可到证书页检查」；kind=root_trash_skipped 走同一通用 warnings 提示分支（文案「站点已删除；因 nginx 重载失败，网站根目录未移入回收站，仍在原位置」）——该 kind 只出现在 SITE_004 错误响应的 data.warnings 中，以 SITE_004 分支的弹窗为主呈现，常驻提示不重复弹。
  - `releasedCerts` 非空时 toast 追加「已解除 {n} 张证书的部署关系」；提示「删除前的配置文件备份在 {backupFile}」。
  - 响应字段 `trashId / trashOriginalPath / trashSize / deletedBlockIds / reloaded` 仅日志 / 调试用，不展示。
- **错误分流**：SITE_003 → 回滚 diff 弹窗（共用组件，标题「删除未完成，配置已恢复到删除前」；根目录未触动）；SITE_004 → 弹窗保持打开并显示「配置文件已删除，但 nginx 重载失败」+ data.output + 「网站根目录未移入回收站，仍在原位置；请先重载 nginx，再到文件管理中处理该目录」+ 按钮「重载 nginx」（nginxReload，复用工具栏动作；重载成功后提示可到文件管理处理该目录）；此时「确认删除」按钮禁用（站点已不存在，再点只会得到 SITE_002），清空确认输入，需重新输入主域名才恢复可用；SITE_016/017/018 → 第 1 节错误处理口径（SITE_018 时配置未删除、站点仍在），弹窗保持打开并刷新预检；SITE_002 → 提示站点已不存在 + 刷新列表。

**移出管理**（v1.4；仅 origin=existing 行可用；可逆、不改文件，故用 NModal 说明 + 普通确认，不做输入锁定；api D-26）：

- **触发 → 弹窗 → Action → 接口**：operList「更多 ▾ › 移出管理」或详情 Drawer 底部「移出管理」→ 打开 NModal「移出管理 {主域名}」并调用 siteRemovePreview → 「确认移出」→ siteUnmanage（POST /sites/site/unmanage `{siteId}`）→ 成功关闭、toast「已移出管理，可随时在「已移出的站点」中恢复」、刷新 siteList。
- **说明文案**：「移出后，这个站点不再出现在面板里，但它的配置文件、证书和运行状态都不会变化，nginx 也不会重新加载。你可以随时把它重新加回来。」
- **不可移出情形**（预检 `unmanageBlocked=true`，「确认移出」禁用）：NAlert warning「该站点仍在使用面板签发的证书：{deployedCerts 的域名列表}。移出后这些证书会失去引用保护，可能被误删导致站点 HTTPS 中断，请先解除部署。」+ 按钮「去证书页」（路由跳转 /certificates）。
- **错误分流**：SITE_019 → 同上情形的运行时版本（弹窗内刷新预检）；SITE_016 → 第 1 节口径 + 刷新列表。

**已移出的站点弹窗**（v1.4；NModal，入口=状态区「已移出的站点 (N)」，数据源=siteList 的 unmanagedItems，不额外发请求；两角色可进入本弹窗查看，行内「重新管理」仅 admin）：

- 表格（NDataTable）：来源文件（NTooltip 全路径）/ 域名（serverNames 逗号拼接）/ 移出时间（movedAt 本地时区）/ 操作（admin：「重新管理」NPopconfirm「将 {域名} 重新加入面板管理」→ siteManage（POST /sites/site/manage `{id}`）→ 成功 toast「已重新加入管理」+ 刷新 siteList 与本弹窗数据；readonly 无操作列）。
- 空态：「没有已移出的站点」。清单中的站点若已被改名或删除，重新管理后不会出现在列表中（如实：登记按来源文件与域名定位，域名变更后视为新站点）。

**SITE_003 回滚 diff 弹窗**（全部配置写接口共用，D-04 语义）：NModal 展示「保存失败，nginx -t 校验未通过，**配置已自动回滚到修改前**」+ errors[] 错误行列表 + diff 差异展示（等宽字体对比块）+ 按钮「知道了」（修正内容后重发；回滚非幂等重放，api 4.2.4 幂等语义）。

**新建站点弹窗**（NModal 表单；字段按 type 条件显隐，主字段 ≤4 + 「高级选项」折叠 ≤2——分册 3.2「<5 字段 Dialog」按展开可见字段数口径执行，标注为设计决策）：

| 字段 | 组件 | 校验 | 显隐条件 |
|------|------|------|---------|
| Web 服务器（v1.8） | NSelect（web_server：nginx / Apache / Caddy；默认 nginx） | 必填；仅可选 `webServers[].available=true` 的后端——不可用后端选项禁用并附 tooltip（reason 映射同状态区摘要）；后端不可用 → 提交被拒 SITE_030（正常 UI 不可达）；**建站后不可修改**（提示「建站后不能更换 Web 服务器」） | 恒显 |
| 站点类型 | NSelect（site_type） | 必填；默认 static；**v1.8：随所选 Web 服务器过滤——Apache/Caddy 仅提供 static / reverse_proxy（php_fpm 选项禁用并提示「当前 Web 服务器不支持 PHP 站点」）；切换后端时若当前类型不被支持则自动改回 static 并提示；SITE_029 兜底** | 恒显 |
| 域名 | NSelect multiple tag 形态（输入回车添加） | 必填 ≥1；形态校验 SITE_007（失焦前端预校验） | 恒显 |
| 监听端口 | NInput（默认 `80`；多值逗号分隔） | 必填；1~65535 SITE_006 | 恒显 |
| 根目录 | NInput | type=static 必填 | type=static |
| PHP 版本（v1.7） | NSelect（phpPoolsList 的 phpVersions 分组） | type=php_fpm 必填；仅列已装版本，预选默认版本（defaultPhpVersion / isDefault）；已装版本为空时不渲染本行与「PHP 网站」模板向导并提示「尚未安装 PHP，请先到环境管理安装」 | type=php_fpm |
| PHP-FPM Pool | NSelect（v1.7：按 phpVersion 分组，phpPoolsList 数据源，选项 `pool（socket）`；选中项同时携带 phpVersion 一并提交；v1.7 另在 pool 选择器旁渲染「新建 pool」入口——见 4.5.2） | type=php_fpm 必填；该版本池清单为空时禁用提交并提示「未检出 php-fpm pool」（api FR-15/D-14 如实口径）；仅 type=php_fpm 且已装版本非空时渲染「新建 pool」入口 | type=php_fpm |
| └ 新建 pool（内嵌，v1.7） | 「新建 pool」按钮（pool 选择器旁）→ 展开内嵌表单 | 字段与校验同 4.5.2 pool 新建；复用 phpPoolCreate（携带当前所选 phpVersion）；失败态与成功态见 4.5.2「就地新建 pool」 | type=php_fpm 且已装版本非空 |
| 上游地址 | NInput | type=reverse_proxy 必填；http(s)://host[:port] 形态 SITE_008 | type=reverse_proxy |
| └ 高级选项（折叠） | — | — | type=reverse_proxy 展开 |
|   Host 头 | NInput | 可空 | └ |
|   WebSocket 透传 | NSwitch | 默认关 | └ |

提交 siteCreate（v1.8：req +`webServer`；默认 nginx）→ 成功 toast「站点已创建并生效」（Apache/Caddy 站点追加「，已写入 {sourceDir}」） + 刷新列表；SITE_005 且 data.unmanaged=false → 提示「同域名+端口站点已存在」（data.existingSiteId 提供查看引导；**v1.8：data.webServer 标注已有站点所属后端，如「该站点由 Apache 提供」**）；SITE_005 且 data.unmanaged=true（v1.5 新增字段）→ 提示「这个站点之前被移出管理」+ 按钮「查看已移出的站点」（打开 4.1「已移出的站点」弹窗；是否重新纳入由操作者在那里确认，不做自动重新纳入），建站弹窗保持打开供修改域名或取消；v1.4：SITE_020 → 提示「nginx 没有加载任何可用于写入站点配置的目录」（处理方法同加载提示）并关闭弹窗、刷新列表以更新提示条（**仅 nginx 站点**；Apache/Caddy 不可用时对应选项已禁用，兜底 SITE_030）；**v1.8：SITE_029 → 弹窗内提示「当前 Web 服务器（{backend}）不支持该功能」（正常 UI 已按能力矩阵过滤）；SITE_030 → 后端选项禁用，兜底提示并刷新列表重算后端状态**；成功 toast 在 `coverage.fallback=true`（仅 nginx）时追加一句「配置已写入 {sourceDir}（未能确认该目录是否被 nginx 加载，请核对上方提示）」。

**迁移配置到已加载目录弹窗**（v1.8，admin；入口=operList「更多 ▾ › 迁移到已加载目录」，仅 nginx 且 loaded=false 的行；api D-36 / ⚠️A28）：

- **触发 → 弹窗 → Action → 接口**：点击「迁移到已加载目录」→ 打开 NModal「迁移配置到已加载目录 · {主域名}」→ 点「确认迁移」→ siteMigrateConfig（POST /sites/site/migrate-config `{siteId}`）→ 成功关闭弹窗、toast、刷新 siteList（+ 若 cert/list 已加载则下次刷新可见新 siteId 的引用）。
- **说明文案**（NAlert warning）：「该站点的配置文件当前所在目录没有被 nginx 加载，修改后不会生效。迁移会把配置文件 {sourceFile} 移到 nginx 实际加载的目录，随后校验配置并重载 nginx。迁移后这个站点的标识会变化（证书部署关系记录会自动同步）。」下方灰字补充：「仅支持独占一个配置文件的站点；如果配置文件里还有其他站点、或目标位置已有同名文件，会提示原因并中止，不会改动任何内容。」
- **操作按钮**：「取消」/「确认迁移」（primary，:loading 在途，防重复提交）；**无输入锁定**（可逆：迁移前自动快照，失败移回原位；仍以说明文案+确认按钮二级确认）。
- **成功呈现**：toast「已迁移到 {data.targetDir}，配置已生效」；`data.warnings[]` 非空时（如 `cert_ref_remap_failed`=「证书部署关系记录同步未完成，可到证书页检查」）以可关闭常驻提示呈现，不静默；`data.oldSiteId≠newSiteId` 时提示「站点标识已更新，列表将按新标识管理」；刷新 siteList（旧 siteId 不再可用，列表行按新 siteId 展示）。
- **错误分流**：SITE_031 → 弹窗内 NAlert error 展示第 1 节按 reason 映射的原因（如 file_shared 时列出 otherSites 并给「去源码编辑拆分」引导；no_writable_dir 时展示 mainConf 与目录引导），弹窗保持打开、无任何文件变更；SITE_032 → 弹窗内 NAlert error（move_failed=「配置文件移动失败，原配置仍在原位置」；rollback_failed=「迁移校验失败且无法把文件移回原位置，请立即手动检查」+ fromFile/toFile）——**rollback_failed 时关闭弹窗并强提示（常驻 NAlert error）**，其余情况保持打开；SITE_003 → 共用回滚 diff 弹窗（标题「迁移未完成，配置已恢复原位」）；SITE_004 → 弹窗保持打开并显示「配置文件已迁移到新位置，但 nginx 重载失败」+ data.output +「重载 nginx」按钮（nginxReload，成功后关闭弹窗并刷新列表）；SITE_013 → 「快照失败未做修改」；SITE_002 → 站点已不存在 + 关闭并刷新列表。

**详情 Drawer**（4.4）与**只读视角差异**见 readonly 文档。

### 4.2 证书管理（cert-list，config）— 路由 /certificates

**权限**：admin+readonly 可见（ADR-018 全可看）；全部变更按钮 admin 专属。

**面板访问证书卡（v1.6 新增，页面顶部常驻；数据源=panelCertStatus + panelConfigDetail，跨模块消费 panel-core 接口——本页只消费、不复制实现，api-panel-core.md v3.4 D-P26/F5；两角色可见，写操作 admin 专属）**：

| 元素 | 组件 | 说明 |
|------|------|------|
| 卡标题 | NText bold + NTag | 「面板访问证书」+ 当前 HTTPS 模式 tag（panelConfigDetail.https.mode 映射：关闭 gray / 自签 blue / 导入证书 green / ACME blue）；restartPending=true 时并列 orange NTag「待重启」（NTooltip「HTTPS 模式的修改在重启面板服务后生效，当前仍在按启动时的方式提供服务」） |
| 来源 | 只读文本 | panelCertStatus.cert.source 映射：ACME 证书 / 手动导入 / 自签生成；无证书（cert=null）→ 整卡提示「面板尚未配置证书」gray 态 |
| 覆盖域名 | 只读文本 | cert.certDomains 逗号拼接（证书实际覆盖的域名；空 →「—」） |
| 有效期至 | 只读文本 | cert.notAfter（本地时区；30 天内橙色提示，同证书列表口径） |
| 与当前绑定域名是否相符 | NTag + 条件警示 | domainMismatch=false → green NTag「相符」；true → red NTag「不符」+ 下方 NAlert warning「当前证书属于旧域名 {certDomains}，与绑定域名 {bindDomain} 不符，浏览器可能提示证书与访问域名不一致。需要为新域名单独申请证书」（数据源 cert.bindDomain；无绑定域名时恒「相符」且不警示，api v3.4 判定口径） |
| 操作 | 按钮组 | ①「为当前域名申请」（admin；domainMismatch=true 时渲染，与 panel-core 设置页同一动作语义：loading 同步等待 ≤120s「正在为新域名 {bindDomain} 签发证书（经 nginx 验证域名，最长约 2 分钟）」；成功 toast「证书已签发并替换，面板 HTTPS 使用新域名的证书」+ 刷新本卡与 certList——替换式，域名不符时不受「已有有效证书」拦截，api v3.4 F2）；②「安装已有证书」（admin；打开选择弹窗：certList 数据源仅列 valid / expiring_soon 行，**行级禁用与证书行「安装到面板」按钮同款——已安装到面板或域名不覆盖当前绑定域名时禁用 + tooltip；面板未绑定域名时不按域名禁用〔后端视为相符，Gate 1 W-07 订正〕**→ 选中确认 → panelCertDeploy {certId}，成功 toast「证书已安装到面板」+ 刷新本卡与 certList；CERT_001→「证书不存在，请刷新后重试」；PANEL_015→固定两态文案「证书不适用于当前绑定的域名」/「证书尚未签发成功或已失效」）；③「从面板解除」（admin；panelCertStatus.cert 存在时渲染，NPopconfirm「解除后面板 HTTPS 将关闭（不换用自签证书）；下方证书记录不受影响。重启面板服务前，面板仍按启动时的方式提供服务」→ panelCertDetach → toast「已解除面板证书，HTTPS 已关闭（重启面板服务后生效）」+ 刷新本卡与 certList）——readonly 三按钮均不渲染 |

**查询条件**（对应 api cert/list query 参数）：

| 条件 | 字段 | 组件 | 查询方式 |
|------|------|------|---------|
| 来源 | source | NSelect（cert_source，含「全部」） | eq |
| 状态 | status | NSelect（cert_status，含「全部」） | eq |

**表格列**：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 序号 | — | index | 60 | — |
| 主域名 | primaryDomain | link | 180 fixed:left | 点击打开只读详情 NModal（数据源=行数据，api 无证书详情接口——不虚构请求）；**v1.6：installedOnPanel=true 时域名后并列 blue NTag「已安装到面板」**（NTooltip「这张证书当前正被面板 HTTPS 使用」——cert/list 指纹比对，api v3.2；行内详情 Modal 同步呈现该标识） |
| 域名 | domains | tag 组 | 160 | 首域名 + `+N`；NTooltip 全集 |
| 签发者 | issuer | text | 140 | — |
| 来源 | source | dict cert_source | 90 | — |
| 挑战方式 | challenge | dict acme_challenge | 110 | imported 行「—」；dns_01 行 NTooltip 呈现凭证引用（v1.2） |
| 状态 | status | dict cert_status | 120 | colorTag；renew_failed 行附 lastError NTooltip（FR-24 排障呈现） |
| 有效期至 | notAfter | text | 180 | expiring_soon 行整行橙色浅底提示 |
| 引用站点 | referencedSites | text | 120 | 数量 + NTooltip（siteId+serverNames 清单，D-11 推导；**v1.8：每条附 Web 服务器标注〔nginx / Apache / Caddy〕**） |
| 操作 | — | action | 220 fixed:right | operList |

**工具栏**：`申请证书`、`DNS 凭证`（打开 DNS 凭证管理弹窗，v1.2；均 admin only）。

**申请证书弹窗**（NModal 表单，3 字段 → Dialog 形态）：

| 字段 | 组件 | 校验 | 说明 |
|------|------|------|------|
| 挑战方式 | NSelect（acme_challenge） | 必填；默认 http_01 | v1.1 文案对齐宝塔「文件验证」称谓（⚠️A19/D-19）：「文件验证 HTTP-01（验证文件由面板自动放置——优先网站根目录，自动复用/临时注入挑战路径；需域名可经 80 端口 HTTP 访问）」/「TLS-ALPN（需 443 端口 HTTPS，无需 80）」/ v1.2 +「DNS-01（面板经 DNS 服务商 API 自动添加/验证/清理 TXT 记录，全程自动；适用 80/443 不可达场景与泛域名证书，需已配置 DNS 凭证）」（⚠️A20/D-20） |
| 站点 | NSelect（siteList 数据源，serverNames 呈现） | challenge≠dns_01 时必填（与「手动域名」互斥） | 域名集合即 SAN（api cert/request 语义）；v1.2：域名来源二选一切换（NRadioGroup「选择站点 / 手动输入域名」——手动模式仅 dns_01 可用） |
| 手动域名 | NSelect multiple tag 形态（输入回车添加，支持 `*.domain` 泛域名） | challenge=dns_01 且手动模式时必填 ≥1；形态前端预校验（CERT_010） | v1.2 新增（⚠️A20/D-20：泛域名与无站点场景）；与站点选择互斥 |
| DNS 凭证 | NSelect（dnsCredList 数据源，name+provider 呈现） | challenge=dns_01 时必填 | v1.2 新增；清单为空时禁用提交并引导「先配置 DNS 凭证」（工具栏入口） |
| — | — | — | 提交按钮 loading 态 + 文案「正在向 ACME 服务申请，最长约 2 分钟」（ACME_TIMEOUT=120s 同步终态，api D-09）；CERT_003 → 提示「同域名证书已存在」+「查看已有证书」引导（data.existingCertId）；CERT_004 → 失败原因展示并提示可重试 |

**operList**（可见性 = role===admin；续期重试仅 status=renew_failed 行渲染）：

| 按钮 | Action | 交互 |
|------|--------|------|
| 安装到面板（v1.6 新增） | panelCertDeploy | 仅 source ∈ {acme, imported} 且 status ∈ {valid, expiring_soon} 行渲染；**禁用规则（Gate 1 W-07 订正，服务端校验为权威）**：installedOnPanel=true → 渲染为禁用 + tooltip「这张证书已安装到面板」（主域名列「已安装到面板」tag 并列）；面板已绑定域名（certStatus.bindDomain 非空）且行 domains 不含它 → 禁用 + tooltip「证书不适用于当前绑定的域名」；**面板未绑定域名（bindDomain=null）→ 不按域名禁用**（后端视为相符、允许安装）；NPopconfirm「把这张证书安装到面板？面板将改用该证书提供 HTTPS（重启面板服务后对新域名的监听生效）」→ panelCertDeploy {certId} → 成功 toast「证书已安装到面板」+ 刷新 certList 与「面板访问证书」卡；CERT_001 →「证书不存在，请刷新后重试」；PANEL_015 → 固定两态文案「证书不适用于当前绑定的域名」/「证书尚未签发成功或已失效」（api-panel-core v3.4 D-P26/F3；单句不依赖 data 两值非空） |
| 从面板解除（v1.6 新增） | panelCertDetach | 仅 installedOnPanel=true 行渲染；NPopconfirm「解除后面板 HTTPS 将关闭（不换用自签证书）；这条证书记录与文件都不受影响。重启面板服务前，面板仍按启动时的方式提供服务」→ panelCertDetach → 成功 toast「已解除面板证书，HTTPS 已关闭（重启面板服务后生效）」+ 刷新 certList 与「面板访问证书」卡（api-panel-core v3.4 D-P26/F4；**面板解除不走「解除部署」**——那是按站点寻址的站点部署解除，面板不是站点，误用会报 CERT_006〔v1.6 订正 D0 P4/R4〕） |
| 部署 | certDeploy | NModal：选择目标站点（siteList 数据源，仅 enabled 站点；**v1.8：选项附 Web 服务器 tag，Apache/Caddy 站点部署经其后端适配器写入证书引用并校验后重启（RestartUnit，连接短暂中断），能力位 cert_deploy=true**）→ 确认；CERT_002（非 valid/expiring_soon）提示 data.currentStatus；成功 toast「已部署并生效」（nginx 重载 / Apache·Caddy 重启）；SITE_029/030 兜底按第 1 节呈现 |
| 解除部署 | certUndeploy | NModal：选择引用站点（referencedSites 数据源；**v1.8：选项附 Web 服务器 tag**）→ 确认（文案「将恢复该站点为部署前原证书引用」——api D-11 恢复原值语义）；CERT_006 → 如实提示「该站点未部署此证书」（**v1.6 注**：本操作只面向「部署到站点」的引用解除；面板在用证书的解除走上方「从面板解除」）；**v1.8：按站点后端分派（Apache/Caddy 经适配器恢复原引用）** |
| 导出证书（v1.8） | certExport | 仅 status ∈ {valid, expiring_soon, expired, renew_failed} 行渲染（pending 无可用材料，不渲染）；NPopconfirm「导出包包含证书与私钥（fullchain.pem / privkey.pem / meta.json），请妥善保管，不要通过不安全的渠道传输。」→ 确认 → 调用 GET /sites/cert/export?certId=…（以 blob 方式接收，按钮 loading 防抖；若响应为 JSON 错误体则按错误体分流）→ 成功触发浏览器下载 `{primaryDomain}-cert-bundle.zip` + toast「已导出证书包（含私钥，请妥善保管）」；**CERT_011 → error 按第 1 节 reason 映射**（acme_material_missing / imported_key_missing / read_failed）；CERT_001 → warning「证书不存在，请刷新后重试」+ 刷新 certList；AUTH_012 → 兜底提示；只读角色不渲染；导出在服务端写响应头前记 security 审计（cert_exported），前端无感知 |
| 更新证书 | certRenew（acme 行）| v1.1：NPopconfirm（valid/expiring_soon 行文案「立即向 ACME 续期并替换部署，约 1~2 分钟」；renew_failed 行展示 lastError 摘要）→ 同步等待终态（loading 文案同申请 ≤120s）；成功 toast「证书已更新并重新部署」；失败 CERT_004 呈现 reason+迁移后状态（valid 行失败提示「原证书仍有效，已记录失败原因」，D-18 分流）；本按钮取代原「续期重试」（certRetryRenewal Action 保留兼容） |
| 替换证书文件 | certReplace（imported 行） | v1.1 新增：NModal 粘贴新证书 PEM（NInput textarea，≤1MiB 前端预校验）→ 提示「将备份原文件后写回源站路径并重载 nginx（私钥不在替换范围——续期同 key 场景；更换私钥请经源码/文件管理通道）」→ 成功呈现新有效期/签发者/域名（域名差异如实展示不阻断，D-18）；CERT_008 内联「PEM 解析失败」；SITE_004 语义同全局 |
| 删除 | certDelete | NPopconfirm 强确认（文案区分来源：acme=「将删除证书与托管文件及其续期任务」/ imported=「仅解除面板管理关系，不删除源站证书文件」——api I-04/⚠️A16）；CERT_005 → NModal 列出引用站点清单 + 「去解除部署」引导（不可强制删除）。v1.4：`referencedSites` 为空且 source=imported 的行，确认文案改为「这条证书记录当前没有任何站点引用，删除只会从面板移除这条记录，不影响任何文件」（历史上由面板自有配置误导入的重复记录按此清理，api D-23；面板不自动删除） |

**DNS 凭证管理弹窗**（v1.2，⚠️A20/D-20；NModal，admin only——工具栏「DNS 凭证」入口）：

- 凭证列表（dnsCredList）：name / provider（NTag）/ 引用证书数（referencedCertCount，NTooltip 列出 certId+primaryDomain）/ 创建时间 / 操作列（删除 NPopconfirm——文案「删除后引用此凭证的 dns_01 证书自动续期将失败；凭据材料不可恢复」；referencedCertCount>0 时警示加重呈现）；**凭据材料零呈现**（任何视图不回显）。
- 新建表单（NForm inline 于弹窗内）：显示名 NInput（≤64）+ 服务商 NSelect（dns_provider，选择驱动凭据表单形态）+ 凭据材料区（cloudflare：API Token 单输入；aliyun：AccessKeyId+AccessKeySecret 两输入；dnspod：SecretId+SecretKey 两输入——NInput type=password）→ dnsCredCreate → 成功刷新列表；说明文案「凭据将以加密形式存储且不再显示；有效性在申请证书时由服务商验证」。
- CERT_009（删除已被引用之外的实况错误）如实提示刷新。

### 4.3 源码编辑（site-source，code）— 路由 /sites/:siteId/source

**权限**：admin only（路由 meta role 守卫；readonly 直接路由访问 → 403 边界页 ADR-018）。⚠️A17：仅站点配置文件可编辑，无全局主配置入口。

**页面结构**（全屏编辑器布局）：

- 顶栏：返回列表按钮 + 站点标识（serverNames + sourceFile 只读呈现）+ `保存` 按钮（primary）+ 基线状态 tag（「基线一致」green / 「基线过期」orange）。
- 编辑器：Monaco Editor（nginx 语法高亮），加载 siteSource 响应 content；只读角色不可达（守卫保证）。

**交互流**（api D-06 乐观锁 + SITE_003/SITE_010 语义）：

1. 进入：siteSource 加载 → content 渲染 + baseMtime 记忆；SITE_014（超 1MiB）→ 提示改用下载后本地处理（编辑器只读降级）。
2. 保存 siteSourceSave `{content, baseMtime}`：
   - code=0 → toast「已保存并重载生效」+ 更新 baseMtime；
   - SITE_010 → 冲突弹窗：「配置已被外部修改（面板外/file-manager 通道），当前基线 {baseMtime} ≠ 最新 {currentMtime}」+ 按钮「重新加载」（强确认：丢弃本地编辑）/「取消」；
   - SITE_003 → 回滚 diff 弹窗（同 4.1 共用组件；**保存已回滚，文件为原内容**——编辑器内容需同步刷新为服务端原样，提示「请修正后重试」）；
   - SITE_004 → 提示「内容已保存，nginx 重载失败」+ data.output（编辑器内容保持已保存态）；
   - SITE_014 → 超限提示（提交前前端预校验长度优先）。
3. 离开守卫：dirty 状态路由离开确认（NPopconfirm 语义，「未保存的修改将丢失」）。

### 4.4 详情 Drawer（site-detail，宿主 site-list）

**打开方式**：主域名列 link / operList「日志」；NDrawer width 640。

**顶部**：serverNames 标题 + enabled 开关（NSwitch + NPopconfirm，admin only；readonly 只读 tag）+ 关闭按钮。**v1.1 聚合条目**：多块条目（blocks>1）顶部增「server 块清单」区（只读列表：siteId/listen/enabled/证书引用，点击切换当前详情块——detail 请求按所选块 siteId）；开关作用于当前所选块。**块级切换边界（2026-12-01 代码对齐补记，落地实现时明确）**：①「当前块」初值 = 打开抽屉时传入的 siteId（列表行为聚合组首块；从展开的块清单点击某块打开时为该块），切换块只重发 detail（GET，读操作），不写任何配置；②顶部启停开关呈现**所选块**的 enabled（取 blocks[] 对应项，而非组级「任一块生效」），启停写操作作用于所选块 siteId，成功后回写该块的 enabled 并刷新列表（组级状态随之变化）；③抽屉内全部按 siteId 寻址的操作（编辑、反代更新、证书部署 / 解除 / 更新、安全响应头开关、查看配置源文件、回滚）一律作用于所选块——安全响应头与证书引用本就是块级状态（api §4.2.4：securityHeaders 为当前 siteId 所指 server 块），切换块后对应 Card 按新 detail 重载；④server 块清单区两角色均可见、可切换（查看类）；清单行呈现 siteId / 监听 / 启停 / 证书引用（blocks[] 字段），当前块高亮；单块条目不渲染清单区；⑤切换块时若当前有未完成的写请求，沿用既有「请求期间禁用」纪律（切换按钮在写请求进行中禁用）；迟到响应按 siteId 比对丢弃（现有纪律）。**v1.4**：标题后置站点来源 tag（同列表来源列：面板创建 / 存量导入，旧版建站并列标注）。**v1.8**：标题后并列 Web 服务器 tag（dict web_server，颜色同列表）；Apache/Caddy 站点 Drawer 中仅渲染适用 Card（基本信息只读 / 反向代理可编辑 / 证书 / 底部终点动作；安全响应头与 TLS 与 OCSP 呈「当前 Web 服务器不支持」灰态；location 清单 / Raw 块 / PHP 版本 / 日志不渲染或灰态，见 4.1 多 Web 服务器条）；以下 Card 划分以 nginx 站点为准。

**Card 划分**（分册 3.3：主表→detail Card；api 投影字段分组；**v1.8 共 9 Card**——v1.7 8 Card + v1.8「TLS 与 OCSP」Card；Apache/Caddy 站点少渲染不适用 Card）：

| Card | 内容 | 操作 |
|------|------|------|
| 基本信息 | serverNames/listen/root/sourceFile 只读呈现；**v1.8：+Web 服务器（webServer 只读，标注「建站后不可修改」）** | 「编辑」（admin；**v1.8：仅 webServer=nginx 渲染——Apache/Caddy 能力位 basic_edit=false，不提供编辑**）→ 编辑态表单（字段同 create 静态部分：域名多选/监听/根目录）→ siteUpdate → 成功刷新 Drawer + 列表；SITE_003 回滚弹窗共用 |
| 反向代理 | proxy.upstream/hostHeader/websocket；非反代站点整 Card「—」 | 「编辑」（admin，仅反代站点；**v1.8：Apache/Caddy 站点同样可编辑——能力位 proxy_update=true，经适配器写回**）→ 表单（上游/Host 头/WS 透传开关）→ proxyUpdate（M3 验收主场景入口） |
| 证书 | certRef/certStatus/certId；未纳管引用 orange 提示「该引用未纳入面板管理，可在证书页识别后部署」 | 「去证书页部署/管理」路由链接（部署动作以 certId 为主键，api cert/deploy 语义——Drawer 不重复承载；**v1.8：Apache/Caddy 站点同样经证书页部署，cert/deploy 按后端分派**） |
| **安全响应头**（v1.4 新增；**v1.8 扩为逐项自定义，D-33 / ⚠️A27**） | **nginx 站点**：四项响应头逐行呈现（Strict-Transport-Security / X-Content-Type-Options / X-Frame-Options / Referrer-Policy，固定顺序）——每行含：响应头名称（中文说明 + 英文名小字）、启用开关（NSwitch，admin）、取值控件（HSTS 为 NInput〔默认 `max-age=31536000`，提示格式 `max-age=数字`，可附 `; includeSubDomains` / `; preload`〕；X-Content-Type-Options 为 NSelect 仅 `nosniff`；X-Frame-Options 为 NSelect `DENY`/`SAMEORIGIN`；Referrer-Policy 为 NSelect 8 值：no-referrer / no-referrer-when-downgrade / origin / origin-when-cross-origin / same-origin / strict-origin / strict-origin-when-cross-origin / unsafe-url）、行状态提示（`managed=true` 面板管理；`managed=false` 且有值 → gray tag「手工配置（保留）」+ 提示「检测到手工编写的同名响应头，面板不会修改或移除它」且该行开关与取值禁用）。数据源=detail.securityHeaders.items[]（value=null 时取默认值展示，仅作为未保存编辑器的初始值，不虚构已写入状态）。底部固定说明（NText depth=3）：「保存后将为该站点写入所选的安全响应头并重载 nginx。仅支持这 4 项；若某路径规则（location）内自行声明了 add_header，该路径的响应不继承站点级响应头。」**只读角色**：每行显示开关状态 tag（已启用/未启用）+ 当前取值文本 + 手工配置标注，无编辑控件。**Apache/Caddy 站点**：整 Card 灰态「当前 Web 服务器不支持安全响应头设置」（不加载四项控件，SITE_029 兜底） | **保存按钮「保存安全响应头」（admin，Card 底部；:loading 在途，仅 nginx 渲染）** → 组装 `items:[{name, value, enabled}]`（四项全量期望集；手工配置行按读到的 name/value/enabled 原样回传，不改变其保留语义）→ siteSecurityHeaders（POST /sites/site/security-headers `{siteId, items}`）→ 成功：按响应 applied/updated/removed 汇总 toast「安全响应头已保存」（有变更时追加「：新增 {n} 项、更新 {n} 项、移除 {n} 项」；全部为空时 toast「未检测到变化」；kept 非空时追加「手工编写的 {头名列表} 已保留」）+ 重拉 siteDetail 与列表。**校验与错误**：前端预校验——启用 HSTS 且站点未启用 HTTPS 时禁用 HSTS 开关并 tooltip「该站点未启用 HTTPS，无法开启 HSTS」（`detail.tls?.https !== true`）；取值非空 ≤256；HSTS 正则不符 / 白名单外值在行下内联提示（AUTH_012 field=items[i].value 兜底）；SITE_015 → Card 内 NAlert warning「该站点未启用 HTTPS，无法开启 HSTS」且 HSTS 开关回弹；SITE_003 回滚 diff 弹窗 / SITE_004 配置保留提示 / SITE_013 快照失败 / SITE_012 同全局；SITE_029 → 切回灰态并提示。**作用于当前所选 server 块**（聚合条目逐块分别设置，4.4 顶部块切换同口径）；legacy 整组 `{enabled}` 模式前端不再使用（兼容保留，api D-33） |
| **TLS 与 OCSP**（v1.8 新增，⚠️A27） | **nginx 且已启用 HTTPS**（`detail.tls` 为对象）：①**TLS 版本**：NCheckbox「TLS 1.2」「TLS 1.3」（至少勾选一项；数据源 tls.protocols；旁注当前配置来源 protocolsSource：panel=由面板设置 / config=配置文件中手工设置 / default=未显式配置（nginx 默认））；②**加密套件**：NSelect cipherPreset（default=默认（不指定，跟随 nginx 默认）/ modern=现代（仅 ECDHE 与 AEAD 套件）/ intermediate=兼容（含 DHE 套件）/ custom=自定义）；`cipherPreset="config"`（配置文件中为面板预设之外的自定义值）时 NSelect 初始呈现「沿用配置文件（未改动）」+ 灰字展示当前 cipherString 原值，不提交 cipherPreset；选 custom 时展开 NInput cipherString（必填 ≤512，允许字符 `A-Z a-z 0-9 : _ - ! + . , = 空格`，placeholder `ECDHE-ECDSA-AES128-GCM-SHA256:...`）；选 modern/intermediate/default 时隐藏 cipherString 并提示「将使用面板预设套件 / 移除 ssl_ciphers 指令」；③**OCSP 装订**：NSwitch（ocspStapling.enabled）+ 状态摘要（verify 开启、trusted_certificate 路径、resolver 是否已配置）；说明「开启后 nginx 会向证书颁发机构获取吊销状态并随握手装订返回；需要已部署证书（完整证书链）且服务器可解析 DNS（已有 resolver 指令，或从 /etc/resolv.conf 读取可用 DNS 服务器）。关闭只会移除 OCSP 装订的两条指令，保留手工配置的受信任证书与 resolver。」**nginx 但未启用 HTTPS**（`detail.tls === null`；非 nginx 或非 HTTPS 时 `detail.tls` 恒为 null，以是否为对象判断）：不渲染控件，Card 内 NAlert info「该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订；请先在证书页部署证书并启用 443 ssl 监听」（SITE_027 对应）。**Apache/Caddy 站点**：整 Card 灰态「当前 Web 服务器不支持 TLS 与 OCSP 设置」。**只读角色**：只读呈现当前 TLS 版本 / 套件预设或自定义字符串 / OCSP 状态摘要 | **保存按钮「保存 TLS 与 OCSP 设置」（admin，Card 底部；:loading）** → 组装请求：`protocols` 恒提交当前勾选数组（按 tls12 在前固定序）；`cipherPreset` 仅当用户选择了具体预设或 custom 时提交（含 custom 时的 `cipherString`；沿用配置文件且未改动时省略）；`ocspStapling` 恒提交当前开关布尔 → siteTls（POST /sites/site/tls `{siteId, protocols, cipherPreset?, cipherString?, ocspStapling}`）→ 成功 toast「TLS 与 OCSP 设置已保存并生效」（全部未变化时服务端不写回不审计；前端若检测到与加载值完全一致则按钮直接可用但提交幂等成功）+ 重拉 siteDetail 与列表。**校验与错误**：至少勾选一个 TLS 版本（前端禁用保存并提示「至少保留一个 TLS 版本」；AUTH_012 field=protocols 兜底）；custom 时 cipherString 非空且符合字符集（行下内联，AUTH_012 field=cipherString 兜底）；**SITE_027** → Card 内 NAlert warning「该站点未启用 HTTPS，无法配置 TLS 或开启 OCSP 装订」；**SITE_028** → OCSP 开关旁 NAlert error 按 data.reason 映射（no_certificate / cert_unreadable / chain_incomplete / no_resolver，文案见第 1 节），开关回弹；SITE_029 → 灰态提示；SITE_003 / SITE_004 / SITE_013 / SITE_012 同全局。**作用于当前所选 server 块**（聚合条目逐块分别设置）；随 Drawer 打开即读取 detail.tls，保存调用 siteTls，无独立页面或弹窗 |
| **PHP 版本**（v1.7） | 当前值「PHP {phpVersion} · pool {phpPool}」（读时推导自 fastcgi_pass）+ 说明「由站点的 fastcgi_pass 推导」；`phpInconsistent=true` → warning Tag「多处指向不一致」+ 提示；`phpCustom=true` → gray Tag「自定义」+ 提示；非 PHP-FPM 站点整 Card「—」不渲染（4.5.1）；**v1.8：Apache/Caddy 站点不渲染本 Card（能力位 php_fpm=false，phpVersion/phpPool 恒 null）** | 切换入口（admin）：NSelect「目标 PHP 版本 · pool」+ NPopconfirm → sitePhpSwitch（POST /sites/site/php-switch `{siteId, phpVersion, pool}`）；**按当前所选 server 块寻址——聚合条目在块清单区逐块切换（前端逐块调用，批量切换不做〔OUT-7〕）**；warnings 含 `service_not_running` 放行提示；SITE_009 / SITE_025 / SITE_004 如实呈现；readonly 只读呈现无切换入口 |
| location 清单 | 只读表格：path/proxyPass/fastcgiPass | 无（结构化单 location 编辑不做——全量经源码编辑，api 4.2.4 proxy 口径）；**v1.8：仅 nginx 站点渲染**（Apache/Caddy 片段不解析 location 投影） |
| Raw 块 | 只读等宽文本块（原文本；R-07 保全承诺呈现「写回时原样保留」提示） | 「源码编辑」路由链接（**v1.8：仅 nginx 站点渲染——Apache/Caddy 能力位 source_edit=false，不渲染源码入口**） |
| 日志 | NTabs（access/error = site_log_type）+ 行数选择（100/500/1000，默认 100 上限 1000）+ 刷新按钮；行列表（ts 有值显示时间，无值原样文本）；truncated=true 提示「仅展示最近 N 行」 | logTail 拉取；SITE_011 → 空态「日志文件不存在或不可读」（⚠️A15 回退链穷尽，如实呈现）；**两角色可看**（D0 口径，readonly Drawer 唯一可操作区=刷新按钮）；**v1.8：Apache/Caddy 站点日志 Card 显示灰态「当前 Web 服务器不支持查看日志」（能力位 log_tail=false）** |

**底部终点动作区**（v1.4，admin only；readonly 不渲染）：按站点来源只渲染一项——origin=panel → `删除站点`（NButton error，ghost；点击打开 4.1「删除站点强确认」弹窗，不自带执行）；origin=existing → `移出管理`（NButton default；点击打开 4.1「移出管理」弹窗，不自带执行）。与列表 operList「更多 ▾」为同一弹窗的两个入口。

### 4.5 PHP-FPM pool 管理与站点 PHP 版本切换（v1.7，⚠️A25 设计默认待复核 ADR-038；数据源 phpPoolsList / phpPoolsDetail / phpPoolCreate / phpPoolUpdate / phpPoolDelete / sitePhpSwitch）

> 字典零新增：pool 进程管理模式 `pm ∈ {static, dynamic, ondemand}`、`managed` 布尔、`phpCustom` / `phpInconsistent` 标记均为编译期取值 / 读时推导标记，不入字典（api 3.4 v3.5 说明）。

#### 4.5.1 站点「PHP 版本」呈现与切换（site-list / site-detail Drawer）

- **列表列**：site-list 聚合条目在「类型」附近呈现「PHP」列——`phpVersion` / `phpPool` 非空 → 「PHP {phpVersion} · {phpPool}」；两者 null（非 PHP 站点）→ 「—」；无法推导（自定义形态）→ gray Tag「自定义」。值来自 site/list 条目（v1.7 additive 字段，读时推导自 fastcgi_pass）。
- **详情 Drawer「PHP 版本」Card**（v1.7 新增；非 PHP 站点不渲染本 Card）：当前值「PHP {phpVersion} · pool {phpPool}」+ 说明「由站点的 fastcgi_pass 推导」；`phpInconsistent=true` → 追加 warning Tag「多处指向不一致」+ 提示「请到源码编辑统一，或直接选择目标版本重新切换」；`phpCustom=true` → gray Tag「自定义」+ 提示「当前 fastcgi_pass 不是面板约定的形态，不提供一键切换」。
- **切换入口**：Card 内 NSelect「目标 PHP 版本 · pool」——选项来自 phpPoolsList（只列已装版本分组的 pool：`{phpVersion} · {pool}（{socket}）`；默认版本置顶）；选定后 NPopconfirm「将把该站点（{首个 server_name}）的 PHP 请求从 {from} 切换到 {to}，并重新加载 nginx；站点会短暂中断。」→ 确认调 sitePhpSwitch `{siteId, phpVersion, pool}` → 成功 toast + 重拉 siteDetail / siteList；warnings 含 `service_not_running` → 追加 warning toast「目标版本 PHP-FPM 服务当前未运行，切换已保存但站点暂不可用；请到环境管理启动该版本服务」（不自动启动）；SITE_004 → 沿用「配置已保存但重载失败」提示（配置保留）；SITE_009 / SITE_025 → 提示并刷新 options。
- **作用范围**：按 siteId 作用一个 server 块——聚合条目（80/443 多块）在 Drawer 块清单区逐块切换（与安全响应头 Card 同口径；前端逐块调用，批量切换不做〔OUT-7〕）；停用（dormant）站点同样可切换。
- **版本清单读取失败态（v1.7，versionSourceAvailable=false）**：phpPoolsList 顶层 `versionSourceAvailable=false` 时（env-mgmt PHP 版本清单读取失败，phpVersions 为空数组，pool 清单照常返回）——目标版本 · pool 的 NSelect 禁用并提示「PHP 版本清单读取失败，请稍后刷新重试」，不虚构候选；已呈现的 phpVersion / phpPool 推导值不受影响。

#### 4.5.2 PHP-FPM pool 管理（站点管理页工具栏「PHP-FPM pool」→ pool 管理 Drawer）

- **入口**：site-list 工具栏「PHP-FPM pool」按钮（两角色可见；admin 有写入口，readonly 只读）→ NDrawer（宽 960）：顶部「新建 pool」（admin only）+ PHP 版本筛选 NSelect（全部 / 各已装版本）+ 刷新；数据源 phpPoolsList（query phpVersion）。
- **pool 清单 NDataTable**（按 phpVersion 分组、保留名 www 在前）：列＝pool 名（www 追加 gray Tag「各版本默认」）/ PHP 版本 / 来源（managed=true→blue Tag「面板创建」；false→gray Tag「存量·只读」）/ 进程管理（pm + 关键进程数）/ 引用站点（siteCount > 0 →「{n} 个站点」NTooltip 列出站点名，非站点引用标注「面板自有配置块」）/ 操作（「查看配置」两角色可见——打开只读 NModal 展示 detail.content 等宽文本与解析值，tooLarge=true 时提示超 64 KiB 不展示正文；「编辑」「删除」仅 admin 且 managed=true——存量 pool 不渲染这两个按钮，行内以「存量·只读」标签说明）。
- **新建 / 编辑 NModal**（admin）：表单分组①归属：PHP 版本（NSelect，已装版本；编辑时只读）、pool 名（≤32，`^[a-z0-9][a-z0-9_-]{0,31}$`，≠ www，新建时查重；编辑只读）；②运行身份：user / group（默认 www-data）；③进程管理：pm（NSelect static / dynamic / ondemand）——static 显 pm.max_children；dynamic 显 pm.max_children / start / min_spare / max_spare（即时校验 min_spare ≤ start ≤ max_spare ≤ max_children）；ondemand 显 pm.process_idle_timeout；pm.max_requests 可选；④限额：upload_max_filesize / post_max_size（默认 64M）、memory_limit（默认 256M，可 -1）、max_execution_time（默认 30）；表单内固定提示「保存后将重启 PHP {X.Y}-FPM 服务，该版本上正在处理的请求会中断」；确认按钮在弹窗内（「保存并重启服务」）。
- **删除强确认 NModal**：写明「将删除 pool {pool}（PHP {phpVersion}）的配置文件并重启 PHP-FPM 服务」；被引用（SITE_022）→ 弹层内列出引用站点 +「请先在站点详情切换 PHP 版本 / pool」引导，不关闭、不执行。
- **结果呈现**：成功 → toast「pool 已保存/已删除」+ serviceRestarted=false 时追加 warning toast「配置已保存；PHP-FPM 服务当前未运行，配置将在下次启动时生效」；SITE_023 → 弹层内 NAlert error「pool 配置未能保存，已恢复为保存前的内容」+ 检测输出（可折叠）；SITE_024 → toast error「配置已保存，但 PHP-FPM 服务未能重启」+ 常驻提示条 +「到环境管理重启 PHP-FPM」链接；两者均重拉 phpPoolsList。
- **新建 PHP 站点弹窗（siteCreate）增项**：type=php_fpm 时 pool 选择改为分组 NSelect（按 phpVersion 分组，选项 `pool（socket）`；选中项同时携带 phpVersion 一并提交）；已装版本为空时不渲染「PHP 网站」模板向导并提示「尚未安装 PHP，请先到环境管理安装」。
- **就地新建 pool（v1.7，新建站点弹窗内；PRD FR-15 增项 / FR-37）**：仅 type=php_fpm 且已装版本非空时，在 pool 选择器旁渲染「新建 pool」按钮（已装版本为空时不渲染该入口）；点击后在弹窗内展开内嵌表单（不另开弹窗；字段与校验同 4.5.2 pool 新建表单——归属 PHP 版本锁定为当前所选 phpVersion 只读、pool 名 / 运行用户与组 / 进程管理 / 限额，字段级校验同 AUTH_012），提交复用 POST /sites/php-pools/create（`phpPoolCreate`，携带当前所选 phpVersion）。
  - **调用次序**：先 phpPoolCreate 完成 pool 创建，再由管理员确认提交 siteCreate（先建 pool 再建站）；建站表单不自动提交。
  - **pool 创建失败**：按错误码在内嵌表单内就地提示（AUTH_012 字段级 / SITE_023 已恢复写前内容 / SITE_024 配置已保存但重启失败 / SITE_025 版本未装），建站表单保持打开且已填内容不丢、建站不自动提交（N2「建站时就地新建 pool 失败」同口径）。
  - **pool 创建成功**：自动选中新建的 pool（刷新分组选项并带出其 phpVersion），toast 按 pool 结果口径（serviceRestarted=false 追加「配置已保存；PHP-FPM 服务当前未运行，配置将在下次启动时生效」）。
  - **建站提交失败**：不回滚已建成的 pool（pool 已独立落盘，保留可选）；按 siteCreate 既有错误码呈现（SITE_005 / SITE_020 等），弹窗行为同本表建站提交失败口径。
  - **建站成功**：正常关闭弹窗并刷新列表。
- **版本清单读取失败态（v1.7，versionSourceAvailable=false）**：phpPoolsList 顶层 `versionSourceAvailable=false` 时 pool 清单照常返回；PHP 版本筛选 NSelect 置空、新建站点弹窗的版本选择禁用，均提示「PHP 版本清单读取失败，请稍后刷新重试」，不虚构候选；「新建 pool」入口按已装版本为空处理不渲染（pool 管理 Drawer 的「新建 pool」同口径禁用并提示）。

## 第 5 节 表单页

新建站点弹窗（4.1）、申请证书弹窗（4.2）、部署/解除弹窗（4.2）、Drawer 编辑态（4.4）均已按 Dialog 形态定义（字段数 <5 或条件显隐后 ≤5，api 无独立表单保存接口——全部动作接口即时生效，无草稿态无保存/提交两步）。v1.4 增：删除站点强确认弹窗、移出管理弹窗、已移出的站点弹窗（4.1）与安全响应头开关（4.4 Drawer 内 NSwitch + NPopconfirm，无表单）同为 Dialog/即时动作形态。**v1.8 增**：迁移配置到已加载目录确认弹窗（4.1，无输入锁定）；Drawer 内「安全响应头」逐项表单与「TLS 与 OCSP」表单内嵌于 Card（保存按钮在 Card 底部，不做独立弹窗；Apache/Caddy 站点不渲染这些表单，灰态说明）；新建站点弹窗 +Web 服务器选择（条件显隐后字段数仍按展开可见口径执行，标注为设计决策）。无独立路由表单页。

## 第 6 节 详情页

无独立详情路由页——站点详情=Drawer（4.4，hybrid 宿主 site-list；**v1.8 共 9 Card（nginx 站点）**）、证书详情=行内只读 NModal（4.2，数据源=行数据）。无审批记录 Card（本模块无审批）、无子表 Card。

## 第 7 节 路由定义

| 路由 | 页面 | meta |
|------|------|------|
| /sites | site-list | `{requiresAuth:true}`（readonly 只读视图） |
| /certificates | cert-list | `{requiresAuth:true}`（readonly 只读视图） |
| /sites/:siteId/source | site-source | `{requiresAuth:true, roles:['admin']}`（⚠️A17 + ADR-018；越权 → 403 边界页） |

**守卫顺序**（与全局框架一致，account-auth 第 7 节同构）：sessionCurrent 探测 → roles 校验（unauthorized → 403 页提示边界原因 ADR-018）。

**侧边菜单（admin 视角，本模块贡献）**：网站管理（/sites）· SSL 证书（/certificates）；readonly 同两项（只读视图）。**v1.8 路由零新增**（TLS/安全头为 Drawer Card、迁移为列表弹窗、证书导出为列表行操作；site-source 路由仍仅 nginx 站点可用，Apache/Caddy 站点不渲染入口）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api-site-mgmt.md **v3.6** 接口一一对应（S7） | ✅ **v1.8：36/36** 全映射，无虚构（cert/request 单接口覆盖三挑战方式；certRenew/certReplace v1.1、dnsCred×3 v1.2、siteRemovePreview/siteDelete/siteUnmanage/siteManage/siteSecurityHeaders v1.4 新增、phpPoolsDetail/phpPoolCreate/phpPoolUpdate/phpPoolDelete/sitePhpSwitch v1.7 新增、**v1.8 自有 +3：siteTls / siteMigrateConfig / certExport**；certRetryRenewal 保留不再渲染独立按钮；list/detail 响应扩展与 create/security-headers/cert-deploy 语义扩展不新增 Action）；**v1.6 跨模块 Action 5 项**（panelCertStatus/panelConfigDetail/panelCertRequest/panelCertDeploy/panelCertDetach）与 api-panel-core.md v3.4 接口一一对应（D0 §4：只消费、不复制实现）；**总 Action 41 = 自有 36 + 跨模块 5** |
| 2 | 字典 Key ↔ 04-business-enum.md 定稿枚举一一对应（S8） | ✅ **v1.8：13/13**（site_type/site_enabled/cert_source/acme_challenge/cert_status/site_log_type/panel_role/dns_provider + site_origin/include_coverage_status + **v1.8 web_server/tls_protocol/tls_cipher_preset**，取值逐字对齐 api 3.4）；新增 3 枚举已入池（04-business-enum.md）；pool pm / managed / phpCustom / phpInconsistent 与 v1.8 能力键 / protocolsSource 推导态不入字典（4.5、第 3 节已声明） |
| 3 | 所有 POST Action 均携带 X-CSRF-Token（拦截器统一注入） | ✅ |
| 4 | ADR-018 边界：readonly 按钮隐藏由前端 role 判断 + 后端 AUTH_008 双保险；site-source 路由级 roles 守卫 | ✅ |
| 5 | 错误文案与 api 3.4 错误码一一对应（**v1.8：SITE_001~032 / CERT_001~011 / AUTH 族**；v1.4 +SITE_015~020；v1.7 +SITE_021~026 与 SITE_009 语义扩展；**v1.8 +SITE_027~032、CERT_011 与 AUTH_012 字段级逐码给出呈现位置与处理动作**） | ✅ 第 1 节错误处理 + 各节交互流（4.1 迁移弹窗 / 4.2 导出 / 4.4 安全头与 TLS Card） |
| 6 | 查询条件仅含 API 真实参数（site/list 仅 enabled；cert/list 仅 source/status）——不虚构关键字搜索/时间范围 | ✅ 4.1/4.2 |
| 7 | 字典数据源偏差（无 dict/batch，前端常量）已声明 | ✅ 第 3 节 |
| 8 | 无 📎 Scm* 组件（无 vue3-engine 栈 profile，Naive UI 等价映射） | ✅ |
| 9 | 状态颜色方案按分册 3.1 语义映射；R-06「改不坏」承诺在 SITE_003 弹窗文案显性呈现（配置已自动回滚） | ✅ 第 3/4 节 |
| 10 | 时间展示本地时区、提交 ISO UTC（公共约定）；generatedAt 投影时刻呈现（D-01） | ✅ 4.1 |
| 11 | M3 验收主场景可达：Drawer 反代 Card 编辑（proxyUpdate）→ 保存 → 成功反馈含「站点已生效、其余站点无变化」语义 | ✅ 4.4 |
| 12 | 停用≠删除、接管不破坏、imported 不动源站文件等业务承诺在确认文案显性呈现（I-04/⚠️A16；v1.4：移出管理「文件、证书、运行状态都不变」、删除「证书本身保留」「网站根目录默认保留」「删除前的配置文件备份在 …」、安全响应头「手工编写的同名响应头会保留」） | ✅ 4.1/4.2 operList、4.1 删除/移出弹窗、4.4 安全响应头 Card |
| 13 | 新增入口「触发 → 弹窗 → Action → 接口」完整链路，确认类按钮不自带执行（v1.4） | ✅ 删除站点（operList 更多/Drawer 底部 → 强确认弹窗 → siteRemovePreview 预检 → 输入解锁 → siteDelete → POST /sites/site/delete）；移出管理（同入口 → 弹窗 → 预检 → siteUnmanage → POST /sites/site/unmanage）；重新管理（状态区入口 → 已移出弹窗 → NPopconfirm → siteManage → POST /sites/site/manage）；安全响应头（Drawer Card → NSwitch + NPopconfirm → siteSecurityHeaders → POST /sites/site/security-headers）——入口按钮均只打开弹窗/确认框 |
| 14 | 强确认先例一致：删除站点 NModal 两段警示 + 范围开关默认保留 + 输入锁定（app-mgmt D-07 同构），服务端另有来源/文件独占/根目录处理预检三重守卫（v1.4；2026-11-30 用户裁决：根目录改为移入回收站，开关文案统一为可还原口径） | ✅ 4.1 删除站点强确认 |
| 15 | 按来源分流终点动作，界面不并列两个入口；readonly 同步负空间（v1.4） | ✅ 4.1 operList / 4.4 底部；readonly 文档第 2 节负空间 19→24 |
| 16 | 配置加载目录提示覆盖 ok-有未加载站点 / ok-无可写目录 / partial / unknown / otherLoadedDirs 五态，文案为自然语言并给出处理方法；面板不代改主配置（v1.4，⚠️A21） | ✅ 4.1 全局提示 |
| 17 | 用户可见文案无内部术语（纳管/凭据/治理/落点/回显/幂等/落地块 等不出现于 v1.4 新增文案；新增文案以「面板创建 / 存量导入 / 移出管理 / 重新管理 / 安全响应头 / 配置文件 / 网站根目录」表述） | ✅ 4.1/4.4 v1.4 新增段落（既有 v1.0 文案中的「未纳管」等历史用词不在本轮改动范围，记录于批次报告范围外发现） |
| 18 | 面板访问证书的呈现与操作完整（v1.6）：顶部卡（来源 / 覆盖域名 / 有效期 / 是否相符 / 当前 HTTPS 模式与待重启）数据源与动作齐备；行级「已安装到面板」tag、「安装到面板 / 从面板解除」行操作按 installedOnPanel 与状态分流；面板解除与站点「解除部署」两条路径明确区分（CERT_006 误用订正，D0 P4/R4）；域名不符警示与「为当前域名申请」替换式口径与 panel-core 设置页一致；readonly 卡片只读可见、写操作全负空间 | ✅ 4.2 面板访问证书卡 + operList |
| 19 | **v1.7 PHP-FPM pool 与站点 PHP 版本（ADR-038 待复核）**：pool 清单按版本分组、存量 pool 只读（不渲染编辑 / 删除）；pool 表单校验与 api AUTH_012 字段级同源（名 / 保留 www / 用户组 / 进程数组合 / 限额）；删除引用守卫（SITE_022）与切换目标（SITE_025 / SITE_009）弹层内呈现；SITE_023 已恢复写前内容、SITE_024 配置已保存但重启失败（配置保留 + 重启引导）如实呈现；保存前明示「将重启 PHP-FPM 服务」；目标版本服务未运行带提示放行（不自动启动）；站点 PHP 版本 / pool 读时推导呈现（自定义 / 不一致标记），切换只改该 server 块 fastcgi_pass | ✅ 4.5.1 / 4.5.2 / 第 1 节 |
| 20 | **v1.8 安全响应头逐项自定义（ADR-041 待复核）**：Card 四项逐行（开关 + 取值控件：HSTS 输入、其余白名单 NSelect）、手工同名行「手工配置（保留）」禁用不改、HSTS 仅 HTTPS 可开（前端禁用 + SITE_015 内联回弹）、保存走 items 全量期望集（POST /sites/site/security-headers `{siteId, items}`）、applied/updated/removed/kept 反馈、零变化不写回不审计；legacy `{enabled}` 模式前端不再使用（兼容保留）；仅 nginx（Apache/Caddy 灰态 + SITE_029） | ✅ 4.4 安全响应头 Card / 第 1 节 |
| 21 | **v1.8 TLS 与 OCSP（ADR-041 待复核）**：TLS 版本复选（至少一项）+ 套件预设 NSelect（default/modern/intermediate/custom + config 沿用）+ custom 字符串校验 + OCSP 开关；non-HTTPS 不渲染控件并提示；SITE_027/028 内联原因回弹、AUTH_012 字段级；保存走 siteTls（protocols 恒提交、cipherPreset 按需、ocspStapling 恒提交）；读时推导展示 protocolsSource；仅 nginx、作用于当前所选 server 块；只读角色只读呈现 | ✅ 4.4 TLS 与 OCSP Card / 第 1 节 |
| 22 | **v1.8 证书导出 / 多 Web 服务器 / 配置迁移（ADR-041 待复核）**：导出证书行操作（非 pending 行；NPopconfirm 含私钥提醒；blob 下载成功流；CERT_011 reason 映射；CERT_001 刷新）；证书部署/解除与引用站点标注后端；site-list「Web 服务器」列 + webServers 后端摘要（不可用 reason tooltip）+ 新建弹窗后端选择（不可用禁用；Apache/Caddy 仅 static/reverse_proxy）+ 能力矩阵按后端隐藏/灰态不支持入口；loaded=false nginx 行「更多 ▾ › 迁移到已加载目录」确认弹窗（SITE_031 八 reason 内联 / SITE_032 move_failed、rollback_failed 强提示 / SITE_003 回滚 / SITE_004 保留新位置 + 重载按钮 / warnings 常驻不静默）；无新增路由；readonly 同步见 readonly v1.8（Action 8 不变、负空间 30→33） | ✅ 4.1 / 4.2 / 4.4 / 第 1 节 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.8 | 2026-12-21 | action_added + interface_changed + rule_added | v0.8.1 B3 证书导出 / 安全响应头逐项自定义 / TLS 与 OCSP / Apache·Caddy 适配 / 未加载配置块迁移（数据源升 api-site-mgmt.md v3.6 D-32~D-37 / prd-site-mgmt.md v1.6 4.12 节 FR-40~46 ⚠️A26~A29〔ADR-041 设计默认待复核〕 / FL v1.7）：①**Action 33→36（自有 +3）**：siteTls（POST /sites/site/tls）、siteMigrateConfig（POST /sites/site/migrate-config）、certExport（GET /sites/cert/export）；跨模块 5 Action 不变（总 41）；②**第 1 节**：错误处理 +SITE_027~032 / CERT_011 / AUTH_012 字段级（逐码给出呈现位置与映射），状态管理 +webServers/迁移/导出态；③**第 2 节**：Action 表 +3 行、siteSecurityHeaders 说明改逐项编辑；S7 36/36；④**第 3 节**：字典 +web_server / tls_protocol / tls_cipher_preset（10→13 Key）+ 颜色方案 + 偏差声明更新；⑤**4.1 站点列表**：后端可用性空态三态（全不可用空态 / nginx 不可用但 Apache·Caddy 可用提示条 / nginx 可用）、+「Web 服务器」列、操作列宽度 260→280、状态区 +webServers 后端探测摘要、多 Web 服务器能力矩阵说明、加载提示补迁移入口、operList「更多 ▾」+「迁移到已加载目录」（nginx && loaded=false）、新建弹窗 +Web 服务器字段与类型过滤及 SITE_029/030/005 后端标注、**迁移配置到已加载目录确认弹窗**（说明/成功/warnings/SITE_031 八 reason/SITE_032/SITE_003/SITE_004）；⑥**4.2 证书**：引用站点 tooltip 附后端、部署/解除选项附后端与后端分派、operList +「导出证书」（非 pending、NPopconfirm 含私钥提醒、blob 下载、CERT_011 reason 映射）；⑦**4.4 Drawer**：**9 Card**（+「TLS 与 OCSP」Card：协议复选/套件预设与 custom/OCSP 开关与前置提示/SITE_027·028 映射/只读呈现/灰态）；安全响应头 Card 改为逐项自定义（四项行控件、手工保留禁用、HSTS 仅 HTTPS、items 保存、applied/updated/removed/kept 反馈）；基本信息编辑仅 nginx、Apache/Caddy 适用 Card 与灰态口径、location/Raw/日志/PHP Card 后端限定；⑧第 5~7 节：表单形态补记、9 Card、路由零新增；⑨第 8 节检查 1/2/5 更新 + 第 20/21/22 项；readonly 同步见 readonly v1.8（Action 8 不变、负空间 30→33） |
| v1.8（Gate 1 订正，不升版本） | 2026-12-21 | content_changed | Gate 1 订正落实（05-reports/gate1-v081-B3-2026-12-20.md，用户裁定 2026-12-21）：①**W-05**——4.1 多 Web 服务器能力矩阵 Apache/Caddy 可做项「重载」改「重启」（经既有 SysdGateway.RestartUnit，连接短暂中断）；4.2 部署弹窗说明 Apache/Caddy 校验后重启、成功 toast 改「已部署并生效」（nginx 重载 / Apache·Caddy 重启）；②**I-04**——4.4「TLS 与 OCSP」Card 非 HTTPS/非 nginx 判断改以 `detail.tls === null`（恒为 null）为准；③头部最后更新同步 |
| v1.7（Gate 1 订正，不升版本） | 2026-12-21 | content_changed | Gate 1 订正落实（05-reports/gate1-v081-B2-2026-12-20.md，用户裁定 2026-12-21）：①**W-03**——4.5.2 新建 PHP 站点弹窗补「就地新建 pool」入口链路与失败分支（仅 type=php_fpm 且已装版本非空渲染「新建 pool」按钮；内嵌表单字段/校验同 4.5.2 pool 新建、复用 phpPoolCreate 并携带当前所选 phpVersion；pool 失败就地提示、建站表单保持打开且已填内容不丢、建站不自动提交；成功后自动选中；建站提交失败不回滚已建成 pool；建站成功正常关闭），4.1 字段表同步；②**W-06**——4.5.1 / 4.5.2 补版本清单读取失败态（versionSourceAvailable=false：版本选择禁用并提示、不虚构候选，pool 清单照常呈现，「新建 pool」入口按已装版本为空不渲染）；③**W-07**——4.4 详情 Drawer 表补「PHP 版本」Card（v1.7 共 8 Card，替换原「v1.4 共 7 Card」口径）、第 8 节第 5 项错误码范围改 SITE_001~026（含 SITE_009 语义扩展与 SITE_021~026） |
| v1.7 | 2026-12-21 | action_added + content_changed | v0.8.1 B2 PHP-FPM pool 管理与站点 PHP 版本切换增量（数据源升 api-site-mgmt.md v3.5 D-28~D-31 / prd-site-mgmt.md v1.5 4.11 节 FR-35~39 ⚠️A25〔ADR-038 设计默认待复核〕 / FL v1.6）：①**Action 28→33**（自有 +5：phpPoolsDetail / phpPoolCreate / phpPoolUpdate / phpPoolDelete / sitePhpSwitch；phpPoolsList 放开两角色并升级为完整清单，S7 33/33）；②**字典零新增**（4.5 声明 pool pm / managed / phpCustom / phpInconsistent 不入字典）；③新增 4.5「PHP-FPM pool 管理与站点 PHP 版本切换」：4.5.1 站点「PHP 版本」列 / Drawer Card / 切换 NSelect+NPopconfirm / 作用范围；4.5.2 工具栏「PHP-FPM pool」Drawer（按版本分组清单、新建 / 编辑 NModal、查看配置只读 Modal、删除强确认、服务重启提示、结果呈现）与新建 PHP 站点弹窗 pool 分组选择；④第 1 节错误处理 +SITE_009 语义扩展 / SITE_021~026 / AUTH_012 字段级；⑤第 8 节检查 1/2 修订 +19 新增。**路由不变**（Drawer 与弹窗内承载）；readonly 同步（pool 清单 / 详情只读可见，写入口负空间） |
| v1.0 | 2026-11-12 | initial | 首次生成：3 页面（site-list hybrid + cert-list config + site-source code）+ 1 详情 Drawer（6 Card）+ 18 Action、7 字典 Key、2 列表页/5 弹窗表单/0 独立表单路由/0 独立详情路由 |
| v1.1 | 2026-11-16 | interface_added / interface_changed | 增量 D4（v0.1.2 用户反馈三项，数据源 api-site-mgmt.md v1.2）：**Action 18→20**（+certRenew 更新证书〔acme 行，D-18 失败分流呈现〕/+certReplace 替换证书文件〔imported 行，PEM 粘贴〕；certRetryRenewal 保留兼容不渲染独立按钮）；**site-list 聚合条目**（⚠️A18/D-17：同源文件同域名多块合并行、监听列合并 80/443、行展开 blocks 块清单、组级启停顺序逐块、证书列组内最优）；**详情 Drawer 块清单区**（多块条目块级切换详情）；**申请弹窗挑战文案对齐「文件验证 HTTP-01」+自动落点说明**（⚠️A19/D-19）；错误处理 +CERT_008；字典 Key 零变化（7 项） |
| v1.2 | 2026-11-16 | interface_added / enum_value_added / enum_added | DNS-01 增量 D4（Gate 1 改判 P2，数据源 api-site-mgmt.md v2.0 ⚠️A20/D-20）：**Action 20→23**（+dnsCredList/dnsCredCreate/dnsCredDelete，admin 专属）；申请弹窗挑战方式 +「DNS-01（自动 TXT，泛域名，需 DNS 凭证）」+ 域名来源二选一（站点/手动输入含泛域名）+ 凭证选择（清单空引导配置）；**DNS 凭证管理弹窗**（列表零回显+新建 provider 驱动表单+删除引用警示）；证书挑战列 dns_01 呈现；字典 +dns_provider（8 Key，acme_challenge 扩值）；S7 23/23 |
| v1.3 | 2026-11-23 | 增量 | 宝塔式重组 D4（ADR-033）：/sites 由单页站点列表改为三分栏——「网站」（既有内容原样迁入）/「Python 项目」/「Node 项目」（嵌入 app-mgmt 项目面板）；分栏由地址栏参数 tab 持久化；Action 与既有交互零变化 |
| v1.4 | 2026-11-30 | interface_added / interface_changed / enum_added | v0.7 迭代 D4（数据源 api-site-mgmt.md v3.0，D0 A1/A2/B1/C8）：**Action 23→28**（+siteRemovePreview GET /sites/site/remove-preview〔admin〕/ siteDelete / siteUnmanage / siteManage / siteSecurityHeaders，后四项 POST admin+CSRF）；**site-list**：来源列（site_origin + 旧版建站标注）、域名后加载标记、配置加载目录提示五态（ok-有未加载站点 / ok-无可写目录 / partial / unknown / otherLoadedDirs）、状态区（检测状态 tag + 「已移出的站点 (N)」入口）、operList「更多 ▾」按来源折叠终点动作；**删除站点强确认**（NModal 两段警示 + 根目录范围开关默认保留 + 输入主域名解锁；不可删除情形与根目录不可删原因如实呈现）；**移出管理弹窗**（面板证书守卫引导）；**已移出的站点弹窗**（两角色可看，admin 可重新管理）；**Drawer**：标题来源 tag、新增「安全响应头」Card（7 Card；NSwitch + NPopconfirm，nginx 继承规则固定提示）、底部终点动作区；证书列表删除行零引用口径；新建站点 SITE_020 处理；错误处理 +SITE_015~020；字典 +site_origin/include_coverage_status（10 Key）；第 8 节自查 12→17 项；S7 28/28。**2026-11-30 用户裁决修订（不另升版本）**：删除站点强确认的根目录处理由「同时删除（不可恢复）」改为「同时把网站根目录移入回收站」（可在文件管理的回收站还原）；预检字段 rootRemovable → rootTrashable（+Cause/Message），请求字段 deleteRoot → trashRoot；预检不通过只禁用开关；新增「站点删除成立但根目录未移入回收站」的常驻告警呈现与「前往文件管理 / 回收站」引导。Gate 1 订正（2026-11-30，v1.5 内承载）：v1.4 行内「待主会话写入枚举池」已于 v1.5 改为已入池 |
| v1.5 | 2026-11-30 | field_added / rule_changed | Gate 1 订正（05-reports/gate1-v07-site-mgmt-2026-11-30.md，主会话裁定；数据源 api-site-mgmt.md v3.1）。**field_added**（W-06）：建站弹窗接入 SITE_005 data.unmanaged——为 true 时提示「这个站点之前被移出管理」+「查看已移出的站点」入口（不做自动重新纳入），为 false 维持「同域名+端口站点已存在」；**订正**：W-05 加载提示 partial 分支改读 coverage.reason（服务端给定的自然语言原因）；W-08 回收站还原文案补前提（不在文件管理管理范围内时需先调整管理范围）；I-06 删除弹窗——SITE_004 后「确认删除」禁用直到重新输入、root_trash_skipped 明确走通用 warnings 分支、trashId / trashOriginalPath / trashSize / deletedBlockIds / reloaded 标注仅日志 / 调试用；W-03 第 3 节注与第 8 节 #2 改为已入池；W-04 FX 注计数 12 → 17 项；数据源指针 v3.1。Action 零变化（28），S7 28/28；**代码对齐补记（不升版本，2026-12-01）**：4.4 详情抽屉块级切换的边界明确（当前块初值、开关取所选块 enabled、全部按 siteId 的操作作用于所选块、清单区两角色可见、写请求期间禁用切换）——v1.1 D-17 的「块清单区 + 块级切换」此前未落码（抽屉操作固定作用于聚合组首块），随 v0.7.0 补发落码（2026-12-01） |
| v1.6 | 2026-12-01 | interface_added / rule_changed | 面板证书生命周期增量 D4（数据源 api-site-mgmt.md v3.2 + api-panel-core.md v3.4 D-P26，输入 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F3~F5）：**Action 28→33**（自有 28 零变化 + 跨模块 5 项 panelCertStatus / panelConfigDetail / panelCertRequest / panelCertDeploy / panelCertDetach，均挂 cert-list 页）；**证书页顶部 +「面板访问证书」卡**（来源 / 覆盖域名 / 有效期 / 与当前绑定域名是否相符〔domainMismatch 警示与「为当前域名申请」替换式入口〕/ 当前 HTTPS 模式与待重启 tag；操作「为当前域名申请」「安装已有证书」「从面板解除」；两角色可看、写操作 admin）；**证书行**——主域名列 +「已安装到面板」tag（cert/list 条目 +installedOnPanel 指纹比对）、operList +「安装到面板」（valid/expiring_soon 且域名覆盖时可点）与「从面板解除」（installedOnPanel 行）；**订正**——面板证书的解除不再走按站点寻址的「解除部署」（CERT_006 面板场景误用，D0 P4/R4；「解除部署」注仅面向站点部署关系）；第 1 节错误处理沿用既有码 + 跨模块 CERT_001/PANEL_015 分流文案；第 8 节自查 17→18 项；字典/路由零变化；readonly v1.5 同步（卡只读可见、负空间 24→26）；**Gate 1 订正（不升版本，2026-12-01，W-07）**：行操作「安装到面板」禁用规则订正——installedOnPanel 行改为「渲染为禁用 + tooltip」（原「不渲染」）以与卡内弹窗同款；面板未绑定域名（bindDomain=null）时不按域名禁用（后端视为相符）；卡内「安装已有证书」弹窗补同款行级禁用；PANEL_015 文案统一为固定两态单句（「证书不适用于当前绑定的域名」/「证书尚未签发成功或已失效」）；**主会话订正（2026-12-01，不升版本）**：域名不符警示文案与 panel-core 设置页 Card 4 统一为「当前证书属于旧域名 {certDomains}，与绑定域名 {bindDomain} 不符，浏览器可能提示证书与访问域名不一致。需要为新域名单独申请证书」——两页同一句话，D0 §4 口径不变 |

> FX 质量清单说明：FX-001~FX-141 逐条清单文件未随引擎 0.5.2 payload 发布（find 验证仅命中无关的 java-microservice 后端清单；分册仅列编号范围），本节按分册 9 节结构逐节落实，并以第 8 节 **v1.8 起 22 项**全局一致性自查替代可机械执行部分（account-auth/monitoring/service-mgmt/file-manager 四模块同先例；v1.0 起 17 项 → v1.6 18 项 → v1.7 19 项 → v1.8 22 项）；全量 141 项留待 Gate 1 validation 执行。

## 增量 v1.3（2026-11-23）：宝塔式重组 D4——网站管理页三分栏

> 依据 baota-restructure-design-2026-11-23.md 第二、九章。本节是权威增量。

- **页面结构**：/sites 改为 NTabs 三分栏，顺序与标识：「网站」site（默认）/「Python 项目」python /「Node 项目」node。当前分栏写入地址栏参数 tab（/sites?tab=node 可直达；刷新与分享后保持）。
- **「网站」分栏**：第 4 节既有全部内容与交互原样迁入，零行为变化。
- **「Python 项目」「Node 项目」分栏**：嵌入 app-mgmt 项目面板——规格见 ../app-mgmt/app-mgmt.md v1.1（同一面板组件按运行时属性分别实例化），Action 属 app-mgmt。
- **分栏切换的实现约束**（2026-11-23 真实浏览器核对后补充）：NTabs 不加切换动画（与其它页签页一致）；三个分栏节点各自带 `key`。两个项目分栏是同一个组件按运行时各挂一份，NTabs 每次只渲染当前分栏这一个子节点，节点不带 `key` 时切换会被当成同一个节点改了属性，面板的初始化不会重跑——从监控页「项目」入口先进 Python 再切 Node，Node 分栏会沿用 Python 的数据与表单默认值。带上 `key` 后切换是「卸载旧的 + 挂载新的」，面板里的轮询随卸载停止（sites-hub-mount.test.ts 把关）。
- **不变**：SSL 证书独立页、站点源码页 /sites/:siteId/source、第 2 节 Action 定义、第 8 节全局一致性各项。

## 增量 v1.4（2026-11-30）：v0.7 迭代 D4——加载提示 / 删除与移出管理 / 安全响应头

> 依据 d0-clarification-v0.7-iteration-2026-11-30.md §1 A1/A2/B1/C8 与 api-site-mgmt.md v3.0（D-22~D-27）。本节是权威增量；第 1~4 节、第 5 节、第 8/9 节已同步。所有新增入口均归属「网站管理 › 网站」分栏（site-list）与站点详情 Drawer；SSL 证书页仅「删除」确认文案增零引用口径。

| 条目 | 入口 | 触发 → 弹窗 → Action → 接口 | 关键约束 |
|------|------|---------------------------|---------|
| A1 配置加载目录提示 | site-list 列表上方（两角色） | 随 siteList（GET /sites/site/list）响应的 coverage 渲染五态提示条；「新建站点」在 ok-无可写目录时禁用 | 不代改 nginx 主配置；提示给出处理方法；partial/unknown 时如实说明不确定 |
| A2 证书识别订正 | cert-list operList「删除」 | 现有 certDelete 链路；imported 且 referencedSites 为空的行确认文案改为「只移除面板记录」 | 面板自有非站点配置不进站点列表（页面无需呈现） |
| B1 删除站点 | operList「更多 ▾ › 删除站点」/ Drawer 底部「删除站点」（origin=panel） | 打开 NModal → siteRemovePreview（GET /sites/site/remove-preview）→ 两段警示 + NSwitch「同时把网站根目录移入回收站」（默认关）+ NInput 输入主域名解锁 → 「确认删除」→ siteDelete（POST /sites/site/delete `{siteId, trashRoot}`）→ 刷新 siteList | fileShared=true 不可删并引导拆分；rootTrashable=false 时根目录开关禁用并显示原因（rootTrashableMessage），仍可只删配置；SITE_003 回滚 / SITE_004 已删除需手动重载且根目录未处理 / SITE_016~018 如实呈现；移入回收站失败=站点删除成立 + 常驻告警（不包装成失败、不静默） |
| B1 移出管理 | operList「更多 ▾ › 移出管理」/ Drawer 底部「移出管理」（origin=existing） | 打开 NModal → siteRemovePreview → 说明文案 → 「确认移出」→ siteUnmanage（POST /sites/site/unmanage）→ 刷新 siteList | unmanageBlocked=true 不可移出，列出仍部署的面板证书并引导去证书页；可逆 |
| B1 已移出的站点 / 重新管理 | 状态区「已移出的站点 (N)」（两角色可进入） | 打开 NModal（数据=siteList.unmanagedItems）→ 行内「重新管理」NPopconfirm → siteManage（POST /sites/site/manage `{id}`）→ 刷新 siteList 与弹窗 | 重新管理仅 admin；readonly 无操作列 |
| C8 安全响应头开关 | Drawer「安全响应头」Card（admin） | NSwitch → NPopconfirm → siteSecurityHeaders（POST /sites/site/security-headers `{siteId, enabled}`）→ 刷新 Drawer + 列表 | 作用于当前所选 server 块；未启用 HTTPS 不可开启（SITE_015 内联提示并回弹）；关闭只移除面板预设项，kept 非空时如实告知；nginx 继承规则固定提示 |

- **7 项交互确认 v1.4 落点**：查询条件零新增（已移出清单随列表返回，不加筛选参数）；表格列 +「来源」、主域名后加载标记；operList +「更多 ▾」（按来源二选一）；表单分组 +删除强确认弹窗（两段警示 / 范围开关 / 输入锁定）；详情 Card +「安全响应头」与底部终点动作区；页面类型不变（site-list 仍为 hybrid）。
- **状态管理**：sitesStore 增 coverage 与 unmanagedItems 缓存（随每次 siteList 覆盖）；弹窗在途态为组件局部 ref，不入 store。
- **路由**：零新增路由（弹窗全部挂在 site-list 页面内）。

## 增量 v1.8（2026-12-21）：v0.8.1 B3 证书导出 / 安全响应头逐项自定义 / TLS 与 OCSP / Apache·Caddy 适配 / 未加载配置块迁移

> 依据 prd-site-mgmt.md v1.6 4.12 节 FR-40~46 与 ⚠️A26~A29（设计默认待复核）、FL v1.7、api-site-mgmt.md v3.6（D-32~D-37）与 d0-clarification-v081-2026-12-20.md §1.1 第 8 项；**ADR-041** 为设计默认、待用户复核。本节是权威增量；第 1~9 节相关行已同步（标 **v1.8**）。页面类型与路由零新增；跨模块 5 Action 不变；不新增独立详情页。

| 条目 | 入口 | 触发 → 弹窗 / Card → Action → 接口 | 关键约束 |
|------|------|-----------------------------------|---------|
| 证书导出 | cert-list operList「导出证书」（非 pending 行，admin） | NPopconfirm（含私钥提醒）→ certExport（GET /sites/cert/export?certId=，blob 接收）→ 浏览器下载 `{主域名}-cert-bundle.zip` + toast | ZIP 成员 fullchain.pem / privkey.pem / meta.json；CERT_011 reason 映射（acme_material_missing / imported_key_missing / read_failed）；CERT_001 刷新；服务端写响应头前记 security 审计 cert_exported；只读不渲染 |
| 安全响应头逐项自定义（修订 v1.4） | 4.4 Drawer「安全响应头」Card（仅 nginx） | 四项逐行（NSwitch + 取值控件）→「保存安全响应头」→ siteSecurityHeaders `{siteId, items:[{name, value, enabled}]}` → 重拉 detail + 列表 | 手工同名行「手工配置（保留）」禁用不改；HSTS 仅 HTTPS 可开（SITE_015 内联回弹）；取值前端预校验（HSTS 正则 / 白名单）+ AUTH_012 字段级兜底；applied/updated/removed/kept 反馈，零变化不写回不审计；legacy `{enabled}` 前端不再使用；Apache/Caddy 灰态（SITE_029） |
| TLS 与 OCSP | 4.4 Drawer「TLS 与 OCSP」Card（仅 nginx 且已启用 HTTPS 可编辑） | 协议复选（TLS 1.2 / 1.3，至少一项）+ 套件 NSelect（default / modern / intermediate / custom；config 沿用不提交）+ custom 字符串 + OCSP 开关 →「保存 TLS 与 OCSP 设置」→ siteTls `{siteId, protocols, cipherPreset?, cipherString?, ocspStapling}` → 重拉 detail + 列表 | SITE_027 no_https 内联提示；SITE_028 reason 映射（no_certificate / cert_unreadable / chain_incomplete / no_resolver）开关回弹；AUTH_012 字段级；protocols 恒提交、cipherPreset 按需、ocspStapling 恒提交；protocolsSource 读时推导呈现；关闭 OCSP 仅移除 stapling 两行；只读角色只读呈现；Apache/Caddy 灰态 |
| 多 Web 服务器 | 4.1 列表「Web 服务器」列 + 状态区后端摘要 + 新建弹窗 Web 服务器字段；4.4 Drawer 标题 tag 与 Card 按能力矩阵 | 随 siteList（webServers）实时呈现；新建弹窗选后端 → siteCreate +webServer（默认 nginx） | 不可用后端选项禁用 + reason tooltip；Apache/Caddy 仅 static / reverse_proxy（php_fpm 禁用，SITE_029）；建站后不可改后端；nginx 不可用但 Apache/Caddy 可用时不渲染整页空态；不支持的入口按能力矩阵隐藏或灰态；SITE_030 兜底 |
| 未加载配置块迁移 | 4.1 operList「更多 ▾ › 迁移到已加载目录」（仅 nginx && loaded=false 行，admin） | 确认弹窗 →「确认迁移」→ siteMigrateConfig `{siteId}` → 成功 toast + warnings 常驻 + 刷新 siteList | 无输入锁定（可逆：快照 + 失败移回）；SITE_031 八 reason 弹窗内联；SITE_032 move_failed 保持打开 / rollback_failed 关闭并强提示；SITE_003 回滚弹窗（恢复原位）；SITE_004 保留新位置 + 重载按钮；old/new siteId 变化提示；只影响 nginx 单站点独占文件 |

- **7 项交互确认 v1.8 落点**：查询条件零新增（后端状态随 siteList 返回，不新增筛选参数）；表格列 +「Web 服务器」；operList +「更多 ▾ › 迁移到已加载目录」与证书行「导出证书」；表单分组 +新建弹窗 Web 服务器（后端驱动类型过滤）与迁移确认弹窗；详情 Card 8→9（+「TLS 与 OCSP」、安全响应头 Card 逐项化）；页面类型不变（site-list 仍为 hybrid）。
- **状态管理**：sitesStore +webServers 与迁移在途态；certsStore +导出在途态；Drawer 安全头/TLS 编辑态为组件局部（按 detail 重载，不入 store）。
- **路由**：零新增路由（TLS/安全头挂在 Drawer，迁移/导出挂在列表弹窗与行操作）。
