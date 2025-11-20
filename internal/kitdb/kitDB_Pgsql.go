/*
 * kitDB_Pgsql.go PostgreSQL-define
 * by:Leftyer
 * dt:2025-11-01
 */
package kitDB

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

/* pgDB PostgreSQL connection holder by:Leftyer dt:2025-11-19 */
type pgDB struct{ pool *pgxpool.Pool }

/* PostgreSQL-openPostgreSQL-define by:Leftyer dt:2025-11-19 */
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
	if cfg.MaxIdleConn > 0 {
		pcfg.MinConns = int32(cfg.MaxIdleConn)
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

/* PostgreSQL-Raw-return underlying pool by:Leftyer dt:2025-11-19 */
func (d *pgDB) Raw() any { return d.pool }

/* PostgreSQL-Close-close connection pool by:Leftyer dt:2025-11-19 */
func (d *pgDB) Close() error { d.pool.Close(); return nil }

/* PostgreSQL-GetTableNames-fetch all public table names by:Leftyer dt:2025-11-19 */
func (d *pgDB) GetTableNames(ctx context.Context) ([]string, error) {
	rows, err := d.pool.Query(ctx,
		`SELECT table_name FROM information_schema.tables WHERE table_schema='public' AND table_type='BASE TABLE' ORDER BY table_name`)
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

/* PostgreSQL-GetTableColumns-fetch column metadata for given table by:Leftyer dt:2025-11-19 */
func (d *pgDB) GetTableColumns(ctx context.Context, tbl string) ([]ColumnInfo, error) {
	rows, err := d.pool.Query(ctx,
		`SELECT column_name,data_type,udt_name,is_nullable,column_default,ordinal_position FROM information_schema.columns WHERE table_schema='public' AND table_name=$1 ORDER BY ordinal_position`, tbl)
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

/* pgResult PostgreSQL exec result wrapper by:Leftyer dt:2025-11-19 */
type pgResult struct{ cmdTag pgconn.CommandTag }

/* PostgreSQL-RowsAffected-return affected rows by:Leftyer dt:2025-11-19 */
func (r pgResult) RowsAffected() (int64, error) { return r.cmdTag.RowsAffected(), nil }

/* PostgreSQL-LastInsertId-unsupported for PostgreSQL by:Leftyer dt:2025-11-19 */
func (r pgResult) LastInsertId() (int64, error) {
	return 0, fmt.Errorf("postgresql does not support LastInsertId")
}

/* pgRows PostgreSQL rows wrapper by:Leftyer dt:2025-11-19 */
type pgRows struct{ pgx.Rows }

/* PostgreSQL-Close-close rows by:Leftyer dt:2025-11-19 */
func (r pgRows) Close() error { r.Rows.Close(); return nil }

/* pgRow PostgreSQL single row wrapper by:Leftyer dt:2025-11-19 */
type pgRow struct{ row pgx.Row }

/* PostgreSQL-RowScan-scan single row by:Leftyer dt:2025-11-19 */
func (r pgRow) Scan(dest ...any) error { return r.row.Scan(dest...) }

/* PostgreSQL-Exec-execute SQL by:Leftyer dt:2025-11-19 */
func (d *pgDB) Exec(ctx context.Context, query string, args ...any) (DBResult, error) {
	tag, err := d.pool.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgResult{cmdTag: tag}, nil
}

/* PostgreSQL-Query-query rows by:Leftyer dt:2025-11-19 */
func (d *pgDB) Query(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := d.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgRows{Rows: rows}, nil
}

/* PostgreSQL-QueryRow-query single row by:Leftyer dt:2025-11-19 */
func (d *pgDB) QueryRow(ctx context.Context, query string, args ...any) Row {
	return pgRow{row: d.pool.QueryRow(ctx, query, args...)}
}
