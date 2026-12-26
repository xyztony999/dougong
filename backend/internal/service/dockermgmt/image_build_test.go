package dockermgmt

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/errcode"
)

type fakeBuilder struct {
	id, log string
	err     error
	dir     string
	tags    []string
	calls   int
}

func (f *fakeBuilder) BuildImage(_ context.Context, dir string, tags []string) (string, string, error) {
	f.calls++
	f.dir = dir
	f.tags = append([]string(nil), tags...)
	return f.id, f.log, f.err
}

func TestBuildImageRequiresDockerfile(t *testing.T) {
	svc := New(&fakeGateway{}, &fakeRunner{}, &fakeAudit{})
	b := &fakeBuilder{id: "sha256:abc", log: "Step 1\n"}
	svc.builder = b
	dir := t.TempDir()
	_, err := svc.BuildImage(context.Background(), "admin", dir, "")
	if err == nil || b.calls != 0 {
		t.Fatalf("missing Dockerfile should be rejected before build, err=%v calls=%d", err, b.calls)
	}
	var ec *errcode.Error
	if !errors.As(err, &ec) || ec.Symbol() != "DK_001" {
		t.Fatalf("err = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM scratch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := svc.BuildImage(context.Background(), "admin", dir, "app:1.0")
	if err != nil {
		t.Fatal(err)
	}
	if res.ImageID != "sha256:abc" || res.Log != "Step 1\n" || res.Tag != "app:1.0" {
		t.Fatalf("result = %+v", res)
	}
	if b.calls != 1 || len(b.tags) != 1 || b.tags[0] != "app:1.0" {
		t.Fatalf("builder = %+v", b)
	}
	_, err = svc.BuildImage(context.Background(), "admin", "relative/nope", "")
	if err == nil {
		t.Fatal("relative dir must be rejected")
	}
}

func TestBuildImageReturnsLogOnFailure(t *testing.T) {
	svc := New(&fakeGateway{}, &fakeRunner{}, &fakeAudit{})
	svc.builder = &fakeBuilder{log: "compile failed\n", err: errors.New("exit 1")}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM scratch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := svc.BuildImage(context.Background(), "admin", dir, "")
	var ec *errcode.Error
	if !errors.As(err, &ec) || ec.Symbol() != "DK_017" {
		t.Fatalf("err = %v", err)
	}
	raw := ""
	if data, ok := ec.Data().(map[string]any); ok {
		raw, _ = data["log"].(string)
	}
	if !strings.Contains(raw, "compile failed") {
		t.Fatalf("log missing: %#v", ec.Data())
	}
}
