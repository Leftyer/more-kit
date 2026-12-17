/** morekit_DB_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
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

/** TestRepositoryRejectsNilDB 未注入库句柄时仓储方法必须返回 ErrDBUnavailable 而不是空接口 panic by:Leftyer dt:2024-08-06 */
func TestRepositoryRejectsNilDB(t *testing.T) {
	repo := kitrepository.SysUserRepo(nil)
	if _, err := repo.GetSingle(kitrepository.SystemContext(context.Background()), kitrepository.SysUserDto{}); !errors.Is(err, kitrepository.ErrDBUnavailable) {
		t.Fatalf(`GetSingle 应返回 ErrDBUnavailable，实际 %v`, err)
	}
	if _, err := repo.GetPage(kitrepository.SystemContext(context.Background()), kitrepository.SysUserDto{}); !errors.Is(err, kitrepository.ErrDBUnavailable) {
		t.Fatalf(`GetPage 应返回 ErrDBUnavailable，实际 %v`, err)
	}
	if err := repo.Add(kitrepository.SystemContext(context.Background()), &kitrepository.SysUser{AccountNo: `nil-db`}); !errors.Is(err, kitrepository.ErrDBUnavailable) {
		t.Fatalf(`Add 应返回 ErrDBUnavailable，实际 %v`, err)
	}
	if err := repo.BatchRemove(kitrepository.SystemContext(context.Background()), []string{`11111111-1111-1111-1111-111111111111`}); !errors.Is(err, kitrepository.ErrDBUnavailable) {
		t.Fatalf(`BatchRemove 应返回 ErrDBUnavailable，实际 %v`, err)
	}
}

/** TestLogWithoutDBAndLogger 库未注入且日志函数被重置为 nil 时，Log 不能 panic by:Leftyer dt:2024-08-06 */
func TestLogWithoutDBAndLogger(t *testing.T) {
	oldLogger, oldDB := morekit.Logger, kitrepository.DBManager
	defer func() { morekit.SetManagerLogger(oldLogger); kitrepository.SetDBManager(oldDB) }()
	kitrepository.SetDBManager(nil)
	morekit.SetManagerLogger(nil)
	if morekit.Logger == nil {
		t.Fatal(`SetManagerLogger(nil) 应保留默认日志函数`)
	}
	morekit.Log(kitrepository.SystemContext(context.Background()), `库未初始化时的审计日志`, 2, 1)
}

/** TestLogTruncatesExplicitTitle 宿主自传标题超过 32 字时也要截断，避免 PG varchar(32) 写库失败 by:Leftyer dt:2024-08-06 */
func TestLogTruncatesExplicitTitle(t *testing.T) {
	withServiceDB(t)
	long := strings.Repeat(`长`, 50)
	morekit.Log(kitrepository.SystemContext(context.Background()), `正文`, 2, 1, long)
	var title string
	if err := kitrepository.DBManager.QueryRow(kitrepository.SystemContext(context.Background()), `SELECT logtitle FROM sys_log ORDER BY ctime DESC LIMIT 1`).Scan(&title); err != nil {
		t.Fatalf(`查 sys_log 失败: %v`, err)
	}
	if got := len([]rune(title)); got != 32 {
		t.Fatalf(`标题应截断到 32 字，实际 %d 字：%s`, got, title)
	}
}

/** openSchemaDB 创建独立 SQLite 测试库 by:Leftyer dt:2024-08-06 */
func openSchemaDB(t *testing.T) morekit.DBer {
	t.Helper()
	db, err := morekit.DBCore(morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: `schema_test`, ConnStr: filepath.Join(tmp, `schema`)})
	if err != nil {
		t.Fatalf(`打开测试库失败: %v`, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

/** TestDBInitSchema 验证系统表幂等建表、版本 UPSERT 与单表重置 by:Leftyer dt:2024-08-06 */
func TestDBInitSchema(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := openSchemaDB(t)

	if err := morekit.DBInitSysSchema(ctx, db); err != nil {
		t.Fatalf(`首次建表失败: %v`, err)
	}
	if err := morekit.DBInitSysSchema(ctx, db); err != nil {
		t.Fatalf(`重复建表失败: %v`, err)
	}

	if err := morekit.DBUpVersion(ctx, db, `v1.0.0`); err != nil {
		t.Fatalf(`写入版本失败: %v`, err)
	}
	if err := morekit.DBUpVersion(ctx, db, `v1.2.3`); err != nil {
		t.Fatalf(`更新版本失败: %v`, err)
	}
	var version string
	if err := db.QueryRow(ctx, `SELECT dicval FROM sys_dict WHERE dickey = 'CurrtVersion'`).Scan(&version); err != nil {
		t.Fatalf(`读取版本失败: %v`, err)
	}
	if version != `v1.2.3` {
		t.Fatalf(`版本应为 v1.2.3，实际 %s`, version)
	}

	seeds := map[string][]string{`sys_dict`: {`INSERT INTO sys_dict (id, ctime, utime, isdeleted, remark, dickey, dicval, dictype, sortorder) VALUES ('seed', '2024-08-06 00:00:00', '2024-08-06 00:00:00', 0, '', 'SeedKey', 'SeedVal', 1, 1);`}}
	done, err := morekit.DBResetTables(ctx, db, []string{`sys_dict`}, seeds)
	if err != nil {
		t.Fatalf(`重置表失败: %v`, err)
	}
	if len(done) != 1 || done[0] != `sys_dict` {
		t.Fatalf(`重置结果异常: %v`, done)
	}
	var total int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM sys_dict`).Scan(&total); err != nil {
		t.Fatalf(`统计失败: %v`, err)
	}
	if total != 1 {
		t.Fatalf(`重置后应只剩 1 条种子，实际 %d`, total)
	}
}

/** openVersionDB 每个用例独占临时库，避免结构版本串库 by:Leftyer dt:2024-08-06 */
func openVersionDB(t *testing.T) morekit.DBer {
	t.Helper()
	db, err := morekit.DBCore(morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: `schemav`, ConnStr: t.TempDir()})
	if err != nil {
		t.Fatalf(`打开测试库失败: %v`, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

/** TestDBEnsureSchemaVersionStampsEmptyDB 空库首次启动写入当前结构版本，重复调用保持幂等 by:Leftyer dt:2024-08-06 */
func TestDBEnsureSchemaVersionStampsEmptyDB(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := openVersionDB(t)
	for range 2 {
		if err := morekit.DBInitSysSchema(ctx, db); err != nil {
			t.Fatalf(`建表失败: %v`, err)
		}
	}
	var rows, version int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM sys_schema_version`).Scan(&rows); err != nil {
		t.Fatalf(`统计版本行失败: %v`, err)
	}
	if err := db.QueryRow(ctx, `SELECT version FROM sys_schema_version`).Scan(&version); err != nil {
		t.Fatalf(`读取版本失败: %v`, err)
	}
	if rows != 1 || version != morekit.SchemaVersion {
		t.Fatalf(`版本记录异常: rows=%d version=%d`, rows, version)
	}
}

/** TestDBEnsureSchemaVersionRejectsMismatch 库内版本与程序不一致必须拒绝启动，不做自动迁移 by:Leftyer dt:2024-08-06 */
func TestDBEnsureSchemaVersionRejectsMismatch(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := openVersionDB(t)
	if err := morekit.DBInitSysSchema(ctx, db); err != nil {
		t.Fatalf(`建表失败: %v`, err)
	}
	if _, err := db.Exec(ctx, `UPDATE sys_schema_version SET version = $1`, morekit.SchemaVersion+1); err != nil {
		t.Fatalf(`篡改版本失败: %v`, err)
	}
	if err := morekit.DBInitSysSchema(ctx, db); err == nil || !strings.Contains(err.Error(), `结构版本不匹配`) {
		t.Fatalf(`版本不一致应报错: %v`, err)
	}
}

/** TestSnapshotInitOnceJSON 验证一次性初始化与 JSON 快照往返 by:Leftyer dt:2024-08-06 */
func TestSnapshotInitOnceJSON(t *testing.T) {
	db := openSchemaDB(t)
	store, err := morekit.NewSQLiteSnapshotStore(db, `app_state`)
	if err != nil {
		t.Fatalf(`创建快照存储失败: %v`, err)
	}

	count := 0
	ran, err := morekit.SnapshotInitOnce(store, `bootstrap`, func() error { count++; return nil })
	if err != nil || !ran || count != 1 {
		t.Fatalf(`首次初始化异常: ran=%v count=%d err=%v`, ran, count, err)
	}
	ran, err = morekit.SnapshotInitOnce(store, `bootstrap`, func() error { count++; return nil })
	if err != nil || ran || count != 1 {
		t.Fatalf(`重复初始化异常: ran=%v count=%d err=%v`, ran, count, err)
	}

	type payload struct {
		Version string `json:"version"`
	}
	if err := morekit.SnapshotSaveJSON(store, `payload`, payload{Version: `v1`}); err != nil {
		t.Fatalf(`保存 JSON 快照失败: %v`, err)
	}
	got, err := morekit.SnapshotLoadJSON[payload](store, `payload`)
	if err != nil || got.Version != `v1` {
		t.Fatalf(`读取 JSON 快照异常: %+v err=%v`, got, err)
	}
}
