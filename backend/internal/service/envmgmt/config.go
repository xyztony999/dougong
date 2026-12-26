package envmgmt

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// ConfigFS 是环境配置读写的注入面（测试伪化；生产走 os/exec）。
type ConfigFS struct {
	Exists    func(string) bool
	ReadFile  func(string) ([]byte, error)
	WriteFile func(string, []byte, fs.FileMode) error
	Glob      func(string) ([]string, error)
	LookPath  func(string) (string, error)
	Run       func(ctx context.Context, name string, args []string) (string, error)
	FileSize  func(string) (int64, error)
	Lstat     func(string) (os.FileInfo, error)
	Remove    func(string) error
	RemoveAll func(string) error
}

type configFS struct {
	exists    func(string) bool
	readFile  func(string) ([]byte, error)
	writeFile func(string, []byte, fs.FileMode) error
	glob      func(string) ([]string, error)
	lookPath  func(string) (string, error)
	run       func(ctx context.Context, name string, args []string) (string, error)
	fileSize  func(string) (int64, error)
	lstat     func(string) (os.FileInfo, error)
	remove    func(string) error
	removeAll func(string) error
}

func (c *ConfigFS) asFS() configFS {
	out := prodConfigFS()
	if c.Exists != nil {
		out.exists = c.Exists
	}
	if c.ReadFile != nil {
		out.readFile = c.ReadFile
	}
	if c.WriteFile != nil {
		out.writeFile = c.WriteFile
	}
	if c.Glob != nil {
		out.glob = c.Glob
	}
	if c.LookPath != nil {
		out.lookPath = c.LookPath
	}
	if c.Run != nil {
		out.run = c.Run
	}
	if c.FileSize != nil {
		out.fileSize = c.FileSize
	}
	if c.Lstat != nil {
		out.lstat = c.Lstat
	}
	if c.Remove != nil {
		out.remove = c.Remove
	}
	if c.RemoveAll != nil {
		out.removeAll = c.RemoveAll
	}
	return out
}

func prodConfigFS() configFS {
	return configFS{
		exists: func(p string) bool {
			_, err := os.Stat(p)
			return err == nil
		},
		readFile:  os.ReadFile,
		writeFile: os.WriteFile,
		glob:      filepath.Glob,
		lookPath:  exec.LookPath,
		run: func(ctx context.Context, name string, args []string) (string, error) {
			cmd := exec.CommandContext(ctx, name, args...)
			var buf bytes.Buffer
			cmd.Stdout, cmd.Stderr = &buf, &buf
			err := cmd.Run()
			return buf.String(), err
		},
		fileSize: func(p string) (int64, error) {
			fi, err := os.Stat(p)
			if err != nil {
				return 0, err
			}
			return fi.Size(), nil
		},
		lstat:     os.Lstat,
		remove:    os.Remove,
		removeAll: os.RemoveAll,
	}
}

// 业务常量（api §3.4 v1.7，D-25/D-26）。
const (
	// ConfigFileMaxBytes 环境主配置文件读写大小上限 = 1 MiB（D-26）。
	ConfigFileMaxBytes = 1 << 20
	// ConfigFileBodyMaxBytes 保存接口请求体上限 = 上限 + 64 KiB JSON 开销
	// （D-26 ⑤；MaxBytesReader 双保险，沿 dbmgmt 先例）。
	ConfigFileBodyMaxBytes = ConfigFileMaxBytes + 64<<10
	// ConfigApplyTimeout 配置生效时 nginx -s reload 单命令超时（D-25）。
	ConfigApplyTimeout = 30 * time.Second
	// ConfigApplyReasonMaxBytes 生效失败原因文本截断上限（D-25）。
	ConfigApplyReasonMaxBytes = 512
	// ConfigFileMaxBytesHuman 用户可见上限表述（D-26：文案写「1 MB」）。
	ConfigFileMaxBytesHuman = "1 MB"
)

// ---- DTO ----

// ConfigFileView 配置文件条目（sizeBytes/tooLarge 为 v1.7 D-26 additive）。
type ConfigFileView struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Path      string `json:"path"`
	Exists    bool   `json:"exists"`
	SizeBytes *int64 `json:"sizeBytes"`
	TooLarge  bool   `json:"tooLarge"`
}

// ApplyResult 配置生效结果回报（v1.7 D-25；outcome/action 为编译期结果值，
// 非枚举池条目）：保存成功恒 code=0，生效失败只在本结构表达、不回滚文件。
type ApplyResult struct {
	Outcome string  `json:"outcome"` // applied | failed | skipped
	Action  *string `json:"action"`  // reload | restart | null
	Reason  *string `json:"reason"`  // failed=可读原因（≤512 字节）；skipped=说明；applied=null
	Unit    *string `json:"unit"`    // 服务单元名；无单元为 null
}

// SettingView 常用配置项。
type SettingView struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Hint    string   `json:"hint"`
	Type    string   `json:"type"` // text | number | switch
	Value   string   `json:"value"`
	FileID  string   `json:"fileId"`
	Options []string `json:"options,omitempty"`
	// Unit 取值单位（v1.10 additive，空=无单位）：见 settingDef.Unit。
	Unit string `json:"unit,omitempty"`
}

// EnvProfileData GET /env/env/profile。
type EnvProfileData struct {
	Item        EnvItem          `json:"item"`
	HasService  bool             `json:"hasService"`
	ConfigFiles []ConfigFileView `json:"configFiles"`
	Settings    []SettingView    `json:"settings"`
	// PackageSupported 该环境是否提供「包与扩展」管理（v1.9 D-32：Linux 且环境
	// 属于 php_fpm/python/node 才渲染页签；非 Linux 不显示，接口侧仍如实拒绝）。
	PackageSupported bool   `json:"packageSupported"`
	GeneratedAt      string `json:"generatedAt"`
	// v1.11 PHP 多版本 additive 字段（其余环境 phpVersion 恒 null）。
	PHPVersion            *string                 `json:"phpVersion"`
	PHPVersions           []PHPVersionProfileItem `json:"phpVersions"`
	DefaultPHPVersion     *string                 `json:"defaultPhpVersion"`
	MultiVersionSupported *bool                   `json:"multiVersionSupported"`
}

// ConfigFileContentData GET /env/env/config-file。
type ConfigFileContentData struct {
	FileID  string `json:"fileId"`
	Path    string `json:"path"`
	Content string `json:"content"`
}

// ConfigFileSavedData POST /env/env/save-config-file（apply=v1.7 D-25 additive；
// historyRecorded=v1.12 D-40 additive——快照是否留存，失败不阻断保存）。
type ConfigFileSavedData struct {
	FileID          string      `json:"fileId"`
	Path            string      `json:"path"`
	Apply           ApplyResult `json:"apply"`
	HistoryRecorded bool        `json:"historyRecorded"`
}

// SettingsSavedData POST /env/env/save-settings（apply=v1.7 D-25 additive；
// historyRecorded=v1.12 D-40 additive）。
type SettingsSavedData struct {
	EnvType         string      `json:"envType"`
	Keys            []string    `json:"keys"`
	Apply           ApplyResult `json:"apply"`
	HistoryRecorded bool        `json:"historyRecorded"`
}

// VersionItem 仓库可装版本（relation=v1.8 W-10 additive：newer/same/older；
// null=无法判断或未装）。
type VersionItem struct {
	Version  string  `json:"version"`
	Current  bool    `json:"current"`
	Relation *string `json:"relation"`
}

// VersionListData GET /env/env/versions（latest/upgradeAvailable/note 为 v1.6
// C5 additive 可空字段——D-24 同一检测逻辑；未装环境 upgradeAvailable=null、
// note=「未安装」）。
type VersionListData struct {
	EnvType          string        `json:"envType"`
	Current          string        `json:"current"`
	Latest           *string       `json:"latest"`
	UpgradeAvailable *bool         `json:"upgradeAvailable"`
	Note             *string       `json:"note"`
	Versions         []VersionItem `json:"versions"`
}

// ---- 目录（编译期，按发行版常见路径探测）----

type fileDef struct {
	ID         string
	Label      string
	Candidates []string
	Globs      []string
}

type settingDef struct {
	Key     string
	Label   string
	Hint    string
	Type    string
	FileID  string
	Find    *regexp.Regexp
	Write   func(indent, value string) string // 整行替换（含缩进）
	Options []string
	// Unit 取值单位（v1.10 additive，空=无）：带单位的「大小」类字段。前端按
	// 「数字输入 + 固定 MB 后缀」渲染；保存时正整数自动补单位（256 → 256M），
	// 读取时剥掉本字段单位回显数字；0/-1/异单位（1G/512k）等特殊形态原样进出，
	// 由前端回退文本框。
	Unit string
}

func envFileDefs(envType string) []fileDef {
	switch envType {
	case storeenv.EnvNginx:
		return []fileDef{{ID: "main", Label: "nginx.conf", Candidates: []string{"/etc/nginx/nginx.conf"}}}
	case storeenv.EnvApache:
		return []fileDef{{ID: "main", Label: "主配置", Candidates: []string{
			"/etc/apache2/apache2.conf", "/etc/httpd/conf/httpd.conf"}}}
	case storeenv.EnvDocker:
		return []fileDef{{ID: "daemon", Label: "daemon.json", Candidates: []string{"/etc/docker/daemon.json"}}}
	case storeenv.EnvMySQL:
		return []fileDef{{ID: "mysqld", Label: "mysqld.cnf", Candidates: []string{
			"/etc/mysql/mysql.conf.d/mysqld.cnf", "/etc/mysql/my.cnf", "/etc/my.cnf"}}}
	case storeenv.EnvRedis:
		return []fileDef{{ID: "redis", Label: "redis.conf", Candidates: []string{
			"/etc/redis/redis.conf", "/etc/redis.conf"}}}
	case storeenv.EnvPHPFPM:
		return []fileDef{
			{ID: "phpini", Label: "php.ini", Candidates: []string{"/etc/php.ini"},
				Globs: []string{"/etc/php/*/fpm/php.ini"}},
			{ID: "pool", Label: "www.conf", Candidates: []string{"/etc/php-fpm.d/www.conf"},
				Globs: []string{"/etc/php/*/fpm/pool.d/www.conf"}},
		}
	case storeenv.EnvMongoDB:
		return []fileDef{{ID: "mongod", Label: "mongod.conf", Candidates: []string{"/etc/mongod.conf"}}}
	case envPostgreSQL:
		return []fileDef{{ID: "main", Label: "postgresql.conf", Candidates: []string{
			"/var/lib/pgsql/data/postgresql.conf"},
			Globs: []string{"/etc/postgresql/*/main/postgresql.conf"}}}
	}
	return nil
}

func envSettingDefs(envType string) []settingDef {
	text := func(indent, keyFmt, value string) string { return indent + fmt.Sprintf(keyFmt, value) }
	switch envType {
	case storeenv.EnvNginx:
		return []settingDef{
			{Key: "worker_processes", Label: "工作进程数", Hint: "auto 或正整数", Type: "text", FileID: "main",
				Find:  regexp.MustCompile(`(?m)^(\s*)worker_processes\s+\S+;`),
				Write: func(indent, value string) string { return text(indent, "worker_processes %s;", value) }},
			{Key: "worker_connections", Label: "单进程连接数", Hint: "events 块内", Type: "number", FileID: "main",
				Find:  regexp.MustCompile(`(?m)^(\s*)worker_connections\s+\S+;`),
				Write: func(indent, value string) string { return text(indent, "worker_connections %s;", value) }},
			{Key: "keepalive_timeout", Label: "Keepalive 超时（秒）", Type: "number", FileID: "main",
				Find:  regexp.MustCompile(`(?m)^(\s*)keepalive_timeout\s+\S+;`),
				Write: func(indent, value string) string { return text(indent, "keepalive_timeout %s;", value) }},
			{Key: "client_max_body_size", Label: "上传大小限制", Hint: "只填数字，单位 MB 自动补；0 表示不限制", Type: "text", FileID: "main", Unit: "m",
				Find:  regexp.MustCompile(`(?m)^(\s*)client_max_body_size\s+\S+;`),
				Write: func(indent, value string) string { return text(indent, "client_max_body_size %s;", value) }},
			{Key: "gzip", Label: "Gzip 压缩", Type: "switch", FileID: "main", Options: []string{"on", "off"},
				Find:  regexp.MustCompile(`(?m)^(\s*)gzip\s+\S+;`),
				Write: func(indent, value string) string { return text(indent, "gzip %s;", value) }},
		}
	case storeenv.EnvApache:
		return []settingDef{
			{Key: "Timeout", Label: "请求超时（秒）", Type: "number", FileID: "main",
				Find:  regexp.MustCompile(`(?m)^(\s*)Timeout\s+\S+`),
				Write: func(indent, value string) string { return text(indent, "Timeout %s", value) }},
			{Key: "KeepAlive", Label: "KeepAlive", Type: "switch", FileID: "main", Options: []string{"On", "Off"},
				Find:  regexp.MustCompile(`(?m)^(\s*)KeepAlive\s+\S+`),
				Write: func(indent, value string) string { return text(indent, "KeepAlive %s", value) }},
			{Key: "MaxKeepAliveRequests", Label: "KeepAlive 最大请求数", Type: "number", FileID: "main",
				Find:  regexp.MustCompile(`(?m)^(\s*)MaxKeepAliveRequests\s+\S+`),
				Write: func(indent, value string) string { return text(indent, "MaxKeepAliveRequests %s", value) }},
			{Key: "KeepAliveTimeout", Label: "KeepAlive 超时（秒）", Type: "number", FileID: "main",
				Find:  regexp.MustCompile(`(?m)^(\s*)KeepAliveTimeout\s+\S+`),
				Write: func(indent, value string) string { return text(indent, "KeepAliveTimeout %s", value) }},
		}
	case storeenv.EnvPHPFPM:
		ini := func(key string) *regexp.Regexp {
			return regexp.MustCompile(`(?m)^(\s*);?\s*` + regexp.QuoteMeta(key) + `\s*=\s*\S+`)
		}
		return []settingDef{
			{Key: "memory_limit", Label: "内存上限", Hint: "只填数字，单位 M 自动补", Type: "text", FileID: "phpini", Unit: "M",
				Find: ini("memory_limit"), Write: func(indent, value string) string { return text(indent, "memory_limit = %s", value) }},
			{Key: "upload_max_filesize", Label: "上传文件上限", Hint: "只填数字，单位 M 自动补", Type: "text", FileID: "phpini", Unit: "M",
				Find: ini("upload_max_filesize"), Write: func(indent, value string) string { return text(indent, "upload_max_filesize = %s", value) }},
			{Key: "post_max_size", Label: "POST 上限", Hint: "只填数字，单位 M 自动补", Type: "text", FileID: "phpini", Unit: "M",
				Find: ini("post_max_size"), Write: func(indent, value string) string { return text(indent, "post_max_size = %s", value) }},
			{Key: "max_execution_time", Label: "最长执行时间（秒）", Type: "number", FileID: "phpini",
				Find: ini("max_execution_time"), Write: func(indent, value string) string { return text(indent, "max_execution_time = %s", value) }},
			{Key: "pm.max_children", Label: "FPM 最大子进程", Type: "number", FileID: "pool",
				Find:  regexp.MustCompile(`(?m)^(\s*);?\s*pm\.max_children\s*=\s*\S+`),
				Write: func(indent, value string) string { return text(indent, "pm.max_children = %s", value) }},
		}
	case storeenv.EnvMySQL:
		ini := func(key string) *regexp.Regexp {
			return regexp.MustCompile(`(?m)^(\s*);?\s*` + regexp.QuoteMeta(key) + `\s*=\s*\S+`)
		}
		return []settingDef{
			{Key: "port", Label: "端口", Type: "number", FileID: "mysqld",
				Find: ini("port"), Write: func(indent, value string) string { return text(indent, "port = %s", value) }},
			{Key: "max_connections", Label: "最大连接数", Type: "number", FileID: "mysqld",
				Find: ini("max_connections"), Write: func(indent, value string) string { return text(indent, "max_connections = %s", value) }},
			{Key: "bind-address", Label: "监听地址", Type: "text", FileID: "mysqld",
				Find: ini("bind-address"), Write: func(indent, value string) string { return text(indent, "bind-address = %s", value) }},
		}
	case storeenv.EnvRedis:
		sp := func(key string) *regexp.Regexp {
			return regexp.MustCompile(`(?m)^(\s*)#?\s*` + regexp.QuoteMeta(key) + `\s+\S+`)
		}
		return []settingDef{
			{Key: "port", Label: "端口", Type: "number", FileID: "redis",
				Find: sp("port"), Write: func(indent, value string) string { return text(indent, "port %s", value) }},
			{Key: "bind", Label: "监听地址", Type: "text", FileID: "redis",
				Find: sp("bind"), Write: func(indent, value string) string { return text(indent, "bind %s", value) }},
			{Key: "maxmemory", Label: "内存上限", Hint: "只填数字，单位 MB 自动补；0 表示不限制", Type: "text", FileID: "redis", Unit: "mb",
				Find: sp("maxmemory"), Write: func(indent, value string) string { return text(indent, "maxmemory %s", value) }},
			{Key: "timeout", Label: "空闲超时（秒）", Type: "number", FileID: "redis",
				Find: sp("timeout"), Write: func(indent, value string) string { return text(indent, "timeout %s", value) }},
		}
	case storeenv.EnvMongoDB:
		return []settingDef{
			{Key: "port", Label: "端口", Type: "number", FileID: "mongod",
				Find:  regexp.MustCompile(`(?m)^(\s*)port:\s*\S+`),
				Write: func(indent, value string) string { return text(indent, "port: %s", value) }},
			{Key: "bindIp", Label: "监听地址", Type: "text", FileID: "mongod",
				Find:  regexp.MustCompile(`(?m)^(\s*)bindIp:\s*\S+`),
				Write: func(indent, value string) string { return text(indent, "bindIp: %s", value) }},
		}
	case envPostgreSQL:
		ini := func(key string) *regexp.Regexp {
			return regexp.MustCompile(`(?m)^(\s*)#?\s*` + regexp.QuoteMeta(key) + `\s*=\s*\S+`)
		}
		return []settingDef{
			{Key: "port", Label: "端口", Type: "number", FileID: "main",
				Find: ini("port"), Write: func(indent, value string) string { return text(indent, "port = %s", value) }},
			{Key: "max_connections", Label: "最大连接数", Type: "number", FileID: "main",
				Find: ini("max_connections"), Write: func(indent, value string) string { return text(indent, "max_connections = %s", value) }},
		}
	}
	return nil
}

func settingValueRe() *regexp.Regexp {
	return regexp.MustCompile(`^[A-Za-z0-9._:+/=,-]{1,64}$`)
}

func sanitizeSettingValue(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", fmt.Errorf("empty")
	}
	if !settingValueRe().MatchString(v) {
		return "", fmt.Errorf("invalid")
	}
	return v, nil
}

// displaySettingValue 读取回显（v1.10）：字段带单位且当前值是「正整数+本字段单位」
// （大小写不敏感）时剥掉单位回显数字，前端按「数字输入 + 固定 MB 后缀」渲染；
// 0/-1/异单位（1G/512k）等特殊形态原样返回，前端回退文本框，不丢数据。
func displaySettingValue(unit, v string) string {
	if unit == "" || len(v) <= len(unit) {
		return v
	}
	suffix := v[len(v)-len(unit):]
	num := v[:len(v)-len(unit)]
	if !strings.EqualFold(suffix, unit) {
		return v
	}
	for i := 0; i < len(num); i++ {
		if num[i] < '0' || num[i] > '9' {
			return v
		}
	}
	return num
}

// storeSettingValue 保存落盘（v1.10）：字段带单位且取值是纯数字时补上单位
// （256 → 256M）；0 表示不限制（redis/nginx 语义）保持裸值，-1（php 不限制）与
// 已带单位等其它形态原样——与 displaySettingValue 互为逆操作（仅正整数段）。
func storeSettingValue(unit, v string) string {
	if unit == "" || v == "" || v == "0" {
		return v
	}
	for i := 0; i < len(v); i++ {
		if v[i] < '0' || v[i] > '9' {
			return v
		}
	}
	return v + unit
}

// captureValue 按匹配规则在文件内容中捕获当前值。v1.7（D-22 用户裁决）：匹配
// 到的是被注释的示例行且取值为占位符形态 `<…>`（如 Redis 默认配置
// `# maxmemory <bytes>`）时按未配置读取（value=""）——不把示例占位符当现值
// 展示给用户。被注释但取值非占位符（如 php.ini `; memory_limit = 128M`）保持
// 既有口径原样捕获。
func captureValue(re *regexp.Regexp, content string) string {
	m := re.FindStringSubmatch(content)
	if m == nil {
		return ""
	}
	commented := false
	trimmedLine := strings.TrimSpace(m[0])
	if strings.HasPrefix(trimmedLine, "#") || strings.HasPrefix(trimmedLine, ";") {
		commented = true
	}
	line := strings.TrimSpace(strings.TrimPrefix(m[0], m[1]))
	line = strings.TrimLeft(line, ";#")
	line = strings.TrimSpace(line)
	val := ""
	if i := strings.IndexAny(line, "=:"); i >= 0 {
		val = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line[i+1:]), ";"))
	} else if fields := strings.Fields(line); len(fields) >= 2 {
		val = strings.TrimSuffix(fields[len(fields)-1], ";")
	}
	if commented && isPlaceholderValue(val) {
		return ""
	}
	return val
}

// isPlaceholderValue 判断取值是否为配置示例占位符形态 `<…>`。
func isPlaceholderValue(v string) bool {
	v = strings.TrimSpace(v)
	return strings.HasPrefix(v, "<") && strings.HasSuffix(v, ">")
}

func (s *Service) resolveFiles(envType string, phpVersion ...string) []ConfigFileView {
	version := ""
	if len(phpVersion) > 0 {
		version = strings.TrimSpace(phpVersion[0])
	}
	defs := envFileDefs(envType)
	out := make([]ConfigFileView, 0, len(defs))
	for _, d := range defs {
		cands := append([]string{}, d.Candidates...)
		for _, g := range d.Globs {
			if s.cfs.glob == nil {
				continue
			}
			pattern := g
			// v1.11 D-36 ②：php_fpm 的 globs 按请求的 phpVersion 定字
			// （/etc/php/{X.Y}/fpm/php.ini 与 pool.d/www.conf）。
			if envType == storeenv.EnvPHPFPM && version != "" {
				pattern = strings.Replace(g, "/etc/php/*/fpm/", "/etc/php/"+version+"/fpm/", 1)
			}
			hits, err := s.cfs.glob(pattern)
			if err == nil {
				cands = append(hits, cands...)
			}
		}
		view := ConfigFileView{ID: d.ID, Label: d.Label}
		for _, p := range cands {
			if p == "" {
				continue
			}
			if s.cfs.exists(p) {
				view.Path, view.Exists = p, true
				break
			}
			if view.Path == "" {
				view.Path = p
			}
		}
		if view.Exists && envType == storeenv.EnvPHPFPM && version != "" && !strings.Contains(view.Path, "/etc/php/"+version+"/") {
			// 该版本定字路径不存在时仍回退候选（既有行为）。
		}
		if view.Exists && s.cfs.fileSize != nil {
			if size, err := s.cfs.fileSize(view.Path); err == nil {
				sz := size
				view.SizeBytes = &sz
				view.TooLarge = size > ConfigFileMaxBytes
			}
		}
		out = append(out, view)
	}
	return out
}

func (s *Service) fileByID(envType, fileID string, phpVersion ...string) (ConfigFileView, bool) {
	for _, f := range s.resolveFiles(envType, phpVersion...) {
		if f.ID == fileID {
			return f, true
		}
	}
	return ConfigFileView{}, false
}

func firstOpt(vals []string) string {
	if len(vals) == 0 {
		return ""
	}
	return strings.TrimSpace(vals[0])
}

func (s *Service) listItem(ctx context.Context, envType string) (EnvItem, error) {
	data, err := s.EnvList(ctx)
	if err != nil {
		return EnvItem{}, err
	}
	for _, it := range data.Items {
		if it.EnvType == envType {
			return it, nil
		}
	}
	return EnvItem{}, errcodeInvalidEnvType()
}

// EnvProfile GET /env/env/profile。v1.7（D-26）：超过 CONFIG_FILE_MAX_BYTES 的
// 文件不读内容——其常用项当前值为空串，configFiles[] 以 tooLarge=true 标注。
// v1.11：+query phpVersion?（php_fpm 按版本解析配置文件；响应 +phpVersion /
// phpVersions / defaultPhpVersion / multiVersionSupported）。
func (s *Service) EnvProfile(ctx context.Context, envType string, phpVersion ...string) (*EnvProfileData, error) {
	entry := CatalogByType(envType)
	if entry == nil {
		return nil, errcodeInvalidEnvType()
	}
	verPtr, phpVersions, defPtr, multiPtr, resolvedVer, ec := s.resolveProfilePHP(ctx, envType, firstOpt(phpVersion))
	if ec != nil {
		return nil, ec
	}
	if phpVersions == nil {
		phpVersions = []PHPVersionProfileItem{}
	}
	item, err := s.listItem(ctx, envType)
	if err != nil {
		return nil, err
	}
	files := s.resolveFiles(envType, resolvedVer)
	fileContent := map[string]string{}
	for _, f := range files {
		if !f.Exists || f.TooLarge {
			continue
		}
		b, err := s.cfs.readFile(f.Path)
		if err != nil {
			continue
		}
		fileContent[f.ID] = string(b)
	}
	settings := make([]SettingView, 0)
	for _, d := range envSettingDefs(envType) {
		val := ""
		if c, ok := fileContent[d.FileID]; ok {
			val = captureValue(d.Find, c)
		}
		settings = append(settings, SettingView{
			Key: d.Key, Label: d.Label, Hint: d.Hint, Type: d.Type,
			Value: displaySettingValue(d.Unit, val), FileID: d.FileID, Options: d.Options,
			Unit: d.Unit,
		})
	}
	hasService := len(entry.UnitByFamily) > 0 || len(entry.UnitPatternByFamily) > 0
	return &EnvProfileData{
		Item: item, HasService: hasService, ConfigFiles: files, Settings: settings,
		PackageSupported: s.goos == "linux" && packageManagersByEnv[envType] != nil,
		GeneratedAt:      formatTS(s.clock()),
		PHPVersion:       verPtr, PHPVersions: phpVersions,
		DefaultPHPVersion: defPtr, MultiVersionSupported: multiPtr,
	}, nil
}

// errConfigTooLarge ENV_007 超读取上限形态（D-26：data={path,sizeBytes,limitBytes,reason}）。
func errConfigTooLarge(ctx context.Context, path string, size int64) *errcode.Error {
	return errcode.ErrEnvConfigUnavailable.WithData(map[string]any{
		"path": path, "sizeBytes": size, "limitBytes": int64(ConfigFileMaxBytes),
		"reason": i18n.T(ctx,
			"文件大小超过读取上限 "+ConfigFileMaxBytesHuman+"，无法在面板中打开",
			"File size exceeds the read limit of "+ConfigFileMaxBytesHuman+" and cannot be opened in the panel")})
}

// ConfigFileGet GET /env/env/config-file。v1.7（D-26）：读取前取文件大小，超限
// 拒绝（不读取内容），ENV_007 data={path,sizeBytes,limitBytes,reason}。
func (s *Service) ConfigFileGet(ctx context.Context, envType, fileID string, phpVersion ...string) (*ConfigFileContentData, error) {
	if CatalogByType(envType) == nil {
		return nil, errcodeInvalidEnvType()
	}
	resolvedVer, _, _, _, ec := s.resolvePHPVersionParam(ctx, envType, firstOpt(phpVersion))
	if ec != nil {
		return nil, ec
	}
	f, ok := s.fileByID(envType, fileID, resolvedVer)
	if !ok {
		return nil, errcode.ErrEnvConfigUnavailable.WithData(map[string]any{
			"reason": i18n.T(ctx, "未知配置文件", "Unknown configuration file")})
	}
	if !f.Exists {
		return nil, errcode.ErrEnvConfigUnavailable.WithData(map[string]any{
			"path": f.Path, "reason": i18n.T(ctx, "文件不存在", "File does not exist")})
	}
	if s.cfs.fileSize != nil {
		if size, err := s.cfs.fileSize(f.Path); err == nil && size > ConfigFileMaxBytes {
			return nil, errConfigTooLarge(ctx, f.Path, size)
		}
	}
	b, err := s.cfs.readFile(f.Path)
	if err != nil {
		return nil, errcode.ErrEnvConfigUnavailable.WithData(map[string]any{"path": f.Path, "reason": err.Error()})
	}
	return &ConfigFileContentData{FileID: f.ID, Path: f.Path, Content: string(b)}, nil
}

// ConfigFileSave POST /env/env/save-config-file：读取大小前置（D-26）→ 读原
// 内容留内存 → 写入（0644）→ 配置校验（nginx/Apache）→ 校验失败还原原内容
// （ENV_008）→ 通过后生效一次并把结果经 apply 回报（v1.7 D-25：生效失败不回滚
// 文件、保存成功恒 code=0）→ 审计 env_config_updated（detail 含生效结果）。
func (s *Service) ConfigFileSave(ctx context.Context, actor *authsvc.Identity, envType, fileID, content string, phpVersion ...string) (*ConfigFileSavedData, error) {
	if CatalogByType(envType) == nil {
		return nil, errcodeInvalidEnvType()
	}
	resolvedVer, _, _, _, ec := s.resolvePHPVersionParam(ctx, envType, firstOpt(phpVersion))
	if ec != nil {
		return nil, ec
	}
	if len(content) > ConfigFileMaxBytes {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"content",
			"内容超过 "+ConfigFileMaxBytesHuman+" 大小上限",
			"Content exceeds the "+ConfigFileMaxBytesHuman+" size limit"))
	}
	f, ok := s.fileByID(envType, fileID, resolvedVer)
	if !ok || !f.Exists {
		return nil, errcode.ErrEnvConfigUnavailable.WithData(map[string]any{
			"reason": i18n.T(ctx, "配置文件不存在", "Configuration file does not exist")})
	}
	if s.cfs.fileSize != nil {
		if size, err := s.cfs.fileSize(f.Path); err == nil && size > ConfigFileMaxBytes {
			return nil, errConfigTooLarge(ctx, f.Path, size)
		}
	}
	apply, perr := s.saveConfigPipeline(ctx, envType, resolvedVer, []saveItem{{file: f, content: []byte(content)}})
	if perr != nil {
		return nil, perr
	}
	s.recordAudit(ctx, actor, "env_config_updated", ObjectTypeEnv, envType,
		applyAuditDetail(map[string]any{"envType": envType, "fileId": fileID, "path": f.Path}, apply))
	// v1.12 D-40：保存成功后留存快照（insert+裁剪同一 DB 事务；失败不阻断保存）。
	hist := s.recordConfigHistory(ctx, actor, envType, resolvedVer, "config_file",
		[]saveItem{{file: f, content: []byte(content)}})
	return &ConfigFileSavedData{FileID: f.ID, Path: f.Path, Apply: apply, HistoryRecorded: hist}, nil
}

// SettingsSave POST /env/env/save-settings（v1.7 D-22 全有或全无）：未知键
// AUTH_012、取值白名单 ENV_008 → 按键所属文件分组，**先在内存中对每个涉及
// 文件完成改写**（涉及文件超限 ENV_007、改写后将超限 ENV_008，均写入前拒绝）
// → 按清单顺序逐个写入 → 任一文件写入失败：已写入的文件全部还原后才返回
// ENV_008 → 校验失败：全部还原并返回 ENV_008 → 全部写入且校验通过后生效一次
// （D-25 apply 回报）→ 审计（不含取值）。
func (s *Service) SettingsSave(ctx context.Context, actor *authsvc.Identity, envType string, values map[string]string, phpVersion ...string) (*SettingsSavedData, error) {
	if CatalogByType(envType) == nil {
		return nil, errcodeInvalidEnvType()
	}
	resolvedVer, _, _, _, ec := s.resolvePHPVersionParam(ctx, envType, firstOpt(phpVersion))
	if ec != nil {
		return nil, ec
	}
	defs := envSettingDefs(envType)
	if len(defs) == 0 {
		return nil, errcode.ErrEnvConfigUnavailable.WithData(map[string]any{
			"reason": i18n.T(ctx, "该环境没有可调的常用项",
				"This environment has no tunable common settings")})
	}
	byKey := map[string]settingDef{}
	for _, d := range defs {
		byKey[d.Key] = d
	}
	// 按文件聚合（保清单顺序）；先做键与取值校验。
	perFile := map[string]map[string]string{}
	keys := make([]string, 0, len(values))
	for k, raw := range values {
		d, ok := byKey[k]
		if !ok {
			return nil, errcode.ErrValidation.WithFields(errcode.Field(
				k, "未知配置项", "Unknown configuration item"))
		}
		v, err := sanitizeSettingValue(raw)
		if err != nil {
			return nil, errcode.ErrEnvConfigInvalid.WithData(map[string]any{
				"reason": i18n.T(ctx, "取值不合法："+k, "Invalid value: "+k)})
		}
		v = storeSettingValue(d.Unit, v)
		if perFile[d.FileID] == nil {
			perFile[d.FileID] = map[string]string{}
		}
		perFile[d.FileID][k] = v
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		// 空提交：无文件写入、不生效（D-22：apply.outcome=skipped 如实）。
		skip := applySkipped(i18n.T(ctx, "没有需要保存的配置项",
			"There are no configuration items to save"), "")
		s.recordAudit(ctx, actor, "env_config_updated", ObjectTypeEnv, envType,
			applyAuditDetail(map[string]any{"envType": envType, "keys": keys}, skip))
		return &SettingsSavedData{EnvType: envType, Keys: keys, Apply: skip, HistoryRecorded: false}, nil
	}
	// 涉及文件按清单顺序排列。
	var fileIDs []string
	seen := map[string]bool{}
	for _, d := range defs {
		if _, ok := perFile[d.FileID]; ok && !seen[d.FileID] {
			seen[d.FileID] = true
			fileIDs = append(fileIDs, d.FileID)
		}
	}
	// 先在内存算好全部新内容（读取 + 大小前置校验 + 改写），失败即拒绝写入。
	items := make([]saveItem, 0, len(fileIDs))
	for _, fileID := range fileIDs {
		f, ok := s.fileByID(envType, fileID, resolvedVer)
		if !ok || !f.Exists {
			return nil, errcode.ErrEnvConfigUnavailable.WithData(map[string]any{
				"reason": i18n.T(ctx, "配置文件不存在", "Configuration file does not exist"), "fileId": fileID})
		}
		if s.cfs.fileSize != nil {
			if size, err := s.cfs.fileSize(f.Path); err == nil && size > ConfigFileMaxBytes {
				return nil, errConfigTooLarge(ctx, f.Path, size)
			}
		}
		b, err := s.cfs.readFile(f.Path)
		if err != nil {
			return nil, errcode.ErrEnvConfigUnavailable.WithData(map[string]any{"path": f.Path, "reason": err.Error()})
		}
		content := string(b)
		for _, d := range defs {
			v, ok := perFile[d.FileID][d.Key]
			if !ok {
				continue
			}
			if d.Find.MatchString(content) {
				content = d.Find.ReplaceAllString(content, d.Write("${1}", v))
			} else {
				if !strings.HasSuffix(content, "\n") {
					content += "\n"
				}
				content += d.Write("", v) + "\n"
			}
		}
		if len(content) > ConfigFileMaxBytes {
			return nil, errcode.ErrEnvConfigInvalid.WithData(map[string]any{
				"reason": i18n.T(ctx,
					"改写后的 "+f.Label+" 将超过 "+ConfigFileMaxBytesHuman+" 大小上限，无法保存",
					"The rewritten "+f.Label+" would exceed the "+ConfigFileMaxBytesHuman+" size limit and cannot be saved")})
		}
		items = append(items, saveItem{file: f, content: []byte(content)})
	}
	apply, perr := s.saveConfigPipeline(ctx, envType, resolvedVer, items)
	if perr != nil {
		return nil, perr
	}
	s.recordAudit(ctx, actor, "env_config_updated", ObjectTypeEnv, envType,
		applyAuditDetail(map[string]any{"envType": envType, "keys": keys}, apply))
	hist := s.recordConfigHistory(ctx, actor, envType, resolvedVer, "settings", items)
	return &SettingsSavedData{EnvType: envType, Keys: keys, Apply: apply, HistoryRecorded: hist}, nil
}

// saveItem 单文件待写入项（原内容留在内存，失败还原用）。
type saveItem struct {
	file    ConfigFileView
	content []byte
}

// saveConfigPipeline 多文件写回管线（v1.7 D-21/D-22/D-25）：逐个写入 → 任一
// 写入失败已写入的全部还原（全有或全无）→ 校验一次（nginx/Apache；失败全部
// 还原）→ 通过后生效一次并回报结果。写入/校验失败返回 ENV_008（保存未成功，
// 文件已还原）；**生效失败不是错误**——文件已保存，结果经 ApplyResult
// outcome=failed 回报，保存成功恒 code=0（D-25 ⑤）。原内容仅在管线内存中
// 保留，不落备份文件。
func (s *Service) saveConfigPipeline(ctx context.Context, envType, phpVersion string, items []saveItem) (ApplyResult, error) {
	// 读原内容留内存（还原依据）。
	origins := make([][]byte, len(items))
	for i, it := range items {
		orig, err := s.cfs.readFile(it.file.Path)
		if err != nil {
			return ApplyResult{}, errcode.ErrEnvConfigUnavailable.WithData(
				map[string]any{"path": it.file.Path, "reason": i18n.T(ctx,
					"读取原内容失败："+err.Error(),
					"Failed to read original content: "+err.Error())})
		}
		origins[i] = orig
	}
	// 逐个写入；失败 → 已写入的全部还原（ENV_008 reason 注明已恢复）。
	written := 0
	for i, it := range items {
		if err := s.cfs.writeFile(it.file.Path, it.content, 0o644); err != nil {
			zh := "写入失败：" + it.file.Label + "（已恢复原内容）：" + err.Error()
			en := "Write failed: " + it.file.Label + " (original content restored): " + err.Error()
			if rerr := s.restoreAll(items[:written], origins[:written]); rerr != nil {
				zh += "；还原失败，请人工检查：" + strings.Join(rerr, "、")
				en += "; restore failed, please check manually: " + strings.Join(rerr, "; ")
			}
			return ApplyResult{}, errcode.ErrEnvConfigInvalid.WithData(
				map[string]any{"reason": i18n.T(ctx, zh, en), "fileId": it.file.ID})
		}
		written = i + 1
	}
	// 校验一次；失败 → 全部还原（I-10：配置保存不写坏文件）。
	if verr := s.validateConfig(ctx, envType); verr != nil {
		zh := verr.Error()
		en := zh
		if rerr := s.restoreAll(items, origins); rerr != nil {
			zh += "；还原失败，请人工检查：" + strings.Join(rerr, "、")
			en += "; restore failed, please check manually: " + strings.Join(rerr, "; ")
		} else {
			zh += "（已恢复原内容）"
			en += " (original content restored)"
		}
		return ApplyResult{}, errcode.ErrEnvConfigInvalid.WithData(map[string]any{"reason": i18n.T(ctx, zh, en)})
	}
	return s.applyConfig(ctx, envType, phpVersion), nil
}

// restoreAll 还原全部已写入文件（返回还原失败的路径清单；逐个尽力还原）。
func (s *Service) restoreAll(items []saveItem, origins [][]byte) []string {
	var failed []string
	for i, it := range items {
		if err := s.cfs.writeFile(it.file.Path, origins[i], 0o644); err != nil {
			failed = append(failed, it.file.Path)
		}
	}
	return failed
}

// applyConfig 配置生效（v1.7 D-25）：①前置——目录条目无服务单元 → 不生效
// （skipped）；有单元但服务未运行（或运行态不可知，fail-closed）→ 不生效且
// **不因保存而启动服务**；②nginx 且运行中 → nginx -s reload（失败不再自动
// 回退重启）；③其余 → RestartUnit（网关等待 Job 终态 ≤90s，与 service-mgmt
// 同口径），必须检查 JobResult.Succeeded（W-05）；④生效只做一次。
func (s *Service) applyConfig(ctx context.Context, envType string, phpVersion ...string) ApplyResult {
	entry := CatalogByType(envType)
	if entry == nil || (len(entry.UnitByFamily) == 0 && len(entry.UnitPatternByFamily) == 0) {
		return applySkipped(i18n.T(ctx, "该环境没有需要重新加载的服务",
			"This environment has no services that need reloading"), "")
	}
	var unit string
	var detail sysd.UnitDetail
	ver := firstOpt(phpVersion)
	if envType == storeenv.EnvPHPFPM && ver != "" {
		// v1.11 D-36 ③：生效动作对该版本单元 php{X.Y}-fpm.service 执行。
		unit = phpFPMUnit(ver)
		if s.sysd != nil {
			if d, err := s.sysd.GetUnit(ctx, unit); err == nil {
				detail = d
			}
		}
	} else {
		ch := s.pack.DetectChannel()
		unit, detail, _ = s.unitFor(ctx, entry, ch.Family)
	}
	if unit == "" {
		return applySkipped(i18n.T(ctx, "该环境没有需要重新加载的服务",
			"This environment has no services that need reloading"), "")
	}
	if detail.ActiveState != "active" {
		return applySkipped(i18n.T(ctx,
			"服务当前未运行，新配置将在服务下次启动时生效",
			"The service is currently not running; the new configuration will take effect on next start"), unit)
	}
	if envType == storeenv.EnvNginx {
		if p, err := s.cfs.lookPath("nginx"); err == nil {
			rctx, cancel := context.WithTimeout(ctx, ConfigApplyTimeout)
			defer cancel()
			if out, rerr := s.cfs.run(rctx, p, []string{"-s", "reload"}); rerr == nil {
				return applyDone("reload", "")
			} else {
				reason := strings.TrimSpace(out)
				if reason == "" {
					reason = rerr.Error()
				}
				return applyFailed("reload", i18n.T(ctx,
					"重新加载失败："+truncateApplyReason(reason),
					"Reload failed: "+truncateApplyReason(reason)), unit)
			}
		}
		return applyFailed("reload", i18n.T(ctx,
			"重新加载失败：找不到 nginx，无法重新加载配置",
			"Reload failed: nginx not found; cannot reload configuration"), unit)
	}
	jr, err := s.sysd.RestartUnit(ctx, unit)
	if err != nil {
		if errors.Is(err, sysd.ErrJobTimeout) {
			return applyFailed("restart", i18n.T(ctx,
				"服务重启超时（90 秒内未完成），服务可能仍在启动中",
				"Service restart timed out (not completed within 90 seconds); the service may still be starting"), unit)
		}
		return applyFailed("restart", i18n.T(ctx,
			"服务重启失败："+truncateApplyReason(err.Error()),
			"Service restart failed: "+truncateApplyReason(err.Error())), unit)
	}
	if !jr.Succeeded {
		reason := jr.Reason
		if reason == "" {
			reason = i18n.T(ctx, "systemd 任务未成功完成", "systemd job did not complete successfully")
		}
		return applyFailed("restart", i18n.T(ctx,
			"服务重启失败（"+reason+"）", "Service restart failed ("+reason+")"), unit)
	}
	return applyDone("restart", "")
}

// ---- ApplyResult 便捷构造 ----

func strPtrOf(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func applyDone(action, reason string) ApplyResult {
	return ApplyResult{Outcome: "applied", Action: strPtrOf(action), Reason: strPtrOf(reason)}
}

func applyFailed(action, reason, unit string) ApplyResult {
	return ApplyResult{Outcome: "failed", Action: strPtrOf(action), Reason: strPtrOf(reason), Unit: strPtrOf(unit)}
}

func applySkipped(reason, unit string) ApplyResult {
	return ApplyResult{Outcome: "skipped", Action: nil, Reason: strPtrOf(reason), Unit: strPtrOf(unit)}
}

// applyAuditDetail 审计 detail 增生效结果（v1.7：applyOutcome/applyAction；
// 不含文件内容与取值）。
func applyAuditDetail(base map[string]any, apply ApplyResult) map[string]any {
	base["applyOutcome"] = apply.Outcome
	if apply.Action != nil {
		base["applyAction"] = *apply.Action
	}
	return base
}

// truncateApplyReason 生效失败原因截断（≤CONFIG_APPLY_REASON_MAX_BYTES 字节，
// 回退到完整 rune 边界）。
func truncateApplyReason(s string) string {
	if len(s) <= ConfigApplyReasonMaxBytes {
		return s
	}
	cut := s[:ConfigApplyReasonMaxBytes]
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	return cut
}

func (s *Service) validateConfig(ctx context.Context, envType string) error {
	var bin string
	var args []string
	switch envType {
	case storeenv.EnvNginx:
		bin, args = "nginx", []string{"-t"}
	case storeenv.EnvApache:
		for _, name := range []string{"apache2ctl", "apachectl", "httpd"} {
			if p, err := s.cfs.lookPath(name); err == nil {
				if name == "httpd" {
					bin, args = p, []string{"-t"}
				} else {
					bin, args = p, []string{"configtest"}
				}
				break
			}
		}
		if bin == "" {
			return nil // 找不到校验器不阻断写入，靠重启暴露
		}
	default:
		return nil
	}
	if bin == "nginx" {
		p, err := s.cfs.lookPath("nginx")
		if err != nil {
			return errors.New(i18n.T(ctx,
				"找不到 nginx，无法校验配置", "nginx not found; cannot validate configuration"))
		}
		bin = p
	}
	out, err := s.cfs.run(ctx, bin, args)
	if err != nil {
		msg := strings.TrimSpace(out)
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("%s", msg)
	}
	return nil
}

// ListVersions GET /env/env/versions（v1.6 补登 + C5 扩展 + v1.8 relation）：
// 候选包名=目录首选；envpack ListVersions（apt madison / rpm 系 list
// --showduplicates --cacheonly，W-04）解析去重保序；current=已装版本，「当前」
// 标记=完全相等或任一侧前缀匹配，未命中且 current 非空 → 置顶补入
// {version: current, current: true, relation: "same"}；**relation 由服务端按
// 版本比较给出**（v1.8 W-10；current 为空时全为 null）；latest /
// upgradeAvailable / note 为 C5 同一检测逻辑（经缓存，D-24）。
func (s *Service) ListVersions(ctx context.Context, envType string) (*VersionListData, error) {
	entry := CatalogByType(envType)
	if entry == nil {
		return nil, errcodeInvalidEnvType()
	}
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return nil, errcodeChannelUnavailable(ctx, "包管理器不可用（未检出 apt/dnf/yum）")
	}
	cands := entry.PkgByFamily[ch.Family]
	if len(cands) == 0 {
		return &VersionListData{EnvType: envType, Versions: []VersionItem{}}, nil
	}
	pkg := cands[0]
	_, cur, found, _ := s.installedPkg(ctx, entry, ch.Family)
	if found && pkg == "" {
		pkg = cands[0]
	}
	vers, err := s.pack.ListVersions(ctx, ch.Family, pkg)
	if err != nil {
		return nil, errcode.ErrEnvConfigUnavailable.WithData(map[string]any{"reason": err.Error()})
	}
	current := ""
	if found {
		current = cur
	}
	items := make([]VersionItem, 0, len(vers)+1)
	seen := false
	for _, v := range vers {
		isCur := current != "" && (v == current || strings.HasPrefix(current, v) || strings.HasPrefix(v, current))
		if isCur {
			seen = true
		}
		items = append(items, VersionItem{Version: v, Current: isCur,
			Relation: s.relationFor(ctx, ch.Family, current, v)})
	}
	if current != "" && !seen {
		items = append([]VersionItem{{Version: current, Current: true, Relation: strPtrOf("same")}}, items...)
	}
	latest, avail, note := s.versionsVerdict(ctx, envType, ch.Family, pkg, current)
	return &VersionListData{
		EnvType: envType, Current: current,
		Latest: latest, UpgradeAvailable: avail, Note: note,
		Versions: items,
	}, nil
}
