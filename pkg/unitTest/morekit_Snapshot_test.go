/** morekit_Snapshot_test.go 内存 SQLite 快照读写与默认表验证 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"slices"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** memorySnapshotDB 以共享内存 SQLite 验证公共快照接口 by:Leftyer dt:2024-08-06 */
type memorySnapshotDB struct {
	db *sql.DB
}

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) Raw() any { return m.db }

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) GetTableNames(ctx context.Context) ([]string, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table';`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) GetTableColumns(ctx context.Context, table string) ([]kitdb.ColumnInfo, error) {
	return nil, fmt.Errorf(`快照测试不需要读取表字段`)
}

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) Exec(ctx context.Context, query string, args ...any) (kitdb.DBResult, error) {
	return m.db.ExecContext(ctx, query, args...)
}

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) Query(ctx context.Context, query string, args ...any) (kitdb.Rows, error) {
	return m.db.QueryContext(ctx, query, args...)
}

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) QueryRow(ctx context.Context, query string, args ...any) kitdb.Row {
	return m.db.QueryRowContext(ctx, query, args...)
}

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) Close() error { return m.db.Close() }

/** TestSnapshotSQLiteStore 覆盖默认表、缺失键、UPSERT 往返和空快照语义 by:Leftyer dt:2024-08-06 */
func TestSnapshotSQLiteStore(t *testing.T) {
	rawDB, err := sql.Open(`sqlite3`, `file:snapshot_test?mode=memory&cache=shared`)
	if err != nil {
		t.Fatalf(`打开内存 SQLite 失败：%v`, err)
	}
	rawDB.SetMaxOpenConns(1)
	if err := rawDB.Ping(); err != nil {
		_ = rawDB.Close()
		skipIfNoCGO(t, err)
		t.Fatalf(`连接内存 SQLite 失败：%v`, err)
	}
	db := &memorySnapshotDB{db: rawDB}
	t.Cleanup(func() { _ = db.Close() })

	store, err := morekit.NewSQLiteSnapshotStore(db, ``)
	if err != nil {
		t.Fatalf(`初始化快照存储失败：%v`, err)
	}
	tables, err := db.GetTableNames(context.Background())
	if err != nil {
		t.Fatalf(`读取快照表失败：%v`, err)
	}
	if !slices.Contains(tables, `state_snapshots`) {
		t.Fatalf(`空表名未使用默认表：%v`, tables)
	}

	missing, err := store.Load(`missing`)
	if err != nil || missing != nil {
		t.Fatalf(`不存在的 key 应返回 nil：value=%v err=%v`, missing, err)
	}
	empty, err := morekit.SnapshotLoadOrEmpty(store, `missing`)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf(`LoadOrEmpty 应返回非 nil 空切片：value=%v err=%v`, empty, err)
	}

	if err := store.Save(`queue`, []byte(`first`)); err != nil {
		t.Fatalf(`首次保存失败：%v`, err)
	}
	if err := store.Save(`queue`, []byte(`second`)); err != nil {
		t.Fatalf(`UPSERT 保存失败：%v`, err)
	}
	loaded, err := store.Load(`queue`)
	if err != nil || !bytes.Equal(loaded, []byte(`second`)) {
		t.Fatalf(`Save→Load 往返不一致：value=%q err=%v`, loaded, err)
	}
}
