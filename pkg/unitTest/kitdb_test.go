/** kitdb_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** openTempDB 建一个临时 SQLite 库，无 CGO 时跳过；maxOpen 为 0 用默认连接池 by:Leftyer dt:2024-08-06 */
func openTempDB(t *testing.T, name string, maxOpen int) kitdb.DBer {
	t.Helper()
	db, err := kitdb.DBCore(kitdb.DBConfig{DBType: kitdb.DBTypeSQLite, ConnStr: t.TempDir(), DBName: name, MaxOpenConn: maxOpen})
	if err != nil {
		skipIfNoCGO(t, err)
		t.Fatalf(`打开 SQLite 失败: %v`, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

/** TestKitDBSQLitePragmas WAL 与 busy_timeout 必须生效，否则并发写会立刻 database is locked by:Leftyer dt:2024-08-06 */
func TestKitDBSQLitePragmas(t *testing.T) {
	db := openTempDB(t, `dsnpragma`, 0)
	ctx := kitrepository.SystemContext(context.Background())
	var mode string
	if err := db.QueryRow(ctx, `PRAGMA journal_mode`).Scan(&mode); err != nil || !strings.EqualFold(mode, `wal`) {
		t.Fatalf(`journal_mode 应为 wal，实际 %q %v`, mode, err)
	}
	var timeout int
	if err := db.QueryRow(ctx, `PRAGMA busy_timeout`).Scan(&timeout); err != nil || timeout != 5000 {
		t.Fatalf(`busy_timeout 应为 5000，实际 %d %v`, timeout, err)
	}
}

/** TestKitDBRejectsBadPath 目录含 ? 或 # 会截断 DSN，必须报错而不是连到别的库 by:Leftyer dt:2024-08-06 */
func TestKitDBRejectsBadPath(t *testing.T) {
	for _, dir := range []string{`C:\data?x`, `/tmp/a#b`} {
		if _, err := kitdb.DBCore(kitdb.DBConfig{DBType: kitdb.DBTypeSQLite, DBName: `more`, ConnStr: dir}); err == nil {
			t.Fatalf(`路径 %q 应当被拒绝`, dir)
		}
	}
}

/** TestKitDBTransactMetaSingleConn 单连接池下事务内查表结构必须走事务连接，不能被自己阻塞 by:Leftyer dt:2024-08-06 */
func TestKitDBTransactMetaSingleConn(t *testing.T) {
	db := openTempDB(t, `txmeta`, 1)
	ctx, cancel := context.WithTimeout(kitrepository.SystemContext(context.Background()), 10*time.Second)
	t.Cleanup(cancel)
	if err := kitdb.ExecAll(ctx, db, `test`, `CREATE TABLE t1 (id TEXT PRIMARY KEY, name TEXT);`); err != nil {
		t.Fatalf(`建表失败: %v`, err)
	}
	done := make(chan error, 1)
	go func() {
		done <- kitdb.Transact(ctx, db, func(tx kitdb.DBer) error {
			names, err := tx.GetTableNames(ctx)
			if err != nil || !slices.Contains(names, `t1`) {
				return fmt.Errorf(`事务内未查到表 t1: %v %v`, names, err)
			}
			if columns, err := tx.GetTableColumns(ctx, `t1`); err != nil || len(columns) != 2 || columns[0].Name != `id` {
				return fmt.Errorf(`事务内列元信息不符: %+v %v`, columns, err)
			}
			_, err = tx.Exec(ctx, `INSERT INTO t1 (id, name) VALUES ($1, $2)`, `k1`, `a`)
			return err
		})
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf(`事务执行失败: %v`, err)
		}
	case <-ctx.Done():
		t.Fatal(`事务内查元数据被单连接池阻塞，应走 tx 连接`)
	}
	var count int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM t1`).Scan(&count); err != nil || count != 1 {
		t.Fatalf(`事务未提交: count=%d err=%v`, count, err)
	}
}

/** TestKitDBTransactRollback 回调返回错误必须整体回滚，连接保持可用 by:Leftyer dt:2024-08-06 */
func TestKitDBTransactRollback(t *testing.T) {
	db := openTempDB(t, `txrollback`, 0)
	ctx := kitrepository.SystemContext(context.Background())
	if err := kitdb.ExecAll(ctx, db, `test`, `CREATE TABLE t2 (id TEXT PRIMARY KEY);`); err != nil {
		t.Fatalf(`建表失败: %v`, err)
	}
	wantErr := context.Canceled
	if err := kitdb.Transact(ctx, db, func(tx kitdb.DBer) error {
		if _, err := tx.Exec(ctx, `INSERT INTO t2 (id) VALUES ($1)`, `x`); err != nil {
			return err
		}
		return wantErr
	}); err != wantErr {
		t.Fatalf(`回滚场景应原样返回回调错误，实际 %v`, err)
	}
	var count int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM t2`).Scan(&count); err != nil || count != 0 {
		t.Fatalf(`事务未回滚: count=%d err=%v`, count, err)
	}
	if err := db.QueryRow(ctx, `SELECT 1`).Scan(new(int)); err != nil {
		t.Fatalf(`回滚后连接不可用: %v`, err)
	}
}

/** TestDBColumnTypeByValue 整数不得落成 REAL，浮点保留 REAL by:Leftyer dt:2024-08-06 */
func TestDBColumnTypeByValue(t *testing.T) {
	cases := []struct {
		value any
		want  string
	}{
		{1, `INTEGER`},
		{int64(1 << 60), `INTEGER`},
		{uint8(3), `INTEGER`},
		{1.5, `REAL`},
		{float32(2), `REAL`},
		{true, `INTEGER`},
		{`x`, `TEXT`},
		{nil, `TEXT`},
	}
	for _, c := range cases {
		if got := morekit.DBColumnType(c.value); got != c.want {
			t.Fatalf(`DBColumnType(%v)=%s want %s`, c.value, got, c.want)
		}
	}
}

/** TestSQLiteRejectsBadDBName 空库名与带路径分隔符的库名必须在建库前被拒 by:Leftyer dt:2024-08-06 */
func TestSQLiteRejectsBadDBName(t *testing.T) {
	bad := []string{``, `../escape`, `a\b`, `a/b`, `x.db`}
	for _, name := range bad {
		db, err := morekit.DBCore(morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: name, ConnStr: t.TempDir()})
		if err == nil {
			_ = db.Close()
			t.Fatalf(`库名 %q 应被拒绝`, name)
		}
	}
	ok, err := morekit.DBCore(morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: `kit_type-01`, ConnStr: t.TempDir()})
	if err != nil {
		t.Fatalf(`合法库名不应失败: %v`, err)
	}
	_ = ok.Close()
}
