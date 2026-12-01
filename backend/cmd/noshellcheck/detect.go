package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// 退出码约定。
const (
	exitOK          = 0
	exitFinding     = 1
	exitConfigError = 2
)

// severity 是检查结果的级别。
type severity int

const (
	sevFail   severity = 1 // 阻断级：确认或高度疑似的 shell 命令串执行
	sevReview severity = 2 // 复核级：需要人工确认的写法，-strict 下升级为阻断
)

// rule 是一条检查项。
type rule struct {
	id     string
	title  string
	sev    severity
	advice string // 给开发者的处置建议
}

// ruleTable 是全部检查项（顺序即帮助文本里的顺序）。
var ruleTable = []rule{
	{"NOSHELL001", "shell 命令串执行", sevFail,
		"改为参数数组逐个传参；确属设计（如代执行 crontab 原文）时就地标注并写明理由"},
	{"NOSHELL002", "疑似 shell 命令串执行", sevFail,
		"确认该参数不会交给 shell 解释后就地标注并写明理由"},
	{"NOSHELL003", "非 shell 程序带 -c 类参数", sevReview,
		"确认该参数不是命令串（如 nginx -c 指的是配置文件路径）"},
	{"NOSHELL004", "exec.Command 未带 context", sevReview,
		"规则要求一律使用 exec.CommandContext"},
	{"NOSHELL005", "裸进程启动接口", sevReview,
		"确认没有经 shell 执行字符串"},
	{"NOSHELL006", "Windows 批处理由 cmd.exe 隐式执行", sevReview,
		"避免直接执行 .bat/.cmd；确需时按 shell 命令串对待"},
}

// ruleByID 按编号取检查项；未知编号按阻断级对待。
func ruleByID(id string) rule {
	for _, r := range ruleTable {
		if r.id == id {
			return r
		}
	}
	return rule{id: id, title: "未知检查项", sev: sevFail}
}

// finding 是一条检查结果。
type finding struct {
	file   string // 相对工作目录、斜杠分隔
	line   int
	col    int
	rule   string
	detail string
	source string // 命中行原文（去首尾空白），登记清单按子串匹配
	exempt string // 非空 = 已豁免及其理由
}

// ---- shell 识别表 ----

// shellFamily 把 shell 程序名映射到命令串开关族。
var shellFamily = map[string]string{
	"sh": "posix", "bash": "posix", "dash": "posix", "zsh": "posix", "ksh": "posix",
	"mksh": "posix", "ash": "posix", "yash": "posix", "fish": "posix", "csh": "posix",
	"tcsh": "posix",
	"cmd":  "cmd", "cmd.exe": "cmd",
	"powershell": "ps", "pwsh": "ps",
}

// familyFlags 是各族「下一个参数是要执行的命令串」的开关。
var familyFlags = map[string][]string{
	"posix": {"-c", "-lc"},
	"cmd":   {"/c", "/k"},
	"ps":    {"-c", "-Command", "-EncodedCommand", "-enc"},
}

// wrapperWithCommandFlag 是自身带 -c「把后面的字符串交给 shell」语义的非 shell 程序。
var wrapperWithCommandFlag = map[string]bool{"su": true, "runuser": true, "script": true}

// shellHint 是「名字看起来像 shell」的程序名表达式特征（r.shellBin、bashPath 之类）。
// 刻意不含 cmd：cmd 是 *exec.Cmd 变量的惯用名，太容易误伤。
var shellHint = regexp.MustCompile(`(?i)shell|bash|powershell|pwsh|(^|[^a-z])sh([^a-z]|$)`)

// isCommandFlag 判断 v 是否为 family 族的命令串开关；Windows 族不区分大小写。
func isCommandFlag(family, v string) bool {
	for _, f := range familyFlags[family] {
		if v == f || ((family == "cmd" || family == "ps") && strings.EqualFold(v, f)) {
			return true
		}
	}
	return false
}

// isAnyCommandFlag 判断 v 是否为任一族的命令串开关。
func isAnyCommandFlag(v string) bool {
	for family := range familyFlags {
		if isCommandFlag(family, v) {
			return true
		}
	}
	return false
}

// shellOf 返回程序名对应的 shell 族；不是 shell 时返回空串。
func shellOf(prog string) string {
	return shellFamily[strings.ToLower(filepath.Base(prog))]
}

// ---- 常量解析 ----

// packageConsts 是一个包（目录）内全部包级常量，惰性求值。
type packageConsts struct {
	exprs     map[string]ast.Expr // 名字 → 初始值表达式
	vals      map[string]string   // 已解析出的字符串值
	ambiguous map[string]bool     // 同名常量在不同文件里初始值不同（互斥构建标签等）
}

// newPackageConsts 收集各文件顶层的 const 声明（只记有初始值的项）。
func newPackageConsts(files []*ast.File) *packageConsts {
	p := &packageConsts{
		exprs:     map[string]ast.Expr{},
		vals:      map[string]string{},
		ambiguous: map[string]bool{},
	}
	for _, f := range files {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, sp := range gd.Specs {
				vs, ok := sp.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, name := range vs.Names {
					if len(vs.Values) <= i {
						continue
					}
					if prev, seen := p.exprs[name.Name]; seen && types.ExprString(prev) != types.ExprString(vs.Values[i]) {
						p.ambiguous[name.Name] = true
					}
					p.exprs[name.Name] = vs.Values[i]
				}
			}
		}
	}
	return p
}

// get 解析一个包级常量；不是字符串常量、循环引用或有歧义时返回 false。
// busy 记录正在解析中的名字，用来打断循环引用。
func (p *packageConsts) get(name string, busy map[string]bool) (string, bool) {
	if v, ok := p.vals[name]; ok {
		return v, true
	}
	expr, ok := p.exprs[name]
	if !ok || p.ambiguous[name] || busy[name] {
		return "", false
	}
	busy[name] = true
	v, ok := (&scope{pkg: p, busy: busy}).str(expr)
	delete(busy, name)
	if ok {
		p.vals[name] = v
	}
	return v, ok
}

// scope 是一处调用所在函数的词法环境：函数内 const 叠加在包级常量之上，
// 被参数或局部变量遮蔽的名字不当作常量。
type scope struct {
	pkg    *packageConsts
	local  map[string]ast.Expr
	shadow map[string]bool
	busy   map[string]bool // 正在解析中的常量名（打断循环引用）
	depth  int
}

// noScope 供函数体外或拿不到函数环境的调用使用：只认字面量及其拼接。
var noScope = &scope{}

// str 把表达式解析成字符串常量；解析不出返回 false（即「运行时值」）。
func (s *scope) str(expr ast.Expr) (string, bool) {
	s.depth++
	defer func() { s.depth-- }()
	if s.depth > 64 {
		return "", false
	}
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			v, err := strconv.Unquote(e.Value)
			return v, err == nil
		}
	case *ast.ParenExpr:
		return s.str(e.X)
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false
		}
		a, ok := s.str(e.X)
		if !ok {
			return "", false
		}
		b, ok := s.str(e.Y)
		if !ok {
			return "", false
		}
		return a + b, true
	case *ast.Ident:
		if _, shadowed := s.shadow[e.Name]; shadowed || s.busy[e.Name] {
			return "", false
		}
		if s.pkg == nil {
			return "", false
		}
		if s.busy == nil {
			s.busy = map[string]bool{}
		}
		if ex, ok := s.local[e.Name]; ok {
			s.busy[e.Name] = true
			v, ok := s.str(ex)
			delete(s.busy, e.Name)
			return v, ok
		}
		return s.pkg.get(e.Name, s.busy)
	}
	return "", false
}

// scopeOf 汇总一个函数声明内声明的全部名字。按整个函数体收集而不细分块：
// 多认一些遮蔽只会让结论更保守（把常量当成运行时值），不会放过命中。
func scopeOf(decl *ast.FuncDecl, pkg *packageConsts) *scope {
	s := &scope{pkg: pkg, local: map[string]ast.Expr{}, shadow: map[string]bool{}}
	if decl.Type != nil {
		for _, fl := range []*ast.FieldList{decl.Type.TypeParams, decl.Type.Params, decl.Type.Results} {
			if fl == nil {
				continue
			}
			for _, f := range fl.List {
				for _, n := range f.Names {
					s.shadow[n.Name] = true
				}
			}
		}
	}
	if decl.Body == nil {
		return s
	}
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GenDecl:
			for _, sp := range x.Specs {
				switch vs := sp.(type) {
				case *ast.ValueSpec:
					for i, name := range vs.Names {
						if x.Tok == token.CONST && len(vs.Values) > i {
							s.local[name.Name] = vs.Values[i]
						} else {
							s.shadow[name.Name] = true
						}
					}
				case *ast.TypeSpec:
					s.shadow[vs.Name.Name] = true
				}
			}
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE {
				for _, lhs := range x.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						s.shadow[id.Name] = true
					}
				}
			}
		case *ast.RangeStmt:
			for _, e := range []ast.Expr{x.Key, x.Value} {
				if id, ok := e.(*ast.Ident); ok {
					s.shadow[id.Name] = true
				}
			}
		}
		return true
	})
	return s
}

// identHint 取程序名表达式里最像「名字」的那部分（r.shellBin → shellBin，path() → path）。
func identHint(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.ParenExpr:
		return identHint(e.X)
	case *ast.IndexExpr:
		return identHint(e.X)
	case *ast.CallExpr:
		return identHint(e.Fun)
	case *ast.UnaryExpr:
		return identHint(e.X)
	}
	return ""
}

// progLabel 给出消息里显示的程序名：已解析用其值，否则用表达式原文。
func progLabel(resolved bool, name string, prog ast.Expr) string {
	if resolved {
		return name
	}
	return types.ExprString(prog)
}

// ---- 文件分析 ----

// analyzePackages 按目录（即按包）分组解析并分析全部文件。
func analyzePackages(files []string, res *result) error {
	byDir := map[string][]string{}
	for _, f := range files {
		dir := path.Dir(f)
		byDir[dir] = append(byDir[dir], f)
	}
	dirs := make([]string, 0, len(byDir))
	for d := range byDir {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	for _, dir := range dirs {
		list := byDir[dir]
		fset := token.NewFileSet()
		parsed := make([]*ast.File, 0, len(list))
		for _, p := range list {
			f, err := parser.ParseFile(fset, filepath.FromSlash(p), nil, parser.ParseComments)
			if err != nil {
				return fmt.Errorf("解析 %s 失败：%w", p, err)
			}
			parsed = append(parsed, f)
		}
		pkg := newPackageConsts(parsed)
		for i, p := range list {
			src, err := os.ReadFile(filepath.FromSlash(p))
			if err != nil {
				return err
			}
			findings, dirs := analyzeFile(fset, p, src, parsed[i], pkg)
			res.findings = append(res.findings, findings...)
			res.directives = append(res.directives, dirs...)
		}
	}
	return nil
}

// analyzeFile 分析单个文件，返回检查结果与其中全部豁免标注。
func analyzeFile(fset *token.FileSet, rel string, src []byte, f *ast.File, pkg *packageConsts) ([]finding, []directive) {
	lines := strings.Split(string(src), "\n")
	mk := func(r rule, pos token.Pos, detail string) finding {
		p := fset.Position(pos)
		text := ""
		if p.Line >= 1 && p.Line <= len(lines) {
			text = strings.TrimSpace(lines[p.Line-1])
		}
		return finding{file: rel, line: p.Line, col: p.Column, rule: r.id, detail: detail, source: text}
	}
	directives := collectDirectives(fset, rel, f)

	execNames := importNames(f, "os/exec")
	osNames := importNames(f, "os")
	syscallNames := importNames(f, "syscall")
	if len(execNames)+len(osNames)+len(syscallNames) == 0 {
		return nil, directives
	}

	// 调用点 → 所在函数的词法环境（函数体外的调用用 noScope）。
	scopes := map[ast.Node]*scope{}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		sc := scopeOf(fn, pkg)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if n != nil {
				scopes[n] = sc
			}
			return true
		})
	}
	scopeAt := func(n ast.Node) *scope {
		if sc := scopes[n]; sc != nil {
			return sc
		}
		return noScope
	}

	var out []finding
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			recv, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			switch {
			case execNames[recv.Name] && (sel.Sel.Name == "Command" || sel.Sel.Name == "CommandContext"):
				out = append(out, inspectCommand(x, scopeAt(x), mk)...)
			case osNames[recv.Name] && sel.Sel.Name == "StartProcess":
				out = append(out, mk(ruleByID("NOSHELL005"), x.Pos(),
					"经 os.StartProcess 启动进程，请确认没有经 shell 执行字符串"))
			case syscallNames[recv.Name] && sel.Sel.Name == "Exec":
				out = append(out, mk(ruleByID("NOSHELL005"), x.Pos(),
					"经 syscall.Exec 替换进程，请确认没有经 shell 执行字符串"))
			}
		case *ast.UnaryExpr:
			if x.Op != token.AND {
				return true
			}
			cl, ok := x.X.(*ast.CompositeLit)
			if !ok {
				return true
			}
			if sel, ok := cl.Type.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && execNames[id.Name] && sel.Sel.Name == "Cmd" {
					out = append(out, mk(ruleByID("NOSHELL005"), x.Pos(),
						"直接构造 exec.Cmd，请确认没有经 shell 执行字符串"))
				}
			}
		}
		return true
	})
	return out, directives
}

// importNames 返回文件里导入 path 所用的本地名（含别名）。
func importNames(f *ast.File, path string) map[string]bool {
	names := map[string]bool{}
	for _, is := range f.Imports {
		p, err := strconv.Unquote(is.Path.Value)
		if err != nil || p != path {
			continue
		}
		if is.Name == nil || is.Name.Name == "_" || is.Name.Name == "." {
			names[filepath.Base(p)] = true
		} else {
			names[is.Name.Name] = true
		}
	}
	return names
}

// firstFlag 返回 args 里第一个命令串开关的下标；family 为空串时匹配任一族。找不到返回 -1。
func firstFlag(args []ast.Expr, family string, sc *scope) int {
	for i, a := range args {
		v, ok := sc.str(a)
		if !ok {
			continue
		}
		if (family != "" && isCommandFlag(family, v)) || (family == "" && isAnyCommandFlag(v)) {
			return i
		}
	}
	return -1
}

// operand 描述命令串参数：用于消息的说明，以及它是否为运行时才确定的值。
func operand(sc *scope, e ast.Expr) (string, bool) {
	if v, ok := sc.str(e); ok {
		return fmt.Sprintf("常量 %q", v), false
	}
	return "运行时才确定的值", true
}

// inspectCommand 检查一处 exec.Command / exec.CommandContext 调用，规则见各步骤注释。
// CommandContext 的首参是 context，程序名从第二个参数算起。
func inspectCommand(call *ast.CallExpr, sc *scope, mk func(rule, token.Pos, string) finding) []finding {
	withCtx := call.Fun.(*ast.SelectorExpr).Sel.Name == "CommandContext"
	first := 0 // 程序名在 call.Args 里的下标
	if withCtx {
		first = 1
	}
	var out []finding
	if !withCtx {
		out = append(out, mk(ruleByID("NOSHELL004"), call.Pos(),
			"exec.Command 未带 context（规则要求一律使用 exec.CommandContext）"))
	}
	if len(call.Args) <= first {
		return out
	}
	prog, args := call.Args[first], call.Args[first+1:]
	name, resolved := sc.str(prog)
	label := progLabel(resolved, name, prog)
	family, suspect := "", ""
	hint := identHint(prog)
	if resolved {
		family = shellOf(name)
	} else if shellHint.MatchString(hint) {
		suspect = hint
	}

	// ① 程序本身是 shell（或名字像 shell）：带着命令串开关即命中。
	if family != "" || suspect != "" {
		subject := fmt.Sprintf("shell %q", name)
		if suspect != "" {
			subject = fmt.Sprintf("程序 %s（名字像 shell）", label)
		}
		if i := firstFlag(args, family, sc); i >= 0 && i+1 < len(args) {
			flag, _ := sc.str(args[i])
			text, _ := operand(sc, args[i+1])
			return append(out, mk(ruleByID("NOSHELL001"), call.Pos(),
				fmt.Sprintf("%s的 %s 参数是%s，会交给 shell 解释", subject, flag, text)))
		}
		if resolved {
			return out // 确认是 shell 但没有命令串开关（交互式或执行脚本文件），不属本规则
		}
	}

	// ② 程序不是 shell，但参数里带着 shell 与命令串开关（sudo sh -c …、env bash -lc …）。
	for j, a := range args {
		v, ok := sc.str(a)
		if !ok || shellOf(v) == "" {
			continue
		}
		if i := firstFlag(args[j+1:], shellOf(v), sc); i >= 0 && i+1 < len(args[j+1:]) {
			flag, _ := sc.str(args[j+1+i])
			text, _ := operand(sc, args[j+2+i])
			return append(out, mk(ruleByID("NOSHELL001"), call.Pos(),
				fmt.Sprintf("经 %s 间接启动 shell %q，其 %s 参数是%s", label, v, flag, text)))
		}
	}

	// ③ 程序与参数里都没有 shell：看有没有 -c 类开关带着参数。
	if i := firstFlag(args, "", sc); i >= 0 && i+1 < len(args) {
		flag, _ := sc.str(args[i])
		text, dynamic := operand(sc, args[i+1])
		switch {
		case resolved && wrapperWithCommandFlag[strings.ToLower(filepath.Base(name))]:
			out = append(out, mk(ruleByID("NOSHELL002"), call.Pos(),
				fmt.Sprintf("%s 的 %s 参数是%s，会交给 shell 执行", label, flag, text)))
		case !resolved && dynamic:
			out = append(out, mk(ruleByID("NOSHELL002"), call.Pos(),
				fmt.Sprintf("程序 %s 无法解析，其 %s 参数是%s；若它会把该参数转交 shell 执行，必须改为参数数组", label, flag, text)))
		default:
			out = append(out, mk(ruleByID("NOSHELL003"), call.Pos(),
				fmt.Sprintf("非 shell 程序 %s 的 %s 参数是%s，请确认它不是交给 shell 的命令串", label, flag, text)))
		}
	}

	// ④ Windows 批处理脚本实际由 cmd.exe 解释执行。
	if resolved {
		switch strings.ToLower(filepath.Ext(name)) {
		case ".bat", ".cmd":
			out = append(out, mk(ruleByID("NOSHELL006"), call.Pos(),
				fmt.Sprintf("%s 是 Windows 批处理，实际由 cmd.exe 解释执行", name)))
		}
	}
	return out
}
