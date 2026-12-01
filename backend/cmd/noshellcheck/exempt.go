package main

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// directive 是一处就地豁免标注（//noshellcheck:allow <理由>）。
type directive struct {
	file   string
	line   int
	reason string // 标注里的理由（空 = 没写理由）
	used   bool   // 是否豁免了至少一条检查结果
}

// allowEntry 是登记清单里的一条豁免。
type allowEntry struct {
	path    string // 文件路径（按路径后缀匹配，扫描根怎么定都能对上）
	snippet string // 命中行内必须包含的子串
	reason  string
	used    bool // 是否豁免了检查结果
}

// collectDirectives 收集文件里的全部豁免标注（没写理由的也收，由调用方报错）。
func collectDirectives(fset *token.FileSet, rel string, f *ast.File) []directive {
	var out []directive
	for _, group := range f.Comments {
		for _, c := range group.List {
			if !strings.HasPrefix(c.Text, directivePrefix) {
				continue
			}
			out = append(out, directive{
				file:   rel,
				line:   fset.Position(c.Pos()).Line,
				reason: strings.TrimSpace(strings.TrimPrefix(c.Text, directivePrefix)),
			})
		}
	}
	return out
}

// loadAllowlist 读取豁免登记清单。每行「<文件路径> | <命中行内特征子串> | <理由>」，
// 空行与 # 开头的行忽略；任何一行格式不对都报错，避免写坏的条目被当成不存在。
func loadAllowlist(path string) ([]allowEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var out []allowEntry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, " | ", 3)
		if len(parts) != 3 || strings.TrimSpace(parts[0]) == "" ||
			strings.TrimSpace(parts[1]) == "" || strings.TrimSpace(parts[2]) == "" {
			return nil, fmt.Errorf("清单 %s 里有一行格式不对（应为「<文件路径> | <命中行内特征子串> | <理由>」，三项都不能为空）：%s",
				path, line)
		}
		out = append(out, allowEntry{
			path:    filepath.ToSlash(strings.TrimSpace(parts[0])),
			snippet: strings.TrimSpace(parts[1]),
			reason:  strings.TrimSpace(parts[2]),
		})
	}
	return out, sc.Err()
}

// matches 判断一条检查结果是否落在清单条目指定的那一行上。
func (e *allowEntry) matches(f *finding) bool {
	if f.file != e.path && !strings.HasSuffix(f.file, "/"+e.path) {
		return false
	}
	return strings.Contains(f.source, e.snippet)
}

// posKey 是「文件 + 行」。
type posKey struct {
	file string
	line int
}

// applyDirectives 用就地标注豁免检查结果，并记下每个标注是否用上。
// 标注写在命中行或其上一行都算；没写理由的标注不豁免任何东西。
func applyDirectives(res *result) {
	index := map[posKey][]*directive{}
	for i := range res.directives {
		d := &res.directives[i]
		key := posKey{d.file, d.line}
		index[key] = append(index[key], d)
	}
	for i := range res.findings {
		f := &res.findings[i]
		for _, key := range []posKey{{f.file, f.line}, {f.file, f.line - 1}} {
			for _, d := range index[key] {
				if d.reason == "" {
					continue
				}
				f.exempt = "标注：" + d.reason
				d.used = true
			}
		}
	}
}

// applyAllowlist 用登记清单豁免检查结果。一条清单条目只许对应一行——
// 命中多行说明特征子串太宽，报错而不是整片放行。
func applyAllowlist(res *result) {
	for i := range res.allowlist {
		e := &res.allowlist[i]
		line, hits := 0, 0
		for j := range res.findings {
			f := &res.findings[j]
			if f.exempt != "" || !e.matches(f) {
				continue
			}
			if hits > 0 && f.line != line {
				line = -1
			} else if hits == 0 {
				line = f.line
			}
			hits++
		}
		if hits == 0 {
			continue // 没命中：稍后统一按「失效」报错
		}
		e.used = true
		if line < 0 {
			res.errors = append(res.errors, fmt.Sprintf("清单条目命中了多行，请把特征子串写得更具体：%s | %s", e.path, e.snippet))
			continue
		}
		for j := range res.findings {
			f := &res.findings[j]
			if f.line == line && e.matches(f) {
				f.exempt = "清单：" + e.reason
			}
		}
	}
}
