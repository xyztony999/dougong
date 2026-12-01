// Command noshellcheck 是「禁止用 shell 字符串拼接的方式执行外部命令」这条规则
// （业务规则 R-08，见 profiles/dougong-panel/knowledge/business-concepts/index.md
// 的业务规则表；也就是发版前 Gate 2 扫描里的 G-01）的自动化检查，取代只能逐行
// grep 再人工核对的做法。
//
// 检查对象是 Go 源码里的进程启动点：os/exec 的 Command / CommandContext、
// os.StartProcess、syscall.Exec、exec.Cmd 字面量。规则只关心一件事——有没有把
// 一段运行时才确定的字符串交给 shell 去解释。参数数组形式的调用
// （exec.CommandContext(ctx, name, args...)）本身就是合规形态，不需要任何标注。
//
// 用法：
//
//	noshellcheck [-strict] [-include-tests] [-allowlist 清单文件] [-github] [-v] [目录 ...]
//
// 缺省扫描当前目录；跳过 _test.go（-include-tests 可纳入）、testdata、vendor、
// node_modules 与隐藏目录。退出码：0 = 没有阻断级命中；1 = 有阻断级命中；
// 2 = 用法或配置错误（含失效的豁免标注与清单条目）。
//
// 豁免有两种，都必须写明理由，否则检查直接报错：
//
//   - 就地标注：在命中的那一行（exec.CommandContext 所在行）或其上一行写
//     //noshellcheck:allow <理由>
//   - 登记清单：-allowlist 指向的文件，每行
//     「<文件路径> | <命中行内的特征子串> | <理由>」，用于暂不方便改动的存量代码。
//
// 没有命中任何检查结果的标注或清单条目视为失效，检查以退出码 2 结束，避免豁免
// 悄悄过保质期。
//
// 局限：只做函数内与包内的常量解析。参数经切片、函数返回值等间接拼装时看不到
// 内容（例如 exec.CommandContext(ctx, name, args...)），这类调用不会被误报，
// 其内容也不在检查范围内。
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const directivePrefix = "//noshellcheck:allow"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run 解析参数、执行检查：命中与汇总写 stdout，配置类错误写 stderr；返回进程退出码。
func run(argv []string, stdout, stderr io.Writer) int {
	cfg, err := parseFlags(argv, stderr)
	if err != nil {
		return exitConfigError
	}
	res := check(cfg)
	res.write(stdout)
	for _, e := range res.errors {
		fmt.Fprintf(stderr, "noshellcheck: %s\n", e)
	}
	return res.exitCode(cfg.strict)
}

func parseFlags(argv []string, stderr io.Writer) (config, error) {
	fs := flag.NewFlagSet("noshellcheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "noshellcheck —— 禁止 shell 字符串拼接执行外部命令（R-08 / G-01）的自动检查")
		fmt.Fprintln(stderr, "")
		fmt.Fprintln(stderr, "用法：noshellcheck [选项] [目录 ...]（缺省扫描当前目录）")
		fmt.Fprintln(stderr, "")
		fmt.Fprintln(stderr, "选项：")
		fs.PrintDefaults()
		fmt.Fprintln(stderr, "")
		fmt.Fprintln(stderr, "检查项：")
		for _, r := range ruleTable {
			level := "复核级"
			if r.sev == sevFail {
				level = "阻断级"
			}
			fmt.Fprintf(stderr, "  %s（%s）%s：%s\n", r.id, level, r.title, r.advice)
		}
		fmt.Fprintln(stderr, "")
		fmt.Fprintln(stderr, "豁免：命中行或其上一行写 //noshellcheck:allow <理由>；存量代码可登记到 -allowlist 清单。")
	}
	var cfg config
	fs.BoolVar(&cfg.strict, "strict", false, "复核级命中也视为阻断")
	fs.BoolVar(&cfg.includeTests, "include-tests", false, "同时扫描 _test.go")
	fs.StringVar(&cfg.allowlistPath, "allowlist", "", "豁免登记清单文件（每行「<文件路径> | <命中行内特征子串> | <理由>」）")
	fs.BoolVar(&cfg.github, "github", false, "额外输出 GitHub Actions 注记（::error / ::warning / ::notice）")
	fs.BoolVar(&cfg.verbose, "v", false, "列出扫描过的文件")
	if err := fs.Parse(argv); err != nil {
		return cfg, err
	}
	cfg.roots = fs.Args()
	if len(cfg.roots) == 0 {
		cfg.roots = []string{"."}
	}
	return cfg, nil
}

// config 是一次检查的全部输入。
type config struct {
	roots         []string // 扫描根（目录或 .go 文件）
	strict        bool     // 复核级命中升级为阻断
	includeTests  bool     // 纳入 _test.go
	allowlistPath string   // 豁免登记清单（空 = 不使用）
	github        bool     // 输出 GitHub Actions 注记
	verbose       bool     // 列出扫描过的文件
}

// check 执行扫描：收集文件 → 按目录（即按包）解析 → 应用豁免 → 汇总。
func check(cfg config) result {
	res := result{github: cfg.github}
	if cfg.allowlistPath != "" {
		entries, err := loadAllowlist(cfg.allowlistPath)
		if err != nil {
			res.errors = append(res.errors, err.Error())
			return res
		}
		res.allowlist = entries
	}
	files, err := walkRoots(cfg.roots, cfg.includeTests)
	if err != nil {
		res.errors = append(res.errors, err.Error())
		return res
	}
	res.files = files
	if cfg.verbose {
		res.scanned = files
	}
	if err := analyzePackages(files, &res); err != nil {
		res.errors = append(res.errors, err.Error())
		return res
	}
	applyDirectives(&res)
	applyAllowlist(&res)
	for i := range res.directives {
		d := &res.directives[i]
		if d.reason == "" {
			res.errors = append(res.errors, fmt.Sprintf("%s:%d: %s 标注缺少理由（写成「%s <理由>」）", d.file, d.line, directivePrefix, directivePrefix))
		} else if !d.used {
			res.errors = append(res.errors, fmt.Sprintf("%s:%d: %s 标注已失效（该行与下一行都没有命中），请删除", d.file, d.line, directivePrefix))
		}
	}
	for _, e := range res.allowlist {
		if !e.used {
			res.errors = append(res.errors, fmt.Sprintf("清单条目已失效（没有命中任何检查结果），请删除或更新：%s", e.path+" | "+e.snippet))
		}
	}
	sort.SliceStable(res.findings, func(i, j int) bool {
		a, b := &res.findings[i], &res.findings[j]
		if a.file != b.file {
			return a.file < b.file
		}
		if a.line != b.line {
			return a.line < b.line
		}
		return a.rule < b.rule
	})
	return res
}

// result 是一次检查的全部产出。
type result struct {
	files      []string     // 扫描过的文件（斜杠分隔的相对路径）
	scanned    []string     // -v 时逐个列出，内容同 files
	findings   []finding    // 全部检查结果（含已豁免）
	directives []directive  // 全部就地标注（含失效的）
	allowlist  []allowEntry // 登记清单（未指定时为空）
	errors     []string     // 配置类错误（退出码 2）
	github     bool         // 输出 GitHub Actions 注记
}

func (r *result) exitCode(strict bool) int {
	if len(r.errors) > 0 {
		return exitConfigError
	}
	for i := range r.findings {
		f := &r.findings[i]
		if f.exempt != "" {
			continue
		}
		if ruleByID(f.rule).sev == sevFail || strict {
			return exitFinding
		}
	}
	return exitOK
}

func (r *result) counts(strict bool) (fail, review, exempt int) {
	for i := range r.findings {
		f := &r.findings[i]
		switch {
		case f.exempt != "":
			exempt++
		case ruleByID(f.rule).sev == sevFail || strict:
			fail++
		default:
			review++
		}
	}
	return fail, review, exempt
}

// write 输出检查结果：逐条命中（必要时附 GitHub Actions 注记）+ 汇总行。
func (r *result) write(w io.Writer) {
	for i := range r.findings {
		f := &r.findings[i]
		level, msg := "REVIEW", f.detail
		if ruleByID(f.rule).sev == sevFail {
			level = "FAIL"
		}
		if f.exempt != "" {
			level = "EXEMPT"
			msg += "（已豁免：" + f.exempt + "）"
		}
		fmt.Fprintf(w, "%s:%d:%d: %s [%s] %s\n", f.file, f.line, f.col, level, f.rule, msg)
		if r.github {
			kind := "warning"
			switch level {
			case "FAIL":
				kind = "error"
			case "EXEMPT":
				kind = "notice"
			}
			fmt.Fprintf(w, "::%s file=%s,line=%d,col=%d,title=noshellcheck %s::%s\n",
				kind, f.file, f.line, f.col, f.rule, msg)
		}
	}
	for _, s := range r.scanned {
		fmt.Fprintf(w, "scanned %s\n", s)
	}
	fail, review, exempt := r.counts(false)
	fmt.Fprintf(w, "noshellcheck: 扫描 %d 个文件；阻断 %d、复核 %d、已豁免 %d\n", len(r.files), fail, review, exempt)
}

// walkRoots 列出各根目录下待扫描的 Go 文件，返回斜杠分隔的相对路径（按路径排序）。
func walkRoots(roots []string, includeTests bool) ([]string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, root := range roots {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			if strings.HasSuffix(root, ".go") {
				out = append(out, relSlash(cwd, root))
			}
			continue
		}
		err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				// 根目录本身即使是 testdata 也照扫（测试夹具直接以它为根）。
				if path != root && skipDir(d.Name()) {
					return filepath.SkipDir
				}
				return nil
			}
			name := d.Name()
			if !strings.HasSuffix(name, ".go") {
				return nil
			}
			if strings.HasSuffix(name, "_test.go") && !includeTests {
				return nil
			}
			out = append(out, relSlash(cwd, path))
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(out)
	return out, nil
}

// skipDir 判断目录是否不参与扫描。
func skipDir(name string) bool {
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
		return true
	}
	switch name {
	case "testdata", "vendor", "node_modules":
		return true
	}
	return false
}

// relSlash 把路径转成相对工作目录、斜杠分隔的形式；无法相对化时原样返回。
func relSlash(cwd, path string) string {
	if rel, err := filepath.Rel(cwd, path); err == nil {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(path)
}
