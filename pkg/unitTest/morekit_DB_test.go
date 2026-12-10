/** morekit_DB_test.go 数据库连接、日志 SQL 与初始化语句用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
	"github.com/jackc/pgx/v5/pgxpool"
)

/** TestUnit-SqliteEnc by:Leftyer dt:2024-08-06 */
func TestUnitSqliteEnc(t *testing.T) {
	fmt.Println(`========== TestUnit-SqliteEnc Begin ==========`)
	cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: `more`, ConnStr: t.TempDir(), Password: os.Getenv(`MOREKIT_TEST_SQLITE_PWD`)}
	db, err := morekit.DBCore(cfg)
	if err != nil {
		skipIfNoCGO(t, err)
		t.Fatalf(`DBCore init fail: %v`, err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Raw().(*sql.DB).Ping(); err != nil {
		skipIfNoCGO(t, err)
		t.Fatalf(`DBCore ping fail: %v`, err)
	}
	fmt.Println(`DBCore SQLiteEnc ping ok`)
	fmt.Println(`========== TestUnit-SqliteEnc End ==========`)
}

/** skipIfNoCGO sqlite 依赖 CGO，本机未启用时跳过而非失败 by:Leftyer dt:2024-08-06 */
func skipIfNoCGO(t *testing.T, err error) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), `requires cgo`) {
		t.Skipf(`跳过：sqlite 需要 CGO_ENABLED=1 与 gcc 环境: %v`, err)
	}
}

/** BenchmarkSqliteEnc by:Leftyer dt:2024-08-06 */
func BenchmarkSqliteEnc(b *testing.B) {
	fmt.Println(`========== BenchmarkSqliteEnc Begin ==========`)
	cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: `bench_enc`, ConnStr: b.TempDir(), Password: os.Getenv(`MOREKIT_TEST_SQLITE_PWD`)}
	b.ResetTimer()
	for b.Loop() {
		db, _ := morekit.DBCore(cfg)
		_ = db.Raw().(*sql.DB).Ping()
		_ = db.Close()
	}
	fmt.Println(`========== BenchmarkSqliteEnc End ==========`)
}

/** TestUnit-SqlitePlain by:Leftyer dt:2024-08-06 */
func TestUnitSqlitePlain(t *testing.T) {
	fmt.Println(`========== TestUnit-SqlitePlain Begin ==========`)
	cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: `morePro`, ConnStr: t.TempDir()}
	db, err := morekit.DBCore(cfg)
	if err != nil {
		skipIfNoCGO(t, err)
		t.Fatalf(`DBCore init fail: %v`, err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Raw().(*sql.DB).Ping(); err != nil {
		skipIfNoCGO(t, err)
		t.Fatalf(`DBCore ping fail: %v`, err)
	}
	fmt.Println(`DBCore SQLitePlain ping ok`)
	fmt.Println(`========== TestUnit-SqlitePlain End ==========`)
}

/** BenchmarkSqlitePlain by:Leftyer dt:2024-08-06 */
func BenchmarkSqlitePlain(b *testing.B) {
	fmt.Println(`========== BenchmarkSqlitePlain Begin ==========`)
	cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: `bench_plain`, ConnStr: b.TempDir()}
	b.ResetTimer()
	for b.Loop() {
		db, _ := morekit.DBCore(cfg)
		_ = db.Raw().(*sql.DB).Ping()
		_ = db.Close()
	}
	fmt.Println(`========== BenchmarkSqlitePlain End ==========`)
}

/** TestUnit-Pgsql 连接串从环境变量 MOREKIT_TEST_PG_CONN 读取，未配置时跳过 by:Leftyer dt:2024-08-06 */
func TestUnitPgsql(t *testing.T) {
	fmt.Println(`========== TestUnit-Pgsql Begin ==========`)
	connStr := os.Getenv(`MOREKIT_TEST_PG_CONN`)
	if connStr == `` {
		t.Skip(`跳过：未设置 MOREKIT_TEST_PG_CONN 环境变量`)
	}
	cfg := morekit.DBConfig{DBType: morekit.DBTypePostgreSQL, ConnStr: connStr}
	db, err := morekit.DBCore(cfg)
	if err != nil {
		t.Fatalf(`DBCore init fail: %v`, err)
	}
	defer func() { _ = db.Close() }()
	ctx, cancel := context.WithTimeout(kitrepository.SystemContext(context.Background()), 2*time.Second)
	defer cancel()
	if err := db.Raw().(*pgxpool.Pool).Ping(ctx); err != nil {
		t.Fatalf(`DBCore ping fail: %v`, err)
	}
	fmt.Println(`DBCore Pgsql ping ok`)
	fmt.Println(`========== TestUnit-Pgsql End ==========`)
}

/** BenchmarkPgsql by:Leftyer dt:2024-08-06 */
func BenchmarkPgsql(b *testing.B) {
	fmt.Println(`========== BenchmarkPgsql Begin ==========`)
	connStr := os.Getenv(`MOREKIT_TEST_PG_CONN`)
	if connStr == `` {
		b.Skip(`跳过：未设置 MOREKIT_TEST_PG_CONN 环境变量`)
	}
	cfg := morekit.DBConfig{DBType: morekit.DBTypePostgreSQL, ConnStr: connStr}
	b.ResetTimer()
	for b.Loop() {
		db, _ := morekit.DBCore(cfg)
		ctx, cancel := context.WithTimeout(kitrepository.SystemContext(context.Background()), 2*time.Second)
		_ = db.Raw().(*pgxpool.Pool).Ping(ctx)
		cancel()
		_ = db.Close()
	}
	fmt.Println(`========== BenchmarkPgsql End ==========`)
}

/** TestUnit-DBLogSql by:Leftyer dt:2024-08-06 */
func TestDBLogSql(t *testing.T) {
	fmt.Println(`========== TestDBLogSql Begin ==========`)
	sql := morekit.DBLogSql(`SELECT * FROM t WHERE name=$1 AND age=$2 AND note=$3`, `O'Reilly`, 18, nil)
	fmt.Println(`SQL:=>`, sql)
	if sql != `SELECT * FROM t WHERE name='O''Reilly' AND age=18 AND note=NULL` {
		t.Fatalf(`DBLogSql 结果不匹配: %s`, sql)
	}
	fmt.Println(`========== TestDBLogSql End ==========`)
}

/** newExecTestDB 创建独立 SQLite 数据库验证初始化语句执行 by:Leftyer dt:2024-08-06 */
func newExecTestDB(t *testing.T) morekit.DBer {
	t.Helper()
	db, err := morekit.DBCore(morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: `exec`, ConnStr: t.TempDir()})
	if err != nil {
		skipIfNoCGO(t, err)
		t.Fatalf(`创建执行测试数据库失败：%v`, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

/** TestDBExecSQL 验证单条成功、失败返回值与原格式日志捕获 by:Leftyer dt:2024-08-06 */
func TestDBExecSQL(t *testing.T) {
	db := newExecTestDB(t)
	if err := morekit.DBExecSQL(kitrepository.SystemContext(context.Background()), db, `InitDBDataConfig`, `CREATE TABLE exec_item (id TEXT PRIMARY KEY);`); err != nil {
		t.Fatalf(`单条初始化语句执行失败：%v`, err)
	}
	var logs []string
	morekit.DBSetLogger(func(format string, args ...any) { logs = append(logs, fmt.Sprintf(format, args...)) })
	t.Cleanup(func() { morekit.DBSetLogger(nil) })
	if err := morekit.DBExecSQL(kitrepository.SystemContext(context.Background()), db, `InitDBDataConfig`, `INSERT INTO missing_table VALUES (1);`); err == nil {
		t.Fatal(`失败 SQL 应返回 error`)
	}
	if len(logs) != 1 || !strings.HasPrefix(logs[0], `[InitDBDataConfig][ERROR] : `) {
		t.Fatalf(`执行失败日志格式错误：%v`, logs)
	}
}

/** TestDBExecAll 验证顺序执行及中途失败后不执行后续语句 by:Leftyer dt:2024-08-06 */
func TestDBExecAll(t *testing.T) {
	db := newExecTestDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	err := morekit.DBExecAll(ctx, db, `InitDBData`, `CREATE TABLE exec_item (id TEXT PRIMARY KEY);`, `INSERT INTO exec_item (id) VALUES ('first');`, `INSERT INTO exec_item (id) VALUES ('second');`)
	if err != nil {
		t.Fatalf(`顺序执行初始化语句失败：%v`, err)
	}
	var count int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM exec_item;`).Scan(&count); err != nil || count != 2 {
		t.Fatalf(`顺序执行结果错误：count=%d err=%v`, count, err)
	}
	morekit.DBSetLogger(nil)
	err = morekit.DBExecAll(ctx, db, `InitDBData`, `DELETE FROM exec_item;`, `INSERT INTO missing_table VALUES (1);`, `INSERT INTO exec_item (id) VALUES ('third');`)
	if err == nil {
		t.Fatal(`中途失败应返回 error`)
	}
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM exec_item;`).Scan(&count); err != nil || count != 0 {
		t.Fatalf(`失败后仍执行了后续语句：count=%d err=%v`, count, err)
	}
}
