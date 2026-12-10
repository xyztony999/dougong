# fix 轮报告：env-mgmt + panel-core 用户实测反馈五项（2026-12-10）

> fix 模式（session 轨；子代理额度仍用尽，主会话执行）。入口=用户 v0.7.1 上线实测反馈：
> ①关于页太空 ②内存等配置应只填数字、单位固定 ③进环境详情的 loading 圈只有一半
> ④bun/pnpm 可用版本优先稳定版、测试版单独列 ⑤PHP-FPM「已加载扩展有值但清单为空」。
> 用户拍板：关于页三卡布局（后端补运行环境字段）+ 其余四项按方案；无 D0、无新增接口。

## 1. 问题陈述与根因

| # | 现象 | 根因 | 定性 |
|---|------|------|------|
| ① | 关于页只有一张小版本卡，右侧大片空白 | 页面本就只有一张卡（v1.0 设计），信息量不足 | UX 增强 |
| ② | 内存上限/上传大小输入框里连单位一起填（128M/64m） | 常用项大小类字段是自由文本控件，取值语义带单位 | UX 缺陷 |
| ③ | loading 圈冻在半弧 | App.vue 的 `prefers-reduced-motion` 全局兜底把动画压到 0.01ms，naive-ui 旋转指示被冻结（用户系统开启减少动效）；冻结帧恰好是半弧 | 缺陷（无障碍兜底误伤工作指示） |
| ④ | 「其他版本」混着 beta/rc | /env/package/versions npm 三通道按发布序倒排，未区分预发布 | UX 增强 |
| ⑤ | PHP 已加载扩展有值、清单为空 | **不是缺陷**：`php -m` 是内置组件（不能单独卸载）；清单=可管理的扩展包（apt 系按设计只列带版本段的真实扩展包，基础包滤掉）；这台服务器一个扩展包都没装，空是真实状态。空态文案没讲清 | 文案问题 |

## 2. 改了什么

**后端（3 处 + 测试）**

- `service/panel/version.go`：GET /panel/system/version data 增 4 个只读运行环境字段
  `goVersion`（runtime.Version）/`os`/`arch`/`startedAt`（包初始化时刻 RFC3339）——api-panel-core v3.5 additive。
- `service/envmgmt/config.go`：settingDef +Unit；五个大小类字段带单位
  （nginx client_max_body_size=m、php memory_limit/upload_max_filesize/post_max_size=M、redis maxmemory=mb）；
  profile settings[] 每项 +unit（additive）、读取剥本字段单位回显数字（`displaySettingValue`）；
  保存正整数自动补单位（`storeSettingValue`，256→256M），0（=不限制）/-1/异单位（1G/512k）原样进出。
- `service/envmgmt/package_versions.go`：PackageVersionDTO +`prerelease:boolean`；
  npm 三通道列表改「稳定版在前、测试版在后」（各段内保持新→旧，`stableFirst`/`isNpmPrerelease`：
  semver 去构建元数据后主段带 `-` 即测试版）；截断注记同步写明。distro/pip 恒 false。
- 新增测试：`package_versions_test.go`（判定与排序表驱动）、`version_test.go`（运行环境字段）、
  `config_test.go` +单位往返与保存接线两例、`v07_config_test.go` 提示断言随新口径更新。

**前端（5 处 + 测试）**

- `App.vue`：减弱动效兜底豁免两处工作指示旋转（`.n-spin--rotate`、`.n-base-loading__container`），其余动效照旧尊重系统偏好。
- `views/env-mgmt/detail.vue`：设置控件新增 number 形态——`n-input-number`（无步进按钮）+ 固定 MB 后缀
  （M/m/mb 统一显示 MB）；当前值不是（负）整数时回退文本框原样编辑。
- `views/env-mgmt/components/EnvPackagePane.vue`：版本下拉分「稳定版 / 测试版（预发布）」两组；
  PHP 空清单在 loadedExtensions 非空时改解释性文案（不再是通用「清单为空」）。
- `views/panel-core/about/index.vue`：三卡布局（版本信息 / 运行环境 / 项目）；
  运行环境卡展示 Go 版本/操作系统/架构/已运行（30 秒自刷）；项目卡带开源地址与问题反馈外链。
- `types/panel.ts`、`types/env.ts` 契约类型同步；新增 `views/panel-core/__tests__/about.test.ts`
  （三方同源 + 豁免断言）、`envPackageV071.test.ts` 增 fix 轮三组跨层源码断言（含读后端
  package_versions.go / config.go）。

**设计文档与 INDEX**

- api-panel-core.md v3.4→v3.5（4.1.4 端点行 + 更新记录 v3.5 行，field_added）。
- api-env-mgmt.md v1.9→v1.10（D-22 大小类字段单位、D-31⑤ 稳定版优先，更新记录 v1.10 行）。
- PageSpec admin panel-core v1.8→v1.9（5.2 关于页三卡布局表）。
- INDEX.md：env-mgmt 与 panel-core 两处 validation 行尾追加 fix 轮结论（引号纪律：锚点取行尾
  `" }`，首版截断少一字导致游离引号已被 `index_fix2.py` 修复并复跑引擎检查）。

## 3. 验证了什么（fix 轻量验证四项）

1. **编译**：`go build ./...` + `go vet`（envmgmt/panel 两包）exit 0；前端 `vue-tsc --noEmit` 0、`vite build` 31.5s 成功。
2. **受影响的测试**：后端 `make test-linux PKG=./internal/service/envmgmt`、`PKG=./internal/service/panel` 全绿
   （含新增单位往返/稳定优先/运行环境字段用例；既有 TestRedisMaxmemoryHint 随新提示口径同步）；
   前端全量 vitest 69 文件 1169 用例全绿（含新增跨层断言；字体守卫曾报缺字「遵」，
   已按零重建经验改措辞「以 GPL-3.0 发布」消除）。
3. **改动面规则扫描**：`make check-noshell` 阻断 0（豁免 1 项既有）；泄漏扫描工作树 0 命中。
4. **契约核对**：api-env-mgmt v1.10 / api-panel-core v3.5 与实现逐字对齐（前端跨层测试直接读
   后端源码断言 `prerelease`、`storeSettingValue` 接线、`goVersion/os/arch/startedAt` 三方同源）；
   engine-cli check 11 pass / 0 warn。

## 4. 没验证什么

- 全量后端测试（只跑了 envmgmt/panel 两包；全量 60 包回归归发版前门禁）。
- 全量规则扫描与覆盖率（沿 fix 口径不跑；升级时用 /validate）。
- 浏览器实测（关于页三卡、设置数字控件、版本分组、旋转圈豁免——用户系统需开启减少动效才复现③；
  待用户在面板里点一遍，或随 v0.7.2 发版验收）。

## 5. 待跟进项

- 发版时机等用户指令；按攒批规则本批进 v0.7.2（fix→patch）。
- 版本分组只覆盖 npm 三通道；pip 源的预发布（PEP 440）如需同样分组另起小轮（用户未要求）。
- INDEX 追加首版的游离引号教训已并入记忆（C-10 第五种踩法的补充：`" }` 是三个字符）。

## 6. 更正与补齐（2026-12-10 晚）

- 本报告第 2 节「设计文档与 INDEX」所述的三份文档同步，首发提交（976c738，随 v0.7.2）实际只落了
  版本号头一行——同步脚本对同一文件的多条编辑各自基于原始内容计算、写回时只保留了第一条，
  端点行/最后更新/更新记录行/D-22 与 D-31 追加/5.2 三卡整块全部漏写。已用幂等脚本补齐并逐标记复核
  （api-panel-core v3.5 的 4 项、api-env-mgmt v1.10 的 4 项、PageSpec 5.2 整块 + 后续订正注记均在位）；
  代码与测试不受影响（跨层断言读的是代码事实）。
- 关于页在用户验收后追加一轮排版调整：页面列水平居中（此前 max-width 已生效但未居中，卡列贴左）、
  卡上方加品牌行（logo/名称/口号移出卡片）、项目卡补「版本历史」「参与贡献」外链与技术栈一行；
  字体子集随新文案重建（技术献贡四字入集，首屏 302 KB）。PageSpec 5.2 已加订正注记。
