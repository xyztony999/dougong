# PageSpec · site-mgmt · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.6 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-01（v1.6 面板证书生命周期增量（数据源 api-site-mgmt.md v3.2 + api-panel-core.md v3.4 D-P26，输入 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F3~F5）：证书页顶部 +「面板访问证书」卡（来源 / 覆盖域名 / 有效期 / 与当前绑定域名是否相符 / 当前 HTTPS 模式与待重启；操作含「为当前域名申请」「安装已有证书」「从面板解除」——跨模块消费 panel-core 接口）；证书行 +「已安装到面板」标识与「安装到面板」「从面板解除」行操作（cert/list 条目 +installedOnPanel 指纹比对；面板解除不再走按站点寻址的「解除部署」，CERT_006 面板场景订正）；**跨模块 Action +5**（panelCertStatus / panelConfigDetail / panelCertRequest / panelCertDeploy / panelCertDetach，本模块自有 28 Action 零变化）） |
| 用户类型 | admin |
| 唯一数据源 | 02-detailed/api/api-site-mgmt.md v3.2（本模块接口）；「面板访问证书」卡与行操作另消费 02-detailed/api/api-panel-core.md v3.4（跨模块，见第 2 节注） |
| 组件体系 | Vue 3 + Naive UI（knowledge/architecture-choices 栈版本表；不使用 vue3-engine 栈 Scm* 组件）；Monaco Editor（nginx 语法高亮，idea.md §5.3 选型） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-site-mgmt.md v3.2 D-01~D-27；v1.6 面板访问证书卡另依据 api-panel-core.md v3.4 D-P26 与 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F3~F5）+ ADR-018/024 + FL v1.5 + PRD v1.4 FR-01~34 + d0-clarification-v0.7-iteration-2026-11-30.md A1/A2/B1/C8 推导，标注于各节；v1.4 强确认沿 app-mgmt 删除先例（两段警示 + 输入锁定，⚠️A5/D-07） |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | site-mgmt（域前缀 /sites） | api 3.1 |
| 业务类型 | master_data 子形态 + 工具动作混合（certificate：数据生命周期六状态机 ADR-024；site：配置投影 + 运维动作集合） | 分册 2.1 判据；api 1.4 功能类型判定 |
| 页面类型 | site-list = **hybrid**（列表 + 详情 Drawer 多区块组合 + 日志 Tab）；cert-list = config；site-source = **code**（Monaco 第三方组件深度集成） | 分册 2.2；service-mgmt Drawer 先例、file-manager edit 页先例 |
| UI 框架 | Naive UI（NDataTable/NForm/NModal/NPopconfirm/NTabs/NDrawer/NAlert/NTag/NSwitch/NInput/NCheckbox）+ Monaco Editor | 栈版本表 |
| 状态管理 | Pinia：sitesStore（列表投影缓存/generatedAt/刷新/配置加载目录结论/已移出站点清单）、certsStore、枚举常量 store | 栈版本表 |
| 错误处理 | 统一拦截器按 api 3.4 code 分流：AUTH_001/002→跳登录、AUTH_003→提示刷新、AUTH_008→边界原因提示（ADR-018）；SITE_002→提示刷新列表、SITE_003→回滚 diff 弹窗（配置已回滚）、SITE_004→「配置已保存但重载失败」+output、SITE_010→基线冲突弹窗、SITE_011→日志空态、SITE_012→空态引导、SITE_013→「快照失败未做修改」、CERT_002→状态提示、CERT_003→引导复用部署、CERT_004→失败原因展示（certRenew 失败附迁移后状态呈现）、CERT_005→引用站点清单引导解除、CERT_008→PEM 非法提示（替换证书文件弹窗内联）。**v1.4 新增码**：SITE_015→「该站点未启用 HTTPS，无法开启安全响应头」（安全响应头区块内联提示）；SITE_016→「面板创建的站点请使用删除，存量导入的站点请使用移出管理」+ 刷新列表（站点来源可能已变化）；SITE_017→删除弹窗内列出同一配置文件里的其他站点 + 「去源码编辑拆分」引导，不可继续删除；SITE_018→删除弹窗内说明网站根目录未能移入回收站的原因（优先呈现 data.message；此时配置文件未删除、站点仍在），弹窗保持打开并刷新预检；SITE_019→移出管理确认框内列出仍部署着的面板证书 + 「去证书页解除部署」引导，不可继续移出；SITE_020→「新建站点」按钮禁用并提示「nginx 没有加载任何可用于写入站点配置的目录」（处理方法同 4.1 加载提示） | api 3.4 错误码表（v3.0） |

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
| siteSecurityHeaders | POST | /sites/site/security-headers | site-list（Drawer 安全响应头 Card 开关；v1.4 新增） | admin | ✓ |
| logTail | GET | /sites/log/tail | site-list（Drawer 日志 Card Tab） | admin+readonly | — |
| nginxReload | POST | /sites/nginx/reload | site-list 工具栏 | admin | ✓ |
| phpPoolsList | GET | /sites/php-pools/list | site-list（新建弹窗数据源） | admin | — |
| certList | GET | /sites/cert/list | cert-list | admin+readonly | — |
| certRequest | POST | /sites/cert/request | cert-list（申请弹窗） | admin | ✓ |
| certDeploy | POST | /sites/cert/deploy | cert-list（部署弹窗） | admin | ✓ |
| certUndeploy | POST | /sites/cert/undeploy | cert-list（解除部署弹窗） | admin | ✓ |
| certRetryRenewal | POST | /sites/cert/retry-renewal | cert-list operList（v1.1 起由「更新证书」统一承载，本 Action 保留兼容不再渲染独立按钮） | admin | ✓ |
| certRenew | POST | /sites/cert/renew | cert-list operList「更新证书」（v1.1 新增） | admin | ✓ |
| certReplace | POST | /sites/cert/replace | cert-list operList「替换证书文件」（v1.1 新增，imported 行） | admin | ✓ |
| certDelete | POST | /sites/cert/delete | cert-list operList | admin | ✓ |
| dnsCredList | GET | /sites/dns-credential/list | cert-list（DNS 凭证管理弹窗） | admin | — |
| dnsCredCreate | POST | /sites/dns-credential/create | cert-list（DNS 凭证管理弹窗） | admin | ✓ |
| dnsCredDelete | POST | /sites/dns-credential/delete | cert-list（DNS 凭证管理弹窗） | admin | ✓ |
| panelCertStatus | GET | /panel/cert/status | cert-list「面板访问证书」卡（v1.6 新增，跨模块=panel-core） | admin+readonly | — |
| panelConfigDetail | GET | /panel/config/detail | cert-list「面板访问证书」卡（https 组：当前模式 / 启动时模式 / 待重启；v1.6 新增，跨模块=panel-core） | admin+readonly | — |
| panelCertRequest | POST | /panel/cert/request | cert-list「面板访问证书」卡「为当前域名申请」（v1.6 新增，跨模块=panel-core） | admin | ✓ |
| panelCertDeploy | POST | /panel/cert/deploy | cert-list 行操作「安装到面板」与卡「安装已有证书」（v1.6 新增，跨模块=panel-core） | admin | ✓ |
| panelCertDetach | POST | /panel/cert/detach | cert-list 行操作「从面板解除」与卡内按钮（v1.6 新增，跨模块=panel-core） | admin | ✓ |

> S7 一致性：28 Action 与 api-site-mgmt.md v3.2 28 接口一一对应（无未覆盖接口、无虚构接口；cert/request 单接口覆盖三挑战方式——challenge 参数区分；certRetryRenewal 前端不再渲染独立按钮由 certRenew 统一承载、Action 与契约保留；v1.4 新增 siteRemovePreview/siteDelete/siteUnmanage/siteManage/siteSecurityHeaders 五项——site/list 响应扩展〔coverage / unmanagedItems / 条目 origin·legacy·siteType·loaded〕与 site/detail 扩展〔securityHeaders〕不新增 Action；**v1.6：cert/list 条目 +installedOnPanel 不新增 Action**）。**v1.6 跨模块 Action +5**（panelCertStatus / panelConfigDetail / panelCertRequest / panelCertDeploy / panelCertDetach）——与 api-panel-core.md v3.4 接口一一对应（其一接口多页面消费：panel-core 设置页 PageSpec 另有同名 Action，属不同页面实例），本模块自有 28 Action 零变化；页面只消费、不复制实现（D0 §4）。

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

**数据源规范偏差声明**：不实现 `POST /{domain}/dict/batch`（分册 3.6）——面板单机、枚举全部固定值（v1.4 共 10 个字典 Key），字典由前端 TS 常量提供（从 04-business-enum.md 定稿值生成 `enums.ts`，单一事实源；account-auth/monitoring/service-mgmt/file-manager 同偏差先例）。此偏差为设计决策，待 Gate 1 复核。**v1.4 注**：site_origin 与 include_coverage_status 为本轮新增枚举，已入池（04-business-enum.md），`enums.ts` 据此生成；取值以 api-site-mgmt.md 3.4 为准。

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

## 第 4 节 列表页

### 4.1 站点管理（site-list，hybrid）— 路由 /sites

**权限**：admin+readonly 可见（ADR-018 全可看 + D0 口径）；全部变更按钮 admin 专属。

**空态与全局提示**（api D-01/D-15/D-03；v1.4 +D-22/D-23/D-26）：

- `nginxAvailable=false`：页面渲染空态引导卡（SITE_012 语义）——「未检出 nginx，无可接管站点」+ 说明文案；隐藏工具栏与筛选区（R-15 发现哲学：无 nginx 即无对象，不报错不虚构列表）。v1.4：配置加载目录结论（coverage）仍随响应返回，其提示条按下述规则照常显示（检测不依赖 nginx 二进制）；「已移出的站点」入口照常可见。
- `duplicates[]` 非空：列表上方 NAlert warning——「检测到同域名多文件重复定义：{serverNames}（{files[]}）；面板已按消重优先级（sites-enabled > conf.d > vhost.d）登记写回落点，重复定义未被修改」（api D-03，接管不破坏口径）。
- **配置加载目录提示（v1.4，两角色可见，api D-22 / coverage）**——按优先级只渲染命中的第一条（后条让位于前条），文案用自然语言、给出处理方法：

  | 触发条件 | 组件与文案 | 处理方法文案 |
  |----------|-----------|-------------|
  | `coverage.status=ok` 且存在 `items[].loaded=false` | NAlert warning：「有 {n} 个站点的配置文件所在目录没有被 nginx 加载，修改后不会生效：{前 3 个主域名}…（其余在行内标记）」 | 「nginx 当前加载的站点目录：{coverage.dirs 中 loaded=true 的目录}。请在 nginx 配置文件（{mainConf}）的 http 段加入对 {未加载目录} 的 include，或把站点配置文件移动到已加载的目录」 |
  | `coverage.status=ok` 且 `coverage.writableDir=null` | NAlert error：「nginx 没有加载任何可用于写入站点配置的目录，暂时无法新建站点」；`新建站点` 按钮禁用（tooltip 同文案） | 「请在 {mainConf} 的 http 段加入一行，例如 `include /etc/nginx/conf.d/*.conf;`（目录取面板管理的三个目录之一），保存后点刷新」 |
  | `coverage.status=partial` | NAlert warning：「未能完整读取 nginx 的配置引用，加载情况可能不准」+ coverage.reason（服务端给定的自然语言原因） | 「请检查 {mainConf} 中 include 指向的文件是否可读；新建站点将写入：{writableDir}」 |
  | `coverage.status=unknown` | NAlert warning：「无法读取 nginx 主配置（{mainConf}），无法确认面板管理的目录是否被加载」 | 「新建站点时将按默认顺序（sites-enabled > conf.d > vhost.d）选择目录，请确认该目录已被 nginx 加载；并检查配置文件路径与读取权限」 |
  | `coverage.fallback=true`（status≠ok 且已回退） | 并入上两条提示的末句，不单独渲染 | — |
  | `coverage.otherLoadedDirs` 非空 | NAlert info（可关闭）：「nginx 还加载了面板管理范围之外的站点配置目录：{dirs}；这些目录中的站点不会出现在面板里」 | 「如需在面板中管理，请把站点配置放入面板管理的目录」 |

- 行内标记：`loaded=false` 的站点在主域名后置 orange NTag「未被 nginx 加载」；`loaded=null` 置 gray NTag「无法确认是否加载」；`loaded=true` 不渲染（避免整列噪音）。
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
| 根目录 | root | text | 180 | NTooltip 长路径 |
| 证书 | certStatus（+certRef tooltip） | dict cert_status | 120 | colorTag；null=「无引用」gray tag；有引用未纳管=「未纳管」orange tag（certId 缺失时，D-11 推导） |
| 反代上游 | proxy.upstream | text | 180 | 非反代站点「—」；仅首个反代段（api D-03 口径） |
| 启停 | enabled | dict site_enabled | 90 | colorTag（聚合=任一块生效，D-17） |
| 来源 | origin | dict site_origin | 120 | v1.4 新增：colorTag「面板创建」/「存量导入」；legacy=true 时并列 gray 边框 tag「旧版建站」（NTooltip「该站点由早期版本的面板创建，配置文件中没有面板标记」）；NTooltip 另显示站点类型文案（siteType：静态站点 / PHP-FPM 站点 / 反向代理站点；null=不显示） |
| 来源文件 | sourceFile | text | 200 | NTooltip 全路径（⚠️A13 消重落点呈现） |
| 操作 | — | action | 260 fixed:right | operList |

**工具栏**（admin only；readonly 整体隐藏）：`新建站点`（NButton primary；`coverage.status=ok` 且 `writableDir=null` 时禁用并以 NTooltip 说明原因与处理方法，api SITE_020 前置呈现）· `重载 nginx`（NPopconfirm：「将平滑重载 nginx 使配置生效」→ nginxReload；SITE_004 → 错误弹窗展示 data.output 并提示检查环境后重试，D-05 配置已保留语义）。

**状态区**（两角色可见，位于工具栏右侧 / readonly 视图下为列表右上角）：「扫描于 HH:mm:ss」+ `刷新` 按钮 · 配置加载目录检测状态 tag（include_coverage_status：ok=green「配置目录正常」/ partial=orange「加载情况可能不准」/ unknown=orange「无法读取 nginx 主配置」，NTooltip 展示 coverage 摘要：主配置路径、各目录被加载/可放入新配置）· `已移出的站点 (N)` 文字按钮（N=unmanagedItems.length，N=0 时不渲染；点击打开 4.1「已移出的站点」弹窗）。

**聚合条目呈现（v1.1，⚠️A18/D-17）**：列表 items 为聚合条目（无顶层 siteId）；行操作寻址经 blocks[]——单块条目（blocks 长度 1）操作直接作用该块；多块条目：行首展开箭头展开块清单（siteId/listen/enabled/证书引用级明细），「启用/停用」为组级语义（对 blocks 顺序逐块调用，全部完成后刷新列表，任一失败如实提示并停止后续）；「源码编辑」取组内首块 siteId（编辑对象为整个 sourceFile，天然覆盖全组）；「日志/详情」经 Drawer（详情 Drawer 顶部呈现块清单 Card，块级定位单块详情）；blocks[].siteId 集合为空不可能（聚合键要求 ≥1 块）。证书列=组内最优状态（valid>expiring_soon>renew_failed>expired>无，443/ssl 块优先），块级差异经展开行如实呈现。

**operList**（按钮可见性 = role===admin，readonly 整列隐藏；启用/停用按行当前 enabled 二选一渲染，组级语义见聚合条目呈现）：

| 按钮 | Action | 交互 |
|------|--------|------|
| 启用 / 停用 | siteEnable / siteDisable | NPopconfirm（停用文案含「保留配置与证书引用，停用≠删除」OUT-6）→ 成功后刷新列表 + toast；SITE_003 回滚 diff 弹窗（见下） |
| 源码编辑 | —（路由跳转） | router.push `/sites/{siteId}/source`（Monaco 页，4.3） |
| 日志 | logTail | 打开详情 Drawer 并定位日志 Card Tab（便捷入口；数据加载同 Drawer 日志 Card） |
| 更多 ▾ | siteRemovePreview → siteDelete / siteUnmanage | v1.4 新增：操作列内联按钮已 3 个，终点动作折叠进 n-dropdown「更多」，**按站点来源只渲染一项**——origin=panel →「删除站点」（error 色）；origin=existing →「移出管理」；点击仅打开对应弹窗（入口按钮不自带执行，确认类按钮不得自带执行），弹窗打开时调用 siteRemovePreview 渲染预检结论 |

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
| 站点类型 | NSelect（site_type） | 必填；默认 static | 恒显 |
| 域名 | NSelect multiple tag 形态（输入回车添加） | 必填 ≥1；形态校验 SITE_007（失焦前端预校验） | 恒显 |
| 监听端口 | NInput（默认 `80`；多值逗号分隔） | 必填；1~65535 SITE_006 | 恒显 |
| 根目录 | NInput | type=static 必填 | type=static |
| PHP-FPM Pool | NSelect（phpPoolsList 数据源，name+socket 呈现） | type=php_fpm 必填；池清单为空时禁用提交并提示「未检出 php-fpm pool」（api FR-15/D-14 如实口径） | type=php_fpm |
| 上游地址 | NInput | type=reverse_proxy 必填；http(s)://host[:port] 形态 SITE_008 | type=reverse_proxy |
| └ 高级选项（折叠） | — | — | type=reverse_proxy 展开 |
|   Host 头 | NInput | 可空 | └ |
|   WebSocket 透传 | NSwitch | 默认关 | └ |

提交 siteCreate → 成功 toast「站点已创建并生效」+ 刷新列表；SITE_005 且 data.unmanaged=false → 提示「同域名+端口站点已存在」（data.existingSiteId 提供查看引导）；SITE_005 且 data.unmanaged=true（v1.5 新增字段）→ 提示「这个站点之前被移出管理」+ 按钮「查看已移出的站点」（打开 4.1「已移出的站点」弹窗；是否重新纳入由操作者在那里确认，不做自动重新纳入），建站弹窗保持打开供修改域名或取消；v1.4：SITE_020 → 提示「nginx 没有加载任何可用于写入站点配置的目录」（处理方法同加载提示）并关闭弹窗、刷新列表以更新提示条；成功 toast 在 `coverage.fallback=true` 时追加一句「配置已写入 {sourceDir}（未能确认该目录是否被 nginx 加载，请核对上方提示）」。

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
| 引用站点 | referencedSites | text | 120 | 数量 + NTooltip（siteId+serverNames 清单，D-11 推导） |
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
| 部署 | certDeploy | NModal：选择目标站点（siteList 数据源，仅 enabled 站点）→ 确认；CERT_002（非 valid/expiring_soon）提示 data.currentStatus；成功 toast「已部署并重载生效」 |
| 解除部署 | certUndeploy | NModal：选择引用站点（referencedSites 数据源）→ 确认（文案「将恢复该站点为部署前原证书引用」——api D-11 恢复原值语义）；CERT_006 → 如实提示「该站点未部署此证书」（**v1.6 注**：本操作只面向「部署到站点」的引用解除；面板在用证书的解除走上方「从面板解除」） |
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

**顶部**：serverNames 标题 + enabled 开关（NSwitch + NPopconfirm，admin only；readonly 只读 tag）+ 关闭按钮。**v1.1 聚合条目**：多块条目（blocks>1）顶部增「server 块清单」区（只读列表：siteId/listen/enabled/证书引用，点击切换当前详情块——detail 请求按所选块 siteId）；开关作用于当前所选块。**块级切换边界（2026-12-01 代码对齐补记，落地实现时明确）**：①「当前块」初值 = 打开抽屉时传入的 siteId（列表行为聚合组首块；从展开的块清单点击某块打开时为该块），切换块只重发 detail（GET，读操作），不写任何配置；②顶部启停开关呈现**所选块**的 enabled（取 blocks[] 对应项，而非组级「任一块生效」），启停写操作作用于所选块 siteId，成功后回写该块的 enabled 并刷新列表（组级状态随之变化）；③抽屉内全部按 siteId 寻址的操作（编辑、反代更新、证书部署 / 解除 / 更新、安全响应头开关、查看配置源文件、回滚）一律作用于所选块——安全响应头与证书引用本就是块级状态（api §4.2.4：securityHeaders 为当前 siteId 所指 server 块），切换块后对应 Card 按新 detail 重载；④server 块清单区两角色均可见、可切换（查看类）；清单行呈现 siteId / 监听 / 启停 / 证书引用（blocks[] 字段），当前块高亮；单块条目不渲染清单区；⑤切换块时若当前有未完成的写请求，沿用既有「请求期间禁用」纪律（切换按钮在写请求进行中禁用）；迟到响应按 siteId 比对丢弃（现有纪律）。**v1.4**：标题后置站点来源 tag（同列表来源列：面板创建 / 存量导入，旧版建站并列标注）。

**Card 划分**（分册 3.3：主表→detail Card；api 投影字段分组；v1.4 共 7 Card）：

| Card | 内容 | 操作 |
|------|------|------|
| 基本信息 | serverNames/listen/root/sourceFile 只读呈现 | 「编辑」（admin）→ 编辑态表单（字段同 create 静态部分：域名多选/监听/根目录）→ siteUpdate → 成功刷新 Drawer + 列表；SITE_003 回滚弹窗共用 |
| 反向代理 | proxy.upstream/hostHeader/websocket；非反代站点整 Card「—」 | 「编辑」（admin，仅反代站点）→ 表单（上游/Host 头/WS 透传开关）→ proxyUpdate（M3 验收主场景入口） |
| 证书 | certRef/certStatus/certId；未纳管引用 orange 提示「该引用未纳入面板管理，可在证书页识别后部署」 | 「去证书页部署/管理」路由链接（部署动作以 certId 为主键，api cert/deploy 语义——Drawer 不重复承载） |
| **安全响应头**（v1.4 新增） | 当前状态 tag：securityHeaders.enabled=true → green「已开启」（panelManaged=false 时后缀「手工配置」tooltip「已存在手工编写的 HSTS 响应头，面板未改动它」）；false → gray「未开启」；下方固定说明（NText depth=3）：「开启后将为该站点添加 4 项安全响应头（强制 HTTPS 访问 / 禁止类型嗅探 / 防嵌入页面 / 来源策略）。若某路径规则（location）内自行声明了 add_header，该路径的响应不继承站点级响应头。」 | NSwitch（admin，作用于**当前所选 server 块**）+ NPopconfirm：开启文案「将向该站点添加安全响应头并重载 nginx」/ 关闭文案「将移除面板添加的安全响应头并重载 nginx；手工编写的同名响应头会保留」→ siteSecurityHeaders（POST /sites/site/security-headers `{siteId, enabled}`）→ 成功 toast（开启：「已开启安全响应头并生效」；关闭：removed 为空且 kept 非空时「未发现面板添加的响应头，手工编写的已保留」，否则「已关闭安全响应头并生效」）+ 刷新 Drawer + 列表；SITE_015 → 内联提示「该站点未启用 HTTPS，无法开启安全响应头」且开关回弹；SITE_003 / SITE_004 同全局；readonly 为只读 tag |
| location 清单 | 只读表格：path/proxyPass/fastcgiPass | 无（结构化单 location 编辑不做——全量经源码编辑，api 4.2.4 proxy 口径） |
| Raw 块 | 只读等宽文本块（原文本；R-07 保全承诺呈现「写回时原样保留」提示） | 「源码编辑」路由链接 |
| 日志 | NTabs（access/error = site_log_type）+ 行数选择（100/500/1000，默认 100 上限 1000）+ 刷新按钮；行列表（ts 有值显示时间，无值原样文本）；truncated=true 提示「仅展示最近 N 行」 | logTail 拉取；SITE_011 → 空态「日志文件不存在或不可读」（⚠️A15 回退链穷尽，如实呈现）；**两角色可看**（D0 口径，readonly Drawer 唯一可操作区=刷新按钮） |

**底部终点动作区**（v1.4，admin only；readonly 不渲染）：按站点来源只渲染一项——origin=panel → `删除站点`（NButton error，ghost；点击打开 4.1「删除站点强确认」弹窗，不自带执行）；origin=existing → `移出管理`（NButton default；点击打开 4.1「移出管理」弹窗，不自带执行）。与列表 operList「更多 ▾」为同一弹窗的两个入口。

## 第 5 节 表单页

新建站点弹窗（4.1）、申请证书弹窗（4.2）、部署/解除弹窗（4.2）、Drawer 编辑态（4.4）均已按 Dialog 形态定义（字段数 <5 或条件显隐后 ≤5，api 无独立表单保存接口——全部动作接口即时生效，无草稿态无保存/提交两步）。v1.4 增：删除站点强确认弹窗、移出管理弹窗、已移出的站点弹窗（4.1）与安全响应头开关（4.4 Drawer 内 NSwitch + NPopconfirm，无表单）同为 Dialog/即时动作形态。无独立路由表单页。

## 第 6 节 详情页

无独立详情路由页——站点详情=Drawer（4.4，hybrid 宿主 site-list）、证书详情=行内只读 NModal（4.2，数据源=行数据）。无审批记录 Card（本模块无审批）、无子表 Card。

## 第 7 节 路由定义

| 路由 | 页面 | meta |
|------|------|------|
| /sites | site-list | `{requiresAuth:true}`（readonly 只读视图） |
| /certificates | cert-list | `{requiresAuth:true}`（readonly 只读视图） |
| /sites/:siteId/source | site-source | `{requiresAuth:true, roles:['admin']}`（⚠️A17 + ADR-018；越权 → 403 边界页） |

**守卫顺序**（与全局框架一致，account-auth 第 7 节同构）：sessionCurrent 探测 → roles 校验（unauthorized → 403 页提示边界原因 ADR-018）。

**侧边菜单（admin 视角，本模块贡献）**：网站管理（/sites）· SSL 证书（/certificates）；readonly 同两项（只读视图）。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api-site-mgmt.md v3.2 接口一一对应（S7） | ✅ 28/28 全映射，无虚构（cert/request 单接口覆盖三挑战方式；certRenew/certReplace v1.1、dnsCred×3 v1.2、siteRemovePreview/siteDelete/siteUnmanage/siteManage/siteSecurityHeaders v1.4 新增；certRetryRenewal 保留不再渲染独立按钮；list/detail 响应扩展不新增 Action；v1.6 installedOnPanel 不新增 Action）；**v1.6 跨模块 Action 5 项**（panelCertStatus/panelConfigDetail/panelCertRequest/panelCertDeploy/panelCertDetach）与 api-panel-core.md v3.4 接口一一对应（D0 §4：只消费、不复制实现） |
| 2 | 字典 Key ↔ 04-business-enum.md 定稿枚举一一对应（S8） | ✅ 10/10（site_type/site_enabled/cert_source/acme_challenge/cert_status/site_log_type/panel_role/dns_provider + v1.4 新增 site_origin/include_coverage_status，取值逐字对齐 api 3.4）；site_origin 与 include_coverage_status 已入池（04-business-enum.md） |
| 3 | 所有 POST Action 均携带 X-CSRF-Token（拦截器统一注入） | ✅ |
| 4 | ADR-018 边界：readonly 按钮隐藏由前端 role 判断 + 后端 AUTH_008 双保险；site-source 路由级 roles 守卫 | ✅ |
| 5 | 错误文案与 api 3.4 错误码一一对应（SITE_001~020/CERT_001~010/AUTH 族；v1.4 +SITE_015~020 逐码给出呈现位置与处理动作） | ✅ 第 1 节错误处理 + 各节交互流 |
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

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-11-12 | initial | 首次生成：3 页面（site-list hybrid + cert-list config + site-source code）+ 1 详情 Drawer（6 Card）+ 18 Action、7 字典 Key、2 列表页/5 弹窗表单/0 独立表单路由/0 独立详情路由 |
| v1.1 | 2026-11-16 | interface_added / interface_changed | 增量 D4（v0.1.2 用户反馈三项，数据源 api-site-mgmt.md v1.2）：**Action 18→20**（+certRenew 更新证书〔acme 行，D-18 失败分流呈现〕/+certReplace 替换证书文件〔imported 行，PEM 粘贴〕；certRetryRenewal 保留兼容不渲染独立按钮）；**site-list 聚合条目**（⚠️A18/D-17：同源文件同域名多块合并行、监听列合并 80/443、行展开 blocks 块清单、组级启停顺序逐块、证书列组内最优）；**详情 Drawer 块清单区**（多块条目块级切换详情）；**申请弹窗挑战文案对齐「文件验证 HTTP-01」+自动落点说明**（⚠️A19/D-19）；错误处理 +CERT_008；字典 Key 零变化（7 项） |
| v1.2 | 2026-11-16 | interface_added / enum_value_added / enum_added | DNS-01 增量 D4（Gate 1 改判 P2，数据源 api-site-mgmt.md v2.0 ⚠️A20/D-20）：**Action 20→23**（+dnsCredList/dnsCredCreate/dnsCredDelete，admin 专属）；申请弹窗挑战方式 +「DNS-01（自动 TXT，泛域名，需 DNS 凭证）」+ 域名来源二选一（站点/手动输入含泛域名）+ 凭证选择（清单空引导配置）；**DNS 凭证管理弹窗**（列表零回显+新建 provider 驱动表单+删除引用警示）；证书挑战列 dns_01 呈现；字典 +dns_provider（8 Key，acme_challenge 扩值）；S7 23/23 |
| v1.3 | 2026-11-23 | 增量 | 宝塔式重组 D4（ADR-033）：/sites 由单页站点列表改为三分栏——「网站」（既有内容原样迁入）/「Python 项目」/「Node 项目」（嵌入 app-mgmt 项目面板）；分栏由地址栏参数 tab 持久化；Action 与既有交互零变化 |
| v1.4 | 2026-11-30 | interface_added / interface_changed / enum_added | v0.7 迭代 D4（数据源 api-site-mgmt.md v3.0，D0 A1/A2/B1/C8）：**Action 23→28**（+siteRemovePreview GET /sites/site/remove-preview〔admin〕/ siteDelete / siteUnmanage / siteManage / siteSecurityHeaders，后四项 POST admin+CSRF）；**site-list**：来源列（site_origin + 旧版建站标注）、域名后加载标记、配置加载目录提示五态（ok-有未加载站点 / ok-无可写目录 / partial / unknown / otherLoadedDirs）、状态区（检测状态 tag + 「已移出的站点 (N)」入口）、operList「更多 ▾」按来源折叠终点动作；**删除站点强确认**（NModal 两段警示 + 根目录范围开关默认保留 + 输入主域名解锁；不可删除情形与根目录不可删原因如实呈现）；**移出管理弹窗**（面板证书守卫引导）；**已移出的站点弹窗**（两角色可看，admin 可重新管理）；**Drawer**：标题来源 tag、新增「安全响应头」Card（7 Card；NSwitch + NPopconfirm，nginx 继承规则固定提示）、底部终点动作区；证书列表删除行零引用口径；新建站点 SITE_020 处理；错误处理 +SITE_015~020；字典 +site_origin/include_coverage_status（10 Key）；第 8 节自查 12→17 项；S7 28/28。**2026-11-30 用户裁决修订（不另升版本）**：删除站点强确认的根目录处理由「同时删除（不可恢复）」改为「同时把网站根目录移入回收站」（可在文件管理的回收站还原）；预检字段 rootRemovable → rootTrashable（+Cause/Message），请求字段 deleteRoot → trashRoot；预检不通过只禁用开关；新增「站点删除成立但根目录未移入回收站」的常驻告警呈现与「前往文件管理 / 回收站」引导。Gate 1 订正（2026-11-30，v1.5 内承载）：v1.4 行内「待主会话写入枚举池」已于 v1.5 改为已入池 |
| v1.5 | 2026-11-30 | field_added / rule_changed | Gate 1 订正（05-reports/gate1-v07-site-mgmt-2026-11-30.md，主会话裁定；数据源 api-site-mgmt.md v3.1）。**field_added**（W-06）：建站弹窗接入 SITE_005 data.unmanaged——为 true 时提示「这个站点之前被移出管理」+「查看已移出的站点」入口（不做自动重新纳入），为 false 维持「同域名+端口站点已存在」；**订正**：W-05 加载提示 partial 分支改读 coverage.reason（服务端给定的自然语言原因）；W-08 回收站还原文案补前提（不在文件管理管理范围内时需先调整管理范围）；I-06 删除弹窗——SITE_004 后「确认删除」禁用直到重新输入、root_trash_skipped 明确走通用 warnings 分支、trashId / trashOriginalPath / trashSize / deletedBlockIds / reloaded 标注仅日志 / 调试用；W-03 第 3 节注与第 8 节 #2 改为已入池；W-04 FX 注计数 12 → 17 项；数据源指针 v3.1。Action 零变化（28），S7 28/28；**代码对齐补记（不升版本，2026-12-01）**：4.4 详情抽屉块级切换的边界明确（当前块初值、开关取所选块 enabled、全部按 siteId 的操作作用于所选块、清单区两角色可见、写请求期间禁用切换）——v1.1 D-17 的「块清单区 + 块级切换」此前未落码（抽屉操作固定作用于聚合组首块），随 v0.7.0 补发落码（2026-12-01） |
| v1.6 | 2026-12-01 | interface_added / rule_changed | 面板证书生命周期增量 D4（数据源 api-site-mgmt.md v3.2 + api-panel-core.md v3.4 D-P26，输入 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F3~F5）：**Action 28→33**（自有 28 零变化 + 跨模块 5 项 panelCertStatus / panelConfigDetail / panelCertRequest / panelCertDeploy / panelCertDetach，均挂 cert-list 页）；**证书页顶部 +「面板访问证书」卡**（来源 / 覆盖域名 / 有效期 / 与当前绑定域名是否相符〔domainMismatch 警示与「为当前域名申请」替换式入口〕/ 当前 HTTPS 模式与待重启 tag；操作「为当前域名申请」「安装已有证书」「从面板解除」；两角色可看、写操作 admin）；**证书行**——主域名列 +「已安装到面板」tag（cert/list 条目 +installedOnPanel 指纹比对）、operList +「安装到面板」（valid/expiring_soon 且域名覆盖时可点）与「从面板解除」（installedOnPanel 行）；**订正**——面板证书的解除不再走按站点寻址的「解除部署」（CERT_006 面板场景误用，D0 P4/R4；「解除部署」注仅面向站点部署关系）；第 1 节错误处理沿用既有码 + 跨模块 CERT_001/PANEL_015 分流文案；第 8 节自查 17→18 项；字典/路由零变化；readonly v1.5 同步（卡只读可见、负空间 24→26）；**Gate 1 订正（不升版本，2026-12-01，W-07）**：行操作「安装到面板」禁用规则订正——installedOnPanel 行改为「渲染为禁用 + tooltip」（原「不渲染」）以与卡内弹窗同款；面板未绑定域名（bindDomain=null）时不按域名禁用（后端视为相符）；卡内「安装已有证书」弹窗补同款行级禁用；PANEL_015 文案统一为固定两态单句（「证书不适用于当前绑定的域名」/「证书尚未签发成功或已失效」）；**主会话订正（2026-12-01，不升版本）**：域名不符警示文案与 panel-core 设置页 Card 4 统一为「当前证书属于旧域名 {certDomains}，与绑定域名 {bindDomain} 不符，浏览器可能提示证书与访问域名不一致。需要为新域名单独申请证书」——两页同一句话，D0 §4 口径不变 |

> FX 质量清单说明：FX-001~FX-141 逐条清单文件未随引擎 0.5.2 payload 发布（find 验证仅命中无关的 java-microservice 后端清单；分册仅列编号范围），本节按分册 9 节结构逐节落实，并以第 8 节 17 项全局一致性自查替代可机械执行部分（account-auth/monitoring/service-mgmt/file-manager 四模块同先例）；全量 141 项留待 Gate 1 validation 执行。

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
