/** morekit_repository.go 泛型仓储门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
)

/**---------------  仓储 ---------------*/

type (
	/** Repository-IBaseRepository by:Leftyer dt:2024-08-06 */
	IBaseRepository[T any, DTO any] = kitrepository.IBaseRepository[T, DTO]
	/** Repository-BaseRepository by:Leftyer dt:2024-08-06 */
	BaseRepository[T any, DTO any] = kitrepository.BaseRepository[T, DTO]
	/** Repository-WhereBuilder by:Leftyer dt:2024-08-06 */
	WhereBuilder[DTO any] = kitrepository.WhereBuilder[DTO]
)

var (
	/** Repository-ErrRecordNotFound by:Leftyer dt:2024-08-06 */
	ErrRecordNotFound = kitrepository.ErrRecordNotFound
	/** Repository-ErrEmptyList by:Leftyer dt:2024-08-06 */
	ErrEmptyList = kitrepository.ErrEmptyList
	/** Repository-ErrInvalidID by:Leftyer dt:2024-08-06 */
	ErrInvalidID = kitrepository.ErrInvalidID
	/** Repository-ErrEntityBase by:Leftyer dt:2024-08-06 */
	ErrEntityBase = kitrepository.ErrEntityBase
	/** Repository-ErrDBUnavailable 库句柄未注入时八个仓储方法统一返回该哨兵 by:Leftyer dt:2024-08-06 */
	ErrDBUnavailable = kitrepository.ErrDBUnavailable
)

/** Repository-BaseRepo by:Leftyer dt:2024-08-06 */
func BaseRepo[T any, DTO any](db DBer, tableName string, builder WhereBuilder[DTO]) *BaseRepository[T, DTO] {
	return kitrepository.BaseRepo[T](db, tableName, builder)
}

/** Repository-SetLogger 注入仓储日志；传 nil 视为“没配”，保留默认 log.Printf 以免错误路径空指针 by:Leftyer dt:2024-08-06 */
func RepositorySetLogger(fn func(format string, args ...any)) {
	if fn == nil {
		return
	}
	kitrepository.Logger = fn
}

/** Repository-BuildWhere by:Leftyer dt:2024-08-06 */
func BuildWhere(id string, idIn []string, beginCTime string, endCTime string, sb *strings.Builder) []any {
	return kitrepository.BuildWhere(id, idIn, beginCTime, endCTime, sb)
}
