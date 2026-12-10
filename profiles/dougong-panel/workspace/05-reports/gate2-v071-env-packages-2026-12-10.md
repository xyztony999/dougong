# Gate 2 复核报告：v0.7.1 迭代（控制室主题 + 面板自带字体 + 环境包管理）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-10 |
| 范围 | v0.7.1 迭代的全部代码：①控制室主题轮（theme.ts 令牌 + 13 文件硬编码色清扫 + 环境卡/详情头/侧栏图标）②字体轮（自带 Roboto + 思源黑体、等宽令牌、woff2 内容类型）③env-mgmt「包与扩展」管理前后端（api-env-mgmt.md v1.9 D-27~D-32，迁移 027，审计字典 173→177，错误码 ENV_009~013） |
| 设计基线 | api-env-mgmt.md v1.9、prd-env-mgmt.md v1.9 FR-14、d0-clarification-v071-env-packages-2026-12-09.md、PageSpec env-mgmt v1.8 4.2.10/4.3.3 + 用户裁决增补；visual-theme-control-room-2026-12-09.md v1.1；api-account-auth.md v2.6 |
| 复核方式 | **主会话复核（非独立子代理）**——子代理模型月度额度用尽期间（12-17 16:00 UTC 重置），实现与复核出自同一会话，独立性弱于常规 Gate 2，如实呈报（见 W-01）。机械门禁全部实跑，结论以实跑输出为准 |
| 判定 | **WARN**（CRITICAL 0 / 契约断裂 0） |
| 报告 | 05-reports/gate2-v071-env-packages-2026-12-10.md |

## 1. 编译门控（全部实跑，2026-12-10，最终代码）

| 门控 | 结果 |
|------|------|
| `make test`（交叉编译 + WSL，60 包） | **全部通过**，退出码 0，FAIL 0 |
| `gofmt -l ./internal ./cmd` | 空（0 文件） |
| `go vet ./...` | exit 0 |
| `GOOS=linux GOARCH=amd64 go build ./...` | exit 0 |
| `make check-noshell` | 阻断 0、复核 0、已豁免 1（既有 A-C2：计划任务按 cron 语义代执行） |
| `npm run typecheck`（vue-tsc --noEmit） | exit 0 |
| `npm run test`（vitest，68 文件） | **1163 passed**（0 failed） |
| 字体守卫（fonts.test.ts） | 9/9，字体资产零重建 |
| `npm run build`（vue-tsc + vite build） | exit 0（33.88s，既有 chunk 体积告警） |
| Playwright 冒烟（`make e2e`，系统 Edge 通道） | **21/21 passed**（23.5s；21 个侧栏页面巡检 + 登录 + 关键读操作） |
| 「包与扩展」专项浏览器验收（无头 Edge + CDP，内嵌最终前端的临时二进制） | **管理员 77/77、只读 15/15**，全程无未捕获异常 |

说明：开发机是 Windows，没有 Linux 包管理通道。专项验收在浏览器侧把环境全景与包管理接口改写为 Linux 形态的数据（接口语义与后端一致），登录、会话、路由、页面兜底走真实的本机隔离实例。它验证的是「接口返回 Linux 形态数据时的呈现与交互」，不替代 Linux 实机验证（见 §6 W-04）。

## 2. 规则扫描

### 2.1 后端 G-01 ~ G-08（命令口径取自引擎 backend-rules.md §8）

| 规则 | 命中 | 说明 |
|------|------|------|
| G-01 exec.Command 带 -c | 34（全部 .go） | 33 处在 `cmd/noshellcheck/testdata/`（测试夹具）；夹具外仅 `internal/adapter/cronx/runner.go:145`，即既有豁免 A-C2。本增量生产代码 0 新增 |
| G-02 Sprintf 拼 SQL | 0 | |
| G-03 硬编码凭据 | 0 | |
| G-04 store 层外 SQL | 0 新增 | 迁移 027 纯建新表；包任务读写在 store/envmgmt |
| G-05 panic（非测试） | 1 | 既有 `api/server.go:70`（embed 启动期不可达），非本增量 |
| G-06 goroutine 有退出路径 | 本增量 1 处新增 | `go s.runPackageTask(taskID)`，与既有 `go s.runTask(taskID)` 同形态：任务终态即返回，每条外部命令带超时；面板重启时在途任务由恢复流程终态化 |
| G-07 编译 + vet + test | 全绿 | 见 §1 |
| G-08 返回体文案含 ！/emoji | 0 | |

### 2.2 前端 F-01 ~ F-07

| 规则 | 命中 | 说明 |
|------|------|------|
| F-01 .vue 无 script setup | 0 | |
| F-02 裸 any（非测试） | 0 | |
| F-03 views/components/layouts 直接 fetch/axios | 0 | |
| F-04 其它组件库 | 0 | |
| F-05 原生 alert/confirm/prompt | 0 | |
| F-07 模板段文案含 ！/emoji | 1 | 既有：应用管理页「venv ✓」，非本增量；本增量新增文案由测试 ⑭ 逐段断言 |
| 主题轮硬编码色门禁（views/components/layouts） | 9 处 / 1 文件 | 仅 `EnvLogo.vue` 厂商字形色表（登记豁免 A-F67 同批）；另 `App.vue` 全局滚动条 6 处 rgba 为 v0.7.0 既有（随系统明暗，与主题跟随机制同一 media query），`theme.ts` 是令牌事实源 |

### 2.3 泄漏扫描

本迭代改动与新增的 137 个文件（未跟踪目录逐文件展开）：服务器地址、密钥文件名、主机名、旧地址、内部秘密头的值——**0 命中**。（内部秘密头的头名字在数据库工具设计文档里有 8 处既有提及，HEAD 同数，不含值，非本迭代引入。）

## 3. 契约对齐（机械核对脚本实跑，ALL PASS）

### 3.1 接口 ↔ 前端函数 ↔ 后端路由

| 接口 | 后端路由（module.go） | 前端函数 | 权限 |
|------|----------------------|---------|------|
| GET /env/package/list | readBoth | envPackageList | 两角色 |
| GET /env/package/versions | readBoth | envPackageVersions | 两角色 |
| POST /env/package/install | write | envPackageInstall | admin + CSRF |
| POST /env/package/upgrade | write | envPackageUpgrade | admin + CSRF |
| POST /env/package/uninstall | write | envPackageUninstall | admin + CSRF |
| GET /env/package-task/list | readBoth | envPackageTaskList | 两角色 |
| GET /env/package-task/detail | readBoth | envPackageTaskDetail | 两角色 |

七个接口另有 api 层全样权限矩阵测试（两角色查看、readonly 越界 AUTH_008、缺 CSRF AUTH_003、未登录 AUTH_001）。

### 3.2 审计动作码字典（177 码）

| 核对项 | 结果 |
|--------|------|
| 文档 §3.4 条数 = 前端 AUDIT_ACTION_TEXT 条数 | 177 = 177 |
| 码集合一致 | 零差 |
| 释义逐字一致 | 零差 |
| 后端 AuditAction 常量（66 个）全部登记在文档 | 零缺 |
| 本轮四码 env_package_install_started / upgrade_started / uninstall_started / task_finished | 后端常量、前端字典、文档三方都有 |

### 3.3 错误码

| 码 | 后端 | 文档 | 前端处理 |
|----|------|------|---------|
| ENV_009 包管理器不可用 | ✓ | ✓ | 页签内警示条 + 重试；写入口禁用 |
| ENV_010 包清单查询失败 | ✓ | ✓ | 页签内失败态（带 data.reason）+ 重试 |
| ENV_011 该包管理器已有任务进行中 | ✓ | ✓ | 提示 + 打开「包任务历史」并定位任务 |
| ENV_012 包未安装 | ✓ | ✓ | 提示带包名 + 重拉清单 |
| ENV_013 查不到可用版本 | ✓ | ✓ | 弹窗内警示条（带 data.reason）+ 重试，不虚构列表 |
| ENV_003（语义扩展 taskScope） | ✓ | ✓ | 按 taskScope 分流文案与 Drawer 页签 |

### 3.4 跨模块装配（OHS）

| 契约 | 定义方 | 提供方 | main 装配 |
|------|--------|--------|----------|
| PanelUsageGateway { HasNodeProjects; ToolDeployed }（面板依赖包是否在用） | env-mgmt（消费方） | app-mgmt / db-tools 各一个纯读方法 | `envSvc.SetPanelUsage(envsvc.PanelUsageAdapters{Apps, Tools})` ✓ |
| npm 镜像源 | envpack 网关 setter | 配置 Tools.NpmRegistry | `envPackGw.SetNpmRegistry(...)` ✓（A-P46：此前从未被调用） |

env-mgmt 不 import 提供方包，无包级循环；未装配或读取失败时保守按「在用」。

## 4. 入口可达性（真实浏览器逐条点过）

16 条链路（页签进入、管理器切换、代装、安装包、升级、其他版本、两类卸载、批量卸载、在途输出、PHP 重启提示、包任务历史与详情、任务冲突引导、npm 缺席场景、只读负空间），逐条核对「触发 → 弹层/确认 → Action → 端点」：确认类按钮不自带执行、一次点击一个写请求、在途期间 14 个写入口全部禁用、只读全程零写请求、结果条出现后不自动重启服务。明细见 frontend/tasks.md 的入口可达性核对表。

## 5. 测试证据

| 侧 | 新增测试 | 变异检验 |
|----|---------|---------|
| 后端 | 52 个测试函数，分布在 envpack、service/envmgmt、store、appmgmt、dbtools、api/envmgmt 六个包 | **17/17 被抓住**（互斥两向、apt 已知未装、保守按在用、重启恢复、pnpm PATH、基础包拒绝、元包隐藏、已装前置、批量中止、两处包名白名单、版本串白名单、清单回退三条） |
| 前端 | 61 条（envPackageV071.test.ts，分组 ①~⑮，含读后端源码的跨层断言） | **28/28 被抓住**（门控、触发即执行、在途禁用、轮询间隔、刷新边界、白名单、字典、路由、只读负空间、自动重启、切换版本前置、批量上限、引导列、错误分流、Drawer 绑定、重复提示、代装通道、警示分流、结果条条件、页签型、描边按钮、写死色值、代装入口门控） |

测试过程中抓住并修掉的真缺陷：后端 4 处（pip 版本列表正则漏匹配、bun 清单正则不支持范围包、semver 相等时排序不稳定、设计 D-29 首字符类含连字符）；前端 3 处视觉问题由截图发现（卸载实心红一排、成功后常驻横幅、卡片型页签深色看反）；另补一处功能缺口（npm 缺席时清单退到检出的管理器，A-P48/A-F89）。

## 6. WARN 项（呈请确认，不阻断）

| 编号 | 内容 | 建议处置 |
|------|------|---------|
| W-01 | **Gate 2 为主会话复核，非独立子代理**（额度用尽）。机械门禁与契约核对全部实跑，但「实现者自审」的盲区客观存在 | 用户选择：接受本次复核继续，或等额度恢复（12-17）后补一轮独立复核 |
| W-02 | 主会话裁定的行为（偏离设计字面，均为只读或呈现层）：A-F79 二级页签分段型；A-F80 结果条只留失败与 PHP 提示；A-F81「其他版本」打开即查版本；A-F82 环境任务在途时禁用包写入口；A-F87 Drawer 筛选手动刷新；A-P48/A-F89 npm 缺席时清单退到检出的管理器、代装入口只在 npm 可用时出现 | 用户选择：接受或指定改回 |
| W-03 | 设计文档待订正 4 处（本轮零修改）：D-29 包名正则首字符类、D-27① 元包规则局限、D-27③④ 默认管理器缺席时的清单回退、PageSpec 二级页签「卡片型」 | 建议发版前统一订正（不升版本，更新记录标注） |
| W-04 | Linux 实机验证项（开发机全为伪通道）：①systemd 服务环境下 bun/pnpm 全局目录解析 ②pnpm 9/10 与旧版 bun 的清单输出约定 ③代装后管理器能否被面板进程检出 ④apt 装的 Python 包经 pip 卸载的行为 ⑤RHEL 系 PHP 扩展包名 ⑥双层互斥两个方向各走一遍 ⑦真实清单规模与长包名换行 | 服务器升级后逐条验证，每步经用户确认 |
| W-05 | A-P47（设计层局限）：apt 系不带版本段的 `php-<扩展>` 一律按元包隐藏，个别同形态的真实库包会被一并隐藏；rpm 系不受影响 | 如实告知；实机遇到再收窄规则 |
| W-06 | 既有缺陷顺手修复 2 处：A-P45 面板重启后「等待中」任务永久占着互斥；A-P46 npm 镜像源配置从未生效 | 已修并各有测试；进 CHANGELOG |
| W-07 | 既有漂移未动：A-F83 环境任务表列口径与包任务表不一致；A-F85 参数校验时全局提示与字段级提示并存 | 留后续批次 |
| W-08 | INFO：字体守卫语料含后端源码且剥不掉 tab 缩进的注释行（这类注释里的汉字也算界面用字）；本轮靠换措辞与转义避开，字体资产零重建 | 口径留给字体轮后续处理 |

## 7. 结论

**WARN**（CRITICAL 0 / 契约断裂 0）。编译门控十一项全绿；规则扫描本增量零违例；契约三方对齐零差（接口 ↔ 函数 ↔ 路由 ↔ 权限、字典 177、错误码、跨模块装配）；泄漏扫描 0；入口可达性 16 条逐环核对；后端 17/17、前端 28/28 变异全被抓住。WARN 8 项中 W-01/W-02/W-03 待用户裁决，W-04 归实机，其余为如实登记。

按入口约定（WARN 策略=暂停等我确认），在此暂停。

## 8. 用户确认（2026-12-10，选择题四项）

| 项 | 用户选择 | 落实 |
|----|---------|------|
| W-01 复核独立性 | 接受本次主会话复核，继续 | 无需补独立复核 |
| W-02 裁定的行为偏差 | 全部接受 | A-F79 ~ A-F82、A-F87、A-F88、A-P48 / A-F89 原样保留 |
| W-03 设计文档订正 | 发版前由主会话统一订正 | 已落盘，不升版本：api-env-mgmt.md（头部、D-27①、D-27④、D-29、ENV_009、4.3.4、6.1 更新记录共 8 处）；PageSpec admin env-mgmt（头部、4.2.10 五处、4.3.3、更新记录共 9 处）；裁决源 D0 更新记录 1 行。订正后核验：跨文档机械核验 91 项 0 失败、engine-cli check 11 pass |
| 下一步 | 直接发版 v0.7.1 | 提交 → 推送 → CI 绿 → 打 tag → Release；服务器升级与 Linux 实机验证另经用户逐条确认 |

INDEX：env-mgmt 与项目级两处 gate2 记 pass。

附记（如实登记）：INDEX 首次登记 Gate 2 时，脚本把行尾锚点写成了原句的最后几个字，新文字被插进了上一条记录的句子中间（五行；引号数与引擎检查都不报）。发现后按 `git show HEAD` 的同一行逐字还原（仅允许工作区早先已做的一处主机名脱敏差异），再把新文字接到真正的行尾，五行的新行尾与衔接处已逐条读过。
