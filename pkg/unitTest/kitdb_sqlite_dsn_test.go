/** kitdb_sqlite_dsn_test.go 连接串必须启用 WAL 与 busy_timeout，坏路径直接拒绝 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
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
