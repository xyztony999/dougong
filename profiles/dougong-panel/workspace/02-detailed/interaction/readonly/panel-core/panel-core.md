# PageSpec · panel-core · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.12 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-20（v1.12 随 admin v1.14 / api v3.8：面板内在线更新——只读 Action +updateStatus（更新状态全可看：环境检查、当前版本与上一版、任务状态与进度、已下载的版本、最近一次结果）；负空间 9→12（+updateDownload / updateInstall / updateRollback，在线更新开关变更在 configUpdate 负空间内）；设置页「更新检查」行扩展为「更新」卡只读差异；关于页 +更新状态行；ADR-037 设计默认待复核）；2026-12-19（v1.11 随 admin v1.13：UI 反馈轮——顶栏只保留明暗/语言两个图标按钮（无下拉框）；设置页语言设置合并为单张「界面语言」卡（面板参数 Card 已移除）；木构/靛蓝配色微调（visual-theme-reskin v2.2）；Action/负空间零变化）；2026-12-19（v1.10 随 admin v1.12 / api v3.7：外观三主题（木构/靛蓝〔默认〕/明亮）+ 外观接口路径统一三段式——只读 Action 补 appearanceGet/appearanceUpdate 两行（路径 /panel/appearance/get）；外观/界面语言差异行补配色主题；与 admin 一致两角色可改自己的；数据源仍 v3.7）；2026-12-19（v1.9 随 admin v1.11 / api v3.7 界面语言增量：顶栏与设置页「常规」的界面语言选择、外观卡两角色可用（个人偏好，非变更操作）；外观/界面语言只读差异行补登（含 v1.10 外观）；+languageGet 只读 Action、+languageUpdate（两角色改自己的，非负空间）；面板参数 Card 为面板级默认语言只读展示；数据源指针 v3.4→v3.7）；2026-12-01（v1.8 随 admin v1.8 / api v3.4 面板证书生命周期增量：域名不符警示与「域名不符」tag、HTTPS 待重启横幅与「监听待重启」角标均只读可见（查看类信息，ADR-018 全可看）；负空间 7→9（+certDeployToPanel / certDetach）；Action/字典/路由零变化） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/api-panel-core.md v3.8 |
| 公共页定义 | 复用 admin 文档（../admin/panel-core/panel-core.md 第 7 节）：框架级行为（菜单渲染/首访 HTTPS 提示/入口前缀寻址〔服务端注入 `<base>` + 前端相对寻址，v1.4〕/页面切换的加载反馈与失败恢复/弹窗抽屉关闭期间的侧栏点击，v1.4/访问频次超限的全局提示，v1.5） |
| 边界依据 | ADR-018：全可看（设置项当前值全部可见，含安全入口路径值——FL 附录B 决策）+ 禁一切变更 + 禁 Web 终端 + 禁上传下载 |
| 组件体系 | Vue 3 + Naive UI（同 admin 文档） |

## 第 1 节 模块元信息

| 项 | 值 |
|----|-----|
| 模块编码 | panel-core |
| 业务类型 | master_data（只读视角） |
| 页面类型 | 全部 config |
| 可见页面 | 框架（menuList 过滤后菜单）、settings（只读渲染）、about（无差异） |
| 错误处理 | 同 admin 拦截器；AUTH_008 边界提示文案明确「只读角色禁止变更操作」（ADR-018）；RATE_LIMITED 全局提示两角色一致（v1.5） |

## 第 2 节 Action 定义

| Action | 方法 | 路径 | 页面 | 说明 |
|--------|------|------|------|------|
| configDetail | GET | /panel/config/detail | settings | 只读渲染数据源（含安全入口路径值与绑定域名，ADR-018 全可看；v1.5：含 session 组〔运行值/待生效值/锁定态〕与 rateLimit 组〔阈值/可信代理及其环境变量覆盖态/本次来源地址〕） |
| certStatus | GET | /panel/cert/status | settings·面板证书 Card | 面板证书状态只读查看（v1.1 新增；来源/状态/有效期/失败原因可见，ADR-018 全可看） |
| menuList | GET | /panel/menu/list | 框架侧边菜单 | 服务端已按角色过滤（api D-P07），前端直接渲染 |
| versionGet | GET | /panel/system/version | about | 与 admin 一致 |
| languageGet | GET | /panel/language/get | 顶栏与设置页「常规」·界面语言（v1.9 新增） | 自己的有效界面语言（lang/explicit/default） |
| languageUpdate | POST | /panel/language/update | 顶栏与设置页「常规」·界面语言切换（v1.9 新增） | **两角色都可改自己的语言偏好**（个人偏好，非变更操作、不改面板状态、不写审计——不在负空间内；存账号偏好 user_pref panel.lang） |
| appearanceGet | GET | /panel/appearance/get | 顶栏与设置页「常规」·外观（v1.10 新增） | 自己的明暗模式与配色主题（theme/explicit/palette/paletteExplicit） |
| appearanceUpdate | POST | /panel/appearance/update | 顶栏与设置页「常规」·外观切换（v1.10 新增） | **两角色都可改自己的外观偏好**（明暗 + 配色主题；非变更操作、不写审计；存账号偏好 panel.theme / panel.palette） |
| updateStatus | GET | /panel/update/status | settings·更新 Card 在线更新区 + about·更新状态行（v1.12 新增） | 更新状态只读查看（两角色，ADR-018 全可看）；admin 发起的下载 / 安装任务期间同样只读轮询 |

**负空间（readonly 不可见 Action，12 个，对应 api 3.3 权限矩阵 ✗ 项 + ADR-018；v1.8：7→9；v1.12：9→12）**：configUpdate（含域名绑定/解绑字段与**在线更新开关字段 onlineUpdate，v1.12**）/ **sessionUpdate（会话时长修改，v1.5 新增负空间）** / entryPathRegenerate / certUpload / certRequest / certRetryRenewal / **certDeployToPanel（安装面板证书，v1.8 新增负空间）** / **certDetach（解除面板证书，v1.8 新增负空间）** / updateCheckRun / **updateDownload（下载并校验，v1.12 新增负空间）** / **updateInstall（安装并重启，v1.12）** / **updateRollback（回退到上一版，v1.12）**——前端按 role===admin 隐藏入口 + 后端 AUTH_008 双保险；越界直达请求返回 403 语义页提示边界原因。特别地：更新检查「手动触发」、面板证书「申请」「手动重试续期」「安装」「解除」对 readonly 不可见（产生外呼/变更的动作从变更边界从紧把握，FL 附录B 解释性决策 + api 权限矩阵从紧注）；各开关与状态查看态本身可见（控件禁用而非隐藏）；访问频次上限对两角色均为只读展示（配置文件项，admin 亦无页面修改入口，v1.5）。**个人偏好除外（v1.10/v1.11，v1.9/v1.10 补登）**：外观（明暗模式 + 配色主题）与界面语言是账号自己的偏好、不改变面板或他人状态——readonly 与 admin 同样可改自己的（appearanceGet/appearanceUpdate、languageGet/languageUpdate 两角色可调，均不在负空间内）。

## 第 3 节 字典 Key 清单

与 admin 文档第 3 节完全一致（同一 enums.ts 常量源）：https_mode / listen_scope / panel_cert_source / cert_status / config_effect_mode / panel_update_state（v1.12，更新状态 tag）（+panel_role 复用）；颜色方案同源。（2026-12-01 Gate 1 订正 I-02：补列 cert_status——面板证书只读渲染的状态 tag 用之，admin §3 与本文档 §8 第 7 项既有，此行为 v1.0 起漏列）

## 第 4 节 列表页

无列表页（同 admin 第 4 节声明：单例配置无台账场景）。

## 第 5 节 表单页

### 5.1 面板设置（settings，只读渲染）— 路由 /settings

页面级横幅（pendingRestart 警示 / 会话时长待重启警示〔v1.5〕/ HTTP 明文建议 / **HTTPS 待重启警示〔v1.8：「HTTPS 模式的修改在重启面板服务后生效，当前仍在按启动时的方式提供服务」，detail.https.restartPending 驱动，查看类信息两角色一致〕**）与 admin 一致——均为全局状态展示，非变更操作。

与 admin 版 5.1 的差异（9 Card 逐项，v1.5：8→9）：

| Card | 与 admin 差异 |
|------|--------------|
| 监听设置 | 全部控件 disabled；无「保存」按钮；「需重启」角标与 pendingRestart 横幅保留（状态可见） |
| 安全入口 | 开关 disabled（查看开关状态）；路径值完整可见（ADR-018 全可看，FL 附录B 决策：收紧属 ADR-018 修订事项）；无「重新生成路径」按钮 |
| 域名绑定（v1.1） | 当前绑定状态可见（detail.bindDomain.value，null=NTag「未绑定」）；输入框 disabled；无「绑定」「解绑」按钮（负空间：configUpdate） |
| 访问频次（v1.5 新增） | 与 admin 完全一致（本就只读展示：阈值、可信代理、本次来源地址与核对提示全部可见；admin 亦无写入口，无差异）；v1.7：可信代理默认值（本机回环地址）与「由启动环境变量指定」标注同样可见 |
| HTTPS 设置 | 模式下拉 disabled（四态含 acme 可见；启动时模式 bootMode 与待重启警示〔v1.8〕可见）；证书导入区不渲染（无 PEM 输入框）；证书摘要（来源/颁发者/有效期）与**域名不符警示（v1.8：domainMismatch=true 时可见，查看类）**；无「导入证书」「保存」「为当前域名申请」「安装已有证书」「解除面板证书」按钮（负空间见第 2 节） |
| 面板证书（v1.1） | certStatus 只读渲染：ACME 域名/挑战方式/自动续期说明（含不符证书不自动续期，v1.8）/证书摘要（来源+状态 tag+**域名不符 tag〔v1.8〕**/颁发者/有效期）/lastError 可见；无「申请证书」「手动重试续期」按钮（负空间：外呼触发从紧，见第 2 节） |
| 面板参数（v1.13 合并移除） | 该 Card 已不在页面呈现——语言设置只保留「界面语言」卡（两角色可改自己的偏好）；面板级默认语言不再在页面展示/编辑 |
| 外观 / 界面语言（v1.10 / v1.11 / v1.12 个人偏好，v1.9/v1.10 补登；v1.13 语言合并） | **与 admin 完全一致——两角色都可改自己的**（外观：明暗模式 + 配色主题三选一〔木构 · 暖调 / 靛蓝 · 冷调（默认）/ 明亮 · 青绿〕；界面语言单张「界面语言」卡选择；均不 disabled、无差异；存账号偏好、立即生效；非变更操作；v1.13：顶栏为明暗/语言两个图标按钮，配色主题仅在设置页外观卡切换） |
| 会话时长（v1.5 由「会话参数」更名并改为可编辑） | 当前生效值（易读单位）与待重启生效值、环境变量锁定态提示均可见（ADR-018 全可看）；两项输入框 disabled 且不渲染单位选择（无编辑能力）；无「保存」按钮（负空间：sessionUpdate） |
| 更新（v1.12：原「更新检查」行扩展为更新卡） | 两个开关状态可见（disabled NSwitch：更新检查 / 允许面板内在线更新）；无「检查更新」按钮（负空间：外呼触发从紧，见第 2 节）；在线更新区**只读可见**——环境检查四项、当前版本与上一版、更新来源、任务状态与进度（admin 发起的任务对只读用户同样可见，只读轮询）、已下载的版本与五项校验结论、最近一次结果（含自动回退 / 回退失败，ADR-018 全可看）；无「下载并校验」「安装并重启」「回退到上一版」按钮（负空间见第 2 节）；只读视角不出现重启等待遮罩（只读用户不发起安装） |

### 5.2 关于（about）— 路由 /about

与 admin 版 5.2 一致（纯展示页）：v1.12 +更新状态行与「更新设置」链接两角色同见——链接指向设置页，只读用户进入后只能查看更新状态（无下载 / 安装 / 回退入口）。

## 第 6 节 详情页

无独立详情路由（同 admin）。

## 第 7 节 路由定义

| 路由 | meta | 与 admin 差异 |
|------|------|--------------|
| /settings、/about | `{requiresAuth:true}` | 同路由只读渲染（按 authStore.user.role==='readonly' 分支禁用控件/隐藏按钮） |
| 框架菜单 | — | menuList 返回即为本角色可见集（服务端过滤），无需前端二次处理 |
| 页面切换的加载反馈与失败恢复、弹窗抽屉关闭期间的侧栏点击、访问频次超限的全局提示（v1.5） | — | 与 admin 完全一致（框架级机制，两角色同行为；文案与规则见 admin 文档第 7 节 v1.3/v1.5） |

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action 与 admin 文档/API 文档一致，无 readonly 专属虚构接口 | ✅ 9 个两角色可调 Action（configDetail/certStatus/menuList/versionGet/languageGet/appearanceGet 六个只读 GET + languageUpdate/appearanceUpdate 个人偏好 + updateStatus〔v1.12〕）均为 admin 文档子集（v1.5：configDetail 响应新增的 session/rateLimit 组两角色同等可见；v1.12：+onlineUpdate 组） |
| 2 | 负空间 12 个 Action 与 api 3.3 权限矩阵 ✗ 项逐项对应 | ✅ 第 2 节（v1.5：+sessionUpdate；v1.8：+certDeployToPanel/certDetach；v1.12：+updateDownload/updateInstall/updateRollback） |
| 3 | 只读视图与 admin 视图共用 Card/字段定义（无字段差异、仅控件禁用与按钮差异） | ✅ 第 5 节（9 Card，v1.5：+访问频次只读行；会话时长行订正为可编辑 Card 的只读差异） |
| 4 | 安全入口路径值可见性已标注依据（ADR-018 全可看 + FL 附录B） | ✅ 第 5.1 节 |
| 5 | 更新检查/面板证书申请/手动重试触发负空间已标注依据（FL 附录B 解释性决策 + 外呼从紧） | ✅ 第 2/5.1 节 |
| 6 | CSRF/敏感信息纪律同 admin（第 8 节 3/4 项）；证书导入区在只读视图不渲染 | ✅ |
| 7 | 字典同源 enums.ts（v1.1 含 cert_status 引用与 https_mode/panel_cert_source 扩展 acme；v1.12：+panel_update_state） | ✅ |
| 8（v1.12） | 在线更新只读面：更新状态与最近一次结果全可看（含 admin 发起任务的进度），无开关、无下载 / 安装 / 回退入口；关于页更新状态行与链接不构成操作入口 | ✅ 第 2 / 5.1 / 5.2 节（api D-P29 / D-P34，ADR-018） |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.12 | 2026-12-20 | interface_added（只读面）+ 负空间扩展 | 随 admin v1.14 / api v3.8（面板内在线更新，d0-clarification-v081-2026-12-20.md §1.1 第 5 项 / §3；ADR-037 设计默认待复核）：①两角色可调 Action 8→9（+updateStatus ↔ GET /panel/update/status——更新状态只读查看）；②负空间 9→12（+updateDownload / updateInstall / updateRollback；在线更新开关变更在 configUpdate 负空间内）；③第 5.1 节「更新检查」行扩展为「更新」卡只读差异（两个开关禁用可见、在线更新区只读可见、三个操作按钮不渲染）；④5.2 关于页 +更新状态行与链接（两角色同见）；⑤字典 +panel_update_state；第 8 节检查 1 / 2 / 7 计数同步、+检查 8（涉及节：1/2/3/5.1/5.2/8/9） |
| v1.0 | 2026-11-12 | initial | 首次生成：只读视角 settings（6 Card 全可见、控件禁用、4 Action 负空间）+ about（无差异）；公共框架行为引用 admin 文档第 7 节 |
| v1.1 | 2026-11-16 | interface_added / field_added | 增量 D4（ADR-028/029，数据源 api-panel-core.md v2.0，同步 admin 文档 v1.1）：只读 Action 3→4（+certStatus 面板证书状态查看）；负空间 4→6（+certRequest/certRetryRenewal，configUpdate 含域名绑定/解绑字段已在负空间内）；差异表 6→8 Card（+域名绑定只读行、+面板证书只读行）；字典同源扩展（cert_status 引用、https_mode/panel_cert_source +acme） |
| v1.2 | 2026-11-16 | copy_revision / structural | 增量 D4 随 admin v1.2（数据源 api v2.2）：设置页四分组重排同 admin 视角（只读控件禁用不变）；顶栏标题=当前页面标题（D-P18 框架级，两角色一致）；Action/负空间/字典零变化 |
| v1.3 | 2026-11-24 | rule_added | 增量 D4 随 admin v1.3（数据源 api v2.3）：第 7 节登记页面切换的加载反馈与失败恢复、弹窗抽屉关闭期间的侧栏点击（两角色一致，规则见 admin 文档第 7 节）；Action/负空间/字典/页面结构零变化 |
| v1.4 | 2026-11-24 | rule_changed | 增量 D4 随 admin v1.4（数据源 api v2.4 D-P20，缺陷「安全入口开启后面板在浏览器里打不开」修复）：第 7 节「安全入口前缀」由「透明」改为实际机制「服务端注入 `<base>` + 前端相对寻址」（两角色一致，规则见 admin 文档第 7 节）；readonly 对安全入口 Card 仍全可见、控件禁用（开关/重新生成在负空间内，整页跳转交互仅 admin 触发）；Action/负空间/字典/页面结构零变化 |
| v1.5 | 2026-11-30 | interface_added / structural | 增量 D4 随 admin v1.5（数据源 api v3.0 D-P23/D-P24/D-P25，v0.7 迭代 B6/E1）：**负空间 6→7（+sessionUpdate 会话时长修改，admin 专属）**——「会话参数」Card 更名为「会话时长」：readonly 可见当前生效值（易读单位）、待重启生效值与锁定态提示，输入禁用、无「保存」按钮；差异表 8→9 Card（+访问频次只读行——两角色同为只读展示，无差异）；页面级横幅 +会话时长待重启警示（全局状态展示）；第 7 节 +访问频次超限的全局提示（两角色一致，RATE_LIMITED）；第 2 节补访问频次对两角色均只读的口径；4 只读 Action 不变（4 读 + 7 负空间 = 面板 11 接口全集）；字典/路由零变化；第 8 节自查 1/2/3 同步 |
| v1.6 | 2026-11-30 | rule_changed | 随 admin v1.6 / api v3.1：数据源指针更新（D-P15 HTTP-01 验证入口只注入已被 nginx 加载的配置文件、PANEL_008 说明扩展——证书申请与重试为 admin 专属动作，readonly 负空间不变，证书摘要只读渲染〔lastError 可见〕不受影响）；Action/负空间/字典/路由零变化 |
| v1.7 | 2026-11-30 | field_added | 随 admin v1.7 / api v3.2：访问频次卡片可信代理默认值改为本机回环地址（127.0.0.1、::1）并如实展示，+trustedProxiesFromEnv 标注（由启动环境变量指定时可见）；只读展示语义不变，无写入口；Action/负空间/字典/路由零变化；2026-12-01 Gate 1 订正（不升版本）：I-02 第 3 节字典 Key 清单补列 cert_status（v1.0 起漏列，页面 4.x 证书状态 tag 实际用之）；数据源指针随 api v3.3 |
| v1.8 | 2026-12-01 | interface_changed | 随 admin v1.8 / api v3.4（面板证书生命周期增量，d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F1/F4/F6/F9）：**负空间 7→9（+certDeployToPanel / certDetach，admin 专属变更动作）**；可看项 +域名不符警示（HTTPS Card 警示条与面板证书 Card「域名不符」tag，certStatus.cert.domainMismatch 驱动，查看类信息 ADR-018 全可看）与 HTTPS 待重启警示横幅（detail.https.restartPending）及启动时模式（bootMode）展示；自动续期说明补「证书与绑定域名不符时不自动续期」；只读 Action 4 不变（4 读 + 9 负空间 = 面板 13 接口全集）；字典/路由零变化；第 8 节自查第 2 项同步 |
| v1.9 | 2026-12-19 | interface_added / rule_changed | 随 admin v1.11 / api v3.7（界面语言按账号偏好；并补登 v1.10 外观个人偏好）：①只读 Action 4→6（+languageGet 读自己的有效语言、+appearanceGet 补登）；languageUpdate 为两角色可调的个人偏好（非负空间）、appearanceUpdate 同（v1.10 补登）；②第 5.1 节差异表——面板参数 Card 改为面板级默认语言只读展示；新增「外观 / 界面语言（个人偏好）」行：两角色都可改自己的；③第 2 节负空间说明补个人偏好例外；④第 7 节顶栏界面语言选择同 admin；第 8 节自查同步；数据源指针 v3.4→v3.7 |
| v1.10 | 2026-12-19 | interface_added / rule_changed | 随 admin v1.12 / api v3.7（三主题外观 + 外观接口补登/路径统一）：①只读 Action 6→8（+appearanceGet ↔ GET /panel/appearance/get、+appearanceUpdate ↔ POST /panel/appearance/update，两角色可改自己的、非负空间）；②第 5.1 节外观/界面语言差异行补配色主题三选一（木构 · 暖调 / 靛蓝 · 冷调（默认）/ 明亮 · 青绿）；③第 7 节顶栏同 admin（明暗 + 配色主题 + 界面语言三个选择）；④第 2 节负空间个人偏好例外段补 appearanceGet/appearanceUpdate；数据源仍 v3.7；Gate 2 订正（不升版本，2026-12-19，W-03）：第 7 节界面语言双语实现约定（同词异译语境词条）随 admin 文档 v1.12 补记 |
| v1.11 | 2026-12-19 | rule_changed / structural / copy_revision | 随 admin v1.13（UI 反馈轮）：①顶栏只保留明暗切换与语言切换两个图标按钮（无下拉框；配色主题只在设置页外观卡切换）；②设置页去掉说明性/AI 味提示文案；③语言设置合并为单张「界面语言」卡，面板参数 Card 不再呈现（只读视角同步移除该行）；④木构/靛蓝配色微调（visual-theme-reskin v2.2）；只读 Action/负空间/字典/路由零变化 |

> FX 清单执行方式同 admin 文档第 9 节注记（清单文件未随 payload 发布，按 9 节结构落实 + 第 8 节自查；全量留待 Gate 1）。
