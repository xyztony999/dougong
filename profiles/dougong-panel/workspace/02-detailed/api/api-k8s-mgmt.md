# 斗拱面板 Kubernetes 管理（k8s-mgmt）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 稳定（B5 文档同步首次建档——v0.8.0 已发布能力对齐；代码已落码，无新增设计默认） |
| 最后更新 | 2026-12-21（v1.0 首次生成：按 `backend/internal/api/k8smgmt/module.go`、`backend/internal/service/k8smgmt/*`、迁移 033 与 `api-account-auth.md` v2.12 权限目录补齐 k8s-mgmt API 设计；**2026-12-21 Gate 1 订正（不升版本，B5 文档同步）**：W-09 以代码为准修订审计失败语义（D-07 / 3.4 审计码段 / 4.1.4 save·clear／4.2.4 scale·restart·pod delete／5.1）；W-02 审计码已登记字典注记；更新记录 +Gate 1 订正行） |
| 输入 | prd-k8s-mgmt.md **v1.0**、迁移 `033_k8s_kubeconfig.sql`、`backend/internal/service/k8smgmt/{service,kubeconfig,client,vault,errors}.go`、`backend/internal/api/k8smgmt/module.go`、`frontend/src/api/k8s.ts`、`api-account-auth.md` v2.12 §C/§D（k8s.view / k8s.manage） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3）；认证=HttpOnly Cookie 会话（复用 account-auth）；鉴权=权限键 `k8s.view` / `k8s.manage`（account-auth v2.12 §D）；路径三段式 `/k8s/{resource}/{action}`、读 GET / 写 POST；持久化=单表 `k8s_kubeconfig`（迁移 033）+ 面板数据目录密钥文件 `k8s-cred.key` |

## 1. 模块设计概述

### 1.1 业务背景及目标

Kubernetes 管理是斗拱面板 v0.8.0 新增的集群接管模块：对**本机已有 Kubernetes 集群**提供只读观测（命名空间 / Deployment / Pod / Pod 日志）与三项管理员操作（扩副本、滚动重启、删 Pod）。不安装集群、不应用任意 YAML、不做多集群；集群凭据来自管理员粘贴的 kubeconfig（加密落库、永不回显）或本机默认 kubeconfig 文件（`~/.kube/config`、`/root/.kube/config`）。服务对象：内置管理员（admin）可查可改；只读用户（readonly）只查；自定义角色按权限键 `k8s.view` / `k8s.manage` 判定。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | 连接状态查询（不回显凭据）、kubeconfig 粘贴保存/清除（加密入库）、命名空间列表、Deployment 列表、Pod 列表、Pod 日志尾部、Deployment 扩缩容、Deployment 滚动重启、Pod 删除 |
| 本模块不做（接口边界） | ① 安装集群/初始化控制面；② 任意 YAML 下发与资源 CRUD（仅三个预置变更动作）；③ 多集群管理/切换；④ 容器 exec、端口转发、事件/节点/PVC/Service 视图；⑤ exec/auth-provider 认证与本机证书文件路径读取（K8S_002 拒绝并说明）；⑥ kubeconfig 明文回显/下载；⑦ 集群 RBAC 管理 |
| 与存储的关系 | SQLite 单表 `k8s_kubeconfig`（id=1 单行：cipher TEXT、updated_at DATETIME；迁移 033）存加密后的 kubeconfig；密钥文件 `{面板数据目录}/k8s-cred.key`（32 字节随机密钥，0600 原子写入）；集群资源全部为实时查询投影，不落库；变更审计经 account-auth AuditService.Record |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | **凭据载体=「粘贴密文优先，本机文件兜底」**：`k8s_kubeconfig` 有行 → 解密读取（source=stored）；无行 → 依次读 `$HOME/.kube/config`、`/root/.kube/config`（source=file）；都没有 → `{configured:false, source:"none"}` | 既有集群常已有本机 kubeconfig（零配置可用）；无本机文件或文件在别处时由管理员粘贴一次即可；清除已保存内容即回到本机文件 |
| D-02 | **kubeconfig 加密与不回显**：AES-256-GCM（随机 12 字节 nonce，密文含 nonce 前缀 base64 编码）；密钥文件 `k8s-cred.key` 32 字节、权限 0600、临时文件+rename 原子写；任何响应只返回 `{configured, source, server, context}` | kubeconfig 可含集群客户端私钥/令牌；遵循项目「凭据密文、不回显」底线（同 db-cred.key / backup-s3.key / dbtool-cred.key 同构） |
| D-03 | **kubeconfig 解析只接受内联凭据**：YAML ≤256KB；current-context 缺失但仅一个上下文时取其名；集群 `server` 须为 http/https 且不带账号密码；CA 仅 `certificate-authority-data`（base64 PEM）；用户仅 `token` 或 `client-certificate-data`+`client-key-data` 成对（X509KeyPair 校验匹配）；`exec` / `auth-provider` 与本地证书文件路径一律 K8S_002 data.reason 拒绝 | 面板进程不应落盘/读取任意本机密钥文件、不执行插件命令；拒绝原因对用户可见便于替换 kubeconfig |
| D-04 | **集群 HTTP 客户端安全约束**：TLS 最小 1.2；超时 20s；不跟随重定向（ErrUseLastResponse）；响应体读取上限 1 MiB（超长截断）；请求路径须以 `/` 开头且不含 `..`；Authorization Bearer 仅在 token 非空时携带 | 单机运维面板对接集群 API 的最小攻击面；防止恶意集群响应拖垮内存或诱导重定向 |
| D-05 | **参数白名单校验（R-K8S-01）**：namespace 须匹配 DNS 标签 `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` 且 ≤63；资源名须匹配 DNS 子域 `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` 且 ≤253；tail 1~2000（缺省 200）；replicas 0~100（必填）；均以 K8S_004 data.reason 拒绝 | 拒绝前不发起任何集群请求；错误语义集中 |
| D-06 | **变更动作=三项预置最小集**：scale（merge-patch `/scale` 子资源）、restart（strategic-merge-patch 写 `kubectl.kubernetes.io/restartedAt` 注解）、pod delete（DELETE，404→K8S_005）；无异步任务、无台账 | 覆盖最常见的扩缩容/发版重启/重启卡死 Pod 场景；不引入任意 YAML 下发面 |
| D-07 | **审计**：仅变更动作写审计（**执行阶段失败记审计 failure + `error` 错误码；参数/解析校验拒绝与 save/clear 失败不记；查看类不记**——B5 Gate 1 W-09 以代码为准订正）；成功 detail：save={server, context}、clear 无、scale={namespace,name,replicas}、restart={namespace,name,restartedAt}、pod_delete={namespace,name}；object_type 分别 k8s_cluster / k8s_deployment / k8s_pod；object_id 分别为 server / "stored" / `namespace/name`；category=change，source=web | 满足 R-03；查看类不写审计；审计不含 kubeconfig 内容或凭据；Scale/Restart 仅 patch 执行失败记 failure，DeletePod 仅调用/非 2xx 失败记 failure，Save/Clear 仅成功写审计 |
| D-08 | **错误码 K8S_001~005**（模块首次建档定稿）：001 NO_KUBECONFIG / 002 BAD_KUBECONFIG / 003 CLUSTER_API_FAILED / 004 INVALID_PARAM / 005 RESOURCE_NOT_FOUND；集群非 2xx 中 404→K8S_005，其余→K8S_003（data.status + data.reason 截断 240 字符）；连不上/读响应失败/非 JSON→K8S_003 data.reason | 与既有代码 `service/k8smgmt/errors.go` 逐码一致 |
| D-09 | **权限键**：读接口 `k8s.view`；写接口 `k8s.manage` + CSRF；菜单项 key=`k8s`、Permission=`k8s.view`、Path=`/k8s`、Order=830、Visibility 两角色 | 对齐 account-auth v2.12 §D 与 B4 落码（`RequirePerm`） |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|----------------|--------|-------------|
| —（无聚合根：集群资源为外部只读投影） | kubeconfig 配置（单行配置实体，落 `k8s_kubeconfig`；密文+更新时间）；集群资源投影（namespace / deployment / pod / log，实时查询不落库） | — | 无 |

无状态机、无领域事件、无 MQ；无跨模块 OHS 契约（出站仅 account-auth 的会话/权限/审计）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | 全部接口位于 Cookie 会话后（AuthRequired）；权限键 k8s.view / k8s.manage（RequirePerm）；写接口 CSRF（CsrfGuard）；审计 AuditService.Record（R-03，独立写入，失败不影响业务结果） |
| panel-core | 框架 | `/k8s` 路由组挂载；菜单项登记（Key `k8s`、Permission `k8s.view`、Title `Kubernetes`、Order 830） |
| Kubernetes API（外部集群） | 外部系统通道（ACL） | 经 kubeconfig 解析出的 server/token/客户端证书直接 HTTPS/HTTP 调用集群 REST API；用户主动接管语义（R-09 例外）；请求不经过任何代理/插件 |
| 本机文件系统（默认 kubeconfig） | 只读数据源 | 仅读 `$HOME/.kube/config` 与 `/root/.kube/config` 两个固定路径（文件不存在跳过；读取失败 K8S_002） |

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/k8s/{resource}/{action}` 三段式（域=k8s；资源=namespace/deployment/pod/config；动作段 list / logs / save / clear / scale / restart / delete）；**特例**：`GET /k8s/status` 为两段式（域+状态查看，沿 monitoring `/monitoring/alerts` 先例，已发布路径保留） |
| HTTP 方法 | 读=GET（status、namespace/list、deployment/list、pod/list、pod/logs）；写=POST（config/save、config/clear、deployment/scale、deployment/restart、pod/delete） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`；非 0 见 3.4 |
| 时间格式 | ISO-8601 UTC（restartedAt 为 RFC3339 UTC） |
| 认证 | 复用 account-auth HttpOnly Cookie 会话（AuthRequired） |
| CSRF | 全部 POST 须带 `X-CSRF-Token`（CsrfGuard）；GET 豁免 |
| 中间件链 | InitGuard → AuthRequired → RequirePerm（读 `k8s.view`；写 `k8s.manage` + CsrfGuard） |
| 用户类型标注 | 读接口：admin+readonly（权限键 k8s.view，ADR-018 全可看）；写接口：admin（权限键 k8s.manage；readonly 无界面入口 + 越界 AUTH_008） |
| 超时/限制 | 集群请求 20s；响应体 1 MiB；kubeconfig ≤256KB；tail 1~2000；replicas 0~100 |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 | 框架 | AuthRequired / CsrfGuard / RequirePerm 顺序见 3.1；不得自建会话解析与权限判定 |
| account-auth AuditService.Record | OHS | 变更审计经其写入；失败不阻断业务（D-07） |
| panel-core | 框架 | 路由组挂载 `/k8s`；菜单登记（Permission k8s.view） |
| SQLite（k8s_kubeconfig） | 存储 | 单行表（id=1）；读写均为参数化 SQL |
| 面板数据目录（k8s-cred.key） | 本地密钥文件 | 32 字节 AES 密钥，0600；与 SQLite 分离存放 |
| Kubernetes API 集群 | 外部系统通道 | server 来自 kubeconfig；TLS≥1.2、20s 超时、不跟随重定向、响应 ≤1 MiB；状态码映射 D-08 |
| 本机 kubeconfig 文件 | 只读数据源 | 仅 `$HOME/.kube/config` 与 `/root/.kube/config` |

### 3.3 权限模型

角色：admin / readonly（panel_role 固定枚举）；自定义角色按权限键判定；无访客可达面。

**接口权限矩阵**（10 接口）：

| 接口 | admin | readonly | CSRF | 权限键 |
|------|-------|----------|------|--------|
| GET /k8s/status | ✓ | ✓（ADR-018 全可看；不回显凭据） | —（GET） | k8s.view |
| GET /k8s/namespace/list | ✓ | ✓ | —（GET） | k8s.view |
| GET /k8s/deployment/list | ✓ | ✓ | —（GET） | k8s.view |
| GET /k8s/pod/list | ✓ | ✓ | —（GET） | k8s.view |
| GET /k8s/pod/logs | ✓ | ✓（日志属查看类） | —（GET） | k8s.view |
| POST /k8s/config/save | ✓ | ✗（AUTH_008） | ✓ | k8s.manage |
| POST /k8s/config/clear | ✓ | ✗（AUTH_008） | ✓ | k8s.manage |
| POST /k8s/deployment/scale | ✓ | ✗（AUTH_008） | ✓ | k8s.manage |
| POST /k8s/deployment/restart | ✓ | ✗（AUTH_008） | ✓ | k8s.manage |
| POST /k8s/pod/delete | ✓ | ✗（AUTH_008） | ✓ | k8s.manage |

数据权限规则：无行级隔离——集群观测面两角色可见集一致；角色差异仅体现在写接口（admin 专属，k8s.manage）。内置 admin 持有全部权限键、readonly 持 k8s.view（与上表一致）；自定义角色按权限键判定（account-auth v2.12 §D k8s-mgmt 行：读接口 k8s.view，写接口 k8s.manage，菜单项权限 k8s.view）。

### 3.4 公共规范

**错误码**（K8S_ 前缀为本模块新增 5 个；鉴权/CSRF/越界复用 account-auth 码族）：

| code | 标识 | HTTP 语义 | 说明 |
|------|------|----------|------|
| 0 | OK | 成功 | — |
| K8S_001 | NO_KUBECONFIG | 拒绝 | 还没有 kubeconfig：无保存内容且本机默认路径均无文件；`GET /k8s/status` 不返回本码（改返回 `configured:false, source:"none"`），其余业务接口在加载配置时返回 |
| K8S_002 | BAD_KUBECONFIG | 拒绝 | kubeconfig 无法使用——data.reason 具体原因：内容是空的 / 内容超过 256KB / 不是合法的 YAML / 没有 current-context 或找不到上下文 / 找不到集群地址 / 找不到用户凭据 / 须用 certificate-authority-data（不读本机证书文件路径）/ 须用 client-certificate-data 或 token / 客户端证书与私钥未成对·无法解析·不匹配 / 不支持命令或插件登录 / server 须为 http 或 https 且不带账号 / 读取本机 kubeconfig 失败 / 已保存的 kubeconfig 无法解密 |
| K8S_003 | CLUSTER_API_FAILED | 操作失败 | 集群请求失败——data.reason：连不上集群 / 读取集群响应失败 / 无法发起请求 / 请求路径不合法 / 集群返回的内容无法解析；集群返回非 2xx（非 404）时 data={status: HTTP 状态码, reason: 响应体截断至 240 字符或状态文本} |
| K8S_004 | INVALID_PARAM | 参数错误 | 参数不合法——data.reason：命名空间名称不合法 / 资源名称不合法 / 日志行数须在 1 到 2000 之间 / 副本数须在 0 到 100 之间 / 请求格式不正确（body 绑定失败） |
| K8S_005 | RESOURCE_NOT_FOUND | 拒绝 | 资源不存在——集群返回 404（Pod/Deployment/命名空间不存在等）；data.reason 为响应体截断或状态文本 |
| AUTH_001/002 | （复用） | 401 | 未登录/会话过期 |
| AUTH_003 | （复用） | 403 | CSRF 校验失败（POST） |
| AUTH_008 | （复用） | 403 | 权限不足（无 k8s.view / k8s.manage） |

**枚举**（引用，无新增池条目）：panel_role（admin / readonly）；audit_action / audit_result（account-auth 定稿）；本模块无业务枚举（source 取值 none / stored / file 为编译期常量，不入池）。

**业务常量**：

| 常量 | 值 | 说明 |
|------|-----|------|
| K8S_KUBECONFIG_MAX_BYTES | 256 KiB | 粘贴 kubeconfig 大小上限（超出 K8S_002） |
| K8S_CLIENT_TIMEOUT | 20s | 集群 HTTP 请求超时（`client.go:28`） |
| K8S_MAX_API_BODY | 1 MiB | 集群响应体读取上限（超出截断，`client.go:17,70-77`） |
| K8S_TLS_MIN_VERSION | TLS 1.2 | 集群连接最小 TLS 版本（`client.go:20`） |
| K8S_DEFAULT_TAIL / MAX_TAIL | 200 / 2000 | Pod 日志默认行数 / 上限（`service.go:33-34`） |
| K8S_MAX_REPLICAS | 100 | Deployment 副本数上限（最小 0，`service.go:31`） |
| K8S_KEY_FILE | `k8s-cred.key` | 面板数据目录下 32 字节密钥文件（0600，`vault.go:13`） |
| K8S_NAMESPACE_RE / NAME_RE | DNS 标签 ≤63 / DNS 子域 ≤253 | 命名空间与资源名校验（`service.go:25-28`） |
| K8S_KUBECONFIG_FILES | `$HOME/.kube/config`、`/root/.kube/config` | 本机默认 kubeconfig 搜索路径（顺序） |

**审计动作码**（非枚举池条目，category=change）：`k8s_config_save`（object_type=k8s_cluster，object_id=server，detail={server, context}）、`k8s_config_clear`（object_type=k8s_cluster，object_id="stored"）、`k8s_scale`（object_type=k8s_deployment，object_id=`namespace/name`，detail={namespace, name, replicas}）、`k8s_restart`（object_type=k8s_deployment，object_id=`namespace/name`，detail={namespace, name, restartedAt}）、`k8s_pod_delete`（object_type=k8s_pod，object_id=`namespace/name`，detail={namespace, name}）；执行阶段失败记审计（failure + `error` 错误码符号）；参数/解析校验拒绝与 save/clear 失败不记；查看类不记（B5 Gate 1 W-09 以代码为准）。**已登记 api-account-auth.md §3.4 字典（前端 AUDIT_ACTION_TEXT 已同步）。**

**配置项**：无（无新增配置键；全部限制为编译期常量）。

## 4. 领域对象与服务详细设计

### 4.1 kubeconfig 配置（单行配置实体，落 k8s_kubeconfig）

#### 4.1.1 领域模型

**表结构组合**：`k8s_kubeconfig` 单行表（迁移 033）。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | INTEGER | PK CHECK(id=1) | 单例 |
| cipher | TEXT | NOT NULL | kubeconfig 密文（base64(nonce‖AES-256-GCM 密文)，密钥 `k8s-cred.key`） |
| updated_at | DATETIME | NOT NULL | 最近保存时间（ISO-8601 UTC） |

**不变量**：
- I-01：`k8s_kubeconfig` 至多一行；保存先 UPDATE，未命中行再 INSERT（单连接下顺序执行）。
- I-02：密文可逆性依赖 `k8s-cred.key`（32 字节）；解密失败 → K8S_002（不泄露密文、不静默回退到本机文件）。
- I-03：`GET /k8s/status` 与所有业务接口响应不包含 kubeconfig 正文、CA 证书、客户端私钥或 token。

#### 4.1.2 状态模型

无状态机：单行配置的覆盖写/删除（D-01 的 source 判定为读时派生结论）。

#### 4.1.3 子流程设计

无（保存/清除为单动作同步执行）。

#### 4.1.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /k8s/status | GET | admin+readonly | 集群连接状态（不含凭据） |
| /k8s/config/save | POST | admin | 校验并加密保存粘贴的 kubeconfig |
| /k8s/config/clear | POST | admin | 删除已保存内容，回退读取本机文件 |

**接口详情**：

- **GET /k8s/status**：无参。处理：读 `k8s_kubeconfig WHERE id=1` → 有则解密并解析（source=stored）；无则按顺序读本机默认文件（source=file）；均无 → `{configured:false, source:"none"}`。响应 data=`{configured:boolean, source:"none"|"stored"|"file", server:string, context:string}`（未配置时 server/context 为空串）。不返回任何凭据。审计：—。错误：K8S_002（已保存密文无法解密/解析，或本机文件读取失败/解析失败）。
- **POST /k8s/config/save**：req `{kubeconfig:string}`（body 绑定失败 → AUTH_012 / 本模块以 K8S_004「请求格式不正确」兜底）。校验（解析规则 D-03）：非空、≤256KB、YAML 合法、上下文可定位、集群 server 合法、CA 内联、用户凭据为 token 或内联证书对；失败 K8S_002 data.reason。执行：加密 → UPSERT `k8s_kubeconfig` → 审计 k8s_config_save（detail={server, context}）。响应 data=`{configured:true, source:"stored", server, context}`（不回显 kubeconfig）。审计：k8s_config_save（仅成功写审计；解析/校验拒绝与加密/写库失败不记，B5 Gate 1 W-09）。
- **POST /k8s/config/clear**：无 req。执行：`DELETE FROM k8s_kubeconfig WHERE id=1` → 审计 k8s_config_clear → 返回当前 Status（可能变为 source=file 或 none）。响应 data=同 status 形状。审计：k8s_config_clear（仅成功写审计；删库失败不记，B5 Gate 1 W-09）。

**凭据加载规则（所有业务接口共用）**：`load()`——有保存行 → 解密解析（source=stored）；否则遍历默认文件候选（存在则解析，source=file）；都没有 → K8S_001。解析后的连接参数（server/token/CA/客户端证书）仅在内存中使用，不进入响应与日志。

#### 4.1.5 领域事件与集成

无 MQ、无领域事件。仓储：`k8s_kubeconfig` 直接 SQL（SELECT cipher / UPDATE / INSERT）。出站：AuditService.Record。

### 4.2 集群资源投影与操作（namespace / deployment / pod / log）

#### 4.2.1 领域模型

无表、无持久化；每次请求实时查询集群 REST API 并映射为 DTO：

| 对象 | 集群来源路径 | 响应字段 |
|------|-------------|---------|
| NamespaceItem | `GET /api/v1/namespaces` | `[]NameListItem{name, status}`（status=namespace.status.phase） |
| DeploymentItem | `GET /apis/apps/v1/namespaces/{namespace}/deployments` | `[]DeploymentItem{name, namespace, replicas(int，缺省1), ready(int=status.readyReplicas), image(容器镜像以 ", " 连接)}` |
| PodItem | `GET /api/v1/namespaces/{namespace}/pods` | `[]PodItem{name, namespace, phase, ready:"ready/total", node, restarts(int=各容器 restartCount 之和)}` |
| LogTail | `GET /api/v1/namespaces/{namespace}/pods/{name}/log?tailLines={tail}` | `{namespace, name, lines:string[]}`（CRLF 归一、按 \n 切分、去末尾空行） |

#### 4.2.2 状态模型

无面板侧状态机（集群实况投影）。集群对象自身状态原样透传（Pod phase、namespace phase、ready 等）。

#### 4.2.3 子流程设计

无。

#### 4.2.4 接口设计

| 接口 | 方法 | 权限 | 说明 |
|------|------|------|------|
| /k8s/namespace/list | GET | admin+readonly | 命名空间列表（按 name 升序） |
| /k8s/deployment/list | GET | admin+readonly | Deployment 列表（query namespace） |
| /k8s/pod/list | GET | admin+readonly | Pod 列表（query namespace） |
| /k8s/pod/logs | GET | admin+readonly | Pod 日志尾部（query namespace, name, tail?） |
| /k8s/deployment/scale | POST | admin | 调整副本数（req namespace, name, replicas） |
| /k8s/deployment/restart | POST | admin | 滚动重启（req namespace, name） |
| /k8s/pod/delete | POST | admin | 删除 Pod（req namespace, name） |

**接口详情**（写接口隐含 CSRF 与 k8s.manage；错误码按 3.4）：

- **GET /k8s/namespace/list**：无参。响应 data=`{items:[{name, status}]}`（按 name 升序；空 name 条目跳过；空列表为 `[]`）。审计：—。
- **GET /k8s/deployment/list**：query `{namespace}`（必填，DNS 标签 ≤63，非法 → K8S_004）。响应 data=`{items:[{name, namespace, replicas, ready, image}]}`（按 name 升序）。审计：—。
- **GET /k8s/pod/list**：query `{namespace}`（必填，校验同上）。响应 data=`{items:[{name, namespace, phase, ready, node, restarts}]}`（按 name 升序）。审计：—。
- **GET /k8s/pod/logs**：query `{namespace, name, tail?}`。校验：namespace / name；tail 缺省 200，须为整数且 1~2000（非数字或越界 → K8S_004 data.reason「日志行数须在 1 到 2000 之间」）。处理：请求集群 pod log（tailLines）；CRLF→LF、按行切分、去除末尾空行。响应 data=`{namespace, name, lines:[string]}`（无日志为 `[]`）。审计：—。
- **POST /k8s/deployment/scale**：req `{namespace, name, replicas}`。校验：namespace/name → K8S_004；replicas 必填且 0~100（缺失/越界 → K8S_004 data.reason「副本数须在 0 到 100 之间」）。执行：PATCH `/apis/apps/v1/namespaces/{ns}/deployments/{name}/scale`（Content-Type `application/merge-patch+json`，body `{"spec":{"replicas":N}}`）→ 审计 k8s_scale（成功 detail={namespace,name,replicas}；执行阶段失败〔含非 2xx〕记 failure + error；前置参数校验拒绝不记，B5 Gate 1 W-09）。响应 data=`{namespace, name, replicas}`。
- **POST /k8s/deployment/restart**：req `{namespace, name}`。校验 namespace/name。执行：PATCH Deployment（Content-Type `application/strategic-merge-patch+json`，body `{"spec":{"template":{"metadata":{"annotations":{"kubectl.kubernetes.io/restartedAt":"<now RFC3339 UTC>"}}}}}`）→ 审计 k8s_restart（成功 detail 含 restartedAt；执行阶段失败记 failure + error；前置参数校验拒绝不记，B5 Gate 1 W-09）。响应 data=`{namespace, name, restartedAt}`。
- **POST /k8s/pod/delete**：req `{namespace, name}`。校验 namespace/name。执行：DELETE `/api/v1/namespaces/{ns}/pods/{name}`；2xx → 审计 k8s_pod_delete 成功；404 → K8S_005（审计 failure error=K8S_005）；其他 → K8S_003（审计 failure error=K8S_003）；参数校验拒绝与加载配置失败不记审计（B5 Gate 1 W-09）。响应 data=`{namespace, name, deleted:true}`。

#### 4.2.5 领域事件与集成

无 MQ、无领域事件。外部通道：`cfg.call(ctx, method, path, contentType, body)`（构造相对 server 的请求、Bearer token、20s 超时、不跟随重定向、1MiB 截断、状态码映射 3.4）；`statusErr(code, body)`（404→K8S_005，其余→K8S_003）。无对外 OHS 契约。

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP 接口）

| 服务（接口） | 消费方 | 契约要点 |
|-------------|--------|---------|
| GET /k8s/status | 前端 K8s 页（两角色） | 连接状态（configured/source/server/context），不含凭据；未配置返回 code=0 |
| POST /k8s/config/save · /k8s/config/clear | 前端 K8s 页（admin） | 粘贴保存（加密入库不回显）/ 清除回退本机文件；审计 k8s_config_save·clear |
| GET /k8s/namespace/list | 前端 K8s 页（两角色） | 命名空间清单（name/status，按名排序） |
| GET /k8s/deployment/list · /k8s/pod/list | 前端 K8s 页（两角色） | 指定命名空间的 Deployment / Pod 投影（按名排序） |
| GET /k8s/pod/logs | 前端 K8s 页日志 Drawer（两角色） | Pod 日志尾部（tail 缺省 200，1~2000） |
| POST /k8s/deployment/scale · /deployment/restart · /pod/delete | 前端 K8s 页（admin） | 三项预置变更（副本 0~100 / 滚动重启注解 / 删 Pod）；审计：执行阶段失败亦记（failure+error），参数校验拒绝不记 |
| 中间件 AuthRequired / CsrfGuard / RequirePerm | （复用） | account-auth 提供（k8s.view / k8s.manage） |
| AuditService.Record | （出站调用） | 变更审计写入（R-03） |

本模块无对外 OHS 服务契约；无其他模块 HTTP 消费方。

### 5.2 SQL 清单

| # | SQL | 场景 |
|---|-----|------|
| 1 | SELECT cipher FROM k8s_kubeconfig WHERE id = 1 | 读取已保存 kubeconfig 密文（status / 业务请求加载） |
| 2 | UPDATE k8s_kubeconfig SET cipher = ?, updated_at = ? WHERE id = 1 | 覆盖保存密文（受影响行数 >0 即完成） |
| 3 | INSERT INTO k8s_kubeconfig(id, cipher, updated_at) VALUES (1, ?, ?) | 首次保存（UPDATE 未命中时） |
| 4 | DELETE FROM k8s_kubeconfig WHERE id = 1 | 清除已保存内容 |

### 5.3 DDL

```sql
-- 033_k8s_kubeconfig.sql（迁移 033，v0.8.0 已落码）——Kubernetes 接管：管理员粘贴的 kubeconfig 密文。
-- 单行（id 恒为 1）。明文不入库；接口不回显。未粘贴时读本机默认文件，不写此表。
CREATE TABLE IF NOT EXISTS k8s_kubeconfig (
  id         INTEGER  PRIMARY KEY CHECK (id = 1),
  cipher     TEXT     NOT NULL,
  updated_at DATETIME NOT NULL
);
```

升级测试要求：全新安装后表存在且为空；保存→读取→清除→再保存幂等；既有库升级不破坏其他表。

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.0 | 2026-12-21 | initial | 首次生成（B5 文档同步轮，按 v0.8.0 已发布代码与迁移 033 建档）：10 个 HTTP 接口（读 5 两角色 + 写 5 admin+CSRF）；1 表 DDL（k8s_kubeconfig）；5 错误码 K8S_001~005；5 审计动作码；9 项设计决策 D-01~D-09；无新增枚举；权限键 k8s.view / k8s.manage；M1~M5 自检通过；无旧版对比 |
| v1.0（Gate 1 订正，不升版本；B5 文档同步） | 2026-12-21 | rule_changed（文档口径订正） | **Gate 1 订正（05-reports/gate1-v081-B5-2026-12-20.md，用户裁定 2026-12-21）**：①**W-09**——以代码 `service/k8smgmt/service.go` 为准修订审计失败语义：执行阶段失败记审计（failure + error）；参数/解析校验拒绝与 save/clear 失败不记；查看类不记（D-07 / 3.4 审计码段 / 4.1.4 save·clear / 4.2.4 scale·restart·pod delete / 5.1）；②**W-02**——5 个审计动作码已登记 api-account-auth.md §3.4 字典（前端 AUDIT_ACTION_TEXT 已同步）（3.4 注记）；头部最后更新同步；零接口 / 零错误码 / 零 DDL / 零枚举变更 | 1.3（D-07）/ 3.4 / 4.1.4 / 4.2.4 / 5.1 / 头部 |

### 6.2 变更类型词汇表

| 变更类型 | 含义 | 需要目标节号 |
|---------|------|------------|
| `initial` | 首次生成 | 否 |
| `structural` | 章节增删/重组 | 否 |
| `table_added` / `table_changed` | 新增/变更数据表 | 是 |
| `field_added` / `field_changed` / `field_removed` | 字段增删改 | 是 |
| `enum_added` / `enum_value_added` / `enum_value_changed` | 枚举增删改 | 是 |
| `interface_added` / `interface_changed` / `interface_removed` | 接口增删改 | 是 |
| `state_added` / `state_changed` / `flow_added` / `flow_changed` | 状态/流转增删改 | 是 |
| `rule_added` / `rule_changed` | 规则增删改 | 是 |
| `event_added` / `event_changed` | 领域事件增删改 | 是 |

### 6.3 版本号规则

语义化版本：vMAJOR.MINOR——结构/接口增删改升 MAJOR；字段/枚举/规则微调升 MINOR；本文档随模块迭代在 6.1 追加行。

### M1~M5 机械自检

| # | 检查 | 结果 | 说明 |
|---|------|------|------|
| M1 | 章节结构完整 | ✅ | 1.x / 3.x / 4.x / 5.x / 6.x 齐备（无聚合根，第 2 章按判定省略；4.x 按配置实体与资源投影组织） |
| M2 | 接口路径三段式 | ✅（9/10 三段式 + 1 两段特例） | 9 条为 `/k8s/{resource}/{action}` 三段式；`GET /k8s/status` 为两段特例（已发布路径保留，已在 3.1 登记） |
| M3 | 枚举引用有定义 | ✅ | panel_role / audit_action / audit_result 引用 account-auth 定稿；无新增池条目（source 为编译期常量） |
| M4 | 无占位符残留 | ✅ | 本文件无 TODO/TBD/占位符 |
| M5 | 版本头与变更记录 | ✅ | 版本 v1.0；6.1 含 v1.0 行；6.2/6.3 在位 |
