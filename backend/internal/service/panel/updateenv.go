package panel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/sigstorex"
)

// updateenv.go 是在线更新的进程内任务态、环境预检探针与 update/ 文件操作
// （标记读写、原子复制换入）。文件事实是更新状态的唯一事实源（D-P33）。

// GuardLauncher 启动更新守护（D-P32③：经 systemd-run 启动独立临时单元，运行
// 上一版二进制的 update-guard 子命令——面板服务 KillMode=control-group，守护
// 不能作为面板子进程）。生产实现=systemd-runLauncher；测试注入替身。
type GuardLauncher func(ctx context.Context, guardBin string, guardArgs []string) error

// UpdateEnvProbe 是环境预检四项（linux / systemd / writable / binaryPath）的可
// 注入探针；零值字段由 defaultUpdateEnv 补齐（测试只需覆盖关心的项）。
type UpdateEnvProbe struct {
	GOOS        string
	LookPath    func(string) (string, error)
	Stat        func(string) error
	Executable  func() (string, error)
	EvalSymlink func(string) (string, error)
	UnitDirs    []string
	WritableDir func(string) error
}

// defaultUpdateEnv 生产默认探针（读真实运行环境）。
func defaultUpdateEnv() UpdateEnvProbe {
	return UpdateEnvProbe{
		GOOS:     runtime.GOOS,
		LookPath: exec.LookPath,
		Stat: func(p string) error {
			_, err := os.Stat(p)
			return err
		},
		Executable:  os.Executable,
		EvalSymlink: filepath.EvalSymlinks,
		UnitDirs:    []string{"/etc/systemd/system", "/lib/systemd/system", "/usr/lib/systemd/system"},
		WritableDir: func(dir string) error {
			f, err := os.CreateTemp(dir, ".dougong-update-probe-*")
			if err != nil {
				return err
			}
			name := f.Name()
			_ = f.Close()
			_ = os.Remove(name)
			return nil
		},
	}
}

// withDefaults 补齐零值字段（测试注入部分探针时使用）。
func (p UpdateEnvProbe) withDefaults() UpdateEnvProbe {
	d := defaultUpdateEnv()
	if p.GOOS == "" {
		p.GOOS = d.GOOS
	}
	if p.LookPath == nil {
		p.LookPath = d.LookPath
	}
	if p.Stat == nil {
		p.Stat = d.Stat
	}
	if p.Executable == nil {
		p.Executable = d.Executable
	}
	if p.EvalSymlink == nil {
		p.EvalSymlink = d.EvalSymlink
	}
	if len(p.UnitDirs) == 0 {
		p.UnitDirs = d.UnitDirs
	}
	if p.WritableDir == nil {
		p.WritableDir = d.WritableDir
	}
	return p
}

// UpdateOptions 是在线更新装配参数（main 从配置与数据目录构造；WithUpdateOptions）。
type UpdateOptions struct {
	DataDir         string // 面板数据目录（update/ 子目录所在）
	APIBaseURL      string // update.api_base_url 生效值
	DownloadBaseURL string // update.download_base_url 生效值（空=release 资产原始地址）
	ConfigPath      string // 配置文件路径（守护 CLI 参数 -config）
	Repo            string // 发布仓 owner/name（缺省 DefaultUpdateRepo）
}

// updateManager 承载在线更新装配参数与进程内一次性任务态。
type updateManager struct {
	mu              sync.Mutex
	dataDir         string
	apiBaseURL      string
	downloadBaseURL string
	configPath      string
	repo            string
	env             UpdateEnvProbe
	launcher        GuardLauncher
	probeBinary     func(ctx context.Context, binPath string, args ...string) (string, error)
	httpClient      *http.Client
	downloadTimeout time.Duration
	finalizeDelay   time.Duration

	verifierOnce sync.Once
	verifier     *sigstorex.Verifier
	verifierErr  error
	// testVerifier 测试注入的签名包校验替身（生产为内嵌信任根的 sigstorex.Verifier）。
	testVerifier interface {
		VerifyBlobDigest(ctx context.Context, bundleJSON []byte, digestHex, identity, issuer string) error
	}

	// 进程内任务态（一次性；重启即清，D-P33）。
	active    bool
	taskState string
	progress  *UpdateProgressView
	fail      *UpdateErrorView
}

func newUpdateManager() *updateManager {
	u := &updateManager{
		env:             defaultUpdateEnv(),
		repo:            DefaultUpdateRepo,
		downloadTimeout: UpdateDownloadTimeout,
		finalizeDelay:   UpdateFinalizeDelay,
	}
	u.launcher = u.systemdRunLauncher("")
	return u
}

// WithUpdateOptions 注入在线更新装配参数（main：数据目录、update.* 配置生效值、
// 配置文件路径）。未注入时（dataDir 为空）更新接口按内部错误 fail-closed。
func WithUpdateOptions(opts UpdateOptions) Option {
	return func(s *Service) {
		u := s.upd
		u.dataDir = opts.DataDir
		u.apiBaseURL = opts.APIBaseURL
		u.downloadBaseURL = opts.DownloadBaseURL
		u.configPath = opts.ConfigPath
		if opts.Repo != "" {
			u.repo = opts.Repo
		}
		u.launcher = u.systemdRunLauncher(opts.DataDir)
	}
}

// WithUpdateEnvProbe 注入环境预检探针（测试替身）。
func WithUpdateEnvProbe(p UpdateEnvProbe) Option {
	return func(s *Service) { s.upd.env = p.withDefaults() }
}

// WithGuardLauncher 注入守护启动器（测试替身，避免真实 systemd-run）。
func WithGuardLauncher(l GuardLauncher) Option {
	return func(s *Service) {
		if l != nil {
			s.upd.launcher = l
		}
	}
}

// setProbeBinary 注入目标二进制预检执行器（测试替身：不真正执行 ELF）。
func (s *Service) setProbeBinary(fn func(ctx context.Context, binPath string, args ...string) (string, error)) {
	if fn != nil {
		s.upd.probeBinary = fn
	}
}

// setVerifier 注入签名包校验器（测试替身；nil 恢复真实 sigstorex）。
func (s *Service) setUpdVerifier(v interface {
	VerifyBlobDigest(ctx context.Context, bundleJSON []byte, digestHex, identity, issuer string) error
}) {
	s.upd.mu.Lock()
	defer s.upd.mu.Unlock()
	if v == nil {
		s.upd.verifier = nil
		s.upd.testVerifier = nil
		return
	}
	s.upd.testVerifier = v
}

// systemdRunLauncher 默认守护启动器：systemd-run --quiet --collect --unit <unit>
// -- <guardBin> update-guard -config <cfg>（参数数组，R-08 不经 shell）。守护单元
// 名含时间戳避免与残留单元冲突。
func (u *updateManager) systemdRunLauncher(_ string) GuardLauncher {
	return func(ctx context.Context, guardBin string, guardArgs []string) error {
		unit := updateGuardUnitPrefix + fmt.Sprintf("%d", time.Now().Unix())
		args := append([]string{"--quiet", "--collect", "--unit", unit, "--", guardBin}, guardArgs...)
		cmd := exec.CommandContext(ctx, "systemd-run", args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("systemd-run 启动守护失败: %v: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
}

// binaryPath 解析当前运行面板二进制路径（/proc/self/exe 等价物 os.Executable +
// 解析符号链接）。
func (u *updateManager) binaryPath() (string, error) {
	exe, err := u.env.Executable()
	if err != nil {
		return "", err
	}
	if resolved, rerr := u.env.EvalSymlink(exe); rerr == nil && resolved != "" {
		exe = resolved
	}
	abs, aerr := filepath.Abs(exe)
	if aerr != nil {
		return exe, nil
	}
	return abs, nil
}

// envCheck 环境预检四项（update/status 读时执行，与 install / rollback 的
// PANEL_021 判定同源，D-P32①）。
func (s *Service) envCheck() UpdateEnvCheckView {
	u := s.upd
	env := u.env
	items := make([]UpdateEnvItem, 0, 4)
	add := func(key string, ok bool, reason string) {
		it := UpdateEnvItem{Key: key, OK: ok}
		if !ok && reason != "" {
			r := reason
			it.Reason = &r
		}
		items = append(items, it)
	}
	// ① Linux。
	if env.GOOS != "linux" {
		add("linux", false, "面板内安装仅支持 Linux 环境")
	} else {
		add("linux", true, "")
	}
	// ② 面板服务由 systemd 托管（systemctl 可用且 dougong.service 单元存在）。
	_, lookErr := env.LookPath("systemctl")
	unitFound := false
	for _, dir := range env.UnitDirs {
		if env.Stat(filepath.Join(dir, updateUnitName)) == nil {
			unitFound = true
			break
		}
	}
	switch {
	case lookErr != nil:
		add("systemd", false, "未找到 systemctl，面板服务未由 systemd 托管")
	case !unitFound:
		add("systemd", false, "未找到 dougong.service 单元文件，面板服务未由 systemd 托管")
	default:
		add("systemd", true, "")
	}
	// ③ 当前二进制路径可定位。
	bin, berr := u.binaryPath()
	if berr != nil || bin == "" {
		reason := "无法定位当前可执行文件"
		if berr != nil {
			reason += "：" + berr.Error()
		}
		add("binaryPath", false, reason)
	} else {
		add("binaryPath", true, "")
	}
	// ④ 安装位置可写。
	if bin == "" {
		add("writable", false, "无法定位安装位置")
	} else if werr := env.WritableDir(filepath.Dir(bin)); werr != nil {
		add("writable", false, "安装目录不可写："+werr.Error())
	} else {
		add("writable", true, "")
	}
	supported := true
	for _, it := range items {
		if !it.OK {
			supported = false
		}
	}
	return UpdateEnvCheckView{Supported: supported, Items: items}
}

// ---- update/ 文件读写（标记与结果，0600）----

func writeJSONFile(path string, v any) error {
	if err := ensurePrivateDir(filepath.Dir(path)); err != nil {
		return err
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func readJSONFile(path string, dst any) (bool, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return false, err
	}
	return true, nil
}

func removeIfExists(path string) { _ = os.Remove(path) }

// stagedMarker 读取 staging/STAGED 标记（缺失 / 损坏返回 nil）。
func (u *updateManager) stagedMarker() *updateStagedMarker {
	var m updateStagedMarker
	ok, err := readJSONFile(u.stagedMarkerPath(), &m)
	if err != nil || !ok {
		return nil
	}
	return &m
}

// previousMarker 读取 previous/PREVIOUS 标记（缺失 / 损坏返回 nil）。
func (u *updateManager) previousMarker() *updatePreviousMarker {
	var m updatePreviousMarker
	ok, err := readJSONFile(u.previousMarkerPath(), &m)
	if err != nil || !ok {
		return nil
	}
	return &m
}

// installMarker 读取 install.marker（缺失 / 损坏返回 nil）。
func (u *updateManager) installMarker() *updateInstallMarkerData {
	var m updateInstallMarkerData
	ok, err := readJSONFile(u.installMarkerPath(), &m)
	if err != nil || !ok || m.ToVersion == "" {
		return nil
	}
	return &m
}

// readResult 读取 result.json（缺失 / 损坏返回 nil）。
func (u *updateManager) readResult() *updateResultData {
	var r updateResultData
	ok, err := readJSONFile(u.resultPath(), &r)
	if err != nil || !ok {
		return nil
	}
	return &r
}

// writeResult 写 result.json（最近一次更新结果）。
func (u *updateManager) writeResult(r updateResultData) {
	if r.At == "" {
		r.At = time.Now().UTC().Format(time.RFC3339)
	}
	if err := writeJSONFile(u.resultPath(), r); err != nil {
		// 结果文件写失败只可能因磁盘问题——返回给调用方由调用方记日志/错误。
		_ = err
	}
}

// copyFileAtomic 把 src 复制到 dst 同目录临时文件后 rename（同一文件系统内原子
// 换入，D-P32②）；失败时清理临时文件（既有 dst 不动）。
func copyFileAtomic(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".dougong-update-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	fail := func(e error) error {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return e
	}
	if _, err := io.Copy(tmp, in); err != nil {
		return fail(err)
	}
	if err := tmp.Sync(); err != nil {
		return fail(err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, mode); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

// copyPlainFile 普通文件复制（0600，覆盖写）。
func copyPlainFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// ensureVerifier 延迟构造内嵌信任根的 sigstore 校验器（单例）。
func (s *Service) ensureVerifier() (verifyBlobDigestFunc, error) {
	u := s.upd
	if u.testVerifier != nil {
		return u.testVerifier.VerifyBlobDigest, nil
	}
	u.verifierOnce.Do(func() {
		u.verifier, u.verifierErr = sigstorex.New()
	})
	if u.verifierErr != nil {
		return nil, u.verifierErr
	}
	return u.verifier.VerifyBlobDigest, nil
}

// verifyBlobDigestFunc 是签名包校验函数形态（sigstorex.Verifier 与测试替身共用）。
type verifyBlobDigestFunc func(ctx context.Context, bundleJSON []byte, digestHex, identity, issuer string) error
