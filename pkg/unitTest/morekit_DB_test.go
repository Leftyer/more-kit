/*
 * morekit_DB_test.go Test-define
 * by:Leftyer
 * dt:2025-11-01
 */
package unitTest

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
	"github.com/jackc/pgx/v5/pgxpool"
)

/* TestUnit-SqliteEnc by:Leftyer dt:2025-11-01 */
func TestUnitSqliteEnc(t *testing.T) {
	fmt.Println(`========== TestUnit-SqliteEnc Begin ==========`)
	cfg := morekit.DBConfig{
		DBType:   morekit.DBTypeSQLite,
		DBName:   "more",
		ConnStr:  t.TempDir(),
		Password: `72e2bb13-82cb-4136-add3-8afb35a9158e`,
	}
	db, err := morekit.DBCore(cfg)
	if err != nil {
		skipIfNoCGO(t, err)
		t.Fatalf("DBCore init fail: %v", err)
	}
	defer db.Close()
	if err := db.Raw().(*sql.DB).Ping(); err != nil {
		skipIfNoCGO(t, err)
		t.Fatalf("DBCore ping fail: %v", err)
	}
	fmt.Println(`DBCore SQLiteEnc ping ok`)
	fmt.Println(`========== TestUnit-SqliteEnc End ==========`)
}

/* skipIfNoCGO sqlite 依赖 CGO，本机未启用时跳过而非失败 by:Leftyer dt:2026-10-15 */
func skipIfNoCGO(t *testing.T, err error) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), "requires cgo") {
		t.Skipf("跳过：sqlite 需要 CGO_ENABLED=1 与 gcc 环境: %v", err)
	}
}

/* BenchmarkSqliteEnc by:Leftyer dt:2025-11-01 */
func BenchmarkSqliteEnc(b *testing.B) {
	fmt.Println(`========== BenchmarkSqliteEnc Begin ==========`)
	cfg := morekit.DBConfig{
		DBType:   morekit.DBTypeSQLite,
		DBName:   "bench_enc",
		ConnStr:  b.TempDir(),
		Password: `72e2bb13-82cb-4136-add3-8afb35a9158e`,
	}
	b.ResetTimer()
	for b.Loop() {
		db, _ := morekit.DBCore(cfg)
		_ = db.Raw().(*sql.DB).Ping()
		db.Close()
	}
	fmt.Println(`========== BenchmarkSqliteEnc End ==========`)
}

/* TestUnit-SqlitePlain by:Leftyer dt:2025-11-01 */
func TestUnitSqlitePlain(t *testing.T) {
	fmt.Println(`========== TestUnit-SqlitePlain Begin ==========`)
	cfg := morekit.DBConfig{
		DBType:  morekit.DBTypeSQLite,
		DBName:  "morePro",
		ConnStr: t.TempDir(),
	}
	db, err := morekit.DBCore(cfg)
	if err != nil {
		skipIfNoCGO(t, err)
		t.Fatalf("DBCore init fail: %v", err)
	}
	defer db.Close()
	if err := db.Raw().(*sql.DB).Ping(); err != nil {
		skipIfNoCGO(t, err)
		t.Fatalf("DBCore ping fail: %v", err)
	}
	fmt.Println(`DBCore SQLitePlain ping ok`)
	fmt.Println(`========== TestUnit-SqlitePlain End ==========`)
}

/* BenchmarkSqlitePlain by:Leftyer dt:2025-11-01 */
func BenchmarkSqlitePlain(b *testing.B) {
	fmt.Println(`========== BenchmarkSqlitePlain Begin ==========`)
	cfg := morekit.DBConfig{
		DBType:  morekit.DBTypeSQLite,
		DBName:  "bench_plain",
		ConnStr: b.TempDir(),
	}
	b.ResetTimer()
	for b.Loop() {
		db, _ := morekit.DBCore(cfg)
		_ = db.Raw().(*sql.DB).Ping()
		db.Close()
	}
	fmt.Println(`========== BenchmarkSqlitePlain End ==========`)
}

/* TestUnit-Pgsql 连接串从环境变量 MOREKIT_TEST_PG_CONN 读取，未配置时跳过 by:Leftyer dt:2025-11-01 */
func TestUnitPgsql(t *testing.T) {
	fmt.Println(`========== TestUnit-Pgsql Begin ==========`)
	connStr := os.Getenv("MOREKIT_TEST_PG_CONN")
	if connStr == "" {
		t.Skip("跳过：未设置 MOREKIT_TEST_PG_CONN 环境变量")
	}
	cfg := morekit.DBConfig{
		DBType:  morekit.DBTypePostgreSQL,
		ConnStr: connStr,
	}
	db, err := morekit.DBCore(cfg)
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
	connStr := os.Getenv("MOREKIT_TEST_PG_CONN")
	if connStr == "" {
		b.Skip("跳过：未设置 MOREKIT_TEST_PG_CONN 环境变量")
	}
	cfg := morekit.DBConfig{
		DBType:  morekit.DBTypePostgreSQL,
		ConnStr: connStr,
	}
	b.ResetTimer()
	for b.Loop() {
		db, _ := morekit.DBCore(cfg)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = db.Raw().(*pgxpool.Pool).Ping(ctx)
		cancel()
		db.Close()
	}
	fmt.Println(`========== BenchmarkPgsql End ==========`)
}

/* TestUnit-DBLogSql by:Leftyer dt:2026-09-21 */
func TestDBLogSql(t *testing.T) {
	fmt.Println(`========== TestDBLogSql Begin ==========`)
	sql := morekit.DBLogSql("SELECT * FROM t WHERE name=$1 AND age=$2 AND note=$3", "O'Reilly", 18, nil)
	fmt.Printf(`SQL:=>%s`+"\n", sql)
	if sql != "SELECT * FROM t WHERE name='O''Reilly' AND age=18 AND note=NULL" {
		t.Fatalf("DBLogSql 结果不匹配: %s", sql)
	}
	fmt.Println(`========== TestDBLogSql End ==========`)
}
