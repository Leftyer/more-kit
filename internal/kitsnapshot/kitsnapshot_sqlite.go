/** kitsnapshot_sqlite.go SQLite 状态快照表与原子 UPSERT by:Leftyer dt:2024-08-06 */

package kitsnapshot

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
)

const defaultSnapshotTable = `state_snapshots`

var snapshotTableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

/** SQLiteStore 将独立状态快照保存在调用方现有数据库中；占位符统一 $N，SQLite 与 PostgreSQL 都能执行  by:Leftyer dt:2024-08-06 */
type SQLiteStore struct {
	db    kitdb.DBer
	table string
}

/** NewSQLiteStore 初始化统一状态表；table 为空时使用默认 state_snapshots by:Leftyer dt:2024-08-06 */
func NewSQLiteStore(db kitdb.DBer, table string) (*SQLiteStore, error) {
	if db == nil {
		return nil, fmt.Errorf(`snapshot: SQLite 数据库未初始化`)
	}
	if table == `` {
		table = defaultSnapshotTable
	}
	if !snapshotTableName.MatchString(table) {
		return nil, fmt.Errorf(`snapshot: 无效的状态表名 %q`, table)
	}
	store := &SQLiteStore{db: db, table: table}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	query := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (state_key TEXT PRIMARY KEY, state_value TEXT NOT NULL, updated_at TEXT NOT NULL);`, table)
	if _, err := db.Exec(ctx, query); err != nil {
		return nil, fmt.Errorf(`snapshot: 初始化状态表失败: %w`, err)
	}
	return store, nil
}

/** Load 读取单项状态，不存在的键返回 nil by:Leftyer dt:2024-08-06 */
func (s *SQLiteStore) Load(key string) ([]byte, error) {
	if s == nil || s.db == nil || key == `` {
		return nil, fmt.Errorf(`snapshot: 无效的读取参数`)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var value string
	query := fmt.Sprintf(`SELECT state_value FROM %s WHERE state_key = $1;`, s.table)
	err := s.db.QueryRow(ctx, query, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf(`snapshot: 读取 %s 失败: %w`, key, err)
	}
	return []byte(value), nil
}

/** Save 使用单条原子 UPSERT 持久化完整快照 by:Leftyer dt:2024-08-06 */
func (s *SQLiteStore) Save(key string, value []byte) error {
	if s == nil || s.db == nil || key == `` {
		return fmt.Errorf(`snapshot: 无效的保存参数`)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	query := fmt.Sprintf(`INSERT INTO %s (state_key, state_value, updated_at) VALUES ($1, $2, $3) ON CONFLICT(state_key) DO UPDATE SET state_value = excluded.state_value, updated_at = excluded.updated_at;`, s.table)
	_, err := s.db.Exec(ctx, query, key, string(value), time.Now().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf(`snapshot: 保存 %s 失败: %w`, key, err)
	}
	return nil
}
