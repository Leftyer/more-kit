/* pgsql.go PostgreSQL 驱动适配层 by:Leftyer dt:2024-08-06 */

package kitdb

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

/* pgDB PostgreSQL 连接持有者 by:Leftyer dt:2024-08-06 */
type pgDB struct{ pool *pgxpool.Pool }

/* openPostgreSQL 建立 PostgreSQL 连接池 by:Leftyer dt:2024-08-06 */
func openPostgreSQL(cfg DBConfig) (DBer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pcfg, err := pgxpool.ParseConfig(cfg.ConnStr)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if cfg.MaxOpenConn > 0 {
		pcfg.MaxConns = int32(cfg.MaxOpenConn)
	}
	pcfg.MaxConnLifetime = 1 * time.Hour
	pcfg.HealthCheckPeriod = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, pcfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}
	return &pgDB{pool}, nil
}

/* pgDB.Raw 返回底层连接池 by:Leftyer dt:2024-08-06 */
func (d *pgDB) Raw() any { return d.pool }

/* pgDB.Close 关闭连接池 by:Leftyer dt:2024-08-06 */
func (d *pgDB) Close() error { d.pool.Close(); return nil }

/* pgQueryer 只读查询能力；*pgxpool.Pool 与 pgx.Tx 都满足，元数据查询在事务内外共用一套实现 */
type pgQueryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

/* pgTableNames 取 public 下全部表名 by:Leftyer dt:2024-08-06 */
func pgTableNames(ctx context.Context, q pgQueryer) ([]string, error) {
	rows, err := q.Query(ctx, `SELECT table_name FROM information_schema.tables
		WHERE table_schema='public' AND table_type='BASE TABLE' ORDER BY table_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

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

/* pgTableColumns 取指定表的列元信息 by:Leftyer dt:2024-08-06 */
func pgTableColumns(ctx context.Context, q pgQueryer, tbl string) ([]ColumnInfo, error) {
	rows, err := q.Query(ctx, `SELECT column_name,data_type,udt_name,is_nullable,column_default,ordinal_position
		FROM information_schema.columns
		WHERE table_schema='public' AND table_name=$1 ORDER BY ordinal_position`, tbl)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ColumnInfo
	for rows.Next() {
		var (
			ci ColumnInfo
			yn string
		)
		if err := rows.Scan(&ci.Name, &ci.DataType, &ci.UDTName, &yn, &ci.DefaultValue, &ci.Position); err != nil {
			return nil, err
		}
		ci.IsNullable = yn == "YES"
		list = append(list, ci)
	}
	return list, rows.Err()
}

/* pgDB.GetTableNames 取 public 下全部表名 by:Leftyer dt:2024-08-06 */
func (d *pgDB) GetTableNames(ctx context.Context) ([]string, error) {
	return pgTableNames(ctx, d.pool)
}

/* pgDB.GetTableColumns 取指定表的列元信息 by:Leftyer dt:2024-08-06 */
func (d *pgDB) GetTableColumns(ctx context.Context, tbl string) ([]ColumnInfo, error) {
	return pgTableColumns(ctx, d.pool, tbl)
}

/* pgResult 写操作结果包装 by:Leftyer dt:2024-08-06 */
type pgResult struct{ cmdTag pgconn.CommandTag }

/* pgResult.RowsAffected 返回影响行数 by:Leftyer dt:2024-08-06 */
func (r pgResult) RowsAffected() (int64, error) { return r.cmdTag.RowsAffected(), nil }

/* pgRows 多行结果集包装 by:Leftyer dt:2024-08-06 */
type pgRows struct{ pgx.Rows }

/* pgRows.Close 关闭结果集 by:Leftyer dt:2024-08-06 */
func (r pgRows) Close() error { r.Rows.Close(); return nil }

/* pgRow 单行结果包装 by:Leftyer dt:2024-08-06 */
type pgRow struct{ row pgx.Row }

/* pgRow.RowScan 扫描单行 by:Leftyer dt:2024-08-06 */
func (r pgRow) Scan(dest ...any) error { return r.row.Scan(dest...) }

/* pgDB.Exec 执行写语句 by:Leftyer dt:2024-08-06 */
func (d *pgDB) Exec(ctx context.Context, query string, args ...any) (DBResult, error) {
	tag, err := d.pool.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgResult{cmdTag: tag}, nil
}

/* pgDB.Query 执行查询 by:Leftyer dt:2024-08-06 */
func (d *pgDB) Query(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := d.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgRows{Rows: rows}, nil
}

/* pgDB.QueryRow 查询单行 by:Leftyer dt:2024-08-06 */
func (d *pgDB) QueryRow(ctx context.Context, query string, args ...any) Row {
	return pgRow{row: d.pool.QueryRow(ctx, query, args...)}
}
