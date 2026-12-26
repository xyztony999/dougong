package fileman_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	. "github.com/dougong/dougong/backend/internal/service/fileman"
	storefileman "github.com/dougong/dougong/backend/internal/store/fileman"
)

func TestChunkTaskTTLIs24Hours(t *testing.T) {
	if ChunkTaskTTL != 24*3600 {
		t.Fatalf("ChunkTaskTTL = %d, want 86400", ChunkTaskTTL)
	}
	if ArchiveDownloadMaxFiles != 10000 || ArchiveDownloadMaxBytes != 1<<30 {
		t.Fatalf("archive limits files=%d bytes=%d", ArchiveDownloadMaxFiles, ArchiveDownloadMaxBytes)
	}
}

func TestChunkStatusResumeAnd24HourTTL(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	start := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	now := start
	env.svc.SetClock(func() time.Time { return now })

	total := int64(UploadChunkSize) + 3
	idle, err := env.svc.ChunkInit(ctx, env.root, "idle.bin", total, 2)
	if err != nil {
		t.Fatalf("idle init: %v", err)
	}
	active, err := env.svc.ChunkInit(ctx, env.root, "active.bin", total, 2)
	if err != nil {
		t.Fatalf("active init: %v", err)
	}
	if _, err := env.svc.ChunkUpload(ctx, active.UploadID, 0, bytesRepeat('a', UploadChunkSize)); err != nil {
		t.Fatalf("chunk 0: %v", err)
	}
	st, err := env.svc.ChunkStatus(ctx, active.UploadID)
	if err != nil || st.FileName != "active.bin" || st.TotalChunks != 2 || len(st.Received) != 1 || st.Received[0] != 0 {
		t.Fatalf("status: %+v %v", st, err)
	}
	_, err = env.svc.ChunkStatus(ctx, "")
	wantFileErr(t, err, "FILE_010")
	_, err = env.svc.ChunkStatus(ctx, "missing")
	wantFileErr(t, err, "FILE_010")

	// 最后活动后满 24 小时仍在，再过 1 秒作废。中途再传一块会把窗口往后推。
	now = start.Add(23 * time.Hour)
	if _, err := env.svc.ChunkUpload(ctx, active.UploadID, 1, []byte("xyz")); err != nil {
		t.Fatalf("chunk 1: %v", err)
	}
	now = start.Add(24*time.Hour + time.Second)
	_, err = env.svc.ChunkStatus(ctx, idle.UploadID)
	wantFileErr(t, err, "FILE_010")
	st, err = env.svc.ChunkStatus(ctx, active.UploadID)
	if err != nil || len(st.Received) != 2 || st.Received[0] != 0 || st.Received[1] != 1 {
		t.Fatalf("active still valid: %+v %v", st, err)
	}
	now = start.Add(23*time.Hour + 24*time.Hour + time.Second)
	_, err = env.svc.ChunkStatus(ctx, active.UploadID)
	wantFileErr(t, err, "FILE_010")
	entries, _ := os.ReadDir(env.root)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".dougong-upload-") {
			t.Fatalf("temp chunk dir left: %s", e.Name())
		}
	}
}

func TestCleanupExpiredTrashOnlyOldInTrash(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	got, err := env.svc.GetTrashCleanup(ctx)
	if err != nil || got.Enabled || got.RetainDays != 7 {
		t.Fatalf("default cleanup: %+v %v", got, err)
	}
	n, err := env.svc.CleanupExpiredTrash(ctx, now)
	if err != nil || n != 0 {
		t.Fatalf("disabled cleanup = %d %v", n, err)
	}
	if _, err := env.svc.UpdateTrashCleanup(ctx, testActor, true, 0); err == nil {
		t.Fatal("retain days 0 should fail")
	}
	if _, err := env.svc.UpdateTrashCleanup(ctx, testActor, true, 91); err == nil {
		t.Fatal("retain days 91 should fail")
	}
	updated, err := env.svc.UpdateTrashCleanup(ctx, testActor, true, 7)
	if err != nil || !updated.Enabled || updated.RetainDays != 7 {
		t.Fatalf("update: %+v %v", updated, err)
	}

	st := storefileman.New(env.db)
	trashDir := filepath.Join(env.root, TrashDirName)
	if err := os.MkdirAll(trashDir, 0o755); err != nil {
		t.Fatalf("mkdir trash: %v", err)
	}
	keepOutside := filepath.Join(env.root, "keep-outside.txt")
	writeFileT(t, keepOutside, "stay")

	mk := func(name string, at time.Time, restore bool) {
		t.Helper()
		writeFileT(t, filepath.Join(trashDir, name), name)
		e := &storefileman.TrashEntry{
			OriginalPath: "/orig/" + name,
			TrashName:    name,
			EntryType:    storefileman.EntryTypeFile,
			Size:         1,
			OperatorName: "admin",
		}
		if err := st.Trash().Insert(ctx, e, at); err != nil {
			t.Fatalf("insert %s: %v", name, err)
		}
		if restore {
			ok, err := st.Trash().UpdateRestored(ctx, e.ID, now)
			if err != nil || !ok {
				t.Fatalf("restore %s: %v ok=%v", name, err, ok)
			}
		}
	}
	mk("old", now.Add(-8*24*time.Hour), false)
	mk("boundary", now.Add(-7*24*time.Hour), false)
	mk("fresh", now.Add(-6*24*time.Hour), false)
	mk("restored-old", now.Add(-30*24*time.Hour), true)

	n, err = env.svc.CleanupExpiredTrash(ctx, now)
	if err != nil || n != 1 {
		t.Fatalf("cleanup = %d %v", n, err)
	}
	if _, err := os.Stat(filepath.Join(trashDir, "old")); !os.IsNotExist(err) {
		t.Fatal("old trash file should be removed")
	}
	for _, name := range []string{"boundary", "fresh", "restored-old"} {
		if _, err := os.Stat(filepath.Join(trashDir, name)); err != nil {
			t.Fatalf("%s should stay: %v", name, err)
		}
	}
	if b, _ := os.ReadFile(keepOutside); string(b) != "stay" {
		t.Fatal("file outside trash was touched")
	}
	list, err := env.svc.TrashList(ctx)
	if err != nil || list.Total != 2 {
		t.Fatalf("remaining in trash: %+v %v", list, err)
	}

	if _, err := env.svc.UpdateTrashCleanup(ctx, testActor, false, 7); err != nil {
		t.Fatalf("disable: %v", err)
	}
	mk("old-again", now.Add(-20*24*time.Hour), false)
	n, err = env.svc.CleanupExpiredTrash(ctx, now)
	if err != nil || n != 0 {
		t.Fatalf("disabled second pass = %d %v", n, err)
	}
	if _, err := os.Stat(filepath.Join(trashDir, "old-again")); err != nil {
		t.Fatal("disabled cleanup must not delete")
	}
}

func TestTrashCleanupSweeperStops(t *testing.T) {
	env := newTestEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := env.svc.TrashCleanupSweeper(ctx, time.Hour); err != nil {
		t.Fatalf("sweeper: %v", err)
	}
}

func TestArchiveDownloadTarGzAndLimits(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	sub := filepath.Join(env.root, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeFileT(t, filepath.Join(env.root, "note.txt"), "hello-archive")
	writeFileT(t, filepath.Join(sub, "inner.txt"), "inner")
	writeFileT(t, filepath.Join(env.root, "excluded", "secret.txt"), "nope")
	if err := os.MkdirAll(filepath.Join(env.root, ".dougong-upload-abc"), 0o755); err != nil {
		t.Fatalf("mkdir upload tmp: %v", err)
	}
	writeFileT(t, filepath.Join(env.root, ".dougong-upload-abc", "part"), "partial")

	var buf bytes.Buffer
	dl, err := env.svc.OpenArchiveDownload(ctx, testActor, env.root)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if !strings.HasSuffix(dl.FileName, ".tar.gz") {
		t.Fatalf("filename = %s", dl.FileName)
	}
	if err := dl.Write(ctx, &buf); err != nil {
		t.Fatalf("write: %v", err)
	}
	names := readTarGz(t, buf.Bytes())
	base := filepath.Base(env.root)
	if names[base+"/note.txt"] != "hello-archive" || names[base+"/sub/inner.txt"] != "inner" {
		t.Fatalf("tar entries = %#v", names)
	}
	for name, body := range names {
		if strings.Contains(body, "nope") || strings.Contains(body, "partial") || strings.Contains(name, "secret") || strings.Contains(name, "dougong-upload") {
			t.Fatalf("protected or temp content packed: %s", name)
		}
	}

	// 不是目录。
	_, err = env.svc.OpenArchiveDownload(ctx, testActor, filepath.Join(env.root, "note.txt"))
	wantFileErr(t, err, "FILE_012")
	// 越界。
	_, err = env.svc.OpenArchiveDownload(ctx, testActor, env.outside)
	wantFileErr(t, err, "FILE_002")
	// 排除目录本身。
	_, err = env.svc.OpenArchiveDownload(ctx, testActor, filepath.Join(env.root, "excluded"))
	wantFileErr(t, err, "FILE_002")

	env.svc.SetArchiveDownloadLimits(1, 100)
	_, err = env.svc.OpenArchiveDownload(ctx, testActor, env.root)
	wantFileErr(t, err, "FILE_017")
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("limit err type %T", err)
	}
	reason, _ := ec.Data().(ReasonData)
	if !strings.Contains(reason.Reason, "超过 1 个") {
		t.Fatalf("reason = %q", reason.Reason)
	}

	// 文件数没超、体积超了。
	env.svc.SetArchiveDownloadLimits(100, 4)
	_, err = env.svc.OpenArchiveDownload(ctx, testActor, sub)
	wantFileErr(t, err, "FILE_017")
	if !errors.As(err, &ec) {
		t.Fatalf("size err type %T", err)
	}
	reason, _ = ec.Data().(ReasonData)
	if !strings.Contains(reason.Reason, "未压缩") {
		t.Fatalf("size reason = %q", reason.Reason)
	}

	// 原有「在目录里生成压缩包」仍可用。
	ad, err := env.svc.Archive(ctx, testActor, []string{filepath.Join(env.root, "note.txt")}, FormatTarGz, "kept.tar.gz")
	if err != nil || !strings.HasSuffix(ad.Path, "kept.tar.gz") {
		t.Fatalf("on-disk archive: %v %+v", err, ad)
	}
}

func TestArchiveDownloadSkipsSymlink(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	writeFileT(t, filepath.Join(env.root, "inside.txt"), "inside")
	writeFileT(t, filepath.Join(env.outside, "outside.txt"), "outside-secret")
	link := filepath.Join(env.root, "escape")
	if err := os.Symlink(filepath.Join(env.outside, "outside.txt"), link); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("symlink not permitted: %v", err)
		}
		t.Fatalf("symlink: %v", err)
	}
	var buf bytes.Buffer
	dl, err := env.svc.OpenArchiveDownload(ctx, testActor, env.root)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := dl.Write(ctx, &buf); err != nil {
		t.Fatalf("write: %v", err)
	}
	names := readTarGz(t, buf.Bytes())
	for name, body := range names {
		if strings.Contains(name, "escape") || strings.Contains(body, "outside-secret") {
			t.Fatalf("symlink target packed: %s %q", name, body)
		}
	}
	found := false
	for name, body := range names {
		if strings.HasSuffix(name, "inside.txt") && body == "inside" {
			found = true
		}
	}
	if !found {
		t.Fatalf("inside file missing: %#v", names)
	}
}

func readTarGz(t *testing.T, data []byte) map[string]string {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("gzip: %v", err)
	}
	defer func() { _ = gz.Close() }()
	tr := tar.NewReader(gz)
	out := map[string]string{}
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("tar: %v", err)
		}
		if hdr.Typeflag == tar.TypeDir {
			out[hdr.Name] = ""
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			t.Fatalf("read %s: %v", hdr.Name, err)
		}
		out[hdr.Name] = string(b)
	}
	return out
}
