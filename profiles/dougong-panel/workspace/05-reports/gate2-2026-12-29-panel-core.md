# Gate 2 复核补记 — 代码→交付门控（panel-core · 侧栏菜单显示偏好增量 · 主会话复核收敛 PASS）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-29 |
| 模块 | panel-core（v0.8.2 侧栏菜单显示偏好增量：设置页 Card 10 菜单显示 + `/panel/menu-prefs/get` · `/panel/menu-prefs/update` + 侧栏隐藏过滤） |
| 前序报告 | `05-reports/gate2-2026-12-28-panel-core.md`（Gate 2 第 1/2 轮；第 2 轮判定 FAIL，阻断项 C-01 为前端源码断言单测 2 例失败，W-01 已闭环、W-02 为浏览器 e2e 未复跑） |
| 本次性质 | 主会话按用户授权修复 C-01 + 实跑 W-02 后复核；不重跑 workflow、不改产品代码逻辑，只更新 2 处测试断言并完成全量验证 |

## 1. 修复内容

| 项 | 位置 | 修复 |
|----|------|------|
| C-01（阻断） | `frontend/src/views/panel-core/settings/__tests__/menuVisibilityCard.test.ts:81` | 原断言 `:value="true" disabled` 连续子串，与 `MenuVisibilityCard.vue` 在 `:value="true"` 与 `disabled` 之间新增 `:aria-label` / `:data-testid` 的分行写法不符；改为正则 `/:value="true"\s+disabled/`，仍验证受保护菜单开关为 true + disabled |
| C-01（阻断） | `frontend/src/views/panel-core/settings/__tests__/menuVisibilityCard.test.ts:97` | 原断言 `<n-card :title="t('菜单显示')">` 与组件新增 `data-testid="menu-visibility-card"` 不符；同步断言完整开标签，data-testid 为 e2e 定位契约（`e2e/tests/menu-visibility.spec.ts` 依赖） |
| W-01（闭环保持） | `frontend/dist` ↔ `backend/web/dist` | 主会话重新构建前端（`pnpm run build`）并同步 `backend/web/dist`（`rm -rf backend/web/dist && cp -r frontend/dist backend/web/dist && touch backend/web/dist/.gitkeep`）；`diff -rq frontend/dist backend/web/dist --exclude=.gitkeep` exit 0（无差异） |
| W-02（闭环） | `e2e/tests/menu-visibility.spec.ts`、`e2e/tests/read-ops.spec.ts` | 用例与读检查在库；主会话实跑全量 Playwright（msedge）26/26 通过 |

## 2. 主会话复核命令与结果（2026-12-29，均在 `D:\Project\dougong-panel` 实跑）

| # | 命令 | 结果 |
|---|------|------|
| 1 | `cd frontend && pnpm exec vitest run <8 个定向测试文件>` | **8 files / 81 tests 全过**（含 `menuVisibilityCard.test.ts` 14/14，C-01 两例转绿） |
| 2 | `cd frontend && pnpm exec vitest run` | **120 files / 2030 tests 全过** |
| 3 | `cd frontend && pnpm run typecheck` | exit 0（`vue-tsc --noEmit`） |
| 4 | `cd frontend && pnpm run build` | 成功（vite build；产出新 `frontend/dist`） |
| 5 | `cd backend && go build ./... && go vet ./...`（此前构建门禁）/ `make test-linux` | 78 个包全部通过 |
| 6 | `rm -rf backend/web/dist && cp -r frontend/dist backend/web/dist && touch backend/web/dist/.gitkeep && go build -o backend/dougong.exe ./backend/cmd/dougong` | exit 0；`diff -rq frontend/dist backend/web/dist --exclude=.gitkeep` exit 0 |
| 7 | `cd e2e && E2E_BROWSER_CHANNEL=msedge pnpm exec playwright test` | **26 passed (30.5s)**：包含新增 `tests/menu-visibility.spec.ts`（隐藏 env 菜单→侧栏消失→显示全部恢复，afterEach 复位）与 `read-ops.spec.ts` 的 `GET /panel/menu-prefs/get` 读检查；侧栏巡检 28 页通过 |

## 3. 最终判定

**判定：PASS**（CRITICAL 0 / 契约断裂 0 / WARN 0 未闭环）

- C-01：已闭环（测试断言与当前模板/`data-testid` 对齐；定向 81/81、全量 2030/2030 通过）。
- W-01：闭环（`frontend/dist` 与 `backend/web/dist` 无差异，均含菜单显示新 chunk；dev 二进制已重建）。
- W-02：闭环（Playwright e2e 26/26 实跑通过，含新菜单显示用例与 `/panel/menu-prefs/get` 读检查）。
- 原 Gate 2 报告的全部规则项（ER-03~05、GR-01~06、backend G-01~G-08、frontend F-01~F-07、AL-001~005）结论保持不变：全过；契约 23 接口 ↔ 23 路由 ↔ 23 前端函数 ↔ PageSpec admin 23 / readonly 11 零差。
- INFO 5 项（I-01 routes/handler 注释计数、I-02 >64KiB body 字段归属、I-03 首屏设置页重复 `loadMenuPrefs` 极小窗口、I-04 上限文案可写 4KB、I-05 `frontend/tasks.md` 未记录本增量）保留为后续可选改进，不阻断交付。
- 未覆盖（沿用前序报告并已在此轮补全关键项）：真实 Linux 主机 systemd / 三主题×暗亮与键盘/移动端人工验收、覆盖率统计（项目未声明门槛）。
