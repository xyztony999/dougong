package quickdeploy

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
)

// v1.8 ComposeRunner 扩展方法（apiCompose 测试替身）。
func (f *apiCompose) Pull(_ context.Context, _ dockerx.ComposeProjectFact) error { return nil }

func (f *apiCompose) ConfigCheck(_ context.Context, _ string) (bool, string, error) {
	return true, "", nil
}

func apiEnvelope(t *testing.T, raw string) (any, json.RawMessage) {
	t.Helper()
	var env struct {
		Code any             `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		t.Fatalf("decode: %v (%s)", err, raw)
	}
	return env.Code, env.Data
}

func wantAPICode(t *testing.T, raw, want string) json.RawMessage {
	t.Helper()
	code, data := apiEnvelope(t, raw)
	if got := strings.TrimSpace(toString(code)); got != want {
		t.Fatalf("code = %s, want %s (body=%s)", got, want, raw)
	}
	return data
}

func toString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		if x == 0 {
			return "0"
		}
		return "other"
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

func TestQuickDeployV18HTTP(t *testing.T) {
	env := newTestEnv(t)
	base := env.ts.URL
	admin := login(t, base, "admin")
	readonly := createReadonly(t, base, admin)

	// 模板清单分类筛选（两角色）。
	raw := httpDo(t, base, http.MethodGet, "/app/deploy/templates?category=tools", readonly, nil)
	wantAPICode(t, raw, "0")
	var tl struct {
		Items []struct {
			ID     string `json:"id"`
			Source string `json:"source"`
		} `json:"items"`
	}
	decodeData(t, raw, &tl)
	if len(tl.Items) == 0 {
		t.Fatalf("tools templates empty")
	}
	for _, it := range tl.Items {
		if it.Source != "builtin" {
			t.Fatalf("tools source = %+v", it)
		}
	}
	wantAPICode(t, httpDo(t, base, http.MethodGet, "/app/deploy/templates?category=bogus", admin, nil), "AUTH_012")

	// 自定义模板 CRUD + 权限矩阵。
	tpl := map[string]any{
		"slug": "http-custom", "name": "HTTP Custom", "description": "第一行\n第二行",
		"category": "custom", "containerPort": 8080, "defaultHostPort": 18080,
		"requiresDatabase": false, "image": "example/http:1",
		"composeContent": "services:\n  app:\n    image: example/http:1\n    ports:\n      - \"{{HOST_PORT}}:8080\"\n",
	}
	wantAPICode(t, httpDo(t, base, http.MethodPost, "/app/deploy/template-create", readonly, tpl), "AUTH_008")
	wantAPICode(t, httpDoNoCSRF(t, base, http.MethodPost, "/app/deploy/template-create", admin, tpl), "AUTH_003")
	raw = httpDo(t, base, http.MethodPost, "/app/deploy/template-create", admin, tpl)
	wantAPICode(t, raw, "0")
	raw = httpDo(t, base, http.MethodGet, "/app/deploy/templates", readonly, nil)
	wantAPICode(t, raw, "0")
	var all struct {
		Items []struct {
			ID             string  `json:"id"`
			Source         string  `json:"source"`
			Summary        string  `json:"summary"`
			ComposeContent *string `json:"composeContent"`
		} `json:"items"`
	}
	decodeData(t, raw, &all)
	if len(all.Items) != 17 {
		t.Fatalf("templates = %d", len(all.Items))
	}
	last := all.Items[len(all.Items)-1]
	if last.ID != "http-custom" || last.Source != "custom" || last.Summary != "第一行" ||
		last.ComposeContent == nil || *last.ComposeContent == "" {
		t.Fatalf("custom item = %+v", last)
	}
	upd := map[string]any{}
	for k, v := range tpl {
		upd[k] = v
	}
	upd["name"] = "HTTP Custom 2"
	wantAPICode(t, httpDo(t, base, http.MethodPost, "/app/deploy/template-update", admin, upd), "0")
	wantAPICode(t, httpDo(t, base, http.MethodPost, "/app/deploy/template-update", readonly, upd), "AUTH_008")
	wantAPICode(t, httpDo(t, base, http.MethodPost, "/app/deploy/template-delete", admin, map[string]any{"slug": "http-custom"}), "0")
	wantAPICode(t, httpDo(t, base, http.MethodPost, "/app/deploy/template-delete", admin, map[string]any{"slug": "halo"}), "QD_013")
	wantAPICode(t, httpDo(t, base, http.MethodPost, "/app/deploy/template-delete", readonly, map[string]any{"slug": "http-custom"}), "AUTH_008")

	// 配置修改 / 升级 / 备份：记录不存在 → QD_007；权限矩阵。
	wantAPICode(t, httpDo(t, base, http.MethodPost, "/app/deploy/update", admin, map[string]any{"project": "nope", "hostPort": 8080}), "QD_007")
	wantAPICode(t, httpDo(t, base, http.MethodPost, "/app/deploy/upgrade", admin, map[string]any{"project": "nope"}), "QD_007")
	wantAPICode(t, httpDo(t, base, http.MethodPost, "/app/deploy/backup", admin, map[string]any{"project": "nope"}), "QD_007")
	for _, path := range []string{"/app/deploy/update", "/app/deploy/upgrade", "/app/deploy/backup", "/app/deploy/backup-delete"} {
		wantAPICode(t, httpDo(t, base, http.MethodPost, path, readonly, map[string]any{"project": "nope"}), "AUTH_008")
	}

	// 备份清单 / 任务台账两角色可看；备份下载仅管理员。
	wantAPICode(t, httpDo(t, base, http.MethodGet, "/app/deploy/backups", readonly, nil), "0")
	wantAPICode(t, httpDo(t, base, http.MethodGet, "/app/deploy/task-list", readonly, nil), "0")
	wantAPICode(t, httpDo(t, base, http.MethodGet, "/app/deploy/backup-download?backupId=999", readonly, nil), "AUTH_008")
	wantAPICode(t, httpDo(t, base, http.MethodGet, "/app/deploy/backup-download?backupId=999", admin, nil), "QD_017")
	wantAPICode(t, httpDo(t, base, http.MethodGet, "/app/deploy/backup-download", admin, nil), "AUTH_012")
	wantAPICode(t, httpDo(t, base, http.MethodGet, "/app/deploy/task-detail?taskId=999", readonly, nil), "APP_008")
	wantAPICode(t, httpDo(t, base, http.MethodGet, "/app/deploy/task-detail", admin, nil), "AUTH_012")
	wantAPICode(t, httpDo(t, base, http.MethodGet, "/app/deploy/task-list?action=bogus", admin, nil), "AUTH_012")
	wantAPICode(t, httpDo(t, base, http.MethodPost, "/app/deploy/backup-delete", admin, map[string]any{"backupId": 999}), "QD_017")

	// 管理员下载：预置一条成功备份记录与归档文件。
	ctx := context.Background()
	taskID, err := env.store.DeployTask().Create(ctx, storequick.DeployTask{Project: "demo", Action: "backup", RequestedBy: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	bid, err := env.store.DeployBackup().Create(ctx, storequick.DeployBackup{Project: "demo", TaskID: taskID, CreatedBy: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "demo-20261221-000000.tar.gz")
	if err := os.WriteFile(archive, []byte("GZIPDATA"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := env.store.DeployBackup().FinishSuccess(ctx, bid, archive, 8, false, false); err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodGet, base+"/app/deploy/backup-download?backupId="+strconv.FormatInt(bid, 10), nil)
	req.Header.Set("Cookie", "dg_session="+admin.cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "application/gzip" {
		t.Fatalf("download status=%d ct=%q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	if cd := resp.Header.Get("Content-Disposition"); !strings.Contains(cd, "attachment") || !strings.Contains(cd, "demo-20261221-000000.tar.gz") {
		t.Fatalf("content-disposition = %q", cd)
	}
}
