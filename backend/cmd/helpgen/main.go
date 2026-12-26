// Command helpgen 是帮助与文档（help）模块的错误码目录导出/校验工具
// （api-help.md v1.0 §3.6.1 / §4.2）。
//
// 它只读扫描 backend 下非测试 Go 源码中的业务错误码定义（package errcode 内
// 未限定的 New("CODE", "中文", "English") 与包外 errcode.New(...)，排除
// TEST_ 前缀），合并 docs/help/error-codes/meta.json 的双语释义，并与各
// api-*.md 的 ### 3.4 章节和 exemptions.json 交叉核对，产出确定性错误码目录
// docs/help/generated/error-codes.json（提交入库的校验产物）。
//
// 用法（从仓库根执行）：
//
//	go run ./backend/cmd/helpgen export [-out 文件] [-meta 文件] [-exempt 文件] [-api-dir 目录] [-backend-dir 目录]
//	go run ./backend/cmd/helpgen check  [-in 文件] [-meta 文件] [-exempt 文件] [-api-dir 目录] [-backend-dir 目录]
//
// 退出码：0 = 成功；1 = 校验或生成失败（stderr 逐条输出
// 「<文件>:<行>: <规则>: <说明>」）；2 = 用法或参数错误。
//
// 工具只读本地文件（除 export 原子写出 -out 目标文件外），零网络；不写
// errcode 注册表、不注册任何 HELP_ 编码（HELP_ 前缀保留未分配）。
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
)

// 退出码约定（沿 api-panel-core D-P17 CLI 退出码 / help 工具常量）。
const (
	exitOK    = 0
	exitFail  = 1 // 校验或生成失败
	exitUsage = 2 // 用法或参数错误
)

// 默认路径（相对仓库根；所有命令均从仓库根执行）。
const (
	defaultOutPath    = "docs/help/generated/error-codes.json"
	defaultInPath     = defaultOutPath
	defaultMetaPath   = "docs/help/error-codes/meta.json"
	defaultExemptPath = "docs/help/error-codes/exemptions.json"
	defaultAPIDir     = "profiles/dougong-panel/workspace/02-detailed/api"
	defaultBackendDir = "backend"
)

// options 是单次 export / check 的输入输出路径集合。
type options struct {
	outPath    string
	inPath     string
	metaPath   string
	exemptPath string
	apiDir     string
	backendDir string
}

type pathCheck struct {
	name  string
	value string
}

func checkPaths(checks []pathCheck) error {
	for _, c := range checks {
		if strings.TrimSpace(c.value) == "" {
			return fmt.Errorf("参数 %s 不能为空", c.name)
		}
	}
	return nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run 分发子命令；返回进程退出码。
func run(argv []string, stdout, stderr io.Writer) int {
	return runWithRegistry(argv, stdout, stderr, defaultRegistry)
}

// runWithRegistry 与 run 相同，但允许测试注入运行时注册表投影（nil 表示跳过
// 运行时注册表交叉核对；CLI 始终使用 errcode.All()）。
func runWithRegistry(argv []string, stdout, stderr io.Writer, registry func() []registryEntry) int {
	if len(argv) == 0 {
		usage(stderr)
		return exitUsage
	}
	switch argv[0] {
	case "help", "-h", "-help", "--help":
		usage(stdout)
		return exitOK
	case "export":
		opts, err := parseExportFlags(argv[1:], stderr)
		if err != nil {
			return exitUsage
		}
		return runExport(opts, stdout, stderr, registry)
	case "check":
		opts, err := parseCheckFlags(argv[1:], stderr)
		if err != nil {
			return exitUsage
		}
		return runCheck(opts, stdout, stderr, registry)
	default:
		fmt.Fprintf(stderr, "helpgen: 未知子命令 %q（可选 export / check）\n", argv[0])
		usage(stderr)
		return exitUsage
	}
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "helpgen —— help 模块错误码目录导出/校验工具（api-help.md v1.0 §3.6.1）")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "用法（从仓库根执行）：")
	fmt.Fprintln(w, "  helpgen export [-out 文件] [-meta 文件] [-exempt 文件] [-api-dir 目录] [-backend-dir 目录]")
	fmt.Fprintln(w, "  helpgen check  [-in 文件] [-meta 文件] [-exempt 文件] [-api-dir 目录] [-backend-dir 目录]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "退出码：0 = 成功；1 = 校验或生成失败；2 = 用法或参数错误")
}

func parseExportFlags(args []string, stderr io.Writer) (options, error) {
	opts := options{
		outPath:    defaultOutPath,
		metaPath:   defaultMetaPath,
		exemptPath: defaultExemptPath,
		apiDir:     defaultAPIDir,
		backendDir: defaultBackendDir,
	}
	fs := flag.NewFlagSet("helpgen export", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "用法：helpgen export [-out 文件] [-meta 文件] [-exempt 文件] [-api-dir 目录] [-backend-dir 目录]")
	}
	fs.StringVar(&opts.outPath, "out", opts.outPath, "产出的错误码目录文件（默认 docs/help/generated/error-codes.json）")
	fs.StringVar(&opts.metaPath, "meta", opts.metaPath, "错误码释义元数据文件（默认 docs/help/error-codes/meta.json）")
	fs.StringVar(&opts.exemptPath, "exempt", opts.exemptPath, "api 文档覆盖豁免清单（默认 docs/help/error-codes/exemptions.json）")
	fs.StringVar(&opts.apiDir, "api-dir", opts.apiDir, "api-*.md 契约文档目录（默认 profiles/dougong-panel/workspace/02-detailed/api）")
	fs.StringVar(&opts.backendDir, "backend-dir", opts.backendDir, "后端 Go 源码根目录（默认 backend）")
	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	if fs.NArg() > 0 {
		err := fmt.Errorf("多余的参数: %s", strings.Join(fs.Args(), " "))
		fmt.Fprintf(stderr, "helpgen: %v\n", err)
		return opts, err
	}
	if err := checkPaths([]pathCheck{
		{"-out", opts.outPath}, {"-meta", opts.metaPath}, {"-exempt", opts.exemptPath},
		{"-api-dir", opts.apiDir}, {"-backend-dir", opts.backendDir},
	}); err != nil {
		fmt.Fprintf(stderr, "helpgen: %v\n", err)
		return opts, err
	}
	return opts, nil
}

func parseCheckFlags(args []string, stderr io.Writer) (options, error) {
	opts := options{
		inPath:     defaultInPath,
		metaPath:   defaultMetaPath,
		exemptPath: defaultExemptPath,
		apiDir:     defaultAPIDir,
		backendDir: defaultBackendDir,
	}
	fs := flag.NewFlagSet("helpgen check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "用法：helpgen check [-in 文件] [-meta 文件] [-exempt 文件] [-api-dir 目录] [-backend-dir 目录]")
	}
	fs.StringVar(&opts.inPath, "in", opts.inPath, "已提交的错误码目录文件（默认 docs/help/generated/error-codes.json）")
	fs.StringVar(&opts.metaPath, "meta", opts.metaPath, "错误码释义元数据文件（默认 docs/help/error-codes/meta.json）")
	fs.StringVar(&opts.exemptPath, "exempt", opts.exemptPath, "api 文档覆盖豁免清单（默认 docs/help/error-codes/exemptions.json）")
	fs.StringVar(&opts.apiDir, "api-dir", opts.apiDir, "api-*.md 契约文档目录（默认 profiles/dougong-panel/workspace/02-detailed/api）")
	fs.StringVar(&opts.backendDir, "backend-dir", opts.backendDir, "后端 Go 源码根目录（默认 backend）")
	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	if fs.NArg() > 0 {
		err := fmt.Errorf("多余的参数: %s", strings.Join(fs.Args(), " "))
		fmt.Fprintf(stderr, "helpgen: %v\n", err)
		return opts, err
	}
	if err := checkPaths([]pathCheck{
		{"-in", opts.inPath}, {"-meta", opts.metaPath}, {"-exempt", opts.exemptPath},
		{"-api-dir", opts.apiDir}, {"-backend-dir", opts.backendDir},
	}); err != nil {
		fmt.Fprintf(stderr, "helpgen: %v\n", err)
		return opts, err
	}
	return opts, nil
}

// defaultRegistry 把 errcode.All() 投影为目录核对用的 sentinel 列表。
func defaultRegistry() []registryEntry {
	all := errcode.All()
	out := make([]registryEntry, 0, len(all))
	for _, e := range all {
		out = append(out, registryEntry{Symbol: e.Symbol(), MessageZh: e.Message(), MessageEn: e.MessageEn()})
	}
	return out
}

func runExport(opts options, stdout, stderr io.Writer, registry func() []registryEntry) int {
	cat, diags := buildCatalog(opts, registry)
	if len(diags) > 0 {
		writeDiagnostics(stderr, diags)
		return exitFail
	}
	data, err := marshalCatalog(cat)
	if err != nil {
		writeDiagnostics(stderr, []diagnostic{{file: opts.outPath, line: 1, rule: "catalog-encode",
			msg: fmt.Sprintf("错误码目录序列化失败: %v", err)}})
		return exitFail
	}
	if err := writeFileAtomic(opts.outPath, data); err != nil {
		writeDiagnostics(stderr, []diagnostic{{file: opts.outPath, line: 1, rule: "catalog-write",
			msg: fmt.Sprintf("错误码目录写出失败: %v", err)}})
		return exitFail
	}
	fmt.Fprintf(stdout, "helpgen: ok (%d error codes, %d families); wrote %s\n", cat.Total, len(cat.Families), opts.outPath)
	return exitOK
}

func runCheck(opts options, stdout, stderr io.Writer, registry func() []registryEntry) int {
	cat, diags := buildCatalog(opts, registry)
	if len(diags) > 0 {
		writeDiagnostics(stderr, diags)
		return exitFail
	}
	committed, loadDiags := loadCatalog(opts.inPath)
	if len(loadDiags) > 0 {
		writeDiagnostics(stderr, loadDiags)
		return exitFail
	}
	if cmpDiags := compareCatalog(cat, committed, opts.inPath); len(cmpDiags) > 0 {
		writeDiagnostics(stderr, cmpDiags)
		return exitFail
	}
	fmt.Fprintf(stdout, "helpgen: ok (%d error codes, %d families)\n", cat.Total, len(cat.Families))
	return exitOK
}
