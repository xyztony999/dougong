package dbmgmt

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/adapter/dbconn"
	"github.com/dougong/dougong/backend/internal/adapter/dbmysql"
	"github.com/dougong/dougong/backend/internal/adapter/dbpostgres"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storedb "github.com/dougong/dougong/backend/internal/store/dbmgmt"
)

var postgresSystemDB = map[string]bool{
	"postgres":  true,
	"template0": true,
	"template1": true,
}

var pgEncodingRe = regexp.MustCompile(`^[A-Za-z0-9_]{1,32}$`)

var sqlQueryWord = map[string]bool{
	"SELECT": true, "WITH": true, "SHOW": true, "EXPLAIN": true,
	"VALUES": true, "TABLE": true, "DESC": true, "DESCRIBE": true,
}

// governRelational 允许 MySQL / MariaDB / PostgreSQL。
func (s *Service) governRelational(ctx context.Context, instanceID string) (*storedb.Instance, dbconn.Target, dbconn.Creds, error) {
	id, err := parseInstanceID(instanceID)
	if err != nil {
		return nil, dbconn.Target{}, dbconn.Creds{}, err
	}
	return s.governRelationalByID(ctx, id)
}

func (s *Service) governRelationalByID(ctx context.Context, id int64) (*storedb.Instance, dbconn.Target, dbconn.Creds, error) {
	inst, err := s.loadInstance(ctx, id)
	if err != nil {
		return nil, dbconn.Target{}, dbconn.Creds{}, err
	}
	if !storedb.IsMySQLEngine(inst.Engine) && !storedb.IsPostgresEngine(inst.Engine) {
		return nil, dbconn.Target{}, dbconn.Creds{}, errcode.ErrDBMEngineMismatch
	}
	if inst.ConnState != storedb.ConnStateReachable {
		return nil, dbconn.Target{}, dbconn.Creds{},
			errcode.ErrDBMInstanceUnreachable.WithData(map[string]string{
				"reason": i18n.T(ctx, "连接状态 unreachable；实例启停归服务管理模块",
					"Connection state is unreachable; instance start/stop is managed by Service Management")})
	}
	if !inst.CredentialsSet() {
		return nil, dbconn.Target{}, dbconn.Creds{},
			errcode.ErrDBMCredentialsNotSet.WithData(map[string]string{"hint": "credentials"})
	}
	creds, err := decryptCreds(s.vault, inst)
	if err != nil {
		return nil, dbconn.Target{}, dbconn.Creds{}, err
	}
	return inst, targetOf(inst), creds, nil
}

func snippet(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

func normalizeSQL(raw string) (string, bool, error) {
	body := strings.TrimSpace(raw)
	if body == "" {
		return "", false, errcode.ErrDBMSQLRejected
	}
	if strings.HasSuffix(body, ";") {
		body = strings.TrimSpace(body[:len(body)-1])
	}
	if body == "" || strings.Contains(body, ";") {
		return "", false, errcode.ErrDBMSQLRejected
	}
	word := body
	for strings.HasPrefix(word, "(") {
		word = strings.TrimSpace(word[1:])
	}
	fields := strings.Fields(word)
	query := false
	if len(fields) > 0 {
		query = sqlQueryWord[strings.ToUpper(fields[0])]
	}
	return body, query, nil
}

func translateSQLErr(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return errcode.ErrDBMSQLFailed.WithData(map[string]string{
			"reason": i18n.T(ctx, "执行超过 30 秒", "Execution exceeded 30 seconds")})
	}
	err = translateGatewayErr(err)
	if errors.Is(err, dbmysql.ErrQueryFailed) || errors.Is(err, dbpostgres.ErrQueryFailed) {
		return errcode.ErrDBMSQLFailed.WithData(map[string]string{"reason": reasonOf(err)})
	}
	return err
}

func fieldErr(field, zh, en string) error {
	return errcode.ErrValidation.WithFields(errcode.Field(field, zh, en))
}

// CreateTable POST /db/table/create。仅 MySQL / MariaDB。
func (s *Service) CreateTable(ctx context.Context, actor *authsvc.Identity, req TableCreateRequest) (*TableCreateData, error) {
	inst, t, c, err := s.governTargetByID(ctx, req.InstanceID, familyMySQL)
	if err != nil {
		return nil, err
	}
	if err := validateDatabaseName(req.Database); err != nil {
		return nil, err
	}
	if err := validateStrictIdent("table", req.Table); err != nil {
		return nil, err
	}
	if len(req.Columns) == 0 || len(req.Columns) > 64 {
		return nil, fieldErr("columns", "请添加 1 到 64 列", "Provide 1 to 64 columns")
	}
	if err := s.mysqlDatabaseExists(ctx, t, c, req.Database); err != nil {
		return nil, err
	}
	if _, err := s.mysql.TableStructure(ctx, t, c, req.Database, req.Table); err == nil {
		return nil, errcode.ErrDBMTableExists
	} else if !errors.Is(err, dbmysql.ErrTableNotFound) {
		return nil, translateGatewayErr(err)
	}
	cols := make([]dbmysql.ColumnDef, 0, len(req.Columns))
	seen := map[string]bool{}
	pkCount := 0
	names := make([]string, 0, len(req.Columns))
	for i, col := range req.Columns {
		if err := validateStrictIdent("columns", col.Name); err != nil {
			return nil, err
		}
		if seen[col.Name] {
			return nil, fieldErr("columns", "列名重复", "Duplicate column name")
		}
		seen[col.Name] = true
		sqlType, err := mysqlColumnSQL(col)
		if err != nil {
			return nil, err
		}
		if col.PrimaryKey {
			pkCount++
			if col.Type == "text" {
				return nil, fieldErr("columns", "长文本不能作为主键", "TEXT cannot be used as a primary key")
			}
			if col.Nullable {
				return nil, fieldErr("columns", "主键不能为空", "Primary key cannot be null")
			}
		}
		cols = append(cols, dbmysql.ColumnDef{
			Name: col.Name, SQLType: sqlType, Nullable: col.Nullable && !col.PrimaryKey, PrimaryKey: col.PrimaryKey,
		})
		names = append(names, col.Name)
		_ = i
	}
	if pkCount > 1 {
		return nil, fieldErr("columns", "只能有一个主键", "Only one primary key is allowed")
	}
	if err := s.mysql.CreateTable(ctx, t, c, req.Database, req.Table, cols); err != nil {
		err = translateSQLErr(ctx, err)
		s.recordAudit(ctx, auditEntry(actor, ActionTableCreated, ObjectTypeDataTable,
			tableObjectID(inst, req.Database, req.Table), nil, false))
		return nil, err
	}
	sort.Strings(names)
	if err := s.txAuditOnly(ctx, auditEntry(actor, ActionTableCreated, ObjectTypeDataTable,
		tableObjectID(inst, req.Database, req.Table),
		map[string]any{"instanceId": inst.ID, "database": req.Database, "table": req.Table, "columns": names}, true)); err != nil {
		return nil, err
	}
	return &TableCreateData{InstanceID: inst.ID, Database: req.Database, Table: req.Table}, nil
}

func mysqlColumnSQL(col ColumnSpec) (string, error) {
	switch col.Type {
	case "int":
		return "INT", nil
	case "bigint":
		return "BIGINT", nil
	case "varchar":
		n := col.Length
		if n == 0 {
			n = 255
		}
		if n < 1 || n > 16383 {
			return "", fieldErr("columns", "短文本长度须为 1 到 16383",
				"VARCHAR length must be between 1 and 16383")
		}
		return fmt.Sprintf("VARCHAR(%d)", n), nil
	case "text":
		return "TEXT", nil
	case "datetime":
		return "DATETIME", nil
	case "decimal":
		p, sc := col.Precision, col.Scale
		if p == 0 && sc == 0 {
			p, sc = 10, 2
		}
		if p < 1 || p > 65 || sc < 0 || sc > 30 || sc > p {
			return "", fieldErr("columns", "小数的精度须为 1 到 65，小数位数不能超过精度",
				"Decimal precision must be 1 to 65 and scale cannot exceed precision")
		}
		return fmt.Sprintf("DECIMAL(%d,%d)", p, sc), nil
	case "bool":
		return "BOOLEAN", nil
	default:
		return "", fieldErr("columns", "列类型只支持整数、大整数、短文本、长文本、日期时间、小数、是否",
			"Column type must be int, bigint, varchar, text, datetime, decimal, or bool")
	}
}

// InsertRow POST /db/row/insert。仅 MySQL / MariaDB。不要求单列主键。
func (s *Service) InsertRow(ctx context.Context, actor *authsvc.Identity, req RowInsertRequest) (*RowInsertData, error) {
	inst, t, c, err := s.governTargetByID(ctx, req.InstanceID, familyMySQL)
	if err != nil {
		return nil, err
	}
	cols, err := s.tableColumns(ctx, t, c, req.Database, req.Table)
	if err != nil {
		return nil, err
	}
	if len(req.Values) == 0 {
		return nil, fieldErr("values", "请至少填写一列", "Provide at least one column")
	}
	known := map[string]bool{}
	for _, col := range cols {
		known[col.Column] = true
	}
	names := make([]string, 0, len(req.Values))
	for name, v := range req.Values {
		if err := validateStrictIdent("values", name); err != nil {
			return nil, err
		}
		if !known[name] {
			return nil, fieldErr("values", fmt.Sprintf("列 %s 不在这张表里", name),
				fmt.Sprintf("Column %s is not in this table", name))
		}
		if v != nil {
			text, ok := v.(string)
			if !ok {
				return nil, fieldErr("values", "列值须为文本或空", "Column value must be text or empty")
			}
			if utf8.RuneCountInString(text) > maxCellRunes {
				return nil, fieldErr("values", "单个值最长 1048576 个字符",
					"A single value can be at most 1048576 characters")
			}
		}
		names = append(names, name)
	}
	sort.Strings(names)
	values := make([]any, len(names))
	for i, name := range names {
		values[i] = req.Values[name]
	}
	affected, err := s.mysql.InsertRow(ctx, t, c, req.Database, req.Table, names, values)
	if err != nil {
		err = translateSQLErr(ctx, err)
		s.recordAudit(ctx, auditEntry(actor, ActionRowInserted, ObjectTypeTableRow,
			tableObjectID(inst, req.Database, req.Table), map[string]any{"columns": names}, false))
		return nil, err
	}
	if err := s.txAuditOnly(ctx, auditEntry(actor, ActionRowInserted, ObjectTypeTableRow,
		tableObjectID(inst, req.Database, req.Table),
		map[string]any{"instanceId": inst.ID, "database": req.Database, "table": req.Table, "columns": names}, true)); err != nil {
		return nil, err
	}
	return &RowInsertData{InstanceID: inst.ID, Database: req.Database, Table: req.Table, Affected: affected}, nil
}

// ExecSQL POST /db/sql/exec。仅 MySQL / MariaDB / PostgreSQL，一次一条语句。
func (s *Service) ExecSQL(ctx context.Context, actor *authsvc.Identity, req SQLExecRequest) (*SQLExecData, error) {
	inst, t, c, err := s.governRelationalByID(ctx, req.InstanceID)
	if err != nil {
		return nil, err
	}
	if err := validateDatabaseName(req.Database); err != nil {
		return nil, err
	}
	stmt, query, err := normalizeSQL(req.SQL)
	if err != nil {
		return nil, err
	}
	if storedb.IsPostgresEngine(inst.Engine) {
		exists, eerr := s.postgres.DatabaseExists(ctx, t, c, req.Database)
		if eerr != nil {
			return nil, translateGatewayErr(eerr)
		}
		if !exists {
			return nil, errcode.ErrDBMDatabaseNotFound
		}
	} else if err := s.mysqlDatabaseExists(ctx, t, c, req.Database); err != nil {
		return nil, err
	}
	data := &SQLExecData{
		InstanceID: inst.ID, Database: req.Database,
		Columns: []string{}, Rows: [][]any{},
	}
	var execErr error
	if storedb.IsPostgresEngine(inst.Engine) {
		res, eerr := s.postgres.ExecSQL(ctx, t, c, req.Database, stmt, query, sqlMaxRows)
		execErr = eerr
		if eerr == nil {
			fillSQLData(data, query, res.Columns, res.Rows, res.Affected, res.Truncated)
		}
	} else {
		res, eerr := s.mysql.ExecSQL(ctx, t, c, req.Database, stmt, query, sqlMaxRows)
		execErr = eerr
		if eerr == nil {
			fillSQLData(data, query, res.Columns, res.Rows, res.Affected, res.Truncated)
		}
	}
	detail := map[string]any{
		"instanceId": inst.ID, "database": req.Database, "sql": snippet(stmt, auditSnippetRunes), "kind": data.Kind,
	}
	if execErr != nil {
		s.recordAudit(ctx, auditEntry(actor, ActionSQLExecuted, ObjectTypeSQLStatement,
			dbObjectID(inst, req.Database), detail, false))
		return nil, translateSQLErr(ctx, execErr)
	}
	if err := s.txAuditOnly(ctx, auditEntry(actor, ActionSQLExecuted, ObjectTypeSQLStatement,
		dbObjectID(inst, req.Database), detail, true)); err != nil {
		return nil, err
	}
	return data, nil
}

func fillSQLData(data *SQLExecData, query bool, cols []string, rows [][]any, affected int64, truncated bool) {
	if query {
		data.Kind = "query"
		if cols != nil {
			data.Columns = cols
		}
		if rows != nil {
			data.Rows = rows
		}
		data.Truncated = truncated
		return
	}
	data.Kind = "exec"
	data.Affected = affected
}

func (s *Service) SetRedisString(ctx context.Context, actor *authsvc.Identity, req KeySetRequest) (*KeyMutationData, error) {
	inst, t, c, err := s.governTargetByID(ctx, req.InstanceID, familyRedis)
	if err != nil {
		return nil, err
	}
	if err := validateRedisKey(req.Key); err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(req.Value) > maxCellRunes {
		return nil, fieldErr("value", "值最长 1048576 个字符",
			"Value can be at most 1048576 characters")
	}
	detail := map[string]any{"instanceId": inst.ID, "key": req.Key, "value": snippet(req.Value, auditSnippetRunes)}
	if err := s.redis.SetString(ctx, t, c, req.Key, req.Value); err != nil {
		s.recordAudit(ctx, auditEntry(actor, ActionRedisKeySet, ObjectTypeRedisKey, redisObjectID(inst, req.Key), detail, false))
		return nil, translateRedisWrite(err)
	}
	if err := s.txAuditOnly(ctx, auditEntry(actor, ActionRedisKeySet, ObjectTypeRedisKey, redisObjectID(inst, req.Key), detail, true)); err != nil {
		return nil, err
	}
	return &KeyMutationData{InstanceID: inst.ID, Key: req.Key, Affected: 1}, nil
}

func (s *Service) AppendRedisKey(ctx context.Context, actor *authsvc.Identity, req KeyAppendRequest) (*KeyMutationData, error) {
	inst, t, c, err := s.governTargetByID(ctx, req.InstanceID, familyRedis)
	if err != nil {
		return nil, err
	}
	if err := validateRedisKey(req.Key); err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(req.Value) > maxCellRunes {
		return nil, fieldErr("value", "值最长 1048576 个字符",
			"Value can be at most 1048576 characters")
	}
	var affected int64
	switch req.Type {
	case "list":
		affected, err = s.redis.AppendList(ctx, t, c, req.Key, req.Value)
	case "set":
		affected, err = s.redis.AppendSet(ctx, t, c, req.Key, req.Value)
	case "hash":
		if req.Field == "" || utf8.RuneCountInString(req.Field) > 512 {
			return nil, fieldErr("field", "哈希字段须为 1 到 512 个字符",
				"Hash field must be 1 to 512 characters")
		}
		affected, err = s.redis.SetHashField(ctx, t, c, req.Key, req.Field, req.Value)
	default:
		return nil, fieldErr("type", "追加类型只支持列表、集合、哈希",
			"Append type must be list, set, or hash")
	}
	detail := map[string]any{
		"instanceId": inst.ID, "key": req.Key, "type": req.Type,
		"value": snippet(req.Value, auditSnippetRunes), "field": snippet(req.Field, auditSnippetRunes),
	}
	if err != nil {
		s.recordAudit(ctx, auditEntry(actor, ActionRedisKeyAppend, ObjectTypeRedisKey, redisObjectID(inst, req.Key), detail, false))
		return nil, translateRedisWrite(err)
	}
	if err := s.txAuditOnly(ctx, auditEntry(actor, ActionRedisKeyAppend, ObjectTypeRedisKey, redisObjectID(inst, req.Key), detail, true)); err != nil {
		return nil, err
	}
	return &KeyMutationData{InstanceID: inst.ID, Key: req.Key, Affected: affected}, nil
}

func (s *Service) DeleteRedisKey(ctx context.Context, actor *authsvc.Identity, req KeyDeleteRequest) (*KeyMutationData, error) {
	inst, t, c, err := s.governTargetByID(ctx, req.InstanceID, familyRedis)
	if err != nil {
		return nil, err
	}
	if err := validateRedisKey(req.Key); err != nil {
		return nil, err
	}
	affected, err := s.redis.DeleteKey(ctx, t, c, req.Key)
	detail := map[string]any{"instanceId": inst.ID, "key": req.Key}
	if err != nil {
		s.recordAudit(ctx, auditEntry(actor, ActionRedisKeyDeleted, ObjectTypeRedisKey, redisObjectID(inst, req.Key), detail, false))
		return nil, translateRedisWrite(err)
	}
	if err := s.txAuditOnly(ctx, auditEntry(actor, ActionRedisKeyDeleted, ObjectTypeRedisKey, redisObjectID(inst, req.Key), detail, true)); err != nil {
		return nil, err
	}
	return &KeyMutationData{InstanceID: inst.ID, Key: req.Key, Affected: affected}, nil
}

func (s *Service) ExpireRedisKey(ctx context.Context, actor *authsvc.Identity, req KeyExpireRequest) (*KeyMutationData, error) {
	inst, t, c, err := s.governTargetByID(ctx, req.InstanceID, familyRedis)
	if err != nil {
		return nil, err
	}
	if err := validateRedisKey(req.Key); err != nil {
		return nil, err
	}
	if req.TTLSec < 0 || req.TTLSec > 2147483647 {
		return nil, fieldErr("ttlSec", "过期秒数须为 0 到 2147483647",
			"TTL seconds must be between 0 and 2147483647")
	}
	ok, err := s.redis.ExpireKey(ctx, t, c, req.Key, req.TTLSec)
	detail := map[string]any{"instanceId": inst.ID, "key": req.Key, "ttlSec": req.TTLSec}
	if err != nil {
		s.recordAudit(ctx, auditEntry(actor, ActionRedisKeyExpired, ObjectTypeRedisKey, redisObjectID(inst, req.Key), detail, false))
		return nil, translateRedisWrite(err)
	}
	if !ok {
		return nil, errcode.ErrDBMKeyNotFound
	}
	if err := s.txAuditOnly(ctx, auditEntry(actor, ActionRedisKeyExpired, ObjectTypeRedisKey, redisObjectID(inst, req.Key), detail, true)); err != nil {
		return nil, err
	}
	return &KeyMutationData{InstanceID: inst.ID, Key: req.Key, Affected: 1}, nil
}

func translateRedisWrite(err error) error {
	err = translateGatewayErr(err)
	var ec *errcode.Error
	if errors.As(err, &ec) {
		return err
	}
	return errcode.ErrDBMKeyWriteFailed.WithData(map[string]string{"reason": reasonOf(err)})
}

func redisObjectID(inst *storedb.Instance, key string) string {
	return instanceObjectID(inst.ID) + ":" + key
}

func (s *Service) postgresListDatabases(ctx context.Context, t dbconn.Target, c dbconn.Creds) (*DatabaseListData, error) {
	dbs, err := s.postgres.ListDatabases(ctx, t, c)
	if err != nil {
		return nil, translateGatewayErr(err)
	}
	items := make([]DatabaseItem, 0, len(dbs))
	for _, d := range dbs {
		items = append(items, DatabaseItem{Name: d.Name, Charset: d.Charset})
	}
	return &DatabaseListData{Items: items, GeneratedAt: s.clock().UTC()}, nil
}

func (s *Service) postgresCreateDatabase(ctx context.Context, actor *authsvc.Identity, inst *storedb.Instance, t dbconn.Target, c dbconn.Creds, req DatabaseCreateRequest) (*DatabaseCreateData, error) {
	if err := validateDatabaseName(req.Name); err != nil {
		return nil, err
	}
	if postgresSystemDB[req.Name] {
		return nil, fieldErr("name", "不能使用这个系统库名", "This system database name cannot be used")
	}
	encoding := req.Charset
	if encoding == "" {
		encoding = "UTF8"
	}
	if !pgEncodingRe.MatchString(encoding) {
		return nil, fieldErr("charset", "字符集名称不合法", "Invalid charset name")
	}
	encodings, err := s.postgres.ShowEncodings(ctx, t, c)
	if err != nil {
		return nil, translateGatewayErr(err)
	}
	if !containsFold(encodings, encoding) {
		return nil, fieldErr("charset", "字符集不在这个实例支持的列表里",
			"Charset is not in the list supported by this instance")
	}
	exists, err := s.postgres.DatabaseExists(ctx, t, c, req.Name)
	if err != nil {
		return nil, translateGatewayErr(err)
	}
	if exists {
		return nil, errcode.ErrDBMDatabaseExists
	}
	if err := s.postgres.CreateDatabase(ctx, t, c, req.Name, encoding); err != nil {
		err = translateGatewayErr(err)
		s.recordAudit(ctx, auditEntry(actor, ActionDatabaseCreated, ObjectTypeDatabase, dbObjectID(inst, req.Name), nil, false))
		return nil, err
	}
	s.recordAudit(ctx, auditEntry(actor, ActionDatabaseCreated, ObjectTypeDatabase, dbObjectID(inst, req.Name),
		map[string]string{"charset": encoding}, true))
	return &DatabaseCreateData{InstanceID: inst.ID, Name: req.Name, Charset: encoding}, nil
}

func (s *Service) postgresDeleteDatabase(ctx context.Context, actor *authsvc.Identity, inst *storedb.Instance, t dbconn.Target, c dbconn.Creds, req DatabaseDeleteRequest) (*DatabaseDeleteData, error) {
	if err := validateDatabaseName(req.Name); err != nil {
		return nil, err
	}
	if postgresSystemDB[req.Name] {
		return nil, fieldErr("name", "这个系统库不能删除", "This system database cannot be dropped")
	}
	exists, err := s.postgres.DatabaseExists(ctx, t, c, req.Name)
	if err != nil {
		return nil, translateGatewayErr(err)
	}
	if !exists {
		return nil, errcode.ErrDBMDatabaseNotFound
	}
	if err := s.postgres.DropDatabase(ctx, t, c, req.Name); err != nil {
		err = translateGatewayErr(err)
		s.recordAudit(ctx, auditEntry(actor, ActionDatabaseDropped, ObjectTypeDatabase, dbObjectID(inst, req.Name), nil, false))
		return nil, err
	}
	s.recordAudit(ctx, auditEntry(actor, ActionDatabaseDropped, ObjectTypeDatabase, dbObjectID(inst, req.Name), nil, true))
	return &DatabaseDeleteData{InstanceID: inst.ID, Name: req.Name}, nil
}

func (s *Service) postgresTableList(ctx context.Context, t dbconn.Target, c dbconn.Creds, database string) (*TableListData, error) {
	if err := validateDatabaseName(database); err != nil {
		return nil, err
	}
	exists, err := s.postgres.DatabaseExists(ctx, t, c, database)
	if err != nil {
		return nil, translateGatewayErr(err)
	}
	if !exists {
		return nil, errcode.ErrDBMDatabaseNotFound
	}
	tables, err := s.postgres.ListTables(ctx, t, c, database)
	if err != nil {
		return nil, translateGatewayErr(err)
	}
	items := make([]TableItem, 0, len(tables))
	for _, tb := range tables {
		items = append(items, TableItem{
			Name: tb.Name, Engine: tb.Engine, RowEstimate: tb.RowEstimate,
			DataSizeBytes: tb.DataSizeBytes, Collation: tb.Collation, Comment: tb.Comment,
		})
	}
	return &TableListData{Items: items, GeneratedAt: s.clock().UTC()}, nil
}

func (s *Service) postgresTableStructure(ctx context.Context, t dbconn.Target, c dbconn.Creds, database, table string) (*TableStructureData, error) {
	cols, err := s.postgresColumns(ctx, t, c, database, table)
	if err != nil {
		return nil, err
	}
	mapped := make([]dbmysql.ColumnInfo, 0, len(cols))
	for _, col := range cols {
		mapped = append(mapped, dbmysql.ColumnInfo{
			Column: col.Column, Type: col.Type, Nullable: col.Nullable, Key: col.Key,
			Default: col.Default, Extra: col.Extra, Comment: col.Comment,
		})
	}
	return structureData(table, mapped, s.clock().UTC()), nil
}

func (s *Service) postgresTableRows(ctx context.Context, t dbconn.Target, c dbconn.Creds, database, table string, page, pageSize int) (*RowListData, error) {
	cols, err := s.postgresColumns(ctx, t, c, database, table)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(cols))
	for _, col := range cols {
		names = append(names, col.Column)
	}
	rows, total, err := s.postgres.TableRows(ctx, t, c, database, table, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, translateGatewayErr(err)
	}
	if rows == nil {
		rows = []map[string]any{}
	}
	return &RowListData{Columns: names, Rows: rows, Total: total, Page: page, PageSize: pageSize, GeneratedAt: s.clock().UTC()}, nil
}

func (s *Service) postgresColumns(ctx context.Context, t dbconn.Target, c dbconn.Creds, database, table string) ([]dbpostgres.ColumnInfo, error) {
	if err := validateDatabaseName(database); err != nil {
		return nil, err
	}
	if err := validateTableName(table); err != nil {
		return nil, err
	}
	exists, err := s.postgres.DatabaseExists(ctx, t, c, database)
	if err != nil {
		return nil, translateGatewayErr(err)
	}
	if !exists {
		return nil, errcode.ErrDBMDatabaseNotFound
	}
	cols, err := s.postgres.TableStructure(ctx, t, c, database, table)
	if err != nil {
		return nil, translateGatewayErr(err)
	}
	return cols, nil
}

func containsFold(list []string, v string) bool {
	for _, item := range list {
		if strings.EqualFold(item, v) {
			return true
		}
	}
	return false
}
