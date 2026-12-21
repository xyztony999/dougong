// Package config 是面板配置（D-10：会话有效期两键载体=配置文件，重启生效 MVP）。
// 加载优先级：环境变量 > 配置文件 > 默认值；启动期一次性校验，非法即 fail-fast。
package config

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config 是面板运行配置。
type Config struct {
	// Addr HTTP 监听地址（默认 127.0.0.1:8687；由配置注入，业务代码不写死）。
	Addr string `json:"addr"`
	// DBPath SQLite 数据库文件路径（默认 data/dougong.db）。
	DBPath string `json:"db_path"`
	// CookieSecure 会话 Cookie Secure 位（HTTPS 部署时置 true）。
	CookieSecure bool `json:"cookie_secure"`
	// Session 会话有效期策略（ADR-019）。
	Session Session `json:"session"`
	// Sites 网站管理（site-mgmt）运行参数。
	Sites Sites `json:"sites"`
	// ACME 证书签发外呼参数（acme.directory_url 配置键，api-site-mgmt §3.4）。
	ACME ACME `json:"acme"`
	// DB 数据库管理（database-mgmt）CLI 客户端通道参数（重启生效）。
	DB DB `json:"db"`
	// Cron 计划任务与备份（cron-backup）CLI 通道参数（重启生效）。
	Cron Cron `json:"cron"`
	// Tools 数据库工具集成（db-tools）下载镜像参数（api-db-tools §3.4 配置项）。
	Tools Tools `json:"tools"`
	// Docker 容器管理（docker-mgmt）参数（api-docker-mgmt.md D-11）。
	Docker Docker `json:"docker"`
	// Terminal Web 终端（terminal）粘贴确认阈值（v1.2 D-11，api-terminal.md
	// §3.4 配置项：配置文件载体、重启生效；非限流档位）。
	Terminal Terminal `json:"terminal"`
	// Firewall 防火墙（firewall）地区封禁地址段数据源（v1.2 D-26：配置键
	// firewall.geoip_base_url，模板含 {cc}；仅接受 https，非法值启动失败；
	// 仅配置文件可改、重启生效；页面不可改）。
	Firewall Firewall `json:"firewall"`
	// Update 面板在线更新发布源地址前缀（v3.8 D-P30，api-panel-core.md §3.4：
	// update.api_base_url 默认 https://api.github.com；update.download_base_url
	// 默认空=直接使用 release 资产 browser_download_url；非空时以其为前缀拼接
	// 资产文件名；仅接受 https，非法值启动失败；仅配置文件可改、重启生效）。
	Update Update `json:"update"`
	// RateLimit 接口访问频次管控阈值（v0.7 D-P24，api-panel-core.md §3.4：
	// ratelimit.global_per_minute / ratelimit.auth_per_minute——配置文件载体、
	// 重启生效、取值 1..1,000,000、非法启动失败；页面只读展示无写接口）。
	RateLimit RateLimit `json:"ratelimit"`
	// TrustedProxies 可信代理列表（v0.7 D-P25，配置文件顶层键
	// trusted_proxies——同时决定限流分桶、登录锁定计数、审计来源与终端来源
	// 记录的取值，属全站来源地址口径；默认信任本机回环地址；环境变量
	// DOUGONG_TRUSTED_PROXIES 逗号分隔非空覆盖；非法 CIDR/IP 启动失败）。
	TrustedProxies []string `json:"trusted_proxies"`
	// TrustedProxiesFromEnv 报告 TrustedProxies 是否来自环境变量覆盖
	// （v3.2 detail.rateLimit.trustedProxiesFromEnv 依据；true 时改配置文件
	// 不生效，页面据此刻意标注。非配置键，不落文件）。
	TrustedProxiesFromEnv bool `json:"-"`
}

// Firewall 是 firewall 模块地区封禁数据源配置键（firewall.geoip_base_url，
// api-firewall.md v1.2 §G / 3.4：默认公开 CIDR 列表基地址，模板含 {cc}）。
type Firewall struct {
	GeoIPBaseURL string `json:"geoip_base_url"`
}

// Terminal 是 terminal 模块的粘贴确认阈值配置键（terminal.paste_confirm_lines /
// terminal.paste_confirm_chars，api-terminal.md v1.2 D-11）：行数或字符数任一
// 严格大于阈值触发前端确认；0=该维度不设限（两键均 0 即完全关闭确认）。
type Terminal struct {
	// PasteConfirmLines 粘贴内容行数阈值（默认 30；须为非负整数）。
	PasteConfirmLines int `json:"paste_confirm_lines"`
	// PasteConfirmChars 粘贴内容字符数阈值——Unicode 码点数（默认 4096；
	// 须为非负整数）。
	PasteConfirmChars int `json:"paste_confirm_chars"`
}

// RateLimit 是接口访问频次管控阈值（ratelimit.* 配置键，v0.7 D-P24：
// 全部接口较宽上限 + 认证入口更严上限；阈值不允许为 0——不提供关闭）。
type RateLimit struct {
	// GlobalPerMinute 全部面板接口的每来源地址每分钟上限（默认 600）。
	GlobalPerMinute int `json:"global_per_minute"`
	// AuthPerMinute 认证入口（登录/动态码/passkey/恢复码登录等六个）的
	// 每来源地址每分钟上限（默认 20）。
	AuthPerMinute int `json:"auth_per_minute"`
}

// Docker 是 docker-mgmt 模块参数。Compose 项目落盘根生产默认 /opt/dougong-compose
// （服务内 DefaultComposeRootDir 同值）；开放为配置键只为测试隔离与本机验证——
// 防逃逸依赖「根为部署方控制的固定目录」，生产部署保持默认即可。
type Docker struct {
	// ComposeRoot Compose 项目落盘根（默认 /opt/dougong-compose；须为绝对路径）。
	ComposeRoot string `json:"compose_root"`
}

// Tools 是 db-tools 模块的下载分发镜像参数（默认空=官方源；其余编译期
// 常量不入配置，⚠️A1 非用户可配）。
type Tools struct {
	// Mirror 下载镜像拼接式前缀（DOUGONG_MIRROR 同构，install.sh:38-45）。
	Mirror string `json:"mirror"`
	// NpmRegistry npm registry 镜像（--registry 选项；空=官方 registry）。
	NpmRegistry string `json:"npm_registry"`
}

// Sites 是 site-mgmt 模块的 nginx 通道参数（重启生效；惯例根下目录优先级
// sites-enabled > conf.d > vhost.d 为编译期常量 SCAN_DIR_PRIORITY，不配）。
type Sites struct {
	// NginxBin nginx 二进制（默认 "nginx"，经 exec.LookPath 解析；可绝对路径）。
	NginxBin string `json:"nginx_bin"`
	// ConfRoot nginx 配置根目录（默认 /etc/nginx）。
	ConfRoot string `json:"conf_root"`
	// ApacheBin Apache 可执行文件（v3.6 D-35；空=自动探测 apache2ctl/apachectl/httpd）。
	ApacheBin string `json:"apache_bin"`
	// ApacheConfRoot Apache 配置根目录（空=自动探测 /etc/apache2 或 /etc/httpd）。
	ApacheConfRoot string `json:"apache_conf_root"`
	// CaddyBin Caddy 二进制（默认 "caddy"）。
	CaddyBin string `json:"caddy_bin"`
	// CaddyConfRoot Caddy 配置根目录（默认 /etc/caddy）。
	CaddyConfRoot string `json:"caddy_conf_root"`
}

// DB 是 database-mgmt 模块的引擎 CLI 客户端参数（api-database-mgmt §3.2：
// dbmysql/dbredis 适配器承载；默认名字经 exec.LookPath 解析，可绝对路径）。
type DB struct {
	// MySQLBin mysql 客户端二进制（默认 "mysql"）。
	MySQLBin string `json:"mysql_bin"`
	// MysqldumpBin mysqldump 二进制（默认 "mysqldump"）。
	MysqldumpBin string `json:"mysqldump_bin"`
	// RedisCliBin redis-cli 二进制（默认 "redis-cli"）。
	RedisCliBin string `json:"rediscli_bin"`
}

// Cron 是 cron-backup 模块的 CLI 通道参数（api-cron-backup.md §3.2：cronx/
// backupx 适配器承载；默认名字经 exec.LookPath 解析，可绝对路径）。
type Cron struct {
	// CrontabBin crontab 二进制（默认 "crontab"；读写 root crontab）。
	CrontabBin string `json:"crontab_bin"`
	// JournalctlBin journalctl 二进制（默认 "journalctl"；cron 日志尾部首选源；
	// 亦供 service-mgmt 服务日志读取通道（adapter/journalx）使用——跨模块共用键，
	// api-cron-backup v2.1 登记）。
	JournalctlBin string `json:"journalctl_bin"`
	// MongodumpBin mongodump 二进制（默认 "mongodump"；仅 MongoDB 源备份执行时
	// 调用，需 MongoDB Database Tools 100.3 及以上——v2.0 新增）。
	MongodumpBin string `json:"mongodump_bin"`
	// PgDumpBin pg_dump 二进制（默认 "pg_dump"；仅 PostgreSQL 源备份执行时
	// 调用，需 14 及以上——v2.3/D-20 新增）。
	PgDumpBin string `json:"pg_dump_bin"`
	// RsyncBin rsync 二进制（默认 "rsync"；远程目标推送/拉回/清理）。
	RsyncBin string `json:"rsync_bin"`
	// ShellBin 代执行 shell（默认 "/bin/sh"；D-05 shell 语义）。
	ShellBin string `json:"shell_bin"`
	// MongorestoreBin mongorestore 二进制（默认 "mongorestore"；v2.4 备份还原
	// MongoDB 源时调用，api-cron-backup D-25）。
	MongorestoreBin string `json:"mongorestore_bin"`
	// PsqlBin psql 二进制（默认 "psql"；v2.4 备份还原 PostgreSQL 源时调用，D-25）。
	PsqlBin string `json:"psql_bin"`
}

// Update 是面板在线更新（panel-core）发布源地址前缀配置键（v3.8 D-P30）。
type Update struct {
	// APIBaseURL GitHub Releases 接口地址前缀（默认 https://api.github.com；
	// 镜像 / 自建反向代理用；仅接受 https）。
	APIBaseURL string `json:"api_base_url"`
	// DownloadBaseURL 下载地址前缀（默认空=直接使用 release 资产
	// browser_download_url；非空时以其为前缀拼接资产文件名；仅接受 https）。
	DownloadBaseURL string `json:"download_base_url"`
}

// ACME 是证书签发配置（D-09：CA 目录 URL 可指向 staging 测试环境）。
type ACME struct {
	// DirectoryURL CA 目录 URL（默认 Let's Encrypt 生产）。
	DirectoryURL string `json:"directory_url"`
}

// Session 会话有效期配置键（session.absolute_timeout / session.idle_timeout）。
type Session struct {
	// AbsoluteTimeout 绝对有效期（默认 12h；RFC3339/Go duration 字符串）。
	AbsoluteTimeout string `json:"absolute_timeout"`
	// IdleTimeout 空闲有效期（默认 2h）。
	IdleTimeout string `json:"idle_timeout"`
}

// Defaults 返回默认配置。
func Defaults() Config {
	return Config{
		Addr:    "127.0.0.1:8687",
		DBPath:  "data/dougong.db",
		Session: Session{AbsoluteTimeout: "12h", IdleTimeout: "2h"},
		Sites: Sites{
			NginxBin: "nginx", ConfRoot: "/etc/nginx",
			// v3.6 D-35：Apache/Caddy 默认探测（Apache 空=发行版自动探测）。
			ApacheBin: "", ApacheConfRoot: "",
			CaddyBin: "caddy", CaddyConfRoot: "/etc/caddy",
		},
		ACME:     ACME{DirectoryURL: "https://acme-v02.api.letsencrypt.org/directory"},
		DB:       DB{MySQLBin: "mysql", MysqldumpBin: "mysqldump", RedisCliBin: "redis-cli"},
		Cron:     Cron{CrontabBin: "crontab", JournalctlBin: "journalctl", MongodumpBin: "mongodump", PgDumpBin: "pg_dump", MongorestoreBin: "mongorestore", PsqlBin: "psql", RsyncBin: "rsync", ShellBin: "/bin/sh"},
		Firewall: Firewall{GeoIPBaseURL: "https://www.ipdeny.com/ipblocks/data/aggregated/{cc}-aggregated.zone"},
		Update:   Update{APIBaseURL: "https://api.github.com"},
		// 与 service/dockermgmt.DefaultComposeRootDir 同值（create_test.go 锁定两处一致）。
		Docker: Docker{ComposeRoot: "/opt/dougong-compose"},
		// api-terminal.md v1.2 D-11 粘贴确认阈值默认值（行数 30 / 字符数 4096）。
		Terminal: Terminal{PasteConfirmLines: 30, PasteConfirmChars: 4096},
		// api-panel-core.md v3.0 D-P24 访问频次默认阈值（全局 600 / 认证入口 20，
		// D0 §8.1 用户接受的默认值）。
		RateLimit: RateLimit{GlobalPerMinute: 600, AuthPerMinute: 20},
		// api-panel-core.md v3.2 D-P25 可信代理默认值：信任本机回环地址
		// （同机反向代理形态开箱即用；其余手工登记，不内置 CDN 地址段）。
		TrustedProxies: []string{"127.0.0.1", "::1"},
	}
}

// Load 加载配置：默认值 → JSON 文件（不存在则跳过）→ 环境变量覆盖 → 校验。
func Load(path string) (*Config, error) {
	cfg := Defaults()
	if path != "" {
		b, err := os.ReadFile(path)
		if err == nil {
			if err := json.Unmarshal(b, &cfg); err != nil {
				return nil, fmt.Errorf("config: parse %s: %w", path, err)
			}
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("config: read %s: %w", path, err)
		}
	}
	if err := overrideByEnv(&cfg); err != nil {
		return nil, fmt.Errorf("config: invalid: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config: invalid: %w", err)
	}
	return &cfg, nil
}

// AbsoluteTimeoutDur 返回绝对有效期。
func (c *Config) AbsoluteTimeoutDur() (time.Duration, error) {
	return parseDuration(c.Session.AbsoluteTimeout)
}

// IdleTimeoutDur 返回空闲有效期。
func (c *Config) IdleTimeoutDur() (time.Duration, error) {
	return parseDuration(c.Session.IdleTimeout)
}

// overrideByEnv 环境变量覆盖（默认值/配置文件之后、validate 之前执行）。返回
// 错误仅来自取值域受约束的键（当前为 terminal.paste_confirm_* 的非负整数校验
// ——A-T16：存在即须可解析，非法 fail-fast 而非静默回退）。
func overrideByEnv(cfg *Config) error {
	if v := os.Getenv("DOUGONG_ADDR"); v != "" {
		cfg.Addr = v
	}
	if v := os.Getenv("DOUGONG_DB_PATH"); v != "" {
		cfg.DBPath = v
	}
	if v := os.Getenv("DOUGONG_COOKIE_SECURE"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.CookieSecure = b
		}
	}
	if v := os.Getenv("DOUGONG_SESSION_ABSOLUTE_TIMEOUT"); v != "" {
		cfg.Session.AbsoluteTimeout = v
	}
	if v := os.Getenv("DOUGONG_SESSION_IDLE_TIMEOUT"); v != "" {
		cfg.Session.IdleTimeout = v
	}
	if v := os.Getenv("DOUGONG_NGINX_BIN"); v != "" {
		cfg.Sites.NginxBin = v
	}
	if v := os.Getenv("DOUGONG_NGINX_CONF_ROOT"); v != "" {
		cfg.Sites.ConfRoot = v
	}
	if v := os.Getenv("DOUGONG_APACHE_BIN"); v != "" {
		cfg.Sites.ApacheBin = v
	}
	if v := os.Getenv("DOUGONG_APACHE_CONF_ROOT"); v != "" {
		cfg.Sites.ApacheConfRoot = v
	}
	if v := os.Getenv("DOUGONG_CADDY_BIN"); v != "" {
		cfg.Sites.CaddyBin = v
	}
	if v := os.Getenv("DOUGONG_CADDY_CONF_ROOT"); v != "" {
		cfg.Sites.CaddyConfRoot = v
	}
	if v := os.Getenv("DOUGONG_ACME_DIRECTORY_URL"); v != "" {
		cfg.ACME.DirectoryURL = v
	}
	if v := os.Getenv("DOUGONG_MYSQL_BIN"); v != "" {
		cfg.DB.MySQLBin = v
	}
	if v := os.Getenv("DOUGONG_MYSQLDUMP_BIN"); v != "" {
		cfg.DB.MysqldumpBin = v
	}
	if v := os.Getenv("DOUGONG_REDISCLI_BIN"); v != "" {
		cfg.DB.RedisCliBin = v
	}
	if v := os.Getenv("DOUGONG_CRONTAB_BIN"); v != "" {
		cfg.Cron.CrontabBin = v
	}
	if v := os.Getenv("DOUGONG_JOURNALCTL_BIN"); v != "" {
		cfg.Cron.JournalctlBin = v
	}
	if v := os.Getenv("DOUGONG_MONGODUMP_BIN"); v != "" {
		cfg.Cron.MongodumpBin = v
	}
	if v := os.Getenv("DOUGONG_PG_DUMP_BIN"); v != "" {
		cfg.Cron.PgDumpBin = v
	}
	if v := os.Getenv("DOUGONG_RSYNC_BIN"); v != "" {
		cfg.Cron.RsyncBin = v
	}
	if v := os.Getenv("DOUGONG_SHELL_BIN"); v != "" {
		cfg.Cron.ShellBin = v
	}
	if v := os.Getenv("DOUGONG_MONGORESTORE_BIN"); v != "" {
		cfg.Cron.MongorestoreBin = v
	}
	if v := os.Getenv("DOUGONG_PSQL_BIN"); v != "" {
		cfg.Cron.PsqlBin = v
	}
	if v := os.Getenv("DOUGONG_UPDATE_API_BASE_URL"); v != "" {
		cfg.Update.APIBaseURL = v
	}
	if v := os.Getenv("DOUGONG_UPDATE_DOWNLOAD_BASE_URL"); v != "" {
		cfg.Update.DownloadBaseURL = v
	}
	if v := os.Getenv("DOUGONG_TOOLS_MIRROR"); v != "" {
		cfg.Tools.Mirror = v
	}
	if v := os.Getenv("DOUGONG_TOOLS_NPM_REGISTRY"); v != "" {
		cfg.Tools.NpmRegistry = v
	}
	if v := os.Getenv("DOUGONG_COMPOSE_ROOT"); v != "" {
		cfg.Docker.ComposeRoot = v
	}
	// terminal.paste_confirm_*（A-T16 口径收紧，与配置文件侧 D-11 fail-fast 一致）：
	// 环境变量存在（非空串——空串沿本函数全部键的既有口径视为未设置）但值不可
	// 解析或为负数 → 启动校验失败，不再静默回退默认值；错误信息说清变量名、
	// 原始值与应为非负整数。
	if v := os.Getenv("DOUGONG_TERMINAL_PASTE_CONFIRM_LINES"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return fmt.Errorf("env DOUGONG_TERMINAL_PASTE_CONFIRM_LINES has invalid value %q: must be a non-negative integer", v)
		}
		cfg.Terminal.PasteConfirmLines = n
	}
	if v := os.Getenv("DOUGONG_TERMINAL_PASTE_CONFIRM_CHARS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return fmt.Errorf("env DOUGONG_TERMINAL_PASTE_CONFIRM_CHARS has invalid value %q: must be a non-negative integer", v)
		}
		cfg.Terminal.PasteConfirmChars = n
	}
	// DOUGONG_TRUSTED_PROXIES（v0.7 D-P25）：逗号分隔可信代理列表，非空则整体
	// 覆盖配置文件顶层 trusted_proxies；FromEnv 标记供 detail 只读展示
	// （true=改配置文件不生效）。
	if v := os.Getenv("DOUGONG_TRUSTED_PROXIES"); v != "" {
		var list []string
		for _, item := range strings.Split(v, ",") {
			item = strings.TrimSpace(item)
			if item != "" {
				list = append(list, item)
			}
		}
		if len(list) > 0 {
			cfg.TrustedProxies = list
			cfg.TrustedProxiesFromEnv = true
		}
	}
	return nil
}

func (c *Config) validate() error {
	if c.Addr == "" {
		return fmt.Errorf("addr is empty")
	}
	if c.DBPath == "" {
		return fmt.Errorf("db_path is empty")
	}
	abs, err := parseDuration(c.Session.AbsoluteTimeout)
	if err != nil || abs <= 0 {
		return fmt.Errorf("session.absolute_timeout %q invalid", c.Session.AbsoluteTimeout)
	}
	idle, err := parseDuration(c.Session.IdleTimeout)
	if err != nil || idle <= 0 {
		return fmt.Errorf("session.idle_timeout %q invalid", c.Session.IdleTimeout)
	}
	if idle > abs {
		return fmt.Errorf("session.idle_timeout (%s) must not exceed absolute_timeout (%s)", c.Session.IdleTimeout, c.Session.AbsoluteTimeout)
	}
	if c.Sites.NginxBin == "" {
		return fmt.Errorf("sites.nginx_bin is empty")
	}
	if c.Sites.ConfRoot == "" {
		return fmt.Errorf("sites.conf_root is empty")
	}
	if c.ACME.DirectoryURL == "" {
		return fmt.Errorf("acme.directory_url is empty")
	}
	if c.DB.MySQLBin == "" || c.DB.MysqldumpBin == "" || c.DB.RedisCliBin == "" {
		return fmt.Errorf("db.* binary names must not be empty")
	}
	// 落盘根必须是「非文件系统根」的绝对路径：根下按项目名建目录，根为 / 时等于
	// 放弃根前缀约束。校验须同时容忍两种绝对路径形态——POSIX（/opt/dougong-compose
	// 是生产默认，Windows 上 filepath.IsAbs 不认「/…」，a56e054 同类跨平台坑：
	// 2026-11-23 Windows -race 全量 TestCLIRenameUser/TestCLIUnbindDomain/TestCLIStatus
	// 全挂即此因）与平台原生（Windows 开发机测试经 t.TempDir=C:\… 注入）。
	// 两种形态各自的文件系统根（POSIX / 与 Windows 卷根）均拒绝。
	root := c.Docker.ComposeRoot
	validComposeRoot := false
	switch {
	case path.IsAbs(root):
		validComposeRoot = path.Clean(root) != "/"
	case filepath.IsAbs(root):
		cleanRoot := filepath.Clean(root)
		validComposeRoot = cleanRoot != string(filepath.Separator) &&
			cleanRoot != filepath.VolumeName(cleanRoot)+string(filepath.Separator)
	}
	if !validComposeRoot {
		return fmt.Errorf("docker.compose_root %q must be an absolute path other than the filesystem root",
			root)
	}
	if c.Cron.CrontabBin == "" || c.Cron.JournalctlBin == "" || c.Cron.MongodumpBin == "" ||
		c.Cron.PgDumpBin == "" || c.Cron.MongorestoreBin == "" || c.Cron.PsqlBin == "" ||
		c.Cron.RsyncBin == "" || c.Cron.ShellBin == "" {
		return fmt.Errorf("cron.* binary names must not be empty")
	}
	// firewall.geoip_base_url（v1.2 D-26）：仅接受 https 且模板含 {cc}（或 {CC}）。
	if !isHTTPSURL(c.Firewall.GeoIPBaseURL) ||
		(!strings.Contains(c.Firewall.GeoIPBaseURL, "{cc}") && !strings.Contains(c.Firewall.GeoIPBaseURL, "{CC}")) {
		return fmt.Errorf("firewall.geoip_base_url %q must be an https URL template containing {cc}", c.Firewall.GeoIPBaseURL)
	}
	// update.api_base_url / update.download_base_url（v3.8 D-P30）：仅接受 https，
	// 非法值启动失败（download_base_url 为空=使用 release 资产原始下载地址）。
	if !isHTTPSURL(c.Update.APIBaseURL) {
		return fmt.Errorf("update.api_base_url %q must be an https URL", c.Update.APIBaseURL)
	}
	if c.Update.DownloadBaseURL != "" && !isHTTPSURL(c.Update.DownloadBaseURL) {
		return fmt.Errorf("update.download_base_url %q must be an https URL (or empty)", c.Update.DownloadBaseURL)
	}
	// terminal.paste_confirm_*：非负整数（D-11 启动期一次性校验，非法 fail-fast
	// ——与 config 包既有校验口径一致；0=该维度不设限）。
	if c.Terminal.PasteConfirmLines < 0 {
		return fmt.Errorf("terminal.paste_confirm_lines %d must be a non-negative integer", c.Terminal.PasteConfirmLines)
	}
	if c.Terminal.PasteConfirmChars < 0 {
		return fmt.Errorf("terminal.paste_confirm_chars %d must be a non-negative integer", c.Terminal.PasteConfirmChars)
	}
	// ratelimit.*（v0.7 D-P24）：阈值不允许为 0（不提供关闭），上限 1,000,000
	// （防误填天文数字使限流失效）；非法启动失败（fail-fast，与 config 包既有
	// 校验口径一致）。
	if c.RateLimit.GlobalPerMinute < 1 || c.RateLimit.GlobalPerMinute > RateLimitMaxPerMinute {
		return fmt.Errorf("ratelimit.global_per_minute %d must be in 1..%d", c.RateLimit.GlobalPerMinute, RateLimitMaxPerMinute)
	}
	if c.RateLimit.AuthPerMinute < 1 || c.RateLimit.AuthPerMinute > RateLimitMaxPerMinute {
		return fmt.Errorf("ratelimit.auth_per_minute %d must be in 1..%d", c.RateLimit.AuthPerMinute, RateLimitMaxPerMinute)
	}
	// trusted_proxies（v0.7 D-P25）：逐项须为合法 IP 或 CIDR；空列表=不信任
	// 任何转发头（合法取值，ClientIP 退回 TCP 对端地址）；非法项启动失败。
	for _, item := range c.TrustedProxies {
		if _, err := ParseTrustedProxy(item); err != nil {
			return fmt.Errorf("trusted_proxies %q invalid: %w", item, err)
		}
	}
	return nil
}

// parseDuration 支持 Go duration（12h）与整数秒两种书写。
func parseDuration(v string) (time.Duration, error) {
	if secs, err := strconv.ParseInt(v, 10, 64); err == nil {
		return time.Duration(secs) * time.Second, nil
	}
	return time.ParseDuration(v)
}

// RateLimitMaxPerMinute 访问频次阈值上限（api-panel-core.md §3.4 D-P24：
// 取值范围 1..1,000,000）。
const RateLimitMaxPerMinute = 1000000

// ParseTrustedProxy 解析单个可信代理登记项（IP 或 CIDR；D-P25 校验与
// gin SetTrustedProxies 同值域）。返回其覆盖网段。
func ParseTrustedProxy(item string) (*net.IPNet, error) {
	item = strings.TrimSpace(item)
	if item == "" {
		return nil, fmt.Errorf("empty entry")
	}
	if strings.Contains(item, "/") {
		_, ipnet, err := net.ParseCIDR(item)
		if err != nil {
			return nil, fmt.Errorf("not a valid CIDR")
		}
		return ipnet, nil
	}
	ip := net.ParseIP(item)
	if ip == nil {
		return nil, fmt.Errorf("not a valid IP or CIDR")
	}
	if v4 := ip.To4(); v4 != nil {
		return &net.IPNet{IP: v4, Mask: net.CIDRMask(32, 32)}, nil
	}
	return &net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)}, nil
}

// TrustedProxyNets 全部登记项解析为网段（启动装配与限流分桶共用同一结论）。
func (c *Config) TrustedProxyNets() ([]*net.IPNet, error) {
	out := make([]*net.IPNet, 0, len(c.TrustedProxies))
	for _, item := range c.TrustedProxies {
		ipnet, err := ParseTrustedProxy(item)
		if err != nil {
			return nil, err
		}
		out = append(out, ipnet)
	}
	return out, nil
}

// isHTTPSURL 校验绝对 https 地址（v3.8 D-P30：update.* 配置键只接受 https）。
func isHTTPSURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	return err == nil && u.Scheme == "https" && u.Host != ""
}
