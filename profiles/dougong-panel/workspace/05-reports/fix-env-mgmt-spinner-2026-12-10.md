# fix 轮报告：环境详情等待圈「只显示一半」（2026-12-10）

> fix 模式（session 轨，主会话执行）。入口=用户 /fix：环境详情的等待圈在 v0.7.3 上仍是半弧
> （v0.7.2 的「减弱动效豁免」修过一轮但用户实测无效）。

## 1. 问题陈述与根因（两层，另有一次误诊更正）

- **误诊更正**：v0.7.2 的修复把原因归结为「系统减少动效偏好 + CSS 动画兜底冻结」，实测证明不成立——
  naive 默认加载图标是 **SVG SMIL 动画**（`<animate stroke-dashoffset 567→142→567>` 的材料式弧长伸缩，
  可见弧长 0→79% 循环），SMIL 不受 CSS/`prefers-reduced-motion` 影响、从未冻结。本轮用 Playwright
  在 `reducedMotion: reduce/no-preference` 两种偏好下实测：动画始终在跑。
- **根因一（字面意义的一半）**：环境详情页的页级 `<n-spin :show>` 在 profile 到手前被包裹内容**完全为空**，
  容器塌缩到 ~41px；绝对定位的转圈悬在零高线上，**下半被 `.n-scrollbar-container`（overflow: scroll）
  裁掉**——「只有一半」是字面意思的布局裁剪（祖先链实测定位）。
- **根因二（观感）**：SMIL 弧长伸缩的图标在任意瞬间的截图都是一段弧——即使不裁剪，静态观感也是
  「半弧/一小段」。

## 2. 改了什么

- `views/env-mgmt/detail.vue`：页级 n-spin 内加加载态占位（`loading && profile === null` 时渲染
  160px 最高占位块，加载完成即移除）——转圈完整可见，不再被裁。
- `App.vue`：**加载图标形状接管**——MutationObserver 在 `.n-base-loading svg` 插入时摘除其 SMIL
  节点（`animate`/`animateTransform`），并按实际圆周把圆环改写为固定缺口（88% 环 + 12% 缺口，
  inline style 带 px 单位；dashoffset 归零）。所有加载指示（页级转圈、按钮 loading、抽屉等）统一为
  「整环 + 固定缺口旋转」的经典形态；减少动效偏好下容器旋转由既有豁免保留。同时删除了 v0.7.2 的
  死规则 `.n-spin--rotate`（naive 2.45 默认图标不带该类，且 SMIL 不受 CSS 影响）。
- `e2e/tests/spinner-reduced-motion.spec.ts`：回归规格——`reducedMotion: reduce / no-preference`
  两种偏好下断言：SMIL 节点数 0、可见弧占比 0.88±0.02、dashoffset 0、容器旋转（transform 随时间
  变化）、容器高度 ≥ 140（塌缩修复），并输出静止截图（`E:\Temp\dg-v071\rewrite\spinner-still-*.png`）。
- `views/panel-core/__tests__/about.test.ts`：豁免断言随实现更新（接管逻辑 + 死规则移除）。
- 文档：PageSpec admin panel-core 5.2 已有本轮相关注记（前一轮随文）；报告即本文件。

## 3. 验证了什么（fix 轻量验证）

1. 编译：`go build ./...`（后端未动，构建通过）、前端 typecheck 0、`vite build` 成功。
2. 受影响的测试：全量前端 vitest 69 文件 1169 用例全绿（含更新后的 about 断言）；e2e 转圈回归
   两种动效偏好 2/2 通过（真实浏览器、真实面板实例、挂起的 profile 请求保持加载态）。
3. 改动面规则扫描：泄漏复扫 0 命中；`check-noshell` 本轮未跑（改动不含任何命令执行面）。
4. 契约核对：无接口变更，不适用。

**视觉证据**：`spinner-still-reduce.png` / `spinner-still-no-preference.png`——整环 + 右侧固定缺口，
任意瞬间的静止截图都不再是「半弧」。

## 4. 没验证什么

- 全量后端测试（后端本轮零改动；v0.7.3 全量 60 包已绿）。
- 全量规则扫描与覆盖率（fix 口径不跑；升级时 /validate）。
- 用户实机确认：修复随下一版发布后在用户浏览器/系统（减少动效开启）下的最终观感。

## 5. 待跟进项

- 修复随下一版（v0.7.4 或并入后续批次）发布；服务器升级照例逐条确认。
- 全站还有 34 处 `<n-spin>` 用法：其它页级包裹空内容的塌缩模式（如有）可复用同款占位方案，
  本轮按用户点名范围只修环境详情。
- 教训入记忆：SMIL 动画不受 CSS 影响；n-spin 包裹空内容会塌缩裁半；Playwright 截旋转元素
  要用中心+固定框截图（元素截图等 stability 永不满足）。
