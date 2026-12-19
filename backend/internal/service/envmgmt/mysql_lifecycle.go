package envmgmt

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/dougong/dougong/internal/adapter/envpack"
	"github.com/dougong/dougong/internal/errcode"
	authsvc "github.com/dougong/dougong/internal/service/auth"
	storeenv "github.com/dougong/dougong/internal/store/envmgmt"
)

// taskPin 是一次环境任务的进程内附注。任务表的 action 只有 install/upgrade/uninstall，
// 跨大版本和清数据不另开列（也不新建迁移）。面板重启会把在途任务标失败，附注不必落库。
type taskPin struct {
	Version     string
	Package     string
	CrossMajor  bool
	Purge       bool
	DataDir     string
	ConfigFiles []string
}

func (s *Service) rememberPin(id int64, p taskPin) { s.taskPins.Store(id, p) }

func (s *Service) loadTaskPin(id int64) taskPin {
	v, ok := s.taskPins.Load(id)
	if !ok {
		return taskPin{}
	}
	p, _ := v.(taskPin)
	return p
}

func (s *Service) clearTaskPin(id int64) { s.taskPins.Delete(id) }

func pinAuditExtra(p taskPin) map[string]any {
	extra := map[string]any{}
	if p.CrossMajor {
		extra["crossMajor"] = true
		if p.Version != "" {
			extra["version"] = p.Version
		}
	}
	if p.Purge {
		extra["purgeData"] = true
		if p.DataDir != "" {
			extra["dataDir"] = p.DataDir
		}
	}
	if len(extra) == 0 {
		return nil
	}
	return extra
}

// refuse 用 ENV_007 的 data.reason 带回一句说明。环境页已经按 reason 展示，
// 本轮不加新的错误码。
func refuse(reason string) *errcode.Error {
	return errcode.ErrEnvConfigUnavailable.WithData(map[string]any{"reason": reason})
}

func postgresDataExists(out string, err error) bool {
	blob := strings.ToLower(out)
	if err != nil {
		blob += " " + strings.ToLower(err.Error())
	}
	for _, hint := range []string{"not empty", "already exists", "already initialized"} {
		if strings.Contains(blob, hint) {
			return true
		}
	}
	return false
}

func (s *Service) mariadbUnit(ctx context.Context, e *CatalogEntry, family string) string {
	if e == nil || e.Type != storeenv.EnvMySQL || family == "" {
		return ""
	}
	pkg, _, found, ok := s.installedPkg(ctx, e, family)
	if !ok || !found || !strings.Contains(pkg, "mariadb") {
		return ""
	}
	return "mariadb.service"
}

func (s *Service) mysqlDisplayName(ctx context.Context, e *CatalogEntry, family string) string {
	if e == nil {
		return ""
	}
	if e.Type != storeenv.EnvMySQL || family == "" {
		return e.DisplayName
	}
	pkg, _, found, ok := s.installedPkg(ctx, e, family)
	if ok && found && strings.Contains(pkg, "mariadb") {
		return "MariaDB"
	}
	return e.DisplayName
}

func (s *Service) installedMySQLPkg(ctx context.Context, family string) (pkg, version string, ok bool) {
	entry := CatalogByType(storeenv.EnvMySQL)
	if entry == nil {
		return "", "", false
	}
	p, v, found, probeOK := s.installedPkg(ctx, entry, family)
	if !probeOK || !found {
		return "", "", false
	}
	return p, v, true
}

// MajorUpgrade 把 MySQL/MariaDB 升到另一个大版本。先确认软件源里真有这个版本，
// 没有就直接拒绝，不刷新索引、不改配置。确认之后走「安装指定版本」同一条命令。
func (s *Service) MajorUpgrade(ctx context.Context, actor *authsvc.Identity, envType, version string) (*TaskCreatedData, error) {
	if envType != storeenv.EnvMySQL {
		return nil, refuse("只有 MySQL 或 MariaDB 可以跨大版本升级。")
	}
	version = strings.TrimSpace(version)
	if version == "" {
		return nil, refuse("要填写目标版本。没有开始升级。")
	}
	if !envpack.ValidPkgVersion(version) {
		return nil, refuse("版本号不合法。没有开始升级。")
	}
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return nil, errcodeChannelUnavailable("包管理器不可用（未检出 apt/dnf/yum）")
	}
	pkg, current, ok := s.installedMySQLPkg(ctx, ch.Family)
	if !ok {
		return nil, errcodeNotInstalled()
	}
	cmp, parsed := majorCmp(version, current)
	if !parsed {
		return nil, refuse("无法从版本号里读出大版本，没有开始升级。")
	}
	if cmp < 0 {
		return nil, refuse("不能降级。面板不会把数据库降到更低的大版本。没有开始升级。")
	}
	if cmp == 0 {
		return nil, refuse("这不是跨大版本。同大版本请用版本页的「切换」。没有开始升级。")
	}
	vers, err := s.pack.ListVersions(ctx, ch.Family, pkg)
	if err != nil {
		return nil, refuse("读不到软件源里的版本（" + err.Error() + "）。没有开始升级，没有改配置。")
	}
	exact, majorHit := channelHas(vers, version)
	if !exact {
		label := majorLabel(version)
		if !majorHit {
			return nil, refuse("当前发行版的软件源里没有 " + label + " 这个大版本，包管理器表达不了它。没有改配置，也没有开始升级。")
		}
		return nil, refuse("软件源里有 " + label + "，但没有与 " + version + " 完全一致的版本。没有改配置，也没有开始升级。")
	}
	taskID, err := s.createTask(ctx, actor, envType, storeenv.ActionUpgrade,
		AuditActionEnvMajorUpgradeStarted, map[string]any{
			"envType": envType, "action": storeenv.ActionUpgrade, "crossMajor": true,
			"version": version, "from": current, "package": pkg,
		})
	if err != nil {
		return nil, err
	}
	s.rememberPin(taskID, taskPin{Version: version, Package: pkg, CrossMajor: true})
	s.dispatchWorker(taskID)
	return &TaskCreatedData{TaskID: taskID, Action: storeenv.ActionUpgrade}, nil
}

// majorVersionMissing 在刷新索引之后再看一眼。版本不在了就停，不调用安装命令。
func (s *Service) majorVersionMissing(ctx context.Context, family, pkg, version string) string {
	vers, err := s.pack.ListVersions(ctx, family, pkg)
	if err != nil {
		return "刷新软件源之后读不到版本列表，已停止，没有安装新版本。"
	}
	for _, v := range vers {
		if v == version {
			return ""
		}
	}
	return "刷新软件源之后仍然没有这个版本，已停止，没有安装新版本。"
}

// UninstallPurge 卸掉 MySQL/MariaDB 的包装，并删除这份实例的数据目录和配置文件。
// 找不到数据目录、路径不安全、目录不像数据库数据，都在卸包装之前拒绝。
func (s *Service) UninstallPurge(ctx context.Context, actor *authsvc.Identity, envType, confirmName string) (*TaskCreatedData, error) {
	if envType != storeenv.EnvMySQL {
		return nil, refuse("只有 MySQL 或 MariaDB 可以在卸载时清掉数据和配置。")
	}
	entry := CatalogByType(envType)
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return nil, errcodeChannelUnavailable("包管理器不可用（未检出 apt/dnf/yum）")
	}
	if _, _, ok := s.installedMySQLPkg(ctx, ch.Family); !ok {
		return nil, errcodeNotInstalled()
	}
	name := s.mysqlDisplayName(ctx, entry, ch.Family)
	if strings.TrimSpace(confirmName) != name {
		return nil, refuse("请输入环境名「" + name + "」确认。没有卸载，也没有删除数据。")
	}
	dir, files, err := s.resolveMySQLPurge()
	if err != nil {
		return nil, err
	}
	taskID, err := s.createTask(ctx, actor, envType, storeenv.ActionUninstall,
		AuditActionEnvPurgeUninstallStarted, map[string]any{
			"envType": envType, "purgeData": true, "dataDir": dir, "configFiles": files,
		})
	if err != nil {
		return nil, err
	}
	s.rememberPin(taskID, taskPin{Purge: true, DataDir: dir, ConfigFiles: files})
	s.dispatchWorker(taskID)
	return &TaskCreatedData{TaskID: taskID, Action: storeenv.ActionUninstall}, nil
}

func (s *Service) resolveMySQLPurge() (string, []string, error) {
	files := s.mysqlConfigFiles()
	if len(files) == 0 {
		return "", nil, refuse("没有找到这份实例的配置文件，无法确定数据目录。没有卸载，也没有删除任何路径。")
	}
	dir, err := s.mysqlDatadirFromConfigs(files)
	if err != nil {
		return "", nil, err
	}
	if err := s.assertDataDir(dir); err != nil {
		return "", nil, err
	}
	return dir, files, nil
}

func (s *Service) mysqlConfigFiles() []string {
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		clean, ok := linuxClean(p)
		if !ok || seen[clean] || !strings.HasPrefix(clean, "/etc/") {
			return
		}
		if s.cfs.exists == nil || !s.cfs.exists(clean) {
			return
		}
		seen[clean] = true
		out = append(out, clean)
	}
	for _, p := range []string{
		"/etc/mysql/mysql.conf.d/mysqld.cnf",
		"/etc/mysql/mariadb.conf.d/50-server.cnf",
		"/etc/mysql/my.cnf",
		"/etc/my.cnf",
		"/etc/mysql/mariadb.cnf",
	} {
		add(p)
	}
	if s.cfs.glob != nil {
		for _, pattern := range []string{
			"/etc/mysql/mysql.conf.d/*.cnf",
			"/etc/mysql/mariadb.conf.d/*.cnf",
			"/etc/my.cnf.d/*.cnf",
		} {
			hits, err := s.cfs.glob(pattern)
			if err != nil {
				continue
			}
			for _, hit := range hits {
				add(hit)
			}
		}
	}
	return out
}

var datadirRe = regexp.MustCompile(`(?m)^[ \t]*datadir[ \t]*=[ \t]*("[^"]*"|'[^']*'|\S+)`)

func (s *Service) mysqlDatadirFromConfigs(files []string) (string, error) {
	var found []string
	seen := map[string]bool{}
	for _, f := range files {
		b, err := s.cfs.readFile(f)
		if err != nil {
			continue
		}
		for _, m := range datadirRe.FindAllStringSubmatch(string(b), -1) {
			raw := strings.Trim(m[1], `"'`)
			clean, ok := linuxClean(raw)
			if !ok {
				return "", refuse("配置 " + f + " 里的 datadir 不是绝对路径，已拒绝，没有卸载。")
			}
			if seen[clean] {
				continue
			}
			seen[clean] = true
			found = append(found, clean)
		}
	}
	if len(found) == 0 {
		return "", refuse("没有在这份实例的配置里找到 datadir。面板不会猜一个路径来删，卸载和删除都没有执行。")
	}
	if len(found) > 1 {
		return "", refuse("配置里写出了多个不同的数据目录（" + strings.Join(found, "、") + "），无法确定该删哪一个，没有删除任何路径。")
	}
	return found[0], nil
}

func (s *Service) assertDataDir(dir string) error {
	if msg := dataDirAllowed(dir); msg != "" {
		return refuse(msg + "，没有卸载。")
	}
	if s.cfs.lstat == nil {
		return refuse("无法确认数据目录是不是一个真实目录，没有卸载。")
	}
	fi, err := s.cfs.lstat(dir)
	if err != nil {
		return refuse("数据目录 " + dir + " 不存在，已拒绝删除，没有卸载。")
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return refuse("数据目录 " + dir + " 是符号链接，已拒绝删除，没有卸载。")
	}
	if !fi.IsDir() {
		return refuse("数据目录 " + dir + " 不是目录，已拒绝删除，没有卸载。")
	}
	if !s.looksLikeMySQLData(dir) {
		return refuse("目录 " + dir + " 里没有 MySQL 或 MariaDB 的数据文件，已拒绝删除，没有卸载。")
	}
	return nil
}

func (s *Service) looksLikeMySQLData(dir string) bool {
	if s.cfs.exists == nil {
		return false
	}
	for _, name := range []string{"ibdata1", "auto.cnf", "aria_log_control", "ib_logfile0", "undo_001", "mysql.ibd"} {
		if s.cfs.exists(dir + "/" + name) {
			return true
		}
	}
	for _, name := range []string{"user.frm", "user.ibd", "db.opt"} {
		if s.cfs.exists(dir + "/mysql/" + name) {
			return true
		}
	}
	return false
}

func (s *Service) deletePurgedInstance(pin taskPin) error {
	if msg := dataDirAllowed(pin.DataDir); msg != "" {
		return fmt.Errorf("包装已卸载，但没有删除数据：%s", msg)
	}
	if s.cfs.lstat == nil || s.cfs.remove == nil || s.cfs.removeAll == nil {
		return fmt.Errorf("包装已卸载，但面板没法删除文件")
	}
	fi, err := s.cfs.lstat(pin.DataDir)
	if err != nil {
		return fmt.Errorf("包装已卸载，但数据目录 %s 已经不在，没有再删别的路径", pin.DataDir)
	}
	if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
		return fmt.Errorf("包装已卸载，但 %s 不是一个可删除的数据目录，没有删除它", pin.DataDir)
	}
	if !s.looksLikeMySQLData(pin.DataDir) {
		return fmt.Errorf("包装已卸载，但 %s 不像 MySQL 或 MariaDB 的数据目录，没有删除它", pin.DataDir)
	}
	var problems []string
	for _, f := range pin.ConfigFiles {
		if !safeEtcFile(f) {
			problems = append(problems, f+" 不在 /etc 配置范围内，已跳过")
			continue
		}
		cfi, lerr := s.cfs.lstat(f)
		if lerr != nil {
			continue
		}
		if cfi.IsDir() {
			problems = append(problems, f+" 是目录，没有删除")
			continue
		}
		if rerr := s.cfs.remove(f); rerr != nil && !os.IsNotExist(rerr) {
			problems = append(problems, f+": "+rerr.Error())
		}
	}
	if rerr := s.cfs.removeAll(pin.DataDir); rerr != nil && !os.IsNotExist(rerr) {
		problems = append(problems, pin.DataDir+": "+rerr.Error())
	}
	if len(problems) > 0 {
		return fmt.Errorf("包装已卸载，但这些路径没有删干净：%s", strings.Join(problems, "；"))
	}
	return nil
}

func dataDirAllowed(p string) string {
	clean, ok := linuxClean(p)
	if !ok {
		return "数据目录不是一个可用的绝对路径"
	}
	exact := map[string]bool{
		"/etc": true, "/usr": true, "/var": true, "/var/lib": true,
		"/home": true, "/root": true, "/opt": true, "/bin": true, "/sbin": true,
		"/lib": true, "/lib64": true, "/boot": true, "/srv": true, "/tmp": true,
		"/run": true, "/proc": true, "/sys": true, "/dev": true, "/mnt": true, "/media": true,
	}
	if exact[clean] {
		return "数据目录是系统目录本身，已拒绝"
	}
	for _, prefix := range []string{"/etc", "/usr", "/bin", "/sbin", "/lib", "/lib64", "/boot", "/proc", "/sys", "/dev", "/run", "/tmp"} {
		if clean == prefix || strings.HasPrefix(clean, prefix+"/") {
			return "数据目录落在系统目录下，已拒绝"
		}
	}
	return ""
}

func safeEtcFile(p string) bool {
	clean, ok := linuxClean(p)
	return ok && strings.HasPrefix(clean, "/etc/")
}

// linuxClean 只认以 / 开头、不含 .. 的路径。测试在 Windows 上跑，不能用 filepath。
func linuxClean(p string) (string, bool) {
	p = strings.TrimSpace(p)
	if p == "" || !strings.HasPrefix(p, "/") || strings.Contains(p, "..") {
		return "", false
	}
	var parts []string
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." {
			continue
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return "", false
	}
	return "/" + strings.Join(parts, "/"), true
}

func versionMajor(v string) (hi, lo int, ok bool) {
	s := v
	if i := strings.IndexByte(s, ':'); i > 0 && i < 4 {
		epoch := true
		for _, r := range s[:i] {
			if r < '0' || r > '9' {
				epoch = false
				break
			}
		}
		if epoch {
			s = s[i+1:]
		}
	}
	var nums []int
	cur := -1
	flush := func() {
		if cur >= 0 {
			nums = append(nums, cur)
			cur = -1
		}
	}
	for _, r := range s {
		if r >= '0' && r <= '9' {
			if cur < 0 {
				cur = 0
			}
			cur = cur*10 + int(r-'0')
			continue
		}
		flush()
		if len(nums) >= 2 {
			break
		}
	}
	flush()
	if len(nums) < 2 {
		return 0, 0, false
	}
	return nums[0], nums[1], true
}

func majorCmp(target, current string) (int, bool) {
	th, tl, ok1 := versionMajor(target)
	ch, cl, ok2 := versionMajor(current)
	if !ok1 || !ok2 {
		return 0, false
	}
	if th != ch {
		if th > ch {
			return 1, true
		}
		return -1, true
	}
	if tl != cl {
		if tl > cl {
			return 1, true
		}
		return -1, true
	}
	return 0, true
}

func majorLabel(v string) string {
	hi, lo, ok := versionMajor(v)
	if !ok {
		return v
	}
	return fmt.Sprintf("%d.%d", hi, lo)
}

func channelHas(vers []string, version string) (exact, majorHit bool) {
	th, tl, ok := versionMajor(version)
	for _, v := range vers {
		if v == version {
			exact = true
		}
		if !ok {
			continue
		}
		vh, vl, vok := versionMajor(v)
		if vok && vh == th && vl == tl {
			majorHit = true
		}
	}
	return exact, majorHit
}
