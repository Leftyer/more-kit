/** kitsnapshot.go 通用键值状态快照契约 by:Leftyer dt:2024-08-06 */

package kitsnapshot

import (
	"encoding/json"
	"fmt"
)

/** Store 通用 key → bytes 状态快照存储；Load 返回 nil 表示键不存在 by:Leftyer dt:2024-08-06 */
type Store interface {
	Load(key string) ([]byte, error)
	Save(key string, value []byte) error
}

/** LoadOrEmpty 读取快照；键不存在返回空切片而非错误 by:Leftyer dt:2024-08-06 */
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

/** LoadJSON 读取并反序列化快照 by:Leftyer dt:2024-08-06 */
func LoadJSON[T any](store Store, key string) (T, error) {
	var zero T
	raw, err := LoadOrEmpty(store, key)
	if err != nil {
		return zero, err
	}
	if len(raw) == 0 {
		return zero, nil
	}
	if err := json.Unmarshal(raw, &zero); err != nil {
		return zero, fmt.Errorf(`snapshot: 解析 %s 失败: %w`, key, err)
	}
	return zero, nil
}

/** SaveJSON 序列化并写入快照 by:Leftyer dt:2024-08-06 */
func SaveJSON[T any](store Store, key string, value T) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf(`snapshot: 序列化 %s 失败: %w`, key, err)
	}
	if err := store.Save(key, raw); err != nil {
		return fmt.Errorf(`snapshot: 保存 %s 失败: %w`, key, err)
	}
	return nil
}

/** InitOnce 键不存在时执行 apply 并写入标记 by:Leftyer dt:2024-08-06 */
func InitOnce(store Store, key string, apply func() error) (bool, error) {
	if key == `` {
		return false, fmt.Errorf(`snapshot: 快照键不能为空`)
	}
	raw, err := store.Load(key)
	if err != nil {
		return false, fmt.Errorf(`snapshot: 读取 %s 失败: %w`, key, err)
	}
	if len(raw) > 0 {
		return false, nil
	}
	if apply != nil {
		if err := apply(); err != nil {
			return false, err
		}
	}
	if err := store.Save(key, []byte(`1`)); err != nil {
		return false, fmt.Errorf(`snapshot: 写入初始化标记 %s 失败: %w`, key, err)
	}
	return true, nil
}
