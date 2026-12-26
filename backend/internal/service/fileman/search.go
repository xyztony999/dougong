package fileman

import (
	"context"
	"errors"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/errcode"
)

// Search GET /files/entry/search（v1.3 D-21，admin+readonly）：目录内文件
// 搜索（不建索引、不跟随符号链接、上限截断标注）。查看类不审计。
func (s *Service) Search(ctx context.Context, path, q string, recursive bool) (*SearchData, error) {
	q = strings.TrimSpace(q)
	if q == "" || utf8.RuneCountInString(q) > SearchQueryMax {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"q", "搜索关键字须为 1~128 个字符", "Search query must be 1~128 characters"))
	}
	real, err := s.guard.Resolve(path)
	if err != nil {
		return nil, s.mapResolveErr(err, errcode.ErrFileEntryNotFound)
	}
	snap, err := s.gw.Stat(ctx, real)
	if err != nil {
		return nil, s.mapFSErr(err)
	}
	if snap.EntryType != TypeDirectory {
		return nil, errcode.ErrFileNotADirectory
	}
	excluded := s.guard.Snapshot().ExcludedDirs
	res, err := s.gw.SearchTree(ctx, real, q, recursive, SearchMaxResults, SearchMaxScanned, excluded)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, s.mapFSErr(err)
		}
		return nil, s.mapFSErr(err)
	}
	items := make([]EntryItem, 0, len(res.Items))
	for _, it := range res.Items {
		snap := it.Snapshot
		items = append(items, EntryItem{
			Name:       snap.Name,
			Path:       it.Path,
			EntryType:  snap.EntryType,
			Size:       snap.Size,
			Mode:       snap.Mode,
			OwnerUser:  snap.OwnerUser,
			OwnerGroup: snap.OwnerGroup,
			Mtime:      formatTS(snap.Mtime),
		})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Path < items[j].Path })
	return &SearchData{
		Path:         real,
		Q:            q,
		Recursive:    recursive,
		Items:        items,
		Total:        len(items),
		Truncated:    res.Truncated,
		ScannedCount: res.ScannedCount,
		GeneratedAt:  formatTS(s.clock()),
	}, nil
}

// Resolve GET /files/entry/resolve（v1.3 D-21，admin+readonly）：路径输入
// 跳转解析（限受管根、R-04 强制前置）。查看类不审计。
func (s *Service) Resolve(ctx context.Context, requestedPath string) (*ResolveData, error) {
	if err := validateResolvePath(requestedPath); err != nil {
		return nil, err
	}
	// 词汇层越界先行（guard.Resolve 内 scopeCheck 先于 EvalSymlinks，不探测
	// 受管根外路径存在性）。
	real, err := s.guard.Resolve(requestedPath)
	if err != nil {
		return nil, s.mapResolveErr(err, errcode.ErrFileEntryNotFound)
	}
	snap, err := s.gw.Stat(ctx, real)
	if err != nil {
		if errors.Is(err, ErrEntryNotExist) {
			return nil, errcode.ErrFileEntryNotFound
		}
		return nil, s.mapFSErr(err)
	}
	entryType := TypeFile
	if snap.EntryType == TypeDirectory {
		entryType = TypeDirectory
	}
	rootReal := s.guard.Snapshot().RootPath
	if resolved, rerr := filepath.EvalSymlinks(rootReal); rerr == nil {
		rootReal = resolved
	}
	var parent *string
	if !(entryType == TypeDirectory && filepath.Clean(real) == filepath.Clean(rootReal)) {
		p := filepath.Dir(real)
		if entryType == TypeDirectory && filepath.Clean(p) == filepath.Clean(real) {
			p = ""
		}
		if p != "" {
			parent = &p
		}
	}
	return &ResolveData{
		RequestedPath: requestedPath,
		Path:          real,
		EntryType:     entryType,
		Name:          filepath.Base(real),
		ParentPath:    parent,
	}, nil
}

// validateResolvePath 路径形态校验（D-21：绝对路径且无 `..`/`.` 段，FILE_001）。
func validateResolvePath(path string) error {
	if path == "" || strings.ContainsRune(path, 0) || !filepath.IsAbs(path) {
		return errcode.ErrFileInvalidPath
	}
	for _, seg := range strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == "." || seg == ".." {
			return errcode.ErrFileInvalidPath
		}
	}
	return nil
}
