// Command vulnpolicy 给 govulncheck 的结果套上「高危阻断、中低危只报告」的口径。
//
// 背景：govulncheck 只回答「代码是否调用了有漏洞的函数」，发现即算有问题，不分
// 严重度；Go 漏洞库的条目本身也不带严重度字段。要做到高危才阻断，需要两步：
//
//	enrich  联网查 GitHub Advisory Database，把每个代码可达漏洞的 GHSA / CVE
//	        别名换成严重度，写进一份 TSV；个别查不到不算失败，按未分级处理
//	check   读 govulncheck -json 的输出流（以及 enrich 得到的 TSV），套口径出结论
//
// 用法：
//
//	vulnpolicy enrich -in govulncheck.json -out advisories.tsv
//	vulnpolicy check -in govulncheck.json -advisories advisories.tsv [-github] [-unknown=block|report]
//
// check 的口径：
//
//   - 代码可达（符号级）且严重度为严重 / 高危 → 阻断，退出码 1
//   - 代码可达且为中危 / 低危 → 只报告
//   - 未分级 → 缺省按高危阻断；-unknown=report 改为只报告
//   - 只是导入了所在包、或仅依赖所在模块而代码未调用 → 只报告
//
// 未分级缺省按高危处理是有意为之：查不到严重度时，不能比 govulncheck 本身更宽松。
// 退出码 2 表示输入或参数有问题（例如 govulncheck 自己没跑完）。
//
// enrich 需要 github.com 可达；带 GITHUB_TOKEN 时请求头附上它，避免匿名限流。
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

// 退出码约定。
const (
	exitOK         = 0
	exitBlocked    = 1 // 有代码可达的高危 / 严重 / 未分级漏洞
	exitInputError = 2 // 参数或输入有问题
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run 分发子命令；返回进程退出码。
func run(argv []string, stdout, stderr io.Writer) int {
	if len(argv) == 0 {
		usage(stderr)
		return exitInputError
	}
	switch argv[0] {
	case "check":
		return runCheck(argv[1:], stdout, stderr)
	case "enrich":
		return runEnrich(argv[1:], stdout, stderr)
	case "-h", "-help", "--help", "help":
		usage(stdout)
		return exitOK
	default:
		fmt.Fprintf(stderr, "vulnpolicy: 未知子命令 %q\n\n", argv[0])
		usage(stderr)
		return exitInputError
	}
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "vulnpolicy —— 给 govulncheck 的结果套「高危阻断、中低危只报告」的口径")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "用法：")
	fmt.Fprintln(w, "  vulnpolicy enrich -in govulncheck.json -out advisories.tsv")
	fmt.Fprintln(w, "      联网查 GitHub Advisory Database，把代码可达漏洞的 GHSA / CVE 别名换成严重度")
	fmt.Fprintln(w, "  vulnpolicy check -in govulncheck.json [-advisories advisories.tsv] [-github] [-unknown=block|report]")
	fmt.Fprintln(w, "      代码可达且高危 / 严重 → 阻断（退出码 1）；中低危、以及未调用的 → 只报告")
	fmt.Fprintln(w, "      未分级缺省按高危阻断（-unknown=report 改为只报告）")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "退出码：0 通过 / 1 有阻断项 / 2 输入或参数有问题")
}

// checkOptions 是 check 子命令的参数。
type checkOptions struct {
	in           string // govulncheck -json 输出文件（空 = stdin）
	advisories   string // enrich 输出的 TSV（可省）
	github       bool   // 输出 GitHub Actions 注记
	unknownBlock bool   // 未分级是否阻断
}

// runCheck 实现 check 子命令。
func runCheck(argv []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var opt checkOptions
	fs.StringVar(&opt.in, "in", "", "govulncheck -json 的输出文件（缺省读 stdin）")
	fs.StringVar(&opt.advisories, "advisories", "", "enrich 生成的严重度 TSV")
	fs.BoolVar(&opt.github, "github", false, "额外输出 GitHub Actions 注记")
	unknown := fs.String("unknown", "block", "未分级漏洞的处理：block（缺省，按高危阻断）或 report（只报告）")
	if err := fs.Parse(argv); err != nil {
		return exitInputError
	}
	switch *unknown {
	case "block":
		opt.unknownBlock = true
	case "report":
		opt.unknownBlock = false
	default:
		fmt.Fprintf(stderr, "vulnpolicy: -unknown 只能是 block 或 report，得到 %q\n", *unknown)
		return exitInputError
	}

	in, closeIn, err := openInput(opt.in)
	if err != nil {
		fmt.Fprintf(stderr, "vulnpolicy: %v\n", err)
		return exitInputError
	}
	defer closeIn()
	res, err := parseStream(in)
	if err != nil {
		fmt.Fprintf(stderr, "vulnpolicy: %v\n", err)
		return exitInputError
	}
	if opt.advisories != "" {
		rows, err := readAdvisories(opt.advisories)
		if err != nil {
			fmt.Fprintf(stderr, "vulnpolicy: %v\n", err)
			return exitInputError
		}
		res.applyAdvisories(rows)
	}
	verdict := res.judge(opt.unknownBlock)
	verdict.write(stdout, opt.github)
	if verdict.blocking() > 0 {
		return exitBlocked
	}
	return exitOK
}

// openInput 打开输入文件；路径为空时读 stdin。
func openInput(path string) (io.Reader, func(), error) {
	if path == "" {
		return os.Stdin, func() {}, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	return f, func() { f.Close() }, nil
}
