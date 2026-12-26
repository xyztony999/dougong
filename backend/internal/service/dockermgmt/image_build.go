package dockermgmt

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
)

const imageBuildTimeout = 600 * time.Second
const imageBuildLogLimit = 200000

// ImageBuilder 在本机执行 docker build，把日志带回来。测试用假实现。
type ImageBuilder interface {
	BuildImage(ctx context.Context, dir string, tags []string) (imageID, logText string, err error)
}

// BuildImage POST /docker/image/build。只在本机构建，不推送到仓库。
func (s *Service) BuildImage(ctx context.Context, actor, dir, tag string) (*ImageBuildData, error) {
	fail := func(err error, detail map[string]any) error {
		s.auditFailure(ctx, actor, AuditImageBuilt, ObjectTypeImage, strings.TrimSpace(dir), detail, err)
		return err
	}
	real, err := resolveBuildDir(ctx, dir)
	if err != nil {
		return nil, fail(err, map[string]any{"dir": strings.TrimSpace(dir)})
	}
	tag = strings.TrimSpace(tag)
	if tag != "" && !ValidateImageRef(tag) {
		return nil, fail(errcode.ErrDkImageRefInvalid, map[string]any{"dir": real, "tag": tag})
	}
	builder := s.builder
	if builder == nil {
		builder = sdkImageBuilder{}
	}
	tags := []string{}
	if tag != "" {
		tags = []string{tag}
	}
	bctx, cancel := context.WithTimeout(ctx, imageBuildTimeout)
	defer cancel()
	imageID, logText, berr := builder.BuildImage(bctx, real, tags)
	logText = tailRunes(logText, imageBuildLogLimit)
	if berr != nil {
		return nil, fail(errcode.ErrDkDaemonExecFailed.WithData(map[string]any{
			"reason": berr.Error(), "log": logText,
		}), map[string]any{"dir": real, "tag": tag, "reason": berr.Error()})
	}
	s.recordAudit(ctx, auditEntry(actor, AuditImageBuilt, ObjectTypeImage, imageID,
		map[string]any{"dir": real, "tag": tag, "imageId": imageID}, audit.ResultSuccess))
	return &ImageBuildData{ImageID: imageID, Tag: tag, Log: logText}, nil
}

func resolveBuildDir(ctx context.Context, raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsRune(raw, 0) {
		return "", errcode.ErrDkInvalidParam.WithData(map[string]any{
			"field": "dir", "reason": i18n.T(ctx, "请填写含 Dockerfile 的目录",
				"Provide a directory containing a Dockerfile")})
	}
	if !filepath.IsAbs(raw) {
		return "", errcode.ErrDkInvalidParam.WithData(map[string]any{
			"field": "dir", "reason": i18n.T(ctx, "目录必须是绝对路径", "Directory must be an absolute path")})
	}
	clean := filepath.Clean(raw)
	if isFSRoot(clean) {
		return "", errcode.ErrDkInvalidParam.WithData(map[string]any{
			"field": "dir", "reason": i18n.T(ctx, "不要用磁盘根目录", "Do not use a filesystem root directory")})
	}
	real, err := filepath.EvalSymlinks(clean)
	if err != nil {
		return "", errcode.ErrDkInvalidParam.WithData(map[string]any{
			"field": "dir", "reason": i18n.T(ctx, "目录不存在或无法访问",
				"Directory does not exist or is inaccessible")})
	}
	info, err := os.Stat(real)
	if err != nil || !info.IsDir() {
		return "", errcode.ErrDkInvalidParam.WithData(map[string]any{
			"field": "dir", "reason": i18n.T(ctx, "目录不存在", "Directory does not exist")})
	}
	df := filepath.Join(real, "Dockerfile")
	st, err := os.Lstat(df)
	if err != nil || st.IsDir() || (!st.Mode().IsRegular() && st.Mode()&os.ModeSymlink == 0) {
		return "", errcode.ErrDkInvalidParam.WithData(map[string]any{
			"field": "dir", "reason": i18n.T(ctx, "这个目录里没有 Dockerfile",
				"There is no Dockerfile in this directory")})
	}
	if st.Mode()&os.ModeSymlink != 0 {
		target, err := filepath.EvalSymlinks(df)
		if err != nil || !pathUnder(target, real) {
			return "", errcode.ErrDkInvalidParam.WithData(map[string]any{
				"field": "dir", "reason": i18n.T(ctx, "Dockerfile 不能指向目录外面",
					"Dockerfile cannot point outside the directory")})
		}
	}
	return real, nil
}

func isFSRoot(p string) bool {
	p = filepath.Clean(p)
	if p == string(filepath.Separator) {
		return true
	}
	vol := filepath.VolumeName(p)
	rest := strings.TrimPrefix(p, vol)
	return vol != "" && (rest == `\` || rest == "/")
}

func pathUnder(path, ancestor string) bool {
	path = filepath.Clean(path)
	ancestor = filepath.Clean(ancestor)
	if path == ancestor {
		return true
	}
	sep := string(filepath.Separator)
	return strings.HasPrefix(strings.ToLower(path), strings.ToLower(ancestor+sep))
}

func tailRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[len(r)-n:])
}
