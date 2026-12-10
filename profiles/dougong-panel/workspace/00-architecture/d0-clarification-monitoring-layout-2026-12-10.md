# D0 澄清简报：监控概览重排版 + 概览自定义（monitoring，2026-12-10）

> 用户诉求（本轮入口）：①系统监控概览重新排版；②开放自定义模块功能。
> 模式：设计小轮（D0 → 实现 → 轻量验证），不重跑全量流水线。
> 已拍板（AskUserQuestion，2026-12-10）：**三栏均衡拆卡**方向；自定义范围=**卡片 + 模块入口**；
> 存储=**存库按用户**（迁移 028）；排序交互=**拖拽**（辅以上移/下移按钮做键盘与触屏兜底）。

## 1. 排版（纯前端，无契约变更）

三栏均衡拆卡：把 377 行的 SnapshotCard 拆为两张等宽卡——

| 卡 | 内容 | 来源 |
|----|------|------|
| 算力（compute） | CPU 总量+分核条、内存环形、负载 1m/5m/15m | SnapshotCard 相应 section |
| 存储与网络（storage） | 磁盘容量、磁盘 IO、网络合计、网卡明细表 | SnapshotCard 相应 section |
| 系统信息（system） | 发行版/内核/主机名/运行时长 | SystemInfoCard 原样 |
| TOP 进程（processes） | 进程表 + 条数选择（10/25/50） | ProcessesCard + TopN 10→50 |

统计条（ResourceBar，模块入口）保持原位；网格 3 列（≤900px 折单列）。

## 2. 自定义（用户拍板：卡片 + 模块入口；存库按用户；拖拽 + 按钮兜底）

- **可自定义对象**：四张卡（compute/storage/system/processes）显隐 + 拖拽排序；
  统计条五个模块入口（sites/databases/containers/apps/envs）显隐。入口隐藏≠权限变更：
  仅隐藏概览上的统计块与直达链接，侧栏菜单与模块权限完全不变。
- **持久化**：迁移 028 新建 `user_pref(user_id, pref_key, value, updated_at, PK(user_id, pref_key))`，
  user_id 外键 panel_user(id) ON DELETE CASCADE（用户删除偏好随删）；值=JSON 文本 ≤4KB（服务层校验）。
  表通用（键由各模块自约定），首个消费者=`monitoring.layout`。
- **接口**：`GET /monitoring/layout`（无偏好 → 全显默认序）与
  `PUT /monitoring/layout`（CsrfGuard 写组；body=布局 JSON，未知字段/未知 id/重复 id/超 4KB →
  AUTH_012 字段级；校验通过后归一化存储）。admin 与 readonly 同权——各自保存自己的视图。
- **审计**：不设审计动作（视图偏好非安全相关、非共享配置；区别于 env_config_updated）。
- **前端交互**：页头「自定义」按钮开弹层——卡列表（HTML5 原生拖拽排序 + 上移/下移按钮 + 显隐开关，
  按钮为键盘/触屏兜底）+ 模块入口开关组；变更即时生效并防抖 500ms 保存。
- **默认态**：无偏好 = 全部可见、默认顺序（compute → storage → system → processes）。

## 3. 既有口径核对

- 监控本体仍零持久化（ADR-014）：user_pref 是**视图偏好**，不是指标数据——ADR-014 的
  「监控指标不入库」语义不变。
- ProcessesCard 行数选择依赖 TopN 10→50（sampler 上限与快照响应上限同步放宽；前端默认仍显示
  10 行，选择 25/50 时切片展示）。快照响应体积增加属 additive（更多数组元素）。
- readonly：与 admin 同权读写自己的偏好（ADR-018 全可看的延伸；不涉角色差异）。
- 迁移号 028（批次预分配，无冲突）。

## 4. 不做（负空间）

- 不做拖拽依赖库引入（HTML5 原生 DnD + 按钮兜底，零新依赖）。
- 不做「自定义模块=侧栏菜单显隐」（涉及权限语义，本轮不纳入；统计条入口显隐已覆盖诉求）。
- 不做按角色下发默认布局/管理员统一下发（按用户自由，MVP 不做租户级统一配置）。
- 不做历史趋势页的自定义（本轮仅概览页）。
