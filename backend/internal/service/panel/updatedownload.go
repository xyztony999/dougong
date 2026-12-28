package panel

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/dougong/dougong/backend/internal/store"
)

// updatedownload.go 是在线更新下载与校验链（api-panel-core.md v3.8 D-P30）：
// 异步受理（POST /panel/update/download 立即返回 status 视图）→ 取 Releases latest
// → 下载三件（安装包 / sha256sums.txt / 签名包）→ sha256 → Sigstore 离线校验 →
// 包结构（只允许根目录一个常规文件）→ 可执行性预检（version 与 migrations-list）
// → 回滚安全判定（PANEL_025）。任一步失败即中止并清理暂存、不自动重试；唯一例外
// 为回滚安全不通过——暂存与 STAGED 标记保留供查看结论。

// StartUpdateDownload POST /panel/update/download（admin）：同步校验（PANEL_016 /
// PANEL_017）→ 清理旧暂存 → 置 downloading → 启动异步任务 → 返回 status 视图。
func (s *Service) StartUpdateDownload(ctx context.Context, actor *authsvc.Identity) (*UpdateStatusView, error) {
	cfg, err := s.st.Config().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("panel: download get config: %w", err)
	}
	if !cfg.OnlineUpdate {
		return nil, errcode.ErrOnlineUpdateDisabled // PANEL_016
	}
	u := s.upd
	if u.dataDir == "" {
		return nil, errcode.ErrInternal.WithData(map[string]any{"reason": "update data dir not configured"})
	}
	if st, busy := s.updateBusyState(); busy {
		return nil, errcode.ErrUpdateInProgress.WithData(map[string]any{"state": st}) // PANEL_017
	}
	// 清理旧暂存（含上次因 PANEL_025 保留的暂存，D-P34）。
	if err := os.RemoveAll(u.stagingDir()); err != nil {
		return nil, fmt.Errorf("panel: clean staging: %w", err)
	}
	u.beginDownload()
	go s.runUpdateDownloadSafely(actor)
	return s.UpdateStatus(ctx)
}

// runUpdateDownloadSafely 异步下载任务入口（panic 隔离；不随请求上下文取消）。
func (s *Service) runUpdateDownloadSafely(actor *authsvc.Identity) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("panel: update download panic", "panic", r)
			_ = os.RemoveAll(s.upd.stagingDir())
			s.upd.setFailed(UpdateStageDownload, "PANEL_020", "内部错误（panic 已隔离）")
		}
	}()
	s.runUpdateDownload(actor)
}

// runUpdateDownload 下载 → 五步校验 → 暂存落盘 / 失败态（D-P30③）。
func (s *Service) runUpdateDownload(actor *authsvc.Identity) {
	u := s.upd
	timeout := u.downloadTimeout
	if timeout <= 0 {
		timeout = UpdateDownloadTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	staging := u.stagingDir()
	// 下载与解包在 update/ 根的临时工作目录进行（与 staging/ 分开：清理旧暂存不
	// 影响在途工作文件；成功后仅把成品移入 staging/）。
	workDir := filepath.Join(u.root(), updateTmpPrefix+fmt.Sprintf("%d", time.Now().UnixNano()))
	tmpDir := workDir
	fail := func(stage, code, reason string) {
		_ = os.RemoveAll(staging)
		_ = os.RemoveAll(workDir)
		u.setFailed(stage, code, clipReason(reason))
	}
	if err := ensurePrivateDir(tmpDir); err != nil {
		fail(UpdateStageDownload, "PANEL_020", "创建暂存目录失败: "+err.Error())
		return
	}

	// ① 最新 release 元数据（版本号 + 资产清单）。
	rel, err := s.fetchLatestRelease(ctx)
	if err != nil {
		fail(UpdateStageDownload, "PANEL_020", "获取版本发布信息失败: "+err.Error())
		return
	}
	version := normalizeUpdateVersion(rel.TagName)
	if version == "" {
		fail(UpdateStageDownload, "PANEL_020", "发布信息缺少版本号")
		return
	}
	arch := runtime.GOARCH
	pkgName := fmt.Sprintf(updateReleaseAssetFmt, arch)
	// tar.gz 根目录内的唯一文件名是二进制名 dougong-linux-{arch}（不带 .tar.gz 后缀；
	// 与 .github/workflows/release.yml 的打包命令一致）。
	binName := strings.TrimSuffix(pkgName, ".tar.gz")
	bundleName := pkgName + updateBundleSuffix
	assets := make(map[string]ReleaseAsset, len(rel.Assets))
	for _, a := range rel.Assets {
		assets[a.Name] = a
	}
	for _, name := range []string{pkgName, updateSHA256SumsName, bundleName} {
		if _, ok := assets[name]; !ok {
			fail(UpdateStageDownload, "PANEL_020",
				fmt.Sprintf("发布版本 %s 缺少当前架构（%s）资产 %s", rel.TagName, arch, name))
			return
		}
	}
	urlFor := func(name string) string {
		if u.downloadBaseURL != "" {
			return strings.TrimRight(u.downloadBaseURL, "/") + "/" + name
		}
		return assets[name].URL
	}

	// ② 下载三件：安装包（≤64MB，带进度）、sha256sums.txt、签名包。
	pkgPath := filepath.Join(tmpDir, pkgName)
	if derr := s.downloadAsset(ctx, urlFor(pkgName), pkgPath, UpdatePackageMaxBytes, func(recv, total int64) {
		u.setProgress(recv, total)
	}); derr != nil {
		fail(UpdateStageDownload, "PANEL_020", "下载安装包失败: "+derr.Error())
		return
	}
	sumsPath := filepath.Join(tmpDir, updateSHA256SumsName)
	if derr := s.downloadAsset(ctx, urlFor(updateSHA256SumsName), sumsPath, updateSecondaryMaxBytes, nil); derr != nil {
		fail(UpdateStageDownload, "PANEL_020", "下载 sha256sums.txt 失败: "+derr.Error())
		return
	}
	bundlePath := filepath.Join(tmpDir, bundleName)
	if derr := s.downloadAsset(ctx, urlFor(bundleName), bundlePath, updateSecondaryMaxBytes, nil); derr != nil {
		fail(UpdateStageDownload, "PANEL_020", "下载签名包失败: "+derr.Error())
		return
	}
	u.setVerifying()

	// ③ sha256：安装包摘要与 sha256sums.txt 对应行一致（清单只作快速比对）。
	sumsRaw, rerr := os.ReadFile(sumsPath)
	if rerr != nil {
		fail(UpdateStageSHA256, "PANEL_019", "读取 sha256sums.txt 失败: "+rerr.Error())
		return
	}
	expected, ok := parseSHA256Sums(sumsRaw, pkgName)
	if !ok {
		fail(UpdateStageSHA256, "PANEL_019", "sha256sums.txt 中未找到 "+pkgName+" 的摘要")
		return
	}
	actual, size, herr := sha256File(pkgPath)
	if herr != nil {
		fail(UpdateStageSHA256, "PANEL_019", "计算安装包 sha256 失败: "+herr.Error())
		return
	}
	if !strings.EqualFold(actual, expected) {
		fail(UpdateStageSHA256, "PANEL_019", "安装包 sha256 与 sha256sums.txt 不一致")
		return
	}

	// ④ Sigstore 离线校验：被签名摘要 = 安装包 sha256；身份 = release.yml@refs/tags/{tag}；
	// 颁发方 = GitHub Actions OIDC。
	bundleJSON, berr := os.ReadFile(bundlePath)
	if berr != nil {
		fail(UpdateStageSigstore, "PANEL_019", "读取签名包失败: "+berr.Error())
		return
	}
	verify, verr := s.ensureVerifier()
	if verr != nil {
		fail(UpdateStageSigstore, "PANEL_019", "初始化 Sigstore 校验器失败: "+verr.Error())
		return
	}
	identity := fmt.Sprintf(sigstoreIdentityFmt, u.repo, strings.TrimSpace(rel.TagName))
	if err := verify(ctx, bundleJSON, actual, identity, sigstoreGitHubIssuer); err != nil {
		fail(UpdateStageSigstore, "PANEL_019", "Sigstore 签名校验失败: "+err.Error())
		return
	}

	// ⑤ 包结构：解包后只允许根目录一个常规文件 dougong-linux-{arch}（拒绝符号链接、
	// 绝对路径、上跳路径与其他条目）。
	binTmp := filepath.Join(tmpDir, "extracted")
	if err := extractUpdatePackage(pkgPath, binTmp, binName, UpdateBinaryMaxBytes); err != nil {
		fail(UpdateStagePackage, "PANEL_019", err.Error())
		return
	}

	// ⑥ 可执行性预检：version（须等于 tag 对应版本）与 migrations-list（内嵌迁移清单）。
	probeCtx, pcancel := context.WithTimeout(ctx, 30*time.Second)
	out, perr := s.runTargetBinary(probeCtx, binTmp, "version")
	pcancel()
	if perr != nil {
		fail(UpdateStageExecutable, "PANEL_019", "目标版本可执行文件无法运行 version 子命令: "+perr.Error())
		return
	}
	binVer := parseVersionOutput(out)
	if normalizeUpdateVersion(binVer) != version {
		fail(UpdateStageExecutable, "PANEL_019",
			fmt.Sprintf("目标版本自报版本号 %q 与发布版本 %s 不一致", binVer, version))
		return
	}
	probeCtx, pcancel = context.WithTimeout(ctx, 30*time.Second)
	out, perr = s.runTargetBinary(probeCtx, binTmp, "migrations-list")
	pcancel()
	if perr != nil {
		fail(UpdateStageExecutable, "PANEL_019", "目标版本可执行文件无法运行 migrations-list 子命令: "+perr.Error())
		return
	}
	targetMigs := parseMigrationsListOutput(out)
	curMigs, merr := store.Migrations()
	if merr != nil {
		fail(UpdateStageExecutable, "PANEL_019", "读取当前内嵌迁移清单失败: "+merr.Error())
		return
	}
	curSet := make(map[string]bool, len(curMigs))
	for _, m := range curMigs {
		curSet[m.ID] = true
	}
	newMigs := []UpdateMigrationItem{}
	notSafe := false
	for _, tm := range targetMigs {
		if curSet[tm.ID] {
			continue
		}
		newMigs = append(newMigs, tm)
		if !store.MigrationAdditive(tm.Kind) {
			notSafe = true
		}
	}

	// ⑦ 回滚安全门槛（PANEL_025）：新增迁移必须全部为纯新增（建表 / 加列 / 建索引 /
	// 建视图）；否则暂存与 STAGED 标记保留供查看结论（rollbackSafe=false）。
	verifiedAt := s.now().Format(time.RFC3339)
	if notSafe {
		_ = os.RemoveAll(staging)
		if err := ensurePrivateDir(staging); err != nil {
			fail(UpdateStageRollbackSafe, "PANEL_019", "创建暂存目录失败: "+err.Error())
			return
		}
		if err := moveFile(binTmp, u.stagedBinaryPath(), 0o755); err != nil {
			fail(UpdateStageRollbackSafe, "PANEL_019", "写入暂存文件失败: "+err.Error())
			return
		}
		marker := updateStagedMarker{
			Version: version, SizeBytes: size, SHA256: actual, VerifiedAt: verifiedAt,
			Checks:       UpdateStagedChecks{SHA256: true, Sigstore: true, Package: true, Executable: true, RollbackSafe: false},
			RollbackSafe: false, Migrations: newMigs,
		}
		if err := writeJSONFile(u.stagedMarkerPath(), marker); err != nil {
			_ = os.RemoveAll(staging)
			fail(UpdateStageRollbackSafe, "PANEL_019", "写入暂存标记失败: "+err.Error())
			return
		}
		_ = os.RemoveAll(workDir)
		u.setFailed(UpdateStageRollbackSafe, "PANEL_025",
			"目标版本包含非纯新增数据库迁移，不能在面板内安装或回退，请经服务器终端执行安装脚本升级")
		return
	}

	// ⑧ 全部通过：暂存落 update/staging/（可执行文件 + STAGED 标记）→ state=ready →
	// 审计 panel_update_downloaded（source=web，detail={version, sha256, checks}）。
	_ = os.RemoveAll(staging)
	if err := ensurePrivateDir(staging); err != nil {
		fail(UpdateStageExecutable, "PANEL_019", "创建暂存目录失败: "+err.Error())
		return
	}
	if err := moveFile(binTmp, u.stagedBinaryPath(), 0o755); err != nil {
		fail(UpdateStageExecutable, "PANEL_019", "写入暂存文件失败: "+err.Error())
		return
	}
	marker := updateStagedMarker{
		Version: version, SizeBytes: size, SHA256: actual, VerifiedAt: verifiedAt,
		Checks:       UpdateStagedChecks{SHA256: true, Sigstore: true, Package: true, Executable: true, RollbackSafe: true},
		RollbackSafe: true,
	}
	if err := writeJSONFile(u.stagedMarkerPath(), marker); err != nil {
		fail(UpdateStageExecutable, "PANEL_019", "写入暂存标记失败: "+err.Error())
		return
	}
	_ = os.RemoveAll(workDir)
	if err := s.st.Audit().Append(ctx, auditEntry(actor, ActionPanelUpdateDownloaded, ObjectTypePanelUpdate,
		map[string]any{"version": version, "sha256": actual, "checks": marker.Checks}), s.now()); err != nil {
		slog.WarnContext(ctx, "panel: audit panel_update_downloaded", "err", err)
	}
	u.setReady()
}

// fetchLatestRelease 取最新 release 元数据：优先既有版本源适配器（检查与下载共用，
// 须实现 ReleaseSource）；未实现时回落 GitHubReleaseSource（update.api_base_url）。
func (s *Service) fetchLatestRelease(ctx context.Context) (*ReleaseInfo, error) {
	if rs, ok := s.source.(ReleaseSource); ok && rs != nil {
		return rs.LatestRelease(ctx)
	}
	src := &GitHubReleaseSource{BaseURL: s.upd.apiBaseURL, Repo: s.upd.repo}
	return src.LatestRelease(ctx)
}

// updateHTTPClient 下载用 HTTP 客户端（总超时由任务 ctx 控制；不跟随非 https 重定向）。
func (s *Service) updateHTTPClient() *http.Client {
	if s.upd.httpClient != nil {
		return s.upd.httpClient
	}
	return &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if !strings.HasPrefix(req.URL.String(), "https://") {
				return errors.New("redirect to non-https URL refused")
			}
			return nil
		},
	}
}

// downloadAsset 下载单个资产到 dst（大小上限 maxBytes；仅 https；progress 非空时
// 按块回报已收字节与 ContentLength）。
func (s *Service) downloadAsset(ctx context.Context, rawURL, dst string, maxBytes int64, progress func(recv, total int64)) error {
	if !strings.HasPrefix(strings.TrimSpace(rawURL), "https://") {
		return errors.New("下载地址必须以 https 开头")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/octet-stream")
	req.Header.Set("User-Agent", "dougong-panel-update")
	resp, err := s.updateHTTPClient().Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载源返回 HTTP %d", resp.StatusCode)
	}
	total := resp.ContentLength
	if total > maxBytes {
		return fmt.Errorf("文件大小 %d 超过上限 %d 字节", total, maxBytes)
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	var received int64
	buf := make([]byte, 32<<10)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			received += int64(n)
			if received > maxBytes {
				_ = out.Close()
				_ = os.Remove(dst)
				return fmt.Errorf("文件超过大小上限 %d 字节", maxBytes)
			}
			if _, werr := out.Write(buf[:n]); werr != nil {
				_ = out.Close()
				return werr
			}
			if progress != nil {
				progress(received, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			_ = out.Close()
			_ = os.Remove(dst)
			return rerr
		}
	}
	if err := out.Close(); err != nil {
		return err
	}
	if total >= 0 && received != total {
		return fmt.Errorf("下载不完整：收到 %d / %d 字节", received, total)
	}
	if progress != nil {
		progress(received, total)
	}
	return nil
}

// parseSHA256Sums 从 sha256sums.txt 取指定文件名对应行的 sha256 摘要（十六进制）。
func parseSHA256Sums(raw []byte, asset string) (string, bool) {
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) == 2 && fields[1] == asset && len(fields[0]) == 64 {
			if _, err := hex.DecodeString(fields[0]); err == nil {
				return strings.ToLower(fields[0]), true
			}
		}
	}
	return "", false
}

// sha256File 计算文件 sha256（十六进制小写）与字节数。
func sha256File(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// extractUpdatePackage 校验并解包安装包（D-P30③ 包结构）：tar.gz 内只允许根目录
// 一个常规文件 wantName（容忍 "./" 前缀与根目录条目）；拒绝绝对路径、上跳路径、
// 符号链接 / 硬链接与其他任何条目；解出文件 ≤ maxBytes。
func extractUpdatePackage(archivePath, outPath, wantName string, maxBytes int64) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("打开安装包失败: %w", err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("安装包不是合法的 tar.gz: %w", err)
	}
	defer func() { _ = gz.Close() }()
	tr := tar.NewReader(gz)
	found := 0
	for {
		hdr, nerr := tr.Next()
		if errors.Is(nerr, io.EOF) {
			break
		}
		if nerr != nil {
			return fmt.Errorf("读取安装包失败: %w", nerr)
		}
		name := hdr.Name
		if strings.HasPrefix(name, "/") || strings.Contains(name, "\\") {
			return fmt.Errorf("安装包内含非法路径 %q", hdr.Name)
		}
		clean := path.Clean(name)
		if clean == ".." || strings.HasPrefix(clean, "../") {
			return fmt.Errorf("安装包内含上跳路径 %q", hdr.Name)
		}
		if hdr.Typeflag == tar.TypeDir && (clean == "." || clean == "") {
			continue // 根目录条目容错
		}
		if hdr.Typeflag != tar.TypeReg {
			return fmt.Errorf("安装包内含不允许的条目 %q（仅允许根目录一个常规文件）", hdr.Name)
		}
		if clean != wantName || found > 0 {
			return fmt.Errorf("安装包结构不符：根目录只允许一个文件 %s（发现 %q）", wantName, hdr.Name)
		}
		if hdr.Size > maxBytes {
			return fmt.Errorf("安装包内文件大小 %d 超过上限 %d 字节", hdr.Size, maxBytes)
		}
		if err := ensurePrivateDir(filepath.Dir(outPath)); err != nil {
			return err
		}
		out, cerr := os.OpenFile(outPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
		if cerr != nil {
			return fmt.Errorf("写出可执行文件失败: %w", cerr)
		}
		n, werr := io.Copy(out, io.LimitReader(tr, maxBytes+1))
		closeErr := out.Close()
		if werr != nil {
			return fmt.Errorf("解包失败: %w", werr)
		}
		if closeErr != nil {
			return fmt.Errorf("写出可执行文件失败: %w", closeErr)
		}
		if n > maxBytes {
			return fmt.Errorf("安装包内文件大小超过上限 %d 字节", maxBytes)
		}
		_ = os.Chmod(outPath, 0o755)
		found++
	}
	if found != 1 {
		return fmt.Errorf("安装包结构不符：未找到 %s", wantName)
	}
	return nil
}

// runTargetBinary 运行目标版本二进制的只读子命令（可执行性预检；测试可注入
// probeBinary 替身）。
func (s *Service) runTargetBinary(ctx context.Context, binPath string, args ...string) (string, error) {
	if s.upd.probeBinary != nil {
		return s.upd.probeBinary(ctx, binPath, args...)
	}
	cmd := exec.CommandContext(ctx, binPath, args...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg != "" {
			return out.String(), fmt.Errorf("%v: %s", err, msg)
		}
		return out.String(), err
	}
	return out.String(), nil
}

// parseVersionOutput 解析 `dougong version` 输出（"dougong {version} (commit …, built …)"）。
func parseVersionOutput(out string) string {
	fields := strings.Fields(strings.TrimSpace(out))
	if len(fields) >= 2 && fields[0] == "dougong" {
		return fields[1]
	}
	return ""
}

// parseMigrationsListOutput 解析 `dougong migrations-list` 输出（每行 "{id}\t{kind}"）。
func parseMigrationsListOutput(out string) []UpdateMigrationItem {
	items := []UpdateMigrationItem{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		// 首列为迁移文件名（NNN_*.sql），次列为机械判定类型；仅文件名一行时保守
		// 按 other 处理（无法证明为纯新增）。
		id := strings.TrimSuffix(strings.TrimSpace(parts[0]), ".sql")
		if id == "" {
			continue
		}
		kind := store.MigrationOther
		if len(parts) >= 2 && strings.TrimSpace(parts[1]) != "" {
			kind = strings.TrimSpace(parts[1])
		}
		items = append(items, UpdateMigrationItem{ID: id, Kind: kind})
	}
	return items
}

// moveFile 移动文件（跨设备时回落复制 + 删除）；目标权限强制为 mode。
func moveFile(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err != nil {
		if cerr := copyPlainFile(src, dst, mode); cerr != nil {
			return cerr
		}
		_ = os.Remove(src)
		return nil
	}
	return os.Chmod(dst, mode)
}
