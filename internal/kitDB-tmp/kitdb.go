/*
 * kitDB.go DataBase-difine
 * by:Leftyer
 * dt:2025-11-19
 */
package kitDB

import (
	"context"
	"fmt"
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
