/* kitDB_Sqlite.go SQLite-define by:Leftyer dt:2025-11-19 */

package kitdb

import (
	"context"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"

	_ "github.com/thinkgos/go-sqlcipher"
)

/* 表名白名单 */
var tableNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

/* SQLite-connection holder by:Leftyer dt:2025-11-19 */
type sqliteDB struct {
	db *sql.DB
}

/* SQLite-buildDsn-construct dsn with optional encryption by:Leftyer dt:2025-11-19 */
func buildDsn(dbPath, dbName, password string) string {
	dsn := filepath.Join(dbPath, dbName+".db")
	if password != "" {
		key := hex.EncodeToString([]byte(password))
		dsn += fmt.Sprintf("?_pragma_key=%s&_journal_mode=WAL", url.QueryEscape(key))
	} else {
		dsn += "?_journal_mode=WAL"
	}
	return dsn
}

/* SQLite-openSQLite-define by:Leftyer dt:2025-11-19 */
func openSQLite(cfg DBConfig) (DBer, error) {
	var dbPath string
	if cfg.ConnStr != "" {
		dbPath = cfg.ConnStr
	} else {
		dir, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("获取工作目录失败: %w", err)
		}
		dbPath = filepath.Join(dir, "data")
	}
	if err := os.MkdirAll(dbPath, 0755); err != nil {
		return nil, fmt.Errorf("创建 SQLite 目录 %s 失败: %w", dbPath, err)
	}

	dsn := buildDsn(dbPath, cfg.DBName, cfg.Password)

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	maxOpen := cfg.MaxOpenConn
	if maxOpen <= 0 {
		maxOpen = 1
	}
	maxIdle := cfg.MaxIdleConn
	if maxIdle <= 0 || maxIdle > maxOpen {
		maxIdle = maxOpen
	}
	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)
	db.SetConnMaxLifetime(0)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	return &sqliteDB{db: db}, nil
}

/* SQLite-Raw-return underlying *sql.DB by:Leftyer dt:2025-11-19 */
func (d *sqliteDB) Raw() any { return d.db }

/* SQLite-Close-close db and cached stmts by:Leftyer dt:2025-11-19 */
func (d *sqliteDB) Close() error {
	return d.db.Close()
}

/* SQLite-GetTableNames-fetch all user tables by:Leftyer dt:2025-11-19 */
func (d *sqliteDB) GetTableNames(ctx context.Context) ([]string, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var list []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		list = append(list, name)
	}
	return list, rows.Err()
}

/* SQLite-GetTableColumns-fetch pragma table_info by:Leftyer dt:2025-11-19 */
func (d *sqliteDB) GetTableColumns(ctx context.Context, tbl string) ([]ColumnInfo, error) {
	if !tableNamePattern.MatchString(tbl) {
		return nil, fmt.Errorf("无效的表名 %q", tbl)
	}
	rows, err := d.db.QueryContext(ctx, "PRAGMA table_info("+tbl+")")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var list []ColumnInfo
	for rows.Next() {
		var cid, notNull, pk int
		var name, typ string
		var def sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notNull, &def, &pk); err != nil {
			return nil, err
		}
		ci := ColumnInfo{
			Name:       name,
			DataType:   typ,
			UDTName:    typ,
			IsNullable: notNull == 0,
			Position:   cid + 1,
		}
		if def.Valid {
			ci.DefaultValue = &def.String
		}
		list = append(list, ci)
	}
	return list, rows.Err()
}

/* SQLite-Exec-execute SQL by:Leftyer dt:2025-11-19 */
func (d *sqliteDB) Exec(ctx context.Context, query string, args ...any) (DBResult, error) {
	res, err := d.db.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return sqliteResult{res}, nil
}

/* SQLite-Query-query rows by:Leftyer dt:2025-11-19 */
func (d *sqliteDB) Query(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := d.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return sqliteRows{rows}, nil
}

/* SQLite-QueryRow-query single row by:Leftyer dt:2025-11-19 */
func (d *sqliteDB) QueryRow(ctx context.Context, query string, args ...any) Row {
	return sqliteRow{d.db.QueryRowContext(ctx, query, args...)}
}

/* SQLite-result wrapper by:Leftyer dt:2025-11-19 */
type sqliteResult struct{ sql.Result }

func (r sqliteResult) RowsAffected() (int64, error) { return r.Result.RowsAffected() }
func (r sqliteResult) LastInsertId() (int64, error) { return r.Result.LastInsertId() }

/* SQLite-rows wrapper by:Leftyer dt:2025-11-19 */
type sqliteRows struct{ *sql.Rows }

func (r sqliteRows) Close() error { return r.Rows.Close() }

/* SQLite-row wrapper by:Leftyer dt:2025-11-19 */
type sqliteRow struct{ *sql.Row }

func (r sqliteRow) Scan(dest ...any) error { return r.Row.Scan(dest...) }
