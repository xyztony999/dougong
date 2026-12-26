package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// standardCodes 是标准夹具的 10 个业务错误码（排序见 TestExportHappyPathAndDeterminism）。
var standardCodes = []string{
	"AUTH_001", "AUTH_002", "K8S_001", "K8S_004", "MIG_001", "MIG_002", "MIG_010",
	"RATE_LIMITED", "NOT_FOUND", "INTERNAL",
}

type fixture struct {
	t          *testing.T
	root       string
	backendDir string
	apiDir     string
	metaPath   string
	exemptPath string
	outPath    string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	root := t.TempDir()
	return &fixture{
		t:          t,
		root:       root,
		backendDir: filepath.Join(root, "backend"),
		apiDir:     filepath.Join(root, "api"),
		metaPath:   filepath.Join(root, "meta.json"),
		exemptPath: filepath.Join(root, "exemptions.json"),
		outPath:    filepath.Join(root, "out", "error-codes.json"),
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func mustWriteJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("marshal %s: %v", path, err)
	}
	mustWrite(t, path, string(data)+"\n")
}

func (f *fixture) write(rel, content string) {
	f.t.Helper()
	mustWrite(f.t, filepath.Join(f.root, rel), content)
}

func (f *fixture) exportArgs() []string {
	return []string{
		"export", "-out", f.outPath, "-meta", f.metaPath, "-exempt", f.exemptPath,
		"-api-dir", f.apiDir, "-backend-dir", f.backendDir,
	}
}

func (f *fixture) checkArgs() []string {
	return []string{
		"check", "-in", f.outPath, "-meta", f.metaPath, "-exempt", f.exemptPath,
		"-api-dir", f.apiDir, "-backend-dir", f.backendDir,
	}
}

func (f *fixture) run(registry func() []registryEntry, args []string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := runWithRegistry(args, &stdout, &stderr, registry)
	return code, stdout.String(), stderr.String()
}

// standard 建立标准夹具：package errcode 内未限定 New、包外 errcode.New、
// 同码一致重复定义（K8S_004）、TEST_ 前缀与非测试/测试文件、api §3.4 段落
// 与 §3.5 边界、以及覆盖全部 10 码的 meta（缺省无 exemptions.json）。
func (f *fixture) standard() {
	f.t.Helper()
	f.write("backend/internal/errcode/errcode.go", `package errcode

var (
	ErrAuth001     = New("AUTH_001", "未登录", "Not signed in")
	ErrAuth002     = New("AUTH_002", "会话过期", "Session expired")
	ErrNotFound    = New("NOT_FOUND", "资源或接口不存在", "Resource or endpoint not found")
	ErrInternal    = New("INTERNAL", "内部错误", "Internal error")
	ErrRateLimited = New("RATE_LIMITED", "请求过于频繁，请稍后再试", "Too many requests, please try again later")
)
`)
	f.write("backend/internal/errcode/migration.go", `package errcode

var (
	ErrMig010 = New("MIG_010", "迁移错误十", "Migration error ten")
	ErrMig002 = New("MIG_002", "迁移错误二", "Migration error two")
	ErrMig001 = New("MIG_001", "迁移错误一", "Migration error one")
	TestOnly  = New("TEST_ABC", "测试专用码", "Test only code")
)
`)
	f.write("backend/internal/service/k8smgmt/errors.go", `package k8smgmt

import "github.com/dougong/dougong/backend/internal/errcode"

var (
	errK8sMissing = errcode.New("K8S_001", "资源不存在", "Resource not found")
	errK8sParam   = errcode.New("K8S_004", "参数不合法", "Invalid parameters")
)
`)
	f.write("backend/internal/api/k8smgmt/module.go", `package k8smgmt

import "github.com/dougong/dougong/backend/internal/errcode"

func fail() {
	_ = errcode.New("K8S_004", "参数不合法", "Invalid parameters")
}
`)
	f.write("backend/internal/errcode/errcode_test.go", `package errcode

var testOnly = New("TEST_001", "测试专用", "Test only")
`)
	f.write("backend/internal/service/k8smgmt/errors_test.go", `package k8smgmt

import "github.com/dougong/dougong/backend/internal/errcode"

var errTest = errcode.New("TEST_XYZ", "测试专用", "Test only")
`)
	f.write("api/api-demo.md", "# 示例接口\n\n"+
		"## 3. 应用\n\n"+
		"### 3.4 公共规范\n\n"+
		"错误码：`AUTH_001`、`AUTH_002`、`K8S_001`、`K8S_004`、`MIG_001`、`MIG_002`、`MIG_010`、`RATE_LIMITED`、`NOT_FOUND`、`INTERNAL`。\n\n"+
		"### 3.5 非错误码章节\n\n"+
		"此处提到的 `FAKE_999` 不应被扫描。\n")
	mustWriteJSON(f.t, f.metaPath, standardMeta())
}

func standardMeta() map[string]any {
	meta := make(map[string]any, len(standardCodes))
	for _, code := range standardCodes {
		meta[code] = map[string]any{
			"meaning":    map[string]string{"zh": "含义-" + code, "en": "Meaning of " + code},
			"trigger":    map[string]string{"zh": "触发-" + code, "en": "Trigger of " + code},
			"suggestion": map[string]string{"zh": "建议-" + code, "en": "Suggestion for " + code},
		}
	}
	meta["AUTH_001"].(map[string]any)["relatedInterfaces"] = []string{"GET /panel/menu/list"}
	return meta
}

func readCatalog(t *testing.T, f *fixture) *catalog {
	t.Helper()
	cat, diags := loadCatalog(f.outPath)
	if len(diags) > 0 {
		t.Fatalf("loadCatalog diagnostics: %+v", diags)
	}
	return cat
}

func writeCatalog(t *testing.T, f *fixture, cat *catalog) {
	t.Helper()
	data, err := marshalCatalog(cat)
	if err != nil {
		t.Fatalf("marshalCatalog: %v", err)
	}
	mustWrite(t, f.outPath, string(data))
}

func TestExportHappyPathAndDeterminism(t *testing.T) {
	f := newFixture(t)
	f.standard()

	code, stdout, stderr := f.run(nil, f.exportArgs())
	if code != exitOK {
		t.Fatalf("export exit=%d stderr=%s", code, stderr)
	}
	if !strings.Contains(stdout, "helpgen: ok (10 error codes, 4 families)") {
		t.Fatalf("stdout = %q", stdout)
	}
	data, err := os.ReadFile(f.outPath)
	if err != nil {
		t.Fatalf("read out: %v", err)
	}
	if bytes.Contains(data, []byte("\r")) {
		t.Fatalf("output must use LF line endings")
	}
	if !bytes.HasPrefix(data, []byte("{\n  \"schemaVersion\": 1,\n")) || !bytes.HasSuffix(data, []byte("}\n")) {
		t.Fatalf("unexpected output framing: %q", string(data))
	}
	if !strings.Contains(string(data), `"relatedInterfaces": []`) {
		t.Fatalf("entries without relatedInterfaces must serialize [] (not null)")
	}
	for _, excluded := range []string{"TEST_ABC", "TEST_001", "TEST_XYZ", "FAKE_999"} {
		if strings.Contains(string(data), excluded) {
			t.Fatalf("catalog must not contain %s", excluded)
		}
	}

	cat := readCatalog(t, f)
	if cat.SchemaVersion != 1 || cat.Total != 10 || len(cat.Entries) != 10 {
		t.Fatalf("catalog header = %+v", cat)
	}
	wantOrder := []string{"AUTH_001", "AUTH_002", "K8S_001", "K8S_004", "MIG_001", "MIG_002", "MIG_010", "RATE_LIMITED", "NOT_FOUND", "INTERNAL"}
	gotOrder := make([]string, 0, len(cat.Entries))
	for i, entry := range cat.Entries {
		gotOrder = append(gotOrder, entry.Code)
		if entry.Order != i+1 {
			t.Fatalf("entry %s order=%d want %d", entry.Code, entry.Order, i+1)
		}
	}
	if !slices.Equal(gotOrder, wantOrder) {
		t.Fatalf("entry order = %v, want %v", gotOrder, wantOrder)
	}
	if !slices.Equal(cat.Families, []string{"AUTH", "K8S", "MIG", "COMMON"}) {
		t.Fatalf("families = %v", cat.Families)
	}
	byCode := make(map[string]catalogEntry, len(cat.Entries))
	for _, entry := range cat.Entries {
		byCode[entry.Code] = entry
	}
	auth := byCode["AUTH_001"]
	if auth.Family != "AUTH" || auth.Module != "account-auth" ||
		auth.MessageZh != "未登录" || auth.MessageEn != "Not signed in" ||
		auth.MeaningZh != "含义-AUTH_001" || auth.MeaningEn != "Meaning of AUTH_001" ||
		auth.TriggerZh != "触发-AUTH_001" || auth.TriggerEn != "Trigger of AUTH_001" ||
		auth.SuggestionZh != "建议-AUTH_001" || auth.SuggestionEn != "Suggestion for AUTH_001" ||
		!slices.Equal(auth.RelatedInterfaces, []string{"GET /panel/menu/list"}) {
		t.Fatalf("AUTH_001 = %+v", auth)
	}
	if k8s := byCode["K8S_004"]; k8s.Family != "K8S" || k8s.Module != "k8s-mgmt" || k8s.MessageZh != "参数不合法" || k8s.MessageEn != "Invalid parameters" {
		t.Fatalf("K8S_004 = %+v", k8s)
	}
	if rl := byCode["RATE_LIMITED"]; rl.Family != "COMMON" || rl.Module != "panel-core" {
		t.Fatalf("RATE_LIMITED = %+v", rl)
	}
	if nf := byCode["NOT_FOUND"]; nf.Family != "COMMON" || nf.Module != "common" {
		t.Fatalf("NOT_FOUND = %+v", nf)
	}
	if in := byCode["INTERNAL"]; in.Family != "COMMON" || in.Module != "common" {
		t.Fatalf("INTERNAL = %+v", in)
	}
	if mig := byCode["MIG_001"]; mig.RelatedInterfaces == nil || len(mig.RelatedInterfaces) != 0 {
		t.Fatalf("MIG_001 relatedInterfaces = %#v, want non-nil empty slice", mig.RelatedInterfaces)
	}

	// 确定性：重复导出字节完全一致。
	code, stdout, stderr = f.run(nil, f.exportArgs())
	if code != exitOK {
		t.Fatalf("re-export exit=%d stderr=%s", code, stderr)
	}
	again, err := os.ReadFile(f.outPath)
	if err != nil {
		t.Fatalf("read out again: %v", err)
	}
	if !bytes.Equal(data, again) {
		t.Fatalf("export must be deterministic")
	}

	// check 通过且不写任何文件。
	code, stdout, stderr = f.run(nil, f.checkArgs())
	if code != exitOK {
		t.Fatalf("check exit=%d stderr=%s", code, stderr)
	}
	if !strings.Contains(stdout, "helpgen: ok (10 error codes, 4 families)") {
		t.Fatalf("check stdout = %q", stdout)
	}
	after, err := os.ReadFile(f.outPath)
	if err != nil {
		t.Fatalf("read out after check: %v", err)
	}
	if !bytes.Equal(data, after) {
		t.Fatalf("check must not modify the committed catalog")
	}
	entries, err := os.ReadDir(filepath.Dir(f.outPath))
	if err != nil {
		t.Fatalf("read out dir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "error-codes.json" {
		t.Fatalf("unexpected files in out dir: %v", entries)
	}
}

func TestCatalogOrderingAndModuleMapping(t *testing.T) {
	f := newFixture(t)
	f.write("backend/internal/errcode/order.go", `package errcode

var (
	ErrPanel010    = New("PANEL_010", "面板错误十", "Panel error ten")
	ErrQD005       = New("QD_005", "一键部署错误", "Quick deploy error")
	ErrMig001      = New("MIG_001", "迁移错误", "Migration error")
	ErrAuth003     = New("AUTH_003", "认证错误", "Auth error")
	ErrDK033       = New("DK_033", "容器错误", "Docker error")
	ErrRateLimited = New("RATE_LIMITED", "限流", "Rate limited")
	ErrNotFound    = New("NOT_FOUND", "不存在", "Not found")
	ErrApp001      = New("APP_001", "应用错误", "App error")
	ErrPanel002    = New("PANEL_002", "面板错误二", "Panel error two")
	ErrInternal    = New("INTERNAL", "内部错误", "Internal error")
)
`)
	codes := []string{"PANEL_010", "QD_005", "MIG_001", "AUTH_003", "DK_033", "RATE_LIMITED", "NOT_FOUND", "APP_001", "PANEL_002", "INTERNAL"}
	f.write("api/api-order.md", "# 排序示例\n\n### 3.4 错误码\n\n"+strings.Join(codes, " ")+"\n\n### 3.5 其它\n")
	meta := make(map[string]any, len(codes))
	for _, c := range codes {
		meta[c] = map[string]any{
			"meaning":    map[string]string{"zh": "义-" + c, "en": "Meaning-" + c},
			"trigger":    map[string]string{"zh": "因-" + c, "en": "Trigger-" + c},
			"suggestion": map[string]string{"zh": "荐-" + c, "en": "Suggestion-" + c},
		}
	}
	mustWriteJSON(t, f.metaPath, meta)

	code, stdout, stderr := f.run(nil, f.exportArgs())
	if code != exitOK {
		t.Fatalf("export exit=%d stderr=%s", code, stderr)
	}
	if !strings.Contains(stdout, "helpgen: ok (10 error codes, 7 families)") {
		t.Fatalf("stdout = %q", stdout)
	}
	cat := readCatalog(t, f)
	wantCodes := []string{"AUTH_003", "APP_001", "DK_033", "PANEL_002", "PANEL_010", "QD_005", "MIG_001", "RATE_LIMITED", "NOT_FOUND", "INTERNAL"}
	gotCodes := make([]string, 0, len(cat.Entries))
	for _, entry := range cat.Entries {
		gotCodes = append(gotCodes, entry.Code)
	}
	if !slices.Equal(gotCodes, wantCodes) {
		t.Fatalf("order = %v, want %v", gotCodes, wantCodes)
	}
	wantFamilies := []string{"AUTH", "APP", "DK", "PANEL", "QD", "MIG", "COMMON"}
	if !slices.Equal(cat.Families, wantFamilies) {
		t.Fatalf("families = %v, want %v", cat.Families, wantFamilies)
	}
	wantModules := map[string]string{
		"AUTH_003": "account-auth", "APP_001": "app-mgmt", "DK_033": "docker-mgmt",
		"PANEL_002": "panel-core", "PANEL_010": "panel-core", "QD_005": "app-mgmt",
		"MIG_001": "migration", "RATE_LIMITED": "panel-core", "NOT_FOUND": "common", "INTERNAL": "common",
	}
	for _, entry := range cat.Entries {
		if want := wantModules[entry.Code]; entry.Module != want {
			t.Fatalf("%s module = %q, want %q", entry.Code, entry.Module, want)
		}
	}
}

func TestDuplicateDefinitionConflictPreservesExistingOutput(t *testing.T) {
	f := newFixture(t)
	f.standard()
	mustWrite(t, f.outPath, "keep-me\n")
	f.write("backend/internal/api/k8smgmt/conflict.go", `package k8smgmt

import "github.com/dougong/dougong/backend/internal/errcode"

var errConflict = errcode.New("K8S_004", "参数不合法", "Different English")
`)

	code, _, stderr := f.run(nil, f.exportArgs())
	if code != exitFail {
		t.Fatalf("export exit=%d, want %d; stderr=%s", code, exitFail, stderr)
	}
	for _, want := range []string{"duplicate-conflict", "K8S_004", "先定义于"} {
		if !strings.Contains(stderr, want) {
			t.Fatalf("stderr missing %q:\n%s", want, stderr)
		}
	}
	data, err := os.ReadFile(f.outPath)
	if err != nil {
		t.Fatalf("read out: %v", err)
	}
	if string(data) != "keep-me\n" {
		t.Fatalf("failed export must not overwrite existing file, got %q", string(data))
	}
	entries, err := os.ReadDir(filepath.Dir(f.outPath))
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "error-codes.json" {
		t.Fatalf("temp files left behind: %v", entries)
	}
}

func TestDefinitionValidationFailures(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{
			name: "missing English argument",
			src: `package errcode

var bad = New("AUTH_003", "中文")
`,
			want: []string{"error-code-def", "3 个字符串字面量参数"},
		},
		{
			name: "non-literal argument",
			src: `package errcode

const code = "AUTH_003"

var bad = New(code, "中文", "English")
`,
			want: []string{"error-code-def", "不是字符串字面量"},
		},
		{
			name: "empty English message",
			src: `package errcode

var bad = New("AUTH_003", "中文", "")
`,
			want: []string{"error-code-def", "缺少英文固定文案"},
		},
		{
			name: "empty Chinese message",
			src: `package errcode

var bad = New("AUTH_003", "", "English")
`,
			want: []string{"error-code-def", "中文固定文案为空"},
		},
		{
			name: "English message contains Han",
			src: `package errcode

var bad = New("AUTH_003", "中文", "English 中文")
`,
			want: []string{"error-code-def", "不得含汉字"},
		},
		{
			name: "invalid code format",
			src: `package errcode

var bad = New("bad_code", "中文", "English")
`,
			want: []string{"error-code-def", "格式非法"},
		},
		{
			name: "unknown family",
			src: `package errcode

var bad = New("ZZZ_001", "中文", "English")
`,
			want: []string{"error-code-def", "未知码族"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			f.standard()
			f.write("backend/internal/errcode/bad.go", tt.src)
			code, _, stderr := f.run(nil, f.exportArgs())
			if code != exitFail {
				t.Fatalf("export exit=%d, want %d; stderr=%s", code, exitFail, stderr)
			}
			for _, want := range tt.want {
				if !strings.Contains(stderr, want) {
					t.Fatalf("stderr missing %q:\n%s", want, stderr)
				}
			}
			if _, err := os.Stat(f.outPath); !os.IsNotExist(err) {
				t.Fatalf("failed export must not create output file, stat err=%v", err)
			}
		})
	}
}

func TestMetaValidationFailures(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(map[string]any)
		raw    string
		remove bool
		want   []string
	}{
		{
			name:   "missing meta file",
			remove: true,
			want:   []string{"meta-missing", "缺少错误码释义元数据文件"},
		},
		{
			name:   "missing entry",
			mutate: func(m map[string]any) { delete(m, "AUTH_002") },
			want:   []string{"meta-missing", "AUTH_002"},
		},
		{
			name:   "extra old name",
			mutate: func(m map[string]any) { m["OLD_001"] = map[string]any{} },
			want:   []string{"meta-extra", "OLD_001"},
		},
		{
			name: "missing meaning field",
			mutate: func(m map[string]any) {
				delete(m["AUTH_002"].(map[string]any), "meaning")
			},
			want: []string{"meta-field", "缺少字段 meaning"},
		},
		{
			name: "empty meaning.en",
			mutate: func(m map[string]any) {
				m["AUTH_002"].(map[string]any)["meaning"] = map[string]string{"zh": "含义", "en": "   "}
			},
			want: []string{"meta-value", "meaning.en"},
		},
		{
			name: "empty trigger.zh",
			mutate: func(m map[string]any) {
				m["AUTH_002"].(map[string]any)["trigger"] = map[string]string{"zh": "", "en": "Trigger"}
			},
			want: []string{"meta-value", "trigger.zh"},
		},
		{
			name: "missing suggestion.en",
			mutate: func(m map[string]any) {
				m["AUTH_002"].(map[string]any)["suggestion"] = map[string]string{"zh": "建议"}
			},
			want: []string{"meta-value", "suggestion.en"},
		},
		{
			name: "extra top-level field messageZh",
			mutate: func(m map[string]any) {
				m["AUTH_002"].(map[string]any)["messageZh"] = "手抄文案"
			},
			want: []string{"meta-extra-field", "messageZh"},
		},
		{
			name: "extra nested field",
			mutate: func(m map[string]any) {
				m["AUTH_002"].(map[string]any)["meaning"] = map[string]string{"zh": "含义", "en": "Meaning", "fr": "Sens"}
			},
			want: []string{"meta-extra-field", "fr"},
		},
		{
			name: "relatedInterfaces wrong type",
			mutate: func(m map[string]any) {
				m["AUTH_002"].(map[string]any)["relatedInterfaces"] = "GET /panel/menu/list"
			},
			want: []string{"meta-value", "relatedInterfaces"},
		},
		{
			name: "relatedInterfaces null element",
			mutate: func(m map[string]any) {
				m["AUTH_002"].(map[string]any)["relatedInterfaces"] = []any{"GET /x", nil}
			},
			want: []string{"meta-value", "relatedInterfaces[1]"},
		},
		{
			name: "invalid JSON",
			raw:  "{not json",
			want: []string{"meta-parse"},
		},
		{
			name: "non-object JSON",
			raw:  "[]",
			want: []string{"meta-parse"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			f.standard()
			switch {
			case tt.remove:
				if err := os.Remove(f.metaPath); err != nil {
					t.Fatalf("remove meta: %v", err)
				}
			case tt.raw != "":
				mustWrite(t, f.metaPath, tt.raw)
			default:
				meta := standardMeta()
				tt.mutate(meta)
				mustWriteJSON(t, f.metaPath, meta)
			}
			code, _, stderr := f.run(nil, f.exportArgs())
			if code != exitFail {
				t.Fatalf("export exit=%d, want %d; stderr=%s", code, exitFail, stderr)
			}
			for _, want := range tt.want {
				if !strings.Contains(stderr, want) {
					t.Fatalf("stderr missing %q:\n%s", want, stderr)
				}
			}
		})
	}
}

func TestMetaRelatedInterfacesNullIsEmptyArray(t *testing.T) {
	f := newFixture(t)
	f.standard()
	meta := standardMeta()
	meta["AUTH_002"].(map[string]any)["relatedInterfaces"] = nil
	mustWriteJSON(t, f.metaPath, meta)

	code, _, stderr := f.run(nil, f.exportArgs())
	if code != exitOK {
		t.Fatalf("export exit=%d stderr=%s", code, stderr)
	}
	cat := readCatalog(t, f)
	for _, entry := range cat.Entries {
		if entry.Code == "AUTH_002" && (entry.RelatedInterfaces == nil || len(entry.RelatedInterfaces) != 0) {
			t.Fatalf("AUTH_002 relatedInterfaces = %#v, want empty array", entry.RelatedInterfaces)
		}
	}
}

func TestAPIExemptionAndCoverageChecks(t *testing.T) {
	// 标准 API 文档漏掉 MIG_002（仅 §3.5 出现），并带一个 §3.5 的无关符号。
	apiMissingMig002 := "# 示例接口\n\n### 3.4 公共规范\n\n" +
		"错误码：`AUTH_001`、`AUTH_002`、`K8S_001`、`K8S_004`、`MIG_001`、`MIG_010`、`RATE_LIMITED`、`NOT_FOUND`、`INTERNAL`。\n\n" +
		"### 3.5 非错误码章节\n\n`FAKE_999` `MIG_002`\n"

	t.Run("coverage missing without exemption", func(t *testing.T) {
		f := newFixture(t)
		f.standard()
		f.write("api/api-demo.md", apiMissingMig002)
		code, _, stderr := f.run(nil, f.exportArgs())
		if code != exitFail {
			t.Fatalf("export exit=%d, want %d; stderr=%s", code, exitFail, stderr)
		}
		if !strings.Contains(stderr, "coverage-missing") || !strings.Contains(stderr, "MIG_002") {
			t.Fatalf("stderr = %s", stderr)
		}
	})

	t.Run("coverage satisfied by exemption", func(t *testing.T) {
		f := newFixture(t)
		f.standard()
		f.write("api/api-demo.md", apiMissingMig002)
		mustWriteJSON(t, f.exemptPath, map[string]any{
			"codes": []map[string]string{{"code": "MIG_002", "reason": "仅在增量章节登记"}},
		})
		code, _, stderr := f.run(nil, f.exportArgs())
		if code != exitOK {
			t.Fatalf("export exit=%d stderr=%s", code, stderr)
		}
	})

	exemptionCases := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "unknown code in exemption",
			body: `{"codes":[{"code":"NOPE_001","reason":"无此码"}]}`,
			want: []string{"exemptions-unknown", "NOPE_001"},
		},
		{
			name: "empty reason",
			body: `{"codes":[{"code":"MIG_002","reason":"   "}]}`,
			want: []string{"exemptions-empty-reason", "MIG_002"},
		},
		{
			name: "duplicate code",
			body: `{"codes":[{"code":"MIG_002","reason":"a"},{"code":"MIG_002","reason":"b"}]}`,
			want: []string{"exemptions-dup", "MIG_002"},
		},
		{
			name: "extra field in item",
			body: `{"codes":[{"code":"MIG_002","reason":"a","note":"x"}]}`,
			want: []string{"exemptions-field", "note"},
		},
		{
			name: "unknown top-level field",
			body: `{"codes":[],"extra":true}`,
			want: []string{"exemptions-field", "extra"},
		},
		{
			name: "invalid JSON",
			body: `{"codes":`,
			want: []string{"exemptions-parse"},
		},
	}
	for _, tt := range exemptionCases {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			f.standard()
			f.write("api/api-demo.md", apiMissingMig002)
			mustWrite(t, f.exemptPath, tt.body)
			code, _, stderr := f.run(nil, f.exportArgs())
			if code != exitFail {
				t.Fatalf("export exit=%d, want %d; stderr=%s", code, exitFail, stderr)
			}
			for _, want := range tt.want {
				if !strings.Contains(stderr, want) {
					t.Fatalf("stderr missing %q:\n%s", want, stderr)
				}
			}
		})
	}

	t.Run("api doc unknown code", func(t *testing.T) {
		f := newFixture(t)
		f.standard()
		f.write("api/api-demo.md", "# 示例\n\n### 3.4 公共规范\n\n"+
			"`AUTH_001` `AUTH_002` `K8S_001` `K8S_004` `MIG_001` `MIG_002` `MIG_010` `RATE_LIMITED` `NOT_FOUND` `INTERNAL` `AUTH_999`\n")
		code, _, stderr := f.run(nil, f.exportArgs())
		if code != exitFail {
			t.Fatalf("export exit=%d, want %d; stderr=%s", code, exitFail, stderr)
		}
		if !strings.Contains(stderr, "api-unknown-code") || !strings.Contains(stderr, "AUTH_999") {
			t.Fatalf("stderr = %s", stderr)
		}
	})

	t.Run("api doc missing section 3.4", func(t *testing.T) {
		f := newFixture(t)
		f.standard()
		f.write("api/api-no-section.md", "# 无错误码章节\n\n### 3.5 其它\n")
		code, _, stderr := f.run(nil, f.exportArgs())
		if code != exitFail {
			t.Fatalf("export exit=%d, want %d; stderr=%s", code, exitFail, stderr)
		}
		if !strings.Contains(stderr, "api-doc-section") || !strings.Contains(stderr, "api-no-section.md") {
			t.Fatalf("stderr = %s", stderr)
		}
	})

	t.Run("empty api dir", func(t *testing.T) {
		f := newFixture(t)
		f.standard()
		if err := os.RemoveAll(f.apiDir); err != nil {
			t.Fatalf("remove api dir: %v", err)
		}
		if err := os.MkdirAll(f.apiDir, 0o755); err != nil {
			t.Fatalf("mkdir api dir: %v", err)
		}
		code, _, stderr := f.run(nil, f.exportArgs())
		if code != exitFail {
			t.Fatalf("export exit=%d, want %d; stderr=%s", code, exitFail, stderr)
		}
		if !strings.Contains(stderr, "api-doc-empty") {
			t.Fatalf("stderr = %s", stderr)
		}
	})

	t.Run("missing api dir", func(t *testing.T) {
		f := newFixture(t)
		f.standard()
		if err := os.RemoveAll(f.apiDir); err != nil {
			t.Fatalf("remove api dir: %v", err)
		}
		code, _, stderr := f.run(nil, f.exportArgs())
		if code != exitFail {
			t.Fatalf("export exit=%d, want %d; stderr=%s", code, exitFail, stderr)
		}
		if !strings.Contains(stderr, "api-doc-read") {
			t.Fatalf("stderr = %s", stderr)
		}
	})
}

func TestCheckModeDetectsDifferences(t *testing.T) {
	setup := func(t *testing.T) *fixture {
		t.Helper()
		f := newFixture(t)
		f.standard()
		code, _, stderr := f.run(nil, f.exportArgs())
		if code != exitOK {
			t.Fatalf("export exit=%d stderr=%s", code, stderr)
		}
		return f
	}
	expectCheckFail := func(t *testing.T, f *fixture, want ...string) string {
		t.Helper()
		code, stdout, stderr := f.run(nil, f.checkArgs())
		if code != exitFail {
			t.Fatalf("check exit=%d, want %d; stdout=%q stderr=%s", code, exitFail, stdout, stderr)
		}
		for _, w := range want {
			if !strings.Contains(stderr, w) {
				t.Fatalf("stderr missing %q:\n%s", w, stderr)
			}
		}
		return stderr
	}

	t.Run("committed meaning differs and file untouched", func(t *testing.T) {
		f := setup(t)
		cat := readCatalog(t, f)
		for i := range cat.Entries {
			if cat.Entries[i].Code == "AUTH_001" {
				cat.Entries[i].MeaningZh = "被改写的释义"
			}
		}
		writeCatalog(t, f, cat)
		before, err := os.ReadFile(f.outPath)
		if err != nil {
			t.Fatalf("read out: %v", err)
		}
		expectCheckFail(t, f, "catalog-mismatch", "meaningZh", "AUTH_001")
		after, err := os.ReadFile(f.outPath)
		if err != nil {
			t.Fatalf("read out after check: %v", err)
		}
		if !bytes.Equal(before, after) {
			t.Fatalf("check must be read-only")
		}
	})

	t.Run("entry order differs", func(t *testing.T) {
		f := setup(t)
		cat := readCatalog(t, f)
		cat.Entries[0], cat.Entries[1] = cat.Entries[1], cat.Entries[0]
		writeCatalog(t, f, cat)
		expectCheckFail(t, f, "catalog-order", "entries[0]")
	})

	t.Run("missing entry", func(t *testing.T) {
		f := setup(t)
		cat := readCatalog(t, f)
		cat.Entries = cat.Entries[1:]
		cat.Total = len(cat.Entries)
		writeCatalog(t, f, cat)
		expectCheckFail(t, f, "缺少条目", "AUTH_001")
	})

	t.Run("extra entry", func(t *testing.T) {
		f := setup(t)
		cat := readCatalog(t, f)
		extra := cat.Entries[0]
		extra.Code = "ZZZ_999"
		extra.Order = len(cat.Entries) + 1
		cat.Entries = append(cat.Entries, extra)
		cat.Total = len(cat.Entries)
		writeCatalog(t, f, cat)
		expectCheckFail(t, f, "多余条目", "ZZZ_999")
	})

	t.Run("families differ", func(t *testing.T) {
		f := setup(t)
		cat := readCatalog(t, f)
		cat.Families = []string{"AUTH"}
		writeCatalog(t, f, cat)
		expectCheckFail(t, f, "families")
	})

	t.Run("total differs", func(t *testing.T) {
		f := setup(t)
		cat := readCatalog(t, f)
		cat.Total = 11
		writeCatalog(t, f, cat)
		expectCheckFail(t, f, "total")
	})

	t.Run("schemaVersion differs", func(t *testing.T) {
		f := setup(t)
		cat := readCatalog(t, f)
		cat.SchemaVersion = 2
		writeCatalog(t, f, cat)
		expectCheckFail(t, f, "schemaVersion")
	})

	t.Run("unknown field in committed file", func(t *testing.T) {
		f := setup(t)
		data, err := os.ReadFile(f.outPath)
		if err != nil {
			t.Fatalf("read out: %v", err)
		}
		patched := strings.Replace(string(data),
			`"schemaVersion": 1,`,
			"\"schemaVersion\": 1,\n  \"extraField\": true,", 1)
		if patched == string(data) {
			t.Fatalf("fixture patch did not apply")
		}
		mustWrite(t, f.outPath, patched)
		expectCheckFail(t, f, "catalog-parse")
	})

	t.Run("invalid JSON in committed file", func(t *testing.T) {
		f := setup(t)
		mustWrite(t, f.outPath, "{oops")
		expectCheckFail(t, f, "catalog-parse")
	})

	t.Run("missing committed file", func(t *testing.T) {
		f := setup(t)
		if err := os.Remove(f.outPath); err != nil {
			t.Fatalf("remove out: %v", err)
		}
		expectCheckFail(t, f, "catalog-missing")
	})

	t.Run("meta changed without re-export", func(t *testing.T) {
		f := setup(t)
		meta := standardMeta()
		meta["AUTH_001"].(map[string]any)["meaning"] = map[string]string{"zh": "新含义", "en": "New meaning"}
		mustWriteJSON(t, f.metaPath, meta)
		expectCheckFail(t, f, "catalog-mismatch", "meaningZh", "AUTH_001")
	})
}

func TestMissingBackendDirDoesNotCascade(t *testing.T) {
	f := newFixture(t)
	f.standard()
	if err := os.RemoveAll(f.backendDir); err != nil {
		t.Fatalf("remove backend dir: %v", err)
	}
	registry := func() []registryEntry {
		return []registryEntry{{Symbol: "AUTH_001", MessageZh: "未登录", MessageEn: "Not signed in"}}
	}
	code, _, stderr := f.run(registry, f.exportArgs())
	if code != exitFail {
		t.Fatalf("export exit=%d, want %d; stderr=%s", code, exitFail, stderr)
	}
	if !strings.Contains(stderr, "scan-read") {
		t.Fatalf("stderr missing scan-read:\n%s", stderr)
	}
	for _, unwanted := range []string{"registry-mismatch", "api-unknown-code", "coverage-missing"} {
		if strings.Contains(stderr, unwanted) {
			t.Fatalf("stderr should not cascade %q when backend dir is missing:\n%s", unwanted, stderr)
		}
	}
	if lines := strings.Count(strings.TrimSpace(stderr), "\n"); lines != 0 {
		t.Fatalf("expected a single diagnostic line, got:\n%s", stderr)
	}
}

func TestRegistryCrossCheck(t *testing.T) {
	t.Run("registry covered", func(t *testing.T) {
		f := newFixture(t)
		f.standard()
		registry := func() []registryEntry {
			return []registryEntry{
				{Symbol: "AUTH_001", MessageZh: "未登录", MessageEn: "Not signed in"},
				{Symbol: "K8S_004", MessageZh: "参数不合法", MessageEn: "Invalid parameters"},
			}
		}
		code, _, stderr := f.run(registry, f.exportArgs())
		if code != exitOK {
			t.Fatalf("export exit=%d stderr=%s", code, stderr)
		}
	})

	t.Run("registry sentinel missing from scan", func(t *testing.T) {
		f := newFixture(t)
		f.standard()
		registry := func() []registryEntry {
			return []registryEntry{{Symbol: "AUTH_999", MessageZh: "未定义", MessageEn: "Undefined"}}
		}
		code, _, stderr := f.run(registry, f.exportArgs())
		if code != exitFail {
			t.Fatalf("export exit=%d, want %d; stderr=%s", code, exitFail, stderr)
		}
		if !strings.Contains(stderr, "registry-mismatch") || !strings.Contains(stderr, "AUTH_999") {
			t.Fatalf("stderr = %s", stderr)
		}
	})

	t.Run("registry message mismatch", func(t *testing.T) {
		f := newFixture(t)
		f.standard()
		registry := func() []registryEntry {
			return []registryEntry{{Symbol: "AUTH_001", MessageZh: "未登录", MessageEn: "Wrong English"}}
		}
		code, _, stderr := f.run(registry, f.exportArgs())
		if code != exitFail {
			t.Fatalf("export exit=%d, want %d; stderr=%s", code, exitFail, stderr)
		}
		if !strings.Contains(stderr, "registry-mismatch") || !strings.Contains(stderr, "AUTH_001") {
			t.Fatalf("stderr = %s", stderr)
		}
	})
}

func TestUsageAndExitCodes(t *testing.T) {
	f := newFixture(t)
	f.standard()

	cases := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{name: "no args", args: nil, wantCode: exitUsage, wantErr: "helpgen"},
		{name: "unknown subcommand", args: []string{"frobnicate"}, wantCode: exitUsage, wantErr: "未知子命令"},
		{name: "help", args: []string{"help"}, wantCode: exitOK, wantOut: "用法"},
		{name: "flag help", args: []string{"--help"}, wantCode: exitOK, wantOut: "用法"},
		{name: "export unknown flag", args: []string{"export", "-nope"}, wantCode: exitUsage, wantErr: "flag provided but not defined"},
		{name: "check rejects out flag", args: []string{"check", "-out", f.outPath}, wantCode: exitUsage, wantErr: "flag provided but not defined"},
		{name: "export positional arg", args: append(f.exportArgs(), "extra"), wantCode: exitUsage, wantErr: "多余的参数"},
		{
			name:     "empty out path",
			args:     []string{"export", "-out=", "-meta", f.metaPath, "-exempt", f.exemptPath, "-api-dir", f.apiDir, "-backend-dir", f.backendDir},
			wantCode: exitUsage,
			wantErr:  "不能为空",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := f.run(nil, tc.args)
			if code != tc.wantCode {
				t.Fatalf("exit=%d, want %d; stdout=%q stderr=%q", code, tc.wantCode, stdout, stderr)
			}
			if tc.wantOut != "" && !strings.Contains(stdout, tc.wantOut) {
				t.Fatalf("stdout missing %q: %q", tc.wantOut, stdout)
			}
			if tc.wantErr != "" && !strings.Contains(stderr, tc.wantErr) {
				t.Fatalf("stderr missing %q: %q", tc.wantErr, stderr)
			}
		})
	}
}

func formatDiags(diags []diagnostic) string {
	var b strings.Builder
	for _, d := range diags {
		line := d.line
		if line < 1 {
			line = 1
		}
		fmt.Fprintf(&b, "%s:%d: %s: %s\n", d.file, line, d.rule, d.msg)
	}
	return b.String()
}

func repoRoot(t *testing.T) string {
	t.Helper()
	isRoot := func(dir string) bool {
		st, err := os.Stat(filepath.Join(dir, "backend"))
		if err != nil || !st.IsDir() {
			return false
		}
		_, err = os.Stat(filepath.Join(dir, "go.mod"))
		return err == nil
	}
	if _, file, _, ok := runtime.Caller(0); ok {
		root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
		if isRoot(root) {
			return root
		}
	}
	// 交叉编译后在别的系统执行（如 scripts/test-linux.sh 的 WSL 运行）时，
	// runtime.Caller 记录的是编译机路径，改从当前工作目录（包目录）向上找仓库根。
	if wd, err := os.Getwd(); err == nil {
		for dir := wd; ; dir = filepath.Dir(dir) {
			if isRoot(dir) {
				return dir
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
		}
	}
	t.Fatalf("无法定位仓库根目录（backend 目录 / go.mod 均未找到）")
	return ""
}

// TestRepoDefinitionScan 对当前仓库源码执行定义扫描与运行时注册表交叉核对
// （不依赖 docs/help 内容源，防止注册表与 AST 扫描漂移）。
func TestRepoDefinitionScan(t *testing.T) {
	root := repoRoot(t)
	backendDir := filepath.Join(root, "backend")
	defs, diags := scanDefinitions(backendDir)
	if len(diags) > 0 {
		t.Fatalf("scanDefinitions diagnostics:\n%s", formatDiags(diags))
	}
	if len(defs) == 0 {
		t.Fatalf("未在 %s 扫描到任何错误码定义", backendDir)
	}
	if regDiags := checkRegistry(defs, defaultRegistry(), backendDir); len(regDiags) > 0 {
		t.Fatalf("registry cross-check diagnostics:\n%s", formatDiags(regDiags))
	}
}

// TestRepoCatalogCheck 是 CI 门禁：对当前仓库执行 helpgen check。
// docs/help/error-codes/meta.json 与 docs/help/generated/error-codes.json 由
// 内容阶段/导出命令产出；两者尚未落盘时跳过（不伪造通过），内容就绪后自动生效。
func TestRepoCatalogCheck(t *testing.T) {
	root := repoRoot(t)
	meta := filepath.Join(root, "docs", "help", "error-codes", "meta.json")
	generated := filepath.Join(root, "docs", "help", "generated", "error-codes.json")
	for _, path := range []string{meta, generated} {
		if _, err := os.Stat(path); err != nil {
			t.Skipf("跳过仓库错误码目录核对：%s 尚未就绪（%v）；内容阶段补齐 meta.json 后执行 go run ./backend/cmd/helpgen export 并复跑本测试", path, err)
		}
	}
	args := []string{
		"check",
		"-in", generated,
		"-meta", meta,
		"-exempt", filepath.Join(root, "docs", "help", "error-codes", "exemptions.json"),
		"-api-dir", filepath.Join(root, "profiles", "dougong-panel", "workspace", "02-detailed", "api"),
		"-backend-dir", filepath.Join(root, "backend"),
	}
	var stdout, stderr bytes.Buffer
	if code := runWithRegistry(args, &stdout, &stderr, defaultRegistry); code != exitOK {
		t.Fatalf("helpgen check exit=%d stdout=%q\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "helpgen: ok (") {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}
}
