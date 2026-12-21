# 斗拱面板 Kubernetes 管理（k8s-mgmt）PRD

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 稳定（B5 文档同步首次建档——v0.8.0 已发布能力补齐 PRD/API/PageSpec；无新增设计默认） |
| 最后更新 | 2026-12-21（v1.0 首次生成：按 v0.8.0 已发布代码（backend/internal/api/k8smgmt、backend/internal/service/k8smgmt、迁移 033、frontend/src/views/k8s、frontend/src/api/k8s.ts）与 CHANGELOG v0.8.0「容器与部署」节补齐 k8s-mgmt 设计文档；**2026-12-21 Gate 1 订正（不升版本，B5 文档同步）**：W-09 以代码为准修订审计失败语义（R-K8S-04 / FR-02 / FR-07~09）；W-02 审计码已登记字典注记；W-10 待复核-3 domain-model 已补登（v1.37）、待复核-4 D1 顺延；更新记录 +Gate 1 订正行） |
| 输入 | CHANGELOG.md v0.8.0（2026-12-19）「容器与部署」节；后端代码 `backend/internal/api/k8smgmt/module.go`、`backend/internal/service/k8smgmt/{service,kubeconfig,client,vault,errors}.go`、迁移 `backend/internal/store/migrations/033_k8s_kubeconfig.sql`；前端 `frontend/src/views/k8s/index.vue`、`frontend/src/api/k8s.ts`；权限目录 `api-account-auth.md` v2.12 §C/§D（k8s.view / k8s.manage） |
| 下游 | api-k8s-mgmt.md、PageSpec admin/readonly k8s-mgmt |

## 第一部分：业务目标（G1）

为登录运维者提供**接管本机已有 Kubernetes 集群**的只读观测与有限变更能力：面板不安装集群、不下发任意 YAML、不管理多集群，只在本机已存在集群访问凭据（管理员粘贴的 kubeconfig 密文，或本机默认路径 kubeconfig 文件）的前提下，查看命名空间、Deployment、Pod 与 Pod 日志，并由管理员调整副本数、滚动重启 Deployment、删除 Pod。

- **定位**：单机面板的集群「观测 + 少量常用变更」入口；与 docker-mgmt「接管存量 Docker」同哲学——接管既有环境，不重装、不接管编排平台本身。
- **安全约束**：kubeconfig 可含集群私钥/令牌，**粘贴内容加密保存（k8s-cred.key，0600）且接口永不回显**；面板不接受命令/插件式认证（exec / auth-provider），只支持 token 与客户端证书；集群请求只发往 kubeconfig 中 `server` 地址，20 秒超时、不跟随重定向、响应体上限 1 MiB；全部变更动作写审计。
- **服务对象**：内置管理员（admin）可查看并变更；只读用户（readonly）只查看；自定义角色按 `k8s.view` / `k8s.manage` 权限键判定（account-auth v2.12）。

## 第二部分：功能范围（G2）

**IN（做什么）**：

| # | 能力 | 依据 |
|---|------|------|
| 1 | 集群连接状态查看：返回是否已配置、kubeconfig 来源（无 / 管理员粘贴保存 / 本机文件）、集群地址与上下文名；不返回 kubeconfig 正文、证书或令牌 | 代码 `service/k8smgmt/service.go:164-175` |
| 2 | kubeconfig 管理（仅管理员）：粘贴保存 kubeconfig（校验 YAML/上下文/集群/用户凭据 → 加密入库，单行）、清除已保存内容回退读取本机文件；保存后不回显 | `service.go:177-204`、`kubeconfig.go:55-182`、`vault.go` |
| 3 | 本机默认 kubeconfig 读取：未保存粘贴内容时依次读取 `~/.kube/config` 与 `/root/.kube/config`；支持 `certificate-authority-data`、token、`client-certificate-data`/`client-key-data` 内联凭据 | `service.go:150-162`、`kubeconfig.go:105-173` |
| 4 | 命名空间列表：列出全部命名空间名称与状态（按名称升序） | `service.go:206-221` |
| 5 | 工作负载查看：按命名空间列出 Deployment（名称、副本数、就绪副本数、容器镜像，按名称升序） | `service.go:223-253` |
| 6 | Pod 查看：按命名空间列出 Pod（名称、阶段、就绪 `ready/total`、所在节点、重启次数，按名称升序） | `service.go:255-281` |
| 7 | Pod 日志查看：读取指定 Pod 最近 N 行日志（缺省 200，范围 1~2000） | `service.go:283-316` |
| 8 | Deployment 扩缩容（仅管理员）：设置副本数 0~100 | `service.go:318-344` |
| 9 | Deployment 滚动重启（仅管理员）：向 Pod 模板写入 `kubectl.kubernetes.io/restartedAt` 注解触发滚动重启 | `service.go:346-380` |
| 10 | Pod 删除（仅管理员）：删除指定 Pod（工作负载控制器可能重建） | `service.go:382-413` |

**OUT（不做什么）**：

| # | 事项 | 归属 |
|---|------|------|
| 1 | 安装 Kubernetes 集群、初始化控制面 | 不做（接管既有集群；CHANGELOG v0.8.0） |
| 2 | 下发/编辑任意 YAML、创建或删除 Deployment/Service/ConfigMap/Secret 等资源 | 不做（只提供副本数、滚动重启、删 Pod 三个预置动作） |
| 3 | 多集群管理、集群切换界面 | 不做（单机单集群视角；保存内容与本机默认文件择一） |
| 4 | exec 进入容器、端口转发、事件查看、节点/PVC/Service 列表 | 不做（容器内终端归 docker-mgmt；K8s 版本首版仅命名空间/Deployment/Pod/日志） |
| 5 | 命令/插件式 kubeconfig 认证（exec / auth-provider）与本机证书文件路径读取 | 不做（面板拒绝并说明，只接受内联 data 或 token） |
| 6 | kubeconfig 明文回显、下载或查看 | 不做（安全底线：保存后不再显示） |
| 7 | Kubernetes 资源权限建模（RBAC 管理） | 不归本模块（集群侧权限由 kubeconfig 对应身份决定，面板只做自身角色/权限键校验） |

## 第三部分：角色定义（G3）

| 角色 | 英文 | 职责与权限 | 获得方式 |
|------|------|-----------|---------|
| 管理员 | admin | 查看集群状态/命名空间/Deployment/Pod/日志；粘贴或清除 kubeconfig；调整副本数、滚动重启 Deployment、删除 Pod | account-auth 内置角色（或自定义角色持有 k8s.view + k8s.manage） |
| 只读用户 | readonly | 查看集群状态/命名空间/Deployment/Pod/日志；无 kubeconfig 编辑入口、无扩缩容/重启/删 Pod 入口；越界请求经权限守卫拒绝 AUTH_008 | 管理员创建 / 自定义角色持 k8s.view |

访客不可达：全部接口位于登录会话之后。只读视角负空间：kubeconfig 粘贴/保存/改用本机文件、副本数调整、滚动重启、删除 Pod（PageSpec readonly 第 2 节）。

## 第四部分：功能需求明细

> 模块文档首次建档，FR 编号连续覆盖 10 个接口能力；全部路径类/参数校验失败复用 K8S_004。

### 4.1 集群接入与 kubeconfig 管理

| 编号 | 需求 | 主流程与规则 | 审计 |
|------|------|-------------|------|
| FR-01 | 集群连接状态（机制型内嵌查看流） | `GET /k8s/status`：已保存粘贴内容（解密成功）→ `{configured:true, source:"stored", server, context}`；否则按顺序查找本机 `~/.kube/config`、`/root/.kube/config` → 可解析返回 `{configured:true, source:"file", server, context}`；均无 → `{configured:false, source:"none"}`（不报错）；已保存内容无法解密或解析失败如实返回 K8S_002 data.reason；**永不返回 kubeconfig 正文/证书/令牌** | —（查看类） |
| FR-02 | kubeconfig 保存与清除（仅管理员） | `POST /k8s/config/save {kubeconfig}`：校验 YAML（≤256KB、非空）、解析当前上下文（无 current-context 且仅一个上下文时取该上下文）、集群 server 须为 http/https 且不带账号密码、CA 仅接受 `certificate-authority-data`（拒绝本地文件路径）、用户凭据仅接受 token 或 `client-certificate-data`+`client-key-data` 成对（拒绝 exec/auth-provider 与本地证书文件路径），失败 K8S_002 data.reason；通过后 AES-256-GCM 加密写入 `k8s_kubeconfig` 单行（id=1，密钥文件 `k8s-cred.key` 0600），返回连接状态（source=stored），不回显内容。`POST /k8s/config/clear`：删除已保存行（回退本机文件读取），返回最新连接状态。两动作成功写审计；解析/校验拒绝与落库失败不记（B5 Gate 1 W-09 以代码为准） | 记审计（k8s_config_save / k8s_config_clear，detail 不含 kubeconfig 内容/凭据；仅成功） |

**安全规则**：集群请求只使用解析后的 server/token/证书；HTTP 客户端 TLS≥1.2、20 秒超时、不跟随重定向、响应体读取上限 1 MiB；路径参数拼接前做命名空间（DNS 标签 ≤63）与资源名（DNS 子域 ≤253）校验、路径禁止 `..`；集群返回 404 → K8S_005，其余非 2xx → K8S_003（data.status + data.reason 截断 240 字符）。

### 4.2 集群资源观测

| 编号 | 需求 | 主流程与规则 | 审计 |
|------|------|-------------|------|
| FR-03 | 命名空间列表 | `GET /k8s/namespace/list`：读取集群 `/api/v1/namespaces`，返回 `{items:[{name,status}]}`（status 为 namespace phase），按 name 升序；空 name 条目跳过 | —（查看类） |
| FR-04 | Deployment 列表 | `GET /k8s/deployment/list?namespace=`：校验 namespace（空/超长/非法字符 → K8S_004 data.reason）；读取该命名空间 deployments，返回 `{items:[{name,namespace,replicas,ready,image}]}`——replicas 缺省 1、ready 为 readyReplicas、image 为全部容器镜像以 `, ` 连接；按 name 升序 | —（查看类） |
| FR-05 | Pod 列表 | `GET /k8s/pod/list?namespace=`：校验 namespace；读取 pods，返回 `{items:[{name,namespace,phase,ready,node,restarts}]}`——ready 为 `已就绪容器数/容器总数`、node 为 spec.nodeName、restarts 为各容器 restartCount 之和；按 name 升序 | —（查看类） |
| FR-06 | Pod 日志 | `GET /k8s/pod/logs?namespace=&name=&tail=`：校验 namespace/name；tail 缺省 200、范围 1~2000（非数字或越界 → K8S_004 data.reason）；读取 `.../pods/{name}/log?tailLines=`，归一 CRLF 换行、按行切分（去除末尾空行），返回 `{namespace,name,lines[]}` | —（查看类） |

### 4.3 集群变更操作（仅管理员）

| 编号 | 需求 | 主流程与规则 | 审计 |
|------|------|-------------|------|
| FR-07 | Deployment 扩缩容 | `POST /k8s/deployment/scale {namespace,name,replicas}`：校验 namespace/name；replicas 必填且 0~100（缺失/越界 → K8S_004 data.reason）；对 `deployments/{name}/scale` 发 merge-patch 设置副本数；成功返回 `{namespace,name,replicas}` | 记审计（k8s_scale：成功记 success；执行阶段失败记 failure+error；前置参数校验拒绝不记） |
| FR-08 | Deployment 滚动重启 | `POST /k8s/deployment/restart {namespace,name}`：校验 namespace/name；对 Deployment 发 strategic-merge-patch，向 `spec.template.metadata.annotations` 写入 `kubectl.kubernetes.io/restartedAt` = 当前 UTC RFC3339 时间；成功返回 `{namespace,name,restartedAt}` | 记审计（k8s_restart：成功记 success；执行阶段失败记 failure+error；前置参数校验拒绝不记） |
| FR-09 | Pod 删除 | `POST /k8s/pod/delete {namespace,name}`：校验 namespace/name；DELETE 指定 Pod；成功返回 `{namespace,name,deleted:true}`；Pod 不存在 → K8S_005；集群其他错误 → K8S_003 | 记审计（k8s_pod_delete：成功记 success；执行阶段失败记 failure+error；参数校验拒绝与加载配置失败不记） |

## 第五部分：业务规则汇总

| 编号 | 规则 | 来源 |
|------|------|------|
| R-08 | 集群访问全部经官方客户端/HTTP 请求构造，不经 shell 拼接命令；参数校验白名单 | 全局技术规约 |
| R-09 | 面板自身零遥测；仅向管理员配置/本机 kubeconfig 指定的集群地址发起请求（用户主动接管） | 全局原则 |
| R-K8S-01 | 命名空间名须匹配 `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` 且 ≤63 字符；资源名须匹配 DNS 子域 `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` 且 ≤253 字符 | 代码 `service.go:24-35,514-526` |
| R-K8S-02 | kubeconfig 大小 ≤256KB；拒绝本地证书文件路径与 exec/auth-provider 认证；server 不带内嵌凭据；拒绝 `..` 路径 | `kubeconfig.go:55-182`、`client.go:38-48` |
| R-K8S-03 | 集群 API 客户端超时 20s、不跟随重定向、响应体上限 1 MiB、TLS 最小 1.2 | `client.go:17-36,70-77` |
| R-K8S-04 | 变更操作审计口径（**B5 Gate 1 W-09 以代码为准订正**）：**执行阶段失败记审计（failure + error）；参数/解析校验拒绝与 save/clear 失败不记；查看类不记**——Scale/Restart/DeletePod 的集群调用失败（含非 2xx）记 failure+error；namespace/name/replicas 等前置参数校验拒绝、save 的 kubeconfig 解析/加密/写库失败、clear 的删库失败、加载/解密配置失败均直接返回不记审计 | `service.go:178-204, 319-413` |
| R-K8S-05 | 保存的 kubeconfig 加密存储（AES-256-GCM，密钥 `k8s-cred.key` 0600 原子写入），接口与日志均不回显 | `vault.go`、`service.go:42-48` |

## 第六部分：状态流转（T2）

无面板侧状态机：集群/Deployment/Pod 状态均为集群实况投影（只读快照，不落库、不流转）；`k8s_kubeconfig` 为单行配置（保存/清除为幂等覆盖/删除操作，无状态字段）。变更动作（扩缩容/重启/删 Pod）为单次请求即时执行，无异步任务、无任务台账。**辨析**：kubeconfig 来源（none → stored / file）为读取判定结果而非状态机。

## 第七部分：查询与导出需求（T4/T5）

| 项 | 口径 |
|----|------|
| 列表查询 | 命名空间列表无筛选（全量，按名排序）；Deployment 列表与 Pod 列表唯一查询参数 `namespace`（必填）；Pod 日志查询参数 `namespace`、`name` 必填、`tail` 可选（缺省 200，1~2000） |
| 分页 | 无分页（返回集群该命名空间全部条目，按名称升序） |
| 导出 | 无导出（日志与清单仅页面查看） |

## 第八部分：非功能性要求与异常场景

| 场景 | 处理 |
|------|------|
| 未配置 kubeconfig（无保存内容且本机无文件） | status 返回 `{configured:false, source:"none"}`（code=0）；其余业务接口返回 K8S_001（或页面按未配置态引导） |
| 粘贴的 kubeconfig 为空/超 256KB/非 YAML/无 current-context/集群或用户缺失 | K8S_002 data.reason 说明具体原因，不保存 |
| kubeconfig 使用本地证书文件路径或 exec/auth-provider | K8S_002 data.reason 说明面板只支持内联 data 或 token |
| 已保存内容无法解密或损坏 | K8S_002 data.reason；不回显密文 |
| 连不上集群 / 集群返回非 2xx / 响应无法解析 / 超过 1 MiB | K8S_003 data.reason（可含 status；响应体截断）；集群 404 → K8S_005 |
| 命名空间或资源名非法 | K8S_004 data.reason（「命名空间名称不合法」/「资源名称不合法」），不发起集群请求 |
| tail 非数字或越界、replicas 缺失/越界 | K8S_004 data.reason（「日志行数须在 1 到 2000 之间」/「副本数须在 0 到 100 之间」） |
| Pod 已不存在（删除/查看日志） | 集群 404 → K8S_005 data.reason |
| 面板重启 | 内存态无（kubeconfig 密文落库、密钥落盘）；无在途任务 |
| 只读用户/自定义角色越界 | 权限守卫（k8s.view / k8s.manage）拒绝 AUTH_008 |
| 集群响应并非预期 JSON | K8S_003 data.reason「集群返回的内容无法解析」 |

**N2 异常分支计数**：12 个（上表除「面板重启」「只读越界」外的异常分支）。**N3 业务规则**：R-08/R-09 + R-K8S-01~05 共 7 条。**N4 历史需求**：无面板侧历史台账（审计日志由 account-auth 承载）。

## 第九部分：假设与待对齐项

| # | 事项 | 状态 |
|---|------|------|
| 1 | 本模块无 D0 澄清轮（v0.8.0 直接落码）；PRD/API/PageSpec 由 B5 文档同步按已发布代码补建 | 已登记（B5） |
| 2 | 审计动作码 `k8s_config_save / k8s_config_clear / k8s_scale / k8s_restart / k8s_pod_delete` 已登记 api-account-auth.md §3.4 审计字典（前端 AUDIT_ACTION_TEXT 已同步） | 已登记（2026-12-21 B5 Gate 1 订正，W-02） |
| 3 | domain-model.md 已补登 k8s-mgmt 域与 k8s_kubeconfig 单行配置实体（迁移 033） | 已登记（domain-model v1.37，2026-12-21 B5 Gate 1 订正，W-10） |
| 4 | D1 三文档（BA/AA/FL）未建 k8s-mgmt 条目（本批范围只到 PRD/API/PageSpec） | 顺延（用户 2026-12-21 裁定：三份 D1 留后续轮） |
| 5 | 本模块目标为单个集群（粘贴内容与本机文件二选一）；多集群不在范围 | 已声明（OUT-3） |

## 附录：PRD 完备性检查报告

### 第一层：通用必检项 G1-G5

| # | 检查项 | 结果 | 说明 |
|---|--------|------|------|
| G1 | 业务目标 | ✅ | 第一部分：解决什么、为谁、约束（接管不安装/最小动作集/安全不回显） |
| G2 | 功能范围 | ✅ | 第二部分：IN 10 项（与 10 接口一一对应）/ OUT 7 项（均有归属） |
| G3 | 角色定义 | ✅ | 第三部分：admin / readonly 两角色 + 权限键 + 负空间 |
| G4 | 领域对象 | ✅ | 第六部分与第九部分：无聚合根/无状态机；k8s_kubeconfig 单行配置实体（迁移 033；domain-model v1.37 已补登 k8s-mgmt 域与 k8s_kubeconfig） |
| G5 | 非功能与异常 | ✅ | 第八部分 12 个异常分支 + 安全规则（R-K8S-02~05） |

### 第二层：按类型必检项 T

| # | 检查项 | 结果 | 说明 |
|---|--------|------|------|
| T1 | 业务字段 | ✅ 适用 | FR-01~09 列明请求/响应字段与校验 |
| T1a | 台账/配置字段 | ✅ 适用 | k8s_kubeconfig：id/cipher/updated_at（单行 CHECK id=1） |
| T2 | 状态流转 | ➖ N/A | 第六部分辨析：无状态机 |
| T4 | 查询筛选 | ✅ 适用 | 第七部分：namespace / name / tail 参数 |
| T5 | 导出 | ➖ N/A | 无导出接口 |
| T6 | 对接系统 | ✅ 适用 | Kubernetes API（经 kubeconfig 指定的 server；用户主动接管，R-09 例外语义） |
| T7 | 数据映射 | ✅ 适用 | 集群 JSON → 本模块 DTO（namespace/deployment/pod/log 字段映射见 API 4.2~4.3） |
| T8 | 幂等 | ✅ 适用 | 保存/清除为幂等覆盖/删除；scale 重复提交结果一致；delete pod 二次调用 404 → K8S_005 如实 |
| T9 | 输入输出规格 | ✅ 适用 | API 3.4 错误码与各接口 DTO |

### 第三层：加分项 N1-N4

| # | 检查项 | 结果 | 说明 |
|---|--------|------|------|
| N1 | 非功能性要求 | ✅ | 超时 20s / 响应 1 MiB / kubeconfig 256KB / tail 2000 / replicas 100 已锁定（代码常量） |
| N2 | 异常场景 | ✅ | 12 个异常分支（第八部分） |
| N3 | 业务规则细节 | ✅ | 7 条规则（第五部分） |
| N4 | 历史需求 | ✅ | 无面板侧历史台账，审计归 account-auth（已声明） |

### 检查结论

```
## PRD 完备性检查 — 通过（v1.0 首次建档，2026-12-21）

功能类型：配置型 + 外部资源投影（工具类）混合
检查项：G 5/5 通过；T 适用 6/6 通过（T2/T5 N/A 有据）；N 4/4

可进入 API 设计阶段（D3，本技能 d3-api.md）
```

**本次变更影响范围**：

| 影响维度 | 内容 |
|---------|------|
| 领域模型 | 无聚合根/无状态机；k8s_kubeconfig 单行配置实体（迁移 033 已落码，B5 文档补登；domain-model v1.37 已补登） |
| 已有接口 | 无（首次建档） |
| 新增接口 | 10 个 HTTP 接口：GET /k8s/status、/k8s/namespace/list、/k8s/deployment/list、/k8s/pod/list、/k8s/pod/logs；POST /k8s/config/save、/k8s/config/clear、/k8s/deployment/scale、/k8s/deployment/restart、/k8s/pod/delete |
| 状态流转 | 无状态机（集群实况投影 + 单行配置） |
| 角色权限 | 读 GET 两角色（k8s.view）；写 POST admin（k8s.manage） |
| 跨模块 | 消费 account-auth 会话/权限/审计；消费 Kubernetes API（外部集群）；无对外 OHS 契约 |
| 错误码/审计 | 错误码 K8S_001~005；审计动作码 5 个（k8s_config_save / k8s_config_clear / k8s_scale / k8s_restart / k8s_pod_delete，已登记 api-account-auth.md §3.4 字典，前端 AUDIT_ACTION_TEXT 已同步） |

## 更新记录

| 版本 | 日期 | 更新说明 |
|------|------|---------|
| v1.0 | 2026-12-21 | 首次生成（B5 文档同步轮）：依据 v0.8.0 已发布代码与 CHANGELOG 补齐 k8s-mgmt PRD——IN 10 项 / OUT 7 项 / FR-01~09 / 规则 7 条 / 异常分支 12 个 / 5 个审计动作码 / 待复核 4 项；无新增设计默认；完备性检查通过（G 5/5、T 适用 6/6、N 4/4） |
| v1.0（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：①**W-09**——以代码 `service/k8smgmt/service.go` 为准修订审计失败语义：执行阶段失败记审计（failure + error）；参数/解析校验拒绝与 save/clear 失败不记；查看类不记（R-K8S-04 / FR-02 / FR-07~09）；②**W-02**——审计动作码 5 码已登记 api-account-auth.md §3.4 字典（前端 AUDIT_ACTION_TEXT 已同步）（待复核-2 / 影响范围表）；③**W-10**——待复核-3 改「domain-model v1.37 已补登 k8s-mgmt 域与 k8s_kubeconfig」、待复核-4 D1 三文档顺延后续轮（用户裁定）；附录 G4 / 影响范围表 domain-model 注记同步 | 第五部分 / 第四部分 / 第九部分 / 附录 / 更新记录 |
