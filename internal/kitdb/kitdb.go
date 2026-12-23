/** kitdb.go 数据库处理（PostgreSQL/SQLite） by:Leftyer dt:2024-08-06 */

package kitdb

import (
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

/** 数据库类型常量 by:Leftyer dt:2024-08-06 */
const (
	DBTypePostgreSQL = `postgresql`
	DBTypeSQLite     = `sqlite`
)

/** 数据库连接配置 by:Leftyer dt:2024-08-06 */
type DBConfig struct {
	DBType      string /** 数据库类型：postgresql 或 sqlite by:Leftyer dt:2026-12-23 */
	ConnStr     string /** 连接串 by:Leftyer dt:2026-12-23 */
	DBName      string /** 数据库名，仅 sqlite 需要 by:Leftyer dt:2026-12-23 */
	Password    string /** 口令，仅 SQLite 加密时需要 by:Leftyer dt:2026-12-23 */
	MaxOpenConn int    /** 最大连接数 by:Leftyer dt:2026-12-23 */
	MaxIdleConn int    /** Maximum idle connections; PostgreSQL 由连接池托管，该字段不生效 by:Leftyer dt:2026-12-23 */
}

/** 数据库操作统一接口 by:Leftyer dt:2024-08-06 */
type DBer interface {
	Raw() any

	GetTableNames(ctx context.Context) ([]string, error)
	GetTableColumns(ctx context.Context, tbl string) ([]ColumnInfo, error)

	Exec(ctx context.Context, query string, args ...any) (DBResult, error)
	Query(ctx context.Context, query string, args ...any) (Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) Row

	Close() error
}

/** 列元信息 by:Leftyer dt:2024-08-06 */
type ColumnInfo struct {
	Name         string
	DataType     string
	UDTName      string
	IsNullable   bool
	DefaultValue *string
	Position     int
}

/** 写操作结果 by:Leftyer dt:2024-08-06 */
type DBResult interface {
	RowsAffected() (int64, error)
}

/** 多行结果集 by:Leftyer dt:2024-08-06 */
type Rows interface {
	Next() bool
	Scan(dest ...any) error
	Close() error
	Err() error
}

/** 单行结果 by:Leftyer dt:2024-08-06 */
type Row interface {
	Scan(dest ...any) error
}

/** 按配置开库并返回统一接口 by:Leftyer dt:2024-08-06 */
func DBCore(cfg DBConfig) (DBer, error) {
	switch cfg.DBType {
	case DBTypePostgreSQL:
		return openPostgreSQL(cfg)
	case DBTypeSQLite:
		return openSQLite(cfg)
	default:
		return nil, fmt.Errorf(`unsupported db type: %s`, cfg.DBType)
	}
}

/** 匹配 PostgreSQL 的 $n 占位符 by:Leftyer dt:2024-08-06 */
var sqlArgRegex = regexp.MustCompile(`\$(\d+)`)

/** 密钥、哈希与令牌的识别口径：32 位以上连续 hex/base64 视为敏感串 by:Leftyer dt:2026-12-20 */
var secretArgRegex = regexp.MustCompile(`^[A-Za-z0-9+/=_\-]{32,}$`)

/** 手机号与证件号识别口径：11 位数字且以 1 开头 by:Leftyer dt:2026-12-20 */
var phoneArgRegex = regexp.MustCompile(`^1\d{10}$`)

/** 审计日志用 SQL 还原：保留可直接执行的形态，但密钥、哈希、手机号一律脱敏，避免日志本身成为泄漏源 by:Leftyer dt:2026-12-20 */
func LogSql(sql string, args ...any) string {
	return sqlArgRegex.ReplaceAllStringFunc(sql, func(m string) string {
		i, _ := strconv.Atoi(m[1:])
		if i < 1 || i > len(args) {
			return m
		}
		switch v := args[i-1].(type) {
		case string:
			return fmt.Sprintf(`'%s'`, strings.ReplaceAll(maskArg(v), `'`, `''`))
		case nil:
			return `NULL`
		default:
			return fmt.Sprintf(`%v`, v)
		}
	})
}

/** 单个字符串参数的脱敏：敏感串整体掩码，手机号保留前 3 后 4，超长文本截断并标注原长 by:Leftyer dt:2026-12-20 */
func maskArg(v string) string {
	switch {
	case secretArgRegex.MatchString(v) && !phoneArgRegex.MatchString(v):
		return `***`
	case phoneArgRegex.MatchString(v):
		return v[:3] + `****` + v[7:]
	case len([]rune(v)) > 64:
		r := []rune(v)
		return string(r[:32]) + fmt.Sprintf(`...(%d)`, len(r))
	}
	return v
}

/** 生成 $1,$2,... 的占位符串，个数为 n* by:Leftyer dt:2024-08-06 */
func Placeholders(n int) string {
	if n <= 0 {
		return ``
	}
	items := make([]string, n)
	for i := range n {
		items[i] = fmt.Sprintf(`$%d`, i+1)
	}
	return strings.Join(items, `,`)
}

/** DataBase-SortedValues 按键排序返回字段名与对应值 by:Leftyer dt:2024-08-06 */
func SortedValues(data map[string]any) ([]string, []any) {
	fields := slices.Sorted(maps.Keys(data))
	values := make([]any, len(fields))
	for i, field := range fields {
		values[i] = data[field]
	}
	return fields, values
}

/** DataBase-ColumnTypeOfMeta 按列元数据类型名映射 SQL 列类型 by:Leftyer dt:2024-08-06 */
func ColumnTypeOfMeta(metaType string) string {
	switch metaType {
	case `number`:
		return `REAL`
	case `boolean`:
		return `INTEGER`
	}
	return `TEXT`
}

/** DataBase-ColumnTypeOfValue 根据 Go 值推断 SQL 列类型 by:Leftyer dt:2024-08-06 */
func ColumnTypeOfValue(value any) string {
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return `INTEGER`
	case float32, float64:
		return `REAL`
	case bool:
		return `INTEGER`
	}
	return `TEXT`
}
