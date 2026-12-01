package main

import (
	"bytes"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// fixtureDir 是测试夹具根目录（测试的工作目录即本包目录）。
const fixtureDir = "testdata"

// checkPaths 对若干路径跑一次检查并返回结构化结果。
func checkPaths(t *testing.T, mutate func(*config), roots ...string) result {
	t.Helper()
	cfg := config{roots: roots}
	if mutate != nil {
		mutate(&cfg)
	}
	return check(cfg)
}

// runCLI 走完整的命令行入口，返回退出码与 stdout / stderr。
func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// site 是「夹具文件名 + 行号」。
type site struct {
	file string
	line int
}

// assertWant 按夹具里的「// want 规则…」标记逐行核对命中：多一条少一条都算失败。
func assertWant(t *testing.T, dir string, res result) {
	t.Helper()
	want := map[site][]string{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			at := strings.Index(line, "// want ")
			if at < 0 {
				continue
			}
			for _, r := range strings.Fields(strings.TrimSpace(line[at+len("// want "):])) {
				want[site{e.Name(), i + 1}] = append(want[site{e.Name(), i + 1}], strings.Trim(r, ","))
			}
		}
	}
	got := map[site][]string{}
	for _, f := range res.findings {
		got[site{path.Base(f.file), f.line}] = append(got[site{path.Base(f.file), f.line}], f.rule)
	}
	for key, rules := range want {
		actual := got[key]
		sort.Strings(rules)
		sort.Strings(actual)
		if !reflect.DeepEqual(rules, actual) {
			t.Errorf("%s:%d: 期望命中 %v，实际 %v", key.file, key.line, rules, actual)
		}
		delete(got, key)
	}
	for key, rules := range got {
		t.Errorf("%s:%d: 出现未预期的命中 %v", key.file, key.line, rules)
	}
}

// writeAllowlist 把清单行写到临时文件，返回路径。
func writeAllowlist(t *testing.T, lines ...string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "allowlist.txt")
	if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCleanHasNoFindings(t *testing.T) {
	res := checkPaths(t, nil, fixtureDir+"/clean")
	if len(res.findings) != 0 || len(res.errors) != 0 {
		t.Fatalf("合规代码不应有命中：findings=%v errors=%v", res.findings, res.errors)
	}
	if code := res.exitCode(false); code != exitOK {
		t.Fatalf("退出码应为 %d，实际 %d", exitOK, code)
	}
}

func TestViolationsMatchWantComments(t *testing.T) {
	res := checkPaths(t, nil, fixtureDir+"/violations")
	assertWant(t, fixtureDir+"/violations", res)
	if len(res.errors) != 0 {
		t.Fatalf("不应有配置错误：%v", res.errors)
	}
	if code := res.exitCode(false); code != exitFinding {
		t.Fatalf("有阻断级命中时退出码应为 %d，实际 %d", exitFinding, code)
	}
	// 六条规则都被这份夹具覆盖到。
	seen := map[string]bool{}
	for _, f := range res.findings {
		seen[f.rule] = true
	}
	for _, r := range ruleTable {
		if !seen[r.id] {
			t.Errorf("夹具没有覆盖 %s", r.id)
		}
	}
}

func TestConstResolution(t *testing.T) {
	dir := fixtureDir + "/consts"
	assertWant(t, dir, checkPaths(t, nil, dir))
}

func TestImportAlias(t *testing.T) {
	dir := fixtureDir + "/imports"
	assertWant(t, dir, checkPaths(t, nil, dir))
}

func TestDirectiveExemptsInPlace(t *testing.T) {
	res := checkPaths(t, nil, fixtureDir+"/directive/ok.go")
	if len(res.errors) != 0 {
		t.Fatalf("合规标注不应报错：%v", res.errors)
	}
	if len(res.findings) != 3 || len(res.directives) != 3 {
		t.Fatalf("应有 3 条命中与 3 个标注，实际 %d / %d", len(res.findings), len(res.directives))
	}
	for _, f := range res.findings {
		if f.exempt == "" || !strings.HasPrefix(f.exempt, "标注：") {
			t.Errorf("%s:%d 应被标注豁免，实际 exempt=%q", f.file, f.line, f.exempt)
		}
	}
	for _, d := range res.directives {
		if !d.used {
			t.Errorf("%s:%d 的标注没有被用上", d.file, d.line)
		}
	}
	fail, review, exempt := res.counts(false)
	if fail != 0 || review != 0 || exempt != 3 {
		t.Errorf("计数应为 0/0/3，实际 %d/%d/%d", fail, review, exempt)
	}
	// 豁免过的命中即使开 -strict 也不阻断。
	if code := res.exitCode(true); code != exitOK {
		t.Errorf("全部豁免时 -strict 退出码应为 %d，实际 %d", exitOK, code)
	}
}

func TestDirectiveStaleOrWithoutReason(t *testing.T) {
	res := checkPaths(t, nil, fixtureDir+"/directive/stale.go")
	if code := res.exitCode(false); code != exitConfigError {
		t.Fatalf("写坏的标注应退出 %d，实际 %d", exitConfigError, code)
	}
	joined := strings.Join(res.errors, "\n")
	for _, want := range []string{"已失效", "缺少理由"} {
		if !strings.Contains(joined, want) {
			t.Errorf("应报出「%s」，实际错误：%v", want, res.errors)
		}
	}
	// 没写理由的标注不豁免任何东西：那一行的命中仍是未豁免状态。
	open := 0
	for _, f := range res.findings {
		if f.exempt == "" {
			open++
		}
	}
	if open != 1 {
		t.Errorf("应有 1 条未豁免命中，实际 %d", open)
	}
}

func TestAllowlistExemptsRegisteredSite(t *testing.T) {
	site := fixtureDir + "/allowlist/site.go"
	for name, entry := range map[string]string{
		"完整相对路径": "testdata/allowlist/site.go",
		"路径后缀":   "allowlist/site.go",
	} {
		t.Run(name, func(t *testing.T) {
			list := writeAllowlist(t,
				"# 登记豁免清单",
				entry+` | r.shellBin, "-c", command | A-C2：命令串是独立 argv 元素，原文取自 crontab 记录`,
			)
			res := checkPaths(t, func(c *config) { c.allowlistPath = list }, site)
			if len(res.errors) != 0 {
				t.Fatalf("不应报错：%v", res.errors)
			}
			if len(res.findings) != 1 || !strings.HasPrefix(res.findings[0].exempt, "清单：A-C2") {
				t.Fatalf("命中应被清单豁免，实际 %+v", res.findings)
			}
			if code := res.exitCode(false); code != exitOK {
				t.Fatalf("退出码应为 %d，实际 %d", exitOK, code)
			}
		})
	}
}

func TestAllowlistStaleAndMalformed(t *testing.T) {
	site := fixtureDir + "/allowlist/site.go"
	cases := map[string]struct {
		lines   []string
		wantErr string
	}{
		"子串对不上": {
			lines:   []string{`testdata/allowlist/site.go | nothing-here | 理由`},
			wantErr: "已失效",
		},
		"路径对不上": {
			lines:   []string{`testdata/allowlist/other.go | r.shellBin | 理由`},
			wantErr: "已失效",
		},
		"行格式不对": {
			lines:   []string{`testdata/allowlist/site.go | 理由写在了第二项`},
			wantErr: "格式不对",
		},
		"缺理由": {
			lines:   []string{`testdata/allowlist/site.go | r.shellBin |`},
			wantErr: "格式不对",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			list := writeAllowlist(t, tc.lines...)
			res := checkPaths(t, func(c *config) { c.allowlistPath = list }, site)
			if code := res.exitCode(false); code != exitConfigError {
				t.Fatalf("退出码应为 %d，实际 %d", exitConfigError, code)
			}
			if len(res.errors) != 1 || !strings.Contains(res.errors[0], tc.wantErr) {
				t.Fatalf("应报「%s」，实际 %v", tc.wantErr, res.errors)
			}
		})
	}
}

func TestAllowlistRefusesMultiLineMatch(t *testing.T) {
	list := writeAllowlist(t, `testdata/allowlist_multi/multi.go | r.shellBin, "-c", command | 想一次放行两行`)
	res := checkPaths(t, func(c *config) { c.allowlistPath = list }, fixtureDir+"/allowlist_multi")
	if code := res.exitCode(false); code != exitConfigError {
		t.Fatalf("退出码应为 %d，实际 %d", exitConfigError, code)
	}
	if len(res.errors) != 1 || !strings.Contains(res.errors[0], "多行") {
		t.Fatalf("应报「命中多行」，实际 %v", res.errors)
	}
	for _, f := range res.findings {
		if f.exempt != "" {
			t.Errorf("%s:%d 不应被豁免", f.file, f.line)
		}
	}
}

func TestReviewLevelBlocksOnlyUnderStrict(t *testing.T) {
	res := checkPaths(t, nil, fixtureDir+"/review")
	assertWant(t, fixtureDir+"/review", res)
	fail, review, _ := res.counts(false)
	if fail != 0 || review == 0 {
		t.Fatalf("应只有复核级命中，实际 阻断 %d / 复核 %d", fail, review)
	}
	if code := res.exitCode(false); code != exitOK {
		t.Errorf("缺省不因复核级命中阻断，退出码 %d", code)
	}
	strict := checkPaths(t, func(c *config) { c.strict = true }, fixtureDir+"/review")
	if code := strict.exitCode(true); code != exitFinding {
		t.Errorf("-strict 下复核级命中应阻断，退出码 %d", code)
	}
}

func TestIncludeTests(t *testing.T) {
	dir := fixtureDir + "/tests"
	if res := checkPaths(t, nil, dir); len(res.findings) != 0 {
		t.Fatalf("缺省跳过 _test.go，实际有命中：%v", res.findings)
	}
	res := checkPaths(t, func(c *config) { c.includeTests = true }, dir)
	if len(res.findings) != 1 || res.findings[0].rule != "NOSHELL001" ||
		!strings.HasSuffix(res.findings[0].file, "sample_test.go") {
		t.Fatalf("-include-tests 应扫到测试文件里的那一处，实际 %+v", res.findings)
	}
}

func TestWalkSkipsVendorHiddenAndNestedTestdata(t *testing.T) {
	res := checkPaths(t, func(c *config) { c.verbose = true }, fixtureDir+"/walk")
	if len(res.findings) != 0 {
		t.Fatalf("被跳过目录里的命中不应出现：%v", res.findings)
	}
	if len(res.files) != 1 || !strings.HasSuffix(res.files[0], "walk/walk.go") {
		t.Fatalf("应只扫描到 walk.go，实际 %v", res.files)
	}
}

func TestParseErrorIsConfigError(t *testing.T) {
	// 语法错误的文件在测试时现写到临时目录：仓库里不留会让 gofmt / IDE 报错的 .go 文件。
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "broken.go"), []byte("package broken\n\nfunc Broken( {\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res := checkPaths(t, nil, dir)
	if code := res.exitCode(false); code != exitConfigError {
		t.Fatalf("解析失败应退出 %d，实际 %d", exitConfigError, code)
	}
	if len(res.errors) != 1 || !strings.Contains(res.errors[0], "解析") {
		t.Fatalf("应报解析失败，实际 %v", res.errors)
	}
}

func TestMissingRootIsConfigError(t *testing.T) {
	res := checkPaths(t, nil, fixtureDir+"/no-such-dir")
	if code := res.exitCode(false); code != exitConfigError || len(res.errors) != 1 {
		t.Fatalf("目录不存在应退出 %d 并报一条错，实际 %d / %v", exitConfigError, code, res.errors)
	}
}

func TestCLIExitCodesAndOutput(t *testing.T) {
	// violations 夹具：阻断级 10 条（001×8、002×2），复核级 8 条（003×2、004×1、005×3、006×2）。
	code, out, errOut := runCLI(t, fixtureDir+"/violations")
	if code != exitFinding {
		t.Fatalf("退出码应为 %d，实际 %d", exitFinding, code)
	}
	if !strings.Contains(out, "FAIL [NOSHELL001]") || !strings.Contains(out, "REVIEW [NOSHELL003]") ||
		!strings.Contains(out, "noshellcheck: 扫描 1 个文件；阻断 10、复核 8、已豁免 0") {
		t.Errorf("输出与预期不符：\n%s", out)
	}
	if errOut != "" {
		t.Errorf("没有配置错误时 stderr 应为空，实际 %q", errOut)
	}

	code, out, _ = runCLI(t, "-github", fixtureDir+"/directive/ok.go")
	if code != exitOK {
		t.Fatalf("退出码应为 %d，实际 %d", exitOK, code)
	}
	if !strings.Contains(out, "::notice file=testdata/directive/ok.go,") || strings.Contains(out, "::error") {
		t.Errorf("已豁免的命中应只产生 notice 注记：\n%s", out)
	}

	code, _, errOut = runCLI(t, fixtureDir+"/directive/stale.go")
	if code != exitConfigError || !strings.Contains(errOut, "已失效") {
		t.Errorf("写坏的标注应退出 %d 并把原因写到 stderr，实际 %d / %q", exitConfigError, code, errOut)
	}

	if code, _, _ = runCLI(t, "-no-such-flag"); code != exitConfigError {
		t.Errorf("未知参数应退出 %d，实际 %d", exitConfigError, code)
	}
}

func TestGitHubAnnotationLevels(t *testing.T) {
	_, out, _ := runCLI(t, "-github", fixtureDir+"/violations")
	for _, want := range []string{
		"::error file=testdata/violations/violations.go,",
		"::warning file=testdata/violations/violations.go,",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("输出应包含 %q：\n%s", want, out)
		}
	}
}
