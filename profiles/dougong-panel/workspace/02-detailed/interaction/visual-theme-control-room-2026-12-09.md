# 控制室视觉规格（v0.7.1 视觉轮，2026-12-09）

| 属性 | 值 |
|------|-----|
| 版本 | v1.2（已取代） |
| 状态 | 已取代：2026-12-19 起由 `visual-theme-reskin-2026-12-19.md` v2.0 三主题规格（木构 / 靛蓝 / 明亮，预装靛蓝）取代；本文件仅存档，不再作为实现依据 |
| 最后更新 | 2026-12-19 标记已取代（控制室单主题令牌不再提供；三主题规格 v2.0 见 visual-theme-reskin-2026-12-19.md）。2026-12-19 v1.2：/fix 修正表格悬停色的口径——§3 新增「表格」一条：单元格 hover 是 surface-3 与底色合成后的不透明色，不直接拿 surface-3 当单元格背景（固定列贴在别的列上面，半透明会让被盖住的文字透出来；站点列表实测）。2026-12-09 v1.1：用户追加「字体换成更现代、符合 MUI 的」，新增 §2.1 字体（自托管 Roboto + Noto Sans SC）。v1.0 同日：用户拍板方向=「控制室（深色优先）」；承载四点诉求：整体主题重做 / 环境卡版本与升级标记重叠 / 侧栏服务管理误用数据库图标 / 环境详情头过亮 |
| 输入 | 用户 2026-12-09 截图三张与四点意见 + 字体追加意见；frontend-design 技能（令牌先行、单一重彩、状态优先）；现状 theme.ts（Material 借鉴轮 2026-11-30） |

## 1. 设计立场

1. **状态优先**：这是一个服务器控制台。界面的第一职责是让人一眼读出「什么在跑、什么停了、什么要处理」。所有表面为状态让路，状态用统一的语义三族表达，不用厂商色表达状态。
2. **单一重彩**：朱红只出现在侧栏当前项胶囊与键盘焦点环。其余一切色彩都是语义色（运行/警告/停止）或中性表面。环境厂商 logo 保留字形与品牌字色，但不再给卡片铺底色或彩条。
3. **数字等宽**：版本、端口、时长、字节、时间戳一律等宽字，与散文文本在字形上分开。
4. **暗色一等公民，亮色为镜像**：暗色是主设计；亮色用同一套语义与结构、换表面与文字令牌，状态色换深变体保对比。
5. **无装饰性填色**：任何表面只允许表面令牌（solid token），禁止「品牌色渐变铺底」「浅色实底头图」这类填色——环境详情头过亮事故的根因即填色依赖了组件变量（`var(--n-color)`）在暗色下解析出浅色。

## 2. 令牌表

实现形态：`frontend/src/theme.ts` 为唯一事实源——既产出 Naive `themeOverrides`，也导出 `DG_CSS_VARS`（light/dark 两套）；根组件按当前主题把变量写到 `document.documentElement`。视图层一律 `var(--dg-*)`，禁止再写死 hex/rgba 语义色。

| 令牌 | 暗（主） | 亮（镜像） | 用途 |
|------|---------|-----------|------|
| --dg-surface-0 | #14181D | #F2F4F6 | body / 侧栏底 |
| --dg-surface-1 | #1B2129 | #FFFFFF | 卡片 / 顶栏 |
| --dg-surface-2 | #232B35 | #F7F9FB | 浮层 / chip 底 / 输入底 |
| --dg-surface-3 | rgba(230,235,242,0.06) | rgba(23,34,46,0.05) | hover 叠色 |
| --dg-line | #2A323D | #DCE2E8 | 1px 边线 / 分隔 |
| --dg-text-1 | #E6EBF2 | #17222E | 主文字 |
| --dg-text-2 | #9AA7B4 | #5A6875 | 次文字 / 状态文字 |
| --dg-text-3 | #6B7885 | #8A96A3 | 弱化文字 / 占位 |
| --dg-run | #3FBF8F | #1F8F63 | 运行中 / 成功 |
| --dg-warn | #E0A458 | #B4762A | 警告 / 有新版本 / 待重启 |
| --dg-stop | #D96A5B | #C04A3B | 停止 / 失败 / 破坏性动作 |
| --dg-idle | #6B7885 | #8A96A3 | 未安装 / 未知 |
| --dg-primary | #86AECB | #27455F | 主按钮 / 链接（钢青，低饱和） |
| --dg-primary-hover | #9BBDD6 | #33566F | |
| --dg-primary-pressed | #6F97B4 | #1D3648 | |
| --dg-accent-nav | #C4553B | #C4553B | 侧栏当前项胶囊 / 焦点环（唯一重彩） |

Naive 映射：primaryColor 族=--dg-primary 族；success/warning/error 族=--dg-run/warn/stop 三族（含 hover/pressed 各 ±8% 明度）；bodyColor/cardColor/popoverColor/modalColor=surface-0/1/2/2；borderColor=--dg-line；textColor 族=--dg-text-1/2/3；tableColor 系同 surface-1、表头 surface-2。形状阶梯与运动曲线沿用现行（6/8px 圆角、MD 曲线），卡片圆角 10px。字体见 §2.1。

## 2.1 字体（v1.1）

**问题根因**：v1.0 的字体栈写的 Roboto 只是个名字——仓库不带字体文件、也不加载网络字体，各平台实际落到系统字体（Windows = 微软雅黑，英文数字也是雅黑自带的），观感陈旧且各平台不一致。只改字体名不会有任何变化，必须把字体随面板带上。

**字体**：Material 的标准搭配，两套可变字体随面板自托管（`frontend/src/assets/fonts/`），不连任何外部字体服务：

| 家族 | 承担 | 字重 | 体积 | 加载 |
|------|------|------|------|------|
| Roboto | 英文、数字、半角标点 | 400–700 | 32 KB | 随 index.html 预加载 |
| Noto Sans SC UI（思源黑体） | 界面与后端提示文案用到的全部字（约 1000 个非 ASCII 字符 + 基础拉丁与标点） | 430–700 | 262 KB | 随 index.html 预加载 |
| Noto Sans SC Extra | 常用汉字余量（GB2312 一级字里界面子集没有的，按字频分 8 片） | 430–700 | 约 100 KB/片 | 页面出现这些字才加载（用户自己起的中文名等） |

字体栈（`theme.ts` 唯一事实源）：`Roboto, "Noto Sans SC UI", "Noto Sans SC Extra"`，其后保留系统 CJK 栈兜底——字体没加载到、或遇到两套子集都没有的字时逐字回退。

等宽字体同样收口为一个令牌 `--dg-font-mono`（`theme.ts` 的 `FONT_FAMILY_MONO`，由 App.vue 与颜色令牌一起写到根元素）：`ui-monospace, "SF Mono", "Cascadia Mono", Menlo, Consolas, "Liberation Mono", "DejaVu Sans Mono", "Courier New"`，其后同样是两套 Noto 与系统 CJK 兜底，日志、终端、配置里的中文与界面同款。排在最前的都是不带连字的等宽字体——配置和日志里的 `!=`、`=>` 要按原样显示，不能被连字合成一个符号，所以 v1.0 栈里带连字的 JetBrains Mono、Cascadia Code 不再进栈。视图层原先各写各的 38 处等宽字体栈（6 种写法）全部改为 `var(--dg-font-mono)`；终端（xterm）的画布不认 CSS 变量，直接取同一条栈的具体值。

字重口径：

- 中文下限取 430 而不是 400。实测 Windows 100% 缩放下 12px/13px 中文，Noto 标准字重的像素墨量比微软雅黑浅 17%/12%，取 430 只浅 7%/3%；Roboto 拉丁比雅黑拉丁浅 4–8%，两者正好平衡。450 及以上的字重（500/600/650）按原值。
- 两套都是可变字体，500/600/650 是真实字重，不再是浏览器仿粗。
- Roboto 与 Noto 的默认数字宽度各自一致，「数字等宽」在正文里也成立；版本/端口/时间戳等数据 chip 继续走等宽族（§1.3 不变）。

加载：首屏两套随 index.html `rel=preload` 与脚本同时下载；`main.ts` 挂载前最多等 1500 ms——正常情况下字体已就绪，首屏直接按最终字形排版，不出现「先系统字体再跳变」。取 1500 ms 是实测出来的：模拟弱网（下行 1.6 Mbps、往返 150 ms）下脚本执行完时思源子集还在下载，300 ms 不够；调到 1500 ms 后正常网络与弱网下首屏渲染时字体都已就绪。超时或字体加载失败都照常挂载，字体到了浏览器自动换上（`font-display: swap`）。等待期间页面不是白的：index.html 内联了与 `--dg-surface-0` 同值的底色（明暗各一），暗色模式下加载时不再先白一下——这是主题脚本执行前唯一能用的办法，两处色值与令牌表绑定、须同步改。

下发：字体文件随 `dist/assets/` 由面板自身提供，走内容哈希的长期缓存；后端把 `.woff2` 的 Content-Type 固定为 `font/woff2`（`web.RegisterMimeTypes`），不依赖各平台的系统类型库（Windows 注册表是旧名 `font/x-woff2`，精简 Linux 上可能查不到）。

维护：`frontend/scripts/fonts/build-ui-fonts.py` 从上游（google/fonts 仓库的 Noto Sans SC 可变字体、fontsource 的 Roboto，版本与哈希钉死）按界面文案裁出上述文件与 `fonts.css`。界面或后端新增文案含子集外的字时，字体守卫（`src/__tests__/fonts.test.ts`）会失败并列出缺字，重跑脚本即可（需要 Python、fonttools、brotli）。守卫同时守住：只自托管不连外部字体服务、字体栈顺序、体积上限、预加载与挂载顺序、构建脚本与测试的取字口径一致、视图层不再写死等宽字体栈。

许可：两款字体均为 SIL OFL 1.1，允许裁剪与随软件再分发；许可证原文随字体同目录（`LICENSE-*.txt`）。字号阶梯不做调整（12/12.5/13/14/15/20 沿用现状）；等宽族仍走系统字体（Windows 11 自带 Cascadia Mono），不自带等宽字体。在线编辑器（Monaco）的字体不在本轮范围。

## 3. 组件规则

- **卡片**：surface-1 + 1px --dg-line + 10px 圆角；无彩色左边条；hover 只把 border 提亮到 color-mix(--dg-primary 35%, --dg-line)，不整卡换底。
- **状态点**：7px 圆点 + --dg-text-2 文字；运行态圆点外加 3px 环 color-mix(--dg-run 14%, transparent)。状态永远「点+文字」成对出现，不单独用颜色传达。
- **chip / tag**：中性 chip=surface-2 底 + --dg-text-2 字；语义 chip=语义色 12% 底（亮 10%）+ 语义色字；圆角全圆；版本类 chip 内文字等宽。
- **按钮**：主按钮=--dg-primary 实底 + 深色字（暗主题下字色 #10151A）；危险=--dg-stop 描边 ghost；其余=surface-2 中性。确认类按钮文案与动作同名（沿用既有口径）。
- **侧栏**：surface-0 底；项 hover=surface-3；当前项=--dg-accent-nav 全圆胶囊 + 白字 + 图标同白；分组标题 --dg-text-3、12px、不加字距装饰。
- **表格**：表头=surface-2，表体=surface-1；单元格 hover 是 surface-3 与底色**合成后的不透明色**（naive-ui 按 tableColorHover 合成，theme.ts 不直接覆盖 tdColorHover）。固定列贴在别的列上面，只能靠单元格背景遮住下层，半透明底会让被盖住的文字透出来、和按钮叠在一起（2026-12-19 站点列表实测）。
- **顶栏**：surface-1 底 + 底边 1px --dg-line；标题 15px/600。
- **焦点环**：2px --dg-accent-nav，offset 2px（键盘可见）。
- **空态/错误态**：surface-1 卡内居中，图标 --dg-text-3，文案说下一步动作（沿用「说人话」口径）。

## 4. 环境管理页重做

### 4.1 清单卡（修重叠）

网格 `repeat(auto-fill, minmax(320px, 1fr))`，gap 16。卡内结构固定四行区，**版本与升级标记独立成行，永不与标题同行**：

```
┌────────────────────────────────────────┐
│ [logo 40]  PHP-FPM              ● 运行中 │
│            PHP FastCGI 进程管理器（2 行截断）│
│ 2.8.3+93ubuntu2   [有新版本可升]          │
│                              [设置]     │
└────────────────────────────────────────┘
```

- 标题行：logo + 名称（单行 ellipsis，min-width:0）+ 右侧状态点组（flex 不压缩）。
- 描述行：--dg-text-2、12px、`-webkit-line-clamp: 2`。
- 版本行：版本 chip（等宽）+ 升级 warning chip；两 chip 允许换行但整行独立。
- 动作行：右下按钮；未安装卡显示「安装」主按钮。
- 删除 `.rail` 彩色边条；EnvLogo 底色改 surface-2 + 1px --dg-line，字形保留厂商色（降为 85% 不透明），不再按厂商色铺卡底/描卡边。
- 任务进行中：标题行状态点换 --dg-warn + 「任务进行中」chip（等宽数字若含进度）。

### 4.2 详情头（修过亮）

- 容器：surface-1 + 1px --dg-line + 10px 圆角；**背景禁止任何渐变/浅色实底**（删除对 `var(--n-color)` 与 color-mix 填底的依赖）。
- 左：logo 48；中：名称 20px/650 --dg-text-1，meta 行=版本 chip（等宽）+ 状态点 chip + 自启 chip；右：动作组（启动/停止/重启按钮组 + 自启开关 + 卸载危险 ghost）。
- 页签与内容区卡片沿用组件规则；「版本」页签的升级提示用 --dg-warn 语义 chip + 一行说明文字。

## 5. 侧栏图标订正

- `services` / `server` → **PowerOutline**（启停/自启是该页主动作；原 ServerOutline 为椭圆堆叠鼓形，被误读为数据库）。
- `database` → **ServerOutline**（鼓形=数据库的正宗字形；原 DiscOutline 圆盘语义不符）。
- 其余映射不动；兜底 AppsOutline 不变。映射表注释同步订正说明。

## 6. 视图层清扫清单（硬编码色 → 令牌变量）

env-mgmt/detail.vue、env-mgmt/index.vue、env-mgmt/EnvLogo.vue、site-mgmt/components/SiteDetailDrawer.vue、components/AppTerminal.vue、docker/components/LogFollowCard.vue、monitoring/components/ResourceBar.vue、file-manager/index.vue、app-mgmt/AppProjectsPane.vue、site-mgmt/components/RollbackDiffModal.vue、file-manager/components/DirBrowser.vue、docker/components/ContainerTerminalModal.vue、docker/components/AppsTab.vue 等：把 `#18a058 / #d03050 / #d97600 / rgba(128,128,128,*)` 等写死值替换为 `var(--dg-run/stop/warn/surface-3)`；终端组件的黑底白字保留但改用 surface-0/text-1 变量。清扫以 grep `#[0-9a-fA-F]{6}|rgba?\(` 归零为目标（确需保留的厂商 logo 字形色除外，集中在 EnvLogo 的 PATHS 配色表）。

## 7. 验收

1. `npm run typecheck` / `npm run test` / `npm run build` 全绿；e2e 21/21。
2. 截图基建 `E:\Temp\dg-theme`（内嵌二进制 + headless Edge）：暗/亮 × {/env、/env/php-fpm、/settings、/sites、/monitoring} 各截图，人工核对：无浅色实底头图、无标签重叠、状态点+文字成对、侧栏胶囊唯一重彩。
3. vitest 源码断言：detail.vue 的 .hero 不含 color-mix 填底与 var(--n-color)；index.vue 无 .rail；tile 版本行独立；MainLayout 的 MENU_ICONS 中 services→PowerOutline、database→ServerOutline。
4. F-01~F-07 门禁复扫 0 新增命中；文案零变化（本轮只改视觉，不改用户可见文字——chip 文字沿用现状）。
5. 字体守卫 `src/__tests__/fonts.test.ts` 全绿；变异检验：界面文案加一个子集外的字、源码里连外部字体地址，各一处都能被抓住（v1.1）。
6. 构建产物 `dist/assets/` 含 10 个 woff2；`index.html` 的两条预加载指向带哈希的产物地址，首屏字体请求 2 个共约 295 KB（v1.1）。
7. 实页截图与样张：中文为 Noto Sans SC、英文数字为 Roboto（CDP `CSS.getPlatformFontsForNode` 逐元素核对），界面文字无回退到系统字体（v1.1）。

## 8. 不做

- 不改信息架构、路由、交互流程与接口契约。
- 不改 favicon 品牌色（墨青/朱红取样源不动）。「不引 webfont」一项自 v1.1 起由 §2.1 的自托管方案取代（用户追加）。
- 不做动效重设计（沿用现行 MD 曲线与过渡时长）。
- 环境包管理功能（/pipeline 增量）不在本规格内，其 PageSpec 页签视觉遵循本规格第 3/4 节。
