/**
 * help 构建/校验共享常量（api-help.md v1.0 §3.4 / §3.6.2 / §3.6.3）。
 * 全部为编译期常量，不读取环境、不访问网络。
 */

export const HELP_SCHEMA_VERSION = 1

/** 文档分类固定顺序（help_doc_category 9 值） */
export const HELP_DOC_CATEGORIES = [
  'quick_start',
  'module_manual',
  'reference',
  'error_codes',
  'faq',
  'troubleshooting',
  'security',
  'changelog',
  'migration'
]

/** 分类标题（构建期常量；中英各一套，不落 UI 字典） */
export const HELP_CATEGORY_TITLES = {
  'zh-CN': {
    quick_start: '快速开始',
    module_manual: '功能手册',
    reference: 'CLI 与配置参考',
    error_codes: '错误码大全',
    faq: '常见问题',
    troubleshooting: '排障指南',
    security: '安全与权限',
    changelog: '更新日志',
    migration: '迁移指南'
  },
  'en-US': {
    quick_start: 'Quick start',
    module_manual: 'Module manual',
    reference: 'CLI and configuration reference',
    error_codes: 'Error codes',
    faq: 'FAQ',
    troubleshooting: 'Troubleshooting',
    security: 'Security and permissions',
    changelog: 'Changelog',
    migration: 'Migration guide'
  }
}

export const HELP_DOC_LANGS = ['zh-CN', 'en-US']

/** 已发布模块覆盖清单（18 个，coverage.json 模块集合必须与之相等） */
export const HELP_PUBLISHED_MODULES = [
  'account-auth',
  'panel-core',
  'monitoring',
  'service-mgmt',
  'file-manager',
  'site-mgmt',
  'database-mgmt',
  'terminal',
  'firewall',
  'docker-mgmt',
  'cron-backup',
  'env-mgmt',
  'db-tools',
  'app-mgmt',
  'k8s-mgmt',
  'migration',
  'help',
  'server-security'
]

/** 错误码码族固定顺序（HELP_ERROR_FAMILY_ORDER） */
export const HELP_ERROR_FAMILY_ORDER = [
  'AUTH',
  'APP',
  'CB',
  'CERT',
  'DBM',
  'DBT',
  'DK',
  'ENV',
  'FILE',
  'FW',
  'K8S',
  'MON',
  'PANEL',
  'QD',
  'SITE',
  'SVC',
  'TERM',
  'MIG',
  'SEC',
  'COMMON'
]

/** 通用码固定顺序（HELP_ERROR_COMMON_ORDER） */
export const HELP_ERROR_COMMON_ORDER = ['RATE_LIMITED', 'NOT_FOUND', 'INTERNAL']

/** 码族 → 模块映射（api-help §3.6.1 编译期映射） */
export const HELP_FAMILY_MODULE = {
  AUTH: 'account-auth',
  APP: 'app-mgmt',
  CB: 'cron-backup',
  CERT: 'site-mgmt',
  DBM: 'database-mgmt',
  DBT: 'db-tools',
  DK: 'docker-mgmt',
  ENV: 'env-mgmt',
  FILE: 'file-manager',
  FW: 'firewall',
  K8S: 'k8s-mgmt',
  MON: 'monitoring',
  PANEL: 'panel-core',
  QD: 'app-mgmt',
  SITE: 'site-mgmt',
  SVC: 'service-mgmt',
  TERM: 'terminal',
  MIG: 'migration',
  SEC: 'server-security'
}

export const HELP_COMMON_MODULE = {
  RATE_LIMITED: 'panel-core',
  NOT_FOUND: 'common',
  INTERNAL: 'common'
}

export const HELP_SEARCH_MAX_QUERY_LENGTH = 128
export const HELP_SEARCH_RESULT_LIMIT = 50
export const HELP_RELEASE_NOTES_MAX_SUMMARY = 200
export const HELP_DOWNLOAD_GUIDE_MAX_MIRRORS = 10

/** 版本产物固定 6 项（与 .github/workflows/release.yml 一致） */
export const HELP_RELEASE_ASSETS = [
  'dougong-linux-amd64.tar.gz',
  'dougong-linux-amd64.tar.gz.sigstore.json',
  'dougong-linux-arm64.tar.gz',
  'dougong-linux-arm64.tar.gz.sigstore.json',
  'sha256sums.txt',
  'sha256sums.txt.sigstore.json'
]

export const GITHUB_REPO = 'xyztony999/dougong'
export const SIGSTORE_IDENTITY_PREFIX =
  'https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/'
export const SIGSTORE_ISSUER = 'https://token.actions.githubusercontent.com'
export const SIGSTORE_SKIP_ENV = 'DOUGONG_SKIP_SIGSTORE=1'

export const HELP_ALLOWED_EXAMPLE_DOMAIN = 'example.com'
export const HELP_ALLOWED_EXAMPLE_IP = '203.0.113.10'

export const FRONTEND_OUT_DIR = 'frontend/src/generated/help'
export const SITE_OUT_DIR = 'site/src/generated/help'

export const HELP_GENERATED_BASE_FILES = [
  'meta.json',
  'nav.zh-CN.json',
  'nav.en-US.json',
  'docs.zh-CN.json',
  'docs.en-US.json',
  'errors.json',
  'search.zh-CN.json',
  'search.en-US.json'
]

export const HELP_SITE_EXTRA_FILES = ['versions.json', 'download-guide.json']

/** 官网默认域名（Cloudflare Pages 项目 dougong 的默认域名，api-help §3.4 / §3.7.1） */
export const HELP_SITE_DEFAULT_DOMAIN = 'dougong.pages.dev'

/** 官网自定义域名（CNAME → dougong.pages.dev，api-help §3.4 / §3.7.1） */
export const HELP_SITE_CUSTOM_DOMAIN = 'dougong.tonyxyz.com'

/** 官方站点主机白名单（仅 https + 主机精确匹配放行，api-help §3.4 / §3.6.2） */
export const HELP_SITE_OFFICIAL_HOSTS = [HELP_SITE_CUSTOM_DOMAIN, HELP_SITE_DEFAULT_DOMAIN]

/**
 * 外链白名单匹配（api-help §3.4）：
 * - 仅 https；
 * - github.com/xyztony999/dougong：仓库根及仓库内公开路径（前缀必须带 /，防 -evil 伪装）；
 * - raw.githubusercontent.com/xyztony999/dougong/：仓库 raw 文件；
 * - token.actions.githubusercontent.com：精确主机；
 * - 官方站点主机（dougong.tonyxyz.com / dougong.pages.dev）：主机精确匹配、无 URL 凭据。
 */
export function isAllowedExternalUrl(rawUrl) {
  let url
  try {
    url = new URL(rawUrl)
  } catch {
    return false
  }
  if (url.protocol !== 'https:') return false
  const host = url.hostname.toLowerCase()
  const path = url.pathname
  if (host === 'github.com') {
    return path === `/${GITHUB_REPO}` || path.startsWith(`/${GITHUB_REPO}/`)
  }
  if (host === 'raw.githubusercontent.com') {
    return path.startsWith(`/${GITHUB_REPO}/`)
  }
  if (host === 'token.actions.githubusercontent.com') {
    return true
  }
  if (HELP_SITE_OFFICIAL_HOSTS.includes(host)) {
    return url.username === '' && url.password === ''
  }
  return false
}

/** 仅允许示例域名 / 白名单外链主机的域名判断（合规扫描用） */
export function isAllowedHostForText(host) {
  const h = host.toLowerCase()
  if (h === HELP_ALLOWED_EXAMPLE_DOMAIN || h.endsWith(`.${HELP_ALLOWED_EXAMPLE_DOMAIN}`)) {
    return true
  }
  if (h === 'github.com' || h === 'raw.githubusercontent.com' || h === 'token.actions.githubusercontent.com') {
    return true
  }
  if (HELP_SITE_OFFICIAL_HOSTS.includes(h)) {
    return true
  }
  return false
}
