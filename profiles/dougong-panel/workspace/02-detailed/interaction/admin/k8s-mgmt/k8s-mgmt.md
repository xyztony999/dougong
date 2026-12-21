# PageSpec · Kubernetes 管理（k8s-mgmt） · 管理员（admin）

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 稳定（B5 文档同步首次建档——按 v0.8.0 已发布前端 `frontend/src/views/k8s/index.vue` 与 api-k8s-mgmt.md v1.0 对齐） |
| 最后更新 | 2026-12-21（v1.0 首次生成：单页 /k8s——Kubernetes 连接卡 + 命名空间选择 + 工作负载表 + Pod 表 + Pod 日志 Drawer；admin 10 Action 与 api 10 接口一一对应） |
| 用户类型 | admin（readonly 视角为本文档子集，差异见 ../readonly/k8s-mgmt/k8s-mgmt.md） |
| 唯一数据源 | 02-detailed/api/api-k8s-mgmt.md v1.0 |
| 组件体系 | Vue 3 + Naive UI（NCard/NButton/NInput/NSelect/NDataTable/NPopconfirm/NDrawer/NDrawerContent；消息提示经 useMessage；无第三方特殊组件） |
| 确认方式 | headless run：7 项交互确认依据 api-k8s-mgmt.md D-01~D-09、PRD v1.0 FR-01~09 与前端已落码实况（views/k8s/index.vue）推导，标注于各节 |

## 第 1 节 模块元信息

| 项 | 值 | 确认依据 |
|----|-----|---------|
| 模块编码 | k8s-mgmt（域前缀 /k8s） | api 3.1 |
| 业务类型 | 配置型 + 外部资源投影（工具类）混合：kubeconfig 为单行配置实体（保存/清除），集群资源为只读投影（无聚合根/无状态机） | api 1.4；PRD 第六部分 |
| 页面类型 | **config**（单页 /k8s：连接状态卡 + 命名空间选择卡 + 工作负载卡 + Pod 卡 + 日志 Drawer；无 Tab 切换、无左树右表 → 不触发 hybrid） | 分册 2.2 |
| UI 框架 | Naive UI | 栈版本表 |
| 状态管理 | 页面局部状态（status/loading/paste/saving/namespace/namespaces/deployments/pods/picked/replicas/acting/logShow/logTitle/logText）；无独立 Pinia store（每次进入刷新） | views/k8s/index.vue |
| 错误处理 | 统一拦截 `ApiError`：data.reason 非空时提示「{message}：{reason}」，否则显示 message；操作失败默认文案「操作失败」；K8S_002 保存失败在页面 message.error 呈现（含原因）；K8S_003/K8S_005 在刷新/操作/日志 Drawer 内呈现（日志 Drawer 失败时正文显示错误文本） | views/k8s/index.vue failText() |

## 第 2 节 Action 定义（与 API 一一对应）

| Action | 方法 | 路径 | 页面 | 权限 | CSRF |
|--------|------|------|------|------|------|
| k8sStatus | GET | /k8s/status | /k8s·连接状态卡（进入页面 / 刷新） | admin+readonly（k8s.view） | —（GET） |
| k8sNamespaces | GET | /k8s/namespace/list | /k8s·命名空间卡（已配置时加载） | admin+readonly（k8s.view） | —（GET） |
| k8sDeployments | GET | /k8s/deployment/list | /k8s·工作负载表（选择命名空间后） | admin+readonly（k8s.view） | —（GET） |
| k8sPods | GET | /k8s/pod/list | /k8s·Pod 表（选择命名空间后） | admin+readonly（k8s.view） | —（GET） |
| k8sPodLogs | GET | /k8s/pod/logs | /k8s·Pod 行「日志」→ 日志 Drawer | admin+readonly（k8s.view） | —（GET） |
| k8sConfigSave | POST | /k8s/config/save | /k8s·连接状态卡·粘贴 kubeconfig「保存」 | admin（k8s.manage） | ✓ |
| k8sConfigClear | POST | /k8s/config/clear | /k8s·连接状态卡「改用本机文件」（NPopconfirm） | admin（k8s.manage） | ✓ |
| k8sDeploymentScale | POST | /k8s/deployment/scale | /k8s·工作负载卡「调整副本」 | admin（k8s.manage） | ✓ |
| k8sDeploymentRestart | POST | /k8s/deployment/restart | /k8s·工作负载卡「滚动重启」 | admin（k8s.manage） | ✓ |
| k8sPodDelete | POST | /k8s/pod/delete | /k8s·Pod 行「删除」（NPopconfirm） | admin（k8s.manage） | ✓ |

> S7 一致性：v1.0 起 10 Action 与 api-k8s-mgmt.md v1.0 的 10 接口一一对应（读 5 两角色 + 写 5 admin+CSRF；无未覆盖接口、无虚构接口）。CSRF Token 由全局拦截器统一注入 `X-CSRF-Token`（5 个 POST 全覆盖）。

**刷新纪律**：

| 触发 | 行为 |
|------|------|
| 进入页面 / 点击「刷新」 | k8sStatus → 已配置则 k8sNamespaces（含下拉选项）→ 自动选首个命名空间（若当前选择不在新列表）→ k8sDeployments + k8sPods 并行 |
| 命名空间切换 | 清空已选工作负载（picked）→ k8sDeployments + k8sPods 重拉 |
| k8sConfigSave / k8sConfigClear 成功 | 回填 status、清空粘贴框/粘贴内容 → 按新状态重拉命名空间与工作负载（未配置则清空清单） |
| k8sDeploymentScale / k8sPodDelete 成功 | 重拉 k8sDeployments + k8sPods（并清空已选工作负载） |
| k8sDeploymentRestart 成功 | 不重拉清单（提示「已触发滚动重启」） |
| k8sPodLogs | 打开 Drawer 时按需请求一次（tail=200）；无自动轮询 |
| 页面卸载 | 无残留定时器/订阅（无轮询、无 WebSocket） |

## 第 3 节 字典 Key 清单

| Key | 取值 | 用途 |
|-----|------|------|
| panel_role | admin / readonly | 菜单可见性判定（authStore 复用） |

局部常量（非枚举池条目）：kubeconfig 来源展示——`stored`「已保存的 kubeconfig」/ `file`「本机 kubeconfig 文件」/ 其他或 `none` 不显示来源句（未配置文案）；副本数范围 0~100（NInputNumber min=0 max=100）；Pod 日志 tail 固定 200（页面无 tail 选择控件）；命名空间名本地校验正则 `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`（≤63，`views/k8s/check.ts namespaceOk`，供后续输入框使用）。

**数据源规范偏差声明**（同 account-auth/monitoring 先例）：不实现 `POST /{domain}/dict/batch`——本模块无业务枚举，字典仅引用 panel_role。

## 第 4 节 列表页（核心页，/k8s）

**权限**：admin 全功能（可粘贴/清除 kubeconfig、调整副本、滚动重启、删除 Pod）；readonly 为子集（见 readonly 文档：无连接配置区、无变更控件）。

### 4.1 Kubernetes 连接状态卡

| 区域 | 控件 / 内容 | 行为 |
|------|-----------|------|
| 标题 | NCard「Kubernetes」 | — |
| 说明 | 「接管这台机器上已经装好的集群。面板不安装集群，也不应用任意 YAML。」 | 静态提示 |
| 状态行 | 文本：已配置 →「正在使用{source}。集群 {server}，上下文 {context}。」（source=stored→「已保存的 kubeconfig」；file→「本机 kubeconfig 文件」；context 为空显示「未命名」）；未配置 → admin：「还没有 kubeconfig。可以粘贴一份，或把文件放在默认位置（当前用户的 .kube/config，或 /root/.kube/config）。」/ readonly：「还没有 kubeconfig。请管理员粘贴，或把文件放在默认位置。」 | 数据源 k8sStatus |
| 刷新 | NButton「刷新」（loading 防抖） | 重拉 status + 命名空间 + 工作负载 |
| 粘贴区（仅 admin） | 提示「粘贴 kubeconfig。保存后只留在这台机器上，接口和这个页面都不会再把内容显示出来。」+ NInput textarea（placeholder「粘贴 kubeconfig」，autosize 4~10 行） | 粘贴内容仅保存在页面局部变量，保存成功后立即清空 |
| 保存（仅 admin） | NButton primary「保存」（loading 防抖） | 内容为空 → warning「请先粘贴 kubeconfig」不请求；否则 k8sConfigSave `{kubeconfig}` → 成功 message「已保存，内容不会再显示」+ 回填 status + 清空粘贴框 + 重拉命名空间；失败 message.error 呈现原因（K8S_002 data.reason 等） |
| 改用本机文件（仅 admin，且 `status.source==='stored'` 时显示） | NButton + NPopconfirm「删掉已保存的内容，改回读取本机 kubeconfig 文件？」 | 确认 → k8sConfigClear → 成功 message「已改回读取本机文件」+ 回填 status + 重拉命名空间；取消不请求 |

### 4.2 命名空间卡

| 控件 | 组件 | 行为 |
|------|------|------|
| 命名空间选择 | NCard「命名空间」内 NSelect（placeholder「选择命名空间」；options 来自 k8sNamespaces items[].name） | 切换即重拉工作负载与 Pod；未配置时不加载（空选项） |

### 4.3 工作负载卡（Deployment）

| 区域 | 内容 | 行为 |
|------|------|------|
| 表格 | NDataTable 单选列（selection multiple=false）+ 列：名称 name / 副本 replicas（宽 80）/ 就绪 ready（宽 80）/ 镜像 image；row-key=name | 选中行记录 picked 并把副本数输入初值设为该行 replicas |
| 操作区（仅 admin） | 文本「副本数」+ NInputNumber（0~100）+ NButton「调整副本」（无选中行禁用；loading 防抖）+ NButton「滚动重启」（无选中行禁用；loading 防抖） | 调整副本 → k8sDeploymentScale `{namespace, name, replicas}` → 成功 message「已调整副本数」+ 重拉清单；滚动重启 → k8sDeploymentRestart `{namespace, name}` → 成功 message「已触发滚动重启」；均无确认弹窗（非危险删除；失败 message.error 含 reason） |
| 只读提示（仅 readonly） | 灰字「只读账号可以查看，不能调整副本或重启。」 | 代替操作区 |

空态/未选择命名空间：表格为空；无自动轮询。

### 4.4 Pod 卡

| 区域 | 内容 | 行为 |
|------|------|------|
| 表格 | NDataTable 列：名称 name / 状态 phase（宽 110）/ 就绪 ready（宽 80）/ 节点 node / 重启次数 restarts（宽 100）；row-key=name | 数据源 k8sPods |
| 行操作区 | 逐行显示：Pod 名称 + NButton「日志」（两角色可见）+（admin）NPopconfirm「确认删除 Pod {name}？工作负载可能会把它再拉起来。」内 NButton「删除」（error ghost） | 日志 → 打开日志 Drawer（4.5）；删除确认 → k8sPodDelete `{namespace, name}` → 成功 message「已删除 Pod」+ 重拉清单；失败 message.error 含 reason（K8S_005 等） |

### 4.5 Pod 日志 Drawer

NDrawer（右侧，宽 560px，标题「日志 {name}」，closable）。打开时 k8sPodLogs `{namespace, name, tail:200}`：成功 → `<pre>` 等宽呈现 `lines.join('\n')`（全空显示「没有日志」）；失败 → 正文显示错误文本（含 reason）。无自动刷新/无跟随（重新打开或由用户再次点击「日志」重拉）。

## 第 5 节 表单页 / 弹窗

无独立路由表单页。表单形态：kubeconfig 粘贴区为页面内 textarea（单动作提交，无草稿态）；副本数为行内 NInputNumber；删除 Pod 为 NPopconfirm。本模块无多字段表单，无 NModal。

## 第 6 节 详情页

N/A——无独立详情路由；集群连接状态在页头卡呈现，Pod 日志在 Drawer 呈现，Deployment/Pod 属性在表格列呈现（api 无 detail 类接口）。

## 第 7 节 路由定义与框架行为

| 路由 | 页面 | meta |
|------|------|------|
| /k8s | k8s（Kubernetes 管理单页，config） | `{requiresAuth:true}`（菜单项 key=`k8s`、标题 `Kubernetes`、Permission `k8s.view`、Order 830，两角色可见） |

**守卫**：复用全局守卫（initCheck → sessionCurrent → 权限）；页面组件按 `authStore.isAdmin` 渲染 admin 专属区块（v1.0 实况；后续可迁移为 `can('k8s.manage')`）。路由变化/菜单渲染归 panel-core 框架。

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | Action ↔ api-k8s-mgmt.md 接口一一对应（S7） | ✅ v1.0：10/10 全映射（读 5 两角色 + 写 5 admin，一接口一 Action；无虚构、无遗漏） |
| 2 | 字典 Key ↔ 枚举池 | ✅ 仅引用 panel_role（admin/readonly）；本模块无业务枚举、无新增池条目；来源/范围/回显为局部常量 |
| 3 | 写 Action CSRF 注入完整 | ✅ 5 个 POST 全部 ✓（config/save、config/clear、deployment/scale、deployment/restart、pod/delete） |
| 4 | 错误处理与 api 3.4 一致 | ✅ ApiError data.reason 拼接展示；K8S_001~005 均由服务端文案/原因呈现；正常 UI 由控件与服务端校验双重约束 |
| 5 | ADR-018 边界：readonly 子集视角 | ✅ readonly 无粘贴/保存/改用本机文件、无副本输入与调整/重启按钮、无删除 Pod（见 readonly 文档负空间 5 项） |
| 6 | 凭据不回显 | ✅ status 仅显示 source/server/context；保存成功清空粘贴框；页面不展示 kubeconfig 内容；审计 detail 不含凭据 |
| 7 | 无自动轮询/无伪进度 | ✅ 手动刷新 + 操作驱动；保存/调整副本/删除 Pod 均有 loading 防抖；重启只提示不重拉 |
| 8 | 参数约束与 api 一致 | ✅ 副本数 NInputNumber 0~100（服务端 K8S_004 兜底）；日志 tail 固定 200（服务端缺省值范围内）；命名空间选择来自服务端清单 |
| 9 | 时间/文案 | ✅ 无时间列本地化需求（restartedAt 不在页面展示）；文案口语化无内部术语；未配置文案 admin/readonly 区分 |
| 10 | 无 📎 Scm* 组件 | ✅ 全部 Naive UI 组件（NCard/NButton/NInput/NSelect/NDataTable/NPopconfirm/NDrawer/NDrawerContent） |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-12-21 | initial | 首次生成（B5 文档同步轮）：/k8s 单页（连接状态卡 + 命名空间卡 + 工作负载卡 + Pod 卡 + 日志 Drawer）；10 Action（读 5 两角色 + 写 5 admin）；字典仅 panel_role；路由 /k8s；8 章自检 10 项通过；依据前端已落码实况 views/k8s/index.vue 与 api-k8s-mgmt.md v1.0 |

> FX 清单执行方式同其他模块：按分册 9 节结构落实 + 第 8 节自查；全量留待 Gate 1 执行。
