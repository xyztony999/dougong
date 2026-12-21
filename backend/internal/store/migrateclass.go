package store

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

// migrateclass.go 是内嵌迁移清单的只读导出与「回滚安全」机械判定（api-panel-core.md
// v3.8 D-P31 / PANEL_025）：
//   - Migrations 供 CLI `dougong migrations-list`（可执行性预检）与面板侧对比目标
//     版本迁移清单共用；
//   - ClassifyMigration 按迁移 SQL 的顶层语句类型判定：纯新增 = 建表 / 加列 /
//     建索引 / 建视图；其余（DROP / RENAME / 改约束 / 重建表 / 数据改写 / 触发器 /
//     多动作 ALTER 等）一律 other —— 非纯新增版本不允许在面板内回滚。

// Migration 是一条内嵌迁移（ID = 文件名去 .sql 后缀，SQL = 迁移体原文）。
type Migration struct {
	ID  string
	SQL string
}

// Migrations 按文件名序返回全部内嵌迁移。
func Migrations() ([]Migration, error) {
	names, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		return nil, fmt.Errorf("migrations: glob: %w", err)
	}
	sort.Strings(names)
	out := make([]Migration, 0, len(names))
	for _, name := range names {
		b, err := migrationsFS.ReadFile(name)
		if err != nil {
			return nil, fmt.Errorf("migrations: read %s: %w", name, err)
		}
		out = append(out, Migration{ID: strings.TrimSuffix(filepath.Base(name), ".sql"), SQL: string(b)})
	}
	return out, nil
}

// 迁移顶层语句分类（D-P31 常量）。
const (
	MigrationCreateTable = "create_table"
	MigrationAddColumn   = "add_column"
	MigrationCreateIndex = "create_index"
	MigrationCreateView  = "create_view"
	// MigrationAdditiveKind 多条纯新增语句混合类型（仍属纯新增）。
	MigrationAdditiveKind = "additive"
	MigrationOther        = "other"
)

// MigrationAdditive 报告分类是否为纯新增（建表 / 加列 / 建索引 / 建视图 / 混合纯新增）。
func MigrationAdditive(kind string) bool {
	switch kind {
	case MigrationCreateTable, MigrationAddColumn, MigrationCreateIndex, MigrationCreateView, MigrationAdditiveKind:
		return true
	}
	return false
}

// ClassifyMigration 机械判定迁移 SQL 的顶层语句类型（D-P31）：全部语句均为同一
// 类纯新增 → 该类；多种纯新增混合 → additive；任一语句非纯新增 → other；空迁移
// → other。
func ClassifyMigration(sql string) string {
	stmts := splitSQLStatements(stripSQLComments(sql))
	if len(stmts) == 0 {
		return MigrationOther
	}
	kind := ""
	for _, st := range stmts {
		k := classifyStatement(st)
		if k == MigrationOther {
			return MigrationOther
		}
		if kind == "" {
			kind = k
		} else if kind != k {
			kind = MigrationAdditiveKind
		}
	}
	return kind
}

// stripSQLComments 去除 -- 行注释与 /* */ 块注释（引号内的内容不动）。
func stripSQLComments(sql string) string {
	var b strings.Builder
	b.Grow(len(sql))
	for i := 0; i < len(sql); i++ {
		c := sql[i]
		switch {
		case c == '\'' || c == '"' || c == '`':
			quote := c
			b.WriteByte(c)
			i++
			for ; i < len(sql); i++ {
				b.WriteByte(sql[i])
				if sql[i] == quote {
					if i+1 < len(sql) && sql[i+1] == quote { // 转义重复引号
						i++
						b.WriteByte(sql[i])
						continue
					}
					break
				}
			}
		case c == '-' && i+1 < len(sql) && sql[i+1] == '-':
			for i < len(sql) && sql[i] != '\n' {
				i++
			}
			if i < len(sql) {
				b.WriteByte('\n')
			}
		case c == '/' && i+1 < len(sql) && sql[i+1] == '*':
			i += 2
			for i+1 < len(sql) && !(sql[i] == '*' && sql[i+1] == '/') {
				i++
			}
			i++ // 跳过 '/'
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// splitSQLStatements 按顶层分号切分语句（引号内的分号不切）。
func splitSQLStatements(sql string) []string {
	var out []string
	var cur strings.Builder
	for i := 0; i < len(sql); i++ {
		c := sql[i]
		if c == '\'' || c == '"' || c == '`' {
			quote := c
			cur.WriteByte(c)
			i++
			for ; i < len(sql); i++ {
				cur.WriteByte(sql[i])
				if sql[i] == quote {
					if i+1 < len(sql) && sql[i+1] == quote {
						i++
						cur.WriteByte(sql[i])
						continue
					}
					break
				}
			}
			continue
		}
		if c == ';' {
			if s := strings.TrimSpace(cur.String()); s != "" {
				out = append(out, s)
			}
			cur.Reset()
			continue
		}
		cur.WriteByte(c)
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		out = append(out, s)
	}
	return out
}

// stripLiterals 把字符串字面量与引号标识符替换为占位符（关键字 / 逗号扫描前用，
// 避免字面量内容干扰判定）。
func stripLiterals(sql string) string {
	var b strings.Builder
	for i := 0; i < len(sql); i++ {
		c := sql[i]
		if c == '\'' || c == '"' || c == '`' {
			quote := c
			i++
			for ; i < len(sql); i++ {
				if sql[i] == quote {
					if i+1 < len(sql) && sql[i+1] == quote {
						i++
						continue
					}
					break
				}
			}
			b.WriteByte('_')
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func upperWords(st string) []string {
	return strings.Fields(strings.ToUpper(st))
}

func hasWords(words []string, want ...string) bool {
	if len(words) < len(want) {
		return false
	}
	for i, w := range want {
		if words[i] != w {
			return false
		}
	}
	return true
}

func classifyStatement(st string) string {
	words := upperWords(st)
	switch {
	case hasWords(words, "CREATE", "TABLE"), hasWords(words, "CREATE", "TEMP", "TABLE"),
		hasWords(words, "CREATE", "TEMPORARY", "TABLE"):
		return MigrationCreateTable
	case hasWords(words, "CREATE", "UNIQUE", "INDEX"), hasWords(words, "CREATE", "INDEX"):
		return MigrationCreateIndex
	case hasWords(words, "CREATE", "VIEW"), hasWords(words, "CREATE", "TEMP", "VIEW"):
		return MigrationCreateView
	case hasWords(words, "ALTER", "TABLE"):
		return classifyAlterTable(st)
	}
	return MigrationOther
}

// classifyAlterTable 仅接受「ALTER TABLE <表名> ADD [COLUMN] <列定义>」单动作
// （加列）；含多动作（顶层逗号）、DROP / RENAME / 约束动作等一律 other。
func classifyAlterTable(st string) string {
	clean := stripLiterals(st)
	// 跳过 ALTER TABLE <name>（表名可能带引号——stripLiterals 已把引号名换为 _）。
	pos := skipKeyword(clean, "ALTER")
	if pos < 0 {
		return MigrationOther
	}
	pos2 := skipKeyword(clean[pos:], "TABLE")
	if pos2 < 0 {
		return MigrationOther
	}
	space := " \t\r\n"
	rest := strings.TrimLeft(clean[pos+pos2:], space)
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return MigrationOther
	}
	rest = strings.TrimLeft(rest[len(fields[0]):], space)
	restWords := upperWords(rest)
	if len(restWords) == 0 || restWords[0] != "ADD" {
		return MigrationOther
	}
	trimmed := strings.TrimLeft(rest[len("ADD"):], space)
	upperTrim := strings.ToUpper(trimmed)
	if strings.HasPrefix(upperTrim, "COLUMN ") || strings.HasPrefix(upperTrim, "COLUMN\t") ||
		strings.HasPrefix(upperTrim, "COLUMN\n") || strings.HasPrefix(upperTrim, "COLUMN\r") {
		trimmed = strings.TrimLeft(trimmed[len("COLUMN"):], space)
	}
	if strings.TrimSpace(trimmed) == "" {
		return MigrationOther
	}
	// 顶层逗号（多动作）或 DROP / RENAME / ALTER 动作关键字 → 非纯加列。
	if topLevelComma(trimmed) {
		return MigrationOther
	}
	for _, tok := range upperWords(trimmed) {
		switch strings.Trim(tok, ",()") {
		case "DROP", "RENAME", "ALTER":
			return MigrationOther
		}
	}
	return MigrationAddColumn
}

// skipKeyword 跳过前导关键字及其后的空白，返回剩余起点（找不到返回 -1）。
func skipKeyword(s, kw string) int {
	t := strings.TrimLeft(s, " \t\r\n")
	if len(t) < len(kw) || !strings.EqualFold(t[:len(kw)], kw) {
		return -1
	}
	if len(t) > len(kw) {
		switch t[len(kw)] {
		case ' ', '\t', '\r', '\n':
		default:
			return -1
		}
	}
	for i := len(kw); i < len(t); i++ {
		switch t[i] {
		case ' ', '\t', '\r', '\n':
			continue
		}
		return len(s) - len(t) + i
	}
	return -1
}

// topLevelComma 报告 s 是否存在括号外的逗号（多动作 ALTER 的机械判据）。
func topLevelComma(s string) bool {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				return true
			}
		}
	}
	return false
}
