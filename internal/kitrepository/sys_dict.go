/* kitRepositorySysDict.go Flat KV Dictionary Repository (sys_dict: key/value lookup by dicType) by:Leftyer
   dt:2026-10-14 */

package kitrepository

import (
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** Entity model: single dictionary entry (key/value pair under a dicType bucket) by:Leftyer dt:2026-10-14 */
type SysDict struct {
	kitutility.BaseEntity
	Dickey    string `db:"dickey" json:"dickey"`
	DicVal    string `db:"dicval" json:"dicVal"`
	DicType   int    `db:"dictype" json:"dicType"`
	SortOrder int    `db:"sortorder" json:"sortOrder"`
}

/** DTO: IN-list for batch key fetch and fuzzy-search payloads by:Leftyer dt:2026-10-14 */
type SysDictDto struct {
	SysDict
	DickeyIn   []string `db:"-" json:"dickeyIn,omitempty"`
	DickeyLike string   `db:"-" json:"dickeyLike,omitempty"`
	DicValLike string   `db:"-" json:"dicValLike,omitempty"`
}

/*
 * Query wrapper (mirrors SysAction/SysCategory shape). Filter fields shadowed with omitempty so bindings
 * emit them optional; zero value still means no filter by:Leftyer dt:2026-11-19
 */
type SysDictQuery struct {
	SysDictDto
	kitutility.QueryAuditShadow
	Dickey    string `db:"-" json:"dickey,omitempty"`
	DicVal    string `db:"-" json:"dicVal,omitempty"`
	DicType   int    `db:"-" json:"dicType,omitempty"`
	SortOrder int    `db:"-" json:"sortOrder,omitempty"`
}

/** ISysDictRepo: flat dictionary repository contract by:Leftyer dt:2026-10-14 */
type ISysDictRepo interface {
	IBaseRepository[SysDict, SysDictDto]
}

/** sysDictRepo: concrete implementation by:Leftyer dt:2026-10-14 */
type sysDictRepo struct {
	*BaseRepository[SysDict, SysDictDto]
}

/** Constructor: instantiate a typed SysDict repository by:Leftyer dt:2026-10-14 */
func SysDictRepo(db kitdb.DBer) ISysDictRepo {
	base := BaseRepo[SysDict](db, "sys_dict", buildSysDictWhere)
	return &sysDictRepo{BaseRepository: base}
}

/** buildSysDictWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-14 */
func buildSysDictWhere(dto SysDictDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str("dickey", dto.Dickey).In("dickey", dto.DickeyIn)
	w.Group(func(g *Where) { g.OrLike("dickey", dto.DickeyLike).OrLike("dicval", dto.DicValLike) })
	w.Int("dictype", dto.DicType)
	return w.args, nil
}
