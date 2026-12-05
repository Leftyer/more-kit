/* morekit_Schema_test.go 内置 DDL、模块重置、版本同步与一次性快照验证 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"path/filepath"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* openSchemaDB 创建独立 SQLite 测试库 by:Leftyer dt:2024-08-06 */
func openSchemaDB(t *testing.T) morekit.DBer {
	t.Helper()
	db, err := morekit.DBCore(morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: `schema_test`, ConnStr: filepath.Join(tmp, `schema`)})
	if err != nil {
		t.Fatalf(`打开测试库失败: %v`, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

/* TestDBInitSchema 验证系统表幂等建表、版本 UPSERT 与单表重置 by:Leftyer dt:2024-08-06 */
func TestDBInitSchema(t *testing.T) {
	ctx := context.Background()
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

	seeds := map[string][]string{
		`sys_dict`: {`INSERT INTO sys_dict (id, ctime, utime, isdeleted, remark, dickey, dicval, dictype, sortorder) VALUES ('seed', '2024-08-06 00:00:00', '2024-08-06 00:00:00', 0, '', 'SeedKey', 'SeedVal', 1, 1);`},
	}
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

/* TestSnapshotInitOnceJSON 验证一次性初始化与 JSON 快照往返 by:Leftyer dt:2024-08-06 */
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
