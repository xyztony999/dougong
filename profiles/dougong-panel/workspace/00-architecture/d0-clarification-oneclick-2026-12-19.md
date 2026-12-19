# D0 需求澄清：一键部署应用目录（宝塔式应用/框架一键部署）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-19 |
| 模块 | app-mgmt（增强；接口收进既有 `/app` 前缀下的 `/app/deploy/*` 子资源，仍三段式；页面/菜单沿用 `/deploy`「一键部署」） |
| 输入 | 用户 `/pipeline` 参数：「一键部署这个我觉得你理解的不正确，我要的类似宝塔面板那样一键部署应用、框架（例如一键部署 cloudreve wordpress 等）」；入口与 D0 选择题：执行方式=工作流模式、阶段计划=完整增量至 Gate 2、WARN=暂停等确认 |
| 前置事实 | v0.8 的「一键部署」只有 3 个演示模板（请求回显/静态页/文字回显，`service/appmgmt/quickdeploy`，无完整设计文档）；`prd-app-mgmt.md` OUT-3、`business-arch-app-mgmt.md` 边界、docker-mgmt R-12 写明「不做应用商店/一键部署」——本 D0 以用户最新诉求**推翻**该边界中「不做应用目录一键部署」的部分；docker-mgmt「只接管已有容器、不做容器运行时/应用商店宿主机管理」的其余边界不变 |
| 结论 | 做成面板内置应用目录（8 个常用应用/框架，模板随版本编译进二进制）+ 宝塔式部署表单与自动化配套 + 已部署应用管理 |

## 1. 用户 D0 拍板（AskUserQuestion 四问）

| 问题 | 用户选择 |
|------|---------|
| 应用目录/模板来源 | **内置随版本发布**（模板编排 + 参数 + 说明编译进二进制/前端静态；离线可用、零外呼；不访问远端应用商店、不做在线刷新） |
| 首批内置应用 | **常用 8 个**：WordPress、Cloudreve、Halo、Typecho、Alist、Gitea、Wiki.js、Nextcloud |
| 一键部署自动化能力（多选） | **自动建站与反代** + **参数表单与默认值** + **已部署应用管理**（三项全选） |
| 数据库配套策略 | **复用已装数据库**：部署前检查环境管理已装的 MySQL/MariaDB，自动建库建用户并写入应用配置；未装时提示并提供去环境管理安装的入口（不自动代装） |

## 2. 范围（IN）

1. **应用模板目录**：内置 8 个应用/框架模板（元数据 + compose 生成规则 + 默认参数 + 说明）；`GET /app/deploy/templates` 两角色可看。
2. **一键部署（admin）**：在应用目录里选模板 → 填参数（安装目录、访问端口、域名、开启 HTTPS 可选、数据库实例（需要数据库的模板）、内存/CPU 限制可选）→ 一次提交完成：准备安装目录与编排文件 → 自动建库建用户（如需要）→ `docker compose up -d` 拉起 → 填写域名时自动在网站管理创建反向代理站点 → 可选自动用已有有效证书开 HTTPS → 记录已部署应用 → 返回访问入口与一次性凭证。
3. **已部署应用管理**：列表（模板/项目/状态/访问入口/目录/端口/创建时间）两角色可见；admin 可启动、停止、重启、查看日志、移除；移除默认保留数据（目录与数据库），可勾选「同时删除数据」（删除安装目录、应用创建的数据库与用户）；自动创建的站点随移除一并清理。
4. **安全与审计**：管理员专属写操作（admin+CSRF）；部署/移除写审计动作码（+2）；密码类随机生成且**只在创建响应中返回一次**，不落库、不进审计；compose 文件 0600。
5. **持久化**：迁移 035 `quick_deploy_app`（已部署应用登记；不含密码）。
6. **前端**：`/deploy` 页面重做（应用目录卡片 + 已部署应用表 + 部署弹窗/凭证弹窗/移除确认/日志抽屉）；全站中英双语（新增文案进 en-US 字典）；只读负空间。

## 3. 明确不做（OUT）

- 远端应用商店 / 在线模板源 / 自动更新目录 / 用户自定义模板或导入 compose（模板只能随面板版本发布）
- 自动安装或升级数据库（未装 MySQL/MariaDB 只提示去环境管理安装；PostgreSQL 等其它数据库不作为本功能自动建库来源；需要非 MySQL 数据库的应用改用嵌入式存储或 SQLite/H2）
- 部署流程内发起 ACME 证书申请（耗时长且依赖 80/DNS；**新申请证书仍到 SSL 证书页**；部署只自动使用已存在的有效/临期证书开 HTTPS，没有则保持 HTTP 并给出提示）
- 应用版本升级 / 应用备份与还原 / 自定义 compose 编排 / 多容器或应用间编排 / 应用内参数（环境变量）事后编辑
- systemd/非容器形态应用（归既有 Python/Node 应用面板）；Gitea SSH 端口映射（只暴露 Web 端口）
- Windows/无 Docker 环境（docker compose 不可用如实报错，不代装 Docker）

## 4. 设计裁量口径（D0 固化，供 D1-D4 展开）

| 项 | 口径 |
|----|------|
| 目录与项目名 | 安装目录必须为绝对路径且目录名匹配 `^[a-z0-9][a-z0-9-]{0,63}$`（即 compose 项目名）；目录不存在则由面板创建（MkdirAll 0755）；拒绝磁盘根目录、面板数据目录及其子目录、已有非面板 compose 或已部署同名项目；已部署记录按项目名唯一 |
| 数据库自动配套 | 仅复用已装的 MySQL/MariaDB 实例（`dbInstanceId` 必填）；库名/用户名 `qd_` + 项目名规整（小写字母数字下划线、截断 ≤32）；密码服务器随机 24 位；`charset=utf8mb4`；用户 host=`%`、授权 `grant_level=all`；容器内经 `host.docker.internal:<实例端口>` 连宿主机库（compose 加 `extra_hosts: host.docker.internal:host-gateway`）；被部署应用需要数据库时表单才显示实例选择；无可用实例时页面警示并给 `/env` 链接 |
| 自动建站与反代 | 域名非空 → 调 site-mgmt 建站（`reverse_proxy`，listen `80`，upstream `127.0.0.1:<宿主机端口>`，WebSocket 透传开，serverNames=[域名]）；`https=true` 时尝试复用覆盖该域名的有效/临期证书：切站点 listen 含 `443 ssl` 并部署该证书；无可用证书→部署仍成功，返回 warning「无可用证书，保持 HTTP，可到 SSL 证书页申请」；证书申请本身不在部署事务内 |
| 模板图片基线 | 内置模板固定镜像引用（示例：WordPress `wordpress:6-apache`、Cloudreve `cloudreve/cloudreve:3.8.3`、Halo `halohub/halo:2.20`、Typecho `joyqi/typecho:1.2.1-php8.2-apache`、Alist `xhofe/alist:v3.44.0`、Gitea `gitea/gitea:1.23`、Wiki.js `requarks/wiki:2`、Nextcloud `nextcloud:30-apache`）；实现阶段可按实际可用 tag 微调并保持文档一致；模板不含 MySQL/Redis 等数据库容器 |
| 需要数据库的模板 | WordPress、Typecho、Nextcloud（MySQL/MariaDB）；其余 5 个用嵌入式存储/SQLite/H2。Nextcloud 部署时生成管理员账号 admin + 随机密码（env `NEXTCLOUD_ADMIN_USER/PASSWORD`）并仅在创建响应返回一次；其余应用管理员账号由应用首次访问引导页自行设置 |
| 凭证一次性 | 创建响应 `credentials.database {host,port,name,user,password}`（需要数据库时）与 `credentials.admin {username,password}`（Nextcloud）；只显示一次，不落库/不落审计；compose 文件含库密码且 0600 |
| 状态 | 已部署应用状态实时推导（不落库）：`running`（全部容器运行）/ `partial`（部分运行）/ `stopped`（项目存在但无运行容器）/ `missing`（记录在但容器/目录/编排缺失）/ `unavailable`（Docker daemon 不可用） |
| 启停语义 | 启动=`docker compose up -d`；停止=`docker compose stop`（保留容器与数据）；重启=`docker compose restart`；日志=既有 compose 日志（`GET /app/deploy/logs`，tail 200/500/1000）；移除先 `down` 再清理 |
| 失败与回滚 | 创建链任一步失败：尽力回滚本次新建资源（compose down、删除本次创建的站点/数据库用户与库/新建安装目录/编排文件）；回滚失败如实记入日志并保留原始错误主因；移除链清理幂等（资源已不存在视为已清理），失败返回 QD_012 并保留记录可重试 |
| 跨模块 OHS | database-mgmt 提供 `AppDatabaseProvisioner`（校验实例/建库建用户授权/删库删用户）；site-mgmt 提供 `AutoSiteGateway`（建反代站/按已有证书开 HTTPS/删站）；docker compose 复用既有 `dockerx.ComposeRunner`（Run/ListProjectFacts/Logs） |
| 审计与字典 | 新增审计动作码 +2（`quick_deploy_app_created` / `quick_deploy_app_removed`）→ api-account-auth 字典 177→179；错误码 QD_001~QD_012（沿用既有 QD 段）；新增枚举 `deploy_app_status` 入池 |

## 5. 待 D1-D4 展开

- D1：app-mgmt BA/AA/FL 增量（应用目录与一键部署业务活动/子模块）；docker-mgmt 边界注记（一键部署归 app-mgmt）。
- D2：prd-app-mgmt 增量（FR-14~16），翻转 OUT-3。
- D3：api-app-mgmt v1.7 增量（/app/deploy 8 接口、表 DDL 迁移 035、错误码、枚举、OHS、8 模板表）；api-database-mgmt / api-site-mgmt OHS 登记；api-account-auth 字典 180。
- D4：PageSpec app-mgmt admin/readonly 增量（/deploy 页面、Action 8 个、只读负空间 5 项）。
