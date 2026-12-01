package nginxx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ---- include 覆盖检测（D-22）单元测试：文件系统经内存假 FS 注入，无 nginx
// 实机亦可测；路径断言先 ToSlash 归一（Windows/Linux 均稳）。----

// memFS 内存文件系统（sizeOverride 可注入超限单文件；unreadable 注入不可读）。
type memFS struct {
	files        map[string]string
	sizeOverride map[string]int64
	unreadable   map[string]bool
}

func newMemFS() *memFS {
	return &memFS{files: map[string]string{}, sizeOverride: map[string]int64{}, unreadable: map[string]bool{}}
}

func (m *memFS) put(path, content string) {
	m.files[filepath.Clean(path)] = content
}

func (m *memFS) ReadFile(path string) (string, error) {
	p := filepath.Clean(path)
	if m.unreadable[p] {
		return "", os.ErrPermission
	}
	c, ok := m.files[p]
	if !ok {
		return "", os.ErrNotExist
	}
	return c, nil
}

func (m *memFS) Glob(pattern string) ([]string, error) {
	base := filepath.Base(pattern)
	dir := filepath.Dir(pattern)
	var out []string
	for p := range m.files {
		if filepath.Dir(p) == dir {
			if ok, err := filepath.Match(base, filepath.Base(p)); err == nil && ok {
				out = append(out, p)
			}
		}
	}
	return out, nil
}

func (m *memFS) Stat(path string) (ConfFileInfo, error) {
	p := filepath.Clean(path)
	if m.unreadable[p] {
		return ConfFileInfo{}, os.ErrPermission
	}
	c, ok := m.files[p]
	if !ok {
		return ConfFileInfo{}, os.ErrNotExist
	}
	size := int64(len(c))
	if v, has := m.sizeOverride[p]; has {
		size = v
	}
	return ConfFileInfo{Size: size}, nil
}

func slash(s string) string { return filepath.ToSlash(filepath.Clean(s)) }

// resolveIn 解析内存 FS 内的主配置（便捷入口）。
func resolveIn(m *memFS, main string) IncludeReport {
	report, err := ResolveIncludes(m, main, DefaultResolveOptions())
	if err != nil {
		panic(err) // 契约：永不返回业务失败
	}
	return report
}

const mainConfOK = `
events {}

http {
    include conf.d/*.conf;
}
`

// 主配置只 include conf.d/*.conf（实机事故形态）：conf.d loaded+acceptsNew、
// sites-enabled 未加载；嵌套 include 上下文继承 http（a.conf 顶层 include
// sites-enabled/* → 该目录同样可放入新文件）；文件 ∈ IncludedFiles。
func TestResolveIncludesChainAndContext(t *testing.T) {
	m := newMemFS()
	m.put("/etc/nginx/nginx.conf", mainConfOK)
	m.put("/etc/nginx/conf.d/a.conf", "include /etc/nginx/sites-enabled/*;\nserver { listen 80; }\n")
	m.put("/etc/nginx/sites-enabled/app.conf", "server { listen 8080; }\n")

	report := resolveIn(m, "/etc/nginx/nginx.conf")
	if report.Status != CoverageOK {
		t.Fatalf("status = %s, want ok", report.Status)
	}
	if len(report.Edges) != 2 {
		t.Fatalf("edges = %d, want 2（主配置与 a.conf 各一条）", len(report.Edges))
	}
	main := slash("/etc/nginx/nginx.conf")
	if !FileLoaded(&report, main) {
		t.Fatalf("主配置应计入 IncludedFiles")
	}
	if !FileLoaded(&report, "/etc/nginx/conf.d/a.conf") || !FileLoaded(&report, "/etc/nginx/sites-enabled/app.conf") {
		t.Fatalf("include 链内文件应标记 loaded")
	}
	if FileLoaded(&report, "/etc/nginx/conf.d/absent.conf") {
		t.Fatalf("链外文件不应标记 loaded")
	}
	if !DirLoaded(&report, "/etc/nginx/conf.d") || !DirLoaded(&report, "/etc/nginx/sites-enabled") {
		t.Fatalf("conf.d 与嵌套展开的 sites-enabled 均应 loaded")
	}
	if DirLoaded(&report, "/etc/nginx/vhost.d") {
		t.Fatalf("vhost.d 未被 include 不应 loaded")
	}
	// acceptsNew：conf.d（http 段通配符）与 sites-enabled（a.conf 顶层——经
	// include 链继承 http 上下文）均可放入新文件。
	if !DirAcceptsNew(&report, "/etc/nginx/conf.d") || !DirAcceptsNew(&report, "/etc/nginx/sites-enabled") {
		t.Fatalf("conf.d/sites-enabled 应 acceptsNew")
	}
	// 上下文链：a.conf 内的 include 继承 http。
	for i := range report.Edges {
		e := &report.Edges[i]
		if strings.HasSuffix(slash(e.File), "conf.d/a.conf") && e.Context[len(e.Context)-1] != "http" {
			t.Fatalf("a.conf 顶层 include 上下文 = %v, want 末端 http（继承）", e.Context)
		}
	}
}

// 非惯例目录中被加载的站点配置 → OtherLoadedDirs；不含 server 块或非 .conf
// 的被加载文件不产生目录结论。
func TestOtherLoadedDirs(t *testing.T) {
	m := newMemFS()
	m.put("/etc/nginx/nginx.conf", "http {\n    include custom/*.conf;\n    include mime.types;\n}\n")
	m.put("/etc/nginx/custom/vhost.conf", "server { listen 80; }\n")
	m.put("/etc/nginx/mime.types", "types {}\n")

	report := resolveIn(m, "/etc/nginx/nginx.conf")
	got := OtherLoadedDirs(&report, []string{"/etc/nginx/conf.d", "/etc/nginx/sites-enabled", "/etc/nginx/vhost.d"})
	if len(got) != 1 || slash(got[0]) != "/etc/nginx/custom" {
		t.Fatalf("otherLoadedDirs = %v, want [/etc/nginx/custom]（mime.types 无 server 块不计）", got)
	}
}

// 主配置不存在/不可读 → unknown（不标记任何文件为未加载）。
func TestResolveIncludesUnknown(t *testing.T) {
	m := newMemFS()
	m.put("/etc/nginx/conf.d/a.conf", "server {}\n") // 文件存在但主配置缺失
	report := resolveIn(m, "/etc/nginx/nginx.conf")
	if report.Status != CoverageUnknown {
		t.Fatalf("status = %s, want unknown", report.Status)
	}
	if len(report.IncludedFiles) != 0 || FileLoaded(&report, "/etc/nginx/conf.d/a.conf") {
		t.Fatalf("unknown 结论不得标记任何文件为已加载")
	}
	m.put("/etc/nginx/nginx.conf", mainConfOK)
	m.unreadable[filepath.Clean("/etc/nginx/nginx.conf")] = true
	report = resolveIn(m, "/etc/nginx/nginx.conf")
	if report.Status != CoverageUnknown {
		t.Fatalf("主配置不可读 status = %s, want unknown", report.Status)
	}
}

// partial：精确 include 目标缺失 / 被包含文件不可读 / 单文件超大小上限。
func TestResolveIncludesPartial(t *testing.T) {
	// 精确 include 目标缺失。
	m := newMemFS()
	m.put("/etc/nginx/nginx.conf", "http {\n    include conf.d/gone.conf;\n    include conf.d/a.conf;\n}\n")
	m.put("/etc/nginx/conf.d/a.conf", "server {}\n")
	report := resolveIn(m, "/etc/nginx/nginx.conf")
	if report.Status != CoveragePartial {
		t.Fatalf("目标缺失 status = %s, want partial", report.Status)
	}
	if !FileLoaded(&report, "/etc/nginx/conf.d/a.conf") {
		t.Fatalf("partial 按已解析部分给结论：a.conf 应 loaded")
	}

	// 被包含文件不可读（已列入 include 链但读不出内容）。
	m2 := newMemFS()
	m2.put("/etc/nginx/nginx.conf", "http {\n    include conf.d/*.conf;\n}\n")
	m2.put("/etc/nginx/conf.d/a.conf", "server {}\n")
	m2.unreadable[filepath.Clean("/etc/nginx/conf.d/a.conf")] = true
	report2 := resolveIn(m2, "/etc/nginx/nginx.conf")
	if report2.Status != CoveragePartial {
		t.Fatalf("被包含文件不可读 status = %s, want partial", report2.Status)
	}

	// 单文件超大小上限（该文件仍计入已加载——nginx 已加载它；其内部不再展开）。
	m3 := newMemFS()
	m3.put("/etc/nginx/nginx.conf", "http {\n    include big.conf;\n}\n")
	m3.put("/etc/nginx/big.conf", "server {}\n")
	m3.sizeOverride[filepath.Clean("/etc/nginx/big.conf")] = 2 << 20
	report3, err := ResolveIncludes(m3, "/etc/nginx/nginx.conf", ResolveOptions{FileSizeLimit: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	if report3.Status != CoveragePartial {
		t.Fatalf("超限 status = %s, want partial", report3.Status)
	}
	if !FileLoaded(&report3, "/etc/nginx/big.conf") {
		t.Fatalf("超限文件仍被 nginx 加载，应计入 IncludedFiles")
	}
}

// 防御上限：深度超限与文件数超限按 partial；环引用 visited 去重不死循环。
func TestResolveIncludesLimitsAndCycle(t *testing.T) {
	// 环引用：a→b→a。
	m := newMemFS()
	m.put("/etc/nginx/nginx.conf", "http {\n    include a.conf;\n}\n")
	m.put("/etc/nginx/a.conf", "include b.conf;\nserver {}\n")
	m.put("/etc/nginx/b.conf", "include a.conf;\n")
	report := resolveIn(m, "/etc/nginx/nginx.conf")
	if report.Status != CoverageOK {
		t.Fatalf("环引用（visited 去重）status = %s, want ok", report.Status)
	}
	if len(report.IncludedFiles) != 3 {
		t.Fatalf("IncludedFiles = %d, want 3", len(report.IncludedFiles))
	}

	// 文件数超限（MaxFiles=2：主配置 + 1 个被包含文件后停止）。
	m2 := newMemFS()
	m2.put("/etc/nginx/nginx.conf", "http {\n    include conf.d/*.conf;\n}\n")
	m2.put("/etc/nginx/conf.d/a.conf", "server {}\n")
	m2.put("/etc/nginx/conf.d/b.conf", "server {}\n")
	r2, err := ResolveIncludes(m2, "/etc/nginx/nginx.conf", ResolveOptions{MaxFiles: 2})
	if err != nil {
		t.Fatal(err)
	}
	if r2.Status != CoveragePartial {
		t.Fatalf("文件数超限 status = %s, want partial", r2.Status)
	}

	// 深度超限（MaxDepth=1：nginx.conf→a→b 第二层不再展开）。
	m3 := newMemFS()
	m3.put("/etc/nginx/nginx.conf", "http {\n    include a.conf;\n}\n")
	m3.put("/etc/nginx/a.conf", "include b.conf;\n")
	m3.put("/etc/nginx/b.conf", "server {}\n")
	r3, err := ResolveIncludes(m3, "/etc/nginx/nginx.conf", ResolveOptions{MaxDepth: 1})
	if err != nil {
		t.Fatal(err)
	}
	if r3.Status != CoveragePartial {
		t.Fatalf("深度超限 status = %s, want partial", r3.Status)
	}
}

// acceptsNew 探针形态：非通配符 include（精确文件）、include 位于非 http 段
// ——均不可放入新文件。
func TestDirAcceptsNewGuards(t *testing.T) {
	m := newMemFS()
	m.put("/etc/nginx/nginx.conf", `
events {}
http {
    include conf.d/exact.conf;
}
stream {
    include stream-enabled/*.conf;
}
`)
	m.put("/etc/nginx/conf.d/exact.conf", "server {}\n")
	m.put("/etc/nginx/stream-enabled/s2.conf", "server {}\n")
	report := resolveIn(m, "/etc/nginx/nginx.conf")
	if !DirLoaded(&report, "/etc/nginx/conf.d") {
		t.Fatalf("精确文件 include 的目录应 loaded")
	}
	if DirAcceptsNew(&report, "/etc/nginx/conf.d") {
		t.Fatalf("精确 include（无通配符）不可放入新文件")
	}
	if DirAcceptsNew(&report, "/etc/nginx/stream-enabled") {
		t.Fatalf("stream 段 include 不可放站点配置（server 块只在 http 段被接受）")
	}
}

// ---- 注释分组遇面板标记行断组（I-17/D-24 解析器加固）----

// 标记行与被注释 server 块相邻（操作者删掉空行）：分组断开——停用块仍可识别
// 还原；标记行自身不成块。
func TestMarkerAdjacentToDormantServerBreaksGroup(t *testing.T) {
	src := "# dougong: site type=static\n" +
		"# server {\n" +
		"#     listen 80;\n" +
		"#     server_name app.example.com;\n" +
		"# }\n"
	blocks := ExtractServers(Parse(src))
	if len(blocks) != 1 {
		t.Fatalf("blocks = %d, want 1（停用块仍可识别）", len(blocks))
	}
	if !blocks[0].Dormant {
		t.Fatalf("block 应为 dormant")
	}
	if blocks[0].ServerNames[0] != "app.example.com" || blocks[0].Listen[0] != "80" {
		t.Fatalf("dormant 块投影漂移: %+v", blocks[0])
	}
	// 无标记时不受影响（独立注释组仍并组识别——普通头部注释与被注释块相邻
	// 时并组失败为既有语义，非本轮回归面）。
	plain := "# server {\n#     listen 80;\n# }\n"
	bp := ExtractServers(Parse(plain))
	if len(bp) != 1 || !bp[0].Dormant {
		t.Fatalf("普通注释组停用块识别回归: %+v", bp)
	}
}

// 非标记面板注释（# dougong: ... 非 site）同样断组（前缀级判定）。
func TestMarkerPrefixBreaksGroup(t *testing.T) {
	src := "# dougong: managed-by panel\n# server {\n#     listen 80;\n# }\n"
	blocks := ExtractServers(Parse(src))
	if len(blocks) != 1 || !blocks[0].Dormant {
		t.Fatalf("通用前缀断组失效: %+v", blocks)
	}
}
