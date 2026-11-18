/* morekit_repository.go 泛型仓储门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
)

/*---------------  Repository Area ---------------*/

type (
	/* Repository-IBaseRepository by:Leftyer dt:2026-10-13 */
	IBaseRepository[T any, DTO any] = kitrepository.IBaseRepository[T, DTO]
	/* Repository-BaseRepository by:Leftyer dt:2026-10-13 */
	BaseRepository[T any, DTO any] = kitrepository.BaseRepository[T, DTO]
	/* Repository-WhereBuilder by:Leftyer dt:2026-10-13 */
	WhereBuilder[DTO any] = kitrepository.WhereBuilder[DTO]
)

var (
	/* Repository-ErrRecordNotFound by:Leftyer dt:2026-10-13 */
	ErrRecordNotFound = kitrepository.ErrRecordNotFound
	/* Repository-ErrEmptyList by:Leftyer dt:2026-10-13 */
	ErrEmptyList = kitrepository.ErrEmptyList
	/* Repository-ErrInvalidID by:Leftyer dt:2026-10-13 */
	ErrInvalidID = kitrepository.ErrInvalidID
	/* Repository-ErrEntityBase by:Leftyer dt:2026-10-13 */
	ErrEntityBase = kitrepository.ErrEntityBase
	/* Repository-ErrSqlEmpty by:Leftyer dt:2026-10-13 */
	ErrSqlEmpty = kitrepository.ErrSqlEmpty
)

/* Repository-BaseRepo by:Leftyer dt:2026-10-13 */
func BaseRepo[T any, DTO any](db DBer, tableName string, builder WhereBuilder[DTO]) *BaseRepository[T, DTO] {
	return kitrepository.BaseRepo[T](db, tableName, builder)
}

/* Repository-SetLogger by:Leftyer dt:2026-10-13 */
func RepositorySetLogger(fn func(format string, args ...any)) {
	kitrepository.Logger = fn
}

/* Repository-BuildWhere by:Leftyer dt:2026-10-13 */
func BuildWhere(id string, idIn []string, beginCTime string, endCTime string, sb *strings.Builder) []any {
	return kitrepository.BuildWhere(id, idIn, beginCTime, endCTime, sb)
}
