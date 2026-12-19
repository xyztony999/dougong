# Gate 1 复核报告：一键部署应用目录增量（宝塔式应用/框架一键部署）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-19 |
| 范围 | 一键部署应用目录增量设计：app-mgmt 模块 BA v2.2 / AA v2.3 / FL v2.2 / prd v1.6（IN-13、OUT-3 翻转、FR-14~16）/ api v1.7（增量 v1.7：`/app/deploy/*` 8 接口、迁移 035、QD_001~012、deploy_app_status、审计 +3 码、模板 8 个、OHS 登记）；api-database-mgmt v2.9、api-site-mgmt v3.4、api-account-auth v2.8（字典 177→180）、04-business-enum.md（+deploy_app_status）；PageSpec admin/readonly v1.5；docker-mgmt 边界注记（R-12 修订注记） |
| 输入 | 用户 `/pipeline` 需求：「一键部署这个我觉得你理解的不正确，我要的类似宝塔面板那样一键部署应用、框架（例如一键部署 cloudreve wordpress 等）」；入口拍板：工作流模式 / 完整增量至 Gate 2 / WARN 暂停等确认；D0 四问拍板：模板内置随版本发布、首批常用 8 个、自动建站反代 + 参数表单与默认值 + 已部署应用管理、复用已装 MySQL/MariaDB 自动建库建用户（不代装）；D0 文档 `00-architecture/d0-clarification-oneclick-2026-12-19.md` |
| 复核方式 | 主会话复核（设计同样在主会话完成）；机械核对脚本 51/51 通过 + engine-cli check 11 pass / 0 warn / 0 fail + Markdown 表格双竖线 0 命中 |
| 判定 | **WARN**（FAIL 0）；按入口约定（WARN 暂停等确认）呈请用户确认后进入代码阶段 |
| 报告 | 05-reports/gate1-oneclick-2026-12-19.md |

## 1. 阶段完成度预检（S1~S8）

| # | 检查项 | 结果 | 说明 |
|---|--------|------|------|
| S1 | 三文档全局检查 | ✅ | BA v2.2 / AA v2.3 / FL v2.2 增量节同步（C-16-05 / S-61-06、L4 11→13、边界翻转、跨模块登记） |
| S2 | PRD 完备性检查 | ✅ | prd v1.6 增量 v1.6：G 5/5、T 适用 9/9、N 4/4；IN-13/OUT-3 翻转、FR-14~16、BR-23~26 |
| S3 | 领域模型分离 | ✅（增量） | 新增持久化实体 quick_deploy_app（记录，非聚合根；领域对象/表映射见 api v1.7 增量 §D；无状态机） |
| S4 | API 文档全局模板合规 | ✅（增量） | 增量 v1.7 含 A 接口清单/权限矩阵 8/8、B 逐接口规格、C 错误码 QD_001~012、D 表 DDL 迁移 035、E 枚举/审计、F 跨模块 OHS、G 机械自检 M1~M5；全部新路径三段式 `/deploy/{resource}/{action}` |
| S5 | API 变更摘要 | ✅ | 增量 v1.7 头部变更摘要（接口 17→25、表 +1、错误码 +12、枚举 +1、审计 +3、零配置键）；api-database-mgmt v2.9 / api-site-mgmt v3.4 / api-account-auth v2.8 增量节登记 |
| S6 | PageSpec 输出校验 | ✅ | admin/readonly v1.5：/deploy 页面（目录 8 卡片 + 已部署应用表 + 部署弹窗/凭证弹窗/移除确认/日志抽屉）；Action +8（17→25）；只读可读 3 + 负空间 5 |
| S7 | 跨阶段一致性 | ✅ | 机械核对 51/51：api 8 路径 ↔ admin PageSpec 8 Action 一一对应；模板 8 个（id/顺序）三方一致；FR-14~16 ↔ 接口/页面；D0 口径与文档一致 |
| S8 | 枚举池无冲突 | ✅ | `deploy_app_status` 已入 04-business-enum.md（新增行，无重名）；其余引用 db_engine 等既有池内枚举；`db_engine` 未变 |

## 2. 机械核对（实跑）

- `E:/Temp/dg-v080/gate1_oneclick_check.py` → **51/51 passed**：/deploy 路径 8 个全三段式；admin 8 动作 / readonly 3 读 + 5 负空间均在 PageSpec；QD_001~012 齐备；模板 wordpress/cloudreve/halo/typecho/alist/gitea/wikijs/nextcloud 在 api 与 PageSpec 同在；枚举 deploy_app_status 入池；审计 3 码 + 180 码计数；PRD FR-14~16/IN-13/OUT-3 翻转；DDL quick_deploy_app；文档版本头（API v1.7 / PRD v1.6 / PageSpec v1.5×2）。
- `node D:/Project/ai-project-engine/engine/cli/bin/engine-cli.js check dougong-panel --root D:/Project/dougong-panel` → 11 pass / 0 warn / 0 fail。
- Markdown 表格双竖线检查 → 0 命中。

## 3. 设计要点（与 D0 对照）

- 模板：8 个内置（固定镜像引用基线）；`GET /app/deploy/templates` 两角色可看。
- 部署链：校验 → 目录/编排（0600，含 `# dougong-quick-deploy` 标记）→ 需要数据库时复用已装 MySQL/MariaDB（`qd_<slug>` 库/用户、随机 24 位密码、host `%`、grant all、utf8mb4）→ compose up → 域名非空自动建反代站（reverse_proxy，listen 80，upstream 127.0.0.1:<port>，WS 透传）→ https=true 复用已有有效/临期证书（补 443 ssl + CertDeploy；无证书仅 warning 保持 HTTP）→ 登记 quick_deploy_app → 审计；失败尽力回滚本次新建资源。
- 管理：状态实时推导 5 态（deploy_app_status）；启动（up -d）/停止（stop）/重启（restart）/日志（两角色）/移除（保留数据默认；deleteData 删目录+库/用户；自动站点始终清理；清理失败保留记录可重试）。
- 凭证：数据库连接信息与 Nextcloud 管理员（admin+随机密码）只在创建响应返回一次，不落库、不进审计、不在列表回显；compose 文件 0600。
- 权限：/deploy 3 个 GET 两角色；5 个 POST admin+CSRF；只读负空间 5 项。

## 4. WARN 项（呈请确认，进入代码前）

### 4.1 已直接调整消除（不再作为 WARN）

| 原编号 | 处置 |
|--------|------|
| 原 W-01（模块归属/第二前缀） | 已调整：API 路径从 `/deploy/*` 收进既有 `/app` 前缀下的 `/app/deploy/templates|apps|logs|create|start|stop|restart|remove`（仍三段式、单前缀 `/app`；页面路由 `/deploy` 与菜单不变；旧 v0.8 `/deploy/templates`、`/deploy/up` 删除）；D0/API/PageSpec/检查脚本已同步，机械核对 51/51 复跑通过 |
| 原 W-02（镜像 tag 基线） | 已调整为实现阶段核验项：设计表列的 8 个镜像引用为模板基线，实现阶段按实际可用 tag 核一次并固定在模板常量（发版说明注明）；不作为待确认项 |
| 原 W-04（数据库边界） | 已按用户 D0 拍板口径（复用已装 MySQL/MariaDB，不代装）记为已确认，移出 WARN；PostgreSQL 不配套 |
| 原 W-06（文档形态） | 已按本项目既有增量节/边界注记写法记为文档约定（前几轮增量同格式），移出 WARN |

### 4.2 剩余 WARN（呈请确认）

| 编号 | 内容 | 建议 |
|------|------|------|
| W-01 | **HTTPS 自动范围**：D0 选项描述含「可用已有或新申请证书」——设计裁量为部署流程只自动复用已有有效/临期证书开 HTTPS，无证书保持 HTTP 并返回 warning + 引导到 SSL 证书页申请（不在部署事务内发起 ACME 长耗时外呼） | 接受（推荐）；如需部署内自动申请 ACME 需另加异步任务设计 |
| W-02 | **管理员凭证范围**：仅 Nextcloud 自动生成管理员账号密码（env），其余应用管理员账号由首次访问应用安装向导自行设置（各应用官方镜像不支持环境变量直接建管理员） | 接受（推荐）；需要通用管理员账号注入需逐应用加初始化命令 |
| W-03 | **复核独立性**：Gate 1 由主会话复核（设计与复核同会话；机械核对 51/51、引擎检查 11 pass 实跑） | 接受本次复核；或另派独立子代理复核后进入代码阶段 |

## 5. 结论

**WARN**（FAIL 0）。设计链 D0→D1-D4 完整，机械核对 51/51、engine-cli check 11 pass；原 7 项 WARN 中 4 项（原 W-01/W-02/W-04/W-06）已通过设计调整直接消除，剩余 3 项（W-01 HTTPS 复用已有证书、W-02 仅 Nextcloud 管理员凭证、W-03 主会话复核）建议按推荐口径接受后进入代码阶段（工作流模式：后端 + 前端并行子代理 → 主会话全量门禁 → Gate 2）。

## 6. 用户确认（2026-12-19）

| 项 | 用户选择 | 落实 |
|----|---------|------|
| 原 7 项 WARN 处置 | 先问「哪些能直接调整去掉」 | 4 项直接调整消除：原 W-01 API 收进 `/app/deploy/*` 单前缀（仍三段式）、原 W-02 镜像 tag 转实现阶段核验、原 W-04 数据库边界按 D0 已确认、原 W-06 增量文档约定；机械核对 51/51 复跑通过 |
| 剩余 3 项 WARN | **接受剩余 3 项** | W-01 HTTPS 只复用已有有效/临期证书（无证书保持 HTTP + 警告，新申请到 SSL 页）；W-02 仅 Nextcloud 自动生成管理员凭证（其余首次访问向导设置）；W-03 接受主会话复核 |
| 下一步 | 进入代码阶段 | 工作流模式：后端 + 前端并行实现 → 主会话全量门禁 → Gate 2（WARN 暂停等确认）；Gate 1 记 **pass** |
