// Package dbpostgres 是 PostgreSQL 引擎适配器（v0.8）。通道为进程内 pgx/v5，
// 只连本机探测到的实例：TCP localhost:5432 或常见 Unix 套接字。凭据只放在
// 连接配置里，不拼进日志。不做复制、扩展和远程扫描。
package dbpostgres

import (
	"context"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/dbconn"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// 哨兵错误（service 层翻译为 DBM 语义）。
var (
	ErrAuthRejected     = errors.New("dbpostgres: authentication rejected")
	ErrConnFailed       = errors.New("dbpostgres: connection failed")
	ErrUnauthorized     = errors.New("dbpostgres: unauthorized")
	ErrDatabaseExists   = errors.New("dbpostgres: database already exists")
	ErrDatabaseNotFound = errors.New("dbpostgres: database not found")
	ErrTableNotFound    = errors.New("dbpostgres: table not found")
	ErrQueryFailed      = errors.New("dbpostgres: statement failed")
)

const (
	connectTimeout = 5 * time.Second
	commandTimeout = 30 * time.Second
	adminDatabase  = "postgres"
)

var (
	dbNameRe   = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)
	encodingRe = regexp.MustCompile(`^[A-Za-z0-9_]{1,32}$`)
)

// DatabaseInfo 是库清单条目。
type DatabaseInfo struct {
	Name    string
	Charset string
}

// TableInfo 是表清单条目（引擎列对 PostgreSQL 为空）。
type TableInfo struct {
	Name          string
	Engine        string
	RowEstimate   *int64
	DataSizeBytes *int64
	Collation     *string
	Comment       *string
}

// ColumnInfo 与 MySQL 表结构投影对齐（Key 为 PRI 或空）。
type ColumnInfo struct {
	Column   string
	Type     string
	Nullable bool
	Key      string
	Default  *string
	Extra    string
	Comment  *string
}

// SQLResult 是工作台执行结果。查询填 Columns/Rows；其余填 Affected。
type SQLResult struct {
	Columns   []string
	Rows      [][]any
	Affected  int64
	Truncated bool
}

// Gateway 是 pgx 网关。不在构造期建连。
type Gateway struct{}

// NewGateway 构造网关。
func NewGateway() *Gateway { return &Gateway{} }

// Available 进程内驱动恒可用。
func (g *Gateway) Available() error { return nil }

// Ping 用维护库验证账号密码。
func (g *Gateway) Ping(ctx context.Context, t dbconn.Target, c dbconn.Creds) error {
	ctx, conn, cancel, err := g.connect(ctx, t, c, adminDatabase)
	if err != nil {
		return err
	}
	defer cancel()
	defer conn.Close(ctx)
	var one int
	if err := conn.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil {
		return classifyPG(err)
	}
	return nil
}

// ServerVersion 返回 server_version。
func (g *Gateway) ServerVersion(ctx context.Context, t dbconn.Target, c dbconn.Creds) (string, error) {
	ctx, conn, cancel, err := g.connect(ctx, t, c, adminDatabase)
	if err != nil {
		return "", err
	}
	defer cancel()
	defer conn.Close(ctx)
	var v string
	if err := conn.QueryRow(ctx, "SELECT current_setting('server_version')").Scan(&v); err != nil {
		return "", classifyPG(err)
	}
	return strings.TrimSpace(v), nil
}

// ListDatabases 列出允许连接的非模板库。
func (g *Gateway) ListDatabases(ctx context.Context, t dbconn.Target, c dbconn.Creds) ([]DatabaseInfo, error) {
	ctx, conn, cancel, err := g.connect(ctx, t, c, adminDatabase)
	if err != nil {
		return nil, err
	}
	defer cancel()
	defer conn.Close(ctx)
	rows, err := conn.Query(ctx, `SELECT datname, pg_encoding_to_char(encoding)
		FROM pg_database WHERE datallowconn AND NOT datistemplate ORDER BY datname`)
	if err != nil {
		return nil, classifyPG(err)
	}
	defer rows.Close()
	var out []DatabaseInfo
	for rows.Next() {
		var item DatabaseInfo
		if err := rows.Scan(&item.Name, &item.Charset); err != nil {
			return nil, classifyPG(err)
		}
		out = append(out, item)
	}
	return out, classifyPG(rows.Err())
}

// DatabaseExists 按名检查库是否存在。
func (g *Gateway) DatabaseExists(ctx context.Context, t dbconn.Target, c dbconn.Creds, name string) (bool, error) {
	if !dbNameRe.MatchString(name) {
		return false, fmt.Errorf("%w: bad database name", ErrQueryFailed)
	}
	ctx, conn, cancel, err := g.connect(ctx, t, c, adminDatabase)
	if err != nil {
		return false, err
	}
	defer cancel()
	defer conn.Close(ctx)
	var n int
	err = conn.QueryRow(ctx, "SELECT COUNT(*) FROM pg_database WHERE datname = $1", name).Scan(&n)
	if err != nil {
		return false, classifyPG(err)
	}
	return n > 0, nil
}

// CreateDatabase 建库。encoding 只接受字母数字下划线。
func (g *Gateway) CreateDatabase(ctx context.Context, t dbconn.Target, c dbconn.Creds, name, encoding string) error {
	if !dbNameRe.MatchString(name) || !encodingRe.MatchString(encoding) {
		return fmt.Errorf("%w: bad database name or encoding", ErrQueryFailed)
	}
	ctx, conn, cancel, err := g.connect(ctx, t, c, adminDatabase)
	if err != nil {
		return err
	}
	defer cancel()
	defer conn.Close(ctx)
	stmt := "CREATE DATABASE " + quoteIdent(name) + " WITH ENCODING " + quoteLiteral(encoding) + " TEMPLATE template0"
	if _, err := conn.Exec(ctx, stmt); err != nil {
		return classifyPG(err)
	}
	return nil
}

// DropDatabase 删库。调用方负责避开当前连接所在的维护库。
func (g *Gateway) DropDatabase(ctx context.Context, t dbconn.Target, c dbconn.Creds, name string) error {
	if !dbNameRe.MatchString(name) {
		return fmt.Errorf("%w: bad database name", ErrQueryFailed)
	}
	ctx, conn, cancel, err := g.connect(ctx, t, c, adminDatabase)
	if err != nil {
		return err
	}
	defer cancel()
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, "DROP DATABASE "+quoteIdent(name)); err != nil {
		return classifyPG(err)
	}
	return nil
}

// ShowEncodings 返回实例上出现过的编码，并保证含 UTF8。
func (g *Gateway) ShowEncodings(ctx context.Context, t dbconn.Target, c dbconn.Creds) ([]string, error) {
	ctx, conn, cancel, err := g.connect(ctx, t, c, adminDatabase)
	if err != nil {
		return nil, err
	}
	defer cancel()
	defer conn.Close(ctx)
	rows, err := conn.Query(ctx, `SELECT DISTINCT pg_encoding_to_char(encoding) FROM pg_database ORDER BY 1`)
	if err != nil {
		return nil, classifyPG(err)
	}
	defer rows.Close()
	var out []string
	seenUTF8 := false
	for rows.Next() {
		var enc string
		if err := rows.Scan(&enc); err != nil {
			return nil, classifyPG(err)
		}
		if strings.EqualFold(enc, "UTF8") {
			seenUTF8 = true
		}
		out = append(out, enc)
	}
	if err := rows.Err(); err != nil {
		return nil, classifyPG(err)
	}
	if !seenUTF8 {
		out = append(out, "UTF8")
	}
	return out, nil
}

// ListTables 列出 public 下的普通表、分区表和视图。
func (g *Gateway) ListTables(ctx context.Context, t dbconn.Target, c dbconn.Creds, db string) ([]TableInfo, error) {
	ctx, conn, cancel, err := g.connect(ctx, t, c, db)
	if err != nil {
		return nil, err
	}
	defer cancel()
	defer conn.Close(ctx)
	rows, err := conn.Query(ctx, `SELECT c.relname,
		CASE WHEN c.reltuples < 0 THEN NULL ELSE c.reltuples::bigint END,
		pg_total_relation_size(c.oid),
		obj_description(c.oid, 'pg_class')
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relkind IN ('r','p','v')
		ORDER BY c.relname`)
	if err != nil {
		return nil, classifyPG(err)
	}
	defer rows.Close()
	var out []TableInfo
	for rows.Next() {
		var item TableInfo
		var estimate *int64
		var size *int64
		var comment *string
		if err := rows.Scan(&item.Name, &estimate, &size, &comment); err != nil {
			return nil, classifyPG(err)
		}
		item.RowEstimate = estimate
		item.DataSizeBytes = size
		if comment != nil && *comment != "" {
			item.Comment = comment
		}
		out = append(out, item)
	}
	return out, classifyPG(rows.Err())
}

// TableStructure 读取 public 下某表的列。没有列视为表不存在。
func (g *Gateway) TableStructure(ctx context.Context, t dbconn.Target, c dbconn.Creds, db, table string) ([]ColumnInfo, error) {
	if !dbNameRe.MatchString(table) {
		return nil, fmt.Errorf("%w: bad table name", ErrQueryFailed)
	}
	ctx, conn, cancel, err := g.connect(ctx, t, c, db)
	if err != nil {
		return nil, err
	}
	defer cancel()
	defer conn.Close(ctx)
	rows, err := conn.Query(ctx, `SELECT a.attname,
		format_type(a.atttypid, a.atttypmod),
		NOT a.attnotnull,
		CASE WHEN pk.attname IS NOT NULL THEN 'PRI' ELSE '' END,
		pg_get_expr(ad.adbin, ad.adrelid),
		col_description(a.attrelid, a.attnum)
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		LEFT JOIN pg_attrdef ad ON ad.adrelid = a.attrelid AND ad.adnum = a.attnum
		LEFT JOIN (
			SELECT a2.attname, a2.attrelid
			FROM pg_index i
			JOIN pg_attribute a2 ON a2.attrelid = i.indrelid AND a2.attnum = ANY (i.indkey)
			WHERE i.indisprimary
		) pk ON pk.attrelid = a.attrelid AND pk.attname = a.attname
		WHERE n.nspname = 'public' AND c.relname = $1
		  AND a.attnum > 0 AND NOT a.attisdropped
		ORDER BY a.attnum`, table)
	if err != nil {
		return nil, classifyPG(err)
	}
	defer rows.Close()
	var cols []ColumnInfo
	for rows.Next() {
		var col ColumnInfo
		var nullable bool
		var def *string
		var comment *string
		if err := rows.Scan(&col.Column, &col.Type, &nullable, &col.Key, &def, &comment); err != nil {
			return nil, classifyPG(err)
		}
		col.Nullable = nullable
		col.Default = def
		if comment != nil && *comment != "" {
			col.Comment = comment
		}
		cols = append(cols, col)
	}
	if err := rows.Err(); err != nil {
		return nil, classifyPG(err)
	}
	if len(cols) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrTableNotFound, table)
	}
	return cols, nil
}

// TableRows 分页读取 public 下某表。limit/offset 由服务端整数拼入。
func (g *Gateway) TableRows(ctx context.Context, t dbconn.Target, c dbconn.Creds, db, table string, offset, limit int) ([]map[string]any, int64, error) {
	if !dbNameRe.MatchString(table) || limit < 0 || offset < 0 {
		return nil, 0, fmt.Errorf("%w: bad table page", ErrQueryFailed)
	}
	ctx, conn, cancel, err := g.connect(ctx, t, c, db)
	if err != nil {
		return nil, 0, err
	}
	defer cancel()
	defer conn.Close(ctx)
	quoted := quoteIdent(table)
	var total int64
	if err := conn.QueryRow(ctx, "SELECT COUNT(*) FROM "+quoted).Scan(&total); err != nil {
		return nil, 0, classifyPG(err)
	}
	qrows, err := conn.Query(ctx, fmt.Sprintf("SELECT * FROM %s LIMIT %d OFFSET %d", quoted, limit, offset))
	if err != nil {
		return nil, 0, classifyPG(err)
	}
	defer qrows.Close()
	rows, err := readRows(qrows, 0)
	if err != nil {
		return nil, 0, err
	}
	maps := make([]map[string]any, 0, len(rows.Rows))
	for _, row := range rows.Rows {
		item := make(map[string]any, len(rows.Columns))
		for i, name := range rows.Columns {
			if i < len(row) {
				item[name] = row[i]
			}
		}
		maps = append(maps, item)
	}
	return maps, total, nil
}

// ExecSQL 执行一条已经由服务层收窄过的语句。query 为真时返回列和行，否则返回影响行数。
func (g *Gateway) ExecSQL(ctx context.Context, t dbconn.Target, c dbconn.Creds, db, stmt string, query bool, maxRows int) (SQLResult, error) {
	if maxRows <= 0 {
		maxRows = 1000
	}
	ctx, conn, cancel, err := g.connect(ctx, t, c, db)
	if err != nil {
		return SQLResult{}, err
	}
	defer cancel()
	defer conn.Close(ctx)
	if query {
		rows, err := conn.Query(ctx, stmt, pgx.QueryExecModeSimpleProtocol)
		if err != nil {
			return SQLResult{}, classifyPG(err)
		}
		defer rows.Close()
		return readRows(rows, maxRows)
	}
	tag, err := conn.Exec(ctx, stmt, pgx.QueryExecModeSimpleProtocol)
	if err != nil {
		return SQLResult{}, classifyPG(err)
	}
	return SQLResult{Affected: tag.RowsAffected()}, nil
}

func readRows(rows pgx.Rows, maxRows int) (SQLResult, error) {
	fds := rows.FieldDescriptions()
	cols := make([]string, len(fds))
	for i, fd := range fds {
		cols[i] = fd.Name
	}
	var out [][]any
	truncated := false
	for rows.Next() {
		if maxRows > 0 && len(out) >= maxRows {
			truncated = true
			break
		}
		vals, err := rows.Values()
		if err != nil {
			return SQLResult{}, classifyPG(err)
		}
		line := make([]any, len(vals))
		for i, v := range vals {
			line[i] = cellValue(v)
		}
		out = append(out, line)
	}
	if err := rows.Err(); err != nil && !truncated {
		return SQLResult{}, classifyPG(err)
	}
	if out == nil {
		out = [][]any{}
	}
	return SQLResult{Columns: cols, Rows: out, Truncated: truncated}, nil
}

func cellValue(v any) any {
	switch x := v.(type) {
	case nil:
		return nil
	case time.Time:
		return x.UTC().Format(time.RFC3339)
	case []byte:
		return string(x)
	case string, bool, int, int16, int32, int64, int8, uint32, uint64, float32, float64:
		return x
	default:
		return fmt.Sprint(x)
	}
}

func (g *Gateway) connect(ctx context.Context, t dbconn.Target, c dbconn.Creds, db string) (context.Context, *pgx.Conn, context.CancelFunc, error) {
	if db == "" {
		db = adminDatabase
	}
	if !dbNameRe.MatchString(db) {
		return ctx, nil, nil, fmt.Errorf("%w: bad database name", ErrQueryFailed)
	}
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	cfg, err := pgx.ParseConfig("sslmode=disable connect_timeout=5")
	if err != nil {
		cancel()
		return ctx, nil, nil, fmt.Errorf("%w: %v", ErrConnFailed, err)
	}
	if t.ConnMode == "socket" {
		dir, port := socketEndpoint(t.SocketPath)
		cfg.Host = dir
		cfg.Port = port
	} else {
		host := t.Host
		if host == "" {
			host = "localhost"
		}
		cfg.Host = host
		if t.Port > 0 && t.Port < 65536 {
			cfg.Port = uint16(t.Port)
		} else {
			cfg.Port = 5432
		}
	}
	cfg.User = c.Username
	cfg.Password = c.Password
	cfg.Database = db
	cfg.ConnectTimeout = connectTimeout
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil && db == adminDatabase && errors.Is(classifyPG(err), ErrDatabaseNotFound) {
		cfg.Database = "template1"
		conn, err = pgx.ConnectConfig(ctx, cfg)
	}
	if err != nil {
		cancel()
		return ctx, nil, nil, classifyPG(err)
	}
	return ctx, conn, cancel, nil
}

// socketEndpoint 把套接字文件路径拆成目录和端口（.s.PGSQL.5432）。
func socketEndpoint(path string) (string, uint16) {
	path = strings.ReplaceAll(path, "\\", "/")
	dir, base := path, path
	if i := strings.LastIndex(path, "/"); i >= 0 {
		dir = path[:i]
		if dir == "" {
			dir = "/"
		}
		base = path[i+1:]
	}
	const prefix = ".s.PGSQL."
	if strings.HasPrefix(base, prefix) {
		if n, err := strconv.Atoi(strings.TrimPrefix(base, prefix)); err == nil && n > 0 && n < 65536 {
			return dir, uint16(n)
		}
	}
	return dir, 5432
}

func quoteIdent(name string) string {
	return pgx.Identifier{name}.Sanitize()
}

func quoteLiteral(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func classifyPG(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrQueryFailed, err)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "28P01", "28000":
			return fmt.Errorf("%w: %s", ErrAuthRejected, pgErr.Message)
		case "42501":
			return fmt.Errorf("%w: %s", ErrUnauthorized, pgErr.Message)
		case "42P04":
			return fmt.Errorf("%w: %s", ErrDatabaseExists, pgErr.Message)
		case "3D000":
			return fmt.Errorf("%w: %s", ErrDatabaseNotFound, pgErr.Message)
		case "42P01":
			return fmt.Errorf("%w: %s", ErrTableNotFound, pgErr.Message)
		default:
			return fmt.Errorf("%w: %s", ErrQueryFailed, pgErr.Message)
		}
	}
	var opErr *net.OpError
	msg := err.Error()
	if errors.As(err, &opErr) ||
		strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "no such file") ||
		strings.Contains(msg, "dial ") ||
		strings.Contains(msg, "connect: ") {
		return fmt.Errorf("%w: %s", ErrConnFailed, firstLine(msg))
	}
	return fmt.Errorf("%w: %s", ErrQueryFailed, firstLine(msg))
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}
