package monitoring

import (
	"context"
	"database/sql"
	"testing"

	"github.com/dougong/dougong/backend/internal/store"
)

// ---- 迁移 028（user_pref 用户级视图偏好，d0-clarification-monitoring-layout-
// 2026-12-10.md）：形状 + 仓库读写 + 用户隔离 + 级联删除 ----

func newPrefDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() {
		if cerr := db.Close(); cerr != nil {
			t.Errorf("close db: %v", cerr)
		}
	})
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

// seedUser 建一个用户（迁移 001 的 panel_user），返回其 id。
func seedUser(t *testing.T, db *sql.DB, username string) int64 {
	t.Helper()
	res, err := db.Exec(`INSERT INTO panel_user (username, password_hash, role, status, created_at, updated_at)
		VALUES (?, 'x', 'admin', 'active', '2026-12-10T00:00:00Z', '2026-12-10T00:00:00Z')`, username)
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("last insert id: %v", err)
	}
	return id
}

func TestPrefRepoRoundTrip(t *testing.T) {
	db := newPrefDB(t)
	repo := NewPrefRepo(db)
	ctx := context.Background()
	uid := seedUser(t, db, "admin")

	// 无偏好：found=false 不报错
	v, found, err := repo.GetPref(ctx, uid, "monitoring.layout")
	if err != nil || found {
		t.Fatalf("空库应 (\"\", false, nil)，got (%q, %v, %v)", v, found, err)
	}
	// 写入 → 读回一致
	if err := repo.PutPref(ctx, uid, "monitoring.layout", `{"v":1}`); err != nil {
		t.Fatalf("put: %v", err)
	}
	v, found, err = repo.GetPref(ctx, uid, "monitoring.layout")
	if err != nil || !found || v != `{"v":1}` {
		t.Fatalf("roundtrip: (%q, %v, %v)", v, found, err)
	}
	// 覆盖写 → 更新为新值
	if err := repo.PutPref(ctx, uid, "monitoring.layout", `{"v":1,"cards":[]}`); err != nil {
		t.Fatalf("put again: %v", err)
	}
	v, _, _ = repo.GetPref(ctx, uid, "monitoring.layout")
	if v != `{"v":1,"cards":[]}` {
		t.Fatalf("覆盖写未生效: %q", v)
	}
}

func TestPrefRepoUserIsolation(t *testing.T) {
	db := newPrefDB(t)
	repo := NewPrefRepo(db)
	ctx := context.Background()
	uidA := seedUser(t, db, "admin")
	uidB := seedUser(t, db, "watcher")

	if err := repo.PutPref(ctx, uidA, "monitoring.layout", `A`); err != nil {
		t.Fatalf("put A: %v", err)
	}
	vB, foundB, err := repo.GetPref(ctx, uidB, "monitoring.layout")
	if err != nil || foundB {
		t.Fatalf("B 不应看到 A 的偏好：(v=%q, found=%v, err=%v)", vB, foundB, err)
	}
	if err := repo.PutPref(ctx, uidB, "monitoring.layout", `B`); err != nil {
		t.Fatalf("put B: %v", err)
	}
	vA, _, _ := repo.GetPref(ctx, uidA, "monitoring.layout")
	if vA != `A` {
		t.Fatalf("B 写入不应覆盖 A：A=%q", vA)
	}
}

// 用户删除 → 偏好随 panel_user 级联清理（迁移 028 ON DELETE CASCADE）。
func TestPrefCascadeOnUserDelete(t *testing.T) {
	db := newPrefDB(t)
	repo := NewPrefRepo(db)
	ctx := context.Background()
	uid := seedUser(t, db, "gone")
	if err := repo.PutPref(ctx, uid, "monitoring.layout", `X`); err != nil {
		t.Fatalf("put: %v", err)
	}
	if _, err := db.Exec(`DELETE FROM panel_user WHERE id = ?`, uid); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	_, found, err := repo.GetPref(ctx, uid, "monitoring.layout")
	if err != nil {
		t.Fatalf("get after delete: %v", err)
	}
	if found {
		t.Fatalf("用户删除后偏好应级联清理")
	}
}

// 同一用户不同键互不干扰（通用表语义：键由各模块自约定）。
func TestPrefKeysAreIndependent(t *testing.T) {
	db := newPrefDB(t)
	repo := NewPrefRepo(db)
	ctx := context.Background()
	uid := seedUser(t, db, "admin")
	if err := repo.PutPref(ctx, uid, "monitoring.layout", `L`); err != nil {
		t.Fatalf("put layout: %v", err)
	}
	if err := repo.PutPref(ctx, uid, "future.key", `F`); err != nil {
		t.Fatalf("put future: %v", err)
	}
	v, found, err := repo.GetPref(ctx, uid, "monitoring.layout")
	if err != nil || !found || v != `L` {
		t.Fatalf("layout 被别的键干扰: (%q, %v, %v)", v, found, err)
	}
}
