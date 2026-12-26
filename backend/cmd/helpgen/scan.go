package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// diagnostic 是一条校验/生成诊断；输出格式为
// 「<文件>:<行>: <规则>: <说明>」。
type diagnostic struct {
	file string
	line int
	rule string
	msg  string
}

func writeDiagnostics(w io.Writer, diags []diagnostic) {
	for _, d := range diags {
		line := d.line
		if line < 1 {
			line = 1
		}
		fmt.Fprintf(w, "%s:%d: %s: %s\n", d.file, line, d.rule, d.msg)
	}
}

// defRecord 是 AST 扫描到的一条业务错误码字面量定义。
type defRecord struct {
	Code   string
	Family string
	Module string
	Zh     string
	En     string
	File   string
	Line   int
}

// registryEntry 是运行时 errcode.All() 注册表一条 sentinel 的投影。
type registryEntry struct {
	Symbol    string
	MessageZh string
	MessageEn string
}

// 错误码码族固定排序（HELP_ERROR_FAMILY_ORDER，api-help.md v1.0 §3.4）。
// 只读常量表，运行期不修改。
var familyOrder = []string{
	"AUTH", "APP", "CB", "CERT", "DBM", "DBT", "DK", "ENV", "FILE", "FW",
	"K8S", "MON", "PANEL", "QD", "SITE", "SVC", "TERM", "MIG", "SEC", "COMMON",
}

// 通用码固定排序（HELP_ERROR_COMMON_ORDER）。
var commonOrder = []string{"RATE_LIMITED", "NOT_FOUND", "INTERNAL"}

var numberedCodeRe = regexp.MustCompile(`^[A-Z][A-Z0-9]*_[0-9]{3}$`)

// familyRank 返回码族在固定排序表内的下标。
func familyRank(family string) (int, bool) {
	for i, f := range familyOrder {
		if f == family {
			return i, true
		}
	}
	return 0, false
}

// moduleForFamily 是码族 → 模块 key 的编译期映射（api-help.md §3.6.1）。
func moduleForFamily(family string) (string, bool) {
	switch family {
	case "AUTH":
		return "account-auth", true
	case "APP", "QD":
		return "app-mgmt", true
	case "CB":
		return "cron-backup", true
	case "CERT", "SITE":
		return "site-mgmt", true
	case "DBM":
		return "database-mgmt", true
	case "DBT":
		return "db-tools", true
	case "DK":
		return "docker-mgmt", true
	case "ENV":
		return "env-mgmt", true
	case "FILE":
		return "file-manager", true
	case "FW":
		return "firewall", true
	case "K8S":
		return "k8s-mgmt", true
	case "MON":
		return "monitoring", true
	case "PANEL":
		return "panel-core", true
	case "SVC":
		return "service-mgmt", true
	case "TERM":
		return "terminal", true
	case "MIG":
		return "migration", true
	case "SEC":
		return "server-security", true
	}
	return "", false
}

// commonModule 是通用码（family=COMMON）的模块映射。
func commonModule(code string) (string, bool) {
	switch code {
	case "RATE_LIMITED":
		return "panel-core", true
	case "NOT_FOUND", "INTERNAL":
		return "common", true
	}
	return "", false
}

// codeFamilyAndModule 派生 code 的码族与所属模块；格式非法 / 未知码族时返回错误。
func codeFamilyAndModule(code string) (family, module string, err error) {
	if numberedCodeRe.MatchString(code) {
		family = strings.SplitN(code, "_", 2)[0]
		if _, ok := familyRank(family); !ok {
			return "", "", fmt.Errorf("使用未知码族 %q", family)
		}
		mod, ok := moduleForFamily(family)
		if !ok {
			return "", "", fmt.Errorf("码族 %q 未配置模块映射", family)
		}
		return family, mod, nil
	}
	if mod, ok := commonModule(code); ok {
		return "COMMON", mod, nil
	}
	return "", "", fmt.Errorf("格式非法（应为 <FAMILY>_<3位数字> 或 RATE_LIMITED / NOT_FOUND / INTERNAL）")
}

// containsHan 判断字符串是否含汉字（messageEn 不允许混入中文）。
func containsHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// scanDefinitions 递归扫描 backendDir 下非 *_test.go 的 .go 文件，用 go/parser
// 抽取 errcode 的字面量定义（package errcode 内未限定 New 与包外 errcode.New）。
func scanDefinitions(backendDir string) (map[string]defRecord, []diagnostic) {
	defs := make(map[string]defRecord)
	var diags []diagnostic
	info, err := os.Stat(backendDir)
	if err != nil {
		return defs, []diagnostic{{file: backendDir, line: 1, rule: "scan-read",
			msg: fmt.Sprintf("无法访问后端源码目录: %v", err)}}
	}
	if !info.IsDir() {
		return defs, []diagnostic{{file: backendDir, line: 1, rule: "scan-read", msg: "后端源码路径不是目录"}}
	}
	fset := token.NewFileSet()
	walkErr := filepath.WalkDir(backendDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			diags = append(diags, diagnostic{file: path, line: 1, rule: "scan-read",
				msg: fmt.Sprintf("遍历后端源码目录失败: %v", walkErr)})
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			line := 1
			var list scanner.ErrorList
			if errors.As(parseErr, &list) && len(list) > 0 {
				line = list[0].Pos.Line
			}
			diags = append(diags, diagnostic{file: path, line: line, rule: "scan-parse",
				msg: fmt.Sprintf("Go 源码解析失败: %v", parseErr)})
			return nil
		}
		if file.Name == nil {
			return nil
		}
		pkgName := file.Name.Name
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if !isErrcodeNewCall(call, pkgName) {
				return true
			}
			pos := fset.Position(call.Pos())
			rec, recDiags := parseDefCall(call, path, pos.Line)
			diags = append(diags, recDiags...)
			if rec == nil {
				return true
			}
			if existing, dup := defs[rec.Code]; dup {
				if existing.Zh != rec.Zh || existing.En != rec.En {
					diags = append(diags, diagnostic{file: path, line: pos.Line, rule: "duplicate-conflict",
						msg: fmt.Sprintf("错误码 %s 多处定义但中英文案不一致（先定义于 %s:%d）",
							rec.Code, existing.File, existing.Line)})
				}
				return true
			}
			defs[rec.Code] = *rec
			return true
		})
		return nil
	})
	if walkErr != nil {
		diags = append(diags, diagnostic{file: backendDir, line: 1, rule: "scan-read",
			msg: fmt.Sprintf("遍历后端源码目录失败: %v", walkErr)})
	}
	if len(defs) == 0 && len(diags) == 0 {
		diags = append(diags, diagnostic{file: backendDir, line: 1, rule: "scan-empty",
			msg: "未发现任何业务错误码定义（检查 -backend-dir 是否指向后端源码目录）"})
	}
	return defs, diags
}

// isErrcodeNewCall 判定调用是否为错误码定义：
//   - package errcode 内未限定的 New(...)
//   - 任意包内经 errcode 限定选择器调用的 errcode.New(...)
func isErrcodeNewCall(call *ast.CallExpr, pkgName string) bool {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		return pkgName == "errcode" && fun.Name == "New"
	case *ast.SelectorExpr:
		id, ok := fun.X.(*ast.Ident)
		return ok && id.Name == "errcode" && fun.Sel.Name == "New"
	}
	return false
}

// parseDefCall 校验一条定义调用的 3 个字符串字面量参数并派生码族/模块。
func parseDefCall(call *ast.CallExpr, file string, line int) (*defRecord, []diagnostic) {
	if len(call.Args) != 3 {
		return nil, []diagnostic{{file: file, line: line, rule: "error-code-def",
			msg: fmt.Sprintf("错误码定义需 3 个字符串字面量参数（code、中文文案、英文文案），实际 %d 个", len(call.Args))}}
	}
	literals := make([]string, 0, 3)
	for i, arg := range call.Args {
		lit, ok := arg.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return nil, []diagnostic{{file: file, line: line, rule: "error-code-def",
				msg: fmt.Sprintf("错误码定义第 %d 个参数不是字符串字面量（固定文案必须直接写在注册表里）", i+1)}}
		}
		value, err := strconv.Unquote(lit.Value)
		if err != nil {
			return nil, []diagnostic{{file: file, line: line, rule: "error-code-def",
				msg: fmt.Sprintf("错误码定义第 %d 个参数字符串无法解析: %v", i+1, err)}}
		}
		literals = append(literals, value)
	}
	code, zh, en := literals[0], literals[1], literals[2]
	if strings.HasPrefix(code, "TEST_") {
		// 测试专用码不入目录（api-help.md §3.6.1 排除 TEST_ 前缀）。
		return nil, nil
	}
	family, module, err := codeFamilyAndModule(code)
	if err != nil {
		return nil, []diagnostic{{file: file, line: line, rule: "error-code-def",
			msg: fmt.Sprintf("错误码 %q %v", code, err)}}
	}
	var diags []diagnostic
	if strings.TrimSpace(zh) == "" {
		diags = append(diags, diagnostic{file: file, line: line, rule: "error-code-def",
			msg: fmt.Sprintf("错误码 %s 的中文固定文案为空", code)})
	}
	if strings.TrimSpace(en) == "" {
		diags = append(diags, diagnostic{file: file, line: line, rule: "error-code-def",
			msg: fmt.Sprintf("错误码 %s 缺少英文固定文案", code)})
	} else if containsHan(en) {
		diags = append(diags, diagnostic{file: file, line: line, rule: "error-code-def",
			msg: fmt.Sprintf("错误码 %s 的英文固定文案不得含汉字", code)})
	}
	return &defRecord{Code: code, Family: family, Module: module, Zh: zh, En: en, File: file, Line: line}, diags
}

// numberedSuffix 取编号码（<FAMILY>_<3位数字>）的数字后缀。
func numberedSuffix(code string) (int, bool) {
	if !numberedCodeRe.MatchString(code) {
		return 0, false
	}
	n, err := strconv.Atoi(code[len(code)-3:])
	if err != nil {
		return 0, false
	}
	return n, true
}

func commonRank(code string) int {
	for i, c := range commonOrder {
		if c == code {
			return i
		}
	}
	return len(commonOrder)
}

// lessCode 是错误码目录的固定排序：码族固定顺序 → 同族数字后缀升序
// （无数字后缀按 HELP_ERROR_COMMON_ORDER）→ code 字典序。
func lessCode(a, b string) bool {
	famA, _, _ := codeFamilyAndModule(a)
	famB, _, _ := codeFamilyAndModule(b)
	rankA, _ := familyRank(famA)
	rankB, _ := familyRank(famB)
	if rankA != rankB {
		return rankA < rankB
	}
	numA, okA := numberedSuffix(a)
	numB, okB := numberedSuffix(b)
	if okA != okB {
		return okA // 编号码排在无数字后缀的通用码之前
	}
	if okA && numA != numB {
		return numA < numB
	}
	if !okA {
		commonA, commonB := commonRank(a), commonRank(b)
		if commonA != commonB {
			return commonA < commonB
		}
	}
	return a < b
}

// sortedDefs 按固定排序返回定义列表与实际出现码族列表（按固定顺序）。
func sortedDefs(defs map[string]defRecord) ([]defRecord, []string) {
	codes := make([]string, 0, len(defs))
	for code := range defs {
		codes = append(codes, code)
	}
	sort.Slice(codes, func(i, j int) bool { return lessCode(codes[i], codes[j]) })
	records := make([]defRecord, 0, len(codes))
	families := make([]string, 0, len(familyOrder))
	seen := make(map[string]bool, len(familyOrder))
	for _, code := range codes {
		rec := defs[code]
		records = append(records, rec)
		if !seen[rec.Family] {
			seen[rec.Family] = true
			families = append(families, rec.Family)
		}
	}
	sort.Slice(families, func(i, j int) bool {
		rankI, _ := familyRank(families[i])
		rankJ, _ := familyRank(families[j])
		return rankI < rankJ
	})
	return records, families
}

// checkRegistry 核对运行时 errcode.All() 注册表中的 sentinel 均被 AST 扫描覆盖
// 且文案与源码字面量逐字一致（api-help.md §3.6.1）。
func checkRegistry(defs map[string]defRecord, entries []registryEntry, backendDir string) []diagnostic {
	var diags []diagnostic
	for _, e := range entries {
		rec, ok := defs[e.Symbol]
		if !ok {
			diags = append(diags, diagnostic{file: backendDir, line: 1, rule: "registry-mismatch",
				msg: fmt.Sprintf("运行时注册表 sentinel %s 未被 AST 扫描覆盖（定义须为字符串字面量）", e.Symbol)})
			continue
		}
		if rec.Zh != e.MessageZh || rec.En != e.MessageEn {
			diags = append(diags, diagnostic{file: rec.File, line: rec.Line, rule: "registry-mismatch",
				msg: fmt.Sprintf("错误码 %s 的运行时文案与源码字面量不一致", e.Symbol)})
		}
	}
	return diags
}

func sortedKeys(defs map[string]defRecord) []string {
	out := make([]string, 0, len(defs))
	for code := range defs {
		out = append(out, code)
	}
	sort.Strings(out)
	return out
}
