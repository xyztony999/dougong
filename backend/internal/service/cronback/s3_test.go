package cronback

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/backupx"
	storecron "github.com/dougong/dougong/backend/internal/store/cronback"
)

func TestSigV4MatchesAWSExample(t *testing.T) {
	// AWS 文档示例：GET /test.txt，us-east-1，2013-05-24T00:00:00Z。
	when, err := time.Parse("20060102T150405Z", "20130524T000000Z")
	if err != nil {
		t.Fatal(err)
	}
	got := signSigV4(sigV4Input{
		Method: "GET", CanonicalURI: "/test.txt",
		Host: "examplebucket.s3.amazonaws.com", PayloadHash: emptyPayloadHash,
		AccessKey: "AKIAIOSFODNN7EXAMPLE", Secret: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		Region: "us-east-1", Now: when,
		Extra: map[string]string{"range": "bytes=0-9"},
	})
	const want = "f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41"
	if !strings.Contains(got.Authorization, want) {
		t.Fatalf("authorization = %s", got.Authorization)
	}
}

func TestS3PutAndGetRoundTrip(t *testing.T) {
	var gotAuth, gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		b, _ := readAll(r)
		gotBody = string(b)
		if r.Method == http.MethodGet {
			w.Write([]byte("payload"))
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	c := newHTTPS3(s3Conn{
		Endpoint: srv.URL, Bucket: "demo-bucket", Region: "us-east-1",
		AccessKey: "AKID", Secret: "secret",
	})
	c.now = func() time.Time { return time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC) }
	dir := t.TempDir()
	src := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(src, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := c.PutFile(context.Background(), "job/a.txt", src); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/demo-bucket/job/a.txt" || gotBody != "hello" || !strings.Contains(gotAuth, "AWS4-HMAC-SHA256") {
		t.Fatalf("put path=%s body=%q auth=%s", gotPath, gotBody, gotAuth)
	}
	dst := filepath.Join(dir, "out.txt")
	if err := c.GetToFile(context.Background(), "job/a.txt", dst); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(dst)
	if string(b) != "payload" {
		t.Fatalf("get = %q", b)
	}
}

type memS3 struct {
	mu      sync.Mutex
	objects map[string][]byte
}

func (m *memS3) PutFile(_ context.Context, key, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.objects == nil {
		m.objects = map[string][]byte{}
	}
	m.objects[key] = append([]byte(nil), b...)
	return nil
}

func (m *memS3) GetToFile(_ context.Context, key, path string) error {
	m.mu.Lock()
	b, ok := m.objects[key]
	m.mu.Unlock()
	if !ok {
		return os.ErrNotExist
	}
	return os.WriteFile(path, b, 0o600)
}

func (m *memS3) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.objects, key)
	return nil
}

func (m *memS3) keys() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, len(m.objects))
	for k := range m.objects {
		out = append(out, k)
	}
	return out
}

func TestS3JobSecretNotEchoed(t *testing.T) {
	env := newEnv(t, t.TempDir())
	ctx := context.Background()
	req := validReq()
	req.SourceItems = []SourceItemReq{{Type: "site_dir", Path: "/var/www/site"}}
	req.TargetType = "s3"
	req.TargetConfig = TargetConfigDTO{
		Endpoint: "https://s3.oss-cn-hangzhou.aliyuncs.com", Bucket: "demo-bucket",
		Region: "oss-cn-hangzhou", AccessKey: "AKIDEXAMPLE", Secret: "super-secret-value",
	}
	created, err := env.svc.CreateBackupJob(ctx, nil, req)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	detail, err := env.svc.BackupJobDetail(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(detail)
	if strings.Contains(string(raw), "super-secret-value") || strings.Contains(string(raw), "secretEnc") {
		t.Fatalf("detail leaked secret: %s", raw)
	}
	if !detail.TargetConfig.SecretSet {
		t.Fatalf("detail = %+v", detail.TargetConfig)
	}
	list, err := env.svc.ListBackupJobs(ctx)
	if err != nil || len(list.Items) != 1 || strings.Contains(list.Items[0].TargetBrief, "super-secret") || !strings.Contains(list.Items[0].TargetBrief, "demo-bucket") {
		t.Fatalf("list brief = %+v err=%v", list, err)
	}
	stored, err := env.st.Job().GetByID(ctx, created.ID)
	if err != nil || stored == nil || stored.TargetConfig.SecretEnc == "" {
		t.Fatalf("stored secret missing: %+v %v", stored, err)
	}
	oldEnc := stored.TargetConfig.SecretEnc
	req.JobID = created.ID
	req.TargetConfig.Secret = ""
	if err := env.svc.UpdateBackupJob(ctx, nil, req); err != nil {
		t.Fatalf("update keep secret: %v", err)
	}
	stored, _ = env.st.Job().GetByID(ctx, created.ID)
	if stored.TargetConfig.SecretEnc != oldEnc {
		t.Fatal("secret ciphertext changed")
	}
	plain, err := env.svc.unsealSecret(stored.TargetConfig.SecretEnc)
	if err != nil || plain != "super-secret-value" {
		t.Fatalf("unseal = %q %v", plain, err)
	}
}

func TestS3DirIncrementalAndDownload(t *testing.T) {
	data := t.TempDir()
	env := newEnv(t, data)
	mem := &memS3{}
	env.svc.s3Dial = func(s3Conn) (s3API, error) { return mem, nil }
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "b.txt"), []byte("bb"), 0o644); err != nil {
		t.Fatal(err)
	}
	job := &storecron.Job{
		ID: 4, Name: "site", TargetType: storecron.TargetS3,
		SourceItems: []storecron.SourceItem{{Type: storecron.SourceSiteDir, Path: src}},
	}
	it := workItem{
		runID: 11, startedAt: time.Date(2026, 12, 16, 3, 0, 0, 0, time.UTC),
		spec: env.svc.jobSpecOf(job),
		s3: &s3Snap{
			Endpoint: "http://127.0.0.1:9000", Bucket: "demo-bucket", Region: "us-east-1",
			AccessKey: "AKID", Secret: "secret", SecretEnc: mustSeal(t, env.svc, "secret"),
		},
	}
	if _, err := env.svc.executeS3(context.Background(), it); err != nil {
		t.Fatalf("first upload: %v", err)
	}
	if !hasSuffix(mem.keys(), "/dir/0/a.txt") || !hasSuffix(mem.keys(), "/dir/0/b.txt") {
		t.Fatalf("first keys = %v", mem.keys())
	}
	if env.exec.calls != 0 {
		t.Fatal("directory source must not call the database executor")
	}
	if err := os.WriteFile(filepath.Join(src, "a.txt"), []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	mem.objects = map[string][]byte{}
	it.runID = 12
	if _, err := env.svc.executeS3(context.Background(), it); err != nil {
		t.Fatalf("second upload: %v", err)
	}
	if hasSuffix(mem.keys(), "/dir/0/b.txt") || !hasSuffix(mem.keys(), "/dir/0/a.txt") {
		t.Fatalf("incremental keys = %v", mem.keys())
	}
	local, cleanup, err := env.svc.pullS3(context.Background(), 12, "dir/0/a.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	body, _ := os.ReadFile(local)
	if string(body) != "changed" {
		t.Fatalf("downloaded = %q", body)
	}
}

func mustSeal(t *testing.T, svc *Service, plain string) string {
	t.Helper()
	enc, err := svc.sealSecret(plain)
	if err != nil {
		t.Fatal(err)
	}
	return enc
}

func TestS3DatabaseDumpIsFullUpload(t *testing.T) {
	data := t.TempDir()
	env := newEnv(t, data)
	mem := &memS3{}
	env.svc.s3Dial = func(s3Conn) (s3API, error) { return mem, nil }
	dumpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dumpDir, "shop.sql.gz"), []byte("dump-v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	env.exec.execRes = backupx.ExecResult{ArtifactPath: dumpDir}
	job := &storecron.Job{
		ID: 3, Name: "db", TargetType: storecron.TargetS3,
		TargetConfig: storecron.TargetConfig{
			Endpoint: "http://127.0.0.1:9000", Bucket: "demo-bucket", Region: "us-east-1",
			AccessKey: "AKID", SecretEnc: "x",
		},
		SourceItems: []storecron.SourceItem{{Type: storecron.SourceDatabase, InstanceID: 7, Database: "shop"}},
	}
	// 直接塞明文快照，不走保险库。
	it := workItem{
		runID: 8, startedAt: time.Date(2026, 12, 16, 4, 0, 0, 0, time.UTC),
		spec: env.svc.jobSpecOf(job),
		s3: &s3Snap{
			Endpoint: job.TargetConfig.Endpoint, Bucket: job.TargetConfig.Bucket,
			Region: job.TargetConfig.Region, AccessKey: job.TargetConfig.AccessKey,
			Secret: "secret", SecretEnc: "enc",
		},
	}
	res, err := env.svc.executeS3(context.Background(), it)
	if err != nil {
		t.Fatal(err)
	}
	if env.exec.calls != 1 || len(env.exec.lastSpec.Sources) != 1 || env.exec.lastSpec.Sources[0].Kind != "database" {
		t.Fatalf("executor spec = %+v calls=%d", env.exec.lastSpec, env.exec.calls)
	}
	if env.exec.lastSpec.Target.Type != backupx.TypeLocal {
		t.Fatalf("database dump must stage locally, target=%s", env.exec.lastSpec.Target.Type)
	}
	if !hasSuffix(mem.keys(), "/db/shop.sql.gz") {
		t.Fatalf("keys = %v", mem.keys())
	}
	if res.ArtifactPath == "" || !strings.HasPrefix(res.ArtifactPath, "s3://demo-bucket/") {
		t.Fatalf("artifact = %s", res.ArtifactPath)
	}
}

func hasSuffix(keys []string, suffix string) bool {
	for _, k := range keys {
		if strings.HasSuffix(k, suffix) {
			return true
		}
	}
	return false
}

func readAll(r *http.Request) ([]byte, error) {
	defer r.Body.Close()
	buf := make([]byte, 0, 64)
	tmp := make([]byte, 32)
	for {
		n, err := r.Body.Read(tmp)
		buf = append(buf, tmp[:n]...)
		if err != nil {
			return buf, nil
		}
	}
}
