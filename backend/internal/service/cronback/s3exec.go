package cronback

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/internal/adapter/backupx"
	"github.com/dougong/dougong/internal/i18n"
	storecron "github.com/dougong/dougong/internal/store/cronback"
)

const s3Scheme = "s3://"

// s3Snap 是一次执行用的对象存储快照。Secret 是明文，只活在这次执行的内存里。
type s3Snap struct {
	Endpoint  string
	Bucket    string
	Region    string
	AccessKey string
	Secret    string
	SecretEnc string
}

type dirSig struct {
	Rel   string `json:"rel"`
	Size  int64  `json:"size"`
	Mtime int64  `json:"mtime"`
}

type s3RunRecord struct {
	Endpoint  string   `json:"endpoint"`
	Bucket    string   `json:"bucket"`
	Region    string   `json:"region"`
	AccessKey string   `json:"accessKey"`
	SecretEnc string   `json:"secretEnc"`
	Prefix    string   `json:"prefix"`
	Keys      []string `json:"keys"`
}

func (s *Service) dialS3(conn s3Conn) (s3API, error) {
	if s.s3Dial != nil {
		return s.s3Dial(conn)
	}
	return newHTTPS3(conn), nil
}

func (s *Service) executeS3(ctx context.Context, it workItem) (backupx.ExecResult, error) {
	if it.s3 == nil {
		return backupx.ExecResult{}, errors.New(i18n.T(ctx,
			"对象存储目标缺少连接参数", "Object storage target is missing connection parameters"))
	}
	conn := s3Conn{
		Endpoint: it.s3.Endpoint, Bucket: it.s3.Bucket, Region: it.s3.Region,
		AccessKey: it.s3.AccessKey, Secret: it.s3.Secret,
	}
	api, err := s.dialS3(conn)
	if err != nil {
		return backupx.ExecResult{}, err
	}
	prefix := s3Prefix(it.spec.JobID, it.spec.Name, it.runID, it.startedAt)
	var uploaded []string
	fail := func(err error) (backupx.ExecResult, error) {
		for _, key := range uploaded {
			_ = api.Delete(ctx, key)
		}
		return backupx.ExecResult{}, err
	}

	var files []backupx.FileEntry
	var total int64

	var dbSources []backupx.SourceSpec
	var dirSources []backupx.SourceSpec
	for _, src := range it.spec.Sources {
		if src.Kind == storecron.SourceDatabase {
			dbSources = append(dbSources, src)
		} else if src.Kind == storecron.SourceSiteDir {
			dirSources = append(dirSources, src)
		}
	}

	if len(dbSources) > 0 {
		entries, keys, err := s.uploadDatabaseDumps(ctx, api, it, dbSources, prefix)
		uploaded = append(uploaded, keys...)
		if err != nil {
			return fail(err)
		}
		files = append(files, entries...)
		for _, e := range entries {
			total += e.Size
		}
	}

	if len(dirSources) > 0 {
		entries, keys, err := s.uploadChangedDirs(ctx, api, it.spec.JobID, dirSources, prefix)
		uploaded = append(uploaded, keys...)
		if err != nil {
			return fail(err)
		}
		files = append(files, entries...)
		for _, e := range entries {
			total += e.Size
		}
	}

	rec := s3RunRecord{
		Endpoint: conn.Endpoint, Bucket: conn.Bucket, Region: conn.Region,
		AccessKey: conn.AccessKey, SecretEnc: it.s3.SecretEnc,
		Prefix: prefix, Keys: uploaded,
	}
	if err := s.writeS3RunRecord(it.runID, rec); err != nil {
		return fail(err)
	}
	return backupx.ExecResult{
		ArtifactPath: s3Scheme + conn.Bucket + "/" + prefix,
		ArtifactSize: total,
		Files:        files,
	}, nil
}

func (s *Service) uploadDatabaseDumps(ctx context.Context, api s3API, it workItem, sources []backupx.SourceSpec, prefix string) ([]backupx.FileEntry, []string, error) {
	tmp, err := os.MkdirTemp("", "dougong-s3-db-*")
	if err != nil {
		return nil, nil, fmt.Errorf(i18n.T(ctx,
			"创建数据库备份暂存目录: %v", "Failed to create temporary database backup directory: %v"), err)
	}
	defer os.RemoveAll(tmp)
	spec := it.spec
	spec.Sources = sources
	spec.Target = backupx.TargetSpec{Type: backupx.TypeLocal, Path: tmp}
	res, err := s.exec.Execute(ctx, spec, it.startedAt)
	if err != nil {
		return nil, nil, err
	}
	var entries []backupx.FileEntry
	var keys []string
	err = filepath.WalkDir(res.ArtifactPath, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(res.ArtifactPath, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		key := prefix + "/db/" + rel
		if err := api.PutFile(ctx, key, p); err != nil {
			return fmt.Errorf(i18n.T(ctx,
				"上传数据库备份 %s: %v", "Failed to upload database backup %s: %v"), rel, err)
		}
		keys = append(keys, key)
		entries = append(entries, backupx.FileEntry{Name: "db/" + rel, Size: info.Size()})
		return nil
	})
	if err != nil {
		return entries, keys, err
	}
	return entries, keys, nil
}

func (s *Service) uploadChangedDirs(ctx context.Context, api s3API, jobID int64, sources []backupx.SourceSpec, prefix string) ([]backupx.FileEntry, []string, error) {
	prev, err := s.loadDirIndex(ctx, jobID)
	if err != nil {
		return nil, nil, err
	}
	prevMap := map[string]dirSig{}
	for _, f := range prev {
		prevMap[f.Rel] = f
	}
	var current []dirSig
	var changed []dirSig
	var localPaths []string
	for i, src := range sources {
		files, err := collectDirFiles(ctx, src.Path)
		if err != nil {
			return nil, nil, fmt.Errorf(i18n.T(ctx,
				"读取目录 %s: %v", "Failed to read directory %s: %v"), src.Path, err)
		}
		base := fmt.Sprintf("dir/%d", i)
		for _, f := range files {
			rel := base + "/" + f.Rel
			abs := filepath.Join(src.Path, filepath.FromSlash(f.Rel))
			sig := dirSig{Rel: rel, Size: f.Size, Mtime: f.Mtime}
			current = append(current, sig)
			old, ok := prevMap[rel]
			if !ok || old.Size != sig.Size || old.Mtime != sig.Mtime {
				changed = append(changed, sig)
				localPaths = append(localPaths, abs)
			}
		}
	}
	var entries []backupx.FileEntry
	var keys []string
	for i, sig := range changed {
		key := prefix + "/" + sig.Rel
		if err := api.PutFile(ctx, key, localPaths[i]); err != nil {
			return entries, keys, fmt.Errorf(i18n.T(ctx,
				"上传 %s: %v", "Failed to upload %s: %v"), sig.Rel, err)
		}
		keys = append(keys, key)
		entries = append(entries, backupx.FileEntry{Name: sig.Rel, Size: sig.Size})
	}
	// 有变化、有删除，或这是第一代时，把完整对照表写进这一代前缀。
	// 没变化的源文件不上传。本地对照表在对象都写成功之后才更新。
	indexDirty := len(changed) > 0 || len(prev) != len(current)
	if indexDirty {
		indexBody, err := json.Marshal(current)
		if err != nil {
			return entries, keys, err
		}
		indexPath := filepath.Join(os.TempDir(), fmt.Sprintf("dougong-s3-index-%d.json", jobID))
		if err := os.WriteFile(indexPath, indexBody, 0o600); err != nil {
			return entries, keys, err
		}
		defer os.Remove(indexPath)
		indexKey := prefix + "/index.json"
		if err := api.PutFile(ctx, indexKey, indexPath); err != nil {
			return entries, keys, fmt.Errorf(i18n.T(ctx,
				"上传目录索引: %v", "Failed to upload directory index: %v"), err)
		}
		keys = append(keys, indexKey)
		entries = append(entries, backupx.FileEntry{Name: "index.json", Size: int64(len(indexBody))})
	}
	if err := s.saveDirIndex(jobID, current); err != nil {
		return entries, keys, err
	}
	return entries, keys, nil
}

func collectDirFiles(ctx context.Context, root string) ([]dirSig, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf(i18n.T(ctx, "%s 不是目录", "%s is not a directory"), root)
	}
	var out []dirSig
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		if !fi.Mode().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." || strings.Contains(rel, "..") {
			return nil
		}
		out = append(out, dirSig{Rel: rel, Size: fi.Size(), Mtime: fi.ModTime().UnixNano()})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Rel < out[j].Rel })
	return out, nil
}

func (s *Service) loadDirIndex(ctx context.Context, jobID int64) ([]dirSig, error) {
	b, err := os.ReadFile(s.dirIndexPath(jobID))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var files []dirSig
	if err := json.Unmarshal(b, &files); err != nil {
		return nil, fmt.Errorf(i18n.T(ctx,
			"cronback: 目录索引损坏: %v", "cronback: directory index is corrupted: %v"), err)
	}
	return files, nil
}

func (s *Service) saveDirIndex(jobID int64, files []dirSig) error {
	if files == nil {
		files = []dirSig{}
	}
	dir := filepath.Join(s.dataDir, "s3-index")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(files)
	if err != nil {
		return err
	}
	dest := s.dirIndexPath(jobID)
	if err := os.Remove(dest); err != nil && !os.IsNotExist(err) {
		return err
	}
	return writeSecretFile(dest, b)
}

func (s *Service) dirIndexPath(jobID int64) string {
	return filepath.Join(s.dataDir, "s3-index", strconv.FormatInt(jobID, 10)+".json")
}

func (s *Service) writeS3RunRecord(runID int64, rec s3RunRecord) error {
	dir := filepath.Join(s.dataDir, "s3-runs")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	return writeSecretFile(filepath.Join(dir, strconv.FormatInt(runID, 10)+".json"), b)
}

func (s *Service) readS3RunRecord(runID int64) (s3RunRecord, error) {
	b, err := os.ReadFile(filepath.Join(s.dataDir, "s3-runs", strconv.FormatInt(runID, 10)+".json"))
	if err != nil {
		return s3RunRecord{}, err
	}
	var rec s3RunRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		return s3RunRecord{}, err
	}
	return rec, nil
}

func (s *Service) pullS3(ctx context.Context, runID int64, name string) (string, func(), error) {
	rec, err := s.readS3RunRecord(runID)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil, backupx.ErrArtifactMissing
		}
		return "", nil, err
	}
	secret, err := s.unsealSecret(rec.SecretEnc)
	if err != nil {
		return "", nil, errors.New(i18n.T(ctx,
			"对象存储密钥无法解密", "Cannot decrypt object storage secret"))
	}
	api, err := s.dialS3(s3Conn{
		Endpoint: rec.Endpoint, Bucket: rec.Bucket, Region: rec.Region,
		AccessKey: rec.AccessKey, Secret: secret,
	})
	if err != nil {
		return "", nil, err
	}
	key := rec.Prefix + "/" + name
	tmp, err := os.CreateTemp("", "dougong-s3-get-*")
	if err != nil {
		return "", nil, err
	}
	tmpName := tmp.Name()
	tmp.Close()
	cleanup := func() { os.Remove(tmpName) }
	if err := api.GetToFile(ctx, key, tmpName); err != nil {
		cleanup()
		if os.IsNotExist(err) {
			return "", nil, backupx.ErrArtifactMissing
		}
		return "", nil, err
	}
	return tmpName, cleanup, nil
}

func (s *Service) deleteS3Run(ctx context.Context, runID int64) error {
	rec, err := s.readS3RunRecord(runID)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	secret, err := s.unsealSecret(rec.SecretEnc)
	if err != nil {
		return err
	}
	api, err := s.dialS3(s3Conn{
		Endpoint: rec.Endpoint, Bucket: rec.Bucket, Region: rec.Region,
		AccessKey: rec.AccessKey, Secret: secret,
	})
	if err != nil {
		return err
	}
	var first error
	for _, key := range rec.Keys {
		if err := api.Delete(ctx, key); err != nil && first == nil {
			first = err
		}
	}
	if first != nil {
		return first
	}
	return os.Remove(filepath.Join(s.dataDir, "s3-runs", strconv.FormatInt(runID, 10)+".json"))
}

func s3Prefix(jobID int64, name string, runID int64, started time.Time) string {
	ts := started.UTC().Format("20060102-150405")
	return path.Join(strconv.FormatInt(jobID, 10)+"-"+sanitizeKey(name), ts+"-"+strconv.FormatInt(runID, 10))
}

func sanitizeKey(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "job"
	}
	return b.String()
}
