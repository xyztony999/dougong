package cronback

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/backupx"
	"github.com/dougong/dougong/backend/internal/i18n"
	storecron "github.com/dougong/dougong/backend/internal/store/cronback"
)

// s3restore.go 是 S3 目标的还原侧（api-cron-backup.md v2.4 D-27）：代际清单重建
// （RestorePlanner）、产物取回、来源解析，以及 S3 代际轮转修复（§4.2.6：轮转前
// 计算保留记录的可达对象集合，只删不可达对象）。

// s3Exister 是对象存在性探测的可选实现面（生产 httpS3 实现；测试替身未实现时
// 回落 GET 取回）。
type s3Exister interface {
	Exists(ctx context.Context, key string) (bool, error)
}

// s3Gen 是一个 S3 代际（一次成功执行的前缀与其上传的对象相对名集合）。
type s3Gen struct {
	runID  int64
	prefix string
	files  []string
	set    map[string]bool
}

func (g *s3Gen) has(name string) bool {
	if g.set == nil {
		g.set = make(map[string]bool, len(g.files))
		for _, f := range g.files {
			g.set[f] = true
		}
	}
	return g.set[name]
}

// s3Generations 返回某任务全部 S3 代际（按 run id 升序）= backup_run 记录 ∪ 孤儿
// s3-runs 记录（记录行已被轮转删除、但仍保有可达对象的代际）。uptoRunID>0 时
// 只取 id ≤ 该值的代际。
func (s *Service) s3Generations(ctx context.Context, jobID, uptoRunID int64) ([]s3Gen, error) {
	job := &jobID
	runs, _, err := s.store.Run().Search(ctx, storecron.RunFilter{JobID: job, Status: storecron.StatusSuccess}, 0, 100000)
	if err != nil {
		return nil, fmt.Errorf("cronback: list s3 generations: %w", err)
	}
	gens := make([]s3Gen, 0, len(runs))
	inDB := make(map[int64]bool, len(runs))
	for _, r := range runs {
		if uptoRunID > 0 && r.ID > uptoRunID {
			continue
		}
		if r.ArtifactPath == nil || !strings.HasPrefix(*r.ArtifactPath, s3Scheme) {
			continue
		}
		rec, err := s.readS3RunRecord(r.ID)
		if err != nil {
			continue // 记录缺失=无法取回，不作为代际
		}
		names := make([]string, 0, len(r.Files))
		for _, f := range r.Files {
			names = append(names, f.Name)
		}
		inDB[r.ID] = true
		gens = append(gens, s3Gen{runID: r.ID, prefix: rec.Prefix, files: names})
	}
	// 孤儿记录：s3-runs/{id}.json 存在而 backup_run 行已删。
	if entries, err := os.ReadDir(filepath.Join(s.dataDir, "s3-runs")); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			id, err := strconv.ParseInt(strings.TrimSuffix(e.Name(), ".json"), 10, 64)
			if err != nil || inDB[id] || (uptoRunID > 0 && id > uptoRunID) {
				continue
			}
			rec, err := s.readS3RunRecord(id)
			if err != nil || !strings.HasPrefix(rec.Prefix, strconv.FormatInt(jobID, 10)+"-") {
				continue
			}
			gens = append(gens, s3Gen{runID: id, prefix: rec.Prefix,
				files: s3RelativeNames(rec.Prefix, rec.Keys)})
		}
	}
	sort.Slice(gens, func(i, j int) bool { return gens[i].runID < gens[j].runID })
	return gens, nil
}

// s3RelativeNames 把 s3-runs 记录中的完整对象键换算为相对代际前缀的对象名
// （与 backup_run.files 的 Name 同口径；非本前缀下的键原样保留）。
func s3RelativeNames(prefix string, keys []string) []string {
	out := make([]string, 0, len(keys))
	p := prefix + "/"
	for _, k := range keys {
		out = append(out, strings.TrimPrefix(k, p))
	}
	return out
}

// s3JobIDOfPrefix 解析代际前缀首段的任务 id（{jobID}-{name}/{ts}-{runID}）。
func s3JobIDOfPrefix(prefix string) (int64, bool) {
	i := strings.IndexByte(prefix, '-')
	if i <= 0 {
		return 0, false
	}
	id, err := strconv.ParseInt(prefix[:i], 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// s3Fetch 是一个待取回对象定位（gen=所在代际 run id；name=相对代际前缀的对象名）。
type s3Fetch struct {
	gen   int64
	name  string
	rel   string // 相对站点目录的相对路径
	size  int64
	mtime int64
}

// planS3Dir 重建目标代际某站点目录源的完整清单并定位每个文件的对象（D-27）：
// 完整清单=不晚于目标代际的最近一次 index.json；每个文件取「不晚于目标代际的
// 最近一次上传该文件」所在代际的对象。任一对象缺失→ErrArtifactMissing。
func (s *Service) planS3Dir(ctx context.Context, run *storecron.Run, dirIdx int) ([]s3Fetch, error) {
	gens, err := s.s3Generations(ctx, run.JobID, run.ID)
	if err != nil {
		return nil, err
	}
	if len(gens) == 0 {
		return nil, backupx.ErrArtifactMissing
	}
	prefix := fmt.Sprintf("dir/%d/", dirIdx)
	var list []dirSig
	for g := len(gens) - 1; g >= 0; g-- {
		if !gens[g].has("index.json") {
			continue
		}
		idx, err := s.pullS3Index(ctx, gens[g].runID)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		for _, f := range idx {
			if strings.HasPrefix(f.Rel, prefix) {
				list = append(list, f)
			}
		}
		break
	}
	if list == nil {
		return nil, backupx.ErrArtifactMissing
	}
	plan := make([]s3Fetch, 0, len(list))
	for _, f := range list {
		holder := int64(0)
		for g := len(gens) - 1; g >= 0; g-- {
			if gens[g].has(f.Rel) {
				holder = gens[g].runID
				break
			}
		}
		if holder == 0 {
			return nil, fmt.Errorf("%w: %s", backupx.ErrArtifactMissing, f.Rel)
		}
		plan = append(plan, s3Fetch{gen: holder, name: f.Rel, rel: strings.TrimPrefix(f.Rel, prefix),
			size: f.Size, mtime: f.Mtime})
	}
	return plan, nil
}

// pullS3Index 取回并解析某代际的 index.json。
func (s *Service) pullS3Index(ctx context.Context, genID int64) ([]dirSig, error) {
	local, cleanup, err := s.pullS3(ctx, genID, "index.json")
	if err != nil {
		return nil, err
	}
	defer cleanup()
	b, err := os.ReadFile(local)
	if err != nil {
		return nil, err
	}
	var idx []dirSig
	if err := json.Unmarshal(b, &idx); err != nil {
		return nil, fmt.Errorf("cronback: s3 index.json of %d: %w", genID, err)
	}
	return idx, nil
}

// fetchS3Dir 把站点目录源的全部对象取回到同盘暂存目录（逐文件落盘，保留 mtime）。
// 返回文件数。
func (s *Service) fetchS3Dir(ctx context.Context, run *storecron.Run, dirIdx int, stagingDir string) (int, error) {
	plan, err := s.planS3Dir(ctx, run, dirIdx)
	if err != nil {
		return 0, err
	}
	for _, f := range plan {
		local, cleanup, err := s.pullS3(ctx, f.gen, f.name)
		if err != nil {
			return 0, err
		}
		dst := filepath.Join(stagingDir, filepath.FromSlash(f.rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			cleanup()
			return 0, err
		}
		if err := copyFile(dst, local, 0o644); err != nil {
			cleanup()
			return 0, err
		}
		cleanup()
		_ = os.Chtimes(dst, time.Unix(0, f.mtime), time.Unix(0, f.mtime))
	}
	return len(plan), nil
}

// s3ObjectAvailable 对象存在性探测（存在则返回字节数）。
func (s *Service) s3ObjectAvailable(ctx context.Context, runID int64, name string) (bool, int64, error) {
	api, key, err := s.s3ClientFor(ctx, runID, name)
	if err != nil {
		if os.IsNotExist(err) {
			return false, 0, nil
		}
		return false, 0, err
	}
	if ex, ok := api.(s3Exister); ok {
		ok, err := ex.Exists(ctx, key)
		return ok, 0, err
	}
	tmp, err := os.CreateTemp("", "dougong-s3-exists-*")
	if err != nil {
		return false, 0, err
	}
	tmpName := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpName)
	if err := api.GetToFile(ctx, key, tmpName); err != nil {
		if os.IsNotExist(err) {
			return false, 0, nil
		}
		return false, 0, err
	}
	st, err := os.Stat(tmpName)
	if err != nil {
		return false, 0, err
	}
	return true, st.Size(), nil
}

// s3ClientFor 为某代际记录构造对象存储客户端并返回对象键。
func (s *Service) s3ClientFor(ctx context.Context, runID int64, name string) (s3API, string, error) {
	rec, err := s.readS3RunRecord(runID)
	if err != nil {
		return nil, "", err
	}
	secret, err := s.unsealSecret(rec.SecretEnc)
	if err != nil {
		return nil, "", errors.New(i18n.T(ctx, "对象存储密钥无法解密", "Cannot decrypt object storage secret"))
	}
	api, err := s.dialS3(s3Conn{
		Endpoint: rec.Endpoint, Bucket: rec.Bucket, Region: rec.Region,
		AccessKey: rec.AccessKey, Secret: secret,
	})
	if err != nil {
		return nil, "", err
	}
	return api, rec.Prefix + "/" + name, nil
}

// resolveS3RunSources S3 执行记录的源清单（D-27）：数据库项自 manifest 对象
// （db/manifest.json，有数据库源时随产物上传）或自任务定义+产物清单重建；站点
// 目录项自任务定义（S3 布局 dir/{i} 的 i=任务中 site_dir 项序号）。
func (s *Service) resolveS3RunSources(ctx context.Context, run *storecron.Run) ([]backupx.SourceSpec, error) {
	if _, err := s.readS3RunRecord(run.ID); err != nil {
		return nil, backupx.ErrArtifactMissing
	}
	job, err := s.store.Job().GetByID(ctx, run.JobID)
	if err != nil {
		return nil, err
	}
	if job == nil {
		return nil, backupx.ErrArtifactMissing
	}
	var manifest *backupx.Manifest
	if inFiles(run.Files, "db/manifest.json") {
		local, cleanup, err := s.pullS3(ctx, run.ID, "db/manifest.json")
		if err == nil {
			defer cleanup()
			if b, rerr := os.ReadFile(local); rerr == nil {
				manifest = &backupx.Manifest{}
				if jerr := json.Unmarshal(b, manifest); jerr != nil {
					manifest = nil
				}
			}
		}
	}
	sources := make([]backupx.SourceSpec, 0, len(job.SourceItems))
	for _, src := range s.jobSpecOf(job).Sources {
		switch src.Kind {
		case storecron.SourceSiteDir:
			sources = append(sources, src)
		case storecron.SourceDatabase:
			if src.Engine == "mongodb" || src.Database != "" {
				sources = append(sources, src)
				continue
			}
			expanded := false
			if manifest != nil {
				for _, m := range manifest.Sources {
					if m.Kind == storecron.SourceDatabase && m.InstanceID == src.InstanceID {
						sources = append(sources, m)
						expanded = true
					}
				}
			}
			if expanded {
				continue
			}
			// 自产物清单展开（db-{实例名}-{库名}.sql.gz）。
			prefix := "db/db-" + sanitizeLabel(src.InstanceName) + "-"
			for _, f := range run.Files {
				if !strings.HasPrefix(f.Name, prefix) || !strings.HasSuffix(f.Name, ".sql.gz") {
					continue
				}
				db := strings.TrimSuffix(strings.TrimPrefix(f.Name, prefix), ".sql.gz")
				cp := src
				cp.Database, cp.Ref = db, backupx.DBRef(src.InstanceName, db)
				sources = append(sources, cp)
			}
		}
	}
	if len(sources) == 0 {
		return nil, backupx.ErrArtifactMissing
	}
	return sources, nil
}

// sanitizeLabel 与 backupx 产物命名同构（实例名/库名文件名安全化）。
func sanitizeLabel(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "x"
	}
	return b.String()
}

func copyFile(dst, src string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// ---- S3 代际轮转修复（§4.2.6）----

// deleteS3Unreachable 轮转产物清理：对被删记录（victims）与既有孤儿记录，只删除
// 不被任何保留记录引用的对象（保留记录=任务现存 success 记录）；仍被引用的对象
// 连同其记录保留（记录收窄为剩余键）。记录侧轮转语义不变（D-09）。
func (s *Service) deleteS3Unreachable(ctx context.Context, jobID int64, victims []int64) error {
	gens, err := s.s3Generations(ctx, jobID, 0)
	if err != nil {
		return err
	}
	victimSet := make(map[int64]bool, len(victims))
	for _, id := range victims {
		victimSet[id] = true
	}
	inDB := make(map[int64]bool)
	if runs, _, err := s.store.Run().Search(ctx, storecron.RunFilter{JobID: &jobID, Status: storecron.StatusSuccess}, 0, 100000); err == nil {
		for _, r := range runs {
			inDB[r.ID] = true
		}
	}
	type objKey struct {
		gen  int64
		name string
	}
	reachable := make(map[objKey]bool)
	indexCache := make(map[int64][]dirSig)
	for ri := range gens {
		if victimSet[gens[ri].runID] || !inDB[gens[ri].runID] {
			continue // 仅保留记录产生可达性
		}
		for _, f := range gens[ri].files {
			reachable[objKey{gens[ri].runID, f}] = true
		}
		j := ri
		for j >= 0 && !gens[j].has("index.json") {
			j--
		}
		if j < 0 {
			continue
		}
		reachable[objKey{gens[j].runID, "index.json"}] = true
		idx, ok := indexCache[gens[j].runID]
		if !ok {
			idx, err = s.pullS3Index(ctx, gens[j].runID)
			if err != nil {
				return fmt.Errorf("cronback: s3 rotation read index of %d: %w", gens[j].runID, err)
			}
			indexCache[gens[j].runID] = idx
		}
		for _, f := range idx {
			for g := ri; g >= 0; g-- {
				if gens[g].has(f.Rel) {
					reachable[objKey{gens[g].runID, f.Rel}] = true
					break
				}
			}
		}
	}
	var firstErr error
	for gi := range gens {
		g := gens[gi]
		if !victimSet[g.runID] && inDB[g.runID] {
			continue
		}
		var keep []string
		var drop []string
		for _, f := range g.files {
			if reachable[objKey{g.runID, f}] {
				keep = append(keep, f)
			} else {
				drop = append(drop, f)
			}
		}
		if len(drop) == 0 {
			continue
		}
		rec, err := s.readS3RunRecord(g.runID)
		if err != nil {
			continue
		}
		secret, err := s.unsealSecret(rec.SecretEnc)
		if err != nil {
			firstErr = err
			continue
		}
		api, err := s.dialS3(s3Conn{Endpoint: rec.Endpoint, Bucket: rec.Bucket, Region: rec.Region,
			AccessKey: rec.AccessKey, Secret: secret})
		if err != nil {
			firstErr = err
			continue
		}
		failed := false
		for _, f := range drop {
			if err := api.Delete(ctx, rec.Prefix+"/"+f); err != nil && firstErr == nil {
				firstErr, failed = err, true
			}
		}
		if failed {
			continue // 删除失败：记录保持原样，下次轮转重试收敛
		}
		if len(keep) == 0 {
			_ = os.Remove(filepath.Join(s.dataDir, "s3-runs", strconv.FormatInt(g.runID, 10)+".json"))
			continue
		}
		rec.Keys = make([]string, 0, len(keep))
		for _, f := range keep {
			rec.Keys = append(rec.Keys, rec.Prefix+"/"+f)
		}
		if err := s.writeS3RunRecord(g.runID, rec); err != nil {
			firstErr = err
		}
	}
	return firstErr
}

// RecoverS3Orphans 启动收敛（§4.2.6）：扫描 s3-runs 目录中的孤儿记录（backup_run
// 行已被轮转删除），按任务归组后各做一次可达性收敛——此前整代删除中断残留、或
// 删除失败遗留的对象，均按「只删不可达对象」规则处理。返回收敛的任务数。
func (s *Service) RecoverS3Orphans(ctx context.Context) (int, error) {
	entries, err := os.ReadDir(filepath.Join(s.dataDir, "s3-runs"))
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, fmt.Errorf("cronback: read s3-runs dir: %w", err)
	}
	jobs := make(map[int64]bool)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		id, err := strconv.ParseInt(strings.TrimSuffix(e.Name(), ".json"), 10, 64)
		if err != nil {
			continue
		}
		if r, rerr := s.store.Run().GetByID(ctx, id); rerr != nil || r != nil {
			continue
		}
		rec, err := s.readS3RunRecord(id)
		if err != nil {
			continue
		}
		if jobID, ok := s3JobIDOfPrefix(rec.Prefix); ok {
			jobs[jobID] = true
		}
	}
	for jobID := range jobs {
		if err := s.deleteS3Unreachable(ctx, jobID, nil); err != nil {
			slog.WarnContext(ctx, "cronback: s3 orphan convergence", "jobId", jobID, "err", err)
		}
	}
	return len(jobs), nil
}
