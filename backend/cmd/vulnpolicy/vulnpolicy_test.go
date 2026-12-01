package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const fixtureDir = "testdata"

// checkCLI 走命令行入口跑 check 子命令，返回退出码与 stdout / stderr。
func checkCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(append([]string{"check"}, args...), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// lineWith 报告 out 里是否有且仅有一行同时含 given 的全部字段（不关心列对齐的空格数）。
func lineWith(out string, fields ...string) bool {
	n := 0
	for _, line := range strings.Split(out, "\n") {
		all := true
		for _, f := range fields {
			if !strings.Contains(line, f) {
				all = false
				break
			}
		}
		if all {
			n++
		}
	}
	return n == 1
}

func requireLines(t *testing.T, out string, lines [][]string) {
	t.Helper()
	for _, fields := range lines {
		if !lineWith(out, fields...) {
			t.Errorf("输出中应有一行同时含 %q\n实际输出：\n%s", fields, out)
		}
	}
}

func TestCheckAppliesHighBlocksPolicy(t *testing.T) {
	code, out, errOut := checkCLI(t, "-in", fixtureDir+"/stream.json", "-advisories", fixtureDir+"/advisories.tsv")
	if code != exitBlocked {
		t.Fatalf("有高危可达漏洞，退出码应为 %d，实际 %d（stderr：%s）", exitBlocked, code, errOut)
	}
	requireLines(t, out, [][]string{
		{"BLOCK", "CRITICAL", "GO-2026-0002", "example.com/lib2@v0.9.0（暂无修复版本）"},
		{"BLOCK", "HIGH", "GO-2026-0001", "example.com/lib@v1.2.2 → v1.2.3"},
		{"BLOCK", "UNKNOWN", "GO-2026-0003", "example.com/lib3@v2.5.0 → v3.0.0"},
		// 流里有发现但没有 osv 记录的漏洞同样要出现在结论里。
		{"BLOCK", "UNKNOWN", "GO-2026-6617", "golang.org/x/net@v0.59.0 → v0.60.0"},
		{"report", "MEDIUM", "GO-2026-0004"},
		{"report", "LOW", "GO-2026-0005"},
		{"report", "imported", "GO-2026-0006"},
		{"report", "required", "GO-2026-0007"},
		{"分级来源", "GHSA-high-0001", "GitHub Advisory Database"},
		{"调用链入口", "pkg/run.go:5 Run"},
		{"调用链入口", "pkg/other.go:9 *Service.Other"},
		{"vulnpolicy: 代码可达 6 个", "严重 1、高危 1、未分级 2、中危 1、低危 1"},
		{"另 2 个代码未调用", "已导入 1、仅依赖 1"},
		{"vulnpolicy: 结论：阻断（4 个）"},
	})
	if strings.Contains(out, "GO-2026-9999") {
		t.Errorf("没有 finding 记录的漏洞库条目不应出现：\n%s", out)
	}
	if strings.Contains(out, "调用链入口 lib/bad.go:10 Bad") {
		t.Errorf("调用链入口应是本仓代码那一帧，而不是漏洞函数本身：\n%s", out)
	}
	// 0001 有两条调用链入口，其余五个可达漏洞各一条，共 7 行。
	if got := strings.Count(out, "调用链入口"); got != 7 {
		t.Errorf("调用链入口应共 7 行，实际 %d", got)
	}
	// 阻断项在前且严重的在前；代码可达的排在未调用的前面。
	order := []string{"GO-2026-0002", "GO-2026-0001", "GO-2026-0003", "GO-2026-6617", "GO-2026-0004", "GO-2026-0005", "GO-2026-0006", "GO-2026-0007"}
	last := -1
	for _, id := range order {
		at := strings.Index(out, id)
		if at < last {
			t.Errorf("%s 应排在前一项之后：\n%s", id, out)
		}
		last = at
	}
}

func TestCheckWithoutAdvisoriesNeverPassesCalledVulns(t *testing.T) {
	// 回归：没有分级信息的可达漏洞必须按未分级阻断，不能因为零值被当成低危放行。
	code, out, _ := checkCLI(t, "-in", fixtureDir+"/stream.json")
	if code != exitBlocked {
		t.Fatalf("没有任何分级数据时不应通过，退出码 %d", code)
	}
	requireLines(t, out, [][]string{
		{"代码可达 6 个", "高危 0、未分级 6、中危 0、低危 0"},
		{"结论：阻断（6 个）"},
	})
}

func TestCheckUnknownReportMode(t *testing.T) {
	code, out, _ := checkCLI(t, "-unknown=report", "-in", fixtureDir+"/stream.json", "-advisories", fixtureDir+"/advisories.tsv")
	if code != exitBlocked || !strings.Contains(out, "结论：阻断（2 个）") {
		t.Errorf("未分级只报告时仍应因高危阻断（2 个），退出码 %d：\n%s", code, out)
	}
	if lineWith(out, "BLOCK", "UNKNOWN") {
		t.Errorf("-unknown=report 下未分级不应再标为 BLOCK：\n%s", out)
	}
}

func TestCheckPassesWhenNothingHighIsCalled(t *testing.T) {
	// 只有中危可达、其余未调用的流：应通过。
	stream := `{"config":{"scanner_version":"v1.10.0","go_version":"go1.26.11","db_last_modified":"2026-11-24T15:56:00Z"}}
{"osv":{"id":"GO-2026-0004","aliases":["GHSA-med-0004"],"summary":"Medium one"}}
{"osv":{"id":"GO-2026-0007","aliases":[],"summary":"Only required"}}
{"finding":{"osv":"GO-2026-0004","fixed_version":"v1.0.1","trace":[{"module":"example.com/lib4","version":"v1.0.0","package":"example.com/lib4","function":"Slow"},{"module":"example.com/app","package":"example.com/app","function":"Run"}]}}
{"finding":{"osv":"GO-2026-0007","trace":[{"module":"example.com/lib7","version":"v2.0.0"}]}}
`
	path := filepath.Join(t.TempDir(), "clean.json")
	if err := os.WriteFile(path, []byte(stream), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := checkCLI(t, "-in", path, "-advisories", fixtureDir+"/advisories.tsv")
	if code != exitOK {
		t.Fatalf("没有高危可达漏洞应通过，退出码 %d（stderr：%s）\n%s", code, errOut, out)
	}
	requireLines(t, out, [][]string{
		{"report", "MEDIUM", "GO-2026-0004"},
		{"report", "required", "GO-2026-0007"},
		{"govulncheck v1.10.0", "Go go1.26.11", "漏洞库更新于 2026-11-24T15:56:00Z"},
		{"结论：通过（没有需要阻断的漏洞）"},
	})
	if strings.Contains(out, "BLOCK") {
		t.Errorf("不应出现阻断项：\n%s", out)
	}
	if strings.Index(out, "GO-2026-0004") > strings.Index(out, "GO-2026-0007") {
		t.Errorf("代码可达的应排在代码未调用的之前：\n%s", out)
	}
}

func TestCheckRejectsBadInput(t *testing.T) {
	cases := map[string]struct {
		input string
		want  string
	}{
		"空输入":                {input: "", want: "没有 config 记录"},
		"不是 govulncheck 的输出": {input: `{"hello":"world"}`, want: "没有 config 记录"},
		"JSON 只有半截":          {input: `{"config":{"scanner_version":"x"}`, want: "解析 govulncheck 输出失败"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "bad.json")
			if err := os.WriteFile(path, []byte(tc.input), 0o644); err != nil {
				t.Fatal(err)
			}
			code, _, errOut := checkCLI(t, "-in", path)
			if code != exitInputError || !strings.Contains(errOut, tc.want) {
				t.Fatalf("退出码 %d，stderr %q；期望 %d 且含 %q", code, errOut, exitInputError, tc.want)
			}
		})
	}
	if code, _, _ := checkCLI(t, "-unknown=maybe", "-in", fixtureDir+"/stream.json"); code != exitInputError {
		t.Errorf("-unknown 取值非法应退出 %d，实际 %d", exitInputError, code)
	}
	if code, _, _ := checkCLI(t, "-in", fixtureDir+"/no-such-file.json"); code != exitInputError {
		t.Errorf("文件不存在应退出 %d，实际 %d", exitInputError, code)
	}
	bad := filepath.Join(t.TempDir(), "bad.tsv")
	if err := os.WriteFile(bad, []byte("GHSA-x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := checkCLI(t, "-in", fixtureDir+"/stream.json", "-advisories", bad); code != exitInputError {
		t.Errorf("TSV 格式不对应退出 %d，实际 %d", exitInputError, code)
	}
}

func TestCheckGitHubAnnotations(t *testing.T) {
	_, out, _ := checkCLI(t, "-github", "-in", fixtureDir+"/stream.json", "-advisories", fixtureDir+"/advisories.tsv")
	requireLines(t, out, [][]string{
		{"::error title=vulnpolicy GO-2026-0001::HIGH example.com/lib@v1.2.2 → v1.2.3 High one, two call sites"},
		{"::warning title=vulnpolicy GO-2026-0004::MEDIUM example.com/lib4@v1.0.0 → v1.0.1 Medium one"},
		{"::notice title=vulnpolicy GO-2026-0006::imported example.com/lib6@v1.9.0 → v2.0.0 Imported but never called"},
	})
	if _, plain, _ := checkCLI(t, "-in", fixtureDir+"/stream.json", "-advisories", fixtureDir+"/advisories.tsv"); strings.Contains(plain, "::") {
		t.Errorf("不带 -github 时不应输出注记：\n%s", plain)
	}
}

func TestLabelToSeverity(t *testing.T) {
	cases := []struct {
		label string
		score float64
		want  severity
	}{
		{"critical", 0, sevCritical}, {"CRITICAL", 9.1, sevCritical},
		{"high", 0, sevHigh}, {"High", 7.2, sevHigh},
		{"moderate", 0, sevMedium}, {"medium", 0, sevMedium},
		{"low", 0, sevLow},
		{"", 9.8, sevCritical}, {"", 7.0, sevHigh}, {"", 4.0, sevMedium}, {"", 0.1, sevLow},
		{"", 0, sevUnknown}, {"", -1, sevUnknown}, {"banana", 9.9, sevUnknown},
	}
	for _, tc := range cases {
		if got := labelToSeverity(tc.label, tc.score); got != tc.want {
			t.Errorf("labelToSeverity(%q, %v) = %v，期望 %v", tc.label, tc.score, got, tc.want)
		}
	}
}

// newAdvisoryStub 起一个假的 GitHub Advisory API，并记录收到的请求。
func newAdvisoryStub(t *testing.T, wantToken string) (*advisoryClient, *[]string) {
	t.Helper()
	var hits []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits = append(hits, r.Method+" "+r.URL.RequestURI())
		if wantToken != "" && r.Header.Get("Authorization") != "Bearer "+wantToken {
			t.Errorf("应带 Authorization 头，实际 %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("Accept") != "application/vnd.github+json" {
			t.Errorf("应带 GitHub 的 Accept 头，实际 %q", r.Header.Get("Accept"))
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.RequestURI() {
		case "/advisories/GHSA-e-ok":
			_, _ = w.Write([]byte(`{"ghsa_id":"GHSA-e-ok","severity":"high","cvss":{"score":8.1,"vector_string":"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"}}`))
		case "/advisories?cve_id=CVE-e-search":
			_, _ = w.Write([]byte(`[{"ghsa_id":"GHSA-e-search","severity":"medium","cvss":{"score":5.0}}]`))
		case "/advisories/GHSA-e-404":
			w.WriteHeader(http.StatusNotFound)
		case "/advisories?cve_id=CVE-e-none":
			_, _ = w.Write([]byte(`[]`))
		case "/advisories/GHSA-e-boom":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			t.Errorf("不应请求 %q", r.URL.RequestURI())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return newAdvisoryClient(srv.URL, wantToken), &hits
}

func TestEnrichLooksUpCalledVulnsOnlyAndStopsAtFirstHit(t *testing.T) {
	client, hits := newAdvisoryStub(t, "tok-1")
	f, err := os.Open(fixtureDir + "/enrich.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	res, err := parseStream(f)
	if err != nil {
		t.Fatal(err)
	}
	rows, failed := enrich(res, client)

	wantRows := []advisoryRow{
		{alias: "GHSA-e-ok", severity: "high", score: 8.1, ghsa: "GHSA-e-ok"},
		{alias: "CVE-e-search", severity: "medium", score: 5.0, ghsa: "GHSA-e-search"},
	}
	if !reflect.DeepEqual(rows, wantRows) {
		t.Errorf("分级行应为 %v，实际 %v", wantRows, rows)
	}
	wantFailed := []lookupFailure{
		{alias: "GHSA-e-404", reason: "HTTP 404"},
		{alias: "CVE-e-none", reason: "GitHub Advisory Database 里还没有这个 CVE"},
		{alias: "GHSA-e-boom", reason: "HTTP 500"},
	}
	if !reflect.DeepEqual(failed, wantFailed) {
		t.Errorf("失败清单应为 %v，实际 %v", wantFailed, failed)
	}
	// GHSA-e-ok 查到后不再去查它的 CVE 别名；代码未调用的 E5 根本不查。
	wantHits := []string{
		"GET /advisories/GHSA-e-ok",
		"GET /advisories?cve_id=CVE-e-search",
		"GET /advisories/GHSA-e-404",
		"GET /advisories?cve_id=CVE-e-none",
		"GET /advisories/GHSA-e-boom",
	}
	if !reflect.DeepEqual(*hits, wantHits) {
		t.Errorf("请求序列应为 %v，实际 %v", wantHits, *hits)
	}
}

func TestRunEnrichWritesTSVAndToleratesFailures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.RequestURI() {
		case "/advisories/GHSA-e-ok":
			_, _ = w.Write([]byte(`{"ghsa_id":"GHSA-e-ok","severity":"high","cvss":{"score":8.1}}`))
		case "/advisories?cve_id=CVE-e-search":
			_, _ = w.Write([]byte(`[{"ghsa_id":"GHSA-e-search","severity":"medium","cvss":{"score":5}}]`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	out := filepath.Join(t.TempDir(), "advisories.tsv")
	var stdout, stderr bytes.Buffer
	code := run([]string{"enrich", "-in", fixtureDir + "/enrich.json", "-out", out, "-api", srv.URL}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("部分查询失败不应让 enrich 失败，退出码 %d，stderr：%s", code, stderr.String())
	}
	for _, want := range []string{"查不到 GHSA-e-404", "查不到 CVE-e-none", "查不到 GHSA-e-boom", "已写出 2 条分级（3 个别名没查到）"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr 应含 %q：%s", want, stderr.String())
		}
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want := "# vulnpolicy enrich 输出：别名\t严重度\tCVSS 分\tGitHub advisory 编号\n" +
		"CVE-e-search\tmedium\t5\tGHSA-e-search\n" +
		"GHSA-e-ok\thigh\t8.1\tGHSA-e-ok\n"
	if string(got) != want {
		t.Errorf("TSV 内容应为：\n%s实际：\n%s", want, got)
	}

	// enrich 的产物喂回 check：高危阻断、中危只报告。
	c, o, _ := checkCLI(t, "-in", fixtureDir+"/enrich.json", "-advisories", out, "-unknown=report")
	if c != exitBlocked {
		t.Errorf("GO-E1 是高危，应阻断，退出码 %d：\n%s", c, o)
	}
	requireLines(t, o, [][]string{
		{"BLOCK", "HIGH", "GO-E1"},
		{"report", "MEDIUM", "GO-E2"},
	})
	for _, want := range []string{
		"分级来源 GHSA-e-ok（GitHub Advisory Database）",
		"分级来源 GHSA-e-search（GitHub Advisory Database）",
	} {
		if !strings.Contains(o, want) {
			t.Errorf("输出应含 %q：\n%s", want, o)
		}
	}
	if strings.Contains(o, "GHSA-e-skip") {
		t.Errorf("代码未调用的漏洞不该有分级来源：\n%s", o)
	}
}

func TestUsageAndUnknownSubcommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"help"}, &stdout, &stderr); code != exitOK || !strings.Contains(stdout.String(), "vulnpolicy enrich") {
		t.Errorf("help 应退出 %d 并打印用法，实际 %d：%s", exitOK, code, stdout.String())
	}
	stdout.Reset()
	if code := run(nil, &stdout, &stderr); code != exitInputError {
		t.Errorf("没有子命令应退出 %d，实际 %d", exitInputError, code)
	}
	if code := run([]string{"nope"}, &stdout, &stderr); code != exitInputError || !strings.Contains(stderr.String(), `未知子命令 "nope"`) {
		t.Errorf("未知子命令应退出 %d 并提示，实际 %d：%s", exitInputError, code, stderr.String())
	}
}
