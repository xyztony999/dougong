package nginxx

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// nginx 主配置 include 关系解析（D-22，v0.7 A1）：从主配置出发逐层展开
// include 链，产出「哪些目录/文件被 nginx 实际加载」的结论。纯文件解析、
// 不调用 nginx 二进制；文件系统经 ConfFS 注入（生产=OS，测试=内存假 FS，
// 无 nginx 实机可测）。只读——永不修改主配置（OUT-12）。
//
// 结论口径（api-site-mgmt.md D-22）：
//   ok      主配置可读且 include 链全部解析；
//   partial 部分目标不可读 / 超出深度·数量·大小上限（按已解析部分给结论）；
//   unknown 主配置不存在或不可读（不标记任何文件为未加载）。
//
// 「目录可放入新文件」= ∃ include 边满足：模式的目录部分等于该目录 ∧ 基名
// 含通配符 ∧ 基名能匹配 WRITE_DIR_PROBE_NAME ∧ include 所处上下文链末端为
// http 段（server 块只有写在 http 段内才被 nginx 接受）。上下文链随 include
// 展开继承——被 http{} include 的文件其顶层即 http 上下文（Debian 嵌套
// include 惯例：nginx.conf http{ include conf.d/*.conf; } → conf.d 文件
// 顶层 include sites-enabled/* 同属 http 段）。

// 结论状态取值（include_coverage_status 枚举，api §3.4 入池）。
const (
	CoverageOK      = "ok"
	CoveragePartial = "partial"
	CoverageUnknown = "unknown"
)

// WriteDirProbeName 「目录可放入新站点配置」判定的假想文件名（模式基名
// 匹配，不落盘；api §3.4 WRITE_DIR_PROBE_NAME）。
const WriteDirProbeName = "dougong-probe.conf"

// include 展开防御上限（api §3.4 INCLUDE_MAX_DEPTH / MAX_FILES /
// FILE_SIZE_LIMIT；超限按 partial 处理，不虚构完整结论）。
const (
	IncludeMaxDepth        = 16
	IncludeMaxFiles        = 512
	IncludeFileSizeLimit   = 1 << 20 // 1 MiB
	includeMaxEdgesSoftMax = 2048    // 边数量防御（重复 include 记账上限）
)

// ConfFS 是 include 解析的文件系统注入接口（生产 OSConfFS；测试内存实现）。
type ConfFS interface {
	// ReadFile 读取文件全文。
	ReadFile(path string) (string, error)
	// Glob 展开通配符模式（返回匹配路径；解析器内部排序去重）。
	Glob(pattern string) ([]string, error)
	// Stat 路径元信息（大小与是否目录；不存在返回非 nil 错误）。
	Stat(path string) (ConfFileInfo, error)
}

// ConfFileInfo 是 Stat 的最小元信息投影。
type ConfFileInfo struct {
	Size  int64
	IsDir bool
}

// OSConfFS 生产文件系统实现（直接走 os 包；路径语义与 ScanConfDirs 一致）。
type OSConfFS struct{}

func (OSConfFS) ReadFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (OSConfFS) Glob(pattern string) ([]string, error) { return filepath.Glob(pattern) }

func (OSConfFS) Stat(path string) (ConfFileInfo, error) {
	st, err := os.Stat(path)
	if err != nil {
		return ConfFileInfo{}, err
	}
	return ConfFileInfo{Size: st.Size(), IsDir: st.IsDir()}, nil
}

// ResolveOptions 是展开参数（零值取防御上限缺省——测试可注入小值覆盖）。
type ResolveOptions struct {
	MaxDepth      int
	MaxFiles      int
	FileSizeLimit int64
}

// DefaultResolveOptions 编译期上限（api §3.4 常量口径）。
func DefaultResolveOptions() ResolveOptions {
	return ResolveOptions{MaxDepth: IncludeMaxDepth, MaxFiles: IncludeMaxFiles, FileSizeLimit: IncludeFileSizeLimit}
}

// IncludeEdge 是一条 include 指令的解析记录（所在文件 + 上下文块名链 + 模式）。
type IncludeEdge struct {
	Pattern       string   // include 模式原值（引号解码后）
	File          string   // include 所在文件绝对路径
	Line          int      // 所在行（1 起）
	Context       []string // 上下文块名链（含继承；如 ["http"]）
	Dir           string   // 模式目录部分（Clean 归一）
	Base          string   // 模式基名
	ResolvedFiles []string // 解析到的文件（Clean 升序去重）
	Err           string   // 解析失败原因（空=成功；partial 归因）
}

// IncludeReport 是一次 include 链展开的结论。
type IncludeReport struct {
	Status        string          // ok | partial | unknown
	MainConf      string          // 主配置绝对路径（Clean）
	Reason        string          // 状态机器摘要（日志级；用户可见文案由服务层给出）
	Edges         []IncludeEdge   // include 边（按解析序）
	IncludedFiles map[string]bool // 全部被加载的文件（含主配置本体）
	HasTopServer  map[string]bool // 文件 → 顶层（含继承上下文起点）是否含 active server 块
}

// ResolveIncludes 从 mainConf 出发逐层展开 include 关系（永不硬失败——主配置
// 不可读返回 unknown 结论；err 恒 nil，为契约签名保留）。
func ResolveIncludes(fs ConfFS, mainConf string, opts ResolveOptions) (IncludeReport, error) {
	main := filepath.Clean(mainConf)
	report := IncludeReport{
		Status:        CoverageOK,
		MainConf:      main,
		IncludedFiles: map[string]bool{},
		HasTopServer:  map[string]bool{},
	}
	if opts.MaxDepth <= 0 {
		opts.MaxDepth = IncludeMaxDepth
	}
	if opts.MaxFiles <= 0 {
		opts.MaxFiles = IncludeMaxFiles
	}
	if opts.FileSizeLimit <= 0 {
		opts.FileSizeLimit = IncludeFileSizeLimit
	}
	content, err := fs.ReadFile(main)
	if err != nil {
		report.Status = CoverageUnknown
		report.Reason = "main conf unreadable: " + err.Error()
		return report, nil
	}
	report.IncludedFiles[main] = true
	w := &includeWalker{fs: fs, opts: opts, report: &report, visited: map[string]bool{main: true}}
	w.walk(main, content, 0, nil)
	if w.limitHit {
		report.Status = CoveragePartial
		if report.Reason == "" {
			report.Reason = "include expansion limit exceeded (depth/files/size)"
		}
	}
	return report, nil
}

type includeWalker struct {
	fs       ConfFS
	opts     ResolveOptions
	report   *IncludeReport
	visited  map[string]bool
	limitHit bool
}

// walk 解析单文件并展开其 include（inheritedCtx 为经 include 链继承的上下文）。
func (w *includeWalker) walk(file, content string, depth int, inheritedCtx []string) {
	tree := Parse(content)
	hasServer := false
	for _, n := range tree.Nodes {
		if n.Kind == KindBlock && strings.EqualFold(n.Name, "server") {
			hasServer = true
			break
		}
	}
	w.report.HasTopServer[file] = hasServer
	w.walkNodes(file, tree.Nodes, depth, inheritedCtx)
}

// walkNodes 递归遍历节点：维护上下文块名链并解析 include 指令。
func (w *includeWalker) walkNodes(file string, nodes []*Node, depth int, ctx []string) {
	for _, n := range nodes {
		switch n.Kind {
		case KindDirective:
			if strings.EqualFold(n.Name, "include") && len(n.Args) > 0 {
				w.resolveInclude(file, n, depth, ctx)
			}
		case KindBlock:
			child := append(append([]string(nil), ctx...), n.Name)
			w.walkNodes(file, n.Children, depth, child)
		}
	}
}

// resolveInclude 解析一条 include：模式拆分 → 通配符 Glob / 精确 Stat →
// 记边 → 未访问文件递归展开（深度/数量/大小防御）。
func (w *includeWalker) resolveInclude(file string, n *Node, depth int, ctx []string) {
	if len(w.report.Edges) >= includeMaxEdgesSoftMax {
		w.limitHit = true
		return
	}
	pattern := n.Args[0]
	if !isConfAbsPath(pattern) {
		pattern = filepath.Join(filepath.Dir(file), pattern)
	}
	edge := IncludeEdge{
		Pattern: n.Args[0],
		File:    file,
		Line:    n.Line,
		Context: append([]string(nil), ctx...),
		Dir:     filepath.Clean(filepath.Dir(pattern)),
		Base:    filepath.Base(pattern),
	}
	w.report.Edges = append(w.report.Edges, edge)
	e := &w.report.Edges[len(w.report.Edges)-1]

	var resolved []string
	if hasGlobMeta(e.Base) {
		matches, err := w.fs.Glob(pattern)
		if err != nil {
			e.Err = "glob: " + err.Error()
			w.limitHit = false // Glob 失败仅记边，不升 partial（nginx 同样容忍空匹配）
			return
		}
		resolved = matches
	} else {
		info, err := w.fs.Stat(pattern)
		switch {
		case err != nil:
			// 精确 include 目标缺失：nginx 启动会失败——如实记边，按已解析
			// 部分给结论（partial）。
			e.Err = "target missing: " + err.Error()
			w.setPartial()
			return
		case info.IsDir:
			e.Err = "target is a directory"
			w.setPartial()
			return
		default:
			resolved = []string{pattern}
		}
	}
	seen := map[string]bool{}
	for _, p := range resolved {
		p = filepath.Clean(p)
		if seen[p] {
			continue
		}
		seen[p] = true
		e.ResolvedFiles = append(e.ResolvedFiles, p)
	}
	sort.Strings(e.ResolvedFiles)
	if len(e.ResolvedFiles) == 0 {
		return // 通配符零匹配：nginx 合法情形（空展开）
	}
	for _, p := range e.ResolvedFiles {
		if w.visited[p] {
			continue // 环引用/重复 include：去重不重复展开
		}
		if len(w.report.IncludedFiles) >= w.opts.MaxFiles {
			e.Err = "file limit reached"
			w.limitHit = true
			break
		}
		info, err := w.fs.Stat(p)
		if err != nil {
			e.Err = "resolved file stat: " + err.Error()
			w.setPartial()
			continue
		}
		if info.IsDir {
			continue
		}
		w.visited[p] = true
		w.report.IncludedFiles[p] = true
		if depth+1 > w.opts.MaxDepth {
			e.Err = "depth limit reached"
			w.limitHit = true
			continue
		}
		if info.Size > w.opts.FileSizeLimit {
			e.Err = "file over size limit"
			w.setPartial()
			continue // 该文件本身已被 nginx 加载；其内部 include 不再展开
		}
		content, err := w.fs.ReadFile(p)
		if err != nil {
			e.Err = "resolved file unreadable: " + err.Error()
			w.setPartial()
			continue
		}
		// 递归展开：继承 include 处的上下文链（被 http{} include 的文件
		// 其顶层即 http 上下文）。
		w.walk(p, content, depth+1, ctx)
	}
}

// setPartial 结论降为 partial（unknown 优先级更高——已置 unknown 不回退；
// 现实现中 partial 只在主配置可读后出现，二者不冲突）。
func (w *includeWalker) setPartial() {
	if w.report.Status != CoverageUnknown {
		w.report.Status = CoveragePartial
	}
}

// hasGlobMeta 模式基名是否含通配符元字符（filepath.Match 语义：* ? [）。
func hasGlobMeta(base string) bool {
	return strings.ContainsAny(base, "*?[")
}

// isConfAbsPath nginx 配置路径绝对性判定（POSIX 语义：以 / 开头——nginx
// 运行于 Linux，include 模式为 POSIX 路径；开发机 Windows 上的 filepath.IsAbs
// 会把 /etc/... 误判为相对路径）。
func isConfAbsPath(p string) bool {
	return strings.HasPrefix(p, "/")
}

// DirLoaded 报告惯例目录是否被至少一条 include 边加载（D-22）。
func DirLoaded(report *IncludeReport, dir string) bool {
	dir = filepath.Clean(dir)
	for i := range report.Edges {
		if report.Edges[i].Dir == dir {
			return true
		}
	}
	return false
}

// DirAcceptsNew 报告目录是否允许放入新的站点配置文件：∃ 边满足「目录部分
// 等于该目录 ∧ 基名含通配符 ∧ 基名能匹配 WRITE_DIR_PROBE_NAME ∧ 上下文链
// 末端为 http 段」（D-22；server 块只有写在 http 段内才被 nginx 接受）。
func DirAcceptsNew(report *IncludeReport, dir string) bool {
	dir = filepath.Clean(dir)
	for i := range report.Edges {
		e := &report.Edges[i]
		if e.Dir != dir || !hasGlobMeta(e.Base) {
			continue
		}
		if ok, err := filepath.Match(e.Base, WriteDirProbeName); err != nil || !ok {
			continue
		}
		if len(e.Context) > 0 && strings.EqualFold(e.Context[len(e.Context)-1], "http") {
			return true
		}
	}
	return false
}

// DirAcceptsFile 报告目录是否允许放入指定文件名（v3.6 D-36：∃ 边满足
// 「目录部分等于该目录 ∧ 基名含通配符 ∧ 基名能匹配 baseName ∧ 上下文链
// 末端为 http 段」）。
func DirAcceptsFile(report *IncludeReport, dir, baseName string) bool {
	dir = filepath.Clean(dir)
	for i := range report.Edges {
		e := &report.Edges[i]
		if e.Dir != dir || !hasGlobMeta(e.Base) {
			continue
		}
		if ok, err := filepath.Match(e.Base, baseName); err != nil || !ok {
			continue
		}
		if len(e.Context) > 0 && strings.EqualFold(e.Context[len(e.Context)-1], "http") {
			return true
		}
	}
	return false
}

// FileLoaded 报告站点配置文件是否在主配置 include 链内（D-22）。
func FileLoaded(report *IncludeReport, file string) bool {
	return report.IncludedFiles[filepath.Clean(file)]
}

// OtherLoadedDirs 结论中「nginx 另行加载的站点目录」：IncludedFiles 中不在
// conventionDirs 内、扩展名 .conf 且含顶层 server 块的文件所在目录（D-22；
// 升序去重）。
func OtherLoadedDirs(report *IncludeReport, conventionDirs []string) []string {
	conv := map[string]bool{}
	for _, d := range conventionDirs {
		conv[filepath.Clean(d)] = true
	}
	seen := map[string]bool{}
	var out []string
	for f, has := range report.HasTopServer {
		if !has || !strings.HasSuffix(f, ".conf") {
			continue
		}
		dir := filepath.Dir(f)
		if conv[dir] || seen[dir] {
			continue
		}
		if !report.IncludedFiles[f] {
			continue
		}
		seen[dir] = true
		out = append(out, dir)
	}
	sort.Strings(out)
	return out
}
