package envmgmt

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/dougong/dougong/backend/internal/store"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

type lifeCmd struct {
	mu   sync.Mutex
	cmds []string
}

func (c *lifeCmd) add(name string, args []string) {
	c.mu.Lock()
	c.cmds = append(c.cmds, name+" "+strings.Join(args, " "))
	c.mu.Unlock()
}

func (c *lifeCmd) joined() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return strings.Join(c.cmds, "\n")
}

func (c *lifeCmd) hasAptGet() bool {
	return strings.Contains(c.joined(), "apt-get ")
}

type lifeFS struct {
	files   map[string]string
	markers map[string]bool
	removed []string
	wiped   []string
}

func (f *lifeFS) exists(p string) bool {
	if _, ok := f.files[p]; ok {
		return true
	}
	return f.markers[p]
}

func (f *lifeFS) read(p string) ([]byte, error) {
	b, ok := f.files[p]
	if !ok {
		return nil, os.ErrNotExist
	}
	return []byte(b), nil
}

type lifeInfo struct{ dir bool }

func (lifeInfo) Name() string { return "f" }
func (lifeInfo) Size() int64  { return 1 }
func (m lifeInfo) Mode() os.FileMode {
	if m.dir {
		return os.ModeDir | 0755
	}
	return 0644
}
func (lifeInfo) ModTime() time.Time { return time.Time{} }
func (m lifeInfo) IsDir() bool      { return m.dir }
func (lifeInfo) Sys() any           { return nil }

func (f *lifeFS) lstat(p string) (os.FileInfo, error) {
	if p == "/var/lib/mysql" || p == "/data/db" {
		return lifeInfo{dir: true}, nil
	}
	if _, ok := f.files[p]; ok {
		return lifeInfo{}, nil
	}
	return nil, os.ErrNotExist
}

func (f *lifeFS) remove(p string) error {
	f.removed = append(f.removed, p)
	delete(f.files, p)
	return nil
}

func (f *lifeFS) removeAll(p string) error {
	f.wiped = append(f.wiped, p)
	return nil
}

type lifeEnv struct {
	svc     *Service
	cmds    *lifeCmd
	fs      *lifeFS
	pkgs    map[string]string
	madison map[string]string
}

func newLife(t *testing.T, pkgs, madison map[string]string, fs *lifeFS) *lifeEnv {
	t.Helper()
	if fs == nil {
		fs = &lifeFS{files: map[string]string{}, markers: map[string]bool{}}
	}
	cmds := &lifeCmd{}
	run := func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
		cmds.add(name, args)
		switch name {
		case "dpkg-query":
			pkg := args[len(args)-1]
			if v, ok := pkgs[pkg]; ok {
				return "install ok installed " + v, nil
			}
			return "dpkg-query: no packages found matching " + pkg, errors.New("exit status 1")
		case "apt-cache":
			pkg := args[len(args)-1]
			if out, ok := madison[pkg]; ok {
				return out, nil
			}
			return "", nil
		case "apt-get":
			return "ok", nil
		case "postgresql-setup":
			return "ok", nil
		default:
			return "", errors.New("unexpected " + name)
		}
	}
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	pack := envpack.NewGatewayWithRunners(func(name string) (string, error) {
		if name == "apt" {
			return "/usr/bin/apt", nil
		}
		return "", errors.New("missing")
	}, run)
	svc := New(pack, newFakeSysd(), storeenv.New(db), Options{ConfigFS: &ConfigFS{
		Exists:    fs.exists,
		ReadFile:  fs.read,
		Lstat:     fs.lstat,
		Remove:    fs.remove,
		RemoveAll: fs.removeAll,
		Glob:      func(string) ([]string, error) { return nil, nil },
	}})
	return &lifeEnv{svc: svc, cmds: cmds, fs: fs, pkgs: pkgs, madison: madison}
}

func lifeActor() *authsvc.Identity {
	return &authsvc.Identity{UserID: 1, Username: "admin", Role: authsvc.RoleAdmin}
}

func waitEnvTask(t *testing.T, s *Service, id int64) storeenv.Task {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		task, err := s.store.Task().GetByID(context.Background(), id)
		if err == nil && task.Status != storeenv.TaskPending && task.Status != storeenv.TaskRunning {
			return task
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("任务 %d 没有进入终态", id)
	return storeenv.Task{}
}

func lifeReason(t *testing.T, err error) string {
	t.Helper()
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("非业务错误: %v", err)
	}
	data, _ := ec.Data().(map[string]any)
	reason, _ := data["reason"].(string)
	if reason == "" {
		t.Fatalf("没有 reason: %s %v", ec.Symbol(), ec.Data())
	}
	return reason
}

func mysqlMadison() string {
	return "mysql-server | 8.0.36 | jammy\nmysql-server | 8.0.40 | jammy\nmysql-server | 8.4.2-1 | jammy\n"
}

func mysqlFS() *lifeFS {
	return &lifeFS{
		files: map[string]string{
			"/etc/mysql/mysql.conf.d/mysqld.cnf": "[mysqld]\ndatadir = /var/lib/mysql\n",
		},
		markers: map[string]bool{
			"/var/lib/mysql/ibdata1":  true,
			"/var/lib/mysql/auto.cnf": true,
		},
	}
}

func TestMajorUpgradeRejectsBeforeAnyChange(t *testing.T) {
	ctx := context.Background()
	pkgs := map[string]string{"mysql-server": "8.0.36"}
	env := newLife(t, pkgs, map[string]string{"mysql-server": mysqlMadison()}, mysqlFS())

	_, err := env.svc.MajorUpgrade(ctx, lifeActor(), storeenv.EnvNginx, "8.4.2-1")
	if !strings.Contains(lifeReason(t, err), "只有 MySQL 或 MariaDB") {
		t.Fatal(err)
	}

	_, err = env.svc.MajorUpgrade(ctx, lifeActor(), storeenv.EnvMySQL, "5.7.44")
	if !strings.Contains(lifeReason(t, err), "不能降级") {
		t.Fatal(err)
	}

	_, err = env.svc.MajorUpgrade(ctx, lifeActor(), storeenv.EnvMySQL, "8.0.40")
	if !strings.Contains(lifeReason(t, err), "不是跨大版本") {
		t.Fatal(err)
	}

	_, err = env.svc.MajorUpgrade(ctx, lifeActor(), storeenv.EnvMySQL, "9.1.0")
	reason := lifeReason(t, err)
	if !strings.Contains(reason, "表达不了") || !strings.Contains(reason, "没有改配置") {
		t.Fatalf("reason = %s", reason)
	}
	if env.cmds.hasAptGet() {
		t.Fatalf("拒绝之后不该动包管理器:\n%s", env.cmds.joined())
	}
}

func TestMajorUpgradeUsesPinnedVersionAndDistinctAudit(t *testing.T) {
	ctx := context.Background()
	env := newLife(t, map[string]string{"mysql-server": "8.0.36"},
		map[string]string{"mysql-server": mysqlMadison()}, mysqlFS())
	out, err := env.svc.MajorUpgrade(ctx, lifeActor(), storeenv.EnvMySQL, "8.4.2-1")
	if err != nil {
		t.Fatal(err)
	}
	task := waitEnvTask(t, env.svc, out.TaskID)
	if task.Status != storeenv.TaskSucceeded {
		t.Fatalf("status=%s err=%v tail=%s", task.Status, task.Error, task.OutputTail)
	}
	if task.Action != storeenv.ActionUpgrade {
		t.Fatalf("action=%s", task.Action)
	}
	if !strings.Contains(env.cmds.joined(), "install mysql-server=8.4.2-1") {
		t.Fatalf("没有走指定版本安装:\n%s", env.cmds.joined())
	}
	if len(env.fs.wiped) != 0 {
		t.Fatalf("升级不该删数据: %v", env.fs.wiped)
	}
	recs, _, serr := env.svc.store.Audit().Search(ctx, storeauth.AuditCondition{Action: AuditActionEnvMajorUpgradeStarted}, 0, 10)
	if serr != nil || len(recs) != 1 || recs[0].Detail == nil || !strings.Contains(*recs[0].Detail, `"crossMajor":true`) {
		t.Fatalf("跨大版本审计缺失: %v %+v", serr, recs)
	}
	finished, _, _ := env.svc.store.Audit().Search(ctx, storeauth.AuditCondition{Action: AuditActionEnvTaskFinished}, 0, 10)
	if len(finished) == 0 || finished[0].Detail == nil || !strings.Contains(*finished[0].Detail, `"crossMajor":true`) {
		t.Fatalf("终态审计没有标跨大版本: %+v", finished)
	}
}

func TestVersionSwitchStillUsesInstallChannel(t *testing.T) {
	ctx := context.Background()
	env := newLife(t, map[string]string{"mysql-server": "8.0.36"},
		map[string]string{"mysql-server": mysqlMadison()}, mysqlFS())
	out, err := env.svc.Install(ctx, lifeActor(), storeenv.EnvMySQL, "8.0.40")
	if err != nil {
		t.Fatal(err)
	}
	task := waitEnvTask(t, env.svc, out.TaskID)
	if task.Status != storeenv.TaskSucceeded || task.Action != storeenv.ActionUpgrade {
		t.Fatalf("status=%s action=%s err=%v", task.Status, task.Action, task.Error)
	}
	if !strings.Contains(env.cmds.joined(), "install mysql-server=8.0.40") {
		t.Fatalf("切换通道坏了:\n%s", env.cmds.joined())
	}
	recs, _, _ := env.svc.store.Audit().Search(ctx, storeauth.AuditCondition{Action: AuditActionEnvMajorUpgradeStarted}, 0, 10)
	if len(recs) != 0 {
		t.Fatal("普通切换不该记成跨大版本")
	}
}

func TestUninstallKeepsData(t *testing.T) {
	ctx := context.Background()
	env := newLife(t, map[string]string{"mysql-server": "8.0.36"}, nil, mysqlFS())
	out, err := env.svc.Uninstall(ctx, lifeActor(), storeenv.EnvMySQL)
	if err != nil {
		t.Fatal(err)
	}
	task := waitEnvTask(t, env.svc, out.TaskID)
	if task.Status != storeenv.TaskSucceeded {
		t.Fatalf("status=%s err=%v", task.Status, task.Error)
	}
	if !strings.Contains(env.cmds.joined(), "remove -y mysql-server") {
		t.Fatalf("普通卸载命令:\n%s", env.cmds.joined())
	}
	if len(env.fs.removed) != 0 || len(env.fs.wiped) != 0 {
		t.Fatalf("普通卸载删了文件 removed=%v wiped=%v", env.fs.removed, env.fs.wiped)
	}
}

func TestPurgeDeletesOnlyResolvedPaths(t *testing.T) {
	ctx := context.Background()
	fs := mysqlFS()
	env := newLife(t, map[string]string{"mysql-server": "8.0.36"}, nil, fs)

	_, err := env.svc.UninstallPurge(ctx, lifeActor(), storeenv.EnvRedis, "Redis")
	if !strings.Contains(lifeReason(t, err), "只有 MySQL 或 MariaDB") {
		t.Fatal(err)
	}
	_, err = env.svc.UninstallPurge(ctx, lifeActor(), storeenv.EnvMySQL, "mysql")
	if !strings.Contains(lifeReason(t, err), "MySQL") {
		t.Fatal(err)
	}
	if env.cmds.hasAptGet() {
		t.Fatal("确认名不对不该卸载")
	}

	out, err := env.svc.UninstallPurge(ctx, lifeActor(), storeenv.EnvMySQL, "MySQL")
	if err != nil {
		t.Fatal(err)
	}
	task := waitEnvTask(t, env.svc, out.TaskID)
	if task.Status != storeenv.TaskSucceeded {
		t.Fatalf("status=%s err=%v tail=%s", task.Status, task.Error, task.OutputTail)
	}
	if !strings.Contains(env.cmds.joined(), "remove -y mysql-server") {
		t.Fatalf("没有卸包装:\n%s", env.cmds.joined())
	}
	if strings.Join(fs.removed, ",") != "/etc/mysql/mysql.conf.d/mysqld.cnf" {
		t.Fatalf("配置文件删错: %v", fs.removed)
	}
	if strings.Join(fs.wiped, ",") != "/var/lib/mysql" {
		t.Fatalf("数据目录删错: %v", fs.wiped)
	}
	recs, _, _ := env.svc.store.Audit().Search(ctx, storeauth.AuditCondition{Action: AuditActionEnvPurgeUninstallStarted}, 0, 10)
	if len(recs) != 1 || recs[0].Detail == nil || !strings.Contains(*recs[0].Detail, `"/var/lib/mysql"`) {
		t.Fatalf("清数据审计缺失: %+v", recs)
	}
}

func TestPurgeRefusesWhenDatadirUnknown(t *testing.T) {
	ctx := context.Background()
	fs := &lifeFS{
		files: map[string]string{
			"/etc/mysql/mysql.conf.d/mysqld.cnf": "[mysqld]\nport = 3306\n",
		},
		markers: map[string]bool{"/var/lib/mysql/ibdata1": true},
	}
	env := newLife(t, map[string]string{"mysql-server": "8.0.36"}, nil, fs)
	_, err := env.svc.UninstallPurge(ctx, lifeActor(), storeenv.EnvMySQL, "MySQL")
	if !strings.Contains(lifeReason(t, err), "不会猜一个路径") {
		t.Fatal(err)
	}
	if env.cmds.hasAptGet() || len(fs.wiped) != 0 || len(fs.removed) != 0 {
		t.Fatalf("拒绝之后不该删东西 cmds=%s wiped=%v", env.cmds.joined(), fs.wiped)
	}

	fs.files["/etc/my.cnf"] = "datadir = /data/db\n"
	fs.files["/etc/mysql/mysql.conf.d/mysqld.cnf"] = "datadir = /var/lib/mysql\n"
	_, err = env.svc.UninstallPurge(ctx, lifeActor(), storeenv.EnvMySQL, "MySQL")
	if !strings.Contains(lifeReason(t, err), "多个不同的数据目录") {
		t.Fatal(err)
	}

	fs.files = map[string]string{"/etc/my.cnf": "datadir = /etc/mysql\n"}
	_, err = env.svc.UninstallPurge(ctx, lifeActor(), storeenv.EnvMySQL, "MySQL")
	if !strings.Contains(lifeReason(t, err), "系统目录") {
		t.Fatal(err)
	}

	fs.files = map[string]string{"/etc/my.cnf": "datadir = /var/lib/mysql\n"}
	fs.markers = map[string]bool{}
	_, err = env.svc.UninstallPurge(ctx, lifeActor(), storeenv.EnvMySQL, "MySQL")
	if !strings.Contains(lifeReason(t, err), "数据文件") {
		t.Fatal(err)
	}
	if env.cmds.hasAptGet() {
		t.Fatal("目录不像数据库时不该卸载")
	}
}

func TestMariaDBMajorAndPurgeUseInstalledPackage(t *testing.T) {
	ctx := context.Background()
	pkgs := map[string]string{"mariadb-server": "10.11.6-1"}
	madison := map[string]string{
		"mariadb-server": "mariadb-server | 10.11.6-1 | bookworm\nmariadb-server | 11.4.2-1 | bookworm\n",
	}
	env := newLife(t, pkgs, madison, mysqlFS())
	list, err := env.svc.EnvList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var name, unit string
	for _, it := range list.Items {
		if it.EnvType == storeenv.EnvMySQL {
			name, unit = it.DisplayName, it.UnitName
		}
	}
	if name != "MariaDB" || unit != "mariadb.service" {
		t.Fatalf("name=%s unit=%s", name, unit)
	}
	_, err = env.svc.UninstallPurge(ctx, lifeActor(), storeenv.EnvMySQL, "MySQL")
	if !strings.Contains(lifeReason(t, err), "MariaDB") {
		t.Fatal(err)
	}
	out, err := env.svc.MajorUpgrade(ctx, lifeActor(), storeenv.EnvMySQL, "11.4.2-1")
	if err != nil {
		t.Fatal(err)
	}
	task := waitEnvTask(t, env.svc, out.TaskID)
	if task.Status != storeenv.TaskSucceeded {
		t.Fatalf("status=%s err=%v tail=%s", task.Status, task.Error, task.OutputTail)
	}
	if !strings.Contains(env.cmds.joined(), "install mariadb-server=11.4.2-1") {
		t.Fatalf("应该升级已装的 mariadb-server:\n%s", env.cmds.joined())
	}
	if strings.Contains(env.cmds.joined(), "install mysql-server=") {
		t.Fatal("不该改去装 mysql-server")
	}
}

func TestPostgreSQLInstallAndUninstallRecordTask(t *testing.T) {
	ctx := context.Background()
	env := newLife(t, map[string]string{}, map[string]string{"postgresql": "postgresql | 16.4-1 | noble\n"}, nil)
	created, err := env.svc.Install(ctx, lifeActor(), envPostgreSQL, "")
	if err != nil {
		t.Fatal(err)
	}
	task := waitEnvTask(t, env.svc, created.TaskID)
	if task.Status != storeenv.TaskSucceeded {
		t.Fatalf("status=%s err=%v tail=%s", task.Status, task.Error, task.OutputTail)
	}
	if !strings.Contains(env.cmds.joined(), "install postgresql") {
		t.Fatalf("应该安装 postgresql:\n%s", env.cmds.joined())
	}
	_, err = env.svc.Uninstall(ctx, lifeActor(), envPostgreSQL)
	if err == nil {
		t.Fatal("未安装应拒绝")
	}

	env.pkgs["postgresql"] = "16.4-1"
	removed, err := env.svc.Uninstall(ctx, lifeActor(), envPostgreSQL)
	if err != nil {
		t.Fatal(err)
	}
	task = waitEnvTask(t, env.svc, removed.TaskID)
	if task.Status != storeenv.TaskSucceeded {
		t.Fatalf("uninstall status=%s err=%v tail=%s", task.Status, task.Error, task.OutputTail)
	}
	if !strings.Contains(env.cmds.joined(), "remove") {
		t.Fatal("已安装时应卸载包装")
	}
	op, err := env.svc.ServiceOp(ctx, lifeActor(), envPostgreSQL, "start")
	if err != nil || op.Unit != "postgresql.service" {
		t.Fatalf("已装时启停: %v %+v", err, op)
	}
}

func TestPostgresInitTreatsExistingDataAsSuccess(t *testing.T) {
	if !postgresDataExists("Data directory is not empty", errors.New("exit status 1")) {
		t.Fatal("已经初始化过应视为成功")
	}
	if postgresDataExists("permission denied", errors.New("exit status 1")) {
		t.Fatal("别的失败不能当成已经初始化")
	}
}

func TestMajorStopsWhenRefreshedIndexDropsVersion(t *testing.T) {
	ctx := context.Background()
	seen := 0
	env := newLife(t, map[string]string{"mysql-server": "8.0.36"}, nil, mysqlFS())
	// 替换执行器：第一次 madison 有目标版本（创建任务前），刷新后再查就没有。
	base := env.svc.pack
	_ = base
	env.svc.pack = envpack.NewGatewayWithRunners(func(name string) (string, error) {
		if name == "apt" {
			return "/usr/bin/apt", nil
		}
		return "", errors.New("missing")
	}, func(_ context.Context, _ map[string]string, name string, args []string) (string, error) {
		env.cmds.add(name, args)
		switch name {
		case "dpkg-query":
			return "install ok installed 8.0.36", nil
		case "apt-cache":
			seen++
			if seen == 1 {
				return mysqlMadison(), nil
			}
			return "mysql-server | 8.0.36 | jammy\n", nil
		case "apt-get":
			if len(args) > 0 && args[0] == "update" {
				return "ok", nil
			}
			return "", errors.New("不应该安装")
		default:
			return "", errors.New("unexpected")
		}
	})
	out, err := env.svc.MajorUpgrade(ctx, lifeActor(), storeenv.EnvMySQL, "8.4.2-1")
	if err != nil {
		t.Fatal(err)
	}
	task := waitEnvTask(t, env.svc, out.TaskID)
	if task.Status != storeenv.TaskFailed || task.Error == nil || !strings.Contains(*task.Error, "没有安装新版本") {
		t.Fatalf("status=%s err=%v tail=%s", task.Status, task.Error, task.OutputTail)
	}
	if strings.Contains(env.cmds.joined(), " install ") {
		t.Fatalf("版本消失后仍安装了:\n%s", env.cmds.joined())
	}
}
