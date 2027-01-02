# PageSpec · panel-core · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.16 |
| 状态 | 稳定 |
| 最后更新 | 2027-01-02（v1.16 新版本登录后弹窗提醒增量：Action 仍 23 个不变（复用 updateCheckRun ↔ POST /panel/system/update-check〔响应 additive 扩展 releaseNotes / releaseNotesTruncated / releaseUrl，手动与登录后自动检查共用〕、updateDownload ↔ POST /panel/update/download〔「开始更新」跳转后自动发起一次〕，S7 23/23）；新增「登录后新版本提醒」全局框架行为（仅管理员；登录成功回调置一次性内存标记 → MainLayout 消费 → `updateCheckRun({silent:true})` 一次；每次登录一次、刷新 / 切页不重复、退出重登再触发、失败静默不重试、零持久化）；新增全局弹窗 NewVersionDialog（新版本号 / 当前 → 新版本 / 可滚动发布说明纯文本安全渲染 / 截断与空态兜底 / 「在 GitHub 查看」外链 / 「开始更新」跳转 `/settings?tab=update` 并置自动下载标记 / `online_update=0` 时禁用并提示 +「前往设置页」/「稍后」与 ESC、遮罩等价仅关闭本次）；设置页 Card 8「更新检查开关」开启确认文案改为如实描述；Card 8 新增跳转后自动下载一次性消费（已有任务 / 已就绪暂存 / 开关关闭不重复发起）；第 1 节状态管理 / 错误处理 / 组件体系同步；第 7 节 +2 框架行为行；第 8 节检查 1 / 6 / 12 同步、+检查 31~32；新增待复核小节；数据源 api-panel-core.md v3.12 / prd-panel-core.md v1.15 / 前端契约 panel-core-frontend-contract.md v1.1）；2026-12-28（v1.15 v0.8.2 侧栏菜单显示偏好增量：Action 21→23（+menuPrefsGet ↔ GET /panel/menu-prefs/get、+menuPrefsUpdate ↔ POST /panel/menu-prefs/update，S7 23/23）；设置页「常规」组新增 Card 10 菜单显示（当前账号可见菜单树逐项开关、面板设置固定开启不可隐藏、显示全部、每次切换即保存、失败回滚并提示；两角色与自定义角色可改自己的）；第 7 节侧边菜单渲染行扩展为在服务端角色过滤结果上叠加当前账号隐藏集合（隐藏 ≠ 禁用、当前页不跳转、顶栏标题仍取未过滤菜单树）；第 1 节错误处理 +AUTH_012 fields〔field=hidden/clearAll〕/INTERNAL 处置；第 8 节 +检查 27~30；新增待复核小节；数据源 api-panel-core.md v3.11 / prd-panel-core.md v1.14 / 前端契约 panel-core-frontend-contract.md v1.0）；2026-12-21（**Gate 1 订正，不升版本**：W-08⑤ 第 8 节检查 8「无 vue3-engine 栈 profile」旧口径订正为 go-vue3 现状（与头部组件体系 2026-11-30 订正对齐）；关联登记：Sigstore 校验实现改为编译期依赖 sigstore-go 离线校验〔api-panel-core.md v3.8 Gate 1 订正 W-07，界面与交互零变化〕、ADR-037 设计默认经用户 2026-12-21 确认）；2026-12-20（v1.14 v0.8.1 B1 增量——面板内在线更新：Action 17→21（+updateStatus / updateDownload / updateInstall / updateRollback）；Card 8 由「更新检查」扩展为「更新」卡（允许在线更新开关 + 检查更新 + 下载并校验 + 安装并重启〔输入目标版本号确认〕+ 回退到上一版〔输入上一版版本号确认〕+ 更新状态与最近一次结果）；关于页 +更新状态行（只读）；字典 +panel_update_state；错误处理 +PANEL_016~025；数据源 api-panel-core.md v3.8，ADR-037 设计默认待复核）；2026-12-19（v1.13 UI 反馈轮（用户 /frontend-design + /visualize）：①顶栏不再放下拉框，只保留明暗切换（日/月图标按钮）与语言切换（Language 图标按钮）两个图标按钮，配色主题只在设置页外观卡切换；②设置页去掉说明性/AI 味提示文案；③语言设置合并为单张「界面语言」卡（移除 Card 6 面板参数，面板级默认语言不再在页面编辑）；④木构/靛蓝两套主题配色微调（visual-theme-reskin v2.2）；Action/接口/字典零变化）；2026-12-19（v1.12 图标：外观（明暗模式 + 配色主题）卡补全并统一接口路径——三套配色主题 木构 · 暖调 / 靛蓝 · 冷调（默认/预装）/ 明亮 · 青绿，按账号偏好切换、与明暗模式独立（d0-clarification-v080-r2-2026-12-19.md §3、visual-theme-reskin-2026-12-19.md v2.0）；Action 表补 appearanceGet/appearanceUpdate 两行（路径 /panel/appearance/get，W-01/W-02 本轮一起修）；顶栏行补配色主题与明暗两个选择；第 8 节 +22）；2026-12-19（v1.11 v0.8.0 重发增量——界面语言按账号偏好：设置页「常规」与顶栏增加界面语言选择（简体中文 / English，与外观并排，两角色都能改自己的、立即生效）；Action 13→15（+languageGet / languageUpdate）；Card 6 面板参数改为面板级默认语言（zh-CN / en-US 两项，admin 可改）；第 7 节顶栏行补界面语言选择；第 8 节 +全站双语文案与切换自查；数据源 api-panel-core.md v3.7）；2026-12-16（v1.10 外观：顶栏与设置页可选跟随系统 / 浅色 / 深色，按账号保存）；2026-12-10（v1.9 fix 轮：5.2 关于页三卡布局；2026-12-01（v1.8 面板证书生命周期增量（数据源 api-panel-core.md v3.4 D-P26，输入 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F1/F4/F6/F9）：**Action 11→13**（+certDeployToPanel / certDetach）；Card 4 HTTPS 设置——域名不符警示、「为当前域名申请」（不符时可用）、「安装已有证书」与「解除面板证书」入口、待重启常驻提示；Card 5 面板证书——域名不符 tag 与「为当前域名申请」可用口径（PANEL_011 不再出现于不符场景）；页面级横幅 +「HTTPS 模式的修改在重启面板服务后生效」；Card 4 生效口径订正（to off=配置即时保存、监听随重启生效，A-P3）；错误处理 +PANEL_015） |
| 用户类型 | admin（框架级行为：菜单渲染/首访 HTTPS 提示/页面切换的加载反馈与失败恢复/弹窗抽屉关闭期间的侧栏点击/安全入口前缀寻址/访问频次超限的全局提示在本节定义，readonly 文档引用本文） |
| 唯一数据源 | 02-detailed/api/api-panel-core.md v3.12（v1.16 同步；前端调用契约 panel-core-frontend-contract.md v1.1） |
| 组件体系 | Vue 3 + Naive UI（knowledge/architecture-choices 栈版本表；栈 profile 为 go-vue3〔**2026-11-30 订正**：原写「无激活栈 profile」，与 profile 已激活 go-vue3 的现状不符〕，该栈规范未定义 Scm* 组件体系，组件选型为 Naive UI；v1.14 +NProgress / NSpin；v1.15 Card 10 复用 NSwitch / NButton / NAlert / NSpin；v1.16 新版本提醒弹窗复用 NModal / NButton / NAlert，发布说明滚动区纯文本渲染，不引入 Markdown 渲染器） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约 + R-09/R-10 + ADR-018 + FL v1.10 + ADR-028/029/037 + v0.7 D0（A3/B6/E1）+ v0.8.1 D0（面板在线更新）+ v0.8.2 D0（侧栏菜单显示偏好，d0-clarification-menu-visibility-2026-12-28.md）+ v1.15 D0（新版本登录后弹窗提醒，d0-clarification-online-update-popup-2027-01-02.md）+ go-vue3 栈规约 frontend-03-ui-ux-specs（Naive 弹窗 / Esc 关闭 / 三主题明暗验收 / 文案人话）推导，标注于各节（待复核小节列明） |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | panel-core（域前缀 /panel） | api 文档 3.1 |
| 业务类型 | master_data（panel_config 配置单例：无 MQ、无状态机流转）+ 动作型（**v1.14 在线更新**：一次性异步任务与文件系统编排，任务状态 panel_update_state 为过程数据、读时派生，api D-P33；ADR-037） | 分册 2.1 判据；api 4.1.2 |
| 页面类型 | 全部 config（无 Tab 切换/左树右表/拖拽画布场景；设置页多 Card 内联表单沿用 profile-self 惯例；v1.14 在线更新为 Card 内状态区 + 两步确认 Modal + 重启等待遮罩，不建独立路由；**v1.16 登录后新版本提醒为全局弹窗（挂 MainLayout 根级），不新增路由 / 页签；「开始更新」复用设置页 `/settings?tab=update` 既有标签**） | 分册 2.2；api-account-auth 5.3 先例 |
| UI 框架 | Naive UI（NForm/NSelect/NSwitch/NInputNumber/NAlert/NTag/NModal/NPopconfirm/NCode；v1.14 +NProgress / NSpin / NInput；v1.16 +NModal（新版本提醒弹窗）） | 栈版本表 |
| 状态管理 | Pinia：panelStore（configDetail/pendingRestart/menuTree；v1.14 +updateStatus/updateStatusTimer/restartMask；**v1.15 +hiddenMenus/menuPrefsLoaded/menuPrefsError 与 loadMenuPrefs/saveMenuPrefs/clearHiddenMenus/resetMenuPrefs**；**v1.16 +loginUpdatePending / loginUpdateNotice / pendingUpdateAutoDownload 与 markLoginUpdatePending / runLoginUpdateCheck / dismissLoginUpdateNotice / requestUpdateAutoDownload / consumeUpdateAutoDownload / resetLoginUpdatePrompt（全部瞬态内存态，不写 localStorage / sessionStorage / user_pref）**）；枚举常量 store（与 account-auth 共用 enums.ts） | 栈版本表 |
| 错误处理 | 统一拦截器按 api 3.4 code 分流：AUTH_001/002→跳登录（复用 account-auth 拦截器）、AUTH_003→提示刷新、AUTH_008→边界原因提示（ADR-018）、AUTH_012→fields 逐字段提示、PANEL_001→custom 地址必填、PANEL_002→证书解析/配对失败、PANEL_003→需先导入/申请对应来源证书、PANEL_004→"更新检查未开启"、PANEL_005→"版本源不可达"（不自动重试，api D-P09）、PANEL_006→语言取值不支持、PANEL_007→"请先绑定域名再申请证书"、PANEL_008→"nginx 不可用或 80 端口未监听（无法完成 HTTP-01 验证）"，另有 data.reason 时在固定文案后追加展示后端原因（v1.6：api v3.1 新增分支「未找到已被 nginx 加载的 80 端口站点配置，请检查 nginx 主配置的 include 设置」）、PANEL_009→ACME 签发/续期失败原因展示（不自动重试，api D-P13）、PANEL_010→证书状态不允许该操作、PANEL_011→"已有有效 ACME 证书，续期请用重试"（v1.8：该码仅在证书域名与绑定域名相符时出现——域名不符时申请直接放行替换式，不再拦截）；**v1.5 新增**：PANEL_013→"会话时长由服务启动环境变量指定，无法在页面修改"（Card 7 页面级，api D-P23）、PANEL_014→"配置文件写入失败：{data.reason}"（Card 7 页面级）；**v1.8 新增；Gate 1 W-07 订正**：PANEL_015→固定两态文案（单句、不依赖 data 两值非空）——域名不符→「证书不适用于当前绑定的域名」（tooltip 可补「证书覆盖 {certDomains}；当前绑定 {bindDomain}」；bindDomain=null 时不会出现本态），证书不可用→「证书尚未签发成功或已失效」（Card 4「安装已有证书」弹窗内联）；**v1.14 新增（在线更新，api D-P29~D-P34）**：PANEL_016→「面板内在线更新未开启，请先在面板设置中开启」（Card 8 页面级，开关未开时下载 / 安装 / 回退被拒的兜底）、PANEL_017→「已有更新任务正在进行，请等待其结束」+ 重拉 updateStatus（data.state 为当前任务状态）、PANEL_018→「没有已校验通过的版本，请先下载并校验」、PANEL_021→安装确认框内逐项展示 data.items 中 ok=false 的环境条件（reason）、PANEL_022→确认输入框字段错误「输入的版本号不一致，请核对后重新输入」（data.expected 为应输入值）、PANEL_023→「没有可回退的版本」+ 刷新 Card、PANEL_024→「面板程序替换失败，已恢复原状，面板继续以当前版本运行：{data.reason}」、PANEL_025→「该版本的数据库变更不能在面板内回退，请在服务器终端执行安装脚本升级」并列出 data.migrations（经 update/status.error 与 install 同步拒绝两处呈现）；PANEL_019 / PANEL_020 为异步任务失败态，经 updateStatus.error.reason 呈现（不弹窗）；**跨模块公共码 RATE_LIMITED**→拦截器全局提示「请求过于频繁，请 {data.retryAfterSeconds} 秒后再试」（api D-P24；HTTP 状态为 429，包络仍按 code 解析——不触发 404 分支）；scope=auth 时登录页作页面级倒计时处理（PageSpec account-auth 第 5.2 节，本模块不重复提示）；**v1.15 新增（菜单显示偏好，api v3.11 D-P35）**：AUTH_012（fields `field=hidden` / `field=clearAll` / `field=body`）→ Card 10 内不改变服务端偏好、回滚开关到上次成功状态，并提示「菜单显示没有保存到账号，请稍后重试」类文案（服务端 fields 可读消息可附后，不展示错误码与内部术语）；INTERNAL（user_pref 读写失败）→ 保存时同上回滚并提示；读取（menuPrefsGet）失败 → 按空数组「全部显示」回落（侧栏正常显示全部菜单，不弹全局错误），Card 10 展示行内错误与「重试」；**v1.16 新增（登录后新版本提醒，api v3.12 D-P37/D-P38）**：登录后自动检查失败一律静默——PANEL_004（更新检查未开启，零版本源外呼）→ 静默结束不弹窗不提示不重试；PANEL_005（版本源不可达 / 超时 / 格式不符 / 响应体超限）→ 静默结束不弹全局错误、不弹窗、不重试；AUTH_001/002/003 / 网络 / INTERNAL → 静默结束（AUTH_001/002 全局跳登录按既有拦截器行为）；设置页手动检查的 PANEL_004 / PANEL_005 既有提示保持不变；弹窗「开始更新」跳转后自动下载遇 PANEL_016 / PANEL_017 等复用 Card 8 既有错误处理（提示 + 重拉 updateStatus，不新增错误码）；只读 / 自定义角色越权调用 update-check 仍 AUTH_008 | api 3.4 |

## 第 2 节 Action 定义（与 API 一一对应）

| Action | 方法 | 路径 | 页面 | 权限 | CSRF |
|--------|------|------|------|------|------|
| configDetail | GET | /panel/config/detail | settings（+框架 HTTPS 提示派生；含 bindDomain/session/rateLimit 组） | admin+readonly | — |
| configUpdate | POST | /panel/config/update | settings（各 Card 分域提交，含域名绑定 Card 的绑定/解绑） | admin | ✓ |
| sessionUpdate | POST | /panel/config/update-session | settings·会话时长 Card（v1.5 新增） | admin | ✓ |
| entryPathRegenerate | POST | /panel/config/regenerate-entry-path | settings·安全入口 Card | admin | ✓ |
| certUpload | POST | /panel/config/upload-certificate | settings·HTTPS Card | admin | ✓ |
| certStatus | GET | /panel/cert/status | settings·面板证书 Card | admin+readonly | — |
| certRequest | POST | /panel/cert/request | settings·面板证书 Card | admin | ✓ |
| certRetryRenewal | POST | /panel/cert/retry-renewal | settings·面板证书 Card | admin | ✓ |
| certDeployToPanel | POST | /panel/cert/deploy | settings·HTTPS Card「安装已有证书」弹窗（v1.8 新增） | admin | ✓ |
| certDetach | POST | /panel/cert/detach | settings·HTTPS Card「解除面板证书」（v1.8 新增） | admin | ✓ |
| languageGet | GET | /panel/language/get | 顶栏与设置页「常规」·界面语言（v1.11 新增） | admin+readonly | — |
| languageUpdate | POST | /panel/language/update | 顶栏与设置页「常规」·界面语言切换（v1.11 新增） | admin+readonly（改自己的偏好） | ✓ |
| appearanceGet | GET | /panel/appearance/get | 顶栏与设置页「常规」·外观（明暗模式 + 配色主题，v1.10 引入；v1.12 路径统一三段式与补登） | admin+readonly | — |
| appearanceUpdate | POST | /panel/appearance/update | 顶栏与设置页「常规」·外观切换（明暗/配色主题，v1.10 引入；v1.12 补登） | admin+readonly（改自己的偏好） | ✓ |
| menuList | GET | /panel/menu/list | 框架侧边菜单（全局） | admin+readonly（服务端过滤；v1.15 响应结构不变，隐藏偏好由前端渲染层叠加过滤） | — |
| menuPrefsGet | GET | /panel/menu-prefs/get | settings·常规·菜单显示 Card + 框架侧边菜单（v1.15 新增） | admin+readonly（含自定义角色；登录会话即可，仅读本人隐藏列表） | — |
| menuPrefsUpdate | POST | /panel/menu-prefs/update | settings·常规·菜单显示 Card（逐项开关 / 显示全部；v1.15 新增） | admin+readonly（含自定义角色；改自己的隐藏列表，不写审计、不新增权限键） | ✓ |
| versionGet | GET | /panel/system/version | about | admin+readonly | — |
| updateCheckRun | POST | /panel/system/update-check | settings·更新 Card 手动检查 + 登录后新版本提醒自动检查（v1.14：响应 +canDownload；v1.16：同一 Action 兼供手动与登录后自动检查，响应 additive +releaseNotes / +releaseNotesTruncated / +releaseUrl；自动检查走 `updateCheckRun({ silent: true })` 静默） | admin | ✓ |
| updateStatus | GET | /panel/update/status | settings·更新 Card（进入拉取；downloading / verifying / installing 期间轮询）+ about·更新状态行（v1.14 新增） | admin+readonly | — |
| updateDownload | POST | /panel/update/download | settings·更新 Card「下载并校验」+ 新版本提醒弹窗「开始更新」跳转后自动发起一次（v1.14 新增；v1.16：仅 online_update=1 且无进行中任务 / 无已就绪暂存版本时由更新卡自动调用一次，复用同一 Action） | admin | ✓ |
| updateInstall | POST | /panel/update/install | settings·更新 Card「安装并重启」确认框（输入目标版本号；v1.14 新增） | admin | ✓ |
| updateRollback | POST | /panel/update/rollback | settings·更新 Card「回退到上一版」确认框（输入上一版版本号；v1.14 新增） | admin | ✓ |

> S7 一致性：v1.15 起 23 Action 与 api-panel-core.md v3.12 一一对应（v1.16 同步 api v3.12：接口数 23 不变，update-check 响应字段 additive 扩展）（一接口一 Action，无未覆盖接口、无虚构接口；**v1.15：+menuPrefsGet ↔ GET /panel/menu-prefs/get、+menuPrefsUpdate ↔ POST /panel/menu-prefs/update，S7 23/23**；v1.14 止 21 Action 与 api v3.8 一一对应〔+updateStatus / updateDownload / updateInstall / updateRollback〕；v1.12 起 17 Action（13 既有 + languageGet/languageUpdate + appearanceGet/appearanceUpdate）与 api-panel-core.md v3.7 一一对应（一接口一 Action，无未覆盖接口、无虚构接口；域名绑定/解绑并入 configUpdate.bindDomain——api D-P12，不设独立接口故无独立 Action；v1.5：+sessionUpdate ↔ POST /panel/config/update-session；v1.8：+certDeployToPanel ↔ POST /panel/cert/deploy、+certDetach ↔ POST /panel/cert/detach；v1.11：+languageGet ↔ GET /panel/language/get、+languageUpdate ↔ POST /panel/language/update；v1.12：+appearanceGet ↔ GET /panel/appearance/get、+appearanceUpdate ↔ POST /panel/appearance/update，S7 17/17）。机制型能力（FR-01~03 安装部署、FR-07 首访提示、FR-08 布局骨架、FR-11 认证承载、FR-20 访问频次管控〔全局中间件，经 detail.rateLimit 只读展示〕、监听重启 systemctl、HostGuard 拦截、配置变更通知、全站界面文案双语与菜单 key 翻译、三套配色主题令牌切换）无接口即无 Action，见第 7 节框架行为注记。**v1.16**：Action 仍 23 个（S7 23/23 不变）——登录后新版本提醒不新增 Action：登录后自动检查复用 `updateCheckRun`（POST /panel/system/update-check；与手动检查同一 Action，传 `{silent:true}`），弹窗「开始更新」跳转后的自动下载复用 `updateDownload`（POST /panel/update/download）；弹窗展示 / 关闭 / 自动下载标记为前端瞬态，无独立接口。

## 第 3 节 字典 Key 清单

| Key | 取值（=01-solution/04-business-enum.md 定稿） | 用途 |
|-----|--------------------------------------------|------|
| https_mode | off / self_signed / imported / acme | HTTPS 模式下拉 + 模式 tag（colorTag；v1.1 增量 +acme，api D-P14） |
| listen_scope | all / localhost / custom | 监听范围下拉 |
| panel_cert_source | self_signed / imported / acme | 证书摘要展示（来源 tag；v1.1 增量 +acme，ADR-029） |
| cert_status | valid / expiring_soon / renew_failed / expired | 面板证书 ACME 状态 tag（v1.1 新增引用；池定义 5 值，本模块呈现 4 值子集——同步终态无 pending，api D-P13） |
| config_effect_mode | immediate / restart_required | 生效方式标识（effectMode 渲染；v1.5：session 组恒为 restart_required，Card 7/9 角标复用） |
| panel_update_state（v1.14） | idle / downloading / verifying / ready / installing / failed | 更新 Card 任务状态 tag + colorTag、按钮可用性与轮询判定依据（过程数据，读时由 update/status 派生，api D-P33；自动 / 手动回退结果经 lastResult.outcome 字段表达，不占本枚举） |
| panel_role | admin / readonly | 菜单/按钮可见性判定（authStore 复用） |
| panel_lang（v1.15 补列，来源 04-business-enum.md：zh-CN / en-US） | zh-CN / en-US | 界面语言（v0.8.0 定稿入池，api D-P27）：面板级默认 `panel_config.lang` 仅配置文件/初始化设定，账号偏好 `user_pref panel.lang` 由界面语言卡与顶栏切换（两角色可改自己的；未登录页与无账号偏好账号取面板默认；config/update.lang 非法值 PANEL_006，账号偏好接口非法值 AUTH_012 fields） |
| panel_palette（v1.15 补列，来源 04-business-enum.md：wood / indigo / bright / forest / dusk / ink） | wood / indigo / bright / forest / dusk / ink | 外观配色主题（v0.8.0 定稿入池，api D-P28）：木构 · 暖调 / 靛蓝 · 冷调（默认、预装）/ 明亮 · 青绿；账号偏好 `user_pref panel.palette`（无记录=indigo），与明暗模式 `panel.theme`（system / light / dark）独立；外观卡切换、即时生效、保存失败提示并保持本地效果 |

lang 为 `panel_lang` 枚举（zh-CN / en-US，v3.7 定稿入池，来源 04-business-enum.md；面板级默认 `panel_config.lang` 仅配置文件/初始化设定，页面不提供入口；账号偏好 `user_pref panel.lang` 由界面语言卡与顶栏切换，读取顺序：账号偏好 → 面板全局 → zh-CN，api D-P27 / I-P08）；palette 为 `panel_palette` 枚举（wood / indigo / bright / forest / dusk / ink，来源 04-business-enum.md；账号偏好 `user_pref panel.palette` 无记录=indigo 预装默认，与明暗模式独立，api D-P28）；布尔项 entry_path_enabled / update_check / online_update（v1.14）用 NSwitch（0/1，公共布尔约定）；面板证书挑战方式固定 http_01（api 3.4 常量，非请求参数无字典项）；**v1.14 局部常量**：最近一次更新结果 lastResult.outcome ∈ success / rolled_back / failed（字段级取值约定，非枚举池条目）。**v1.15**：菜单显示偏好 `hidden` 列表元素为菜单注册表 Key（如 `monitoring` / `user-security` / `users` / `roles` / `files-trash` 等，运行期字符串集合，非枚举池条目，无字典 Key）；`panel-settings` 为固定不可隐藏 Key（`MENU_PREFS_PROTECTED_KEY`，与 api 3.4 常量一致）；本增量零新增枚举 / 零扩值。**v1.16**：零新增枚举 / 零新增字典 Key——`releaseNotes`（发布说明文本）/ `releaseNotesTruncated`（布尔）/ `releaseUrl`（https URL 字符串）均为 update-check 响应字段，非枚举池条目；`loginUpdatePending` / `loginUpdateNotice` / `pendingUpdateAutoDownload` 为前端瞬态状态，不入字典；更新任务状态仍引用既有 panel_update_state（无新取值）。

**数据源规范偏差声明**（同 account-auth 先例）：不实现 `POST /{domain}/dict/batch`（分册 3.6）——面板单机、枚举全部固定值，字典由前端 TS 常量提供（enums.ts 单一事实源，与 account-auth 共用同一文件）。此偏差为设计决策，待 Gate 1 复核。

**状态颜色方案**（分册 3.1 语义映射）：

| Key::值 | 颜色 |
|---------|------|
| https_mode::off | gray |
| https_mode::self_signed | blue |
| https_mode::imported | green |
| https_mode::acme | blue（「ACME 证书」tag，v1.1） |
| panel_cert_source::self_signed | blue |
| panel_cert_source::imported | green |
| panel_cert_source::acme | blue（v1.1） |
| cert_status::valid | green（v1.1） |
| cert_status::expiring_soon | orange（v1.1，「30 天内到期」） |
| cert_status::renew_failed | red（v1.1，附 lastError 展示） |
| cert_status::expired | gray（v1.1） |
| config_effect_mode::immediate | green（「即时生效」tag） |
| config_effect_mode::restart_required | orange（「需重启」tag） |
| updateAvailable | true=blue「有新版本」/ false=green「已是最新」 |
| panel_update_state::downloading / verifying / installing（v1.14） | blue（附 loading；downloading 另显进度条） |
| panel_update_state::ready（v1.14） | green（「已校验，可安装」） |
| panel_update_state::failed（v1.14） | red（附原因） |
| lastResult.outcome::success / rolled_back / failed（v1.14） | green / orange / red |
| pendingRestart | true=orange 警示横幅 |

## 第 4 节 列表页

本模块**无列表页**：panel_config 为单例配置（api 4.1.2 无状态机、detail 单例读无分页），无台账/清单场景——诚实对应接口，不虚构列表。交互确认第 2/3/4 项（查询条件/表格列/operList）经此声明判定为 N/A；操作按钮下沉到第 5 节各 Card（确认项 4 的落位）。

## 第 5 节 表单页

### 5.1 面板设置（settings）— 路由 /settings

**权限**：admin+readonly 可见（ADR-018 全可看）；全部变更控件 admin 专属（readonly 渲染为禁用态，见 readonly 文档）。

**页面级横幅**（进入页面及每次 configDetail 刷新后计算）：

| 条件 | 展示 |
|------|------|
| detail.pendingRestart=true | NAlert type=warning「监听配置已修改，重启服务后生效（systemctl restart dougong）」——关闭横幅不可手动消除，重启后随 pendingRestart=false 自动消失（api D-P02 派生标识） |
| detail.session.pending !== null（v1.5 新增） | NAlert type=warning「会话时长已修改，重启服务后生效（systemctl restart dougong）」——与监听横幅各自独立判定、可同时出现；重启后随 pending=null 自动消失（api D-P23 派生标识，不落库） |
| location.protocol==='http:' 且 detail.https.mode==='off' | NAlert type=info「当前使用 HTTP 明文连接，建议启用 HTTPS（设置页下方可配置）」——FR-07「建议但不强制」口径；HTTPS 模式非 off 时不展示 |
| detail.https.restartPending=true（v1.8 新增） | NAlert type=warning「HTTPS 模式的修改在重启面板服务后生效，当前仍在按启动时的{HTTPS / HTTP 明文}方式提供服务」——不可手动消除，重启后随 restartPending=false 自动消失（api v3.4 detail.https.bootMode/restartPending，A-P3；与监听横幅、会话时长横幅各自独立判定、可同时出现） |

**页面分组与顺序（v1.2 重排，v0.1.2 用户反馈第 7 项；v1.5 +Card 9；**v1.15 +Card 10 菜单显示**）**：10 Card 语义编号（Card 1~9 既有不变 + **Card 10 菜单显示**〔v1.15〕），**呈现顺序按四分组重排**并加分组标题（NText depth=3 分组小节标题，视觉层级：分组标题—Card 两级）：

| 分组 | 顺序 | Card |
|------|------|------|
| 常规 | ① | 外观（v1.10 引入；v1.12 明暗模式 + 配色主题两个选择，个人偏好）→ 界面语言（v1.11，个人偏好；v1.13 起为唯一语言设置卡；原 Card 6 面板参数已合并移除）→ **Card 10 菜单显示（v1.15，个人偏好；v1.15 起挂「常规」组末尾）** |
| 网络与访问 | ② | Card 1 监听设置（listen）→ Card 2 安全入口（entryPath）→ Card 3 域名绑定（bindDomain）→ **Card 9 访问频次（rateLimit，v1.5 新增，只读展示）** |
| 安全与证书 | ③ | Card 4 HTTPS 设置（https）→ Card 5 面板证书（cert ACME）→ Card 7 会话时长（session） |
| 关于 | ④ | Card 8 更新（updateCheck + 在线更新；v1.14 由「更新检查」扩展） |

（原 v1.1 顺序 Card 1→2→3→4→5→6→7→8 的「语言被挤至第 6、会话第 7」跳跃问题就此收敛；HTTPS Card 的 to acme 前置引导锚点仍指向 Card 5（同分组相邻）。）

**提交粒度决策**（确认项 5）：10 个 Card 各自独立提交（同 account-auth profile-self 惯例：无跨 Card 草稿态），每个可写 Card 一个「保存」按钮，仅提交本 Card 字段（api configUpdate 为部分字段集语义；Card 7 经独立接口 sessionUpdate，Card 8 的两个开关经 configUpdate、更新动作经 update* 独立接口〔v1.14〕，Card 9 只读无保存；**Card 10 菜单显示无保存按钮——按每次切换即保存（个人偏好先例同外观 / 界面语言：切换即提交），经 menuPrefsUpdate 独立接口，成功以响应 hidden 覆盖本地集合、不 re-fetch configDetail**）；其余可写 Card 成功后统一 re-fetch configDetail 刷新 effectMode/pendingRestart/session.pending（域名绑定 Card 生效无需刷新绑定值以外的状态；面板证书 Card 动作后另行 re-fetch certStatus）。

#### Card 1 监听设置（listen）

| 字段 | 组件 | 校验 | 默认/说明 |
|------|------|------|----------|
| 监听范围 | NSelect（listen_scope） | 必填 | all=0.0.0.0；scope≠custom 时隐藏地址框 |
| 监听地址（条件显隐） | NInput | scope=custom 时必填，合法 IP/主机名（api I-P02）；PANEL_001 提示 | — |
| 监听端口 | NInputNumber | 必填；1024..65535（api I-P02/DDL CHECK）；AUTH_012 fields 提示 | 安装时生成值 |

**按钮**：`保存`（configUpdate，仅本 Card 字段）→ 成功 toast「已保存，重启服务后生效」+ pendingRestart 横幅出现；Card 角标 NTag「需重启」(orange)（config_effect_mode）。

#### Card 2 安全入口（entryPath）

| 字段/元素 | 组件 | 说明 |
|----------|------|------|
| 启用开关 | NSwitch | 切换即触发确认流（见下），不直接提交 |
| 当前入口路径 | NCode + `复制` 按钮 | enabled=true 时展示；readonly 可见完整路径（FL 附录B 决策） |

**交互流**（v1.4：三个动作成功后都**整页跳转**到新地址下的设置页——当前页面是按旧地址加载的，`<base>` 还是旧值，成功后再发的任何请求都带旧前缀、会被入口网关拦掉，故不在当前页继续请求；跳转前在会话存储记一笔〔60s 时效〕，新页面挂载时补成功提示并再次展示路径，prd N2 遗忘风险对策不丢）：
1. 开关 0→1：NModal 确认（文案含风险提示「开启后未携带入口路径的访问将被拒绝，请妥善保存路径」）→ configUpdate {entryPathEnabled:true} → 若无既有路径服务端自动生成（api 4.1.4）→ 成功后**整页跳到 `/{entryPath}/settings`**，新页面弹 NModal 大字展示路径 + 复制按钮（prd N2 遗忘风险对策）。
2. 开关 1→0：NPopconfirm 确认「关闭后任意路径均可访问面板」→ configUpdate {entryPathEnabled:false} → 成功后**整页跳到根地址 `/settings`**。
3. `重新生成路径`（NButton，enabled=true 时可用）：NPopconfirm 警告「旧路径立即失效，未保存新路径将无法访问」→ entryPathRegenerate → 成功后**整页跳到新路径下的设置页** + 新路径 NModal + 复制；PANEL_* 失败原路径不变、留在当前页（api 4.1.4）。

修改即时生效（EntryPathGuard 下一请求即用新值，api D-P03）；Card 角标 NTag「即时生效」(green)。审计提示：成功 toast 附「变更已记入审计」（api panel_entry_path_regenerated）。**依赖方自动同步说明（v1.5）**：三个动作成功后的提示（新页面的路径 NModal 或成功 toast）追加一句「依赖入口路径的功能（如数据库工具）会自动同步，无需重装」——由后端配置变更通知完成（api D-P21），前端无对应 Action；同步失败不影响入口路径变更，无需向用户呈现失败细节（依赖方自行补齐）。

#### Card 3 域名绑定（bindDomain，v1.1 新增）

| 字段/元素 | 组件 | 校验/说明 |
|----------|------|----------|
| 绑定域名 | NInput（占位「未绑定——填写域名后仅该域名可访问面板」） | RFC 1123 主机名、≤253、不含 scheme/path/端口（api D-P12；AUTH_012 fields.bindDomain→「域名格式不合法（应为主机名，不含 http:// 或路径）」） |
| 当前绑定状态 | 只读描述列表 | detail.bindDomain.value：null→NTag「未绑定」(gray)；非空→NCode 展示域名 + NTag「已绑定」(blue) |

**交互流**（api D-P12：绑定/解绑均经 configUpdate.bindDomain，null/空串=解绑）：
1. `绑定`（输入非空域名后可用）：**NModal 强确认**（ADR-028 风险对策，文案：「绑定后仅该域名可访问面板，IP 直连与其他域名将返回 404 无法访问。请确认域名已解析到本服务器，且已妥善保存其他访问方式（如安全入口路径）」）→ configUpdate {bindDomain:"…"} → 成功 toast「域名已绑定，即时生效（变更已记入审计）」。
2. `解绑`（已绑定时可见）：NPopconfirm「解绑后任意 Host 与 IP 均可访问面板」→ configUpdate {bindDomain:null} → 成功 toast「已解绑」。

即时生效（HostGuard 下一请求即用新值，api D-P16）；Card 角标 NTag「即时生效」(green)。

**绑定后醒目访问链接（v0.6.2）**：绑定成功后 Card 内显示 NAlert「请改用域名访问」+ 可点链接（沿用当前协议/端口/路径、仅主机换成绑定域名）。**不自动跳转**——避免域名尚未解析/配好时把用户锁在网页外（锁死时 `dougong unbind-domain` 救援）。链接由本地「刚绑定值」驱动：经 IP 绑定时绑定后的配置刷新本身被 HostGuard 404，仍须显示链接。

#### Card 4 HTTPS 设置（https）

| 字段/元素 | 组件 | 说明 |
|----------|------|------|
| HTTPS 模式 | NSelect（https_mode） | off/self_signed/imported/acme 四态（R-10 三态 + v1.1 增量 acme，api D-P14）；v1.8 生效口径订正（A-P3）：保存后配置即时生效、监听随重启生效——detail.https.restartPending=true 时 Card 顶部 NAlert warning「HTTPS 模式的修改在重启面板服务后生效，当前仍在按启动时的方式提供服务」（与页面级横幅同源，两处呈现；启动时模式由 detail.https.bootMode 展示于模式行旁内联 hint） |
| └ 域名不符警示（v1.8 新增） | NAlert warning（条件渲染） | certStatus.cert.domainMismatch=true 且 certStatus.bindDomain 非空时渲染：「当前证书属于旧域名 {certDomains 逗号拼接}，与绑定域名 {bindDomain} 不符，浏览器可能提示证书与访问域名不一致。需要为新域名单独申请证书」——数据源 certStatus（api v3.4 D-P26/F1；readonly 同样可见）；相符或未绑定域名时不渲染 |
| └ 模式说明 | 内联 hint | self_signed→「保存后系统自动生成自签证书」；imported→展开证书导入区；acme→「ACME 证书在下方『面板证书』Card 申请，申请成功后自动启用（勿在此手选）」 |
| └ 证书 PEM | NInput type=textarea（monospace） | certPem；仅 imported 展开 |
| └ 私钥 PEM | NInput type=textarea（monospace，粘贴态遮罩） | keyPem；仅 imported 展开；保存成功后清空不回显（api I-P06 零下发）。遮罩用 CSS（-webkit-text-security）只改显示不改值，多行粘贴的换行原样保留，附「显示私钥/隐藏私钥」开关临时核对。**必须多行文本域**：v0.5.0 前实现误用单行 password 框，粘贴多行 PEM 时换行被浏览器折成空格致导入失败，v0.5.1 回归本设计 |
| └ 当前证书摘要 | 只读描述列表 | cert 存在时展示：来源 tag（panel_cert_source）/颁发者/有效期（notAfter 过期临近橙色提示）；无「查看私钥」入口（api 3.3 脱敏） |

**按钮**：
- `保存`（configUpdate {httpsMode}）：to imported 前置校验证书已导入（PANEL_003→提示「请先导入证书与私钥」）；to acme 前置校验 panel_cert.source=acme 且未过期（PANEL_003→提示「请先在下方『面板证书』Card 申请 ACME 证书」，api D-P14）；to self_signed 成功 toast「已保存，自签证书已生成」（api D-P06 即时生成落库）；to off 成功 toast「已保存。HTTPS 将在重启面板服务后关闭」（**v1.8 订正（A-P3）**：原「to off 直接生效」表述作废——任何模式切换均为配置即时保存、监听随重启生效，重启提示见上方横幅与 Card 顶部警示）。
- `导入证书`（certUpload {certPem, keyPem}，仅 imported 展开区可见）：PANEL_002→「证书解析失败或与私钥不配对，请检查 PEM 内容」（R-14）；后端解析前对 PEM 容错重排——粘贴产生的空白坏格式（标记与正文挤在一行、base64 夹空格）去掉空白按 64 折行后再解析，只修空白不放宽配对校验（v0.5.1）；**导入即启用**（v0.5.2 拍板）：后端同事务把 https_mode 切到 imported，成功 toast「证书已导入并启用」+ 摘要刷新 +「上传证书」卡片显示「正在使用」（TLS 热读取库里证书，导入后实际即用这张，模式标签与之一致；此前导入不改模式致「自签证书 正在使用」谎报、且「重新生成自签」会覆盖导入证书）。
- `为当前域名申请`（certRequest，**v1.8 新增**，仅域名不符警示渲染时可用）：与 Card 5「申请证书」同一动作与 loading 语义（同步等待 ≤120s、文案「正在为新域名 {bindDomain} 签发证书（经 nginx 验证域名，最长约 2 分钟），请勿关闭页面」）——域名不符时后端放行替换式重签（api v3.4 D-P26/F2，PANEL_011 在此场景不出现）；成功 toast「证书已签发并替换，HTTPS 使用新域名的证书」+ 刷新 certStatus 与 configDetail（域名不符警示随新证书消失）。
- `安装已有证书`（**v1.8 新增；Gate 1 W-07 预禁规则订正**）：打开 NModal 选择证书——数据源=GET /sites/cert/list（网站管理证书清单跨模块消费；仅列 valid / expiring_soon 行，域名列辅助核对）；**行级禁用（与网站管理证书页行按钮同款，服务端校验为权威）**：installedOnPanel=true → 禁用 + tooltip「这张证书已安装到面板」；面板已绑定域名（certStatus.bindDomain 非空）且该行 domains 不含它 → 禁用 + tooltip「证书不适用于当前绑定的域名」；**面板未绑定域名（bindDomain=null）→ 不按域名禁用**（后端视为相符、允许安装，说明文案「未绑定域名，任何有效证书均可安装」）→ 选中后确认「把这张证书安装到面板？面板将改用该证书提供 HTTPS（重启面板服务后对新域名的监听生效）」→ certDeployToPanel {certId}；成功 toast「证书已安装到面板」+ 刷新 certStatus/configDetail；CERT_001→「证书不存在，请刷新后重试」；PANEL_015→两态文案（见第 1 节错误处理）。面板已有证书时按钮文案「更换面板证书」。
- `解除面板证书`（certDetach，**v1.8 新增**，panel_cert 存在时渲染）：NPopconfirm 强确认「解除后面板 HTTPS 将关闭（不换用自签证书）；网站管理中的证书记录不受影响。重启面板服务前，面板仍按启动时的方式提供服务」→ certDetach → 成功 toast「已解除面板证书，HTTPS 已关闭（重启面板服务后生效）」+ 刷新 certStatus/configDetail；Card 5 摘要回「未配置证书」。

配置保存即时生效、监听随重启生效（v1.8 订正，A-P3）；Card 角标「即时生效」旁待重启期间并列 NTag「监听待重启」(orange)（detail.https.restartPending 驱动）。

#### Card 5 面板证书（cert ACME，v1.1 新增）

**数据源**：certStatus（进入页面与 configDetail 并行拉取；申请/重试成功后 re-fetch）。

| 字段/元素 | 组件 | 说明 |
|----------|------|------|
| ACME 域名 | 只读文本 + 状态 | certStatus.acme.domain（=bind_domain 当前值）；未绑定时 NAlert info「请先在上方『域名绑定』Card 绑定域名」+ 锚点链接 |
| 挑战方式 | 只读文本 | 固定 http_01（经服务器已有 nginx 验证，api 3.4 常量；DNS-01 二期不展示） |
| 自动续期 | 只读 hint | 「ACME 证书到期前 30 天自动续期（每日后台调度，失败不自动轰炸）；失败后可手动重试」（api 4.1.3/D-P13）；**v1.8 追加**：「证书与绑定域名不符时不自动续期（不为旧域名续期），请为新域名重新申请」 |
| 证书摘要 | 只读描述列表 | cert=null→NTag「未配置证书」(gray)；存在→来源 tag（panel_cert_source，acme=blue）/状态 tag（cert_status，仅 acme 来源显示）/**域名不符 tag（v1.8：certStatus.cert.domainMismatch=true 时并列 red NTag「域名不符」，NTooltip「这张证书属于域名 {certDomains}，与当前绑定的 {bindDomain} 不符；需要为新域名单独申请」——api v3.4 D-P26/F1，readonly 同样可见）**/颁发者/有效期（notAfter 30 天内橙色）；**无「查看私钥」入口**（api I-P06） |
| 上次失败原因 | NAlert error（条件渲染） | cert.lastError（renew_failed 时展示，排障口径 FR-18） |

**按钮**：
- `申请证书`（certRequest，admin；未绑定域名时禁用——PANEL_007 前端预判；**v1.8：域名不符（domainMismatch=true）时可用**——替换式为新域名重新签发并替换旧证书，按钮旁 hint「将为当前绑定的 {bindDomain} 重新签发并替换旧证书」）：**loading 同步等待态**（api D-P13 同步终态 ≤120s：按钮 loading + 文案「正在签发（经 nginx 验证域名，最长约 2 分钟），请勿关闭页面」）；PANEL_008→固定文案「nginx 不可用或 80 端口未监听，无法完成域名验证」，有 data.reason 时在其后追加展示后端原因（v1.6：api v3.1 起含「未找到已被 nginx 加载的 80 端口站点配置，请检查 nginx 主配置的 include 设置」——引导检查 nginx 主配置，不自动改 include）；PANEL_009→展示 data.reason（不自动重试）；PANEL_011→「已有有效 ACME 证书（{notAfter} 到期），续期请使用下方重试」（**v1.8：该码仅证书域名相符时出现**——不符时申请直接放行，api v3.4 D-P26/F2）；成功→摘要刷新 + toast「证书已签发，HTTPS 已切换为 ACME 证书（记入审计）」（https_mode 联动 acme，api D-P14，同时刷新 configDetail；域名不符时文案「证书已签发并替换，HTTPS 使用新域名的证书」）。
- `手动重试续期`（certRetryRenewal，admin；仅 cert.source=acme 且 status=renew_failed 时可见）：loading 同步等待态同上；成功/失败反馈同申请（PANEL_010 在本可见条件下不会触发，兜底提示「当前状态无需重试」）。

即时生效；Card 角标「即时生效」。

#### Card 6 面板参数（v1.13 已合并移除）

原「面板参数」卡（仅含界面语言——面板级默认语言）已按 UI 反馈合并进「界面语言」卡：设置页只保留一张语言设置卡（见下），页面不再呈现 Card 6；面板级默认语言仍由配置文件/初始化设定，并作为未登录页与无账号偏好账号的默认值（接口 configUpdate.lang 保留，页面不提供入口）。

**界面语言（v1.11，唯一语言设置 Card，常规组；v1.13 合并）**：数据源 languageGet（GET /panel/language/get → {lang, explicit, default}）。NSelect（选项：简体中文 zh-CN / English en-US；当前值取 lang）——切换即调用 languageUpdate {lang}，成功后立即切换全部界面文案并提示「已保存」；两角色都能改自己的（不写审计、存账号偏好 user_pref panel.lang）；保存失败时提示并保持原界面语言。（v1.13：去掉 hint 说明性文案；页面只保留这一张语言设置卡）

**外观（v1.10 引入；v1.12 补全，个人偏好 Card，常规组）**：数据源 appearanceGet（GET /panel/appearance/get → `{theme, explicit, palette, paletteExplicit}`）。两个 NSelect：①明暗模式（theme：跟随系统 system / 浅色 light / 深色 dark）；②配色主题（palette：木构 · 暖调 wood / 靛蓝 · 冷调 indigo〔默认/预装〕/ 明亮 · 青绿 bright）。任一改变即调用 appearanceUpdate（只携带变更项，另一项不传）→ 立即切换并提示「已保存」；保存失败提示「外观没有保存到账号，这台浏览器上仍然有效」并保持本地效果。两角色都能改自己的（不写审计、存账号偏好 user_pref panel.theme / panel.palette）；（v1.13：去掉 hint 说明性文案；配色主题只在设置页外观卡切换，顶栏只保留明暗切换图标按钮）三套主题令牌见 visual-theme-reskin-2026-12-19.md v2.2。

#### Card 7 会话时长（session，v1.5 由只读透传改为可编辑）

**数据源**：detail.session（configDetail；配置文件项，重启生效，api D-P23）。

| 字段/元素 | 组件 | 说明 |
|----------|------|------|
| 当前生效值 | 只读描述列表 | 绝对过期时长、空闲超时时长，按人类可读单位展示（换算规则：整天→「N 天」、整小时→「N 小时」、整分→「N 分钟」、否则「N 分 M 秒」；默认「12 小时」「2 小时」）——取 detail.session.absoluteTimeout / idleTimeout（运行中生效值） |
| 绝对过期时长（编辑） | NInputNumber（正整数）+ NSelect 单位（分钟 / 小时 / 天） | 登录后最长保持登录的时间；初值=当前生效值换算为「整数 + 单位」（取能整除的最大单位） |
| 空闲超时时长（编辑） | 同上 | 无操作多久需重新登录 |
| 待重启生效值 | NAlert warning（条件渲染） | detail.session.pending !== null →「已保存，重启服务后生效：绝对过期 {易读}，空闲超时 {易读}」；与「当前生效值」并排呈现两组值 |
| 环境变量锁定态 | NAlert info + 输入禁用 | detail.session.lockedByEnv=true →「会话时长由服务启动环境变量指定，无法在页面修改；请在服务环境中修改后重启面板」；隐藏「保存」按钮（写入口返回 PANEL_013） |
| 角标 | NTag「需重启」(orange) | effectMode=restart_required（config_effect_mode；会话时长为配置文件项，仅启动时读取） |
| 修改方式说明 | 内联 hint | 「修改后需重启面板服务生效；**调小时长会让已超出新时长的登录失效，调大不影响已登录的会话**（2026-12-01 Gate 1 W-08 落地，文案契约见 api-account-auth.md v2.3 §4.7）；也可直接编辑面板配置文件中的会话两项后重启」 |

**换算与校验（前端预检，服务端为权威）**：提交值 = 数值 × 单位秒数（分钟 60 / 小时 3600 / 天 86400），两项均为秒数整数。预检规则逐项内联提示，任一不通过时「保存」禁用：① 两项均为正整数；② 均不小于 1 分钟且不超过 30 天；③ 空闲超时时长不大于绝对过期时长。初值不能整分换算时以分钟为单位显示并标注「保存后将按分钟取整」。服务端 AUTH_012 fields 逐字段提示为最终判定；PANEL_013 / PANEL_014 → NAlert error 展示原因（PANEL_014 附 data.reason），输入保留可修正后重试。

**交互流（触发 → 弹窗 → Action → 接口）**：

1. **触发**：修改任一输入后「保存」按钮由禁用变可用；点击「保存」。
2. **弹窗**：NPopconfirm「保存后需重启面板服务才生效。确认保存？」——弹窗只做说明与确认，**确认前不发起任何请求**（确认类按钮不自带执行）；「取消」关闭弹窗并保留输入。
3. **Action**：点确认 → `sessionUpdate {absoluteTimeout, idleTimeout}`（秒）→ 接口 `POST /panel/config/update-session`（api D-P23；携带 CSRF）。
4. **反馈**：成功 → toast「已保存，重启服务后生效（变更已记入审计）」+ re-fetch configDetail（页面级出现「会话时长已修改，重启服务后生效」横幅，Card 内出现待重启生效值）；与配置文件当前值相同（幂等，响应 pending=null）→ toast「会话时长未变化」。
5. **重启后**：运行值变为新值，pending=null，横幅与待生效值自动消失。

#### Card 9 访问频次（rateLimit，v1.5 新增，只读展示）

**数据源**：detail.rateLimit（configDetail；配置文件项，页面不可修改，api D-P24/D-P25；v1.7：+trustedProxiesFromEnv——可信代理是否来自启动环境变量）。

| 字段/元素 | 组件 | 说明 |
|----------|------|------|
| 全部接口上限 | 只读文本 | `{globalPerMinute} 次 / 分钟（每个来源地址）` |
| 认证入口上限 | 只读文本 | `{authPerMinute} 次 / 分钟（每个来源地址；登录、passkey、恢复码登录）` |
| 可信代理 | NTag 列表 / 只读文本 | trustedProxies 逐项展示；**默认值 127.0.0.1、::1 展示为「本机回环地址（默认）」**，其余为手工登记的代理/CDN 地址段；空列表 →「未登记（不信任任何转发地址）」；trustedProxiesFromEnv=true 时列表旁加 NTag「由启动环境变量指定」（tooltip：修改配置文件不生效，需调整环境变量后重启面板）（v1.7） |
| 本次识别的来源地址 | 只读文本 + 内联提示 | `clientIp`；提示恒显：「若面板经反向代理或 CDN 访问，这里应显示你的实际访问地址；显示的是代理地址时，所有访问者会按该地址合并计数，需在配置文件登记可信代理后重启面板（同机反向代理默认已可信；CDN 或其他代理的地址段需手工登记，面板不内置）」 |
| 角标 | NTag「需重启」(orange) | effectMode=restart_required（配置文件项，修改后重启生效） |
| 修改方式说明 | 内联 hint | 「访问频次上限写在面板配置文件的访问频次（ratelimit）节，可信代理写在配置文件顶层的 trusted_proxies（也可用启动环境变量 DOUGONG_TRUSTED_PROXIES 指定，逗号分隔）；修改后需重启面板服务生效；本页不可修改」 |

无保存按钮、无任何写入口（prd OUT-9）。被限流时的提示见第 7 节「访问频次超限提示」行。

#### Card 8 更新（updateCheck + 在线更新；v1.14 由「更新检查」卡扩展，ADR-037）

**数据源**：configDetail（两开关：updateCheck / onlineUpdate，v1.14 detail +onlineUpdate 组）、updateCheckRun 结果（过程数据）、updateStatus（进入 Card 拉取；downloading / verifying / installing 期间轮询，见下）。

| 字段/元素 | 组件 | 说明 |
|----------|------|------|
| 更新检查开关 | NSwitch | 默认关（R-09）；切换 NPopconfirm：开启→**v1.16 文案更新**「开启后管理员登录时会自动检查一次，也可手动检查」（原「开启后可手动检查新版本，面板不会自动外呼」作废——与新行为冲突）；关闭→「关闭后完全禁止检查外呼」→ configUpdate {updateCheck}；与在线更新开关相互独立（api I-P05 / I-P11；v1.16 prd FR-16 修订） |
| 允许面板内在线更新（v1.14） | NSwitch | 默认关；切换 NPopconfirm：开启→「开启后可在面板内下载并安装更新，每次更新都需你手动发起并确认」；关闭→「关闭后不能在面板内下载、安装或回退更新」→ configUpdate {onlineUpdate}；即时生效；审计 panel_config_changed（field=onlineUpdate） |
| 检查更新 | NButton | 仅 admin 且更新检查开关开启时可用（api 权限矩阵 + I-P05 双重门控）；loading 态防重复点击 |
| 检查结果 | 内联结果区 | updateCheckRun 成功：updateAvailable=true → NTag「有新版本：{latestVersion}」(blue)（**v1.14**：canDownload=true 时其旁出现主按钮「下载并校验」；canDownload=false → 灰字「开启「允许面板内在线更新」后可在此下载并安装」）；false → NTag「已是最新」(green)；PANEL_004→提示开关未开启；PANEL_005→「版本源不可达，可稍后手动重试」（不自动重试，api D-P09） |

**在线更新区（v1.14；数据源 updateStatus；两角色可见，写按钮 admin 专属）**：

| 元素 | 组件 | 说明 |
|------|------|------|
| 环境检查 | 四项状态行（✓ / ✗ + 原因） | envCheck.items：Linux / 面板服务由 systemd 托管 / 安装位置可写 / 面板程序路径可定位；supported=false 时「下载并校验」仍可用，安装与回退按钮禁用并在此逐项说明不满足的条件（PANEL_021 前端预判，服务端为权威） |
| 当前版本 / 上一版 | 只读文本 | currentVersion；previous=null →「没有上一版」；previous.available=false →「上一版 {version}（已用掉，不可再回退）」；否则「上一版 {version}，可回退」 |
| 更新来源 | 只读文本 | source.apiBaseUrl / downloadBaseUrl（后者为空 →「发布页默认地址」）；配置文件项，页面不可改 |
| 任务状态 | Tag(panel_update_state) + 进度 | idle 不显示；downloading → blue + NProgress（receivedBytes / totalBytes，totalBytes 未知时为不确定进度）；verifying → blue「正在校验」；ready → green「版本 {staged.version} 已校验通过，可以安装」+ 五项结论（staged.checks：SHA-256 校验 / 签名验证 / 包结构 / 可运行检查 / 数据库变更可回退）；installing → blue「正在安装并重启面板」；failed → red「{error.reason}」（error.code=PANEL_025 时并列出不可回退的数据库变更 migrations[]，暂存版本保留供查看） |
| 已下载的版本 | 只读描述列表 | staged.version / sizeBytes 人性化 / sha256（等宽，截断 + 复制）/ verifiedAt 本地时区；无已下载版本时整块不显示 |
| 最近一次结果 | 只读文本 + Tag | lastResult=null →「尚无更新记录」；outcome=success → green「{at 本地时区} 已更新到 {toVersion}」；rolled_back → orange「{at} 更新到 {toVersion} 后未能启动，已自动回退到 {fromVersion}」；failed → red「{at} 更新到 {toVersion} 后未能启动，自动回退也未成功：{reason}。请在服务器终端重新运行安装脚本」 |

**按钮与交互流（admin；「允许面板内在线更新」开启时）**：

| 按钮 | 可用条件 | 交互流 |
|------|---------|--------|
| 下载并校验 | state ∈ idle / failed / ready（重新下载）且 envCheck 不限 | 点击 → updateDownload（无参数）→ Card 进入 downloading；**每 2s 轮询 updateStatus**直到离开 downloading / verifying；页面隐藏暂停、离开页面清理定时器；成功（ready）→ 停止轮询并刷新 Card；失败（failed）→ 停止轮询并按 error.reason 展示（PANEL_020 / PANEL_019 / PANEL_025 经 status.error 呈现，不弹窗、不自动重试）；同步拒绝 PANEL_017 →「已有更新任务正在进行，请等待其结束」+ 重拉状态；PANEL_016 → 开关未开启的兜底提示 |
| 安装并重启 | state=ready 且 staged.checks 五项全为 true 且 envCheck.supported | 点击 → NModal（宽 520px，标题「安装并重启 — {staged.version}」）：汇总（当前版本 → 目标版本；提交后约 5 秒内面板自动重启，页面会短暂无法访问；新版本未能启动时自动回退到当前版本）+ **NInput 输入目标版本号**（去首尾空白、可带前导 v；≠ staged.version 时「安装」禁用；不提供「不再询问」）→ updateInstall {version} → 成功：Card 进入 installing + **全屏遮罩**「正在重启面板…」 |
| 回退到上一版 | previous.available=true 且 state ∈ idle / failed 且 envCheck.supported | 点击 → NModal（标题「回退到上一版 — {previous.version}」）：说明（回退后数据保持现状、不降级；提交后约 5 秒内面板自动重启；未能启动时自动换回当前版本）+ **NInput 输入上一版版本号**（≠ previous.version 时禁用）→ updateRollback {version} → 成功：同安装进入遮罩 |

**安装 / 回滚确认框的错误处置**：PANEL_022 → 输入框字段错误（确认框不关闭）；PANEL_018 →「没有已校验通过的版本，请先下载并校验」并关闭确认框；PANEL_025 → 不可回滚提示 + 变更清单，确认框保留供查看；PANEL_021 → 确认框内逐项展示不满足的环境条件；PANEL_023 →「没有可回退的版本」并关闭确认框、刷新 Card；PANEL_024 →「面板程序替换失败，已恢复原状，面板继续以当前版本运行：{reason}」并关闭确认框。

**重启等待遮罩（installing）**：全屏 NSpin +「正在重启面板，稍后将自动恢复」；每 3s 调用 versionGet（探测），恢复后比对 data.version：等于目标版本 → 遮罩消失 + toast「已更新到 {version}」+ **整页刷新**（更新后的前端资源哈希已变，主动重新加载，不依赖 D-P19 探测）；仍是原版本 → 重拉 updateStatus：lastResult.outcome=rolled_back → toast「新版本 {toVersion} 未能启动，已回退到 {fromVersion}」（Card 的「最近一次结果」同步）；outcome=failed → NAlert error「自动回退也未成功，请在服务器终端重新运行安装脚本」；超过 150 秒（守护时限 120 秒 + 余量）仍不可达 → 遮罩文案改为「面板重启耗时较长，请在服务器终端执行 `systemctl status dougong` 检查」+「重试」按钮（继续探测）。

两个开关变更均即时生效；成功 toast「开关已保存，变更已记入审计」（panel_config_changed）；更新检查触发（手动检查与登录后自动检查，v1.16）不落审计（api 3.4 口径）；下载 / 安装 / 回滚经 update* 接口各自落审计（panel_update_downloaded / panel_update_installed / panel_update_rolled_back，自动回滚 panel_update_auto_rolled_back 由守护写入，api 3.4）。

**登录后新版本提醒跳转自动下载（v1.16，api v3.12 D-P38 / 前端契约 v1.1 §11.8）**：

| 项 | 规则 |
|----|------|
| 入口 | 新版本提醒弹窗点「开始更新」（仅 `canDownload=true`）→ 关闭弹窗 → 置瞬态标记 `pendingUpdateAutoDownload=true` → 跳转 `/settings?tab=update`（复用本页「更新与升级」标签） |
| 消费 | Card 8 挂载并取得 `updateStatus` 后调用 `consumeUpdateAutoDownload()` 一次（直接打开设置页时标记为 false，行为与既有完全一致） |
| 判定顺序 | ① `updateStatus.onlineUpdate.enabled !== true`（或 configDetail.onlineUpdate 非 true）→ 不调用 updateDownload，保持「在线更新未开启」展示（兜底）；② 已有进行中任务（`state` ∈ downloading / verifying / installing）或已有已就绪暂存版本（`staged !== null`）→ 不调用 updateDownload，仅展示现有状态（进行中继续既有 2s 轮询；已就绪由管理员按既有「安装并重启」强确认）；③ 否则自动调用 `updateDownload()` 一次（等同点击「下载并校验」，复用既有 2s 轮询 / 进度 / 校验结论 / 错误处理；不新增确认步骤） |
| 错误处理 | 自动调用被同步拒绝（PANEL_016 / PANEL_017 等）→ 复用既有 Card 8 错误处理（提示 + 重拉 updateStatus）；异步失败经 `status.error` 既有呈现（不弹窗、不自动重试）；不新增错误码 |
| 防重复 | 标记消费即清零；刷新 / 再次进入设置页不自动下载；安装仍须在 Card 8 点击「安装并重启」并输入目标版本号强确认（既有 `UpdateConfirmModal`） |

#### Card 10 菜单显示（v1.15 新增，个人偏好，常规组）

**数据源**：`panelStore.menuItems`（`menuList`，当前账号可见菜单树，**不过滤**——含被隐藏的分组 / 子项，供恢复；分组 → 子项两级）+ `panelStore.hiddenMenus`（`menuPrefsGet`，GET `/panel/menu-prefs/get` → `{hidden, explicit}`；`menuPrefsLoaded` / `menuPrefsError` 供加载与失败态）；`panel-settings` 固定项来自同一菜单树。进入 Card 时若 `!menuPrefsLoaded` 或上次失败，调用 `loadMenuPrefs()` 读取（与布局并行加载，通常已就绪）。

| 字段 / 元素 | 组件 | 说明 |
|-------------|------|------|
| 菜单树 | 两级列表（分组 → 子项），每项右侧一个 `NSwitch` | 选项来自 `menuItems`（与侧栏同源、服务端按角色 / 有效权限过滤，含分组与子项 Key）；两级层级用缩进或分组标题呈现；标题显示沿用 `t(title)`（导航按菜单 key 翻译）；开关状态 = `!hiddenMenus.includes(item.key)`（默认全部开启）；**不按隐藏集合过滤列表本身**（被隐藏的项仍在 Card 内可见、可重新开启） |
| 分组开关 | NSwitch（分组行） | 切换只增删**分组自身 key**（不自动改写子项 key）；侧栏按「分组隐藏 → 整组不显示；分组未隐藏但可见子项全部隐藏 → 分组不显示；取消隐藏分组后子项按各自偏好恢复」生效（api D-P35/D-P36） |
| 面板设置（固定项） | NSwitch disabled 且恒为开 + NTooltip | 菜单树中 `key === 'panel-settings'` 的项：固定显示、不可关闭（`disabled`、值为开启）；tooltip「面板设置始终显示，不能隐藏」；绝不进入提交的 `hidden` |
| 显示全部 | NButton（secondary） | 当 `hiddenMenus.length > 0`（含暂不可见的已存项）时可用，`hiddenMenus.length === 0` 时禁用；点击 → `clearHiddenMenus()`（`menuPrefsUpdate({clearAll:true})`）→ 成功 `hiddenMenus=[]`、全部开关恢复开启、侧栏恢复全部菜单、toast「已显示全部菜单」；失败保持原状态并提示「菜单显示没有保存到账号，请稍后重试」 |
| 说明 | 内联文本（单句） | 平实提示：「隐藏只影响侧栏显示，不影响权限和直接访问。」（不写内部术语，不加 emoji / 感叹号；i18n 双语键） |
| 加载态 | NSpin +「正在加载菜单显示设置…」 | `!menuPrefsLoaded` 期间渲染（或开关禁用），完成后渲染列表 |
| 加载失败态 | NAlert error + NButton「重试」 | `menuPrefsError === true` 时在 Card 内展示「菜单显示设置没有加载出来。请检查网络后再试」+「重试」（调 `loadMenuPrefs()`）；侧栏此时按空数组全部显示回落，不阻断设置页其他 Card |
| 保存失败态 | 内联 NAlert error / `message.warning` | 回滚被切换开关到上次成功状态（以 `hiddenMenus` 重算），提示「菜单显示没有保存到账号，请稍后重试」；服务端 `AUTH_012 fields` 可读消息可附后，不显示错误码与内部术语 |

**交互流（确认项 5；每次切换即保存）**：

1. **触发**：用户点击某菜单项（或分组行）开关（`panel-settings` 无可用开关）。
2. **处理（乐观更新 + 单请求）**：立即切换开关显示；计算「当前可见菜单中的隐藏 Key 集合」= `hiddenMenus` ∩ 当前 `menuItems` 全部 Key（分组 + 子项）；按本次切换增删被切换的 Key（开启=从集合移除，关闭=加入集合；**不要**剔除本地 `hiddenMenus` 中不在当前菜单树的已存 Key——只提交当前可见菜单的隐藏项，服务端自动合并保留暂不可见项）；调用 `menuPrefsUpdate({ hidden: visibleHiddenKeys })`（同一时间只允许一个在途保存：请求中禁用本 Card 开关或排队最后一次变更）。
3. **反馈**：成功 → 用响应 `hidden` 覆盖 `panelStore.hiddenMenus`（含服务端保留的暂不可见 Key）→ `menuOptions` 依赖 `hiddenMenus` 立即重算，侧栏即时更新（无需刷新页面）→ 轻提示 toast「已保存」；响应 `hidden` 含当前菜单树中不存在的 Key 时不报错（忽略显示，仅保存在本地集合供后续恢复权限时继续隐藏）。失败（`AUTH_012` / `INTERNAL` / 网络错误）→ 开关回滚到上次成功状态 + 警告提示「菜单显示没有保存到账号，请稍后重试」；不修改服务端偏好。
4. **显示全部**：点击「显示全部」→（无需二次确认，非破坏性、可重新隐藏）→ `clearHiddenMenus()`（`POST {hidden:[], clearAll:true}`）→ 成功 `hiddenMenus=[]` + 全部开关恢复开启 + 侧栏恢复全部菜单 + toast「已显示全部菜单」；失败保持原状态并提示（同上）。
5. **刷新 / 重新登录 / 切换账号**：布局挂载与 `loadMenu()` 并行调用 `loadMenuPrefs()`，侧栏与 Card 读取服务端偏好；退出登录调用 `resetMenuPrefs()`（不串用他人偏好；localStorage 仅可作加载期缓存、不作最终依据）。

**生效与呈现约束**：保存即时生效、无需重启（无「待重启」角标；不 re-fetch configDetail）；两角色（admin / readonly）与自定义角色均可操作本 Card，仅影响本人侧栏（不写审计、不新增权限键；沿外观 / 界面语言个人偏好先例）；隐藏 ≠ 禁用——被隐藏页面直接输入地址或书签仍按权限可访问，当前页面被隐藏时不跳转（顶栏标题仍取未过滤菜单树）；视觉沿用 `var(--dg-*)` 设计令牌与 Naive 组件（不新增硬编码色值），兼容木构 / 靛蓝 / 明亮三主题 × 暗 / 亮模式；键盘可达（NSwitch 原生可聚焦、Tab 顺序与菜单树顺序一致）、焦点可见、移动端纵向堆叠不横向溢出；卡片挂在现有设置页「常规」分组末尾，不改设置页整体布局（保留后续双列卡片布局迁移性）。

### 5.2 关于（about）— 路由 /about

**权限**：admin+readonly 一致（纯展示）。

**三卡布局（v1.9 fix 轮；进入时 versionGet 一次〔v1.14：另拉 updateStatus 一次，仅用于更新状态行〕，「已运行」由前端自 startedAt 起算、30 秒自刷）**：

| 卡 | 元素 | 组件 | 说明 |
|------|------|------|------|
| 版本信息 | 当前版本 | 大字文本（等宽令牌） | data.version |
| 版本信息 | 构建信息 | 只读描述列表 | gitCommit（截短 8 位）/ buildTime（本地时区展示） |
| 运行环境 | 运行环境 | 只读描述列表 | goVersion / os / arch / 已运行（api v3.5 additive：data +goVersion/os/arch/startedAt） |
| 版本信息 | 更新状态（v1.14） | 只读文本 + 链接 | 数据源 updateStatus.lastResult：outcome=rolled_back → orange「上次更新到 {toVersion} 未能启动，已自动回退到 {fromVersion}」；failed → red「上次更新失败：{reason}」；success / null 不显示；下方链接「更新设置」→ /settings（两角色可见；更新流程入口只在设置页 Card 8，关于页不放操作按钮） |
| 项目 | 产品标识 | 静态文案 + 外链 | 「斗拱 Dougong · 嵌入你的服务器，而不是重装它」+ 开源地址与问题反馈（GitHub 新窗）+ GPL-3.0 标识（idea.md §10/D3） |

（v1.9 后续订正，2026-12-10，不升版本：页面列水平居中〔max-width 880 + margin auto〕；卡上方加品牌行〔logo/名称/口号，移出卡片〕；项目卡补「版本历史」「参与贡献」外链与技术栈一行〔Go、Vue 3、Naive UI、SQLite〕，字体子集随新文案重建〔技术献贡四字入集，首屏 302 KB〕）。窄屏单列纵排（auto-fit，min 320px）。除「更新设置」链接外无操作按钮；无「检查更新」入口（该动作在设置页 Card 8 更新卡，避免双入口；v1.6 订正：原误记为 Card 6 面板参数；v1.14 在线更新的下载 / 安装 / 回退入口同样只在设置页）。**v1.16**：关于页不因新版本登录提醒而改变——弹窗为登录后全局弹层（见第 7 节），关于页仍只展示版本与更新状态、无「检查更新」/「开始更新」入口（避免双入口）。

## 第 6 节 详情页

本模块无独立详情路由页（配置即"详情"，由 settings 多 Card 承载；无子表/审批记录/操作日志 Card——配置变更历史由 account-auth 审计日志页承载，不复建）。确认项 6 判定为 N/A。

## 第 7 节 路由定义与框架行为

| 路由 | 页面 | meta |
|------|------|------|
| /settings | settings | `{requiresAuth:true, title:'面板设置'}`（readonly 只读渲染） |
| /about | about | `{requiresAuth:true, title:'关于'}` |

**守卫**：复用 account-auth 全局守卫（initCheck → sessionCurrent → roles）；本模块无新增守卫（全部接口要求会话，api D-P11，未登录由全局守卫拦截）。

**框架级行为（本模块作为宿主基座的职责，确认项 7 覆盖声明）**：

| 行为 | 数据源 | 说明 |
|------|--------|------|
| 侧边菜单渲染 | menuList → NMenu 树；menuPrefsGet → hiddenMenus | 进入框架后调用 `loadMenu()`（D-P07 服务端按角色 / 有效权限过滤下发，前端不硬编码菜单）；panel-core 自身菜单（面板设置/关于）亦经 ModuleMenuRegistry 构建期登记、由同一接口返回。**v1.15**：与 `loadMenu()` 并行 `loadMenuPrefs()`，侧栏在服务端过滤结果上叠加当前账号隐藏集合（`filterMenuByHidden`：节点自身 key 在隐藏集合 → 该节点不显示〔分组则整组〕；分组未隐藏但可见子项全部隐藏 → 分组不显示；保留原顺序；隐藏集合中不在当前菜单树的 Key 忽略）；保存偏好后侧栏即时重算、无需刷新；偏好加载失败按空数组「全部显示」回落、不阻断侧栏；**隐藏 ≠ 禁用**——当前页被隐藏时不跳转、直接 URL 仍按权限可访问（路由守卫与页面加载不变）；`/panel/menu/list` 契约与响应结构不变（D-P35/D-P36；前端契约 v1.0） |
| 侧栏菜单显示偏好（v1.15 新增） | menuPrefsGet / menuPrefsUpdate → panelStore.hiddenMenus | 按账号个人偏好（user_pref 键 `panel.hiddenMenus`）：两角色与自定义角色各自维护自己的侧栏、互不影响；面板设置（`panel-settings`）固定显示不可隐藏；「显示全部」调 `menuPrefsUpdate({clearAll:true})`；退出登录 / 切换账号调用 `resetMenuPrefs()` 并重新加载（localStorage 仅可作加载期缓存、不作最终依据）；不写审计、不新增权限键（api v3.11 D-P35/D-P36） |
| 首访 HTTPS 建议 | configDetail.https.mode + location.protocol | 见 5.1 页面级横幅（FR-07，无独立接口） |
| 安全入口前缀（v1.4 修订） | 服务端注入 `<base>` + 前端相对寻址 | 开启安全入口后，页面、脚本、图标、接口、WebSocket **全部位于 `/{entryPath}/` 之下**：①构建用相对地址（`base: './'`），入口 HTML 引用 `./assets/…`、`./favicon.svg`，按需分包相对入口脚本自身解析；②服务端下发入口 HTML 时注入 `<base href="/{entryPath}/">`（未开启时 `/`），深链接 `/{entryPath}/sites/12` 下的相对地址也解析到入口路径下（api D-P20）；③前端经统一「应用基址」辅助函数（读 `<base>`）给路由历史基址、接口请求、WebSocket 地址、图标、自动重新加载加前缀。未携带前缀的请求由 EntryPathGuard 返回标准 404（api D-P03，不进前端拦截器分流；书签丢失前缀 = 看到 404，属预期安全行为）。修复前实现从未做到本行意图（入口 HTML 与接口全是根路径写法），开启即白屏——取证与验收见 d0-clarification-panel-core-entry-path-2026-11-24.md |
| 顶栏（v1.2） | 路由 meta.title + 菜单树 | 顶栏标题=当前页面标题（D-P18：路由 meta.title 优先、菜单 title 兜底——替换硬编码业务域显示名，内部术语不泄漏用户 UI）；用户名/角色/登出区不变（account-auth 复用）；非菜单页（403/编辑页等）以 meta.title 呈现；v1.11：界面语言切换（两角色可用，调 languageUpdate 立即切换全站文案；页面加载以 languageGet 有效语言为准）；v1.12：外观设置（明暗 + 配色主题，页面加载以 appearanceGet 有效值为准，palette 无记录=indigo 预装默认）；**v1.13：顶栏不再用下拉框——只保留明暗切换（日/月图标按钮，点击在浅色/深色间切换，调 appearanceUpdate {theme}）与语言切换（Language 图标按钮，点击在简体中文/English 间切换，调 languageUpdate）两个图标按钮，均带 tooltip；配色主题只在设置页「外观」卡切换，不在顶栏呈现**；**v1.15：顶栏标题兜底仍取未过滤菜单树（当前页被隐藏时标题仍正确）；界面语言切换不改菜单显示偏好** |
| 全站界面文案双语（v1.11） | languageGet / 前缀 account 语言 | 界面语言支持简体中文（zh-CN，默认）与 English（en-US）两种：①**全部界面文案**（页面、弹窗、提示、校验、空态、按钮、表格/图表标签、页面标题、路由 meta.title）按当前语言呈现，切换立即生效无需刷新；②导航按菜单 key 在前端翻译（菜单接口仍下发中文 title，不随语言变化）；③组件库（Naive UI）内置文案随语言切换；④后端错误信息的 message 与字段校验说明已按账号语言返回（api-account-auth.md v2.7 §3.4），前端直接呈现；前端自己的固定错误映射表（各模块 errors.ts）同步双语；⑤未登录页面（登录、初始化向导）用面板级默认语言（configDetail.lang.value / 登录前可用来源见 D3）；⑥设计文档不翻译；服务端日志、审计 detail 与外部命令原始输出不翻译；**v0.8.0 Gate 2 补记（W-03，不升版本）**：前端字典键=中文原文；同一中文原文在不同语境需要不同英文时（如按钮「关闭」=Close 与开关/模式状态「关闭」=Off），调用 t(中文原文, params, 语境) 取语义词条（字典键写作 中文原文 + 空格 + [语境]，缺项回落基础词条；zh-CN 始终返回中文原文） |
| 页面切换的加载反馈（v1.3） | 路由守卫（beforeEach / afterEach / onError） | 点侧栏菜单项或页面内跳转后：①被点击的菜单项**立即高亮**（不等页面文件下载；目标不是菜单页时保持原高亮）；②切换超过 200ms 仍未完成时，顶栏标题右侧出现小转圈 +「正在加载页面…」；③切换完成或失败即消失。200ms 内完成的切换不出现（不闪烁）。快速连点以最后一次点击为准 |
| 页面文件没下载下来——网络原因（v1.3） | router.onError / vite:preloadError | 界面留在原页面，提示「页面没加载出来。请检查网络后再点一次」；不自动重新加载；下一次点击自动重试，不需要刷新。入口脚本探测请求本身失败、或探测拿到 404 以外的其它状态码（反向代理的 5xx、不支持 HEAD 的 405 等）时同样按网络原因处理 |
| 页面文件没下载下来——面板已升级、旧页面还开着（v1.3） | 同上；判定方式=对当前页面入口脚本的地址发 HEAD 请求（不走缓存），只有服务器明确回答该文件已不存在——标准 404，或 2xx 但内容不是 JavaScript（回退的 HTML）——才算面板已升级（api D-P19） | 自动重新加载并打开刚才点的页面，同一目标 30 秒内至多自动一次（防循环）；重新加载后提示「面板已更新，页面已重新打开」；自动重新加载后仍失败、或 30 秒内已自动重新加载过 → 弹出提示框「面板已更新，请刷新页面。」，按钮「刷新页面」（重新加载当前地址）/「取消」 |
| 适用范围（v1.3，2026-11-24 验收时补记） | — | 「面板已升级、旧页面还开着」的自动处理只对**含有本规则的版本**加载出来的页面生效。从不含本规则的旧版本升级上来时，升级前已打开的页面跑的仍是旧代码，需手动刷新一次；此后再升级才由面板自动处理（真实升级实测见 Gate 2 报告） |
| 页面内的按需模块没下载下来（v1.3，如在线编辑器） | vite:preloadError | 与上面两条同规则；这种情况自动重新加载的是当前页面地址。路由跳转引起的加载失败由 router.onError 处理，同一次失败不重复提示 |
| 其它导航错误（v1.3） | router.onError | 提示「页面打开出错。请刷新后重试」；不自动重新加载 |
| 弹窗、抽屉正在关闭时点侧栏（v1.3） | 侧栏框架层（MainLayout，document 捕获阶段） | 弹窗/抽屉关闭后的离场动画约 0.2~0.25 秒，期间全屏层仍盖在侧栏上（主线程忙时更久）。离场期间落在侧栏菜单项上的点击转发给该菜单项——关掉弹窗后立刻点侧栏能点动；落在页面其它位置的点击照旧被拦住（避免连点误触弹窗下面的按钮）；「点遮罩关闭」只关闭一次，不会被转发 |
| 访问频次超限提示（v1.5） | 统一拦截器（http.ts）对包络 code=RATE_LIMITED 的分流（api D-P24） | 面板接口按来源地址限流（全部接口较宽上限、登录等认证入口更严上限）。超限响应为 HTTP 429 + 包络 `{code:"RATE_LIMITED", data:{retryAfterSeconds, scope}}`：拦截器照常按包络 code 解析（不走 404 分支），全局提示「请求过于频繁，请 {retryAfterSeconds} 秒后再试」；**不自动重试**，等待时间内由用户再次操作；scope=auth（认证入口超限）由登录页作页面级倒计时处理（PageSpec account-auth 第 5.2 节），拦截器不重复提示。阈值与可信代理在设置页 Card 9 只读展示 |
| 在线更新重启等待（v1.14） | updateStatus.installing 态 + versionGet 探测 | 安装 / 回退提交成功后全屏遮罩「正在重启面板」，每 3s 探测 /panel/system/version；恢复后版本变化 → 整页刷新（主动重新加载，不依赖上一行 D-P19 探测）；版本未变 → 读 lastResult 呈现已回退 / 回退失败；150 秒不可达 → 提示到服务器终端检查并保留「重试」；细节见 5.1 Card 8（api D-P32）。守护由服务器上的独立进程执行，前端不参与回滚判定 |
| 登录后新版本提醒（v1.16） | updateCheckRun（silent:true）+ loginUpdateNotice + updateStatus | **仅管理员**：登录成功回调（`authStore.applySession`，含密码 / TOTP / passkey / 恢复码 / 初始化完成）置一次性内存标记 `loginUpdatePending`；`MainLayout` onMounted 消费标记，仅 `isAdmin`（role==='admin'）时调用 `updateCheckRun({ silent: true })` 一次；**每次登录成功一次**（同一登录会话内刷新 / 切页不重复——`probeCurrent` 不置标记；退出后重新登录再触发）；不写 `localStorage` / `sessionStorage` / `user_pref`；`update_check=0` 时后端返回 PANEL_004（零版本源外呼），前端静默结束不检查不弹窗；PANEL_005 / 网络 / INTERNAL 等失败静默（不弹错、不弹窗、不重试）；无新版本（`updateAvailable=false`）不弹窗。**弹窗**（`NewVersionDialog` 挂 MainLayout 根级，单实例）：标题「发现新版本」+ `latestVersion`；当前版本 → 新版本；可滚动发布说明（`white-space: pre-wrap` 纯文本渲染，禁止 `v-html` / 不解析 Markdown；`releaseNotesTruncated=true` 标注「内容过长，已截断」；`releaseNotes=null` 显示「本次发布未提供更新说明」）；`releaseUrl` 非空且 https 时渲染「在 GitHub 查看」外链（`target="_blank" rel="noopener noreferrer"`，不关闭弹窗）；「开始更新」仅 `canDownload=true` 可用（关闭弹窗 → `requestUpdateAutoDownload()` → 跳转设置页「更新与升级」；Card 8 自动下载规则见 5.1）；`canDownload=false` 时「开始更新」禁用 + 提示「需先在设置页开启在线更新」+ 提供「前往设置页」入口（仅跳转不自动下载）；「稍后」/ ESC / 遮罩点击等价，仅关闭本次（不持久化、不做「跳过此版本」）；`role="dialog" aria-modal="true"`、焦点移入 / 循环 / 还原、三主题 × 暗 / 亮沿用设计令牌、移动端窄屏可用、中英双语；只读与自定义角色不触发、不弹窗（负空间见 readonly） |
| 新版本提醒跳转设置页（v1.16） | 路由 `/settings?tab=update` + `pendingUpdateAutoDownload` | 「开始更新」→ 关闭弹窗 → 置自动下载标记 `pendingUpdateAutoDownload=true` → `router.push({ path: '/settings', query: { tab: 'update' } })` → 设置页 `tabFromQuery` 激活「更新与升级」标签；Card 8 按 5.1「登录后新版本提醒跳转自动下载」表消费一次；「前往设置页」入口（`canDownload=false`）仅跳转 /settings?tab=update、不置自动下载标记 |

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api-panel-core.md 接口一一对应（S7） | ✅ 23/23 接口全映射，无虚构（v1.15：+menuPrefsGet ↔ GET /panel/menu-prefs/get、+menuPrefsUpdate ↔ POST /panel/menu-prefs/update；**v1.16：仍 23/23（无新增 Action；updateCheckRun 兼供手动与登录后自动检查、updateDownload 兼供弹窗跳转自动发起，均对齐 api v3.12 既有接口与响应字段 releaseNotes / releaseNotesTruncated / releaseUrl）**；v1.14：+updateStatus / updateDownload / updateInstall / updateRollback；v1.12 止 17〔v1.1：+certStatus/certRequest/certRetryRenewal；v1.5：+sessionUpdate；v1.8：+certDeployToPanel/certDetach；v1.11：+languageGet/languageUpdate；v1.12：+appearanceGet/appearanceUpdate〕；域名绑定/解绑并入 configUpdate、在线更新开关并入 configUpdate.onlineUpdate 均无独立接口） |
| 2 | 字典 Key ↔ 04-business-enum.md 定稿枚举一一对应（S8） | ✅ 8/8（https_mode/listen_scope/panel_cert_source/cert_status/config_effect_mode/panel_update_state〔v1.14〕/panel_lang/panel_palette〔v1.15 补列引用，来源 04-business-enum.md〕）+ panel_role 复用；https_mode 与 panel_cert_source 取值随池扩展 acme；lang/布尔项/lastResult.outcome 非枚举已注明；**v1.15：零新增枚举 / 零扩值——`hidden` 列表元素为菜单注册表 Key（运行期字符串集合，非枚举池条目，无字典 Key）** |
| 3 | 所有 POST Action 均携带 X-CSRF-Token（拦截器统一注入） | ✅ |
| 4 | key_pem/私钥材料不回显不持久化（api I-P06）；检查结果过程数据不落本地存储 | ✅ 5.1 Card 4/5 |
| 5 | ADR-018 边界：readonly 禁用渲染 + 后端 AUTH_008/PANEL_* 双保险 | ✅（负空间明细见 readonly 文档第 2 节） |
| 6 | PANEL_001~025 + AUTH_008/012 + CERT_001（复用）+ 跨模块公共码 RATE_LIMITED 错误文案与 api 3.4 一一对应 | ✅ 第 1 节错误处理行（v1.5：+PANEL_013/014、+RATE_LIMITED；v1.8：+PANEL_015 按域名不符 / 证书不可用区分文案、CERT_001→「证书不存在，请刷新后重试」；v1.14：+PANEL_016~025，其中 PANEL_019/020 经 update/status.error 异步呈现；**v1.15：菜单显示偏好 AUTH_012 fields〔field=hidden/clearAll/body〕/INTERNAL 的 Card 回滚与「菜单显示没有保存到账号，请稍后重试」提示、GET 失败按全部显示回落**；**v1.16：登录后自动检查静默（PANEL_004 / PANEL_005 / 网络 / INTERNAL 不弹错不重试），手动检查既有提示不变；弹窗跳转后 PANEL_016/017 等复用既有处置**） |
| 7 | 字典数据源偏差（无 dict/batch，前端常量）已声明 | ✅ 第 3 节 |
| 8 | 无 📎 Scm* 组件（**Gate 1 订正 W-08⑤**：go-vue3 栈规范未定义 Scm* 组件体系，Naive UI 等价映射——原「无 vue3-engine 栈 profile」为既有旧口径，头部「组件体系」已于 2026-11-30 订正为 go-vue3 现状，本检查行随改） | ✅ |
| 9 | 无列表页/查询区/表格列的诚实性声明（单例配置无台账） | ✅ 第 4 节 |
| 10 | 时间展示本地时区、提交 ISO UTC（公共约定） | ✅ 5.2 构建信息 |
| 11 | 生效语义呈现完整：即时生效 toast / 需重启横幅+角标（监听项、会话时长）/ 只读展示无按钮（Card 9 访问频次，配置文件项；v1.5 订正原「只读透传无按钮」所指的会话参数 Card 已改为可编辑）；**v1.15：菜单显示偏好保存即时生效（切换即保存，无「待重启」角标；Card 10）** | ✅ 5.1 各 Card |
| 12 | R-09 纪律：外呼仅经「开关开启 + 显式点击或管理员登录后自动检查一次」双门控，无后台定时 / 周期检查、无自动轮询 / 预取外呼 | ✅ 5.1 Card 8、第 7 节登录后新版本提醒；面板证书 ACME 为用户显式点击申请 / 重试（R-09 例外语义，api D-P13），同样无自动触发；v1.14：下载外呼仅在「允许面板内在线更新」开启且管理员点击「下载并校验」时发生，无自动更新；**v1.16：更新检查外呼在 update_check=1 时＝管理员登录后自动检查一次（每次登录一次、失败静默不重试、无后台定时）+ 手动检查；除既有 GitHub Releases 发布源读取与既有下载 / 安装 / 回滚外仍无其它外呼；updateStatus 轮询只读本机状态、不外呼** |
| 13 | ADR-028 风险对策：域名绑定强确认 NModal + 解绑 NPopconfirm；绑定后 HostGuard 404 行为已向用户明示 | ✅ 5.1 Card 3 |
| 14 | ACME 同步等待（≤120s）交互：loading 态 + 防重复点击 + 明示时长；失败原因如实展示不自动重试 | ✅ 5.1 Card 5 |
| 15 | 页面切换加载反馈与失败恢复的用户可见文案（v1.3，第 7 节）过栈文案规约：无 emoji、无感叹号，说清结果与下一步 | ✅ 「正在加载页面…」+ 4 条提示语 + 1 个提示框逐条核对 |
| 16 | 会话时长设置完整链路（v1.5）：触发（Card 7「保存」）→ 弹窗（NPopconfirm 仅说明与确认，确认前零请求）→ Action（sessionUpdate）→ 接口（POST /panel/config/update-session）；需重启生效如实标注（页面级横幅 + Card 内待生效值 + 角标「需重启」+ 成功 toast 四处一致）；环境变量锁定态禁用并说明；前端预检与服务端 AUTH_012/PANEL_013/PANEL_014 文案齐备 | ✅ 5.1 Card 7 |
| 17 | 访问频次只读展示如实（v1.5）：Card 9 无任何写入口（配置文件项）；展示生效阈值、可信代理、本次来源地址并提示反向代理/CDN 部署的核对方法；不虚构可修改能力；v1.7：可信代理默认值（本机回环地址）如实展示、环境变量覆盖态可见、不内置 CDN 地址段如实说明 | ✅ 5.1 Card 9 |
| 18 | 访问频次超限的全局提示（v1.5）：拦截器按包络 code 分流（HTTP 429 不误入 404 分支）、不自动重试、scope=auth 交登录页页面级处理不重复提示 | ✅ 第 7 节 |
| 19 | 入口路径变更后的依赖方同步只作一句话说明（v1.5），不新增 Action、不呈现失败细节（后端尽力送达，依赖方自行补齐） | ✅ 5.1 Card 2 |
| 20 | 面板证书生命周期呈现完整（v1.8）：域名不符警示（Card 4/5 两处 + readonly 可见）、「为当前域名申请」不符时可用（替换式，PANEL_011 不出现于不符场景）、「安装已有证书 / 解除面板证书」入口齐备、HTTPS 待重启三处呈现（页面级横幅 + Card 4 顶部警示 + 「监听待重启」角标）与 bootMode 展示、续期 hint 注明不符证书不自动续期 | ✅ 5.1 Card 4/5、页面级横幅表 |
| 21 | 界面语言（v1.11；v1.13 合并）：账号偏好（设置页「常规」唯一界面语言卡 + 顶栏语言图标按钮，两角色可用；languageUpdate 立即生效）；面板级默认由配置文件/初始化设定（v1.13 合并后页面不再有面板参数 Card，接口保留）；全站界面文案双语与菜单 key 翻译、组件库内置文案随语言切换；后端错误信息按账号语言返回（前端直接呈现）；未登录页用面板默认语言；切换无刷新、保存失败保持原语言并提示 | ✅ 5.1 常规组界面语言卡（v1.13 合并）、第 7 节顶栏与全站双语行 |
| 22 | 外观与三套配色主题（v1.12；v1.13 微调）：设置页「外观」卡提供明暗模式（跟随系统/浅色/深色）与配色主题（木构 · 暖调 / 靛蓝 · 冷调〔默认/预装〕/ 明亮 · 青绿）两个独立选择（v1.13：顶栏只保留明暗图标切换与语言图标切换，配色主题只在设置页外观卡切换），两角色可改自己的、立即生效、保存失败提示并保持本地效果；默认主题 indigo；切换入口 ↔ appearanceGet（GET /panel/appearance/get）与 appearanceUpdate（POST /panel/appearance/update `{theme?, palette?}`）；6 套令牌（3 主题 × 暗/亮）逐值等于 visual-theme-reskin-2026-12-19.md v2.2 | ✅ 5.1 常规组外观卡、第 7 节顶栏行；数据源 api-panel-core.md v3.7 D-P28 |
| 23（v1.14） | 在线更新完整链路「检查更新（canDownload）→ 下载并校验（异步轮询 → ready / failed）→ 安装确认框（输入目标版本号）→ 遮罩等待重启 → 版本比对 → 整页刷新 / 已回退提示」；强确认不提供「不再询问」；两开关相互独立；PANEL_016~025 处置齐备（PANEL_019/020 经状态异步呈现） | ✅ 5.1 Card 8 / 第 7 节（api D-P29~D-P34） |
| 24（v1.14） | 校验结论与最近一次结果如实呈现：五项校验逐项可见、不可回退的数据库变更（PANEL_025）列出清单并引导安装脚本、自动回退与回退失败分别呈现（不把回退说成成功） | ✅ 5.1 Card 8 在线更新区 |
| 25（v1.14） | readonly 视角：更新状态全可看（环境检查、已下载版本、上一版、最近一次结果），无开关、无下载 / 安装 / 回退入口；关于页更新状态行两角色同见（ADR-018） | ✅ readonly 文档 |
| 26（v1.14） | 用户可见文案（ER-04 与 v1.13 去说明性文案口径）：在线更新区只保留功能性警示（重启会短暂中断、未能启动会自动回退、回退失败到终端处理），无说明性 / 夸赞文案、无感叹号堆叠、无内部术语（暂存 / 守护 / 原子替换 / 二进制 / 暂存目录） | ✅ 5.1 Card 8 / 5.2 |
| 27（v1.15） | 侧栏菜单显示偏好完整链路：加载（menuPrefsGet）→ Card 10 切换 /「显示全部」（menuPrefsUpdate）→ 响应 `hidden` 覆盖本地集合 → 侧栏即时重算；失败回滚与提示「菜单显示没有保存到账号，请稍后重试」；`panel-settings` 固定开启不可隐藏；「显示全部」调 `clearAll:true`；隐藏 ≠ 禁用（直接 URL 可访问、当前页不跳转）；顶栏标题 / 面包屑仍取未过滤菜单树；`/panel/menu/list` 契约零变化 | ✅ 5.1 Card 10、第 7 节侧边菜单渲染行（api v3.11 D-P35/D-P36；前端契约 v1.0） |
| 28（v1.15） | 菜单显示偏好按账号：两角色与自定义角色各自维护本人隐藏列表（接口仅读写当前会话账号，无他人账号参数）；切换账号 / 退出登录调用 resetMenuPrefs 并重新加载；localStorage 仅作加载期缓存、不作最终依据；不写审计、不新增权限键；零新增枚举 / 零字典 Key | ✅ 5.1 Card 10、第 7 节侧栏菜单显示偏好行（api v3.11 D-P35；prd v1.14 FR-25） |
| 29（v1.15） | 分组与子项隐藏规则：分组自身隐藏 → 整组不显示（子项偏好保留）；分组未隐藏但可见子项全部隐藏 → 分组不显示；取消隐藏分组后子项按各自偏好恢复；被隐藏项仍在 Card 10 菜单树中可见可恢复；隐藏集合中不在当前菜单树的 Key 忽略不报错 | ✅ 5.1 Card 10、第 7 节侧边菜单渲染行（api v3.11 D-P35/D-P36） |
| 30（v1.15） | 菜单显示 Card 挂现有设置页「常规」分组末尾（不改整体布局，保留双列卡片迁移性）；每次切换即保存（无保存按钮，沿外观 / 界面语言先例）；加载态 / 失败重试 / 保存失败回滚齐备；视觉沿用 `var(--dg-*)` / Naive 组件、三主题 × 暗 / 亮、键盘可达、移动端不横向溢出；说明仅一句平实提示；自定义角色共用本页定义（按有效权限渲染） | ✅ 5.1 Card 10、第 7 节 |
| 31（v1.16） | 登录后新版本提醒完整链路：仅管理员（isAdmin + 后端 update-check admin-only 双保险）；登录成功回调置内存标记 → MainLayout 消费 → `updateCheckRun({silent:true})` 一次；每次登录一次（刷新 / 切页不重复、退出重登再触发、零持久化存储）；失败静默不弹错不重试；无新版本不弹窗；弹窗展示新版本号 / 当前 → 新版本 / 可滚动发布说明（纯文本安全渲染、截断提示、空态兜底）/ 「在 GitHub 查看」https 外链（新窗口 rel="noopener noreferrer"、不关闭弹窗）；「开始更新」仅 canDownload=true 可用（关闭弹窗 → 跳 `/settings?tab=update` → Card 8 自动发起一次 updateDownload；已有任务 / 就绪暂存 / 开关关闭不重复发起）；canDownload=false 禁用 + 提示 + 「前往设置页」入口（不自动下载）；「稍后」/ ESC / 遮罩仅关闭本次；无新 Action / 错误码 / 枚举 / 迁移 | ✅ 5.1 Card 8、5.2、第 7 节登录后新版本提醒与跳转行（api v3.12 D-P37/D-P38；prd v1.15 FR-26 / FR-16 修订 / FR-23 修订；前端契约 v1.1 §11） |
| 32（v1.16） | 弹窗可访问性与主题 / 文案：role="dialog" aria-modal + 焦点移入 / 循环 / 还原、ESC 关闭、发布说明区键盘可滚动；三主题（木构 / 靛蓝 / 明亮）× 暗 / 亮沿用设计令牌（不新增硬编码色值）、移动端窄屏不横向溢出；中英双语 i18n 成对；用户可见文案人话（无内部术语、无 emoji / 感叹号堆叠）；设置页更新检查开关开启确认文案已更新为如实描述；关于页入口不变（无双入口）；帮助 / README 相关表述按清单同步 | ✅ 5.1 Card 8、5.2、第 7 节；前端契约 v1.1 §11.7 / §11.9 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.16 | 2027-01-02 | interface_added（字段复用）/ rule_added / copy_revision | v1.16 新版本登录后弹窗提醒增量 D4（数据源 api-panel-core.md v3.12 D-P37/D-P38、prd-panel-core.md v1.15 FR-26 / FR-16 修订 / FR-23 修订、D1 BA v1.10 / AA·FL v1.11，输入 d0-clarification-online-update-popup-2027-01-02.md）：①Action 仍 23 个不变（S7 23/23；updateCheckRun 扩展说明：手动 + 登录后自动检查共用、响应 +releaseNotes / +releaseNotesTruncated / +releaseUrl；updateDownload 扩展说明：弹窗「开始更新」跳转后自动发起一次）；②新增「登录后新版本提醒」全局框架行为（仅管理员；登录成功回调置一次性内存标记 → MainLayout 消费 → `updateCheckRun({silent:true})` 一次；每次登录一次、刷新不重复、退出重登再触发、失败静默、零持久化；NewVersionDialog 弹窗内容 / 安全渲染 / 截断与空态兜底 / GitHub 外链 / 开始更新 / 稍后 / canDownload=false 禁用提示 + 前往设置页）；③第 7 节 +2 框架行为行（登录后新版本提醒 / 新版本提醒跳转设置页）；④5.1 Card 8 更新检查开关开启确认文案更新为「开启后管理员登录时会自动检查一次，也可手动检查」+ 新增「登录后新版本提醒跳转自动下载（v1.16）」表（一次性消费 / 判定顺序 / 错误处理 / 防重复）；⑤5.2 关于页注记（弹窗为全局弹层，关于页入口不变）；⑥第 1 节状态管理 / 错误处理 / 组件体系、第 2 节 S7 注记、第 3 节非枚举说明同步；⑦第 8 节检查 1 / 6 / 12 同步、+检查 31~32；⑧新增待复核小节（7 项交互确认无人值守默认 + D4 剩余默认）；涉及节：1/2/3/5.1/5.2/7/8/9；readonly v1.14 同步；前端契约 panel-core-frontend-contract.md v1.1；**用户 2027-01-02 已确认采纳全部设计默认（7 项交互确认默认与 D4 剩余默认按现状采纳，原默认内容不变）** |
| v1.15 | 2026-12-28 | interface_added / rule_added | v0.8.2 侧栏菜单显示偏好增量 D4（数据源 api-panel-core.md v3.11 D-P35/D-P36、prd-panel-core.md v1.14 FR-25 / FR-09 扩展、D1 FL v1.10，输入 d0-clarification-menu-visibility-2026-12-28.md）：①**Action 21→23**（+menuPrefsGet ↔ GET /panel/menu-prefs/get、+menuPrefsUpdate ↔ POST /panel/menu-prefs/update，S7 23/23）；②**设置页「常规」组 +Card 10 菜单显示**（当前账号可见菜单树逐项开关〔含隐藏项可恢复〕、面板设置固定开启不可隐藏、分组开关只切分组自身 Key、显示全部调 clearAll、每次切换即保存 + toast「已保存」、失败回滚并提示「菜单显示没有保存到账号，请稍后重试」、加载态 / 失败重试、一句平实说明；两角色与自定义角色可改自己的；不写审计、不新增权限键）；③第 7 节「侧边菜单渲染」行扩展为并行加载偏好并在服务端角色过滤结果上叠加隐藏集合（隐藏 ≠ 禁用、当前页不跳转、顶栏标题取未过滤菜单树、保存后即时重算），+「侧栏菜单显示偏好（v1.15）」框架行为行；④第 1 节状态管理 / 错误处理（+AUTH_012 fields〔field=hidden/clearAll〕/INTERNAL 与 GET 失败回落）、第 3 节非枚举说明；⑤第 8 节检查 1 / 2 / 6 / 11 同步、+检查 27~30；⑥新增「待复核」小节（7 项交互确认无人值守默认 + D4 剩余默认，零阻塞项）；涉及节：1/2/3/5.1/7/8/9；readonly v1.13 同步；前端契约 panel-core-frontend-contract.md v1.0 |
| v1.14（Gate 1 订正，不升版本） | 2026-12-21 | rule_changed | Gate 1 订正落实（05-reports/gate1-v081-B1-2026-12-20.md，用户裁定 2026-12-21）：**W-08⑤**——第 8 节检查 8「无 vue3-engine 栈 profile」为既有旧口径，订正为「go-vue3 栈规范未定义 Scm* 组件体系」（与头部组件体系 2026-11-30 订正一致）；**联动登记（本文档界面零变化）**——api-panel-core.md v3.8 Gate 1 订正 W-07：Sigstore 签名包校验由「标准库 crypto 自行验证」改为编译期依赖 sigstore-go 做离线校验（信任根快照随仓库内嵌、构建期打入二进制，不联网 TUF、不依赖 cosign 二进制）——Card 8 五项校验呈现与文案不变；ADR-037 设计默认（两个独立开关 / 守护时限 120 秒 / 无跳过校验选项 / 回滚安全门槛 / 发布源地址页面不可改）经用户 2026-12-21 确认。零 Action / 零字典 / 零交互变更（涉及节：8/9） |
| v1.14 | 2026-12-20 | interface_added / rule_added | v0.8.1 B1 增量——面板内在线更新（d0-clarification-v081-2026-12-20.md §1.1 第 5 项 / §3，数据源 api-panel-core.md v3.8 D-P29~D-P34 / I-P11，ADR-037 设计默认待复核）：①Action 17→21（+updateStatus ↔ GET /panel/update/status、+updateDownload ↔ POST /panel/update/download、+updateInstall ↔ POST /panel/update/install、+updateRollback ↔ POST /panel/update/rollback；S7 21/21）；②Card 8 由「更新检查」扩展为「更新」卡——+「允许面板内在线更新」开关（configUpdate.onlineUpdate）、检查结果 +canDownload 驱动的「下载并校验」、+在线更新区（环境检查 / 当前版本与上一版 / 更新来源 / 任务状态与进度 / 已下载的版本 / 最近一次结果）、+三按钮交互流（下载异步 2s 轮询；安装与回退须在确认框输入版本号）、+重启等待遮罩（versionGet 探测、整页刷新、150 秒超时提示）；③5.2 关于页 +更新状态行（只读，链接到设置页）；④字典 +panel_update_state、颜色 +5 行、局部常量 lastResult.outcome；⑤第 1 节业务类型 / 页面类型 / UI 框架 / 状态管理 / 错误处理（+PANEL_016~025）同步；⑥第 7 节 +「在线更新重启等待」框架行为行；⑦第 8 节检查 1 / 2 / 6 / 12 计数与口径同步、+检查 23~26；涉及节：1/2/3/5.1/5.2/7/8/9；readonly v1.12 同步 |
| v1.0 | 2026-11-12 | initial | 首次生成：2 页面（settings 6 Card + about）、7 Action、4 字典 Key、0 列表页/2 表单页/0 详情路由；框架级职责（菜单渲染/HTTPS 提示/入口前缀透明）并入第 7 节 **代码对齐订正（不升版本，2026-12-01）**：PANEL_008 呈现文案括注改为「无法完成 HTTP-01 验证」（随前端 c9312a3 文案净化）；流程与字段零变化|
| v1.1 | 2026-11-16 | interface_added / field_added / enum_value_added | 增量 D4（ADR-028/029，数据源 api-panel-core.md v2.0）：**新增 Action 3 个**（certStatus/certRequest/certRetryRenewal，7→10）；settings 新增 Card 3 域名绑定（绑定强确认 NModal/解绑 NPopconfirm，经 configUpdate.bindDomain）与 Card 5 面板证书（申请/状态/手动重试，同步等待 ≤120s loading 态），原 Card 3~6 顺延为 4/6/7/8（6→8）；HTTPS Card 模式下拉扩四态（+acme，to acme 前置引导至面板证书 Card）；字典 +cert_status 引用（4 值子集）、https_mode/panel_cert_source 取值扩 acme；错误处理 +PANEL_007~011 文案；第 8 节自查 12→14 项（ADR-028 风险对策、ACME 同步等待交互）；S7 机械 diff 10/10 通过（见本次自检记录） |
| v1.2 | 2026-11-16 | copy_revision / structural | 增量 D4（v0.1.2 用户反馈第 5/7 项，数据源 api-panel-core.md v2.2 D-P18）：**设置页四分组重排**（常规/网络与访问/安全与证书/关于——8 Card 语义编号不变、呈现顺序与分组标题落地，Card 6 语言回归常规首卡）；**顶栏标题=当前页面标题**（路由 meta.title 优先、菜单 title 兜底，替换硬编码业务域显示名——框架级职责本节登记）；路由 meta +title 两项；Action/字典/契约零变化（菜单 IA 变更见 api v2.2 与 PageSpec account-auth v1.3） |
| v1.3 | 2026-11-24 | rule_added | 增量 D4（缺陷反馈「左侧侧栏有时点不动」，数据源 api-panel-core.md v2.3 D-P19，取证见 00-architecture/d0-clarification-panel-core-sidebar-nav-2026-11-24.md 第 7 节）：第 7 节框架级行为 +6 行——页面切换的加载反馈（菜单项立即高亮 + 超过 200ms 顶栏显示「正在加载页面…」）、页面文件没下载下来的四种处理（网络原因提示 / 面板升级后自动重新加载一次、兜底提示框 / 页面内按需模块 / 其它导航错误只提示）、弹窗抽屉正在关闭时把落在侧栏上的点击转发给菜单项；第 8 节自查 14→15 项；Action/字典/路由表/页面结构零变化（无新页面、无新接口） |
| v1.4 | 2026-11-24 | rule_changed / copy_revision | 增量 D4（缺陷「安全入口开启后面板在浏览器里打不开」，数据源 api-panel-core.md v2.4 D-P20，取证与验收见 00-architecture/d0-clarification-panel-core-entry-path-2026-11-24.md 第 8 节，用户拍板方案 A「完整前缀」）：**第 7 节「安全入口前缀」行修订**——由「前端不感知前缀（透明）」改为实际机制「服务端注入 `<base>` + 前端相对寻址」（构建 `base: './'` + 入口 HTML 注入 `<base href="/{entryPath}/">` + 统一应用基址辅助函数供路由/请求/WebSocket/图标/自动重新加载加前缀；修复前实现从未做到、开启即白屏）；**Card 2 安全入口交互流修订**——开启/重新生成/关闭成功后整页跳转到新地址下的设置页（不在旧基址页面上重读配置），跳转前会话存储记一笔（60s 时效）供新页面补提示与路径展示（prd N2 遗忘风险对策不丢）；Action/字典/路由表/页面结构零变化（无新页面、无新接口） |
| v1.5 | 2026-11-30 | interface_added / structural / copy_revision | 增量 D4（v0.7 迭代，数据源 api-panel-core.md v3.0 D-P21/D-P23/D-P24/D-P25，输入 prd v1.8、FL v1.4、d0-clarification-v0.7-iteration-2026-11-30.md A3/B6/E1）：**+1 Action（sessionUpdate ↔ POST /panel/config/update-session，S7 10→11）**；**Card 7「会话参数」改为「会话时长」可编辑**（B6：数值 + 单位〔分钟/小时/天〕编辑、人类可读单位展示、前端预检、NPopconfirm 确认链路、需重启生效四处标注、环境变量锁定态禁用；原「只读透传 + 维护方式说明」表述移除——不再出现「account-auth」「D-P08」等内部术语）；**+Card 9 访问频次只读展示**（E1：阈值/可信代理/本次来源地址 + 反向代理与 CDN 核对提示，无写入口）；设置页 Card 8→9（四分组重排不变，「网络与访问」组末尾 +Card 9）；页面级横幅 +「会话时长已修改，重启服务后生效」；Card 2 安全入口三个动作成功提示追加依赖方自动同步一句（A3）；第 7 节 +「访问频次超限提示」框架行为行（拦截器对 RATE_LIMITED 的全局提示，HTTP 429 不误入 404 分支，不自动重试）；第 1 节错误处理 +PANEL_013/PANEL_014/RATE_LIMITED；第 3 节 config_effect_mode 用途注（session 组）；第 8 节自查 15→19 项（第 11 项「只读透传」表述订正为「只读展示无按钮」）；readonly v1.5 同步（+sessionUpdate 负空间、Card 7/9 只读差异） |
| v1.6 | 2026-11-30 | copy_revision / rule_changed | 订正与登记（数据源 api-panel-core.md v3.1）：**5.2 关于页**「检查更新」入口所在卡片编号订正为 Card 8 更新检查（原误记 Card 6 面板参数；Card 8 既有「检查更新」按钮定义不变，无双入口）；**5.1 Card 5 申请证书 / 手动重试续期** PANEL_008 呈现补充——api v3.1 D-P15 起 HTTP-01 验证入口只注入已被 nginx 加载的配置文件，无已加载候选时新增失败原因「未找到已被 nginx 加载的 80 端口站点配置，请检查 nginx 主配置的 include 设置」，前端在固定文案后追加展示后端原因、不自动改 include；第 1 节错误处理同步；Action/字典/路由/负空间零变化（S7 11↔11）；readonly v1.6 同步数据源指针；依据指针同步 FL v1.5 |
| v1.7 | 2026-11-30 | field_added / copy_revision | 用户裁决落实（数据源 api-panel-core.md v3.2 D-P25）：**Card 9 访问频次**——可信代理默认值改为本机回环地址（127.0.0.1、::1，展示为「本机回环地址（默认）」），其余为手工登记的代理/CDN 地址段；+trustedProxiesFromEnv 呈现（true 时 NTag「由启动环境变量指定」+ tooltip 说明改配置文件不生效）；「本次识别的来源地址」提示补充「同机反向代理默认已可信，CDN 或其他代理需手工登记、面板不内置」；「修改方式说明」改为上限在访问频次（ratelimit）节、可信代理在配置文件顶层 trusted_proxies（环境变量 DOUGONG_TRUSTED_PROXIES 逗号分隔亦可）；第 8 节自查第 17 项同步；Action/字典/路由/负空间零变化（S7 11↔11）；readonly v1.7 同步；2026-11-30 订正（不升版）：头部「组件体系」由「无激活栈 profile」改为 go-vue3 现状口径（沿 PageSpec docker-mgmt 写法）；2026-12-01 Gate 1 订正（不升版本）：W-08 Card 7 修改方式说明补「调小时长会让已超出新时长的登录失效，调大不影响已登录的会话」（文案契约 api-account-auth.md v2.3 §4.7、规则 api-panel-core.md v3.3 D-P23）；W-03 确认方式行 FL 指针 v1.6、数据源指针随 api v3.3 |
| v1.10 | 2026-12-16 | interface_added | v0.8 外观（d0-clarification-v080-2026-12-16.md 第 1 节）：顶栏和设置页「常规」增加外观选择，取值跟随系统 / 浅色 / 深色。默认跟随系统。两角色都能改自己的。Action appearanceGet / appearanceUpdate 对应 GET /panel/appearance、POST /panel/appearance/update。文件编辑与站点配置编辑器跟随同一结果。令牌表不改。 |
| v1.11 | 2026-12-19 | interface_added / copy_revision | v0.8.0 重发增量——界面语言按账号偏好（d0-clarification-v080-r2-2026-12-19.md §1，数据源 api-panel-core.md v3.7 D-P27）：**Action 13→15（+languageGet ↔ GET /panel/language/get、+languageUpdate ↔ POST /panel/language/update，S7 17/17 含 v1.10 外观两动作补登）**；设置页「常规」组加「界面语言」个人偏好卡（与外观并列；两角色可用；切换即保存账号偏好并立即切换全站文案）；Card 6 面板参数语言项改为面板级默认语言（zh-CN / en-US 两项，admin 可改）；第 7 节顶栏行补界面语言选择（与外观并排）+ 新增「全站界面文案双语」行（全部界面文案/菜单 key 翻译/组件库内置文案/后端错误信息/未登录页用面板默认/不翻范围）；第 8 节自查 +21；数据源指针 v3.4→v3.7；只读视图同步见 readonly v1.9 |
| v1.12 | 2026-12-19 | interface_added / copy_revision | 三主题外观 + 外观接口补登/路径统一（d0-clarification-v080-r2-2026-12-19.md §3 用户补充：A/B/C 三套主题全部开放切换、预装 B；W-01/W-02 本轮一起修；数据源 api-panel-core.md v3.7 D-P28、visual-theme-reskin-2026-12-19.md v2.0）：**Action 表补 appearanceGet ↔ GET /panel/appearance/get（三段式路径，原两段式）与 appearanceUpdate ↔ POST /panel/appearance/update，S7 17/17**；5.1 常规组补「外观（明暗模式 + 配色主题）」个人偏好卡描述（明暗三态 + 三主题 木构/靛蓝〔默认〕/明亮；切换即时生效、失败回退提示）；顶栏行补外观两个选择（与界面语言三选择并排）；第 8 节 +22；只读视图同步见 readonly v1.10；**Gate 2 订正（不升版本，2026-12-19，W-03）**：第 7 节全站界面文案双语行补记实现层约定——字典键=中文原文，同词异译语境用可选语境参数 t(中文原文, params, 语境) 与语境词条（字典键写作 中文原文 + 空格 + [语境]，缺项回落基础词条，zh-CN 返回中文原文） |
| v1.13 | 2026-12-19 | rule_changed / structural / copy_revision | UI 反馈轮（用户 /frontend-design + /visualize 截图反馈；输入 visual-theme-reskin-2026-12-19.md v2.2）：**①顶栏去掉三个下拉框**——只保留明暗切换（日/月图标按钮）与语言切换（Language 图标按钮）两个图标按钮（带 tooltip，点击在浅/深与中/英间切换，调 appearanceUpdate {theme} / languageUpdate）；配色主题只在设置页「外观」卡切换；**②设置页去掉说明性/AI 味提示文案**（外观、语言、会话时长、访问频次、更新检查、监听设置、访问域名、安全入口的 hint 段移除，功能性警示保留）；**③语言设置合并为一种**——移除 Card 6 面板参数（面板卡仅含语言项，整卡不再呈现），只保留「界面语言」卡为唯一语言设置（两角色可改自己的偏好；面板级默认语言由配置文件/初始化设定，configUpdate.lang 接口保留）；**④木构/靛蓝两套主题配色微调**（木构换深胡桃暖底 + 琥珀铜主色，靛蓝换深靛蓝底 + 靛紫蓝主色 + 靛蓝侧栏胶囊 #4F5FD6，对比度复核全过）。Action/接口/字典/负空间零变化；视觉令牌守卫与切换接线测试同步更新 |
| v1.8 | 2026-12-01 | interface_added / rule_changed / copy_revision | 面板证书生命周期增量 D4（数据源 api-panel-core.md v3.4 D-P26，输入 d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F1/F4/F6/F9）：**Action 11→13**（+certDeployToPanel ↔ POST /panel/cert/deploy、+certDetach ↔ POST /panel/cert/detach，S7 13/13）；**Card 4 HTTPS 设置**——+域名不符警示（certStatus.cert.domainMismatch 驱动，文案「证书属于旧域名，需要为新域名单独申请」）、+「为当前域名申请」（不符时可用，与 Card 5 申请同一动作与 loading 语义）、+「安装已有证书」弹窗（跨模块消费 GET /sites/cert/list 选证书 → certDeployToPanel；CERT_001/PANEL_015 分流）、+「解除面板证书」（NPopconfirm 强确认，解除后 HTTPS 关闭不降自签）；生效口径订正（A-P3）——「to off 直接生效」改「配置即时保存、监听随重启生效」，页面级横幅 +restartPending 行、Card 4 顶部警示与「监听待重启」角标、bootMode 内联展示；**Card 5 面板证书**——证书摘要 +域名不符 red tag（readonly 同样可见）、申请按钮不符时可用（hint 注明替换式）、PANEL_011 仅相符场景出现、自动续期 hint 注明不符证书不自动续期（F7）；第 1 节错误处理 +PANEL_015（按 data 区分文案）/CERT_001；第 8 节自查 19→20 项；字典/路由零变化；readonly v1.8 同步（负空间 7→9）；**Gate 1 订正（不升版本，2026-12-01，W-07）**：PANEL_015 文案模板改为固定两态单句（「证书不适用于当前绑定的域名」/「证书尚未签发成功或已失效」，不依赖 data 两值非空，bindDomain=null 不会出现不符态）；「安装已有证书」弹窗补行级禁用规则（已安装/域名不覆盖→禁用+tooltip；面板未绑定域名→不按域名禁用，服务端校验为权威） |

## 待复核（无人值守默认，2027-01-02，v1.16 增量）

> 本次 D4 无用户在场，按 design skill d4-interaction.md Step 4 七项交互确认逐项取默认（依据 api-panel-core.md v3.12 D-P37/D-P38、prd-panel-core.md v1.15、D1 BA v1.10 / AA·FL v1.11、D0 用户拍板 d0-clarification-online-update-popup-2027-01-02.md 与 go-vue3 栈规约 frontend-03-ui-ux-specs / stack-specs）；均不阻塞，下游 Gate 1 / 用户复核可改：

| # | 交互确认项 | 本增量默认（落位） | 说明 / 待复核点 |
|---|-----------|-------------------|-----------------|
| 1 | 模块元信息 | 模块编码 panel-core；业务类型 master_data + 动作型（登录后一次性检查与弹窗展示，非状态机）；页面类型全部 config（不启用 hybrid / code）；组件体系 Naive UI（弹窗 NModal）；状态管理 pinia panelStore（+loginUpdatePending / loginUpdateNotice / pendingUpdateAutoDownload） | 页面类型仍 config：新版本提醒为 MainLayout 根级全局弹窗，不新增路由 / 页签；「开始更新」复用 `/settings?tab=update` 既有标签 |
| 2 | 查询条件 | N/A（本模块无列表页 / 台账；update-check 响应单次读取，无筛选 / 分页 / 排序参数） | 与第 4 节声明一致 |
| 3 | 表格列 | N/A（无列表表格；弹窗发布说明为可滚动纯文本区，不建表格） | 发布说明按不可信输入纯文本渲染（禁止 v-html / 不解析 Markdown） |
| 4 | operList / 操作按钮 | 无列表 operList；弹窗操作 =「开始更新」（主按钮，仅 canDownload=true 可用）、「稍后」（次按钮）、「在 GitHub 查看」（外链，仅 releaseUrl 非空 https 时）、canDownload=false 时「前往设置页」入口（仅跳转不自动下载）；Action 零新增（updateCheckRun 兼供登录后自动检查、updateDownload 兼供跳转自动下载，仍 23/23） | 按钮可用性 / 显隐由 `canDownload`、`releaseUrl`、`releaseNotes` / `releaseNotesTruncated` 与弹窗状态驱动；不需要后端 operList 字段 |
| 5 | 表单分组 | 不新增设置页 Card、不改 Card 8 结构与分组；弹窗为 MainLayout 根级全局 Modal（非设置页 Card）；Card 8 仅更新检查开关开启确认文案改为如实描述 + 跳转后自动下载一次性消费（`consumeUpdateAutoDownload`）；按钮组合 = 开始更新（primary）/ 稍后（default）/ 在 GitHub 查看（外链）/ 前往设置页 | 弹窗组件建议命名 `NewVersionDialog.vue`；设置页仍四分组 10 Card 不变 |
| 6 | 详情 Card | N/A（本模块无独立详情页）；弹窗内容分区 = 标题（发现新版本 + 新版本号）→ 版本对照（当前 → 新版本）→ 发布说明（可滚动纯文本，pre-wrap）→ 外链 → 按钮区；数据源全部来自 update-check 响应（currentVersion / latestVersion / updateAvailable / canDownload / releaseNotes / releaseNotesTruncated / releaseUrl） | 截断提示 / 空发布说明兜底 / `releaseUrl=null` 隐藏外链均按契约；不虚构字段 |
| 7 | 页面类型覆盖 | 不启用 hybrid / code 覆盖：全部 config 页面 + 全局弹窗（框架行为，第 7 节）；登录后提醒不新增路由 / 页签、不做路由拦截 | 刷新不重复触发（`probeCurrent` 不置标记）；退出重登再触发；零持久化存储 |

**用户确认记录（2027-01-02）**：用户 2027-01-02 已确认采纳本增量全部设计默认（R-01~R-07、PRD 待复核-12~18、前端契约 F-01~F-07 与本节 7 项交互确认默认及 D4 剩余默认，按现状采纳、原默认内容不变）。

**D4 剩余默认（可调、不改接口）**：弹窗文案与 i18n 英文（标题「发现新版本」+ 版本号、按钮「开始更新」/「稍后」/「在 GitHub 查看」/「前往设置页」、截断提示「内容过长，已截断」、空发布说明兜底「本次发布未提供更新说明」、禁用提示「需先在设置页开启在线更新」、设置页开关开启确认「开启后管理员登录时会自动检查一次，也可手动检查」——中文键 + 英文由实现阶段补齐；按 ER-04 人话、无 emoji / 感叹号堆叠）；弹窗宽度（建议 520px，与既有更新确认框同档）与发布说明滚动区最大高度（建议 240px，可调）；关闭按钮 / 焦点管理采用 Naive NModal 默认并补 `role="dialog" aria-modal="true"` 与标题关联；移动端窄屏宽度自适配；实机三主题 × 暗 / 亮、键盘 / 屏幕阅读器与登录触发实测留待前端验收与 Gate 2；用户文档（帮助 / README）同步清单归文档同步轮。

> FX 质量清单说明：FX-001~FX-141 逐条清单文件未随引擎 0.5.2 payload 发布（本次 find 复核：payload 下无 design/front-spec checklist，frontend-specs 仅存在于未激活的栈 profile vue3-engine/react-vite 下），本节按分册 9 节结构逐节落实，并以第 8 节 32 项全局一致性自查替代可机械执行部分；全量 141 项留待 Gate 1 validation 执行。
