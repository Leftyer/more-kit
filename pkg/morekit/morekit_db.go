/* morekit_db.go 数据库连接与初始化 SQL 门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
)

/*---------------  Database Area ---------------*/

/* DataBase-type-define by:Leftyer dt:2025-11-01 */
const (
	DBTypePostgreSQL = kitdb.DBTypePostgreSQL
	DBTypeSQLite     = kitdb.DBTypeSQLite
)

type (
	/* Database-DBConfig by:Leftyer dt:2025-11-19 */
	DBConfig = kitdb.DBConfig
	/* Database-DBer by:Leftyer dt:2025-11-19 */
	DBer = kitdb.DBer
)

/* Database-Core by:Leftyer dt:2025-11-01 */
func DBCore(acfg DBConfig) (DBer, error) {
	return kitdb.DBCore(acfg)
}

/* Database-LogSql by:Leftyer dt:2026-09-21 */
func DBLogSql(sql string, args ...any) string {
	return kitdb.LogSql(sql, args...)
}

/* Database-Placeholders by:Leftyer dt:2026-10-13 */
func DBPlaceholders(n int) string {
	return kitdb.Placeholders(n)
}

/* Database-SortedValues by:Leftyer dt:2026-10-13 */
func DBSortedValues(data map[string]any) ([]string, []any) {
	return kitdb.SortedValues(data)
}

/* Database-ColumnType by:Leftyer dt:2026-10-13 */
func DBColumnType(value any) string {
	return kitdb.ColumnTypeOfValue(value)
}

/** DBSetLogger 注入初始化 SQL 的失败日志 */
func DBSetLogger(fn func(format string, args ...any)) {
	kitdb.SetLogger(fn)
}

/** DBExecSQL 执行单条初始化 SQL，失败时记录 tag 日志 */
func DBExecSQL(ctx context.Context, db DBer, tag string, query string, args ...any) error {
	return kitdb.ExecSQL(ctx, db, tag, query, args...)
}

/** DBExecAll 顺序执行初始化 SQL，遇错即停 */
func DBExecAll(ctx context.Context, db DBer, tag string, queries ...string) error {
	return kitdb.ExecAll(ctx, db, tag, queries...)
}
