package dbmgmt

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/adapter/dbconn"
	"github.com/dougong/dougong/backend/internal/adapter/dbmysql"
	"github.com/dougong/dougong/backend/internal/adapter/dbpostgres"
	"github.com/dougong/dougong/backend/internal/adapter/dbredis"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
	storedb "github.com/dougong/dougong/backend/internal/store/dbmgmt"
)

func (f *fakeMySQL) CreateTable(_ context.Context, _ dbconn.Target, _ dbconn.Creds, db, table string, cols []dbmysql.ColumnDef) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.createTableErr != nil {
		return f.createTableErr
	}
	f.createdTables = append(f.createdTables, db+"."+table)
	f.lastCols = cols
	return nil
}

func (f *fakeMySQL) InsertRow(_ context.Context, _ dbconn.Target, _ dbconn.Creds, db, table string, cols []string, _ []any) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.insertErr != nil {
		return 0, f.insertErr
	}
	f.inserted = append(f.inserted, db+"."+table+":"+strings.Join(cols, ","))
	return 1, nil
}

func (f *fakeMySQL) ExecSQL(_ context.Context, _ dbconn.Target, _ dbconn.Creds, _, stmt string, query bool, maxRows int) (dbmysql.SQLResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastSQL = stmt
	if f.sqlErr != nil {
		return dbmysql.SQLResult{}, f.sqlErr
	}
	if !query {
		n := f.sqlAffected
		if n == 0 {
			n = 1
		}
		return dbmysql.SQLResult{Affected: n}, nil
	}
	rows := f.sqlRows
	truncated := false
	if maxRows > 0 && len(rows) > maxRows {
		rows = rows[:maxRows]
		truncated = true
	}
	if rows == nil {
		rows = [][]any{}
	}
	cols := f.sqlCols
	if cols == nil {
		cols = []string{}
	}
	return dbmysql.SQLResult{Columns: cols, Rows: rows, Truncated: truncated}, nil
}

func (f *fakeRedis) SetString(_ context.Context, _ dbconn.Target, _ dbconn.Creds, key, value string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.writeErr != nil {
		return f.writeErr
	}
	f.setKeys = append(f.setKeys, key)
	f.lastValue = value
	return nil
}

func (f *fakeRedis) AppendList(_ context.Context, _ dbconn.Target, _ dbconn.Creds, key, _ string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.appendKeys = append(f.appendKeys, "list:"+key)
	return 2, f.writeErr
}

func (f *fakeRedis) AppendSet(_ context.Context, _ dbconn.Target, _ dbconn.Creds, key, _ string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.appendKeys = append(f.appendKeys, "set:"+key)
	return 1, f.writeErr
}

func (f *fakeRedis) SetHashField(_ context.Context, _ dbconn.Target, _ dbconn.Creds, key, _, _ string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.appendKeys = append(f.appendKeys, "hash:"+key)
	return 1, f.writeErr
}

func (f *fakeRedis) DeleteKey(_ context.Context, _ dbconn.Target, _ dbconn.Creds, key string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted = append(f.deleted, key)
	return 1, f.writeErr
}

func (f *fakeRedis) ExpireKey(_ context.Context, _ dbconn.Target, _ dbconn.Creds, key string, _ int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.writeErr != nil {
		return false, f.writeErr
	}
	if f.expireMiss {
		return false, nil
	}
	f.expired = append(f.expired, key)
	return true, nil
}

type fakePostgres struct {
	version    string
	encodings  []string
	dbs        map[string]string
	tables     map[string][]dbpostgres.TableInfo
	structures map[string][]dbpostgres.ColumnInfo
	rows       map[string][]map[string]any
	pingErr    error
	listDBErr  error // 库清单注入失败（DatabaseNames postgres 分支测试）
	lastSQL    string
}

func (f *fakePostgres) Ping(context.Context, dbconn.Target, dbconn.Creds) error { return f.pingErr }
func (f *fakePostgres) ServerVersion(context.Context, dbconn.Target, dbconn.Creds) (string, error) {
	if f.version == "" {
		return "16.4", nil
	}
	return f.version, nil
}
func (f *fakePostgres) ListDatabases(context.Context, dbconn.Target, dbconn.Creds) ([]dbpostgres.DatabaseInfo, error) {
	if f.listDBErr != nil {
		return nil, f.listDBErr
	}
	out := make([]dbpostgres.DatabaseInfo, 0, len(f.dbs))
	for name, cs := range f.dbs {
		out = append(out, dbpostgres.DatabaseInfo{Name: name, Charset: cs})
	}
	return out, nil
}
func (f *fakePostgres) DatabaseExists(_ context.Context, _ dbconn.Target, _ dbconn.Creds, name string) (bool, error) {
	_, ok := f.dbs[name]
	return ok, nil
}
func (f *fakePostgres) CreateDatabase(_ context.Context, _ dbconn.Target, _ dbconn.Creds, name, encoding string) error {
	if _, ok := f.dbs[name]; ok {
		return dbpostgres.ErrDatabaseExists
	}
	f.dbs[name] = encoding
	return nil
}
func (f *fakePostgres) DropDatabase(_ context.Context, _ dbconn.Target, _ dbconn.Creds, name string) error {
	if _, ok := f.dbs[name]; !ok {
		return dbpostgres.ErrDatabaseNotFound
	}
	delete(f.dbs, name)
	return nil
}
func (f *fakePostgres) ShowEncodings(context.Context, dbconn.Target, dbconn.Creds) ([]string, error) {
	if f.encodings == nil {
		return []string{"UTF8"}, nil
	}
	return f.encodings, nil
}
func (f *fakePostgres) ListTables(_ context.Context, _ dbconn.Target, _ dbconn.Creds, db string) ([]dbpostgres.TableInfo, error) {
	return f.tables[db], nil
}
func (f *fakePostgres) TableStructure(_ context.Context, _ dbconn.Target, _ dbconn.Creds, db, table string) ([]dbpostgres.ColumnInfo, error) {
	cols := f.structures[db+"."+table]
	if len(cols) == 0 {
		return nil, dbpostgres.ErrTableNotFound
	}
	return cols, nil
}
func (f *fakePostgres) TableRows(_ context.Context, _ dbconn.Target, _ dbconn.Creds, db, table string, offset, limit int) ([]map[string]any, int64, error) {
	all := f.rows[db+"."+table]
	total := int64(len(all))
	if offset >= len(all) {
		return []map[string]any{}, total, nil
	}
	end := offset + limit
	if end > len(all) {
		end = len(all)
	}
	return all[offset:end], total, nil
}
func (f *fakePostgres) ExecSQL(_ context.Context, _ dbconn.Target, _ dbconn.Creds, _, stmt string, query bool, _ int) (dbpostgres.SQLResult, error) {
	f.lastSQL = stmt
	if query {
		return dbpostgres.SQLResult{Columns: []string{"n"}, Rows: [][]any{{int64(1)}}}, nil
	}
	return dbpostgres.SQLResult{Affected: 2}, nil
}

func TestNormalizeSQL(t *testing.T) {
	stmt, query, err := normalizeSQL("  SELECT 1  ")
	if err != nil || !query || stmt != "SELECT 1" {
		t.Fatalf("select: %q %v %v", stmt, query, err)
	}
	stmt, query, err = normalizeSQL("INSERT INTO t VALUES (1);")
	if err != nil || query || stmt != "INSERT INTO t VALUES (1)" {
		t.Fatalf("insert: %q %v %v", stmt, query, err)
	}
	if _, _, err := normalizeSQL("   "); errCode(t, err) != "DBM_032" {
		t.Fatalf("empty: %v", err)
	}
	if _, _, err := normalizeSQL(";"); errCode(t, err) != "DBM_032" {
		t.Fatalf("only semicolon: %v", err)
	}
	if _, _, err := normalizeSQL("SELECT 1; SELECT 2"); errCode(t, err) != "DBM_032" {
		t.Fatalf("two statements: %v", err)
	}
	if _, _, err := normalizeSQL("SELECT 1;;"); errCode(t, err) != "DBM_032" {
		t.Fatalf("double semicolon: %v", err)
	}
}

func TestCreateTableAndInsert(t *testing.T) {
	e, inst := newTableEnv(t)
	ctx := context.Background()
	_, err := e.svc.CreateTable(ctx, testActor(), TableCreateRequest{
		InstanceID: inst.ID, Database: "appdb", Table: "1bad",
		Columns: []ColumnSpec{{Name: "id", Type: "int", PrimaryKey: true}},
	})
	if errCode(t, err) != "AUTH_012" {
		t.Fatalf("bad table name: %v", err)
	}
	_, err = e.svc.CreateTable(ctx, testActor(), TableCreateRequest{
		InstanceID: inst.ID, Database: "appdb", Table: "notes",
		Columns: []ColumnSpec{
			{Name: "id", Type: "bigint", PrimaryKey: true},
			{Name: "id", Type: "int", PrimaryKey: true},
		},
	})
	if errCode(t, err) != "AUTH_012" {
		t.Fatalf("dup column: %v", err)
	}
	data, err := e.svc.CreateTable(ctx, testActor(), TableCreateRequest{
		InstanceID: inst.ID, Database: "appdb", Table: "notes",
		Columns: []ColumnSpec{
			{Name: "id", Type: "bigint", PrimaryKey: true},
			{Name: "title", Type: "varchar", Length: 64},
			{Name: "body", Type: "text", Nullable: true},
		},
	})
	if err != nil || data.Table != "notes" {
		t.Fatalf("create: %+v %v", data, err)
	}
	if len(e.mysql.lastCols) != 3 || e.mysql.lastCols[1].SQLType != "VARCHAR(64)" {
		t.Fatalf("sql types: %+v", e.mysql.lastCols)
	}
	if !e.hasAudit(ctx, ActionTableCreated) {
		t.Fatal("create audit missing")
	}
	e.seedTable("appdb", "users")
	_, err = e.svc.InsertRow(ctx, testActor(), RowInsertRequest{
		InstanceID: inst.ID, Database: "appdb", Table: "users",
		Values: map[string]any{"name": "新"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(e.mysql.inserted) != 1 || !strings.Contains(e.mysql.inserted[0], "name") {
		t.Fatalf("insert: %+v", e.mysql.inserted)
	}
}

func TestExecSQLAndRedisAuditSnippet(t *testing.T) {
	e, inst := newTableEnv(t)
	ctx := context.Background()
	e.mysql.sqlCols = []string{"id"}
	e.mysql.sqlRows = [][]any{{"1"}}
	data, err := e.svc.ExecSQL(ctx, testActor(), SQLExecRequest{
		InstanceID: inst.ID, Database: "appdb", SQL: "SELECT id FROM users",
	})
	if err != nil || data.Kind != "query" || len(data.Rows) != 1 {
		t.Fatalf("query: %+v %v", data, err)
	}
	_, err = e.svc.ExecSQL(ctx, testActor(), SQLExecRequest{
		InstanceID: inst.ID, Database: "appdb", SQL: "DELETE FROM users",
	})
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("删", 250)
	_, err = e.svc.ExecSQL(ctx, testActor(), SQLExecRequest{
		InstanceID: inst.ID, Database: "appdb", SQL: "UPDATE users SET name='" + long + "'",
	})
	if err != nil {
		t.Fatal(err)
	}
	rows, _, err := e.auditQ.Search(ctx, storeauth.AuditCondition{Action: ActionSQLExecuted}, 0, 20)
	if err != nil || len(rows) == 0 {
		t.Fatalf("audit rows: %v %v", len(rows), err)
	}
	var sawSnippet bool
	for _, row := range rows {
		if row.Detail != nil && strings.Contains(*row.Detail, long) {
			t.Fatalf("audit kept full value: %s", *row.Detail)
		}
		if row.Detail != nil && strings.Contains(*row.Detail, strings.Repeat("删", 50)) {
			sawSnippet = true
			if utf8.RuneCountInString(*row.Detail) > 800 {
				t.Fatalf("detail too long: %d", utf8.RuneCountInString(*row.Detail))
			}
		}
	}
	if !sawSnippet {
		t.Fatal("snippet missing")
	}
	redisInst := e.seedInstance(t, storedb.EngineRedis)
	_, err = e.svc.ExecSQL(ctx, testActor(), SQLExecRequest{InstanceID: redisInst.ID, Database: "app", SQL: "SELECT 1"})
	if errCode(t, err) != "DBM_018" {
		t.Fatalf("redis workbench: %v", err)
	}
	big := strings.Repeat("值", 300)
	if _, err := e.svc.SetRedisString(ctx, testActor(), KeySetRequest{InstanceID: redisInst.ID, Key: "k", Value: big}); err != nil {
		t.Fatal(err)
	}
	aud, _, _ := e.auditQ.Search(ctx, storeauth.AuditCondition{Action: ActionRedisKeySet}, 0, 5)
	if len(aud) != 1 || aud[0].Detail == nil || strings.Contains(*aud[0].Detail, big) {
		t.Fatalf("redis audit: %+v", aud)
	}
	if _, err := e.svc.AppendRedisKey(ctx, testActor(), KeyAppendRequest{InstanceID: redisInst.ID, Key: "k", Type: "hash"}); errCode(t, err) != "AUTH_012" {
		t.Fatalf("hash field: %v", err)
	}
	if _, err := e.svc.AppendRedisKey(ctx, testActor(), KeyAppendRequest{InstanceID: redisInst.ID, Key: "k", Type: "list", Value: "a"}); err != nil {
		t.Fatal(err)
	}
	e.redis.expireMiss = true
	if _, err := e.svc.ExpireRedisKey(ctx, testActor(), KeyExpireRequest{InstanceID: redisInst.ID, Key: "missing", TTLSec: 10}); errCode(t, err) != "DBM_015" {
		t.Fatalf("expire: %v", err)
	}
	if _, err := e.svc.DeleteRedisKey(ctx, testActor(), KeyDeleteRequest{InstanceID: redisInst.ID, Key: "k"}); err != nil {
		t.Fatal(err)
	}
}

func TestPostgresDatabasesAndSQL(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	inst := e.seedInstance(t, storedb.EnginePostgres)
	created, err := e.svc.CreateDatabase(ctx, testActor(), DatabaseCreateRequest{InstanceID: inst.ID, Name: "appdb"})
	if err != nil || created.Charset != "UTF8" {
		t.Fatalf("create db: %+v %v", created, err)
	}
	if _, err := e.svc.CreateDatabase(ctx, testActor(), DatabaseCreateRequest{InstanceID: inst.ID, Name: "postgres"}); errCode(t, err) != "AUTH_012" {
		t.Fatalf("system db: %v", err)
	}
	list, err := e.svc.ListDatabases(ctx, itoa(inst.ID))
	if err != nil || len(list.Items) < 2 {
		t.Fatalf("list: %+v %v", list, err)
	}
	e.postgres.structures["appdb.users"] = []dbpostgres.ColumnInfo{{Column: "id", Type: "integer", Key: "PRI"}}
	e.postgres.tables["appdb"] = []dbpostgres.TableInfo{{Name: "users"}}
	e.postgres.rows["appdb.users"] = []map[string]any{{"id": int64(1)}}
	tables, err := e.svc.TableList(ctx, itoa(inst.ID), "appdb")
	if err != nil || len(tables.Items) != 1 {
		t.Fatalf("tables: %+v %v", tables, err)
	}
	st, err := e.svc.TableStructure(ctx, itoa(inst.ID), "appdb", "users")
	if err != nil || !st.SinglePk || st.PkColumn == nil || *st.PkColumn != "id" {
		t.Fatalf("structure: %+v %v", st, err)
	}
	rows, err := e.svc.TableRows(ctx, itoa(inst.ID), "appdb", "users", "1", "20")
	if err != nil || rows.Total != 1 {
		t.Fatalf("rows: %+v %v", rows, err)
	}
	sql, err := e.svc.ExecSQL(ctx, testActor(), SQLExecRequest{InstanceID: inst.ID, Database: "appdb", SQL: "SELECT 1"})
	if err != nil || sql.Kind != "query" || e.postgres.lastSQL != "SELECT 1" {
		t.Fatalf("sql: %+v %v", sql, err)
	}
	if _, err := e.svc.DeleteDatabase(ctx, testActor(), DatabaseDeleteRequest{InstanceID: inst.ID, Name: "template1"}); errCode(t, err) != "AUTH_012" {
		t.Fatalf("drop system: %v", err)
	}
	if _, err := e.svc.DeleteDatabase(ctx, testActor(), DatabaseDeleteRequest{InstanceID: inst.ID, Name: "appdb"}); err != nil {
		t.Fatal(err)
	}
}

func TestSnippetRunes(t *testing.T) {
	got := snippet(strings.Repeat("中", 250), 200)
	if utf8.RuneCountInString(got) != 200 {
		t.Fatalf("runes = %d", utf8.RuneCountInString(got))
	}
}

// 避免 redis 包在仅编译测试时被裁掉（Expire 失败路径用到哨兵以外的类型）。
var _ = dbredis.ErrCommandFailed
