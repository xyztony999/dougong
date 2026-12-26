package fileman_test

// v0.7 增量测试（api-file-manager.md v1.2）：递归 chmod（v1.1 D-17）、
// 回收站对外入站契约 TrashIntake（§4.3/D-18~D-20）、trash/list 来源标记
//（D-19）。平台语义（权限位/符号链接/系统目录）在断言处按 GOOS 分流，
// Linux 语义经 WSL 交叉编译二进制实跑覆盖。

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/fslocal"
	"github.com/dougong/dougong/backend/internal/errcode"
	. "github.com/dougong/dougong/backend/internal/service/fileman"
	storefileman "github.com/dougong/dougong/backend/internal/store/fileman"
)

// limitedGW 以 fslocal 为基、仅覆写 CountTree/ChmodTree/Rename 的测试网关
// （清点上限与跨设备拒绝路径无需构造真实大体量子树/第二文件系统）。
type limitedGW struct {
	fslocal.Gateway
	count      int   // CountTree 固定返回值
	countErr   error // CountTree 注入错误
	chmodTree  func(realPath, mode string) (ChmodTreeResult, error)
	renameErr  error // Rename 注入错误（EXDEV 拒绝路径）
	recordMode string
}

func (g *limitedGW) CountTree(ctx context.Context, realPath string) (int, error) {
	if g.countErr != nil {
		return 0, g.countErr
	}
	return g.count, nil
}

func (g *limitedGW) ChmodTree(ctx context.Context, realPath string, mode string) (ChmodTreeResult, error) {
	g.recordMode = mode
	if g.chmodTree != nil {
		return g.chmodTree(realPath, mode)
	}
	return g.Gateway.ChmodTree(ctx, realPath, mode)
}

func (g *limitedGW) Rename(ctx context.Context, from, to string) error {
	if g.renameErr != nil {
		return g.renameErr
	}
	return g.Gateway.Rename(ctx, from, to)
}

// ---- 递归 chmod（v1.1 D-17） ----

// 常量口径：上限 50000、明细至多 20 条（§3.4 业务常量）。
func TestChmodRecursiveConstants(t *testing.T) {
	if ChmodRecursiveMaxEntries != 50000 {
		t.Fatalf("ChmodRecursiveMaxEntries = %d, want 50000", ChmodRecursiveMaxEntries)
	}
	if ChmodFailuresListMax != 20 {
		t.Fatalf("ChmodFailuresListMax = %d, want 20", ChmodFailuresListMax)
	}
	if TrashSourceRefMax != 255 {
		t.Fatalf("TrashSourceRefMax = %d, want 255", TrashSourceRefMax)
	}
}

// 非递归（缺省）：行为与 v1.0 一致，响应形状统一（recursive=false /
// appliedCount=1 / skippedCount=0 / failedCount=0 / failures=[]，additive）。
func TestChmodNonRecursiveUnifiedShape(t *testing.T) {
	env := newTestEnv(t)
	p := filepath.Join(env.root, "single.txt")
	writeFileT(t, p, "x")
	cd, err := env.svc.Chmod(context.Background(), testActor, p, "0644", false)
	if err != nil {
		t.Fatalf("chmod: %v", err)
	}
	if cd.Recursive || cd.AppliedCount != 1 || cd.SkippedCount != 0 || cd.FailedCount != 0 || len(cd.Failures) != 0 {
		t.Fatalf("非递归响应形状 = %+v, want false/1/0/0/[]", cd)
	}
	if cd.Path != p || cd.Mode != "0644" {
		t.Fatalf("path/mode = %q/%q", cd.Path, cd.Mode)
	}
}

// 仅目录可递归：目标为文件 → FILE_001 且 data.fields 指明 recursive（零变更）。
func TestChmodRecursiveRequiresDirectory(t *testing.T) {
	env := newTestEnv(t)
	p := filepath.Join(env.root, "plain.txt")
	writeFileT(t, p, "x")
	_, err := env.svc.Chmod(context.Background(), testActor, p, "0600", true)
	wantFileErr(t, err, "FILE_001")
	var ec *errcode.Error
	if !errors.As(err, &ec) || len(ec.Data().(errcode.ValidationData).Fields) == 0 ||
		ec.Data().(errcode.ValidationData).Fields[0].Field != "recursive" {
		t.Fatalf("FILE_001 应带 field=recursive: %v", ec.Data())
	}
}

// 清点上限：超上限 FILE_011（data.reason 说明）零变更整体拒绝（ChmodTree
// 不得被调用）；mode 非法先行 FILE_015。
func TestChmodRecursiveCountLimitZeroChange(t *testing.T) {
	env := newTestEnv(t)
	dir := filepath.Join(env.root, "big")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	gw := &limitedGW{Gateway: *fslocal.New(), count: ChmodRecursiveMaxEntries + 1}
	treeCalled := false
	gw.chmodTree = func(realPath, mode string) (ChmodTreeResult, error) {
		treeCalled = true
		return ChmodTreeResult{}, nil
	}
	svc := New(gw, storefileman.New(env.db), env.rec, env.guard)
	_, err := svc.Chmod(context.Background(), testActor, dir, "0600", true)
	wantFileErr(t, err, "FILE_011")
	var ecLimit *errcode.Error
	if !errors.As(err, &ecLimit) || !strings.Contains(ecLimit.Data().(ReasonData).Reason, "50000") {
		t.Fatalf("data.reason 应说明上限: %v", err)
	}
	if treeCalled {
		t.Fatal("超上限必须零变更（ChmodTree 不得调用）")
	}
}

// 递归生效：先目标自身后子项；文件与子目录同一 mode 值；符号链接跳过计入
// skippedCount；审计 detail 扩 4 字段。mode 取 0755（目录保可遍历位——
// 同一 mode 值语义下，去 x 的 mode 会使子树不可遍历，见锁死用例）。
func TestChmodRecursiveAppliesCountsAndSkipsSymlinks(t *testing.T) {
	env := newTestEnv(t)
	dir := filepath.Join(env.root, "tree")
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	f1 := filepath.Join(dir, "a.txt")
	f2 := filepath.Join(sub, "b.txt")
	writeFileT(t, f1, "1")
	writeFileT(t, f2, "2")
	link := filepath.Join(dir, "link-to-a")
	linkOK := true
	if runtime.GOOS != "windows" {
		if err := os.Symlink(f1, link); err != nil {
			t.Skipf("os.Symlink unavailable: %v", err)
		}
	} else {
		linkOK = false
		_ = link
	}
	cd, err := env.svc.Chmod(context.Background(), testActor, dir, "0755", true)
	if err != nil {
		t.Fatalf("recursive chmod: %v", err)
	}
	if !cd.Recursive {
		t.Fatal("recursive 应为 true")
	}
	// applied = 目标自身 + 2 文件 + 1 子目录（link 存在时跳过计入 skipped）。
	wantApplied, wantSkipped := 4, 0
	if linkOK {
		wantSkipped = 1
	}
	if cd.AppliedCount != wantApplied || cd.SkippedCount != wantSkipped || cd.FailedCount != 0 {
		t.Fatalf("counts = %d/%d/%d, want %d/%d/0", cd.AppliedCount, cd.SkippedCount, cd.FailedCount, wantApplied, wantSkipped)
	}
	if len(cd.Failures) != 0 {
		t.Fatalf("failures = %+v, want empty", cd.Failures)
	}
	if runtime.GOOS != "windows" { // 位断言仅 unix（Windows chmod 只读位语义）
		for _, p := range []string{dir, sub, f1, f2} {
			fi, err := os.Stat(p)
			if err != nil {
				t.Fatalf("stat %s: %v", p, err)
			}
			if fi.Mode().Perm() != 0o755 {
				t.Fatalf("%s mode = %v, want 0755（文件与目录同一 mode 值）", p, fi.Mode().Perm())
			}
		}
		li, err := os.Lstat(link)
		if err != nil {
			t.Fatalf("lstat link: %v", err)
		}
		if li.Mode()&os.ModeSymlink == 0 {
			t.Fatal("link 应仍为符号链接（跳过不改）")
		}
	}
	// 审计 detail（D-17⑥）。
	entries := env.rec.byAction(ActionFileChmod)
	if len(entries) != 1 {
		t.Fatalf("chmod 审计 = %d 条", len(entries))
	}
	detail := entries[0].Detail.(map[string]any)
	if detail["recursive"] != true || detail["mode"] != "0755" ||
		detail["appliedCount"] != wantApplied || detail["skippedCount"] != wantSkipped {
		t.Fatalf("审计 detail = %+v", detail)
	}
}

// 同一 mode 值语义的锁死场景（与 `chmod -R 600 dir` 一致）：目标目录先被
// 改为 0600（无 x）后子树不可遍历——子项如实计入失败、不回滚、仍为
// 200+code=0（D-17⑤ 部分失败如实汇总；GNU chmod -R 同为报错不回滚）。
func TestChmodRecursiveSelfLockoutHonestSummary(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("目录可遍历位语义断言仅 unix")
	}
	env := newTestEnv(t)
	dir := filepath.Join(env.root, "locktree")
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	f1 := filepath.Join(dir, "a.txt")
	writeFileT(t, f1, "1")
	writeFileT(t, filepath.Join(sub, "b.txt"), "2")
	t.Cleanup(func() { // 恢复可遍历位，保证 TempDir 清理
		_ = os.Chmod(dir, 0o700)
		_ = os.Chmod(sub, 0o700)
	})
	cd, err := env.svc.Chmod(context.Background(), testActor, dir, "0600", true)
	if err != nil { // 部分失败不伪装整体失败（D-17⑤：failedCount>0 仍 200+code=0）
		t.Fatalf("部分失败应如实汇总而非错误: %v", err)
	}
	if cd.AppliedCount != 1 { // 仅目标自身生效
		t.Fatalf("appliedCount = %d, want 1（目标自身后子树不可遍历）", cd.AppliedCount)
	}
	if cd.FailedCount == 0 || len(cd.Failures) == 0 {
		t.Fatalf("子项失败应如实汇总: %+v", cd)
	}
	// 目标目录本身已生效；子项未被改写（不可遍历——Stat 因缺 x 被拒，或
	// root 下可达但 mode 原样；与 GNU chmod -R 600 实测一致）。
	if fi, _ := os.Stat(dir); fi.Mode().Perm() != 0o600 {
		t.Fatalf("目标目录 mode = %v, want 0600", fi.Mode().Perm())
	}
	if fi, serr := os.Stat(f1); serr == nil && fi.Mode().Perm() == 0o600 {
		t.Fatalf("子项不应被改写（不可遍历）: %v", fi.Mode().Perm())
	}
	// 审计记录 failedCount>0 的部分生效事实。
	entries := env.rec.byAction(ActionFileChmod)
	if len(entries) != 1 {
		t.Fatalf("chmod 审计 = %d 条", len(entries))
	}
	detail := entries[0].Detail.(map[string]any)
	if detail["failedCount"].(int) == 0 {
		t.Fatalf("审计 failedCount 应>0: %+v", detail)
	}
}

// 递归子树不跟随符号链接改写受管根之外的对象（I-11 安全边界）：指向外部
// 文件的链接在递归 chmod 后保持原 mode。
func TestChmodRecursiveDoesNotFollowSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink 语义断言仅 unix（Windows chmod 只读位语义）")
	}
	env := newTestEnv(t)
	outsideFile := filepath.Join(env.outside, "victim.txt")
	writeFileT(t, outsideFile, "secret")
	if err := os.Chmod(outsideFile, 0o640); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(env.root, "tree2")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(dir, "esc")); err != nil {
		t.Skipf("os.Symlink unavailable: %v", err)
	}
	if _, err := env.svc.Chmod(context.Background(), testActor, dir, "0777", true); err != nil {
		t.Fatalf("recursive chmod: %v", err)
	}
	fi, err := os.Lstat(outsideFile)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o640 {
		t.Fatalf("受管根外目标被改写: %v（符号链接不得跟随）", fi.Mode().Perm())
	}
}

// ---- 回收站对外入站 TrashIntake（§4.3） ----

// 结构性校验·形态与存在：相对路径/空 → FILE_001；不存在 → FILE_003；
// 文件 → FILE_012；CheckTrashable 只读零变更。
func TestCheckTrashableFormAndExistence(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	if err := env.svc.CheckTrashable(ctx, "relative/path"); err == nil {
		t.Fatal("相对路径应 FILE_001")
	} else {
		wantFileErr(t, err, "FILE_001")
	}
	if err := env.svc.CheckTrashable(ctx, ""); err == nil {
		t.Fatal("空路径应 FILE_001")
	}
	wantFileErr(t, env.svc.CheckTrashable(ctx, filepath.Join(env.root, "missing")), "FILE_003")
	p := filepath.Join(env.root, "afile.txt")
	writeFileT(t, p, "x")
	wantFileErr(t, env.svc.CheckTrashable(ctx, p), "FILE_012")
	// 正常目录通过。
	sub := filepath.Join(env.root, "okdir")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := env.svc.CheckTrashable(ctx, sub); err != nil {
		t.Fatalf("正常目录应通过: %v", err)
	}
}

// 结构性校验·受保护目录：回收站目录本身/子目录/祖先、面板自有目录
// （装配期注入）本身及其上下级——恒拒 FILE_016 reason=protected。
func TestCheckTrashableProtectedDirs(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	trashDir, err := env.guard.TrashDir()
	if err != nil {
		t.Fatal(err)
	}
	// 回收站目录本身与其子目录（子目录尚不存在——受保护判定在存在性校验
	// 之前不成立，故对存在的路径断言：祖先=root）。
	assertReason := func(err error, want string) {
		t.Helper()
		wantFileErr(t, err, "FILE_016")
		var ec *errcode.Error
		if !errors.As(err, &ec) || ec.Data().(ReasonData).Reason != want {
			t.Fatalf("reason = %v, want %s", ec.Data(), want)
		}
	}
	assertReason(env.svc.CheckTrashable(ctx, env.root), ReasonProtected) // 回收站祖先（=受管根）
	if err := os.MkdirAll(trashDir, 0o755); err != nil {
		t.Fatal(err)
	}
	assertReason(env.svc.CheckTrashable(ctx, trashDir), ReasonProtected)
	inside := filepath.Join(trashDir, "inner")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	assertReason(env.svc.CheckTrashable(ctx, inside), ReasonProtected)

	// 面板自有目录（PANEL_OWNED_DIRS 装配期注入）：本身 / 下级 / 上级恒拒。
	owned := filepath.Join(env.root, "panel-owned")
	ownedSub := filepath.Join(owned, "conf.backup")
	if err := os.MkdirAll(ownedSub, 0o755); err != nil {
		t.Fatal(err)
	}
	env.svc.SetPanelOwnedDirs([]string{ownedSub})
	assertReason(env.svc.CheckTrashable(ctx, ownedSub), ReasonProtected) // 本身
	assertReason(env.svc.CheckTrashable(ctx, owned), ReasonProtected)    // 上级
	assertReason(env.svc.CheckTrashable(ctx, env.root), ReasonProtected) // 更上级（=回收站祖先，同因）
	child := filepath.Join(ownedSub, "child")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	assertReason(env.svc.CheckTrashable(ctx, child), ReasonProtected) // 下级
	// 注入空清单后恢复缺省防线：child 不在任何防线内 → 预检通过（证明前述
	// 拒绝来自注入的面板自有清单，而非路径本身）。
	env.svc.SetPanelOwnedDirs(nil)
	if err := env.svc.CheckTrashable(ctx, child); err != nil {
		t.Fatalf("空清单后 child 应通过预检: %v", err)
	}
}

// 结构性校验·系统关键目录（TRASH_PROTECTED_DIRS 精确匹配）与文件系统根：
// 仅 Linux（POSIX 绝对路径在开发机不存在）。
func TestCheckTrashableSystemDirs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("系统关键目录为 POSIX 绝对路径（开发机 Windows 无此路径）")
	}
	env := newTestEnv(t)
	ctx := context.Background()
	for _, p := range []string{"/", "/etc", "/usr", "/var", "/home"} {
		err := env.svc.CheckTrashable(ctx, p)
		wantFileErr(t, err, "FILE_016")
		var ec *errcode.Error
		if !errors.As(err, &ec) || ec.Data().(ReasonData).Reason != ReasonProtected {
			t.Fatalf("%s reason = %v, want protected", p, ec.Data())
		}
	}
	// 精确匹配非前缀：/etc 下的普通目录若存在且不受其他防线覆盖不在此断言
	//（系统机不可构造）——清单语义由 isProtectedDir 精确比对承载。
}

// 结构性校验·符号链接：目录自身为符号链接 → FILE_016 reason=symlink；上级
// 路径中的符号链接按真实路径解析、记录真实路径（D-18③）。
func TestCheckTrashableSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink 语义仅 unix")
	}
	env := newTestEnv(t)
	ctx := context.Background()
	real := filepath.Join(env.root, "realdir")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(env.root, "linkdir")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("os.Symlink unavailable: %v", err)
	}
	err := env.svc.CheckTrashable(ctx, link)
	wantFileErr(t, err, "FILE_016")
	var ec *errcode.Error
	if !errors.As(err, &ec) || ec.Data().(ReasonData).Reason != ReasonSymlink {
		t.Fatalf("reason = %v, want symlink", ec.Data())
	}
	// 上级符号链接：经真实路径放行，TrashDirectory 记录真实路径。
	inner := filepath.Join(real, "inner")
	if err := os.MkdirAll(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	viaLink := filepath.Join(link, "inner")
	res, err := env.svc.TrashDirectory(ctx, TrashDirectoryRequest{
		DirPath: viaLink, Source: "site_mgmt", SourceRef: "example.com", Actor: testActor})
	if err != nil {
		t.Fatalf("经上级符号链接入站应放行: %v", err)
	}
	if res.OriginalPath != inner { // 真实路径（无 linkdir 段）
		t.Fatalf("OriginalPath = %q, want 真实路径 %q", res.OriginalPath, inner)
	}
}

// TrashDirectory 执行：校验 → rename 原子入站 → 同事务登记 + file_deleted
// 审计（detail={source, sourceRef, via:"in_process", trashId}）→ 返回
// TrashID/OriginalPath/Size；回收站列表带 source/sourceRef；可按既有流程还原
// （还原审计 detail +source，D-19）。
func TestTrashDirectoryHappyPath(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	dir := filepath.Join(env.root, "site-root")
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFileT(t, filepath.Join(dir, "index.html"), "<html></html>")
	res, err := env.svc.TrashDirectory(ctx, TrashDirectoryRequest{
		DirPath: dir, Source: "site_mgmt", SourceRef: "example.com", Actor: testActor})
	if err != nil {
		t.Fatalf("TrashDirectory: %v", err)
	}
	if res.TrashID <= 0 || res.OriginalPath != dir || res.Size <= 0 {
		t.Fatalf("result = %+v", res)
	}
	if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("原目录应已入站（rename 原子）: %v", err)
	}
	// 同事务入站审计（file_deleted；detail 含 source/sourceRef/via/trashId，
	// I-01/I-12——与 trash_entry INSERT 同事务落 audit_log，读库断言）。
	var actorID sql.NullInt64
	var actorName, detailJSON string
	if err := env.db.QueryRowContext(ctx,
		`SELECT actor_id, actor_name, detail FROM audit_log WHERE action = ? AND result = 'success'`,
		ActionFileDeleted).Scan(&actorID, &actorName, &detailJSON); err != nil {
		t.Fatalf("file_deleted 审计（同事务）: %v", err)
	}
	if !actorID.Valid || actorID.Int64 != testActor.UserID || actorName != testActor.Username {
		t.Fatalf("操作者应为调用方传入的发起者: %v/%s", actorID, actorName)
	}
	var detail map[string]any
	if err := json.Unmarshal([]byte(detailJSON), &detail); err != nil {
		t.Fatalf("detail decode: %v", err)
	}
	if detail["source"] != "site_mgmt" || detail["sourceRef"] != "example.com" ||
		detail["via"] != "in_process" || int64(detail["trashId"].(float64)) != res.TrashID {
		t.Fatalf("审计 detail = %+v", detail)
	}
	// 回收站列表：source/sourceRef 两新字段（v1.2 additive）。
	list, err := env.svc.TrashList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var item *TrashItem
	for i := range list.Items {
		if list.Items[i].ID == res.TrashID {
			item = &list.Items[i]
		}
	}
	if item == nil || item.Source != "site_mgmt" || item.SourceRef == nil || *item.SourceRef != "example.com" {
		t.Fatalf("list item = %+v", item)
	}
	// 还原（I-04：原路径在受管根内）→ 审计 detail +source。
	if _, err := env.svc.TrashRestore(ctx, testActor, res.TrashID, ConflictOverwrite); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if _, err := os.Lstat(dir); err != nil {
		t.Fatalf("还原后原目录应回来: %v", err)
	}
	restored := env.rec.byAction(ActionTrashRestored)
	if len(restored) != 1 || restored[0].Detail.(map[string]any)["source"] != "site_mgmt" {
		t.Fatalf("trash_restored 审计应带 source: %+v", restored)
	}
}

// 来源校验（仅 TrashDirectory 执行；CheckTrashable 不校验——Gate 1 I-07）：
// file_manager 由调用方禁用、未登记编码拒绝、sourceRef 超长 FILE_001。
func TestTrashDirectorySourceValidation(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	dir := filepath.Join(env.root, "sitedir")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// CheckTrashable 只收 dirPath：来源非法不影响预检结论（通过）。
	if err := env.svc.CheckTrashable(ctx, dir); err != nil {
		t.Fatalf("预检不应校验来源: %v", err)
	}
	for _, badSource := range []string{"file_manager", "unknown_module", ""} {
		_, err := env.svc.TrashDirectory(ctx, TrashDirectoryRequest{DirPath: dir, Source: badSource})
		wantFileErr(t, err, "FILE_001")
	}
	longRef := strings.Repeat("字", TrashSourceRefMax+1)
	_, err := env.svc.TrashDirectory(ctx, TrashDirectoryRequest{
		DirPath: dir, Source: "site_mgmt", SourceRef: longRef})
	wantFileErr(t, err, "FILE_001")
	// 零变更：目录仍在原位。
	if _, err := os.Lstat(dir); err != nil {
		t.Fatalf("拒绝时目录应留在原位: %v", err)
	}
}

// 跨文件系统拒绝、不复制（D-20）：设备号不可得时以 rename 的 EXDEV 结果为准
// ——注入 EXDEV 错误 → FILE_016 reason=cross_device，目录留在原位。
func TestTrashDirectoryCrossDeviceRejected(t *testing.T) {
	env := newTestEnv(t)
	gw := &limitedGW{Gateway: *fslocal.New(), renameErr: ErrCrossDeviceRename}
	svc := New(gw, storefileman.New(env.db), env.rec, env.guard)
	dir := filepath.Join(env.root, "bigsite")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := svc.TrashDirectory(context.Background(), TrashDirectoryRequest{
		DirPath: dir, Source: "site_mgmt"})
	wantFileErr(t, err, "FILE_016")
	var ec *errcode.Error
	if !errors.As(err, &ec) || ec.Data().(ReasonData).Reason != ReasonCrossDev {
		t.Fatalf("reason = %v, want cross_device", ec.Data())
	}
	if _, err := os.Lstat(dir); err != nil {
		t.Fatalf("拒绝时目录应留在原位（不复制）: %v", err)
	}
}

// 登记事务失败 → 补偿移回原位（零变更承诺；I-12 不留孤儿）。
func TestTrashDirectoryCompensatesOnDBFailure(t *testing.T) {
	env := newTestEnv(t)
	dir := filepath.Join(env.root, "compensated")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := env.db.Close(); err != nil { // 令同事务登记必然失败
		t.Fatal(err)
	}
	_, err := env.svc.TrashDirectory(context.Background(), TrashDirectoryRequest{
		DirPath: dir, Source: "site_mgmt", Actor: testActor})
	wantFileErr(t, err, "FILE_013")
	if _, err := os.Lstat(dir); err != nil {
		t.Fatalf("补偿后目录应回到原位: %v", err)
	}
	// 失败留痕（执行阶段失败审计，D-09 非同事务通道）。
	if got := len(env.rec.byAction(ActionFileDeleted)); got != 1 {
		t.Fatalf("执行失败应留痕一条 file_deleted 失败审计，实际 %d", got)
	}
}

// HTTP 删除入站：source=file_manager 缺省、sourceRef 显式 null（列表两字段
// additive，既有条目不受迁移影响）。
func TestTrashListSourceFieldsForHTTPDelete(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	p := filepath.Join(env.root, "doomed.txt")
	writeFileT(t, p, "x")
	if _, err := env.svc.Delete(ctx, testActor, p); err != nil {
		t.Fatalf("delete: %v", err)
	}
	list, err := env.svc.TrashList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 {
		t.Fatalf("items = %d", len(list.Items))
	}
	item := list.Items[0]
	if item.Source != storefileman.TrashSourceFileManager || item.SourceRef != nil {
		t.Fatalf("HTTP 删除来源 = %q/%v, want file_manager/null", item.Source, item.SourceRef)
	}
}
