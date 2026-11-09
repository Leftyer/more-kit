/* kitsnapshot.go 通用键值状态快照契约 by:Leftyer dt:2026-11-09 */

package kitsnapshot

/** Store 通用 key → bytes 状态快照存储；Load 返回 nil 表示键不存在 */
type Store interface {
	Load(key string) ([]byte, error)
	Save(key string, value []byte) error
}

/** LoadOrEmpty 读取快照；键不存在返回空切片而非错误 */
func LoadOrEmpty(store Store, key string) ([]byte, error) {
	value, err := store.Load(key)
	if err != nil {
		return nil, err
	}
	if value == nil {
		return []byte{}, nil
	}
	return value, nil
}
