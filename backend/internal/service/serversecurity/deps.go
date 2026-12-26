package serversecurity

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/journalx"
	"github.com/dougong/dougong/backend/internal/adapter/netlisten"
	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/service/audit"
)

// deps.go 定义本模块全部注入面（接口随消费者；生产实现在 main/适配层装配，
// 测试注入替身；D-27 全部系统命令与 OHS 可伪化）。

// AuditRecorder 是审计写入契约（account-auth OHS：AuditService.Record，R-03）。
type AuditRecorder interface {
	Record(ctx context.Context, e audit.Entry) error
}

// SysdGateway 是 systemd 操作契约（service-mgmt SysdGateway 共享适配层 +
// ReloadUnit 扩展，B.4；实现为 *sysd.Gateway）。
type SysdGateway interface {
	GetUnit(ctx context.Context, name string) (sysd.UnitDetail, error)
	StartUnit(ctx context.Context, name string) (sysd.JobResult, error)
	StopUnit(ctx context.Context, name string) (sysd.JobResult, error)
	RestartUnit(ctx context.Context, name string) (sysd.JobResult, error)
	ReloadUnit(ctx context.Context, name string) (sysd.JobResult, error)
	EnableUnit(ctx context.Context, name string) error
	DisableUnit(ctx context.Context, name string) error
}

// JournalGateway 是系统日志只读契约（service-mgmt JournalGateway 复用，B.4；
// 实现为 *journalx.Gateway，fail2ban 日志回退读取）。
type JournalGateway interface {
	Read(ctx context.Context, unit, afterCursor string, limit int) ([]journalx.Entry, error)
}

// AllowancePortCheck 是端口放行查询入参。
type AllowancePortCheck struct {
	Port     uint16
	Protocol string
}

// AllowancePortResult 是端口放行查询结果。
type AllowancePortResult struct {
	Port         uint16
	Protocol     string
	Allowed      bool
	Backend      string
	MatchedRules []string
}

// PortComparisonItem 是监听端口与防火墙放行对照条目。
type PortComparisonItem struct {
	Port        int
	Protocol    string
	Address     string
	Process     *string
	Allowed     bool
	Backend     string
	RuleSummary *string
}

// FirewallPortComparison 是监听端口与防火墙放行对照结果。
type FirewallPortComparison struct {
	BackendType    string
	FirewallActive bool
	Items          []PortComparisonItem
}

// FirewallAllowanceGateway 是 firewall 只读 OHS 消费契约（B.3）。
type FirewallAllowanceGateway interface {
	PortAllowStatus(ctx context.Context, checks []AllowancePortCheck) ([]AllowancePortResult, error)
	ListenPortComparison(ctx context.Context) (FirewallPortComparison, error)
}

// SystemChannelInfo 是系统包通道探测结论（B.5）。
type SystemChannelInfo struct {
	Family    string
	Available bool
	Reason    string
}

// UpgradablePackage 是可升级系统包条目（B.5）。
type UpgradablePackage struct {
	Name             string
	CurrentVersion   string
	CandidateVersion string
	Source           string
	Origin           string
	IsSecurity       bool
	Summary          string
}

// SystemPackageResult 是逐包安装/升级结果（B.5）。
type SystemPackageResult struct {
	Name           string
	CurrentVersion string
	TargetVersion  string
	Result         string
	Error          string
}

// SystemInstallResult 是系统包安装结果（B.5）。
type SystemInstallResult struct {
	Packages   []SystemPackageResult
	OutputTail string
}

// SystemPackageGateway 是 env-mgmt 系统包通道 OHS 消费契约（B.5）。
type SystemPackageGateway interface {
	DetectSystemChannel() SystemChannelInfo
	RefreshIndex(ctx context.Context) error
	ListUpgradable(ctx context.Context) ([]UpgradablePackage, error)
	InstallSystemPackages(ctx context.Context, names []string, onOutput func(string)) (SystemInstallResult, error)
	QueryInstalled(ctx context.Context, pkgName string) (installed bool, version string, err error)
}

// ListenPortSource 是监听端口实况只读取数契约（与 firewall 同源
// netlisten.Source；用于 SSH 新端口占用检查与 authorized_keys 无关）。
type ListenPortSource interface {
	List(ctx context.Context) ([]netlisten.ListenPort, error)
}

// ExecRunner 是外部命令执行契约（R-08：参数数组，禁 shell 拼接）。生产实现
// 为 OSRunner（exec.CommandContext + 字面量参数数组）；测试注入伪执行器。
type ExecRunner interface {
	Run(ctx context.Context, env map[string]string, name string, args ...string) (string, error)
	RunStdin(ctx context.Context, env map[string]string, name string, args []string, stdin string) (string, error)
	LookPath(name string) error
}

// FileMeta 是文件元数据（含属主信息；HasOwner=false 表示平台/实现无法提供）。
type FileMeta struct {
	Mode      fs.FileMode
	Size      int64
	IsDir     bool
	IsRegular bool
	IsSymlink bool
	OwnerUID  int
	OwnerGID  int
	HasOwner  bool
}

// DirEntry 是目录项（不跟随符号链接）。
type DirEntry struct {
	Name      string
	IsDir     bool
	IsRegular bool
	IsSymlink bool
}

// FileSystem 是白名单文件读写抽象（生产 OSFS，测试 memFS）。所有路径为
// 逻辑绝对路径（如 /etc/ssh/sshd_config）；OSFS 的 root 仅用于测试隔离。
type FileSystem interface {
	ReadFile(path string) ([]byte, error)
	ReadFileTail(path string, maxBytes int64) ([]byte, error)
	Stat(path string) (FileMeta, error)
	Lstat(path string) (FileMeta, error)
	ReadDir(path string) ([]DirEntry, error)
	WriteFile(path string, data []byte, perm fs.FileMode) error
	WriteFileAtomic(path string, data []byte, perm fs.FileMode) error
	MkdirAll(path string, perm fs.FileMode) error
	Chmod(path string, mode fs.FileMode) error
	Chown(path string, uid, gid int) error
	Remove(path string) error
	RemoveAll(path string) error
	Rename(oldpath, newpath string) error
	EvalSymlinks(path string) (string, error)
	WritableDir(path string) bool
}

// Platform 是平台支持探测结论（非 Linux / 无 systemd → SEC_002）。
type Platform struct {
	Supported bool
	Reason    string
}

// DefaultPlatform 探测当前运行环境：Linux 且存在 /run/systemd/system。
func DefaultPlatform() Platform {
	if runtime.GOOS != "linux" {
		return Platform{Supported: false, Reason: "unsupported_os"}
	}
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		return Platform{Supported: false, Reason: "systemd_unavailable"}
	}
	return Platform{Supported: true}
}

// OSRunner 是 ExecRunner 的生产实现（exec.CommandContext 参数数组 R-08；
// stdout+stderr 合并输出；ctx 超时终止子进程）。
type OSRunner struct{}

// Run 执行外部命令（环境变量仅追加给定键值）。
func (OSRunner) Run(ctx context.Context, env map[string]string, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...) // R-08：参数数组，不经 shell
	return runCommand(ctx, cmd, env, nil)
}

// RunStdin 执行外部命令并经标准输入传入数据（密码仅 stdin，不进 argv/env）。
func (OSRunner) RunStdin(ctx context.Context, env map[string]string, name string, args []string, stdin string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...) // R-08：参数数组，不经 shell
	return runCommand(ctx, cmd, env, strings.NewReader(stdin))
}

// LookPath 校验可执行文件存在性（exec.LookPath，不执行命令）。
func (OSRunner) LookPath(name string) error {
	if _, err := exec.LookPath(name); err != nil {
		return fmt.Errorf("lookpath %s: %w", name, err)
	}
	return nil
}

func runCommand(ctx context.Context, cmd *exec.Cmd, env map[string]string, stdin io.Reader) (string, error) {
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	if stdin != nil {
		cmd.Stdin = stdin
	}
	if len(env) > 0 {
		base := cmd.Environ()
		for k, v := range env {
			base = append(base, k+"="+v)
		}
		cmd.Env = base
	}
	err := cmd.Run()
	out := buf.String()
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return out, fmt.Errorf("%s: %w", cmd.Args[0], ctxErr)
		}
		return out, fmt.Errorf("%s: %w", cmd.Args[0], err)
	}
	return out, nil
}

// OSFS 是 FileSystem 的生产实现；root 非空时把逻辑路径映射到 root 之下
// （仅测试隔离用，生产 root 为空操作真实系统路径）。
type OSFS struct{ root string }

// NewOSFS 构造 OS 文件系统实现（root 为空=真实系统根）。
func NewOSFS(root string) *OSFS { return &OSFS{root: root} }

func (f *OSFS) resolve(logical string) string {
	if f.root == "" {
		return logical
	}
	return filepath.Join(f.root, filepath.FromSlash(logical))
}

// ReadFile 读取整个文件。
func (f *OSFS) ReadFile(path string) ([]byte, error) {
	data, err := os.ReadFile(f.resolve(path))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return data, nil
}

// ReadFileTail 读取文件末尾至多 maxBytes 字节。
func (f *OSFS) ReadFileTail(path string, maxBytes int64) ([]byte, error) {
	fh, err := os.Open(f.resolve(path))
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = fh.Close() }()
	info, err := fh.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", path, err)
	}
	size := info.Size()
	offset := int64(0)
	if maxBytes > 0 && size > maxBytes {
		offset = size - maxBytes
	}
	if offset > 0 {
		if _, err := fh.Seek(offset, io.SeekStart); err != nil {
			return nil, fmt.Errorf("seek %s: %w", path, err)
		}
	}
	data, err := io.ReadAll(fh)
	if err != nil {
		return nil, fmt.Errorf("read tail %s: %w", path, err)
	}
	return data, nil
}

// Stat 读取元数据（跟随符号链接）。
func (f *OSFS) Stat(path string) (FileMeta, error) {
	info, err := os.Stat(f.resolve(path))
	if err != nil {
		return FileMeta{}, err
	}
	meta := FileMeta{
		Mode: info.Mode(), Size: info.Size(), IsDir: info.IsDir(),
		IsRegular: info.Mode().IsRegular(), IsSymlink: false,
	}
	osFillOwner(&meta, info)
	return meta, nil
}

// Lstat 读取元数据（不跟随符号链接，识别 symlink）。
func (f *OSFS) Lstat(path string) (FileMeta, error) {
	info, err := os.Lstat(f.resolve(path))
	if err != nil {
		return FileMeta{}, err
	}
	link := info.Mode()&os.ModeSymlink != 0
	meta := FileMeta{
		Mode: info.Mode(), Size: info.Size(), IsDir: info.IsDir(),
		IsRegular: info.Mode().IsRegular() && !link, IsSymlink: link,
	}
	if !link {
		osFillOwner(&meta, info)
	}
	return meta, nil
}

// ReadDir 列出目录项（不跟随符号链接）。
func (f *OSFS) ReadDir(path string) ([]DirEntry, error) {
	entries, err := os.ReadDir(f.resolve(path))
	if err != nil {
		return nil, err
	}
	out := make([]DirEntry, 0, len(entries))
	for _, e := range entries {
		link := e.Type()&os.ModeSymlink != 0
		out = append(out, DirEntry{
			Name: e.Name(), IsDir: e.IsDir(),
			IsRegular: e.Type().IsRegular() && !link, IsSymlink: link,
		})
	}
	return out, nil
}

// WriteFile 写文件（非原子，备份/临时文件用）。
func (f *OSFS) WriteFile(path string, data []byte, perm fs.FileMode) error {
	if err := os.WriteFile(f.resolve(path), data, perm); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := os.Chmod(f.resolve(path), perm); err != nil {
		return fmt.Errorf("chmod %s: %w", path, err)
	}
	return nil
}

// WriteFileAtomic 同目录临时文件原子写（临时文件 → chmod → rename）。
func (f *OSFS) WriteFileAtomic(path string, data []byte, perm fs.FileMode) error {
	target := f.resolve(path)
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".dougong-*.tmp")
	if err != nil {
		return fmt.Errorf("atomic write %s: create temp: %w", path, err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("atomic write %s: write temp: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("atomic write %s: close temp: %w", path, err)
	}
	if err := os.Chmod(tmpName, perm); err != nil {
		return fmt.Errorf("atomic write %s: chmod temp: %w", path, err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		return fmt.Errorf("atomic write %s: rename: %w", path, err)
	}
	cleanup = false
	return nil
}

// MkdirAll 创建目录并确保权限。
func (f *OSFS) MkdirAll(path string, perm fs.FileMode) error {
	target := f.resolve(path)
	if err := os.MkdirAll(target, perm); err != nil {
		return fmt.Errorf("mkdir %s: %w", path, err)
	}
	if err := os.Chmod(target, perm); err != nil {
		return fmt.Errorf("chmod dir %s: %w", path, err)
	}
	return nil
}

// Chmod 修改权限。
func (f *OSFS) Chmod(path string, mode fs.FileMode) error {
	if err := os.Chmod(f.resolve(path), mode); err != nil {
		return fmt.Errorf("chmod %s: %w", path, err)
	}
	return nil
}

// Chown 修改属主（非 Unix 平台返回错误）。
func (f *OSFS) Chown(path string, uid, gid int) error {
	if err := osChown(f.resolve(path), uid, gid); err != nil {
		return fmt.Errorf("chown %s: %w", path, err)
	}
	return nil
}

// Remove 删除文件。
func (f *OSFS) Remove(path string) error { return os.Remove(f.resolve(path)) }

// RemoveAll 递归删除路径（备份裁剪用）。
func (f *OSFS) RemoveAll(path string) error { return os.RemoveAll(f.resolve(path)) }

// Rename 重命名/原子替换。
func (f *OSFS) Rename(oldpath, newpath string) error {
	if err := os.Rename(f.resolve(oldpath), f.resolve(newpath)); err != nil {
		return fmt.Errorf("rename %s -> %s: %w", oldpath, newpath, err)
	}
	return nil
}

// EvalSymlinks 解析符号链接并返回逻辑路径（root 下路径去掉 root 前缀）。
func (f *OSFS) EvalSymlinks(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(f.resolve(path))
	if err != nil {
		return "", err
	}
	if f.root != "" {
		rel, rerr := filepath.Rel(f.root, resolved)
		if rerr != nil {
			return "", fmt.Errorf("rel %s: %w", path, rerr)
		}
		return "/" + filepath.ToSlash(rel), nil
	}
	return filepath.ToSlash(resolved), nil
}

// WritableDir 判断目录存在且具备写权限位。
func (f *OSFS) WritableDir(path string) bool {
	meta, err := f.Stat(path)
	if err != nil || !meta.IsDir {
		return false
	}
	return meta.Mode.Perm()&0o222 != 0
}

// contextWithTimeout 是内部超时包装辅助。
func contextWithTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if d <= 0 {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, d)
}

// errIsNotExist 判断错误是否为文件不存在（跨 FS 实现）。
func errIsNotExist(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || os.IsNotExist(err)
}
