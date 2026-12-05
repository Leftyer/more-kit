/* kitdb_tx.go DBer 事务包装，pgx 与 database/sql 双方言 by:Leftyer dt:2024-08-06 */

package kitdb

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

/* Transact 在事务内执行 fn；fn 返回 error 时回滚，成功时提交。不支持事务的驱动退化为直接执行 by:Leftyer dt:2024-08-06 */
func Transact(ctx context.Context, db DBer, fn func(tx DBer) error) error {
	switch raw := db.Raw().(type) {
	case *pgxpool.Pool:
		tx, err := raw.Begin(ctx)
		if err != nil {
			return fmt.Errorf("开启 PostgreSQL 事务: %w", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if err := fn(pgTxDB{tx: tx}); err != nil {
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
		if err := fn(sqlTxDB{tx: tx}); err != nil {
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

/* pgTxDB 把 pgx.Tx 适配成 DBer；元数据查询也走事务连接，避免另开连接死锁 */
type pgTxDB struct{ tx pgx.Tx }

/* Raw 返回底层 pgx 事务句柄 by:Leftyer dt:2024-08-06 */
func (d pgTxDB) Raw() any { return d.tx }

/* GetTableNames 经事务连接查 PostgreSQL 表名 by:Leftyer dt:2024-08-06 */
func (d pgTxDB) GetTableNames(ctx context.Context) ([]string, error) {
	return pgTableNames(ctx, d.tx)
}

/* GetTableColumns 经事务连接查 PostgreSQL 列信息 by:Leftyer dt:2024-08-06 */
func (d pgTxDB) GetTableColumns(ctx context.Context, tbl string) ([]ColumnInfo, error) {
	return pgTableColumns(ctx, d.tx, tbl)
}

/* Close 事务由 Transact 收口，此处空实现 by:Leftyer dt:2024-08-06 */
func (d pgTxDB) Close() error { return nil }

/* Exec 在事务内执行写语句，返回命令标签 by:Leftyer dt:2024-08-06 */
func (d pgTxDB) Exec(ctx context.Context, query string, args ...any) (DBResult, error) {
	tag, err := d.tx.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgResult{cmdTag: tag}, nil
}

/* Query 在事务内查询多行 by:Leftyer dt:2024-08-06 */
func (d pgTxDB) Query(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := d.tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgRows{Rows: rows}, nil
}

/* QueryRow 在事务内查询单行 by:Leftyer dt:2024-08-06 */
func (d pgTxDB) QueryRow(ctx context.Context, query string, args ...any) Row {
	return pgRow{row: d.tx.QueryRow(ctx, query, args...)}
}

/* sqlTxDB 把 *sql.Tx 适配成 DBer；元数据查询也走事务连接，SQLite 单连接池下另开连接必死锁 */
type sqlTxDB struct{ tx *sql.Tx }

/* Raw 返回底层 *sql.Tx 句柄 by:Leftyer dt:2024-08-06 */
func (d sqlTxDB) Raw() any { return d.tx }

/* GetTableNames 经事务连接查 SQLite 表名 by:Leftyer dt:2024-08-06 */
func (d sqlTxDB) GetTableNames(ctx context.Context) ([]string, error) {
	return sqliteTableNames(ctx, d.tx)
}

/* GetTableColumns 经事务连接查 SQLite 列信息 by:Leftyer dt:2024-08-06 */
func (d sqlTxDB) GetTableColumns(ctx context.Context, tbl string) ([]ColumnInfo, error) {
	return sqliteTableColumns(ctx, d.tx, tbl)
}

/* Close 事务由 Transact 收口，此处空实现 by:Leftyer dt:2024-08-06 */
func (d sqlTxDB) Close() error { return nil }

/* Exec 在事务内执行写语句 by:Leftyer dt:2024-08-06 */
func (d sqlTxDB) Exec(ctx context.Context, query string, args ...any) (DBResult, error) {
	return d.tx.ExecContext(ctx, query, args...)
}

/* Query 在事务内查询多行 by:Leftyer dt:2024-08-06 */
func (d sqlTxDB) Query(ctx context.Context, query string, args ...any) (Rows, error) {
	return d.tx.QueryContext(ctx, query, args...)
}

/* QueryRow 在事务内查询单行 by:Leftyer dt:2024-08-06 */
func (d sqlTxDB) QueryRow(ctx context.Context, query string, args ...any) Row {
	return d.tx.QueryRowContext(ctx, query, args...)
}
