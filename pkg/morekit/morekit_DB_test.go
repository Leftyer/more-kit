/*
 * morekit_DB_test.go Test-define
 * by:Leftyer
 * dt:2025-11-01
 */
package morekit

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

/* TestUnit-SqliteEnc by:Leftyer dt:2025-11-01 */
func TestUnitSqliteEnc(t *testing.T) {
	fmt.Println(`========== TestUnit-SqliteEnc Begin ==========`)
	cfg := kitdb.DBConfig{
		DBType:   kitdb.DBTypeSQLite,
		DBName:   "more",
		ConnStr:  `C:\Users\35863\AppData\Roaming\moreCache\data`,
		Password: `72e2bb13-82cb-4136-add3-8afb35a9158e`,
	}
	db, err := DBCore(cfg)
	if err != nil {
		t.Fatalf("DBCore init fail: %v", err)
	}
	defer db.Close()
	if err := db.Raw().(*sql.DB).Ping(); err != nil {
		t.Fatalf("DBCore ping fail: %v", err)
	}
	fmt.Println(`DBCore SQLiteEnc ping ok`)
	fmt.Println(`========== TestUnit-SqliteEnc End ==========`)
}

/* BenchmarkSqliteEnc by:Leftyer dt:2025-11-01 */
func BenchmarkSqliteEnc(b *testing.B) {
	fmt.Println(`========== BenchmarkSqliteEnc Begin ==========`)
	cfg := kitdb.DBConfig{
		DBType:   kitdb.DBTypeSQLite,
		DBName:   "bench_enc",
		ConnStr:  b.TempDir(),
		Password: `72e2bb13-82cb-4136-add3-8afb35a9158e`,
	}
	b.ResetTimer()
	for b.Loop() {
		db, _ := DBCore(cfg)
		_ = db.Raw().(*sql.DB).Ping()
		db.Close()
	}
	fmt.Println(`========== BenchmarkSqliteEnc End ==========`)
}

/* TestUnit-SqlitePlain by:Leftyer dt:2025-11-01 */
func TestUnitSqlitePlain(t *testing.T) {
	fmt.Println(`========== TestUnit-SqlitePlain Begin ==========`)
	cfg := kitdb.DBConfig{
		DBType:  kitdb.DBTypeSQLite,
		DBName:  "morePro",
		ConnStr: `F:\SourceCode\MorePro\more-api\data`,
	}
	db, err := DBCore(cfg)
	if err != nil {
		t.Fatalf("DBCore init fail: %v", err)
	}
	defer db.Close()
	if err := db.Raw().(*sql.DB).Ping(); err != nil {
		t.Fatalf("DBCore ping fail: %v", err)
	}
	fmt.Println(`DBCore SQLitePlain ping ok`)
	fmt.Println(`========== TestUnit-SqlitePlain End ==========`)
}

/* BenchmarkSqlitePlain by:Leftyer dt:2025-11-01 */
func BenchmarkSqlitePlain(b *testing.B) {
	fmt.Println(`========== BenchmarkSqlitePlain Begin ==========`)
	cfg := kitdb.DBConfig{
		DBType:  kitdb.DBTypeSQLite,
		DBName:  "bench_plain",
		ConnStr: b.TempDir(),
	}
	b.ResetTimer()
	for b.Loop() {
		db, _ := DBCore(cfg)
		_ = db.Raw().(*sql.DB).Ping()
		db.Close()
	}
	fmt.Println(`========== BenchmarkSqlitePlain End ==========`)
}

/* TestUnit-Pgsql by:Leftyer dt:2025-11-01 */
func TestUnitPgsql(t *testing.T) {
	fmt.Println(`========== TestUnit-Pgsql Begin ==========`)
	cfg := kitdb.DBConfig{
		DBType:  kitdb.DBTypePostgreSQL,
		ConnStr: `host=192.168.181.132 user=postgres password=Leftyer@24.! dbname=more_pro port=5433 sslmode=disable`,
	}
	db, err := DBCore(cfg)
	if err != nil {
		t.Fatalf("DBCore init fail: %v", err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := db.Raw().(*pgxpool.Pool).Ping(ctx); err != nil {
		t.Fatalf("DBCore ping fail: %v", err)
	}
	fmt.Println(`DBCore Pgsql ping ok`)
	fmt.Println(`========== TestUnit-Pgsql End ==========`)
}

/* BenchmarkPgsql by:Leftyer dt:2025-11-01 */
func BenchmarkPgsql(b *testing.B) {
	fmt.Println(`========== BenchmarkPgsql Begin ==========`)
	cfg := kitdb.DBConfig{
		DBType:  kitdb.DBTypePostgreSQL,
		ConnStr: `host=192.168.181.132 user=postgres password=Leftyer@24.! dbname=more_pro port=5433 sslmode=disable`,
	}
	b.ResetTimer()
	for b.Loop() {
		db, _ := DBCore(cfg)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = db.Raw().(*pgxpool.Pool).Ping(ctx)
		cancel()
		db.Close()
	}
	fmt.Println(`========== BenchmarkPgsql End ==========`)
}
