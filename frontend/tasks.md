# account-auth 前端生成任务清单（F01~F07）

> PageSpec：02-detailed/interaction/{admin,readonly}/account-auth/（admin v1.1 + readonly v1.0）
> 类型对齐：02-detailed/api/api-account-auth.md v1.0/v1.1（唯一事实源）
> 本模块为 frontend/ 首模块，含全栈脚手架（Vite+Vue3+TS+Naive UI+Pinia+vue-router）。

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | 本文件 | 页面类型全 config：3 列表页（user-list/session-list 无查询区——API 无筛选参数；audit-log-list 条件分页）+ 3 表单页（init-wizard/login 二步式/profile 双 Card）+ 框架布局 + 403 边界页；readonly 按 ADR-018 负空间（5 Action 前端隐藏） |
| F00 脚手架 | [x] | package.json / vite.config.ts / tsconfig.json / index.html / .gitignore | npm install 真实执行；dev proxy /auth → DG_BACKEND_ADDR 默认 http://127.0.0.1:8080（api-panel-core.md listen_port=安装时随机高位端口，无固定开发端口 → 用默认值并在交付 summary 注明） |
| F02 类型定义 | [x] | src/types/api.ts / enums.ts / auth.ts + src/utils/{totp,format}.ts | 包络 `{"code","message","data"}`（api 3.1，与通用模板 `msg` 不同——以 API 文档为准）；分页 `{items,total}` + query `page/pageSize`（api 3.1 公共约定，覆盖 frontend-rules §3 records/pageNum 模板——设计文档优先）；8 字典 Key 颜色方案照 PageSpec 第 3 节 |
| F03 api 层 | [x] | src/api/http.ts / src/api/auth.ts | 18 Action 一一对应（S7）；POST 统一 X-CSRF-Token（csrfToken 内存态，R-02 不落 localStorage）；拦截器分流 AUTH_001~014 |
| F04 页面组件 | [x] | src/views/account-auth/**（7 页面 + 5 局部组件）+ src/layouts/MainLayout.vue + src/views/common/403.vue | 见下方页面清单 |
| F05 状态 | [x] | src/stores/auth.ts | authStore（currentUser/csrfToken/initialized）跨页面共享；页面内状态不进 Pinia |
| F06 路由 | [x] | src/router/index.ts | 7 路由懒加载 + meta（guestOnly/requiresAuth/roles/title）；守卫顺序 initCheck（缓存）→ sessionCurrent 探测 → roles 校验 → 403 |
| F07 合规检查 | [x] | — | frontend-rules §6 F-01~F-06 扫描全过；`npm run build`（vue-tsc --noEmit && vite build，cwd=frontend/）全绿 |

## 页面清单（7 页面 = admin PageSpec v1.1 第 9 节口径）

| 页面 | 路由 | 视图文件 | readonly 差异（负空间落地） |
|------|------|---------|---------------------------|
| init-wizard | /init-wizard | views/account-auth/init-wizard/index.vue | 公共页复用（readonly 文档第 5 节） |
| login | /login | views/account-auth/login/index.vue | 公共页复用；AUTH_007 二步式/AUTH_004 倒计时 |
| 框架布局 | / | layouts/MainLayout.vue | 菜单同四项，无管理动作入口 |
| user-list | /users | views/account-auth/user-list/index.vue | 无「新增用户」工具栏按钮；无操作列（重置密码/删除整体隐藏） |
| session-list | /sessions | views/account-auth/session-list/index.vue | 无「强制下线」操作列；isCurrent 标记列保留 |
| audit-log-list | /audit-logs | views/account-auth/audit-log-list/index.vue | 无「导出 CSV」按钮；详情 JSON 弹窗保留 |
| profile-self | /profile | views/account-auth/profile/index.vue | 公共页复用（自助凭证操作不受变更禁令限制） |

局部组件：user-list/components/{UserCreateModal,ResetPasswordModal}.vue、audit-log-list/components/AuditDetailModal.vue、profile/components/{TotpBindModal,TotpDisableModal}.vue。

## 已声明的实现偏差（诚实对应 API，不虚构接口）

1. **用户名失焦查重（AUTH_011）**：PageSpec 4.1 新增用户「失焦查重提示 AUTH_011」——API 无 check 端点（S7 18 接口无查重），AUTH_011 仅在 userCreate 提交时返回 → 落地为提交失败后回填字段级错误（不虚构查询接口，同 PageSpec 4.1「诚实对应接口」先例）。
2. **会话来源列 UA 悬浮（4.2）**：PageSpec 要求 sourceIp 列 UA NTooltip，但 api 4.2.4 list items 无 userAgent 字段（DDL 有列、接口不下发）→ 仅展示 sourceIp，不加悬浮。
3. **profile 绑定时间（5.3 已启用态）**：任何接口均不下发 confirmedAt → 已启用态仅展示 NTag，不展示绑定时间；totpEnabled 状态经 userList（admin+readonly 可见）匹配自身 id 获取。
4. **分页字段名**：frontend-rules §3 模板为 records/pageNum，api-account-auth.md 3.1 公共约定为 items/total + page/pageSize → 以 API 文档为准（types 单一来源，无两套字段名）。
5. **审计动作码中文释义**：api 3.4 常量表未给中文文案，enums.ts 的 AUDIT_ACTION_TEXT 为前端展示层生成（动作码值本身逐字对齐 15 常量）。

## 门禁记录

- `npm run build`（= vue-tsc --noEmit && vite build）：✅ 全绿（本文件 F07 行更新时点）
- frontend-rules §6 扫描：F-01~F-06 全过（命令与输出见交付 summary）

## Gate 2 FAIL 第 1 轮修复记录（2026-11-14，报告 05-reports/gate2-account-auth-2026-11-14.md）

| 项 | 修复 | 决策登记 |
|----|------|---------|
| E1（AL-005 错误码通道断裂） | 新增 `src/utils/errcode.ts` `normalizeCode()`：包络边界把后端数值 401NN（errcode/auth.go「AUTH_0NN→401NN」）归一为契约符号 `AUTH_0NN`，符号串原样透传；接入 `api/http.ts:147`（request）与 `api/auth.ts:154`（exportAuditLog）；全站 16 处符号比对**不动**（契约 §3.4 口径） | 前端采「双通道归一」而非改 16 处比对：① 契约文档为唯一事实源、禁改（§3.4 code 列=符号）；② 后端若按修复方向回归符号通道，前端零改动；③ 跨模块码 40400→NOT_FOUND、50000→INTERNAL 一并归一。⚠️ 后端侧「A-2 裁定」仍未在 workspace 登记——需后端 owner 处置（改发符号或正式修订契约），前端已两通道兼容 |
| E2（AL-003 审计清单键 PascalCase） | 新增 `src/utils/audit.ts`：`normalizeAuditItem/normalizeAuditListResult` 在 api 层把后端 AuditRecord PascalCase 键（含 ID/ObjectID 连续大写特例）归一为契约 camelCase；`api/auth.ts auditList` 接入；类型/页面字段保持契约单一来源 | 根因修复=后端补 camelCase json tag（超出前端范围）；前端容错器 camelCase 分支直通，后端修复后无感。首版 naive Pascal 转换漏 ID/ObjectID 两特例，被新增单测捕获后修正（PASCAL_ALIASES） |
| W2（profile 模板笔误） | `profile/index.vue:134` `bordered: false` → `:bordered="false"`（:131 同类已在首轮修复）；复核剩余 `bordered: false` 5 处均为 h() render 属性对象合法用法 | — |
| W1（前端 0 测试） | 补 vitest ^2.1.8 + `npm test` 脚本 + 4 个纯函数测试：`__tests__/{errcode,audit,format,totp}.test.ts` 共 19 用例全绿（`npx vitest run`：4 files / 19 tests passed） | E1/E2 适配器本身纳入断言（Gate 2 报告要求「按前端契约口径补断言」的前端份额）；后端侧断言盲区修复归 B7 |

自验（2026-11-14，cwd=frontend/）：`npx vitest run` 19/19 PASS；`npm run build` exit 0；grep 复核——`<n-tag[^>]*bordered:` 0 命中、`String(env.code)` 0 残留、`normalizeCode` 双边界接线、符号比对计数 19 处（含拦截器码集，全部 §3.4 符号口径）。

---

# monitoring 前端生成任务清单（F01~F07）

> PageSpec：02-detailed/interaction/{admin,readonly}/monitoring/monitoring.md（双视角 v1.0；readonly 与 admin 完全一致——零写接口使 ADR-018 差异面为空，无负空间、无禁用分支）
> 类型对齐：02-detailed/api/api-monitoring.md v1.0（唯一事实源）
> 复用 account-auth/panel-core 既有结构追加（api 层/包络/守卫/菜单下发不另起炉灶）。

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | 本文件 | 页面类型 hybrid×2：监控概览（Card A 系统信息 + Card B 实时快照 + Card C TOP 进程，路由 /monitoring）+ 历史趋势（控件条 + echarts 折线，路由 /monitoring/history）；无列表页/无表单页/无 operList（PageSpec 第 4/5 节诚实声明）；4 Action 全 GET 只读 |
| F02 类型定义 | [x] | src/types/monitoring.ts + enums.ts 追加 metric_* 三字典 + utils/format.ts 追加 formatBytes/formatBps/formatUptime | D-08：采集失败字段 null（组与叶子均可空）；processes 单项可空性初版误判为非空 → Gate 2 E1 修正为 cpuPercent/memBytes number|null（见下方修复记录）；D-03 series 统一形状；D-02 单位格式化前端落法（bps/bytes 1024 进制 1 位小数、uptime ≥2 级粒度） |
| F03 api 层 | [x] | src/api/monitoring.ts | 4 Action 一一对应（S7）：metricsSnapshot/metricsHistory/processesTop/systemInfo；scope 仅 dimension=cpu 时携带（D-04） |
| F04 页面组件 | [x] | src/views/monitoring/{index.vue, history/index.vue} + components/{SystemInfoCard,SnapshotCard,ProcessesCard,TrendChart}.vue | 概览横幅（degraded NAlert/滞后连接中断 orange NTag/MON_004 初始化中空态）；快照 3s 整卡直更（echarts 不用于快照区）；TOP 表 ≤10 行无操作列；趋势 connectNulls=false 断线表缺失、partial orange NTag、startTime 起点灰字、空态 NEmpty；echarts 6 为 PageSpec §1 给定选型（idea.md §5.3） |
| F05 状态 | [x] | src/stores/monitoring.ts | PageSpec §1 声明 monitorStore（latestSnapshot/trendData/trendParams/systemInfo/pollTimers）；轮询纪律 D-01：快照 3s（滞后阈值 6s=2×采样）/系统信息 60s/趋势按需无自动轮询；document.hidden 暂停 + 恢复可见立即拉取；页面 onUnmounted 调 stopRealtimePolling 清全部定时器与监听 |
| F06 路由 | [x] | src/router/index.ts 追加 2 路由 + vite.config.ts /monitoring proxy + MainLayout MENU_ICONS 追加 pulse | 懒加载 + meta.title；requiresAuth 继承布局路由（两角色无 roles 限制）；菜单项由后端 ModuleMenuRegistry 下发（框架边界归 panel-core，本模块不硬编码菜单） |
| F07 合规检查 | [x] | — | frontend-rules §6 F-01~F-05 扫描 0 命中 + 定时器/图表实例配对清理核验；`npm run build`（vue-tsc --noEmit && vite build，cwd=frontend/）exit 0（7.94s）；`npx vitest run` 33/33（新增 format 用例 14 条） |

## 已声明的实现决策（依据 PageSpec/API，不虚构）

1. **processesTop 不入默认轮询**（PageSpec 第 2 节）：概览页 TOP 表随快照同源同响应刷新；api 层保留 `processesTop()` 独立契约函数供仪表盘/后续页面单取，概览页不调用。
2. **echarts 依赖新增**：package.json 无 echarts → `npm install echarts`（^6.1.0）真实执行；为 PageSpec §1 组件体系给定选型（idea.md §5.3），非虚构。
3. **MON_001~003 兜底提示落 store 错误态 + 页面 watch 提示**：store 无 Message 上下文（useMessage 须在 Provider 内 setup 调用），故 trendError 由 history 页 watch 后 useMessage 提示，避免双提示（http 拦截器不含 MON 码集）。
4. **图表主题联动**：TrendChart 取 `useThemeVars()`（n-config-provider 主题对象，明暗随 Naive 全局主题）；echarts.init 第二参注入 `{ backgroundColor: 'transparent', textStyle: { color: textColorBase } }` 主题对象——echarts v6 ESM 入口不内置 'dark' 主题名，故弃初版 matchMedia+'dark' 方案改主题对象注入，背景透明叠加卡片；resize 监听与实例 dispose 在 onUnmounted 配对清理。（初版 matchMedia 方案已被替换，本行为终态登记 2026-11-14 重派发复验轮）
5. **菜单图标映射**：MainLayout MENU_ICONS 追加 `pulse`（PulseOutline）；monitoring 菜单项由后端 ModuleMenuRegistry 登记（后端模块 todo），未登记前图标映射就绪、未知名兜底 AppsOutline 逻辑不变。

## 门禁记录

- `npm run build`（= vue-tsc --noEmit && vite build，cwd=frontend/）：✅ exit 0（2026-11-14，7.94s；TrendChart 改 echarts/core 按需注册后 history 懒加载块 1130.70 kB→517.99 kB、gzip 380.98→177.51）
- `npx vitest run`：✅ 4 files / 33 tests passed（含新增 formatBytes/formatBps/formatPercent/formatLoad/formatUptime 14 用例；初跑 1 失败——formatUptime 不足 1 分钟退化秒级后同步修正断言）
- frontend-rules §6 扫描：F-01~F-05 全部 0 命中；monitoring views 硬编码 hex 0 命中、定时器 0 命中（集中 stores/monitoring.ts，clearInterval/removeEventListener/dispose 配对，页面 onUnmounted 调 stopRealtimePolling）

## Gate 2 FAIL 第 1 轮修复记录（2026-11-14，报告 05-reports/gate2-monitoring-2026-11-14.md）

| 项 | 修复 | 决策登记 |
|----|------|---------|
| E1（AL-003 processes 可空性断裂，FAIL 主因） | types/monitoring.ts `ProcessItem.cpuPercent/memBytes` → `number \| null`（对齐 backend internal/service/monitoring/types.go:17-19 `*float64/*uint64`——null=读取失败或无基线，sampler 新进程首轮必 null 常态可达；文件头与接口注释同步纠正）；ProcessesCard 两列 render 改 `formatPercent(row.cpuPercent)`/`formatBytes(row.memBytes)`（null → '—'，守卫内建于格式化器且有既有单测覆盖）——null 触发 TypeError 致 TOP 表整卡渲染崩溃的路径结构性消除 | 采用报告修复建议 a（前端补可空 + render 守卫）；formatBytes 原本 null 安全，崩溃点仅 cpuPercent.toFixed(1)，统一改走 formatPercent 保持口径一致（1 位小数 + %） |
| E2（磁盘进度条恒满格） | SnapshotCard 磁盘行重构为视图模型 `DiskRowView{mount, percent, usageText}`：percent=`usagePercent(used, total)`（utils/format.ts 新增纯函数：used/total×100 1 位小数；任一缺失或 total≤0 → null 不渲染进度条），usageText 保持原「used / total」字节数文本不变 | 修复前 diskPercent 直接返回 usedBytes 字节数作 n-progress percentage（期望 0-100）→ 恒满格；新增 4 组 usagePercent 单测拦截该类回归（含「GiB 级 used 不再恒 100」回归用例） |
| 随附（非报告项） | MainLayout MENU_ICONS 补 `trend: TrendingUpOutline`——backend main.go:137 monitoring-history 菜单登记 `Icon: "trend"`，原前端无此映射走 AppsOutline 兜底；`pulse` 映射与 backend main.go:134 登记名一致无需改 | 图标名为 ModuleMenuRegistry 登记字符串、前端维护映射（MainLayout 既有约定）；未登记名兜底逻辑不变 |

自验（2026-11-14，cwd=frontend/）：`npm run build`（vue-tsc --noEmit && vite build）exit 0（7.78s）；`npx vitest run` 4 files / 37 tests 全过（+usagePercent 4 用例）；grep——`cpuPercent.toFixed` 无守卫残留 0、SnapshotCard `diskPercent` 残留 0、F-01~F-05 全 0 命中、pulse+trend 图标映射 2/2。

W1/W2 维持报告原判（WARN 非本轮 FAIL 修复项）：views/monitoring 组件与 monitorStore 仍无组件级挂载测试（@vue/test-utils 未引入——E1 类回归改以类型收窄 + 纯函数单测拦截，组件挂载测试基础设施待后续裁定）；src/components 目录缺席（account-auth Gate 2 W4 同判）。

## 重派发复验轮（2026-11-14）

对 PageSpec（admin/readonly v1.0）+ api-monitoring.md v1.0 逐文件重核 F01~F06 全符：4 Action 一一对应（scope 仅 cpu 携带 D-04）、2 页面/4 组件（横幅三态/控件条条件显隐/partial+startTime 清零边界/connectNulls=false/空态 NEmpty）、monitorStore 轮询纪律（3s/60s/按需 + hidden 暂停 + onUnmounted 清理）、2 路由懒加载 + meta.title、enums 三字典取值与 04-business-enum 定稿逐字一致、readonly 全等无负空间（无 role 分支代码）。门禁实跑：F-01~F-05 grep 全 0 命中、monitoring views 定时器 0 命中（store 内 clearInterval/removeEventListener + TrendChart dispose 配对）、`npm run build`（vue-tsc --noEmit && vite build）exit 0（26.75s）、`npx vitest run` 6 files/51 tests 全过无回归。随附修正：本节决策 #4 表述更新为终态（useThemeVars 主题对象注入，弃 matchMedia+'dark' 初版方案——与 TrendChart.vue 现实现一致）。


# service-mgmt 前端生成任务清单（F01~F07）

> PageSpec：02-detailed/interaction/{admin,readonly}/service-mgmt/service-mgmt.md（admin v1.0 + readonly 子集 v1.0；readonly 同路由同组件按角色渲染子集——操作列整列不渲染、自启恒 NTag，ADR-018）
> 类型对齐：02-detailed/api/api-service-mgmt.md v1.0（唯一事实源）
> 复用既有结构追加（http 拦截器/enums 字典源/守卫/菜单下发不另起炉灶）。

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | 本文件 | 页面类型 config×1（/services 列表页 + 属性 Drawer 480px）；7 Action（2 GET admin+readonly + 5 POST admin+CSRF）；无表单页（PageSpec 第 5 节 N/A：零持久化无新增/编辑语义）；状态过滤/名称搜索为查询条件非表单 |
| F02 类型定义 | [x] | src/types/service.ts + enums.ts 追加 service_active_state/service_enabled_state/unit_type | enabledState/subState/loadState 透传 string（D-04/⚠️A14，非两态灰字原值降级走 dictItem 兜底）；activeState 为三态枚举；SVC_ERROR_TEXT 8 码集中映射（001/002/004/005=「参数非法」兜底，PageSpec 第 1 节）；isServiceActiveState 三态收窄（SVC_007 data.activeState 透传入行前判定） |
| F03 api 层 | [x] | src/api/service.ts | 7 Action 一一对应（S7）；函数名=Action 名；state 多值逗号拼接 query（api list 契约）；5 POST 经 http.ts 统一注入 X-CSRF-Token |
| F04 页面组件 | [x] | src/views/service-mgmt/index.vue + components/UnitDetailDrawer.vue | 工具条（NSelect multiple + NInput 防抖 300ms + 刷新 loading 防抖）；表格 7 列（名称 link fixed:left/类型 dict/运行状态 colorTag/状态细分透传/自启 NSwitch·NTag 复合/操作列 admin only fixed:right）；启停按钮显隐=canOperate 权威布尔 + activeState 呈现层优化；停止/重启 NPopconfirm（PageSpec 原文文案）；SVC_007 结果 Modal（reason+实际终态 Tag）；SVC_006 warning；SVC_003 warning+自动重拉；SVC_008 页面横幅+重试、表格不渲染（I-01）；空态 NEmpty「未匹配到服务」；共 N 个 unit + generatedAt 本地时区灰字；Drawer 480px 9 字段单区块 NDescriptions、头部刷新图标、SVC_003 NEmpty/SVC_008 NAlert、description/loadState null→「—」、无操作按钮 |
| F05 状态 | [x] | src/stores/service.ts | PageSpec §1 serviceStore：units/total/generatedAt/listParams/unitDetail/inFlightSet（含 Drawer 态）；无轮询定时器（D-03 手动+操作驱动，本 store 不持定时器）；动作成功 applySnapshot 行级直更 + generatedAt=响应时刻（不整表重拉）；NSwitch 回弹到响应值（不信任乐观更新）；页面卸载 resetView 清 Drawer/inFlight；迟到 detail 响应不写入已关闭 Drawer |
| F06 路由 | [x] | src/router/index.ts 追加 /services + vite.config.ts /services proxy + MainLayout MENU_ICONS 追加 server | requiresAuth 继承布局路由（admin+readonly 同路由，PageSpec 第 7 节）；菜单项由后端 ModuleMenuRegistry 下发（后端 todo，暂按 server 预置 ServerOutline 映射，未登记名兜底 AppsOutline 零影响） |
| F07 合规检查 | [x] | — | frontend-rules §6 F-01~F-05 扫描 0 命中（src/components 目录不存在警告=account-auth Gate 2 W4 既有状态，src/views 0 命中）；唯一 setTimeout（搜索防抖）onUnmounted 配对清理；`npm run build`（vue-tsc --noEmit && vite build，cwd=frontend/）exit 0（7.98s，service-mgmt chunk 29.50 kB）；`npx vitest run` 4 files/37 tests 全过无回归 |

## 已声明的实现决策（依据 PageSpec/API，不虚构）

1. **函数名=Action 名**（unitList/unitDetail/unitStart/…）：与 PageSpec 第 2 节 S7 映射逐字对应（monitoring 先例），不用 frontend-rules §3 通用 list/get 动词模板——Action 名即契约标识。
2. **SVC_008 动作路径归一页面横幅**：PageSpec 第 1 节将 SVC_008 定义为「页面级错误横幅+重试（不显示过期数据 I-01）」且 api 3.4 声明「列表/属性/动作共前置依赖」→ 动作返回 SVC_008 时同样 markListUnavailable（横幅+清空表格），不另行 toast。
3. **AUTH_008 全局文案**：readonly 越界（正常 UI 不可达）走全局拦截器既有文案（types/auth.ts AUTH_008「权限不足：只读角色禁止变更操作」）；PageSpec 模块级文案「…禁止服务操作」为同一码族的全局分流口径，不为本模块单开分支。
4. **readonly 子集渲染策略**：同路由同组件（readonly PageSpec 第 7 节），操作列整列不渲染（`if (authStore.isAdmin)` 才 push，非禁用置灰）、自启列恒 NTag（`isAdmin && canToggleAutostart` 才渲染 NSwitch）、scrollX 随角色收缩（970/750）。
5. **store 无 Message 上下文**（monitoring 先例）：SVC_002 兜底文案经 listBizError 状态由页面 watch 后 useMessage 提示；SVC_003/006/007/008 在页面 handleActionError 分流（store 不 toast，避免双提示——http 拦截器不含 SVC 码集）。
6. **菜单图标预置映射**：后端 service-mgmt 模块 todo，ModuleMenuRegistry 登记名未定 → MainLayout 预置 `server: ServerOutline`（backend main.go 落定登记名后对齐或自然兜底 AppsOutline，零影响）。
7. **loadList 重入守卫**：listLoading 期间的新触发被跳过（刷新按钮 loading 防抖同源；monitoring trendLoading 同先例）；参数变更引发的漏拉由下一次触发补偿，不影响最终一致性。

## 门禁记录

- `npm run build`（= vue-tsc --noEmit && vite build，cwd=frontend/）：✅ exit 0（2026-11-14，7.98s；500kB chunk 警告为既有 monitoring history echarts 块，非本模块产物）
- `npx vitest run`：✅ 4 files / 37 tests passed（无回归；本模块无新增纯函数——dictItem 兜底逻辑为既有已测函数复用）
- frontend-rules §6 扫描：F-01~F-05 全 0 命中；service-mgmt views 定时器 1 处（搜索防抖 setTimeout）onUnmounted 配对清理核验（index.vue:316-318）

## 门控第 1 轮 FAIL 修复记录（2026-11-14，编译门控 npm run build exit=2）

| 项 | 修复 | 根因登记 |
|----|------|---------|
| TS2339（UnitDetailDrawer.vue:44 `header-extra`） | n-drawer-content 改用 `#header` 插槽自绘「标题 + 刷新按钮」行（closable 关闭图标由组件独立渲染；naive-ui DrawerContent 插槽面仅 header/default/footer，DrawerContent.mjs:65-81） | 首轮 build 假绿根因：`vue-tsc --noEmit && vite build` 中 vue-tsc 先行、components.d.ts（unplugin-vue-components 生成）尚未登记 NDrawerContent 真实插槽类型 → 按宽松类型通过；门控复跑时 dts 已刷新暴露 TS2339。防复发：修复验证跑两轮（build exit 0 后再 `npm run typecheck` exit 0，覆盖 dts 再生成后的第二遍） |

自验（2026-11-14，cwd=frontend/）：`npm run build` exit 0（8.10s）；构建后二次 `npm run typecheck` exit 0；`npx vitest run` 37/37 无回归。


# file-manager 前端生成任务清单（F01~F07）

> PageSpec：02-detailed/interaction/{admin,readonly}/file-manager/file-manager.md（admin v1.1 + readonly v1.1；readonly 为 admin 子集——同路由同组件按角色渲染，20 个 ✗ 接口负空间逐项对应，ADR-018）
> 类型对齐：02-detailed/api/api-file-manager.md v1.0（唯一事实源，22 接口）
> 复用既有结构追加（http 拦截器/enums 字典源/守卫/菜单下发不另起炉灶）。

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | 本文件 | 页面类型 config×2（files 列表 /files + trash 回收站 /files/trash）+ code×1（edit 在线编辑 /files/edit，Monaco）；22 Action（6 GET + 16 POST admin+CSRF）；readonly 子集 2 读 Action + 20 负空间 |
| F02 类型定义 | [x] | src/types/file.ts + enums.ts 追加 file_type/archive_format | 投影条目 8 字段（4.2.1）/trash 六键（4.1.1，id 不渲染）/22 接口 data 形状逐一对齐；局部常量（sort/order/onConflict/回收站两值/CreateEntryType/5MiB 阈值）按 PageSpec 第 3 节归 types/file.ts 非池枚举；FILE_ERROR_TEXT 15 码集中映射（第 1 节）+ isConflictList/scopeReason unknown 收窄器 |
| F03 api 层 | [x] | src/api/file.ts + http.ts 追加 postForm/downloadFile | 22 Action 一一对应（S7，函数名=Action 名）；upload/chunk 走 multipart（postForm，不设 Content-Type 由浏览器带 boundary）、download 走流式（downloadFile：JSON 错误体=开流前校验失败走包络通道 D-16，成功 Blob+Content-Disposition 文件名）；http.ts 重构出 unwrapEnvelope 共用解包 |
| F04 页面组件 | [x] | src/views/file-manager/**（3 页面 + 9 局部组件 + icons.ts/errors.ts） | files：工具条（面包屑/上级/排序/视图切换/admin 上传·新建·压缩·路径边界/刷新）+ 表格 8 列（选择/名称图标链接/类型/大小/权限/属主/mtime/操作 320 fixed:right）+ 图标视图 NGrid 卡片 + 9 Dialog（新建/重命名/移动·解压内嵌 DirBrowser/权限九宫格/属主/压缩/路径边界/冲突决策共用）+ 上传管线双分支（直传≤5MiB/分块三段式 NProgress）+ 拖拽放置（admin 才注册监听）+ 批量删除逐行循环单一确认；trash：原路径只读/两值类型/快照大小/删除人/删除时间/还原（冲突无 skip）+ 清空 NModal 强警告空站禁用 + 无 generatedAt 不虚构；edit：Monaco 动态 import + 扩展名语言局部映射 + Ctrl/Cmd+S 双通道 + dirty 路由/beforeunload 双拦截 + savedMeta 直更 + readonly 组件内兜底跳回 |
| F05 状态 | [x] | src/stores/{file,trash,editor}.ts | PageSpec §1 三 store：fileStore（currentPath/resolvedPath/entries/generatedAt/viewMode/sortParams/inFlightSet/selection/目录选择器态）+ trashStore（items/total/inFlightSet）+ editorStore（path/content/dirty/savedMeta/loadError）；刷新纪律 D-03 无轮询（内容类 loadList 重拉、chmod/chown applyMetaPatch 行直更）；FILE_002 scopeError 横幅 + FILE_012 回受管根防死循环 |
| F06 路由 | [x] | src/router/index.ts 追加 3 路由 + vite.config.ts /files proxy + MainLayout 菜单图标 | /files、/files/trash、/files/edit（requiresAuth 继承布局路由，两角色同路由组件内子集渲染）；edit query path 缺失组件内返回列表 + readonly 兜底跳回（readonly PageSpec 第 7 节）；菜单 folder/trash 预置图标映射（后端 ModuleMenuRegistry todo，未登记名兜底 AppsOutline） |
| F07 合规检查 | [x] | — | frontend-rules §6 F-01~F-05 扫描全 0 命中 + hex 0 + 本模块定时器 0（无轮询 D-03；edit 页监听器 onUnmounted 配对）；`npm run build`（vue-tsc --noEmit && vite build，cwd=frontend/）exit 0（29.15s）+ 构建后二次 `npm run typecheck` exit 0 + `npx vitest run` 37/37 无回归 |

## 已声明的实现决策（依据 PageSpec/API，不虚构）

1. **初始浏览省略 path 参数（''=受管根）——A-F20 已裁定**：readonly 无 path-scope/get 权（api 3.3 ✗）、无从预知受管根，缺省浏览只能由服务端解析。Gate 2 第 1 轮 E1 后端落定 A-F20（projector.go 缺省 path=guard RootPath，宽容缺省不升版 api 契约，后端已补 TestListDirDefaultPathIsRoot）；前端侧补 store 回归测试（root-default 请求 + data.path 首屏渲染 + rootPath 捕获，src/stores/__tests__/file.test.ts）。**同族修复**：后端仅 entry/list 有缺省语义——写操作（upload/create/move/unarchive 的 dir/targetDir）空串即 FILE_001，原实现在受管根下恰发空串；落法=root-default 响应 data.path 捕获为 rootPath 并将 currentPath/pickerPath 规范化为具体绝对路径，写寻址一律走 store.writeDir()（rootPath ?? '/' 兜底，越界由服务端 FILE_002 拦截）；pathScope 更改后 invalidateRoot 由下次 root-default 重解。
2. **monaco-editor ^0.57.0 真实安装**（npm install 实跑；PageSpec §1 给定选型）。0.57 根入口（esm/vs/index.js）为 worker-free 形态——语言定义为懒加载 monarch 词法（languages/definitions/*），编辑器全程主线程运行，无需 MonacoEnvironment/worker 通道（首轮按旧版 ?worker 五件套装配被 Rollup exports 映射拒绝，改根入口直入后消除）；Monaco 经动态 import 懒加载（独立 chunk ~4.1MB gzip 1.07MB，仅 /files/edit 触达，readonly 永不加载）。
3. **图标视图行操作承载**：PageSpec 4.2「操作经选中后工具栏，与列表视图同一 Action 集」——落法=卡片「操作」NDropdown 菜单（同一 rowActions 单一来源）+ 复选框承载压缩/批量删除；图标视图删除确认走 useDialog().warning（NDropdown 项无法内嵌 NPopconfirm），确认文案与列表视图逐字一致（R-17 轻确认口径不变）。
4. **面包屑根段标签「受管根」**：root-default 响应后 rootPath 已知（首次加载捕获），根段渲染为「受管根」标签（点击=root-default 重回根）而非裸路径。
5. **FILE_005 conflicts 载荷形状**：api 逐场景声明 upload=[{name}]（4.2.4）、restore=[{path}]（4.1.4），move/unarchive 仅声明 data.conflicts[] 未逐字段——统一 ConflictEntry `{name?, path?}` + conflictLabel 展示器（path ?? name），不虚构必填键。
6. **entryDownload 在 api 层触发浏览器保存**（blob→a[download]→revoke）：与 22 Action 函数形统一为页面单一调用点（PageSpec 4.3「window 触发流下载」）。
7. **AUTH_008 全局文案**：readonly 越界（正常 UI 不可达——本模块 20 负空间入口全不渲染）走既有全局拦截器文案，不为本模块单开分支（service-mgmt 决策 3 同口径）。
8. **trash 还原后原目录列表刷新**：files 页每次挂载即重拉（D-03 进入页面行），restore 成功后无需跨页通知——/files 重新进入时自然取新（无 keep-alive）。
9. **trash/list data.warning 消费（W1 修复）**：后端 A-F11 增补孤儿对账标注（完整中文文案，omitempty）——types/file.ts TrashListData 声明 `warning?: string`，trashStore.listWarning 捕获，trash 页 NAlert warning 直接呈现服务端文案（不二次改写）。

## 门禁记录

- `npm run build`（= vue-tsc --noEmit && vite build，cwd=frontend/）：✅ exit 0（2026-11-14，29.15s；monaco 懒加载 chunk 4119.32 kB/gzip 1066.30 kB 仅 edit 路由触达；500kB 警告另含既有 monitoring history echarts 块）
- 构建后二次 `npm run typecheck`：✅ exit 0（components.d.ts 再生成后复验——service-mgmt TS2339 教训防复发）
- `npx vitest run`：✅ 4 files / 37 tests passed（无回归；本模块无新增纯函数——冲突收窄/文案映射为内联逻辑，G-04 类 grep 全过）
- frontend-rules §6 扫描：F-01~F-05 全 0 命中；file-manager views hex 0 命中（图标色用 CSS 命名色 cornflowerblue/mediumpurple/crimson）；定时器 0 命中（无轮询；edit 页 keydown/beforeunload/media 监听 onUnmounted 配对清理）
- 修复过程两轮编译门控：①首轮 vue-tsc 10 错（.vue 类型导入缺扩展名 ×4、BracesOutline 不存在、FileEntryType 导错源、级联 implicit any ×4）→ 全修复；②vite build monaco ?worker 子路径被包 exports 映射拒绝 → 改根入口动态 import（决策 2）

## Gate 2 FAIL 第 1 轮修复记录（2026-11-14，报告 05-reports/gate2-file-manager-2026-11-14.md）

| 项 | 修复 | 决策登记 |
|----|------|---------|
| E1（阻断：初始浏览空 path → 后端 FILE_001） | 修复主体在后端 A-F20（projector.go 缺省 path=受管根，宽容缺省不升版 api 契约，backend/tasks.md:337/391 + TestListDirDefaultPathIsRoot 回归）。前端侧按报告「补双侧用例」落三件：① 回归测试 src/stores/__tests__/file.test.ts——root-default 请求形状（path: undefined + name/asc）、data.path 首屏渲染（resolvedPath）、currentPath/rootPath 规范化断言；② 同族修复（报告未及、复测发现）：后端仅 entry/list 有缺省语义，写操作 dir/targetDir 空串即 FILE_001——原实现受管根下 upload/create/move/unarchive 恰发空串；落法=root-default 响应 data.path 捕获 rootPath + currentPath/pickerPath 规范化 + store.writeDir() 统一写寻址 + Move/Unarchive 确认钮在 picker 规范化前禁用 + pathScope 更改 invalidateRoot；③ 决策 1 与 api/file.ts EntryListQuery 注释改引 A-F20 裁定 | 后端选「缺省=受管根」而非 api 升版（A-F20 登记原文：readonly 无从预知受管根，缺省浏览只能由服务端解析）；前端写寻址不虚构「前端可知根」——rootPath 恒来自服务端响应 |
| W1（trash warning 未消费） | types/file.ts TrashListData + `warning?: string`（A-F11 omitempty）；trashStore.listWarning 捕获；trash 页工具栏下 NAlert warning 呈现服务端完整文案；trash.test.ts 2 用例（非空捕获/omitempty 归位 null） | 服务端文案为完整句子（「N 条记录因回收站内容缺失已剔除（可能被面板外改动）」）——前端直呈不改写 |
| W2（views+stores 0 vitest，部分处置） | 新增 2 个 store 测试文件 11 用例：fileStore 7（E1 回归 6 + picker 规范化 1）+ trashStore 4（W1 2 + 在途互斥/错误静默 2）；view 组件挂载测试基础设施（@vue/test-utils）仍缺席——沿用 monitoring/service-mgmt W1 同判（WARN 维持，组件级回归以类型收窄+store 单测拦截） | store 层为 E1/W1 修复的落点，测试随修复走；组件挂载测试待后续裁定 |
| 随附（测试捕获的既有 bug） | fileStore FILE_012 回根递归重拉入口复位 listBizError 致 warning 被吞（页面 watch 见 null）——递归完成后回填消息（stores/file.ts loadList FILE_012 分支） | 由 file.test.ts「FILE_012 → 回受管根重拉」用例捕获后修复（初跑 1 失败→修复→48/48） |
| W3（src/components 缺席） | 维持（account-auth Gate 2 W4 / monitoring W2 / service-mgmt INFO 先例——本模块无跨页面复用组件诉求，局部组件归 views/file-manager/components/） | — |

自验（2026-11-14，cwd=frontend/）：`npm run build`（vue-tsc --noEmit && vite build）exit 0（24.33s）；构建后二次 `npm run typecheck` exit 0；`npx vitest run` 6 files / 48 tests 全过（37 既有 + 11 新增）；frontend-rules §6 F-01~F-05 + hex 复扫全 0 命中。


# site-mgmt 前端生成任务清单（F01~F07）

> PageSpec：02-detailed/interaction/{admin,readonly}/site-mgmt/site-mgmt.md（admin v1.0 + readonly v1.0；readonly 同路由同组件按角色渲染子集——14 个写/编辑前置 Action 负空间，ADR-018/D0 口径）
> 类型对齐：02-detailed/api/api-site-mgmt.md v1.0（唯一事实源，18 接口）
> 复用既有结构追加（http 拦截器/enums 字典源/守卫/菜单下发不另起炉灶）。

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | 本文件 | 页面类型 hybrid×1（/sites site-list 列表 + 详情 Drawer 6 Card 含日志 Tab）+ config×1（/certificates cert-list）+ code×1（/sites/:siteId/source Monaco 源码编辑）；18 Action（4 GET 两角色 + 12 POST + 2 GET admin 专属：siteSource/phpPoolsList）；readonly 负空间 14（工具栏/操作列整列不渲染、Drawer 全只读 + 日志刷新、source 路由 roles 守卫 → 403） |
| F02 类型定义 | [x] | src/types/site.ts + enums.ts 追加 6 字典 + 13 审计动作码 | 投影条目 12 字段/list envelopes（nginxAvailable+duplicates[]+generatedAt）/detail（locations+rawBlocks）/create·update·proxy·source·source-save·toggle·logTail·nginxReload·phpPools/cert 全形状逐一对齐 api 4.1.4/4.2.4；create req listen=string、update req listen=string[]（api 契约原样不归一）；SITE_ERROR_TEXT 14 码 + CERT_ERROR_TEXT 7 码集中映射（PageSpec 第 1 节）+ isSiteRollbackData/isSiteStaleData/isCertSitesData/fieldOfString unknown 收窄器；certId?/certStatus? 可选（D-11 未纳管引用缺失=「未纳管」orange 推导依据） |
| F03 api 层 | [x] | src/api/site.ts | 18 Action 一一对应（S7，函数名=Action 名）；4 GET 两角色 + 2 GET admin + 12 POST（http.ts 统一注入 X-CSRF-Token） |
| F04 页面组件 | [x] | src/views/site-mgmt/**（3 页面 + 8 局部组件 + errors.ts） | 见下方页面/组件清单与实现决策 |
| F05 状态 | [x] | src/stores/site.ts | PageSpec §1 声明 sitesStore + certsStore（枚举常量 store 按第 3 节偏差声明落 types/enums.ts 常量源不建 dict store）；sitesStore 跨页面共享根因=cert-list 申请/部署弹窗站点数据源；刷新纪律 D-01 实时投影：手动+动作驱动无轮询，写成功 loadList() 重取实况（不信任乐观更新） |
| F06 路由 | [x] | src/router/index.ts 追加 3 路由 + vite.config.ts /sites proxy + MainLayout globe/lock 图标 | /sites、/certificates 两角色同路由（requiresAuth 继承布局路由）；/sites/:siteId/source meta.roles:['admin']（既有守卫第 4 步 → 403 边界页，⚠️A17/ADR-018）；siteId 含 `/`与`#`（D-02 路径#序号）——跳转方 encodeURIComponent、vue-router 解码 params 契约成立；菜单项由后端 ModuleMenuRegistry 下发（后端 todo，globe/lock 预置映射未登记名兜底 AppsOutline） |
| F07 合规检查 | [x] | — | frontend-rules §6 F-01~F-05 全 0 命中 + site-mgmt 定时器 0（无轮询；source 页 keydown/beforeunload/media 监听 onUnmounted 配对）+ hex 0（rgba 语义色）；`npm run build`（vue-tsc --noEmit && vite build，cwd=frontend/）exit 0（24.56s；site-mgmt chunk 66.92 kB gzip 20.82、certificates 17.57 kB gzip 6.69；500kB 警告为既有 monitoring history echarts 块与 monaco 块——source 页共享既有 monaco 懒加载 chunk，非新增独立副本）+ 构建后二次 `npm run typecheck` exit 0 + `npx vitest run` 6 files/51 tests 全过（48 既有 + formatTime 3 新增） |

## 页面/组件清单（admin PageSpec 第 9 节口径）

| 页面 | 路由 | 视图文件 | readonly 差异（负空间落地） |
|------|------|---------|---------------------------|
| site-list | /sites | views/site-mgmt/index.vue | 无工具栏管理按钮（新建站点/重载 nginx）；无操作列（启用停用/源码编辑/日志入口整列不渲染）；筛选/刷新/扫描时刻/Drawer 只读视图保留 |
| cert-list | /certificates | views/site-mgmt/certificates/index.vue | 无「申请证书」工具栏；无操作列（部署/解除/续期重试/删除整列不渲染）；renew_failed lastError 提示保留（排障观测口径） |
| site-source | /sites/:siteId/source | views/site-mgmt/source/index.vue | 路由 roles:['admin'] 守卫 → readonly 直达 403 边界页（不可达 Monaco） |

局部组件：components/{SiteCreateModal, SiteDetailDrawer, RollbackDiffModal}.vue、certificates/components/{CertRequestModal, CertDeployModal, CertUndeployModal, CertDetailModal}.vue、errors.ts（siteActionError 兜底分流）。RollbackDiffModal 为 SITE_003 全部配置写接口共用（列表启停/Drawer 编辑/新建/证书部署解除/source 保存 7 处消费）。

## 已声明的实现决策（依据 PageSpec/API，不虚构）

1. **工具栏/查询区拆分**：admin「工具栏」严格=admin only（新建站点/重载 nginx，readonly 整体隐藏）；generatedAt「扫描于 HH:mm:ss」+ 刷新按钮落查询区两角色可见（PageSpec 4.1 空态与全局提示节为全局列表行为非 admin 工具栏行；service-mgmt 刷新先例同构）。
2. **Monaco nginx 高亮落 ini 词法**：Monaco 无内置 nginx 语言，站点配置文件（.conf 指令/键值风格）用 ini 词法（file-manager edit .conf 同映射先例）；worker-free 根入口动态 import 复用既有 monaco chunk（仅 source 路由触达）。
3. **SITE_014 装载分支**：siteSource 装载即拒（API 不下发超限 content）→ warning「请下载后本地处理」+ 返回列表（file-manager edit 拒入先例）；保存路径前端预校验优先（TextEncoder UTF-8 字节数 >1MiB 不发请求）。
4. **SITE_004 后静默重取基线**（source 页）：内容已落盘（mtime 已变）但响应无新 baseMtime——不重取则下次保存必误报 SITE_010；静默 siteSource 对齐 baseMtime（内容一致时才覆盖基线，失败静默、由下次保存如实暴露）。
5. **证书列「未纳管」推导**：certRef 非空且 certId 缺失 → orange「未纳管」（D-11 实时推导值缺失语义）；certRef=null → gray「无引用」；纳管命中 → cert_status colorTag + certRef NTooltip。
6. **CERT_003「查看已有证书」引导**：existingCertId 在当前筛选清单命中才打开行内详情 Modal（数据源=行数据，不虚构详情请求），未命中提示清除筛选（不构造虚假行）。
7. **deploy/undeploy/retry/delete 错误兜底**：CERT_002 附 data.currentStatus dict 文案；CERT_005 → NModal 引用站点清单 +「去解除部署」直接打开解除弹窗（预选目标证书）；retry loading 用 message.loading(duration 0) + destroy 配对（终态同步 ≤120s，D-09 文案同申请弹窗）。
8. **续期重试按钮仅 renew_failed 行渲染**（PageSpec 4.2 operList 条件）；删除 NPopconfirm 文案按来源区分（acme 连带托管文件 / imported 不动源站文件，I-04/⚠️A16）。
9. **Drawer 日志 Card**：打开 Drawer 即拉 logTail（spec 4.4 日志 Card logTail 拉取口径）；Tab/行数切换即重拉；truncated → 「仅展示最近 N 行」；SITE_011 → NEmpty 如实空态（⚠️A15 回退链穷尽不虚构）；readonly 唯一可操作区=刷新按钮。
10. **sitesStore.loadList 竞态防抖**：listLoading 期间新触发跳过（service-mgmt 先例）；迟到 detail/log 响应不写入已切换/关闭的 Drawer（siteId/show 双守卫）。
11. **AUTH_008 全局文案**：readonly 越界（正常 UI 不可达——负空间入口全不渲染）走既有全局拦截器文案（service-mgmt 决策 3 同口径）。
12. **expiring_soon 整行橙色浅底**：rowClassName + scoped :deep 覆盖（n-data-table 行级样式通道）。

## 门禁记录

- `npm run build`（= vue-tsc --noEmit && vite build，cwd=frontend/）：✅ exit 0（2026-11-14，24.56s）
- 构建后二次 `npm run typecheck`：✅ exit 0（components.d.ts 再生成后复验——service-mgmt TS2339 教训防复发）
- `npx vitest run`：✅ 6 files / 51 tests passed（48 既有无回归 + formatTime 3 新增：null/'—'、非法串透传、本地 HH:mm:ss 形态）
- frontend-rules §6 扫描（2026-11-14 实跑）：F-01 0 命中（src 全部 .vue 含 script setup）、F-02 0 命中（全 src 无 : any/as any）、F-03 0 命中、F-04 0 命中、F-05 0 命中；site-mgmt views 定时器 0 命中（source 页监听器 onUnmounted 配对清理）；site-mgmt views 硬编码 hex 0 命中（rgba 语义色）
- 修复过程一轮编译门控：首轮 vue-tsc 2 错（site-mgmt/index.vue certCell 闭包内 row.certStatus/certRef 收窄丢失 → 局部 const 先行收窄）→ 修复后全绿


# panel-core 前端生成任务清单（F01~F07）

# panel-core 前端生成任务清单（F01~F07）

> PageSpec：02-detailed/interaction/{admin,readonly}/panel-core/panel-core.md（admin v1.0 + readonly v1.0；readonly 负空间 4 变更 Action + 更新检查触发从紧，ADR-018）
> 类型对齐：02-detailed/api/api-panel-core.md v1.0（唯一事实源，7 接口）
> 产物于前序轮生成（INDEX.md 2026-11-14 复验轮记录）；本节为 2026-11-14 重派发轮 F01~F07 全量复验登记（逐文件对 PageSpec 重核 + 门禁本轮实跑）。

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | 本文件 | 页面类型全 config×2（settings 路由 /settings 6 Card + about 路由 /about）；无列表页（PageSpec 第 4 节诚实声明：单例配置无台账）、无详情路由（第 6 节）；框架级职责（第 7 节）：侧边菜单 menuList 服务端下发（MainLayout）+ 首访 HTTPS 提示（settings 页横幅派生）+ 入口前缀透明（http.ts 相对路径 + 404 归 NOT_FOUND 不进业务分流） |
| F02 类型定义 | [x] | src/types/panel.ts + enums.ts（https_mode/listen_scope/panel_cert_source/config_effect_mode 4 字典 + 颜色方案） | detail 六分组（listen/entryPath/https/updateCheck/lang/session + pendingRestart）与 api 4.1.4 逐字段对齐；update 为部分字段集（listenAddress?: string \| null——scope≠custom 显式传 null 清残留，I-P02）；PANEL_001~006 文案集中 PANEL_ERROR_TEXT（第 1 节错误处理行逐字）；panel_cert 仅摘要（I-P06 key_pem 零下发）；session 透传字符串原样展示（格式契约未定义，W1 已知项） |
| F03 api 层 | [x] | src/api/panel.ts | 7 Action 一一对应（S7，函数名=Action 名）：configDetail/configUpdate/entryPathRegenerate/certUpload/menuList/versionGet/updateCheckRun；4 POST 走 http.ts 统一 X-CSRF-Token 注入；拦截器 PANEL_001~006 统一 toast + AUTH_008 边界文案 + AUTH_012 fields 逐字段提示（http.ts handleGlobalError） |
| F04 页面组件 | [x] | src/views/panel-core/**（settings/index.vue + 6 Card 组件 + about/index.vue） | 页面级横幅：pendingRestart warning（不可手动消除，D-P02）+ HTTP 明文 info（FR-07）；Card1 监听：scope 下拉/条件地址（I-P02 正则+PANEL_001 后端终审）/端口 1024..65535、角标「需重启」；Card2 安全入口：0→1 NModal 确认（风险文案）→成功路径大字 NModal+复制、1→0 NPopconfirm、regenerate NPopconfirm 警告、NCode 当前路径 readonly 全可见（ADR-018/FL 附录B）、角标「即时生效」；Card3 HTTPS：三态下拉+模式 hint、imported 才展开 PEM 导入区（私钥 password 输入承载遮罩态）、PANEL_003 切 imported 前置校验、self_signed 成功 toast、证书摘要（来源 colorTag/颁发者/有效期+30 天橙色临近）、keyPem 成功双清零回显（I-P06）；Card4 语言 zh-CN 单选项（I-P08）；Card5 会话只读透传无按钮（D-P08）；Card6 更新检查：开关 NPopconfirm 双文案、检查按钮 admin+开关开启双门控+loading（I-P05）、结果 tag（有新版本 blue/已是最新 green）、无自动重试（D-P09）；about：version 大字/gitCommit 截短 8 位/buildTime 本地时区/GPL-3.0+slogan，无检查更新入口（避免双入口）；readonly 负空间：4 Card 控件禁用、无保存/导入/重新生成/检查更新按钮、证书导入区不渲染（readonly 文档 5.1 六 Card 差异逐项落地） |
| F05 状态 | [x] | src/stores/panel.ts | PageSpec 第 1 节声明 panelStore：configDetail/configLoading/configError + menuItems/menuLoading/menuError + pendingRestart computed；每次变更成功统一 re-fetch（5.1 提交粒度决策）；布局挂载重拉菜单（换角色登录不残留，D-P07） |
| F06 路由 | [x] | src/router/index.ts（/settings、/about 挂 MainLayout children）+ vite.config.ts /panel proxy + MainLayout 菜单改服务端下发 | requiresAuth 继承布局路由（两角色无 roles 限制，PageSpec 第 7 节）；懒加载 + meta.title；守卫复用 account-auth 全局链（initCheck→sessionCurrent→roles），本模块无新增守卫（D-P11 全接口需会话） |
| F07 合规检查 | [x] | — | 本轮实跑（2026-11-14，cwd=frontend/）：frontend-rules §6 F-01~F-05 全 0 命中 + panel-core views 定时器 0（无轮询，R-09 无自动外呼）+ hex 0；`npm run build`（vue-tsc --noEmit && vite build）exit 0（32.56s；500kB 警告为既有 monaco/echarts 块非本模块产物）+ 构建后二次 `npm run typecheck` exit 0 + `npx vitest run` 6 files/51 tests 无回归 |

## 已声明的实现决策（依据 PageSpec/API，不虚构）

1. **私钥粘贴态遮罩**：Naive UI textarea 无遮罩能力 → 私钥 PEM 用 NInput type=password（show-password-on=click）承载「粘贴态遮罩」语义（HttpsCard 内注释登记）。
2. **session 透传值原样展示**：api D-P08 未定义 absoluteTimeout/idleTimeout 值格式（后端 A-P2 裁定=秒数整数）→ 前端 string 原样展示不换算（Gate 2 W1 已知项，类型两侧不一致待后续裁定，前端不单方面虚构格式）。
3. **菜单图标前端映射**：icon 为 ModuleMenuRegistry 登记字符串，MainLayout MENU_ICONS 维护映射、未知名兜底 AppsOutline（D-P07 前端不硬编码菜单结构，仅图标字形映射）。
4. **EntryPathGuard 404 语义**：未携带/错携带入口前缀 → 标准 404 无业务码（D-P03）→ http.ts 归 NOT_FOUND 通道提示，不进 PANEL_*/AUTH_* 分流（书签丢失前缀看到 404 属预期安全行为）。
5. **AUTH_008 全局文案**：readonly 越界走既有全局拦截器文案（types/auth.ts AUTH_008 含「只读角色禁止变更操作」ADR-018 口径），不为本模块单开分支。

## 门禁记录（2026-11-14 重派发复验轮实跑）

- frontend-rules §6 扫描：F-01 0 / F-02 0 / F-03 0 / F-04 0 / F-05 0 命中；panel-core views `setInterval|setTimeout` 0 命中（无轮询——R-09 外呼仅双门控手动触发）；panel-core views 硬编码 hex 0 命中
- `npm run build`（vue-tsc --noEmit && vite build）：✅ exit 0（32.56s；settings chunk 26.51 kB gzip 9.78、about 随 MainLayout 共 chunk；500kB 警告=既有 monaco 4119.32 kB 与 monitoring history 517.99 kB 块，非本模块产物）
- 构建后二次 `npm run typecheck`：✅ exit 0（components.d.ts 再生成后复验）
- `npx vitest run`：✅ 6 files / 51 tests passed（无回归；本模块无专属纯函数新增——PANEL_ERROR_TEXT/enums 常量为声明式映射）


# database-mgmt 前端生成任务清单（F01~F07）

> PageSpec：02-detailed/interaction/{admin,readonly}/database-mgmt/database-mgmt.md（admin v1.1 + readonly v1.1；readonly 同路由同组件按角色渲染子集——7 可见 Action + 16 负空间含 key Tab 不渲染，ADR-018/D0）
> 类型对齐：02-detailed/api/api-database-mgmt.md v1.1（唯一事实源，23 接口）
> 复用既有结构追加（http 拦截器/enums 字典源/守卫/菜单下发不另起炉灶）。

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | 本文件 | 页面类型 config×1（/databases 实例清单）+ hybrid×2（mysql-manage /databases/mysql/:instanceId 三 Tab[库/用户/观测]、redis-manage /databases/redis/:instanceId 三 Tab[info/慢日志/key]——key Tab admin 专属 readonly 不渲染）；23 Action（GET 10：readonly 可用 7 + admin 专属 3[databaseCharsets/redisKeyList/redisKeyTtl]；POST 13=admin+CSRF）；readonly 负空间 16 |
| F02 类型定义 | [x] | src/types/database.ts + enums.ts 追加 4 字典（db_engine/db_conn_mode/instance_conn_state/grant_level）+ 13 审计动作码 | 实例档案 11 字段（cred_cipher 零下发 I-02；version 可空如实呈现）/库·用户·授权投影/key·慢日志·进程列表/23 接口 req·data 形状逐一对齐 api v1.1；DBM_ERROR_TEXT 20 码 + dbmErrorText/reasonOf（DBM_003/012/013 附 data.reason）；MYSQL_STATUS_FIELD_TEXT（D-08 白名单 10 项）/REDIS_INFO_FIELD_TEXT 标签映射；DUMP_SIZE_LIMIT_BYTES=512MiB；redis 引擎紫色无 NTag 语义型 → render.ts rgba 语义色（site-mgmt 先例） |
| F03 api 层 | [x] | src/api/database.ts + http.ts 追加 postDownload（downloadFile 重构出共用 unwrapStream） | 23 Action 一一对应（S7，函数名=Action 名）：10 GET + 13 POST（统一 X-CSRF-Token）；backupExport=POST 文件流（双形态分流 D-06 + 浏览器保存 fallback `{db}.sql`）；backupImport=multipart（postForm：instanceId/database/file）；redisKeyList cursor/pattern query（COUNT=200 服务端常量不传） |
| F04 页面组件 | [x] | src/views/database-mgmt/**（3 页面 + 7 局部组件 + render.ts） | 见下方页面/组件清单与实现决策 |
| F05 状态 | [x] | src/stores/database.ts | PageSpec §1 dbStore（实例档案缓存）：items/generatedAt/engineFilter + ensureLoaded（engineGuard 直达治理页先拉清单，D-07 进程内首探由 list 触发）+ findById（摘要条/守卫）+ applyCredentials（凭据成功行级直更 reachable/credentialsSet/version，D-03）；刷新纪律 D-04 无轮询（本 store 不持定时器）；库/用户/状态等过程数据留页面内不进 Pinia |
| F06 路由 | [x] | src/router/index.ts 追加 3 路由（engineGuard meta + 守卫第 5 步）+ vite.config.ts /db proxy + MainLayout MENU_ICONS 追加 database | /databases 两角色同路由；治理页 engineGuard 以 dbStore 档案校验：非数字 id/档案不存在→DBM_002 语义 toast+回清单、引擎不匹配→DBM_018 语义 toast+回清单（mariadb 走 mysql 路由）；菜单项由后端 ModuleMenuRegistry 下发（后端 todo，database 预置 DiscOutline 映射未登记名兜底） |
| F07 合规检查 | [x] | — | frontend-rules §6 F-01~F-05 扫描 0 命中（唯一 hex 命中=KeyBrowse CSS 注释内色值引用，非应用色）；database-mgmt views 定时器 0（无轮询）；`npm run build`（vue-tsc --noEmit && vite build，cwd=frontend/）exit 0（25.89s；database-mgmt chunk 4.48kB/mysql 82.95kB/redis 9.60kB；500kB 警告为既有 monaco/echarts 块非本模块产物）+ 构建后二次 `npm run typecheck` exit 0 + `npx vitest run` 7 files/61 tests 全过无回归 |

## 页面/组件清单（admin PageSpec 第 9 节口径）

| 页面 | 路由 | 视图文件 | readonly 差异（负空间落地） |
|------|------|---------|---------------------------|
| db-list | /databases | views/database-mgmt/index.vue | 无工具栏（无重新探测/刷新——进入页面即拉取）；操作列仅「查看」；行点击/查看入口保留（治理页内再按角色渲染） |
| mysql-manage | /databases/mysql/:instanceId | views/database-mgmt/mysql/index.vue | 无「修改 root 密码」；库/用户 Tab 无工具栏与操作列；观测 Tab 两视角全等；DBM_004 横幅文案改「待管理员配置凭据」 |
| redis-manage | /databases/redis/:instanceId | views/database-mgmt/redis/index.vue | 无「设置密码」；状态/慢日志两 Tab 全等（条数选择保留）；key 浏览 Tab 不渲染（非禁用置灰，D0 口径） |

局部组件：components/{InstanceCredentialsModal, PasswordSetModal}.vue（5.5/5.7 共用——字段同构，DBM_019 处置同）、mysql/components/{CreateDatabaseModal, CreateUserModal, GrantManageModal, ImportBackupModal}.vue、redis/components/KeyBrowse.vue、render.ts（engineTag/connStateTag/credentialsTag/identityText 共享渲染 + EngineTag/ConnStateTag 函数式组件形态）。

## 已声明的实现决策（依据 PageSpec/API，不虚构）

1. **identityKey 列呈现为组装形态**：instance/list 不下发 identity_key 原串（api 4.1.4 响应字段无此项）→ 实例标识列按 D-01 组装规则呈现 `host:port` 或 socket 路径（render.ts identityText），不虚构原串字段。
2. **DBM_019 恢复直达 5.1 弹窗**：mysql/redis 治理页各挂载一份 InstanceCredentialsModal（credentials 接口引擎无关，redis 实例同样适用）——dialog.error 强提示按钮直达，PageSpec 5.5「按钮直达 5.1 弹窗（recoverHint）」。
3. **观测 Tab 数据门控**：connState=unreachable 或 !credentialsSet 时 Tab 数据不自动拉取（横幅前置提示 DBM_003/004 语义，PageSpec 6.1「前置提示」）；凭据配置成功后 watch(governable) 触发当前 Tab 首拉。
4. **slowlog durationUs→ms 前端换算**（PageSpec 6.2 明示「durationUs→ms 呈现」2 位小数右对齐）；mysql innodb_buffer_pool_size 纯数值串经 formatBytes 人类可读（其余 variables 原样透传，D-08 白名单只读展示）。
5. **游标分页栈**（D-09）：pageCursors[i]=第 i 页请求 cursor，上一页出栈回退、下一页压栈 nextCursor；complete=true 禁用下一页+标注「已遍历完」；新查询复位栈以 cursor="0" 起始；TTL 行内查询态/结果按 key 收敛（换页清空）。
6. **readonly 无工具栏采字面负空间**（readonly 文档 4.1「无工具栏」）：重新探测与刷新均 admin only——readonly 进入页面即拉取（列表页无手动刷新入口；治理页观测 Tab 刷新按钮对 readonly 保留=观测 Tab 两视角全等，readonly 文档 6.1 Tab3「与 admin 版完全一致」）。
7. **移除/导出/导入在途互斥**（D-12）：busy 为前端在途标志（导出/导入执行期间该行与同实例操作禁用），DBM_016 由服务端终审——前端无法预知内存任务表，失败 toast「操作在途稍后重试」（第 1 节口径）。
8. **AUTH_008 全局文案**：readonly 越界（正常 UI 不可达——负空间入口全不渲染）走既有全局拦截器文案（service-mgmt 决策 3 / site-mgmt 决策 11 同口径）。
9. **EngineTag/ConnStateTag 函数式组件**（render.ts）：摘要条模板内需要 VNode 形态的字典 Tag（redis 紫色 rgba 覆盖 NTag type 不支持的场景）——Vue3 函数组件=返回 VNode 的函数，避免在 .vue 内写 tsx。

## 门禁记录

- `npm run build`（= vue-tsc --noEmit && vite build，cwd=frontend/）：✅ exit 0（25.89s）
- 构建后二次 `npm run typecheck`：✅ exit 0（components.d.ts 再生成后复验——service-mgmt TS2339 教训防复发；本轮实际命中同型问题一次：NUpload @change 载荷为 options 对象非数组（dts 刷新后 TS2322 暴露），已按 UploadOnChange 签名修复后双绿）
- `npx vitest run`：✅ 7 files / 61 tests passed（无回归；本模块无新增纯函数——dbmErrorText/reasonOf 为声明式映射+两行收窄，逻辑由 typecheck 与消费方路径覆盖）
- frontend-rules §6 扫描：F-01/F-02/F-03/F-04/F-05 全 0 命中；database-mgmt views 定时器 0 命中（无轮询 D-04）；hex 仅 KeyBrowse.vue:213 CSS 注释内色值引用 1 命中（非应用色，应用值为 rgba）

## v1.4 增量（2026-11-18 用户实机反馈轮，PageSpec admin/readonly v1.4 + api v2.3，D0 Q1~Q6）

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F02 类型增量 | [x] | types/database.ts | DbInstanceItem +redundantSocket:boolean（D-21）/RescanResult +merged；table/row/mcoll/mdoc 14 接口 DTO 逐形状（可空显式 \| null——JSON null≠TS undefined）；DBM_022~028 七码（**DBM_022 按 api v2.3 裁定 TABLE_NOT_FOUND——与既有实现轮 ErrDBMEngineUnauthorized 占用的 DBM_022 冲突，后端增量轮须重编号该哨兵，前端以 api v2.3 唯一事实源为准**）；纯函数 clampBrowsePageSize/validateCollectionName/isMongoSystemDatabase/rowCellText/parseDocumentJson/formatDocId/docWithIdFirst/buildChangedRowValues/rescanToastText + 常量 BROWSE_PAGE_SIZE_DEFAULT=20/LIMIT=100/MONGO_SYSTEM_DATABASES/CONN_STATE_TOOLTIP/CREDENTIALS_TOOLTIP/TCP_FIRST_LEGEND/REDUNDANT_SOCKET_TOOLTIP/NO_SINGLE_PK_TOOLTIP |
| F03 api 增量 | [x] | api/database.ts +14 函数（44 Action S7） | tableList/tableStructure/tableDrop/rowList/rowUpdate/rowDelete + mongoCollectionList/Create/Drop + mongoDatabaseDrop + mongoDocumentList/Insert/Update/Delete；GET 元数据两角色/数据内容 GET（rowList/mongoDocumentList）admin 专属 Q6；POST 统一 CSRF（http.ts 既有注入）；mongoDatabaseList 注释订正（D-18 废止 ADR-031） |
| F04 页面增量 | [x] | mysql/{tables.vue, table-detail.vue, components/RowEditModal.vue} + mongo/{collections.vue, documents.vue, components/CreateCollectionModal.vue, DocumentEditModal.vue} | 6.4 表清单（行数估列头 tooltip/行点击进详情/admin 浏览数据·结构·删除表）；6.5 表详情两 Tab（数据浏览动态列+NULL tag+单列主键行写禁用态 tooltip+分页 20/50/100；结构两角色全等；readonly 数据区 NEmpty 负空间不请求 rowList、默认结构 Tab）；6.6 集合清单（新建集合隐式建库说明/删集合强确认）；6.7 文档浏览（_id 置顶 ObjectId 缩写+tooltip/JSON 摘要截断+格式化全文 tooltip/插入编辑弹窗 JSON.parse 前端拦截+_id 不可变更校验/分页）；5.12 行编辑（主键只读/逐列 NInput+NULL 勾选/仅变更列提交/DBM_024 内联+刷新）；5.15 五强确认行内动作 |
| F1/F2 呈现增量 | [x] | index.vue + render.ts + mysql/redis/mongo 摘要条 | TCP 优先天然一行（无归并展开 UI——初版方案废止）；清单图例说明行（TCP_FIRST_LEGEND+可达/不可达色例）；connStateTag/credentialsTag 外包 NTooltip（治理页摘要条复用同一助手，redis/mysql 内联凭据 tag 改 CredentialsTag）；redundantSocket=true 行「冗余 Socket」tag+tooltip；rescan toast merged>0 追加清理统计 |
| F5 面包屑 | [x] | composables/useDbCrumbs.ts（buildDbCrumbs 纯函数+响应式包装）+ MainLayout n-breadcrumb + router meta.crumb | crumb 链 数据库→{引擎}治理·{identity}→{database}→{table\|collection}；末级不可点；identity=dbStore 档案（缺失兜底 instanceId 原值 I-05）；params 原值（vue-router 已解码不二次 decode）；其余模块单标题兜底；治理/浏览页保留「返回实例清单」冗余文字按钮 |
| F06 路由增量 | [x] | router/index.ts +4 browse 路由 | engineGuard 同链（mysql 族/mongodb）+ crumb meta（browse-database/browse-table/browse-collection）；守卫逻辑零改动（既有第 5 步按 meta.engineGuard+params.instanceId 校验） |
| Q6 readonly 负空间 | [x] | 4 新页面 + mongo/mysql 库 Tab | 元数据（tableList/tableStructure/mongoCollectionList）两角色；数据内容 rowList/mongoDocumentList 请求 isAdmin 守卫（readonly 不请求）+NEmpty「数据内容仅管理员可见」；写操作列整列不渲染（删表/行写/建删集合/删库/文档 CRUD）；库行浏览/浏览集合入口两角色可见；系统库删除禁用态+tooltip（I-12 前端镜像） |
| F07 合规检查 | [x] | — | F-01~F-05 grep 全 0 命中；`npm run build`（vue-tsc --noEmit && vite build）exit 0（35.43s）+ `npx vitest run` 19 files/225 tests 全过（+types 纯函数/错误码用例、store redundantSocket 透传 1 用例、useDbCrumbs 11 用例）；dist 同步 backend/web/dist |

### v1.4 已声明的实现决策与偏差

1. **DBM_022 编号冲突（如实上报）**：api v2.3 D-26 裁定 DBM_022=TABLE_NOT_FOUND（「编号接续既有最大值 DBM_021 不复用」——设计时未计入实现轮 mongo 增量占用的 DBM_022=引擎操作被拒）。前端按唯一事实源 api v2.3 落码（DBM_ERROR_TEXT/types 测试同步订正）；backend/internal/errcode/dbmgmt.go:56 ErrDBMEngineUnauthorized 仍占 DBM_022，**后端增量轮须重编号**（建议 DBM_029，归后端裁定），否则 mongo 权限不足错误将误呈现「目标表不存在」。
2. **后端 v2.3 接口尚未落仓（本轮前端按契约先行）**：取证 backend 无 table/row/mcoll/mdoc 路由、prober 无 TCP 优先两阶段、instance/list 无 redundantSocket、rescan 无 merged（grep 实跑）。前端类型按 v2.3 契约（redundantSocket/merged 必填）；渲染侧 `row.redundantSocket === true` 与 `merged ?? 0` 对旧响应宽容不崩。运行时联调依赖后端增量轮落地。
3. **浏览页 params 不二次 decode**：vue-router 4 已解码 params——页面/composable 取原值（含 % 名称安全），导航 push 侧 encodeURIComponent。
4. **readonly 表详情默认结构 Tab**（readonly 文档 6.5「结构 Tab 为默认可见内容」）；admin 默认数据浏览（query.tab 显式指定优先）。
5. **行键无主键表兜底**：table-detail 行键=当前页内引用序号（rows.indexOf）；文档页行键=JSON.stringify(_id)。
6. **面包屑能力归属**：PageSpec 7.2 声明能力本体归 panel-core S-09-01（跨模块待同步项）——本轮以 database-mgmt 域 composable + MainLayout 条件渲染落地消费口径（其余模块单标题兜底不强制改），panel-core 三文档同步归后续轮。


# terminal 前端生成任务清单（F01~F07）

> PageSpec：02-detailed/interaction/{admin,readonly}/terminal/terminal.md（admin v1.0 + readonly v1.0 零可达整域禁用——0 页面/0 路由/0 菜单/0 Action，ADR-018）
> 类型对齐：02-detailed/api/api-terminal.md v1.1（唯一事实源，2 端点：1 HTTP GET + 1 WS）
> 复用既有结构追加（http 拦截器/enums 字典源/守卫/菜单下发不另起炉灶）。

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | 本文件 | 页面类型 code×1（终端页 /terminal，xterm.js 深度集成承载全部交互）；2 Action（userOptions GET + sessionConnect WS，S7 一一对应；帧协议 ready/input/resize/output/closed 为消息层不单列）；无列表页/无查询/无表格/无详情页（N/A 判定有据：帧反馈等价承载，PageSpec 第 4/6 节）；readonly 零可达（菜单不下发+路由守卫+服务端 AUTH_008 三层，无任何 readonly 代码分支） |
| F02 类型定义 | [x] | src/types/terminal.ts + enums.ts 追加 terminal_end_reason/terminal_identity_source + 2 审计动作码 + utils/terminal.ts（Base64 编解码分块防栈溢出） | userOptions data（items name 字典序）/ready 帧（sessionId/identity/limits 权威值）/closed 帧（reason/closedAt/durationSeconds）/客户端帧（input data·resize cols·rows）逐字对齐 api 4.1.4；parseServerFrame 逐字段收窄（I-06 前端镜像：残缺/未知→null=协议违规）；parseHandshakeFailure 容忍解析（纯符号串/JSON 包络两形态）；terminalErrorText 逐字落 PageSpec 第 1/5 节文案 |
| F03 api 层 | [x] | src/api/terminal.ts | 2 Action 一一对应（S7，函数名=Action 名）：userOptions 走 request()；sessionConnect=connectTerminalSession（WS 传输层封装：同源 wss/ws 地址 + buildQuery 复用 + readyReceived 追踪 + OPEN 态守卫发送；组件不裸连，frontend-rules §3）；无自动重连（api 4.1.2 辨析③） |
| F04 页面组件 | [x] | src/views/terminal/{index.vue, components/ConnectModal.vue, components/SessionPane.vue} + src/components/AppTerminal.vue | 三区布局：NTabs(card closable display-directive=show 保活) + 尾部「+」（达上限禁用+tooltip，活跃标签数=并发阈值）+ 状态条（ready 帧 limits 权威值 30min/8h + 连接 Tag）；AppTerminal=xterm.js 宿主（FitAddon 尺寸自适应+ResizeObserver，scrollback 5000 防内存膨胀，onUnmounted 配对清理 dispose/disconnect）；SessionPane=output 直写（Base64 解码字节流）+ truncated 黄色提示行（D-04）+ closed 帧 6 原因分级反馈（重连/重登/关闭，第 6 节表）；ConnectModal=2 字段 Dialog（身份 radio+系统用户 NSelect filterable，TERM_007 NAlert+重试+指定身份不可用默认身份仍可连，开框即拉不缓存 D-02） |
| F05 状态 | [x] | src/stores/terminal.ts | PageSpec §1 terminalStore：tabs[]（sessionId/runUser/limits/status/closeInfo）+ userOptions（loading/error）+ connecting（computed）+ dialogVisible + concurrentLimit（预置 5，ready 帧权威值覆盖）；WS 通道与 output writer 为模块级 Map（非响应式运行时资源）；无轮询（WS 即数据流）；disposeAll 页面卸载全部尽力 close（D-03 前端不承担一致性责任） |
| F06 路由 | [x] | src/router/index.ts 追加 /terminal + vite.config.ts /terminal proxy（ws:true）+ MainLayout MENU_ICONS 追加 terminal | meta roles:['admin']（本路由表对 PageSpec requiresAdmin 的既有承载形态，site-source 先例；守卫第 4 步→403 边界页）；菜单项由后端 ModuleMenuRegistry 下发（后端 todo，terminal→TerminalOutline 预置映射未登记名兜底；仅 admin 下发，ADR-018） |
| F07 合规检查 | [x] | — | frontend-rules §6 扫描（2026-11-15 实跑）：F-01~F-05 全 0 命中 + terminal views/AppTerminal 定时器 0（无轮询）+ hex 0（rgb/rgba 语义色）+ `new WebSocket` 全仓唯一命中=api/terminal.ts:68（api 层封装，组件不裸连）；`npm run build`（vue-tsc --noEmit && vite build）exit 0（30.29s；terminal chunk 306.01 kB gzip 79.26 仅 /terminal 路由触达；500kB 警告为既有 monaco/echarts 块）+ 构建后二次 `npm run typecheck` exit 0 + `npx vitest run` 8 files/77 tests 全过（61 既有 + terminal 16 新增：Base64 roundtrip/帧解析收窄/握手容忍解析/文案） |

## 已声明的实现决策（依据 PageSpec/API，不虚构）

1. **WS 握手拒绝详情为尽力而为通道（诚实声明）**：api 3.1 规定握手拒绝=升级前 HTTP 4xx/5xx + 错误码 JSON——浏览器 WebSocket API 不透出失败升级的 HTTP 错误体（平台限制，非实现缺失），仅 CloseEvent.reason 为服务端可选通道。落法：parseHandshakeFailure 容忍解析 reason（纯 TERM_*/AUTH_* 符号串或 JSON 包络 {code,data} 两形态），可识别则按 PageSpec 第 5 节流程表逐码分流（TERM_001 warning/002/003 重开对话框+自动重拉/004/006 error+移除连接中标签/AUTH_001/002 跳登录），不可识别走通用文案「终端连接失败：连接被拒绝或网络不可达」——不虚构错误码。后端（todo）若在 close reason 或升级后错误帧中携带符号码，前端零改动兼容。
2. **ready 后无 closed 帧的异常断开本地按 network_error 收口**：服务端 closed 帧（含 network_error 判定，D-03）到达前连接即断（如代理中断）→ 前端以本地时间合成 closeInfo{reason:'network_error'} 呈现同款红色反馈——与 api 4.1.2 六原因语义一致，仅 durationSeconds 为本地推算值。
3. **WS 封装位置**：frontend-rules §3 建议 composable；本模块 WS 为「一标签一通道」强状态对象（非通用 socket 复用场景），封装于 api 层 connectTerminalSession（传输层）+ terminalStore（会话状态机），SessionPane 只呈现——组件不裸连的规则意图达成。
4. **上限判定双源**：「+」禁用阈值取 concurrentLimit（预置 ADR-023 标准档 5，任一 ready 帧到达后以 limits.maxConcurrent 权威值覆盖）；服务端 TERM_001（data={limit,current}）为终审（I-05 跨浏览器计数前端不可知，不前端拦截代替）。
5. **重连=重走新建流程**（api 4.1.2 辨析③）：closed 反馈区「重新连接」打开新建会话对话框且复位默认身份（不继承任何状态——ConnectModal watch(show) 复位）。
6. **粘贴确认未实现**：stack-specs frontend-03 §5.2 建议「粘贴大文本提示确认」，但 PageSpec（交互唯一事实源）未定义该交互——不虚构未定义交互面；input 帧 16KB 上限（I-06）由服务端终审。
7. **AUTH_008 全局文案沿用**：readonly 越界（正常 UI 不可达）走全局拦截器既有码族分流；WS 侧若可识别 AUTH_008 reason 走 terminalErrorText 模块文案（PageSpec 第 1 节逐字）。
8. **xterm.js 依赖新增**：`npm install @xterm/xterm@^5.5.0 @xterm/addon-fit@^0.10.0` 真实执行（peer 匹配；PageSpec §1 组件体系给定选型 xterm.js+尺寸自适应 addon）；WebLinksAddon 未采用（PageSpec 仅声明尺寸自适应 addon）。

## 门禁记录

- `npm run build`（= vue-tsc --noEmit && vite build，cwd=frontend/）：✅ exit 0（2026-11-15，30.29s；修复 1 轮：初版用了 NAlert #action 插槽——本版 naive-ui dts 无该插槽（TS2339），按钮改独立操作行）
- 构建后二次 `npm run typecheck`：✅ exit 0（components.d.ts 再生成后复验——service-mgmt TS2339 教训防复发）
- `npx vitest run`：✅ 8 files / 77 tests passed（61 既有无回归 + terminal 16 新增）
- frontend-rules §6 扫描：F-01/F-02/F-03/F-04/F-05 全 0 命中；terminal views + AppTerminal 定时器 0 命中（无轮询；ResizeObserver/WS 于 onUnmounted 配对清理）；hex 0 命中（rgb()/rgba() 语义色承载终端底色）

# firewall 前端生成任务清单（F01~F07）

> PageSpec：02-detailed/interaction/{admin,readonly}/firewall/（admin v1.0 + readonly v1.0，readonly 为 admin 子集）
> 类型对齐：02-detailed/api/api-firewall.md v1.0（唯一事实源）

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | 本文件 | 页面类型 hybrid×1（/firewall：页头后端状态 Card + backend=none 整页引导态 + 端口规则/监听端口对照双 Tab + 添加规则 Dialog + FW_005 危险确认 Modal + FW_007 部分生效 Modal）；5 Action（3 GET admin+readonly + 2 POST admin，S7 一一对应）；readonly 负空间 2 项（工具栏无添加按钮 + 操作列整列不渲染，ADR-018）；无详情页（api 无 detail 接口，rawSpec 列内承载后端互认）；刷新纪律 = status 先行 / Tab 懒加载 / 写后对照标记过期 / 无轮询无防抖定时器 |
| F02 类型定义 | [x] | src/types/firewall.ts + enums.ts 追加 | status/rule/port 响应、create/delete req、FW_005 data（{panelPort,rulePort,action,hint}）逐字对齐 api 4.1.4；4 字典入 enums.ts（firewall_backend/firewall_rule_action/firewall_rule_protocol/listen_port_state，PageSpec 第 3 节颜色方案：allow=green/deny=red/reject=warning橙/limit=info蓝/allowed_by_rule=green/no_allow_rule=warning橙）；FW_001~010 文案逐条落 PageSpec 第 1 节；2 审计动作码 firewall_rule_created/deleted 入 AUDIT_ACTION_TEXT |
| F03 api 层 | [x] | src/api/firewall.ts | 5 Action 一一对应（S7，函数名=Action 名）：backendStatus/ruleList（query action 逗号多值+protocol）/portList/ruleCreate/ruleDelete；POST 经 http.ts 统一 X-CSRF-Token |
| F04 页面组件 | [x] | src/views/firewall/index.vue + components/AddRuleModal.vue | 页头状态 Card（backend/active Tag、version null→「—」、supportedActions 权威面中文逗号串、刷新=重拉 status+当前 Tab）；引导态 NEmpty 整页降级（不渲染双 Tab）；FW_010 页面级 NAlert+重试不显示过期数据；Tab1 动作多选/协议筛选（变更即触发）+添加按钮（admin，在途禁用）+规则表（8 列+操作列，isPanelPort 预警 NTag+Popconfirm 加强文案，rawSpec 等宽原值透传）；Tab2 对照表（7 列，external Tag、openState dictTag、risk-row 橙底高亮+图例+readonly 处置线索文案）；AddRuleModal 4 字段（port 正则+1-65535+N≤M、source 可空 IPv4/IPv6 CIDR 结构性预校验、action options=supportedActions 权威面）；FW_005 危险确认 Modal（hint 优先+命中详情 panelPort×rulePort×action Tag，确认=原 req 追加 confirmDanger 重提交，不记忆）；FW_007 部分生效 Modal（固定文案承载两层语义，关闭后重拉 ruleList）；FW_008 error+data.reason（Dialog 保持打开）；FW_003 warning+自动重拉；FW_006 warning+关 Dialog 不重拉（未发生变更） |
| F05 状态 | [x] | src/stores/firewall.ts | PageSpec 第 1 节声明面全落：backend/status 态（含 statusFailed 重试）、ruleItems/ruleTotal/ruleGeneratedAt/ruleLoaded、portItems/portLoaded/portStale（写后过期标记，D-04）、listParams、inFlightKeys+hasInFlight、addDialogVisible；刷新纪律：loadRules/loadPorts 内置 status 先行守卫（backend=null/none 直接 return）、FW_009 兜底 markNoBackend 降级引导态、FW_010 markUnavailable 清空数据；无定时器（无轮询无防抖——筛选为离散控件变更即时触发） |
| F06 路由 | [x] | src/router/index.ts 追加 /firewall | requiresAuth 继承布局路由（admin+readonly 同路由组件内子集渲染——无添加按钮+操作列整列不渲染）；vite proxy /firewall 追加；MainLayout MENU_ICONS 预置 flame=FlameOutline（后端 ModuleMenuRegistry todo，未登记名兜底口径同先例） |
| F07 合规检查 | [x] | — | frontend-rules §6 扫描（2026-11-15 实跑）：F-01~F-05 全 0 命中 + firewall views 定时器 0 命中（无轮询无防抖）+ hex 0 命中（风险行橙底用 rgba()）；`npm run build`（vue-tsc --noEmit && vite build）exit 0（30.91s；firewall chunk 18.86 kB gzip 7.38 仅 /firewall 路由触达；500kB 警告为既有 monaco/echarts 块）+ 构建后二次 `npm run typecheck` exit 0 + `npx vitest run` 8 files/77 tests 全过（既有无回归，firewall 无新增测试——校验器为组件内私有纯函数，无 composable/工具新增） |

## 已声明的实现决策（依据 PageSpec/API，不虚构）

1. **FW_007 data 不渲染字段值（诚实声明）**：api 3.4 FW_007 仅声明「data 两层状态」未定字段名（permanent/runtime 等），PageSpec 5.4 也只给固定文案「永久配置已写入，运行态应用失败——规则将在防火墙服务重启后生效。」→ 落地为 NModal 固定文案承载两层语义（D-08 不回滚不虚构），data 不做猜测性字段渲染；后端落定字段名后可零文案风险补挂。
2. **direction 列呈现「入站」**：api 4.1.1 direction 恒 "ingress"（常量、响应呈现用）；一致性 #12 原值透传清单（rawSpec/proto/addr/version）不含 direction → 中文界面呈现「入站」，非翻译失真点。
3. **source 的 IPv6 校验为结构性预校验**：前端预校验（'::' 至多一次+十六进制组 1-4 位+前缀 ≤128）+ 服务端 FW_002 终审（R-14）；内嵌 IPv4 形态（::ffff:1.2.3.4）等完整压缩校验不在前端重复实现——PageSpec 5.1 定位即「前端预校验+服务端兜底」。
4. **FW_006 后不重拉清单**：等价规则已存在=未发生变更（D-07 不静默），PageSpec 5.4 仅要求 warning+关闭 Dialog → 不虚构「重拉规则/对照过期」动作（对照无变化）。
5. **页头 backend 摘要双源同步**：rule/list 响应随行 backend{backend,active} 摘要（api D-02「页头呈现」）→ store.syncBackendSummary 同步页头 Tag（version/supportedActions 仍以 status 响应为权威源，写操作后不重拉 status——PageSpec 第 2 节纪律）。
6. **statusFailed 首拉网络级失败页头重试**：api 对 status 端点无专属错误码（FW_010 归规则面调用）→ 首拉网络失败时页头 NAlert+重试（后端状态 Card 内），不虚构错误码分流。

## 门禁记录

- `npm run build`（= vue-tsc --noEmit && vite build，cwd=frontend/）：✅ exit 0（2026-11-15，30.91s，一次通过）
- 构建后二次 `npm run typecheck`：✅ exit 0（components.d.ts 再生成后复验——terminal 先例防复发）
- `npx vitest run`：✅ 8 files / 77 tests passed（既有无回归）
- frontend-rules §6 扫描：F-01/F-02/F-03/F-04/F-05 全 0 命中；firewall views 定时器 0 命中（无轮询无防抖）；hex 0 命中（rgba() 语义色承载风险行橙底）


# docker-mgmt 前端生成任务清单（F01~F07）

> PageSpec：02-detailed/interaction/{admin,readonly}/docker-mgmt/（admin v1.0 + readonly v1.0，readonly 为 admin 子集——公共页定义以 admin 文档为单一事实源）
> 类型对齐：02-detailed/api/api-docker-mgmt.md v1.0（唯一事实源，24 端点）

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | 本文件 | 页面类型 hybrid×1（/docker：页头 daemon 状态 Card + unavailable 引导态 NEmpty + 容器/Compose/镜像/卷/网络五 Tab + 容器详情 Drawer（stats+日志双 Card）+ Compose 日志 Drawer + 拉取镜像 Dialog）；24 Action（9 GET admin+readonly + 2 WS admin+readonly + 13 POST admin，S7 一一对应）；readonly 负空间 13 项（容器六写→操作列整列不渲染 + pull→无拉取按钮 + 镜像/卷/网络删除→操作列整列不渲染 + compose 三写→操作列整列不渲染（项目名 link→日志 Drawer 保留），ADR-018）；无详情路由页（观测经 Drawer 按需拉取）；刷新纪律 = status 先行 / Tab 懒加载（切回不重拉除非过期）/ 容器六动作→重拉容器+compose 标记过期 / 资源删除→重拉本清单+容器标记过期 / compose 动作→重拉 compose+容器 / Drawer 打开按需 stats+logs(tail=500) / 无轮询 / WS end 帧停止不重连 / 卸载清理全部 WS 订阅 |
| F02 类型定义 | [x] | src/types/docker.ts + enums.ts 追加 | daemon status（state/version/detail 可空）/container item（state 三态∪过渡态透传 string、composeProject null、supportedActions: ContainerAction[]）/logs/stats/五动作+delete req/result/image/volume/network/compose 投影与 req/result 逐字对齐 api 4.1-4.3；DK_004 data{currentState,action,allowedActions}/DK_015 data{workingDir,configFile,missing} 收窄器；WS 帧协议 DockerLogFrame=log/end + parseDockerLogFrame 逐字段收窄（未知 reason/残缺→null=协议违规）；3 字典入 enums.ts（container_status[running=green/paused=orange/stopped=gray]、docker_daemon_state[available=green/unavailable=orange]、compose_action[操作集口径非 dict 组件用途]）+ ContainerAction/DockerLogEndReason 类型 + DOCKER_LOG_END_REASON 五 reason 分级（daemon_lost=red 余 info）+ isDockerLogEndReason 收窄；DK_001~018 文案逐条落 PageSpec 第 1 节（DK_ERROR_TEXT）+ daemonDetailText（not_installed/socket_unreachable→固定文案，其余原样透传）+ CONTAINER_ACTION_TEXT/COMPOSE_ACTION_TEXT 操作列渲染文案（第 3 节字典清单未列此 Key，入 types/docker.ts 不入 enums 枚举族）；13 审计动作码入 AUDIT_ACTION_TEXT |
| F03 api 层 | [x] | src/api/docker.ts | 24 Action 一一对应（S7，函数名=Action 名）：9 GET（daemonStatus/containerList[state 逗号多值+composeProject 等值]/containerLogs[tail]/containerStats/imageList/volumeList/networkList/composeList/composeLogs）+ 13 POST（容器六动作/imagePull/imageDelete/volumeDelete/networkDelete/composeUp/Down/Restart，CSRF 经 http.ts 统一注入）+ 2 WS（connectContainerLogsFollow/connectComposeLogsFollow——共用 connectLogFollow 传输层：同源 wss/ws+buildQuery 复用+end 帧追踪+OPEN 守卫 close；组件不裸连，frontend-rules §3 terminal 先例；无自动重连） |
| F04 页面组件 | [x] | src/views/docker/index.vue + components/{ContainerDetailDrawer,ComposeLogsDrawer,LogFollowCard,PullImageModal}.vue | 页头 daemon 状态 Card（接管状态 Tag/version「Docker {v}」null→「—」/unavailable 灰字 detail/刷新=重拉 status+当前 Tab）；引导态 NEmpty 整页降级（detail 文案拼入，不渲染五 Tab）；五 Tab 懒加载（切回不重拉除非过期）；Tab1 状态多选+Compose 项目筛选（300ms 去抖，onUnmounted 配对清理）+容器表（名称 link→详情 Drawer/状态 dict colorTag 过渡态透传 blue+Tooltip/Compose 项目 null→「—」独立容器 Tooltip/操作列 supportedActions 权威渲染六按钮[启停/重启/暂停恢复/删除 Popconfirm 分级文案，过渡态行灰字「执行中」]，行级 inFlight 全按钮 loading/禁用）；Tab2 Compose 表（项目名 link→日志 Drawer/工作目录·配置文件等宽透传/容器数+Tooltip 明细/定位 Tag[locatable=green 可操作/red 定位失败+Tooltip]/操作列 up/restart/down[加强文案]+日志[locatable=false 全禁用+兜底 Tooltip]，同项目 inFlight 互斥）；Tab3 拉取按钮（admin）+镜像表（ref 等宽/大小右对齐 formatBytes/删除 Popconfirm）；Tab4 卷表（删除加强文案数据永久销毁）；Tab5 网络表（子网 null→「—」/预定义网络如实呈现）；PullImageModal 1 字段（ref 结构性预校验+DK_012 服务端回填，submitting 期「拉取中…」+底部灰字 600s 可知会）；ContainerDetailDrawer 720px（stats 快照 Card[CPU/内存 formatBytes·formatPercent/刷新快照/无轮询]+日志 Card）；ComposeLogsDrawer 720px（label 透传灰字+locatable=false NAlert 降级+容器页兜底引导）；LogFollowCard 共用（tail 档位 NSelect[跟随中禁用]/实时跟随 NSwitch/等宽滚动区自动滚底/end 帧 info·error 分级 toast+断流行/数据生成于）；DK_003/004[权威动作面中文串]/005/007/009[+重拉清单]/006/008/010[+data.reason]/011/012[字段错误]/013[Dialog 保持打开]/014[+重拉 compose]/015[label 路径+兜底]/016/017[+reason]/018/002[兜底引导态] 全分流 |
| F05 状态 | [x] | src/stores/docker.ts | PageSpec 第 1 节声明面全落：daemon/status 态（含 statusFailed 重试）+五清单（items/total/generatedAt/loading/loaded + compose/container stale 过期标记）+listParams+inFlightKeys（container:/compose:/image:/volume:/network: 前缀键行级互斥）+pullDialog/pullInFlight+logDrawer 态（logTarget/logLines/logTail/logLoading/logGeneratedAt/followActive/followEnded/followBroken/stats/statsLoading）；WS 句柄为模块级非响应式变量（terminal 先例）；刷新纪律：loadX 内置 status 先行守卫（daemon=null/unavailable 直接 return）+DK_002 兜底 markDaemonUnavailable（合成 unavailable+清空五清单——未装≠无容器 I-01）；Tab 懒加载 ensureTabLoaded/写后标记 markComposeStale/markContainersStale；观测 Drawer：open 复位态（logs/stats 由 Drawer 组件拉取分流错误）、closeLogDrawer 即断 WS 无残留、startFollow 清空尾部缓冲（D-03 握手携 tail 服务端先回放）、end 帧/异常断流收口、MAX_LOG_LINES=5000 防膨胀；无定时器（无轮询——stats 为单次快照 D-07） |
| F06 路由 | [x] | src/router/index.ts 追加 /docker + vite.config.ts /docker proxy（ws:true）+ MainLayout MENU_ICONS 追加 docker=CubeOutline | requiresAuth 继承布局路由（admin+readonly 同路由组件内子集渲染——五 Tab 操作列整列不渲染+无拉取按钮，13 写负空间 ADR-018）；WS 升级端点同源代理需 ws:true（D-03）；菜单项由后端 ModuleMenuRegistry 按角色下发（对两角色均可见，未登记名兜底口径同先例） |
| F07 合规检查 | [x] | — | frontend-rules §6 扫描（2026-11-15 实跑）：F-01~F-05 全 0 命中 + docker views 定时器仅 composeProjectTimer 去抖 1 处（onUnmounted clearTimeout 配对清理）+ hex 0 命中（rgba() 语义色）+ `new WebSocket` 全仓 2 命中均为 api 层（terminal.ts:68/docker.ts:198——组件不裸连）；`npm run build`（vue-tsc --noEmit && vite build）exit 0（27.31s；docker chunk 32.36 kB gzip 11.04 仅 /docker 路由触达；500kB 警告为既有 monaco/echarts/history 块）+ 构建后二次 `npm run typecheck` exit 0 + `npx vitest run` 9 files/87 tests 全过（77 既有无回归 + docker 10 新增：帧收窄/DK_004·015 data 收窄/reason 透传/detail 文案/DK 文案 18 码覆盖） |

## 已声明的实现决策（依据 PageSpec/API，不虚构）

1. **开启跟随时清空尾部缓冲（D-03 握手携 tail 的推论）**：WS 握手 query 携 tail 且「握手成功先回放尾部 tail 行→流式推送」——若保留 GET 尾部行再叠加回放帧，同段日志会双份。落法 startFollow 先清 logLines/logGeneratedAt，由 WS 回放重建尾部（档位语义在跟随通道内自洽）。
2. **异常断流本地收口（terminal network_error 同判）**：浏览器 WS API 不区分握手拒绝与网络断开（end 帧未达即 onClose）→ 前端以 followBroken 布尔收口，呈现红色「日志流连接异常中断，可重新开启跟随重试」；end 帧五 reason 按 PageSpec 5.1/5.2 分级（container_removed/container_stopped/project_gone/locate_failed→info、daemon_lost→error）且不虚构第六种 reason；协议违规帧（收窄失败）同异常断流收口。无自动重连（重开跟随开关=重试入口）。
3. **跟随中行数档位禁用**：跟随握手自带 tail 回放，档位变更的「重拉尾部」语义与流式通道冲突（PageSpec 5.1 未定义组合行为）——跟随期间禁用 NSelect，停止跟随后可变更并重拉。
4. **Compose 项目筛选 300ms 去抖**：PageSpec 4.1「参数变更即触发 containerList」对文本输入逐键触发会与 store loading 防抖（在途丢弃最新参数）冲突——以 300ms 窗口合并（意图=无独立「查询」按钮即时生效），setTimeout 于 onUnmounted clearTimeout 配对清理；状态下拉（离散控件）即时触发。
5. **readonly 过渡态可见性承载**：readonly 文档第 4 节「过渡态行『执行中』灰字提示保留」——「执行中」灰字位于操作列（4.2），而操作列对 readonly 整列不渲染（负空间第 2 节）；readonly 的过渡态可见性由状态列透传 blue Tag + Tooltip「操作进行中，完成后自动回落」（4.1）承载，两文档合并后的诚实落法。
6. **成功反馈文案口径**：容器六动作「{动作}指令已执行」逐字 PageSpec 4.2；镜像/卷/网络删除与 Compose 三动词 PageSpec 未给逐字成功文案——沿用全站句式（「镜像已删除/卷已删除/网络已删除」firewall「规则已删除」先例；Compose「{verb} 指令已执行」与容器句式同构）。
7. **DK_015 双落点**：操作列 locatable=false 时按钮 disabled+Tooltip（含容器页兜底口径，4.3 前置呈现）；伪造直调（正常 UI 不可达）回落 message.warning 携 label 记录路径（第 1 节「NAlert warning 呈现 label 路径」的列表上下文落法）；Drawer 内（5.2）独立 NAlert 降级提示 + 兜底引导。
8. **WS 封装位置**：frontend-rules §3 建议 composable；本模块 WS 为「一 Drawer 一通道」强状态对象，封装于 api 层 connectLogFollow（传输层）+ dockerStore（订阅状态机与句柄），组件不裸连——规则意图达成（terminal 先例同判）。
9. **观测面错误在 Drawer 组件分流**：store 的 loadLogs/loadStats 将非 DK_002 错误向调用方抛出（Drawer 组件有 Message 上下文按码分流：DK_003→warning+自动重拉容器清单、DK_014→warning+重拉 compose）；清单类加载错误由 store 消化（DK_002→降级引导态，其余拦截器统一提示）——与 firewall「store 无 Message 上下文」先例一致。

## 门禁记录

- `npm run build`（= vue-tsc --noEmit && vite build，cwd=frontend/）：✅ exit 0（2026-11-15，27.31s，一次通过；docker chunk 32.36 kB gzip 11.04）；新增 docker.test.ts 后复跑 exit 0（29.41s——vue-tsc 覆盖测试文件终验）
- 构建后二次 `npm run typecheck`：✅ exit 0（components.d.ts 再生成后复验——terminal 先例防复发）
- `npx vitest run`：✅ 9 files / 87 tests passed（77 既有无回归 + docker 10 新增：src/utils/__tests__/docker.test.ts——帧收窄/收窄器/reason 透传/detail 文案/DK_001~018 文案覆盖）
- frontend-rules §6 扫描：F-01/F-02/F-03/F-04/F-05 全 0 命中；docker views 定时器仅去抖 1 处（onUnmounted 配对清理）；hex 0 命中（rgba() 语义色）；`new WebSocket` 全仓仅 api 层 2 处（组件不裸连）


# cron-backup 前端生成任务清单（F01~F07）

> PageSpec：02-detailed/interaction/{admin,readonly}/cron-backup/（admin v1.0 + readonly v1.0；readonly 为 admin 子集——公共页定义以 admin 文档为单一事实源，10 个 ✗ 接口负空间逐项对应，ADR-018）
> 类型对齐：02-detailed/api/api-cron-backup.md v1.0（唯一事实源，15 接口）
> 复用既有结构追加（http 拦截器/enums 字典源/守卫/菜单下发不另起炉灶）。

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | 本文件 | 页面类型 hybrid×2（/cron 计划任务页双 Tab[计划任务+执行日志]+预置位只读分区+任务 Dialog+触发结果 Modal；/cron/backup 备份页双 Tab[备份任务+备份历史]+任务 Drawer 720px+执行详情 Drawer 640px）；15 Action（GET 6=readonly 可用 5+admin 专属 download 1；POST 9=admin+CSRF）；readonly 负空间 10 项（两表操作列整列不渲染+新建按钮×2+任务 Dialog/任务 Drawer/触发 Modal 宿主不渲染+详情 Drawer 下载按钮不渲染）；刷新纪律=Tab 懒加载/写后重拉/trigger 不重拉/立即备份 runId+历史 Tab 高亮 10s/详情 Drawer 5s 轮询（转终态即停/关闭即停/hidden 暂停）/历史列表不自动轮询 |
| F02 类型定义 | [x] | src/types/cron.ts + enums.ts 追加 5 字典 + 10 审计动作码 + utils/format.ts 追加 formatDurationMs/formatRelative | 三线类型逐一对齐 api §4：cron_job 投影（jobKey 不透明引用 D-01/remark null/systemEntries 文件粒度）/backup_job（sourceItems 判别联合+targetConfig 判别联合 I-09/I-10+lastRun 读时派生 D-11）/backup_run（快照 D-12+files manifest 清单）；CB_001~009 文案集中 CB_ERROR_TEXT（PageSpec 第 1 节逐字）+isStringArray/cronValidateErrors 收窄器（CB_002 data.errors[]）+复用 types/auth isFieldErrorList（CB_001 data.fields[] 同 {field,message} 形状）；5 字典颜色照 PageSpec 第 3 节（running=info/success=success/failure=error；panel=info/existing=default；local=success/rsync=info；cron=default/manual=info） |
| F03 api 层 | [x] | src/api/cron.ts + http.ts 追加 requestText | 15 Action 一一对应（S7，函数名=Action 名）：logTail 走 requestText（200+text/plain 纯文本通道 D-04——JSON 形态回落包络错误分流）；backupRunDownload 走 downloadFile+api 层触发浏览器原生保存（file-manager entryDownload 先例，Content-Disposition 原名兜底 manifest 文件名）；delete/update 三接口成功 data 形状契约未声明 → Promise<unknown> 不消费不虚构 |
| F04 页面组件 | [x] | src/views/cron-backup/**（2 页面 + 5 局部文件） | 见下方页面/组件清单与实现决策 |
| F05 状态 | [x] | src/stores/cron.ts | PageSpec §1 声明面全落（jobItems/systemEntries/logTailText/backupJobItems/runItems/runTotal/listParams/inFlight×9/triggerModal/runDrawer/backupFormDrawer）；在途互斥前缀键（job-form/job-del:/job-trigger:/backup-form/backup-del:/backup-run:/backup-download:，validate 在组件 checking 态承载）；详情 Drawer 轮询定时器在 RunDetailDrawer 组件持有（onUnmounted 配对）store 供数据通道+转终态刷新一次列表+CB_007 关 Drawer+迟到响应守卫；高亮 10s 定时器 store 持有 resetBackupView 配对清理（页面 onUnmounted 调用）；resetCronView/resetBackupView 清 Dialog/Drawer/inFlight |
| F06 路由 | [x] | src/router/index.ts 追加 2 路由 + vite.config.ts /cron proxy + MainLayout MENU_ICONS 追加 cron/backup | /cron、/cron/backup 两角色同路由（requiresAuth 继承布局路由，PageSpec 第 7 节）；菜单项由后端 ModuleMenuRegistry 按角色下发（后端 todo，cron=TimerOutline/backup=CloudUploadOutline 预置映射未登记名兜底 AppsOutline） |
| F07 合规检查 | [x] | — | frontend-rules §6 扫描（2026-11-15 实跑）：F-01~F-05 全 0 命中 + cron-backup 定时器 3 处（校验防抖/详情轮询/高亮 10s）均 onUnmounted/reset 配对清理 + visibilitychange 监听 onMounted/onUnmounted 配对 + hex 0 命中（rgba 语义色）；`npm run build`（vue-tsc --noEmit && vite build）exit 0（30.26s；backup chunk 22.78 kB gzip 8.63 仅 /cron/backup 路由触达；500kB 警告为既有 monaco/echarts/history 块非本模块产物）+ 构建后二次 `npm run typecheck` exit 0 + `npx vitest run` 10 files/105 tests 全过（87 既有无回归 + 新增 18：formatDurationMs 5/formatRelative 8/cron.test.ts 5〔CB 文案 9 码覆盖+收窄器〕） |

## 页面/组件清单（admin PageSpec 第 9 节口径）

| 页面 | 路由 | 视图文件 | readonly 差异（负空间落地） |
|------|------|---------|---------------------------|
| cron 计划任务页 | /cron | views/cron-backup/index.vue | 工具栏仅刷新（新建按钮不渲染）；任务表操作列整列不渲染（编辑/手动触发/删除）；预置位分区/执行日志/行数档位完全一致 |
| backup 备份页 | /cron/backup | views/cron-backup/backup/index.vue | 工具栏仅刷新；任务表操作列整列不渲染（立即备份/编辑/删除）；历史筛选+分页+详情入口保留；详情 Drawer 产物清单可见、下载按钮不渲染+表尾指引文案 |

局部组件：components/{JobEditModal, TriggerResultModal, BackupJobDrawer, RunDetailDrawer, ExprPreview}.vue + expr-validate.ts（校验预览共用 composable）+ backup/index.vue 消费 Drawer 两枚。

## 已声明的实现决策与偏差（依据 PageSpec/API，不虚构）

1. **编辑备份任务无法回填源清单与目标配置（契约缺口如实声明，非实现缺失）**：api backup-job/list 仅回传 sourceSummary[{type,ref}]/targetBrief 概要（4.1.4），不下发 sourceItems/targetConfig 结构化定义且无 detail 接口——database 项 ref 为「实例名·库名」展示串无法还原 instanceId。落法：编辑 Drawer 回填 name/targetType/retentionCount/scheduleCron，源与目标重选（update 为整体替换语义）；顶部 NAlert info 呈现当前定义概要（sourceSummary Tag+targetBrief+scheduleCron）与替换提示。后端若增补结构化回显可零 UI 语义变更补挂回填。
2. **logTail 纯文本通道**：api 3.1/4.3.4 规定 /cron/log/tail 为 200+text/plain（日志行流非 JSON 数组）→ http.ts 追加 requestText（Accept: text/plain；JSON 形态回落 unwrapEnvelope 错误分流；404 归 NOT_FOUND 通道）。
3. **表达式校验预览双消费共用**：JobEditModal（expr 字段）与 BackupJobDrawer（scheduleCron 字段）复用同一 useExprValidate composable + 同一 jobValidate Action（api D2 口径-2 单一表达式语义）；500ms 防抖定时器 composable 内 onUnmounted 配对清理；valid 前保存按钮禁用（预览为提交前置，PageSpec 5.1）；非 CB_002 错误占位「校验服务暂不可用」灰红提示（拦截器已 toast，避免「校验中」悬停）。
4. **手动触发同步语义**：行级 inFlight（触发期间三按钮禁用+触发按钮 loading+tooltip「执行中，最长等待 120 秒」）；结果 Modal 四态 Tag（超时/退出码 0/退出码 n/异常终止 null）+耗时灰字+输出等宽滚动区；输出截断标注以 output.length ≥ 64KB 为唯一可观测信号（api D-05 尾部截断常量）前置「…（输出过长，已截断保留尾部）」行；无重试按钮+「如需重试请再次手动触发」路径文案（PageSpec 5.2 逐字）。
5. **详情 Drawer 轮询落组件**：定时器由 RunDetailDrawer 持有（watch show=false 即停 / watch status 转终态即停 / document.hidden 暂停恢复 / onUnmounted clearInterval+removeEventListener 四路配对）；store 供数据通道——loadDetail 内转终态自动刷新一次 backupRunList（第 2 节纪律）、CB_007 关 Drawer+重拉列表（文案经 detailError 由组件 message.warning 提示，monitoring「store 无 Message 上下文」先例）。
6. **失败源 red 标注为文本命中**：api errorMessage 为「含失败源标识与错误摘要」的文本（无结构化失败源映射）→ sources[] 行以 errorMessage.includes(ref) 判定 red 标注（PageSpec 第 6 节「error_message 中对应源 red 标注」的唯一可得落法，不虚构字段）。
7. **已删任务两处弱引用呈现**（api D-12）：历史筛选下拉当前值不在任务清单时以「#{id}（任务已删）」label 呈现（仍可筛选）；历史表任务列 jobId 不在清单时灰字小标「任务已删」（jobName 快照仍可读）。
8. **AUTH_008 全局文案沿用**：readonly 越界（正常 UI 不可达——负空间入口全不渲染）走全局拦截器既有码族文案（service-mgmt 决策 3/site-mgmt 决策 11 同口径），不为本模块单开「计划任务与备份」变体分支。
9. **retentionCount UI 初始值 7**：api 契约无默认值（必填 1-100），Drawer 新建态取 7 为前端表单初始值（服务端按提交值落库，无契约影响）。
10. **rsync port 可空默认 22**：NInputNumber 空值提交时省略 port 字段（api target_config port? 可选，服务端默认 22，D-06）。

## 门禁记录

- `npm run build`（= vue-tsc --noEmit && vite build）：✅ exit 0（2026-11-15，30.26s，首轮 3 错——store return 漏导出 backupFormVisible/editingBackupJob ×3 连锁 + sysEntryColumns 未用参数 ×1——修复后通过）
- 构建后二次 `npm run typecheck`：✅ exit 0（components.d.ts 再生成后复验——service-mgmt TS2339 教训防复发）
- `npx vitest run`：✅ 10 files / 105 tests passed（87 既有无回归 + 新增 18）
- frontend-rules §6 扫描：F-01/F-02/F-03/F-04/F-05 全 0 命中；cron-backup 定时器 3 处配对清理核验；hex 0 命中（rgba 语义色）

## Gate 2 FAIL 第 1 轮修复记录（2026-11-15，报告 05-reports/gate2-cron-backup-2026-11-14.md）

| 项 | 修复 | 决策登记 |
|----|------|---------|
| E1（阻断：backup-job/list sourceSummary[] 与 backup-run/detail sources[] 后端未产出契约 ref 字段） | 新增 `src/utils/cronback.ts` 归一适配器并接线 `src/api/cron.ts`（backupJobList/backupRunDetail 响应逐项过 `normalizeSourceRef`）：①契约分支 `{type,ref}` 直通（后端投影层补 ref 后零改动接管）；②后端现状分支（dto.go SourceItemDTO `{type,path?,instanceId?,database?}`）推导——site_dir→ref=path / database→`实例 {id}·{库}`（缺库=整实例；instanceId 为快照事实，实例名跨域不可得，已删实例如实以 id 呈现，D-12 同判）；无可推导→ref='' 渲染层降级不崩。渲染层三处防御：backup/index.vue sourceCell 与 RunDetailDrawer 源明细/BackupJobDrawer 编辑概要的 `BACKUP_SOURCE_TYPE[s.type]` 直接索引全部改 `dictItem` 兜底（⚠️A14 口径，未知 type 原值灰字不崩）；RunDetailDrawer `sourceFailed` 加 ref!=='' 守卫（includes('') 恒真会误标全部源失败）；ref==='' 时不渲染引用文本。`BackupSourceRef.type` 放宽为 `BackupSourceType \| string`（docker ContainerStatus|string 透传先例），`ref` 保持契约 `string`（归一器保证输出形状） | 采用报告修复方向 a 的前端份额（后端投影层补 ref 为主路径）；修复口径=account-auth Gate 2 E1/E2 同判（api 层归一、契约类型单一来源、后端修复后无感直通）而非改契约或弱化类型。「双侧补形状断言」前端侧落 cron.test.ts 新增 10 用例：契约直通/现状推导（site_dir·database·缺库）/空串降级/非对象剔除/输出恒契约形状/两个管线（list items[].sourceSummary、detail sources）逐项归一+契约 ref 直通不改写/坏形状不吞错。根因修复=后端 dto.go SourceItemDTO 补 ref 投影（超出前端范围，报告已列后端侧待办与 module_test.go 断言缺口） |

自验（2026-11-15，cwd=frontend/）：`npm run build`（vue-tsc --noEmit && vite build）exit 0（27.30s）；构建后二次 `npm run typecheck` exit 0；`npx vitest run` 10 files / 115 tests 全过（105 既有无回归 + E1 归一器 10 新增）；grep 复扫——F-01~F-05 全 0 命中、`BACKUP_SOURCE_TYPE[` 直接索引全仓 0 残留（全部走 dictItem）。W1/W2/W3 维持报告原判（后端覆盖率与组件挂载测试基础设施非本轮 FAIL 修复项；views/store 挂载测试沿 monitoring/service-mgmt W 先例待后续裁定）。

# 增量轮 · v0.1.2 用户反馈 + Gate 1 改判 DNS-01（2026-11-16/17，/pipeline session 轨）

> 设计输入：PageSpec site-mgmt v1.2×2（⚠️A18/A19/A20）/ env-mgmt v1.0×2 / panel-core v1.2×2 /
> account-auth v1.3+v1.1；数据源 api-site-mgmt.md v2.0 · api-env-mgmt.md v1.0 · api-panel-core.md v2.2（D-P18）。

- [x] T-SM1 · site-mgmt 前端增量（v1.1+v1.2 合并落码）
  - types/site.ts：SiteListItem 聚合化（去顶层 siteId、+blocks: SiteBlock[]，D-17）+ CertRequestRequest 扩展（siteId/domains 二选一+dnsCredentialId）+ DnsCredential/Replace/Renew 全套类型 + CERT_ERROR_TEXT 扩 CERT_008~010；enums.ts：AcmeChallenge +dns_01、DNS_PROVIDER 新增
  - api/site.ts：23 Action（+certRenew/certReplace/dnsCred×3；certRequest 签名对象化）
  - 站点列表（views/site-mgmt/index.vue）：聚合行（监听列「80 / 443 ssl」合并）+ 行展开 blocks 块清单（siteId/listen/enabled/证书引用级明细）+ 组级启停（blocks 顺序逐块、已处目标态跳过、失败停止并刷新）+ rowKey 聚合键；SiteDetailDrawer/CertDeployModal/BackupJobDrawer 寻址改 blocks[0].siteId；stores/site.ts findBySiteId 块级查找
  - 证书页：申请弹窗重写（三挑战方式文案〔文件验证 HTTP-01/TLS-ALPN/DNS-01〕+域名来源二选一切换〔手动模式含 *.domain 泛域名〕+DNS 凭证选择〔空清单引导配置、CERT_009 弹窗引导〕）；operList「更新证书」（acme 行 valid/expiring_soon/renew_failed，取代续期重试渲染；D-18 失败分流文案「原证书仍有效」）+「替换证书文件」（imported 行，CertReplaceModal：PEM 粘贴+备份/私钥范围声明+新元数据呈现）；工具栏「DNS 凭证」（DnsCredentialsModal：列表零回显+provider 驱动新建表单〔cloudflare/aliyun/dnspod〕+删除引用警示 I-C01）
- [x] T-ENV2 · env-mgmt 前端新模块
  - types/env.ts（通道/条目/任务/服务操作类型；children:null 契约注释）+ api/env.ts（10 Action）+ stores/env.ts（全景成败流〔listError 如实〕+任务清单筛选+详情 5s 轮询终态即停 onUnmounted 由页面清理）
  - views/env-mgmt/index.vue：页头通道状态条+六环境卡片网格（实况 tag〔installed=null「探测不可用」〕+在途标记查看引导+操作区 admin 专属：安装/升级 NPopconfirm、卸载强确认 NModal 两段警示+输入环境名锁定、服务启停自启组）+ EnvTaskDrawer（历史筛选列表+详情输出尾部等宽块）
  - 路由 /env（meta.title）+ vite dev proxy /env + MainLayout MENU_ICONS env 映射
- [x] T-IA2 · B 批 IA（v0.1.2 反馈 5-7 项，D-P18/方案一）
  - MainLayout：顶栏标题=当前页面标题（headerTitle computed：路由 meta.title 优先→菜单树含分组遍历兜底→「斗拱面板」；替换硬编码「账户与安全基座」——反馈第 5 项根因 MainLayout.vue:182）；children 分组渲染既有支持（toMenuOptions 递归+children:null 双防护）直接生效
  - settings/index.vue：四分组重排（常规[语言]/网络与访问[监听·入口·域名]/安全与证书[HTTPS·证书·会话]/关于[更新检查]，Card 语义编号不变+分组标题视觉层级——PageSpec panel-core v1.2）
  - account-auth 三列表页 loadError 错误态（user-list/session-list/audit-log-list：NAlert+重试，不呈现裸空表格——反馈第 5 项「正文空白」修复，PageSpec account-auth v1.3 规范）
- [x] 门禁自验（2026-11-17 实跑 cwd=frontend/）：vue-tsc --noEmit=0、npm run build exit 0（30.0s）、vitest 15 文件 174 用例全过（+env store 4 用例：loadList 成败流/taskFilter/clearTaskDetail 幂等）、产物同步 backend/web/dist（make web）+ 同步后 go build ./...=0；F-01~F-05 禁项 grep 0 命中（any/原生 alert·confirm/views 层 fetch/定时器不配对清理/Options API——增量代码未引入）

# 增量轮 · W1 实机冒烟缺陷修复（2026-11-17，/pipeline session 轨）

> 设计输入：PageSpec env-mgmt admin/readonly v1.1；数据源 api-env-mgmt.md v1.1（⚠️A8/A9/A10，用户确认 W1~W5）。

- [x] T-ENV4 · env-mgmt 前端增量（三态+MongoDB）
  - enums.ts：EnvType +mongodb（七值，S8 四方同值）+ ENV_TYPE 字典项
  - views/env-mgmt/index.vue：installedText 三态精确化（null 且通道可用=「探测不可用」橙/通道不可用=「未探测」灰——页头横幅承载通道语义不重复/false=「未安装」）；安装·升级 Popconfirm 文案补第三方源代配说明（MongoDB/RHEL 系 Docker CE）；卸载警示二补 MongoDB、提交文案补源文件保留说明；七条目网格注释与页头注释 v1.1
  - stores/__tests__/env.test.ts：载荷升七条目（+mongodb 卡片）与全名 unitName（nginx.service/mongod.service——D-13 回归）
- [x] 门禁自验（2026-11-17 实跑 cwd=frontend/）：npm run build exit 0（vue-tsc --noEmit + vite build 24.8s）、npx vitest run 16 文件 174 用例全过（env store 载荷升七条目含 mongodb 卡片与全名 unitName）、产物同步 backend/web/dist（make web）+ 同步后 go build ./...=0；F-01~F-05 禁项 grep 0 命中（改动面未引入 any/原生 alert·confirm/views 层 fetch/Options API）

## 增量轮 · 安装后配置就绪（2026-11-17，api-env-mgmt v1.2 / PageSpec v1.3）

- [x] T-ENV-F1 · env-mgmt 引导结果呈现（D-18/⚠️A14，无新 Action/路由）
  - types/enums.ts：+BootstrapStatus/BOOTSTRAP_STATUS（succeeded=已就绪 success/failed=引导失败 warning〔包已装故非红〕/skipped=跳过 default；与 env_task_status 独立）
  - types/env.ts：EnvTaskItem +bootstrapStatus: BootstrapStatus|null +bootstrapNote: string|null（null=无引导步骤）
  - views/env-mgmt/index.vue：任务清单 +「引导」列（bootstrapStatus 非空→NTag colorTag+NTooltip note；null→「—」不渲染角标）；NTooltip/BOOTSTRAP_STATUS import
  - views/env-mgmt/components/EnvTaskDrawer.vue：详情 +引导结果横幅（succeeded=NAlert success「配置就绪」+note+「前往数据库管理」router-link /databases；failed=NAlert warning「已安装·引导失败」+note+重试指引文案〔readonly 无恢复按钮，负空间〕；skipped=NAlert info「保守跳过」+note）；输出尾部标题补 [bootstrap] 行注记；boot-link/boot-hint 样式
  - 测试：types/__tests__/env.test.ts S8 锚点 6 用例（env_type 七值/env_task_action/env_task_status/package_manager_family/bootstrap_status 三值+颜色+独立维度）；stores/__tests__/env.test.ts +引导字段流 1 用例（loadTaskDetail 透传 bootstrapStatus/bootstrapNote，status=succeeded+bootstrapStatus=failed 独立）+既有 fixture 补两字段
- [x] 门禁自验（2026-11-17 实跑 cwd=frontend/）：npx vue-tsc --noEmit exit 0、npx vitest run 18 文件 195 用例全过（+7 本轮）、npm run build exit 0（25.11s，chunk 体积警告既有 INFO）、产物同步 backend/web/dist + 同步后 go build ./...=0；F-01~F-05 禁项 grep 0 命中（改动面）；Action/路由/表单零变更（引导=worker 机制+OHS，结果经既有 task/detail 呈现，S7 10/10 不变）

# 新模块 · db-tools 数据库工具集成（2026-11-19，前端编排 F01~F07）

> 设计输入：PageSpec db-tools admin/readonly v1.1（ask 称 v1.0，仓内最新 v1.1 含 dbtoolReopen
> GET 重定向落地声明——非前端 fetch Action，无对应函数/路由）+ database-mgmt v1.5 §6.8 高级入口；
> 数据源 api-db-tools.md v1.2（面板面 9 接口=8 fetch Action+reopen GET 落地；内部端点 2 非前端 Action）
> + D0 d0-clarification-db-tools-integration-2026-11-19.md（Q1~Q3 拍板+安全底线）。
> 后端 db-tools 模块尚未落仓（INDEX backend=todo）——前端按契约先行（database-mgmt v1.4 先例）；
> 菜单经 ModuleMenuRegistry 构建期登记（main.go，Order 550 位于数据库 500 之后，两角色可见）。

- [x] F01 · 模块分析：tool-list=hybrid（工具卡片网格两条目+任务 Drawer 双区）；Pinia dbtoolStore
  （跨页面共享：database-mgmt 高级入口同源消费工具全景，6.8 懒加载）
- [x] F02 · types/dbtool.ts（DTO 逐形状 api v1.2：DbToolItem 含 boundInstanceId/running 三态/depsMissing；
  可空显式 |null——installedVersion/boundInstanceId/running/instanceId/startedAt/finishedAt/error/tokenExpiresAt；
  打开响应仅 url+tokenExpiresAt、轮换仅 rotatedAt 无口令字段 I-02）+ DBT_ERROR_TEXT 12 码 + dbtErrorText/
  dbtReasonOf/dbtMissingOf/dbtTaskIdOf 收窄 + 纯函数助手（toolForEngine 引擎映射〔redis→null OUT〕/
  depMissingText〔env_type displayName 透传，node 未知值原样不硬编码 D-18〕/depsMissingSummary/
  installedStateTag/runningStateTag 三态/depsReadyTag/isDbToolTaskInFlight/openToastText/instanceIdentityText）；
  enums.ts +DbToolType/DbToolTaskAction/DbToolTaskStatus 三字典（S8 池同值）+AUDIT_ACTION_TEXT +dbt_* 6 码
- [x] F03 · api/dbtool.ts：8 fetch Action（dbtoolList/Install/Upgrade/Uninstall/TaskList/TaskDetail/Open/Rotate；
  POST 经 http.ts 统一注入 X-CSRF-Token）；reopen 非 fetch Action 无函数（浏览器 302 顶层导航，PageSpec 第 2 节）
- [x] F05 · stores/dbtool.ts：全景投影缓存（loadList 成败流 listError/generatedAt/loaded）+ensureLoaded 懒加载
  （高级入口 6.8 步骤 1）+findByType+任务清单筛选（toolType/status，pageSize=50）+详情 running/pending 5s 轮询
  终态即停+终态跃迁重拉全景与清单（4.3，env-mgmt 先例）+refreshAfterWrite；onUnmounted 清理由页面承载
- [x] F04 · views/db-tools/index.vue：页头 NAlert 说明条（gating 安全口径+轻量入口并存 Q3）+刷新+generatedAt
  「探测于 HH:mm:ss」；卡片网格（displayName+toolType tag+targetEngines 引擎色 tag/描述+目录版本/部署状态/
  运行态三态〔已装才呈现，env-mgmt v0.1.4 先例〕/mongo_express 绑定实例反查 identityKey/依赖就绪度+depsMissing
  清单〔env→/env 链接、extension→补装指引〕/在途标记查看引导）；操作区 admin only（readonly 整区不渲染）：
  安装（phpMyAdmin NPopconfirm/mongo-express ToolInstanceModal 实例选择〔credentialsSet=false 禁用+tooltip+
  /databases 链接〕；depsReady=false 禁用+tooltip 缺失清单）/打开（phpmyadmin 实例选择单实例免弹窗、
  mongo_express 直开；window.open noopener 新标签页 4.4 裁定；令牌 60s toast）/升级 NPopconfirm（DBT_011 提示）/
  卸载强确认 NModal（两段警示〔功能影响+数据保全绝不删数据〕+输入工具显示名锁定 ⚠️A5/D-15）/轮换凭据
  NPopconfirm 仅 mongo_express（D-08/DBT_009，rotatedAt 呈现无口令）；在途变更按钮禁用（I-06）；
  DBT 错误分流（001 内联清单/003 查看任务引导/004 引导安装/006 配置凭据引导/011/012 reason）；
  components/DbtoolTaskDrawer.vue（历史筛选列表〔ID link/failed error tooltip〕+详情概要/失败原因/输出尾部
  等宽块+手动刷新，两角色可看）+ components/ToolInstanceModal.vue（安装/打开共用实例选择器）
- [x] database-mgmt 高级管理入口（v1.5 §6.8，admin only）：components/AdvancedManageEntry.vue 共用组件
  （懒加载 dbtoolStore.ensureLoaded→引擎映射→未装引导弹窗〔依赖清单+/env 链接+到工具管理安装〕/
  运行态 false/null 提示+到工具管理查看+重试打开/mongo-express boundInstanceId 绑定校验〔不一致明示绑定实例
  identityKey 反查+仍要打开/到工具管理重新部署二选〕/已装运行中 dbtoolOpen→window.open noopener；
  tooltip 安全口径文案；DBT_004/006 分流；readonly 角色兜底不渲染）；三处接线：db-list 实例行 operList
  （redis 行无入口 OUT，操作列 240→330/scrollX 1260→1350）+mysql 库行（260→320/scrollX 700→760）+
  mongo 库行（200→280/scrollX 820→900）；readonly 三处均不渲染（负空间）
- [x] F06 · 路由 /db-tools（meta.title 数据库工具，requiresAuth 继承布局，两角色同路由组件内子集）+
  vite dev proxy /dbtool + MainLayout MENU_ICONS dbtool→ConstructOutline + 后端 main.go ModuleMenuRegistry
  登记（Key db-tools/数据库工具//db-tools/icon dbtool/Order 550/两角色——工具本体路径与 reopen 非 SPA 路由，
  gating 网络层闸门，前端无守卫承载）
- [x] 测试：types/__tests__/dbtool.test.ts 26 用例（S8 三字典锚点/toolForEngine 四引擎/依赖文案 env 透传 node/
  三态助手/openToastText/instanceIdentityText/DBT_001~012 全覆盖防缺码/reason·missing·taskId 收窄）+
  stores/__tests__/dbtool.test.ts 9 用例（loadList 成败流 api v1.2 形状/ensureLoaded 懒加载仅首拉/findByType/
  taskFilter 联动/终态跃迁重拉/首拉终态不重拉〔面板重启中断 error 透传 I-09〕/clearTaskDetail 幂等/refreshAfterWrite）
- [x] F07 · 门禁自验（2026-11-19 实跑）：npm --prefix frontend run build（vue-tsc --noEmit + vite build）
  exit 0（35.06s，chunk 体积警告既有 INFO）；npm --prefix frontend run test（vitest run）21 文件 264 用例全过
  （229 既有+35 新增）；F-01~F-05 grep 全 0 命中；dist 同步 backend/web/dist（rm -rf + cp -r + .gitkeep，
  Makefile web 同步骤）；go -C backend build ./... + vet ./cmd/dougong/ exit 0（首跑曾因并行 env-mgmt Node
  后端工作流 mid-edit vendorrepo.go 编译失败，非本轮改动，复跑全绿）
- 偏差登记：①ask 称 PageSpec v1.0，仓内最新 v1.1（+dbtoolReopen 声明）——按 v1.1 落码，reopen 无前端函数/路由；
  ②后端 db-tools HTTP 模块未落仓（backend=todo），前端按契约先行（v1.4 先例），菜单登记不依赖模块挂载；
  ③env_type node 为 env-mgmt 待同步增量（api-env-mgmt 仍七值）——depsMissing 透传呈现经 dictItem 兜底原值，
  不硬编码七/八值（D-18）；④readonly 页面可达（ADR-018 目录/任务全可看，PageSpec 第 7 节两角色同菜单项），
  负空间=操作区整区不渲染+高级入口不渲染+工具本体 gating 不可达（ask「工具管理/入口不可达」按工具访问面解读）

---

# 增量 · db-tools PageSpec v1.2 自动 nginx 落地呈现（2026-11-19/20 前端编排）

> 设计输入：PageSpec db-tools admin/readonly v1.2（02-detailed/interaction/{admin,readonly}/db-tools/）
> 数据源 api-db-tools.md v1.3（tool/list +landingPort/autoCreated additive 可空，D-19/I-14；
> D-22 reason 可见 task.error 全文；D-23 Open URL 端口口径后端权威）
> + D0 d0-clarification-dbtools-auto-landing-2026-11-19.md（Q1 自动落地 18090+域名联动/Q2 reason 可见/Q3 安全不变）
> Action/字典/路由零变更（S7 9/9 不变，零新接口）；readonly 负空间 6 不变（访问形态/reason/放行提示只读呈现同等）

- [x] F02 · types/dbtool.ts：DbToolItem +landingPort: number|null / autoCreated: boolean|null
  （api v1.3 additive 可空逐形状：未装=null/null；已装=siteRef 投影，旧档案缺省 0/false 不虚构非零端口）；
  +DBTOOL_LANDING_PORT=18090（api D-13 TOOL_LANDING_PORT 同值，仅静态引导文案用）+DBTOOL_PATH_PREFIX
  两工具路径前缀（TOOL_PATH_PREFIX_* 同值，展示引导用——实际打开 URL 后端权威不拼接 D-23）；
  +landingTag/landingAddress/landingHint 三纯函数（≠0→info「独立访问端口 {port}」+http://{hostname}:{port}{prefix}
  +放行提示〔hostname=window.location.hostname，IP 直连呈现 IP/绑域名呈现域名〕；0→default「面板域路径访问」；
  null/未装→null 整块不渲染）；+installReadyAlertText（install succeeded+autoCreated=true+landingPort≠0→
  「工具已就绪：请放行工具端口 {port}…访问地址 http://{hostname}:{port}/dbtool/...（绑定域名后为 http://域名:{port}/...）」）；
  +dbtFailureGuide（error/reason 文本关键词：被占用→release-port/候选→site-landing）；
  dbtErrorText DBT_012 多候选 reason 追加「请到站点管理明确落点后重试」引导（端口占用 reason 后端文案已含释放指引不叠加）；
  DBTOOL_PAGE_INTRO 修订（工具本体仅监听本机+自动端口 18090 每请求会话校验需放行+绑域名仅域名访问，PageSpec 4.1）
- [x] F04 · views/db-tools/index.vue：卡片+访问形态区块（在途标记后、操作区前——两角色同等呈现，
  readonly 纯观测信息不隐藏；landingOf 聚合三助手模板单调用）；安装确认文案两工具+自动建块说明
  （phpMyAdmin 改函数含 catalogVersion+「若面板尚无域名 nginx 落点（IP 直连形态）将自动创建独立访问块（端口 18090），
  安装成功后需放行该端口」；mongo-express 同口径追加）；卸载警示一+「两工具均卸载后自动移除独立访问块（端口 18090 失效）；
  既有面板域访问块不受影响」（D-19/I-C04）；打开分发注释扩 D-23 端口口径+跨端口 host-only cookie 论证
  （代码本已 window.open(res.url) 后端权威不拼接，零行为变更）；failed 行 error tooltip 全文含 reason（D-22）
- [x] F04 · components/DbtoolTaskDrawer.vue：详情区顶部+安装成功放行 NAlert success
  （installReadyText computed：currentTask+store.findByType 最新投影〔终态跃迁重拉判定〕+window.location.hostname）；
  失败原因 NAlert error 全文呈现（既有）+引导行（release-port→「请释放端口后重试」/site-landing→
  router-link /sites「到站点管理明确落点」）；defineModel show 回写口径不变；readonly 同等呈现无操作按钮
- [x] 测试：types/__tests__/dbtool.test.ts +23 用例（v1.2 常量锚点 3/访问形态 9〔含 null 判空/未装/端口投影不硬编码〕/
  安装成功放行提示 6〔动作/终态/autoCreated false·null/port 0·null/档案缺失〕/dbtFailureGuide 3/
  DBT_012 reason 细分引导 2——多候选追加引导+端口占用全文即引导）；stores/__tests__/dbtool.test.ts
  okPayload +landingPort/autoCreated（已装 18090/true、未装 null/null）+透传断言 4（JSON null≠undefined）
- [x] F07 · 门禁自验（本轮实跑）：npm run build（vue-tsc --noEmit + vite build）exit 0（28.26s，chunk 体积警告既有 INFO）；
  npx vitest run 21 文件 288 用例全过（265 既有+23 新增）；F-01~F-05 grep 全 0 命中；
  dist 同步 backend/web/dist（rm -rf assets + cp -r frontend/dist/. + diff -rq 仅 .gitkeep 差异）；
  产物锚点核验（dbtool chunk 含「独立访问端口」「请放行工具端口」/db-tools chunk 含卸载清块警示）
- 如实声明：go -C backend build ./... 本轮失败——internal/service/dbtools/inject.go:84 s.autoCreateLanding
  undefined（并行后端 v1.3 自动落地工作流 mid-edit，inject.go/consts.go 工作区已改未落齐，非本轮前端改动——
  本轮仅触 frontend/src 与 backend/web/dist 资产）；编译门控归脚本统一跑（后端落齐后复跑）
- 偏差登记：无（PageSpec v1.2/api v1.3 逐条落码；安装成功提示地址用实际工具路径前缀替代文档「dbtool/...」占位，同口径更精确）

## app-mgmt 前端增量（2026-11-20，PageSpec admin/readonly v1.0 + api-app-mgmt v1.0）

- [x] F01 · types/app.ts（DTO 逐形状可空显式|null：AppItem 实况六字段/PythonReadiness 能力位/任务 retryable）+ APP_ERROR_TEXT 12 码文案（人话化）
- [x] F02 · api/app.ts 16 Action 与 api §4.3 一一对应（S7 无虚构）
- [x] F03 · enums.ts：APP_TASK_ACTION/APP_TASK_STATUS/APP_START_MODE 三字典入册（S8 池同值）+ EnvType 八→九值 +python（v1.5 五方同值同步，env.test 断言更新）
- [x] F04 · stores/app.ts（全景成败流/任务筛选透传/详情 5s 轮询终态即停+终态跃迁重拉——env 先例）+ views/app-mgmt/index.vue hybrid（页头就绪度状态条+应用表格操作列 admin only+创建向导 Modal 两分组条件显隐+删除强确认 NModal 两段警示/purgeDir 默认关/输入锁定+运维 Drawer 三 Tab〔概要/参数/日志——参数与日志 admin 专属 ⚠️A8〕+任务 Drawer 双区 retry 按钮态）+ 路由 /app + MENU_ICONS apps
- [x] F05 · 测试：stores/__tests__/app.test.ts 4 用例（成败流/保留上一投影/终态跃迁重拉/筛选透传）+ env.test ENV_TYPE 九值更新
- [x] 自验：vue-tsc+vite build exit 0；vitest 22 文件 292 用例全过；dist 同步 backend/web/dist 后 go build=0
- [x] 偏差登记：A-F1 AppItem 表格列（非卡片网格——应用为动态清单非固定条目，沿 PageSpec §4.1 表格形态）；A-F2 readonly「站点」列保留已建站链接（站点管理只读视图可达）


## db-tools 落地块 HTTPS 前端增量（2026-11-28，api-db-tools.md v1.4 D-24 联动）

- [x] F01 · types/dbtool.ts：DbToolItem +landingTlsPort: number|null（D-24 additive 可空，JSON null≠undefined 显式判空）+DBTOOL_LANDING_TLS_PORT=2087 静态引导常量+DBTOOL_PAGE_INTRO 两形态端口口径（IP 形态 18090/绑域名 HTTPS 形态 2087，说人话无内部术语）+四助手自适应（landingTag HTTPS 形态标注「独立访问端口 2087（HTTPS）」/landingAddress https://域名:2087/landingHint 放行 2087/installReadyAlertText scheme+port 自适应）
- [x] F02 · 测试：types/__tests__/dbtool.test.ts +4 用例（HTTPS Tag/HTTPS 地址两工具/HTTPS 提示/HTTPS 安装成功文案）+夹具 landingTlsPort:null；stores/__tests__/dbtool.test.ts 夹具补字段（null 透传沿 v1.3 判空纪律）
- [x] 自验：npm run typecheck=0；vitest 37 文件 544 用例全过
- [x] 偏差登记：卡片地址行/放行提示为呈现口径——打开 URL 以后端 dbtoolOpen 权威下发为准（D-23 口径不变，前端不拼接不修改〔含 signon 令牌片段〕直接 window.open noopener）；v0.6.7 visit-urls 自适应话术与本轮 https:2087 形态并存（landingTlsPort≠null→HTTPS 话术分支）

## v0.7 增量（cron-backup + database-mgmt，2026-11-30，api-cron-backup.md v2.1 / api-database-mgmt.md v2.7 / api-db-tools.md v1.9）

> 设计输入：PageSpec cron-backup admin/readonly v1.1（02-detailed/interaction/{admin,readonly}/cron-backup/）
> + PageSpec database-mgmt admin v1.7 / readonly v1.7（高级入口 credentialStale 短提示；v1.6 三写点工具联动提示）
> + api-cron-backup.md v2.1（D-15 detail 回填唯一来源 / D-16 启停 / D-17·D-18 MongoDB 备份与可备份门槛）
> + api-db-tools.md v1.9（tool/list credentialStale，D-28⑦）
> + Gate 1 报告 05-reports/gate1-v07-cron-backup-database-mgmt-2026-11-30.md（WARN 均为文档侧指针订正，无前端落码项；W-05 空列表行为本页沿用既有空态零改动）
> 后端同轮并行（契约先行）：api 层/类型/视图按文档落码，vitest 覆盖纯函数与 store 逻辑，不为本轮联调改后端。

- [x] F01 · types/cron.ts：BackupJobListItem +enabled:boolean、BackupSourceRef +engine:string|null（list sourceSummary 与 run detail sources 共用）；+BackupJobDetailData/BackupJobDetailSourceItem（detail sourceItems database 项带 engine，database 仅指定库时下发）；+BackupJobEnableReq/DisableReq/Result（data={jobId,enabled}）
- [x] F02 · utils/cronback.ts：normalizeSourceRef +engine 归一（缺失/null→null，后端并行期如实降级）；normalizeBackupJobListData +enabled 归一（显式 false 才算停用——后端未发字段时沿 v0.6 全启用行为，不虚构停用）；+normalizeBackupJobDetail（sourceItems engine 归一）；+engineDisplayLabel（db_engine 字典映射）/+sourceRefText（MongoDB 整实例 ref「·*」→「·全部库」）/+detailSourceRefText（detail sourceItems → 呈现引用，无实例名以「实例 #id」如实）
- [x] F03 · api/cron.ts：+backupJobDetail（GET /cron/backup-job/detail?jobId=，归一后返回）/backupJobEnable/backupJobDisable（POST /cron/backup-job/{enable,disable}）；头注释 15→18 Action（S7 18/18）
- [x] F04 · stores/cron.ts：+backupJobDetail/backupDetailLoading/backupDetailError 通道（loadBackupDetail；CB_004→error 通道由 Drawer 组件提示+关抽屉+重拉清单）；clearBackupDetail；open/closeBackupForm 与 resetBackupView 配对清 detail 态；inFlight 注释 9→11 写 Action（+backup-enable:{id}/backup-disable:{id}）
- [x] F05 · views/cron-backup/backup/index.vue：+「状态」列（admin 受控 NSwitch+文案 Tag：开→直接 backupJobEnable、关→NPopconfirm 确认后才 backupJobDisable，请求期间开关 loading+行内其余按钮禁用，失败开关回原值；readonly 仅 NTag——负空间 12 项之一）；调度列停用态「已停用，不调度」；备份源 Tag 引擎显示名前缀（engine null→「实例已移除」灰 Tag）；readonly 任务表操作列改渲染「详情」（v1.1 起不再整列消失）；立即备份对停用任务可用（既有恒显即满足）
- [x] F06 · BackupJobDrawer.vue：编辑态按 backupJobDetail 回填（触发→抽屉 loading→detail→逐字段还原：sourceItems 按 path/instanceId 归并为动态行、targetConfig 按 targetType 还原〔rsync port 服务端已归一 22〕、联动清单拉取后「已不存在」值以灰色禁用项保留可见）；删除原「整体替换提示」NAlert；+启用状态只读行（不可在抽屉内修改，停用态说明文案）；MongoDB 备份源（实例下拉仅列 engine∈mysql/mariadb/mongodb、socket 方式 MongoDB 选项禁用+tooltip、库清单 mongodb 走 mongoDatabaseList / mysql 族走 databaseList、未选库=整实例）；CB_001 sourceItems 字段 message 以 message.error 呈现服务端原文（不再加字段名前缀）
- [x] F07 · +components/BackupJobDetailDrawer.vue（readonly 备份任务详情只读抽屉，v1.1：触发→抽屉→backupJobDetail→NDescriptions 只读呈现，无任何操作按钮；CB_004→warning+关闭+重拉）；RunDetailDrawer.vue：源明细带引擎显示名（engine null→「实例已移除」）+MongoDB 整实例 ref「·全部库」+产物清单含 mongo-*.archive.gz 时表尾还原提示
- [x] F08 · types/dbtool.ts：DbToolItem +entryPathStale/credentialStale/landingLoaded: boolean|null（api-db-tools v1.7/v1.9 additive 可空，未装=null；phpmyadmin credentialStale 恒 null）+DBTOOL_CREDENTIAL_STALE_HINT 常量（PageSpec 6.8 步骤 7 中性口径）；AdvancedManageEntry.vue：credentialStale===true 时 doOpen 前先出 message.info 短提示（不阻断不弹窗，同步耗时由按钮 loading 覆盖；entryPathStale 不在本模块呈现）；InstanceCredentialsModal.vue/mysql/index.vue：保存成功按引擎追加「已部署的数据库工具下次打开时将自动使用新的登录信息/新密码」（redis 不追加、DBM_019 分支不追加——v1.6，纯函数 toolLinkageHintFor 入 types/database.ts 供测试）
- [x] F09 · 测试：utils/__tests__/cron.test.ts +归一与呈现助手（engine 缺失→null/「·*」→全部库/enabled 归一/detail ref 文本）；stores/__tests__/cron.test.ts +loadBackupDetail 成败流与 CB_004 通道/关闭清态；types/__tests__/dbtool.test.ts +credentialStale 提示文案锚点+三字段 null 透传；types/database.test.ts +toolLinkageHintFor 引擎分叉
- [x] F10 · 门禁自验：npm run typecheck / npm run test / npm run build + frontend-rules §6 F-01~F-07 扫描；入口可达性核对（触发→弹窗→Action→端点）逐项记录于报告
- [x] F10 · 门禁自验实跑（2026-12-01，frontend/ 下）：
  `npm run typecheck`（vue-tsc --noEmit）exit 0；
  `npm run test`（vitest run）37 文件 562 用例全过（544 既有+18 新增）；
  `npm run build`（vue-tsc && vite build）exit 0（30.96s；backup chunk 30.84 kB；500kB 警告为既有 monaco/echarts/history 块非本轮产物）；
  frontend-rules §6 扫描：F-01（无 Options API）/F-02（无裸 any）/F-03（请求只走 api 层）/F-04（无混入组件库）/F-05（无原生弹窗）grep 全 0 命中；F-07 文案人工逐条+grep（字符串字面量无感叹号/emoji/内部术语——「纳管/凭据/治理/幂等/落点/终态/令牌/透传」均 0 命中；新增文案「已启用/已停用/已停用，不调度/工具保存的登录信息与实例当前不一致，正在自动同步，请稍候/已部署的数据库工具下次打开时将自动使用新的登录信息/新密码/MongoDB 归档为 mongodump 格式…」逐条说人话）
- [x] 入口可达性核对（触发→弹窗→Action→端点；详见本轮报告）：
  ①状态列开关开=点击 NSwitch（受控 :value）→ backupJobEnable → POST /cron/backup-job/enable（1 写）；
  ②状态列开关关=点击 NSwitch → 仅记录目标行（受控 NPopconfirm show）→「确认」→ backupJobDisable → POST /cron/backup-job/disable（1 写；取消/点外不发请求；确认按钮不自带其他执行）；
  ③编辑=操作列「编辑」→ Drawer（表单 loading）→ backupJobDetail → GET /cron/backup-job/detail（读）→ 保存 → backupJobUpdate → POST /cron/backup-job/update（1 写，不含 enabled）；
  ④立即备份=操作列 → backupJobRun → POST /cron/backup-job/run（既有，1 写；停用任务恒可用）；
  ⑤readonly「详情」=操作列 → 只读抽屉 → backupJobDetail → GET（读；抽屉无任何写按钮）；
  ⑥credentialStale 提示=点击「高级管理」→ dbtoolList（GET 懒加载）→ true 时 message.info（无请求）→ dbtoolOpen → POST /dbtool/access/open（1 写；无独立「同步」按钮）；
  同一组件（任务表/状态列）按行 id keyed；一次点击均只触发一个写请求
- [x] 偏差登记（编号接续 frontend/tasks.md 既有 A-xx）：A-F3 readonly 详情抽屉源引用以「实例 #id·库/全部库」如实呈现（PageSpec 写「实例名·库名」——实例显示名跨域不可得，不虚构，D-12 同判）；A-F4 enabled/engine 并行期归一口径：服务端字段缺失时 enabled 视为 true（迁移 021 DEFAULT 1 同语义）、engine 归 null（如实降级），仅显式值生效；A-F5 编辑回填 database 项对已被移除实例不回拉库清单（detail 值保留为选中值+「已不存在」禁用项，操作者移除或替换，服务端 CB_001 兜底）；A-F6 停用确认采用受控 NPopconfirm（PageSpec 未规定受控细节——开关点击关闭只记录目标行，确认层取消/点外不发请求）
- [x] 未完成项与交接：①backend/web/dist 未同步（brief 门禁未列；后端子代理并行 mid-edit，归集成轮 `make web` 统一步骤）；②本机后端 detail/enable/disable 新接口未就绪（契约先行——api 层/类型/视图按 api-cron-backup.md v2.1 落码，vitest mock 覆盖，联调归 Gate 2）；③db-tools 工具页的 entryPathStale/landingLoaded 呈现归 R4（本轮仅在 types/dbtool.ts 登记三字段+注释），credentialStale 高级入口提示已在本轮落码；④cron.mongodump_bin/cron.journalctl_bin 配置键为后端侧，前端零承载

## v0.7 增量（file-manager + terminal，2026-11-30，api-file-manager.md v1.2 / api-terminal.md v1.5）

> 设计输入：PageSpec file-manager admin v1.3 / readonly v1.3（02-detailed/interaction/{admin,readonly}/file-manager/）
> + PageSpec terminal admin v1.4 / readonly v1.2（4.4 粘贴确认、4.5 容器内终端窗口复用约定）
> + api-file-manager.md v1.2（chmod +recursive additive、trash/list +source/+sourceRef；TrashIntake 进程内契约无前端承载）
> + api-terminal.md v1.5（idle_warning 帧、ready 帧 limits +idleWarnSeconds/pasteConfirm、target 可选、container_exec/target_gone 增补值）
> + Gate 1 报告 05-reports/gate1-v07-file-manager-terminal-2026-11-30.md（W-07 粘贴确认回车不绑定「继续粘贴」照做；I-01 来源为模块常量非池枚举照做）
> 后端同轮并行（契约先行）：按文档契约编码，vitest 覆盖帧解析/阈值判定/分片，不为本轮联调改后端。

- [x] F01 · types/file.ts：TrashItem +source: string/+sourceRef: string|null（api v1.2 additive，null≠undefined 显式判空）；+TRASH_ENTRY_SOURCES 局部常量（file_manager→文件管理、site_mgmt→站点管理，未登记编码原样显示）+trashSourceText；EntryChmodData 扩 recursive/appliedCount/skippedCount/failedCount/failures（additive 缺省归一）；+chmodResultSummary/chmodFailureLines（部分失败汇总与递归成功文案，页面级 NAlert 数据源）；+CHMOD_RECURSIVE_LIMIT_TEXT（FILE_011 超限文案，data.reason 优先）
- [x] F02 · api/file.ts：entryChmod +recursive 可选布尔（仅 true 时携带——旧后端并行期零影响）
- [x] F03 · views/file-manager/components/ChmodModal.vue：「应用到目录内全部内容」NCheckbox（仅 directory 渲染、每次打开重置默认关、勾选后说明文字）；勾选后「保存」不提交先弹强确认 NModal（标题「应用到目录内全部内容」，仅「确认执行」发起 1 个 entryChmod recursive:true，「取消」回权限弹窗）；部分失败 message.warning + @partial 上抛页面级 NAlert（failures 至多 20 条）；FILE_011 data.reason 优先超限文案、FILE_013 沿既有文件系统错误分流
- [x] F04 · views/file-manager/index.vue：chmod 部分失败页面级 NAlert（warning 可关闭，行 mode 仍直更不整表重拉——刷新纪律 v1.2 行）
- [x] F05 · views/file-manager/trash/index.vue：「来源」列（删除人与删除时间之间，170px；file_manager 灰字「文件管理」/site_mgmt「站点管理 · {sourceRef}」/未登记编码原样；两角色可见——readonly 不减列）；scrollX 1020/900→1190/1070
- [x] F06 · types/enums.ts：TerminalEndReason +target_gone（warning，「容器已停止、重启或已删除，终端已断开」v1.4 口径）；TerminalIdentitySource +container_exec（对话框两 radio 硬编码不受影响，容器内终端 ready 帧回显专用）；isTerminal* 两个收窄同步
- [x] F07 · types/terminal.ts：TerminalLimits +idleWarnSeconds?/+pasteConfirm?（缺省容忍、出现即校验）；TerminalReadyData +target?（kind/id/name/shell 缺省容忍）；+idle_warning 服务端帧（remainingSeconds/thresholdSeconds/idleTimeoutSeconds 三 number）；parseServerFrame 白名单 +idle_warning 分支；+FRAME_DATA_LIMIT=16KB+splitUtf8Input（UTF-8 字节分片不在字符中间截断）；+pasteMetrics（CRLF 归一换行符数+1/Unicode 码点）+needsPasteConfirm（任一严格大于、0=该维度不设限、muted 短路、阈值缺省不确认不自设）+pasteConfirmText/+formatIdleRemaining/+idleRemainingSeconds
- [x] F08 · api/terminal.ts：+terminalSocketUrl/connectTerminalSocket（WS 地址与 query 参数化——4.5 容器内终端注入入口，同源地址带应用基址与 ws/wss 判定）；connectTerminalSession 改为薄壳委托（主机终端地址与 query 不变，base.test 锚点保持）
- [x] F09 · stores/terminal.ts：TerminalTab +idleWarning{remainingSeconds,startedAt}|null/+pasteConfirmMuted/+target/+title；createSession +endpoint 可选参数（wsPath/query/title——容器终端复用入口，缺省主机流程零变化）；idle_warning 帧→写 idleWarning（connected 才写）；sendInput 分片下发（splitUtf8Input 逐帧 input）且发出即清 idleWarning；sendResize 发出即清；markClosed 清 idleWarning；+setPasteMuted；新标签 pasteConfirmMuted 复位 false
- [x] F10 · components/AppTerminal.vue：+paste(text) expose（term.paste 原样送入保 bracketed paste 语义——确认后下发通道）
- [x] F11 · views/terminal/components/SessionPane.vue：+粘贴 capture 拦截（term-area paste preventDefault+stopPropagation→统计→超阈值且未静默弹确认、否则 term.paste 直发）；+粘贴确认 NModal（行数/字符数+「多行文本会被逐行执行」提示+灰字「只有点击『继续粘贴』才会粘贴；按 Esc 或关闭此窗口都不会粘贴。」+「本次会话不再提示」NCheckbox；「取消」/「继续粘贴」——后者非 primary、仅 @click 无 default/回车语义）；+空闲预告条（终端主体上方 NAlert warning，逐秒倒计时「因 30 分钟无操作，这个终端将在 … 后断开」→归零「即将断开…」+「继续使用」primary small 发 resize 帧+焦点回终端）；closed→弹窗关闭内容丢弃
- [x] F12 · views/terminal/index.vue：单实例 1s tick（存在 idleWarning 标签才起，onUnmounted 清理）；非激活标签标题橙色后缀「{m} 分钟后断开」（NTabPane #tab 插槽渲染）；标签标题 title??runUser；idleRemaining 传入 SessionPane
- [x] F13 · 缺陷：vite.config.ts 开发代理缺 /app 前缀（app-mgmt 接口走不通）——补齐与其余前缀同写法；先红后绿（devProxy.test.ts）
- [x] F14 · 测试：utils/__tests__/terminal.test.ts +帧解析（idle_warning/ready 新字段/target 容忍与拒畸）+枚举增补值+分片（边界/多字节/重组一致）+粘贴阈值判定矩阵+倒计时格式；types/__tests__/file.test.ts 新（来源列文案映射/未登记编码/chmod 汇总文案/超限文案）；stores/__tests__/terminal.test.ts 新（mock WS 通道：idle_warning 写入与续期清除/分片帧序列/静默开关生命周期/target 回显/endpoint 参数化传址）；api/__tests__/base.test.ts +connectTerminalSocket 自定义地址两态；src/__tests__/devProxy.test.ts 新（api 层用到的首段前缀 ⊆ vite proxy keys，先红后绿载体）
- [x] F15 · 门禁自验：npm run typecheck / npm run test / npm run build + frontend-rules §6 F-01~F-07 扫描；入口可达性核对（触发→弹窗→Action→端点）逐项记录于报告
- [x] F15 · 门禁自验实跑（2026-12-01，frontend/ 下）：`npm run typecheck` exit 0；`npm run test` 40 文件 610 用例全过（既有 584+新增 26：utils/terminal 帧解析+分片+阈值+倒计时、types/file 来源列+chmod 汇总、stores/terminal 15 用例、api/base +2 地址锚点、devProxy 2 用例）；`npm run build`（vue-tsc --noEmit && vite build）exit 0（30.80s；terminal chunk 311.64 kB；500kB 警告为既有 monaco/echarts/history 块非本轮产物）；F-01~F-05 grep 全 0 命中；F-07 文案逐条人工读+grep（新增文案「应用到目录内全部内容/将把权限 … 同时应用到…（目录内的符号链接不改动）/此操作会影响目录下的所有内容，且无法一键撤销。确认继续？/已生效 N 项，跳过 M 项（符号链接），失败 K 项/已应用到目录内全部内容：N 项/目录内条目超过 50000 项，无法一次性应用，请分目录操作/文件管理/站点管理 · 域名/因 30 分钟无操作，这个终端将在 … 后断开/继续使用/即将断开…/确认粘贴/即将向终端粘贴 N 行、M 个字符的内容。多行文本会被逐行执行/只有点击「继续粘贴」才会粘贴；按 Esc 或关闭此窗口都不会粘贴。/本次会话不再提示/继续粘贴/容器已停止、重启或已删除，终端已断开」逐条说人话，无感叹号/emoji/内部术语；字符串里的 `!` 命中均为代码 `!==` 非文案）
- [x] 入口可达性核对（触发→弹窗→Action→端点；详见本轮报告）：
  ①递归 chmod=行操作「权限」→ 权限弹窗（勾选框仅目录行渲染、每次打开重置默认关）→ 勾选后「保存」不提交只弹强确认 →「确认执行」→ entryChmod recursive:true → POST /files/entry/chmod（1 写）；未勾选「保存」→ 1 个 {path, mode}；确认框「取消」回权限弹窗不发请求；
  ②部分失败汇总=请求返回 code=0 且 failedCount>0 → @partial → 页面级 NAlert（warning 可关闭，只呈现不请求）；
  ③回收站「来源」列=只读渲染，无按钮；
  ④「继续使用」=点击 → sendResize（1 帧 resize，非写请求）→ 预告条随 store 清空隐藏；任意键/调整窗口（input/resize 帧）同样续期；
  ⑤粘贴确认=xterm 粘贴事件 capture 拦截 → 超阈值且未静默 → 弹窗（打开不写终端）→ 仅鼠标点击「继续粘贴」→ term.paste → onData → store 分片 input 帧下发；取消/Esc/关闭=丢弃零下发；「本次会话不再提示」仅当前标签（setPasteMuted）；
  同一组件多实例按 tabId/路径 keyed；一次点击均只触发一个写请求
- [x] 偏差登记（编号接续既有 A-xx）：A-F7 TerminalLimits/ready 帧新增 limits 字段（idleWarnSeconds/pasteConfirm/target）解析**缺省容忍**（PageSpec 仅对 target 明示「缺省容忍」；后端并行期旧 ready 帧不断开会话），出现即校验、畸形判违规；阈值缺省时粘贴确认不触发、空闲预告以 idle_warning 帧为准——前端不自设阈值（R-14）；A-F8 pasteMetrics 字符数按原始文本码点（D-11 仅对行数注记 CRLF 归一），行数按归一后换行符数+1；A-F9 粘贴确认「继续粘贴」用 default 样式 n-button（非 primary，Gate 1 W-07 建议）+ 仅 @click，无 default/回车语义；Esc（close-on-esc 默认开）与右上角关闭、点「取消」均走 cancelPaste 丢弃，零下发；A-F10 devProxy.test.ts 以「api 层使用的前缀 ⊆ vite proxy keys」结构断言承载先红后绿（红：`expected [ 'app' ] to deeply equal []`）——比逐条硬编码前缀清单可自愈后续新增模块；A-F11 无偿修整：ChmodModal 八进制行去掉「（仅作用目标自身，不递归）」旧口径文案（v1.1 已引入递归，文案失真）
- [x] 未完成项与交接：①backend/web/dist 未同步（归集成轮 `make web`，R1 同口径）；②本机后端 idle_warning 帧/recursive 参数/trash source 列未就绪（契约先行——按 api-file-manager.md v1.2 / api-terminal.md v1.5 落码，vitest mock 覆盖帧解析/阈值/分片，联调归 Gate 2）；③容器内终端入口（预检 + WS + 窗口外壳）归 R8 docker-mgmt——本轮已参数化：connectTerminalSocket(wsPath, query)（api 层，带应用基址）与 createSession(endpoint {wsPath, query, title})（store 层）、tab.title 标题注入、target 回显、SessionPane 预告条与粘贴确认随会话逻辑层通用；④「不再提示」按标签页（会话）作用域为 D0 §8.1 裁定，关闭标签即失效；⑤terminal 会话逻辑层若 R8 需要脱离终端页标签使用（独立窗口不建标签），届时可把 createSession 的 tabs 数组操作抽成会话注册表——本轮未做（本页仍以标签承载，避免过度设计）

## v0.7 增量（site-mgmt，2026-11-30，api-site-mgmt.md v3.1）

> 设计输入：PageSpec admin site-mgmt v1.5 / readonly v1.4（02-detailed/interaction/{admin,readonly}/site-mgmt/）
> + api-site-mgmt.md v3.1（D-22 include 检测 / D-24 来源 / D-25 删除 / D-26 移出管理 / D-27 安全响应头；SITE_015~020；2026-11-30 用户裁决：根目录移入回收站 TrashIntake）
> + Gate 1 报告 05-reports/gate1-v07-site-mgmt-2026-11-30.md（W-02 统一判据 / W-05 coverage.reason 直呈 / W-06 SITE_005 unmanaged / W-08 回收站还原文案带前提 / I-06 SITE_004 后确认禁用与 root_trash_skipped 走通用分支，均照做）
> 后端同轮并行（契约先行）：本机 remove-preview/delete/unmanage/manage/security-headers 未注册，按文档契约落码，vitest 覆盖纯函数与 store，不为联调改后端。

- [x] F01 · types/site.ts：SiteListItem +origin/legacy/siteType/loaded；SiteListData +coverage/unmanagedItems；SiteDetail +securityHeaders；SiteCreateResult +sourceDir；+SiteCoverage/UnmanagedSiteItem/RemovePreviewData/DeleteRequest·Result·Warning/UnmanageResult/ManageResult/SecurityHeadersResult；+isSiteDuplicateData（SITE_005 data 收窄）+SITE_ERROR_TEXT 015~020+五态提示/兜底文案/warnings 文案/解锁判定/加载标记等纯函数
- [x] F02 · enums.ts：SITE_ORIGIN / INCLUDE_COVERAGE_STATUS 两字典入册（池同值）
- [x] F03 · api/site.ts：+siteRemovePreview/siteDelete/siteUnmanage/siteManage/siteSecurityHeaders 五 Action（头注释 23→28 S7）
- [x] F04 · stores/site.ts：loadList 缓存 coverage/unmanagedItems（随每次拉取覆盖）
- [x] F05 · components/SiteRemoveModal.vue：删除强确认（两段警示+NSwitch 根目录移入回收站默认关+输入主域名解锁；rootTrashable=false 禁用开关显示原因；fileShared 不可删引导拆分；SITE_004 弹窗保持+确认禁用清输入；SITE_016/018 刷新预检；成功 warnings 常驻提示+前往文件管理/回收站）与移出管理（NModal 说明+普通确认；unmanageBlocked 列证书引导去证书页；SITE_019 运行时同）双形态，入口打开时 siteRemovePreview
- [x] F06 · components/UnmanagedSitesModal.vue：已移出的站点弹窗（数据=store.unmanagedItems 不额外请求；admin 行内「重新管理」NPopconfirm→siteManage→刷新列表与本弹窗；readonly 无操作列）
- [x] F07 · index.vue：来源列（origin tag+legacy 标注+siteType tooltip）、主域名后加载标记、五态加载提示条（优先级只渲染首条+otherLoadedDirs info 可关闭）、状态区（检测状态 tag+tooltip 摘要+「已移出的站点 (N)」）、operList「更多 ▾」n-dropdown 按来源折叠终点动作、新建站点 ok-无可写目录禁用+tooltip、挂两个弹窗与联动
- [x] F08 · SiteCreateModal.vue：SITE_005 data.unmanaged=true→「这个站点之前被移出管理」+「查看已移出的站点」（不自动重新纳入、弹窗保持）；false→维持「同域名+端口站点已存在」；SITE_020→提示并关闭弹窗刷新列表；成功 fallback=true 追加「配置已写入 {sourceDir}」
- [x] F09 · SiteDetailDrawer.vue：标题来源 tag、+「安全响应头」Card（7 Card：状态 tag+固定说明+admin NSwitch+NPopconfirm→siteSecurityHeaders；SITE_015 内联回弹；removed/kept 文案分叉）、底部终点动作区（按来源一项，仅打开弹窗不自带执行）
- [x] F10 · certificates/index.vue：imported 且 referencedSites 为空的删除确认文案改「只移除面板记录」（影子行可删 A2/D-23）
- [x] F11 · 测试：types/__tests__/site.test.ts 新（五态优先级/兜底文案/warnings 文案/解锁归一/加载标记/安全头文案/SITE_005 收窄/新错误码锚点）；stores/__tests__/site.test.ts 新（coverage/unmanagedItems 缓存与筛选透传）；views/site-mgmt/__tests__/remove-entry.test.ts 新（触发→弹窗→提交→api→端点五环连通断言，前端侧；后端路由跨层断言待后端落齐后补——并行期契约先行）
- [x] F12 · 门禁自验：npm run typecheck / npm run test / npm run build + frontend-rules §6 F-01~F-07 扫描；入口可达性核对表
- [x] F12 · 门禁自验实跑（2026-12-01，frontend/ 下）：`npm run typecheck` exit 0；
  `npm run test` 43 文件 652 用例全过（既有 611 + 新增 41：types/site 22 / stores/site 4 /
  views/site-mgmt remove-entry 15）；`npm run build` exit 0（28.45s；SitesHub chunk 65.21 kB；
  500kB 警告为既有 monaco/echarts/history 块非本轮产物）；
  frontend-rules §6 扫描：F-01（无 Options API）/F-02（无裸 any）/F-03（请求只走 api 层）/
  F-04（无混入组件库）/F-05（无原生弹窗）grep 全 0 命中；F-07 文案逐条人工读+grep
  （新文件字符串字面量无感叹号/emoji/内部术语；`!` 命中均为代码 `!==`/`!x` 非文案）
- [x] 入口可达性核对（触发→弹窗→Action→端点；详见本轮报告）：
  ①删除站点=operList「更多 ▾ › 删除站点」（NDropdown，按 origin 只渲染一项）或 Drawer 底部
  「删除站点」→ SiteRemoveModal（打开即 siteRemovePreview 只读预检）→ 输入主域名解锁（去首尾
  空白、不区分大小写）→「确认删除」→ siteDelete {siteId, trashRoot} → POST /sites/site/delete
  （1 写；在途 submitting 禁用+早退防双击）；
  ②移出管理=同上入口（origin=existing 只渲染「移出管理」）→ 弹窗 → 预检 →「确认移出」→
  siteUnmanage → POST /sites/site/unmanage（1 写；unmanageBlocked/submitting 禁用）；
  ③重新管理=状态区/空态卡「已移出的站点 (N)」（N>0 才渲染）→ UnmanagedSitesModal（数据=
  store.unmanagedItems 不额外发请求）→ 行内「重新管理」仅弹 NPopconfirm →「确认」→ siteManage
  {id} → POST /sites/site/manage（1 写）→ 刷新 siteList（弹窗行随响应式消失）；
  ④安全响应头=Drawer「安全响应头」Card NSwitch（受控 :value）→ NPopconfirm →「确认」→
  siteSecurityHeaders {siteId, enabled} → POST /sites/site/security-headers（1 写；SITE_015
  开关回弹+内联提示）；readonly 全程负空间（无开关无终点动作区无操作列）；
  ⑤建站联动=SITE_005 unmanaged=true →「查看已移出的站点」→ 打开③弹窗（不自动重新纳入）；
  SITE_020 → 关闭建站弹窗 + store.loadList()（各 0 写）；
  同一组件多实例均按数据键（rowKey/row.id/单例弹窗）；一次点击均只触发一个写请求；
  预检（remove-preview）为 GET 只读、弹窗打开时一次
- [x] 偏差登记（编号接续 frontend/tasks.md 既有 A-xx）：A-F12 删除成功「前往文件管理（回收站）」
  按钮用 dialog.success/warning 承载（naive-ui message 不支持按钮；toast+常驻 warnings 提示
  与 PageSpec 语义一致，按钮为引导出口）；A-F13 解锁比对按 PageSpec「不区分大小写」实现
  （app-mgmt 先例为严格相等——本弹窗为独立组件不回改先例）；A-F14 覆盖提示五态与
  otherLoadedDirs 卡片置于空态卡与 v-else 列表区之外——nginxAvailable=false 时照常渲染
  （PageSpec 4.1 空态条款：coverage 提示与已移出入口照常可见）；A-F15 RollbackDiffModal 增
  可选 title prop（删除形态标题「删除未完成：nginx -t 校验未通过」，PageSpec SITE_003 分支；
  缺省行为不变）；A-F16 删除成功「备份路径」用 8s 可关闭 info 呈现（PageSpec「提示备份在 …」
  无指定形态）；A-F17 warning 常驻提示对 root_trash_failed 之外 kind 不再叠 dialog（按钮仅
  root_trash_failed/rootTrashed 两个分支需要出口）；A-F18 建站 SITE_005 unmanaged 弹窗按钮
  「留在本页修改」（PageSpec「弹窗保持打开供修改域名或取消」的按钮化，无自动关闭）
- [x] 未完成项与交接：①backend/web/dist 未同步（归集成轮 `make web`，R1/R2 同口径）；
  ②本机后端 remove-preview/delete/unmanage/manage/security-headers 未注册（契约先行——按
  api-site-mgmt.md v3.1 落码，vitest mock/源码断言覆盖，联调归 Gate 2）；③跨层断言
  （前端 API 地址 ↔ 后端 sitemgmt 路由注册，restructure-entry.test.ts 的 backendRoutes 模式）
  待后端落齐后补入 remove-entry.test.ts——并行期后端 routes.go 会改动，现在断言必红；
  ④Drawer「server 块清单 Card + 块级切换」（v1.1 D-17 设计）自 v0.6 起未落码，本轮安全响应头
  开关按「打开 Drawer 时的 siteId（=聚合组首块）」作用，块级切换仍归后续批次（范围外，
  报告已列）；⑤「已移出的站点」弹窗移动端/窄宽度未特殊适配（与其他弹窗同策略）

## v0.7 增量（panel-core + db-tools，2026-11-30，api-panel-core.md v3.3 / api-db-tools.md v1.9）

> 设计输入：PageSpec panel-core admin v1.7 / readonly v1.7（02-detailed/interaction/{admin,readonly}/panel-core/）
> + PageSpec db-tools admin v1.5 / readonly v1.5（4.1 同步状态区块：entryPathStale / landingLoaded / credentialStale）
> + api-panel-core.md v3.3（D-P23 会话时长设置 / D-P24 访问频次 / D-P25 来源地址；+POST /panel/config/update-session；detail +session.pending/lockedByEnv 与 rateLimit 组；PANEL_013/014；RATE_LIMITED）
> + api-db-tools.md v1.9（tool/list +landingLoaded；entryPathStale 语义随 D-27 收窄）
> + Gate 1 报告 05-reports/gate1-v07-panel-core-db-tools-2026-11-30.md（W-05 术语「连接信息/登录信息」、W-07 credentialStale 三情形、W-08 Card 7 调小/调大影响说明、I-09 版本笔误——均照做）
> 后端同轮并行（契约先行）：update-session / rateLimit 组 / landingLoaded 本机后端未就绪，按文档契约落码，vitest 覆盖纯函数与保存链路，不为联调改后端。

- [x] F01 · types/panel.ts：PanelSessionTransit → PanelSessionConfig（+effectMode/pending/lockedByEnv，api 4.1.4 v3.0）；+PanelSessionPending/PanelRateLimitConfig（rateLimit 六字段含 trustedProxiesFromEnv，v3.2）；PanelConfigDetail +rateLimit 组；+PanelSessionUpdateReq/PanelSessionUpdateData；+会话纯函数（formatSessionTimeout 人类可读/pickSessionUnit 整除最大单位+不能整分取整标注/checkSessionDraft 预检〔正整数、1 分钟..30 天、空闲 ≤ 绝对〕/sessionSeconds 换算/sessionSaveToast 幂等分叉/sessionSaveErrorText PANEL_013·014 分流）+trustedProxyTags（本机回环地址（默认）合并标注/空列表未登记）+rateLimitedHint/scope（RATE_LIMITED 拦截器文案，scope=auth 不重复提示）
- [x] F02 · api/panel.ts：+sessionUpdate（POST /panel/config/update-session，admin+CSRF）；头注释 10→11 Action（S7 11/11）
- [x] F03 · api/http.ts：拦截器 +RATE_LIMITED 分支（全局提示「请求过于频繁，请 N 秒后再试」，HTTP 429 不入 404 分支，不自动重试；scope=auth 留给登录页页面级倒计时——panel-core PageSpec 第 7 节 v1.5）
- [x] F04 · settings/components/SessionCard.vue：只读透传 → 可编辑（B6）——当前生效值（易读单位）+待重启生效值 NAlert 并呈；NInputNumber+单位 NSelect（分钟/小时/天），初值=当前生效值整除最大单位、不能整分时标注「保存后将按分钟取整」；前端预检不过禁用「保存」；lockedByEnv=true 输入禁用+说明+隐藏保存；保存=NPopconfirm（确认前零请求）→ sessionUpdate → 成功 toast（pending=null「会话时长未变化」）+ re-fetch configDetail；PANEL_013/014 → Card 内 NAlert error；角标「需重启」
- [x] F05 · settings/components/RateLimitCard.vue（Card 9 新增，只读）：全局/认证入口上限、可信代理（本机回环默认合并标注、空列表未登记、trustedProxiesFromEnv「由启动环境变量指定」tag）、本次识别的来源地址+反代/CDN 核对提示；无任何写入口（两角色一致）；角标「需重启」；修改方式说明（ratelimit 节/trusted_proxies 顶层/DOUGONG_TRUSTED_PROXIES）
- [x] F06 · settings/index.vue：+「会话时长已修改，重启服务后生效」页面级横幅（session.pending 派生，与监听横幅独立）；「网络与访问」组末尾挂 RateLimitCard（Card 8→9）；Card 2 依赖方自动同步一句（ENTRY_PATH_DONE_TEXT 三条追加）
- [x] F07 · db-tools：types/dbtool.ts +三个同步状态纯函数与文案（entryPathStale→「访问配置待同步」、landingLoaded=false→「工具配置未被 nginx 加载」（只提示不搬移）、credentialStale→「连接信息待同步」（W-05/W-07 三情形 tooltip）；null/false 不渲染；无「同步/迁移」按钮）；views/db-tools/index.vue 卡片渲染三标记并排（两角色同等只读呈现）
- [x] F08 · 测试：types/__tests__/panel.test.ts +会话换算/预检/toast 分流/错误分流/可信代理标注/RATE_LIMITED 文案；stores/__tests__/panel.test.ts fixture 对齐 v3.0 session 形状 + rateLimit 组 + pending 透传；types/__tests__/dbtool.test.ts +syncStateTags 矩阵（三标记 true/false/null、phpmyadmin credentialStale 恒 null）；views/panel-core/settings/__tests__/sessionActions.test.ts 新（保存链路触发→确认→sessionUpdate→端点五环）
- [x] F09 · 门禁自验：npm run typecheck / npm run test / npm run build + frontend-rules §6 F-01~F-07 扫描；入口可达性核对（触发→弹窗→Action→端点）
- [x] F09 · 门禁自验实跑（2026-12-01，frontend/ 下）：`npm run typecheck`（vue-tsc --noEmit）exit 0；
  `npm run test`（vitest run）45 文件 699 用例全过（既有 652 + 新增 47：types/panel 23〔换算/预检/toast 分流/错误分流/可信代理/RATE_LIMITED〕、types/dbtool +6〔syncStateTags 三标记矩阵与文案锚点〕、stores/panel +2〔session.pending / rateLimit 组透传〕、views/panel-core sessionActions 13〔保存链路五环源码断言〕、views/db-tools syncState 3〔同步标记渲染与只提示不搬移〕）；
  `npm run build`（vue-tsc && vite build）exit 0（28.70s；500kB 警告为既有 monaco/echarts/history 块非本轮产物）；
  frontend-rules §6 扫描：F-01~F-05 grep 全 0 命中；F-07 文案逐条人工读+grep（新增文案无感叹号/emoji/内部术语；`!` 命中均为代码 `!==`/`!x` 非文案；新增用户可见字符串无「凭据」——「连接信息/登录信息」口径，types/dbtool 测试有 not.toContain('凭据') 锚点）
- [x] 入口可达性核对（触发→弹窗→Action→端点；详见本轮报告）：
  ①会话时长保存=修改任一输入「保存」由禁用变可用 → NPopconfirm（确认前零请求）→「确认」→
  sessionUpdate {absoluteTimeout, idleTimeout} → POST /panel/config/update-session（1 写）→
  成功 re-fetch configDetail（GET，读）；「取消」关闭弹窗保留输入零请求；同一点击仅 1 写；
  ②访问频次 Card 9=只读展示无任何写入口（两角色一致，prd OUT-9）；
  ③Card 2 三个动作（既有）成功提示追加依赖方自动同步一句（无新请求，A3）；
  ④db-tools 同步状态三标记=卡片渲染层只读投影（syncStateTags ← tool/list），无「同步/迁移」
  按钮（打开工具时后端自动同步，无对应 Action）；readonly 同等可见（标记区在操作区之外）
- [x] 偏差登记（编号接续 frontend/tasks.md 既有 A-xx）：A-F19 detail.session/rateLimit 组与
  tool/list 三字段并行期归一：后端未就绪时 detail 旧形态缺 rateLimit 组/lockedByEnv——类型为
  必填（契约 v3.3 权威），不做运行时缺省兜底（契约先行口径，联调随 Gate 2）；A-F20 会话时长
  「保存」初始禁用按「用户改动过才可用」（dirty 标记）实现 PageSpec「修改任一输入后由禁用变
  可用」，初值经取整与运行值不一致时不视为已修改（取整标注另有提示）；A-F21 RATE_LIMITED
  拦截器 scope=auth 不提示（登录页页面级倒计时归 account-auth 批次，PageSpec「拦截器不重复
  提示」），global scope 缺失 retryAfterSeconds 时回退包络 message；A-F22 可信代理展示把
  127.0.0.1/::1 合并标注「本机回环地址（默认）」（PageSpec v1.7 口径），手工登记项逐项原样
- [x] 未完成项与交接：①backend/web/dist 未同步（归集成轮 `make web`，R1~R3 同口径）；
  ②本机后端 update-session / detail.session.pending·lockedByEnv / detail.rateLimit /
  tool/list landingLoaded 未就绪（契约先行——按 api-panel-core.md v3.3 / api-db-tools.md v1.9
  落码，vitest mock/源码断言覆盖，联调归 Gate 2）；③RATE_LIMITED scope=auth 的登录页页面级
  倒计时归 account-auth 批次（PageSpec account-auth 5.2），本轮拦截器已留分流；
  ④存量术语现状：任务消息列的「轮换凭据/凭据已轮换/配置凭据」在本仓已于 c9312a3 改为
  「重置密码/密码已重置/配置账号密码」，用户可见字符串已无「凭据」；仍存量的有 db-tools
  打开弹窗「登录凭证 60 秒内有效」（signon 令牌语义，I-02 口径非登录信息）与 site-mgmt
  DNS「凭证」（另一产品概念）——是否统一归后续文案裁定，本轮未动

## v0.7 增量（account-auth，2026-11-30，api-account-auth.md v2.4）

> 设计输入：PageSpec admin account-auth v1.9 / readonly v1.7（02-detailed/interaction/{admin,readonly}/account-auth/）
> + api-account-auth.md v2.4（D-11 userCheck / D-12 userAgent·totpConfirmedAt / D-13 RATE_LIMITED 认证侧 / §3.4 审计动作码中文释义 170 码全量 / recovery-codes/count 路径订正）
> + Gate 1 报告 05-reports/gate1-v07-account-auth-2026-11-30.md（W-01 建议②筛选 filterable+tag、W-07 字段名 id/current 已对齐、I-07 提交期间跳过失焦查重，均照做）
> 后端同轮并行（契约先行）：user/check / userAgent / totpConfirmedAt / count 路径本机后端未就绪，按文档契约落码，vitest 覆盖纯函数与源码断言，不为联调改后端。

- [x] F01 · types/enums.ts：AUDIT_ACTION_TEXT 重构为 api v2.4 §3.4「审计动作码中文释义」170 码全量（按模块分组、释义逐字对齐字典；既有 83 码释义以字典为准订正；AUDIT_ACTION_CODES 随之 170）
- [x] F02 · types/auth.ts：UserListItem +totpConfirmedAt、SessionListItem +userAgent（string|null，判空 != null）；+UserCheckData；+USERNAME_PATTERN 与失焦查重纯函数（usernameCheckTrigger / usernameCheckConclusion 竞态丢弃）；+extractRetryAfterSeconds（登录页倒计时）；AuthErrorCode 补 AUTH_015~018（api 3.4 v2.0 补表）
- [x] F03 · api/auth.ts：+userCheck（GET /auth/user/check，无 CSRF）；recoveryCount() 路径改 /auth/recovery-codes/count（旧两段式路径不留）；头注释 18→29 Action（S7）
- [x] F04 · UserCreateModal.vue：用户名失焦即时查重（B5①）——非空且格式通过且值变化才查、checking 转圈后缀、available 绿对勾、taken 内联「用户名已被使用」+禁用确定、请求失败不显示结论不阻断、竞态丢弃、点「确定」触发的失焦不查（mousedown 置提交意图）、AUTH_011 兜底内联（去错误码字样）；AUTH_011 文案订正「用户名已存在（AUTH_011）」→「用户名已存在」（错误码不出用户面字符串）
- [x] F05 · session-list/index.vue：来源列 NTooltip 悬浮 userAgent 原文（B5②；null/空不渲染悬浮）
- [x] F06 · profile/index.vue：TOTP Card 绑定时间展示（B5③）——totpConfirmedAt 经 userList 匹配自身 id 取得，本地时区展示，null 不显示；绑定/解绑成功后重新拉取
- [x] F07 · audit-log-list：动作列 tooltip 仅字典内码渲染（表外码原样、不出 tooltip）；筛选「动作」NSelect filterable+tag（170 码作建议项 label=释义/value=码，自定义 filter 兼容按码匹配，表外码可自由输入）；AuditDetailModal 表外码不再重复显示「码（码）」
- [x] F08 · login/index.vue：RATE_LIMITED scope=auth 页面级倒计时（E1，PageSpec 5.2）——NAlert warning「尝试次数过多，请在 N 秒后重试」每秒递减、到 0 自动恢复；等待期密码登录/passkey 登录/恢复码登录/动态码验证/passkey 二因素验证全部禁用、回车不提交；与 AUTH_004「账户已锁定，剩余 mm:ss」文案可区分；scope=global 仍走拦截器不重复处理
- [x] F09 · 测试：types/__tests__/enums.test.ts 新（字典 170 码计数/锚点释义/既有码全在/模块分组无重码）；types/__tests__/auth.test.ts 新（查重触发与竞态结论纯函数/retryAfterSeconds 收窄）；views/account-auth/__tests__/b5-entry.test.ts 新（B5 五处入口源码断言：查重链路、UA 悬浮、绑定时间、筛选 tag、限流倒计时禁用矩阵、count 路径旧路径不留）
- [x] F10 · 门禁自验：npm run typecheck / npm run test / npm run build + frontend-rules §6 F-01~F-07 扫描；入口可达性核对
- [x] F10 · 门禁自验实跑（2026-12-01，frontend/ 下）：`npm run typecheck`（vue-tsc --noEmit）exit 0；
  `npm run test`（vitest run）48 文件 741 用例全过（既有 45 文件 699 + 新增 3 文件 42：
  types/enums 6〔字典 170 计数/模块前缀/account-auth 20 码/锚点释义/既有码全在/文案卫生〕、
  types/auth 9〔查重触发边界/竞态结论/retryAfterSeconds/USERNAME_PATTERN〕、
  views/account-auth b5-entry 27〔六组入口源码断言〕）；`npm run build` exit 0（32.18s；
  500kB 警告为既有 monaco/echarts/history 块非本轮产物）；
  frontend-rules §6 扫描：F-01（无 Options API）/F-02（无裸 any）/F-03（请求只走 api 层）/
  F-04（无混入组件库）/F-05（无原生弹窗）grep 全 0 命中；F-07 文案逐条人工读+grep
  （新增文案「尝试次数过多，请在 N 秒后重试」「用户名已被使用」「用户名已存在」「绑定时间：」
  等无感叹号/emoji/内部术语/错误码字样；顺手订正既有「用户名已存在（AUTH_011）」错误码外泄）
- [x] 入口可达性核对（触发→弹窗/处理→Action→端点；本轮无新增按钮/菜单/路由/弹窗，均为既有入口的增量行为）：
  ①查重=admin 工具栏「新增用户」（v-if isAdmin）→ 弹窗用户名输入框 blur → onUsernameBlur
  （提交意图/空值/格式预检/同值 四重短路）→ userCheck → GET /auth/user/check（GET 无 CSRF、
  只读探测不落审计；readonly 无入口，后端 AUTH_008 双保险）；
  ②新增用户提交=弹窗「确定」（mousedown 置提交意图→本次失焦不发查重）→ 表单校验 →
  userCreate → POST /auth/user/create（1 写；taken 时按钮 disabled 禁点无动作；
  AUTH_011 兜底内联保留输入供改名重试）；
  ③会话 UA 悬浮=行「来源」单元格 hover → NTooltip（纯展示零请求；userAgent null 不渲染悬浮）；
  ④TOTP 绑定时间=profile 页加载 userList（GET）只读投影，绑定/解绑沿既有弹窗确认（不变）；
  ⑤审计动作筛选=「动作」NSelect（filterable+tag）选建议项或自由输入表外码 → 查询 →
  auditList → GET /auth/audit-log/list；导出沿既有 admin-only；
  ⑥登录页限流=认证接口 429+RATE_LIMITED(scope=auth) → handleRateLimited → NAlert 倒计时 +
  六个提交入口禁用 + 回车短路（零新增请求；到 0 自动恢复、不自动重试）；
  ⑦恢复码剩余数量=RecoveryCard 打开 → recoveryCount() → GET /auth/recovery-codes/count
  （旧两段式路径不留；调用方 RecoveryCard 零改动）。
  确认类按钮不自带执行：删除/重置密码仍 NPopconfirm/NModal 确认后才发请求（未改动）；
  一次点击均只触发一个写请求
- [x] 偏差登记（编号接续 frontend/tasks.md 既有 A-xx）：
  A-F23 审计字典合并以 api v2.4 §3.4 字典表为唯一权威——既有 83 码整表替换为 170 码
  （逐码核对既有码全部在字典内，无丢失；测试断言既有 83 码全在）；A-F24「点确定触发的失焦
  不查重」用 @mousedown 置提交意图标记实现（mousedown 先于 blur，确定性时序；onSubmit finally
  复位，不涉 DOM 探测）；A-F25 查重 taken 与提交 AUTH_011 共用 usernameFeedback +
  validation-status 行内通道；AUTH_011 后不禁用「确定」（禁用仅查重 taken），保留输入改名重试；
  A-F26 查重请求失败不记录 lastChecked——再次失焦可重试（失败态「不显示结论、输入不阻断」
  口径不变）；A-F27 RATE_LIMITED scope=auth 而 retryAfterSeconds 缺失（契约外形态）→ 静态
  提示「尝试次数过多，请稍后再试」+ 不禁用提交（避免无期限锁定），正常形态按秒倒计时全禁用；
  A-F28 passkey 二因素按钮补 :disabled="locked"（既有缺口：PageSpec 5.2 AUTH_004「禁用提交
  至期满」覆盖全部提交入口）；A-F29 审计详情弹窗表外码只显示一次动作码（原「码（码）」重复）、
  字典内码=「释义（码）」；A-F30 动作筛选项 label 按字典仅释义（PageSpec「label 取释义、
  value 取码」），自定义 filter 按释义与码双匹配（输入往往是码本身）
- [x] 未完成项与交接：①backend/web/dist 未同步（归集成轮 `make web`，R1~R4 同口径）；
  ②本机后端 /auth/user/check、session/list userAgent、user/list totpConfirmedAt、
  /auth/recovery-codes/count 未就绪（后端并行中，契约先行——按 api-account-auth.md v2.4 落码，
  vitest 纯函数+源码断言覆盖，联调归 Gate 2）；③查重为 GET 只读探测不落审计，后端侧
  （D-11）已按文档对齐无需前端配合；④RATE_LIMITED scope=global 仍由拦截器全局提示（R4
  既有分流，未改动）；⑤「动作」筛选 tag 输入的表外码直接作为 action 参数原样提交（服务端
  eq 匹配，行为=「筛无结果」而非报错，与表外码原样显示口径一致）

## v0.7 增量（monitoring + service-mgmt，2026-11-30，api-monitoring.md v1.2 / api-service-mgmt.md v1.2）

> 设计输入：PageSpec monitoring admin v1.1 / readonly v1.1（Card B-1 网卡明细）+ PageSpec
> service-mgmt admin v1.2 / readonly v1.2（属性 Drawer 两页签 + canViewLogs 条件负空间）
> + api-monitoring.md v1.2（D-09 分网卡速率与所列网卡口径；snapshot net +interfaces[]，I-09 合计=各行之和）
> + api-service-mgmt.md v1.2（D-10/D-11/D-12 服务日志；GET /services/unit/logs；SVC_009；list/detail +canViewLogs；APP_UNIT_PREFIX 服务端自持——前端不内置前缀）
> + Gate 1 报告 05-reports/gate1-v07-monitoring-service-mgmt-2026-11-30.md（I-05 实现约定五条、I-06 tooltip「默认只列物理网卡」、W-04 只读不渲染操作列——均照做）
> 后端同轮并行（契约先行）：unit/logs、canViewLogs、net.interfaces[] 本机后端未就绪，按文档契约落码，
> vitest 覆盖轮询启停/游标传递/空值降级，不为联调改后端。

- [x] F01 · types/monitoring.ts：snapshot net 组 +interfaces:[{name, upBps, downBps}]（NetInterfaceItem，
      up/down 可空——新加入/计数回绕首轮无基线；null=整轮失败、[]=没有可列示的网卡）；+nicListView
      纯函数（items/empty/failed 三态视图，v1.1 Card B-1 降级呈现的判定源）
- [x] F02 · SnapshotCard.vue：网络区块合计之下新增「网卡明细」紧凑表（NDataTable size=small，
      列：网卡/上行/下行；rowKey=name 原位刷新；空值「—」；空清单只显示合计；整轮失败合计与明细均「—」；
      超过 8 行限高滚动 max-height=264；无操作列/无排序/无分页）+ 口径 tooltip「默认只列物理网卡；
      回环、容器与网桥等虚拟接口不计入」（I-06 Gate 1 订正文案）
- [x] F03 · types/service.ts：ServiceUnitItem/ServiceUnitDetail +canViewLogs（服务端权威，前端不自行推断）；
      +服务日志类型 ServiceLogEntry/ServiceUnitLogsData/LogTailLines（200/500/1000）；+日志纯函数
      nextAfterCursor（nextCursor=null 续取省略 afterCursor，实现约定 ③）/resetLogRows/appendLogRows
      （gap 分隔行 + 档位裁剪 + 空 cursor 兜底 key，实现约定 ⑤ key=cursor）
- [x] F04 · api/service.ts：+unitLogs（GET /services/unit/logs，query name/lines/afterCursor，GET 无 CSRF）；
      头注释 7→8 Action（S7 8/8）
- [x] F05 · stores/service.ts：+日志页签态（logLines/logRows/logNextCursor/logFollowing/logLoading/
      logError/logErrorReason/logLoadedFor）+ 轮询生命周期（LOG_FOLLOW_INTERVAL=2000；开关=立即续取一次
      后 2s 定时；在途不重入；请求序号丢弃迟到响应；document.hidden 暂停、恢复立即续取；停止条件=
      关开关/切回属性页签/关闭抽屉/切换服务/页面卸载，onUnmounted resetView 配对清理）；错误分流
      routeLogError（落在 stores/service.ts——actionError.ts 是 views 层、store 不反向 import views，
      分支决策与 SVC_009 data.reason 收窄同一实现；SVC_009→页签内提示+服务端原因并停止跟随；
      SVC_003→服务已不存在；AUTH_008→清空已加载+权限提示；网络错误→保留内容+连接中断）
- [x] F06 · UnitDetailDrawer.vue：480px→760px；「属性/日志」两页签（首次进入才请求，同一服务再次进入
      沿用已加载内容）；日志页签=控件条（档位/实时跟随开关/重新加载/1000 行档位「单次返回的内容较大」
      提示）+ 等宽只读日志区（行 key=cursor、时间本地时区悬浮完整时间、纯文本渲染、自动滚动+回到底部、
      truncated 分隔行「中间部分日志未显示」、空态、跟随中蓝点标记）；canViewLogs=false → 不渲染页签条
      （单区块属性形态）+ 灰字说明「应用的运行日志仅管理员可查看」；文案不出现 journalctl/游标/单元（ER-04）；
      属性区块抽为 UnitPropsBlock.vue 供两形态共用
- [x] F07 · 测试：types/__tests__/service.test.ts 新 11（游标决策/档位常量/reset·appendLogRows 档位裁剪与
      gap/空 cursor key）；types/__tests__/monitoring.test.ts 新 5（nicListView 三态+旧形态防御）；
      stores/__tests__/service.test.ts 扩 +16（日志页签生命周期：首次进入才请求、沿用已加载、跟随启停与
      2s 节拍、游标传递与 null 省略、在途不重入、迟到响应丢弃、hidden 暂停恢复、档位切换保持跟随、
      resetView 清理、四类错误停止跟随、SVC_009 服务端原因透传、routeLogError 收窄矩阵）；
      views/service-mgmt/__tests__/logEntry.test.ts 新 29（入口源码断言：unitLogs 五环、canViewLogs、
      条件负空间、控件条、行 key、错误提示、只读无操作列既有现状保持、文案卫生）；
      views/monitoring/__tests__/nicDetail.test.ts 新 8（明细表渲染与 tooltip 文案源码断言）
- [x] F08 · 门禁自验实跑（2026-12-01，frontend/ 下）：`npm run typecheck`（vue-tsc --noEmit）exit 0；
      `npm run test`（vitest run）52 文件 811 用例全过（既有 48 文件 741 + 本轮新增/扩展 70：types/service
      11、types/monitoring 5、stores/service +16、views/service-mgmt logEntry 29、views/monitoring
      nicDetail 8、既有 service.test fixture 补 canViewLogs 1）；`npm run build`（vue-tsc && vite build）
      exit 0（29.81s；500kB 警告为既有 monaco/echarts/history 块非本轮产物）；
      frontend-rules §6 扫描：F-01（无 Options API）/F-02（无裸 any）/F-03（请求只走 api 层）/
      F-04（无混入组件库）/F-05（无原生弹窗）grep 全 0 命中；F-07 新增文案逐条人工读+grep
      （「默认只列物理网卡；回环、容器与网桥等虚拟接口不计入」「单次返回的内容较大」「中间部分日志未显示」
      「无法读取该服务的日志」「应用的运行日志仅管理员可查看」「权限不足：应用的运行日志仅管理员可查看」等
      无感叹号/emoji/内部术语（journalctl/游标/单元）/错误码字样，logEntry.test.ts 有模板段断言锚点）
- [x] 入口可达性核对（触发→弹窗→Action→端点；本轮全部为查看类 GET，无确认类按钮、无写请求）：
  ①网卡明细=监控概览页既有 3s 快照轮询同一响应渲染（无新增 Action/请求）；
  ②日志页签=列表「名称」列链接（两角色）或操作列「属性」按钮（仅 admin）→ 属性 Drawer（760px）→
  切「日志」页签（仅 canViewLogs=true 渲染）→ store.onLogTabOpened → unitLogs → GET /services/unit/logs
  （首次 lines=200 不带 afterCursor；同一服务再次进入沿用已加载内容，不重复请求）；
  ③实时跟随=页签内 NSwitch（:value 受控）→ store.setLogFollowing(true) → 立即续取一次
  （afterCursor=nextCursor，null 时省略）→ setInterval 2s 续取（在途不重入）；
  关=清定时器+解绑监听；切换服务/关闭抽屉/切回属性页签/页面卸载（onUnmounted→resetView）均配对停止；
  document.hidden 暂停、恢复立即续取一次；
  ④档位切换=NSelect → store.setLogLines → 重新加载 GET（读取位置重置，跟随保持）；
  1000 行档位旁显示「单次返回的内容较大」；
  ⑤重新加载=NButton（loading 防抖）→ store.reloadLogs → GET（查看类恢复入口）；
  确认类按钮不自带执行：本轮无新增确认框；既有动作列 NPopconfirm 确认后才发写请求（未改动）；
  一次点击至多触发一个请求（跟随节拍在途跳过不叠加）
- [x] 偏差登记（编号接续 frontend/tasks.md 既有 A-xx）：
  A-F31 canViewLogs=false 的 Drawer 形态：PageSpec 6.2「只剩属性时整条页签条不显示」按 v-if 两分支实现
  （NTabs 仅 canViewLogs=true 渲染；否则直渲染属性区块+灰字说明）——为免属性字段定义重复，抽局部组件
  UnitPropsBlock.vue 共用（PageSpec「6.0 既有内容不变」的字段与呈现逐字保持）；
  A-F32 停止条件「切回属性页签/关闭抽屉/切换服务」除清定时器外同时把跟随开关回弹到关（PageSpec 6.1
  开关行「网络中断或读取失败时自动回弹到关」同口径推广：定时器已停即不得显示「跟随中」——UI 不谎报
  轮询状态；「同一服务再次进入沿用已加载内容」不受影响，仅跟随需重开）；document.hidden 为唯一
  「保留开启状态」的暂停（恢复可见自动续取，PageSpec 6.1 跟随纪律明示）；
  A-F33 routeLogError 落在 stores/service.ts 而非 views/actionError.ts（store 不 import views 的分层惯例，
  grep 全仓 stores 无 views 反向引用先例）；A-F34 AUTH_008「关闭」按钮接线为关闭抽屉（PageSpec 6.1
  「NAlert warning +「关闭」按钮」未指定行为——角色已降只读，关抽屉回列表是最短出口；权限提示文案
  与 readonly PageSpec 条件负空间说明同句式）；
  A-F35 档位上限裁剪按「总行数（含分隔行）≤ 档位」实现（PageSpec「已加载行数 ≤ 当前档位」对分隔行
  未定义——按计入裁剪从严，最坏少显示 1 行日志，分隔行到达行首后随裁剪自然丢弃）；
  A-F36 网络中断按 NSwitch 行「网络中断或读取失败时自动回弹到关」处理为停止跟随（PageSpec 6.1
  跟随纪律「跟随暂停」的字面可读作暂停续取、开关保持开——取更保守的回弹到关，与开关行文案一致；
  「连接中断」NAlert + 已加载内容保留 +「重试」不变）；A-F37 1000 行档位提示以静态灰字
  「单次返回的内容较大」呈现（任务书要求「提示单次响应较大」；PageSpec 仅把 4 MiB 作为渲染约束）
- [x] 未完成项与交接：①backend/web/dist 未同步（归集成轮 `make web`，R1~R5 同口径）；
  ②本机后端 GET /services/unit/logs、list/detail canViewLogs、snapshot net.interfaces[] 未就绪
  （后端同轮并行，契约先行——按 api-service-mgmt.md v1.2 / api-monitoring.md v1.2 落码，vitest
  行为级+源码断言覆盖，联调归 Gate 2；类型必填不做事后兜底，A-F19 同口径）；③SVC_009 的
  data.reason 五类固定文案由后端下发，前端仅透传展示（缺失或非字符串时回退包络 message，
  store 测试有收窄矩阵锚点）；
  ④只读角色请求 dougong-app-* 单元日志的 AUTH_008 全局 toast 文案仍为拦截器统一文案
  「权限不足：只读角色禁止变更操作」（Gate 1 I-03/I-04：正常 UI 不可达，页签内另有专属 Alert，不重复提示）；
  ⑤「回到底部」按钮对所有非底部滚动状态显示（不止跟随中——手动翻阅长日志同样受益；
  PageSpec 仅在跟随语境定义该按钮，未禁止常显）

## v0.7 增量（env-mgmt + app-mgmt，2026-11-30，api-env-mgmt.md v1.8 / api-app-mgmt.md v1.6）

> 设计输入：PageSpec env-mgmt admin v1.7 / readonly v1.7（C5 新版本提示 + v0.6.0 设置页补登 +
> 用户裁决 a~d 落码项）+ PageSpec app-mgmt admin v1.4 / readonly v1.4（C6 应用健康检查 +
> 日志路径 /app/log/tail 订正）+ api-env-mgmt.md v1.8（D-22~D-26：relation、apply 回报、
> tooLarge/sizeBytes、Redis 提示、读取上限 1 MiB）+ api-app-mgmt.md v1.6（POST /app/app/health、
> HealthView、APP_017、GET /app/log/tail）+ D0 报告（C5/C6/Q13）+ Gate 1 报告
> 05-reports/gate1-v07-env-mgmt-app-mgmt-2026-11-30.md（W-04/W-05/W-10/W-11 影响实现条目照做）
> 后端同轮并行（契约先行）：upgrade-check relation、apply 回报、tooLarge、health 端点本机后端
> 未就绪时按文档契约落码，vitest 覆盖逻辑，不为联调改后端。

- [x] F01 · types/env.ts：EnvApplyResult（outcome/action/reason/unit）；EnvSaveConfigFileData /
      EnvSaveSettingsData 带 apply；EnvConfigFileView +sizeBytes/tooLarge；EnvVersionItem
      +relation（newer/same/older/null）；EnvVersionListData +latest/upgradeAvailable/note；
      +EnvUpgradeCheckItem/EnvUpgradeCheckData；+ENV_CONFIG_FILE_MAX_BYTES=1048576；
      envMeta.ts +switchRelationNote（W-10：切换确认写明新旧关系，older 对数据库类加数据格式
      风险提示）/isDatabaseEnv/applyFailedTitle（按 action 区分）/appliedToastText/skippedToastText
- [x] F02 · api/env.ts：+envUpgradeCheck（GET /env/env/upgrade-check，无参）；envSaveConfigFile /
      envSaveSettings 返回类型带 apply；头注释 10→16 Action（S7 16/16）
- [x] F03 · stores/env.ts：+upgradeMap（envList 成功后异步 envUpgradeCheck，不阻塞卡片渲染；
      失败静默保留旧标记；refreshAfterWrite/终态跃迁重拉连带更新；在途防重入）
- [x] F04 · views/env-mgmt/index.vue：卡片版本 Tag 后「有新版本可升」NTag orange
      （仅 upgradeAvailable===true 渲染；title 含目标版本与「面板不会自动升级」）
- [x] F05 · views/env-mgmt/detail.vue ①四类操作二次确认补齐（停止/重启/升级到最新/切换版本——
      触发按钮只开弹层，确认才发写请求；启动无确认）；切换确认文案据 relation（W-10）
- [x] F06 · detail.vue ②保存生效结果（D-25）：applied 按 reload/restart 区分 toast；skipped toast
      说明原因（不因保存启动服务）；failed 不弹成功、页签顶部常驻警示条（按 action 区分标题）+
      「重启服务」（NPopconfirm 二次确认，复用 envServiceOp restart）+「稍后处理」；生命周期=
      稍后处理/下次保存/切换环境/离开页面清除
- [x] F07 · detail.vue ③Docker daemon.json 保存前强确认（W-11：自动重启 Docker、运行中容器会中断
      除非 live-restore；触发只开弹层，确认才保存）；④文件过大（tooLarge 不请求内容、编辑与保存
      禁用、警示条；提交内容 >1MiB 不发请求）；⑤常用配置 readonly 的 NInput/NSwitch 一律 disabled；
      ⑥「保存配置」只提交改动过的项（脏检查基线=服务端回读值，无改动禁用）；⑦版本页签
      新版本提示横幅（latest/upgradeAvailable）
- [x] F08 · types/app.ts：+AppHealthView（HealthView 8 字段）；AppItem +health；+AppHealthSaveRequest /
      AppHealthSaveData；APP_ERROR_TEXT +APP_017；enums.ts +AppHealthStatus/APP_HEALTH_STATUS
      （healthy=健康 success / unhealthy=异常 error / unknown=未知 default，S8 池同值）
- [x] F09 · api/app.ts：appLogGet 路径 /app/log → /app/log/tail（v1.6 订正，旧路径不留）；
      +appHealthSave（POST /app/app/health）；头注释 16→17 Action
- [x] F10 · views/app-mgmt/healthMeta.ts：validateHealthUrl（http/https + 主机限
      127.0.0.1/localhost/[::1]，W-11 对应 D-21 前端预校验）/validateHealthInterval（10~3600）/
      validateHealthExpectedStatus（100~599）/healthTooltip（已配置含最近检查·耗时·原因·间隔；
      未配置按角色区分文案；已配置未检查提示）
- [x] F11 · views/app-mgmt/AppProjectsPane.vue：①列表「健康」列（自启列之后，dict colorTag + tooltip；
      两角色可见）；②运维抽屉「健康检查」页签（admin）：当前状态区 + 配置表单 +「保存并检查」
      （前端预校验→appHealthSave→响应 health 直更→列表写后刷新一次）+「关闭健康检查」
      （NPopconfirm 二次确认→url:null）；readonly 负空间=页签不渲染、「健康」列同数据
- [x] F12 · 测试：types/__tests__/env.test.ts 扩（relation/apply 文案/上限常量）；types/__tests__/app.test.ts
      新（APP_HEALTH_STATUS S8、APP_017、HealthView 契约源码断言）；stores/__tests__/env.test.ts 扩
      （upgradeMap 拉取/静默失败/写后重拉/防重入）；views/env-mgmt/__tests__/envV07.test.ts 新
      （入口链路源码断言：四类操作确认、relation 文案、apply 警示条与重启服务、daemon.json 强确认、
      只读 disabled、tooLarge、脏检查、新版本标记文案卫生）；views/app-mgmt/__tests__/healthTab.test.ts 新
      （日志路径订正、health 端点、健康列、页签 admin-only、关闭二次确认、预校验行为级）
- [x] F13 · 门禁自验实跑（frontend/ 下）：npm run typecheck / npm run test / npm run build +
      frontend-rules §6 扫描（F-01~F-07），结果回填本节
- [x] 入口可达性核对（触发→弹窗→Action→端点）回填本节
- [x] 偏差登记（编号接续 A-F37）回填本节
- [x] 未完成项与交接回填本节

- [x] 门禁自验结果（2026-12-01，frontend/ 下实跑）：`npm run typecheck`（vue-tsc --noEmit）exit 0；
      `npm run test`（vitest run）55 文件 874 用例全过（既有 52 文件 811 + 本轮新增/扩展 63：
      types/env +9、types/app 新 6、stores/env +4、views/env-mgmt envV07 新 25、views/app-mgmt
      healthTab 新 20；stores/app.test fixture 补 health 1 行）；`npm run build`（vue-tsc && vite
      build）exit 0（28.12s；500kB 警告为既有 monaco/echarts/history 块非本轮产物）；
      frontend-rules §6 扫描：F-01（无 Options API）/F-02（无裸 any）/F-03（请求只走 api 层）/
      F-04（无混入组件库）/F-05（无原生弹窗）grep 全 0 命中；F-07 新增文案逐条人工读 + grep
      （无感叹号/emoji/「探活」/错误码字样进用户面；envV07.test.ts ⑧ 与 healthTab.test.ts ⑦ 有
      文案卫生断言锚点）
- [x] 入口可达性核对（触发 → 弹窗 → Action → 端点；env-mgmt 11 条 + app-mgmt 5 条）：
  env-mgmt：
  ①列表「安装」（未装卡片，admin）→ NPopconfirm「将安装 {displayName}，大约几分钟。」→
    确认（positive-click）→ envInstall → POST /env/env/install（无 version）；
  ②列表「设置」/ 已装卡片点击 → 路由 /env/{envType} → envProfile → GET /env/env/profile；
  ③卡片「有新版本可升」标记 = envList 成功后异步 envUpgradeCheck → GET /env/env/upgrade-check
    （查看类无弹窗无写请求；仅 upgradeAvailable===true 渲染）；
  ④头部「启动」→ 直接 envServiceOp('start') → POST /env/service/start（无破坏性不确认）；
  ⑤头部「停止」→ NPopconfirm「确认停止该服务？运行中的服务将被中断。」→ 确认 → envServiceOp('stop')
    → POST /env/service/stop（v0.6.0 直接执行 → 本轮补二次确认）；
  ⑥头部「重启」→ NPopconfirm「确认重启该服务？服务将短暂中断。」→ 确认 → envServiceOp('restart')
    → POST /env/service/restart（同上补齐）；
  ⑦头部「自启」NSwitch → envServiceOp('enable'/'disable') → POST /env/service/{enable,disable}
    （开关即操作，无确认弹层——既有口径）；
  ⑧头部「卸载」→ NModal 强确认（输入显示名解锁）→「确认卸载」→ envUninstall →
    POST /env/env/uninstall（既有）；
  ⑨版本页签「升级到最新」→ NPopconfirm「将把 {displayName} 升级到仓库最新版，大约几分钟。」→
    确认 → envInstall() → POST /env/env/install（v0.6.0 直接执行 → 本轮补齐）；
  ⑩版本行「切换」→ NPopconfirm「将切换到 {version}，大约几分钟。」+ relation 新旧关系文案
    （older 对 mysql/redis/mongodb 加「降级可能导致数据格式不兼容，请先备份」）→ 确认 →
    envInstall(row.version) → POST /env/env/install（带 version）；
  ⑪「保存配置」→ 脏检查无改动禁用不发请求；有改动 → envSaveSettings(仅改动键) →
    POST /env/env/save-settings → 响应 apply.outcome 分流（failed → 常驻警示条「重启服务」=
    NPopconfirm 确认 → envServiceOp('restart') → POST /env/service/restart；「稍后处理」仅本地清除）；
  ⑫「保存文件」→ 内容 >1MiB 本地拦截不发请求；Docker daemon.json → 强确认 NModal
    「保存后会自动重启 Docker，正在运行的容器会中断（除非已启用 live-restore）。」→「确认保存」→
    envSaveConfigFile → POST /env/env/save-config-file（其余环境直接保存，非破坏性）；
  确认类触发按钮全部只开弹层、执行在弹层确认动作上；一次点击至多一个写请求。
  app-mgmt：
  ①列表「健康」列 = appList 下发 health（查看类；tooltip 只读，无操作入口）；
  ②运维抽屉「健康检查」页签（admin）→「保存并检查」→ 前端预校验不过不发请求 →
    appHealthSave → POST /app/app/health（唯一写请求）→ 响应 health 直更 + refresh() 一次（GET）；
  ③「关闭健康检查」→ NPopconfirm「关闭后将不再检查这个应用的健康状态，列表中显示「未知」。」→
    确认 → appHealthSave({url:null}) → POST /app/app/health；触发按钮只开气泡；
  ④「日志」→ 运维抽屉日志页签 → appLogGet → GET /app/log/tail（路径订正，读请求）；
  ⑤readonly：「健康」列同等可见；「健康检查」页签与操作列不渲染（ADR-018 负空间）。
- [x] 偏差登记（编号接续 frontend/tasks.md 既有 A-F37）：
  A-F38 生效警示条共用单一 applyAlert 状态、「常用配置」与「配置文件」两个页签顶部各渲染一份
  （PageSpec 4.2.9「当前页签顶部渲染常驻警示条」+「组件级状态，切换页签不丢失、再次进入仍可见」
  ——单状态双渲染点为该两条的最小落法）；
  A-F39 「下一次保存返回任意结果」实现为「下一次保存返回 code=0 才清除/重写警示条」：
  ENV_007/ENV_008 等失败响应（文件未写入）不改变警示条——警示条描述的是此前已保存内容的
  生效状态，保存失败不产生新的生效事实；
  A-F40 切换环境（/env/:a → /env/:b，组件复用）补 watch(envType)：清警示条/版本缓存/文件选中、
  页签回默认后由 loadProfile 重算（PageSpec 警示条生命周期含「切换到其他环境」，参数复用场景
  文档未写挂载语义，按「组件复用=同一实例」补齐生命周期接线）；
  A-F41 保存后 configFiles 重拉不再强制重置文件选中（原实现在每次 profile 刷新后跳回第一个
  文件——保存后的「不重拉文件内容、以用户正文为准」语义要求连选中状态一并保持；仅当选中项
  不在清单时才取默认）；
  A-F42 列表「健康」列对 r.health == null（后端并行期未下发 health 字段）渲染「—」，
  类型仍为必填（契约先行，不做类型可选兜底）——渲染层防崩而非契约降级；
  A-F43 健康地址前端预校验接受 [::1] 主机（URL 解析 hostname 形态为「[::1]」或「::1」都放行），
  与 D-21「IPv6 环回写作 [::1]」一致；更深的路径/字符/长度校验不做前端复制（服务端 APP_017
  权威校验，前端仅拦截「明显非本机」——PageSpec 4.3.1 预校验范围）；
  A-F44 skipped toast 以「已保存。{服务端 reason}」单条 message.info 呈现（PageSpec「toast info
  已保存 + 灰字说明」——Naive UI message 无双段形态，合并为一条；reason 为空回退「已保存」）。
- [x] 未完成项与交接：①backend/web/dist 未同步（归集成轮 `make web`，R1~R6 同口径）；
  ②本机后端 GET /env/env/upgrade-check 的 relation、save-* 响应 apply、profile 的
  sizeBytes/tooLarge、POST /app/app/health、GET /app/log/tail 由后端同轮并行——前端按
  api-env-mgmt.md v1.8 / api-app-mgmt.md v1.6 契约先行落码，vitest 行为级+源码断言覆盖
  （874 用例全绿），联调归 Gate 2；apply.outcome/action/relation 为编译期取值，前端按字面量
  联合类型收窄、不做未知值兜底；③列表「健康」列 r.health 缺失时渲染「—」（A-F42），后端就绪后
  该分支自然不触发；④「有新版本可升」标记依赖 envList→upgrade-check 异步链路，rpm 系检测可达
  数秒（标记后到属正常），失败静默——Gate 2 冒烟时可用「刷新」验证任务终态后的标记更新；
  ⑤Redis 内存上限提示文案取服务端 settings[].hint 原文（api v1.7 修正为「如 256mb；填 0 表示
  不限制」），前端不内置——后端 envSettingDefs 更新后界面即随动，本轮前端零改动。

## v0.7 增量（docker-mgmt + firewall，2026-11-30，api-docker-mgmt.md v1.3 / api-firewall.md v1.1）

> 设计输入：PageSpec docker-mgmt admin v1.3 / readonly v1.3（5.9 容器终端窗口 + 4.2「终端」入口）
> + PageSpec firewall admin v1.1 / readonly v1.1（4.5 服务规则 / 4.6 IP 黑白名单 / 4.7 区域 +
> 5.5/5.6/5.7 三个弹窗 + 5.3 FW_005 三维度）+ PageSpec terminal admin 4.5（容器终端窗口复用约定，
> R2 已参数化 connectTerminalSocket / createSession endpoint / tab.title·target）+
> api-terminal.md v1.5 §4.1.4 + D0 报告（C7/C9/D-P24/D-P25）+ Gate 1 报告
> 05-reports/gate1-v07-docker-mgmt-firewall-2026-11-30.md（W-02/W-03 影响实现条目照做）。
> 后端同轮并行（契约先行）：terminal-check / terminal-connect、firewall 9 新接口本机后端未就绪时
> 按文档契约落码，vitest 覆盖逻辑，不为联调改后端。

- [x] D01 · types/docker.ts：+DockerTerminalCheckData（预检 7 字段）；+DOCKER_CONTAINER_TERMINAL_WS_PATH；
      +targetGoneCloseText（按重拉清单实况细分：不在清单=已删除 / 非 running=已停止 / running=已重启 /
      拉取失败=通用，PageSpec 5.9 四次收尾）；DK_ERROR_TEXT +DK_033/034
- [x] D02 · api/docker.ts：+containerTerminalCheck（GET /docker/container/terminal-check）；头注释 24→26 Action
- [x] D03 · stores/terminal.ts：createSession 返回新标签 id（容器窗口需持有标签句柄；主机流程零变化）
- [x] D04 · views/terminal/components/SessionPane.vue：+variant 形态 prop（page 默认=终端页现状不变；
      window=容器终端窗口宿主——断开反馈 NAlert 与操作行由窗口侧按 5.9 编排，面板内只保留
      xterm 宿主/预告条/粘贴确认，会话逻辑零分叉）
- [x] D05 · views/docker/components/ContainerTerminalModal.vue 新组件：预检（失败分流 DK_003/004/033/034/
      TERM_001/006/DK_002，toast 后关窗）→ createSession(container_exec, endpoint 注入
      /docker/container/terminal-connect) → 状态条（shell/runUser/会话前 8 位/限额/并发提示）→
      closed 断开反馈（target_gone 自动重拉清单 + 细分文案 + 仅「关闭」；其余原因「重新连接」
      =重新预检+新会话；panel_session_invalid「重新登录」）+ 握手失败窗口保留 NAlert + 重拉清单
- [x] D06 · views/docker/index.vue：容器操作列「终端」按钮居首（admin ∧ state==='running' 渲染，
      非确认类只开窗口）；同页只开一个终端窗口（开新关旧）；操作列宽 300→340；页面卸载关窗断 WS
- [x] F01 · types/firewall.ts：+FirewallCapability；BackendStatusData +capabilities；+服务规则/名单/区域
      三投影与 8 个请求响应类型；FirewallDangerInfo 扩三维度（hit/address/zone/service/interface/clientIp）+
      isDangerInfo/dangerHintText（clientIp 为空时「无法确定你当前的访问地址…」替代文案，W-03）；
      FW_ERROR_TEXT +FW_011~015
- [x] F02 · api/firewall.ts：+serviceRuleList/Create/Delete、addressRuleList/Create/Delete、
      zoneList/zoneSetDefault/zoneBindInterface（8 个，读 GET + 写 POST）；头注释 5→14 Action
- [x] F03 · stores/firewall.ts：+serviceRule/addressRule/zone 三清单（items/total/generatedAt/loading/
      loaded/stale）+ availableServices + addressListTypeFilter + defaultZone + zoneInterfaces +
      三弹窗态 + markXxxStale + ensureTabLoaded 扩展；capabilities 能力面进状态；FW_009/010 兜底覆盖新清单
- [x] F04 · views/firewall/index.vue：页签 2→5（按 capabilities 渲染：ufw 三页签/firewalld 五页签）；
      页头与 Tab1 工具条「规则所在区域」（firewalld）；三份新清单页签（懒加载/过期重拉）
- [x] F05 · views/firewall/components/AddServiceRuleModal.vue 新（5.5：服务下拉=availableServices 必选/
      来源可空 CIDR/处理方式固定三值）；AddAddressRuleModal.vue 新（5.6：名单类型 radio 默认白名单/
      地址必填/处理方式联动——白名单固定放行、黑名单选拒绝或丢弃）；BindInterfaceModal.vue 新
      （5.7：网卡只读/目标区域下拉必选，默认当前区域）
- [x] F06 · views/firewall/index.vue 写动作与 FW_005：服务规则/名单增删（Popconfirm 确认，命中面板端口/
      包含你当前访问地址加强文案）、区域表「设为默认区域」（Popconfirm，allowsPanelPort false/null 加强）、
      网卡「调整所属区域」（Modal）；pendingDanger 扩八类；危险确认 Modal 三维度（hit 分流文案与
      命中详情，clientIp 空时不显示该行）；区域切换成功重拉 zoneList + 四清单标记过期；既有感叹号文案净化
- [x] F07 · 测试：types/__tests__/docker.test.ts 新（预检契约/targetGone 细分文案/DK_033/034）；
      types/__tests__/firewall.test.ts 扩（capabilities/三投影/danger 三维度文案/FW_011~015）；
      stores/__tests__/firewall.test.ts 扩（三清单加载/筛选/stale 链/弹窗态）；
      views/docker/__tests__/containerTerminal.test.ts 新（入口链路源码断言 + 预检失败分流 + 断开细分）；
      views/firewall/__tests__/fwV07.test.ts 新（页签能力面/六入口四环/三弹窗表单约束/确认类按钮不自带执行）
- [x] F08 · 门禁自验实跑（frontend/ 下）：npm run typecheck / npm run test / npm run build +
      frontend-rules §6 扫描（F-01~F-07），结果回填本节
- [x] 入口可达性核对（触发→弹窗→Action→端点）回填本节
- [x] 偏差登记（编号接续 A-F44）回填本节
- [x] 未完成项与交接回填本节

- [x] 门禁自验结果（2026-12-01，frontend/ 下实跑）：`npm run typecheck`（vue-tsc --noEmit）exit 0；
      `npm run test`（vitest run）60 文件 951 用例全过（既有 55 文件 874 + 本轮新增/扩展 77：
      types/docker 新 8、types/firewall 新 12、stores/firewall 新 14、views/firewall fwV07 新 30、
      views/docker containerTerminal 新 13；既有 utils/docker.test.ts DK_ERROR_TEXT 计数 32→34
      〔api v1.3 增 DK_033/034，既有断言随契约更新〕）；`npm run build`（vue-tsc && vite build）
      exit 0（33.4s；500kB 警告为既有 monaco/echarts/history 块非本轮产物）；frontend-rules §6 扫描：
      F-01（无 Options API）/F-03（views 无裸 fetch）/F-04（无混入组件库）/F-05（无原生弹窗）
      grep 全 0 命中；F-02 无 `any`；F-07 新增文案逐条人工读 + grep（全角感叹号/emoji/内部编号
      进用户面 0 命中；既有「…失去访问！」感叹号文案本轮随 FW_005 三维度改造一并净化为「。」）。
      确认类触发按钮结构性约束由既有 confirm-trigger 全仓扫描覆盖（随全量测试绿）。
- [x] 入口可达性核对（触发 → 弹窗/确认 → Action → 端点；docker-mgmt 1 条 + firewall 6 条）：
  docker-mgmt（容器内终端，PageSpec 5.9）：
  ①容器 Tab 操作列「终端」（admin ∧ state==='running' 渲染、居首；不依据 supportedActions，api D-21；
    非确认类按钮，点击只开窗口）→ ContainerTerminalModal（NModal 960px、终端区 520px、
    mask/Esc/标题 X 均不可关——唯一关闭路径=底部「关闭」）→ 打开即 containerTerminalCheck →
    GET /docker/container/terminal-check?containerId= → 通过后 terminalStore.createSession
    （endpoint 注入 wsPath=/docker/container/terminal-connect + query={containerId} +
    title=「容器终端 · {name}」）→ WS /docker/container/terminal-connect；
  ·同页只开一个窗口：父页 terminalTarget 单状态 + 组件 containerId 单 watcher（打开/换目标都是
    一次 containerId 变化；换目标旧会话 removeTab 先行——「打开新的即关闭旧的」）；
  ·预检失败七码分流（DK_003/004 warning+重拉清单+关窗；DK_033 warning+关窗；DK_034/TERM_006
    error+关窗；TERM_001 warning+关窗；DK_002 跳引导态+关窗）→ toast 呈现原因（偏差 A-F46）；
  ·握手失败窗口保留 NAlert +「重新连接」（429 超限同落本分流）；AUTH_001/002 跳登录；
  ·closed 帧：target_gone → 无筛选 containerList 重拉 + targetGoneCloseText 细分
    （不在清单=已删除 / 非 running=已停止 / running=已重启 / 拉取失败通用）+ 页面清单刷新，
    仅「关闭」；其余原因「重新连接」=重新预检+新会话；panel_session_invalid「重新登录」；
  ·关闭/卸载配对：底部「关闭」→ removeTab（WS close → 服务端主动关闭清理）→ 关窗；
    组件卸载（含页面离开）兜底 removeTab + 清预告定时器，无残留会话；
  ·空闲预告条 / 粘贴确认 / 断开反馈随 SessionPane（window 形态）与 terminalStore 同源生效。
  firewall（v1.1）：
  ②服务规则页签（仅 capabilities 含 service_rule 渲染）工具栏「添加服务规则」（admin，在途禁用）→
    openAddServiceDialog → store.addServiceDialogVisible → AddServiceRuleModal（服务下拉必选=
    availableServices、未选禁用添加 / 来源可空 CIDR 预校验 / 处理方式固定三值默认放行）→
    submit → onServiceCreateSubmit → serviceRuleCreate → POST /firewall/service-rule/create；
  ③服务规则表操作列「删除」→ NPopconfirm「确认删除服务规则 {service}？」（isPanelPort true/null
    加强文案）→ onPositiveClick → execServiceDelete → POST /firewall/service-rule/delete；
  ④IP 黑白名单页签（capabilities 含 address_rule 渲染）工具栏「添加名单条目」（admin）→
    openAddAddressDialog → AddAddressRuleModal（名单类型 radio 默认白名单；白名单固定放行只读、
    黑名单选拒绝默认或丢弃并随类型重置；地址必填单 IP 或网段预校验）→ submit {address, action}
    （listType 为 UI 派生不入请求）→ addressRuleCreate → POST /firewall/address-rule/create；
  ⑤名单表操作列「删除」→ NPopconfirm「确认删除名单条目 {address}？」（isClientSource ∧ allow
    加强文案）→ execAddressDelete → POST /firewall/address-rule/delete；
  ⑥区域页签（仅 capabilities 含 zone 渲染）表 A「设为默认区域」（isDefault 行不显示）→ NPopconfirm
    「将默认区域切换为 {zone}？…」（allowsPanelPort false/null 加强文案）→ requestZoneSetDefault →
    execZoneSetDefault → zoneSetDefault → POST /firewall/zone/set-default（changed=true 重拉
    zoneList+四清单标记过期；changed=false info 不重拉）；
  ⑦网卡归属表「调整所属区域」→ openBindInterface → BindInterfaceModal（网卡只读；目标区域默认=
    当前所属区域、未指定为默认区域；未选禁用调整）→ onZoneBindSubmit → zoneBindInterface →
    POST /firewall/zone/bind-interface（FW_014/015 Modal 内错误保持打开+重拉区域清单）；
  ·页签按 capabilities 渲染（D-19）、三份新清单懒加载/过期重拉；FW_005 危险确认 Modal 三维度
    （hit 分流文案与命中详情，clientIp 空时不显示该行并换替代文案）——pendingDanger 八类，
    「确认执行」（error 态）才带 confirmDanger 重提交；区域级互斥 zoneBusy 禁两表按钮；
  ·审计动作码释义（任务④）：firewall 新 6 码（service/address_rule_created·deleted、
    zone_default_changed、zone_interface_changed）与容器终端 2 码（container_terminal_opened/
    closed）均已在 enums.ts AUDIT_ACTION_TEXT（R5 字典）有中文释义，fwV07 测试锁定。
- [x] 偏差登记（编号接续 A-F44）：
  A-F45 容器终端窗口按 PageSpec terminal 4.5 复用 views/terminal/components/SessionPane.vue
  （跨模块 import views 内部文件与 frontend-rules §2 🟡 条目冲突，设计明示复用清单优先）——
  为此给 SessionPane 增加 variant 形态 prop（默认 page=终端页现状零变化；window=断开反馈由
  窗口按 docker-mgmt 5.9 编排，面板内保留 xterm 宿主/预告条/粘贴确认，会话逻辑零分叉）；
  A-F46 预检失败用 message toast 呈现原因后关窗（PageSpec 5.9「窗口内 NAlert 呈现后关闭窗口」
  ——七类预检失败全部标注「关闭窗口」，窗口关闭后 NAlert 无处呈现，toast 为仓库既有分流通道、
  满足「失败原因直接可见」；握手失败保留窗口走 NAlert + 重新连接）；
  A-F47 容器终端会话落在 terminalStore 共享 tabs[]（并发合并计数的服务端口径在前端的状态落法；
  页面卸载自动关闭使容器会话不跨页存活，终端页不会出现容器标签）；createSession 返回值
  void→string（A-F48，新标签 id，容器窗口持有句柄；原调用方忽略返回值零变化）；
  A-F49 isDangerInfo 收紧为带 hit 的三维度 shape（v1.0 旧 shape 不再收窄）；data 收窄失败时
  dangerHintText(null) 按端口维度固定文案兜底，不呈现空警示；
  A-F50 名单删除 FW_003 文案按 PageSpec 4.6 用「该条目已不存在…」（端口规则仍用 FW_ERROR_TEXT
  的「该规则已不存在…」——同码两口径按各自 PageSpec）；
  A-F51 既有感叹号文案净化：端口规则删除加强文案「…失去访问！」→「。」、FW_005 既有兜底文案
  替换为 5.3 v1.1 三维度文案（Gate 1 记录「4.3 既有感叹号文案批5 已登记归代码阶段」）；
  A-F52 区域写请求 FW_005 回提值落法：ApiError.data 不含请求参数，页面以 lastZoneTarget/
  lastBindInterface 暂存发起时参数（端口规则 req/ruleKey 回提的同款模式）；
  A-F53 名单过期落法：markAllRuleListsStale 将 addressRuleLoaded 复位（名单带筛选状态，复位后
  切回按当前筛选重拉；避免 stale+filter 双重语义）；target_gone 细分判定用无筛选 containerList()
  （A-F54，状态筛选会使「不在清单=已删除」误判；页面清单另经 store.loadContainers() 刷新）；
  A-F55 预检/握手竞态守卫：ContainerTerminalModal 以 startSeq 序号作废过期流程（同页换目标/
  快速开关窗时旧预检结果不建会话），会话建立后窗口已关的兜底 removeTab 立即回收。
- [x] 未完成项与交接：①backend/web/dist 未同步（归集成轮 make web，R1~R7 同口径）；②本机后端
  GET /docker/container/terminal-check、WS /docker/container/terminal-connect 与 firewall 9 个
  新接口由后端同轮并行——前端按 api-docker-mgmt.md v1.3 / api-firewall.md v1.1 契约先行落码，
  vitest 行为级+源码断言覆盖（951 用例全绿），联调归 Gate 2；③容器终端的 ready 帧 limits 五字段
  （含 idleWarnSeconds/pasteConfirm）与 target 由服务端对托管会话下发（api-terminal v1.3 I-09），
  前端对缺省容忍（帧解析白名单 R2 已就绪）——后端未下发 pasteConfirm 时确认弹窗不触发、
  无 idleWarnSeconds 时不显示预告条，均为设计内降级；④firewalld 环境的页签/富规则/区域联动、
  ufw 环境的三页签，Gate 2 冒烟时按 capabilities 实况核对；⑤「规则所在区域」页头灰字取自
  最近一次清单响应 backend.zone / zoneList.defaultZone，首次进入（清单未拉）不呈现属预期；
  ⑥容器暂停期间窗口保持打开、终端暂无响应（api D-22 正式口径），界面无「已暂停」提示为
  登记的已知局限（PageSpec 5.9），不补轮询。
## v0.7 收尾（2026-12-01，R3/R4/R8 报告预留的跨层断言补齐；收尾子代理）

- 背景：R3（remove-entry.test.ts 头注释预留位）、R4、R8 报告均注明「后端路由落齐后补跨层断言」。后端已落齐，本小节补入；写法沿用仓库既有先例 restructure-entry.test.ts（`backendRoutes()` 读后端模块目录全部非测试 .go 源码，取 `Prefix()` + 各 `.GET/.POST(` 路径成集合；`expectApiRoute()` 从前端 api 函数体提取请求地址断言属于该集合——不依赖路由排列顺序与空白格式，失败信息带函数名与端点）。
- 落点与断言量（新增 20 用例，971 全绿）：
  - site-mgmt：`views/site-mgmt/__tests__/remove-entry.test.ts` 新 describe「⑥ 后端路由注册」——siteRemovePreview/siteDelete/siteUnmanage/siteManage/siteSecurityHeaders 五函数 ↔ backend sitemgmt 路由（it.each 5）；头注释预留位说明同步更新。
  - panel-core：`views/panel-core/settings/__tests__/sessionActions.test.ts` describe ① 新增 1 用例——/panel/config/update-session 已注册 + sessionUpdate 请求地址对齐（本文件在 settings/__tests__ 比标准深度多一层，BACKEND_API 取 6 级上级）。
  - db-tools：`views/db-tools/__tests__/syncState.test.ts` 新 describe「后端契约」3 用例——dto.go 含 json:"entryPathStale"/"credentialStale"/"landingLoaded" 三标签（tag 字符串字面量断言，不依赖字段顺序）、前端 DbToolItem 三字段同名 `boolean | null`、dbtoolList ↔ /dbtool/tool/list 已注册（dbtools 路由在 module.go，逐文件扫描先例天然覆盖）。
  - docker-mgmt：`views/docker/__tests__/containerTerminal.test.ts` 新 describe 2 用例——/docker/container/terminal-check 已注册 + containerTerminalCheck 请求地址对齐；/docker/container/terminal-connect 已注册 + types/docker.ts `DOCKER_CONTAINER_TERMINAL_WS_PATH` 常量与之对齐。
  - firewall：`views/firewall/__tests__/fwV07.test.ts` 新 describe「后端路由注册」it.each 9——service-rule/list·create·delete、address-rule/list·create·delete、zone/list·set-default·bind-interface ↔ backend firewall 路由。
- 首次运行结果：typecheck 过；`npm run test` 首跑 1 失败——sessionActions.test.ts 的 ENOENT（BACKEND_API 相对深度按 views/<m>/__tests__ 写成 5 级，本文件在 settings/__tests__ 实际需 6 级）＝测试写错，非缺路由；修正深度后 60 文件 971 用例全绿（既有 951 + 新增 20）。未改任何后端路由、未删断言。
- 验证：`npm run typecheck` 0 错误；`npm run test` 60 files / 971 tests passed；`npm run build` exit 0（30.19s，chunk >500kB 警告为既有）。
- 给 Gate 2：跨层断言读的是后端源码文件（跨仓相对路径），前端 CI 与后端 checkout 必须同仓同层（monorepo 内成立）；后端未来若把路由搬出 `internal/api/<module>/`（如 dbtools 本就在 module.go），逐文件扫描写法不受影响，搬出目录才需同步路径。

## v0.7.0 补发增量（site-mgmt 详情抽屉块级切换，2026-12-01，api-site-mgmt.md v3.1 / PageSpec admin site-mgmt v1.5「代码对齐补记」）

> 设计输入：site-mgmt.md 4.4「v1.1 聚合条目」+「块级切换边界（2026-12-01 代码对齐补记）」五条边界（当前块初值 / 开关取所选块 enabled / 全部按 siteId 的操作作用于所选块 / 清单区两角色可见 / 写请求期间禁用切换+迟到响应丢弃）
> + api-site-mgmt.md §4.2.4 GET /sites/site/detail（响应=聚合组级字段 + **当前 siteId 所指块**的 securityHeaders/locations/rawBlocks；blocks[] 每块自带 siteId/listen/enabled/certRef/certId/certStatus）。
> v1.1 D-17 设计早已定稿过 Gate 1，此前的欠账（抽屉全部操作写死 blocks[0]）本轮补齐；**后端零改动**，设计文档只读。

- [x] F01 · types/site.ts：+呈现层纯函数 `currentBlockOf(detail, siteId)`（按 siteId 取 blocks[] 块级子项，detail 未载入/无该块返回 null）与 `applyToggleResult(detail, r)`（启停响应按**响应 siteId** 回写对应块+重算组级 enabled=任一块生效；不改入参；blocks 无该块原样返回）
- [x] F02 · SiteDetailDrawer.vue（五条边界全部落地）：①「当前块」状态 `currentSiteId` 初值=打开抽屉传入的 siteId（watch 落值；列表行=组内首块、展开块清单点击=该块）；②顶部启停开关呈现所选块 enabled（`currentBlock` 取 blocks[] 对应项，非组级聚合值）、写操作带所选块 siteId、成功 `applyToggleResult` 按响应 siteId 回写并 `emit('list-changed')`；③全部按 siteId 寻址的操作改为所选块——基本信息编辑 siteUpdate / 反代更新 proxyUpdate / 安全响应头 siteSecurityHeaders / 源码编辑路由 / 终点动作 emit('remove') / 日志 logTail（⚠️A15 链自所选块起）；证书 Card 由组级 `detail.certRef/certId/certStatus` 改为呈现所选块 `currentBlock` 证书引用；④多块条目（blocks>1）在标题/开关之下、Card 之上渲染「server 块清单」区：只读行（序号/siteId/监听/启停 tag/证书引用），当前块高亮+「当前」tag，头部「共 N 个 server 块，当前显示：第 N 块（点击行可切换）」，两角色可见可切换；单块条目不渲染；⑤`writeBusy`（toggling/infoSaving/proxySaving/shToggling）进行中清单行禁用；detail 与 logTail 迟到响应按 siteId 比对丢弃；切换块只重发 detail+logTail（GET 读，零写请求）
- [x] F03 · index.vue：renderExpand 块行可点击（`block-row--clickable`+role=button+hover）→ `openDetailBySiteId(b.siteId)` 打开抽屉并定位该块（边界①后半句），加一行操作提示；`openDetail`（列表行主域名/日志入口）维持定位组内首块
- [x] F04 · 测试：`types/__tests__/site.test.ts` 扩（currentBlockOf 两例 / applyToggleResult 四例——按响应 siteId 落块、组级重算、未知 siteId 原样返回、不改入参）；`views/site-mgmt/__tests__/drawer-block-switch.test.ts` 新（22 用例源码断言：清单区渲染条件 / 切换纯读零写 / 初值 / 七个 siteId 寻址函数逐个断言取 currentSiteId / 抽屉全文不再出现 blocks[0] / 证书 Card 不再取组级聚合值 / 开关取 currentBlock 且不再读 detail.enabled / writeBusy 汇总+禁用 / 迟到响应双通道丢弃 / readonly 开关门控+清单区无角色门控 / 展开行点击定位）
- [x] F05 · 门禁自验实跑（2026-12-01，frontend/ 下）：`npm run typecheck` exit 0（首跑 1 错：测试误从 '@/types/site' 导入未再导出的 SiteEnabled，改从 '@/types/enums' 导入后过）；`npm run test` 61 文件 999 用例全过（既有 60 文件 971 + 本轮 types/site 22→28 与 drawer-block-switch 新 22）；`npm run build` exit 0（30.14s；chunk >500kB 警告为既有 monaco/echarts/history 块）；frontend-rules §6 扫描 F-01~F-05 grep 全 0 命中、无 `any`；F-07 文案逐条人工读+grep（新增用户面字符串无感叹号/emoji/内部编号；「实况」命中为 HTML 注释非用户面；无硬编码 hex 色值）
- [x] 入口可达性核对（抽屉内每个写操作 → **所选块** siteId；触发 → 弹窗/确认 → Action → 端点）：
  ①顶部启停开关（admin；呈现所选块 enabled）→ NPopconfirm（多块条目文案明示「当前选中的 server 块」）→ 确认 → onToggle → siteEnable/siteDisable {siteId: 所选块} → POST /sites/site/enable|disable（1 写；toggling 在途禁开关，writeBusy 其间清单禁切换；成功按响应 siteId 回写该块+组级重算+刷新列表）；
  ②基本信息「编辑」→ 编辑态表单 →「保存并生效」→ submitInfoEdit → siteUpdate {siteId: 所选块} → POST /sites/site/update（1 写；成功关编辑态+刷新列表+重读详情）；
  ③反向代理「编辑」（仅反代站点）→ 表单 → 保存 → submitProxyEdit → proxyUpdate {siteId: 所选块} → POST /sites/proxy/update（1 写）；
  ④安全响应头 NSwitch（admin）→ NPopconfirm → onSecurityHeaders → siteSecurityHeaders {siteId: 所选块, enabled} → POST /sites/site/security-headers（1 写；SITE_015 内联提示回弹；成功重读详情）；
  ⑤Raw 块「源码编辑」→ goSource → 路由 /sites/{所选块 siteId}/source（0 写）；
  ⑥底部终点动作（admin，按来源一项）→ emit('remove', {siteId: 所选块, primaryDomain}) → 宿主收起抽屉 → SiteRemoveModal（打开即 GET /sites/site/remove-preview 只读预检）→ 确认后 siteDelete/siteUnmanage → POST /sites/site/delete|unmanage（弹窗内 1 写；服务端按同文件同域名全集聚合，任一块 siteId 等价）；
  ⑦server 块清单行点击 → selectBlock → 仅 GET /sites/site/detail + GET /sites/log/tail（0 写；writeBusy 其间禁用；迟到响应按 siteId 丢弃）；
  ⑧证书 Card「去证书页部署/管理」→ 路由 /certificates（0 写；部署/解除/更新/重试在证书页按 certId 寻址，api 语义不重复承载）；
  ⑨日志 Tab/行数/刷新 → logTail {siteId: 所选块}（GET，0 写）；readonly：无开关（只读 tag 呈现所选块状态）、无编辑入口、无终点动作区，清单区可见可切换（查看类）。
  确认类按钮均为确认层触发器、一次点击一个写请求；抽屉单例挂载 site-list（无多分栏复用问题）。
- [x] 偏差登记（编号接续 A-F55）：
  A-F56 切换块时未保存的编辑态直接收起（基本信息/反代表单未保存修改随切块丢弃）——设计未规定「编辑中切块」行为，收起比「带着上一块表单内容把写请求发给新块」安全（fail-closed）；打开抽屉/换行同样收起（既有行为）。
  A-F57 切换块期间保留上一块 detail 内容待新响应替换（不整屏 spinner）——清单区头部与顶部开关取自 blocks[]（组内数据）即时反映所选块，块级 Card（安全响应头/证书/location/Raw）随新 detail 到达自然重载（边界③「随新 detail 重载」语义）；打开抽屉/换行仍是全新装载（清 detail 显 spinner，既有行为）。
  A-F58 切换块同时重发 logTail 并清空上一块日志——日志路径 ⚠️A15 解析链自所选块的 server 块指令起（api §4.2.4 log/tail 按块解析），属边界③列举的「日志定位」；迟到 logTail 响应同 detail 一样按 siteId 丢弃（任务消息「迟到响应按 siteId 比对丢弃」落在两条读通道上）。
  A-F59 终点动作（删除/移出管理）传所选块 siteId——api remove-preview/delete/unmanage 按「同文件同域名全集」聚合寻址，组内任一块 siteId 等价，不新增往返、不改变服务端口径。
  A-F60 多块条目的启停确认文案与成功 toast 明示「当前选中的 server 块」（单块条目沿用「该站点」既有文案）——PageSpec 未给多块变体，按边界②「开关作用于所选块」语义落实；「server 块」沿用该 Drawer 既有文案与 PageSpec 用词，无内部编号。
- [x] 未完成项与交接：①backend/web/dist 未同步（归集成轮 `make web`，既有口径）；②无后端改动、无接口契约变化（消费 GET /sites/site/detail 的 blocks[] 与块级 securityHeaders——既有字段）；③本机冒烟建议（Gate 2）：多块聚合站点（同文件 80 + 443 ssl）展开行点第二块 → 抽屉直接定位第二块 → 顶部开关只作用于第二块 → 切换后安全响应头/证书/location/Raw/日志随块变化 → 写请求进行中清单行禁用；④清单区在 640 宽抽屉内 flex-wrap 换行呈现，siteId 全文靠 title/mono 折行呈现（未截断省略）。
- CHANGELOG 素材：站点详情抽屉支持多配置块（server 块）站点按块查看与操作——多块站点顶部出现「server 块」清单，点击切换查看每一块的监听端口、启停状态、证书引用、安全响应头、路径规则与配置原文；顶部启停开关、站点信息编辑、反向代理、安全响应头、源码编辑、日志均作用于当前选中的块，不再固定作用于第一块。

## v0.7.0 补发增量（panel-core 设置页 HTTPS 卡 + site-mgmt 证书页面板卡与行操作 + 审计字典 173，2026-12-01，api-panel-core.md v3.4 / api-site-mgmt.md v3.2 / PageSpec panel-core v1.8 · site-mgmt v1.6 / readonly v1.8 · v1.5）

> 设计输入：d0-clarification-v070-panel-cert-lifecycle-2026-12-01.md F1~F9（本轮 F1/F3/F4/F5/F6/F9 前端侧）+ Gate 1 报告 05-reports/gate1-v070-panel-cert-2026-12-01.md（W-07 预禁规则与 PANEL_015 两态文案、W-08 cert/status 独有字段、W-06 审计字典 173 交接，均已按订正后口径落码）。后端由并行子代理实现，接口按文档契约先行；跨层路由断言按任务书留 describe 占位（panelCertLifecycle.test.ts / panelCertCard.test.ts 各 it.todo 2 条，后端落齐后按 restructure-entry.test.ts 的 backendRoutes() 写法补真断言）。

- [x] F01 · 类型与 api 层：types/panel.ts——PanelHttpsConfig +bootMode/restartPending（A-P3/F6）、PanelCertStatusItem +domainMismatch/certDomains、PanelCertStatusData +bindDomain（Gate 1 W-08：只由 cert/status 下发）、+PanelCertDeployReq/PanelCertDeployData/PanelCertDetachData、PanelErrorCode +PANEL_015（不入 PANEL_ERROR_TEXT——两态文案页面级，避免拦截器无数据误报）；api/panel.ts +certDeployToPanel（POST /panel/cert/deploy）与 certDetach（POST /panel/cert/detach），头注释 11→13 Action；types/site.ts CertItem +installedOnPanel（指纹比对，v3.2）
- [x] F02 · 呈现纯函数（types/panel.ts，两页面共用单一事实源）：PANEL_CERT_SOURCE_TEXT / certDomainsText / certCoversDomain（SAN 覆盖判定，无绑定域名视为相符）/ certMismatchAlertText·certMismatchTagText / httpsBootServiceText·httpsRestartBannerText（待重启横幅含启动时按哪种方式在服务）/ panelInstallRowState（「安装已有证书」弹窗行级预禁与证书行「安装到面板」同款规则；W-07：未绑定域名不按域名禁用）/ PANEL_015 两态常量与 panelCertDeployDeniedText / panelCertDetachConfirmText / 成功 toast 常量
- [x] F03 · 共享组件 src/components/AppPanelCertInstallModal.vue（设置页与证书页卡共用——D0 §4 不复制实现）：数据源 GET /sites/cert/list 仅列 valid/expiring_soon；行级预禁 + tooltip；「安装」= NPopconfirm 触发器（确认类按钮不自带执行，确认后一个写请求）；CERT_001→刷新重试提示、PANEL_015→两态单句；未绑定域名说明「未绑定域名，任何有效证书均可安装」；空态如实说明
- [x] F04 · 设置页（PageSpec panel-core v1.8 Card 4）：HttpsCard.vue——域名不符警示 NAlert（domainMismatch=true 且绑定域名非空；正文「…需要为新域名单独申请证书」）+「为当前域名申请」（admin、复用 certRequest 与 ≤120s loading 文案「正在为新域名…请勿关闭页面」；成功 toast 分流替换式文案）/「安装已有证书」（面板已有证书时文案「更换面板证书」）/「解除面板证书」（NPopconfirm 强确认→certDetach→toast「已解除面板证书，HTTPS 已关闭（重启面板服务后生效）」）；证书摘要 +「域名不符」red tag（tooltip 共享文案，readonly 可见）；acme 面板申请按钮不符时可用 + 替换式 hint + 自动续期 hint 注明不符不自动续期（F7）；HTTPS 待重启三处呈现（页面级横幅 + 卡顶警示 + 「监听待重启」角标）与 bootMode 内联 hint；模式保存 toast 订正（to off=「已保存。HTTPS 将在重启面板服务后关闭」，A-P3）；settings/index.vue 页面级横幅 +https.restartPending 行（v1.8 横幅表第 4 行）
- [x] F05 · 证书页（PageSpec site-mgmt v1.6）：新 PanelCertCard.vue 顶部常驻卡——标题+当前 HTTPS 模式 tag+待重启 tag（tooltip）、来源（PANEL_CERT_SOURCE_TEXT）/覆盖域名/有效期至（30 天内橙）/相符·不符 tag+警示条；操作「为当前域名申请」（mismatch 时渲染）「安装已有证书」（共享弹窗）「从面板解除」（NPopconfirm「下方证书记录不受影响」口径），全部收在 authStore.isAdmin 门控内（readonly 三按钮不渲染）；写动作成功 emit('changed')→宿主刷新证书清单；index.vue——主域名列 installedOnPanel=true 并列 blue「已安装到面板」tag+tooltip（两角色可见）、行内详情 Modal 同步标识、operList +「安装到面板」（valid/expiring_soon 行渲染，panelInstallRowState 预禁，NPopconfirm→certDeployToPanel）+「从面板解除」（installedOnPanel 行渲染，NPopconfirm→certDetach；面板解除不走 certUndeploy——CERT_006 面板场景订正 D0 P4/R4）；onPanelWriteDone 刷新 certList+panelStore 两组数据源
- [x] F06 · readonly 同步：HttpsCard 警示条/tag/横幅/角标均为查看类两角色可见（操作按钮已有 admin 门控）；PanelCertCard 卡两角色可见、操作区整块 admin 门控；证书页行 tag readonly 可见、operList 不渲染（既有）
- [x] F07 · 审计字典 173（account-auth §4.3 W-06 交接）：enums.ts AUDIT_ACTION_TEXT 170→173（+panel_cert_deployed=安装证书到面板 / panel_cert_detached=解除面板证书 / panel_https_forced_off=强制关闭面板 HTTPS，panel-core 分组 7→10，唯一数据源注记 v2.4→v2.5）；enums.test.ts 计数与锚点同步；b5-entry.test.ts 字典源标注断言随 v2.5 订正（该测试钉死旧注记文本，属 W-06 指针同步的一部分）
- [x] F08 · 测试（vitest，先源码断言+纯函数，后端落齐后补跨层）：types/panel.test.ts +8 describe（certDomainsText/PANEL_CERT_SOURCE_TEXT/certCoversDomain/两段不符文案/httpsBoot·Banner/panelInstallRowState 四态/panelCertDeployDeniedText 两态/detach 确认文案）；views/panel-core/settings/__tests__/panelCertLifecycle.test.ts 新 26 用例+2 todo（警示判定链、申请按钮 admin 门控与 toast 分流、共享弹窗七链路、解除强确认、api 层地址、待重启三处呈现、A-P3 toast 订正）；views/site-mgmt/__tests__/panelCertCard.test.ts 新 21 用例+2 todo（卡数据源与呈现、三按钮 admin 门控、行 tag、行操作确认链、CERT_001/PANEL_015 分流、面板解除≠certUndeploy）；stores/panel.test.ts fixture 随新字段补齐（bootMode/restartPending/bindDomain/domainMismatch/certDomains）；errors.test.ts CertItem fixture +installedOnPanel
- [x] F09 · 门禁自验实跑（frontend/ 下）：`npm run typecheck` exit 0（首跑 3 错：stores/panel.test.ts 三个 fixture 缺新字段——补齐后过）；`npm run test` 63 文件 1061 用例=1056 过+4 todo+1 失败，失败为既有 containerTerminal.test.ts 的负载敏感超时（隔离跑 2.4s 过；剔除本轮两个新测试文件后同样失败——与本轮改动无关，见「未完成项」）；`npm run build` exit 0（35.66s；chunk >500kB 警告为既有）；frontend-rules §6 扫描 F-01~F-05 grep 0 命中、无 any；F-07 文案逐条人工读+grep（新增用户面字符串无感叹号/emoji/内部编号；「证书不适用于当前绑定的域名」等两态文案与 PageSpec 逐字）
- [x] 入口可达性核对（触发 → 弹窗/确认 → Action → 端点；确认类按钮不自带执行、一次点击一个写请求）：
  ①设置页「为当前域名申请」（admin，mismatch 警示内）→ 点击直接执行该按钮自身的动作（非确认类）→ onRequest → certRequest() → POST /panel/cert/request（1 写；loading 防重复；成功刷 certStatus+configDetail）；
  ②设置页「更换面板证书/安装已有证书」（admin）→ installShow=true → AppPanelCertInstallModal（打开即 GET /sites/cert/list 只读）→ 行「安装」→ NPopconfirm（PANEL_INSTALL_ROW_CONFIRM_TEXT，确认前零请求）→ onInstall → certDeployToPanel {certId} → POST /panel/cert/deploy（弹窗内 1 写；CERT_001/PANEL_015 兜底）→ done → HttpsCard.onInstallDone 刷 certStatus+configDetail；
  ③设置页「解除面板证书」（admin，cert 存在时渲染）→ NPopconfirm（panelCertDetachConfirmText，确认前零请求）→ onDetach → certDetach() → POST /panel/cert/detach（1 写）；
  ④证书页卡「为当前域名申请」（admin，mismatch 时渲染）→ 点击 → onRequest → certRequest() → POST /panel/cert/request（1 写；成功 emit changed → 宿主刷新 certList）；
  ⑤证书页卡「安装已有证书」（admin）→ installShow=true → 共享弹窗（同②，同一写入口）；
  ⑥证书页卡「从面板解除」（admin，cert 存在时渲染）→ NPopconfirm（「下方证书记录不受影响」口径）→ onDetach → certDetach() → POST /panel/cert/detach（1 写）；
  ⑦证书行「安装到面板」（admin，valid/expiring_soon 行）→ NPopconfirm（确认前零请求）→ onInstallToPanel → certDeployToPanel {certId} → POST /panel/cert/deploy（1 写；onPanelWriteDone 刷 certList+面板卡）；
  ⑧证书行「从面板解除」（admin，installedOnPanel 行）→ NPopconfirm → onDetachFromPanel → certDetach() → POST /panel/cert/detach（1 写；不走 certUndeploy）；
  ⑨页面级 HTTPS 待重启横幅 / 卡顶警示 / 「监听待重启」角标 / bootMode hint（0 写，restartPending 派生）；readonly：①③⑤⑥⑦⑧全部不渲染，警示与 tag 可见（查看类）。
- [x] 偏差登记（编号接续 A-F60）：
  A-F61 「安装已有证书」弹窗落位共享组件 src/components/AppPanelCertInstallModal.vue（frontend-rules §2「禁止跨模块 import 其他模块 views 内部文件」与 D0 §4「不复制实现」冲突时取下沉公共组件；App 前缀沿 AppNavFeedback/AppTerminal 先例）——两页面同一弹窗实例规则（panelInstallRowState 单一事实源）；
  A-F62 api 函数命名沿 panel-core 自身 PageSpec Action 名 certDeployToPanel/certDetach（site-mgmt PageSpec 的跨模块 Action 名 panelCertDeploy/panelCertDetach 是页面侧 Action 编号，函数以消费模块命名沿「函数名=本模块 Action 名」惯例）；
  A-F63 PANEL_015 两态判态用「发起安装时所选行 + panelStore.certStatusData.bindDomain」而非响应 data（Gate 1 W-07「单句不依赖 data 两值非空」；服务端 data.certDomains/bindDomain 仍可用于 tooltip 补充，本轮未消费——单句已可判态，tooltip 补充句 PageSpec 为「可」非必须）；
  A-F64 模式保存 toast 微调：imported/acme 分支加「已保存，」前缀、off 改「已保存。HTTPS 将在重启面板服务后关闭」（PageSpec v1.8 A-P3 订正只钉死 self_signed/off 两句，imported/acme 按「配置即时保存」口径对齐；重启语义由 restartPending 横幅如实呈现，不逐分支断言监听形态）；
  A-F65 证书页 onPanelWriteDone 同时刷新 panelStore.loadConfig（GET 读；面板卡 https 模式/待重启 tag 需要它，写入后 1 秒内两次 GET 可接受——避免为省一次读引入第三种刷新组合）。
  A-F66 域名不符警示文案两页统一（主会话裁定）：设置页 Card 4 与证书页面板卡原在两份 PageSpec 中措辞略异（「当前证书属于旧域名…与绑定域名…需要为新域名单独申请证书」/「这张证书属于旧域名…与当前绑定的…需要为新域单独申请」），实现取 panel-core 卡口径并由 certMismatchAlertText 单一事实源供两页共用——同一状态两页说同一句话；site-mgmt PageSpec admin v1.6 / readonly v1.5 已由主会话订正为同一句（不升版本，记入其更新记录）。
- [x] 未完成项与交接：①backend/web/dist 未同步（归集成轮 make web，既有口径）；②后端并行子代理尚未落 /panel/cert/deploy、/panel/cert/detach 与 cert/list installedOnPanel（本机检出核实 routes.go 仅既有 10 接口）——前端按 v3.4/v3.2 契约先行落码，两个测试文件的 it.todo 占位在后端落齐后按 backendRoutes() 写法补真断言（断言内容已在占位处写明）；③既有负载敏感超时：containerTerminal.test.ts「endpoint 注入…」在全量并行跑时超 5s 预算（隔离跑 2.4s 过；剔除本轮文件后同样失败——与本轮无关，留后续批次为其单独提高 testTimeout 或降依赖），本轮不改他人测试；④面板证书的「申请证书」在 Card 4 警示条与 acme 面板各有一个入口（同一动作）——沿现实现合并卡结构（Card 4/5 同卡），双入口为 PageSpec 两卡结构的自然结果，均受 requesting 防重复。
- [x] 主会话处置（2026-12-01）：①既有 containerTerminal.test.ts「endpoint 注入…」全量并行时撞 5s 默认预算（体内 resetModules 后动态 import 整个 terminal store，耗时在转译不在逻辑）——为该用例单独放宽超时（it 第三参 30000），改后全量 63 文件 1057 过 + 4 todo；②块级切换前端注释中残留的「v0.8」版本标注（实际并入 v0.7.0 重发）订正为 v0.7.0（12 处，仅注释）。
- [x] 给 Gate 2：①实机冒烟路径——换绑定域名后：设置页出现域名不符警示+tag → 「为当前域名申请」替换式重签（≤2 分钟同步等待）→ 警示消失；证书页顶卡「不符」→行操作「安装到面板」（覆盖域名行）→ 行「已安装到面板」tag →「从面板解除」→ https_mode=off；模式切换后三处待重启呈现与重启后消失；②PANEL_015/CERT_001 兜底文案仅在预禁绕过（数据陈旧）时出现；③跨层断言占位（4 条 it.todo）在后端落齐的批次必须补真并删除占位说明。
- CHANGELOG 素材：换域名后面板证书不再「装不上也解不掉」——设置页与证书页会明确提示「证书属于旧域名，需要为新域名单独申请」，一键为新域名重新签发；网站管理证书页顶部新增「面板访问证书」卡，可查看面板证书来源、覆盖域名、有效期、与绑定域名是否相符及当前 HTTPS 模式；证书清单中正在被面板使用的证书带「已安装到面板」标识，并可直接「安装到面板」「从面板解除」（解除后面板改用明文 HTTP，重启面板服务后生效）；HTTPS 模式的修改改为明确提示「重启面板服务后生效」，待重启期间页面常驻提示当前仍按启动时方式提供服务。升级注意：面板证书的解除入口从站点「解除部署」中分离，此前对旧域名证书解除部署报错（站点未部署此证书）的情况改用「从面板解除」。

## v0.7.1 视觉轮：控制室主题（2026-12-09，visual-theme-control-room-2026-12-09.md v1.1）

- [x] 令牌落地：theme.ts 重写为 TOKENS（暗=主/亮=镜像）+ DG_CSS_VARS + buildOverrides() 程序化产出 Naive themeOverrides；App.vue 把 --dg-* 写到 documentElement；全局 :focus-visible 焦点环。
- [x] 环境卡四行区（删 .rail 彩条、版本行独立）与详情头（surface-1 实底，删 color-mix 渐变与 var(--n-color) 依赖）；EnvLogo 底衬改 surface-2；侧栏图标 services/server→PowerOutline、database→ServerOutline。
- [x] 硬编码色清扫 30 文件：门禁 grep `#[0-9a-fA-F]{6}|rgba?\(` 86 处/35 文件 → 9 处/1 文件（仅 EnvLogo 厂商字形表 VENDOR_INK，带豁免注释）；另清 cornflowerblue 与 --n-* 组件色依赖。
- [x] 偏差登记（编号接续 A-F66）：
  A-F67 redis 引擎 Tag 的紫色 rgba 删除→中性 default chip（令牌表无紫；引擎不是状态）；
  A-F68 xterm canvas 不解析 CSS 变量→挂载时读 documentElement 计算值；选区色用 8 位 hex alpha（源码不落 rgba 字面量）；
  A-F69 DirBrowser 图标色名 cornflowerblue 一并改 --dg-primary；
  A-F70 ResourceBar 焦点环 offset -2px→2px（规格 §3），并加全局 :focus-visible 规则；
  A-F71 版本行 chip 沿用 installedLabel 文案（「已安装 · x.y.z」、title 全版本）、「自启开/关」留标题行状态组——规格 4.1 草图画裸版本号且未画自启，任务口径要求 chip 文字沿用现状、信息零丢失；
  A-F72 截图宿主（Windows）无包管理器，环境卡呈「未探测」中性 chip——结构由源码断言与详情页目视保证。

## v0.7.1 字体轮：自托管 Roboto + Noto Sans SC（2026-12-09，规格 v1.1 §2.1）

- [x] 资产：scripts/fonts/build-ui-fonts.py（上游版本与哈希钉死；语料=前端源码+后端源码+Naive 中文语言包，去注释）产出 src/assets/fonts/ 下 10 个 woff2 + fonts.css + ui-corpus.txt；首屏预加载 Roboto 32 KB + 思源界面子集 262 KB，常用汉字余量 8 片约 813 KB 按需加载；许可证 LICENSE-*.txt（SIL OFL 1.1）。
- [x] 接线：theme.ts 字体栈；index.html 预加载两条 + 加载期底色；main.ts 引入 fonts.css 并在挂载前等字体（≤1500 ms）；字体守卫 src/__tests__/fonts.test.ts 9 条（变异检验：缺字/外部字体地址各一处均能抓住）。
- [x] 等宽收口：FONT_FAMILY_MONO 导出 + --dg-font-mono 令牌（App.vue 下发）；视图层 38 处写死栈（6 种写法）→ var(--dg-font-mono)；xterm 取同一条栈。
- [x] 验证：typecheck 绿；vitest 67 文件 1100/1100；build 绿（预加载改写为带哈希地址，10 个 woff2 进 dist）；e2e 21/21；实页截图暗/亮各 5 页，监控页 209 个文字元素回退系统字体 0 处；首屏渲染时字体已就绪（正常网络 0.1 秒；模拟弱网 1.6 Mbps/150 ms 下 2.5 秒）。
- [x] 偏差登记：
  A-F73 中文下限字重取 430 而非 400（非标准字重）：实测 Windows 100% 缩放 12px/13px 中文，Noto 400 的像素墨量比雅黑浅 17%/12%，430 只浅 7%/3%，与 Roboto 拉丁（浅 4–8%）平衡；规格 v1.1 §2.1 已记。
  A-F74 等宽栈改为「不带连字的等宽字体优先」（Cascadia Mono / Menlo / Consolas），v1.0 栈里的 JetBrains Mono、Cascadia Code 不再进栈——配置与日志里的 != => 不能被连字合成一个符号；终端字体随之从 Consolas 变为 Cascadia Mono（Windows 11）。
  A-F75 index.html 内联两处底色色值（与 --dg-surface-0 明暗同值）：主题脚本执行前用不了 CSS 变量，属「视图不写死色值」的登记例外，改令牌须同步改。
  A-F76 挂载前等字体上限取 1500 ms：实测模拟弱网下脚本执行完时思源子集仍在下载，300 ms 不够，会先按系统字体显示再整页跳变。
  A-F77 界面子集只收「会上屏的字」：用户自己起的中文（站点名、任务名等）不在界面子集，由常用汉字余量片按需承接（同一款字体，首次出现时加载 1–2 片）；两套子集都没有的字逐字回退系统字体。
  A-F78 在线编辑器（Monaco）字体未动：它自带字体栈并用画布量宽，不在本轮范围。
- [x] 未完成项与交接：站点列表空表时最后两列表头（证书/操作）贴在一起——改字体前即如此（空表列宽分配问题），留后续批次。
- CHANGELOG 素材：界面字体换新——中文改用思源黑体、英文数字改用 Roboto，随面板自带，不再取决于访问设备装了什么字体；日志、终端、配置里的中文与界面同款，等宽字体不带连字；暗色模式下加载页面不再先白一下。

## v0.7.1 增量（env-mgmt 包与扩展管理前端，2026-12-10，api-env-mgmt.md v1.9 D-27~D-32；后端同批见 backend/tasks.md R-V071；Gate 1 报告 05-reports/gate1-v071-env-packages-2026-12-09.md §9）

> 主会话串行实现（子代理模型额度用尽期间，非子代理产出）。需求原话见 prd-env-mgmt.md v1.9 FR-14：环境管理里补上 PHP 扩展、Python 的 pip、Node 的 npm / bun / pnpm 的包管理。四项实现口径按用户改选（面板代装 bun/pnpm、卸载警示按实际使用情况判断、版本钉死本轮纳入全部五种通道、非 Linux 隐藏页签）。

- [x] F01 · 类型与接口层：enums.ts 审计字典 173→177（env_ 组 12→16）与 PACKAGE_MANAGER / ENV_PACKAGE_TASK_ACTION 两张字典；env.ts 类型 v1.9（packageSupported，清单 / 可用版本 / 包任务三组 DTO，可空字段如实）；api/env.ts 七个读函数与三个写函数（覆盖 23 个 Action）。
- [x] F02 · 纯函数 packageMeta.ts：包名白名单（与后端正则同源同值）、各管理器文案、版本标注（取服务端 relation）、代装注记解析与代装入口判定、任务文案、php 生效提示。
- [x] F03 · 页签组件 EnvPackagePane.vue：管理器二级页签 / 静态标签、未检出管理器的说明与代装入口、清单表（本地筛选）、安装弹窗（安装包 / 切换版本 / 代装三入口共用）、升级与卸载（气泡确认；命中警示走弹窗）、批量卸载（上限 20）、在途横幅与结果态、php -m 参考区、PEP 668 注记。
- [x] F04 · 任务面板 EnvPackageTaskPanel.vue + EnvTaskDrawer.vue 双页签（环境任务 / 包任务）+ taskColumns.ts 包任务列。
- [x] F05 · store 包任务状态组：任务列表与筛选、详情轮询（5s，终态或请求失败即停）、终态回调。
- [x] F06 · 接线：detail.vue 页签（packageSupported 门控、页签消失时停回「版本」）与 Drawer；index.vue Drawer 与 ENV_003 分流；错误分流（ENV_003 按作用域 / ENV_009 / ENV_011 / ENV_012 / AUTH_012 字段级 / ENV_013 弹窗内提示 / ENV_010 清单失败态）。
- [x] F07 · 只读角色负空间（ADR-018）：无安装 / 升级 / 卸载 / 勾选 / 代装 / 重启入口，清单与任务观测同等可见。
- [x] F08 · 视觉沿用控制室主题：一律 var(--dg-*) 令牌、分段型二级页签、描边卸载按钮、等宽令牌（列渲染函数内联同一令牌）。
- [x] F09 · 自验：typecheck / vitest 全量 / 变异检验 / 字体守卫 / build / 真实浏览器验收 / Playwright 冒烟。

### R-V071 包与扩展管理前端实现报告（2026-12-10；主会话产出）

**1. 文件清单**

- 新增：src/views/env-mgmt/{packageMeta.ts, components/EnvPackagePane.vue, components/EnvPackageTaskPanel.vue, __tests__/envPackageV071.test.ts}。
- 修改：src/types/{enums.ts, env.ts, __tests__/enums.test.ts, __tests__/env.test.ts}；src/api/env.ts；src/stores/env.ts；src/views/env-mgmt/{index.vue, detail.vue, taskColumns.ts, components/EnvTaskDrawer.vue}；src/views/account-auth/__tests__/b5-entry.test.ts（字典指针 → v2.6）。
- 接线改动点：detail.vue 页签联合类型 + packages 与条件渲染、Drawer 双向绑定 kind；index.vue Drawer 绑定 kind；store 新增包任务状态一组。路由零变更、全局拦截器零变更、菜单零变更。

**2. 测试（新增 61 条，envPackageV071.test.ts；分组 ①~⑮）**

- ① 接口对齐：api 层 Action 的路径与方法 ↔ 后端 module.go 路由注册（跨层读后端源码）；包名白名单与后端 package.go 的正则逐字比对。
- ② 类型层：三组 DTO 字段如实，可空字段不写成非空。
- ③ 页签接入：仅 profile.packageSupported 渲染；页签消失时停回「版本」。
- ④ 安装弹窗：触发函数只开弹窗，「确认安装」才发请求。
- ⑤ 升级 / 卸载：气泡确认才执行；命中警示的卸载走弹窗。
- ⑥ 批量卸载：上限 20、超限禁用、勾选集不跨管理器。
- ⑦ 只读角色：无写入口与勾选列；写入口函数自身也拦。
- ⑧ 在途任务：单一 5s 轮询、终态重拉包清单、不重拉环境全景、卸载清理。
- ⑨ 代装 bun / pnpm：未检出给入口、走 npm、完成后告知全局命令目录；npm 自身缺席不给入口（跨层断言后端清单回退同口径）。
- ⑩ PHP 扩展：终态提示重启生效但不自动重启；非 PHP 成功不留常驻横幅。
- ⑪ 指定版本：按需查询、切换版本必须选非当前版本。
- ⑫ 错误分流：ENV_003 按作用域、其余各码文案落位。
- ⑬ 任务 Drawer：环境任务 / 包任务切换，包任务无「引导」列。
- ⑭ 文案卫生 + 纯函数行为。
- ⑮ 视觉约定：二级页签分段型、卸载按钮描边、样式不写死色值。
- 既有测试同步：审计字典 173→177（四条锚点）、两张新字典、b5 指针。
- **变异检验（28 条全部被测试抓住，最终代码上整套实跑）**：页签不受门控、触发函数直接发请求、在途不禁用写入口、轮询间隔改 500ms、终态重拉环境全景、npm 包名首字符放行连字符、审计字典少一码、可用版本接口路径写错、只读拿到操作列、PHP 任务后自动重启、切换版本不选也能确认、批量不拦超限、包任务加「引导」列、ENV_003 不分流、Drawer 不绑定类型、AUTH_012 重复弹、pip 包名首字符放行连字符、代装不走 npm、命中警示仍走气泡、页签消失不停回、非 PHP 也留横幅、二级页签改卡片型、两处卸载按钮改实心、样式写死色值、代装入口只看角色、npm 缺席仍给代装入口、npm 自身也放行代装——逐条改坏均变红，原样恢复后全绿。

**3. 验证命令与结果（2026-12-10 实跑，最终代码）**

- `npm run typecheck`（vue-tsc --noEmit）→ exit 0；`npm run test`（vitest 全量）→ **68 文件 1163 passed**（0 failed / 0 todo）；字体守卫 9/9（字体资产零重建）。
- `npm run build` → exit 0（约 34s，既有 chunk 体积告警）。
- Playwright 冒烟（登录 + 全部侧栏页巡检 + 关键读操作）→ **21/21 passed**（23.5s，系统 Edge 通道）。
- **真实浏览器验收（「包与扩展」专项，无头 Edge + CDP）→ 管理员 77/77、只读 15/15**。手法：本机是 Windows，后端如实报不支持包管理；在浏览器侧用 Fetch 拦截把环境全景与包管理接口改写成 Linux 形态的数据（接口语义与后端一致），其余接口（登录、会话、路由、页面兜底）走真实的本机隔离实例；被测构建是内嵌最终前端的临时二进制（`go build -overlay` 把 backend/web/dist 映射到 frontend/dist，工作区零改动）。沿用户进入路径走：侧栏「环境管理」→ 环境卡「设置」→「包与扩展」。截图 18 张逐张目视（据此改了三处：卸载按钮实心红一排抢过主题 → 描边；每次成功后常驻「完成」横幅 → 只留失败原因与 PHP 生效提示；卡片型二级页签深色下看反 → 分段型）。
- **局限如实**：开发机没有 Linux 包管理通道，浏览器验收验证的是「接口返回 Linux 形态数据时的呈现与交互」；真实包管理器命令下的清单规模、长包名换行、代装后能否被面板进程检出，归 Linux 实机验证。

**4. 入口可达性核对表（真实浏览器逐条点过；确认类按钮不自带执行、一次点击一个写请求）**

| # | 入口 | 触发 → 确认 | Action → 端点 |
|---|------|------------|---------------|
| 1 | 环境卡「设置」→「包与扩展」页签 | profile.packageSupported 门控 | envProfile → GET /env/env/profile |
| 2 | 管理器二级页签切换 | 点页签即重拉清单 | envPackageList → GET /env/package/list |
| 3 | 「未检测到 bun/pnpm」旁「安装」（代装） | 开弹窗（包名锁定）→「确认安装」 | envPackageInstall(manager=npm) → POST /env/package/install |
| 4 | 工具栏「安装包」 | 开弹窗 →（可选）「查看可用版本」→「确认安装」 | envPackageVersions → GET /env/package/versions；envPackageInstall → POST /env/package/install |
| 5 | 行内「升级」 | 气泡确认 | envPackageUpgrade → POST /env/package/upgrade |
| 6 | 行内「其他版本」 | 开弹窗即查版本 → 选非当前版本 →「确认安装」 | envPackageVersions；envPackageInstall(version) → POST /env/package/install |
| 7 | 行内「卸载」（无警示） | 气泡确认 | envPackageUninstall → POST /env/package/uninstall |
| 8 | 行内「卸载」（命中面板依赖警示） | 弹窗加重警示 →「确认卸载」；取消 = 零写请求 | 同上 |
| 9 | 勾选 →「卸载所选（N）」 | 弹窗 →「确认卸载（N）」 | envPackageUninstall(packageNames[]) → POST /env/package/uninstall |
| 10 | 在途横幅「查看输出」 | 展开输出尾 | envPackageTaskDetail → GET /env/package-task/detail（5s 轮询） |
| 11 | 结果条「重启服务」（仅 PHP） | 气泡确认 → 复用页面的服务重启；结果条出现后不自动重启 | envServiceOp → POST /env/service/restart |
| 12 | 「包任务历史」 | Drawer 落在「包任务」 | envPackageTaskList → GET /env/package-task/list |
| 13 | Drawer 点 ID | 详情 + 运行日志 | envPackageTaskDetail |
| 14 | 任务冲突（ENV_011 / ENV_003） | 提示 + 打开 Drawer 并定位任务 | — |
| 15 | npm 缺席、只有 bun | 清单退到 bun；两个未检出管理器只有说明、无「安装」 | GET /env/package/list（不带 manager） |
| 16 | 只读角色 | 上述全部写入口不渲染，全程零写请求 | — |

**5. 设计偏差与裁定（编号接续 A-F78）**

- A-F79：node 的二级管理器页签用分段型（segment），PageSpec 写的是卡片型（card）——实页截图里卡片型在深色主题下选中项比未选中项更暗、看着像反的；分段型是应用内页内二级切换的既有形态。
- A-F80：任务完成后的常驻结果条只保留两种——失败原因、PHP 扩展生效提示；其余成功只弹提示条。首版对所有成功都常驻显示「完成」，每次操作后都要手动关。
- A-F81：「其他版本」入口打开弹窗即自动查询可用版本（这个入口的意图就是选版本）；「安装包」入口仍需手动点「查看可用版本」，不预取。
- A-F82：环境任务在途时，「包与扩展」页签内的写入口一并禁用——服务端对两个方向都拒绝（ENV_003），前端提前禁用省一次必败请求；「包任务历史」「刷新」「筛选」不受影响。
- A-F83：包任务列表按 4.3.3 口径（序号 + ID 链接、无「引导」列）；同一 Drawer 里的环境任务列表是更早的口径，两表列头不完全一致——环境任务表属既有实现，本轮未动。
- A-F84：包任务表 10 列，在 Drawer 内容区宽度下列头超出、出现横向滚动（环境任务表现状相同）；ID 链接在首屏可见。
- A-F85：AUTH_012 除弹窗内字段级提示外，全局拦截器仍会弹一次提示——拦截器是既有全局约定，未为本模块单独摘除。
- A-F86：表格单元格的等宽字体在列渲染函数里内联 `var(--dg-font-mono)`（渲染函数生成的节点不带组件局部样式）；内联的是令牌不是字体栈，与字体轮口径一致。
- A-F87：Drawer「包任务」页签的筛选沿用环境任务页签的约定——改筛选条件后点「刷新」才重查。
- A-F88：页签内「刷新」同时重新接管在途任务——轮询因请求失败自停后，手动刷新是恢复跟踪的入口。
- A-F89（与后端 A-P48 配套，留 Gate 2 确认）：代装「安装」入口只在 bun / pnpm 且 npm 可用时出现；npm 自身未检出时改说明文字（npm → 重新安装 Node 后可恢复；bun/pnpm → 需先有 npm 才能由面板安装）。首版对任何未检出的管理器都给「安装」且一律装 bun——在「npm 被卸载」时会显示「未检测到 npm [安装]」点了却去装 bun。
- INFO：代装弹窗里的「查看可用版本」对 bun / pnpm 同样可用（查的是 npm 源上该包的版本），因此代装也可以指定版本；界面未单独限制（与 D-32①「可带 version」一致）。

**6. 未完成项与交接 / 给 Gate 2**

- 设计文档订正项已于发版前落盘（2026-12-10，用户确认「发版前统一订正」，不升版本）：api-env-mgmt.md 的 D-29 包名正则（与后端 A-P36 同源）、D-27③④ 默认管理器缺席时的清单回退（A-P48 / A-F89）、D-27① 元包规则局限（A-P47）；PageSpec admin env-mgmt 的二级页签「卡片型」→ 分段型（A-F79）与代装入口门控（A-F89），以及 A-F80 ~ A-F82、A-F87、A-F88 的行为注记；订正后跨文档机械核验 91 项 0 失败、引擎检查 11 pass。**Gate 2 结论（2026-12-10，报告 05-reports/gate2-v071-env-packages-2026-12-10.md）**：WARN（CRITICAL 0 / 契约断裂 0，主会话复核）→ 用户经选择题确认：接受本次复核、A-F79 ~ A-F89 全部接受、设计文档发版前统一订正、直接发版 v0.7.1。
- 既有漂移未动：环境任务列表的列口径（A-F83）。
- Linux 实机：真实清单规模与长包名换行、代装后管理器能否被面板进程检出。
- 范围外未动：环境本体既有页面（版本 / 服务 / 配置文件页签）。

**7. CHANGELOG 素材**

（与后端 R-V071 §7 合并成节，前端侧补充）「包与扩展」页签在 PHP-FPM、Python、Node.js 的环境设置页里；Node.js 检出多个包管理器时用页签切换；面板依赖的包卸载前会弹窗加重警示；全部变更在「包任务历史」里可查运行日志；只读账号可以查看但不能操作。


# 新模块 · migration 迁移（2026-12-25，前端编排 F01~F07；PageSpec migration admin/readonly v1.0 + api-migration.md v1.0）

## 状态

- [x] F01 模块分析：页面类型 **hybrid**（单路由 `/migration`：页头在途横幅 + 四页签〔迁移预览 / 任务台账 / 标准版切换 / 宝塔残留清理〕+ 项详情 Drawer + 任务详情 Drawer + 6 个确认弹层）；13 Action（读 7 + 写 6）；14 字典 Key（8 项 migration 定稿 + 6 项既有复用）；readonly 7 读 + 6 负空间；0 独立表单/详情路由。
- [x] F02 类型定义：`src/types/migration.ts`（DTO 逐字段对齐 api §3.5、可空显式 `| null`、13 接口请求/响应类型、`MIG_ERROR_TEXT` 26 码、data 收窄助手、非字典取值集合中文名、detail 按 kind 键值表 `itemDetailRows`、`latestSwitchRollbackTask` 派生、`sortBySuggestedOrder` 等呈现助手）；`src/types/enums.ts` +8 项 migration 字典（S8 池同值 + PageSpec 第 3 节颜色方案）+ `AUDIT_ACTION_TEXT` +13 码（api-account-auth v2.13，246→259）。
- [x] F03 api 层：`src/api/migration.ts` 13 函数（函数名 = PageSpec Action 名 = api §3.5 逐字；写接口缺省字段不传：`pruneOldSnapshots` / `uninstallStandardPackage` / `itemIds`）。
- [x] F04 页面组件：`src/views/migration/index.vue` + `components/` 12 个局部组件（PreviewPane / TasksPane / SwitchPane / CleanupPane / ItemDetailDrawer / TaskDetailDrawer / StartApplyModal / TaskRollbackModal / SwitchApplyModal / SwitchRollbackModal / CleanupApplyModal / CleanupRestoreModal）+ `migrationColumns.ts` + `migrationMeta.ts`。
- [x] F05 状态：`src/stores/migration.ts`（Pinia setup；预览/项详情/任务列表/当前任务详情/标准版候选与预检/清理预览与清理记录；在途单一来源 `inFlightTaskId` + `migrationTaskDetail` 2s 轮询共用单句柄；终态即停；终态跃迁 `refreshEpoch++` + 重拉任务列表〔沿用上次筛选〕；`refreshAfterWrite`；`fetchTaskDetailOnce`）。
- [x] F06 路由注册：`src/router/index.ts` 增 `/migration`（`meta: { title:'迁移', permission:'migration.view' }`）；`vite.config.ts` 增 `/migration` 代理（bypass 仅代理 `/migration/…`，直达页面 `/migration` 交回 Vite）；`MainLayout.vue` 增 `swap: SwapHorizontalOutline`。
- [x] F07 合规检查（frontend-rules §6 + vue-tsc + vitest + build）：见下「门禁记录」。

## 页面/组件清单

| 页面/组件 | 说明 |
|-----------|------|
| `/migration`（index.vue） | 页头说明条 + 在途横幅（`inFlightTaskId`）；页级 MIG_023 NResult；四页签 `?tab=preview\|tasks\|switch\|cleanup` 直达（非法回落 preview，`display-directive="if"`）；任务详情 Drawer 宿主；卸载 `closeTask` + `stopPoll` |
| PreviewPane.vue | 来源状态条三态 + metadataNote + 概览/快照统计（pruneNeeded tooltip）+ runningTaskId 提示；筛选 `category/feasibility/processed`；重新扫描（两角色，清勾选）；开始迁移…（admin only，只开弹层）；表格（admin 勾选列自定义 NCheckbox+NTooltip 禁用原因；MIG_003 高亮）；空态三分流；MIG_024 NAlert / 其他 NResult + 重试 |
| ItemDetailDrawer.vue | 项详情 Drawer（宽 640）：头部 + 概要 + detail 按 kind 键值表；MIG_002 关 Drawer + 提示 + 重拉预览；无执行按钮 |
| StartApplyModal.vue | 开始迁移确认弹层（宽 600）：类别汇总 + 选中项清单 + 风险行 + 失败说明 + pruneOldSnapshots（仅 pruneNeeded，默认不勾）+ MIG_003/004/001/023·024 分流 |
| TasksPane.vue | 筛选 action/status + 分页（10/20/50/100，默认 20）+ 刷新 + total/generatedAt + 在途提示 + 任务表（任务号 fixed left / 操作列 fixed right：详情、admin+rollbackable 回滚…、后续任务 link、followUpDone Tag）+ 空态（admin 带「去迁移预览」/readonly 只读文案）+ 加载失败 NResult+重试；三确认弹层（admin only） |
| TaskDetailDrawer.vue | 任务详情 Drawer（宽 720）：头部动作/状态 Tag + 刷新；pending/running 文案 + 2s 轮询（store）；概要 NDescriptions；失败信息（failedStage 映射）；逐项结果 8 列表；任务项折叠区；迁移前快照（仅 dir/createdAt/totalBytes/fileCount，W-01）；清理清单（entries 9 列含 sha256 摘要，P2）；输出尾部（pre-wrap，320px 内滚动）；后续操作区（admin only）；复用三确认弹层 |
| TaskRollbackModal.vue | 迁移回滚确认（宽 560）：说明/不可逆/快照缺失；MIG_004/005/006（rollbackTaskId）/026（missingFiles）/001/023 |
| SwitchPane.vue | 说明条 + 刷新；候选服务表（服务/版本/运行三态/安装目录/能否切换+unsupportedReason tooltip/查看切换计划 + admin 派生「回滚到宝塔版…」）；页内预检计划区（结论 Tag/reasons/版本与平台/计划步骤表/操作区 admin only：切换为标准版…+禁用 tooltip、回滚到宝塔版…）；MIG_010/011 预检错误；readonly 不调 `taskList(action=switch_standard)` |
| SwitchApplyModal.vue | 切换确认（宽 620）：计划摘要 + 不做的事 + 失败自动回滚；MIG_004 / MIG_010·011 关闭并重拉预检 / MIG_001 / MIG_023 |
| SwitchRollbackModal.vue | 切换回滚确认（宽 580）：`uninstallStandardPackage` 默认不勾（false 不传）；MIG_013（关闭并重拉）/ MIG_014 / MIG_006 / MIG_004 / MIG_001 / MIG_023 |
| CleanupPane.vue | 说明条 + 刷新；横幅（依赖阻断 findings + 去迁移预览 / 隔离目录不可用 / 默认保留 / scannedAt / MIG_024·025）；可清理清单（admin 勾选列 + custom disabled tooltip + MIG_018 标红）+ 操作区（admin only「清理所选…」+ 已选 n 项 + disabled 条件）；受保护对象折叠区；清理记录（admin 查看/恢复宝塔残留…，readonly 仅查看） |
| CleanupApplyModal.vue | 清理强确认（宽 580）：确认短语输入严格等于 `confirmPhrase`（服务端下发、不预填）；MIG_016/017（聚焦输入框、不暴露正确短语）/018/025/004/001/023 |
| CleanupRestoreModal.vue | 恢复确认（宽 620）：打开前 `migrationTaskDetail` 读 cleanupManifest（null/失败 → MIG_020 + 刷新）；条目勾选默认全选；全选不传 `itemIds`、部分传数组；MIG_020/021（itemId 高亮）/006/004/001/023 |

## 已声明的实现裁定与偏差

- A-F90：6 个确认弹层与后续操作区按触发位置就近挂载；`TaskRollbackModal` / `SwitchRollbackModal` / `CleanupRestoreModal` 在 TasksPane、SwitchPane、CleanupPane 与 TaskDetailDrawer 复用同一组件；任务详情 Drawer 由 index.vue 持有并协调页签切换与「开始迁移/切换/清理成功 → 切到任务台账并打开新任务详情」。
- A-F91：字节大小沿用全站既有 `formatBytes`（B/KiB/MiB/GiB，1024 进制 1 位小数，null→'—'）；PageSpec 写 B/KB/MB/GB，与既有模块口径一致，不另写格式化。
- A-F92：Vite 代理键用 `/migration` + `bypass`（SPA 路由与 API 前缀同名）：非 `/migration/` 开头（直达页面 `/migration`、`/migration?tab=…`）交回 Vite，`/migration/…` 接口请求代理到后端；同时满足既有 devProxy 守卫（api 前缀全覆盖）。
- A-F93：预览/清理勾选列用自定义 `NCheckbox` + `NTooltip`（Naive 内置 selection 列无法给禁用行挂原因 tooltip）；勾选集合为页面局部 `ref<string[]>`。
- A-F94：MIG 码分流在组件/弹层内完成；store 保留各数据加载错误与 `platformUnsupported`（MIG_023 页级），并提供 `noteError(e)` 供弹层登记 MIG_023。
- A-F95：终态跃迁与写后刷新统一经 `store.refreshEpoch`（页面各页签 watch 重拉当前页签数据）；任务列表由 `store.loadTasks(lastTaskQuery)` 自动重拉（保留上次筛选/分页），TasksPane 不再重复监听。
- A-F96：字体子集已重跑 `python scripts/fonts/build-ui-fonts.py`（新文案与并行后端 migration 代码引入的「介/们/擅/赋」等字已入子集；`ui-corpus.txt` / `*.woff2` / `fonts.css` 更新）。若后端文案后续再增字，集成阶段需再跑一次脚本。
- A-F97：`uninstallStandardPackage` / `pruneOldSnapshots` 为 false 时按 api §3.5 缺省口径不传字段（`migrationCleanupRestore` 全选不传 `itemIds`）。
- INFO：`AUDIT_ACTION_TEXT` 随 api-account-auth v2.13（B.2-8）增 13 码 246→259，`enums.test.ts` 计数基线同步（259 + migration_ 前缀 13）。

## 门禁记录（2026-12-25 实跑）

- 类型检查：`pnpm run typecheck`（vue-tsc --noEmit）exit 0。
- 单测：`pnpm test`（vitest run）→ 105 文件 1802 全部通过（migration 新增 4 文件 114 用例：types 40 / api 14 / store 22 / views 38；`enums.test.ts` 增 migration 13 码 1 用例；既有 101 文件测试全部通过含 fonts/devProxy/theme 守卫）。
- 构建：`pnpm run build`（vue-tsc --noEmit + vite build）exit 0（43.13s；产物 `dist/assets/migration-*.js`）。
- F-01：`grep -rLn "script setup" --include="*.vue" src/` → 0 命中。
- F-02：`grep -rnE "(:\s*any|as any)" --include="*.ts" --include="*.vue" src/` → 0 命中（migration 范围；测试内以拼接构造关键词避免自命中）。
- F-03：`grep -rnE "(axios|fetch)\(" --include="*.vue" src/views src/components` → 0 命中。
- F-04：`grep -rnE "from '(antd|element-ui|element-plus|ant-design-vue)'" src/` → migration 范围 0 命中（唯一既有命中在 deploy 测试正则字面量，非本轮改动）。
- F-05：`grep -rnE "(^|\W)(alert|confirm)\(" --include="*.vue" src/` → 0 命中。
- F-07：migration 用户可见文案逐条人工核对：无 emoji/感叹号堆叠/空洞夸赞/系统腔；提示语含结果、原因与下一步。
- 主题守卫：views/migration 无写死 hex/rgba（改用 `--dg-line` / `--dg-text-3` / `--dg-surface-2` / `--dg-warn` / `--dg-stop` 令牌）；字体守卫：等宽一律 `var(--dg-font-mono)`，子集覆盖通过。
- Go 门禁：仓根 `go build ./...` → `pattern ./...: directory prefix . does not contain main module`（仓根无 go.mod，exit 1）；在 Go 模块根执行 `cd backend && go build ./... && go vet ./...` → exit 0（未改后端任何文件）。

## 未完成项与交接 / 给 Gate 2

- 未集成项：后端 migration 模块并行生成中（本会话只读核对：`backend/internal/api/migration/module.go` 已注册 13 条与前端逐字一致的路径；`service/migration/dto.go` 与 `store/migration/models.go` 关键 DTO 字段〔inFlightTaskId / fileCount / followUpTaskId / confirmPhrase / sha256 / uninstallStandardPackage〕与前端类型同形）；前端↔后端真实联调（登录会话 + CSRF + 2s 轮询）未跑。
- 前端构建产物未同步 `backend/web/dist`（按约束不改后端代码根；集成阶段统一 `make web` / 复制 dist）。
- 实机/Linux 冒烟（真实宝塔路径扫描、systemd、apt 切换、隔离目录移动/恢复）留给集成与目标环境验证。
- 字体子集若因并行后端新增文案缺字，集成阶段重跑 `python frontend/scripts/fonts/build-ui-fonts.py`。

---

# 新模块 · help 帮助与文档（2026-12-26，前端编排 F01~F07；PageSpec help admin/readonly v1.0 + api-help.md v1.0 + help-frontend-contract.md v1.0）

## 状态

- [x] F01 模块分析：页面类型 **hybrid**（单路由前缀 `/help` 下 4 视图：帮助首页 `/help`、文档阅读 `/help/docs/:slug(.*)`、帮助搜索 `/help/search?q=`、错误码查询 `/help/error-codes` + 详情 NDrawer `?code=`）；0 新增 HTTP 接口 / 0 POST / 0 CSRF；既有复用 `GET /panel/system/version`（首页可选 `versionGet({ silent: true })`）与 `GET /panel/menu/list`（布局加载，帮助页不直接调用）；本地 5 个数据 Action（8 个生成文件）+ 3 个纯函数 + `copyText`；2 字典 Key（help_doc_category 9 值 / help_doc_lang 2 值）+ `help_site_theme` 字典入 enums（官网不适用声明）；admin / readonly / 自定义角色登录用户同一界面同一数据（无负空间、无写入口）。
- [x] F02 类型定义：`src/types/help.ts`（api-help §3.5 / contract §5 共享 DTO 逐字段 + 可空显式 `| null`；`HELP_SEARCH_MAX_QUERY_LENGTH=128` / `HELP_SEARCH_RESULT_LIMIT=50` / `HELP_ERROR_FAMILY_ORDER` 19 / `HELP_ERROR_COMMON_ORDER` 3 / `HELP_ROUTE_NAME` / `HELP_PATH`；双语字段助手 `helpErrorMessage` / `helpErrorMeaning` / `helpErrorTrigger` / `helpErrorSuggestion` + `findHelpErrorCode` 大小写不敏感）；`src/types/enums.ts` +3 字典（`HELP_DOC_CATEGORY` / `HELP_DOC_LANG` / `HELP_SITE_THEME`，S8 与池同值）。
- [x] F03 纯函数：`src/utils/helpSearch.ts`（`searchHelp` / `filterErrorCodes` / `groupErrorCodes` 与契约逐字一致；`HELP_SEARCH_SCORES` 12 项分值表；分词 / 匹配边界：空白切词多词 AND、中文子串 + 相邻二元组回退、英文/数字词边界、错误码大写全等 1000 / 前缀 800；同记录取最高分不累加；排序分值降序 → error 先于 doc → title/code 字典序；上限 50；`highlightPlainText` 先 `escapeHtml` 再包 `<mark>`；`normalizeHelpQuery` / `termMatchesField` 导出）。
- [x] F04 页面组件：`src/views/help/index.vue`（路由懒加载壳，按 `route.name` 分派 4 视图；数据加载异常页级 `NResult` + 重试）+ `data.ts`（生成数据入口）+ `helpUtils.ts`（视图纯函数：query 解析/校验、`moduleOptions`、`errorCodesQuery`、`latestUpdated`、`categoryTitle`、`docTitleForSlug`、`relatedErrorTarget`、剪贴板 / 选中降级、`prefersReducedMotion`）+ `helpDocEnhance.ts`（正文 DOM 后处理）+ `components/` 8 个（HelpShell / HelpHome / HelpDocView / HelpDocSidebar / HelpDocToc / HelpSearchView / HelpErrorCodesView / ErrorCodeDrawer）。**不新增 Pinia store、不新增 `frontend/src/api/help.ts`、不直接 fetch/axios。**
- [x] F05 状态：`[~]` 跳过（帮助数据静态只读、跨页无需共享状态；页面局部状态 `q` / `activeCategory` / `family` / `module` / `keyword` / `activeHeadingId` / `drawerShow` 等均由 setup 内 `ref/computed` 管理，无 localStorage / Cookie 写入）。
- [x] F06 路由注册：`src/router/index.ts` 在 `/`（MainLayout，`requiresAuth` 继承）children 新增 4 条同懒加载组件路由：`/help`（name `help`）、`/help/docs/:slug(.*)`（`help-doc`）、`/help/search`（`help-search`）、`/help/error-codes`（`help-error-codes`），均 `meta: { title: '帮助' }`、**无 permission / roles**；`MainLayout.vue` `MENU_ICONS.help = HelpCircleOutline`；en-US 目录 `core.ts` 新增 `'帮助': 'Help'` 与帮助页全部英文词条；`package.json` 按 api-help §3.6.4 前置 `help:build`。
- [x] F07 合规检查（frontend-rules §6 + vue-tsc + vitest + build）：见下「门禁记录」。

## 页面 / 组件清单

| 页面 / 组件 | 路由 / 位置 | 说明 |
|-------------|-------------|------|
| `/help`（HelpHome） | `/help` | Hero（标题 / 说明 / 大搜索框 / 空提交聚焦 + 提示 / 信息行含可选当前版本）+ 9 分类卡片（`nav.categories` 按 order，标题取 `nav` 不硬编码；单展开手风琴默认全折叠，0 篇禁用「暂无文档」）+ 展开文档行（标题 / 摘要 / 更新于）+ 错误码查询入口横幅（NAlert info）；不渲染任何错误码列表；空数据 NEmpty |
| `HelpShell.vue` | 文档 / 错误码视图顶部 | 面包屑（`帮助` 链接 → `/help`）+ 紧凑搜索框（空提交聚焦 + 提示；非空 → `/help/search?q=`） |
| `HelpDocView.vue` + `HelpDocSidebar.vue` + `HelpDocToc.vue` | `/help/docs/:slug(.*)` | 三栏（侧栏 240 / 正文 ≤820 / 页内目录 200，≥1280 显示；<1280 折叠「本页目录（n）」；≤960 侧栏 NDrawer 宽 300 +「文档目录」按钮）；文章头 + 分类 NTag + 更新于；相关错误码 chips（精确码 → `?code=`；码族去尾 `_` → `?family=`；否则 `?keyword=`）；`v-html="doc.html"` + `helpDocEnhance`（代码块工具栏 / 复制失败选中 + 提示 / 表格横向滚动 / 站内 `/help/docs/` 链接补基址 + SPA 委托）；目录滚动 + `history.replaceState` + IntersectionObserver 高亮（卸载断开）；上一篇 / 下一篇；未找到态「没有找到这篇帮助文档」；缺语言 NAlert warning + 中文回退；渲染异常 `onErrorCaptured` 错误边界 |
| `HelpSearchView.vue` | `/help/search?q=` | 大搜索框（预填 q、空 q 自动聚焦；200ms 防抖 `router.replace`、Enter / 搜索立即）；结果摘要 + 50 条上限提示；错误码组在前、文档组在后；高亮仅对纯文本 escape + `<mark>`；空查询引导 / 无结果引导（查看错误码大全 / 浏览文档分类 / 清空关键词）；不写存储 |
| `HelpErrorCodesView.vue` + `ErrorCodeDrawer.vue` | `/help/error-codes`（`?code=` 触达 Drawer） | 关键词 NInput（200ms 防抖）+ 码族 NSelect + 模块 NSelect + 清空筛选；摘要行；分组列表（`filterErrorCodes` + `groupErrorCodes`，码族 · 数量 / 模块 · 数量 / 行 code + 当前语言固定文案 +「详情」）；空态 / 目录空态；NDrawer（宽 560 / ≤640px 100%）：code + 当前语言文案 + family/module 标签、固定文案（`中文：{messageZh}` 与 `English：{messageEn}` 同时展示）、含义 / 触发原因 / 处理建议按 `currentLang`、相关接口（空显示「—」）、复制错误码（成功 1.5s「已复制」/ 失败选中 + 提示）、关闭（aria-label「关闭错误码详情」）、未找到错误码空态 |

## 已声明的实现裁定与偏差

- A-F98：生成数据入口（`views/help/data.ts`）用 `import.meta.glob('../../generated/help/*.json', { eager: true, import: 'default' })` + `buildHelpData` 运行时结构校验（8 文件缺一或结构不符抛 `HelpDataLoadError` → `index.vue` 页面级 `NResult` error「帮助内容加载失败」+「重试」`location.reload()`），替代逐行 static import 示例：生成目录不入库（由 `scripts/help/cli.mjs build --target frontend` 产出），glob eager 仍把 JSON 静态打进 `/help` 路由异步块（不进首屏主包；本轮实测产出独立 `assets/help-*.js` 41.31 kB + css 14.82 kB）；生成文件尚未落仓时不阻塞 typecheck / vitest / build（本会话已用临时 8 文件夹具验证 `loadHelpData()` 能加载 glob 结果，验证后删除夹具）。
- A-F99：**官网静态站（guest PageSpec，`site/` 独立 Vue3+Vite+Material 3 工程、新依赖 `lucide-vue-next`）不在本仓 `frontend` 代码根与 go-vue3 栈前端编排范围内**——本轮只落面板内置帮助（admin / readonly 同一界面同一数据，无负空间）；不新建 `site/`（避免引入未安装依赖与 lockfile 变更），记入交接。
- A-F100：帮助首页分类卡片用原生 `<button type="button">` + 令牌卡片样式（`aria-expanded` / `disabled` 直接可挂、键盘可达），不额外包 `NCard`；错误码入口横幅为 `NAlert type="info"` + 文本按钮；首页信息行 `latestUpdated` 由 `nav.categories[].docs[].updated` 最大值派生（无文档显示「—」），`versionGet({ silent: true })` 仅 `onMounted` 一次、失败静默隐藏。
- A-F101：错误码详情 Drawer 头部关闭按钮自绘（`CloseOutline` + `aria-label="关闭错误码详情"`），不用 `NDrawerContent` 的 `closable` 默认按钮（默认 aria-label 不可定制）；Drawer 宽度 560px、≤640px 切 `100%`（`resize` 监听在 `onUnmounted` 移除）。
- A-F102：`helpDocEnhance.ts` 每次增强前先还原上一次包裹（`.help-code-block` / `.help-table-scroll`）再重建，保证语言切换后复制按钮 / 状态文案跟随当前语言、无重复监听；`dispose` 清定时器与事件监听（文档视图 `onUnmounted` 调用）；站内 `/help/docs/` 链接 `href` 补应用基址（`withBase`）供新标签 / 中键打开，普通左键 `preventDefault()` + `router.push(path + hash)`；`parseDocHref` 支持安全入口基址前缀剥离。
- A-F103：搜索 / 筛选 query 同步：`q` / `keyword` 输入 200ms 防抖 + `router.replace`；错误码查询筛选变化**保留 `code`**，关闭 Drawer 只移除 `code`，清空筛选只移除 `family` / `module` / `keyword`；非法 `family` / `module` 读取时忽略（不生效），写入时只传校验后的值（不写入非法 query）；点击条目 `router.push` 带当前有效筛选 + `code`。
- A-F104：字体子集已重跑 `python frontend/scripts/fonts/build-ui-fonts.py`（帮助文案与并行后端 help 文案引入的字已入子集；`ui-corpus.txt` / `*.woff2` / `fonts.css` 已更新，字体守卫通过）。
- A-F105：`frontend/package.json` 按 api-help §3.6.4 D-13 增 `help:build` 并在 `dev` / `build` / `typecheck` 前置 `node ../scripts/help/cli.mjs build --target frontend`；根 `.gitignore` 增 `frontend/src/generated/help/`、`site/node_modules/`、`site/dist/`、`site/src/generated/help/`。**当前 `scripts/help/cli.mjs` 尚未由并行侧落仓**：本轮门禁以直接 `npx vue-tsc --noEmit` / `npx vitest run` / `npx vite build` 实跑记录；`pnpm run typecheck` / `pnpm run build` / `pnpm run dev` 待 `scripts/help` 落仓后由集成阶段复跑（缺脚本时会在前置步骤退出非 0，非前端代码问题）。
- A-F106：help 枚举字典进 `types/enums.ts`（`HELP_DOC_CATEGORY` 9 / `HELP_DOC_LANG` 2 / `HELP_SITE_THEME` 3，S8 与池同值）；分类标题展示一律取 `nav.categories[].title`（视图层无 9 个分类标题中文字面量，测试断言）；en-US 词条全部归入 `core.ts`（i18n README 分组表同步）。
- INFO：契约 C-2 共享测试向量 `scripts/help/__tests__/search-vectors.json` 未落仓——前端 `src/utils/__tests__/helpSearch.test.ts` 以 22 条本地用例覆盖契约全部类别（中文子串 / 二元组、英文词边界 / 不匹配子串、错误码精确 / 前缀、多词 AND、无结果、特殊字符、超长截断 128、大小写、12 项分值表、上限 50、排序、摘要、筛选、分组、高亮）；待共享向量落仓后由集成阶段在两端测试接入同一文件断言。

## 门禁记录（2026-12-26 实跑）

- 类型检查：`npx vue-tsc --noEmit`（cwd=frontend）→ exit 0（`pnpm run typecheck` 当前因 `scripts/help/cli.mjs` 未落仓不可跑，见 A-F105）。
- 单测：`npx vitest run`（cwd=frontend）→ **111 文件 1883 全部通过**（help 新增 4 文件 75 用例：`utils/__tests__/helpSearch.test.ts` 22 / `types/__tests__/help.test.ts` 10 / `views/help/__tests__/help.test.ts` 38 / `i18n/__tests__/help.test.ts` 5；既有 107 文件全部通过含 fonts / themeControlRoom / sitePaths / devProxy / menuIcons / i18n 守卫）。
- 构建：`npx vite build`（cwd=frontend）→ exit 0（35.04s；产出独立 `dist/assets/help-QO0-IRAr.js` 41.31 kB + `help-D3e-DCvu.css` 14.82 kB，未进入首屏主包）。
- F-01：`grep -rLn "script setup" --include="*.vue" src/` → 0 命中。
- F-02：`grep -rnE "(:\s*any|as any)" --include="*.ts" --include="*.vue" src/` → 0 命中（全仓）。
- F-03：`grep -rnE "(axios|fetch)\(" --include="*.vue" src/views src/components` → 0 命中。
- F-04：`grep -rnE "from '(antd|element-ui|element-plus|ant-design-vue)'" src/` → 1 命中为既有 `src/views/deploy/__tests__/deploy.test.ts:936` 的禁用断言正则字面量（非本轮改动；help 范围 0）。
- F-05：`grep -rnE "(^|\W)(alert|confirm)\(" --include="*.vue" src/` → 0 命中。
- F-07：help 视图 / 类型 / 词条逐条人工核对——无 emoji、无感叹号堆叠、无空洞夸赞、无系统腔；文案均说清结果 / 原因 / 下一步（grep `！`/emoji 在 help 视图与新增 en-US 词条中 0 命中；`!` 命中均为 JS `!==` / `!tocExpanded` 代码）。
- 主题守卫：`themeControlRoom.test.ts` 通过——views/help 无写死 hex/rgba，全部 `var(--dg-*)` 为已定义令牌；字体守卫 `fonts.test.ts` 通过（子集已重跑）。
- Go 门禁：仓根 `go build ./... && go vet ./...` → exit 0（未改后端任何文件）。

## 未完成项与交接 / 给 Gate 2

- **未落仓依赖（并行侧）**：`scripts/help/cli.mjs`、`docs/help/**` 与 `frontend/src/generated/help/*.json` 尚未产出（本会话结束时检查不存在）→ `frontend/package.json` 的 `help:build` 前置步骤与 `pnpm run typecheck/build/dev` 待落仓后复跑；帮助页在生成数据缺失时按设计显示页面级错误态「帮助内容加载失败」+ 重试。
- **官网静态站 `site/`**（guest PageSpec：首页 / 文档站 / 错误码大全 / 下载与版本 / 404 / 主题三态 / 中英双语 + `lucide-vue-next` 依赖）不在本仓 `frontend` 代码根，未实现（见 A-F99）；`help-frontend-contract.md` §4/§6/§7 的官网份额待独立排期或由集成阶段安排。
- **后端菜单 XM-1**：前端已挂路由 + `MENU_ICONS.help` + `'帮助': 'Help'`；并行后端已出现 `backend/cmd/dougong/help_menu.go` 与 `backend/cmd/helpgen`（未改动）；菜单节点下发（key=help / path=/help / icon=help / order=920 / 无 Permission）需集成阶段实跑 `GET /panel/menu/list` 核对。
- **共享搜索向量 C-2**：`scripts/help/__tests__/search-vectors.json` 未落仓（见 INFO）；落仓后接入两端测试同一文件。
- **前后端 / 浏览器真实联调未跑**：登录会话 + 路由守卫 + `versionGet({ silent: true })` + 4 路由真实点击 / 语言切换 / 代码块复制 / IntersectionObserver / 响应式断点（1279/960）需真实浏览器验证。
- **构建产物未同步 `backend/web/dist`**（按约束不改后端代码根；集成阶段统一 `make web` / 复制 dist，并重新执行 `node ../scripts/help/cli.mjs build --target frontend`）。
- 字体子集：若并行后端后续新增中文文案导致字体守卫缺字，集成阶段重跑 `python frontend/scripts/fonts/build-ui-fonts.py`。

## 模块：help 集成修复轮（2026-12-26，自动修复记录）

- 触发：Gate 2 第 1 轮 FAIL/WARN（C-01 前置脚本缺失、C-02 脚本/测试缺失、C-04 官网静态站缺失、C-05 Makefile/CI 缺失、W-01 backend/web/dist 未同步、W-02 help.test.ts 未校验脚本存在、I-03 filterErrorCodes 双语口径）；按用户 2026-12-26 睡前临时规则（Gate 1/2 的 WARN 与 FAIL 一律自动修复并记录，不向用户确认）执行。
- [x] C-01/C-02：落仓 `scripts/help/cli.mjs` 与 `scripts/help/lib/*`（Node ESM 仅标准库、零第三方依赖；`build --target frontend|site` / `verify`；退出码 0/1/2；frontmatter 解析/校验；受控 Markdown→安全 HTML（XSS 用例转义/拒绝）；双语配对/分类/覆盖/链接/relatedErrorCodes/合规/错误码目录/meta/i18n 校验；搜索索引；versions.json 固定 6 资产与 CHANGELOG/en 摘要一一校验；download-guide 校验含 `upgradeCommand === installCommand` 与 64 位 hex 禁止；确定性输出 + 原子写）+ `scripts/help/__tests__/`（43 个 `node --test` 用例，覆盖 10 项必测；`search-vectors.json` 11 组共享向量；`index.js` 兜底 Node 目录参数发现）；实跑 `node scripts/help/cli.mjs build --target frontend` 产出 `frontend/src/generated/help/` 8 个文件。
- [x] C-04：落仓独立官网静态站 `site/`（Vue3 + Vite + TS + pnpm 工程，`site/pnpm-lock.yaml` 入库，`lucide-vue-next` 真实具名导入；`site/vite.config.ts` 支持 `SITE_BASE` 与 `404.html`；10 条中英路由 + `/en/` 镜像 + 404；主题三态无闪烁 + localStorage `dougong-site-theme` + `[data-theme]` 令牌 + 深色 logo 转浅色；中英 UI 字典键集/占位符一致；首页不含错误码列表；文档站分类导航/搜索/文档页/错误码大全（`#CODE` 直达、筛选保留 hash、无效 hash 提示不自动清 hash、点击不改 hash、复制链接生成 `#code`）/CLI 配置参考/FAQ/安全与权限/更新日志/迁移指南；下载版本页 `versions.json` 6 资产与校验说明；响应式 860/520、无障碍、`prefers-reduced-motion`）；`site/dist` 不入库。
- [x] C-05：根 `Makefile` 新增 `help-data` / `help-check` / `web-site`（既有 `web`/`build-linux`/`build-dev`/`test`/`dev` 不变）；`.github/workflows/ci.yml` frontend job 追加 `node --test scripts/help/__tests__/` 步骤（working-directory 仓根），新增 `site` job（`pnpm install --frozen-lockfile` + `pnpm run build` + `pnpm exec vitest run` 必跑）。
- [x] W-01：`pnpm run build` 后同步 `frontend/dist` → `backend/web/dist`（268 资产含 `help-*.js/css` + `.gitkeep`，文件清单与首页一致）。
- [x] W-02：`frontend/src/views/help/__tests__/help.test.ts` 新增 `scripts/help/cli.mjs` 存在 + `node --check` 可解析 + package.json 前置脚本路径一致的断言；`frontend/src/utils/__tests__/helpSearch.test.ts` 接入共享 `scripts/help/__tests__/search-vectors.json`（11 组向量）。
- [x] I-03：`api-help.md` §3.5 与 `help-frontend-contract.md` §3.5 明确 `filterErrorCodes` 文本字段双语同查（`message/meaning/trigger/suggestion` 同时匹配中英字段，不区分当前界面语言），与实现/测试一致，并追加变更记录行。
- 自验：`cd frontend && pnpm run typecheck && pnpm run build` exit 0（产出独立 `assets/help-*.js` 异步块）；`pnpm exec vitest run` 111 文件 1896 用例通过；`site` `pnpm run build` exit 0 + `pnpm exec vitest run` 4 文件 32 用例通过；`make help-check`、`make web-site` exit 0；`go build ./... && go vet ./...` exit 0；`node --test scripts/help/__tests__/` 43 用例通过。
- 复查轮 W-02 内容质量修复：`docs/help/en/changelog/v*.md` 45 篇英文摘要改为按 `CHANGELOG.md` 对应正式小节逐 tag 提炼的真实要点（如 v0.1.0 首个单二进制十一模块版本、v0.1.4 conffile 无人值守与 404 刷新、v0.8.1 备份还原/通知渠道/监控历史/在线更新/自定义角色等），替换原通用模板句；`node scripts/help/cli.mjs verify` ok（28 docs / 345 error codes / 45 releases）；site 重建并 vitest 32 通过。
- 真实浏览器走查（复查轮 W-01）：使用 e2e 工程内 Playwright 1.65.1 + 本机 Chromium 1255 headless 对 `site/dist`（首页/文档站/搜索/错误码 #CODE 直达与保留 hash/无效 hash 提示/点击不改 hash/复制链接/下载页 5→45 版本与 6 产物/英文镜像与语言切换保持等价路由/更新日志 45 条/主题三态 localStorage 单键与 matchMedia/860·520 响应式与抽屉/404）与面板 `frontend/dist` `/help`（API 拦截桩：首页 9 分类与信息行、搜索、文档渲染与站内 SPA 链接、错误码 Drawer 双语、关闭 Drawer 只移除 code、480 响应式）执行 43 项断言全部通过，0 外链资源请求、0 页面/控制台错误；截图保存在本机临时目录（未入库）；真实人工视觉复查与用户确认待办。
- 仍待验证：人工视觉复查/用户确认与 Gate 2 复查。

# server-security 前端生成任务清单（F01~F07）

> PageSpec：02-detailed/interaction/{admin,readonly}/server-security/server-security.md（admin v1.0 + readonly v1.0）
> 类型对齐：02-detailed/api/server-security-api.md v1.0 + server-security-frontend-contract.md v1.0（唯一事实源）
> 复用既有结构追加（http 拦截器 / enums 字典源 / 守卫 / 菜单下发不另起炉灶）。

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | 本文件 | 页面类型 hybrid：单路由 `/security` + 7 页签（ssh / fail2ban / users / sudo / check / updates / tasks，缺省 ssh、非法值回落 ssh）+ 用户详情 Drawer + 任务详情 Drawer + 通用强确认弹层 DangerConfirmModal + 5 个表单弹窗；41 Action = 读 15 GET（admin+readonly `security.view`）+ 写 26 POST（admin `security.manage` + CSRF）；无独立表单/详情路由 |
| F02 类型定义 | [x] | src/types/security.ts + src/types/enums.ts 追加 7 字典 | DTO 与 server-security-frontend-contract §4 逐字段对齐（可空显式 `| null`）；`SECURITY_ERROR_TEXT` SEC_001~044 + `securityErrorView` 错误载荷收窄（risks/fields/reason/detail/target/invalid/items/ip/taskId/fingerprint/scope/action/user/group/command）+ `isGloballyHandledCode` / `isSecurityTaskInFlight` / `isSecurityTaskTerminal`；7 字典（ssh_permit_root_login / ssh_key_type / security_check_status / security_check_fix_result / security_task_action / security_task_status / security_task_package_result）取值与池同值、Tag 颜色按 D4 方案 |
| F03 api 层 | [x] | src/api/security.ts | 41 函数与 41 接口一一对应（S7：15 GET + 26 POST，paths 三段式 `/security/{resource}/{action}`）；全程 `request`（http.ts 注入 CSRF，无直接 fetch）；`securityTaskDetail(taskId, { silent })` 供 2s 轮询静默 |
| F04 页面组件 | [x] | src/views/security/**（index.vue + 7 页签 + 13 局部组件 + securityMeta.ts + useSecurityAction.ts） | 见下方页面清单 |
| F05 状态 | [x] | src/stores/security.ts + src/composables/useSecurityTaskPolling.ts | securityStore：各页签读数据 + loading/error、`inFlightTaskId` 单一来源、终态事件 `lastTerminal`/`terminalEpoch`、`pollFailed`、`dispose()`；轮询器 2000ms / 终态即停 / SEC_042 停止 / 连续 3 次失败暂停并可 `retryPoll()`；页头横幅、任务详情 Drawer、安装进度区共用同一句柄 |
| F06 路由 | [x] | src/router/index.ts 追加 /security + vite.config.ts proxy /security + i18n | 懒加载 `views/security/index.vue`；`meta: { title: '服务器安全', permission: 'security.view' }`；vite proxy `/security` bypass 保留 SPA 路由 `/security`；en-US/security.ts 分组注册 + core.ts 菜单标题「服务器安全」→ Server Security；MainLayout 已有 `shield` 映射零新增；字体子集重建（新增 十/巡/松） |
| F07 合规检查 | [x] | — | frontend-rules §6 F-01~F-07 扫描 0 命中（F-02/F-04 仅测试断言自身源码命中）；`vue-tsc --noEmit` exit 0 + `vite build` exit 0；vitest 全量通过（见门禁记录） |

## 页面清单

| 页签 / 区块 | 组件 | admin 能力（两步强确认） | readonly 负空间 |
|-------------|------|--------------------------|-----------------|
| 页面容器（/security） | index.vue + components/TaskDetailDrawer.vue | 页头说明 + 在途任务横幅（查看任务）+ ?tab= 直达 + 终态 toast | 同视图，无写入口 |
| SSH 防护 | tabs/SshTab.vue + SshConfigViewer.vue + SshKeyPanel.vue | 12 项受管键编辑（diff 提交）、保存修改、添加/删除公钥、修正权限（单个/全部） | 不渲染编辑表单/保存、添加/删除/修正按钮与公钥操作列 |
| 登录防护 | tabs/Fail2banTab.vue + JailForm.vue + BanTable.vue + Fail2banLogs.vue | 安装 fail2ban（异步任务进度轮询 + 失败重装）、启停/重启/自启、sshd jail 参数保存、解封 | 不渲染安装按钮/安装进度区/5 个服务操作按钮/解封列；jail 参数只读展示 |
| 系统用户 | tabs/UsersTab.vue + UserDetailDrawer.vue + UserCreateModal.vue + UserResetPasswordModal.vue | 新建用户、删除用户（removeHome + confirmRemoveHome）、锁定/解锁、重置密码（密码仅弹窗本地变量，成功/关闭/卸载清空） | 无新建按钮、操作列仅「详情」、详情 Drawer 无底部操作区 |
| 用户组与 sudo | tabs/SudoTab.vue + GroupPanel.vue + SudoGrantForm.vue | 新建/删除用户组、添加/移除成员（主组成员不可移除）、新建/编辑/删除 sudo 授权（仅面板管理文件） | 无新建/编辑/删除/成员按钮，操作列「—」；外部文件只读标记 |
| 安全巡检 | tabs/CheckTab.vue + CheckItemTable.vue | 仅 fixable 项可选、一键修复所选（可带 acknowledgeNoKeys）+ 修复结果弹层（四态 + rolledBack）+ 复扫 scan 替换 | 无选择列、无一键修复按钮、无结果弹层；可重新扫描 |
| 安全更新 | tabs/UpdatesTab.vue | 刷新软件源索引、安装所选（k）/安装全部（两步强确认 → 任务 → 切任务页签并打开详情轮询）；SEC_036/037/038/039/040/041 分流 | 无选择列、无刷新索引/安装按钮 |
| 任务记录 | tabs/TasksTab.vue + TaskDetailDrawer.vue | 两角色同视图：筛选/分页/刷新、详情 Drawer（逐包结果/输出尾部/失败原因/重启提示）、2s 轮询、在途横幅 | 无写控件 |

通用组件：`components/DangerConfirmModal.vue`（risks[].message 逐条展示 + needNoKeysAck / needRemoveHomeConfirm 必选勾选，未勾选禁用确认，取消不发请求）。
辅助模块：`securityMeta.ts`（SSH 12 键标签/默认回显/解析/diff/校验、IP/CIDR 校验、jail 校验与 diff、用户名/组名/主体/sudo 命令/公钥/密码校验、状态 Tag 映射、字典下拉选项、reason 文案映射）；`useSecurityAction.ts`（runWrite 两步强确认 + §7 错误处理表统一入口）。

## 已声明的实现决策（不虚构接口/字段）

1. **错误处理统一入口**：`useSecurityAction.handleError` 实现 §7 表——SEC_004 走弹层；SEC_001 data.fields 行内映射；SEC_007/008/009 持久 dialog.error + 刷新；SEC_010 持久不可关闭/不可遮罩关闭提示人工介入 + 刷新；SEC_035 不可修复列表 + 复扫；SEC_040 invalid 列表 + 刷新；SEC_041 在途任务跳转；SEC_042 关闭 Drawer + 重拉；AUTH 系列/RATE_LIMITED/传输层由 http.ts 全局处理不重复 toast。
2. **SSH 生效值回显**：`normalizeSshManagedItems` 按 12 键固定顺序补齐缺失键（默认值取 api §3.4 SECURITY_SSH_DEFAULTS），`parseSshForm` 解析编辑表单初值（枚举外值回退 `no`），`diffSshChanges` 仅提交改动键；保存成功后以 `securitySshStatus()` 重拉并重置表单基准。
3. **更新页签安装成功后导航**：`securityUpdateInstall` 成功 → 清空选择 → `store.startPoll(taskId)` + `loadInFlight()` → 切「任务记录」页签并打开该任务详情（index.vue 统一持有 TaskDetailDrawer）。
4. **任务详情轮询期间 SEC_042**：store 以 `taskNotFound` 信号通知 TaskDetailDrawer toast「安全任务不存在」并关闭 Drawer（列表已重拉）。
5. **readonly 负空间**：写入口一律 `authStore.can('security.manage')` + DTO 布尔/状态门控（installed/isRegular/isSystem/managed/fixable 等）；后端 RequirePerm(security.manage) 返回 AUTH_008 由 http.ts 全局提示一次。
6. **密码与公钥脱敏**：重置密码弹窗仅本地 ref（`type="password"` + show-password-on="click"），成功/关闭/afterLeave/onUnmounted 清空，不写任何存储/URL/console；公钥添加成功关闭弹窗并清空输入；列表仅展示类型/指纹/注释/行号。
7. **字典冲突处理**：en-US/security.ts 收录 470+ 安全模块词条；与既有分组重复的公共词条（刷新/保存/取消/删除等）不重复登记；少量语境差异用 t(中文, undefined, ctx) 语境词条（`用户 [field]` / `用户组 [field]` / `正常 [user-status]`）。

## 门禁记录

- `pnpm exec vue-tsc --noEmit`：✅ exit 0
- `pnpm exec vite build`：✅ exit 0（security 异步块 141.56 kB / gzip 40.74 kB）
- `pnpm exec vitest run --no-file-parallelism`：✅ 116 文件 / 1981 用例全过（新增安全 5 文件 85 用例：types 14 + api 6 + securityMeta 22 + 结构 39 + 轮询 4）
  - 说明：默认并行 `pnpm exec vitest run` 下既有 `src/stores/__tests__/migration.test.ts` 2 个用例因 5s 超时抖动偶发失败（串行与单文件运行均全过，非本模块改动触发）
- 仓根构建门禁 `go build ./... && go vet ./...`：✅ exit 0
- frontend-rules §6 扫描：F-01/F-03/F-05/F-07 0 命中；F-02/F-04 仅测试断言文本自身命中（生产代码 0）；security views 无 hex/rgba 硬编码、无 v-html 代码；fonts 守卫通过（重建子集新增 十/巡/松）

## 未集成项（交集成阶段）

1. 后端 server-security 已并行落码（INDEX backend complete）：只读核对 `backend/internal/api/serversecurity/module.go` 41 路由（15 GET + 26 POST 路径逐条一致）与 `backend/internal/service/serversecurity/dto.go` json 字段同形；前后端真实联调未跑（AUTH/CSRF/SEC_004 两步确认实机链路待目标 Linux+systemd 环境）。
2. 未同步 `backend/web/dist`（不改后端代码根，由集成阶段统一构建前端产物）。
3. 既有 `migration.test.ts` 并行超时抖动为既有问题（非本模块文件），留待集成/测试基础设施轮处理。

# panel-core v1.16 登录后新版本提醒前端增量（F01~F07）

> PageSpec：02-detailed/interaction/{admin,readonly}/panel-core/panel-core.md（admin v1.16 + readonly v1.14）
> 类型对齐：02-detailed/api/api-panel-core.md v3.12 + panel-core-frontend-contract.md v1.1（§11 增量）
> 输入：00-architecture/d0-clarification-online-update-popup-2027-01-02.md；枚举池 01-solution/04-business-enum.md（零新增枚举）

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | 本文件 | 不新增路由 / 页签：config 页面（settings / about）+ MainLayout 根级全局弹窗 NewVersionDialog；仅管理员登录成功自动检查一次（失败静默、零持久化）；Card 8 开关确认文案更新 + 跳转后自动下载一次性消费 |
| F02 类型定义 | [x] | src/types/panel.ts | UpdateCheckResultData additive `releaseNotes?: string \| null` / `releaseNotesTruncated?: boolean` / `releaseUrl?: string \| null`；纯函数 `releaseLinkAvailable`（仅 https:// 绝对 URL）、`updateAutoDownloadAllowed`（开关未开 / 进行中任务 / 已就绪暂存不重复发起） |
| F03 api 层 | [x] | src/api/panel.ts + src/api/http.ts | 零新增 API 函数（仍 23 Action ↔ v3.12 接口）：`updateCheckRun(options: { silent?: boolean } = {})` 透传 `silent`；http.ts 修复 silent 语义——业务错误一律静默（AUTH_001/002 仍沿用全局跳登录、不弹过期提示） |
| F04 页面组件 | [x] | src/components/NewVersionDialog.vue + src/layouts/MainLayout.vue + src/views/panel-core/settings/components/UpdateCheckCard.vue + i18n core.ts | 见下方页面清单 |
| F05 状态 | [x] | src/stores/panel.ts + src/stores/auth.ts | panelStore：loginUpdatePending / loginUpdateNotice / pendingUpdateAutoDownload + markLoginUpdatePending / runLoginUpdateCheck / dismissLoginUpdateNotice / requestUpdateAutoDownload / consumeUpdateAutoDownload / resetLoginUpdatePrompt（全瞬态、零持久化）；authStore.applySession 置标记、reset 清空、probeCurrent 不置标记 |
| F06 路由 | [x] | —（零新增） | 「开始更新」复用 `/settings?tab=update` 既有标签（tabFromQuery 已支持）；不新增路由 / 守卫 |
| F07 合规检查 | [x] | — | frontend-rules §6 F-01~F-07 扫描通过；`vue-tsc --noEmit` exit 0；`vite build` exit 0；`vitest run` 123 文件 2075 用例全过；仓根 `go build ./... && go vet ./...` exit 0 |

## 页面清单

| 页面 / 组件 | 路由 / 挂载 | 文件 | 说明 |
|-------------|-------------|------|------|
| 登录后新版本提醒弹窗 | MainLayout 根级单实例 | src/components/NewVersionDialog.vue | 标题「发现新版本」+ 版本号；当前 → 新版本；可滚动发布说明（pre-wrap 纯文本，禁 v-html；截断 / 空态兜底）；https 外链「在 GitHub 查看」（新窗 rel=noopener noreferrer，不关闭）；「开始更新」仅 canDownload=true（关闭 → 置自动下载标记 → 跳 /settings?tab=update）；canDownload=false 禁用 + 提示 + 「前往设置页」仅跳转；「稍后」/ ESC / 遮罩仅关闭本次；aria-labelledby + 焦点陷阱 / 自动聚焦 |
| 设置页 Card 8 更新 | /settings?tab=update | src/views/panel-core/settings/components/UpdateCheckCard.vue | 更新检查开关开启确认文案改「开启后管理员登录时会自动检查一次，也可手动检查」；挂载取得 updateStatus 后消费 pendingUpdateAutoDownload 一次 → updateAutoDownloadAllowed → 自动调用 updateDownload 一次（复用 2s 轮询与 PANEL_016/017 处置） |
| 框架布局 | /（MainLayout） | src/layouts/MainLayout.vue | onMounted 与 loadMenu / loadMenuPrefs 并行调 runLoginUpdateCheck（仅管理员、无标记不发请求）；模板挂 `<new-version-dialog />` |
| settings / about 其余页面 | /settings、/about | 既有（v1.15 已落码） | 本增量零改动；只读负空间不放开（弹窗仅管理员；updateCheckRun / updateDownload 仍 admin 专属） |

## 已声明的实现决策（不虚构接口/字段）

1. **http.ts silent 语义补齐**：既有 `RequestOptions.silent` 注释声明「任何错误不触发全局提示」，实现仅在 AUTH_001/002 分支检查；本轮改为 `handleGlobalError(err, silentAuth, silent)`——silent=true 时业务错误（PANEL_004/005、网络、INTERNAL、RATE_LIMITED 等）一律静默；AUTH_001/002 仍执行全局跳登录（不弹过期提示），与前端契约 v1.1 §11.10 一致。影响既有 silent 调用方（versionGet / updateStatus / securityTaskDetail）仅为业务错误不再误弹提示。
2. **自动下载判定抽为纯函数**：`updateAutoDownloadAllowed(status, configOnlineEnabled)` 落在 types/panel.ts 便于表驱动测试；组件按序消费标记后调用一次 onDownload。
3. **弹窗无障碍**：依赖 Naive UI NModal（preset=card 自带 role="dialog" aria-modal="true" + FocusTrap 焦点移入/循环/还原），`aria-labelledby="new-version-dialog-title"` 经 attrs 透传到 dialog 元素；发布说明区 role="region" tabindex="0" 可键盘滚动。
4. **i18n 归属**：NewVersionDialog（components）与 UpdateCheckCard（views/panel-core/settings）新增词条归 core.ts（i18n README 分组表）；旧开关确认文案词条替换为新文案。

## 门禁记录

- `./node_modules/.bin/vue-tsc --noEmit`（cwd=frontend/）：✅ exit 0
- `./node_modules/.bin/vite build`（cwd=frontend/）：✅ exit 0（dist 为 gitignore 目录，未提交）
- `./node_modules/.bin/vitest run`（cwd=frontend/）：✅ 123 文件 / 2075 用例全过（新增 3 文件 45 用例：stores/__tests__/panelLoginUpdate.test.ts 15 + __tests__/panelLoginUpdateApi.test.ts 10 + views/panel-core/__tests__/loginUpdatePrompt.test.ts 20；同步修订 onlineUpdate.test.ts / menuVisibilityCard.test.ts / 3 个 panel store 测试的 mock 与断言）
- 仓根构建门禁 `go build ./... && go vet ./...`（cwd=D:\Project\dougong-panel）：✅ exit 0
- frontend-rules §6 扫描：F-01/F-03/F-05 0 命中；F-02/F-04 仅测试断言文本自身命中（生产代码 0）；F-07 人工核对无 emoji / 感叹号堆叠（新弹窗与卡片无 message 调用，文案走 t() 人话）；新弹窗无硬编码 hex、无 v-html / innerHTML

## 未集成项（交集成阶段）

1. 后端 panel-core v3.12 由并行代理落码（只读核对 backend/internal/service/panel/dto.go 三字段 json tag `releaseNotes` / `releaseNotesTruncated` / `releaseUrl` 与前端类型同形；update-check 响应 additive 三字段恒下发）；真实登录 → 自动检查 → 弹窗 → 「开始更新」→ 设置页自动下载全链路联调未跑。
2. 未同步 `backend/web/dist`（不改后端代码根；`frontend/dist` 已按当前源码重建但仅本地产物，集成阶段统一构建同步）。
3. ~~三主题（木构 / 靛蓝 / 明亮）× 暗 / 亮、键盘 / 屏幕阅读器、移动端窄屏实测与 e2e（登录后弹窗 / 自动下载）留待集成与 Gate 2。~~ 2027-01-02 主会话已补验：全量 Playwright e2e 29 passed (43.7s)；三主题 × 暗/亮弹窗令牌/背景核对、焦点陷阱 + ESC 关闭、390px 窄屏无溢出均通过（截图 E:/Temp/dg-popup-shots，临时脚本已删，记录见 gate2-2027-01-02-panel-core.md §10）；屏幕阅读器实机朗读与 Linux 实机未测。

# help v1.1 官网发布上线增量（2027-01-02，前端复核与归档；面板侧零变更）

> PageSpec：`02-detailed/interaction/{admin,readonly}/help/help.md` v1.1（明确「面板内置帮助（S-98）无新增页面 / 路由 / Action / 字段 / 交互变化」）；`guest/help/help.md` v1.1（官网静态站，不在 `frontend` 代码根）。
> 契约：`02-detailed/api/api-help.md` v1.1（§3.7 部署契约）+ `help-frontend-contract.md` v1.1（§4.9 部署与上线契约仅官网；§3 面板内置帮助契约不变）。
> 枚举池：`01-solution/04-business-enum.md`（零新增枚举；help_doc_category 9 / help_doc_lang 2 / help_site_theme 3 不变）。

## 结论

v1.1 为官网发布上线增量：admin / readonly PageSpec v1.1 与 help-frontend-contract v1.1 §4.9 明确部署/上线约定只涉及官网静态站与仓库资产（「不改 `frontend/`、`backend/` 构建与运行」「不新增页面/路由/组件/生成数据字段」）。本增量 `frontend/` 源码零改动，本轮为对照 v1.1 契约的复核 + 全量门禁复跑 + 归档；`frontend` 代码根 F01~F07 交付沿用上方「新模块 · help」与「help 集成修复轮」（2026-12-26）。

## 状态

| 任务 | 状态 | 产物 | 备注 |
|------|------|------|------|
| F01 模块分析 | [x] | — | hybrid 4 视图（`/help`、`/help/docs/:slug(.*)`、`/help/search`、`/help/error-codes` + 详情 NDrawer `?code=`）不变；0 新增 HTTP 接口 / 0 POST / 0 CSRF；v1.1 不新增面板路由 / 页面 / 字段 |
| F02 类型定义 | [x] | `src/types/help.ts`（未改） | 共享 DTO / 常量 / 双语助手不变；`HELP_ERROR_FAMILY_ORDER` 20 项（含 `SEC`）与当前生成 `errors.json`（389 码 / 20 族）一致；测试断言 20 项 |
| F03 api 层 / 纯函数 | [x] | `src/utils/helpSearch.ts`（未改） | 无 `frontend/src/api/help.ts`、无 HTTP 调用；`searchHelp` / `filterErrorCodes` / `groupErrorCodes` / `highlightPlainText` 不变 |
| F04 页面组件 | [x] | `src/views/help/**`（未改） | `index.vue` + `data.ts` + `helpUtils.ts` + `helpDocEnhance.ts` + 8 局部组件，全部沿用 |
| F05 状态 | [~] | — | 跳过（静态只读数据，无 Pinia store；页面局部状态不变） |
| F06 路由注册 | [x] | `src/router/index.ts` / `src/layouts/MainLayout.vue` / `src/i18n/locales/en-US/core.ts`（未改） | 4 条路由、`MENU_ICONS.help = HelpCircleOutline`、`'帮助': 'Help'` 与帮助词条不变 |
| F07 合规检查 | [x] | — | frontend-rules §6 F-01~F-07 help 范围 0 CRITICAL 命中；全量门禁见下 |

## 页面清单（未变）

| 页面 / 组件 | 路由 | 文件 |
|-------------|------|------|
| 帮助首页 HelpHome | `/help` | `src/views/help/components/HelpHome.vue` |
| 文档阅读 HelpDocView + HelpDocSidebar + HelpDocToc + HelpShell | `/help/docs/:slug(.*)` | `src/views/help/components/HelpDocView.vue` 等 |
| 帮助搜索 HelpSearchView | `/help/search?q=` | `src/views/help/components/HelpSearchView.vue` |
| 错误码查询 HelpErrorCodesView + ErrorCodeDrawer | `/help/error-codes`（`?code=`） | `src/views/help/components/HelpErrorCodesView.vue`、`ErrorCodeDrawer.vue` |

## 门禁记录（2027-01-02 实跑）

- 类型检查：`pnpm run typecheck`（cwd=frontend）→ `help: build frontend ok (29 docs, 389 error codes)` + `vue-tsc --noEmit` exit 0
- 单测（help 4 文件）：`./node_modules/.bin/vitest run src/views/help/__tests__/help.test.ts src/utils/__tests__/helpSearch.test.ts src/types/__tests__/help.test.ts src/i18n/__tests__/help.test.ts`（cwd=frontend）→ 4 文件 88 用例全过（views/help 39 / helpSearch 34 / types 10 / i18n 5）
- 单测（全量）：`./node_modules/.bin/vitest run`（cwd=frontend）→ 123 文件 2075 用例全过
- 构建：`pnpm run build`（cwd=frontend）→ exit 0（41.20s；独立异步块 `dist/assets/help-B6rRJ74H.js` 942.94 kB / gzip 151.57 kB + `help-D3e-DCvu.css` 14.82 kB，未进入首屏主包 `index-Bkz5vWPV.js` 746.75 kB）
- 契约数据校验：`node scripts/help/cli.mjs verify`（cwd=仓根）→ `help: verify ok (29 docs, 389 error codes, 47 releases)` exit 0
- 仓根构建门禁：`go build ./... && go vet ./...`（cwd=仓根）→ exit 0（未改后端）
- frontend-rules §6 扫描（help 范围 `src/views/help`、`src/types/help.ts`、`src/utils/helpSearch.ts`）：F-01 `grep -rLn "script setup" --include="*.vue" src/views/help` 0 命中；F-02 `grep -rnE "(:\s*any|as any)"` 0 命中；F-03 `grep -rnE "(axios|fetch)\(" --include="*.vue" src/views/help` 0 命中；F-04 `grep -rnE "from '(antd|element|element-plus|ant-design-vue)'"` 0 命中；F-05 `grep -rnE "(^|\W)(alert|confirm)\("` 0 命中；F-07 人工复核 help 文案无 emoji / 感叹号堆叠 / 空洞夸赞（`！|🎉|✨|太棒|恭喜` 0 命中）；4 处 `setTimeout` 均有 `clearTimeout`（watch / onUnmounted / dispose）配对清理

## 集成阶段补齐记录（原未集成项）

1. **v1.1 官网静态站与部署资产已由集成阶段补齐**（2027-01-02）：`.github/workflows/deploy-site.yml`（deploy-site 流水线，PyYAML 结构/9 项 paths 校验通过）、`site/public/_headers`（经 `cd site && pnpm run build` 产出 `site/dist/_headers`）、`site/README.md`（六章节部署文档）、`README.md` 官网入口 `https://dougong.tonyxyz.com`、`docs/help/{zh,en}/modules/help.md` 与 `{zh,en}/faq/common.md` 官网地址同步（`updated: 2027-01-02`，`node scripts/help/cli.mjs verify` 通过）、`scripts/help/lib/constants.mjs` 官方站点主机白名单 `HELP_SITE_OFFICIAL_HOSTS`（`dougong.tonyxyz.com` / `dougong.pages.dev`）及放行/拒绝用例（`node --test scripts/help/__tests__/` 49/49）；`site/` 已重建 47 releases 与 `site/dist`（含 `_headers`、`404.html` 与 `index.html` 一致），site vitest 32/32 通过；上线核验 V-01~V-12 仍按契约由主会话门控后执行。
2. **契约文档内部不一致已同步**：`api-help.md` v1.1 §3.4「HELP_ERROR_FAMILY_ORDER」补 `SEC`（20 族）、`HELP_PUBLISHED_MODULES` 补 `server-security`（18 模块）、§3.6.1 码族→模块映射补 `SEC→server-security`，全文模块计数同步为 18（代码/生成数据未改）。
3. 生成数据已按当前源重建为 29 docs / 389 codes（含 server-security 文档与 `SEC` 族）；`frontend` 已重建并同步 `backend/web/dist`（`diff -rq frontend/dist backend/web/dist --exclude=.gitkeep` 0 差异）。
4. 本轮未跑浏览器 e2e / 人工视觉复查（无面板改动）；真实登录 → `/help` 跳转、语言切换与复制等集成链路待集成阶段。
5. 未安装任何新依赖、未执行包管理器安装命令（无 lockfile 变更；`site` 仅执行 `pnpm install --frozen-lockfile` 且锁文件无变化）。
