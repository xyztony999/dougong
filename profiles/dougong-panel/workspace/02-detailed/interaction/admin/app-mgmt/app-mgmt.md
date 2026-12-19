# PageSpec · app-mgmt · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.5 |
| 状态 | 稳定 |
| 最后更新 | 2026-12-19（v1.5 一键部署应用目录增量——/deploy 页面重做：应用目录 8 模板 + 已部署应用管理；Action +8（deployTemplateList/deployAppList/deployAppLogs 两角色；deployAppCreate/Start/Stop/Restart/Remove admin），Action 17→25；详见增量 v1.5）；2026-11-30（v1.4 接口路径订正（M2 三段式）：appLogGet 路径 /app/log → **/app/log/tail**，与 api v1.6 同步；Action 17 不变、界面零变更、前后端同版本发布旧路径不留。v1.3 site-mgmt v3.0 跨模块登记：站点列与「建站」入口补呈现口径——经「建站」生成的站点在网站管理页被删除后，应用列表回到「仅本机可访问」、建站入口恢复；Action 与接口零变更。v1.2 v0.7 迭代增量 D4：C6 应用健康检查——应用列表增「健康」列；运维抽屉增「健康检查」页签；新增 Action appHealthSave 与字典 app_health_status；17 Action） |
| 用户类型 | admin |
| 唯一数据源 | 02-detailed/api/api-app-mgmt.md v1.7 |
| 组件体系 | Vue 3 + Naive UI（NGrid/NCard/NTag/NButton/NModal/NPopconfirm/NDrawer/NAlert/NSwitch/NSpin/NInputNumber/NSelect/NDataTable/NInput/NForm/NFormItem） |
| 确认方式 | headless run：7 项交互确认依据 D3 契约（api-app-mgmt.md D-01~D-21）+ ⚠️A1~A12 + ⚠️A14 + FL v2.1 + PRD FR-01~13 推导，标注于各节；呈现裁定沿 env-mgmt/db-tools 先例（任务 Drawer 5s 轮询终态即停、强确认 NModal 输入锁定、实况三态如实） |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | app-mgmt（域前缀 /app） | api 3.1 |
| 业务类型 | master_data 子形态（app 档案 + app_task 四态任务状态机；实况投影） | 分册 2.1 判据；api 1.4 功能类型判定 |
| 页面类型 | app-list = **hybrid**（应用列表 + 创建向导 Modal + 应用详情运维 Drawer + 任务 Drawer 双区） | 分册 2.2；env-mgmt 详情 Drawer 先例 |
| UI 框架 | Naive UI | 栈版本表 |
| 状态管理 | Pinia：appStore（应用投影缓存/generatedAt/就绪度/刷新、任务列表/当前任务详情、详情运维态） | 栈版本表 |
| 错误处理 | 统一拦截器按 api 3.4 code 分流：AUTH_001/002→跳登录、AUTH_008→边界原因提示（含 log/env 只读越界 ⚠️A8）；APP_001/002→创建表单内联错误；APP_003→「目录或入口文件不存在」+文件管理器指引；APP_004→就绪度分层缺失提示+「到环境管理安装 Python」链接（data.missing）；APP_005→「端口已被占用」（data.port）；APP_006→「该应用有任务进行中」+查看任务引导（data.taskId）；APP_007/008→刷新提示；APP_009→「运行环境（venv）缺失」；APP_010→失败原因（data.reason）；APP_011→建站失败原因（data.reason）；APP_012→「文件已被外部修改，请刷新」/白名单不通过提示（data.reason）；**APP_017→健康检查配置表单内联错误（v1.2：按 data.field 定位到对应字段下方显示 data.reason，如「健康地址只能填本机地址（127.0.0.1 / localhost / [::1]）」「检查间隔须在 10~3600 秒之间」）** | api 3.4 错误码表 |

**7 项交互确认**（headless 推导）：① 元信息见本节；② 查询条件见 4.2（任务列表 action/status/appId 筛选；应用列表无筛选 API 参数——全量返回，诚实不虚构）；③ 表格列见 4.1；④ operList 见 4.1；⑤ 表单分组见 4.1 创建向导（两 Card 分组）；⑥ 详情 Card 见 4.3 应用运维 Drawer + 4.4 任务 Drawer；⑦ 页面类型覆盖：app-list=hybrid。

## 第 1a 节 v1.1 增量（容器化应用双形态，2026-11-22）

创建向导 Modal 扩应用形态二选一：venv 运行（既有字段组）或容器运行（镜像必填/端口映射/环境变量/挂载/重启策略；无代码目录/入口/Python 就绪度校验）；容器化形态由面板生成 compose 编排并启动（经 docker-mgmt 通道，带归属标签）；「建站」操作对容器化形态同等适用（反代到容器映射端口）。详表见第 2 节以下各节沿用。

## 第 2 节 Action 定义（与 API 一一对应）

| Action | 方法 | 路径 | 页面 | 权限 | CSRF |
|--------|------|------|------|------|------|
| appList | GET | /app/app/list | app-list | admin+readonly | — |
| appCreate | POST | /app/app/create | app-list（创建向导 Modal） | admin | ✓ |
| appDelete | POST | /app/app/delete | app-list（删除强确认） | admin | ✓ |
| appEnvGet | GET | /app/app/env | 详情运维 Drawer（参数 Tab） | admin | — |
| appParamsSave | POST | /app/app/params | 详情运维 Drawer（参数保存） | admin | ✓ |
| appDepsReinstall | POST | /app/app/deps | 应用列表（重装依赖）+ 详情运维 Drawer | admin | ✓ |
| appTaskList | GET | /app/task/list | 任务 Drawer 历史 Tab | admin+readonly | — |
| appTaskDetail | GET | /app/task/detail | 任务 Drawer 详情区 | admin+readonly | — |
| appTaskRetry | POST | /app/task/retry | 任务 Drawer 详情区（重试按钮） | admin | ✓ |
| appServiceStart | POST | /app/service/start | 应用列表操作区 | admin | ✓ |
| appServiceStop | POST | /app/service/stop | 应用列表操作区 | admin | ✓ |
| appServiceRestart | POST | /app/service/restart | 应用列表操作区 | admin | ✓ |
| appServiceEnable | POST | /app/service/enable | 应用列表操作区（自启开关） | admin | ✓ |
| appServiceDisable | POST | /app/service/disable | 应用列表操作区（自启开关） | admin | ✓ |
| appLogGet | GET | /app/log/tail | 详情运维 Drawer（日志 Tab；v1.4 路径订正，原 /app/log） | **admin 专属** | — |
| appSiteLink | POST | /app/site/link | 详情运维 Drawer（建站联动） | admin | ✓ |
| appHealthSave | POST | /app/app/health | 详情运维 Drawer「健康检查」页签（保存 / 关闭，v1.2） | admin | ✓ |

> S7 一致性：17 Action 与 api-app-mgmt.md 17 接口一一对应（无未覆盖接口、无虚构接口；v1.2 +appHealthSave；v1.4 appLogGet 路径订正为 /app/log/tail——前端 api/app.ts 日志请求常量随同版本发布同步，旧路径不留）。

## 第 3 节 字典 Key 清单

| Key | 取值（=01-solution/04-business-enum.md 定稿） | 用途 |
|-----|--------------------------------------------|------|
| app_task_action | create / deps_install / delete | 任务动作 Tag（Drawer 渲染「创建应用」/「安装依赖」/「删除应用」） |
| app_task_status | pending / running / succeeded / failed | 任务状态 Tag（colorTag）+筛选+retryable 按钮 |
| app_start_mode | preset_fastapi / custom（v1.1 起 Python 分栏取值；Node 分栏为 node_file / npm_script） | 启动方式（创建向导 NSelect + 列表呈现「FastAPI 预设」/「自定义命令」） |
| app_health_status | healthy / unhealthy / unknown（**v1.2 新增**，与池 / api / 前端 enums 同值） | 「健康」列 dict + colorTag：healthy=「健康」/ unhealthy=「异常」/ unknown=「未知」 |
| env_type | （引用，九值） | 就绪度引导呈现（python 项；创建拒绝提示上下文） |
| panel_role | admin / readonly | 角色判断（按钮可见性） |

**数据源规范偏差声明**：不实现 `POST /{domain}/dict/batch`（分册 3.6）——枚举全部固定值，字典由前端 TS 常量提供（单一事实源 04-business-enum.md；全仓既有偏差先例）。

**状态颜色方案**（分册 3.1 语义映射，沿 env-mgmt 先例）：

| Key::值 | 颜色 |
|---------|------|
| app_task_status::pending | gray |
| app_task_status::running | blue（执行中，Spin 伴随） |
| app_task_status::succeeded | green |
| app_task_status::failed | red |
| 服务运行 running | green |
| 服务已停止 / failed | gray / orange（failed=服务异常橙底+查看日志引导） |
| 自启 on/off | green / gray |
| 就绪度 installed+venvSupport+pipAvailable 全 true | green「Python 环境就绪」 |
| 任一 false | orange「Python 环境不完整」+缺失项明细 |
| 探测失败（null） | gray 不虚构 |
| 依赖安装 depsInstalled true/false | green「已装」/ gray「未装」 |
| **健康 health.status（v1.2）** | **healthy=green「健康」/ unhealthy=red「异常」/ unknown=gray「未知」**（unknown 含「未配置」与「尚未检查」两种情形，以 tooltip 说明） |

## 第 4 节 列表页

### 4.1 应用管理（app-list，hybrid）— 路由 /app

**权限**：admin+readonly 可见（ADR-018 全可看）；全部变更按钮与 env/log 读取 admin 专属。

**页头**：Python 就绪度状态条（pythonReadiness：全就绪 → NTag green「Python 环境就绪（{version}）」；缺失 → NTag orange「Python 环境不完整：缺 {missing 项中文}」+「到环境管理安装」链接（/env）+ tooltip 说明 venv/pip 能力位；探测失败 → NTag gray「状态未探测」）+ 刷新按钮（重新 appList，D-01 实时探测）+ generatedAt「探测于 HH:mm:ss」。

**应用表格**（NDataTable，数据源 appList items[]；空态 NEmpty「还没有应用，点击右上角创建」+ 创建按钮引导）：

| 列 | 字段 | 组件 | 宽度 | 配置 |
|----|------|------|------|------|
| 序号 | — | index | 60 | — |
| 应用名 | name | link | 160 | fixed: left；点击打开应用运维 Drawer（4.3） |
| 启动方式 | startMode | dict app_start_mode | 110 | 「FastAPI 预设」/「自定义命令」 |
| 端口 | listenPort | text | 90 | — |
| 服务状态 | serviceRunning | 状态组 | 130 | running→NTag green「运行中」/false→gray「已停止」/null→gray「未探测」；failed 单元（unit 存在但服务 failed）→orange「服务异常」+tooltip「查看日志」引导 |
| 自启 | serviceEnabled | NTag | 80 | on→green「已自启」/off→gray「未自启」/null→「—」 |
| 健康（v1.2） | health.status | dict app_health_status + colorTag | 90 | healthy→green「健康」/unhealthy→red「异常」/unknown→gray「未知」；tooltip（NTooltip）内容：已配置 → 「最近检查 {checkedAt 本地时间} · 耗时 {latencyMs} ms」+（异常时）「原因：{detail}」+「每 {intervalSeconds} 秒检查一次」；未配置（health.enabled=false）→「未配置健康检查——到运维抽屉「健康检查」页签设置」；已配置但尚无结论 → 「已配置，等待第一次检查」；数据为打开 / 刷新列表时刻的快照（无自动轮询，N1-4；手动刷新更新） |
| 依赖 | depsInstalled | NTag | 90 | true→green「已安装」/false→gray「未安装」/null→「—」；venv 缺失→orange「环境缺失」tooltip |
| 在途标记 | runningTaskId | NTag+链接 | 110 | 非空→blue「任务进行中」+「查看」（跳任务 Drawer 定位） |
| 站点 | hasSite | text+链接 | 130 | true→「已建站」+前往站点管理链接（/sites）；false→gray「仅本机可访问」tooltip「可经建站联动对外暴露」；null→「—」。**v1.3：hasSite 为站点清单实况的值快照——经「建站」生成的站点在网站管理页被删除后，下次刷新列表即显示「仅本机可访问」（呈现口径见 4.1.1）** |
| 操作列 | — | action | 300 | fixed: right；admin only（readonly 整列不渲染，ADR-018） |

**操作列按钮组**（admin；按钮态由实况驱动，在途任务时变更按钮禁用 I-05）：

| 按钮 | 条件 | 形态 | 说明 |
|------|------|------|------|
| 启动/停止/重启 | 服务实况驱动按钮集 | NPopconfirm | 运行中→停止/重启；已停止→启动；服务异常→启动/查看日志引导；瞬时通道不占任务互斥（D-10） |
| 自启开关 | — | NSwitch | enable/disable（D-10） |
| 重装依赖 | venv 存在（venvExists） | NPopconfirm「按 requirements.txt 重新安装依赖，需重启应用生效」 | venv 缺失→禁用+tooltip；完成 toast「需重启应用生效」（D-09 语义） |
| 参数 | — | NButton | 打开运维 Drawer 参数 Tab |
| 日志 | — | NButton | 打开运维 Drawer 日志 Tab（admin 专属 ⚠️A8） |
| 建站 | — | NButton/NTag | 未建站→「建站暴露」打开联动 Modal；已建站→「已建站」禁用+前往站点管理；**v1.3：站点在网站管理页被删除后恢复为「建站暴露」，可再次建站（同名站点仍在时仍由网站管理侧拒绝并引导）** |
| 删除 | 无在途任务 | NButton error | 打开删除强确认 Modal（I-05 在途禁用） |

**创建向导**（NModal，两分组 Card；提交 appCreate）：

| 分组 | 字段 | 组件 | 校验/说明 |
|------|------|------|----------|
| 基本信息 | 应用名 | NInput | placeholder「小写字母、数字、连字符（≤32 字符）」；APP_001/002 内联错误 |
| 基本信息 | 代码目录 | NInput | placeholder「/opt/myapp」；APP_003 内联错误 + 「经文件管理器上传代码」软链接 |
| 基本信息 | 入口文件 | NInput | placeholder「app.py（相对代码目录）」；APP_003 |
| 基本信息 | 监听端口 | NInputNumber | 1024-65535；默认仅本机可访问说明（⚠️A4）；APP_005 |
| 启动配置 | 启动方式 | NSelect（app_start_mode） | 「FastAPI 预设（uvicorn）」/「自定义命令」 |
| 启动配置 | 模块:实例（条件显隐 preset_fastapi） | NInput | placeholder「app:app」；渲染 uvicorn 启动命令模板预览行（灰字） |
| 启动配置 | 自定义命令（条件显隐 custom） | NInput | placeholder「.venv/bin/你的启动命令」；说明「须以 .venv 内相对路径开头」（APP_012 白名单） |
| 启动配置 | 立即启动 | NSwitch | 默认关（⚠️A5 语义——创建后不强制启动） |

提交成功 → toast「创建任务已发起」+ 打开任务 Drawer 定位新任务（taskId）；失败 APP_004 → 模内 NAlert 分层缺失 + 环境管理链接。

**删除强确认**（NModal 两段警示 ⚠️A5/D-07）：

- 警示一：NAlert warning「将停止服务并移除系统服务条目；代码目录默认保留」；
- 警示二：NSwitch「同时删除代码目录（含运行环境，不可恢复）」默认关 + 已建站提示 NAlert info「关联站点不会自动删除，请到站点管理自行处置（「建站」生成的站点可在该页删除）」（v1.3 补括注——该站点为「面板创建」，网站管理页可删）；
- 操作锁定：NInput 输入应用名确认（高危双因子先例）；
- 提交 appDelete（purgeDir=开关值）→ 任务 Drawer 定位。

#### 4.1.1 站点列与「建站」入口的呈现口径（v1.3，site-mgmt v3.0 跨模块同步；零 Action 变更）

依据 api-app-mgmt.md v1.4 §1.5 / 增量 v1.4：经「建站」生成的站点自 site-mgmt v3.0 起为「面板创建」站点，用户可在网站管理页删除（删配置文件并重载 nginx；应用不受影响）。app-mgmt 不提供「解除建站」动作——撤除站点一律在网站管理页进行。

| 场景 | 站点列 | 「建站」按钮 | 说明 |
|------|--------|------------|------|
| 经「建站」生成的站点存在 | 「已建站」+ 前往站点管理链接 | 「已建站」禁用 | 既有行为 |
| 该站点已在网站管理页被删除 | 下次刷新列表 → gray「仅本机可访问」 | 恢复为「建站暴露」，可再次建站 | 应用、服务与档案不受影响；面板不自动重建站点、不弹提示（应用列表无自动轮询，刷新后如实反映实况） |
| 反向代理到同一端口的存量导入站点被「移出管理」 | 同上，变为「仅本机可访问」 | 同上 | hasSite 按站点清单里「上游含 127.0.0.1:{监听端口}」推导，被移出管理的站点不在清单内——界面按清单实况呈现，不额外判断 nginx 是否仍在提供该反代 |
| 站点清单读取失败 | null →「—」 | 入口可见（建站时由网站管理侧做同名校验） | 既有行为（不虚构） |

### 4.2 任务列表（任务 Drawer「历史」Tab）

**查询条件**：

| 条件 | 字段 | 组件 | 查询方式 |
|------|------|------|---------|
| 应用 | appId | NSelect（应用清单，含「全部」） | eq |
| 动作 | action | NSelect（app_task_action，含「全部」） | eq |
| 状态 | status | NSelect（app_task_status，含「全部」） | eq |

**表格列**：序号/ID（link→详情）/应用（appName）/动作（dict app_task_action）/状态（colorTag+failed error NTooltip）/范围（purgeDir 仅 delete 行「含删目录」orange 角标）/发起者/发起时间/结束时间。

**刷新纪律**：进入 Tab 拉取一次（无自动轮询，手动刷新+写后刷新——env-mgmt 先例）；在途任务 Drawer 顶部 NAlert 提示手动刷新。

### 4.3 应用运维 Drawer（宿主 app-list，行应用名 link 打开；四 Tab：概要 / 参数 / 日志 / 健康检查）

| Tab | 内容 | 数据源/Action |
|-----|------|--------------|
| 概要 | 应用名/启动方式/端口/代码目录/入口/服务状态/自启/依赖就绪度/venv 存在/端口监听（portListening 三态）/创建者/创建时间 | appList 投影 |
| 参数（admin） | .env 行编辑（NInput textarea 逐行，KEY=VALUE 渲染）+ 启动参数段（preset=模块:实例/参数输入；custom=命令输入）+ 保存（appParamsSave；APP_012 基线不一致→NAlert warning「文件已被外部修改」+刷新按钮；保存成功→toast「已保存，需重启应用生效」不自动重启）+ NAlert info「.env 与启动参数保存后需重启生效」 | appEnvGet/appParamsSave |
| 日志（admin） | 档位 NSelect（200/500/1000 行，D-11）+ 只读等宽文本块 + 手动刷新；running 服务提示「日志实时跟随请使用外部终端或刷新查看」；LOG 读取失败如实呈现 | appLogGet |
| 健康检查（admin，v1.2） | 当前状态区 + 配置表单（健康地址 / 检查间隔 / 期望状态码）+「保存并检查」+「关闭健康检查」；规格见 4.3.1 | appHealthSave |

#### 4.3.1「健康检查」页签（v1.2，C6；宿主=运维 Drawer，仅 admin 渲染）

**入口完整链路**（触发 → 弹窗 → Action → 接口）：

| 入口 | 触发 | 弹窗 | Action | 接口 |
|------|------|------|--------|------|
| 保存配置并检查 | 页签内「保存并检查」按钮 | 无弹窗（非危险操作；配置错误由服务端校验内联提示）——点击前做前端必填与格式预校验 | appHealthSave（body {appId, url, intervalSeconds, expectedStatus}） | POST /app/app/health |
| 关闭健康检查 | 页签内「关闭健康检查」按钮（仅已配置时显示） | NPopconfirm「关闭后将不再检查这个应用的健康状态，列表中显示「未知」。」（触发按钮只打开气泡，执行由气泡内确认触发） | appHealthSave（body {appId, url: null}） | POST /app/app/health |
| 查看健康结论 | 列表「健康」列 Tag 的悬浮 | NTooltip（只读） | —（数据来自 appList 已下发的 health） | GET /app/app/list（既有） |

**当前状态区**（页签顶部；数据源=运维 Drawer 打开时 appList 条目的 health；保存后以保存响应的 health 直更）：

| 元素 | 组件 | 说明 |
|------|------|------|
| 状态 | NTag（健康 green / 异常 red / 未知 gray，同列表配色） | health.status |
| 最近检查 | text | health.checkedAt 非空 → 「最近检查 HH:mm:ss · 耗时 N ms」；空 → 「尚未检查」 |
| 原因 | NAlert warning（仅异常时） | health.detail（如「连接被拒绝」「返回 503」）+ 一句说明「面板只做检查，不会自动重启应用；可到「概要」或列表执行启动 / 重启」 |
| 未配置 | NAlert info | 「尚未配置健康检查。填写下方表单后点「保存并检查」。」 |

**配置表单**（NForm label-placement=top；字段预填=health 当前值：url、intervalSeconds、expectedStatus）：

| 字段 | 组件 | 校验 / 说明 |
|------|------|-----------|
| 健康地址 | NInput | placeholder「http://127.0.0.1:8000/health」；前端预校验：必填、以 http:// 或 https:// 开头、主机为 127.0.0.1 / localhost / [::1]（其余主机直接内联提示「只能填本机地址」，不发请求）；表单下方灰字说明「应用自己提供的健康检查地址，只能填本机地址；面板会按下面的间隔访问它，返回的状态码等于期望值即为健康」；APP_017 field=url → 字段下方内联显示 data.reason |
| 检查间隔（秒） | NInputNumber（min 10 / max 3600 / step 10；默认 30） | 越界前端预校验提示「须在 10~3600 秒之间」；APP_017 field=intervalSeconds → 内联 |
| 期望状态码 | NInputNumber（min 100 / max 599；默认 200） | 越界前端预校验提示「须在 100~599 之间」；APP_017 field=expectedStatus → 内联 |
| 「保存并检查」 | NButton primary（loading 防抖；最长等待 5s——服务端同步探测一次） | 成功 → toast「已保存，当前状态：健康 / 异常 / 未知」+ 状态区以响应 health 直更 + 触发一次 appList 写后刷新（保证列表「健康」列与抽屉一致；仅此一次，非轮询）；APP_007 → 「应用不存在」提示并关闭抽屉 |
| 「关闭健康检查」 | NButton（error ghost；仅 health.enabled=true 时渲染） | NPopconfirm 二次确认 → appHealthSave(url=null) → toast「已关闭健康检查」+ 状态区回到「未配置」+ 刷新 appList |

**刷新纪律**：健康结论为后台探测循环的内存结果，页签内无轮询；重新打开抽屉取最新 appList 即得最新结论。「保存并检查」是唯一能立即得到新结论的入口（保存即同步探测，api D-19）。

**文案约束**：不出现「探活」「HTTP 探测」「SSRF」等内部术语（写作「健康检查」「访问」「本机地址」）；按钮不带感叹号与 emoji（ER-04）。

### 4.4 任务详情（任务 Drawer「详情」区）

**打开方式**：任务列表行 ID link / 列表在途标记「查看」/ 创建·删除·依赖发起成功后自动定位。

| 区块 | 内容 |
|------|------|
| 概要 | appName/action（dict）/status（colorTag）/purgeDir（delete 行呈现删除范围）/requestedBy/createdAt/startedAt/finishedAt |
| 失败原因 | error 非空 → NAlert error（含 data.reason/timeout/面板重启中断如实呈现，I-08） |
| 重试 | retryable=true（failed 且 action∈{create,deps_install}，api retryable 字段）→ NButton warning「重试」（appTaskRetry；delete 不可重试无按钮——D-13）；重试成功 toast + 详情回 running 轮询 |
| 命令输出尾部 | outputTail 只读等宽文本块（≤200 行）；running 态伴随 Spin |
| 刷新 | 手动刷新；running/pending 态自动轮询 5s（终态即停，onUnmounted 清理——env-mgmt 先例）；**终态跃迁触发应用全景与任务清单重拉**（创建成功→列表新行落定/删除成功→行消失） |

**readonly 视角差异**：任务列表与详情同等可看（ADR-018）；重试按钮不渲染；概要/输出同等呈现。

## 第 5 节 表单页

无独立表单路由页——创建向导（NModal 两分组）、删除强确认（NModal）、服务操作/依赖（NPopconfirm）、建站联动（NModal：域名输入可选+说明「域名绑定与 HTTPS 请到站点管理配置」）均为即时 Dialog 形态（无草稿态）。

## 第 6 节 详情页

无独立详情路由页——应用运维=Drawer 四 Tab（4.3：概要 / 参数 / 日志 / 健康检查）、任务详情=Drawer 详情区（4.4，hybrid 宿主 app-list）。

## 第 7 节 路由定义

| 路由 | 页面 | meta |
|------|------|------|
| /app | app-list | `{requiresAuth:true, title:'应用管理'}`（readonly 只读视图） |

**守卫顺序**（与全局框架一致）：sessionCurrent 探测 → roles 校验（两角色均可达；unauthorized → 403 页）。

**侧边菜单（本模块贡献）**：应用管理（/app，Order 位于环境管理之后——构建期登记 D-P18/api-panel-core v2.2 形态）；两角色同项。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api-app-mgmt.md 接口一一对应（S7） | ✅ 17/17 全映射，无虚构（v1.2 +appHealthSave ↔ POST /app/app/health） |
| 2 | 字典 Key ↔ 04-business-enum.md 定稿枚举一一对应（S8） | ✅ 6/6（app_task_action/app_task_status/app_start_mode/app_health_status〔v1.2 新增，三值〕/env_type〔引用〕/panel_role，取值逐字对齐定稿；app_health_status 已入池 04-business-enum.md——Gate 1 订正：原写「聚合文档待同步项」，池内已有） |
| 3 | 所有 POST Action 均携带 X-CSRF-Token（拦截器统一注入） | ✅ |
| 4 | ADR-018 边界：readonly 操作列/创建/删除/重试/建站/参数/日志入口不渲染 + 后端 AUTH_008 双保险（log/env 读取面 admin 专属 ⚠️A8） | ✅ 4.1/4.3 |
| 5 | 错误文案与 api 3.4 错误码一一对应（APP_001~012/AUTH 族） | ✅ 第 1 节错误处理 |
| 6 | 查询条件仅含 API 真实参数（任务列表 appId/action/status；应用列表无筛选）——不虚构 | ✅ 4.2 |
| 7 | 字典数据源偏差（无 dict/batch，前端常量）已声明 | ✅ 第 3 节 |
| 8 | 实况如实呈现：服务态/依赖/端口监听三态（含 null「未探测」）≠ 混同；面板重启中断任务如实展示；就绪度分层呈现（缺 python/venv/pip 明细） | ✅ 4.1/4.3（D-01/D-08） |
| 9 | ⚠️A5 删除强确认两段警示+范围开关默认保留+操作锁定；创建「立即启动」默认关；⚠️A10 参数保存后提示重启不自动重启 | ✅ 4.1 |
| 10 | 时间展示本地时区、提交 ISO UTC；generatedAt 投影时刻呈现（D-01） | ✅ 4.1 |
| 11 | **v1.2 健康检查**：入口链路完整（保存并检查 / 关闭健康检查 → appHealthSave → POST /app/app/health）；「关闭」经 NPopconfirm 二次确认、确认类按钮不自带执行；健康地址前端预校验限本机（与 api D-21 一致）；只检查不处置——页面无任何由健康结论触发的自动动作 | ✅ 4.1 / 4.3.1 |
| 12 | **v1.3 站点删除关系**：站点列与「建站」入口的呈现口径与 api v1.4 §1.5 一致（站点在网站管理页被删除后回到「仅本机可访问」、建站入口恢复；面板不自动重建）；app-mgmt 无「解除建站」入口；Action 零变更（17/17 不变）；readonly 同步 | ✅ 4.1 / 4.1.1 |
| 13 | **v1.4 接口路径三段式**：appLogGet 路径为 /app/log/tail（api v1.6 订正），17 Action 路径全部为三段式；界面元素零变更 | ✅ 第 2 节 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-11-20 | initial | 首次生成：1 hybrid 页面（应用表格 + 创建向导 Modal + 应用运维 Drawer 三 Tab〔概要/参数/日志〕+ 任务 Drawer 双区）+ 16 Action（13 admin/3 两角色）、5 字典 Key、0 独立表单路由/0 独立详情路由；创建向导两分组（基本信息/启动配置，mode 条件显隐）；删除强确认 NModal（两段警示+范围开关默认保留+输入锁定）；服务操作组实况驱动；任务 retry 按钮态（retryable）；详情 running 5s 轮询终态即停+终态跃迁重拉（env-mgmt 先例）；UI 文案人话化（「创建应用/重装依赖/开机自启/建站暴露」，无内部术语） |
| v1.1 | 2026-11-23 | 增量 | 宝塔式重组 D4（ADR-033）：应用管理不再独立成页——原页面改为可嵌入面板，由网站管理页「Python 项目」「Node 项目」分栏各实例化一次；路由 /app 重定向 /sites?tab=python，侧栏菜单项移除；Node 分栏为 PM2 进程视角（状态、重启次数、内存、开机自启开关说明）；创建表单去掉「容器运行」，Node 启动方式为启动文件 / npm 脚本；Action 无新增 |
| v1.2 | 2026-11-30 | 增量 | v0.7 迭代增量 D4（C6 应用健康检查；数据源升 api v1.3 / prd v1.3 FR-13 / FL v2.1）：①Action +appHealthSave（POST /app/app/health，admin+CSRF）——17 Action；②应用表格新增「健康」列（dict app_health_status colorTag：健康 green / 异常 red / 未知 gray；tooltip 含最近检查时间、耗时、原因、检查间隔；未配置与尚未检查均为「未知」并说明）；③运维抽屉新增「健康检查」页签（admin）：当前状态区 + 配置表单（健康地址 / 检查间隔 / 期望状态码）+「保存并检查」（保存即同步探测）+「关闭健康检查」（NPopconfirm 二次确认）；入口链路表见 4.3.1；④字典 +app_health_status、颜色方案 +1 行、错误处理 +APP_017；两运行时分栏同等适用。涉及节：1 / 2 / 3 / 4.1 / 4.3 / 4.3.1 / 8 |
| v1.3 | 2026-11-30 | 增量（跨模块登记） | site-mgmt v3.0 跨模块登记（数据源升 api v1.4 §1.5 / 增量 v1.4；prd v1.4 第九部分跨模块登记）：①站点列补呈现口径——经「建站」生成的站点为「面板创建」站点，在网站管理页被删除后，下次刷新列表显示「仅本机可访问」；②操作列「建站」按钮补「站点被删除后恢复为建站暴露」；③删除强确认警示二文案补括注「（「建站」生成的站点可在该页删除）」；④新增 4.1.1 站点列与建站入口的呈现口径表（4 种场景）。**Action、接口、字典、路由零变更**；readonly 同步 |
| v1.4 | 2026-11-30 | action_path_changed（接口路径订正，M2 口径） | 应用日志接口路径订正（数据源升 api v1.6 增量节；用户裁决 2026-11-30，批3 范围外发现 1）：appLogGet 路径 `/app/log`（两段式）→ **`/app/log/tail`**（三段式）；请求、响应、权限（admin 专属 ⚠️A8）与界面元素零变更；前后端同版本发布、旧路径不留（前端 api/app.ts 常量同步）；第 8 节 +第 13 项。**S7 17/17**；readonly 同步（负空间行路径标注）。涉及节：2 / 8；**Gate 1 订正（不升版本）**：①4.3 标题「三 Tab」→「四 Tab：概要 / 参数 / 日志 / 健康检查」（W-08）；②第 8 节第 2 行 app_health_status「聚合文档待同步项」→「已入池 04-business-enum.md」（W-02b）；③第 9 节脚注「第 8 节 10 项」→ 13 项（W-08）；④4.3.1 灰字「探活地址」→「健康检查地址」（I-06，与本节「不出现探活」约束一致） |

> FX 质量清单说明：FX-001~FX-141 逐条清单文件未随引擎 payload 发布，本节按分册 9 节结构逐节落实，并以第 8 节 13 项全局一致性自查替代可机械执行部分（全仓先例）；全量 141 项留待 Gate 1 validation 执行。

## 增量 v1.1（2026-11-23）：宝塔式重组 D4——项目面板

> 依据 baota-restructure-design-2026-11-23.md 第二、三、四、九章。本节是权威增量。

- **不再是独立页面**：原页面改为可嵌入的面板组件（属性 runtime：python 或 node），由网站管理页的两个分栏各实例化一次；路由 /app 重定向到 /sites?tab=python；侧栏「应用管理」菜单项移除。
- **列表**：仅呈现当前运行时的项目。「启动方式」列取值随运行时——Python：FastAPI 预设 / 自定义命令；Node：启动文件 / npm 脚本。Python 分栏的列与行为同第 4 节既有。
- **Node 分栏（PM2 进程视角）**：
  - 服务状态列呈现 PM2 状态（运行中 / 已停止 / 异常，异常=errored），其后附「重启 N 次 · 内存占用」。
  - 开机自启开关旁常驻说明「开启会同时启动应用，关闭会同时停止应用」；切换时二次确认。
  - 面板顶部提示「Node 项目由 PM2 托管，可在服务器上用 pm2 list 查看」。
- **创建弹窗**：去掉「容器运行」选项。
  - Python 分栏：同第 5 节既有（启动方式二选一：FastAPI 预设 / 自定义命令）。
  - Node 分栏：名称 / 代码目录 / 监听端口 / 启动方式（启动文件或 npm 脚本）/ 启动文件（启动文件方式；占位「如 server.js、bin/www」）/ 脚本名（npm 脚本方式；缺省 start）/ 立即启动开关；表单内说明「项目里有 package.json 时会自动安装依赖；由 PM2 托管进程」。
- **就绪度提示**：Node 分栏顶部在 Node 环境不完整时呈现提示「Node 环境不完整」，逐项列出缺失项（node / npm / PM2），附「前往环境管理」链接；创建提交被拒（APP_015）时就地提示。
- **加载中不呈现结论**（2026-11-23 真实浏览器核对后补充）：清单首次返回之前，状态条显示「检测中」、不出现「到环境管理安装」入口、表格处于加载态而不显示空态（Node 清单要等 PM2 回话，这段时间不短）；首次加载失败时表格写「未能读取项目列表」并保留重试入口，不写「还没有项目」。
- **日志**：Node 项目显示 PM2 日志（错误输出行带「错误」标记）；抽屉内提示「日志文件随运行增长，面板不做自动轮转」。
- **任务与运维**：任务抽屉、参数编辑、建站、删除对两种运行时共用同一套界面；「重装依赖」在 Node 项目上执行 npm install，确认文案注明。
- **Action**：无新增；appCreate 请求体增 runtime；appList 可带 runtime 过滤。

## 增量 v1.2（2026-11-30）：应用健康检查（C6）

> 依据 d0-clarification-v0.7-iteration-2026-11-30.md §1.3 C6；数据源 api-app-mgmt.md v1.3（增量 v1.3 节）。本节是权威增量；两个运行时分栏（Python 项目 / Node 项目）同等适用。

- **列表**：新增「健康」列（位于「自启」列之后）——健康（绿）/ 异常（红）/ 未知（灰）；悬浮显示最近检查时间、耗时、原因（异常时）与检查间隔；未配置健康检查时显示「未知」并提示到运维抽屉配置。结论为打开 / 刷新列表时刻的快照，不自动轮询。
- **运维抽屉**：新增「健康检查」页签（仅管理员），位于「参数」「日志」之后：
  - 顶部当前状态区：状态、最近检查时间与耗时、异常原因；未配置时提示配置。
  - 配置表单：健康地址（只能填本机地址，如 `http://127.0.0.1:8000/health`）、检查间隔（秒，10~3600，默认 30）、期望状态码（100~599，默认 200）。
  - 「保存并检查」：保存后立即检查一次并显示结论（最长等 5 秒）；配置不合法时在对应字段下方说明原因。
  - 「关闭健康检查」（已配置时显示）：二次确认后关闭，结论回到「未知」。
- **不自动重启**：页面没有任何由健康结论触发的动作；异常时只在状态区提示可手动启动 / 重启。
- **只读视角**：「健康」列同等可见；「健康检查」页签不渲染（见 readonly 文档）。
- **Action**：+appHealthSave（POST /app/app/health）；其余不变。

## 增量 v1.3（2026-11-30）：站点删除关系登记（site-mgmt v3.0 跨模块同步）

> 依据 api-app-mgmt.md v1.4 §1.5 与增量 v1.4。本节是权威增量；**Action 与接口零变更**，两个运行时分栏同等适用。

- **背景**：经「建站」生成的站点，自网站管理 v3.0 起是「面板创建」的站点，用户可以在网站管理页删除它（删配置文件并重载 nginx）；应用本身不受影响。应用管理不提供「解除建站」入口——要撤除站点就到网站管理页删除。
- **站点列**：显示的是站点清单的实况。站点在网站管理页被删除后，下次刷新应用列表即显示「仅本机可访问」；面板不会自动重建站点，也不弹提示。
- **「建站」按钮**：站点被删除后恢复为「建站暴露」，可以再次建站；同名站点仍在时仍由网站管理侧拒绝并引导。
- **删除应用弹窗**：提示文案补一句「（「建站」生成的站点可在该页删除）」。
- **场景表**：见 4.1.1。

## 增量 v1.5（2026-12-19）：一键部署应用目录（/deploy 页面）

> 依据 api-app-mgmt.md v1.7 增量 v1.7、prd-app-mgmt.md v1.6，及 admin/readonly 既有约束（ADR-018）。本节是权威增量：**新增 1 个页面（/deploy 一键部署）与 8 个 Action（admin Action 17→25；S7 25/25，与 /app 17 + /deploy 8 一一对应）**；路由 `/deploy` 已存在（菜单 key quick-deploy，标题「一键部署」），页面重做。

### 第 2 节 Action 增量（8 个；路径收进 /app/deploy/* 三段式）

| Action | 方法 | 路径 | 入口 | 权限 | CSRF |
|--------|------|------|------|------|------|
| deployTemplateList | GET | /app/deploy/templates | 页面加载（两区块共用） | admin+readonly | — |
| deployAppList | GET | /app/deploy/apps | 页面加载 / 操作后刷新 | admin+readonly | — |
| deployAppLogs | GET | /app/deploy/logs | 已部署应用行「日志」 | admin+readonly | — |
| deployAppCreate | POST | /app/deploy/create | 模板卡片「部署」弹窗确认 | admin | ✓ |
| deployAppStart | POST | /app/deploy/start | 已部署应用行「启动」 | admin | ✓ |
| deployAppStop | POST | /app/deploy/stop | 已部署应用行「停止」 | admin | ✓ |
| deployAppRestart | POST | /app/deploy/restart | 已部署应用行「重启」 | admin | ✓ |
| deployAppRemove | POST | /app/deploy/remove | 已部署应用行「移除」确认弹窗 | admin | ✓ |

### 第 4 节新增页面：一键部署（/deploy，config / 混合列表页，admin）

- **页面结构**：页头标题「一键部署」+ 两块：
  1. **应用目录**：8 个模板卡片网格（每卡：名称、分类 Tag、简介、默认访问端口、镜像名、需要数据库标；仅 admin 显示「部署」按钮）。模板固定顺序与 id：wordpress、cloudreve、halo、typecho、alist、gitea、wikijs、nextcloud。卡片加载自 `deployTemplateList`；空/失败 NEmpty + 重试。
  2. **已部署应用**：NDataTable 列：应用（模板名 + 项目名 link 无跳转）、状态 NTag（deploy_app_status 字典：running=success 运行中 / partial=warning 部分运行 / stopped=default 已停止 / missing=error 已丢失 / unavailable=default 不可用）、访问入口（domain 非空为链接 `accessUrl`，空则 `http://<当前主机>:<port>` 文本）、安装目录（mono 截断 tooltip）、端口、创建时间、操作列（启动/停止/重启/日志/移除，按 status 启用：启动仅 stopped/missing? missing 需目录存在；停止/重启仅 running/partial；日志始终可点；移除始终可点；操作中 loading 防重复；一次点击一个写请求）。
- **部署弹窗（NModal，:mask-closable=false）**：选模板后打开；字段：
  - 模板只读摘要（名称/简介/镜像/容器端口/默认端口/是否需数据库）；
  - 安装目录 NInput（默认 `/opt/dougong-apps/<模板id>`，必填；hint：绝对路径、目录名=项目名、小写字母/数字/连字符；目录不存在会自动创建）；
  - 访问端口 NInputNumber（1~65535，默认模板 defaultHostPort）；
  - 域名 NInput（可选，placeholder `blog.example.com`；hint：填写后自动在网站管理创建反向代理站点并反代到本机端口）；
  - HTTPS NSwitch（仅域名非空可开，默认关；hint：自动复用覆盖该域名的已有有效证书；没有可用证书会保持 HTTP 并提示到 SSL 证书页申请）；
  - 数据库实例 NSelect（仅 requiresDatabase 模板显示；options 来自 `/db/instance/list` 过滤 engine∈mysql/mariadb；加载失败提示重试；无可用实例时 NAlert 警告 + 「去环境管理安装」链接 `/env` + 提交禁用；hint：自动建库建用户并写入应用配置，随机密码只在结果里显示一次）；
  - 内存上限 MB（可选 NInputNumber 64~1048576，空=不限）与 CPU 上限（可选 NInputNumber 0.1~64，两位小数，空=不限）；
  - 底部：取消 / 部署（primary，提交中 loading 且禁用）。
  - 提交成功 → 关闭表单弹窗并打开 **部署结果弹窗**：访问入口（域名链接或 `http://<主机>:<端口>`）；凭证区块（数据库：地址 `host.docker.internal` + 端口 + 库名 + 用户名 + 密码；Nextcloud 管理员：admin + 随机密码；每个值带复制按钮，NAlert 提示「密码只显示这一次，请立即保存」）；警告列表（https_no_certificate / https_attach_failed 等 warning）；按钮「完成」。失败 → message.error（映射 QD_001~QD_012 / AUTH_012，不吐密码）。
- **日志抽屉（NDrawer 右侧，宽 720px）**：标题「应用日志 · <项目名>」；tail 档位 NSelect 200/500/1000（默认 500）+ 刷新；日志 NInput textarea 只读或 pre 滚动；空态「暂无日志」；关闭即清理。
- **移除确认弹窗（NModal 强确认）**：显示项目名、安装目录、数据库名（如有）、站点域名（如有）；勾选框「同时删除数据」（默认不勾）：勾选时说明将递归删除安装目录、删除应用创建的数据库与用户、删除自动创建的站点，不可恢复；取消/确认移除（error 按钮）；确认成功 message.success 并刷新列表。
- **刷新纪律**：进入页面并行拉取 deployTemplateList + deployAppList；部署成功/移除成功/启停重启成功后重拉 deployAppList；模板列表页面会话内不重复拉取（失败重试除外）。
- **状态与过滤**：无分页（应用数量级小）；空态 NEmpty「还没有部署应用」；只读见下方 readonly 文档。
- **字典引用**：新引用 `deploy_app_status`（新入池）；既有 `db_engine`（数据库实例显示名）；无新增其它字典 Key。
- **第 7 节路由表**：`/deploy` 一键部署（既有路由，页面组件 views/deploy/index.vue 重做；菜单 key quick-deploy 两角色可见；meta.title「一键部署」）。
- **第 8 节自查增项**：22 一键部署页面与 api v1.7 8 接口 S7 25/25；模板固定 8 个顺序一致；Action 触发即执行且一次点击一个写请求；凭证不回显二次；只读负空间与 readonly v1.5 一致；loading/空态/失败重试齐备。
