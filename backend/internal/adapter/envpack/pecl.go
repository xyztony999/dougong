package envpack

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"
)

// v1.12 包管理增强（api-env-mgmt.md v1.12 §C EnvPackGateway 新增方法，D-38）：
// PECL 扩展通道（按 PHP 版本寻址）、前置构建依赖补装与版本级启用 ini 写入。
// 全部命令字面量参数数组（R-08）；{X.Y} 与 {pkg} 由服务层白名单校验后传入。

const (
	// PeclSourceURL PECL 可用版本查询源（REST 元数据；实现期联网核对）。
	PeclSourceURL = "https://pecl.php.net"
	// peclEnableIniDirTemplate 版本级启用 ini 目录模板。
	peclEnableIniDirTemplate = "/etc/php/%s/%s/conf.d"
	// peclEnableIniTemplate 版本级启用 ini 文件模板。
	peclEnableIniTemplate = "/etc/php/%s/%s/conf.d/99-dougong-%s.ini"
)

// PeclPrerequisiteCheck 构建工具链检查（D-38）：cc 与 make 须在 PATH 中；
// ok=false 时 reason=build_tools_missing（面板不代装编译器）。
func (g *Gateway) PeclPrerequisiteCheck(ctx context.Context, phpVersion string) (bool, string) {
	_ = ctx
	for _, bin := range []string{"cc", "make"} {
		if _, err := g.lookPath(bin); err != nil {
			return false, "build_tools_missing"
		}
	}
	return true, ""
}

// ProbePecl pecl 命令可用性探测（LookPath 零副作用）。
func (g *Gateway) ProbePecl(ctx context.Context) bool {
	_ = ctx
	_, err := g.lookPath("pecl")
	return err == nil
}

// EnsurePeclPrereqs 补装 PECL 构建前置依赖（php-pear 与 php{X.Y}-dev，经既有
// distro Install 通道；失败即返回错误，调用方把输出环注记 [pecl] 并按任务
// failed 处理）。
func (g *Gateway) EnsurePeclPrereqs(ctx context.Context, family, phpVersion string) (string, error) {
	pkgs := []string{"php-pear"}
	if phpVersion != "" {
		if family == "apt" {
			pkgs = append(pkgs, "php"+phpVersion+"-dev")
		} else {
			pkgs = append(pkgs, "php-devel")
		}
	}
	var outs []string
	for _, pkg := range pkgs {
		out, err := g.Install(ctx, family, pkg)
		outs = append(outs, out)
		if err != nil {
			return strings.Join(outs, "\n"), fmt.Errorf("envpack: install pecl prerequisite %s: %w", pkg, err)
		}
	}
	return strings.Join(outs, "\n"), nil
}

// ListPeclPackages pecl 扩展清单（`pecl list`，按 PHP 版本寻址；版本级启用
// ini 与 php 版本由服务层保证）。解析失败/命令失败如实返回错误。
func (g *Gateway) ListPeclPackages(ctx context.Context, phpVersion string) ([]PkgEntry, error) {
	_ = phpVersion
	out, err := g.runPkgList(ctx, "pecl", "list")
	if err != nil {
		return nil, cmdErr("envpack: pecl list", out, err)
	}
	return parsePeclList(out), nil
}

// parsePeclList 解析 `pecl list` 表格输出（跳过标题与表头，取 Package Version State）。
func parsePeclList(out string) []PkgEntry {
	entries := []PkgEntry{}
	started := false
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if !started {
			if len(fields) >= 1 && fields[0] == "Package" {
				started = true
			}
			continue
		}
		if len(fields) < 2 || strings.HasPrefix(line, "=") {
			continue
		}
		entries = append(entries, PkgEntry{Name: fields[0], Version: fields[1]})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries
}

// PeclListVersions PECL REST 元数据可用版本（GET /rest/r/{pkg}/allreleases2.xml；
// 联网=R-09 用户主动例外；404=ErrPackageNotFound；空/不可解析=ErrListUnparsed）。
func (g *Gateway) PeclListVersions(ctx context.Context, pkgName string) ([]string, error) {
	u := strings.TrimSuffix(PeclSourceURL, "/") + "/rest/r/" + url.PathEscape(pkgName) + "/allreleases2.xml"
	body, err := g.peclGet(ctx, u)
	if err != nil {
		var se *HTTPStatusError
		if errors.As(err, &se) && se.Code == http.StatusNotFound {
			return nil, fmt.Errorf("%w: %s", ErrPackageNotFound, pkgName)
		}
		return nil, fmt.Errorf("envpack: pecl metadata %s: %w", pkgName, err)
	}
	vers, ok := parsePeclReleases(body)
	if !ok || len(vers) == 0 {
		return nil, fmt.Errorf("%w: pecl releases", ErrListUnparsed)
	}
	sort.Slice(vers, func(i, j int) bool {
		c, okA := CompareSemver(vers[i], vers[j])
		if okA {
			return c > 0
		}
		return vers[i] > vers[j]
	})
	return vers, nil
}

// parsePeclReleases 容错解析 PECL allreleases2.xml：收集 <v> 版本节点（容忍
// 命名空间与嵌套结构差异）；无 XML 形态时尝试按行提取 <v>…</v>。
func parsePeclReleases(body []byte) ([]string, bool) {
	dec := xml.NewDecoder(bytes.NewReader(body))
	seen := map[string]bool{}
	var vers []string
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			dec = nil
			break
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "v" {
			continue
		}
		var v string
		if err := dec.DecodeElement(&v, &se); err != nil {
			continue
		}
		v = strings.TrimSpace(html.UnescapeString(v))
		if v != "" && !seen[v] {
			seen[v] = true
			vers = append(vers, v)
		}
	}
	if len(vers) == 0 && dec == nil {
		// 非良构 XML：按 <v>...</v> 片段容错提取。
		re := regexp.MustCompile(`<v>\s*([^<\s]+)\s*</v>`)
		for _, m := range re.FindAllStringSubmatch(string(body), -1) {
			v := strings.TrimSpace(m[1])
			if v != "" && !seen[v] {
				seen[v] = true
				vers = append(vers, v)
			}
		}
	}
	return vers, len(vers) > 0
}

var peclSoExtRe = regexp.MustCompile(`(?:Installing\s+'[^']*/([A-Za-z0-9_.-]+)\.so'|extension=([A-Za-z0-9_-]+)\.so)`)

// parsePeclExt 从 pecl 安装/升级输出解析 .so 扩展名（解析不出回落小写包名）。
func parsePeclExt(output, pkg string) string {
	if m := peclSoExtRe.FindStringSubmatch(output); m != nil {
		if m[1] != "" {
			return m[1]
		}
		if m[2] != "" {
			return m[2]
		}
	}
	return strings.ToLower(pkg)
}

// writePeclEnableIni 写入版本级启用配置（fpm 与 cli 两个文件；内容
// `extension=<ext>.so`）；路径由已校验 {X.Y} 与 {pkg} 拼为字面量路径。
func (g *Gateway) writePeclEnableIni(phpVersion, pkg, ext string) error {
	if !phpVersionRe.MatchString(phpVersion) {
		return fmt.Errorf("envpack: invalid php version %q", phpVersion)
	}
	if !peclPkgRe.MatchString(pkg) {
		return fmt.Errorf("envpack: invalid pecl package %q", pkg)
	}
	content := []byte("extension=" + ext + ".so\n")
	for _, sapi := range []string{"fpm", "cli"} {
		dir := fmt.Sprintf(peclEnableIniDirTemplate, phpVersion, sapi)
		if err := g.mkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("envpack: mkdir %s: %w", dir, err)
		}
		path := fmt.Sprintf(peclEnableIniTemplate, phpVersion, sapi, pkg)
		if err := g.writeFile(path, content, 0o644); err != nil {
			return fmt.Errorf("envpack: write %s: %w", path, err)
		}
	}
	return nil
}

// removePeclEnableIni 移除版本级启用配置（两个文件；不存在视为已移除）。
func (g *Gateway) removePeclEnableIni(phpVersion, pkg string) error {
	if !phpVersionRe.MatchString(phpVersion) {
		return fmt.Errorf("envpack: invalid php version %q", phpVersion)
	}
	if !peclPkgRe.MatchString(pkg) {
		return fmt.Errorf("envpack: invalid pecl package %q", pkg)
	}
	for _, sapi := range []string{"fpm", "cli"} {
		path := fmt.Sprintf(peclEnableIniTemplate, phpVersion, sapi, pkg)
		if err := g.removeFile(path); err != nil && !errors.Is(err, fs.ErrNotExist) && !os.IsNotExist(err) {
			return fmt.Errorf("envpack: remove %s: %w", path, err)
		}
	}
	return nil
}

var peclPkgRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]{0,63}$`)

// PeclInstall 安装 PECL 扩展（pecl install <pkg>[-<ver>]，非交互；成功后写
// 版本级启用 ini）。version 空=最新版。
func (g *Gateway) PeclInstall(ctx context.Context, phpVersion, pkg, version string) (string, error) {
	arg := pkg
	if version != "" {
		arg = pkg + "-" + version
	}
	out, err := g.peclRun(ctx, "pecl", "install", arg)
	if err != nil {
		if strings.Contains(out, "already installed") {
			// 已安装重复提交=重装/幂等语义：继续写 ini 视为成功并如实输出。
			if werr := g.writePeclEnableIni(phpVersion, pkg, parsePeclExt(out, pkg)); werr != nil {
				return out, werr
			}
			return out, nil
		}
		return out, cmdErr("envpack: pecl install "+arg, out, err)
	}
	ext := parsePeclExt(out, pkg)
	if werr := g.writePeclEnableIni(phpVersion, pkg, ext); werr != nil {
		return out, werr
	}
	return out, nil
}

// PeclUpgrade 升级 PECL 扩展（pecl upgrade <pkg>；按需重写启用 ini）。
func (g *Gateway) PeclUpgrade(ctx context.Context, phpVersion, pkg string) (string, error) {
	out, err := g.peclRun(ctx, "pecl", "upgrade", pkg)
	if err != nil {
		return out, cmdErr("envpack: pecl upgrade "+pkg, out, err)
	}
	ext := parsePeclExt(out, pkg)
	if werr := g.writePeclEnableIni(phpVersion, pkg, ext); werr != nil {
		return out, werr
	}
	return out, nil
}

// PeclUninstall 卸载 PECL 扩展（先移除两个启用 ini，再 pecl uninstall）。
func (g *Gateway) PeclUninstall(ctx context.Context, phpVersion, pkg string) (string, error) {
	if err := g.removePeclEnableIni(phpVersion, pkg); err != nil {
		return "", err
	}
	out, err := g.peclRun(ctx, "pecl", "uninstall", pkg)
	if err != nil {
		return out, cmdErr("envpack: pecl uninstall "+pkg, out, err)
	}
	return out, nil
}

// peclRun 执行 pecl 命令（生产经 runStdin 喂空行接受默认交互；测试注入
// runCmd 时回落 runCmd）。
func (g *Gateway) peclRun(ctx context.Context, name string, args ...string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, OpTimeout)
	defer cancel()
	if g.runStdin != nil {
		return g.runStdin(cctx, nil, name, args, strings.Repeat("\n", 16))
	}
	return g.runCmd(cctx, nil, name, args)
}

// runPkgList 只读清单命令（30s 超时；经 runCmd 注入点路由）。
func (g *Gateway) runPkgList(ctx context.Context, name string, args ...string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, pkgListTimeout)
	defer cancel()
	return g.runCmd(cctx, nil, name, args)
}

// runCaptureStdin 生产 pecl 执行（字面量参数数组 R-08；标准输入喂空行）。
func runCaptureStdin(ctx context.Context, env map[string]string, name string, args []string, stdin string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...) // R-08：参数数组，不经 shell
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	cmd.Stdin = strings.NewReader(stdin)
	if len(env) > 0 {
		e := cmd.Environ()
		for k, v := range env {
			e = append(e, k+"="+v)
		}
		cmd.Env = e
	}
	err := cmd.Run()
	out := buf.String()
	if err != nil {
		if ctx.Err() != nil {
			return out, fmt.Errorf("envpack: %s: timeout: %w (cause: %v)", name, ctx.Err(), err)
		}
		return out, fmt.Errorf("envpack: %s: %w", name, err)
	}
	return out, nil
}

// fetchPeclDoc 生产 PECL REST 元数据下载（30s 超时；2 MiB 上限；非 2xx →
// *HTTPStatusError）。
func fetchPeclDoc(ctx context.Context, u string) ([]byte, error) {
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }() //nolint:errcheck // teardown 弃错
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &HTTPStatusError{Code: resp.StatusCode}
	}
	return io.ReadAll(io.LimitReader(resp.Body, 2<<20))
}
