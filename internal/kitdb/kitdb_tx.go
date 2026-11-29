/* kitdb_tx.go DBer 事务包装，pgx 与 database/sql 双方言 by:Leftyer dt:2026-11-29 */

package kitdb

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

/* Transact 在事务内执行 fn；fn 返回 error 时回滚，成功时提交。不支持事务的驱动退化为直接执行 */
func Transact(ctx context.Context, db DBer, fn func(tx DBer) error) error {
	switch raw := db.Raw().(type) {
	case *pgxpool.Pool:
		tx, err := raw.Begin(ctx)
		if err != nil {
			return fmt.Errorf("开启 PostgreSQL 事务: %w", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if err := fn(pgTxDB{tx: tx, base: db}); err != nil {
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("提交 PostgreSQL 事务: %w", err)
		}
		return nil
	case *sql.DB:
		tx, err := raw.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("开启 SQLite 事务: %w", err)
		}
		defer func() { _ = tx.Rollback() }()
		if err := fn(sqlTxDB{tx: tx, base: db}); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("提交 SQLite 事务: %w", err)
		}
		return nil
	default:
		return fn(db)
	}
}

/* pgTxDB 把 pgx.Tx 适配成 DBer；元数据查询走原句柄，写操作走事务 */
type pgTxDB struct {
	tx   pgx.Tx
	base DBer
}

func (d pgTxDB) Raw() any { return d.tx }
func (d pgTxDB) GetTableNames(ctx context.Context) ([]string, error) {
	return d.base.GetTableNames(ctx)
}
func (d pgTxDB) GetTableColumns(ctx context.Context, tbl string) ([]ColumnInfo, error) {
	return d.base.GetTableColumns(ctx, tbl)
}
func (d pgTxDB) Close() error { return nil }
func (d pgTxDB) Exec(ctx context.Context, query string, args ...any) (DBResult, error) {
	tag, err := d.tx.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgResult{cmdTag: tag}, nil
}
func (d pgTxDB) Query(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := d.tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgRows{Rows: rows}, nil
}
func (d pgTxDB) QueryRow(ctx context.Context, query string, args ...any) Row {
	return pgRow{row: d.tx.QueryRow(ctx, query, args...)}
}

/* sqlTxDB 把 *sql.Tx 适配成 DBer；元数据查询走原句柄，写操作走事务 */
type sqlTxDB struct {
	tx   *sql.Tx
	base DBer
}

func (d sqlTxDB) Raw() any { return d.tx }
func (d sqlTxDB) GetTableNames(ctx context.Context) ([]string, error) {
	return d.base.GetTableNames(ctx)
}
func (d sqlTxDB) GetTableColumns(ctx context.Context, tbl string) ([]ColumnInfo, error) {
	return d.base.GetTableColumns(ctx, tbl)
}
func (d sqlTxDB) Close() error { return nil }
func (d sqlTxDB) Exec(ctx context.Context, query string, args ...any) (DBResult, error) {
	res, err := d.tx.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return sqliteResult{res}, nil
}
func (d sqlTxDB) Query(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := d.tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return sqliteRows{rows}, nil
}
func (d sqlTxDB) QueryRow(ctx context.Context, query string, args ...any) Row {
	return sqliteRow{d.tx.QueryRowContext(ctx, query, args...)}
}
