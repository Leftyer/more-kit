/** morekit_storage.go 存储门面：数据库连接、泛型仓储与状态快照 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"strings"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/internal/kitsnapshot"
)

/** 数据库类型常量 by:Leftyer dt:2024-08-06 */
const (
	DBTypePostgreSQL = kitdb.DBTypePostgreSQL
	DBTypeSQLite     = kitdb.DBTypeSQLite
)

type (
	DBConfig = kitdb.DBConfig
	DBer     = kitdb.DBer
)

/** DBCore 按配置创建数据库句柄 by:Leftyer dt:2024-08-06 */
func DBCore(acfg DBConfig) (DBer, error) { return kitdb.DBCore(acfg) }

/** DBLogSql 生成可直接执行的 SQL 文本 by:Leftyer dt:2024-08-06 */
func DBLogSql(sql string, args ...any) string { return kitdb.LogSql(sql, args...) }

/** DBColumnType 由值推导列类型 by:Leftyer dt:2024-08-06 */
func DBColumnType(value any) string { return kitdb.ColumnTypeOfValue(value) }

/** DBSetLogger 注入初始化 SQL 的失败日志 by:Leftyer dt:2024-08-06 */
func DBSetLogger(fn func(format string, args ...any)) { kitdb.SetLogger(fn) }

/** DBExecSQL 执行单条初始化 SQL，失败时记录 tag 日志 by:Leftyer dt:2024-08-06 */
func DBExecSQL(ctx context.Context, db DBer, tag string, query string, args ...any) error {
	return kitdb.ExecSQL(ctx, db, tag, query, args...)
}

/** DBExecAll 顺序执行初始化 SQL，遇错即停 by:Leftyer dt:2024-08-06 */
func DBExecAll(ctx context.Context, db DBer, tag string, queries ...string) error {
	return kitdb.ExecAll(ctx, db, tag, queries...)
}

type (
	/** IBaseRepository 泛型仓储契约 by:Leftyer dt:2024-08-06 */
	IBaseRepository[T any, DTO any] = kitrepository.IBaseRepository[T, DTO]
	/** BaseRepository 泛型仓储基础实现 by:Leftyer dt:2024-08-06 */
	BaseRepository[T any, DTO any] = kitrepository.BaseRepository[T, DTO]
	/** WhereBuilder 条件构造器 by:Leftyer dt:2024-08-06 */
	WhereBuilder[DTO any] = kitrepository.WhereBuilder[DTO]
)

var (
	/** ErrRecordNotFound 单查无记录 by:Leftyer dt:2024-08-06 */
	ErrRecordNotFound = kitrepository.ErrRecordNotFound
	/** ErrEmptyList 列表为空 by:Leftyer dt:2024-08-06 */
	ErrEmptyList = kitrepository.ErrEmptyList
	/** ErrInvalidID 主键非法 by:Leftyer dt:2024-08-06 */
	ErrInvalidID = kitrepository.ErrInvalidID
	/** ErrEntityBase 实体未内嵌基类 by:Leftyer dt:2024-08-06 */
	ErrEntityBase = kitrepository.ErrEntityBase
	/** ErrDBUnavailable 库句柄未注入时八个仓储方法统一返回该哨兵 by:Leftyer dt:2024-08-06 */
	ErrDBUnavailable = kitrepository.ErrDBUnavailable
)

/** BaseRepo 构造泛型仓储 by:Leftyer dt:2024-08-06 */
func BaseRepo[T any, DTO any](db DBer, tableName string, builder WhereBuilder[DTO]) *BaseRepository[T, DTO] {
	return kitrepository.BaseRepo[T](db, tableName, builder)
}

/** RepositorySetLogger 注入仓储日志；传 nil 视为没配，保留默认 log.Printf 以免错误路径空指针 by:Leftyer dt:2024-08-06 */
func RepositorySetLogger(fn func(format string, args ...any)) {
	if fn == nil {
		return
	}
	kitrepository.Logger = fn
}

/** BuildWhere 拼装时间区间与主键条件 by:Leftyer dt:2024-08-06 */
func BuildWhere(id string, idIn []string, beginCTime string, endCTime string, sb *strings.Builder) []any {
	return kitrepository.BuildWhere(id, idIn, beginCTime, endCTime, sb)
}

type (
	/** SnapshotStore 通用键值状态快照契约 by:Leftyer dt:2024-08-06 */
	SnapshotStore = kitsnapshot.Store
	/** SQLiteSnapshotStore 使用现有 SQLite 数据库保存状态快照 by:Leftyer dt:2024-08-06 */
	SQLiteSnapshotStore = kitsnapshot.SQLiteStore
)

/** NewSQLiteSnapshotStore 初始化指定状态表，空表名使用 state_snapshots by:Leftyer dt:2024-08-06 */
func NewSQLiteSnapshotStore(db DBer, table string) (*SQLiteSnapshotStore, error) {
	return kitsnapshot.NewSQLiteStore(db, table)
}

/** SnapshotLoadOrEmpty 读取快照，键不存在时返回空切片 by:Leftyer dt:2024-08-06 */
func SnapshotLoadOrEmpty(store SnapshotStore, key string) ([]byte, error) {
	return kitsnapshot.LoadOrEmpty(store, key)
}

/** SnapshotLoadJSON 读取并反序列化快照，键不存在返回零值 by:Leftyer dt:2024-08-06 */
func SnapshotLoadJSON[T any](store SnapshotStore, key string) (T, error) {
	return kitsnapshot.LoadJSON[T](store, key)
}

/** SnapshotSaveJSON 序列化并写入快照 by:Leftyer dt:2024-08-06 */
func SnapshotSaveJSON[T any](store SnapshotStore, key string, value T) error {
	return kitsnapshot.SaveJSON(store, key, value)
}

/** SnapshotInitOnce 键不存在时执行 apply 并写入标记，返回是否本次执行 by:Leftyer dt:2024-08-06 */
func SnapshotInitOnce(store SnapshotStore, key string, apply func() error) (bool, error) {
	return kitsnapshot.InitOnce(store, key, apply)
}
