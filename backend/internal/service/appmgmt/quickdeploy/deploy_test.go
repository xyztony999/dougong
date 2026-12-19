package quickdeploy

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dougong/dougong/internal/adapter/dockerx"
	"github.com/dougong/dougong/internal/errcode"
	"github.com/dougong/dougong/internal/service/audit"
	authsvc "github.com/dougong/dougong/internal/service/auth"
)

type fakeCompose struct {
	verb    string
	project dockerx.ComposeProjectFact
	err     error
	calls   int
}

func (f *fakeCompose) Run(_ context.Context, project dockerx.ComposeProjectFact, verb string) error {
	f.calls++
	f.verb = verb
	f.project = project
	return f.err
}

type memAudit struct{ entries []audit.Entry }

func (m *memAudit) Record(_ context.Context, e audit.Entry) error {
	m.entries = append(m.entries, e)
	return nil
}

func actor() *authsvc.Identity { return &authsvc.Identity{Username: "admin"} }

func TestQuickTemplatesAreBuiltinAndSkipDatastores(t *testing.T) {
	q := NewQuickDeploy(nil, nil)
	list := q.Templates()
	if len(list.Items) < 2 {
		t.Fatalf("templates = %d, want at least 2", len(list.Items))
	}
	got := map[string]bool{}
	for _, item := range list.Items {
		got[item.ID] = true
		blob := strings.ToLower(item.ID + " " + item.Name + " " + item.Image + " " + item.Summary)
		for _, bad := range []string{"mysql", "redis", "mongo", "postgres"} {
			if strings.Contains(blob, bad) {
				t.Fatalf("template %s contains %s", item.ID, bad)
			}
		}
		if item.Image == "" || strings.Contains(item.Image, "\n") {
			t.Fatalf("bad image %q", item.Image)
		}
	}
	for _, id := range []string{"whoami", "nginx"} {
		if !got[id] {
			t.Fatalf("missing template %s", id)
		}
	}
}

func TestQuickDeployWritesComposeAndReusesUp(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "whoami")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	runner := &fakeCompose{}
	aud := &memAudit{}
	q := NewQuickDeploy(runner, aud)
	res, err := q.Deploy(context.Background(), actor(), QuickDeployRequest{
		TemplateID: "whoami", Directory: dir, HostPort: 8080,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Started || res.ProjectName != "whoami" || res.HostPort != 8080 {
		t.Fatalf("result = %+v", res)
	}
	if runner.calls != 1 || runner.verb != dockerx.VerbUp {
		t.Fatalf("compose calls=%d verb=%s", runner.calls, runner.verb)
	}
	if runner.project.WorkingDir != dir || runner.project.Project != "whoami" {
		t.Fatalf("fact = %+v", runner.project)
	}
	body, err := os.ReadFile(filepath.Join(dir, "docker-compose.yml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if !strings.HasPrefix(text, quickMarker) || !strings.Contains(text, `"8080:80"`) || !strings.Contains(text, "traefik/whoami:v1.10") {
		t.Fatalf("compose file = %s", text)
	}
	if strings.Contains(strings.ToLower(text), "mysql") {
		t.Fatalf("compose leaked a datastore: %s", text)
	}
	if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultSuccess || aud.entries[0].Action != "quick_deploy" {
		t.Fatalf("audit = %+v", aud.entries)
	}

	// 面板自己写过的文件可以再次启动（覆盖）。
	res, err = q.Deploy(context.Background(), actor(), QuickDeployRequest{
		TemplateID: "nginx", Directory: dir, HostPort: 8081,
	})
	if err != nil || !res.Started {
		t.Fatalf("overwrite: %v %+v", err, res)
	}
	body, _ = os.ReadFile(filepath.Join(dir, "docker-compose.yml"))
	if !strings.Contains(string(body), "nginx:1.27-alpine") || !strings.Contains(string(body), `"8081:80"`) {
		t.Fatalf("overwrite body = %s", body)
	}
}

func TestQuickDeployRejectsBadInputWithoutCallingCompose(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "echo")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docker-compose.yml"), []byte("services: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runner := &fakeCompose{}
	q := NewQuickDeploy(runner, nil)
	cases := []QuickDeployRequest{
		{TemplateID: "nope", Directory: dir, HostPort: 80},
		{TemplateID: "echo", Directory: dir, HostPort: 0},
		{TemplateID: "echo", Directory: dir, HostPort: 80},
		{TemplateID: "echo", Directory: "relative", HostPort: 80},
	}
	for _, req := range cases {
		if _, err := q.Deploy(context.Background(), actor(), req); err == nil {
			t.Fatalf("want error for %+v", req)
		}
	}
	if runner.calls != 0 {
		t.Fatalf("compose was called %d times", runner.calls)
	}
	root := string(filepath.Separator)
	if vol := filepath.VolumeName(t.TempDir()); vol != "" {
		root = vol + string(filepath.Separator)
	}
	if _, err := q.Deploy(context.Background(), actor(), QuickDeployRequest{
		TemplateID: "echo", Directory: root, HostPort: 80,
	}); err == nil {
		t.Fatal("root directory should be rejected")
	}
}

func TestQuickDeploySurfacesComposeFailure(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "echo")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	runner := &fakeCompose{err: &dockerx.ExecError{Verb: "compose up", Reason: "image pull denied"}}
	aud := &memAudit{}
	q := NewQuickDeploy(runner, aud)
	_, err := q.Deploy(context.Background(), actor(), QuickDeployRequest{
		TemplateID: "echo", Directory: dir, HostPort: 9000,
	})
	var ec *errcode.Error
	if !asErr(err, &ec) || ec.Symbol() != "QD_005" {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(ec.Error(), "启动失败") {
		t.Fatalf("message = %s", ec.Error())
	}
	data, _ := ec.Data().(map[string]any)
	if data["reason"] != "image pull denied" {
		t.Fatalf("reason = %#v", ec.Data())
	}
	if len(aud.entries) != 1 || aud.entries[0].Result != audit.ResultFailure {
		t.Fatalf("audit = %+v", aud.entries)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "docker-compose.yml")); statErr != nil {
		t.Fatal("failed start should still leave the compose file")
	}
}

func asErr(err error, dest **errcode.Error) bool {
	return err != nil && func() bool {
		e, ok := err.(*errcode.Error)
		if ok {
			*dest = e
		}
		return ok
	}()
}
