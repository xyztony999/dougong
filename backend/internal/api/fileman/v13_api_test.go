package fileman

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	filemansvc "github.com/dougong/dougong/backend/internal/service/fileman"
)

func TestV13SearchResolveVersionQuotaOverHTTP(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)

	root := app.root
	sub := filepath.Join(root, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, "note.txt")
	if err := os.WriteFile(p, []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "note2.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 搜索（两角色查看类）。
	env := app.doJSON(t, admin, "GET", "/files/entry/search?path="+url.QueryEscape(root)+"&q=NOTE", nil)
	wantCode(t, env, "0")
	var search struct {
		Path      string `json:"path"`
		Q         string `json:"q"`
		Recursive bool   `json:"recursive"`
		Items     []struct {
			Name string `json:"name"`
			Path string `json:"path"`
		} `json:"items"`
		Total        int  `json:"total"`
		Truncated    bool `json:"truncated"`
		ScannedCount int  `json:"scannedCount"`
	}
	if err := json.Unmarshal(env.Data, &search); err != nil {
		t.Fatalf("search data: %v", err)
	}
	if search.Q != "NOTE" || !search.Recursive || search.Total != 2 || len(search.Items) != 2 {
		t.Fatalf("search = %+v", search)
	}
	// 非法 recursive → AUTH_012。
	wantCode(t, app.doJSON(t, admin, "GET", "/files/entry/search?path="+url.QueryEscape(root)+"&q=a&recursive=maybe", nil), "AUTH_012")

	// 路径解析。
	env = app.doJSON(t, admin, "GET", "/files/entry/resolve?path="+url.QueryEscape(p), nil)
	wantCode(t, env, "0")
	var resolved struct {
		RequestedPath string  `json:"requestedPath"`
		Path          string  `json:"path"`
		EntryType     string  `json:"entryType"`
		Name          string  `json:"name"`
		ParentPath    *string `json:"parentPath"`
	}
	if err := json.Unmarshal(env.Data, &resolved); err != nil {
		t.Fatal(err)
	}
	if resolved.EntryType != "file" || resolved.Name != "note.txt" || resolved.ParentPath == nil ||
		filepath.Clean(*resolved.ParentPath) != filepath.Clean(root) {
		t.Fatalf("resolve = %+v", resolved)
	}
	wantCode(t, app.doJSON(t, admin, "GET", "/files/entry/resolve?path="+url.QueryEscape(root+string(filepath.Separator)+".."), nil), "FILE_001")

	// 版本历史：保存两次 → 留一版写前内容。
	env = app.doJSON(t, admin, "POST", "/files/entry/content-save", map[string]string{"path": p, "content": "v2"})
	wantCode(t, env, "0")
	var save struct {
		Path            string `json:"path"`
		Size            int64  `json:"size"`
		VersionID       *int64 `json:"versionId"`
		VersionRecorded bool   `json:"versionRecorded"`
	}
	if err := json.Unmarshal(env.Data, &save); err != nil {
		t.Fatal(err)
	}
	if !save.VersionRecorded || save.VersionID == nil {
		t.Fatalf("save = %+v (%s)", save, env.Data)
	}
	vid := *save.VersionID
	wantCode(t, app.doJSON(t, admin, "POST", "/files/entry/content-save", map[string]string{"path": p, "content": "v3"}), "0")

	env = app.doJSON(t, admin, "GET", "/files/version/list?path="+url.QueryEscape(p), nil)
	wantCode(t, env, "0")
	var vlist struct {
		Path  string `json:"path"`
		Items []struct {
			ID           int64  `json:"id"`
			Size         int64  `json:"size"`
			CreatedAt    string `json:"createdAt"`
			OperatorName string `json:"operatorName"`
		} `json:"items"`
		Total     int `json:"total"`
		Retention struct {
			KeepPerFile   int   `json:"keepPerFile"`
			CapacityBytes int64 `json:"capacityBytes"`
			UsedBytes     int64 `json:"usedBytes"`
			VersionCount  int64 `json:"versionCount"`
		} `json:"retention"`
	}
	if err := json.Unmarshal(env.Data, &vlist); err != nil {
		t.Fatal(err)
	}
	if vlist.Total != 2 || vlist.Retention.KeepPerFile != 20 || vlist.Retention.CapacityBytes != 536870912 {
		t.Fatalf("version list = %+v", vlist)
	}
	env = app.doJSON(t, admin, "GET", "/files/version/content?id="+itoa(vid), nil)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"content":"v1"`) || !strings.Contains(string(env.Data), `"binary":false`) {
		t.Fatalf("version content = %s", env.Data)
	}
	env = app.doJSON(t, admin, "POST", "/files/version/restore", map[string]any{"id": vid})
	wantCode(t, env, "0")
	if b, _ := os.ReadFile(p); string(b) != "v1" {
		t.Fatalf("restored content = %q", b)
	}
	env = app.doJSON(t, admin, "GET", "/files/version/setting", nil)
	wantCode(t, env, "0")
	env = app.doJSON(t, admin, "POST", "/files/version/setting-save", map[string]any{
		"keepPerFile": 5, "capacityBytes": 67108864,
	})
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"keepPerFile":5`) || !strings.Contains(string(env.Data), `"prunedCount"`) {
		t.Fatalf("setting save = %s", env.Data)
	}

	// 磁盘配额：创建 → 刷新 → 列表/统计/告警 → 删除。
	qdir := filepath.Join(root, "quota")
	if err := os.MkdirAll(qdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(qdir, "a.bin"), []byte("12345"), 0o644); err != nil {
		t.Fatal(err)
	}
	env = app.doJSON(t, admin, "POST", "/files/quota/create", map[string]any{
		"path": qdir, "limitBytes": filemansvc.QuotaLimitMin,
	})
	wantCode(t, env, "0")
	var qitem struct {
		ID         int64    `json:"id"`
		Path       string   `json:"path"`
		Status     *string  `json:"status"`
		UsedBytes  *int64   `json:"usedBytes"`
		LimitBytes int64    `json:"limitBytes"`
		WarnPct    int      `json:"warnPercent"`
		Enabled    bool     `json:"enabled"`
		Partial    bool     `json:"partial"`
		LastError  *string  `json:"lastError"`
		UsedPct    *float64 `json:"usedPercent"`
	}
	if err := json.Unmarshal(env.Data, &qitem); err != nil {
		t.Fatal(err)
	}
	if qitem.ID == 0 || qitem.Status != nil || qitem.WarnPct != 80 || !qitem.Enabled || qitem.LimitBytes != filemansvc.QuotaLimitMin {
		t.Fatalf("quota create = %+v", qitem)
	}
	// 重复创建 → FILE_020。
	wantCode(t, app.doJSON(t, admin, "POST", "/files/quota/create", map[string]any{
		"path": qdir, "limitBytes": filemansvc.QuotaLimitMin,
	}), "FILE_020")
	env = app.doJSON(t, admin, "POST", "/files/quota/refresh", map[string]any{"id": qitem.ID})
	wantCode(t, env, "0")
	var refresh struct {
		Item struct {
			Status    *string  `json:"status"`
			UsedBytes *int64   `json:"usedBytes"`
			UsedPct   *float64 `json:"usedPercent"`
		} `json:"item"`
		AlertsAdded []any `json:"alertsAdded"`
	}
	if err := json.Unmarshal(env.Data, &refresh); err != nil {
		t.Fatal(err)
	}
	if refresh.Item.Status == nil || *refresh.Item.Status != "ok" || refresh.Item.UsedBytes == nil ||
		*refresh.Item.UsedBytes != 5 || len(refresh.AlertsAdded) != 0 || refresh.Item.UsedPct == nil {
		t.Fatalf("quota refresh = %+v", refresh)
	}
	env = app.doJSON(t, admin, "GET", "/files/quota/usage?path="+url.QueryEscape(qdir), nil)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"usedBytes":5`) || !strings.Contains(string(env.Data), `"fileCount":1`) {
		t.Fatalf("quota usage = %s", env.Data)
	}
	env = app.doJSON(t, admin, "GET", "/files/quota/list", nil)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"totals"`) || !strings.Contains(string(env.Data), `"okCount":1`) {
		t.Fatalf("quota list = %s", env.Data)
	}
	env = app.doJSON(t, admin, "GET", "/files/quota/alert-list", nil)
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"items":[]`) {
		t.Fatalf("quota alert list = %s", env.Data)
	}
	env = app.doJSON(t, admin, "POST", "/files/quota/update", map[string]any{"id": qitem.ID, "warnPercent": 90})
	wantCode(t, env, "0")
	env = app.doJSON(t, admin, "POST", "/files/quota/delete", map[string]any{"id": qitem.ID})
	wantCode(t, env, "0")
	if !strings.Contains(string(env.Data), `"deletedAlerts":0`) {
		t.Fatalf("quota delete = %s", env.Data)
	}
	wantCode(t, app.doJSON(t, admin, "POST", "/files/quota/delete", map[string]any{"id": qitem.ID}), "FILE_019")
	wantCode(t, app.doJSON(t, admin, "GET", "/files/quota/alert-list?limit=999", nil), "AUTH_012")
	wantCode(t, app.doJSON(t, admin, "POST", "/files/version/setting-save", map[string]any{"keepPerFile": 0, "capacityBytes": 67108864}), "AUTH_012")
}

func TestV13PermissionMatrix(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)
	readonly := createReadonlyAndLogin(t, app, admin)
	p := filepath.Join(app.root, "ro.txt")
	if err := os.WriteFile(p, []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	// readonly 可看搜索/解析/配额查看类。
	wantCode(t, app.doJSON(t, readonly, "GET", "/files/entry/search?path="+url.QueryEscape(app.root)+"&q=ro", nil), "0")
	wantCode(t, app.doJSON(t, readonly, "GET", "/files/entry/resolve?path="+url.QueryEscape(p), nil), "0")
	wantCode(t, app.doJSON(t, readonly, "GET", "/files/quota/list", nil), "0")
	wantCode(t, app.doJSON(t, readonly, "GET", "/files/quota/usage?path="+url.QueryEscape(app.root), nil), "0")
	wantCode(t, app.doJSON(t, readonly, "GET", "/files/quota/alert-list", nil), "0")
	// 版本全部接口 admin 专属（readonly AUTH_008）。
	wantCode(t, app.doJSON(t, readonly, "GET", "/files/version/list?path="+url.QueryEscape(p), nil), "AUTH_008")
	wantCode(t, app.doJSON(t, readonly, "GET", "/files/version/content?id=1", nil), "AUTH_008")
	wantCode(t, app.doJSON(t, readonly, "GET", "/files/version/setting", nil), "AUTH_008")
	wantCode(t, app.doJSON(t, readonly, "POST", "/files/version/restore", map[string]any{"id": 1}), "AUTH_008")
	wantCode(t, app.doJSON(t, readonly, "POST", "/files/version/setting-save", map[string]any{"keepPerFile": 10, "capacityBytes": 67108864}), "AUTH_008")
	// 配额写接口 admin 专属。
	wantCode(t, app.doJSON(t, readonly, "POST", "/files/quota/create", map[string]any{"path": app.root, "limitBytes": filemansvc.QuotaLimitMin}), "AUTH_008")
	wantCode(t, app.doJSON(t, readonly, "POST", "/files/quota/refresh", map[string]any{"id": 1}), "AUTH_008")
	wantCode(t, app.doJSON(t, readonly, "POST", "/files/quota/delete", map[string]any{"id": 1}), "AUTH_008")
}

func itoa(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
