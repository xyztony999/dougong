package store

import (
	"context"
	"database/sql"
	"io/fs"
	"strings"
	"testing"
	"time"
)

// ---- 迁移 026（file-manager v0.7：trash_entry.source / source_ref，ADD COLUMN 型）----
//
// 升级测试要求（api-file-manager.md v1.2 §5.3 ①~⑤；④ 自增序号——加列不影响
// id 自增与既有主键，随 U1 断言 sqlite_sequence 不变）。断言用原生 SQL
//（本包测试不可 import store/fileman——其反向 import store 构成环）。

// migratedBefore026 得到一个「025 及之前迁移已应用、026 未应用」的内存库。
func migratedBefore026(t *testing.T) (*sql.DB, context.Context, func(q string, args ...any)) {
	t.Helper()
	names, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		t.Fatalf("glob migrations: %v", err)
	}
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	ctx := context.Background()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("exec failed: %v\n%s", err, q)
		}
	}
	exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version    TEXT PRIMARY KEY,
		applied_at DATETIME NOT NULL
	)`)
	for _, name := range names {
		version := strings.TrimSuffix(name, ".sql")
		version = version[strings.LastIndex(version, "/")+1:]
		if version >= "026" {
			continue
		}
		body, err := migrationsFS.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if err := applyMigration(ctx, db, version, string(body)); err != nil {
			t.Fatalf("apply %s: %v", version, err)
		}
	}
	// 升级前不应有 source / source_ref 列。
	if cols := trashEntryColumnDefs(ctx, db); strings.Contains(cols, "source") {
		t.Fatalf("升级前不应有 source 列，实际: %s", cols)
	}
	return db, ctx, exec
}

func trashEntryColumnDefs(ctx context.Context, db *sql.DB) string {
	rows, err := db.QueryContext(ctx, `PRAGMA table_info(trash_entry)`)
	if err != nil {
		return "pragma-error: " + err.Error()
	}
	defer rows.Close()
	var parts []string
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt any
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			continue
		}
		p := name + " " + ctype
		if notnull == 1 {
			p += " NOT NULL"
		}
		if dflt != nil {
			p += " DEFAULT " + stringifySQLValue(dflt)
		}
		parts = append(parts, p)
	}
	return strings.Join(parts, "; ")
}

// seedTrashEntries 025 及以前结构下写入两条记录（in_trash / restored 各一）。
func seedTrashEntries(t *testing.T, exec func(q string, args ...any)) {
	t.Helper()
	ts := time.Now().UTC().Format(time.RFC3339)
	exec(`INSERT INTO trash_entry (id, original_path, trash_name, entry_type, size, operator_id, operator_name, status, deleted_at) VALUES
		(1, '/var/www/a', '1763126400-aa', 'directory', 42, 1, 'admin', 'in_trash', ?),
		(2, '/var/www/b.log', '1763126401-bb', 'file', 7, NULL, 'admin', 'restored', ?)`,
		ts, ts)
}

// trashSourceRow 升级后逐列读回单行（source / source_ref 原生扫描）。
type trashSourceRow struct {
	id        int64
	status    string
	size      int64
	source    string
	sourceRef any
}

func queryTrashSourceRow(ctx context.Context, db *sql.DB, id int64) (trashSourceRow, error) {
	var r trashSourceRow
	err := db.QueryRowContext(ctx,
		`SELECT id, status, size, source, source_ref FROM trash_entry WHERE id = ?`, id).
		Scan(&r.id, &r.status, &r.size, &r.source, &r.sourceRef)
	return r, err
}

// U1：带数据升级——source 回读 'file_manager'、source_ref 为 NULL，存量行
// 其余列逐值不变，在站条目照常可查（行为回归见 U5 口径），自增序号不变（④）。
func TestMigrate026UpgradeWithData(t *testing.T) {
	db, ctx, exec := migratedBefore026(t)
	t.Cleanup(func() { _ = db.Close() })
	seedTrashEntries(t, exec)
	var seqBefore int64
	if err := db.QueryRowContext(ctx, `SELECT seq FROM sqlite_sequence WHERE name='trash_entry'`).Scan(&seqBefore); err != nil {
		t.Fatalf("read seq before: %v", err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate to 026: %v", err)
	}

	// 列定义：source TEXT NOT NULL DEFAULT 'file_manager'；source_ref TEXT 可空。
	cols := trashEntryColumnDefs(ctx, db)
	var sourceDef, sourceRefDef string
	for _, c := range strings.Split(cols, "; ") {
		if strings.HasPrefix(c, "source_ref ") {
			sourceRefDef = c
		} else if strings.HasPrefix(c, "source ") {
			sourceDef = c
		}
	}
	if sourceDef == "" || sourceRefDef == "" {
		t.Fatalf("升级后 trash_entry 缺 source/source_ref 列，实际: %s", cols)
	}
	if !strings.Contains(sourceDef, "NOT NULL") || !strings.Contains(sourceDef, "DEFAULT 'file_manager'") {
		t.Fatalf("source 列定义 = %q, want NOT NULL + DEFAULT 'file_manager'", sourceDef)
	}
	if strings.Contains(sourceRefDef, "NOT NULL") {
		t.Fatalf("source_ref 列定义 = %q, want 可空", sourceRefDef)
	}

	// 存量行：source 全为 'file_manager'、source_ref 为 NULL、其余列不变。
	row1, err := queryTrashSourceRow(ctx, db, 1)
	if err != nil || row1.status != "in_trash" || row1.size != 42 {
		t.Fatalf("in_trash 行 = %+v err=%v, want status=in_trash size=42", row1, err)
	}
	if row1.source != "file_manager" || row1.sourceRef != nil {
		t.Fatalf("存量行 source/source_ref = %q/%v, want file_manager/<nil>", row1.source, row1.sourceRef)
	}
	row2, err := queryTrashSourceRow(ctx, db, 2)
	if err != nil || row2.status != "restored" || row2.source != "file_manager" {
		t.Fatalf("restored 行升级后 = %+v err=%v", row2, err)
	}

	// ④ 自增序号不变。
	var seqAfter int64
	if err := db.QueryRowContext(ctx, `SELECT seq FROM sqlite_sequence WHERE name='trash_entry'`).Scan(&seqAfter); err != nil {
		t.Fatalf("read seq after: %v", err)
	}
	if seqAfter != seqBefore {
		t.Fatalf("sqlite_sequence = %d, want %d（加列不得影响自增序号）", seqAfter, seqBefore)
	}
}

// U2：幂等重放——再次 Migrate 不再执行 026（无 duplicate column 错误），
// 版本登记恰一行。
func TestMigrate026ReplayIdempotent(t *testing.T) {
	db, ctx, exec := migratedBefore026(t)
	t.Cleanup(func() { _ = db.Close() })
	seedTrashEntries(t, exec)
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("first migrate: %v", err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("second migrate（幂等重放）: %v", err)
	}
	var n int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version='026_file_manager_trash_source'`).Scan(&n); err != nil {
		t.Fatalf("count 026 rows: %v", err)
	}
	if n != 1 {
		t.Fatalf("schema_migrations 026 rows = %d, want 1", n)
	}
}

// U3：全新安装——空库一次 Migrate 至最新，003 建表 + 026 加列后的表结构与
// api 5.3 DDL 一致（两列就位、缺省来源生效）。
func TestMigrate026FreshInstall(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	cols := trashEntryColumnDefs(ctx, db)
	for _, want := range []string{"source ", "source_ref "} {
		if !strings.Contains(cols, want) {
			t.Fatalf("全新安装缺列 %q，实际: %s", want, cols)
		}
	}
	// 缺省来源：Insert 不带 source 落库为 file_manager（缺省值仅由 HTTP 入站
	// 路径语义使用，D-19/I-12）。
	ts := time.Now().UTC().Format(time.RFC3339)
	res, err := db.ExecContext(ctx,
		`INSERT INTO trash_entry (original_path, trash_name, entry_type, size, operator_name, status, deleted_at)
		 VALUES ('/var/www/new', 't-1', 'directory', 0, 'admin', 'in_trash', ?)`, ts)
	if err != nil {
		t.Fatalf("insert fresh: %v", err)
	}
	id, _ := res.LastInsertId()
	got, err := queryTrashSourceRow(ctx, db, id)
	if err != nil || got.source != "file_manager" || got.sourceRef != nil {
		t.Fatalf("fresh row source = %q/%v err=%v, want file_manager/<nil>", got.source, got.sourceRef, err)
	}
}
