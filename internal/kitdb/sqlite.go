/** sqlite.go SQLite 驱动适配层 by:Leftyer dt:2024-08-06 */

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
	"strings"
	"time"

	_ "github.com/thinkgos/go-sqlcipher"
)

/** 表名白名单 by:Leftyer dt:2024-08-06 */
var tableNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

/** dbNamePattern 数据库名白名单 by:Leftyer dt:2024-08-06 */
var dbNamePattern = regexp.MustCompile(`^[A-Za-z0-9_\-]+$`)

/** sqliteDB SQLite 连接持有者 by:Leftyer dt:2024-08-06 */
type sqliteDB struct {
	db *sql.DB
}

/** buildDsn 拼装连接串 by:Leftyer dt:2024-08-06 */
func buildDsn(dbPath, dbName, password string) string {
	dsn := filepath.Join(dbPath, dbName+`.db`)
	if password != `` {
		key := hex.EncodeToString([]byte(password))
		return dsn + `?_pragma_key=` + url.QueryEscape(key) + `&_journal_mode=WAL&_busy_timeout=5000`
	}
	return dsn + `?_journal_mode=WAL&_busy_timeout=5000`
}

/** openSQLite 打开 SQLite 库并按需建目录 by:Leftyer dt:2024-08-06 */
func openSQLite(cfg DBConfig) (DBer, error) {
	if cfg.DBName == `` {
		return nil, fmt.Errorf(`SQLite 数据库名不能为空`)
	}
	if !dbNamePattern.MatchString(cfg.DBName) {
		return nil, fmt.Errorf(`SQLite 数据库名 %q 含非法字符，仅允许字母、数字、下划线与短横线`, cfg.DBName)
	}
	var dbPath string
	if cfg.ConnStr != `` {
		dbPath = cfg.ConnStr
	} else {
		dir, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf(`获取工作目录失败: %w`, err)
		}
		dbPath = filepath.Join(dir, `data`)
	}
	if strings.ContainsAny(dbPath, `?#`) {
		return nil, fmt.Errorf(`SQLite 目录 %q 含 ? 或 #，会破坏连接串`, dbPath)
	}
	if err := os.MkdirAll(dbPath, 0o755); err != nil {
		fallback := defaultSQLiteDir()
		if fallback == `` {
			return nil, fmt.Errorf(`创建 SQLite 目录 %s 失败: %w`, dbPath, err)
		}
		if errFallback := os.MkdirAll(fallback, 0o755); errFallback != nil {
			return nil, fmt.Errorf(`创建 SQLite 目录 %s 失败: %w（回落 %s 也失败: %v）`, dbPath, err, fallback, errFallback)
		}
		dbPath = fallback
	}

	dsn := buildDsn(dbPath, cfg.DBName, cfg.Password)

	db, err := sql.Open(`sqlite3`, dsn)
	if err != nil {
		return nil, fmt.Errorf(`open sqlite: %w`, err)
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

	pingCtx, pingCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer pingCancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf(`ping sqlite: %w`, err)
	}
	return &sqliteDB{db: db}, nil
}

/** defaultSQLiteDir 只读安装目录下的兜底数据目录 by:Leftyer dt:2024-08-06 */
func defaultSQLiteDir() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == `` {
		return ``
	}
	return filepath.Join(dir, `morekit`, `data`)
}

/** sqliteDB.Raw 返回底层 *sql.DB by:Leftyer dt:2024-08-06 */
func (d *sqliteDB) Raw() any { return d.db }

/** Checkpoint 把 WAL 归并进主库 by:Leftyer dt:2024-08-06 */
func Checkpoint(ctx context.Context, db DBer) error {
	var busy, logPages, checked int
	if err := db.QueryRow(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&busy, &logPages, &checked); err != nil {
		return fmt.Errorf(`归并 WAL: %w`, err)
	}
	if busy != 0 {
		return fmt.Errorf(`归并 WAL 被占用: busy=%d log=%d checkpointed=%d`, busy, logPages, checked)
	}
	return nil
}

/** sqliteDB.Close 关库 by:Leftyer dt:2024-08-06 */
func (d *sqliteDB) Close() error {
	if err := Checkpoint(context.Background(), d); err != nil && logger != nil {
		logger(`[DB][Close] %v`, err)
	}
	return d.db.Close()
}

/** sqlQueryer 只读查询能力 by:Leftyer dt:2024-08-06 */
type sqlQueryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

/** sqliteTableNames 取全部用户表名 by:Leftyer dt:2024-08-06 */
func sqliteTableNames(ctx context.Context, q sqlQueryer) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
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

/** sqliteTableColumns 用 pragma table_info 取列元信息 by:Leftyer dt:2024-08-06 */
func sqliteTableColumns(ctx context.Context, q sqlQueryer, tbl string) ([]ColumnInfo, error) {
	if !tableNamePattern.MatchString(tbl) {
		return nil, fmt.Errorf(`无效的表名 %q`, tbl)
	}
	rows, err := q.QueryContext(ctx, `PRAGMA table_info(`+tbl+`)`)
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
		ci := ColumnInfo{Name: name, DataType: typ, UDTName: typ, IsNullable: notNull == 0, Position: cid + 1}
		if def.Valid {
			ci.DefaultValue = &def.String
		}
		list = append(list, ci)
	}
	return list, rows.Err()
}

/** sqliteDB.GetTableNames 取全部用户表名 by:Leftyer dt:2024-08-06 */
func (d *sqliteDB) GetTableNames(ctx context.Context) ([]string, error) {
	return sqliteTableNames(ctx, d.db)
}

/** sqliteDB.GetTableColumns 用 pragma table_info 取列元信息 by:Leftyer dt:2024-08-06 */
func (d *sqliteDB) GetTableColumns(ctx context.Context, tbl string) ([]ColumnInfo, error) {
	return sqliteTableColumns(ctx, d.db, tbl)
}

/** sqliteDB.Exec 执行写语句 by:Leftyer dt:2024-08-06 */
func (d *sqliteDB) Exec(ctx context.Context, query string, args ...any) (DBResult, error) {
	return d.db.ExecContext(ctx, query, args...)
}

/** sqliteDB.Query 执行查询 by:Leftyer dt:2024-08-06 */
func (d *sqliteDB) Query(ctx context.Context, query string, args ...any) (Rows, error) {
	return d.db.QueryContext(ctx, query, args...)
}

/** sqliteDB.QueryRow 查询单行 by:Leftyer dt:2024-08-06 */
func (d *sqliteDB) QueryRow(ctx context.Context, query string, args ...any) Row {
	return d.db.QueryRowContext(ctx, query, args...)
}
