package store

import (
	"context"
	"database/sql"
	"io/fs"
	"strconv"
	"strings"
	"testing"
)

// ---- 迁移 023（site-mgmt v0.7：site_exclusion 移出管理登记表，纯建表）----
//
// 升级测试要求（api-site-mgmt.md v3.0 §5.3；纯建表——无数据迁移、无表重建，
// 自增序号不涉及）：U1 带数据升级（certificate acme/imported 各一行含
// deploy_prev_refs + dns_credential 一行 → 表回来、原数据逐字段不变）；
// U2 幂等重放；U3 全新安装；外加 UNIQUE 约束与 INSERT OR IGNORE 幂等语义。

// migratedBefore023 得到一个「022 及之前迁移已应用、023 未应用」的内存库。
func migratedBefore023(t *testing.T) (*sql.DB, context.Context, func(q string, args ...any)) {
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
		if version >= "023" {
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
	// 升级前不应有 site_exclusion 表。
	var n int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='site_exclusion'`).Scan(&n); err != nil {
		t.Fatalf("check table: %v", err)
	}
	if n != 0 {
		t.Fatalf("升级前不应存在 site_exclusion 表")
	}
	return db, ctx, exec
}

// seedSiteMgmtRows 022 结构下写入 certificate（acme/imported 各一行，含
// deploy_prev_refs）与 dns_credential 一行，返回行值供升级后比对。
func seedSiteMgmtRows(t *testing.T, exec func(q string, args ...any)) {
	t.Helper()
	exec(`INSERT INTO certificate (id, primary_domain, domains, issuer, source, status, challenge,
		storage_path, origin_path, deploy_prev_refs, created_at, updated_at) VALUES
		(1, 'app.example.com', '["app.example.com"]', 'Lets Encrypt', 'acme', 'valid', 'http_01',
		 '/var/lib/dougong/certs/app.example.com-fullchain.pem', NULL,
		 '{"/etc/nginx/conf.d/a.conf#0":{"cert":"/etc/ssl/old.pem","key":"/etc/ssl/old.key"}}', ?, ?),
		(2, 'legacy.example.com', '["legacy.example.com"]', '', 'imported', 'valid', NULL,
		 NULL, '/etc/nginx/ssl/legacy.pem', NULL, ?, ?)`,
		upgradeTS, upgradeTS, upgradeTS, upgradeTS)
	exec(`INSERT INTO dns_credential (id, name, provider, credential_enc, created_at, updated_at)
		VALUES (1, 'cf-main', 'cloudflare', x'00AA', ?, ?)`, upgradeTS, upgradeTS)
}

// U1：带数据升级——site_exclusion 表回来（列与 UNIQUE 约束如 DDL）、存量
// certificate/dns_credential 行逐字段不变、版本登记恰一行。
func TestMigrate023UpgradeWithData(t *testing.T) {
	db, ctx, exec := migratedBefore023(t)
	t.Cleanup(func() { _ = db.Close() })
	seedSiteMgmtRows(t, exec)
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate to 023: %v", err)
	}

	// 列定义：id / source_file / server_names / created_at。
	rows, err := db.QueryContext(ctx, `PRAGMA table_info(site_exclusion)`)
	if err != nil {
		t.Fatalf("pragma: %v", err)
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt any
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			t.Fatalf("scan column: %v", err)
		}
		cols = append(cols, name+" "+ctype)
	}
	wantCols := []string{"id INTEGER", "source_file TEXT", "server_names TEXT", "created_at DATETIME"}
	if len(cols) != len(wantCols) {
		t.Fatalf("site_exclusion 列 = %v, want %v", cols, wantCols)
	}
	for i, w := range wantCols {
		if cols[i] != w {
			t.Fatalf("列 %d = %q, want %q", i, cols[i], w)
		}
	}
	// UNIQUE(source_file, server_names) 约束在（表内声明的 UNIQUE 在
	// sqlite_master 中为自动索引、sql 为空——经 index_list 判唯一性）。
	idxRows, err := db.QueryContext(ctx, `PRAGMA index_list(site_exclusion)`)
	if err != nil {
		t.Fatalf("pragma index_list: %v", err)
	}
	uniqueIdx := 0
	var uniqueIdxName string
	for idxRows.Next() {
		var seq int
		var name string
		var unique int
		var origin, partial any
		if err := idxRows.Scan(&seq, &name, &unique, &origin, &partial); err != nil {
			t.Fatalf("scan index: %v", err)
		}
		if unique == 1 {
			uniqueIdx++
			uniqueIdxName = name
		}
	}
	idxRows.Close()
	if uniqueIdx == 0 {
		t.Fatalf("site_exclusion 缺 UNIQUE 约束")
	}
	// 唯一索引的列恰为 (source_file, server_names)。表内声明的 UNIQUE 的
	// index_info 以列序号（cid）呈现——经 table_info 建立序号→列名映射。
	colRows, err := db.QueryContext(ctx, `PRAGMA table_info(site_exclusion)`)
	if err != nil {
		t.Fatalf("pragma table_info: %v", err)
	}
	cidToName := map[int]string{}
	for colRows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt any
		var pk int
		if err := colRows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			t.Fatalf("scan column: %v", err)
		}
		cidToName[cid] = name
	}
	colRows.Close()
	infoRows, err := db.QueryContext(ctx, `PRAGMA index_info(`+uniqueIdxName+`)`)
	if err != nil {
		t.Fatalf("pragma index_info: %v", err)
	}
	defer infoRows.Close()
	var idxCols []string
	for infoRows.Next() {
		var seqno int
		var cname string
		var desc any
		if err := infoRows.Scan(&seqno, &cname, &desc); err != nil {
			t.Fatalf("scan index info: %v", err)
		}
		// 表内 UNIQUE 声明：驱动侧 name 可能为空、以列序号（cid）呈现。
		if cid, perr := strconv.Atoi(cname); perr == nil {
			if n, ok := cidToName[cid]; ok {
				cname = n
			}
		}
		idxCols = append(idxCols, cname)
	}
	if strings.Join(idxCols, ",") != "source_file,server_names" {
		t.Fatalf("唯一索引列 = %v, want [source_file server_names]", idxCols)
	}

	// 存量行逐字段不变。
	var pd, refs string
	if err := db.QueryRowContext(ctx,
		`SELECT primary_domain, deploy_prev_refs FROM certificate WHERE id=1`).Scan(&pd, &refs); err != nil {
		t.Fatalf("select cert 1: %v", err)
	}
	if pd != "app.example.com" || !strings.Contains(refs, "a.conf#0") {
		t.Fatalf("acme 行漂移: %q %q", pd, refs)
	}
	var src, origin string
	if err := db.QueryRowContext(ctx,
		`SELECT source, origin_path FROM certificate WHERE id=2`).Scan(&src, &origin); err != nil {
		t.Fatalf("select cert 2: %v", err)
	}
	if src != "imported" || origin != "/etc/nginx/ssl/legacy.pem" {
		t.Fatalf("imported 行漂移: %q %q", src, origin)
	}
	var credName string
	var credEnc []byte
	if err := db.QueryRowContext(ctx,
		`SELECT name, credential_enc FROM dns_credential WHERE id=1`).Scan(&credName, &credEnc); err != nil {
		t.Fatalf("select credential: %v", err)
	}
	if credName != "cf-main" || len(credEnc) != 2 {
		t.Fatalf("dns_credential 行漂移: %q %v", credName, credEnc)
	}

	// 版本登记含 023。
	var v int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version='023_site_mgmt_site_exclusion'`).Scan(&v); err != nil || v != 1 {
		t.Fatalf("schema_migrations 023 rows = %d (err %v), want 1", v, err)
	}
}

// U2：幂等重放——再次 Migrate 不再执行 023（CREATE TABLE IF NOT EXISTS 语义
// 兜底），版本行不重复。
func TestMigrate023ReplayIdempotent(t *testing.T) {
	db, ctx, exec := migratedBefore023(t)
	t.Cleanup(func() { _ = db.Close() })
	seedSiteMgmtRows(t, exec)
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("first migrate: %v", err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("second migrate（幂等重放）: %v", err)
	}
	var n int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version='023_site_mgmt_site_exclusion'`).Scan(&n); err != nil {
		t.Fatalf("count 023 rows: %v", err)
	}
	if n != 1 {
		t.Fatalf("schema_migrations 023 rows = %d, want 1", n)
	}
}

// U3：全新安装——空库一次 Migrate 至最新，登记表可直接写入并按
// UNIQUE(source_file, server_names) 幂等。
func TestMigrate023FreshInstall(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// INSERT OR IGNORE：同键二次写入不报错且仍一行（SQL #10 幂等）。
	for i := 0; i < 2; i++ {
		if _, err := db.ExecContext(ctx,
			`INSERT OR IGNORE INTO site_exclusion(source_file, server_names, created_at)
			 VALUES ('/etc/nginx/conf.d/a.conf', 'app.example.com', ?)`, upgradeTS); err != nil {
			t.Fatalf("insert ignore #%d: %v", i, err)
		}
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM site_exclusion`).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 1 {
		t.Fatalf("rows = %d, want 1（INSERT OR IGNORE 幂等）", n)
	}
	// 非 OR IGNORE 的重复键写入必须报 UNIQUE 违例。
	if _, err := db.ExecContext(ctx,
		`INSERT INTO site_exclusion(source_file, server_names, created_at)
		 VALUES ('/etc/nginx/conf.d/a.conf', 'app.example.com', ?)`, upgradeTS); err == nil {
		t.Fatalf("重复键 INSERT 未报 UNIQUE 违例")
	} else if !strings.Contains(strings.ToLower(err.Error()), "unique") {
		t.Fatalf("重复键错误非 UNIQUE: %v", err)
	}
	// 同文件不同域名集合（操作者改域名后视为新站点重新出现）可再登记。
	if _, err := db.ExecContext(ctx,
		`INSERT INTO site_exclusion(source_file, server_names, created_at)
		 VALUES ('/etc/nginx/conf.d/a.conf', 'renamed.example.com', ?)`, upgradeTS); err != nil {
		t.Fatalf("同文件异域名集合写入被拒: %v", err)
	}
}
