package migration

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// panelmeta.go 是宝塔面板元数据的只读容错解析（api-migration.md §4.2.1 扫描口径
// S-92-01；⚠️A17）：仅面板文件/数据库在场时以只读连接打开（mode=ro / query_only，
// 不写不锁），按表/列存在性容错提取迁移元数据（站点备注、计划任务名称与类型、
// 节点项目、防火墙规则），字段缺失降级、不依赖宝塔版本号；解析失败由调用方降级
// 为「无面板元数据」并标注 note，不影响磁盘实况扫描。不读取宝塔账号密码等无关
// 敏感字段（只取白名单列）。

// PanelSite 是面板元数据中的站点补充信息（备注/路径）。
type PanelSite struct {
	Name   string
	Path   string
	Remark string
}

// PanelCron 是面板元数据中的计划任务条目。
type PanelCron struct {
	Name    string
	Type    string
	Expr    string
	ExprOK  bool
	Command string
	Remark  string
}

// PanelNodeProject 是面板元数据中的 Node 项目管理器项目（容错读取）。
type PanelNodeProject struct {
	Name        string
	ProjectDir  string
	NodeVersion string
	StartMode   string
	PM2Process  string
	Port        int
	Domains     []string
	PortOK      bool
}

// PanelFirewallRule 是宝塔防火墙放行规则（容错读取）。
type PanelFirewallRule struct {
	PortRange string
	Protocol  string
	Source    string
	Action    string
}

// PanelMeta 是面板元数据投影（仅内存态；不落库、不输出凭据）。
type PanelMeta struct {
	Version      string
	Sites        []PanelSite
	Crons        []PanelCron
	NodeProjects []PanelNodeProject
	Firewall     []PanelFirewallRule
}

// ReadPanelMeta 只读解析面板元数据。metadataRead=false 时 note 说明降级原因；
// 不会因面板数据库不可读/缺表而返回错误（容错降级，⚠️A17）。
func ReadPanelMeta(ctx context.Context, panelDir string) (meta PanelMeta, metadataRead bool, note string) {
	meta.Version = ReadPanelVersion(panelDir)
	dbPath := filepath.Join(panelDir, "data", "default.db")
	if _, err := os.Stat(dbPath); err != nil {
		return meta, false, "面板数据库不存在，按磁盘实况扫描"
	}
	db, err := openReadOnlySQLite(dbPath)
	if err != nil {
		return meta, false, "面板数据库只读打开失败，按磁盘实况扫描"
	}
	defer func() { _ = db.Close() }()
	if err := db.PingContext(ctx); err != nil {
		return meta, false, "面板数据库不可读，按磁盘实况扫描"
	}
	// 探测一次 sqlite_master（损坏/非 SQLite 文件在首次查询时报错 → 降级）。
	var probe int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master`).Scan(&probe); err != nil {
		return meta, false, "面板数据库不可读，按磁盘实况扫描"
	}
	// 站点：sites 表（name/path/ps 可选）。
	if ok, _ := tableExists(ctx, db, "sites"); ok {
		rows, _ := queryRows(ctx, db, "sites")
		for _, r := range rows {
			meta.Sites = append(meta.Sites, PanelSite{
				Name:   firstNonEmpty(r, "name", "site_name"),
				Path:   firstNonEmpty(r, "path", "site_path"),
				Remark: firstNonEmpty(r, "ps", "remark", "note"),
			})
		}
	}
	// 计划任务：crontab 表。
	if ok, _ := tableExists(ctx, db, "crontab"); ok {
		rows, _ := queryRows(ctx, db, "crontab")
		for _, r := range rows {
			c := PanelCron{
				Name:    firstNonEmpty(r, "name", "sName", "remark"),
				Type:    firstNonEmpty(r, "type", "sType"),
				Command: firstNonEmpty(r, "sBody", "command", "cmd"),
				Remark:  firstNonEmpty(r, "remark", "ps"),
			}
			c.Expr, c.ExprOK = btCronExpr(c.Type, r)
			meta.Crons = append(meta.Crons, c)
		}
	}
	// Node 项目管理器：nodejs 表（容错；不同版本表名/列名差异降级为空）。
	if ok, _ := tableExists(ctx, db, "nodejs"); ok {
		rows, _ := queryRows(ctx, db, "nodejs")
		for _, r := range rows {
			p := PanelNodeProject{
				Name:        firstNonEmpty(r, "name", "project_name", "title"),
				ProjectDir:  firstNonEmpty(r, "project_dir", "dir", "path"),
				NodeVersion: firstNonEmpty(r, "node_version", "version", "nodeVersion"),
				StartMode:   firstNonEmpty(r, "start_mode", "type", "startMode", "manager", "start_command", "command", "script"),
				PM2Process:  firstNonEmpty(r, "pm2_process_name", "pm2_name", "pm2", "process_name"),
			}
			if v, ok := atoiOK(firstNonEmpty(r, "port", "listen_port")); ok {
				p.Port, p.PortOK = v, true
			}
			if d := firstNonEmpty(r, "domains", "domain"); d != "" {
				for _, part := range strings.FieldsFunc(d, func(c rune) bool { return c == ',' || c == '\n' || c == ' ' }) {
					if part = strings.TrimSpace(part); part != "" {
						p.Domains = append(p.Domains, part)
					}
				}
			}
			if p.Domains == nil {
				p.Domains = []string{}
			}
			meta.NodeProjects = append(meta.NodeProjects, p)
		}
	}
	// 防火墙规则：default.db 内 firewall 表，否则 data/firewall.db（只读）。
	meta.Firewall = readPanelFirewall(ctx, db, filepath.Join(panelDir, "data", "firewall.db"))
	return meta, true, ""
}

// ReadPanelVersion 只读面板版本文件（best-effort；失败返回空串）。
func ReadPanelVersion(panelDir string) string {
	for _, rel := range []string{filepath.Join("data", "version.pl"), "version.pl"} {
		b, err := os.ReadFile(filepath.Join(panelDir, rel))
		if err != nil {
			continue
		}
		v := strings.TrimSpace(strings.Trim(string(b), "\r\n\x00"))
		if v != "" && len(v) <= 64 {
			return v
		}
	}
	return ""
}

func readPanelFirewall(ctx context.Context, defaultDB *sql.DB, fwDBPath string) []PanelFirewallRule {
	var rows []rowMap
	if ok, _ := tableExists(ctx, defaultDB, "firewall"); ok {
		rows, _ = queryRows(ctx, defaultDB, "firewall")
	} else if _, err := os.Stat(fwDBPath); err == nil {
		if fwDB, err := openReadOnlySQLite(fwDBPath); err == nil {
			defer func() { _ = fwDB.Close() }()
			if ok, _ := tableExists(ctx, fwDB, "firewall"); ok {
				rows, _ = queryRows(ctx, fwDB, "firewall")
			}
		}
	}
	out := make([]PanelFirewallRule, 0, len(rows))
	for _, r := range rows {
		rule := PanelFirewallRule{
			PortRange: firstNonEmpty(r, "port", "ports", "port_range"),
			Protocol:  strings.ToLower(firstNonEmpty(r, "protocol", "proto")),
			Source:    firstNonEmpty(r, "address", "src", "source"),
			Action:    strings.ToLower(firstNonEmpty(r, "types", "action")),
		}
		if rule.Protocol == "" {
			rule.Protocol = "tcp"
		}
		if rule.Action == "" || (rule.Action != "allow" && rule.Action != "deny") {
			rule.Action = "allow"
		}
		if rule.PortRange == "" {
			continue
		}
		out = append(out, rule)
	}
	return out
}

// openReadOnlySQLite 以只读模式打开外部 SQLite（宝塔面板数据库；不写不锁）。
func openReadOnlySQLite(path string) (*sql.DB, error) {
	dsn := "file:" + filepath.ToSlash(path) + "?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(2000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open panel sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	return db, nil
}

// tableExists 检查表存在性（参数化；表名为静态白名单常量）。
func tableExists(ctx context.Context, db *sql.DB, table string) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("check table %s: %w", table, err)
	}
	return n > 0, nil
}

type rowMap map[string]string

// queryRows 读取整表（静态表名白名单；SELECT * 避免动态列拼接；列值统一转字符串）。
func queryRows(ctx context.Context, db *sql.DB, table string) ([]rowMap, error) {
	var query string
	switch table {
	case "sites":
		query = `SELECT * FROM sites LIMIT 500`
	case "crontab":
		query = `SELECT * FROM crontab LIMIT 500`
	case "nodejs":
		query = `SELECT * FROM nodejs LIMIT 500`
	case "firewall":
		query = `SELECT * FROM firewall LIMIT 2000`
	default:
		return nil, fmt.Errorf("panel meta: table %q not in whitelist", table)
	}
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query panel table %s: %w", table, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("columns panel table %s: %w", table, err)
	}
	out := make([]rowMap, 0)
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, fmt.Errorf("scan panel table %s: %w", table, err)
		}
		m := make(rowMap, len(cols))
		for i, c := range cols {
			m[c] = toText(vals[i])
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows panel table %s: %w", table, err)
	}
	return out, nil
}

func toText(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case []byte:
		return strings.TrimSpace(string(x))
	case string:
		return strings.TrimSpace(x)
	case int64:
		return fmt.Sprintf("%d", x)
	case float64:
		return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%f", x), "0"), ".")
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", x))
	}
}

func firstNonEmpty(m rowMap, keys ...string) string {
	for _, k := range keys {
		if v := m[k]; v != "" {
			return v
		}
	}
	return ""
}

func atoiOK(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

// btCronExpr 将宝塔面板任务类型与 where_* 字段映射为 5 段 cron 表达式（容错：
// 未知类型或字段缺失时 ExprOK=false，调用方据此判 manual，不虚构表达式）。
func btCronExpr(typ string, r rowMap) (string, bool) {
	hour := firstNonEmpty(r, "where_hour")
	minute := firstNonEmpty(r, "where_minute")
	day := firstNonEmpty(r, "where_day")
	week := firstNonEmpty(r, "where_week")
	month := firstNonEmpty(r, "where_month")
	switch strings.ToLower(strings.TrimSpace(typ)) {
	case "day":
		if minute == "" || hour == "" {
			return "", false
		}
		return minute + " " + hour + " * * *", true
	case "hour":
		if minute == "" {
			return "", false
		}
		return minute + " * * * *", true
	case "minute":
		if minute == "" {
			return "", false
		}
		return "*/" + minute + " * * * *", true
	case "week":
		if minute == "" || hour == "" || week == "" {
			return "", false
		}
		return minute + " " + hour + " * * " + week, true
	case "month":
		if minute == "" || hour == "" || day == "" {
			return "", false
		}
		return minute + " " + hour + " " + day + " * *", true
	case "n",
		"hour-n",
		"day-n":
		// 宝塔「N 分钟/N 小时」间隔类任务的表达式字段语义随版本变化，保守不解析。
		return "", false
	}
	if minute == "" || hour == "" {
		return "", false
	}
	if month == "" {
		month = "*"
	}
	if day == "" {
		day = "*"
	}
	if week == "" {
		week = "*"
	}
	return minute + " " + hour + " " + day + " " + month + " " + week, true
}
