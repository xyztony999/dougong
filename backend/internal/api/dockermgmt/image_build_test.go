package dockermgmt

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	dockersvc "github.com/dougong/dougong/backend/internal/service/dockermgmt"
)

type apiBuilder struct {
	id, log string
}

func (a apiBuilder) BuildImage(context.Context, string, []string) (string, string, error) {
	return a.id, a.log, nil
}

func TestImageBuildAdmin(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM scratch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	app := newTestApp(t, dockersvc.WithImageBuilder(apiBuilder{id: "sha256:built", log: "done\n"}))
	admin := initWizardAndLogin(t, app)
	env := doPost(t, app, "/docker/image/build", &admin, map[string]string{"dir": dir, "tag": "demo:1"})
	wantCode(t, env, "0")
	if env.Data == nil || len(env.Data) == 0 {
		t.Fatal("empty data")
	}
	missing := doPost(t, app, "/docker/image/build", &admin, map[string]string{"dir": t.TempDir()})
	wantCode(t, missing, "DK_001")
}
