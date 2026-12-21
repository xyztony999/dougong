# PageSpec · Kubernetes 管理（k8s-mgmt） · 只读用户（readonly）

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 稳定（B5 文档同步首次建档——按 v0.8.0 已发布前端 `frontend/src/views/k8s/index.vue` 与 api-k8s-mgmt.md v1.0 对齐） |
| 最后更新 | 2026-12-21（v1.0 首次生成：/k8s 只读视角——可看连接状态/命名空间/Deployment/Pod/日志；kubeconfig 配置与三项变更操作整体负空间 5 项） |
| 用户类型 | readonly |
| 唯一数据源 | 02-detailed/api/api-k8s-mgmt.md v1.0 |
| 公共页定义 | **以 admin 文档（../admin/k8s-mgmt/k8s-mgmt.md）为单一事实源**——连接状态卡/命名空间卡/工作负载卡/Pod 卡/日志 Drawer 的结构、表格列、刷新纪律、错误处理逐字复用（readonly 适用部分）；本文档仅声明子集差异与负空间（本模块 10 接口中 readonly ✓ 5 / ✗ 5） |
| 边界依据 | ADR-018：全模块可查看 + 禁一切变更——readonly 无连接配置与变更入口、越界请求被权限守卫拒绝 AUTH_008（api 3.3 矩阵 5 个 ✗ 项：k8s.manage 写接口） |
| 组件体系 | Vue 3 + Naive UI（同 admin 文档） |

## 第 1 节 模块元信息

| 项 | 值 |
|----|-----|
| 模块编码 | k8s-mgmt |
| 业务类型 | 同 admin 判定（配置型 + 外部资源投影） |
| 页面类型 | config（同 admin /k8s 单页） |
| 可见页面 | /k8s（与 admin 同路由同页面组件，按角色渲染子集：观测面全部可见，连接配置区与变更控件不渲染） |
| 错误处理 | 与 admin 一致（failText：data.reason 拼接呈现）；AUTH_008 边界拒绝提示全局拦截器处理（正常 UI 无入口不触发） |

## 第 2 节 Action 定义

| Action | 方法 | 路径 | 页面 | 说明 |
|--------|------|------|------|------|
| k8sStatus | GET | /k8s/status | /k8s·连接状态卡 | 与 admin 一致（未配置提示 readonly 版文案「还没有 kubeconfig。请管理员粘贴，或把文件放在默认位置。」） |
| k8sNamespaces | GET | /k8s/namespace/list | /k8s·命名空间卡 | 与 admin 一致（只读可选） |
| k8sDeployments | GET | /k8s/deployment/list | /k8s·工作负载表 | 与 admin 一致（表格只读，无选中/无操作区） |
| k8sPods | GET | /k8s/pod/list | /k8s·Pod 表 | 与 admin 一致 |
| k8sPodLogs | GET | /k8s/pod/logs | /k8s·Pod 行「日志」Drawer | 与 admin 一致（日志属查看类，ADR-018） |

**负空间声明**（api 3.3 权限矩阵 **5 个 ✗ 项**逐项对应，即全部 k8s.manage 写接口）：

| admin Action（readonly 不注册） | api 权限矩阵 ✗ 项 | 负空间落法 |
|--------------------------------|------------------|-----------|
| k8sConfigSave | POST /k8s/config/save = ✗ | 连接状态卡不渲染粘贴说明、kubeconfig textarea 与「保存」按钮（整块配置区不渲染） |
| k8sConfigClear | POST /k8s/config/clear = ✗ | 不渲染「改用本机文件」按钮与确认框 |
| k8sDeploymentScale | POST /k8s/deployment/scale = ✗ | 工作负载卡不渲染副本数输入与「调整副本」按钮；工作负载表无单选列 |
| k8sDeploymentRestart | POST /k8s/deployment/restart = ✗ | 工作负载卡不渲染「滚动重启」按钮（以只读提示「只读账号可以查看，不能调整副本或重启。」代替操作区） |
| k8sPodDelete | POST /k8s/pod/delete = ✗ | Pod 行不渲染「删除」按钮与 NPopconfirm 确认 |

> 越界兜底：即使伪造请求，权限守卫（RequirePerm k8s.manage）拦截返回 AUTH_008；本 PageSpec 以不渲染保证无入口。**5 ✓ + 5 ✗ = 10 接口全集**。

## 第 3 节 字典 Key 清单

与 admin 文档第 3 节一致：仅 panel_role 引用；来源展示常量/范围常量同源；无新增字典。

## 第 4 节 列表页（/k8s，只读视角）

与 admin 文档第 4 节逐字一致（适用部分），仅以下差异：

| 项 | admin | readonly |
|----|-------|----------|
| 连接状态卡·状态行 | 未配置文案含「可以粘贴一份，或把文件放在默认位置（当前用户的 .kube/config，或 /root/.kube/config）」 | 未配置文案「还没有 kubeconfig。请管理员粘贴，或把文件放在默认位置。」 |
| 连接状态卡·配置区 | 粘贴说明 + textarea +「保存」+「改用本机文件」（source=stored 时） | **整块不渲染**（负空间 k8sConfigSave / k8sConfigClear） |
| 刷新 / 状态展示 | 同 admin（已配置显示 source/server/context） | **完全一致**（可看） |
| 命名空间卡 | 选择器可用 | **完全一致** |
| 工作负载卡 | 表格（可单选）+ 副本数/调整副本/滚动重启 | **表格只读（无单选列、无操作区）**，显示只读提示「只读账号可以查看，不能调整副本或重启。」 |
| Pod 卡 | 表格 + 行内「日志」+「删除」 | 表格与「日志」照常可用；**无「删除」按钮** |
| Pod 日志 Drawer | 打开即拉取 tail=200 | **完全一致** |

空态/加载态/错误呈现与 admin 一致。

## 第 5 节 表单页

无（readonly 无 kubeconfig 粘贴提交入口与变更控件；副本数输入不渲染）。

## 第 6 节 详情页

N/A（同 admin 第 6 节）。

## 第 7 节 路由定义

| 路由 | meta | 与 admin 差异 |
|------|------|--------------|
| /k8s | `{requiresAuth:true}` | 同路由同页面组件（组件内按角色渲染子集视图；菜单项权限 k8s.view 两角色均下发） |

## 第 8 节 全局一致性

| # | 检查 | 结果 |
|---|------|------|
| 1 | readonly Action 与 api 只读接口一致、无虚构接口 | ✅ v1.0：5 Action（k8sStatus / k8sNamespaces / k8sDeployments / k8sPods / k8sPodLogs）= api 3.3 readonly ✓ 项全集（5/10） |
| 2 | 负空间检查：api 3.3 权限矩阵 ✗ 项逐项对应 | ✅ 5/5（k8sConfigSave / k8sConfigClear / k8sDeploymentScale / k8sDeploymentRestart / k8sPodDelete）；5 ✓ + 5 ✗ = 10 机械对齐 |
| 3 | 子集视角与 admin 公共定义单一事实源 | ✅ 第 4 节引用声明 |
| 4 | 字典同源 | ✅ 第 3 节（仅 panel_role 引用，无新增） |
| 5 | ADR-018 三禁落法：禁变更=配置区与变更控件整体负空间；无上传下载/终端作用对象 | ✅ 第 2/4/5 节 |
| 6 | 凭据不回显 | ✅ status 仅见 source/server/context，readonly 也不能查看 kubeconfig 内容 |
| 7 | 错误处理与 admin 一致 | ✅ data.reason 拼接呈现；AUTH_008 全局兜底 |

## 第 9 节 文档版本与变更记录

| 版本 | 日期 | 变更类型 | 说明 |
|------|------|---------|------|
| v1.0 | 2026-12-21 | initial | 首次生成（B5 文档同步轮）：/k8s 只读视角——可看连接状态、命名空间、Deployment、Pod 与日志（5 读 Action）；负空间 5 项（kubeconfig 粘贴/保存/改用本机文件、副本调整、滚动重启、删除 Pod 均不渲染）；路由 /k8s；依据前端已落码实况 views/k8s/index.vue 与 api-k8s-mgmt.md v1.0 |

> FX 清单执行方式同 admin 文档注记（按 9 节结构落实 + 第 8 节自查；全量留待 Gate 1）。
