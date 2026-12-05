/* morekit_snapshot.go 状态快照存储门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitsnapshot"
)

/*---------------  快照 ---------------*/

type (
	/* SnapshotStore 通用键值状态快照契约 */
	SnapshotStore = kitsnapshot.Store
	/* SQLiteSnapshotStore 使用现有 SQLite 数据库保存状态快照 */
	SQLiteSnapshotStore = kitsnapshot.SQLiteStore
)

/* NewSQLiteSnapshotStore 初始化指定状态表，空表名使用 state_snapshots by:Leftyer dt:2024-08-06 */
func NewSQLiteSnapshotStore(db DBer, table string) (*SQLiteSnapshotStore, error) {
	return kitsnapshot.NewSQLiteStore(db, table)
}

/* SnapshotLoadOrEmpty 读取快照，键不存在时返回空切片 by:Leftyer dt:2024-08-06 */
func SnapshotLoadOrEmpty(store SnapshotStore, key string) ([]byte, error) {
	return kitsnapshot.LoadOrEmpty(store, key)
}

/* SnapshotLoadJSON 读取并反序列化快照，键不存在返回零值 by:Leftyer dt:2024-08-06 */
func SnapshotLoadJSON[T any](store SnapshotStore, key string) (T, error) {
	return kitsnapshot.LoadJSON[T](store, key)
}

/* SnapshotSaveJSON 序列化并写入快照 by:Leftyer dt:2024-08-06 */
func SnapshotSaveJSON[T any](store SnapshotStore, key string, value T) error {
	return kitsnapshot.SaveJSON(store, key, value)
}

/* SnapshotInitOnce 键不存在时执行 apply 并写入标记，返回是否本次执行 by:Leftyer dt:2024-08-06 */
func SnapshotInitOnce(store SnapshotStore, key string, apply func() error) (bool, error) {
	return kitsnapshot.InitOnce(store, key, apply)
}
