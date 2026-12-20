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

	"github.com/Leftyer/more-kit/internal/kitencryption"
	_ "github.com/thinkgos/go-sqlcipher"
)

/** 历史全生态库口令：仅用于打开存量库并原子换钥，禁止新库使用 by:Leftyer dt:2026-12-20 */
const legacyDBPassword = kitencryption.LegacyKey

/** 库口令解析：历史常量换成机器主密钥，其余原样透传 by:Leftyer dt:2026-12-20 */
func resolveDBPassword(password string) (string, error) {
	if password != legacyDBPassword {
		return password, nil
	}
	return kitencryption.MachineKeyHex()
}

/** 表名白名单 by:Leftyer dt:2024-08-06 */
var tableNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

/** 数据库名白名单 by:Leftyer dt:2024-08-06 */
var dbNamePattern = regexp.MustCompile(`^[A-Za-z0-9_\-]+$`)

/** SQLite 连接持有者 by:Leftyer dt:2024-08-06 */
type sqliteDB struct {
	db *sql.DB
}

/** 拼装连接串 by:Leftyer dt:2024-08-06 */
func buildDsn(dbPath, dbName, password string) string {
	dsn := filepath.Join(dbPath, dbName+`.db`)
	if password != `` {
		key := hex.EncodeToString([]byte(password))
		return dsn + `?_pragma_key=` + url.QueryEscape(key) + `&_journal_mode=WAL&_busy_timeout=5000`
	}
	return dsn + `?_journal_mode=WAL&_busy_timeout=5000`
}

/** 打开 SQLite 库并按需建目录 by:Leftyer dt:2024-08-06 */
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

	effective, err := resolveDBPassword(cfg.Password)
	if err != nil {
		return nil, fmt.Errorf(`派生数据库口令失败: %w`, err)
	}
	db, err := openSQLiteHandle(cfg, dbPath, effective)
	if err != nil {
		return nil, err
	}
	probeCtx, probeCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer probeCancel()
	probeErr := probeSQLite(probeCtx, db.db)
	if probeErr == nil {
		return db, nil
	}
	_ = db.Close()
	if effective == legacyDBPassword {
		return nil, fmt.Errorf(`打开 SQLite 库失败: %w`, probeErr)
	}
	/** 存量库仍是历史口令：用历史口令打开后原子换钥，换钥失败必须上抛，不能静默留在旧钥 by:Leftyer dt:2026-12-20 */
	legacyDB, err := openSQLiteHandle(cfg, dbPath, legacyDBPassword)
	if err != nil {
		return nil, err
	}
	rekeyCtx, rekeyCancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer rekeyCancel()
	if err := rekeySQLite(rekeyCtx, legacyDB.db, effective); err != nil {
		_ = legacyDB.Close()
		return nil, fmt.Errorf(`SQLite 库换钥失败: %w`, err)
	}
	if err := legacyDB.Close(); err != nil {
		return nil, fmt.Errorf(`换钥后关闭 SQLite 库失败: %w`, err)
	}
	db, err = openSQLiteHandle(cfg, dbPath, effective)
	if err != nil {
		return nil, err
	}
	if err := probeSQLite(probeCtx, db.db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf(`换钥后复核 SQLite 库失败: %w`, err)
	}
	return db, nil
}

/** 连接串里的口令会被驱动带进错误文本，返回前必须抹掉，否则日志即泄漏源 by:Leftyer dt:2026-12-20 */
func redactDBError(err error, password string) error {
	if err == nil || password == `` {
		return nil
	}
	key := hex.EncodeToString([]byte(password))
	msg := strings.ReplaceAll(err.Error(), url.QueryEscape(key), `***`)
	return fmt.Errorf(`%s`, strings.ReplaceAll(msg, key, `***`))
}

/** 校验口令能否真正打开库：Ping 不校验密钥，必须读一次 sqlite_master by:Leftyer dt:2026-12-20 */
func probeSQLite(ctx context.Context, db *sql.DB) error {
	var n int
	return db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master`).Scan(&n)
}

/** 按口令开一个 sqlite 句柄并设置连接池参数 by:Leftyer dt:2026-12-20 */
func openSQLiteHandle(cfg DBConfig, dbPath, password string) (*sqliteDB, error) {
	db, err := sql.Open(`sqlite3`, buildDsn(dbPath, cfg.DBName, password))
	if err != nil {
		return nil, fmt.Errorf(`open sqlite: %w`, redactDBError(err, password))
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
	return &sqliteDB{db: db}, nil
}

/** SQLCipher 换钥：与 _pragma_key 同口径传 hex 口令，写完由调用方重开复核 by:Leftyer dt:2026-12-20 */
func rekeySQLite(ctx context.Context, db *sql.DB, password string) error {
	key := strings.ReplaceAll(hex.EncodeToString([]byte(password)), `'`, `''`)
	_, err := db.ExecContext(ctx, `PRAGMA rekey = '`+key+`'`)
	return err
}

/** 只读安装目录下的兜底数据目录 by:Leftyer dt:2024-08-06 */
func defaultSQLiteDir() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == `` {
		return ``
	}
	return filepath.Join(dir, `morekit`, `data`)
}

/** sqliteDB.Raw 返回底层 *sql.DB by:Leftyer dt:2024-08-06 */
func (d *sqliteDB) Raw() any { return d.db }

/** 把 WAL 归并进主库 by:Leftyer dt:2024-08-06 */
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

/** 只读查询能力 by:Leftyer dt:2024-08-06 */
type sqlQueryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

/** 取全部用户表名 by:Leftyer dt:2024-08-06 */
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

/** 用 pragma table_info 取列元信息 by:Leftyer dt:2024-08-06 */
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
