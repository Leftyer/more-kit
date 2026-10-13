/*
 * kitDB.go DataBase-difine
 * by:Leftyer
 * dt:2025-11-19
 */
package kitDB

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

/* DataBase-type-difine by:Leftyer dt:2025-11-01 */
const (
	DBTypePostgreSQL = "postgresql"
	DBTypeSQLite     = "sqlite"
)

/* DataBase-Config-difine by:Leftyer dt:2025-11-01 */
type DBConfig struct {
	DBType      string /* Database type: postgresql or sqlite */
	ConnStr     string /* Connection string */
	DBName      string /* Database name, required only for sqlite */
	Password    string /* Only SQLite encryption is required */
	MaxOpenConn int    /* Maximum open connections, effective only for postgresql */
	MaxIdleConn int    /* Maximum idle connections, effective only for postgresql */
}

/* DataBase-DBer-difine by:Leftyer dt:2025-11-19 */
type DBer interface { /*Unified database interface*/
	Raw() any

	GetTableNames(ctx context.Context) ([]string, error)
	GetTableColumns(ctx context.Context, tbl string) ([]ColumnInfo, error)

	Exec(ctx context.Context, query string, args ...any) (DBResult, error)
	Query(ctx context.Context, query string, args ...any) (Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) Row

	Close() error
}

/* DataBase-ColumnInfo-difine by:Leftyer dt:2025-11-19 */
type ColumnInfo struct {
	Name         string
	DataType     string
	UDTName      string
	IsNullable   bool
	DefaultValue *string
	Position     int
}

/* DataBase-DBResult-difine by:Leftyer dt:2025-11-19 */
type DBResult interface {
	RowsAffected() (int64, error)
	LastInsertId() (int64, error)
}

/* DataBase-Rows-difine by:Leftyer dt:2025-11-19 */
type Rows interface {
	Next() bool
	Scan(dest ...any) error
	Close() error
	Err() error
}

/* DataBase-Row-difine by:Leftyer dt:2025-11-19 */
type Row interface {
	Scan(dest ...any) error
}

/* DataBase-DBCore-difine by:Leftyer dt:2025-11-19 */
func DBCore(cfg DBConfig) (DBer, error) {
	switch cfg.DBType {
	case DBTypePostgreSQL:
		return openPostgreSQL(cfg)
	case DBTypeSQLite:
		return openSQLite(cfg)
	default:
		return nil, fmt.Errorf("unsupported db type: %s", cfg.DBType)
	}
}

/* sqlArgRegex 匹配 PostgreSQL 的 $n 占位符 by:Leftyer dt:2026-09-21 */
var sqlArgRegex = regexp.MustCompile(`\$(\d+)`)

/* DataBase-LogSql by:Leftyer dt:2026-09-21
 * 将 SQL 中的 $n 占位符替换为实参，生成可执行 SQL 用于日志打印 */
func LogSql(sql string, args ...any) string {
	return sqlArgRegex.ReplaceAllStringFunc(sql, func(m string) string {
		i, _ := strconv.Atoi(m[1:])
		if i < 1 || i > len(args) {
			return m
		}
		switch v := args[i-1].(type) {
		case string:
			return fmt.Sprintf("'%s'", strings.ReplaceAll(v, "'", "''"))
		case nil:
			return "NULL"
		default:
			return fmt.Sprintf("%v", v)
		}
	})
}

/* DataBase-Placeholders 生成 $1,$2,... 占位符串 by:Leftyer dt:2026-10-13 */
func Placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	items := make([]string, n)
	for i := range items {
		items[i] = fmt.Sprintf("$%d", i+1)
	}
	return strings.Join(items, ",")
}

/* DataBase-SortedValues 按键排序返回字段名与对应值（稳定构造 INSERT/UPDATE） by:Leftyer dt:2026-10-13 */
func SortedValues(data map[string]any) ([]string, []any) {
	fields := make([]string, 0, len(data))
	for field := range data {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	values := make([]any, len(fields))
	for i, field := range fields {
		values[i] = data[field]
	}
	return fields, values
}

/* DataBase-ColumnType 根据 Go 值推断 SQL 列类型（REAL/INTEGER/TEXT） by:Leftyer dt:2026-10-13 */
func ColumnType(value any) string {
	switch v := value.(type) {
	case string:
		if v == "number" {
			return "REAL"
		}
		if v == "boolean" {
			return "INTEGER"
		}
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return "REAL"
	case bool:
		return "INTEGER"
	}
	return "TEXT"
}
