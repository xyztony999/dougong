# 设计小轮报告：监控概览重排版 + 概览自定义（monitoring，2026-12-10）

> 入口=用户：系统监控概览重新排版 + 「考虑开放自定义模块功能」。三拍板（AskUserQuestion）：
> 三栏均衡拆卡方向；自定义范围=卡片 + 统计条模块入口；存储=按用户存库（迁移 028）；
> 排序交互=拖拽（辅以上移/下移按钮做键盘与触屏兜底）。设计决策记录：
> d0-clarification-monitoring-layout-2026-12-10.md。

## 1. 改了什么

**布局（纯前端）**
- 实时快照大卡拆为两卡：`ComputeCard`（CPU 总量+分核条、内存环形、负载）与
  `StorageNetworkCard`（磁盘容量、磁盘 IO、网络合计、网卡明细——原 Card B-1 随迁）；
  与 SystemInfoCard 三栏等宽并排（≤1100px 两栏、≤720px 单列）；SnapshotCard 移除。
- ProcessesCard：条数选择 10/25/50（快照同源切片，不新增请求）、列宽压缩。
- 后端 TopN 10→50（概览条数选择的服务端候选；快照响应 additive——数组元素变多）。

**概览自定义（api-monitoring v1.3，按用户）**
- 迁移 028：`user_pref(user_id, pref_key, value, updated_at, PK(user_id, pref_key))`，
  user_id → panel_user(id) ON DELETE CASCADE；通用键值表，首个消费者=`monitoring.layout`。
- 接口：`GET /monitoring/layout`（无偏好 → 全显默认序）与 `POST /monitoring/layout`
  （CsrfGuard；body ≤4KB；v=1；卡片/模块 id 白名单全量各恰好一次，非法 → AUTH_012
  字段级；校验后归一化落库并回显）。视图偏好**不写审计**、不入 metric 领域对象。
- 前端：页头「自定义」开弹层（`LayoutCustomizer`）——卡片拖拽排序（HTML5 原生 DnD）+
  上移/下移按钮 + 显隐开关；统计条模块入口（网站/数据库/容器/项目/环境）显隐开关；
  编辑即时生效、防抖 500ms 保存（`store.applyLayout`）；布局加载失败回默认全显不阻塞页面。
- ResourceBar 接 `hiddenModules` 过滤（入口隐藏≠权限变更：仅隐藏概览统计块与直达链接）。

**附带（上一 fix 轮的转圈回归随本轮 e2e 一并生效）**：`e2e/tests/spinner-reduced-motion.spec.ts`
（两种动效偏好 2/2）。

## 2. 验证了什么

1. 编译：`go build ./...` + gofmt/vet（monitoring 四包）0；前端 typecheck 0、`vite build` 成功。
2. 受影响的测试：后端 monitoring 四包全绿——service（布局校验矩阵：未知字段/版本错/未知 id/
   重复 id/缺条目/非 JSON/超体积/损坏值回退/用户隔离/nil 仓库）、store（迁移 028 形状+仓库
   读写+用户隔离+级联删除）、api（HTTP 流程：默认序/CSRF/readonly 各自读写互不覆盖/校验失败/
   未登录）；前端全量 vitest 70 文件 1175 用例全绿（含新增 layout 源码断言 6 条与更新的
   nicDetail 计数）。
3. 端到端：e2e 冒烟 24/24（含转圈回归 2 条与监控概览巡检）。
4. 契约核对：api-monitoring v1.3（接口 4→6、TopN 口径、§4.3/§5.1/权限矩阵/更新记录）与
   实现逐字对齐；前端跨层断言读后端 routes.go/layout.go/consts.go（TopN=50、白名单同值）。
5. 结构：engine-cli check 11 pass / 0 warn。

## 3. 没验证什么

- 全量后端测试（本轮后端改动面仅 monitoring 四包，全量 60 包归发版前门禁）。
- 覆盖率与全量规则扫描（fix/设计小轮口径不跑；升级时 /validate）。
- 用户实机确认：拖拽排序在触屏/不同浏览器上的手感、以及概览自定义在真实数据量下的观感。

## 4. 待跟进项

- 随下一版发版（改动未提交，等用户指令）；服务器升级照例逐条确认（含迁移 028）。
- 全站另有 34 处 `<n-spin>` 用法，其它页级包裹空内容的塌缩模式可复用环境详情的占位方案。
- 侧栏模块显隐（涉及权限语义）本轮未纳入，需要时另起 /design 轮。
