# 界面文案 i18n（简中 / 英文）

v0.8.0 双语文案基建：零第三方依赖，源语言是简体中文（`zh-CN`，默认），英文是 `en-US`。
后端口径见 `api-account-auth.md` v2.7 §3.4「错误消息语言」与 `api-panel-core.md` v3.7 D-P27。
前端约定：

- 源文案直接写在代码里（中文原文），用 `t('中文原文')` 取当前语言文案；
- 字典键 = 中文原文（**逐字一致**，含标点与 `{name}` 占位符），值 = 英文；
- 同一中文原文在不同语境需要不同英文时（如按钮「关闭」=Close、状态「关闭」=Off），用第三参数语境：`t('关闭', undefined, 'state')`，字典键写作 `'关闭 [state]'`（zh-CN 仍返回中文原文；en-US 优先查语境词条，没有则回落基础译文）；
- 当前语言来自账号偏好（`GET /panel/language/get`）或未登录页的面板默认语言（`GET /auth/init/check` 的 `lang`），切换后无需刷新；
- 字典条目不得在模块加载时固化：`t` 必须在模板 / `computed` / 函数调用期求值。模块顶层常量表用 `translatedRecord(raw)` 包一层（返回带 getter 的只读记录）或在函数/计算属性里再调 `t`。

## 1. API（`src/i18n/index.ts`）

```ts
import { t, currentLang, setLang, isLang, translatedRecord } from '@/i18n'
import type { Lang } from '@/i18n'

// Lang = 'zh-CN' | 'en-US'
// currentLang: Ref<Lang>，默认 'zh-CN'（响应式）
// setLang(lang: Lang): void —— 切换语言（非法值忽略）
// t(msg: string, params?: Record<string, string | number>, ctx?: string): string
//   zh-CN → 返回 msg 原文并做 {name} 插值
//   en-US → 查英文字典；命中返回英文并插值；未命中回落中文并在开发期 console.warn（同一键只警告一次）
//   ctx（可选语境）→ en-US 先查 `${msg} [${ctx}]` 词条，未定义时回落基础词条
// translatedRecord<T>(raw: T): T —— 把 { key: '中文原文' } 转成按当前语言取值的 getter 记录
```

### 语境词条

同一个中文词在按钮与状态等不同语境下英文不同（例：按钮「关闭」= Close，开关/模式状态「关闭」= Off）：

```ts
t('关闭')                              // en-US → 'Close'
t('关闭', undefined, 'state')          // en-US → 'Off'（查 '关闭 [state]'）；zh-CN 仍是 '关闭'
// core.ts
'关闭 [state]': 'Off',
'开启 [state]': 'On',
```

### 插值占位符

- 写法：`t('已选择 {count} 个文件', { count: 3 })`；占位符正则 `\{([A-Za-z0-9_]+)\}`。
- 参数键用英文/数字/下划线；`params` 中没有对应键的 `{...}` 原样保留（避免误伤 JSON/代码片段）。
- 字典键里保留占位符原样（中文用 `{name}`，英文值也用同名占位符，不要求语序一致）：

```ts
// core.ts
'已保存，重启服务后生效（变更已记入审计）': 'Saved. Restart the panel service to apply (recorded in the audit log).'
'请求过于频繁，请 {seconds} 秒后再试': 'Too many requests. Try again in {seconds} seconds.'
```

### 在 Vue / TS 里怎么用

```vue
<script setup lang="ts">
import { computed } from 'vue'
import { t, currentLang } from '@/i18n'
import { dictItem, PANEL_ROLE } from '@/types/enums'

// 模板 / computed 里直接调用，切语言自动刷新
const title = computed(() => t('面板设置'))
// 字典标签是响应式的（DictItem.label 是 getter，经 t 取值）
const role = computed(() => dictItem(PANEL_ROLE, 'admin').label)
</script>

<template>
  <n-card :title="t('外观')">
    <p>{{ t('选择会记在你的账号上。') }}</p>
    <n-select :placeholder="t('请选择')" />
  </n-card>
</template>
```

TS 里（非模板）的即时文案在**调用处**再调 `t`：

```ts
// ✗ 模块加载时固化（切语言不跟着变）
// const MSG = t('已保存')
// ✓ 函数 / 计算属性里求值
function saveToast(): string { return t('已保存') }
// ✓ 模块顶层的文案映射表：用 translatedRecord 包一层（属性访问时才是当前语言）
export const NAV_TEXT = translatedRecord({
  loading: '正在加载页面…',
  network: '页面没加载出来。请检查网络后再点一次'
})
```

后端返回的 `message` / `fields[].message` 已按账号语言输出，直接展示，不要再次 `t()`。

### 响应式字典标签（`src/types/enums.ts`）

所有字典项的 `label` 都是 getter，经 `t(中文原文)` 取值。模板/计算属性里访问 `dictItem(...).label` 或 `MAP[key].label` 会自动跟随语言；不要在模块顶层缓存 `.label` 的字符串。

## 2. 字典文件结构

```
src/i18n/
  index.ts                # i18n 核心（t / currentLang / setLang / translatedRecord）
  README.md
  locales/en-US/
    core.ts               # 共享层（本阶段维护）
    panel-auth.ts         # 空 stub（待文案子代理）
    site-mgmt.ts          # 空 stub
    database-mgmt.ts      # 空 stub
    misc.ts               # 空 stub
    monitor.ts            # 空 stub
    file-cron.ts          # 空 stub
    docker-env.ts         # 空 stub
    firewall-app.ts       # 空 stub
    migration.ts          # views/migration/**、types/migration.ts、types/enums.ts migration 字典
    security.ts           # views/security/**、types/security.ts、types/enums.ts server-security 字典
    index.ts              # 合并全部 + 冲突检测 helper（detectDictionaryConflicts / mergeDictionaries）
```

`locales/en-US/index.ts` 导出：
- `EN_US_DICT`：合并后的英文总字典；
- `DICTIONARY_GROUPS`：分组名 → 字典；
- `detectDictionaryConflicts(groups)`：同一中文键出现在多个分组且译文不同时返回冲突列表（供测试/排查）；
- `mergeDictionaries(groups)`：按分组顺序合并，先出现者生效，冲突时 `console.warn`。

每个分组文件 `export default` 一个 `Record<string, string>`，只放**用户可见文案**。

### 分组字典对应目录

| 分组 | 负责范围 |
|------|----------|
| `core.ts` | 共享层：`layouts/`、`router/`、`stores/`、`api/`、`types/enums.ts`、`composables/`、`utils/`、`components/`、`App.vue`、`main.ts`、`views/panel-core/settings/**`、`views/help/**`、`types/help.ts`、`utils/helpSearch.ts`（help 新增文案归入 core.ts，api-help.md §3.1）；全局术语、路由 `meta.title`、菜单标题（中文原文）、通用按钮/错误文案 |
| `panel-auth.ts` | `views/account-auth/**`、`views/panel-core/**`（settings 除外）、`views/common/**`、`types/auth.ts`、`types/panel.ts`、`api/auth.ts`、`api/panel.ts` 中待翻译文案 |
| `site-mgmt.ts` | `views/site-mgmt/**`、`types/site.ts` |
| `database-mgmt.ts` | `views/database-mgmt/**`、`views/db-tools/**`、`types/database.ts`、`types/dbtool.ts` |
| `misc.ts` | 其余模块与公共类型：`views/service-mgmt/**`、`views/terminal/**`、`views/k8s/**`、`views/deploy/**`、其余 `types/*.ts`、`utils/*` 等 |
| `monitor.ts` | `views/monitoring/**`、`types/monitoring.ts` |
| `file-cron.ts` | `views/file-manager/**`、`views/cron-backup/**`、`types/file.ts`、`types/cron.ts` |
| `docker-env.ts` | `views/docker/**`、`views/env-mgmt/**`、`types/docker.ts`、`types/env.ts` |
| `firewall-app.ts` | `views/firewall/**`、`views/app-mgmt/**`、`types/firewall.ts`、`types/app.ts` |
| `migration.ts` | `views/migration/**`、`types/migration.ts`、`types/enums.ts` migration 字典 |
| `security.ts` | `views/security/**`、`types/security.ts`、`types/enums.ts` server-security 字典（菜单标题归 `core.ts`） |

### 如何加词条

1. 在对应分组文件里加一行：`'中文原文': 'English text'`，键必须与代码里 `t('...')` 的中文**逐字一致**（空格、标点、全半角、占位符都算）。
2. 同一个中文原文只能有一个英文值；多个分组出现同一键且译文不同 → `index.ts` 合并时 `console.warn` 冲突（`detectDictionaryConflicts` 可测）。
3. 不要改已有英文文案的术语：见下方术语表。
4. 运行 `cd frontend && npx vue-tsc --noEmit && npx vitest run`；测试会覆盖 `t`、插值、回落与字典冲突。

## 3. 英文文案口径

- 说人话，直白、短句，与现有中文同样克制；无 AI 味、无营销腔、无感叹号。
- 按钮/标签：首字母大写（`Save`、`Cancel`、`Follow system`、`Appearance`）；句末不加句号。
- 提示/说明/句子：用完整句，句末加句号；ASCII 标点。
- 技术标识（`nginx`、`MySQL`、`ACME`、`HTTP-01`、`DNS-01`、`systemctl restart dougong`、`trusted_proxies`、`DOUGONG_TRUSTED_PROXIES`）原样保留。
- 中文全角标点在英文里换成 ASCII（`，` → `, `，`（`）` → ` (...)`，`：` → `: `）。

### 统一术语表

| 中文 | English |
|------|---------|
| 系统监控 | Monitoring |
| 监控概览 | Overview |
| 历史趋势 | History |
| 网站管理 | Sites |
| SSL 证书 | Certificates |
| 数据库 | Databases |
| 数据库工具 | DB Tools |
| 终端 / Web 终端 | Terminal |
| 防火墙 | Firewall |
| 计划任务 | Cron |
| 备份 | Backups |
| 容器管理 | Containers |
| 一键部署 | Deploy |
| Kubernetes | Kubernetes |
| 环境管理 | Environments |
| 面板设置 | Settings |
| 用户管理 | Users |
| 用户与安全 | Users & Security |
| 在线会话 | Sessions |
| 审计日志 | Audit Log |
| 文件管理 | Files |
| 回收站 | Trash |
| 服务管理 | Services |
| 个人安全设置 | Security Settings |
| 外观 | Appearance |
| 界面语言 | Language |
| 明暗模式 | Theme / Light & dark |
| 配色主题 | Color theme |
| 木构 · 暖调 | Wood · Warm |
| 靛蓝 · 冷调 | Indigo · Cool |
| 明亮 · 青绿 | Bright · Teal |
| 跟随系统 | Follow system |
| 浅色 | Light |
| 深色 | Dark |
| 管理员 | Admin |
| 只读 | Read-only |
| 已保存 | Saved |
| 保存 | Save |
| 取消 | Cancel |
| 关闭 | Close |
| 重试 | Retry |
| 复制 | Copy |
| 绑定 | Bind |
| 解绑 | Unbind |
| 登出 | Log out |

## 4. 哪些不翻

- 代码注释、变量/字段名、接口路径、枚举值、提交给后端的值（如 `zh-CN`、`wood`、`admin`）。
- 服务端日志、审计 `detail`、外部命令原始输出（`nginx -t`、`systemctl` 输出等）。
- 错误码符号（`AUTH_001`、`PANEL_006` 等）与技术标识、版本号、文件路径、用户数据（用户名、站点名、容器名等）。
- 设计文档不翻译。
- 品牌词「斗拱 / Dougong」保留；界面品牌名 `斗拱面板` → `Dougong Panel`。
