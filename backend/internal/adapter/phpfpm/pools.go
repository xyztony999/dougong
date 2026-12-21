package phpfpm

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// v3.5 PHP-FPM pool 管理（api-site-mgmt.md v3.5 D-28 / 4.2.5 PhpFpmGateway
// 扩展）：按版本目录读取 /etc/php/{X.Y}/fpm/pool.d/*.conf + 既有解析根
// （RHEL 只读，phpVersion=""）；读写删 pool 文件；`php-fpm{X.Y} -t` 检测；
// PoolDir。文件 IO / 命令均经注入点，测试零实况依赖（R-08 参数数组）。

// PoolMarkerPrefix 面板创建 pool 文件的标记前缀（D-28 ②；首行后接 X.Y）。
const PoolMarkerPrefix = "; dougong: pool php="

// PoolFileMode 面板创建 pool 文件权限（D-28 ③⑤）。
const PoolFileMode os.FileMode = 0o644

// ErrTestBinaryMissing 配置检测二进制缺失（调用方映射 SITE_023
// data.reason=test_binary_missing）。
var ErrTestBinaryMissing = errors.New("phpfpm: test binary missing")

// PoolDetail 是单个 pool 的详情投影（D-28 ① / PhpFpmGateway.ListPoolsByVersion）。
type PoolDetail struct {
	PhpVersion string
	Name       string
	Socket     string
	File       string
	Managed    bool
	Reserved   bool
	User       string
	Group      string
	PM         string
	PMValues   map[string]string // pm.max_children 等键原值
	Limits     map[string]string // upload_max_filesize / post_max_size / memory_limit / max_execution_time
	ParseError string
}

var phpVerDirRe = regexp.MustCompile(`^[0-9]+\.[0-9]+$`)
var phpVersionRe = regexp.MustCompile(`^[0-9]+\.[0-9]+$`)

func defaultRunCmd(ctx context.Context, name string, args []string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	return buf.String(), err
}

// SetPHPRoot 覆盖版本化布局根（测试/非标准布局用；空值忽略）。
func (g *Gateway) SetPHPRoot(root string) {
	if root != "" {
		g.phpRoot = root
	}
}

// SetLegacyRoots 覆盖存量布局解析根（测试用；空值忽略）。
func (g *Gateway) SetLegacyRoots(roots []string) {
	if len(roots) > 0 {
		g.legacyRoots = append([]string(nil), roots...)
	}
}

// ListPoolsByVersion 按 PHP 版本目录读取 pool 详情（D-28 ①）：
// /etc/php/{X.Y}/fpm/pool.d/*.conf（版本由路径段得出）+ 既有解析根
// （RHEL 只读，phpVersion=""、managed=false）。每次实时读取无缓存。
func (g *Gateway) ListPoolsByVersion(ctx context.Context) ([]PoolDetail, error) {
	if g.phpRoot == "" {
		g.phpRoot = DefaultPHPRoot
	}
	if g.statFile == nil {
		g.statFile = os.Stat
	}
	out := []PoolDetail{}
	// Debian/Ubuntu 版本化布局：/etc/php/{X.Y}/fpm/pool.d。
	if pattern := filepath.Join(g.phpRoot, "*", "fpm", "pool.d"); true {
		dirs, gerr := filepath.Glob(pattern)
		if gerr != nil {
			return nil, fmt.Errorf("phpfpm: glob %s: %w", pattern, gerr)
		}
		sort.Strings(dirs)
		for _, dir := range dirs {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			info, serr := g.statFile(dir)
			if serr != nil || !info.IsDir() {
				continue
			}
			version := filepath.Base(filepath.Dir(filepath.Dir(dir)))
			if !phpVerDirRe.MatchString(version) {
				continue
			}
			files, ferr := confFiles(dir)
			if ferr != nil {
				return nil, ferr
			}
			for _, f := range files {
				details, perr := parsePoolDetailFile(f, version)
				if perr != nil {
					return nil, perr
				}
				out = append(out, details...)
			}
		}
	}
	// RHEL / 既有布局（只读呈现，phpVersion=""）。
	legacyRoots := g.legacyRoots
	if legacyRoots == nil {
		legacyRoots = DefaultLegacyPoolRoots
	}
	visited := map[string]bool{}
	for _, root := range legacyRoots {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		files, ferr := expandRoot(root)
		if ferr != nil {
			return nil, ferr
		}
		for _, f := range files {
			if visited[f] {
				continue
			}
			visited[f] = true
			// 跳过已按版本目录扫描过的 /etc/php/{X.Y}/... 文件，避免重复。
			if isVersionedPoolFile(f, g.phpRoot) {
				continue
			}
			details, perr := parsePoolDetailFile(f, "")
			if perr != nil {
				return nil, perr
			}
			out = append(out, details...)
		}
	}
	return out, nil
}

func isVersionedPoolFile(file, phpRoot string) bool {
	if phpRoot == "" {
		return false
	}
	if !strings.HasPrefix(filepath.Clean(file), filepath.Clean(phpRoot)+string(filepath.Separator)) {
		return false
	}
	rel, err := filepath.Rel(phpRoot, file)
	if err != nil {
		return false
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	return len(parts) >= 4 && phpVerDirRe.MatchString(parts[0]) && parts[1] == "fpm" && parts[2] == "pool.d"
}

// parsePoolDetailFile 解析一个 pool 配置文件（可含多个 [pool] 段）；返回各
// pool 的详情。首行（去空白）匹配面板标记 prefix + 版本号且版本一致 → managed。
func parsePoolDetailFile(path, phpVersion string) ([]PoolDetail, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("phpfpm: open %s: %w", path, err)
	}
	defer f.Close()
	firstLine := ""
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var details []PoolDetail
	var cur *PoolDetail
	lineNo := 0
	flush := func() {
		if cur == nil {
			return
		}
		if cur.PMValues == nil {
			cur.PMValues = map[string]string{}
		}
		if cur.Limits == nil {
			cur.Limits = map[string]string{}
		}
		cur.PhpVersion = phpVersion
		cur.File = path
		cur.Reserved = cur.Name == "www"
		details = append(details, *cur)
		cur = nil
	}
	for sc.Scan() {
		lineNo++
		raw := sc.Text()
		trimmed := strings.TrimSpace(raw)
		if lineNo == 1 {
			firstLine = trimmed
		}
		if trimmed == "" || strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			flush()
			name := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			if name == "" || name == "global" {
				continue
			}
			managed := false
			if phpVersion != "" && strings.HasPrefix(firstLine, PoolMarkerPrefix) {
				markerVer := strings.TrimSpace(strings.TrimPrefix(firstLine, PoolMarkerPrefix))
				managed = markerVer == phpVersion
			}
			cur = &PoolDetail{Name: name, Managed: managed,
				PMValues: map[string]string{}, Limits: map[string]string{}}
			continue
		}
		if cur == nil {
			continue
		}
		key, val, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		switch {
		case key == "user":
			cur.User = val
		case key == "group":
			cur.Group = val
		case key == "pm":
			cur.PM = val
		case key == "listen":
			cur.Socket = val
		case strings.HasPrefix(key, "pm."):
			cur.PMValues[key] = val
		case strings.HasPrefix(key, "php_admin_value[") && strings.HasSuffix(key, "]"):
			lim := strings.TrimSuffix(strings.TrimPrefix(key, "php_admin_value["), "]")
			cur.Limits[lim] = val
		case strings.HasPrefix(key, "php_value[") && strings.HasSuffix(key, "]"):
			lim := strings.TrimSuffix(strings.TrimPrefix(key, "php_value["), "]")
			if _, exists := cur.Limits[lim]; !exists {
				cur.Limits[lim] = val
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("phpfpm: scan %s: %w", path, err)
	}
	flush()
	return details, nil
}

// ReadPoolFile 读取 pool 配置文件原文（detail；读取上限由 service 层判定）。
func (g *Gateway) ReadPoolFile(ctx context.Context, file string) (string, int64, error) {
	if err := ctx.Err(); err != nil {
		return "", 0, err
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return "", 0, err
	}
	return string(b), int64(len(b)), nil
}

// WritePoolFile 原子写 pool 配置文件（同目录临时文件 + rename，0644）。
func (g *Gateway) WritePoolFile(ctx context.Context, file, content string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dir := filepath.Dir(file)
	tmp, err := os.CreateTemp(dir, ".pool-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Chmod(name, PoolFileMode); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, file); err != nil {
		_ = os.Remove(name)
		return err
	}
	return os.Chmod(file, PoolFileMode)
}

// RemovePoolFile 删除 pool 配置文件（不存在视为已清理）。
func (g *Gateway) RemovePoolFile(ctx context.Context, file string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// TestPoolConfig 执行 `php-fpm{X.Y} -t`（参数数组）。二进制缺席 →
// ErrTestBinaryMissing（调用方映射 SITE_023 reason=test_binary_missing）；
// 退出码非 0 → ok=false + output（err=nil）。
func (g *Gateway) TestPoolConfig(ctx context.Context, phpVersion string) (ok bool, output string, err error) {
	if !phpVersionRe.MatchString(phpVersion) {
		return false, "", fmt.Errorf("phpfpm: invalid php version %q", phpVersion)
	}
	binDir := g.testBinDir
	if binDir == "" {
		binDir = "/usr/sbin"
	}
	bin := filepath.Join(binDir, "php-fpm"+phpVersion)
	stat := g.statFile
	if stat == nil {
		stat = os.Stat
	}
	if info, serr := stat(bin); serr != nil || info.IsDir() {
		// 固定路径缺席：再经 lookPath 回退（发行版二进制可能在 PATH）。
		lp := g.lookPath
		if lp == nil {
			lp = exec.LookPath
		}
		found, lerr := lp("php-fpm" + phpVersion)
		if lerr != nil {
			return false, "", ErrTestBinaryMissing
		}
		bin = found
	}
	run := g.runCmd
	if run == nil {
		run = defaultRunCmd
	}
	out, rerr := run(ctx, bin, []string{"-t"})
	out = strings.TrimSpace(out)
	if rerr != nil {
		var ee *exec.ExitError
		if errors.As(rerr, &ee) {
			return false, out, nil
		}
		if errors.Is(rerr, os.ErrNotExist) || errors.Is(rerr, exec.ErrNotFound) {
			return false, "", ErrTestBinaryMissing
		}
		return false, out, rerr
	}
	return true, out, nil
}

// PoolDir 版本 pool.d 目录（/etc/php/{X.Y}/fpm/pool.d）；不存在 exists=false。
func (g *Gateway) PoolDir(phpVersion string) (dir string, exists bool) {
	root := g.phpRoot
	if root == "" {
		root = DefaultPHPRoot
	}
	dir = filepath.Join(root, phpVersion, "fpm", "pool.d")
	stat := g.statFile
	if stat == nil {
		stat = os.Stat
	}
	info, err := stat(dir)
	if err != nil || !info.IsDir() {
		return dir, false
	}
	return dir, true
}
