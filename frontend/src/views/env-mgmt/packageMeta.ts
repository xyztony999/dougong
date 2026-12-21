/**
 * 「包与扩展」页签的纯函数（PageSpec env-mgmt v1.8 4.2.10，用户裁决增补）：包名白名单、
 * 各管理器文案、版本标注、代装注记解析——全部无副作用，便于直接测。
 * 原则：面板依赖警示文案、版本新旧关系一律取服务端下发，前端不复制清单、不自行比较版本号。
 */
import type {
  EnvPackageTaskDetail,
  EnvPackageUpdateItem,
  EnvPackageVersionItem
} from '@/types/env'
import type { EnvTaskAction, PackageManager, PackageManagerFamily } from '@/types/enums'
import { PACKAGE_MANAGER } from '@/types/enums'
import { t } from '@/i18n'

/** 批量卸载单次包数上限（api D-28 编译期常量；超限入口禁用，服务端 AUTH_012 兜底） */
export const PKG_BATCH_UNINSTALL_MAX = 20

// npm 系包名白名单（与服务端 packageNamePatterns 同源同值，D-29）。首字符类不含连字符：
// 首字符恒非 -，杜绝包名被当成命令选项（服务端实现同口径）。
const NPM_NAME_RE = /^(@[a-z0-9~][a-z0-9-._~]*\/)?[a-z0-9~][a-z0-9-._~]*$/
// PECL 包名白名单（api v1.12 常量 PECL_NAME_PATTERN；首字符字母杜绝 - 选项注入）
const PECL_NAME_RE = /^[A-Za-z][A-Za-z0-9_.-]{0,63}$/

const packageNamePatterns: Record<PackageManager, RegExp> = {
  pip: /^[A-Za-z0-9]([A-Za-z0-9._-]*[A-Za-z0-9])?$/,
  npm: NPM_NAME_RE,
  bun: NPM_NAME_RE,
  pnpm: NPM_NAME_RE,
  pecl: PECL_NAME_RE,
  distro: /^php([0-9.]+)?-[a-z0-9][a-z0-9.+-]{0,63}$/
}

/**
 * 包名是否通过该管理器的白名单（前端即时校验；服务端同正则兜底）。
 * 输入先去首尾空白——输入框里的误粘贴空格不算包名的一部分。
 */
export function validPackageName(manager: PackageManager, name: string): boolean {
  const t = name.trim()
  if (t === '') return false
  if (packageNamePatterns[manager]?.test(t) !== true) return false
  if (manager === 'pip') return t.length <= 128 // PEP 503 规范名
  if (manager !== 'distro') return t.length <= 214 // npm 系包名长度上限
  return true
}

/** 包名不合白名单时输入框下方的规则说明（按管理器说人话） */
export function packageNameRuleText(manager: PackageManager): string {
  if (manager === 'pip') {
    return t('包名由字母、数字、点、下划线、连字符组成，首尾是字母或数字，如 requests、Flask')
  }
  if (manager === 'distro') {
    return t('填 PHP 扩展包名，以 php 开头，如 php-redis、php8.3-xdebug')
  }
  if (manager === 'pecl') {
    return t('PECL 扩展包名以字母开头，由字母、数字、点、下划线、连字符组成，最多 64 个字符，如 redis、imagick')
  }
  return t('包名用小写字母、数字、连字符、点、下划线，不以连字符开头；可用 @范围/ 前缀，如 typescript、@vue/cli')
}

/** 管理器显示名：distro 带上实际族（apt/dnf/yum），其余为 npm / bun / pnpm / pip */
export function managerLabel(manager: PackageManager, family: PackageManagerFamily | null): string {
  const label = PACKAGE_MANAGER[manager]?.label ?? manager
  if (manager !== 'distro' || family === null) return label
  return t('{label}（{family}）', { label, family })
}

/**
 * 未检出的管理器旁是否给「安装」入口：只有 bun / pnpm 能由面板代装，且代装要经 npm——
 * npm 自身未检出时没有安装通道，只留说明文字。
 */
export function canProxyInstall(manager: PackageManager, npmAvailable: boolean): boolean {
  return (manager === 'bun' || manager === 'pnpm') && npmAvailable
}

/** 未检出管理器的说明文字（按缺席原因说清楚下一步） */
export function missingManagerNote(manager: PackageManager, npmAvailable: boolean): string {
  if (manager === 'npm') return t('未检测到 npm，重新安装 Node 后可恢复')
  if (!npmAvailable) return t('未检测到 {manager}，需先有 npm 才能由面板安装', { manager })
  return t('未检测到 {manager}', { manager })
}

/** 安装弹窗说明行（按管理器区分，PageSpec 4.2.10） */
export function installNoteText(manager: PackageManager): string {
  if (manager === 'pip') {
    return t('安装到系统 Python（python3 -m pip），不指定版本时装最新版')
  }
  if (manager === 'distro') {
    return t(
      '经系统包管理器安装 PHP 扩展包，包名形如 php-redis；Ubuntu/Debian 上会连同真实扩展包（phpX.Y-redis）一起安装，清单里显示的是后者'
    )
  }
  if (manager === 'pecl') {
    return t('经 PECL 源码编译安装到所选 PHP 版本；面板会自动准备编译依赖，完成提示重启 PHP-FPM 生效')
  }
  return t('全局安装（-g），不指定版本时装最新版')
}

/** 包名输入框占位（按管理器给示例） */
export function packageNamePlaceholder(manager: PackageManager): string {
  if (manager === 'pip') return t('如 requests')
  if (manager === 'distro') return t('如 php-xdebug')
  if (manager === 'npm') return t('如 yarn')
  if (manager === 'pecl') return t('如 redis')
  return t('如 typescript')
}

/**
 * 版本下拉项的新旧标注——取服务端 relation（前端不自行比较版本号）；
 * relation=null（未装或服务端比较不了）只显示版本号、不虚构。
 */
export function versionRelationLabel(relation: EnvPackageVersionItem['relation']): string {
  if (relation === 'same') return t('当前')
  if (relation === 'newer') return t('更新')
  if (relation === 'older') return t('更旧')
  return ''
}

/**
 * 代装 bun/pnpm 完成后要告知的全局命令目录：取任务输出的 [note] 注记行
 * （服务端在安装成功后写入）；取不到返回空串，调用方不虚构目录。
 */
export function globalCommandDirOf(outputTail: string): string {
  const m = outputTail.match(/^\[note\] 全局命令目录：(.+?)；/m)
  return m === null ? '' : m[1]
}

/** 是否为「代装 bun/pnpm」任务（经 npm 全局安装管理器本体） */
export function isProxyInstallTask(
  task: Pick<EnvPackageTaskDetail, 'manager' | 'action' | 'packageNames'>
): boolean {
  if (task.manager !== 'npm' || task.action !== 'install') return false
  const only = task.packageNames
  return only.length === 1 && (only[0] === 'bun' || only[0] === 'pnpm')
}

/** 包名列的简写：单包直显；两包「a、b」；三个及以上「a、b 等 N 个」 */
export function packageNamesBrief(names: readonly string[]): string {
  if (names.length <= 2) return names.join(t('、'))
  return t('{names} 等 {n} 个', {
    names: names.slice(0, 2).join(t('、')),
    n: names.length
  })
}

/** 动作在包语境的动词：安装 / 升级 / 卸载（与「安装包/升级包/卸载包」同取值域） */
export function packageActionVerb(action: EnvTaskAction): string {
  if (action === 'upgrade') return t('升级')
  if (action === 'uninstall') return t('卸载')
  return t('安装')
}

/** 在途横幅文案：「安装 typescript 进行中」 */
export function inFlightBannerText(
  action: EnvTaskAction,
  names: readonly string[],
  version: string | null
): string {
  const target = version === null || version === '' ? '' : ` ${version}`
  return t('{action} {names}{version} 进行中', {
    action: packageActionVerb(action),
    names: packageNamesBrief(names),
    version: target
  })
}

/** 任务成功后的结果文案（页签内结果 toast / 结果态横幅共用） */
export function packageTaskDoneText(task: EnvPackageTaskDetail): string {
  const suffix = task.version === null ? '' : ` ${task.version}`
  return t('{action} {names}{version} 完成', {
    action: packageActionVerb(task.action),
    names: packageNamesBrief(task.packageNames),
    version: suffix
  })
}

/** 任务失败后的结果文案（失败原因原文由调用方另起一行呈现） */
export function packageTaskFailedText(task: EnvPackageTaskDetail): string {
  const suffix = task.version === null ? '' : ` ${task.version}`
  return t('{action} {names}{version} 失败', {
    action: packageActionVerb(task.action),
    names: packageNamesBrief(task.packageNames),
    version: suffix
  })
}

/** 代装完成说明（面板不改 shell 配置、不执行 pnpm setup——目录加入 PATH 由用户自行处理） */
export function proxyInstallDoneText(manager: 'bun' | 'pnpm', commandDir: string): string {
  if (commandDir === '') return t('已安装 {manager}', { manager })
  return t(
    '已安装 {manager}。它的全局命令目录是 {dir}，在终端里直接使用需要把该目录加入 PATH',
    { manager, dir: commandDir }
  )
}

/**
 * php_fpm 扩展任务终态后的生效提示（不自动重启，D-30）：服务在运行 → 提示重启生效；
 * 服务未运行 → 扩展在下次启动时生效（不渲染重启按钮）。
 */
export function phpExtEffectText(serviceRunning: boolean | null): string {
  return serviceRunning === true
    ? t('如需让扩展生效，请重启 PHP-FPM 服务')
    : t('服务当前未运行，扩展将在服务下次启动时生效')
}

/** 包名本地筛选：大小写不敏感的包含匹配（清单全量下发，筛选不请求服务端） */
export function matchPackageFilter(name: string, keyword: string): boolean {
  return name.toLowerCase().includes(keyword.trim().toLowerCase())
}


/** ---- v1.12 包管理增强（D-37~D-39） ---- */

/** PECL 通道不可用原因（ENV_016 data.reason）→ 用户可读文案（PageSpec 4.2.10 / 增量错误映射） */
export function peclUnavailableText(reason: string | null): string {
  switch (reason) {
    case 'unsupported_distro':
      return t('该系统暂不支持 PECL 扩展')
    case 'version_not_installed':
      return t('请先安装该 PHP 版本')
    case 'pecl_tool_missing':
      return t('PECL 命令不可用')
    case 'build_tools_missing':
      return t('缺少编译工具链（cc / make），请先在服务器上安装')
    default:
      return reason !== null && reason !== '' ? reason : t('PECL 扩展通道不可用')
  }
}

/** 非 Debian/Ubuntu 时 PECL 通道的灰字说明（不可选） */
export const PECL_UNSUPPORTED_NOTE = '该系统暂不支持 PECL 扩展通道（二期）'

/**
 * 批量安装 / 批量升级的包名输入解析：按空白、逗号、分号切分（支持逐行输入），去空去重保序。
 */
export function parseBatchPackageInput(raw: string): string[] {
  const parts = raw
    .split(/[\s,，;；]+/)
    .map((x) => x.trim())
    .filter((x) => x !== '')
  return [...new Set(parts)]
}

/** 批量输入中不通过白名单的包名（逐项校验；服务端 AUTH_012 field=packageNames 同规则兜底） */
export function invalidBatchPackages(manager: PackageManager, names: readonly string[]): string[] {
  return names.filter((n) => !validPackageName(manager, n))
}

/**
 * 「检查更新」结果的逐包标注文本（PageSpec 4.2.10 v1.10）：
 * true=可升级到 {latest} / null=无法判断 / false=已是最新（空白，不渲染）
 */
export function upgradeAvailabilityLabel(item: EnvPackageUpdateItem | undefined): string {
  if (item === undefined) return ''
  if (item.upgradeAvailable === true) {
    return t('可升级到 {latest}', { latest: item.latest ?? '' })
  }
  if (item.upgradeAvailable === null) return t('无法判断')
  return ''
}

/** 检查结果时间说明（PageSpec 4.2.10：distro 标明基于本机包索引；联网通道无此句） */
export function upgradeCheckNoteText(indexBased: boolean, timeText: string): string {
  return indexBased
    ? t('检查于 {time} · 基于本机包索引（升级会先刷新索引）', { time: timeText })
    : t('检查于 {time}', { time: timeText })
}

/** 依赖树节点标签：`name` 或 `name@version`（版本为空时只显示名称） */
export function treeNodeLabel(node: { name: string; version: string }): string {
  return node.version === '' ? node.name : `${node.name}@${node.version}`
}
