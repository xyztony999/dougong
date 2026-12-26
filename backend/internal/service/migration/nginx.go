package migration

import (
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// nginx.go 是只读 nginx 配置轻量解析器（S-92-02：主配置/include 关系/站点
// server 块/证书引用；只读不改写、不复制配置 ⚠️A2；不依赖宝塔版本号）。
// 仅提取迁移所需字段（server_name/listen/root/proxy_pass/ssl_certificate/
// ssl_certificate_key），容错优先：解析失败由调用方标 manual，不虚构可迁。

type nginxNode struct {
	Name     string
	Args     []string
	Children []*nginxNode
}

// tokenizeNginx 将配置切分为指令 token（注释剔除；单双引号内不切分；保留 {} ;）。
func tokenizeNginx(src string) ([]string, bool) {
	var tokens []string
	var cur strings.Builder
	inQuote := byte(0)
	escaped := false
	flush := func() {
		if cur.Len() > 0 {
			tokens = append(tokens, cur.String())
			cur.Reset()
		}
	}
	for i := 0; i < len(src); i++ {
		c := src[i]
		if inQuote != 0 {
			if escaped {
				cur.WriteByte(c)
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == inQuote {
				inQuote = 0
				continue
			}
			cur.WriteByte(c)
			continue
		}
		switch c {
		case '#':
			flush()
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case '\'', '"':
			inQuote = c
		case '{', '}', ';':
			flush()
			tokens = append(tokens, string(c))
		case ' ', '\t', '\r', '\n':
			flush()
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	if inQuote != 0 {
		return tokens, false
	}
	return tokens, true
}

// parseNginxConfig 将 token 解析为指令树（花括号不配对/深度超限返回 ok=false）。
func parseNginxConfig(src string) (*nginxNode, bool) {
	tokens, ok := tokenizeNginx(src)
	if !ok {
		return nil, false
	}
	root := &nginxNode{Name: "root"}
	stack := []*nginxNode{root}
	var words []string
	flushDirective := func() {
		if len(words) == 0 {
			return
		}
		node := &nginxNode{Name: words[0], Args: append([]string(nil), words[1:]...)}
		top := stack[len(stack)-1]
		top.Children = append(top.Children, node)
		words = words[:0]
	}
	for _, tok := range tokens {
		switch tok {
		case "{":
			if len(words) == 0 || len(stack) > 64 {
				return nil, false
			}
			node := &nginxNode{Name: words[0], Args: append([]string(nil), words[1:]...)}
			top := stack[len(stack)-1]
			top.Children = append(top.Children, node)
			stack = append(stack, node)
			words = words[:0]
		case "}":
			flushDirective()
			if len(stack) <= 1 {
				return nil, false
			}
			stack = stack[:len(stack)-1]
		case ";":
			flushDirective()
		default:
			words = append(words, tok)
		}
	}
	flushDirective()
	if len(stack) != 1 {
		return nil, false
	}
	return root, true
}

// nginxServerBlock 是提取后的站点 server 块信息。
type nginxServerBlock struct {
	ConfigFile     string
	Index          int
	Domains        []string
	Listen         []string
	RootPath       string
	ProxyUpstreams []string
	CertPath       string
	KeyPath        string
}

// extractServerBlocks 从解析树收集全部 server 块（含 include 递归解析的产物）。
func extractServerBlocks(root *nginxNode, configFile string, startIdx int) []nginxServerBlock {
	var blocks []nginxServerBlock
	var walk func(n *nginxNode)
	idx := startIdx
	walk = func(n *nginxNode) {
		for _, c := range n.Children {
			if c.Name == "server" && len(c.Children) > 0 {
				b := nginxServerBlock{ConfigFile: configFile, Index: idx}
				idx++
				var collect func(node *nginxNode)
				collect = func(node *nginxNode) {
					for _, d := range node.Children {
						switch d.Name {
						case "server_name":
							for _, a := range d.Args {
								a = strings.TrimSpace(a)
								if a != "" && a != "_" {
									b.Domains = appendUnique(b.Domains, a)
								}
							}
						case "listen":
							if len(d.Args) > 0 {
								b.Listen = appendUnique(b.Listen, strings.Join(d.Args, " "))
							}
						case "root":
							if len(d.Args) > 0 && d.Args[0] != "" {
								b.RootPath = strings.TrimRight(d.Args[0], "/")
							}
						case "proxy_pass":
							if len(d.Args) > 0 {
								b.ProxyUpstreams = appendUnique(b.ProxyUpstreams, d.Args[0])
							}
						case "ssl_certificate":
							if len(d.Args) > 0 {
								b.CertPath = d.Args[0]
							}
						case "ssl_certificate_key":
							if len(d.Args) > 0 {
								b.KeyPath = d.Args[0]
							}
						}
						if len(d.Children) > 0 {
							collect(d)
						}
					}
				}
				collect(c)
				blocks = append(blocks, b)
				continue
			}
			if len(c.Children) > 0 {
				walk(c)
			}
		}
	}
	walk(root)
	return blocks
}

// nginxFileResult 是单个 nginx 配置文件的解析结果。
type nginxFileResult struct {
	Path     string
	ReadErr  error
	ParseOK  bool
	Blocks   []nginxServerBlock
	Includes []string
}

// collectIncludeTargets 提取配置中的 include 目标（递归展开；环引用防御）。
func collectIncludeTargets(node *nginxNode) []string {
	var out []string
	var walk func(n *nginxNode)
	walk = func(n *nginxNode) {
		for _, c := range n.Children {
			if c.Name == "include" {
				out = append(out, c.Args...)
			}
			if len(c.Children) > 0 {
				walk(c)
			}
		}
	}
	walk(node)
	return out
}

// expandIncludePattern 展开 include 目标：支持绝对/相对路径与通配符（* ?）；
// 返回匹配到的文件（已排序去重）。
func expandIncludePattern(fs FileOps, baseDir, pattern string) []string {
	p := pattern
	if !filepath.IsAbs(p) {
		p = filepath.Join(baseDir, p)
	}
	p = filepath.Clean(p)
	if !strings.ContainsAny(p, "*?[") {
		if info, err := fs.Lstat(p); err == nil && !info.IsDir() {
			return []string{p}
		}
		return nil
	}
	dir := filepath.Dir(p)
	base := filepath.Base(p)
	entries, err := fs.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ok, merr := filepath.Match(base, e.Name())
		if merr == nil && ok {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(out)
	return out
}

// parseNginxFiles 从主配置开始递归解析 include 关系（环引用 visited 防御 +
// 深度上限），另追加 vhostDir 下的 *.conf。返回每个文件的解析结果。
func parseNginxFiles(fs FileOps, mainConf, vhostDir string) []nginxFileResult {
	visited := map[string]bool{}
	var results []nginxFileResult
	var parseFile func(path string, depth int)
	parseFile = func(path string, depth int) {
		if depth > 16 || visited[path] {
			return
		}
		visited[path] = true
		res := nginxFileResult{Path: path}
		b, err := fs.ReadFile(path)
		if err != nil {
			res.ReadErr = err
			results = append(results, res)
			return
		}
		root, ok := parseNginxConfig(string(b))
		res.ParseOK = ok
		if ok {
			res.Includes = collectIncludeTargets(root)
			res.Blocks = extractServerBlocks(root, path, 0)
		}
		results = append(results, res)
		if !ok {
			return
		}
		dir := filepath.Dir(path)
		for _, inc := range res.Includes {
			for _, target := range expandIncludePattern(fs, dir, inc) {
				if !strings.HasPrefix(filepath.Clean(target), filepath.Clean(vhostDir)) &&
					!strings.HasPrefix(filepath.Clean(target), filepath.Clean(filepath.Dir(mainConf))) {
					// 仅消费宝塔 nginx 配置根与 vhost 目录内文件，不越界解析系统配置。
					continue
				}
				parseFile(filepath.Clean(target), depth+1)
			}
		}
	}
	if info, err := fs.Lstat(mainConf); err == nil && !info.IsDir() {
		parseFile(mainConf, 0)
	}
	if entries, err := fs.ReadDir(vhostDir); err == nil {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".conf") {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, n := range names {
			parseFile(filepath.Join(vhostDir, n), 0)
		}
	}
	return results
}

// parseCertInfo 只读解析证书文件的 notAfter 与 issuer（不读取/不返回私钥内容；
// 解析失败返回 nil，不虚构）。
func parseCertInfo(fs FileOps, certPath string) (notAfter *string, issuer *string) {
	if certPath == "" {
		return nil, nil
	}
	b, err := fs.ReadFile(certPath)
	if err != nil {
		return nil, nil
	}
	block, _ := pem.Decode(b)
	if block == nil {
		return nil, nil
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, nil
	}
	na := cert.NotAfter.UTC().Format(time.RFC3339)
	iss := strings.TrimSpace(cert.Issuer.CommonName)
	if iss == "" {
		iss = cert.Issuer.String()
	}
	return &na, &iss
}

// certRenewalSource 判断证书来源（letsencrypt / imported）。
func certRenewalSource(certPath string) string {
	lower := strings.ToLower(certPath)
	if strings.Contains(lower, "letsencrypt") || strings.Contains(lower, "acme") || strings.Contains(lower, "/ssl/") {
		return "letsencrypt"
	}
	return "imported"
}

// extractRenewalScriptPath 从命令中识别宝塔自动续期脚本路径（acme_v2.py 等；
// 仅用于标记需人工，不迁移/不执行）。
func extractRenewalScriptPath(command string) *string {
	lower := strings.ToLower(command)
	if !strings.Contains(lower, "acme") && !strings.Contains(lower, "renew") && !strings.Contains(lower, "certbot") {
		return nil
	}
	if p := extractPanelPath(command); p != nil {
		return p
	}
	for _, tok := range strings.Fields(command) {
		if strings.Contains(tok, ".py") || strings.Contains(tok, ".sh") {
			return &tok
		}
	}
	return nil
}

// extractPanelPath 从命令文本中提取首个 /www/server 路径（脚本路径）。
func extractPanelPath(command string) *string {
	for _, tok := range strings.Fields(command) {
		cleaned := strings.Trim(tok, `"'`+"`"+",;()")
		if idx := strings.Index(cleaned, "/www/server/"); idx >= 0 {
			p := cleaned[idx:]
			if p != "" {
				out := p
				return &out
			}
		}
	}
	return nil
}

func appendUnique(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

func fileExistsInFS(fs FileOps, path string) bool {
	if path == "" {
		return false
	}
	info, err := fs.Lstat(path)
	return err == nil && !info.IsDir()
}

func dirExistsInFS(fs FileOps, path string) bool {
	if path == "" {
		return false
	}
	info, err := fs.Stat(path)
	return err == nil && info.IsDir()
}

func osFileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
